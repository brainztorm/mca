# MCA-123 — étude : le relais de l'IA d'MCA-123 face aux passerelles existantes (LiteLLM Proxy, Bifrost)

Ce document compare le relais de l'IA écrit pour MCA-123 à deux passerelles d'IA libres, LiteLLM Proxy (Python) et Bifrost (Go), donne leurs avantages et leurs inconvénients et chiffre ce qu'elles recouvrent du travail déjà fait ; il ne décide rien.

Demande de l'utilisateur, le 27/11/2026, mot pour mot : « fait moi une etude la dessus que tu mettras dans ce ticket . il y a une autre alternative aussi dont on avait discuté écrite en go ... fais-les pour les contre et indique-moi précisément le recouvrement par rapport à ce qu'on a déjà fait ce ticket . »

Faits relevés le 27/11/2026 dans la documentation officielle de chaque projet (sources au §9). Code d'MCA-123 lu sur la branche `mca-123-ia-externe` à `192dad55`. Aucun essai d'une passerelle n'a été fait : rien n'est installé, rien n'est implémenté.

## 1. De quoi on parle

MCA-123 a ajouté au contrôleur un **relais de l'IA**. Les Jobs de réparation lui parlent comme à OpenAI (Chat Completions), avec le seul jeton de leur Job. Le relais garde les clés, sert la clé n° 1 puis la n° 2, traduit vers l'API d'Anthropic ou celle d'OpenAI, tient un budget mensuel strict par clé et journalise chaque conversation.

Ce rôle porte un nom courant : une **passerelle d'IA** (« AI gateway »). Des logiciels libres le remplissent déjà. Les deux étudiés ici :

- **LiteLLM Proxy**, en Python, le plus répandu. La bibliothèque LiteLLM est déjà dans l'image de réparation, sous OpenHands (version 1.105.0, `research.md` §6) ; le proxy, lui, n'est utilisé nulle part dans MCA.
- **Bifrost**, en Go, présenté par ses auteurs comme une alternative plus rapide à LiteLLM.

La question : faut-il confier à une passerelle existante une partie de ce qu'MCA-123 a écrit, et laquelle ?

**Traces** : aucune conversation sur ce recouvrement n'est consignée, ni dans ce ticket, ni ailleurs dans le dépôt, ni dans l'historique des commits (recherche du 27/11/2026). L'alternative en Go n'est nommée nulle part non plus. Cette étude suppose qu'il s'agit de Bifrost, la passerelle en Go la plus connue. Si c'était une autre (Envoy AI Gateway, one-api…), elle reste à étudier.

## 2. Ce qu'aucune passerelle ne fait : la part propre à MCA

Quel que soit le choix, ceci reste dans MCA, car c'est la logique du produit et pas celle d'une passerelle :

- **Phases et bascule** : 3 essais de l'IA locale, puis l'IA externe ; les trois modes ; le retour au local si la permission tombe (`repair_route`, `ai_switch_or_escalate`, `code/mca_controller.py:1401-1653`).
- **Autorisation par projet** (`external_ai: true` dans le contrat) et R1 (« sécurité d'abord ») avant toute bascule.
- **Escalades sans tentative consommée** : « budget de l'IA externe atteint », « IA externe indisponible ». Le contrôleur requalifie le rapport du worker d'après ce que le relais a vu (`requalified_report`) ; avec une passerelle, il devrait lire les erreurs de celle-ci.
- **Messages des PR et du commit** qui disent quelle IA a corrigé.
- **Console** (écran « Paramétrage des API externes ») et **script** `bin/external_ai_mca.sh` : l'interface reste, seul ce qu'ils appellent changerait.
- **Workers sans clé et MCA-405** (`protect_secrets`), NetworkPolicies, manifestes et Day-0.
- **Simulateur des API** : il reste utile pour essayer sans clé réelle, avec ou sans passerelle.

## 3. Le recouvrement, précisément

MCA-123 a ajouté 12 510 lignes et en a retiré 478, dans 82 fichiers (`git diff --shortstat 7a6dba05 192dad55`). Le recouvrement se concentre dans deux sections de code et leurs tests.

### 3.1 Partie par partie

| Partie d'MCA-123 | Où, lignes | LiteLLM Proxy | Bifrost |
|---|---|---|---|
| Traduction Chat Completions → API Messages d'Anthropic | `mca_core.py:1889-2300` (412 lignes avec la suivante) | oui | oui (« thinking block transformation ») |
| Traduction Chat Completions → API Responses d'OpenAI (indispensable : « tool calling requires Responses » sur GPT-6.2) | même section | oui : `route_all_chat_openai_to_responses` ou préfixe `openai/responses/` (marqué « BETA ») | **non vérifié** : la documentation décrit les deux API d'OpenAI séparément, sans passage de l'une à l'autre |
| Assemblage des flux SSE | `mca_core.py:2301-2543` (243) | oui | oui |
| Rejeu de la réflexion (blocs d'Anthropic, items chiffrés d'OpenAI) | `mca_core.py:1993-2007` et mémoire par Job du contrôleur | oui, mais **côté client** : champs `thinking_blocks` et `reasoning_items` du message, que le client doit renvoyer ; à la bascule vers un autre fournisseur, il retire ce que la cible ne sait pas lire au lieu d'échouer (c'est le constat B1 de la vérification, traité) | réflexion traduite vers Anthropic ; rejeu à la bascule **non documenté** |
| Classement des erreurs et passage à la clé suivante | `mca_core.py:1783-1888` (106) ; `mca_controller.py:3296-3455` (160) | oui : `order` 1, 2, 3 sur les déploiements (« When a request to an order=1 deployment fails … the router automatically tries order=2 »), `fallbacks`, nouvelles tentatives, mise à l'écart temporaire (« cooldown ») | oui : classes `credential`, `quota`, `rate_limit`, rotation de clé, puis chaîne de fournisseurs |
| Paramètres refusés retirés puis requête rejouée | `mca_core.py:1853-1887` | oui (`drop_params`) | non vérifié |
| Budget mensuel par clé, réservé avant l'appel | `mca_core.py:1724-1782` (59) ; `mca_controller.py:2832-2907` (76) | oui, **réservation** du coût maximal avant l'appel, comme MCA-123 ; fenêtre `30d` remise à zéro le 1er du mois à minuit UTC ; budgets par clé virtuelle, par modèle, par fournisseur ; **exige PostgreSQL** (sans base : « Budgets are not enforced without a database ») | budgets par clé virtuelle et par fournisseur, `1M` avec `calendar_aligned` ; **sans réservation** : son propre exemple montre 6 $ dépensés sur un budget de 5 $ |
| Prix des modèles | `mca_core.py:1546-1560` | table de prix entretenue par le projet | fiches de modèles entretenues par le projet |
| Journal de chaque conversation, secrets masqués, purge | `mca_controller.py:3103-3213` (111) ; masquage `mca_core.py:2544-2575` | journal des dépenses en base ; corps des requêtes par des « callbacks » (code personnalisé, S3, Langfuse…) ; options de masquage | « log store » SQLite ou PostgreSQL avec requêtes et réponses |
| Réglages et clés relus sans redémarrage | `mca_controller.py:2720-2831` (112) | `config.yaml`, base, interface d'administration, API de gestion | `config.json`, interface, API, « config store » SQLite par défaut |
| Routes d'administration (`status`, `check`, `reset-budget`, `ai-logs`) | `mca_controller.py:3561-3680` (120) | API de gestion et interface (clés, budgets, remise à zéro, journaux) | API et interface |
| Appel en flux, délais, échéance de 570 s | `mca_controller.py:2954-3102` (149) | oui (délais, nouvelles tentatives) | oui |
| Route locale vers oMLX, modèle imposé | `mca_controller.py:3214-3295` (82) | oui (tout point d'accès compatible OpenAI) | oui |
| Liste des modèles (préflight du worker, contrôle gratuit d'une clé) | `mca_controller.py:3456-3560` (105) | `/v1/models` ; contrôle gratuit d'une clé non vérifié | `/v1/models` ; contrôle gratuit non vérifié |
| Accès réservé au jeton d'un Job vivant et non consommé | `ai_worker`, mémoire par Job `mca_controller.py:2908-2953` | possible avec une clé virtuelle par Job (`/key/generate` avec durée, modèles permis et budget, puis suppression), ou en gardant le contrôleur devant | clés virtuelles par l'API ; non étudié en détail |

Une différence de comportement vaut d'être notée. Dans MCA-123, une clé en échec est écartée pour tout le Job, et chaque nouveau Job repart de la n° 1. Les passerelles, elles, décident requête par requête et écartent une clé en échec pour un temps, toutes requêtes confondues.

### 3.2 En nombre de lignes

| Bloc | Lignes ajoutées par MCA-123 | Couvert par une passerelle |
|---|---|---|
| Section « IA externe » du cœur (`mca_core.py:1511-2586`) | 1 076 | environ 1 000 : tout sauf le plan des phases, les libellés des PR et le contrat |
| Section « Relais de l'IA » du contrôleur (`mca_controller.py:2720-3680`) | 961 | environ 850 : tout sauf l'authentification par jeton de Job et la note `ai_last` lue par la requalification |
| Reste du contrôleur (phases, bascule, escalades, Jobs sans clé, messages) | environ 250 | non |
| Tests du cœur (`test_external_ai_core.py`) | 874 | environ 800 (hors contrat, plan des phases et libellés) |
| Tests du relais (`test_controller_ai_relay.py`) | 766 | presque tout, à remplacer par des tests d'intégration avec la passerelle |
| Script de gestion (`external_ai.py`) et ses tests | 1 346 + 878 | non ; à récrire en partie : stockage et application au cluster vers l'API de la passerelle |
| Simulateur et ses tests, outil du cluster | 1 079 + 999 + 425 | non (il reste l'outil d'essai) |
| Console, workers et MCA-405, manifestes, Day-0, modes, documentation | le reste | non |

Le recouvrement porte donc sur environ **1 850 lignes de code de production et 1 550 de tests**, soit un peu plus d'un quart des lignes ajoutées. C'est la partie la plus délicate : traductions, flux, bascule, budget, rejeu. C'est aussi là que se trouvent six des défauts relevés par la vérification du 27/11/2026 :

| Défaut de la vérification | LiteLLM Proxy | Bifrost |
|---|---|---|
| B1 — rejeu de la réflexion lors d'un changement de fournisseur | traité et documenté | non documenté |
| F1 — budget réglé à 0 $ quand l'usage manque | réservation documentée ; cas d'un usage absent non vérifié | sans réservation |
| M3 — erreur reçue au milieu d'un flux | non vérifié | rattrapée par la bascule seulement avant toute sortie (cas décrit pour Azure) ; après, elle reste une erreur de flux |
| M5 — prix d'un modèle non listé | table de prix entretenue | fiches entretenues |
| M6 — consigne d'OpenAI non mise en cache sur GPT-6.2 | corrigé par LiteLLM le 19/11/2026 (v1.108.13), après le même changement d'OpenAI du 17/11 | non vérifié |
| M9 — fragments d'une clé refusée dans le journal | options de masquage, non vérifiées sur ce cas | non vérifié |

## 4. Les trois voies : pour et contre

### 4.1 Garder le relais d'MCA-123, en corrigeant B1 et F1

**Pour**
- Déjà écrit, testé (plus de 1 100 tests ciblés verts) et prouvé sur `mca-studio2` avec le simulateur (six preuves au fil).
- Aucun composant de plus : ni base de données, ni image de plus dans le cache hors ligne, ni service à surveiller ou à mettre à jour.
- Comportements exactement voulus : budget strict par réservation ; clé écartée pour le Job ; rejeu gardé côté serveur, sans dépendre de ce que renvoie OpenHands ; requalification directe du rapport du worker.
- Bibliothèque standard seule ; le masquage et le journal sont entièrement sous le contrôle de MCA.

**Contre**
- MCA doit suivre seul chaque changement des API des fournisseurs. Exemple : le changement du 17/11 d'OpenAI sur `instructions` (M6), corrigé par LiteLLM deux jours plus tard, reste à faire chez nous.
- Six défauts déjà trouvés dans cette partie, dont un bloquant (B1).
- Environ 1 850 lignes de code et 1 550 de tests à entretenir, puis à porter en Go (MCA-406).

### 4.2 LiteLLM Proxy (Python ; licence MIT, sauf le dossier `enterprise/`)

**Pour**
- Recouvre presque tout le relais : traductions (dont Chat Completions → API Responses), flux, ordre des clés et bascules, réservation du budget, fenêtres mensuelles UTC, clés virtuelles avec durée, journal, interface et API d'administration.
- Le cas du constat B1 est traité et documenté.
- Suit les API des fournisseurs (exemple de M6) ; très répandu ; images Docker signées (cosign).

**Contre**
- **PostgreSQL obligatoire** pour les clés virtuelles et les budgets : sans base, les budgets ne sont pas appliqués (« fails open »). Redis devient nécessaire dès plusieurs instances. Deux composants de plus à installer, sauvegarder, mettre à jour et mettre dans le cache hors ligne, contre la règle n° 4 (preuve de concept).
- **Deux compromissions de sa chaîne de publication en 2026**, confirmées par ses propres tickets GitHub :
  - 24 mars 2026, versions 1.82.7 et 1.82.8 sur PyPI, par le scanner Trivy de son CI (ticket 24518) ; image Docker du proxy non touchée.
  - 21 octobre 2026, version 1.107.0, PyPI **et** image Docker `latest` (ticket 47826).

  Pour le composant qui détiendrait les clés payantes, il faudrait épingler l'image par son empreinte et vérifier sa signature à chaque mise à jour.
- Le rejeu de la réflexion passe par le client : il faut qu'OpenHands renvoie `thinking_blocks` et `reasoning_items` dans l'historique. Non mesuré. À défaut, la réflexion est perdue à chaque tour : pas d'erreur, mais une qualité et un coût moins bons.
- Plusieurs fonctions sous licence payante (« Enterprise adds SSO, audit logs, admin roles »).
- Coût du changement : intégration dans le contrôleur, script et console vers son API, six preuves à refaire sur le banc, documentation ; puis la même intégration à écrire en Go pour MCA-389.

### 4.3 Bifrost (Go ; licence Apache-2.0, avec une version Enterprise payante)

**Pour**
- Écrit en Go, un seul binaire ; stockage SQLite par défaut, aucune base à installer.
- **Utilisable comme bibliothèque Go** (`go get github.com/maximhq/bifrost/core`). La version Go de MCA (MCA-406) pourrait l'intégrer au contrôleur au lieu de porter environ 1 850 lignes de traductions, de flux et de bascule, sans service de plus.
- Bascule fine : classe d'erreur, rotation de clé, puis chaîne de fournisseurs, avec ses propres essais pour chacun.
- Budgets mensuels calés sur le calendrier UTC ; journal des requêtes et des réponses.
- Chaîne de publication décrite (actions épinglées par empreinte, analyse des dépendances).

**Contre**
- **Budget non strict** : vérifié sur le reste disponible, sans réservation ; son exemple montre un dépassement. MCA devrait garder sa réservation devant lui.
- Non vérifiés dans sa documentation :
  - le passage Chat Completions → API Responses, nécessaire aux outils de GPT-6.2 ;
  - le rejeu de la réflexion lors d'un changement de fournisseur ;
  - le contrôle gratuit d'une clé.
- Sa documentation fait correspondre `reasoning.effort` à `thinking.type: "enabled"` (réflexion manuelle), alors que Claude 5 réfléchit par défaut en mode adaptatif : à vérifier sur `claude-opus-5-5`.
- Projet plus jeune et moins répandu que LiteLLM. Fonctions avancées réservées à la version Enterprise : grappe, export des journaux, journal d'audit.
- Dans la version Python de MCA, il ne servirait que comme service à part, avec le même coût d'intégration que LiteLLM.

## 5. Comment une passerelle s'insérerait, si elle était retenue

Deux montages possibles :

1. **Le contrôleur reste devant.** Les workers parlent toujours au contrôleur avec le jeton de leur Job, et le contrôleur transmet à la passerelle (traduction, bascule, journal), qui garde les clés. MCA-405, les NetworkPolicies des workers et la requalification restent simples. Le budget strict reste chez MCA (indispensable avec Bifrost) ou passe à la passerelle (LiteLLM avec PostgreSQL).
2. **Les workers parlent directement à la passerelle**, avec une clé virtuelle créée par le contrôleur pour chaque Job (durée, modèle permis, budget) puis supprimée à son rapport. Ce montage demande une NetworkPolicy vers la passerelle, et une requalification fondée sur les erreurs de la passerelle.

## 6. Avis de l'auteur (pas une décision)

- **Pour l'essai réel et la preuve de concept** : garder le relais et corriger B1 et F1. Aucune des deux passerelles n'apporte assez pour justifier un composant de plus et six preuves à refaire. Le budget strict de MCA n'a d'équivalent que dans LiteLLM, et seulement avec PostgreSQL.
- **Pour la version Go (MCA-406)** : Bifrost comme bibliothèque mérite un essai, puisqu'il éviterait de porter la partie la plus délicate. Il faudrait d'abord vérifier, sur le simulateur, trois points : le passage vers l'API Responses, le rejeu à la bascule et Opus 5.5 en réflexion adaptative. MCA garderait sa réservation de budget et toute sa logique propre (§2).
- **LiteLLM Proxy** ne se justifierait qu'en acceptant PostgreSQL et une surveillance stricte de sa chaîne de publication.

## 7. Ce qui n'est pas vérifié

- Ce qu'OpenHands renvoie dans l'historique (`thinking_blocks`, `reasoning_items`) quand il parle à une passerelle compatible OpenAI.
- Pour Bifrost : le passage vers l'API Responses, le rejeu lors d'un changement de fournisseur, le contrôle gratuit d'une clé, Opus 5.5 en réflexion adaptative.
- Pour LiteLLM : le règlement d'un appel dont l'usage manque (cas du constat F1), le contrôle gratuit d'une clé.
- Les images pour arm64 (machines virtuelles du Mac), leur taille et leur place dans le cache hors ligne.
- Aucun essai réel ni sur le simulateur : tout ce qui précède vient de la documentation.

## 8. Ce que cette étude ne dit pas

Elle ne mesure pas les performances : MCA lance une réparation à la fois, la latence ajoutée par une passerelle est sans effet. Elle n'est pas un plan : choisir une voie, puis la planifier, revient à l'utilisateur (règles n° 1 et n° 3 d'`AGENTS.md`).

## 9. Sources

- LiteLLM : index https://docs.litellm.ai/llms.txt ; déploiement sans base https://docs.litellm.ai/docs/proxy/docker_quick_start.md ; budgets, fenêtres et réservation https://docs.litellm.ai/docs/proxy/users.md ; budgets par fournisseur https://docs.litellm.ai/docs/proxy/provider_budget_routing.md ; bascules et rejeu à la bascule https://docs.litellm.ai/docs/proxy/reliability.md ; ordre des déploiements https://docs.litellm.ai/docs/routing.md ; réflexion https://docs.litellm.ai/docs/reasoning_content.md ; OpenAI et API Responses https://docs.litellm.ai/docs/providers/openai.md ; clés virtuelles https://docs.litellm.ai/docs/proxy/virtual_keys.md ; journaux https://docs.litellm.ai/docs/proxy/logging.md et https://docs.litellm.ai/docs/proxy/cost_tracking.md ; production https://docs.litellm.ai/docs/proxy/prod.md ; changement d'OpenAI sur GPT-6.2 https://docs.litellm.ai/blog/gpt-6-2-instructions-caching-incident.md ; licence https://github.com/BerriAI/litellm/blob/main/LICENSE ; compromissions : tickets GitHub 24518 et 47826 du dépôt `BerriAI/litellm`.
- Bifrost : index https://docs.getbifrost.ai/llms.txt ; présentation et bibliothèque Go https://github.com/maximhq/bifrost ; budgets https://docs.getbifrost.ai/features/governance/budget-and-limits.md ; clés virtuelles https://docs.getbifrost.ai/features/governance/virtual-keys.md ; essais et bascules https://docs.getbifrost.ai/features/retries-and-fallbacks.md ; Anthropic https://docs.getbifrost.ai/providers/supported-providers/anthropic.md ; OpenAI https://docs.getbifrost.ai/providers/supported-providers/openai.md ; stockage https://docs.getbifrost.ai/architecture/framework/config-store.md et https://docs.getbifrost.ai/architecture/framework/log-store.md ; sécurité https://docs.getbifrost.ai/security.md ; licence https://github.com/maximhq/bifrost/blob/main/LICENSE.
- Anthropic et OpenAI : pages relues pour la vérification du 27/11/2026 (fil, entrée de 18:16).
