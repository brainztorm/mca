---
name: controller-short-cycle
description: Rend une modification du contrôleur ou d'une image Go effective sur le cluster de test MCA par reconstruction d'image et redéploiement (outil de développement).
---
# Itérer sur le cluster de test MCA

Outil de développement de MCA, sur le cluster de test `mca-cluster` ; en exploitation normale, l'administrateur passe par le dépôt `infra-gitops` (règle n° 4 et R12).

1. Avant le cycle : skill `cluster-health`, contrôles Go verts (`mca-check --all`), sources commitées, au moins 100 Go libres (`df -h /System/Volumes/Data`).
2. Reconstruire l'image Go locale (contrôleur ou l'ensemble des 7 images `linux/arm64`) :
   ```bash
   go -C code run ./cmd/mca-build -images-only
   mca-platform offline-images --only controller
   ```
   (Ou `mca-platform offline-images` si plusieurs images ont changé.)
3. Charger la nouvelle image dans le cluster et redémarrer le contrôleur :
   ```bash
   mca-platform day0 --reload-controller
   ```
   Si les manifestes GitOps d'infrastructure ont aussi changé et nécessitent une réinitialisation complète du dépôt `infra-gitops` sur le banc de test :
   ```bash
   CONFIRM_REINSTALL_INFRA=mca-cluster mca-platform day0 --reinstall-infra-repo
   ```
   *(Outil destructif sur l'historique du dépôt `infra-gitops` : uniquement sur accord explicite.)*
4. Vérifier la conformité :
   ```bash
   mca-platform day0 --verify
   ```
   Attendu : `EXIT=0` et `Verdict : GO`.
5. Pour prouver la boucle MCO/MCS sur l'application de démonstration :
   ```bash
   mca-platform projects test-pr demo-app --yes --json
   ```
   Consigner commandes, PR, digest et résultats dans le fil de l'issue (`comments.md`).

Manuel détaillé : `docs/manuals/administrator/controller-short-cycle.md`.
