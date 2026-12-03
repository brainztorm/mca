---
title: "Arbitrage : Reconnaître tout de suite une PR qui corrige une faille, quel que soit son auteur"
labels: [security]
---
## Contexte
Reprise de D29.

Arbitrage tranché avant la mise en place des issues : le débat (situation, options, conséquences, recommandation) se lit dans `legacy/ARBITRAGES_2026-10-29.md`, la décision et sa raison dans `legacy/ARCHITECTURE_ET_DECISIONS.md` §4.2 ; la règle qui en résulte est dans la référence.

## Attendu
- [x] Décision prise : L'étiquette `security` posée par celui qui sait, la CI pour le reste — toute PR créée à cause d'une faille porte `security` dès sa création (Renovate, plateforme via MCA-231) ; un développeur qui pose `security` a une PR prioritaire ; quand personne ne sait, la CI le découvre et la plateforme étiquette la PR ; aucune étiquette retirée ; options 1 et 2 non retenues, option 3 non discutée
