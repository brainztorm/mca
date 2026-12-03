---
title: "deployment_state juge la production pendant une mise à jour progressive : l'ancien pod (autre digest) est pris pour une erreur « mismatch » → la 2ᵉ promotion est déclarée en échec en 11 s, rollback inutile et projet halted"
labels: [bug]
---
## Contexte
Reprise de F27.

Tâche de l'ancien suivi, faite avant la mise en place des issues ; son état et ses preuves se lisent dans `legacy/MCA_review.md` (§0.4, ligne de cette tâche ; détail au §8 ter pour les constats de l'audit du 13/10).

## Attendu
- [x] deployment_state juge la production pendant une mise à jour progressive : l'ancien pod (autre digest) est pris pour une erreur « mismatch » → la 2ᵉ promotion est déclarée en échec en 11 s, rollback inutile et projet halted
