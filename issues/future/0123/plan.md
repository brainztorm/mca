# MCA-123 — plan : réparation de secours par une IA externe

Ce plan dit ce qui sera fait pour MCA-123, dans quel ordre et dans quels fichiers ; `supervision.md` découpe ce travail en lots pour l'agent d'exécution. La spécification est celle du fil (entrées de 23:30 et de 23:41) ; la recherche est dans `research.md`.

## 1. Ce que voit l'utilisateur

- La console a une nouvelle entrée d'accueil, **« Paramétrage des API externes »**. Elle montre le mode, la liste ordonnée des clés (n°, nom, fournisseur, modèle, budget du mois et dépense, état), la consigne personnalisée et les projets autorisés. Elle permet d'ajouter, modifier, monter, descendre et supprimer une clé, de changer le mode et la consigne, de remettre un budget à zéro et de lire le journal des conversations. Elle appelle `bin/external_ai_mca.sh`.
- Trois modes :
  - **IA locale + IA externe** (`mixed`, par défaut) : `MAX_FIX_ATTEMPTS` essais de l'IA locale (3), puis `external_attempts` essais de l'IA externe (1 par défaut, réglable) ;
  - **IA locale seulement** (`local`) : le comportement d'avant MCA-123 ;
  - **IA externe seulement** (`external`) : l'IA externe a les `MAX_FIX_ATTEMPTS` essais.
- Sans clé, ou pour un projet que son contrat n'autorise pas (`external_ai: true` absent), la réparation est faite par l'IA locale seule, quel que soit le mode, et la console le dit.
- Les PR disent quelle IA travaille : commentaire de lancement de chaque tentative, commentaire qui annonce le passage à l'IA externe, commentaire de publication et message du commit de correction (« IA locale (modèle) » ou « IA externe : fournisseur, modèle, clé « nom » »).
- Escalades nouvelles : « budget de l'IA externe atteint » (immédiate) et « IA externe indisponible : toutes les clés ont échoué » (après `INFRA_RETRY_LIMIT` relances, sans tentative consommée).

## 2. Règles de bascule (spécification, points a à e)

- La bascule vers l'IA externe n'a lieu que là où un humain serait appelé aujourd'hui pour un échec de code, de qualité ou d'interface : plafond des essais locaux atteint après un correctif publié qui échoue encore (`start_repair`), essai local sans correctif quand il n'en reste plus (`worker_patch_report`, `ui_patch_missing`, y compris l'échec Sonar d'une PR stricte, escaladé aujourd'hui dès le premier essai sans correctif). Jamais pour un échec de sécurité ou de politique (escaladés dans `handle_failure` avant toute réparation), jamais pour un correctif refusé par les garde-fous (`validate_and_publish` → `repair_failed`), jamais quand l'IA locale est seulement indisponible (panne d'infrastructure : aucune tentative consommée, relances puis escalade comme aujourd'hui). La dérogation Sonar et la tolérance d'interface « sécurité d'abord » (R1 : `repair_failed`, `decide_quality`, `ui_tolerance`, `ui_patch_missing`) restent inchangées, sur `MAX_FIX_ATTEMPTS`, et passent avant la bascule : là, aucun humain n'est appelé aujourd'hui.
- Phases d'une tâche : `task["ai_phase"]` vaut `local` ou `external` ; `task["external_since"]` garde le nombre de tentatives faites avant le passage à l'IA externe. Mode `local`, projet non autorisé ou aucune clé : phase `local`, `MAX_FIX_ATTEMPTS` tentatives, comme aujourd'hui. Mode `external` (projet autorisé, au moins une clé) : phase `external` dès la première tentative, `MAX_FIX_ATTEMPTS` tentatives. Mode `mixed` : phase `local` jusqu'au plafond local, puis bascule (commentaire, phase `external`, `external_since` = tentatives faites) pour `external_attempts` tentatives. Le total affiché « n/max » vaut `external_since + external_attempts` après la bascule, `MAX_FIX_ATTEMPTS` (+ `external_attempts` si une bascule reste possible) avant.
- Clés : la n° 1 sert d'abord ; on passe à la suivante sur clé refusée ou expirée (401, 403), crédit épuisé (402, 400 « credit balance », 429 `insufficient_quota`), limite de débit (429), modèle absent pour cette clé (404), erreur du fournisseur ou surcharge (408, 5xx, 529), délai ou connexion impossible, budget de la clé insuffisant pour l'appel. Ne font pas basculer : un refus du modèle (`stop_reason: refusal`, `finish_reason: content_filter`), une requête invalide (autre 400, 413), un mauvais correctif. Dans un même Job, la clé qui a échoué n'est plus essayée ; chaque nouveau Job repart de la clé n° 1.
- Toutes les clés en échec : le relais répond 503 au worker et note la cause sur le Job ; le worker rend `infra` ; le contrôleur ne consomme aucune tentative, relance selon `INFRA_RETRY_LIMIT`, puis escalade avec un commentaire qui le dit. Toutes les clés à budget atteint (avant le lancement ou pendant le Job) : escalade immédiate « budget atteint » (pendant le Job, le relais répond 402 et note la cause ; le contrôleur escalade dès le rapport du worker, quel qu'il soit).

## 3. Architecture

```mermaid
flowchart LR
  W[Job de réparation ou d'interface\nmca-workers\nsans clé, jeton du Job seulement] -- "POST /api/llm/v1/chat/completions\n(format OpenAI, jeton du Job)" --> R
  subgraph C[mca-controller]
    R[Relais IA] --> B[(Budgets\nstate.json)]
    R --> J[(Journal des conversations\nPVC mca-ai-logs-pvc)]
  end
  R -- "clé d'oMLX" --> O[oMLX sur le Mac]
  R -- "clé n° 1, puis n° 2…\n(Secret monté en fichiers)" --> P1[Anthropic /v1/messages]
  R --> P2[OpenAI /v1/chat/completions]
  R --> P3[Fournisseur compatible OpenAI]
  S[bin/external_ai_mca.sh\nconsole] -- "ConfigMap mca-external-ai\nSecret mca-external-ai-keys" --> C
```

### 3.1 Relais dans le contrôleur (point g)

- Logique pure dans `code/mca_core.py` (bibliothèque standard seulement, importable par le script du Mac) : réglages et leur validation, modèles connus et prix, borne de coût et coût réel, classement des erreurs, traduction OpenAI ↔ Anthropic, assemblage des flux SSE, masquage des secrets du journal. Aucune nouvelle source dans l'image du contrôleur (liste des fichiers de l'image inchangée).
- Entrées-sorties dans `code/mca_controller.py` : routes, appels aux fournisseurs (`requests`, flux), budgets, journal.
- Routes nouvelles (catalogue `docs/architecture/controller.md` §2.4) :
  - `POST /api/llm/v1/chat/completions` et `GET /api/llm/v1/models` : jeton d'un Job `repair` ou `ui` vivant et non consommé ;
  - `GET /api/admin/external-ai/status`, `POST /api/admin/external-ai/check`, `POST /api/admin/external-ai/reset-budget`, `GET /api/admin/ai-logs` : jeton d'API du contrôleur.
- Le worker parle toujours le protocole Chat Completions d'OpenAI (comme aujourd'hui avec oMLX) ; le relais traduit vers l'API Messages d'Anthropic, vers l'API Responses d'OpenAI, ou transmet tel quel aux fournisseurs compatibles OpenAI (Chat Completions). Ainsi une bascule d'Anthropic vers OpenAI au milieu d'une conversation reste possible. L'API Responses est imposée pour OpenAI : ses modèles recommandés n'appellent des outils que par elle (« GPT-6.2 Astra and GPT-6.2 Sol support Chat Completions, but tool calling requires Responses », https://developers.openai.com/api/docs/guides/latest-model.md ; « Starting with GPT-5.4, Chat Completions does not support tool calling with `reasoning_effort` values other than `none` », https://developers.openai.com/api/docs/guides/migrate-to-responses.md).
- Le relais impose le modèle de la route, borne `max_tokens` (`EXTERNAL_AI_MAX_OUTPUT_TOKENS`, 32 000), retire les paramètres refusés (Anthropic : échantillonnage, `reasoning_effort`, budget de réflexion, `tool_choice` forcé ramené à `auto`, effort `high` ; OpenAI : `max_output_tokens`, effort de raisonnement `medium`, `store: false`, échantillonnage retiré ; compatibles OpenAI : `max_tokens` ; tout paramètre qu'une réponse 400 désigne comme non pris en charge est retiré puis la requête rejouée, au plus 3 fois), active le cache automatique d'Anthropic (`cache_control` au niveau de la requête) et appelle le fournisseur en flux (`stream: true`), dont il assemble la réponse. Les blocs de réflexion d'Anthropic et les items de raisonnement d'OpenAI (chiffrés, `include: ["reasoning.encrypted_content"]`) sont gardés en mémoire par Job et rejoués à l'identique avec leur tour (historique non modifié) ; faute de les avoir (redémarrage), ils sont omis, ce que les deux API admettent.
- Délais : réponse au worker en moins de `EXTERNAL_AI_DEADLINE_SECONDS` (570 s), toutes clés comprises ; le worker attend 600 s.
- Appels à oMLX : même route ; le relais ajoute la clé d'oMLX, impose `OMLX_CODE_MODEL` (réparation) ou `OMLX_UI_MODEL` (interface) et journalise. L'inspection d'interface reste sur l'IA locale.

### 3.2 Budgets (point e)

- Par clé et par mois calendaire UTC, dans l'état du contrôleur (`state.json`, volume persistant) : dépense, nombre d'appels, date de remise à zéro ; une remise à zéro manuelle (console, script) ; changement de mois = remise à zéro.
- Avant chaque appel, réservation du coût maximal : (octets du corps envoyé + 2 000) × prix d'écriture en cache (ou d'entrée) + `max_tokens` × prix de sortie ; un jeton fait au moins un octet, d'où une borne stricte. Appel refusé (clé suivante) si dépense + réservations en cours + coût maximal > budget. Après l'appel, coût réel calculé sur `usage` (entrée, écriture et lecture du cache, sortie) et réservation libérée.
- Prix par million de jetons : par défaut pour les modèles connus (`claude-opus-5-5` 4 / 20 $, lecture du cache 0,20 $, écriture 5 $ ; `claude-sonnet-5-5` 2 / 10 $, 0,10 $, 2,50 $ ; `gpt-6.2-sol` 2 / 10 $, 0,10 $, 2,50 $ ; `gpt-6.2-astra` 8 / 40 $ ; `gpt-6.1-terra` 1 / 5 $ ; `gpt-6-luna` 0,10 / 0,50 $ ; au-delà de 272K jetons d'entrée, OpenAI double l'entrée et multiplie la sortie par 1,5 : https://developers.openai.com/api/docs/pricing.md) ; obligatoires pour un autre modèle.

### 3.3 Clés et réglages (point h)

- Clés : `.local/secrets/external-ai/keys/<nom>.key` (dossier 700, fichiers 600) du dossier de la plateforme, et Secret `mca-external-ai-keys` d'`mca-system`, une entrée par nom, monté en fichiers dans le contrôleur (`/etc/mca-external-ai/keys/`, `optional: true`).
- Réglages : `.local/secrets/external-ai/settings.json` et ConfigMap `mca-external-ai` (clé `settings.json`), montée en fichier (`/etc/mca-external-ai/settings/`, `optional: true`). Créés par le script, hors Argo CD : aucune réparation automatique ne les défait. Rien dans git ni dans le dépôt d'infra.
- Format :

```json
{"mode": "mixed", "external_attempts": 1, "prompt": "",
 "keys": [{"name": "claude-1", "provider": "anthropic", "base_url": "https://api.anthropic.com",
           "model": "claude-opus-5-5", "budget_usd": 10,
           "price_input": 4, "price_output": 20, "price_cache_read": 0.2, "price_cache_write": 5}]}
```

- Le contrôleur relit les fichiers montés quand ils changent : une modification s'applique sans redémarrage (délai de propagation de Kubernetes, une minute environ ; le script attend que le contrôleur ait vu la nouvelle version).
- Fournisseurs : `anthropic` (adresse par défaut `https://api.anthropic.com`, le relais ajoute `/v1/messages` et `/v1/models`, comme le SDK d'Anthropic), `openai` (`https://api.openai.com/v1`, le relais ajoute `/chat/completions` et `/models`, comme le SDK d'OpenAI), `openai-compatible` (adresse obligatoire, même convention qu'OpenAI). Modèle par défaut : `claude-opus-5-5` ; pour OpenAI, `gpt-6.2-sol` (« For most API workflows, start with GPT-6.2 Sol at medium reasoning effort », recommandé aussi pour corriger du code existant : https://developers.openai.com/api/docs/guides/model-selection.md).

### 3.4 Journal des conversations (point i)

- Volume `mca-ai-logs-pvc` (1 Gi, conservé comme le volume d'état), monté sur `/var/mca-ai-logs`.
- Un fichier JSON par appel : `<AAAA-MM-JJ>/<Job>/<n°>-<route>.json` avec la date, le Job, son type, le dépôt, la PR, la tentative, la route (`local`, `external`), le fournisseur, le modèle, le nom de la clé, l'adresse, le statut, le code HTTP, l'erreur, la cause de bascule, la durée, les jetons, le coût, le corps exact envoyé au fournisseur et sa réponse assemblée.
- Secrets masqués (valeurs connues : jetons du contrôleur, clé d'oMLX, clés externes, jetons des Jobs ; motifs de `SECRET_PATTERNS`). Purge : `ARTIFACT_RETENTION_DAYS` et taille bornée (`AI_LOG_MAX_MB`, 800 Mo, les plus anciens d'abord).
- Lecture : `bin/external_ai_mca.sh logs` et la console (route `GET /api/admin/ai-logs`).

### 3.5 Workers et MCA-405 (points g et l)

- Les Jobs reçoivent `MCA_LLM_BASE_URL` (le relais) et `MCA_LLM_MODEL`, plus le jeton du Job ; plus aucune clé. L'agent OpenHands s'authentifie auprès du relais avec le jeton du Job.
- `protect_secrets()` (`mca_worker_common.py`) : `prctl(PR_SET_DUMPABLE, 0)` sous Linux puis retrait des variables sensibles, appelé en tête de `main` de `run_repair.py` et `run_ui_agent.py`, avant tout processus enfant. Un processus enfant du même utilisateur ne lit plus `/proc/<parent>/environ` ni la mémoire du parent.
- Test automatique sous Linux, dans un conteneur Apple `container` (image locale du contrôleur, comme `test_gitops_yaml`) : un parent qui porte une valeur factice applique la protection du worker, un enfant tente de la lire par son environnement et par `/proc/$PPID/environ`. Il échoue sur le code de `main` et réussit après. Le lanceur des contrôles démarre le moteur pour ce module comme pour `test_gitops_yaml`.
- Réseau : la règle de `workers-common-egress` qui ouvrait oMLX aux workers est retirée ; le Secret `omlx-credentials` n'est plus créé dans `mca-workers` et y est supprimé s'il existe. Le préflight d'oMLX du Day-0 (`--verify`) se fait depuis le pod du contrôleur ; le test d'isolement réseau vérifie en plus qu'un worker n'atteint plus oMLX.
- Préflight du worker : `GET /api/llm/v1/models` (le relais interroge oMLX, ou la liste des modèles du fournisseur, gratuite, clé par clé), sans outil forcé ni dépense.
- Nom du modèle côté worker : le nom du modèle local pour la route locale (requête inchangée), `mca-external` pour la route externe ; un nom neutre garde la requête d'OpenHands la plus simple (Chat Completions, sans `cache_control` ni bascule vers Responses, qu'OpenHands déclenche pour les noms `gpt-5`, `gpt-6` ou `claude`), mesuré dans l'image de réparation (openhands-sdk 1.53.0). Le relais impose le vrai modèle.
- Délai : le worker attend 600 s par appel au relais (au lieu de 300) ; OpenHands réessaie lui-même 5 fois les 408, 429 et 5xx. Une clé en échec n'est plus essayée dans le même Job : quand toutes ont échoué, le relais répond 503 aussitôt.
- Classement des pannes : OpenHands enveloppe toute erreur de l'IA dans `ConversationRunError`, si bien que `is_infra_error` ne reconnaît aujourd'hui aucune panne (mesuré : 503, 429, 500, délai, connexion refusée) et qu'une panne d'oMLX consomme une tentative, contrairement à R13. `is_infra_error` suit désormais la chaîne des causes (`__cause__`, `__context__`, `original_exception`), reconnaît aussi `BadGateway` et un `status_code` 408, 429, 5xx ou 529. Surtout, le contrôleur ne dépend plus du seul worker : le relais note sur le Job l'issue du dernier appel (`ok`, `unavailable`, `budget`) et le rapport du worker est requalifié (`unavailable` → panne d'infrastructure, `budget` → escalade « budget atteint »).

### 3.6 Projets autorisés (point b)

- Contrat : `external_ai: true` (booléen, `false` par défaut), contrôlé par `validate_contract_blocks`. Autorisés : `demo-app` (`config/projects.yaml`) et les contrats de recette (`code/mca/acceptance/*/contract.yaml`).
- Ce qui part : le prompt de réparation (extraits du journal d'échec, diff de la PR, règles du contrat), la consigne personnalisée (tentatives externes seulement) et ce que l'agent lit du code du projet. `docs/vision.md` est corrigé.

### 3.7 Script et console (point h)

- `bin/external_ai_mca.sh` (enveloppe bash) → `code/mca/tools/external_ai.py` (bibliothèque standard). Sous-commandes : `list`, `add`, `edit`, `move`, `remove`, `mode`, `prompt`, `status`, `check`, `reset-budget`, `logs`, `sync`.
  - `add` et `edit --key` demandent la clé en saisie masquée puis vident le presse-papier s'il la contient (modèle : `omlx_saisir_cle` de `bin/setup_mca.sh`) ; `--key-stdin` pour les tests. La clé n'apparaît jamais en argument ni à l'écran.
  - Contrôle à l'enregistrement par le contrôleur (route `check`, liste des modèles du fournisseur, gratuite) ; en cas de refus, l'ajout est annulé.
  - `check` dit `GO` ou `NO-GO` avant l'essai réel (clés présentes, contrôle gratuit de chaque clé depuis le cluster, budgets, mode, projet autorisé, journal monté).
- Le Day-0 réapplique `.local/secrets/external-ai/` s'il existe (`sync`) ; `--verify` affiche l'état de l'IA externe sans appel payant.
- Simulateur des API (`code/mca/tools/ai_api_simulator.py`, bibliothèque standard) : Anthropic (`/v1/models`, `/v1/messages`, flux compris) et OpenAI (`/v1/models`, `/v1/responses` et `/v1/chat/completions`, flux compris), conversation scriptée qui appelle les outils de l'agent, pannes injectables par préfixe d'adresse (`/fault/401/`, `credit`, `429`, `500`, `529`, `timeout`, `refusal`, `400`), refus des paramètres que l'API réelle refuse, journal des appels (`/_sim/calls`). Sur la plateforme d'essai, il tourne dans un pod temporaire (`code/mca/tools/ai_simulator_cluster.sh start|stop|calls`) : le pare-feu du Mac bloque un serveur Python lancé sur le Mac (mesuré le 25/11/2026).

## 4. Fichiers

| Fichier | Changement |
|---|---|
| `code/mca_core.py` | réglages, prix, coût, classement des erreurs, traduction, flux, masquage, `external_ai` du contrat, messages des PR et du commit |
| `code/mca_controller.py` | relais, budgets, journal, routes d'administration, plan des tentatives, bascule, escalades, `llm_env` sans clé |
| `code/mca/workers/mca_worker_common.py`, `run_repair.py`, `run_ui_agent.py` | relais, jeton du Job, `protect_secrets`, consigne personnalisée |
| `code/gitops/infra-gitops/mca/governance/templates/controller.yaml`, `networkpolicies.yaml` | montages, volume du journal, réseau des workers |
| `bin/mca-init-day0-kiac_mca.sh` | Secret d'oMLX, préflight depuis le contrôleur, isolement, `sync`, `--verify` |
| `bin/external_ai_mca.sh`, `code/mca/tools/external_ai.py`, `code/mca/tools/ai_api_simulator.py`, `code/mca/tools/ai_simulator_cluster.sh` | nouveaux |
| `code/mca/console/…` | entrée d'accueil et écran |
| `config/projects.yaml`, `code/mca/acceptance/*/contract.yaml` | `external_ai: true` |
| `code/tests/…`, `bin/check_all.sh`, `code/mca/tools/lancer_controles.py` | tests nouveaux et inscrits |
| `docs/…`, `README.md` | vision, règles de gestion, manuels, architecture, inventaire, commandes, stratégie de test |

## 5. Ordre

1. Logique pure du cœur (lot 1), puis simulateur (lot 2) : petits tests rapides.
2. Relais, budgets, journal et routes d'administration (lot 3), puis plan des tentatives et bascule (lot 4).
3. Workers et MCA-405 (lot 5), manifestes et Day-0 (lot 6).
4. Script de gestion (lot 7), console (lot 8), documentation (lot 9).
5. Supervision : déploiement sur `mca-studio2` (skill `controller-short-cycle`), preuves avec le simulateur, `bin/check_all.sh` complet, ticket Go, compte rendu.

## 6. Preuves attendues sur la plateforme d'essai

1. L'IA locale échoue 3 fois (au besoin étapes de l'agent réduites temporairement, noté au fil) et l'IA externe simulée répare `demo-break` jusqu'à la production.
2. Clé n° 1 en panne, la n° 2 prend le relais.
3. Budget atteint : escalade « budget atteint ».
4. API indisponible : relances sans tentative consommée, puis escalade.
5. Chaque mode.
6. Journal complet, local et externe.
7. MCA-405 dans un Job, avec une valeur factice.
