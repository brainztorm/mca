## 2026-11-01 07:35 — Claude (Opus 5.5, revue d'MCA-313)
Issue créée avec l'étiquette `question` à partir d'un constat de la revue de la branche `mca-313-setup` : deux dossiers du projet revendiquent le même cluster `mca-cluster` sur le Mac Studio. Faits relevés en lecture seule : `kiac get clusters` (un seul `mca-cluster`), `kubectl config get-contexts -o name` (contexte commun), état noté d'`[ancien dossier]` (« pause », 29/10/2026 21:17), présence du cache d'images d'`[ancien dossier]` (`images.txt`) ; les mots de passe n'ont été ni lus ni listés. Étude dans `design.md`. Documentation seule : contrôle des règles, aucun test de code.

## 2026-11-01 07:54 — utilisateur
Question 8 (« quel dossier garde le cluster de test du Mac Studio après la preuve d'MCA-313 ? ») : « 8.1 »

## 2026-11-01 07:54 — Claude (Opus 5.5, revue d'MCA-313)
Décision 8.1 : la preuve d'MCA-313 se termine par la désinstallation de sa plateforme dans `mca_test/mca`, puis `[ancien dossier]` réinstalle la sienne (`design.md` §3, option 1). Étiquette `question` retirée, première case cochée, case de réalisation ajoutée. L'issue reste dans `future/` : son passage dans `present/` et son exécution attendent l'accord explicite de l'utilisateur. À reporter par l'agent d'MCA-313 dans `plan.md` (§9 et lot L8), sur sa branche. Documentation seule : contrôle des règles, aucun test de code.

## 2026-11-01 21:52 — Utilisateur
Dans le fil d'MCA-313, en réponse à la liste « Ce qui reste à faire » (point 6 : la désinstallation finale de la plateforme de la preuve, `plan.md` §9 ter.7 d'MCA-313) : *« 6. Transfère ça dans un ticket dans le futur. »*

## 2026-11-01 21:52 — Claude (Opus 5.5, transfert depuis MCA-313)
La désinstallation finale de la plateforme de la preuve sort d'MCA-313 et revient à cette issue, qui la porte déjà : deuxième case d'« Attendu » (« la plateforme de la preuve est désinstallée dans `mca_test/mca`, puis réinstallée par `bin/setup_mca.sh` depuis `[ancien dossier]` »). Aucune case ajoutée, pour ne pas la saisir deux fois. État au transfert : plateforme de la preuve installée dans `mca_test/mca`, verdict VERT, en Pause, `--verify` → EXIT=0 (fil d'MCA-313, entrée de 19:21) ; la procédure provisoire de la clé d'oMLX n'est plus nécessaire (sujet 1 d'MCA-313 : la réinstallation réécrit la clé sans saut de ligne) ; la copie `/tmp/omlx_api_key.sauvegarde-mca313` existe encore (décision 7.4 d'MCA-313 : non effacée). L'issue reste dans `future/` : son exécution attend l'accord explicite de l'utilisateur.

## 2026-11-07 11:29 — Claude (Opus 5.5)
Regroupée dans MCA-337 (« Effacer et reprendre : tout effacer en une commande, garder les données de Forgejo, un seul dossier par cluster de test ») sur la décision de l'utilisateur du 07/11/2026, réponse à la question 2 du bilan du projet, citée mot pour mot : « 2.1 oui ». MCA-337 reprend ce travail sous la case « MCA-328 : un seul dossier pilote le cluster de test du Mac Studio » ; le détail reste ici. L'issue passe dans `past/` par un commit de déplacement seul, puis reçoit l'étiquette `duplicate` et la ligne « Doublon de : MCA-337. ». Documentation seule : contrôle des règles, aucun test de code.
