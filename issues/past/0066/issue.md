---
title: "Copies « tar -cf - … | tar -xf - » dans les deux scripts : échec aléatoire tar: Write error (course EPIPE sous pipefail) — c'était la vraie cause des arrêts attribués au disque plein"
labels: [bug]
---
## Contexte
Reprise de F24.

Tâche de l'ancien suivi, faite avant la mise en place des issues ; son état et ses preuves se lisent dans `legacy/MCA_review.md` (§0.4, ligne de cette tâche ; détail au §8 ter pour les constats de l'audit du 13/10).

## Attendu
- [x] Copies « tar -cf - … | tar -xf - » dans les deux scripts : échec aléatoire tar: Write error (course EPIPE sous pipefail) — c'était la vraie cause des arrêts attribués au disque plein
