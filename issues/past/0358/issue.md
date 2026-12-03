---
title: Le contrôle des modules Python oubliés cherche les tests au mauvais endroit
labels: [bug]
---
## Contexte
Lors de la recherche de tests qui protégeraient les futures évolutions de la plateforme, le contrôle `test_chaque_module_de_tests_python_est_dans_la_liste_de_check_all` de `code/tests/test_lancer_controles.py` a été relu. Il définit `RACINE` comme la racine du dépôt, puis utilise `os.listdir(RACINE)` pour trouver les fichiers `test_*.py`. Les tests vivent dans `code/tests/` : l'ensemble comparé est donc vide dans l'arborescence actuelle, et l'assertion peut réussir malgré l'oubli d'un module dans `MODULES_PYTHON` de `bin/check_all.sh`.

Le défaut est constaté par lecture sur la branche terminée d'MCA-273 et sur la branche publiée d'MCA-354. Il ne prouve pas qu'un module manque actuellement au contrôle complet ; il montre que le garde-fou ne détecte pas cet oubli futur. MCA-287 concerne le contrôle analogue pour les scripts shell ; ce constat concerne les modules Python et reste distinct.

La correction cherche les vrais fichiers de `code/tests/`, refuse l'inventaire vide et ne dispense le module d'écran qu'avec sa déclaration séparée. Les tests de fixtures, la preuve de sensibilité à l'ancienne méthode, le contrôle complet vert et la revue indépendante sont consignés dans `validation.md` et dans le fil.

## Attendu
- [x] Le contrôle recherche les modules dans leur emplacement réel, `code/tests/`, et vérifie leur prise en compte par le contrôle complet, avec les exceptions explicites justifiées
- [x] Une preuve dans un dépôt jetable montre qu'un module oublié fait échouer le garde-fou, puis que son inscription rétablit le succès
- [x] Le cas normal et le traitement particulier des tests d'écran sont couverts sans modification de la plateforme ni de l'état réel
- [x] `bin/check_all.sh` vert pour la correction ; suivi et documentation concernés à jour
