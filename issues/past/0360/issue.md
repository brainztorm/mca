---
title: Intégrer les cinq travaux de la nuit et nettoyer les branches fusionnées
labels: [enhancement]
---
## Contexte
L'utilisateur demande de mettre le Forgejo du Mac Studio 2 à jour depuis les références récentes conservées sur le MacBook, de vérifier l'utilité des sept branches déjà fusionnées, puis de réunir MCA-253, MCA-273, MCA-287, MCA-288 et MCA-358 avec main sur une nouvelle branche et de rejouer les tests. MCA-354 appartient à un autre agent et reste exclue de cette intégration.

## Attendu
- [x] Les six branches récentes, y compris MCA-359, sont disponibles sur le Forgejo du Mac Studio 2
- [x] Les branches entièrement fusionnées sont examinées ; seules celles devenues inutiles sont supprimées et les incertitudes soumises à l'utilisateur
- [x] La nouvelle branche contient main et les cinq travaux autorisés, avec leurs historiques et leurs documents
- [x] Le contrôle complet est vert sur les sources intégrées, sans neutralisation de test
- [x] Le résultat et les éventuelles limites sont consignés, commités et poussés ; MCA-354 et main restent inchangées
