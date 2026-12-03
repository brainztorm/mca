---
title: "Après le rejet d'un diff obsolète, la tâche repassait à obsolete en écrasant la réparation « en file » du commit plus récent : la PR restait figée (pipeline en échec, stop-updating, ni commentaire ni escalade ni réparation)"
labels: [bug]
---
## Contexte
Reprise de F30.

Tâche de l'ancien suivi, faite avant la mise en place des issues ; son état et ses preuves se lisent dans `legacy/MCA_review.md` (§0.4, ligne de cette tâche ; détail au §8 ter pour les constats de l'audit du 13/10).

## Attendu
- [x] Après le rejet d'un diff obsolète, la tâche repassait à obsolete en écrasant la réparation « en file » du commit plus récent : la PR restait figée (pipeline en échec, stop-updating, ni commentaire ni escalade ni réparation)
