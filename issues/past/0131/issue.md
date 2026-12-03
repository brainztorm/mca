---
title: Des journaux d'étape absents (null) chez Woodpecker faisaient planter le traitement d'un échec, la PR restait « en validation » sans réparation
labels: [bug]
---
## Contexte
Reprise de T31 et DR-10.

Travail fait avant la mise en place des issues. Son histoire (fiche, journal, preuves) se lit dans `legacy/PLAN_AND_REVIEW.md` (§6 pour la fiche, §8.2 pour le journal) ; le défaut de recette est décrit dans le registre des défauts de la recette de l'agent (MCA-121, `results.md`).

## Attendu
- [x] Des journaux d'étape absents (null) chez Woodpecker faisaient planter le traitement d'un échec, la PR restait « en validation » sans réparation
