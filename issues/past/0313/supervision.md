# Superviser la fin d'MCA-313 : confier chaque lot, puis vérifier le travail rendu

Ce document permet à un agent de supervision de faire exécuter, lot par lot, ce qui reste d'MCA-313 (lot L7 ter puis lot L8 de `plan.md`), et de vérifier lui-même chaque lot avant de passer au suivant. Il contient les prompts à confier, et pour chaque lot les contrôles que le superviseur rejoue sans croire le compte rendu.

Le quoi-faire est dans `plan.md` (§9 ter et §10) ; ce document n'en recopie rien, il dit qui fait quoi, dans quel ordre, et comment on sait qu'un lot est bien fait.

---

## 1. Avant de commencer

### 1.1 Ce qu'il faut pour superviser
- **L'accord explicite de l'utilisateur pour orchestrer**, dans le message qui lance le superviseur (`AGENTS.md` §1, règle n° 2 : jamais d'orchestration sans demande explicite pour la tâche en cours). Sans cette phrase, le superviseur ne confie rien : il s'arrête et le dit.
- **Les outils `Agent` et `Workflow` demandent l'accord de l'utilisateur à l'écran** à chaque appel (`.claude/settings.json`, MCA-336) : prévenir l'utilisateur avant chaque lancement.
- **L'accord propre à chaque lot** : il est écrit dans le prompt du lot (§4) ; c'est l'utilisateur qui le donne en approuvant le lancement. Le superviseur ne l'élargit jamais.
- **Le dossier de la preuve** `/Users/fire/code/projects/mca_test/mca` est hors du dossier `mca/` du superviseur : il ne s'y rend que si l'utilisateur l'a ouvert pour cette tâche (`AGENTS.md` §1), et seulement en lecture, une fois l'agent du lot arrêté.

### 1.2 Message de lancement du superviseur (à donner par l'utilisateur à Opus)

```text
Tu es le superviseur de la fin d'MCA-313. J'autorise l'orchestration pour cette tâche : tu confies les lots A à E décrits dans issues/present/0313/supervision.md, un par un, à des agents Sonnet 5.5, et tu vérifies chacun avant le suivant. Je t'ouvre en lecture le dossier /Users/fire/code/projects/mca_test/mca, pour vérifier après chaque lot, sans jamais y écrire. Lis d'abord AGENTS.md, PROJECT_RULES.md §4, puis supervision.md en entier, et plan.md §9 ter et §10. Tu ne codes rien, tu ne corriges rien ; à chaque écart, tu t'arrêtes et tu me poses la question.
```

### 1.3 Ce que le superviseur fait et ne fait pas
- **Fait** : vérifier les prérequis d'un lot ; confier le lot (§2) ; vérifier le lot rendu (§4, « Vérification du superviseur ») ; écrire une entrée de supervision dans le fil ; rendre compte à l'utilisateur ; passer au lot suivant seulement si tout est vérifié ; à la toute fin, les deux gestes de suivi de la clôture (retirer `in progress`, déplacer l'issue dans `past/`, §5).
- **Ne fait pas** : écrire du code, corriger un test, résoudre un conflit, lancer une installation ou une désinstallation, fusionner, toucher au cluster autrement qu'en lecture, lire un secret. Il ne travaille jamais dans `mca_test/mca` pendant qu'un agent y travaille (MCA-324 : deux agents jamais dans le même dossier).
- **Ne croit pas un compte rendu** : chaque affirmation d'un agent se vérifie par une commande du §4 ; « un test non exécuté n'est pas un test réussi ».

### 1.4 Le dossier du superviseur
Le superviseur vérifie le dépôt depuis **son propre clone jetable**, jamais depuis `mca_test/mca` :

```bash
rm -rf /tmp/mca313-supervision
git clone -q forgejostudio:fire/mca.git /tmp/mca313-supervision
cd /tmp/mca313-supervision && git switch -q mca-313-setup && git log -1 --oneline
```

Avant chaque vérification : `cd /tmp/mca313-supervision && git fetch -q origin && git switch -q mca-313-setup && git pull -q --ff-only`.

Pour rejouer le contrôle complet dans ce clone (lots A et B), il faut, sinon deux tests échouent pour une raison d'environnement (constaté le 01/11/2026, MCA-336) : la console reliée, et une **copie** des fichiers du cache d'images que lit `code/tests/test_download_script_helpers.sh` (le vrai cache n'est jamais modifié) :

```bash
cd /tmp/mca313-supervision && mkdir -p .local/offline-images
ln -sfn /Users/fire/code/projects/arm/mca/.local/venv-console .local/venv-console
for F in versions.lock docker.io_local_mca-controller_v1.tar docker.io_local_mca-ci-tools_v1.tar docker.io_local_mca-repair-node_v1.tar; do
  cp -p "/Users/fire/code/projects/arm/mca/.local/offline-images/$F" .local/offline-images/
done
L=$(mktemp /tmp/check.XXXXXX); bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran |SAUT" "$L"
```

Attendu : `EXIT=0`, « TOUS LES CONTRÔLES SONT VERTS », deux lignes `Ran N tests` suivies de `OK`, aucune ligne « SAUTÉS ». À la fin de la supervision : `rm -rf /tmp/mca313-supervision` (environ 1 Go de copies).

---

## 2. Comment confier un lot

| Lot | Objet (`plan.md`) | Gestes de l'utilisateur | Durée indicative | Façon de confier |
|---|---|---|---|---|
| A | 9 ter.1 à 9 ter.3 : Rosetta 2 commité, une seule définition de `kiac_connait_le_cluster` | aucun | 30 à 60 min | sous-agent (`Agent`, modèle `sonnet`, au premier plan) |
| B | 9 ter.4 : fusion de `main` dans la branche | accord à l'écran si l'agent doit annuler la fusion | 30 à 60 min | sous-agent (`Agent`, modèle `sonnet`, au premier plan) |
| C | 9 ter.5 : reprise de l'installation | mot de passe du Mac si les adresses ont changé ; jeton Woodpecker dans son Terminal | 1 à 2 h | **session Sonnet ouverte par l'utilisateur** |
| D | 9 ter.6 : désinstaller puis réinstaller | sauvegarde de la clé d'oMLX ; accords à l'écran ; mot de passe du Mac (deux fois) ; jeton Woodpecker | 1 h 30 à 3 h | **session Sonnet ouverte par l'utilisateur** |
| E | 9 ter.7 et §10 : désinstallation finale, clôture | accord à l'écran ; mot de passe du Mac | 30 à 60 min | **session Sonnet ouverte par l'utilisateur** |

- **Pourquoi deux façons** : un sous-agent ne parle pas à l'utilisateur (ses messages ne reviennent qu'au superviseur) et ne peut pas attendre son « fait ». Les lots C, D et E demandent des gestes de l'utilisateur pendant de longues attentes : l'utilisateur ouvre lui-même une session Sonnet 5.5 dans `mca_test/mca` et y colle le prompt du lot ; le superviseur attend qu'il dise « lot fini », puis vérifie.
- **Un lot à la fois**, dans l'ordre A, B, C, D, E. Jamais deux agents en même temps dans `mca_test/mca`. Jamais de lot lancé en arrière-plan avant de rendre la main à l'utilisateur (pas d'attente passive).
- **Le prompt se donne tel quel** (§4) : le superviseur n'y ajoute aucun accord. S'il faut le corriger (fait nouveau), il le dit à l'utilisateur et attend son accord.
- **Si un lot échoue à la vérification** : le superviseur ne passe pas au suivant, écrit le constat dans le fil (§3), et pose la question à l'utilisateur au format de la skill `user-arbitration` (questions numérotées). Relancer le même lot, ou un correctif, demande l'accord de l'utilisateur.

---

## 3. Entrée de supervision dans le fil, après chaque lot vérifié

Depuis le clone du superviseur, une entrée à la fin de `issues/present/0313/comments.md` (l'issue n'est déplacée qu'au §5, par le superviseur) :

- titre : `## AAAA-MM-JJ HH:MM — Claude (Opus 5.5, supervision)` ;
- un paragraphe = une ligne ; chaque contrôle du §4 : commande → résultat (sans secret) ; « vérifié » ou l'écart constaté ;
- contrôle des règles : `python3 code/mca/tools/check_project_rules.py` → « CONFORMES » ;
- commit `MCA-313 : supervision du lot X, vérifié` (ou `…, écart constaté`), poussé aussitôt. C'est un commit de suivi : aucun contrôle de code pour lui (`AGENTS.md` §3). Le contrôle complet rejoué aux lots A et B vérifie le code de l'agent, pas cette entrée.

Chaque prompt commence par `git pull --ff-only` : l'agent suivant récupère ainsi l'entrée du superviseur.

---

## 4. Les lots : prompt à confier, puis vérification du superviseur

### Lot A — Rosetta 2 commité, une seule définition de `kiac_connait_le_cluster`

**Prérequis vérifiés par le superviseur** : `git log -1 --oneline origin/mca-313-setup` = la tête attendue (au moins `271dc7c`) ; aucune entrée du fil postérieure qui signale un blocage.

**Prompt**

```text
Tu es Claude Sonnet 5.5, IA d'exécution d'MCA-313 (installer et désinstaller MCA sur un Mac neuf). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow.

Dossier : /Users/fire/code/projects/mca_test/mca, branche mca-313-setup. Tu ne lis et n'écris que dans ce dossier et dans /tmp ; jamais dans /Users/fire/code/projects/arm/mca ni dans arm/gitops-test-fast-1 ou -2.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; issues/present/0313/plan.md §0.2 puis §9 ter.0, §9 ter.1, §9 ter.2 et §9 ter.3. Là où le §9 ter contredit le §0.2, le §9 ter l'emporte (journal à soi pour le contrôle complet, interdits).

Accord de l'utilisateur : « J'autorise l'exécution des sous-lots 9 ter.1, 9 ter.2 et 9 ter.3 du plan d'MCA-313, avec leurs tests et leurs documents, et rien d'autre. »

Règles :
- Un sous-lot = un commit `MCA-313 : …` (72 caractères au plus, contrôlé avant le commit), poussé aussitôt.
- Avant chaque commit qui touche du code : L=$(mktemp /tmp/check.XXXXXX); bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran " "$L" ; commiter seulement si EXIT=0 et « TOUS LES CONTRÔLES SONT VERTS ».
- Jamais --force, rebase, reset, stash ; aucune fusion. Aucun secret lu, affiché ou copié. Aucun cluster touché.
- Chaque sous-lot finit par une entrée dans issues/present/0313/comments.md : titre `## AAAA-MM-JJ HH:MM — Claude (Sonnet 5.5, exécution L7 ter)`, un paragraphe par ligne, commande → résultat.
- Si la réalité contredit le plan (fichiers modifiés autres que les quatre de Rosetta 2, git pull refusé, test inattendu qui casse, texte cité introuvable) : arrête-toi, écris le constat dans le fil, et pose la question au format de la skill user-arbitration (numérotée 1, 2, 3). Pas de correctif improvisé.

Vérifiable à la fin : deux commits poussés, « L7 bis D2, Rosetta 2 détecté puis installé » et « L7 ter, kiac_connait_le_cluster défini une seule fois » ; git status --short vide (hors fichiers déjà non suivis) ; grep -n "^kiac_connait_le_cluster()" bin/*.sh → une seule ligne, dans le Day-0 ; dernière ligne verte de chaque contrôle complet.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas la fusion de main.
```

**Vérification du superviseur** (dans son clone, §1.4 ; chaque commande se copie telle quelle)

1. Deux commits poussés, sujets de 72 caractères au plus :
   ```bash
   git log --format='%h %s' 271dc7c..origin/mca-313-setup
   git log --format=%s 271dc7c..origin/mca-313-setup | python3 -c "import sys; print([l for l in sys.stdin.read().splitlines() if len(l) > 72])"
   ```
   Attendu : les deux sujets du prompt (et d'éventuels commits de fil) ; `[]`.
2. Fichiers du commit Rosetta 2 : `git show --stat --format= <commit D2>`. Attendu : `bin/setup_mca.sh`, `code/tests/test_setup.sh`, `code/tests/test_console_confirmations.py`, `docs/manuals/administrator/installation.md`, `docs/manuals/commands/all-commands.md`, le fil ; au plus `docs/manuals/administrator/business-rules.md` en plus (corrigée seulement si le code s'en écartait).
3. Lecture permise ajoutée : `grep -n -B1 'container system property list' code/tests/test_console_confirmations.py`. Attendu : une ligne dans le tuple `"setup"`, précédée du commentaire du §9 ter.2.
4. Rosetta 2 dans le code : `grep -nE 'rosetta_requise|rosetta_presente|rosetta_ok|^moteur_fait' bin/setup_mca.sh`. Attendu : les trois fonctions, et `moteur_fait` qui appelle `moteur_repond`, `moteur_noyau_present` et `rosetta_ok`.
5. Une seule définition :
   ```bash
   grep -n '^kiac_connait_le_cluster()' bin/*.sh
   grep -n 'kiac_connait_le_cluster' bin/platform_mca.sh
   grep -n 'défini une seule fois' code/tests/test_day0_generation.sh
   ```
   Attendu : une seule définition, dans `bin/mca-init-day0-kiac_mca.sh` ; dans `platform_mca.sh`, le commentaire du §9 ter.3 et les appels, plus de définition ; le test présent.
6. Preuves au fil : lire les entrées du lot dans `issues/present/0313/comments.md`. Attendu : décision 5.1 citée ; KO de l'ancien code (Rosetta 2 : les cinq KO notés à 01:25 ; définition unique : le KO du point 1 du §9 ter.3) ; dernière ligne verte de chaque contrôle complet.
7. Contrôle complet rejoué (§1.4). Attendu : vert, aucun « SAUTÉS ».

### Lot B — Fusion de `main` dans la branche

**Prérequis vérifiés par le superviseur** : lot A vérifié et son entrée de supervision poussée ; `git log -1 --oneline origin/main` noté (s'il a avancé depuis `93d5697`, simuler la fusion : `git merge-tree --write-tree --name-only origin/mca-313-setup origin/main` doit lister les mêmes neuf fichiers que le §9 ter.4 ; sinon, arrêt et question à l'utilisateur avant de lancer le lot).

**Prompt**

```text
Tu es Claude Sonnet 5.5, IA d'exécution d'MCA-313. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow.

Dossier : /Users/fire/code/projects/mca_test/mca, branche mca-313-setup. Tu ne lis et n'écris que là et dans /tmp ; jamais dans arm/mca ni arm/gitops-test-fast-*. Commence par : git status --short (vide attendu) puis git pull --ff-only.

À lire d'abord : AGENTS.md ; PROJECT_RULES.md §4 ; issues/present/0313/plan.md §9 ter.0 et §9 ter.4 en entier, chaque point. Le §9 ter l'emporte sur le §0.2.

Prérequis : git log origin/mca-313-setup montre « kiac_connait_le_cluster défini une seule fois ». Sinon : arrêt et question.

Accord de l'utilisateur : « J'autorise une seule fusion, git merge --no-ff --no-commit origin/main dans mca-313-setup, avec la résolution des conflits décrite au §9 ter.4, son contrôle complet, son commit et son push, et rien d'autre. »

Déjà intégré au plan :
- Les neuf fichiers en conflit sont ceux de la liste du §9 ter.4.
- AGENTS.md : partie main des deux blocs, puis (a) `bin/reset_mca.sh platform|all` parmi les interdits, puis (b) la ligne d'installation remise en tête de la ligne « Script 1 ». Aucun autre raccourci. Taille attendue : environ 13 660 octets, toujours moins de 15 000.
- La fusion apporte un nouveau .claude/settings.json : ensuite, certaines commandes (dont git merge --abort) affichent une demande d'accord à l'utilisateur. C'est normal ; s'il refuse, arrête-toi.
- Si un autre fichier entre en conflit, ou si un bloc ne ressemble pas au plan : git merge --abort, constat dans le fil, question.

Règles :
- Contrôle complet avec un journal à toi : L=$(mktemp /tmp/check.XXXXXX); bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran " "$L" ; la ligne des tests d'écran de la console doit être jouée, pas « SAUTÉS » ; commit de fusion seulement si EXIT=0 et « TOUS LES CONTRÔLES SONT VERTS ».
- Jamais --force, rebase, reset, stash. Aucun secret. Aucun cluster touché.
- Entrée du fil comme le demande le §9 ter.4 : tête de main fusionnée, chaque conflit et sa résolution, wc -c AGENTS.md, dernière ligne du contrôle complet.

Vérifiable à la fin : un commit de fusion poussé ; aucun marqueur de conflit dans les neuf fichiers ; python3 code/mca/tools/check_project_rules.py → « CONFORMES » ; AGENTS.md sous 15 000 octets ; contrôle complet vert.

Puis arrête-toi et rends le compte rendu (français, fichiers et raisons, vérifié ou non). Ne lance pas l'installation.
```

**Vérification du superviseur**

1. Commit de fusion : `git log --merges -1 --format='%h %p %s' origin/mca-313-setup`. Attendu : deux parents, la tête du lot A et la tête de `main` notée en prérequis ; le sujet du §9 ter.4.
2. Aucun marqueur de conflit : `git grep -nE '^(<<<<<<<|>>>>>>>)( |$)' -- . ':!legacy'`. Attendu : aucune ligne.
3. `AGENTS.md` :
   ```bash
   wc -c AGENTS.md
   grep -cF 'reset_mca.sh platform|all' AGENTS.md
   grep -cF 'Installation en une commande' AGENTS.md
   grep -cF 'Chaque agent travaille sur sa propre branche' AGENTS.md
   grep -cF 'Blocages automatiques' AGENTS.md
   ```
   Attendu : moins de 15 000 (environ 13 660) ; puis 1, 1, 1, 1.
4. Console :
   ```bash
   grep -nE '^(GESTES|TOUJOURS)' -A1 code/mca/console/plateforme.py
   grep -n '"remettre-a-zero"' code/mca/console/*.py code/mca/console/ui/*.py
   grep -cF '**Tickets** (MCA-319)' docs/manuals/commands/all-commands.md
   ```
   Attendu : `"tickets"` juste avant `"quitter"` dans `GESTES` et dans `TOUJOURS` ; aucune ligne ; 1.
5. MCA-149 :
   ```bash
   grep -n '^- \[' issues/present/0149/issue.md
   grep -n '^## ' issues/present/0149/comments.md
   grep -c 'MCA-337' issues/present/0149/comments.md
   ```
   Attendu : les cases de `main`, dont « `reset_mca.sh all` joué en réel par l'utilisateur » non cochée ; trois entrées (15:18, 21:35, puis celle de la fusion) ; au moins 1.
6. Réglages arrivés : `python3 -m json.tool .claude/settings.json > /dev/null && grep -c '"ask"' .claude/settings.json`. Attendu : 1.
7. Règles : `python3 code/mca/tools/check_project_rules.py`. Attendu : « CONFORMES ».
8. Contrôle complet rejoué (§1.4). Attendu : vert, aucun « SAUTÉS ».

### Lot C — Reprendre l'installation (preuve, première partie)

**Prérequis vérifiés par le superviseur** : lot B vérifié et son entrée poussée. Lecture seule : `kiac get clusters` liste `mca-cluster`, `mca-fast-1` et `mca-fast-2` ; `df -h /System/Volumes/Data` montre au moins 100 Go libres. Puis il dit à l'utilisateur : « ouvrez une session Claude Code avec Sonnet 5.5 dans `/Users/fire/code/projects/mca_test/mca`, collez le prompt du lot C, restez disponible pour le mot de passe du Mac et le jeton Woodpecker, et dites-moi « lot C fini » quand l'agent a rendu son compte rendu ».

**Prompt**

```text
Tu es Claude Sonnet 5.5, IA d'exécution d'MCA-313. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow.

Dossier : /Users/fire/code/projects/mca_test/mca, branche mca-313-setup. Commence par : git status --short (vide attendu) puis git pull --ff-only.

À lire d'abord : AGENTS.md ; issues/present/0313/plan.md §9 ter.0, §9 bis.6 (ses attendus) et §9 ter.5 ; skill cluster-health.

Prérequis : le commit de fusion du lot B est sur origin/mca-313-setup.

Accord de l'utilisateur : « J'autorise la reprise de l'installation du §9 ter.5 par toi-même, dans ce clone : bin/setup_mca.sh --check, puis CONFIRM_SETUP=1 bin/setup_mca.sh (jamais RECREATE_CLUSTER=1), bin/platform_mca.sh status, et bin/platform_mca.sh start s'il faut rallumer la plateforme. Fais le maximum tout seul ; ne me demande que le mot de passe du Mac et le jeton Woodpecker. »

Déroulé :
1. Lecture seule d'abord : kiac get clusters doit lister mca-cluster, mca-fast-1 et mca-fast-2. N'agis jamais sur les deux derniers ; vérifie qu'ils sont toujours listés après chaque geste. df -h /System/Volumes/Data : au moins 100 Go libres. Puis la skill cluster-health sur mca-cluster.
2. Si le cluster est arrêté, c'est à toi de le rallumer : bin/platform_mca.sh start. Si les adresses des VM ont changé, l'utilisateur lance dans son Terminal :
   cd /Users/fire/code/projects/mca_test/mca && bin/mca-init-day0-kiac_mca.sh --update-hosts
   Donne-lui cette commande exacte, attends qu'il dise « fait », puis reprends.
3. Suis le §9 ter.5 points 1 à 4. L'installation tourne en tâche de fond, journal /tmp/mca313-setup-4.log. Pas d'attente passive : relis le journal toutes les quelques minutes.
   - Si le Day-0 attend le mot de passe du Mac, préviens aussitôt l'utilisateur avec la commande --update-hosts ci-dessus.
   - Le jeton Woodpecker est un geste de l'utilisateur, dans son Terminal :
     cd /Users/fire/code/projects/mca_test/mca && bin/setup_mca.sh
     (répondre o, suivre les pages ouvertes, copier le jeton, Quick Start : N)
4. Relevés exigés : dernière ligne « ✔ MCA est installé, vérifié et en Pause » ; Verdict de .local/state/setup-report.txt, recopié dans le fil (il ne contient aucun secret) ; bin/platform_mca.sh status → EN PAUSE ; durées ; ce qui a été gardé ou refait.

Règles :
- Aucun secret lu ou affiché. Aucun jeton ni session créé à la place de l'utilisateur. Jamais sudo.
- Si l'installation s'arrête sur un défaut : constat dans le fil (commande → résultat), aucun correctif sans accord, question numérotée au format user-arbitration.
- Une entrée dans le fil (une ligne par paragraphe), puis un commit « MCA-313 : preuve, installation reprise, verdict … » poussé. C'est un commit de suivi seul : aucun contrôle de code.

Vérifiable à la fin : verdict VERT, status EN PAUSE, mca-fast-1 et -2 toujours listés, entrée du fil poussée.

Puis arrête-toi et rends le compte rendu. Ne désinstalle rien.
```

**Vérification du superviseur** (une fois l'agent arrêté et l'utilisateur ayant dit « lot C fini »)

1. Journal de l'installation :
   ```bash
   tail -3 /tmp/mca313-setup-4.log
   grep -A1 -E '^=== [1-8]/13' /tmp/mca313-setup-4.log | grep -cF 'déjà fait'
   ```
   Attendu : dernière ligne « ✔ MCA est installé, vérifié et en Pause » ; 8.
2. Compte rendu de l'installation : `grep -n 'Verdict' /Users/fire/code/projects/mca_test/mca/.local/state/setup-report.txt`. Attendu : « Verdict : VERT », comme dans la copie du fil.
3. État et services (lecture seule) :
   ```bash
   (cd /Users/fire/code/projects/mca_test/mca && bin/platform_mca.sh status)
   kiac get clusters
   grep -cE '(forgejo|woodpecker|sonarqube)\.local' /etc/hosts
   curl -s -o /dev/null -m 15 -w '%{http_code}\n' http://forgejo.local/api/healthz
   ```
   Attendu : EN PAUSE ; `mca-cluster`, `mca-fast-1`, `mca-fast-2` ; 3 ; 200.
4. Aucun code changé : `git diff --name-only <commit de fusion>..origin/mca-313-setup`. Attendu : seulement des fichiers de `issues/present/0313/`.
5. Fil : lire l'entrée du lot. Attendu : verdict, durées, gestes de l'utilisateur limités au mot de passe et au jeton, tout écart décrit.

### Lot D — Désinstaller puis réinstaller (preuve, seconde partie)

**Prérequis vérifiés par le superviseur** : lot C vérifié et son entrée poussée. Il prévient l'utilisateur, comme au lot C, en ajoutant : une demande d'accord s'affichera à l'écran avant chaque désinstallation, et l'agent lui demandera de sauvegarder lui-même la clé d'oMLX.

**Prompt**

```text
Tu es Claude Sonnet 5.5, IA d'exécution d'MCA-313. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow.

Dossier : /Users/fire/code/projects/mca_test/mca, branche mca-313-setup. Commence par : git status --short (vide attendu) puis git pull --ff-only.

À lire d'abord : AGENTS.md ; issues/present/0313/plan.md §9 ter.0 et §9 ter.6 ; skill cluster-health.

Prérequis : le lot C est fini (verdict VERT, status EN PAUSE, entrée du fil poussée).

Accord de l'utilisateur : « J'autorise par toi-même, dans ce clone : bin/teardown_mca.sh --check, puis CONFIRM_DESTROY=mca-cluster bin/teardown_mca.sh --purge-images, les vérifications du §9 ter.6, puis la réinstallation (CONFIRM_SETUP=1 bin/setup_mca.sh, jamais RECREATE_CLUSTER=1). Ne me demande que le mot de passe du Mac, le jeton Woodpecker et la sauvegarde de la clé d'oMLX. »

Points d'attention :
- bin/teardown_mca.sh, y compris --check, affiche une demande d'accord à l'utilisateur (règles de .claude/settings.json). Préviens-le juste avant de lancer chaque commande. S'il refuse, arrête-toi.
- Avant toute désinstallation, demande à l'utilisateur de lancer lui-même :
  cp -p ~/.omlx/api_key ~/.omlx/api_key.sauvegarde-mca313
  puis attends qu'il dise « fait ». Tu peux vérifier : test -s ~/.omlx/api_key.sauvegarde-mca313 && echo present. Ne lis, ne copie et n'affiche jamais ce fichier toi-même.
- Après la désinstallation, sans terminal : « Désinstallation terminée, SAUF /etc/hosts », code 1, c'est attendu. L'utilisateur lance alors :
  cd /Users/fire/code/projects/mca_test/mca && bin/mca-init-day0-kiac_mca.sh --update-hosts
- Fais toutes les vérifications du §9 ter.6 point 4 et recopie chaque commande → résultat dans le fil. Si mca-fast-1 ou mca-fast-2 a disparu : arrêt immédiat, préviens l'utilisateur.
- Réinstallation : journal /tmp/mca313-setup-5.log, relu toutes les quelques minutes. Gestes de l'utilisateur : --update-hosts pendant le Day-0 (préviens-le aussitôt), puis le jeton Woodpecker dans son Terminal :
  cd /Users/fire/code/projects/mca_test/mca && bin/setup_mca.sh
  (o, pages, jeton copié, Quick Start : N)
- Relevés : rien retéléchargé (ni modèle ni images, dis-le d'après le journal), verdict VERT, status EN PAUSE, durées.

Règles :
- Aucun secret. Aucun correctif sans accord : un défaut nouveau se décrit dans le fil et s'arbitre avec l'utilisateur.
- Entrée du fil et commit de suivi poussé (aucun contrôle de code pour un commit de suivi).

Vérifiable à la fin :
- journaux /tmp/mca313-teardown-check.log, /tmp/mca313-teardown-1.log et /tmp/mca313-setup-5.log relevés ;
- après la désinstallation : aucune ligne MCA dans /etc/hosts, plus de cluster ni de contexte mca, cache et téléchargements gardés, status « aucun cluster », --check « 1 à 8 prêtes, 9 à 13 à faire » ;
- après la réinstallation : VERT, EN PAUSE.

Puis arrête-toi et rends le compte rendu. Ne lance pas la désinstallation finale.
```

**Vérification du superviseur**

L'état intermédiaire (plateforme désinstallée) n'existe plus quand le superviseur vérifie : il se prouve par les journaux et par les relevés recopiés dans le fil.

1. Essai à blanc et désinstallation :
   ```bash
   grep -nF -e 'Serait enlevé :' -e 'Ce qui reste sur le Mac' /tmp/mca313-teardown-check.log
   tail -3 /tmp/mca313-teardown-1.log
   ```
   Attendu : les deux titres ; « ⚠ Désinstallation terminée, SAUF /etc/hosts : … » (sans terminal), sans autre échec.
2. Sauvegarde de la clé : `test -s ~/.omlx/api_key.sauvegarde-mca313 && echo present`. Attendu : `present`. Ne jamais lire ce fichier.
3. Vérifications après la désinstallation : lire l'entrée du fil. Attendu : les relevés du §9 ter.6 point 4, chacun commande → résultat, tous conformes (dont `mca-fast-1` et `-2` toujours listés).
4. Réinstallation sans retéléchargement :
   ```bash
   tail -3 /tmp/mca313-setup-5.log
   grep -A1 -E '^=== (5|8)/13' /tmp/mca313-setup-5.log
   ```
   Attendu : « ✔ MCA est installé, vérifié et en Pause » ; les étapes 5 (téléchargements) et 8 (cache d'images) suivies de « ✔ déjà fait ».
5. État final : les points 2 et 3 du lot C. Attendu : VERT, EN PAUSE, trois clusters, 3, 200.
6. Aucun code changé : comme au point 4 du lot C.

### Lot E — Désinstallation finale et clôture

**Prérequis vérifiés par le superviseur** : lot D vérifié et son entrée poussée ; `git log -1 --oneline origin/main` noté (pour vérifier ensuite que rien n'y a été fusionné). Il prévient l'utilisateur comme au lot D.

**Prompt**

```text
Tu es Claude Sonnet 5.5, IA d'exécution d'MCA-313. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow.

Dossier : /Users/fire/code/projects/mca_test/mca, branche mca-313-setup. Commence par : git status --short (vide attendu) puis git pull --ff-only.

À lire d'abord : AGENTS.md ; PROJECT_RULES.md §4 (cases, déplacements) ; issues/present/0313/plan.md §9 ter.7, §9 ter.8 et §10 ; issues/present/0313/issue.md.

Prérequis : le lot D est fini et poussé.

Accord de l'utilisateur : « J'autorise la désinstallation finale du §9 ter.7 (CONFIRM_DESTROY=mca-cluster bin/teardown_mca.sh --purge-images, puis ses vérifications) et la clôture d'MCA-313 du §10, y compris la case d'MCA-335 sur sa propre branche. Tu ne fusionnes rien dans main. »

Déroulé :
1. Désinstallation finale (§9 ter.7). La demande d'accord s'affiche à l'écran : préviens l'utilisateur. Ensuite, il lance :
   cd /Users/fire/code/projects/mca_test/mca && bin/mca-init-day0-kiac_mca.sh --update-hosts
   Fais les vérifications du §9 ter.6 point 4. Ne redemande pas la sauvegarde de la clé.
2. Dis à l'utilisateur : la plateforme de la preuve est enlevée ; la sauvegarde ~/.omlx/api_key.sauvegarde-mca313 existe ; la réinstallation depuis arm/mca (MCA-328) attend son feu vert et n'est pas ce lot.
3. Clôture (§10) :
   - Coche les cases d'issue.md une à une, chacune avec sa preuve dans le fil, d'après la table du §9 ter.8.
   - La case « bin/check_all.sh vert » se prouve par le contrôle complet de la fusion du lot B (dernier commit qui touche du code). Ne relance pas de contrôle de code pour des commits de suivi (AGENTS.md §3).
   - Une case sans preuve reste ouverte : dis-le et ne clos pas.
   - MCA-149 : rien à cocher.
   - MCA-335 : sur sa branche mca-335-reset-all-mca-149, comme le dit le §10 point 2. Son issue est dans issues/future/0335/. Puis reviens sur mca-313-setup.
4. Ne retire pas l'étiquette in progress et ne déplace pas l'issue : le superviseur le fait après avoir vérifié ton travail. Pousse tes commits ; contrôle des règles : python3 code/mca/tools/check_project_rules.py.
5. Ne fusionne pas mca-313-setup dans main : la fusion attend l'accord écrit de l'utilisateur.

Règles :
- Aucun secret. Jamais sudo. Aucun correctif sans accord.
- Si une case ne peut pas être prouvée, ou si la réalité contredit le plan : arrêt, constat, question numérotée au format user-arbitration.

Vérifiable à la fin :
- mca-cluster absent, mca-fast-1 et -2 présents ;
- toutes les cases cochées avec leur preuve (l'issue reste dans issues/present/0313, avec in progress) ;
- la case d'MCA-335 traitée sur sa branche ;
- toutes les branches poussées (git branch -vv : aucune en avance) ;
- aucune fusion dans main.

Puis rends le compte rendu final : ce qui est prouvé, ce qui ne l'est pas, les commits, et la commande de fusion à proposer à l'utilisateur, sans la lancer.
```

**Vérification du superviseur**

1. Plateforme enlevée :
   ```bash
   kiac get clusters
   grep -cE '(forgejo|woodpecker|sonarqube)\.local' /etc/hosts
   kubectl config get-contexts -o name | grep -c mca-cluster-context
   ```
   Attendu : plus d'`mca-cluster`, mais `mca-fast-1` et `mca-fast-2` ; 0 ; 0.
2. Ce qui doit rester :
   ```bash
   test -f /Users/fire/code/projects/mca_test/mca/.local/offline-images/versions.lock && echo present
   ls /Users/fire/code/projects/mca_test/mca/.local/downloads
   test -s ~/.omlx/api_key.sauvegarde-mca313 && echo present
   ```
   Attendu : `present` ; le `.dmg` d'oMLX et le modèle ; `present`.
3. Cases : `git show origin/mca-313-setup:issues/present/0313/issue.md | grep -c '^- \[ \]'`. Attendu : 0. Puis lire l'entrée de clôture du fil, ligne à ligne, contre la table du §9 ter.8 : chaque case cochée renvoie à sa preuve (commande → résultat, commit, ou entrée datée).
4. MCA-335 :
   ```bash
   git show origin/mca-335-reset-all-mca-149:issues/future/0335/issue.md | grep -n '^- \['
   git log -1 --format=%s origin/mca-335-reset-all-mca-149
   ```
   Attendu : la seconde case cochée (ou une raison écrite au fil si elle ne l'est pas) ; le commit du §10 point 2.
5. Rien fusionné dans `main` : `git log -1 --oneline origin/main` et `git branch -r --contains origin/mca-313-setup`. Attendu : la même tête qu'en prérequis ; `origin/main` absent de la liste.
6. Règles : `python3 code/mca/tools/check_project_rules.py`. Attendu : « CONFORMES ».

---

## 5. Fin de la supervision

1. Si les six contrôles du lot E sont vérifiés, entrée de supervision dans le fil (§3), encore dans `issues/present/0313/comments.md`, commit `MCA-313 : supervision du lot E, vérifié`, poussé.
2. Puis, depuis le clone du superviseur, les deux gestes de suivi de `plan.md` §10 points 3 et 4 (`PROJECT_RULES.md` §4.1) : retirer `in progress` de l'en-tête d'`issue.md` (commit `MCA-313 : étiquette in progress retirée`), puis `git mv issues/present/0313 issues/past/0313` dans un commit qui ne fait que déplacer (`MCA-313 : issue déplacée de present/ à past/`) ; contrôle des règles (« CONFORMES ») avant chaque commit ; push. Vérifier : `git show -M --name-status --format= HEAD` → uniquement des lignes `R100`. Plus rien ne s'écrit ensuite dans `issues/past/0313/` (une issue de `past/` ne se réécrit pas).
3. Si un contrôle du lot E échoue : ne pas déplacer l'issue ; entrée « écart constaté », question à l'utilisateur.
4. Compte rendu à l'utilisateur : ce qui est prouvé, lot par lot ; ce qui ne l'est pas ; les commits ; et la commande de fusion à lui proposer, **sans la lancer** (règle absolue : aucune fusion sans son accord) :
   ```bash
   cd /Users/fire/code/projects/arm/mca && git fetch origin && git switch main && git pull --ff-only && git merge --no-ff origin/mca-313-setup
   ```
   (`git merge` demande d'ailleurs son accord à l'écran, `.claude/settings.json`.)
5. `rm -rf /tmp/mca313-supervision`.
