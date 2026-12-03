---
title: "Préparer la publication sur GitHub : vérifier l'historique git (secrets, dumps), décider s'il faut le réinitialiser"
labels: [security, wontfix]
---
## Contexte
Avant de publier le dépôt sur GitHub, il faut savoir ce que contient son historique git : des secrets y ont figuré (purgés, MCA-109 ; à révoquer, MCA-114), ainsi que des dumps et des archives (retirés, MCA-115). Il faut vérifier qu'il n'en reste rien, puis décider s'il faut réinitialiser l'historique.

Conséquence à peser : l'historique git fait le lien entre les anciennes références de chaque issue (ligne « Reprise de ») et les commits ; s'il est réinitialisé, les archives de `legacy/` deviennent la seule trace détaillée du travail passé.

## Attendu
- [ ] Historique vérifié (secrets, dumps, archives, fichiers volumineux), résultat noté dans le fil
- [ ] Décision de l'utilisateur : garder ou réinitialiser l'historique
