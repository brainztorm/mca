# Supervision d'MCA-375 : confier l'exécution du conseil de mise à jour des images, puis la vérifier

Ce document dit qui fait quoi, dans quel ordre et comment on vérifie, pour les deux lots de `plan.md` ; il contient le prompt de chaque lot et les contrôles que le superviseur rejoue sans croire le compte rendu. Le plan dit quoi faire : ce document n'en recopie rien, il y renvoie. Ni l'un ni l'autre n'est un feu vert.

GitHub (`https://github.com/brainztorm/mca.git`, distant `origin`) reçoit le suivi sur `main` et le code sur `mca-375-conseil-images`. Forgejo (`forgejostudio:fire/mca.git`, distant `forgejo-legacy`) conserve la livraison historique en lecture seule.

## 1. Avant de commencer

### 1.1 Ce qu'il faut

- **L'accord explicite de l'utilisateur, lot par lot.** Celui du lot A (passage de l'issue dans `present/` et exécution) est écrit dans le prompt du lot A (§4.2) : c'est l'utilisateur qui le donne, en lançant ce prompt. Celui du lot B (bascule temporaire de son dossier d'atelier) est écrit dans le message de lancement du superviseur (§1.2). Personne ne les élargit.
- **Deux rôles, deux sessions.** L'exécution (le modèle que choisit l'utilisateur, quel que soit son fournisseur) fait le lot A. La planification et la supervision vérifient le lot A, puis font le lot B.
- **Aucune orchestration n'est nécessaire** dans la façon recommandée : l'utilisateur ouvre lui-même la session d'exécution et y colle le prompt du lot A, puis lance le superviseur. Si l'utilisateur préfère que le superviseur confie lui-même le lot A à un sous-agent, il doit le demander explicitement dans son message (`AGENTS.md`, règle n° 2), et l'outil `Agent` lui demandera son accord à l'écran (`.claude/settings.json`).
- **La machine** : MacStudio1, pour les deux lots (la preuve P3 demande le cache d'images conforme de son dossier d'atelier).

### 1.2 Message de lancement du superviseur

À donner par l'utilisateur, une fois le lot A rendu par l'agent d'exécution :

```text
Tu es le superviseur d'MCA-375 (indiquer en fin de tests la commande de mise à jour des images locales). Le lot A a été exécuté par un autre agent, dans des clones sous /tmp. Lis d'abord AGENTS.md et PROJECT_RULES.md §4, puis, dans le dossier de l'issue 0375 : specification.md, design.md, plan.md et supervision.md, en entier. Vérifie le lot A par les commandes de supervision.md §4.3, sans croire le compte rendu, et écris ton constat au fil. S'il est entièrement conforme, fais le lot B (plan.md §13) : j'autorise, pour ce lot, la bascule temporaire de mon dossier d'atelier /Users/fire/code/projects/arm/mca sur le commit livré de la branche mca-375-conseil-images, sans fusion, un contrôle complet bin/check_all.sh avec un fichier d'état jetable, puis le retour exact sur main ; ensuite les cases d'Attendu cochées et le fil mis à jour sur main. Tu ne codes rien, tu ne corriges rien, tu ne fusionnes rien, tu ne modifies pas le cache d'images ; à chaque écart, tu t'arrêtes et tu me poses la question. Aucun sous-agent.
```

### 1.3 Ce que le superviseur fait et ne fait pas

- **Fait** : vérifier les prérequis d'un lot ; rejouer chaque commande de « Vérification du superviseur » ; écrire une entrée de supervision au fil (§3) ; faire le lot B ; cocher les cases prouvées ; rendre compte ; proposer la fusion sans la lancer.
- **Ne fait pas** : écrire ou corriger du code, un test ou un document de référence ; fusionner ; installer ; lire un secret ; modifier un cache d'images ; travailler dans un dossier de l'agent d'exécution (`/tmp/mca-375`, `/tmp/mca-375-suivi`, `/tmp/mca-375-preuve`, MCA-324).
- **Ne croit pas un compte rendu** : chaque affirmation se vérifie par une commande du §4.3 ; un test non exécuté n'est pas un test réussi.

### 1.4 Le dossier du superviseur

Son propre clone jetable, jamais ceux de l'agent d'exécution. Le fichier d'environnement se charge en tête de chaque bloc de commandes (certains outils ne gardent pas l'environnement d'une commande à l'autre).

```bash
mkdir -p /tmp/mca375-sup-journaux
cat > /tmp/mca375-sup-env.sh <<'EOF'
export PATH=/opt/homebrew/bin:$PATH
export PYTHONDONTWRITEBYTECODE=1
unset MCA_TEST_CONTROLLER_IMAGE MCA_VENV_CONSOLE MCA_CHECK_PROCESSUS MCA_CHECK_CACHE_REFUSE MCA_ETAT_FICHIER
EOF
. /tmp/mca375-sup-env.sh
test ! -e /tmp/mca375-supervision || echo "STOP : /tmp/mca375-supervision existe déjà"
git clone -q https://github.com/brainztorm/mca.git /tmp/mca375-supervision && cd /tmp/mca375-supervision
git switch -q mca-375-conseil-images && git log -1 --format='%H %s'
```

Attendu, le SHA de tête de la branche publiée sur GitHub et le sujet du correctif. Le point 1 du §4.3 identifie les deux commits.

## 2. Comment confier un lot

| Lot | Objet | Gestes de l'utilisateur | Durée indicative | Façon de confier |
|---|---|---|---|---|
| A | `plan.md` §0 à §12 : ouverture du ticket, tests, code, documents, preuves P1 et P2 | aucun pendant le lot | 1 h | une session d'exécution ouverte par l'utilisateur, qui y colle le prompt du §4.2 (recommandé) ; ou un sous-agent, si l'utilisateur a demandé l'orchestration |
| B | `plan.md` §13 : contrôle complet dans le dossier d'atelier, preuve P3, cases cochées | aucun pendant le lot | 30 min | le superviseur seul, dans la session lancée par le message du §1.2 |

- **Un lot à la fois**, A puis B. Le lot B ne commence que si chaque point du §4.3 est conforme.
- **Le prompt se donne tel quel.** S'il faut le corriger (fait nouveau), on le dit à l'utilisateur et on attend son accord.
- **Si un lot échoue à la vérification** : on ne passe pas au suivant, on écrit le constat au fil (§3) et on pose la question à l'utilisateur au format de la skill `user-arbitration` (questions numérotées, compréhensibles sans ce document). Relancer le lot, ou un correctif, demande son accord.
- **Jamais de lot lancé en arrière-plan avant de rendre la main** à l'utilisateur.

## 3. L'entrée de supervision dans le fil

Après chaque lot vérifié, ajouter une entrée à la fin du `comments.md` de l'issue sur `main` de GitHub, depuis son propre clone à jour :

- titre : `## AAAA-MM-JJ HH:MM — <nom> (<modèle>, supervision)` ;
- le banc : machine (`scutil --get LocalHostName`), dossier, commit du code vérifié ;
- chaque contrôle du §4.3 ou du §5.3 en « commande → résultat », et le verdict : conforme, ou l'écart ;
- un paragraphe = une seule ligne ; aucun chemin `issues/…` suivi d'un numéro, aucun `#` suivi d'un numéro, aucun `@` suivi d'un nom, aucun secret ; jamais la lettre T ou la lettre D collée à deux chiffres (ancienne référence, refusée par le contrôle des règles : les tests se citent T1 à T9 et « T7 bis ») ;
- avant le commit : `python3 code/mca/tools/check_project_rules.py | grep -q CONFORMES && git diff --check` ;
- un commit `MCA-375 : supervision du lot A` (ou `du lot B`), poussé aussitôt ; puis `git status --short` et `git log @{u}..` vides.

## 4. Lot A — l'exécution

Les §4.1 et §4.2 conservent les prérequis et le prompt de l’exécution initiale sur Forgejo. Pour une reprise, vérifier les références GitHub et consulter le fil avant de reprendre au premier élément manquant.

### 4.1 Prérequis, vérifiés avant de donner le prompt

- L'utilisateur a dit explicitement de lancer l'exécution d'MCA-375 (le prompt ci-dessous contient sa phrase d'accord : il ne se donne pas sans lui).
- `git ls-remote --heads forgejostudio:fire/mca.git 'mca-375*'` ne montre aucune branche (sinon : une exécution a déjà commencé, lire le fil avant tout).
- L'issue est dans `future/` avec l'étiquette `question`, `plan.md` et `supervision.md` sont sur `main`.
- Aucun dossier `/tmp/mca-375`, `/tmp/mca-375-suivi` ni `/tmp/mca-375-preuve` n'existe sur MacStudio1.
- **La session d'exécution est ouverte sur MacStudio1 avec les pleins accès** (réseau local, écriture dans `/tmp`, lancement de processus), pas dans un bac à sable : la forge `forgejostudio` est `localhost:2222` par SSH. Incident du 18/11/2026 : une session bridée a échoué dès le clone (`Could not resolve hostname localhost: -65563`), alors que la même commande réussit hors du bac à sable. Le prompt fait maintenant tester l'accès en premier et dit quoi faire.
- `git ls-remote forgejostudio:fire/mca.git main` répond, depuis MacStudio1, l'identifiant de tête de `main`.

### 4.2 Prompt du lot A

```text
Tu es l'IA d'exécution d'MCA-375 (indiquer en fin de tests la commande de mise à jour des images locales). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Machine : MacStudio1. Dossiers : tu ne lis et n'écris que dans /tmp. Tu y crées trois clones de forgejostudio:fire/mca.git, comme le plan le dit : /tmp/mca-375-suivi (branche main : le ticket), /tmp/mca-375 (branche mca-375-conseil-images : le code), /tmp/mca-375-preuve (les preuves) ; plus /tmp/mca-375-journaux et /tmp/mca-375-env.sh. Tu ne vas jamais dans /Users/fire/code/projects/arm/mca.

Accès exigé pour tout le lot : ce travail ne peut pas se faire dans un bac à sable. Il lui faut le réseau local (la forge est sur ce Mac, à localhost:2222, par SSH), l'écriture dans /tmp et le lancement de processus (les tests lancent, signalent et arrêtent des sous-processus). Si ta session bride les commandes, lance TOUTES les commandes de ce lot hors du bac à sable, avec les pleins accès, en demandant l'autorisation à l'utilisateur à l'écran s'il le faut. Un refus du réseau n'est pas un motif d'arrêt : c'est une autorisation à demander.

Commande 0, le test d'accès, dans /bin/bash :
  scutil --get LocalHostName; git ls-remote forgejostudio:fire/mca.git main
Attendu : MacStudio1, puis une ligne « <identifiant>  refs/heads/main ».
- Si tu lis « Could not resolve hostname », « Operation not permitted », « Connection refused » ou « Could not read from remote repository » : ta commande a tourné dans le bac à sable. Relance la même commande hors du bac à sable (pleins accès, réseau autorisé). Ne t'arrête que si elle échoue encore hors du bac à sable ; dis alors la commande, le message exact et le mode d'accès de ta session.
- Si la machine n'est pas MacStudio1 : arrête-toi et dis-le.

Commande 1, hors du bac à sable comme toutes les suivantes :
  test ! -e /tmp/mca-375-suivi && git clone -q forgejostudio:fire/mca.git /tmp/mca-375-suivi && ls -d /tmp/mca-375-suivi/issues/*/0375
Si elle n'affiche pas le dossier de l'issue 0375, arrête-toi et dis-le.

À lire ensuite, en entier, dans /tmp/mca-375-suivi : AGENTS.md ; PROJECT_RULES.md §4 ; puis, dans le dossier de l'issue affiché : specification.md, design.md, plan.md.

Accord de l'utilisateur : « J'autorise le passage d'MCA-375 dans present/ et l'exécution du lot A de son plan (conseil de mise à jour des images locales après le verdict d'échec du contrôle complet), avec ses tests, ses documents et ses preuves P1 et P2, et rien d'autre. »

Ton travail : plan.md, du §0 au §12, dans l'ordre, sans sauter d'étape. Le §14 s'applique dès que quelque chose ne se passe pas comme écrit. Le lot B (§13) n'est pas pour toi.

Règles :
- Suis le plan à la lettre : les textes se recopient au caractère près, et chaque « Attendu » se vérifie avant de passer à la suite. Le plan ne te laisse aucun choix à faire ; si tu crois devoir en faire un, c'est un arrêt (§14).
- Les tests d'abord : chaque test nouveau est vu en échec avant le code (§3 puis §4, §5 puis §6).
- Un seul commit de code, « MCA-375 : conseil de mise à jour des images après le verdict d'échec », sur la branche mca-375-conseil-images, poussé aussitôt (§9). Les commits du ticket se font sur main, depuis /tmp/mca-375-suivi seulement (§2.2 et §12). Jamais de code sur main.
- À la fin comme à tout arrêt (constat au fil, question) : commit et push avant de rendre la main, le travail non vérifié compris (commit « MCA-375 : WIP, non validé : … » sur ta branche, jamais sur main) ; git status --short et git log @{u}.. vides dans /tmp/mca-375 et /tmp/mca-375-suivi, dits dans le compte rendu (AGENTS.md §1).
- Pas de contrôle complet : bin/check_all.sh n'est lancé à aucun moment, même avec --cible. Tu joues seulement les contrôles écrits dans le plan (AGENTS.md §3).
- Interdits : toute fusion ; --force ; git stash, git restore, git checkout -- …, git reset --hard ; sudo ; toute installation ; tout cluster ; tout secret (.local/secrets/, ~/.omlx/api_key) ; modifier un fichier autre que les cinq du §0.2 du plan ; modifier ou assouplir un test existant ; ajouter « # shellcheck disable= » ; créer une issue ; cocher une case d'« Attendu ».
- Le fil s'écrit une seule fois, à la fin du lot (§12) ou à un arrêt (§14) : titre « ## <sortie de date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, exécution) », un paragraphe par ligne, commande → résultat. Pendant le lot, tes relevés vont dans /tmp/mca-375-journaux/.
- Si la réalité contredit le plan : arrête-toi, applique le §14, et pose la question au format de la skill user-arbitration (numérotée 1, 2, 3). Pas de correctif improvisé.

Vérifiable à la fin :
- sur origin, la branche mca-375-conseil-images porte exactement un commit de plus que main, de sujet « MCA-375 : conseil de mise à jour des images après le verdict d'échec », qui modifie exactement les cinq fichiers du §0.2 ;
- sur main, l'issue est dans present/ avec l'étiquette « in progress », l'accord est cité au fil, et ton entrée contient les treize points du §12 ;
- les contrôles du §8 sont verts ; les preuves P2 et P1 du §11 donnent les résultats écrits ;
- les journaux sont dans /tmp/mca-375-journaux/.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot B.
```

### 4.3 Vérification du superviseur

Dans le clone du §1.4. Chaque bloc commence par `. /tmp/mca375-sup-env.sh && cd /tmp/mca375-supervision`. Un seul écart : arrêt, constat au fil, question à l'utilisateur.

1. **Deux commits, dans l’ordre de publication.**

   ```bash
   . /tmp/mca375-sup-env.sh && cd /tmp/mca375-supervision && git fetch -q origin
   git log --reverse --format='%H %s' origin/main..origin/mca-375-conseil-images
   ```

   Attendu, deux lignes. Le report du lot A `5e0272ea8715201b9c009ad4ab6007bffe8f7252` correspond au commit Forgejo `183520248e9329d5c73377740be92161633c8c04`. Son successeur protège le fichier hérité lors d’un lancement autonome. Le fil donne le SHA du correctif vérifié.

2. **Les cinq fichiers du report et le fichier du correctif.**

   ```bash
   . /tmp/mca375-sup-env.sh && cd /tmp/mca375-supervision
   git show --format= --numstat 5e0272ea8715201b9c009ad4ab6007bffe8f7252
   git diff --name-only 5e0272ea8715201b9c009ad4ab6007bffe8f7252 origin/mca-375-conseil-images
   ```

   Attendu : cinq lignes, pour `code/mca/tools/lancer_controles.py`, `code/tests/test_lancer_controles.py`, `code/tests/test_download_script_helpers.sh`, `docs/testing/strategy.md` et `docs/manuals/commands/all-commands.md`. Deuxième colonne (lignes retirées) : `0` pour les deux fichiers Python, `1` pour chacun des trois autres (la ligne 232 du script, la ligne de commentaire et la ligne du tableau, remplacées). Première colonne (lignes ajoutées), à titre indicatif : 30 pour le lanceur, 73 pour ses tests, 21 pour le script, 11 pour `strategy.md`, 1 pour `all-commands.md`. La seconde commande doit donner uniquement `code/tests/test_download_script_helpers.sh`.

3. **Le texte exact, avec des espaces ordinaires.**

   ```bash
   . /tmp/mca375-sup-env.sh && cd /tmp/mca375-supervision
   grep -c 'Mettre à jour les images locales via : bin/offline_images_download_script_kiac_mca.sh' code/mca/tools/lancer_controles.py code/tests/test_lancer_controles.py docs/testing/strategy.md docs/manuals/commands/all-commands.md
   grep -c '(Internet nécessaire ; peut télécharger ou reconstruire des images)' code/mca/tools/lancer_controles.py code/tests/test_lancer_controles.py docs/testing/strategy.md docs/manuals/commands/all-commands.md
   NB="$(printf '\302\240')"; NN="$(printf '\342\200\257')"; git diff --name-only origin/main...origin/mca-375-conseil-images | while read -r F; do echo "$F : $(grep -c "$NB\|$NN" "$F")"; done
   ```

   Attendu : `1` pour chacun des quatre fichiers, aux deux commandes (dans le lanceur, le texte ne figure qu'une fois, dans la constante `CONSEIL_CACHE` : son en-tête ne le recopie pas) ; puis cinq lignes finissant par ` : 0` (aucune espace insécable).

4. **Le report suit le plan et le correctif préserve le signal.** Relire `git show --format= 5e0272ea8715201b9c009ad4ab6007bffe8f7252 -- code/` à côté de `plan.md` §3 à §6 : les blocs sont identiques à ceux du plan ; dans `main`, `temoin_cache = poser_temoin_cache()` suit `verrou = prendre_verrou()` et `afficher_conseil_cache(temoin_cache)` suit le verdict d'échec ; `lancer_cible`, `prendre_verrou` et le verdict vert ne sont pas touchés ; le correctif ajoute une régression avec un fichier hérité et conserve les tests existants ; aucun `# shellcheck disable=` ajouté (`git diff origin/main...origin/mca-375-conseil-images | grep -c '^+.*shellcheck disable'` → `0`).

5. **Les contrôles touchés, rejoués** (les commandes de `plan.md` §8, dans ce clone) :

   ```bash
   . /tmp/mca375-sup-env.sh && cd /tmp/mca375-supervision
   /bin/bash -n code/tests/test_download_script_helpers.sh; echo "SYNTAXE=$?"
   shellcheck code/tests/test_download_script_helpers.sh; echo "SHELLCHECK=$?"
   code/tests/test_download_script_helpers.sh > /tmp/mca375-sup-journaux/script.log 2>&1; echo "EXIT=$? $(tail -1 /tmp/mca375-sup-journaux/script.log)"
   grep -E '^  ok  cache (refusé|absent)' /tmp/mca375-sup-journaux/script.log; grep -c 'préparation interrompue' /tmp/mca375-sup-journaux/script.log
   PYTHONPATH=code/tests python3 -m unittest test_lancer_controles 2>&1 | tail -3
   PYTHONPATH=code/tests python3 -m unittest test_check_all_cibles test_carte_des_tests test_console_catalogue 2>&1 | tail -3
   python3 code/mca/tools/check_project_rules.py | tail -1
   ```

   Attendu : `SYNTAXE=0` ; `SHELLCHECK=0` sans avertissement ; `EXIT=0 OK` ; les trois lignes `ok` de `plan.md` §6 et la ligne `ok` qui confirme le code 1 et le contenu intact du fichier hérité ; `1` ; `Ran 61 tests in …` et `OK` ; `Ran 97 tests in …` et `OK` ; `RÈGLES DU PROJET : CONFORMES …`.

6. **Les nouveaux tests échouent bien sans le code** (ancien lanceur, dans une copie jetable) :

   ```bash
   . /tmp/mca375-sup-env.sh && cd /tmp/mca375-supervision
   ROUGE="$(mktemp -d /tmp/mca375-rouge.XXXXXX)" && git archive origin/mca-375-conseil-images | tar -x -C "$ROUGE"
   git show origin/main:code/mca/tools/lancer_controles.py > "$ROUGE/code/mca/tools/lancer_controles.py"
   ( cd "$ROUGE" && PYTHONPATH=code/tests python3 -m unittest test_lancer_controles.ConseilCacheTests 2>&1 | tail -1 )
   ```

   Attendu : `FAILED (failures=8)` (mesuré pour le plan, `plan.md` §16).

7. **Les tests d'absence détectent un conseil affiché à tort** (mutant, dans une copie jetable) :

   ```bash
   . /tmp/mca375-sup-env.sh && cd /tmp/mca375-supervision
   MUTANT="$(mktemp -d /tmp/mca375-mutant.XXXXXX)" && git archive origin/mca-375-conseil-images | tar -x -C "$MUTANT"
   sed -i '' 's/^    if os.path.exists(temoin):$/    if True:/' "$MUTANT/code/mca/tools/lancer_controles.py"; grep -c '^    if True:$' "$MUTANT/code/mca/tools/lancer_controles.py"
   ( cd "$MUTANT" && PYTHONPATH=code/tests python3 -m unittest test_lancer_controles.ConseilCacheTests test_lancer_controles.VerdictTests > /tmp/mca375-sup-journaux/mutant.log 2>&1; echo "EXIT=$?" )
   tail -1 /tmp/mca375-sup-journaux/mutant.log; grep -c '^FAIL: test_echec_sans_rapport_avec_le_cache_aucun_conseil' /tmp/mca375-sup-journaux/mutant.log; grep -c '^FAIL: test_un_echec_est_signale_avec_sa_sortie_en_entier_et_un_code_non_nul' /tmp/mca375-sup-journaux/mutant.log
   ```

   Attendu : `1` ; `EXIT=1` ; une ligne qui commence par `FAILED` ; deux nombres au moins égaux à `1`.

8. **Les preuves P2 puis P1, rejouées** (après le point 5, car le point 8 crée un dossier de cache vide dans ce clone) :

   ```bash
   . /tmp/mca375-sup-env.sh && cd /tmp/mca375-supervision
   test ! -e .local/offline-images && echo "aucun cache dans ce clone"
   CMD="$(sed -n "s/^CONTROLES+=(--shell \"Fonctions du script 1 (test_download_script_helpers.sh)\" '\(.*\)')\$/\1/p" bin/check_all.sh)"; printf '%s\n' "$CMD"
   for passage in p2 p1-parallele p1-sequentiel; do
       mode=()
       case "$passage" in
           p2) test ! -e .local/offline-images || exit 1 ;;
           p1-parallele)
               mkdir -p .local/offline-images || exit 1
               test -z "$(ls -A .local/offline-images)" || exit 1
               ;;
           p1-sequentiel) mode=(--sequentiel) ;;
       esac
       TEMPO="$(mktemp -d /tmp/mca375-preuve.XXXXXX)" || exit 1
       L="/tmp/mca375-sup-journaux/$passage.log"
       RC=0
       TMPDIR="$TEMPO" python3 code/mca/tools/lancer_controles.py --racine "$PWD" ${mode[@]+"${mode[@]}"} --shell "Fonctions du script 1 (test_download_script_helpers.sh)" "$CMD" > "$L" 2>&1 || RC=$?
       RESTES="$(find "$TEMPO" -type d -name 'mca-check-*' -print)" || exit 1
       [ -z "$RESTES" ] || { printf '%s\n' "$RESTES"; exit 1; }
       printf '%s EXIT=%s, répertoires témoins restants=0\n' "$passage" "$RC"
       tail -3 "$L"
       grep -c 'KO  archive périmée' "$L" || true
       grep -c 'Mettre à jour les images locales via' "$L" || true
   done
   ```

   Attendu, un `TMPDIR` neuf par passage et zéro répertoire témoin après chacun. P2 donne le code 0, le verdict vert, zéro archive périmée et zéro conseil. Chaque passage P1 donne le code 1, trois lignes d’archives périmées et un seul conseil immédiatement après le verdict, suivi de la précision sur Internet (`plan.md` §0.1). Le test du verrou conserve son `SIGKILL`. Ses restes relèvent de l’exception E9 de `specification.md` et les répertoires des autres passages et sessions restent en place.

9. **Les documents.** Relire `git diff origin/main...origin/mca-375-conseil-images -- docs/` : dans `docs/testing/strategy.md`, le paragraphe ajouté suit celui de `ÉCHEC IMMÉDIAT`, avec son bloc de trois lignes, et le commentaire est précisé ; dans `docs/manuals/commands/all-commands.md`, une seule ligne change, la phrase ajoutée suit « Dernière ligne attendue … (code 0). » ; rien d'autre.

10. **Le ticket, sur `main`.**

    ```bash
    . /tmp/mca375-sup-env.sh && cd /tmp/mca375-supervision
    git show origin/main:issues/present/0375/issue.md | grep -n '^labels:'
    git show origin/main:issues/present/0375/comments.md | grep -n '^## '
    git log --format='%h %s' -6 origin/main -- issues
    ```

    Attendu : `labels: [enhancement, in progress]` ; parmi les titres, une entrée `— utilisateur` (l'accord cité) puis une entrée `(…, exécution)` ; les commits `accord d'exécution cité, étiquette question retirée`, `issue déplacée de future/ à present/` (qui ne fait que déplacer : `git show --stat` ne montre que des renommages), `étiquette in progress`, `compte rendu d'exécution du lot A`. L'entrée d'exécution contient les treize points de `plan.md` §12, et ses résultats sont ceux que le superviseur vient d'obtenir ; aucune case d'« Attendu » n'est cochée.

Si tout est conforme, consigner le résultat au fil (§3). Le lot B exige l’accord explicite de l’utilisateur pour ce lot.

## 5. Lot B — la validation finale

### 5.1 Prérequis

- Le lot A est vérifié, son entrée de supervision est au fil.
- Le message de lancement du superviseur contient l'autorisation de la bascule temporaire du dossier d'atelier (§1.2). Sans elle : on la demande à l'utilisateur, on ne bascule pas.
- Les prérequis de `plan.md` §13.1, tous conformes.

### 5.2 Prompt du lot B

Le superviseur fait ce lot lui-même. Le même texte sert si l'utilisateur préfère le confier à une session qu'il ouvre dans son dossier d'atelier :

```text
Tu fais le lot B d'MCA-375 (validation finale du conseil de mise à jour des images locales) : plan.md §13, et rien d'autre. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle.

Machine : MacStudio1. Dossier : /Users/fire/code/projects/arm/mca, ouvert par l'utilisateur pour ce lot ; /tmp pour le fichier d'état jetable.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; dans le dossier de l'issue 0375 : specification.md §6 (preuve P3), plan.md §13 et §14, supervision.md §3 et §5.

Accord de l'utilisateur : « J'autorise le lot B du plan d'MCA-375 dans mon dossier d'atelier /Users/fire/code/projects/arm/mca : bascule temporaire, sans fusion, sur le commit livré de la branche mca-375-conseil-images, un contrôle complet bin/check_all.sh avec un fichier d'état jetable, puis retour exact sur main ; ensuite les cases d'Attendu cochées et le fil mis à jour sur main. Aucune modification de code, aucune fusion, aucune modification du cache d'images. »

Règles :
- Les commandes de plan.md §13.1, §13.2 et §13.3, dans l'ordre, telles quelles. Si un prérequis du §13.1 n'est pas conforme : tu ne bascules pas, tu t'arrêtes et tu le dis.
- Un seul contrôle complet, seul sur le Mac, avec un délai d'au moins 30 minutes ; tu ne le relances pas.
- Le retour sur main se fait dans tous les cas, même si le contrôle est rouge ; à la fin, git status --short est vide et HEAD est celui du départ.
- Si le contrôle est rouge : tu ne corriges rien, tu gardes le journal, tu recopies les lignes ÉCHEC au fil, tu ne coches aucune case, et tu poses la question au format de la skill user-arbitration.
- Interdits : toute fusion ; toute modification de code, de test ou de document de référence ; toute écriture dans .local/offline-images/ ; lancer bin/offline_images_download_script_kiac_mca.sh ; sudo ; tout secret ; tout cluster.
- Si le moteur de conteneurs était arrêté et que tu l'as démarré pour le contrôle, tu le remets dans l'état trouvé et tu le notes.
- Le fil : une entrée à la fin du lot (supervision.md §3), puis commit et push sur main ; git status --short et git log @{u}.. vides, dits au compte rendu.

Vérifiable à la fin : le journal .local/state/validation-mca375/check-all-<8 premiers caractères du commit>.log ; EXIT=0 ; dernière ligne TOUS LES CONTRÔLES SONT VERTS ; aucun conseil dans le journal ; atelier revenu sur main ; cinq cases cochées ; entrée au fil.

Puis arrête-toi et rends un compte rendu en français. Ne fusionne pas.
```

### 5.3 Vérification du superviseur

Quand le superviseur fait le lot lui-même, ces points sont sa relecture avant d'écrire au fil ; quand un autre agent l'a fait, il les rejoue sans croire le compte rendu.

1. **L'atelier est revenu à son état de départ.**

   ```bash
   cd /Users/fire/code/projects/arm/mca && git branch --show-current && git status --short | wc -l && git log -1 --format='%h %s'
   ```

   Attendu : `main` ; `0` ; le dernier commit de `main`.

2. **Le journal dit vert, sans conseil.**

   ```bash
   cd /Users/fire/code/projects/arm/mca && L="$(ls -t .local/state/validation-mca375/check-all-*.log | head -1)"; echo "$L"
   tail -1 "$L"; grep -E "^Ran |ÉCHEC|sauté|SAUT" "$L"; grep -c 'Mettre à jour les images locales' "$L"
   ```

   Attendu : le journal du commit livré ; `TOUS LES CONTRÔLES SONT VERTS` ; deux lignes `Ran N tests in …` (de l'ordre de 1 700 tests Python, dont les 5 nouveaux, puis de l'ordre de 356 tests d'écran : `test_console_ui` a donc bien été joué) ; aucune ligne `ÉCHEC` ; `0`.

3. **Le cache de l'atelier n'a pas été touché.**

   ```bash
   cd /Users/fire/code/projects/arm/mca && L="$(ls -t .local/state/validation-mca375/check-all-*.log | head -1)" && test -d .local/offline-images && find .local/offline-images -newer "$L" | wc -l
   ```

   Attendu : `0` (aucun fichier du cache n'est plus récent que le journal).

4. **Les cases et le fil.** `grep -c '^- \[x\] ' issues/present/0375/issue.md` → `5` ; l'entrée de supervision du lot B est au fil, avec le banc (MacStudio1, dossier d'atelier, commit livré), la commande, `EXIT=0`, les lignes `Ran`, la dernière ligne et le nombre de conseils ; règles du projet `CONFORMES` ; tout est poussé.

## 6. Fin

1. **Compte rendu à l'utilisateur** : ce qui a été fait, vérifié ou non ; les cinq fichiers modifiés et pourquoi ; les défauts remarqués et non corrigés (dont la ligne « préparation interrompue », `design.md` §6).
2. **La fusion est proposée, jamais lancée** (`AGENTS.md` §1 : aucune fusion sans l'accord explicite de l'utilisateur) :

   ```bash
   cd /Users/fire/code/projects/arm/mca && git switch main && git pull --ff-only && git merge --no-ff origin/mca-375-conseil-images -m "MCA-375 : fusionner mca-375-conseil-images dans main"
   ```

3. **Après l'accord explicite de fusion, et lui seul** : citer l'accord au fil ; lancer la commande ci-dessus ; vérifier que la fusion n'apporte rien d'autre que le commit contrôlé, puis pousser :

   ```bash
   cd /Users/fire/code/projects/arm/mca && git diff --stat origin/mca-375-conseil-images HEAD -- . ':(exclude)issues' | wc -l
   git push && git status --short && git log @{u}.. --oneline
   ```

   Attendu : `0` (hors du suivi, l'arbre fusionné est celui du commit contrôlé au lot B : le contrôle complet reste acquis et ne se rejoue pas, `.claude/rules/checks-and-tests.md`). Autre chose que `0` : ne pas pousser, question à l'utilisateur.

4. **Clôture de l'issue**, sur `main` : retirer `in progress` (`labels: [enhancement]`) et écrire l'entrée finale au fil, dans un commit `MCA-375 : fusion faite, clôture du suivi` ; puis le déplacement, seul dans son commit (`git mv issues/present/0375 issues/past/0375`, commit `MCA-375 : issue déplacée de present/ à past/`) ; contrôle des règles `CONFORMES` avant chaque commit ; pousser.
5. **La branche**, fusionnée, se supprime (`AGENTS.md` §1) : `git branch -d mca-375-conseil-images` si elle existe en local, et `git push origin --delete mca-375-conseil-images`, que `.claude/settings.json` fait confirmer à l'écran par l'utilisateur.
6. **Les dossiers jetables du superviseur** (`/tmp/mca375-supervision`, `/tmp/mca375-rouge.*`, `/tmp/mca375-mutant.*`, `/tmp/mca375-sup-journaux`) peuvent être supprimés ; ceux de l'agent d'exécution ne se touchent pas.
