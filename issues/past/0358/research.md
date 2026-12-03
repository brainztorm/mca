# Recherche sur le contrôle des modules Python

Ce document situe la cause du faux succès du garde-fou et les limites de cette recherche.

## État observé

- `code/tests/test_lancer_controles.py` définit `RACINE` par trois parents depuis son propre fichier : c'est la racine du dépôt.
- `CheckAllTests.test_chaque_module_de_tests_python_est_dans_la_liste_de_check_all` lit correctement `bin/check_all.sh`, extrait `MODULES_PYTHON`, puis cherche les fichiers `test_*.py` avec `os.listdir(RACINE)`.
- Les modules du dépôt sont dans `code/tests/`. Aucun module de test n'est attendu à la racine depuis la réorganisation d'MCA-308.
- L'expression `sur_disque - listes - {"test_console_ui"}` peut donc être vide quel que soit le contenu de la liste du lanceur. Le contrôle actuel ne protège pas les ajouts futurs.
- `test_console_ui` est traité séparément par une déclaration `CONTROLES+=(--ecran ...)` dans `bin/check_all.sh` et dépend de l'environnement Textual. Cette différence est justifiée ; une dispense inconditionnelle masquerait toutefois la disparition de sa déclaration.
- La documentation mentionne déjà l'obligation d'inscrire les modules : `.claude/rules/checks-and-tests.md`, `docs/manuals/commands/all-commands.md`. La stratégie décrit le contrôle complet sans détailler cette protection.

## Périmètre

Le défaut est dans le contrôle de l'inventaire Python, pas dans le calcul de la carte des tests ni dans l'ordonnanceur. MCA-287 traite séparément l'inventaire shell. MCA-253 et MCA-288 renforcent les tests du contrôleur. Aucun de ces autres travaux n'est inclus ici.

Les constats ci-dessus sont issus de lectures. Aucun test de code ni commande de plateforme n'a été exécuté pendant cette préparation documentaire. La preuve de régression appartiendra au lot d'implémentation.
