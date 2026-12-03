---
title: "L'accueil affiche « SERVICES ARRÊTÉS : Démarrer » alors que le geste Démarrer est grisé"
labels: [bug, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-325.

L'accueil de la console affiche « SERVICES ARRÊTÉS : Démarrer » alors que le geste Démarrer est grisé (`code/mca/console/plateforme.py:46-60`, `115-116`).

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat quand c'est possible
- [ ] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
