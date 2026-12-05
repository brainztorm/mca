# Choix technologiques — Qualité et sécurité du code dans MCA

Ce dossier est le point d'entrée de référence pour les choix d'outils d'analyse du code et des dépendances dans MCA, sur les **six langages cibles** de la plateforme (**JS/TS, Go, Rust, Java, Kotlin, Python**).

> **Vue fonctionnelle d'abord** : comprendre la boucle MCA, les surfaces de risque, les types de contrôles (qualité, SAST, SCA, DAST, SBOM…) et les choix technologiques du projet : [`functional-overview.md`](functional-overview.md).
> **Glossaire général de MCA** : [`../../manuals/glossary.md`](../../manuals/glossary.md).

Il sépare explicitement **trois disciplines distinctes** afin de ne jamais mélanger bugs de code, failles de sécurité applicatives et vulnérabilités de bibliothèques tierces, et relie chaque choix à son **étude de marché dédiée** (dans [`../options/`](../options/static-analysis-market-study.md)) :

| Catégorie | Rôle exact dans la chaîne MCA | Fiche de choix projet | Étude de marché complète |
|---|---|---|---|
| **1. Qualité de code & Bugs** | Détecter les erreurs de programmation, bugs probables, problèmes de typage et de maintenabilité (remplacement du cœur « bugs » de SonarQube) | [`code-quality.md`](code-quality.md) | [`../options/code-quality-market-study.md`](../options/code-quality-market-study.md) |
| **2. SAST (Sécurité du code applicatif)** | Détecter les failles de sécurité écrites dans le code source (injections SQL, commande système, `eval`, traversée de chemin, XSS…) | [`sast.md`](sast.md) | [`../options/sast-market-study.md`](../options/sast-market-study.md) |
| **3. SCA (Dépendances tierces & SBOM)** | Détecter les vulnérabilités connues (CVE) dans les bibliothèques tierces, vérifier la chaîne d'approvisionnement et produire l'inventaire logiciel (SBOM) | [`sca.md`](sca.md) | [`../options/sca-market-study.md`](../options/sca-market-study.md) |

> **4ᵉ couche transverse (hors code applicatif)** — Les contrôles d'infrastructure et de conteneurs (`Dockerfile`, manifestes Kubernetes/GitOps, SBOM d'image) sont assurés séparément par `Trivy config` + `Kubeconform` (qualifiés `GO` en L0 dans `MCA-411`). La détection de secrets inscrits en clair dans le code relève d'un contrôle dédié distinct du SAST (voir note dans [`sast.md`](sast.md)).

---

## 1. Contraintes structurantes de MCA

Tout outil retenu dans ces trois catégories doit répondre au modèle de MCA (kit autonome livré à un administrateur, 100 % local, avec réparation IA locale) :

1. **100 % hors ligne à l'exécution** : zéro appel Internet, zéro compte SaaS, zéro télémétrie lors d'un scan CI ou d'un rejeu local ; les bases de vulnérabilités (SCA) doivent pouvoir être synchronisées et transportées en archive hors ligne.
2. **Parité CI / worker IA local** : les mêmes binaires et règles doivent tourner dans la CI Woodpecker **et** dans les workers IA (`mca-worker-repair` / `mca-worker-ui`, limite mémoire cgroup `2 Gi` partagée avec OpenHands), afin que l'IA vérifie son correctif localement avant de le proposer.
3. **Architecture découplée par contrat unique** : tous les outils normalisent leurs constats vers un format standard commun (**SARIF 2.1.0**, *Static Analysis Results Interchange Format* → `store.QualityResult` dans MCA). Le contrôleur ne dépend jamais d'un analyseur particulier.
4. **Sobriété, pérennité et licences pleinement libres** : binaires statiques (`arm64` + `amd64`), préférence forte pour des écosystèmes modernes et maintenables (Go / Rust, ou outils natifs du compilateur pour JVM/Rust), **toute licence libre acceptée, copyleft compris** (`MIT`, `Apache-2.0`, `BSD`, `LGPL`, `GPL` avec fourniture du code source correspondant assumée ; voir [`business-rules.md`](../../manuals/administrator/business-rules.md), « Licences des outils intégrés à MCA »). Les moteurs en langages à écosystème trop restreint (`OCaml` / `Opengrep`) et les catalogues *source-available* qui ajoutent d'autres restrictions (`ELv2`, `Commons Clause`, `SRL v1.0`, `SSALv1`) sont exclus.
5. **Zéro faux blocage arbitraire sur code sain** : dans une boucle agentique, une porte bruyante bloque des mises à jour de sécurité valides et envoie l'IA modifier du code sain.

> **Arbitrage politique : consensus du marché vs contraintes MCA** — Le tableau complet des standards mondiaux par langage, des contraintes MCA qui les écartent, de la valeur réelle des alternatives et des leviers d'assouplissement éventuels figure dans [`../options/static-analysis-market-study.md`](../options/static-analysis-market-study.md#consensus-du-march%C3%A9-vs-contraintes-mca--ce-qui-est-%C3%A9cart%C3%A9-et-ce-que-valent-r%C3%A9ellement-les-alternatives).

```mermaid
flowchart TB
    PR["PR développeur, Renovate ou correctif Worker IA"] --> GATE["mca-ci-step / quality-gate<br/>(exécuté à l'identique en CI et dans le worker IA)"]

    GATE --> C1["1. Qualité & Bugs<br/>code-quality.md"]
    GATE --> C2["2. SAST applicatif<br/>sast.md"]
    GATE --> C3["3. SCA dépendances<br/>sca.md"]
    GATE --> C4["4. Infra & Conteneurs<br/>Trivy config · Kubeconform"]

    C1 --> NORM["Contrat unique MCA<br/>SARIF 2.1.0 → store.QualityResult"]
    C2 --> NORM
    C3 --> NORM
    C4 --> NORM

    NORM --> VERDICT["Verdict contrôleur MCA<br/>Vert · Réparation IA · Escalade security_critical (11.1)"]
```

---

## 2. Synthèse sur les 6 langages cibles

| Langage | 1. Qualité / Bugs ([détail](code-quality.md)) | 2. SAST pur ([détail](sast.md)) | 3. SCA dépendances ([détail](sca.md)) | Statut MCA |
|---|---|---|---|---|
| **JS / TS** | **`Biome 2.6.10`** *(qualifié `GO` L0 ; alternative `Oxlint` si Node.js accepté)* | **En qualification (Q16 `MCA-411`)** : `Biome 2.6.10` plugins JS `SemanticModel` (`boa`) **vs** `Corgea/Sighthound` (Rust, MIT) | **`osv-scanner`** *(acquis)* ; alternative / complément SBOM : `Syft + Grype` | **Actif (`MCA-411`)** |
| **Go** | **`golangci-lint v2`** (`staticcheck`, `govet`, `modernize`) | **`gosec v2.30`** (taint SSA natif `G701`–`G710`, lancé en binaire autonome) | **`osv-scanner`** + **`govulncheck`** (`vulndb.zip` hors ligne) | **Cible (`MCA-160`)** *(déjà utilisé par MCA lui-même)* |
| **Rust** | **`Clippy`** (liste fermée de règles fiables) + option `dylint` | **`cargo-geiger`** (`unsafe`) + **`Miri`** (UB) *(angle mort SAST applicatif documenté)* | **`osv-scanner`** + **`cargo-deny`** / **`cargo-audit`** (+ `cargo-auditable`) | **Cible (`MCA-160`)** |
| **Python** | **`Ruff`** + **`ty`** *(ou `Pyrefly`)* | **`Ruff`** (règles `Bandit` `S`) + option **`Pysa` sur `Pyrefly`** | **`osv-scanner`** *(ou `Syft + Grype` ; `pip-audit` exclu hors ligne)* | **Cible (`MCA-160`)** |
| **Java** | **`Error Prone` + `NullAway`** (JSpecify) + **`PMD 7`** + **`SpotBugs`** | **`SpotBugs + OWASP Find Security Bugs`** ou **`OpenTaint`** (Apache-2.0/MIT) | **`osv-scanner`** / **`Syft + Grype`** + **`cdxgen`** (lockfiles / SBOM au build) | **Cible (`MCA-160`)** |
| **Kotlin** | **Compilateur K2 (`extraWarnings`)** + **`Detekt 2.0`** + option `Konsist` | **`OpenTaint`** (Java/Kotlin/Spring natif) ou **`Joern`** *(angle mort `SpotBugs` documenté)* | **`osv-scanner`** / **`Syft + Grype`** + **`cdxgen`** (lockfiles / SBOM au build) | **Cible (`MCA-160`)** |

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
- **IaC (*Infrastructure as Code*)** : fichiers décrivant l'infrastructure et le déploiement (`Dockerfile`, manifestes Kubernetes, charts Helm), analysables statiquement avant déploiement.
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
- **CFG (*Control Flow Graph*) / SSA (*Static Single Assignment*) / CPG (*Code Property Graph*)** : représentations internes avancées des chemins d'exécution et dépendances de données utilisées par les compilateurs et les moteurs SAST profonds (`gosec`, `Nyx`, `OpenTaint`, `Joern`).

### Fiabilité, provenance, priorisation et licences
- **Faux positif (FP) / Faux négatif (FN)** : un *faux positif* bloque du code sain ; un *faux négatif* laisse passer une vraie faille.
- ***Issue* vs *Security Hotspot*** : terminologie SonarQube. Une *Issue* est un défaut avéré bloquant ; un *Security Hotspot* signale seulement un code à relire manuellement. **SonarQube Community n'inclut pas de *taint analysis* SAST** (réservée aux éditions commerciales).
- **EPSS / CISA KEV / OpenVEX** : repères de priorisation SCA : **EPSS** (*Exploit Prediction Scoring System*) estime la probabilité qu'une faille soit exploitée dans les 30 jours ; **CISA KEV** (*Known Exploited Vulnerabilities*) liste les failles déjà activement exploitées ; **OpenVEX** (*Vulnerability Exploitability eXchange*) formalise les attestations qu'une faille n'est pas exploitable dans un contexte donné.
- **Sigstore / Cosign / SLSA** : mécanismes de **provenance cryptographique** (signature et attestation de construction) permettant de vérifier qu'un binaire ou une image provient bien de sa source légitime avant de l'intégrer au kit hors ligne.
- ***Fail-open* vs *Fail-closed*** : un contrôle *fail-open* renvoie « vert » en cas d'erreur interne ou de fichier non lu ; une porte de sécurité doit être ***fail-closed*** (statut `unavailable` au moindre incident d'analyse).
- ***Developer Preview*** : fonctionnalité livrée dans un outil officiel dont l'API peut encore évoluer avant stabilisation.
- **`musl` statique vs `glibc` dynamique** : un binaire Linux lié dynamiquement à `glibc` échoue sur Alpine (`musl`) ; un binaire statique (`musl` ou Go `CGO_ENABLED=0`) fonctionne à l'identique sur toutes les distributions Linux hors ligne.
- **Licence libre OSI vs *Source-available*** : les licences libres (`MIT`, `Apache-2.0`, `BSD`, `LGPL`, `GPL`) autorisent l'usage, la modification et la redistribution (avec fourniture du code source pour le copyleft) ; les licences *source-available* (`ELv2`, `Commons Clause`, `SRL v1.0`, `SSALv1`) restreignent certains usages commerciaux ou de redistribution et sont écartées pour le kit MCA.

---

## 4. Impacts juridiques pour un kit autonome MCA

Le produit visé par MCA est livré en **kit autonome hors ligne** à un administrateur. Conformément à la règle de gestion [`business-rules.md`](../../manuals/administrator/business-rules.md) (« Licences des outils intégrés à MCA »), **toute licence pleinement libre est acceptée, copyleft compris**, tandis que les licences *source-available* sont exclues :

| Catégorie / exemples | Distribution dans le kit MCA | Obligation concrète |
|---|---|---|
| **Permissives OSI (`MIT`, `Apache-2.0`, `BSD-3-Clause`)** : `Biome`, `Oxlint`, `Sighthound`, `OpenTaint`, `Ruff`, `ty`, `Pyrefly`, `gosec`, `govulncheck`, `Clippy`, `Error Prone`, `NullAway`, `PMD`, `Detekt`, `osv-scanner`, `Syft`, `Grype`, `cdxgen`, `Trivy`, `Kubeconform` | **Acceptée** | Conserver les textes de licence et notices. |
| **Copyleft OSI (`LGPL-2.1`/`3.0`, `GPL-3.0`)** : `golangci-lint`, `SpotBugs`, `OWASP Find Security Bugs`, `Nyx` | **Acceptée** *(obligation assumée)* | Joindre l'archive source correspondante (ou offre écrite conforme) et l'inventaire des notices pour chaque binaire distribué dans les images du kit. |
| **Non OSI / *Source-available* / Propriétaires** : `ELv2` (`Bearer`), `Commons Clause` (`opengrep-rules`, `jetbrains/`), `SRL v1.0` (`semgrep-rules`), `SSALv1` (`SonarJS`), `GitLab EE`, `CodeQL` privé | **Exclue** | Incompatible avec un kit librement redistribuable et exploitable sans contraintes annexes. |

> **Point d'attention interne** : le dépôt MCA ne contient pas encore de fichier `LICENSE` à sa racine ; le choix de licence du projet (et des règles personnalisées écrites par MCA) devra être formalisé avant toute distribution externe.
