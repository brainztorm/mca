---
title: Accélérer bin/check_all.sh en éliminant les blocages et scans répétés des tests shell
labels: [enhancement]
---
## Contexte
Sur un Mac Studio 32 cœurs (Apple M3 Ultra), `bin/check_all.sh` dépasse 10 minutes à cause de quatre scripts shell monolithiques qui monopolisent la durée totale : un blocage mort de 60 s et 155 cas de diagnostic séquentiels dans `code/tests/test_plateforme.sh` (> 600 s), une douzaine de `git clone http://10.0.0.1/...` réels en timeout de 30 s dans `code/tests/test_governance_verify.sh` (~384 s), et des centaines de copies de faux binaires exécutables scannés ~150 à 204 ms pièce par macOS `syspolicyd` dans `code/tests/test_setup.sh` (~320 s) et `code/tests/test_gitops_prepare.sh` (~269 s).

L’objectif est de ramener `bin/check_all.sh` autour de 1 à 2 minutes sans réduire la couverture ni modifier les réglages macOS (Option A retenue par l’utilisateur le 22/11/2026).

## Attendu
- [x] `code/tests/test_governance_verify.sh` double `governance_diff_run` dans `switch_essai` (zéro `git clone` réseau réel) et passe nettement sous la minute.
- [x] `code/tests/test_plateforme.sh` supprime le blocage mort de 60 s sur `jeton sans MCA_GUIDE_JETON` et parallélise les 155 cas `PYDIAG` avec des dossiers d’état isolés et les mêmes assertions.
- [x] `code/tests/test_setup.sh` réutilise ses faux binaires par liens symboliques (même inode) pour supprimer les scans `syspolicyd` répétés.
- [x] `code/tests/test_gitops_prepare.sh` évite la réécriture répétée des wrappers exécutables à chaque appel de `services_fixture`.
- [x] `bin/check_all.sh` complet termine largement sous le plafond de 600 s et passe 100 % au vert en combinaison avec MCA-384 (`4abea3ef`).
