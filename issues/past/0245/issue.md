---
title: Une PR escaladée ou obsolète corrigée à la main ne repasse pas normalement
labels: [bug, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-242.

Une PR escaladée ou « obsolète » corrigée à la main ne repasse pas normalement. Son nouveau pipeline est arrêté à l'étape `preview-ready` (409 « sans objet »). La PR repart après un pipeline perdu, mais reste bloquée pour de bon si son compteur de pannes techniques est épuisé (il n'est jamais remis à zéro) ou si un ancien « l'application plante » est resté mémorisé. Avec MCA-213, une PR de sécurité dans ce cas bloque tout le projet. Ce comportement contredit `docs/architecture/controller.md` §2.6, §2.11 et `docs/manuals/developer/` §6

Où (relevé du point d'étape) : `mca_controller.py:984`, `1140-1143`, `3018`, `1163`.

Correction proposée par le rapport : Accepter un nouveau SHA depuis `escalated`/`obsolete` ; remettre à zéro les compteurs liés à l'ancien SHA ; ajouter un test « escalade → correction humaine → validée ».

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat et échoue avant la correction
- [ ] `bin/check_all.sh` vert ; déploiement sur le cluster de test quand le constat touche la plateforme
