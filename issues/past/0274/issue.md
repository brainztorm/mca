---
title: Des clés de contrat ne sont jamais lues par le code (promotion.require_ai_ui…)
labels: [bug, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-242.

Des clés de contrat ne sont jamais lues par le code (`projects.yaml:104`, `promotion.require_ai_ui`).

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat quand c'est possible
- [ ] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
