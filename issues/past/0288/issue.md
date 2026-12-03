---
title: "Les tests du contrôleur remplacent PyYAML : la promotion à partir du vrai kustomization n'est jamais testée"
labels: [bug]
---
## Contexte
Partie de : MCA-241.

Les tests du contrôleur remplacent PyYAML par `json.loads`, si bien que la promotion à partir du vrai `kustomization` n'est jamais testée (`test_mca_controller.py:106`).

## Attendu
- [x] Corrigé, avec un test qui reproduit le constat quand c'est possible
- [x] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
