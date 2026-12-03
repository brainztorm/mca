---
title: "Vérifier la sauvegarde de Forgejo : forgejo-dump.zip ne fait que 450 octets"
labels: [bug]
---
## Contexte
La sauvegarde de Forgejo `forgejo-dump.zip`, à la racine du projet (aujourd'hui `.local/backups/`), ne fait que 450 octets : elle ne peut pas contenir les dépôts. Il faut savoir d'où elle vient, si `dump.sh` produit aujourd'hui une sauvegarde complète, et si une restauration à partir d'elle serait possible.

## Attendu
- [x] Origine et contenu de `forgejo-dump.zip` établis, sans l'ouvrir s'il peut contenir un secret (sans objet : fichier jeté sur décision de l'utilisateur, voir le fil)
- [x] Une sauvegarde prise par `dump.sh` vérifiée complète sur le cluster de test
