# Supervision — MCA-392 (version rapide mains libres MCA MCS + interface et renommage)

> **Objet** : dire qui fait quoi, dans quel ordre, et comment on vérifie, pour appliquer `plan.md` d'MCA-392 sans rien casser d'autre : deux lots d'exécution, un lot de preuve réelle, leurs prompts et les contrôles que rejoue le superviseur.

`plan.md` dit quoi faire (§2 et §3) et ce qu'il ne faut pas casser (§5) ; ce document n'en recopie rien, il y renvoie.

## 1. Avant de commencer

Pour reprendre après la passation, utiliser `handoff-prompt.md` et le dernier constat du fil sur `origin/main`. Depuis un clone de branche, récupérer les références avec `git fetch origin` et lire le ticket avec `git show`. Le §1.2 ci-dessous décrit le démarrage initial.

### 1.1 Accord exigé

Ce document, comme `plan.md`, n'est pas un feu vert (`AGENTS.md`, règles n° 1 à 3). Rien ne s'exécute tant que l'utilisateur n'a pas donné lui-même le prompt ci-dessous à une session de supervision : ce prompt porte son accord d'exécution, son accord d'orchestration (`AGENTS.md`, règle n° 2) et la réutilisation de l'environnement de la console. Il ne porte aucun accord de fusion.

### 1.2 Prompt du superviseur (à coller tel quel dans une session ouverte dans `/Users/fire/code/projects/arm/mca`)

```text
Tu es le superviseur d'MCA-392 (version rapide mains libres du Quick Start MCA MCS + interface, et renommage de l'entrée MCA MCS). Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle.

MON ACCORD (utilisateur) : j'approuve le plan d'MCA-392 et j'autorise son exécution complète : lots 1 et 2 (code, tests, documents) sur la branche mca-392-quick-start-mcs-ui-rapide, puis lot 3 (preuve réelle sur la plateforme de test de ce Mac). Orchestration OK pour confier les lots 1 et 2 à un agent d'exécution, l'un après l'autre. J'autorise la réutilisation en lecture de l'environnement de console /Users/fire/code/projects/arm/mca/.local/venv-console par les clones de /tmp (variable MCA_VENV_CONSOLE), sans aucune installation. Aucune fusion dans main sans un nouvel accord explicite de ma part.

À LIRE D'ABORD, EN ENTIER, avant tout geste : AGENTS.md ; PROJECT_RULES.md ; .claude/rules/checks-and-tests.md ; .claude/rules/docs-read-by-code.md ; puis, dans le dossier d'MCA-392 sous issues/present/ : issue.md, comments.md (toutes les décisions : 1.2, 2.1, 3, 5.1, 3e position du menu, 6.2), design.md, plan.md (en entier, §5 compris) et supervision.md. Tu appliques supervision.md à la lettre : c'est lui qui donne les dossiers, les prompts des lots, les contrôles et l'ordre.

TON RÔLE : confier un lot, vérifier toi-même ce qui est rendu en rejouant les contrôles de supervision.md (jamais sur la foi d'un compte rendu), écrire ton constat au fil sur main, puis seulement confier le lot suivant. Tu joues toi-même le lot 3. Tu ne codes pas et tu ne corriges pas à la place de l'exécuteur, sauf un défaut certain et local d'un lot livré, que tu corriges sur la branche de l'issue et notes au fil.

CE QUI NE DOIT PAS ÊTRE CASSÉ (priorité absolue) : les sept autres recettes rapides, la recette de gouvernance MCA GitOps, la liste des commandes et l'accueil doivent se comporter après comme avant. Pour cela :
- plan.md §5 est la règle des deux lots : fichiers permis (liste fermée), fichiers gelés, tests existants modifiables (liste fermée), relevé de départ, preuves d'invariance. Tu rejoues toi-même les commandes du §5.4 après chaque lot.
- Un test existant hors liste ne se modifie jamais pour passer. Un lot qui rend un test rouge, sauté ou perdu (Ran N tests plus petit qu'attendu) est refusé et renvoyé à l'exécuteur avec le constat exact.
- Aucune commande sur une plateforme pendant les lots 1 et 2. Au lot 3, tu notes l'état trouvé avant et tu le rétablis après ; tu ne rejoues aucune autre recette réelle (règle « ne vérifier que ce qui est touché »).
- Le dossier /Users/fire/code/projects/arm/mca est partagé et porte la plateforme : tu n'y écris rien pendant les lots 1 et 2 (tout se fait dans les clones de /tmp de supervision.md §1.4). Tu n'y changes de branche que pendant le lot 3, selon supervision.md, et tu le remets sur main à la fin.

INTERDITS : fusionner ; pousser sur main autre chose que les fichiers du ticket ; --force, reset --hard, réécriture d'historique, stash ; installer quoi que ce soit ; lire un secret (.local/secrets/) ; créer une issue ; lancer bin/check_all.sh en dehors de la fin du lot 2 ; toucher à un cluster en dehors du lot 3.

SI LA RÉALITÉ CONTREDIT LE PLAN : tu arrêtes le geste concerné, tu établis la cause, tu appliques les décisions déjà prises dans design.md et plan.md si elles donnent la réponse et tu corriges alors la spécification sur main avant de reprendre. S'il reste un choix qui m'appartient (périmètre, comportement visible en démonstration, sécurité), tu me le poses selon la skill user-arbitration : présentation fonctionnelle, options numérotées, effet d'une non-réponse, recommandation.

À CHAQUE ARRÊT comme à la fin : tout est commité et poussé (le non vérifié en « WIP, non validé » sur la branche, jamais sur main) ; git status --short et git log @{u}.. vides dans chaque clone et dans le dossier du projet, dits dans le compte rendu.

COMPTE RENDU FINAL, en français : ce qui est prouvé et par quelle commande, ce qui ne l'est pas, chaque fichier modifié et pourquoi, les durées réelles du lot 3, puis la commande de fusion proposée sans la lancer.
```

### 1.3 Ce que le superviseur fait et ne fait pas

- **Il fait** : poser `in progress` sur `main`, créer et pousser la branche, préparer les clones, confier le lot 1, le vérifier, confier le lot 2, le vérifier, jouer le lot 3, écrire chaque constat au fil sur `main`, rendre compte, proposer la fusion.
- **Il ne fait pas** : coder ou corriger à la place de l'exécuteur (hors défaut certain et local, noté au fil), fusionner, installer, lire un secret, croire un compte rendu sans rejouer ses contrôles, rejouer une recette réelle que ce ticket ne touche pas.

### 1.4 Dossiers de travail

Le dossier `/Users/fire/code/projects/arm/mca` est celui de la plateforme et d'autres sessions y commitent des tickets sur `main` : ni le superviseur ni l'exécuteur n'y travaillent pendant les lots 1 et 2 (MCA-324). Trois clones dans `/tmp`, créés par le superviseur :

```bash
git clone --branch main https://github.com/brainztorm/mca.git /tmp/mca-392-ticket        # tickets : fil, cases, étiquette (main)
cd /tmp/mca-392-ticket && git push origin main:refs/heads/mca-392-quick-start-mcs-ui-rapide   # la branche naît de main, après le commit « in progress »
git clone --branch mca-392-quick-start-mcs-ui-rapide https://github.com/brainztorm/mca.git /tmp/mca-392-exec    # exécuteur
git clone --branch mca-392-quick-start-mcs-ui-rapide https://github.com/brainztorm/mca.git /tmp/mca-392-verif   # vérification du superviseur
```

Avant de créer la branche : `git ls-remote --heads origin mca-392-quick-start-mcs-ui-rapide` doit être vide (sinon la reprendre, `AGENTS.md` §1, MCA-322).

Les tests d'écran réutilisent l'environnement du dossier du projet, sans rien installer. Dans chaque clone, avant tout test :

```bash
export MCA_VENV_CONSOLE=/Users/fire/code/projects/arm/mca/.local/venv-console
test -x "$MCA_VENV_CONSOLE/bin/python" && echo "environnement de console présent"
```

`bin/check_all.sh` le reprend de lui-même (`code/mca/tools/console_venv.sh`, `console_venv_preparer`) : son journal dit la provenance `MCA_VENV_CONSOLE`. Un journal qui annonce une installation ou un saut des tests d'écran est un écart.

---

## 2. Tableau des lots

| Lot | Objet (renvoi à `plan.md`) | Gestes de l'utilisateur | Durée indicative | Façon de confier |
|---|---|---|---|---|
| Lot 1 | Renommage de `quick-start`, noyau de la console, scénario rapide au 3e rang du menu final, et tous les tests que cela touche, tests d'écran décalés compris (§1, §2.1 à §2.8, §5) | Aucun | 30 à 45 min | Sous-agent, dans `/tmp/mca-392-exec` |
| Lot 2 | Écrans (`ecrans.py`), aide du lanceur, documents de référence, trois nouveaux tests d'écran, contrôle complet (§3.1 à §3.4, §5) | Aucun | 20 à 30 min | Sous-agent, dans `/tmp/mca-392-exec` |
| Lot 3 | Preuve réelle : deux démonstrations complètes enchaînées sur la plateforme de test, puis retour à l'état trouvé (§3.5) | Aucun ; pendant ce lot, aucune autre session ne doit écrire dans le dossier du projet | 30 à 40 min | Le superviseur lui-même, au premier plan |

Le superviseur vérifie chaque lot avant le suivant. En cas d'écart, il en établit la cause et applique les décisions déjà prises ; un choix qui engage l'utilisateur suit la procédure `user-arbitration`.

---

## 3. Entrée de supervision dans le fil

Après chaque lot vérifié, le superviseur ajoute dans `/tmp/mca-392-ticket` une entrée à `comments.md` d'MCA-392 (un paragraphe par ligne, sans lien relatif ni chemin d'issue), sous le titre `## AAAA-MM-JJ HH:MM — <son nom> (<son modèle>, supervision)` : chaque contrôle en `commande → résultat`, les nombres `Ran N tests` de départ et de fin, le commit vérifié. Puis commit `MCA-392 : …` (72 caractères au plus) et push sur `main`.

---

## 4. Détail des lots

### Lot 1 — Renommage, noyau, scénario rapide, menu et tests

**Prérequis vérifiés par le superviseur** :
- MCA-392 est dans `issues/present/` sur `main`, étiquette `in progress` posée, accord de l'utilisateur cité mot pour mot au fil, `main` poussé.
- La branche existe sur `origin`, identique à `main` ; `/tmp/mca-392-exec` est sur elle, `git status --short` vide.

**Prompt complet du Lot 1** :

```text
Tu es l'IA d'exécution d'MCA-392 (version rapide mains libres du Quick Start MCA MCS + interface). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes les commits de ton vrai nom et de ton vrai modèle.

Dossier : /tmp/mca-392-exec, branche mca-392-quick-start-mcs-ui-rapide. Tu ne lis et n'écris que dans ce dossier et dans /tmp. Tu n'ouvres jamais /Users/fire/code/projects/arm/mca, sauf son environnement de console, en lecture, par la variable ci-dessous.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md ; .claude/rules/docs-read-by-code.md ; puis design.md et plan.md d'MCA-392 (sous issues/present/) : §1, §2.1 à §2.8, §4 et §5 en entier.

Accord de l'utilisateur : « J'autorise l'exécution du lot 1 du plan d'MCA-392 (renommage de quick-start, noyau de la console, scénario rapide au 3e rang du menu final, tests), et rien d'autre. »

Ton but : après ce lot, la nouvelle entrée existe et tout ce qui existait se comporte exactement comme avant. plan.md §5 est ta règle de conduite ; en cas de doute entre « finir » et « ne rien casser », tu ne casses rien et tu t'arrêtes.

Marche à suivre, dans cet ordre :
1. Environnement : export MCA_VENV_CONSOLE=/Users/fire/code/projects/arm/mca/.local/venv-console ; vérifie que "$MCA_VENV_CONSOLE/bin/python" est exécutable. N'installe rien.
2. Relevé de départ, avant toute modification : lance les deux commandes de tests de plan.md §2.8 D ; note chaque « Ran N tests » et « OK » dans .local/state/mca392-lot1-notes.txt. Si le départ n'est pas vert, arrête-toi et rends compte.
3. Applique plan.md §2.1 à §2.8, un sujet par commit, dans l'ordre des cinq commits de plan.md §5.5. Avant chaque modification, retrouve dans le fichier l'extrait « Avant » du plan : s'il n'y est pas tel quel, n'improvise pas, suspends ce geste et note-le.
4. Pour chaque nouveau test : écris-le d'abord, lance-le seul, constate son échec (une ligne dans tes notes), puis écris le code, puis constate le vert.
5. Après chaque commit : les deux commandes de plan.md §2.8 D sont vertes. Pousse aussitôt (git push).
6. À la fin : rejoue les commandes de plan.md §5.4 et compare chaque « Ran N tests » au relevé de départ : départ + tests ajoutés, que tu énumères un par un.

Règles :
- Commits « MCA-392 : … », 72 caractères au plus, poussés aussitôt sur mca-392-quick-start-mcs-ui-rapide ; jamais sur main ; jamais --force, reset --hard, stash ni réécriture d'historique.
- Fichiers permis : uniquement ceux du « Lot 1 » de plan.md §5.1. Fichiers gelés : plan.md §5.2. Dans test_console_ui.py, seulement les quatre emplacements de plan.md §3.3.A. Dans user-acceptance-plan.md, seulement la ligne 48, en gardant intact « Quick Start UAT MCA MCS » avant le tiret long.
- Tests existants : tu ne modifies que ceux listés dans plan.md §5.3 point 2. Tout autre test existant qui échoue désigne un défaut de ton code : corrige le code. Jamais de skip, d'assertion affaiblie ni de valeur attendue retouchée.
- Rien d'autre que la tâche : ni refonte, ni renommage, ni remise en forme, ni correction d'un défaut voisin, ni dépendance nouvelle. Le noyau n'importe que la bibliothèque standard.
- Pièges de plan.md §4, à relire avant de commencer : contrôle des booléens dans lire_entete (ligne 215), pas de en_pas_a_pas sur renovate-lancer, import scenario as scenario_mod dans deroule.py, clé « pause-fin » dans TITRES_ACTIONS, titres exacts des sept entrées existantes de QUICK_STARTS, apres = ["5.6"] sur 5.7a et 5.7, assertion geste == [GESTE_IA_LOCALE], assistant jouer(faux, sc, …) et non Deroule.jouer.
- Aucune commande sur une plateforme : ni bin/platform_mca.sh, ni bin/acceptance_mca.sh, ni kubectl, ni lancement réel de la console. Ne lance pas bin/check_all.sh (il est joué en fin de lot 2). Aucune lecture de secret.
- Tu n'écris pas dans issues/ (les tickets vivent sur main) : tes relevés vont dans .local/state/mca392-lot1-notes.txt, ignoré par git, et dans ton compte rendu.
- Si la réalité contredit le plan : suspends le geste concerné, garde ce qui est vert et poussé, et consigne pour la supervision le comportement observé, sa preuve et l'instruction en cause. Ne choisis pas à la place du plan.
- À la fin comme à tout arrêt : commit et push, le travail non vérifié compris (« MCA-392 : WIP, non validé : … » sur ta branche) ; git status --short et git log @{u}.. vides, dits dans le compte rendu.

Vérifiable à la fin :
- Les deux commandes de plan.md §2.8 D : « OK », aucun échec, aucune erreur ; python3 code/mca/tools/check_project_rules.py : « RÈGLES DU PROJET : CONFORMES ».
- Les quatre commandes de plan.md §5.4 donnent les résultats attendus (un seul scénario existant modifié, d'une ligne ; un seul couple ajouté dans QUICK_STARTS et les sept couples existants identiques dans le même ordre ; aucun fichier hors liste).
- scenario.valider du nouveau scénario rend [] ; le moteur conclut OK sur parcours_mcs_ui(True) et NON CONCLUANT avant la durée limite sur parcours_mcs_ui(False).
- MCA-392 ajoute une entrée juste avant la première recette complète. Vérifier les identifiants et le décompte du §1.2 selon la base. Avec les trois démonstrations présentes, MCA GitOps rapide 1 Mac, MCA GitOps rapide 2 Mac LAN et MCA MCS + interface rapide occupent les rangs 1, 2 et 3. Les sept recettes complètes suivent dans leur ordre initial.

Puis arrête-toi et rends un compte rendu en français : commits (un par sujet), relevé de départ et de fin (« Ran N tests »), chaque test ajouté et l'échec constaté avant le code, chaque fichier modifié et pourquoi, ce qui n'a pas été vérifié. Ne commence pas le lot suivant.
```

**Vérification du superviseur (dans `/tmp/mca-392-verif`, `MCA_VENV_CONSOLE` exporté)** :

1. Récupérer la branche et contrôler les fichiers touchés :
   ```bash
   cd /tmp/mca-392-verif && git pull --ff-only && git diff --name-only origin/main..HEAD
   ```
   Attendu : uniquement des chemins du « Lot 1 » de `plan.md` §5.1.
2. Rejouer les quatre commandes de `plan.md` §5.4 : résultats attendus écrits sous chacune.
3. Contrôler que seuls les tests existants permis ont changé :
   ```bash
   git diff origin/main..HEAD -- code/tests/ | grep -E '^-[^-]' | grep -vE '^-\s*(#|$)'
   ```
   Attendu : seules des lignes retirées des quatre méthodes de `plan.md` §2.8 A et des quatre emplacements de `plan.md` §3.3.A. Toute autre ligne de test retirée ou changée est un refus du lot.
4. Règles du projet et tests, relevés comparés à ceux de `main` :
   ```bash
   python3 code/mca/tools/check_project_rules.py
   PYTHONPATH=code/tests python3 -m unittest test_console_scenario test_console_plateforme test_console_moteur test_console_deroule test_console_chapitres test_console_fil test_console_conditions test_console_catalogue test_console_navigateurs test_console_execution test_console_releve test_console_lancement test_console_confirmations test_console_identifiants
   PYTHONPATH=code/tests "$MCA_VENV_CONSOLE/bin/python" -m unittest test_console_ui
   ```
   Attendu : `RÈGLES DU PROJET : CONFORMES` ; `OK` deux fois, sans `skipped` nouveau ; chaque `Ran N tests` vaut celui de `main` (rejoué dans `/tmp/mca-392-ticket` avec les mêmes commandes) plus les tests ajoutés annoncés.
5. Lire le diff de `deroule.py` et de `scenario.py` en entier : aucun chemin existant ne change quand les trois booléens valent `False` et qu'aucun lien ne porte `ouvrir`.

---

### Lot 2 — Écrans, aide, documents, tests d'écran et contrôle complet

**Prérequis vérifiés par le superviseur** :
- Le Lot 1 est vérifié vert et consigné au fil sur `main` ; `/tmp/mca-392-exec` est à jour sur la branche, `git status --short` vide.
- L'image locale du contrôleur existe pour `test_gitops_yaml` : ce ticket ne change ni `Dockerfile.controller` ni son verrou, l'image qui a servi au contrôle complet d'MCA-391 sur ce Mac (22/11/2026) reste la bonne. Ne pas démarrer d'avance le moteur `container` (MCA-380).

**Prompt complet du Lot 2** :

```text
Tu es l'IA d'exécution d'MCA-392 (version rapide mains libres du Quick Start MCA MCS + interface). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes les commits de ton vrai nom et de ton vrai modèle.

Dossier : /tmp/mca-392-exec, branche mca-392-quick-start-mcs-ui-rapide (commence par git pull --ff-only). Tu ne lis et n'écris que dans ce dossier et dans /tmp. Tu n'ouvres jamais /Users/fire/code/projects/arm/mca, sauf son environnement de console, en lecture, par la variable ci-dessous.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md ; .claude/rules/docs-read-by-code.md ; puis design.md et plan.md d'MCA-392 (sous issues/present/) : §3.1 à §3.4, §4 et §5 en entier.

Accord de l'utilisateur : « J'autorise l'exécution du lot 2 du plan d'MCA-392 (écrans de la console, aide du lanceur, documents de référence, tests d'écran, contrôle complet), et rien d'autre. »

Ton but : l'écran de présentation et l'écran de test servent la démonstration rapide, et les sept autres recettes rapides gardent exactement leurs écrans. plan.md §5 est ta règle de conduite ; en cas de doute entre « finir » et « ne rien casser », tu ne casses rien et tu t'arrêtes.

Marche à suivre, dans cet ordre :
1. Environnement : export MCA_VENV_CONSOLE=/Users/fire/code/projects/arm/mca/.local/venv-console ; vérifie que "$MCA_VENV_CONSOLE/bin/python" est exécutable. N'installe rien.
2. Relevé de départ, avant toute modification : PYTHONPATH=code/tests "$MCA_VENV_CONSOLE/bin/python" -m unittest test_console_ui ; note « Ran N tests » et « OK » dans .local/state/mca392-lot2-notes.txt. Si le départ n'est pas vert, arrête-toi et rends compte.
3. Écrans (plan.md §3.1), un commit : les trois nouveaux tests d'écran de plan.md §3.3 B écrits d'abord et vus en échec, puis ecrans.py. Tout ce que tu ajoutes dans PresentationScreen et TestScreen est conditionné par entete.continu_par_defaut, entete.ouverture_auto ou deroule.pause_fin_faite : sans eux, l'écran rend et fait exactement ce qu'il faisait. Décision 6.2 : action_ouvrir_adresse et PresentationScreen.ouvrir_liens_plateformes ne changent pas.
4. Aide du lanceur (plan.md §3.2, points 1 et 2), un commit.
5. Documents (plan.md §3.2, points 3 à 9), un commit. Dans all-commands.md : aucune ligne de l'index en tête, aucun titre, aucune ancre ne change ; tu ajoutes une ligne de tableau et complètes des paragraphes. Dans user-acceptance-plan.md : aucun titre ne change. Passe doc-check du point 9.
6. Contrôles ciblés : python3 code/mca/tools/check_project_rules.py ; puis la commande de tests de plan.md §3.4 point 1.
7. Contrôle complet du ticket, une seule fois, à la fin : L=$(mktemp /tmp/check.XXXXXX); bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran |MCA_VENV_CONSOLE|skipped" "$L". Garde le chemin du journal pour ton compte rendu.

Règles :
- Commits « MCA-392 : … », 72 caractères au plus, poussés aussitôt sur mca-392-quick-start-mcs-ui-rapide ; jamais sur main ; jamais --force, reset --hard, stash ni réécriture d'historique.
- Fichiers permis : uniquement ceux du « Lot 2 » de plan.md §5.1. Fichiers gelés : plan.md §5.2 (dont navigateurs.py, ui/app.py et tous les scénarios).
- Tests existants : aucun n'est modifié dans ce lot. Tu ajoutes trois tests dans test_console_ui.py, rien d'autre. Un test existant qui échoue désigne un défaut de ton code : corrige le code. Jamais de skip, d'assertion affaiblie ni de valeur attendue retouchée.
- Rien d'autre que la tâche : ni refonte, ni renommage, ni remise en forme, ni correction d'un défaut voisin, ni dépendance nouvelle.
- Contrôle complet : attendu EXIT=0, « TOUS LES CONTRÔLES SONT VERTS », « Ran N tests » puis « OK », les tests d'écran joués avec la provenance MCA_VENV_CONSOLE et non sautés. Ne démarre pas d'avance le moteur container. S'il échoue : lis le journal, corrige ton code si la cause est dans ce lot, relance une fois ; si la cause est hors de ce ticket (image locale du contrôleur absente pour test_gitops_yaml, par exemple), ne bricole rien : relève le message exact et rends compte.
- Aucune commande sur une plateforme : ni bin/platform_mca.sh, ni bin/acceptance_mca.sh, ni kubectl, ni lancement réel de la console. Aucune lecture de secret.
- Tu n'écris pas dans issues/ : tes relevés vont dans .local/state/mca392-lot2-notes.txt, ignoré par git, et dans ton compte rendu.
- Si la réalité contredit le plan : suspends le geste concerné, garde ce qui est vert et poussé, et consigne pour la supervision le comportement observé, sa preuve et l'instruction en cause. Ne choisis pas à la place du plan.
- À la fin comme à tout arrêt : commit et push, le travail non vérifié compris (« MCA-392 : WIP, non validé : … » sur ta branche) ; git status --short et git log @{u}.. vides, dits dans le compte rendu.

Vérifiable à la fin :
- test_console_ui : « OK », relevé de départ + 3 tests ; les trois nouveaux tests vus en échec avant ecrans.py.
- Pour un test sans les nouveaux réglages (quick-start, quick-start-mcs-ui, MCA GitOps) : PresentationScreen garde ses deux boutons et son texte ; TestScreen ouvre les mêmes liens et propose la même fin. Les tests d'écran existants, intacts, le prouvent.
- git diff --name-only origin/main..HEAD : uniquement des chemins de plan.md §5.1 (lots 1 et 2).
- bin/check_all.sh : EXIT=0, « TOUS LES CONTRÔLES SONT VERTS », nombres « Ran N tests » cités.

Puis arrête-toi et rends un compte rendu en français : commits, relevés de départ et de fin, journal du contrôle complet et ses lignes « Ran », chaque fichier modifié et pourquoi, chaque phrase de document changée, ce qui n'a pas été vérifié.
```

**Vérification du superviseur (dans `/tmp/mca-392-verif`, `MCA_VENV_CONSOLE` exporté)** :

1. Fichiers touchés depuis `main` :
   ```bash
   cd /tmp/mca-392-verif && git pull --ff-only && git diff --name-only origin/main..HEAD
   ```
   Attendu : uniquement des chemins de `plan.md` §5.1.
2. Aucun test existant modifié dans ce lot (`<tête du lot 1>` = commit vérifié à la fin du lot 1) :
   ```bash
   git diff <tête du lot 1>..HEAD -- code/tests/ | grep -cE '^-[^-]'
   ```
   Attendu : `0` (ce lot n'ajoute que des lignes dans les tests).
3. Le manuel lu par le code garde son index, ses titres et ses ancres :
   ```bash
   git diff origin/main..HEAD -- docs/manuals/commands/all-commands.md | grep -E '^[-+]#'
   ```
   Attendu : aucune ligne (aucun titre ajouté, retiré ni changé). Dans le diff complet, la seule ligne de tableau ajoutée est celle de `quick-start-mcs-ui-rapide`.
4. Règles et tests d'écran et du noyau :
   ```bash
   python3 code/mca/tools/check_project_rules.py
   PYTHONPATH=code/tests "$MCA_VENV_CONSOLE/bin/python" -m unittest test_console_ui test_console_catalogue test_console_scenario test_console_deroule test_console_plateforme test_console_moteur test_console_fil test_console_conditions test_console_chapitres test_console_navigateurs
   ```
   Attendu : `RÈGLES DU PROJET : CONFORMES` ; `OK`.
5. Contrôle complet : lire le journal rendu par l'exécuteur (`EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`, provenance `MCA_VENV_CONSOLE`, aucun saut) et comparer ses `Ran N tests` à ceux de `main` (MCA-391, 22/11/2026 : `Ran 1916 tests`, `OK (skipped=3)` ; `Ran 380 tests` pour les tests d'écran) : plus les tests ajoutés, même nombre de tests sautés. Au moindre doute, le rejouer dans `/tmp/mca-392-verif` avec la commande du prompt.
6. Lire en entier le diff d'`ecrans.py` : chaque ajout est derrière `continu_par_defaut`, `ouverture_auto` ou `pause_fin_faite`.

---

### Lot 3 — Preuve réelle sur la plateforme de test

**Prérequis vérifiés par le superviseur** :
- Les lots 1 et 2 sont vérifiés verts et consignés au fil ; `bin/check_all.sh` est vert sur la branche.
- Skill `cluster-health` jouée. Dans `/Users/fire/code/projects/arm/mca` : `git status --short` vide, branche `main`, `git pull --ff-only` fait.

**Ce que fait le superviseur, au premier plan, sans sous-agent.** Les commandes réelles ne tournent que depuis le dossier de la plateforme : il y passe sur la branche le temps de la preuve, sans y modifier aucun fichier.

```bash
cd /Users/fire/code/projects/arm/mca
git fetch origin && git checkout mca-392-quick-start-mcs-ui-rapide && git pull --ff-only
TETE=$(git rev-parse HEAD); echo "commit lancé : $TETE" ; scutil --get LocalHostName
bin/platform_mca.sh status --json > /tmp/mca392-etat-avant.json    # état trouvé (etat, gouvernance), noté au fil
```

Puis les commandes de `plan.md` §3.5, dans l'ordre (deux démonstrations, état et projet après chacune, nettoyage confirmé de la recette après la seconde Pause). Enfin, retour à l'état trouvé du dossier et de la plateforme :

```bash
bin/platform_mca.sh status --json > /tmp/mca392-etat-apres.json
git status --short ; [ "$(git rev-parse HEAD)" = "$TETE" ] && echo "branche inchangée"
git checkout main && git pull --ff-only && git status --short
```

**Attendu** : deux déroulés `EXIT=0` au verdict OK, sans autre question que « Lancer le test ? » ; après chacun, plateforme en `pause` et `demo-mcs-ui` toujours en place ; le second part sans nettoyage préalable ; après `bin/reset_mca.sh acceptance`, projet retiré, `etat` et verdict de gouvernance identiques à ceux d'avant ; `git status --short` vide, branche inchangée, dossier revenu sur `main`. Si l'état trouvé n'était pas `pause`, il est rétabli par la commande de `bin/platform_mca.sh` qui convient (`AGENTS.md` §2) et c'est écrit au fil.

**Écarts** : un verdict NON CONCLUANT pour une livraison en une seule correction de l'IA n'est pas un défaut, le déroulé est rejoué. Un commit apparu sur la branche pendant la preuve (autre session dans le dossier) n'est ni annulé ni réécrit : il est signalé à l'utilisateur. Pour tout autre écart, arrêter l’essai et relever son état. Quitter un test encore actif avec `CONFIRM_RECETTE=1 bin/acceptance_mca.sh quit`. Si la Pause automatique a déjà eu lieu et que la recette a laissé son projet, utiliser `CONFIRM_RECETTE=1 bin/reset_mca.sh acceptance`. Contrôler le retrait et le retour à l’état initial, revenir sur `main` et publier le constat au fil.

**Au fil** : machine, cluster, commit lancé, chaque commande et son résultat, durée réelle de chaque déroulé, état avant et après. Il y est aussi écrit ce que cette preuve ne couvre pas (`plan.md` §3.5) : l'ouverture réelle des onglets et la conservation des connexions, que l'utilisateur verra à son premier essai.

---

## 5. Fin

Une fois les lots 1 et 2 vérifiés verts et la preuve du lot 3 consignée :
1. Sur `main` (dans `/tmp/mca-392-ticket`) : consigner les preuves finales dans `comments.md`, cocher les cases d'« Attendu » de `issue.md` qui sont prouvées et retirer l'étiquette `in progress` (commit dédié poussé sur `main`).
2. Rendre compte à l'utilisateur en français et proposer la fusion **sans la lancer** (`AGENTS.md` §1 : aucune fusion sans son accord explicite) :
   ```bash
   git checkout main && git merge --no-ff mca-392-quick-start-mcs-ui-rapide && git push origin main
   ```
3. Après accord et fusion de la branche (puis suppression de la branche locale et distante), déplacer MCA-392 de `issues/present/` vers `issues/past/` dans un commit de déplacement seul, poussé sur `main`. Une case restée non cochée garde l'issue dans `issues/present/`, l'écart décrit au fil.
---

## 6. Phase 2 — Supervision des évolutions « vitesse ×2 à ×3 et visuel par chapitre »

La première version d'MCA-392 a été fusionnée dans `main` (`c1544a1d`) sur accord utilisateur. Les évolutions de Phase 2 (`plan.md` §6) reprennent la branche `mca-392-quick-start-mcs-ui-rapide` (synchronisée avec `origin/main` à `f5fc856`) avec l'accord explicite d'implémentation et d'orchestration consigné au fil le 22/11/2026 à 20:15 et 20:24. **Aucune fusion dans `main` ni aucune modification de `.local/offline-images/` sans nouvel accord explicite de l'utilisateur.**

### 6.1 Tableau des lots Phase 2

| Lot | Objet (renvoi à `plan.md` §6) | Gestes utilisateur | Façon de confier |
|---|---|---|---|
| Lot 2.1 | Guidage `mca-ui-test` dans `mca_worker_common.py`, remise à zéro ciblée `MCA_REMISE_CIBLEE` (`execution.py`, `deroule.py`, `bin/acceptance_mca.sh`), tests dédiés (§6.2, §6.4) | Aucun | Sous-agent, dans `/tmp/mca-392-exec` |
| Lot 2.2 | Ouverture auto en `chapitre_debut` (`scenario.py`, `deroule.py`, `ecrans.py`, `console.py`), scénario `quick_start_mcs_ui_rapide.toml` (≥ 1 page par chapitre, `renovate-lancer` en `mise-en-place`, retrait `diagnostiquer`), tests, docs, unique `bin/check_all.sh` (§6.3, §6.4) | Aucun | Sous-agent, dans `/tmp/mca-392-exec` |
| Lot 2.2bis | Option 8.1 retenue : préchargement non bloquant du modèle oMLX en tâche de fond dans `mcs_ui_proof.py --check`, tests dédiés, doc et unique `bin/check_all.sh` (`plan.md` §6.6) | Accord explicite d'implémentation | Sous-agent, dans `/tmp/mca-392-exec` |
| Lot 2.3 | Arbitrage reconstruction d'image `mca-ui-runner`, preuve réelle sur `MacStudio1` (2 passages enchaînés détachés + nettoyage), mesure des durées avant/après, proposition de fusion (§6.5) | Accord éventuel pour reconstruire l'image `mca-ui-runner` ; accord final pour fusion | Le superviseur lui-même, au premier plan |

### 6.2 Vérifications indépendantes du superviseur (dans `/tmp/mca-392-verif`, `MCA_VENV_CONSOLE` exporté)

1. **Après Lot 2.1** :
   - `git pull --ff-only && git diff --name-only origin/main...HEAD` → uniquement les fichiers permis du Lot 2.1 (`plan.md` §6.4).
   - Vérifier que `COMMANDES_CONFIRMATION_RECETTE` (`execution.py`) et `_COMMANDES_CONFIRMEES` (`scenario.py`) n'ont pas changé.
   - Rejouer `python3 code/mca/tools/check_project_rules.py` et :
     ```bash
     PYTHONPATH=code/tests python3 -m unittest test_repair_prompt test_console_execution test_console_deroule test_console_scenario test_console_chapitres test_console_lancement
     ```
   - Consigner le constat dans `comments.md` sur `main` (`/tmp/mca-392-ticket`) avant de lancer le Lot 2.2.
2. **Après Lot 2.2** :
   - `git pull --ff-only && git diff --name-only origin/main...HEAD` → uniquement les fichiers permis des lots 2.1 et 2.2 (`plan.md` §6.4) ; `conditions.py`, `commandes.toml` et les 7 autres scénarios strictement intacts.
   - Vérifier `git diff origin/main...HEAD -- docs/manuals/commands/all-commands.md | grep -E '^[-+]#'` → vide.
   - Vérifier les tests d'écran et du noyau, ainsi que le journal de l'unique `bin/check_all.sh` (`EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`, provenance `MCA_VENV_CONSOLE`, aucun nouveau `skipped`).
   - Consigner le constat dans `comments.md` sur `main` (`/tmp/mca-392-ticket`) avant le Lot 2.3.
3. **Lot 2.3 (preuve réelle)** :
   - Présenter l'arbitrage court sur la reconstruction de l'image `mca-ui-runner` (avec ou sans mise à jour du cluster avant mesure).
   - Dans `/Users/fire/code/projects/arm/mca` : respecter l'état trouvé (attention à tout bloc `# --- recette:demo-mcs-ui ---` laissé par l'essai utilisateur dans `config/projects.yaml` : vérifier avant de basculer de branche !), jouer les 2 passages enchaînés détachés (`nohup` + `schedule`), comparer les durées chapitre par chapitre au Lot 3 initial (16 min 08 s / 23 min 18 s), contrôler le nettoyage final et rétablir l'état initial.
   - Consigner au fil sur `main`, rendre compte en français et proposer la commande de fusion **sans la lancer**.
4. **Après Lot 2.2bis (si autorisé)** :
   - `git pull --ff-only && git diff --name-only origin/main...HEAD` → uniquement les fichiers permis de `plan.md` §6.4 et §6.6 (`mcs_ui_proof.py`, `test_mcs_ui_proof.py`, `all-commands.md`, `user-acceptance-plan.md`).
   - Vérifier qu'aucun secret ne transite par `argv`, qu'aucun titre `#` d'`all-commands.md` ni d'`user-acceptance-plan.md` n'a changé, rejouer `test_mcs_ui_proof` dans `/tmp/mca-392-verif` et contrôler le journal de l'unique `bin/check_all.sh` (`EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`, provenance `MCA_VENV_CONSOLE`).
   - Consigner le constat dans `comments.md` sur `main` (`/tmp/mca-392-ticket`) avant le Lot 2.3.

