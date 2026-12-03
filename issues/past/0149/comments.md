## 2026-10-19 17:05 — Claude (Opus 5.5, exécution)
Tâche : MCA-149 (demande de l'utilisateur), MCA-148. Nouveau `remise_a_zero_mca.sh` (`recette`, `plateforme`, `tout`) ; `recette_mca.sh` : `recette_traces`, `remise_a_zero`, sous-commande `remise-a-zero`, aide complète ; `test_recette_helpers.sh` §6 ter/quater ; `check_all.sh` (nouveau script dans `SCRIPTS`). Documentation : `docs/testing/acceptance/user-acceptance-plan.md` (reprise avant l'étape 0, étape 8 en deux commandes, règle 4, kit, INST-6, dépannage, en-tête), `docs/manuals/administrator/` (Quick Start « Remettre à zéro », §2 niveaux de destruction, §6, §9.1), `docs/manuals/commands/cheatsheet.md` (§7 identifiants par défaut, §8, §11), `README.md`, `legacy/readme_mca.md`, `AGENTS.md` (§2 interdits, §4), `legacy/ARCHITECTURE_ET_DECISIONS.md` (MCA-148).

Vérifications : `./test_recette_helpers.sh` → RÉUSSISSENT (scripts factices : les vrais teardown/Day-0 ne sont jamais appelés) ; **réel** : `./recette_mca.sh projet ajouter demo-vuln` (33 s), puis `./remise_a_zero_mca.sh recette` 16:43:24 → 16:43:42, EXIT=0 (demo-vuln détecté par contrat, dépôt, base GitOps, projet validé → retiré ; demo-break absent ; pannes : rien ; tempo off) ; `git status` sans bloc de recette ; `--verify` EXIT=0 sans « ÉCHECS ». `./check_all.sh` vert.

Résultat : `plateforme` et `tout` non lancés (destructifs, MCA-92) : preuve réelle à la charge de l'utilisateur.

## 2026-10-19 17:45 — Claude (Opus 5.5, exécution)
Tâche : MCA-149 (suite, demandes de l'utilisateur). `recette_mca.sh` : `panne etat` réécrit en clair (« ✔ normal » / « ⚠ COUPÉ », composant, scénario qui s'en sert, verdict final), titre « pannes simulées » dans la remise à zéro, message de fin « Quick Start ou scénario de votre choix » ; tests adaptés (`test_recette_helpers.sh`, `test_recette_etat.py`). `docs/testing/acceptance/user-acceptance-plan.md` : encadré « Remettre à zéro avant de commencer (ou avant n'importe quel test) » formulé comme demandé ; chapitres 0 à 7 réécrits pour un lecteur humain (pour chaque scénario : « En une phrase », « Pourquoi ce test compte », repères, étapes numérotées, « Ce que vous devez voir », cases « C'est réussi quand », remise en état), nouvelle rubrique « Comment lire un scénario », introduction de chaque chapitre ; « Déjà joué par l'agent » mis à jour avec les résultats de MCA-121 (SEC-2 n'est plus « non prouvé ») ; étapes ajoutées là où elles manquaient (SEC-4, SEC-6, SEC-10, SEC-11, PANNE-4) ; renvoi `mca_controller.py:944` → `:1017` ; fin de campagne par `remise_a_zero_mca.sh recette`. Aucune condition de fin retirée.

Vérifications : `./test_recette_helpers.sh` et `test_recette_etat` verts ; réel : `./recette_mca.sh panne etat` et `./remise_a_zero_mca.sh recette` (EXIT=0, sortie conforme au plan) ; `./check_all.sh` vert.

## 2026-10-19 18:40 — Claude (Opus 5.5)
Tâche : Fin de session. Parenthèse en trop corrigée (Quick Start 5.2) ; `./remise_a_zero_mca.sh recette` : demo-break retiré, aucune panne, tempo off.

Vérifications : RZ EXIT=0, `./check_all.sh` vert, `git status` propre.

Résultat : Restent : MCA-155, MCA-149 (plateforme réelle), MCA-158.

## 2026-10-30 14:50 — Claude (Opus 5.5, reprise)
Fiche d'origine, telle qu'au moment de la reprise :

**MCA-149 — Remise à zéro en une commande, à trois niveaux (demande de l'utilisateur, 19/10/2026) — `EN COURS` (niveau `acceptance` — ex-`recette` — prouvé en réel ; `platform` et `all` — ex-`plateforme` et `tout` — à prouver par l'utilisateur : MCA-92)**
- **Constat** : pour reprendre le Quick Start UAT après une pause, l'utilisateur ne savait pas si `demo-break` était encore enregistré ; l'étape 8 lui faisait retirer un projet peut-être absent ; repartir d'un cluster neuf demandait d'enchaîner soi-même `teardown`, Day-0, jeton, `--finalize`, `--verify`.
- **Livré** : `./reset_mca.sh acceptance|platform|all` ; `./acceptance_mca.sh reset` (détection des traces de chaque projet de démonstration : contrat, dépôt, base GitOps, projet validé, namespace ; retrait de ce qui est en place seulement ; `fault off --all` ; `fast off`) ; `plateforme` et `tout` exigent le nom du cluster (saisie ou `CONFIRM_RESET`) et s'arrêtent à la première étape en échec. Aide de `acceptance_mca.sh` complétée (les lignes `fault status` et `accelerer` n'étaient pas affichées).
- **Tests** : `test_recette_helpers.sh` §6 ter et §6 quater (détection des traces, retrait sélectif, plateforme déjà propre, refus sans confirmation ou avec un mauvais nom, ordre teardown → Day-0 → `--finalize` → `--verify`, arrêt sur échec, `tout` → `--purge-all` + commandes de réinstallation) ; les scripts appelés sont remplaçables par variables : les tests n'appellent jamais les vrais.
- **Preuve réelle** : `recette` sur une plateforme avec `demo-vuln` en place (19/10 16:43, 18 s, EXIT=0), puis `--verify` EXIT=0 sans échec. **Non lancés par l'agent** (destructifs, MCA-92) : `plateforme`, `tout`.
- **Reste** : un `./reset_mca.sh platform` réel joué par l'utilisateur (MCA-10 / INST-6).

## 2026-10-31 15:18 — Claude (Sonnet 5.5, exécution)
Case `reset_mca.sh all` remplacée : la commande est retirée par MCA-313 (décisions 35.1 et 41.1, citées dans le fil d'MCA-313) ; la désinstallation sera prouvée en réel par MCA-313.

## 2026-10-31 21:35 — Claude (Opus 5.5, exécution)
Périmètre réduit sur décision de l'utilisateur. Option proposée (question 1.1) : retirer les cases que reprend MCA-313 (installation en une commande, avec désinstallation et réinstallation, prouvée sur un Mac neuf) ; `reset_mca.sh all` (images et cache compris), qu'MCA-313 ne couvre pas, reste à jouer. Réponse de l'utilisateur : « ok (quand je te dis OK c'est que je suis tes recommandations) » ; pour l'exécution : « OK ben bosse et puis dis-moi si tu as une question ». Case « `reset_mca.sh platform` joué en réel par l'utilisateur » retirée de la fiche. Documentation seule : aucun contrôle complet.

## 2026-11-01 10:37 — Claude (Sonnet 5.5, exécution d'MCA-313)
Fusion de `main` dans `mca-313-setup`. Les deux entrées précédentes se contredisaient (`reset_mca.sh all` retiré par MCA-313, ou gardé à jouer) ; l'utilisateur a tranché (MCA-335, décision 9.2) : « 9.2 on garde cette décision, mais on ne la teste pas. » L'utilisateur a ensuite sorti la commande d'MCA-313 : elle sera rétablie par MCA-337 ; la case « `reset_mca.sh all` joué en réel par l'utilisateur » reste ouverte.

## 2026-11-01 22:37 — Claude (Opus 5.5, MCA-335)
Décision 18.1 de l'utilisateur (MCA-335, `design.md` §8) : « Contexte » de la fiche complété, `all` est retiré par MCA-313 (refusé en code 2) et sera rétabli par MCA-337 ; la case « `reset_mca.sh all` joué en réel par l'utilisateur » reste ouverte. Fiche et fil disent maintenant la même chose qu'MCA-313. Documentation seule.

## 2026-11-07 11:29 — Claude (Opus 5.5)
Regroupée dans MCA-337 (« Effacer et reprendre : tout effacer en une commande, garder les données de Forgejo, un seul dossier par cluster de test ») sur la décision de l'utilisateur du 07/11/2026, réponse à la question 2 du bilan du projet, citée mot pour mot : « 2.1 oui ». MCA-337 reprend ce travail sous la case « MCA-149 : remise à zéro à trois niveaux : reste le niveau qui efface tout » ; le détail reste ici. L'issue passe dans `past/` par un commit de déplacement seul, puis reçoit l'étiquette `duplicate` et la ligne « Doublon de : MCA-337. ». Documentation seule : contrôle des règles, aucun test de code.
