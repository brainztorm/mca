---
title: Le main() de la réparation n'a aucun test
labels: [bug]
---
## Contexte
Partie de : MCA-241.

Le `main()` de la réparation n'a aucun test.

## Attendu
- [x] Corrigé, avec un test qui reproduit le constat quand c'est possible
- [x] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
