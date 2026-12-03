---
title: Une plateforme de test complète pour chaque clone de développement sur ce Mac
labels: [enhancement]
---
## Contexte
Demande de l'utilisateur, 09/11/2026, citée mot pour mot dans le fil : plusieurs clones du dépôt sur ce Mac, chacun avec sa propre plateforme de test complète, comme le feraient plusieurs développeurs. Il retient le « niveau 2 » du bilan du jour (une plateforme complète par clone) et écarte le niveau 0 (une seule plateforme, rattachée à un seul dossier). La saturation du Mac n'est pas un critère de décision, selon lui : « t'occupe pas de ça ».

Situation actuelle : un seul cluster, `mca-cluster`, est rattaché au dossier qui l'a installé (trace Kubernetes `mca-installation` et reçu `.local/state/platform-installation.json`). Depuis un autre dossier, toute commande qui peut modifier la plateforme est refusée avec le code 2. Constaté le 09/11/2026 en voulant jouer l'essai réel d'MCA-352 depuis un second clone ; `--adopt-platform` refuse aussi de prendre une plateforme qui a déjà un propriétaire.

Ce qui existe déjà : le projet sait faire tourner d'autres plateformes sur le même Mac, comme « peers » gérés (MCA-310, MCA-354) : un `.local/fast.env` par clone (nom du cluster, contexte, clé d'IA, secrets, caches Helm), un fichier d'hôtes par plateforme, un nom `test-gitops-<n>-<plateforme>`, un port du Mac `30080 + n`. Ce mécanisme a été conçu pour tester la synchronisation de la gouvernance, avec des valeurs de laboratoire et une clé d'IA factice : ce n'est pas encore une plateforme de développement complète.

Points relevés le 09/11/2026 pour la recherche, à confirmer : un nom de cluster ne doit pas commencer par le nom d'un autre suivi d'un tiret (kiac agit sur toutes les machines `kiac-<nom>-*`) ; les noms `forgejo.local`, `woodpecker.local` et `sonarqube.local` sont écrits en dur (53 lignes dans les scripts et le code, environ 574 dans les tests) ; un fichier d'hôtes propre à une plateforme sert aux scripts mais pas au navigateur, qui lit `/etc/hosts` ; les images locales (`docker.io/local/mca-controller:v1` et `:src-…`) ont des étiquettes communes à tout le Mac, ce qui a fait échouer `test_gitops_yaml` le 09/11/2026 ; `~/.kube/config`, le moteur de conteneurs, kiac et les adresses des machines virtuelles (qui changent au redémarrage) sont partagés par toutes les plateformes ; un seul serveur d'IA locale (oMLX) sert tout le monde.

Ordre de travail : recherche, conception, planification, puis exécution, chacune rendue à l'utilisateur avant la suivante (règle n° 3 d'`AGENTS.md`). Rien n'est décidé, rien n'est implémenté. Lien avec le nouveau serveur Forgejo local, qui deviendra la source de vérité de ce Mac (décision de l'utilisateur du 09/11/2026, pas encore une issue) : les clones et leurs plateformes en dépendent. Lien avec MCA-371 : une plateforme de clone doit pouvoir faire ses tests quand oMLX n'est pas disponible.

## Attendu
- [x] Recherche : ce qui lie aujourd'hui une plateforme à un dossier et à ce Mac (noms, hôtes, images, ports, fichiers partagés), avec mesures, dans `research.md`
- [x] Conception : options (noms, résolution des hôtes, images, partage d'oMLX) au format d'arbitrage, dans `design.md`
- [x] Option choisie par l'utilisateur, réponse citée mot pour mot dans le fil
- [x] Plan (`plan.md` et `supervision.md`) approuvé par l'utilisateur
- [x] Chaque clone a sa plateforme complète, installée et retirée sans toucher à celle d'un autre clone ; preuve réelle avec deux clones sur ce Mac, notée au fil
- [x] Un contrôle automatique (`--verify` ou essai à blanc) dit si deux plateformes du Mac se gênent, avec un verdict go ou no-go
- [x] Manuels à jour (installation, `docs/manuals/commands/all-commands.md`)
- [x] `bin/check_all.sh` vert à la validation, juste avant la fusion (`AGENTS.md` §3)
