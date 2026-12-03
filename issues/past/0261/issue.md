---
title: resume-and-update-kiac-ips.sh écrase CLUSTER_NAME et KUBE_CONTEXT venus de l'environnement
labels: [bug]
---
## Contexte
Partie de : MCA-241.

`resume-and-update-kiac-ips.sh` écrase `CLUSTER_NAME` et `KUBE_CONTEXT` venus de l'environnement (`resume-and-update-kiac-ips.sh:9-12`).

## Attendu
- [x] Corrigé, avec un test qui reproduit le constat quand c'est possible
- [x] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
