---
title: "Contexte kubectl courant orphelin : après le Day-0, current-context du kubeconfig pointe sur kiac-mca-cluster, contexte supprimé (renommé mca-cluster-context) → tout kubectl sans --context échoue (« context was not found for specified context »"
labels: [bug]
---
## Contexte
Reprise de F32.

Tâche de l'ancien suivi, faite avant la mise en place des issues ; son état et ses preuves se lisent dans `legacy/MCA_review.md` (§0.4, ligne de cette tâche ; détail au §8 ter pour les constats de l'audit du 13/10).

## Attendu
- [x] Contexte kubectl courant orphelin : après le Day-0, current-context du kubeconfig pointe sur kiac-mca-cluster, contexte supprimé (renommé mca-cluster-context) → tout kubectl sans --context échoue (« context was not found for specified context »
