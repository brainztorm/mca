# MCA-411 — Spécifications d'implémentation et plan de réalisation

Ce document spécifie l'architecture cible, les contrats, les contrôles de sécurité, les tests et le découpage en lots ordonnés (**L0, L1a, L1b, L2, L3a, L3b, L4a, L4b, L5, L6, L7, L8a, L8b**) pour implémenter l'ensemble des décisions actées dans `design.md` (§5.1, questions **1 à 34**). Il est accompagné de `supervision.md` ; conformément aux règles n° 1 à n° 3 d'`AGENTS.md`, ce plan n'est pas un feu vert d'exécution.

---

## 1. Synthèse des décisions actées et invariants

Toutes les décisions de cadrage et d'arbitrage de MCA-411 (**questions 1 à 34**, avec Q9 abandonnée et Q16/Q17/Q24 closes sans objet) sont actées (`design.md` §5.1) et reportées dans la documentation (`docs/manuals/administrator/business-rules.md`, `docs/architecture/tech-choices/`). **MCA-411 implémente la ligne JS/TS (`demo-app`), l'image CI unifiée, les accélérations de dev/test et le retrait de SonarQube** ; les 5 autres langages (`Go`, `Python`, `Rust`, `Java`, `Kotlin`) fixent la cible de **MCA-160** (déjà documentée). Seule la piste ultérieure `C6` (K3s mono-nœud `kiac --workers 0`) reste prévue pour étude sur banc après retrait de SonarQube.

| Décision | Choix retenu | Effet structurant dans ce plan |
|---|---|---|
| **Indicateurs** | Pas d'objectifs chiffrés arbitraires | Comparaison factuelle avant/après sur les indicateurs de `design.md` §4 (référence `7f21cdb`, et référence L2 post-R15 pour `reset acceptance`) |
| **1.1** | Retrait complet de SonarQube | Complément kit (**L0**), preuve de bascule et retour arrière (**L7**), retrait code/docs (**L8a**), puis arrêt explicite des charges existantes sans supprimer de PVC (**L8b**) |
| **2.1** | Couverture LCOV native en Go | Lecteur LCOV dans `mca-ci-step` (sans serveur ni `octocov`), découplé du SAST, mesure initiale unique à l'inscription puis réutilisation du rapport de PR fusionnée, stockage durable hors `purgeEvidence`, distinction « non mesurée » vs `0 %`, informatif non bloquant (**L5**) |
| **3.4** | Image `local/mca-worker-ui` | Conserver les 3 navigateurs officiels (Chromium + Firefox + WebKit, R4 intacte) et supprimer uniquement le second Chromium dupliqué, avec preuve réelle des 3 navigateurs et repli documenté si `@playwright/mcp` casse (**L1b**) |
| **4.2** | Remise à zéro unique + `fstrim` en Go | Corriger d'abord R15 (`reset acceptance`, `recetteDir`, ordre, pagination, propagation d'erreurs), mesurer une référence séquentielle propre, puis paralléliser en Go (`errgroup`) et `RunTrimNodes` en gardant une seule passe de trim par nœud (**L2**) |
| **5.2** | Concentration dans MCA-411 | Tout reste dans MCA-411 ; seul `trivy image` (`12.2`) fait l'objet de **MCA-413** (`future/`) |
| **6.1 / 7.1** | Go/Rust privilégiés + `arm64` et `amd64` | Compatibilité complète Mac Apple Silicon (`linux/arm64`) et `miniserver` x86 (`linux/amd64`), kits séparés par architecture ; `amd64` sur Mac explicitement annoté « émulé Rosetta » (**L0, L1b, L3b**) |
| **9** | Bascule de modules console abandonnée | Aucun framework de modules ni commande console dédiée ; contrat projet standard dans `config/projects.yaml` |
| **10.1** | Analyse CI standard sur périmètre déclaré | Zéro mécanique différentielle custom ; dette conservée jusqu'à résolution effective constatée sur un périmètre comparable (**L4a**) |
| **11.1 / 13.1** | Escalade bloquante simple sur failles graves | Liste fermée `security_critical` escaladée dans tous les chemins (`decideQuality`, `repairFailed`, `no_patch`, plafond, relance) ; tolérance dégradée maintenue pour les `bug` ; aucune clé d'exception manuelle qualité dans `config/projects.yaml` (**L3a, L4a**) |
| **12.1 / 14.1** | `trivy config` + SBOM + `Kubeconform` en CI | Zéro `trivy-db`, zéro serveur, versions et SHA-256 épinglés ; `Kubeconform -strict` bloquant ; courte liste critique `trivy config` bloquante vérifiée sur les vrais rendus en **L6**, le reste informatif (**L6**) |
| **15.2** | Retrait du seul PVC `woodpecker/maven-cache` | Suppression de `cache-for-building-pvc.yaml` en **L1b** ; vérification préalable en **L7** qu'il est `Pending` avec 0 pod consommateur avant synchronisation GitOps ; tout autre PVC reste strictement protégé (**L1b, L7**) |
| **18.1 / 19.1** | Une seule image CI unifiée sur Alpine épinglée | Enrichir l'unique image CI `local/mca-ci-tools` (`code/cmd/mca-ci-step/Dockerfile`, variable existante `MCA_IMAGE_CI_TOOLS`) sur Alpine maintenue épinglée par digest `sha256:` ; les deux workers IA embarquent le seul sous-ensemble code (`mca-ci-step` + `Biome` + `Opengrep` + règles) (**L0, L3b**) |
| **20.1 / 21.1** | `kustomize` officiel + schémas K8s complets | Binaire officiel `kustomize` épinglé pour les rendus `apps-gitops`, et catalogue complet des schémas standards de la version Kubernetes livrée + 3 CRD (`Application`, `ApplicationSet`, `HTTPRoute`) embarqués dans `local/mca-ci-tools` (**L0, L3b, L6**) |
| **22.1** | Domaine public `CC0-1.0` accepté | Toutes licences libres (copyleft inclus) et `CC0-1.0` acceptés ; notices (`LGPL-2.1`, `CC0-1.0`) et accès aux sources amont d'`Opengrep` conservés dans le kit (**L0, L3b**) |
| **25.3 / 30.1 / 31.4** | `Biome 2.6.10` + `Opengrep 2.1.0` sans doublon | `Opengrep` (unique exception OCaml) porte les 4 règles de suivi de flux JS/TS (`sql`, `command`, `path`, `dom-xss`, `--enable-interfile`) sans greffons `Biome` (`30.1`) ni règle `eval` en double ; `Biome` porte les bugs (`correctness`) et bloque tout `eval()` direct via `noGlobalEval` en `security_critical` (`31.4`, 5 autres règles `security` sûres informatives, `noSecrets` exclue) (**L0, L3b, L4a, L4b**) |
| **34.4** | Pas de campagne artificielle, L0 réduit, Trivy en L6 | Preuves L0/L0 bis acquises réutilisées ; **L0** limité aux nouveautés du kit (Cosign `Opengrep`, Alpine maintenue, `kustomize`, schémas K8s, `opengrep test` sur les 4 règles) ; courte liste `trivy config` validée sur vrais rendus en **L6** ; preuve `amd64` native prévue pour la livraison (**L0, L6, L8b**) |
| **23.1 / 26.1–29.1 / 32.1 / 33.1** | Cible multi-langages (`MCA-160`) et transparence Forgejo | Hors code MCA-411, déjà documenté dans `docs/architecture/tech-choices/` et `business-rules.md` : automatisation complète sans action humaine requise, mais tous constats visibles dans Forgejo pour avis humain éventuel ; Go `gosec`, Python `Ruff S` + `Opengrep` (sans `Pysa`), Rust `Clippy` + `Opengrep`, JVM `Error Prone`/K2 + `Opengrep` (sans `SpotBugs`/`PMD`/`OpenTaint`), sans `CodeQL` |
| **Sécurité** | Document de référence dédié | Rédaction de `docs/architecture/security.md` (4 couches, couvert/non couvert, fonctionnement exact et choix) (**L8a**) |

Invariants non négociables :
- Dépôt **100 % Go** (`code/`), zéro `.py`/`.sh`/`.rb` suivi dans Git.
- **Zéro branche de tâche et zéro PR par défaut (`AGENTS.md`, règle n° 6, 05/12/2026)** : le dossier principal `/Users/fire/code/projects/me/MCA` reste propre sur `main`. Chaque agent travaille dans son propre **worktree détaché sans branche hors du dépôt** (`git worktree add --detach /tmp/mca-agent-<id> origin/main`), synchronise par `git fetch origin && git rebase origin/main`, pousse aussitôt chaque commit vérifié sur `origin/main` (`git push origin HEAD:main`), puis retire son worktree (`git worktree remove /tmp/mca-agent-<id>`) et met à jour `MCA/` (`git pull --ff-only`). Aucun WIP sur `main` : en cas d'arrêt avant validation, le chantier reste sur disque dans le worktree et son chemin exact est indiqué au compte rendu.
- Tests Linux exécutés exclusivement via **Apple `container`** (jamais `container system stop`/`restart` lorsqu'un cluster `kiac` existe, MCA-389).
- Aucune destruction de cluster, aucune suppression de PVC sans autorisation explicite (seule exception actée : `woodpecker/maven-cache` en L7 après contrôle `Pending`/0 pod consommateur, décision `15.2`), aucune modification de `.local/backups/forgejo-dump.zip`, aucune lecture de secret.
- **Zéro choix laissé à l'agent d'exécution** : toute option est tranchée ci-dessous ; si la réalité contredit le plan, l'exécuteur s'arrête et rend compte au superviseur.

---

## 2. Spécifications techniques d'implémentation

### 2.1 Contrat projet et migration fail-closed (`config/projects.yaml`, `code/internal/core/`)

- **Table de migration exacte** (`code/internal/core/types.go:320-330`, `contract.go:364-412`, `pipelines.go:44-64`) :
  - **Bloc `quality` absent ou `null`** : analyse statique **désactivée** (compatibilité stricte avec l'existant).
  - **Bloc `quality.static_analysis` présent** (nouveau format) :
    - `enabled` (`*bool`, absent = `false` par cohérence avec `quality.sonar`) ;
    - `sources` (`[]string` ou chaîne CSV normalisée, défaut `["."]` si absent, refusée si vide ou contenant un chemin parent `..` ou caractère shell interdit) ;
    - `exclusions` (`[]string` ou chaîne CSV normalisée, défaut `["node_modules/**", ".mca/**", "package-lock.json"]`, validée sans caractère shell interdit).
  - **Bloc `quality.sonar` présent** (compatibilité transitoire L3a → L7) : objet attendu (jamais un booléen nu), mêmes champs `enabled`, `sources` (CSV), `exclusions` (CSV), normalisés vers la même structure interne `StaticAnalysisSettings`.
  - **Double déclaration (`quality.sonar` ET `quality.static_analysis`)** : **refusée** systématiquement à la validation (qu'elles soient équivalentes ou contradictoires, afin d'éviter toute ambiguïté).
  - **Bloc `quality` invalide ou clé inconnue** :
    - **Refusé explicitement** lors de la validation GitOps (`mca-ci-step infra-check`) et au Day-0 (`ValidateQuality` / `ValidateProjectQuality`) ;
    - **Échec fermé (`unavailable`)** côté contrôleur (corriger `code/internal/core/pipelines.go:47` qui désactive aujourd'hui silencieusement l'analyse quand `ValidateProjectQuality` remonte des erreurs).
  - **Historique** : conserver intacte la désérialisation de `state.json` existant (`SonarProject`, `QualityResult`, `QualityDebt` dans `code/internal/store/state.go`).
  - **Décision `13.1`** : aucune clé d'exception manuelle qualité n'est ajoutée au contrat.
- **Console** : aucun écran ni commande de bascule de modules (décision `9`).

### 2.2 Outils tiers épinglés, image CI unifiée (`18.1`, `19.1`) et kit hors ligne multi-architectures (`arm64` + `amd64`)

- **Séparation acquisition vs exécution hors ligne** :
  - Consigner pour **chaque** binaire, base OCI, pack de règles, bundle et jeu de schémas : version exacte (aucune mention « dernière » ni « ou ultérieure »), architecture (`linux/arm64` et `linux/amd64`), URL HTTPS officielle, méthode de vérification de provenance amont (`checksums.txt` / signature Cosign / digest OCI officiel), licence exacte (notices conservées) et somme SHA-256 vérifiée.
  - Réutiliser le format de catalogue d'acquisition (`config/downloads.txt` pour les artefacts téléchargés, catalogues et fichiers versionnés sous `code/images/` avec digests OCI de l'index **et** des manifestes par architecture).
- **Outils retenus et épinglés (preuves L0/L0 bis acquises + complément L0)** :
  1. **`Biome v2.6.10`** — Rust, MIT/Apache-2.0, binaires officiels statiques `linux-arm64-musl` et `linux-x64-musl` (déjà qualifiés `GO` en L0, compatibles Alpine et Debian/Ubuntu sans Node.js). Rôle : **bugs JS/TS** (`lint/correctness/*` stables dont `useIsNan`, zéro `nursery`, zéro style/formatage), **interdiction directe d'`eval()`** (`lint/security/noGlobalEval` bloquant en `security_critical` `11.1`, décision `31.4`), et 5 règles `security` sûres en informatif (`noScriptUrl`, `noBlankTarget`, `noDangerouslySetInnerHtml`, `noDangerouslySetInnerHtmlWithChildren`, `useIframeSandbox`) ; `noSecrets` exclue ; zéro greffon SAST (`30.1`). Configuration plateforme immuable `/etc/mca-quality/biome.json`.
  2. **`Opengrep v2.1.0`** — OCaml 5 statique (unique exception OCaml, `25.3`), `LGPL-2.1` + `CC0-1.0` accepté (`22.1`), binaires officiels `opengrep_manylinux_aarch64` / `opengrep_manylinux_x86` (ou noms exacts de la release v2.1.0 vérifiés en L0 bis, signature Cosign vérifiée en L0, notices `LGPL-2.1` / `CC0-1.0` et référence/archive source amont conservées dans le kit). Rôle : **suivi de flux SAST JS/TS** (`--strict --disable-nosem --jobs 1 --enable-interfile --dataflow-traces --json`) avec le pack YAML versionné par MCA (`code/images/quality/rules/opengrep-js-ts.yaml` + tests unitaires `ruleid:`/`ok:` contrôlés par `opengrep test`) couvrant les **4 règles de suivi de flux** (`mca-js-sql`, `mca-js-command`, `mca-js-path`, `mca-js-dom-xss`, toutes `security_critical` `11.1` ; **règle `eval` retirée sans doublon grâce à `31.4`**).
  3. **`Trivy v0.77.0`** — Go, Apache-2.0, binaires GitHub Releases `aquasecurity/trivy` `Linux-ARM64` et `Linux-64bit` + bundle `trivy-checks 2.3.1` (`MIT`, déjà vérifiés en L0 ; jamais `0.69.4`–`0.69.6`, jamais `get.trivy.dev`, suite à `CVE-2026-33634`). Rôle : `trivy config` (`--skip-check-update --skip-version-check --disable-telemetry --config-check /etc/mca-quality/trivy-checks --format json` — **sans `--offline-scan` rejeté par `trivy config` v0.77.0**, décision `34.4`) et génération **SBOM CycloneDX** (sans `trivy-db`).
  4. **`Kubeconform v0.6.7`** — Go, Apache-2.0, binaires `linux-arm64` et `linux-amd64` (déjà qualifiés `GO` en L0) + **catalogue complet des schémas OpenAPI JSON standards de la version Kubernetes livrée** + schémas des 3 CRD utilisés (`argoproj.io/v1alpha1` `Application`/`ApplicationSet`, `gateway.networking.k8s.io/v1` `HTTPRoute`, décision `21.1`) embarqués dans `/etc/mca-quality/k8s-schemas/` (`-schema-location` local, `-strict -summary`).
  5. **`kustomize` officiel** — Go, Apache-2.0, version exacte compatible avec Argo CD épinglée en L0 (décision `20.1`), binaires `linux_arm64` et `linux_amd64`, pour rendre les overlays `apps-gitops` avant validation `Kubeconform` et `trivy config`.
- **Images produites et partage exact CI ↔ workers (`18.1`, `19.1`)** :
  - **Une seule image CI unifiée `local/mca-ci-tools`** (`code/cmd/mca-ci-step/Dockerfile`, rôle `ci-tools`, variable existante `MCA_IMAGE_CI_TOOLS` — aucune image `local/mca-quality-tools` séparée) : base **Alpine maintenue épinglée par digest `sha256:`** (`18.1`, ex. branche stable maintenue vérifiée en L0), embarquant `git`, `ca-certificates`, `helm`, `mca-ci-step`, `Biome 2.6.10`, `Opengrep 2.1.0`, `Trivy 0.77.0` + `trivy-checks 2.3.1`, `Kubeconform 0.6.7` + schémas K8s complets + 3 CRD, `kustomize`, les notices de licence, les configurations/règles `/etc/mca-quality/` et `/etc/mca-quality/policy.digest` (SHA-256 déterministe des versions d'outils code, règles et configuration).
  - **`local/mca-worker-repair`** (`python:3.12-bookworm`) **ET** **`local/mca-worker-ui`** (`playwright:v1.64.0-noble`) : les deux images de réparation (obligatoire car `code/internal/controller/workers.go:520-523` lance `mca-worker-repair` dans `ui_runner` dès qu'un bloc `ui` existe) embarquent uniquement le **sous-ensemble commun de la porte code** : `mca-ci-step`, `Biome 2.6.10`, `Opengrep 2.1.0`, `/etc/mca-quality/biome.json`, `/etc/mca-quality/rules/opengrep-js-ts.yaml`, les notices et le même `/etc/mca-quality/policy.digest` (sans `Trivy`, `Kubeconform` ni `kustomize`).
- **Chaîne multi-arch sans écrasement** (`code/cmd/mca-build/images.go:150,184,210`, `code/internal/platform/ops/offline.go:853-870`, `code/internal/platform/day0/verify_images.go:104-116,145`) :
  - Lever le codage en dur `linux/arm64` dans `mca-build` (ajouter `-image-arch` défaut `arm64`, acceptant `arm64` ou `amd64`) et dans `verify_images.go` (utiliser `cfg.Platform.imageArchitecture()`).
  - Séparer les kits hors ligne par architecture (`.local/offline-images/` conservé par défaut pour l'architecture hôte, sous-dossier dédié `.local/offline-images-<arch>/` pour le kit croisé `amd64` destiné à `miniserver`) afin que deux préparations ne s'écrasent jamais, chacune gardant ses propres `images.txt`, `versions.lock`, `SHA256SUMS` et contrôles ELF/OCI.
- **Câblage atomique de toute image locale `MCA_IMAGE_*`** :
  - Aucune nouvelle variable `MCA_IMAGE_*` n'est nécessaire pour le kit CI unifié (`MCA_IMAGE_CI_TOOLS` existe déjà partout).
  - Le retrait de `MCA_IMAGE_SONAR_SCANNER` en L8a est modifié **dans un même bloc atomique** dans : `code/internal/core/pipelines.go:21-36` (`localImageVars`), `code/internal/core/paths.go:196-219` (`RequireLocalImages`), `code/gitops/infra-gitops/mca/services/values.yaml:8`, `code/gitops/infra-gitops/mca/services/templates/controller.yaml:60-65`, `code/internal/platform/day0/install.go:957-959`, `code/internal/platform/day0/verify.go:684` et `code/internal/platform/ops/offline.go:115-170`.

### 2.3 Porte qualité CI standard (`10.1`), intégrité et escalade (`11.1`, `13.1`, `30.1`, `31.4`)

- **Placement et exécution de confiance (`code/internal/core/pipelines.go:209-249`)** :
  - Exécuter **une seule étape `quality-gate`** (image `LocalImage("ci_tools")`) **immédiatement après `security-gate` et avant `install` / `regression`** (donc avant toute commande contrôlée par le dépôt candidat).
  - L'étape copie la liste exacte des fichiers suivis (`git ls-files -z` au SHA candidat) dans un répertoire de travail isolé en lecture seule, filtre selon le périmètre déclaré (`sources` / `exclusions` du contrat plateforme), n'utilise **que** `/etc/mca-quality/` (les fichiers `biome.json`, `.semgrepignore`, `.trivyignore` du dépôt candidat ne sont jamais copiés ni lus : ils sont inertes et ignorés).
  - **Preuve authentifiée avant `install`** : `mca-ci-step quality-gate` envoie directement son rapport structuré et son verdict brut au contrôleur (`POST /api/quality-gate` avec `MCA_TOKEN`, dépôt, PR, SHA complet, numéro de pipeline, `policy_digest`, `scope_digest`, nombre de fichiers attendus vs analysés, constats détaillés) **avant** la fin de l'étape. Les fichiers posés dans `.mca/` ne servent qu'à la lecture humaine et ne font jamais foi côté contrôleur.
- **Couverture complète et *fail-closed*** :
  - Si des fichiers du langage ciblé existent dans le périmètre déclaré mais que l'un est ignoré silencieusement (limite de taille/parseur), illisible, ou que 0 fichier est analysé → verdict brut **`unavailable`** (jamais `pass`).
  - Pour `Opengrep` : code de sortie != 0 ou toute entrée non vide dans le champ `errors` de la sortie JSON (ex. `InvalidRuleSchemaError`, règle manquante, erreur de parseur) → verdict brut **`unavailable`** (jamais `pass`).
  - Cas explicites documentés et testés : fichiers hors langage (ignorés légitimement), liens symboliques sortants (refusés), périmètre déclaré vide sans fichier analysable (`unavailable`).
- **Anti-contournement (PR humaines ET patches IA)** :
  - Étendre `NeutralizePatterns` (`code/internal/core/diff.go:26-35`) sur les diffs IA **et** exécuter dans `mca-ci-step quality-gate` un analyseur lexical de commentaires JS/TS/Dockerfile/YAML (distinguant une directive effective en commentaire d'une chaîne littérale dans un test ou de la documentation) sur tous les fichiers du périmètre pour : `// NOSONAR`, `biome-ignore`, `nosemgrep`, `nosem`, `trivy:ignore` (complété par `--disable-nosem` sur `Opengrep`).
  - Toute directive de suppression détectée produit `raw = "integrity_violation"` → verdict contrôleur `integrity_violation` (HTTP `409`), escalade immédiate, **jamais** tolérée par `security-first` (`business-rules.md:137`).
- **Modèle de données sans redondance (`code/internal/store/state.go:1043-1073`)** :
  - Conserver `QualityResult.Verdict` (`pass` | `fail` | `degraded` | `unanalyzed` | `integrity_violation` | `unknown` | `skipped`) et `QualityResult.Raw` (`pass` | `fail` | `integrity_violation` | `unavailable`), sans ajouter de champ `Status` doublon.
  - Ajouter sur `QualityResult` : `PipelineNumber int64`, `PolicyDigest string`, `ScopeDigest string`, `ExpectedFiles int`, `AnalyzedFiles int`.
  - Ajouter sur `QualityIssue` (`state.go:1044-1051`) : `Category string` (`bug` | `security_critical` | `security` | `info`) et `Engine string` (`biome` | `opengrep` | `trivy` | `kubeconform`).
- **Classification exacte sans doublon (`11.1`, `13.1`, `30.1`, `31.4`) et validation contrôleur (`routes_ci.go`, `candidate_result.go`, `promote.go`, `workers.go`)** :
  - `Biome` `lint/correctness/*` (règles stables retenues, dont `useIsNan`) → **`bug`** (bloquant en mode strict ; éligible à `degraded` après échec IA en `security-first`).
  - `Biome` `lint/security/noGlobalEval` → **`security_critical`** (`31.4`, interdit tout `eval()` direct, escalade `11.1` / `13.1`, interdit `degraded` et `quality-waived`).
  - `Biome` 5 règles `security` sûres (`noScriptUrl`, `noBlankTarget`, `noDangerouslySetInnerHtml`, `noDangerouslySetInnerHtmlWithChildren`, `useIframeSandbox`) → **`info`** (jamais bloquantes) ; `noSecrets` exclue.
  - `Opengrep` 4 règles JS/TS (`mca-js-sql`, `mca-js-command`, `mca-js-path`, `mca-js-dom-xss`) → **`security_critical`** (escalade `11.1` / `13.1` dans `decideQuality`, `repairFailed`, `no_patch`, plafond de tentatives et relance ; interdit `degraded` et `quality-waived`). Si deux entrées distinctes atteignent le même puits en mode inter-fichiers, regrouper la restitution dans Forgejo en conservant les deux chemins de données (`dataflow_trace`).
  - `qualityGate` vérifie dépôt, PR ouverte, `headSHA == sha`, `pipeline == activePipeline` et `policy_digest == expectedPolicyDigest`. Toute réponse tardive ou doublon divergent d'un ancien pipeline est rejetée sans écraser un verdict plus récent.
  - `validatedConditions` (`candidate_result.go:654-740`) vérifie `q.SHA == sha && q.PipelineNumber == pipeline && q.PolicyDigest == expectedPolicyDigest` **et** l'étape Woodpecker `quality-gate == success`, ainsi que `install` et `regression == success`.
  - **Politique de dette (`promote.go:461-482`)** : enregistrer `ScopeDigest` et `PolicyDigest` avec la dette ; ne solder `QualityDebt[projName]` que sur `Verdict == "pass"` avec périmètre comparable (`ScopeDigest` non rétréci) et jamais sur `disabled`, `skipped`, `unavailable` ou `unanalyzed`.
  - **Visibilité humaine (`23.1`)** : la chaîne reste 100 % automatisée (aucune action humaine requise en régime nominal), mais tous les constats, traces de flux et verdicts restent publiés dans Forgejo afin qu'un humain puisse consulter et donner son avis s'il le souhaite.

### 2.4 Rejeu local exact dans les deux workers IA (`code/internal/worker/`, `code/internal/controller/workers.go`)

- Transmettre le bloc `Quality` effectif (`enabled`, `sources`, `exclusions`, `policy_digest`) dans le `JobSpec` envoyé au worker (`code/internal/controller/workers.go:423-445`).
- Remplacer dans `BuildRepairPrompt` (`code/internal/worker/common.go:419-425`) la mention « SonarQube n'est PAS exécutable » par la commande locale exacte **`mca-ci-step quality-check --local`** (disponible dans `local/mca-worker-repair` **et** `local/mca-worker-ui`).
- À l'**étape 9 de `RunRepair`** (`code/internal/worker/repair.go:538-592`), après le rejeu de `contract.Test` (et `mca-ui-test` si requis), exécuter `mca-ci-step quality-check --local` (mêmes binaires `Biome` + `Opengrep`, mêmes règles et même option `--enable-interfile` qu'en CI — **jamais de repli silencieux intra-fichier**) sur **l'arbre de travail exact correspondant au diff proposé** (fichiers modifiés **et** fichiers ajoutés inclus, jamais sur le seul `HEAD` non modifié) :
  - code 0 → poursuivre vers `CollectRepairDiff` (étape 10) ;
  - défaut de code persistant → `RepairReport{Status: "no_patch", Reason: "Échec du contrôle qualité local"}` (le patch défectueux n'est pas envoyé) ;
  - violation d'intégrité (directive de suppression introduite) → `RepairReport{Status: "no_patch", Reason: "Directive de contournement détectée en contrôle local"}` (doublé du contrôle contrôleur sur `NeutralizePatterns`) ;
  - moteur indisponible / timeout / OOM / code système (`<0, 70, 126, 127, 137, 143`) → `RepairReport{Status: "infra", ...}` (reprise technique par le contrôleur, sans consommer une tentative IA ni dégrader silencieusement la détection).
- **Vérification mémoire worker** : `Opengrep` isolé atteignant ~414 Mio (`arm64`) / ~527 Mio (`amd64` émulé) sur le corpus, vérifier en L3b/L4b sa cohabitation avec OpenHands dans la limite mémoire du worker (`2 Gi` sur `mca-worker-repair`, `3 Gi` sur `mca-worker-ui`).
- Ajouter un test unitaire explicite dans **`code/demo-app/test.js`** vérifiant `assert.deepEqual(validateTitle('NaN'), { ok: true, title: 'NaN' })` afin de verrouiller durablement la validité fonctionnelle du cas CI-5.

### 2.5 Couverture LCOV native en Go (`2.1`)

- **Découplage total du SAST et suppression de la double exécution** (`code/internal/core/pipelines.go:74-93,195-204,267-287`) :
  - Exécuter la couverture même lorsque `quality.static_analysis.enabled == false` (selon `coverageCommand(project)`).
  - Dans `code/demo-app/package.json` et `pipelines.go`, vérifier que la commande de tests avec couverture exécute exactement `test.js` (`node --test --experimental-test-coverage --test-reporter=spec --test-reporter-destination=stdout --test-reporter=lcov --test-reporter-destination=.mca/lcov.info test.js`) ; préserver strictement le code retour de `build.test` et garantir qu'une erreur du producteur LCOV après réussite des tests reste purement informative (jamais bloquante).
- **Parseur LCOV pur Go** (`code/internal/cistep/lcov.go`, zéro outil externe, pas d'`octocov`) :
  - Parse `SF:`, `DA:<ligne>,<hits>`, `LF:`, `LH:`, `end_of_record` ; dédoublonne les entrées multiples d'un même fichier/ligne en cumulant les `hits` ; recalcule et valide `LF`/`LH` à partir des lignes `DA`.
  - Distinction stricte :
    - rapport syntaxiquement valide avec `LF > 0` et `LH == 0` → **`0,0 %`** (`Measured: true`) ;
    - rapport absent, vide (`LF == 0`) ou corrompu → **`non mesurée`** (`Measured: false`, jamais `0 %`) — mise à jour explicite de `docs/manuals/administrator/business-rules.md:144-147`.
- **Cycle de vie, déclencheur initial et stockage durable** :
  - **Déclencheur d'inscription initiale** : à l'enregistrement d'une baseline initiale sans PR (ou via le pipeline de référence initiale / première exécution `main` idempotente sur clé `(project, baseline_sha)`), exécuter une unique mesure LCOV de référence pour le commit initial de `main` et l'enregistrer dans le contrôleur.
  - **Sur PR et fusion fast-forward** : l'étape `regression` envoie le résumé et le détail par fichier/ligne (`POST /api/coverage`, déclaratif) au contrôleur ; à la fusion fast-forward (`recordMerge` dans `promote.go:435-485`, y compris sur reprise après redémarrage), le contrôleur promeut directement le rapport du SHA fusionné comme dernière mesure de `main` (si la PR fusionnée est non mesurée, l'état conserve et affiche la dernière mesure valide connue avec son SHA distinct).
  - **Stockage hors purge ordinaire** : `purgeEvidence` (`code/internal/controller/reconcile.go:643-673`) purge tout `mca-evidence*` expiré ; enregistrer la dernière couverture de `main` (global + détail fichier/ligne + SHA) dans un fichier dédié du volume d'état durable (`/var/mca-state/coverage-main/<project>.json` + résumé dans `state.json`, jamais purgé par `purgeEvidence` ni `purgeStateVolume`) et l'exposer via un commentaire PR Forgejo (taux global, delta par rapport à `main`, top fichiers) + endpoint/preuve consultable par fichier et par ligne.
  - Retirer `coverage-main` (`pipelines.go:267-274`) uniquement une fois les tests unitaires de ce cycle et son retour arrière validés.

### 2.6 Contrôles complémentaires CI standard (`12.1`, `14.1`, `20.1`, `21.1`, `34.4`)

- **Séparation exacte des cibles** (le dépôt applicatif `demo-app` ne contient pas ses manifestes K8s, qui vivent dans `apps-gitops` et `infra-gitops`) :
  1. **Sur PR applicative (`RenderCandidatePipeline`)** :
     - **`trivy config`** exécuté hors ligne (`trivy config --skip-check-update --skip-version-check --disable-telemetry --config-check /etc/mca-quality/trivy-checks --format json`, **sans `--offline-scan`**) dans `quality-gate` sur le `Dockerfile` déclaré par le projet (`project.Dockerfile`). Le verdict bloquant (`14.1`) est calculé par `mca-ci-step` en lisant le rapport JSON (car `trivy config` peut retourner `0` même avec un constat critique) face à la courte liste critique MCA, **vérifiée directement sur le vrai `code/demo-app/Dockerfile` en L6 (`34.4`)** ; tous les autres constats sont publiés en informatif dans Forgejo.
     - **SBOM CycloneDX** généré hors ligne par Trivy (`trivy fs --format cyclonedx --skip-db-update --skip-version-check --disable-telemetry --scanners ""` sans `trivy-db`) sur le dépôt candidat : clairement qualifié d'**inventaire sources/dépendances** (l'inventaire/scan OS de l'image produite relève de **MCA-413**), **100 % informatif** (état `SBOM indisponible` signalé sans jamais bloquer), lié au SHA candidat, au numéro de pipeline et rattaché dans les preuves au digest `sha256:` promu.
  2. **Sur PR GitOps (`infra-check` et `apps-gitops-validate` dans `code/internal/cistep/checks.go:55-155`, exécutés dans `local/mca-ci-tools`)** :
     - **`infra-check`** : rendre les charts Helm (`mca-root` et `mca-services` avec leurs fichiers de valeurs) via `helm template`, puis valider le YAML **rendu** avec **`kubeconform -strict -summary`** (catalogue complet des schémas standards de la version Kubernetes livrée + 3 CRD `Application`, `ApplicationSet`, `HTTPRoute` dans `/etc/mca-quality/k8s-schemas/`, `21.1`) — **bloquant** sur tout schéma invalide, schéma manquant ou rendu vide — complété par `trivy config` hors ligne sur ce même rendu (liste critique `14.1` vérifiée sur les vrais rendus en L6 `34.4`, reste informatif).
     - **`apps-gitops-validate`** : rendre les overlays Kustomize via le **binaire officiel `kustomize` épinglé (`20.1`)**, puis valider le YAML **rendu** avec **`kubeconform -strict -summary`** (bloquant) et `trivy config` hors ligne (liste critique `14.1` vérifiée sur les vrais rendus en L6 `34.4`, reste informatif).

### 2.7 Accélération des cycles de développement, de test et de remise à zéro

- **Tests Go `internal/platform/ops` (`A1`, lot L1a)** :
  - Injecter une interface `Runner` (alignée sur `internal/platform/day0`), isoler les mutations d'environnement globales (`reset_teardown.go:63-69`, 26 `t.Setenv("PATH", ...)`), délais et ressources temporaires partagées, remplacer les scripts `/bin/sh` sur disque par un faux `Runner` en mémoire et activer `t.Parallel()` sans retirer aucun scénario testé.
- **Fabrication `mca-build` (`B3`, lot L1b)** :
  - Conserver les filtres déjà existants `-cmds` et `-targets` (`code/cmd/mca-build/main.go:45-50`) ; paralléliser les compilations via worker pool borné ; collecter tous les résultats avant publication atomique et triée de `MANIFEST.sha256` (préserver les cibles non reconstruites, ne jamais écrire un manifeste valide après échec partiel) ; respecter `GOMODCACHE` et `GOPATH` s'ils sont déjà posés dans l'environnement (repli sur `.local/go-cache` / `.local/go-path`) pour les worktrees de supervision/exécution.
- **Image `local/mca-worker-ui` (`3.4`, lot L1b)** :
  - Aligner `playwright-core` dans `code/images/mcp/package.json` + `package-lock.json` (`overrides` npm si nécessaire pour `@playwright/mcp` `0.0.83`) et supprimer le second téléchargement Chromium de `code/cmd/mca-worker-ui/Dockerfile:20-24`.
  - Étendre `code/images/mca-browser-check.js` pour lancer et vérifier réellement **Chromium (révision Test ET MCP), Firefox et WebKit** au build.
  - **Repli explicite** : si `@playwright/mcp` `0.0.83` échoue avec la révision alignée, conserver les 3 navigateurs officiels (R4 intacte) et déclarer le dédoublonnage non acquis sans bloquer le reste du chantier.
- **Empreinte plateforme (`C2`, `C3`, `C5`, lot L1b)** :
  - Désactiver l'agent générique dans `code/gitops/infra-gitops/woodpecker/helm-values/woodpecker-values.yaml:31-45` (`agent.enabled: false`), conserver `woodpecker-mca-agent`, et aligner la liste des services (`code/internal/platform/ops/platform.go:32`) et le diagnostic (`code/internal/tools/diagnostichelper/layers.go:1693`).
  - PVC `woodpecker/maven-cache` (`cache-for-building-pvc.yaml`, décision actée **`15.2`**) : retirer le fichier `code/gitops/infra-gitops/woodpecker/resources/cache-for-building-pvc.yaml` en L1b ; en L7, vérifier avant synchronisation GitOps que le PVC `woodpecker/maven-cache` est bien `Pending` et sans aucun pod consommateur, puis laisser Argo CD le supprimer lors de la mise à niveau (tout autre PVC demeure strictement protégé).
  - Désactiver `dex.enabled: false` et `notifications.enabled: false` dans `RenderArgoCDValues()` (`code/internal/platform/day0/render.go`), et documenter la commande `helm upgrade argocd ...` appliquée en L8b sur le banc existant.
  - Nettoyer `.local/test-tmp/mca-256-go-build` et purger automatiquement les répertoires temporaires obsolètes.
- **Cycle court multi-rôles & `offline-images` (`B1`, `B2`, `C4`, lot L2)** :
  - **Syntaxe CLI unique** : `mca-platform day0 --reload <role>` (avec alias `--reload-controller` conservé pour compatibilité). Rôles supportés : `controller`, `ci-tools`, `repair-node`, `ui-runner`, `renovate`, `restore` (rôles Sonar transitoires retirés en L8a ; aucun rôle `quality-tools` séparé puisque `ci-tools` est l'image unifiée `19.1`).
  - **État durable GitOps** : comme `services-app.yaml:29-30` active `selfHeal: true`, `--reload <role>` compile la cible utile, reconstruit l'image, met à jour son archive, la charge dans `kiac`, puis **met à jour `values-published.yaml` par un commit Git propre dans `infra-gitops`** (jamais de `kubectl patch` éphémère ni de destruction `--reinstall-infra-repo`). Critère d'effet vérifié : pod `Ready` sur la nouvelle référence pour `controller` ; `values-published.yaml` et `mca-controller` alignés pour les rôles éphémères (`ci-tools`, `repair-node`, `ui-runner`, `renovate`, `restore`).
  - **`offline-images --only <role>`** : accepte la même liste de rôles ; met à jour `SHA256SUMS` de façon incrémentale en recalculant **toutes** les entrées modifiées (`images.txt`, `versions.lock`, `offline-resources.tar.gz`, nouvelle archive `.tar`), en retirant les `.tar` obsolètes et en conservant les sommes des archives intactes (publication atomique, jamais de triple hachage complet, testé avec `--only` suivi de `--check` complet et protection contre les exécutions concurrentes) ; ne plus arrêter le builder Apple `container` sur `--only`.
  - Conserver les images de base de build (`renovate`, `python`, base `playwright`) dans le kit de build sans les charger dans les nœuds K3s au Day-0 (`C4`).
- **`day0 --verify` (`B4`, lot L2)** :
  - Paralléliser les 3 sondes K8s indépendantes (`testRegistryPull`, `verifyNetworkIsolation`, `PreflightLLM` dans `code/internal/platform/day0/verify.go:269-297`) avec collecte déterministe des sorties et préservation exacte des codes retour `0`, `1`, `3` (R13) ; horodater la sortie `MCA_JALONS=1`.
  - Dans `storeMatchesArchive` (`code/internal/platform/day0/verify_images.go:129-147`), comparer le digest du **manifeste de la bonne plateforme** si `container image inspect` l'expose sans ambiguïté (échec si absent ou ambigu), sinon conserver le repli d'export actuel. Aucune option `--quick` ajoutée.
- **`projects test-pr --watch` (`D1`, lot L2)** :
  - Ajouter `--watch` (et `--timeout`, défaut `15m`) sur `mca-platform projects test-pr` (`code/internal/platform/projects/project.go:1705-1734`, `test_pr.go`) : suit la même PR même lorsque la réparation IA pousse de nouveaux commits (changement de SHA ou de numéro de pipeline), affiche les étapes clés jusqu'à l'issue terminale (`merged`/`promoted`, `escalated`, `closed`, `timeout`), renvoie un code de sortie explicite (`0` validé/promu, `1` escaladé/échoué, `124` timeout) et reste compatible avec `--json`.
- **Correctif R15 et remise à zéro `4.2` (`D4`, lot L2)** :
  - Corriger d'abord R15 (tests Go écrits en premier) :
    - Aligner `recetteDir` (`code/internal/platform/ops/internal_reset.go:697`, `internal_reset_steps.go:1277`) sur la même source que `projects.DefaultConfig().RecetteDir` (`project.go:142`) et la liste fermée `projects.ClosedRepos` (`contract.go:416-427`) ; corriger les messages erronés `reset reset` → `reset acceptance` (`platform.go:626,885,1319`).
    - Exécuter `preuvesSupprimer` et `comptesDeTestSupprimer` **avant** `recetteVerifierVierge` (barrière stricte entre mutations et contrôle final).
    - Dans `preuvesSupprimer` (`internal_reset_steps.go:1315-1352`) : paginer **toutes** les pages (`page=1, 2, ...`), filtrer par **noms exacts** dérivés de la liste fermée de recette (protéger explicitement `ci-admin/mca`, les projets tiers et les couvertures durables hors recette) et **propager toute erreur** (HTTP != 200, JSON invalide, DELETE refusé).
    - Dans `comptesDeTestSupprimer` (`1355-1383`) : paginer, borner aux comptes de recette identifiés et propager tout refus de suppression.
    - Conserver la vérification finale `day0 --verify` exigée par R15 (`business-rules.md:97`) et la visibilité d'un trim manqué.
  - Mesurer sur `MacStudio2` la référence séquentielle propre (R15 corrigé), puis paralléliser en Go (`errgroup`) les étapes indépendantes et `RunTrimNodes` (une **seule** passe de trim par nœud via `reset acceptance` comme via `platform stop-and-reset`, sans double trim) et re-mesurer sur des données comparables.

### 2.8 Document de référence sécurité (`docs/architecture/security.md`) et documentation

Créer **`docs/architecture/security.md`** (fonctionnel d'abord, technique ensuite, schéma Mermaid) en veillant à l'exactitude stricte face au code et aux choix actés (`docs/architecture/tech-choices/`) :
1. **Objet et périmètre sécurité de MCA** (preuve de concept MCO/MCS souveraine, automatisée avec transparence complète dans Forgejo).
2. **Matrice précise des 4 couches (couvert vs non couvert)** :
   - Couche 1 (code applicatif JS/TS en `MCA-411`, cible 6 langages en `MCA-160`) : **Couvert** (`Biome 2.6.10` bugs + `noGlobalEval` bloquant en `security_critical` `31.4`, `Opengrep 2.1.0` suivi de flux inter-fichiers sur les 4 familles SQL/commande/chemin/XSS DOM `25.3`/`30.1`, anti-contournement humain + IA, escalade bloquante simple `11.1`/`13.1`, rejeu local exact dans les deux workers IA).
   - Couche 2 (dépendances applicatives) : **Couvert** (`osv-scanner` sur PR + Renovate avec `mca-osv-refresh` local comme parcours distincts, mode `security-first`, `allowed_vulnerabilities` où la date d'expiration est facultative).
   - Couche 3 (recette conteneur, manifestes GitOps rendus et inventaire) : **Couvert** (`trivy config` sur `Dockerfile` et manifestes rendus Helm/`kustomize` `14.1`/`20.1`/`34.4` + `Kubeconform -strict` avec catalogue complet K8s + 3 CRD `21.1` + SBOM CycloneDX informatif d'inventaire sources/dépendances rattaché au digest promu).
   - Couche 4 (paquets OS et runtimes de l'image produite par Kaniko) : **Non couvert** — angle mort assumé pour éviter `trivy-db` (~1,6 Go) en itération, **suivi dans MCA-413** (`trivy image`).
   - Hors périmètre assumé : scan de secrets sur PR humaines (`core.ScanSecrets` couvre les diffs IA ; `Betterleaks` en piste de référence, `Biome noSecrets` exclu), opérateurs permanents (`Trivy Operator`, `Kubescape`), scan de licences bloquant hors Rust `cargo-deny`, signature matérielle / HSM ; noter que la couverture LCOV reste déclarative et que les règles `Opengrep` ne couvrent que les sources/puits modélisés (profondeur inter-fichiers bornée à 3 par défaut).
3. **Défense en profondeur (formulations exactes)** :
   - Signature **Ed25519 de la requête Woodpecker vers l'extension de configuration du contrôleur** (`code/internal/core/signature.go:132-174`), qui génère ensuite le pipeline central ;
   - Authentification distincte du producteur de verdict (`MCA_TOKEN`, rattachement dépôt/PR/SHA/pipeline/`policy_digest`), exécution lecture seule avant `install`/tests, hachage des preuves archivées ;
   - `NetworkPolicy` + `mca-netpol-gate`, périmètre modifiable borné des workers IA, promotion immuable par digest `sha256:`, secrets dans `.local/secrets/` ;
   - Épinglage strict par SHA-256 / digest `sha256:` et provenance Cosign (`Opengrep`) des nouveaux artefacts qualifiés (leçon `CVE-2026-33634`), en distinguant explicitement les images tierces encore référencées par tag (`osv-scanner`, `kaniko`, `node`) et le fait que `day0 --verify` contrôle encore l'accès Internet (hors ligne intégral suivi par MCA-72).
4. **Choix d'architecture et licences** : conformité à `business-rules.md` (« Licences des outils intégrés à MCA » : licences libres copyleft compris + `CC0-1.0` `22.1`, notices `LGPL-2.1`/`CC0-1.0` et accès sources amont conservés, refus des licences *source-available* et propriétaires), exception OCaml limitée à `Opengrep`, compatibilité `arm64` / `amd64`.
5. **Contrôles d'exploitation** : ce que vérifient `day0 --verify`, `platform diagnose` et `offline-images --check`.

Aligner dans chaque lot les documents concernés (en particulier les documents lus par le code) : `code/internal/console/commands.toml` + `docs/manuals/commands/all-commands.md`, `docs/architecture/controller.md`, `docs/manuals/administrator/diagnostics.md`, `docs/manuals/administrator/business-rules.md`, `docs/manuals/developer/ai-repair.md`, `docs/architecture/overview.md`, `docs/vision.md`, `README.md`, `README.fr.md`, ainsi que `AGENTS.md`, `PROJECT_RULES.md` §5, `.claude/rules/checks-and-tests.md` et `.claude/skills/controller-short-cycle` en L8a (règle n° 6 : directement sur `main` via worktree détaché).

---

## 3. Découpage en lots ordonnés (L0 à L8b)

Chaque lot tient dans une session d'exécution, s'exécute dans son worktree détaché `/tmp/mca-agent-411-<lot>` créé depuis `origin/main`, pousse ses commits vérifiés directement sur `origin/main` après `git fetch origin && git rebase origin/main`, retire son worktree, consigne ses relevés dans `.local/state/mca411-<lot>-notes.txt` et reçoit un `GO` vérifié du superviseur avant le lot suivant.

### Lot L0 — Complément de qualification hors ligne du kit réel (`34.4`, sans campagne comparative)

- **Objet** : réutiliser les preuves hors ligne L0 / L0 bis déjà acquises (`Biome 2.6.10`, `Opengrep 2.1.0`, `Trivy 0.77.0` + `trivy-checks 2.3.1`, `Kubeconform 0.6.7`, corpus déjà versionné dans `code/internal/cistep/testdata/quality-corpus/`, relevés dans `.local/state/mca411-l0-notes.txt` et `docs/architecture/options/sast-market-study.md` §6.1–6.2) et qualifier uniquement les **éléments nouveaux du kit réel** dans Apple `container` (`linux/arm64` + `linux/amd64` émulé Rosetta, réseau coupé `--network none --no-dns`), **sans campagne comparative ni action sur `mca-cluster`**.
- **Travaux et fichiers versionnés** :
  1. Vérifier la **signature Cosign / provenance cryptographique** des binaires officiels `Opengrep v2.1.0` (`linux/arm64` et `linux/amd64`), relever leurs SHA-256 exacts, archiver les notices (`LGPL-2.1`, `CC0-1.0`) et la référence de l'archive source amont v2.1.0 ;
  2. Identifier et épingler la **base Alpine maintenue** (`18.1`, ex. branche stable maintenue Alpine 3.25 : version exacte, digest OCI index + manifestes `arm64`/`amd64`) et vérifier le démarrage hors ligne de `Biome 2.6.10` (`musl`), `Opengrep 2.1.0`, `Trivy 0.77.0`, `Kubeconform 0.6.7` sur cette base si plus récente que `3.19.1` ;
  3. Acquérir, vérifier provenance + SHA-256 et tester hors ligne les deux briques GitOps nouvelles :
     - **binaire officiel `kustomize`** (`20.1`, version exacte compatible avec Argo CD, `linux/arm64` + `linux/amd64`) sur les overlays réels d'`apps-gitops` ;
     - **catalogue complet des schémas OpenAPI JSON standards de la version Kubernetes livrée par MCA** (`21.1`, version K3s relevée dans le dépôt) + 3 CRD (`Application`, `ApplicationSet`, `HTTPRoute`) validés avec `Kubeconform 0.6.7 -strict -summary` ;
  4. Versionner le pack de **4 règles YAML `Opengrep` JS/TS** (`code/images/quality/rules/opengrep-js-ts.yaml` : `mca-js-sql`, `mca-js-command`, `mca-js-path`, `mca-js-dom-xss`, **sans règle `eval`** puisque `Biome noGlobalEval` porte `eval()` direct `31.4`) et leurs tests unitaires (`ruleid:` / `ok:`), exécuter `opengrep test` (100 % verts), et confirmer `0` doublon et `0` faux positif avec `Biome` (`correctness` + `noGlobalEval`) sur `quality-corpus` et `code/demo-app/` ;
  5. Consigner dans `.local/state/mca411-l0-complement-notes.txt` le tableau d'acquisition complet (prêt à copier en L3b), la table règle → catégorie (`bug` / `security_critical` / `info`) prête pour L4a et le rappel que la preuve **`amd64` native** (`miniserver`) reste à relever pour la livraison du kit.
- **Critère GO / NO-GO** :
  - **GO** : signature Cosign `Opengrep v2.1.0` vérifiée, Alpine maintenue + `kustomize` + catalogue complet de schémas K8s épinglés et prouvés hors ligne (`arm64` + `amd64` émulé), `opengrep test` vert sur les 4 règles JS/TS, `0` faux blocage sur `demo-app` et témoins corrigés.
  - **NO-GO** : si une provenance/signature échoue ou si un binaire échoue sur l'Alpine retenue → arrêt immédiat et compte rendu au superviseur.
- **Retour arrière** : aucun code de production ni cluster modifié (uniquement les règles YAML/tests sous `code/images/quality/`).

### Lot L1a — Accélération des tests Go `internal/platform/ops` (`A1`)

- **Fichiers visés** : `code/internal/platform/ops/*` (68 fichiers, 26 `t.Setenv("PATH", ...)`, `reset_teardown.go:63-69`).
- **Travaux** : injecter `Runner`, isoler l'environnement/délais/ressources partagées, remplacer les scripts `/bin/sh` temporaires par un faux `Runner` en mémoire, activer `t.Parallel()` sans perdre aucun scénario testé.
- **Contrôles** : `go -C code test -race -count=1 ./internal/platform/ops` (mesure durée avant/après dans `.local/state/mca411-l1a-notes.txt`) + `mca-check --only go-vet,golangci-lint,check-project-rules`.
- **Retour arrière** : réversion des commits du lot.

### Lot L1b — `mca-build` parallélisé, dédoublonnage `mca-worker-ui` (`3.4`) et empreinte (`C2`, `C3`, `C5`)

- **Fichiers visés** : `code/cmd/mca-build/*`, `code/cmd/mca-worker-ui/Dockerfile`, `code/images/mcp/*`, `code/images/mca-browser-check.js`, `code/gitops/infra-gitops/woodpecker/helm-values/woodpecker-values.yaml`, `code/gitops/infra-gitops/woodpecker/resources/cache-for-building-pvc.yaml` (suppression actée `15.2`), `code/internal/platform/ops/platform.go:32`, `code/internal/tools/diagnostichelper/layers.go:1693`, `code/internal/platform/day0/render.go`, nettoyage `.local/test-tmp/`.
- **Travaux** : parallélisation `mca-build` (worker pool borné, manifeste atomique trié préservant les cibles non reconstruites, respect `GOMODCACHE` externe), alignement `playwright-core` (`3.4`) avec test réel Chromium (Test + MCP) + Firefox + WebKit (et repli documenté), désactivation `woodpecker-agent-0` + mise à jour diagnostics, retrait de `cache-for-building-pvc.yaml` (décision `15.2` autorisant la suppression de ce seul PVC `Pending`), désactivation `argocd-dex-server` + `argocd-notifications-controller` dans `RenderArgoCDValues()`, purge `.local/test-tmp/`.
- **Contrôles** : tests `./cmd/mca-build ./internal/platform/day0 ./internal/platform/ops ./internal/tools/diagnostichelper`, `mca-build` 3 cibles + `-verify`, build & exécution `mca-browser-check.js` sur les 3 navigateurs dans Apple `container`.
- **Retour arrière** : réversion des commits du lot.

### Lot L2 — Correctif R15, remise à zéro `4.2`, cycle court multi-rôles, `offline-images`, `day0 --verify` et `test-pr --watch`

- **Fichiers visés** : `code/internal/platform/ops/internal_reset.go`, `internal_reset_steps.go`, `platform.go`, `offline.go`, `offline_drift.go`, `code/internal/platform/day0/ops_modes.go`, `reload_cache.go`, `verify.go`, `verify_images.go`, `code/internal/platform/projects/project.go`, `test_pr.go`, `code/internal/console/commands.toml`, `docs/manuals/commands/all-commands.md`, `docs/manuals/administrator/controller-short-cycle.md`.
- **Travaux** :
  1. Tests Go écrits d'abord pour R15 (`recetteDir` unifié, ordre `preuvesSupprimer`/`comptesDeTestSupprimer` avant `recetteVerifierVierge`, >50 objets avec 1re page protégée, protection `ci-admin/mca` et tiers, erreurs HTTP/JSON/DELETE, trim unique par nœud, messages `reset acceptance`), `SHA256SUMS` incrémental (`--only` puis `--check`), parallélisation `day0 --verify` (codes `0`/`1`/`3`), `storeMatchesArchive` plateforme exacte, `--reload <role>` (commit GitOps `values-published.yaml`), `--watch` (changement SHA/pipeline).
  2. Implémentation R15 + mesure de référence séquentielle `MCA_JALONS=1 CONFIRM_RECETTE=1 mca-platform reset acceptance` sur `MacStudio2` (après `cluster-health`), puis parallélisation Go (`errgroup`) + `RunTrimNodes` parallèle et nouvelle mesure comparable.
  3. Implémentation cycle court `day0 --reload <role>`, `offline-images --only <role>`, non-injection des bases de build (`C4`), parallélisation `day0 --verify` + horodatage `MCA_JALONS`, et `projects test-pr --watch`.
  4. Mise à jour `commands.toml`, `all-commands.md`, `controller-short-cycle.md`.
- **Contrôles** : `go -C code test -race -count=1 ./internal/platform/... ./internal/console`, `mca-console --verify --root "$PWD"`, `mca-check --only go-vet,golangci-lint,check-project-rules`, mesures réelles dans `.local/state/mca411-l2-notes.txt`.
- **Retour arrière** : réversion du lot ; rétablissement de l'état initial du cluster.

### Lot L3a — Contrat projet `quality.static_analysis` et migration fail-closed

- **Fichiers visés** : `code/internal/core/types.go`, `contract.go`, `pipelines.go`, `code/internal/store/state.go`, `code/internal/cistep/checks.go`, `config/projects.yaml`.
- **Travaux** : migration exacte selon §2.1 (absent = désactivé, `quality.sonar` transitoire accepté et normalisé, double déclaration refusée, contrat invalide refusé en `infra-check`/Day-0 et fail-closed côté contrôleur, historique `state.json` préservé ; aucune clé d'exception manuelle qualité selon décision `13.1`).
- **Tests Go écrits d'abord** : tous les cas de la table §2.1, conflit ancien/nouveau, bloc invalide fail-closed, lecture d'un `state.json` historique.
- **Contrôles** : `go -C code test -race -count=1 ./internal/core ./internal/store ./internal/cistep ./internal/controller` + `mca-check --only go-vet,golangci-lint,check-project-rules`.
- **Retour arrière** : réversion du lot.

### Lot L3b — Kit hors ligne multi-arch (`arm64` + `amd64`), image CI unifiée `local/mca-ci-tools` (`18.1`, `19.1`) et embarquement workers IA

- **Prérequis strict** : GO L0 + GO L3a.
- **Fichiers visés** : `config/downloads.txt`, `code/images/quality/*` (`biome.json`, notices `LGPL-2.1`/`CC0-1.0`/Apache/MIT, schémas K8s + CRD, manifeste `policy.digest`), `code/cmd/mca-ci-step/Dockerfile`, `code/cmd/mca-worker-repair/Dockerfile`, `code/cmd/mca-worker-ui/Dockerfile`, `code/cmd/mca-build/images.go`, `code/internal/platform/day0/verify_images.go`, `code/internal/platform/ops/offline.go`, `offline_drift.go`, `code/internal/platform/oci/*`.
- **Travaux** :
  - Épinglage SHA-256 des binaires/règles/schémas issus de L0 (`.local/state/mca411-l0-notes.txt` + `.local/state/mca411-l0-complement-notes.txt`) + notices de licence + référence source `Opengrep v2.1.0` (`22.1`) ;
  - Enrichissement de l'**unique image CI `local/mca-ci-tools`** (`code/cmd/mca-ci-step/Dockerfile`) sur l'Alpine maintenue épinglée par digest `sha256:` (`18.1`, `19.1`) avec `Biome 2.6.10`, `Opengrep 2.1.0`, `Trivy 0.77.0` + `trivy-checks 2.3.1`, `Kubeconform 0.6.7` + catalogue complet K8s + 3 CRD (`21.1`), `kustomize` (`20.1`), `/etc/mca-quality/` et `/etc/mca-quality/policy.digest` ;
  - Intégration identique du **sous-ensemble code** (`mca-ci-step`, `Biome 2.6.10`, `Opengrep 2.1.0`, `/etc/mca-quality/biome.json`, règles `Opengrep` JS/TS, notices, `/etc/mca-quality/policy.digest`) dans `local/mca-worker-repair` **et** `local/mca-worker-ui` ;
  - Levée du codage en dur `linux/arm64` dans `mca-build` et `verify_images.go`, et séparation des kits hors ligne par architecture (`arm64` vs `amd64` pour `miniserver`).
- **Tests Go écrits d'abord** : sélection d'architecture, calcul et vérification `policy.digest`, empreintes SHA-256 du pack de règles, refus d'archive altérée ou de mauvaise architecture, `RequireLocalImages`.
- **Contrôles** : import et exécution hors ligne dans Apple `container` sur `arm64` et `amd64` émulé (cache vide, réseau coupé prouvé, mesure pic RAM `Opengrep` dans les images workers limitées à 2 Gi / 3 Gi) consignés dans `.local/state/mca411-l3b-notes.txt`.
- **Retour arrière** : retour aux Dockerfiles, digests et empaquetage précédents.

### Lot L4a — Porte qualité CI standard (`10.1`, `11.1`, `13.1`, `30.1`, `31.4`), intégrité et contrat contrôleur

- **Fichiers visés** : `code/internal/core/pipelines.go`, `classify.go`, `diff.go`, `code/internal/cistep/*`, `code/internal/controller/routes_ci.go`, `candidate_result.go`, `promote.go`, `workers.go`, `code/internal/store/state.go`, `docs/architecture/controller.md`.
- **Travaux** : étape unique `quality-gate` (image `LocalImage("ci_tools")`) après `security-gate` et avant `install`/`regression`, copie lecture seule des fichiers suivis, config plateforme exclusive, exécution `Biome` (`correctness` → `bug`, `noGlobalEval` → `security_critical` `31.4`, 5 règles `security` sûres → `info`, `noSecrets` exclue) + `Opengrep` (`--strict --disable-nosem --jobs 1 --enable-interfile --dataflow-traces --json` sur les 4 règles JS/TS → `security_critical`, zéro doublon `eval`, regroupement si 2 entrées atteignent le même puits), envoi authentifié avant `install`, vérification complétude fichiers attendus + erreurs JSON *fail-closed*, anti-contournement humain + IA (`// NOSONAR`, `biome-ignore`, `nosemgrep`, `nosem`, `trivy:ignore`, commentaire vs chaîne littérale), enrichissement `QualityResult` (`PipelineNumber`, `PolicyDigest`, `ScopeDigest`) + `QualityIssue` (`Category`, `Engine`), escalade `11.1` bloquante simple dans tous les chemins (`13.1`), solde de dette uniquement sur `pass` comparable, restitution claire dans Forgejo, mise à jour `docs/architecture/controller.md`.
- **Tests Go écrits d'abord** : strict et `security-first` (`bug` vs `security_critical` `noGlobalEval` et `Opengrep` vs `info`, résultats mixtes), rapport absent/illisible/0 fichier/fichier omis/erreur JSON `Opengrep` (`unavailable`), directive de contournement en commentaire (humain + IA → `integrity_violation`) vs chaîne littérale innocente (`pass`), fausse preuve candidate, réponse tardive, 2 exécutions même SHA, dette conservée sur `disabled`/`unavailable`/périmètre rétréci, tests unitaires rouges toujours bloquants même après tolérance qualité.
- **Contrôles** : `go -C code test -race -count=1 ./internal/core ./internal/store ./internal/cistep ./internal/controller` + `mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc`.
- **Retour arrière** : réversion du lot.

### Lot L4b — Rejeu local exact dans les deux workers IA (`mca-worker-repair` et `mca-worker-ui`)

- **Fichiers visés** : `code/internal/worker/common.go`, `repair.go`, `worker_test.go`, `code/internal/controller/workers.go`, `code/demo-app/test.js`.
- **Travaux** : transmission du contrat qualité et `policy_digest` dans `JobSpec` ; mise à jour `BuildRepairPrompt` (`mca-ci-step quality-check --local`) ; exécution du contrôle qualité local (`Biome` + `Opengrep --enable-interfile`, sans repli intra-fichier) à l'étape 9 de `RunRepair` sur l'arbre proposé complet (fichiers ajoutés inclus) pour les deux rôles `repair_node` et `ui_runner` ; vérification de la marge mémoire OpenHands + `Opengrep` dans le worker (OOM / code système → `infra`) ; ajout du test `validateTitle('NaN')` dans `code/demo-app/test.js`.
- **Tests Go écrits d'abord** : boucle simulée complète (`worker_test.go`) couvrant réparation propre, défaut persistant (`no_patch`, y compris `noGlobalEval` et faille `Opengrep`), violation d'intégrité (`no_patch`), moteur indisponible/OOM (`infra`), patch hors périmètre, conservation `'NaN'` littéral, et les deux rôles `repair_node` et `ui_runner`.
- **Contrôles** : `go -C code test -race -count=1 ./internal/worker ./internal/controller` + `node --test code/demo-app/test.js` + `mca-check --only go-vet,golangci-lint,check-project-rules`.
- **Retour arrière** : réversion du lot.

### Lot L5 — Couverture LCOV native en Go (`2.1`)

- **Fichiers visés** : `code/internal/core/pipelines.go`, `code/internal/cistep/*` (`lcov.go`, `lcov_test.go`), `code/internal/controller/routes_ci.go`, `promote.go`, `reconcile.go`, `code/internal/store/state.go`, `code/demo-app/package.json`, `docs/architecture/controller.md`, `docs/manuals/administrator/business-rules.md`.
- **Travaux** : découplage total du SAST ; preuve d'équivalence `demo-app` supprimant la double exécution dans `regression` ; lecteur LCOV pur Go (`DA`, `LF`, `LH`, doublons, `0,0 %` vs `non mesurée`) ; mesure initiale unique à l'inscription (idempotente projet + baseline SHA) ; promotion du rapport fusionné sur fast-forward (y compris après reprise) ; stockage durable hors `purgeEvidence` ; commentaire PR Forgejo + consultation fichier/ligne ; retrait `coverage-main` une fois validé.
- **Tests Go écrits d'abord** : LCOV valide, doublons, vrai `0 %`, absent/vide/invalide, indépendance `build.test`, fusion au même SHA, PR non mesurée conservant la dernière référence `main` avec son SHA, survie à `purgeEvidence`, inscription initiale idempotente.
- **Contrôles** : `go -C code test -race -count=1 ./internal/core ./internal/store ./internal/cistep ./internal/controller` + `mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc`.
- **Retour arrière** : rétablissement de `coverage-main`.

### Lot L6 — Contrôles complémentaires CI standard (`12.1`, `14.1`, `20.1`, `21.1`, `34.4`) : `trivy config`, SBOM CycloneDX et `Kubeconform`

- **Fichiers visés** : `code/internal/core/pipelines.go`, `code/internal/cistep/*`, `code/internal/controller/routes_ci.go`, `code/internal/platform/day0/verify_images.go`.
- **Travaux** :
  - `trivy config` hors ligne (**sans `--offline-scan`**, lecture du rapport JSON par `mca-ci-step` pour calculer le verdict selon la courte liste critique `14.1`, le reste informatif) sur `Dockerfile` applicatif et manifestes rendus GitOps ; **vérification directe de la liste bloquante et de l'absence de faux blocage sur les vrais rendus Helm (`infra-gitops`), Kustomize (`apps-gitops`) et `code/demo-app/Dockerfile` (`34.4`)** ;
  - Génération SBOM CycloneDX informatif (inventaire sources/dépendances sans `trivy-db`, jamais bloquant, état `SBOM indisponible` géré, lié au SHA/pipeline/digest promu) ;
  - `kubeconform -strict -summary` bloquant (catalogue complet K8s + 3 CRD `21.1`) sur les YAML **rendus** par `helm template` (`infra-check`) et par le binaire officiel `kustomize` (`apps-gitops-validate`, `20.1`) ; restitution claire dans Forgejo.
- **Tests Go écrits d'abord** : `Dockerfile` sain vs fautif (constat critique avec code sortie 0 de `trivy config` bien bloqué par lecture JSON, constat informatif laissé passant), manifeste Helm/Kustomize rendu valide vs invalide vs rendu vide vs schéma CRD, SBOM généré et non bloquant en échec, exécution 100 % hors ligne (zéro `trivy-db`).
- **Contrôles** : tests ciblés `./internal/core ./internal/cistep ./internal/controller` + essai Apple `container` (`arm64` + `amd64` émulé, réseau coupé) sur les vrais rendus Helm, Kustomize et `code/demo-app/Dockerfile` consigné dans `.local/state/mca411-l6-notes.txt`.
- **Retour arrière** : retrait des 3 appels CLI sans impact sur le reste.

### Lot L7 — Recette réelle de bascule et preuve de retour arrière sur `MacStudio2` (avant retrait Sonar)

- **Objet** : prouver de bout en bout sur `MacStudio2` (`mca-cluster`, `mca-cluster-context`, `*.mca.local`) la nouvelle chaîne complète **avant** de retirer SonarQube, avec `fault quality` réversible pour PANNE-3 et preuve réelle de retour arrière **avant** la remise à zéro.
- **Preuves exigées** (appliquer `cluster-health` d'abord ; consigner machine, cluster, commit, digests et durées dans `.local/state/mca411-l7-notes.txt`) :
  1. `mca-platform offline-images --check` = 0 ;
  2. Contrôle préalable `kubectl get pvc -n woodpecker maven-cache` (`Pending`, 0 pod consommateur) avant synchronisation GitOps (décision `15.2`), déploiement via `infra-gitops` (constatant la disparition de ce seul PVC et l'intégrité de tous les autres PVC) et `mca-platform day0 --verify` = 0 ;
  3. **CI-5** (`title === NaN`) : blocage PR par `Biome` → réparation IA avec rejeu local → `validateTitle('NaN')` préservé → préproduction → fusion fast-forward → promotion même digest ;
  4. **CI-6** : refus du pipeline applicatif + contre-preuve humaine distincte de directive `biome-ignore`/`nosemgrep` escaladée (`integrity_violation`) ;
  5. **`security-first`** : défaut hors périmètre IA (`legacy-out-of-scope.js`, mode dégradé sur bug + dette) + escalade `11.1`/`13.1` sur faille `security_critical` (`noGlobalEval` et/ou règle `Opengrep`) ;
  6. **PANNE-3** : `fault quality` (analyseur indisponible) en mode strict vs `security-first` + `platform diagnose` désignant cause et action de réparation ;
  7. `mca-platform projects test-pr demo-app --yes --watch` (régression santé applicative + durée mesurée) ;
  8. **Preuve de retour arrière AVANT reset** : revenir à la révision GitOps précédente (contrat + image contrôleur compatibles conjointement, données Sonar intactes), prouver qu'un pipeline passe sur l'ancienne révision, puis réappliquer la nouvelle révision et vérifier qu'elle repasse ;
  9. **R15** : `CONFIRM_RECETTE=1 mca-platform reset acceptance` + `mca-platform day0 --verify` = 0 (vérifiant une seule passe `fstrim` et la conservation des preuves hors recette).
- **Retour arrière** : révision GitOps précédente sur données Sonar intactes.

### Lot L8a — Retrait complet de SonarQube dans le code, `docs/architecture/security.md` et contrôle global

- **Prérequis strict** : GO vérifié du superviseur sur **L7**.
- **Fichiers visés** :
  - Suppression complète de SonarQube dans le code et les manifestes (`code/gitops/infra-gitops/sonarqube/`, `sonarqube-app.yaml`, `sonarqube-resources-app.yaml`, `code/cmd/mca-sonar-gate/`, `code/images/Dockerfile.sonar-scanner`, `MCA_IMAGE_SONAR_SCANNER`, `mca-sonar-token`, `sonarqube.mca.local`, `values-sonarqube.yaml`, `fault sonar`, étapes Sonar du reset/start/stop/finalize/`day0 --verify`, diagnostic `sonarqube-injoignable`, `commands.toml`, tests) ;
  - Tests de rendu écrits d'abord pour **installation neuve** et **mise à niveau depuis SonarQube 25.1** sans aucune dépendance résiduelle ;
  - Rédaction de **`docs/architecture/security.md`** conforme à §2.8 ;
  - Mise à jour complète de `docs/manuals/administrator/business-rules.md`, `diagnostics.md`, `docs/manuals/commands/all-commands.md`, `docs/architecture/controller.md`, `overview.md`, `docs/manuals/developer/ai-repair.md`, `docs/vision.md`, `README.md`, `README.fr.md`, ainsi que `AGENTS.md`, `PROJECT_RULES.md` §5, `.claude/rules/checks-and-tests.md` et `.claude/skills/controller-short-cycle` (règle n° 6 : directement sur `main`).
- **Contrôles obligatoires** :
  - `go -C code run ./cmd/mca-console --verify --root "$PWD"` → `EXIT=0` ;
  - `go -C code test -race -count=1 ./internal/console ./internal/tools/diagnostichelper` → `PASS` ;
  - `mca-check --all` complet → `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`.
- **Retour arrière** : réversion des commits du lot.

### Lot L8b — Bascule réelle sans SonarQube sur `MacStudio2` (retrait explicite des charges, PVC conservés) et mesures finales avant/après

- **Prérequis strict** : GO vérifié du superviseur sur **L8a** + session dédiée ouverte par l'utilisateur (`cluster-health` d'abord).
- **Travaux** :
  1. Reconstruire le kit hors ligne sans SonarQube (`mca-build` + `offline-images`) et vérifier `mca-platform offline-images --check` = 0 ;
  2. Mettre à jour `infra-gitops` et appliquer `helm upgrade argocd ...` (pour désactiver `dex` et `notifications`, C3) ;
  3. **Retrait explicite des charges orphelines SonarQube** (car `sonarqube-app` et `sonarqube-resources` n'avaient aucun `finalizers`) : supprimer/mettre à 0 les StatefulSets/Deployments/Services/HTTPRoute résiduels dans le namespace `sonarqube` **sans jamais supprimer aucun PVC** (les 2 PVC SonarQube/PostgreSQL restent en place pour permettre un retour arrière, leur purge éventuelle relevant d'une décision ultérieure séparée de l'utilisateur) ;
  4. Prouver l'exploitation nominale **sans SonarQube** : `mca-platform day0 --verify` = 0, `mca-platform platform diagnose` propre, cycle complet `mca-platform platform stop` puis `mca-platform platform start` (mesurant le nouveau temps de démarrage pod le plus lent) ;
  5. Relever le tableau complet des indicateurs mesurables avant/après (`design.md` §4) dans `.local/state/mca411-l8b-notes.txt` (machine, cluster, commit exact), consigner l'état de la preuve `amd64` native (`miniserver`, `34.4`) et rétablir l'état trouvé du cluster.
- **Retour arrière** : réapplication de la révision GitOps de fin L7 sur les PVC SonarQube conservés.
