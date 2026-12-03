---
title: RECREATE_CLUSTER=1 garde dans le fichier d'état l'état de l'ancien cluster
labels: [bug, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-256.

`RECREATE_CLUSTER=1` garde dans `.local/state/mca-etat.json` l'état de l'ancien cluster (Day-0, ligne 317).

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat quand c'est possible
- [ ] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
