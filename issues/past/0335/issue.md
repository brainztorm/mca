---
title: Deux décisions contraires sur l'effacement complet de la plateforme, cache d'images compris
labels: []
---
## Contexte
Partie de : MCA-313.

Deux décisions de l'utilisateur se contredisent sur la commande qui efface tout, cache d'images compris (`bin/reset_mca.sh all`) : MCA-313 l'a retirée, alors qu'MCA-149 attend encore qu'elle soit jouée en réel. Les deux ne peuvent pas être vraies une fois la branche d'MCA-313 fusionnée dans `main`. L'étude est dans `design.md`.

## Attendu
- [x] Question de `design.md` tranchée par l'utilisateur, réponse citée dans le fil : option 2 (décision 9.2), sans preuve réelle pour l'instant
- [x] MCA-149 et MCA-313 disent la même chose de l'effacement complet, dans la fiche et le fil d'MCA-149
