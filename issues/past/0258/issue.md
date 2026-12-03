---
title: acceptance renovate run réactive Renovate malgré une panne simulée ou une retenue
labels: [bug, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-256.

`acceptance renovate run` réactive Renovate malgré une panne simulée ou une retenue (`acceptance_mca.sh:805-812`).

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat quand c'est possible
- [ ] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
