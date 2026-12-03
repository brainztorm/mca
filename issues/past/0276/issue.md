---
title: Les webhooks de Forgejo sont autorisés vers toute adresse, ce qui permet de viser des services internes
labels: [security, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-334.

Les webhooks de Forgejo sont autorisés vers toute adresse, ce qui permet de viser des services internes (`forgejo-values.yaml`).

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat quand c'est possible
- [ ] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
