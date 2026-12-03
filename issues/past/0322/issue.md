---
title: Avant de reprendre une issue, chercher sa branche et y travailler
labels: [documentation]
---
## Contexte
Le 31/10/2026, en reprenant MCA-310, l'agent n'a lu que `main` ; la suite de la spec était sur la branche `mca-310-spec`, pas encore fusionnée. Il a reposé des questions déjà tranchées (fréquence des preuves, écart de version, copie des images, hébergement du dépôt) et commité sur `main` une revue périmée (`a5df1b1`), alors que le fil d'MCA-315 citait cette branche. Après la réparation de `main`, il est resté sur `main` au lieu de passer sur la branche que l'utilisateur lui demandait.

Règle de l'utilisateur : avant de reprendre une issue, chercher sa branche ; si elle en a une, on la lit et on y travaille, prise de notes comprise, jamais sur `main`.

## Attendu
- [x] Règle écrite dans `AGENTS.md` §1 (ligne « Commit et push ») et dans les skills `commit-and-push` et `issue-workflow`
- [x] Revue périmée annulée sur `main` (`f59fada`) et branche `mca-310-spec` fusionnée dans `main` sur l'accord de l'utilisateur (`b8dde00`)
- [x] Modifications d'audit d'MCA-310 non commitées retirées de `main`, sur ordre de l'utilisateur
