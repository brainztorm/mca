---
title: Une règle énoncée par l'utilisateur est écrite et poussée aussitôt, sans question
labels: [documentation]
---
## Contexte
Le 31/10/2026, l'agent a demandé à l'utilisateur s'il fallait reporter sur `main` la règle « 1 issue = 1 branche » (MCA-317), alors que l'utilisateur venait de la rappeler comme une règle. Ordre de l'utilisateur : une règle qu'il énonce s'écrit dans les règles du projet, se commite et se pousse aussitôt, sans lui demander s'il faut la reporter ; et l'agent pousse quand c'est nécessaire.

## Attendu
- [x] `AGENTS.md` §6 point 8 : une règle énoncée par l'utilisateur est écrite aussitôt (`AGENTS.md`, skill, `docs/`), commitée et poussée, sans jamais lui demander s'il faut la reporter
- [x] Règle « 1 issue = 1 branche » d'MCA-317 reportée sur `main` (`AGENTS.md`, skill `commit-and-push`)
