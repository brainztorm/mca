## 2026-11-25 11:20 — Claude (Opus 5.5)

Création sur l'accord explicite de l'utilisateur, réponse à la proposition 17 d'MCA-389 (`design.md` d'MCA-389), citée mot pour mot : « 17. proposition accépté, a mettre dans présent. me donnner le temps nécessair et la complexité (facile ? complqué a faire ?). bien décrire ce nouveau ticket. indiquer que le probleme a deja été suffisement reproduit "Mesuré sur une copie isolée, il échoue 222 fois sur 300, contre 0 sous Linux," et qui faut maintenant concevoir le correctif, pas besoin de re-constater le soucis. »

Le ticket naît dans `future/`, puis passe dans `present/` par un commit qui ne fait que déplacer (`PROJECT_RULES.md` §4.1). Étape suivante : la conception du correctif. Rien n'est implémenté : le code attend le feu vert de l'utilisateur (`AGENTS.md`, règle n° 1). Aucune branche n'est créée : `mca-403-<sujet>` naîtra à l'implémentation (règle n° 6).

Relevé fait pour décrire le ticket, en lecture seule sur `main` à `3e0c9f98`. Tous les appels `os.killpg` du code Python hors banc de contrat sont dans les fichiers suivants :
- `mca_ui_test.py` : `stop_group`, seul `ProcessLookupError`, le seul site mesuré ;
- `console/releve.py` (`_signaler`) et le dernier appel de `acceptance/gitops_prepare.py` : seul `ProcessLookupError` ;
- `acceptance/ui_quickstart.py` et `acceptance/gitops_lan.py` : appelés seulement tant que le chef du groupe vit ;
- `run_repair.py`, `tools/lancer_controles.py` et `console/execution.py` : EPERM déjà intercepté ;
- `tools/diagnostic_helper.py` : EPERM accepté seulement après la sortie du chef.

`mca_ui_test.py` est copié dans l'image `ui-runner` (`code/images/Dockerfile.ui-runner:23`).

Estimation donnée à l'utilisateur : facile, environ une demi-journée d'agent. La conception prend environ 30 min, le code une heure, les tests déterministes une à deux heures. Il faut compter aussi environ une heure, surtout du temps machine, pour reconstruire l'image `ui-runner`, aligner la plateforme de test et lancer `--verify`, puis le contrôle complet.

## 2026-11-25 11:49 — utilisateur et Claude (Opus 5.5, supervision), décisions et conception

Réponses de l'utilisateur aux deux premières questions du superviseur précédent, mot pour mot : « 1. 2 » et « 2. 1 ». 1.2 : durcir aussi `run_repair.py`, `tools/lancer_controles.py` et `console/execution.py`, où un vrai refus passe inaperçu. 2.1 : aligner l'image et lancer `--verify` sur macstudio3, option posée « si une plateforme y est installée ». La troisième question (dossier d'écriture) est restée sans réponse : le travail se fait dans un clone neuf de `/tmp`, `arm/mca` étant sur la branche d'MCA-402 avec un autre agent (Codex) ouvert dedans.

`design.md`, `plan.md` et `supervision.md` sont écrits. Rien n'est implémenté : le code attend le feu vert explicite de l'utilisateur (règle n° 1). L'« Attendu » est complété par la réponse 1.2 et par l'image `repair-node`, qui contient aussi `run_repair.py`. Étiquette `in progress` posée.

Mesures de conception, banc `macstudio3` (`scutil --get LocalHostName`), sans cluster, code de `main` à `14622432`, scripts jetables sur copies isolées : après chaque EPERM, `poll()` dit encore « vivant » (2 000 fois sur 2 000, 0,82 ms au plus ; 1 194 sur 1 200 et 6,18 ms au plus sous charge) ; `poll()` puis `killpg` en course provoquée, 71 EPERM sur 513 signaux ; `diagnostic_helper.py` (délai dépassé) et `console/releve.py` (délai et fermeture) lèvent `PermissionError` quand le chef est fini et le tube tenu hors du groupe ; chef fini non récolté, EPERM 50 fois sur 50. Le modèle de `diagnostic_helper.py` ne suffit donc pas, et l'innocuité de `ui_quickstart.py` et `gitops_lan.py` n'est pas établie : tous ces sites entrent au plan.

Banc du `--verify`, constat qui rend la condition de 2.1 incertaine : seules les VM d'`mca-studio` existent sur macstudio3 (dossier `mca-studio`, branche d'MCA-395, installation arrêtée le 24/11 sur « jeton Woodpecker absent »). Son compte rendu d'installation nomme MacStudio1 : renommage probable, non prouvé. Service `container` démarré de 11:42 à 11:43 pour deux conteneurs `alpine:3.19.1` jetables, puis remis à l'arrêt (état trouvé) : le Mac a Internet (`curl https://github.com` → 200), les VM non (1.1.1.1:443 en échec, 192.168.1.1:80 joignable). Question posée à l'utilisateur, `design.md` §7. Tests non lancés (documents seuls).

## 2026-11-25 12:38 — utilisateur et Claude (Opus 5.5, supervision), banc MacStudio3 et identité de ce Mac

Réponse de l'utilisateur, mot pour mot : « 1. 1 », puis, à propos du constat « macstudio3 est probablement l'ancien MacStudio1 renommé » : « ATTENTION , effectivement, mais MacStudio3 est bien un ancien MacStudio1 cloné. MacStudio1 existe toujours (l'original) et doit etre conservé. MacStudio3 doit maintenat bien etre identifié comme MacStudio3 et plus comme "un MacStudio1" y compris au niveau de MCA ».

Correction de l'entrée précédente : MacStudio3 n'est pas MacStudio1 renommé, c'est un clone ; les deux Mac existent. Les journaux et reçus de MacStudio3 antérieurs au 25/11 qui nomment MacStudio1 viennent de l'original. Règle consignée dans `business-rules.md` (R17). Le sujet se rattache à cette issue, en cours, dont il conditionne le banc (règle n° 5) : case d'« Attendu » ajoutée, lot 4 du plan ; la plateforme devient le lot 5.

Relevé en lecture seule sur `macstudio3` (12:15 à 12:40) : MacStudio3 absent de `MCA_LAN_COMPUTERS` ; `mca-studio` et ses VM (35 Go, à l'arrêt) portent l'identité `mca-studio` de MacStudio1 ; Tailscale distingue `macstudio1` (hors ligne) et `macstudio3` ; aucun tunnel `mca.tunnel.*` ; la clé d'hôte SSH de ce Mac est celle que `known_hosts` connaît pour `macstudio2.local` ; `mca`, `mca-studio` et `mca_MCA_test_gitops_1` sont propres et entièrement poussés. Le nom du Mac est `macstudio3`, alors qu'MCA compare les noms en tenant compte de la casse.

La réponse « 1. 1 » (finir `mca-studio`) et la consigne qui la suit ne vont pas ensemble : confirmation demandée (règle n° 3), `design.md` §8, questions 1 (plateforme neuve `mca-studio3`) et 2 (sort de la copie). Rien n'est implémenté, aucune VM, aucun réglage ni aucun dossier du Mac n'est modifié. Tests non lancés (documents seuls).

## 2026-11-25 13:47 — utilisateur et Claude (Opus 5.5, supervision), plateforme de MacStudio3 et prompt du superviseur

Réponse de l'utilisateur aux deux questions de `design.md` §8, mot pour mot : « 1. 1 » puis « 2. Enregistre ces réponses et donne le prompt pour un futur superviseur ».

Question 1 tranchée : option 1.1, plateforme neuve `mca-studio3` dans un dossier neuf `mca-studio3`. Question 2 (copie d'`mca-studio` sur MacStudio3) : la ligne ne porte aucun numéro d'option. Le retrait supprime des VM sans retour possible, il n'est donc pas déduit : la copie reste à l'arrêt, effet annoncé sans réponse. Elle ne bloque aucun lot : lu dans `bin/mca-init-day0-kiac_mca.sh` à `553f974`, `init_clone` ne refuse que le même nom ou un nom suivi d'un tiret, et `platforms_check`, appelé par `--verify`, compte une plateforme arrêtée comme une information.

Le prompt complet d'un futur superviseur remplace le message de lancement de `supervision.md` §1. Ses lignes de feu vert et d'accord d'orchestration sont vides, à écrire par l'utilisateur. Aucun feu vert n'est donné à ce jour, rien n'est implémenté et aucune branche `mca-403-*` n'existe sur `origin`. Entre `14622432` et `553f974`, aucun fichier de code ne change : les numéros de ligne du plan restent exacts. Tests non lancés (documents seuls).

## 2026-11-25 13:56 — utilisateur et Claude (Opus 5.5, supervision), feu vert et orchestration

Réponse de l'utilisateur aux deux points « feu vert » (posé comme couvrant les lots 1 à 4) et « orchestration » du compte rendu du superviseur, mot pour mot : « 1. feu vert » et « 2. ok avec 1 agent ».

L'accord couvre l'exécution des lots 1 à 4 de `plan.md`, leurs tests et leurs documents, sur la branche `mca-403-eperm-groupe`, et leur délégation à un seul sous-agent, le même d'un lot à l'autre, jamais deux à la fois. Il ne vaut ni accord de fusion, ni accord d'agir sur une plateforme. Le lot 5 attend la fusion et une session ouverte par l'utilisateur. La question 2 de `design.md` §8 reste sans réponse : la copie d'`mca-studio` n'est pas touchée.

État avant le lot 1, banc `macstudio3`, lecture seule : `main` à `7346f17`, aucune branche `mca-403-*` sur `origin`. Depuis `14622432`, hors `issues`, seuls `AGENTS.md`, `checks-and-tests.md` et `business-rules.md` changent : les numéros de ligne du plan restent exacts. Les 16 appels `os.killpg` du code hors tests sont dans les neuf fichiers du plan. Service `container` arrêté et laissé ainsi.

À prévoir à la fusion, constat signalé à l'utilisateur : `mca-395-banc-studios`, non fusionnée, retire aussi `mca-cluster=FastBookPro` de la table et modifie `business-rules.md` et `governance-sync.md` ; `mca-402-bascule-gitops`, non fusionnée, modifie `all-commands.md`. Tests non lancés.

## 2026-11-25 13:59 — Claude (Opus 5.5, exécution)

Lot 1 fait (`plan.md` §3), branche `mca-403-eperm-groupe` créée depuis `origin/main` à `1c8ae9f`, commit `6df0cc0`, poussé. Fichiers : `code/mca/workers/mca_ui_test.py` (`leader_ended`, et `stop_group` ignore EPERM si le chef finit), `code/mca/workers/run_repair.py` (`leader_ended`, `signal_group` appelée aux deux signaux d'`execute_shell` : refus écrit au journal puis relevé), `code/tests/test_run_repair.py` (cinq tests). Aucun test existant modifié.

Vérifié, banc `macstudio3` (`scutil --get LocalHostName`), sans cluster, Python 3.15.0 : `PYTHONPATH=code/tests python3 -m unittest test_run_repair test_repair_prompt test_run_ui_agent` → `Ran 85 tests`, `OK` (80 avant les ajouts). Nouveaux tests sur une copie de la base `1c8ae9f` (code d'avant le lot) → `FAILED (errors=4)` : `test_groupe_fini_des_le_premier_signal`, `test_groupe_fini_pendant_la_sonde` et `test_chef_recoltable_quelques_instants_apres` par `PermissionError` dans `stop_group`, `test_refus_sur_une_commande_vivante_reste_visible` par `TimeoutExpired` (refus avalé) ; `test_refus_sur_un_processus_vivant_reste_visible` y réussit, comme prévu (garde). Aucun processus `sleep` des tests ne reste après les essais (`pgrep`).

Non vérifié : `bin/check_all.sh`, les essais répétés de `supervision.md` §7.2 et §7.3 (superviseur), les images `ui-runner` et `repair-node`, toute plateforme. Deux tests posent le délai par `patch.object(…, 'LEADER_END_DELAY', 0.05, create=True)`, pour se jouer aussi sur l'ancien code, où la constante n'existe pas. Aucun écart au plan. Le lot 2 n'est pas commencé.

## 2026-11-25 14:04 — Claude (Opus 5.5, supervision), lot 1 vérifié

Lot 1 vérifié sur la branche `mca-403-eperm-groupe` à `6df0cc0`, banc `macstudio3`, Python 3.15.0, sans cluster ni conteneur.

1. `git diff --stat origin/main...HEAD` : `mca_ui_test.py`, `run_repair.py`, `test_run_repair.py`, et eux seuls. Diff relu en entier, conforme à `plan.md` §3 ; aucun test existant modifié.
2. `PYTHONPATH=code/tests python3 -m unittest test_run_repair test_repair_prompt test_run_ui_agent` : `Ran 85 tests`, `OK`.
3. Ancien code (`supervision.md` §7.1) avec `test_run_repair` : `Ran 48 tests`, `FAILED (errors=4)`, exactement les quatre tests notés « échoue », trois par `PermissionError`, le quatrième parce que le refus était avalé (`TimeoutExpired` au lieu de `PermissionError`).
4. `python3 /tmp/mca403-arret.py "$PWD"` (§7.2) : `{'ok': 300}`, code 0.
5. `python3 /tmp/mca403-e2e.py "$PWD" 100` (§7.3) : codes 0, 3, 70 et 70, cent fois chacun, aucune trace, code 0.

Aucun processus de test ne reste vivant. Lot confié au sous-agent unique (Opus 5.5), au premier plan. Limite relevée par lui, sans effet aujourd'hui : deux tests posent le délai avec `create=True` ; si la constante était renommée, ils resteraient verts en durant 1 s de plus. `bin/check_all.sh` non lancé (après le lot 4). Lot 2 confié ensuite au même sous-agent.

## 2026-11-25 14:48 — Claude (Opus 5.5, exécution)

Lot 2 fait (`plan.md` §4), branche `mca-403-eperm-groupe`, deux commits poussés : `c318fff` (les dix tests, en WIP, avant le code) et `0d74ccb` (le code). Code : `diagnostic_helper.py` (`chef_fini`, `kill()` sans `post_exit`, dernière lecture bornée), `lancer_controles.py` (refus dit par `os.write`, sans jamais lever ; une écriture impossible sur la sortie d'erreur est ignorée), `gitops_prepare.py`, `ui_quickstart.py` et `gitops_lan.py` (`signaler_groupe` à la place de tous les `os.killpg`). Aucun test existant modifié. Une coupure réseau (ECONNRESET) a interrompu la session avant l'écriture des tests, sans perte.

Vérifié, banc `macstudio3` (`scutil --get LocalHostName`), sans cluster, Python 3.15.0 : `PYTHONPATH=code/tests python3 -m unittest test_diagnostic_helper test_lancer_controles test_gitops_prepare_parts test_ui_quickstart test_gitops_lan` → `Ran 228 tests`, `OK` (218 avant les ajouts). `test_active_permission_error_is_never_hidden` et `test_post_exit_zombie_group_errors_are_tolerated` sont inchangés et verts. Les cinq classes touchées, sur une copie de la base `1c8ae9f` → sept tests échouent, les sept prévus : six par `PermissionError` (dont une vraie, du système, pour le tube tenu hors du groupe ; `test_groupe_fini_laisse_remonter_l_interruption` échoue aussi dans sa variante `ProcessLookupError`), et `test_refus_dit_et_les_autres_arretes` parce que rien n'est écrit. Les trois gardes y réussissent. Aucun `sleep` de ces nouveaux tests ne reste après les essais (`pgrep`).

Choix de test : dans `test_groupe_fini_laisse_remonter_l_interruption`, la doublure tue tout le groupe et non le seul chef, pour que le `sleep 1` lancé par le superviseur ne survive pas. Non vérifié : `bin/check_all.sh`, toute plateforme. Le lot 3 n'est pas commencé.

## 2026-11-25 14:53 — Claude (Opus 5.5, supervision), lot 2 vérifié

Lot 2 vérifié sur la branche `mca-403-eperm-groupe` à `0d74ccbf` (tests seuls à `c318fffe`, commit « WIP » que le suivant valide), banc `macstudio3`, Python 3.15.0, sans cluster ni conteneur.

1. `git diff --stat 6df0cc0 HEAD` : les dix fichiers du lot, et eux seuls. Diff relu en entier, conforme à `plan.md` §4 ; aucun test existant modifié.
2. `PYTHONPATH=code/tests python3 -m unittest test_diagnostic_helper test_lancer_controles test_gitops_prepare_parts test_ui_quickstart test_gitops_lan` : `Ran 228 tests`, `OK`.
3. Ancien code (`supervision.md` §7.1) avec les cinq modules entiers : `Ran 228 tests`, `FAILED (failures=1, errors=7)`, soit exactement les sept tests notés « échoue » (celui de `gitops_prepare.py` échoue dans ses deux variantes). Chaque échec vient du défaut lui-même ; celui du tube vient d'un vrai EPERM du système.
4. `grep -n 'os.killpg' code/mca/acceptance/*.py` : une ligne par fichier, dans `signaler_groupe`.
5. `grep -n 'post_exit' code/mca/tools/diagnostic_helper.py` : aucune ligne.

Essai réel en plus, `Budget(8).run` sur un parent fini et un tube tenu 2 s hors du groupe : 10 fois sur 10, code 124 en 1,30 à 1,31 s. Aucun processus de test ne reste vivant.

Deux ajouts du sous-agent acceptés : `os.write` sous `contextlib.suppress(OSError)` dans `signaler_tout`, pour que « ne lève jamais » tienne si la sortie d'erreur est fermée ; la doublure du test de `gitops_prepare.py` tue tout le groupe, pour que rien ne survive au test. Incident : session du sous-agent coupée une fois par le réseau (`ECONNRESET`) avant toute écriture, reprise sur la parole de l'utilisateur « reprends », rien de perdu. `bin/check_all.sh` non lancé (après le lot 4). Lot 3 confié ensuite au même sous-agent.

## 2026-11-25 14:58 — Claude (Opus 5.5, exécution)

Lot 3 fait (`plan.md` §5), branche `mca-403-eperm-groupe`, deux commits poussés : `542b934f` (les six tests et l'adaptation du test autorisé, en WIP, avant le code) et `b359fede` (le code et le manuel). Code : `code/mca/console/releve.py` (`_signaler` ne signale plus un processus récolté ; délai réduit au temps restant avant la fin du budget) et `code/mca/console/execution.py` (refus mis dans une file, écrit par le fil qui lit la commande ; l'arrêt d'urgence laisse remonter le refus). Dans `docs/manuals/commands/all-commands.md`, une phrase ajoutée à la ligne `bin/check_all.sh` et une à la ligne `recette quick-start --fil`. Ces commandes y ont chacune deux lignes : la phrase est sur la ligne détaillée, pas dans le tableau résumé. `test_budget_commun_et_erreur_de_signal_visible` : seuls ses `Mock` changent, aucune assertion.

Vérifié, banc `macstudio3` (`scutil --get LocalHostName`), sans cluster, Python 3.15.0 : `PYTHONPATH=code/tests python3 -m unittest test_console_releve test_console_execution test_console_catalogue test_console_fil` → `Ran 257 tests`, `OK`, aucun test sauté (251 avant les ajouts). Sur une copie de la base `1c8ae9f`, les trois classes touchées → `FAILED (failures=3, errors=2)`, les cinq tests prévus : EPERM à la fermeture, EPERM au lieu du budget, ligne de refus absente (SIGINT, puis SIGTERM), `RuntimeError` au lieu du refus. La garde et le test adapté y réussissent. Les six nouveaux tests et le test adapté, rejoués cinq fois → `OK` cinq fois ; aucun `sleep` des nouveaux tests ne reste (`pgrep`).

Deux constats, non corrigés car hors du plan. Le test existant `test_erreur_du_rappel_arrete_le_processus_et_remonte` laisse un `sleep 20` orphelin : classe `SortieTests` jouée seule, 3 fois sur 3 sur l'ancien code comme sur le nouveau. Et, lu dans le code, sans mesure : quand l'interruption est demandée avant le démarrage de la commande et que le système la refuse, la ligne de refus est écrite mais le résultat reste `interrompu`, comme avant ce lot ; le plan ne traite pas ce cas.

Non vérifié : `bin/check_all.sh`, les tests d'écran (`test_console_ui`), toute plateforme. Le lot 4 n'est pas commencé.

## 2026-11-25 15:04 — Claude (Opus 5.5, supervision), lot 3 vérifié

Lot 3 vérifié sur la branche `mca-403-eperm-groupe` à `b359fede` (tests seuls à `542b934f`, commit « WIP » que le suivant valide), banc `macstudio3`, Python 3.15.0, sans cluster ni conteneur.

1. `git diff --stat 0d74ccbf HEAD` : les cinq fichiers du lot, et eux seuls. Diff relu en entier, conforme à `plan.md` §5.
2. `PYTHONPATH=code/tests python3 -m unittest test_console_releve test_console_execution test_console_catalogue test_console_fil` : `Ran 257 tests`, `OK`, aucun test sauté.
3. Ancien code (`supervision.md` §7.1) avec `test_console_releve` et `test_console_execution` entiers : `Ran 165 tests`, `FAILED (failures=3, errors=2)`, exactement les cinq tests notés « échoue », chacun par le défaut lui-même.
4. Le diff de `test_budget_commun_et_erreur_de_signal_visible` ne change que les `Mock` (`returncode=None`, `poll`) : aucune assertion touchée.

Mesure en plus, parce que cinq nouveaux tests (lots 2 et 3) dépendent de la vitesse de la machine et que `bin/check_all.sh` charge le Mac : chacun rejoué 15 fois sans charge, 15 fois avec 64 boucles de calcul et 8 fois avec 160, sur 32 cœurs : 38 réussites sur 38 pour chacun.

Constats hors plan, non corrigés, signalés à l'utilisateur. Un `sleep 20` orphelin, qui finit seul, a été vu après le passage sur l'ancien code ; le sous-agent l'attribue, sans l'avoir isolé, au test existant `test_erreur_du_rappel_arrete_le_processus_et_remonte`, et le voit aussi sur le nouveau code. Lu par lui dans le code, non mesuré : une interruption demandée avant le démarrage de la commande puis refusée par le système écrit sa ligne, mais laisse `Resultat.interrompu` vrai, comme avant ce lot.

`bin/check_all.sh` non lancé (après le lot 4). Lot 4 confié ensuite au même sous-agent.

## 2026-11-25 15:07 — Claude (Opus 5.5, exécution)

Lot 4 fait (`plan.md` §6), branche `mca-403-eperm-groupe`, commit `ff93354b`, poussé. `mca-studio3=MacStudio3` et son dossier `mca-studio3` sont ajoutés à la fin des deux tables de `config/mca.env` ; les trois entrées existantes sont identiques au caractère près et `MCA_LAN_DEFAULT_MASTER` ne change pas. « Choisir le master » est offert sur `mca-studio3`. Messages du Day-0 et du diagnostic, `README.md`, `governance-sync.md`, `installation.md`, `all-commands.md`, `inventory.md` et R17 de `business-rules.md` suivent ; les citations de R17 sont identiques (comparaison automatique). Dans R17, « que les trois machines soient connectées simultanément » devient « que plusieurs soient connectés simultanément » : rien ne prouve quatre Mac branchés ensemble.

Vérifié, banc `macstudio3` (`scutil --get LocalHostName`), sans cluster, Python 3.15.0 : `bash code/tests/test_lan.sh` → `232 contrôles, 0 en échec`, code 0 ; `PYTHONPATH=code/tests python3 -m unittest test_console_plateforme test_platform_fleet test_lan_macs test_diagnostic_helper test_console_catalogue` → `Ran 172 tests`, `OK` (170 avant les ajouts) ; contrôle des règles → CONFORMES. Sur une copie de la base `1c8ae9f` : `test_choisir_le_master_offert_sur_macstudio3` échoue et le contrôle « quatre Mac » de `test_lan.sh` est KO, comme prévu ; la garde `test_choisir_le_master_refuse_hors_de_la_table` réussit.

Mentions de trois Mac qui restent dans `README.md`, `config` et `docs/manuals` : R17, une citation de l'utilisateur ; `all-commands.md`, une phrase sur trois Mac joignables ; R17, « Concrètement », « MCA-350 (tables à trois machines… », historique d'MCA-350, hors des passages nommés par le plan et laissé tel quel. Hors des fichiers permis, non modifiés : `docs/testing/strategy.md` et `user-acceptance-plan.md` parlent de trois Mac dans des cas de test ou de branchement.

Constat, lu dans le code sans lancer le test : `test_console_confirmations.py` remplace seulement `MCA_LAN_DIRS` (trois entrées) dans sa copie de la vraie configuration ; les deux tables n'y ont donc plus les mêmes clés, ce que `gitops_lan.py` refuse. La confirmation étant demandée avant la lecture des tables, ses refus attendus ne devraient pas changer ; le contrôle complet le dira.

Non vérifié : `bin/check_all.sh`, `test_console_confirmations`, toute plateforme, la résolution réelle de `macstudio3.local`. Le lot 5 n'est pas commencé.

## 2026-11-25 15:10 — Claude (Opus 5.5, supervision), lot 4 vérifié

Lot 4 vérifié sur la branche `mca-403-eperm-groupe` à `ff93354b`, banc `macstudio3`, Python 3.15.0, sans cluster ni conteneur.

1. `git diff --stat b359fede HEAD` : douze fichiers, tous permis par le lot. Diff relu en entier, conforme à `plan.md` §6.
2. `bash code/tests/test_lan.sh` : `232 contrôles, 0 en échec`. `PYTHONPATH=code/tests python3 -m unittest test_console_plateforme test_platform_fleet test_lan_macs test_diagnostic_helper test_console_catalogue` : `Ran 172 tests`, `OK`. `check_project_rules.py` : CONFORMES.
3. Les deux tables gardent leurs trois entrées à l'identique, suivies d'`mca-studio3` ; `MCA_LAN_DEFAULT_MASTER=mca-cluster` inchangé.
4. Ancien code (`supervision.md` §7.1) avec `test_console_plateforme` : `Ran 74 tests`, `FAILED (failures=1)`, le nouveau test `test_choisir_le_master_offert_sur_macstudio3`.
5. « trois Mac » ou « trois machines » dans `README.md`, `config` et `docs/manuals` : trois lignes restent. `business-rules.md:116` est une citation de l'utilisateur et `all-commands.md:560` parle de Mac branchés. `business-rules.md:127` n'est ni l'une ni l'autre : c'est l'historique de ce qu'MCA-350 a livré (« tables à trois machines »), exact à cette date, hors des passages nommés par le plan. Laissée telle quelle, écart au point 5 signalé à l'utilisateur.

Risque signalé par le sous-agent, vérifié : `test_console_confirmations` remplace `MCA_LAN_DIRS` par trois entrées dans sa copie, alors que `MCA_LAN_COMPUTERS` en a maintenant quatre. `python3 -m unittest -v test_console_confirmations` : `Ran 13 tests`, `OK`. La preuve « sans la question » cherche l'absence du message de refus : elle reste vraie, mais pour les deux commandes qui choisissent le master, elle peut l'être maintenant par un refus de tables avant l'action. Le fichier est hors du plan : non modifié, signalé à l'utilisateur.

Contrôle complet lancé ensuite par le superviseur (`supervision.md` §5).

## 2026-11-25 15:19 — Claude (Opus 5.5, supervision), contrôle complet

Contrôle complet à `ff93354b`, banc `macstudio3`, 15:10 à 15:15, `MCA_TEST_CONTROLLER_IMAGE=docker.io/local/mca-controller:src-211e1f195944e6a2`, `MCA_VENV_CONSOLE` du dossier `mca` (lecture) : `EXIT=1`, `AU MOINS UN CONTRÔLE EN ÉCHEC`. `Ran 2072 tests`, un échec : `test_refus_remonte_sans_attendre` (lot 3), 2,2 s pour 1,5 s permises. L'erreur attendue remonte bien, la limite était trop serrée. Tests d'écran : `Ran 408 tests`, `OK`. Trois sauts prévus par les tests eux-mêmes (`cryptography` absent du Python hôte, matrice UI et pilote Chromium sur demande).

Rectification de l'entrée « lot 3 vérifié » : les 38 réussites sur 38 sous boucles de calcul ne représentaient pas la charge réelle du contrôle complet.

Défaut certain et local corrigé par le superviseur sur la branche, commit `e88c6a06` (accord de l'utilisateur : « Tu peux corriger sur la branche un défaut certain et local d'un lot livré »). Cinq nouveaux tests, dans `test_console_execution.py`, `test_console_releve.py` et `test_diagnostic_helper.py`, reçoivent des commandes plus longues et des limites plus larges. Ce sont des tests d'MCA-403 : aucun test antérieur ni aucune assertion de fond n'est touché. Écarts aux chiffres de `plan.md` §4.4 et §5.3 : 8 s au lieu de 1,5 s (attendre durerait 10 s au moins), 8 s au lieu de 2,5 s (le budget du test est de 8 s), délai 2 s au lieu de 0,3 s, `sleep 4`, `21` et `30`.

Rejoué : les trois modules sur la branche, `Ran 192 tests`, `OK` ; sur l'ancien code, `FAILED (failures=3, errors=5)`, exactement les huit tests notés « échoue » (trois du lot 2, cinq du lot 3). Aucun processus des tests d'MCA-403 ne survit ; l'orphelin `sleep 20` vient d'un test antérieur. Second contrôle complet lancé à `e88c6a06`.

## 2026-11-25 15:25 — Claude (Opus 5.5, supervision), contrôle complet vert

Second contrôle complet, branche `mca-403-eperm-groupe` à `e88c6a06`, banc `macstudio3`, Python 3.15.0, mêmes variables que le premier : `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`, `Ran 2072 tests` et `Ran 408 tests` (écran). Trois sauts, les mêmes qu'au premier passage, sans rapport avec MCA-403. Aucune installation. Service `container` démarré par le lanceur et remis à l'arrêt.

Fusion proposée à l'utilisateur, non lancée : elle attend son accord explicite. Depuis la création de la branche, `main` ne change hors `issues` que dans `.claude/settings.json`, qu'aucun test ne lit. Cases d'« Attendu » non cochées : elles le seront après la fusion et le lot 5. Orchestration : un seul sous-agent (Opus 5.5) pour les quatre lots, chaque lot revérifié par le superviseur.

## 2026-11-25 15:50 — utilisateur et Claude (Opus 5.5, supervision), fusion faite

Accord de l'utilisateur à la question « Puis-je fusionner `mca-403-eperm-groupe` dans `main`, puis supprimer la branche ? », mot pour mot : « oui », puis « et pousse sur github ».

Fusion `faaa1285`, poussée sur GitHub (`git ls-remote` : `main` à `faaa1285`). Hors `issues`, l'arbre fusionné ne diffère de la branche validée `e88c6a06` que par `.claude/settings.json`, qu'aucun test ne lit : le contrôle complet vert reste acquis. Un premier lancement a été interrompu par l'utilisateur, GitHub n'étant plus résolu ; rien n'avait été fusionné, il a été refait en entier. Branche supprimée ensuite, comme accordé.

Cases cochées : groupe fini (§7.2 et §7.3 de `supervision.md`, lot 1), autres arrêts corrigés, refus visible, tests déterministes, MacStudio3 dans la table, contrôle complet, fil d'MCA-389. Reste ouverte : images et `--verify`, objet du lot 5, dans une session ouverte par l'utilisateur. La copie d'`mca-studio` reste à l'arrêt (question 2 sans réponse).

## 2026-11-25 16:05 — Antigravity (Google DeepMind, modèle exact non exposé, exécution lot 5)

Accord de l'utilisateur sur la session ouverte, mot pour mot : « OUI », après un premier envoi dont le champ d'accord était resté vide (`<à écrire par moi ; laissé vide : ne lance rien>`), pour exécuter le lot 5 depuis `/tmp/mca-403-lot5` sur `main` à `38f28442`.

Vérifications préalables sur `macstudio3` (contexte cible `mca-studio3-context`, non créé à ce stade), à `38f28442` : `scutil --get LocalHostName` → `macstudio3` et `scutil --get ComputerName` → `macstudio3` ; `df -h /System/Volumes/Data | tail -1` → `492Gi` libres (≥ 100 Go) ; `container system start && container run --rm alpine:3.19.1 nc -z -w 4 1.1.1.1 443; RC=$?; echo "NC_EXIT=$RC"; container system stop` → `NC_EXIT=0`, service `container` remis à l'arrêt (`apiserver is not running and not registered with launchd`) ; `bin/platform_mca.sh diagnose` depuis `/tmp/mca-403-lot5` → verdict `PANNE` (`moteur-arrete`, `autre-plateforme-sur-ce-mac`, `machines-arretees`, `jeton-woodpecker-absent`, `omlx-ecoute-locale`). Aucune création de `/Users/fire/code/projects/arm/mca-studio3` ni action sur `mca-studio`.

Arrêt avant les points 3 à 5 de `plan.md` §8 : `scutil --get LocalHostName` rend `macstudio3` au lieu de `MacStudio3` (geste `sudo` attendu au point 1 de `plan.md` §8). Tests de code non lancés (suivi seul ; contrôle des règles du projet exécuté).

## 2026-11-25 16:16 — Antigravity (Google DeepMind, modèle exact non exposé, exécution lot 5)

Reprise sur `MacStudio3` (`scutil --get LocalHostName` → `MacStudio3`, `scutil --get ComputerName` → `MacStudio3`, `492Gi` libres), après confirmation de l'utilisateur (« Le nom du Mac est corrigé. Vérifie-le, puis reprends le lot 5 (plan.md §8, points 3 à 5). Mon accord « OUI » tient toujours. »).

Point 3 de `plan.md` §8 fait : clone neuf de `main` à `a077babd` dans `/Users/fire/code/projects/arm/mca-studio3`, puis `/Users/fire/code/projects/arm/mca-studio3/bin/mca-init-day0-kiac_mca.sh --init-clone mca-studio3 --cache-from /Users/fire/code/projects/arm/mca` → code 0, identité `mca-studio3` (contexte `mca-studio3-context`) écrite dans `.local/fast.env`, clé oMLX copiée vers `.local/omlx.key` sans lecture, cache d'images cloné par APFS.

Point 4 bloqué à l'essai à blanc : `/Users/fire/code/projects/arm/mca-studio3/bin/setup_mca.sh --check` → code 1, `NO-GO : pas d'accès à : github.com (téléchargements de l'installation)`. Relevé réseau sur `MacStudio3` : `en1` actif en IPv6 + `clat46` avec résolveur `fe80::441:a5ff:fe8d:6b64%en1` ; `curl -vI -m 15 https://github.com` et `curl -6 -I -m 10 https://github.com` → `curl: (28) Resolving timed out` (`github=000`), alors que `curl -I -m 10 https://raw.githubusercontent.com` → `301`. Copie `mca-studio` non touchée ; `bin/setup_mca.sh` non lancé. Tests de code non lancés (suivi seul ; contrôle des règles du projet exécuté).

## 2026-11-25 16:24 — Claude (Opus 5.5, supervision), poussée vers FastBookPro

Demande de l'utilisateur, mot pour mot : « il faut pousser sur forgejo fastbookpro », répétée après lecture de la contradiction citée par la session du lot 5 : l'interdiction d'agir vers FastBookPro est levée pour cette poussée seulement. Non faite, rien d'écrit sur FastBookPro.

Constats en lecture seule, depuis `MacStudio3`. `fastbookpro.local` ne se résout pas ; FastBookPro répond par Tailscale (SSH, clé d'hôte connue). Il fait tourner un Forgejo autonome (port SSH 2222, dépôt `fire/mca`, distant `forgejo-legacy`). `main` y est à `f2332210` (18/11/2026, MCA-62), sans aucun ancêtre commun avec notre `main` : y pousser `main` demanderait `--force`, interdit, et effacerait l'ancien historique. De plus, la clé d'hôte présentée à MacStudio3 (RSA `SHA256:Le4tO3X50JFepNXzhtaj5cuXPCUmDVGtmR2uRcCQgCc`) n'est ni celle que MacStudio3 connaît pour `fastbookpro.local`, ni celle que FastBookPro connaît pour `[localhost]:2222` : avertissement non contourné. `forgejostudio`, sur MacStudio3, désigne `localhost:2222` (réglage hérité de MacStudio1).

GitHub ayant répondu entre-temps, le commit `82004489` de la session du lot 5 a été lu dans `/tmp/mca-403-lot5` sans y écrire, puis poussé sur `origin` en avance rapide (un seul fichier, ce fil) : `git ls-remote` donne `main` à `82004489`. `github.com` reste instable : des commandes expirent encore. Autre constat : `/Users/fire/code/projects/arm/mca` de FastBookPro a un commit local non poussé, `fb2f6260` (24/11/2026), non touché. Question posée à l'utilisateur : pousser sur une branche à part de ce Forgejo, ou s'en tenir à GitHub. Tests non lancés (suivi seul).

## 2026-11-25 16:27 — Claude (Opus 5.5, supervision), décision sur la poussée

Réponse de l'utilisateur à la question « que pousser sur le Forgejo de FastBookPro ? » (1.1 rien, GitHub seulement ; 1.2 une nouvelle branche `mca-403-suivi` ; 1.3 remplacer son `main` par `--force`), mot pour mot : « 1. 1 en priorité , sinon sur http://fastbookpro.local:3000/fire/mca ».

Retenu : le suivi d'MCA-403 va sur GitHub. Le Forgejo de FastBookPro ne sert que de secours, si GitHub refuse ou ne répond pas. Lecture du superviseur pour ce secours : la forme 1.2, seule qui n'efface rien (branche à part, jamais `main`, jamais `--force`), l'option 1.3 n'étant pas choisie. Il passerait par l'accès `myForge` de FastBookPro, car `fastbookpro.local` ne se résout pas depuis MacStudio3 et le Forgejo, joignable par Tailscale, demande une connexion. Le secours n'a pas servi : GitHub a reçu `512bf68d`. Rien n'est écrit sur FastBookPro. Tests non lancés (suivi seul).

## 2026-11-25 17:24 — Claude (Opus 5.5, supervision), poussée sur le Forgejo de FastBookPro

Demande de l'utilisateur, mot pour mot : « mets sur forgejo de fastbookpro », après la décision « 1. 1 en priorité , sinon sur http://fastbookpro.local:3000/fire/mca ». GitHub ne répondait plus aux relectures (onze essais depuis 16:34).

Fait : `main` (`97b1fe74`) poussé dans la nouvelle branche `mca-403-suivi` de `fire/mca`, sur le Forgejo de FastBookPro, en avance rapide de rien (branche neuve), sans `--force` et sans toucher à son `main` (`f2332210`, relu inchangé). Chemin : MacStudio3 vers FastBookPro par SSH Tailscale (clé d'hôte connue), dépôt jetable `/tmp/mca-403-relais.git` sur FastBookPro, puis `myForge:fire/mca.git`. Relu : `mca-403-suivi` à `97b1fe74`. Retrait, si l'utilisateur le demande : `git push myForge:fire/mca.git --delete mca-403-suivi` depuis FastBookPro.

Constat : ce Forgejo a aussi une branche `mca-403-eperm-groupe` à `e88c6a06`, que le superviseur n'y a pas poussée ; non touchée. GitHub reste la référence ; `97b1fe74` y est enregistré comme accepté par Git, sans relecture du serveur. Cette entrée avance la même branche du Forgejo. Tests non lancés (suivi seul).

## 2026-11-25 19:31 — Claude (Opus 5.5), consolidation du Forgejo de FastBookPro avec GitHub

Demande de l'utilisateur, mot pour mot : « ok consolide les repo forgejo de fastbookpro qui a servi de backup en rainson de soucis sur github. consolide avec github si il est revenu online ». GitHub répond de nouveau (`git fetch` complet, page d'état « All Systems Operational »).

Comparaison de toutes les branches et de l'étiquette de `fire/mca` avec toutes les branches de GitHub, dans un dépôt nu jetable sous `/tmp` : deux commits seulement n'étaient pas sur GitHub. `a4ade13b` (branche `mca-403-suivi`, l'entrée de 17:24 ci-dessus) est reporté sur `main` par `git cherry-pick -x`, sans conflit : `6a91dd9d`. `f2332210` (`main` du Forgejo, 18/11/2026, MCA-62, sans ancêtre commun avec notre `main`) n'est pas reporté : six passages témoins de ses trois fichiers se retrouvent sur GitHub, dans MCA-62 et `business-rules.md`. Les autres branches du Forgejo sont entièrement contenues dans l'historique de GitHub.

Rien d'écrit ni de supprimé sur le Forgejo : `mca-403-suivi` y reste à `a4ade13b`. Seul `fire/mca` a été comparé : la liste des dépôts de ce Forgejo demande une connexion. Constat signalé à l'utilisateur : le dossier `/Users/fire/code/projects/arm/mca` de FastBookPro a sur `main` deux commits absents des deux forges, `fb2f6260` (`docs/architecture/controller.md`) et `950a0fcc` (fil d'MCA-369), non touchés. Tests non lancés (suivi seul).

## 2026-11-25 19:37 — Claude (Opus 5.5), GitHub et Forgejo de FastBookPro au même niveau

Demande de l'utilisateur, mot pour mot : « A NOUVEAU : tu fusionne tout que l'on conserve tout !et que les 2 soient a jour (eveidement je ne parle pas des branches sur main ! mais des commites sur branches, main compris ) ». Elle remplace les choix de l'entrée précédente (`f2332210` et les commits locaux de FastBookPro non reportés).

Fait dans un clone jetable sous `/tmp`, sans `--force` : `main` fusionne les deux commits du `main` local de FastBookPro (`fb2f6260`, `950a0fcc`), puis relie `f2332210`, `main` du Forgejo (`21337896`, fusion d'historiques sans ancêtre commun). L'arbre de `main` n'y change pas : `git diff` montre qu'`aec93944`, premier commit de GitHub, est `f2332210` moins `legacy/app.ini`, qui reste hors de `main` ; `main` a donc maintenant l'ancien historique pour ancêtre. `forgejo-legacy-main` fusionne `f2332210` sans conflit (`49ef9a0c`). Aucune branche de ticket n'est fusionnée dans `main`.

Poussé sur les deux : branches existantes en avance rapide, trois branches locales de FastBookPro (`backup/main-mdns`, `backup/main-before-sync-8dca5c7b`, `mca-389-local-ssh-note`). Sur GitHub, en plus : les branches du Forgejo qui n'y étaient pas et l'étiquette `phase2-tests-interface-2026-10-14`. Relu par `git ls-remote` : mêmes références au même commit, sauf `mca-392-quick-start-mcs-ui-rapide` et `mca-403-eperm-groupe`, supprimées de GitHub après leur fusion dans `main`, gardées sur le Forgejo et non recréées.

Contrôles : `python3 code/mca/tools/check_project_rules.py` → `CONFORMES` ; `code/tests/test_controleur_doc.py` (pour `controller.md`) → `Ran 5 tests`, `OK` ; contrôle complet non lancé. Le dossier de FastBookPro n'est pas touché : `git pull --ff-only` l'alignera.

## 2026-11-25 19:49 — Claude (Opus 5.5), dossier de FastBookPro aligné

Demandes de l'utilisateur, mot pour mot : « met a jour tout comme les 2 repos que je t'ia demadné de mettre a jour. et tape les commande git toi meme », puis « et si il y a des commit plus recent sur fasstbookpro evidemnt tu les inegre ». Elles ouvrent le dossier `/Users/fire/code/projects/arm/mca` de FastBookPro pour cette tâche.

Fait par SSH, dossier propre et sur `main` : GitHub refuse l'accès en SSH non interactif (identifiants illisibles), donc récupération depuis le Forgejo local, au même commit que GitHub. `main` passe de `950a0fcc` à `d2db01da` en avance rapide ; `mca-214-controleur-doc`, `mca-389-tube-migration` et `forgejo-legacy-main` avancent aussi. Sur MacStudio2, même avance pour `mca-310-spec`, `mca-328-cluster-de-test-partage`, `mca-389-tube-migration` et `forgejo-legacy-main`.

Commits plus récents cherchés sur FastBookPro (Forgejo, branches, étiquettes, références distantes de `mca`, clone `mca_MCA_test_gitops_1`) : aucun hors de GitHub. 19 commits ne restent que dans le journal Git du dossier : 17 ont un contenu identique à un commit publié, 2 le même sujet. Non poussées : les 372 références de récupération `refs/mca-backup` (celles absentes de GitHub datent du 31/10 au 03/11/2026, hors branches), gardées telles quelles. Tests non lancés (suivi seul).

## 2026-11-25 21:03 — Claude (Sonnet 5.5, exécution lot 5), lot demandé sur MacStudio2

Demande de reprise du lot 5 sur MacStudio3 jusqu'à la clôture, avec la garde « `scutil --get LocalHostName` doit rendre MacStudio3. Sinon, arrête-toi sans rien lancer » et l'interdit « toute action vers MacStudio1, MacStudio2 ou FastBookPro ». `scutil --get LocalHostName` → `MacStudio2` : arrêt. Réponse de l'utilisateur, mot pour mot : « tu fais ça ici sur MacStdui2 ». La garde sur le nom est levée.

Constats sur `MacStudio2`, aucun contexte kubectl visé (aucune plateforme), `main` à `0c5e4761`, rien modifié sur le Mac :
- `curl` vers `https://github.com` → `200` ; service `container` déjà démarré (`container system status` → `running`) ; `container run --rm alpine:3.19.1 nc -z -w 4 1.1.1.1 443` → `0` (conteneur jetable, retiré par `--rm`) ;
- `df -h /Users/fire` → `244Gi` libres ; processus oMLX présent (service non sondé) ;
- `kiac get clusters` → aucune plateforme ;
- `/Users/fire/code/projects/arm/mca-studio3` absent : le clone et l'`--init-clone` du 25/11 sont sur MacStudio3 ;
- `mca-studio2` porte déjà l'identité `mca-studio2`, que la table donne à MacStudio2 ; arbre propre, sur `mca-395-banc-studios` à `e92f806c`, identique à GitHub ; aucun processus `claude` ou `codex` n’y a son dossier courant.

Instructions en cause : `plan.md` §8 et `supervision.md` §6 (MacStudio3, `mca-studio3`, dossier `mca-studio3`), et les dossiers ouverts par la demande (`mca-studio3`, `/tmp`, `mca` en lecture). Aucun n'autorise d'écrire dans un dossier utilisable sur MacStudio2. La plateforme se déduit de la table (`mca-studio2`) ; le dossier ne se déduit pas : question 3 (`design.md` §9). Lot 5 non commencé : ni `--init-clone`, ni `setup_mca.sh`, ni `--verify`. Tests de code non lancés (suivi seul).

## 2026-11-25 21:05 — utilisateur et Claude (Sonnet 5.5, exécution lot 5), réponse à la question 3

Réponse, mot pour mot : « 3. 1 », soit l'option 3.1 : plateforme `mca-studio2` installée depuis `mca-studio2` passé sur `main`, puis retour sur `mca-395-banc-studios` (`e92f806c`). Elle ouvre ce dossier en écriture. L'accord d'exécution du lot 5 jusqu'à la clôture, donné avec la demande, vaut pour ce Mac ; les autres interdits restent.

État trouvé avant toute écriture, sur `MacStudio2` : `mca-studio2` propre, aucun commit non poussé, `main` local à `2a0e463e` sans commit propre ; `.local/state` garde un reçu d'installation (21/11, `state` `installing`) et un état « Arrêter » du 24/11 à 07:45, alors que `kiac get clusters` et `container list --all` ne montrent aucune VM ; les contextes `mca-studio2-context` et `test-gitops-1-mca-studio2-context` existent encore. Un terminal iTerm inactif a son dossier courant dans `mca-studio2/bin`.

## 2026-11-25 21:07 — Claude (Sonnet 5.5, exécution lot 5), installation bloquée sur MacStudio2

Machine `MacStudio2`, contexte visé `mca-studio2-context` (entrée restée sans cluster), dossier `mca-studio2` passé sur `main` à `8cafccac`, option 3.1.

- `git status --short` vide ; `CLUSTER_NAME=mca-studio2` ; `244Gi` libres.
- `bin/platform_mca.sh diagnose` → code 1, `PANNE`, `cluster-disparu` : reçu local présent, aucune VM. Journal `/tmp/mca403-diag.yIDwIB`.
- `bin/setup_mca.sh --check` → code 0, `GO`, 6 étapes à faire.
- `bin/setup_mca.sh`, sans terminal ni `CONFIRM_SETUP` → code 2, refus avant tout effet : « API injoignable : démarrer en premier avec bin/platform_mca.sh start pour contrôler la trace ».

**Contradiction avec `plan.md` §8 (point 4)** : « `--check` jusqu'à GO, puis `setup_mca.sh` » ne suffit pas. Lu dans le code, non lancé : `platform_owner_check` (`code/mca/tools/platform_folder.sh`) refuse l'installation tant qu'un reçu ou le contexte kubectl reste sans API ; `bin/platform_mca.sh:562` répond au démarrage « aucun cluster : installer d'abord » ; l'essai à blanc, en simple lecture, ne le voit pas. `plateforme_assurer_demarree` (Day-0) prévoit pourtant le « contexte kubectl périmé (cluster supprimé hors MCA) ». C'est un défaut du code, non corrigé ici (aucune modification de code, aucune issue créée) et signalé à l'utilisateur. La cause de la disparition des VM n'est pas connue.

La solution proposée par le diagnostic, `teardown`, est interdite sans demande. Lue sans être lancée : elle retirerait aussi la plateforme de test MCA GitOps gérée `test-gitops-1-mca-studio2` et ses dossiers (`.local/state/gitops-test.json`, phase `ready`). Rectification de `design.md` §9 : l'option 3.2 aurait été bloquée elle aussi, par le contexte kubectl.

Rétabli : `mca-studio2` sur `mca-395-banc-studios` à `e92f806c`, propre. Aucun fichier de `.local` déplacé ni supprimé, `~/.kube/config` inchangé, aucune VM créée. Question 4 : `design.md` §10. Tests de code non lancés (suivi seul).

## 2026-11-25 21:28 — utilisateur et Claude (Sonnet 5.5, exécution lot 5), suppression demandée, refusée par l’outil

Message de l'utilisateur, mot pour mot : « "Le problème. Une plateforme de ce nom a été installée ici le 21/11" supprime la ». Lecture retenue : supprimer la seule plateforme disparue `mca-studio2`, sans toucher à `test-gitops-1-mca-studio2` ni à une autre.

Relevé en lecture seule sur `MacStudio2` : `kiac get clusters`, `container list --all` et `container volume list` vides ; seul le réseau `default` ; l'entrée `mca-studio2-context` (cluster et utilisateur `kiac-mca-studio2`) n'est partagée avec aucune autre, et le contexte courant est `mca-cluster-context`.

La commande de suppression (trois `kubectl config delete-…`, puis le reçu et l'état) a été **refusée par le classificateur du mode automatique de Claude Code** (« Destructive or Unwanted Actions »). Non contournée. Relu ensuite : les six contextes et les deux fichiers sont là, `mca-studio2` propre sur `mca-395-banc-studios`. Une commande de lecture groupée, qui listait aussi `.local/secrets` et `~/.kiac`, avait été refusée avant ; non rejouée.

Rectification de `design.md` §10, lue dans le code, non lancée : l'option 4.2 ne débloquerait pas non plus. `teardown` appelle `platform_owner_check mutate`, qui refuse tant que le reçu existe sans API, et aucun code n'efface `platform-installation.json`, même après une destruction. Les jetons et l'état sont, eux, ceux que la destruction de MCA efface (`bin/mca-init-day0-kiac_mca.sh`, ligne 5845).

Gestes remis à l'utilisateur, à lancer dans son terminal :

```bash
(
cd /Users/fire/code/projects/arm/mca-studio2 || exit 1
[ "$(scutil --get LocalHostName)" = MacStudio2 ] || { echo "PAS MacStudio2 : arrêt"; exit 1; }
L="$(kiac get clusters)" || { echo "kiac muet : arrêt"; exit 1; }
printf '%s\n' "$L" | awk '$1=="mca-studio2"{f=1} END{exit !f}' && { echo "le cluster existe : arrêt"; exit 1; }
kubectl config delete-context mca-studio2-context
kubectl config delete-cluster kiac-mca-studio2
kubectl config delete-user kiac-mca-studio2
rm .local/state/platform-installation.json .local/state/mca-etat.json .local/secrets/woodpecker-token.txt .local/secrets/sonar-token.txt
kubectl config get-contexts -o name
)
```

Reçu avant suppression : `mca-studio2`, `installation_id` `8900C780-DD60-4E19-AB1F-569649DD5BFC`, `source_commit` `d44b6ee4`, créé le 21/11/2026 à 21:43 UTC, `state` `installing`. Tests de code non lancés (suivi seul).

## 2026-11-25 21:41 — utilisateur et Claude (Sonnet 5.5, exécution lot 5), suppression faite et passage de relais

Message de l'utilisateur, mot pour mot : « c bon. donne un prompt pour un agent qui va prendre ta suite ».

Vérifié en lecture seule sur `MacStudio2` : plus de contexte `mca-studio2-context` ; `test-gitops-1-mca-studio2-context` et les autres contextes présents, contexte courant `mca-cluster-context` ; reçu, état et deux jetons absents ; `kiac get clusters` → aucune plateforme ; `244Gi` libres ; `mca-studio2` propre sur `mca-395-banc-studios` à `e92f806c`, son `main` local à `8cafccac` (à avancer).

**État à la reprise.** Reste `plan.md` §8, points 4 et 5, avec `mca-studio2` et `mca-studio2`, puis `plan.md` §9, puis le retour d'`mca-studio2` sur `mca-395-banc-studios`. Rien n'est installé ; `bin/setup_mca.sh --check` n'a pas été rejoué depuis la suppression. La case « images et `--verify` » reste ouverte, comme la question 2. Lot 5 non terminé. Tests de code non lancés (suivi seul).

## 2026-11-25 21:57 — utilisateur et Claude (Sonnet 5.5, exécution lot 5), essai à blanc vert et installation remise à l'utilisateur

Accord de l'utilisateur, mot pour mot : « Reprends le lot 5 d'MCA-403 sur MacStudio2 et termine le ticket. En t'envoyant ce message, je donne mon accord d'exécution pour ce lot jusqu'à la clôture. Travaille seul, au premier plan : aucun sous-agent, aucun workflow. »

Machine `MacStudio2`, contexte visé `mca-studio2-context` (pas encore créé), dossier `mca-studio2` passé sur `main` à `36bf4922` (contient la fusion `faaa1285`).

- `scutil --get LocalHostName` → `MacStudio2` ; `git status --short` vide et aucun commit non poussé avant et après le passage sur `main` ; `git pull --ff-only` → code 0 ; `CLUSTER_NAME=mca-studio2` ; `243Gi` libres ; `kiac get clusters` → aucune plateforme.
- `bin/platform_mca.sh diagnose` → code 1, `PANNE` : `autre-plateforme-sur-ce-mac`, `machines-arretees` ; `cluster-disparu` n'apparaît plus. En attente aussi : images `repair-node` et `ui-runner` décalées dans le cache, `omlx-ecoute-locale` (aucune VM : à revérifier après l'installation), jeton Woodpecker absent. Journal `/tmp/mca403-diag.9RtleQ`. Les solutions qui visent les autres plateformes ne sont pas suivies.
- `bin/setup_mca.sh --check` → code 0, `GO`, 6 étapes à faire. Journal `/tmp/mca403-setupcheck.oinJ6w`.

`bin/setup_mca.sh` n'est pas lancé par l'agent : sa session n'a pas de terminal, et le mot de passe du Mac comme le jeton Woodpecker reviennent à l'utilisateur. Commande remise à l'utilisateur : `cd /Users/fire/code/projects/arm/mca-studio2 && bin/setup_mca.sh`. Un terminal inactif est ouvert dans `mca-studio2/bin` : l'utilisateur est prévenu de ne rien lancer d'autre depuis ce dossier pendant le lot. `mca-studio2` reste sur `main` pendant l'installation ; son retour sur `mca-395-banc-studios` (`e92f806c`) reste à faire. Tests de code non lancés (suivi seul).

## 2026-11-25 22:23 — utilisateur et Claude (Sonnet 5.5, exécution lot 5), lot 5 vérifié et clôture

Message de l'utilisateur après avoir lancé `bin/setup_mca.sh` dans son terminal, mot pour mot : « done ».

Banc : machine `MacStudio2`, contexte `mca-studio2-context`, dossier `mca-studio2` sur `main` à `36bf4922` (contient la fusion `faaa1285`), dépôt d'infra à `98567825`. Installation, lue dans `.local/state/setup-report.txt` (la sortie du terminal n'a pas été vue) : 2026-11-25 22:18, `VERT : plateforme installée, vérifiée, en Pause`, 19 min.

`--verify` : `bin/mca-init-day0-kiac_mca.sh --verify` → **EXIT=0**, `CONTRÔLES RÉUSSIS AVEC RÉSERVES`, 26 contrôles réussis, aucun échec, préflight oMLX réussi (ce n'est pas le code 3). Les 5 points « en attente d'amorçage » : Renovate pas encore passé, état de sa base de failles inconnu, plateforme en Pause, `mca-cluster` et `mca-studio` sans réponse sur le réseau local. Journal `/tmp/mca403-verify.vfpRxY`. Santé avant ce contrôle : 2 nœuds `Ready`, aucun pod hors `Running` ou `Completed`, 8 applications `Synced Healthy`, Forgejo HTTP 200.

`--governance-status` → code 0, `Verdict : À JOUR` (rôle master, 7 applications `Synced / Healthy` à `98567825`, porte SonarQube conforme).

Images. `repair-node` → `docker.io/local/mca-repair-node:src-c40a01053835d8b1`, `ui-runner` → `docker.io/local/mca-ui-runner:src-bbbfb72fa890b2bd`. Même référence dans `versions.lock` du cache (archives écrites le 25/11 à 22:04 et 22:05), dans `values-published.yaml` du dépôt d'infra et sur les deux nœuds ; le contrôleur nomme `repair-node` dans `MCA_IMAGE_REPAIR_NODE`. Avant l'installation, le diagnostic signalait pour ces deux images un cache divergent des sources (`src-54c7c95500f39752`, `src-8db54f7d0e9f5318`) ; il ne le signale plus. Le contrôle « images alignées » de `--verify` couvre les deux (sources, archive du cache, magasin, chaque nœud, dépôt d'infra), même si son message ne nomme que le contrôleur (`verify_local_images_alignment`).

Limites de cette preuve. Le contrôleur ne reçoit pas `MCA_IMAGE_UI_RUNNER` : le gabarit ne la pose que si un projet a un contrat d'interface, et aucun n'en a ici. Aucun job de réparation ni de test d'interface n'a été lancé : les deux images sont reconstruites, publiées et présentes sur les nœuds, pas exercées. Le comportement du correctif reste prouvé par les tests automatiques déjà verts.

`kiac get clusters` → `mca-studio2`, `2/2 running`. `bin/platform_mca.sh status` → `EN PAUSE`, la plateforme reste installée. `bin/platform_mca.sh diagnose` après l'installation → code 0, `INCOMPLET` (réserves : pairs du réseau local, commit d'un autre Mac différent) ; `omlx-ecoute-locale` n'apparaît plus et oMLX répond depuis le contrôleur (HTTP 200).

Effets de l'installation sur le Mac : le contexte courant de `kubectl` est passé d'`mca-cluster-context` à `mca-studio2-context`, non rétabli (configuration globale) ; `/etc/hosts` vise la nouvelle plateforme.

**Écart à signaler.** La demande interdisait « toute action vers MacStudio1, MacStudio3 ou FastBookPro ». Les commandes du projet demandées pour ce lot sondent d'elles-mêmes les autres Mac de la table : requêtes HTTP sur le port 30080 et, par SSH, `date`, `git rev-parse HEAD` et `bin/platform_mca.sh status --json` dans leur dossier (`diagnostic_helper.py`, `lan_remote_identity`). Le diagnostic lancé après l'installation a obtenu de `macstudio1.local` le commit `e92f806c` du dossier `mca-studio` ; vers `mca-cluster` (FastBookPro), le pair n'a pas été joint en SSH ; MacStudio3 était introuvable. D'après le code, ces commandes ne font que lire. L'agent ne l'avait pas vu avant de les lancer. Aucune autre action n'a visé ces Mac.

`mca-studio2` est revenu sur `mca-395-banc-studios` à `e92f806c`, propre, sans commit non poussé. Cette branche précède le correctif : une vérification lancée de là signalera des images différentes tant qu'elle n'a pas rejoint `main` (`design.md` §9). L'effet des nouvelles images sur les autres dossiers de ce Mac (magasin partagé, MCA-402) n'a pas été vérifié. La plateforme `test-gitops-1-mca-studio2` et ses dossiers n'ont pas été touchés.

**Reste ouvert, hors des cases.** MacStudio3 reste sans plateforme : la réponse « 1. 1 » (`design.md` §8) n'est pas réalisée. La question 2 (copie d'`mca-studio` sur MacStudio3) reste ouverte, la copie à l'arrêt. Constats signalés à l'utilisateur, non corrigés et sans issue créée : l'essai à blanc dit `GO` alors que l'installation refuse quand un reçu ou un contexte reste sans cluster (entrée de 21:07) ; `--verify` avertit que le scan périodique de la production de `demo-app` a échoué (`package-lock.json` absent, vide ou illisible), non examiné.

**Clôture.** Dernière case cochée, étiquette `in progress` retirée, déplacement dans `past/` dans un commit à part (`plan.md` §9). Les entrées des fils d'MCA-389, MCA-395 et MCA-402 étaient déjà faites. Contrôle complet non rejoué (demande de l'utilisateur) : depuis la fusion, hors suivi, seul `docs/architecture/controller.md` a changé sur `main`, avec son test vert (entrée de 19:37).
