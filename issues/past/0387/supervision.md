Découpage de supervision d’MCA-387, renvoyant au détail technique de `plan.md` : ordre des lots, contrôles attendus et règles de suivi.

## Avant de commencer
- Accord explicite de l’utilisateur donné le 22/11/2026 pour l’ouverture d’MCA-387 et l’exécution des lots 1 à 5 sur la branche `mca-387-accelerer-check-all`.
- Exécution réalisée au premier plan (sans sous-agent ni workflow, conformément à `AGENTS.md` règle n° 2).
- Aucune fusion dans `main` avant un nouvel accord explicite de l’utilisateur.

## Tableau des lots

| Lot | Objet (`plan.md`) | Gestes utilisateur | Contrôle de sortie |
|---|---|---|---|
| Lot 1 | `test_governance_verify.sh` (`plan.md` §2 Lot 1) | Aucun | `code/tests/test_governance_verify.sh` + `shellcheck`, commit + push |
| Lot 2 | `test_plateforme.sh` (`plan.md` §2 Lot 2) | Aucun | `code/tests/test_plateforme.sh < /dev/null` + `shellcheck`, commit + push |
| Lot 3 | `test_setup.sh` (`plan.md` §2 Lot 3) | Aucun | `code/tests/test_setup.sh` + `shellcheck`, commit + push |
| Lot 4 | `test_gitops_prepare.sh` (`plan.md` §2 Lot 4) | Aucun | `code/tests/test_gitops_prepare.sh` + `shellcheck`, commit + push |
| Lot 5 | `bin/check_all.sh` complet + preuve combinée MCA-384 (`plan.md` §2 Lot 5) | Aucun | `bin/check_all.sh` vert + compte rendu avant fusion |

## Fin
- Mettre à jour `issues/present/0387/comments.md` avec toutes les durées mesurées (avant / après) et les commits poussés.
- Ne pas déplacer `0387` dans `past/` ni fusionner tant que l’utilisateur n’a pas validé la fusion de `mca-387-accelerer-check-all` et `origin/mca-384-sonarqube-day0`.
