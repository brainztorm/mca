---
title: Une relance de pipeline ratée laisse la PR immobile
labels: [bug, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-242.

Une relance de pipeline ratée laisse la PR immobile. L'état « attente de CI » est posé avant la relance ; si Woodpecker est injoignable à cet instant, rien ne reprend la PR. Même défaut dans `resume_security_wait`

Où (relevé du point d'étape) : `mca_controller.py:3669-3678`, `668-671`.

Correction proposée par le rapport : Relancer d'abord, ou remettre « à relancer » avec un nouveau délai en cas d'échec.

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat et échoue avant la correction
- [ ] `bin/check_all.sh` vert ; déploiement sur le cluster de test quand le constat touche la plateforme
