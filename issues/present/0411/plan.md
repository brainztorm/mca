# MCA-411 — Spécifications d'implémentation et plan de réalisation

Ce document spécifie l'architecture cible, les contrats, les contrôles de sécurité, les tests et le découpage en lots ordonnés (**L0 à L8**) pour implémenter les décisions actées dans `design.md`. Il est accompagné de `supervision.md` ; conformément aux règles n° 1 à n° 3 d'`AGENTS.md`, ce plan n'est pas un feu vert d'exécution.

---

## 1. Synthèse des décisions actées et invariants

Toutes les décisions d'arbitrage de MCA-411 sont closes (`design.md` §5.1) :

| Décision | Choix retenu | Effet structurant dans ce plan |
|---|---|---|
| **Indicateurs** | Pas d'objectifs chiffrés arbitraires | Comparaison factuelle avant/après sur les indicateurs de `design.md` §4 (référence `7f21cdb`) |
| **1.1** | Retrait complet de SonarQube | Qualification préalable (**L0**), preuve de bascule et retour arrière (**L7**), puis retrait complet (**L8**) |
| **2.1** | Couverture LCOV native en Go | Lecteur LCOV dans `mca-ci-step` (sans serveur ni `octocov`), mesure initiale unique à l'inscription puis réutilisation du rapport de PR fusionnée, distinction « non mesurée » vs `0 %`, informatif non bloquant (**L5**) |
| **3.4** | Image `local/mca-worker-ui` | Conserver les 3 navigateurs officiels (Chromium + Firefox + WebKit, R4 intacte) et supprimer uniquement le second Chromium dupliqué (**L1**) |
| **4.2** | Remise à zéro unique + `fstrim` en Go | Conserver une seule remise à zéro avec `fstrim` systématique, parallélisée et accélérée en Go (`errgroup`) + correctif R15 (**L2**) |
| **5.2** | Concentration dans MCA-411 | Tout reste dans MCA-411 ; seul `trivy image` (`12.2`) fait l'objet de **MCA-413** (`future/`) |
| **6.1 / 7.1** | Go/Rust privilégiés + `arm64` et `amd64` | Compatibilité complète Mac Apple Silicon (`linux/arm64`) et `miniserver` x86 (`linux/amd64`) (**L0, L1, L3**) |
| **9** | Bascule de modules console abandonnée | Aucun framework de modules ni commande console dédiée ; contrat projet standard dans `config/projects.yaml` |
| **10.1** | Analyse CI standard sur périmètre déclaré | Zéro mécanique différentielle custom ; dette conservée jusqu'à résolution effective constatée (**L4**) |
| **11.1** | Escalade failles de code graves en `security-first` | Liste courte de failles critiques escaladées à l'administrateur ; tolérance dégradée maintenue pour les petits bugs fonctionnels (**L4**) |
| **12.1** | `trivy config` + SBOM + `Kubeconform` en CI standard | Zéro `trivy-db`, zéro serveur, digests `sha256:` épinglés (**L6**) ; `trivy image` suivi dans MCA-413 |
| **Sécurité** | Document de référence dédié | Rédaction de `docs/architecture/security.md` (4 couches, couvert/non couvert, fonctionnement et choix) (**L8**) |

Invariants non négociables :
- Dépôt **100 % Go** (`code/`), zéro `.py`/`.sh`/`.rb` suivi dans Git.
- Branche unique d'implémentation **`mca-411-alleger-et-accelerer`** (jamais de code sur `main`, aucune autre branche sans accord, règle n° 6).
- Tests Linux exécutés exclusivement via **Apple `container`** (jamais `container system stop`/`restart` lorsqu'un cluster `kiac` existe, MCA-389).
- Aucune destruction de cluster, de PVC ni modification de `.local/backups/forgejo-dump.zip` sans demande explicite.

---

## 2. Spécifications techniques d'implémentation

### 2.1 Contrat projet et migration (`config/projects.yaml`, `code/internal/core/`)

- **Nouveau bloc de contrat** : remplacer `quality.sonar` par `quality.static_analysis` :
  - `enabled` (`bool`, par défaut `true` si le bloc `quality` est présent sans `enabled`, ou aligné sur l'ancien comportement exact vérifié dans `code/internal/core/contract.go`) ;
  - `sources` (`[]string`, périmètre déclaré) ;
  - `exclusions` (`[]string`, exclusions explicites validées par la plateforme).
- **Compatibilité et migration** :
  - Pendant la transition (L3 → L7), accepter l'ancien bloc `quality.sonar` (cas absent, `true`, `false`, `sources`, `exclusions`) et le normaliser vers la même structure interne.
  - Refuser explicitement à la validation (PR GitOps / `mca-ci-step`) toute configuration contenant à la fois `quality.sonar` et `quality.static_analysis` de façon contradictoire, ou des champs inconnus/invalides.
  - Préserver la lecture de l'historique d'état et de dette existant dans `code/internal/store/state.go`.
- **Console** : aucun écran ni commande de bascule de modules (décision 9) ; mettre à jour uniquement les libellés/diagnostics/vérifications qui citaient SonarQube.

### 2.2 Outils tiers épinglés et kit hors ligne multi-architectures (`arm64` + `amd64`)

Tous les outils tiers ajoutés sont épinglés par **version exacte + somme SHA-256** (et digest OCI `sha256:` pour les images) dans les catalogues de `code/images/` et `config/`, sans jamais appeler un tag mutable ni `get.trivy.dev` en exécution :

1. **Biome (`v2.6.10` ou dernière 2.6.x vérifiée en L0)** — Rust, MIT/Apache-2.0, binaires Linux `arm64` et `amd64` :
   - Rôle : **bugs JS/TS** (`lint/correctness/*` stables dont `useIsNan`, hors `nursery`, formatage et style).
   - Configuration générée et embarquée par la plateforme (`/etc/mca-quality/biome.json`), jamais lue depuis le dépôt candidat.
2. **Bearer CLI (`v2.1.3` vérifié en L0)** — Go, ELv2 (usage interne autorisé, notices conservées), binaires officiels `linux_arm64` et `linux_amd64` :
   - Rôle : **SAST sécurité** (OWASP/CWE).
   - Pack de règles **`bearer-rules` `v0.48.4`** embarqué dans l'image et vérifié par SHA-256 ; exécution strictement hors ligne : `--disable-version-check --disable-default-rules --external-rule-dir /etc/mca-quality/bearer-rules`.
   - **Repli qualifié** : si Bearer échoue à la qualification L0 (détection hors ligne, faux positifs ou flux inter-fichiers critique), basculer la spécification SAST sur **Opengrep `v2.1.0`** (OCaml 5 sans Python, LGPL-2.1) uniquement avec un pack de règles identifié, versionné et compatible licence, soumis à validation superviseur avant L3.
3. **Trivy (`v0.77.0` ou ultérieure vérifiée en L0)** — Go, Apache-2.0, binaires GitHub Releases `linux/arm64` et `linux/amd64` épinglés par SHA-256 (jamais `0.69.4`–`0.69.6`, jamais `get.trivy.dev`, suite à `CVE-2026-33634`) :
   - Rôle : `trivy config` (`Dockerfile` + manifestes Kubernetes) avec bundle `trivy-checks` embarqué hors ligne (`--skip-check-update --offline-scan --skip-version-check --disable-telemetry`), et génération **SBOM CycloneDX** (sans `trivy-db`).
4. **Kubeconform** — Go, Apache-2.0, binaires `linux/arm64` et `linux/amd64` épinglés par SHA-256 + schémas JSON OpenAPI Kubernetes correspondant à K3s `v1.37` embarqués hors ligne (`-schema-location` local, `-strict -summary`).
5. **Chaîne multi-arch (`code/cmd/mca-build/images.go`, `code/internal/platform/ops/offline.go`, `offline_drift.go`, `code/internal/platform/oci/`, `code/internal/platform/day0/verify_images.go`)** :
   - Lever le codage en dur `linux/arm64` partout où l'architecture cible doit être sélectionnable (`arm64` et `amd64` pour `miniserver`), avec empreintes SHA-256 et vérifications ELF distinctes par architecture et rejet explicite d'une archive altérée ou d'architecture erronée.
   - Construire une image dédiée **`local/mca-quality-tools`** (contenant `Biome`, `Bearer` + règles, `Trivy` + checks, `Kubeconform`, configurations plateforme) et partager exactement les mêmes artefacts versionnés dans **`local/mca-worker-repair`** pour garantir l'identité stricte CI ↔ rejeu IA.

### 2.3 Porte qualité CI standard (`10.1`), intégrité et escalade (`11.1`)

- **Placement dans le pipeline (`code/internal/core/pipelines.go`)** :
  - Exécuter l'étape `quality-gate` **après `security-gate` (OSV) et avant `install` / `tests`**, en lecture seule sur les fichiers suivis du SHA exact du commit candidat.
  - Les exécutables, règles, exclusions et fichiers de configuration proviennent exclusivement de l'image de la plateforme ; tout fichier `biome.json`, `.bearer.yml`, `.trivyignore` ou équivalent présent dans le dépôt candidat est ignoré (ou rejeté s'il tente de neutraliser un contrôle).
- **Anti-contournement (humains ET IA)** :
  - Ne pas se limiter à `NeutralizedTests` (`code/internal/core/diff.go`, appelé seulement sur les patches IA dans `workers.go`).
  - Bloquer dans la porte d'intégrité (`mca-ci-step` + contrôleur) pour **tous les auteurs (PR humaine et patch IA)** les directives de suppression non autorisées : `// NOSONAR`, `biome-ignore`, `bearer:disable`, `nosemgrep`, `trivy:ignore`, ainsi que l'altération des fichiers de configuration/exclusion. Violation détectée → statut `integrity_violation`, escalade immédiate.
- **Contrat de verdict (`store.QualityResult`, `routes_ci.go`, `candidate_result.go`, `promote.go`)** :
  - Réutiliser `store.QualityResult` (`rule`, `file`, `line`, `severity`, `message`) et ajouter :
    - `pipeline_number` (vérifié côté contrôleur dans `qualityGate` et `validatedConditions`, pas seulement le SHA) ;
    - `policy_digest` (empreinte SHA-256 combinée des versions d'outils, règles et configuration) ;
    - `category` (`bug` | `security_critical` | `security` | `info`) ;
    - `status` (`pass` | `code_defect` | `integrity_violation` | `unavailable` | `disabled`).
  - Distinguer :
    - `pass` : analyse effectuée sur au moins un fichier attendu, zéro constat bloquant ;
    - `code_defect` : constats bloquants trouvés (déclenche la réparation IA si autorisé) ;
    - `integrity_violation` : tentative de contournement / preuve incohérente (escalade, jamais de dérogation) ;
    - `unavailable` : outil en erreur, rapport absent/illisible/partiel, ou 0 fichier analysé alors que du code déclaré est présent (bloquant en mode strict ; relances puis visibilité `degraded`/`unanalyzed` selon politique) ;
    - `disabled` : analyse désactivée par le contrat du projet.
- **Escalade failles de code graves (`11.1`)** :
  - Liste courte, fermée et versionnée de règles SAST critiques (`security_critical`) : injection de commande, injection SQL/NoSQL, exécution de code arbitraire (`eval`/code injection), traversée de chemin (`path traversal`), XSS critique.
  - Sur une PR `security-first` dont OSV confirme qu'elle retire une faille de dépendance et où les tests passent :
    - s'il ne reste que des constats `bug` (non réparés après `MAX_FIX_ATTEMPTS`) → dérogation `quality-waived` conservée + dette inscrite ;
    - s'il reste au moins un constat `security_critical` → **pas de promotion automatique dégradée** : escalade explicite à l'administrateur dans Forgejo (dérogation manuelle explicite sur le SHA possible si l'administrateur assume).
- **Politique de dette (`promote.go`)** :
  - Ne jamais effacer la dette qualité existante quand le statut qualité est `disabled` ou `unavailable`. La dette n'est soldée que sur un `pass` complet comparable constatant la résolution effective.

### 2.4 Rejeu local dans le worker IA (`code/internal/worker/`, `code/internal/controller/workers.go`)

- Embarquer les mêmes binaires/règles `Biome` + `Bearer` (et empreinte `policy_digest`) dans `local/mca-worker-repair` (et si besoin `local/mca-worker-ui` si le contrat y accède).
- Supprimer dans `BuildRepairPrompt` (`code/internal/worker/common.go`) la consigne « SonarQube n'est PAS exécutable dans cet environnement » et fournir la commande exacte de rejeu local `mca-ci-step quality-check --local` (exécutée en lecture seule sur le workspace du worker).
- Avant de soumettre un patch, le worker rejoue obligatoirement les tests unitaires **et** le contrôle qualité local ; un patch encore défectueux est corrigé dans la boucle ou rejeté avant envoi au contrôleur.
- Préserver la vérification fonctionnelle sur CI-5 : dans `code/demo-app/lib.js`, `validateTitle` doit continuer à accepter le titre littéral `'NaN'` tout en faisant disparaître le diagnostic `useIsNan`.

### 2.5 Couverture LCOV native en Go (`2.1`)

- Implémenter un parseur LCOV pur Go dans `code/internal/cistep/` (aucun outil externe, pas d'`octocov`) :
  - Calcul des lignes instrumentées (`LF`) et couvertes (`LH`) globales et par fichier ; gestion des entrées dupliquées par fichier ; distinction stricte entre :
    - rapport valide avec `LF > 0, LH == 0` → **`0,0 %`** ;
    - rapport absent, vide (`LF == 0`) ou corrompu → **`non mesurée`** (jamais `0 %`).
  - Complètement indépendant du verdict de `build.test` (un échec de couverture reste informatif et ne fait jamais échouer les tests).
- **Cycle de vie `2.1`** :
  - À l'inscription initiale d'un projet sans PR préalable (`mainVerify` / référence initiale), exécuter une mesure unique de couverture pour le commit initial de `main`.
  - À chaque PR : produire le rapport LCOV dans l'étape `tests` (après vérification que la même suite de tests tourne sur `demo-app` entre `npm test` et la commande de couverture). Lors de la fusion fast-forward vers `main`, réutiliser directement le rapport du SHA fusionné pour mettre à jour la couverture de `main` sans relancer `coverage-main`.
  - Conserver durablement la dernière mesure de `main` (avec son SHA et le détail par fichier/ligne) même après expiration/purge des preuves de PR.
  - Restitution : tableau résumé (taux global + delta éventuel + top fichiers) dans le commentaire PR Forgejo et rapport détaillé consultable en preuve.

### 2.6 Contrôles complémentaires CI standard (`12.1`)

- **Analyse statique conteneur & manifestes (`trivy config`)** :
  - Exécutée dans le pipeline PR sur le `Dockerfile` déclaré et les manifestes Kubernetes du projet, avec `--skip-check-update --offline-scan --skip-version-check --disable-telemetry` (zéro `trivy-db`, zéro accès réseau).
  - Règles critiques `Dockerfile`/K8s (ex. `USER root`, privilèges élevés) qualifiées en L0 ; les autres constats sont remontés en informatif dans le commentaire PR et les preuves.
- **Validation des schémas Kubernetes (`Kubeconform`)** :
  - Exécutée en mode `-strict -summary` avec schémas OpenAPI locaux sur les manifestes Kubernetes/Helm produits par la PR/GitOps avant Argo CD.
- **SBOM CycloneDX informatif** :
  - Généré par Trivy en format CycloneDX JSON (sans `trivy-db`, jamais bloquant) et archivé dans les preuves Forgejo associées au digest `sha256:` promu.
- **Hors périmètre MCA-411** : `trivy image` et `trivy-db` sont exclus et portés par **MCA-413**.

### 2.7 Accélération des cycles de développement, de test et de remise à zéro

- **Tests Go (`A1`)** : introduire une interface `Runner` injectable dans `code/internal/platform/ops` (sur le modèle de `internal/platform/day0`), remplacer les scripts `/bin/sh` temporaires + `t.Setenv("PATH", ...)` dans les tests unitaires par un faux `Runner` en mémoire et activer `t.Parallel()` sans perdre aucun scénario testé.
- **Fabrication (`B3`)** : paralléliser la compilation des 15 binaires × 3 cibles dans `code/cmd/mca-build` (worker pool borné), tout en ajoutant des filtres rapides (`-cmds`, `-targets`) pour la boucle locale ; `darwin/arm64`, `linux/arm64` et `linux/amd64` restent compilés par défaut.
- **Cycle court multi-rôles (`B1`, `B2`)** :
  - Étendre `mca-platform offline-images --only` à tous les rôles locaux (`controller`, `ci-tools`, `repair-node`, `ui`, `renovate`, `quality-tools`).
  - Supprimer le double/triple hachage complet des 5,8 Go : mettre à jour uniquement l'entrée du `.tar` reconstruit dans `SHA256SUMS` et ne vérifier que l'archive touchée en mode `--only` (la passe complète reste dans `offline-images --check`).
  - Ne plus exécuter `container builder stop` à chaque cycle court.
  - Créer une commande unique de boucle dev (ex. `mca-platform dev reload <role>` ou `mca-platform day0 --reload <role>`) qui compile le binaire Linux cible, reconstruit l'image, met à jour son archive, la charge dans `kiac`, met à jour la référence d'image (corrigeant le piège `src-<hash>`) par simple commit GitOps ou patch contrôlé sans détruire/recréer `infra-gitops`, et attend `Ready`.
- **`day0 --verify` (`B4`)** :
  - Paralléliser les 3 sondes K8s indépendantes (`verify-registre`, `verify-isolation`, `verify-ia`).
  - Remplacer le réexport complet `container image save` (~2,1 Go vers `/tmp`) dans `storeMatchesArchive` (`verify_images.go`) par une comparaison de digest OCI/manifeste sans export massif.
  - Ajouter `mca-platform day0 --verify --quick` (contrôles rapides d'itération ; `--verify` complet sans option reste inchangé et exigé en validation).
- **Empreinte plateforme (`C1`–`C5`, décision `3.4`)** :
  - `code/cmd/mca-worker-ui/Dockerfile` et lockfiles `code/images/` : aligner `playwright-core` entre `@playwright/test` et `@playwright/mcp` pour supprimer uniquement le second Chromium en double tout en gardant Chromium + Firefox + WebKit officiels.
  - Supprimer l'agent redondant `woodpecker/woodpecker-agent-0` et le PVC `Pending` `woodpecker/maven-cache`.
  - Désactiver `argocd-dex-server` et `argocd-notifications-controller` dans `RenderArgoCDValues()`.
  - Ne pas charger dans les nœuds K3s les images de base de build (`renovate`, `python`, base `playwright`) qui ne tournent jamais en pod.
  - Nettoyer `.local/test-tmp/` et purger les dossiers temporaires obsolètes.
- **Ergonomie PR & remise à zéro (`D1`–`D4`, décision `4.2` + correctif R15)** :
  - Ajouter `--watch` sur `mca-platform projects test-pr` (suivi automatique pipeline, tentatives IA, verdict final et chronométrage).
  - Raccourcir les périodes de scrutation configurables sur le banc de test si pertinent sans casser la stabilité, et supprimer les relances redondantes post-fusion (`sonar-main`, `coverage-main` remplacé par L5).
  - Paralléliser en Go (`errgroup`) les opérations indépendantes de `runInternalStopResetBody` (`code/internal/platform/ops/internal_reset.go`) et exécuter `fstrim` en parallèle sur les nœuds (`RunTrimNodes`), en conservant `fstrim` systématique dans l'unique remise à zéro (`reset reset` / `stop-and-reset`).
  - **Correctif R15** (`internal_reset.go`, `internal_reset_steps.go`) : exécuter `preuvesSupprimer` **avant** `recetteVerifierVierge`, limiter strictement la purge des paquets `mca-evidence-*` aux projets de recette (protéger `ci-admin/mca`, les preuves durables d'autres projets et les caches) et propager toutes les erreurs.

### 2.8 Document de référence sécurité (`docs/architecture/security.md`) et documentation

Créer **`docs/architecture/security.md`** structuré fonctionnellement d'abord, puis techniquement, avec schéma Mermaid de la chaîne de contrôle :
1. **Objet et périmètre de sécurité de MCA** (preuve de concept MCO/MCS mono-plateforme souveraine).
2. **Matrice précise des 4 couches (couvert vs non couvert)** :
   - Couche 1 (code applicatif) : **Couvert** (`Biome` + `Bearer`, liste courte de règles bloquantes, anti-contournement humain + IA, escalade failles critiques `11.1`).
   - Couche 2 (dépendances applicatives) : **Couvert** (`osv-scanner` + Renovate + `mca-osv-refresh`, mode `security-first`, exceptions datées `allowed_vulnerabilities`).
   - Couche 3 (recette conteneur, manifestes Kubernetes et inventaire) : **Couvert** (`trivy config` + `Kubeconform` + SBOM CycloneDX informatif archivé par digest `sha256:`).
   - Couche 4 (paquets OS et runtimes de l'image produite par Kaniko) : **Non couvert à ce stade** — angle mort assumé (ex. `Debian`/`Alpine`, `openssl`, `glibc`, runtime `node`) pour éviter la base `trivy-db` (~1,6 Go) en itération, **suivi dans MCA-413** (`trivy image`).
   - Autres éléments explicitement hors périmètre (avec justification) : scan de secrets dédié (`Gitleaks` en maintenance, risque de bruit en construction ; contrôles `check-project-rules` sur `docs/`/`issues/` et règles Bearer conservés), opérateurs permanents en cluster (`Trivy Operator`, `Kubescape`), scan de licences bloquant, signature matérielle / HSM.
3. **Défense en profondeur de la plateforme** : pipeline imposé signé Ed25519, exécution lecture seule avant `install`/tests, `NetworkPolicy` + `mca-netpol-gate`, isolation des workers IA et périmètre modifiable borné par acteur, promotion immuable par digest `sha256:`, gestion des secrets (`.local/secrets/`, jamais dans Git), épinglage strict des binaires/images par `sha256:` (leçon `CVE-2026-33634`).
4. **Règles de décision et choix d'architecture retenus** : pourquoi le retrait de SonarQube (RAM, latence, pas de rejeu IA, licence `SSALv1`), pourquoi le duo Go/Rust, arbitrage `11.1`, gestion de la dette jusqu'à résolution réelle, compatibilité `arm64`/`amd64`.
5. **Contrôles d'exploitation** : ce que vérifient `day0 --verify`, `platform diagnose` et `offline-images --check`.

Mettre à jour dans les lots concernés les documents existants, en particulier ceux lus par le code :
- `docs/manuals/commands/all-commands.md` + `code/internal/console/commands.toml` ;
- `docs/architecture/controller.md` ;
- `docs/manuals/administrator/diagnostics.md` ;
- `docs/manuals/administrator/business-rules.md`, `docs/manuals/developer/ai-repair.md`, `docs/architecture/overview.md`, `docs/vision.md`, `PROJECT_RULES.md` §5.

---

## 3. Découpage en lots ordonnés (L0 à L8)

Chaque lot se termine dans un état vérifiable (commits propres sur `mca-411-alleger-et-accelerer`, tests ciblés verts, relevés écrits dans `.local/state/mca411-<lot>-notes.txt` puis synthétisés dans `comments.md`).

### Lot L0 — Qualification hors ligne des analyseurs et mesure de référence `reset`

- **Objet** : prouver objectivement dans Apple `container` (`linux/arm64` et `linux/amd64`), **réseau extérieur coupé**, que `Biome` + `Bearer` (avec règles `v0.48.4`), `Trivy` (`config` + SBOM) et `Kubeconform` satisfont les critères fonctionnels avant toute modification du code MCA ; relever également le chronométrage jalon par jalon de `mca-platform reset reset` (référence manquante dans `design.md` §4).
- **Corpus reproductible temporaire (Go / fixtures dans `/tmp` ou paquet de qualification)** :
  1. `code/demo-app/` sain (témoin zéro faux positif) ;
  2. Injection CI-5 `title === NaN` dans `lib.js` + vérification de la variante corrigée acceptant le titre littéral `'NaN'` ;
  3. Cas `tests/legacy.js` (fichier analysé hors périmètre worker) ;
  4. Cas historique `demo-vuln` (OSV) ;
  5. 4 failles JS/TS représentatives (XSS, injection SQL/commande, traversée de chemin, évaluation arbitraire) + leurs 4 variantes corrigées + entrées innocentes + 1 trajet entre 2 fichiers ;
  6. `Dockerfile` sain (`demo-app`) + `Dockerfile` fautif (`USER root` / privilège) + manifeste K8s valide et invalide.
- **Critère GO / NO-GO** :
  - **GO** : `Biome` détecte `title === NaN` sans bloquer `demo-app` sain ; `Bearer` (cache vide, réseau coupé, `arm64` + `amd64`) détecte les failles plantées cœur sans faux positif sur les témoins sains ; `Trivy config` + SBOM et `Kubeconform` fonctionnent hors ligne sur les deux architectures ; comparaison factuelle durée / pic RAM / détections consignée face à SonarQube.
  - **NO-GO** : si `Bearer` échoue hors ligne ou manque un cas cœur → qualifier immédiatement le repli `Opengrep v2.1.0` (avec provenance/licence du pack de règles) et soumettre à arbitrage avant L3.
- **Retour arrière** : aucun fichier de production modifié à ce lot.

### Lot L1 — Accélération tests Go, `mca-build` multi-arch et nettoyage d'empreinte

- **Fichiers visés** : `code/internal/platform/ops/*` (`Runner` + `t.Parallel()`), `code/cmd/mca-build/*`, `code/cmd/mca-worker-ui/Dockerfile`, `code/images/*`, `code/gitops/infra-gitops/woodpecker/*`, `code/internal/platform/day0/render.go` (`RenderArgoCDValues`), nettoyage `.local/test-tmp/`.
- **Travaux** : `A1`, `B3`, `C1` (`3.4` : 3 navigateurs officiels, 1 seul Chromium), `C2` (retrait `woodpecker-agent-0` + PVC `maven-cache`), `C3` (désactivation `argocd-dex-server` + `argocd-notifications-controller`), `C5`.
- **Contrôles** : `go test -race -count=1 ./internal/platform/ops` (mesure durée avant/après), `mca-build` 3 cibles + `-verify`, inspection image `local/mca-worker-ui` (3 navigateurs présents, 1 seul Chromium).
- **Retour arrière** : réversion des commits du lot sur la branche.

### Lot L2 — Cycle court multi-rôles, `offline-images`, `day0 --verify`, `test-pr --watch` et remise à zéro `4.2` + R15

- **Fichiers visés** : `code/internal/platform/ops/offline.go`, `offline_drift.go`, `ops_modes.go`, `reload_cache.go`, `internal_reset.go`, `internal_reset_steps.go`, `code/internal/platform/day0/verify*.go`, `code/internal/platform/projects/test_pr.go`, `code/internal/console/commands.toml`, `docs/manuals/commands/all-commands.md`, `docs/manuals/administrator/controller-short-cycle.md`.
- **Travaux** : `B1`, `B2`, `B4` (parallélisation sondes + `--quick` + comparaison digest sans réexport), `C4`, `D1` (`--watch`), `D4` (`4.2` : parallélisation Go + `fstrim` parallèle) et **correctif R15** (ordre `preuvesSupprimer` avant `recetteVerifierVierge`, filtrage strict aux projets de recette, propagation d'erreur).
- **Tests Go écrits d'abord** : ordre R15, protection `ci-admin/mca` et preuves hors recette, propagation d'erreur, comparaison digest sans export, `--only` multi-rôles, `--watch`.
- **Contrôles** : tests ciblés `./internal/platform/...` + `./internal/console` + `mca-console --verify` + chronométrage réel `day0 --verify` et `reset reset` (jalons).
- **Retour arrière** : réversion du lot ; aucune modification de données persistantes.

### Lot L3 — Contrat projet (`quality.static_analysis`) et kit hors ligne multi-arch (`arm64` + `amd64`)

- **Fichiers visés** : `code/internal/core/contract.go`, `types.go`, `code/internal/store/state.go`, `code/internal/cistep/checks.go`, `config/projects.yaml`, `code/images/*`, `code/cmd/mca-build/images.go`, `code/internal/platform/ops/offline.go`, `code/internal/platform/oci/*`, `code/internal/platform/day0/verify_images.go`.
- **Travaux** : migration contrat (`quality.sonar` → `quality.static_analysis`, rejet conflit, lecture dette/état historique), ajout image `local/mca-quality-tools` (binaires + règles épinglés SHA-256) et partage des versions dans `local/mca-worker-repair`, support complet sélection architecture `arm64` / `amd64`.
- **Tests Go écrits d'abord** : contrat absent/vrai/faux/exclusions/conflit, empreintes règles, refus archive altérée ou architecture erronée.
- **Contrôles** : import et exécution hors ligne dans Apple `container` sur `arm64` et `amd64` à cache vide, réseau coupé.
- **Retour arrière** : retour au contrat et digests d'images précédents.

### Lot L4 — Porte qualité CI standard (`10.1`, `11.1`), intégrité et rejeu local IA

- **Fichiers visés** : `code/internal/core/pipelines.go`, `classify.go`, `diff.go`, `code/internal/cistep/*`, `code/internal/controller/routes_ci.go`, `candidate_result.go`, `promote.go`, `workers.go`, `code/internal/worker/common.go`, `repair.go`, `worker_test.go`, `docs/architecture/controller.md`.
- **Travaux** :
  - Placement de `quality-gate` après `security-gate` et avant `install`/tests, lecture seule, config plateforme ;
  - Blocage des contournements (humains ET IA) ;
  - Enrichissement `store.QualityResult` (`pipeline_number`, `policy_digest`, `category`, `status`) et rattachement strict côté contrôleur ;
  - Escalade `11.1` sur la courte liste de failles de code graves en mode `security-first` ;
  - Solde de dette uniquement sur `pass` complet comparable ;
  - Rejeu local exact dans `mca-worker-repair` avant soumission du patch (CI-5 conservant `'NaN'` littéral valide).
- **Tests Go écrits d'abord** : strict et `security-first` (`bug` vs `security_critical`), rapport absent/illisible/0 fichier, fausse preuve candidate, contournement humain et IA, réponse tardive, 2 exécutions du même SHA, boucle complète worker simulée (propre, défaut persistant, moteur indisponible, patch hors périmètre).
- **Contrôles** : `go test -race -count=1 ./internal/core ./internal/cistep ./internal/controller ./internal/worker` + `mca-check --only controller-doc`.
- **Retour arrière** : bascule vers l'ancien rendu pipeline/contrôleur compatible.

### Lot L5 — Couverture LCOV native en Go (`2.1`)

- **Fichiers visés** : `code/internal/core/pipelines.go`, `code/internal/cistep/*`, `code/internal/controller/routes_ci.go`, `promote.go`, `code/internal/store/state.go`.
- **Travaux** : lecteur LCOV pur Go, restitution commentaire PR Forgejo + détail fichier/ligne en preuve durable, mesure initiale unique à l'inscription puis réutilisation du rapport de PR fusionnée, distinction « non mesurée » vs `0 %`, vérification d'équivalence de la suite de tests `demo-app` avant retrait de la double exécution `coverage-main`.
- **Tests Go écrits d'abord** : LCOV valide, doublons, vrai `0 %`, absent/vide/invalide, indépendance vis-à-vis de `build.test`, fusion au même SHA, expiration preuve PR avec conservation de la dernière mesure `main`, référence initiale.
- **Contrôles** : tests ciblés verts ; `coverage-main` retiré uniquement une fois la restitution et son retour arrière validés.
- **Retour arrière** : conservation/rétablissement de l'étape `coverage-main`.

### Lot L6 — Contrôles complémentaires CI standard (`12.1`) : `trivy config`, SBOM CycloneDX et `Kubeconform`

- **Fichiers visés** : `code/internal/core/pipelines.go`, `code/internal/cistep/*`, `code/internal/controller/routes_ci.go`, `code/images/*`, `code/internal/platform/day0/verify_images.go`.
- **Travaux** :
  - Intégration `trivy config` hors ligne (`Dockerfile` + manifestes, zéro `trivy-db`, zéro accès réseau) ;
  - Génération SBOM CycloneDX informatif (jamais bloquant) archivé en preuve de release sur le digest `sha256:` ;
  - Validation `Kubeconform` (`-strict -summary`, schémas locaux K3s) des manifestes Kubernetes/Helm ;
  - Restitution claire dans le commentaire PR Forgejo.
- **Tests Go écrits d'abord** : `Dockerfile` sain vs fautif, manifeste K8s valide vs invalide, SBOM généré et non bloquant en cas d'erreur informative, fonctionnement 100 % hors ligne.
- **Contrôles** : tests ciblés + essai dans Apple `container` (`arm64` + `amd64`, réseau coupé).
- **Retour arrière** : retrait des 3 appels CLI de l'étape CI sans impact sur le reste.

### Lot L7 — Recette réelle de bascule et preuve de retour arrière (avant retrait Sonar)

- **Objet** : valider de bout en bout sur `MacStudio2` (cluster `mca-cluster`, contexte `mca-cluster-context`, hôtes `*.mca.local`) la nouvelle chaîne complète **avant** de supprimer SonarQube, et prouver le retour à la révision précédente.
- **Preuves exigées (avec banc, cluster et commit consignés dans `comments.md`, MCA-361)** :
  1. `mca-platform offline-images --check` = 0 ;
  2. Mise à jour par `infra-gitops` et `mca-platform day0 --verify` = 0 ;
  3. Recette **CI-5** (`title === NaN`) : blocage PR → réparation IA avec rejeu local → vérification titre littéral `'NaN'` → préproduction → fusion fast-forward → promotion même digest ;
  4. Recette **CI-6** (intégrité + contre-preuve humaine de contournement `biome-ignore`/`bearer:disable`) ;
  5. PR sécurité sur `tests/legacy.js` (mode dégradé sur bug) + cas d'escalade `11.1` (faille de code grave) ;
  6. Recette **PANNE-3** (analyseur indisponible → diagnostic clair et action de réparation) ;
  7. Recette `mca-platform projects test-pr demo-app --yes --watch` ;
  8. Recette **R15** (`mca-platform reset acceptance` / `reset reset` avec `fstrim`, intégrité des preuves hors recette) ;
  9. Preuve de retour arrière vers la révision précédente avant L8.
- **Retour arrière** : réapplication de la révision GitOps précédente (données Sonar intactes).

### Lot L8 — Retrait complet de SonarQube (`1.1`), documentation sécurité (`docs/architecture/security.md`) et clôture

- **Prérequis strict** : GO vérifié du superviseur sur le lot **L7**.
- **Fichiers visés** :
  - Suppression complète des références SonarQube (`code/gitops/infra-gitops/sonarqube/`, `code/cmd/mca-sonar-gate/`, `code/images/Dockerfile.sonar-scanner`, finalisation, démarrage/arrêt/reset, `day0 --verify`, `platform diagnose`, `commands.toml`, tests) — en testant une installation neuve **et** une mise à niveau depuis 25.1 ; **aucune suppression automatique irréversible de PVC existant** (geste séparé sur demande utilisateur).
  - Rédaction de **`docs/architecture/security.md`** (selon §2.8, avec matrice des 4 couches, angle mort OS/runtime renvoyant vers MCA-413, fonctionnement et choix).
  - Mise à jour complète de `docs/manuals/administrator/business-rules.md`, `docs/manuals/administrator/diagnostics.md`, `docs/manuals/commands/all-commands.md`, `docs/architecture/controller.md`, `docs/architecture/overview.md`, `docs/manuals/developer/ai-repair.md`, `docs/vision.md`, `PROJECT_RULES.md` §5.
- **Contrôles finaux obligatoires** :
  - `go -C code run ./cmd/mca-console --verify --root "$PWD"`
  - `go -C code run ./cmd/mca-check --all` (`EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`)
  - Relevé final de tous les indicateurs mesurables avant/après (`design.md` §4 : RAM pods au repos, taille `.local/offline-images/`, temps de démarrage pod le plus lent, durée `mca-check --all`, durée `day0 --verify`, cycle court, `reset reset`, PR nominale `test-pr --watch`).
- **Retour arrière** : réapplication de la révision GitOps de fin L7 tant que les anciens PVC ne sont pas purgés.
