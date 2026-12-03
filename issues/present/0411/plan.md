# MCA-411 — Spécifications d'implémentation et plan de réalisation

Ce document spécifie l'architecture cible, les contrats, les contrôles de sécurité, les tests et le découpage en lots ordonnés (**L0, L1a, L1b, L2, L3a, L3b, L4a, L4b, L5, L6, L7, L8a, L8b**) pour implémenter les décisions actées dans `design.md` (§5.1) et les constats vérifiés des revues (`reviews.md`). Il est accompagné de `supervision.md` ; conformément aux règles n° 1 à n° 3 d'`AGENTS.md`, ce plan n'est pas un feu vert d'exécution.

---

## 1. Synthèse des décisions actées et invariants

Toutes les décisions de cadrage et d'arbitrage de MCA-411 (questions **1 à 15**) sont actées (`design.md` §5.1) :

| Décision | Choix retenu | Effet structurant dans ce plan |
|---|---|---|
| **Indicateurs** | Pas d'objectifs chiffrés arbitraires | Comparaison factuelle avant/après sur les indicateurs de `design.md` §4 (référence `7f21cdb`, et référence L2 post-R15 pour `reset acceptance`) |
| **1.1** | Retrait complet de SonarQube | Qualification préalable (**L0**), preuve de bascule et retour arrière (**L7**), retrait code/docs (**L8a**), puis arrêt explicite des charges existantes sans supprimer de PVC (**L8b**) |
| **2.1** | Couverture LCOV native en Go | Lecteur LCOV dans `mca-ci-step` (sans serveur ni `octocov`), découplé du SAST, mesure initiale unique à l'inscription puis réutilisation du rapport de PR fusionnée, stockage durable hors `purgeEvidence`, distinction « non mesurée » vs `0 %`, informatif non bloquant (**L5**) |
| **3.4** | Image `local/mca-worker-ui` | Conserver les 3 navigateurs officiels (Chromium + Firefox + WebKit, R4 intacte) et supprimer uniquement le second Chromium dupliqué, avec preuve réelle des 3 navigateurs et repli documenté si `@playwright/mcp` casse (**L1b**) |
| **4.2** | Remise à zéro unique + `fstrim` en Go | Corriger d'abord R15 (`reset acceptance`, `recetteDir`, ordre, pagination, propagation d'erreurs), mesurer une référence séquentielle propre, puis paralléliser en Go (`errgroup`) et `RunTrimNodes` en gardant une seule passe de trim par nœud (**L2**) |
| **5.2** | Concentration dans MCA-411 | Tout reste dans MCA-411 ; seul `trivy image` (`12.2`) fait l'objet de **MCA-413** (`future/`) |
| **6.1 / 7.1** | Go/Rust privilégiés + `arm64` et `amd64` | Compatibilité complète Mac Apple Silicon (`linux/arm64`) et `miniserver` x86 (`linux/amd64`), kits séparés par architecture ; `amd64` sur Mac explicitement noté comme émulé sous Rosetta (**L0, L1b, L3b**) |
| **9** | Bascule de modules console abandonnée | Aucun framework de modules ni commande console dédiée ; contrat projet standard dans `config/projects.yaml` |
| **10.1** | Analyse CI standard sur périmètre déclaré | Zéro mécanique différentielle custom ; dette conservée jusqu'à résolution effective constatée sur un périmètre comparable (**L4a**) |
| **11.1** | Escalade failles de code graves en `security-first` | Liste courte et fermée de règles `security_critical` escaladées à l'administrateur dans tous les chemins (`decideQuality`, `repairFailed`, `no_patch`, plafond, relance) ; tolérance dégradée maintenue pour les `bug` (**L4a**) |
| **12.1** | `trivy config` + SBOM + `Kubeconform` en CI standard | Zéro `trivy-db`, zéro serveur, versions et SHA-256 épinglés (**L6**) ; `trivy image` suivi dans **MCA-413** |
| **Sécurité** | Document de référence dédié | Rédaction de `docs/architecture/security.md` (4 couches, couvert/non couvert, fonctionnement exact et choix) (**L8a**) |
| **13.1** | Escalade bloquante simple (`11.1`) | Aucune clé d'exception manuelle qualité dans `config/projects.yaml` ; correction obligatoire du code avant promotion (**L3a, L4a**) |
| **14.1** | `Kubeconform` bloquant + courte liste critique `trivy config` bloquante | Liste critique `trivy config` qualifiée sans faux positif en L0 ; tous les autres constats publiés en informatif (**L0, L6**) |
| **15.2** | Retrait explicitement autorisé du seul PVC `woodpecker/maven-cache` | Suppression de `cache-for-building-pvc.yaml` en L1b ; vérification préalable en L7 qu'il est `Pending` avec 0 pod consommateur avant synchronisation GitOps ; tout autre PVC reste strictement protégé (**L1b, L7**) |

Invariants non négociables :
- Dépôt **100 % Go** (`code/`), zéro `.py`/`.sh`/`.rb` suivi dans Git.
- Branche unique d'implémentation **`mca-411-alleger-et-accelerer`** (jamais de code sur `main`, aucune autre branche et aucun worktree sans accord explicite, règle n° 6). Les fichiers de suivi de MCA-411 vivent sur **`main`** (MCA-341) et se lisent depuis la branche de code via `git show origin/main:...`.
- Tests Linux exécutés exclusivement via **Apple `container`** (jamais `container system stop`/`restart` lorsqu'un cluster `kiac` existe, MCA-389).
- Aucune destruction de cluster, aucune suppression de PVC sans autorisation explicite, aucune modification de `.local/backups/forgejo-dump.zip`, aucune lecture de secret.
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

### 2.2 Outils tiers épinglés, kit hors ligne multi-architectures (`arm64` + `amd64`) et câblage atomique

- **Séparation acquisition vs exécution hors ligne** :
  - Avant tout gel (en **L0**), consigner pour **chaque** binaire, base OCI, pack de règles, bundle et jeu de schémas : version exacte (aucune mention « dernière » ni « ou ultérieure »), architecture (`linux/arm64` et `linux/amd64`), URL HTTPS officielle, méthode de vérification de provenance amont (fichier `checksums.txt` / signature Cosign / digest OCI officiel), licence exacte (avec notices conservées) et somme SHA-256 vérifiée.
  - Réutiliser le format de catalogue d'acquisition (`config/downloads.txt` pour les artefacts téléchargés, catalogues d'images versionnés sous `code/images/` avec digests OCI de l'index **et** des manifestes par architecture) ; ne jamais confondre `images.txt` généré dans `.local/offline-images/` avec une provenance amont.
- **Outils qualifiés en L0 et épinglés en L3b** :
  1. **Biome `v2.6.10`** — Rust, MIT/Apache-2.0, binaires `linux-arm64-musl`/`linux-arm64` et `linux-x64-musl`/`linux-x64` (vérifier la compatibilité libc sur les 3 images de base en L0). Rôle : **bugs JS/TS** (`lint/correctness/*` stables dont `useIsNan`, zéro règle `nursery`, zéro style/formatage). Configuration plateforme immuable (`/etc/mca-quality/biome.json`).
  2. **Bearer CLI `v2.1.3`** + **`bearer-rules` `v0.48.4`** — Go, ELv2 (notices conservées), binaires officiels `linux_arm64` et `linux_amd64`. Rôle : **SAST sécurité** (OWASP/CWE). Exécution 100 % hors ligne : `--disable-version-check --disable-default-rules --external-rule-dir /etc/mca-quality/bearer-rules`.
     - **Repli qualifié** : si Bearer échoue à un critère GO de L0, qualifier **Opengrep `v2.1.0`** (OCaml 5 sans Python, LGPL-2.1) uniquement avec un pack de règles versionné à licence compatible et provenance vérifiée, puis **s'arrêter pour arbitrage utilisateur** avant L3b.
  3. **Trivy `v0.77.0`** — Go, Apache-2.0, binaires officiels GitHub Releases `aquasecurity/trivy` `Linux-ARM64` et `Linux-64bit` + bundle `trivy-checks` versionné en L0 (jamais `0.69.4`–`0.69.6`, jamais `get.trivy.dev`, suite à `CVE-2026-33634`, provenance vérifiée avant épinglage). Rôle : `trivy config` (`--skip-check-update --offline-scan --skip-version-check --disable-telemetry`) et génération **SBOM CycloneDX** (zéro `trivy-db`).
  4. **Kubeconform** (version exacte figée en L0, ex. `v0.6.7` ou dernière stable vérifiée) — Go, Apache-2.0, binaires `linux-arm64` et `linux-amd64` + schémas OpenAPI JSON Kubernetes correspondant à K3s `v1.37` + schémas CRD utilisés (`argoproj.io/v1alpha1` Application/ApplicationSet, `gateway.networking.k8s.io/v1` HTTPRoute) embarqués dans `/etc/mca-quality/k8s-schemas/` (`-schema-location` local, `-strict -summary`).
- **Images produites et partage exact CI ↔ workers** :
  - **`local/mca-quality-tools`** : base OCI épinglée par digest `sha256:` (compatibilité vérifiée en L0), contenant `mca-ci-step`, `Biome`, `Bearer` + `bearer-rules`, `Trivy` + `trivy-checks`, `Kubeconform` + schémas locaux, configurations plateforme `/etc/mca-quality/` et fichier `/etc/mca-quality/policy.digest` (SHA-256 déterministe des versions d'outils, règles et configuration).
  - **`local/mca-worker-repair`** (`python:3.12-bookworm`) **ET** **`local/mca-worker-ui`** (`playwright:v1.64.0-noble`) : les deux images de réparation (obligatoire car `code/internal/controller/workers.go:520-523` lance `mca-worker-repair` dans `ui_runner` dès qu'un bloc `ui` existe) embarquent **`mca-ci-step`**, exactement les mêmes binaires `Biome` + `Bearer`, les mêmes règles, la même configuration `/etc/mca-quality/` et le même `/etc/mca-quality/policy.digest`.
- **Chaîne multi-arch sans écrasement** (`code/cmd/mca-build/images.go:150,184,210`, `code/internal/platform/ops/offline.go:853-870`, `code/internal/platform/day0/verify_images.go:104-116,145`) :
  - Lever le codage en dur `linux/arm64` dans `mca-build` (ajouter `-image-arch` défaut `arm64`, acceptant `arm64` ou `amd64`) et dans `verify_images.go` (utiliser `cfg.Platform.imageArchitecture()`).
  - Séparer les kits hors ligne par architecture (`.local/offline-images/` conservé par défaut pour l'architecture hôte ou sous-dossier/profil dédié `.local/offline-images-<arch>/` pour le kit croisé `amd64` destiné à `miniserver`) afin que deux préparations ne s'écrasent jamais, chacune gardant ses propres `images.txt`, `versions.lock`, `SHA256SUMS` et contrôles ELF/OCI.
- **Câblage atomique de toute image locale `MCA_IMAGE_*`** :
  - Tout ajout (`MCA_IMAGE_QUALITY_TOOLS` en L3b) ou retrait (`MCA_IMAGE_SONAR_SCANNER` en L8a) est modifié **dans un même bloc atomique** dans : `code/internal/core/pipelines.go:21-36` (`localImageVars`), `code/internal/core/paths.go:196-219` (`RequireLocalImages`), `code/gitops/infra-gitops/mca/services/values.yaml:8`, `code/gitops/infra-gitops/mca/services/templates/controller.yaml:60-65`, `code/internal/platform/day0/install.go:957-959`, `code/internal/platform/day0/verify.go:684` et `code/internal/platform/ops/offline.go:115-170`.

### 2.3 Porte qualité CI standard (`10.1`), intégrité et escalade (`11.1`)

- **Placement et exécution de confiance (`code/internal/core/pipelines.go:209-249`)** :
  - Exécuter **une seule étape `quality-gate`** (image `LocalImage("quality_tools")`) **immédiatement après `security-gate` et avant `install` / `regression`** (donc avant toute commande contrôlée par le dépôt candidat).
  - L'étape copie la liste exacte des fichiers suivis (`git ls-files -z` au SHA candidat) dans un répertoire de travail isolé en lecture seule, filtre selon le périmètre déclaré (`sources` / `exclusions` du contrat plateforme), n'utilise **que** `/etc/mca-quality/` (les fichiers `biome.json`, `.bearer.yml`, `.trivyignore` du dépôt candidat ne sont jamais copiés ni lus : ils sont inertes et ignorés).
  - **Preuve authentifiée avant `install`** : `mca-ci-step quality-gate` envoie directement son rapport structuré et son verdict brut au contrôleur (`POST /api/quality-gate` avec `MCA_TOKEN`, dépôt, PR, SHA complet, numéro de pipeline, `policy_digest`, `scope_digest`, nombre de fichiers attendus vs analysés, constats détaillés) **avant** la fin de l'étape. Les fichiers posés dans `.mca/` ne servent qu'à la lecture humaine et ne font jamais foi côté contrôleur.
- **Couverture complète des fichiers attendus** :
  - Si des fichiers du langage ciblé existent dans le périmètre déclaré mais que l'un est ignoré silencieusement (limite de taille/parseur), illisible ou que 0 fichier est analysé → verdict brut **`unavailable`** (jamais `pass`).
  - Cas explicites documentés et testés : fichiers hors langage (ignorés légitimement), liens symboliques sortants (refusés), périmètre déclaré vide sans fichier analysable (`unavailable`).
- **Anti-contournement (PR humaines ET patches IA)** :
  - Étendre `NeutralizePatterns` (`code/internal/core/diff.go:26-35`) sur les diffs IA **et** exécuter dans `mca-ci-step quality-gate` un analyseur lexical de commentaires JS/TS/Dockerfile/YAML (distinguant une directive effective en commentaire d'une chaîne littérale dans un test ou de la documentation) sur tous les fichiers du périmètre pour : `// NOSONAR`, `biome-ignore`, `bearer:disable`, `bearer.ignore`, `nosemgrep`, `nosem`, `trivy:ignore`.
  - Toute directive de suppression détectée produit `raw = "integrity_violation"` → verdict contrôleur `integrity_violation` (HTTP `409`), escalade immédiate, **jamais** tolérée par `security-first` (`business-rules.md:137`).
- **Modèle de données sans redondance (`code/internal/store/state.go:1043-1073`)** :
  - Conserver `QualityResult.Verdict` (`pass` | `fail` | `degraded` | `unanalyzed` | `integrity_violation` | `unknown` | `skipped`) et `QualityResult.Raw` (`pass` | `fail` | `integrity_violation` | `unavailable`), sans ajouter de champ `Status` doublon.
  - Ajouter sur `QualityResult` : `PipelineNumber int64`, `PolicyDigest string`, `ScopeDigest string`, `ExpectedFiles int`, `AnalyzedFiles int`.
  - Ajouter sur `QualityIssue` (`state.go:1044-1051`) : `Category string` (`bug` | `security_critical` | `security` | `info`) et `Engine string` (`biome` | `bearer` | `opengrep`).
- **Validation contrôleur (`routes_ci.go`, `candidate_result.go`, `promote.go`, `workers.go`)** :
  - `qualityGate` vérifie dépôt, PR ouverte, `headSHA == sha`, `pipeline == activePipeline` et `policy_digest == expectedPolicyDigest` (calculé/fourni par la plateforme). Toute réponse tardive ou doublon divergent d'un ancien pipeline est rejetée sans écraser un verdict plus récent.
  - `validatedConditions` (`candidate_result.go:654-740`) vérifie `q.SHA == sha && q.PipelineNumber == pipeline && q.PolicyDigest == expectedPolicyDigest` **et** l'étape Woodpecker `quality-gate == success`, ainsi que `install` et `regression == success` (ainsi une tolérance accordée en amont de `regression` ne permet jamais de fusionner avec des tests unitaires rouges).
  - **Escalade `11.1`** : une table fermée et versionnée (figée à l'issue de L0) classe chaque règle SAST bloquante en `security_critical` (injection de commande, injection SQL/NoSQL, exécution de code arbitraire `eval`, traversée de chemin, XSS critique) vs `security` (bloquant en mode strict, traité avec la règle ci-dessous en `security-first` : seuls les constats `bug` — et `security` non critiques explicitement listés si qualifiés — sont éligibles à `degraded` ; **tout constat `security_critical` interdit `degraded` et `quality-waived`** dans `decideQuality`, `repairFailed`, `no_patch`, plafond de tentatives et relance → escalade immédiate selon la décision actée **`13.1`**).
  - **Politique de dette (`promote.go:461-482`)** : enregistrer `ScopeDigest` et `PolicyDigest` avec la dette ; ne solder `QualityDebt[projName]` que sur `Verdict == "pass"` avec périmètre comparable (`ScopeDigest` non rétréci) et jamais sur `disabled`, `skipped`, `unavailable` ou `unanalyzed`.

### 2.4 Rejeu local exact dans les deux workers IA (`code/internal/worker/`, `code/internal/controller/workers.go`)

- Transmettre le bloc `Quality` effectif (`enabled`, `sources`, `exclusions`, `policy_digest`) dans le `JobSpec` envoyé au worker (`code/internal/controller/workers.go:423-445`).
- Remplacer dans `BuildRepairPrompt` (`code/internal/worker/common.go:419-425`) la mention « SonarQube n'est PAS exécutable » par la commande locale exacte **`mca-ci-step quality-check --local`** (disponible dans `local/mca-worker-repair` **et** `local/mca-worker-ui`).
- À l'**étape 9 de `RunRepair`** (`code/internal/worker/repair.go:538-592`), après le rejeu de `contract.Test` (et `mca-ui-test` si requis), exécuter `mca-ci-step quality-check --local` sur **l'arbre de travail exact correspondant au diff proposé** (fichiers modifiés **et** fichiers ajoutés inclus, jamais sur le seul `HEAD` non modifié) :
  - code 0 → poursuivre vers `CollectRepairDiff` (étape 10) ;
  - défaut de code persistant → `RepairReport{Status: "no_patch", Reason: "Échec du contrôle qualité local"}` (le patch défectueux n'est pas envoyé) ;
  - violation d'intégrité (directive de suppression introduite) → `RepairReport{Status: "no_patch", Reason: "Directive de contournement détectée en contrôle local"}` (doublé du contrôle contrôleur sur `NeutralizePatterns`) ;
  - moteur indisponible / timeout / code système (`<0, 70, 126, 127, 137, 143`) → `RepairReport{Status: "infra", ...}`.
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
  - **Déclencheur d'inscription initiale** : `mainVerify` ne mesure rien aujourd'hui ; à l'enregistrement d'une baseline initiale sans PR (ou via le pipeline de référence initiale / première exécution `main` idempotente sur clé `(project, baseline_sha)`), exécuter une unique mesure LCOV de référence pour le commit initial de `main` et l'enregistrer dans le contrôleur.
  - **Sur PR et fusion fast-forward** : l'étape `regression` envoie le résumé et le détail par fichier/ligne (`POST /api/coverage`, déclaratif) au contrôleur ; à la fusion fast-forward (`recordMerge` dans `promote.go:435-485`, y compris sur reprise après redémarrage), le contrôleur promeut directement le rapport du SHA fusionné comme dernière mesure de `main` (si la PR fusionnée est non mesurée, l'état conserve et affiche la dernière mesure valide connue avec son SHA distinct).
  - **Stockage hors purge ordinaire** : `purgeEvidence` (`code/internal/controller/reconcile.go:643-673`) purge tout `mca-evidence*` expiré ; enregistrer la dernière couverture de `main` (global + détail fichier/ligne + SHA) dans un fichier dédié du volume d'état durable (`/var/mca-state/coverage-main/<project>.json` + résumé dans `state.json`, jamais purgé par `purgeEvidence` ni `purgeStateVolume`) et l'exposer via un commentaire PR Forgejo (taux global, delta par rapport à `main`, top fichiers) + endpoint/preuve consultable par fichier et par ligne.
  - Retirer `coverage-main` (`pipelines.go:267-274`) uniquement une fois les tests unitaires de ce cycle et son retour arrière validés.

### 2.6 Contrôles complémentaires CI standard (`12.1`)

- **Séparation exacte des cibles** (le dépôt applicatif `demo-app` ne contient pas ses manifestes K8s, qui vivent dans `apps-gitops` et `infra-gitops`) :
  1. **Sur PR applicative (`RenderCandidatePipeline`)** :
     - **`trivy config`** exécuté hors ligne (`--skip-check-update --offline-scan --skip-version-check --disable-telemetry --config-check /etc/mca-quality/trivy-checks`) dans `quality-gate` sur le `Dockerfile` déclaré par le projet (`project.Dockerfile`). Politique selon la décision actée **`14.1`** : bloquant uniquement sur la courte liste critique qualifiée en L0 (sans faux positif sur `demo-app`), les autres constats publiés en informatif dans le commentaire PR.
     - **SBOM CycloneDX** généré hors ligne par Trivy (`trivy fs --format cyclonedx --skip-db-update --skip-version-check --disable-telemetry --scanners ""` ou commande exacte qualifiée en L0 sans `trivy-db`) sur le dépôt candidat : clairement qualifié d'**inventaire sources/dépendances** (l'inventaire/scan OS de l'image produite relève de **MCA-413**), **100 % informatif** (état `SBOM indisponible` signalé sans jamais bloquer), lié au SHA candidat, au numéro de pipeline et rattaché dans les preuves au digest `sha256:` promu.
  2. **Sur PR GitOps (`infra-check` et `apps-gitops-validate` dans `code/internal/cistep/checks.go:55-155`)** :
     - **`infra-check`** : valider le YAML **rendu** par `helm template` (`mca-root` et `mca-services` avec leurs fichiers de valeurs) via **`kubeconform -strict -summary`** (schémas locaux K3s `v1.37` + CRD `argoproj.io`/`gateway.networking.k8s.io`) **bloquant** sur tout schéma invalide, schéma manquant ou rendu vide, complété par `trivy config` hors ligne sur ces manifestes rendus.
     - **`apps-gitops-validate`** : rendre les overlays Kustomize (embarquer `kustomize` ou `kubectl kustomize` dans `mca-ci-tools` / `mca-quality-tools`, vérifié en L0/L3b) puis valider le YAML **rendu** avec **`kubeconform -strict -summary`** (bloquant) et `trivy config` hors ligne.

### 2.7 Accélération des cycles de développement, de test et de remise à zéro

- **Tests Go `internal/platform/ops` (`A1`, lot L1a)** :
  - Injecter une interface `Runner` (alignée sur `internal/platform/day0`), isoler les mutations d'environnement globales (`reset_teardown.go:63-69`, 26 `t.Setenv("PATH", ...)`) et ressources temporaires partagées, remplacer les scripts `/bin/sh` sur disque par un faux `Runner` en mémoire et activer `t.Parallel()` sans retirer aucun scénario testé.
- **Fabrication `mca-build` (`B3`, lot L1b)** :
  - Conserver les filtres déjà existants `-cmds` et `-targets` (`code/cmd/mca-build/main.go:45-50`) ; paralléliser les compilations via worker pool borné ; collecter tous les résultats avant publication atomique et triée de `MANIFEST.sha256` (préserver les cibles non reconstruites, ne jamais écrire un manifeste valide après échec partiel) ; respecter `GOMODCACHE` et `GOPATH` s'ils sont déjà posés dans l'environnement (repli sur `.local/go-cache` / `.local/go-path`) pour le clone de supervision.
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
  - **Syntaxe CLI unique** : `mca-platform day0 --reload <role>` (avec alias `--reload-controller` conservé pour compatibilité). Rôles supportés en L2 : `controller`, `ci-tools`, `repair-node`, `ui-runner`, `renovate`, `restore` (`quality-tools` ajouté en L3b ; rôles Sonar transitoires retirés en L8a).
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

Créer **`docs/architecture/security.md`** (fonctionnel d'abord, technique ensuite, schéma Mermaid) en veillant à l'exactitude stricte face au code :
1. **Objet et périmètre sécurité de MCA** (preuve de concept MCO/MCS souveraine).
2. **Matrice précise des 4 couches (couvert vs non couvert)** :
   - Couche 1 (code applicatif) : **Couvert** (`Biome` + `Bearer` — ou repli qualifié — sur les langages, règles et exclusions réellement qualifiés en L0, anti-contournement humain + IA, escalade `11.1`).
   - Couche 2 (dépendances applicatives) : **Couvert** (`osv-scanner` sur PR + Renovate avec `mca-osv-refresh` local comme parcours distincts, mode `security-first`, `allowed_vulnerabilities` où la date d'expiration est facultative).
   - Couche 3 (recette conteneur, manifestes GitOps rendus et inventaire) : **Couvert** (`trivy config` sur `Dockerfile` et manifestes rendus + `Kubeconform` sur YAML rendus Helm/Kustomize + SBOM CycloneDX informatif d'inventaire sources/dépendances rattaché au digest promu).
   - Couche 4 (paquets OS et runtimes de l'image produite par Kaniko) : **Non couvert** — angle mort assumé pour éviter `trivy-db` (~1,6 Go) en itération, **suivi dans MCA-413** (`trivy image`).
   - Hors périmètre assumé : scan de secrets dédié (`Gitleaks` en maintenance), opérateurs permanents (`Trivy Operator`, `Kubescape`), scan de licences bloquant, signature matérielle / HSM ; noter que la couverture LCOV reste déclarative.
3. **Défense en profondeur (formulations exactes)** :
   - Signature **Ed25519 de la requête Woodpecker vers l'extension de configuration du contrôleur** (`code/internal/core/signature.go:132-174`), qui génère ensuite le pipeline central ;
   - Authentification distincte du producteur de verdict (`MCA_TOKEN`, rattachement dépôt/PR/SHA/pipeline/`policy_digest`), exécution lecture seule avant `install`/tests, hachage des preuves archivées ;
   - `NetworkPolicy` + `mca-netpol-gate`, périmètre modifiable borné des workers IA, promotion immuable par digest `sha256:`, secrets dans `.local/secrets/` ;
   - Épinglage strict par SHA-256 / digest `sha256:` des nouveaux artefacts qualifiés (leçon `CVE-2026-33634`), en distinguant explicitement les images tierces encore référencées par tag (`osv-scanner`, `kaniko`, `node`) et le fait que `day0 --verify` contrôle encore l'accès Internet (hors ligne intégral suivi par MCA-72).
4. **Choix d'architecture et licences** : sources exactes de chaque licence (MIT/Apache-2.0, ELv2, SSALv1) en distinguant le texte source de l'interprétation retenue par le projet, compatibilité `arm64` / `amd64`.
5. **Contrôles d'exploitation** : ce que vérifient `day0 --verify`, `platform diagnose` et `offline-images --check`.

Aligner dans chaque lot les documents concernés (en particulier les documents lus par le code) : `code/internal/console/commands.toml` + `docs/manuals/commands/all-commands.md`, `docs/architecture/controller.md`, `docs/manuals/administrator/diagnostics.md`, `docs/manuals/administrator/business-rules.md`, `docs/manuals/developer/ai-repair.md`, `docs/architecture/overview.md`, `docs/vision.md`, `README.md`, `README.fr.md` (les éventuelles mises à jour de `AGENTS.md`, `PROJECT_RULES.md` §5, `.claude/rules/checks-and-tests.md` et `.claude/skills/controller-short-cycle` étant reportées sur `main` par le superviseur selon MCA-341).

---

## 3. Découpage en lots ordonnés (L0 à L8b)

Chaque lot tient dans une session d'exécution, laisse `git status --short` et `git log @{u}..` vides sur `mca-411-alleger-et-accelerer`, consigne ses relevés dans `.local/state/mca411-<lot>-notes.txt` et reçoit un `GO` vérifié du superviseur avant le lot suivant.

### Lot L0 — Qualification hors ligne des analyseurs (`arm64` + `amd64`, sans cluster ni reset)

- **Objet** : prouver de façon falsifiable dans Apple `container` (`linux/arm64` ET `linux/amd64` sous Rosetta), **réseau extérieur coupé**, sur les 3 images de base réelles (`alpine:3.19.1`, `python:3.12-bookworm`, `playwright:v1.64.0-noble`), que `Biome v2.6.10`, `Bearer v2.1.3` + `bearer-rules v0.48.4`, `Trivy v0.77.0` (`config` + SBOM) et `Kubeconform` (version exacte figée) satisfont tous les critères GO. **Aucune remise à zéro ni action sur `mca-cluster`.**
- **Corpus reproductible versionné** (commité sur `mca-411-alleger-et-accelerer` sous `code/internal/cistep/testdata/quality-corpus/`, jamais supprimé) :
  1. `code/demo-app/` (témoin sain **SAST/lint uniquement** — séparé de ses dépendances OSV volontairement vulnérables) ;
  2. `ci5-nan-bug.js` (`title === NaN`) + `ci5-nan-fixed.js` (vérifiant que `validateTitle('NaN')` reste accepté) ;
  3. `legacy-out-of-scope.js` (équivalent reproductible de `tests/legacy.js`, hors périmètre modifiable IA) ;
  4. 5 cas SAST JS/TS distincts obligatoires + leurs 5 variantes corrigées + entrées innocentes : **XSS**, **injection SQL/NoSQL**, **injection de commande**, **traversée de chemin**, **exécution arbitraire (`eval`)**, plus **1 cas exploratoire inter-fichiers** (pour mesurer objectivement la limite Bearer OSS vs Opengrep) ;
  5. `Dockerfile.clean` (copie `demo-app`) + `Dockerfile.root-priv` (`USER root` / privilège) ;
  6. Manifestes K8s : rendu valide Helm/Kustomize + manifeste à champ inconnu/invalide + CRD Argo CD / Gateway API.
- **Preuves exigées** :
  - Tableau d'acquisition séparé : version exacte, arch, URL, provenance vérifiée, licence, SHA-256 ;
  - Sonde négative réseau prouvant l'absence d'egress IP **et** DNS dans l'environnement Apple `container` utilisé, cache d'analyse vide ;
  - Compatibilité libc vérifiée sur `alpine:3.19.1`, `python:3.12-bookworm` et `playwright:v1.64.0-noble` ;
  - Matrice par fichier (règle, catégorie `bug`/`security_critical`/`security`/`info`, code retour, faux positifs) + table règle → catégorie prête pour L4a ;
  - Comparaison à périmètre/corpus identique avec SonarQube (temps de scan, pic RAM, détections ; `amd64` explicitement annoté « émulé Rosetta »).
- **Critère GO / NO-GO** :
  - **GO** : tous les outils obligatoires fonctionnent hors ligne sur `arm64` et `amd64` sans fichier manqué ni faux positif bloquant sur les témoins sains, `Biome` bloque `ci5-nan-bug.js` et accepte `ci5-nan-fixed.js`, `Bearer` détecte les 5 familles SAST mono-fichier (le cas inter-fichiers étant documenté comme exploratoire), `Trivy config` + SBOM (sans `trivy-db`) et `Kubeconform` (schémas K3s `v1.37` + CRD) fonctionnent hors ligne.
  - **NO-GO** : si `Bearer` (ou un autre outil obligatoire) échoue → qualifier le repli `Opengrep v2.1.0` (avec provenance et licence vérifiées du pack de règles) puis **arrêt pour arbitrage utilisateur** avant L3b.
- **Retour arrière** : aucun fichier de production ni cluster modifié (uniquement `testdata` sur la branche).

### Lot L1a — Accélération des tests Go `internal/platform/ops` (`A1`)

- **Fichiers visés** : `code/internal/platform/ops/*` (68 fichiers, 26 `t.Setenv("PATH", ...)`, `reset_teardown.go:63-69`).
- **Travaux** : injecter `Runner`, isoler l'environnement/délais/ressources partagées, remplacer les scripts `/bin/sh` temporaires par un faux `Runner` en mémoire, activer `t.Parallel()` sans perdre aucun scénario testé.
- **Contrôles** : `go -C code test -race -count=1 ./internal/platform/ops` (mesure durée avant/après dans `.local/state/mca411-l1a-notes.txt`) + `mca-check --only go-vet,golangci-lint,check-project-rules`.
- **Retour arrière** : réversion des commits du lot.

### Lot L1b — `mca-build` parallélisé, dédoublonnage `mca-worker-ui` (`3.4`) et empreinte (`C2`, `C3`, `C5`)

- **Fichiers visés** : `code/cmd/mca-build/*`, `code/cmd/mca-worker-ui/Dockerfile`, `code/images/mcp/*`, `code/images/mca-browser-check.js`, `code/gitops/infra-gitops/woodpecker/helm-values/woodpecker-values.yaml`, `code/gitops/infra-gitops/woodpecker/resources/cache-for-building-pvc.yaml` (suppression actée `15.2`), `code/internal/platform/ops/platform.go:32`, `code/internal/tools/diagnostichelper/layers.go:1693`, `code/internal/platform/day0/render.go`, nettoyage `.local/test-tmp/`.
- **Travaux** : parallélisation `mca-build` (worker pool borné, manifeste atomique trié préservant les cibles non reconstruites, respect `GOMODCACHE` externe), alignement `playwright-core` (`3.4`) avec test réel Chromium (Test + MCP) + Firefox + WebKit (et repli documenté), désactivation `woodpecker-agent-0` + mise à jour diagnostics, retrait de `cache-for-building-pvc.yaml` (décision `15.2` autorisant la suppression de ce seul PVC `Pending`), désactivation `argocd-dex-server` + `argocd-notifications-controller` dans `RenderArgoCDValues()`, purge `.local/test-tmp/`.
- **Contrôles** : tests `./cmd/mca-build ./internal/platform/day0 ./internal/tools/diagnostichelper`, `mca-build` 3 cibles + `-verify`, build & exécution `mca-browser-check.js` sur les 3 navigateurs dans Apple `container`.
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
- **Contrôles** : `go -C code test -race -count=1 ./internal/core ./internal/store ./internal/cistep` + `mca-check --only go-vet,golangci-lint,check-project-rules`.
- **Retour arrière** : réversion du lot.

### Lot L3b — Kit hors ligne multi-arch (`arm64` + `amd64`), image `local/mca-quality-tools` et câblage atomique

- **Prérequis strict** : GO L0 + GO L3a.
- **Fichiers visés** : `config/downloads.txt`, `code/images/*`, `code/cmd/mca-quality-tools/Dockerfile` (ou `code/images/Dockerfile.quality-tools`), `code/cmd/mca-worker-repair/Dockerfile`, `code/cmd/mca-worker-ui/Dockerfile`, `code/cmd/mca-build/images.go`, `code/internal/core/pipelines.go`, `paths.go`, `code/gitops/infra-gitops/mca/services/values.yaml`, `templates/controller.yaml`, `code/internal/platform/day0/install.go`, `verify.go`, `verify_images.go`, `code/internal/platform/ops/offline.go`, `offline_drift.go`, `code/internal/platform/oci/*`.
- **Travaux** : épinglage SHA-256 des binaires/règles/schémas L0 + notices de licence ; construction `local/mca-quality-tools` et intégration identique (`mca-ci-step` + outils + règles + `policy.digest`) dans `local/mca-worker-repair` **et** `local/mca-worker-ui` ; levée du codage en dur `arm64` et séparation des sorties par architecture ; câblage atomique `MCA_IMAGE_QUALITY_TOOLS` + ajout rôle `quality-tools` dans `--only` et `--reload`.
- **Tests Go écrits d'abord** : sélection d'architecture, empreintes SHA-256 du pack de règles, refus d'archive altérée ou de mauvaise architecture, `RequireLocalImages`.
- **Contrôles** : import et exécution hors ligne dans Apple `container` sur `arm64` et `amd64` (cache vide, réseau coupé prouvé) consignés dans `.local/state/mca411-l3b-notes.txt`.
- **Retour arrière** : retour aux digests, rôles et câblage précédents.

### Lot L4a — Porte qualité CI standard (`10.1`, `11.1`), intégrité et contrat contrôleur

- **Fichiers visés** : `code/internal/core/pipelines.go`, `classify.go`, `diff.go`, `code/internal/cistep/*`, `code/internal/controller/routes_ci.go`, `candidate_result.go`, `promote.go`, `workers.go`, `code/internal/store/state.go`, `docs/architecture/controller.md`.
- **Travaux** : étape unique `quality-gate` après `security-gate` et avant `install`/`regression`, copie lecture seule des fichiers suivis, config plateforme exclusive, envoi authentifié avant `install`, vérification complétude fichiers attendus, anti-contournement humain + IA (commentaire vs chaîne littérale), enrichissement `QualityResult` (`PipelineNumber`, `PolicyDigest`, `ScopeDigest`) + `QualityIssue` (`Category`, `Engine`), escalade `11.1` bloquante simple dans tous les chemins (décision `13.1`), solde de dette uniquement sur `pass` comparable, mise à jour `docs/architecture/controller.md`.
- **Tests Go écrits d'abord** : strict et `security-first` (`bug` vs `security_critical` vs `security`, résultats mixtes), rapport absent/illisible/0 fichier/fichier omis (`unavailable`), directive de contournement en commentaire (humain + IA → `integrity_violation`) vs chaîne littérale innocente (`pass`), fausse preuve candidate, réponse tardive, 2 exécutions même SHA, dette conservée sur `disabled`/`unavailable`/périmètre rétréci, tests unitaires rouges toujours bloquants même après tolérance qualité.
- **Contrôles** : `go -C code test -race -count=1 ./internal/core ./internal/store ./internal/cistep ./internal/controller` + `mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc`.
- **Retour arrière** : réversion du lot.

### Lot L4b — Rejeu local exact dans les deux workers IA (`mca-worker-repair` et `mca-worker-ui`)

- **Fichiers visés** : `code/internal/worker/common.go`, `repair.go`, `worker_test.go`, `code/internal/controller/workers.go`, `code/demo-app/test.js`.
- **Travaux** : transmission du contrat qualité et `policy_digest` dans `JobSpec` ; mise à jour `BuildRepairPrompt` (`mca-ci-step quality-check --local`) ; exécution du contrôle qualité local à l'étape 9 de `RunRepair` sur l'arbre proposé complet (fichiers ajoutés inclus) pour les deux rôles `repair_node` et `ui_runner` ; ajout du test `validateTitle('NaN')` dans `code/demo-app/test.js`.
- **Tests Go écrits d'abord** : boucle simulée complète (`worker_test.go`) couvrant réparation propre, défaut persistant (`no_patch`), violation d'intégrité (`no_patch`), moteur indisponible (`infra`), patch hors périmètre, conservation `'NaN'` littéral, et les deux rôles `repair_node` et `ui_runner`.
- **Contrôles** : `go -C code test -race -count=1 ./internal/worker ./internal/controller` + `node --test code/demo-app/test.js` + `mca-check --only go-vet,golangci-lint,check-project-rules`.
- **Retour arrière** : réversion du lot.

### Lot L5 — Couverture LCOV native en Go (`2.1`)

- **Fichiers visés** : `code/internal/core/pipelines.go`, `code/internal/cistep/*` (`lcov.go`, `lcov_test.go`), `code/internal/controller/routes_ci.go`, `promote.go`, `reconcile.go`, `code/internal/store/state.go`, `code/demo-app/package.json`, `docs/architecture/controller.md`, `docs/manuals/administrator/business-rules.md`.
- **Travaux** : découplage total du SAST ; preuve d'équivalence `demo-app` supprimant la double exécution dans `regression` ; lecteur LCOV pur Go (`DA`, `LF`, `LH`, doublons, `0,0 %` vs `non mesurée`) ; mesure initiale unique à l'inscription (idempotente projet + baseline SHA) ; promotion du rapport fusionné sur fast-forward (y compris après reprise) ; stockage durable hors `purgeEvidence` ; commentaire PR Forgejo + consultation fichier/ligne ; retrait `coverage-main` une fois validé.
- **Tests Go écrits d'abord** : LCOV valide, doublons, vrai `0 %`, absent/vide/invalide, indépendance `build.test`, fusion au même SHA, PR non mesurée conservant la dernière référence `main` avec son SHA, survie à `purgeEvidence`, inscription initiale idempotente.
- **Contrôles** : `go -C code test -race -count=1 ./internal/core ./internal/store ./internal/cistep ./internal/controller` + `mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc`.
- **Retour arrière** : rétablissement de `coverage-main`.

### Lot L6 — Contrôles complémentaires CI standard (`12.1`) : `trivy config`, SBOM CycloneDX et `Kubeconform`

- **Fichiers visés** : `code/internal/core/pipelines.go`, `code/internal/cistep/*`, `code/internal/controller/routes_ci.go`, `code/internal/platform/day0/verify_images.go`.
- **Travaux** : `trivy config` hors ligne sur `Dockerfile` applicatif et manifestes rendus GitOps (décision `14.1` : courte liste critique L0 bloquante, le reste informatif) ; génération SBOM CycloneDX informatif (inventaire sources/dépendances, jamais bloquant, état `SBOM indisponible` géré, lié au SHA/pipeline/digest promu) ; `kubeconform -strict -summary` bloquant sur les YAML **rendus** Helm (`infra-check`) et Kustomize (`apps-gitops-validate`) ; restitution claire dans Forgejo.
- **Tests Go écrits d'abord** : `Dockerfile` sain vs fautif, manifeste Helm/Kustomize rendu valide vs invalide vs rendu vide vs schéma CRD, SBOM généré et non bloquant en échec, exécution 100 % hors ligne (zéro `trivy-db`).
- **Contrôles** : tests ciblés `./internal/core ./internal/cistep ./internal/controller` + essai Apple `container` (`arm64` + `amd64`, réseau coupé) consigné dans `.local/state/mca411-l6-notes.txt`.
- **Retour arrière** : retrait des 3 appels CLI sans impact sur le reste.

### Lot L7 — Recette réelle de bascule et preuve de retour arrière sur `MacStudio2` (avant retrait Sonar)

- **Objet** : prouver de bout en bout sur `MacStudio2` (`mca-cluster`, `mca-cluster-context`, `*.mca.local`) la nouvelle chaîne complète **avant** de retirer SonarQube, avec `fault quality` réversible pour PANNE-3 et preuve réelle de retour arrière **avant** la remise à zéro.
- **Preuves exigées** (appliquer `cluster-health` d'abord ; consigner machine, cluster, commit, digests et durées dans `.local/state/mca411-l7-notes.txt`) :
  1. `mca-platform offline-images --check` = 0 ;
  2. Contrôle préalable `kubectl get pvc -n woodpecker maven-cache` (`Pending`, 0 pod consommateur) avant synchronisation GitOps (décision `15.2`), déploiement via `infra-gitops` (constatant la disparition de ce seul PVC et l'intégrité de tous les autres PVC) et `mca-platform day0 --verify` = 0 ;
  3. **CI-5** (`title === NaN`) : blocage PR → réparation IA avec rejeu local → `validateTitle('NaN')` préservé → préproduction → fusion fast-forward → promotion même digest ;
  4. **CI-6** : refus du pipeline applicatif + contre-preuve humaine distincte de directive `biome-ignore`/`bearer:disable` escaladée ;
  5. **`security-first`** : défaut hors périmètre IA (`legacy-out-of-scope.js`, mode dégradé sur bug + dette) + escalade `11.1` sur faille `security_critical` ;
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
  - Mise à jour complète de `docs/manuals/administrator/business-rules.md`, `diagnostics.md`, `docs/manuals/commands/all-commands.md`, `docs/architecture/controller.md`, `overview.md`, `docs/manuals/developer/ai-repair.md`, `docs/vision.md`, `README.md`, `README.fr.md` (signaler au superviseur les lignes à aligner sur `main` dans `AGENTS.md`, `PROJECT_RULES.md` §5, `.claude/rules/checks-and-tests.md` et `.claude/skills/controller-short-cycle`, MCA-341).
- **Contrôles obligatoires** :
  - `go -C code run ./cmd/mca-console --verify --root "$PWD"` → `EXIT=0` ;
  - `go -C code test -race -count=1 ./internal/console ./internal/tools/diagnostichelper` → `PASS` ;
  - Contrôle d'intégration contre `origin/main` : `git merge-tree --write-tree origin/main HEAD` (zéro conflit) ;
  - `mca-check --all` complet → `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`.
- **Retour arrière** : réversion des commits du lot sur la branche.

### Lot L8b — Bascule réelle sans SonarQube sur `MacStudio2` (retrait explicite des charges, PVC conservés) et mesures finales avant/après

- **Prérequis strict** : GO vérifié du superviseur sur **L8a** + session dédiée ouverte par l'utilisateur (`cluster-health` d'abord).
- **Travaux** :
  1. Reconstruire le kit hors ligne sans SonarQube (`mca-build` + `offline-images`) et vérifier `mca-platform offline-images --check` = 0 ;
  2. Mettre à jour `infra-gitops` et appliquer `helm upgrade argocd ...` (pour désactiver `dex` et `notifications`, C3) ;
  3. **Retrait explicite des charges orphelines SonarQube** (car `sonarqube-app` et `sonarqube-resources` n'avaient aucun `finalizers`) : supprimer/mettre à 0 les StatefulSets/Deployments/Services/HTTPRoute résiduels dans le namespace `sonarqube` **sans jamais supprimer aucun PVC** (les 2 PVC SonarQube/PostgreSQL restent en place pour permettre un retour arrière, leur purge éventuelle relevant d'une décision ultérieure séparée de l'utilisateur) ;
  4. Prouver l'exploitation nominale **sans SonarQube** : `mca-platform day0 --verify` = 0, `mca-platform platform diagnose` propre, cycle complet `mca-platform platform stop` puis `mca-platform platform start` (mesurant le nouveau temps de démarrage pod le plus lent) ;
  5. Relever le tableau complet des indicateurs mesurables avant/après (`design.md` §4) dans `.local/state/mca411-l8b-notes.txt` (machine, cluster, commit exact) et rétablir l'état trouvé du cluster.
- **Retour arrière** : réapplication de la révision GitOps de fin L7 sur les PVC SonarQube conservés.
