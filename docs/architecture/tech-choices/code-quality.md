# Choix technologiques — Catégorie 1 : Qualité de code, bugs et linters

> **Vue fonctionnelle** : [`functional-overview.md`](functional-overview.md) · **Sommaire des choix** : [`README.md`](README.md) · **Vocabulaire** : [`README.md#3-vocabulaire-commun`](README.md#3-vocabulaire-commun) · **Glossaire MCA** : [`../../manuals/glossary.md`](../../manuals/glossary.md) · **Étude de marché détaillée** : [`../options/code-quality-market-study.md`](../options/code-quality-market-study.md)

Cette fiche fixe les choix technologiques de MCA pour la détection des **erreurs de programmation courantes, défauts de typage, erreurs de concurrence et problèmes de maintenabilité** — c'est-à-dire le remplacement du cœur « Qualité & Bugs » historiquement porté par SonarQube Community, sur les **6 langages cibles**.

Elle ne couvre **ni** les failles de sécurité applicatives SAST ([`sast.md`](sast.md)) **ni** les vulnérabilités de dépendances tierces SCA ([`sca.md`](sca.md)).

### Où se situe ce contrôle dans la chaîne MCA ?

```mermaid
flowchart LR
    PR["Pull Request<br/>Renovate · Dev · IA"] --> SCA["3. SCA<br/>Dépendances"]
    SCA --> QUAL["▶ 1. Qualité & bugs ◀<br/>(cette fiche)"]
    QUAL --> SAST["2. SAST<br/>Sécurité du code"]
    SAST --> BUILD["Tests & Image"]
    BUILD --> PROD["Préprod → Prod"]
    style QUAL fill:#1d4ed8,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
```

> **En bref — De quoi parle-t-on et à quoi ça sert dans MCA ?**
> Un **linter** relit automatiquement le code source sans l'exécuter pour détecter des bugs probables (comparaison toujours fausse comme `x === NaN`, promesse asynchrone oubliée, variable jamais initialisée) et des problèmes de maintenabilité. Un **vérificateur de types** (*type checker*) contrôle en plus que les données manipulées respectent les types attendus. La **couverture de tests** mesure enfin la proportion du code effectivement exercée par les tests unitaires (indicateur informatif dans MCA, jamais bloquant).
> **Pourquoi c'est important dans MCA** : ces outils rapides servent de garde-fou déterministe sur le code écrit par les développeurs comme par l'agent IA de réparation, tout en remplaçant un serveur SonarQube lourd et non rejouable localement par l'IA.

---

## 1. Principes retenus pour MCA

1. **Un linter natif rapide par écosystème plutôt qu'un serveur monolithique** : SonarQube Community consommait ~2,9 Go de RAM au repos, 81 s au démarrage, ~1 115 Mo d'images et ne pouvait pas être rejoué localement dans le worker IA. Les linters natifs Rust/Go et les analyseurs intégrés aux compilateurs s'exécutent en quelques millisecondes à quelques secondes, hors ligne, à l'identique en CI et dans le worker IA.
2. **Séparer les bugs bloquants du formatage cosmétique** : la porte qualité bloque les bugs avérés (catégorie `correctness`, erreurs compilateur, fuites de ressources, concurrence), pas le style purement esthétique sauf convention explicite du projet.
3. **Un seul vérificateur de types comme source de vérité par langage** : pour les langages à typage graduel ou optionnel (Python, TypeScript), ne jamais faire bloquer deux vérificateurs de types concurrents sur la même CI afin d'éviter les diagnostics contradictoires.
4. **Couverture des tests découplée de SonarQube** : la couverture reste informative et non bloquante (`MCA-156`), lue directement par `mca-ci-step` en Go à partir des formats standards produits par les outils de chaque langage (`LCOV` en JS/TS, `coverprofile` en Go, `JaCoCo` / `Kover` en Java/Kotlin, `Cobertura` en Python), sans serveur externe.

---

## 2. Choix retenus par langage (6 langages cibles)

| Langage | Outil(s) principal(aux) retenu(s) | Couche d'analyse | Statut MCA | Raisons clés & conditions |
|---|---|---|---|---|
| **JS / TS** | **`Biome 2.6.10`** (règles `correctness` + sélection ciblée) | CST (arbre syntaxique complet) + inférence de types `Biotype` (`salsa`), Rust, MIT/Apache-2.0 | **Qualifié `GO` (L0 `MCA-411`)** | Binaire statique `musl` (compatible Alpine et Debian sans dépendance système), zéro Node.js, ~50 ms et ~35 Mio de mémoire (RSS), remplace la règle `javascript:S2688` (`=== NaN`) de Sonar. *Réserve* : si un projet exige une vérification de types (*type-aware*) stricte alignée sur TypeScript 7 dans un conteneur disposant déjà de Node.js, **`Oxlint` + `tsrs`** est l'alternative documentée. |
| **Go** | **`golangci-lint v2`** (`v2.15+`) + `go vet` | AST (arbre syntaxique) + types Go (`staticcheck`, `govet`, `modernize`, `errcheck`, `revive`), Go, GPL-3.0 | **Acquis (déjà utilisé par MCA)** ; cible projets `MCA-160` | Agrégateur standard de l'écosystème Go, une seule passe d'analyse et de typage, sortie standard **SARIF**/JSON, 100 % hors ligne. Licence copyleft `GPL-3.0` acceptée par MCA (fourniture des sources assumée). |
| **Rust** | **`Clippy`** (liste fermée de lints fiables : `correctness`, `suspicious`, sélection ciblée) | Compilateur `rustc` (représentation interne HIR et système de types), Rust, MIT/Apache-2.0 | **Cible (`MCA-160`)** | Officiel, livré avec la chaîne Rust, zéro outil tiers requis, excellent garde-fou déterministe face au code généré par IA. Éviter `-D warnings` global (casse les montées automatiques Renovate à chaque nouvelle version de Rust). Option **`dylint`** uniquement si des règles sur mesure hors Clippy sont requises. |
| **Python** | **`Ruff`** (linter) + **`ty`** *(ou **`Pyrefly`**)* (vérificateur de types) | AST Rust (900+ règles) + vérificateur de types Rust, MIT | **Cible (`MCA-160`)** | 100 % Rust, binaire statique hors ligne, démarrage en millisecondes. `ty 1.0` (Astral) s'aligne naturellement avec `Ruff` ; `Pyrefly 1.5+` (Meta) s'impose sur des dépôts peu typés (`pyrefly infer`). Vérification de types informative par défaut sur les dépôts peu typés pour éviter les faux blocages. |
| **Java** | **`Error Prone`** + **`NullAway`** (annotations JSpecify) + **`PMD 7`** + **`SpotBugs`** | Plugin du compilateur `javac` (JDK 21+) + AST source + bytecode `.class`, Apache-2.0 / MIT / BSD / LGPL-2.1 | **Cible (`MCA-160`)** | Couches complémentaires exécutées en CI dans l'image de build Java du projet : `Error Prone` + `NullAway` arrêtent les bugs et erreurs de pointeur nul (`NullPointerException`, NPE) à la compilation avec quasi zéro faux positif ; `PMD 7` et `SpotBugs` complètent en informatif (maintenabilité, concurrence, fuites). |
| **Kotlin** | **Compilateur K2** (diagnostics ciblés `-Xwarning-level`) + **`Detekt 2.0`** | Compilateur K2 + Kotlin Analysis API, Apache-2.0 | **Cible (`MCA-160`)** | Zéro surcoût pour les contrôles compilateur K2 (liste fermée pour ne pas casser les montées Kotlin Renovate) ; **`Detekt 2.0`** (`dev.detekt`, basé sur la Kotlin Analysis API) remplace `1.23.x` bloqué sur K1 et produit du **SARIF**. Option **`Konsist`** si un projet veut tester des règles d'architecture en tests unitaires. |

---

## 3. Ce qui est volontairement écarté en qualité de code

- **SonarQube Community Build** : retiré dans `MCA-411` (coût mémoire/disque/démarrage disproportionné, non rejouable localement par le worker IA).
- **ESLint v10** en socle générique `mca-ci-tools` : impose un environnement Node.js complet et reste 25× à 100× plus lent que `Biome`/`Oxlint` ; réservé uniquement au cas où un projet applicatif spécifique dépendrait de plugins npm *type-aware* impossibles à porter.
- **`Pylint`** comme linter par défaut Python : trop lent et largement remplacé par `Ruff` + `ty`/`Pyrefly` (éventuellement limité à un usage ponctuel sur la détection de cycles d'imports ou de code dupliqué).
- **`diktat`** (Kotlin) : déprécié.
- **`octocov`** (couverture) : publication de commentaires PR centrée sur GitHub ; dans MCA (Forgejo), la lecture des rapports de couverture est plus simple et sans dépendance directement en Go dans `mca-ci-step`.

---

## 4. Garde-fous d'intégration dans MCA

- **Configuration maîtrisée par la plateforme** : la porte qualité charge une configuration de référence MCA (les dépôts applicatifs ne peuvent pas désactiver silencieusement les règles `correctness` bloquantes).
- **Neutralisation des contournements IA** : les directives d'ignorance locales (`// biome-ignore`, `//nolint`, `# noqa`, `#[allow(...)]`, `@Suppress`) sur des règles bloquantes doivent être contrôlées ou journalisées afin qu'un agent IA répare la cause plutôt que de masquer le diagnostic.
- **Comportement sûr en cas d'incident (*fail-closed*)** : un échec de lecture du code, une erreur de configuration ou un fichier attendu non analysé doit faire passer l'étape en statut `unavailable` (indisponible), jamais au vert par défaut.
