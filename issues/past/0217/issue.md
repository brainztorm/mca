---
title: "Arbitrage : Déployer une PR qui ne corrige qu'une partie des failles (« mode dégradé ») : garder la règle « OSV progressif » ?"
labels: [security]
---
## Contexte
Reprise de D25.

Arbitrage tranché avant la mise en place des issues : le débat (situation, options, conséquences, recommandation) se lit dans `legacy/ARBITRAGES_2026-10-29.md`, la décision et sa raison dans `legacy/ARCHITECTURE_ET_DECISIONS.md` §4.2 ; la règle qui en résulte est dans la référence.

## Attendu
- [x] Décision prise : A + C — chaque PR part dès qu'elle est prête ; toute faille corrigeable trouvée (par Renovate ou par la plateforme) reçoit aussitôt sa PR
