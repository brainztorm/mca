---
title: L'image sonar-scanner porte une étiquette qui ne correspond pas au scanner qu'elle contient
labels: [bug]
---
## Contexte
Partie de : MCA-241.

L'image sonar-scanner est étiquetée 8.1.0.6389 mais contient le scanner 6.1.0.4477 (`Dockerfile.sonar-scanner:4-5`).

## Attendu
- [x] Corrigé, avec un test qui reproduit le constat quand c'est possible
- [x] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
