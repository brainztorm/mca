# Recherche sur la vérification de mise en production

Ce document décrit les lacunes de tests établies dans le contrôleur et les frontières d'MCA-253.

## État lu

- Base de travail : `origin/main`, commit `71d955e`, branche propre `mca-253-tests-production`.
- `git fetch --all` a été exécuté ; aucune branche distante antérieure d'MCA-253 n'existait.
- Le constat d'MCA-241, `report.md`, ligne « Tests / 12 », cite précisément `wait_production` et propose des doubles d'Argo CD, du déploiement et du smoke test.
- `code/tests/test_mca_controller.py` conserve les vraies fonctions de contrôle des pods sous `REAL_DEPLOYMENT_STATE`, mais affecte fréquemment à `C.wait_production` une réponse constante. Aucune invocation directe de la vraie attente n'a été trouvée.
- Les tests réels de `deployment_state` couvrent déjà l'ancien pod pendant le déploiement progressif, la convergence, le nouveau pod qui plante et les redémarrages des anciens pods. `revision_reached` et `readiness_timeout` ont également leurs tests. Une revue exhaustive de toute la couverture du contrôleur n'est pas revendiquée.

## Chaîne à exercer

`wait_production` calcule son échéance, demande un rafraîchissement d'Argo CD, appelle `app_synced_at`, puis contrôle les pods avec le digest attendu et `rolling=True`. Le smoke test ne part que si les pods sont prêts. Seul HTTP 200 donne le succès. Les erreurs HTTP et les réponses non 200 sont réessayées jusqu'à l'échéance ; un crash ou un mauvais digest retourne immédiatement l'échec. `finish_promotion` inscrit ensuite le succès ou appelle `rollback`.

`app_synced_at` exige l'application, l'état `Synced`, la bonne révision ou un descendant et la santé `Healthy`. La fonction reste réelle dans les nouveaux tests ; seuls les objets renvoyés par Argo CD et la comparaison Git distante sont simulés.

## Isolation et intégration

Le module historique remplace déjà FastAPI, requests, Kubernetes et YAML, puis importe le contrôleur. Il peut charger son contrat livré hors cluster. Conserver ce dispositif évite d'ajouter un nouveau lanceur, un nouveau module déclaré dans `check_all.sh` ou une dépendance. Il faut cependant capturer la vraie attente au premier import, car d'autres classes remplacent ensuite la référence du contrôleur. Chaque changement de référence de la nouvelle classe doit être restauré par nettoyage automatique, y compris en cas d'assertion échouée.

MCA-354 ajoute des tests de démarrage et d'images dans ce même module, à d'autres emplacements. La nouvelle classe d'MCA-253 sera placée près des tests de déploiement. Aucun remaniement général du fichier ni du contrôleur n'est prévu. Une fusion ultérieure reste à vérifier et n'est pas autorisée ici.

## Vérifications de cette recherche

Lecture des sources et recherche textuelle uniquement. Aucun test de code, aucun appel à un service et aucune mutation de plateforme. Le comportement décrit reste à prouver par la phase d'exécution ; ce document ne présente pas une couverture mesurée comme acquise.
