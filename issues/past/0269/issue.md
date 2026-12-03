---
title: "L'espace de travail de la CI est partagé : les tests peuvent réécrire le Dockerfile ou le verrouillage avant kaniko"
labels: [security, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-334.

L'espace de travail de la CI est partagé : le code des tests peut réécrire le Dockerfile ou le fichier de verrouillage avant la construction par kaniko (`mca_core.py:686-715`).

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat quand c'est possible
- [ ] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
