# Plan d'exécution — README orienté utilisateur et auteur Brainztorm (MCA-412)

Ce plan dit quoi faire, dans quel ordre et sur quels fichiers pour réaliser la conception de `design.md` (décisions au §5) et les arbitrages de relecture (`1.1`, `2.1`, `3.1` dans `comments.md`). Le découpage en lots et les prompts sont dans `supervision.md`. Ce plan n'est pas un feu vert : rien ne s'exécute sans l'accord explicite de l'utilisateur (`AGENTS.md`, règles n° 1 à 3).

## 1. Ordre et raison

1. **Passage de l'issue dans `present/`** (sur accord explicite de l'utilisateur, avant L1, `PROJECT_RULES.md` §4.1) : commit qui ne fait que déplacer `issues/future/0412` vers `issues/present/0412`, puis commit sur `main` retirant `question`, posant `in progress`, cochant `[x] Plan d'exécution (plan.md, supervision.md) accepté` et citant l'accord mot pour mot dans `comments.md`.
2. **D'abord l'historique** (lot L1) : réécrire l'auteur avant de créer la branche du README ; aucune branche d'issue MCA-412 à réécrire ensuite.
3. **Puis le garde-fou** (lot L2), sur la branche `mca-412-readme` : il empêche le retour de l'ancien nom pendant la rédaction.
4. **Puis la documentation** (lot L3), sur la même branche.
5. **Enfin la fusion, les règles sur `main` et la clôture** (lot L4), sur accord explicite de l'utilisateur.

Valeurs fixées :
- auteur : `Brainztorm` ;
- adresse : `347085+brainztorm@users.noreply.github.com` ;
- dépôt GitHub : `https://github.com/brainztorm/mca.git`, public, 2 branches (`main` et `mca-411-alleger-et-accelerer`, 0 étiquette) ;
- branche de travail : `mca-412-readme` (créée au lot L2, depuis `main` réécrite) ;
- motif de recherche de l'ancien nom, jamais écrit en clair : `grep -i -E 'gil[b]ert'` (correspond au nom de famille, quelle que soit la casse, sans que ce document le contienne).

## 2. Lot L1 — Identité git et réécriture de l'historique (session de l'utilisateur)

### 2.1 Préalables (gestes de l'utilisateur)

- **Exclusivité sur MCA-412 (décision 1.1)** : aucun autre chantier ni agent ne tourne en parallèle dans `/Users/fire/code/projects/me/MCA` jusqu'à la fin complète de MCA-412. Les deux fichiers de suivi de MCA-411 restés non commités ont été commités et poussés sur `main` (`f8e1bf1`) : l'arbre de travail repart propre.
- **Branches réécrites ensemble (décision 1.1)** : `main` et `mca-411-alleger-et-accelerer` (`408c9d5`, 1 commit au-delà de `main` portant l'ancien nom), toutes deux sur GitHub, chacune à jour avec sa copie distante, et 0 étiquette. Le lot L1 les réécrit ensemble (`push --force origin --all`) afin qu'il ne reste plus aucune trace de l'ancien nom sur aucune branche.
- Approuver à l'écran la commande `git filter-repo` (rangée parmi les gestes à confirmer par `.claude/settings.json`).
- Lancer lui-même la poussée forcée du §2.4 (interdite aux agents).

### 2.2 Identité

1. Global, par dérogation de l'utilisateur pour cette tâche seulement (décision 3 de `design.md` §5) :
   ```bash
   git config --global user.name "Brainztorm"
   git config --global user.email "347085+brainztorm@users.noreply.github.com"
   ```
2. Dépôt (`.git/config`), mêmes valeurs, pour qu'un changement global futur ne le touche pas :
   ```bash
   git -C /Users/fire/code/projects/me/MCA config user.name "Brainztorm"
   git -C /Users/fire/code/projects/me/MCA config user.email "347085+brainztorm@users.noreply.github.com"
   ```
3. Contrôle : `git -C /Users/fire/code/projects/me/MCA config --show-origin --get-all user.name` ne rend que `Brainztorm` (global et local) ; même contrôle pour `user.email` (`347085+brainztorm@users.noreply.github.com`).

### 2.3 Notifications GitHub par courriel

L'adresse « noreply » des commits ne reçoit rien ; GitHub envoie ses notifications à l'**adresse de notification** du compte, réglée à part. Le jeton `gh` actuel n'a pas les droits de lecture nécessaires (`user`, `notifications`).
1. Geste de l'utilisateur : `gh auth refresh -h github.com -s user,notifications` (ouvre le navigateur).
2. Relevés de l'exécuteur, lecture seule :
   - `gh api user/emails --jq '.[] | "\(.email) primary=\(.primary) verified=\(.verified)"'` : au moins une adresse `primary=true verified=true` ;
   - `gh api repos/brainztorm/mca/subscription --jq '"subscribed=\(.subscribed) ignored=\(.ignored)"'` : `subscribed=true ignored=false` ; si la réponse est 404 (pas d'abonnement), l'exécuteur abonne le compte : `gh api -X PUT repos/brainztorm/mca/subscription -F subscribed=true -F ignored=false`.
3. Geste de l'utilisateur, non lisible par l'API : sur `https://github.com/settings/notifications`, vérifier « Default notifications email » (une adresse réelle, pas la noreply) et la case « Email » cochée pour « Participating » et « Watching ». L'exécuteur lui donne ce lien et attend sa réponse.

### 2.4 Réécriture

1. État de départ : `git status --short` vide ; `git switch main` ; `git fetch origin` ; relevé `git ls-remote --heads origin`, `git ls-remote --tags origin`, `git tag -l` et `git for-each-ref --format='%(refname:short) %(upstream:short) %(upstream:track)' refs/heads` ; **chaque branche distante existe en local au même commit** (aucun « ahead » ni « behind »), aucune branche locale n'est absente du distant, et aucune étiquette locale ou distante n'existe. Sinon : arrêt et compte rendu.
2. Sauvegarde : `git bundle create /tmp/mca-412-avant-reecriture.bundle --all`, puis `git bundle verify /tmp/mca-412-avant-reecriture.bundle`.
3. Table de correspondance hors dépôt, écrite sans afficher l'ancienne adresse (toutes branches, auteurs et validateurs) :
   ```bash
   printf 'Brainztorm <347085+brainztorm@users.noreply.github.com> <%s>\n' "$(git log --all --format='%ae%n%ce' | sort -u | grep -v noreply)" > /tmp/mca-412-mailmap
   wc -l < /tmp/mca-412-mailmap
   ```
   Attendu : `1` (sinon arrêt : plusieurs anciennes adresses).
   Relevé des arbres avant réécriture, pour **chaque branche locale** :
   ```bash
   for b in $(git for-each-ref --format='%(refname:short)' refs/heads); do
     git log --format=%T "$b" > "/tmp/mca-412-arbres-avant-${b}.txt"
   done
   ```
4. Depuis `/Users/fire/code/projects/me/MCA` (sans `-C`, afin que la règle `ask` `"Bash(git filter-repo *)"` de `.claude/settings.json` se déclenche) :
   ```bash
   git filter-repo --force --mailmap /tmp/mca-412-mailmap
   ```
   (réécrit auteur et validateur de tous les commits de toutes les branches, purge le `reflog` et les objets devenus inaccessibles, retire le remote `origin`).
5. `git remote add origin https://github.com/brainztorm/mca.git`, **sans** `git fetch` avant la poussée (sinon les anciens commits reviennent).
6. Contrôles locaux :
   - `git log --all --format='%an <%ae> | %cn <%ce>' | sort -u` : une seule ligne, `Brainztorm <347085+brainztorm@users.noreply.github.com> | Brainztorm <347085+brainztorm@users.noreply.github.com>` ;
   - `git log --all --format=%B | grep -i -c -E 'gil[b]ert'` : affiche `0` (`EXIT=1` normal pour `grep -c` sans correspondance) ;
   - `git rev-list --all | xargs git grep -i -l -E 'gil[b]ert'` : aucune sortie (`EXIT=1`) ;
   - pour chaque branche locale `b` : `git log --format=%T "$b" | diff "/tmp/mca-412-arbres-avant-${b}.txt" -` : aucune sortie (mêmes arbres, commit par commit : seuls les auteurs changent, jamais le contenu).
7. Geste de l'utilisateur, commande exacte (toutes les branches réécrites, liste relevée au point 1) : `git -C /Users/fire/code/projects/me/MCA push --force origin --all`.
8. Après la poussée : `git fetch origin` ; pour chaque branche locale `b`, `git branch -u "origin/${b}" "${b}"` et vérifier `test "$(git rev-parse "${b}")" = "$(git rev-parse "origin/${b}")"` ; `git ls-remote --heads origin` égal aux têtes locales ; `git log --remotes --format='%an %cn' | sort -u` → `Brainztorm Brainztorm`.

### 2.5 Relevés en lecture seule hors du dépôt, puis question à l'utilisateur

- Copies de l'historique que ce lot ne touche pas, à relever sans modifier :
  - **dépôt `ci-admin/mca` de la Forgejo du cluster `mca-cluster` (décision 2.1)** : vérifier d'abord l'état en lecture seule (`mca-platform platform status` ou `kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache --request-timeout=15s get nodes --no-headers`). **Si le cluster est arrêté, ne pas l'allumer** : consigner dans le fil que `ci-admin/mca` reste à vérifier au prochain démarrage. **Si le cluster est déjà allumé**, relever en lecture seule sur le pod `forgejo-0` (namespace `forgejo`, dépôt nu `/data/git/gitea-repositories/ci-admin/mca.git`) :
    ```bash
    kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache --request-timeout=15s -n forgejo exec forgejo-0 -- sh -c 'test -d /data/git/gitea-repositories/ci-admin/mca.git && git -C /data/git/gitea-repositories/ci-admin/mca.git log --all --format="%an %ae %cn %ce" | grep -i -c -E "gil[b]ert" || echo "DEPOT_ABSENT"'
    ```
  - `.local/backups/` : absent du dossier `MCA/` au 2026-12-03 ; vérifier seulement `test -d .local/backups && echo PRESENT || echo ABSENT` (modification interdite par `AGENTS.md` §2) ;
  - l'ancien dossier `/Users/fire/code/projects/arm/mca` : hors périmètre (`AGENTS.md` §1), seulement signalé sans y accéder.
- Les commits antérieurs restent servis par GitHub à qui connaît leur empreinte complète, jusqu'à leur nettoyage ; une demande au support GitHub (`https://support.github.com`, « Remove cached views / sensitive data ») les purge. Signalé à l'utilisateur, jamais fait par l'agent.
- Ces constats vont dans le fil ; chaque copie trouvée devient une question numérotée à l'utilisateur. Le lot ne les corrige pas.

### 2.6 Fin du lot

- Supprimer `/tmp/mca-412-mailmap` dès que la réécriture et la poussée forcée sont vérifiées (pour ne pas laisser l'ancienne adresse en clair dans `/tmp`).
- Entrée de fil et commit `MCA-412 : identité Brainztorm et historique réécrit` sur `main` (ticket sur `main`, MCA-341), poussé normalement.
- Le bundle `/tmp/mca-412-avant-reecriture.bundle` et les relevés `/tmp/mca-412-arbres-avant-*.txt` sont gardés jusqu'à la clôture (lot L4), puis supprimés.

## 3. Lot L2 — Garde-fou et liste fermée de la racine (branche `mca-412-readme`)

### 3.1 Code Go, `code/internal/tools/checkprojectrules/checkprojectrules.go`

1. `racinePermise` et `majusculesRacine` : ajouter `"README.fr.md": true` (racine seulement ; ailleurs, `EcartsDeNom` le refuse déjà avec le message `ce nom en majuscules n'existe qu'à la racine`).
2. Nouveau contrôle `controlerAncienNomAuteur`, sur le modèle de `controlerAncienNomProjet` :
   - nom de famille construit en mémoire à partir de ses codes ASCII (`ancienNomAuteur = string([]byte{103, 105, 108, 98, 101, 114, 116})`), jamais écrit en clair dans le code, les tests ni les documents ;
   - motif direct insensible à la casse `motifAncienNomAuteur = regexp.MustCompile("(?i)" + ancienNomAuteur)` (comme `motifAncienNomLong`, **sans** découpage sur frontières de mots, afin de bloquer aussi une adresse courriel ou un identifiant collé) ;
   - appliqué à tous les fichiers visibles par Git (`chemins` issus de `FichiersVisibles`), sur le chemin (`chemin`) et sur le contenu texte ligne par ligne (jusqu'à 5 lignes puis ligne de résumé, comme `controlerAncienNomProjet`) ;
   - les messages d'écart contiennent `ancien nom de l'auteur` **sans jamais afficher le texte trouvé** (ex. `%s : ancien nom de l'auteur interdit dans le chemin (auteur : Brainztorm)` et `%s:%d : ancien nom de l'auteur interdit (auteur : Brainztorm)`).
3. Appeler `controlerAncienNomAuteur(abs, chemins, &ecarts)` dans `VerifierAvecExceptions`, juste après `controlerAncienNomProjet(abs, chemins, &ecarts)`.

### 3.2 Tests, `checkprojectrules_test.go`

- `TestRacineEtExceptions` : `README.fr.md` permis à la racine (`assertAucunEcart`).
- `TestNoms` : `docs/README.fr.md` refusé avec l'écart `ce nom en majuscules n'existe qu'à la racine` (à côté du cas `docs/AGENTS.md`).
- Nouveau `TestAncienNomAuteurDansLesFichiersIndexes` sur le modèle de `TestAncienNomProjetDansLesFichiersIndexes` : majuscules, minuscules, casse mixte, collé dans une adresse courriel, dans un chemin de fichier, dans un `.md`, un `.go`, un ticket (`issues/`) ; nom construit en mémoire (`string([]byte{103, 105, 108, 98, 101, 114, 116})`) dans le test aussi, et vérification que le message d'écart ne réaffiche pas l'ancien nom.

### 3.3 Règles

`PROJECT_RULES.md` (mis à jour dans les mêmes commits que le code Go sur `mca-412-readme`, selon §8, et fusionné dans `main` au lot L4) :
- §3, arbre : ligne `README.md` → « présentation pour l'utilisateur, en anglais » ; nouvelle ligne `README.fr.md` → « présentation pour l'utilisateur, en français » ;
- §3, puce `.local/` : « c'est pourquoi `docs/manuals/administrator/installation.md` dit ce qu'il contient » (au lieu de `README.md`) ;
- §7, liste fermée des majuscules : ajouter `README.fr.md` (racine seulement) ;
- §9, liste des contrôles de `check-project-rules` : ajouter « aucune mention de l'ancien nom de l'auteur dans les fichiers visibles par Git (chemins et contenus) ».

### 3.4 Contrôles

- `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C code test -race -count=1 ./internal/tools/checkprojectrules/` vert.
- `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C code run ./cmd/mca-check --only check-project-rules` vert (avant que les README n'existent, `README.fr.md` absent ne gêne rien).
- Un commit par sujet sur `mca-412-readme` :
  - `MCA-412 : permettre README.fr.md à la racine` (incluant `PROJECT_RULES.md` §3 et §7) ;
  - `MCA-412 : interdire l'ancien nom de l'auteur` (incluant `PROJECT_RULES.md` §9).

## 4. Lot L3 — README et documentation (branche `mca-412-readme`)

### 4.1 `README.md` (anglais) et `README.fr.md` (français)

- Même structure, mêmes schémas, les 14 sections de `design.md` §2, dans l'ordre. Première ligne de chacun : lien vers l'autre (`[Français](README.fr.md)` / `[English](README.md)`).
- Contenu tiré uniquement de `research.md` §3 et des documents de référence (`business-rules.md` R1 à R8, `vision.md`, `overview.md`, `projects.md`) : aucun chiffre ni promesse absents de ces sources. Limites dites telles quelles : Node.js (npm) seul, preuve de concept, pas de notification externe, pas de scan de l'image de base.
- Quatre schémas Mermaid (`flowchart` ou `sequenceDiagram`), libellés traduits dans chaque langue : cycle de vie (esquisse de `design.md` §2), architecture en couches, confier son application, une faille de bout en bout.
- Démarrage rapide : prérequis (`docs/manuals/administrator/installation.md`), puis depuis la racine du dépôt cloné, exactement :
  ```bash
  go -C code run ./cmd/mca-build
  export PATH="$PWD/.local/bin/mca/darwin-arm64:$PATH"
  mca-platform setup --check
  mca-platform setup
  mca-platform platform production
  mca-platform projects test-pr demo-app
  ```
  puis les quatre adresses `*.mca.local` et ce qu'on y observe (repris de `docs/quickstart/mca-quick-start.md` §4).
- Documentation par profil : utilisateur, administrateur, développeur, contributeur (`AGENTS.md`, `PROJECT_RULES.md`, `docs/testing/strategy.md`) ; chemins existants seulement.
- Section « Author » / « Auteur » : `Brainztorm` ; licence « not specified yet » / « non précisée à ce jour ».
- Ne contient plus : tableau des composants, étapes manuelles, garde-fous `mca-check`, contenu de `.local/`, numéros MCA bruts.

### 4.2 Autres documents

- `docs/manuals/administrator/installation.md` : nouvelle section « Ce que contient `.local/` », reprise mot pour mot du README actuel (bloc « Contenu de `.local/` »).
- `docs/quickstart/mca-quick-start.md` : mêmes commandes et même ordre que le démarrage rapide du README (en gardant ses sections propres : amorce Homebrew/Go, étape par étape, Pause/Arrêt/console) ; lien vers `README.md` et `README.fr.md`.
- Skill `doc-check` : vérifier que `grep -rn "README" docs` ne laisse aucune mention « le README dit/contient » devenue fausse (aucune en `docs/` au 2026-12-03).
- Ni `docs/manuals/commands/all-commands.md` ni `docs/architecture/controller.md` ne sont touchés.

### 4.3 Contrôles

- `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C code run ./cmd/mca-tools check-project-rules` vert (`EXIT=0`, `RÈGLES DU PROJET : CONFORMES`).
- Chaque lien relatif des deux README pointe vers un fichier existant (relevé par l'exécuteur, liste dans le fil).
- `grep -i -E 'gil[b]ert' README.md README.fr.md` : aucune sortie (`EXIT=1`).
- Commits sur `mca-412-readme` : `MCA-412 : README orienté utilisateur en anglais`, `MCA-412 : README orienté utilisateur en français`, `MCA-412 : déplacer le contenu de .local/ dans installation.md`, `MCA-412 : aligner le quickstart sur le README`.
- Validation globale avant fusion (`AGENTS.md` §3, une seule exécution, sans doublon) : lancée par le superviseur dans `/tmp/mca-412-supervision` à la fin de L3 (ou par l'exécuteur seul si L3 est exécuté sans superviseur), via :
  ```bash
  L=$(mktemp /tmp/mca-check.XXXXXX); GOMODCACHE="$PWD/.local/go-cache" GOPROXY=off go -C code run ./cmd/mca-check --all > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC" "$L"
  ```
  Attendu : `EXIT=0` et `TOUS LES CONTRÔLES SONT VERTS`.

## 5. Lot L4 — Fusion, règles sur `main` et clôture (sur accord explicite)

1. Accord de fusion de l'utilisateur, cité mot pour mot dans le fil.
2. Fusion et suppression de la branche :
   ```bash
   git switch main && git pull --ff-only
   git merge --ff-only mca-412-readme   # sinon --no-ff si main a avancé
   git push origin main
   git branch -d mca-412-readme
   git push origin --delete mca-412-readme   # confirmation à l'écran par .claude/settings.json
   ```
3. Mise à jour des deux listes de rappel sur `main` (décision 3.1, MCA-341) :
   - `AGENTS.md` §4 (ligne 39) : `Présentation : README.md, README.fr.md.` (vérifier `< 200` lignes et `< 15 000` octets) ;
   - `.claude/skills/doc-check/SKILL.md` (ligne 10) : ajouter `README.fr.md` à côté de `README.md` dans la liste des documents à contrôler après chaque modification ;
   - commit sur `main` : `MCA-412 : citer README.fr.md dans AGENTS.md et doc-check`.
4. Contrôle final « nulle part » :
   - `git grep -i -l -E 'gil[b]ert'` : aucune sortie (`EXIT=1`) ;
   - `git log --all --format='%an %ae %cn %ce' | sort -u` : `Brainztorm 347085+brainztorm@users.noreply.github.com Brainztorm 347085+brainztorm@users.noreply.github.com` seul ;
   - `git -C /Users/fire/code/projects/me/MCA config --show-origin --get-all user.name` : `Brainztorm` seul (global et local) ;
   - `test "$(git ls-remote --heads origin main | awk '{print $1}')" = "$(git rev-parse main)" && echo OK` → `OK`, et `mca-412-readme` absent de `git ls-remote --heads origin`.
5. Nettoyage de `/tmp` :
   ```bash
   rm -rf /tmp/mca-412-supervision /tmp/mca-412-avant-reecriture.bundle /tmp/mca-412-mailmap /tmp/mca-412-arbres-avant*.txt
   ```
6. Clôture conforme à `PROJECT_RULES.md` §4.1 (deux commits distincts sur `main`) :
   - commit 1 (`MCA-412 : cocher les attendus et retirer in progress`) : retirer l'étiquette `in progress` dans `issue.md`, cocher toutes les cases d'« Attendu », consigner l'entrée finale dans `comments.md` ;
   - commit 2 (`MCA-412 : clore l'issue dans past/`) : uniquement `git mv issues/present/0412 issues/past/0412` (aucun fichier modifié dans ce commit) ;
   - contrôle final : `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C code run ./cmd/mca-tools check-project-rules` → `EXIT=0` (`RÈGLES DU PROJET : CONFORMES`), puis `git push origin main`.

## 6. Fichiers touchés

| Fichier | Lot | Raison |
|---|---|---|
| `~/.gitconfig` | L1 | Identité globale Brainztorm (dérogation de l'utilisateur) |
| `.git/config` | L1 | Identité du dépôt |
| Historique de toutes les branches (`main`, `mca-411-alleger-et-accelerer`, local et GitHub) | L1 | Auteur et validateur réécrits (décision 1.1) |
| `code/internal/tools/checkprojectrules/checkprojectrules.go` | L2 | `README.fr.md` permis à la racine, garde-fou de l'ancien nom |
| `code/internal/tools/checkprojectrules/checkprojectrules_test.go` | L2 | Tests des deux changements |
| `PROJECT_RULES.md` | L2 | Arbre de la racine, `.local/`, majuscules, liste des contrôles |
| `README.md` | L3 | Réécrit pour l'utilisateur, en anglais (à la racine) |
| `README.fr.md` | L3 | Nouveau, en français (à la racine) |
| `docs/manuals/administrator/installation.md` | L3 | Section « Ce que contient `.local/` » |
| `docs/quickstart/mca-quick-start.md` | L3 | Aligné sur le démarrage rapide |
| `AGENTS.md`, `.claude/skills/doc-check/SKILL.md` | L4 | Citer `README.fr.md` à côté de `README.md` dans les rappels agents (décision 3.1) |
| Fichiers de l'issue MCA-412 | Pré-L1, L1 à L4 | Passage `present/`, fil, cases, clôture `past/` |
