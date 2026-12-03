# Relevé factuel des scripts shell (hors tests, hors Day-0) — chantier « tube migration »

Méthode et limites (honnêteté) : lecture en entier des petits scripts (`restore`, `dump`, `console`, `check_all`, `reset`, `resume`, `pace`, `image_archive`, `console_venv`, `diagnostic`, `outils_agent`, `ui_governance`, `ui_bench`, `bench_check`, `governance_scenario`, `governance_steps`, `mca-browser-install`, `platform_folder` partiel). Pour les gros (`acceptance`, `setup`, `offline_images`, `platform`, `gitops.sh`) : en-têtes, analyse des arguments, exhaustivité des appels à Python par `grep -n python` + `grep -n controller_exec_py`, lecture de chaque site d'appel, mais PAS de lecture ligne à ligne de tout le corps. Les comptes de fonctions, traps, outils sont des `grep` (indicatifs). Les chiffres de lignes de Python en ligne sont comptés entre l'ouverture et le terminateur du heredoc (±1). « Tests » = scripts/modules de `code/tests/` qui MENTIONNENT le nom du fichier (grep du nom) : à vérifier s'ils lancent ou sourcent réellement.

Fait transversal important : `bin/acceptance_mca.sh` SOURCE le Day-0 (`acceptance_mca.sh:138-141`, `MCA_SOURCE_ONLY=1`) puis `gitops.sh` (`:139`) ; `bin/platform_mca.sh` SOURCE `acceptance_mca.sh` avec `RECETTE_SOURCE_ONLY=1` (`platform_mca.sh:64`). Donc `platform` → `acceptance` → Day-0 forment UNE chaîne de fonctions partagées (kc, fj, wp, gitc, controller_exec_py, yaml2json…). `yaml2json` est défini dans le Day-0 avec **Ruby** (`mca-init-day0-kiac_mca.sh:680`, `ruby -ryaml -rjson`) et est utilisé par `acceptance` (9 lignes) et `ui_governance.sh` (8) ; `ui_governance.sh` appelle aussi `ruby ui_timeout.rb` (`:11,:37,:59`). Ruby n'est pas Python mais est un autre contrat d'interpréteur.

Fait transversal 2 : tous les `controller_exec_py` exécutent `kubectl exec deploy/mca-controller -c controller -- python3 -c …` : ils supposent que l'image du contrôleur contient `python3`, que le pod expose `127.0.0.1:8000` et que l'environnement du pod porte `MCA_API_TOKEN` (le jeton ne sort jamais du cluster : `acceptance_mca.sh:531`). `restore.sh` utilise l'image du contrôleur comme image du pod d'aide (`restore.sh:108`) et y exécute `python3 /tmp/forgejo_restore.py`. Un contrôleur Go « distroless » casserait ces deux contrats.

---

## bin/acceptance_mca.sh (1580 lignes)
- Rôle : kit de recette (projets de démonstration, pannes provoquées, retenues, mode accéléré, remise à zéro, état, GitOps, UI MCA-62). Lancé par : utilisateur, console (catalogue `commandes.toml`, `releve.py:212,266`), `bin/pace_mca.sh:18,39`, `bin/reset_mca.sh:21`, `bin/platform_mca.sh:64,71` (source + exécution), `bin/mca-init-day0` (à vérifier : `--remove-project`, cf. en-tête `:11`).
- Interface (`case` final, `acceptance_mca.sh:1498-1580` ; usage `:2-62`) : `project list|add NOM|remove NOM|remove-declared NOM` ; `status [NOM] [--json]` ; `renovate run` ; `fault NOM on|off`, `fault status|off --all` (via `panne`) ; `hold NOM set|pipelines|renovate|approve|open GATE|release|status` ; `fast on|off|status` ; `reset` ; `check-clean [T0]` ; `quit` ; `scheduled-end SECONDES` ; `gitops status [--json]|prepare [--check]|finish|remove` (délégué à `gitops.sh:329`) ; `gitops-lan …` (exec Python, `:114-118`) ; `ui-governance enable|shorten|disable SHA|restore SHA` ; `ui-candidate nominal|duplicate|inspection-N|inconclusive` ; `ui-activate-ci [--check]` ; `ui-quickstart [--open-issue N]` ; `mcs-ui-proof [--check|--open-issue N]` ; `-h|--help` ; autre → usage, code 2.
- Variables lues : `CONFIRM_RECETTE` (`:29,35,1140…`), `CONFIRM_GITOPS_REMOVE` (`:39`), `RECETTE_SOURCE_ONLY` (défaut 0, `:75`), `RECETTE_DIR` (`:128`), `PROJECTS_CONFIG_FILE` (`:145`), `PANNE_WAIT_SECONDS` (120, `:410`), `RECETTE_ATTENTE_SECONDES` (1, `:1121`), `RECETTE_SONAR_ATTENTE_SECONDES` (300, `:810`), `RECETTE_ARRET_RENOVATE_SECONDES` (60, `:651`), `MCA_MCS_UI_PROMO_STEP_S` (2, `:1411`), `EVIDENCE_OWNER`, `CLUSTER_NAME`/`KUBE_CONTEXT` (repli lus dans `config/mca.env` par `sed`, `:120-121`) ; exporte `MCA_SOURCE_ONLY=1`, `ENV_FILE`, `SECRETS_FILE`, `WOODPECKER_TOKEN_FILE`, `NO_PROXY`, `MCA_FORGEJO_TOKEN`, `MCA_IMAGE_UI_RUNNER`, `MCA_MCS_UI_SNAPSHOT`.
- Codes : 0 succès/idempotent ; 1 NO-GO ou `die` (`:144`, en-tête `:12`) ; 2 usage/refus (`:101,:106`, gitops `:334`) ; 3 = « geste humain » du bootstrap gitops-lan (en-tête `:46`, produit par le Python, à vérifier) ; piège `ERR` → `on_error` renvoie le code d'origine (`:142-143`).
- Sorties machine : `status --json` (JSON construit par `jq -nc` `:1500-1507`, puis re-formaté par `etat_format.py … --json` `:1508`) lu par la console (`releve.py:212`) ; `hold` : JSON du contrôleur (`retenue_api`) ; `check-clean`/`project remove` : « GO »/« NO-GO » + code 1.
- APPELS À PYTHON :
  - T1 `:117` `exec python3 -I "$RACINE/code/mca/acceptance/gitops_lan.py" "$@"` (après `shift` de `gitops-lan` ; sortie et code = ceux du script ; sans capture).
  - T1 `:1463` `R="$(python3 -I …/etat_format.py --pr-commentaires "$2" 2>/dev/null)" || R=""` : sortie = numéros de PR séparés par espaces, parcourus par `for NUM in $R` (filtrés chiffres seuls) ; code testé (vide si échec).
  - T1 `:1508` (2 sites, même ligne) `python3 -I …/etat_format.py "$F" [--json]` : mise en forme du JSON d'état, sortie = la sortie utilisateur.
  - T1 `:1541` `python3 -I …/ui_quickstart.py --platform "$CLUSTER_NAME" --context "$CTX" --gateway "$TRAEFIK_LB_IP" --owner "$ADMIN_USER" --model "$OMLX_UI_MODEL" --omlx-url "$OMLX_BASE_URL" --key-file "$OMLX_API_KEY_FILE" "$@"` ; env `MCA_FORGEJO_TOKEN` exporté ; code propagé (ERR trap).
  - T1 `:1561` `python3 -I …/mcs_ui_proof.py` (mêmes options) `|| exit $?` ; env `MCA_IMAGE_UI_RUNNER`, `MCA_MCS_UI_SNAPSHOT`.
  - T3 (wrapper `:146` `controller_exec_py`, `kc -n mca-system exec deploy/mca-controller -c controller -- python3 -c "$C" "$@"`) — 10 usages : `:272` (1 ligne : GET `/healthz`, imprime `.accelerated`, `| tail -1`) ; `:275` et `:769` (1 ligne : GET `/healthz`, seul le code compte, via `wait_for … 120`) ; `:400` (9 lignes : `socket.getaddrinfo` de api.osv.dev et github.com → `up|down|partiel`, capturé, `|| echo inconnu`) ; `:532` (1 ligne : GET `/api/state` avec `Bearer $MCA_API_TOKEN`, imprime le JSON, c'est `state_json`) ; `:555` et `:1429` (1 ligne : imprime une variable d'environnement du pod : `MCA_IMAGE_UI_RUNNER` ; `EVIDENCE_OWNER`/`CONTROLLER_USER`) ; `:748` (3 lignes : POST `/api/admin/forget-project` {project, reason}, sortie JSON capturée puis `jq -e .forgotten`) ; `:895` (3 lignes : même POST, sortie jetée, code testé) ; `:1286` (8 lignes, `retenue_api` : POST `/api/admin/demo-hold` {project, action[, porte]} ; en cas d'erreur HTTP imprime le corps et `sys.exit(1)`).
  - Interpréteur : `python3 -I` (PATH) pour les T1 ; `python3` (sans -I) dans le pod pour les T3.
- Autres outils : kubectl (via `kc`, ~80 appels), jq (~80), git, curl, ruby (via `yaml2json`), npm (1), Day-0 (exécuté : `"$DAY0" --add-project` `:906`), `pace_mca.sh`, `platform_mca.sh`.
- Complexité : 109 fonctions ; `set -Eeuo pipefail` ; traps : `ERR` (`:143`), `EXIT` (`:679` `renovate_reprise_sortie; cleanup`, `:703`), plus `trap - ERR` dans des substitutions (`:555,604,1553`) ; aucun `&`/`wait` ; idiome tableau vide sous `set -u` `${RECETTE_ARGS[@]+…}` (`:140`) ; ré-analyse de YAML par Ruby, manipulation du fichier `config/projects.yaml` par marqueurs `# --- recette:NOM ---` (shell) ; pas de heredoc de manifestes dominant ; aucune mention « bash 3.2 ».
- Tests : `test_recette_helpers.sh`, `test_confirmations_destruction.sh`, `test_plateforme.sh`, `test_gitops_{remove,status}.sh`, `test_governance*.sh`, `test_platform_{folder,owner}.sh`, nombreux `test_console_*.py`, `test_gitops_lan*.py`, `test_ui_{governance,bench}.py`, `test_recette_etat.py`, etc. (grep du nom).

## bin/setup_mca.sh (1008 lignes)
- Rôle : installation en une commande (Homebrew, outils, console, téléchargements, oMLX, cache d'images, Day-0, `--finalize`, `--verify`, Pause). Lancé par : utilisateur ; `teardown_mca.sh:53,106…` et `platform_mca.sh:203,393` ne le lancent pas (messages) — à vérifier ; console (tests `test_console_*`).
- Interface (`:994-1008`) : (aucun) = installer ; `--check` ; `-h|--help` ; autre → usage, code 2 ; plus d'un argument → code 2. Variables : `CONFIRM_SETUP` (`:495`), `MCA_DAY0_SCRIPT`, `MCA_SCRIPT1`, `MCA_CONSOLE_SCRIPT`, `MCA_PLATEFORME_SCRIPT` (`:22-25`), `MCA_BREW_PREFIX`, `MCA_DOWNLOADS_LIST/DIR`, `MCA_APPLICATIONS_DIR`, `MCA_CONTAINER_UNINSTALL`, `MCA_LLM_PREFLIGHT` (`:41`), `MCA_SETUP_RAPPORT`, `MCA_SETUP_ATTENTE_OMLX` (120), `MCA_SETUP_PAUSE_RECHARGE` (10), `MCA_SETUP_DISQUE`, `MCA_SETUP_SOURCE_ONLY` (`:994`), `OMLX_API_KEY_FILE`, `OMLX_PORT`. Code : 0 installé/go ; 1 sinon ; 2 option inconnue (en-tête `:10`). Sortie machine : fichier compte rendu `.local/state/setup-report.txt` ; marque `.local/state/omlx-preflight-ok`. Lit des sorties machine : `platform_mca.sh status --json | jq -r .etat/.dernier_etat` (`:259,:267`), `console --verifier` (`:148`), `Day-0 --verify` (code, `:892`), `--finalize-check` (`:879`).
- APPELS À PYTHON :
  - T1 `:812` `SORTIE="$(env -u OMLX_API_KEY OMLX_BASE_URL=http://127.0.0.1:$OMLX_PORT/v1 OMLX_API_KEY_FILE=… python3 "$PREFLIGHT" 2>&1)"` (`PREFLIGHT` = `code/mca/workers/llm_preflight.py`) ; code testé (`if`), sortie affichée seulement si échec ; pose la marque sur succès.
  - T2 `:130` `python3 -c 'import sys; sys.exit(sys.version_info < (3, 10))'` (1 ligne : test de version ≥ 3.10 ; code seul).
  - T2 `:380` `python3 -c 'import sys; print("%d.%d" % sys.version_info[:2])'` (1 ligne : version « X.Y » pour un message).
  - Sondes de version (pas de code Python) : `version_de python3 --version` `:555,:935`.
  - Interpréteur : `python3` PATH (sans -I). Textes d'aide mentionnent `python3 …llm_preflight.py` (`:406,:743`).
- Autres outils : brew (25 mentions), container, kiac, helm, crane, curl, shasum, kubectl, jq, git, stat, sudo (message), plateforme/console/Day-0/script 1 (scripts).
- Complexité : 123 fonctions ; `set -Eeuo pipefail` ; `trap` ×1 ; ni `&` ni verrou ; ~17 lignes sed/awk/grep -o d'analyse de texte (ex. `config/Brewfile` lu par shell `outils_minimums` `:583`, `mca.env` par `valeur_env` `:61`), comparaison de versions en shell (`version_ge`), modification des réglages oMLX ; essais à blanc `--check` miroir de l'installation (logique dupliquée). Aucune mention « bash 3.2 ».
- Tests : `test_setup.sh`, `test_plateforme.sh`, `test_platform_{folder,owner}.sh`, `test_console_confirmations.py`, `test_gitops_lan*.py`, etc.

## bin/offline_images_download_script_kiac_mca.sh (774 lignes) — « script 1 »
- Rôle : prépare le cache d'images `.local/offline-images/` (pull, build via `container build`, archives, charts Helm, sommes). Lancé par : `setup_mca.sh:866` (`action_script1`), utilisateur, cycle court, Day-0 (le réfère : `mca-init-day0:135,136,854`), `bench_check.sh` (source).
- Interface (`:12-23`) : `--delete-builder` ; `--only controller` (autre valeur → code 2) ; `-h|--help` ; inconnue → code 2. Variables : `PULL_TIMEOUT` (240), `STRICT_DRIFT` (1), `BUILD_UI_RUNNER` (1), `TMP_ROOT`, `TMPDIR`, `MCA_SOURCE_ONLY` (`:383`, charge sans exécuter), `MCA_IN_DIAGNOSE`. Sorties machine : fichiers `images.txt` (REF⇥ARCHIVE⇥DIGEST-ARM64), `versions.lock` (lignes `SRC`/`LOCALIMAGE`), manifeste, sommes — lus par `diagnostic.sh`, `bench_check.sh`, Day-0. Code : 0, 1 (échec), 2 (option).
- APPELS À PYTHON :
  - T1 (module) `:425` `(cd "$RACINE" && PYTHONPATH=code/tests python3 -m unittest test_mca_core > "$TMP_ROOT/ut/log" 2>&1)` ; code testé (`! …` → affiche le log, « tests unitaires en échec », `exit 1`).
  - Contrats de fichiers Python (copie/empreinte, pas d'exécution) : liste des sources Python dans les empreintes de build `:75,77,79` (`mca_core.py`, `mca_controller.py`, `mca_worker_common.py`, `run_repair.py`, `llm_preflight.py`, `run_ui_agent.py`, `mca_ui_test.py`) et copies dans le contexte de build `:545-554` ; image de base `docker.io/library/python:3.12-bookworm` (`:116,154`) ; prérequis `python3` dans la liste (`:393`) ; `grep --include='*.py'` des dérives `:latest` (`:435,504`). → une migration Go change ces listes.
  - Python en ligne : aucun ; pod/conteneur : aucun.
- Autres outils : container (≈29 lignes), kiac, helm (14), jq, crane, npm, shasum, tar, curl, git, `diagnostic.sh` via `platform_mca.sh diagnose` (`:400-406`), `image_archive.sh` (sourcé `:279`).
- Complexité : 23 fonctions ; `set -Eeuo pipefail` ; traps `ERR` (`:202`) et `EXIT` (`:203`) ; chien de garde en arrière-plan `with_timeout` (`&`, `kill`, `wait`, `pkill`, `:230-250`) car macOS n'a pas `timeout` ; 1 heredoc de manifeste (`sonar.yaml` `:463`) ; rendu Helm et analyse `jq`/`sed`/`grep -o` ; aucun « bash 3.2 » signalé.
- Tests : `test_download_script_helpers.sh`, `test_day0_generation.sh`, `test_setup.sh`, `test_bench_check.sh`, `test_governance.sh`, `test_lancer_controles.py`, `test_carte_des_tests.py`, `test_console_*`.

## bin/platform_mca.sh (716 lignes)
- Rôle : porte unique des états (pause/production/test/arrêtée), diagnostic, parc. Lancé par : utilisateur, console (`releve.py:254`, `commandes.toml`), `setup_mca.sh:259,917…`, `dump.sh`/`restore.sh` (`ensure-started`), `gitops.sh:362` (`start`), `offline_images…:400` (`diagnose`).
- Interface (`:3-24`, `case` `:693-714`) : `status [--json [--work]]` ; `diagnose [--json] [--for=quick-start|quick-start-gitops|quick-start-gitops-lan] [--peer]` (validation stricte `:36-48`) ; `fleet status|ensure-started|restore …` (→ Python) ; `pause` ; `production` ; `stop` ; `stop-and-reset` ; `force-stop` ; `start [--for-test|--for-pause]` ; `ensure-started "raison"` ; `-h|--help`. Variables : `CONFIRM_PLATEFORME` (`:19,312`), `MCA_RECETTE_SCRIPT` (`:71`), `MCA_REPRISE_SCRIPT` (`:583`), `MCA_FLEET_RESTORE` (`:381`), `MCA_PEER_NAME/CONTEXT/DIR`, `MCA_GOVERNANCE_SCOPE` (local), `MCA_OWNER_TRACE`, `PLATEFORME_ATTENTE_{ARRET,API,ARGO,PRETS}_SECONDES` (120/180/240/600), `PLATEFORME_PAS_SECONDES` (3). Codes : 127 copie partielle (`:32,:35`) ; 2 argument invalide/identité refusée ; 1 NO-GO voulu de `start` (`:709`) ; 130/143 par trap (`:542-543`) ; sinon celui de `fleet` (exec Python).
- Sorties machine : `status --json` (`etat_releve` `:86`, clés `etat, dernier_etat, depuis, geste, fin_test_prevue, test_coupe, source, travail_en_cours, place_a_rendre_go, gouvernance, gouvernance_autre, reseau_local, identite…`, `:98,:160-190`) lu par setup (`jq .etat`), console (`releve.py`) ; `fleet … --json` (Python) ; `diagnose --json` (Python via `diagnostic.sh`).
- APPELS À PYTHON :
  - T1 `:54` `exec python3 "$SCRIPT_DIR/../code/mca/tools/platform_fleet.py" --root "$SCRIPT_DIR/.." "$@"` (sans `-I`, après `shift` de `fleet` ; garde `exit 127` si le fichier manque `:31`) ; sortie/code = ceux du Python.
  - T3 `:136` (4 lignes : GET `/api/state`, compte les tâches dont `promotion.state ∈ {committing, waiting}` ; capturé, `|| true`) ; `:249` (4 lignes : GET `/api/state` → âge en heures de `renovate.osv_db.published|installed`, capturé) ; `:263` et `:510` (1 ligne : `/healthz` → `.paused`, `| tail -1`, comparé à `"True"`).
  - `diagnose` passe par `diagnostic.sh` → `diagnostic_helper.py` (voir ce fichier).
- Autres outils : kubectl/kc (35+), kiac (10), container, jq (56 lignes), curl, sudo (message), shells `resume-and-update-kiac-ips.sh`, `acceptance_mca.sh` (source + exec), `mca-init-day0` (source indirecte).
- Complexité : 32 fonctions ; `set -Eeuo pipefail` ; 6 `trap` (`ERR` `:68`, `EXIT` `:541`, `INT`/`TERM` `:542-543`, `trap - EXIT ERR` `:530`) ; machine à états (pause/production/test/arrêtée/coupure) reconstruite depuis ConfigMap/fichier Mac/déduction ; analyse JSON par `jq` partout ; idiome `${PLATEFORME_ARGS[@]+…}` (`:65`) ; sourcing en cascade (cf. fait transversal) ; aucun « bash 3.2 ».
- Tests : `test_plateforme.sh`, `test_platform_{folder,owner}.sh`, `test_backup_restore.sh`, `test_confirmations_destruction.sh`, `test_gitops_{remove,status}.sh`, `test_lan.sh`, `test_mac_hosts.sh`, `test_setup.sh`, `test_platform_fleet.py`, nombreux `test_console_*.py`.

## bin/teardown_mca.sh (362 lignes)
- Rôle : désinstalle (cluster, contextes, jeton, `/etc/hosts`, 2 fichiers propres). Lancé par : utilisateur, `reset_mca.sh:92` (`CONFIRM_DESTROY=… MCA_TEARDOWN_SANS_RESTE=1`), console.
- Interface (`:56-75`) : `--purge-images`, `--check`, `--purge-all` (retiré → code 2), `-h|--help`. Variables : `CONFIRM_DESTROY` (`:304`, = nom du cluster), `MCA_TEARDOWN_SANS_RESTE` (`:132`), `MCA_DAY0_SCRIPT`, `MCA_MAC_HOSTS_FILE`, `MCA_APPLICATIONS_DIR`, `MCA_BREW_PREFIX`, `MCA_CONTAINER_UNINSTALL`, `MCA_GITOPS_TEARDOWN_OPERATION`, `MCA_GITOPS_TEARDOWN_PARENT_OPERATION`, `MCA_GITOPS_OWNER_PURGE`, `OMLX_API_KEY_FILE`. Codes : 0 ; 1 (refus de confirmation, hosts restants, fichier non effaçable) ; 2 (option retirée, identité). Sortie machine : aucune.
- APPELS À PYTHON :
  - T2 `:261` `python3 - "$RACINE" <<'PYMETA'` (≈19 lignes, `inventaire_peer_gitops` : lit `.local/state/gitops-test.json`, valide schéma/chemins par regex, imprime 4 lignes d'inventaire ; refus = `SystemExit`, code testé `|| exit 2` `:285`).
  - T2 `:331` `python3 -I - "$RACINE" "$CLUSTER_NAME-ui" <<'PYTHON' || RC=1` (≈5 lignes : `sys.path.insert(code/mca/console)` puis `from navigateurs import retirer_profil` → appelle une fonction du code Python du projet).
  - Interpréteurs : `python3` sans -I (`:261`) ; `python3 -I` (`:331`).
- Autres outils : container (≈21 mentions), kiac, kubectl, brew (messages), du, `Day-0 --destroy` (`:318`), `source gitops.sh` (`:320`).
- Complexité : 15 fonctions ; `set -Eeuo pipefail` ; aucun trap/verrou/arrière-plan ; confirmation par saisie du nom ; gestion de fichiers privés (suppression conditionnelle, avertissements). Aucun « bash 3.2 ».
- Tests : `test_confirmations_destruction.sh`, `test_gitops_remove.sh`, `test_platform_{folder,owner}.sh`, `test_console_{execution,confirmations}.py`.

## bin/restore.sh (224 lignes)
- Rôle : restaure Forgejo par remplacement complet (aperçu, sauvegarde de sécurité, arrêt, pod d'aide, redémarrage, retour arrière). Lancé par : utilisateur, console.
- Interface (`:30-38`) : `[FICHIER.zip] [--oui]`, `-h|--help`, option inconnue → `die` (code 1). Variables : `KUBE_CONTEXT`, `FORGEJO_NAMESPACE` (forgejo), `GITOPS_REPO`, `RESTORE_HELPER_UID` (1000), `RESTORE_READY_TIMEOUT` (300s), `RESTORE_HELPER_IMAGE`, `MCA_PLATEFORME_SCRIPT`, `MCA_PLATEFORME_ASSUREE` (exporté 1), `TMPDIR`. Codes : 0 ; 1 (`die`) ; 2 (identité/démarrage). Pas de sortie machine (une ligne « Données remplacées : $SUMMARY » issue du Python).
- APPELS À PYTHON (T3, fichier du projet copié puis exécuté DANS un pod) : pod d'aide `forgejo-restauration` (image = celle du contrôleur `:108`, `command: ["sleep","3600"]`, PVC de Forgejo monté sur `/data`) ; copie `kc cp -c aide code/forgejo_restore.py → /tmp/forgejo_restore.py` (`:162`) ; `helper_run` `:164` `kc -n "$NS" exec -c aide "$HELPER" -- python3 /tmp/forgejo_restore.py "$@" --data /data --repos "$REPOS_ROOT"` ; sites : `:190` `helper_run preparer --zip /tmp/mca-restauration.zip` (sortie capturée dans `SUMMARY`, code testé : échec → Forgejo relancé, données intactes) ; `:204` `helper_run annuler >/dev/null` (retour arrière). Sous-commandes du Python (argparse, `forgejo_restore.py:203-230`) : `preparer`, `annuler` (à vérifier).
- Autres outils : kubectl (via `kc`), unzip, git, awk, sed, comm, cmp, `dump.sh` (sauvegarde de sécurité), `platform_mca.sh ensure-started`.
- Complexité : 12 fonctions ; `set -euo pipefail` (sans -E) ; traps `EXIT` ×2 (`:49` nettoyage du dossier de travail, `:134` `on_exit` selon `STAGE` = avant/arret/echange/redemarrage/fini) ; pod d'aide généré par heredoc YAML (`:150-160`) ; machine à états + retour arrière ; aucun « bash 3.2 ».
- Tests : `test_backup_restore.sh`, `test_kube_context.sh`, `test_platform_{folder,owner}.sh`, `test_console_{execution,confirmations}.py`.

## bin/console_mca.sh (131 lignes)
- Rôle : lanceur de la console (Textual) et de ses modes texte/JSON ; installe/contrôle `.local/venv-console/`. Lancé par : utilisateur, `setup_mca.sh:148,627,904`, `console_venv.sh` (`--installer`, `:73`).
- Interface (`:115-131`) : (aucun) = écran Textual ; `--installer [--forcer]` ; `--verifier` ; `recette …` (arguments transmis à `console.py`, ex. `quick-start|quick-start-gitops|quick-start-ui|quick-start-mcs-ui --fil|--json [--repondre-oui] [--pas-a-pas] [--rejeu DOSSIER]`) ; `-h|--help` ; option inconnue → 2. Pas de variable `MCA_*` lue par lui (chemins fixes `.local/venv-console`, `config/requirements-console.txt`, `code/mca/console/console.py`, `:19-21`). Codes : `--verifier` 0=GO/1=NO-GO (`:111`) ; 1 (python3 absent, console absente, venv absent) ; 2 (option inconnue). Sortie machine : mode `recette … --json` = JSON Lines produit par `console.py`.
- APPELS À PYTHON :
  - T1 `:122` `exec python3 "$CONSOLE" "$@"` (mode `recette`, Python du système, sans venv, `$@` = `recette …`).
  - T1 `:130` `exec "$VENV/bin/python" "$CONSOLE" "$@"` (écran, venv).
  - T2 `:88` `"$VENV/bin/python" -c 'import importlib.metadata as m; import textual; print(m.version("textual"))'` (1 ligne ; capturé, échec → exit 1) ; T2 `:102` idem sans import de textual, `|| true`, comparé à la version épinglée.
  - Outillage Python (pas du code Go-able) : `python3 -m venv "$VENV"` `:83` ; `"$VENV/bin/python" -m pip install --require-hashes --only-binary :all: -r "$REQS"` `:86` ; `python3 --version` `:82,99`.
- Autres outils : awk (lecture de `requirements-console.txt`), git (non), pip. Heredoc d'aide (texte).
- Complexité : 8 fonctions ; `set -Eeuo pipefail` ; sans trap ; faible.
- Tests : `test_console_lanceur.sh`, `test_console_venv.sh`, `test_setup.sh`, `test_console_fil.py`, `test_console_confirmations.py`, `test_carte_des_tests.py`.

## bin/check_all.sh (98 lignes)
- Rôle : lance tous les contrôles hors cluster ; construit la liste et délègue à `lancer_controles.py`. Lancé par : utilisateur/agent, console (tests).
- Interface (`:17-28`) : `--sequentiel`, `--no-auto-container`, `--cible`, `-h|--help` ; inconnue → 2. Variables (documentées) : `MCA_CHECK_PROCESSUS`, `MCA_TESTS_ASYNCIO_DEBUG`, `MCA_CHECK_AUTO_CONTAINER`, `MCA_CARTE` (lues par le Python, à vérifier). Codes : 0 vert ; 1 prérequis Python < 3.11 (`:30-33`) ; 2 option inconnue ; sinon code du Python. Sortie machine : sorties de contrôles filtrées par `tail -1 | grep -q "RÉUSSISSENT"` (`:67-92`) — contrat de dernière ligne des tests shell.
- APPELS À PYTHON :
  - T2 `:30` `python3 -c 'import sys; assert sys.version_info >= (3, 11)'` (1 ligne ; code testé).
  - T1 `:98` `exec python3 code/mca/tools/lancer_controles.py "${ARGS[@]}" "${CONTROLES[@]}"` ; options passées : `--racine`, `--sequentiel`, `--no-auto-container`, `--cible`, `--prepare-console`, `--echec-prealable`, `--scripts …`, `--shell "LIBELLÉ" 'commande'`, `--modules "LIBELLÉ" mod…`, `--ecran "LIBELLÉ" "$PWD/.local/venv-console/bin/python" test_console_ui` ; code = celui du Python.
  - Données Python : liste `MODULES_PYTHON` (≈40 noms de modules de test, `:46-50`) ; interpréteur du venv passé en argument (`:96`).
- Autres outils : bash -n, shellcheck (si présent), tous les `code/tests/test_*.sh`.
- Complexité : 1 fonction (`step`) ; `set -uo pipefail` ; sans trap (le `grep trap` ne trouve que « bootstrap ») ; le script est surtout une table de configuration.
- Tests : `test_check_all_cibles.py`, `test_lancer_controles.py`, `test_shell_inventory.py`, `test_check_project_rules.py`, `test_console_execution.py`, `test_mca_controller.py`.

## bin/reset_mca.sh (96 lignes)
- Rôle : remise à zéro : `acceptance` (recette) ou `platform` (supprime et réinstalle). Lancé par : utilisateur, console (`deroule.py:47,80`, scénarios toml), Day-0 (mention `:5712`).
- Interface (`:88-96`) : `acceptance`, `platform`, `all` (retiré → 2), `-h|--help`, autre → 2. Variables : `CONFIRM_RESET` (nom du cluster, `:33`), `CONFIRM_RECETTE` (=1), `CONFIRM_DESTROY` (posé pour l'enfant), `MCA_RECETTE_SCRIPT`, `MCA_TEARDOWN_SCRIPT`, `MCA_DAY0_SCRIPT`, `CLUSTER_NAME`. Codes : 0 ; 1 refus ; 2 usage ; `platform` rend le code du `--verify` final. Pas de sortie machine.
- APPELS À PYTHON : aucun. Lit `CLUSTER_NAME` dans `config/mca.env` par `sed` (`:30`).
- Autres outils : `acceptance_mca.sh reset` (exec), `teardown_mca.sh`, `Day-0`, `--finalize`, `--verify`.
- Complexité : 6 fonctions ; `set -Eeuo pipefail` ; sans trap ; faible.
- Tests : `test_confirmations_destruction.sh`, `test_recette_helpers.sh`, `test_platform_{folder,owner}.sh`, `test_console_*.py`.

## bin/resume-and-update-kiac-ips.sh (82 lignes)
- Rôle : reprise du cluster après redémarrage du Mac (`kiac resume`, renommage du contexte, attente de la Gateway, `/etc/hosts`). Lancé par : `platform_mca.sh:583` (`MCA_REPRISE_SANS_VERIF_FORGEJO=1`), Day-0 (`:5839`), console (`deroule.py:352`), utilisateur.
- Interface : aucun argument propre (`platform_owner_guard … "$@"` `:13`). Variables : `CLUSTER_NAME`, `KUBE_CONTEXT` (l'environnement l'emporte sur `mca.env`, `:15-22`), `MCA_DAY0_SCRIPT`, `MCA_REPRISE_SANS_VERIF_FORGEJO`, `MCA_ETAT_FICHIER`, `TRAEFIK_LB_IP` (exporté vers le Day-0 `--update-hosts`). Codes : 0 ; 1 (API/Gateway injoignable après 150 essais, IP absente) ; 2 (identité) ; `/etc/hosts` non mis à jour = simple avertissement. Sortie machine : aucune.
- APPELS À PYTHON : aucun. Lit `config/mca.env` par `.` (source, `:18`) ; test `grep -q '"arretee": *true'` sur le JSON d'état du Mac (`:78`, analyse JSON par grep).
- Autres outils : kiac, container, kubectl, curl, awk, `Day-0 --update-hosts`.
- Complexité : 0 fonction (script linéaire) ; `set -euo pipefail` ; boucles d'attente (`until`, `for seq`) ; sans trap.
- Tests : `test_plateforme.sh`, `test_kube_context.sh`, `test_platform_{folder,owner}.sh`, `test_console_deroule.py`.

## bin/pace_mca.sh (56 lignes)
- Rôle : porte d'entrée du tempo : délègue à `acceptance_mca.sh fast`. Lancé par : utilisateur, console (scénarios), `reset_mca.sh:83` (texte).
- Interface (`:35-44`) : (aucun) = présentation + `fast status` ; `on|off` (→ `exec "$RECETTE" fast on|off`) ; `status` ; `-h|--help` ; autre → 2. Variable : `MCA_RECETTE_SCRIPT`. Codes : ceux de `acceptance … fast`. Pas de sortie machine.
- APPELS À PYTHON : aucun.
- Autres outils : aucun propre. Complexité : 2 fonctions (heredocs de texte) ; `set -Eeuo pipefail` ; trivial.
- Tests : `test_recette_helpers.sh`, `test_day0_generation.sh`, `test_platform_{folder,owner}.sh`, `test_console_*.py`.

## bin/dump.sh (50 lignes)
- Rôle : sauvegarde complète de Forgejo (`forgejo dump` dans le pod, rapatriement, vérification, remplacement atomique). Lancé par : utilisateur, `restore.sh` (sauvegarde de sécurité), console, Day-0 (`:928,5770`).
- Interface : `[FICHIER.zip]`, `-h|--help` ; `-*` → `die` (1). Variables : `KUBE_CONTEXT`, `FORGEJO_NAMESPACE`, `MCA_PLATEFORME_ASSUREE`, `MCA_PLATEFORME_SCRIPT`. Codes : 0 ; 1 (`die`) ; 2 (démarrage/identité). Pas de sortie machine (fichier zip produit).
- APPELS À PYTHON : aucun (`forgejo dump` est exécuté dans le pod Forgejo, pas Python).
- Autres outils : kubectl (`kc`), unzip, grep, du, `platform_mca.sh ensure-started`. Complexité : 2 fonctions ; `set -euo pipefail` ; sans trap (fichier `.partiel` puis `mv`) ; faible.
- Tests : `test_backup_restore.sh`, `test_confirmations_destruction.sh`, `test_kube_context.sh`, `test_console_*.py`.

## code/mca/acceptance/gitops.sh (950 lignes) — SOURCÉ (pas de `set`, pas de shebang d'usage direct)
- Rôle : MCA GitOps (observation, préparation jusqu'au GO, remise en état, retrait) ; la logique est surtout du Python en ligne. Chargé par : `acceptance_mca.sh:123,139` (source), `teardown_mca.sh:320` ; `gitops_runtime` est appelée par `gitops_prepare.py:661` (le Python rappelle ce shell en enfant isolé, à vérifier).
- Interface (`gitops_command` `:329-387`) : `status` | `status --json` | `prepare` | `prepare --check` | `finish` | `remove` ; autre → usage, code 2. Variables : `CONFIRM_GITOPS_REMOVE` (`:344-350`), `CONFIRM_DESTROY` (`:685,697`), `MCA_PLATEFORME_SCRIPT`, `MCA_PLATFORM_DIR`, `MCA_PEER_NAME/CONTEXT/DIR`, `MCA_GITOPS_OWNER_TTY`, `MCA_GITOPS_OWNER_PURGE`, `MCA_LAN_COMPUTERS`, `GOVERNANCE_CHECK_TIMEOUT_S` (300), `MCA_SOURCE_ONLY`, `MCA_GOVERNANCE_SCOPE`. Codes : 0, 1 (NO-GO), 2 (refus/usage/identité). Sorties machine : `gitops status --json` = JSON `{schema_version:1, installation, peer, phase, can_prepare, blockers[], resources, images_alignment}` (`:280-282`, code 1 si l'observation échoue) ; `gitops_runtime` imprime `{schema_version:1, operation, invocation_id, platform, context, directory, verified:true}` (`:947`) ; `gitops_prepare_transaction` rend du JSON capturé puis `jq -e '.phase == "ready"'` (`:381`).
- APPELS À PYTHON (T2, tous `python3` sans `-I`) :
  - `:4` `gitops_observe` : `python3 - <6 args> <<'PY'` ≈ 277 lignes (`:6-282`) ; observe réservation, dépôts, ressources (`vm_stat`/mémoire), inventaire ; charge `code/mca/acceptance/gitops_images.py` par `runpy.run_path` (`:267`) ; imprime le JSON ci-dessus ; `sys.exit(exit_code)`.
  - `:309` `gitops_lan_return_save` : `python3 - "$path" "$CLUSTER_NAME" "$current" "${MCA_LAN_COMPUTERS:-}" "${MCA_PEER_NAME:-}" <<'PYCODE'` ≈ 15 lignes (`:311-325`) ; écrit atomiquement `.local/state/gitops-lan-return.json` (tempfile).
  - `:400` `gitops_prepare_transaction` : `MCA_GITOPS_OWNER_TTY=… python3 - <6 args + opération> <<'PY'` ≈ 372 lignes (`:402-773`) ; verrou `fcntl.flock(LOCK_EX|LOCK_NB)` (`:590`), fichiers d'état atomiques, `subprocess.check_output` (timeout 20 s, `:470,481`), `uuid`, charge `gitops_prepare.py` par `runpy.run_path` (`:620`) puis appelle `module['lifecycle'](…)` ; opérations : `prepare|finish|remove|reset|reserve|cache|finalize|teardown` (`:389-395`) ; code de sortie = `rc`.
  - `:797` `gitops_proof_diff` : `python3 -c '…' "$1" "$2"` ≈ 16 lignes, entrée = `git diff` sur stdin, valide par regex un diff d'un fichier/une ligne ; code 0/1 (`SystemExit(1)`).
  - Dans le Python en ligne, dépendance à d'autres fichiers du projet : `gitops_images.py`, `gitops_prepare.py`.
- Autres outils : jq (28 lignes), kubectl/kc, kiac/container (`platform_owner_probe`, `container system status` `:360`), git, curl via `fj`, `platform_mca.sh start`.
- Complexité : 13 fonctions mais ≈ 680 lignes sur 950 sont du Python en ligne (heredoc entre apostrophes) ; verrou fichier géré dans le Python (`fcntl`) ; sous-shells `( … )` pour isolation de portée (`gitops_lan_return_save`, `gitops_runtime`), redéfinition de fonctions en sous-shell (`governance_check() { …; }; governance_follow self`) = injection de dépendances shell ; pagination d'API et filtres jq longs (`gitops_cleanup_proofs`) ; aucun trap ; aucun « bash 3.2 ».
- Tests : `test_gitops_prepare.sh`, `test_gitops_remove.sh`, `test_gitops_status.sh`, `test_gitops_prepare_parts.py`, `test_ui_governance.py`, `test_console_confirmations.py`.

## code/mca/acceptance/ui_governance.sh (154 lignes) — SOURCÉ
- Rôle : PR de gouvernance du banc `clone-mca62` (enable/shorten/disable/restore). Chargé par `acceptance_mca.sh:1527-1529`. Interface : fonction `ui_governance OP [SHA]` (`:68`) ; OP ∈ enable|disable|shorten|restore (sinon retour 2). Variables : celles du kit (`ADMIN_USER`, `TMP_ROOT`, `RECETTE_DIR`…), `MCA_OWNER_TRACE`. Codes : 0, 1, 2. Sortie : lignes `PR repo#N : action=… sha=… base=…`, `Gouvernance appliquée sur clone-mca62 : action=… sha=… main=…` (lisibles par la console/tests, à vérifier).
- APPELS À PYTHON : `controller_exec_py` T3 ×2 : `:57` `print(os.environ.get('MCA_IMAGE_UI_RUNNER', ''))` ; `:58` `print(os.environ['AGENT_TIMEOUT_SECONDS'])` (1 ligne chacun, capturés, code testé). **Ruby** (hors Python) : `ruby …/ui_timeout.rb shorten|restore|raw|read` `:11,:37,:59`.
- Autres outils : jq (19), git (9), `yaml2json` (Ruby), curl via `fj`/`gitc`.
- Complexité : 6 fonctions dont une (`ui_governance`) de ≈ 90 lignes en sous-shell `( … )` ; comparaisons git/jq/yaml imbriquées ; sans trap ; sans `set` propre.
- Tests : `test_ui_governance.py`.

## code/mca/acceptance/ui_bench.sh (89 lignes) — SOURCÉ
- Rôle : garde de propriété du banc, activation CI, PR candidate. Chargé par `acceptance_mca.sh:105`. Interface : `ui_bench_owner`, `ui_bench_activate [--check]`, `ui_bench_pr`, `ui_bench_candidate SCÉNARIO`. Codes 0/1/2.
- APPELS À PYTHON : T1 `:75` `python3 -I "$RACINE/code/mca/acceptance/ui_candidate.py" "$work" "$scenario" || return 1` (modifie le clone ; code testé) ; T3 `:67` `controller_exec_py "import os; print(os.environ['AGENT_TIMEOUT_SECONDS'])"` (1 ligne, valeur numérique comparée).
- Autres outils : jq, git, curl (via `fj`). Complexité : 4 fonctions ; sous-shells ; pagination d'API ; sans trap. Tests : `test_ui_bench.py`, `test_ui_governance.py`, `test_demo_ui.py`.

## code/mca/acceptance/outils_agent.sh (28 lignes) — SOURCÉ à la main (console : `commandes.toml:926`, `catalogue.py:23`)
- Rôle : fonctions d'agent de recette (PR, attentes, relevés horodatés). Définit `A="ci-admin:ChangeMe123!"` (mot de passe de laboratoire par défaut) et écrit dans `/tmp/t22/journal.log`.
- Interface : fonctions `pr_create, pr_state, pr_commits, pr_comments, task_state, wait_pr, wait_prod, prod_image, log`.
- APPELS À PYTHON : T2 `:18` (JSON `{head, base, title}` par `json.dumps`) ; T2 `:19` (extrait `p["number"]`) ; T2 `:21` (`merged|state` + étiquettes) ; T2 `:22` (liste de commits) ; T2 `:23` (commentaires) ; tous `python3 -c`, 1 ligne chacun, entrée `curl` sur stdin ; T3 `:24` `k -n mca-system exec deploy/mca-controller -c controller -- python3 -c "…/api/state…"` (`task_state`).
- Autres : curl, git, kubectl, base64. Complexité : 11 fonctions ; pas de trap ; usage `eval "$CMD"` (`pr_create`). Tests : aucun test mentionnant ce fichier (grep).

## code/mca/tools/platform_folder.sh (441 lignes) — SOURCÉ par presque tous les scripts
- Rôle : identité du dossier et garde de propriété (reçu `.local/state/platform-installation.json`, trace du cluster, adoption, peer géré). Chargé par `acceptance, setup, teardown, restore, dump, console, reset, resume, pace` (ligne `source … platform_folder.sh`), `bench_check.sh`.
- Interface : fonctions `platform_folder_load RACINE`, `platform_owner_{check read|mutate|start|install, guard, reserve, publish, adopt, probe, matches, save, receipt, managed_guard, creation, teardown_peer, operation}`. Variables : `CONFIRM_ADOPT` (`:215,290`), `MCA_PEER_NAME`, `MCA_PLATFORM_DIR`, `MCA_FOLDER_HOSTS_FILE`, `MCA_FOLDER_KEY_FILE`, `MCA_OWNER_TRACE`… Codes : 0/1/2 (≈ 87 `return|exit` numériques). Sorties : reçu JSON écrit en local ; message d'erreur sur stderr.
- APPELS À PYTHON (T2, `python3` sans -I) : `:384` `platform_owner_teardown_peer` : `python3 - "$MCA_PLATFORM_DIR" "${MCA_GITOPS_TEARDOWN_OPERATION:-}" <<'PY'` ≈ 29 lignes (lit trois JSON d'état avec contrôles de liens symboliques/inode, vérifie `os.kill(pid, 0)` et `ps -p … -o lstart=` pour prouver le processus propriétaire ; code 2 si refus) ; `:418` `platform_owner_operation` : `python3 - "$MCA_PLATFORM_DIR" "$1" "$2" <<'PY'` ≈ 21 lignes (même vérification du verrou).
- Autres outils : kubectl, kiac, container, jq (17), uuidgen, git rev-parse, sed (lecture de `mca.env`), awk.
- Complexité : 24 fonctions ; `&` ×1 ; pas de `set`, pas de trap ; relecture de `config/mca.env` par `sed` regex (`:8-11`) ; logique de sécurité (symlinks, liens physiques, identités) ; aucun « bash 3.2 ». Tests : `test_platform_folder.sh`, `test_platform_owner.sh` et ≈ 15 autres.

## code/mca/tools/governance_steps.sh (232 lignes) — SOURCÉ par le Day-0 si `MCA_PAS_A_PAS_DIR` posée (`mca-init-day0:56`)
- Rôle : pas à pas des commandes de gouvernance (publication d'événements, attente d'acquittement). Interface : `governance_step`, `governance_step_prove_pr`, `…_ci`, `…_merged`, `…_applied`, `…_switch_*` (`:84-232`). Variables : `MCA_PAS_A_PAS_DIR` (chemin absolu obligatoire, sinon code 2), `GOVERNANCE_STEP_MAX_WAIT_S` (3600, fixe), `GOV_STEP_*`. Codes : 1 (délai), 130 (SIGINT), 143 (SIGTERM) via `GOV_STEP_STOP_RC`.
- Protocole machine (consommé par la console Python) : fichier `<séquence>.json` publié par renommage (`{schema_version:1, action_id, sequence, etape, titre, explication, changements, voir, waiting:true}`), ligne stdout `::pas-a-pas:: <action_id> <séquence> <étape>`, acquittement `<séquence>.continue` `{"action_id","sequence"}` ; attente par boucle `sleep 1` (`:85-107`).
- APPELS À PYTHON : aucun.
- Autres : jq (8 lignes), date, mv. Complexité : 20 fonctions ; traps `INT`/`TERM` posés puis retirés (`:110-118`), `trap - ERR` dans substitutions ; état global par variables `GOV_STEP_*` et portée dynamique avec variables du Day-0 (`shellcheck disable=SC2154,SC2034`) ; sondage par boucle ; tableaux (`GOV_STEP_VALUE_BEFORE=()`). Tests : `test_governance_pas_a_pas.sh`, `test_gitops_prepare_parts.py`.

## code/mca/tools/bench_check.sh (123 lignes)
- Rôle : contrôle de banc en lecture seule (outil de développement). Lancé par : utilisateur ; `check_all` (syntaxe/test).
- Interface (`:2-4,:11-26`) : `--host NOM --branch BR --commit SHA --platform running|stopped --peer running|stopped [--json FICHIER]` (toutes les options exigent une valeur ; sinon usage, code 2). Variables : `CLUSTER_NAME`, `MCA_PEER_CONTEXT/NAME/DIR`, `MCA_OWNER_TRACE`, `MCA_SOURCE_ONLY`. Codes : 0 = `BANC : GO` ; 1 = `BANC : NO-GO (N écarts)` ; 2 = usage. Sorties machine : dernière ligne `BANC : GO|NO-GO`, fichier JSON `{machine, cluster, commit, date, verdict, controles:[{nom,etat,detail}]}` (`:36-40`).
- APPELS À PYTHON : aucun. Sourcé : `offline_images…` et `mca-init-day0` en mode source dans des sous-shells.
- Autres : git, jq, hostname, kubectl, container. Complexité : 3 fonctions ; `set -uo pipefail` ; `trap EXIT` (`:29`) ; idiome `${ST_FAILED[@]+…}` (`:108`) ; sous-shells capturant des tableaux du Day-0. Tests : `test_bench_check.sh`.

## code/mca/tools/governance_scenario.sh (117 lignes)
- Rôle : scénario complet de gouvernance en 7 étapes sur deux dossiers de plateformes. Interface (`:19-30`) : `--master-dir D --slave-dir D [--json FICHIER]`. Codes : 0 = `SCÉNARIO : GO` ; 1 = NO-GO ; 2 = usage. Sorties : fichier JSON `{verdict, maitre_depart, autre_plateforme, journaux, etapes[], duree_totale_s}` (`:107-108`), journaux `etape<n>.log`, dernière ligne `SCÉNARIO : GO|NO-GO (étape n : cmd)`. Env : `CONFIRM_GOVERNANCE=1` posée pour l'enfant, lit `.local/fast.env` des dossiers.
- APPELS À PYTHON : aucun. Autres : bash du Day-0 de chaque dossier, jq, kubectl. Complexité : 8 fonctions ; `set -u` ; sous-shells `( cd … && set -a && . ./.local/fast.env … )` ; chaînage `&&` d'étapes ; sans trap. Tests : `test_governance_verify.sh`.

## code/mca/tools/image_archive.sh (80 lignes) — SOURCÉ (offline `:279`, Day-0 `:788`, diagnostic `:11`)
- Rôle : lecteur d'archives OCI (digest du manifeste linux/arm64, digest de config). Interface : `tar_arm64_digest ARCHIVE`, `tar_arm64_digests ARCHIVE`. Sorties machine : stdout = `sha256:…` ou `manifeste<TAB>config` ; code 1 + message `Archive OCI illisible : …` sur stderr.
- APPELS À PYTHON (T2, `python3 -I`) : `:5` `python3 -I - "$1" <<'PY'` ≈ 47 lignes (`tarfile`, `hashlib`, `json`, `re` : parcourt `index.json` récursivement, vérifie chaque digest, exige exactement un manifeste arm64) ; `:60` `python3 -I - "$1" "$digest" <<'PYDIGESTS'` ≈ 18 lignes (relit le manifeste, vérifie son sha256, imprime le digest de config). Sortie capturée par l'appelant (`digest="$(…)"`), code testé.
- Autres : aucun. Complexité : 2 fonctions ; aucun trap. Tests : `test_download_script_helpers.sh`, `test_plateforme.sh`.

## code/mca/tools/console_venv.sh (80 lignes) — SOURCÉ (`lancer_controles.py:684` en `bash -c`)
- Rôle : trouve/vérifie/prépare l'environnement Python de la console. Interface : `console_venv_trouver RACINE`, `console_venv_verifier RACINE PYTHON`, `console_venv_preparer RACINE`. Variable : `MCA_VENV_CONSOLE`. Sortie machine : une seule ligne `CHEMIN-PYTHON<TAB>RAISON` sur stdout (le Python vérifie `len(lignes) == 1`, `lancer_controles.py:690-692`) ; messages sur stderr ; codes 0/1.
- APPELS À PYTHON : T2 (interpréteur du venv, passé en `$2`) `:31` `"$2" - "$1/config/requirements-console.txt" <<'PY'` ≈ 18 lignes (version ≥ 3.11, `import textual`, compare chaque pin `==` de `requirements-console.txt` à `importlib.metadata.version`) ; appelle `/bin/bash bin/console_mca.sh --installer` (`:73`).
- Autres : git (`remote.origin.url`), cmp. Complexité : 3 fonctions ; pas de trap ; logique de recherche d'un venv d'origine de clone. Tests : `test_console_venv.sh`, `test_lancer_controles.py`.

## code/mca/tools/diagnostic.sh (75 lignes) — SOURCÉ par `diagnostic_helper.py`/Day-0 (`platform_mca.sh:696`)
- Rôle : adaptateurs de lectures pour le diagnostic (images, dépôt, LAN, gouvernance, voisines, fantôme). Interface : `diag_main ARGS`, `diag_probe NOM` (`libre|owner|images|depot|lan|gouvernance|voisines|fantome|…` sinon 2), `diag_borne SEC CMD…`, `diag_probe_images`. Variables exportées vers l'auxiliaire : `MCA_DIAG_RECEIPT`, `MCA_DIAG_ROOT`, `CLUSTER_NAME`, `CTX`, `KUBE_CONTEXT`, `IMAGES_DIR`, `MANIFEST`, `WOODPECKER_TOKEN_FILE`, `OMLX_API_KEY_FILE`, `FORGEJO_HOST`, `WOODPECKER_HOST`, `SONARQUBE_HOST`, `ARGOCD_HOST`, `ADMIN_USER`, `OMLX_BASE_URL`, `OMLX_CODE_MODEL`, `MCA_LAN_COMPUTERS`, `MCA_LAN_PORT`, `MAC_FREE_WARN_GB`, `PHANTOM_WARN_GB`, `MCA_LAN_DIRS`, `MCA_LAN_TUNNEL_PORT`, `PLATEFORME_ATTENTE_PRETS_SECONDES`, `PLATEFORME_ATTENTE_ARGO_SECONDES` (`:63-69`). Sorties machine : `diag_probe_images` = une ligne JSON par image `{role, ref, source_code, source_preuve, archive_code, archive_preuve, digest, config_digest, digest_code, manifeste}` ; `fantome` = `noeud<TAB>Go`.
- APPELS À PYTHON (T1, `python3 -I`) : `:6` `python3 -I "$RACINE/code/mca/tools/diagnostic_helper.py" --run "$@"` (borne le temps d'une commande) ; `:74` `python3 -I …/diagnostic_helper.py "$@"` (rapport, `--json`) ; code et sortie directs. Note : `diagnostic_helper.py:265` rappelle ce shell (aller-retour shell ↔ Python, à vérifier).
- Autres : kubectl, git clone (dépôt de contrôle), jq, awk, `image_archive.sh`. Complexité : 4 fonctions ; 3 `trap - ERR` en substitution ; redéfinit `kc`, `api_repond`, `pc_kubectl` dans le processus de sonde. Tests : `test_plateforme.sh`, `test_download_script_helpers.sh`, `test_diagnostic_helper.py`.

## code/images/mca-browser-install.sh (8 lignes) — dans l'image navigateur (`#!/bin/sh`)
- Rôle : dans l'image, installe Chromium via `playwright-core` (Node) puis lance `mca-browser-check.js`. `set -eu`. Variable posée : `PLAYWRIGHT_SKIP_BROWSER_GC=1`. Lancé par : build de l'image (`offline…:79` en empreinte) ; non lancé en local.
- APPELS À PYTHON : aucun (Node). Complexité : triviale. Tests : aucun mentionnant le fichier.

---

# Synthèse

## 1. Tableau récapitulatif des appels à Python (hors Day-0)
Type : T1 = fichier Python du projet ; T2 = Python en ligne ; T3 = Python dans un pod/conteneur ; V = autre (venv, `-m`, version).

| Script | Ligne(s) | Type | Cible | Usage de la sortie |
|---|---|---|---|---|
| acceptance | 117 | T1 | `gitops_lan.py` (`python3 -I`) | exec, sortie/code directs |
| acceptance | 1463 | T1 | `etat_format.py --pr-commentaires` | stdout capturé (liste de n° de PR), `|| R=""` |
| acceptance | 1508 (×2) | T1 | `etat_format.py [--json]` | sortie utilisateur |
| acceptance | 1541 | T1 | `ui_quickstart.py` (8 options) | sortie directe, code propagé |
| acceptance | 1561 | T1 | `mcs_ui_proof.py` | sortie directe, `|| exit $?` |
| acceptance | 272 | T3 | contrôleur `/healthz` `.accelerated` | capturé `| tail -1` |
| acceptance | 275, 769 | T3 | contrôleur `/healthz` | code seul (`wait_for`) |
| acceptance | 400 | T3 | contrôleur, DNS (9 lignes) | capturé `up|down|partiel` |
| acceptance | 532 | T3 | contrôleur `/api/state` | JSON capturé |
| acceptance | 555, 1429 | T3 | contrôleur, variable d'environnement | capturé |
| acceptance | 748 | T3 | POST `/api/admin/forget-project` | JSON capturé, `jq -e .forgotten` |
| acceptance | 895 | T3 | POST `/api/admin/forget-project` | jetée, code testé |
| acceptance | 1286 | T3 | POST `/api/admin/demo-hold` (8 lignes) | JSON, code 1 si HTTP ≠ 2xx |
| setup | 812 | T1 | `llm_preflight.py` (env OMLX_*) | code testé, sortie si échec |
| setup | 130 | T2 (1 l.) | test version ≥ 3.10 | code seul |
| setup | 380 | T2 (1 l.) | version « X.Y » | capturée |
| setup | 555, 935 | V | `python3 --version` | texte |
| offline | 425 | T1 (`-m unittest test_mca_core`) | tests unitaires | code testé |
| platform | 54 | T1 | `platform_fleet.py` (exec) | sortie/code directs |
| platform | 136, 249 | T3 (4 l.) | contrôleur `/api/state` | capturé (nombre) |
| platform | 263, 510 | T3 (1 l.) | contrôleur `/healthz` `.paused` | capturé `| tail -1`, `== "True"` |
| teardown | 261 | T2 (≈19 l.) | inventaire peer GitOps | stdout affiché, code testé |
| teardown | 331 | T2 (≈5 l.) | `navigateurs.retirer_profil` (module projet) | code (`|| RC=1`) |
| restore | 164 (sites 190, 204) | T3 | `forgejo_restore.py preparer|annuler` dans pod d'aide (image contrôleur) | capturé (`SUMMARY`), code testé |
| console | 122 | T1 | `console.py recette …` (python3 système) | exec |
| console | 130 | T1 | `console.py` (venv) | exec |
| console | 88, 102 | T2 (1 l.) | version de Textual | capturée |
| console | 83, 86, 82, 99 | V | `-m venv`, `-m pip install`, `--version` | — |
| check_all | 30 | T2 (1 l.) | version ≥ 3.11 | code |
| check_all | 98 | T1 | `lancer_controles.py` (exec) | code direct |
| gitops.sh | 4 | T2 (≈277 l.) | observe (runpy `gitops_images.py`) | JSON capturé |
| gitops.sh | 309 | T2 (≈15 l.) | écrit `gitops-lan-return.json` | code |
| gitops.sh | 400 | T2 (≈372 l.) | transaction (fcntl, runpy `gitops_prepare.py`) | JSON capturé, code |
| gitops.sh | 797 | T2 (≈16 l.) | validation d'un diff (stdin) | code |
| ui_bench | 75 | T1 | `ui_candidate.py` | code testé |
| ui_bench | 67 | T3 (1 l.) | contrôleur, `AGENT_TIMEOUT_SECONDS` | capturé |
| ui_governance | 57, 58 | T3 (1 l.) | contrôleur, variables d'environnement | capturées |
| outils_agent | 18, 19, 21, 22, 23 | T2 (1 l.) | analyse JSON de réponses curl | stdout |
| outils_agent | 24 | T3 | contrôleur `/api/state` | stdout |
| platform_folder | 384, 418 | T2 (≈29 et ≈21 l.) | preuve de processus propriétaire | code (0/2) |
| image_archive | 5, 60 | T2 (≈47 et ≈18 l.) | lecteur OCI (`-I`) | stdout capturé, code 1 + stderr |
| console_venv | 31 | T2 (≈18 l.) | vérification de pins (interpréteur venv) | code |
| diagnostic | 6, 74 | T1 | `diagnostic_helper.py` (`-I`) | sortie/code directs |

Sans Python : `reset`, `resume-and-update-kiac-ips`, `pace`, `dump`, `ui_governance` (hors Ruby/T3), `governance_steps`, `bench_check`, `governance_scenario`, `mca-browser-install`.

## 2. Totaux par type (sites d'appel, hors définitions de wrapper)
- T1 (fichier Python du projet ou module) : 15 sites — acceptance 6 (117, 1463, 1508×2, 1541, 1561), setup 1, offline 1, platform 1, console 2, check_all 1, ui_bench 1, diagnostic 2.
- T2 (Python en ligne) : 21 sites — setup 2, teardown 2, console 2, check_all 1, gitops.sh 4, outils_agent 5, platform_folder 2, image_archive 2, console_venv 1. Environ 800 lignes de Python en ligne, dont ≈ 680 dans `gitops.sh`.
- T3 (Python dans un pod) : 20 sites — acceptance 10, platform 4, restore 2 (via `helper_run`), ui_bench 1, ui_governance 2, outils_agent 1.
- V (outillage `-m venv/pip`, `--version`) : 6 mentions.
- Total T1+T2+T3 : 56. Interpréteurs : `python3 -I` (acceptance ×5, ui_bench, image_archive ×2, diagnostic ×2, teardown `:331`) ; `python3` sans `-I` (platform, offline, console 122, check_all, gitops.sh, platform_folder, setup, teardown `:261`) ; venv (console 130/88/102, console_venv, argument de check_all `:96`) ; `python3` dans le pod du contrôleur (T3).
- Ruby (hors Python) : `yaml2json` (Day-0 `:680`, utilisé par acceptance et ui_governance), `ui_timeout.rb` (ui_governance ×3).

## 3. Les 8 scripts les plus complexes (classement)
1. `bin/acceptance_mca.sh` : 1580 lignes, 109 fonctions, ERR+EXIT traps, sourcing du Day-0 et de `gitops.sh`, ≈ 80 appels `kc` et ≈ 80 `jq`, manipulation de `config/projects.yaml` par marqueurs, 16 sites d'appel Python.
2. `bin/setup_mca.sh` : 1008 lignes, 123 fonctions, miroir `--check`/installer, lecture de `Brewfile`/`mca.env` et comparaisons de versions en shell, 25 mentions `brew`.
3. `code/mca/acceptance/gitops.sh` : 950 lignes dont ≈ 680 de Python en ligne (4 heredocs/-c, verrou `fcntl`, `runpy` de 2 fichiers) : c'est déjà du Python déguisé en shell.
4. `bin/offline_images_download_script_kiac_mca.sh` : 774 lignes, 23 fonctions, ERR+EXIT traps, chien de garde en arrière-plan (`&`/`kill`/`wait`/`pkill`), helm (14), crane, build d'images, listes de sources Python en empreinte.
5. `bin/platform_mca.sh` : 716 lignes, 32 fonctions, 6 traps dont INT/TERM, machine à états, sourcing en cascade (acceptance → Day-0), JSON d'état assemblé par ≈ 55 `jq`.
6. `code/mca/tools/platform_folder.sh` : 441 lignes, 24 fonctions, ≈ 87 retours numériques, 50 lignes de Python en ligne (preuves de processus, liens symboliques), sourcé par 10 scripts.
7. `bin/teardown_mca.sh` : 362 lignes, 15 fonctions, 2 heredocs Python, gestion conditionnelle de fichiers privés, confirmations, enchaîne le Day-0.
8. `code/mca/tools/governance_steps.sh` : 232 lignes, 20 fonctions, traps INT/TERM, protocole fichier + stdout + attente par sondage, portée dynamique avec le Day-0. (Suivent : `restore.sh` 224 lignes avec retour arrière par `trap`, `ui_governance.sh` avec une fonction de ≈ 90 lignes.)
Aucune mention explicite « bash 3.2 » dans ces fichiers ; l'idiome tableau vide sous `set -u` `${T[@]+"${T[@]}"}` apparaît dans `acceptance:140`, `platform:65`, `bench_check:108`. Pas de `declare -A`, `mapfile`, ni `${x,,}` relevés.

## 4. Sorties « machine » consommées par d'autres programmes
- `platform_mca.sh status --json [--work]` : JSON (clés `etat, dernier_etat, depuis, geste, fin_test_prevue, test_coupe, source, services_arretes, travail_en_cours, place_a_rendre_go, gouvernance, gouvernance_autre, reseau_local, identite`) ; lu par la console (`code/mca/console/releve.py:254`) et `setup_mca.sh:259,267` (`jq`). `diagnose --json` et `fleet … --json` produits par Python.
- `acceptance_mca.sh status [NOM] --json` (`etat_format.py`) : lu par la console (`releve.py:212`). `gitops status --json` (JSON de `gitops_observe`), `gitops-lan … --json` (`releve.py:266`).
- `console_mca.sh recette … --json` : JSON Lines (produit par `console.py`). `console_mca.sh --verifier` : code 0/1 (lu par `setup_mca.sh:148`).
- `console_venv.sh console_venv_preparer` : une ligne `CHEMIN<TAB>RAISON` lue par `lancer_controles.py:684-692`.
- `image_archive.sh tar_arm64_digest(s)` : digest(s) sur stdout (lus par `offline_images…`, Day-0 `:788`, `diagnostic.sh`) ; `diag_probe_images` : JSON par ligne lu par `diagnostic_helper.py`.
- `governance_steps.sh` : fichiers `<séq>.json`, ligne `::pas-a-pas:: <action_id> <séq> <étape>` sur stdout, acquittements `<séq>.continue` (console, mode `--pas-a-pas`) ; codes 1/130/143.
- Dernières lignes de verdict : `BANC : GO|NO-GO (N écarts)` (`bench_check.sh`), `SCÉNARIO : GO|NO-GO (étape n : cmd)` (`governance_scenario.sh`), `GO`/`NO-GO` de `console --verifier`, `project remove`, `check-clean`, `platform start` ; fichiers JSON de résumé (`--json FICHIER`).
- `check_all.sh` : contrat « dernière ligne `RÉUSSISSENT` / `OK` / `AUTOTEST RÉUSSI` » des scripts de test (`:67-92`), code 0 = vert.
- Codes de retour partagés : 0 ; 1 = NO-GO/échec ; 2 = usage ou refus d'identité ; 127 = copie partielle (`platform_mca.sh:32,35`) ; 3 = geste humain (`gitops-lan bootstrap`, en-tête `acceptance:46`) ; 130/143 = signaux.
- Contrats d'exécution dans le pod du contrôleur (T3) : `python3`, `127.0.0.1:8000`, endpoints `/healthz` (clés `accelerated`, `paused`), `/api/state` (clés `tasks[].promotion.state`, `renovate.osv_db.published|installed`), `/api/admin/forget-project`, `/api/admin/demo-hold`, variables d'environnement `MCA_API_TOKEN`, `MCA_IMAGE_UI_RUNNER`, `EVIDENCE_OWNER`, `CONTROLLER_USER`, `AGENT_TIMEOUT_SECONDS` ; et pour `restore.sh` : `python3` dans l'image du contrôleur + `forgejo_restore.py preparer --zip … --data /data --repos …` / `annuler`.
