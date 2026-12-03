---
title: restore.sh laisse Forgejo arrêté quand son pod d'aide échoue, sans qu'aucune donnée ait été touchée
labels: [bug, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-256.

`restore.sh` laisse Forgejo arrêté quand son pod d'aide échoue, alors qu'aucune donnée n'a été touchée (`restore.sh:112-125`, `176-182`).

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat quand c'est possible
- [ ] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
