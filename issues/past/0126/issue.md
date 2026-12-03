---
title: Après un Job de réparation perdu, la relance perdait le contexte d'échec et une PR de sécurité était escaladée au lieu d'être déployée en mode dégradé
labels: [bug, security]
---
## Contexte
Reprise de T26 et DR-05.

Travail fait avant la mise en place des issues. Son histoire (fiche, journal, preuves) se lit dans `legacy/PLAN_AND_REVIEW.md` (§6 pour la fiche, §8.2 pour le journal) ; le défaut de recette est décrit dans le registre des défauts de la recette de l'agent (MCA-121, `results.md`).

## Attendu
- [x] Après un Job de réparation perdu, la relance perdait le contexte d'échec et une PR de sécurité était escaladée au lieu d'être déployée en mode dégradé
