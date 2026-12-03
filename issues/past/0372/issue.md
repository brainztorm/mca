---
title: Un démarrage inachevé est signalé, et son rejeu ne redate pas l'état
labels: [bug]
---
## Contexte
Constat venu d'MCA-350 et d'MCA-370 : le 11/11/2026, un `--verify` lancé sur une plateforme en marche a rejoué le démarrage et remis la date de la Pause à maintenant. La cause est établie au fil d'MCA-350 (entrée du 11/11/2026 à 14 h 29).

Un `bin/platform_mca.sh start` qui s'arrête sur le mot de passe du Mac (mise à jour de `/etc/hosts`, pas de terminal) laisse la marque `demarrage_inacheve` dans `.local/state/mca-etat.json`. Rien ne la montre (`status` ne la lit pas) et seul un démarrage mené au bout l'efface : `--update-hosts` ne le fait pas. La première commande qui agit ensuite rejoue le démarrage en entier, et ce démarrage remet toujours `depuis` à maintenant et `geste` à « Démarrer », même quand rien n'était arrêté.

Deux choses ont caché la marque pendant 23 heures : des agents lançaient leurs commandes réelles avec `MCA_ETAT_FICHIER` redirigé vers `/tmp`, et `status` disait « EN PAUSE » sans rien signaler. En lisant le code, un défaut voisin est apparu : `peer_run` ne retire pas `MCA_ETAT_FICHIER` avant de lancer le Day-0 de l'autre plateforme.

Hors de cette issue, par décision de l'utilisateur : `--verify` reste une commande qui démarre un cluster arrêté (décisions 3 et 31), et l'ancienne date de la Pause n'est pas remise à la main.

## Attendu
- [x] `bin/platform_mca.sh status` signale un démarrage inachevé, en texte et dans `--json`, avec la commande qui le finit (preuve : T1, contrôles 2.3 et 2.4 de la supervision)
- [x] un démarrage rejoué alors que rien n'était arrêté garde la date et le geste de l'état (preuve : T2, contrôles 2.3 et 2.4)
- [x] un démarrage réel, même interrompu puis repris, met la date et le geste à jour comme aujourd'hui (preuve : T3, contrôle 2.3 (volet « reprise » prouvé en échec sans le code ; volet « date et geste à jour » en non-régression))
- [x] `--update-hosts` lancé hors d'un démarrage dit de finir le démarrage quand il est inachevé (preuve : T4, contrôles 2.3 et 2.4)
- [x] `peer_run` ne transmet plus `MCA_ETAT_FICHIER` à l'autre plateforme (preuve : T5, contrôles 2.3 et 2.4)
- [x] la règle « une commande réelle ne redirige jamais `MCA_ETAT_FICHIER` » est écrite dans les règles des agents
- [x] chaque comportement nouveau a son test hors cluster, prouvé en échec sans le code, et le manuel des commandes est à jour (preuve : contrôles 2.4 (7 « KO » sans le code, tous des cas nouveaux) et 2.2 (manuel et `daily-operations.md` dans les 7 fichiers))
- [x] contrôle complet vert sur la branche, avant toute fusion (preuve : contrôle 2.7, EXIT=0, 1451 puis 314 tests OK, journal /tmp/check.EIUOz9)
