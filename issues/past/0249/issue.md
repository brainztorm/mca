---
title: "--destroy annonce « cluster supprimé » même si kiac a échoué"
labels: [bug]
---
## Contexte
Partie de : MCA-241.

`--destroy`, et donc `reset_mca.sh platform`, annonce « cluster supprimé » même si `kiac` a échoué. Le Day-0 qui suit reprend alors l'ancien cluster avec toutes ses données, et l'utilisateur croit avoir réinstallé. Le moteur `container` arrêté après un redémarrage du Mac suffit à provoquer ce cas, ce qui concerne directement la campagne de mise en service (MCA-10, MCA-149)

Où (relevé du point d'étape) : `mca-init-day0-kiac_mca.sh:2767-2770` (`kiac delete … || true` puis `ok`).

Correction proposée par le rapport : Vérifier le code de retour, contrôler ensuite que le cluster a disparu, et s'arrêter sinon.

## Attendu
- [x] Corrigé, avec un test qui reproduit le constat et échoue avant la correction
- [x] `bin/check_all.sh` vert ; déploiement sur le cluster de test quand le constat touche la plateforme
