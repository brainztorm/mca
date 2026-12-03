# Superviser MCA-352 : confier le lot, puis vérifier le travail rendu

Ce document permet au superviseur de faire exécuter `plan.md` en un seul lot, puis de le vérifier lui-même. Il contient le prompt du
lot et les contrôles que le superviseur rejoue sans croire le compte rendu ; le quoi-faire est dans `plan.md`, qui n'est pas recopié
ici. Comme le plan, il n'est pas un feu vert (`AGENTS.md`, règles n° 1 à 3).

---

## 1. Avant de commencer

### 1.1 Ce qu'il faut

- **L'accord de l'utilisateur pour réaliser MCA-352**, cité mot pour mot dans le fil (`PROJECT_RULES.md` §4.1).
- **La façon de confier** : comme pour MCA-351, l'utilisateur donne lui-même le prompt à une session Sonnet qu'il ouvre dans
  `/tmp/mca352-execution` (`cd /tmp/mca352-execution && claude --model sonnet`) ; aucune orchestration. Un sous-agent n'est lancé
  que sur sa demande explicite (`AGENTS.md`, règle n° 2).
- **Le superviseur** est la session Opus de `/Users/fire/code/projects/arm/mca` : il prépare le clone (§1.3), fait les gestes de
  suivi (§1.4), donne le prompt, vérifie le lot (§3), écrit son entrée dans le fil, rend compte. Il n'écrit pas de code, ne fusionne
  pas, ne lit aucun secret, et ne travaille jamais dans `/tmp/mca352-execution` pendant qu'un agent y travaille (MCA-324).

### 1.2 Quand

L'essai réel du lot lance `--verify`, qui démarre une plateforme arrêtée : le lot ne commence pas pendant le lot B d'MCA-351
(plateforme arrêtée puis redémarrée). Avant ou après, au choix de l'utilisateur.

### 1.3 Le clone de l'agent d'exécution (préparé par le superviseur)

```bash
rm -rf /tmp/mca352-execution
git clone -q forgejostudio:fire/mca.git /tmp/mca352-execution
cd /tmp/mca352-execution && git switch -q mca-352-verdict-verify && git log -1 --oneline
mkdir -p .local/offline-images && ln -sfn /Users/fire/code/projects/arm/mca/.local/venv-console .local/venv-console
for F in versions.lock docker.io_local_mca-controller_v1.tar docker.io_local_mca-ci-tools_v1.tar docker.io_local_mca-repair-node_v1.tar docker.io_library_alpine_3.19.1.tar; do
  cp -p "/Users/fire/code/projects/arm/mca/.local/offline-images/$F" .local/offline-images/
done
```

- Le lien vers l'environnement de la console sert au contrôle complet (sans lui : « tests d'écran SAUTÉS »).
- Les copies du cache d'images (jamais le cache lui-même, qui n'est pas modifié) : l'archive d'`alpine` sert à l'essai du registre
  de `--verify` ; les quatre autres fichiers évitent l'échec du contrôle des archives locales
  (`code/tests/test_download_script_helpers.sh`), qui vérifie toutes les archives dès que le dossier du cache existe.
- Contrôle complet dans un clone :
  `L=$(mktemp /tmp/check.XXXXXX); bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran |SAUT" "$L"`.
  Attendu : `EXIT=0`, « TOUS LES CONTRÔLES SONT VERTS », deux lignes `Ran N tests` suivies de `OK`, aucune ligne « SAUTÉS ».
- Le superviseur vérifie depuis son propre clone, préparé de la même façon : `/tmp/mca352-supervision`.

### 1.4 Gestes de suivi avant le lot (superviseur)

Chacun dans son commit, poussé aussitôt, contrôle des règles `python3 code/mca/tools/check_project_rules.py` → « CONFORMES » :

1. accord cité mot pour mot dans le fil, étiquette `question` retirée : `MCA-352 : accord de l'utilisateur, étiquette question retirée` ;
2. dossier de l'issue déplacé de `future/` à `present/`, rien d'autre dans ce commit : `MCA-352 : issue déplacée de future/ à present/` ;
3. étiquette `in progress` : `MCA-352 : étiquette in progress`.

Puis noter la tête de la branche, **B0** : `git rev-parse --short origin/mca-352-verdict-verify`.

---

## 2. Entrée de supervision dans le fil

Après le lot vérifié, depuis le clone du superviseur : titre `## AAAA-MM-JJ HH:MM — Claude (Opus 5.5, supervision)` ; un paragraphe
par ligne ; chaque contrôle du §3 en commande → résultat ; contrôle des règles → « CONFORMES » ; commit
`MCA-352 : supervision du lot, vérifié` (ou `…, écart constaté`), poussé aussitôt. Si le lot échoue à la vérification : constat dans
le fil, question à l'utilisateur au format de la skill `user-arbitration` ; rien n'est relancé sans son accord.

---

## 3. Le lot : prompt, puis vérification du superviseur

**Prérequis vérifiés par le superviseur** : gestes du §1.4 faits et poussés ; `/tmp/mca352-execution` préparé et à jour sur B0 ;
le lot B d'MCA-351 n'est pas en cours ; `bin/platform_mca.sh status` → « EN PAUSE » ou « EN PRODUCTION ».

**Prompt** (l'utilisateur ouvre la session : `cd /tmp/mca352-execution && claude --model sonnet`, puis colle ce texte)

```text
Tu es Claude Sonnet 5.5, IA d'exécution d'MCA-352 (la fin de --verify ne dit pas clairement si la plateforme marche). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow.

Dossier : /tmp/mca352-execution, branche mca-352-verdict-verify. Tu ne lis et n'écris que dans ce dossier et dans /tmp ; jamais dans /Users/fire/code/projects/arm/mca, ni dans arm/3/mca, ni dans mca_test. Seule exception : l'environnement de la console, relié par .local/venv-console, dont se servent les tests. Commence par : cd /tmp/mca352-execution && git status --short (vide attendu) puis git pull --ff-only, puis git rev-parse HEAD : note cette valeur, BASE. Chaque commande Bash est un nouveau shell : dans les commandes suivantes, remplace $BASE par la valeur notée.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md ; issues/present/0352/plan.md ; issues/present/0352/design.md (§2 à §5).

Accord de l'utilisateur : « J'autorise l'exécution du lot du plan d'MCA-352 (verdict clair à la fin de --verify : tests, message, documentation, essai réel), et rien d'autre. »

Ce que tu fais, dans l'ordre :
1. Les tests d'abord (plan.md §2.1) : le bloc « verdict de --verify (MCA-352) » de code/tests/test_day0_generation.sh, avec ses cinq cas, les textes au caractère près.
2. La preuve que les cas 1 à 3 échouent avec l'ancien script :
   rm -rf /tmp/mca352-ancien && mkdir /tmp/mca352-ancien && git archive "$BASE" | tar -x -C /tmp/mca352-ancien && cp code/tests/test_day0_generation.sh /tmp/mca352-ancien/code/tests/ && bash /tmp/mca352-ancien/code/tests/test_day0_generation.sh > /tmp/mca352-ancien.log 2>&1; echo "EXIT=$?"; grep '^  KO' /tmp/mca352-ancien.log; tail -1 /tmp/mca352-ancien.log
   Attendu : EXIT=1 ; des lignes KO pour les cas 1, 2 et 3, et pour eux seuls ; « ÉCHEC » à la fin.
3. Le code (plan.md §2.2) : la fin de print_summary dans bin/mca-init-day0-kiac_mca.sh. Rien d'autre.
4. bash code/tests/test_day0_generation.sh | tail -1 → « TOUS LES CONTRÔLES DE GÉNÉRATION RÉUSSISSENT ». Pendant le travail : bin/check_all.sh --cible (il ne vaut jamais pour un commit).
5. Les documents (plan.md §2.3) : docs/manuals/commands/all-commands.md §2.3 ; puis la skill doc-check pour le reste.
6. Juste avant le commit, le contrôle complet :
   L=$(mktemp /tmp/check.XXXXXX); bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran |SAUT" "$L"
   Attendu : EXIT=0, « TOUS LES CONTRÔLES SONT VERTS », deux lignes Ran N tests suivies de OK, aucune ligne « SAUTÉS ».
7. Un commit, poussé aussitôt : « MCA-352 : verdict clair à la fin de --verify ». Fichiers : code/tests/test_day0_generation.sh, bin/mca-init-day0-kiac_mca.sh, docs/manuals/commands/all-commands.md, et ceux que doc-check a trouvés.
8. L'essai réel (plan.md §2.5) : d'abord bin/platform_mca.sh status → « EN PAUSE » ou « EN PRODUCTION », sinon arrête-toi et dis-le (--verify démarrerait une plateforme arrêtée). Puis :
   bin/mca-init-day0-kiac_mca.sh --verify > /tmp/mca352-verify.log 2>&1; echo "EXIT=$?"; tail -4 /tmp/mca352-verify.log
   Attendu : le verdict est la dernière chose affichée ; ✔ si EXIT=0, ✗ si EXIT=1 ; ses nombres égalent ceux des lignes « - » des rubriques TESTÉ, EN ATTENTE D'AMORÇAGE et ÉCHECS / NON CONCLUANT du journal (compte-les). Un contrôle qui échoue parce que ce clone n'a ni les secrets ni le jeton Woodpecker de l'installation se décrit dans le fil : pas de correctif.
9. Une entrée à la fin de issues/present/0352/comments.md, titre « ## AAAA-MM-JJ HH:MM — Claude (Sonnet 5.5, exécution) », un paragraphe par ligne : BASE, les lignes KO de l'ancien script, le verdict du test, la dernière ligne du contrôle complet, le commit, l'essai réel (EXIT, les 4 dernières lignes, les nombres comptés), chaque fichier modifié et pourquoi. Puis python3 code/mca/tools/check_project_rules.py → « CONFORMES ». Commit « MCA-352 : lot fait, preuves dans le fil », poussé aussitôt.

Règles :
- Jamais de fusion, de stash, de reset --hard, de push --force, de réécriture d'historique.
- Sur le cluster, seul --verify (étape 8) ; aucun autre geste. Ne lis aucun secret.
- Ne modifie ni les contrôles, ni l'ordre ou le texte des rubriques du résumé, ni le code de sortie, ni les autres modes, ni la console.
- Si la réalité contredit le plan : arrête-toi, écris le constat dans le fil, et pose la question au format de la skill user-arbitration (numérotée 1, 2, 3). Pas de correctif improvisé.

Vérifiable à la fin : deux commits poussés sur origin/mca-352-verdict-verify ; test_day0_generation.sh vert ; contrôle complet vert ; les KO des cas 1 à 3 sur l'ancien script et l'essai réel, notés dans le fil.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi.
```

**Vérification du superviseur** (dans `/tmp/mca352-supervision`, à jour ; remplacer B0 par sa valeur)

1. `git log --oneline B0..origin/mca-352-verdict-verify` → exactement deux commits : « MCA-352 : verdict clair à la fin de
   --verify » puis « MCA-352 : lot fait, preuves dans le fil ».
2. `git diff --stat B0..HEAD` → `bin/mca-init-day0-kiac_mca.sh`, `code/tests/test_day0_generation.sh`,
   `docs/manuals/commands/all-commands.md`, le `comments.md` de l'issue ; tout autre fichier est justifié dans le fil.
3. `git diff B0..HEAD -- bin/mca-init-day0-kiac_mca.sh` lu en entier : seule la fin de `print_summary` change, conforme à
   `plan.md` §2.2.
4. `git diff B0..HEAD -- code/mca/console/` → vide.
5. Preuve rejouée sur l'ancien script :
   ```bash
   rm -rf /tmp/mca352-ancien-sup && mkdir /tmp/mca352-ancien-sup && git archive B0 | tar -x -C /tmp/mca352-ancien-sup && cp code/tests/test_day0_generation.sh /tmp/mca352-ancien-sup/code/tests/ && bash /tmp/mca352-ancien-sup/code/tests/test_day0_generation.sh > /tmp/mca352-ancien-sup.log 2>&1; echo "EXIT=$?"; grep '^  KO' /tmp/mca352-ancien-sup.log; tail -1 /tmp/mca352-ancien-sup.log
   ```
   → `EXIT=1` ; des lignes KO pour les cas 1, 2 et 3, et pour eux seuls ; `ÉCHEC` à la fin.
6. `bash code/tests/test_day0_generation.sh | tail -1` → « TOUS LES CONTRÔLES DE GÉNÉRATION RÉUSSISSENT ».
7. Contrôle complet (§1.3) → `EXIT=0`, « TOUS LES CONTRÔLES SONT VERTS », deux `Ran N tests` suivis de `OK`, aucun « SAUTÉS ».
8. `tail -4 /tmp/mca352-verify.log` et la ligne `EXIT=` notée dans le fil : verdict en dernier, ✔ avec le code 0 ou ✗ avec le code 1 ;
   les nombres recomptés dans le journal.
9. `bin/platform_mca.sh status` → l'état d'avant le lot.
10. `python3 code/mca/tools/check_project_rules.py | tail -1` → « CONFORMES » ; l'entrée du lot est dans le fil.

---

## 4. Fin

1. Cases d'« Attendu » cochées une à une, chacune avec la preuve du fil : `MCA-352 : cases d'Attendu cochées, preuves dans le fil`.
2. Étiquette `in progress` retirée : `MCA-352 : étiquette in progress retirée`.
3. Dossier de l'issue déplacé de `present/` à `past/`, rien d'autre dans ce commit : `MCA-352 : déplacée dans past/ (terminée)`.
   Contrôle des règles → « CONFORMES » après chacun ; tous poussés aussitôt.
4. Compte rendu à l'utilisateur, puis fusion **proposée, jamais lancée** sans son accord explicite :
   ```bash
   cd /Users/fire/code/projects/arm/mca && git switch main && git pull --ff-only && git merge --no-ff mca-352-verdict-verify -m "MCA-352 : fusion de mca-352-verdict-verify dans main" && git push
   ```
   La branche n'est supprimée qu'ensuite, sur son accord.
5. Ménage : `rm -rf /tmp/mca352-execution /tmp/mca352-supervision /tmp/mca352-ancien /tmp/mca352-ancien-sup /tmp/mca352-verify.log`
   (copies du cache et lien vers l'environnement de la console compris ; leurs originaux ne sont pas touchés).
