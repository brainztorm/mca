---
title: Retirer un projet laisse son code sur le contrôleur pendant 14 jours
labels: [bug, duplicate]
---
## Contexte
Doublon de : MCA-340.

Écart constaté en écrivant la documentation du contrôleur (MCA-214, `docs/architecture/controller.md` §2.13, écart n° 1).

Quand une PR doit être réparée par l'IA, le contrôleur garde une copie du code de cette PR (une « archive de code ») sur son disque. Quand on retire un projet (`bin/acceptance_mca.sh project remove`, qui appelle la route `forget-project`), le contrôleur oublie tout ce qui concerne ce projet (tâches, scans, dettes), sauf ces archives : elles restent jusqu'à la purge automatique, 14 jours plus tard (`ARTIFACT_RETENTION_DAYS`).

Conséquence : le code d'un projet retiré reste sur la plateforme jusqu'à deux semaines. La place prise est faible (56 archives pour 856 Ko le 28/10/2026), mais un projet retiré devrait ne plus rien laisser.

Constat dans le code : `forget_project` (`code/mca_controller.py`) ne touche pas au dossier `bundles/`.

## Attendu
- [ ] Retirer un projet efface aussi ses archives de code sur le contrôleur
- [ ] Test qui le prouve, vu échouer sans le correctif ; `bin/check_all.sh` vert
- [ ] Écart retiré de `docs/architecture/controller.md` §2.13
