Ce document dit qui exécute le plan d'MCA-340, dans quel ordre, avec quel prompt, et comment chaque lot se vérifie ; ce qu'il faut faire est dans `plan.md`.

# Supervision d'MCA-340

## 1. Avant de commencer

- **Aucune fusion vers `main`** avant le lot 4, et seulement sur l'accord explicite de l'utilisateur pour cette fusion précise. La seule fusion du lot 1 est celle de `main` **dans** la branche `mca-340-recette-vierge`.
- **Un lot à la fois, dans l'ordre.** Chacun se confie dans une **session ouverte par l'utilisateur**, qui y colle le prompt tel quel : c'est lui qui donne l'accord écrit dans le prompt en le lançant. Le lot 1 contient un `git merge`, que l'utilisateur confirme aussi à l'écran (`.claude/settings.json`).
- **Superviser** demande l'accord explicite de l'utilisateur (`AGENTS.md`, règle n° 2). Le superviseur vérifie, écrit son constat au fil et rend compte ; il ne code pas, ne corrige pas, ne fusionne pas, ne lit aucun secret, et ne croit aucun compte rendu sans le rejouer.
- **Dossiers** : l'exécuteur travaille dans `/tmp/mca-340` (la branche) et `/tmp/mca-340-fil` (le fil, sur `main`) ; le superviseur dans son propre clone, `/tmp/mca-340-sup`. Personne ne travaille dans le dossier `mca`, qui sert à MCA-350, sauf pour y lire l'identité git et la référence de la branche (lot 1, étapes 1 et 2).
- **Dépôt** : seul `banc-local` (`http://forgejo.local/ci-admin/mca.git`). Que `forgejostudio` ou `origin` (10.0.0.2) ne répondent pas n'est pas un blocage.

Message de lancement du superviseur :

```text
Tu supervises MCA-340 (ajouter et retirer un projet : un retrait complet, qui ne laisse rien). J'autorise la supervision du lot que je t'indique : tu le vérifies en rejouant les contrôles de supervision.md, dans ton propre clone /tmp/mca-340-sup, au premier plan, sans sous-agent ni workflow. Tu lances le contrôle complet quand supervision.md le demande. Tu n'écris aucun code, tu ne fusionnes rien, tu ne touches à aucun cluster et tu ne lis aucun secret. Tu écris ton constat au fil du ticket sur main, tu coches les cases que supervision.md désigne, dans un commit qui ne touche que issue.md et comments.md d'MCA-340, puis tu me rends compte en français.
```

## 2. Les lots

| Lot | Objet | Gestes de l'utilisateur | Durée indicative | Façon de confier |
|---|---|---|---|---|
| 1 | Mise à jour de la branche avec `main`, hors plateforme (`plan.md` §3) | confirmer le `git merge` à l'écran | 30 à 45 min | session ouverte par l'utilisateur |
| 2 | Seconde mise à jour, après la fusion d'MCA-350 (`plan.md` §4) | confirmer le `git merge` à l'écran | à estimer | session ouverte par l'utilisateur |
| 3 | Essais réels sur `mca-cluster` (`plan.md` §5) | accord pour reconstruire l'image du contrôleur ; jeton Woodpecker seulement s'il est refusé | 1 à 2 h | session ouverte par l'utilisateur |
| 4 | Validation, fusion dans `main` sur accord, clôture (`plan.md` §6) | accord de fusion | 30 min | session ouverte par l'utilisateur |

Les prompts des lots 2 à 4 s'écrivent après la fusion d'MCA-350 dans `main`, à partir d'une nouvelle simulation : leur point de départ n'est pas connu aujourd'hui.

Si un lot échoue à sa vérification, on s'arrête et la question est posée à l'utilisateur (skill `user-arbitration`).

Après chaque lot vérifié, le superviseur ajoute au fil une entrée `## AAAA-MM-JJ HH:MM — <nom> (<modèle>, supervision)`, chaque contrôle en commande → résultat, dans un commit de suivi poussé sur `main`.

## 3. Lot 1 : la branche mise à jour avec `main`

Prérequis, relevés par le superviseur avant de confier le lot :
- `git ls-remote --heads http://forgejo.local/ci-admin/mca.git 'mca-340*'` → rien ;
- `git -C /Users/fire/code/projects/arm/mca rev-parse refs/remotes/forgejostudio/mca-340-recette-vierge` → `6b4eb28e4c69eb3524f843aa08c50a681b51aa05` ;
- `/tmp/mca-340` et `/tmp/mca-340-fil` n'existent pas ;
- aucun blocage noté au fil depuis l'entrée du 12/11/2026 à 09:42.

```text
Tu es l'IA d'exécution d'MCA-340 (ajouter et retirer un projet : un retrait complet, qui ne laisse rien), lot 1 : mettre la branche mca-340-recette-vierge à jour avec main, hors plateforme. Le code du ticket est déjà écrit sur cette branche (08/11/2026) : tu n'écris aucun code, tu annules un doublon et tu fusionnes main dans la branche. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient. Tu réponds en français.

Dossiers : /tmp/mca-340 (la branche) et /tmp/mca-340-fil (le fil du ticket, sur main). Tu ne lis et n'écris que dans ces deux dossiers et dans /tmp. Seules exceptions, en lecture seule : l'identité git et la référence forgejostudio/mca-340-recette-vierge du dossier /Users/fire/code/projects/arm/mca (étapes 1 et 2). Tu ne changes jamais la branche de ce dossier et tu n'y écris rien : il sert à un autre ticket (MCA-350). Tu ne touches à aucun cluster.

À lire d'abord, en entier, une fois /tmp/mca-340 cloné : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md ; puis, sur main (git show origin/main:CHEMIN) : issues/present/0340/issue.md, issues/present/0340/plan.md (§1 à §3) et la fin de issues/present/0340/comments.md (entrées du 12/11/2026).

Accord de l'utilisateur : « J'autorise l'exécution du lot 1 du plan d'MCA-340 (plan.md §3) : sur la branche mca-340-recette-vierge, annuler le doublon d'MCA-352 (commit dbfbda6) et y fusionner main, avec les résolutions du plan, les tests hors plateforme et le push de la branche sur banc-local ; et rien d'autre. Aucune fusion vers main. »

Note tes relevés au fil de l'eau dans /tmp/mca-340-lot1-notes.txt.

Étapes, dans l'ordre, sans rien ajouter :

1. Le clone et l'identité.
   test ! -e /tmp/mca-340 && git clone -q http://forgejo.local/ci-admin/mca.git /tmp/mca-340 && cd /tmp/mca-340
   git config user.name "$(git -C /Users/fire/code/projects/arm/mca config user.name)" ; git config user.email "$(git -C /Users/fire/code/projects/arm/mca config user.email)"
   git ls-remote --heads origin 'mca-340*'   → rien. Sinon, arrête-toi et dis-le.

2. La branche, depuis la copie locale du dossier mca.
   GIT_SSH_COMMAND="ssh -o ConnectTimeout=8 -o BatchMode=yes" git ls-remote ssh://fire@macstudio1:2222/fire/mca.git refs/heads/mca-340-recette-vierge
   → soit une erreur de connexion (« Operation timed out » ou équivalent) : continue ; soit une ligne qui commence par 6b4eb28e4c69eb3524f843aa08c50a681b51aa05 : continue ; tout autre résultat (autre empreinte, ou rien alors que la forge répond) : arrête-toi et dis-le.
   git fetch -q /Users/fire/code/projects/arm/mca refs/remotes/forgejostudio/mca-340-recette-vierge:refs/heads/mca-340-recette-vierge && git checkout -q mca-340-recette-vierge
   git rev-parse HEAD   → 6b4eb28e4c69eb3524f843aa08c50a681b51aa05. Sinon, arrête-toi.
   git rev-parse origin/main   → note cette valeur : c'est MAIN0, à citer au fil.

3. Annuler le doublon d'MCA-352, sans son fil (plan.md §3.1).
   git revert --no-commit dbfbda6   → « could not revert » attendu, avec un seul fichier en conflit.
   git diff --name-only --diff-filter=U   → exactement : issues/present/0352/comments.md. Sinon : git revert --abort, arrête-toi.
   git restore --source=HEAD --staged --worktree issues/present/0352/comments.md
   git diff --cached --name-only   → exactement ces 4 lignes : bin/mca-init-day0-kiac_mca.sh, code/tests/test_day0_generation.sh, docs/manuals/administrator/verification.md, docs/manuals/commands/all-commands.md. Sinon : git revert --abort, arrête-toi.
   git commit -q -m "MCA-340 : doublon d'MCA-352 annulé, déjà fusionné dans main"
   git status   → « nothing to commit, working tree clean », et aucune ligne « revert ».

4. Fusionner main dans la branche (plan.md §3.2).
   git merge --no-ff origin/main -m "MCA-340 : fusion de main dans la branche de travail"
   → « Automatic merge failed » attendu. git status --short | grep -E '^(UU|AA|DU|UD|AU|UA|DD) '   → exactement ces 5 lignes, dans n'importe quel ordre :
     UU issues/past/0352/issue.md
     UU issues/present/0340/comments.md
     UU issues/present/0340/design.md
     UU issues/present/0340/issue.md
     UD issues/present/0352/comments.md
   Tout autre conflit, ou un conflit en moins : git merge --abort, arrête-toi et dis-le.

5. Les résolutions, exactement ces commandes (HEAD = la branche, MERGE_HEAD = main) :
   git show MERGE_HEAD:issues/present/0340/issue.md > issues/present/0340/issue.md
   { git show HEAD:issues/present/0340/design.md; echo; git show MERGE_HEAD:issues/present/0340/design.md | sed -n '/^## 8\. /,$p'; } > issues/present/0340/design.md
   { git show HEAD:issues/present/0340/comments.md; echo; git show MERGE_HEAD:issues/present/0340/comments.md | sed -n '/^## 2026-11-09 12:47 — utilisateur$/,$p'; } > issues/present/0340/comments.md
   git show MERGE_HEAD:issues/past/0352/issue.md > issues/past/0352/issue.md
   git rm -q issues/present/0352/comments.md
   git add issues/present/0340/issue.md issues/present/0340/design.md issues/present/0340/comments.md issues/past/0352/issue.md
   Contrôles avant de conclure :
   - git diff --name-only --diff-filter=U | wc -l   → 0
   - grep -rn -E '^(<<<<<<<|>>>>>>>) |^=======$' issues/present/0340 issues/past/0352   → rien
   - grep -c '^## ' issues/present/0340/design.md   → 8 ; grep -c 'Les §4 à §7' issues/present/0340/design.md   → 0
   - diff <(git show HEAD:issues/present/0340/comments.md) <(head -n "$(git show HEAD:issues/present/0340/comments.md | wc -l)" issues/present/0340/comments.md) && echo TETE_IDENTIQUE   → TETE_IDENTIQUE
   - grep '^## ' issues/present/0340/comments.md | tail -4   → les entrées du 12/11/2026 (09:34 et 09:42), dernières ; les dates des titres ne reculent jamais du début à la fin du fichier
   - python3 code/mca/tools/check_project_rules.py | tail -1   → « RÈGLES DU PROJET : CONFORMES … »
   git commit -q --no-edit
   git log --first-parent --format='%s' 6b4eb28e4c69eb3524f843aa08c50a681b51aa05..HEAD   → exactement deux lignes : « MCA-340 : fusion de main dans la branche de travail » puis « MCA-340 : doublon d'MCA-352 annulé, déjà fusionné dans main ».

6. Ce que la fusion doit donner (sans rien modifier) :
   - git diff --stat 6b4eb28e4c69eb3524f843aa08c50a681b51aa05 HEAD -- code/mca_controller.py bin/acceptance_mca.sh bin/reset_mca.sh code/mca/console/commandes.toml code/tests/test_recette_helpers.sh code/tests/test_mca_controller.py code/tests/test_console_catalogue.py code/tests/test_console_confirmations.py code/tests/test_gitops_remove.sh   → rien
   - git diff --name-only origin/main HEAD | grep -v '^issues/' | wc -l   → 18
   - git diff --stat origin/main HEAD -- issues/past/0352 issues/present/0340/issue.md   → rien ; test ! -e issues/present/0352 && echo ABSENT   → ABSENT
   - grep -c 'Lire la fin (MCA-352)' docs/manuals/commands/all-commands.md   → 1
   - ls -d issues/future/0339 issues/future/0357   → les deux existent (décision du 08/11)

7. Les tests hors plateforme, sur cette tête (aucun ne touche un cluster) :
   - bash -n bin/mca-init-day0-kiac_mca.sh && bash -n bin/acceptance_mca.sh && bash -n bin/reset_mca.sh && echo SYNTAXE_OK   → SYNTAXE_OK
   - shellcheck bin/acceptance_mca.sh bin/mca-init-day0-kiac_mca.sh bin/reset_mca.sh code/tests/test_recette_helpers.sh code/tests/test_gitops_remove.sh code/tests/test_day0_generation.sh   → aucun message
   - bash code/tests/test_recette_helpers.sh   → dernière ligne « LES TESTS DU KIT DE RECETTE RÉUSSISSENT », aucun « KO »
   - bash code/tests/test_day0_generation.sh   → dernière ligne « TOUS LES CONTRÔLES DE GÉNÉRATION RÉUSSISSENT »
   - bash code/tests/test_gitops_remove.sh   → « TOUS LES TESTS GITOPS DE RETRAIT RÉUSSISSENT »
   - cd /tmp/mca-340/code/tests && python3 -m unittest test_mca_controller test_controleur_doc test_console_catalogue test_console_confirmations ; cd /tmp/mca-340   → « OK »
   Tu ne lances pas bin/check_all.sh : le superviseur le lance à la vérification. Si un test échoue : rejoue-le seul une fois ; s'il échoue encore, applique la règle d'arrêt ci-dessous, sans rien corriger.

8. Pousser la branche.
   git push -u origin mca-340-recette-vierge ; puis git status --short et git log @{u}..   → vides.

9. Le fil, sur main, dans un second clone.
   test ! -e /tmp/mca-340-fil && git clone -q --branch main http://forgejo.local/ci-admin/mca.git /tmp/mca-340-fil && cd /tmp/mca-340-fil, avec la même identité git qu'à l'étape 1.
   Ajoute à la fin de issues/present/0340/comments.md une entrée « ## <sortie de date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, exécution) », un paragraphe par ligne, une ligne vide entre deux paragraphes. Elle donne : la machine (scutil --get LocalHostName) ; MAIN0 ; le résultat de l'étape 2 sur forgejostudio ; chaque étape en commande → résultat ; les deux commits de la branche et sa tête poussée ; les tests de l'étape 7 et leurs dernières lignes ; la phrase « Les quatre entrées du 08/11/2026 de l'ancien fil d'MCA-352 ne vont pas dans past/ (issue close) ; elles restent lisibles par git show 6b4eb28:issues/present/0352/comments.md. » Tu ne coches aucune case d'issue.md : le superviseur le fait.
   python3 code/mca/tools/check_project_rules.py > /tmp/mca-340-regles.txt 2>&1; echo "RC=$?"; tail -1 /tmp/mca-340-regles.txt   → RC=0 et « CONFORMES ». Ne commite que si RC vaut 0.
   git add issues/present/0340/comments.md && git commit -q -m "MCA-340 : lot 1, branche mise à jour avec main (fil)"
   git diff --name-only origin/main HEAD   → exactement une ligne : issues/present/0340/comments.md (sinon ne pousse pas, arrête-toi)
   git push origin main ; puis git status --short et git log @{u}..   → vides.

Règles :
- Un sujet = un commit, première ligne de 72 caractères au plus, poussé aussitôt ; les messages sont ceux de ce prompt.
- Interdits : aucun git merge autre que celui de l'étape 4 ; aucune fusion vers main, aucun push de la branche vers main ; jamais --force, reset --hard, stash, réécriture d'historique ni suppression de branche ; aucune modification de code ni de document hors des résolutions de l'étape 5 ; aucune écriture ni changement de branche dans /Users/fire/code/projects/arm/mca ; aucun cluster, aucun kubectl, kiac ni sudo ; aucun secret lu ; ne lance ni bin/check_all.sh ni aucune commande de plateforme.
- Règle d'arrêt : si la réalité contredit ces étapes (empreinte différente, conflit en plus ou en moins, test rouge deux fois), arrête-toi : git merge --abort ou git revert --abort si l'opération est en cours, rien n'est poussé sur la branche ; écris le constat au fil (étape 9) et pose la question au format de la skill user-arbitration, numérotée 1, 2, 3. Pas de correctif improvisé.

Vérifiable à la fin : origin/mca-340-recette-vierge sur banc-local, deux commits après 6b4eb28 (doublon annulé, fusion de main) ; les tests de l'étape 7 verts ; une entrée au fil sur main ; git status --short et git log @{u}.. vides dans /tmp/mca-340 et /tmp/mca-340-fil.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi, et l'état de git dans les deux dossiers. Ne commence pas le lot 2.
```

Vérification du superviseur, dans `/tmp/mca-340-sup` (`git clone -q http://forgejo.local/ci-admin/mca.git /tmp/mca-340-sup`, puis `git fetch -q origin` à chaque reprise). `B=origin/mca-340-recette-vierge` ; `M` = le commit de fusion : `M=$(git log --merges -1 --format=%H --grep='MCA-340 : fusion de main' $B)` ; `MAIN0=$(git rev-parse "$M^2")`, à comparer à la valeur notée au fil.

1. `git log --first-parent --format='%s' 6b4eb28e4c69eb3524f843aa08c50a681b51aa05..$B` → les deux sujets du prompt, rien d'autre.
2. `git show --name-only --format= "$(git log -1 --format=%H --grep="doublon d'MCA-352" $B)"` → les 4 fichiers de l'étape 3.
3. `git merge-base --is-ancestor "$MAIN0" origin/main && echo OK` → `OK`.
4. `git diff --name-only "$MAIN0" $B | grep -v '^issues/'` → exactement ces 18 fichiers : `bin/acceptance_mca.sh`, `bin/mca-init-day0-kiac_mca.sh`, `bin/reset_mca.sh`, `code/mca/console/commandes.toml`, `code/mca_controller.py`, `code/tests/test_mca_controller.py`, `code/tests/test_console_catalogue.py`, `code/tests/test_console_confirmations.py`, `code/tests/test_gitops_remove.sh`, `code/tests/test_recette_helpers.sh`, `docs/architecture/controller.md`, `docs/manuals/administrator/business-rules.md`, `docs/manuals/administrator/projects.md`, `docs/manuals/administrator/quick-start.md`, `docs/manuals/administrator/verification.md`, `docs/manuals/commands/all-commands.md`, `docs/manuals/commands/cheatsheet.md`, `docs/testing/acceptance/user-acceptance-plan.md`.
5. `git diff --stat 6b4eb28e4c69eb3524f843aa08c50a681b51aa05 $B -- code/mca_controller.py bin/acceptance_mca.sh bin/reset_mca.sh code/mca/console/commandes.toml code/tests/test_recette_helpers.sh code/tests/test_mca_controller.py code/tests/test_console_catalogue.py code/tests/test_console_confirmations.py code/tests/test_gitops_remove.sh` → rien.
6. `git diff --stat "$MAIN0" $B -- issues/past/0352 issues/present/0340/issue.md` → rien ; `git ls-tree -r --name-only $B issues/present/0352` → rien.
7. `diff <(git show 6b4eb28:issues/present/0340/comments.md) <(git show $B:issues/present/0340/comments.md | head -n "$(git show 6b4eb28:issues/present/0340/comments.md | wc -l)") && echo TETE` → `TETE` ; `diff <(git show "$MAIN0":issues/present/0340/comments.md | sed -n '/^## 2026-11-09 12:47 — utilisateur$/,$p') <(git show $B:issues/present/0340/comments.md | sed -n '/^## 2026-11-09 12:47 — utilisateur$/,$p') && echo QUEUE` → `QUEUE`.
8. `git show $B:issues/present/0340/design.md | grep -c '^## '` → `8` ; `git show $B:docs/manuals/commands/all-commands.md | grep -c 'Lire la fin (MCA-352)'` → `1` ; `git ls-tree -d --name-only $B issues/future/ | grep -cE '0339|0357'` → `2`.
9. `git grep -n -E '^(<<<<<<<|>>>>>>>) ' $B` → rien.
10. Dans le clone placé sur la branche (`git checkout -q --detach $B`) : les tests de l'étape 7 du prompt, mêmes résultats.
11. Contrôle complet, seul sur le Mac (fin d'un lot compliqué, `AGENTS.md` §3), dans le clone placé sur `$B` :
    - `pgrep -fl 'check_all.sh|lancer_controles.py'` → rien ; sinon attendre qu'il finisse : un seul contrôle à la fois sur le Mac ;
    - `mkdir -p .local && ln -s /Users/fire/code/projects/arm/mca/.local/venv-console .local/venv-console && test -x .local/venv-console/bin/python && echo VENV_OK` → `VENV_OK` (tests d'écran de la console : `all-commands.md`, lu par la console, a changé) ;
    - `container system status | grep -q running && echo MOTEUR_OK` → `MOTEUR_OK` ;
    - `L=$(mktemp /tmp/check.XXXXXX); MCA_CHECK_PROCESSUS=6 MCA_TEST_CONTROLLER_IMAGE=docker.io/local/mca-controller:src-2b755b686f265d90 bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|SAUTÉS|^Ran " "$L"` → `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`, deux lignes `Ran N tests` suivies d'`OK`, aucune ligne `SAUTÉS`. Un échec hors des 18 fichiers du contrôle 4 se rejoue seul sur la tête et sur `$MAIN0` (instables connus sur ce Mac : un test d'écran en `NoMatches('#activite')`, `test_confirmations_destruction.sh` sous charge, `test_gitops_yaml` sans l'image épinglée) ; trois contrôles complets au plus.
12. `git branch -r --contains $B` → `origin/mca-340-recette-vierge` seulement ; `git log --format='%h %s' -3 origin/main -- bin code config` → aucun commit du lot 1.
13. `git show origin/main:issues/present/0340/comments.md | tail -n 20` → l'entrée d'exécution du lot 1, et `git diff --name-only "$(git log -1 --format=%H --grep='MCA-340 : lot 1' origin/main)~1" "$(git log -1 --format=%H --grep='MCA-340 : lot 1' origin/main)"` → `issues/present/0340/comments.md` seulement.

Si tout est vérifié, le superviseur coche sur `main`, dans `issue.md`, les quatre cases prouvées par les tests de la branche à jour (`plan.md` §3.4) : copies du code effacées ; aucune trace dans le contrôleur ; commande `--remove-project` avec sa vérification finale ; manuels à jour. Il écrit son entrée de supervision, passe le contrôle des règles (code 0 exigé) et pousse un commit qui ne touche que `issue.md` et `comments.md` d'MCA-340 : `MCA-340 : lot 1 vérifié par la supervision (fil)`.

## 4. Lots 2 à 4

À écrire après la fusion d'MCA-350 dans `main`, par la planification, selon `plan.md` §4 à §6 : nouvelle simulation de la fusion de `main` dans la branche, résolution de chaque conflit décidée d'avance, puis les prompts au même gabarit que le lot 1. Le prompt du lot 3 contiendra l'accord explicite de l'utilisateur pour reconstruire l'image du contrôleur dans `.local/offline-images/` du dossier `mca` (`AGENTS.md` §2) ; celui du lot 4, son accord pour la fusion dans `main`.

## 5. Fin

Quand le lot 4 est vérifié : toutes les cases d'« Attendu » cochées avec leur preuve, `in progress` retirée, l'issue déplacée dans `past/` par un commit qui ne fait que déplacer, compte rendu à l'utilisateur. Fusion : **aucune, sans l'accord explicite de l'utilisateur** pour cette fusion précise ; la commande est proposée dans le compte rendu, jamais lancée sans lui. La branche se supprime ensuite sur son accord.

## 6. Vérification du lot 1 en une session (ajoutée le 12/11/2026)

Le lot 1 est exécuté et poussé (fil, entrée du 12/11/2026 à 09:59) : branche `eca7f6c`, revert `62a2cb3`, fil `68d3e1a` sur `main`. La planification a rejoué à blanc les contrôles 1 à 9 et 13 du §3 : conformes. Cette section reprend la vérification du §3 en une seule session, avec les valeurs connues et les deux écarts de l'exécuteur déjà tranchés :
- **écart 1, accepté** : la phrase que le prompt imposait au fil citait un chemin d'issue complet, que le contrôle des règles refuse dans un fil (`PROJECT_RULES.md` §4.6). L'erreur venait du prompt ; la reformulation de l'exécuteur, de même sens, est la bonne ;
- **écart 2, accepté** : le message du commit de fusion `eca7f6c` garde des lignes `# Conflicts:` sous son sujet ; le sujet est le bon, la branche est poussée, rien ne se réécrit.

Les lots 2 à 4 ne commencent qu'après la fusion d'MCA-350 dans `main` (§4).

```text
Tu supervises MCA-340 (ajouter et retirer un projet : un retrait complet, qui ne laisse rien) : tu vérifies le lot 1, déjà exécuté et poussé, tu lances le contrôle complet de fin de lot, puis tu coches sur main les quatre cases que ce lot prouve. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu n'écris aucun code et tu ne corriges rien. Tu ne fusionnes rien, tu ne touches à aucun cluster et tu ne lis aucun secret. Le dossier /Users/fire/code/projects/arm/mca se lit seulement (son identité git, et son .local/venv-console relié dans ton clone à l'étape 0) : tu n'y changes jamais de branche, il sert à MCA-350. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle. Tu réponds en français.

Accord de l'utilisateur : « J'autorise la vérification du lot 1 d'MCA-340, le contrôle complet de fin de lot sur la branche mca-340-recette-vierge, puis, sur main, les quatre cases prouvées par ce lot, l'entrée de supervision au fil et son push. Aucune fusion. »

À lire d'abord, dans ton clone une fois créé : AGENTS.md ; .claude/rules/checks-and-tests.md ; puis, sur main (git show origin/main:CHEMIN) : issues/present/0340/issue.md, issues/present/0340/plan.md (§3), issues/present/0340/supervision.md (§3 et §6) et la fin de issues/present/0340/comments.md (entrées du 12/11/2026, dont celle de l'exécution à 09:59).

Décisions déjà prises, à ne pas reposer :
- Écart 1 de l'exécuteur, accepté : la phrase que le prompt du lot 1 imposait sur l'ancien fil d'MCA-352 citait un chemin d'issue complet, refusé dans un fil par le contrôle des règles (PROJECT_RULES.md §4.6). L'erreur venait du prompt ; sa reformulation, de même sens, est la bonne.
- Écart 2, accepté : le message du commit de fusion eca7f6c garde des lignes « # Conflicts: » sous son sujet. Le sujet est le bon ; la branche est poussée ; rien ne se réécrit.
- La ligne Co-Authored-By des commits de l'exécuteur est normale.
- Seul banc-local (http://forgejo.local/ci-admin/mca.git) sert de dépôt. Que forgejostudio ou origin (10.0.0.2) ne répondent pas n'est pas un blocage.
- Restent ouvertes, et tu n'y touches pas : « historiques vierges », « contrôle complet vert à la validation, juste avant la fusion » et « essais réels » (lots 3 et 4).
- Une durée, un nombre de tests ou une ligne qui diffère légèrement de ce prompt n'est pas un échec. Seul un résultat contraire l'est : un KO, un EXIT différent, un fichier en trop ou en moins, un marqueur de conflit resté.

Étape 0 : ton clone
test ! -e /tmp/mca-340-sup && git clone -q http://forgejo.local/ci-admin/mca.git /tmp/mca-340-sup && cd /tmp/mca-340-sup
git config user.name "$(git -C /Users/fire/code/projects/arm/mca config user.name)"; git config user.email "$(git -C /Users/fire/code/projects/arm/mca config user.email)"
git rev-parse origin/mca-340-recette-vierge   → eca7f6cc016e136b2daddb8aff78c0f7abb05d60. Sinon, arrête-toi et rends compte : quelqu'un a poussé après le lot 1.
git checkout -q --detach origin/mca-340-recette-vierge
mkdir -p .local && ln -s /Users/fire/code/projects/arm/mca/.local/venv-console .local/venv-console && test -x .local/venv-console/bin/python && echo VENV_OK   → VENV_OK
git status --short   → vide (.local est ignoré par git)
Les variables ne survivent pas d'une commande à l'autre : redonne en tête de chaque commande qui s'en sert B=origin/mca-340-recette-vierge ; MAIN0=2227dbe2c3650aa2de1862b0c51cbffdf75c2589 ; M=eca7f6cc016e136b2daddb8aff78c0f7abb05d60. Note tes relevés dans /tmp/mca-340-sup-notes.txt.

Étape 1 : la forme de la branche (supervision.md §3, contrôles 1 à 9, 12 et 13)
1. git log --first-parent --format='%h %s' 6b4eb28e4c69eb3524f843aa08c50a681b51aa05..$B   → exactement deux lignes : « eca7f6c MCA-340 : fusion de main dans la branche de travail » puis « 62a2cb3 MCA-340 : doublon d'MCA-352 annulé, déjà fusionné dans main »
2. git show --name-only --format= 62a2cb3   → exactement : bin/mca-init-day0-kiac_mca.sh, code/tests/test_day0_generation.sh, docs/manuals/administrator/verification.md, docs/manuals/commands/all-commands.md
3. git rev-parse "$M^2"   → 2227dbe2c3650aa2de1862b0c51cbffdf75c2589 ; git merge-base --is-ancestor "$MAIN0" origin/main && echo OK   → OK
4. git diff --name-only "$MAIN0" $B | grep -v '^issues/'   → exactement ces 18 fichiers : bin/acceptance_mca.sh, bin/mca-init-day0-kiac_mca.sh, bin/reset_mca.sh, code/mca/console/commandes.toml, code/mca_controller.py, code/tests/test_mca_controller.py, code/tests/test_console_catalogue.py, code/tests/test_console_confirmations.py, code/tests/test_gitops_remove.sh, code/tests/test_recette_helpers.sh, docs/architecture/controller.md, docs/manuals/administrator/business-rules.md, docs/manuals/administrator/projects.md, docs/manuals/administrator/quick-start.md, docs/manuals/administrator/verification.md, docs/manuals/commands/all-commands.md, docs/manuals/commands/cheatsheet.md, docs/testing/acceptance/user-acceptance-plan.md
5. git diff --stat 6b4eb28e4c69eb3524f843aa08c50a681b51aa05 $B -- code/mca_controller.py bin/acceptance_mca.sh bin/reset_mca.sh code/mca/console/commandes.toml code/tests/test_recette_helpers.sh code/tests/test_mca_controller.py code/tests/test_console_catalogue.py code/tests/test_console_confirmations.py code/tests/test_gitops_remove.sh   → rien
6. git diff --stat "$MAIN0" $B -- issues/past/0352 issues/present/0340/issue.md   → rien ; git ls-tree -r --name-only $B issues/present/0352   → rien
7. diff <(git show 6b4eb28:issues/present/0340/comments.md) <(git show $B:issues/present/0340/comments.md | head -n "$(git show 6b4eb28:issues/present/0340/comments.md | wc -l)") && echo TETE   → TETE
   diff <(git show "$MAIN0":issues/present/0340/comments.md | sed -n '/^## 2026-11-09 12:47 — utilisateur$/,$p') <(git show $B:issues/present/0340/comments.md | sed -n '/^## 2026-11-09 12:47 — utilisateur$/,$p') && echo QUEUE   → QUEUE
8. git show $B:issues/present/0340/design.md | grep -c '^## '   → 8 ; git show $B:docs/manuals/commands/all-commands.md | grep -c 'Lire la fin (MCA-352)'   → 1 ; git ls-tree -d --name-only $B issues/future/ | grep -cE '0339|0357'   → 2
9. git grep -n -E '^(<<<<<<<|>>>>>>>) ' $B   → rien
10. git branch -r --contains $B   → origin/mca-340-recette-vierge seulement ; git log --format='%h %s' "$MAIN0"..origin/main -- bin code config   → rien (si une fusion d'MCA-350 est arrivée entre-temps, ce n'est pas un échec : note-la ; aucun de ces commits ne doit commencer par « MCA-340 »)
11. git log -1 --format='%h %s' --grep='MCA-340 : lot 1' origin/main   → 68d3e1a MCA-340 : lot 1, branche mise à jour avec main (fil) ; git show --name-only --format= 68d3e1a   → issues/present/0340/comments.md seulement

Étape 2 : les tests du lot, rejoués sur la branche
1. bash -n bin/mca-init-day0-kiac_mca.sh && bash -n bin/acceptance_mca.sh && bash -n bin/reset_mca.sh && echo SYNTAXE_OK   → SYNTAXE_OK
2. shellcheck bin/acceptance_mca.sh bin/mca-init-day0-kiac_mca.sh bin/reset_mca.sh code/tests/test_recette_helpers.sh code/tests/test_gitops_remove.sh code/tests/test_day0_generation.sh   → aucun message
3. bash code/tests/test_recette_helpers.sh   → dernière ligne « LES TESTS DU KIT DE RECETTE RÉUSSISSENT », aucun « KO » ; note les lignes « ok » des blocs « MCA-340 lot B » et « MCA-340 lot D »
4. bash code/tests/test_day0_generation.sh   → « TOUS LES CONTRÔLES DE GÉNÉRATION RÉUSSISSENT » ; bash code/tests/test_gitops_remove.sh   → « TOUS LES TESTS GITOPS DE RETRAIT RÉUSSISSENT »
5. cd /tmp/mca-340-sup/code/tests && python3 -m unittest test_mca_controller.ForgetProjectTests 2>&1 | tail -3 ; cd /tmp/mca-340-sup   → « Ran 5 tests » puis « OK »
6. cd /tmp/mca-340-sup/code/tests && python3 -m unittest test_mca_controller test_controleur_doc test_console_catalogue test_console_confirmations 2>&1 | tail -3 ; cd /tmp/mca-340-sup   → « OK » (environ 407 tests)
7. Manuels : grep -c -- '--remove-project' docs/manuals/administrator/projects.md   → 1 ou plus ; grep -c '^## R13 ' docs/manuals/administrator/business-rules.md   → 1 ; grep -c -- '--remove-project' docs/manuals/commands/all-commands.md   → 4 ou plus

Étape 3 : le contrôle complet, seul sur le Mac, dans /tmp/mca-340-sup placé sur la branche
pgrep -fl 'check_all.sh|lancer_controles.py'   → rien. Sinon, attends qu'il se termine en le relevant toutes les 2 minutes : un seul contrôle à la fois sur le Mac.
container system status | grep -q running && echo MOTEUR_OK   → MOTEUR_OK
L=$(mktemp /tmp/check.XXXXXX); MCA_CHECK_PROCESSUS=6 MCA_TEST_CONTROLLER_IMAGE=docker.io/local/mca-controller:src-2b755b686f265d90 bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|SAUTÉS|^Ran " "$L"
→ EXIT=0 et « TOUS LES CONTRÔLES SONT VERTS ». Deux lignes « Ran N tests » (tests unitaires, puis tests d'écran), chacune suivie d'OK. Aucune ligne « SAUTÉS ». Compte de 10 à 15 minutes.
Si EXIT n'est pas 0 :
- si un test en échec appartient à un fichier de la liste de l'étape 1.4, arrête-toi (règle d'arrêt plus bas) ;
- sinon, rejoue ce test seul, sur la tête et sur un clone jetable placé sur MAIN0 (git clone -q /tmp/mca-340-sup /tmp/mca-340-sup-base && git -C /tmp/mca-340-sup-base checkout -q --detach 2227dbe2c3650aa2de1862b0c51cbffdf75c2589). Un script shell se rejoue par bash code/tests/NOM.sh, un module Python par cd code/tests && python3 -m unittest NOM, un test d'écran par le même module avec .local/venv-console/bin/python. Note les deux résultats, puis relance le contrôle complet entier, avec un nouveau journal. Instables déjà connus sur ce Mac : un test d'écran en NoMatches('#activite'), test_confirmations_destruction.sh sous charge, test_gitops_yaml sans l'image épinglée.
- Trois contrôles complets au plus. Les cases ne se cochent que sur un contrôle complet à EXIT=0. Après trois contrôles sans vert, arrête-toi.

Étape 4 : sur main, les cases et le fil
cd /tmp/mca-340-sup && git checkout -q main && git pull -q --ff-only
Dans issues/present/0340/issue.md, remplace « - [ ] » par « - [x] » sur ces quatre lignes, et sur elles seules :
- « Retirer un projet efface aussi les copies de son code gardées par le contrôleur »   (preuve : étape 2.5 et contrôle complet)
- « Retirer un vrai projet ne laisse aucune trace dans le contrôleur (tâches, dettes, scans) »   (preuve : étapes 2.3 et 2.5)
- « La commande bin/mca-init-day0-kiac_mca.sh --remove-project NOM existe, … »   (preuve : étape 2.3, bloc lot D, et test_console_confirmations de l'étape 2.6)
- « Manuels à jour (…) »   (preuve : étapes 1.4 et 2.7)
git diff --numstat -- issues/present/0340/issue.md   → « 4	4	issues/present/0340/issue.md »
Ajoute à la fin de issues/present/0340/comments.md une entrée « ## <sortie de date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, supervision) », un paragraphe par ligne, une ligne vide entre deux paragraphes. Elle donne :
- la machine (scutil --get LocalHostName) et la tête vérifiée (eca7f6c) ;
- chaque contrôle des étapes 0 à 3, en commande → résultat, avec le chemin du journal du contrôle complet ;
- les deux écarts acceptés, en une phrase ;
- les quatre cases cochées et leur preuve ;
- la phrase « Aucune fusion. Les lots 2 à 4 attendent la fusion d'MCA-350 dans main (plan.md §4 à §6). »
N'écris dans ce fil aucun chemin de la forme issues/<present|past|future>/<numéro>/… (contrôle des règles) : cite une issue par MCA-n et un fichier d'issue par son nom.
python3 code/mca/tools/check_project_rules.py > /tmp/mca-340-sup-regles.txt 2>&1; echo "RC=$?"; tail -1 /tmp/mca-340-sup-regles.txt   → RC=0 et « RÈGLES DU PROJET : CONFORMES … ». Ne commite que si RC vaut 0.
git add issues/present/0340/issue.md issues/present/0340/comments.md && git commit -q -m "MCA-340 : lot 1 vérifié par la supervision (fil)"
git diff --name-only origin/main HEAD   → exactement ces deux lignes : issues/present/0340/comments.md et issues/present/0340/issue.md (sinon ne pousse pas, arrête-toi)
git push origin main ; puis git status --short et git log @{u}..   → vides.

Règle d'arrêt : si un contrôle ne donne pas son résultat attendu (hors du cas des instables de l'étape 3), arrête-toi. Ne coche aucune case. Écris le constat au fil (étape 4, sans les cases), commite-le seul et pousse-le. Puis pose la question au format de la skill user-arbitration, numérotée 1, 2, 3. Pas de correctif improvisé.

Interdits : aucun git merge, aucune fusion vers main ni vers une autre branche ; jamais --force, reset --hard, stash, réécriture d'historique ni suppression de branche ; aucun push sur la branche mca-340-recette-vierge ; aucune modification hors de issue.md et comments.md d'MCA-340 sur main ; aucune écriture ni changement de branche dans /Users/fire/code/projects/arm/mca ; aucun cluster, aucun kubectl, kiac ni sudo ; aucun secret lu.

Puis rends un compte rendu en français : chaque contrôle et son résultat, le commit, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi, et que git status --short et git log @{u}.. sont vides. Ne commence pas le lot 2.
```

## 7. Lot 2 : la branche mise à jour avec main, qui contient MCA-350 (ajouté le 12/11/2026)

MCA-350 est fusionnée dans `main` (`b89a0d0`) et la plateforme de test MCA GitOps est retirée (fil d'MCA-350, 12/11/2026 11:06). Ce lot fusionne `main` dans la branche et résout ses quatre conflits par le script ci-dessous (`plan.md` §4), rejoué à blanc le 12/11/2026. L'exécuteur l'extrait de ce fichier tel quel et vérifie son empreinte avant de le lancer.

Prérequis, relevés par le superviseur avant de confier le lot : `git ls-remote http://forgejo.local/ci-admin/mca.git refs/heads/mca-340-recette-vierge` → `eca7f6cc016e136b2daddb8aff78c0f7abb05d60` ; `/tmp/mca-340-lot2` et `/tmp/mca-340-lot2-fil` n'existent pas.

Script de résolution :

```python
# MCA-340, lot 2 : résolution des quatre conflits de la fusion de main dans mca-340-recette-vierge.
# Lancé à la racine du dépôt, pendant la fusion (HEAD = la branche, MERGE_HEAD = main).
import pathlib, subprocess, sys

def show(ref, path):
    return subprocess.run(['git', 'show', f'{ref}:{path}'], capture_output=True, text=True, check=True).stdout

def blocks(text):
    """Découpe un fichier en conflit : texte hors conflit et paires (branche, main)."""
    out, ours, theirs, state = [], [], [], None
    for line in text.splitlines(keepends=True):
        if line.startswith('<<<<<<< '):
            state, ours, theirs = 'ours', [], []
        elif line.startswith('=======') and state == 'ours':
            state = 'theirs'
        elif line.startswith('>>>>>>> ') and state == 'theirs':
            out.append((ours, theirs)); state = None
        elif state == 'ours':
            ours.append(line)
        elif state == 'theirs':
            theirs.append(line)
        else:
            out.append(line)
    return out

def resolve(path, choose):
    parts = blocks(pathlib.Path(path).read_text())
    pairs = [p for p in parts if isinstance(p, tuple)]
    if len(pairs) != 1:
        sys.exit(f'{path} : {len(pairs)} blocs en conflit, 1 attendu')
    text = ''.join(''.join(choose(*p)) if isinstance(p, tuple) else p for p in parts)
    pathlib.Path(path).write_text(text)

# 1. Day-0, en-tête : les deux lignes de --remove-project (branche), puis la ligne de --verify de main.
def day0(ours, theirs):
    assert len(ours) == 3 and '--remove-project' in ours[0] and '--verify' in ours[2], ours
    assert len(theirs) == 1 and '--verify' in theirs[0] and 'oMLX' in theirs[0], theirs
    return ours[:2] + theirs
resolve('bin/mca-init-day0-kiac_mca.sh', day0)

# 2. Catalogue de la console : 59 au départ, +2 (MCA-340), +3 (MCA-350, MCA-370) = 64.
def catalogue(ours, theirs):
    assert len(ours) == 1 and ', 61)' in ours[0] and ours[0].rstrip().endswith('check-clean et --remove-project (MCA-340)'), ours
    assert len(theirs) == 1 and ', 62)' in theirs[0], theirs
    return [theirs[0].replace(', 62)', ', 64)', 1).rstrip('\n') + ' + check-clean et --remove-project (MCA-340)\n']
resolve('code/tests/test_console_catalogue.py', catalogue)

# 3. Règles de gestion : R13 (oMLX) et R14 (clones) de main gardées ; la règle de la recette vierge devient R15, après R14.
P = 'docs/manuals/administrator/business-rules.md'
main_lines = show('MERGE_HEAD', P).splitlines(keepends=True)
branch_lines = show('HEAD', P).splitlines(keepends=True)
i = next(k for k, l in enumerate(branch_lines) if l.startswith("## R13 — Une recette part d'historiques vierges"))
j = next(k for k in range(i + 1, len(branch_lines)) if branch_lines[k].startswith('## '))
block = branch_lines[i:j]
block[0] = block[0].replace('## R13 —', '## R15 —', 1)
m = next(k for k, l in enumerate(main_lines) if l.startswith('## Politique'))
assert main_lines[m - 1].strip() == '' and any(l.startswith('## R14 —') for l in main_lines[:m])
pathlib.Path(P).write_text(''.join(main_lines[:m] + block + main_lines[m:]))

# 4. Vérification : le point 11 bis de la branche (copies d'un projet retiré), puis le point 11 ter de main.
def verification(ours, theirs):
    assert len(ours) == 1 and ours[0].startswith('11 bis.') and 'MCA-340' in ours[0], ours
    assert len(theirs) == 2 and theirs[0].startswith('11 bis.') and theirs[1].startswith('11 ter.'), theirs
    return [ours[0], theirs[1]]
resolve('docs/manuals/administrator/verification.md', verification)
print('RESOLUTION_OK')
```

Prompt du lot 2 :

```text
Tu es l'IA d'exécution d'MCA-340 (ajouter et retirer un projet : un retrait complet, qui ne laisse rien), lot 2 : mettre la branche mca-340-recette-vierge à jour avec main, qui contient maintenant MCA-350 (et MCA-370, MCA-371, MCA-372), hors plateforme. Tu n'écris aucun code : tu fusionnes main dans la branche et tu résous ses quatre conflits par le script fourni. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient. Tu réponds en français.

Dossiers : /tmp/mca-340-lot2 (la branche) et /tmp/mca-340-lot2-fil (le fil du ticket, sur main). Tu ne lis et n'écris que dans ces deux dossiers et dans /tmp. Seule exception, en lecture seule : l'identité git du dossier /Users/fire/code/projects/arm/mca (étape 1) ; tu n'y écris rien et tu n'y changes pas de branche. Tu ne touches à aucun cluster.

À lire d'abord, en entier, une fois /tmp/mca-340-lot2 cloné : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md ; puis, sur main (git show origin/main:CHEMIN) : issues/present/0340/plan.md (§4), issues/present/0340/supervision.md (§7) et la fin de issues/present/0340/comments.md (entrées du 12/11/2026).

Accord de l'utilisateur : « J'autorise l'exécution du lot 2 du plan d'MCA-340 (plan.md §4) : sur la branche mca-340-recette-vierge, fusionner main avec les résolutions du script de supervision.md §7, les tests hors plateforme et le push de la branche sur banc-local ; et rien d'autre. Aucune fusion vers main. »

Note tes relevés au fil de l'eau dans /tmp/mca-340-lot2-notes.txt.

Étapes, dans l'ordre, sans rien ajouter :

1. Le clone, l'identité et le point de départ.
   test ! -e /tmp/mca-340-lot2 && git clone -q http://forgejo.local/ci-admin/mca.git /tmp/mca-340-lot2 && cd /tmp/mca-340-lot2
   git config user.name "$(git -C /Users/fire/code/projects/arm/mca config user.name)" ; git config user.email "$(git -C /Users/fire/code/projects/arm/mca config user.email)"
   git checkout -q mca-340-recette-vierge && git rev-parse HEAD   → eca7f6cc016e136b2daddb8aff78c0f7abb05d60. Sinon, arrête-toi et dis-le.
   git rev-parse origin/main   → note cette valeur : c'est MAIN1, à citer au fil.
   git merge-base --is-ancestor b89a0d0 origin/main && echo CONTIENT_350   → CONTIENT_350. Sinon, arrête-toi.

2. Le script de résolution, extrait tel quel de supervision.md §7.
   git show origin/main:issues/present/0340/supervision.md | sed -n "/^# MCA-340, lot 2 : résolution/,/^print('RESOLUTION_OK')\$/p" > /tmp/mca-340-lot2-resolve.py
   shasum -a 256 /tmp/mca-340-lot2-resolve.py   → 5fafc74e6210a5b730a0a5925300d48f8f3bb6532977176c1769b964d48e16ec. Sinon, arrête-toi : tu ne lances pas un autre script.

3. Fusionner main dans la branche.
   git merge --no-ff origin/main -m "MCA-340 : fusion de main avec MCA-350 dans la branche de travail"
   → « Automatic merge failed » attendu. git status --short | grep -E '^(UU|AA|DU|UD|AU|UA|DD) '   → exactement ces 4 lignes, dans n'importe quel ordre :
     UU bin/mca-init-day0-kiac_mca.sh
     UU code/tests/test_console_catalogue.py
     UU docs/manuals/administrator/business-rules.md
     UU docs/manuals/administrator/verification.md
   Tout autre conflit, ou un conflit en moins : git merge --abort, arrête-toi et dis-le.

4. Les résolutions.
   python3 -I /tmp/mca-340-lot2-resolve.py   → une seule ligne, « RESOLUTION_OK ». Tout autre résultat (AssertionError, message d'erreur) : git merge --abort, arrête-toi et cite le message.
   git add bin/mca-init-day0-kiac_mca.sh code/tests/test_console_catalogue.py docs/manuals/administrator/business-rules.md docs/manuals/administrator/verification.md
   Contrôles avant de conclure :
   - git diff --name-only --diff-filter=U | wc -l   → 0
   - grep -rn -E '^(<<<<<<<|>>>>>>>) ' bin code docs issues   → rien
   - sed -n 15,17p bin/mca-init-day0-kiac_mca.sh   → les deux lignes de --remove-project, puis la ligne de --verify qui finit par « 3 les tests passent sauf oMLX »
   - grep -c 'len(LIGNES_REELLES), 64)' code/tests/test_console_catalogue.py   → 1
   - grep -E '^## R1[345] ' docs/manuals/administrator/business-rules.md | cut -c1-60   → trois lignes : R13 « Quand oMLX n'est pas disponible… », R14 « Une plateforme complète par clone… », R15 « Une recette part d'historiques vierges… »
   - grep -c -E '^11 (bis|ter)\.' docs/manuals/administrator/verification.md   → 2 ; grep '^11 bis\.' docs/manuals/administrator/verification.md | grep -c 'MCA-340'   → 1
   - grep '^## ' issues/present/0340/comments.md | awk '{print $2, $3}' | sort -c && echo DATES_EN_ORDRE   → DATES_EN_ORDRE
   - git diff --cached --quiet origin/main -- issues/present/0340/issue.md && echo FICHE_DE_MAIN   → FICHE_DE_MAIN
   - python3 code/mca/tools/check_project_rules.py | tail -1   → « RÈGLES DU PROJET : CONFORMES … »
   git commit -q --no-edit --cleanup=strip
   git log -1 --format=%B | grep -c '^#'   → 0 (aucune ligne « # Conflicts: »)
   git log --first-parent --format='%s' eca7f6cc016e136b2daddb8aff78c0f7abb05d60..HEAD   → une seule ligne : « MCA-340 : fusion de main avec MCA-350 dans la branche de travail »

5. Ce que la fusion doit donner (sans rien modifier) :
   - git diff --name-only origin/main HEAD | grep -v '^issues/' | wc -l   → 18
   - git diff --stat eca7f6cc016e136b2daddb8aff78c0f7abb05d60 HEAD -- code/mca_controller.py bin/acceptance_mca.sh bin/reset_mca.sh code/tests/test_recette_helpers.sh code/tests/test_mca_controller.py code/tests/test_gitops_remove.sh code/tests/test_console_confirmations.py   → rien (le code propre à MCA-340 n'a pas bougé)
   - git diff --stat origin/main HEAD -- bin/platform_mca.sh bin/setup_mca.sh bin/teardown_mca.sh code/mca/acceptance/gitops_prepare.py code/mca/console/plateforme.py code/mca/workers/llm_preflight.py   → rien (le code propre à MCA-350 n'a pas bougé)

6. Les tests hors plateforme, sur cette tête (aucun ne touche un cluster) :
   - bash -n bin/mca-init-day0-kiac_mca.sh && bash -n bin/acceptance_mca.sh && bash -n bin/reset_mca.sh && bash -n bin/platform_mca.sh && echo SYNTAXE_OK   → SYNTAXE_OK
   - shellcheck bin/acceptance_mca.sh bin/mca-init-day0-kiac_mca.sh bin/reset_mca.sh bin/platform_mca.sh code/tests/test_recette_helpers.sh code/tests/test_gitops_remove.sh code/tests/test_day0_generation.sh   → aucun message
   - bash code/tests/test_recette_helpers.sh   → dernière ligne « LES TESTS DU KIT DE RECETTE RÉUSSISSENT », aucun « KO »
   - bash code/tests/test_day0_generation.sh   → dernière ligne « TOUS LES CONTRÔLES DE GÉNÉRATION RÉUSSISSENT »
   - bash code/tests/test_gitops_remove.sh   → « TOUS LES TESTS GITOPS DE RETRAIT RÉUSSISSENT »
   - bash code/tests/test_plateforme.sh   → dernière ligne « TOUS LES TESTS DE platform_mca.sh RÉUSSISSENT »
   - bash code/tests/test_governance.sh   → dernière ligne « TOUS LES CONTRÔLES DE GOUVERNANCE RÉUSSISSENT »
   - cd /tmp/mca-340-lot2/code/tests && python3 -m unittest test_mca_controller test_controleur_doc test_console_catalogue test_console_confirmations test_llm_preflight ; cd /tmp/mca-340-lot2   → « OK »
   Tu ne lances pas bin/check_all.sh : le superviseur le lance à la vérification. Si un test échoue : rejoue-le seul une fois ; s'il échoue encore, applique la règle d'arrêt ci-dessous, sans rien corriger.

7. Pousser la branche.
   git push origin mca-340-recette-vierge   → eca7f6c..<ta tête>, jamais --force ; puis git status --short et git log @{u}..   → vides.

8. Le fil, sur main, dans un second clone.
   test ! -e /tmp/mca-340-lot2-fil && git clone -q --branch main http://forgejo.local/ci-admin/mca.git /tmp/mca-340-lot2-fil && cd /tmp/mca-340-lot2-fil, avec la même identité git qu'à l'étape 1.
   Ajoute à la fin de issues/present/0340/comments.md une entrée « ## <sortie de date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, exécution) », un paragraphe par ligne, une ligne vide entre deux paragraphes. Elle donne : la machine (scutil --get LocalHostName) ; MAIN1 ; l'empreinte du script ; chaque étape en commande → résultat ; le commit de fusion et la tête poussée ; les tests de l'étape 6 et leurs dernières lignes. N'écris dans ce fil aucun chemin de la forme issues/<present|past|future>/<numéro>/… (contrôle des règles) : cite une issue par MCA-n et un fichier d'issue par son nom. Tu ne coches aucune case.
   python3 code/mca/tools/check_project_rules.py > /tmp/mca-340-lot2-regles.txt 2>&1; echo "RC=$?"; tail -1 /tmp/mca-340-lot2-regles.txt   → RC=0 et « CONFORMES ». Ne commite que si RC vaut 0.
   git add issues/present/0340/comments.md && git commit -q -m "MCA-340 : lot 2, branche mise à jour avec main et MCA-350 (fil)"
   git diff --name-only origin/main HEAD   → exactement une ligne : issues/present/0340/comments.md (sinon ne pousse pas, arrête-toi)
   git push origin main ; puis git status --short et git log @{u}..   → vides.

Règles :
- Un sujet = un commit, première ligne de 72 caractères au plus, poussé aussitôt ; les messages sont ceux de ce prompt.
- Interdits : aucun git merge autre que celui de l'étape 3 ; aucune fusion vers main, aucun push de la branche vers main ; jamais --force, reset --hard, stash, réécriture d'historique ni suppression de branche ; aucune modification de code ni de document hors du script de l'étape 4 ; aucune écriture ni changement de branche dans /Users/fire/code/projects/arm/mca ; aucun cluster, aucun kubectl, kiac ni sudo ; aucun secret lu ; ne lance ni bin/check_all.sh ni aucune commande de plateforme.
- Règle d'arrêt : si la réalité contredit ces étapes (tête différente, empreinte différente, conflit en plus ou en moins, script en erreur, test rouge deux fois), arrête-toi : git merge --abort si la fusion est en cours, rien n'est poussé sur la branche ; écris le constat au fil (étape 8) et pose la question au format de la skill user-arbitration, numérotée 1, 2, 3. Pas de correctif improvisé.

Vérifiable à la fin : origin/mca-340-recette-vierge sur banc-local, un commit de fusion de plus après eca7f6c, sans ligne « # » dans son message ; les tests de l'étape 6 verts ; une entrée au fil sur main ; git status --short et git log @{u}.. vides dans /tmp/mca-340-lot2 et /tmp/mca-340-lot2-fil.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi, et l'état de git dans les deux dossiers. Ne commence pas le lot 3.
```

La vérification du lot 2 se fait **par la planification elle-même**, sans prompt de supervision (décision de l'utilisateur du 12/11/2026, citée au fil : « tu le fera toi meme cette supervision ! et tu me deonnera le dernier prompt ensuite ») : mêmes contrôles qu'au §6, adaptés à la nouvelle tête, contrôle complet compris, puis cases et entrée au fil. Ensuite, un **dernier prompt** réunit les lots 3 et 4 (`plan.md` §5 et §6) : essais réels sur `mca-cluster`, validation, et fusion dans `main` sur l'accord que l'utilisateur donne en lançant ce prompt.

## 8. Dernier prompt : essais réels (lot 3), puis validation, fusion et clôture (lot 4) (ajouté le 12/11/2026)

Lot 2 vérifié par la planification le 12/11/2026 (fil, même date) : branche à `fa7dfd6`, contrôle complet vert sur cette tête. Ce prompt réunit les lots 3 et 4 (`plan.md` §5 et §6), à la demande de l'utilisateur (« tu me deonnera le dernier prompt ensuite »). Partie A : les essais réels, depuis le dossier `mca`, propriétaire d'`mca-cluster`. Partie B, seulement si la partie A est entièrement verte : la fusion dans `main`, la clôture et la suppression de la branche. L'utilisateur donne en lançant ce prompt l'accord qu'il contient, pour la reconstruction de l'image du contrôleur (`AGENTS.md` §2) comme pour la fusion.

Choix faits par la planification, relevés dans le code le 12/11/2026 :
- **Mise en service du contrôleur de la branche** : script 1 `--only controller`, puis `--reinstall-infra-repo` (`docs/manuals/administrator/controller-short-cycle.md`) ; la réinstallation garde la Pause (`plateforme_reappliquer_pause`) et compare le code du pod au dépôt. Plus de plateforme de test GitOps à retirer avant : elle l'a été le 12/11.
- **Copies du code** : une archive de réparation n'existe que le temps d'une réparation, qui demande l'IA. La preuve réelle pose donc, dans le volume d'état du contrôleur, une archive et une capture d'essai de `demo-break` et une archive témoin d'un nom voisin (`demo-break2`), que le retrait ne doit pas toucher ; le témoin est retiré à la fin (modification temporaire, notée au fil).
- **Contrôle complet de validation** : celui de la planification sur `fa7dfd6` vaut pour la fusion si `main` n'a reçu aucun code depuis `e6dbfa5` (le dernier `main` fusionné dans la branche) ; sinon l'exécuteur s'arrête avant de fusionner.

```text
Tu es l'IA d'exécution d'MCA-340 (ajouter et retirer un projet : un retrait complet, qui ne laisse rien), lots 3 et 4, les derniers. Partie A : les essais réels sur la plateforme de test mca-cluster de ce Mac. Partie B, si et seulement si toute la partie A est verte : fusion de la branche dans main, clôture du ticket, suppression de la branche. Le code est écrit, testé et validé : tu n'écris aucun code. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient. Tu réponds en français.

Dossiers : /Users/fire/code/projects/arm/mca, propriétaire d'mca-cluster (les commandes de plateforme ne marchent que depuis lui) ; /tmp pour tes relevés et pour le clone du fil en cas d'arrêt. Aucun autre agent ne travaille dans ce dossier pendant ta session.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md ; .claude/skills/cluster-health/SKILL.md ; docs/manuals/administrator/controller-short-cycle.md ; dans le dossier, sur main : issues/present/0340/issue.md, plan.md (§5 et §6), supervision.md (§8) et la fin de comments.md (entrées du 12/11/2026).

Accord de l'utilisateur : « J'autorise l'exécution des lots 3 et 4 du plan d'MCA-340, dans le dossier /Users/fire/code/projects/arm/mca : passer sur la branche mca-340-recette-vierge ; reconstruire l'image du contrôleur par bin/offline_images_download_script_kiac_mca.sh --only controller (ce qui modifie .local/offline-images/), puis la mettre en service sur mca-cluster par --reinstall-infra-repo (et --finalize s'il le demande) ; jouer sur mca-cluster les essais réels du plan : deux remises à zéro de la recette, ajout de demo-break, copies d'essai dans le volume d'état du contrôleur, retrait par --remove-project demo-break, vérifications « il ne reste rien » et --verify ; puis, si tout est vert, fusionner mca-340-recette-vierge dans main, pousser main sur banc-local, cocher les cases, clore MCA-340 et supprimer sa branche, sur banc-local et dans le dossier. Rien d'autre. »

Décisions déjà prises, à ne pas reposer :
- Le premier check-clean (inventaire avant, A3) peut dire NO-GO, code 1 : c'est un relevé de l'historique laissé par les campagnes précédentes, pas un échec.
- Les copies du code à effacer sont des fichiers d'essai que tu poses (A6) : le contrôleur n'en garde qu'au cours d'une réparation par l'IA.
- Le contrôle complet de validation est celui de la planification, sur fa7dfd6 (12/11/2026, EXIT=0, fil) : tu ne relances bin/check_all.sh que si l'étape B1 le demande.
- La date de la Pause peut changer après la réinstallation ou --verify : ce n'est pas un échec, note-la.
- Seul banc-local (http://forgejo.local/ci-admin/mca.git) sert de dépôt. Que forgejostudio ou origin (10.0.0.2) ne répondent pas n'est pas un blocage.
- Une durée, un nombre ou une ligne qui diffère légèrement de ce prompt n'est pas un échec. En sont un : un code de sortie différent, un NO-GO après une remise à zéro ou après le retrait, une copie d'essai de demo-break restée, la copie témoin effacée, un fichier modifié en trop.

Note tes relevés dans /tmp/mca-340-final-notes.txt. Chaque commande longue écrit son journal dans un fichier à toi : L=$(mktemp /tmp/mca-340-final.XXXXXX). Chaque appel au cluster passe par : k() { kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache --request-timeout=60s "$@"; } (à redéfinir dans chaque commande). Aucune commande de plateforme ne redirige MCA_ETAT_FICHIER.

PARTIE A — essais réels (lot 3)

A0. Départ, lecture seule.
   cd /Users/fire/code/projects/arm/mca ; scutil --get LocalHostName   → FastBookPro
   git branch --show-current   → main ; git status --short et git log @{u}..   → vides ; grep -c '# --- recette:' config/projects.yaml   → 0
   Bloc « santé du cluster » de la skill cluster-health   → EN PAUSE, 2 nœuds Ready, aucun pod hors Running ou Completed, applications Synced Healthy, Forgejo HTTP 200, 100 Go libres ou plus
   kiac get clusters   → mca-cluster seul ; pgrep -il omlx   → note s'il tourne (il ne sert qu'à A10)
   bin/platform_mca.sh status > /tmp/mca-340-status-avant.txt 2>&1 ; cat /tmp/mca-340-status-avant.txt   → EN PAUSE
   Si un point n'est pas conforme : arrête-toi (règle d'arrêt), sans rien changer.

A1. La branche.
   git fetch -q banc-local && git branch --list mca-340-recette-vierge   → rien
   git switch -q -c mca-340-recette-vierge --track banc-local/mca-340-recette-vierge && git rev-parse HEAD   → fa7dfd68ef4c7751bf1213c984eec5079a90000f. Sinon : git switch -q main, arrête-toi.

A2. Le contrôleur de la branche, mis en service.
   L=$(mktemp /tmp/mca-340-final.XXXXXX); bin/offline_images_download_script_kiac_mca.sh --only controller > "$L" 2>&1; echo "EXIT=$? LOG=$L"   → EXIT=0
   L=$(mktemp /tmp/mca-340-final.XXXXXX); CONFIRM_REINSTALL_INFRA=mca-cluster bin/mca-init-day0-kiac_mca.sh --reinstall-infra-repo > "$L" 2>&1; echo "EXIT=$? LOG=$L"; grep -E 'Verdict|jeton Woodpecker absent' "$L"   → EXIT=0 et « Verdict : GO »
   Si le journal contient « jeton Woodpecker absent » : bin/mca-init-day0-kiac_mca.sh --finalize   → EXIT=0 (il ne crée aucun jeton). S'il demande un jeton : arrête-toi, l'utilisateur le crée.
   bin/mca-init-day0-kiac_mca.sh --governance-status | tail -3   → « À JOUR », code 0
   k -n mca-system exec deploy/mca-controller -c controller -- python3 -c "print(open('/app/mca_controller.py').read().count('def forget_code_copies'))"   → 1 (le contrôleur en service a le code d'MCA-340)
   Si une étape échoue (« image locale obsolète » pour une autre image que le contrôleur, refus de source non poussée, NO-GO) : arrête-toi. Tu ne lances pas le script 1 complet.

A3. Inventaire avant.
   L=$(mktemp /tmp/mca-340-final.XXXXXX); bin/acceptance_mca.sh check-clean > "$L" 2>&1; echo "EXIT=$? LOG=$L"; tail -12 "$L"   → EXIT=0 avec « Verdict : GO », ou EXIT=1 avec « Verdict : NO-GO » et ses traces : note-les toutes au fil.

A4. Première remise à zéro de la recette.
   L=$(mktemp /tmp/mca-340-final.XXXXXX); CONFIRM_RECETTE=1 bin/reset_mca.sh acceptance > "$L" 2>&1; echo "EXIT=$? LOG=$L"; tail -8 "$L"   → EXIT=0
   L=$(mktemp /tmp/mca-340-final.XXXXXX); bin/acceptance_mca.sh check-clean > "$L" 2>&1; echo "EXIT=$? LOG=$L"; tail -3 "$L"   → EXIT=0 et « Verdict : GO — Forgejo, Woodpecker, SonarQube et le contrôleur ne gardent aucune trace d'une campagne précédente … »

A5. Seconde remise à zéro, juste après : les deux mêmes commandes   → EXIT=0, puis EXIT=0 et « Verdict : GO ». Note quels dépôts chaque remise à zéro a recréés (journal).

A6. Un projet de démonstration et des copies d'essai.
   L=$(mktemp /tmp/mca-340-final.XXXXXX); CONFIRM_RECETTE=1 bin/acceptance_mca.sh project add demo-break > "$L" 2>&1; echo "EXIT=$? LOG=$L"   → EXIT=0 ; grep -c '# --- recette:demo-break ---' config/projects.yaml   → 1
   Copies d'essai (modification temporaire) :
   k -n mca-system exec deploy/mca-controller -c controller -- python3 -c "import os,pathlib; s=pathlib.Path(os.environ.get('MCA_STATE_DIR','/var/mca-state')); (s/'bundles').mkdir(exist_ok=True); (s/'ui-artifacts'/'ci-admin_demo-break_1').mkdir(parents=True,exist_ok=True); [(s/p).write_bytes(b'essai MCA-340') for p in ('bundles/ci-admin_demo-break-1-000000000000.tgz','ui-artifacts/ci-admin_demo-break_1/essai.txt','bundles/ci-admin_demo-break2-1-000000000000.tgz')]; print('POSEES')"   → POSEES
   Relevé, à rejouer tel quel en A7 :
   k -n mca-system exec deploy/mca-controller -c controller -- python3 -c "import os,pathlib; s=pathlib.Path(os.environ.get('MCA_STATE_DIR','/var/mca-state')); print([p for p in ('bundles/ci-admin_demo-break-1-000000000000.tgz','ui-artifacts/ci-admin_demo-break_1','bundles/ci-admin_demo-break2-1-000000000000.tgz') if (s/p).exists()])"   → les trois chemins

A7. Le retrait par la nouvelle commande.
   L=$(mktemp /tmp/mca-340-final.XXXXXX); CONFIRM_REMOVE_PROJECT=demo-break bin/mca-init-day0-kiac_mca.sh --remove-project demo-break > "$L" 2>&1; echo "EXIT=$? LOG=$L"; grep -E 'copie\(s\) du code|GO : il ne reste rien|NO-GO' "$L"   → EXIT=0 ; « contrôleur : projet demo-break oublié (… tâche(s), N copie(s) du code effacée(s) … » avec N de 2 ou plus ; « GO : il ne reste rien du projet demo-break … »
   Le relevé de A6, rejoué   → ['bundles/ci-admin_demo-break2-1-000000000000.tgz'] seulement : les copies de demo-break sont parties, le témoin du nom voisin est resté.
   grep -c '# --- recette:' config/projects.yaml   → 0 ; git status --short   → vide
   Annulation du témoin : k -n mca-system exec deploy/mca-controller -c controller -- python3 -c "import os,pathlib; s=pathlib.Path(os.environ.get('MCA_STATE_DIR','/var/mca-state')); (s/'bundles/ci-admin_demo-break2-1-000000000000.tgz').unlink(); print('RETIRE')"   → RETIRE ; le relevé de A6   → []

A8. Inventaire après : check-clean   → EXIT=0 et « Verdict : GO ».

A9. État rendu : bin/platform_mca.sh status   → EN PAUSE. Sinon : bin/platform_mca.sh pause, puis status   → EN PAUSE.

A10. Contrôle de la plateforme : L=$(mktemp /tmp/mca-340-final.XXXXXX); bin/mca-init-day0-kiac_mca.sh --verify > "$L" 2>&1; echo "EXIT=$? LOG=$L"; tail -4 "$L"   → EXIT=0 (« ✔ VERDICT : TOUT FONCTIONNE … »), ou EXIT=3 si oMLX ne tourne pas (« les tests passent sauf oMLX ») ; EXIT=1 est un échec. Puis bin/platform_mca.sh status   → EN PAUSE (A9 sinon).

Si tout A0 à A10 est conforme, passe à la partie B. Sinon, règle d'arrêt : le dossier mca reste sur la branche mca-340-recette-vierge (c'est le code qui tourne sur la plateforme), la plateforme reste en Pause, rien n'est fusionné.

PARTIE B — validation, fusion et clôture (lot 4)

B1. La validation tient-elle ? git fetch -q banc-local ; git diff --name-only e6dbfa52224a4a137628c21c03eeed198aaf0d8e banc-local/main -- . ':(exclude)issues' | wc -l   → 0 (main n'a reçu aucun code depuis le dernier main fusionné dans la branche : le contrôle complet sur fa7dfd6 vaut pour la fusion). Sinon : arrête-toi avant de fusionner, et dis-le.

B2. La fusion.
   git switch -q main && git merge --ff-only -q banc-local/main && git rev-parse --short HEAD   → note MAIN2
   git merge --no-ff mca-340-recette-vierge -m "MCA-340 : fusion d'mca-340-recette-vierge dans main, accord du 12/11"   → aucun conflit. Un conflit : git merge --abort ; git switch -q mca-340-recette-vierge ; arrête-toi.
   git diff --stat fa7dfd68ef4c7751bf1213c984eec5079a90000f HEAD -- . ':(exclude)issues'   → rien (le code de main est exactement celui qui a été validé et essayé)
   python3 code/mca/tools/check_project_rules.py | tail -1   → CONFORMES
   git push banc-local main   → MAIN2..<ta tête>, jamais --force ; git status --short et git log @{u}..   → vides

B3. Les cases, l'étiquette et le fil, sur main, dans le dossier.
   Dans issues/present/0340/issue.md : la ligne labels devient exactement « labels: [enhancement, high priority] » ; remplace « - [ ] » par « - [x] » sur les trois lignes encore ouvertes : « Une recette part d'historiques vierges… » (preuve : A4, A5), « Tests vus échouer sans le correctif ; bin/check_all.sh vert à la validation… » (preuve : échecs vus le 08/11 au fil, contrôle complet de la planification sur fa7dfd6, B1 et B2), « Essais réels sur la plateforme de test de ce Mac… » (preuve : A2 à A10).
   grep -c '^- \[ \]' issues/present/0340/issue.md   → 0 ; git diff --numstat -- issues/present/0340/issue.md   → « 4	4	… »
   Ajoute à la fin de issues/present/0340/comments.md une entrée « ## <sortie de date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, exécution) », un paragraphe par ligne, une ligne vide entre deux paragraphes : la machine, le cluster, le commit du code lancé (fa7dfd6) ; chaque étape A0 à A10 et B1 à B2 en commande → résultat, avec ses journaux ; les traces de l'inventaire avant ; les dépôts recréés par chaque remise à zéro ; la modification temporaire (copies d'essai posées, témoin retiré) ; MAIN2 et le commit de fusion. N'écris dans ce fil aucun chemin de la forme issues/<present|past|future>/<numéro>/… : cite une issue par MCA-n et un fichier d'issue par son nom.
   python3 code/mca/tools/check_project_rules.py > /tmp/mca-340-final-regles.txt 2>&1; echo "RC=$?"   → RC=0. Ne commite que si RC vaut 0.
   git add issues/present/0340/issue.md issues/present/0340/comments.md && git commit -q -m "MCA-340 : essais réels faits, branche fusionnée, cases cochées (fil)" && git push banc-local main

B4. Le déplacement, seul dans son commit.
   git mv issues/present/0340 issues/past/0340 ; python3 code/mca/tools/check_project_rules.py | tail -1   → CONFORMES
   git commit -q -m "MCA-340 : de present à past (déplacement seul)" ; git diff --name-status HEAD~1 HEAD   → des lignes R100 seulement ; git push banc-local main

B5. La branche, supprimée.
   git merge-base --is-ancestor banc-local/mca-340-recette-vierge main && echo DANS_MAIN   → DANS_MAIN
   git push banc-local --delete mca-340-recette-vierge   → « [deleted] » ; git branch -d mca-340-recette-vierge   → « Deleted branch »

B6. Fin : git branch --show-current   → main ; git status --short et git log @{u}..   → vides ; bin/platform_mca.sh status   → EN PAUSE ; kiac get clusters   → mca-cluster seul.

Règles :
- Un sujet = un commit, première ligne de 72 caractères au plus, poussé aussitôt ; les messages sont ceux de ce prompt.
- Interdits : aucun git merge autre que celui de B2 (et l'avance simple de main en B2) ; jamais --force, reset --hard, stash ni réécriture d'historique ; aucune suppression de branche autre que celle de B5 ; aucune modification de code ; aucun RECREATE_CLUSTER, --destroy, teardown, reset platform ni reset all, kiac delete, suppression de PVC ; aucun script 1 complet ; aucune modification de .local/offline-images/ hors de A2 ; aucun jeton créé ; aucun secret lu ; aucune modification de /etc/hosts ni sudo (s'il en faut, donne la commande exacte à l'utilisateur et attends).
- Règle d'arrêt : si un résultat contredit ce prompt, arrête-toi. Ne coche aucune case, ne fusionne rien, ne supprime rien. Laisse la plateforme en Pause (bin/platform_mca.sh pause si besoin) et, si tu es en partie A, le dossier mca sur la branche mca-340-recette-vierge. Écris le constat au fil sur main dans un clone de /tmp (git clone -q --branch main http://forgejo.local/ci-admin/mca.git /tmp/mca-340-final-fil, même identité git que le dossier), commite-le seul et pousse-le, puis pose la question au format de la skill user-arbitration, numérotée 1, 2, 3. Pas de correctif improvisé.

Puis arrête-toi et rends un compte rendu en français : chaque étape et son résultat, les commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi, l'état de la plateforme et de git.
```

## 9. Reprise après l'arrêt en A4 (ajoutée le 12/11/2026)

Le dernier prompt (§8) s'est arrêté en A4 sur le profil d'essai d'MCA-367 resté dans `.local/fast.env` (`design.md` §9). A0 à A2 sont faits : le contrôleur d'MCA-340 est en service sur `mca-cluster` (image `src-8f2b3a28121d1633`), la plateforme est en Pause, le dossier `mca` est sur la branche à `fa7dfd6`. Ce prompt sert l'option 9.3.1 : il met le profil de côté, puis reprend à A3. L'utilisateur donne en le lançant l'accord qu'il contient.

```text
Tu es l'IA d'exécution d'MCA-340 (ajouter et retirer un projet : un retrait complet, qui ne laisse rien) : tu reprends les lots 3 et 4 après l'arrêt en A4. Tu mets d'abord de côté le profil d'essai d'MCA-367 resté dans le dossier, puis tu joues les étapes A3 à A10 et B1 à B6 du dernier prompt, telles quelles. Tu n'écris aucun code. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient. Tu réponds en français.

Dossiers : /Users/fire/code/projects/arm/mca, propriétaire d'mca-cluster ; /tmp pour tes relevés. Aucun autre agent n'y travaille pendant ta session.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md ; .claude/skills/cluster-health/SKILL.md ; puis, sur main (le dossier est sur la branche : lis-les par git show banc-local/main:CHEMIN après git fetch -q banc-local) : issues/present/0340/design.md (§9), issues/present/0340/supervision.md (§8 et §9) et la fin de issues/present/0340/comments.md (entrées du 12/11/2026). Le prompt du §8 est ta référence pour les étapes A3 à A10 et B1 à B6, ses décisions déjà prises, ses interdits et sa règle d'arrêt : ils valent ici à l'identique.

Accord de l'utilisateur : « J'autorise la reprise des lots 3 et 4 d'MCA-340 : mettre de côté le profil d'essai d'MCA-367 en renommant /Users/fire/code/projects/arm/mca/.local/fast.env en .local/fast.env.mca367, sans rien effacer ni lire des fichiers qu'il désigne ; puis, dans le dossier /Users/fire/code/projects/arm/mca, jouer sur mca-cluster les étapes A3 à A10 du prompt de supervision.md §8 (deux remises à zéro de la recette, ajout de demo-break, copies d'essai dans le volume d'état du contrôleur, retrait par --remove-project demo-break, vérifications « il ne reste rien » et --verify) ; puis, si tout est vert, les étapes B1 à B6 : fusionner mca-340-recette-vierge dans main, pousser main sur banc-local, cocher les cases, clore MCA-340 et supprimer sa branche, sur banc-local et dans le dossier. Le profil reste de côté à la fin. Rien d'autre. »

Note tes relevés dans /tmp/mca-340-reprise-notes.txt ; chaque commande longue écrit son journal dans un fichier à toi (L=$(mktemp /tmp/mca-340-reprise.XXXXXX)).

R0. Départ, lecture seule.
   cd /Users/fire/code/projects/arm/mca ; scutil --get LocalHostName   → FastBookPro
   git branch --show-current   → mca-340-recette-vierge ; git rev-parse HEAD   → fa7dfd68ef4c7751bf1213c984eec5079a90000f ; git status --short et git log @{u}..   → vides
   Bloc « santé du cluster » de la skill cluster-health   → EN PAUSE, 2 nœuds Ready, aucun pod hors Running ou Completed, applications Synced Healthy, Forgejo HTTP 200
   kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache --request-timeout=60s -n mca-system exec deploy/mca-controller -c controller -- python3 -c "print(open('/app/mca_controller.py').read().count('def forget_code_copies'))"   → 1
   git fetch -q banc-local ; git diff --name-only e6dbfa52224a4a137628c21c03eeed198aaf0d8e banc-local/main -- . ':(exclude)issues' | wc -l   → 0

R1. Le profil d'MCA-367, mis de côté.
   grep -c 'mca367-woodpecker-token.txt' .local/fast.env   → 1 ; test ! -e .local/fast.env.mca367 && echo LIBRE   → LIBRE. Sinon, arrête-toi.
   mv .local/fast.env .local/fast.env.mca367 && test ! -e .local/fast.env && echo PROFIL_ECARTE   → PROFIL_ECARTE
   bin/platform_mca.sh status   → EN PAUSE (même plateforme, mca-cluster)
   bin/acceptance_mca.sh gitops status --json | jq -c '.peer.state'   → "absent"
   git status --short   → vide (.local est ignoré par git)

R2. Joue les étapes A3 à A10 du prompt de supervision.md §8, dans l'ordre, avec leurs commandes et leurs résultats attendus, sans en sauter aucune. A3 refait l'inventaire avant (NO-GO avec ses traces est un relevé, pas un échec). En A10, EXIT=3 est accepté si oMLX ne tourne pas.

R3. Si A3 à A10 sont toutes conformes, joue les étapes B1 à B6 du même prompt, dans l'ordre. Dans l'entrée du fil de B3, ajoute : l'arrêt du premier passage en A4, sa cause (le profil d'MCA-367), et R0 à R1 en commande → résultat ; et la phrase « Le profil d'essai d'MCA-367 reste de côté dans .local/fast.env.mca367, à supprimer par l'utilisateur quand il le voudra. »

Règle d'arrêt (celle du §8) : si un résultat contredit ce prompt ou celui du §8, arrête-toi. Ne coche aucune case, ne fusionne rien, ne supprime rien, ne remets pas le profil en place. Laisse la plateforme en Pause et, si tu es avant B2, le dossier mca sur la branche. Écris le constat au fil sur main dans un clone de /tmp (git clone -q --branch main http://forgejo.local/ci-admin/mca.git /tmp/mca-340-reprise-fil, même identité git que le dossier), commite-le seul et pousse-le, puis pose la question au format de la skill user-arbitration, numérotée 1, 2, 3. Pas de correctif improvisé.

Puis arrête-toi et rends un compte rendu en français : chaque étape et son résultat, les commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi, l'état de la plateforme et de git.
```

## 10. Reprise après l'arrêt en A8 (ajoutée le 12/11/2026)

La reprise du §9 s'est arrêtée en A8 (fil, entrée d'exécution de 12:07) : juste après le retrait de `demo-break`, `check-clean` a dit NO-GO sur l'historique d'`apps-gitops`, alors que le §8 attendait GO. Vérifié par la supervision (fil, même date) : le code est conforme à la règle R15 et c'est l'attente du plan qui était fausse ; `plan.md` §5, point 6, est corrigé. A3 à A7 sont faits et conformes. `demo-break` est retiré, ses copies d'essai et le témoin aussi ; la plateforme est en Pause et le dossier `mca` est sur la branche, à `fa7dfd6`. Ce prompt rejoue A8 avec l'attente corrigée et ajoute A8 bis, une troisième remise à zéro qui recrée `apps-gitops` à neuf. Il joue ensuite A9 et A10, puis B1 à B6 du §8. L'utilisateur donne en le lançant l'accord qu'il contient.

```text
Tu es l'IA d'exécution d'MCA-340 (ajouter et retirer un projet : un retrait complet, qui ne laisse rien) : tu reprends les lots 3 et 4 après l'arrêt en A8. L'attente de A8 était fausse et elle est corrigée. Tu joues dans l'ordre A8 corrigé, A8 bis (une troisième remise à zéro), A9 et A10, puis B1 à B6 du dernier prompt. Tu n'écris aucun code. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient. Tu réponds en français.

Dossiers : /Users/fire/code/projects/arm/mca, propriétaire d'mca-cluster ; /tmp pour tes relevés. Aucun autre agent n'y travaille pendant ta session.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md ; .claude/skills/cluster-health/SKILL.md. Puis, sur main (le dossier est sur la branche : lis-les par git show banc-local/main:CHEMIN après git fetch -q banc-local) : issues/present/0340/plan.md (§5), issues/present/0340/supervision.md (§8, §9 et §10) et la fin de issues/present/0340/comments.md (entrées du 12/11/2026). Le prompt du §8 est ta référence pour A9, A10 et B1 à B6, pour ses décisions déjà prises, ses interdits et sa règle d'arrêt : ils valent ici à l'identique, sauf ce que ce prompt change.

Accord de l'utilisateur : « J'autorise la reprise des lots 3 et 4 d'MCA-340 après l'arrêt en A8, dans le dossier /Users/fire/code/projects/arm/mca et sur mca-cluster : l'inventaire après corrigé (check-clean, NO-GO attendu sur l'historique d'apps-gitops seulement) ; une troisième remise à zéro de la recette (CONFIRM_RECETTE=1 bin/reset_mca.sh acceptance, qui recrée apps-gitops à neuf), suivie de check-clean ; puis les étapes A9 et A10 (--verify) du prompt de supervision.md §8. Ensuite, si tout est vert, les étapes B1 à B6 : fusionner mca-340-recette-vierge dans main, pousser main sur banc-local, cocher les cases, clore MCA-340 et supprimer sa branche, sur banc-local et dans le dossier. Le profil d'MCA-367 reste de côté. Rien d'autre. »

Décisions déjà prises, à ne pas reposer :
- Juste après l'ajout puis le retrait d'un projet de recette, check-clean dit NO-GO (code 1) sur l'historique d'apps-gitops : c'est voulu. Ce dépôt est partagé par tous les projets, et la règle R15 n'efface l'historique qu'à la remise à zéro de la recette. Ce NO-GO n'est pas un échec.
- Dans la ligne « N commits antérieurs (au-delà du commit de départ) », N compte aussi le commit de départ : 5 = le commit d'installation du 10/11 et les 4 commits des deux cycles ajout puis retrait de demo-break. La formulation est notée au fil ; elle n'est pas corrigée dans ce ticket.
- Le premier ajout de demo-break en échec (A6, synchronisation d'Argo CD) ne s'est pas reproduit au second essai : il n'est pas à rejouer.
- Celles du §8 valent toujours : le contrôle complet de validation est celui de la planification sur fa7dfd6 (B1) ; la date de la Pause peut changer ; seul banc-local sert de dépôt ; une durée, un nombre ou une ligne qui diffère légèrement n'est pas un échec.

Note tes relevés dans /tmp/mca-340-reprise2-notes.txt. Chaque commande longue écrit son journal dans un fichier à toi : L=$(mktemp /tmp/mca-340-reprise2.XXXXXX). Chaque appel au cluster passe par k() { kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache --request-timeout=60s "$@"; }, à redéfinir dans chaque commande. Aucune commande de plateforme ne redirige MCA_ETAT_FICHIER.

Relevé d'apps-gitops, en lecture seule, dans le pod de Forgejo (il sert en A8 et en A8 bis) :
   FP=$(k -n forgejo get pods -o name | grep -E '^pod/forgejo-' | head -1); k -n forgejo exec "$FP" -c forgejo -- sh -c 'G=/data/git/gitea-repositories/ci-admin/apps-gitops.git; git --git-dir=$G log main --format="%h %cI %s"; echo "fichiers: $(git --git-dir=$G ls-tree -r --name-only main | wc -l)"; echo "chemins demo-break: $(git --git-dir=$G ls-tree -r --name-only main | grep -c demo-break)"'

R0. Départ, en lecture seule.
   cd /Users/fire/code/projects/arm/mca ; scutil --get LocalHostName   → FastBookPro
   git branch --show-current   → mca-340-recette-vierge ; git rev-parse HEAD   → fa7dfd68ef4c7751bf1213c984eec5079a90000f ; git status --short et git log @{u}..   → vides ; grep -c '# --- recette:' config/projects.yaml   → 0
   test ! -e .local/fast.env && test -e .local/fast.env.mca367 && echo PROFIL_DE_COTE   → PROFIL_DE_COTE
   Bloc « santé du cluster » de la skill cluster-health   → EN PAUSE, 2 nœuds Ready, aucun pod hors Running ou Completed, applications Synced Healthy, Forgejo HTTP 200
   k -n mca-system exec deploy/mca-controller -c controller -- python3 -c "print(open('/app/mca_controller.py').read().count('def forget_code_copies'))"   → 1
   git fetch -q banc-local ; git diff --name-only e6dbfa52224a4a137628c21c03eeed198aaf0d8e banc-local/main -- . ':(exclude)issues' | wc -l   → 0
   Si un point n'est pas conforme : arrête-toi, sans rien changer.

A8 (corrigé). L'inventaire après le retrait.
   L=$(mktemp /tmp/mca-340-reprise2.XXXXXX); bin/acceptance_mca.sh check-clean > "$L" 2>&1; echo "EXIT=$? LOG=$L"; grep -E '✗|Verdict' "$L"
   → EXIT=1 et « Verdict : NO-GO — 2 trace(s) … ». Exactement deux lignes « ✗ », toutes deux sur ci-admin/apps-gitops : « N commits antérieurs (au-delà du commit de départ) » et « M pipeline(s) Woodpecker antérieur(s) ». Sont des échecs : une ligne « ✗ » sur un autre dépôt, sur demo-break, sur SonarQube, sur le fil d'activité ou sur le contrôleur ; ou EXIT=0.
   Le relevé d'apps-gitops   → le commit de départ du 10/11, puis les commits « recette(demo-break): … » ; note le nombre de fichiers ; « chemins demo-break: 0 ». Un chemin demo-break restant est un échec.

A8 bis. Troisième remise à zéro : la plateforme rendue vierge après la campagne.
   L=$(mktemp /tmp/mca-340-reprise2.XXXXXX); CONFIRM_RECETTE=1 bin/reset_mca.sh acceptance > "$L" 2>&1; echo "EXIT=$? LOG=$L"; grep -E 'apps-gitops|recréé|Verdict' "$L"
   → EXIT=0 ; une ligne « apps-gitops : historique (…) → recréé à neuf », puis « dépôt ci-admin/apps-gitops recréé : un seul commit, même contenu, même visibilité, même description » ; « Verdict : GO ». Note quels autres dépôts ont été recréés.
   L=$(mktemp /tmp/mca-340-reprise2.XXXXXX); bin/acceptance_mca.sh check-clean > "$L" 2>&1; echo "EXIT=$? LOG=$L"; tail -3 "$L"   → EXIT=0 et « Verdict : GO »
   Le relevé d'apps-gitops   → un seul commit (« mca: dépôt recréé à neuf par la remise à zéro de la recette … ») ; le même nombre de fichiers qu'en A8 ; « chemins demo-break: 0 »
   k -n argocd get applications --no-headers   → toutes Synced Healthy. Sinon, relève-les toutes les 30 secondes pendant 5 minutes au plus ; au-delà, règle d'arrêt.
   git status --short   → vide ; grep -c '# --- recette:' config/projects.yaml   → 0

A9 et A10 : celles du §8, telles quelles.

Si R0 à A10 sont toutes conformes, joue les étapes B1 à B6 du §8, dans l'ordre, avec ces changements en B3 :
- les preuves des cases : « Une recette part d'historiques vierges… », A4, A5 et A8 bis ; « Tests vus échouer… », celles du §8 ; « Essais réels… », A2 à A10, A8 corrigé et A8 bis compris ;
- l'entrée du fil ajoute : les trois arrêts et leur cause (A4 : le profil d'MCA-367 ; A6 : le premier ajout de demo-break en échec, non reproduit ; A8 : l'attente du plan, corrigée) ; R0 et R1 du §9 et R0 du §10, en commande → résultat ; les deux relevés d'apps-gitops ; la phrase « Le profil d'essai d'MCA-367 reste de côté dans .local/fast.env.mca367, à supprimer par l'utilisateur quand il le voudra. »

Règle d'arrêt (celle du §8) : si un résultat contredit ce prompt ou celui du §8, arrête-toi. Ne coche aucune case, ne fusionne rien, ne supprime rien et ne remets pas le profil en place. Laisse la plateforme en Pause et, si tu es avant B2, le dossier mca sur la branche. Écris le constat au fil sur main dans un clone de /tmp (git clone -q --branch main http://forgejo.local/ci-admin/mca.git /tmp/mca-340-reprise2-fil, même identité git que le dossier), commite-le seul et pousse-le, puis pose la question au format de la skill user-arbitration, numérotée 1, 2, 3. Pas de correctif improvisé.

Puis arrête-toi et rends un compte rendu en français : chaque étape et son résultat, les commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi, l'état de la plateforme et de git.
```
