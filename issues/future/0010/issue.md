---
title: "Recette jouée par l'utilisateur : exploitation, raison d'être et console, puis clôture du projet"
labels: []
---
## Contexte
Reprise de T10, U1, F34, F35, C2, C3 et G10.

Le cycle d'exploitation complet de MCA en Go mono-plateforme doit être joué par l'utilisateur en suivant les manuels administrateur : première PR Renovate jusqu'en production, reprise après un redémarrage du Mac, sauvegarde puis restauration de Forgejo (`mca-platform dump` puis `mca-platform restore`), et essais réels depuis `mca-console` (décision MCA-92 : l'utilisateur lance lui-même le destructif et `sudo`).

Objectif observable : tout se termine avec `EXIT=0`, une PR Renovate sur `demo-app` est fusionnée et promue en production ; après un redémarrage du Mac, `mca-cluster` revient, `/etc/hosts` (`*.mca.local`) est cohérent et `mca-platform day0 --verify` répond `EXIT=0` ; après `mca-platform dump` puis `mca-platform restore`, Forgejo est restauré à l'identique ; la connexion à Woodpecker par OAuth fonctionne.

Depuis le 31/10/2026, sur décision de l'utilisateur, la désinstallation et la réinstallation sont reprises par MCA-313 (installation en une commande) et la sauvegarde puis la reprise des données de Forgejo par MCA-314 ; cette issue garde la première PR jusqu'en production, la reprise après redémarrage du Mac et les essais réels de `mca-console`.

Regroupement du 07/11/2026, décidé par l'utilisateur (« 2.1 oui », question 2 du bilan du projet) : cette issue reprend MCA-38, MCA-120, MCA-186, MCA-202 et MCA-204, fermées comme doublons d'elle ; une case chacune à la fin d'« Attendu », le détail reste dans leur fil. Les cases qui précèdent sont celles de cette issue.

## Attendu
- [ ] Première PR jouée jusqu'en production sur `mca-cluster` en suivant les manuels administrateur, chaque écart noté
- [ ] Reprise après un redémarrage du Mac jouée : `mca-cluster` revenu, `/etc/hosts` (`*.mca.local`) cohérent, `mca-platform day0 --verify` → `EXIT=0`
- [ ] Manuels corrigés des écarts observés
- [ ] Résultats de campagne consignés dans le fil de l'issue (machine, cluster, commit)
- [ ] MCA-38 : clôture, état final du projet MCA, après cette validation utilisateur
- [ ] MCA-120 : scénario « raison d'être » joué de bout en bout par l'utilisateur
- [ ] MCA-186 : essai réel, depuis `mca-console`, d'une commande qui reprend le terminal
- [ ] MCA-202 : essai à l'écran du guide de démarrage rapide administrateur MCA
- [ ] MCA-204 : Arrêter et Démarrer lancés depuis les panneaux de `mca-console`, dans un vrai terminal
