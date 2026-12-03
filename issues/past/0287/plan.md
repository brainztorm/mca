# Plan de réalisation d'MCA-287

Ce plan ordonne la conception retenue dans `design.md` et sa vérification ; `supervision.md` transmet les lots.

## Accord et limites

L'utilisateur autorise les quatre tickets nommés de bout en bout, avec conception, planification, exécution, orchestration mesurée et sans questions pendant son absence. Son accord exact est au fil. Les corrections nécessaires dans ce périmètre sont décidées par la supervision ; aucune fusion, installation, action de cluster ou lecture de secret n'est autorisée. Branche indépendante `mca-287-tests-shell`, issue séparée. Les plans sont présentés en cours de travail, leur exécution est déjà demandée dans cette session.

## L1 — Réalisation et preuves

1. Implémenter le garde-fou et les fixtures dans `code/tests/test_shell_inventory.py`, sans exécuter un script découvert. Garder l'extraction de `SCRIPTS` simple et stricte, adaptée au format existant.
2. Montrer oubli et correction sur les mini-dépôts, puis vérifier la vraie liste. Traiter les scripts vivants déjà omis par inscription et contrôle statique, sans lancer leurs actions.
3. Inscrire le nouveau module Python dans le lanceur et documenter exactement la garantie fournie.
4. Contrôles ciblés, preuves de sensibilité puis contrôle complet avec environnement de tests isolé et journal unique. Commit du résultat testé et de la documentation, puis push immédiat.

Fichiers prévus : `code/tests/test_shell_inventory.py`, `bin/check_all.sh` (inscriptions), `code/images/mca-browser-install.sh` seulement si une correction minimale de contrôle statique est nécessaire, `docs/testing/strategy.md`, `docs/architecture/inventory.md`, documents et fil de l’issue.

## L2 — Revue et clôture

Le superviseur relit les commits publiés dans son propre clone et rejoue les preuves pertinentes. Toute correction nécessaire retourne à l'exécuteur, sans question utilisateur pour les choix routiniers. Après validation : critères cochés, étiquette retirée, fil de supervision publié ; déplacement au passé dans un commit qui ne fait que déplacer, puis push. Aucune fusion.

## Vérifications

```bash
PYTHONPATH=code/tests python3 -m unittest -v test_shell_inventory
```

Attendu : code 0, cas du design réellement exercés, aucun saut remplaçant la preuve. Les mutations attendent un échec pertinent ; le témoin intact doit réussir.

```bash
L=$(mktemp /tmp/mca287-check.XXXXXX)
env -u MCA_ETAT_FICHIER PATH="$PWD/.local/venv-console/bin:/opt/homebrew/bin:$PATH" MCA_CHECK_PROCESSUS=4 bin/check_all.sh > "$L" 2>&1
R=$?
echo "EXIT=$R"
rg 'ÉCHEC|VERTS|EN ÉCHEC|^Ran |^OK' "$L"
```

Attendu : `EXIT=0`, dernière ligne `TOUS LES CONTRÔLES SONT VERTS`. Le verrou normal est conservé. Les tests d'écran utilisent la copie de l'environnement déjà présent, sans installation. Les permissions nécessaires au même test hors cluster se traitent par l'outil, sans supprimer une assertion.

Précision de banc : le clone lui-même est jetable et chaque suite isole son état. Ne pas imposer un `MCA_ETAT_FICHIER` global : le test des destructions copie le projet dans sa propre fixture et vérifie son état local. Le lanceur surveille en plus que son état de plateforme reste inchangé. Le `PATH` explicite conserve Python 3.15, nécessaire à `sys.monitoring`, même lors d’une exécution avec permissions adaptées.
