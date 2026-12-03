---
title: Le jeton Forgejo du contrôleur peut finir dans un commentaire de PR et dans le journal
labels: [bug, security, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-334.

Le jeton Forgejo du contrôleur peut finir dans un commentaire de PR et dans le journal. Il est passé en argument de `git`. Si `git` dépasse 300 s, le message d'expiration contient toute la commande, et ce message est publié tel quel dans le commentaire d'escalade

Où (relevé du point d'étape) : `mca_controller.py:268-275`, `491-492`, `3376`.

Correction proposée par le rapport : Passer le jeton par l'environnement ; masquer le jeton dans toute exception ; ne jamais publier une exception brute.

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat et échoue avant la correction
- [ ] `bin/check_all.sh` vert ; déploiement sur le cluster de test quand le constat touche la plateforme
