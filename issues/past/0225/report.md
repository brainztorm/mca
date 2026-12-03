# Audit de la conception et de la documentation — 28/10/2026

Revue demandée par l'utilisateur le 28/10/2026 au soir (*« vérifie toute la plate-forme … plutôt dans la conception, dans les documents … si tu trouves des choses … laisse-les en arbitrage pour demain »*). **Rien n'a été corrigé** : chaque constat est une proposition, à trier avec l'utilisateur (arbitrage D28, `PLAN_AND_REVIEW.md` §5).

**Méthode** : huit lectures indépendantes en parallèle, en lecture seule, une par angle (§1 à §8), chaque constat prouvé par fichier:ligne ; plus une vérification du cluster et du dépôt par l'agent principal (§0). Durée : 10 minutes. **Limite** : les constats n'ont pas été contre-vérifiés par une seconde lecture adverse (manque de temps) ; ceux du §1, qui touchent le comportement du contrôleur, sont à confirmer dans le code avant toute décision. Plusieurs angles ont trouvé le même défaut (doublons signalés tels quels : ils confirment le constat).

## Synthèse pour décider
- **Le plus important (conception)** : §1 — d'après la lecture du code, la règle R1/D24 (« une PR de sécurité passe avant toutes les autres ») ne serait appliquée qu'en partie : une PR qui retire une faille n'est reconnue comme PR de sécurité qu'en mode OSV progressif, et avant son étape `security-gate` une PR de sécurité non étiquetée ne retient personne. À confirmer, puis à corriger (tâche à ouvrir, sur accord).
- **Le plus répandu** : le renommage en anglais (T83, rupture nette D23) n'est pas fini dans la documentation, et pas tout à fait dans les scripts. `AGENTS.md` §2 interdit `reset_mca.sh platform|tout`, mais le niveau `tout` n'existe plus : l'interdiction réelle de `all` (qui détruit le cluster et le cache d'images) **n'est pas écrite**. `ALL_COMMANDS.md`, `USER_ACCEPTANCE_TEST_PLAN.md` et `CHOIX_A_REVOIR.md` citent des commandes qui ont disparu (`remise-a-zero`, `etat`, `quitter`, `retirer`…). Les deux premiers sont lus par la console : leur correction suit le traitement réservé au code (D27).
- **L'état du projet est faux à la première lecture** : « Où en est-on (22/10/2026) » dit « aucun arbitrage ouvert » (trois le sont : D25, D26, D27) et donne comme en attente T46, T47 et T48, qui sont terminées ; §4.1 et plusieurs statuts (T22, T45, T86, D18/D22/D24) sont périmés ; la fiche D15, tranchée, est restée au §5.
- **Les règles de travail se contredisent** : `PLAN_AND_REVIEW.md` §0 (lu en premier) exige `check_all.sh` avant chaque tâche et chaque commit, sans exception pour la documentation, et prévoit « à commiter par l'utilisateur », alors qu'`AGENTS.md` dit le contraire (règle du 28/10). La règle n° 2 en est absente.
- **La recette ne suit plus le produit** : rien sur les états de la plateforme (T77) ni sur l'ordre « sécurité d'abord » (T85) ; le registre des campagnes est vide alors que le Quick Start a été joué le 28/10 (KO) ; plusieurs scénarios reposent sur le mode dégradé, à ré-arbitrer (D25).
- **Rangement** : documents d'étude et d'avis déjà réalisés, à archiver dans `legacy/` ; `CHOIX_A_REVOIR.md` n'est suivi par aucune tâche.

## 0. Vérifications faites par l'agent principal (cluster et dépôt, en lecture seule)
- **Cluster** : deux nœuds `Ready` ; aucun pod hors `Running`/`Completed` ; état enregistré `pause` (ConfigMap `mca-system/mca-plateforme-etat` et `.mca-etat.json`, geste « fin du test ») ; Mac : 256 Go libres (`df -h /System/Volumes/Data`), donc au-dessus du seuil de 100 Go, et l'alerte disque du 15/10 en tête du plan n'a plus lieu d'être (voir §2). PVC `woodpecker/maven-cache` `Pending` depuis le 13/10 : normal (`WaitForFirstConsumer`, liée au premier pipeline Maven), aucune action.
- **Dépôt** : un worktree d'agent oublié, `.claude/worktrees/agent-a39b3457e4de07dda` (branche `worktree-agent-a39b3457e4de07dda`, dernier commit du 23/10), avec **des modifications de code non commitées** (`mca_controller.py`, `recette_mca.sh`, `test_mca_controller.py`). Rien n'a été supprimé. À décider : regarder ce travail, puis le reprendre ou le jeter (`git worktree remove`).
- *Suite donnée le 29/10/2026 (D28) : worktree jeté (copie du brouillon dans `/tmp`), `console-pas-a-pas` fusionnée dans `main` puis supprimée ; une seule branche.*
- **Branches** : `console-pas-a-pas` a **76 commits** de plus que `main`, qui n'a rien de plus. Tout est poussé (`git log @{u}..` vide). À décider : quand fusionner dans `main`.

## 1. Conception : le contrôleur face aux règles de gestion (R1 « sécurité d'abord », D24)

### controleur-1 — [haute] R1/D24 : une PR qui retire une faille n'est reconnue « PR de sécurité » qu'en mode OSV progressif ; une PR de développeur (ou de Renovate dans un projet strict, sans étiquette) qui corrige une faille ne fait jamais passer la sécurité d'abord
- **Preuve** : mca_controller.py:228-231 `is_security_update` lit seulement `results.security.details.removed` (docstring : « preuve : porte OSV progressive ») ; mca_core.py:1078-1108 `evaluate_osv` (mode absolu) ne renvoie jamais `removed` (`return "pass", {"exceptions_used": ...}`) ; mca_core.py:323-337 `policy_for` met en mode strict / OSV absolu tout auteur hors de `actors` (par défaut seulement `renovate`). La règle (ARCHITECTURE_ET_DECISIONS.md:110) dit pourtant « puis PR qui retirent une faille de `main` », sans condition d'auteur ni de mode.
- **Impact** : Une PR humaine qui corrige une CVE, ou une PR de Renovate non étiquetée `security` dans un projet sans `policy: security-first`, reçoit le rang 2 (`security_rank`, mca_controller.py:500-504). Elle ne retient donc aucune autre PR, et une PR de maintenance peut faire avancer `main` sous elle. C'est l'écart code/règle que R1 interdit.
- **Proposition** (rien n'est fait) : À arbitrer : calculer « retire une faille de main » dans tous les modes OSV (comparer à `vuln_baseline` même en porte absolue), ou bien restreindre explicitement la règle R1/D24 aux PR de la politique sécurité d'abord et le dire dans ARCHITECTURE_ET_DECISIONS.md §3 et dans CONTROLEUR_MCA.md.

### controleur-2 — [haute] R1/D24 : avant son étape security-gate, une PR de sécurité non étiquetée ne bloque personne ; la promesse « main n'avance jamais sous une PR de sécurité » est donc fausse
- **Preuve** : mca_controller.py:500-504 : rang 0 seulement avec `security_label`, sinon rang 1 seulement si `is_security_update` (résultat de security-gate, écrit à mca_controller.py:970-973). `security_blocker` (mca_controller.py:507-516) exclut tout candidat de rang 2. Pourtant CONTROLEUR_MCA.md:137-138 affirme : « Ainsi `main` n'avance jamais sous une PR de sécurité en cours de réparation », et ARCHITECTURE_ET_DECISIONS.md:110 : « aucune autre PR ne fait avancer `main` sous une PR de sécurité en cours ».
- **Impact** : Entre l'ouverture d'une PR qui corrige une faille sans étiquette `security` (maintenance du fichier de verrouillage, cas réel du 28/10 : `body-parser`, `qs`) et le passage de son pipeline à security-gate, une autre PR validée peut être fusionnée par `validate_candidate` (mca_controller.py:2919). Le conflit que D24 voulait supprimer reste possible, et la documentation affirme le contraire.
- **Proposition** (rien n'est fait) : Corriger le texte (dire que le rang n'est connu qu'après la porte de sécurité, ou seulement grâce à l'étiquette), ou décider d'un rang provisoire, par exemple « PR de Renovate dont la porte OSV n'a pas encore tourné = possiblement de sécurité ». À noter en arbitrage, avec le constat précédent.

### controleur-3 — [moyenne] Une PR qui retire une faille mais en ajoute une autre compte quand même comme « PR de sécurité » et retient toutes les autres PR du projet indéfiniment
- **Preuve** : mca_core.py:1047-1052 (`evaluate_osv_progressive`) : en cas de faille ajoutée, renvoie `"fail", info` avec `removed` rempli. `is_security_update` (mca_controller.py:228-231) ne regarde pas le verdict. `SECURITY_WAIT_DONE_STATES` (mca_controller.py:497) ne contient pas `escalated` : une PR escaladée continue de bloquer les autres.
- **Impact** : Une PR refusée par la porte de sécurité parce qu'elle ajoute une faille passe en `escalated` mais garde le rang 1. Toutes les autres PR du projet, développeurs compris, restent en `awaiting-security` jusqu'à ce qu'un humain la ferme. R1 dit « même escaladée », mais pour un correctif, pas pour une PR qui dégrade la sécurité.
- **Proposition** (rien n'est fait) : Arbitrage à ajouter : une PR dont la porte OSV dit `fail` à cause d'une faille ajoutée doit-elle encore avoir la priorité de sécurité ? Préciser la définition de « PR de sécurité » dans R1.

### controleur-4 — [moyenne] CONTROLEUR_MCA.md §1.6 « Éclairage pour les deux arbitrages en cours » n'est plus à jour : aucun des deux sujets n'est un arbitrage ouvert
- **Preuve** : CONTROLEUR_MCA.md:160-163 (« Section temporaire, à retirer une fois les deux arbitrages rendus ») et table des matières ligne 11 ; §1.6.2 (ligne 206) dit lui-même « Tranché le 28/10/2026 ». PLAN_AND_REVIEW.md:229 : seuls D25, D26 et D27 sont ouverts, aucune fiche Dxx sur les archives de code. Le constat sur les archives est déjà réalisé (PLAN_AND_REVIEW.md:801, `compact_job_spec`, `purge_state_volume`).
- **Impact** : Un lecteur (ou un agent) croit qu'il reste deux décisions en attente sur le contrôleur ; le texte de §1.6.1 « Ce qui reste à regarder avant de décider » décrit un problème déjà en partie traité.
- **Proposition** (rien n'est fait) : Retirer ou renommer §1.6 comme elle le prévoit elle-même (garder le constat sur `forget-project` et les archives dans §2.13), mettre la table des matières à jour, et créer une fiche Dxx si la suppression des archives à l'oubli d'un projet reste à décider.

### controleur-5 — [basse] Ordre des étapes de la boucle de réconciliation : le document ne suit pas le code
- **Preuve** : CONTROLEUR_MCA.md:820-822 place `expire_rebase_waits` et `resume_security_waits` à l'étape 8, après les nettoyages (étapes 5 à 7). Dans le code (mca_controller.py:3436-3446), l'ordre est : `resume_security_waits`, puis `cleanup_previews`, `cleanup_sonar_projects` et `drop_closed_escalations`, et enfin `expire_rebase_waits`.
- **Impact** : C'est sans effet fonctionnel, mais le §2.8 se présente comme une description pas à pas. Un lecteur qui raisonne sur l'ordre (la préproduction est-elle libérée avant la reprise ?) se trompe.
- **Proposition** (rien n'est fait) : Réordonner les étapes 5 à 8 de §2.8 pour suivre le code, ou dire que l'ordre n'est pas significatif.

### controleur-6 — [basse] Contrôle « une PR de sécurité passe d'abord » sans verrou entre la vérification et la fusion (fenêtre de course)
- **Preuve** : mca_controller.py:2919-2925 : `security_blocker(task)` est évalué, puis `branch_head` et la fusion s'enchaînent hors de tout verrou commun. `security_blocker` relâche `S.lock` avant ses appels à Forgejo (mca_controller.py:515-528).
- **Impact** : Si la porte de sécurité d'une PR concurrente donne `removed` juste après la vérification d'une PR validée, celle-ci est quand même fusionnée et met la PR de sécurité en conflit avec `main`, ce que D24 veut éviter. Fenêtre courte, plausible quand deux pipelines tournent ensemble. Aucune preuve réelle à ce jour.
- **Proposition** (rien n'est fait) : À noter comme limite connue (ARCHITECTURE_ET_DECISIONS.md §5) ou à traiter plus tard (revérifier juste avant la fusion fast-forward) ; à décider avec les deux premiers constats.

## 2. Cohérence des décisions et de l'état du projet (PLAN_AND_REVIEW.md, registre)

### decisions-1 — [haute] La section « Où en est-on (22/10/2026) » est périmée : elle dit qu'aucun arbitrage n'est ouvert, alors que trois le sont
- **Preuve** : PLAN_AND_REVIEW.md:8 « ## Où en est-on (22/10/2026) » ; :12 « **Il reste** : **aucun arbitrage ouvert** (D15 tranché…) … **En attente de votre accord** : T46, T47, T48, T60 ». Or :197 et :229 annoncent « Trois arbitrages ouverts » (D25, D26, D27), et T46, T47 et T48 sont TERMINÉE (:780, :786, :792).
- **Impact** : C'est la première section que lit tout agent ou l'utilisateur. Elle donne un état faux : pas d'arbitrage en attente, et trois tâches finies présentées comme en attente d'accord.
- **Proposition** (rien n'est fait) : Réécrire « Où en est-on » à la date du 28/10 : D25, D26 et D27 ouverts, T77 avec U6, T87 et T84 en vérification par l'utilisateur. Retirer T46, T47 et T48 de la liste « en attente » et dater la section.

### decisions-2 — [moyenne] L'alerte disque du 15/10 interdit encore cycle court, Day-0 et recette, alors que des cycles courts ont eu lieu le 28/10
- **Preuve** : PLAN_AND_REVIEW.md:10 « Tant que le Mac a moins de 100 Go libres : pas de cycle court, pas de Day-0, pas de nouvelle campagne de recette » ; §4.3 U5 « Tout de suite, avant tout nouveau pipeline ». Or T46 et T47 (:780, :786) ont été « déployés par le cycle court du 28/10 ».
- **Impact** : Interdiction toujours affichée mais plus respectée : un agent ne sait plus si elle s'applique (blocage injustifié ou consigne ignorée).
- **Proposition** (rien n'est fait) : Vérifier l'espace libre actuel et le statut d'U5. Si l'alerte est levée, la sortir de « Où en est-on » et dire au §4.3 si U5 reste à faire et avec quelle urgence.

### decisions-3 — [moyenne] §4.1 annonce encore T22 comme « la » tâche en cours et T45 comme PRÊTE
- **Preuve** : PLAN_AND_REVIEW.md:167 « **Une tâche en cours : T22** » alors que T22 est « TERMINÉE côté agent » (:616) ; :169 « **T45** (`PRÊTE`, 21/10) » alors que T45 est « TERMINÉE (28/10/2026) » (:772). :166 renvoie aussi DR-20 « moyen à valider en D15 », alors que D15 est tranché (tableau §5 et registre).
- **Impact** : La liste des choses à faire de l'agent contredit les fiches. Les vraies tâches EN COURS (T38, T60, T65, T76, T77, T84, T87) ne sont pas regroupées.
- **Proposition** (rien n'est fait) : Remplacer les paragraphes du 15/10 au §4.1 par la liste à jour des tâches EN COURS, PRÊTE ou BLOQUÉE tirée des titres du §6.

### decisions-4 — [moyenne] Le titre de T86 dit « PRÊTE » pour la retenue, alors qu'elle est déjà réalisée (tableau et code)
- **Preuve** : PLAN_AND_REVIEW.md:984 « `PRÊTE` pour la retenue » ; :191 « retenue sans limite de temps … **réalisées** » ; ARCHITECTURE_ET_DECISIONS.md, ligne D21 : « Modifié le 28/10/2026 (réalisation T86, sur accord) ». `grep DEMO_HOLD_MAX_SECONDS mca_controller.py` ne trouve plus rien : la levée d'office a bien disparu.
- **Impact** : Le statut de T86 ne dit pas ce qui est fait et ce qui attend D26. Un agent pourrait refaire la partie retenue.
- **Proposition** (rien n'est fait) : Passer T86 à « EN COURS : retenue réalisée ; (b) et (c) bloquées par D26 », comme au §4.1.

### decisions-5 — [moyenne] Les anciens noms français `plateforme` et `tout` de reset_mca.sh restent dans le plan et le registre, malgré D23 (rupture nette)
- **Preuve** : PLAN_AND_REVIEW.md:194 « **T38** (`plateforme`, `tout`) » ; ARCHITECTURE_ET_DECISIONS.md:193 (D11) « `plateforme` (destruction…), `tout` ». Le script n'accepte plus que `platform` (reset_mca.sh:96 « platform) niveau_plateforme »). Le titre de T38 (:715) précise d'ailleurs « ex-`plateforme` et `tout` ».
- **Impact** : Avec D23 = A, les anciens noms échouent (« sous-commande inconnue ») : quelqu'un qui suit le registre ou le §4.1 tape une commande qui n'existe plus.
- **Proposition** (rien n'est fait) : Mettre `platform` et `all` dans la ligne D11 du registre (avec une note « renommé par D23 ») et au §4.1. Chercher les autres occurrences dans les *.md hors legacy/.

### decisions-6 — [basse] Le tableau des arbitrages (§5) et le §4.2 présentent encore comme à venir des réalisations faites
- **Preuve** : PLAN_AND_REVIEW.md:241 (D18) « réalisation : T77 (lot L1), après feu vert » ; :244 (D22) « réalisation : T77, après feu vert » ; :197 « D24 … réalisation T85, sur accord ». Or le registre (D22) dit « RÉALISÉ le 28/10/2026 (T77, lots L1 à L5) » et T85 est TERMINÉE (:996).
- **Impact** : On pourrait croire qu'un feu vert est encore attendu pour D18, D22 et D24 ; le tableau contredit le registre.
- **Proposition** (rien n'est fait) : Aligner la colonne État : « réalisé le 28/10 (T77 L1–L5 ; reste U6) », « réalisé (T85) ».

### decisions-7 — [basse] Le registre ne compte pas les décisions comme le tableau du plan : D20 n'a pas de ligne au §5, et le titre du registre s'arrête à D24 sans dire que D25 rouvre une décision
- **Preuve** : ARCHITECTURE_ET_DECISIONS.md:180 « 4.2 Décisions D01 à D24 » ; D20 y figure, mais aucune ligne D20 dans le tableau PLAN_AND_REVIEW.md:233-252. La règle « OSV progressif » est au §4.1 du registre, avec la mention « À ré-arbitrer (D25) … en vigueur tant que rien n'est décidé ».
- **Impact** : Mineur : la correspondance entre registre et tableau n'est pas systématique. On ne voit pas d'un coup d'œil quelles décisions du registre sont ré-ouvertes.
- **Proposition** (rien n'est fait) : Décider si le tableau du §5 doit lister toutes les décisions depuis D12 (ajouter D20) ou seulement les récentes. Ajouter au titre du §4.2 du registre un renvoi « D25 ré-ouvre la décision OSV progressif (§4.1) ».

### decisions-8 — [basse] Règles de gestion dans le désordre : R10 avant R9
- **Preuve** : ARCHITECTURE_ET_DECISIONS.md:143 « ### R10 — États de la plateforme… » puis :159 « ### R9 — Travail des agents d'IA ».
- **Impact** : Lecture et renvois moins sûrs : un lecteur qui cherche R9 après R8 tombe sur R10.
- **Proposition** (rien n'est fait) : Remettre R9 avant R10 (documentation seule).

## 3. Renommage des commandes en anglais (T83, D23) : restes en français et ALL_COMMANDS.md

### all-commands-1 — [haute] T83 est déclarée terminée (« plus aucun nom de commande en français »), mais des options et sous-commandes en français restent dans les scripts et dans ALL_COMMANDS.md
- **Preuve** : PLAN_AND_REVIEW.md:1039 « Inchangés (déjà en anglais) : dump.sh, restore.sh, …, check_all.sh, console_mca.sh ». Or console_mca.sh:52 `--forcer)`, :106 `--installer)`, :107 `--verifier)`, :108 `recette)` ; ALL_COMMANDS.md:549 `recette quick-start --fil|--json [--repondre-oui] [--pas-a-pas] [--rejeu DOSSIER]` ; restore.sh:26 `--oui)` ; check_all.sh:19 `--sequentiel)` et :20 `--cible)`
- **Impact** : La règle d'AGENTS.md §6 (noms de commandes en anglais US) n'est pas respectée alors que le suivi la dit appliquée. Comme la décision D23 retient la rupture nette, sans alias, chaque renommage restant cassera la console (commandes.toml), les tests, AGENTS.md §3 (`--cible`, `--sequentiel`) et les manuels. Le chantier n'est donc pas terminé.
- **Proposition** (rien n'est fait) : Rouvrir T83 (ou ouvrir une suite) avec l'inventaire suivant : console_mca.sh `--installer`, `--forcer`, `--verifier`, `recette`, `quick-start --fil`, `--repondre-oui`, `--pas-a-pas`, `--rejeu` ; restore.sh `--oui` ; check_all.sh `--sequentiel`, `--cible`. Deux autres options : décider explicitement que ces options sont hors du champ de la règle, ou corriger la fiche T83, qui affirme à tort qu'elles sont déjà en anglais. Point à arbitrer.

### all-commands-2 — [moyenne] ALL_COMMANDS.md cite encore la sous-commande `remise-a-zero`, qui n'existe plus
- **Preuve** : ALL_COMMANDS.md:418 « (comme `remise-a-zero` : …) », :442 « `MCA_JALONS` (… `remise-a-zero`, `project add` …) », :509 « `acceptance_mca.sh project remove` / `remise-a-zero` ». La sous-commande a été renommée `reset` (PLAN_AND_REVIEW.md:1038 « `remise-a-zero` → `reset` »).
- **Impact** : ALL_COMMANDS.md est lu et affiché par la console (manuel.py). L'utilisateur y voit un nom qui répond « sous-commande inconnue » (D23 = rupture nette).
- **Proposition** (rien n'est fait) : Remplacer ces 3 occurrences par `reset`. ALL_COMMANDS.md est traité comme du code : contrôle complet avant le commit (AGENTS.md §3).

### all-commands-3 — [moyenne] AGENTS.md §2 cite des noms renommés par T83 (`reset_mca.sh … tout`, niveau `recette`, `remise-a-zero`)
- **Preuve** : AGENTS.md:53 « `./reset_mca.sh platform|tout` (`recette` est autorisé … comme pour `./acceptance_mca.sh project remove NOM` et `remise-a-zero` » ; les vrais niveaux sont dans reset_mca.sh (case `acceptance) all) platform)`).
- **Impact** : C'est la règle permanente des agents sur les actions interdites ou permises. Avec des noms faux, un agent peut ne pas reconnaître `all` comme interdit, ou essayer `recette`, qui renvoie l'usage avec le code 2.
- **Proposition** (rien n'est fait) : Réécrire la ligne : `./reset_mca.sh platform|all` interdits sans demande ; `acceptance` autorisé ; `acceptance_mca.sh reset`. C'est de la documentation seule, aucun contrôle n'est nécessaire.

### all-commands-4 — [basse] Le §10 d'ALL_COMMANDS.md (Quitter le test) dit que la console lance `quitter` au lieu de `quit`
- **Preuve** : ALL_COMMANDS.md:553 « … interrompt la commande en cours puis lance `quitter` sans question de fin … ». Le nom réel est `./acceptance_mca.sh quit` (PLAN_AND_REVIEW.md:1038 « `quitter` → `quit` »).
- **Impact** : Le texte est faux pour le lecteur et pour la console qui affiche ce paragraphe. Ce reste du renommage n'a pas été vu par la passe faite par motifs.
- **Proposition** (rien n'est fait) : Remplacer par `./acceptance_mca.sh quit`, puis rechercher de nouveau les anciens noms nus (`quitter`, `etat`, `poser`…) entre backticks dans ALL_COMMANDS.md.

### all-commands-5 — [basse] La variable MCA_PLATEFORME_ASSUREE, lue par dump.sh et restore.sh, n'est pas documentée
- **Preuve** : dump.sh:19 `if [ "${MCA_PLATEFORME_ASSUREE:-0}" != "1" ]; then` (même lecture dans restore.sh) ; `grep -c MCA_PLATEFORME_ASSUREE ALL_COMMANDS.md` → 0. La même recherche ne trouve pas non plus MCA_PLATEFORME_SCRIPT, lue par dump.sh, restore.sh et le Day-0.
- **Impact** : Cette variable saute le démarrage annoncé d'un cluster arrêté (décision 31). Une valeur restée dans le terminal ferait partir dump.sh ou restore.sh sur un cluster éteint, sans que ALL_COMMANDS.md l'explique. Cela va contre l'exigence d'AGENTS.md §4 de documenter toute variable.
- **Proposition** (rien n'est fait) : Documenter les deux variables au §4 (et au §11) d'ALL_COMMANDS.md comme variables internes, posées par l'appelant ou par les tests, ou décider qu'elles sont internes et le dire. MCA_FORGEJO_TOKEN et MCA_DIR sont de simples variables locales des scripts, sans conséquence.

### all-commands-6 — [basse] Le script et sa documentation emploient encore des valeurs françaises (`poser`, `lever`, `etat`…) en interne, ce qui entretient la confusion
- **Preuve** : acceptance_mca.sh:867 `case "$A" in set) A=poser ;; approve) A=approuver ;; release) A=lever ;; status) A=etat ;; open) A=ouvrir ;; esac`, puis :872-906 `poser|…|etat)`. T83 a laissé volontairement ces valeurs d'API du contrôleur (PLAN_AND_REVIEW.md:1040).
- **Impact** : Rien n'est cassé, mais une simple recherche des noms français de commandes donne de faux positifs. La frontière entre le nom de la commande (anglais) et la valeur d'API (français) n'est écrite que dans la fiche T83.
- **Proposition** (rien n'est fait) : Aucun changement de code n'est nécessaire. Ajouter en tête de la fonction `retenue()` d'acceptance_mca.sh une phrase qui rappelle que ces valeurs sont celles de l'API, ou décider plus tard de traduire aussi l'API du contrôleur. Point à arbitrer, pas urgent.

## 4. AGENTS.md et mode d'emploi : règles contradictoires, carte incomplète

### agents-carte-1 — [haute] AGENTS.md §2 et §4 citent encore les anciens noms français des commandes, alors que T83 (renommage en anglais) est TERMINÉE
- **Preuve** : AGENTS.md §2 : « `./reset_mca.sh platform|tout` (`recette` est autorisé…) … comme pour … `remise-a-zero` » ; or reset_mca.sh:95-97 n'accepte que `acceptance) … platform) … all)`, et `grep remise-a-zero acceptance_mca.sh reset_mca.sh` -> aucun résultat (la commande s'appelle maintenant `reset`, acceptance_mca.sh:22). AGENTS.md:99 (§4) liste `etat` alors que platform_mca.sh:506 attend `status)`. §4 (ligne du kit de recette) dit « (`retirer` avant) » alors que la commande est `project remove` (acceptance_mca.sh:8). PLAN_AND_REVIEW.md:1033 : « T83 … `TERMINÉE` (28/10/2026 ; … D23 = A : rupture nette, sans alias ni message »
- **Impact** : La liste des actions interdites ou permises sur le cluster désigne des commandes qui n'existent plus. `tout` n'est plus un niveau : l'interdiction effective de `./reset_mca.sh all` (qui détruit le cluster et le cache d'images) n'est donc pas écrite. Un agent qui suit AGENTS.md à la lettre lance des commandes refusées (code 2), ou se méprend sur ce qui lui est permis.
- **Proposition** (rien n'est fait) : Mettre à jour AGENTS.md §2 et §4 avec les noms en anglais : `reset_mca.sh platform|all` interdits, `acceptance` permis, `acceptance_mca.sh reset`, `project remove`, `status`. Vérifier les autres passages par grep (check_all.sh:63 affiche aussi « etat, pause, production »).

### agents-carte-2 — [haute] PLAN_AND_REVIEW.md §0, lu en premier, contredit AGENTS.md sur les contrôles et sur le commit
- **Preuve** : PLAN_AND_REVIEW.md:31-32 (§0.3) : « Avant chaque tâche : … `./check_all.sh` (doit être vert au départ) ». §0.7 : « `./check_all.sh` vert **immédiatement avant**, … un commit par tâche », sans aucune exception pour la documentation seule. Or AGENTS.md §3 dit « Documentation seule : aucun contrôle, jamais (… 28/10/2026) ». Gabarit de compte rendu du §0.6 : « À commiter par l'utilisateur : <liste> (sauf D06 = B) », alors qu'AGENTS.md §1 veut que l'agent commite et pousse aussitôt chaque sujet réglé.
- **Impact** : Les deux documents d'entrée prescrivent des choses opposées. Un agent qui commence par le §0 relance check_all pour de la documentation (la règle du 28/10 n'a pas été reportée) et laisse le commit à l'utilisateur.
- **Proposition** (rien n'est fait) : Aligner le §0 sur AGENTS.md : exception « documentation seule » (avec les trois .md lus par la console), commit et push par l'agent, retrait de « sauf D06 = B ». Ou réduire le §0 à un renvoi vers AGENTS.md pour qu'il n'existe qu'une seule source.

### agents-carte-3 — [moyenne] La règle n° 2 (pas d'orchestration ni de code sans demande) est absente du mode d'emploi de PLAN_AND_REVIEW.md
- **Preuve** : PLAN_AND_REVIEW.md:24 ne reprend que « Règle n° 1 » ; `grep -n "Règle n° 2\|RÈGLE N° 2" PLAN_AND_REVIEW.md` -> aucun résultat. Le plan décrit au contraire des orchestrations comme manière de travailler (PLAN_AND_REVIEW.md:892 : « l'agent principal orchestre (Opus 5.5 … Sonnet 5.5 …) »).
- **Impact** : Un agent qui suit l'ordre de lecture voit la règle n° 1 rappelée, pas la n° 2, alors que ce sujet a donné deux incidents le 28/10.
- **Proposition** (rien n'est fait) : Ajouter un rappel de la règle n° 2 en tête du §0, à côté de la règle n° 1, avec renvoi à AGENTS.md §1.

### agents-carte-4 — [moyenne] AGENTS.md §3 : la liste des contrôles lancés par check_all.sh est incomplète
- **Preuve** : check_all.sh:33-34 contient `test_plateforme.sh` et `test_mac_hosts.sh` (et check_all.sh:63 lance test_plateforme.sh comme contrôle à part). AGENTS.md §3 (« Il lance en parallèle … ») cite test_day0_generation, download_script_helpers, kube_context, backup_restore, confirmations_destruction, recette_helpers, console_lanceur et repo_hygiene, mais ni test_plateforme.sh ni test_mac_hosts.sh. `grep -c test_mac_hosts AGENTS.md` -> 0.
- **Impact** : Description fausse de ce qu'est le garde-fou. test_mac_hosts.sh, qui couvre l'écriture de /etc/hosts (sujet sensible), n'est cité nulle part dans la carte des règles.
- **Proposition** (rien n'est fait) : Compléter la liste du §3 (ou renvoyer simplement à SCRIPTS=(…) et à CONTROLES dans check_all.sh, qui font foi) et citer test_mac_hosts.sh dans la ligne du §4 sur les états de la plateforme et /etc/hosts.

### agents-carte-5 — [moyenne] Documents .md de la racine absents de la carte d'AGENTS.md §4 (orphelins)
- **Preuve** : `ls *.md` montre ARGON_REVIEW.md et CONSOLE_UAT_REVIEW.md, aucun des deux cité dans AGENTS.md. Pourtant PLAN_AND_REVIEW.md:170/778 (T46-T55) renvoie à ARGON_REVIEW.md, et PLAN_AND_REVIEW.md:190/950 fait de CONSOLE_UAT_REVIEW.md la source de T87 (revue de l'utilisateur, versionnée à sa demande).
- **Impact** : Un agent ne sait pas que ces fichiers existent, ni lequel est une revue de l'utilisateur à ne pas modifier (texte inchangé) et lequel est une revue externe déjà triée.
- **Proposition** (rien n'est fait) : Ajouter au §4 une ligne « Revues externes et revues de l'utilisateur (ne pas modifier) : ARGON_REVIEW.md (tri : T46-T55), CONSOLE_UAT_REVIEW.md (source de T87) ».

### agents-carte-6 — [basse] Le contrôle de « santé du cluster » renvoie à un relevé historique daté du 14/10, avec des IP figées
- **Preuve** : AGENTS.md §2 : « vérification rapide (`PLAN_AND_REVIEW.md` §3.1, bloc « santé du cluster ») ». PLAN_AND_REVIEW.md:122 « Vérifications de la revue initiale (historique, 14/10/2026 15:10) », :124 « 3.1 Commandes exécutées (14/10/2026…) et résultats », :131-135 : résultats attendus avec IP 192.168.64.188/190 et une liste d'applications Argo CD de l'époque.
- **Impact** : Les VM changent d'IP à chaque rallumage (AGENTS.md §5). Les « résultats » du bloc ne sont plus une référence, et la procédure de contrôle vit dans une section marquée historique.
- **Proposition** (rien n'est fait) : Sortir le bloc de santé dans une section permanente (AGENTS.md §2 ou MANUEL_ADMINISTRATEUR.md) sans résultats datés, ou citer `--verify` / `platform_mca.sh status` comme vérification de référence.

### agents-carte-7 — [basse] « Où en est-on », que l'ordre de lecture impose, est daté du 22/10
- **Preuve** : PLAN_AND_REVIEW.md:8 « ## Où en est-on (22/10/2026) » ; or le §0.1 (ligne 27) le place en lecture obligatoire, et le journal ainsi que T83, T87 et D25-D27 sont du 28/10.
- **Impact** : La synthèse lue en premier ne reflète peut-être pas les six derniers jours (T83, T85-T87, D23-D27). Pas vérifié ligne à ligne.
- **Proposition** (rien n'est fait) : Relire et dater de nouveau cette section, ou la réduire à un renvoi vers §4.1/§4.2, qui sont tenus à jour.

## 5. Manuels et aide-mémoire

### manuels-1 — [moyenne] La sous-commande `etat` de platform_mca.sh n'existe plus (renommée en `status`), mais deux manuels la citent encore
- **Preuve** : platform_mca.sh:505 `status) shift; commande_etat` et :515 `*) plateforme_usage >&2; exit 2` (aucun cas `etat`). Pourtant MANUEL_ADMINISTRATEUR.md:752 « `etat [--json]` … | `etat`, `pause`, `production` », :101 « une **lecture** (`etat`) ne le démarre jamais », et readme_mca.md:220 « `etat` (Pause, Production ou Test… ». Les passages MANUEL_ADMINISTRATEUR.md:90, AIDE_MEMOIRE_COMMANDES.md:92 et README.md:85 disent bien `status`.
- **Impact** : Un administrateur qui suit le tableau de référence §9.1 tape `./platform_mca.sh etat`, reçoit l'aide et le code 2. Le renommage T83/D23 a été fait à moitié dans la documentation.
- **Proposition** (rien n'est fait) : Remplacer `etat` par `status` dans MANUEL_ADMINISTRATEUR.md:101 et :752 et dans readme_mca.md:220, puis faire un grep général de `platform_mca.sh etat` / « (`etat`) » hors legacy/.

### manuels-2 — [moyenne] L'aide-mémoire donne encore `kiac resume cluster` seul comme commande de reprise après un redémarrage du Mac
- **Preuve** : AIDE_MEMOIRE_COMMANDES.md:38 « 🟠 Relancer le cluster après un redémarrage du Mac | `kiac resume cluster --name mca-cluster` | … procédure : manuel §5 ». Or MANUEL_ADMINISTRATEUR.md:521 dit « Depuis T77 (D22), la commande de reprise est `./platform_mca.sh start` », et le même aide-mémoire écrit à la ligne 96 que `platform_mca.sh start` « remplace `resume-and-update-kiac-ips.sh` ».
- **Impact** : Suivre la ligne 38 rallume les VM sans mettre /etc/hosts à jour, sans remettre l'état (Pause/Production), sans supprimer les pods Terminating et sans contrôle GO/NO-GO. Le même document se contredit.
- **Proposition** (rien n'est fait) : Remplacer la commande de la ligne 38 par `./platform_mca.sh start` (ou renvoyer vers la ligne 96) et ne garder `kiac resume` que comme commande de dépannage de bas niveau.

### manuels-3 — [moyenne] Une note du manuel administrateur décrit encore la Pause comme « en cours de réalisation », avant le lot L3b
- **Preuve** : MANUEL_ADMINISTRATEUR.md:788-789 « **Pause de la plateforme (T77, décision D22 ; en cours de réalisation : le contrôleur la connaît depuis le lot L3a, les commandes `./platform_mca.sh pause` / `production` arrivent avec le lot L3b)** ». Or ARCHITECTURE_ET_DECISIONS.md:143 dit « R10 … réalisé le 28/10/2026 (T77 : lots L1 à L5) » et platform_mca.sh:512-513 contient déjà `pause` et `production`.
- **Impact** : Le lecteur peut croire que les commandes pause/production ne sont pas encore livrées, alors que le même manuel (§ règle 10, ligne 90) les présente comme disponibles. C'est une contradiction interne.
- **Proposition** (rien n'est fait) : Retirer la mention « en cours de réalisation … arrivent avec le lot L3b » et garder seulement la description technique de la route d'administration.

### manuels-4 — [basse] Ancien nom « `tempo off` » encore utilisé dans le manuel administrateur
- **Preuve** : MANUEL_ADMINISTRATEUR.md:97 « (`tempo off`, ou « Quitter le test » = `./acceptance_mca.sh quit`) » et :783 « … par la remise à zéro et par `tempo off` ». Les scripts présents sont `pace_mca.sh` (AIDE_MEMOIRE_COMMANDES.md:91 `./pace_mca.sh off`) et `acceptance_mca.sh fast off` (acceptance_mca.sh:1025-1028). Aucun script `tempo*` n'existe (ls *.sh).
- **Impact** : La commande citée n'existe pas. L'exploitant doit deviner qu'il s'agit de `./pace_mca.sh off`.
- **Proposition** (rien n'est fait) : Écrire `./pace_mca.sh off` aux lignes 97 et 783.

### manuels-5 — [basse] Le titre de la section des règles de gestion date toutes les règles du 14/10, alors qu'elle contient des décisions plus récentes
- **Preuve** : MANUEL_ADMINISTRATEUR.md:40 « ## Règles de gestion et concepts fondamentaux (décisions du propriétaire du projet, 14/10/2026) », alors que la règle 10 (ligne 90) porte sur D22 du 27/10/2026 et que la règle sur la base OSV (ligne 83) porte sur D15, validée le 22/10.
- **Impact** : Ce titre trompe sur la fraîcheur de la section. Il contredit aussi la consigne « pas de dates dans les guides » (mémoire utilisateur : les dates vont au journal).
- **Proposition** (rien n'est fait) : Retirer la date du titre, ou la remplacer par un renvoi vers ARCHITECTURE_ET_DECISIONS.md §4 pour les dates.

### manuels-6 — [basse] D15 est tranché dans le registre, mais sa fiche reste dans le §5 « Arbitrages » du plan, avec un état daté du 21/10
- **Preuve** : ARCHITECTURE_ET_DECISIONS.md:197 « D15 … **A-1 révisé** (validé par l'utilisateur le 22/10/2026 …) » et MANUEL_ADMINISTRATEUR.md:83-89 décrit la base gardée comme en place. Pourtant PLAN_AND_REVIEW.md:341-342 garde « ### D15 — … s'en protéger ? **État (21/10/2026)** : … La fiche ci-dessous reste la référence jusqu'au choix du moyen. »
- **Impact** : AGENTS.md §7 demande de retirer la fiche du plan une fois la décision prise. Demain, la liste des arbitrages ouverts mélangera D15 (déjà réglé) avec D25, D26 et D27 (vraiment ouverts).
- **Proposition** (rien n'est fait) : Déplacer le texte intégral de la fiche D15 dans legacy/ARBITRAGES_*.md et la retirer du §5 de PLAN_AND_REVIEW.md (documentation seule, aucun contrôle).

### manuels-7 — [basse] AGENTS.md cite les anciens niveaux de remise à zéro `recette` et `tout`, que reset_mca.sh n'accepte plus
- **Preuve** : AGENTS.md:53 « `./reset_mca.sh platform|tout` (`recette` est autorisé …) ». Or reset_mca.sh:95-97 n'accepte que `acceptance`, `platform` et `all`, comme tous les manuels (MANUEL_ADMINISTRATEUR.md:136-138, README.md:91-93).
- **Impact** : Les règles des agents désignent un niveau (`tout`) qui n'existe plus : la liste des commandes interdites devient ambiguë, alors que c'est la commande la plus destructrice (`all`).
- **Proposition** (rien n'est fait) : Dans AGENTS.md §2, écrire `./reset_mca.sh platform|all` et « `acceptance` est autorisé ».

### manuels-8 — [basse] Les manuels décrivent le « mode dégradé » comme une règle acquise, alors que D25 est à ré-arbitrer
- **Preuve** : PLAN_AND_REVIEW.md:295 « ### D25 — Déployer une PR qui corrige une partie des failles alors que d'autres restent (« mode dégradé ») : garder la règle ? — **à ré-arbitrer** ». Les manuels présentent ce comportement sans réserve : readme_mca.md:447 « validation en mode dégradé », MANUEL_DEVELOPPEUR.md:131 « déploiement dégradé possible pour une PR de sécurité », README.md:51 cite le « mode dégradé » parmi les preuves.
- **Impact** : Pas faux aujourd'hui, mais si D25 change la règle demain, il faudra reprendre au moins quatre documents. Le lecteur n'est pas prévenu que la règle est remise en question.
- **Proposition** (rien n'est fait) : À l'arbitrage de D25, lister dans la fiche les passages à reprendre (readme_mca.md:447/451, MANUEL_DEVELOPPEUR.md:131, README.md:36/51, règles de gestion du manuel administrateur). Il n'y a rien à changer avant la décision.

## 6. Plans de recette (utilisateur et agent)

### recette-1 — [haute] Le plan de recette utilisateur cite des commandes supprimées par le renommage en anglais (T83, rupture nette D23 = A)
- **Preuve** : USER_ACCEPTANCE_TEST_PLAN.md:693 « ./pace_mca.sh on / off / etat » alors que pace_mca.sh:49 n'accepte que `status` ; :694 « project list / ajouter NOM / retirer NOM » alors que acceptance_mca.sh:1014-1015 n'accepte que `project add|remove` ; :712 « Variantes lourdes : plateforme, tout » alors que reset_mca.sh:96-97 attend `platform|all` ; :618 « `ajouter`, `retirer` » ; :484 condition de fin « `etat` : état=promoted… » (commande devenue `status`) ; PLAN_AND_REVIEW.md:245 « A — rupture nette : l'ancien nom n'existe plus »
- **Impact** : Un testeur qui copie ces commandes obtient un message d'usage et le code 2. La condition de fin du Quick Start (ligne 484) renvoie à une commande qui n'existe plus. Comme USER_ACCEPTANCE_TEST_PLAN.md est lu par la console (ancres de scenario.py), le corriger exige le contrôle complet.
- **Proposition** (rien n'est fait) : Remplacer partout les anciens noms (etat→status, ajouter/retirer→project add/remove, plateforme/tout→platform/all) dans USER_ACCEPTANCE_TEST_PLAN.md et AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md (:24, :36 « etat »), puis lancer ./check_all.sh avant le commit (fichier lu par la console).

### recette-2 — [haute] La recette de l'agent est figée au 15/10 : rien sur T73, T77, T85, la console ni le Quick Start KO puis OK du 28/10
- **Preuve** : AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md:7 « État : 15/10/2026 20:20, recette de l'agent terminée » ; dernière ligne du journal §6 : 15/10/2026 20:20 ; §6 bis « état au 15/10/2026 20:40 » ; alors que PLAN_AND_REVIEW.md:1003-1004 (T85) décrit deux Quick Start joués par la console le 28/10 (sessions 20261028-163812 et 20261028-170437) et un KO de l'utilisateur à 14:30
- **Impact** : Le tableau §4 affiche « tous OK » pour un contrôleur qui a beaucoup changé depuis (ordre de passage sécurité d'abord, états Pause/Production/Test, base OSV gardée). Personne ne sait quels scénarios restent valables : la phrase « l'utilisateur peut jouer sa recette » ne repose plus sur des preuves à jour.
- **Proposition** (rien n'est fait) : Décider si la recette T22 doit être rejouée, au moins en non-régression (Quick Start, CI-8, SEC-1, SEC-11, PANNE-2 touchés par T73 et T85). Ajouter au journal §6 les passages du 28/10. Marquer « à rejouer » les scénarios que touchent T77 et T85.

### recette-3 — [haute] Le registre des campagnes de l'utilisateur est vide alors que l'utilisateur a joué le Quick Start le 28/10, avec un verdict KO
- **Preuve** : USER_ACCEPTANCE_TEST_PLAN.md:1747 « *(aucune campagne jouée à ce jour)* » et §9.2 :1751-1752 tableau des écarts vide ; PLAN_AND_REVIEW.md:997 « Constat (recette Quick Start de l'utilisateur, 28/10/2026, 14:30–15:24, verdict KO) » ; D26 (PLAN_AND_REVIEW.md:276) « le Quick Start de l'utilisateur a fini en KO »
- **Impact** : Le plan impose « ne jamais supprimer une ligne » d'écart. Or le premier écart réel de l'utilisateur (4 failles au lieu de 2, console qui raconte un succès) n'y figure pas. Le suivi de la recette utilisateur n'a donc aucune trace du seul passage réel.
- **Proposition** (rien n'est fait) : Inscrire au §9.1 la session du 28/10 (Quick Start, KO puis rejeu) et au §9.2 les écarts correspondants (base OSV changée, récit de la console), avec un renvoi vers T85, T86, T87, D25 et D26.

### recette-4 — [moyenne] L'annexe B annonce SEC-2 « non prouvée » alors que la recette de l'agent la donne OK quatre fois
- **Preuve** : USER_ACCEPTANCE_TEST_PLAN.md:1788 « CI-2, **SEC-2** (variante Renovate, non prouvée) » contre AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md:53 « Quick Start UAT | OK ×4 » et :76 « SEC-2 | OK (= Quick Start UAT) »
- **Impact** : Les deux documents se contredisent sur le scénario central du projet (raison d'être n° 1), ce qui fausse la lecture de la couverture.
- **Proposition** (rien n'est fait) : Aligner l'annexe B sur l'état réel : SEC-2 prouvée par l'agent, à confirmer par l'utilisateur.

### recette-5 — [moyenne] Trois tests du cahier des charges §13 sont rattachés à des scénarios qui ne les vérifient pas : plafond des tentatives, branche modifiée pendant un agent, préproductions distinctes
- **Preuve** : plan_mca.md:798 « Plafond des tentatives | Aucun Job supplémentaire au-delà de la limite », :805 « Deux candidats concurrents | Préproductions et rapports distincts », :806 « Branche modifiée pendant un agent | Diff obsolète non publié » ; annexe B (USER_ACCEPTANCE_TEST_PLAN.md:1790, :1793) les renvoie à CI-3 et CI-8. Or la preuve de CI-3 montre 1 seule tentative (AI_AGENT…:63 « 1 tentative, 0 commit IA », escalade par la politique), et CI-8 (USER_ACCEPTANCE_TEST_PLAN.md:1181-1206) ne pousse aucun commit pendant une réparation et exige au contraire « jamais deux preview-* »
- **Impact** : La limite de 3 tentatives et le rejet d'un correctif obsolète n'ont jamais été vus en réel par la recette. En plus, l'attendu du cahier des charges (préproductions distinctes) contredit la règle actuelle (une préproduction à la fois), sans que l'écart soit écrit.
- **Proposition** (rien n'est fait) : Pour le plafond et la branche modifiée : soit prévoir une recette dédiée, soit les inscrire en clair dans PLAN_AND_REVIEW.md §4.5 comme non prouvés en réel. Noter dans l'annexe B que « une préproduction à la fois » remplace l'attendu du cahier des charges.

### recette-6 — [moyenne] « Tests neutralisés » et « Dépendance rétrogradée » sont attribués à CI-6 et CI-4, qui testent autre chose ; « Rapport UI incomplet » n'apparaît nulle part
- **Preuve** : plan_mca.md:802-803 « Tests neutralisés | Diff rejeté », « Dépendance rétrogradée | Correctif rejeté » (correctifs de l'IA) ; USER_ACCEPTANCE_TEST_PLAN.md:1792 « … B2, B12 (partiel), B13 | CI-6, CI-4 », alors que CI-6 teste un .woodpecker.yml ajouté par un développeur et CI-4 une dépendance vulnérable ajoutée par un développeur ; plan_mca.md:808 « Rapport UI incomplet | Promotion bloquée » : aucune ligne de l'annexe B (USER_ACCEPTANCE_TEST_PLAN.md:1784-1798)
- **Impact** : La couverture affichée est plus large que la couverture réelle : le rejet d'un correctif de l'IA qui affaiblirait un test ou rétrograderait une dépendance n'est observé par aucun scénario de bout en bout.
- **Proposition** (rien n'est fait) : Corriger l'annexe B : ces tests sont couverts par les tests unitaires seulement, à mentionner dans PLAN_AND_REVIEW.md §4.5. Ajouter « Rapport UI incomplet » en hors phase 1, comme la régression UI.

### recette-7 — [moyenne] Une condition de fin de CI-8 est impossible à cocher, mais le scénario a été déclaré OK
- **Preuve** : USER_ACCEPTANCE_TEST_PLAN.md:1203 « [ ] il n'y a jamais deux `preview-*` en même temps » ; AI_AGENT…:68 « CI-8 | OK (écart noté) | … la seconde est `Terminating` pendant la suppression par Argo CD, ≈ 30 s de recouvrement » ; règle AI_AGENT…:23 « Une case impossible à cocher = KO … pas « OK avec réserve » »
- **Impact** : La recette enfreint sa propre règle. Un testeur qui relance `k get ns | grep preview` verra deux namespaces et conclura KO.
- **Proposition** (rien n'est fait) : Réécrire la case (« jamais deux préproductions Active ; une préproduction Terminating peut coexister quelques dizaines de secondes ») et noter l'écart au §9.2. Fichier lu par la console : contrôle complet avant le commit.

### recette-8 — [moyenne] Aucun scénario ne couvre les nouveautés majeures : états de la plateforme (T77) et ordre de passage « sécurité d'abord » (T85, D24)
- **Preuve** : grep sur USER_ACCEPTANCE_TEST_PLAN.md : aucune occurrence de « awaiting-security », « passe d'abord », « D24 », « stop-and-reset », « force-stop », « platform_mca.sh pause » ; seuls INST-1 (:768-770) et INST-4 (:851-858) évoquent Pause et start. Les critères de T85 (PLAN_AND_REVIEW.md:999) décrivent pourtant des comportements visibles : commentaire « en attente : le correctif de sécurité #N passe d'abord », attente qui continue si la PR de sécurité est escaladée
- **Impact** : Les règles fonctionnelles décidées le 28/10 (D22 et D24) n'ont aucun scénario de recette utilisateur. Le Quick Start décrit encore à l'étape 5.3 la PR de maintenance comme « escaladée », sans mentionner l'état d'attente que T85 a ajouté.
- **Proposition** (rien n'est fait) : Écrire des scénarios dédiés : par exemple INST-8 pour Pause, Production, stop, start et stop-and-reset, et SEC-12 pour une PR ordinaire qui attend la PR de sécurité, même escaladée. Relire l'étape 5.3 du Quick Start à la lumière de T85.

### recette-9 — [moyenne] SEC-3, SEC-4, SEC-11 et la cinématique du Quick Start reposent sur la règle du mode dégradé, qui est à ré-arbitrer (D25)
- **Preuve** : PLAN_AND_REVIEW.md:295 « D25 — … (« mode dégradé ») : garder la règle ? — à ré-arbitrer » ; USER_ACCEPTANCE_TEST_PLAN.md:1443-1444 SEC-4 « quand même déployée, en mode dégradé » ; AI_AGENT…:77-78 SEC-3 et SEC-4 OK ; SEC-1 (:79) « toutes mca-degraded »
- **Impact** : Si l'option B ou D de D25 est retenue, ces scénarios et leurs attendus deviennent faux. Si c'est C, une étape de maintenance immédiate s'ajoute. La recette n'indique nulle part qu'elle dépend de cet arbitrage.
- **Proposition** (rien n'est fait) : Dans la fiche D25, ajouter aux « tâches bloquées » la mise à jour de ces scénarios (SEC-1, SEC-3, SEC-4, SEC-11, et l'étape 5.3 du Quick Start), et le signaler dans ces scénarios.

### recette-10 — [basse] Le prompt de lancement de l'agent est périmé : scénarios déjà joués, « DR-01 à DR-11 »
- **Preuve** : AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md:170 « §5 défauts DR-01 à DR-11 » alors que le registre va jusqu'à DR-20 (:112) ; :183-185 « Scénarios restants : CI-2 → CI-4 → … », qui sont tous OK au §4
- **Impact** : Un agent qui copie ce prompt rejouerait une campagne finie avec une liste de défauts incomplète, sans couvrir T77, T85 ni la console.
- **Proposition** (rien n'est fait) : Réécrire le prompt pour une campagne de non-régression après T73, T77 et T85 : Quick Start par la console, scénarios touchés, plus les nouveaux scénarios s'ils sont décidés.

### recette-11 — [basse] Les commandes de la console citées pour la recette sont restées en français, malgré la règle « commandes en anglais » et T83 déclarée terminée
- **Preuve** : USER_ACCEPTANCE_TEST_PLAN.md:51 « ./console_mca.sh recette quick-start --fil » ; AI_AGENT…:48 « recette quick-start --json --repondre-oui » ; mca/console/console.py:401 `if arguments[0] == "recette"` et :262 `"--fil"` ; PLAN_AND_REVIEW.md:1033 T83 TERMINÉE, qui range console_mca.sh parmi les « inchangés (déjà en anglais) » sans regarder ses sous-commandes
- **Impact** : Ces noms contredisent la règle AGENTS.md §6.6. S'ils sont renommés plus tard, les deux plans de recette deviendront faux à leur tour.
- **Proposition** (rien n'est fait) : Vérifier si le périmètre de T83 (D23) couvrait les sous-commandes et options de la console. Sinon, l'inscrire comme reste à faire (recette→acceptance, --fil, --repondre-oui, --pas-a-pas), à arbitrer avec la mise à jour des plans.

### recette-12 — [basse] La liste « non prouvé en réel » (§4.5) est incomplète par rapport à ce que la recette reconnaît ne pas prouver
- **Preuve** : PLAN_AND_REVIEW.md:223-224 ne cite que le cycle à froid, le conflit 409, SF7, la maintenance nocturne et l'interface ; AI_AGENT…:79 « SEC-5 | NON JOUÉ », §6 bis R2 (connexion Woodpecker OAuth de INST-3), R5 (seuil 24 h de SEC-8 non simulable), et INST-4 et INST-6 réservés à l'utilisateur et jamais joués (:57, :61)
- **Impact** : Celui qui lit seulement le plan surestime ce qui a été prouvé en réel : SEC-5, le plafond des tentatives, la branche modifiée pendant un agent, l'OAuth, le seuil 24 h, et la preuve « installation neuve → Pause » (U6) manquent.
- **Proposition** (rien n'est fait) : Compléter le §4.5 avec ces éléments, chacun avec un renvoi au scénario concerné.

## 7. Études, avis d'IA et CHOIX_A_REVOIR.md : pertinence et archivage

### etudes-1 — [haute] L'en-tête « Où en est-on » de PLAN_AND_REVIEW.md dit « aucun arbitrage ouvert » alors que trois le sont
- **Preuve** : PLAN_AND_REVIEW.md:8 « ## Où en est-on (22/10/2026) » ; :12 « Il reste : **aucun arbitrage ouvert** (D15 tranché et réalisé : T73) ». Contredit par :246-248 (D27, D26 « à arbitrer », D25 « à ré-arbitrer ») et par §4.2 « Trois arbitrages ouverts ».
- **Impact** : Un agent qui lit d'abord ce bloc (c'est la première section du fichier) croit qu'il n'y a rien à trancher et part sur une fausse base. C'est aussi la première chose que voit l'utilisateur en ouvrant le plan.
- **Proposition** (rien n'est fait) : Dater à nouveau ce bloc et le réécrire à partir du §4 (arbitrages D25, D26 et D27 ouverts ; T65, T76 et T77 attendent la vérification de l'utilisateur), ou le réduire à un renvoi vers §4.1 et §4.2.

### etudes-2 — [haute] CHOIX_A_REVOIR.md cite encore les commandes françaises que T83 a supprimées
- **Preuve** : CHOIX_A_REVOIR.md:17 « ./tempo_test_mca.sh on », :51 « ./remise_a_zero_mca.sh recette », :52 « ./recette_mca.sh panne etat », :67 (procédure de validation de la phase 5 avec ./remise_a_zero_mca.sh), :111 « ./recette_mca.sh quitter », :114 « renovate lancer », « panne renovate off ». `ls recette_mca.sh remise_a_zero_mca.sh tempo_test_mca.sh` → No such file. Aujourd'hui : acceptance_mca.sh:11 « renovate run », :15 « fault status ». La décision D23 = A (rupture nette, sans alias) est à ARCHITECTURE_ET_DECISIONS.md:205.
- **Impact** : Le document que l'utilisateur doit relire pour revenir sur des choix lui fait taper des commandes qui n'existent plus. La procédure « Valider la phase 5 » (:67), qui conditionne la clôture de T65, ne peut pas être suivie telle quelle.
- **Proposition** (rien n'est fait) : Remplacer les anciens noms par les nouveaux (acceptance_mca.sh, reset_mca.sh, pace_mca.sh, renovate run, fault…), en laissant le reste du texte inchangé. Vérifier au passage la fiche T83, qui listait les documents à reprendre.

### etudes-3 — [moyenne] CHOIX_A_REVOIR.md : la liste des choix « à revoir » n'est suivie par aucune tâche, et sa partie « Ce qui vous attend » est périmée
- **Preuve** : CHOIX_A_REVOIR.md:70 « Revoir les points ⭐ ci-dessus et me dire ceux à changer » (environ 10 points ⭐ : §1 n° 1, 2, 4, 14 ; §2 n° 7, 8, 9, 13bis ; §3 n° 14). :72 renvoie à T70, T71 et T72 comme « fiches ouvertes », alors que PLAN_AND_REVIEW.md:923 et :930 donnent T70 et T72 `TERMINÉE` et :926 T71 `BLOQUÉE`. :75 parle d'un check_all d'environ 5 min (≈ 20 s depuis D20). Le seul suivi est une phrase en tête du plan (PLAN_AND_REVIEW.md:12 « relire CHOIX_A_REVOIR.md ») ; rien dans le tableau §4.1, ni dans §4.3 « À votre charge », ni dans §5. Le document a pourtant grossi de nouveaux choix faits sans l'utilisateur (§8 T76, §9 T77 avec 13 lignes, §10 du 28/10).
- **Impact** : Des choix faits par l'agent en l'absence de l'utilisateur, certains visibles au quotidien, s'accumulent depuis le 22/10 sans échéance de relecture. Le risque est qu'ils deviennent des décisions de fait, sans passer par le registre §4.
- **Proposition** (rien n'est fait) : Inscrire au §4.3 « À votre charge » (ou en tâche Txx) une relecture de CHOIX_A_REVOIR.md, section par section, et marquer chaque choix « confirmé » ou « à changer ». Mettre à jour ou retirer le §6 « Ce qui vous attend ».

### etudes-4 — [moyenne] SUITE_OPTIMISATION_TESTS.md se dit « rien décidé ni implémenté » alors que les pistes 1, 1 bis et 2 sont faites
- **Preuve** : SUITE_OPTIMISATION_TESTS.md:3 « Statut : ÉTUDE, rien n'est décidé ni implémenté » ; :62 « Piste 1 … FAITE le 23/10/2026 (accord de l'utilisateur) » ; :74 dit encore « l'utilisateur doit dire « fais-le » pour cette piste ». Au journal, PLAN_AND_REVIEW.md:1292, :1294 et :1295 donnent les pistes 1, 2 et 1 bis réalisées sur accord. AGENTS.md:§4 (ligne « Accélération des contrôles ») le décrit toujours ainsi : « pistes restantes (…, rien de décidé) ».
- **Impact** : L'en-tête et le texte se contredisent. Un agent peut proposer de nouveau des pistes déjà faites, ou croire que le code des tests d'écran (pilot.pause(0), attendre) n'a pas été approuvé.
- **Proposition** (rien n'est fait) : Mettre à jour l'en-tête (ce qui est fait, ce qui reste ouvert au §7). Si rien d'autre n'est ouvert, déplacer les quatre documents T75 (ETUDE_VITESSE_TESTS, PLAN_OPTIMISATION_TESTS, OPTIM_TESTS_ARGON, OPTIM_TESTS_FABLE) et celui-ci dans legacy/, puis corriger la ligne d'AGENTS.md §4.

### etudes-5 — [moyenne] Documents d'avis et de plans déjà réalisés laissés à la racine : candidats à legacy/
- **Preuve** : ARGON_REVIEW.md:3 « Revue externe, conservée telle quelle » : ses remarques T46 à T55 sont toutes `TERMINÉE` (grep des titres PLAN_AND_REVIEW.md:780-833, 10/10). PLAN_OPTIMISATION_TESTS.md:3 « IMPLÉMENTÉ (23/10/2026) … fusion faite » ; ETUDE_VITESSE_TESTS.md:3 « Réalisée le 23/10/2026 ». OPTIM_TESTS_ARGON.md:4 « Rien n'est implémenté » (relecture d'un plan implémenté depuis). CLI_PLAN_REALISATION_ARGON.md/_FABLE.md et ETUDE_MODES_PLATEFORME_ARGON.md/_FABLE.md sont des relectures dont les corrections sont « reportées » (ETUDE_MODES_PLATEFORME.md, en-tête et §12). Au total, 21 documents d'étude ou d'avis (7 352 lignes, `wc -l`), dont ETUDE_MODES_PLATEFORME_IMPLEMENTATION.md (1 406 lignes) pour T77, déclarée réalisée.
- **Impact** : La racine compte 34 fichiers .md. Un agent ne sait pas lesquels font référence, et des textes périmés comme « Rien n'est implémenté » ou les anciens noms de scripts dans ARGON_REVIEW.md (recette_mca.sh…) passent pour actuels. AGENTS.md §4 doit maintenir des renvois vers chacun.
- **Proposition** (rien n'est fait) : Décider d'une règle d'archivage : un avis d'IA ou un plan entièrement réalisé part dans legacy/ (AGENTS.md le prévoit déjà pour les fichiers remplacés). Liste proposée : ARGON_REVIEW, OPTIM_TESTS_*, PLAN_OPTIMISATION_TESTS, ETUDE_VITESSE_TESTS, CLI_PLAN_REALISATION_ARGON/_FABLE, CLI_PLAN_RECO_PHASE1_ARGON, CLI_PLAN_FABLE, ETUDE_MODES_PLATEFORME_ARGON/_FABLE, et ETUDE_MODES_PLATEFORME_IMPLEMENTATION une fois T77 close. C'est à arbitrer (aucune suppression sans demande).

### etudes-6 — [moyenne] La place disque d'une production qui tourne longtemps reste « à voir ensemble » sans fiche d'arbitrage
- **Preuve** : ETUDE_MODES_PLATEFORME.md:370 « ## 11. Pourquoi une production qui tourne « mange » des Go — analyse du 27/10 (à voir ensemble) ». Ce point n'apparaît que comme incise dans la ligne D22, PLAN_AND_REVIEW.md:244 (« place disque d'une production longue à voir ensemble, §11 »), et au registre ARCHITECTURE_ET_DECISIONS.md:204 (« Reste à voir ensemble : la place disque d'une production qui tourne longtemps »). Aucune fiche Dxx, aucune mention dans §4.2 « Trois arbitrages ouverts ».
- **Impact** : Une question d'exploitation (le disque du Mac se remplit en Production, cause établie dans SPACE_BUG.md) est rangée dans une décision déclarée « RÉALISÉ ». Elle risque d'être oubliée demain, puisque §4.2 n'en annonce que trois.
- **Proposition** (rien n'est fait) : Ouvrir une fiche Dxx au format d'AGENTS.md §7 (options tirées de §11.3), l'ajouter au tableau §5 et à §4.2. Ensuite, SPACE_BUG.md (cause trouvée, réponse apportée par D22) peut partir dans legacy/.

### etudes-7 — [basse] COMPARATIF_GITLAB décrit encore la file « par ordre d'arrivée » alors que D24 a changé cet ordre
- **Preuve** : COMPARATIF_GITLAB_ET_FEUILLE_DE_ROUTE.md:218 « Priorisation … (RF-1) | File par ordre d'arrivée ; aucune gravité lue ». Or ARCHITECTURE_ET_DECISIONS.md:206 (D24) : « une PR de sécurité passe avant toutes les autres PR du projet … réalisé le 28/10/2026 (T85) ». Aucune mention de D24 ou T85 dans le comparatif (`grep D24|T85` → rien).
- **Impact** : Le rang 3 de la feuille de route (estimé à environ 1,5 semaine) surestime ce qui reste à faire : la priorité de la sécurité sur les autres PR est déjà en place. Ce qui manque encore, c'est la gravité, EPSS/KEV et les délais cibles.
- **Proposition** (rien n'est fait) : Ajouter en tête du comparatif une note d'état (D24/T85 réalisé : sécurité d'abord dans l'ordre de passage) et réduire le périmètre du rang 3 à ce qui manque vraiment.

### etudes-8 — [basse] Statuts contradictoires entre les études de la console et des modes et leurs tâches
- **Preuve** : CONSOLE_UAT_USER_FRIENDLY.md:3-4 « Statut (23/10/2026) … réalisation en cours, tâche T76 », sans mention de la modification de D21 du 28/10 (retenue sans limite, T86), que le registre ARCHITECTURE_ET_DECISIONS.md:201 porte pourtant. ETUDE_MODES_PLATEFORME.md:3 « RÉALISÉ le 28/10/2026 » alors que PLAN_AND_REVIEW.md:1066 garde T77 `EN COURS`. CLI_PLAN.md:3-5 : phase 5 « dans l'attente de votre validation » depuis le 22/10 (T65 `EN COURS`, PLAN_AND_REVIEW.md:903).
- **Impact** : Le lecteur ne sait pas si l'étude reflète la décision actuelle. Dans CONSOLE_UAT_USER_FRIENDLY §7, la limite de 30 min de la retenue peut encore être lue comme en vigueur, alors que D21 a été modifiée.
- **Proposition** (rien n'est fait) : Mettre à jour les en-têtes de statut (renvoi à D21 modifiée et à T86 ; statut unique pour T77). Regrouper dans §4.3 les validations qui attendent l'utilisateur (T65 phase 5, T76, T77 U6 et accueil, T87 à l'écran).

## 8. Intégrité mécanique (liens, renvois, identifiants)

### liens-1 — [moyenne] ALL_COMMANDS.md (lu par la console) donne encore des sous-commandes françaises qui n'existent plus après T83/D23
- **Preuve** : ALL_COMMANDS.md:441 « `acceptance_mca.sh` (`project add|retirer`, `remise-a-zero`, `quitter`, `renovate run`, `panne … on|off`, `retenue … ≠ etat` …) » et « `platform_mca.sh status|arreter` » ; ALL_COMMANDS.md:418 « (comme `remise-a-zero` …) », :442 et :509 « `remise-a-zero` ». Le code n'accepte que les noms anglais : acceptance_mca.sh:1015 `remove)`, :1020 `reset)`, :1021 `quit)`, :1023 `fault)`, :1024 `hold)` ; platform_mca.sh:507 `stop)`.
- **Impact** : D23 (rupture nette : l'ancien nom n'existe plus) n'est pas respectée dans la page de manuel que la console affiche : un exploitant qui recopie `remise-a-zero`, `quitter`, `panne`, `retenue` ou `arreter` reçoit un refus d'usage.
- **Proposition** (rien n'est fait) : Remplacer partout dans ALL_COMMANDS.md les anciens noms par reset, quit, fault, hold, project remove, stop et status (ce fichier est lu par la console, donc contrôle complet avant commit). Faire aussi un grep des mêmes anciens noms dans MANUEL_ADMINISTRATEUR.md:753.

### liens-2 — [moyenne] AGENTS.md §2 décrit les niveaux interdits de reset_mca.sh avec des noms qui n'existent plus
- **Preuve** : AGENTS.md:53 « `./reset_mca.sh platform|tout` (`recette` est autorisé … comme pour `./acceptance_mca.sh project remove NOM` et `remise-a-zero` — T61) ». Le code n'accepte que reset_mca.sh:95 `acceptance)` et :97 `all)`, et acceptance_mca.sh:1020 `reset)`.
- **Impact** : La règle de sécurité que lit chaque agent désigne le niveau destructeur par `tout` au lieu de `all`, et le niveau permis par `recette` au lieu de `acceptance`. Un agent qui cherche ce qui lui est interdit ou permis peut mal lire la règle, ou lancer une commande refusée.
- **Proposition** (rien n'est fait) : Réécrire la ligne avec `platform|all` (interdits), `acceptance` (permis) et `acceptance_mca.sh reset`. Garder `recette` seulement comme le mot à taper pour confirmer (reset_mca.sh:11).

### liens-3 — [moyenne] La fiche D15, pourtant tranchée, est restée en entier dans PLAN_AND_REVIEW.md §5 avec un état périmé
- **Preuve** : PLAN_AND_REVIEW.md:341 « ### D15 — … s'en protéger ? » puis :342 « La fiche ci-dessous reste la référence jusqu'au choix du moyen » ; la même section donne au tableau D15 « tranché le 22/10/2026 (registre §4.2) » ; ARCHITECTURE_ET_DECISIONS.md:197 « A-1 révisé (validé par l'utilisateur le 22/10/2026 …) ». Aucun fichier legacy/ARBITRAGES_2026-10-22.md n'existe (ls legacy/ARBITRAGES_* → 14, 15, 19, 21, 27, 28).
- **Impact** : La procédure d'AGENTS.md §7 n'est pas appliquée : on retire la fiche du plan et son texte part dans legacy/. Dans le §5, qui doit ne lister que les arbitrages ouverts (D25, D26, D27), une fiche d'environ 65 lignes dit encore « en attente du choix du moyen ». Un lecteur peut croire D15 ouvert.
- **Proposition** (rien n'est fait) : Déplacer la fiche D15 dans un legacy/ARBITRAGES_2026-10-22.md (ou dans le fichier du 21/10) et compléter la liste des fichiers en tête de ARCHITECTURE_ET_DECISIONS.md §4.2 (ligne 180).

### liens-4 — [basse] Le tableau des arbitrages de PLAN_AND_REVIEW.md §5 n'a pas de ligne D20, alors que D20 est au registre
- **Preuve** : ARCHITECTURE_ET_DECISIONS.md:200 « | D20 | Contrôles rejoués à chaque modification (T75 … » ; le tableau de PLAN_AND_REVIEW.md §5 passe de D19 à D21 (les lignes D12 à D27 suivent l'en-tête « | ID | Sujet | État | Option retenue | »).
- **Impact** : Le récapitulatif des décisions est incomplet : il manque D20, la règle des contrôles ciblés (T75) qu'AGENTS.md §3 applique tous les jours.
- **Proposition** (rien n'est fait) : Ajouter la ligne D20 (tranchée, renvoi au registre §4.2), ou dire explicitement que le tableau ne liste que certaines décisions.

### liens-5 — [basse] CHOIX_A_REVOIR.md, à revoir avec l'utilisateur, cite des commandes renommées depuis
- **Preuve** : CHOIX_A_REVOIR.md:51 « `./remise_a_zero_mca.sh recette` (index) » et :52 « `./recette_mca.sh panne etat` » ; les scripts actuels sont reset_mca.sh et acceptance_mca.sh (renommage noté en PLAN_AND_REVIEW.md:1037-1039).
- **Impact** : Le document qui sert de support à la revue de demain désigne des scripts qui n'existent plus. L'utilisateur ne peut pas vérifier directement les points qu'on lui soumet.
- **Proposition** (rien n'est fait) : Ajouter le nom actuel à côté de l'ancien (par exemple `reset_mca.sh acceptance`, `acceptance_mca.sh fault status`), ou une note en tête sur le renommage T83.

### liens-6 — [basse] Les relectures ARGON pointent par liens cliquables vers des scripts qui n'existent plus, et en chemins absolus file:///
- **Preuve** : ARGON_REVIEW.md:247, ETUDE_MODES_PLATEFORME_ARGON.md:8, :68 et :97 : liens vers file:///Users/fire/code/projects/arm/mca/recette_mca.sh ; CLI_PLAN_REALISATION_ARGON.md:117 (recette_mca.sh#L585-L601) et :143 (remise_a_zero_mca.sh#L40-L42). Contrôle par script : la cible n'existe pas. Ces deux fichiers ARGON contiennent en tout environ 75 liens file:/// absolus (ARGON_REVIEW.md:54 et suivantes).
- **Impact** : Les liens sont cassés sur GitHub ou GitLab et pour tout autre poste. Les numéros de ligne #Lnn sont figés et probablement décalés depuis. Ce sont des avis « rien n'est décidé » : l'effet se limite à la vérification des preuves.
- **Proposition** (rien n'est fait) : Décider si ces relectures se figent comme archives (passage dans legacy/) ou se tiennent à jour (liens relatifs, noms actuels). Aucune réécriture sans accord.

### liens-7 — [basse] API_TEXTUAL.md (lu par la console) garde des liens relatifs au site Textual, cassés dans le dépôt
- **Preuve** : mca/console/API_TEXTUAL.md:33 « Push a new [screen](/guide/screens) … » ; même chose en :39, :50 (/guide/screens), :116, :122 (/guide/actions) et :207 (/guide/workers). Aucune de ces cibles n'existe dans le projet.
- **Impact** : Mineur : le texte a été copié de la documentation Textual. Les liens ne mènent nulle part dans le dépôt, mais le contrôle des noms Textual permis ne s'en sert pas.
- **Proposition** (rien n'est fait) : Mettre l'URL absolue https://textual.textualize.io/guide/… ou retirer le lien. Le fichier se traite comme du code (contrôle complet avant commit, cf. D27).

### liens-8 — [basse] Un worktree d'agent est resté dans le projet, avec une vieille copie de toute la documentation
- **Preuve** : `git worktree list` → « /Users/fire/code/projects/arm/mca/.claude/worktrees/agent-a39b3457e4de07dda 598b15a [worktree-agent-a39b3457e4de07dda] », exclu par .git/info/exclude:11. Il contient d'anciennes versions de AGENTS.md, ALL_COMMANDS.md, PLAN_AND_REVIEW.md… avec les noms d'avant T83 (grep recette_mca.sh → une trentaine de fichiers .md).
- **Impact** : Un grep -rn sur *.md lancé depuis la racine, comme le demande AGENTS.md §6.7, remonte des faux positifs venus de cette copie et peut faire corriger le mauvais fichier. Il reste aussi une branche worktree-agent-… dans le dépôt.
- **Proposition** (rien n'est fait) : Faire décider par l'utilisateur s'il faut retirer ce worktree et sa branche (git worktree remove après vérification qu'aucun travail n'y est perdu), ou exclure .claude/ des grep d'audit.

### liens-9 — [basse] Contrôles mécaniques sans anomalie : identifiants Txx et Dxx, ancres #section
- **Preuve** : Script /tmp/audit_liens/c.py : tous les identifiants T01 à T87 et D01 à D27 cités hors legacy/ sont définis, sauf T24, qui n'est cité nulle part. Script a.py : aucune ancre markdown #section cassée entre fichiers .md. Script b.py : les renvois « fichier.md §N » sans section titre correspondante (AGENTS.md §6.0, §6.2, §6.7, PLAN_AND_REVIEW.md §0.6) visent des éléments de listes numérotées qui existent (PLAN_AND_REVIEW.md:39, item 6).
- **Impact** : Rien à corriger de ce côté : les renvois Txx, Dxx et §N sont cohérents. Seuls les noms de commandes et les fiches mal rangées posent problème.
- **Proposition** (rien n'est fait) : Si l'utilisateur le décide plus tard, transformer ces scripts en contrôle de documentation. Sans objet tant que la règle « documentation seule : aucun contrôle » s'applique.
