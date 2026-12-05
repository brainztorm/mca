# Superviser l'allègement et l'accélération de MCA (MCA-411) : confier chaque lot, puis vérifier le travail rendu

Ce document permet à un agent de supervision de faire exécuter, lot par lot (**L0 à L8b**), le plan d'implémentation de MCA-411 (`plan.md`), et de vérifier objectivement chaque lot avant de passer au suivant. Le détail technique vit dans `plan.md` (§1 à §3) ; ce document ne le recopie pas : il précise les rôles, l'ordre des lots, les prompts autonomes prêts à coller et les contrôles du superviseur.

> **Garde-fou absolu (`AGENTS.md`, règles n° 1 à n° 3)** : ce `supervision.md`, comme `plan.md`, n'est jamais un feu vert d'exécution. Rien ne démarre tant que l'utilisateur n'a pas approuvé explicitement le plan et donné le message de lancement (ou lancé un lot précis).

---

## 1. Avant de commencer

### 1.1 Prérequis à confirmer par l'utilisateur avant L0

- **Accord explicite d'exécution du plan et d'orchestration** (`AGENTS.md` §1, règles n° 1 et n° 2), exprimé dans le message de lancement (§1.2).
- **Publication directe sur `main` via worktrees détachés (`AGENTS.md`, règle n° 6, 05/12/2026)** : zéro branche de tâche et zéro PR par défaut. Le dossier principal `/Users/fire/code/projects/me/MCA` reste propre sur `main`. Chaque agent d'exécution travaille dans son worktree détaché `/tmp/mca-agent-411-<lot>` créé depuis `origin/main`, synchronise avec `git fetch origin && git rebase origin/main`, applique les contrôles du lot, pousse chaque commit vérifié aussitôt sur `origin/main` (`git push origin HEAD:main`), retire son worktree (`git worktree remove`) et met à jour `MCA/` (`git pull --ff-only`). Aucun commit WIP sur `main` : en cas d'arrêt avant validation, le chantier reste sur disque dans le worktree et son chemin exact est indiqué au compte rendu.
- **Décisions d'arbitrage toutes actées (`design.md` §5.1, questions 1 à 34)** : `1.1`, `2.1`, `3.4`, `4.2`, `5.2`, `6.1`/`7.1`/`8.1`, `10.1`, `11.1`, `12.1` (`12.2` → `MCA-413`), `13.1`, `14.1`, `15.2`, `18.1`, `19.1`, `20.1`, `21.1`, `22.1`, `23.1`, `25.3`, `26.1`, `27.1`, `28.1`, `29.1`, `30.1`, `31.4`, `32.1`, `33.1`, `34.4` (Q9 abandonnée ; Q16, Q17, Q24 closes sans objet). Aucun arbitrage ouvert avant L0–L8b ; seule la piste ultérieure `C6` (K3s mono-nœud) reste prévue pour étude sur banc après retrait de SonarQube.
- **Banc de test autorisé** (valeurs issues de `config/mca.env`, utilisé uniquement sur **L2, L7 et L8b**) : machine `MacStudio2`, cluster `kiac` **`mca-cluster`**, contexte **`mca-cluster-context`** (`kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache`), hôtes **`*.mca.local`**, serveur IA local `http://192.168.64.1:8000/v1` (`oMLX`).
- **Interdits permanents** : jamais `RECREATE_CLUSTER=1`, `--destroy`, `mca-platform teardown`, `mca-platform reset platform`, `kiac delete cluster`, suppression de PVC (à la seule exception explicitement autorisée par la décision `15.2` pour l'unique PVC `Pending` `woodpecker/maven-cache` en L7 après contrôle préalable `Pending`/0 pod consommateur), modification de `.local/backups/forgejo-dump.zip`, ni **`container system stop` / `restart` dès qu'un cluster `kiac` existe** (MCA-389).

### 1.2 Message de lancement du superviseur (à coller tel quel pour lancer le mode supervisé)

```text
Tu es le superviseur de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test). J'autorise l'exécution du plan de MCA-411 et l'orchestration pour cette tâche : tu vérifies d'abord les prérequis, puis tu confies les lots L0 à L8b décrits dans le supervision.md de MCA-411, un par un dans l'ordre, à des agents d'exécution (en t'arrêtant pour mon arbitrage si L0 échoue sur une provenance ou un binaire obligatoire, et en me demandant d'ouvrir une session dédiée pour les lots sur banc réel L2, L7 et L8b). Lis d'abord AGENTS.md, PROJECT_RULES.md §4, puis design.md, plan.md et supervision.md de MCA-411 en entier. Tu ne codes rien, tu ne corriges rien, tu n'installes rien sans mon accord explicite ; tu vérifies chaque lot dans ton propre worktree détaché /tmp/mca-supervision-<session> avant de confier le suivant. À chaque écart qui engage un choix nouveau, tu t'arrêtes et tu me poses la question au format d'arbitrage.
```

*(Si l'utilisateur préfère piloter directement un agent d'exécution sans superviseur, il peut coller directement le prompt du lot L0 au §4 ci-dessous.)*

### 1.3 Ce que le superviseur fait et ne fait pas

- **Fait** : vérifier les prérequis et le SHA `origin/main` avant chaque lot ; confier **un seul lot à la fois** (§2) ; vérifier qu'`origin/main` contient bien les commits annoncés ; exécuter les vérifications ciblées du lot (§4) dans son worktree détaché `/tmp/mca-supervision-<session>` (sans rejouer inutilement des preuves déjà validées et non touchées, `AGENTS.md` §3) ; écrire l'entrée de supervision dans le `comments.md` de MCA-411 (§3), pousser sur `origin/main`, retirer son worktree et rendre compte à l'utilisateur ; à la fin de L8b, vérifier le tableau avant/après et soumettre la clôture (après décision sur la case `C6`).
- **Ne fait pas** : écrire du code, corriger un test, modifier `/Users/fire/code/projects/me/MCA` pendant qu'un agent d'exécution y travaille (MCA-324), installer un outil hôte sans accord, supprimer un PVC non autorisé, lancer `container system stop`/`restart`, lire un secret (`.local/secrets/`, `~/.omlx/api_key`), ni croire un compte rendu sans vérification objective.

### 1.4 Le dossier de travail du superviseur

Après chaque lot terminé et poussé par l'exécuteur sur `origin/main`, le superviseur crée son propre worktree détaché hors dépôt et y relie le cache Go hors ligne :

```bash
SESSION_DIR="/tmp/mca-supervision-$(date +%Y%m%d-%H%M%S)"
git -C /Users/fire/code/projects/me/MCA fetch -q origin
git -C /Users/fire/code/projects/me/MCA worktree add --detach "$SESSION_DIR" origin/main
git -C "$SESSION_DIR" rev-parse --short HEAD
git -C "$SESSION_DIR" log -n 5 --oneline
mkdir -p "$SESSION_DIR/.local"
ln -sfn /Users/fire/code/projects/me/MCA/.local/go-cache "$SESSION_DIR/.local/go-cache"
ln -sfn /Users/fire/code/projects/me/MCA/.local/go-path "$SESSION_DIR/.local/go-path"
```

Règle stricte sur les variables d'environnement :
- Pour les tests Go et `mca-check` dans `$SESSION_DIR` uniquement, passer par commande : `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/test-state.json" ...`.
- **Ne jamais exporter `MCA_STATE_FILE` globalement** avant une commande réelle sur le banc (`mca-platform day0`, `platform`, `reset`).

Une fois le lot vérifié et la session de l'exécuteur close, le superviseur ajoute son entrée dans le `comments.md` de MCA-411 dans `$SESSION_DIR`, exécute `mca-tools check-project-rules --root "$SESSION_DIR"`, commite (`MCA-411 : supervision du lot Lx, vérifié`), pousse avec `git -C "$SESSION_DIR" push origin HEAD:main`, retire `$SESSION_DIR` avec `git -C /Users/fire/code/projects/me/MCA worktree remove "$SESSION_DIR"`, puis met à jour le dossier principal avec `git -C /Users/fire/code/projects/me/MCA pull --ff-only`.

---

## 2. Comment confier un lot

| Lot | Objet (`plan.md`) | Gestes utilisateur | Durée indicative | Façon de confier |
|---|---|---|---|---|
| **L0** | §3 L0 : complément kit réel (`34.4`, sans campagne) — Cosign `Opengrep v2.1.0`, Alpine maintenue (`18.1`), `kustomize` officiel (`20.1`), catalogue complet schémas K8s + 3 CRD (`21.1`), 4 règles YAML `Opengrep` JS/TS + `opengrep test` sans doublon `eval` (`31.4`) | Aucun (arbitrage seulement si NO-GO provenance/binaire) | 30–45 min | Sous-agent d'exécution |
| **L1a** | §3 L1a : parallélisation des tests `internal/platform/ops` (`Runner` injectable, isolation env, `t.Parallel()`, mesure avant/après) | Aucun | 60–90 min | Sous-agent d'exécution |
| **L1b** | §3 L1b : `mca-build` parallélisé multi-arch + `GOMODCACHE`, dédoublonnage `mca-worker-ui` (`3.4`, 3 navigateurs vérifiés), retrait `woodpecker-agent-0`, retrait `cache-for-building-pvc.yaml` (`15.2`), `argocd-dex`/`notifications`, nettoyage `.local/test-tmp/` | Aucun | 45–75 min | Sous-agent d'exécution |
| **L2** | §3 L2 : correctif R15 (`reset acceptance`, `recetteDir`, ordre, pagination, erreurs) + mesure séquentielle puis parallélisée `4.2` (`fstrim` unique), cycle court `day0 --reload <role>` (commit GitOps), `offline-images --only` incrémental, `day0 --verify` parallélisé, `projects test-pr --watch`, `commands.toml` / `all-commands.md` | Aucun (banc réel : attentes) | 60–90 min | **Session ouverte par l'utilisateur** (banc réel) |
| **L3a** | §3 L3a : contrat `quality.static_analysis`, table de migration `quality.sonar`, rejet double déclaration et bloc invalide (fail-closed), compatibilité historique `state.json` (`13.1`) | Aucun | 30–60 min | Sous-agent d'exécution |
| **L3b** | §3 L3b : kit hors ligne multi-arch (`arm64` + `amd64` séparés), épinglage SHA-256 + notices (`22.1`), enrichissement de l'unique image CI `local/mca-ci-tools` sur Alpine (`18.1`, `19.1`, `20.1`, `21.1`), sous-ensemble code dans `mca-worker-repair` et `mca-worker-ui` + contrôle mémoire `Opengrep` | Aucun | 60–90 min | Sous-agent d'exécution |
| **L4a** | §3 L4a : porte qualité CI standard (`10.1`, `11.1`, `13.1`, `30.1`, `31.4`) avant `install` (`Biome` bugs + `noGlobalEval` `security_critical`, `Opengrep` 4 règles JS/TS sans `eval`), rapport authentifié avant code candidat, anti-contournement humain+IA, `QualityResult`/`QualityIssue`, dette comparable, `docs/architecture/controller.md` | Aucun | 60–90 min | Sous-agent d'exécution |
| **L4b** | §3 L4b : rejeu local exact (`mca-ci-step quality-check --local` avec `Biome` + `Opengrep --enable-interfile`) à l'étape 9 de `RunRepair` dans `repair_node` et `ui_runner`, vérification marge RAM OpenHands + `Opengrep`, test `validateTitle('NaN')` dans `code/demo-app/test.js` | Aucun | 45–75 min | Sous-agent d'exécution |
| **L5** | §3 L5 : couverture LCOV native en Go (`2.1`), découplage SAST, équivalence `demo-app`, mesure initiale idempotente, promotion fast-forward, stockage durable hors `purgeEvidence`, restitution Forgejo, retrait `coverage-main` | Aucun | 45–75 min | Sous-agent d'exécution |
| **L6** | §3 L6 : `trivy config` sans `--offline-scan` (verdict JSON sur liste critique `14.1` validée sur vrais rendus Helm/Kustomize/`Dockerfile` selon `34.4`), SBOM CycloneDX informatif, `Kubeconform -strict` avec schémas K8s complets + `kustomize` officiel (`12.1`, `20.1`, `21.1`) | Aucun | 45–75 min | Sous-agent d'exécution |
| **L7** | §3 L7 : recette réelle de bascule sur `MacStudio2` (`mca-cluster`) avant retrait Sonar : `offline-images`, contrôle PVC `maven-cache` (`15.2`) + `day0 --verify`, CI-5, CI-6 + contre-preuve humaine `biome-ignore`/`nosemgrep`, `legacy` + escalade `11.1`/`31.4`, PANNE-3 (`fault quality`), `test-pr --watch`, **retour arrière AVANT reset**, puis R15 | Mot de passe Mac uniquement si `/etc/hosts` à corriger | 60–90 min | **Session ouverte par l'utilisateur** (banc réel) |
| **L8a** | §3 L8a : retrait complet SonarQube dans le code/manifestes/CLI/docs/règles, tests installation neuve + mise à niveau 25.1, rédaction `docs/architecture/security.md`, alignement docs, `mca-console --verify`, `mca-check --all` final | Aucun | 60–90 min | Sous-agent d'exécution |
| **L8b** | §3 L8b : bascule réelle sans SonarQube sur `MacStudio2`, arrêt/suppression explicite des charges orphelines Sonar (PVC conservés), `helm upgrade argocd` (C3), preuve exploitation sans Sonar, état preuve `amd64` native (`miniserver`) et mesures finales avant/après | Accord éventuel séparé plus tard si purge PVC souhaitée | 45–75 min | **Session ouverte par l'utilisateur** (retrait live) |

---

## 3. Entrée de supervision dans le fil de MCA-411, après chaque lot vérifié

Après chaque lot vérifié, le superviseur écrit une entrée dans le `comments.md` de MCA-411 (via son worktree détaché) :
- titre : `## AAAA-MM-JJ HH:MM — <nom du superviseur> (<modèle>, supervision)` ;
- un paragraphe = une seule ligne ; SHA vérifié sur `origin/main` ; chaque contrôle en `commande → résultat` (sans secret) ; mention de la machine (`scutil --get LocalHostName`), du cluster (`mca-cluster`) et du commit exact pour toute preuve réelle (MCA-361) ; verdict `GO` ou `NO-GO` ;
- commit : `MCA-411 : supervision du lot Lx, vérifié` (≤ 72 car.), poussé aussitôt avec `git push origin HEAD:main`.

---

## 4. Les lots : prérequis, prompt à confier, puis vérification du superviseur

### Lot L0 — Complément de qualification hors ligne du kit réel (`34.4`, sans campagne comparative)

**Prérequis vérifiés par le superviseur** :
- `git -C /Users/fire/code/projects/me/MCA status --short` → vide.
- `git -C /Users/fire/code/projects/me/MCA rev-parse --short origin/main` → SHA de référence noté.
- Preuves L0 / L0 bis déjà présentes : `.local/state/mca411-l0-notes.txt`, `code/internal/cistep/testdata/quality-corpus/` et `docs/architecture/options/sast-market-study.md` §6.1–6.2.
- Apple `container` disponible (`container --version`) ; **aucune action sur `mca-cluster`**.

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L0 : complément de qualification hors ligne du kit réel (décision 34.4, sans campagne comparative), sans toucher au cluster ni lancer aucune remise à zéro. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l0, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l0 origin/main`. Tu lis et écris uniquement dans ton worktree et les fichiers temporaires de ta tâche sous /tmp (ainsi que `/Users/fire/code/projects/me/MCA/.local/state/mca411-l0-complement-notes.txt`), sauf pour la synchronisation Git du dossier principal.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `design.md` (§5.1), `plan.md` (§1, §2.2, §3 L0) de MCA-411 ; `docs/architecture/options/sast-market-study.md` §6.1–6.2 ; `/Users/fire/code/projects/me/MCA/.local/state/mca411-l0-notes.txt` (en-tête et bilan).

Accord de l'utilisateur : « J'autorise l'exécution du lot L0 du plan de MCA-411 (réutilisation des preuves L0/L0 bis acquises, vérification Cosign d'Opengrep v2.1.0, épinglage de la base Alpine maintenue 18.1, acquisition et test hors ligne de kustomize 20.1 et du catalogue complet de schémas Kubernetes + 3 CRD 21.1, versionnement et test par opengrep test des 4 règles YAML JS/TS sans doublon eval 31.4, sans modifier le code de production ni toucher au cluster), et rien d'autre. »

Règles :
- Un sujet vérifié = un commit `MCA-411 : …` de 72 caractères au plus.
- Aucune campagne comparative sur corpus artificiel (`34.4`) ; ne pas rejouer les essais déjà acquis (`Biome 2.6.10`, `Trivy 0.77.0`, `Kubeconform 0.6.7`, `Opengrep 2.1.0` sur corpus) sauf vérification rapide de démarrage sur la nouvelle base Alpine maintenue si différente d'`alpine:3.19.1`.
- Vérifier la signature Cosign / provenance cryptographique d'`Opengrep v2.1.0` (`linux/arm64` et `linux/amd64`), consigner leurs SHA-256, les notices (`LGPL-2.1`, `CC0-1.0`) et la référence de l'archive source amont v2.1.0.
- Épingler la base Alpine maintenue (`18.1`, version exacte + digests OCI index et manifestes `arm64`/`amd64`), le binaire officiel `kustomize` compatible Argo CD (`20.1`, `arm64`/`amd64`, SHA-256 et provenance), et le catalogue complet des schémas JSON standards de la version Kubernetes livrée + les 3 CRD (`Application`, `ApplicationSet`, `HTTPRoute`, `21.1`). Tester `kustomize` sur les overlays réels d'`apps-gitops` et `Kubeconform 0.6.7 -strict -summary` hors ligne (`--network none --no-dns`) dans Apple `container` (`arm64` + `amd64` annoté « émulé Rosetta »).
- Versionner dans le dépôt `code/images/quality/rules/opengrep-js-ts.yaml` (4 règles `mode: taint`, `taint_interfile: true` : `mca-js-sql`, `mca-js-command`, `mca-js-path`, `mca-js-dom-xss` — sans règle `eval`, portée par `Biome noGlobalEval` `31.4`) et leurs fichiers de test `ruleid:`/`ok:` associés ; valider par `opengrep test` dans Apple `container` hors ligne et confirmer 0 doublon et 0 faux positif avec `Biome` (`correctness` + `noGlobalEval`) sur `code/internal/cistep/testdata/quality-corpus/` et `code/demo-app/`.
- Consigner toutes les preuves, le tableau d'acquisition prêt pour L3b, la table règle → catégorie prête pour L4a et le rappel de la preuve `amd64` native (`miniserver`) dans `/Users/fire/code/projects/me/MCA/.local/state/mca411-l0-complement-notes.txt`. Nettoyer `/tmp/mca411-l0-cache` en fin de lot.
- Synchronise avec `git fetch origin && git rebase origin/main` avant le contrôle final `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C code run ./cmd/mca-tools check-project-rules --root "$PWD"`, pousse aussitôt sur `origin` avec `git push origin HEAD:main`, vérifie `git log origin/main..HEAD` vide, retire ton worktree depuis `/Users/fire/code/projects/me/MCA` (`git worktree remove /tmp/mca-agent-411-l0`) et exécute `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.
- En cas d'arrêt avant validation (AGENTS.md §1), conserve le chantier dans `/tmp/mca-agent-411-l0` et indique son chemin et son état exact au compte rendu.
- Interdits propres au lot : aucune modification du code Go de production ni des manifestes GitOps, aucune action sur `mca-cluster`, jamais `container system stop`/`restart`, aucun secret lu, zéro `.py`/`.sh`/`.rb` suivi.
- Le fil `comments.md` s'écrit une seule fois, à la fin du lot ou à tout arrêt : titre `## <date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, exécution)`, un paragraphe par ligne, commande → résultat.

Vérifiable à la fin : `code/images/quality/rules/opengrep-js-ts.yaml` + tests `ruleid:`/`ok:` commité et poussé sur `main`, `check-project-rules` conforme, `.local/state/mca411-l0-complement-notes.txt` complet (Cosign `Opengrep`, Alpine maintenue, `kustomize`, schémas K8s complets + 3 CRD, résultat `opengrep test`, table règle → catégorie, verdict GO/NO-GO).

Puis arrête-toi et rends un compte rendu en français : commits, preuves vérifiées, verdict GO/NO-GO, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `git -C "$SESSION_DIR" show --stat HEAD` ne touche que `code/images/quality/` et le `comments.md` de MCA-411 ; `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-tools check-project-rules --root "$SESSION_DIR"` → `CONFORMES`.
2. Relire `/Users/fire/code/projects/me/MCA/.local/state/mca411-l0-complement-notes.txt` : signature Cosign `Opengrep v2.1.0`, digests Alpine maintenue (`18.1`), `kustomize` (`20.1`), catalogue complet schémas K8s + 3 CRD (`21.1`), `opengrep test` vert sur les 4 règles JS/TS sans `eval`, 0 faux blocage sur `demo-app`.
3. Si `NO-GO` sur une provenance ou un binaire obligatoire → **arrêt et arbitrage utilisateur** avant L3b. Si `GO` → consigner l'entrée de supervision dans `comments.md`, pousser et retirer `$SESSION_DIR`.

---

### Lot L1a — Accélération des tests Go `internal/platform/ops` (`A1`)

**Prérequis vérifiés par le superviseur** :
- Lot L0 validé (`GO`) dans `comments.md`.
- `git -C /Users/fire/code/projects/me/MCA status --short` → vide.

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L1a : accélération et parallélisation des tests Go de `code/internal/platform/ops`. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l1a, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l1a origin/main`. Tu lis et écris uniquement dans ton worktree et sous /tmp (ainsi que `/Users/fire/code/projects/me/MCA/.local/state/mca411-l1a-notes.txt`), sauf pour la synchronisation Git du dossier principal.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `plan.md` (§2.7 A1, §3 L1a) et `reviews.md` (section L1) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L1a du plan de MCA-411 (injection d'une interface Runner dans `code/internal/platform/ops`, isolation de l'environnement et parallélisation des tests unitaires sans retrait de couverture), et rien d'autre. »

Règles :
- Un sujet vérifié = un commit `MCA-411 : …` de 72 caractères au plus.
- Mesurer d'abord la durée de référence avant modification (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l1a-state.json go -C code test -race -count=1 ./internal/platform/ops`).
- Introduire une interface `Runner` injectable dans `code/internal/platform/ops` (modèle `internal/platform/day0`), isoler les mutations d'environnement globales (`reset_teardown.go:63-69`, 26 `t.Setenv("PATH", ...)`), délais et ressources temporaires partagées, remplacer les scripts `/bin/sh` sur disque par un faux `Runner` en mémoire et activer `t.Parallel()` sans supprimer aucun scénario testé.
- Interdits propres au lot : aucune modification hors `code/internal/platform/ops/` (et le fil `comments.md`), aucune action sur le cluster, ne pas lancer `mca-check --all`.
- Synchronise avec `git fetch origin && git rebase origin/main` avant les contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l1a-state.json`) : `go -C code test -race -count=1 ./internal/platform/ops` et `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules`.
- Consigner les durées avant/après dans `/Users/fire/code/projects/me/MCA/.local/state/mca411-l1a-notes.txt`, écrire l'entrée finale dans `comments.md`, pousser chaque commit validé avec `git push origin HEAD:main`, vérifier `git log origin/main..HEAD` vide, retirer le worktree (`git worktree remove /tmp/mca-agent-411-l1a`) et exécuter `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.
- En cas d'arrêt avant validation, conserver le chantier dans `/tmp/mca-agent-411-l1a` sans pousser de WIP.

Vérifiable à la fin : commits poussés sur `main`, `go test -race -count=1 ./internal/platform/ops` vert avec gain net mesuré, `go-vet`/`golangci-lint`/`check-project-rules` verts, zéro scénario supprimé.

Puis arrête-toi et rends un compte rendu en français : commits, mesures avant/après, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `time GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" test -race -count=1 ./internal/platform/ops` → `PASS`, gain net constaté.
2. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules` → `EXIT=0`.

---

### Lot L1b — `mca-build` parallélisé, dédoublonnage `mca-worker-ui` (`3.4`) et empreinte (`C2`, `C3`, `C5`)

**Prérequis vérifiés par le superviseur** :
- Lot L1a validé (`GO`).
- Décision **`15.2`** actée : retrait autorisé de `cache-for-building-pvc.yaml` (pour l'unique PVC `Pending` `woodpecker/maven-cache`).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L1b : parallélisation de `mca-build` multi-arch, dédoublonnage `mca-worker-ui` (3.4) et nettoyage d'empreinte (C2, C3, C5). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l1b, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l1b origin/main`. Tu lis et écris uniquement dans ton worktree et sous /tmp (ainsi que `/Users/fire/code/projects/me/MCA/.local/state/mca411-l1b-notes.txt`), sauf pour la synchronisation Git du dossier principal et la purge de `.local/test-tmp/mca-256-go-build`.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `design.md` (§5.1 décisions 3.4 et 15.2) et `plan.md` (§2.7, §3 L1b) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L1b du plan de MCA-411 (parallélisation `mca-build` avec manifeste atomique et respect de GOMODCACHE, alignement `playwright-core` sur `mca-worker-ui` avec vérification réelle des 3 navigateurs, désactivation de `woodpecker-agent-0` + diagnostics, retrait de `cache-for-building-pvc.yaml` selon la décision `15.2`, désactivation `argocd-dex-server` et `argocd-notifications-controller` dans `RenderArgoCDValues`, et nettoyage `.local/test-tmp/`), avec ses tests, et rien d'autre. »

Règles :
- Un sujet vérifié = un commit `MCA-411 : …` de 72 caractères au plus.
- Dans `code/cmd/mca-build` : conserver `-cmds` et `-targets` existants, paralléliser les compilations (worker pool borné), collecter les résultats avant d'écrire atomiquement `MANIFEST.sha256` trié (préserver les cibles non reconstruites, ne jamais écrire un manifeste valide en cas d'échec partiel), et respecter `GOMODCACHE`/`GOPATH` déjà présents dans l'environnement (repli `.local/go-cache`).
- Dans `code/cmd/mca-worker-ui/Dockerfile`, `code/images/mcp/` et `code/images/mca-browser-check.js` (décision `3.4`) : aligner `playwright-core` entre `@playwright/test` et `@playwright/mcp` (`overrides` npm si nécessaire) pour supprimer uniquement le second Chromium dupliqué ; étendre `mca-browser-check.js` pour lancer réellement Chromium (révision Test ET MCP), Firefox et WebKit ; construire et vérifier l'image dans Apple `container` (jamais `container system stop`/`restart`). En cas d'incompatibilité prouvée de `@playwright/mcp` `0.0.83`, conserver les 3 navigateurs officiels intacts et documenter le dédoublonnage comme non acquis dans `/Users/fire/code/projects/me/MCA/.local/state/mca411-l1b-notes.txt`.
- Désactiver `agent.enabled: false` dans `code/gitops/infra-gitops/woodpecker/helm-values/woodpecker-values.yaml` (conserver `woodpecker-mca-agent`), et mettre à jour `code/internal/platform/ops/platform.go:32` et `code/internal/tools/diagnostichelper/layers.go:1693`.
- PVC `woodpecker/maven-cache` (décision `15.2` actée) : retirer le fichier `code/gitops/infra-gitops/woodpecker/resources/cache-for-building-pvc.yaml` (l'application effective sur `mca-cluster` se fait en L7 après contrôle préalable `Pending`/0 pod consommateur ; aucun autre PVC ne doit être touché).
- Désactiver `dex` et `notifications` dans `RenderArgoCDValues()` (`code/internal/platform/day0/render.go`).
- Supprimer le résidu local `/Users/fire/code/projects/me/MCA/.local/test-tmp/mca-256-go-build` et ajouter une purge des dossiers temporaires obsolètes.
- Interdits propres au lot : aucune action sur `mca-cluster`, aucun retrait SonarQube, ne pas lancer `mca-check --all`.
- Synchronise avec `git fetch origin && git rebase origin/main` avant les contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l1b-state.json`) : `go -C code test -race -count=1 ./cmd/mca-build ./internal/platform/day0 ./internal/platform/ops ./internal/tools/diagnostichelper`, `go -C code run ./cmd/mca-build && go -C code run ./cmd/mca-build -verify`, `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules`.
- Consigner mesures et preuves navigateur dans `/Users/fire/code/projects/me/MCA/.local/state/mca411-l1b-notes.txt`, écrire l'entrée finale dans `comments.md`, pousser avec `git push origin HEAD:main`, vérifier `git log origin/main..HEAD` vide, retirer `/tmp/mca-agent-411-l1b` et faire `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.

Vérifiable à la fin : commits poussés sur `main`, tests ciblés + `mca-build` 3 cibles + `-verify` verts, preuve exécution 3 navigateurs (ou repli documenté) dans `.local/state/mca411-l1b-notes.txt`.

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
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L2 : correctif R15 + remise à zéro parallélisée en Go avec `fstrim` (4.2), cycle court multi-rôles `day0 --reload <role>`, `offline-images --only` incrémental, `day0 --verify` parallélisé et `projects test-pr --watch`. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l2, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l2 origin/main`. Tu lis et écris dans ton worktree et sous /tmp (ainsi que `/Users/fire/code/projects/me/MCA/.local/state/mca411-l2-notes.txt`) ; pour les essais banc réel, tu pilotes `mca-cluster` depuis les binaires compilés de ton worktree sans altérer `/Users/fire/code/projects/me/MCA`.
Banc autorisé (`config/mca.env`) : machine `MacStudio2`, cluster `kiac` `mca-cluster`, contexte `mca-cluster-context` (`kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache`), hôtes `*.mca.local`.

À lire d'abord, en entier : AGENTS.md (§2 inclus) ; PROJECT_RULES.md §4 ; `.claude/skills/cluster-health/SKILL.md` ; `design.md` (§3 Axes B/C/D, §5.1 décision 4.2), `reviews.md` (section L2) et `plan.md` (§2.7, §3 L2) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L2 du plan de MCA-411 (correctif R15 + parallélisation Go de `reset acceptance` / `stop-and-reset` avec `fstrim` unique par nœud, cycle court `day0 --reload <role>` par commit GitOps, `offline-images --only` incrémental, non-injection des bases de build, parallélisation des 3 sondes de `day0 --verify` + optimisation `storeMatchesArchive`, `projects test-pr --watch`, alignement `commands.toml` et `all-commands.md`), avec ses tests et mesures réelles, et rien d'autre. »

Règles :
- Un sujet vérifié = un commit `MCA-411 : …` de 72 caractères au plus.
- Écrire d'abord les tests Go unitaires couvrant : R15 (`recetteDir` aligné sur `projects.DefaultConfig().RecetteDir` / `ClosedRepos`, ordre `preuvesSupprimer`/`comptesDeTestSupprimer` avant `recetteVerifierVierge`, >50 objets avec 1re page protégée, protection `ci-admin/mca` et tiers, propagation erreurs HTTP/JSON/DELETE, trim unique par nœud via `reset acceptance` et `stop-and-reset`, messages `reset acceptance` corrigés), `SHA256SUMS` incrémental (`--only` suivi de `--check` complet, cohérence de `images.txt`/`versions.lock`/`offline-resources.tar.gz`/archives obsolètes, concurrence), parallélisation `day0 --verify` (ordre stable et codes `0`/`1`/`3`), `storeMatchesArchive` sur manifeste plateforme exacte, `--reload <role>` par commit GitOps `values-published.yaml`, et `projects test-pr --watch` (changement SHA/pipeline, timeout, codes retour, `--json`).
- **Ordre strict pour la mesure `4.2`** : appliquer d'abord `cluster-health` et noter l'état initial du banc ; (1) livrer le correctif R15 encore séquentiel et mesurer `MCA_JALONS=1 CONFIRM_RECETTE=1 mca-platform reset acceptance` (sans exporter `MCA_STATE_FILE` vers `/tmp`) comme référence propre ; (2) livrer la parallélisation Go (`errgroup`) + `RunTrimNodes` parallèle ; (3) re-mesurer `MCA_JALONS=1 CONFIRM_RECETTE=1 mca-platform reset acceptance` sur des données comparables.
- Ne pas ajouter d'option `--quick` sur `day0 --verify` (le mode complet parallélisé est l'unique mode) ; horodater la sortie `MCA_JALONS=1`.
- Rôles acceptés par `--only` et `--reload` : `controller`, `ci-tools`, `repair-node`, `ui-runner`, `renovate`, `restore` (aucun rôle `quality-tools` séparé, décision `19.1`).
- Mettre à jour `code/internal/console/commands.toml`, `docs/manuals/commands/all-commands.md` et `docs/manuals/administrator/controller-short-cycle.md` dans le même commit que les options CLI (en anglais US standard).
- Mesurer aussi sur `MacStudio2` `MCA_JALONS=1 mca-platform day0 --verify` et un cycle court `mca-platform day0 --reload controller` ; consigner toutes les mesures (machine, cluster, commit) dans `/Users/fire/code/projects/me/MCA/.local/state/mca411-l2-notes.txt` et rétablir l'état trouvé du cluster.
- Interdits propres au lot : jamais `container system stop`/`restart`, aucun secret lu, aucune recréation de cluster ni suppression de PVC, ne pas lancer `mca-check --all`.
- Synchronise avec `git fetch origin && git rebase origin/main` avant les contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l2-state.json`) : `go -C code test -race -count=1 ./internal/platform/... ./internal/console`, `go -C code run ./cmd/mca-console --verify --root "$PWD"`, `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules`.
- Écrire l'entrée finale dans `comments.md`, pousser avec `git push origin HEAD:main`, vérifier `git log origin/main..HEAD` vide, retirer `/tmp/mca-agent-411-l2` et faire `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.

Vérifiable à la fin : commits poussés sur `main`, tests ciblés et `mca-console --verify` verts, mesures réelles avant/après dans `.local/state/mca411-l2-notes.txt`, cluster rétabli.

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
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L3a : contrat projet `quality.static_analysis`, migration transitoire depuis `quality.sonar` et comportement fail-closed. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l3a, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l3a origin/main`. Tu lis et écris uniquement dans ton worktree et sous /tmp, sauf pour la synchronisation Git du dossier principal.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `design.md` (§5.1 décision 13.1) et `plan.md` (§2.1, §3 L3a) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L3a du plan de MCA-411 (contrat `quality.static_analysis`, compatibilité transitoire `quality.sonar`, rejet explicite des doubles déclarations et blocs invalides en validation et fail-closed côté contrôleur, préservation de l'historique `state.json`), avec ses tests, et rien d'autre. »

Règles :
- Un sujet vérifié = un commit `MCA-411 : …` de 72 caractères au plus.
- Écrire d'abord les tests Go pour toute la table de `plan.md` §2.1 : bloc `quality` absent/null (désactivé), `quality.sonar` objet valide (absent `enabled`, `true`, `false`, CSV `sources`/`exclusions`), `quality.sonar` booléen nu (refusé), `quality.static_analysis` (listes et CSV normalisés, chemins `..` ou shell spéciaux refusés), double déclaration `sonar` + `static_analysis` (refusée), bloc invalide en `infra-check`/Day-0 (refusé) et côté contrôleur (fail-closed `unavailable`, jamais désactivation silencieuse), et relecture d'un `state.json` historique avec dette existante.
- Appliquer la décision `13.1` : aucune clé d'exception manuelle qualité n'est ajoutée.
- Interdits propres au lot : aucune action sur le cluster, ne pas modifier les Dockerfiles ni supprimer SonarQube, ne pas lancer `mca-check --all`.
- Synchronise avec `git fetch origin && git rebase origin/main` avant les contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l3a-state.json`) : `go -C code test -race -count=1 ./internal/core ./internal/store ./internal/cistep ./internal/controller` et `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules`.
- Écrire l'entrée finale dans `comments.md`, pousser avec `git push origin HEAD:main`, vérifier `git log origin/main..HEAD` vide, retirer `/tmp/mca-agent-411-l3a` et faire `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.

Vérifiable à la fin : commits poussés sur `main`, tests ciblés verts.

Puis arrête-toi et rends un compte rendu en français : commits, cas couverts, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" test -race -count=1 ./internal/core ./internal/store ./internal/cistep ./internal/controller` → `PASS`.
2. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules` → `EXIT=0`.

---

### Lot L3b — Kit hors ligne multi-arch (`arm64` + `amd64`), image CI unifiée `local/mca-ci-tools` (`18.1`, `19.1`) et embarquement workers IA

**Prérequis vérifiés par le superviseur** :
- Lots L0 (`GO` confirmé) et L3a (`GO`) validés.

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L3b : kit hors ligne multi-architectures (`linux/arm64` + `linux/amd64`), enrichissement de l'unique image CI `local/mca-ci-tools` sur Alpine épinglée (18.1, 19.1, 20.1, 21.1, 22.1) et embarquement du sous-ensemble code dans les deux workers IA. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l3b, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l3b origin/main`. Tu lis et écris uniquement dans ton worktree et sous /tmp (ainsi que `/Users/fire/code/projects/me/MCA/.local/state/mca411-l3b-notes.txt`), sauf pour la synchronisation Git du dossier principal.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `/Users/fire/code/projects/me/MCA/.local/state/mca411-l0-notes.txt` et `/Users/fire/code/projects/me/MCA/.local/state/mca411-l0-complement-notes.txt` ; `plan.md` (§2.2, §3 L3b) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L3b du plan de MCA-411 (épinglage SHA-256 des outils/règles/schémas/notices qualifiés en L0, enrichissement de l'image CI unifiée `local/mca-ci-tools` sur Alpine maintenue épinglée 18.1/19.1 avec Biome 2.6.10, Opengrep 2.1.0, Trivy 0.77.0 + trivy-checks 2.3.1, Kubeconform 0.6.7 + catalogue complet schémas K8s + 3 CRD 21.1 et kustomize officiel 20.1, intégration du sous-ensemble code dans `local/mca-worker-repair` ET `local/mca-worker-ui`, levée du codage en dur `arm64` avec kits séparés par architecture), avec ses tests, et rien d'autre. »

Règles :
- Un sujet vérifié = un commit `MCA-411 : …` de 72 caractères au plus.
- Aucune image `local/mca-quality-tools` séparée (`19.1`) : enrichir l'unique image CI existante `local/mca-ci-tools` (`code/cmd/mca-ci-step/Dockerfile`, rôle `ci-tools`, variable existante `MCA_IMAGE_CI_TOOLS`).
- Épingler strictement toutes les versions, provenances, licences (notices `LGPL-2.1`, `CC0-1.0`, `Apache-2.0`, `MIT` + accès source amont `Opengrep v2.1.0`) et SHA-256 issus de L0 dans `config/downloads.txt` et `code/images/quality/` (base Alpine maintenue par digest `sha256:`, jamais de tag mutable, jamais `get.trivy.dev`).
- Embarquer le sous-ensemble commun de la porte code (`mca-ci-step`, `Biome 2.6.10`, `Opengrep 2.1.0`, `/etc/mca-quality/biome.json`, `/etc/mca-quality/rules/opengrep-js-ts.yaml`, notices, `/etc/mca-quality/policy.digest`) à l'identique dans `local/mca-ci-tools`, `local/mca-worker-repair` ET `local/mca-worker-ui` (`Trivy`, `Kubeconform` et `kustomize` uniquement dans `local/mca-ci-tools`).
- Lever le codage en dur `linux/arm64` dans `code/cmd/mca-build/images.go`, `code/internal/platform/day0/verify_images.go` et séparer les sorties par architecture dans `code/internal/platform/ops/offline.go` (afin que `arm64` et `amd64` ne s'écrasent jamais).
- Écrire d'abord les tests Go : sélection d'architecture, calcul `policy.digest`, empreintes SHA-256 du paquet de règles, refus d'archive altérée ou de mauvaise architecture, `RequireLocalImages`.
- Vérifier dans Apple `container` (jamais `container system stop`/`restart`) l'import et l'exécution hors ligne (cache vide, réseau coupé `--network none --no-dns`) de `local/mca-ci-tools`, `local/mca-worker-repair` et `local/mca-worker-ui` sur `linux/arm64` ET `linux/amd64` (noter émulation Rosetta), en relevant le pic RAM d'`Opengrep --enable-interfile` dans les images workers (limites 2 Gi / 3 Gi) ; consigner les preuves dans `/Users/fire/code/projects/me/MCA/.local/state/mca411-l3b-notes.txt`.
- Interdits propres au lot : aucune action sur `mca-cluster`, ne pas supprimer SonarQube, aucune archive `.tar` ni secret dans Git, ne pas lancer `mca-check --all`.
- Synchronise avec `git fetch origin && git rebase origin/main` avant les contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l3b-state.json`) : `go -C code test -race -count=1 ./internal/core ./internal/platform/oci ./internal/platform/ops ./internal/platform/day0 ./cmd/mca-build` et `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules`.
- Écrire l'entrée finale dans `comments.md`, pousser avec `git push origin HEAD:main`, vérifier `git log origin/main..HEAD` vide, retirer `/tmp/mca-agent-411-l3b` et faire `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.

Vérifiable à la fin : commits poussés sur `main`, tests ciblés verts, preuves hors ligne `arm64` + `amd64` (dont pic RAM workers) des 3 images dans `.local/state/mca411-l3b-notes.txt`.

Puis arrête-toi et rends un compte rendu en français : commits, preuves multi-arch et RAM, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" test -race -count=1 ./internal/core ./internal/platform/oci ./internal/platform/ops ./internal/platform/day0 ./cmd/mca-build` → `PASS`.
2. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules` → `EXIT=0`.
3. Vérifier dans `git -C "$SESSION_DIR" show --stat HEAD` l'absence de `.tar` ou de secret, et dans `.local/state/mca411-l3b-notes.txt` les preuves hors ligne `arm64` + `amd64` et mesures RAM des 3 images.

---

### Lot L4a — Porte qualité CI standard (`10.1`, `11.1`, `13.1`, `30.1`, `31.4`), intégrité et contrat contrôleur

**Prérequis vérifiés par le superviseur** :
- Lot L3b validé (`GO`).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L4a : porte qualité CI standard (10.1), escalade failles graves (11.1, 13.1, 30.1, 31.4), intégrité anti-contournement humain + IA et contrat contrôleur. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l4a, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l4a origin/main`. Tu lis et écris uniquement dans ton worktree et sous /tmp, sauf pour la synchronisation Git du dossier principal.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `docs/architecture/controller.md` ; `/Users/fire/code/projects/me/MCA/.local/state/mca411-l0-complement-notes.txt` (table règle → catégorie) ; `design.md` (§5.1 décisions 11.1, 13.1, 30.1, 31.4) et `plan.md` (§2.3, §3 L4a) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L4a du plan de MCA-411 (étape unique `quality-gate` sur `LocalImage("ci_tools")` après `security-gate` et avant `install`/`regression`, copie lecture seule, `Biome` bugs + `noGlobalEval` en `security_critical` 31.4 + 5 règles security sûres en informatif + `Opengrep --strict --disable-nosem --jobs 1 --enable-interfile --dataflow-traces --json` sur les 4 règles JS/TS sans règle `eval`, envoi authentifié avant code candidat, anti-contournement humain + IA distinguant commentaires et chaînes littérales, enrichissement `QualityResult`/`QualityIssue`, escalade 11.1 bloquante simple sur tous les chemins selon 13.1, solde de dette comparable et mise à jour de `docs/architecture/controller.md`), avec ses tests, et rien d'autre. »

Règles :
- Un sujet vérifié = un commit `MCA-411 : …` de 72 caractères au plus.
- Écrire d'abord les tests Go pour tous les cas de `plan.md` §3 L4a : modes strict et `security-first` (`bug` vs `security_critical` `Biome noGlobalEval` et `Opengrep` vs `info`, constats mixtes, regroupement si 2 entrées atteignent le même puits en inter-fichiers), `decideQuality` / `repairFailed` / `no_patch` / plafond / relance, rapport absent/illisible/0 fichier/fichier attendu omis/erreur JSON `Opengrep` (`unavailable`), lien symbolique sortant refusé, directives de suppression (`// NOSONAR`, `biome-ignore`, `nosemgrep`, `nosem`, `trivy:ignore`) en commentaire (humain ET IA → `integrity_violation`, jamais tolérée) vs chaîne littérale innocente (`pass`), fausse preuve candidate, réponse tardive, 2 exécutions même SHA, `policy_digest` inattendu, solde de dette refusé sur `disabled`/`unavailable`/périmètre rétréci, et maintien du blocage sur tests unitaires rouges même après tolérance qualité.
- Ne pas créer de champ `Status` doublon sur `QualityResult` (conserver `Verdict` + `Raw`, ajouter `PipelineNumber`, `PolicyDigest`, `ScopeDigest`, `ExpectedFiles`, `AnalyzedFiles`, et `Category` + `Engine` (`biome` | `opengrep` | `trivy` | `kubeconform`) sur `QualityIssue`).
- Mettre à jour `docs/architecture/controller.md` dans le même commit.
- Interdits propres au lot : ne pas toucher au cluster, ne pas retirer SonarQube, ne pas lancer `mca-check --all`.
- Synchronise avec `git fetch origin && git rebase origin/main` avant les contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l4a-state.json`) : `go -C code test -race -count=1 ./internal/core ./internal/store ./internal/cistep ./internal/controller` et `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc`.
- Écrire l'entrée finale dans `comments.md`, pousser avec `git push origin HEAD:main`, vérifier `git log origin/main..HEAD` vide, retirer `/tmp/mca-agent-411-l4a` et faire `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.

Vérifiable à la fin : commits poussés sur `main`, tests ciblés et `controller-doc` verts.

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
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L4b : rejeu qualité local exact dans les deux workers IA (`repair_node` et `ui_runner`) et verrouillage du test `validateTitle('NaN')` dans `demo-app`. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l4b, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l4b origin/main`. Tu lis et écris uniquement dans ton worktree et sous /tmp, sauf pour la synchronisation Git du dossier principal.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `plan.md` (§2.4, §3 L4b) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L4b du plan de MCA-411 (transmission du contrat qualité dans `JobSpec`, mise à jour `BuildRepairPrompt` avec `mca-ci-step quality-check --local`, rejeu qualité local exact `Biome` + `Opengrep --enable-interfile` à l'étape 9 de `RunRepair` sur l'arbre proposé complet pour `repair_node` et `ui_runner` avec incident OOM/erreur en `infra`, et ajout du test `validateTitle('NaN')` dans `code/demo-app/test.js`), avec ses tests, et rien d'autre. »

Règles :
- Un sujet vérifié = un commit `MCA-411 : …` de 72 caractères au plus.
- Écrire d'abord les tests Go simulés de bout en bout dans `code/internal/worker/worker_test.go` couvrant : réparation propre, défaut persistant (`no_patch`, y compris `noGlobalEval` et faille `Opengrep`), violation d'intégrité (`no_patch`), moteur indisponible/timeout/OOM (`infra`, jamais de repli silencieux intra-fichier), patch hors périmètre, fichiers ajoutés bien analysés (jamais seulement `HEAD`), et les deux rôles `repair_node` et `ui_runner`.
- Ajouter dans `code/demo-app/test.js` l'assertion vérifiant que `validateTitle('NaN')` renvoie `{ ok: true, title: 'NaN' }`.
- Interdits propres au lot : ne pas toucher au cluster, ne pas retirer SonarQube, ne pas lancer `mca-check --all`.
- Synchronise avec `git fetch origin && git rebase origin/main` avant les contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l4b-state.json`) : `go -C code test -race -count=1 ./internal/worker ./internal/controller`, `node --test code/demo-app/test.js` (si `node` disponible, sinon via Apple `container`), et `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules`.
- Écrire l'entrée finale dans `comments.md`, pousser avec `git push origin HEAD:main`, vérifier `git log origin/main..HEAD` vide, retirer `/tmp/mca-agent-411-l4b` et faire `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.

Vérifiable à la fin : commits poussés sur `main`, tests worker/controller et `demo-app/test.js` verts.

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
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L5 : lecteur LCOV pur Go (2.1), découplage du SAST, stockage durable hors `purgeEvidence`, restitution Forgejo et suppression de la double exécution. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l5, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l5 origin/main`. Tu lis et écris uniquement dans ton worktree et sous /tmp, sauf pour la synchronisation Git du dossier principal.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `code/demo-app/package.json` ; `plan.md` (§2.5, §3 L5) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L5 du plan de MCA-411 (parseur LCOV pur Go dans `mca-ci-step`, découplage total du SAST, suppression de la double exécution dans `regression` après preuve d'équivalence `demo-app`, distinction « non mesurée » vs `0,0 %`, mesure initiale idempotente à l'inscription, promotion du rapport sur fusion fast-forward y compris sur reprise, stockage durable hors `purgeEvidence`, restitution Forgejo + détail fichier/ligne, retrait `coverage-main` et mise à jour de `controller.md` et `business-rules.md`), avec ses tests, et rien d'autre. »

Règles :
- Un sujet vérifié = un commit `MCA-411 : …` de 72 caractères au plus.
- Zéro outil externe (`octocov` écarté) ; 100 % Go dans `code/internal/cistep/`.
- Écrire d'abord les tests Go pour : LCOV valide avec lignes `DA`, doublons fichier/ligne cumulés, vrai `0 %` (`LF > 0, LH == 0`), absent/vide/corrompu (`non mesurée`), indépendance totale vis-à-vis de `build.test` (informatif, jamais bloquant), découplage `quality.static_analysis.enabled: false`, fusion fast-forward au même SHA (et reprise), PR non mesurée préservant la dernière référence `main` avec son SHA, survie du détail `main` à `purgeEvidence`, et déclencheur initial idempotent `(project, baseline_sha)`.
- Mettre à jour `docs/architecture/controller.md` et `docs/manuals/administrator/business-rules.md` (passage de « absent = 0 % » à « non mesurée ») dans le même commit.
- Interdits propres au lot : ne pas toucher au cluster, ne pas retirer SonarQube, ne pas lancer `mca-check --all`.
- Synchronise avec `git fetch origin && git rebase origin/main` avant les contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l5-state.json`) : `go -C code test -race -count=1 ./internal/core ./internal/store ./internal/cistep ./internal/controller` et `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc`.
- Écrire l'entrée finale dans `comments.md`, pousser avec `git push origin HEAD:main`, vérifier `git log origin/main..HEAD` vide, retirer `/tmp/mca-agent-411-l5` et faire `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.

Vérifiable à la fin : commits poussés sur `main`, tests ciblés et `controller-doc` verts.

Puis arrête-toi et rends un compte rendu en français : commits, cas couverts, preuve d'équivalence `demo-app`, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" test -race -count=1 ./internal/core ./internal/store ./internal/cistep ./internal/controller` → `PASS`.
2. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc` → `EXIT=0`.

---

### Lot L6 — Contrôles complémentaires CI standard (`12.1`, `14.1`, `20.1`, `21.1`, `34.4`) : `trivy config`, SBOM CycloneDX et `Kubeconform`

**Prérequis vérifiés par le superviseur** :
- Lot L5 validé (`GO`).
- Décisions **`14.1`** et **`34.4`** actées : `Kubeconform -strict` bloquant + courte liste critique `trivy config` validée directement sur les vrais rendus Helm (`infra-gitops`), Kustomize (`apps-gitops`) et `code/demo-app/Dockerfile` dans ce lot, reste informatif.

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L6 : intégration hors ligne en CI standard de `trivy config` (`Dockerfile` + manifestes rendus, 14.1, 34.4), SBOM CycloneDX informatif (inventaire sources/dépendances) et `Kubeconform -strict` avec schémas complets (21.1) sur les YAML rendus Helm et `kustomize` officiel (20.1). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l6, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l6 origin/main`. Tu lis et écris uniquement dans ton worktree et sous /tmp (ainsi que `/Users/fire/code/projects/me/MCA/.local/state/mca411-l6-notes.txt`), sauf pour la synchronisation Git du dossier principal.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `/Users/fire/code/projects/me/MCA/.local/state/mca411-l0-complement-notes.txt` ; `design.md` (§5.1 décisions 12.1, 14.1, 20.1, 21.1, 34.4) et `plan.md` (§2.6, §3 L6) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L6 du plan de MCA-411 (intégration hors ligne de `trivy config` sans `--offline-scan` avec verdict calculé depuis le rapport JSON sur la courte liste critique 14.1 validée sur les vrais rendus Helm/Kustomize/Dockerfile selon 34.4, génération SBOM CycloneDX informatif lié au SHA/pipeline/digest promu et validation `Kubeconform -strict` avec schémas K8s complets + 3 CRD 21.1 sur les rendus `helm template` et `kustomize` officiel 20.1 dans `infra-check` et `apps-gitops-validate`, sans `trivy image` ni `trivy-db`), avec ses tests, et rien d'autre. »

Règles :
- Un sujet vérifié = un commit `MCA-411 : …` de 72 caractères au plus.
- Zéro `trivy image`, zéro `trivy-db` (suivi dans MCA-413), zéro accès réseau. Attention au constat L0 (`34.4`) : `trivy config` v0.77.0 rejette `--offline-scan` (utiliser `--skip-check-update --skip-version-check --disable-telemetry --config-check /etc/mca-quality/trivy-checks --format json`) et peut retourner 0 même avec un constat critique → le verdict bloquant est calculé par `mca-ci-step` en lisant le JSON face à la courte liste critique MCA.
- Appliquer la séparation exacte de `plan.md` §2.6 : `Dockerfile` déclaré + SBOM CycloneDX informatif (inventaire sources/dépendances, état `SBOM indisponible` non bloquant) sur PR applicative ; `kubeconform -strict -summary` bloquant (catalogue complet K8s + 3 CRD `21.1`) + `trivy config` sur les YAML **rendus** par `helm template` (`infra-check`) et par le binaire officiel `kustomize` (`apps-gitops-validate`, `20.1`).
- Écrire d'abord les tests Go : `Dockerfile` sain vs fautif (constat critique avec sortie 0 de Trivy bien bloqué, constat informatif laissé passant), rendu Helm/Kustomize valide vs invalide vs rendu vide vs CRD, SBOM généré et non bloquant en erreur, zéro accès réseau.
- Prouver l'exécution hors ligne dans Apple `container` (`arm64` + `amd64` émulé, réseau coupé) sur les **vrais rendus Helm (`infra-gitops`), Kustomize (`apps-gitops`) et `code/demo-app/Dockerfile`** (`34.4`) : vérifier la concordance exacte entre la courte liste critique bloquante et nos déploiements réels (zéro faux blocage), et consigner dans `/Users/fire/code/projects/me/MCA/.local/state/mca411-l6-notes.txt`.
- Interdits propres au lot : ne pas toucher au cluster, ne pas retirer SonarQube, jamais `container system stop`/`restart`, ne pas lancer `mca-check --all`.
- Synchronise avec `git fetch origin && git rebase origin/main` avant les contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l6-state.json`) : `go -C code test -race -count=1 ./internal/core ./internal/cistep ./internal/controller` et `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc`.
- Écrire l'entrée finale dans `comments.md`, pousser avec `git push origin HEAD:main`, vérifier `git log origin/main..HEAD` vide, retirer `/tmp/mca-agent-411-l6` et faire `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.

Vérifiable à la fin : commits poussés sur `main`, tests ciblés verts, preuves hors ligne sur vrais rendus Helm/Kustomize/`Dockerfile` dans `.local/state/mca411-l6-notes.txt`.

Puis arrête-toi et rends un compte rendu en français : commits, preuves et liste critique `trivy config` validée, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" test -race -count=1 ./internal/core ./internal/cistep ./internal/controller` → `PASS`.
2. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc` → `EXIT=0`.
3. Relire `.local/state/mca411-l6-notes.txt` (preuves hors ligne `arm64` + `amd64` sur vrais rendus Helm/Kustomize/`Dockerfile`, absence totale de `trivy-db`).

---

### Lot L7 — Recette réelle de bascule et preuve de retour arrière sur `MacStudio2` (avant retrait Sonar)

**Prérequis vérifiés par le superviseur** :
- Lots L0 à L6 validés (`GO`).
- Session dédiée ouverte par l'utilisateur (banc réel `MacStudio2` / `mca-cluster`).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L7 : recette réelle de bascule et preuve de retour arrière sur `MacStudio2` avant tout retrait de SonarQube. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l7, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l7 origin/main`. Tu lis et écris dans ton worktree et sous /tmp (ainsi que `/Users/fire/code/projects/me/MCA/.local/state/mca411-l7-notes.txt`), sans modifier `/Users/fire/code/projects/me/MCA` hors synchronisation Git finale.
Banc autorisé (`config/mca.env`) : machine `MacStudio2`, cluster `kiac` `mca-cluster`, contexte `mca-cluster-context` (`kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache`), hôtes `*.mca.local`, oMLX `http://192.168.64.1:8000/v1`.

À lire d'abord, en entier : AGENTS.md (§2 inclus) ; PROJECT_RULES.md §4 ; `.claude/skills/cluster-health/SKILL.md` ; `plan.md` (§3 L7) et `reviews.md` (section L7) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L7 du plan de MCA-411 (implémentation de la panne réversible `fault quality` + diagnostic associé pour PANNE-3, déploiement de la nouvelle chaîne sur `mca-cluster`, exécution des 9 preuves réelles dont le retour arrière AVANT le reset, sans supprimer SonarQube ni aucun PVC non autorisé), et rien d'autre. »

Règles :
- Avant toute action sur le cluster, appliquer `cluster-health` et noter l'état initial (ex. `Pause` ou `Production`) pour le rétablir à la fin. Ne jamais exporter `MCA_STATE_FILE` vers `/tmp` pour les commandes réelles sur le banc.
- Interdits absolus : jamais `RECREATE_CLUSTER=1`, `--destroy`, `teardown`, `reset platform`, `kiac delete cluster`, suppression de PVC (seule exception explicitement actée par la décision `15.2` : avant synchronisation GitOps, vérifier `kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache get pvc -n woodpecker maven-cache` est `Pending` avec 0 pod consommateur, puis laisser Argo CD supprimer cet unique PVC ; tout autre PVC reste strictement intact), modification de `.local/backups/forgejo-dump.zip`, ni `container system stop`/`restart` (MCA-389).
- Livrer d'abord (avec tests Go) la panne réversible `fault quality` et son diagnostic `platform diagnose` pour PANNE-3, puis reconstruire les images locales nécessaires, déployer via `infra-gitops` et exécuter les **9 preuves dans l'ordre exact de `plan.md` §3 L7** : (1) `offline-images --check`, (2) contrôle PVC `maven-cache` (`15.2`) + `day0 --verify`, (3) CI-5 (`title === NaN` bloqué par `Biome`, rejeu local IA, `'NaN'` littéral préservé, promotion même digest), (4) CI-6 (pipeline applicatif refusé + contre-preuve humaine `biome-ignore`/`nosemgrep` distincte → `integrity_violation`), (5) `legacy-out-of-scope.js` (`security-first` mode dégradé + dette) et escalade `11.1`/`13.1` sur faille `security_critical` (`Biome noGlobalEval` `31.4` et/ou règle `Opengrep`), (6) PANNE-3 (`fault quality` strict vs `security-first` + `platform diagnose`), (7) `projects test-pr demo-app --yes --watch`, (8) **retour arrière AVANT reset** (revenir à l'ancienne révision GitOps + contrat/contrôleur compatibles conjointement, prouver 1 pipeline vert sur l'ancienne révision, puis réappliquer la nouvelle révision), (9) R15 (`CONFIRM_RECETTE=1 mca-platform reset acceptance` + `day0 --verify` = 0, trim unique, preuves hors recette intactes).
- Conserver hors des historiques purgés les références exactes de retour arrière ; annuler toute modification temporaire ; consigner toutes les preuves (machine `scutil --get LocalHostName`, cluster `mca-cluster`, commit exact, durées, digests promus) dans `/Users/fire/code/projects/me/MCA/.local/state/mca411-l7-notes.txt`.
- Synchronise avec `git fetch origin && git rebase origin/main`, lance les tests Go touchés + `check-project-rules`, écris l'entrée finale dans `comments.md`, pousse sur `origin/main` (`git push origin HEAD:main`), vérifie `git log origin/main..HEAD` vide, rétablis l'état trouvé du cluster, retire `/tmp/mca-agent-411-l7` et fais `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.

Vérifiable à la fin : `.local/state/mca411-l7-notes.txt` contenant les 9 preuves réelles datées et chronométrées (dont le retour arrière prouvé avant reset), `day0 --verify` = 0, cluster rétabli, commits poussés sur `main`.

Puis arrête-toi et rends un compte rendu en français : preuves observées, durées mesurées, corrections éventuelles et état du cluster. Ne commence pas le lot L8a.
```

**Vérification du superviseur** :
1. Relire `.local/state/mca411-l7-notes.txt` : vérifier les 9 points complets de `plan.md` §3 L7 (machine, cluster, commit, digests, retour arrière prouvé avant reset).
2. Vérifier `mca-platform day0 --verify` = 0 et `mca-platform platform status`.
3. Si un seul point manque ou échoue → `NO-GO` sur L8a tant que l'écart n'est pas résolu.

---

### Lot L8a — Retrait complet de SonarQube dans le code, `docs/architecture/security.md` et contrôle global

**Prérequis vérifiés par le superviseur** :
- GO formel du superviseur sur le lot **L7** consigné dans `comments.md`.

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L8a : retrait complet de SonarQube dans le code, les manifestes, les manuels et les règles, rédaction de `docs/architecture/security.md`, alignement documentaire et `mca-check --all` final. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l8a, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l8a origin/main`. Tu lis et écris uniquement dans ton worktree et sous /tmp, sauf pour la synchronisation Git du dossier principal.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md (§4, §5, §8) ; `/Users/fire/code/projects/me/MCA/.local/state/mca411-l0-complement-notes.txt` ; `plan.md` (§2.8, §3 L8a) et `reviews.md` (section P2 Exactitude sécurité et L8) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L8a du plan de MCA-411 (retrait complet de SonarQube dans le code, les manifestes, la CLI, la documentation et les règles sans toucher au cluster, rédaction de `docs/architecture/security.md`, alignement de tous les documents y compris ceux lus par le code, et `mca-check --all` complet), avec ses tests, et rien d'autre. »

Règles :
- Un sujet vérifié = un commit `MCA-411 : …` de 72 caractères au plus.
- Écrire d'abord les tests de rendu pour une **installation neuve** ET une **mise à niveau depuis SonarQube 25.1** sans aucune dépendance résiduelle à SonarQube.
- Retirer toutes les références actives à SonarQube : `code/gitops/infra-gitops/sonarqube/`, `sonarqube-app.yaml`, `sonarqube-resources-app.yaml`, `code/cmd/mca-sonar-gate/`, `code/images/Dockerfile.sonar-scanner`, `MCA_IMAGE_SONAR_SCANNER` (câblage atomique inverse), `mca-sonar-token`, `sonarqube.mca.local`, `values-sonarqube.yaml`, `fault sonar`, étapes Sonar de `reset`/`start`/`stop`/`finalize`/`day0 --verify`, diagnostic `sonarqube-injoignable`, `commands.toml`, tests.
- Rédiger **`docs/architecture/security.md`** selon `plan.md` §2.8 : fonctionnel d'abord puis technique, schéma Mermaid, matrice exacte des 4 couches (`Biome 2.6.10` + `noGlobalEval` `31.4`, `Opengrep 2.1.0` 4 règles JS/TS `25.3`/`30.1`, `Trivy config` + SBOM `14.1`/`34.4`, `Kubeconform` + `kustomize` `20.1`/`21.1`, renvoi MCA-413 pour `trivy image`, hors périmètre assumé), formulations exactes sur la signature Ed25519 de la requête Woodpecker vers l'extension, authentification du producteur de verdict, caractère déclaratif du LCOV, portée source/dépendances du SBOM, distinction artefacts épinglés par SHA-256/digest/Cosign vs images encore par tag (`osv-scanner`, `kaniko`, `node`), licences (`LGPL-2.1`, `CC0-1.0` `22.1`, refus *source-available*).
- Mettre à jour `docs/manuals/administrator/business-rules.md`, `diagnostics.md`, `docs/manuals/commands/all-commands.md` + `code/internal/console/commands.toml`, `docs/architecture/controller.md`, `overview.md`, `docs/manuals/developer/ai-repair.md`, `docs/vision.md`, `README.md`, `README.fr.md`, ainsi que `AGENTS.md`, `PROJECT_RULES.md` §5, `.claude/rules/checks-and-tests.md` et `.claude/skills/controller-short-cycle` (retrait des références obsolètes à SonarQube et alignement sur le cycle court unifié).
- Synchronise avec `git fetch origin && git rebase origin/main`, puis exécute les contrôles obligatoires (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l8a-state.json`) :
  - `go -C code run ./cmd/mca-console --verify --root "$PWD"`
  - `go -C code test -race -count=1 ./internal/console ./internal/tools/diagnostichelper`
  - `L=$(mktemp /tmp/mca-check.XXXXXX); go -C code run ./cmd/mca-check --all > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC" "$L"` -> attendu `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`.
- Interdits propres au lot : aucune action sur le cluster `mca-cluster`, aucun secret lu.
- Écrire l'entrée finale dans `comments.md`, pousser avec `git push origin HEAD:main`, vérifier `git log origin/main..HEAD` vide, retirer `/tmp/mca-agent-411-l8a` et faire `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.

Vérifiable à la fin : zéro référence active résiduelle à SonarQube dans `code/` et `config/`, `docs/architecture/security.md` exact et complet, `mca-console --verify` et `mca-check --all` verts, commits poussés sur `main`.

Puis arrête-toi et rends un compte rendu en français : commits, résultats `mca-check --all`, chaque fichier modifié et pourquoi. Ne commence pas L8b.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `L=$(mktemp /tmp/mca-check.XXXXXX); GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" run ./cmd/mca-check --all > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC" "$L"` → `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`.
2. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-console --verify --root "$SESSION_DIR"` → `EXIT=0`.
3. `grep -rn -i sonar "$SESSION_DIR/code/" "$SESSION_DIR/config/"` → zéro dépendance active résiduelle (hors compatibilité historique `state.json` documentée).
4. Relire `$SESSION_DIR/docs/architecture/security.md` (exactitude Ed25519, 4 couches, `Biome`/`Opengrep`, MCA-413, épinglage, licences `LGPL-2.1`/`CC0-1.0`).

---

### Lot L8b — Bascule réelle sans SonarQube sur `MacStudio2` (retrait explicite des charges, PVC conservés) et mesures finales avant/après

**Prérequis vérifiés par le superviseur** :
- GO formel du superviseur sur le lot **L8a** consigné dans `comments.md`.
- Session dédiée ouverte par l'utilisateur (retrait live et mesures finales).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L8b : mise à niveau réelle sans SonarQube sur `MacStudio2`, arrêt/suppression explicite des charges orphelines SonarQube (PVC conservés) et relevé final mesuré avant/après. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l8b, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l8b origin/main`. Tu lis et écris dans ton worktree et sous /tmp (ainsi que `/Users/fire/code/projects/me/MCA/.local/state/mca411-l8b-notes.txt`), sans modifier `/Users/fire/code/projects/me/MCA` hors synchronisation Git finale.
Banc autorisé (`config/mca.env`) : machine `MacStudio2`, cluster `kiac` `mca-cluster`, contexte `mca-cluster-context` (`kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache`), hôtes `*.mca.local`.

À lire d'abord, en entier : AGENTS.md (§2 inclus) ; PROJECT_RULES.md §4 ; `.claude/skills/cluster-health/SKILL.md` ; `design.md` (§4) et `plan.md` (§3 L8b) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L8b du plan de MCA-411 (reconstruction du kit hors ligne sans SonarQube, mise à jour `infra-gitops` et `helm upgrade argocd` pour désactiver dex/notifications, retrait explicite des charges orphelines SonarQube/PostgreSQL en conservant tous les PVC, preuve d'exploitation nominale sans SonarQube et relevé complet des indicateurs avant/après sur `mca-cluster`), et rien d'autre. »

Règles :
- Appliquer `cluster-health` d'abord et noter l'état initial du banc pour le rétablir en fin de lot. Ne jamais exporter `MCA_STATE_FILE` vers `/tmp` pour les commandes réelles sur le banc.
- Interdits absolus : **aucune suppression de PVC** (les PVC `sonarqube` restent en place pour permettre un retour arrière), jamais `container system stop`/`restart`, aucun secret lu.
- Reconstruire les binaires et le kit hors ligne sans SonarQube (`mca-build`, `offline-images`) et vérifier `mca-platform offline-images --check` = 0.
- Déployer la nouvelle révision `infra-gitops` et exécuter `helm upgrade argocd ...` avec les valeurs `RenderArgoCDValues()` (désactivation effective de `argocd-dex-server` et `argocd-notifications-controller`).
- Retirer explicitement les charges orphelines du namespace `sonarqube` (StatefulSets, Deployments, Services, HTTPRoute laissés par l'absence de `finalizers` sur `sonarqube-app` et `sonarqube-resources`), puis vérifier que les pods SonarQube et PostgreSQL ont disparu et que les PVC existent toujours (`kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache -n sonarqube get pvc`).
- Prouver l'exploitation nominale **sans SonarQube** : `mca-platform day0 --verify` = 0, `mca-platform platform diagnose` propre, cycle `mca-platform platform stop` puis `mca-platform platform start` (mesurant le nouveau temps `PodScheduled → Ready` le plus lent).
- Relever tous les indicateurs mesurables avant/après de `design.md` §4 (`kubectl top pods -A`, `du -sh .local/offline-images`, temps démarrage pod le plus lent, durée `mca-check --all`, durée `MCA_JALONS=1 mca-platform day0 --verify`, cycle court `day0 --reload controller`, durée `reset acceptance`, PR nominale `projects test-pr demo-app --yes --watch`) dans `/Users/fire/code/projects/me/MCA/.local/state/mca411-l8b-notes.txt` avec machine (`scutil --get LocalHostName`), cluster `mca-cluster`, commit exact, et consigner l'état de la preuve `amd64` native (`miniserver`, `34.4`).
- Rétablir l'état trouvé du cluster ; si une correction de code mineure a été nécessaire, la commiter, synchroniser (`git fetch origin && git rebase origin/main`), relancer `mca-check --all`, écrire l'entrée finale dans `comments.md`, pousser sur `origin/main` (`git push origin HEAD:main`), retirer `/tmp/mca-agent-411-l8b` et faire `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.

Vérifiable à la fin : zéro pod SonarQube actif, PVC SonarQube conservés, `offline-images --check` = 0, `day0 --verify` = 0, `platform diagnose` et `stop`/`start` verts sans SonarQube, tableau comparatif avant/après complet dans `.local/state/mca411-l8b-notes.txt`, cluster rétabli.

Puis arrête-toi et rends un compte rendu en français : preuves observées, tableau avant/après mesuré, état des PVC, état preuve `amd64` native et état du cluster.
```

**Vérification du superviseur** :
1. Relire `.local/state/mca411-l8b-notes.txt` : vérifier l'absence de pods SonarQube, la présence intacte des PVC SonarQube, `offline-images --check` = 0, `day0 --verify` = 0, `platform diagnose` propre, `stop`/`start` vérifié et le tableau complet avant/après (machine, cluster, commit).
2. Si un commit de code a été ajouté en L8b, rejouer `mca-check --all` dans `$SESSION_DIR`.

---

## 5. Fin de chantier et clôture

1. Vérifier que tous les commits validés des lots L0 à L8b sont publiés sur `origin/main` (`git log origin/main..HEAD` vide, aucun worktree temporaire subsistant sous `/tmp`).
2. Reporter dans le `comments.md` de MCA-411 le tableau comparatif final avant/après (avec machine, cluster et commit) et les preuves de `mca-check --all`, puis pousser sur `origin/main`.
3. **Décision sur la piste différée `C6` (dernière case d'`issue.md`)** : présenter le compte rendu final à l'utilisateur pour décider s'il souhaite enchaîner l'étude/arbitrage de `C6` (K3s mono-nœud `kiac --workers 0`) maintenant ou la retirer/reporter (une issue ne passe dans `past/` que lorsque toutes ses cases d'« Attendu » sont cochées, `AGENTS.md` §6.5).
4. Une fois toutes les cases d'« Attendu » cochées : retirer l'étiquette `in progress` dans `issue.md` (commit dédié poussé sur `main`), puis déplacer le dossier de MCA-411 dans `past/` dans un **commit qui ne fait que déplacer** (`PROJECT_RULES.md` §4.1), pousser `origin/main` et synchroniser `/Users/fire/code/projects/me/MCA` (`git pull --ff-only`).
