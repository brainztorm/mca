---
title: "Fiabiliser les contrôles locaux après fusion et en usage mono-Mac"
labels: [bug]
---
## Contexte
Suite de : MCA-325.

Suite de : MCA-373.

Après récupération des deux tickets fusionnés sur main, les contrôles du 17/11/2026 sur FastBookPro échouent au commit e3ca936c65c80aae546366b87fb0f3c4ea4d0574. Le statut sans VM dépasse sa limite avec le Studio connecté (10,67 s pour 3 s), puis déconnecté (9,12 s). Le second passage révèle aussi une erreur de lecture JSON dans le test de sortie Ctrl+Q. La déconnexion ne suffit donc pas à supprimer les échecs observés ; les causes restent à établir.

Le diagnostic local reste INCOMPLET : entrées /etc/hosts en retard et image du contrôleur différente du cache. Avec le Studio connecté, son dossier de travail est aussi sur un autre commit que le dépôt principal ; ces deux emplacements doivent être distingués. La vérification de plateforme annonce pourtant 27 contrôles réussis, avec réserves. Les résultats détaillés, leurs limites et les emplacements des preuves sont consignés dans research.md.

L'utilisateur demande un ticket regroupant tous ces soucis et garantissant aussi les tests de non-régression lorsqu'un seul Mac est présent. La création du ticket n'autorise pas encore son implémentation.

Les causes racines démontrées sur FastBookPro et MacStudio1 sont établies dans research.md ; les contrats et la décision d'arbitrage du 17/11/2026 validant l'option recommandée 1.1 sur les verdicts de diagnostic et de vérification figurent dans design.md, et le découpage prêt à exécuter par un agent d'exécution supervisé figure dans plan.md et supervision.md.

## Attendu
- [x] Établir les causes des deux échecs MCA-325, en distinguant comportement de production, défaut du banc de test, concurrence et environnement ; expliquer pourquoi les validations précédentes ne les avaient pas révélés
- [x] Le test de statut sans VM respecte son contrat de durée, Studio connecté comme absent, sans supprimer la couverture ni relever arbitrairement le seuil de 3 s ; toute évolution du contrat est soumise à décision explicite
- [x] Le test de sortie Ctrl+Q contrôle fiablement la fin du processus Python et l'absence de descendants survivants, sans lecture JSON incomplète ni masquage d'erreur
- [x] Le faux écart d’image du contrôleur est corrigé et la référence comparée distingue dépôt principal, atelier distant et plateforme déployée ; les écarts /etc/hosts et la dépendance au master débranché sont expliqués, restent visibles et sont conservés comme réserves d’environnement sur accord explicite de clôture, leur remise en état restant optionnelle
- [x] Les résultats de diagnose et --verify sont cohérents dans leur portée : distinguer réussite des contrôles exécutés, réserves, contrôles non relevés et état réellement complet ; aucun vert trompeur
- [x] Sur un seul Mac, sans liaison ni accès aux autres Mac, bin/check_all.sh termine vert avec les tests d'écran réellement exécutés ; les dépendances nécessaires sont préparées par le parcours du projet, sans environnement distant requis
- [x] En usage mono-Mac autonome, l'absence des pairs reste informative et ne provoque ni attente réseau indue, ni échec des tests, ni verdict INCOMPLET à elle seule ; les vrais écarts locaux restent visibles
- [x] Couvrir l'atelier local existant et le clone neuf isolé ; conserver les vérifications utiles au cas multi-Mac et prouver les correctifs par les tests pertinents, puis le contrôle automatique complet final
- [x] Documenter les causes, corrections, commandes reproductibles et preuves par machine/commit, ainsi que toute limite et toute modification temporaire de plateforme avec son rétablissement

- [x] Évaluer les échecs du passage sur MacStudio2 après réouverture et expliciter les limites des preuves ; sur décision de clôture de l'utilisateur, transférer le diagnostic restant des prérequis du banc vers MCA-376 et l'amélioration du parcours de préparation vers MCA-377, sans déclarer ces échecs résolus
