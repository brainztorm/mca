# Avis indépendant sur l’architecture Go et les contrats — MCA-389

Ce document consigne la revue indépendante (Antigravity / Gemini, second superviseur) de `architecture.md` et `contracts.md` sur MCA-389, afin de déterminer si ces documents permettent de passer à la définition des tests de comparaison Python/Go et à la préparation des bascules.

## Révision examinée et verdict initial

**Révision examinée :** `bba21b60` (`origin/main`). Depuis `841bc755`, `architecture.md` et `contracts.md` n’ont pas été modifiés (ils restent ancrés sur `460e1acb`). En revanche, deux évolutions majeures ont été fusionnées sur `main` entre-temps (MCA-393 et MCA-394, +2 183 lignes sur 24 fichiers), et un premier avis (`review-fable.md`) a été consigné dans `comments.md` sans être appliqué aux deux documents. Pour préserver un regard indépendant, `review-fable.md` n’a pas été ouvert : tous les constats ci-dessous proviennent de la lecture directe du code, des appelants et des assertions de tests.

**Verdict :** **Oui, la structure permet de passer à la définition des tests de comparaison, mais pas sans combler d’abord un écart bloquant** (et préciser 6 points structurants).

- **L’écart le plus gênant pour démarrer les tests et préparer les bascules** est l’absence complète de contrat `C-xxx` pour **les appels locaux exécutés dans le pod contrôleur (`kubectl exec … python3 -c`, ~30 sites dans 7 scripts/outils)**, l’**emprunt de l’image contrôleur par `bin/restore.sh:137-164`** et le **garde réseau `NETPOL_GATE`** (`code/mca_controller.py:1272-1293`). Ces interfaces hors HTTP fixent pourtant la toute première contrainte d’ordre des bascules : retirer Python de l’image contrôleur casse immédiatement `--verify`, `platform_mca.sh status`, la Pause, la recette et `restore.sh`.

---

## Constats par ordre d’importance

### 1. [Bloquant — Q2 / Bascules] Aucun contrat pour les appels `kubectl exec` dans le pod contrôleur, l’emprunt d’image de `restore.sh` et `NETPOL_GATE`

- **Section / contrats concernés :** `architecture.md:35` (une phrase générique), `contracts.md:91` (`C-069`, `C-121`, et absence d’entrée dédiée).
- **Sources :**
  - `bin/mca-init-day0-kiac_mca.sh:4486` (`controller_exec_py`, 10+ sites dont `:5565-5568` qui compare les SHA-256 de `WOODPECKER_TOKEN` et de la clé publique montée sans jamais afficher de secret) ;
  - `bin/acceptance_mca.sh:150` (11+ sites dont `:404-412` qui sonde la résolution DNS `api.osv.dev`/`github.com` depuis le pod, et `:559`, `:1433` qui lisent des variables d’environnement) ;
  - `bin/platform_mca.sh:136` (4 sites : `:136`, `:249`, `:263`, `:510`), `code/mca/acceptance/ui_governance.sh:57-58`, `code/mca/acceptance/ui_bench.sh:67`, `code/mca/tools/diagnostic_helper.py:817` (`:817`, `:1130-1131`), `code/mca/acceptance/outils_agent.sh:24` ;
  - `bin/restore.sh:137-164` : le pod d’aide lance `sleep 3600` sur l’image `mca-controller`, copie `forgejo_restore.py` dans `/tmp` et exécute `python3 /tmp/forgejo_restore.py` ;
  - `code/mca_controller.py:1272-1293` : `initContainer` `netpol-gate` lancé par `["python3", "-c", NETPOL_GATE]`, échec fermé après 90 s si l’API K8s reste joignable en TCP.
- **Cas concret :** un développeur qui lit `contracts.md` pour migrer le contrôleur et bâtir son image Go sans Python n’a aucune spécification pour remplacer `gitops_controller_credentials` (`:5565`), `panne_osv_wait` (`:404`), les lectures d’environnement (`AGENT_TIMEOUT_SECONDS`, `MCA_IMAGE_UI_RUNNER`, `EVIDENCE_OWNER`), les appels HTTP locaux authentifiés par `MCA_API_TOKEN` du pod, ni `netpol-gate`. Deux implémentations peuvent diverger sur les codes de sortie, le masquage des secrets ou le délai de 90 s.
- **Correction minimale proposée :**
  - Ajouter `C-124` dans `contracts.md` (section « Installation, états et exploitation ») :
    > `| C-124 | Sous-commandes locales exécutées dans le pod contrôleur (\`kubectl exec\`) : appel HTTP local authentifié (\`/healthz\`, \`/api/state\`, routes admin), lecture d’une variable d’environnement autorisée, comparaison d’empreinte SHA-256 des secrets montés (\`WOODPECKER_TOKEN\`, clé publique) sans jamais les afficher, et sonde DNS interne (\`api.osv.dev\`, \`github.com\` → \`up\`/\`down\`/\`partiel\`). | À établir (appels Python embarqués dans Day-0, \`platform\`, \`acceptance\`, \`diagnostic_helper.py\`). |`
  - Compléter `C-069` : préciser l’exigence observable de `netpol-gate` (« vérifie toutes les 2 s que `KUBERNETES_SERVICE_HOST:KUBERNETES_SERVICE_PORT` est injoignable en TCP ; code 0 dès le blocage constaté, code 1 et diagnostic sur stderr après 90 s sans lancer le conteneur principal »).
  - Compléter `C-121` : mentionner explicitement le découplage avec l’image du contrôleur (binaire de restauration livré dans son image cible au lieu de `kubectl cp` + `python3 /tmp/forgejo_restore.py`).

---

### 2. [Majeur — Q1 / Reprise croisée & compatibilité bidirectionnelle] Les états intermédiaires de « fusion → promotion interrompue → reprise » et les règles d’octets de `state.json` ne sont pas spécifiés

- **Section / contrats concernés :** `architecture.md:50`, `:55`, `:67`, `contracts.md` (`C-010`, `C-052`, `C-141`).
- **Sources :**
  - Parcours réel dans `code/mca_controller.py:3578-3944` : `merge_and_promote` (`:3758-3832`), `record_merge` (`:3578-3596`), `promote` (`:3838-3859`), `finish_promotion` (`:3861-3879`), `rollback` (`:3908-3944`), `schedule_promotion_retry` (`:3599-3626`), `resume_stuck` (`:3680-3709`), `reconcile_merges` (`:3711-3735`) ;
  - Sérialisation dans `code/mca_core.py:909-978` : `to_yaml` (`:909-911`), `render_preview_files` (`:940-944`), `Store.save` (`:970-977`).
- **Cas concret (parcours suivi de bout en bout) :** une fusion suivie d’une promotion interrompue puis reprise traverse **cinq points de persistance intermédiaires** dans `state.json` dont l’interopérabilité Python → Go et Go → Python est vitale :
  1. Avant `POST /merge` : `merged_shas[sha]` annoncé et sauvegardé (`:3764-3769`) ;
  2. Après `POST /merge` 200/204, avant `record_merge` : `task["merge_accepted"] = {"sha", "previous_main", "t"}` avec `task["state"] == "validated"` (`:3811-3813`). À la reprise, `merge_accepted` **contourne** `auto_merge: false` et `demo_hold("fusion")` (`:3725-3728`) ;
  3. Avant `gitops_commit` de promotion : `task["state"] == "merged"` et `task["promotion"] = {"digest", "previous_digest", "state": "committing", "t"}` (`:3849-3850`). Si le processus meurt après le push Git mais avant la sauvegarde suivante, la reprise conserve `previous_digest` sans relire le nouveau digest dans `apps-gitops`, mais reste bloquée si `platform_paused()` est actif (`:3731`) ;
  4. Après `gitops_commit` : `promotion.state = "waiting"` avec `revision` (`:3855`), qui **continue d’être repris même pendant une Pause** (`:3731-3732`) ;
  5. En cas d’échec de santé : `halted[proj]` et `promotion.state = "rolling-back"` sont sauvegardés **avant** le commit de rollback (`:3914-3919`), et `reconcile_merges` **contourne `halted`** tant que `state == "rolling-back"` (`:3718-3719`). En cas d’erreur technique post-fusion, `task["promotion_retry"]` (`n`, `since`, `at`, `reason`, `stage` dans `{"écriture", "vérification", "retour arrière"}`) est sauvegardé sans escalade (`:3604-3617`).
  - Or l’exemple d’`architecture.md:67` ne teste l’échange Python ↔ Go qu’après l’état **terminal** (`rolled-back` + `halted`), jamais sur ces états intermédiaires.
  - De plus, la comparaison « à l’octet » (`contracts.md:9`) se heurte à des différences de sérialisation non documentées : `Store.save` (`code/mca_core.py:974`) écrit `json.dump(..., indent=1, sort_keys=True)` (`ensure_ascii=True` → `\u00e9`, pas de `\n` final, `<&>` non échappés, `created` flottant), `to_yaml` (`:911`) écrit `indent=2, ensure_ascii=False` en ordre d’insertion, tandis que `encoding/json` en Go laisse UTF-8 brut et échappe `<&>` par défaut (`SetEscapeHTML(true)`).
- **Correction minimale proposée :**
  - Remplacer le paragraphe `architecture.md:67` par :
    > Exemple de reprise croisée à la frontière GitOps : partir d’une production au digest A, lancer la fusion puis la promotion du candidat B et interrompre le processus à chaque jalon persisté (`merge_accepted` avant `record_merge`, `promotion.state = "committing"` après push, `"waiting"` avant santé, `"rolling-back"` avec `halted` déjà posé avant le commit de retour arrière, et `promotion_retry` programmé). Sur chaque copie, relancer avec l’autre version (Python → Go et Go → Python) et vérifier l’absence de double fusion ou double commit, la conservation de `previous_digest`, le respect des contournements (`auto_merge`, `demo_hold`, `platform_pause`, `halted`) et l’état final identique.
  - Préciser en `C-010` : « Conserver la compatibilité de relecture bidirectionnelle des champs intermédiaires (`merge_accepted`, `promotion`, `promotion_retry`, `failure_retry`, `ui_repair_waiver`) ; fixer dans `semantics.md` les règles d’encodage JSON (échappement ASCII/HTML, saut de ligne final, flottant `created`) avant d’exiger l’égalité à l’octet de `state.json`. »

---

### 3. [Majeur — Q1 / Propriété des données et effets externes] Le tableau d’`architecture.md` laisse sans propriétaire plusieurs ressources durables/externes et ne sépare pas les dépôts à plusieurs écrivains

- **Section concernée :** `architecture.md:48-54` § « Écritures, reprise et concurrence ».
- **Sources :**
  - Réglages Woodpecker (`require_approval` et approbations) écrits par le contrôleur (`platform_pause_poser` à `code/mca_controller.py:2201`, `demo_hold_set_approval` à `:1998`) ; *note pour `risks.md`* : `platform_pause_poser` (`:2200-2224`) modifie `require_approval` dans Woodpecker **avant** de persister `approbation_avant` dans `state.json` (un crash entre les deux fait mémoriser `all_events` au rejeu suivant) ;
  - Objets Kubernetes : Jobs workers et CronJob Renovate créés/lus par le contrôleur (`:1287-1317`), annotations `Application` Argo CD (`:745`), `ConfigMap mca-projects` écrit par Day-0 (`bin/mca-init-day0-kiac_mca.sh:3340`) et `coredns-custom` modifié par la recette (`bin/acceptance_mca.sh:421`) ;
  - Projets SonarQube créés/supprimés par le contrôleur (`cleanup_sonar_projects`, `:4199`) vs porte de qualité écrite par le Job PostSync ;
  - Poste : `config/projects.yaml` (modifié par `acceptance_mca.sh`, blocs `# --- recette:NOM ---`, lu par Day-0, `offline_images`, `console/lancement.py`, `bench_check.sh`) ; `MCA_ETAT_FICHIER` écrit exclusivement par `bin/platform_mca.sh:242` (`plateforme_etat_ecrire`) et lu par `console/plateforme.py`, `platform_fleet.py` et `diagnostic_helper.py:342`.
- **Cas concret :** dans le tableau actuel, la ligne « Forgejo et dépôts applicatifs/d’infra » met Forgejo comme « Propriétaire », ce qui ne dit pas quel composant MCA a le droit d’écrire dans `apps-gitops` (Day-0 + contrôleur), dans `infra-gitops` (Day-0 + recette UI, **jamais** le contrôleur), ou dans les dépôts applicatifs (contrôleur uniquement pour `fix(mca)` et fusions FF). De même, aucun lecteur/écrivain n’est nommé pour les objets Kubernetes ni pour les réglages Woodpecker.
- **Correction minimale proposée :** remplacer le tableau par une table à 3 colonnes explicites (`Donnée ou effet externe | Écrivain(s) MCA | Lecteur(s) MCA et tiers`) distinguant :
  1. `state.json`, `bundles/`, `ui-artifacts/` (PVC) : contrôleur seul / contrôleur + commandes locales via HTTP ;
  2. `apps-gitops` : Day-0 (init) et contrôleur (préprods, promotions, rollbacks) / Argo CD, contrôleur, `restore.sh` ;
  3. `infra-gitops` : Day-0 et recette gouvernance (jamais le contrôleur) / Argo CD, Day-0, `governance_diff`, `gitops_images` ;
  4. Dépôts applicatifs, PR, statuts, paquets Forgejo : contrôleur (`fix(mca)`, fusion FF, statuts, étiquettes, preuves) + Day-0 (`--add-project`) + Renovate / contrôleur, Woodpecker, recette ;
  5. Réglages Woodpecker (`require_approval`, approbations) : contrôleur (`demo-hold`, `platform-pause`) + Day-0 / contrôleur, Woodpecker ;
  6. Kubernetes (Jobs, annotations Argo CD, ConfigMaps `mca-projects` / `coredns-custom`) et SonarQube (projets vs porte PostSync) : écrivain nommé par ressource ;
  7. Fichiers du poste (`MCA_ETAT_FICHIER` écrit par `platform_mca.sh` seul ; `config/projects.yaml` ; cache `.local/offline-images/` ; sessions console ; verrous banc GitOps).

---

### 4. [Majeur — Q2 / Omissions, ambiguïtés observables et dérive de référence] La boucle de réconciliation, plusieurs règles de refus/effets de bord et les ajouts d’MCA-393/394 manquent dans les 105 contrats

- **Section / contrats concernés :** `contracts.md:3` (en-tête), `C-027`, `C-035`, `C-036`, `C-040`, `C-050` à `C-058`, `C-073`, `C-092`, `C-095`.
- **Sources et cas concrets :**
  1. **Boucle de réconciliation absente (`reconcile_once` / `reconcile_loop`, `code/mca_controller.py:4114-4224`, `:4303-4315`) :** aucun contrat ne fixe l’ordre (`register_baselines` puis `renovate_watch` **en tête** pour ne pas rendre le témoin périmé en cas d’étape lente — MCA-193), l’isolation des exceptions par tâche et par phase, la reprise de `ui_repair_waiver` (`dispatch` dans `pending`/`sent`), l’abandon de `failure_retry` si la PR a avancé (`:4175-4178`), le blocage des relances `retrying` pendant la Pause (`:4157`), le gel/expiration de `rebase_wait`, l’unicité du commentaire `pause_notify_prs`, le déclenchement quotidien (86 400 s) de `purge_evidence` + `purge_state_volume` ni l’attente `POLL_SECONDS` *après* le tour. Deux implémentations Go peuvent toutes deux satisfaire `C-050`–`C-058` tout en cassant `--verify` ou la Pause.
  2. **Lignes ambiguës où deux implémentations peuvent diverger tout en satisfaisant le texte :**
     - **`C-027` (`POST /api/evidence`, `code/mca_controller.py:1240-1261`) :** ne précise ni les 4 en-têtes `x-mca-*`, ni les codes (400 vide/>200 Mio, 403 dépôt inconnu, 502 échec upload/relecture), ni que **rien n’est écrit dans `state.json`** en cas d’erreur 502.
     - **`C-035` / `C-036` (`ui-artifact` / `ui-report`, `code/mca_controller.py:2365-2425`) :** ne mentionnent ni la normalisation du nom de fichier (`[^A-Za-z0-9._-]` → `_`, max 80 car., défaut `artifact.bin`), ni le plafond de **40 artefacts** triés alphabétiquement envoyés à Forgejo (`:2410`), ni le basculement en `inconclusive` si une capture citée dans le rapport manque parmi ces fichiers (`:2414-2416`).
     - **`C-040` (`platform-pause`, `code/mca_controller.py:2217-2221`, `:2252-2260`) :** omet l’absorption d’une retenue `demo_hold` active à la pose (journalisée dans `admin_log`, sans approuver les pipelines) et le décalage de `rebase_wait.since` + réarmement de la fenêtre Renovate à la levée.
     - **`C-051` (fusion, `code/mca_controller.py:3772-3795`) :** omet la fermeture sans fusion d’une PR déjà contenue dans `main` (`before_main == sha` → `state="obsolete"`, `PATCH state=closed`, rétractation de `merged_shas`) et la suppression automatique de branche réservée aux seules branches `renovate/*` (`delete_branch_after_merge: true`).
  3. **Dérive depuis `460e1acb` (`git diff --stat 460e1acb..bba21b60 -- code/ bin/ config/`) :** MCA-393 et MCA-394 ont ajouté `gitops fast-preflight`/`fast-pause`, `gitops-lan fast-preflight`/`fast-pause`, deux scénarios de démonstration rapide (`quick_start_gitops_rapide.toml`, `quick_start_gitops_lan_rapide.toml`) et 4 commandes dans `commandes.toml` (112 → 116) ; enfin `code/mca/acceptance/outils_agent.sh:18-24` (helper contenant 6 appels `python3 -c` et un `kubectl exec`) n’est classé nulle part (à garder en outil interne ou à inclure).
- **Correction minimale proposée :**
  - Ajouter `C-059` dans `contracts.md` (section « Contrôleur en fonctionnement ») :
    > `| C-059 | Tour de réconciliation (\`reconcile_once\` / \`reconcile_loop\`) : enregistrer les baselines, exécuter \`renovate_watch\` en tête de tour, isoler les exceptions par tâche et par phase, reprendre \`ui_repair_waiver\`, abandonner un \`failure_retry\` périmé, bloquer les relances \`retrying\` et poster au plus un avis par PR pendant la Pause, expirer \`rebase_wait\`, purger preuves et volume toutes les 24 h et attendre \`POLL_SECONDS\` après chaque tour. | Partiel, phases testées séparément dans \`test_mca_controller.py\` ; ordonnancement et isolation d’un tour complet à couvrir. |`
  - Enrichir en une phrase `C-027`, `C-035`/`C-036`, `C-040` et `C-051` avec les effets ci-dessus, et noter en tête de `contracts.md` la révision de référence actualisée (ou les ajouts d’MCA-393 et MCA-394 à rattacher à `C-073`, `C-092`, `C-095`).

---

### 5. [Majeur — Q3 / Mentions de couverture] Écarts vérifiés entre les mentions de `contracts.md` et ce que prouvent les assertions

L’audit des assertions sur les contrats les plus risqués montre **plusieurs mentions justifiées** mais aussi **des surestimations, une sous-estimation et des descriptions inexactes** :

- **Exemples où la couverture annoncée est justifiée :**
  - **`C-064` (`Interface`, `code/tests/test_sonar_gate.py:90-169`) :** pleinement justifiée. Le test extrait réellement `apply_gate.py` et `gate.json` du manifeste, lance `subprocess.run([sys.executable, "-I", "-B", ...])` contre un vrai `ThreadingHTTPServer`, contrôle les codes de sortie, l’état final des portes et **l’absence d’appel d’écriture** quand la porte est déjà conforme (`:133-134`). *(Réserve mineure : `stderr` et `stdout` sont concaténés en `:159`, et `:165` asserte l’image `python:3.12-bookworm`.)*
  - **`C-065` (`Interface`, `code/tests/test_llm_preflight.py:65-160`) :** justifiée sur la frontière (vrai sous-processus + vrai `HTTPServer` + octets exacts de `Authorization` + preuve que 0 requête ne part sur en-tête invalide `:99` + non-fuite du secret). *(À noter cependant pour la portabilité Go : `:79` fusionne `stdout + stderr`, `:101` et `:113` assertent les noms d’exceptions Python `ValueError` / `URLError|ConnectionRefusedError|OSError`, et l’échec de l’appel d’outil `/chat/completions` lorsque `/models` réussit n’est pas testé.)*
  - **`C-070` (`Interface`, `code/tests/test_console_lanceur.sh:38-88`)** et **`C-110` (`Interface`, `code/tests/test_setup.sh:1-120`)** : justifiées (vrai script lancé en sous-processus avec faux outils sur `PATH` et journal d’appels vérifié).

- **Surestimations et inexactitudes constatées :**
  1. **`C-060` (surestimation — annoncé « Interne et interface ») :** `PrepareTests.test_command_line_exit_codes` (`code/tests/test_forgejo_restore.py:193-203`) **n’exécute pas la CLI en sous-processus** ; il appelle `R.main([...])` dans le même processus Python avec `contextlib.redirect_stdout`/`redirect_stderr`, et ne teste ni `inspecter` ni `finaliser`. *Correction :* `Interne` (ou `Partiel`), en précisant « aucun lancement en sous-processus ; `inspecter` et `finaliser` non couverts via `main()` ».
  2. **`C-097` (surestimation — annoncé « Interface » sans réserve) :** `DemoUiTests.test_each_human_pr_changes_only_its_intended_file` (`code/tests/test_demo_ui.py:55-64`) lance bien `ui_candidate.py` en sous-processus sur une copie, mais **seulement** sur les 4 scénarios nominaux. Aucune assertion de `code/tests/` ne vérifie les cas d’échec cités par `C-097` (marqueur ambigu, mauvais projet, scénario inconnu). *Correction :* `Partiel, Interface sur les 4 scénarios nominaux dans test_demo_ui.py ; cas de refus non couverts`.
  3. **`C-051` (preuve surestimée sur la concurrence) :** `contracts.md:67` cite `MergeRaceTests` (`code/tests/test_mca_controller.py:2833-2889`) à l’appui de « course de deux fusions ». Or `MergeRaceTests` ne teste jamais deux fusions concurrentes : il teste uniquement la course entre une fusion en cours et un appel `POST /api/main/verify` (et la rétractation de `merged_shas` en cas de refus/exception). *Correction :* remplacer « course de deux fusions » par « course entre fusion en cours et `verify-main` » (ou marquer la course de deux fusions simultanées comme **À établir**).
  4. **`C-020` (couverture morcelée non signalée) :** `AuthAndExtensionTests.test_extension_refuses_unknown_repo_and_serves_central_config` (`code/tests/test_mca_controller.py:408-437`) neutralise la signature (`core.verify_woodpecker_signature = lambda *a, **k: True`), tandis que `SignatureTests.test_roundtrip_and_tamper` (`code/tests/test_mca_core.py:708-733`) est sauté sur l’hôte (`skipTest` sans `cryptography`) et n’est exécuté que dans `code/tests/gitops_yaml_suite.py:157` (non cité en `C-020`). Le chemin combiné « route HTTP + vraie vérification Ed25519 » n’est testé nulle part. *Correction :* passer à `Partiel` et citer `gitops_yaml_suite.py`.
  5. **`C-052` (état après redémarrage non prouvé sur disque) :** `MergeResumeTests` (`code/tests/test_mca_controller.py:2891-2988`) modifie `self.T` directement en mémoire (sans `S.save()` ni relecture `core.Store(path)`) et remplace `C.wait_production` par un lambda (`:2906`). De même, `RestartTests` (`:2729-2737`, `C-010`) ne relit que 2 champs (`attempts`, `head_sha`) sans vérifier le format JSON ni les plafonds. *Correction :* passer `C-052` à `Partiel` (reprise après relecture disque et `wait_production` réel à combiner).
  6. **`C-027` (`EvidenceOwnerTests`) :** `code/tests/test_mca_controller.py:2684-2696` appelle `C.upload_evidence` directement (pas la route `/api/evidence`) et n’asserte que l’URL de destination, ni l’échec de relecture SHA-256 ni l’absence d’écriture dans `state.json`. *Correction :* le dire explicitement en `C-027`.
  7. **`C-062` (sous-estimation — annoncé « Interne ») :** `OsvDbRefreshTests` (`code/tests/test_osv_db_refresh.py:80-340`) lance `[sys.executable, "-I", SCRIPT, ...]` en vrai sous-processus avec faux `curl`, faux `renovate` et vrai verrou `fcntl.flock` inter-processus (`:316-328`). *Correction :* passer `C-062` à `Interface`.
  8. **`C-063` (mécanisme inexact) :** `code/mca/renovate/osv_db_refresh.py:403` exécute `os.execvpe(argv[1], argv[1:], env)` : le programme **remplace le processus** (équivalent Go : `syscall.Exec`), il ne fait pas un relais parent/enfant de signaux. *Correction :* remplacer « transmettre arguments, signaux et code de sortie » par « remplacer le processus par la commande cible (`exec`) avec son environnement préparé et ses arguments ».
  9. **`C-001` (précision) :** `code/tests/test_recette_helpers.sh:71` appelle déjà `validate-contract` en CLI sur les cas valides (les cas d’erreur en CLI restent à couvrir).

---

### 6. [Important — Q4 / Existant vs capacité nouvelle vs choix ouverts] Quatre frontières restent floues pour le développeur de tests

1. **OpenHands (`C-066`, `C-067`, `C-069`, `architecture.md:38`, `:61`) :**
   - Aujourd’hui, `run_repair.py` et `run_ui_agent.py` appellent `openhands.sdk.Conversation.run()` en mémoire dans le même processus Python (`code/tests/test_run_repair.py:232-243` double les modules `openhands.sdk`). Le pilotage par l’API REST/WebSocket d’`openhands-agent-server` (décision 8.2) est une **capacité nouvelle**, et la topologie (serveur éphémère par Job vs service partagé + isolation) est un **choix ouvert**.
   - Or `C-066` et `C-067` mêlent sur la même ligne la logique déterministe existante (prompt, diff depuis le commit initial, `mca-ui-test`, extraction `<report>`, attribution des captures, appels `/api/worker/*`) et le protocole moteur. Un test de comparaison Python/Go ne peut pas brancher les deux versions sur la même doublure OpenHands.
   - *Correction minimale (prête à insérer dans `C-066` / `C-067`)* : séparer explicitement « **Existant comparable Python/Go** : préparation du dépôt/tâche, prompt, calcul du diff initial, exécution des tests/captures, formatage et appels `/api/worker/*` » de « **Capacité nouvelle (8.2, choix topologique ouvert)** : pilotage d’`openhands-agent-server` par API et isolation entre tâches ».

2. **Linux autonome (`architecture.md:61`, `C-075`, `C-078`, `C-110`, `C-120`, `C-130`, `C-131`, `C-133`, `C-143`) :**
   - `C-143` isole bien le parcours Linux complet comme capacité nouvelle et `architecture.md:61` liste les choix ouverts (distribution, architectures, fournisseur de cluster, moteur LLM).
   - Mais plusieurs contrats présentés comme comportements existants à préserver contiennent des dépendances **propres à macOS** non balisées : `C-110` (`setup_mca.sh` : `sw_vers`, Rosetta, `xcode-select`, `hdiutil` `.dmg`, Homebrew), `C-120` (`resume-and-update-kiac-ips.sh`, `/etc/hosts` Mac, `kiac`), `C-130` (`lan_macs.py` : Bonjour/mDNS), `C-133` (`code/mca/tools/diagnostic_helper.py:486`, `:768-780` : `container exec <node> ctr …` couplé à Apple `container` et k3s), `C-075` (`/usr/bin/script` BSD macOS ≠ `util-linux`), `C-078` (navigateur GUI), `C-092`/`C-096` (`clonefile`/`renamex_np` vs `renameat2`).
   - *Correction minimale :* ajouter dans `contracts.md` (en tête ou dans les lignes `C-075`, `C-078`, `C-110`, `C-120`, `C-130`, `C-133`) la mention explicite « Comportement existant macOS ; équivalent Linux à spécifier après choix de l’hébergement (C-143) ».

3. **Dépendances hors ligne et empreintes d’images (`architecture.md:52`, `:59`, `C-111`, `C-142`) :**
   - La limite de la sonde `gofmt` et le choix ouvert du pilote SQLite (`modernc.org/sqlite` / `ncruces/go-sqlite3` vs CGo) sont bien posés.
   - Il manque en `C-111` le fait que `bin/offline_images_download_script_kiac_mca.sh:75`, `:544`, `:665-680` et `code/tests/test_gitops_yaml.py:32` calculent l’étiquette `src-<hash>` sur une liste fermée de fichiers Python (`Dockerfile.controller`, `controller.pip.txt`, `mca_core.py`, `mca_controller.py`) : l’adaptation des empreintes `SRC`/`SRCFILE` et du cache `GOMODCACHE` relève de la **capacité nouvelle** (`C-142`), pas d’un comportement existant mesurable en `C-111`.

4. **Lecteurs YAML (`architecture.md:36`, `:44`, `:55`, `C-011`, `C-100`) :**
   - Les documents ne mentionnent que **deux** lecteurs YAML (PyYAML 1.1 dans le contrôleur, Ruby Psych dans le Day-0).
   - Le dépôt contient en réalité **au moins quatre autres lecteurs YAML par lignes / regex** plus stricts ou ciblés :
     - `code/mca/console/lancement.py:81-106` (extraction des noms dans `config/projects.yaml`) ;
     - `code/mca/acceptance/gitops_images.py:45-64` (`parse_values_published_images` : exige indentation 2 espaces et valeurs entre guillemets doubles, rejette les clés répétées) ;
     - `code/mca/tools/governance_diff.py:55-77` (`_published` : même grammaire stricte sur `images:` et `settings:`) ;
     - `code/mca/tools/check_project_rules.py:161`, `:372-401` (sous-ensemble YAML maison pour `issues/labels.yaml` et les en-têtes `issue.md`),
     - sans compter `grep -qE '^    ui:'` dans `bin/offline_images_download_script_kiac_mca.sh:172` et l’édition par plage ligne/colonne `Psych.parse_stream` de `code/mca/acceptance/ui_timeout.rb:11-39`.
   - **Cas concret :** remplacer `gitops_images.py:45-64` ou `governance_diff.py:55-77` par un appel `go-yaml` générique accepterait un `values-published.yaml` non cité ou mal indenté que le Python rejette aujourd’hui ; et réécrire `ui_timeout.rb:38` par un dump YAML casserait `C-100` (conservation à l’octet des commentaires et du reste du fichier).
   - *Correction minimale (prête à insérer à la fin d’`architecture.md:44`) :*
     > Outre PyYAML (contrôleur) et Ruby Psych (Day-0 et édition par span dans `ui_timeout.rb`), quatre lecteurs par lignes (`console/lancement.py`, `acceptance/gitops_images.py`, `tools/governance_diff.py`, `tools/check_project_rules.py`) et un `grep` (`offline_images`) imposent des règles plus strictes ou plus ciblées. Ils ne doivent pas être remplacés silencieusement par un décodeur YAML permissif sans test de rejet équivalent.

---

### 7. [Important — Stratégie de coexistence] Tension entre « garder Python/Bash en plus de Go dans un premier temps » et l’archivage immédiat dans `legacy/`

- **Sections concernées :** `architecture.md:69` et `design.md:27-32` (« à la bascule, son Python et ses tests en boîte blanche passent dans `legacy/` », « sans sélecteur de version en exploitation »).
- **Cas concret :** la précision de l’utilisateur (*« on garde le python/bash actuel dans un premier temps en plus de go »*) implique que le code Go doit pouvoir être développé, compilé et comparé en parallèle **pendant que l’ensemble Python/Bash actuel reste en place et utilisable**, avant tout archivage dans `legacy/`. En l’état, `design.md:30-31` prescrit d’archiver le Python de chaque composant dès sa bascule individuelle, ce qui empêcherait de conserver la plateforme Python/Bash complète le temps de finir l’implémentation Go.
- **Correction minimale proposée (point à confirmer avant `migration-plan.md`) :** préciser en `architecture.md:69` que, durant toute la phase de construction et de comparaison, les exécutables Go coexistent sous `code/cmd/` et `code/internal/` sans déplacer ni altérer les entrées Python/Bash actuelles ; le moment du passage dans `legacy/` (composant par composant ou après validation globale de la version Go) sera tranché explicitement avant toute bascule.

---

## Périmètre examiné et limites de la revue

- **Effectivement examiné (en lecture seule, sans lancer de tests ni toucher au cluster) :**
  - Règles et dossier MCA-389 : `PROJECT_RULES.md`, `AGENTS.md`, `architecture.md`, `contracts.md`, `issue.md`, `design.md`, `comments.md`, `research.md`, et `git diff --stat 460e1acb..bba21b60`.
  - Code source et appelants : `code/mca_core.py` (`to_yaml`, `render_preview_files`, `Store`), `code/mca_controller.py` (fusion, promotion, rollback, reprises, `reconcile_once`/`reconcile_loop`, `evidence`, `NETPOL_GATE`, `platform_pause`, `ui_artifact`/`ui_report`/`ui_agent_status`), `code/mca/renovate/osv_db_refresh.py`, `code/mca/console/lancement.py`, `code/mca/acceptance/gitops_images.py`, `code/mca/tools/governance_diff.py`, `code/mca/tools/check_project_rules.py`, `code/mca/acceptance/ui_timeout.rb`, `code/mca/tools/diagnostic_helper.py`, `code/mca/acceptance/outils_agent.sh`, ainsi que les points d’appel dans `bin/mca-init-day0-kiac_mca.sh`, `bin/acceptance_mca.sh`, `bin/platform_mca.sh`, `bin/restore.sh` et `bin/offline_images_download_script_kiac_mca.sh`.
  - Suites de tests relues au niveau des assertions : `test_forgejo_restore.py`, `test_osv_db_refresh.py`, `test_sonar_gate.py`, `test_llm_preflight.py`, `test_mca_core.py`, `test_mca_controller.py` (classes ciblées), `test_gitops_yaml.py`, `gitops_yaml_suite.py`, `test_demo_ui.py`, `test_run_repair.py`, `test_setup.sh`, `test_console_lanceur.sh` et `test_recette_helpers.sh`.
- **Limites de la revue :**
  - Les 9 fichiers `inventory-*.md` et les suites de tests de la console Textual (`test_console_*.py`), du banc GitOps (`test_gitops_*.py/.sh`) et des autres outils (`test_lan_macs.py`, `test_platform_fleet.py`, `test_diagnostic_helper.py`, `test_check_project_rules.py`) n’ont pas été audités assertion par assertion : d’autres surestimations ou omissions locales peuvent y subsister dans les plages `C-071`–`C-080`, `C-090`–`C-096` et `C-130`–`C-136`.
  - Aucune exécution de test ni vérification sur le cluster n’a été faite (mission en lecture seule).
