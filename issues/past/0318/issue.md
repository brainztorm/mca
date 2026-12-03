---
title: Accorder l'orchestration d'agents en un mot, par une skill
labels: [enhancement]
---
## Contexte
La règle n° 2 d'`AGENTS.md` interdit tout sous-agent et tout workflow multi-agents sans demande explicite de l'utilisateur pour la tâche en cours ; l'utilisateur doit donc réécrire à chaque fois ce qu'il autorise.

Demande de l'utilisateur, 31/10/2026 : déclencher d'un mot (par exemple « orchestration OK ») un accord qui veut dire : orchestrer d'autres agents est permis, mais seulement si c'est pertinent et adapté aux tâches (travail parallèle, par exemple), avec des agents assez intelligents et un niveau d'effort suffisant. Étude et proposition dans `design.md`.

## Attendu
- [x] Proposition de `design.md` (forme du déclencheur, contenu de la skill, retouche de la règle n° 2) tranchée par l'utilisateur, réponse citée dans le fil
- [x] Skill `.claude/skills/orchestration-ok/SKILL.md` écrite, appelable seulement par l'utilisateur (`disable-model-invocation: true`)
- [x] Règle n° 2 d'`AGENTS.md` : l'appel de cette skill par l'utilisateur vaut demande explicite pour la tâche en cours ; `AGENTS.md` sous 15 000 octets
- [x] Contrôle des règles du projet conforme
- [x] Essai par l'utilisateur abandonné sur son ordre du 25/11/2026 (« MCA-318 -> clos ») : non fait
