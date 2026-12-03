---
title: La purge des secrets du worker ne protège ni la clé oMLX ni le jeton du Job
labels: [security, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-334.

La purge des secrets du worker ne protège pas la clé oMLX ni le jeton du Job, qui restent lisibles par le code non fiable ayant accès à Internet : l'installation des dépendances se fait avant la purge (`code/mca/workers/run_repair.py:151`, `mca_worker_common.py:190-201`).

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat quand c'est possible
- [ ] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
