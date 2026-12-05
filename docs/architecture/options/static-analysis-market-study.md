# Études de marché — Analyse de code et sécurité dans MCA (2026)

> **Vue fonctionnelle** (comprendre la boucle MCA, les risques et les types de contrôles) : [`../tech-choices/functional-overview.md`](../tech-choices/functional-overview.md)
> **Point d'entrée des choix retenus** : [`../tech-choices/README.md`](../tech-choices/README.md) · **Vocabulaire** : [`../tech-choices/README.md#3-vocabulaire-commun`](../tech-choices/README.md#3-vocabulaire-commun) · **Glossaire MCA** : [`../../manuals/glossary.md`](../../manuals/glossary.md)

Ce document fait office de **sommaire unique** pour les études de marché d'analyse de code et de sécurité réalisées dans le cadre de `MCA-411` (retrait de SonarQube) et de la préparation multi-langages `MCA-160` (**JS/TS, Go, Rust, Java, Kotlin, Python**).

### Où se situent ces études dans la chaîne MCA ?

```mermaid
flowchart LR
    PR["Pull Request<br/>Renovate · Dev · IA"] --> GATE["▶ Contrôles statiques & dépendances ◀<br/>1. Qualité · 2. SAST · 3. SCA (ces études)"]
    GATE --> BUILD["Tests & Image"]
    BUILD --> PROD["Préprod → Prod"]
    style GATE fill:#1d4ed8,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
```

> **En bref — Pourquoi trois études séparées ?**
> Un outil qui détecte les bugs courants (*linter*), un outil qui traque les failles écrites dans le code applicatif (**SAST**) et un outil qui vérifie les failles publiques des bibliothèques tierces (**SCA** + inventaire logiciel **SBOM**) ne répondent pas au même problème. Les comparer séparément évite de choisir un outil polyvalent mais médiocre, et permet de voir clairement où les contraintes de MCA (100 % hors ligne, rejeu par l'agent IA dans `2 Gi`, licences pleinement libres, zéro faux blocage) s'accordent ou entrent en tension avec les standards du marché.

Les études sont scindées en trois documents indépendants afin de séparer clairement qualité de code, sécurité applicative (SAST) et dépendances tierces (SCA) :

| Étude de marché | Périmètre exact (6 langages) | Fiche de choix projet associée |
|---|---|---|
| **[1. Qualité de code, bugs et linters](code-quality-market-study.md)** | Remplacement du cœur « bugs & qualité » de SonarQube, vérificateurs de types modernes (Rust/Go/K2/javac), couverture sans serveur | [`../tech-choices/code-quality.md`](../tech-choices/code-quality.md) |
| **[2. SAST pur (sécurité du code applicatif)](sast-market-study.md)** | Failles écrites dans le code source, fracture du marché 2024–2026, `Biome 2.6` plugins JS (`boa`), nouveaux moteurs Rust/Go/Kotlin (`Sighthound`, `OpenTaint`, `Nyx`, `Globstar`, `gosec` taint, `Pysa/Pyrefly`) et archives des essais hors ligne | [`../tech-choices/sast.md`](../tech-choices/sast.md) |
| **[2 bis. Écrire nos propres règles SAST (`Opengrep`)](sast-rules-sources.md)** | Bonnes pratiques, catalogues de règles libres et leurs licences, sources et puits des cadriciels (modèles `CodeQL` sous MIT), corpus de mesure, récupération à version épinglée, pilotage des règles. Document de référence : l'admission d'`Opengrep` n'est pas décidée | [`../tech-choices/sast.md`](../tech-choices/sast.md) |
| **[3. SCA (dépendances tierces, SBOM & supply chain)](sca-market-study.md)** | `osv-scanner v2.7`, `Anchore Syft + Grype` Schema v6 vs `Trivy` (retour d'expérience `CVE-2026-33634`), `Dependency-Track v5` + `cdxgen`, `govulncheck`, stack Rust (`cargo-deny`/`cargo-audit`/`cargo-vet`/`cargo-auditable`), limites hors ligne Python/JVM | [`../tech-choices/sca.md`](../tech-choices/sca.md) |

---

## Rappel des critères de comparaison communs (MCA)

Toutes les études ci-dessus évaluent les outils selon la même grille factuelle :

1. **Fonctionnement 100 % hors ligne** (`--network none --no-dns`), sur `linux/arm64` et `linux/amd64` (`miniserver`), dans des conteneurs légers (idéalement binaires statiques `musl` ou outils natifs de l'image de build du langage).
2. **Rejouabilité locale dans le worker IA** (`mca-worker-repair` / `mca-worker-ui`, limite `2 Gi` partagée avec OpenHands) avec parité stricte CI / worker, et contrôle avant exécution du code candidat.
3. **Précision réelle et anti-bruit** : capacité à ne pas bloquer du code sain ni envoyer l'IA modifier du code légitime dans la boucle Renovate + IA.
4. **Licences 100 % libres OSI** (`MIT`, `Apache-2.0`, `BSD`, ou copyleft `LGPL`/`GPL` avec obligations assumées) compatibles avec la livraison d'un kit autonome à un administrateur ; exclusion des licences *source-available* (`ELv2`, `Commons Clause`, `SRL v1.0`, `SSALv1`) et des outils propriétaires sur dépôts privés (`CodeQL`).
5. **Maintenabilité et dynamique de l'écosystème** : priorité aux écosystèmes actifs et accessibles (Rust, Go, compilateurs officiels), exclusion d'OCaml (`Opengrep`, `Pysa`) et des projets gelés ou archivés.

---

## Consensus du marché vs contraintes MCA : ce qui est écarté et ce que valent réellement les alternatives

Cette section pose les faits nécessaires pour arbitrer la politique de contraintes du projet. **Sur le marché mondial, il existe bien un consensus fort pour presque chaque langage et chaque discipline**, mais plusieurs de ces standards entrent en conflit direct avec les contraintes cumulées de MCA.

### 1. Les 4 contraintes MCA qui brisent les consensus du marché

| Contrainte MCA | Standards mondiaux qu'elle élimine ou bloque | Effet réel sur le choix d'outils |
|---|---|---|
| **C1 — Zéro OCaml + licence 100 % OSI stricte** | `Semgrep` (OCaml + règles `SRL v1.0`), `Opengrep` (OCaml + `opengrep-rules` sous `Commons Clause`), `CodeQL` (non OSI sur dépôts privés), `SonarQube`/`SonarJS` (`SSALv1` excluant l'interprétation IA externe + serveur lourd), `Pysa` (moteur taint en OCaml), `Bearer` (`ELv2`), `Foxguard` (dépendance transitive `CC0-1.0` non listée OSI) | **Casse le consensus SAST sur 5 langages sur 6.** Seul **Go (`gosec`)** reste dans le consensus mondial tout en satisfaisant C1. |
| **C2 — Exécution 100 % hors ligne** | `npm audit`, `pnpm audit`, `pip-audit` (issue `#698`), `Snyk`, catalogue SaaS `Datadog`, validation réseau des secrets | **Impact gérable.** Les outils SCA hors ligne (`osv-scanner`, `Syft + Grype`, `Trivy`, `cargo-deny`, `govulncheck`) sont de vraies alternatives, moyennant des lockfiles complets et le transport des bases locales. |
| **C3 — Zéro faux blocage (boucle autonome Renovate + IA)** | Réglages pourtant standards sur le Web : `cargo clippy -- -D warnings`, Kotlin `allWarningsAsErrors`, *type checker* Python bloquant sur code peu typé, empilement de 4 analyseurs Java bloquants | **Impact gérable et sain.** L'alternative (liste fermée et épinglée de règles à très haute confiance en bloquant, reste en informatif) est une vraie amélioration pour une boucle automatisée. |
| **C4 — Parité worker IA (`2 Gi` avec OpenHands) + contrôle avant exécution du code candidat** | Tous les outils natifs des langages compilés : `Error Prone` / `NullAway` (annotation processors `javac`), `Detekt` (Gradle), `Clippy` (`build.rs` / proc-macros), `OpenTaint` (8–16 Gio + compilation Maven/Gradle), génération SBOM CycloneDX au build | **Conflit structurel sur Java, Kotlin et Rust.** Aucune alternative purement source et légère ne remplace le compilateur. Maintenir C4 telle quelle sur ces langages obligerait à renoncer aux meilleurs outils du marché. |

> **Constat d'ensemble** : en **Qualité** et en **SCA**, le consensus du marché reste largement utilisable ou remplaçable sans perte majeure. C'est presque uniquement sur le **SAST applicatif (suivi de flux / *taint*)** et sur **la compilation JVM/Rust dans `2 Gi`** que les contraintes de MCA obligent soit à accepter des alternatives partielles, soit à assouplir une contrainte ciblée.

---

### 2. Tableau de vérité par langage : consensus mondial, contrainte en conflit et valeur des alternatives

#### Langages Web (JS / TS)

| Discipline | Consensus du marché | Contrainte MCA en conflit | Alternative conforme MCA | Vraie alternative ? Nouvelles contraintes apportées |
|---|---|---|---|---|
| **Qualité / Bugs** | `ESLint` (standard historique), migration rapide vers `Biome` ou `Oxlint` + `tsc --noEmit` (TS 7) | Aucune pour `Biome` (ni pour le cœur natif `Oxlint` + `tsrs`, qui tournent sans Node.js). `ESLint` impose un runtime Node.js + arbre npm hors ligne. | **`Biome 2.6.10`** (`correctness`) pour `MCA-411` ; `Oxlint + tsrs` ou `tsc --noEmit` à comparer en `MCA-160` pour le TS strict | **Oui (vraie alternative)** pour les bugs JS/TS. Contrainte apportée : couverture *type-aware* de `Biotype` encore partielle (~75 % sur `noFloatingPromises`) face à `tsc` / `tsrs`. |
| **SAST applicatif** | `CodeQL`, `Semgrep`, `SonarQube` (éditions commerciales pour le taint) | **C1** (OCaml, licences `SRL v1.0`/`SSALv1`/propriétaire, serveur lourd) ; `Foxguard` bloqué par `CC0-1.0` + non `musl` | **`Biome 2.6.10` plugins JS (`boa`, `SemanticModel`)** — ou **règles natives `security` seules (`16.3`)** | **Alternative partielle seulement.** Pas de taint inter-fichiers, pas de CFG/types exposés, API *Developer Preview* susceptible de casser dès un patch (`2.6.7`), maintenance de plugins maison et risque de faux positifs à prouver sur essai fermé. `Sighthound` échoue sur le backend JS (règles regex `mode: "search"` + exclusions *fail-open*). |
| **SCA** | Lockfiles + `npm/pnpm audit` (en ligne), `OSV-Scanner`, `Trivy`, `Syft + Grype` | **C2** (`npm/pnpm audit` exigent le réseau) | **`osv-scanner` (`--offline`)** sur lockfiles complets (+ `Syft + Grype` / `Trivy` pour images en `MCA-413`) | **Oui (vraie alternative).** Contraintes apportées : lockfiles complets obligatoires (`bun.lock` inclus), format de base `osv-scalibr/<écosystème>/all.zip` à câbler dans MCA, base Grype ~205 Mio compressés. |

#### Go

| Discipline | Consensus du marché | Contrainte MCA en conflit | Alternative conforme MCA | Vraie alternative ? Nouvelles contraintes apportées |
|---|---|---|---|---|
| **Qualité / Bugs** | `go vet` + `golangci-lint` (avec `staticcheck`) | **C1 (volet copyleft)** : `golangci-lint` est `GPL-3.0` (fourniture des sources correspondantes si distribué dans le kit) ; adaptateur `gosec` interne *fail-open* | `golangci-lint v2` (avec obligations GPL) **ou** **`go vet` + `staticcheck` (MIT)** autonomes dans le kit | **Oui (vraie alternative)** dans les deux cas. Contrainte apportée par la voie autonome : gérer 2 binaires au lieu d'un, mais zéro GPL dans le kit distribué et `GOTOOLCHAIN=local` requis hors ligne. |
| **SAST applicatif** | **`gosec`** (taint SSA `G701–G710`) | Aucune en binaire autonome (`Apache-2.0`, Go natif, hors ligne) | **`gosec` autonome** (`-fmt sarif -nosec=true`) | **Oui — consensus Web = choix MCA.** Seul langage des 6 sans compromis SAST. Contrainte : bien l'exécuter hors `golangci-lint` (qui jette les erreurs d'analyse et laisse `#nosec` actif). |
| **SCA** | `govulncheck` + `OSV-Scanner` / `Trivy` | **C2** (réseau coupé) + limites de `govulncheck` (délai médian ~10,7 j, ~80–85 % d'entrées sans symboles, sortie `0` possible en SARIF/JSON) | **`osv-scanner` (`--offline --no-call-analysis=go`)** + **`govulncheck -db file://`** en complément | **Oui (vraie alternative).** Contraintes apportées : `vendor/` ou `GOMODCACHE` complet + `GOPROXY=off`, et lecture obligatoire du rapport SARIF/JSON de `govulncheck` sans se fier au code de sortie. |

#### Rust

| Discipline | Consensus du marché | Contrainte MCA en conflit | Alternative conforme MCA | Vraie alternative ? Nouvelles contraintes apportées |
|---|---|---|---|---|
| **Qualité / Bugs** | `cargo clippy` (`-D warnings` fréquent sur le Web) | **C3** (`-D warnings` casse les PR Renovate à chaque nouvelle version de Rust) et **C4** (`Clippy` compile `build.rs`/proc-macros et pèse sur `2 Gi`) | **`cargo clippy` sur liste fermée** (`-D clippy::correctness -D clippy::suspicious` + quelques `restriction`) en CI post-build isolé | **Oui pour la qualité**, mais **ne tient probablement pas C4** (pré-build + worker `2 Gi`). Contraintes apportées : maintenir une liste fermée de lints et accepter une passe post-build CI-only si `2 Gi` est dépassé. |
| **SAST applicatif** | Peu outillé (sûreté mémoire native) ; `CodeQL` / `Semgrep` pour les injections applicatives | **C1** (`CodeQL`/`Semgrep` exclus ; `Nyx` en `GPL-3.0+`, glibc, 1 mainteneur ; `Foxguard` bloqué par `CC0-1.0`) | **Angle mort SAST applicatif documenté** (`cargo-geiger` et `Miri` ne détectent pas les injections) ; `dylint` maison uniquement sur besoin ciblé | **Pas de vraie alternative prête à l'emploi.** Contrainte apportée par `dylint` : couplage fort aux versions internes de `rustc` et maintenance de règles maison. |
| **SCA** | `cargo-audit`, `cargo-deny`, `cargo-vet`, `cargo-auditable`, `OSV-Scanner` | **C2** (`cargo-audit` lance `cargo update` si `Cargo.lock` manque ; `osv-scanner --call-analysis=rust` compile le projet ; `--features standalone` supprimé de `cargo-deny`) | **`osv-scanner` sur `Cargo.lock`** + **`cargo-deny --frozen`** (≥ `0.19.1`) + **`cargo-audit --no-fetch -f Cargo.lock`** + **`cargo-auditable`** | **Oui (vraie alternative).** Contraintes apportées : `cargo` obligatoire dans l'image Rust, cache d'index crates *yanked* à embarquer, et exécution stricte avant `cargo build`. |

#### Python

| Discipline | Consensus du marché | Contrainte MCA en conflit | Alternative conforme MCA | Vraie alternative ? Nouvelles contraintes apportées |
|---|---|---|---|---|
| **Qualité / Bugs & Types** | **`Ruff`** (consensus quasi absolu) + *type checking* en transition (`mypy`, `ty 1.0`, `Pyrefly`) | **C3** (un *type checker* bloquant sur un dépôt peu typé génère des faux blocages) | **`Ruff`** (`--isolated --ignore-noqa`) + **un seul *type checker*** (`ty` ou `Pyrefly`, ou `mypy` si plugins) **informatif par défaut** | **Oui (vraie alternative).** Contraintes apportées : arbitrage `ty` vs `Pyrefly` vs `mypy` (stubs hors ligne, écosystème Django), et activation bloquante uniquement sur contrat projet explicite. |
| **SAST applicatif** | `Bandit` / `Ruff S` (mono-fichier) + `Semgrep` / `CodeQL` / `Pysa` (taint) | **C1** (`Semgrep`, `CodeQL` exclus ; **`Pysa` reste écrit en OCaml** malgré `Pyrefly` en Rust ; `Foxguard` bloqué par `CC0-1.0`) | **Courte liste sûre de règles `Ruff S`** (`S307`, `S602`…) en bloquant, reste en informatif ; **angle mort taint assumé** | **Alternative partielle (mono-fichier seulement).** Ne suit aucun flux entre variables complexes ou entre fichiers (ex. requête Django/Flask → puits SQL). |
| **SCA** | Lockfiles (`uv.lock`, `poetry.lock`, `pylock.toml`) + `pip-audit` (en ligne) / `OSV-Scanner` | **C2** (`pip-audit` sans base locale native, issue `#698` ; `requirements.txt` non transitif insuffisant hors ligne) | **`osv-scanner` (`--offline`)** sur lockfiles résolus complets (`uv.lock`, `poetry.lock`, `pylock.toml`, `pdm.lock`, `Pipfile.lock`) | **Oui (vraie alternative).** Contraintes apportées : imposer un lockfile transitif complet et un dépôt local de wheels si le venv doit être matérialisé hors ligne. |

#### Java

| Discipline | Consensus du marché | Contrainte MCA en conflit | Alternative conforme MCA | Vraie alternative ? Nouvelles contraintes apportées |
|---|---|---|---|---|
| **Qualité / Bugs** | `Error Prone` (+ `NullAway` sur code annoté), `SpotBugs`, `PMD`, `SonarQube` | **C3** (4 outils bloquants simultanés = bruit) et **C4** (processeurs d'annotations `javac` = exécution de code candidat + coût RAM/build hors `2 Gi`) | **`javac` + `Error Prone`** bloquant ; `NullAway` (`apache/nullaway`) seulement si code annoté JSpecify ; `PMD`/`SpotBugs` en informatif — **en CI post-build** | **Oui pour la qualité**, mais **incompatible avec C4** (pré-build + parité `2 Gi`). Contraintes apportées : JDK 21+ dans l'image CI, compilation complète hors ligne (dépôt Maven/Gradle préchargé), et gestion LGPL si `SpotBugs` est embarqué. |
| **SAST applicatif** | `CodeQL`, `Semgrep`, `SonarQube` (commercial) ; `SpotBugs + FindSecBugs` (vieillissant) | **C1** (`CodeQL`/`Semgrep`/`SonarQube` exclus ; `FindSecBugs` LGPL-3.0 sans release depuis juin 2025) et **C4** (`OpenTaint` pré-1.0 demande **8–16 Gio** + compilation) | **`OpenTaint` ou `SpotBugs + FSB` en CI post-build informative** ; `BugChecker` Error Prone maison pour des contrôles locaux rapides | **Alternative dégradée / lourde.** `OpenTaint` est pré-1.0 et hors budget `2 Gi` ; `FSB` n'est plus publié régulièrement ; écrire des `BugChecker` maison ajoute une charge de maintenance. |
| **SCA** | Plugins CycloneDX Maven/Gradle + `Dependency-Track` / `OSV-Scanner` / `Trivy` / `OWASP Dependency-Check` | **C2** (`pom.xml` nu rate les transitives hors ligne) et **C4** (génération du graphe effectif au build isolé ; `Dependency-Track` exige un serveur PostgreSQL permanent) | **Plugins CycloneDX Maven/Gradle** au build isolé (ou `--data-source=native --maven-registry=<miroir>`) + scan **`osv-scanner` / `Syft + Grype`** | **Oui (vraie alternative)** sans serveur permanent. Contraintes apportées : build Maven/Gradle hors ligne maîtrisé (`mvn -o`) ; `cdxgen` + atteignabilité `atom`/`evinse` exigerait Node.js + Java 21+. |

#### Kotlin

| Discipline | Consensus du marché | Contrainte MCA en conflit | Alternative conforme MCA | Vraie alternative ? Nouvelles contraintes apportées |
|---|---|---|---|---|
| **Qualité / Bugs** | Compilateur **K2** + **`Detekt`** (+ `ktlint`) | **C3** (`allWarningsAsErrors` casse les montées Kotlin Renovate) et **C4** (Gradle + K2 + Analysis API lourds pour `2 Gi`, exécution du build) | **Diagnostics K2 sur liste fermée** (`-Xwarning-level`) + **`Detekt 2.0` en informatif** tant qu'il est en `alpha` — **en CI post-build** | **Oui sur K2**, **partielle sur Detekt** aujourd'hui (`2.0.0-alpha.7` bloqué sur Kotlin `2.4.10`, compatibilité `2.5.0` ouverte dans `#9786`), et **incompatible avec C4** (`2 Gi` / pré-build). |
| **SAST applicatif** | `CodeQL`, `Semgrep`, `SonarQube` (aucun standard OSI natif K2 hors JVM) | **C1** (`CodeQL`/`Semgrep` exclus ; `Foxguard` bloqué par `CC0-1.0`) et **C4** (`OpenTaint` demande **8–16 Gio** + compilation, issue wrapper Gradle / exit `0`) | **`OpenTaint` en CI post-build** (Kotlin/JVM–Spring uniquement) ; règles `Detekt` maison dès stabilisation 2.0 | **Alternative partielle et jeune.** Couvre surtout Kotlin/JVM–Spring (pas KMP/JS/Native ni Android sans outils dédiés), hors worker `2 Gi`, pré-1.0. |
| **SCA** | Verrous Gradle + plugin CycloneDX Gradle + `OSV-Scanner` / `Trivy` | **C2** + **C4** (verrou isolé incomplet sans résolution Gradle des configurations déployées et du `buildscript`) | **Verrous Gradle résolus + plugin CycloneDX Gradle** au build isolé + **`osv-scanner` / `Syft + Grype`** | **Oui (vraie alternative).** Contraintes apportées : préchargement hors ligne du wrapper Gradle, plugins et dépendances (`--offline`), et séparation par cible multiplateforme. |

---

### 3. Leviers de révision de politique : ce qu'on gagne vs ce qu'on cède

Si le projet réexamine ses contraintes au vu de ces consensus, les 6 leviers n'ont **pas du tout le même rendement ni le même coût** :

| Levier (contrainte remise en cause) | Ce que cela débloque concrètement | Nouvelles contraintes / prix à payer | Avis d'arbitrage |
|---|---|---|---|
| **L1 — Lever « Zéro OCaml » seul** | Débloque uniquement **`Pysa`** (taint Python). **Ne débloque pas un SAST JS/TS/Java/Kotlin complet** : `opengrep-rules` (`Commons Clause`) et `semgrep-rules` (`SRL v1.0`) restent bloqués par L2. | Maintenance d'une pile OCaml/OPAM + double architecture `Pyrefly` + `Pysa` pour un seul langage (`Python`). | **Mauvais rapport gain/coût** pris isolément. |
| **L2a — Assouplir OSI strict pour tolérer `CC0-1.0` (domaine public)** | Permet d'évaluer **`Foxguard`** (moteur Rust/Tree-sitter, taint intra- et inter-fichiers JS/TS, Kotlin/Spring, Python, Go, Java). | Dépendance transitive `CC0-1.0` (non approuvée OSI sur le volet brevets), projet jeune dans un mono-repo `0security` contenant `enterprise/`, build `musl` à assurer soi-même, `reqwest` à verrouiller hors ligne, qualification complète requise. | **Seul assouplissement licence à faible coût juridique** si un vrai taint inter-fichiers JS/TS/Kotlin devient prioritaire. |
| **L2b — Accepter *source-available* usage interne (`ELv2`, `Commons Clause`, `SRL v1.0`)** | Combiné à L1 (OCaml), débloque **`Semgrep CE`** ou **`Opengrep` + catalogues communautaires** (vrai SAST multi-langages mature). *(Attention : `SonarJS` en `SSALv1` interdit quand même l'interprétation des diagnostics par une IA externe comme oMLX, et `Bearer` en `ELv2` garde des défauts techniques rédhibitoires.)* | **Renoncement au kit autonome librement redistribuable** (risque juridique si MCA est diffusé ou exploité en service), plus retour d'OCaml si `Semgrep`/`Opengrep`. | **À éviter** tant que MCA vise un kit distribuable librement ; n'a de sens que pour un usage strictement interne fermé. |
| **L2c — Rejeter tout copyleft (`GPL`/`LGPL`)** | Simplifie la distribution d'images OCI (zéro archive source correspondante à livrer). | Remplacer `golangci-lint` (GPL-3.0) par **`go vet` + `staticcheck` (MIT) + `gosec` (Apache-2.0)** dans le kit distribué (très propre), et écarter `SpotBugs`/`FSB`/`Nyx`. | **Écarté** : la règle en vigueur accepte le copyleft (obligations assumées). |
| **L3 — Assouplir « 100 % hors ligne »** | Autorise `npm audit`, `pip-audit`, API SaaS. | Détruit une exigence fondatrice de MCA (fonctionnement autonome hors réseau externe) alors que `osv-scanner` + lockfiles + SBOM sont déjà de vraies alternatives. | **Ne pas toucher.** |
| **L4 — Assouplir « Zéro faux blocage »** | Autorise `-D warnings`, `allWarningsAsErrors`, *type checkers* bloquants d'office. | Casse immédiatement la boucle **Renovate + worker IA** à chaque mise à jour d'outil ou de compilateur. | **Ne pas toucher.** |
| **L5 — Assouplir « Parité `2 Gi` + porte strictement pré-build » pour les langages compilés (`MCA-160`)** | Débloque proprement les vrais standards du marché sur **Java** (`Error Prone`, `NullAway`, `OpenTaint`, SBOM Maven), **Kotlin** (K2, `Detekt`, `OpenTaint`, SBOM Gradle) et **Rust** (`Clippy`). | Architecture de porte en **2 temps** : (1) contrôles précoces légers sur sources, rejouables en `2 Gi` (`JS/TS`, `Go`, `Python`, `osv-scanner` sur lockfiles) ; (2) contrôles post-build isolés en CI uniquement pour JVM / Rust (sans rejeu complet dans le worker `2 Gi`). | **Assouplissement le plus réaliste et quasiment inévitable** dès l'ouverture de `MCA-160`. |
| **L6 — Accepter une couverture SAST graduée (plutôt qu'un taint complet sur les 6 langages)** | Permet de **maintenir C1, C2 et C3 intacts** et de retirer SonarQube sans retard : Go (`gosec` complet), JS/TS (`Biome` plugins JS intra-fichier après essai ou règles natives), Python (`Ruff S` bloquant ciblé), Java/Kotlin (CI post-build en `MCA-160`), Rust (angle mort documenté). | Couverture SAST applicative hétérogène et sans taint inter-fichiers JS/TS/Python (tout en restant **au moins au niveau de SonarQube Community**, qui ne possède aucun moteur de taint). | **Compromis le plus cohérent avec MCA** pour la preuve de concept (`MCA-411`), combiné à L5 pour `MCA-160`. |
