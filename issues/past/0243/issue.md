---
title: Une erreur réseau pendant le traitement d'un échec fige la PR en validation pour toujours
labels: [bug, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-242.

Une erreur réseau pendant le traitement d'un échec fige la PR en « validation » pour toujours. Le fil `handle_failure` n'a pas de protection : un 502 de Forgejo pendant le rebase ou la préparation de la réparation l'arrête. La PR ne reçoit ni réparation, ni escalade, ni commentaire. C'est le même symptôme que MCA-131, par un autre chemin

Où (relevé du point d'étape) : `mca_controller.py:3138`, `2977-2980`, `1345-1377`.

Correction proposée par le rapport : Envelopper le fil : en cas d'erreur, planifier une relance, ou escalader avec un message sans détail sensible.

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat et échoue avant la correction
- [ ] `bin/check_all.sh` vert ; déploiement sur le cluster de test quand le constat touche la plateforme
