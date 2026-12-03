---
title: Version rapide mains libres du Quick Start MCA MCS + interface avec ouverture automatique des pages
labels: [enhancement]
---
## Contexte
Lors des démonstrations en direct, l'utilisateur souhaite lancer une démonstration accélérée et sans interaction de MCA MCS avec la partie interface (`demo-mcs-ui`), en laissant la console ouvrir automatiquement un nouvel onglet de navigateur à chaque modification notable afin d'observer le déroulement puis de revenir sur les états précédents sans rechargement automatique, et pouvoir relancer facilement la démonstration autant de fois que voulu.

Il demande également de renommer le titre de l'entrée MCA MCS existante (`quick-start`) en remplaçant « la raison d'être du projet » par « Mise en Condition de Sécurité automatique », et de placer la nouvelle entrée de démonstration rapide en **3e position** du menu Tests (`quick-start-mcs-ui-rapide` — « Recette rapide MCA MCS + interface (version rapide) »), après les démonstrations rapides graphiques MCA GitOps sur un Mac (MCA-393) et sur deux Mac LAN (MCA-394).

La conception arrêtée (dont l'option 5.1 retenue pour la fin de parcours) figure dans `design.md`, le plan d'implémentation détaillé dans `plan.md` et son découpage en lots d'exécution dans `supervision.md`.

## Attendu
- [x] L'entrée « Recette rapide MCA MCS / Quick Start UAT » (`quick-start`) affiche « Mise en Condition de Sécurité automatique » à la place de « la raison d'être du projet » dans le scénario, la console, la documentation et les tests associés.
- [x] Une nouvelle entrée « Recette rapide MCA MCS + interface (version rapide) » (`quick-start-mcs-ui-rapide`) apparaît en **3e position** dans l'écran Tests de la console (après les deux démonstrations GitOps rapides, avant la première recette complète `quick-start-gitops`), sans modifier le scénario complet existant `quick-start-mcs-ui`.
- [x] Une fois lancée, la démonstration rapide enchaîne sans aucune question ni pause bloquante tout le cœur MCA MCS + interface sur `demo-mcs-ui` (détection de dette, PR de sécurité Renovate, échec tests unitaires, 1re correction IA, échec Playwright, 2e correction IA, validation complète, fusion, mise en production, retrait de `marked` de la dette, puis preuve visuelle Chromium et rapport Forgejo).
- [x] La console ouvre automatiquement un nouvel onglet de navigateur à chaque étape ou modification clé dans le profil persistant de la plateforme (`.local/navigateurs/<plateforme>/`, jamais effacé par la console, pour garder d'une démonstration à l'autre les connexions à Forgejo, Woodpecker et SonarQube), sans jamais rafraîchir ni écraser les onglets précédents.
- [x] En fin de démonstration rapide (option 5.1), la console remet automatiquement les délais normaux et passe la plateforme en Pause sans effacer `demo-mcs-ui` ni fermer les onglets, laisse la relance directe possible après `Échap`, et garde le bouton « Quitter le test » actif pour retirer `demo-mcs-ui` avant de basculer vers MCA GitOps.
- [x] Les tests automatiques (`bin/check_all.sh`), les règles du projet (`python3 code/mca/tools/check_project_rules.py`) et la documentation de référence (`docs/manuals/commands/all-commands.md`, `docs/testing/acceptance/user-acceptance-plan.md`, `docs/manuals/commands/cheatsheet.md`, `docs/architecture/overview.md`, `docs/manuals/administrator/installation.md`) sont mis à jour et verts.
