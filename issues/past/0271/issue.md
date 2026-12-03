---
title: Le scanner Sonar et Node sont téléchargés sans somme de contrôle
labels: [security, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-334.

Le scanner Sonar et Node sont téléchargés sans somme de contrôle (`Dockerfile.sonar-scanner:4-5`).

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat quand c'est possible
- [ ] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
