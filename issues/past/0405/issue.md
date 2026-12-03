---
title: L'agent de réparation et le code testé peuvent lire la clé de l'IA et le jeton du Job
labels: [bug, security, duplicate]
---
## Contexte
Doublon de : MCA-123.
Remplace : MCA-266.

Le worker de réparation retire la clé de l'IA et le jeton du Job de son environnement avant d'installer les dépendances et de lancer l'agent (`purge_secrets_from_env`, `code/mca/workers/mca_worker_common.py`). Ce retrait ne suffit pas : un processus enfant, au même utilisateur, lit encore les deux valeurs dans `/proc/$PPID/environ`. L'agent, les commandes du projet (installation, tests) et une dépendance piégée peuvent donc les lire. Les Jobs de réparation ont accès à Internet (NetworkPolicy `repair-internet-egress`, ports 80 et 443).

Mesuré le 25/11/2026 sur `MacStudio2`, dans un conteneur Apple `container` jetable, image `mca-repair-node:src-c40a01053835d8b1`, `uid 10001`, valeur factice : après le retrait, la variable est absente de l'environnement de l'enfant et présente dans celui du parent lu par `/proc`. Non mesuré dans un Job du cluster.

`code/mca/workers/run_ui_agent.py` emploie le même retrait : à examiner.

MCA-266 avait relevé ce risque ; regroupée dans MCA-334, abandonnée le 09/11/2026 (preuve de concept, sans passage en production). L'utilisateur le reprend : une IA externe à clé payante est envisagée (MCA-123), ce qui aggraverait la fuite. Sujet voisin ouvert : la clé principale d'oMLX donnée aux workers (case MCA-343 d'MCA-346).

## Attendu
- [ ] Ni l'agent, ni les commandes du projet, ni leurs dépendances ne peuvent lire la clé de l'IA ou le jeton du Job, par leur environnement comme par `/proc`
- [ ] La même protection est vérifiée pour le Job d'inspection d'interface, ou son absence de code non fiable est prouvée
- [ ] Un test automatique reproduit la lecture : il échoue sur le code actuel et réussit après
- [ ] Prouvé dans un Job du cluster de test, avec une valeur factice ou sans afficher aucune valeur
- [ ] `bin/check_all.sh` vert
