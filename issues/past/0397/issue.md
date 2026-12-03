---
title: Rendre les échecs et les actions de vérification immédiatement visibles
labels: [enhancement]
---
## Contexte
Le verdict de la vérification de plateforme renvoie à une rubrique plus haut dans le journal. Un message informatif sur le pare-feu peut attirer l’attention avant la cause réelle. Quand deux images locales sont anciennes, la commande proposée demande ensuite une confirmation GitOps dont le rapport ne parle pas.

## Attendu
- [x] Le rapport final affiche chaque échec en rouge dans la console et indique immédiatement l’action à faire.
- [x] Le contrôle des images distingue des sources modifiées d’une archive périmée et annonce la confirmation GitOps.
- [x] Le détail facultatif du pare-feu reste accessible dans le contrôle réseau dédié.
- [x] Les scénarios de la console retrouvent la cause et l’action. Les codes de sortie sont conservés.
