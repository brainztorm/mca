## 2026-11-19 08:51 — utilisateur

« fais moi un nouveau ticket inspiré du 62 et MCS (qui est en cours de ralisation sur macstudio1 : ne le gene pas !) »

« Ce qui a deja été fait doit toujours fonctiner et restr dans la console ! *** je veux juste rajouter sanas gerner l'existant ***. »

« PB secu renovate -> IA corrige les test unitaire, corrige un souci d'interface aussi puis fait comme MCS. »

« Fait moi les specs , fait demande d'arbitrage si tu es pas sur ou pour confirmer et bien etre sur »

## 2026-11-19 08:51 — Codex

La fiche et la spécification rapprochent le Quick Start MCA MCS et la double soumission d’MCA-62. Le choix 1 précise si le défaut apparaît avec la mise à jour ou s’il est déjà présent dans l’application de départ. La demande porte sur la création et la publication du ticket.

Vérification documentaire sur macstudio2, `python3 code/mca/tools/check_project_rules.py` a rendu « CONFORMES » avec zéro exception. Aucun test de code ni essai sur plateforme lancé pour cette spécification.

## 2026-11-19 08:58 — utilisateur

« l'ideal serait que la faile et/ou correction test uniotaire, créer le bug d'intreface qui soit corriger ensuite ... »

## 2026-11-19 08:58 — Codex

Arbitrage fonctionnel 1 résolu pour la spécification. La version vulnérable démarre avec un ajout de tâche correct. La mise à jour de sécurité, la correction applicative qui fait repasser les tests unitaires ou leur combinaison provoque le doublon. L’IA corrige ensuite la double soumission sur la même PR. Le ticket reste dans `future/`.

## 2026-11-19 09:07 — utilisateur

« tu as 10 min pour faire les spec d'implementation sinon »

## 2026-11-19 09:07 — Codex

Le plan et sa supervision détaillent quatre lots. Le mécanisme proposé utilise l’erreur d’aperçu Markdown après une création de tâche déjà confirmée. Le parcours doit montrer sur la même PR les quatre mesures réelles, puis la promotion et le démarrage en production. Le mécanisme reste à prouver au lot A. L’étiquette `question` signale le plan prêt en attente d’une décision d’exécution, conformément à la règle de suivi. L’arbitrage sur l’origine du doublon est clos.

Points d’intégration relus sur les versions GitHub de MCS (`26dfdb3`) et d’MCA-62 (`7d97858`). La préparation du candidat, le contrôle final du worker, la publication des captures et les points d’entrée de console ont été vérifiés en lecture seule. La campagne de macstudio1 n’a pas été sollicitée.

Vérification documentaire sur macstudio2 : `python3 code/mca/tools/check_project_rules.py` a rendu « CONFORMES » avec zéro exception. Aucun test de code lancé.

## 2026-11-19 09:20 — utilisateur

« tu reprends le 379 qui concerne un UAT demo MCS+la 62 en gros. verifie que les specs sont biens et, idem pour les specs d'implemetnation pour q'un agent moins inteligent puis executer et realiser ce ticket »

« tout est sur gtihub »

« et met tourt la ausii »

« ne me demande rien concernant github je t'autorise a commiter pousser etc pour bien travailler sur ta branche »

« tubpeux p^rendre le temps que tu veux pour faire les travaux demander »

## 2026-11-19 10:05 — Claude (Fable 5.2, revue)

Revue des spécifications demandée par l'utilisateur, faite seul et au premier plan, en lecture seule, sur MacStudio2. Lu sur GitHub : le ticket à `8cb451f9`, le fil d'MCA-62 à `11022138`, le code de `mca-62-phase2-ui` à `7d978587`. Aucun test, aucune plateforme, aucun code. Le détail est dans `review-fable.md`.

Verdict : la fiche et la conception sont bonnes sur le parcours. Le plan et la supervision du 19/11 09:07 ne suffisaient pas pour un agent d'exécution : aucun fichier du témoin n'était décrit, « le parcours actif » n'a pas de définition dans le contrôleur, un second rapport d'un même Job de réparation est refusé par le code (« rapport déjà reçu »), la console ne sait ni reconnaître une deuxième correction ni lancer une action pendant le suivi, le banc de la preuve réelle et la base de la branche n'étaient pas nommés.

Corrections publiées dans ce commit : `plan.md` réécrit fichier par fichier, `supervision.md` réécrit selon la skill `supervision-plan` (quatre lots, prompts complets, vérifications du superviseur), `design.md` complété par trois arbitrages. `issue.md` est inchangé.

Trois arbitrages attendent l'utilisateur, d'où l'étiquette `question` conservée. Question 1 : les deux corrections de l'IA sont-elles publiées l'une après l'autre sur la PR (recommandé, 1.1) ou en une seule fois avec un état intermédiaire rejoué (1.2). Question 2 : le nouveau test se prépare-t-il et se quitte-t-il comme MCA MCS (recommandé, 2.1), ce qui recadre la neuvième case de la fiche, ou de façon isolée (2.2). Question 3 : la preuve réelle se joue-t-elle sur l'atelier de macstudio2 (recommandé, 3.1), sur le banc d'MCA-62 plus tard (3.2) ou sur un banc jetable neuf (3.3). Le plan et la supervision suivent 1.1, 2.1 et 3.1 ; une autre réponse à 1 ou 2 fait réécrire les lots B et C.

Risque principal relevé dans le fil d'MCA-62 : sur `clone-mca62`, le modèle local a proposé deux faux correctifs de la double soumission (accolade mise en commentaire, déduplication des titres) qui passaient le comptage des lignes. Le témoin d'MCA-379 est donc conçu pour qu'ils échouent : comptage des envois du clic, aucune erreur de page, aperçu exigé, deux ajouts volontaires du même titre acceptés ; et la cause à réparer est une ligne côté serveur, visible dans le journal du serveur.

Non prouvé à ce stade : le mécanisme du témoin n'a pas été exécuté, le lot A le prouve sur quatre états et s'arrête s'il ne tient pas. Constat sans rapport avec le ticket : dans l'atelier de MacStudio2, la branche `main` locale porte un commit `3a315fea` identique à `48ff436f` déjà sur GitHub ; elle n'a pas été touchée, ce suivi est publié depuis un clone propre de `main`.

Vérification documentaire sur MacStudio2 : `python3 code/mca/tools/check_project_rules.py` → « CONFORMES ». Aucun test de code lancé, conformément à la règle des modifications documentaires.

## 2026-11-19 10:36 — utilisateur

« ok pour tes recemmenfadatikons »

## 2026-11-19 10:45 — Claude (Fable 5.2, revue)

Décision de l'utilisateur consignée : les trois recommandations de la revue sont retenues. Option 1.1 : les deux corrections de l'IA sont publiées l'une après l'autre sur la PR de sécurité. Option 2.1 : le nouveau test se prépare et se quitte comme MCA MCS. Option 3.1 : la preuve réelle se jouera sur l'atelier de macstudio2.

Cette réponse tranche les arbitrages ; elle n'est pas un accord d'exécution (`AGENTS.md`, règle n° 1). Le ticket reste dans `future/` avec l'étiquette `question` : le plan est prêt et attend la décision de l'exécuter. Aucun code n'est écrit, aucune branche de code n'est créée.

Documents mis à jour dans ce commit. `issue.md` : la neuvième case devient « Le nouveau parcours se prépare et se quitte comme MCA MCS. Les entrées MCA MCS, MCA GitOps et interface de la console, leurs projets et leurs contrats sont inchangés. » `design.md` : parcours, preuves, préparation et origine du doublon alignés sur les trois décisions ; les arbitrages y restent, marqués décidés. `plan.md` et `supervision.md` : mention des décisions à la place des hypothèses, message de lancement réduit aux accords qui restent à donner.

La règle qui découle de 1.1 complète la troisième puce de R4 dans `docs/manuals/administrator/business-rules.md`. Cette puce n'existe aujourd'hui que sur la branche d'MCA-62 : elle sera complétée avec le code, au lot B, pour que la référence décrive toujours ce qui est en service.

Vérification documentaire sur MacStudio2 : `python3 code/mca/tools/check_project_rules.py` → « CONFORMES ». Aucun test de code lancé.

## 2026-11-19 14:02 — utilisateur

« si  tu as terminer les spcecs d'implémentation, donne le prompt pour l'executeur »

## 2026-11-19 14:15 — Claude (Fable 5.2, revue)

Avant de remettre le prompt, contre-vérification du plan et de la supervision sur MacStudio2, seul et au premier plan, en lecture seule. La branche `mca-62-phase2-ui` a avancé d'un commit depuis la revue du matin : `a31010e` (« vérifier chaque POST et préserver les ajouts de même titre »), qui change le formulaire et les tests Playwright de `demo-ui`. MCA-62 est à son point d'arrêt, avant son lot D ; sa branche n'est pas fusionnée et porte 13 commits que `main` n'a pas.

Six écarts trouvés, qui auraient arrêté un agent d'exécution, corrigés dans `plan.md` et `supervision.md`. Un : le formulaire et le test du titre vide du témoin suivent `demo-ui` à `a31010e` (champ `required`, aucun `POST` sur un titre vide). Deux : la ligne `local_replay: ui-steps` du contrat du témoin passe du lot A au lot B, car `test_mca_controller.ShippedContractTests` refuse une clé de contrat livré que le code ne lit pas. Trois : `repair_ui_settings` n'ajoute `replay` que hors `always`, car `RepairLoopTests.test_real_start_repair_builds_a_hardened_job_without_credentials` compare ce dictionnaire clé par clé ; `ui_replay_required` lit `replay` avec `always` par défaut, car les tests existants de `test_run_repair.py` posent un `ui_test` sans cette clé. Quatre : le choix JSON ou HTML de `POST /tasks` est donné en code (`String(req.get('accept') || '').includes('application/json')`), jamais `req.accepts()`. Cinq : dans la copie du scénario, les identifiants d'actions, d'étapes et de chapitres restent ceux de `quick_start.toml`, dont `deroule.py` se sert ; deux titres s'ajoutent à `TITRES_ACTIONS`. Six : `tableau_quick_start` affiche aussi le rappel oMLX pour le nouveau parcours.

Précisions ajoutées pour l'exécuteur : modèle du test (`code/tests/test_demo_ui.py`), configuration Playwright du Mac sans `require` et sa ligne de lancement, repères exacts dans `conditions.py`, `scenario.py` et `moteur.py`, listes de projets de démonstration à compléter dans trois documents, commandes de tests de chaque lot élargies aux tests existants concernés (`test_mca_controller`, `test_demo_ui`, `test_console_plateforme`, `test_console_chapitres`).

Mesures sans effet, dans une extraction de `a31010e` sous `/tmp` : `python3 -I /tmp/mca-379-review/mesure_etapes.py` → contrat du témoin valide, 13 étapes de pipeline pour un bloc `ui.fixed` seul (14 pour `demo-ui`), `app.js` et `lib.js` permis à l'agent, `test.js`, `tests-ui/tasks.spec.js`, `playwright.config.js` et `package.json` refusés. Prérequis du lot A relevés sur MacStudio2 : `node --version` → `v26.12.0` ; `npm --version` → `11.20.0` ; `npm view marked@4.0.10 version` → `4.0.10` ; Google Chrome présent ; `ruby` présent. Aucun test du projet lancé.

`supervision.md` décrit maintenant deux façons de lancer : par le superviseur, ou en direct, l'utilisateur collant lui-même le prompt d'un lot dans la session de l'exécuteur. Le prompt du lot A fait alors la préparation : passage dans `present/`, clones, branche `mca-379-uat-mcs-ui`. Coller ce prompt donne l'accord qu'il contient, pour ce lot seulement. Le ticket reste dans `future/` avec `question` tant que ce prompt n'est pas lancé. Le risque sur le modèle local a baissé : d'après la passation d'MCA-62, avec les contrôles renforcés il a réparé la double soumission en deux tentatives sur une PR et en une sur une autre. Reste non prouvé : le mécanisme du témoin, que le lot A exécute en premier.

Vérification documentaire sur MacStudio2 : `python3 code/mca/tools/check_project_rules.py` → « CONFORMES ». Aucun test de code lancé.

## 2026-11-19 14:18 — utilisateur

« J'autorise le passage d'MCA-379 dans present, la création de la branche mca-379-uat-mcs-ui depuis mca-62-phase2-ui, et l'exécution du lot A du plan d'MCA-379 (projet témoin demo-mcs-ui et sa preuve sur quatre états), avec ses tests et ses documents, et rien d'autre. »

## 2026-11-19 14:23 — Codex (GPT-6, exécution)

Machine `scutil --get LocalHostName` → MacStudio2.

Base du ticket `git rev-parse HEAD` → `a31010ec23d4c2c4006e9bba983be09f04123ed6`.

`git rev-parse HEAD` → SHA final de la branche `mca-379-uat-mcs-ui` : `a77d636f72e7bf900311684e66f54826448a7bf4`.

Commits publiés sur la branche : 675929c, d865ad7, a77d636.

`PYTHONPATH=code:code/tests python3 -m unittest test_demo_mcs_ui test_demo_ui test_mca_controller.ShippedContractTests` → OK, 12 tests comptés dont la matrice sautée par défaut.

`MCA_MATRICE_UI=1 PYTHONPATH=code:code/tests python3 -m unittest -v test_demo_mcs_ui.MatriceReelle` → OK, 1 test exécuté, 0 sauté (46,538 s).

État 1 | npm test → 0 échec(s) | Playwright → aucun échec.

État 2 | npm test → 3 échec(s) (marked is not a function) | Playwright → deux ajouts volontaires du même titre donnent deux lignes, l'aperçu du titre s'affiche après l'ajout, un clic sur Ajouter crée une seule tâche, test 2 : 2 lignes pour 1 attendue(s).

État 3 | npm test → 0 échec(s) | Playwright → deux ajouts volontaires du même titre donnent deux lignes, l'aperçu du titre s'affiche après l'ajout, un clic sur Ajouter crée une seule tâche, test 2 : 2 lignes pour 1 attendue(s).

État 4 | npm test → 0 échec(s) | Playwright → aucun échec.

`npm ci --ignore-scripts` → réussi dans les quatre états, avec fichier de verrou inchangé à chaque exécution.

`python3 code/mca/tools/check_project_rules.py` → RÈGLES DU PROJET : CONFORMES (0 exception(s) de la reprise en cours).

Preuve sur quatre copies jetables, avec serveur sur 127.0.0.1. Exécution du lot A uniquement.

## 2026-11-19 14:34 — utilisateur

Après avoir transmis le compte rendu du lot A par l'exécuteur : « regarde si on peut par faire plusieurs lots en meme temps si que ce soit problemeatique pour la qualité du résultat et donne le prochain prompt »

## 2026-11-19 14:45 — Claude (Fable 5.2, supervision)

Vérification du lot A, rejouée seul et au premier plan sur MacStudio2, dans `/tmp/mca-379-verification`, à `a77d636` (base `a31010e`). Verdict : conforme sur les sept points de `supervision.md`, avec un défaut hors liste, à corriger avant le lot B.

`git diff --name-status origin/mca-62-phase2-ui...HEAD` → 22 ajouts sous `code/mca/acceptance/demo-mcs-ui/`, `code/tests/data/demo-mcs-ui/` et `code/tests/test_demo_mcs_ui.py`, et quatre modifications (`bin/check_all.sh`, trois documents) ; rien d'autre.

`grep -c "require('marked')"` sur `lib.js` et `app.js` → `1` et `1`. `grep -c "preview\|application/json" test.js` → `0`. `grep -c "local_replay" contract.yaml` → `0`. `grep -c "req.accepts" app.js` → `0`.

`PYTHONPATH=code:code/tests python3 -m unittest test_demo_mcs_ui test_demo_ui test_mca_controller.ShippedContractTests` → `Ran 12 tests`, `OK (skipped=1)`.

`MCA_MATRICE_UI=1 PYTHONPATH=code:code/tests python3 -m unittest test_demo_mcs_ui.MatriceReelle` → `Ran 1 test in 44.900s`, `OK`. État 1 : 0 échec, Playwright sans échec. État 2 : 3 échecs « marked is not a function », tests 2, 3 et 4 en échec, 2 lignes pour 1 attendue. État 3 : 0 échec, tests 2, 3 et 4 en échec, 2 lignes pour 1 attendue. État 4 : 0 échec, Playwright sans échec. Le mécanisme du témoin, non prouvé jusqu'ici, est donc prouvé hors cluster : la mise à jour seule provoque les deux défauts, la correction de `lib.js` ne répare que les tests unitaires, celle de `app.js` répare le formulaire.

Contre-épreuve dans une copie jetable : `fix-2-app.diff` remplacé par un correctif sans effet (une ligne de commentaire) → la matrice échoue à l'état 4 (`FAILED (failures=1)`, les tests 2, 3 et 4 restent en échec). Le test attrape bien une réparation manquante. Copie supprimée ensuite.

Lecture de `app.js`, `tests-ui/tasks.spec.js`, `test_demo_mcs_ui.py`, des deux correctifs de référence et de la configuration Playwright du Mac : script du formulaire identique au plan, cinq titres exacts, envois et erreurs de page comptés aux tests 2 à 4, zéro `POST` exigé au test 5, choix JSON ou HTML conforme. Sur `main` : le dossier du ticket est dans `present/`, étiquettes `[enhancement, in progress]`, commit `8f4a648` fait de six renommages seuls.

Défaut trouvé : `PYTHONPATH=code/tests python3 -m unittest test_demo_mcs_ui` → `ModuleNotFoundError: No module named 'mca_core'`, `FAILED (errors=1)`. C'est ainsi que `bin/check_all.sh` lance les modules ; `test_demo_mcs_ui.py` n'ajoute pas `code/` au chemin de Python, contrairement à `test_demo_ui.py`. La cause est dans le prompt du lot A, qui prescrivait `PYTHONPATH=code:code/tests` : l'erreur vient de la supervision, pas de l'exécuteur. La correction (trois lignes) ouvre le prompt suivant ; toutes les commandes de `plan.md` et de `supervision.md` s'écrivent désormais avec `code/tests` seul.

Réponse à la demande de l'utilisateur sur le regroupement. Lots B et C dans une même session, l'un après l'autre : oui. Ils ne touchent aucun fichier de code commun (B : `mca_core.py`, deux fichiers des workers, le contrat du témoin ; C : la console, `mcs_ui_proof.py`, le kit), le lot C ne s'appuie pas sur le lot B, et le lot A a été rendu exactement comme le plan le demandait. Garde-fous : le lot C ne commence que si les contrôles du lot B sont conformes, commits séparés par lot, une entrée de fil par lot, puis vérification des deux listes par le superviseur. En parallèle par deux agents : non, même branche et ni fusion ni rebase permis, pour un gain faible. Lot D avec eux : non, il joue le test réel sur la plateforme de l'atelier pendant environ une heure, modifie le cache d'images, et un défaut qu'il trouverait ne s'y corrige pas ; il part d'un code vérifié.

Documents mis à jour dans ce commit. `supervision.md` : un seul prompt pour la reprise du lot A et les lots B et C (§4), listes de vérification des deux lots (§5), lot D réordonné. `plan.md` : chargement des modules de test comme le contrôle complet ; trois lignes de tests existants qui comptent la liste des tests (41 → 42), dont un test d'écran qui demande `.local/venv-console` ; preuve navigateur gardée aussi sur le Mac (`PREUVE LOCALE`), car « Quitter le test » efface le projet et son issue ; au lot D, contrôle complet avant de toucher à la plateforme, relevés lus dans le dossier de session de la console, contrôle complet final à la validation du ticket, après la fusion d'MCA-62.

Non vérifié : la chaîne réelle (lot D) ; le passage du témoin par SonarQube et par la CI de la plateforme. Vérification documentaire : `python3 code/mca/tools/check_project_rules.py` → « CONFORMES ».

## 2026-11-19 14:53 — Codex (GPT-6, exécution)

Accord de l'utilisateur « J'autorise la reprise du lot A (chargement du test test_demo_mcs_ui), puis l'exécution du lot B (clé ui.fixed.local_replay, option 1.1) et du lot C (entrée de console quick-start-mcs-ui et preuve navigateur, option 2.1) du plan d'MCA-379, dans cet ordre et dans la même session, avec leurs tests et leurs documents, y compris la préparation de .local/venv-console par bin/console_mca.sh --installer dans /tmp/mca-379-execution, et rien d'autre. »

`scutil --get LocalHostName` → `MacStudio2`. `git rev-parse HEAD` dans le clone d'exécution → `785b0f67651a4b88bfff1d9ec3aa5891f8079c83`, fin de la reprise du lot A et tête au moment de l'arrêt.

`git pull --ff-only` → branche d'exécution déjà à jour et `main` avancée à `cf373c7` au démarrage. Nouvelle synchronisation de `main` avant l'ajout au fil → déjà à jour.

`PYTHONPATH=code/tests python3 -m unittest test_demo_mcs_ui` → `Ran 4 tests`, `OK (skipped=1)`. Le test sauté est la matrice réelle. `code/tests/test_demo_mcs_ui.py` charge désormais les imports du projet selon le modèle de `test_demo_ui.py`. Commit `785b0f6` poussé sur `mca-379-uat-mcs-ui`.

`rg -n -F 'contract.get("ui_test")' code/mca/workers/run_repair.py` → trois occurrences au total, lignes 209, 272 et 288. `git show origin/mca-62-phase2-ui:code/mca/workers/run_repair.py | rg -n -F 'contract.get("ui_test")'` → mêmes trois lignes. La ligne 288 est la cible du §4 du plan. Les deux autres occurrences préparent les réglages pour le worker et traitent le délai dépassé. Le plan annonce trois autres occurrences, donc quatre au total.

Arrêt avant toute modification du lot B selon la consigne d'arrêt sur écart au plan. Les contrôles B et C, la contre-épreuve, l'installation du venv et le lot D n'ont pas été lancés. Il n'existe pas de SHA de fin B ou C.

1. Pour permettre à la recette de publier la correction unitaire avant de tester le formulaire en préproduction, faut-il reprendre le lot B en modifiant uniquement le déclenchement du rejeu local à la ligne 288 et en préservant les deux autres usages constatés (1.1), ou garder B et C en pause pour réexaminer le plan (1.2) ? L'option 1.1 conserve le comportement par défaut et suit l'option fonctionnelle déjà approuvée. Sans réponse, l'exécution reste à la fin de la reprise A.

## 2026-11-19 15:40 — Antigravity (Gemini 3.1 Pro, supervision)

Reprise de la supervision d'MCA-379 après l'arrêt conforme de l'exécuteur au début du lot B, et relecture intégrale des spécifications des lots B, C et D face au code réel (`785b0f6` sur `mca-379-uat-mcs-ui` et `6019c5f` sur `main`, où MCA-62 vient d'être fusionnée à `3b48f36`), seul et au premier plan sur `MacStudio2` dans un clone isolé sous `/tmp`.

Vérification de la reprise du lot A (`785b0f6`) : `git show 785b0f6` → seules l'insertion de `RACINE` / `code` dans `sys.path` et les annotations `# noqa: E402` ont été ajoutées à `code/tests/test_demo_mcs_ui.py` ; `PYTHONPATH=code/tests python3 -m unittest test_demo_mcs_ui` → `Ran 4 tests in 0.120s`, `OK (skipped=1)`. Reprise du lot A validée ; la question posée par l'exécuteur au fil (option 1.1) relève d'une erreur factuelle de `plan.md` §4 et non d'un arbitrage utilisateur.

Sept écarts ou pièges d'implémentation corrigés dans `plan.md` et `supervision.md` avant relance des lots B et C : (1) lot B, `code/mca/workers/run_repair.py` compte trois `contract.get("ui_test")` au total (lignes 209, 272 et 288) et deux `contract["ui_test"]` (lignes 210 et 290), seule la ligne 288 change, et la liste des documents à mettre à jour est désormais fermée (`business-rules.md` R4, `ai-repair.md` étape 4, `controller.md` §2.9, sans toucher au test `UI-2` de `demo-ui` dans `user-acceptance-plan.md`) ; (2) alignement initial de la branche sur `3f2550a` (tête d'MCA-62 fusionnée dans `main`, zéro conflit vérifié par `git merge-tree --write-tree HEAD origin/main` → `0`), qui rend `TestCouleurs` dynamique sur `scenario.QUICK_STARTS` dans `code/tests/test_console_ui.py` ; (3) lot C, `bin/acceptance_mca.sh` : sur une plateforme dont le contrat publié dans `infra-gitops` n'a pas de bloc `ui`, `controller.yaml` n'injecte pas `MCA_IMAGE_UI_RUNNER` dans `deploy/mca-controller`, ce qui aurait mis `mcs-ui-proof --check` en `NO-GO` et fait échouer les pipelines et réparations de `demo-mcs-ui` ajouté en dérogation locale (`project add demo-mcs-ui`) — le plan spécifie désormais `ui_runner_image_disponible` (lecture du contrôleur puis repli sur `governance_followed_images_json`) ainsi que l'injection et le retrait de `MCA_IMAGE_UI_RUNNER` dans `projet_ajouter` et `projet_retirer_corps` pour les seuls projets locaux à bloc `ui` ; (4) lot C, `mcs_ui_proof.py` : ajout explicite de `ROOT / "code"` à `sys.path` sous `python3 -I`, imports depuis `mca.acceptance.ui_quickstart` et `mca.console.navigateurs`, téléchargement binaire des archives `.tar.gz` hors `ui_quickstart.requete_forgejo`, remise en ordre chronologique des commits de la PR renvoyés du plus récent au plus ancien par Forgejo (`/pulls/<n>/commits`), ciblage de `--project` au lieu de `demo-app`, et émission systématique de `ISSUE MCS-UI` ; (5) lot C, déroulé et scénario : dans `deroule._suivre`, `_avancer_chapitres` s'exécute avant les actions `apres-etape`, `5.7a` et `5.7` passent tous deux à `apres = ["I.2"]`, `preuve-navigateur` et `I.3` s'attachent à `5.7c` (fin complète du chapitre `production`), avec clé `nom` dans chaque condition et pastilles exactes (`🟠` et `🟢`, ancre `6.1`) dans `all-commands.md` ; (6) lot C, liste exacte des lignes impactées dans `test_console_scenario.py` (lignes 751, 758, 760-761, 769, 784, 785 et 800) et `test_console_ui.py` (`TestRecette` lignes 1266-1267 et quatre descentes dans `test_autre_test_bientot` ligne 1284) ; (7) lot D, emplacement réel des traces (`PREUVE CONFORME` et `PREUVE LOCALE` dans `sorties/preuve-navigateur.log` de la session, `fil.py` filtrant les `action_ligne` de gravité `info`) et cycle court de `mca-cluster` selon `controller-short-cycle.md`.

`python3 code/mca/tools/check_project_rules.py` → `RÈGLES DU PROJET : CONFORMES (0 exception(s) de la reprise en cours)`. Prompt des lots B et C prêt dans `supervision.md` §4.

## 2026-11-19 16:00 — Codex (GPT-6, exécution)

Lot B terminé sur `MacStudio2`, SHA `ab7e20b694d15678aa73b225a81215b73cc1e782` (`git rev-parse HEAD`), poussé sur `mca-379-uat-mcs-ui`. `git fetch origin main && git merge --no-edit 3f2550adaeec6e0192bcf712eee6d7fafcb3d099 && git push origin mca-379-uat-mcs-ui` → fusion `5ca7a5d` sans conflit, poussée, `TestCouleurs` dynamique. `PYTHONPATH=code/tests python3 -m unittest test_run_repair.RepairMainTests.test_regression_in_ui_steps_mode_publishes_without_local_replay` avec une copie jetable de l’ancien `run_repair.py` chargée à la place du worker → échec attendu, `mca-ui-test` appelé en trop. `PYTHONPATH=code/tests python3 -m unittest test_run_repair test_repair_prompt test_mca_core test_mca_controller test_demo_mcs_ui test_demo_ui` → 563 tests, `OK (skipped=2)` après relance autorisant le serveur de test en boucle locale, dont l’ouverture de port était refusée par le bac à sable. `python3 code/mca/tools/check_project_rules.py` → `RÈGLES DU PROJET : CONFORMES`.

## 2026-11-19 16:12 — Codex (GPT-6, exécution)

Arrêt du lot C sur `MacStudio2`. `git rev-parse HEAD` → `46d642919ec8c03372a6e896aac8df3173abefff` (WIP non validé, poussé). Le lot B reste validé à `ab7e20b694d15678aa73b225a81215b73cc1e782`. `PYTHONPATH=code/tests python3 -m unittest test_console_conditions` → 36 tests, `OK` (`53825d7`). `PYTHONPATH=code/tests python3 -m unittest test_console_moteur test_console_scenario test_console_deroule test_console_fil` → 302 tests, `OK` (`88607e3`). `PYTHONPATH=code/tests python3 -m unittest test_mcs_ui_proof` → 11 tests, `OK` (`70c435a`). `bash code/tests/test_recette_helpers.sh` → `LES TESTS DU KIT DE RECETTE RÉUSSISSENT`. `bash -n bin/acceptance_mca.sh` → code 0. `bin/acceptance_mca.sh --help` → trois lignes `mcs-ui-proof`. `python3 code/mca/tools/check_project_rules.py` → `RÈGLES DU PROJET : CONFORMES`. `PYTHONPATH=code/tests python3 -` avec le scénario `quick-start-mcs-ui` chargé et des effets simulés → en continu et en pas à pas, si le même relevé constate la production prête et la dette soldée, la console clôt « Preuve navigateur » et ouvre « La vie normale reprend » avant de lancer le navigateur. Le §5.1 suppose que le chapitre suivant est encore ouvert au lancement et le §5.3 place la preuve à l'ouverture de ce chapitre. Le rattrapage des chapitres en continu et le passage en revue des chapitres terminés en pas à pas peuvent tous deux dépasser I.3 dès que 5.7b est constatée. 1. Pour garder la démonstration dans le chapitre de preuve, faut-il attendre la preuve avant d'afficher les étapes suivantes dans ce seul scénario (1.1, recommandé), ou modifier la console pour que tout chapitre attendant une preuve reste affiché même si le relevé connaît déjà le résultat des étapes suivantes (1.2) ? La chaîne continue dans les deux cas. Sans décision, l'inscription reste en WIP. Le catalogue et le scénario n'ont pas reçu leurs documents ni leurs essais finaux. La suite intégrée, l'aide et les tests d'écran de la console, l'installation du venv, la preuve réelle et le lot D n'ont pas été lancés.

## 2026-11-19 16:25 — utilisateur

« la console grade rtien... j'ai dis qua'elle crer un ticket sur forgejo et donc la preuve navigateur vas dedans »

## 2026-11-19 16:39 — Antigravity (Gemini 3.1 Pro, supervision)

Décision de l'utilisateur consignée suite à l'arrêt du lot C (`46d6429`) : l'issue Forgejo créée dans `demo-mcs-ui` est l'unique stockage de la preuve navigateur (aucune copie locale sur le Mac : ni `--evidence-dir`, ni `.local/state/mcs-ui-proof/`, ni `preuve.json`, ni `PREUVE LOCALE`, conformément à R4), et la console n'a pas à maintenir un chapitre affiché pour elle — elle lance la commande, affiche le lien vers l'issue Forgejo et attend `I.3` (`obligatoire = true`) avant tout verdict, même si `5.7b` est déjà constatée sur le même relevé que `5.7c`.

Vérification complète du lot B (`ab7e20b`, après fusion sans conflit `5ca7a5d` de `3f2550a`) sur `MacStudio2` dans un clone isolé : `git diff --stat 5ca7a5d...ab7e20b -- code/mca_controller.py code/mca/workers/mca_ui_test.py` → vide ; `git diff 5ca7a5d...ab7e20b -- code/mca/workers/run_repair.py` → seule la ligne 288 changée avec l'import de `ui_replay_required`, les lignes 209 et 272 intactes ; `git diff 5ca7a5d...ab7e20b -- code/tests` → aucune ligne retirée d'un test existant ; `PYTHONPATH=code/tests python3 -m unittest test_run_repair test_repair_prompt test_mca_core test_mca_controller test_demo_mcs_ui test_demo_ui` → `Ran 563 tests in 11.368s`, `OK (skipped=1)` ; `grep -c "local_replay: ui-steps" code/mca/acceptance/demo-mcs-ui/contract.yaml` → `1` et présence de `local_replay` dans les trois documents du §4. Lot B validé et conforme.

Audit de l'état du lot C jusqu'au WIP `46d6429` : `git diff --stat ab7e20b...46d6429 -- code/mca/acceptance/ui_quickstart.py code/mca/acceptance/ui_driver.js code/mca/console/scenarios/quick_start.toml code/mca/console/scenarios/quick_start_ui.toml code/mca_core.py code/mca/workers` → vide ; `bash code/tests/test_recette_helpers.sh` → `LES TESTS DU KIT DE RECETTE RÉUSSISSENT` ; `PYTHONPATH=code/tests python3 -m unittest test_console_conditions test_console_moteur test_console_scenario test_console_deroule test_console_plateforme test_console_catalogue test_console_fil test_console_chapitres test_ui_quickstart test_mcs_ui_proof test_demo_mcs_ui` → 511 tests joués, seuls restent les 6 échecs attendus de fin d'inscription (`all-commands.md` et liste des 42 tests dans `test_console_scenario.py`), plus les ancres `I.1` à `I.3` à ajouter dans `user-acceptance-plan.md`. Les commits `53825d7` (`conditions.py`) et `88607e3` (`apres-etape`) sont conformes tels quels.

Mise à jour de `plan.md` (§5.1 à §5.4 et §6) et de `supervision.md` (§4.1, §5 et §6) : retrait de toute copie locale dans `mcs_ui_proof.py`, `bin/acceptance_mca.sh` (ligne d'usage), `quick_start_mcs_ui.toml` (notamment `quitter-le-test` remis à l'identique de `quick_start.toml`) et `test_mcs_ui_proof.py`, précision sur `## Index` dans `all-commands.md` (correspondance 1-à-1 avec `commandes.toml`) et sur `constater` / `fonctionnel` des trois chapitres ajoutés (E5), et prompt de reprise et fin du lot C en deux commits propres au-dessus de `46d6429` sans réécriture d'historique. `python3 code/mca/tools/check_project_rules.py` → `RÈGLES DU PROJET : CONFORMES (0 exception(s) de la reprise en cours)`.

## 2026-11-19 16:58 — Codex (GPT-6, exécution)

Lot C terminé sur MacStudio2 au commit `7bb5dc942888de9c6b4c2f2bbc213676d36967de`. Le commit `ed54012` publie et relit le rapport et les captures dans l’issue Forgejo de `demo-mcs-ui` depuis le dossier temporaire. Le second commit finalise l’entrée de console, les constatations des trois chapitres, les manuels et les tests. Le manuel des commandes place la nouvelle ligne dans son tableau de la console (§10). `PYTHONPATH=code/tests python3 -m unittest test_mcs_ui_proof` → 11 tests, OK avant le premier commit et en fin de lot. `PYTHONPATH=code/tests python3 -m unittest test_console_conditions test_console_moteur test_console_scenario test_console_deroule test_console_plateforme test_console_catalogue test_console_fil test_console_chapitres test_ui_quickstart test_mcs_ui_proof test_demo_mcs_ui` → 516 tests, OK (skipped=1, matrice réelle réservée à son contrôle dédié), avec les serveurs HTTP factices en boucle locale. `bin/console_mca.sh --installer` → Textual 8.2.8 prêt dans `.local/venv-console`. `PYTHONPATH=code/tests .local/venv-console/bin/python -m unittest test_console_ui` → 360 tests, OK avec l’autorisation d’exécuter `ps` pour les contrôles de fermeture. `bash code/tests/test_recette_helpers.sh` → LES TESTS DU KIT DE RECETTE RÉUSSISSENT avant le premier commit et en fin de lot. `bash -n bin/acceptance_mca.sh && bash -n bin/console_mca.sh` → code 0 pour les deux scripts. `bin/console_mca.sh --help` → `recette quick-start-mcs-ui` présente. `bin/acceptance_mca.sh --help` → trois lignes `mcs-ui-proof`, avec la publication dans Forgejo. `python3 code/mca/tools/check_project_rules.py` → RÈGLES DU PROJET : CONFORMES, 0 exception. `python3 - (lecture TOML)` → explications d’action et champs fonctionnels aux longueurs attendues, constatations présentes, actions de remise à zéro et de sortie identiques au scénario de référence après substitution du projet. `git diff --check` → aucune erreur. Contrôles exécutés hors cluster. Le lot D reste à valider.

## 2026-11-19 18:45 — Antigravity (Gemini 3.1 Pro, supervision)

Vérification complète et indépendante du lot C (`7bb5dc942888de9c6b4c2f2bbc213676d36967de`, au-dessus de `ab7e20b`) sur `MacStudio2` dans un clone isolé :
- Périmètre intact : `git diff --stat ab7e20b...7bb5dc9 -- code/mca/acceptance/ui_quickstart.py code/mca/acceptance/ui_driver.js code/mca/console/scenarios/quick_start.toml code/mca/console/scenarios/quick_start_ui.toml code/mca_core.py code/mca/workers` → vide ; `git diff ab7e20b...7bb5dc9 -- code/tests/test_console_scenario.py code/tests/test_console_ui.py` → seuls les ajustements fermés prévus par le §5.4 et les nouveaux tests ajoutés.
- Suites de tests rejouées hors cluster : `PYTHONPATH=code/tests python3 -m unittest test_mcs_ui_proof` → `Ran 11 tests`, `OK` ; suite ciblée des 11 modules Python de console et de preuve → `Ran 516 tests in 14.259s`, `OK (skipped=1)` ; `bin/console_mca.sh --installer` puis `PYTHONPATH=code/tests .local/venv-console/bin/python -m unittest test_console_ui` → `Ran 360 tests in 405.364s`, `OK` ; `bash code/tests/test_recette_helpers.sh` → `LES TESTS DU KIT DE RECETTE RÉUSSISSENT` ; `bash -n bin/acceptance_mca.sh && bash -n bin/console_mca.sh` → code 0 ; `test_mcs_ui_proof` inscrit dans `MODULES_PYTHON` de `bin/check_all.sh`.
- Contre-épreuve conforme : neutralisation temporaire de la règle `(c)` dans `mcs_ui_proof.defauts` → `test_mcs_ui_proof.PreuveTests.test_chacune_des_cinq_regles (regle='c')` échoue (`MUTANT_FAILURES: 1`).
- Aides, scénario et documents : `recette quick-start-mcs-ui` présente dans `bin/console_mca.sh --help` ; trois lignes `mcs-ui-proof` dans `bin/acceptance_mca.sh --help` sans mention de copie locale ; aucune occurrence de `PREUVE LOCALE`, `evidence-dir` ni `preuve.json` dans `mcs_ui_proof.py` ni `quick_start_mcs_ui.toml` ; `id = "ajouter-demo-break"` conservé (`1`), `remise-a-zero` et `quitter-le-test` identiques à `quick_start.toml` au nom de projet près, explications ≥ 200 caractères et trois chapitres conformes à E5 ; ancres `**I.1 — `, `**I.2 — `, `**I.3 — ` présentes dans `docs/testing/acceptance/user-acceptance-plan.md` ; `python3 code/mca/tools/check_project_rules.py` → `RÈGLES DU PROJET : CONFORMES (0 exception(s) de la reprise en cours)`. Lot C validé.

Le ticket n'est pas encore terminé : il reste le lot D (contrôle complet d'ouverture `bin/check_all.sh`, exécution réelle de bout en bout sur la plateforme de `MacStudio2`, remise en état, ajustement de `duree_min`, puis validation finale des cases d'`issue.md` avant proposition de fusion).

Audit préalable en lecture seule de `MacStudio2` et mise à jour de `plan.md` §6 et de `supervision.md` §1 et §6 pour éviter quatre blocages immédiats au lot D :
1. Sur `MacStudio2`, `/Users/fire/code/projects/arm/mca` n'héberge aucun cluster (`mca-cluster` est sur `FastBookPro`) ; la plateforme installée de `MacStudio2` est `/Users/fire/code/projects/arm/mca-studio2` (`CLUSTER_NAME=mca-studio2`, `KUBE_CONTEXT=mca-studio2-context`, 425 Go libres sur `/System/Volumes/Data`).
2. `MacStudio2` ayant redémarré, le démon `container` et `oMLX` sont actuellement arrêtés : le contrôle d'ouverture `bin/check_all.sh` démarre d'abord le seul démon `container` (nécessaire à `test_gitops_yaml`), et l'étape 1 démarre `mca-studio2` et `/Applications/oMLX.app` avant les préflights.
3. `/Users/fire/code/projects/arm/mca-studio2` étant sur son `main` initial `2cd7b322` (`origin = forgejostudio:fire/mca.git`) et ayant été laissée `slave` de `mca-studio` à la fin d'MCA-378, le lot D la détache temporairement sur `self` avant le changement de branche (sans toucher à `MacStudio1`), utilise un distant temporaire `github` sans altérer `origin`, puis restaure intégralement `2cd7b322`, son cache, son dépôt d'infra, sa gouvernance et son état arrêté à l'étape 6.

## 2026-11-19 19:02 — Codex (GPT-6, exécution)

Accord de l'utilisateur « J'autorise l'exécution du lot D du plan d'MCA-379 (contrôle complet d'ouverture, preuve réelle de bout en bout sur l'atelier /Users/fire/code/projects/arm/mca-studio2 de MacStudio2, cluster mca-studio2, remise en état complète sur son commit initial de main et mise à jour de duree_min), y compris le démarrage temporaire du démon container, d'oMLX et de mca-studio2, le passage temporaire de la gouvernance de mca-studio2 sur self, la modification temporaire du cache d'images de mca-studio2 puis sa remise en état, et rien d'autre. »

Arrêt du lot D à l'étape 0 sur `MacStudio2`. Dans `/tmp/mca-379-execution`, `git pull --ff-only` a confirmé le SHA `7bb5dc942888de9c6b4c2f2bbc213676d36967de`. Le démon `container` était arrêté au départ et a seul été démarré. L'image exacte `local/mca-controller:src-211e1f195944e6a2` était absente. Parmi les deux images locales candidates, le contrôle a utilisé la dernière listée, `local/mca-controller:src-2b6ef9b3885ad0e6`, conformément à la consigne. `bin/check_all.sh` a utilisé un fichier d'état jetable et a rendu `EXIT=1`, « AU MOINS UN CONTRÔLE EN ÉCHEC ». Journal `/tmp/mca379-check-open.XXXXXX.log`.

- `test_ui_governance.UiGovernanceTests.test_real_entry_pr_gate_application_and_restore` échoue dans le banc simulé pour `other-platform`. `bin/acceptance_mca.sh:553` appelle `governance_followed_images_json`, introuvable dans ce banc. L'ajout de `demo-ui` rend le code 1 avec « Image navigateur indisponible pour le contrat UI de demo-ui » au lieu du code 0.
- `test_carte_des_tests.GrapheEtShellTests.test_dependances_des_vrais_scripts_du_projet` échoue. La liste attendue vide des dossiers non évalués contient `code/tests/test_mcs_ui_proof.py:15`.
- Bilan Python `Ran 1780 tests`, `FAILED (failures=2, skipped=2)`. Le test de signature est sauté sur l'hôte et couvert dans l'image par `test_gitops_yaml`. La matrice réelle est également sautée faute de `MCA_MATRICE_UI=1`. Les tests d'écran rendent `Ran 360 tests`, `OK`.

Remise en état de l'étape 0 effectuée par `container system stop`, puis état arrêté confirmé. L'atelier `/Users/fire/code/projects/arm/mca-studio2` est resté sur `main` à `2cd7b3224a6b6753ab93f74b7141893dee7dfbf7`, arbre propre et seul distant `origin` à `forgejostudio:fire/mca.git`. Aucun cluster ni oMLX démarré, aucune gouvernance, image de cache de l'atelier ou infra modifiée. Aucun déploiement, préflight navigateur ni essai réel. Aucun relevé de PR, de pipelines, de réparations, de retrait OSV, de digests, d'issue Forgejo ou de durée. `duree_min` et les cases d'`issue.md` restent en l'état. Le contrôle complet n'a pas été rejoué. Dans le clone d'exécution, `git status --short` et `git log @{u}..` sont vides.

## 2026-11-19 19:31 — Antigravity (Gemini 3.1 Pro, supervision)

Vérification de l'arrêt du lot D à l'étape 0 (`ebec454`) sur `MacStudio2` : la barrière d'ouverture `bin/check_all.sh` a joué son rôle avant tout démarrage de cluster (`container` revenu à `stopped`, `/Users/fire/code/projects/arm/mca-studio2` intact sur `main` à `2cd7b322`, `git status --short` vide partout). Sur les 25 suites shell, les 360 tests Textual et les 1 780 tests Python, seuls deux tests échouent à `7bb5dc9` (plus les deux sauts normaux hors cluster : `SignatureTests.test_roundtrip_and_tamper`, couvert dans l'image par `test_gitops_yaml`, et `MatriceReelle.test_quatre_etats`, réservée à `MCA_MATRICE_UI=1` et déjà prouvée au lot A) :
1. `test_carte_des_tests.GrapheEtShellTests.test_dependances_des_vrais_scripts_du_projet` (`code/tests/test_mcs_ui_proof.py:15`) : `test_mcs_ui_proof.py` a écrit `sys.path.insert(0, str(ROOT / "code"))` au lieu de la forme `os.path.join(RACINE, "code")` de `test_demo_ui.py` prescrite par `plan.md` §5.4, que `carte_des_tests.py` évalue statiquement.
2. `test_ui_governance.UiGovernanceTests.test_real_entry_pr_gate_application_and_restore` (`other-platform`) : ma spécification du §5.2 appliquait l'injection locale de `MCA_IMAGE_UI_RUNNER` dans `projet_ajouter` / `projet_retirer_corps` à tout contrat doté d'un bloc `.ui`, y compris `demo-ui` dont le banc simulé `other-platform` vérifie le chemin historique d'MCA-62 sans appel `kc` ni `governance_followed_images_json` préalable. La condition doit cibler `[ "$N" = demo-mcs-ui ]` seul, laissant `demo-ui` strictement inchangé (case 9 d'`issue.md`).

Essai à blanc isolé et annulé dans le clone de supervision : ces deux ajustements minimaux font passer `PYTHONPATH=code/tests python3 -m unittest test_carte_des_tests test_ui_governance test_mcs_ui_proof test_check_all_cibles` (`Ran 72 tests in 21.275s`, `OK`), `shellcheck bin/acceptance_mca.sh` et `check_project_rules.py` (`CONFORMES`), avant remise immédiate de l'arbre à `7bb5dc9`. `plan.md` (§5.2 et §6) et `supervision.md` (§6) sont mis à jour pour enchaîner la reprise du lot C en un commit (`$SHA_C2`) puis le lot D (ouvert par `bin/check_all.sh` complet à `$SHA_C2`).

## 2026-11-19 19:47 — Codex (GPT-6, exécution)

Accord de l'utilisateur « J'autorise la reprise du lot C (correction de sys.path dans test_mcs_ui_proof.py et limitation de l'injection locale de MCA_IMAGE_UI_RUNNER à demo-mcs-ui dans bin/acceptance_mca.sh), puis l'exécution du lot D du plan d'MCA-379 (contrôle complet d'ouverture, preuve réelle de bout en bout sur l'atelier /Users/fire/code/projects/arm/mca-studio2 de MacStudio2, cluster mca-studio2, remise en état complète sur son commit initial de main et mise à jour de duree_min), y compris le démarrage temporaire du démon container, d'oMLX et de mca-studio2, le passage temporaire de la gouvernance de mca-studio2 sur self, la modification temporaire du cache d'images de mca-studio2 puis sa remise en état, et rien d'autre. »

Reprise du lot C sur MacStudio2, commit `2ea7956a7ca740cda75cb1a2e0760a4827019df9` poussé sur `origin/mca-379-uat-mcs-ui`. `code/tests/test_mcs_ui_proof.py` reprend la forme de `sys.path` évaluée par la carte des tests. `bin/acceptance_mca.sh` réserve l'injection et le retrait locaux de `MCA_IMAGE_UI_RUNNER` à `demo-mcs-ui`. `PYTHONPATH=code/tests python3 -m unittest test_carte_des_tests test_ui_governance test_mcs_ui_proof test_check_all_cibles` → 72 tests, OK. `bash code/tests/test_recette_helpers.sh` → LES TESTS DU KIT DE RECETTE RÉUSSISSENT. `shellcheck bin/acceptance_mca.sh` et `bash -n bin/acceptance_mca.sh` → code 0 sans alerte. `git diff --check` → code 0. `python3 code/mca/tools/check_project_rules.py` → RÈGLES DU PROJET : CONFORMES, 0 exception.

Lot D arrêté à l'ouverture. Le démon `container`, initialement arrêté, a seul été démarré. L'image exacte `local/mca-controller:src-211e1f195944e6a2` était absente et l'image sélectionnée était `local/mca-controller:src-2b6ef9b3885ad0e6`. La création du journal avec le modèle `mktemp` prescrit a échoué sur un fichier existant. Le lancement de `bin/check_all.sh` a donc eu lieu une seule fois, avec un fichier d'état jetable et le journal `/tmp/mca379-D.Hf7XWr/mca379-check-open.log`. Résultat `EXIT=1` dès « Prérequis : python3 >= 3.11 requis ». J'ai choisi Bash pour le lancement et ce shell a résolu `python3` vers `/usr/bin/python3` (3.9.6). Aucune suite du contrôle complet n'a démarré. Contrôle non rejoué conformément à l'arrêt prescrit.

`container system stop` effectué et état arrêté confirmé. Atelier `/Users/fire/code/projects/arm/mca-studio2` vérifié sur `main` à `2cd7b3224a6b6753ab93f74b7141893dee7dfbf7`, égal à `origin/main`, arbre propre et seul distant `origin` à `forgejostudio:fire/mca.git`. Aucun démarrage de cluster ni d'oMLX, aucun changement de gouvernance, de cache d'atelier ou d'infra. Aucun déploiement, préflight ou essai réel, donc aucun relevé de PR, de pipelines, de réparations, de retrait OSV, de digests, de preuve Forgejo ou de durée pour cette exécution. `duree_min` et `issue.md` n'ont pas été modifiés.

## 2026-11-19 19:58 — Antigravity (supervision)

Vérification sur `MacStudio2` de la reprise du lot C (`2ea7956a7ca740cda75cb1a2e0760a4827019df9` sur `mca-379-uat-mcs-ui`) et de l'arrêt propre de l'étape 0 du lot D (`675cec8` sur `main`).

1. **Reprise du lot C (`2ea7956`) — VALIDÉE** : `git diff 7bb5dc9...2ea7956` ne touche que `code/tests/test_mcs_ui_proof.py` (`RACINE` + `sys.path.insert(0, os.path.join(RACINE, "code"))`) et `bin/acceptance_mca.sh` (injection et retrait locaux de `MCA_IMAGE_UI_RUNNER` limités à `[ "$N" = demo-mcs-ui ]`, 4 insertions / 5 suppressions). Dans le clone isolé de supervision sur `MacStudio2` : `PYTHONPATH=code/tests python3 -m unittest test_carte_des_tests` → `Ran 29 tests in 5.235s`, `OK` ; `PYTHONPATH=code/tests python3 -m unittest test_carte_des_tests test_ui_governance test_mcs_ui_proof test_check_all_cibles` → `Ran 72 tests in 23.302s`, `OK` ; `bash code/tests/test_recette_helpers.sh` → `LES TESTS DU KIT DE RECETTE RÉUSSISSENT` ; `shellcheck bin/acceptance_mca.sh` et `bash -n bin/acceptance_mca.sh` → `EXIT=0` ; `python3 code/mca/tools/check_project_rules.py` → `RÈGLES DU PROJET : CONFORMES (0 exception(s))`.

2. **Cause de l'arrêt à l'étape 0 du lot D (`675cec8`) et correctif du prompt** : l'exécuteur a lancé `bin/check_all.sh` dans un sous-shell `bash` non interactif dépourvu de `/opt/homebrew/bin` dans `PATH`, ce qui a résolu `python3` vers `/usr/bin/python3` (`3.9.6`) au lieu de `/opt/homebrew/bin/python3` (`3.15.0`, déjà utilisé par `.local/venv-console` de `/tmp/mca-379-execution`, vérifié `VENV_OK` par `console_venv_verifier`) ; de plus, sur macOS (`mktemp` BSD), `XXXXXX` doit terminer le modèle (`mktemp -d /tmp/mca379-D.XXXXXX`). État de l'hôte contrôlé intact : démon `container` arrêté, `/Users/fire/code/projects/arm/mca-studio2` propre sur `main` à `2cd7b322` avec son unique distant `origin = forgejostudio:fire/mca.git`. `plan.md` (§6) et `supervision.md` (§5 et §6) sont mis à jour pour lancer directement le lot D à `2ea7956a7ca740cda75cb1a2e0760a4827019df9` avec `export PATH="/opt/homebrew/bin:/usr/local/bin:$PATH"` en tête de chaque appel shell et `mktemp -d /tmp/mca379-D.XXXXXX`.

## 2026-11-19 20:52 — Codex (GPT-6, exécution)

Accord de l'utilisateur « J'autorise l'exécution du lot D du plan d'MCA-379 à partir du commit 2ea7956a7ca740cda75cb1a2e0760a4827019df9 (contrôle complet d'ouverture bin/check_all.sh, preuve réelle de bout en bout sur l'atelier /Users/fire/code/projects/arm/mca-studio2 de MacStudio2, cluster mca-studio2, remise en état complète sur son commit initial de main et mise à jour de duree_min), y compris le démarrage temporaire du démon container, d'oMLX et de mca-studio2, le passage temporaire de la gouvernance de mca-studio2 sur self, la modification temporaire du cache d'images de mca-studio2 puis sa remise en état, et rien d'autre. »

Lot D exécuté sur MacStudio2 (nom relevé via `scutil`), atelier `/Users/fire/code/projects/arm/mca-studio2`, cluster `mca-studio2`, contexte `mca-studio2-context`, commit testé et déployé `2ea7956a7ca740cda75cb1a2e0760a4827019df9`. Verdict réel `NON CONCLUANT`, code de sortie 3. Un seul essai. Le journal de preuve contredit le pipeline sur l'état intermédiaire, défaut qui dépasse un simple aléa isolé du modèle. Aucune correction manuelle et aucune preuve empruntée à une autre PR.

Ouverture dans `/tmp/mca-379-execution` après `git pull --ff-only` et vérification du SHA. Python 3.15.0 via Homebrew, y compris dans Bash. Le seul démon `container`, initialement arrêté, a démarré. Image exacte `local/mca-controller:src-211e1f195944e6a2` absente au départ et remplacement prescrit `local/mca-controller:src-2b6ef9b3885ad0e6`. `bin/check_all.sh` avec état jetable → EXIT=0, « TOUS LES CONTRÔLES SONT VERTS », 1 780 tests Python, OK (skipped=2, signature sur l'hôte et MatriceReelle), 360 tests d'écran, OK. Journal `/tmp/mca379-D.aGclTN/mca379-check-open.log`. Le contrôle complet n'a pas été rejoué en fin de lot.

Atelier initial sur `main` à `2cd7b3224a6b6753ab93f74b7141893dee7dfbf7`, arbre propre, `origin` à `forgejostudio:fire/mca.git`, plateforme arrêtée avec Pause comme dernier état connu. Démarrage en Pause, puis démarrage d'oMLX (HTTP 401 sur les deux adresses). Rôle initial `slave` de `mca-studio`, source injoignable. Passage sur `self` → GO. Diagnostic EXIT=0 avec avertissements, 2 nœuds Ready, toutes les applications Argo CD Synced / Healthy, Forgejo HTTP 200 via la passerelle, 422 Gio libres. Cache du SHA de recette reconstruit et vérifié, 23 images. Réinstallation de l'infrastructure → GO, pas de finalize demandé. `--verify` → EXIT=0, 25 contrôles réussis, aucun échec, 6 réserves dont les noms du Mac encore sur l'ancienne adresse de la passerelle. `mcs-ui-proof --check` → EXIT=0, « PRÉFLIGHT MCS + UI : GO ».

Sources de l'essai `/tmp/mca-console/20261119-202743-quick-start-mcs-ui/` (fichiers `deroule.log`, `records/`, `sorties/preuve-navigateur.log`) et `/Users/fire/code/projects/arm/mca-studio2/.local/state/mca379-D-recette.log`. Durée de la commande avec sortie de recette 1 074 s (17 min 54 s). Entre lancement et publication, tentative 1/3 pour le code 68 s, tentative 2/3 pour l'interface 215 s selon les horodatages Forgejo enregistrés. Action de preuve navigateur 35 s (20:41:41 à 20:42:16).

PR de sécurité numéro 2, créée par Renovate. Pipeline de référence 1 vert sur main avec marked 3.0.8 et deux failles détectées. Les trois pipelines Woodpecker de la PR de sécurité sont le 2 (échec `regression`), le 7 (échec `playwright-fixed`, tests unitaires verts), puis le 9 (vert, aucune étape en échec). Les deux tentatives de réparation ont chacune publié un commit MCA Publisher, sans escalade sur la PR de sécurité. La PR de maintenance numéro 3, distincte, a été escaladée alors que main était vulnérable.

Candidat PR 2 validé en préproduction `preview-demo-mcs-ui-pr2-r9`, PR de démonstration fusionnée par le contrôleur MCA, production en ligne avec un pod prêt. Le relevé de la tâche conserve le même préfixe de digest `sha256:ef75cc768861` aux états validating et promoted, concordant avec l'image de production `sha256:ef75cc76886141b9ce0b7b90f2296c6316c0b67f733f8a1f56ddb2ff4915f9bb`. Le digest complet du candidat n'est pas conservé séparément dans les relevés de console. Les failles de marked ont disparu de la dette OSV du projet et l'issue de dette numéro 1 a été fermée avec zéro faille.

Tableau intégral du rejeu Chromium. Les SHA sont les préfixes à 12 caractères conservés par le journal de preuve.

| Commit | Auteur | Tests unitaires | Envois réussis | Lignes avant rechargement | Lignes après rechargement | Constat de l’IA | Fichiers modifiés |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 2220044d02e4 (base) | ci-admin | OK | 1 | 1 | 1 | 1 — Une occurrence du titre témoin a été observée. | — |
| b5c727387014 | renovate-bot | Échec (1) | 2 | 2 | 2 | 2 — Le titre témoin apparaît 2 fois dans les lignes observées. | package-lock.json, package.json |
| 6c8bc521e76f | MCA Publisher | OK | 1 | 1 | 1 | 1 — Une occurrence du titre témoin a été observée. | app.js, lib.js |
| cb630d12283a | MCA Publisher | OK | 1 | 1 | 1 | 1 — Une occurrence du titre témoin a été observée. | lib.js |

Issue Forgejo de preuve publiée et relue avec ses quatre captures PNG à `http://forgejo.local/ci-admin/demo-mcs-ui/issues/5`. Le rejeu navigateur voit le doublon au commit Renovate alors que les tests unitaires sont rouges, puis ne le reproduit sur aucun des deux commits aux tests unitaires verts. Le premier correctif touche app.js et lib.js, le second touche lib.js. Le journal rend « PREUVE INCOMPLÈTE : (c) après la mise à jour, un commit doit réussir les tests et reproduire le doublon ». La cause de la divergence entre le pipeline 7 et le rejeu sur le premier correctif reste à établir. La production avait déjà été promue au moment de ce constat. Le verdict global a bien refusé de conclure et la mention « QUICK START MCS + UI : PREUVE CONFORME » est absente.

« Quitter le test » s'est exécuté automatiquement, a retiré le projet demo-mcs-ui et ses traces, rétabli la Pause et les délais normaux, puis terminé le contrôle de conformité. L'URL de preuve est historique. Aucun relevé dans Forgejo après le retrait. `.local/state/mcs-ui-proof` absent. Le parcours en continu et la sortie ont été observés. Les anciennes entrées et le pas à pas relèvent des contrôles automatiques d'ouverture, sans nouvel essai manuel de ces parcours. La base et le retrait OSV sont prouvés, la succession des deux défaillances navigateur avec les tests unitaires verts n'est pas établie de bout en bout. Aucune case modifiée et `duree_min` reste à 35.

Remise en état de l'atelier : retour sur `main` à `2cd7b3224a6b6753ab93f74b7141893dee7dfbf7`, branche et distant temporaires retirés. `origin` est le seul distant et `origin/main` est toujours au SHA initial. Cache reconstruit sur le SHA initial (21 images, archives spécifiques du SHA de recette retirées), réinstallation d'infrastructure GO, pas de finalize demandé. `--verify` → EXIT=0, 27 contrôles réussis, aucun échec, 4 réserves dont les noms du Mac en retard. La tentative de rattachement à `mca-studio` a échoué sur l'accès SSH sans mot de passe à macstudio1. Repli prescrit sur `self` → GO, gouvernance À JOUR avec le SHA initial dans la source locale et absence de tunnel. La plateforme et ses deux nœuds, le démon container et oMLX ont été remis à l'arrêt. La fermeture par AppleScript d'oMLX a été annulée, puis le serveur a été arrêté avec omlx-cli et le processus de l'application a été fermé. Aucune réponse HTTP locale oMLX après arrêt. `git status --short` de l'atelier vide. Ni MacStudio1 ni les clusters fast n'ont été démarrés.

## 2026-11-19 21:19 — Codex (GPT-6, supervision)

Demande de l'utilisateur « corrige les specs d'implementation pour qu'un exectuteur n'est pas de soucis cette fois. » Reprise documentaire du ticket.

Sur MacStudio2, lecture de la session `/tmp/mca-console/20261119-202743-quick-start-mcs-ui/` du cluster `mca-studio2` au SHA `2ea7956a7ca740cda75cb1a2e0760a4827019df9`. Dans `records/`, les pipelines de `refs/pull/2/head` rendent 2 → échec de `regression`, 7 → échec de `playwright-fixed`, 9 → succès. Leur relevé indique l'étape et ne contient ni l'assertion ni la valeur mesurée. La phrase de 20:36:21 dans `deroule.log` (« Playwright détecte le doublon dans le pipeline ») est le texte fixe de I.1 dans `quick_start_mcs_ui.toml`. Dans `sorties/preuve-navigateur.log`, lignes 24 à 29, les quatre comptages persistants sont 1, 2, 1, 1. Au premier correctif `6c8bc521e76f`, Chromium a mesuré un POST réussi et une ligne avant et après rechargement, avec tests unitaires verts. L'exécuteur a appliqué la consigne d'arrêt. Le titre du test CI et l'assertion qui ont causé le rouge 7 restent inconnus.

Lecture du code de la branche à ce SHA. Le test Playwright de l'ajout unique, le test d'aperçu et celui des deux ajouts volontaires peuvent échouer dans la même étape. La CI et le pilote de rejeu utilisent des formats de titre, des sélecteurs et des compteurs réseau différents. Le contrat autorise les deux fichiers applicatifs à chaque réparation. Les deux noms de fichiers annoncés dans l'ancien prompt venaient de la matrice à correctifs de référence. Le dossier de session conserve un préfixe de 12 chiffres du digest candidat et le digest complet de production. `etat_format.build` tronque le premier. L'égalité intégrale reste à prouver.

Spécifications corrigées. `design.md` précise ce que le présentateur peut conclure. `plan.md` §6 demande de relier l'assertion et le digest de préproduction à la PR, au pipeline et au commit, de rendre le clic comparable et de publier le constat avant la sortie. Il couvre la livraison après une seule réparation et les résultats discordants. `supervision.md` fournit le mandat de correction hors cluster, les contrôles ciblés, puis un mandat d'essai réservé au SHA corrigé et autorisé. Une réparation humaine, une autre PR ou les patchs de référence ne satisfont pas la case de double réparation.

`git diff --check` → code 0. `python3 code/mca/tools/check_project_rules.py` → CONFORMES, zéro exception. Travail limité aux documents du ticket. Aucun test de code, démarrage, nouvel essai, changement de case ou de durée.

## 2026-11-19 21:58 — Codex (OpenAI GPT-6, exécution)

Accord de l'utilisateur « Je t’autorise à implémenter la reprise hors cluster décrite dans plan.md §6.1 et §6.2 au commit de spécification 7c7ce40db5e3f90041875a03f099b5ac80f96269. Cet accord couvre la préparation locale des dépendances de test dans ton clone, les contrôles ciblés, les commits et leur publication. Travaille seul, au premier plan. Le nouvel essai du lot D sur mca-studio2 fera l’objet d’un accord séparé. »

SHA de recette proposé et poussé sur `mca-379-uat-mcs-ui` : `c747bca1e7f3c892ea43490b0a9cbba2ab576eae`. Travail réalisé seul sur MacStudio2 (nom relevé par `scutil --get LocalHostName`), clones isolés dans `/tmp/mca379-exec.mO8Hl1`, sans accès au cluster. Python Homebrew 3.15.0 vérifié avec le seuil 3.11. Le premier clone sans accès réseau a été bloqué par la résolution DNS. Les deux `git clone` ont ensuite réussi avec l'accès réseau autorisé. `git merge-base --is-ancestor 7c7ce40db5e3f90041875a03f099b5ac80f96269 HEAD` → 0 sur main, `git rev-parse HEAD` → `2ea7956a7ca740cda75cb1a2e0760a4827019df9` avant modification du code.

Point de départ conservé. L'essai D précédent a établi le rouge du pipeline 7 sur `playwright-fixed` et les comptages persistants 1, 2, 1, 1 dans Chromium. L'assertion du pipeline 7 et son résultat exact demeurent inconnus. I.1 affiche désormais l'étape observée et son pipeline. I.3 collecte le diagnostic avant la sortie, avec l'écart éventuel et la preuve de livraison. Une correction unique peut livrer et donne NON CONCLUANT pour la démonstration des deux réparations.

Fichiers du commit de recette :

- `bin/acceptance_mca.sh` collecte l'état MCA, les détails Woodpecker et le déploiement Kubernetes dans le dossier temporaire du kit pour la preuve sans option.
- `code/mca/acceptance/mcs_ui_proof.py` corrèle dépôt, PR, SHA et pipeline, vérifie les paquets, lit les assertions, compare les digests intégraux, publie et relit les preuves avant le verdict.
- `code/mca/acceptance/mcs_ui_driver.js` reprend le geste et le sélecteur Playwright, distingue les POST émis et réussis et relève les lignes, l'aperçu et les erreurs de page.
- `code/mca/console/scenarios/quick_start_mcs_ui.toml` décrit l'échec observé et permet de déclencher I.3 après livraison même avec une seule publication, tout en exigeant I.1 et I.2 pour un succès.
- `code/mca/acceptance/demo-mcs-ui/README.md` décrit les mesures attendues par état et le verdict après une seule correction.
- `docs/testing/acceptance/user-acceptance-plan.md` aligne I.1 à I.3 sur le parcours, la preuve et le verdict observables.
- `docs/manuals/commands/all-commands.md` décrit la PR unique, la collecte et la publication avant la sortie.
- `code/tests/test_mcs_ui_proof.py` couvre la collecte par sources simulées, la publication et le pilote Chromium local.
- `code/tests/test_console_scenario.py` vérifie les dépendances et les étapes obligatoires.
- `code/tests/test_console_moteur.py` vérifie un seul déclenchement de la preuve et les verdicts après une ou deux corrections.
- `code/tests/test_console_deroule.py` vérifie la preuve avant la sortie automatique dans les deux parcours simulés.
- `code/tests/test_recette_helpers.sh` vérifie le passage par l'entrée publique avec des lecteurs doublés, y compris les deux options sans collecte.

Contrôles exécutés sur MacStudio2 :

- `PYTHONPATH=code/tests python3 -m unittest test_mcs_ui_proof test_console_scenario test_console_moteur test_console_deroule test_console_chapitres` → 327 tests, OK, un saut attendu du pilote à activer séparément. Les rapports Woodpecker, Forgejo, Playwright CI et Kubernetes de ces tests sont simulés. Cas vérifiés : nominal, rapport manquant pour les mesures 1/2/1/1, rouge sur l'aperçu seul, divergence CI à deux contre Chromium à un au même SHA, doublon masqué et deuxième POST en échec, mauvais dépôt/PR/SHA, paquet altéré, digests de même préfixe mais différents, et livraison après une seule correction avec sortie automatique.
- `MCA_MATRICE_UI=1 PYTHONPATH=code/tests python3 -m unittest test_mcs_ui_proof.PiloteReel` → 1 test, OK, aucun saut. Chromium réel a donné 1 POST émis et réussi, 1 ligne avant GET et après rechargement sur la base, puis 2 POST émis et réussis, 2 lignes avant GET et après rechargement avec marked 4.0.10. Deux applications jetables sur la boucle locale, double de modèle, captures PNG vérifiées. Dépendances préparées avec `installer_playwright()` et npm dans le clone et les dossiers temporaires.
- `bash code/tests/test_recette_helpers.sh` → LES TESTS DU KIT DE RECETTE RÉUSSISSENT.
- `node --check code/mca/acceptance/mcs_ui_driver.js`, `bash -n bin/acceptance_mca.sh`, `shellcheck bin/acceptance_mca.sh` → 0.
- Après mise à jour du manuel de commandes, `PYTHONPATH=code/tests python3 -m unittest test_console_scenario test_console_chapitres` → 124 tests, OK.
- `git diff --check 2ea7956..HEAD` → 0. `python3 code/mca/tools/check_project_rules.py` → CONFORMES, zéro exception, dans les deux clones. Le diff du contrôleur, du contrat du témoin et des assertions Playwright protégées est vide.
- `git push origin mca-379-uat-mcs-ui` → 0. HEAD et amont égaux au SHA de recette, `git status --short` et `git log @{u}..` vides dans le clone de code.

Le nouvel essai D doit encore établir sur mca-studio2 l'assertion du pipeline intermédiaire, la concordance des deux observations, la relecture des pièces dans Forgejo et l'égalité intégrale des digests réellement observés. Aucun lot D ni contrôle complet lancé pour cette reprise hors cluster. Le présent ajout à `comments.md` consigne les commandes et preuves de reprise sur main.

La première poussée de ce relevé a rencontré une avance de main. Après `git fetch origin main`, le relevé a été reporté par `git cherry-pick --no-commit` sur `8958116` et vérifié à nouveau.

## 2026-11-20 06:01 — Antigravity (supervision)

Vérification de la reprise hors cluster (supervision.md §4) sur MacStudio2 dans des clones isolés (`/tmp/mca379-sup.zVaMRV`), code `mca-379-uat-mcs-ui` au SHA `c747bca1e7f3c892ea43490b0a9cbba2ab576eae` et suivi `main` depuis `24c9a317236be154bdc3576c2c0adf09ebbb3102`.

Contrôles rejoués sur `c747bca1e7f3c892ea43490b0a9cbba2ab576eae` :

- `git diff --check 2ea7956..HEAD` → code 0 ; `git diff --stat 2ea7956..HEAD` → 12 fichiers modifiés (756 insertions, 104 suppressions), sujet du commit 61 caractères ; aucun fichier protégé (contrôleur, cœur, workers, images, assertions Playwright, contrat `demo-mcs-ui`, fichiers MCA-62 et scénarios existants) n’est modifié, Dockerfile et verrou Python du contrôleur identiques à `2ea7956`.
- `PYTHONPATH=code/tests python3 -m unittest test_mcs_ui_proof test_console_scenario test_console_moteur test_console_deroule test_console_chapitres` → Ran 327 tests, OK (skipped=1 attendu pour `PiloteReel`).
- `MCA_MATRICE_UI=1 PYTHONPATH=code/tests python3 -m unittest -v test_mcs_ui_proof.PiloteReel` → Ran 1 test, OK sans saut ; Chromium réel sur deux copies locales jetables mesure 1 POST émis/réussi et 1 ligne avant/après GET sur la base, puis 2 POST émis/réussis et 2 lignes avant/après GET après mise à jour de `marked` 4.0.10.
- `bash code/tests/test_recette_helpers.sh` → LES TESTS DU KIT DE RECETTE RÉUSSISSENT (dont collecte `mcs-ui-proof` et absence de collecte pour `--check` et `--open-issue`).
- `node --check code/mca/acceptance/mcs_ui_driver.js`, `bash -n bin/acceptance_mca.sh`, `shellcheck bin/acceptance_mca.sh` → code 0.
- `python3 code/mca/tools/check_project_rules.py` → CONFORMES (0 exception).

Revue du code et des cas négatifs (`plan.md` §6.1 et §6.2, `supervision.md` §4) :

- Corrélation et schémas vérifiés contre `mca_controller.py`, `mca_core.py` et `tasks.spec.js` : dépôt/PR/SHA complet/pipeline, paquet `evidence.tgz` (taille, SHA-256, métadonnées), lignes 34 et 36 de `tasks.spec.js` (avant/après GET), champs `preview`, `ready.json`, `promotion` et `merge`, pilote `mcs_ui_driver.js` (sélecteur exact `#task-list`, POST émis vs réussis, aperçu relevé avant GET).
- Cas négatifs relus et confirmés dans `test_mcs_ui_proof.py`, `test_console_scenario.py`, `test_console_moteur.py` et `test_console_deroule.py` : rouge sur l’aperçu seul nommant le test `l'aperçu du titre s'affiche après l'ajout`, divergence CI=2 contre Chromium=1 conservant les deux comptages au même SHA, digests de même préfixe mais différents en échec avec les deux digests complets affichés, livraison après une seule correction publiant le diagnostic avant « Quitter le test » avec verdict `NON CONCLUANT`, et parcours nominal exigeant les deux réparations, la concordance et les quatre captures relues dans Forgejo.

Verdict de supervision : reprise hors cluster VALIDÉE au SHA de recette `c747bca1e7f3c892ea43490b0a9cbba2ab576eae`. Le nouvel essai du lot D sur `/Users/fire/code/projects/arm/mca-studio2` (`mca-studio2`) est prêt à être lancé selon `supervision.md` §5 et §6, sous réserve de l’accord explicite de l’utilisateur.

## 2026-11-20 07:08 — Codex (GPT-6, exécution)

Accord de l’utilisateur « J'autorise le nouvel essai du lot D d'MCA-379 au SHA validé c747bca1e7f3c892ea43490b0a9cbba2ab576eae sur /Users/fire/code/projects/arm/mca-studio2 (cluster mca-studio2), pour un seul essai continu. Cet accord couvre le contrôle complet d'ouverture bin/check_all.sh dans ton clone isolé, le démarrage temporaire du démon container, d'oMLX et de la plateforme, le suivi temporaire de self si nécessaire, le distant temporaire github et la branche temporaire mca-379-uat-mcs-ui dans l'atelier, la reconstruction du cache d'images, la réinstallation de l'infra (CONFIRM_REINSTALL_INFRA=mca-studio2), la sortie automatique, la restitution complète de l'atelier (y compris en cas d'échec), l'ajustement de duree_min uniquement après succès complet et restitution, ainsi que le compte rendu sur main. Aucune fusion, aucun correctif applicatif manuel, aucune nouvelle PR et aucun rejeu supplémentaire sans nouvel accord. »

**Verdict NON CONCLUANT**. Un seul essai continu sur MacStudio2, atelier `/Users/fire/code/projects/arm/mca-studio2`, cluster `mca-studio2`, contexte `mca-studio2-context`, code `c747bca1e7f3c892ea43490b0a9cbba2ab576eae`, validation de supervision `d45b7102ad91e34dae2fba3d107e6dc637a274fb` présente sur main. Console 3, commande de preuve 1. Deux corrections IA ont été publiées sur la PR de sécurité 2. La concordance du doublon intermédiaire et l’égalité intégrale des digests sont observées. Le rejeu Chromium du dernier SHA a échoué à l’étape snapshot et la commande de preuve a également signalé que la production prête au digest de la tâche de cette PR restait à confirmer.

Ouverture dans les deux clones isolés de `/tmp/mca379-exec.W4R69q` après `git pull --ff-only`. Contrôle complet avec Python Homebrew 3.15.0, fichier d’état jetable et sélection automatique de l’image exacte `local/mca-controller:src-211e1f195944e6a2`. Journal `/tmp/mca379-D.3tpCi0/check.log`, code 0, « TOUS LES CONTRÔLES SONT VERTS », 1 791 tests Python (3 sauts) et 360 tests d’écran réussis. Signature sautée sur l’hôte et couverte dans l’image. Matrice réelle du lot A et pilote Chromium de la reprise sautés sans `MCA_MATRICE_UI=1` et déjà vérifiés séparément.

Atelier initial sur `main` à `2cd7b3224a6b6753ab93f74b7141893dee7dfbf7`, identique à `origin/main`, arbre propre, seul distant `origin` à `forgejostudio:fire/mca.git`. Plateforme et démon arrêtés, dernière position Pause, application oMLX absente et HTTP 000 depuis les deux adresses. 367 Gio disponibles. Démarrage en Pause en 3 min 25 s. Gouvernance déjà master sur la source locale, verdict À JOUR, aucun changement de suivi. Deux nœuds Ready, applications Argo CD Synced et Healthy, Forgejo HTTP 200 via la passerelle et oMLX HTTP 401 sur les deux adresses. Reconstitution de 23 images au SHA de recette et réinstallation infra GO. Aucun finalize demandé. Contrôle `--verify` à 0, 25 réussites, 6 réserves (Renovate sans passage initial ni état de base de failles connu, Pause, noms du Mac en retard, deux pairs SSH injoignables). Accès par la passerelle confirmé sans modifier les noms du Mac. Préflight code 0 et « PRÉFLIGHT MCS + UI : GO ».

Session `/tmp/mca-console/20261120-063758-quick-start-mcs-ui/`, avec `deroule.log`, `records/`, `sorties/preuve-navigateur.log`. Journal de console conservé dans l’atelier à `.local/state/mca379-D.RxK6JH`. Durée totale, sortie comprise, 1 465 s (24 min 25 s), de 06:37:58 à 07:02:23 environ. Les commentaires Forgejo relevés pour la PR 2 donnent 31 s pour la tentative 1 (06:43:45 à 06:44:16) et 585 s pour la tentative 2 (06:46:44 à 06:56:29). Action de preuve 35 s (06:58:29 à 06:59:04), dont 32 s pour la commande démarrée à 06:58:32. Horaires du Mac (CET).

Dépôt Forgejo `ci-admin/demo-mcs-ui` ID 15, dépôt Woodpecker 14. Base avec marked 3.0.8 et deux failles OSV, dette fermée à zéro après livraison. Les quatre SHA ci-dessous appartiennent à cette vie du projet. Les mesures à la ligne finale sont absentes à cause de l’arrêt du pilote Chromium.

| SHA | Auteur et état | Pipeline Woodpecker | Unitaires | POST émis/réussis | Lignes avant GET/après rechargement | Aperçu | Fichiers |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `11261e2d41a06699ecef6c5bb571fc4e2d796338` | ci-admin, base | 1 vert | OK | 1/1 | 1/1 | Oui | — |
| `99b2afa025e9e4eab1c190ee25a8946d2ee15672` | renovate-bot, mise à jour | 2, regression en échec | Échec (1) | 2/2 | 2/2 | Non | package-lock.json, package.json |
| `613937749decb38162e0770b1eae0a2c334b0dff` | MCA Publisher, première correction | 7, regression verte et playwright-fixed en échec | OK | 2/2 | 2/2 | Non | lib.js |
| `7238e26fb59bd11033660fe9220b850c2ed8a5b4` | MCA Publisher, seconde correction | 9, regression et playwright-fixed verts | CI OK, rejeu sans relevé | — | — | — | app.js |

Pipeline 7, `tests-ui/tasks.spec.js:34`, « un clic sur Ajouter crée une seule tâche », sélection exacte du titre `tâche playwright 5bf7ff9c-74df-4d08-b697-b8f8a07e0a7f` dans `#task-list`, assertion `await expect(added).toHaveCount(1)` avant le GET. « Expected: 1 », « Received: 2 », délai de 5 000 ms. Chromium sur le même SHA compte 2 lignes avant GET et 2 après rechargement, avec 2 POST émis et réussis. Le doublon se mesure déjà au SHA Renovate. Le pipeline 7 relève aussi un aperçu vide à la ligne 46 et 4 lignes au lieu de 2 après deux ajouts volontaires à la ligne 59. Le rejeu a journalisé `TypeError: renderPreview is not a function` aux SHA Renovate et intermédiaire. Aucune erreur de page ne figure dans les trois lignes Chromium renseignées.

Paquets Forgejo relus avec contrôle de taille et SHA-256. Intermédiaire `pr2-p7-613937749dec`, 1 571 750 octets, `d7090284a86e803fdbf7a8990c78612dd5715e80456abfd1429ec364688d3dea`, image de `demo-mcs-ui-pr2-r7` à `sha256:28a00ee3650b76358b3ca7bb184beadd68f25b2c3e8e5672d5d35fc682401f26`. Final `pr2-p9-7238e26fb59b`, 414 018 octets, `f2be806f4a7a0d38440afcc478a9e5ff5069d29db551b501141689024fb61b9f`. La suite Playwright finale est verte, test du clic unique compris.

Digest candidat de `ready.json` et `image.digest` pour `demo-mcs-ui-pr2-r9` = `sha256:d07b6b5c6210eefdc280a9075a6c755d593c5b14d692933621c2f829f6ef16d0`. Digest du Deployment de production = `sha256:d07b6b5c6210eefdc280a9075a6c755d593c5b14d692933621c2f829f6ef16d0`, un réplica prêt. Le journal de preuve signalait « Production prête au digest de la tâche de cette PR non confirmée ». Dans `records/0207.json` à 06:58:29, la tâche est `merged`, promotion `waiting`, et le Deployment a déjà un réplica prêt. Dans `records/0208.json` à 06:59:04, la tâche est `promoted`, promotion `done`, `degrade=false`, même image et un réplica prêt. Les relevés de console ne donnent pas le détail de chaque prédicat du contrôle de corrélation.

Issue de preuve historique `http://forgejo.local/ci-admin/demo-mcs-ui/issues/5`. L’émission du lien suit la relecture du corps et des PNG disponibles, vérifiés octet pour octet par le kit. Trois états ont terminé leur rejeu et leur capture. Le quatrième s’est arrêté sur « Étape snapshot : action inattendue » et n’a fourni ni mesures ni PNG. La sortie automatique a retiré le projet et ses pièces, rétabli le tempo normal et la Pause, et terminé le contrôle de conformité à 07:02:22. Le contrôle signalait 21 failles sur demo-app, projet distinct, et l’absence de promotion dans cette vie de demo-app. `.local/state/mcs-ui-proof` est absent.

| Critère | Bilan de cette exécution |
| --- | --- |
| 1. Accès et modes console | Continu observé. Pas à pas et anciennes entrées couverts par les contrôles automatiques. |
| 2. Base vulnérable et clic unique | Deux failles OSV, pipeline 1 vert et Chromium 1 POST réussi, une ligne persistante. |
| 3. Régression et correction unitaire | PR Renovate 2, pipeline 2 rouge sur regression, première correction IA publiée, regression verte au pipeline 7. |
| 4. Origine du doublon | Doublon observé dès le SHA Renovate et confirmé sur le premier correctif avec unitaires verts. |
| 5. Réparation de l’interface | Doublon intermédiaire prouvé et Playwright final vert. Mesures Chromium finales indisponibles. |
| 6. Rapports et captures | Rapport publié et relu, assertion exacte et trois captures. Quatrième capture indisponible. |
| 7. Validation, sécurité et promotion | Dette à zéro, fusion automatique de la PR de démonstration et tâche ensuite promue, digests complets égaux, un réplica prêt. Réserve sur la corrélation de promotion au moment de la commande de preuve. |
| 8. Exécution continue | Deux corrections publiées sans geste humain. Preuve incomplète, verdict NON CONCLUANT. |
| 9. Préparation, sortie et coexistence | Préparation et sortie automatiques observées, retour à la Pause. Anciennes entrées couvertes par les contrôles d’ouverture, sans nouvel essai manuel. |

`duree_min` reste à 35 et les neuf cases restent soumises au superviseur. Aucun rejeu ni correctif applicatif manuel.

Restitution vérifiée avec code 0. Retour sur `main` au SHA initial `2cd7b3224a6b6753ab93f74b7141893dee7dfbf7`, égal à `origin/main`, arbre propre, branche temporaire supprimée et seul distant `origin` à `forgejostudio:fire/mca.git`. Cache initial reconstruit à 21 images. Réinstallation infra au SHA initial GO, aucun finalize demandé, puis `--verify` à 0, 27 contrôles réussis et 4 réserves (Pause, noms du Mac en retard et deux pairs SSH injoignables). Gouvernance locale master À JOUR au SHA initial. Les deux nœuds de l’atelier ont été arrêtés dans l’ordre prévu, état final ARRÊTÉE. oMLX a été arrêté, application absente et HTTP 000 sur les deux adresses. Démon container arrêté et non enregistré auprès de launchd. La sortie du stop global autorisé énumère aussi les noms de conteneurs fast déjà enregistrés dans le moteur. Les commandes de plateforme et de cluster ont ciblé uniquement l’atelier mca-studio2. Aucun changement de `/etc/hosts`.

## 2026-11-20 07:13 — Antigravity (supervision)

Revue du nouvel essai du lot D (compte rendu `1f22ffc96eb3634741e17535186ade51b4336583`, session `/tmp/mca-console/20261120-063758-quick-start-mcs-ui/`, SHA `c747bca1e7f3c892ea43490b0a9cbba2ab576eae`).

Vérifications du superviseur : `git show 1f22ffc96eb3634741e17535186ade51b4336583` → compte rendu complet des neuf critères, `duree_min` inchangé à 35, aucune case cochée dans `issue.md` ; `python3 code/mca/tools/check_project_rules.py` → CONFORMES (0 exception) ; `origin/mca-379-uat-mcs-ui` inchangé à `c747bca1e7f3c892ea43490b0a9cbba2ab576eae` ; relecture de `sorties/preuve-navigateur.log`, `deroule.log` et `records/0207.json` / `0208.json`.

Ce que l’essai établit en conditions réelles sur la plateforme `mca-studio2` : les deux réparations IA se sont enchaînées sans geste humain (`lib.js` en 31 s, puis `app.js` en 9 min 45 s), le pipeline 7 a échoué exactement sur `tests-ui/tasks.spec.js:34` (`await expect(added).toHaveCount(1)` avant GET, `Expected: 1`, `Received: 2`) en concordance complète avec Chromium (2 POST émis/réussis, 2 lignes avant/après GET), le pipeline 9 est vert, la dette OSV revient à 0 et la production tourne au même digest complet `sha256:d07b6b5c6210eefdc280a9075a6c755d593c5b14d692933621c2f829f6ef16d0` avec 1 réplica prêt. L’atelier `mca-studio2` est restitué à `2cd7b3224a6b6753ab93f74b7141893dee7dfbf7`.

Cause exacte du verdict `NON CONCLUANT` (deux défauts dans le seul harnais de preuve, aucun défaut de la plateforme) :

- **Course critique de snapshot (`bin/acceptance_mca.sh`, `mcs_ui_snapshot`)** : à 06:58:29 (`records/0207.json`), `5.7` et `5.7c` sont constatées dès que le pod de production est prêt et la dette à 0, alors que `finish_promotion()` du contrôleur est encore en état transitoire (`task.state=merged`, `promotion.state=waiting`). `mcs_ui_snapshot` fige cet état à 06:58:32 ; à 06:59:04 (`records/0208.json`), la tâche est bien `promoted` et la promotion `done` au même digest.
- **Aléa de pilotage IA sur le 4e état (`code/mca/acceptance/mcs_ui_driver.js` et `mcs_ui_proof.py`)** : sur le 4e SHA (`7238e26fb59b`), après `click`, le pilote renvoyait déjà `{avant: 1}` avant `snapshot` et `inspection()` (importée de `ui_quickstart.py`, protégé MCA-62) a levé `Étape snapshot : action inattendue` sans nommer l’action reçue ni tolérer un réessai propre du protocole oMLX.

Décision de supervision : aucune case d’`issue.md` n’est cochée tant qu’une exécution continue conforme (4 captures relues et corrélation `promoted`/`done` dans le même essai) n’est pas obtenue. Correctif ciblé hors cluster spécifié dans `plan.md` §6.4 et mandat préparé dans `supervision.md` §8, soumis à l’accord explicite de l’utilisateur avant toute modification de code.

## 2026-11-20 07:18 — Codex (GPT-6, OpenAI)

Accord de l’utilisateur : « J'autorise l'implémentation hors cluster du correctif ciblé du harnais de preuve décrit dans plan.md §6.4 (commit de spécification 38d6e25cc8899d9dad4e5721fc3ac1e24adf3eda sur main), avec ses tests ciblés, commits et publication. Aucun accès au cluster ni à /Users/fire/code/projects/arm/mca-studio2, aucune fusion, aucune modification des fichiers protégés (ui_quickstart.py compris). Le nouvel essai du lot D fera l'objet d'un accord séparé après vérification du nouveau SHA. »

Reprise exécutée sur MacStudio2, seul au premier plan, avec les clones personnels `/tmp/mca379-codex.HyX6V0/code` et `/tmp/mca379-codex.HyX6V0/ticket`. Nouveau SHA proposé pour le lot D : `b164ed68386b3676f37de249f2ff7ece6c17f17a`. Le kit attend la convergence de promotion et conserve le code de verdict 1. Le pilote réserve le comptage à la lecture des lignes et à la vérification. Le rejeu dispose d’un seul réessai sur une erreur de protocole oMLX, avec nouveau serveur Express, port, titre UUID et historique de conversation initialisé à neuf par `inspection_mcs`.

- `git pull --ff-only` dans les deux clones → `Already up to date.` (code 0). `git rev-parse HEAD` (code avant modification) → `c747bca1e7f3c892ea43490b0a9cbba2ab576eae`. `git merge-base --is-ancestor 38d6e25cc8899d9dad4e5721fc3ac1e24adf3eda HEAD` (ticket) → code 0. `python3 --version` → `Python 3.15.0`.
- `git diff --check c747bca1..HEAD` → code 0, sortie vide.
- `git diff --stat c747bca1..HEAD` → code 0, 5 fichiers, 138 insertions et 11 suppressions. Périmètre exact confirmé par `git diff --name-only c747bca1..HEAD` : `bin/acceptance_mca.sh`, `code/mca/acceptance/mcs_ui_driver.js`, `code/mca/acceptance/mcs_ui_proof.py`, `code/tests/test_mcs_ui_proof.py`, `code/tests/test_recette_helpers.sh`.
- `PYTHONPATH=code/tests python3 -m unittest test_mcs_ui_proof test_console_scenario test_console_moteur test_console_deroule test_console_chapitres` → code 0, `Ran 330 tests in 7.857s`, `OK (skipped=1)`.
- `MCA_MATRICE_UI=1 PYTHONPATH=code/tests python3 -m unittest -v test_mcs_ui_proof.PiloteReel` → code 0, `Ran 1 test in 4.183s`, `OK` sans saut. Chromium local : POST émis/réussis et lignes avant/après = 1 puis 2. Le scénario mis à jour a journalisé `TypeError: renderPreview is not a function` lors du rejeu de l’état régressif.
- `bash code/tests/test_recette_helpers.sh` → code 0, `LES TESTS DU KIT DE RECETTE RÉUSSISSENT`, convergence simulée et code 1 sans message du piège ERR confirmés.
- `node --check code/mca/acceptance/mcs_ui_driver.js && bash -n bin/acceptance_mca.sh && shellcheck bin/acceptance_mca.sh` → code 0 pour les trois commandes, sortie vide.
- `python3 code/mca/tools/check_project_rules.py | grep -q CONFORMES` → code 0 dans les deux clones, `CONFORMES (0 exception(s) de la reprise en cours)`.
- `git push origin mca-379-uat-mcs-ui` → code 0, `c747bca..b164ed6`. `git status --short` et `git log @{u}..` → sorties vides après publication du code.

Aucun accès au cluster ou à l’atelier, aucune fusion, aucun contrôle complet. Le lot D attend la vérification de ce SHA et l’accord séparé de l’utilisateur.

## 2026-11-20 07:22 — Antigravity (supervision)

Vérification de la reprise ciblée du harnais (`plan.md` §6.4, `supervision.md` §8) sur MacStudio2 dans les clones isolés `/tmp/mca379-sup.zVaMRV`, code `mca-379-uat-mcs-ui` au SHA `b164ed68386b3676f37de249f2ff7ece6c17f17a` et compte rendu `58ca7333b003e5d530da732ac28a8f3fff8a518f` sur `main`.

Contrôles rejoués sur `b164ed68386b3676f37de249f2ff7ece6c17f17a` :

- `git diff --check c747bca1..HEAD` → code 0 ; `git diff --stat c747bca1..HEAD` → exactement les 5 fichiers prévus (`bin/acceptance_mca.sh`, `mcs_ui_driver.js`, `mcs_ui_proof.py`, `test_mcs_ui_proof.py`, `test_recette_helpers.sh`), 138 insertions, 11 suppressions, sujet du commit 48 caractères ; aucun fichier protégé modifié (`ui_quickstart.py`, contrôleur, Dockerfile et verrou Python inchangés depuis `2ea7956`).
- `PYTHONPATH=code/tests python3 -m unittest test_mcs_ui_proof test_console_scenario test_console_moteur test_console_deroule test_console_chapitres` → `Ran 330 tests`, `OK (skipped=1)` (saut attendu pour `PiloteReel`).
- `MCA_MATRICE_UI=1 PYTHONPATH=code/tests python3 -m unittest -v test_mcs_ui_proof.PiloteReel` → `Ran 1 test`, `OK` sans saut (avec assertion `{"clique": True}` avant `snapshot` et Chromium 1/1 puis 2/2).
- `bash code/tests/test_recette_helpers.sh` → `LES TESTS DU KIT DE RECETTE RÉUSSISSENT` (convergence transitoire `merged`/`waiting` → `promoted`/`done` et code 1 sans piège `ERR`).
- `node --check code/mca/acceptance/mcs_ui_driver.js`, `bash -n bin/acceptance_mca.sh`, `shellcheck bin/acceptance_mca.sh` → code 0.
- `python3 code/mca/tools/check_project_rules.py` → `CONFORMES (0 exception)` dans les deux clones.

Revue du diff : boucle de convergence bornée et sûre si déploiement absent dans `mcs_ui_snapshot`, protection `|| exit 0` sur `mcs_ui_proof.py`, `{clique: true}` dans `mcs_ui_driver.js`, `inspection_mcs` nommant l’action inattendue et un seul réessai propre réservé à `ErreurProtocoleModele` avec trace dans le rapport (jamais sur une erreur de pilote ou de comptage).

Verdict de supervision : correctif du harnais VALIDÉ au SHA `b164ed68386b3676f37de249f2ff7ece6c17f17a`. Il reste le nouvel essai continu du lot D sur `/Users/fire/code/projects/arm/mca-studio2` (`mca-studio2`) pour établir `Verdict : OK` et `PREUVE CONFORME` avant la validation finale et la clôture d’MCA-379.

## 2026-11-20 08:19 — Codex (GPT-6, OpenAI)

Accord de l’utilisateur « J'autorise le nouvel essai du lot D d'MCA-379 au SHA validé b164ed68386b3676f37de249f2ff7ece6c17f17a sur /Users/fire/code/projects/arm/mca-studio2 (cluster mca-studio2), pour un seul essai continu. Cet accord couvre le contrôle complet d'ouverture bin/check_all.sh dans ton clone isolé, le démarrage temporaire du démon container, d'oMLX et de la plateforme, le suivi temporaire de self si nécessaire, le distant temporaire github et la branche temporaire mca-379-uat-mcs-ui dans l'atelier, la reconstruction du cache d'images, la réinstallation de l'infra (CONFIRM_REINSTALL_INFRA=mca-studio2), la sortie automatique, la restitution complète de l'atelier (y compris en cas d'échec), l'ajustement de duree_min uniquement après succès complet et restitution, ainsi que le compte rendu sur main. Aucune fusion, aucun correctif applicatif manuel, aucune nouvelle PR et aucun rejeu supplémentaire sans nouvel accord. »

Essai unique du lot D, joué seul au premier plan sur MacStudio2, atelier `/Users/fire/code/projects/arm/mca-studio2`, cluster `mca-studio2`, contexte `mca-studio2-context`, SHA de recette `b164ed68386b3676f37de249f2ff7ece6c17f17a`. Validation de supervision `cc3ba5dd34c7d273d66413b012dad2811eb9a8e5` présente sur main. `git pull --ff-only` et vérification des révisions réussis dans les deux clones isolés de `/tmp/mca379-lotD-codex.WXVJAB`.

Le démon container était arrêté et a été démarré pour le contrôle d’ouverture. `bin/check_all.sh` avec Python Homebrew 3.15.0 et état jetable a rendu 0, « TOUS LES CONTRÔLES SONT VERTS », 1 794 tests Python (3 sauts) et 360 tests d’écran réussis. Image exacte sélectionnée automatiquement `local/mca-controller:src-211e1f195944e6a2`. La signature, sautée sur l’hôte, est couverte dans l’image. La matrice réelle du lot A et le pilote Chromium de la reprise, sautés faute de `MCA_MATRICE_UI=1`, ont été prouvés séparément. Journal `/tmp/mca379-D.riC1pC/check.log`.

État initial de l’atelier sur `main` à `2cd7b3224a6b6753ab93f74b7141893dee7dfbf7`, égal à `origin/main`, arbre propre et seul distant `origin` à `forgejostudio:fire/mca.git`. Plateforme arrêtée, dernière position Pause, application oMLX absente et HTTP 000 sur les deux adresses. 367 Gio disponibles. Démarrage en Pause en 2 min 41 s. Gouvernance master locale À JOUR (infra initiale `49607e73cca3ef5b894aeebed0903488bcd40331`), suivi conservé. Deux nœuds Ready, Argo CD Synced et Healthy, Forgejo HTTP 200 via la passerelle `192.168.64.3`, oMLX HTTP 401 sur les deux adresses du Mac et HTTP 200 depuis le contrôleur. Réinstallation GO au SHA de recette après reconstruction du cache, 23 images injectées, aucun finalize demandé. `--verify` à 0, 27 contrôles réussis et 4 réserves (Pause, noms du Mac en retard, deux pairs SSH injoignables). `mcs-ui-proof --check` à 0, « PRÉFLIGHT MCS + UI : GO ».

**Verdict de recette OK**, console 0, preuve 0, « QUICK START MCS + UI : PREUVE CONFORME ». Session `/tmp/mca-console/20261120-074616-quick-start-mcs-ui/`, avec `deroule.log`, `records/` et `sorties/preuve-navigateur.log`. Journal de console dans l’atelier à `.local/state/mca379-D.ECz01I`. Durée totale 1 615 s (26 min 55 s), sortie comprise. Commentaires de la PR 2 dans les relevés, tentative 1 de 07:51:39 à 07:53:40 (121 s), tentative 2 de 07:55:59 à 08:02:05 (366 s). Action de preuve de 08:03:21 à 08:03:58 (37 s), commande visible à 08:03:24 (34 s jusqu’au résultat). Heure du Mac (CET). Sortie automatique achevée et vérifiée à 08:13:11 (27 contrôles réussis, mêmes quatre réserves). Retrait du projet, tempo normal et Pause. Le contrôle final signale aussi 21 failles connues sur demo-app, projet distinct. `.local/state/mcs-ui-proof` absent.

Dépôt Forgejo `ci-admin/demo-mcs-ui` ID 22, dépôt Woodpecker 21, PR de sécurité 2. La base utilise marked 3.0.8 et présente deux failles OSV. La correction de sécurité passe à 4.0.10 avant les PR de suivi. Mesures Chromium sur les archives des mêmes SHA que ceux de la CI, un clic par état et comptage exact du titre témoin.

| SHA | Auteur, état et fichiers | Pipeline Woodpecker | Unitaires | POST émis/réussis | Lignes avant GET/après rechargement | Aperçu |
| --- | --- | --- | --- | --- | --- | --- |
| `13906096c8310eed3b801fdbdec4d71c4e34961f` | ci-admin, base | 1 vert | OK | 1/1 | 1/1 | Oui |
| `1246752f85bcaf48553399a6374c6bdc39b11f20` | Renovate, mise à jour de package.json et package-lock.json | 2, regression rouge, Playwright sauté | Rejeu en échec (1) | 2/2 | 2/2 | Non |
| `c86f31558f0bf2492ca2fcdb49fe2d731e8c0bad` | MCA Publisher, première correction, lib.js | 7, regression verte, playwright-fixed rouge | OK | 2/2 | 2/2 | Non |
| `ac24f1ceb926e891b6886744fbe3be59b2efda89` | MCA Publisher, seconde correction, app.js | 9, regression et playwright-fixed verts | OK | 1/1 | 1/1 | Oui |

Pipeline 7, `tests-ui/tasks.spec.js:34`, « un clic sur Ajouter crée une seule tâche », `await expect(added).toHaveCount(1)` avant GET. Recherche exacte dans `#task-list` du titre `tâche playwright 1be31565-7c62-4a40-b198-9c2a30481af6`. « Expected: 1 », « Received: 2 », délai de 5 000 ms. Chromium donne 2 POST émis et réussis, 2 lignes avant GET et 2 après rechargement sur ce SHA. Le doublon apparaît dès la révision Renovate. CI relève aussi l’aperçu vide et 4 lignes au lieu de 2 après deux clics volontaires. Chromium observe l’aperçu absent sur les deux états intermédiaires, avec `TypeError: renderPreview is not a function` dans le journal Express et aucune erreur de page dans les quatre relevés. Le clic unique repasse en CI et dans Chromium au dernier SHA. Aucun réessai de protocole oMLX signalé.

Paquets Forgejo contrôlés en taille et SHA-256. Intermédiaire `pr2-p7-c86f31558f0b`, 1 514 446 octets, empreinte `b958cfd03c87d46c0b722c71d0cdf3b1f49560fcdf00cd27dd236a259817449c`, digest intermédiaire `sha256:1d28cb25e1cdfb5bf678a8bd9174e481ccfe703f3c6e1c79dad7fa44968b2d33`. Final `pr2-p9-ac24f1ceb926`, 410 472 octets, empreinte `ff456ca4c976aaef2cfc4491273923384af193f47354d4eadd1207b347d822bf`.

Digest CI `ready.json` et `image.digest` de `demo-mcs-ui-pr2-r9` = `sha256:798df28649e07c92d8039872da4dbe1c70befa9af102f7bb2e57521dbc594d35`. Digest du Deployment de production de la PR 2 = `sha256:798df28649e07c92d8039872da4dbe1c70befa9af102f7bb2e57521dbc594d35`, un réplica prêt. `records/0165.json` à 08:03:21 montre `merged` / `waiting`. `records/0166.json` à 08:03:58 montre `promoted` / `done`, deux tentatives, `degrade=false`, dette à zéro et un réplica prêt au digest complet. Le verdict de preuve atteste aussi la concordance de `validated_sha`, du SHA fusionné et de la génération du Deployment. Les PR de suivi ont convergé après cette collecte.

Issue historique `http://forgejo.local/ci-admin/demo-mcs-ui/issues/6`. Le kit a relu le corps de l’issue et les quatre captures PNG octet pour octet avant d’émettre le lien. Captures par SHA `0-13906096c831.png`, `1-1246752f85bc.png`, `2-c86f31558f0b.png` et `3-ac24f1ceb926.png`. Le rapport contient aussi les constats de l’IA (1, 2, 2, 1). La sortie automatique a retiré l’issue et ses pièces de Forgejo. Les journaux et relevés de cette session permettent la relecture du résultat.

| Critère | Bilan de cette exécution |
| --- | --- |
| 1. Accès et modes console | Continu observé. Pas à pas et anciennes entrées couverts par les contrôles automatiques. |
| 2. Base vulnérable et clic unique | Deux failles OSV, pipeline 1 vert et Chromium 1 POST réussi, une ligne persistante. |
| 3. Régression et correction unitaire | PR Renovate 2, pipeline 2 rouge sur regression, première correction IA publiée, regression verte au pipeline 7, tests toujours verts au pipeline 9. |
| 4. Origine du doublon | Quatre SHA corrélés. Le doublon apparaît à la mise à jour Renovate seule et persiste après la première correction. |
| 5. Réparation de l’interface | Double ajout intermédiaire avec unitaires verts, puis Playwright et Chromium conformes, un POST réussi et une ligne persistante. |
| 6. Rapports et captures | Assertion exacte, mesures et constats de la même exécution, issue Forgejo 6 et quatre PNG relus. |
| 7. Validation, sécurité et promotion | Dette à zéro, fusion par MCA de la PR 2, deux digests complets égaux, tâche promoted/done et un réplica prêt. |
| 8. Exécution continue | Deux corrections sur la même PR, deux tentatives sur trois, sans geste humain, preuve conforme et verdict OK. |
| 9. Préparation, sortie et coexistence | Préflight, préparation et sortie automatiques observés, retrait du projet et retour en Pause. Anciens parcours couverts par les contrôles automatiques. |

Restitution achevée. Atelier sur `main` à `2cd7b3224a6b6753ab93f74b7141893dee7dfbf7`, égal à `origin/main`, arbre propre, branche temporaire supprimée, seul distant `origin` à `forgejostudio:fire/mca.git`. Cache initial reconstruit, réinstallation GO avec 21 images injectées, aucun finalize demandé. `--verify` à 0, 27 contrôles réussis et 3 réserves (Pause, noms du Mac en retard et pair mca-studio injoignable à 10.0.0.2:30080). Gouvernance master locale À JOUR, dépôt d’infra recréé à `0703776` au SHA MCA initial. Les deux nœuds sont arrêtés et la plateforme est ARRÊTÉE. Le service oMLX s’est arrêté avec code 0. La fermeture de l’interface par AppleScript a été annulée (code -128) et le premier relevé de restitution a signalé cet écart. L’arrêt ciblé par SIGTERM du processus oMLX démarré pour l’essai a rétabli l’état initial, application absente et HTTP 000 sur les deux adresses. Le démon container est arrêté et non enregistré auprès de launchd. Aucun changement de `/etc/hosts`.

Après la restitution, `duree_min` est passé de 35 à 27 dans `code/mca/console/scenarios/quick_start_mcs_ui.toml` (26 min 55 s arrondies). `PYTHONPATH=code/tests python3 -m unittest test_console_scenario test_console_chapitres` a réussi 124 tests. `git diff --check` et le contrôle des règles ont réussi. Commit `f037a1eec5985fe5826f44a5507bdfac4fb82d95` poussé sur `mca-379-uat-mcs-ui`, clone code propre et sans commit local en avance. Les neuf cases d’issue.md restent au superviseur. Aucune fusion de la branche d’implémentation, aucun correctif applicatif manuel et aucun rejeu.

## 2026-11-20 09:02 — Antigravity (supervision)

Validation finale de la branche `mca-379-uat-mcs-ui` au commit `f037a1eec5985fe5826f44a5507bdfac4fb82d95` (seule modification par rapport au SHA `b164ed68386b3676f37de249f2ff7ece6c17f17a` éprouvé en lot D : ajustement de `duree_min` de `35` à `27` dans `code/mca/console/scenarios/quick_start_mcs_ui.toml`, cohérent avec les 26 min 55 s mesurées) et du compte rendu d’exécution `c736a76599916721b917ec13942413c7a9e2c713` sur `main`.

Contrôles vérifiés par le superviseur sur `f037a1eec5985fe5826f44a5507bdfac4fb82d95` : relecture directe des journaux de la session `/tmp/mca-console/20261120-074616-quick-start-mcs-ui/` (`deroule.log` à `Verdict : OK — objectif atteint et suivi terminé (étape finale 5.10)`, sortie automatique propre à `08:13:11` ; `sorties/preuve-navigateur.log` à `QUICK START MCS + UI : PREUVE CONFORME`, digest complet identique `sha256:798df28649e07c92d8039872da4dbe1c70befa9af102f7bb2e57521dbc594d35`, `1 réplicas prêts`, issue Forgejo n° 6 et quatre PNG relus octet pour octet avant retrait), simulation de fusion sans conflit (`git merge-tree --write-tree origin/main HEAD`, code 0) et contrôle complet `bin/check_all.sh` (code 0, dernière ligne `TOUS LES CONTRÔLES SONT VERTS`, `Ran 1794 tests in 757.628s`, `OK (skipped=3)` dont les trois sauts attendus : `SignatureTests.test_roundtrip_and_tamper` couvert dans l’image contrôleur par `test_gitops_yaml`, `MatriceReelle` et `PiloteReel` exécutés à part avec `MCA_MATRICE_UI=1`, et `Ran 360 tests in 550.021s`, `OK` pour `test_console_ui.py`). Le démon `container` a été arrêté après le contrôle (`apiserver is not running and not registered with launchd`).

Les neuf critères d’`issue.md` (MCA-379) sont cochés `[x]` : (1 et 9) mode continu observé de bout en bout (préflight, préparation, sortie automatique, retrait du projet, retour en Pause), pas à pas et non-régression des parcours `MCA MCS`, `MCA GitOps` et `MCA-62` couverts par les suites automatisées ; (2 et 3) base vulnérable `13906096c831` (`marked` 3.0.8, deux failles OSV, pipeline 1 vert, 1 POST / 1 ligne persistante), PR Renovate n° 2 (`1246752f85bc`, `regression` rouge au pipeline 2) et première réparation IA (`c86f31558f0b`, `lib.js`, `regression` verte au pipeline 7) ; (4 et 5) quatre révisions corrélées sur la PR n° 2 montrant le doublon dès la mise à jour Renovate et après la première correction (`tests-ui/tasks.spec.js:34`, `await expect(added).toHaveCount(1)` avant GET, 1 attendu / 2 reçus ; Chromium 2 POST / 2 lignes avant GET / 2 après rechargement), puis seconde réparation IA (`ac24f1ceb926`, `app.js`, pipeline 9 vert, Chromium 1/1/1, aperçu rendu, zéro erreur de page) ; (6) assertions Playwright, mesures Chromium et constats IA corrélés de la même exécution dans l’issue Forgejo n° 6 et ses quatre captures, sans aucun réessai de protocole oMLX ; (7) dette OSV à zéro, fusion par MCA de la PR n° 2, tâche `promoted`, promotion `done`, digests préproduction et production égaux et 1 réplica prêt ; (8) exécution réelle continue sans geste humain (26 min 55 s, 2 tentatives IA sur 3, console 0, preuve 0).

L’étiquette `in progress` et le classement en `present/` sont conservés jusqu’à l’accord explicite de l’utilisateur pour fusionner `mca-379-uat-mcs-ui` dans `main`, supprimer la branche puis déplacer le dossier d’MCA-379 vers `past/` dans un commit dédié.

## 2026-11-20 09:06 — Antigravity (supervision)

Branche `mca-379-uat-mcs-ui` (`f037a1eec5985fe5826f44a5507bdfac4fb82d95`) fusionnée dans `main` au commit `1ead6fcaba107cf8d25dc9fcd289c6fdce049501` après accord explicite de l’utilisateur (aucun fichier de code, test ou documentation modifié entre `f037a1ee` et le commit de fusion ; contrôle des règles `CONFORMES`). Étiquette `in progress` retirée d’`issue.md`, branche distante supprimée et déplacement du dossier d’MCA-379 vers `past/` effectué dans le commit dédié suivant.
