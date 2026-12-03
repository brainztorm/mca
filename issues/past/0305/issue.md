---
title: "Incident : une demande contradictoire exécutée sans confirmation (RULES.md)"
labels: [bug]
---
## Contexte
Après la consigne « ne modifie rien du projet pour l'instant », la demande « fais un fichier `RULES.md` » a été exécutée sans confirmation, avec en plus une ligne dans `AGENTS.md`, une entrée de journal et un commit.

Règle qui en résulte : la règle n° 3 d'`AGENTS.md` ; quand une demande contredit une consigne donnée plus tôt, on demande confirmation en citant les deux consignes.

## Attendu
- [x] Règle inscrite dans `AGENTS.md`
