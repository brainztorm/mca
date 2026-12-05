# Choix technologiques — Catégorie 1 : Qualité de code, bugs et linters

> **Vue fonctionnelle** : [`functional-overview.md`](functional-overview.md) · **Sommaire des choix** : [`README.md`](README.md) · **Vocabulaire** : [`README.md#3-vocabulaire-commun`](README.md#3-vocabulaire-commun) · **Glossaire MCA** : [`../../manuals/glossary.md`](../../manuals/glossary.md) · **Étude de marché détaillée** : [`../options/code-quality-market-study.md`](../options/code-quality-market-study.md)

Cette fiche fixe et justifie les choix technologiques de MCA pour la détection des **erreurs de programmation courantes, défauts de typage, erreurs de concurrence et problèmes de maintenabilité** — c'est-à-dire le remplacement du cœur « Qualité & Bugs » historiquement porté par SonarQube Community, sur les **6 langages cibles**.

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
> Un **linter** relit automatiquement le code source sans l'exécuter pour détecter des bugs probables (comparaison toujours fausse comme `x === NaN`, promesse asynchrone oubliée, variable jamais initialisée, combinaison React invalide) et des problèmes de maintenabilité. Un **vérificateur de types** (*type checker*) contrôle en plus que les données manipulées respectent les types attendus. La **couverture de tests** mesure enfin la proportion du code effectivement exercée par les tests unitaires (indicateur informatif dans MCA, jamais bloquant).
> **Pourquoi c'est important dans MCA** : ces outils rapides servent de garde-fou déterministe sur le code écrit par les développeurs comme par l'agent IA de réparation, tout en remplaçant un serveur SonarQube lourd et non rejouable localement par l'IA.

---

## 1. Principes retenus pour MCA

1. **Un linter natif rapide par écosystème plutôt qu'un serveur monolithique** : SonarQube Community consommait ~2,9 Go de RAM au repos, 81 s au démarrage, ~1 115 Mo d'images et ne pouvait pas être rejoué localement dans le worker IA. Les linters natifs Rust/Go (`Biome`, `golangci-lint`, `Ruff`) et les analyseurs intégrés aux compilateurs (`Error Prone`, K2, `Clippy`) sont plus précis sur les bugs que des moteurs de motifs génériques comme `Opengrep`, car ils connaissent les types et les règles sémantiques du langage.
2. **Séparer les bugs bloquants du formatage cosmétique** : la porte qualité bloque les bugs avérés (catégorie `correctness`, erreurs compilateur, fuites de ressources, concurrence), pas le style purement esthétique sauf convention explicite du projet.
3. **Un seul vérificateur de types comme source de vérité par langage** : pour les langages à typage graduel ou optionnel (Python, TypeScript), ne jamais faire bloquer deux vérificateurs de types concurrents sur la même CI afin d'éviter les diagnostics contradictoires.
4. **Contrôle automatisé en deux temps pour les langages compilés (`MCA-411`, décision `23.1`)** : pour **Java, Kotlin et Rust**, compiler exécute déjà du code du projet (scripts Gradle, processeurs d'annotations, `build.rs`) et dépasse souvent les `2 Gi` de l'agent IA. La plateforme exécute donc **automatiquement** (1) les contrôles sur sources avant exécution (rejoués à l'identique par l'agent IA), puis (2) les contrôles qualité compilés (`Error Prone`, K2, `Clippy`) dans un job CI isolé sans réseau ni secret, dont l'agent IA reçoit le rapport. Tous les constats restent publiés dans Forgejo afin qu'un humain puisse les consulter et donner son avis s'il le souhaite.
5. **Couverture des tests découplée de SonarQube (`MCA-411`, décision `2.1`)** : la couverture reste informative et non bloquante (`MCA-156`), lue directement en Go dans `mca-ci-step` à partir des formats standards (`LCOV` en JS/TS avec mesure initiale unique puis réutilisation du rapport de la PR fusionnée ; `coverprofile` en Go, `JaCoCo` / `Kover` en Java/Kotlin, `Cobertura` en Python), sans serveur externe.

---

## 2. Choix retenus et justifiés par langage (6 langages cibles)

| Langage | Outil(s) principal(aux) retenu(s) | Couche d'analyse | Statut MCA | Raisons clés & conditions |
|---|---|---|---|---|
| **JS / TS** | **`Biome 2.6.10`** (règles `correctness` bloquantes + `noGlobalEval` bloquant `31.4` + 5 diagnostics React / `security` natifs sûrs en informatif) | CST (arbre syntaxique complet) + modèle sémantique + inférence `Biotype`, Rust, MIT/Apache-2.0 | **Qualifié `GO` (L0 `MCA-411`)** | Indispensable pour les **bugs JS/TS** (remplace le cœur qualité de SonarQube, ex. `x === NaN`, promesses oubliées, combinaisons React interdites) : binaire statique `musl` (compatible Alpine et Debian sans Node.js), ~50 ms et ~35 Mio de RAM. `Opengrep` ne remplace pas `Biome` sur la qualité/bugs. Puisque `Biome` tourne déjà, il porte aussi sans surcoût l'interdiction directe d'`eval()` (`noGlobalEval`, `31.4`, symétrique à `Ruff S307` en Python). Les greffons SAST `Biome` ne sont pas utilisés (`30.1`). |
| **Go** | **`golangci-lint v2`** (`v2.15+`, liste fermée incluant `errcheck`, `staticcheck`, `govet`, `modernize`) + `go vet` | AST + types Go, Go, GPL-3.0 | **Acquis (déjà utilisé par MCA)** ; cible projets `MCA-160` | Agrégateur standard de l'écosystème Go, une seule passe typée, sortie **SARIF**/JSON, 100 % hors ligne (`GOTOOLCHAIN=local`). `gosec` est désactivé dans `golangci-lint` (lancé en binaire autonome pour le SAST, `27.1`) ; `errcheck` traite les erreurs ignorées. |
| **Rust** | **`Clippy`** (liste fermée : `clippy::correctness` + `clippy::suspicious`, jamais `-D warnings`) | Compilateur `rustc` (HIR + types), Rust, MIT/Apache-2.0 | **Cible (`MCA-160`)**, CI post-build (`23.1`) | Officiel, livré avec la chaîne Rust, zéro outil tiers requis, excellent garde-fou face au code IA. Exécuté dans le job CI isolé après compilation (`23.1`). Éviter `-D warnings` global pour ne pas casser les montées automatiques Renovate. |
| **Python** | **`Ruff`** (`--isolated`, liste fermée bloquante) + **`ty`** (informatif par défaut) | AST Rust + vérificateur de types Rust, MIT | **Cible (`MCA-160`)** | 100 % Rust, binaires statiques hors ligne, démarrage en millisecondes. `ty` (même éditeur que `Ruff`) remplace `Pyrefly` dès lors que `Pysa` n'est pas retenu (`32.1`). Vérification de types informative par défaut sur les dépôts peu typés pour éviter les faux blocages. |
| **Java** | **`javac`** + **`Error Prone`** (liste fermée bloquante) + **`NullAway`** (si projet annoté JSpecify) | Plugin compilateur `javac`, Apache-2.0 / MIT | **Cible (`MCA-160`)**, CI post-build (`23.1`) | Arrête les bugs et erreurs `NullPointerException` directement à la compilation avec quasi zéro faux positif, dans le job CI isolé (`23.1`). **`SpotBugs` et `PMD` sont retirés** (`MCA-411`, décision `33.1`) : doublons, bruit de style et cohérence avec le choix de ne pas embarquer `SpotBugs` en SAST. |
| **Kotlin** | **Compilateur K2** (liste fermée de diagnostics bloquants, jamais `allWarningsAsErrors`) + **`Detekt 2.0`** (informatif) | Compilateur K2 + Kotlin Analysis API, Apache-2.0 | **Cible (`MCA-160`)**, CI post-build (`23.1`) | Zéro surcoût pour les contrôles K2 (liste fermée pour préserver les montées Renovate) ; `Detekt 2.0` produit du **SARIF** et reste informatif tant qu'il est en pré-version. `Konsist` écarté (conventions d'architecture, pas bugs). |

---

## 3. Ce qui est volontairement écarté en qualité de code

- **SonarQube Community Build** : retiré dans `MCA-411` (`1.1`) — coût mémoire/disque/démarrage disproportionné, non rejouable localement par le worker IA.
- **ESLint v10** en socle générique `mca-ci-tools` : impose un environnement Node.js complet et reste 25× à 100× plus lent que `Biome` ; réservé au cas exceptionnel d'un projet exigeant des plugins npm impossibles à porter.
- **`SpotBugs` et `PMD`** en Java (`33.1`) : redondants avec `Error Prone` sur les bugs de compilation ; retirer `SpotBugs` de la qualité évite de réintroduire un outil post-build peu entretenu déjà écarté en SAST.
- **`Pyrefly`** en Python : n'a plus d'avantage face à `ty` depuis que `Pysa` est écarté (`32.1`).
- **`Pylint`** (Python) : trop lent et remplacé par `Ruff` + `ty`.
- **`diktat`** et **`Konsist`** (Kotlin) : déprécié pour le premier, conventions de style plutôt que bugs pour le second.
- **`octocov`** (couverture) : centré sur GitHub ; dans MCA (Forgejo), la lecture LCOV native en Go dans `mca-ci-step` (`2.1`) est plus simple et sans dépendance.

---

## 4. Garde-fous d'intégration dans MCA

- **Configuration maîtrisée par la plateforme** : la porte qualité charge une configuration de référence MCA (les dépôts applicatifs ne peuvent pas désactiver silencieusement les règles `correctness` bloquantes).
- **Neutralisation des contournements IA** : les directives d'ignorance locales (`// biome-ignore`, `//nolint`, `# noqa`, `#[allow(...)]`, `@Suppress`) sur des règles bloquantes sont bloquées ou contrôlées afin qu'un agent IA répare la cause plutôt que de masquer le diagnostic.
- **Comportement sûr en cas d'incident (*fail-closed*)** : un échec de lecture du code, une erreur de configuration ou un fichier attendu non analysé fait passer l'étape en statut `unavailable` (indisponible), jamais au vert par défaut.
