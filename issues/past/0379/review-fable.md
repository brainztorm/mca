# Revue des spécifications d'MCA-379 (19/11/2026)

Cette revue dit si la fiche, la conception, le plan et la supervision d'MCA-379 suffisent pour qu'un agent d'exécution moins capable réalise le ticket, et ce qui a été corrigé.

Lu en entier, sur GitHub : `issue.md`, `design.md`, `plan.md`, `supervision.md` et le fil d'MCA-379 (`main`, `8cb451f9`) ; le fil, la conception et la passation d'MCA-62 (`main`, `11022138`) ; le code de la branche `mca-62-phase2-ui` (`7d978587`) : `demo-ui`, `demo-break`, `code/demo-app`, `ui_quickstart.py`, `ui_driver.js`, `ui_candidate.py`, `mca_ui_test.py`, `run_repair.py`, `mca_worker_common.py`, les fonctions de réparation de `mca_controller.py` et `mca_core.py`, `bin/acceptance_mca.sh`, et la console (`scenario.py`, `conditions.py`, `moteur.py`, `deroule.py`, `quick_start.toml`, `quick_start_ui.toml`, `etat_format.py`). Rien n'a été exécuté : ni test, ni plateforme.

## 1. Verdict

| Document | Verdict | Raison en une phrase |
|---|---|---|
| `issue.md` (fiche) | Bon, une case à recadrer | Huit cases sur neuf sont claires et vérifiables ; la neuvième (« préserve les preuves des autres recettes ») contredit « fait comme MCS » et la règle R15. |
| `design.md` (conception) | Bon sur le parcours, une hypothèse non tranchée | Elle suppose sans le demander que les deux réparations se font dans un seul Job et qu'un état jamais publié sera rejoué à l'écran. |
| `plan.md` du 19/11 09:07 | Insuffisant pour un agent d'exécution | C'est une esquisse : elle nomme des intentions, pas des fichiers, des fonctions, des textes ni des résultats attendus. |
| `supervision.md` du 19/11 09:07 | Non conforme à la skill `supervision-plan` | Prompts de quatre lignes, sans dossier, sans branche, sans accord, sans commits attendus ; plusieurs commandes de vérification citent des fichiers qui n'existent pas encore. |

Le plan et la supervision sont réécrits (voir §4). Deux choix qui changent ce que l'utilisateur verra, et un choix de banc, sont posés en arbitrage dans `design.md` ; les documents réécrits suivent les réponses recommandées.

## 2. Ce qui manquait pour un agent d'exécution

1. **Le témoin n'était pas décrit.** « Créer `demo-mcs-ui` avec son application » laissait à l'exécutant les routes, les identifiants de page, le script du formulaire, les tests et les assertions. Le plan réécrit donne chaque fichier, sa source et son comportement.
2. **« Le contrôleur reconnaît le parcours actif » n'a pas de définition.** Rien dans le contrôleur ne connaît un « parcours ». Le plan réécrit remplace cette idée par une clé du contrat central, hors de portée d'une PR applicative.
3. **Un second rapport du même Job est refusé par le code.** `worker_patch_report` marque le Job `consumed` au premier rapport (« rapport déjà reçu », HTTP 409). La « remise de la preuve intermédiaire avant de poursuivre » demandait donc un nouveau point d'entrée, non décrit.
4. **L'état de départ n'est pas mesurable dans le Job.** Le contrôleur n'envoie au Job que l'archive du SHA de la PR ; le « témoin mesuré sur le SHA de base » n'avait pas de source.
5. **Le pas à pas ne peut pas s'arrêter entre deux réparations d'un même Job.** Le plan le reconnaissait (« dit quand la réparation suivante a déjà eu lieu ») : le présentateur n'aurait vu l'état intermédiaire qu'en différé.
6. **La console ne sait pas distinguer la deuxième correction.** Les conditions lisent la première ligne des commentaires (`reparation_lancee`, `correction_publiee`, numéro de tentative). Aucune ne dit « la deuxième correction publiée ».
7. **Aucun moment de la console ne lance une action au milieu du suivi.** Les actions partent en prérequis, à la mise en place, en secours d'une étape en retard, ou après le verdict (`fin`). Une preuve lancée après le verdict ne peut pas le rendre incomplet.
8. **Les pièges des documents lus par le code n'étaient pas cités.** `plan.titre` et chaque `reference` d'un scénario doivent exister dans `docs/testing/acceptance/user-acceptance-plan.md` ; chaque commande du catalogue a son entrée dans `docs/manuals/commands/all-commands.md` ; `test_console_scenario.py` compte les tests de la page (41 sur la branche d'MCA-62).
9. **Le banc de la preuve réelle n'était pas nommé.** « Le seul banc de recette identifié de macstudio2 » ne désigne rien ; l'activation autonome de Woodpecker n'est permise que sur `clone-mca62`.
10. **La base de la branche n'était pas fixée.** MCA-62 n'est pas fusionnée : `mca-62-phase2-ui` a 13 commits que `main` n'a pas (recompté le 19/11 à 14 h sur GitHub, depuis leur ancêtre commun `fe4e0962` ; le « 27 » écrit d'abord venait d'un `main` local en retard).
11. **Vérifications impossibles telles qu'écrites.** `test_demo_mcs_ui.py`, `code/tests/data/console/quick-start-mcs-ui/` et `bin/acceptance_mca.sh mcs-ui --check` étaient « à prévoir » par l'exécutant puis rejoués par le superviseur, sans contenu ni résultat attendu.

## 3. Risques relevés dans les faits d'MCA-62

1. **Le modèle local n'a pas encore réparé correctement une double soumission.** Sur `clone-mca62` (fil d'MCA-62, 08:53 et 09:32) : un premier correctif a mis en commentaire une accolade (erreur de syntaxe, le formulaire retombe sur l'envoi classique) ; un second a dédupliqué les titres côté serveur, ce qui masque les deux envois et supprime un second ajout légitime. Les deux passaient le comptage des lignes. Conséquences pour MCA-379 : les assertions du témoin comptent aussi les envois du clic, refusent toute erreur de page, exigent l'aperçu et acceptent deux ajouts volontaires du même titre ; la cause à réparer est une ligne côté serveur, visible dans le journal du serveur, de la même nature que la première réparation.
2. **Budget commun de trois tentatives.** Le compteur n'est pas remis à zéro par un commit du contrôleur : la réparation d'interface dispose de ce que la première a laissé. Un échec donne une escalade, que la console classe déjà « non concluant ».
3. **Une première réparation trop complète.** Si le modèle corrige les deux usages dès la première réparation, la livraison réussit mais la double réparation n'est pas démontrée. Le plan réécrit le fait dire par la console au lieu de le masquer.
4. **Dépendance à MCA-62.** Le lot de recette réelle ne vaut que si l'image avec navigateur et le lanceur `mca-ui-test` d'MCA-62 sont déployés ; la fusion d'MCA-379 passe après celle d'MCA-62.

## 4. Ce qui a été corrigé dans le ticket

- `design.md` : section « Arbitrages ouverts après la revue », questions 1 à 3 au format de la skill `user-arbitration`.
- `plan.md` : réécrit fichier par fichier pour les réponses recommandées (1.1, 2.1, 3.1).
- `supervision.md` : réécrit selon la skill `supervision-plan` (quatre lots, prompt complet de chaque lot, vérifications du superviseur).
- `issue.md` : inchangé. La correction proposée de la neuvième case est dans `design.md`, question 2 ; elle s'applique après la réponse.

## 5. Ce que cette revue ne prouve pas

Le mécanisme du témoin (une création confirmée, puis un aperçu qui échoue et déclenche à tort l'envoi de secours) est déduit de la lecture de `demo-break`, de `code/demo-app` et de `ui_driver.js` ; il n'a pas été exécuté. Le lot A le prouve sur quatre états avant tout raccordement, et s'arrête s'il ne tient pas.

## 6. Suite donnée

Le 19/11/2026, l'utilisateur a retenu les trois recommandations (1.1, 2.1, 3.1), citées au fil. `design.md` porte désormais ces décisions, et la neuvième case d'`issue.md` est corrigée. L'exécution du plan attend son accord.

## 7. Contre-vérification avant de remettre le prompt (19/11/2026, 14 h)

La branche d'MCA-62 a avancé d'un commit (`a31010e`) : `demo-ui` compte désormais les envois, garde deux ajouts du même titre et refuse un titre vide sans rien envoyer. Le plan et la supervision ont été relus contre cette tête, par lecture du code et par une mesure sans effet (aucun test du projet lancé). Six écarts auraient arrêté l'exécuteur ; ils sont corrigés dans `plan.md` et `supervision.md` :

1. Le formulaire et le test du titre vide du témoin suivaient l'ancien `demo-ui` : ils suivent maintenant celui de `a31010e`.
2. La clé `local_replay` était écrite dans le contrat du témoin dès le lot A : un test existant refuse une clé de contrat que le code ne lit pas. Elle passe au lot B.
3. `repair_ui_settings` ajoutait `replay` pour tous les projets : un test existant du contrôleur compare ce dictionnaire clé par clé. La clé n'est ajoutée que hors `always`.
4. Le choix JSON ou HTML de `POST /tasks` n'était pas donné en code : `req.accepts()` aurait répondu JSON au navigateur.
5. Dans la copie du scénario, les identifiants d'actions doivent rester ceux de MCA MCS : la console s'en sert.
6. Le rappel de lancer oMLX n'était affiché que pour MCA MCS.

Mesuré : un projet à bloc `ui.fixed` seul a bien 13 étapes de pipeline. Le risque n° 1 du §3 a baissé : d'après la passation d'MCA-62, avec ces contrôles renforcés, le modèle local a réparé la double soumission en deux tentatives sur une PR et en une sur une autre. Reste non prouvé : le mécanisme du témoin (§5), que le lot A exécute en premier.
