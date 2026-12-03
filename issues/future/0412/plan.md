# Plan d'exécution — README orienté utilisateur et auteur Brainztorm (MCA-412)

Ce plan dit quoi faire, dans quel ordre et sur quels fichiers pour réaliser la conception de `design.md` (décisions au §5). Le découpage en lots et les prompts sont dans `supervision.md`. Ce plan n'est pas un feu vert : rien ne s'exécute sans l'accord explicite de l'utilisateur (`AGENTS.md`, règles n° 1 à 3).

## 1. Ordre et raison

1. **D’abord l’historique** (lot L1) : réécrire l’auteur avant de créer la branche du README, de préférence quand `main` est seule (§2.1) ; aucune branche d’issue MCA-412 à réécrire ensuite.
2. **Puis le garde-fou** (lot L2), sur la branche `mca-412-readme` : il empêche le retour de l'ancien nom pendant la rédaction.
3. **Puis la documentation** (lot L3), sur la même branche.
4. **Enfin la fusion** (lot L4), sur accord explicite de l'utilisateur.

Valeurs fixées :
- auteur : `Brainztorm` ;
- adresse : `347085+brainztorm@users.noreply.github.com` ;
- dépôt GitHub : `https://github.com/brainztorm/mca.git`, public, une seule branche `main` ;
- branche de travail : `mca-412-readme` (créée au lot L2, depuis `main` réécrite) ;
- motif de recherche de l'ancien nom, jamais écrit en clair : `grep -i -E 'gil[b]ert'` (correspond au nom de famille, quelle que soit la casse, sans que ce document le contienne).

## 2. Lot L1 — Identité git et réécriture de l'historique (session de l'utilisateur)

### 2.1 Préalables (gestes de l'utilisateur)

- Arrêter tout autre agent qui travaille dans `/Users/fire/code/projects/me/MCA` et ne pas le relancer avant la fin du lot. Au 2026-12-03 16:25, un agent MCA-411 partage ce dossier, l’a basculé sur sa branche `mca-411-alleger-et-accelerer` (poussée sur GitHub, commits à l’ancien nom) et y travaille encore.
- Recommandé : terminer ou fusionner MCA-411 avant le lot L1, pour n’avoir que `main` à réécrire. Sinon, toutes les branches sont réécrites ensemble et l’agent MCA-411 reprend sur sa branche réécrite.
- Approuver à l'écran la commande `git filter-repo` (rangée parmi les gestes à confirmer par `.claude/settings.json`).
- Lancer lui-même la poussée forcée du §2.4 (interdite aux agents).

### 2.2 Identité

1. Global, par dérogation de l'utilisateur pour cette tâche seulement (décision 3 de `design.md` §5) :
   ```bash
   git config --global user.name "Brainztorm"
   git config --global user.email "347085+brainztorm@users.noreply.github.com"
   ```
2. Dépôt (`.git/config`), même valeurs, pour qu'un changement global futur ne le touche pas :
   ```bash
   git -C /Users/fire/code/projects/me/MCA config user.name "Brainztorm"
   git -C /Users/fire/code/projects/me/MCA config user.email "347085+brainztorm@users.noreply.github.com"
   ```
3. Contrôle : `git config --show-origin --get-all user.name` ne rend que `Brainztorm` (global et local).

### 2.3 Notifications GitHub par courriel

L'adresse « noreply » des commits ne reçoit rien ; GitHub envoie ses notifications à l'**adresse de notification** du compte, réglée à part. Le jeton `gh` actuel n'a pas les droits de lecture nécessaires (`user`, `notifications`).
1. Geste de l'utilisateur : `gh auth refresh -h github.com -s user,notifications` (ouvre le navigateur).
2. Relevés de l'exécuteur, lecture seule :
   - `gh api user/emails --jq '.[] | "\(.email) primary=\(.primary) verified=\(.verified)"'` : au moins une adresse `primary=true verified=true` ;
   - `gh api repos/brainztorm/mca/subscription --jq '"subscribed=\(.subscribed) ignored=\(.ignored)"'` : `subscribed=true ignored=false` ; si la réponse est 404 (pas d'abonnement), l'exécuteur abonne le compte : `gh api -X PUT repos/brainztorm/mca/subscription -F subscribed=true -F ignored=false`.
3. Geste de l'utilisateur, non lisible par l'API : sur `https://github.com/settings/notifications`, vérifier « Default notifications email » (une adresse réelle, pas la noreply) et la case « Email » cochée pour « Participating » et « Watching ». L'exécuteur lui donne ce lien et attend sa réponse.

### 2.4 Réécriture

1. État de départ : `git status --short` vide ; `git switch main` ; `git fetch origin` ; relevé `git ls-remote --heads origin` et `git for-each-ref --format='%(refname:short) %(upstream:short) %(upstream:track)' refs/heads` ; **chaque branche distante existe en local au même commit** (aucun « ahead » ni « behind ») et aucune branche locale n’est absente du distant. Le commit local non poussé `9fdd0e7` de `mca-411-alleger-et-accelerer` (copie du ticket MCA-412 faite par erreur) est réglé avant, selon la réponse de l’utilisateur. Sinon : arrêt et compte rendu.
2. Sauvegarde : `git bundle create /tmp/mca-412-avant-reecriture.bundle --all`, puis `git bundle verify /tmp/mca-412-avant-reecriture.bundle`.
3. Table de correspondance hors dépôt, écrite sans afficher l'ancienne adresse : `printf 'Brainztorm <347085+brainztorm@users.noreply.github.com> <%s>\n' "$(git log --format=%ae | sort -u | grep -v noreply)" > /tmp/mca-412-mailmap`, puis `wc -l < /tmp/mca-412-mailmap` → `1` (sinon arrêt : plusieurs anciennes adresses). Relevé avant réécriture : `git log --format=%T main > /tmp/mca-412-arbres-avant.txt`.
4. `git -C /Users/fire/code/projects/me/MCA filter-repo --force --mailmap /tmp/mca-412-mailmap` (réécrit auteur et validateur de tous les commits, purge le `reflog` et les objets devenus inaccessibles, retire le remote `origin`).
5. `git remote add origin https://github.com/brainztorm/mca.git`, **sans** `git fetch` avant la poussée (sinon les anciens commits reviennent).
6. Contrôles locaux :
   - `git log --all --format='%an <%ae> | %cn <%ce>' | sort -u` : une seule ligne, Brainztorm ;
   - `git log --all --format=%B | grep -i -c -E 'gil[b]ert'` : `0` ;
   - `git rev-list --all | xargs git grep -i -l -E 'gil[b]ert'` : aucune sortie ;
   - `git log --format=%T main | diff /tmp/mca-412-arbres-avant.txt -` : aucune sortie (mêmes arbres, commit par commit : seuls les auteurs changent, jamais le contenu).
7. Geste de l’utilisateur, commande exacte (toutes les branches rÃ©Ã©crites, liste relevÃ©e au point 1) : `git -C /Users/fire/code/projects/me/MCA push --force origin --all`.
8. Après la poussée : `git fetch origin` ; pour chaque branche, `git branch -u origin/<branche> <branche>` et `git log <branche>@{u}..<branche>` vide ; `git ls-remote --heads origin` égal aux têtes locales ; `git log --remotes --format='%an %cn' | sort -u` : `Brainztorm Brainztorm`.

### 2.5 Relevés en lecture seule hors du dépôt, puis question à l'utilisateur

- Copies de l'historique que ce lot ne touche pas, à relever sans modifier :
  - dépôt `ci-admin/mca` de la Forgejo du cluster `mca-cluster` (skill `cluster-health` d'abord ; plateforme laissée dans l'état trouvé). Relevé par `kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache -n forgejo exec` sur le pod Forgejo, `git log --all --format='%an'` du dépôt nu, compte des lignes qui correspondent au motif ;
  - `.local/backups/forgejo-dump.zip` : modification interdite (`AGENTS.md` §2), seulement signalé comme copie probable ;
  - l'ancien dossier `/Users/fire/code/projects/arm/mca` : hors périmètre (`AGENTS.md` §1), seulement signalé.
- Les commits antérieurs restent servis par GitHub à qui connaît leur empreinte complète, jusqu'à leur nettoyage ; une demande au support GitHub (`https://support.github.com`, « Remove cached views / sensitive data ») les purge. Signalé à l'utilisateur, jamais fait par l'agent.
- Ces constats vont dans le fil ; chaque copie trouvée devient une question numérotée à l'utilisateur. Le lot ne les corrige pas.

### 2.6 Fin du lot

- Entrée de fil et commit `MCA-412 : identité Brainztorm et historique réécrit` sur `main` (ticket sur `main`, MCA-341), poussé normalement.
- Le bundle `/tmp/mca-412-avant-reecriture.bundle` et `/tmp/mca-412-mailmap` sont gardés jusqu'à la clôture (lot L4), puis supprimés.

## 3. Lot L2 — Garde-fou et liste fermée de la racine (branche `mca-412-readme`)

### 3.1 Code Go, `code/internal/tools/checkprojectrules/checkprojectrules.go`

1. `racinePermise` et `majusculesRacine` : ajouter `README.fr.md` (racine seulement ; ailleurs, le contrôle existant le refuse déjà : « majuscules hors de la liste fermée »).
2. Nouveau contrôle `controlerAncienNomAuteur`, sur le modèle exact de `controlerAncienNomProjet` : motif du nom de famille construit en mémoire à partir de codes ASCII (jamais la chaîne en clair dans le code, les tests ni les documents), insensible à la casse, appliqué à tous les fichiers suivis ; un écart par fichier trouvé, message « ancien nom de l'auteur ».
3. Brancher le contrôle dans la même boucle que `controlerAncienNomProjet`.

### 3.2 Tests, `checkprojectrules_test.go`

- `TestRacineEtExceptions` : `README.fr.md` permis à la racine ; `docs/README.fr.md` refusé.
- Nouveau `TestAncienNomAuteurDansLesFichiersIndexes` sur le modèle de `TestAncienNomProjetDansLesFichiersIndexes` : majuscules, minuscules, casse mixte, dans un `.md`, un `.go`, un ticket ; nom construit en mémoire dans le test aussi.

### 3.3 Règles

`PROJECT_RULES.md` :
- §3, arbre : ligne `README.md` → « présentation pour l'utilisateur, en anglais » ; nouvelle ligne `README.fr.md` → « la même, en français » ;
- §3, puce `.local/` : « c'est pourquoi `docs/manuals/administrator/installation.md` dit ce qu'il contient » (au lieu de `README.md`) ;
- §7, liste fermée des majuscules : ajouter `README.fr.md` (racine seulement) ;
- liste des contrôles de `check-project-rules` (§9) : ajouter « aucune mention de l'ancien nom de l'auteur ».

### 3.4 Contrôles

- `go -C code test -race -count=1 ./internal/tools/checkprojectrules/` vert.
- `go -C code run ./cmd/mca-check --only check-project-rules` vert (avant que les README n'existent, `README.fr.md` absent ne gêne rien).
- Un commit par sujet : `MCA-412 : permettre README.fr.md à la racine`, `MCA-412 : interdire l'ancien nom de l'auteur`.

## 4. Lot L3 — README et documentation (branche `mca-412-readme`)

### 4.1 `README.md` (anglais) et `README.fr.md` (français)

- Même structure, mêmes schémas, les 14 sections de `design.md` §2, dans l'ordre. Première ligne de chacun : lien vers l'autre (`[Français](README.fr.md)` / `[English](README.md)`).
- Contenu tiré uniquement de `research.md` §3 et des documents de référence (`business-rules.md` R1 à R8, `vision.md`, `overview.md`, `projects.md`) : aucun chiffre ni promesse absents de ces sources. Limites dites telles quelles : Node.js (npm) seul, preuve de concept, pas de notification externe, pas de scan de l'image de base.
- Quatre schémas Mermaid (`flowchart` ou `sequenceDiagram`), libellés traduits dans chaque langue : cycle de vie (esquisse de `design.md` §2), architecture en couches, confier son application, une faille de bout en bout.
- Démarrage rapide : prérequis (`docs/manuals/administrator/installation.md`), puis exactement :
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
- `docs/quickstart/mca-quick-start.md` : mêmes commandes et même ordre que le démarrage rapide du README ; lien vers `README.md`.
- Skill `doc-check` : chercher toute mention « le README dit/contient » devenue fausse (`grep -rn "README" docs .claude AGENTS.md PROJECT_RULES.md`) et la corriger dans le même commit.
- Ni `docs/manuals/commands/all-commands.md` ni `docs/architecture/controller.md` ne sont touchés.

### 4.3 Contrôles

- `go -C code run ./cmd/mca-tools check-project-rules` vert.
- Chaque lien relatif des deux README pointe vers un fichier existant (relevé par l'exécuteur, liste dans le fil).
- `grep -i -E 'gil[b]ert' README.md README.fr.md` : aucune sortie.
- Commits : `MCA-412 : README orienté utilisateur en anglais`, `MCA-412 : README orienté utilisateur en français`, `MCA-412 : déplacer le contenu de .local/ dans installation.md`, `MCA-412 : aligner le quickstart sur le README`.
- Pour finir, une seule fois : `mca-check --all` (`AGENTS.md` §3), `EXIT=0` et `TOUS LES CONTRÔLES SONT VERTS`.

## 5. Lot L4 — Fusion et clôture (sur accord explicite)

1. Accord de fusion de l'utilisateur, cité dans le fil.
2. `git switch main`, `git pull --ff-only`, `git merge --ff-only mca-412-readme` (sinon `--no-ff`), poussée normale, suppression de la branche locale et distante (suppression demandée par ce plan).
3. Contrôle final « nulle part » :
   - `git grep -i -l -E 'gil[b]ert'` : aucune sortie ;
   - `git log --all --format='%an %ae %cn %ce' | sort -u` : Brainztorm seul ;
   - `git config --show-origin --get-all user.name` : Brainztorm seul ;
   - `git ls-remote origin` égal à `git rev-parse main`.
4. Suppression de `/tmp/mca-412-avant-reecriture.bundle`, `/tmp/mca-412-mailmap` et `/tmp/mca-412-arbres-avant.txt`.
5. Cases d'« Attendu » cochées, déplacement de l'issue dans `past/` (commit qui ne fait que déplacer), poussé.

## 6. Fichiers touchés

| Fichier | Lot | Raison |
|---|---|---|
| `~/.gitconfig` | L1 | Identité globale Brainztorm (dérogation de l'utilisateur) |
| `.git/config` | L1 | Identité du dépôt |
| Historique de `main` (local et GitHub) | L1 | Auteur et validateur réécrits |
| `code/internal/tools/checkprojectrules/checkprojectrules.go` | L2 | `README.fr.md` permis, garde-fou de l'ancien nom |
| `code/internal/tools/checkprojectrules/checkprojectrules_test.go` | L2 | Tests des deux changements |
| `PROJECT_RULES.md` | L2 | Arbre de la racine, `.local/`, majuscules, liste des contrôles |
| `README.md` | L3 | Réécrit pour l'utilisateur, en anglais |
| `README.fr.md` | L3 | Nouveau, en français |
| `docs/manuals/administrator/installation.md` | L3 | Section « Ce que contient `.local/` » |
| `docs/quickstart/mca-quick-start.md` | L3 | Aligné sur le démarrage rapide |
| Fichiers de l'issue MCA-412 | L1 à L4 | Fil, cases, clôture |
