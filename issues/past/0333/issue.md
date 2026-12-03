---
title: Le jeton donné aux pipelines ouvre aussi les commandes d'administration du contrôleur
labels: [security, duplicate]
---
## Contexte
Doublon de : MCA-334.
Écart constaté en écrivant la documentation du contrôleur (MCA-214, `docs/architecture/controller.md` §2.10 et §2.13, écart n° 5).

Le contrôleur n'accepte une demande que si elle présente un jeton secret. Il n'existe qu'un seul jeton, pour deux usages : les étapes des pipelines s'en servent pour rendre compte au contrôleur (le Day-0 le donne à Woodpecker comme secret `mca_api_token`), et les commandes d'administration l'exigent aussi (mettre la plateforme en Pause, faire oublier un projet, poser une retenue…).

Conséquence : quiconque obtient ce jeton depuis un pipeline peut aussi appeler les commandes d'administration. Ce qui limite le risque aujourd'hui : les étapes qui exécutent le code d'une PR ne reçoivent pas le jeton, et les commandes d'administration sont appelées depuis le pod du contrôleur. Mais le jeton seul suffirait à les appeler depuis l'espace où tournent les pipelines.

Constat dans le code : une seule fonction, `auth_ok` (`code/mca_controller.py`), compare toute demande au même `MCA_API_TOKEN`.

## Attendu
- [ ] Les commandes d'administration exigent un jeton distinct, que les pipelines ne reçoivent jamais
- [ ] Tests : le jeton des pipelines est refusé par chaque route d'administration, vus échouer sans le correctif ; `bin/check_all.sh` vert
- [ ] Day-0, cycle court du contrôleur et documentation (`docs/architecture/controller.md` §2.10, §2.13) à jour
