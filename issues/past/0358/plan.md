# Plan d'implémentation du garde-fou Python

Ce plan ordonne la correction d'MCA-358 et les vérifications qui permettent de la clôturer ; `supervision.md` précise la transmission et la revue.

## Accord et portée

L'utilisateur a demandé la réalisation complète d'MCA-253, MCA-288, MCA-358 et MCA-287, avec conception, planification, orchestration mesurée et branches séparées, sans questions pendant son absence. Son accord exact est conservé dans `comments.md`. MCA-358 est autonome sur `mca-358-tests-python-oublies` ; aucun changement d'un autre ticket ni aucune fusion n'est compris.

## L01 — Correction et preuve du garde-fou

1. Relire les constats et la conception ; vérifier l'état propre et le dernier commit publié.
2. Ajouter dans `code/tests/test_lancer_controles.py` la classe de preuve `PythonModuleInventoryTests`, dont les scénarios appellent la vraie méthode existante avec une racine temporaire. Faire constater l'échec du cas de module oublié sur le garde-fou actuel, sans modifier de code de plateforme.
3. Corriger la méthode existante selon `design.md` : vrais fichiers sous `code/tests/`, inventaire non vide, inscription des modules ordinaires, déclaration séparée explicite de `test_console_ui`.
4. Jouer les tests spécifiques, puis le module entier ; prouver que le retour de l'ancienne recherche dans une copie jetable est détecté. Le clone de travail conserve la correction.
5. Mettre à jour `docs/testing/strategy.md` et écrire les résultats exacts dans le fil. Aucun autre document n'annonce un nouveau comportement ou une nouvelle commande.
6. Jouer le contrôle ciblé prescrit pendant l'implémentation, puis le contrôle complet avant le commit, avec journal unique et au plus quatre processus. Utiliser le Python 3.15 du venv déjà fourni en tête du `PATH`, puis `/opt/homebrew/bin`. Retirer `MCA_ETAT_FICHIER` global : chaque fixture gère son état jetable, notamment les scripts copiés par le test des confirmations ; le lanceur surveille en plus l'état de son propre clone. Cette précision d'environnement est validée par le superviseur et détaillée dans `validation.md`.
7. Relire le diff ; ne commiter le code et sa documentation qu'après le verdict complet vert, puis pousser immédiatement. Donner le commit au superviseur pour une vérification indépendante.

## Fichiers

| Fichier | Modification prévue |
|---|---|
| `code/tests/test_lancer_controles.py` | Corriger l'inventaire et éprouver la vraie assertion dans les fixtures |
| `docs/testing/strategy.md` | Décrire le contrôle des nouveaux modules et le cas d'écran |
| Fichiers de l'issue | Accord, recherche, conception, plan, supervision et preuves |

`bin/check_all.sh`, les outils de contrôle et les scripts de plateforme restent hors modification : l'inscription des modules existants y est déjà explicite. Si la vraie vérification révèle un module déjà oublié, le fait est signalé au superviseur pour une correction bornée dans ce même objectif.

## L02 — Supervision et clôture documentaire

Le superviseur relit le commit publié et rejoue les preuves dans son propre clone. Toute correction nécessaire dans ce périmètre est confiée à l'exécuteur ; aucune question utilisateur n'est requise pour les choix routiniers déjà autorisés. Un écart de périmètre ou une opération interdite reste exclu.

Après validation : cocher les quatre attendus, retirer `in progress`, consigner les preuves et pousser le commit documentaire. Déplacer ensuite l'issue dans `past/` dans un commit qui ne fait que ce déplacement, puis pousser. La branche reste disponible pour la revue de l'utilisateur et n'est pas fusionnée.
