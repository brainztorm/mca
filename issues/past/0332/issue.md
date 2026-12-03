---
title: L'état d'une PR ne montre pas qu'elle est en cours de revérification
labels: [bug, wontfix]
---
## Contexte
Écart constaté en écrivant la documentation du contrôleur (MCA-214, `docs/architecture/controller.md` §2.13, écart n° 4).

Le contrôleur tient pour chaque PR un état (« en validation », « escaladée à un humain », « remise à jour sur main »…), lisible par `/api/state` et repris dans les diagnostics. Quand une PR escaladée est corrigée par un humain, ou quand une PR vient d'être remise à jour sur `main`, un nouveau pipeline la revérifie ; pendant ce temps, son état reste « escaladée » (`escalated`) ou « remise à jour » (`rebased`) au lieu de passer à « en validation » (`validating`).

Conséquence : l'administrateur qui regarde l'état croit la PR bloquée ou en attente alors qu'elle est en train d'être revérifiée. Aucun effet sur les décisions du contrôleur : seul l'affichage est trompeur.

Constat dans le code : à l'arrivée d'un nouveau pipeline, seuls les états `new`, `awaiting-ci`, `retrying`, `awaiting-rebase` et `awaiting-security` passent à `validating` (`code/mca_controller.py`, contrôle des fichiers de la PR).

## Attendu
- [ ] Une PR escaladée ou remise à jour passe à « en validation » dès qu'un nouveau pipeline la revérifie
- [ ] Test qui le prouve, vu échouer sans le correctif ; `bin/check_all.sh` vert
- [ ] Diagramme d'états et écart de `docs/architecture/controller.md` (§2.6, §2.13) à jour
