# Superviser MCA-383 : confier chaque lot, puis vérifier le travail rendu

Ce guide dit qui fait quoi, dans quel ordre et comment on vérifie l’implémentation d’MCA-383 (corriger le refus de désinstallation quand l’API est indisponible et le reçu absent). `plan.md` dit quoi faire ; ce document y renvoie sans le recopier. Ni l’un ni l’autre n’est un feu vert (`AGENTS.md`, règles n° 1 à 3).

## 1. Avant de commencer

### 1.1 Ce qu’il faut pour superviser

- L’accord explicite de l’utilisateur pour exécuter le plan publié, écrit dans son message de lancement. Sans lui, rien n’est confié et rien n’est modifié.
- Pour confier un lot à un sous-agent : son accord explicite d’orchestration pour ce ticket (`AGENTS.md`, règle n° 2). Les outils `Agent` et `Workflow` demandent aussi son accord à l’écran (`.claude/settings.json`). Sans cet accord, chaque lot se joue dans une session d’exécution ouverte par l’utilisateur, en y collant le prompt.
- Le passage du ticket de `issues/future/` vers `issues/present/` : uniquement sur son accord explicite, cité mot pour mot dans `comments.md`, dans un commit dédié qui ne fait que déplacer (`PROJECT_RULES.md` §4.1).

### 1.2 Exemple de message de lancement

```text
J'autorise le passage d'MCA-383 dans present et l'exécution du lot 1 du plan publié (code, tests et documentation). Orchestration OK pour ce ticket. Arrête-toi après la vérification du lot 1 : le lot 2 (essai réel sur MacStudio2) attendra mon feu vert explicite, et aucune fusion sans mon accord.
```

Un texte d’exemple n’est pas un accord : seule la parole de l’utilisateur compte.

### 1.3 Ce que le superviseur fait et ne fait pas

- **Il fait :** déplacer le ticket dans `present/` (sur accord) et poser l’étiquette `in progress`, confier un lot à la fois, vérifier chaque lot par ses propres commandes, écrire son constat dans `comments.md` sur `main`, rendre compte.
- **Il ne fait pas :** coder, corriger silencieusement un défaut majeur hors lot, fusionner (`git merge`), installer un logiciel, lire un secret, créer une issue, croire un compte rendu sans l’avoir vérifié.

### 1.4 Les dossiers du superviseur

Deux clones isolés dans `/tmp`, jamais le dossier d’un autre agent (MCA-324) :

```bash
mca383_supervision=$(mktemp -d /tmp/mca383-supervision.XXXXXX)
git clone --quiet https://github.com/brainztorm/mca.git "$mca383_supervision/suivi"
git clone --quiet https://github.com/brainztorm/mca.git "$mca383_supervision/verification"
git -C "$mca383_supervision/suivi" ls-files 'issues/*/0383/issue.md'
```

Avant chaque vérification, dans le clone `verification` (la dernière ligne doit rendre le SHA exact annoncé par l’exécutant) :

```bash
git fetch origin
git switch --detach origin/mca-383-teardown-ownership-inventory
git rev-parse HEAD
```

## 2. Comment confier un lot

| Lot | Objet | Gestes de l’utilisateur | Durée indicative | Façon de confier |
|---|---|---|---|---|
| 1 | Code (`platform_folder.sh`, `teardown_mca.sh`, `mca-init-day0-kiac_mca.sh`), tests automatisés et documentation (`plan.md` §3) | Aucun | 45 à 90 min | Sous-agent, ou session d’exécution |
| 2 | Preuve réelle sur `MacStudio2` (nettoyage résiduel de `mca-cluster-context` en préservant `mca-studio2`) et remise à l’état initial du moteur (`plan.md` §4) | Aucun prévu (mot de passe Mac non demandé en mode résiduel protégé) | 10 à 15 min | Session d’exécution sur `MacStudio2` après vérification du lot 1 et accord explicite pour le lot 2 |

Un seul lot à la fois, dans l’ordre. Le prompt se donne tel quel. Si un lot échoue à la vérification ou rencontre un écart hors décisions actées, on s’arrête et on pose la question au format de la skill `user-arbitration`.

## 3. L’entrée de supervision dans le fil, après chaque lot vérifié

Dans le clone `suivi`, sur `main`, après `git pull --ff-only` : ajouter une entrée à la fin de `comments.md`, titre `## AAAA-MM-JJ HH:MM — Nom (modèle, supervision)`, un paragraphe par ligne, donnant le lot, le SHA complet, chaque contrôle sous la forme commande → résultat, et la suite. Puis vérifier `python3 code/mca/tools/check_project_rules.py | grep -q CONFORMES`, commiter (`MCA-383 : …`, 72 caractères au plus) et pousser.

## 4. Lot 1 — Code, tests automatisés et documentation

**Prérequis vérifiés par le superviseur :**
- Ticket déplacé dans `present/` avec l’étiquette `in progress`.
- `git ls-remote --heads origin mca-383-teardown-ownership-inventory` : si la branche existe déjà, lire son historique et le fil avant de confier (reprise).
- Aucun blocage ouvert dans `comments.md`.

**Prompt complet à confier :**

```text
Tu es l'IA d'exécution d'MCA-383 (Corriger le refus de désinstallation quand l’API est indisponible et le reçu absent). Tu fais seulement le lot 1. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dans ton propre espace, crée deux clones privés (en reprise de ta propre session, réutilise-les après git status --short et git pull --ff-only) :
  mca383_espace=$(mktemp -d /tmp/mca383-exec.XXXXXX)
  git clone --quiet https://github.com/brainztorm/mca.git "$mca383_espace/suivi"
  git clone --quiet https://github.com/brainztorm/mca.git "$mca383_espace/code"
  git -C "$mca383_espace/suivi" ls-files 'issues/*/0383/issue.md'
Le clone suivi reste sur main : tu y lis la fiche et tu y écris le fil. Dans le clone code : si origin/mca-383-teardown-ownership-inventory existe, suis cette branche ; sinon git switch --create mca-383-teardown-ownership-inventory origin/main puis git push -u origin mca-383-teardown-ownership-inventory. Le code, les tests et les documents de référence vont sur cette branche, jamais sur main. Tu ne lis et n'écris que dans ces deux clones et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md (pièges bash 3.2 et tests) ; dans le dossier de la fiche MCA-383, issue.md, comments.md, research.md, design.md et plan.md.

Accord de l'utilisateur : « J'autorise l'exécution du lot 1 du plan d'MCA-383 (code, tests automatisés et documentation), et rien d'autre. »

Travail, dans cet ordre, depuis le clone code :
1. Écris d'abord tous les nouveaux tests de plan.md §3.4 dans code/tests/test_platform_owner.sh et code/tests/test_confirmations_destruction.sh.
2. Lance bash code/tests/test_platform_owner.sh et bash code/tests/test_confirmations_destruction.sh : les nouveaux tests doivent échouer sans le code. Consigne les échecs dans /tmp/mca383-lot1-notes.txt. Un test qui réussit sans le code ne prouve rien : corrige le test, pas le plan.
3. Applique plan.md §3.1 (code/mca/tools/platform_folder.sh), §3.2 (bin/teardown_mca.sh) et §3.3 (bin/mca-init-day0-kiac_mca.sh) en respectant strictement bash 3.2 (local séparé des substitutions de commande, trap - ERR dans les substitutions pouvant échouer, aucun tableau associatif).
4. Lance les six contrôles de plan.md §3.4 :
   - bash code/tests/test_platform_owner.sh
   - bash code/tests/test_platform_folder.sh
   - bash code/tests/test_confirmations_destruction.sh
   - bash code/tests/test_gitops_remove.sh
   - shellcheck code/mca/tools/platform_folder.sh bin/teardown_mca.sh bin/mca-init-day0-kiac_mca.sh code/tests/test_platform_owner.sh code/tests/test_confirmations_destruction.sh
   - python3 code/mca/tools/check_project_rules.py
   Tous doivent être verts, shellcheck sans avertissement, check_project_rules.py affichant CONFORMES.
5. Mets à jour la documentation de plan.md §3.5 : docs/manuals/administrator/teardown.md et docs/manuals/commands/all-commands.md (§2.9 et §5.1 uniquement, sans modifier les tableaux de commandes).
6. Vérifie git diff --stat origin/main...HEAD : seuls les sept fichiers listés dans plan.md §2 doivent apparaître.

Fichiers de ce lot uniquement : code/mca/tools/platform_folder.sh, bin/teardown_mca.sh, bin/mca-init-day0-kiac_mca.sh, code/tests/test_platform_owner.sh, code/tests/test_confirmations_destruction.sh, docs/manuals/administrator/teardown.md, docs/manuals/commands/all-commands.md.

Règles :
- Un sujet réglé et vérifié = un commit « MCA-383 : ... » de 72 caractères au plus sur la branche mca-383-teardown-ownership-inventory, poussé aussitôt.
- À la fin comme à tout arrêt : commit et push avant de rendre la main, y compris le non vérifié (commit « MCA-383 : WIP, non validé : ... » sur la branche, jamais sur main) ; git status --short et git log @{u}.. vides dans les deux clones, dits dans le compte rendu (AGENTS.md §1).
- Aucun contrôle complet bin/check_all.sh dans ce lot : le superviseur le lance une fois à la validation du ticket avant fusion (AGENTS.md §3). Seuls les contrôles touchés listés ci-dessus sont lancés.
- Interdits : fusion, toute commande sur un vrai cluster ou sur container/kiac réels du Mac, lecture de secret, test assoupli, shellcheck neutralisé, modification d'un fichier hors de la liste.
- Le fil s'écrit une seule fois, à la fin du lot ou à tout arrêt, dans le clone suivi sur main après git pull --ff-only : titre « ## <sortie de date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, exécution) », un paragraphe par ligne, commande → résultat. Puis python3 code/mca/tools/check_project_rules.py | grep -q CONFORMES, commit « MCA-383 : noter le lot 1 au fil » et push.
- Si la réalité contredit le plan : arrête-toi, écris le constat dans le fil et pose la question au format de la skill user-arbitration (numérotée 1, 2, 3). Pas de correctif improvisé.

Vérifiable à la fin : commits poussés sur origin/mca-383-teardown-ownership-inventory ne touchant que les sept fichiers ; les six contrôles verts ; une entrée au fil sur main ; git status --short et git log @{u}.. vides dans les deux clones.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot 2.
```

**Vérification du superviseur** (dans le clone `verification` à la tête d’`origin/mca-383-teardown-ownership-inventory`) :

1. `git diff --stat origin/main...HEAD` → uniquement les 7 fichiers de `plan.md` §2.
2. Les 6 contrôles de `plan.md` §3.4 → tous verts (`shellcheck` sans message, `check_project_rules.py` affiche `CONFORMES`).
3. Preuve que les nouveaux tests échouent sans le code, dans une copie jetable (sans `stash` ni `checkout` dans le clone) :
   ```bash
   D=$(mktemp -d /tmp/mca383-sans-code.XXXXXX) && cp -R bin code config "$D/"
   git show origin/main:code/mca/tools/platform_folder.sh > "$D/code/mca/tools/platform_folder.sh"
   git show origin/main:bin/teardown_mca.sh > "$D/bin/teardown_mca.sh"
   git show origin/main:bin/mca-init-day0-kiac_mca.sh > "$D/bin/mca-init-day0-kiac_mca.sh"
   bash "$D/code/tests/test_platform_owner.sh"; echo "OWNER_RC=$?"
   bash "$D/code/tests/test_confirmations_destruction.sh"; echo "DESTR_RC=$?"
   rm -rf "$D"
   ```
   Attendu : `OWNER_RC` non nul et `DESTR_RC` non nul sur les seuls cas ajoutés.
4. `git diff origin/main...HEAD -- docs/manuals/commands/all-commands.md` → seuls §2.9 et §5.1 ont changé, aucun tableau de commandes altéré.
5. `python3 -m unittest discover -s code/tests -p 'test_console_catalogue.py'` → vert (garantit la compatibilité d’`all-commands.md` avec la console).

## 5. Lot 2 — Preuve réelle encadrée sur MacStudio2

**Prérequis vérifiés par le superviseur :**
- Lot 1 validé au fil sur `main`.
- Accord explicite de l’utilisateur pour exécuter le lot 2 sur `MacStudio2` (démarrage temporaire du moteur `container`, nettoyage résiduel de `mca-cluster-context` dans `/Users/fire/code/projects/arm/mca`, remise à l’arrêt du moteur en fin d’essai).

**Prompt complet à confier (session sur MacStudio2) :**

```text
Tu es l'IA d'exécution d'MCA-383 (Corriger le refus de désinstallation quand l’API est indisponible et le reçu absent). Tu fais seulement le lot 2 (preuve réelle sur MacStudio2). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier cible du banc : /Users/fire/code/projects/arm/mca (pour la preuve réelle) et un clone suivi dans /tmp (pour écrire le fil sur main) :
  mca383_suivi=$(mktemp -d /tmp/mca383-suivi.XXXXXX)
  git clone --quiet https://github.com/brainztorm/mca.git "$mca383_suivi/suivi"
Ne modifie pas le code : tu exécutes la version testée depuis la branche origin/mca-383-teardown-ownership-inventory dans un clone jetable /tmp/mca383-banc ou après bascule autorisée, sans rien laisser de sale dans /Users/fire/code/projects/arm/mca.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; dans le dossier de la fiche MCA-383, issue.md, comments.md et plan.md §4.

Accord de l'utilisateur : « J'autorise l'exécution du lot 2 du plan d'MCA-383 sur MacStudio2 (essai réel de nettoyage résiduel de mca-cluster-context avec préservation de mca-studio2 et remise à l'arrêt du moteur container), et rien d'autre. »

Étapes, dans cet ordre :
1. Relever l'état initial (sans jamais lire de secret) :
   - scutil --get LocalHostName
   - git -C /Users/fire/code/projects/arm/mca rev-parse HEAD
   - kubectl config get-contexts -o name
   - grep '\.local' /etc/hosts
   - test -s ~/.omlx/api_key && echo present || echo absent
   - container system status; echo "CONTAINER_RC=$?"
2. Exécuter bin/teardown_mca.sh --check depuis la version corrigée ciblant /Users/fire/code/projects/arm/mca : vérifier code 0 et que container reste arrêté.
3. Exécuter CONFIRM_DESTROY=mca-cluster bin/teardown_mca.sh --purge-images depuis la version corrigée : vérifier code 0, démarrage du moteur pour l'inventaire, détection du mode résiduel protégé nommant mca-studio2, retrait de mca-cluster-context, conservation de /etc/hosts, de ~/.omlx/api_key et des images du moteur.
4. Relever l'état après :
   - kubectl config get-contexts -o name (mca-cluster-context absent ; mca-studio2-context présent)
   - grep '\.local' /etc/hosts (identique à l'état avant)
   - test -s ~/.omlx/api_key && echo present || echo absent (identique à l'état avant)
   - bin/platform_mca.sh status --json (etat = aucun-cluster)
5. Rétablir l'état initial du moteur : si container était arrêté au point 1, lancer container system stop et vérifier container system status → arrêté.
6. Consigner la preuve réelle (machine MacStudio2, cluster mca-cluster, SHA complet de la branche testée, chaque commande → résultat) dans une seule entrée ajoutée à comments.md du clone suivi sur main, vérifier python3 code/mca/tools/check_project_rules.py | grep -q CONFORMES, commiter (« MCA-383 : consigner la preuve réelle sur MacStudio2 ») et pousser.

Interdits : aucune action sur mca-studio2, aucune lecture de secret, aucune fusion, aucun commit de code dans ce lot.

Puis arrête-toi et rends un compte rendu en français avec l'état git (git status --short et git log @{u}.. vides).
```

**Vérification du superviseur :**
1. Relire l’entrée du fil sur `main` : machine `MacStudio2`, cluster `mca-cluster`, SHA complet, `mca-cluster-context` retiré, `mca-studio2-context` et `/etc/hosts` intacts, `aucun-cluster`, moteur `container` remis à l’état initial.
2. Vérifier `python3 code/mca/tools/check_project_rules.py` → `CONFORMES`.

## 6. Fin et validation avant fusion

1. Dans le clone `verification` à la tête d’`origin/mca-383-teardown-ownership-inventory`, lancer le contrôle complet une seule fois (`AGENTS.md` §3) :
   ```bash
   L=$(mktemp /tmp/check.XXXXXX); bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran " "$L"
   ```
   Attendu : `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`, `Ran N tests` puis `OK`.
2. Consigner le verdict complet dans `comments.md` sur `main`, cocher toutes les cases d’`Attendu` dans `issue.md` et retirer l’étiquette `in progress` (commit dédié sur `main`, poussé).
3. Déplacer le dossier du ticket de `issues/present/` vers `issues/past/` dans un commit qui ne fait **que** déplacer (`git mv`), puis pousser (`PROJECT_RULES.md` §4.1).
4. Rendre compte à l’utilisateur et proposer la commande de fusion **sans jamais l’exécuter** (`AGENTS.md` §1) :
   ```bash
   git switch main && git pull --ff-only && git merge --no-ff origin/mca-383-teardown-ownership-inventory && git push origin main
   ```
