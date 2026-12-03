---
title: Initialiser et qualifier le projet MCA en Go mono-plateforme
labels: [enhancement]
---
## Contexte

Ce ticket suit l'exécution du plan v2 de séparation du projet autonome MCA (Maintien en Condition Opérationnelle et de Sécurité des applications, 100 % Go, mono-plateforme avec Argo CD, hors gouvernance multi-plateforme), dérivé d'un clone local du dépôt MCA au commit `80e7fdee`. Les spécifications exécutables et le découpage en lots figurent dans `plan.md` et `supervision.md`.

Le chantier L1 à L7c s'exécute exclusivement en local dans `/Users/fire/code/projects/arm/mca` sur la branche `mca-409-separation`, sans remote `origin`, sans modification du dépôt MCA ni du cluster `mca-cluster`. La publication sur GitHub fait l'objet du lot L8 sur accord explicite de l'utilisateur.

## Attendu

- [x] Lot L1 : cloner localement MCA sans remote `origin` sur `mca-409-separation`, créer le ticket fondateur avec `plan.md` et `supervision.md` v2, cloner `.local/go-cache` par APFS, purger le code Python, Bash, Ruby, `legacy/`, `.zed/`, la Couche 3, les paquets gelés et `fastenv`, renommer `code/go.mod` et les 14 dossiers `code/cmd/mca-*`.
- [x] Lot L2 : implémenter `mca-ci-step` (12 sous-commandes) et son `Dockerfile`, réécrire les pipelines CI sans `prelude.go`, renommer le cœur MCA et retirer `DemoHold` en conservant la Pause.
- [x] Lot L3a : épurer `day0`, `ops` et `hostsfile` de la Couche 3, `fastenv`, mode « EN TEST » et mode accéléré, convertir `RenderNetpolTestJob` et les mentions `bin/*.sh`, passer les options CLI en anglais et valider par `go vet` et `go test -race`.
- [x] Lot L3b : adapter `code/gitops/` (`mca/services`), `config/`, `code/demo-app/`, `mca-build`, `mca-tools` et `code/internal/platform/projects/` (dont `test-pr`), puis valider par `go vet`, `go test -race` et `helm template`.
- [x] Lot L4a : scinder `mca-console` en relocalisant les symboles partagés, retirer la page Tests et les fonctions LAN, réécrire `code/internal/console/commands.toml` 100 % Go et valider par `go vet` et `go test -race`.
- [x] Lot L4b : finaliser `mca-check` 100 % Go, adapter `check-project-rules` à MCA, supprimer toutes les exclusions de `code/.golangci.yml` et obtenir `go vet`, `go test -race` et `golangci-lint run` 100 % verts sur tout `code/`.
- [x] Lot L5 : trier les tickets (`present/`, `future/`, `past/`), fusionner la reprise IA en Go dans `0123`, convertir le préfixe en `MCA-n`, créer `MCA-410` et valider `check-project-rules`.
- [x] Lot L6 : renommer et nettoyer la documentation vivante, les règles et les skills (`README.md`, `AGENTS.md`, `PROJECT_RULES.md`, `docs/`, `.claude/`) et obtenir `mca-check --all` vert.
- [x] Lot L7a : compiler hors ligne les 15 binaires Go sur 3 cibles, construire les 7 images Go `linux/arm64` et vérifier `mca-platform setup --check` et `offline-images --check`.
- [x] Lot L7b : vérifier la cohabitation en lecture seule avec MCA, installer et qualifier le cluster neuf `mca-cluster` (`day0 --verify` et `mca-console --verify` en `EXIT=0`).
- [x] Lot L7c : produire la preuve réelle MCO/MCS complète sur `demo-app` via `mca-platform projects test-pr` jusqu'à la promotion en production et valider `mca-check --all`.
- [x] Lot L8 : clore le chantier sur accord explicite de l'utilisateur par une branche orpheline `main` unique et préparer la publication sur le dépôt public MCA.
