# Plan de réalisation d'MCA-288

Ce plan ordonne la conception retenue dans `design.md` et sa vérification ; `supervision.md` transmet les lots.

## Accord et limites

L'utilisateur autorise les quatre tickets nommés de bout en bout, avec conception, planification, exécution, orchestration mesurée et sans questions pendant son absence. Son accord exact est au fil. Les corrections nécessaires dans ce périmètre sont décidées par la supervision ; aucune fusion, installation, action de cluster ou lecture de secret n'est autorisée. Branche indépendante `mca-288-tests-yaml`, issue séparée. Les plans sont présentés en cours de travail, leur exécution est déjà demandée dans cette session.

## L1 — Réalisation et preuves

1. Créer le module et, si utile, son soutien de suite interne. Construire l'état jetable et charger les vraies dépendances en empêchant tout accès réseau ou cluster.
2. Ajouter les cas de `design.md` dans le contrat mono-image existant (champs étrangers hors `images` préservés, copie non mutante), lancer la suite interne et le relais hôte. Prouver le refus explicite d'un runtime indisponible sans lancer de téléchargement, le choix local unique `src-*`, le choix explicite et le refus d’une ambiguïté ou référence absente. Lire la version PyYAML attendue dans le verrou source, et prouver le refus d’un décalage.
3. Inscrire le module dans `MODULES_PYTHON` et documenter la couverture, ses prérequis et ses limites. Aucune modification des tests historiques.
4. Prouver les deux mutations et le témoin intact dans des copies jetables ; consigner les commandes reproductibles dans `validation.md`.
5. Vérification ciblée du nouveau module puis contrôle complet, ressources bornées, état jetable et journal unique ; aucune assertion neutralisée. Commit et push après verdict vert.

Fichiers prévus : `code/tests/test_gitops_yaml.py`, soutien éventuel dans `code/tests/`, `bin/check_all.sh` (une inscription), `docs/testing/strategy.md`, `docs/manuals/commands/all-commands.md` (variable de contrôle), `docs/architecture/inventory.md` si nouveau fichier de soutien, documents et fil de l’issue.

## L2 — Revue et clôture

Le superviseur relit les commits publiés dans son propre clone et rejoue les preuves pertinentes. Toute correction nécessaire retourne à l'exécuteur, sans question utilisateur pour les choix routiniers. Après validation : critères cochés, étiquette retirée, fil de supervision publié ; déplacement au passé dans un commit qui ne fait que déplacer, puis push. Aucune fusion.

## Vérifications

```bash
PYTHONPATH=code/tests python3 -m unittest -v test_gitops_yaml
```

La carte hôte ne relève pas les fonctions traversées dans le conteneur ; ne pas lancer un deuxième complet par `--cible` dans un clone sans carte. Attendu : code 0, cas du design réellement exercés, aucun saut remplaçant la preuve. Les mutations attendent un échec pertinent ; le témoin intact doit réussir.

```bash
L=$(mktemp /tmp/mca288-check.XXXXXX)
env -u MCA_ETAT_FICHIER PATH="$PWD/.local/venv-console/bin:/opt/homebrew/bin:$PATH" MCA_CHECK_PROCESSUS=4 bin/check_all.sh > "$L" 2>&1
R=$?
echo "EXIT=$R"
rg 'ÉCHEC|VERTS|EN ÉCHEC|^Ran |^OK' "$L"
```

Attendu : `EXIT=0`, dernière ligne `TOUS LES CONTRÔLES SONT VERTS`. Le verrou normal est conservé. Les tests d'écran utilisent la copie de l'environnement déjà présent, sans installation. Les permissions nécessaires au même test hors cluster se traitent par l'outil, sans supprimer une assertion.

Précision de banc : le clone lui-même est jetable et chaque suite isole son état. Ne pas imposer un `MCA_ETAT_FICHIER` global : le test des destructions copie le projet dans sa propre fixture et vérifie son état local. Le lanceur surveille en plus que son état de plateforme reste inchangé. Le `PATH` explicite conserve Python 3.15, nécessaire à `sys.monitoring`, même lors d’une exécution avec permissions adaptées.
