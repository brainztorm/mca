## 2026-11-22 11:40 — utilisateur
Signalement initial : « je viens de verifier la console (console_mca.sh ) il y a un soucis, a chaque que l'on revient sur le menu de départ, le bandeau veeut se rafraichir avec les fameuse 20 seconde pour accéder aux autre mac et faire un check ... (ticket 381 il me semble) : OR il ne fait le faire que la 1ere fois ou l'on accede au menu de la console : lorsqque l'on demarre la console : ça lance le tests et la MAJ du bandeau ... c tout. plus après. si l'on veut rafraichir ce bandeau, il faudra quitter la console ( et plus tard ou si pas long a faire : faire une fonctino dans le le menu qui rafraichi le bandeau console) »

## 2026-11-22 11:43 — utilisateur
Arbitrage sur les questions 1 et 2 (`design.md`) : « 1. 3 » (option 1.3 retenue : relevé automatique du bandeau uniquement au démarrage de la console, sans entrée Rafraîchir dans le menu ; pour actualiser le bandeau, quitter puis relancer la console) et « 2. 1 donne le numero qd c fait » (option 2.1 retenue : création de l'issue MCA-391 citant MCA-381 et préparation de `plan.md` et `supervision.md`).

## 2026-11-22 11:44 — Antigravity
Création d'MCA-391 dans `issues/future/` avec `issue.md`, `comments.md`, `design.md`, `plan.md` et `supervision.md`, prête pour l'accord explicite de l'utilisateur avant passage dans `issues/present/` et implémentation.

## 2026-11-22 11:47 — utilisateur
Accord pour l'exécution du plan (option 1.3) : « ok donne le prompt pour l'executeur ». Passage dans `issues/present/`, étiquette `in progress` posée et branche `mca-391-bandeau-demarrage-unique` préparée pour l'exécuteur.

## 2026-11-22 13:31 — utilisateur
Ordre de clôture : « je te demande de clore le 391. IL EST FINI et fiusionné. supprime la brache qui sert a rien et ne t'occupe pas d'un autre tiocket »

## 2026-11-22 13:31 — Claude (Fable 5.2, supervision)
Lot 1 exécuté par Codex (OpenAI GPT-6) : commit `abdb3346` sur `mca-391-bandeau-demarrage-unique`, fusionné dans `main` par `17b3f806` et poussé sur GitHub. Le diff de fusion contre son premier parent est identique à celui d'`abdb3346` et ne contient que `code/mca/console/ui/ecrans.py`, `code/tests/test_console_ui.py` et `docs/manuals/commands/all-commands.md`.

Revue indépendante en lecture seule, sur le Mac de développement, sans plateforme ni cluster : `python3 code/mca/tools/check_project_rules.py` → `RÈGLES DU PROJET : CONFORMES`, EXIT=0 ; les deux tests `test_le_retour_sur_l_accueil_ne_relit_pas_l_etat` et `test_le_retour_sur_l_accueil_pendant_le_releve_ne_le_relance_pas` seuls → `Ran 2 tests`, `OK` ; les mêmes tests avec l'ancien `ecrans.py` dans une copie jetable de `/tmp` → 5 échecs (`[False, False] != [False]`) ; `test_console_catalogue` → `Ran 45 tests`, `OK` ; `test_console_ui.TestSortieProcessusMca325` → `Ran 2 tests`, `OK` sur les 8 modes.

Contrôle complet de l'exécuteur, lu dans son journal `/tmp/check.vr1K4b` et non rejoué (arbre validé, la fusion n'ajoute que du suivi d'MCA-389) : `Ran 1916 tests`, `OK (skipped=3)` ; `Ran 380 tests`, `OK` pour les tests d'écran ; `TOUS LES CONTRÔLES SONT VERTS`. Dans le manuel, seules les lignes 767 et 769 changent ; titres, lignes de tableau et ancres sont identiques. Aucun essai réel de la console sur une plateforme n'a été fait.

Constats signalés à l'utilisateur, sans correction : après un geste qui change la plateforme, le bandeau et les actions du menu restent ceux du démarrage jusqu'à la relance de la console (conséquence de l'option 1.3) ; les retours depuis « Choisir le master » et après un geste terminé ne sont pas testés ; le module `test_console_manuel` cité par `plan.md` et `supervision.md` n'existe pas, `test_console_catalogue` en tient lieu ; la décision 1.3 n'est pas reportée dans `docs/manuals/administrator/business-rules.md`.

Clôture sur l'ordre de l'utilisateur : cases d'« Attendu » cochées, `in progress` retirée, déplacement dans le dossier des issues terminées, branche `mca-391-bandeau-demarrage-unique` supprimée en local et sur `origin`.
