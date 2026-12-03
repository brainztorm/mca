# Cycle court de développement du contrôleur

Ce document décrit l'outil de développement permettant de rendre rapidement effective une modification du contrôleur Go (`mca-controller`) sur le cluster de test `mca-cluster`.

> **Rappel (`AGENTS.md` règle n° 4, R12)** : ce cycle court est un outil de développement sur banc de test. En exploitation normale, une plateforme est administrée via Pull Request sur son dépôt `infra-gitops`.

---

## 1. Prérequis

- Contrôles automatiques verts (`mca-check --all`) ;
- Cluster de test sain (`mca-platform platform diagnose`) et ≥ 100 Go libres (`df -h /System/Volumes/Data`).

---

## 2. Reconstruire et recharger le contrôleur

```bash
go -C code run ./cmd/mca-build -images-only
mca-platform offline-images --only controller
mca-platform day0 --reload-controller
mca-platform day0 --verify
```

Attendu : `EXIT=0` et `Verdict : GO`.

---

## 3. Si les manifestes `infra-gitops` du banc ont aussi changé

Uniquement sur banc de test et après accord explicite (efface l'historique du dépôt `infra-gitops` dans Forgejo) :

```bash
CONFIRM_REINSTALL_INFRA=mca-cluster mca-platform day0 --reinstall-infra-repo
mca-platform day0 --verify
```

---

## 4. Preuve rapide de la boucle MCO/MCS

```bash
mca-platform platform production
mca-platform projects test-pr demo-app --yes --json
```
