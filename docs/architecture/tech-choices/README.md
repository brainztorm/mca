# Choix technologiques — Qualité et sécurité du code dans MCA

Ce dossier est le point d'entrée de référence pour les choix d'outils d'analyse du code, des dépendances et de l'infrastructure dans MCA, sur les **six langages cibles** de la plateforme (**JS/TS, Go, Rust, Java, Kotlin, Python**), ainsi que leurs justifications.

> **Vue fonctionnelle d'abord** : comprendre la boucle MCA, les surfaces de risque, les types de contrôles (qualité, SAST, SCA, DAST, SBOM…) et les choix technologiques du projet : [`functional-overview.md`](functional-overview.md).
> **Glossaire général de MCA** : [`../../manuals/glossary.md`](../../manuals/glossary.md) · **Règles de gestion faisant foi** : [`../../manuals/administrator/business-rules.md`](../../manuals/administrator/business-rules.md).

Il sépare explicitement **trois disciplines applicatives distinctes** afin de ne jamais mélanger bugs de code, failles de sécurité applicatives et vulnérabilités de bibliothèques tierces, complétées par une **quatrième couche transverse d'infrastructure**, et relie chaque choix à son **étude de marché dédiée** (dans [`../options/`](../options/static-analysis-market-study.md)) :

| Catégorie | Rôle exact dans la chaîne MCA | Fiche de choix projet | Étude de marché complète |
|---|---|---|---|
| **1. Qualité de code & Bugs** | Détecter les erreurs de programmation, bugs probables, problèmes de typage et de maintenabilité (remplacement du cœur « bugs » de SonarQube) | [`code-quality.md`](code-quality.md) | [`../options/code-quality-market-study.md`](../options/code-quality-market-study.md) |
| **2. SAST (Sécurité du code applicatif)** | Détecter les failles de sécurité écrites dans le code source (injections SQL, commande système, `eval`, traversée de chemin, XSS…) | [`sast.md`](sast.md) | [`../options/sast-market-study.md`](../options/sast-market-study.md) |
| **3. SCA (Dépendances tierces & SBOM)** | Détecter les vulnérabilités connues (CVE) dans les bibliothèques tierces, vérifier la chaîne d'approvisionnement et produire l'inventaire logiciel (SBOM) | [`sca.md`](sca.md) | [`../options/sca-market-study.md`](../options/sca-market-study.md) |

> **4ᵉ couche transverse (hors code applicatif)** — Les contrôles d'infrastructure et de conteneurs (`Dockerfile`, manifestes Kubernetes/GitOps rendus par `Helm` ou `kustomize`) sont assurés séparément par `Kubeconform` (schémas Kubernetes stricts) et `Trivy config` + SBOM CycloneDX (voir §2.1 ci-dessous). La détection de secrets inscrits en clair dans le code relève d'un contrôle dédié distinct du SAST (voir note dans [`sast.md`](sast.md)).

---

## 1. Contraintes structurantes et principes de décision

Tout outil retenu dans MCA répond au modèle du projet (kit autonome livré à un administrateur, 100 % local, automatisé avec réparation IA locale, et transparent pour un humain) :

1. **100 % hors ligne à l'exécution** : zéro appel Internet, zéro compte SaaS, zéro télémétrie lors d'un scan CI ou d'un rejeu local ; les bases de vulnérabilités (SCA) et schémas Kubernetes sont synchronisés ou figés par empreinte cryptographique (`SHA-256`) dans le kit hors ligne.
2. **Parité CI / worker IA local et automatisation en deux temps pour les langages compilés** : les contrôles sur code source tournent à l'identique (mêmes binaires, mêmes règles, mêmes options) dans la CI Woodpecker et dans les deux images de workers IA (`mca-worker-repair` et `mca-worker-ui`, budget cgroup `2 Gi`, porté à `3 Gi` pour l'image navigateur), afin que l'IA vérifie son correctif avant de le proposer. Pour les langages dont les meilleurs outils de bugs doivent compiler le projet (**Java, Kotlin, Rust**), la plateforme exécute **automatiquement** deux vérifications successives (`MCA-411`, décision `23.1`) : (1) un contrôle rapide sur sources avant toute exécution (rejoué à l'identique par l'agent IA), puis (2) un contrôle après compilation dans un job CI isolé sans réseau ni secret, dont l'agent IA reçoit le rapport. Tout reste automatisé, tout en publiant les constats dans Forgejo pour qu'un humain puisse consulter ou donner son avis s'il le souhaite.
3. **Architecture découplée par contrat unique et zéro doublon** : tous les outils normalisent leurs constats vers un format standard commun (**SARIF 2.1.0**, *Static Analysis Results Interchange Format* → `store.QualityResult` dans MCA). Chaque famille de faille ou opération sensible relève d'un seul contrôle bloquant afin d'éviter les doubles alertes et doubles escalades.
4. **Sobriété, pérennité et licences pleinement libres (y compris domaine public `CC0-1.0`)** : binaires statiques (`arm64` + `amd64`), préférence forte pour Go / Rust ou les outils natifs du compilateur, **toute licence pleinement libre acceptée, copyleft compris** (`MIT`, `Apache-2.0`, `BSD`, `LGPL`, `GPL`, avec fourniture des sources et notices assumée) **ainsi que le domaine public `CC0-1.0`** (`MCA-411`, décision `22.1` ; voir [`business-rules.md`](../../manuals/administrator/business-rules.md)). Les licences *source-available* (`ELv2`, `Commons Clause`, `SRL v1.0`, `SSALv1`) et propriétaires sont exclues. Par exception unique et explicite (`MCA-411`, décision `25.3`), **`Opengrep`** (moteur écrit en OCaml, distribué en binaire statique `LGPL-2.1` prêt à l'emploi sans compilation locale) est admis comme moteur SAST unique hors Go ; cette exception ne s'étend pas à d'autres moteurs OCaml (`Pysa` reste écarté, `32.1`).
5. **Zéro faux blocage arbitraire sur code sain et écriture des règles au besoin** : dans une boucle agentique, une porte bruyante bloque des mises à jour de sécurité valides et envoie l'IA modifier du code sain. Les règles `Opengrep` sont écrites par MCA au besoin (avec tests unitaires `opengrep test` couvrant les cas vulnérables et sains), sans campagne comparative sur corpus artificiel (`MCA-411`, décision `34.4`).

> **Études amont** — Le détail des standards mondiaux évalués et les essais archivés figurent dans [`../options/static-analysis-market-study.md`](../options/static-analysis-market-study.md) et [`../options/sast-rules-sources.md`](../options/sast-rules-sources.md).

```mermaid
flowchart TB
    PR["PR développeur, Renovate ou correctif Worker IA"] --> GATE["mca-ci-step / quality-gate<br/>(exécuté à l'identique en CI et dans les workers IA)"]

    GATE --> C1["1. Qualité & Bugs<br/>code-quality.md"]
    GATE --> C2["2. SAST applicatif<br/>sast.md"]
    GATE --> C3["3. SCA dépendances<br/>sca.md"]
    GATE --> C4["4. Infra & Conteneurs<br/>Helm · Kustomize · Kubeconform · Trivy config"]

    C1 --> NORM["Contrat unique MCA<br/>SARIF 2.1.0 → store.QualityResult"]
    C2 --> NORM
    C3 --> NORM
    C4 --> NORM

    NORM --> VERDICT["Verdict contrôleur MCA<br/>Vert · Réparation IA · Escalade security_critical (11.1)<br/>(automatisé, entièrement visible dans Forgejo)"]
```

---

## 2. Synthèse des choix retenus sur les 6 langages cibles

| Langage | 1. Qualité / Bugs ([détail](code-quality.md)) | 2. SAST pur ([détail](sast.md)) | 3. SCA dépendances ([détail](sca.md)) | Statut MCA |
|---|---|---|---|---|
| **JS / TS** | **`Biome 2.6.10`** (`correctness` en ~50 ms, zéro Node.js ; qualifié `GO` L0) | **`Biome noGlobalEval`** (bloquant `security_critical` `11.1` sur tout `eval()` direct, `31.4` ; 5 autres règles `security` sûres informatives) + **`Opengrep 2.1.0`** (suivi de flux sur sources sans règle `eval` en double ; greffons Biome retirés, `30.1`) | **`osv-scanner --offline`** *(acquis)* sur `package-lock.json` (`pnpm-lock.yaml` et `bun.lock` en `MCA-160`) | **Actif (`MCA-411`)** |
| **Go** | **`golangci-lint v2`** (`staticcheck`, `govet`, `modernize`, `errcheck`) + `go vet` | **`gosec v2.30`** autonome (`G701`–`G710`, `-nosec=true`, hors `golangci-lint` ; `Opengrep` ne tourne pas sur Go, `27.1`) | **`osv-scanner --offline`** + **`govulncheck`** informatif (`vulndb.zip` hors ligne) | **Cible (`MCA-160`)** *(déjà utilisé par MCA)* |
| **Rust** | **`Clippy`** (`correctness` + `suspicious`, en CI après compilation, `23.1`) | **`Opengrep 2.1.0`** sur sources avant compilation (règles écrites au besoin ; recours `Nyx` / `Joern` documentés, `29.1`) | **`osv-scanner --offline`** sur `Cargo.lock` + **`cargo-deny --frozen`** (licences, bans, avis) | **Cible (`MCA-160`)** |
| **Python** | **`Ruff`** (`--isolated`, liste fermée) + **`ty`** (informatif par défaut) | Courte liste **`Ruff S`** (appels dangereux, hors `S608` et `S105`–`S107`, `28.1`) + **`Opengrep 2.1.0`** (suivi de flux) ; `Pysa` non ajouté (`32.1`) | **`osv-scanner --offline`** sur lockfile transitif (`uv.lock`, `poetry.lock`, `pylock.toml`, `pdm.lock`, `Pipfile.lock`) | **Cible (`MCA-160`)** |
| **Java** | **`javac`** + **`Error Prone`** (liste fermée) + **`NullAway`** si JSpecify (en CI après compilation, `23.1`) ; `SpotBugs` et `PMD` retirés (`33.1`) | **`Opengrep 2.1.0`** sur sources avant compilation (`33.1`, rejouable par l'IA) ; contrôles sécurité Java utiles d'`Error Prone` conservés à la compilation jusqu'à couverture équivalente | **`osv-scanner --offline`** (miroir Maven local à concevoir) + SBOM **CycloneDX Maven** informatif | **Cible (`MCA-160`)** |
| **Kotlin** | **Compilateur K2** (liste fermée) + **`Detekt 2.0`** informatif (en CI après compilation, `23.1`) | **`Opengrep 2.1.0`** sur sources avant compilation (`33.1`) ; `SpotBugs` / `Find Security Bugs` et `OpenTaint` non ajoutés | Verrous Gradle (`gradle.lockfile`) + **`osv-scanner --offline`** + SBOM **CycloneDX Gradle** informatif | **Cible (`MCA-160`)** |

### 2.1 Empaquetage du kit CI hors ligne et vérifications d'infrastructure (`MCA-411`)

Pour livrer un kit autonome sobre et fiable sans multiplier les images ni les essais artificiels, les choix suivants sont retenus et justifiés (`MCA-411`, décisions `18.1`, `19.1`, `20.1`, `21.1`, `34.4`) :

| Choix retenu | Décision | Pourquoi ce choix |
|---|---|---|
| **Base Linux de l'image CI** | **Alpine maintenue et épinglée par empreinte `sha256:`** (`18.1`) | Tous les outils CI retenus (`Biome`, `Opengrep`, `Trivy`, `Kubeconform`, `Helm`, `kustomize`, `mca-ci-step`) sont des binaires statiques (`musl` ou Go `CGO_ENABLED=0`). Alpine économise ~24 Mo par architecture et réduit fortement la surface système par rapport à Debian, sans perte de parité avec les workers IA (qui gardent leurs bases Debian/Ubuntu). |
| **Nombre d'images CI** | **Une seule image CI unifiée `local/mca-ci-tools`** (`19.1`) | Les étapes de contrôle code et GitOps partagent le même socle (`git`, `mca-ci-step`, base Linux). Une image unique supprime une archive `.tar` dans le kit hors ligne, évite toute duplication et simplifie la maintenance, sans surcoût de démarrage sur K3s où l'image est préchargée. Les deux workers IA n'embarquent que le sous-ensemble code (`mca-ci-step`, `Biome`, `Opengrep` + règles MCA). |
| **Rendu Kustomize** | **Binaire officiel `kustomize` épinglé par empreinte** (~4,5 Mo, Go, Apache-2.0, `20.1`) | Fidèle au rendu déployé par Argo CD, commande identique à l'usage local, ~11× plus léger que `kubectl` (~50 Mo) et sans alourdir `code/go.mod` ni le binaire `mca-ci-step` embarqué dans les workers IA (contrairement à une bibliothèque Go intégrée). |
| **Schémas Kubernetes hors ligne** | **Catalogue complet des schémas standards de la version Kubernetes livrée + schémas des extensions utilisées** (`Application`, `ApplicationSet`, `HTTPRoute`, `21.1`) | Pour ~10–17 Mo compressés (moins de 0,3 % du kit hors ligne), la plateforme accueille toute future application utilisant des objets Kubernetes standards (`HPA`, `StatefulSet`, `PDB`…) en validation stricte hors ligne, sans jamais devoir reconstruire l'image MCA. |
| **Validation du kit et de `trivy config`** | **Réutilisation des preuves L0 acquises + contrôle des seules briques nouvelles + vérification `trivy config` sur les vrais rendus au câblage CI** (`34.4`) | Évite toute campagne comparative sur corpus artificiel. Les vérifications techniques portent sur les éléments nouveaux du kit (`kustomize`, schémas, signature Cosign d'`Opengrep`, preuve `amd64` native pour la livraison), et la courte liste bloquante `trivy config` (`14.1`) est validée directement sur les vrais rendus Helm (`infra-gitops`), Kustomize (`apps-gitops`) et le `Dockerfile` de démo lors de l'intégration (lot L6), ce qui prévient tout faux blocage sur nos propres déploiements. |

---

## 3. Vocabulaire commun

Pour une vue fonctionnelle illustrée, voir [`functional-overview.md`](functional-overview.md#4-comprendre-les-types-de-contr%C3%B4les-et-les-notions-p%C3%A9rennes) ; pour le glossaire général de la plateforme MCA, voir [`../../manuals/glossary.md`](../../manuals/glossary.md). Voici les termes spécifiques à l'analyse de code, aux dépendances et à la sécurité applicative utilisés dans ce dossier et les études de marché :

### Disciplines, formats et identifiants
- **Linter** : outil qui analyse le code source pour repérer des erreurs courantes, des bugs probables (`x === NaN`, promesse non attendue, variable inutilisée) ou des écarts de style. Ce n'est pas un moteur SAST complet.
- **SAST (*Static Application Security Testing*)** : analyse statique dédiée aux **failles de sécurité écrites dans le code applicatif** (injections SQL/commande, XSS, traversée de chemin, SSRF, désérialisation non sûre…) sans exécuter l'application.
- **DAST (*Dynamic Application Security Testing*)** : test de sécurité sur une application **démarrée**, en lui envoyant de vraies requêtes (complémentaire, hors périmètre de la porte statique).
- **SCA (*Software Composition Analysis*)** : détection de vulnérabilités connues (CVE), de paquets malveillants et de licences incompatibles dans les **dépendances tierces**.
- **Fichier de verrouillage (*lockfile*)** : fichier généré par un gestionnaire de paquets (`package-lock.json`, `go.sum`, `Cargo.lock`, `uv.lock`, `gradle.lockfile`…) qui fige la version exacte de chaque bibliothèque **directe** (déclarée par le projet) et **transitive** (tirée indirectement par une autre bibliothèque). Indispensable pour un scan SCA fiable hors ligne.
- **SBOM (*Software Bill of Materials*)** : inventaire structuré et normalisé (**CycloneDX** ou **SPDX**) recensant l'ensemble des composants logiciels embarqués dans une application ou une image conteneur, permettant de réanalyser une version dans le temps sans la reconstruire.
- **SARIF (*Static Analysis Results Interchange Format*, 2.1.0)** : format JSON standard utilisé par les outils d'analyse pour émettre leurs constats (règle, fichier, ligne, gravité). MCA s'appuie dessus pour découpler le contrôleur des analyseurs.
- **IaC (*Infrastructure as Code*)** : fichiers décrivant l'infrastructure et le déploiement (`Dockerfile`, manifestes Kubernetes, charts Helm, surcharges Kustomize), analysables statiquement avant déploiement.
- **CVE / GHSA / NVD** : identifiants et bases de vulnérabilités publiques. **CVE** (*Common Vulnerabilities and Exposures*) est l'identifiant universel ; **NVD** (*National Vulnerability Database*) est la base publique américaine associée ; **GHSA** (*GitHub Security Advisory*) est la base d'avis de sécurité de GitHub, alimentée plus rapidement pour de nombreux écosystèmes.
- **PURL vs CPE** : deux façons d'identifier un logiciel. Le **PURL** (*Package URL*, ex. `pkg:npm/lodash@4.17.20`) identifie précisément un paquet dans son écosystème (faible bruit) ; le **CPE** (*Common Platform Enumeration*, historique NVD) repose sur un appariement de noms souvent flou qui génère davantage de faux positifs.
- **Atteignabilité (*Reachability*)** : capacité d'un outil SCA à vérifier si la fonction vulnérable d'une dépendance est **réellement appelée** par le code de l'application (réduit les faux positifs SCA).
- **SSRF (*Server-Side Request Forgery*)** : faille où un attaquant pousse le serveur à émettre une requête réseau vers une destination interne ou non autorisée.

### Niveaux techniques d'analyse du code
- **AST (*Abstract Syntax Tree*) / CST (*Concrete Syntax Tree*)** : représentation arborescente de la grammaire d'un fichier. Le CST (utilisé par `Biome`) conserve en plus tous les jetons, commentaires et nœuds erronés.
- **Modèle sémantique (`SemanticModel`)** : résolution des portées (*scopes*), liaisons (*bindings*), imports et lectures/écritures de variables dans un fichier. Permet de savoir qu'une variable est une constante littérale jamais modifiée, ou qu'un appel `exec` vient bien de `node:child_process`.
- **Inférence de types (*Type-aware*)** : capacité à connaître le type exact des expressions (`pg.Client`, `Promise<void>`, types génériques), soit via le compilateur du langage (`javac`, `tsgo`/`tsrs`, `rustc`, K2), soit via un moteur dédié (`ty`, `Pyrefly`, `Biotype`).
- **Analyse de teinte / suivi de flux (*Taint analysis*)** : suivi d'une donnée non fiable de sa **Source** (ex. `req.query.id`) à travers des **Propagateurs** (variables, concaténations, appels) jusqu'à un **Puits (*Sink*)** sensible (`db.query`, `exec`, `eval`, `readFile`, `innerHTML`), en tenant compte des **Assainisseurs (*Sanitizers*)** qui neutralisent le danger (`escapeHtml`, requête SQL paramétrée `$1`).
- **Intra-fichier vs Inter-fichiers (inter-procédural)** : une analyse *intra-fichier* suit les données au sein d'un seul fichier ; une analyse *inter-fichiers* suit une donnée à travers plusieurs fichiers et appels de fonctions.
- **CFG (*Control Flow Graph*) / SSA (*Static Single Assignment*) / CPG (*Code Property Graph*)** : représentations internes avancées des chemins d'exécution et dépendances de données utilisées par les compilateurs et les moteurs SAST profonds (`gosec`, `Nyx`, `Joern`).

### Fiabilité, provenance, priorisation et licences
- **Faux positif (FP) / Faux négatif (FN)** : un *faux positif* bloque du code sain ; un *faux négatif* laisse passer une vraie faille.
- ***Issue* vs *Security Hotspot*** : terminologie SonarQube. Une *Issue* est un défaut avéré bloquant ; un *Security Hotspot* signale seulement un code à relire manuellement. **SonarQube Community n'inclut pas de *taint analysis* SAST** (réservée aux éditions commerciales).
- **EPSS / CISA KEV / OpenVEX** : repères de priorisation SCA : **EPSS** (*Exploit Prediction Scoring System*) estime la probabilité qu'une faille soit exploitée dans les 30 jours ; **CISA KEV** (*Known Exploited Vulnerabilities*) liste les failles déjà activement exploitées ; **OpenVEX** (*Vulnerability Exploitability eXchange*) formalise les attestations qu'une faille n'est pas exploitable dans un contexte donné.
- **Sigstore / Cosign / SLSA** : mécanismes de **provenance cryptographique** (signature et attestation de construction) permettant de vérifier qu'un binaire ou une image provient bien de sa source légitime avant de l'intégrer au kit hors ligne.
- ***Fail-open* vs *Fail-closed*** : un contrôle *fail-open* renvoie « vert » en cas d'erreur interne ou de fichier non lu ; une porte de sécurité doit être ***fail-closed*** (statut `unavailable` au moindre incident d'analyse).
- **`musl` statique vs `glibc` dynamique** : un binaire Linux lié dynamiquement à `glibc` échoue sur Alpine (`musl`) ; un binaire statique (`musl` ou Go `CGO_ENABLED=0`) fonctionne à l'identique sur toutes les distributions Linux hors ligne.
- **Licence libre / Domaine public (`CC0-1.0`) vs *Source-available*** : les licences libres (`MIT`, `Apache-2.0`, `BSD`, `LGPL`, `GPL`) et le domaine public (`CC0-1.0`) autorisent l'usage, la modification et la redistribution sans restriction commerciale ni clause annexe (avec fourniture du code source pour le copyleft) ; les licences *source-available* (`ELv2`, `Commons Clause`, `SRL v1.0`, `SSALv1`) restreignent certains usages commerciaux ou de redistribution et sont écartées du kit MCA.

---

## 4. Impacts juridiques pour un kit autonome MCA

Le produit visé par MCA est livré en **kit autonome hors ligne** à un administrateur. Conformément à la règle de gestion [`business-rules.md`](../../manuals/administrator/business-rules.md) (« Licences des outils intégrés à MCA »), **toute licence pleinement libre (copyleft compris) ainsi que le domaine public (`CC0-1.0`) sont acceptés**, tandis que les licences *source-available* et propriétaires sont exclues :

| Catégorie / exemples | Distribution dans le kit MCA | Obligation concrète |
|---|---|---|
| **Permissives OSI (`MIT`, `Apache-2.0`, `BSD-3-Clause`)** : `Biome`, `Ruff`, `ty`, `gosec`, `govulncheck`, `Clippy`, `Error Prone`, `NullAway`, `Detekt`, `osv-scanner`, `cargo-deny`, `Trivy`, `Kubeconform`, `Helm`, `kustomize` | **Acceptée** | Conserver les textes de licence et notices. |
| **Copyleft OSI (`LGPL-2.1`/`3.0`, `GPL-3.0`)** : `Opengrep` (`LGPL-2.1`), `golangci-lint` (`GPL-3.0`) ; recours documentés : `Nyx` (`GPL-3.0`), règles `trailofbits` (`AGPL-3.0`) | **Acceptée** *(obligation assumée)* | Joindre l'archive source correspondante (ou offre écrite conforme) et l'inventaire des notices pour chaque binaire distribué dans les images du kit. |
| **Domaine public (`CC0-1.0`)** : grammaire transitive `sogaiu/tree-sitter-clojure` compilée dans `Opengrep 2.1.0` (`MCA-411`, décision `22.1`) | **Acceptée** | Conserver la notice `CC0-1.0` dans l'inventaire de provenance du kit ; aucune condition d'usage (la réserve brevet de l'OSI est jugée négligeable pour une grammaire Clojure inutilisée par MCA). |
| **Non OSI / *Source-available* / Propriétaires** : `ELv2` (`Bearer`), `Commons Clause` (`opengrep-rules`, `jetbrains/`, `rules/lgpl-cc/`), `SRL v1.0` (`semgrep-rules`), `SSALv1` (`SonarJS`), `GitLab EE`, `CodeQL` privé | **Exclue** | Incompatible avec un kit librement redistribuable et exploitable sans contraintes annexes. |

> **Point d'attention interne** : le dépôt MCA ne contient pas encore de fichier `LICENSE` à sa racine ; le choix de licence du projet (et des règles personnalisées écrites par MCA) devra être formalisé avant toute distribution externe.
