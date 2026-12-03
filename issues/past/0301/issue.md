---
title: "La règle « check_all pour toutes les tâches » contredit « documentation seule : aucun contrôle »"
labels: [documentation, wontfix]
---
## Contexte
Partie de : MCA-241.

La règle « check_all pour toutes les tâches » (mode d'emploi et fiches de l'ancien plan, `AGENTS.md` §6.1) contredit « documentation seule : aucun contrôle ».

## Attendu
- [ ] Document corrigé
- [ ] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
