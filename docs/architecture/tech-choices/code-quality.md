# Choix technologiques — Catégorie 1 : Qualité de code, bugs et linters

> **Sommaire général** : [`README.md`](README.md) · **Étude de marché détaillée (sources 2026)** : [`../options/code-quality-market-study.md`](../options/code-quality-market-study.md)

Cette fiche fixe les choix technologiques de MCA pour la détection des **bugs idiomatiques, défauts de typage, erreurs de concurrence et problèmes de maintenabilité** — c'est-à-dire le remplacement du cœur « Qualité & Bugs » historiquement porté par SonarQube Community, sur les **6 langages cibles**.

Elle ne couvre **ni** les failles de sécurité applicatives SAST ([`sast.md`](sast.md)) **ni** les vulnérabilités de dépendances tierces SCA ([`sca.md`](sca.md)).

---

## 1. Principes retenus pour MCA

1. **Un linter natif rapide par écosystème plutôt qu'un serveur monolithique** : SonarQube Community consommait ~2,9 Go de RAM au repos, 81 s au démarrage, ~1 115 Mo d'images et ne pouvait pas être rejoué localement dans le worker IA. Les linters natifs Rust/Go et les analyseurs compilateur s'exécutent en quelques millisecondes à quelques secondes, hors ligne, à l'identique en CI et dans le worker IA.
2. **Séparer les bugs bloquants du formatage cosmétique** : la porte qualité bloque les bugs avérés (`correctness`, erreurs compilateur, fuites de ressources, concurrence), pas le style purement esthétique sauf convention explicite du projet.
3. **Un seul vérificateur de types comme source de vérité par langage** : pour les langages à typage graduel ou optionnel (Python, TS), ne jamais faire bloquer deux vérificateurs de types concurrents sur la même CI afin d'éviter les diagnostics contradictoires.
4. **Couverture des tests découplée de SonarQube** : la couverture reste informative et non bloquante (`MCA-156`), lue directement par `mca-ci-step` en Go à partir des formats standards (`LCOV`, Go `coverprofile`, `JaCoCo` / `Kover`, `Cobertura`), sans serveur externe.

---

## 2. Choix retenus par langage (6 langages cibles)

| Langage | Outil(s) principal(aux) retenu(s) | Couche d'analyse | Statut MCA | Raisons clés & conditions |
|---|---|---|---|---|
| **JS / TS** | **`Biome 2.6.10`** (`correctness` + règles sélectionnées) | CST + inférence `Biotype` (`salsa`), Rust, MIT/Apache-2.0 | **Qualifié `GO` (L0 `MCA-411`)** | Binaire statique `musl`, zéro Node.js, ~50 ms / ~35 Mio RSS, remplace `javascript:S2688` (`=== NaN`) de Sonar. *Réserve* : si un projet exige une parité TypeScript 7 *type-aware* stricte dans un conteneur disposant déjà de Node.js, **`Oxlint` + `tsrs`** est l'alternative documentée. |
| **Go** | **`golangci-lint v2`** (`v2.15+`) + `go vet` | AST + types Go (`staticcheck`, `govet`, `modernize`, `errcheck`, `revive`), Go, GPL-3.0 | **Acquis (déjà utilisé par MCA)** ; cible projets `MCA-160` | Agrégateur standard de l'écosystème Go, une seule passe de parsing/typage, sortie SARIF/JSON, hors ligne. *(Fournit aussi le SAST `gosec` dans le même binaire.)* |
| **Rust** | **`Clippy`** (`cargo clippy --all-targets -- -D warnings`) | Compilateur `rustc` (HIR/types), Rust, MIT/Apache-2.0 | **Cible (`MCA-160`)** | Officiel, livré avec la chaîne Rust, zéro outil tiers requis, excellent garde-fou déterministe face au code généré par IA (`correctness`, `suspicious`, `perf` + sélection `pedantic`/`restriction`). Option **`dylint`** (Trail of Bits) uniquement si des règles d'entreprise sur mesure sont requises. |
| **Python** | **`Ruff`** (linter) + **`ty`** *(ou **`Pyrefly`**)* (typage) | AST Rust (900+ règles) + type checker Rust, MIT | **Cible (`MCA-160`)** | 100 % Rust, binaire statique hors ligne, démarrage en millisecondes. `ty 1.0` (Astral) s'aligne naturellement avec `Ruff` ; `Pyrefly 1.5+` (Meta) s'impose si l'on active aussi le SAST `Pysa` ou sur des dépôts peu typés (`pyrefly infer`). |
| **Java** | **`Error Prone`** + **`NullAway`** (JSpecify) + **`PMD 7`** + **`SpotBugs`** | Plugin `javac` (JDK 21+) + AST source + bytecode `.class`, Apache-2.0 / MIT / BSD / LGPL-2.1 | **Cible (`MCA-160`)** | Couches complémentaires exécutées dans l'image de build Java du projet : `Error Prone` + `NullAway` arrêtent les bugs et NPE à la compilation avec quasi zéro faux positif ; `PMD 7` couvre les défauts de maintenabilité/duplication ; `SpotBugs` vérifie le bytecode (concurrence, fuites). |
| **Kotlin** | **Compilateur K2 (`extraWarnings` + `allWarningsAsErrors`)** + **`Detekt 2.0`** | Compilateur K2 + Kotlin Analysis API, Apache-2.0 | **Cible (`MCA-160`)** | Zéro surcoût pour les contrôles compilateur K2 (Kotlin 2.1–2.5) ; **`Detekt 2.0`** (`dev.detekt`, basé sur la Kotlin Analysis API) remplace `1.23.x` bloqué sur K1 et produit du SARIF. Option **`Konsist`** si un projet veut tester des règles d'architecture en tests unitaires. |

---

## 3. Ce qui est volontairement écarté en qualité de code

- **SonarQube Community Build** : retiré dans `MCA-411` (coût mémoire/disque/démarrage disproportionné, non rejouable localement par le worker IA).
- **ESLint v10** en socle générique `mca-ci-tools` : impose un runtime Node.js complet et reste 25× à 100× plus lent que `Biome`/`Oxlint` ; réservé uniquement au cas où un projet applicatif spécifique dépendrait de plugins npm *type-aware* impossibles à porter.
- **`Pylint`** comme linter par défaut Python : trop lent et largement remplacé par `Ruff` + `ty`/`Pyrefly` (éventuellement limité à un usage ponctuel sur la détection de cycles d'imports ou de code dupliqué).
- **`diktat`** (Kotlin) : déprécié.
- **`octocov`** (couverture) : publication de commentaires PR centrée sur GitHub ; dans MCA (Forgejo), la lecture des rapports de couverture est plus simple et sans dépendance directement en Go dans `mca-ci-step`.

---

## 4. Garde-fous d'intégration dans MCA

- **Configuration maîtrisée par la plateforme** : la porte qualité charge une configuration de référence MCA (les dépôts applicatifs ne peuvent pas désactiver silencieusement les règles `correctness` bloquantes).
- **Neutralisation des contournements IA** : les directives d'ignorance locales (`// biome-ignore`, `//nolint`, `# noqa`, `#[allow(...)]`, `@Suppress`) sur des règles bloquantes doivent être contrôlées ou journalisées afin qu'un agent IA répare la cause plutôt que masquer le diagnostic.
- **Comportement *fail-closed*** : un échec de parsing, une erreur de configuration ou un fichier attendu non analysé doit faire échouer l'étape en `unavailable`, jamais passer au vert.
