---
title: La règle de sortie vers oMLX ouvre tous les ports du Mac aux workers
labels: [security, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-334.

La règle de sortie vers oMLX ouvre tous les ports du Mac aux workers (Day-0, lignes 1252 et 1253).

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat quand c'est possible
- [ ] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
