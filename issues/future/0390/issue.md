---
title: "Corriger l'interblocage entre --finalize et le démarrage inachevé quand le jeton Woodpecker est absent"
labels: [bug]
---
## Contexte
Lorsqu'une plateforme MCA est redémarrée avant que la phase 2 (`mca-platform day0 --finalize` avec jeton Woodpecker) n'ait été exécutée, `.local/state/mca-state.json` conserve `demarrage_inacheve: true` parce que `mca-platform platform start` échoue à poser la Pause contrôleur (`POST /api/admin/platform-pause` renvoie HTTP 502 faute de `WOODPECKER_TOKEN` dans `mca-controller`). Dans cet état, lancer `mca-platform day0 --finalize` (ou `mca-platform setup` à l'étape finale) échoue immédiatement avant même de demander le jeton Woodpecker : le précontrôle de démarrage relance `mca-platform platform start` à cause de `demarrage_inacheve: true`, lequel échoue de nouveau sur le 502 Woodpecker et empêche `--finalize` de s'exécuter.

## Attendu
- [ ] Permettre à `mca-platform day0 --finalize` de s'exécuter pour enregistrer le jeton Woodpecker et finaliser la phase 2 lorsque `mca-cluster` et les services de base tournent déjà mais que `demarrage_inacheve` reste vrai uniquement faute de Pause contrôleur liée à l'absence de jeton Woodpecker
- [ ] Vérifier le comportement de `mca-platform platform start` et `mca-platform platform pause` quand le jeton Woodpecker est absent, afin d'éviter un cercle vicieux bloquant toute reprise via `mca-platform day0 --finalize` ou `mca-platform setup`
- [ ] Couvrir ce scénario d'interblocage par un test Go automatisé dans `code/internal/platform/` et mettre à jour la documentation concernée si nécessaire
