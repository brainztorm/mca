# Conception du contrôle des modules Python

Ce document définit une correction locale et la preuve que le garde-fou détecte effectivement un oubli.

## Comportement retenu

Le garde-fou existant reste dans `CheckAllTests`. Il recherche les fichiers ordinaires `test_*.py` dans `code/tests/`, refuse un inventaire vide, puis vérifie leur inscription dans `MODULES_PYTHON`. Son message d'échec identifie les modules manquants et la liste à compléter.

L'unique traitement séparé est `test_console_ui`, déjà prévu par le lanceur : il n'est dispensé de `MODULES_PYTHON` que si le lanceur déclare réellement ce module comme contrôle `--ecran`. Les autres modules, même nommés `test_console_ui_extra`, restent ordinaires. L'absence de l'environnement Textual continue d'être gérée par le lanceur existant ; ce ticket ne change pas sa politique d'exécution.

Cette correction ne crée ni nouvel outil, ni nouvelle liste d'exceptions, ni nouveau fichier de configuration. L'extraction reste adaptée aux déclarations explicites de `bin/check_all.sh` ; toute forme de déclaration non reconnue doit faire échouer le contrôle plutôt que dispenser silencieusement un module.

## Preuves dans un dépôt jetable

Une classe `PythonModuleInventoryTests` prépare sous `/tmp` une arborescence avec `bin/check_all.sh` et `code/tests/`. Elle appelle la vraie méthode du garde-fou, avec sa racine temporairement remplacée et restaurée après chaque test. Elle ne recopie pas le calcul des modules manquants.

| Situation | Résultat exigé |
|---|---|
| Un module ordinaire présent et déclaré | Succès |
| Un module ordinaire présent mais absent de la liste | Échec qui nomme le module |
| Le module oublié est ajouté à la liste | Succès, sans déplacer le fichier |
| Des fichiers non tests et un répertoire nommé comme un test | Ils ne créent pas de faux module |
| Inventaire réel vide ou dossier de tests absent | Échec explicite, jamais succès par ensemble vide |
| Module d'écran présent et déclaré avec `--ecran` | Succès avec la seule exception existante |
| Module d'écran présent mais déclaration séparée absente | Échec |
| Autre module au nom proche de celui d'écran, non inscrit | Échec |

La régression est prouvée avec l'ancienne méthode : le scénario « module oublié » doit échouer comme test, parce que l'ancien garde-fou ne lève aucune assertion. Après correction, tous ces tests réussissent. Une variante jetable qui réintroduit la recherche à la racine doit être détectée de nouveau.

## Documentation et limites

`docs/testing/strategy.md` expliquera l'emplacement vérifié, l'inscription attendue et le cas des tests d'écran. Les commandes et le comportement produit restent identiques ; aucune modification des règles générales ni des documents lus par le code n'est nécessaire. Le changement reste compatible avec les ajouts de modules des autres branches : chacun doit être inscrit comme auparavant.
