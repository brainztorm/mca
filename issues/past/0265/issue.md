---
title: Les contrôles de neutralisation des tests du correctif de l'IA se contournent par le code applicatif
labels: [bug, security, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-334.

Les contrôles de « neutralisation des tests » du correctif de l'IA se contournent en modifiant le code applicatif (`mca_core.py:130-140`).

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat quand c'est possible
- [ ] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
