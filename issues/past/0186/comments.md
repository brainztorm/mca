## 2026-10-22 01:06 — Claude (Opus 5.5, orchestration)
Tâche : MCA-186 (phase 5) : plan des lots écrit. MCA-183, `plan.md` §7 « Phase 5 » : comportement (paramètres, une seule confirmation selon le risque, exécution en pseudo-terminal ou écran rendu au script pour les 7 commandes à saisie, journal, historique) et lots L5.1 à L5.5 ; MCA-180, `design.md` (phase 5 en cours). Interdits rappelés (utilisateur absent).

Vérifications : `./check_all.sh` vert.

## 2026-10-22 01:13 — Claude (Opus 5.5, orchestration ; lot confié à Sonnet 5.5)
Tâche : MCA-186 — lot **L5.1** (noyau du lancement) : terminé. `mca/console/lancement.py` (`confirmation` : test / script / oui_non / aucune / mot ; `projets` sans cluster ; `preparer` → `Plan` avec `env_sup` toujours vide ; `Historique` avec `historique.jsonl`), `test_console_lancement.py` (24), `check_all.sh`. Sur le vrai catalogue : toutes les 🔴 en mode « script » (confirmation propre au script, aucune double question), Quick Start en mode « test », 🟠 en « o/n », 🟢 sans question ; 3 non lançables refusées.

Vérifications : 2 mutations font échouer les tests. `./check_all.sh` vert : `Ran 662 tests` + `Ran 71 tests`.

## 2026-10-22 08:54 — Claude (Opus 5.5, orchestration ; relecture par Opus 5.5, corrections par Sonnet 5.5)
Relecture indépendante de tout le travail (21-22/10) ; **corrections de la console**

Fichiers : Constats confirmés et corrigés : (1) `CONFIRM_RECREATE` et `RECREATE_CLUSTER` hérités du terminal retirés aussi (avec eux, un Day-0 lancé depuis la console et confirmé par « o » aurait pu recréer le cluster) — liste unique pour les deux chemins de lancement ; (2) Ctrl+C à l'invite « Entrée pour revenir » ne ferme plus la console ; (3) la sortie des commandes qui reprennent le terminal est recopiée dans `sortie.log` (`script -q`, sans enregistrement des touches ; saisies masquées absentes, saisies visibles présentes) et ses 20 dernières lignes affichées au retour ; (4) arrêt en douceur : 10 s avant SIGTERM, 10 s de plus avant SIGKILL (le nettoyage des scripts, ex. réactivation de Renovate, n'est plus coupé) ; (5) verrou réentrant ; (6) écrans : question de sortie effacée à la fin, « interrompu » au lieu de « code -2 », Ctrl+C expliqué en français, aide des touches au même endroit (juste au-dessus du pied de page) sur tous les écrans, fiche d'API Textual complétée (100 noms) et contrôlée aussi sur les attributs ; (7) scénario ou rejeu mal formé → message clair et code 2 ; rappel de la remise en état après un arrêt forcé ; (8) la commande `console` ne se relance pas elle-même.

Vérifications : Chaque correction a son test ; échec sans la correction prouvé pour 4, 5, 6a, 6c, 7. `./check_all.sh` vert (relancé par l'agent principal à 08:48) : `Ran 711 tests` + `Ran 129 tests`.

## 2026-10-30 14:50 — Claude (Opus 5.5, reprise)
Fiche d'origine, telle qu'au moment de la reprise :

**MCA-186 — Console MCA, phase 5 : lancer toutes les commandes depuis la liste — `EN COURS` (livrée le 22/10/2026 ; reste : la validation de l'utilisateur, dont l'essai réel d'une commande qui reprend le terminal) (accord explicite de l'utilisateur, 21/10/2026 : « si tu as tout fini, ensuite enchaîne la phase 5 »)**
- **Référence** : MCA-180, `design.md` §2 et §4.2 ; lots L5.1 à L5.5 détaillés dans MCA-183, `plan.md` (§7, phase 5).
- **Interdits sans l'utilisateur** (absent) : essais réels de la destruction du cluster, de `reset platform|all`, de `teardown`, de `restore`, de tout `sudo` et des commandes qui demandent un mot de passe ou un jeton ; ces commandes sont testées avec de faux scripts seulement.

## 2026-11-07 11:29 — Claude (Opus 5.5)
Regroupée dans MCA-10 (« Recette jouée par l'utilisateur : exploitation, raison d'être et console, puis clôture du projet ») sur la décision de l'utilisateur du 07/11/2026, réponse à la question 2 du bilan du projet, citée mot pour mot : « 2.1 oui ». MCA-10 reprend ce travail sous la case « MCA-186 : essai réel, depuis la console, d'une commande qui reprend le terminal » ; le détail reste ici. L'issue passe dans `past/` par un commit de déplacement seul, puis reçoit l'étiquette `duplicate` et la ligne « Doublon de : MCA-10. ». Documentation seule : contrôle des règles, aucun test de code.
