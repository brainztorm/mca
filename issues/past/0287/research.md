# Recherche sur les scripts oubliés

Cette recherche situe le contrôle manquant d'MCA-287 et le sépare de l'inventaire Python.

`bin/check_all.sh` déclare explicitement `SCRIPTS` pour `bash -n` et `shellcheck`, puis les contrôles shell exécutés. Aucun garde-fou analogue à l'inventaire Python ne vérifie que les nouveaux scripts vivants suivis par Git figurent dans cette liste. Le fichier `code/images/mca-browser-install.sh` existe hors de la liste courante : son rôle et sa syntaxe doivent être contrôlés avant de déterminer son inscription, sans exemption implicite. Les archives sous `legacy/` ne sont pas à exécuter.

MCA-358 corrige séparément le garde-fou Python dans `test_lancer_controles.py`. MCA-287 gardera un module distinct pour éviter de modifier les mêmes assertions. Le contrôle doit porter sur les scripts suivis ou ajoutés à l'index, sans inclure les fichiers temporaires ou ignorés des fixtures.
