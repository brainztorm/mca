# Étude de marché — Analyse statique de code, couverture des tests et modules activables pour MCA

Ce document compare les solutions open source et gratuites permettant de remplacer ou compléter SonarQube dans la chaîne MCO/MCS de MCA (MCA-411), en couvrant l'analyse statique de code, la restitution de la couverture des tests et l'activation/désactivation modulaire depuis la console.

---

## 1. Objet, périmètre et contraintes retenues

Cette étude répond au cadrage validé dans MCA-411 :

1. **Cœur de métier visé** : remplacer ce qui fait réellement la valeur de SonarQube au quotidien sur une chaîne MCO/MCS — détection des **bugs évidents**, détection des **vulnérabilités de code (SAST)**, **porte qualité binaire sur PR** exploitable par la réparation IA, et **restitution de la couverture des tests** (non bloquante). Une légère régression sur les fonctions annexes de SonarQube (portefeuilles multi-équipes, historique pluriannuel Elasticsearch, calcul de dette en jours-homme) est assumée ; les contrôles complémentaires (secrets, Dockerfile/Kubernetes) sont un bonus apprécié.
2. **Objectif produit prioritaire** : conserver une **stack MCO/MCS solide**, déterministe, souveraine et simple à exploiter dans un dépôt `infra-gitops` (`docs/vision.md`).
3. **Préférence technologique** : privilégier des outils écrits en **Go ou Rust** (binaire natif autonome, démarrage en millisecondes, faible empreinte), sans écarter un outil d'un autre langage s'il se révèle nettement plus efficace.
4. **Contraintes techniques obligatoires** :
   - exécution **100 % locale** et gratuite (compatible mode hors ligne avec règles embarquées) ;
   - compatibilité native **`linux/arm64`** (Mac Apple Silicon) **et `linux/amd64`** (serveur x86 `miniserver`) ;
   - couverture multi-langages cohérente avec l'évolution de MCA (JavaScript/TypeScript pour `demo-app`, Go pour MCA, Python/Java/Dockerfile pour MCA-160) ;
   - **rejouabilité locale par le worker IA** (`mca-worker-repair`) afin que l'IA vérifie son propre correctif avant de pousser son patch (ce que SonarQube ne permet pas aujourd'hui).
5. **Modularité console** : évaluer comment activer ou désactiver un module de la chaîne depuis `mca-console` sans grever la mémoire ni le temps de démarrage lorsqu'il est éteint (uniquement un peu d'espace disque).

---

## 2. Ce que les équipes utilisent réellement dans SonarQube — et ses limites dans MCA

### 2.1 Le cœur de métier utile

Sur le terrain, l'essentiel de l'usage courant de SonarQube dans une chaîne CI/CD tient en quatre fonctions :

| Fonction cœur | Rôle dans la boucle MCO/MCS de MCA | Utilisé aujourd'hui dans MCA ? |
|---|---|---|
| **Détection de bugs** | Bloquer les défauts logiques, fuites, promesses non gérées, variables mortes | Oui (`bugs == 0` dans la porte `MCA`) |
| **Détection de vulnérabilités SAST** | Bloquer injections, XSS, crypto faible, traversée de chemin, secrets en dur | Oui (`vulnerabilities == 0`), avec mode dégradé « sécurité d'abord » |
| **Restitution structurée par PR** | Alimenter le commentaire PR et fournir au worker IA `(règle, fichier, ligne, message)` | Oui, mais **l'IA répare à l'aveugle** sans pouvoir rejouer l'analyse |
| **Couverture des tests** | Mesurer et afficher le taux de couverture (non bloquant, MCA-156) | Oui (`lcov.info`), affiché dans l'UI SonarQube sur `main` |

### 2.2 Les limites structurelles de SonarQube Community Build

Au-delà de son empreinte mesurée sur le banc MCA (**2 897 MiB de RAM au repos = 81,3 % de tous les pods**, **81 s de démarrage**, **1,115 Go d'images**, **736 références dans 79 fichiers**), l'analyse de **SonarQube Community Build** met en évidence quatre limites structurelles importantes :

1. **Aucune analyse de PR ni décoration de PR native** : réservées aux éditions payantes (*Developer Edition* et supérieures). MCA doit contourner cette limite en créant puis supprimant un projet temporaire `<projet>-pr<N>` pour chaque PR.
2. **Aucune analyse de flux de données / taint inter-fichiers** : les règles SAST avancées d'injection par propagation de données sont absentes de Community Build (réservées aux éditions commerciales).
3. **Absence de branche LTA** : Community Build suit une cadence mensuelle (`YY.M`) sans version maintenue long terme, et requiert une base PostgreSQL dédiée + Elasticsearch embarqué + JVM Java 21 pour le scanner.
4. **Impossible à rejouer dans le worker IA** : le prompt du worker de réparation indique explicitement que SonarQube n'est pas exécutable localement, ce qui oblige à relancer un pipeline PR complet pour vérifier chaque tentative de correction.

```mermaid
flowchart LR
    subgraph Actuel["Chaîne actuelle avec SonarQube (coût permanent)"]
        SQ["Serveur SonarQube + Elasticsearch + PostgreSQL<br/>~2,9 Go RAM au repos · 81 s démarrage"]
        CI1["Pipeline PR<br/>sonar-scan (JVM) + polling CE"] --> SQ
        AI1["Worker IA (mca-worker-repair)<br/>ne peut PAS rejouer SonarQube"] -. "répare à l'aveugle" .-> CI1
    end

    subgraph Cible["Chaîne cible légère (coût nul au repos)"]
        CI2["Pipeline PR<br/>Analyseur CLI natif (Go/Rust/OCaml)<br/>0 pod permanent · 0 RAM au repos"]
        AI2["Worker IA (mca-worker-repair)<br/>embarque le même binaire CLI"] -- "rejoue localement avant push" --> CI2
    end
```

---

## 3. Panorama du marché : candidats évalués

### 3.1 Moteurs SAST multi-langages autonomes (un outil transversal)

| Outil | Langage | Licence | `arm64` + `amd64` | Hors ligne / local | Bugs / qualité | SAST / Taint | Rejouable IA | Forces & limites honnêtes |
|---|---|---|---|---|---|---|---|---|
| **SonarQube Community Build** *(référence)* | Java + ES + PG | LGPL-3.0 | Oui | Oui (serveur lourd) | Très bon (21 langages) | Basique (pas de taint en CE) | **Non** | Référence connue, UI riche ; mais ~2,9 Go RAM, 81 s boot, pas de PR natif, pas de taint en CE |
| **Bearer CLI** (`v2.1`) | **Go** | **ELv2** *(source-available)* | **Binaires oui** *(image Docker officielle `amd64` seul → image MCA à bâtir)* | **Oui** (470+ règles embarquées) | Faible (centré sécurité) | **Très bon** (OWASP Top 10, CWE Top 25, secrets, flux PII ; intra-fichier en CLI) | **Oui** | **100 % Go**, binaire unique autonome, 7 langages clés (JS/TS, Go, Python, Java, PHP, Ruby), très rapide, mode `--diff`. Limites : peu de détection de bugs purs ; licence ELv2 (gratuit en usage interne, interdit en SaaS vendu) |
| **Opengrep** (`v2.0` / `v2.1`) | OCaml 5 *(zéro Python)* | **LGPL-2.1** *(OSI)* | **Oui** (glibc **et** musl/Alpine) | **Oui** (avec pack de règles local) | Bon (selon règles) | **Excellent** (**taint intra-fichier et inter-fichiers** `--enable-interfile`) | **Oui** | Fork communautaire de Semgrep CE ; binaire natif unique **sans Python**, zéro télémétrie, SARIF/JSON complet, signé Cosign. Limite : le dépôt `opengrep/opengrep-rules` est archivé en lecture seule → il faut versionner un pack de règles local dans MCA |
| **Semgrep CE** | OCaml 5 + **Python 3.10+** | LGPL-2.1 moteur / **Semgrep Rules License v1.0** *(source-available)* | **Oui** (images et wheels) | Oui (règles exportées) | Très bon (registre riche) | Bon (taint intra-fonction uniquement en CE) | **Oui** | Très mature, catalogue communautaire vaste (30+ langages), bugs + SAST. Limites : impose Python 3.10+ dans l'image CI, licence de règles source-available, pas de taint inter-fichiers en CE |
| **Datadog Static Analyzer** (`v0.9.x`) | **Rust** | **Apache-2.0** *(OSI)* | **Oui** (glibc uniquement, pas d'Alpine/musl) | Oui (`-r` + `--rules-with-config`) | Bon (10+ langages) | Bon (AST + règles JS via `deno_core`) | **Oui** | Rapide, Rust, Apache-2.0, SARIF. Limites : conçu autour de l'écosystème Datadog (`--diff-aware` et rulesets gérés liés à un compte Datadog), dépend de `glibc` (incompatible Alpine) |
| **Globstar** (`DeepSource`) | **Go** | **MIT** *(OSI)* | **Oui** | **Oui** (règles intégrées + YAML/Go) | En construction | En construction (`v0.7.2`) | **Oui** | **100 % Go**, MIT pur, 20+ langages (incluant Dockerfile, Bash, Terraform, SQL), API Go pour règles cross-file. Limite : projet jeune (2025), catalogue intégré encore limité face à Bearer ou Semgrep |
| **ast-grep** (`sg`) | **Rust** | **MIT** *(OSI)* | **Oui** | **Oui** | Sur mesure uniquement | Aucun jeu intégré, **pas de taint** | **Oui** | Ultra-rapide, minuscule, 20+ langages, autofix, SARIF. Limite : moteur de requêtes AST sans base de vulnérabilités clé en main |

**Candidats écartés après vérification** :
- **Horusec** (Go) : projet inactif depuis 2023, dépôt plateforme archivé en 2025.
- **CodeQL** (C++/Java) : licence gratuite limitée aux dépôts open source publics ; payant pour dépôts privés d'entreprise.
- **Qlty CLI** (Rust) : licence Fair Source (non OSI) et approche « méta-orchestrateur » réembarquant ~70 outils tiers, contraire à la sobriété visée par MCA.

---

### 3.2 Linters natifs Go / Rust par écosystème (cœur de métier « bugs + qualité »)

Les moteurs SAST multi-langages détectent bien les vulnérabilités, mais sont souvent moins fins que les linters natifs pour les **bugs de code et erreurs idiomatiques**. Les outils récents en **Rust** et **Go** comblent ce manque en quelques millisecondes :

| Écosystème | Outil | Langage | Licence | `arm64` + `amd64` | Capacités clés | Rejouable IA |
|---|---|---|---|---|---|---|
| **JS / TS / HTML / CSS / JSON** | **Biome** (`v2.6.x`) | **Rust** | MIT / Apache-2.0 | **Oui** | 750–840+ règles de bugs/qualité, analyse **inter-fichiers**, groupe **`security` natif** (`noGlobalEval`, XSS, `noScriptUrl`, `noSecrets`), sortie **SARIF**, binaire unique | **Oui** |
| **JS / TS** | **Oxlint** (`v1.x`) | **Rust** | MIT | **Oui** | 885+ règles, analyse **type-aware** stable, sortie **SARIF**, plugins JS compatibles ESLint (`oxlint-plugin-secure-coding`) ; sécurité native minimale sans plugin | **Oui** |
| **Go** | **golangci-lint + gosec** | **Go** | GPL-3.0 / Apache-2.0 | **Oui** | Déjà le garde-fou de MCA lui-même ; bugs, concurrence, sécurité (`gosec`), sortie JSON/SARIF | **Oui** |
| **Python** | **Ruff** | **Rust** | MIT | **Oui** | 800+ règles bugs/qualité + règles SAST **Bandit** (`S`) intégrées nativement, sortie SARIF | **Oui** |

---

### 3.3 Restitution de la couverture des tests sans SonarQube

Dans MCA, les tests produisent déjà des rapports standards (`lcov.info` via `node --test --experimental-test-coverage` sur Node.js ; `coverage.out` via `go test -coverprofile` sur Go) et la couverture est **informative, non bloquante** (MCA-156).

| Option couverture | Langage | Licence | `arm64` + `amd64` | Ce que voit le développeur | Empreinte |
|---|---|---|---|---|---|
| **Parsing natif dans `mca-ci-step`** | **Go** *(code MCA)* | Interne MCA | **Oui** | Taux global + détail par fichier dans le **commentaire PR Forgejo** et dans les artefacts de preuves | **0 image, 0 binaire externe** |
| **`octocov`** (`v0.83.x`) | **Go** *(sans CGO)* | **MIT** | **Oui** | Ingère nativement Go coverprofile, LCOV, JaCoCo, Cobertura, SimpleCov ; génère résumé Markdown PR, delta de couverture, ratio code/tests et durée | 1 petit binaire Go (~15 Mo) |

### 3.4 Bonus sécurité / conteneurs (hors périmètre prioritaire, compatibles Go)

Si un module complémentaire de sécurité conteneurs/secrets est souhaité ultérieurement :
- **Trivy** (**Go**, Apache-2.0, `arm64` + `amd64`) : scan d'images OCI, misconfigurations Dockerfile / Kubernetes / Helm et secrets, en un seul binaire Go ;
- **Gitleaks** (**Go**, MIT, `arm64` + `amd64`) : détection rapide de secrets codés en dur.

---

## 4. Scénarios d'assemblage recommandés pour une stack MCO/MCS solide

Trois architectures concrètes ressortent de l'étude :

### Scénario A — Stack « Go / Rust native » : Linter natif + SAST léger (recommandé pour performance et précision)

- **Bugs & qualité par langage** : **Biome** (Rust, JS/TS/HTML/CSS/JSON) pour `demo-app`, **golangci-lint** (Go) pour Go, **Ruff** (Rust) pour Python.
- **SAST multi-langages** :
  - **Variante A1 (100 % Go/Rust clé en main)** : **Bearer CLI** (Go, 470+ règles OWASP/CWE/secrets embarquées hors ligne, 7 langages ; image MCA multi-arch `arm64` + `amd64` construite à partir des binaires officiels ; attention à la licence ELv2 : libre pour l'usage interne/PoC, pas en SaaS commercial revendu).
  - **Variante A2 (100 % OSI + taint inter-fichiers)** : **Opengrep v2** (binaire unique zéro Python, LGPL-2.1, `arm64` + `amd64`, taint inter-fichiers) avec un pack de règles versionné dans MCA.
- **Couverture** : parsing Go natif dans `mca-ci-step` (ou **`octocov`** Go si multi-formats JaCoCo/Cobertura dès le départ) publié dans le commentaire PR Forgejo + preuves.
- **Pourquoi c'est solide pour MCO/MCS** : zéro serveur permanent, démarrage instantané, **double filet** (bugs idiomatiques via Biome/golangci-lint + failles OWASP/SAST via Bearer ou Opengrep), et **les deux outils sont rejouables localement dans `mca-worker-repair`** avant que l'IA ne pousse son patch.

### Scénario B — Moteur unique multi-langages (simplicité opérationnelle maximale)

- Un seul analyseur transversal (**Opengrep v2** avec pack de règles local, ou **Semgrep CE** avec règles communautaires prêtes à l'emploi mais wrapper Python) + couverture Go dans `mca-ci-step`.
- **Avantage** : un seul binaire et un seul format de sortie JSON/SARIF pour tous les futurs langages (MCA-160).
- **Inconvénient** : légèrement moins riche sur les bugs idiomatiques JS/TS que Biome, ou dépendance Python dans le cas de Semgrep CE.

### Scénario C — Hybride modulaire : chaîne légère par défaut + SonarQube (ou autre module) activable à la demande

- Repose sur le **Scénario A ou B par défaut** (plateforme ultra-légère au quotidien), **tout en rendant des modules lourds activables/désactivables depuis la console** (voir section 5).

---

## 5. Volet dédié : architecture de modules activables / désactivables via la console

L'idée proposée dans MCA-411 consiste à pouvoir activer ou désactiver un module dans la chaîne depuis `mca-console` **sans impact sur la RAM ni sur les temps de démarrage lorsqu'il est éteint**, moyennant uniquement un peu d'espace disque.

### 5.1 Deux familles de modules, deux comportements

| Famille de module | Exemples | Coût quand `OFF` | Coût quand `ON` |
|---|---|---|---|
| **Module éphémère (étape CI / Job K8s)** | Analyseur CLI (`Biome`, `Bearer`, `Opengrep`, `octocov`), tests navigateur (`mca-worker-ui`), scan bonus (`Trivy`) | **0 pod, 0 RAM, 0 s au boot/arrêt/reset** ; uniquement la place disque de son image OCI | Exécuté uniquement le temps d'une PR |
| **Module persistant (serveur + base)** | `SonarQube` (+ PostgreSQL) | **0 pod, 0 RAM, 0 s au boot/arrêt/reset** dès lors qu'il n'est pas déployé (`enabled: false` / 0 réplica) ; images conservées sur disque | RAM + temps de boot uniquement quand activé explicitement |

### 5.2 Fonctionnement cible compatible GitOps (règle R12)

Pour rester strictement conforme au principe GitOps (`infra-gitops` = source de vérité) tout en offrant une bascule simple dans `mca-console` :

```mermaid
flowchart TD
    U["Utilisateur / Administrateur<br/>dans mca-console (écran Modules)"]
    U -- "Active / Désactive un module<br/>(ex. quality-cli, sonarqube, ui-browser)" --> CMD["mca-platform modules enable|disable &lt;nom&gt;"]
    CMD -- "Commit GitOps dans infra-gitops<br/>(values-modules.yaml)" --> GIT["Forgejo : ci-admin/infra-gitops"]
    GIT --> ARGO["Argo CD synchronise"]
    GIT --> CTRL["mca-controller relit les modules actifs"]
    ARGO -- "Module persistant OFF : 0 pod / 0 RAM<br/>Module persistant ON : déploie" --> K8S["Cluster K3s (mca-cluster)"]
    CTRL -- "Injecte ou retire les étapes<br/>du pipeline central signé" --> WP["Woodpecker CI"]
```

Principes clés pour garantir **zéro pénalité de performance quand un module est `OFF`** :

1. **Catalogue déclaratif unique** (`values-modules.yaml` dans `infra-gitops`), par exemple :
   - `quality_cli: true` (actif par défaut : analyse statique légère + couverture en commentaire PR) ;
   - `sonarqube: false` (inactif par défaut : 0 pod, 0 PVC actif, ignoré par `platform start`, `platform stop`, `reset`, `day0 --verify` et `platform diagnose`) ;
   - `ui_browser: false` (ou activé par contrat projet).
2. **Contrat abstrait côté `mca-controller`** : le contrôleur ne dépend plus d'un outil unique (« Sonar ») mais d'un **verdict qualité normalisé** (format SARIF 2.1.0 ou JSON MCA `(règle, fichier, ligne, sévérité, message)` + bloc couverture optionnel). Changer de moteur ou activer/désactiver un module ne demande plus de modifier 79 fichiers.
3. **Images sur disque sans surcoût d'exécution** : les archives OCI des modules désactivés peuvent rester stockées sur disque (pour une activation rapide sans retéléchargement), mais **ne sont ni démarrées, ni sondées par `--verify`, ni réexportées vers `/tmp` tant que le module est `OFF`**.
4. **Coût de maintenance à arbitrer lucidement** : garder SonarQube comme module activable (`OFF` par défaut) est techniquement faisable et ne coûte plus ni RAM ni temps de boot, **mais** impose de continuer à maintenir ses manifestes Helm/Argo CD, son secret et son connecteur API dans le dépôt — contrairement à un remplacement net par un module CLI léger seul.

---

## 6. Synthèse décisionnelle (pour trancher les questions 1 et 2 de MCA-411)

| Critère | Remplacement net par Duo Go/Rust (`Biome` + `Bearer` ou `Opengrep`) + couverture Go | Remplacement par `Opengrep v2` seul (avec règles versionnées) + couverture Go | Hybride modulaire : CLI léger par défaut + `SonarQube` activable via console |
|---|---|---|---|
| **Adéquation cœur de métier Sonar** | **Très élevée** (bugs + SAST + couverture) | Élevée (SAST fort + taint inter-fichiers ; bugs selon pack de règles) | Très élevée |
| **Stack Go / Rust** | **Oui** (`Biome` Rust + `Bearer` Go + `mca-ci-step`/`octocov` Go ; ou `Opengrep` OCaml zéro Python) | OCaml 5 (binaire unique zéro Python) + Go | Oui par défaut |
| **`linux/arm64` + `linux/amd64` (`miniserver`)** | **Oui** *(image `Bearer` bâtie depuis binaires officiels `arm64`/`amd64`)* | **Oui** (binaires statiques glibc & musl) | **Oui** |
| **Rejouable localement par l'IA** | **Oui** | **Oui** | **Oui** par défaut (Non si basculé sur SonarQube) |
| **Licence 100 % OSI open source** | `Biome` MIT/Apache ; `Opengrep` LGPL-2.1 ; `Bearer` ELv2 *(libre interne, non SaaS)* | **Oui** (moteur LGPL-2.1 ; règles à choisir en licence libre) | Oui par défaut (selon moteur CLI choisi) |
| **Simplicité de maintenance** | **Très élevée** (suppression des 79 fichiers Sonar) | **Maximale** (1 seul moteur) | Moyenne (conserve le code Sonar en mode optionnel) |
| **Modularité console (0 RAM quand `OFF`)** | **Native** (activation/désactivation d'étapes CI + futurs modules) | **Native** | **Native** (gère aussi l'allumage/extinction des pods Sonar) |

---

## 7. Sources vérifiées

- **SonarQube Community Build** : documentation officielle SonarSource (limitations d'analyse de branches/PR, absence d'analyse de taint en Community Build, cadence mensuelle sans LTA, prérequis mémoire/PostgreSQL/Elasticsearch).
- **Opengrep** : dépôt `opengrep/opengrep` (v2.0/v2.1, licence LGPL-2.1, binaire autonome OCaml 5 sans Python, `--enable-interfile`, cibles `manylinux`/`musllinux` `x86_64` et `aarch64`, archivage de `opengrep/opengrep-rules`).
- **Semgrep CE** : documentation Semgrep (licence moteur LGPL-2.1, Semgrep Rules License v1.0, wrapper Python 3.10+, support `arm64`/`amd64`).
- **Bearer CLI** : dépôt `Bearer/bearer` (v2.1.3, écrit en Go, licence ELv2, 470+ règles OWASP/CWE/secrets/PII, 7 langages, binaires officiels `linux/arm64` et `linux/amd64`, image Docker upstream `amd64` uniquement).
- **Biome** : documentation `biomejs.dev` (v2.4–v2.6, Rust, MIT/Apache-2.0, groupe `lint/security/*`, analyse inter-fichiers, sortie SARIF).
- **Oxlint** : documentation `oxc.rs` (v1.x, Rust, MIT, 885+ règles, analyse type-aware, sortie SARIF, `jsPlugins`).
- **Datadog Static Analyzer** : dépôt `DataDog/datadog-static-analyzer` (v0.9.10–0.9.13, Rust, Apache-2.0, `--rules-with-config`, binaires `aarch64`/`x86_64` glibc).
- **Globstar** : dépôt `DeepSourceCorp/globstar` (v0.7.2, Go, MIT, `go-tree-sitter`, 20+ langages, `arm64`/`amd64`).
- **ast-grep** : dépôt `ast-grep/ast-grep` (v0.50, Rust, MIT, 20+ langages, SARIF, AST seul sans taint ni base SAST intégrée).
- **octocov** : dépôt `k1LoW/octocov` (v0.83.x, Go sans CGO, MIT, LCOV + Go coverprofile + JaCoCo/Cobertura, `arm64`/`amd64`).
