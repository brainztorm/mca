---
title: "Effacer et reprendre : tout effacer en une commande, garder les données de Forgejo, un seul dossier par cluster de test"
labels: [enhancement, question]
---
## Contexte
Partie de : MCA-149.

L'utilisateur a décidé le 01/11/2026 de garder une commande qui efface tout (décision 9.2, MCA-335) : `mca-platform reset all` désinstalle la plateforme, puis efface le dossier du projet en entier, rien n'est gardé ; les logiciels du Mac restent. Elle n'est jamais jouée en réel pour l'instant : *« on garde rien si on efface tout on efface tout … ce qui est supprimé c'est le dossier du projet. … Elle existe j'y reviendrai plus tard, mais on ne la teste pas. »*

Ce travail devait se faire dans MCA-313 ; l'utilisateur l'en a sorti le même jour. D'ici là, `mca-platform reset all` reste refusé.

L'agent qui a conçu la commande a ajouté seul une règle : refuser avant toute question si du travail non commité, non poussé ou mis de côté se trouve dans le dossier. L'utilisateur demande qu'un humain la revoie : elle est expliquée, avec ses options, dans `design.md` (question 12), avec la question de `mca-console` (question 10). Le plan initial est dans `plan.md`.

Regroupement du 07/11/2026, décidé par l'utilisateur (« 2.1 oui », question 2 du bilan du projet) : cette issue reprend MCA-149, MCA-314 et MCA-328, fermées comme doublons d'elle ; une case chacune à la fin d'« Attendu », le détail reste dans leur fil. Les cases qui précèdent sont celles de cette issue.

## Attendu
- [ ] Question 12 de `design.md` (refuser quand du travail non sauvegardé se trouve dans le dossier) tranchée par l'utilisateur, réponse citée dans le fil
- [ ] Question 10 de `design.md` (« Tout effacer » dans `mca-console` ?) tranchée par l'utilisateur, réponse citée dans le fil
- [ ] `mca-platform reset all`, après la confirmation où l'on tape le nom du cluster (`mca-cluster`), désinstalle la plateforme, puis efface le dossier du projet en entier et donne la commande de réinstallation (`git clone`, puis `mca-platform setup`) ; si la désinstallation échoue, le dossier n'est pas effacé ; les logiciels du Mac restent
- [ ] Ses tests Go ne lancent jamais la commande sur le vrai dépôt (dépôts jetables, témoin du vrai dépôt) et échouent sur l'ancien code ; la commande n'est jamais lancée en réel par un agent
- [ ] `mca-console` suit la réponse à la question 10
- [ ] Documents à jour (`docs/manuals/commands/all-commands.md`, `teardown.md`, `business-rules.md`, `cheatsheet.md`), et `AGENTS.md` §2 cite toujours `mca-platform reset platform|all` parmi les interdits
- [ ] `mca-check --all` vert
- [ ] MCA-149 : remise à zéro à trois niveaux : reste le niveau qui efface tout
- [ ] MCA-314 : sauvegarder Forgejo avant une désinstallation et le remettre dans la nouvelle installation
- [ ] MCA-328 : un seul dossier pilote le cluster de test du Mac Studio
