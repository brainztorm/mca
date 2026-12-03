# ARGON_REVIEW — Revue technique et propositions d'améliorations du projet MCA

> **Revue externe, conservée telle quelle (21/10/2026).** Chaque remarque a été vérifiée dans le code ; le tri, les verdicts et les
> corrections d'inexactitudes sont dans [`PLAN_AND_REVIEW.md`](PLAN_AND_REVIEW.md) (tâches T46 à T55, arbitrages D14 et D15, journal du 21/10).
> **Ne pas exécuter les propositions ci-dessous directement** : suivre les fiches du plan.

- **Date de la revue** : 21 octobre 2026 (`2026-10-21`)
- **Périmètre audité** : Ensemble du dépôt MCA (`mca_core.py`, `mca_controller.py`, workers OpenHands `mca/workers/*`, scripts d'installation et d'exploitation `mca-init-day0-kiac_mca.sh`, `offline_images_download_script_kiac_mca.sh`, kit de recette `recette_mca.sh`, `remise_a_zero_mca.sh`, `tempo_test_mca.sh`, `mca/recette/*`, utilitaires `dump.sh`, `restore.sh`, `resume-and-update-kiac-ips.sh`, `teardown_mca.sh`, suite de tests `test_*.py` / `test_*.sh` et documentation).
- **État constaté lors de la revue** :
  - Branche `main` propre, alignée avec `origin/main`.
  - `./check_all.sh` : **VERT** (`EXIT=0`, **322 tests unitaires Python** en ~5,0 s, contrôles `bash -n`, `shellcheck`, tests de génération Day-0, tests du cache hors-ligne, tests du kit de recette et autotest d'hygiène du dépôt tous au vert).

---

## 1. Synthèse générale

Le projet **MCA** présente une architecture remarquablement saine et disciplinée :
1. **Séparation stricte du composant de confiance et de l'IA** : toute la logique décisionnelle est déterministe (`mca_core.py` sans dépendance externe, `mca_controller.py` comme seul propriétaire des statuts, fusions fast-forward et commits GitOps), tandis que le modèle local (via OpenHands) est confiné dans des Jobs Kubernetes jetables sans jeton Kubernetes ni identifiants Git.
2. **Qualité des garde-fous hors cluster** : la suite `./check_all.sh` couvre aussi bien la logique pure que les cas de course, la génération des manifestes YAML/JSON du script Day-0, le kit de recette et l'hygiène Git.
3. **Traçabilité exemplaire** : les documents `ARCHITECTURE_ET_DECISIONS.md`, `PLAN_AND_REVIEW.md` et `AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md` documentent précisément le pourquoi fonctionnel de chaque règle (`R1` à `R9`) et de chaque arbitrage (`D01` à `D13`).

L'analyse approfondie du code source et des scripts d'exploitation met toutefois en évidence **18 points d'amélioration concrets** (bugs latents, problèmes de concurrence et de rétention disque, angles morts de validation/sécurité, fragilités des scripts d'exploitation et écarts documentaires), tous **strictement dans le périmètre actuel du projet**.

---

## 2. Vue d'ensemble des constats et propositions

| ID | Catégorie | Sévérité | Fichier(s) principal(aux) | Résumé du problème / de l'amélioration |
|---|---|---|---|---|
| **BUG-01** | Bug fonctionnel | Moyenne | `mca_controller.py` | `purge_evidence()` utilise `time.mktime` (heure locale) au lieu de `calendar.timegm` (UTC) et ne pagine pas au-delà de 50 paquets. |
| **BUG-02** | Bug fonctionnel | Moyenne | `mca_core.py`, `mca_controller.py` | En mode accéléré (`tempo_test_mca.sh on`), `READINESS_TIMEOUT_OVERRIDE_SECONDS` n'est pas appliqué à l'étape CI `preview-ready` (qui attend toujours 300 s au lieu de 90 s). |
| **BUG-03** | Bug exploitation | Haute | `restore.sh`, `dump.sh` | `restore.sh` réimporte le dump SQLite sur une base `gitea.db` déjà peuplée et pendant que Forgejo tourne ; `dump.sh` écrit `forgejo-dump.zip` à la racine du dépôt Git. |
| **BUG-04** | Bug exploitation | Basse | `resume-and-update-kiac-ips.sh`, `mca-init-day0-kiac_mca.sh` | Nettoyage/mise à jour de `/etc/hosts` laissant `/tmp/hosts.mca` (appartenant à `root`) sur disque et sans garde `|| true` sur `grep -vE`. |
| **BUG-05** | Bug latent | Moyenne | `mca_controller.py` | `agent_files_of()` ne pagine pas `/pulls/{pr}/commits` et dépend de `c.get("files")` même lorsqu'il vient de télécharger le `.diff` complet du commit rebasé. |
| **BUG-06** | Bug validation | Moyenne | `mca_core.py`, `mca_controller.py` | `detect_downgrades()` ignore les pré-versions SemVer (`1.0.0` → `1.0.0-alpha.1` non détecté) et `validate_and_publish()` / `candidate_policy()` n'inspectent que `lockfiles[0]`. |
| **CONC-01** | Concurrence | Haute | `mca_controller.py` | Accès et mutations de `task` et `S.data` hors du verrou `S.lock` dans `escalate()`, `reconcile_once()`, `drop_closed_escalations()` et `expire_rebase_waits()`. |
| **CONC-02** | Disponibilité | Haute | `mca_controller.py` | `start_repair()` peut dormir jusqu'à 300 s (`time.sleep(10)` × 30 si Renovate tourne) et bloque tout le thread `reconcile_loop` lorsqu'il est appelé depuis `reconcile_once()`. |
| **MEM-01** | Disque & Mémoire | Haute | `mca_controller.py`, `mca_core.py` | Fuite d'espace disque sur le PVC `/var/mca-state` (les archives `bundles/*.tgz` et `ui-artifacts/` ne sont jamais purgées) et croissance infinie de `state.json` (`tasks`, `merged_shas`, `workers`, `jobs_spec`). |
| **RES-01** | Qualité code | Basse | `mca_controller.py`, `mca/recette/etat_format.py`, `test_*.py` | Descripteurs de fichiers ouverts sans gestionnaire de contexte (`with open(...)`), générant des `ResourceWarning: unclosed file` lors de `./check_all.sh`. |
| **SEC-01** | Sécurité / R2 | Moyenne | `mca_core.py` | Contournements possibles de `neutralized_tests()` (`describe.todo`, `test.todo`, `--passWithNoTests`) et fichiers de configuration de tests (`jest.config.*`, `vitest.config.*`) absents de `DEFAULT_FORBIDDEN_PATHS`. |
| **SEC-02** | Fiabilité CI | Moyenne | `mca_controller.py`, `mca_core.py` | `relaunch_lost_pipelines()` ferme puis rouvre la PR via Forgejo : si le second `PATCH` échoue, la PR reste fermée définitivement. |
| **KIT-01** | Recette (T37) | Basse | `recette_mca.sh` | `projet_retirer` supprime le dépôt Forgejo avant de mettre à jour la configuration Renovate, provoquant un Job Renovate en `Error` passager. |
| **OPS-01** | Résilience (DR-20) | Moyenne | `mca_controller.py`, `mca-init-day0-kiac_mca.sh` | Protection des PR `security` en cours de réparation lorsque Renovate ne peut plus lire sa base OSV (`osv-offline.zip`) et fait un « autoclose » destructeur. |
| **OPS-02** | Disque VM (R9) | Basse | `mca-init-day0-kiac_mca.sh` | Nettoyage ciblé des images containerd orphelines/anciennes dans les nœuds sans supprimer les images du cache hors-ligne. |
| **OPS-03** | Observabilité | Basse | `mca-init-day0-kiac_mca.sh` | Dans `--verify`, le contrôle de santé de production est codé en dur sur `demo-app-prod` au lieu d'itérer sur les projets déclarés dans `projects.yaml`. |
| **DOC-01** | Documentation | Basse | `AGENTS.md`, `README.md`, `readme_mca.md`, `PLAN_AND_REVIEW.md` | Mise à jour du compteur de tests (283 → 322 tests), de la date d'état (15/10 → 19/10+) et du statut de la fiche `T36` (`PRÊTE` → `TERMINÉE`). |
| **TEST-01** | Tests | Basse | `test_mca_controller.py` | Le contrôle AST `NoNetworkUnderLockTests` ne vérifie pas l'absence de `time.sleep` sous `S.lock` ni que `S.event` est appelé sous `S.lock`. |

---

## 3. Détail des bugs et anomalies fonctionnelles

### BUG-01 — `purge_evidence()` : confusion heure locale / UTC et absence de pagination
- **Localisation** : [`mca_controller.py`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L2597-L2608)
- **Constat** :
  ```python
  pk = fj("GET", f"/packages/{EVIDENCE_OWNER}", params={"type": "generic", "q": "mca-evidence", "limit": 50}).json()
  for p in pk:
      created = time.mktime(time.strptime(p["created_at"][:19], "%Y-%m-%dT%H:%M:%S"))
  ```
  1. Forgejo renvoie `created_at` en UTC (`...Z`). `time.mktime()` interprète son argument en **heure locale** du conteneur/hôte (avec risque d'écart d'une à deux heures ou d'anomalie lors du changement d'heure d'été/hiver). Notons que ce même piège a déjà été corrigé dans [`relaunch_lost_pipelines()`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L2713) avec `calendar.timegm(...)`.
  2. La requête ne récupère que `limit=50` sans paginer (`page=1, 2, ...`). Si plus de 50 paquets de preuves existent, les paquets au-delà du 50e ne sont pas inspectés lors d'une passe quotidienne.
- **Proposition d'amélioration** :
  - Remplacer `time.mktime(...)` par `calendar.timegm(time.strptime(p["created_at"][:19], "%Y-%m-%dT%H:%M:%S"))` (avec `import calendar` en tête de module plutôt qu'à l'intérieur de la boucle de `relaunch_lost_pipelines`).
  - Paginer la lecture des paquets génériques (ou boucler tant que des suppressions ont lieu sur une page pleine de 50 éléments).

---

### BUG-02 — `READINESS_TIMEOUT_OVERRIDE_SECONDS` non répercuté dans l'étape CI `preview-ready`
- **Localisation** : [`mca_controller.py`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L638-L676) et [`mca_core.py`](file:///Users/fire/code/projects/arm/mca/mca_core.py#L630-L716)
- **Constat** :
  - Le mode accéléré de recette (`./tempo_test_mca.sh on`) configure `READINESS_TIMEOUT_OVERRIDE_SECONDS=90` sur le contrôleur.
  - La fonction [`readiness_timeout(proj)`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L673-L676) applique bien cette surcharge lors de la promotion en production ([`wait_production`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L2431-L2434)).
  - En revanche, lorsque l'extension Woodpecker génère le pipeline de PR via [`core.render_candidate_pipeline(proj)`](file:///Users/fire/code/projects/arm/mca/mca_core.py#L708), l'étape `preview-ready` utilise directement `rt["readiness_timeout_seconds"] // 5` issu du fichier `projects.yaml` (soit `300 // 5 = 60` essais de 5 s = 5 minutes).
  - Conséquence : lors des tests de recette où une préproduction ne démarre pas, l'étape `preview-ready` attend jusqu'à 300 s au lieu de 90 s même en mode accéléré.
- **Proposition d'amélioration** :
  - Passer un délai effectif (ou une copie de `proj["runtime"]` avec `readiness_timeout_seconds = readiness_timeout(proj)`) à `core.render_candidate_pipeline(proj)` dans `woodpecker_extension`.

---

### BUG-03 — `restore.sh` et `dump.sh` : restauration SQLite sur base active et écriture dans le dépôt Git
- **Localisation** : [`restore.sh`](file:///Users/fire/code/projects/arm/mca/restore.sh#L1-L50) et [`dump.sh`](file:///Users/fire/code/projects/arm/mca/dump.sh#L1-L26)
- **Constat** :
  1. Dans `restore.sh` (lignes 39-44) :
     ```bash
     SQL_FILE=$(ls /tmp/restore/*-db.sql 2>/dev/null | head -n 1)
     if [ -n "$SQL_FILE" ] && [ -f /data/gitea/gitea.db ]; then
       sqlite3 /data/gitea/gitea.db < "$SQL_FILE" 2>/dev/null || echo "ℹ️ Base non-SQLite ou binaire sqlite3 indisponible dans le conteneur."
     fi
     ```
     - La restauration est exécutée **pendant que le serveur Forgejo est en cours d'exécution** et tient le fichier SQLite `/data/gitea/gitea.db` ouvert (avec ses fichiers `-wal` / `-shm`).
     - De plus, `gitea.db` n'est ni sauvegardé ni recréé à neuf avant `sqlite3 /data/gitea/gitea.db < "$SQL_FILE"`. Si le dump SQL ne contient pas de `DROP TABLE IF EXISTS` pour chaque table, les `CREATE TABLE` et `INSERT` échouent sur les données existantes, et `2>/dev/null` masque l'échec en affichant un message trompeur.
     - En outre, `cp -rf /tmp/restore/repos/* /data/git/repositories/` fusionne l'arborescence sans supprimer les dépôts qui auraient été créés après la prise du dump.
  2. Dans `dump.sh` et `restore.sh`, `LOCAL_DUMP="$(pwd)/forgejo-dump.zip"` dépend du répertoire courant `$(pwd)` au lieu de `$SCRIPT_DIR` (alors que `mca-init-day0-kiac_mca.sh:349` vérifie `$SCRIPT_DIR/forgejo-dump.zip`).
- **Proposition d'amélioration** :
  - Utiliser `SCRIPT_DIR` et accepter un chemin optionnel en argument (`LOCAL_DUMP="${1:-$SCRIPT_DIR/forgejo-dump.zip}"`).
  - Dans `restore.sh` :
    - Construire la nouvelle base SQLite dans un fichier temporaire (`rm -f /tmp/restore/new.db && sqlite3 /tmp/restore/new.db < "$SQL_FILE"` sans masquer `stderr`), supprimer `/data/gitea/gitea.db-wal` et `/data/gitea/gitea.db-shm`, remplacer `/data/gitea/gitea.db` par `/tmp/restore/new.db`, puis redémarrer immédiatement le déploiement.
    - Remplacer proprement le contenu de `/data/git/repositories` et `/data/git/gitea-repositories` au lieu de faire un simple `cp -rf` additif.

---

### BUG-04 — `resume-and-update-kiac-ips.sh` et `mca-init-day0-kiac_mca.sh` : gestion de `/etc/hosts`
- **Localisation** : [`resume-and-update-kiac-ips.sh`](file:///Users/fire/code/projects/arm/mca/resume-and-update-kiac-ips.sh#L45-L49) et [`mca-init-day0-kiac_mca.sh`](file:///Users/fire/code/projects/arm/mca/mca-init-day0-kiac_mca.sh#L735-L760)
- **Constat** :
  - Les deux scripts écrivent un fichier temporaire `/tmp/hosts.mca` à l'intérieur d'un `sudo sh -c "..."` sans le supprimer à la fin (`rm -f /tmp/hosts.mca`). Ce fichier reste donc dans `/tmp` avec l'utilisateur `root:wheel`.
  - Si `/etc/hosts` ne contient que les lignes filtrées, `grep -vE` retourne le code `1` : ajouter `|| true` évite tout effet de bord si `sh` est appelé avec `-e`.
- **Proposition d'amélioration** :
  - Ajouter `|| true` après `grep -vE ... > /tmp/hosts.mca` et terminer la commande par `rm -f /tmp/hosts.mca`.

---

### BUG-05 — `agent_files_of()` : pagination et extraction directe depuis le `.diff`
- **Localisation** : [`mca_controller.py`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L304-L326)
- **Constat** :
  ```python
  for c in fj("GET", f"/repos/{repo}/pulls/{pr}/commits", params={"limit": 50}).json():
      sha = c.get("sha") or ""
      mine = any(sha.startswith(s) for s in shas)
      if not mine and signatures and ((c.get("commit") or {}).get("author") or {}).get("name") == PUBLISHER_NAME:
          r = fj("GET\", f\"/repos/{repo}/git/commits/{sha}.diff\", ok=(200, 404))
          mine = r.status_code == 200 and core.diff_signature(r.text) in signatures
      if mine:
          files.update(f["filename"] for f in (c.get("files") or []))
  ```
  - Lorsque le commit de l'IA a été rebasé et est reconnu via l'empreinte de son diff (`r.text`), le contrôleur a déjà le diff complet en mémoire, mais continue de lire `c.get("files")`. Si l'API Forgejo omet `files` sur certaines réponses de `/pulls/{pr}/commits`, `agent_files_of()` renvoie `[]` et la PR Renovate réparée est escaladée à tort.
- **Proposition d'amélioration** :
  - Utiliser `core.diff_files(r.text)` dès lors que `r` a été récupéré (et en repli si `c.get("files")` est absent pour un commit identifié par son SHA).

---

### BUG-06 — `detect_downgrades()` : gestion des pré-versions SemVer, des tags non chiffrés et des lockfiles multiples
- **Localisation** : [`mca_core.py`](file:///Users/fire/code/projects/arm/mca/mca_core.py#L145-L180) et [`mca_controller.py`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L753-L761), [`validate_and_publish`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L1210-L1220)
- **Constat** :
  1. `_ver_tuple(v)` (`mca_core.py:145`) extrait uniquement les trois premiers entiers `(\d+)(?:\.(\d+))?(?:\.(\d+))?`.
     - Passer d'une version finale `1.2.3` à une pré-version `1.2.3-alpha.1` donne `(1, 2, 3)` dans les deux cas : la rétrogradation n'est pas détectée.
     - Remplacer une version chiffrée (`^4.18.2`) par un tag non chiffré (`latest`, `*`) ou une URL Git renvoie `na = None`, ce qui court-circuite `if na and nb and na < nb:` et laisse passer la modification.
  2. Dans `candidate_policy()` (`mca_controller.py:754`) et `validate_and_publish()` (`mca_controller.py:1214`), seul `proj["lockfiles"][0]` est inspecté.
- **Proposition d'amélioration** :
  - Enrichir `_ver_tuple(v)` pour distinguer une version stable `(major, minor, patch, 1)` d'une pré-version `(major, minor, patch, 0)`, et traiter le passage d'une version chiffrée (`nb is not None`) à une spécification non chiffrée (`na is None`) comme une anomalie dans `detect_downgrades()`.
  - Itérer sur tous les fichiers de `proj.get("lockfiles", [])`.

---

## 4. Concurrence, Verrouillage (`S.lock`) et Gestion de l'État Durable

### CONC-01 — Lectures et écritures de `S.data` / `task` en dehors de `S.lock`
- **Localisation** : [`mca_controller.py`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L439-L460), [`drop_closed_escalations`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L1802-L1805), [`reconcile_once`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L2627-L2630)
- **Constat** :
  - Le contrôleur exécute simultanément le thread `reconcile_loop`, des threads de promotion/fusion (`start_flight`), des threads `handle_failure` et les workers du pool de threads FastAPI.
  - Dans [`escalate()`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L449-L454) :
    ```python
    def escalate(task, reason, detail=""):
        task["state"] = "escalated"
        task["stop_reason"] = reason
        S.event(task, "escalated", reason=reason)
        S.save()
    ```
    Les mutations de `task["state"]`, `task["stop_reason"]` et `task["history"]` (via `S.event`) sont faites **hors verrou** avant que `S.save()` ne prenne `S.lock`. Si un autre thread appelle `S.save()` au même instant (`json.dump(self.data, f)`), Python peut lever `RuntimeError: dictionary changed size during iteration` ou sérialiser un état incohérent.
  - Dans `reconcile_once()` (ligne 2629), `drop_closed_escalations()` (ligne 1804) et `expire_rebase_waits()` (ligne 443), `list(S.data["tasks"].values())` est évalué sans `with S.lock:`.
- **Proposition d'amélioration** :
  - Protéger les mutations de `escalate()` par `with S.lock:`.
  - Prendre `with S.lock: tasks = list(S.data["tasks"].values())` au début de `reconcile_once()`, `drop_closed_escalations()` et `expire_rebase_waits()`.

---

### CONC-02 — Blocage de la boucle de réconciliation par `start_repair()` (attente de Renovate jusqu'à 300 s)
- **Localisation** : [`mca_controller.py`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L1077-L1101) et [`reconcile_once()`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L2657-L2665)
- **Constat** :
  - Dans `start_repair()` :
    ```python
    add_label(repo, pr, STOP_UPDATING_LABEL)
    for _ in range(30):
        if not renovate_running():
            break
        time.sleep(10)
    ```
  - Lorsque `start_repair()` est appelé depuis `reconcile_once()` (pour une tâche en `retry-fix` ou `queued-fix`) pendant qu'un Job Renovate est actif, `reconcile_once()` dort jusqu'à **5 minutes** dans cette boucle, puis exécute un `git clone` synchrone.
  - Pendant toute cette durée, la boucle de réconciliation du contrôleur est figée : les préproductions expirées ne sont pas nettoyées, le témoin Renovate n'est pas mis à jour et les autres tâches en attente ne progressent pas.
- **Proposition d'amélioration** :
  - Si `renovate_running()` est vrai dans `start_repair()`, poser l'étiquette `stop-updating`, placer la tâche en `queued-fix` (ou `retry-fix` avec `retry_at = int(time.time()) + 15`) en conservant `pending_failure = failure` (sans consommer de tentative ni d'`infra_retries`) et retourner immédiatement.

---

### MEM-01 — Fuite d'espace disque sur le PVC `/var/mca-state` et croissance non bornée de `state.json`
- **Localisation** : [`mca_controller.py`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L1107-L1116), [`ui_artifact`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L1472-L1486) et [`mca_core.py`](file:///Users/fire/code/projects/arm/mca/mca_core.py#L1168-L1220)
- **Constat** :
  1. **Fichiers sur le PVC `/var/mca-state` (limité à 1 Gi)** :
     - Chaque appel à `start_repair()` crée une archive `/var/mca-state/bundles/{repo}-{pr}-{sha}.tgz`.
     - Chaque exécution d'agent UI (phase 2) écrit des captures dans `/var/mca-state/ui-artifacts/...`.
     - **Aucun code ne supprime jamais ces fichiers**, ni après la fin du Job worker, ni dans `purge_evidence()`, ni lors d'un `forget-project`. Sur une exploitation continue, le PVC de 1 Gi finira saturé (`No space left on device`), empêchant `S.save()` d'écrire `state.json.tmp`.
  2. **Croissance de `state.json`** :
     - Dans chaque tâche, `task["jobs_spec"][name]` conserve les journaux d'échec (`logs`, jusqu'à 12 Ko) et le diff de la PR (`update_diff`, jusqu'à 20 Ko) pour chaque tentative. Une fois le worker consommé (`rec["consumed"] = True`), ce bloc `jobs_spec` volumineux reste indéfiniment dans `state.json`.
     - `S.data["merged_shas"]` et les tâches anciennes de `S.data["tasks"]` ne sont jamais élagués.
- **Proposition d'amélioration** :
  - Supprimer le fichier `spec["bundle"]` dès que le worker a rendu son rapport dans `worker_patch()` (ou lorsqu'il est déclaré perdu dans `reconcile_once()`), et supprimer le dossier `ui-artifacts` correspondant après l'envoi des preuves dans `ui_report()`.
  - Dans `purge_evidence()`, nettoyer également les fichiers de `/var/mca-state/bundles` et `/var/mca-state/ui-artifacts` dépassant la durée de rétention.
  - Dans `forget_project()`, supprimer les bundles disque associés au projet oublié.
  - Alléger `task["jobs_spec"][jname]` après consommation du Job (retirer `logs` et `update_diff`) et borner `S.data["merged_shas"]` (ex. conserver les 1 000 derniers SHAs).

---

### RES-01 — Ouvertures de fichiers sans bloc `with` (`ResourceWarning` visibles dans `./check_all.sh`)
- **Localisation** :
  - [`mca_controller.py`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L1206-L1216) (`validate_and_publish`)
  - [`mca/recette/etat_format.py`](file:///Users/fire/code/projects/arm/mca/mca/recette/etat_format.py#L92) (`main`)
  - [`test_mca_controller.py`](file:///Users/fire/code/projects/arm/mca/test_mca_controller.py#L340) (et lignes `1650`, `1668`, `2806`, `2818`, `2854`, `2855`)
  - [`test_run_ui_agent.py`](file:///Users/fire/code/projects/arm/mca/test_run_ui_agent.py#L33)
- **Constat** :
  - L'exécution de `./check_all.sh` émet plusieurs `ResourceWarning: unclosed file <_io.TextIOWrapper ...>` provenant de `open(...).read()`, ` open(...).write(...)` et `json.load(open(...))` appelés sans gestionnaire de contexte `with`.
- **Proposition d'amélioration** :
  - Remplacer ces appels par `pathlib.Path(...).read_text()` / `write_text()` ou par des blocs `with open(...) as f:`, ce qui supprime tous les `ResourceWarning` de la suite de tests et garantit la fermeture immédiate des descripteurs dans le contrôleur.

---

## 5. Sécurité, Garde-fous de l'Agent IA et Résilience CI/CD

### SEC-01 — Renforcement de `neutralized_tests()` et des chemins interdits par défaut
- **Localisation** : [`mca_core.py`](file:///Users/fire/code/projects/arm/mca/mca_core.py#L19-L41) et [`mca_core.py`](file:///Users/fire/code/projects/arm/mca/mca_core.py#L131-L143)
- **Constat** :
  1. `DEFAULT_FORBIDDEN_PATHS` protège `.woodpecker.yml`, `Dockerfile*`, `k8s/**`, `helm/**`, `argocd/**`, `gitops/**`, `.git/**` et `mca/**`, mais n'inclut pas par défaut les fichiers de configuration des exécutants de tests (`jest.config.*`, `vitest.config.*`, `playwright.config.*`, `.mocharc*`, `ava.config.*`). Si un contrat de projet autorise `*.js` dans `agent_modifiable` sans lister explicitement `jest.config.js` dans `paths.forbidden`, un agent pourrait modifier la configuration du runner de tests.
  2. `SKIP_PATTERNS` dans `neutralized_tests(diff)` détecte `.skip(`, `it.todo(`, `xit(`, `xdescribe(`, `(test|it|describe).only(`, `--testPathIgnorePatterns`, `|| true` et `exit 0`, mais ne détecte pas `describe.todo(`, `test.todo(`, ni l'ajout de `--passWithNoTests`.
- **Proposition d'amélioration** :
  - Ajouter `jest.config.*`, `vitest.config.*`, `playwright.config.*`, `.mocharc*` à `DEFAULT_FORBIDDEN_PATHS` dans `mca_core.py`.
  - Étendre `SKIP_PATTERNS` à `(?:it|test|describe)\.todo\s*\(` et `--passWithNoTests`.

---

### SEC-02 — `relaunch_lost_pipelines()` : sécuriser le basculement `closed` → `open`
- **Localisation** : [`mca_controller.py`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L2693-L2730)
- **Constat** :
  ```python
  try:
      fj("PATCH", f"/repos/{repo}/pulls/{pr}", json={"state": "closed"}, ok=(200, 201))
      fj("PATCH", f"/repos/{repo}/pulls/{pr}", json={"state": "open"}, ok=(200, 201))
  except UpstreamError as exc:
      log.warning("relance de %s#%s impossible : %s", repo, pr, exc)
  ```
  - Si le premier `PATCH` (`closed`) réussit mais que le second (`open`) échoue à cause d'une erreur transitoire de Forgejo (`500`, `502`, timeout, `405`), la PR reste **fermée** sans avoir été fusionnée ni escaladée, et ne sera plus jamais reprise par `relaunch_lost_pipelines()` (qui ne requête que `state=open`).
- **Proposition d'amélioration** :
  - Entourer le second `PATCH` (`state: "open"`) d'une boucle de réessai (ex. 3 tentatives avec court délai, comme pour `MERGE_RETRIES`) afin de garantir que toute PR fermée par le contrôleur pour rejouer le webhook est systématiquement rouverte.
  - À moyen terme (comme évoqué dans la fiche T29), permettre aussi dans `woodpecker_extension` de servir le pipeline `candidate` lorsqu'un pipeline `manual` est déclenché via l'API Woodpecker sur une branche de PR ouverte (`branch != proj["default_branch"]`), ce qui éviterait complètement de fermer/rouvrir la PR sur Forgejo.

---

### KIT-01 (T37) — `recette_mca.sh` : ordre des opérations dans `projet_retirer`
- **Localisation** : [`recette_mca.sh`](file:///Users/fire/code/projects/arm/mca/recette_mca.sh#L172-L214) (et fiche `T37` / `R7` de `PLAN_AND_REVIEW.md`)
- **Constat** :
  - Lorsqu'on exécute `./recette_mca.sh projet retirer <nom>`, le script supprime d'abord le dépôt dans Forgejo (ligne 188 : `fj DELETE "/repos/$ADMIN_USER/$N"`) et ne met à jour `mca-validated-projects` et `renovate-config` qu'à la ligne 203.
  - En mode accéléré (où Renovate s'exécute toutes les minutes), un Job Renovate démarrant entre les lignes 188 et 203 tente de lire le dépôt tout juste supprimé et échoue avec `Repository has unknown error`, faisant échouer le contrôle Renovate de `--verify` pendant ~1 minute.
- **Proposition d'amélioration** :
  - Déplacer la mise à jour de `mca-validated-projects` et de `renovate-config` (ainsi que la suspension du CronJob si plus aucun projet n'est validé) **au tout début** de `projet_retirer`, avant les appels réseau de suppression dans Woodpecker, SonarQube et Forgejo.

---

### OPS-01 (DR-20 / R6) — Protection des PR de sécurité ouvertes quand la base OSV de Renovate est injoignable
- **Localisation** : [`mca_controller.py`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L1726-L1789) et [`mca-init-day0-kiac_mca.sh`](file:///Users/fire/code/projects/arm/mca/mca-init-day0-kiac_mca.sh#L951-L974)
- **Constat** :
  - Comme observé en recette réelle le 15/10 (`DR-20`), lorsque `github.com` est temporairement injoignable, Renovate ne parvient pas à télécharger `osv-offline.zip`, considère qu'il n'y a plus d'alerte OSV active et **ferme lui-même (`- autoclosed`) toutes ses PR `security` ouvertes**, détruisant le travail de réparation de l'IA en cours.
  - Bien que `T34` ait ajouté la détection de cet état (`status = "degraded"` dans `renovate_watch()`), rien n'empêche Renovate de fermer les PR au passage suivant tant que la panne réseau dure.
- **Proposition d'amélioration** :
  - Lorsque `renovate_watch()` détecte `cause = renovate_database_problem(newest)` (`status == "degraded"`), poser préventivement l'étiquette `stop-updating` sur les PR Renovate ouvertes des projets gérés (ou suspendre temporairement le CronJob jusqu'au rétablissement de l'accès), ou inclure `osv-offline.zip` dans le cache hors-ligne si l'on souhaite une autonomie complète vis-à-vis de `github.com`.

---

### OPS-02 (R9) — Nettoyage sûr des images `containerd` orphelines sur les nœuds
- **Localisation** : [`mca-init-day0-kiac_mca.sh`](file:///Users/fire/code/projects/arm/mca/mca-init-day0-kiac_mca.sh#L458-L473)
- **Constat** :
  - Au fil des pipelines `build-image` et des rechargements d'images locales (`--reload-controller`), chaque nœud accumule dans `containerd` d'anciennes images candidates `forgejo.local/ci-admin/<projet>:pr*` et d'anciens digests `<none>` (environ 10 Go constatés sur `worker-1` lors de `T35`).
  - `crictl rmi --prune` a été écarté à juste titre car il supprimerait les images du cache hors-ligne non utilisées à l'instant T (comme `mca-repair-node:v1` ou `renovate`).
- **Proposition d'amélioration** :
  - Dans `trim_nodes()` (avant d'exécuter `fstrim -v /host`), supprimer uniquement via `ctr -n k8s.io images rm` :
    1. Les références `forgejo.local/ci-admin/*:pr*` des préproductions terminées ;
    2. Les images sans étiquette (`<none>`) qui n'appartiennent pas aux digests de `offline-images/images.txt`.
  - Cela libère les blocs dans `rootfs.ext4` juste avant le `fstrim`, maximisant l'espace disque rendu au Mac.

---

### OPS-03 — `--verify` : contrôle de santé de la production limité en dur à `demo-app`
- **Localisation** : [`mca-init-day0-kiac_mca.sh`](file:///Users/fire/code/projects/arm/mca/mca-init-day0-kiac_mca.sh#L2430-L2442)
- **Constat** :
  - À la fin du mode `verify`, le script vérifie uniquement `if kc get ns demo-app-prod >/dev/null 2>&1; then ...`. Si un autre projet est déclaré dans `projects.yaml` (ou si `DEMO_ENABLED=0`), la santé de sa production (présence d'au moins 1 pod prêt et image épinglée par `@sha256:`) n'est pas contrôlée par `--verify`.
- **Proposition d'amélioration** :
  - Boucler sur `for P in $(project_names); do` en lisant le namespace (`project_field "$P" '.gitops.production_namespace'`) et le workload (`project_field "$P" '.gitops.workload'`) depuis `projects.json` au lieu de coder en dur `demo-app-prod` et `demo-app`.

---

## 6. Cohérence Documentaire et Suite de Tests

### DOC-01 — Synchronisation des compteurs de tests, dates et statuts de fiches
- **Localisation** :
  - [`AGENTS.md`](file:///Users/fire/code/projects/arm/mca/AGENTS.md#L58)
  - [`README.md`](file:///Users/fire/code/projects/arm/mca/README.md#L12)
  - [`readme_mca.md`](file:///Users/fire/code/projects/arm/mca/readme_mca.md#L3) et [`§7`](file:///Users/fire/code/projects/arm/mca/readme_mca.md#L329)
  - [`ARCHITECTURE_ET_DECISIONS.md`](file:///Users/fire/code/projects/arm/mca/ARCHITECTURE_ET_DECISIONS.md#L256)
  - [`PLAN_AND_REVIEW.md`](file:///Users/fire/code/projects/arm/mca/PLAN_AND_REVIEW.md#L518)
- **Constat** :
  - Les documents ci-dessus indiquent encore `283 tests` (état du 15/10/2026), alors que les tâches `T38` à `T42` du 19/10/2026 ont porté la suite à **322 tests unitaires Python** (tous exécutés par `./check_all.sh`).
  - Dans `PLAN_AND_REVIEW.md` (§6, ligne 518), la fiche **T36** (*« le commentaire d'escalade `candidate-policy` ne nomme pas le fichier interdit »*) est toujours affichée avec le statut `PRÊTE`, alors qu'elle a été implémentée dans [`mca_controller.py`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L2076-L2078), couverte par `test_policy_escalation_comment_lists_the_refused_files` et validée en réel sur le cluster le 15/10/2026 à 17:00 (comme attesté dans `AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md` §6, ligne 135).
- **Proposition d'amélioration** :
  - Mettre à jour le nombre de tests (`322 tests`) dans `AGENTS.md`, `README.md`, `readme_mca.md`, `MANUEL_ADMINISTRATEUR.md` et `ARCHITECTURE_ET_DECISIONS.md`.
  - Passer le statut de la fiche `T36` à `TERMINÉE` dans `PLAN_AND_REVIEW.md`.

---

### TEST-01 — Extension du contrôle statique AST (`NoNetworkUnderLockTests`)
- **Localisation** : [`test_mca_controller.py`](file:///Users/fire/code/projects/arm/mca/test_mca_controller.py) (classe `NoNetworkUnderLockTests`)
- **Constat** :
  - Le test statique AST vérifie qu'aucun bloc `with S.lock:` n'appelle (directement ou transitivement) un client réseau (`fj`, `wp`, `sonar`, `git`, `requests`, `BATCH`, `CORE`, `CUSTOM`).
  - Il ne vérifie pas l'absence de `time.sleep(...)` sous `S.lock`, ni que les fonctions qui appellent `S.event(...)` en dehors de `Store` le font bien sous `S.lock`.
- **Proposition d'amélioration** :
  - Ajouter `time.sleep` à la liste des appels interdits sous `S.lock` dans `NoNetworkUnderLockTests`, et ajouter un contrôle statique vérifiant que tout appel à `S.event(...)` dans `mca_controller.py` se trouve à l'intérieur d'un bloc `with S.lock:`.

---

## 7. Feuille de route recommandée (par ordre de priorité)

1. **Priorité 1 — Fiabilité du contrôleur et prévention de saturation disque (court terme, sans changement d'architecture)** :
   - **CONC-01** : Protéger `escalate()` et les itérations sur `S.data["tasks"]` par `with S.lock:`.
   - **CONC-02** : Remplacer l'attente bloquante `time.sleep(10)` × 30 dans `start_repair()` par une remise en file (`retry-fix` à +15 s) lorsque `renovate_running()` est vrai.
   - **MEM-01** : Supprimer les archives `/var/mca-state/bundles/*.tgz` après usage et les purger dans `purge_evidence()`.
   - **BUG-01 & RES-01** : Corriger `time.mktime` → `calendar.timegm` dans `purge_evidence()` et fermer proprement les fichiers avec `with open(...)`.
2. **Priorité 2 — Exploitation, sauvegarde/restauration et recette** :
   - **BUG-03** : Fiabiliser `restore.sh` (remplacement propre de `gitea.db`, visibilité des erreurs SQL) et `dump.sh`.
   - **BUG-02** : Appliquer `readiness_timeout(proj)` au calcul des itérations de `preview-ready`.
   - **KIT-01 (T37)** : Mettre à jour `renovate-config` avant de supprimer le dépôt Forgejo dans `recette_mca.sh projet retirer`.
   - **SEC-02** : Réessayer l'appel `PATCH state=open` dans `relaunch_lost_pipelines()`.
3. **Priorité 3 — Durcissement des politiques, disques VM et synchronisation documentaire** :
   - **SEC-01, BUG-05, BUG-06** : Durcir `DEFAULT_FORBIDDEN_PATHS`, `neutralized_tests()`, `detect_downgrades()` et le repli `.diff` de `agent_files_of()`.
   - **OPS-01, OPS-02, OPS-03** : Nettoyage ciblé des images candidates `containerd` avant `fstrim`, boucle multi-projets dans `--verify`, protection des PR `security` lors d'une panne de base OSV.
   - **DOC-01 & TEST-01** : Aligner les compteurs de tests (`322 tests`), marquer `T36` terminée et enrichir `NoNetworkUnderLockTests`.
