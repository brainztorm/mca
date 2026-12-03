# Inventaire des changements MCA-62

La comparaison de `fe4e096` à `a31010e` porte sur 78 chemins suivis par Git, dont 31 ajouts et 47 modifications.

## Commandes et installation

- `bin/acceptance_mca.sh` — Lance la démonstration, l’activation de Woodpecker, les PR de recette et l’enregistrement du contrat publié.
- `bin/mca-init-day0-kiac_mca.sh` — Publie les références uiRunner et Renovate sur deux lignes YAML distinctes et prend en charge les caches antérieurs. Partage le contrôle Woodpecker du SHA des PR de gouvernance.
- `bin/check_all.sh` — Enregistre les tests des nouveaux parcours et le contrôle du script du banc.
- `bin/console_mca.sh` — Ajoute le Quick Start d’interface à l’aide du lanceur.
- `bin/offline_images_download_script_kiac_mca.sh` — Prépare le navigateur par défaut et inclut les workers dans la construction et l’empreinte de l’image.
- `bin/teardown_mca.sh` — Recense puis retire le profil dédié et le cache Playwright lors du démontage.

## Application de recette demo-ui

- `code/mca/acceptance/demo-ui/.dockerignore` — Écarte dépendances locales, tests et résultats du contexte de construction.
- `code/mca/acceptance/demo-ui/.gitignore` — Écarte du dépôt applicatif les dépendances installées et les sorties de tests.
- `code/mca/acceptance/demo-ui/Dockerfile` — Construit l’image Node de l’application avec les dépendances du verrou.
- `code/mca/acceptance/demo-ui/README.md` — Explique le formulaire, la rupture Markdown attendue et l’enregistrement du projet de recette.
- `code/mca/acceptance/demo-ui/app.js` — Refuse le titre vide dans le navigateur, garde la validation serveur et redirige en GET après chaque ajout valide.
- `code/mca/acceptance/demo-ui/contract.yaml` — Définit les contrôles d’interface, les trois parcours IA, les chemins protégés et la politique de promotion.
- `code/mca/acceptance/demo-ui/fixtures/compat.js` — Fige le rendu Markdown historique dont la mise à jour de sécurité révèle l’incompatibilité.
- `code/mca/acceptance/demo-ui/fixtures/tasks.json` — Fournit les deux tâches initiales communes aux vérifications.
- `code/mca/acceptance/demo-ui/index.js` — Monte la route de compatibilité protégée avant le formulaire, puis démarre le serveur.
- `code/mca/acceptance/demo-ui/lib.js` — Centralise la validation des titres, leur échappement, l’ajout et le tri des tâches.
- `code/mca/acceptance/demo-ui/package-lock.json` — Fige le graphe npm de référence utilisé par l’installation et le scan OSV.
- `code/mca/acceptance/demo-ui/package.json` — Déclare les commandes Node et les versions initiales d’Express et de marked.
- `code/mca/acceptance/demo-ui/playwright.config.js` — Configure le navigateur, l’adresse de la préproduction et les fichiers de preuve.
- `code/mca/acceptance/demo-ui/renovate.json` — Limite les mises à jour de marked et d’Express aux versions antérieures à la majeure 5.
- `code/mca/acceptance/demo-ui/test.js` — Vérifie la logique des tâches, les routes HTTP et l’échappement des saisies.
- `code/mca/acceptance/demo-ui/tests-ui/compat.spec.js` — Vérifie dans le navigateur que l’aperçu Markdown affiche le texte en gras.
- `code/mca/acceptance/demo-ui/tests-ui/health.spec.js` — Vérifie la réponse de santé du projet servi en préproduction.
- `code/mca/acceptance/demo-ui/tests-ui/home.spec.js` — Vérifie le titre de l’accueil et la navigation vers les tâches.
- `code/mca/acceptance/demo-ui/tests-ui/tasks.spec.js` — Compte les POST par clic, vérifie deux ajouts persistants du même titre et signale les erreurs JavaScript de page. Contrôle les tâches initiales et le refus du titre vide dans le formulaire.

## Conduite de la recette

- `code/mca/acceptance/ui_bench.sh` — Vérifie la propriété du banc, finalise sa CI et ouvre ou retrouve la PR humaine demandée.
- `code/mca/acceptance/ui_candidate.py` — Prépare le remplacement de l’API Markdown, la double soumission ou le libellé d’une inspection.
- `code/mca/acceptance/ui_driver.js` — Pilote Chromium via Playwright et relève les POST, les lignes du formulaire et la capture PNG.
- `code/mca/acceptance/ui_governance.sh` — Publie et contrôle les PR du contrat et du délai, puis vérifie leur application sur le banc.
- `code/mca/acceptance/ui_quickstart.py` — Coordonne les deux variantes, les actions réellement demandées par appel d’outil au modèle local et la publication vérifiée des rapports et captures dans Forgejo.
- `code/mca/acceptance/ui_timeout.rb` — Modifie uniquement le scalaire YAML du délai et restaure la valeur de référence.

## Console et navigateur

- `code/mca/console/commandes.toml` — Inscrit la commande de démonstration dans le catalogue de la console.
- `code/mca/console/console.py` — Indique comment lancer le scénario d’interface en ligne de commande.
- `code/mca/console/deroule.py` — Transforme les deux rapports Forgejo en liens de résultat et affiche le verdict du Quick Start.
- `code/mca/console/fil.py` — Transporte le contexte du cluster et affiche en terminal la commande de réouverture de chaque rapport.
- `code/mca/console/navigateurs.py` — Ouvre le profil Chromium dédié et résout les noms de service dans le contexte du cluster choisi.
- `code/mca/console/plateforme.py` — Présente dans le préflight les copies locales, la fenêtre et les deux issues que la recette prépare.
- `code/mca/console/scenario.py` — Rend le scénario d’interface sélectionnable dans la liste des recettes.
- `code/mca/console/scenarios/quick_start_ui.toml` — Décrit l’objectif, le déroulement et le verdict attendus de la démonstration.
- `code/mca/console/ui/ecrans.py` — Présente le scénario et ouvre le rapport sélectionné sur le Forgejo de la démonstration.

## Contrôleur, workers et images

- `code/mca/workers/mca_ui_test.py` — Démarre le candidat sur loopback, attend sa santé, lance Playwright et arrête les processus.
- `code/mca/workers/mca_worker_common.py` — Explique au modèle comment rejouer les tests, préserver les dépendances et terminer lorsque la correction exige un fichier interdit.
- `code/mca/workers/run_repair.py` — Exige les tests applicatifs et le rejeu UI avant la remise d’un correctif et distingue les pannes techniques.
- `code/mca/workers/run_ui_agent.py` — Extrait le rapport du message assistant ou de l’action finale en préservant le texte JSON.
- `code/mca_controller.py` — Affecte le worker navigateur, lie les preuves au Job et au SHA et pilote la dérogation après trois retours sans correctif.
- `code/mca_core.py` — Valide les configurations UI et génère les étapes de pipeline selon les contrôles activés.
- `code/demo-app/index.js` — Permet au Quick Start de démarrer l’application sur loopback.
- `code/demo-app/tests-ui/tasks.spec.js` — Compte les tâches par titre exact et revérifie l’unicité après une nouvelle lecture de la liste.
- `code/images/Dockerfile.ui-runner` — Installe les outils nécessaires aux workers d’inspection et de réparation avec le lanceur Playwright.
- `code/images/locks/ui-runner.pip.txt` — Verrouille les versions Python de l’image partagée par l’inspection et la réparation.

## Contrôles automatisés

- `code/tests/test_mca_controller.py` — Couvre les dérogations, relances, rapports obsolètes, captures reçues et promotions selon le contrat.
- `code/tests/test_mca_core.py` — Vérifie la sélection des étapes pour les contrats sans UI, Playwright seul ou inspection IA.
- `code/tests/test_console_catalogue.py` — Vérifie que le catalogue expose la nouvelle recette et que son index reste cohérent.
- `code/tests/test_console_deroule.py` — Vérifie que les deux liens Forgejo subsistent dans le fil après la commande.
- `code/tests/test_console_scenario.py` — Vérifie l’enregistrement du scénario et la cohérence de sa définition.
- `code/tests/test_console_ui.py` — Vérifie que le clic ou le numéro du rapport utilise le bon contexte de cluster.
- `code/tests/test_day0_generation.sh` — Vérifie le YAML de publication des images et la prise en charge des anciens caches.
- `code/tests/test_demo_ui.py` — Vérifie le pipeline à quatorze étapes, les permissions de chemin et les modifications et PR des scénarios.
- `code/tests/test_download_script_helpers.sh` — Vérifie la construction du navigateur par défaut et les modes explicites du cache.
- `code/tests/test_governance.sh` — Vérifie le contrat utilisé par la remise à zéro de demo-app.
- `code/tests/test_repair_prompt.py` — Vérifie les consignes de rejeu, les chemins autorisés et la conclusion en cas de réparation impossible.
- `code/tests/test_run_repair.py` — Vérifie le rejet d’un correctif encore rouge en UI et le traitement des pannes de navigateur.
- `code/tests/test_run_ui_agent.py` — Vérifie la restitution fidèle des guillemets et retours à la ligne du rapport assistant.
- `code/tests/test_ui_bench.py` — Vérifie l’identité de l’installation, le refus d’un dossier étranger et les modes activation et contrôle.
- `code/tests/test_ui_governance.py` — Exerce les PR du banc, leur contrôle par SHA, les conflits et les reprises.
- `code/tests/test_ui_quickstart.py` — Vérifie le pilotage, les comptages, la relecture du PNG, la fermeture, le lien lié au cluster et le protocole d’appels d’outil oMLX.

## Contrat et documentation

- `config/projects.yaml` — Montre comment activer les contrôles d’interface par PR GitOps en conservant le comportement initial de demo-app.
- `docs/architecture/controller.md` — Décrit les Jobs UI, leurs preuves et la décision du contrôleur après réparation.
- `docs/manuals/administrator/business-rules.md` — Précise les règles d’activation, de dérogation et de conservation des preuves Forgejo.
- `docs/manuals/administrator/installation.md` — Actualise le contenu du cache hors ligne avec le navigateur préparé par défaut.
- `docs/manuals/administrator/quick-start.md` — Signale la préparation du navigateur lors de l’installation rapide.
- `docs/manuals/commands/all-commands.md` — Référence la démonstration, la réouverture d’une issue et les commandes réservées au banc.
- `docs/manuals/developer/ai-repair.md` — Décrit comment le worker termine une réparation impossible dans son périmètre.
- `docs/manuals/developer/pull-request-lifecycle.md` — Actualise le cycle de PR avec les contrôles UI et les décisions de réparation et de dérogation.
- `docs/manuals/developer/what-mca-does.md` — Explique comment le contrat active les tests navigateur et l’inspection visuelle.
- `docs/testing/acceptance/user-acceptance-plan.md` — Donne les commandes, l’ordre des scénarios et les preuves attendues des démonstrations.
- `docs/testing/strategy.md` — Décrit le rejeu du candidat sur loopback et le contrôle de l’arrêt du serveur.
- `docs/vision.md` — Présente l’activation par projet depuis la gouvernance GitOps et le rôle du navigateur.
