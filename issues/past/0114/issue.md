---
title: Révoquer ou renouveler les secrets qui ont figuré dans l'historique git
labels: [security, wontfix]
---
## Contexte
Reprise de U3.

La purge des secrets de l'historique git est faite (MCA-109), mais un secret publié un jour doit être considéré comme compromis : la clé SSH `id_gitlan_com` et les anciens jetons doivent être révoqués ou renouvelés.

## Attendu
- [ ] Clé SSH `id_gitlan_com` supprimée sur gitlab.com et remplacée
- [ ] Anciens jetons et anciennes clés de l'environnement `k3d-forgejo` détruits ou régénérés, s'il existe encore
