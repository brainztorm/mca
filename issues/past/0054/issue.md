---
title: Restreindre à nouveau l'accès aux secrets Woodpecker registry_token et mca_api_token
labels: [enhancement, security, duplicate]
---
## Contexte
Reprise de R1.
Doublon de : MCA-334.

- **Situation actuelle** : les secrets sont créés avec `images: []` (`set_wp_secret`, appelé par `finalize`). Cela veut dire « aucune restriction d'image » : n'importe quel pipeline des dépôts activés peut lire ces secrets.
- **Pourquoi c'est ainsi** : la restriction par image (par exemple `ghcr.io/osscontainertools/kaniko`) est incompatible avec les étapes qui utilisent `commands:` (c'est le cas du `MCA_PRELUDE` de `mca_core.py`) : Woodpecker refuse alors d'injecter le secret. C'est le défaut corrigé en MCA-5 (3).
- **Risque** : un pipeline malveillant ou erroné pourrait lire le token du registre ou le token de l'API MCA. Le risque est limité tant que seuls des dépôts de confiance sont activés, mais il ne l'est plus par construction.
- **Pistes** : (a) n'exposer chaque secret qu'aux étapes qui en ont besoin, en utilisant `from_secret` dans une étape dédiée sans `commands:` ; (b) restreindre par événement et par dépôt plutôt que par image (les secrets de dépôt plutôt que globaux) ; (c) vérifier ce que permet la version de Woodpecker installée avant de choisir.
- **Message affiché par `finalize`** : corrigé (il ne dit plus « restreints par image »).

## Attendu
- [ ] Décidé avec l'utilisateur
- [ ] Réalisé et testé
