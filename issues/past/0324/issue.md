---
title: Jamais le dossier de travail d'un autre agent
labels: [documentation]
---
## Contexte
Le 31/10/2026, pour les essais d'MCA-310 sur le Mac Studio, l'agent a proposé de reprendre `/Users/fire/code/projects/mca_test`, le clone qu'un autre agent utilise pour MCA-313, au motif qu'il avait déjà été autorisé pour MCA-313. Règle de l'utilisateur : un agent ne travaille jamais dans le dossier ou le clone d'un autre agent ; il n'utilise, hors d'`mca/` et de `/tmp`, que le dossier que l'utilisateur ouvre pour la tâche en cours. Elle complète MCA-323 (deux agents jamais sur la même branche).

## Attendu
- [x] Règle écrite dans `AGENTS.md` §1 (ligne « Racine ») et dans la skill `commit-and-push`
- [x] `AGENTS.md` reste sous 15 000 octets
