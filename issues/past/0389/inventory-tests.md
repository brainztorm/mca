# Inventaire mécanique des tests de `code/tests/`

Relevé en lecture seule (`ls`, `grep`, `wc`, `sed`, `Read`). Aucun test ni script du projet lancé. Chiffres issus des commandes indiquées ; « à vérifier » = point non tranché par les commandes.

Méthode de classement :
- **Boîte blanche** : importe un module du projet (`import`, `from`, `spec_from_file_location`, `runpy`) et appelle ses fonctions. Ne tourne pas contre une version Go.
- **Boîte noire** : ne lance que des programmes et lit leurs sorties. Peut tourner contre une version Go.
- **Mixte** : les deux ; proportion indiquée d'après les comptages.

## 1. Fichiers `test_*.py` (48 fichiers, 1982 `def test_` au total)

Colonnes : fichier | lignes | nb de tests (`def test_`) | classes | module(s) du projet testé(s) | classement | programmes lancés | doublures (`mock.|patch(|MagicMock|types.ModuleType|sys.modules[`)

| fichier | lignes | tests | classes | module(s) du projet | classement | programmes lancés (grep `subprocess`) | doublures |
|---|---|---|---|---|---|---|---|
| test_mca_controller.py | 5964 | 405 | 68 | `mca_controller`, `mca_core` | blanche | `ruby` (YAML vers JSON) x4 | 27 |
| test_mca_core.py | 871 | 93 | 21 | `mca_core` | mixte (surtout blanche) | `bash -n`, `bash -c` x2, `python3 -I code/mca_core.py validate-policy` x2 | 4 |
| test_carte_des_tests.py | 490 | 41 | 10 | `carte_des_tests` | mixte | `bash ./run.sh`, `bash -c ./run2.sh`, `python` (outil.py, relever, -c), `git init` | 1 |
| test_check_all_cibles.py | 419 | 41 | 5 | `carte_des_tests`, `lancer_controles` | mixte | `python` (outil lancer_controles, -c), `bash ./run.sh`, `bash -c ./run2.sh`, `./test_x.sh` | 0 |
| test_check_project_rules.py | 626 | 63 | 13 | `check_project_rules` | mixte | `git` (init, add, checkout -qb, -C) x6 | 6 |
| test_console_catalogue.py | 405 | 45 | 6 | `catalogue`, `manuel` | blanche | aucun | 0 |
| test_console_chapitres.py | 610 | 45 | 8 | `chapitres`, `deroule`, `execution`, `fil`, `moteur`, `scenario` | blanche | aucun | 0 |
| test_console_conditions.py | 451 | 36 | 5 | `conditions`, `etat_format`, `scenario` | blanche | aucun | 0 |
| test_console_confirmations.py | 383 | 13 | 4 | `catalogue`, `execution`, `lancement` | mixte (surtout blanche) | `git ls-files`, faux programmes (`faux`) x3 | 1 |
| test_console_deroule.py | 2256 | 156 | 24 | `catalogue`, `conditions`, `deroule`, `execution`, `fil`, `moteur`, `releve`, `scenario` | blanche | `subprocess` x2 (cibles non relevées en détail, à vérifier) | 8 |
| test_console_execution.py | 985 | 106 | 17 | `catalogue`, `execution`, `scenario` | mixte (surtout blanche) | `true`, `env`, `./absent.sh`, `python -c`, `python -I -c` | 14 |
| test_console_fil.py | 612 | 43 | 7 | `console`, `deroule`, `execution`, `fil`, `moteur`, `releve`, `scenario` | mixte (surtout blanche) | `python -c`, `bin/console_mca.sh recette quick-start --fil` | 16 |
| test_console_identifiants.py | 141 | 11 | 3 | `identifiants` | mixte (surtout blanche) | `/bin/bash -c script` x1 | 1 |
| test_console_lancement.py | 311 | 27 | 4 | `catalogue`, `execution`, `lancement` | blanche | aucun | 0 |
| test_console_moteur.py | 887 | 37 | 9 | `etat_format`, `moteur`, `scenario` | blanche | aucun | 0 |
| test_console_navigateurs.py | 829 | 48 | 4 | `navigateurs`, `fil` (+ `catalogue`, `console`, `deroule` en import local) | blanche | aucun | 35 |
| test_console_plateforme.py | 779 | 66 | 13 | `plateforme` ; charge `gitops_lan.py` par `spec_from_file_location` | blanche | aucun | 25 |
| test_console_releve.py | 644 | 47 | 11 | `releve` (+ `console`, `plateforme`) | mixte (surtout blanche) | `python -c sleep`, `ps -p -o stat=` et autres x11 (détail non relevé) | 17 |
| test_console_scenario.py | 941 | 81 | 12 | `catalogue`, `conditions`, `identifiants`, `scenario`, `execution` | mixte (surtout blanche) | `python console.py` (args), `python -c` | 0 |
| test_console_tickets.py | 269 | 22 | 6 | `check_project_rules`, `tickets` | blanche | aucun | 0 |
| test_console_ui.py | 5531 | 42 | 47 | `catalogue`, `console`, `deroule`, `execution`, `fil`, `lancement`, `plateforme`, `manuel` ; charge `generer_api_textual.py` | mixte (surtout blanche) | `/usr/bin/open`, `python -c sleep`, `python -c` (console), `ps -p -o stat=` x8 | 100 |
| test_controleur_doc.py | 101 | 5 | 2 | aucun import ni `subprocess` relevé | autre : lecture de fichiers (à vérifier) | aucun | 0 |
| test_demo_mcs_ui.py | 153 | 5 | 2 | `mca_core`, `mca.acceptance.ui_quickstart`, `mca.console.navigateurs` | mixte | `git apply`, `ruby` x2, `npm test` | 4 |
| test_demo_ui.py | 102 | 4 | 1 | `mca_core` | mixte | `ruby`, `bash -c`, `python` (scénarios), `git` x3 | 0 |
| test_diagnostic_helper.py | 456 | 24 | 6 | `code/mca/tools/diagnostic_helper.py` (par `spec_from_file_location`) | mixte | `python -c` x2 | 19 |
| test_forgejo_restore.py | 207 | 13 | 4 | `forgejo_restore` | blanche | aucun | 0 |
| test_gitops_images.py | 153 | 12 | 1 | `gitops_images` (par `spec_from_file_location`) | blanche | aucun | 0 |
| test_gitops_lan.py | 1583 | 75 | 14 | `mca.acceptance.gitops_lan` | mixte (surtout blanche) | `/bin/bash -c` x3, script, `bin/acceptance_mca.sh gitops-lan bootstrap`, `verdict` | 0 |
| test_gitops_lan_bootstrap.py | 871 | 21 | 4 | `gitops_lan`, `gitops_lan_bootstrap` | mixte (surtout blanche) | `git` x2, `/usr/bin/python3 -I -B -c` x2 | 1 |
| test_gitops_prepare_parts.py | 737 | 23 | 3 | `gitops_prepare.py` (par `runpy.run_path`) | mixte | `python3 -c`, `bash -c` x2, `mktemp` | 0 |
| test_gitops_token.py | 263 | 12 | 3 | `gitops_token` (par `spec_from_file_location`) | mixte | `python -c` (serveur de test) x1 | 0 |
| test_gitops_yaml.py | 370 | 18 | 2 | `gitops_yaml_suite` (CASE_NAMES, fonctions) | mixte | `git`, `engine image list/inspect/delete` (moteur de conteneur) x8 | 13 |
| test_governance_diff.py | 165 | 11 | 1 | `governance_diff.py` (par `spec_from_file_location`) | mixte | `git` x2, `python3 governance_diff.py` x2 | 0 |
| test_lan_macs.py | 160 | 12 | 1 | `lan_macs` | blanche | aucun | 12 |
| test_lancer_controles.py | 932 | 77 | 20 | `lancer_controles` ; charge `check_all.sh` par `runpy` | mixte | `bin/check_all.sh` (vrai script, avec `--help`, `--cible`, args) x5, `ps -p`, `pkill -f`, `sh` | 1 |
| test_llm_preflight.py | 164 | 10 | 2 | aucun import | boîte noire | `python` (script de contrôle LLM) x1 | 0 |
| test_mcs_ui_proof.py | 489 | 22 | 3 | `mca.acceptance.mcs_ui_proof` | blanche | aucun | 0 |
| test_osv_db_refresh.py | 364 | 25 | 2 | `osv_report_boundary` (par `spec_from_file_location`) | mixte | `subprocess` x1 (programme non relevé, à vérifier) | 0 |
| test_platform_fleet.py | 328 | 14 | 3 | `platform_fleet` ; charge `fleet_systeme` | mixte | `/usr/bin/python3 -I -B -c` x2 | 1 |
| test_recette_etat.py | 334 | 19 | 3 | `etat_format` | mixte | `python -I` (script d'état) x5, `bash -c` x1 | 0 |
| test_repair_prompt.py | 111 | 14 | 2 | `mca_worker_common` | blanche | aucun | 3 |
| test_run_repair.py | 375 | 33 | 4 | charge `run_repair.py` (par `spec_from_file_location`) | mixte | `python mca_ui_test.py`, `git` x4, `git apply` x2, `diff` | 10 |
| test_run_ui_agent.py | 165 | 17 | 6 | `run_ui_agent` | blanche | aucun | 0 |
| test_shell_inventory.py | 222 | 18 | 2 | aucun import | boîte noire (à vérifier) | `git ls-files`, `git init`, `git -c core.hooksPath` x3 | 0 |
| test_sonar_gate.py | 172 | 8 | 2 | aucun import | boîte noire | `python -I -B` (script de porte Sonar) x1 | 0 |
| test_ui_bench.py | 99 | 4 | 1 | aucun import | boîte noire | `bash -c`, `entry ui-activate-ci --check` x2 | 0 |
| test_ui_governance.py | 226 | 3 | 1 | aucun import | boîte noire | `ruby` (outil) x3, `bin/acceptance_mca.sh ui-governance enable`, `git` x3, `bash -c` | 0 |
| test_ui_quickstart.py | 273 | 15 | 1 | `mca.acceptance.ui_quickstart` | blanche | aucun | 0 |

Fichiers hors `test_*.py` (non comptés dans les 1982 tests) :

| fichier | lignes | defs `def test_` | rôle | classement |
|---|---|---|---|---|
| diagnostic_fixture.py | 241 | 0 | fixture : lance `python -c 'import time; time.sleep(30)'` (1 `subprocess`) | fixture, pas de test |
| gitops_yaml_suite.py | 274 | 9 (méthodes de cas dans `run_suite`) | suite jouée DANS un conteneur (voir §4) | boîte blanche (importe `yaml`, `mca_controller`, `mca_core`) |

Totaux `.py` :
- tests Python (somme des `def test_` sur `test_*.py`) : **1982**, dans **48** fichiers.
- classement : **blanche 17** (mca_controller, console_catalogue, console_chapitres, console_conditions, console_deroule, console_lancement, console_moteur, console_navigateurs, console_plateforme, console_tickets, forgejo_restore, gitops_images, lan_macs, mcs_ui_proof, repair_prompt, run_ui_agent, ui_quickstart) ; **mixte 25** ; **boîte noire 5** (llm_preflight, sonar_gate, ui_bench, ui_governance, shell_inventory à vérifier) ; **autre 1** (controleur_doc, lecture de fichiers, à vérifier).
- Mixte, dont la partie boîte noire est la plus lourde : mca_core (`validate-policy`), console_fil et console_scenario (`console_mca.sh`, `console.py`), lancer_controles (`check_all.sh` réel), gitops_lan (`acceptance_mca.sh`), gitops_yaml (conteneur), run_repair (`mca_ui_test.py`), demo_mcs_ui et demo_ui (`ruby`, `npm test`, `git`).

## 2. Fichiers `test_*.sh` (24 fichiers, 97 appels `python3` au total)

Seul `test_plateforme.sh` porte une ligne `# cible:` (dans les 15 premières lignes). Les autres fichiers ont un commentaire d'en-tête sans `# cible:`. Les « scripts testés » sont les `bin/` et `code/` référencés (grep `bin/…\.sh|code/…\.py`) ; ce sont des tests boîte noire (on lance le script et on lit sa sortie), souvent avec des faux `kubectl`, `kiac`, `git` ou `helm` placés dans le `PATH`.

| fichier | lignes | scripts testés (occurrences) | appels `python3` | phrase de verdict (dernières lignes) |
|---|---|---|---|---|
| test_backup_restore.sh | 112 | bin/restore.sh (9), bin/dump.sh (8), code/forgejo_restore.py | 2 | « TOUS LES TESTS DE SAUVEGARDE/RESTAURATION RÉUSSISSENT » ; sinon « AU MOINS UN TEST EN ÉCHEC », exit 1 |
| test_bench_check.sh | 135 | bin/mca-init-day0-kiac_mca.sh (2), code/mca/tools/bench_check.sh, bin/offline_images_download_script_kiac_mca.sh | 2 | « TOUS LES TESTS DU CONTRÔLE DE BANC RÉUSSISSENT » (à vérifier : ligne précédée d'un `PY`) |
| test_confirmations_destruction.sh | 499 | bin/teardown_mca.sh (58), bin/acceptance_mca.sh (14), bin/mca-init-day0-kiac_mca.sh (11), bin/reset_mca.sh (7), bin/platform_mca.sh (5), bin/dump.sh (3), code/mca/tools/platform_folder.sh | 1 | « TOUS LES TESTS DE CONFIRMATION RÉUSSISSENT » |
| test_console_lanceur.sh | 90 | bin/console_mca.sh (3), code/mca/console/console.py (4), code/mca/tools/platform_folder.sh | 9 | « TOUS LES TESTS DU LANCEUR DE LA CONSOLE RÉUSSISSENT » |
| test_console_venv.sh | 147 | code/mca/tools/console_venv.sh (3), bin/console_mca.sh | 1 | « TOUS LES TESTS DE RECHERCHE DE LA CONSOLE RÉUSSISSENT » (ligne `PYTEST` avant) |
| test_day0_generation.sh | 1469 | bin/mca-init-day0-kiac_mca.sh (12), bin/platform_mca.sh (2), bin/offline_images_download_script_kiac_mca.sh, code/mca_core.py (2), code/mca_controller.py, code/mca/workers/run_ui_agent.py (2), code/tests/gouvernance_fixture.sh | 1 | « TOUS LES CONTRÔLES DE GÉNÉRATION RÉUSSISSENT » ; sinon « ÉCHEC », exit 1 |
| test_download_script_helpers.sh | 401 | bin/offline_images_download_script_kiac_mca.sh (3), code/mca/tools/image_archive.sh (3), bin/platform_mca.sh (2), code/mca/tools/diagnostic.sh, code/mca_core.py, code/mca_controller.py | 5 | « OK » ; sinon « ÉCHEC », exit 1 |
| test_gitops_prepare.sh | 1268 | code/mca/acceptance/gitops.sh (6), gitops_prepare.py (2), gitops_images.py (2), gitops_token.py, mca_core.py, mca_controller.py, code/mca/tools/platform_folder.sh, bin/mca-init-day0-kiac_mca.sh | 9 | à vérifier (la dernière ligne est un `PY`, sans phrase statique relevée) |
| test_gitops_remove.sh | 703 | code/mca/acceptance/gitops.sh (8), platform_folder.sh (4), gitops_prepare.py (3), bin/teardown_mca.sh (3), bin/mca-init-day0-kiac_mca.sh (3), bin/acceptance_mca.sh (2), bin/platform_mca.sh, gitops_images.py, navigateurs.py | 16 | « TOUS LES TESTS GITOPS DE RETRAIT RÉUSSISSENT » (imprimé par un `python3`) |
| test_gitops_status.sh | 346 | bin/acceptance_mca.sh (19), code/mca/acceptance/gitops.sh (3), platform_folder.sh (2), bin/platform_mca.sh (2), gitops_images.py, bin/mca-init-day0-kiac_mca.sh | 9 | à vérifier (dernière ligne : `print('  ok  CLI gitops après redémarrage …')`, pas de phrase de verdict statique relevée) |
| test_governance.sh | 1146 | bin/mca-init-day0-kiac_mca.sh (10), platform_folder.sh (2), bin/platform_mca.sh (2), bin/offline_images_download_script_kiac_mca.sh (2), bin/acceptance_mca.sh (2) | 5 | « TOUS LES CONTRÔLES DE GOUVERNANCE RÉUSSISSENT » ; sinon « ÉCHEC », exit 1 |
| test_governance_admin.sh | 307 | bin/mca-init-day0-kiac_mca.sh (2) | 1 | « TOUS LES TESTS DE RECETTE ADMINISTRATEUR RÉUSSISSENT » |
| test_governance_chart.sh | 195 | bin/renovate-entrypoint.sh, code/mca/renovate/osv_db_refresh.py, code/tests/gouvernance_fixture.sh (`helm template`) | 2 | « TOUS LES CONTRÔLES DES GRAPHIQUES DE GOUVERNANCE RÉUSSISSENT » ; sinon « ÉCHEC », exit `$FAIL` |
| test_governance_pas_a_pas.sh | 579 | bin/mca-init-day0-kiac_mca.sh (8), code/mca/tools/governance_steps.sh, bin/acceptance_mca.sh | 2 | « TOUS LES CONTRÔLES DU PAS À PAS DE LA GOUVERNANCE RÉUSSISSENT » |
| test_governance_verify.sh | 801 | bin/mca-init-day0-kiac_mca.sh (8), code/mca/tools/governance_scenario.sh (2) | 2 | « TOUS LES CONTRÔLES DE VÉRIFICATION DE LA GOUVERNANCE RÉUSSISSENT » |
| test_kube_context.sh | 145 | bin/resume-and-update-kiac-ips.sh (5), bin/mca-init-day0-kiac_mca.sh (4), platform_folder.sh | 0 | « TOUS LES CONTRÔLES DE CONTEXTE RÉUSSISSENT » ; sinon « ÉCHEC », exit `$FAIL` |
| test_lan.sh | 742 | bin/mca-init-day0-kiac_mca.sh (5), bin/platform_mca.sh (3), code/tests/gouvernance_fixture.sh | 2 | « TOUS LES CONTRÔLES DU RÉSEAU LOCAL RÉUSSISSENT » ; sinon « ÉCHEC », exit 1 |
| test_mac_hosts.sh | 259 | bin/mca-init-day0-kiac_mca.sh (12), bin/platform_mca.sh (2) | 1 | « TOUS LES CONTRÔLES DE /etc/hosts RÉUSSISSENT » ; sinon « ÉCHEC », exit 1 |
| test_plateforme.sh | 1420 | bin/platform_mca.sh (19), bin/mca-init-day0-kiac_mca.sh (8), bin/setup_mca.sh (7), code/mca/tools/diagnostic.sh (4), bin/resume-and-update-kiac-ips.sh (4), bin/acceptance_mca.sh (4), diagnostic_helper.py (3), diagnostic_fixture.py (2), platform_folder.sh, platform_fleet.py, image_archive.sh, lan_macs.py, navigateurs.py | 7 | « TOUS LES TESTS DE platform_mca.sh RÉUSSISSENT » ; sinon « ÉCHEC », exit 1 |
| test_platform_folder.sh | 132 | code/mca/tools/platform_folder.sh (2) | 1 | « TOUS LES TESTS RÉUSSISSENT » |
| test_platform_owner.sh | 341 | bin/mca-init-day0-kiac_mca.sh (5), bin/platform_mca.sh (4), platform_folder.sh (2), bin/resume-and-update-kiac-ips.sh | 1 | « TOUS LES TESTS DE PROPRIÉTÉ RÉUSSISSENT » (ligne `PY` avant) |
| test_recette_helpers.sh | 1284 | bin/acceptance_mca.sh (27), bin/mca-init-day0-kiac_mca.sh (4), bin/reset_mca.sh (3), bin/pace_mca.sh (3), bin/platform_mca.sh, mca_core.py, platform_folder.sh | 11 | « LES TESTS DU KIT DE RECETTE RÉUSSISSENT » ; sinon « AU MOINS UN TEST DU KIT DE RECETTE ÉCHOUE », exit 1 |
| test_repo_hygiene.sh | 45 | aucun script de `bin/` ; contrôle `git ls-files` du dépôt (auto-référence `code/tests/test_repo_hygiene.sh`) | 0 | « HYGIÈNE : AUCUN FICHIER VOLUMINEUX NI SECRET SUIVI » ; sinon « HYGIÈNE : PROBLÈMES CI-DESSUS », exit 1 |
| test_setup.sh | 874 | bin/setup_mca.sh (27), bin/platform_mca.sh (3), bin/console_mca.sh (2), platform_folder.sh, offline_images_download_script_kiac_mca.sh, bin/mca-init-day0-kiac_mca.sh | 7 | « TOUS LES TESTS DE setup_mca.sh RÉUSSISSENT » ; sinon « AU MOINS UN TEST EN ÉCHEC », exit 1 |

Fichier auxiliaire `gouvernance_fixture.sh` (49 lignes, sourcé, jamais lancé) : rend le graphique de gouvernance avec `helm template` ; utilisé par test_day0_generation.sh, test_governance_chart.sh, test_lan.sh.

Totaux `.sh` : 24 fichiers, 97 occurrences de `python3`. Classement : **boîte noire** pour tous (ils lancent `bin/` et lisent les sorties), avec des doublures d'outils externes (`kubectl`, `kiac`, `git`, `helm`) ; `test_console_venv.sh`, `test_plateforme.sh`, `test_setup.sh` et `test_gitops_prepare.sh` appellent aussi beaucoup de Python (à vérifier : certains appels sont des `python3 -c` qui lisent des fichiers, pas des imports du projet).

## 3. Relevé des dossiers de données

`code/tests/data/` contient deux sous-dossiers : `console/` (`quick-start-real/records/0001.json` à `0050.json` et au-delà, enregistrements de la console) et `demo-mcs-ui/` (non détaillé ; à vérifier).

## 4. Suite `gitops_yaml_suite.py` (MCA-288)

Rôle : suite de tests `unittest` exécutée DANS l'image du contrôleur, avec les sources montées ; sur l'hôte l'import ne charge que la bibliothèque standard et le protocole du relais.

- `RESULT_PREFIX` = `"MCA288_RESULT="` : la suite imprime une ligne `MCA288_RESULT=` suivie d'un JSON (`tests`, `failures`, `errors`, `skipped`, `cases`, `pyyaml`, `source`). Le code de sortie vaut 0 seulement si tout passe, sans skip, et si la liste des cas exécutés égale `CASE_NAMES`. `test_gitops_yaml.py` relit ce préfixe.
- `CASE_NAMES` (9 cas) et ce que chacun vérifie :
  1. `test_runtime_and_current_sources` : version de PyYAML et de cryptography égale au verrou `images/locks/controller.pip.txt` ; le test de signature de `test_mca_core.py` (`test_roundtrip_and_tamper`) passe ; les modules chargés sont bien ceux du dépôt.
  2. `test_promote_shipped_yaml` : la promotion du kustomization livré (YAML, pas JSON) pose le digest NEW, ne change pas les autres champs, une seule écriture, état « waiting ».
  3. `test_promote_preserves_foreign_fields_and_previous_digest` : les champs étrangers (`commonAnnotations`, `patches`, `resources`, `namespace`) sont conservés ; le digest précédent OLD est enregistré.
  4. `test_digest_update_does_not_mutate_input` : `apply_production_digest` ne modifie pas l'entrée.
  5. `test_resume_keeps_recorded_previous_digest` : une reprise garde le digest précédent déjà enregistré.
  6. `test_rollback_restores_digest_and_halts_project` : le retour arrière remet OLD, conserve les champs, deux écritures, projet arrêté avec la raison.
  7. `test_first_install_rollback_scales_to_zero` : retour arrière d'une première installation = réplicas à 0, projet arrêté, pas d'appel à `finish_promotion`.
  8. `test_malformed_promotion_has_no_write` : YAML illisible = erreur, aucune écriture, aucun changement d'état.
  9. `test_malformed_rollback_writes_nothing_but_halts_the_project` : YAML illisible au retour arrière = projet arrêté (MCA-242), rien d'autre n'est écrit.

Le test ne fait appel qu'à des doublures (`mock.patch.object` sur `controller.gitops_read`, `gitops_commit`, `finish_promotion`, `comment`) et interdit tout appel réseau, socket, `subprocess.run` ou client Kubernetes non prévu.

## 5. `test_mca_controller.py`, lignes 1 à 140 : remplacement des dépendances tierces

1. Le test définit des faux modules `types.ModuleType` pour `fastapi` (classe `_App` qui enregistre les routes `post`/`get` dans un dictionnaire, `Body`, `Request`), `fastapi.responses` (`JSONResponse`, `Response` minimales), `kubernetes` (`ApiException`, `config.load_incluster_config` qui lève `RuntimeError`, clients `object`), `requests` (exception `RequestException`, `request`/`get`/`put` qui lèvent `AssertionError` : réseau interdit).
2. `yaml` est un faux module dont `safe_load` appelle en réalité `json.loads` : le contrôleur ne voit donc jamais de YAML réel dans ces tests (point à retenir pour la migration).
3. Les faux modules sont injectés dans `sys.modules` sous les noms `fastapi`, `fastapi.responses`, `kubernetes`, `kubernetes.client`, `kubernetes.config`, `kubernetes.client.rest`, `requests`, `yaml`, avant tout import du contrôleur.
4. Le bloc `ui` commenté de `config/projects.yaml` est extrait (lignes `    # ui:`) puis converti en JSON par un `subprocess` `ruby -ryaml -rjson` (`PHASE2_UI_BLOCK`).
5. Un répertoire `.local/test-tmp/` du projet reçoit un dossier temporaire ; `tempfile.tempdir` y est redirigé ; un `atexit` le supprime.
6. `config/projects.yaml` est converti en JSON par `ruby` ; seul le projet `demo-app` est gardé dans le fichier de contrat temporaire.
7. Les variables d'environnement sont posées (`MCA_STATE_DIR`, `PROJECTS_CONFIG_FILE`, jetons factices `FORGEJO_TOKEN`, `WOODPECKER_TOKEN`, `MCA_API_TOKEN`, modèles OMLX, `MAX_FIX_ATTEMPTS`, `INFRA_RETRY_LIMIT`, images `docker.io/local/mca-*:src-…`).
8. `sys.path` reçoit le dossier `code/` ; le test importe ensuite `mca_controller` (alias `C`) puis `mca_core` (alias `core`) : c'est une boîte blanche qui appelle les fonctions du contrôleur.
9. Les références réelles (`deployment_state`, `wait_production`, `scan_production_due`, `sync_debt_issue`, `renovate_watch`) sont sauvegardées pour être rétablies par certains tests.

## Réponses aux points de l'instruction

- Étape 1 : `ls code/tests` et `ls -R code/tests/data` faits (voir §3).
- Étape 2 : relevé complet des 48 `test_*.py` et des 2 fichiers auxiliaires (§1).
- Étape 3 : relevé des 24 `test_*.sh` (§2). Seul `test_plateforme.sh` porte une ligne `# cible:`.
- Étape 4 : `gitops_yaml_suite.py` lu en entier (§4).
- Étape 5 : `test_mca_controller.py` 1 à 140 lu (§5).

## Limites

- Les comptages `subprocess` et `doublures` sont ceux de `grep -c` ; les programmes lancés ont été relevés par `grep -A1` puis `head`, donc certains sont tronqués (signalés « à vérifier »).
- Aucun test ni script n'a été lancé. Aucun fichier du dépôt n'a été modifié. `legacy/` et les fichiers de secrets n'ont pas été lus.
- Le classement « mixte » est indicatif : il repose sur le nombre d'imports et de `subprocess` relevés, sans comptage par test.
