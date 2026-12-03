---
title: Sauvegarder les données de Forgejo avant une désinstallation et les remettre dans la nouvelle installation
labels: [enhancement, duplicate]
---
## Contexte
Doublon de : MCA-337.
La désinstallation de la plateforme (MCA-313, décision 30.1) supprime le cluster, donc les dépôts, PR, issues, comptes et historiques de Forgejo. L'utilisateur a choisi de ne pas les sauvegarder dans MCA-313 (question 33), mais d'en faire une fonctionnalité pour plus tard.

`bin/dump.sh` sauvegarde déjà Forgejo en entier, et `bin/restore.sh` le restaure par remplacement complet (MCA-174, décision MCA-161) ; mais `bin/restore.sh` est prévu pour restaurer une sauvegarde de la même installation (`docs/manuals/administrator/backup-restore.md`). Après une désinstallation puis une nouvelle installation, les secrets de Forgejo, les comptes techniques et les jetons de Woodpecker et du contrôleur sont nouveaux : remettre les données d'avant dans cette nouvelle installation n'a jamais été étudié ni essayé. La campagne d'exploitation d'MCA-10 joue la sauvegarde et la restauration sur une même installation.

## Attendu
- [ ] Étude dans `design.md` : ce que contient la sauvegarde, ce qui doit être remis dans une nouvelle installation et ce qui doit rester celui de la nouvelle (secrets, comptes techniques, jetons, webhooks, dépôts suivis par Argo CD), avec les questions à trancher
- [ ] Questions tranchées par l'utilisateur, réponses citées dans le fil
- [ ] La désinstallation peut sauvegarder Forgejo avant de supprimer le cluster, sans jamais écrire par-dessus `.local/backups/forgejo-dump.zip`
- [ ] Une nouvelle installation peut reprendre les données sauvegardées : dépôts, PR, issues et comptes revenus à l'identique, chaîne de la plateforme verte (`--verify`)
- [ ] Prouvé sur le cluster de test : sauvegarde, désinstallation, installation, reprise des données, verdict vert
- [ ] `docs/manuals/administrator/backup-restore.md` et `docs/manuals/commands/all-commands.md` à jour
