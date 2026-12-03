# Superviser l'allègement et l'accélération de MCA (MCA-411) : confier chaque lot, puis vérifier le travail rendu

Ce document permet à un agent de supervision de faire exécuter, lot par lot (**L0 à L8b**), le plan d'implémentation de MCA-411 (`plan.md`), et de vérifier objectivement chaque lot avant de passer au suivant. Le détail technique vit dans `plan.md` (§1 à §3) ; ce document ne le recopie pas : il précise les rôles, l'ordre des lots, les prompts autonomes prêts à coller et les contrôles du superviseur.

> **Garde-fou absolu (`AGENTS.md`, règles n° 1 à n° 3)** : ce `supervision.md`, comme `plan.md`, n'est jamais un feu vert d'exécution. Rien ne démarre tant que l'utilisateur n'a pas approuvé explicitement le plan et donné le message de lancement (ou lancé un lot précis).

---

## 1. Avant de commencer

### 1.1 Prérequis à confirmer par l'utilisateur avant L0

- **Accord explicite d'exécution du plan et d'orchestration** (`AGENTS.md` §1, règles n° 1 et n° 2), exprimé dans le message de lancement (§1.2).
- **Branche unique d'implémentation** : `mca-411-alleger-et-accelerer` (existante sur `origin`). Aucune autre branche et aucun worktree ne sont créés sans accord explicite (règle n° 6). Les fichiers de suivi de MCA-411 (`issue.md`, `comments.md`, `design.md`, `plan.md`, `supervision.md`, `reviews.md`) vivent sur **`main`** (MCA-341) et **ne figurent pas à jour sur `mca-411-alleger-et-accelerer`** : tout agent d'exécution les lit sur `origin/main` via `git show` après `git fetch origin main`.
- **Décisions d'arbitrage actées (`design.md` §5.1)** : **13.1** (escalade bloquante simple sans exception manuelle), **14.1** (`Kubeconform` bloquant + courte liste critique `trivy config` qualifiée en L0 bloquante, reste informatif), **15.2** (retrait explicitement autorisé du seul PVC `Pending` `woodpecker/maven-cache` après vérification `Pending`/0 pod consommateur ; tout autre PVC reste strictement protégé). Aucun arbitrage ouvert.
- **Banc de test autorisé** (valeurs issues de `config/mca.env`, utilisé uniquement sur **L2, L7 et L8b**) : machine `MacStudio2`, cluster `kiac` **`mca-cluster`**, contexte **`mca-cluster-context`** (`kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache`), hôtes **`*.mca.local`**, serveur IA local `http://192.168.64.1:8000/v1` (`oMLX`).
- **Interdits permanents** : jamais `RECREATE_CLUSTER=1`, `--destroy`, `mca-platform teardown`, `mca-platform reset platform`, `kiac delete cluster`, suppression de PVC (à la seule exception explicitement autorisée par la décision `15.2` pour l'unique PVC `Pending` `woodpecker/maven-cache` après contrôle préalable `Pending`/0 pod consommateur), modification de `.local/backups/forgejo-dump.zip`, ni **`container system stop` / `restart` dès qu'un cluster `kiac` existe** (MCA-389).

### 1.2 Message de lancement du superviseur (à coller tel quel pour lancer le mode supervisé)

```text
Tu es le superviseur de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test). J'autorise l'exécution du plan de MCA-411 et l'orchestration pour cette tâche : tu vérifies d'abord les prérequis, puis tu confies les lots L0 à L8b décrits dans le supervision.md de MCA-411, un par un dans l'ordre, à des agents d'exécution (en t'arrêtant pour mon arbitrage si L0 conclut NO-GO sur un outil obligatoire, et en me demandant d'ouvrir une session dédiée pour les lots sur banc réel L2, L7 et L8b). Lis d'abord AGENTS.md, PROJECT_RULES.md §4, puis design.md, plan.md et supervision.md de MCA-411 sur main en entier. Tu ne codes rien, tu ne corriges rien, tu ne fusionnes rien sans mon accord explicite ; tu vérifies chaque lot dans ton propre clone jetable /tmp/mca-supervision-<session> avant de confier le suivant. À chaque écart qui engage un choix nouveau, tu t'arrêtes et tu me poses la question au format d'arbitrage.
```

*(Si l'utilisateur préfère piloter directement un agent d'exécution sans superviseur, il peut coller directement le prompt du lot L0 au §4 ci-dessous.)*

### 1.3 Ce que le superviseur fait et ne fait pas

- **Fait** : vérifier les prérequis et le SHA de référence `origin/main` avant chaque lot ; confier **un seul lot à la fois** (§2) ; vérifier que la branche `origin/mca-411-alleger-et-accelerer` contient bien les commits annoncés ; exécuter les vérifications ciblées du lot (§4) dans son clone jetable `/tmp/mca-supervision-<session>` (sans rejouer inutilement des preuves déjà validées et non touchées, `AGENTS.md` §3) ; écrire l'entrée de supervision dans `comments.md` sur `main` (§3, uniquement après la fin de session de l'exécuteur) ; pousser `main` ; rendre compte à l'utilisateur ; à la fin de L8b, proposer la commande de fusion sans l'exécuter.
- **Ne fait pas** : écrire du code, corriger un test, modifier `/Users/fire/code/projects/me/MCA` pendant qu'un agent d'exécution y travaille (MCA-324), lancer `git merge`, installer un outil hôte sans accord, supprimer un PVC non autorisé, lancer `container system stop`/`restart`, lire un secret (`.local/secrets/`, `~/.omlx/api_key`), ni croire un compte rendu sans vérification objective.

### 1.4 Le dossier de travail du superviseur

Après chaque lot terminé et poussé par l'exécuteur sur `origin/mca-411-alleger-et-accelerer`, le superviseur prépare un clone jetable propre à sa session en ciblant explicitement l'URL distante `origin` (et non un dossier local non synchronisé) et en reliant le cache Go hors ligne (nécessaire avant L1b car `mca-build` lit `.local/go-cache` relativement à la racine) :

```bash
SESSION_DIR="/tmp/mca-supervision-$(date +%Y%m%d-%H%M%S)"
REMOTE_URL="$(git -C /Users/fire/code/projects/me/MCA remote get-url origin)"
git clone -q --no-hardlinks /Users/fire/code/projects/me/MCA "$SESSION_DIR"
git -C "$SESSION_DIR" remote set-url origin "$REMOTE_URL"
git -C "$SESSION_DIR" fetch -q origin
git -C "$SESSION_DIR" switch -q -C mca-411-alleger-et-accelerer origin/mca-411-alleger-et-accelerer
git -C "$SESSION_DIR" rev-parse --short HEAD
git -C "$SESSION_DIR" log -n 5 --oneline
mkdir -p "$SESSION_DIR/.local"
ln -sfn /Users/fire/code/projects/me/MCA/.local/go-cache "$SESSION_DIR/.local/go-cache"
ln -sfn /Users/fire/code/projects/me/MCA/.local/go-path "$SESSION_DIR/.local/go-path"
```

Règle stricte sur les variables d'environnement :
- Pour les tests Go et `mca-check` dans `$SESSION_DIR` uniquement, passer par commande : `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/test-state.json" ...`.
- **Ne jamais exporter `MCA_STATE_FILE` globalement** avant une commande réelle sur le banc (`mca-platform day0`, `platform`, `reset`).

Une fois le lot vérifié et la session de l'exécuteur close, le superviseur ajoute son entrée dans `comments.md` sur `main`, commite (`MCA-411 : supervision du lot Lx, vérifié`) et pousse `origin/main`, puis supprime `$SESSION_DIR` (et à la fin du chantier, met à jour le dossier principal avec `git pull --ff-only` s'il est propre et sur `main`).

---

## 2. Comment confier un lot

| Lot | Objet (`plan.md`) | Gestes utilisateur | Durée indicative | Façon de confier |
|---|---|---|---|---|
| **L0** | §3 L0 : qualification hors ligne `Biome` + `Bearer` (`v0.48.4`, repli `Opengrep v2`) + `Trivy config`/SBOM + `Kubeconform` dans Apple `container` (`arm64` + `amd64`, 3 bases, réseau coupé prouvé, corpus `testdata` versionné, sans reset ni cluster) | Aucun (arbitrage seulement si NO-GO outil obligatoire) | 45–90 min | Sous-agent d'exécution |
| **L1a** | §3 L1a : parallélisation des tests `internal/platform/ops` (`Runner` injectable, isolation env, `t.Parallel()`, mesure avant/après) | Aucun | 60–90 min | Sous-agent d'exécution |
| **L1b** | §3 L1b : `mca-build` parallélisé multi-arch + `GOMODCACHE`, dédoublonnage `mca-worker-ui` (`3.4`, 3 navigateurs vérifiés), retrait `woodpecker-agent-0`, retrait `cache-for-building-pvc.yaml` (`15.2`), `argocd-dex`/`notifications`, nettoyage `.local/test-tmp/` | Aucun | 45–75 min | Sous-agent d'exécution |
| **L2** | §3 L2 : correctif R15 (`reset acceptance`, `recetteDir`, ordre, pagination, erreurs) + mesure séquentielle puis parallélisée `4.2` (`fstrim` unique), cycle court `day0 --reload <role>` (commit GitOps), `offline-images --only` incrémental, `day0 --verify` parallélisé, `projects test-pr --watch`, `commands.toml` / `all-commands.md` | Aucun (banc réel : attentes) | 60–90 min | **Session ouverte par l'utilisateur** (banc réel) |
| **L3a** | §3 L3a : contrat `quality.static_analysis`, table de migration `quality.sonar`, rejet double déclaration et bloc invalide (fail-closed), compatibilité historique `state.json` (`13.1`) | Aucun | 30–60 min | Sous-agent d'exécution |
| **L3b** | §3 L3b : kit hors ligne multi-arch (`arm64` + `amd64` séparés), épinglage SHA-256 L0, image `local/mca-quality-tools`, outils + `mca-ci-step` dans `mca-worker-repair` et `mca-worker-ui`, câblage atomique `MCA_IMAGE_QUALITY_TOOLS` | Aucun | 60–90 min | Sous-agent d'exécution |
| **L4a** | §3 L4a : porte qualité CI standard (`10.1`, `11.1`, `13.1`) avant `install`, rapport authentifié avant code candidat, anti-contournement humain+IA, `QualityResult`/`QualityIssue`, dette comparable, `docs/architecture/controller.md` | Aucun | 60–90 min | Sous-agent d'exécution |
| **L4b** | §3 L4b : rejeu local exact (`mca-ci-step quality-check --local`) à l'étape 9 de `RunRepair` dans `repair_node` et `ui_runner` + test `validateTitle('NaN')` dans `code/demo-app/test.js` | Aucun | 45–75 min | Sous-agent d'exécution |
| **L5** | §3 L5 : couverture LCOV native en Go (`2.1`), découplage SAST, équivalence `demo-app`, mesure initiale idempotente, promotion fast-forward, stockage durable hors `purgeEvidence`, restitution Forgejo, retrait `coverage-main` | Aucun | 45–75 min | Sous-agent d'exécution |
| **L6** | §3 L6 : `trivy config` (`Dockerfile` + manifestes rendus, `14.1`), SBOM CycloneDX informatif (inventaire sources/dépendances), `Kubeconform -strict` sur YAML rendus Helm/Kustomize (`12.1`) | Aucun | 45–75 min | Sous-agent d'exécution |
| **L7** | §3 L7 : recette réelle de bascule sur `MacStudio2` (`mca-cluster`) avant retrait Sonar : `offline-images`, `day0 --verify`, CI-5, CI-6 + contre-preuve humaine, `legacy` + `11.1`, PANNE-3 (`fault quality`), `test-pr --watch`, **retour arrière AVANT reset**, puis R15 | Mot de passe Mac uniquement si `/etc/hosts` à corriger | 60–90 min | **Session ouverte par l'utilisateur** (banc réel) |
| **L8a** | §3 L8a : retrait complet SonarQube dans le code/manifestes/CLI/docs, tests installation neuve + mise à niveau 25.1, rédaction `docs/architecture/security.md`, alignement docs, `merge-tree`, `mca-check --all` final | Aucun | 60–90 min | Sous-agent d'exécution |
| **L8b** | §3 L8b : bascule réelle sans SonarQube sur `MacStudio2`, arrêt/suppression explicite des charges orphelines Sonar (PVC conservés), `helm upgrade argocd` (C3), preuve exploitation sans Sonar + mesures finales avant/après | Accord éventuel séparé plus tard si purge PVC souhaitée | 45–75 min | **Session ouverte par l'utilisateur** (retrait live) |

---

## 3. Entrée de supervision dans le fil de MCA-411, après chaque lot vérifié

Après chaque lot vérifié, le superviseur écrit une entrée dans le `comments.md` de MCA-411 sur `main` :
- titre : `## AAAA-MM-JJ HH:MM — <nom du superviseur> (<modèle>, supervision)` ;
- un paragraphe = une seule ligne ; SHA testé (`origin/mca-411-alleger-et-accelerer`) et SHA de référence `origin/main` ; chaque contrôle en `commande → résultat` (sans secret) ; mention de la machine (`scutil --get LocalHostName`), du cluster (`mca-cluster`) et du commit exact pour toute preuve réelle (MCA-361) ; verdict `GO` ou `NO-GO` ;
- commit sur `main` : `MCA-411 : supervision du lot Lx, vérifié` (≤ 72 car.), poussé aussitôt sur `origin/main`.

---

## 4. Les lots : prérequis, prompt à confier, puis vérification du superviseur

### Lot L0 — Qualification hors ligne des analyseurs (`arm64` + `amd64`, sans cluster ni reset)

**Prérequis vérifiés par le superviseur** :
- `git -C /Users/fire/code/projects/me/MCA status --short` → vide.
- `git -C /Users/fire/code/projects/me/MCA rev-parse --short origin/main` → SHA de référence noté.
- `git -C /Users/fire/code/projects/me/MCA branch -r | grep mca-411-alleger-et-accelerer` → présent.
- Apple `container` disponible (`container --version`) ; **aucune action sur `mca-cluster`**.

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L0 : qualification hors ligne des analyseurs dans Apple container (arm64 et amd64), sans toucher au cluster ni lancer aucune remise à zéro. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et ton compte rendu de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-411-alleger-et-accelerer. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

Commandes d'entrée obligatoires (les documents du ticket vivent sur main, pas sur la branche de code) :
- git fetch origin main mca-411-alleger-et-accelerer
- git switch mca-411-alleger-et-accelerer && git branch --show-current
- Lire en entier : AGENTS.md ; PROJECT_RULES.md §4 ; puis via `git show origin/main:issues/present/0411/<fichier>` : design.md, reviews.md et plan.md (§1, §2.2, §3 L0). Consigner le SHA exact de `origin/main` lu.

Accord de l'utilisateur : « J'autorise l'exécution du lot L0 du plan de MCA-411 (création du corpus reproductible dans `code/internal/cistep/testdata/quality-corpus/`, acquisition vérifiée et qualification hors ligne dans Apple container sur arm64 et amd64 de Biome v2.6.10, Bearer v2.1.3 + bearer-rules v0.48.4, Trivy v0.77.0 config/SBOM et Kubeconform, sans modifier aucun code de production ni toucher au cluster), et rien d'autre. »

Règles :
- Aucune modification du code de production, des manifestes GitOps ni des secrets ; aucune commande `kubectl`, `mca-platform reset` ou action sur `mca-cluster`.
- Créer et commiter sur `mca-411-alleger-et-accelerer` le corpus durable `code/internal/cistep/testdata/quality-corpus/` (zéro `.py`/`.sh`/`.rb` suivi dans Git) contenant tous les cas de `plan.md` §3 L0 : témoin sain `code/demo-app/` (SAST/lint uniquement, séparé de ses dépendances OSV vulnérables), `ci5-nan-bug.js` + `ci5-nan-fixed.js` (vérifiant le titre littéral `'NaN'`), `legacy-out-of-scope.js`, 5 cas SAST JS/TS obligatoires (XSS, injection SQL/NoSQL, injection de commande, traversée de chemin, exécution arbitraire `eval`) + 5 variantes corrigées + entrées innocentes + 1 cas exploratoire inter-fichiers, `Dockerfile.clean` + `Dockerfile.root-priv`, et manifestes K8s (valide, invalide, CRD Argo CD / Gateway API). Ne pas effacer ce corpus.
- Séparer strictement acquisition (dans `/tmp/mca411-l0-cache` : version exacte sans mention floue, architecture, URL officielle, vérification de provenance amont, licence, SHA-256) et exécution hors ligne.
- Exécuter les tests Linux exclusivement via Apple `container` (jamais `container system stop` ni `restart`, MCA-389) sur `linux/arm64` ET `linux/amd64` (noter explicitement que `amd64` sur Mac est émulé sous Rosetta), dans les 3 images de base réelles (`alpine:3.19.1`, `python:3.12-bookworm`, `playwright:v1.64.0-noble`), à cache d'analyse vide, en prouvant l'isolation réseau par une sonde négative d'egress IP ET DNS (sans relais hôte).
- Produire dans `.local/state/mca411-l0-notes.txt` : (1) tableau d'acquisition complet (versions exactes dont Kubeconform et `trivy-checks`, provenances, licences, SHA-256) ; (2) preuve sonde négative réseau + compatibilité libc sur les 3 bases + architecture ELF ; (3) matrice par fichier du corpus (règle, catégorie `bug`/`security_critical`/`security`/`info`, code retour, faux positifs) ; (4) table règle → catégorie prête pour L4a ; (5) comparaison factuelle à périmètre identique face à la référence SonarQube (durée scan, pic RAM, détections) ; (6) verdict GO/NO-GO pour chaque outil obligatoire.
- Si Bearer (ou un autre outil obligatoire) échoue à un critère GO : qualifier immédiatement le repli Opengrep v2.1.0 (en vérifiant provenance et licence d'un pack de règles précis), consigner le résultat et conclure NO-GO pour arbitrage utilisateur.
- Nettoyer `/tmp/mca411-l0-cache` en fin de lot ; commiter uniquement `code/internal/cistep/testdata/quality-corpus/` (`MCA-411 : …`, ≤ 72 car.) et pousser sur `origin/mca-411-alleger-et-accelerer`. Lancer `go -C code run ./cmd/mca-tools check-project-rules --root "$PWD"`.
- À la fin comme à tout arrêt : `git status --short` et `git log @{u}..` vides, dits dans le compte rendu. Ne pas écrire dans `comments.md`.

Vérifiable à la fin : corpus commité et poussé, `check-project-rules` conforme, `.local/state/mca411-l0-notes.txt` complet (acquisition, sonde négative réseau, matrice par cas sur arm64 + amd64, table règle → catégorie, comparatif Sonar, verdict GO/NO-GO).

Puis arrête-toi et rends un compte rendu en français : SHA `origin/main` lu, commits, preuves vérifiées, verdict GO/NO-GO, écarts éventuels et commandes lancées. Ne commence pas le lot suivant.
```

**Vérification du superviseur** :
1. Dans `$SESSION_DIR` : `git diff --stat origin/main..HEAD` ne touche que `code/internal/cistep/testdata/quality-corpus/` (plus l'étude de marché préexistante) ; `go -C "$SESSION_DIR/code" run ./cmd/mca-tools check-project-rules --root "$SESSION_DIR"` → `CONFORMES`.
2. Relire `/Users/fire/code/projects/me/MCA/.local/state/mca411-l0-notes.txt` et contrôler : provenance + SHA-256 de chaque binaire/règle/schéma, sonde négative IP+DNS, compatibilité sur les 3 bases (`alpine:3.19.1`, `python:3.12-bookworm`, `playwright:v1.64.0-noble`), résultats cas par cas sur `arm64` ET `amd64`, table règle → catégorie, comparatif SonarQube.
3. Si `NO-GO` sur un outil obligatoire → **arrêt et arbitrage utilisateur** avant L3b. Si `GO` → consigner la synthèse dans `comments.md` sur `main`, commiter et pousser.

---

### Lot L1a — Accélération des tests Go `internal/platform/ops` (`A1`)

**Prérequis vérifiés par le superviseur** :
- Lot L0 validé (`GO`) dans `comments.md` sur `main`.
- `git -C /Users/fire/code/projects/me/MCA status --short` → vide.

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L1a : accélération et parallélisation des tests Go de `code/internal/platform/ops`. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et ton compte rendu de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-411-alleger-et-accelerer. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

Commandes d'entrée obligatoires :
- git fetch origin main mca-411-alleger-et-accelerer
- git switch mca-411-alleger-et-accelerer && git branch --show-current
- Lire en entier : AGENTS.md ; PROJECT_RULES.md §4 ; via `git show origin/main:issues/present/0411/<fichier>` : plan.md (§2.7 A1, §3 L1a) et reviews.md (section L1).

Accord de l'utilisateur : « J'autorise l'exécution du lot L1a du plan de MCA-411 (injection d'une interface Runner dans `code/internal/platform/ops`, isolation de l'environnement et parallélisation des tests unitaires sans retrait de couverture), et rien d'autre. »

Règles :
- Travaille uniquement sur `mca-411-alleger-et-accelerer` (jamais sur `main`). Un sujet réglé et vérifié = un commit `MCA-411 : …` ≤ 72 car., poussé aussitôt.
- Mesurer d'abord la durée de référence avant modification (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l1a-state.json go -C code test -race -count=1 ./internal/platform/ops`).
- Introduire une interface `Runner` injectable dans `code/internal/platform/ops` (modèle `internal/platform/day0`), isoler les mutations d'environnement globales (`reset_teardown.go:63-69`, 26 `t.Setenv("PATH", ...)`), délais et ressources temporaires partagées, remplacer les scripts `/bin/sh` sur disque par un faux `Runner` en mémoire et activer `t.Parallel()` sans supprimer aucun scénario testé.
- Interdits propres au lot : aucune fusion, aucune modification hors `code/internal/platform/ops/`, aucune action sur le cluster, ne pas lancer `mca-check --all`.
- Contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l1a-state.json`) : `go -C code test -race -count=1 ./internal/platform/ops` et `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules`.
- Consigner les durées avant/après dans `.local/state/mca411-l1a-notes.txt`.
- À la fin comme à tout arrêt : tout commiter et pousser ; `git status --short` et `git log @{u}..` vides.

Vérifiable à la fin : commits poussés, `go test -race -count=1 ./internal/platform/ops` vert avec gain net mesuré, `go-vet`/`golangci-lint`/`check-project-rules` verts, zéro scénario supprimé, `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : commits, mesures avant/après, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `time GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" test -race -count=1 ./internal/platform/ops` → `PASS`, gain net constaté.
2. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules` → `EXIT=0`.

---

### Lot L1b — `mca-build` parallélisé, dédoublonnage `mca-worker-ui` (`3.4`) et empreinte (`C2`, `C3`, `C5`)

**Prérequis vérifiés par le superviseur** :
- Lot L1a validé (`GO`).
- Décision **`15.2`** actée dans `comments.md` : retrait autorisé de `cache-for-building-pvc.yaml` (pour l'unique PVC `Pending` `woodpecker/maven-cache`).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L1b : parallélisation de `mca-build` multi-arch, dédoublonnage `mca-worker-ui` (3.4) et nettoyage d'empreinte (C2, C3, C5). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et ton compte rendu de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-411-alleger-et-accelerer. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

Commandes d'entrée obligatoires :
- git fetch origin main mca-411-alleger-et-accelerer
- git switch mca-411-alleger-et-accelerer && git branch --show-current
- Lire en entier : AGENTS.md ; PROJECT_RULES.md §4 ; via `git show origin/main:issues/present/0411/<fichier>` : design.md (§5.1 décisions 3.4 et 15.2) et plan.md (§2.7, §3 L1b).

Accord de l'utilisateur : « J'autorise l'exécution du lot L1b du plan de MCA-411 (parallélisation `mca-build` avec manifeste atomique et respect de GOMODCACHE, alignement `playwright-core` sur `mca-worker-ui` avec vérification réelle des 3 navigateurs, désactivation de `woodpecker-agent-0` + diagnostics, retrait de `cache-for-building-pvc.yaml` selon la décision `15.2`, désactivation `argocd-dex-server` et `argocd-notifications-controller` dans `RenderArgoCDValues`, et nettoyage `.local/test-tmp/`), avec ses tests, et rien d'autre. »

Règles :
- Travaille uniquement sur `mca-411-alleger-et-accelerer` (jamais sur `main`). Un sujet réglé et vérifié = un commit `MCA-411 : …` ≤ 72 car., poussé aussitôt.
- Dans `code/cmd/mca-build` : conserver `-cmds` et `-targets` existants, paralléliser les compilations (worker pool borné), collecter les résultats avant d'écrire atomiquement `MANIFEST.sha256` trié (préserver les cibles non reconstruites, ne jamais écrire un manifeste valide en cas d'échec partiel), et respecter `GOMODCACHE`/`GOPATH` déjà présents dans l'environnement (repli `.local/go-cache`).
- Dans `code/cmd/mca-worker-ui/Dockerfile`, `code/images/mcp/` et `code/images/mca-browser-check.js` (décision `3.4`) : aligner `playwright-core` entre `@playwright/test` et `@playwright/mcp` (`overrides` npm si nécessaire) pour supprimer uniquement le second Chromium dupliqué ; étendre `mca-browser-check.js` pour lancer réellement Chromium (révision Test ET MCP), Firefox et WebKit ; construire et vérifier l'image dans Apple `container` (jamais `container system stop`/`restart`). En cas d'incompatibilité prouvée de `@playwright/mcp` `0.0.83`, conserver les 3 navigateurs officiels intacts et documenter le dédoublonnage comme non acquis dans `.local/state/mca411-l1b-notes.txt`.
- Désactiver `agent.enabled: false` dans `code/gitops/infra-gitops/woodpecker/helm-values/woodpecker-values.yaml` (conserver `woodpecker-mca-agent`), et mettre à jour `code/internal/platform/ops/platform.go:32` et `code/internal/tools/diagnostichelper/layers.go:1693`.
- PVC `woodpecker/maven-cache` (décision `15.2` actée) : retirer le fichier `code/gitops/infra-gitops/woodpecker/resources/cache-for-building-pvc.yaml` (l'application effective sur `mca-cluster` se fait en L7 après contrôle préalable `Pending`/0 pod consommateur ; aucun autre PVC ne doit être touché).
- Désactiver `dex` et `notifications` dans `RenderArgoCDValues()` (`code/internal/platform/day0/render.go`).
- Supprimer le résidu local `.local/test-tmp/mca-256-go-build` et ajouter une purge des dossiers temporaires obsolètes.
- Interdits propres au lot : aucune fusion, aucune action sur `mca-cluster`, aucun retrait SonarQube, ne pas lancer `mca-check --all`.
- Contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l1b-state.json`) : `go -C code test -race -count=1 ./cmd/mca-build ./internal/platform/day0 ./internal/platform/ops ./internal/tools/diagnostichelper`, `go -C code run ./cmd/mca-build && go -C code run ./cmd/mca-build -verify`, `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules`.
- Consigner mesures et preuves navigateur dans `.local/state/mca411-l1b-notes.txt`.
- À la fin comme à tout arrêt : tout commiter et pousser ; `git status --short` et `git log @{u}..` vides.

Vérifiable à la fin : commits poussés, tests ciblés + `mca-build` 3 cibles + `-verify` verts, preuve exécution 3 navigateurs (ou repli documenté) dans `.local/state/mca411-l1b-notes.txt`, `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : commits, mesures, résultat `3.4`, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" test -race -count=1 ./cmd/mca-build ./internal/platform/day0 ./internal/tools/diagnostichelper` → `PASS`.
2. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-build && go -C "$SESSION_DIR/code" run ./cmd/mca-build -verify` → `EXIT=0`, 3 architectures présentes dont `linux-amd64`.
3. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules` → `EXIT=0`.
4. Relire `.local/state/mca411-l1b-notes.txt` (preuve Chromium/Firefox/WebKit et conformité `15.2`).

---

### Lot L2 — Correctif R15, remise à zéro `4.2`, cycle court multi-rôles, `offline-images`, `day0 --verify` et `test-pr --watch`

**Prérequis vérifiés par le superviseur** :
- Lot L1b validé (`GO`).
- Session dédiée ouverte par l'utilisateur (mesures réelles sur `MacStudio2` / `mca-cluster`).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L2 : correctif R15 + remise à zéro parallélisée en Go avec `fstrim` (4.2), cycle court multi-rôles `day0 --reload <role>`, `offline-images --only` incrémental, `day0 --verify` parallélisé et `projects test-pr --watch`. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et ton compte rendu de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-411-alleger-et-accelerer. Tu ne lis et n'écris que dans ce dossier et dans /tmp.
Banc autorisé (`config/mca.env`) : machine `MacStudio2`, cluster `kiac` `mca-cluster`, contexte `mca-cluster-context` (`kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache`), hôtes `*.mca.local`.

Commandes d'entrée obligatoires :
- git fetch origin main mca-411-alleger-et-accelerer
- git switch mca-411-alleger-et-accelerer && git branch --show-current
- Lire en entier : AGENTS.md (§2 inclus) ; PROJECT_RULES.md §4 ; `.claude/skills/cluster-health/SKILL.md` ; via `git show origin/main:issues/present/0411/<fichier>` : design.md (§3 Axes B/C/D, §5.1 décision 4.2), reviews.md (section L2) et plan.md (§2.7, §3 L2).

Accord de l'utilisateur : « J'autorise l'exécution du lot L2 du plan de MCA-411 (correctif R15 + parallélisation Go de `reset acceptance` / `stop-and-reset` avec `fstrim` unique par nœud, cycle court `day0 --reload <role>` par commit GitOps, `offline-images --only` incrémental, non-injection des bases de build, parallélisation des 3 sondes de `day0 --verify` + optimisation `storeMatchesArchive`, `projects test-pr --watch`, alignement `commands.toml` et `all-commands.md`), avec ses tests et mesures réelles, et rien d'autre. »

Règles :
- Travaille uniquement sur `mca-411-alleger-et-accelerer` (jamais sur `main`). Un sujet réglé et vérifié = un commit `MCA-411 : …` ≤ 72 car., poussé aussitôt.
- Écrire d'abord les tests Go unitaires couvrant : R15 (`recetteDir` aligné sur `projects.DefaultConfig().RecetteDir` / `ClosedRepos`, ordre `preuvesSupprimer`/`comptesDeTestSupprimer` avant `recetteVerifierVierge`, >50 objets avec 1re page protégée, protection `ci-admin/mca` et tiers, propagation erreurs HTTP/JSON/DELETE, trim unique par nœud via `reset acceptance` et `stop-and-reset`, messages `reset acceptance` corrigés), `SHA256SUMS` incrémental (`--only` suivi de `--check` complet, cohérence de `images.txt`/`versions.lock`/`offline-resources.tar.gz`/archives obsolètes, concurrence), parallélisation `day0 --verify` (ordre stable et codes `0`/`1`/`3`), `storeMatchesArchive` sur manifeste plateforme exacte, `--reload <role>` par commit GitOps `values-published.yaml`, et `projects test-pr --watch` (changement SHA/pipeline, timeout, codes retour, `--json`).
- **Ordre strict pour la mesure `4.2`** : appliquer d'abord `cluster-health` et noter l'état initial du banc ; (1) livrer le correctif R15 encore séquentiel et mesurer `MCA_JALONS=1 CONFIRM_RECETTE=1 mca-platform reset acceptance` (sans exporter `MCA_STATE_FILE` vers `/tmp`) comme référence propre ; (2) livrer la parallélisation Go (`errgroup`) + `RunTrimNodes` parallèle ; (3) re-mesurer `MCA_JALONS=1 CONFIRM_RECETTE=1 mca-platform reset acceptance` sur des données comparables.
- Ne pas ajouter d'option `--quick` sur `day0 --verify` (le mode complet parallélisé est l'unique mode) ; horodater la sortie `MCA_JALONS=1`.
- Rôles acceptés par `--only` et `--reload` en L2 : `controller`, `ci-tools`, `repair-node`, `ui-runner`, `renovate`, `restore` (`quality-tools` sera ajouté en L3b).
- Mettre à jour `code/internal/console/commands.toml`, `docs/manuals/commands/all-commands.md` et `docs/manuals/administrator/controller-short-cycle.md` dans le même commit que les options CLI (en anglais US standard).
- Mesurer aussi sur `MacStudio2` `MCA_JALONS=1 mca-platform day0 --verify` et un cycle court `mca-platform day0 --reload controller` ; consigner toutes les mesures (machine, cluster, commit) dans `.local/state/mca411-l2-notes.txt` et rétablir l'état trouvé du cluster.
- Interdits propres au lot : aucune fusion, jamais `container system stop`/`restart`, aucun secret lu, aucune recréation de cluster ni suppression de PVC, ne pas lancer `mca-check --all`.
- Contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l2-state.json`) : `go -C code test -race -count=1 ./internal/platform/... ./internal/console`, `go -C code run ./cmd/mca-console --verify --root "$PWD"`, `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules`.
- À la fin comme à tout arrêt : rétablir le cluster, tout commiter et pousser ; `git status --short` et `git log @{u}..` vides.

Vérifiable à la fin : commits poussés, tests ciblés et `mca-console --verify` verts, mesures réelles avant/après dans `.local/state/mca411-l2-notes.txt`, cluster rétabli, `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : commits, mesures avant/après, état du cluster, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" test -race -count=1 ./internal/platform/... ./internal/console` → `PASS`.
2. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-console --verify --root "$SESSION_DIR"` → `EXIT=0`.
3. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules` → `EXIT=0`.
4. Relire `.local/state/mca411-l2-notes.txt` (jalons horodatés `reset acceptance` séquentiel vs parallèle, `day0 --verify`, cycle court, état initial du cluster rétabli).

---

### Lot L3a — Contrat projet `quality.static_analysis` et migration fail-closed

**Prérequis vérifiés par le superviseur** :
- Lots L0, L1a, L1b, L2 validés (`GO`).
- Décision **`13.1`** actée : aucune clé d'exception manuelle qualité dans `config/projects.yaml`.

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L3a : contrat projet `quality.static_analysis`, migration transitoire depuis `quality.sonar` et comportement fail-closed. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et ton compte rendu de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-411-alleger-et-accelerer. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

Commandes d'entrée obligatoires :
- git fetch origin main mca-411-alleger-et-accelerer
- git switch mca-411-alleger-et-accelerer && git branch --show-current
- Lire en entier : AGENTS.md ; PROJECT_RULES.md §4 ; via `git show origin/main:issues/present/0411/<fichier>` : design.md (§5.1 décision 13.1) et plan.md (§2.1, §3 L3a).

Accord de l'utilisateur : « J'autorise l'exécution du lot L3a du plan de MCA-411 (contrat `quality.static_analysis`, compatibilité transitoire `quality.sonar`, rejet explicite des doubles déclarations et blocs invalides en validation et fail-closed côté contrôleur, préservation de l'historique `state.json`), avec ses tests, et rien d'autre. »

Règles :
- Travaille uniquement sur `mca-411-alleger-et-accelerer` (jamais sur `main`). Un sujet réglé et vérifié = un commit `MCA-411 : …` ≤ 72 car., poussé aussitôt.
- Écrire d'abord les tests Go pour toute la table de `plan.md` §2.1 : bloc `quality` absent/null (désactivé), `quality.sonar` objet valide (absent `enabled`, `true`, `false`, CSV `sources`/`exclusions`), `quality.sonar` booléen nu (refusé), `quality.static_analysis` (listes et CSV normalisés, chemins `..` ou shell spéciaux refusés), double déclaration `sonar` + `static_analysis` (refusée), bloc invalide en `infra-check`/Day-0 (refusé) et côté contrôleur (fail-closed `unavailable`, jamais désactivation silencieuse), et relecture d'un `state.json` historique avec dette existante.
- Appliquer la décision `13.1` : aucune clé d'exception manuelle qualité n'est ajoutée.
- Interdits propres au lot : aucune fusion, aucune action sur le cluster, ne pas modifier les Dockerfiles ni supprimer SonarQube, ne pas lancer `mca-check --all`.
- Contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l3a-state.json`) : `go -C code test -race -count=1 ./internal/core ./internal/store ./internal/cistep ./internal/controller` et `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules`.
- À la fin comme à tout arrêt : tout commiter et pousser ; `git status --short` et `git log @{u}..` vides.

Vérifiable à la fin : commits poussés, tests ciblés verts, `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : commits, cas couverts, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" test -race -count=1 ./internal/core ./internal/store ./internal/cistep ./internal/controller` → `PASS`.
2. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules` → `EXIT=0`.

---

### Lot L3b — Kit hors ligne multi-arch (`arm64` + `amd64`), image `local/mca-quality-tools` et câblage atomique

**Prérequis vérifiés par le superviseur** :
- Lots L0 (`GO` confirmé, aucun arbitrage outil ouvert) et L3a (`GO`) validés.

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L3b : kit hors ligne multi-architectures (`linux/arm64` + `linux/amd64`), image `local/mca-quality-tools`, embarquement des outils dans les deux workers IA et câblage atomique `MCA_IMAGE_QUALITY_TOOLS`. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et ton compte rendu de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-411-alleger-et-accelerer. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

Commandes d'entrée obligatoires :
- git fetch origin main mca-411-alleger-et-accelerer
- git switch mca-411-alleger-et-accelerer && git branch --show-current
- Lire en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `.local/state/mca411-l0-notes.txt` ; via `git show origin/main:issues/present/0411/<fichier>` : plan.md (§2.2, §3 L3b).

Accord de l'utilisateur : « J'autorise l'exécution du lot L3b du plan de MCA-411 (épinglage SHA-256 des outils/règles/schémas qualifiés en L0, construction de `local/mca-quality-tools`, intégration identique de `mca-ci-step` et des analyseurs dans `local/mca-worker-repair` ET `local/mca-worker-ui`, levée du codage en dur `arm64` avec kits séparés par architecture, et câblage atomique de `MCA_IMAGE_QUALITY_TOOLS` + rôle `quality-tools`), avec ses tests, et rien d'autre. »

Règles :
- Travaille uniquement sur `mca-411-alleger-et-accelerer` (jamais sur `main`). Un sujet réglé et vérifié = un commit `MCA-411 : …` ≤ 72 car., poussé aussitôt.
- Épingler strictement toutes les versions, provenances, licences (notices conservées) et SHA-256 issus de `.local/state/mca411-l0-notes.txt` dans `config/downloads.txt` et `code/images/` (base `mca-quality-tools` par digest `sha256:`, jamais de tag mutable, jamais `get.trivy.dev`).
- Embarquer `mca-ci-step`, les binaires/règles/configurations `/etc/mca-quality/` et `/etc/mca-quality/policy.digest` à l'identique dans `local/mca-quality-tools`, `local/mca-worker-repair` ET `local/mca-worker-ui`.
- Lever le codage en dur `linux/arm64` dans `code/cmd/mca-build/images.go`, `code/internal/platform/day0/verify_images.go` et séparer les sorties par architecture dans `code/internal/platform/ops/offline.go` (afin que `arm64` et `amd64` ne s'écrasent jamais).
- Câbler **`MCA_IMAGE_QUALITY_TOOLS` de façon atomique** dans `localImageVars` (`core/pipelines.go`), `RequireLocalImages` (`core/paths.go`), `values.yaml`, `controller.yaml`, `day0/install.go`, `day0/verify.go`, `ops/offline.go`, et ajouter le rôle `quality-tools` à `--only` et `--reload`.
- Écrire d'abord les tests Go : sélection d'architecture, empreintes SHA-256 du paquet de règles, refus d'archive altérée ou de mauvaise architecture, `RequireLocalImages`.
- Vérifier dans Apple `container` (jamais `container system stop`/`restart`) l'import et l'exécution hors ligne (cache vide, réseau coupé prouvé) de `local/mca-quality-tools`, `local/mca-worker-repair` et `local/mca-worker-ui` sur `linux/arm64` ET `linux/amd64` (noter émulation Rosetta), et consigner les preuves dans `.local/state/mca411-l3b-notes.txt`.
- Interdits propres au lot : aucune fusion, aucune action sur `mca-cluster`, ne pas supprimer SonarQube, aucune archive `.tar` ni secret dans Git, ne pas lancer `mca-check --all`.
- Contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l3b-state.json`) : `go -C code test -race -count=1 ./internal/core ./internal/platform/oci ./internal/platform/ops ./internal/platform/day0 ./cmd/mca-build` et `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules`.
- À la fin comme à tout arrêt : tout commiter et pousser ; `git status --short` et `git log @{u}..` vides.

Vérifiable à la fin : commits poussés, tests ciblés verts, preuves hors ligne `arm64` + `amd64` des 3 images dans `.local/state/mca411-l3b-notes.txt`, `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : commits, preuves multi-arch, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" test -race -count=1 ./internal/core ./internal/platform/oci ./internal/platform/ops ./internal/platform/day0 ./cmd/mca-build` → `PASS`.
2. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules` → `EXIT=0`.
3. Vérifier dans `git -C "$SESSION_DIR" diff --stat origin/main..HEAD` l'absence de `.tar` ou de secret, et dans `.local/state/mca411-l3b-notes.txt` les preuves hors ligne `arm64` + `amd64` des 3 images.

---

### Lot L4a — Porte qualité CI standard (`10.1`, `11.1`), intégrité et contrat contrôleur

**Prérequis vérifiés par le superviseur** :
- Lot L3b validé (`GO`).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L4a : porte qualité CI standard (10.1), escalade failles graves (11.1, 13.1), intégrité anti-contournement humain + IA et contrat contrôleur. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et ton compte rendu de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-411-alleger-et-accelerer. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

Commandes d'entrée obligatoires :
- git fetch origin main mca-411-alleger-et-accelerer
- git switch mca-411-alleger-et-accelerer && git branch --show-current
- Lire en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `docs/architecture/controller.md` ; `.local/state/mca411-l0-notes.txt` (table règle → catégorie) ; via `git show origin/main:issues/present/0411/<fichier>` : design.md (§5.1 décisions 11.1 et 13.1) et plan.md (§2.3, §3 L4a).

Accord de l'utilisateur : « J'autorise l'exécution du lot L4a du plan de MCA-411 (étape unique `quality-gate` après `security-gate` et avant `install`/`regression`, copie lecture seule, envoi authentifié avant exécution du code candidat, anti-contournement humain + IA distinguant commentaires et chaînes littérales, enrichissement `QualityResult`/`QualityIssue`, escalade 11.1 bloquante simple sur tous les chemins selon 13.1, solde de dette comparable et mise à jour de `docs/architecture/controller.md`), avec ses tests, et rien d'autre. »

Règles :
- Travaille uniquement sur `mca-411-alleger-et-accelerer` (jamais sur `main`). Un sujet réglé et vérifié = un commit `MCA-411 : …` ≤ 72 car., poussé aussitôt.
- Écrire d'abord les tests Go pour tous les cas de `plan.md` §3 L4a : modes strict et `security-first` (`bug` vs `security_critical` vs `security`, constats mixtes), `decideQuality` / `repairFailed` / `no_patch` / plafond / relance, rapport absent/illisible/0 fichier/fichier attendu omis (`unavailable`), lien symbolique sortant refusé, directives de suppression (`// NOSONAR`, `biome-ignore`, `bearer:disable`, `bearer.ignore`, `nosemgrep`, `nosem`, `trivy:ignore`) en commentaire (humain ET IA → `integrity_violation`, jamais tolérée) vs chaîne littérale innocente (`pass`), fausse preuve candidate, réponse tardive, 2 exécutions même SHA, `policy_digest` inattendu, solde de dette refusé sur `disabled`/`unavailable`/périmètre rétréci, et maintien du blocage sur tests unitaires rouges même après tolérance qualité.
- Ne pas créer de champ `Status` doublon sur `QualityResult` (conserver `Verdict` + `Raw`, ajouter `PipelineNumber`, `PolicyDigest`, `ScopeDigest`, `ExpectedFiles`, `AnalyzedFiles`, et `Category` + `Engine` sur `QualityIssue`).
- Mettre à jour `docs/architecture/controller.md` dans le même commit.
- Interdits propres au lot : aucune fusion, ne pas toucher au cluster, ne pas retirer SonarQube, ne pas lancer `mca-check --all`.
- Contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l4a-state.json`) : `go -C code test -race -count=1 ./internal/core ./internal/store ./internal/cistep ./internal/controller` et `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc`.
- À la fin comme à tout arrêt : tout commiter et pousser ; `git status --short` et `git log @{u}..` vides.

Vérifiable à la fin : commits poussés, tests ciblés et `controller-doc` verts, `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : commits, cas couverts, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" test -race -count=1 ./internal/core ./internal/store ./internal/cistep ./internal/controller` → `PASS`.
2. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc` → `EXIT=0`.

---

### Lot L4b — Rejeu local exact dans les deux workers IA (`mca-worker-repair` et `mca-worker-ui`)

**Prérequis vérifiés par le superviseur** :
- Lot L4a validé (`GO`).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L4b : rejeu qualité local exact dans les deux workers IA (`repair_node` et `ui_runner`) et verrouillage du test `validateTitle('NaN')` dans `demo-app`. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et ton compte rendu de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-411-alleger-et-accelerer. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

Commandes d'entrée obligatoires :
- git fetch origin main mca-411-alleger-et-accelerer
- git switch mca-411-alleger-et-accelerer && git branch --show-current
- Lire en entier : AGENTS.md ; PROJECT_RULES.md §4 ; via `git show origin/main:issues/present/0411/<fichier>` : plan.md (§2.4, §3 L4b).

Accord de l'utilisateur : « J'autorise l'exécution du lot L4b du plan de MCA-411 (transmission du contrat qualité dans `JobSpec`, mise à jour `BuildRepairPrompt` avec `mca-ci-step quality-check --local`, rejeu qualité local à l'étape 9 de `RunRepair` sur l'arbre proposé complet pour `repair_node` et `ui_runner`, et ajout du test `validateTitle('NaN')` dans `code/demo-app/test.js`), avec ses tests, et rien d'autre. »

Règles :
- Travaille uniquement sur `mca-411-alleger-et-accelerer` (jamais sur `main`). Un sujet réglé et vérifié = un commit `MCA-411 : …` ≤ 72 car., poussé aussitôt.
- Écrire d'abord les tests Go simulés de bout en bout dans `code/internal/worker/worker_test.go` couvrant : réparation propre, défaut persistant (`no_patch`, patch bloqué), violation d'intégrité (`no_patch`), moteur indisponible/timeout (`infra`), patch hors périmètre, fichiers ajoutés bien analysés (jamais seulement `HEAD`), et les deux rôles `repair_node` et `ui_runner`.
- Ajouter dans `code/demo-app/test.js` l'assertion vérifiant que `validateTitle('NaN')` renvoie `{ ok: true, title: 'NaN' }`.
- Interdits propres au lot : aucune fusion, ne pas toucher au cluster, ne pas retirer SonarQube, ne pas lancer `mca-check --all`.
- Contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l4b-state.json`) : `go -C code test -race -count=1 ./internal/worker ./internal/controller`, `node --test code/demo-app/test.js` (si `node` disponible, sinon via Apple `container`), et `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules`.
- À la fin comme à tout arrêt : tout commiter et pousser ; `git status --short` et `git log @{u}..` vides.

Vérifiable à la fin : commits poussés, tests worker/controller et `demo-app/test.js` verts, `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : commits, cas couverts, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" test -race -count=1 ./internal/worker ./internal/controller` → `PASS`.
2. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules` → `EXIT=0`.

---

### Lot L5 — Couverture LCOV native en Go (`2.1`)

**Prérequis vérifiés par le superviseur** :
- Lot L4b validé (`GO`).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L5 : lecteur LCOV pur Go (2.1), découplage du SAST, stockage durable hors `purgeEvidence`, restitution Forgejo et suppression de la double exécution. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et ton compte rendu de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-411-alleger-et-accelerer. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

Commandes d'entrée obligatoires :
- git fetch origin main mca-411-alleger-et-accelerer
- git switch mca-411-alleger-et-accelerer && git branch --show-current
- Lire en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `code/demo-app/package.json` ; via `git show origin/main:issues/present/0411/<fichier>` : plan.md (§2.5, §3 L5).

Accord de l'utilisateur : « J'autorise l'exécution du lot L5 du plan de MCA-411 (parseur LCOV pur Go dans `mca-ci-step`, découplage total du SAST, suppression de la double exécution dans `regression` après preuve d'équivalence `demo-app`, distinction « non mesurée » vs `0,0 %`, mesure initiale idempotente à l'inscription, promotion du rapport sur fusion fast-forward y compris sur reprise, stockage durable hors `purgeEvidence`, restitution Forgejo + détail fichier/ligne, retrait `coverage-main` et mise à jour de `controller.md` et `business-rules.md`), avec ses tests, et rien d'autre. »

Règles :
- Travaille uniquement sur `mca-411-alleger-et-accelerer` (jamais sur `main`). Un sujet réglé et vérifié = un commit `MCA-411 : …` ≤ 72 car., poussé aussitôt.
- Zéro outil externe (`octocov` écarté) ; 100 % Go dans `code/internal/cistep/`.
- Écrire d'abord les tests Go pour : LCOV valide avec lignes `DA`, doublons fichier/ligne cumulés, vrai `0 %` (`LF > 0, LH == 0`), absent/vide/corrompu (`non mesurée`), indépendance totale vis-à-vis de `build.test` (informatif, jamais bloquant), découplage `quality.static_analysis.enabled: false`, fusion fast-forward au même SHA (et reprise), PR non mesurée préservant la dernière référence `main` avec son SHA, survie du détail `main` à `purgeEvidence`, et déclencheur initial idempotent `(project, baseline_sha)`.
- Mettre à jour `docs/architecture/controller.md` et `docs/manuals/administrator/business-rules.md` (passage de « absent = 0 % » à « non mesurée ») dans le même commit.
- Interdits propres au lot : aucune fusion, ne pas toucher au cluster, ne pas retirer SonarQube, ne pas lancer `mca-check --all`.
- Contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l5-state.json`) : `go -C code test -race -count=1 ./internal/core ./internal/store ./internal/cistep ./internal/controller` et `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc`.
- À la fin comme à tout arrêt : tout commiter et pousser ; `git status --short` et `git log @{u}..` vides.

Vérifiable à la fin : commits poussés, tests ciblés et `controller-doc` verts, `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : commits, cas couverts, preuve d'équivalence `demo-app`, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" test -race -count=1 ./internal/core ./internal/store ./internal/cistep ./internal/controller` → `PASS`.
2. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc` → `EXIT=0`.

---

### Lot L6 — Contrôles complémentaires CI standard (`12.1`) : `trivy config`, SBOM CycloneDX et `Kubeconform`

**Prérequis vérifiés par le superviseur** :
- Lot L5 validé (`GO`).
- Décision **`14.1`** actée : `Kubeconform` bloquant + courte liste critique `trivy config` qualifiée en L0 bloquante, reste informatif.

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L6 : intégration hors ligne en CI standard de `trivy config` (`Dockerfile` + manifestes rendus, 14.1), SBOM CycloneDX informatif (inventaire sources/dépendances) et `Kubeconform -strict` sur les YAML rendus Helm/Kustomize (12.1). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et ton compte rendu de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-411-alleger-et-accelerer. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

Commandes d'entrée obligatoires :
- git fetch origin main mca-411-alleger-et-accelerer
- git switch mca-411-alleger-et-accelerer && git branch --show-current
- Lire en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `.local/state/mca411-l0-notes.txt` ; via `git show origin/main:issues/present/0411/<fichier>` : design.md (§5.1 décisions 12.1 et 14.1) et plan.md (§2.6, §3 L6).

Accord de l'utilisateur : « J'autorise l'exécution du lot L6 du plan de MCA-411 (intégration hors ligne de `trivy config` selon 14.1 (courte liste critique L0 bloquante, reste informatif), génération SBOM CycloneDX informatif lié au SHA/pipeline/digest promu et validation `Kubeconform -strict` des manifestes rendus dans `infra-check` et `apps-gitops-validate`, sans `trivy image` ni `trivy-db`), avec ses tests, et rien d'autre. »

Règles :
- Travaille uniquement sur `mca-411-alleger-et-accelerer` (jamais sur `main`). Un sujet réglé et vérifié = un commit `MCA-411 : …` ≤ 72 car., poussé aussitôt.
- Zéro `trivy image`, zéro `trivy-db` (suivi dans MCA-413), zéro accès réseau (`--skip-check-update --offline-scan --skip-version-check --disable-telemetry`, schémas locaux pour `Kubeconform`).
- Appliquer la séparation exacte de `plan.md` §2.6 : `Dockerfile` déclaré + SBOM CycloneDX informatif (inventaire sources/dépendances, état `SBOM indisponible` non bloquant) sur PR applicative ; `kubeconform -strict -summary` bloquant + `trivy config` sur les YAML **rendus** Helm (`infra-check`) et Kustomize (`apps-gitops-validate`).
- Écrire d'abord les tests Go : `Dockerfile` sain vs fautif (selon 14.1 : liste critique L0 bloquante vs constat informatif), rendu Helm/Kustomize valide vs invalide vs rendu vide vs CRD, SBOM généré et non bloquant en erreur, zéro accès réseau.
- Prouver l'exécution hors ligne dans Apple `container` (`arm64` + `amd64`, réseau coupé) et consigner dans `.local/state/mca411-l6-notes.txt`.
- Interdits propres au lot : aucune fusion, ne pas toucher au cluster, ne pas retirer SonarQube, jamais `container system stop`/`restart`, ne pas lancer `mca-check --all`.
- Contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l6-state.json`) : `go -C code test -race -count=1 ./internal/core ./internal/cistep ./internal/controller` et `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc`.
- À la fin comme à tout arrêt : tout commiter et pousser ; `git status --short` et `git log @{u}..` vides.

Vérifiable à la fin : commits poussés, tests ciblés verts, preuves hors ligne dans `.local/state/mca411-l6-notes.txt`, `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : commits, preuves, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" test -race -count=1 ./internal/core ./internal/cistep ./internal/controller` → `PASS`.
2. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc` → `EXIT=0`.
3. Relire `.local/state/mca411-l6-notes.txt` (preuves hors ligne `arm64` + `amd64`, absence totale de `trivy-db`).

---

### Lot L7 — Recette réelle de bascule et preuve de retour arrière sur `MacStudio2` (avant retrait Sonar)

**Prérequis vérifiés par le superviseur** :
- Lots L0 à L6 validés (`GO`).
- Session dédiée ouverte par l'utilisateur (banc réel `MacStudio2` / `mca-cluster`).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L7 : recette réelle de bascule et preuve de retour arrière sur `MacStudio2` avant tout retrait de SonarQube. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et ton compte rendu de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-411-alleger-et-accelerer. Tu ne lis et n'écris que dans ce dossier et dans /tmp.
Banc autorisé (`config/mca.env`) : machine `MacStudio2`, cluster `kiac` `mca-cluster`, contexte `mca-cluster-context` (`kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache`), hôtes `*.mca.local`, oMLX `http://192.168.64.1:8000/v1`.

Commandes d'entrée obligatoires :
- git fetch origin main mca-411-alleger-et-accelerer
- git switch mca-411-alleger-et-accelerer && git branch --show-current
- Lire en entier : AGENTS.md (§2 inclus) ; PROJECT_RULES.md §4 ; `.claude/skills/cluster-health/SKILL.md` ; via `git show origin/main:issues/present/0411/<fichier>` : plan.md (§3 L7) et reviews.md (section L7).

Accord de l'utilisateur : « J'autorise l'exécution du lot L7 du plan de MCA-411 (implémentation de la panne réversible `fault quality` + diagnostic associé pour PANNE-3, déploiement de la nouvelle chaîne sur `mca-cluster`, exécution des 9 preuves réelles dont le retour arrière AVANT le reset, sans supprimer SonarQube ni aucun PVC non autorisé), et rien d'autre. »

Règles :
- Avant toute action sur le cluster, appliquer `cluster-health` et noter l'état initial (ex. `Pause` ou `Production`) pour le rétablir à la fin. Ne jamais exporter `MCA_STATE_FILE` vers `/tmp` pour les commandes réelles sur le banc.
- Interdits absolus : jamais `RECREATE_CLUSTER=1`, `--destroy`, `teardown`, `reset platform`, `kiac delete cluster`, suppression de PVC (seule exception explicitement actée par la décision `15.2` : avant synchronisation GitOps, vérifier `kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache get pvc -n woodpecker maven-cache` est `Pending` avec 0 pod consommateur, puis laisser Argo CD supprimer cet unique PVC ; tout autre PVC reste strictement intact), modification de `.local/backups/forgejo-dump.zip`, ni `container system stop`/`restart` (MCA-389).
- Livrer d'abord (avec tests Go) la panne réversible `fault quality` et son diagnostic `platform diagnose` pour PANNE-3, puis reconstruire les images locales nécessaires, déployer via `infra-gitops` et exécuter les **9 preuves dans l'ordre exact de `plan.md` §3 L7** : (1) `offline-images --check`, (2) `day0 --verify`, (3) CI-5 (`title === NaN`, rejeu local IA, `'NaN'` littéral préservé, promotion même digest), (4) CI-6 (pipeline applicatif refusé + contre-preuve humaine `biome-ignore`/`bearer:disable` distincte), (5) `legacy-out-of-scope.js` (`security-first` mode dégradé + dette) et escalade `11.1` (`security_critical`), (6) PANNE-3 (`fault quality` strict vs `security-first` + `platform diagnose`), (7) `projects test-pr demo-app --yes --watch`, (8) **retour arrière AVANT reset** (revenir à l'ancienne révision GitOps + contrat/contrôleur compatibles conjointement, prouver 1 pipeline vert sur l'ancienne révision, puis réappliquer la nouvelle révision), (9) R15 (`CONFIRM_RECETTE=1 mca-platform reset acceptance` + `day0 --verify` = 0, trim unique, preuves hors recette intactes).
- Conserver hors des historiques purgés les références exactes de retour arrière ; annuler toute modification temporaire ; consigner toutes les preuves (machine `scutil --get LocalHostName`, cluster `mca-cluster`, commit exact, durées, digests promus) dans `.local/state/mca411-l7-notes.txt`.
- Si une correction de code s'impose pendant la recette, commiter sur `mca-411-alleger-et-accelerer` (`MCA-411 : …`, ≤ 72 car.) et pousser aussitôt.
- À la fin comme à tout arrêt : rétablir l'état trouvé du cluster, tout commiter et pousser ; `git status --short` et `git log @{u}..` vides.

Vérifiable à la fin : `.local/state/mca411-l7-notes.txt` contenant les 9 preuves réelles datées et chronométrées (dont le retour arrière prouvé avant reset), `day0 --verify` = 0, cluster rétabli, `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : preuves observées, durées mesurées, corrections éventuelles et état du cluster. Ne commence pas le lot L8a.
```

**Vérification du superviseur** :
1. Relire `.local/state/mca411-l7-notes.txt` : vérifier les 9 points complets de `plan.md` §3 L7 (machine, cluster, commit, digests, retour arrière prouvé avant reset).
2. Vérifier `mca-platform day0 --verify` = 0 et `mca-platform platform status`.
3. Si un seul point manque ou échoue → `NO-GO` sur L8a tant que l'écart n'est pas résolu.

---

### Lot L8a — Retrait complet de SonarQube dans le code, `docs/architecture/security.md` et contrôle global

**Prérequis vérifiés par le superviseur** :
- GO formel du superviseur sur le lot **L7** consigné dans `comments.md` sur `main`.

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L8a : retrait complet de SonarQube dans le code, les manifestes et les manuels, rédaction de `docs/architecture/security.md`, alignement documentaire, contrôle `merge-tree` et `mca-check --all` final. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et ton compte rendu de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-411-alleger-et-accelerer. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

Commandes d'entrée obligatoires :
- git fetch origin main mca-411-alleger-et-accelerer
- git switch mca-411-alleger-et-accelerer && git branch --show-current
- Lire en entier : AGENTS.md ; PROJECT_RULES.md (§4, §5, §8) ; `.local/state/mca411-l0-notes.txt` ; via `git show origin/main:issues/present/0411/<fichier>` : plan.md (§2.8, §3 L8a) et reviews.md (section P2 Exactitude sécurité et L8).

Accord de l'utilisateur : « J'autorise l'exécution du lot L8a du plan de MCA-411 (retrait complet de SonarQube dans le code, les manifestes, la CLI et la documentation sans toucher au cluster, rédaction de `docs/architecture/security.md`, alignement de tous les documents y compris ceux lus par le code, contrôle d'intégration avec `origin/main` et `mca-check --all` complet), avec ses tests, et rien d'autre. »

Règles :
- Travaille uniquement sur `mca-411-alleger-et-accelerer` (jamais sur `main`). Ne modifie ni `AGENTS.md`, ni `PROJECT_RULES.md`, ni `.claude/` sur cette branche : liste dans ton compte rendu les lignes exactes à reporter sur `main` par le superviseur (MCA-341).
- Un sujet réglé et vérifié = un commit `MCA-411 : …` ≤ 72 car., poussé aussitôt.
- Écrire d'abord les tests de rendu pour une **installation neuve** ET une **mise à niveau depuis SonarQube 25.1** sans aucune dépendance résiduelle à SonarQube.
- Retirer toutes les références actives à SonarQube : `code/gitops/infra-gitops/sonarqube/`, `sonarqube-app.yaml`, `sonarqube-resources-app.yaml`, `code/cmd/mca-sonar-gate/`, `code/images/Dockerfile.sonar-scanner`, `MCA_IMAGE_SONAR_SCANNER` (câblage atomique inverse), `mca-sonar-token`, `sonarqube.mca.local`, `values-sonarqube.yaml`, `fault sonar`, étapes Sonar de `reset`/`start`/`stop`/`finalize`/`day0 --verify`, diagnostic `sonarqube-injoignable`, `commands.toml`, tests.
- Rédiger **`docs/architecture/security.md`** selon `plan.md` §2.8 : fonctionnel d'abord puis technique, schéma Mermaid, matrice exacte des 4 couches (renvoi MCA-413 pour `trivy image`, hors périmètre assumé), formulations exactes sur la signature Ed25519 de la requête Woodpecker vers l'extension, authentification du producteur de verdict, caractère déclaratif du LCOV, portée source/dépendances du SBOM, distinction artefacts épinglés par SHA-256/digest vs images encore par tag (`osv-scanner`, `kaniko`, `node`), et sources exactes des licences séparées de l'interprétation projet.
- Mettre à jour `docs/manuals/administrator/business-rules.md`, `diagnostics.md`, `docs/manuals/commands/all-commands.md` + `code/internal/console/commands.toml`, `docs/architecture/controller.md`, `overview.md`, `docs/manuals/developer/ai-repair.md`, `docs/vision.md`, `README.md` et `README.fr.md`.
- Exécuter les contrôles obligatoires (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l8a-state.json`) :
  - `go -C code run ./cmd/mca-console --verify --root "$PWD"`
  - `go -C code test -race -count=1 ./internal/console ./internal/tools/diagnostichelper`
  - `git merge-tree --write-tree origin/main HEAD` (zéro conflit avec `origin/main`)
  - `L=$(mktemp /tmp/mca-check.XXXXXX); go -C code run ./cmd/mca-check --all > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC" "$L"` -> attendu `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`.
- Interdits propres au lot : aucune fusion, aucune action sur le cluster `mca-cluster`, aucun secret lu.
- À la fin comme à tout arrêt : tout commiter et pousser ; `git status --short` et `git log @{u}..` vides.

Vérifiable à la fin : zéro référence active résiduelle à SonarQube dans `code/` et `config/`, `docs/architecture/security.md` exact et complet, `mca-console --verify`, `merge-tree` et `mca-check --all` verts, `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : commits, résultats `mca-check --all`, lignes `AGENTS.md`/`PROJECT_RULES.md`/`.claude/` à reporter sur `main`, chaque fichier modifié et pourquoi. Ne commence pas L8b.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `L=$(mktemp /tmp/mca-check.XXXXXX); GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" run ./cmd/mca-check --all > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC" "$L"` → `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`.
2. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-console --verify --root "$SESSION_DIR"` → `EXIT=0`.
3. `git -C "$SESSION_DIR" merge-tree --write-tree origin/main HEAD` → code 0 (aucun conflit).
4. `grep -rn -i sonar "$SESSION_DIR/code/" "$SESSION_DIR/config/"` → zéro dépendance active résiduelle.
5. Relire `$SESSION_DIR/docs/architecture/security.md` (exactitude Ed25519, 4 couches, MCA-413, épinglage, licences).

---

### Lot L8b — Bascule réelle sans SonarQube sur `MacStudio2` (retrait explicite des charges, PVC conservés) et mesures finales avant/après

**Prérequis vérifiés par le superviseur** :
- GO formel du superviseur sur le lot **L8a** consigné dans `comments.md` sur `main`.
- Session dédiée ouverte par l'utilisateur (retrait live et mesures finales).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L8b : mise à niveau réelle sans SonarQube sur `MacStudio2`, arrêt/suppression explicite des charges orphelines SonarQube (PVC conservés) et relevé final mesuré avant/après. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et ton compte rendu de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-411-alleger-et-accelerer. Tu ne lis et n'écris que dans ce dossier et dans /tmp.
Banc autorisé (`config/mca.env`) : machine `MacStudio2`, cluster `kiac` `mca-cluster`, contexte `mca-cluster-context` (`kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache`), hôtes `*.mca.local`.

Commandes d'entrée obligatoires :
- git fetch origin main mca-411-alleger-et-accelerer
- git switch mca-411-alleger-et-accelerer && git branch --show-current
- Lire en entier : AGENTS.md (§2 inclus) ; PROJECT_RULES.md §4 ; `.claude/skills/cluster-health/SKILL.md` ; via `git show origin/main:issues/present/0411/<fichier>` : design.md (§4) et plan.md (§3 L8b).

Accord de l'utilisateur : « J'autorise l'exécution du lot L8b du plan de MCA-411 (reconstruction du kit hors ligne sans SonarQube, mise à jour `infra-gitops` et `helm upgrade argocd` pour désactiver dex/notifications, retrait explicite des charges orphelines SonarQube/PostgreSQL en conservant tous les PVC, preuve d'exploitation nominale sans SonarQube et relevé complet des indicateurs avant/après sur `mca-cluster`), et rien d'autre. »

Règles :
- Appliquer `cluster-health` d'abord et noter l'état initial du banc pour le rétablir en fin de lot. Ne jamais exporter `MCA_STATE_FILE` vers `/tmp` pour les commandes réelles sur le banc.
- Interdits absolus : aucune fusion (`git merge`), **aucune suppression de PVC** (les PVC `sonarqube` restent en place pour permettre un retour arrière), jamais `container system stop`/`restart`, aucun secret lu.
- Reconstruire les binaires et le kit hors ligne sans SonarQube (`mca-build`, `offline-images`) et vérifier `mca-platform offline-images --check` = 0.
- Déployer la nouvelle révision `infra-gitops` et exécuter `helm upgrade argocd ...` avec les valeurs `RenderArgoCDValues()` (désactivation effective de `argocd-dex-server` et `argocd-notifications-controller`).
- Retirer explicitement les charges orphelines du namespace `sonarqube` (StatefulSets, Deployments, Services, HTTPRoute laissés par l'absence de `finalizers` sur `sonarqube-app` et `sonarqube-resources`), puis vérifier que les pods SonarQube et PostgreSQL ont disparu et que les PVC existent toujours (`kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache -n sonarqube get pvc`).
- Prouver l'exploitation nominale **sans SonarQube** : `mca-platform day0 --verify` = 0, `mca-platform platform diagnose` propre, cycle `mca-platform platform stop` puis `mca-platform platform start` (mesurant le nouveau temps `PodScheduled → Ready` le plus lent).
- Relever tous les indicateurs mesurables avant/après de `design.md` §4 (`kubectl top pods -A`, `du -sh .local/offline-images`, temps démarrage pod le plus lent, durée `mca-check --all`, durée `MCA_JALONS=1 mca-platform day0 --verify`, cycle court `day0 --reload controller`, durée `reset acceptance`, PR nominale `projects test-pr demo-app --yes --watch`) dans `.local/state/mca411-l8b-notes.txt` avec machine (`scutil --get LocalHostName`), cluster `mca-cluster` et commit exact.
- Rétablir l'état trouvé du cluster ; si une correction de code mineure a été nécessaire, la commiter sur `mca-411-alleger-et-accelerer`, relancer `mca-check --all` et pousser.
- À la fin comme à tout arrêt : `git status --short` et `git log @{u}..` vides.

Vérifiable à la fin : zéro pod SonarQube actif, PVC SonarQube conservés, `offline-images --check` = 0, `day0 --verify` = 0, `platform diagnose` et `stop`/`start` verts sans SonarQube, tableau comparatif avant/après complet dans `.local/state/mca411-l8b-notes.txt`, cluster rétabli, `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : preuves observées, tableau avant/après mesuré, état des PVC et du cluster. Ne fusionne pas.
```

**Vérification du superviseur** :
1. Relire `.local/state/mca411-l8b-notes.txt` : vérifier l'absence de pods SonarQube, la présence intacte des PVC SonarQube, `offline-images --check` = 0, `day0 --verify` = 0, `platform diagnose` propre, `stop`/`start` vérifié et le tableau complet avant/après (machine, cluster, commit).
2. Si un commit a été ajouté en L8b, rejouer `mca-check --all` et `git merge-tree --write-tree origin/main HEAD` dans `$SESSION_DIR`.

---

## 5. Fin de chantier et clôture

1. Supprimer le clone jetable `$SESSION_DIR` (et tout fichier temporaire de supervision dans `/tmp`).
2. Reporter sur `main` les éventuelles lignes d'alignement signalées en L8a pour `AGENTS.md`, `PROJECT_RULES.md` §5, `.claude/rules/checks-and-tests.md` et `.claude/skills/controller-short-cycle` (MCA-341), et contrôler `mca-tools check-project-rules`.
3. Reporter dans le `comments.md` de MCA-411 sur `main` le tableau comparatif final avant/après (avec machine, cluster et commit) et les preuves de `mca-check --all`.
4. **Ne jamais fusionner automatiquement** (`AGENTS.md` §1) : présenter le compte rendu final à l'utilisateur et proposer explicitement la commande de fusion en attendant son accord :
   ```bash
   git switch main && git merge --no-ff mca-411-alleger-et-accelerer && git push origin main
   ```
5. Une fois la fusion approuvée et réalisée par l'utilisateur (ou sur son ordre explicite) : cocher toutes les cases d'« Attendu » dans `issue.md`, retirer l'étiquette `in progress` (commit dédié sur `main`), déplacer le dossier de MCA-411 dans `past/` dans un **commit qui ne fait que déplacer** (`PROJECT_RULES.md` §4.1), pousser `main`, puis supprimer la branche `mca-411-alleger-et-accelerer` sur demande explicite.
