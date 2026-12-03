---
title: Terminer la ré-écriture des tests/recettes/UAT en GO
labels: [enhancement, duplicate]
---
## Contexte
Doublon de : MCA-389.

MCA-389 écrit une version Go de MCA qui peut remplacer la version Python et Bash, sauf la partie « Tests » de la console. Une décision de l'utilisateur du 2026-11-25 (question 24 d'MCA-389) l'a sortie du périmètre : tout code Python ou Bash qui ne sert qu'à cette partie ne s'y convertit pas en Go. Cette issue termine ce travail : elle porte en Go les tests, les recettes et les Quick Start UAT de la console, avec ce qui ne sert qu'à eux.

Tant que ce portage n'est pas fait, la version Python reste nécessaire pour jouer un test, et elle ne peut pas être supprimée. Ses tests entrent dans le conteneur du contrôleur et y lancent du Python. Ce portage rend possible le but de départ d'MCA-389 : supprimer, du jour au lendemain, tout le code Python et Bash écrit pour MCA, la version Go couvrant le même périmètre.

Périmètre : la liste « Exclu » de `tests-perimeter.md` d'MCA-389, §1.
- La page « Tests » de la console, avec ses onze démonstrations et recettes rapides et les scénarios du plan de recette, et les entrées « Quitter le test », « Remettre les tests à zéro » et « Retirer le test GitOps ».
- La commande `recette ID`, le moteur et le déroulé des scénarios.
- Les commandes du kit de recette qui ne servent qu'aux tests, les projets de démonstration et leurs pilotes.
- Le tempo des tests (`bin/pace_mca.sh`), la remise à zéro de recette et le changement de démonstration (`bin/switch_mca.sh`).
- Les seize contrats C-072, C-073, C-078, C-090, C-093, C-094, C-096 à C-101, C-116, C-123, C-149 et C-150, dont le texte est dans `contracts.md` d'MCA-389, et la partie de test des contrats mixtes (C-039, C-040, C-051, C-052, C-056, C-059, C-070, C-071, C-074, C-076, C-077, C-079, C-091, C-092, C-095, C-115, C-119, C-122, C-124, C-143 et C-145).
- Le pas à pas de la gouvernance, les fenêtres pilotées, le jeton de la plateforme GitOps de test et l'exception de la démonstration publique dans le contrôleur.
- Les commandes et entrées de remise à zéro des tests : MCA-389 porte la remise à zéro pour l'arrêt seulement (sa décision 27.1).
- La campagne `clone-mca62` et les trois outils des agents (`outils_agent.sh`, `governance_scenario.sh`, `bench_check.sh`) : MCA-389 a décidé de ne pas les porter (questions 22 et 23). Leur sort se décide au début de cette issue.

Code Go déjà écrit. Avant la décision 24, des sessions d'MCA-389 ont traduit une partie de ce périmètre. Sur décision de l'utilisateur (question 25 d'MCA-389, option 2), ce code est gardé et relié à cette issue par la branche `mca-404-tests-go`, créée à `347fe833`, tête de `mca-389-tube-migration` le 2026-11-25. Il comprend environ 8 100 lignes, tests compris, pour le moteur de scénarios de la console : `chapitres.go`, `conditions.go`, `deroule.go`, `fil.go`, `moteur.go` et `scenario.go`, dans `code/internal/console/`. Il comprend aussi environ 13 700 lignes pour le kit de recette, dont des morceaux qui restent à MCA-389 : `code/internal/acceptance/` et `code/cmd/mca-acceptance/`. Ce code n'est ni testé, ni reçu, ni garanti : MCA-389 ne le reçoit pas. Les cas du banc déjà écrits pour ces contrats restent dans la branche d'MCA-389, non joués.

Prérequis : la version Go d'MCA-389 reçue. Les tests portés pilotent ses commandes, son contrôleur et ses agents. La méthode est celle d'MCA-389 : contrats boîte noire, banc de comparaison contre la version Python intacte, réception sur tout le banc figé. Tout test sous Linux se fait avec Apple `container` seul, sauf dérogation de l'utilisateur (`AGENTS.md` §3).

## Attendu
- [ ] Le périmètre est figé au début de l'issue, à partir de `tests-perimeter.md` d'MCA-389, avec le sort de la campagne `clone-mca62` et des trois outils des agents.
- [ ] Chaque contrat du périmètre a ses cas de comportement contre la référence Python, et le banc les reçoit sur la version Go.
- [ ] Le code Go de la branche `mca-404-tests-go` est repris ou remplacé, et rien n'en est livré sans réception.
- [ ] La console Go a sa page « Tests ». Chaque démonstration, recette rapide et scénario se joue de « Lancer » à « Quitter le test » avec la console Go, avec les mêmes verdicts que la console Python.
- [ ] Les deux consoles sont interchangeables pour un test complet, dans les deux sens, sans geste entre deux.
- [ ] Une copie du projet sans aucun fichier Python, Bash ni Ruby de MCA joue les tests et les recettes avec la version Go seule.
