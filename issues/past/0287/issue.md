---
title: Un nouveau test shell ou script suivi peut manquer à la liste SCRIPTS de check_all.sh sans que rien ne le signale
labels: [bug]
---
## Contexte
Partie de : MCA-241.

Un nouveau `test_*.sh` ou un script suivi par git peut être absent de `SCRIPTS` sans que rien ne le signale (`check_all.sh:28-32`).

## Attendu
- [x] Corrigé, avec un test qui reproduit le constat quand c'est possible
- [x] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
