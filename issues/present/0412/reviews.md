# Revues — MCA-412 (README orienté utilisateur et auteur Brainztorm)

Ce document consigne les relectures demandées sur MCA-412 (`PROJECT_RULES.md` §4.3).

## Relecture du plan — 2026-12-03 17:14 — Antigravity (Gemini)

Relecture en lecture seule (aucune exécution du plan, aucun sous-agent) de `research.md`, `design.md`, `plan.md`, `supervision.md`, `issue.md` et `comments.md` face à l'état réel du dépôt `/Users/fire/code/projects/me/MCA` sur `main` au commit `74cc788`.

### 1. Faits relevés en lecture seule (commande → résultat)

- `git branch -vv` → `* main 74cc788 [origin/main]`, `mca-411-alleger-et-accelerer 408c9d5 [origin/mca-411-alleger-et-accelerer]`.
- `git ls-remote --heads origin` → `refs/heads/main` (`74cc788...`), `refs/heads/mca-411-alleger-et-accelerer` (`408c9d5...`) ; `git tag -l` et `git ls-remote --tags origin` → vides.
- `git log --all --format='%an | %cn' | sort | uniq -c` (sans citer l'ancien nom) → 15 commits uniques au total (14 sur `main`, 9 sur `mca-411-alleger-et-accelerer` dont `408c9d5` non fusionné) : **5** commits signés `Brainztorm` et **10** commits uniques portant l'ancien nom civil et l'ancienne adresse personnelle (dont 2 nouveaux commits MCA-411 sur `main` après 16:28 : `55bca75` à 16:34 et `74cc788` à 17:02).
- `git log --all --format='%ae%n%ce' | sort -u | grep -v noreply | wc -l` → `1` (une seule ancienne adresse sur toutes les branches).
- `git config --show-origin --get-all user.name` et `user.email` → uniquement `file:/Users/fire/.gitconfig` (ancien nom et ancienne adresse) ; aucune identité locale dans `.git/config`.
- `git grep -i -l -E 'gil[b]ert'` → aucune sortie (`EXIT=1`) ; `git ls-files --cached --others --exclude-standard | xargs grep -i -l -E 'gil[b]ert'` → aucune sortie (`EXIT=1`).
- `which git-filter-repo` → `/opt/homebrew/bin/git-filter-repo` (`a40bce548d2c`), `--mailmap` supporté.
- `gh auth status` → compte `brainztorm`, scopes actuels `gist`, `read:org`, `repo`, `workflow` (ni `user` ni `notifications`).
- `code/internal/core/pipelines.go:38-42` → `profileImage` retourne uniquement `nodeImage` (`node:20.12.2-bookworm-slim`).
- `code/internal/tools/checkprojectrules/checkprojectrules.go:34-51,460-471` → `racinePermise` et `majusculesRacine` ne contiennent pas `README.fr.md` ; `EcartsDeNom` émet `ce nom en majuscules n'existe qu'à la racine` pour un nom de `majusculesRacine` hors racine.
- `ls -1 code/cmd/ | wc -l` → `15` binaires ; `code/cmd/mca-build/images.go` → `7` images `local/mca-*` ; `ls -1 .local/` → `.local/backups/` absent.
- `grep -rn "README" docs .claude AGENTS.md PROJECT_RULES.md` → 0 mention fausse dans `docs/` (2 URL externes dans `docs/product/requirements.md`) ; `AGENTS.md:39` et `.claude/skills/doc-check/SKILL.md:10` citent `README.md` sans `README.fr.md` ; `PROJECT_RULES.md:37,50,212` déjà ciblés au lot L2.
- `test -e` sur tous les chemins de documentation cités par `design.md` et `plan.md` (17 fichiers) → tous présents ; toutes les commandes du démarrage rapide existent dans `docs/manuals/commands/all-commands.md` et `code/internal/console/commands.toml`.
- `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C code run ./cmd/mca-tools check-project-rules` → `EXIT=0`, `RÈGLES DU PROJET : CONFORMES (0 exception(s) de la reprise en cours)`.

---

### 2. Constats bloquants

#### B1 — Activité MCA-411 toujours en cours sur `main` et branche `mca-411-alleger-et-accelerer` active (choix utilisateur)
- **Fait observé** : `git log -n 4 --format='%h %ai %an | %s'` → après l'entrée de 16:28 affirmant l'arrêt de MCA-411 (`328f2b0`), deux nouveaux commits MCA-411 ont été poussés sur `main` avec l'ancien nom : `55bca75` (16:34:07) et `74cc788` (17:02:08) ; `git ls-remote --heads origin` montre toujours `mca-411-alleger-et-accelerer` (`408c9d5`, 1 commit non fusionné).
- **Endroit** : `plan.md` §1 (ligne 15, disait « une seule branche `main` ») et §2.1 (lignes 23-24).
- **Correction** : la contradiction factuelle (« une seule branche `main` » et le relevé daté de 16:28) a été corrigée dans `plan.md` §1 et §2.1. En revanche, le sort de la branche `mca-411-alleger-et-accelerer` et la confirmation d'arrêt de tout travail MCA-411 avant la poussée forcée relèvent d'un choix utilisateur (**Question 1** ci-dessous).

#### B2 — Cycle de vie de l'issue (`future/` → `present/` → `past/` et étiquettes `question` / `in progress`) incomplet
- **Fait observé** : `issues/future/0412/issue.md` porte `labels: [documentation, question]` ; `checkprojectrules.go:889-894` interdit `question` hors `future/` et `in progress` hors `present/` ; `PROJECT_RULES.md` §4.1 impose un commit de déplacement seul pour `future/` → `present/` et pour `present/` → `past/`, et le retrait d'`in progress` avant `past/`.
- **Endroit** : `plan.md` §1, §5 point 5 ; `supervision.md` §1.1, §1.2, L1, L4.
- **Correction appliquée (factuelle, sans choix)** : ajouté dans `plan.md` §1, §5 point 5 et `supervision.md` §1.1, §1.2, L1 et L4 le passage `future/` → `present/` (commit de déplacement seul + commit retrait `question` / pose `in progress` / cochage de la case du plan / accord cité dans `comments.md`), puis en L4 le retrait d'`in progress` + cochage des cases dans un premier commit, suivi du commit de déplacement seul vers `past/` et du contrôle `check-project-rules`.

#### B3 — Double exécution de `mca-check --all` au lot L3 (violation de la règle absolue `AGENTS.md` §3)
- **Fait observé** : `supervision.md` L3 demandait à l'exécuteur de lancer `mca-check --all` (ligne 142) puis au superviseur de relancer `go -C code run ./cmd/mca-check --all` sur le même arbre (ligne 160, en outre sans `mktemp` ni `GOMODCACHE=... GOPROXY=off`). `AGENTS.md` §3 et `.claude/rules/checks-and-tests.md` interdisent de rejouer un test automatique déjà prouvé et non touché, et exigent `L=$(mktemp /tmp/mca-check.XXXXXX)` et le mode hors ligne.
- **Endroit** : `plan.md` §4.3 ; `supervision.md` L3 prompt (ligne 142) et vérification 8 (ligne 160).
- **Correction appliquée (factuelle, sans choix)** : en mode supervisé, l'exécuteur L3 exécute `check-project-rules` et les vérifications de liens/grep ; le superviseur exécute l'unique `mca-check --all` final avant fusion dans `/tmp/mca-412-supervision` avec `L=$(mktemp /tmp/mca-check.XXXXXX)` et `GOMODCACHE=/tmp/mca-412-supervision/.local/go-cache GOPROXY=off` (en mode sans superviseur, l'exécuteur lance cette unique commande).

---

### 3. Constats à corriger

#### C1 — Message Go inexact pour `docs/README.fr.md` en lot L2
- **Fait observé** : `code/internal/tools/checkprojectrules/checkprojectrules.go:461-464` → si `README.fr.md` est dans `majusculesRacine`, `EcartsDeNom("docs/README.fr.md")` émet `ce nom en majuscules n'existe qu'à la racine`, et **non** `majuscules hors de la liste fermée`.
- **Endroit** : `plan.md` §3.1 point 1 ; `supervision.md` L2 vérification 4.
- **Correction appliquée (factuelle)** : message corrigé en `ce nom en majuscules n'existe qu'à la racine` dans `plan.md` §3.1, §3.2 (`TestNoms`) et `supervision.md` L2 vérification 4.

#### C2 — Spécification de `controlerAncienNomAuteur` incohérente et risque d'affichage de l'ancien nom
- **Fait observé** : `checkprojectrules.go:1141-1174,1236` → (1) `controlerAncienNomProjet` est appelé séquentiellement dans `VerifierAvecExceptions` (pas dans une boucle), contrôle les chemins + jusqu'à 5 lignes par fichier sur `FichiersVisibles` (pas seulement `--cached`) ; (2) son découpage CamelCase/mots manquerait l'ancienne adresse courriel (prénom+nom collés en minuscules) ; (3) son `fmt.Sprintf("... %s ...", ref)` réafficherait le nom interdit dans la sortie.
- **Endroit** : `plan.md` §3.1 points 2-3, §3.2 ; `supervision.md` L2 prompt (ligne 105) et vérification 4.
- **Correction appliquée (factuelle)** : précisé dans `plan.md` §3.1-§3.2 et `supervision.md` L2 : codes ASCII exacts `[]byte{103, 105, 108, 98, 101, 114, 116}`, motif direct `regexp.MustCompile("(?i)" + ancienNomAuteur)` sans frontière de mot, contrôle des chemins et contenus de `FichiersVisibles`, appel dans `VerifierAvecExceptions` après `controlerAncienNomProjet`, et message d'écart ne réaffichant jamais la chaîne trouvée.

#### C3 — Réécriture L1 : mailmap limité à `main` seul, arbres comparés sur `main` seul, absence d'étiquettes non vérifiée, `-C` court-circuitant `.claude/settings.json`, mailmap laissé dans `/tmp`
- **Fait observé** :
  - `git log --format=%ae` ne lit ni `%ce` ni `mca-411-alleger-et-accelerer` (`git log --all --format='%ae%n%ce' | sort -u | grep -v noreply | wc -l` → `1`) ;
  - `arbres-avant.txt` ne vérifiait que `main` (`14` commits) et pas `mca-411-alleger-et-accelerer` (`9` commits) ;
  - `git ls-remote --tags origin` et `git tag -l` n'étaient pas contrôlés au point 1 (`push --force origin --all` ne pousse pas les étiquettes) ;
  - `.claude/settings.json:18` porte `"Bash(git filter-repo *)"` : la forme `git -C <chemin> filter-repo ...` ne correspond pas à cette règle `ask` ;
  - `/tmp/mca-412-mailmap` contient l'ancienne adresse en clair et restait dans `/tmp` jusqu'en L4 ;
  - coquille d'encodage UTF-8 ligne 63 (`rÃ©Ã©crites`, `relevÃ©e`) ;
  - `supervision.md` L1 vérif 4 omettait `-C /Users/fire/code/projects/me/MCA` sur `git config --show-origin`.
- **Endroit** : `plan.md` §2.4 points 1, 3, 4, 6, 7, 8 et §2.6 ; `supervision.md` L1 prompt et vérifications 2, 4, 6, 7.
- **Correction appliquée (factuelle)** : toutes ces commandes corrigées directement dans `plan.md` §2.4/§2.6 et `supervision.md` L1 (et suppression de `/tmp/mca-412-mailmap` dès la fin de L1).

#### C4 — Commande de vérification des liens relatifs L3 cassée sur les URL externes et ancres internes
- **Fait observé** : `supervision.md` L3 vérif 5 (`grep -o '](\([^)#]*\)' ...`) échoue en faux positif dès qu'un README contient un lien `https://...` ou une ancre interne `[x](#section)` (`test -e "https://..."` → `absent`). Testé avec la variante corrigée (`grep -o -E '\]\([^)#]+' ... | grep -v -E '^[a-zA-Z][a-zA-Z0-9+.-]*:'`) sur le `README.md` actuel (`EXIT=0`) et sur un cas mixte `[ok](README.md) [ext](https://example.com) [anc](#sec) [bad](nope.md)` → seul `absent : nope.md`.
- **Endroit** : `supervision.md` L3 vérif 5 (ligne 157).
- **Correction appliquée (factuelle)** : commande corrigée dans `supervision.md` L3 vérif 5 ; corrigé aussi le délimiteur Markdown de vérif 2 (backticks doubles) et étendu vérif 6 (`grep -c 'go-cache'`) aux deux fichiers `README.md README.fr.md`.

#### C5 — Relevé Forgejo `ci-admin/mca` en L1 : commande incomplète et cas cluster arrêté non tranché
- **Fait observé** : `code/internal/platform/ops/backup.go:566` → les dépôts nus Forgejo sont dans `/data/git/gitea-repositories` sur le pod `forgejo-0` (namespace `forgejo`) ; `ls -1 .local/` → `.local/backups/` n'existe pas aujourd'hui. `plan.md` §2.5 ne donnait ni le pod ni le chemin exact, et ne disait pas si l'exécuteur doit allumer le cluster s'il est arrêté.
- **Endroit** : `plan.md` §2.5.
- **Correction** : commande exacte `kubectl ... -n forgejo exec forgejo-0` et statut actuel de `.local/backups/` ajoutés dans `plan.md` §2.5. Le comportement si le cluster est arrêté engage le périmètre d'intervention sur le cluster (**Question 2** ci-dessous).

#### C6 — Oublis et commandes inexactes en L2, L3 et L4 (`installation.md`, `PROJECT_RULES.md`, `git ls-remote origin`, `ls /tmp/mca-412-*`, nettoyage `/tmp/mca-412-supervision`)
- **Fait observé** :
  - `supervision.md` L3 prompt (ligne 133) omettait `docs/manuals/administrator/installation.md` dans « À lire d'abord » alors que L3 le modifie ;
  - `plan.md` §3.4 et `supervision.md` L2 ne précisaient pas dans quel commit vont les modifications de `PROJECT_RULES.md`, ni `git switch main && git pull --ff-only` avant les commits de fil L2/L3 sur `main`, ni `GOMODCACHE=... GOPROXY=off` dans les vérifications superviseur L2 ;
  - `plan.md` §5 point 3 écrivait « `git ls-remote origin` égal à `git rev-parse main` » (faux : `git ls-remote origin` rend `HEAD` + toutes les branches avec préfixes de refs) ;
  - `plan.md` §5 point 4 oubliait de supprimer `/tmp/mca-412-supervision`, alors que `supervision.md` L4 vérifiait l'absence de tout `/tmp/mca-412-*` ;
  - `supervision.md` L4 écrivait `ls /tmp/mca-412-*`, qui échoue en `zsh` (`no matches found`) lorsque tout est nettoyé (`find /tmp -maxdepth 1 -name 'mca-412-*'` testé → sortie vide, `EXIT=0`) ;
  - `plan.md` §6 ligne 161 ne mentionnait que `Historique de main` au lieu de toutes les branches.
- **Endroit** : `plan.md` §3.4, §5 points 2-4, §6 ; `supervision.md` L2, L3, L4.
- **Correction appliquée (factuelle)** : tous ces points corrigés directement dans `plan.md` et `supervision.md`.

---

### 4. Remarques

- **R1 — `PROJECT_RULES.md` sur `mca-412-readme` vs MCA-341** : selon `AGENTS.md` §1 (MCA-341), les règles (`PROJECT_RULES.md`) se commitent normalement sur `main`, mais selon `PROJECT_RULES.md` §8 une règle est mise à jour dans le même commit que le code qui la met en œuvre. Garder la mise à jour de `PROJECT_RULES.md` dans les commits du lot L2 sur `mca-412-readme` évite que `main` documente `README.fr.md` et `controlerAncienNomAuteur` avant la fusion L4 ; c'est désormais explicite dans `plan.md` §3.3-§3.4.
- **R2 — `AGENTS.md` et `.claude/skills/doc-check/SKILL.md` face à `README.fr.md`** : `grep -rn "README" docs .claude AGENTS.md PROJECT_RULES.md` montre qu'aucun document de `docs/` n'a de mention devenue fausse, mais `AGENTS.md:39` et `.claude/skills/doc-check/SKILL.md:10` ne mentionnent que `README.md`. Leur mise à jour pour citer aussi `README.fr.md` fait l'objet de la **Question 3** ci-dessous.
- **R3 — `docs/manuals/administrator/quick-start.md` et option `--yes --json` de `test-pr`** : `docs/quickstart/mca-quick-start.md:69` et `docs/manuals/administrator/quick-start.md:56` écrivent `mca-platform projects test-pr demo-app --yes --json`, alors que le démarrage rapide du README (`plan.md` §4.1) emploie la forme humaine interactive `mca-platform projects test-pr demo-app` (cohérente avec `business-rules.md` R18 : `--json` est réservé aux agents). `mca-quick-start.md` est aligné en L3 ; `docs/manuals/administrator/quick-start.md` reste inchangé dans ce ticket sauf souhait contraire.
- **R4 — Scopes `gh` après L1** : `gh auth refresh -h github.com -s user,notifications` ajoute durablement ces deux scopes au jeton `gh` local ; c'est bénin et révocable à tout moment via `gh auth refresh`.
- **R5 — Textes attendus tirés du code Go** : vérifiés directement dans le code : `RÈGLES DU PROJET : CONFORMES` (`code/internal/tools/checkprojectrules/checkprojectrules.go:1325`), `ce nom en majuscules n'existe qu'à la racine` (`checkprojectrules.go:463`), `TOUS LES CONTRÔLES SONT VERTS` (`code/internal/check/checkall.go:461`).

---

### 5. Questions pour l'utilisateur (choix non appliqués)

**Question 1 — Activité MCA-411 récente et sort de la branche `mca-411-alleger-et-accelerer` avant le lot L1**
De quoi on parle : la réécriture de l'historique et la poussée forcée (`git push --force origin --all`) du lot L1. Quel problème et dans quel cas : après le relevé de 16:28 indiquant l'arrêt de MCA-411, deux commits MCA-411 supplémentaires (`55bca75` à 16:34 et `74cc788` à 17:02) ont encore été poussés sur `main` avec l'ancien nom, et la branche `mca-411-alleger-et-accelerer` (`408c9d5`, 1 commit non fusionné) existe toujours sur GitHub. Si un agent MCA-411 travaille encore pendant L1, son dépôt divergera ; réécrire sa branche touche aussi un autre ticket.
- **1.1 (Recommandée)** : Réécrire `main` et `mca-411-alleger-et-accelerer` ensemble au lot L1 après confirmation qu'aucun agent MCA-411 ne tourne ; MCA-411 reprendra ensuite sur sa branche réécrite.
- **1.2** : Terminer, fusionner ou supprimer `mca-411-alleger-et-accelerer` avant le lot L1, pour ne réécrire que `main`.

**Question 2 — Relevé du dépôt `ci-admin/mca` dans Forgejo au lot L1 si le cluster est arrêté**
De quoi on parle : le contrôle en lecture seule de la présence éventuelle de l'ancien nom dans le dépôt `ci-admin/mca` de la Forgejo du cluster `mca-cluster` (`plan.md` §2.5). Quel problème et dans quel cas : si le cluster est arrêté au moment où le lot L1 tourne, le plan indique de laisser la plateforme dans l'état trouvé mais ne dit pas s'il faut démarrer temporairement le cluster (`mca-platform platform start`, puis `stop`, potentiellement avec mot de passe Mac pour `/etc/hosts`) ou simplement signaler le relevé reporté.
- **2.1 (Recommandée)** : Faire le relevé en lecture seule dans `forgejo-0` si le cluster est déjà démarré ; s'il est arrêté, ne pas le démarrer et consigner que `ci-admin/mca` reste à contrôler au prochain démarrage.
- **2.2** : Démarrer la plateforme si elle est arrêtée pour effectuer le relevé dès le lot L1, puis la remettre à l'arrêt.

**Question 3 — Mentionner `README.fr.md` dans `AGENTS.md` (§4) et `.claude/skills/doc-check/SKILL.md`**
De quoi on parle : deux fichiers de règles du dépôt qui citent aujourd'hui `README.md` seul (`AGENTS.md:39` et `.claude/skills/doc-check/SKILL.md:10`). Quel problème et dans quel cas : une fois `README.fr.md` créé, si `doc-check` ne le cite pas dans sa liste de documents à contrôler après chaque modification, les futurs tickets risquent de faire diverger `README.md` et `README.fr.md`. Comme ce sont des fichiers de règles (qui se commitent sur `main`, MCA-341), ils sortent du périmètre strict de `plan.md` §6.
- **3.1 (Recommandée)** : Ajouter `README.fr.md` dans `AGENTS.md` §4 et `.claude/skills/doc-check/SKILL.md` au lot L4 (sur `main`, juste après la fusion de `mca-412-readme`, conformément à MCA-341).
- **3.2** : Ne pas toucher `AGENTS.md` ni `.claude/skills/doc-check/SKILL.md` dans MCA-412.
