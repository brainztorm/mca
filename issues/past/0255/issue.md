---
title: forget-project oublie tout sauf les failles sous exception
labels: [bug, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-242.

`forget-project` oublie tout sauf les failles sous exception (`mca_controller.py:1764-1767`).

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat quand c'est possible
- [ ] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
