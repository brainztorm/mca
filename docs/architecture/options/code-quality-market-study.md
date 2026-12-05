# Étude de marché (2026) — Catégorie 1 : Qualité de code, bugs et linters (6 langages)

> **Index des études** : [`static-analysis-market-study.md`](static-analysis-market-study.md) · **Choix retenus pour MCA** : [`../tech-choices/code-quality.md`](../tech-choices/code-quality.md) · **Vocabulaire** : [`../tech-choices/README.md#3-vocabulaire-commun`](../tech-choices/README.md#3-vocabulaire-commun)

Cette étude compare en profondeur les **meilleurs outils open source (OSI) de qualité de code, détection de bugs, vérification de types et couverture** en décembre 2026 pour remplacer le cœur « Qualité & Bugs » de SonarQube Community sur les **six langages cibles** de MCA : **JS/TS, Go, Rust, Python, Java et Kotlin**.

> **Périmètre strict** : uniquement la qualité de code, les bugs idiomatiques, le typage et la couverture. Les failles de sécurité applicatives (SAST) sont étudiées dans [`sast-market-study.md`](sast-market-study.md) et les vulnérabilités de dépendances tierces (SCA) dans [`sca-market-study.md`](sca-market-study.md).

### Où se situe cette étude dans la chaîne MCA ?

```mermaid
flowchart LR
    PR["Pull Request<br/>Renovate · Dev · IA"] --> SCA["3. SCA<br/>Dépendances"]
    SCA --> QUAL["▶ 1. Qualité & bugs ◀<br/>(cette étude)"]
    QUAL --> SAST["2. SAST<br/>Sécurité du code"]
    SAST --> BUILD["Tests & Image"]
    BUILD --> PROD["Préprod → Prod"]
    style QUAL fill:#1d4ed8,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
```

> **En bref — À quoi sert cette étude pour MCA ?**
> Elle compare les **linters** (détection de bugs probables), les **vérificateurs de types** (*type checkers*) et la lecture des rapports de **couverture de tests** capables de remplacer le serveur SonarQube (lourd et non rejouable par l'agent IA local) par des outils natifs rapides et hors ligne. Pour une introduction accessible avant les tableaux comparatifs, voir [`../tech-choices/functional-overview.md`](../tech-choices/functional-overview.md) et [`../tech-choices/code-quality.md`](../tech-choices/code-quality.md).

---

## 1. Constat de départ : pourquoi remplacer SonarQube Community sur la qualité

Les mesures réalisées sur le banc MCA (`MacStudio2`, `MCA-411`) résument pourquoi le modèle « serveur monolithique » ne convient plus à une plateforme locale agentique :

- **Empreinte au repos** : ~2,9 Go de RAM (SonarQube + PostgreSQL, soit 81 % de la RAM des pods), 81 s de démarrage, ~1 115 Mo d'archives d'images hors ligne.
- **Coût d'un scan** : 13,2 s / 680 MiB RSS scanner / 5,05 Go de pic cgroup sur 24 fichiers JS/TS en L0 (uniquement pour détecter 2 bugs `title === NaN` — règle `javascript:S2688`).
- **Angle mort agentique** : impossible à rejouer localement dans le worker IA (`2 Gi`), obligeant l'agent à pousser et attendre un cycle CI complet à chaque tentative.
- **Évolution du marché en 2025–2026** : les outils natifs écrits en **Rust**, en **Go** ou directement intégrés aux **compilateurs** (`javac`/Error Prone, K2, `rustc`/Clippy) atteignent désormais une précision égale ou supérieure sur les bugs réels, 20× à 120× plus vite, hors ligne et sans serveur.

---

## 2. JavaScript / TypeScript : `Biome 2.6` vs `Oxlint` (`tsgolint`/`tsrs`) vs `ESLint v10`

C'est l'écosystème qui a connu la transformation la plus rapide en 2026, avec deux leaders Rust très actifs face à ESLint historique.

### 2.1 Comparatif factuel (vérifié en décembre 2026)

| Critère | **`Biome v2.6.10`** | **`Oxlint v1.94+`** (`Oxc` / VoidZero–Cloudflare) | **`ESLint v10.16.0`** |
|---|---|---|---|
| **Langage / Licence / Adoption** | **Rust** · MIT / Apache-2.0 · ~26,3k ★ | **Rust** (linter & `tsrs`) / **Go** (`tsgolint`) · **MIT** · ~23,8k ★ | **JavaScript** (Node.js ≥ 20.19) · MIT |
| **Périmètre** | Tout-en-un : Linter + Formateur (JS/TS, CSS, SCSS, HTML, JSON, YAML, Markdown, Tailwind v4) | Linter dédié (s'associe à `Oxfmt`) ; compatibilité migration ESLint (`eslint-disable`) | Linter seul (JS/TS + plugins CSS/JSON/Markdown/Shell) |
| **Règles natives intégrées** | **~530–550+ règles** (stables + nursery) | **885+ règles natives** (ESLint core, `typescript-eslint`, React, Jest, Vitest, Unicorn, Import…) | ~290 core + > 1 000 plugins npm |
| **Vitesse lint syntaxique** *(repère 403 fichiers Next.js)* | **~131 ms** (~25–75× plus rapide qu'ESLint) ; **~50 ms / 35 Mio RSS** mesurés sur le banc MCA | **~118 ms** (~50–100× plus rapide qu'ESLint) | ~9,56 s (référence) |
| **Analyse *type-aware* (types TS)** | Moteur d'inférence interne `Biotype` réécrit sur `salsa` (zéro `tsc`), **~75 % de parité** sur les cas complexes (`noFloatingPromises`) | **Parité quasi totale TS 7** (59–61 / ~61–63 règles `typescript-eslint`) via `tsgolint` v7 (Go, 12–18×) ou **`tsrs`** (Rust, nov. 2026 : **jusqu'à 98× plus rapide et -82 % RAM** que `typescript-eslint`, **122×** avec `--type-check`) | **100 %** via `typescript-eslint` + `tsc` (le plus lent et le plus gourmand en RAM) |
| **Compatibilité `eslint-plugin-sonarjs`** | **Non compatible** (4 règles seulement portées nativement : complexité cognitive, nested switch/template, `useWhile`) | Via **`jsPlugins`** (alpha) : **99,6 % de conformité** sur 360 règles non *type-aware* (531 tests *type-aware* sautés ; `no-commented-code` échoue) | **100 % natif** (`eslint-plugin-sonarjs` v4.2.3, LGPL-3.0, inclut règles *type-aware*) |
| **Plugins personnalisés SANS Node.js** | **OUI** — GritQL **et** plugins JS/TS exécutés dans le moteur Rust **`boa`** embarqué (zéro Node.js) | **NON** — vérifié sur `oxc.rs` : `jsPlugins` et `oxlint.config.ts` **exigent Node.js via NAPI** et ne tournent pas dans le binaire Rust autonome | **NON** (Node.js obligatoire) |
| **Vue / Svelte / Astro** | Support expérimental templates + scripts + Tailwind | Blocs `<script>` seuls (RFC TS 7.1 `tsrs-lint` ouverte fin nov. 2026) | Support complet via plugins frameworks |

### 2.2 Analyse pour MCA
- **`Biome 2.6.10`** est le meilleur socle pour une image CI générique **sans Node.js** : binaire statique `musl` unique, déjà qualifié `GO` en L0 sur les 6 environnements MCA (`arm64` + `amd64`), remplace immédiatement la détection de bugs `NaN` de SonarQube et couvre aussi JSON/YAML/CSS/HTML.
- **`Oxlint` + `tsrs`** est objectivement **supérieur sur les gros projets TypeScript 7** qui veulent une vérification *type-aware* complète (`no-floating-promises`, `no-misused-promises`, `no-unnecessary-condition`) et une migration douce depuis ESLint/SonarJS — mais ses `jsPlugins` imposent Node.js (ce qui le rend plus naturel dans une image applicative Node.js que dans un binaire autonome sans Node).
- **`ESLint v10`** (config *flat* obligatoire depuis fév. 2026, v9 EOL août 2026) ne reste pertinent que si un dépôt dépend de plugins npm *type-aware* irremplaçables (ex. `eslint-plugin-sonarjs` *type-aware*, templates Angular/Vue/Svelte complexes, TS 5.x).

---

## 3. Go : `golangci-lint v2` + `staticcheck` + `modernize` / `go fix`

L'écosystème Go dispose de l'outillage qualité le plus mature et cohérent des 6 langages, **100 % en Go**.

| Outil | Version (fin 2026) | Licence | Rôle exact | Points forts / limites |
|---|---|---|---|---|
| **`golangci-lint v2`** | **`v2.15.0`** (oct. 2026, Go 1.27) | **GPL-3.0** | Agrégateur unique : 100+ linters + section `formatters` dédiée (`gofmt`, `gofumpt`, `goimports`), une seule passe de parsing/typage, SARIF/JSON | Déjà utilisé comme garde-fou de MCA lui-même ; mode `--fast-only`, `--new-from-rev`, autofix `--fix`. *Point d'attention juridique* : binaire GPL-3.0 si distribué dans les images du kit (source + notices). |
| **`staticcheck`** | **`2026.2.2` (`v0.8.2`)** | MIT | Analyse sémantique et bugs profonds Go (inclus dans `golangci-lint v2`) | Référence historique de précision en Go, quasi zéro faux positif, support Go 1.27. |
| **`go vet` + `modernize` + `go fix`** | Go 1.26 / 1.27 (`x/tools v0.52`) | BSD-3-Clause | Contrôles officiels + modernisation sûre (`any`, `slices.Contains`, `maps.Clone`, `min`/`max`, `//go:fix inline`) | Officiel, zéro dépendance tierce ; `go fix` entièrement réécrit sur `go/analysis` en Go 1.26 (fév. 2026). |

**Verdict Go** : **`golangci-lint v2`** (activant `govet`, `staticcheck`, `errcheck`, `revive`, `exhaustive`, `modernize` — plus `gosec` pour le volet SAST) s'impose sans débat.

---

## 4. Rust : `Clippy` + Trail of Bits `dylint`

En Rust, le compilateur (`rustc`) et `Clippy` assurent nativement une couverture bugs/sûreté que d'autres langages doivent reconstituer avec plusieurs outils.

| Outil | Version (fin 2026) | Licence | Rôle exact | Points forts / limites |
|---|---|---|---|---|
| **`Clippy`** | **Rust `1.98–1.100`** | **MIT / Apache-2.0** | Suite officielle de lints compilateur (`correctness` [deny], `suspicious`, `complexity`, `perf`, `style`, plus `pedantic`, `restriction`, `cargo`) | Zéro outil tiers, accès complet au système de types/emprunts (`HIR`/MIR). En 2026, très utilisé en mode strict (`-- -D warnings` + lints `restriction` ciblés comme `unwrap_used`) comme **garde-fou déterministe contre les raccourcis des agents IA**. |
| **`dylint`** (Trail of Bits) | **`v6.4.0`** (nov. 2026, MSRV Rust 1.98) | **MIT / Apache-2.0** | Chargement dynamique de lints Rust personnalisés (`cdylib`) sans forker Clippy | Permet d'ajouter des règles métier ou de sécurité spécifiques à une organisation ; binaires précompilés (y compris Apple Silicon). Plus lourd à maintenir que Clippy seul (couplé aux API internes `rustc` nightly) → optionnel. |

**Verdict Rust** : **`Clippy`** en standard (zéro surcoût, officiel, parfait pour les workers IA) ; `dylint` uniquement si des règles sur mesure hors Clippy sont nécessaires.

---

## 5. Python : `Ruff` + la révolution 2026 des *type checkers* Rust (`ty` vs `Pyrefly`)

En 2026, le duopole historique `mypy` / `Pyright` a été bouleversé par l'arrivée en version stable `1.0+` de **deux vérificateurs de types écrits en Rust** (`ty` et `Pyrefly`). La règle d'or en Python reste d'associer **un linter** et **un seul vérificateur de types** comme source de vérité en CI.

| Outil | Catégorie | Langage / Licence | Version (déc. 2026) | Forces clés | Limites honnêtes |
|---|---|---|---|---|---|
| **`Ruff`** (Astral) | Linter & Formateur | **Rust** · **MIT** | `v0.16–0.17` | **900+ règles** (Flake8, bugbear, isort, pyupgrade, sous-ensemble Pylint, autofix, formatage Black), **10–260× plus rapide** que les linters Python, binaire statique hors ligne | Analyse AST mono-fichier : pas d'inférence de types inter-modules ni détection de code dupliqué |
| **`ty`** (Astral) | Type checker | **Rust** · **MIT** | **`v1.0.0`** (1ᵉʳ déc. 2026) | **Le plus rapide sur 16/18 benchmarks** (1,46× plus rapide que Pyrefly, 24× plus rapide et -73 % RAM chez OpenAI), cohérence totale avec `Ruff`/`uv`, 95 % de conformité à la suite Python typing, support Pydantic/Django/pytest/`attrs` | Pas de système de plugins (quelques cas avancés Django/DRF ou métaprogrammation moins couverts que `mypy`) ; pas de preset `--strict` unique |
| **`Pyrefly`** (Meta) | Type checker | **Rust** · **MIT** | **`v1.5.x`** (1.0 mai 2026) | **> 1,85 M LOC/s**, adopté par **Google en oct. 2026** (remplace Pytype), utilisé par PyTorch/NumPy/Polars, outillage de migration remarquable (`pyrefly init`, `pyrefly infer` pour annoter du code non typé), **socle du moteur SAST `Pysa`** | Sans fichier de config, démarre en preset `basic` permissif → toujours configurer `default`/`strict` explicitement en CI |
| **`basedpyright`** | Type checker | TS / Node.js · MIT | Mature | Fork communautaire strict de Pyright (`recommended`/`strict`/`all`), baselines | Runtime Node.js plus lent et plus gourmand en RAM en CI que `ty` / `Pyrefly` |
| **`mypy`** | Type checker | Python (+ parseur Rust Ruff) · MIT | **`v2.4.x`** (2.0 mai 2026) | Parseur Rust + exécution parallèle en v2.x ; **écosystème de plugins inégalé** (Django/DRF, SQLAlchemy) | Reste nettement plus lent à froid que `ty`/`Pyrefly`, pas de LSP intégré |
| **`Pylint`** | Linter | Python · GPL-2.0 | Mature / Legacy | Inférence inter-modules, cycles d'imports, détection de code dupliqué | Très lent (secondes à minutes), largement redondant avec `Ruff` + type checker |

**Verdict Python** : **`Ruff`** est le choix incontournable pour le linting. Pour le typage statique, **`ty 1.0`** (vitesse maximale, stack Astral cohérente) ou **`Pyrefly 1.5+`** (particulièrement pertinent si MCA active `Pysa` pour le SAST Python ou audite des bases peu typées). `mypy 2.4+` reste le repli pragmatique pour les projets utilisant des plugins mypy spécifiques.

---

## 6. Java : `Error Prone` + `NullAway` (JSpecify) + `PMD 7` + `SpotBugs`

En Java, les meilleurs outils open source inspectent **trois couches complémentaires** (compilation `javac`, AST source, bytecode `.class`) et s'exécutent dans l'image de build Java du projet (Maven/Gradle, JDK 21+).

| Outil | Couche d'analyse | Version (fin 2026) | Licence | Forces clés | Limites honnêtes |
|---|---|---|---|---|---|
| **`Error Prone`** (Google) | Plugin `javac` (compilation) | **`2.52.x`** (JDK 21+) | **Apache-2.0** | Accès complet aux types et symboles `javac`, **taux de faux positifs très bas**, échoue tôt à la compilation, correctifs suggérés | Exige JDK 21+ pour tourner (cross-compilation possible vers JDK plus anciens) ; options `javac` spécifiques parfois nécessaires avec Lombok |
| **`NullAway`** (Uber) | Plugin `Error Prone` (`javac`) | **`0.14.x`** | **MIT** | Prévention ultra-rapide des `NullPointerException` ; **standard de fait en 2026 avec JSpecify 1.0** (adopté par **Spring Framework 7 / Spring Boot 4**) | Dépend d'`Error Prone` ; pragmatique (*soundy*) aux frontières avec des bibliothèques non annotées |
| **`PMD`** (+ `CPD`) | Source code (AST + types) | **`7.30.x`** (Java jusqu'à 27) | **BSD** | Architecture PMD 7 entièrement réécrite (plus de problèmes de classloader), excellent sur code smells, code mort, complexité et **détection de copier-coller (`CPD`)** | Aucune règle activée par défaut → nécessite un ruleset curaté (`quickstart.xml` ou ruleset MCA) |
| **`SpotBugs`** | Bytecode compilé (`.class`) | **`4.10.x`** (JDK 11+) | **LGPL-2.1** | Voit exactement ce que la JVM exécute : fort sur concurrence, fuites de ressources, contrats `equals`/`hashCode`, sortie **SARIF** | Surcoût de temps sur gros multi-modules ; peut nécessiter un filtre XML pour limiter le bruit |
| **`Checkstyle`** / **`Spotless`** | Tokens / Formatage | `Checkstyle 14.x` | LGPL / Apache-2.0 | En 2026, `Spotless` (`google-java-format`) assure le formatage automatique et réduit `Checkstyle` aux conventions non formatables (nommage, imports interdits) | Hors périmètre « bugs » strict de la porte bloquante |

**Verdict Java** : pour remplacer la qualité SonarQube en Java, la combinaison recommandée par l'industrie en 2026 est **`javac -Xlint:all` + `Error Prone` + `NullAway` (JSpecify)** (bugs et null-safety à la compilation) + **`PMD 7`** (maintenabilité/code mort) + **`SpotBugs`** (bugs bytecode).

---

## 7. Kotlin : Compilateur K2 (`extraWarnings`) + `Detekt 2.0` + `Konsist`

Fin 2026, l'écosystème Kotlin a achevé sa bascule vers le **compilateur K2** et la **Kotlin Analysis API**, rendant obsolètes les anciens outils basés sur K1.

| Outil | Couche d'analyse | Version (déc. 2026) | Licence | Forces clés | Limites honnêtes |
|---|---|---|---|---|---|
| **Compilateur K2 (`extraWarnings`)** | Compilateur officiel Kotlin (`2.1`–`2.5`) | Kotlin **`2.5.0`** | **Apache-2.0** | **Coût nul** (tourne pendant la compilation) : code mort, variables inutilisées, nullabilité interop, et **vérificateur de valeur de retour inutilisée stabilisé en Kotlin 2.5** ; pilotage fin par `-Xwarning-level` | Ne gère ni la complexité cyclomatique/cognitive, ni les code smells avancés, ni les règles d'architecture |
| **`Detekt 2.0`** (`dev.detekt`) | **Kotlin Analysis API** (K2) | **`2.0.0-alpha.7`** *(recommandée par les mainteneurs)* ; `1.23.8` (K1 legacy) | **Apache-2.0** | Principal analyseur statique Kotlin : complexité, exceptions avalées, pièges coroutines, bugs potentiels, sortie **SARIF**, support Kotlin 2.4+, JDK 25, Gradle 9 | `2.0` encore étiquetée `alpha.7` fin 2026 (mais **`1.23.8` casse sur Kotlin 2.2–2.5 / JDK 25** car bloquée sur K1) ; mode résolution de types plus lent |
| **`ktlint`** / **`ktfmt`** | Formatage & style | `ktlint 1.8.0` / `2.0-ALPHA-5` (`io.github.ktlint.core`) | MIT / Apache-2.0 | Formatage standard ; `ktfmt` privilégié par de grandes équipes (ex. Block/Square 2026) pour un formatage 100 % déterministe sans conflit IDE | Formatage seul (pas de détection de bugs) ; `diktat` est déprécié |
| **`Konsist`** | Tests d'architecture (JUnit 5 / Kotest) | **`1.0.0-beta.1`** (gel API nov. 2026) | **Apache-2.0** | Exprime les règles d'architecture, couches hexagonales et conventions de nommage en tests Kotlin lisibles ; 150× plus rapide en `1.0-beta` | Règles propres à chaque projet (pas un linter générique clé en main) |

**Verdict Kotlin** : **`extraWarnings` + `allWarningsAsErrors`** (compilateur K2) + **`Detekt 2.0`** (`dev.detekt`, SARIF) en socle qualité, avec `Konsist` en option par projet.

---

## 8. Restitution de la couverture des tests sans SonarQube

Dans MCA, la couverture des tests est **informative et non bloquante** (`MCA-156`). Tous les langages cibles produisent nativement des formats standards hors ligne :
- **JS/TS** : `LCOV` (`node --test --experimental-test-coverage` / Vitest / c8) ;
- **Go** : `go test -coverprofile=coverage.out` ;
- **Rust** : `cargo-llvm-cov` (`LCOV`) ;
- **Python** : `pytest-cov` / `coverage.py` (`Cobertura` / `LCOV`) ;
- **Java / Kotlin** : `JaCoCo` / `Kover` (`XML` / `Cobertura`).

**Comparatif des options** :
- **Parsing natif dans `mca-ci-step` (Go)** : zéro binaire externe, zéro dépendance réseau, restitution directe du pourcentage global et par fichier dans le commentaire PR Forgejo et les artefacts.
- **`octocov`** (Go, MIT) : outil riche, mais son intégration de commentaires PR est historiquement centrée sur GitHub → surdimensionné pour Forgejo dans MCA.

---

## 9. Sources vérifiées (décembre 2026)

- **JS/TS** : [Biome v2.6](https://biomejs.dev/blog/biome-v2-6/), [`biomejs/biome`](https://github.com/biomejs/biome), [Oxc / Oxlint (`tsgolint`, `tsrs`)](https://oxc.rs/), [`oxc-project/oxc`](https://github.com/oxc-project/oxc), [ESLint v10](https://eslint.org/), [SonarJS v4](https://github.com/SonarSource/SonarJS)
- **Go** : [`golangci-lint` v2](https://golangci-lint.run/), [`staticcheck`](https://staticcheck.dev/), [Go 1.26 `go fix` / `modernize`](https://go.dev/)
- **Rust** : [`rust-lang/rust-clippy`](https://github.com/rust-lang/rust-clippy), [`trailofbits/dylint`](https://github.com/trailofbits/dylint)
- **Python** : [`astral-sh/ruff`](https://github.com/astral-sh/ruff), [Astral `ty` 1.0](https://astral.sh/), [`facebook/pyrefly`](https://github.com/facebook/pyrefly), [`basedpyright`](https://docs.basedpyright.com/), [`mypy` 2.x](https://mypy-lang.org/)
- **Java** : [Google Error Prone](https://errorprone.info/), [Uber NullAway](https://github.com/uber/NullAway), [PMD 7](https://pmd.github.io/), [SpotBugs 4.10](https://spotbugs.github.io/)
- **Kotlin** : [Kotlin Compiler `extraWarnings` / K2](https://kotlinlang.org/), [Detekt 2.0](https://detekt.dev/), [`ktlint`](https://github.com/pinterest/ktlint), [`LemonAppDev/konsist`](https://github.com/LemonAppDev/konsist)
