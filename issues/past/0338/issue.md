---
title: Une étiquette pour les issues à traiter en premier
labels: [enhancement]
---
## Contexte
Demande de l'utilisateur : une étiquette du genre « important », conforme aux règles du projet (étiquettes compatibles avec GitHub, GitLab et Forgejo), à poser sur l'issue « Ajouter et retirer un projet ».

Aucune des trois forges n'a d'étiquette de priorité par défaut ; Forgejo en propose une dans son jeu avancé, `Priority/High`, mais c'est une étiquette « à portée » (avec `/`), exclue par `PROJECT_RULES.md` §4.7. L'étiquette retenue suit le style des étiquettes par défaut de GitHub (`help wanted`, `good first issue`) : mots anglais en minuscules séparés par une espace.

## Attendu
- [x] Étiquette `high priority` (couleur `d93f0b`, « To be handled first ») ajoutée à `issues/labels.yaml` et au jeu de `PROJECT_RULES.md` §4.7
- [x] `bin/check_all.sh` vert (le fichier des étiquettes est lu par le contrôle des règles)
