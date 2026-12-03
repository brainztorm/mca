# Plan des tests de mise en production

Ce plan ordonne la livraison d'MCA-253 ; `design.md` fixe les cas et `supervision.md` précise la transmission et les vérifications.

## Accord et périmètre

L'utilisateur a demandé les quatre tickets MCA-253, MCA-288, MCA-358 et MCA-287 de bout en bout, conception puis implémentation, avec orchestration modérée, branches distinctes et sans questions pendant son absence. Son accord est cité dans le fil. Le superviseur valide les documents avant le lot d'exécution ; aucune fusion ni installation n'est incluse.

MCA-253 reste indépendant : aucun changement de code produit, de manifeste, de lanceur de contrôles ou d'environnement de la plateforme. Dossier d'exécution exclusif : `/tmp/mca-tests-night.fB3EXH/mca-253`, branche `mca-253-tests-production`.

## Lot L1 — Preuves de décision et de sensibilité

1. Capturer la vraie `wait_production` lors de l'import du contrôleur et ajouter la classe de tests définie dans `design.md`.
2. Écrire les cas de la matrice avec horloge simulée, doubles stricts aux frontières et restauration automatique des références. Ajouter les deux cas de raccordement à `finish_promotion`.
3. Exécuter la classe seule puis tout le module pour vérifier son indépendance vis-à-vis des autres tests ; lancer le contrôle ciblé selon les règles du projet.
4. Rejouer les mutants dans des dossiers jetables, ainsi que la version historique des tests sur au moins un mutant. Consigner commandes, codes et assertions dans `validation.md`.
5. Ajouter un paragraphe précis à `docs/testing/strategy.md` sur cette couverture et ses limites ; mettre à jour le fil. L'inventaire ne reçoit pas de nouvel élément, le comportement produit ne change pas.
6. Lancer le contrôle complet avec quatre processus au plus, journal unique, Python de l'environnement de test existant et états jetables propres aux tests. Ne pas imposer `MCA_ETAT_FICHIER` globalement : les suites qui copient le dépôt définissent leur propre emplacement, et le lanceur contrôle l'état du clone jetable. Vérifier le verdict complet, les totaux et les tests éventuellement sautés, sans convertir un saut en réussite.
7. Commit du résultat testé et de sa documentation, push immédiat ; transmettre la tête de branche et les preuves au superviseur.

Fichiers prévus : `code/tests/test_mca_controller.py`, `docs/testing/strategy.md`, `issue.md`, `comments.md`, `validation.md`. Les documents de conception sont ajustés uniquement pour refléter une précision de mise en œuvre nécessaire, explicitée dans le fil.

## Lot L2 — Revue et clôture

Le superviseur lit le diff publié dans son propre clone, vérifie l'isolation et rejoue la classe ciblée ainsi que les preuves utiles. Une correction de livraison reste dans le périmètre autorisé et repasse par L1. Une fois les critères vérifiés, cocher les cases, retirer `in progress`, noter les preuves ; déplacer ensuite le dossier au passé dans un commit distinct qui ne fait que déplacer. Chaque commit est poussé. La fusion attend l'utilisateur.

## Vérifications d'exécution

```bash
PYTHONPATH=code/tests python3 -m unittest -v test_mca_controller.ProductionReadinessTests
PYTHONPATH=code/tests python3 -m unittest test_mca_controller
bin/check_all.sh --cible
```

Attendu : code 0 et `OK` pour les deux commandes Python. Les mutations attendent un code non nul avec des échecs d'assertion identifiés ; un incident d'import ou de permission n'est pas une preuve de sensibilité.

```bash
L=$(mktemp /tmp/mca253-check.XXXXXX)
env -u MCA_ETAT_FICHIER PATH="$PWD/.local/venv-console/bin:/opt/homebrew/bin:$PATH" MCA_CHECK_PROCESSUS=4 bin/check_all.sh > "$L" 2>&1
R=$?
echo "EXIT=$R"
rg 'ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran |^OK' "$L"
```

Attendu : `EXIT=0`, dernière ligne `TOUS LES CONTRÔLES SONT VERTS`. L'environnement de console déjà copié permet de jouer aussi les tests d'écran et fournit un Python doté de `sys.monitoring` ; le `PATH` explicite évite de sélectionner le Python système 3.9 lors d'une exécution avec permissions adaptées. Le verrou normal du contrôle complet est conservé pour respecter les autres travaux du Mac. Aucun cache d'images n'est créé ou modifié pour ce lot de tests.
