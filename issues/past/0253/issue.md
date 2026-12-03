---
title: Des fonctions décisives du contrôleur, dont wait_production, ne sont jamais exécutées par un test
labels: [bug]
---
## Contexte
Partie de : MCA-241.

Des fonctions décisives du contrôleur ne sont jamais exécutées par un test, dont `wait_production`, qui décide du retour arrière (les tests la remplacent toujours par une doublure)

Où (relevé du point d'étape) : `mca_controller.py:3425-3450`.

Correction proposée par le rapport : Tests de `wait_production` avec doublures d'Argo CD, du déploiement et du smoke test.

Le périmètre retenu teste la vraie fonction `wait_production`, les critères réels d'Argo CD et son raccordement à `finish_promotion`, avec une horloge simulée et sans cluster. Les fonctions `deployment_state`, `revision_reached` et `readiness_timeout` disposent déjà de tests et ne font pas l'objet d'une refonte. Les cas, les limites et la preuve de sensibilité sont décrits dans `design.md` ; l'exécution est bornée par `plan.md` et `supervision.md`.

## Attendu
- [x] La vraie attente de production est exercée sur succès, attente puis convergence, défaut Argo CD, crash, mauvais digest, panne HTTP et expiration du délai
- [x] Le raccordement à `finish_promotion` prouve le succès et l'appel au retour arrière à partir du vrai verdict d'attente
- [x] Des régressions représentatives injectées uniquement dans des copies jetables font échouer les nouveaux tests ; le défaut de couverture initial est démontré
- [x] `bin/check_all.sh` vert
