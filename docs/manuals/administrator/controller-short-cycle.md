# Cycle court de développement des images MCA

Le cycle court de Day-0 reconstruit une image locale, met à jour son archive dans le cache hors ligne et la charge dans les nœuds du banc de test. Il ouvre ensuite une PR sur `infra-gitops` pour modifier la référence du rôle dans `mca/services/values-published.yaml`. La fusion par l'API Forgejo attend le succès d'`infra-check` sur le commit de la PR. Argo CD applique la révision fusionnée.

## Prérequis

- Contrôles Go du changement au vert.
- Cluster de test sain (`mca-platform platform diagnose`) et au moins 100 Go libres (`df -h /System/Volumes/Data`). En exploitation normale, l'administrateur publie ses changements par PR sur `infra-gitops`.

## Recharger une image

```bash
mca-platform day0 --reload controller
mca-platform day0 --verify
```

Sur le banc kiac, Day-0 compile les binaires du rôle. Sous Linux, il importe l’archive du kit préparé. Remplacez `controller` par `ci-tools`, `repair-node`, `ui-runner`, `renovate` ou `restore` selon le rôle modifié. `--reload-controller` est un alias pour le contrôleur. `mca-platform offline-images --only ROLE` permet de préparer uniquement l'archive et les métadonnées du kit.

Pour revenir à la référence précédente, ouvrez une PR de réversion sur `infra-gitops` et fusionnez-la après le succès d'`infra-check`.

## Suivre une PR de régression

```bash
mca-platform platform production
mca-platform projects test-pr demo-app --yes --watch --timeout 15m
```

La commande suit les nouveaux SHA et numéros de pipeline pendant la réparation. Elle affiche la fusion pendant l'attente de promotion, puis confirme le digest promu, indique que la promotion est couverte par une PR suivante ou rapporte l'échec. Ajoutez `--json` pour obtenir un objet par ligne à chaque changement d'état.
