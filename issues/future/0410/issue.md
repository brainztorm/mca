---
title: Prouver en réel les contrôles d'interface navigateur et inspection IA sur MCA
labels: [enhancement]
---
## Contexte
Ticket créé selon la décision 14.2 du plan v2 de MCA-408 (suivi dans MCA-409) : le contrat livré par défaut de `demo-app` sur MCA garde les contrôles d'interface désactivés pour le premier parcours de qualification MCO/MCS, tandis que les binaires Go (`mca-worker-ui`, `mca-ui-test`, `mca-ci-step`) et l'image `local/mca-worker-ui` (Playwright et OpenHands) restent construits et livrés.

Ce ticket porte la preuve réelle de bout en bout des contrôles d'interface navigateur (`fixed` Playwright) et de l'inspection IA (`ai` parcours via `mca-worker-ui`) sur une préproduction réelle de `demo-app` dans `mca-cluster`, avant rétablissement du contrat livré par défaut.

## Attendu
- [ ] Activer temporairement le bloc `ui` (`fixed` Playwright et `ai` parcours) dans le contrat de `demo-app` via `infra-gitops` sur `mca-cluster`
- [ ] Lancer une PR de test sur `demo-app` (par exemple via `mca-platform projects test-pr demo-app --yes`)
- [ ] Observer sur une même préproduction l'exécution verte de `playwright-fixed` et le verdict de `ui-agent-request` (`mca-worker-ui`)
- [ ] Consigner dans le fil les preuves réelles datées et rattachées au banc (machine `scutil --get LocalHostName`, cluster `mca-cluster`, SHA du commit MCA, numéro de PR, identifiant de pipeline, digest d'image et verdicts complets)
- [ ] Rétablir le contrat livré par défaut de `demo-app` dans `infra-gitops` et vérifier l'état propre du banc (`mca-platform day0 --verify` → `EXIT=0`)
