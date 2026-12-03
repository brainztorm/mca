## 2026-11-17 15:00 — utilisateur

« ça doit etre plus claire dans le retour des tests. propose les modifications nécessaires dans une nouvelle issue : faire simple : a la suite des tests le user doit avroi le message "mettre a jour ... via offline_image ..." »

## 2026-11-17 15:00 — Codex

Création expressément demandée, dans future sur main ; proposition uniquement. Aucun changement de code, de script, de configuration, de cache ou de plateforme. Aucun agent délégué et aucun test de code lancé.

Recherche : code/tests/test_download_script_helpers.sh, fonction controle_archives_locales, signale actuellement les archives refusées sans donner la commande de préparation. code/mca/tools/lancer_controles.py restitue les sorties des contrôles en échec, puis termine par le verdict global ; le conseil doit rester visible à cette fin, y compris dans le parcours séquentiel. Le banc simule aussi un cache périmé attendu : ces messages internes ne doivent pas provoquer une fausse recommandation. La détection doit donc venir du refus du cache réel, sans simple recherche du mot « périmée » dans toutes les sorties.

Modification proposée : un conseil final conditionné à ce refus, une seule fois, avec la commande publique existante sans option. Points de modification pressentis : code/tests/test_download_script_helpers.sh (signal du refus réel), code/mca/tools/lancer_controles.py (conseil final), tests pertinents du lanceur et du helper (conditions d'affichage) et docs/testing/strategy.md (explication). Aucun nouveau préflight, aucune réparation automatique, aucune modification des règles de validation ou du comportement du moteur n'est proposée dans ce ticket. Le choix technique précis reste à concevoir après restitution de cette proposition ; aucun plan d'exécution n'est engagé.

Vérifications documentaires prévues pour cette création : règles du projet CONFORMES et git diff --check. Les manuels de commandes décrivent déjà le script sans option et --only controller ; aucun comportement existant n'étant modifié, aucune documentation de référence n'est changée à ce stade. Deux fichiers créés : issue.md pour le besoin, le message proposé et ses critères ; comments.md pour la demande, les points de code identifiés et les limites. Les conclusions détaillées sur les causes de MacStudio2 restent dans MCA-374.

## 2026-11-18 18:50 — utilisateur

« reprends le MCA-375 et dis moi si tout est pret pour qu'un executeur implemente ce qu'il y a a faire. Si oui, donne le prompt de l'executeur Si non, complete ce qui manque et propose un arbitrage si nécessaire » ; puis, pendant le travail : « lorsque tu pourras enregistrer ton travail déja commencé , fait une pause ».

## 2026-11-18 18:50 — Claude (Fable 5.2)

Constat : l'issue n'était pas prête pour un agent d'exécution. Elle ne contenait que issue.md et comments.md, sans conception, sans plan ni supervision.md, et aucune branche mca-375 n'existe.

Travail enregistré avant la pause demandée : research.md (faits relevés dans le code, lecteurs du verdict, commande à conseiller, bancs de tests existants) et design.md (ce que verra l'utilisateur, cas sans conseil, signal par fichier témoin entre le script de test et le lanceur, tests prévus, documents à mettre à jour). Travail fait seul, au premier plan, sans agent délégué. Aucun code, script, configuration ni cache modifié ; aucun test de code lancé.

Banc du relevé : MacStudio1, dossier /Users/fire/code/projects/arm/mca, main à 2cd7b322, lecture seule. Le cache d'images de ce dossier est conforme pour les trois images locales attendues (controller, ci-tools, repair-node : étiquette de l'archive égale au verrou) ; le conseil ne peut donc pas y être observé sur le vrai cache, et la preuve de bout en bout est prévue dans un clone jetable avec un dossier de cache vide.

Arbitrage : aucun n'est nécessaire pour réaliser l'« Attendu ». Deux perfectionnements hors plan sont notés dans design.md §6, à la seule décision de l'utilisateur : afficher aussi le conseil en mode ciblé, et le rendre visible dans le filtre des journaux d'AGENTS.md §3.

Reste à faire à la reprise : rédiger plan.md et supervision.md (un seul lot, avec le prompt de l'agent d'exécution), puis poser l'étiquette question. L'issue reste dans future ; son passage dans present et toute exécution attendent l'accord explicite de l'utilisateur.

Contrôles de cette écriture documentaire : python3 code/mca/tools/check_project_rules.py → RÈGLES DU PROJET : CONFORMES ; git diff --check → aucune remarque. Aucun test de code, conformément à la règle des modifications de documentation seule.

## 2026-11-18 18:55 — utilisateur

« reprends MCA-375 avec le msg du précédent agent : "Travail enregistré et poussé (b9d07e54 sur main) ; je suis en pause. […]" Tu t'occupe de bien spécifier ce qu'il y a a faire. ensuite un autre agent fera le design l'implémentation/patch critique.puis un autre agent l'execution »

## 2026-11-18 19:10 — Claude (Opus 5.5)

Le message coupé ci-dessus est le compte rendu de l'agent précédent, dont l'entrée de 18:50 donne la teneur. Organisation retenue, telle que l'utilisateur la décrit : cette spécification, puis la conception de l'implémentation par un autre agent, puis l'exécution par un autre agent. Travail fait seul, au premier plan, sans agent délégué. Aucun code, script, configuration, cache ni plateforme modifié ; aucun test de code lancé (documentation seule).

Fichiers : `specification.md` (nouveau), ce que doit faire le changement, qui fait foi pour la conception, le plan et l'exécution ; `research.md` (§2 précisé, §9 ajouté), les faits vérifiés sur lesquels s'appuie la spécification ; `design.md`, ligne d'état seulement : proposition antérieure à la spécification, à confirmer ou à remplacer par l'agent de conception ; `comments.md`, la demande et ce compte rendu.

La spécification fixe : le texte exact du conseil (deux lignes, espaces ordinaires) et sa place, juste après la ligne AU MOINS UN CONTRÔLE EN ÉCHEC, sur la sortie standard ; son affichage une seule fois, par le seul lanceur, en parallèle comme avec --sequentiel et dans le repli de --cible sur le contrôle complet ; son unique déclencheur, le refus du contrôle de fraîcheur sur le vrai cache (ligne 232 du script de test) ; neuf cas sans conseil ; les contraintes que tout moyen doit respecter (mode séquentiel, signal propre à chaque lancement malgré l'héritage de l'environnement par les lanceurs testés, écritures dans les seuls dossiers temporaires, bash 3.2, fichiers à ne pas modifier) ; neuf tests automatiques, trois preuves réelles, les documents à mettre à jour et la correspondance avec chaque case de l'« Attendu ».

Faits nouveaux par rapport au relevé de 18:50 : le script de test lit aussi le vrai cache par la boucle des lignes 160-167 (archives illisibles ou pas en arm64), et la commande conseillée ne remplace pas une telle archive, elle s'arrête dessus (verify_arch, ligne 642 du script de préparation) : ce cas est exclu du conseil. La suite YAML dépend du magasin du moteur, pas du cache. Le conseil doit sortir sur le même canal que le verdict, sinon leur ordre n'est pas garanti dans un journal. La console lance le contrôle complet dans le terminal de l'utilisateur et ne juge que le code de sortie.

Constat signalé, hors périmètre : le contrôle de fraîcheur ne vérifie pas l'image sonar-scanner, construite elle aussi sur place, que bench_check.sh vérifie. Aucun changement proposé ici (`specification.md` §8, point 5).

`design.md` relu au regard de la spécification : sa proposition (fichier témoin) respecte les exigences E1 à E11 ; il lui manque le test T3 (refus du cache et autre échec) et la preuve P3 (cache conforme au contrôle complet final).

Aucune décision de l'utilisateur n'est nécessaire : le périmètre est celui de l'« Attendu », et les extensions possibles sont notées hors périmètre (`specification.md` §8), conformément à « faire simple ». L'issue reste dans future, sans étiquette question : la suite, la conception de l'implémentation, revient à l'agent que lancera l'utilisateur.

Banc du relevé : MacStudio1 (scutil --get LocalHostName), dossier /Users/fire/code/projects/arm/mca, main à b9d07e54, lecture seule.

Contrôles de cette écriture documentaire : python3 code/mca/tools/check_project_rules.py → RÈGLES DU PROJET : CONFORMES ; git diff --check → aucune remarque. Aucun test de code.

## 2026-11-18 19:15 — utilisateur

« voici les specs du 375 : "La spécification d'MCA-375 est écrite, commitée et poussée sur main (b9ed31ef). […]" Specifie la partie implémentation pour qu'un executeur puisse faire un bon travail d'implémentation alors meme qu'il est moins intelligent que toi. »

## 2026-11-18 19:50 — Claude (Fable 5.2)

Rôle tenu : la conception de l'implémentation, deuxième temps de l'organisation décidée par l'utilisateur. Travail fait seul, au premier plan, sans agent délégué. Aucun fichier de code, de script, de configuration ni de document de référence du dépôt n'est modifié ; aucune branche n'est créée ; rien n'est exécuté du plan. Seuls des documents de l'issue changent.

Fichiers : `design.md` (réécrit) : la conception est confirmée, le fichier témoin est gardé, et neuf décisions de détail tranchent ce que la spécification laissait ouvert ; `plan.md` (nouveau) : les gestes exacts, fichier par fichier, avec les textes à recopier, les ancres, la commande de vérification et le résultat attendu de chaque étape ; `supervision.md` (nouveau) : deux lots, le prompt de chacun, et les contrôles que le superviseur rejoue ; `issue.md` : étiquette question posée ; `comments.md` : la demande et ce compte rendu.

Ce que fixe la conception : le lanceur pose à chaque lancement, après la prise du verrou, un fichier témoin dans un dossier jetable du dossier temporaire du système, donne son chemin à ses contrôles par la variable interne MCA_CHECK_CACHE_REFUSE, qu'il repose toujours sans lire la valeur héritée, et supprime le dossier à sa sortie ; le script de test crée le témoin seulement quand l'appel sur le vrai cache est refusé, par une fonction controle_cache_reel qui remplace l'appel de la ligne 232 ; le lanceur écrit les deux lignes du conseil après le verdict d'échec du contrôle complet si le témoin existe. Cinq fichiers changeront : le lanceur, ses tests, le script de test du cache, la stratégie de tests et le manuel des commandes. `bin/check_all.sh` et le script de préparation des images ne changent pas.

Ce que le plan ajoute à la spécification : un dixième test (T7 bis : le script lancé seul, variable absente, refuse le cache sans s'interrompre ni rien écrire) ; une épreuve du mutant pour les tests qui vérifient une absence de conseil (T4 et T9), qui ne peuvent pas être vus en échec avant le code ; un faux contrôle qui ne réussit que s'il a vraiment créé le témoin, pour que T5 soit rouge avant le code ; le retrait du piège d'erreur dans les sous-shells des cas simulés ajoutés. Les tests d'écran de la console ne sont pas joués pendant l'exécution : ils le sont en entier par le contrôle complet de la validation finale, avant toute fusion.

Deux lots. Lot A, l'exécution : ouverture du ticket sur l'accord écrit dans le prompt, tests vus en échec, code, documents, contrôles touchés, un commit sur la branche mca-375-conseil-images, mutant, preuves P2 et P1, compte rendu au fil ; tout dans des clones sous /tmp, jamais dans le dossier d'atelier. Lot B, la validation finale par le superviseur : contrôle complet dans le dossier d'atelier de MacStudio1, basculé un instant sur le commit livré puis remis sur main (preuve P3), cases cochées, fusion proposée sans être lancée.

Mesures faites pour écrire le plan, sans rien modifier. Banc : MacStudio1 (scutil --get LocalHostName), main à b9ed31ef, un clone jetable de forgejostudio sous /tmp et des fichiers d'essai jetables sous /tmp, supprimés ensuite. Outils : /bin/bash 3.2.57, shellcheck 0.11.0, /opt/homebrew/bin/python3 3.15.0.

Relevé de départ dans le clone neuf, sans cache : code/tests/test_download_script_helpers.sh → code 0, dernière ligne OK, 7 s ; bash -n et shellcheck du même script → aucune remarque ; python3 -m unittest test_lancer_controles → Ran 56 tests, OK, 16 s ; test_check_all_cibles → Ran 29 tests, OK ; test_carte_des_tests → Ran 29 tests, OK ; test_console_catalogue → Ran 39 tests, OK ; python3 code/mca/tools/check_project_rules.py → RÈGLES DU PROJET : CONFORMES.

Cache vide créé dans ce clone seulement : le même script → code 1, dernière ligne ÉCHEC, exactement trois lignes « KO  archive périmée » (controller, ci-tools, repair-node). La preuve P1 prévue repose donc sur un fait mesuré.

Rouge attendu des nouveaux tests du lanceur : la classe de tests du plan, placée dans un fichier d'essai jetable et jouée contre le lanceur non modifié → Ran 5 tests, FAILED (failures=8) ; seul le test d'absence de conseil est vert, comme prévu.

Formes shell du plan, essayées dans un fichier d'essai jetable qui charge le vrai script de préparation et la vraie fonction controle_archives_locales : les trois cas ajoutés sont verts avec la nouvelle fonction et rouges sans elle (code 127, ÉCHEC) ; le témoin est créé par l'appel réel sur un cache vide ; le témoin d'un lanceur englobant n'est jamais créé par les cas simulés ; le script lancé seul ne s'interrompt pas ; shellcheck ne dit rien ; un mutant sans la protection de la variable absente est détecté par le troisième cas. Les blocs écrits dans `plan.md` ont ensuite été comparés caractère par caractère à ceux qui ont été mesurés : identiques.

Non mesuré : le correctif n'a été assemblé ni appliqué nulle part. Le vert des tests une fois le lanceur et le script modifiés, les nombres exacts du mutant, les preuves P1 et P2 avec le code livré, le contrôle complet et P3 restent à voir pendant les lots ; `plan.md` §16 le dit.

Piège trouvé pendant ces mesures, traité dans le plan : le script de test hérite du piège d'erreur du script de préparation qu'il charge ; sans précaution, chaque cas simulé ajouté aurait écrit un faux « Erreur : préparation interrompue ». Les cas du plan retirent ce piège dans leur sous-shell.

Constat hors périmètre, non corrigé et signalé à l'utilisateur : le cas simulé existant du script (ligne 237) écrit déjà cette ligne trompeuse à chaque passage, « Erreur : préparation interrompue (code 1, ligne 237). » ; elle se lit dans le bloc du contrôle quand il échoue, donc juste au-dessus du futur conseil. La retirer serait une modification de plus, à sa seule décision (`design.md` §6).

Autre fait utile aux agents suivants : sur ce Mac, le python3 par défaut de certains terminaux est un Python 3.12 qui n'est pas celui du projet ; le plan fait placer /opt/homebrew/bin en tête du PATH.

État : l'issue reste dans future, avec l'étiquette question : le plan est prêt, et l'exécution attend l'accord explicite de l'utilisateur. Cet accord se donne en lançant le prompt du lot A (`supervision.md` §4.2), qui porte la phrase d'accord ; rien ne s'exécute sans lui.

Contrôles de cette écriture documentaire : python3 code/mca/tools/check_project_rules.py → RÈGLES DU PROJET : CONFORMES ; git diff --check → aucune remarque. Aucun test de code lancé sur le dépôt de l'atelier.

## 2026-11-18 20:20 — utilisateur

« nul ! l'executeur commen a peine qu'il s'arrete ! » puis « corrige moi ça tout de suite ! […] c ta responsabilité direct ! je t'ai dis que ton boulto s'étati de faire en sorte que l'executeur n'esst aucun soucis !!! »

## 2026-11-18 20:25 — Claude (Fable 5.2)

Incident : la première commande du prompt du lot A a échoué dans la session d'exécution, au clone, avec « ssh: Could not resolve hostname localhost: -65563 ». Rien n'a été créé ni modifié.

Cause : la session d'exécution bridait le réseau (bac à sable). Depuis MacStudio1 hors bac à sable, git ls-remote forgejostudio:fire/mca.git main → c04655c4, la tête de main. Défaut de préparation de ma part : le clone avait été essayé depuis ma session seulement, et le prompt ne prévoyait ni test d'accès ni conduite à tenir.

Correction, documents seuls : le prompt du lot A exige les pleins accès pour tout le lot, commence par un test d'accès à la forge, et dit de relancer hors du bac à sable au lieu de s'arrêter ; les prérequis du lot A et le tableau des cas prévus de `plan.md` le disent aussi, y compris pour un test refusé sur un processus, un signal ou un fichier de /tmp.

Fait relevé : la forge myForge (fastbookpro) a main à 2cd7b322, en retard des commits d'MCA-375 ; elle n'est pas en cause et n'a pas été touchée.

Contrôles : python3 code/mca/tools/check_project_rules.py → CONFORMES ; git diff --check → aucune remarque.

## 2026-11-18 20:30 — utilisateur

« J'autorise le passage d'MCA-375 dans present/ et l'exécution du lot A de son plan (conseil de mise à jour des images locales après le verdict d'échec du contrôle complet), avec ses tests, ses documents et ses preuves P1 et P2, et rien d'autre. »

## 2026-11-18 20:36 — Codex (GPT-6, exécution)

Banc → `scutil --get LocalHostName` a donné `MacStudio1`. Suivi dans `/tmp/mca-375-suivi`, code dans `/tmp/mca-375`, preuves dans `/tmp/mca-375-preuve` sur `mca-375-conseil-images` au commit `183520248e9329d5c73377740be92161633c8c04`. Journaux dans `/tmp/mca-375-journaux/`.

Relevé de départ → `code/tests/test_download_script_helpers.sh` a donné `EXIT=0`, `OK`. `PYTHONPATH=code/tests python3 -m unittest test_lancer_controles` a donné `Ran 56 tests in 15.459s`, `OK`.

Rouge du lanceur → `PYTHONPATH=code/tests python3 -m unittest -v test_lancer_controles.ConseilCacheTests` a donné `EXIT=1`, `Ran 5 tests in 0.722s`, `FAILED (failures=8)`, huit échecs et zéro erreur. Seul `test_echec_sans_rapport_avec_le_cache_aucun_conseil` était vert.

Vert du lanceur → `PYTHONPATH=code/tests python3 -m unittest test_lancer_controles.ConseilCacheTests` a donné `Ran 5 tests in 0.715s`, `OK`. `PYTHONPATH=code/tests python3 -m unittest test_lancer_controles` a donné `Ran 61 tests in 15.645s`, `OK`.

Rouge du script → `/bin/bash -n code/tests/test_download_script_helpers.sh` a donné `SYNTAXE=0`. `code/tests/test_download_script_helpers.sh` a donné `EXIT=1`, `ÉCHEC` et trois lignes : `  KO  cache refusé : code 127 ou témoin absent `, `  KO  cache absent : code 127 ou témoin créé `, `  KO  cache refusé sans témoin donné : code=127`. Le journal compte trois `controle_cache_reel: command not found`.

Vert du script → `code/tests/test_download_script_helpers.sh` a donné `EXIT=0`, `OK`, zéro ligne `KO` et les trois lignes `  ok  cache refusé : code 1 et témoin du lanceur créé`, `  ok  cache absent : code 0 et aucun témoin`, `  ok  cache refusé sans témoin donné (script lancé seul) : code 1, rien n'est écrit`. `shellcheck code/tests/test_download_script_helpers.sh` a donné `SHELLCHECK=0`, sans avertissement.

Contrôle du §8, syntaxe → `/bin/bash -n code/tests/test_download_script_helpers.sh` a donné `1 SYNTAXE=0`.

Contrôle du §8, ShellCheck → `shellcheck code/tests/test_download_script_helpers.sh` a donné `2 SHELLCHECK=0`, sans avertissement.

Contrôle du §8, script → `code/tests/test_download_script_helpers.sh` a donné `3 EXIT=0 OK`.

Contrôle du §8, lanceur → `PYTHONPATH=code/tests python3 -m unittest test_lancer_controles` a donné `4 EXIT=0 Ran 61 tests in 15.815s  OK`.

Contrôle du §8, suites touchées → `PYTHONPATH=code/tests python3 -m unittest test_check_all_cibles test_carte_des_tests test_console_catalogue` a donné `5 EXIT=0 Ran 97 tests in 14.119s  OK`.

Contrôle du §8, règles → `python3 code/mca/tools/check_project_rules.py | tail -1` a donné `RÈGLES DU PROJET : CONFORMES (0 exception(s) de la reprise en cours)`.

Contrôle du §8, diff → `git diff --check` n'a rien affiché et a donné `7 DIFF=0`.

Contrôle du §8, espaces → recherche par `grep -c` des deux espaces insécables dans les fichiers de `git diff --name-only` → chaque fichier a donné `0` : `code/mca/tools/lancer_controles.py`, `code/tests/test_download_script_helpers.sh`, `code/tests/test_lancer_controles.py`, `docs/manuals/commands/all-commands.md`, `docs/testing/strategy.md`.

Contrôle du §8, périmètre → `git status --short` a donné cinq lignes ` M `, une par fichier prévu au §0.2.

Mutant → `grep -c '^    if True:$'` sur la copie a donné `1`. `PYTHONPATH=code/tests python3 -m unittest test_lancer_controles.ConseilCacheTests test_lancer_controles.VerdictTests` a donné `EXIT=1` et `FAILED (failures=6)` en dernière ligne. Les comptes des échecs ciblés sont `2` pour `test_echec_sans_rapport_avec_le_cache_aucun_conseil` et `1` pour `test_un_echec_est_signale_avec_sa_sortie_en_entier_et_un_code_non_nul`.

P2, cache absent → `python3 code/mca/tools/lancer_controles.py --racine "$PWD" --shell "Fonctions du script 1 (test_download_script_helpers.sh)" "$CMD"`, avec `CMD` valant `code/tests/test_download_script_helpers.sh | tee /dev/stderr | tail -1 | grep -qx "OK"`, a donné `EXIT=0`, dernière ligne `TOUS LES CONTRÔLES SONT VERTS`, zéro conseil.

P1, cache refusé en parallèle → `python3 code/mca/tools/lancer_controles.py --racine "$PWD" --shell "Fonctions du script 1 (test_download_script_helpers.sh)" "$CMD"`, avec la même valeur de `CMD` qu'en P2 et zéro entrée dans le dossier de cache avant le passage, a donné `EXIT=1`. Dernières lignes dans l'ordre : `AU MOINS UN CONTRÔLE EN ÉCHEC` / `Mettre à jour les images locales via : bin/offline_images_download_script_kiac_mca.sh` / `(Internet nécessaire ; peut télécharger ou reconstruire des images)`. Comptes : un conseil, trois `KO  archive périmée`, un `ÉCHEC IMMÉDIAT`.

P1, cache refusé en séquentiel → `python3 code/mca/tools/lancer_controles.py --racine "$PWD" --sequentiel --shell "Fonctions du script 1 (test_download_script_helpers.sh)" "$CMD"`, avec la même valeur de `CMD` qu'en P2, a donné `EXIT=1`. Dernières lignes dans l'ordre : `AU MOINS UN CONTRÔLE EN ÉCHEC` / `Mettre à jour les images locales via : bin/offline_images_download_script_kiac_mca.sh` / `(Internet nécessaire ; peut télécharger ou reconstruire des images)`. Comptes : un conseil, trois `KO  archive périmée`. `git status --short` est vide dans le clone de preuve.

Fichiers modifiés → `code/tests/test_lancer_controles.py` ajoute cinq tests du conseil. `code/mca/tools/lancer_controles.py` crée le témoin, affiche le conseil sous la condition prévue et documente ce fonctionnement. `code/tests/test_download_script_helpers.sh` relaie le refus du vrai cache et ajoute trois cas du script. `docs/testing/strategy.md` décrit le comportement et précise le commentaire sur le cache. `docs/manuals/commands/all-commands.md` documente le conseil dans la ligne de `bin/check_all.sh`.

Contrôles réservés au lot B → contrôle complet, `test_console_ui` et P3 non exécutés. Aucune case d'` Attendu ` cochée.

État Git → dans `/tmp/mca-375` et `/tmp/mca-375-suivi`, `git status --short` est vide et rien à pousser.

Constat hors périmètre → le cas simulé préexistant de cache périmé écrit une fois `préparation interrompue` à cause du piège hérité. Les nouveaux cas n'ajoutent aucune occurrence.

## 2026-11-18 21:20 — Codex (reprise et vérification du lot A)

Accord de l’utilisateur : « Tu reprends le lot A d’MCA-375 sur MacStudio1. Je t’autorise à reporter sur le GitHub principal le suivi et le code déjà livrés, puis à corriger les deux écarts de supervision décrits ci-dessous. Travaille seul, au premier plan. Le lot B, le contrôle complet, la fusion et la clôture restent hors de cet accord. »

Banc : `scutil --get LocalHostName` → `MacStudio1`. Clone neuf GitHub dans `/tmp/mca-375.GRQfEc/mca`. Contrôles hors cluster. Le cache d’essai, d’abord absent puis présent et vide, est celui de ce seul clone. Les journaux locaux du passage sont dans le dossier parent du clone.

Avant écriture, `git ls-remote --heads` a donné sur GitHub `main` à `c2f19c9b40ac7789101bb4e8c4ecf216b68ded30` et aucune branche MCA-375. Forgejo a répondu avec `main` à `34d3e67ab40713872dfb239ea66d3d7d3ec11d0a` et la branche à `183520248e9329d5c73377740be92161633c8c04`.

Correspondances Forgejo → GitHub, dans l’ordre des `git cherry-pick -x` sur `main` : `b9d07e54` → `8c8d03f7`, `b9ed31ef` → `eb3cd14d`, `c04655c4` → `9183ec8f`, `0d84391e` → `1db23c4a`, `9dc8a90e` → `28ddb389`, `8edeb9a1` → `28a44706`, `a6c73b38` → `1a43aad7`, `34d3e67a` → `f4121fdb`. Le dossier de départ et le dossier importé ont chacun été comparés avec Forgejo par `git diff --exit-code`. `git diff-tree -r -M100% --name-status 28a44706` a donné sept renommages à 100 %. Les sept documents sont dans `present`, avec l’étiquette `in progress` et cinq cases ouvertes. Le fil historique est conservé.

Sur `mca-375-conseil-images`, `183520248e9329d5c73377740be92161633c8c04` → `5e0272ea8715201b9c009ad4ab6007bffe8f7252`. Avant publication, `git diff --exit-code` entre ces SHA sur les cinq fichiers livrés a confirmé l’égalité des contenus. Le nouveau correctif testé et publié est `2364ba71ab89fa9547387d5a6aacae56a676f6eb`.

Régression : après ajout du test et avant le correctif, `code/tests/test_download_script_helpers.sh` → code 1 et `KO cache refusé avec fichier hérité`, le contenu connu étant tronqué malgré le code 1 de la fonction de contrôle. Après le correctif, le script de tests donne `OK` avec cache absent et le cas de régression confirme le code 1 avec contenu intact. En lancement autonome avec cache vide, `MCA_CHECK_CACHE_REFUSE="$HERITE" code/tests/test_download_script_helpers.sh` → code 1, trois archives périmées et `cmp -s` confirme le contenu intact du fichier jetable.

Contrôles sur le SHA corrigé : `/bin/bash -n code/tests/test_download_script_helpers.sh` et `shellcheck code/tests/test_download_script_helpers.sh` → 0, sans avertissement. `PYTHONPATH=code/tests python3 -m unittest test_lancer_controles` → 61 tests, OK, avec le test du verrou et son SIGKILL. `PYTHONPATH=code/tests python3 -m unittest test_check_all_cibles test_carte_des_tests test_console_catalogue` → 97 tests, OK. `python3 code/mca/tools/check_project_rules.py` → CONFORMES. `git diff --check` → 0.

Pour P2 et P1, le contrôle est celui déclaré dans `bin/check_all.sh`, extrait avec `sed`. `CMD` vaut `code/tests/test_download_script_helpers.sh | tee /dev/stderr | tail -1 | grep -qx "OK"`.

```bash
TMPDIR="$TEMPO" python3 code/mca/tools/lancer_controles.py --racine "$PWD" --shell "Fonctions du script 1 (test_download_script_helpers.sh)" "$CMD"
TMPDIR="$TEMPO" python3 code/mca/tools/lancer_controles.py --racine "$PWD" --sequentiel --shell "Fonctions du script 1 (test_download_script_helpers.sh)" "$CMD"
find "$TEMPO" -type d -name 'mca-check-*' -print
```

P2 en parallèle, cache absent, `TMPDIR=/tmp/mca375-preuve.aQELJ3` → code 0, `TOUS LES CONTRÔLES SONT VERTS`, zéro archive périmée, zéro conseil. P1 en parallèle, cache vide, `TMPDIR=/tmp/mca375-preuve.vSaei4` → code 1, trois archives périmées, un conseil et un `ÉCHEC IMMÉDIAT`. P1 séquentiel, cache vide, `TMPDIR=/tmp/mca375-preuve.u07TXA` → code 1, trois archives périmées et un conseil. Dans les deux passages P1, les trois dernières lignes sont conformes au §0.1 du plan, avec le conseil sur la ligne qui suit immédiatement le verdict d’échec. La commande `find` ne renvoie aucun répertoire témoin dans chacun des trois `TMPDIR`. L’exception SIGKILL prévue par E9 reste couverte par son test.

Lot A corrigé et vérifié. Les cinq cases restent ouvertes. Le lot B, le contrôle complet, la fusion et la clôture restent en attente.

## 2026-11-18 21:26 — Codex (GPT-6, supervision)

Lot A conforme. Vérification indépendante sur MacStudio1, hors cluster, dans `/tmp/mca375-revue.8CUdQu/clone`. Sur GitHub, `git ls-remote --heads origin` a confirmé `mca-375-conseil-images` au commit testé `2364ba71ab89fa9547387d5a6aacae56a676f6eb` et `main` à `5ea80f75f681242cb6dc52ec5ee27c08095abe50` avant cette entrée.

Les huit reports du suivi portent les identifiants Forgejo dans l’ordre. `git diff --exit-code 34d3e67a f4121fdb` limité au dossier du ticket confirme le même contenu. Le déplacement `28a44706` contient sept renommages purs. Le commit d’MCA-62 `ec1151e7` est présent sur `main`. Le ticket est dans `present/`, avec l’étiquette `in progress` et ses cinq cases ouvertes.

`git diff --exit-code 18352024 5e0272ea` sur les cinq fichiers livrés confirme leur identité. La branche comporte deux commits propres. Le second change uniquement le script de tests du cache. Les deux lignes du conseil figurent chacune une fois dans chacun des quatre fichiers prévus. Les cinq fichiers ne contiennent aucune espace insécable. `git diff --check origin/main...HEAD` dans le clone de supervision et le contrôle des règles réussissent. Le lanceur et ses tests sont identiques à ceux de la première supervision, où les épreuves de l’ancien lanceur et du mutant avaient respectivement produit huit et six échecs attendus.

`/bin/bash -n` et `shellcheck` réussissent sur `code/tests/test_download_script_helpers.sh`. Le script termine par `OK`, avec le nouveau cas du fichier hérité au vert et une seule occurrence de la ligne préexistante « préparation interrompue ». Avec `PYTHONPATH=code/tests`, `python3 -m unittest test_lancer_controles` donne 61 tests OK et `python3 -m unittest test_check_all_cibles test_carte_des_tests test_console_catalogue` donne 97 tests OK.

Le vrai lanceur a exécuté la commande du cache extraite de `bin/check_all.sh`, avec un `TMPDIR` neuf par passage. P2 (cache absent) donne le code 0, le verdict vert, zéro archive périmée et zéro conseil. P1 (cache vide), en parallèle puis en séquentiel, donne dans chaque mode le code 1, trois lignes d’archives périmées, puis le verdict suivi immédiatement du conseil et de sa précision, une seule fois. L’annonce d’échec immédiat apparaît une fois en parallèle. Après chacun des trois passages, `find` dénombre zéro répertoire témoin dans le répertoire temporaire utilisé.

En lancement autonome avec le cache refusé, `MCA_CHECK_CACHE_REFUSE` désignant un fichier de supervision prérempli, le script rend 1 et `cmp` confirme un contenu identique octet par octet. Le cache d’essai est celui du clone jetable. Le contrôle complet sur le cache de l’atelier, les tests d’écran et P3 restent à réaliser au lot B.

## 2026-11-18 21:42 — Codex (GPT-6, supervision)

Lot B conforme, preuve P3. Banc de validation hors cluster sur MacStudio1, dans `/Users/fire/code/projects/arm/mca`, au commit `2364ba71ab89fa9547387d5a6aacae56a676f6eb`. Accord de l’utilisateur « J’autorise la bascule temporaire de mon atelier /Users/fire/code/projects/arm/mca sur ce SHA, un contrôle complet bin/check_all.sh avec un fichier d’état jetable, puis le retour au SHA de main relevé juste avant la bascule. »

Avant la bascule, `git status --porcelain` est vide et `git ls-remote --heads origin main mca-375-conseil-images` confirme `main` à `5cdbe0466e176bb36c343a1e4a550afe82019fca` et la branche au commit validé au lot A. Depuis la divergence `f4121fdb`, `git log` et `git diff` ne montrent aucun changement de `main` hors de `issues/`. `pgrep` ne trouve aucun autre contrôle. `container system status` indique `running` et le cache d’images est présent.

Un seul `bin/check_all.sh`, avec `MCA_ETAT_FICHIER` pointant vers un chemin jetable dans `/tmp`, rend `EXIT=0`. Journal conservé dans `.local/state/validation-mca375/check-all-2364ba71.log`. Le journal indique `Ran 1701 tests in 756.353s` puis `OK (skipped=1)` pour Python. Le test de signature est sauté sur le Python hôte et le journal indique son exécution dans l’image du contrôleur par `test_gitops_yaml`. La suite `test_console_ui.py` indique `Ran 356 tests in 527.489s` puis `OK`. Dernière ligne exacte `TOUS LES CONTRÔLES SONT VERTS`. `grep -c 'Mettre à jour les images locales'` donne 0 et le journal ne contient aucune ligne d’échec.

Après le contrôle, `git branch --show-current` donne `main`, `git rev-parse HEAD` donne le SHA relevé avant la bascule et `git status --short` est vide. `find .local/offline-images -newer` avec le journal comme référence dénombre 0 entrée, tout comme le relevé depuis la création du journal. Les lots A et B démontrent les cinq cases d’« Attendu », cochées selon `specification.md` §10.

## 2026-11-18 21:47 — Codex (GPT-6, clôture)

Accord de l’utilisateur pour la fusion et la publication sur GitHub : « ? mon ok veut dire go ... et met sur github ! »

La fusion `3841b5e3` intègre `mca-375-conseil-images` dans `main` sur le dépôt GitHub `brainztorm/mca`. La comparaison `git diff --exit-code 2364ba71 3841b5e3 -- . ':(exclude)issues'` donne le code 0. Le contrôle complet du lot B sur MacStudio1 couvre donc le contenu publié. Les cinq critères d’acceptation sont cochés et l’étiquette `in progress` est retirée pour la clôture.
