---
title: Soumettre à l'utilisateur la liste des versions épinglées de MCA à arbitrer
labels: [enhancement]
---
## Contexte
Reprise de C4.

Des versions de composants tiers sont épinglées dans MCA (`config/downloads.txt`, `code/cmd/*/Dockerfile`, `code/gitops/`) et pourraient être mises à jour ; rien ne change sans l'accord de l'utilisateur. Liste à lui soumettre : Renovate, Argo CD et son chart, Node 20, Alpine 3.19, `bitnamilegacy/postgresql`, Woodpecker et son chart, OpenHands, Playwright et la version Go du module.

## Attendu
- [ ] Liste à jour soumise à l'utilisateur, avec pour chaque version ce que change sa mise à jour
- [ ] Une issue par mise à jour qu'il décide
