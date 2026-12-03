---
title: "Console : le bouton choisi aux flèches doit s'allumer (Oui / Non des panneaux de l'accueil)"
labels: [bug]
---
## Contexte
Reprise de T88.

L'utilisateur a choisi « Arrêter » à l'accueil de la console, puis a cru répondre Oui ; rien n'a été lancé, car Non était choisi mais Oui paraissait allumé. Dans le panneau d'un geste de l'accueil, on ne voyait pas quel bouton était choisi : seule une petite flèche se déplaçait.

Dans tous les écrans à choix aux flèches, le bouton choisi doit être allumé et l'autre éteint, de la même façon partout, sans couleur fixe par bouton.

## Attendu
- [x] Le bouton choisi est allumé et l'autre éteint dans tous les écrans à choix aux flèches
- [x] Un test d'écran le vérifie pour chaque écran à choix, et il échoue avec l'ancien écran
- [x] `bin/check_all.sh` vert
- [x] Vérification à l'écran par l'utilisateur : remplacée par le test d'écran de chaque écran à choix, sur décision de l'utilisateur
