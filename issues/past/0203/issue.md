---
title: "Arbitrage : Démarrer, Arrêter, Remettre à zéro depuis la console ; place disque ; base de failles"
labels: [enhancement]
---
## Contexte
Reprise de D22.

Arbitrage tranché avant la mise en place des issues : le débat se lit dans le journal (`legacy/PLAN_AND_REVIEW.md` §8.2), la décision et sa raison dans `legacy/ARCHITECTURE_ET_DECISIONS.md` §4.2 ; la règle qui en résulte est dans la référence.

## Attendu
- [x] Décision prise : Quatre états (Arrêtée, Pause, Production, Test) ; Arrêter / Démarrer manuels (arrêt propre des VM, place rendue au Mac à chaque arrêt) ; Démarrer et fin d'installation en Pause (Production reprise après une coupure en Production) ; Production toujours par un geste ; Arrêter immédiat (travail coupé relancé en Production), « Arrêter et remettre à zéro » ; fermer la console ne change jamais rien ; tempo rapide automatique pendant un test, « Quitter le test », fin d'un test 5 min après ; démarrage annoncé par les gestes ; base de failles en mémoire ; accueil de console réorganisé ; IA locale non gérée
