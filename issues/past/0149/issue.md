---
title: Remise à zéro en une commande, à trois niveaux
labels: [enhancement, duplicate]
---
## Contexte
Reprise de T38.
Doublon de : MCA-337.

Pour reprendre le Quick Start après une pause, l'utilisateur ne savait pas dans quel état était la recette, et repartir d'un cluster neuf demandait d'enchaîner soi-même plusieurs commandes. `reset_mca.sh` remet à zéro en une commande, à trois niveaux : `acceptance` (projets de démonstration, pannes, tempo), `platform` (désinstallation puis réinstallation depuis les images locales), `all` (images et cache compris).

Le niveau `acceptance` est prouvé en réel ; `platform` et `all` sont destructifs et restent à jouer par l'utilisateur (décision MCA-92), pendant sa campagne de mise en service (MCA-10).

Le niveau `all` est retiré par MCA-313 : `bin/reset_mca.sh all` est refusé (code 2), rien n'est lancé ; MCA-337 le rétablira (décision 9.2, MCA-335). Sa case « `reset_mca.sh all` joué en réel par l'utilisateur » reste ouverte jusque-là.

## Attendu
- [x] `reset_mca.sh acceptance|platform|all` livré, avec ses tests (scripts appelés remplacés par des doublures)
- [x] Niveau `acceptance` prouvé en réel
- [ ] `reset_mca.sh all` joué en réel par l'utilisateur
