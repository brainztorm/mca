---
title: "Espace disque du Mac : instantanés locaux de Time Machine (réglage durable à étudier)"
labels: [duplicate]
---
## Contexte
Partie de : MCA-121.
Doublon de : MCA-69.

Espace disque du Mac : instantanés Time Machine locaux (**à étudier (réglage durable)**). Constat du 15/10 : 298 Go libres après suppression des instantanés → 182 Go quelques heures plus tard alors que les conteneurs n'occupent que ≈ 47 Go : 6 instantanés horaires (15:31 à 19:48) retiennent les blocs libérés par les VM (que `--trim-nodes` rend). L'exclusion du dossier `com.apple.container` de Time Machine ne les concerne pas. `--trim-nodes` et `--verify` affichent la commande ; réglage durable à étudier (amincir les instantanés locaux, `sudo tmutil thinlocalsnapshots`, ou supprimer les instantanés en fin de campagne)

## Attendu
- [ ] Décidé avec l'utilisateur
- [ ] Réalisé
