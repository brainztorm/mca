---
title: Après un force-stop pendant un test, start ne note pas « test coupé »
labels: [bug, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-256.

Après un `force-stop` pendant un test, `start` ne note pas « test coupé » (`platform_mca.sh:443-457`).

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat quand c'est possible
- [ ] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
