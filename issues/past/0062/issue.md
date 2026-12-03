---
title: "Phase 2 : tests d'interface (Playwright, inspection par l'IA) et navigateur dans l'image de réparation"
labels: [enhancement]
---
## Contexte
Reprise de T13, F7, RF-3 et F29.

Phase 2 du projet, reportée par la décision MCA-94 : les tests d'interface (Playwright et inspection par l'IA) sont désactivés en phase 1, leur code est conservé et testé. Réactiver la phase 2 demande notamment le navigateur dans l'image de réparation, pour que l'IA puisse lancer elle-même un test d'interface avant de proposer son correctif (aujourd'hui elle répare « à l'aveugle »).

Règle de la phase 2 : l'interface est tolérée si les tests unitaires passent et que l'application démarre.

Le rapport de l'agent d'interface parfois jugé absent a un correctif déployé, jamais revu en réel.

## Attendu
- [x] Partie 1 de l'ancienne tâche : invite de réparation adaptée à l'étape qui a échoué
- [x] Premier jalon : un Quick Start UAT autonome dans la page Tests de la console ouvre une fenêtre Chromium dédiée et montre l'IA locale piloter `demo-app` avec Playwright. Le cas normal et le cas de régression démontrent le résultat du test d'interface en complément des tests applicatifs.
- [x] Le Quick Start publie les assertions Playwright, le constat de l'IA et la capture jointe dans une issue du Forgejo de la plateforme, conformément à R4. La console indique le lien de l'issue et signale une publication incomplète.
- [x] Décision de l'utilisateur de lancer la phase 2
- [x] Navigateur dans l'image de réparation : taille mesurée d'abord, puis image, contrat, worker et tests
- [x] Scénarios d'interface rejoués en réel, dont le rapport de l'agent d'interface jugé absent
