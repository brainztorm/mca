---
title: Le plafond de préproductions simultanées peut être dépassé par deux demandes au même instant
labels: [bug, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-242.

Le plafond de préproductions simultanées peut être dépassé par deux demandes au même instant (`mca_controller.py:1108-1128`).

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat quand c'est possible
- [ ] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
