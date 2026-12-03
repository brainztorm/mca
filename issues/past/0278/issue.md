---
title: Un test lancé en mode texte depuis une coupure en Production suspend la production sans avertir
labels: [bug, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-325.

Un test lancé en mode texte depuis une coupure en Production suspend la production sans avertir (`deroule.py:549-560`).

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat quand c'est possible
- [ ] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
