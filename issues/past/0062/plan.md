Ce plan détaille l'exécution séquentielle et entièrement automatisée des deux jalons d'MCA-62 selon la décision `1.1` de l'utilisateur du 18/11/2026 (`design.md` §2), en quatre lots ordonnés sans aucune manipulation manuelle demandée à l'utilisateur.

---

## 0. Vue d'ensemble, règles communes et isolation des clones

### 0.1 Découpage en quatre lots

| Lot | Périmètre | Cases d'« Attendu » préparées | Où tourne le lot |
|---|---|---|---|
| **Lot A** | Ouverture du ticket dans `present/` sur `main`, branche `mca-62-phase2-ui`, **Jalon 1** complet : Quick Start UAT d'interface autonome (`quick-start-ui`) dans la console + fenêtre Chromium dédiée + pilotage `demo-app` par l'IA locale et Playwright (cas normal et cas de régression de double soumission) + publication et contrôle de complétude dans une issue Forgejo (`R4`), tests unitaires hors cluster | Cases 2 et 3 (code et tests hors cluster) | Clones `/tmp/mca-62-suivi` (`main`) et `/tmp/mca-62` (`mca-62-phase2-ui`) |
| **Lot B** | **Jalon 2 (code, image et tests hors cluster)** : construction et mesure de l'image unifiée `mca-ui-runner` (`openhands-tools==1.53.0` + `run_repair.py` + `llm_preflight.py` + `/usr/local/bin/mca-ui-test`), contrat (`build.start`, `ui_ai_enabled`), worker (`run_repair.py`, `run_ui_agent.py`), contrôleur (`ui_repair_waiver`, sélection `ui_runner` + `3Gi`), scripts Day-0 / cache hors-ligne (`BUILD_UI_RUNNER=1`, `images.uiRunner` sur le master et le slave), documentation et tests hors cluster | Case 5 | Clone `/tmp/mca-62` (`mca-62-phase2-ui`) et `/tmp/mca-62-suivi` (`main`) |
| **Lot C** | **Preuves réelles bout en bout sur plateforme isolée (`clone-mca62`)** : installation d'une plateforme de test dédiée dans `/tmp/mca-62-banc` (`--init-clone clone-mca62`, `R14`) sans toucher aux plateformes existantes du Mac ni à `/etc/hosts` ; **preuve réelle du Jalon 1** (`bin/console_mca.sh recette quick-start-ui --fil` avec fenêtre Chromium dédiée et vérification API des deux issues Forgejo créées avec captures PNG jointes) ; création de `code/mca/acceptance/demo-ui/` et **preuves réelles du Jalon 2** (`UI-1` nominal, `UI-2` réparation double soumission en 1 essai grâce au navigateur local, `UI-3` mode dégradé `security-first` après 3 `no_patch`, `UI-4` blocage sur rapport incomplet + ≥ 5 inspections réelles sans faux rapport absent) ; désinstallation propre de `clone-mca62` (`R14`, `R16`) | Cases 2, 3 et 6 | Clone `/tmp/mca-62` (`mca-62-phase2-ui`), banc `/tmp/mca-62-banc` (`clone-mca62`) et `/tmp/mca-62-suivi` (`main`) |
| **Lot D** | **Validation finale par le superviseur** : relecture indépendante dans `/tmp/mca62-supervision`, contrôle du SHA livré et de son cache dans un clone de supervision distinct sous /tmp pour un contrôle complet `bin/check_all.sh` avec fichier d'état jetable, cochage des 4 cases restantes d'« Attendu » sur `main` et proposition de fusion sans l'exécuter | Validation et cochage final des cases 2, 3, 5 et 6 | `/tmp/mca62-supervision` |

### 0.2 Règles communes à tous les lots d'exécution (Lots A, B et C)

1. **Zéro geste manuel demandé à l'utilisateur** : aucun clic manuel dans un navigateur, aucune saisie de mot de passe (`sudo` interdit), aucune création manuelle de jeton ni lecture/affichage de secret (`.local/secrets/`, `~/.omlx/api_key`, `~/.config/gh/`).
2. **Isolation stricte des dossiers (`MCA-324`, `R14`)** : les agents d'exécution travaillent uniquement sous `/tmp` (`/tmp/mca-62-suivi` sur `main` pour le suivi, `/tmp/mca-62` sur `mca-62-phase2-ui` pour le code, `/tmp/mca-62-banc` au Lot C pour la plateforme `clone-mca62`). Ils ne modifient jamais `/Users/fire/code/projects/arm/mca`, `/Users/fire/code/projects/arm/mca-studio` ni `/Users/fire/code/projects/arm/mca-studio2`.
3. **Les tests d'abord (`R9`)** : dans les Lots A et B, chaque nouveau test est écrit et **exécuté en échec attendu** avant l'écriture du code correspondant, puis ré-exécuté au vert après implémentation. Aucun test existant n'est supprimé ni assoupli.
4. **Contrôles ciblés uniquement pendant les Lots A, B et C (`AGENTS.md` §3)** : `bin/check_all.sh` n'est lancé qu'une seule fois, au Lot D.
5. **Arrêt propre en cas d'imprévu (§5)** : le superviseur reprend les accords du fil, corrige les écarts techniques et consigne les faits. Le §5 règle les blocages qui subsistent.

---

## 1. Lot A — Ouverture du ticket et Jalon 1 : Quick Start UAT d'interface autonome (`quick-start-ui`) et publication dans Forgejo (`R4`)

### 1.1 Préparation des clones et passage de l'issue dans `present/` (`PROJECT_RULES.md` §4.1)

Dans `/tmp/mca-62-suivi` (cloné depuis `https://github.com/brainztorm/mca.git`, branche `main`), exécuter dans cet ordre exact **trois commits séparés sur `main`** (chacun précédé de `python3 code/mca/tools/check_project_rules.py | grep -q CONFORMES && git diff --check`) :

1. **Commit 1** (`MCA-62 : accord d'exécution cité, étiquette question retirée`) :
   - ajouter dans `issues/future/0062/comments.md` la citation exacte de l'accord d'exécution donné dans le prompt ;
   - retirer `question` de `issues/future/0062/issue.md` (`labels: [enhancement]`).
2. **Commit 2** (`MCA-62 : issue déplacée de future/ à present/`) :
   - uniquement `git mv issues/future/0062 issues/present/0062`, sans aucune modification de contenu dans ce commit.
3. **Commit 3** (`MCA-62 : étiquette in progress`) :
   - passer `labels: [enhancement, in progress]` dans `issues/present/0062/issue.md`, puis pousser sur `origin/main`.

Cloner ensuite `/tmp/mca-62` depuis `https://github.com/brainztorm/mca.git` et créer la branche `mca-62-phase2-ui` (`git switch -c mca-62-phase2-ui`).

### 1.2 Écriture préalable des tests du Jalon 1 (vus en échec avant le code)

Créer `code/tests/test_ui_quickstart.py` et étendre `code/tests/test_console_scenario.py` ainsi que `code/tests/test_console_catalogue.py` :

1. **`code/tests/test_ui_quickstart.py`** (sans cluster ni accès externe, avec serveur HTTP local `demo-app`, faux serveur OpenAI-compatible `oMLX` et faux serveur HTTP Forgejo en mémoire) :
   - `test_injection_regression_double_soumission_garde_npm_test_vert` : vérifie que la variante `regression` produite à partir de `code/demo-app/` passe toujours `npm test` (`0` échec), tandis que son gestionnaire client déclenche une double soumission au clic sur `#add` ;
   - `test_cas_normal_passe_assertions_et_constat_ia` : vérifie que la variante `normal` retourne `unit_ok=True`, `playwright_ok=True` (`attendu=1, observé=1` avant et après rechargement), un constat IA non vide et une capture PNG non vide ;
   - `test_cas_regression_detecte_doublon_malgre_tests_unitaires_verts` : vérifie que la variante `regression` retourne `unit_ok=True`, `playwright_ok=False` (`attendu=1, observé=2`), un constat IA signalant le doublon et une capture PNG non vide ;
   - `test_publication_forgejo_complete_retourne_lien_issue_et_verifie_asset` : vérifie l'enchaînement `POST .../issues` → `POST .../issues/{index}/assets?name=...` → `PATCH .../issues/{index}` → relecture `GET .../issues/{index}` et `GET .../issues/{index}/assets`, l'envoi vers l'IP de passerelle avec en-tête `Host: forgejo.local` quand un fichier d'hôtes privé est utilisé (`R14`), et la présence dans `body` des assertions Playwright, du constat IA et de l'URL de la capture jointe ;
   - `test_publication_forgejo_incomplete_echoue_explicitement` : quatre sous-cas paramétrés (`subTest`) simulant (a) échec du téléversement de la pièce jointe (`assets` vide ou `size == 0`), (b) constat de l'IA vide ou absent du corps relu, (c) section d'assertions Playwright absente du corps relu, (d) `html_url` vide → chacun lève `PublicationIncompleteError` et le point d'entrée CLI écrit `PUBLICATION INCOMPLÈTE` et renvoie un code de sortie non nul ;
   - `test_fenetre_dediee_ouverte_avec_port_cdp_et_refermee_en_sortie_meme_sur_erreur` : vérifie via un double de `Gestionnaire` que la fenêtre Chromium dédiée est ouverte sur un profil isolé `.local/navigateurs/<plateforme>-ui` avec `--remote-debugging-port=127.0.0.1:<port>` (ou `--remote-debugging-port=<port>` lié en local) et systématiquement refermée dans `finally:`.
2. **`code/tests/test_console_scenario.py` et `code/tests/test_console_catalogue.py`** :
   - vérifient que `ID_QUICK_START_UI = "quick-start-ui"` figure dans `QUICK_STARTS`, charge `code/mca/console/scenarios/quick_start_ui.toml`, est accepté par `console_mca.sh recette quick-start-ui` et par `commandes.toml`.

Exécuter :
```bash
PYTHONPATH=code:code/tests python3 -m unittest test_ui_quickstart test_console_scenario test_console_catalogue
```
**Attendu avant implémentation** : échec explicite (`ModuleNotFoundError` / assertions rouges sur `quick-start-ui`).

### 1.3 Implémentation du Jalon 1 (`design.md` §3.1)

1. **`code/mca/console/navigateurs.py`** :
   - ajouter un paramètre optionnel `port_cdp: int | None = None` à `Gestionnaire.ouvrir(...)` (sans modifier le comportement existant lorsqu'il vaut `None`) ajoutant `--remote-debugging-address=127.0.0.1` et `--remote-debugging-port=<port_cdp>` aux arguments Chromium lancés et enregistrés dans `instance.json` (`possedee()` inchangée sur `--user-data-dir=`).
   - attribuer un profil propre au Quick Start et conserver le vrai contexte de plateforme pour la passerelle et les liens Forgejo. Restreindre les actions de l’IA à l’origine loopback de la copie courante et à ses contrôles. Vérifier ouverture, fermeture et routage réel des liens du clone au lot C.
2. **`code/mca/acceptance/ui_driver.js`** :
   - script Node utilisant `playwright` depuis `NODE_PATH` (`.local/ui-playwright/node_modules`) :
     - se connecte à la fenêtre Chromium dédiée via `chromium.connectOverCDP(cdpUrl)` (ou lance Chromium headless uniquement si `--headless-fallback` est explicitement passé en mode sans écran `--repondre-oui`) ;
     - expose deux actions JSON sur `stdin`/`stdout` ou par sous-commandes : l'exécution pas à pas des actions demandées par l'IA (`navigate`, `snapshot`, `fill`, `click`, `reload`) dans l'onglet visible, puis la vérification déterministe Playwright du même geste (un seul clic sur `#add` avec un titre témoin horodaté, mesure du nombre de `li` contenant ce titre après la réponse au clic puis après une navigation GET vers `/tasks`, assertion `observé === 1` et capture plein cadre `.png`).
3. **`code/mca/acceptance/ui_quickstart.py`** :
   - initialise au besoin `.local/ui-playwright/` à partir de `code/images/playwright-test/package.json` et `code/images/playwright-test/package-lock.json` (`PLAYWRIGHT_SKIP_BROWSER_DOWNLOAD=1 npm ci --silent`, `R16`) ;
   - résout l'adresse de la passerelle Kubernetes (`passerelle(contexte)`) pour joindre `http://forgejo.local` via `Host: forgejo.local` sans dépendre de `/etc/hosts` (`R14`, `R17`), et lit le jeton administrateur Forgejo et la clé `oMLX` depuis les fichiers de la plateforme sans jamais les afficher dans les journaux ;
   - ouvre la fenêtre Chromium dédiée via `Gestionnaire` (rôle `"ui"`, profil isolé sous `.local/navigateurs/`) et garantit sa fermeture dans `finally:` ;
   - rejoue séquentiellement `normal` puis `regression` (copie jetable de `code/demo-app/` dans `/tmp` injectant dans `renderTasks()` de `app.js` l'écouteur supplémentaire sur `#task-form` / `#add` qui déclenche un second `POST /tasks` au clic, tout en gardant `npm test` vert) :
     1. `npm ci --ignore-scripts` à partir du verrou puis `npm test` dans chaque copie indépendante. Vérifier que le serveur reçoit exactement un POST en mode normal et deux en mode défectueux pour un seul clic et le même titre dans chaque variante ;
     2. serveur local `node index.js` sur `127.0.0.1:<port_libre>` vérifié sur `/health` = 200 (éteint par `os.killpg` dans `finally:`) ;
     3. boucle d'outils `oMLX` (`OMLX_UI_MODEL`, `/v1/chat/completions`) pilotant `demo-app` dans la fenêtre Chromium dédiée et produisant le constat en français ;
     4. assertions Playwright après la réponse au clic puis après une navigation GET vers `/tasks` + capture PNG ;
     5. `publier_issue_ui_forgejo(...)` créant l'issue dans `ci-admin/demo-app`, téléversant la capture PNG en pièce jointe, mettant à jour le corps Markdown et vérifiant par relecture API la complétude intégrale (sinon `PUBLICATION INCOMPLÈTE : ...`, code `1`) ;
   - affiche en sortie standard les deux URL d'issues Forgejo (`ISSUE NORMAL : http://forgejo.local/...`, `ISSUE RÉGRESSION : http://forgejo.local/...`) et conclut `QUICK START UI : CONFORME` uniquement si la variante normale a réussi (`observé=1`), la variante défectueuse a été détectée (`observé=2` alors que `npm test` est vert) et les deux issues sont complètes.
4. **Intégration CLI, console, nettoyage et manuels** :
   - `bin/acceptance_mca.sh` : sous-commande `ui-quickstart` appelant `ui_quickstart.py` (en levant/restaurant proprement le mode test ou en lisant l'état actif) ;
   - `bin/teardown_mca.sh` : suppression de `.local/ui-playwright` et `.local/navigateurs` lors du retrait de la plateforme (`R16`, visible aussi dans `--check`) ;
   - `code/mca/console/scenario.py`, `code/mca/console/console.py`, `code/mca/console/scenarios/quick_start_ui.toml`, `code/mca/console/commandes.toml`, `bin/console_mca.sh` : enregistrement de `quick-start-ui` dans la page **Recette** (page des tests) et en CLI ;
   - `docs/manuals/commands/all-commands.md` et `docs/testing/acceptance/user-acceptance-plan.md` : documentation de `bin/console_mca.sh recette quick-start-ui` et `bin/acceptance_mca.sh ui-quickstart`.

Inscrire les nouveaux tests dans le catalogue de `bin/check_all.sh`. Vérifier la relecture du contenu du PNG joint et la correspondance avec la capture du cas joué.

### 1.4 Vérifications de fin du Lot A, commit et compte rendu

Exécuter dans `/tmp/mca-62` :
```bash
for script in bin/acceptance_mca.sh bin/teardown_mca.sh bin/console_mca.sh; do /bin/bash -n "$script" || exit 1; done
shellcheck bin/acceptance_mca.sh bin/teardown_mca.sh bin/console_mca.sh
node --check code/mca/acceptance/ui_driver.js
PYTHONPATH=code:code/tests python3 -m unittest test_ui_quickstart test_console_navigateurs test_console_scenario test_console_catalogue test_carte_des_tests
python3 code/mca/tools/check_project_rules.py | tail -1
git diff --check
```
**Attendu** : tous les codes de retour à `0`, `OK` sur tous les modules `unittest`, `RÈGLES DU PROJET : CONFORMES`.
Commiter et pousser sur `mca-62-phase2-ui` (`MCA-62 : lot A — Quick Start UAT d'interface et publication Forgejo`), puis consigner l'entrée d'exécution du Lot A dans `/tmp/mca-62-suivi/issues/present/0062/comments.md` sur `main` et pousser.

---

## 2. Lot B — Jalon 2 (code, image et tests hors cluster) : `mca-ui-runner`, `run_repair.py`, contrôleur et GitOps

### 2.0 Mesure préalable

Sur le banc identifié, résoudre le rôle repair-node dans `versions.lock` et retrouver sa référence et son archive dans `images.txt`. Procéder de même pour le rôle ui-runner si présent. Sinon, construire la version de référence avec le Dockerfile et les verrous du SHA initial dans un clone temporaire. Relever le digest, l’architecture et les octets de l’archive avant tout enrichissement. Une estimation ou une base Playwright seule ne remplit pas ce préalable. Le build peut contacter les dépôts apt, pip et npm et le CDN du navigateur. Consigner précisément toute indisponibilité.

### 2.1 Écriture préalable des tests du Jalon 2 (vus en échec avant le code)

Dans `/tmp/mca-62` (branche `mca-62-phase2-ui`), ajouter les tests unitaires suivants avant toute modification du code correspondant :

1. **`code/tests/test_mca_core.py`** :
   - `test_normalize_project_build_start_par_defaut_et_personnalise` (`build.start == "npm start"` par défaut pour `profile: node`, surchargeable) ;
   - `test_ui_ai_enabled_et_ui_steps_mode_playwright_seul_13_etapes` (`ui.fixed` sans `ui.ai` → `ui_ai_enabled` faux, `playwright-fixed` présent sans `ui-agent-request`) ;
   - `test_step_labels_incluent_playwright_fixed_et_ui_agent_request` ;
   - `test_build_repair_prompt_mentionne_mca_ui_test_quand_ui_present`.
2. **`code/tests/test_mca_controller.py`** :
   - `test_repair_failed_playwright_fixed_security_first_pose_ui_repair_waiver_et_relance_pipeline` : après 3 retours `no_patch` sur `playwright-fixed` d'une PR Renovate retirant ≥ 1 faille, vérifie que `repair_failed()` ne passe **pas** en `escalated`, pose `ui_repair_waiver` borné à `head_sha`, appelle `restart_pipeline()`, puis qu'au passage suivant (`preview-ready` + `publish-evidence` verts, sans nouveau `head_sha`) la PR est promue avec l'étiquette `mca-degraded` ;
   - `test_repair_failed_ui_agent_request_security_first_promeut_en_degrade` : même vérification pour `ui-agent-request` ;
   - `test_repair_failed_playwright_fixed_strict_ou_pr_humaine_escalade` : vérifie qu'une PR humaine ou en mode `strict` escalade bien après 3 tentatives ;
   - `test_ui_repair_waiver_invalide_si_head_sha_change` : vérifie qu'un nouveau commit annule la dérogation ;
   - `test_start_repair_utilise_image_ui_runner_et_3gi_quand_ui_actif` : vérifie que `start_repair()` choisit `core.local_image("ui_runner")` et `3Gi` pour un projet doté d'un bloc `ui`, et garde `repair_node` (`2Gi`) pour un projet sans bloc `ui` ;
   - `test_contrat_playwright_seul_promu_sans_ui_agent_request` : vérifie que `validated_conditions()` accepte un contrat `ui.fixed` sans `ui.ai`.
3. **`code/tests/test_run_repair.py`** :
   - `test_mca_ui_test_lance_serveur_verifie_health_execute_playwright_et_tue_groupe` : démarre un petit serveur HTTP Node sur `PORT`, exécute un faux binaire `playwright` vérifiant `BASE_URL`, contrôle le nettoyage complet du groupe de processus (`os.killpg`) et l'absence de fichier suivi modifié hors du patch ;
   - `test_run_repair_rejette_patch_en_no_patch_si_mca_ui_test_echoue_malgre_npm_test_vert` : prouve qu'un correctif qui passe `npm test` mais échoue à `mca-ui-test` n'est pas commité et retourne `status="no_patch"`.
4. **`code/tests/test_run_ui_agent.py`** :
   - `test_message_event_assistant_avec_guillemets_et_retours_ligne_sans_finish_extrait_rapport` : reproduit exactement le constat `F29` (`MessageEvent` texte contenant `<report>{... "summary": "Bouton \"Ajouter\"\nligne 2" ...}</report>` sans `FinishAction`) et vérifie que `parse_report()` extrait un rapport valide au lieu de conclure « absent ».
5. **`code/tests/test_download_script_helpers.sh`** :
   - vérifie que `BUILD_UI_RUNNER` vaut `1` par défaut et reste désactivable par `BUILD_UI_RUNNER=0`.

Exécuter ces 5 suites de tests et constater leurs échecs attendus avant implémentation.

### 2.2 Implémentation du Jalon 2 (`design.md` §3.2 à §3.4)

1. **Image unifiée `mca-ui-runner` et verrou pip** :
   - `code/images/locks/ui-runner.pip.txt` : résoudre explicitement `openhands-tools==1.53.0` et le SDK dans la même image ARM64, figer les versions effectivement installées et vérifier `pip check` ainsi que les imports des deux workers ;
   - `code/mca/workers/mca_ui_test.py` : implémenter le lanceur local (`127.0.0.1:<port_libre>`, attente `HTTP 200` sur `health_path`, lancement de `playwright test --config <config> --output /workspace/repo/.mca/playwright/results`, extinction `SIGTERM`/`SIGKILL` du groupe de processus dans `finally:`) ;
   - `code/images/Dockerfile.ui-runner` : copier `run_repair.py`, `llm_preflight.py` et `mca_ui_test.py` dans `/opt/mca/`, installer `/usr/local/bin/mca-ui-test` (`chmod 0755`), conserver `node /opt/mca/mca-browser-check.js`.
2. **Workers, noyau et contrôleur** :
   - `code/mca/workers/run_repair.py` : exécuter `mca_ui_test` après `contract["test"]` lorsque `ui.fixed.config` est défini ;
   - `code/mca/workers/run_ui_agent.py` : extraire directement le texte de `MessageEvent` assistant vers `("agent-report", raw_text)` et passer `strict=False` partout dans `parse_report()` ;
   - `code/mca_core.py` : ajouter `build.start`, `ui_ai_enabled()`, mettre à jour `ui_steps()`, `STEP_LABELS` et `build_repair_prompt()` ;
   - `code/mca_controller.py` : implémenter `ui_repair_waiver` + `restart_pipeline()` après trois véritables retours sans correctif sur une défaillance UI établie. Un Job perdu, une panne technique, un rapport non concluant ou un refus de politique suivent leur traitement dédié et ne justifient pas cette dérogation, adapter `ui_tolerance()`, `ui_agent_request()`, `validated_conditions()` et `start_repair()` (`ui_runner` + `3Gi`).
   - tester le chemin complet du contrat public vers le Job puis vers le lanceur (démarrage, santé, configuration Playwright, délai), ainsi que le refus de soumettre un patch rouge en UI. Adapter l’invite effectivement importée dans `code/mca/workers/mca_worker_common.py`. Exercer le callback avec un événement assistant réel dans sa forme et un rapport authentiquement incomplet.
   - tester les contrats sans UI, Playwright seul, inspection facultative et obligatoire, de la validation publique à la promotion. Une relance de pipeline exige une PR ouverte, le SHA courant et un seul redémarrage y compris après reprise du contrôleur. La promotion exige les portes obligatoires vertes, la préproduction au bon digest et les preuves du nouveau pipeline. Tester les refus sur PR humaine, politique stricte, absence de faille retirée et porte obligatoire rouge.
   - inclure les nouveaux fichiers du worker dans le contexte de build et dans les sources de l’empreinte image. Installer explicitement les paquets nécessaires au moyen du fichier de contraintes pip.
3. **Suite Playwright de `demo-app`, scripts hors-ligne / Day-0 et documentation** :
   - `code/demo-app/tests-ui/tasks.spec.js` : vérifier `toHaveCount(1)` sur la tâche créée après le clic et après une navigation GET sur `/tasks` ;
   - `bin/offline_images_download_script_kiac_mca.sh` : `BUILD_UI_RUNNER="${BUILD_UI_RUNNER:-1}"` ;
   - `bin/mca-init-day0-kiac_mca.sh` : charger `mca-ui-runner` dès que son `.tar` est présent et publier `images.uiRunner` dans le dépôt commun du master que suit le slave. Décoder le YAML et vérifier que les valeurs de `uiRunner` et `renovate` sont distinctes, avec les images résolues sur les deux rôles ;
   - mettre à jour `docs/architecture/controller.md`, `docs/testing/strategy.md` ainsi que `docs/vision.md` et `docs/manuals/administrator/business-rules.md` (§`R4`, état livré). Actualiser les assertions de phase 1 qui vérifiaient l’ancien choix par défaut.

### 2.3 Mesure réelle de la taille de `mca-ui-runner` (case 5 d'« Attendu »)

Construire l’image enrichie dans un clone avec cache privé. Relier le rôle dans `versions.lock` à la référence complète puis au fichier tar dans `images.txt`. Relever `container image inspect` sur cette référence et `stat -f '%z'` sur les archives. Consigner architecture, digests, octets et différence avec la mesure du §2.0. Le cache de l’atelier reste en lecture seule.

### 2.4 Vérifications de fin du Lot B, commit et compte rendu

Exécuter dans `/tmp/mca-62` :
```bash
for script in bin/offline_images_download_script_kiac_mca.sh bin/mca-init-day0-kiac_mca.sh code/tests/test_download_script_helpers.sh; do /bin/bash -n "$script" || exit 1; done
shellcheck bin/offline_images_download_script_kiac_mca.sh bin/mca-init-day0-kiac_mca.sh code/tests/test_download_script_helpers.sh
code/tests/test_download_script_helpers.sh
PYTHONPATH=code:code/mca/workers:code/tests python3 -m unittest test_mca_core test_mca_controller test_run_repair test_run_ui_agent test_repair_prompt test_carte_des_tests
code/tests/test_day0_generation.sh
code/tests/test_governance.sh
python3 code/mca/tools/check_project_rules.py | tail -1
git diff --check
```
Commiter et pousser sur `mca-62-phase2-ui` (`MCA-62 : lot B — image mca-ui-runner, réparation avec navigateur et contrôleur`), puis consigner l'entrée d'exécution du Lot B (avec la mesure exacte de `mca-ui-runner`) dans `comments.md` sur `main` et pousser.

---

## 3. Lot C — Projet `demo-ui` et preuves réelles bout en bout sur plateforme isolée (`clone-mca62`)

### 3.1 Création de `code/mca/acceptance/demo-ui/`

Dans `/tmp/mca-62` (`mca-62-phase2-ui`) :
1. Créer `code/mca/acceptance/demo-ui/` sur le modèle de `code/mca/acceptance/demo-break/` :
   - code applicatif Node repris de `code/demo-app/` avec `playwright.config.js` et `tests-ui/tasks.spec.js` (incluant `toHaveCount(1)` après la réponse au clic puis après une navigation GET vers `/tasks`) ;
   - `contract.yaml` déclarant `profile: node`, `build.start: "npm start"`, `policy.mode: security-first` (`tolerated_steps: ["playwright-fixed", "ui-agent-request"]`), `ui.fixed` (`config: playwright.config.js`, `timeout_seconds: 180`) et `ui.ai` (`enabled: true`, `required: true`, 3 parcours `home`, `tasks`, `validation` avec leurs `must_observe`).
2. Étendre si nécessaire `bin/acceptance_mca.sh` (avec test associé) pour permettre l'ajout/retrait propre de `demo-ui` et le pilotage automatisé des scénarios `UI-1` à `UI-4`, et documenter ces scénarios dans `docs/testing/acceptance/user-acceptance-plan.md`.

### 3.2 Installation de la plateforme isolée `clone-mca62` (`R14`, sans `sudo` ni touche aux autres clones)

1. Pousser d’abord le projet, ses tests et son contrat, relever leur SHA et vérifier que le clone de banc est exactement à cette révision. Cloner la branche `mca-62-phase2-ui` dans `/tmp/mca-62-banc` et initialiser son identité isolée :
   ```bash
   bin/mca-init-day0-kiac_mca.sh --init-clone clone-mca62 --cache-from /Users/fire/code/projects/arm/mca
   bin/offline_images_download_script_kiac_mca.sh
   bin/mca-init-day0-kiac_mca.sh
   bin/mca-init-day0-kiac_mca.sh --platforms-check
   ```
   **Attendu** : `clone-mca62` installée et en `Pause`, `values-published.yaml` contient `images.uiRunner`, `--platforms-check` retourne `PLATEFORMES : GO (code 0)`, aucun fichier de `/Users/fire/code/projects/arm/mca*` ni `/etc/hosts` n'a été touché.

Vérifier la finalisation et une première PR exécutée par Woodpecker avant la campagne. Conformément à la décision 2.1, limiter l’activation autonome de Woodpecker à ce banc d’MCA-62. Vérifier son identité et son reçu de propriété, utiliser les identifiants de laboratoire et les routes isolées du clone, réutiliser un jeton valide et vérifier l’utilisateur Woodpecker. Tester le refus d’un autre nom, d’un reçu incohérent, d’un dossier étranger et d’une redirection vers une autre plateforme. L’IA reste réelle. Un GO de coexistence et une installation en Pause seuls ne prouvent pas la CI. Vérifier le suivi effectif par le slave et la disponibilité de l’image sur les deux rôles en appliquant puis retirant par PR GitOps le contrat de démonstration sur le master `clone-mca62` et son pair temporaire `test-gitops-1-clone-mca62` (accord du 19/11/2026). Le superviseur prépare et retire ce pair avec le kit de recette. Consigner les deux identités, les révisions appliquées et le retrait.

### 3.3 Exécution des cinq preuves réelles sur `clone-mca62`

1. **Preuve réelle Jalon 1 (`P1-QS-UI`, cases 2 et 3)** :
   - exécuter `bin/console_mca.sh recette quick-start-ui --fil` depuis `/tmp/mca-62-banc` ;
   - vérifier : (a) ouverture puis fermeture propre de la fenêtre Chromium dédiée (`ps` ne montre aucun processus Chromium résiduel du profil `.local/navigateurs/clone-mca62-ui`), (b) code `0` et verdict `QUICK START UI : CONFORME`, (c) relecture directe par API Forgejo des deux issues créées dans `ci-admin/demo-app` confirmant les assertions Playwright (`observé=1` puis `observé=2`), les constats de l'IA locale et les deux pièces jointes PNG (`size > 0`) ;
   - remettre les historiques à vierge : `CONFIRM_RECETTE=1 bin/reset_mca.sh acceptance` (`check-clean` = `GO`, `R15`).
2. **Preuve réelle `UI-1` (nominal CI/CD à 14 étapes, ex-MCA-101)** :
   - enregistrer `demo-ui` avec `bin/acceptance_mca.sh project add demo-ui`, qui sème le dépôt, la base GitOps et le contrat, lever la Pause (`bin/pace_mca.sh on`) et ouvrir une PR valide ajoutant une route ou un libellé conforme sur `demo-ui` ;
   - vérifier que les **14 étapes** Woodpecker passent au vert (`playwright-fixed` et `ui-agent-request` inclus), que les captures PNG des 3 parcours figurent dans le paquet de preuves, et que la PR est fusionnée et promue en production (`/health` = 200).
3. **Preuve réelle `UI-2` (réparation d'interface avec navigateur local, ex-MCA-20)** :
   - ouvrir sur `demo-ui` une PR introduisant la régression de double soumission au clic sur `#add` dans `app.js` : `regression` (`npm test`) passe au vert dans Woodpecker, mais `playwright-fixed` échoue (`toHaveCount(1)` reçoit `2`) ;
   - vérifier dans les logs du Job `repair` qu'il tourne bien dans la référence ui-runner résolue du manifeste (`3Gi`), exécute `mca-ui-test` en local avant de pousser son correctif, répare au premier essai (numéro de tentative, liste des Jobs et trace du lanceur local avant publication) et produit un seul commit (fin de la réparation « à l'aveugle »), puis que le pipeline suivant passe les 14 étapes et promeut en production.
4. **Preuve réelle `UI-3` (mode dégradé `security-first` après 3 `no_patch`, `R1` et `R4`)** :
   - soumettre sur `demo-ui` une PR de sécurité de `renovate` retirant ≥ 1 faille de `main` tout en portant un échec d'interface non réparable dans les chemins autorisés (assertion de recette insatisfaisable dans le scénario réservé au test, protégée des modifications de l’agent) ;
   - vérifier qu'après 3 retours `no_patch` du Job `repair`, le contrôleur **n'escalade pas**, pose `ui_repair_waiver`, relance une fois le pipeline pour recréer la préproduction et promeut en production avec l'étiquette `mca-degraded` et le commentaire d'information (`R6`).
5. **Preuve réelle `UI-4` (blocage sur rapport incomplet et non-reproduction de `F29`)** :
   - vérifier sur une PR humaine qu’une PR aux tests Playwright verts mais au rapport IA incomplet (parcours requis sans capture) bloque la fusion et escalade (`mca-escalated`) ;
   - totaliser sur la campagne au moins **5 exécutions réelles consécutives** de `ui-agent-request` avec `Qwen3.5-9B-MLX-4bit` (en complétant par des relances sur `demo-ui` si nécessaire) et vérifier `0` faux positif « rapport absent » dans les journaux du worker et du contrôleur.

### 3.4 Retrait propre de `clone-mca62`, commit et compte rendu du Lot C

1. Remettre en Pause et vérifier la santé avant démontage : `CONFIRM_RECETTE=1 bin/acceptance_mca.sh quit` puis `bin/mca-init-day0-kiac_mca.sh --verify` (`EXIT=0`).
2. Retirer entièrement la plateforme d'essai `clone-mca62` :
   ```bash
   CONFIRM_DESTROY=clone-mca62 bin/teardown_mca.sh
   bin/mca-init-day0-kiac_mca.sh --platforms-check
   ```
   **Attendu** : `clone-mca62` absente de `kiac get clusters`, aucun conteneur, tunnel ni navigateur résiduel, `--platforms-check` → `GO`, clé oMLX du Mac intacte (`R14`, `R16`).
3. Pousser tout ajustement éventuel de `demo-ui` / documentation sur `mca-62-phase2-ui`, consigner tous les relevés horodatés des preuves `P1-QS-UI` et `UI-1` à `UI-4` dans `comments.md` sur `main`, et pousser.

---

## 4. Lot D — Validation finale par le superviseur (`bin/check_all.sh` et cochage des cases)

Exécuté par le superviseur après vérification indépendante des Lots A, B et C (`supervision.md` §6) :

1. Créer un clone distinct du superviseur sous `/tmp` à la révision publiée sur `mca-62-phase2-ui`. Vérifier le SHA et y aligner une copie privée du cache si nécessaire.
2. Dans ce clone, exécuter le contrôle complet avec un fichier d’état jetable et garder son journal dans `.local/state/validation-mca62/`. Relever le vrai code de sortie de `bin/check_all.sh`, le nombre de tests, `OK` et le verdict final.
3. Vérifier `git status --short` dans le clone de contrôle. Le suivi se fait dans le clone de `main` sous `/tmp`.
4. Si `EXIT=0`, cocher sur `main` les 4 cases restantes d'« Attendu » dans `issues/present/0062/issue.md` (les 6 cases sont alors `[x]`), consigner l'entrée de supervision finale dans `comments.md`, vérifier `check_project_rules.py` (`CONFORMES`), commiter, pousser et proposer la commande de fusion sans l'exécuter.

**Reprise du 19 novembre.** Le premier passage, à la tête de branche `a31010e`, a échoué sur trois contrôles. Trois précisions s'ajoutent, détaillées dans `supervision.md` §5 à §7 :

- la validation porte sur l'arbre fusionné : `main` a reçu des fichiers de règles que la branche n'a pas, le contrôle complet se joue donc sur une fusion d'essai locale de la branche dans `main` ;
- le moteur de conteneurs est démarré et l'image du contrôleur des sources est présente avant le contrôle, sans quoi `test_gitops_yaml` échoue ;
- le lot E corrige le seul test `test_elements_colores_des_autres_ecrans`, rendu faux par le jalon 1 (la quatrième entrée de la page Tests est désormais lançable), puis le lot F fusionne et clôt, l'arbre fusionné étant prouvé identique à l'arbre validé par son empreinte hors `issues/`.

---

## 5. Procédure d'arrêt en cas d'imprévu

Le superviseur diagnostique les échecs, corrige dans le périmètre approuvé et reprend la recette. La procédure d’arrêt ci-dessous s’applique lorsqu’il reste une décision nouvelle à prendre ou qu’aucune opération autorisée ne peut faire progresser le ticket.
1. Ne modifier aucun test existant et n'improviser aucun contournement hors périmètre.
2. Si `clone-mca62` est démarrée et qu'un arrêt intervient au Lot C, refermer toute fenêtre dédiée ouverte et remettre `clone-mca62` en `Pause` (`CONFIRM_RECETTE=1 bin/acceptance_mca.sh quit`) pour ne laisser aucun travail automatique tourner en tâche de fond (`R10`).
3. Commiter et pousser sur `mca-62-phase2-ui` le travail en cours (préfixé `MCA-62 : WIP, non validé : ...` s'il n'est pas validé), écrire le constat factuel dans `comments.md` sur `main`, pousser, puis vérifier `git status --short` et `git log @{u}..` vides dans les clones de travail. Si une décision demeure ouverte, présenter cet arbitrage au format `user-arbitration`.
