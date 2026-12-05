# Superviser l'allègement et l'accélération de MCA (MCA-411) : confier chaque lot, puis vérifier le travail rendu

Ce document permet à un agent de supervision de faire exécuter, lot par lot (**L0 à L8c**), le plan d'implémentation de MCA-411 (`plan.md`), et de vérifier objectivement chaque lot avant de passer au suivant. Le détail technique vit dans `plan.md` (§1 à §3) ; ce document ne le recopie pas : il précise les rôles, l'ordre des lots, les prompts autonomes prêts à coller et les contrôles du superviseur.

> **Garde-fou absolu (`AGENTS.md`, règles n° 1 à n° 3)** : ce `supervision.md`, comme `plan.md`, n'est jamais un feu vert d'exécution. Rien ne démarre tant que l'utilisateur n'a pas approuvé explicitement le plan et donné le message de lancement (ou lancé un lot précis).

---

## 1. Avant de commencer

### 1.1 Prérequis à confirmer par l'utilisateur avant L0

- **Accord explicite d'exécution du plan et d'orchestration** (`AGENTS.md` §1, règles n° 1 et n° 2), exprimé dans le message de lancement (§1.2).
- **Publication directe sur `main` via worktrees détachés (`AGENTS.md`, règle n° 6, 05/12/2026)** : zéro branche de tâche et zéro PR GitHub par défaut. Le dossier principal `/Users/fire/code/projects/me/MCA` reste propre sur `main`. Chaque agent d'exécution travaille dans son worktree détaché `/tmp/mca-agent-411-<lot>` créé depuis `origin/main`, synchronise avec `git fetch origin && git rebase origin/main`, applique les contrôles du lot, pousse chaque commit vérifié aussitôt sur `origin/main` (`git push origin HEAD:main`), retire son worktree (`git worktree remove`) et met à jour `MCA/` (`git pull --ff-only`). Aucun commit WIP sur `main`.
- **Décisions d'arbitrage toutes actées (`design.md` §5.1, questions 1 à 38)** : `1.1`, `2.1`, `3.4`, `4.2`, `5.2`, `6.1`/`7.1`/`8.1`, `10.1`, `11.1`, `12.1` (`12.2` → `MCA-413`), `13.1`, `14.1`, `15.2`, `18.1`, `19.1`, `20.1`, `21.1`, `22.1`, `23.1`, `25.3`, `26.1`, `27.1`, `28.1`, `29.1`, `30.1`, `31.4`, `32.1`, `33.1`, `34.4`, `35.1`, `36.1`, `37.1`, `38.2` (Q9 abandonnée ; Q16, Q17, Q24 closes sans objet). Aucun arbitrage ouvert avant L0–L8c ; seule la piste ultérieure `C6` (K3s mono-nœud) reste prévue pour étude sur banc après retrait de SonarQube.
- **Prérequis moteur Apple `container` (L0, L1b, L3b, L6)** : vérifier `container system status` (service en marche) avant de confier le lot. **Ne jamais exécuter `container system stop` ni `container system restart` tant qu'un cluster `kiac` existe** (MCA-389) ; si le service est arrêté alors qu'un cluster existe, demander l'arbitrage de l'utilisateur.
- **Bancs de test autorisés** :
  - **Mac (`L2b`, `L7`, `L8b`)** (`config/mca.env`) : machine `MacStudio2`, cluster `kiac` **`mca-cluster`**, contexte **`mca-cluster-context`** (`kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache`), hôtes **`*.mca.local`**, serveur IA local `http://192.168.64.1:8000/v1` (`oMLX`). Pilotage depuis worktree obligatoire avec `MCA_PLATFORM_DIR=/Users/fire/code/projects/me/MCA` (jamais `--adopt-platform`), binaires du worktree compilés avec `-targets darwin/arm64,linux/arm64` et invoqués directement (`unset MCA_DAY0_SCRIPT`, `GOCACHE=/tmp/mca411-<lot>-gocache`), `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off`, et écritures autorisées dans `.local/state/`, `.local/offline-images/` et `.local/bin/mca/` du dossier principal (`AGENTS.md` §2).
  - **Linux x86 (`L8c`, décision `38.2`)** : machine **`miniserver`** (session dédiée ouverte par l'utilisateur avec accord explicite pour ce banc Linux).
- **Interdits permanents** : jamais `RECREATE_CLUSTER=1`, `--destroy`, `mca-platform teardown`, `mca-platform reset platform`, `kiac delete cluster`, suppression de PVC (à la seule exception explicitement autorisée par la décision `15.2` pour l'unique PVC `Pending` `woodpecker/maven-cache` en **L7** après contrôle préalable `Pending`/0 pod consommateur), modification de `.local/backups/forgejo-dump.zip`, ni **`container system stop` / `restart` dès qu'un cluster `kiac` existe** (MCA-389).

### 1.2 Message de lancement du superviseur (à coller tel quel pour lancer le mode supervisé)

```text
Tu es le superviseur de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test). J'autorise l'exécution du plan de MCA-411 et l'orchestration pour cette tâche : tu vérifies d'abord les prérequis (dont `container system status`), puis tu confies les lots L0 à L8c décrits dans le supervision.md de MCA-411, un par un dans l'ordre, à des agents d'exécution (en t'arrêtant pour mon arbitrage si L0 échoue sur une provenance ou un binaire obligatoire, et en me demandant d'ouvrir une session dédiée pour les lots sur banc réel L2b, L7, L8b sur MacStudio2 et L8c sur miniserver). J'autorise les écritures nécessaires dans `.local/offline-images/`, `.local/bin/mca/` et `.local/state/` de `/Users/fire/code/projects/me/MCA` lors des lots sur banc réel L2b, L7 et L8b. Lis d'abord AGENTS.md, PROJECT_RULES.md §4, puis design.md (§5.1), plan.md et supervision.md de MCA-411 en entier. Tu ne codes rien, tu ne corriges rien, tu n'installes rien sans mon accord explicite ; tu vérifies chaque lot dans ton propre worktree détaché /tmp/mca-supervision-<session> avant de confier le suivant. À chaque écart qui engage un choix nouveau, tu t'arrêtes et tu me poses la question au format d'arbitrage.
```

*(Si l'utilisateur préfère piloter directement un agent d'exécution sans superviseur, il peut coller directement le prompt du lot L0 au §4 ci-dessous.)*

### 1.3 Ce que le superviseur fait et ne fait pas

- **Fait** : vérifier les prérequis (`git status`, `container system status`, SHA `origin/main`) avant chaque lot ; confier **un seul lot à la fois** (§2) ; vérifier qu'`origin/main` contient bien les commits annoncés ; exécuter les vérifications ciblées du lot (§4) dans son worktree détaché `/tmp/mca-supervision-<session>` (sans rejouer un contrôle déjà validé sur le même commit SHA, `AGENTS.md` §3) ; écrire l'entrée de supervision dans le `comments.md` de MCA-411 (§3), pousser sur `origin/main`, retirer son worktree et rendre compte à l'utilisateur ; à la fin de L8c, vérifier le tableau avant/après et soumettre la clôture (après décision sur la case `C6` et sur l'éventuel repli `3.4`).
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

Une fois le lot vérifié et la session de l'exécuteur close, le superviseur ajoute son entrée dans le `comments.md` de MCA-411 dans `$SESSION_DIR`, exécute `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-tools check-project-rules --root "$SESSION_DIR"`, commite (`MCA-411 : supervision du lot Lx, vérifié`), pousse avec `git -C "$SESSION_DIR" push origin HEAD:main`, retire `$SESSION_DIR` avec `git -C /Users/fire/code/projects/me/MCA worktree remove "$SESSION_DIR"`, puis met à jour le dossier principal avec `git -C /Users/fire/code/projects/me/MCA pull --ff-only`.

---

## 2. Comment confier un lot

| Lot | Objet (`plan.md`) | Gestes utilisateur | Durée indicative | Façon de confier |
|---|---|---|---|---|
| **L0** | §3 L0 : complément kit réel (`34.4`) — Cosign `Opengrep v2.1.0` (`opengrep_linux_aarch64`/`x86`) via image OCI `cosign` dans Apple `container` + archive source `LGPL-2.1`, Alpine maintenue (`18.1`), `kustomize v5.4.2` (`20.1`), catalogue K8s `v1.37.0-standalone-strict` + 3 CRD via extracteur Go (`21.1`), 4 règles YAML `Opengrep` JS/TS + `opengrep test --enable-interfile` (`31.4`) | Aucun (arbitrage seulement si NO-GO provenance/binaire) | 30–45 min | Sous-agent d'exécution |
| **L1a** | §3 L1a : parallélisation des tests `internal/platform/ops` (`Runner` injectable, isolation env, `t.Parallel()`, mesure avant/après) | Aucun | 60–90 min | Sous-agent d'exécution |
| **L1b** | §3 L1b : `mca-build` parallélisé avec publication atomique et respect `GOMODCACHE`, dédoublonnage `mca-worker-ui` (`3.4`, 3 navigateurs vérifiés), retrait `woodpecker-agent-0`, `argocd-dex`/`notifications`, nettoyage `.local/test-tmp/` (PVC `maven-cache` laissé jusqu'à L7) | Aucun | 45–75 min | Sous-agent d'exécution |
| **L2a** | §3 L2a (code + tests Go, sans cluster) : correctif R15 (inventaire paginé avant suppression, >50 objets, erreurs) + parallélisation `4.2` (`MCA_RESET_SEQUENTIAL=1`), cycle court `day0 --reload <role>` via PR `infra-gitops` (`35.1`), `offline-images --only` incrémental, `day0 --verify` parallélisé, `projects test-pr --watch` (`promoted`/`superseded`/`rolled-back`), `commands.toml` / `all-commands.md` | Aucun | 60–90 min | Sous-agent d'exécution |
| **L2b** | §3 L2b (banc réel `MacStudio2`) : mesures manquantes avant bascule (`test-pr --watch` sur Sonar, cycle court manuel), R15 séquentiel vs parallèle (`4.2`), `day0 --verify`, cycle court `day0 --reload controller` via PR `infra-gitops` (`35.1`) | Aucun (banc réel : attentes) | 45–60 min | **Session ouverte par l'utilisateur** (banc réel) |
| **L3a** | §3 L3a : contrat `quality.static_analysis`, migration `quality.sonar`, rejet double déclaration et bloc invalide (fail-closed explicite dans `candidatePolicy`), historique `state.json` (`13.1`) | Aucun | 30–60 min | Sous-agent d'exécution |
| **L3b** | §3 L3b : kit hors ligne multi-arch (`arm64` + `amd64` + `.ref` séparés), source unique `code/internal/qualitypolicy/` (`//go:embed` + `ExpectedDigest()`), téléchargements vérifiés `config/downloads.txt` → `.local/downloads/`, image CI unifiée `local/mca-ci-tools` sur Alpine (`18.1`, `19.1`, `20.1`, `21.1`, `22.1`), sous-ensemble code dans `mca-worker-repair` et `mca-worker-ui` + pic RAM | Aucun | 60–90 min | Sous-agent d'exécution |
| **L4a** | §3 L4a : porte qualité CI standard (`10.1`, `11.1`, `13.1`, `30.1`, `31.4`), route unique `POST /api/candidate/quality-gate`, table de verdicts §2.3, garde monotone du pipeline actif, instantané `git archive` du SHA candidat, anti-contournement humain+IA, dette conservatrice, `docs/architecture/controller.md` | Aucun | 60–90 min | Sous-agent d'exécution |
| **L4b** | §3 L4b : rejeu local exact (`quality-check --local` sur instantané du diff proposé) dans `repair_node` et `ui_runner`, gestion OOM scanner + perte worker entier, test `validateTitle('NaN')` dans `code/demo-app/test.js`, et `projects test-pr --scenario regression|bug-nan|integrity|security-critical` (`36.1`) + `commands.toml`/`all-commands.md` | Aucun | 60–75 min | Sous-agent d'exécution |
| **L5** | §3 L5 : couverture LCOV native en Go (`2.1`), découplage SAST, producteur sans jeton dans `regression` + envoi par collecte avec `MCA_TOKEN`, déclencheur initial idempotent `(repo_id, baseline_sha)`, fichier atomique durable `coverage-main/<project>.json` faisant foi, `GET /api/projects/<name>/coverage` + commentaire Forgejo, retrait `coverage-main` | Aucun | 45–75 min | Sous-agent d'exécution |
| **L6** | §3 L6 : `trivy config` (commandes L0, cache neuf inscriptible, lecture JSON) + SBOM CycloneDX (sans exclure `package-lock.json`) actifs même sans bloc `quality` JS/TS, `Kubeconform -strict` + `kustomize v5.4.2` sur PR GitOps (`37.1`), preuve hors ligne sur vrais rendus assemblés via `RenderGovernanceTree` (`34.4`) | Aucun | 45–75 min | Sous-agent d'exécution |
| **L7** | §3 L7 (banc réel `MacStudio2`, avant retrait Sonar) : `offline-images --check`, contrôle PVC `maven-cache` (`15.2`) puis suppression fichier + PR `infra-gitops` (`35.1`) + `day0 --verify`, 4 scénarios `projects test-pr --watch --scenario` (`36.1`), **retour arrière par PR `infra-gitops` AVANT reset**, puis R15 | Mot de passe Mac uniquement si `/etc/hosts` à corriger | 60–90 min | **Session ouverte par l'utilisateur** (banc réel) |
| **L8a** | §3 L8a : retrait complet SonarQube (code/manifestes/CLI/docs/règles + migration kit existant `requiredCmds`/`image_sources.go`), tests neuf + upgrade 25.1 + migration kit, `docs/architecture/security.md`, zéro mention active Sonar dans code/config/docs, `mca-console --verify`, `mca-check --all` final | Aucun | 60–90 min | Sous-agent d'exécution |
| **L8b** | §3 L8b (banc réel `MacStudio2`) : kit sans Sonar, PR `infra-gitops` (`35.1`) + `mca-platform day0` sans recréation (`helm upgrade argocd`, C3), retrait explicite des charges orphelines Sonar (PVC conservés), `day0 --verify`, `diagnose`, `stop`/`start`, tableau final avant/après | Accord éventuel séparé plus tard si purge PVC souhaitée | 45–75 min | **Session ouverte par l'utilisateur** (retrait live) |
| **L8c** | §3 L8c (banc réel Linux **`miniserver`**, décision `38.2`) : preuve native `linux/amd64` du kit, compatibilité K3s/`v1.37.0-standalone-strict`, exécution native hors ligne des outils + pic RAM `Opengrep --enable-interfile` + validation sur `miniserver` | Session et accord dédiés sur `miniserver` | 30–60 min | **Session ouverte par l'utilisateur** (`miniserver`) |

---

## 3. Entrée de supervision dans le fil de MCA-411, après chaque lot vérifié

Après chaque lot vérifié, le superviseur écrit une entrée dans le `comments.md` de MCA-411 (via son worktree détaché) :
- titre : `## AAAA-MM-JJ HH:MM — <nom du superviseur> (<modèle>, supervision)` ;
- un paragraphe = une seule ligne ; SHA vérifié sur `origin/main` ; chaque contrôle en `commande → résultat` (sans secret) ; mention de la machine (`scutil --get LocalHostName` ou `hostname`), du cluster (`mca-cluster` / `miniserver`) et du commit exact pour toute preuve réelle (MCA-361) ; verdict `GO` ou `NO-GO` ;
- commit : `MCA-411 : supervision du lot Lx, vérifié` (≤ 72 car.), poussé aussitôt avec `git push origin HEAD:main`.

---

## 4. Les lots : prérequis, prompt à confier, puis vérification du superviseur

### Lot L0 — Complément de qualification hors ligne du kit réel (`34.4`, sans campagne comparative)

**Prérequis vérifiés par le superviseur** :
- `git -C /Users/fire/code/projects/me/MCA status --short` → vide.
- `git -C /Users/fire/code/projects/me/MCA rev-parse --short origin/main` → SHA de référence noté.
- `container system status` → service Apple `container` en marche (**ne jamais lancer `container system stop`/`restart` si un cluster `kiac` existe**, MCA-389).
- Preuves L0 / L0 bis déjà présentes : `.local/state/mca411-l0-notes.txt`, `code/internal/cistep/testdata/quality-corpus/` et `docs/architecture/tech-choices/sast.md`.

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L0 : complément de qualification hors ligne du kit réel (décision 34.4, sans campagne comparative), sans toucher au cluster ni installer d'outil Homebrew. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l0, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l0 origin/main`. Tu lis et écris uniquement dans ton worktree et les fichiers temporaires de ta tâche sous /tmp (ainsi que `/Users/fire/code/projects/me/MCA/.local/state/mca411-l0-complement-notes.txt`), sauf pour la synchronisation Git du dossier principal.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `design.md` (§5.1), `plan.md` (§1, §2.2, §3 L0) de MCA-411 ; `docs/architecture/tech-choices/sast.md` ; `/Users/fire/code/projects/me/MCA/.local/state/mca411-l0-notes.txt` (en-tête et section 1 Acquisition — noter que son bilan historique `NO-GO` est dépassé par L0 bis et les décisions actées `25.3` et `34.4`).

Accord de l'utilisateur : « J'autorise l'exécution du lot L0 du plan de MCA-411 (réutilisation des preuves L0/L0 bis acquises, vérification Cosign d'`Opengrep v2.1.0` via l'image OCI officielle `cosign` dans Apple `container` sans installation sur le Mac + archivage de la référence source `LGPL-2.1`, épinglage de la base Alpine maintenue 18.1, acquisition et test hors ligne de `kustomize v5.4.2` 20.1 et du catalogue complet `v1.37.0-standalone-strict` + 3 CRD convertis en JSON en Go 21.1, versionnement et test par `opengrep test --enable-interfile` des 4 règles YAML JS/TS sans doublon `eval` 31.4, sans modifier le code de production ni toucher au cluster), et rien d'autre. »

Règles :
- Un sujet vérifié = un commit `MCA-411 : …` de 72 caractères au plus.
- Aucune campagne comparative sur corpus artificiel (`34.4`) ; ne pas rejouer les essais déjà acquis (`Biome 2.6.10`, `Trivy 0.77.0`, `Kubeconform 0.6.7`, `Opengrep 2.1.0` sur corpus) sauf vérification rapide de démarrage sur la nouvelle base Alpine maintenue si différente d'`alpine:3.19.1`.
- **Signature Cosign et provenance d'`Opengrep v2.1.0`** : utiliser les binaires officiels `opengrep_linux_aarch64` (`3abfc87d66f208efd143a1b408d489af934cea7d9968ab1f37dca001f9886092`) et `opengrep_linux_x86` (`d6a68a84c01a3d8ee933f60847decf1b4d0fd7791a26833b32b95922baf28974`) et leurs fichiers `.cert`/`.sig` de la release `v2.1.0`. Résoudre avec `crane digest` le digest `sha256:` de l'image OCI officielle `ghcr.io/sigstore/cosign/cosign` (version exacte consignée, zéro installation Homebrew), puis exécuter dans Apple `container` (avec réseau le temps du contrôle Sigstore/Rekor) :
  `cosign verify-blob --certificate <fichier.cert> --signature <fichier.sig> --certificate-identity https://github.com/opengrep/opengrep/.github/workflows/rolling-release.yml@refs/heads/main --certificate-oidc-issuer https://token.actions.githubusercontent.com <binaire>`
  Consigner aussi l'URL et le SHA-256 de l'archive source officielle `https://github.com/opengrep/opengrep/archive/refs/tags/v2.1.0.tar.gz`, les notices (`LGPL-2.1`, `CC0-1.0`) et la procédure d'accès administrateur aux sources (`business-rules.md:177`).
- **Alpine maintenue (`18.1`)** : identifier la branche Alpine stable maintenue, consigner sa version exacte + digests OCI de l'index et des manifestes `linux/arm64` et `linux/amd64`, et prouver le démarrage hors ligne (`--network none --no-dns`) de `Biome 2.6.10` (`musl`), `Opengrep 2.1.0`, `Trivy 0.77.0` et `Kubeconform 0.6.7`.
- **`kustomize v5.4.2` (`20.1`) et catalogue K8s `v1.37.0-standalone-strict` + 3 CRD (`21.1`)** :
  - Acquérir `kustomize_v5.4.2_linux_arm64.tar.gz` et `kustomize_v5.4.2_linux_amd64.tar.gz` (version exacte d'Argo CD `v2.12.3`), vérifier `checksums.txt` officiel + SHA-256, tester hors ligne sur les overlays réels de `code/gitops/apps-gitops/`.
  - Acquérir le dossier complet `v1.37.0-standalone-strict/` de `yannh/kubernetes-json-schema` au commit `e62c03bd5a52fd34ff6ac28d083e2a300e0ae7c1` (consigner la méthode d'acquisition de ce seul dossier, sa taille et le SHA-256 de l'archive prête pour `config/downloads.txt`, sans commiter des centaines de JSON dans Git).
  - Pour les 3 CRD (`application-crd.yaml` et `applicationset-crd.yaml` Argo CD `v2.12.3`, `gateway.networking.k8s.io_httproutes.yaml` Gateway API `v1.4.0`), extraire leur JSON Schema avec un programme jetable en Go (zéro `.py` suivi) et vérifier les SHA-256 dérivés + la validation hors ligne `Kubeconform 0.6.7 -strict -summary` (`arm64` + `amd64` annoté « émulé Rosetta »).
- **4 règles YAML `Opengrep` JS/TS (`31.4`)** : versionner dans `code/images/quality/rules/opengrep-js-ts.yaml` les 4 règles (`mode: taint`, `taint_interfile: true` : `mca-js-sql`, `mca-js-command`, `mca-js-path`, `mca-js-dom-xss` — sans règle `eval`, portée par `Biome noGlobalEval`) et leurs témoins `ruleid:`/`ok:` associés ; valider par `opengrep test --enable-interfile` hors ligne dans Apple `container` et confirmer 0 doublon et 0 faux positif avec `Biome` (`correctness` + `noGlobalEval`) sur `code/internal/cistep/testdata/quality-corpus/` et `code/demo-app/`.
- Consigner toutes les preuves, le tableau d'acquisition complet prêt pour `config/downloads.txt` (L3b) et la table règle → catégorie prête pour L4a dans `/Users/fire/code/projects/me/MCA/.local/state/mca411-l0-complement-notes.txt`. Nettoyer `/tmp/mca411-l0-cache` en fin de lot.
- Synchronise avec `git fetch origin && git rebase origin/main` avant le contrôle final `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C code run ./cmd/mca-tools check-project-rules --root "$PWD"`, pousse aussitôt sur `origin` avec `git push origin HEAD:main`, vérifie `git log origin/main..HEAD` vide, retire ton worktree depuis `/Users/fire/code/projects/me/MCA` (`git worktree remove /tmp/mca-agent-411-l0`) et exécute `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.
- En cas d'arrêt avant validation (AGENTS.md §1), conserve le chantier dans `/tmp/mca-agent-411-l0` et indique son chemin et son état exact au compte rendu.
- Interdits propres au lot : aucune modification du code Go de production ni des manifestes GitOps, aucune installation Homebrew, aucune action sur `mca-cluster`, jamais `container system stop`/`restart`, aucun secret lu, zéro `.py`/`.sh`/`.rb` suivi.
- Le fil `comments.md` s'écrit une seule fois, à la fin du lot ou à tout arrêt : titre `## <date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, exécution)`, un paragraphe par ligne, commande → résultat.

Vérifiable à la fin : `code/images/quality/rules/opengrep-js-ts.yaml` + témoins `ruleid:`/`ok:` commités et poussés sur `main`, `check-project-rules` conforme, `.local/state/mca411-l0-complement-notes.txt` complet (`cosign verify-blob` vert sur les 2 binaires `Opengrep`, archive source `v2.1.0.tar.gz`, Alpine maintenue, `kustomize v5.4.2`, catalogue `v1.37.0-standalone-strict` + 3 CRD, résultat `opengrep test --enable-interfile`, table règle → catégorie, verdict GO/NO-GO).

Puis arrête-toi et rends un compte rendu en français : commits, preuves vérifiées, verdict GO/NO-GO, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `git -C "$SESSION_DIR" show --stat HEAD` ne touche que `code/images/quality/` et le `comments.md` de MCA-411 ; `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-tools check-project-rules --root "$SESSION_DIR"` → `CONFORMES`.
2. Relire `/Users/fire/code/projects/me/MCA/.local/state/mca411-l0-complement-notes.txt` : `cosign verify-blob` vert sur `opengrep_linux_aarch64` et `opengrep_linux_x86`, archive source `v2.1.0.tar.gz`, digests Alpine maintenue (`18.1`), `kustomize v5.4.2` (`20.1`), catalogue `v1.37.0-standalone-strict` + 3 CRD (`21.1`), `opengrep test --enable-interfile` vert sur les 4 règles JS/TS sans `eval`, 0 faux blocage sur `demo-app`.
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

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `plan.md` (§2.7 A1, §3 L1a) de MCA-411.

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

### Lot L1b — `mca-build` parallélisé et atomique, dédoublonnage `mca-worker-ui` (`3.4`) et empreinte (`C2`, `C3`, `C5`)

**Prérequis vérifiés par le superviseur** :
- Lot L1a validé (`GO`).
- `container system status` → service Apple `container` en marche.

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L1b : parallélisation atomique de `mca-build`, dédoublonnage `mca-worker-ui` (3.4) et nettoyage d'empreinte (C2, C3, C5). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l1b, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l1b origin/main`. Tu lis et écris uniquement dans ton worktree et sous /tmp (ainsi que `/Users/fire/code/projects/me/MCA/.local/state/mca411-l1b-notes.txt`), sauf pour la synchronisation Git du dossier principal et la purge de `.local/test-tmp/mca-256-go-build`.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `design.md` (§5.1 décisions 3.4 et 15.2) et `plan.md` (§2.7, §3 L1b) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L1b du plan de MCA-411 (parallélisation `mca-build` avec publication atomique des binaires et de `MANIFEST.sha256` et respect de GOMODCACHE, alignement `playwright-core` sur `mca-worker-ui` avec vérification réelle des 3 navigateurs, désactivation de `woodpecker-agent-0` + diagnostics, désactivation `argocd-dex-server` et `argocd-notifications-controller` dans `RenderArgoCDValues`, et nettoyage `.local/test-tmp/`, sans toucher au fichier PVC `cache-for-building-pvc.yaml` réservé à L7), avec ses tests, et rien d'autre. »

Règles :
- Un sujet vérifié = un commit `MCA-411 : …` de 72 caractères au plus.
- Dans `code/cmd/mca-build` : conserver `-cmds` et `-targets` existants, paralléliser les compilations (worker pool borné), **stager tous les binaires compilés puis publier atomiquement les binaires et `MANIFEST.sha256` trié uniquement si toutes les cibles demandées réussissent** (un échec partiel doit laisser un kit valide antérieur intact — écrire un test unitaire qui vérifie ce cas !), préserver les cibles non reconstruites, et respecter `GOMODCACHE`/`GOPATH` déjà présents dans l'environnement (repli `.local/go-cache`).
- Dans `code/cmd/mca-worker-ui/Dockerfile`, `code/images/mcp/` et `code/images/mca-browser-check.js` (décision `3.4`) : aligner `playwright-core` entre `@playwright/test` et `@playwright/mcp` (`overrides` npm si nécessaire) pour supprimer uniquement le second Chromium dupliqué ; étendre `mca-browser-check.js` pour lancer réellement Chromium (révision Test ET MCP), Firefox et WebKit ; construire et vérifier l'image dans Apple `container` (jamais `container system stop`/`restart`). En cas d'incompatibilité prouvée de `@playwright/mcp` `0.0.83`, conserver les 3 navigateurs officiels intacts et documenter le dédoublonnage comme non acquis dans `/Users/fire/code/projects/me/MCA/.local/state/mca411-l1b-notes.txt`.
- Désactiver `agent.enabled: false` dans `code/gitops/infra-gitops/woodpecker/helm-values/woodpecker-values.yaml` (conserver `woodpecker-mca-agent`), et mettre à jour `code/internal/platform/ops/platform.go:32` et `code/internal/tools/diagnostichelper/layers.go:1693`.
- **Ne PAS supprimer `code/gitops/infra-gitops/woodpecker/resources/cache-for-building-pvc.yaml` dans ce lot** (son retrait est réservé au lot L7 juste après contrôle préalable `Pending`/0 pod consommateur sur `mca-cluster`, afin qu'aucune synchro L2b ne l'élague prématurément).
- Désactiver `dex.enabled: false` et `notifications.enabled: false` dans `RenderArgoCDValues()` (`code/internal/platform/day0/render.go`).
- Supprimer le résidu local `/Users/fire/code/projects/me/MCA/.local/test-tmp/mca-256-go-build` et ajouter une purge des dossiers temporaires obsolètes.
- Interdits propres au lot : aucune action sur `mca-cluster`, aucun retrait SonarQube ni PVC, ne pas lancer `mca-check --all`.
- Synchronise avec `git fetch origin && git rebase origin/main` avant les contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l1b-state.json`) : `go -C code test -race -count=1 ./cmd/mca-build ./internal/platform/day0 ./internal/platform/ops ./internal/tools/diagnostichelper`, `go -C code run ./cmd/mca-build && go -C code run ./cmd/mca-build -verify`, `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules`.
- Consigner mesures et preuves navigateur dans `/Users/fire/code/projects/me/MCA/.local/state/mca411-l1b-notes.txt`, écrire l'entrée finale dans `comments.md`, pousser avec `git push origin HEAD:main`, vérifier `git log origin/main..HEAD` vide, retirer `/tmp/mca-agent-411-l1b` et faire `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.

Vérifiable à la fin : commits poussés sur `main`, tests ciblés (dont échec partiel atomique `mca-build`) + `mca-build` 3 cibles + `-verify` verts, preuve exécution 3 navigateurs (ou repli documenté) dans `.local/state/mca411-l1b-notes.txt`.

Puis arrête-toi et rends un compte rendu en français : commits, mesures, résultat `3.4`, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" test -race -count=1 ./cmd/mca-build ./internal/platform/day0 ./internal/tools/diagnostichelper` → `PASS`.
2. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-build && GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-build -verify` → `EXIT=0`, 3 architectures présentes dont `linux-amd64`.
3. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules` → `EXIT=0`.
4. Relire `.local/state/mca411-l1b-notes.txt` (preuve Chromium/Firefox/WebKit ; `cache-for-building-pvc.yaml` bien conservé jusqu'à L7).

---

### Lot L2a — Code et tests Go (sans cluster) : correctif R15 + `4.2`, cycle court PR `infra-gitops` (`35.1`), `offline-images --only`, `day0 --verify` et `test-pr --watch`

**Prérequis vérifiés par le superviseur** :
- Lot L1b validé (`GO`).
- `git -C /Users/fire/code/projects/me/MCA status --short` → vide.

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L2a : implémentation et tests Go (sans toucher au cluster) du correctif R15 + remise à zéro parallélisée en Go avec `fstrim` (4.2), du cycle court multi-rôles `day0 --reload <role>` via vraie PR `infra-gitops` + `infra-check` + fusion API (35.1), de `offline-images --only` incrémental, de `day0 --verify` parallélisé et de `projects test-pr --watch`. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l2a, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l2a origin/main`. Tu lis et écris uniquement dans ton worktree et sous /tmp, sauf pour la synchronisation Git du dossier principal.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `design.md` (§5.1 décisions 4.2 et 35.1) et `plan.md` (§2.7, §3 L2a) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L2a du plan de MCA-411 (code et tests Go sans action cluster : correctif R15 avec inventaire complet paginé avant suppression + parallélisation Go `reset acceptance`/`RunTrimNodes` avec `MCA_RESET_SEQUENTIAL=1`, cycle court `day0 --reload <role>` par vraie PR `infra-gitops` + `infra-check` + fusion API selon 35.1 et helper PR/réversion réutilisable, `offline-images --only` incrémental + non-injection des bases de build, parallélisation des 3 sondes `day0 --verify` + horodatage `MCA_JALONS=1` + `storeMatchesArchive`, `projects test-pr --watch` distinguant `merged`/`promoted`/`superseded`/`rolled-back`, alignement `commands.toml`, `all-commands.md` et `controller-short-cycle.md`), et rien d'autre. »

Règles :
- Un sujet vérifié = un commit `MCA-411 : …` de 72 caractères au plus.
- Écrire d'abord les tests Go unitaires couvrant :
  1. **R15 + `4.2`** : `recetteDir` aligné sur `projects.DefaultConfig().RecetteDir` / `ClosedRepos`, messages `reset acceptance` corrigés, ordre `preuvesSupprimer`/`comptesDeTestSupprimer` avant `recetteVerifierVierge`, **inventaire complet de toutes les pages avant toute suppression puis relecture finale** (test 51+ objets avec 1re page protégée et 1re page partiellement/entièrement supprimée prouvant zéro élément résiduel, protection `ci-admin/mca` et tiers, propagation erreurs HTTP/JSON/DELETE), trim unique par nœud via `reset acceptance` et `stop-and-reset`, et mode `MCA_RESET_SEQUENTIAL=1` ;
  2. **Cycle court `day0 --reload <role>` (`35.1`)** : création de branche + PR sur `ci-admin/infra-gitops` ne touchant que `values-published.yaml`, attente du statut vert d'`infra-check`, fusion API Forgejo (jamais `--reinstall-infra-repo` ni `kubectl patch`), rôles `controller`, `ci-tools`, `repair-node`, `ui-runner`, `renovate`, `restore` (aucun rôle `quality-tools`), plus helper Go réutilisable de PR / PR de réversion `infra-gitops` ;
  3. **`offline-images --only <role>`** : `SHA256SUMS` incrémental atomique + verrou anti-concurrence (`--only` suivi de `--check` complet, cohérence de `images.txt`/`versions.lock`/`offline-resources.tar.gz`/archives obsolètes), plus aucun arrêt du builder sur `--only`, non-injection des bases de build dans K3s (`C4`) ;
  4. **`day0 --verify`** : 3 sondes K8s en parallèle (ordre déterministe, codes `0`/`1`/`3` R13), horodatage `MCA_JALONS=1`, `storeMatchesArchive` sur manifeste de la bonne plateforme (aucune option `--quick`) ;
  5. **`projects test-pr --watch`** : suivi multi-SHA/pipeline, `merged` affiché comme « fusionnée, promotion en cours » (non terminal), distinction explicite texte et JSON entre `promoted` (digest exact confirmé par `finishPromotion`), `superseded` (`Promotion.State == covered`), `rolled-back`, `escalated`, `closed` et `timeout` — tester les deux séquences : fusion suivie d'un rollback, et deux PR successives avant la fin de la promotion.
- Mettre à jour `code/internal/console/commands.toml`, `docs/manuals/commands/all-commands.md` et `docs/manuals/administrator/controller-short-cycle.md` dans le même commit que les options CLI (en anglais US standard).
- Interdits propres au lot : aucune action sur `mca-cluster`, jamais `container system stop`/`restart`, aucun secret lu, ne pas lancer `mca-check --all`.
- Synchronise avec `git fetch origin && git rebase origin/main` avant les contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l2a-state.json`) : `go -C code test -race -count=1 ./internal/platform/... ./internal/console`, `go -C code run ./cmd/mca-console --verify --root "$PWD"`, `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules`.
- Écrire l'entrée finale dans `comments.md`, pousser avec `git push origin HEAD:main`, vérifier `git log origin/main..HEAD` vide, retirer `/tmp/mca-agent-411-l2a` et faire `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.

Vérifiable à la fin : commits poussés sur `main`, tests ciblés et `mca-console --verify` verts.

Puis arrête-toi et rends un compte rendu en français : commits, cas couverts, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" test -race -count=1 ./internal/platform/... ./internal/console` → `PASS`.
2. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-console --verify --root "$SESSION_DIR"` → `EXIT=0`.
3. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules` → `EXIT=0`.

---

### Lot L2b — Mesures réelles et preuve cycle court sur `MacStudio2` (session dédiée)

**Prérequis vérifiés par le superviseur** :
- Lot L2a validé (`GO`).
- Session dédiée ouverte par l'utilisateur (banc réel `MacStudio2` / `mca-cluster`).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L2b : mesures réelles avant bascule, mesure `4.2` (R15 séquentiel vs parallèle) et preuve réelle du cycle court par PR `infra-gitops` (35.1) sur `MacStudio2`. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l2b, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l2b origin/main`.
Recette stricte de pilotage du banc depuis le worktree (jamais `--adopt-platform`) :
- Compiler les binaires candidats dans le worktree avec `GOCACHE=/tmp/mca411-l2b-gocache GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPATH=/Users/fire/code/projects/me/MCA/.local/go-path GOPROXY=off go -C /tmp/mca-agent-411-l2b/code run ./cmd/mca-build -targets darwin/arm64,linux/arm64`.
- Exporter pour les commandes banc réel : `MCA_PLATFORM_DIR=/Users/fire/code/projects/me/MCA` et `GOCACHE=/tmp/mca411-l2b-gocache`, laisser `MCA_DAY0_SCRIPT` et `MCA_STATE_FILE` non définis (`unset MCA_DAY0_SCRIPT MCA_STATE_FILE` : ne jamais pointer `MCA_DAY0_SCRIPT` vers `mca-platform` car `reset acceptance` appellerait le script sans sous-commande `day0`), et invoquer directement `/tmp/mca-agent-411-l2b/.local/bin/mca/darwin-arm64/mca-platform ...`.
- Banc autorisé (`config/mca.env`) : machine `MacStudio2`, cluster `kiac` `mca-cluster`, contexte `mca-cluster-context` (`kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache`), hôtes `*.mca.local`.

À lire d'abord, en entier : AGENTS.md (§2 inclus) ; PROJECT_RULES.md §4 ; `.claude/skills/cluster-health/SKILL.md` ; `plan.md` (§1, §2.7, §3 L2b) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L2b du plan de MCA-411 (mesures réelles sur `mca-cluster` : PR nominale avant bascule avec `--watch`, cycle court manuel puis `day0 --reload controller` via PR `infra-gitops` selon 35.1, `reset acceptance` séquentiel puis parallèle selon 4.2, `day0 --verify` parallélisé, ainsi que les écritures nécessaires dans `.local/offline-images/`, `.local/bin/mca/` et `.local/state/` de `/Users/fire/code/projects/me/MCA`), et rien d'autre. »

Règles :
- Appliquer d'abord `cluster-health` et noter l'état initial du cluster (ex. `Pause` ou `Production`) pour le rétablir à la fin. Consigner dans `/Users/fire/code/projects/me/MCA/.local/state/mca411-l2b-notes.txt` les chemins effectifs des trois sources (racine propriétaire, binaires candidats + empreintes, contrat/valeurs), la machine (`scutil --get LocalHostName`), le cluster et le commit exact.
- Exécuter dans cet ordre exact :
  1. Mesurer la référence avant bascule manquante : `projects test-pr demo-app --yes --watch` sur la chaîne Sonar existante ;
  2. Chronométrer un cycle court manuel de référence (avant `--reload`), puis exécuter et mesurer `day0 --reload controller` (vérifier PR créée sur `infra-gitops` ne modifiant que `values-published.yaml`, `infra-check` vert, fusion API, pod `controller` `Ready` sur la nouvelle référence, `day0 --verify` = 0, et intactitude du PVC `woodpecker/maven-cache`) ;
  3. Mesurer `MCA_JALONS=1 MCA_RESET_SEQUENTIAL=1 CONFIRM_RECETTE=1 mca-platform reset acceptance` (référence séquentielle R15 propre), recréer un état de recette comparable, puis mesurer `MCA_JALONS=1 CONFIRM_RECETTE=1 mca-platform reset acceptance` (parallèle `4.2`, vérifier une seule passe de trim par nœud) ;
  4. Mesurer `MCA_JALONS=1 mca-platform day0 --verify`.
- Rétablir l'état trouvé du cluster.
- Interdits propres au lot : jamais `RECREATE_CLUSTER=1`, `--destroy`, `teardown`, `reset platform`, suppression de PVC (y compris `woodpecker/maven-cache`), modification de `.local/backups/forgejo-dump.zip`, ni `container system stop`/`restart` (MCA-389).
- Synchronise avec `git fetch origin && git rebase origin/main`, écris l'entrée finale dans `comments.md`, vérifie `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C code run ./cmd/mca-tools check-project-rules --root "$PWD"`, pousse sur `origin/main`, vérifie `git log origin/main..HEAD` vide, retire `/tmp/mca-agent-411-l2b` et fais `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.

Vérifiable à la fin : `.local/state/mca411-l2b-notes.txt` complet (PR nominale avant bascule, cycle court manuel vs `--reload` via PR `infra-gitops`, R15 séquentiel vs parallèle horodatés, `day0 --verify`, état initial rétabli), `comments.md` poussé sur `main`.

Puis arrête-toi et rends un compte rendu en français : mesures relevées, état du cluster, écarts éventuels. Ne commence pas le lot suivant.
```

**Vérification du superviseur** :
1. Relire `/Users/fire/code/projects/me/MCA/.local/state/mca411-l2b-notes.txt` : vérifier les 4 mesures réelles datées (machine, cluster, commit, digests binaires), la PR `infra-gitops` fusionnée après `infra-check`, `day0 --verify` = 0 et l'état initial du cluster rétabli.

---

### Lot L3a — Contrat projet `quality.static_analysis` et migration fail-closed

**Prérequis vérifiés par le superviseur** :
- Lots L0, L1a, L1b, L2a, L2b validés (`GO`).
- Décision **`13.1`** actée : aucune clé d'exception manuelle qualité dans `config/projects.yaml`.

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L3a : contrat projet `quality.static_analysis`, migration transitoire depuis `quality.sonar` et refus fail-closed explicite. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l3a, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l3a origin/main`. Tu lis et écris uniquement dans ton worktree et sous /tmp, sauf pour la synchronisation Git du dossier principal.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `design.md` (§5.1 décision 13.1) et `plan.md` (§2.1, §3 L3a) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L3a du plan de MCA-411 (contrat `quality.static_analysis`, compatibilité transitoire `quality.sonar`, rejet explicite des doubles déclarations et blocs invalides en validation et refus fail-closed `unavailable` dans `candidatePolicy`/génération pipeline côté contrôleur, préservation de l'historique `state.json` dont `"unknown"`), avec ses tests, et rien d'autre. »

Règles :
- Un sujet vérifié = un commit `MCA-411 : …` de 72 caractères au plus.
- Écrire d'abord les tests Go pour toute la table de `plan.md` §2.1 : bloc `quality` absent/null (JS/TS désactivé), `quality.sonar` objet valide (absent `enabled`, `true`, `false`, CSV `sources`/`exclusions`), `quality.sonar` booléen nu (refusé), `quality.static_analysis` (listes et CSV normalisés, chemins `..` ou caractères shell interdits refusés), double déclaration `sonar` + `static_analysis` (refusée), bloc invalide en `infra-check`/Day-0 (refusé) et côté contrôleur (refus fail-closed explicite `QualityResult{Raw: "unavailable", Verdict: "unavailable"}` dans `candidatePolicy`/pipeline, jamais désactivation silencieuse), et relecture d'un `state.json` historique (dont `Raw: "unknown"` relu comme équivalent à `"unavailable"` et dette existante).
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

### Lot L3b — Kit hors ligne multi-arch (`arm64` + `amd64`), source unique `qualitypolicy`, image CI unifiée `local/mca-ci-tools` (`18.1`, `19.1`) et embarquement workers IA

**Prérequis vérifiés par le superviseur** :
- Lots L0 (`GO` confirmé) et L3a (`GO`) validés.
- `container system status` → service Apple `container` en marche.

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L3b : kit hors ligne multi-architectures (`linux/arm64` + `linux/amd64` + `.ref` séparés), source unique `code/internal/qualitypolicy/` (`//go:embed` + `ExpectedDigest()`), enrichissement de l'unique image CI `local/mca-ci-tools` sur Alpine épinglée (18.1, 19.1, 20.1, 21.1, 22.1) et embarquement du sous-ensemble code dans les deux workers IA. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l3b, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l3b origin/main`. Tu lis et écris uniquement dans ton worktree et sous /tmp (ainsi que `/Users/fire/code/projects/me/MCA/.local/state/mca411-l3b-notes.txt`), sauf pour la synchronisation Git du dossier principal.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `/Users/fire/code/projects/me/MCA/.local/state/mca411-l0-notes.txt` et `/Users/fire/code/projects/me/MCA/.local/state/mca411-l0-complement-notes.txt` ; `plan.md` (§2.2, §3 L3b) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L3b du plan de MCA-411 (déclaration SHA-256 dans `config/downloads.txt` et mise en scène depuis `.local/downloads/` par `mca-build` sans `ADD --checksum`, création de la source unique `code/internal/qualitypolicy/` avec `ExpectedDigest()`, petit extracteur Go CRD YAML→JSON, enrichissement de l'image CI unifiée `local/mca-ci-tools` sur Alpine maintenue épinglée 18.1/19.1 avec Biome 2.6.10, Opengrep 2.1.0, Trivy 0.77.0 + trivy-checks 2.3.1, Kubeconform 0.6.7 + catalogue `v1.37.0-standalone-strict` + 3 CRD 21.1 et `kustomize v5.4.2` 20.1 + notices et référence source `Opengrep`, intégration du sous-ensemble code dans `local/mca-worker-repair` ET `local/mca-worker-ui`, levée du codage en dur `arm64` avec kits et fichiers `<rôle>-image.ref` séparés par architecture), avec ses tests, et rien d'autre. »

Règles :
- Un sujet vérifié = un commit `MCA-411 : …` de 72 caractères au plus.
- **Acquisition et mise en scène** : déclarer tous les binaires tiers (`biome-linux-{arm64,x64}-musl`, `opengrep_linux_{aarch64,x86}`, `trivy`, `kubeconform`, `kustomize v5.4.2`), le bundle `trivy-checks 2.3.1`, l'archive du catalogue `v1.37.0-standalone-strict`, les 3 CRD YAML officiels et l'archive source `Opengrep v2.1.0` dans `config/downloads.txt` (SHA-256 issus de L0) ; les mettre en scène depuis `<MCA_PLATFORM_DIR>/.local/downloads/` (ou `<racine>/.local/downloads/`) dans le contexte de build de `mca-build` (zéro réseau au build, zéro `ADD --checksum`, zéro catalogue K8s massif dans Git).
- **Source unique `code/internal/qualitypolicy/`** : placer `policy-manifest.json`, `biome.json` et `opengrep-js-ts.yaml` dans `code/internal/qualitypolicy/assets/` avec `//go:embed` et `ExpectedDigest()` (SHA-256 déterministe sur `(nom\nsha256\n)` triés) ; `mca-build` copie ces fichiers et écrit `/etc/mca-quality/policy.digest` depuis cette fonction dans `local/mca-ci-tools`, `local/mca-worker-repair` ET `local/mca-worker-ui` (même sous-ensemble code exact dans les 3 images ; `Trivy`, `Kubeconform` et `kustomize` uniquement dans `local/mca-ci-tools`).
- **Multi-arch sans écrasement** : lever le codage en dur `linux/arm64` dans `code/cmd/mca-build/images.go` (`-image-arch`), `code/internal/platform/day0/verify_images.go` et `render.go:195`, et isoler par architecture les kits hors ligne ET les fichiers `<rôle>-image.ref` (test prouvant que des builds `arm64` puis `amd64` ne s'écrasent pas `renovate-image.ref`).
- Écrire d'abord les tests Go : sélection d'architecture, isolation `.ref` multi-arch, extracteur Go CRD YAML→JSON, `qualitypolicy.ExpectedDigest()`, refus d'archive altérée ou de mauvaise architecture, `RequireLocalImages`.
- Vérifier dans Apple `container` (jamais `container system stop`/`restart`) l'import et l'exécution hors ligne (cache vide, `--network none --no-dns`) de `local/mca-ci-tools`, `local/mca-worker-repair` et `local/mca-worker-ui` sur `linux/arm64` ET `linux/amd64` (annoté « émulé Rosetta »), en relevant le pic RAM d'`Opengrep --enable-interfile` dans les images workers (`2 Gi` / `3 Gi`) ; consigner dans `/Users/fire/code/projects/me/MCA/.local/state/mca411-l3b-notes.txt`.
- Interdits propres au lot : aucune action sur `mca-cluster`, ne pas supprimer SonarQube, aucune archive `.tar` ni secret dans Git, zéro `.py`/`.sh`/`.rb` suivi, ne pas lancer `mca-check --all`.
- Synchronise avec `git fetch origin && git rebase origin/main` avant les contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l3b-state.json`) : `go -C code test -race -count=1 ./internal/qualitypolicy ./internal/core ./internal/platform/oci ./internal/platform/ops ./internal/platform/day0 ./cmd/mca-build` et `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules`.
- Écrire l'entrée finale dans `comments.md`, pousser avec `git push origin HEAD:main`, vérifier `git log origin/main..HEAD` vide, retirer `/tmp/mca-agent-411-l3b` et faire `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.

Vérifiable à la fin : commits poussés sur `main`, tests ciblés verts, preuves hors ligne `arm64` + `amd64` (dont pic RAM workers) des 3 images dans `.local/state/mca411-l3b-notes.txt`.

Puis arrête-toi et rends un compte rendu en français : commits, preuves multi-arch et RAM, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" test -race -count=1 ./internal/qualitypolicy ./internal/core ./internal/platform/oci ./internal/platform/ops ./internal/platform/day0 ./cmd/mca-build` → `PASS`.
2. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules` → `EXIT=0`.
3. Vérifier dans `git -C "$SESSION_DIR" show --stat HEAD` l'absence de `.tar`, de catalogue K8s massif ou de secret, et dans `.local/state/mca411-l3b-notes.txt` les preuves hors ligne `arm64` + `amd64` et mesures RAM des 3 images.

---

### Lot L4a — Porte qualité CI standard (`10.1`, `11.1`, `13.1`, `30.1`, `31.4`), table de verdicts unique, pipeline monotone et contrat contrôleur

**Prérequis vérifiés par le superviseur** :
- Lot L3b validé (`GO`).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L4a : porte qualité CI standard (10.1), table de verdicts unique, escalade failles graves (11.1, 13.1, 30.1, 31.4), garde monotone du pipeline actif, intégrité anti-contournement humain + IA et contrat contrôleur. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l4a, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l4a origin/main`. Tu lis et écris uniquement dans ton worktree et sous /tmp, sauf pour la synchronisation Git du dossier principal.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `docs/architecture/controller.md` ; `/Users/fire/code/projects/me/MCA/.local/state/mca411-l0-complement-notes.txt` (table règle → catégorie) ; `design.md` (§5.1 décisions 11.1, 13.1, 30.1, 31.4) et `plan.md` (§2.3, §3 L4a) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L4a du plan de MCA-411 (route unique `POST /api/candidate/quality-gate`, étape unique `quality-gate` sur `LocalImage("ci_tools")` avant `install`/`regression` remplaçant `sonar-scan`/`sonar-main` sur les contrats migrés ou normalisés, instantané lecture seule `git archive` du SHA candidat, `Biome` bugs + `noGlobalEval` `security_critical` 31.4 + 5 règles security sûres informatives + `Opengrep --strict --disable-nosem --jobs 1 --enable-interfile --dataflow-traces --json` sur les 4 règles JS/TS sans `eval`, comparaison chemins attendus vs analysés, garde monotone de `t.Pipeline`, anti-contournement humain + IA, table de verdicts et codes HTTP exacte de `plan.md` §2.3, `qualitypolicy.ExpectedDigest()`, dette conservatrice par égalité `(ScopeDigest, PolicyDigest)` et mise à jour de `docs/architecture/controller.md`), avec ses tests, et rien d'autre. »

Règles :
- Un sujet vérifié = un commit `MCA-411 : …` de 72 caractères au plus.
- Appliquer exactement la table de verdicts et codes HTTP de `plan.md` §2.3 (aucune route doublon : conserver `POST /api/candidate/quality-gate` ; utiliser `qualitypolicy.ExpectedDigest()` côté contrôleur ; ne pas créer de champ `Status` doublon sur `QualityResult` ; ajouter `PipelineNumber`, `PolicyDigest`, `ScopeDigest`, `ExpectedFiles`, `AnalyzedFiles`, `HasCriticalSecurity` sur `QualityResult` et `Category` + `Engine` sur `QualityIssue`).
- Écrire d'abord les tests Go couvrant tous les cas de `plan.md` §2.3 et §3 L4a : modes `strict` et `security-first` (uniquement acteur déclaré retirant ≥ 1 faille OSV de `main`), `bug` seul vs `security_critical` (`Biome noGlobalEval` et `Opengrep`) vs `info` vs mixte, regroupement si 2 sources atteignent le même puits en inter-fichiers, `decideQuality` / `repairFailed` / `no_patch` / plafond / relance, `unavailable` (`strict` → reprise technique puis `escalated` ; `security-first` → reprise technique puis `unanalyzed` sans effacer de dette), contrat invalide fail-closed, lien symbolique sortant refusé, directives de suppression (`// NOSONAR`, `biome-ignore`, `nosemgrep`, `nosem`, `trivy:ignore`) en commentaire (humain ET IA → `integrity_violation` HTTP `409`, jamais tolérée) vs chaîne littérale innocente (`pass`), **admission du pipeline `N+1` puis requêtes tardives de `N` sur `candidatePolicy`, `previewRequest` et `quality-gate` prouvant que `t.Pipeline`, le digest et le verdict restent ceux de `N+1` même après relecture `state.json`**, `policy_digest` inattendu, solde de dette refusé sur `disabled`/`unavailable`/périmètre ou politique différent, et maintien du blocage sur tests unitaires rouges même après tolérance qualité.
- Mettre à jour `docs/architecture/controller.md` dans le même commit.
- Interdits propres au lot : ne pas toucher au cluster, ne pas retirer SonarQube ni `coverage-main`, ne pas lancer `mca-check --all`.
- Synchronise avec `git fetch origin && git rebase origin/main` avant les contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l4a-state.json`) : `go -C code test -race -count=1 ./internal/qualitypolicy ./internal/core ./internal/store ./internal/cistep ./internal/controller` et `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc`.
- Écrire l'entrée finale dans `comments.md`, pousser avec `git push origin HEAD:main`, vérifier `git log origin/main..HEAD` vide, retirer `/tmp/mca-agent-411-l4a` et faire `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.

Vérifiable à la fin : commits poussés sur `main`, tests ciblés et `controller-doc` verts.

Puis arrête-toi et rends un compte rendu en français : commits, cas couverts, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" test -race -count=1 ./internal/qualitypolicy ./internal/core ./internal/store ./internal/cistep ./internal/controller` → `PASS`.
2. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc` → `EXIT=0`.

---

### Lot L4b — Rejeu local exact dans les deux workers IA et scénarios `projects test-pr --scenario` (`36.1`)

**Prérequis vérifiés par le superviseur** :
- Lot L4a validé (`GO`).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L4b : rejeu qualité local exact dans les deux workers IA (`repair_node` et `ui_runner`), verrouillage du test `validateTitle('NaN')` dans `demo-app`, et ajout des scénarios `projects test-pr --scenario` (décision 36.1). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l4b, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l4b origin/main`. Tu lis et écris uniquement dans ton worktree et sous /tmp, sauf pour la synchronisation Git du dossier principal.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `design.md` (§5.1 décision 36.1) et `plan.md` (§2.4, §3 L4b) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L4b du plan de MCA-411 (transmission du contrat qualité dans `JobSpec`, mise à jour `BuildRepairPrompt` avec `mca-ci-step quality-check --local`, rejeu qualité local exact `Biome` + `Opengrep --enable-interfile` à l'étape 9 de `RunRepair` sur l'instantané exact du diff proposé pour `repair_node` et `ui_runner`, couverture de l'OOM scanner ET de la perte/OOM du worker entier, ajout du test `validateTitle('NaN')` dans `code/demo-app/test.js`, et ajout de `--scenario regression|bug-nan|integrity|security-critical` sur `mca-platform projects test-pr` selon 36.1 avec alignement `commands.toml` et `all-commands.md`), avec ses tests, et rien d'autre. »

Règles :
- Un sujet vérifié = un commit `MCA-411 : …` de 72 caractères au plus.
- À l'étape 9 de `RunRepair`, préparer l'instantané exact de l'arbre proposé (modifications, ajouts et suppressions correspondant exactement à ce qu'émettra `CollectRepairDiff` à l'étape 10 — jamais le seul `HEAD`) avant d'exécuter `mca-ci-step quality-check --local` (`Biome` + `Opengrep --enable-interfile`, sans repli intra-fichier).
- Écrire d'abord les tests Go simulés dans `code/internal/worker/worker_test.go`, `code/internal/controller/` et `code/internal/platform/projects/` couvrant : réparation propre, défaut persistant (`no_patch`, dont `noGlobalEval` et faille `Opengrep`), violation d'intégrité (`no_patch`), moteur indisponible/timeout/OOM (`RepairReport{Status: "infra"}`), **perte/OOM du worker entier avant envoi de rapport** (`reconcile.go:893` / `workers.go:1038` : aucun patch accepté, 1 reprise technique sans consommer de tentative IA, épuisement → verdict prévu), fichiers ajoutés et supprimés bien pris en compte, les deux rôles `repair_node` et `ui_runner`, et les 4 scénarios de `projects test-pr --scenario` (`regression`, `bug-nan`, `integrity`, `security-critical`, plus rejet d'un scénario inconnu).
- Ajouter dans `code/demo-app/test.js` l'assertion `assert.deepEqual(validateTitle('NaN'), { ok: true, title: 'NaN' })`.
- Mettre à jour `code/internal/console/commands.toml` et `docs/manuals/commands/all-commands.md` pour `--scenario` dans le même commit.
- Interdits propres au lot : ne pas toucher au cluster, ne pas ajouter de panne artificielle `fault quality` (`36.1`), ne pas retirer SonarQube, ne pas lancer `mca-check --all`.
- Synchronise avec `git fetch origin && git rebase origin/main` avant les contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l4b-state.json`) : `go -C code test -race -count=1 ./internal/worker ./internal/controller ./internal/platform/projects ./internal/console`, `go -C code run ./cmd/mca-console --verify --root "$PWD"`, `node --test code/demo-app/test.js` (si `node` disponible, sinon via Apple `container`), et `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules`.
- Écrire l'entrée finale dans `comments.md`, pousser avec `git push origin HEAD:main`, vérifier `git log origin/main..HEAD` vide, retirer `/tmp/mca-agent-411-l4b` et faire `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.

Vérifiable à la fin : commits poussés sur `main`, tests worker/controller/projects/console, `mca-console --verify` et `demo-app/test.js` verts.

Puis arrête-toi et rends un compte rendu en français : commits, cas couverts, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" test -race -count=1 ./internal/worker ./internal/controller ./internal/platform/projects ./internal/console` → `PASS`.
2. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-console --verify --root "$SESSION_DIR"` → `EXIT=0`.
3. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules` → `EXIT=0`.

---

### Lot L5 — Couverture LCOV native en Go (`2.1`)

**Prérequis vérifiés par le superviseur** :
- Lot L4b validé (`GO`).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L5 : lecteur LCOV pur Go (2.1), frontière producteur sans jeton / collecte authentifiée, atomicité `/var/mca-state/coverage-main/<project>.json`, restitution Forgejo + endpoint fichier/ligne et retrait `coverage-main`. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l5, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l5 origin/main`. Tu lis et écris uniquement dans ton worktree et sous /tmp, sauf pour la synchronisation Git du dossier principal.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `code/demo-app/package.json` ; `plan.md` (§2.5, §3 L5) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L5 du plan de MCA-411 (parseur LCOV pur Go dans `mca-ci-step`, découplage total du SAST, producteur sans jeton dans `regression` + envoi par l'étape de collecte avec `MCA_TOKEN` sur `POST /api/candidate/coverage`, suppression de la double exécution `demo-app`, distinction « non mesurée » vs `0,0 %`, déclencheur initial idempotent `(repo_id, baseline_sha)`, promotion fast-forward, écriture atomique `/var/mca-state/coverage-main/<project>.json` faisant foi hors `purgeEvidence`, commentaire PR Forgejo + `GET /api/projects/<name>/coverage`, retrait `coverage-main` et mise à jour de `controller.md` et `business-rules.md`), avec ses tests, et rien d'autre. »

Règles :
- Un sujet vérifié = un commit `MCA-411 : …` de 72 caractères au plus.
- Zéro outil externe (`octocov` écarté) ; 100 % Go dans `code/internal/cistep/`.
- **Frontière de sécurité stricte** : l'étape `regression` ne reçoit jamais `MCA_TOKEN` ; elle produit `.mca/lcov.info` et préserve strictement le code retour de `build.test` (y compris en panne du producteur LCOV sur la commande réelle de `demo-app`) ; l'étape de collecte existante (`publish-evidence` / `candidate-result`) parse `.mca/lcov.info` et envoie le rapport déclaratif à `POST /api/candidate/coverage` avec la clé `(repo, sha, pipeline)`.
- **Atomicité** : écrire d'abord atomiquement (`tmp` + `fsync` + `rename`) `/var/mca-state/coverage-main/<project>.json` (incluant `repo_id`, `sha`, `measured`, totaux et détail fichier/ligne), puis synchroniser `state.json` ; à la reprise après coupure entre les deux écritures, `coverage-main/<project>.json` fait foi. Si le dépôt est recréé sous le même nom (nouveau `repo_id`), la première PR annonce une référence à mesurer plutôt que l'ancien dépôt.
- Écrire d'abord les tests Go pour : LCOV valide avec `DA`, doublons cumulés, vrai `0 %` (`LF > 0, LH == 0`), absent/vide/corrompu (`non mesurée`), panne du producteur LCOV sur la commande réelle `demo-app` préservant le verdict vert des tests, découplage `quality.static_analysis.enabled: false`, fusion fast-forward au même SHA (et reprise), PR non mesurée préservant la dernière référence `main` avec son SHA, survie à `purgeEvidence`, reprise après coupure entre les deux écritures, dépôt de recette recréé sous le même nom, déclencheur initial idempotent `(repo_id, baseline_sha)`, et `GET /api/projects/<name>/coverage`.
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

### Lot L6 — Contrôles complémentaires CI standard (`12.1`, `14.1`, `20.1`, `21.1`, `34.4`, `37.1`) : `trivy config`, SBOM CycloneDX et `Kubeconform`

**Prérequis vérifiés par le superviseur** :
- Lot L5 validé (`GO`).
- `container system status` → service Apple `container` en marche.

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L6 : intégration hors ligne en CI standard de `trivy config` (`Dockerfile` + manifestes rendus PR GitOps, 14.1, 34.4, 37.1), SBOM CycloneDX informatif (inventaire sources/dépendances sans exclure `package-lock.json`) et `Kubeconform -strict` avec schémas complets `v1.37.0-standalone-strict` + 3 CRD (21.1) sur les rendus Helm et `kustomize v5.4.2` (20.1). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l6, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l6 origin/main`. Tu lis et écris uniquement dans ton worktree et sous /tmp (ainsi que `/Users/fire/code/projects/me/MCA/.local/state/mca411-l6-notes.txt`), sauf pour la synchronisation Git du dossier principal.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `/Users/fire/code/projects/me/MCA/.local/state/mca411-l0-notes.txt` (lignes 685, 695-697) et `/Users/fire/code/projects/me/MCA/.local/state/mca411-l0-complement-notes.txt` ; `design.md` (§5.1 décisions 12.1, 14.1, 20.1, 21.1, 34.4, 37.1) et `plan.md` (§2.6, §3 L6) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L6 du plan de MCA-411 (intégration hors ligne de `trivy config` avec les commandes exactes prouvées en L0 et lecture JSON sur la courte liste critique 14.1 validée sur les vrais rendus Helm/Kustomize/Dockerfile selon 34.4, génération SBOM CycloneDX informatif sans exclure `package-lock.json`, exécution `Dockerfile` + SBOM même quand `quality` JS/TS est absent ou désactivé, et validation `Kubeconform -strict` avec schémas `v1.37.0-standalone-strict` + 3 CRD 21.1 sur les rendus `helm template` et `kustomize v5.4.2` 20.1 des PR GitOps selon 37.1, sans `trivy image` ni `trivy-db`), avec ses tests, et rien d'autre. »

Règles :
- Un sujet vérifié = un commit `MCA-411 : …` de 72 caractères au plus.
- **Commandes exactes prouvées en L0** (zéro `trivy image`, zéro `trivy-db`, zéro accès réseau) :
  - `trivy config` : copier `/etc/mca-quality/trivy-checks/policy/content` et `policy/metadata.json` dans un cache neuf inscriptible par scan, puis `trivy --cache-dir <cache> config --skip-check-update --skip-version-check --disable-telemetry --format json <cible>` (ni `--offline-scan`, ni `--config-check`) ; calculer le verdict bloquant dans `mca-ci-step` en lisant le JSON face à la courte liste critique MCA.
  - SBOM CycloneDX : `trivy --cache-dir <cache_vide> fs --format cyclonedx --offline-scan --skip-db-update --skip-java-db-update --skip-version-check --disable-telemetry --scanners "" <arbre>` — **ne jamais appliquer les exclusions JS/TS (`package-lock.json`) au scan SBOM**.
- **Indépendance vis-à-vis de `quality` JS/TS** : rendre explicite dans le générateur que le contrôle du `Dockerfile` déclaré et le SBOM CycloneDX s'exécutent aussi pour un projet sans bloc `quality` ou avec `quality.static_analysis.enabled: false`.
- **Périmètre GitOps (`37.1`)** : `infra-check` (`helm template` + `kubeconform -strict -summary` + `trivy config`) et `apps-gitops-validate` (`kustomize v5.4.2` + `kubeconform -strict -summary` + `trivy config`) s'appliquent sur les PR GitOps sans modifier les écritures directes du contrôleur sur `apps-gitops/main`.
- Écrire d'abord les tests Go : `Dockerfile` sain vs fautif (sortie 0 de Trivy + constat critique bien bloqué, constat informatif passant), projet sans bloc `quality` et avec `enabled: false` (défaut critique `Dockerfile` bloque bien, SBOM inclut `package-lock.json` et reste non bloquant en erreur), rendu Helm/Kustomize valide vs invalide vs rendu vide vs 3 CRD, zéro accès réseau.
- **Preuve hors ligne sur vrais rendus (`34.4`)** : dans Apple `container` (`arm64` + `amd64` émulé, `--network none --no-dns`), assembler un répertoire temporaire de gouvernance via `RenderGovernanceTree` (produisant `mca/services/files/projects.yaml` et `mca/services/values-published.yaml` avec les valeurs synthétiques d'`infra-check`), rendre par `helm template` et fournir le même YAML à `Kubeconform` et `trivy config`, faire de même sur `code/gitops/apps-gitops/` (`kustomize v5.4.2`) et sur `code/demo-app/Dockerfile` ; consigner les identifiants bloquants validés sans faux blocage dans `/Users/fire/code/projects/me/MCA/.local/state/mca411-l6-notes.txt`.
- Interdits propres au lot : ne pas toucher au cluster, ne pas retirer SonarQube, jamais `container system stop`/`restart`, ne pas lancer `mca-check --all`.
- Synchronise avec `git fetch origin && git rebase origin/main` avant les contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l6-state.json`) : `go -C code test -race -count=1 ./internal/core ./internal/cistep ./internal/controller` et `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc`.
- Écrire l'entrée finale dans `comments.md`, pousser avec `git push origin HEAD:main`, vérifier `git log origin/main..HEAD` vide, retirer `/tmp/mca-agent-411-l6` et faire `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.

Vérifiable à la fin : commits poussés sur `main`, tests ciblés verts, preuves hors ligne sur vrais rendus Helm (`RenderGovernanceTree`), Kustomize et `code/demo-app/Dockerfile` dans `.local/state/mca411-l6-notes.txt`.

Puis arrête-toi et rends un compte rendu en français : commits, preuves et liste critique `trivy config` validée, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE="$SESSION_DIR/state.json" go -C "$SESSION_DIR/code" test -race -count=1 ./internal/core ./internal/cistep ./internal/controller` → `PASS`.
2. `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C "$SESSION_DIR/code" run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc` → `EXIT=0`.
3. Relire `.local/state/mca411-l6-notes.txt` (preuves hors ligne `arm64` + `amd64` sur vrais rendus Helm/Kustomize/`Dockerfile`, zéro `trivy-db`, `package-lock.json` bien présent dans le SBOM).

---

### Lot L7 — Recette réelle de bascule et preuve de retour arrière sur `MacStudio2` (avant retrait Sonar, `35.1`, `36.1`, `15.2`)

**Prérequis vérifiés par le superviseur** :
- Lots L0 à L6 validés (`GO`).
- Session dédiée ouverte par l'utilisateur (banc réel `MacStudio2` / `mca-cluster`).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L7 : recette réelle de bascule (décisions 15.2, 35.1, 36.1) et preuve de retour arrière par PR `infra-gitops` sur `MacStudio2` avant tout retrait de SonarQube. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l7, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l7 origin/main`.
Recette stricte de pilotage du banc depuis le worktree (jamais `--adopt-platform`) :
- Relier le cache Go (`mkdir -p /tmp/mca-agent-411-l7/.local && ln -sfn /Users/fire/code/projects/me/MCA/.local/go-cache /tmp/mca-agent-411-l7/.local/go-cache && ln -sfn /Users/fire/code/projects/me/MCA/.local/go-path /tmp/mca-agent-411-l7/.local/go-path`) et passer `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off` pour toute compilation `mca-build`.
- Compiler (`-targets darwin/arm64,linux/arm64` avec `GOCACHE=/tmp/mca411-l7-gocache`) et invoquer directement `/tmp/mca-agent-411-l7/.local/bin/mca/darwin-arm64/mca-platform` avec `MCA_PLATFORM_DIR=/Users/fire/code/projects/me/MCA`, `GOCACHE=/tmp/mca411-l7-gocache` et `unset MCA_DAY0_SCRIPT MCA_STATE_FILE`.
- Banc autorisé (`config/mca.env`) : machine `MacStudio2`, cluster `kiac` `mca-cluster`, contexte `mca-cluster-context` (`kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache`), hôtes `*.mca.local`, oMLX `http://192.168.64.1:8000/v1`.

À lire d'abord, en entier : AGENTS.md (§2 inclus) ; PROJECT_RULES.md §4 ; `.claude/skills/cluster-health/SKILL.md` ; `design.md` (§5.1 décisions 15.2, 35.1, 36.1) et `plan.md` (§3 L7) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L7 du plan de MCA-411 (reconstruction des binaires et du kit local dans `/Users/fire/code/projects/me/MCA/.local/{bin/mca,offline-images,state}`, contrôle préalable `Pending`/0 pod puis suppression du fichier `cache-for-building-pvc.yaml` selon 15.2, publication par vraie PR `infra-gitops` selon 35.1, exécution des 4 scénarios `projects test-pr --watch --scenario` selon 36.1 et preuve réelle de retour arrière par PR `infra-gitops` AVANT le reset, sans supprimer SonarQube ni aucun autre PVC), et rien d'autre. »

Règles :
- Avant toute action sur le cluster, appliquer `cluster-health` et noter l'état initial pour le rétablir à la fin.
- Interdits absolus : jamais `RECREATE_CLUSTER=1`, `--destroy`, `teardown`, `reset platform`, `kiac delete cluster`, suppression de PVC hors l'unique PVC `woodpecker/maven-cache` après contrôle préalable `Pending`/0 pod consommateur (`15.2`), modification de `.local/backups/forgejo-dump.zip`, ni `container system stop`/`restart` (MCA-389).
- Exécuter les **8 preuves dans l'ordre exact de `plan.md` §3 L7** :
  1. Reconstruire les binaires/images locaux candidats (`mca-build` + `offline-images`) et vérifier `mca-platform offline-images --check` = 0 ;
  2. **Contrôle préalable PVC `woodpecker/maven-cache` (`15.2`)** : vérifier `kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache get pvc -n woodpecker maven-cache` est `Pending` avec 0 pod consommateur ; **ensuite seulement**, supprimer `code/gitops/infra-gitops/woodpecker/resources/cache-for-building-pvc.yaml` (commit `MCA-411 : retirer le PVC inutilisé woodpecker/maven-cache`), déployer la mise à jour via **PR `infra-gitops` + `infra-check` + fusion API (`35.1`)**, constater la disparition de ce seul PVC (tous les autres PVC intacts) et `mca-platform day0 --verify` = 0 ;
  3. **Scénario `regression`** (`projects test-pr demo-app --yes --watch --scenario regression`) → `promoted`, couverture LCOV et SBOM publiés ;
  4. **Scénario `bug-nan` (`36.1`)** (`projects test-pr demo-app --yes --watch --scenario bug-nan`) → blocage `Biome useIsNan`, réparation IA avec rejeu local, `validateTitle('NaN')` préservé, `promoted` même digest ;
  5. **Scénario `integrity` (`36.1`)** (`projects test-pr demo-app --yes --watch --scenario integrity`) → `integrity_violation`, 0 réparation IA, escalade immédiate ;
  6. **Scénario `security-critical` (`36.1`)** (`projects test-pr demo-app --yes --watch --scenario security-critical`) → escalade bloquante simple `11.1`/`13.1`, jamais tolérée ;
  7. **Preuve de retour arrière AVANT reset (`35.1`)** : ouvrir une PR de réversion `infra-gitops` vers la révision précédente (contrôleur + contrat compatibles conjointement, données Sonar intactes), attendre `infra-check`, fusionner, prouver qu'une PR passe sur l'ancienne révision Sonar, puis réappliquer la nouvelle révision par PR `infra-gitops` et vérifier qu'elle repasse ;
  8. **R15** : `CONFIRM_RECETTE=1 mca-platform reset acceptance` + `mca-platform day0 --verify` = 0 (vérifiant trim unique et conservation des preuves hors recette).
- Consigner toutes les preuves (machine `scutil --get LocalHostName`, cluster `mca-cluster`, commit exact, durées, digests promus, chemins effectifs) dans `/Users/fire/code/projects/me/MCA/.local/state/mca411-l7-notes.txt`.
- Synchronise avec `git fetch origin && git rebase origin/main`, lance les tests Go touchés + `check-project-rules`, écris l'entrée finale dans `comments.md`, pousse sur `origin/main`, vérifie `git log origin/main..HEAD` vide, rétablis l'état trouvé du cluster, retire `/tmp/mca-agent-411-l7` et fais `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.

Vérifiable à la fin : `.local/state/mca411-l7-notes.txt` contenant les 8 preuves réelles datées et chronométrées (dont retour arrière par PR prouvé avant reset), `day0 --verify` = 0, cluster rétabli, commits poussés sur `main`.

Puis arrête-toi et rends un compte rendu en français : preuves observées, durées mesurées, état du cluster. Ne commence pas le lot L8a.
```

**Vérification du superviseur** :
1. Relire `.local/state/mca411-l7-notes.txt` : vérifier les 8 points complets de `plan.md` §3 L7 (machine, cluster, commit, digests, PVC `maven-cache` contrôlé `Pending`/0 pod avant retrait, retour arrière par PR prouvé avant reset).
2. Vérifier `mca-platform day0 --verify` = 0 et `mca-platform platform status`.
3. Si un seul point manque ou échoue → `NO-GO` sur L8a tant que l'écart n'est pas résolu.

---

### Lot L8a — Retrait complet de SonarQube dans le code, migration kit existant, `docs/architecture/security.md` et `mca-check --all`

**Prérequis vérifiés par le superviseur** :
- GO formel du superviseur sur le lot **L7** consigné dans `comments.md`.

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L8a : retrait complet de SonarQube dans le code, les manifestes, la fabrication (migration d'un kit Sonar existant incluse), les manuels et les règles, rédaction de `docs/architecture/security.md`, alignement documentaire complet et `mca-check --all` final. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l8a, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l8a origin/main`. Tu lis et écris uniquement dans ton worktree et sous /tmp, sauf pour la synchronisation Git du dossier principal.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md (§4, §5, §8) ; `/Users/fire/code/projects/me/MCA/.local/state/mca411-l0-complement-notes.txt` ; `plan.md` (§2.8, §3 L8a) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L8a du plan de MCA-411 (retrait complet de SonarQube dans le code, les manifestes, la CLI, la fabrication/migration d'un kit existant, la documentation et les règles sans toucher au cluster, rédaction de `docs/architecture/security.md`, alignement de tous les documents y compris ceux lus par le code, et `mca-check --all` complet), avec ses tests, et rien d'autre. »

Règles :
- Un sujet vérifié = un commit `MCA-411 : …` de 72 caractères au plus.
- Écrire d'abord les tests pour : (1) rendu **installation neuve** sans SonarQube, (2) rendu **mise à niveau depuis SonarQube 25.1**, et (3) **migration d'un kit préexistant contenant `mca-sonar-gate`** (build par défaut + `-verify` purgeant l'entrée obsolète de `MANIFEST.sha256` et validant les recettes embarquées `image_sources.go`).
- Retirer toutes les références actives à SonarQube : `code/gitops/infra-gitops/sonarqube/`, `sonarqube-app.yaml`, `sonarqube-resources-app.yaml`, `code/cmd/mca-sonar-gate/`, `code/images/Dockerfile.sonar-scanner`, `MCA_IMAGE_SONAR_SCANNER` (câblage atomique inverse), `mca-sonar-token`, `sonarqube.mca.local`, `values-sonarqube.yaml`, clé `sonar` dans `internal_reset.go`, étapes Sonar de `reset`/`start`/`stop`/`finalize`/`day0 --verify`, diagnostic `sonarqube-injoignable`, `requiredCmds` de `code/cmd/mca-build/main.go:26`, `code/cmd/mca-build/images.go:36`, `code/internal/platform/ops/offline.go:123`, `code/internal/platform/oci/image_sources.go:66`, `commands.toml`, tests.
- Rédiger **`docs/architecture/security.md`** selon `plan.md` §2.8 : fonctionnel d'abord puis technique, schéma Mermaid, matrice exacte des 4 couches (`Biome 2.6.10` + `noGlobalEval` `31.4`, `Opengrep 2.1.0` 4 règles JS/TS `25.3`/`30.1`, `Trivy config` + SBOM `14.1`/`34.4`, `Kubeconform` + `kustomize v5.4.2` sur PR GitOps `20.1`/`21.1`/`37.1`, renvoi MCA-413 pour `trivy image`, hors périmètre assumé), formulations exactes sur la signature Ed25519 de la requête Woodpecker vers l'extension, authentification du producteur de verdict, caractère déclaratif du LCOV, portée source/dépendances du SBOM, distinction artefacts épinglés vs images par tag (`osv-scanner`, `kaniko`, `node`), licences (`LGPL-2.1`, `CC0-1.0` `22.1`, accès source `Opengrep`, refus *source-available*).
- Mettre à jour tous les documents actifs (`docs/`, `README.md`, `README.fr.md`, `AGENTS.md`, `PROJECT_RULES.md` §5, `.claude/rules/checks-and-tests.md`, `.claude/skills/controller-short-cycle`) et vérifier par `grep` l'absence de mention active résiduelle de SonarQube dans `code/`, `config/`, `docs/`, `README*.md`, `AGENTS.md`, `.claude/` (hors justifications historiques dans `docs/architecture/tech-choices/` et compatibilité historique `state.json`).
- Synchronise avec `git fetch origin && git rebase origin/main`, puis exécute les contrôles obligatoires (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off MCA_STATE_FILE=/tmp/mca411-l8a-state.json`) :
  - `go -C code run ./cmd/mca-console --verify --root "$PWD"`
  - `go -C code test -race -count=1 ./internal/console ./internal/tools/diagnostichelper`
  - `L=$(mktemp /tmp/mca-check.XXXXXX); go -C code run ./cmd/mca-check --all > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC" "$L"` -> attendu `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`. Consigner le chemin du journal `$L`, le SHA exact du commit et le code de sortie dans `comments.md`.
- Interdits propres au lot : aucune action sur `mca-cluster`, aucun secret lu.
- Écrire l'entrée finale dans `comments.md`, pousser avec `git push origin HEAD:main`, vérifier `git log origin/main..HEAD` vide, retirer `/tmp/mca-agent-411-l8a` et faire `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.

Vérifiable à la fin : zéro référence active résiduelle à SonarQube dans `code/`, `config/`, `docs/` (hors justifications historiques `tech-choices/`), `README*.md`, `AGENTS.md`, `.claude/` ; `docs/architecture/security.md` exact et complet ; `mca-console --verify` et `mca-check --all` verts ; commits poussés sur `main`.

Puis arrête-toi et rends un compte rendu en français : commits, SHA et journal `mca-check --all`, chaque fichier modifié et pourquoi. Ne commence pas L8b.
```

**Vérification du superviseur** (dans `$SESSION_DIR`) :
1. Vérifier que le commit poussé sur `origin/main` correspond exactement au SHA pour lequel l'exécuteur a obtenu `mca-check --all` → `EXIT=0` (`TOUS LES CONTRÔLES SONT VERTS`) et relire son journal (ne relancer `mca-check --all` **que** si un rebase ou un nouveau commit a modifié du code depuis cette preuve, conformément à `AGENTS.md` §3).
2. `grep -rn -i sonar "$SESSION_DIR/code/" "$SESSION_DIR/config/" "$SESSION_DIR/docs/" "$SESSION_DIR/README.md" "$SESSION_DIR/README.fr.md" "$SESSION_DIR/AGENTS.md" "$SESSION_DIR/.claude/"` → zéro dépendance ou mention active résiduelle (hors compatibilité historique `state.json` et justifications historiques dans `docs/architecture/tech-choices/`).
3. Relire `$SESSION_DIR/docs/architecture/security.md` (exactitude Ed25519, 4 couches, `Biome`/`Opengrep`, MCA-413, `37.1`, épinglage, licences `LGPL-2.1`/`CC0-1.0` + archive source).

---

### Lot L8b — Bascule réelle sans SonarQube sur `MacStudio2` (retrait explicite des charges, PVC conservés) et mesures finales avant/après

**Prérequis vérifiés par le superviseur** :
- GO formel du superviseur sur le lot **L8a** consigné dans `comments.md`.
- Session dédiée ouverte par l'utilisateur (retrait live et mesures finales sur `MacStudio2`).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L8b : mise à niveau réelle sans SonarQube sur `MacStudio2`, arrêt/suppression explicite des charges orphelines SonarQube (PVC conservés) et relevé final mesuré avant/après. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-411-l8b, un worktree détaché depuis origin/main. Depuis /Users/fire/code/projects/me/MCA, exécute `git fetch origin` puis `git worktree add --detach /tmp/mca-agent-411-l8b origin/main`.
Recette stricte de pilotage du banc depuis le worktree (jamais `--adopt-platform`) :
- Relier le cache Go (`mkdir -p /tmp/mca-agent-411-l8b/.local && ln -sfn /Users/fire/code/projects/me/MCA/.local/go-cache /tmp/mca-agent-411-l8b/.local/go-cache && ln -sfn /Users/fire/code/projects/me/MCA/.local/go-path /tmp/mca-agent-411-l8b/.local/go-path`) et passer `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off` pour `mca-build`.
- Compiler (`-targets darwin/arm64,linux/arm64` avec `GOCACHE=/tmp/mca411-l8b-gocache`) et invoquer directement `/tmp/mca-agent-411-l8b/.local/bin/mca/darwin-arm64/mca-platform` avec `MCA_PLATFORM_DIR=/Users/fire/code/projects/me/MCA`, `GOCACHE=/tmp/mca411-l8b-gocache` et `unset MCA_DAY0_SCRIPT MCA_STATE_FILE`.
- Banc autorisé (`config/mca.env`) : machine `MacStudio2`, cluster `kiac` `mca-cluster`, contexte `mca-cluster-context` (`kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache`), hôtes `*.mca.local`.

À lire d'abord, en entier : AGENTS.md (§2 inclus) ; PROJECT_RULES.md §4 ; `.claude/skills/cluster-health/SKILL.md` ; `design.md` (§4) et `plan.md` (§3 L8b) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L8b du plan de MCA-411 (reconstruction du kit hors ligne sans SonarQube dans `/Users/fire/code/projects/me/MCA/.local/{bin/mca,offline-images,state}`, mise à jour `infra-gitops` par PR selon 35.1, relance `mca-platform day0` sans recréation pour appliquer `helm upgrade --install argocd` et désactiver dex/notifications, retrait explicite des charges orphelines SonarQube/PostgreSQL en conservant tous les PVC, preuve d'exploitation nominale sans SonarQube et relevé complet des indicateurs avant/après sur `mca-cluster`), et rien d'autre. »

Règles :
- Appliquer `cluster-health` d'abord et noter l'état initial du banc pour le rétablir en fin de lot.
- Interdits absolus : **aucune suppression de PVC** (les PVC `sonarqube` restent en place pour permettre un retour arrière), jamais `RECREATE_CLUSTER=1`, `--destroy`, `container system stop`/`restart`, aucun secret lu.
- Reconstruire les binaires et le kit hors ligne sans SonarQube (`mca-build`, `offline-images`) et vérifier `mca-platform offline-images --check` = 0.
- Déployer la nouvelle révision `infra-gitops` par **PR + `infra-check` + fusion API (`35.1`)**, puis relancer `mca-platform day0` **sans recréation** (ce qui exécute `helm upgrade --install argocd argo/argo-cd --version 7.6.4` avec `RenderArgoCDValues()`, réseau requis pour `helm repo update`) et vérifier la disparition d'`argocd-dex-server` et `argocd-notifications-controller`.
- Retirer explicitement les charges orphelines du namespace `sonarqube` (StatefulSets, Deployments, Services, HTTPRoute laissés par l'absence de `finalizers`), puis vérifier que les pods SonarQube et PostgreSQL ont disparu et que les PVC existent toujours (`kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache -n sonarqube get pvc`).
- Prouver l'exploitation nominale **sans SonarQube** : `mca-platform day0 --verify` = 0, `mca-platform platform diagnose` propre, cycle `mca-platform platform stop` puis `mca-platform platform start` (mesurant le nouveau temps `PodScheduled → Ready` le plus lent).
- Relever tous les indicateurs mesurables avant/après de `design.md` §4 (`kubectl top pods -A`, `du -sh .local/offline-images`, temps démarrage pod le plus lent, durée `mca-check --all`, durée `MCA_JALONS=1 mca-platform day0 --verify`, cycle court `day0 --reload controller`, durée `reset acceptance`, PR nominale `projects test-pr demo-app --yes --watch`) dans `/Users/fire/code/projects/me/MCA/.local/state/mca411-l8b-notes.txt` avec machine (`scutil --get LocalHostName`), cluster `mca-cluster`, commit exact.
- Rétablir l'état trouvé du cluster ; si une correction de code mineure a été nécessaire, la commiter, synchroniser (`git fetch origin && git rebase origin/main`), relancer `mca-check --all` (et consigner SHA + journal), écrire l'entrée finale dans `comments.md`, pousser sur `origin/main`, retirer `/tmp/mca-agent-411-l8b` et faire `git pull --ff-only` dans `/Users/fire/code/projects/me/MCA`.

Vérifiable à la fin : zéro pod SonarQube actif, PVC SonarQube conservés, `offline-images --check` = 0, `day0 --verify` = 0, `platform diagnose` et `stop`/`start` verts sans SonarQube, tableau comparatif avant/après complet dans `.local/state/mca411-l8b-notes.txt`, cluster rétabli.

Puis arrête-toi et rends un compte rendu en français : preuves observées, tableau avant/après mesuré, état des PVC et état du cluster. Ne commence pas L8c.
```

**Vérification du superviseur** :
1. Relire `.local/state/mca411-l8b-notes.txt` : vérifier l'absence de pods SonarQube, la présence intacte des PVC SonarQube, la disparition d'`argocd-dex-server`/`argocd-notifications-controller`, `offline-images --check` = 0, `day0 --verify` = 0, `platform diagnose` propre, `stop`/`start` vérifié et le tableau complet avant/après (machine, cluster, commit).
2. Si un commit de code a été ajouté en L8b, vérifier le journal `mca-check --all` du même SHA (ne le rejouer dans `$SESSION_DIR` que s'il manque ou après un rebase ultérieur).

---

### Lot L8c — Preuve native `linux/amd64` sur `miniserver` avant clôture (`38.2`)

**Prérequis vérifiés par le superviseur** :
- GO formel du superviseur sur le lot **L8b** consigné dans `comments.md`.
- Session dédiée ouverte par l'utilisateur sur **`miniserver`** avec accord explicite pour ce banc Linux `amd64`.

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L8c : preuve native `linux/amd64` sur `miniserver` avant clôture (décision 38.2). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Tu travailles dans un worktree détaché `/tmp/mca-agent-411-l8c` créé depuis `origin/main` sur `miniserver` (dépôt propre sur `main`).

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; `design.md` (§5.1 décision 38.2) et `plan.md` (§3 L8c) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L8c du plan de MCA-411 sur le banc Linux `miniserver` (contrôle du kit `linux/amd64`, vérification de la compatibilité K3s/`v1.37.0-standalone-strict`, exécution native hors ligne des outils CI et workers avec mesure des durées et pics RAM natifs, et validation non destructive sur `miniserver`), et rien d'autre. »

Règles :
- Appliquer les contrôles de santé du banc avant toute action ; aucun geste destructif (`--destroy`, `teardown`, `reset platform`, suppression de PVC), aucun secret lu.
- Vérifier le kit `linux/amd64` : `mca-build -verify` sur les binaires `linux-amd64` et `offline-images --check` sur le kit `linux/amd64`.
- Relever la version exacte de K3s sur `miniserver` et vérifier sa compatibilité avec le catalogue `v1.37.0-standalone-strict` embarqué dans `local/mca-ci-tools`.
- Exécuter en natif `linux/amd64` (hors ligne, réseau coupé) les outils embarqués dans `local/mca-ci-tools`, `local/mca-worker-repair` et `local/mca-worker-ui` : `Biome 2.6.10`, `Opengrep 2.1.0` (`--enable-interfile` + mesure exacte de la durée et du pic RAM natif), `Trivy 0.77.0` (`config` + SBOM), `Kubeconform 0.6.7`, `kustomize v5.4.2`, et `mca-browser-check.js` sur les 3 navigateurs (`3.4`).
- Si la plateforme de test est active sur `miniserver`, exécuter `mca-platform day0 --verify` et un parcours `mca-platform projects test-pr demo-app --yes --watch --scenario bug-nan`, puis rétablir l'état trouvé.
- Consigner toutes les mesures natives (machine `hostname`, architecture `uname -m`, version K3s, commit exact, durées, pics RAM) dans `.local/state/mca411-l8c-notes.txt` et dans l'entrée finale de `comments.md`.
- Synchronise avec `git fetch origin && git rebase origin/main`, lance `check-project-rules` (et `mca-check --all` seulement si du code a dû être corrigé), pousse sur `origin/main`, vérifie `git log origin/main..HEAD` vide, retire `/tmp/mca-agent-411-l8c` et synchronise le dépôt principal (`git pull --ff-only`).

Vérifiable à la fin : preuves natives `linux/amd64` complètes dans `.local/state/mca411-l8c-notes.txt` et `comments.md`, `comments.md` poussé sur `main`, état initial de `miniserver` rétabli.

Puis arrête-toi et rends un compte rendu en français : mesures natives `amd64`, compatibilité K3s, pics RAM et état de `miniserver`.
```

**Vérification du superviseur** :
1. Relire `.local/state/mca411-l8c-notes.txt` et l'entrée `comments.md` : vérifier la machine (`miniserver`), l'architecture `x86_64`, la version K3s, le commit exact, les preuves natives hors ligne des outils + pics RAM `Opengrep`.

---

## 5. Fin de chantier et clôture

1. Vérifier que tous les commits validés des lots **L0 à L8c** sont publiés sur `origin/main` (`git log origin/main..HEAD` vide, aucun worktree temporaire subsistant sous `/tmp`).
2. Reporter dans le `comments.md` de MCA-411 le tableau comparatif final avant/après (`MacStudio2` + preuve native `miniserver`, avec machine, cluster et commit) et les preuves de `mca-check --all`, puis pousser sur `origin/main`.
3. **Vérification des cases ouvertes avant clôture** :
   - Si le repli de L1b (`3.4`) a conservé le second Chromium, soumettre explicitement à l'utilisateur l'ajustement de la case correspondante d'`issue.md` ;
   - **Décision sur la piste différée `C6` (dernière case d'`issue.md`)** : présenter le compte rendu final à l'utilisateur pour décider s'il souhaite enchaîner l'étude/arbitrage de `C6` (K3s mono-nœud `kiac --workers 0`) maintenant ou la retirer/reporter (une issue ne passe dans `past/` que lorsque toutes ses cases d'« Attendu » sont cochées, `AGENTS.md` §6.5).
4. Une fois toutes les cases d'« Attendu » cochées : retirer l'étiquette `in progress` dans `issue.md` (commit dédié poussé sur `main`), puis déplacer le dossier de MCA-411 dans `past/` dans un **commit qui ne fait que déplacer** (`PROJECT_RULES.md` §4.1), pousser `origin/main` et synchroniser `/Users/fire/code/projects/me/MCA` (`git pull --ff-only`).
