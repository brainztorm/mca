---
title: Mettre en place les règles d'organisation du projet (issues, docs/, code/, bin/, config/, .local/)
labels: [enhancement, documentation]
---
## Contexte
Les règles du projet sont adoptées (`PROJECT_RULES.md`) : l'issue est l'unité de base du travail, compatible avec les API gratuites de GitHub, GitLab et Forgejo ; une information n'est saisie qu'une fois ; la colonne d'une issue est le dossier où elle se trouve ; la référence est dans `docs/`, le code dans `code/`, les commandes dans `bin/`, la configuration dans `config/`, les fichiers locaux dans `.local/`.

Cette issue transforme le projet existant en un projet qui respecte ces règles : reprise de tout le suivi en issues, rangement de la documentation, du code, de la configuration et des fichiers locaux, contrôle automatique des règles. Le travail se fait sur la branche `project-rules-migration`, lot par lot, avec un point d'arrêt et l'accord de l'utilisateur à la fin de chaque lot ; la fusion dans `main` vient au lot 7.

Le plan de mise en place est `plan.md`. La première proposition de règles est `research.md` ; les avis d'ARGON et de FABLE sur les règles sont `review-argon.md` et `review-fable.md`.

## Attendu
- [x] Lot 0 : état de départ mesuré, sauvegarde, branche, contrôle automatique des règles et ses compléments
- [x] Lot 1 : les issues, et la reprise du suivi (l'ancien plan rejoint `legacy/PLAN_AND_REVIEW.md`)
- [x] Lot 2 : la référence (`docs/`), pour les documents que le code ne lit pas
- [x] Lot 3 : les documents lus ou cités par le code
- [x] Lot 4 : `bin/`, `code/`, `config/`, `code/tests/`, plateforme prouvée à l'identique sur le cluster de test
- [x] Lot 5 : `.local/` et la racine en liste fermée
- [x] Lot 6 : `AGENTS.md` en carte, skills, interdits
- [x] Lot 7 : contrôle des règles sans exception, fusion dans `main`
