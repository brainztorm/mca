# Superviser MCA-351 : confier chaque lot, puis vérifier le travail rendu

Ce document permet à un agent de supervision de faire exécuter `plan.md` en deux lots, et de vérifier lui-même chaque lot avant le
suivant. Il contient le prompt de chaque lot et les contrôles que le superviseur rejoue sans croire le compte rendu.

Le quoi-faire est dans `plan.md` ; ce document n'en recopie rien : il dit qui fait quoi, dans quel ordre, et comment on sait qu'un lot
est bien fait. Comme le plan, il n'est pas un feu vert (`AGENTS.md`, règles n° 1 à 3).

---

## 1. Avant de commencer

### 1.1 Ce qu'il faut pour superviser

- **L'accord de l'utilisateur pour réaliser MCA-351** (l'issue passe de `future/` à `present/`, accord cité mot pour mot dans le fil,
  `PROJECT_RULES.md` §4.1) **et son accord explicite pour orchestrer**, dans le message qui lance le superviseur (`AGENTS.md`, règle
  n° 2). Sans eux, le superviseur ne confie rien : il s'arrête et le dit. Quand l'utilisateur confie lui-même les lots (§2, choix du
  02/11), il n'y a pas d'orchestration : le superviseur prépare, vérifie et donne le prompt suivant.
- **Les outils `Agent` et `Workflow` demandent l'accord de l'utilisateur à l'écran** (`.claude/settings.json`) : le prévenir avant
  chaque lancement.
- **L'accord propre à chaque lot** est écrit dans son prompt (§4) ; c'est l'utilisateur qui le donne en approuvant le lancement. Le
  superviseur ne l'élargit jamais.

### 1.2 Message de lancement du superviseur (à donner par l'utilisateur à Opus)

```text
Tu es le superviseur d'MCA-351 (la console ne propose pas Démarrer quand la plateforme est arrêtée). J'autorise l'orchestration pour cette tâche : tu confies le lot A de supervision.md à un agent Sonnet 5.5 (sous-agent, au premier plan) et tu le vérifies ; puis tu me donnes le prompt du lot B, que je lance moi-même dans une session Sonnet 5.5, et tu le vérifies. Lis d'abord AGENTS.md, PROJECT_RULES.md §4, puis plan.md et supervision.md d'MCA-351, sur la branche mca-351-console-demarrer.
```

### 1.3 Ce que le superviseur fait et ne fait pas

- **Fait** : les gestes de suivi d'avant le lot A (§1.5) ; préparer le clone de l'agent d'exécution (§1.4) ; confier le lot A ;
  le vérifier (§4) ; écrire une entrée de supervision dans le fil (§3) ; donner le prompt du lot B à l'utilisateur ; vérifier le lot
  B ; les gestes de clôture (§5) ; rendre compte.
- **Ne fait pas** : écrire du code, corriger un test, résoudre un conflit, fusionner, toucher au cluster autrement qu'en lecture (le
  lot B arrête et rallume la plateforme : c'est l'agent du lot et l'utilisateur), lire un secret. Il ne travaille jamais dans
  `/tmp/mca351-execution` pendant qu'un agent y travaille (MCA-324).
- **Ne croit pas un compte rendu** : chaque affirmation se vérifie par une commande du §4 ; un test non exécuté n'est pas un test
  réussi.

### 1.4 Les dossiers

- **Superviseur** : son clone jetable `/tmp/mca351-supervision`, d'où il rejoue les contrôles et écrit ses entrées du fil.
- **Agent d'exécution** (lots A et B, l'un après l'autre) : le clone jetable `/tmp/mca351-execution`, préparé par le superviseur
  avant le lot A. Jamais `/Users/fire/code/projects/arm/mca`, ni le dossier d'MCA-310 (`arm/3/mca`), ni `mca_test`.

Recette, la même pour les deux clones (ici celui de l'exécution) :

```bash
rm -rf /tmp/mca351-execution
git clone -q forgejostudio:fire/mca.git /tmp/mca351-execution
cd /tmp/mca351-execution && git switch -q mca-351-console-demarrer && git log -1 --oneline
mkdir -p .local && ln -sfn /Users/fire/code/projects/arm/mca/.local/venv-console .local/venv-console
```

Le lien vers l'environnement de la console sert au contrôle complet (sans lui, « tests d'écran SAUTÉS ») et à ouvrir la console au
lot B. Un clone neuf n'a pas besoin d'autre chose : sans cache d'images, le contrôle des archives dit « non vérifiable », ce n'est
pas un échec (`code/tests/test_download_script_helpers.sh`).

Contrôle complet dans un clone :

```bash
L=$(mktemp /tmp/check.XXXXXX); bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran |SAUT" "$L"
```

Attendu : `EXIT=0`, « TOUS LES CONTRÔLES SONT VERTS », deux lignes `Ran N tests` suivies de `OK`, aucune ligne « SAUTÉS ».

Avant chaque vérification : `cd /tmp/mca351-supervision && git fetch -q origin && git pull -q --ff-only`.

### 1.5 Gestes de suivi avant le lot A (superviseur)

Chacun dans son commit, poussé aussitôt, contrôle des règles `python3 code/mca/tools/check_project_rules.py` → « CONFORMES »
(documents seuls : aucun contrôle de code, `AGENTS.md` §3) :

1. l'accord de l'utilisateur cité mot pour mot dans le fil, étiquette `question` retirée :
   `MCA-351 : accord de l'utilisateur, étiquette question retirée` ;
2. le dossier de l'issue déplacé de `future/` à `present/`, et rien d'autre dans ce commit (`git mv`) :
   `MCA-351 : issue déplacée de future/ à present/` ;
3. l'étiquette `in progress` : `MCA-351 : étiquette in progress`.

Puis noter la tête de la branche, **A0** : `git rev-parse --short origin/mca-351-console-demarrer`.

---

## 2. Comment confier un lot

| Lot | Objet (`plan.md`) | Gestes de l'utilisateur | Durée indicative | Façon de confier |
|---|---|---|---|---|
| A | §2.1 à §2.4 : tests, code, documents, contrôle complet | aucun | 45 à 90 min | **session Sonnet ouverte par l'utilisateur** dans `/tmp/mca351-execution` (choix du 02/11) ; sinon sous-agent (`Agent`, modèle `sonnet`, au premier plan) |
| B | §2.5 : essai réel sur le cluster de test | accord à l'écran ; console : regarder l'accueil, lancer Démarrer ; mot de passe du Mac | 20 à 40 min | **session Sonnet ouverte par l'utilisateur** dans `/tmp/mca351-execution` |

- **Choix de l'utilisateur (02/11)** : il donne lui-même chaque prompt à une session Sonnet qu'il ouvre dans `/tmp/mca351-execution`,
  lot A compris. Le superviseur est la session Opus de `/Users/fire/code/projects/arm/mca` : il prépare le clone (§1.4), vérifie
  chaque lot (§4) quand l'utilisateur lui dit « lot fini », puis donne le prompt suivant. Aucune orchestration.
- **Pourquoi deux façons** : un sous-agent ne parle pas à l'utilisateur et ne peut pas attendre son « fait ». Le lot B demande ses
  gestes : l'utilisateur ouvre lui-même la session (`cd /tmp/mca351-execution && claude --model sonnet`) et y colle le prompt ; le
  superviseur attend qu'il dise « lot fini », puis vérifie.
- **Un lot à la fois**, A puis B. Jamais deux agents en même temps dans `/tmp/mca351-execution`. Jamais de lot lancé en arrière-plan
  avant de rendre la main à l'utilisateur.
- **Le prompt se donne tel quel** (§4). S'il faut le corriger (fait nouveau), le superviseur le dit à l'utilisateur et attend son
  accord.
- **Si un lot échoue à la vérification** : le superviseur ne passe pas au suivant, écrit le constat dans le fil (§3) et pose la
  question à l'utilisateur au format de la skill `user-arbitration` (questions numérotées). Relancer le lot, ou un correctif, demande
  l'accord de l'utilisateur.

---

## 3. Entrée de supervision dans le fil, après chaque lot vérifié

Depuis le clone du superviseur, une entrée à la fin de `comments.md` :

- titre : `## AAAA-MM-JJ HH:MM — Claude (Opus 5.5, supervision)` ;
- un paragraphe = une ligne ; chaque contrôle du §4 : commande → résultat (sans secret) ; « vérifié » ou l'écart constaté ;
- contrôle des règles → « CONFORMES » ;
- commit `MCA-351 : supervision du lot X, vérifié` (ou `…, écart constaté`), poussé aussitôt. C'est un commit de suivi : aucun
  contrôle de code pour lui.

Chaque prompt commence par `git pull --ff-only` : l'agent suivant récupère ainsi l'entrée du superviseur.

---

## 4. Les lots : prompt à confier, puis vérification du superviseur

### Lot A — tests, code et documents

**Prérequis vérifiés par le superviseur** : gestes du §1.5 faits et poussés ; `git log -1 --oneline origin/mca-351-console-demarrer`
= A0 ; `/tmp/mca351-execution` préparé (§1.4) et à jour sur A0 ; aucune entrée du fil qui signale un blocage.

**Prompt**

```text
Tu es Claude Sonnet 5.5, IA d'exécution d'MCA-351 (la console ne propose pas Démarrer quand la plateforme est arrêtée). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow.

Dossier : /tmp/mca351-execution, branche mca-351-console-demarrer. Tu ne lis et n'écris que dans ce dossier et dans /tmp ; jamais dans /Users/fire/code/projects/arm/mca, ni dans arm/3/mca, ni dans mca_test. Seule exception : l'environnement de la console, relié par .local/venv-console, dont se servent les tests. Commence par : cd /tmp/mca351-execution && git status --short (vide attendu) puis git pull --ff-only, puis git rev-parse HEAD : note cette valeur, BASE. Chaque commande Bash est un nouveau shell : dans les commandes suivantes, remplace $BASE par la valeur notée.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md ; issues/present/0351/plan.md (§1 à §2.4, §3 et §4) ; issues/present/0351/design.md §2.

Accord de l'utilisateur : « J'autorise l'exécution du lot A du plan d'MCA-351 (relevé d'état : machines virtuelles d'abord, un seul essai de l'API ; tests et documents), et rien d'autre. »

Ce que tu fais, dans l'ordre :
1. Les tests d'abord (plan.md §2.1, points 1 et 2), dans code/tests/test_plateforme.sh : l'entrée "get --raw /readyz" du faux kubectl, AVANT son entrée "get --raw "* ; l'attente simulée par le fichier $F/api-lente dans down() ; les cas A, B et C.
2. La preuve que les cas A, B et C échouent avec l'ancien script (plan.md §2.1, point 3) :
   rm -rf /tmp/mca351-ancien && mkdir /tmp/mca351-ancien && git archive "$BASE" | tar -x -C /tmp/mca351-ancien && cp code/tests/test_plateforme.sh /tmp/mca351-ancien/code/tests/ && bash /tmp/mca351-ancien/code/tests/test_plateforme.sh > /tmp/mca351-ancien.log 2>&1; echo "EXIT=$?"; grep '^  KO' /tmp/mca351-ancien.log; tail -1 /tmp/mca351-ancien.log
   Attendu : EXIT=1 ; des lignes KO pour les cas A, B et C, et pour eux seuls ; « ÉCHEC » à la fin.
3. Le code (plan.md §2.2) : api_repond dans bin/mca-init-day0-kiac_mca.sh ; etat_releve et etat_travail dans bin/platform_mca.sh. Rien d'autre.
4. bash code/tests/test_plateforme.sh | tail -1 → « TOUS LES TESTS DE platform_mca.sh RÉUSSISSENT ». Pendant le travail : bin/check_all.sh --cible (il ne vaut jamais pour un commit).
5. Les documents (plan.md §2.3) : docs/manuals/commands/all-commands.md, rubrique status ; puis la skill doc-check pour le reste.
6. Juste avant le commit, le contrôle complet :
   L=$(mktemp /tmp/check.XXXXXX); bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran |SAUT" "$L"
   Attendu : EXIT=0, « TOUS LES CONTRÔLES SONT VERTS », deux lignes Ran N tests suivies de OK, aucune ligne « SAUTÉS ».
7. Un commit, poussé aussitôt : « MCA-351 : relevé d'état, machines d'abord, un seul essai de l'API » (65 caractères). Fichiers : code/tests/test_plateforme.sh, bin/platform_mca.sh, bin/mca-init-day0-kiac_mca.sh, docs/manuals/commands/all-commands.md, et ceux que doc-check a trouvés.
8. Une entrée à la fin de issues/present/0351/comments.md, titre « ## AAAA-MM-JJ HH:MM — Claude (Sonnet 5.5, exécution) », un paragraphe par ligne : BASE, les lignes KO de l'ancien script, le verdict du test, la dernière ligne du contrôle complet, le commit, chaque fichier modifié et pourquoi. Puis python3 code/mca/tools/check_project_rules.py → « CONFORMES ». Commit « MCA-351 : lot A, preuves dans le fil », poussé aussitôt.

Règles :
- Jamais de fusion, de stash, de reset --hard, de push --force, de réécriture d'historique.
- Ne touche pas au cluster : aucun vrai kubectl, kiac ni container (seulement les faux des tests). Ne lis aucun secret.
- Ne modifie ni la console (code/mca/console/), ni son délai de 20 s, ni les textes affichés, ni Démarrer.
- Si la réalité contredit le plan : arrête-toi, écris le constat dans le fil, et pose la question au format de la skill user-arbitration (numérotée 1, 2, 3). Pas de correctif improvisé.

Vérifiable à la fin : deux commits poussés sur origin/mca-351-console-demarrer ; test_plateforme.sh vert ; contrôle complet vert ; les KO des cas A, B et C sur l'ancien script, notés dans le fil.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot B.
```

**Vérification du superviseur** (dans `/tmp/mca351-supervision`, à jour ; remplacer A0 par sa valeur)

1. `git log --oneline A0..origin/mca-351-console-demarrer` → exactement deux commits : « MCA-351 : relevé d'état, machines
   d'abord, un seul essai de l'API » puis « MCA-351 : lot A, preuves dans le fil ».
2. `git diff --stat A0..HEAD` → `bin/mca-init-day0-kiac_mca.sh`, `bin/platform_mca.sh`, `code/tests/test_plateforme.sh`,
   `docs/manuals/commands/all-commands.md`, le `comments.md` de l'issue ; tout autre fichier est justifié dans le fil (doc-check).
3. `git diff A0..HEAD -- code/mca/console/` → vide.
4. `grep -n '^api_repond()' bin/mca-init-day0-kiac_mca.sh` → une ligne avec `--request-timeout=5s get --raw /readyz`.
5. `grep -c 'kc get nodes >/dev/null' bin/platform_mca.sh` → `0` ;
   `grep -n 'VMS="$(vms_en_marche)"\|api_repond' bin/platform_mca.sh` → `VMS` lue dans `etat_releve`, `api_repond` dans
   `etat_releve` et `etat_travail` (et, comme avant, dans Arrêter).
6. `grep -n '"get --raw /readyz")\|"get --raw "\*)' code/tests/test_plateforme.sh` → la ligne de `/readyz` vient avant la ligne
   générale.
7. Preuve rejouée sur l'ancien script :
   ```bash
   rm -rf /tmp/mca351-ancien-sup && mkdir /tmp/mca351-ancien-sup && git archive A0 | tar -x -C /tmp/mca351-ancien-sup && cp code/tests/test_plateforme.sh /tmp/mca351-ancien-sup/code/tests/ && bash /tmp/mca351-ancien-sup/code/tests/test_plateforme.sh > /tmp/mca351-ancien-sup.log 2>&1; echo "EXIT=$?"; grep '^  KO' /tmp/mca351-ancien-sup.log; tail -1 /tmp/mca351-ancien-sup.log
   ```
   → `EXIT=1`, des lignes KO pour les cas A, B et C et pour eux seuls, `ÉCHEC` à la fin.
8. `bash code/tests/test_plateforme.sh | tail -1` → « TOUS LES TESTS DE platform_mca.sh RÉUSSISSENT ».
9. Contrôle complet (§1.4) → `EXIT=0`, « TOUS LES CONTRÔLES SONT VERTS », deux `Ran N tests` suivis de `OK`, aucun « SAUTÉS ».
10. `git diff A0..HEAD -- bin/platform_mca.sh bin/mca-init-day0-kiac_mca.sh` lu en entier : conforme à `plan.md` §2.2, rien
    d'autre.
11. `python3 code/mca/tools/check_project_rules.py | tail -1` → « CONFORMES » ; l'entrée du lot A est dans le fil.

### Lot B — essai réel sur le cluster de test

**Prérequis vérifiés par le superviseur** : lot A vérifié et son entrée poussée ; bloc « santé du cluster » vert (skill
`cluster-health`) ; `bin/platform_mca.sh status` → « EN PAUSE » ; l'utilisateur disponible une demi-heure (console, mot de
passe du Mac).

**Prompt** (l'utilisateur ouvre la session : `cd /tmp/mca351-execution && claude --model sonnet`, puis colle ce texte)

```text
Tu es Claude Sonnet 5.5, IA d'exécution d'MCA-351 (la console ne propose pas Démarrer quand la plateforme est arrêtée). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow.

Dossier : /tmp/mca351-execution, branche mca-351-console-demarrer. Tu ne lis et n'écris que dans ce dossier et dans /tmp ; seule exception : l'environnement de la console, relié par .local/venv-console. Commence par : git status --short (vide attendu) puis git pull --ff-only.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/skills/cluster-health/SKILL.md ; issues/present/0351/plan.md §2.5.

Accord de l'utilisateur : « J'autorise l'exécution du lot B du plan d'MCA-351 (essai réel sur le cluster de test : Arrêter la plateforme, relevés, Démarrer depuis la console, retour en Pause), et rien d'autre. »

Ce que tu fais, dans l'ordre :
1. Le bloc « santé du cluster » de la skill cluster-health, et bin/platform_mca.sh status → « EN PAUSE » attendu. Sinon : arrête-toi et dis-le.
2. Relevé, plateforme en marche : time bin/platform_mca.sh status --json → "etat":"pause", "source":"cluster", moins de 3 s.
3. Arrêter : time CONFIRM_PLATEFORME=1 bin/platform_mca.sh stop ; puis kiac get clusters → « mca-cluster » et « 0/2 stopped ».
4. Relevés, plateforme arrêtée, chacun avec time :
   a. bin/platform_mca.sh status --json → "etat":"arretee", "source":"mac", moins de 3 s ;
   b. rm -f /tmp/mca351-sans-fichier.json ; MCA_ETAT_FICHIER=/tmp/mca351-sans-fichier.json bin/platform_mca.sh status --json → "etat":"coupure", "dernier_etat":null, moins de 3 s ;
   c. MCA_ETAT_FICHIER=/tmp/mca351-sans-fichier.json python3 -c 'import sys; sys.path.insert(0, "code/mca/console"); import plateforme; e = plateforme.relever("."); print(e.get("etat"), "demarrer" in plateforme.gestes_actifs(e)); print(plateforme.texte_ligne_etat(e))' → « coupure True », puis une ligne qui commence par « MCA — plateforme : arrêtée ».
5. Donne à l'utilisateur ce geste, mot pour mot, et attends qu'il réponde « fait » avec ce qu'il a vu :
   « Dans un Terminal : cd /tmp/mca351-execution && MCA_ETAT_FICHIER=/tmp/mca351-sans-fichier.json bin/console_mca.sh — à l'accueil, notez la ligne d'état et vérifiez que « Démarrer » est actif ; choisissez Démarrer et confirmez ; tapez le mot de passe du Mac s'il est demandé ; attendez « GO : la plateforme est démarrée (pause) », puis Échap et quittez la console. »
6. Après son « fait » : bin/platform_mca.sh status → « EN PAUSE » ; bloc « santé du cluster » vert ; dans le dossier le plus récent /tmp/mca-console/*-commande-plateforme-demarrer, relève dans sortie.log la ligne « GO : … » et la ligne « Plateforme démarrée en … ». Puis rm -f /tmp/mca351-sans-fichier.json.
7. Une entrée à la fin de issues/present/0351/comments.md, titre « ## AAAA-MM-JJ HH:MM — Claude (Sonnet 5.5, exécution) », un paragraphe par ligne : chaque relevé (commande → résultat, durée), ce qu'a vu l'utilisateur, l'arrêt puis le redémarrage (modification temporaire du cluster annulée, MCA-91). Puis python3 code/mca/tools/check_project_rules.py → « CONFORMES ». Commit « MCA-351 : lot B, essai réel noté dans le fil », poussé aussitôt.

Règles :
- Sur le cluster, seuls les gestes de cette liste. Jamais RECREATE_CLUSTER, --destroy, teardown, reset platform ou all, suppression de PVC, kiac delete.
- Si un relevé ne donne pas le résultat attendu, ou si la plateforme ne repart pas : arrête-toi, écris le constat dans le fil, rallume la plateforme (bin/platform_mca.sh start : c'est à toi de le faire, AGENTS.md §2 ; seul le mot de passe du Mac revient à l'utilisateur), et pose la question au format de la skill user-arbitration (numérotée 1, 2, 3). Pas de correctif de code.
- Aucun secret lu ni affiché.

Vérifiable à la fin : un commit poussé (l'entrée du fil) ; plateforme EN PAUSE ; /tmp/mca351-sans-fichier.json absent.

Puis arrête-toi et rends un compte rendu en français : ce qui a été relevé, ce qu'a vu l'utilisateur, ce qui a été vérifié ou non.
```

**Vérification du superviseur** (dans `/tmp/mca351-supervision`, à jour)

1. `git log --oneline -1 origin/mca-351-console-demarrer` → « MCA-351 : lot B, essai réel noté dans le fil » ; l'entrée du fil
   donne les trois relevés de la plateforme arrêtée en moins de 3 s chacun, ce qu'a vu l'utilisateur et la ligne GO.
2. `bin/platform_mca.sh status` → « EN PAUSE … ».
3. Bloc « santé du cluster » (skill `cluster-health`) → deux nœuds `Ready`, aucun pod en défaut, applications `Synced Healthy`,
   Forgejo `200`.
4. `D=$(ls -td /tmp/mca-console/*-commande-plateforme-demarrer | head -1); echo "$D"; grep -E "GO :|Plateforme démarrée en" "$D/sortie.log"`
   → un dossier daté du lot B, « GO : la plateforme est démarrée (pause). » et sa durée.
5. `test -e /tmp/mca351-sans-fichier.json && echo present || echo absent` → `absent`.
6. `python3 code/mca/tools/check_project_rules.py | tail -1` → « CONFORMES ».

---

## 5. Fin

1. Dernière vérification : contrôle complet sur la tête de la branche, dans `/tmp/mca351-supervision` (§1.4) → vert.
2. Cases d'« Attendu » cochées une à une, chacune avec la preuve du fil qui la justifie : commit
   `MCA-351 : cases d'Attendu cochées, preuves dans le fil`.
3. Étiquette `in progress` retirée : `MCA-351 : étiquette in progress retirée`.
4. Dossier de l'issue déplacé de `present/` à `past/`, et rien d'autre dans ce commit : `MCA-351 : déplacée dans past/ (terminée)`.
   Contrôle des règles → « CONFORMES » après chacun de ces commits, tous poussés aussitôt.
5. Compte rendu à l'utilisateur : commits, vérifications faites et non faites, état de la plateforme (EN PAUSE).
6. Fusion **proposée, jamais lancée** sans l'accord explicite de l'utilisateur :
   ```bash
   cd /Users/fire/code/projects/arm/mca && git switch main && git pull --ff-only && git merge --no-ff mca-351-console-demarrer -m "MCA-351 : fusion de mca-351-console-demarrer dans main" && git push
   ```
   La branche n'est supprimée qu'ensuite, sur son accord. La console lancée depuis le dossier d'MCA-310 n'aura la correction qu'après
   le report de `main` dans `mca-310-spec`, travail d'MCA-310, sur son accord.
7. Ménage : `rm -rf /tmp/mca351-execution /tmp/mca351-supervision /tmp/mca351-ancien /tmp/mca351-ancien-sup` (le lien vers
   l'environnement de la console part avec le clone ; sa cible n'est pas touchée).
