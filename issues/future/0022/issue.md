---
title: "Preuves réelles restantes : tests neutralisés, mise à jour aux tests cassés, correctif de plus de 24 h"
labels: [enhancement]
---
## Contexte
Reprise de B12.

Le rejet d'un diff de l'IA qui neutralise des tests n'a jamais été vu en réel : il faudrait que l'agent propose lui-même un tel diff. Le contrôle est prouvé au niveau de `mca-controller` par trois tests d'intégration (`it.skip`, `process.exit(0)`, `npm test || true` dans un fichier autorisé) : la route `/api/worker/patch` répond 422 « neutralisation suspecte », la PR est escaladée et aucun commit n'est publié.

Regroupement du 07/11/2026, décidé par l'utilisateur (« 2.1 oui », question 2 du bilan du projet) : cette issue reprend MCA-144 et MCA-145, fermées comme doublons d'elle ; une case chacune à la fin d'« Attendu », le détail reste dans leur fil. Les cases qui précèdent sont celles de cette issue.

## Attendu
- [ ] Rejet observé en réel sur `mca-cluster`
- [ ] MCA-144 : une mise à jour de sécurité dont les tests restent cassés n'est jamais déployée
- [ ] MCA-145 : un correctif disponible depuis plus de 24 h devient prioritaire
