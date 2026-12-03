---
title: Le message d'échec de restore.sh renvoie à un fichier déjà effacé
labels: [bug, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-256.

Le message d'échec de `restore.sh` renvoie à un fichier déjà effacé (`restore.sh:205-208`).

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat quand c'est possible
- [ ] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
