---
title: Un seul cluster de test sur le Mac Studio, revendiqué par deux dossiers du projet
labels: [duplicate]
---
## Contexte
Partie de : MCA-313.
Doublon de : MCA-337.

Sur le Mac Studio, deux dossiers du projet pilotent une plateforme portant le même nom, `mca-cluster` : le dossier de travail habituel (`[ancien dossier]`) et le clone de la preuve d'MCA-313 (`mca_test/mca`). Il n'existe qu'un cluster de ce nom, celui de la preuve, mais le dossier habituel croit encore avoir le sien. La question, qui garde le cluster de test après la preuve, est dans `design.md`.

## Attendu
- [x] Question de `design.md` tranchée par l'utilisateur, réponse citée dans le fil : option 1 (décision 8.1)
- [ ] Après la preuve d'MCA-313, la plateforme de la preuve est désinstallée dans `mca_test/mca`, puis réinstallée par `bin/setup_mca.sh` depuis `[ancien dossier]` (verdict final vert)
- [ ] Après la preuve d'MCA-313, un seul dossier pilote `mca-cluster`, et l'état noté dans l'autre dossier ne le contredit plus
