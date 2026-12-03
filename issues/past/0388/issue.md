---
title: Mettre à jour la documentation du dépôt après l'audit du 22/11/2026
labels: [documentation]
---
## Contexte
À la suite de la vérification de synchronisation avec GitHub (`main` aligné sur `origin/main` au commit `439a59e5`), un audit complet des 51 documents Markdown actifs du dépôt (hors `legacy/`, `issues/`, `.local/` et `skills/`) a relevé 14 écarts factuels classés en trois catégories : procédures erronées ou contradictoires (A), texte tronqué et chiffres ou commentaires périmés (B), et formulations au futur devenues livrées, inventaires incomplets ou renvois de section antérieurs à MCA-308 (C).

L'utilisateur a retenu l'option 1.1 : ouvrir cette issue dédiée, planifier d'abord l'ensemble des corrections A, B et C (`plan.md` et `supervision.md`), puis, après accord explicite sur le plan, exécuter la remise à niveau sur une branche dédiée `mca-388-mise-a-jour-documentation` car deux documents lus par le code (`docs/manuals/commands/all-commands.md` et `docs/testing/acceptance/user-acceptance-plan.md`), le catalogue `docs/manuals/administrator/diagnostics.md` et les commentaires de `config/mca.env` sont touchés.

## Attendu
- [x] Les cinq écarts de catégorie A (contrats de projets par PR sur `infra-gitops`, `--governance-follow` entre deux Mac, entrée `MCA_LAN_COMPUTERS` du peer GitOps, portée de `--reload-controller`, `curl -m 15` sur `.local`) sont corrigés dans tous les documents concernés.
- [x] Les cinq écarts de catégorie B (phrase tronquée de `docs/vision.md`, durées mesurées de `bin/check_all.sh`, comptage 23 images par défaut / 21 avec `BUILD_UI_RUNNER=0`, seuil disque 50 Go, commentaires et renvois réseau local pré-MCA-381) sont corrigés.
- [x] Les quatre écarts de catégorie C (formulations au futur livrées, cycle court et `--governance-switch`, inventaires incomplets dans `docs/architecture/inventory.md` et `docs/testing/strategy.md`, anciens numéros de section et numérotation) sont corrigés.
- [x] Le skill `.claude/skills/controller-short-cycle/SKILL.md` est aligné sur `docs/manuals/administrator/controller-short-cycle.md` et commité sur `main` conformément aux règles de commit des skills.
- [x] `python3 code/mca/tools/check_project_rules.py` rend `RÈGLES DU PROJET : CONFORMES` (code 0) et `bin/check_all.sh` complet rend `TOUS LES CONTRÔLES SONT VERTS` (code 0) sur la branche `mca-388-mise-a-jour-documentation` avant toute proposition de fusion.
