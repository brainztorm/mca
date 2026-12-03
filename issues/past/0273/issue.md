---
title: "Le diff de la réparation est pris par rapport à HEAD : un commit de l'agent fait disparaître son correctif"
labels: [bug]
---
## Contexte
Partie de : MCA-241.

Le diff de la réparation est pris par rapport au dernier commit du dépôt temporaire : si l'agent fait lui-même un commit, son correctif peut ne plus apparaître dans le patch envoyé au contrôleur (`code/mca/workers/run_repair.py`, fin de `main`). Le code corrigé existe toujours localement, mais n'est pas transmis à Forgejo. La conception est dans `design.md` ; les constats et leurs limites sont dans `research.md`. Le plan d'implémentation est dans `plan.md`, avec les consignes par lot et leurs vérifications dans `supervision.md`. Le correctif est implémenté, testé et déployé sur le banc de test ; le protocole et les résultats réels sont dans `validation.md`, les accords et preuves dans `comments.md`.

## Attendu
- [x] Corrigé, avec un test qui reproduit le constat quand c'est possible
- [x] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
