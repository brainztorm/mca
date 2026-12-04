# Analyse statique de sécurité applicative (SAST) dans MCA

Ce document explique les problèmes rencontrés sur le contrôle de sécurité du code applicatif (SAST) lors du remplacement de SonarQube (`MCA-411`), l'état réel du marché open source en 2025–2026, les raisons structurelles qui rendent ce sujet difficile et les solutions les plus adaptées au modèle de MCA.

> **Statut** — Hors ligne, Opengrep et Biome avec quatre greffons ont chacun signalé les cinq cas JS/TS de référence. Sur quatre usages supplémentaires dont les entrées sont fixes, les greffons Biome ont signalé quatre opérations et Opengrep zéro. Les protocoles et résultats figurent aux §6.1 et §6.2. La question 16 reste ouverte.

---

## 1. De quoi parle-t-on fonctionnellement ?

### 1.1 La place du SAST dans les couches de contrôle de MCA

Lorsqu'un développeur ou Renovate ouvre une PR applicative, la chaîne CI contrôle automatiquement plusieurs couches de qualité et de sécurité avant toute construction d'image et tout déploiement. L'IA de réparation (`mca-worker-repair` / `mca-worker-ui`) doit en outre pouvoir **rejouer exactement ces mêmes contrôles en local**, hors ligne, avant de pousser son correctif.

Il est essentiel de ne pas confondre les cinq couches de contrôle :

| Couche contrôlée | Exemple de défaut | Outil dans `MCA-411` | Statut hors ligne |
|---|---|---|---|
| **Dépendances tierces (CVE)** | Bibliothèque `express` ou `lodash` vulnérable | `osv-scanner` | Acquis |
| **Bugs et erreurs idiomatiques JS/TS** | Comparaison impossible `title === NaN` | `Biome 2.6.10` (groupe `correctness`) | Qualifié `GO` (L0) |
| **Recettes de conteneur et inventaire** | `Dockerfile` en `USER root`, inventaire SBOM CycloneDX | `Trivy 0.77.0` (`config` + SBOM) | Qualifié `GO` technique (L0) |
| **Manifestes Kubernetes / GitOps** | Champ inconnu, schéma CRD invalide | `Kubeconform 0.6.7` | Qualifié `GO` (L0) |
| **Failles de sécurité dans le code applicatif (SAST)** | Injection SQL, commande système, `eval`, traversée de chemin, XSS DOM | **Point ouvert (Question 16)** | **`NO-GO` sur les packs prêts à l'emploi en L0** |

Le **SAST** (*Static Application Security Testing*) désigne précisément cette cinquième couche : lire le code source écrit par les développeurs (ou modifié par l'IA) pour y repérer des vulnérabilités exploitables, sans exécuter l'application.

```mermaid
flowchart LR
    PR["PR développeur ou Renovate"] --> CI["Woodpecker CI : quality-gate"]
    CI --> L1["Bugs JS/TS<br/>Biome (acquis)"]
    CI --> L2["Dockerfile / K8s / SBOM<br/>Trivy + Kubeconform (acquis)"]
    CI --> L3["SAST code applicatif<br/>5 familles critiques (Q16)"]
    L3 -- "Faille grave détectée<br/>(catégorie security_critical)" --> ESC["Mode security-first (11.1)<br/>Escalade bloquante vers administrateur"]
    CI -- "Échec réparable" --> AI["Worker IA local (oMLX + OpenHands)<br/>Rejeu hors ligne identique avant push"]
    AI -. "Mêmes binaires statiques<br/>et même policy_digest" .-> CI
```

### 1.2 Pourquoi ce sujet pèse sur deux garanties clés de MCA

1. **La parité CI / rejeu IA local** : dans MCA, le code ne quitte jamais la machine et l'IA travaille dans un worker isolé sans accès réseau, sous une limite mémoire de `2 Gi` partagée avec OpenHands. Le contrôle SAST doit donc être un **binaire local, autonome, 100 % hors ligne**, embarquable dans l'image CI et dans les deux images de workers IA.
2. **L'escalade bloquante sur faille de code grave (décision `11.1` de `MCA-411`)** : le principe *security-first* de MCA autorise la promotion automatique d'un correctif de dépendance CVE même s'il subsiste un défaut mineur, **mais** la décision `11.1` impose de **bloquer et d'escalader** si une faille de sécurité grave existe dans le code applicatif. Sans SAST applicatif capable de détecter ces failles, cette garantie ne s'exerce plus sur le code applicatif.

### 1.3 La nuance indispensable vis-à-vis de SonarQube Community

Avant de choisir un remplaçant, il faut distinguer **ce que SonarQube faisait réellement dans MCA** de **ce que l'on souhaite obtenir en plus** :

- **Coût mesuré de SonarQube 25.1 Community sur le banc** : ~2,9 Go de RAM au repos (avec PostgreSQL, soit 81 % de la RAM des pods), 81 s de démarrage, ~1 115 Mo d'archives d'images hors ligne, **13,2 s / 680 MiB RSS scanner / 5,05 Go de pic cgroup** sur 24 fichiers JS/TS en L0, et **impossible à rejouer localement dans le worker IA**.
- **Limitation fonctionnelle de SonarQube Community** : d'après la documentation officielle SonarSource, **l'analyse de flux (*taint analysis*) applicative est réservée aux éditions commerciales** (Developer / Enterprise). L'édition Community combine des *Issues* classiques et des *Security Hotspots* (liste séparée demandant une revue humaine manuelle).
- **Observation réelle en L0** : sur les 24 fichiers JS/TS du corpus de test, les *Issues* de SonarQube 25.1 Community n'ont remonté que les **2 bugs `NaN`** (`javascript:S2688`) et **`0/5`** en *Issues* sur les 5 failles SAST (les *Security Hotspots* n'ayant pas été interrogés dans ce relevé).

Autrement dit :
- **Remplacer ce que la porte Sonar bloquait déjà** (les bugs JS/TS comme `=== NaN`) est **déjà acquis** par `Biome 2.6.10` en ~50 ms.
- **Détecter automatiquement les 5 familles de failles critiques de code** (injection SQL, commande système, `eval`, traversée de chemin, XSS DOM) constitue un **vrai saut qualitatif** par rapport à SonarQube Community, et c'est précisément là que se situe le point dur du marché.

---

## 2. Ce qui se passe concrètement : autopsie des problèmes rencontrés

### 2.1 Les essais hors ligne de `MCA-411` (lot L0)

Pour ne pas décider sur des promesses marketing, `MCA-411` a qualifié les candidats en conditions réelles hors ligne (`--network none --no-dns`, cache vide) dans Apple `container`, sur 6 environnements (`alpine:3.19.1`, `python:3.12-bookworm`, `playwright:v1.64.0-noble` × `arm64` et `amd64` Rosetta) et un corpus de 32 fichiers dont 24 fichiers JS/TS couvrant `demo-app`, le bug `NaN` et **5 familles de failles SAST critiques** :

1. **Injection SQL** (`sql.ts` — requête construite par interpolation sur un client `pg` injecté en paramètre typé `db: Client`) ;
2. **Exécution de commande système** (`command.js` — `import { exec } from "node:child_process"`) ;
3. **Exécution dynamique de code** (`eval.js` — appel `eval` sur entrée non maîtrisée) ;
4. **Traversée de chemin / accès fichier non maîtrisé** (`path.ts` — `import { readFile } from "node:fs/promises"`) ;
5. **Faille XSS DOM** (`xss.js` — affectation `innerHTML` avec expression non échappée).

**Verdict réel** : `Biome`, `Trivy config`/SBOM et `Kubeconform` ont tous passé la qualification, mais **aucun pack SAST prêt à l'emploi n'a passé la barre**.

### 2.2 Autopsie des échecs sur les outils et packs prêts à l'emploi

| Outil / pack testé ou audité | Résultat constaté | Causes racines vérifiées dans les règles amont |
|---|---|---|
| **`Bearer 2.1.3` + `bearer-rules 0.48.4`** | **`NO-GO`** (crash Alpine ; `2/5` sur Debian/Ubuntu ; bruit sur `demo-app`) | 1) Lié dynamiquement à `glibc` (crash immédiat `rc 127/133` sur Alpine). 2) `sql.ts` manqué : la règle exige `new Client()` dans le même fichier et ignore un paramètre typé `db: Client`. 3) `path.ts` manqué : la regex filtre `fs(/promises)?` sans préfixe `node:` et attend `$FS.$METHOD` (manque l'import nommé). 4) `xss.js` manqué : `dangerous_insert_html.yml` n'accepte qu'un identifiant simple et traite tout appel de méthode comme assainisseur. 5) Catalogue public gelé depuis novembre 2025 (> 12 mois sans règle) et bug silencieux en v2.1.3 sur les règles externes important une règle partagée (correctif `#2078` non publié). |
| **`Opengrep 2.1.0` + `opengrep-rules`** | **`NO-GO` du pack** (binaire statique OK `6/6`, mais `3/5` seulement ; faux positifs sur `demo-app`) | Le moteur fonctionne partout, mais `opengrep/opengrep-rules` est un **instantané de recherche gelé en décembre 2024 et archivé** (sous `Commons Clause`, non OSI). `command.js` et `path.ts` sont manqués pour **deux causes conjointes** : le préfixe `node:` **et** l'import nommé (`import { exec } from "node:child_process"`), alors que les règles attendent `require(...)` ou `import $M from ...` suivi de `$M.methode`. Sur `demo-app`, 5 faux positifs `html-in-template-string` malgré `escapeHtml`. |
| **`qodana/opengrep-sast-rules`** | **Écarté à l'audit** (`1/5` estimé hors zone commerciale) | Dépôt récent (1 ★, avril 2026) qui contredit sa propre documentation de licence : il exclut des règles GitLab mais ajoute son propre répertoire `jetbrains/` sous `LGPL-3.0 + Commons Clause`. Une fois `jetbrains/` exclu, le sous-ensemble libre ne contient aucune règle `child_process`, aucune règle `fs` non littérale, aucun puits DOM `innerHTML`, une seule règle SQL limitée à `.js` + `require` (ignore `.ts`), et plus aucune règle Java (retirées en novembre 2026). |
| **`AikidoSec/opengrep-rules`** | **Écarté à l'audit** (`0/5`) | Malgré son nom, ce dépôt MIT ne contient que **2 règles en tout** (workflows GitHub Actions et publication npm) : ce n'est pas un catalogue SAST applicatif. |
| **`gitlab-org/security-products/sast-rules`** | **Référence ultérieure seulement** | Seule source institutionnelle active depuis 2021, mais comportant **deux zones piégées à exclure impérativement** : `rules/gitlab/` sous **licence propriétaire GitLab EE** et `rules/lgpl-cc/` sous **`Commons Clause`**. Même ses dossiers MIT ne couvrent pas les imports nommés `node:*` en JS/TS sans écriture de règles propres. |

### 2.3 Les trois problèmes techniques profonds mis au jour

Au-delà des bugs d'un outil particulier, l'autopsie a mis en évidence trois difficultés techniques fondamentales :

#### A. La fracture entre détection par motif syntaxique (AST) et suivi de flux (*taint analysis*)

C'est la différence technique majeure entre un **linter rapide** (`Biome`, `Oxlint`, `ast-grep`) et un **moteur SAST** (`Opengrep`, `Semgrep`, `Bearer`, `CodeQL`) :

```mermaid
flowchart TD
    CODE["Code applicatif analysé"] --> AST["Niveau 1 : Motif syntaxique (AST)<br/>Biome, ast-grep, Oxlint"]
    CODE --> INTRA["Niveau 2 : Taint intra-fichier<br/>Opengrep, Semgrep CE, Bearer"]
    CODE --> INTER["Niveau 3 : Taint inter-fichiers<br/>CodeQL, Semgrep Pro, Opengrep (--enable-interfile)"]

    AST --> AST_R["Voit seulement la forme : eval(...), exec(...), innerHTML = ...<br/>Ne sait pas d'où vient la donnée ni si elle est nettoyée.<br/>→ Faux blocages sur code sain OU angles morts via variable."]
    INTRA --> INTRA_R["Suit Source (req.query) → Variables → Assainisseur (escapeHtml / $1) → Puits (db.query / exec).<br/>→ Distingue réellement une faille d'un usage légitime dans le fichier."]
    INTER --> INTER_R["Suit la donnée à travers plusieurs fichiers et modules.<br/>→ Plus puissant, mais plus lourd et dépend de règles explicitement annotées."]
```

Un exemple concret illustre pourquoi un simple motif syntaxique ne suffit pas :
- `exec("git status")` est **légitime** (chaîne constante) ;
- `exec("git log " + req.query.branch)` est une **injection de commande critique** ;
- `const cmd = buildCmd(req.query.branch); run(cmd);` échappe à un motif naïf qui ne cherche que `exec(req.query...)`.

Un outil sans suivi de flux est coincé entre deux écueils : soit il interdit toute utilisation d'une API (trop de faux blocages sur du code sain), soit il ne cherche qu'une forme très étroite (trop de failles manquées).

#### B. Le piège propre aux plateformes agentiques (IA de réparation)

Dans MCA, un agent IA lit les erreurs de la porte qualité et modifie le code pour faire passer le contrôle. Cela crée deux risques spécifiques que les benchmarks classiques ignorent :

1. **L'effet « réviser l'examen » (tautologie)** : écrire un jeu de règles après avoir lu les 5 fichiers de test produit artificiellement un score `5/5`, qui ne mesure que la conformité à 5 écritures particulières et non une capacité réelle de détection.
2. **Le contournement involontaire par l'IA** : si une règle SAST ne cible qu'une API étroite (par exemple `exec` mais pas `execSync` ni `spawn(..., { shell: true })`, ou `innerHTML` mais pas `outerHTML` ni `insertAdjacentHTML`, ou `db.query` mais pas `pool.query`, ou un alias d'import), l'IA de réparation peut faire passer la porte au vert en changeant simplement d'écriture **sans supprimer la faille**. De même, si les directives de suppression (`// nosemgrep`, `// biome-ignore`, `// NOSONAR`) ne sont pas neutralisées au niveau du moteur et du contrôleur, l'IA pourrait réduire au silence un constat au lieu de le corriger.

#### C. Le piège des analyses incomplètes silencieuses (*fail-open*)

Dans un moteur SAST multi-langages, une erreur de parsing, une règle ignorée ou un fichier partiellement analysé ne produit pas toujours un code de sortie d'erreur. Par exemple, l'inspection du code source d'`Opengrep 2.1.0` (`Scan_subcommand.ml`) montre qu'un code de sortie `0` ou le simple comptage des fichiers parcourus ne garantit pas que tous les fichiers attendus ont réellement été analysés sans erreur. Une porte de sécurité doit impérativement être **fermée sur incident** (*fail-closed* : statut `unavailable` si un fichier attendu n'est pas analysé ou si une erreur de scan survient).

---

## 3. L'état du marché SAST open source (2025–2026) : pourquoi c'est un problème structurel

Ce que `MCA-411` a observé n'est pas un manque de chance sur deux outils : c'est le reflet direct d'une **crise structurelle du marché SAST open source** entre 2024 et 2026.

### 3.1 Le modèle « moteurs libres, règles monétisées »

Dans le SAST, la valeur industrielle ne réside pas seulement dans le moteur d'analyse : elle réside surtout dans **l'écriture, la mise à jour continue et le calibrage anti-faux-positifs de centaines de règles** face à l'évolution rapide des langages et des frameworks (ESM, préfixe `node:`, TypeScript moderne, nouveaux ORM, nouveaux frameworks web). Cet entretien exige des équipes d'ingénieurs sécurité à temps plein.

Entre fin 2024 et fin 2026, presque tous les éditeurs SAST ont adopté la même stratégie commerciale : **garder un moteur gratuit (ou source-available) comme produit d'appel, mais verrouiller juridiquement ou techniquement les règles à jour et le suivi de flux avancé** :

- **Semgrep (décembre 2024)** : le moteur reste LGPL-2.1, mais le catalogue officiel `semgrep-rules` passe sous **`Semgrep Rules License v1.0`** (*usage interne uniquement, redistribution et service tiers interdits*). Le suivi de flux inter-fichiers reste réservé à Semgrep Pro, et la CLI impose Python 3.10+.
- **Opengrep (fork né en 2025)** : lancé en réaction pour préserver un moteur communautaire LGPL-2.1 (soutenu ou adopté par des acteurs comme Codacy et JetBrains Qodana), il livre une avancée technique réelle en novembre 2026 avec la **v2.0/v2.1 sans Python** (binaire statique OCaml 5). Mais **aucun catalogue de règles généraliste 100 % libre et maintenu n'a émergé à l'échelle de `semgrep-rules`** : `opengrep/opengrep-rules` est un instantané figé de décembre 2024 sous `Commons Clause`, et les éditeurs qui s'appuient sur Opengrep protègent leurs propres règles à valeur ajoutée (comme la zone `jetbrains/` sous `Commons Clause` chez Qodana).
- **Bearer (Cycode)** : le moteur Go est sous **Elastic License 2.0** (non OSI : interdit de le fournir en service hébergé ou géré à des tiers), le dépôt public `bearer-rules` n'a reçu **aucune nouvelle règle depuis novembre 2025**, et les fonctions avancées (inter-fichiers, C#) sont réservées à l'édition Pro.
- **GitLab SAST** : s'appuie sur un dépôt actif (`sast-rules`), mais sépare un socle MIT ancien des règles modernes placées sous **licence propriétaire GitLab EE** (`rules/gitlab/`) ou `Commons Clause` (`rules/lgpl-cc/`).
- **SonarQube** : la Community Build reste un serveur lourd (JVM + Elasticsearch + PostgreSQL), sans analyse de flux (*taint*) applicative — réservée aux éditions payantes.
- **CodeQL (GitHub)** : référence technique en taint inter-fichiers, mais **propriétaire et payant** sur dépôts privés, et adossé à une construction lourde de bases de code.

### 3.2 Pourquoi la révolution Go / Rust ne résout pas encore le SAST applicatif JS/TS

L'écosystème récent en **Rust** (`Biome`, `Oxlint`, `Ruff`, `ast-grep`) et **Go** (`golangci-lint`, `Trivy`, `Kubeconform`, `osv-scanner`) a transformé la qualité logicielle et la sécurité d'infrastructure : binaires statiques, démarrage en quelques millisecondes, licences MIT/Apache-2.0, zéro serveur.

Mais sur le **SAST applicatif JS/TS**, il existe encore un angle mort net fin 2026 :

- **`Biome` (Rust, MIT/Apache-2.0)** : excellent sur les bugs (`correctness`), mais son groupe `security` ne compte qu'une poignée de règles (ex. `noGlobalEval` sans vérification de la provenance de l'entrée) et ses greffons GritQL en sont à leur première itération (motifs AST **sans suivi de flux**).
- **`Oxlint` (Rust, MIT)** : très riche en règles lint, mais sécurité applicative minimale sans plugins JavaScript/ESLint.
- **`ast-grep` (Rust, MIT, ~8,7 Mo)** : rapide et multi-langages, mais moteur de requêtes AST pur **sans taint** ni catalogue SAST.
- **`Datadog Static Analyzer` (Rust, Apache-2.0)** : rapide, mais dépendant de `glibc` (non statique `musl`) et conçu autour de rulesets gérés par Datadog.
- **`Globstar` (Go, MIT)** : piste prometteuse en Go, mais projet très jeune (`v0.7.x`) au catalogue intégré encore embryonnaire.
- **Spécialistes historiques** : solides sur **Go** (`golangci-lint` + `gosec`) et **Python** (`Ruff` intégrant les règles `Bandit`), mais sur **JS/TS** (`eslint-plugin-security`, `njsscan`), ils réintroduisent Node.js/ESLint ou Python dans l'image CI et fragmentent l'architecture (un moteur et un parseur par langage).

### 3.3 Le triangle de contraintes du SAST open source hors ligne

Pour une plateforme comme MCA — **livrable en kit hors ligne redistribuable à un administrateur, rejouable par une IA locale, sobre en ressources et orientée Go/Rust** — le marché actuel crée un arbitrage inévitable :

```mermaid
flowchart TD
    T["Triangle de contraintes du SAST open source (2026)"]
    A["1. Licence 100 % libre OSI<br/>redistribuable dans un kit autonome"]
    B["2. Vrai suivi de flux (taint)<br/>+ règles JS/TS modernes à jour"]
    C["3. Binaire léger, hors ligne,<br/>statique (idéalement Go/Rust)"]

    T --- A
    T --- B
    T --- C

    A -. "Opengrep 2.1.0 + règles MCA<br/>(A + B + statique hors ligne,<br/>mais OCaml, ~105 Mo ×3 images,<br/>règles entretenues par MCA)" .- B
    A -. "Biome security + GritQL<br/>(A + C, 100 % Rust,<br/>mais pas de taint)" .- C
    B -. "Semgrep Pro / CodeQL / Sonar Enterprise<br/>(B fort, mais propriétaires<br/>ou lourds / non redistribuables)" .- C
```

### 3.4 Panorama comparatif consolidé du marché (vérifié au 2026-12-03)

| Outil | Langage | Licence | Hors ligne / statique `musl` | Suivi de flux (*taint*) | Catalogue règles JS/TS modernes | Verdict pour MCA |
|---|---|---|---|---|---|---|
| **Opengrep 2.1.0** | OCaml 5 | **LGPL-2.1** (OSI) | Oui (binaire statique `musl`, zéro Python, `arm64`/`amd64`) | **Oui** (intra-fichier gratuit ; inter-fichiers sur règles annotées) | **Aucun pack libre complet** → règles propres MCA nécessaires | **Candidat SAST n° 1** (Option `16.1`) |
| **Biome 2.6.10** (`security` + GritQL) | **Rust** | **MIT / Apache-2.0** | Oui (binaire statique `musl`, déjà qualifié `GO` pour `correctness`) | **Non** (AST seul) | Très limité (7 règles `security` + greffons GritQL jeunes) | **Candidat allégé** (Option `16.2`) |
| **Bearer 2.1.3** | **Go** | **ELv2** (non OSI) | **Non** (`glibc` seul, crash Alpine) | Intra-fichier (inter-fichiers Pro) | **Gelé (> 12 mois)**, `2/5` en L0, bug `#2078` sur règles externes | **Écarté** |
| **Semgrep CE 1.188.0** | OCaml + Python | LGPL-2.1 moteur / **SRL v1.0** règles | Non (impose Python) | Intra-fonction en CE | **Non redistribuable** (`semgrep-rules` sous SRL v1.0) | **Écarté** |
| **SonarQube 25.1 CE** | Java + ES + PG | LGPL-3.0 | Serveur lourd (~2,9 Go RAM), non rejouable IA | **Non en CE** (Commercial seul) | Issues de bugs + *Security Hotspots* manuels | **Retiré dans `MCA-411`** |
| **CodeQL** | C++ / Java | Propriétaire (payant sur dépôts privés) | Base de code lourde | **Très fort** (inter-fichiers) | Très riche | **Écarté** (licence/coût) |
| **Joern** | Scala / JVM | Apache-2.0 | JVM lourde | Fort (CPG) | Orienté recherche/audit profond | **Écarté** (poids JVM) |
| **`ast-grep` 0.51.3** | **Rust** | **MIT** | Oui (`musl`, ~8,7 Mo) | **Non** (AST pur) | Aucun catalogue SAST intégré | **Écarté** (redondant avec Biome sur JS/TS, sans taint) |
| **Datadog Static Analyzer** | **Rust** | **Apache-2.0** | Non (`glibc` seul) | Limité (règles JS/AST) | Centré sur rulesets Datadog | **Écarté** |
| **Globstar** (`v0.7.x`) | **Go** | **MIT** | Oui | En construction | Encore trop jeune | **Veille ultérieure** |
| **Spécialistes** (`eslint-plugin-security`, `njsscan`, `gosec`, `Ruff`) | Multiples | MIT / Apache-2.0 / LGPL-3.0 | Dépend du runtime (Node/Python pour JS) | Variable | Bon en Go (`gosec`) et Python (`Ruff`), fragmenté en JS/TS | **Écarté pour JS/TS** ; pertinent pour Go/Python (`MCA-160`) |

### 3.5 Impacts juridiques pour un kit autonome MCA

Le produit visé par MCA est une plateforme livrée en **kit autonome hors ligne** à un administrateur, avec rejeu local par IA (`oMLX`). Les licences ont donc des effets concrets très différents :

| Composant / licence | Distribution dans le kit MCA | Obligation ou contrainte déterminante | Rejeu IA local (`oMLX`) |
|---|---|---|---|
| **Biome (`MIT`/`Apache-2.0`), Trivy (`Apache-2.0`), Kubeconform (`Apache-2.0`)** | Permise | Conserver les textes de licence et notices. | Compatible |
| **Opengrep 2.1.0 (`LGPL-2.1`)** | Permise | **LGPL-2.1 §4** : embarquer le binaire statique dans les images OCI impose de joindre au kit le **code source complet correspondant** de la v2.1.0 (une fois par version, avec les fichiers nécessaires à la construction) **et** l'inventaire des notices des composants liés statiquement. | Compatible |
| **Bearer (`ELv2`)** | Permise avec notices | **Non OSI** : interdit de fournir le logiciel à des tiers en service hébergé ou géré donnant accès à une part substantielle de ses fonctions. | Compatible |
| **`Commons Clause 1.0`** (`opengrep-rules`, `jetbrains/`, `rules/lgpl-cc/`) | Non interdite en PoC gratuite interne | **Non OSI** : interdit toute commercialisation (hébergement ou support payant). Exclue par cohérence avec le produit visé. | Compatible |
| **`GitLab EE`** (`rules/gitlab/`) et **`Semgrep Rules License v1.0`** | **Interdite** | Propriétaire / usage interne seul : redistribution dans un kit impossible. | Sans objet |
| **Règles écrites par MCA** | Libre de choix par l'auteur | **Point d'attention** : le dépôt MCA ne contient aujourd'hui **aucun fichier `LICENSE`** à sa racine ; le choix de licence du projet reste à formaliser avant toute distribution externe. | Compatible |

---

## 4. Ce que recommandent les référentiels reconnus

Les sources de référence consultées — OWASP Benchmark, OWASP Developer Guide (section analyse statique / Semgrep), NIST SSDF (`PW.7`) et la documentation des analyseurs GitLab SAST — convergent sur trois principes directement transposables à MCA :

1. **Privilégier la précision mesurée sur un corpus représentatif plutôt que la taille du catalogue** : un jeu court de règles ciblées, testées sur des paires « vulnérable / corrigé » et une application réelle saine, protège mieux qu'un pack de 500 règles générant du bruit ou manquant les syntaxes modernes du projet.
2. **Séparer les techniques selon leur rôle** : un linter natif rapide pour les bugs idiomatiques, des outils d'infrastructure spécialisés pour `Dockerfile`/Kubernetes/SBOM, un scanner dédié pour les CVE de dépendances, et un moteur déclaratif à suivi de flux (famille Semgrep/Opengrep) pour un SAST applicatif local rapide en CI.
3. **Découpler la plateforme du moteur d'analyse** : normaliser tous les constats dans un contrat unique (dans MCA, `store.QualityResult` et ses catégories, dont `security_critical`) afin que changer de moteur ou ajouter un analyseur par langage reste localisé à l'étape d'exécution sans toucher au contrôleur ni à l'exploitation.

---

## 5. Les solutions potentielles les plus adaptées à MCA

Une fois écartées les options non viables (`Bearer` pour `glibc` + règles gelées + bug `#2078` + ELv2 ; `qodana/opengrep-sast-rules` pour sa couverture `1/5` hors `Commons Clause` ; `Semgrep CE` pour Python + `SRL v1.0` ; `CodeQL`/`Joern` pour licence ou JVM ; spécialistes Node/Python pour la fragmentation), **trois solutions réalistes** s'offrent à MCA aujourd'hui — correspondant exactement aux trois choix de la Question 16 de `MCA-411` — complétées par une **trajectoire multi-langages** pour la suite.

### 5.1 Solution 1 (Recommandée pour préserver une vraie détection SAST — Option `16.1`) : `Opengrep 2.1.0` + petit jeu de règles propres à MCA

**Principe** — Embarquer le binaire statique `musl` d'`Opengrep 2.1.0` (`LGPL-2.1`) aux côtés de `Biome`. L'IA écrit et ajuste les règles MCA dans des fichiers YAML. L'OCaml sert à compiler le moteur fourni par Opengrep.

- **Pourquoi c'est la solution la plus solide fonctionnellement** :
  - Le moteur suit les données entre fonctions et fichiers quand les règles et le scan activent ce mode. L0 bis a détecté les **5 cas de référence** et le XSS entre fichiers, avec **0 signalement sur les témoins sains analysés**.
  - Les constats peuvent alimenter l'escalade bloquante sur faille grave (`11.1`). La porte qualité complète et le rejeu par les workers restent à valider après intégration.
  - Les résultats sur Alpine, Debian et Ubuntu et les architectures effectivement vérifiées figurent au §6.1.
  - Le moteur et sa syntaxe YAML standard restent **réutilisables pour Go, Python et Java** (`MCA-160`).
- **Contreparties à assumer lucidement** :
  - **Hors préférence Go/Rust** : moteur écrit en OCaml 5.
  - **Maturité récente de la lignée v2** : v2.0.0 sortie le `2026-11-13`, facteur bus de 3 auteurs principaux sur les 100 derniers commits.
  - **Poids disque réel** : ~35 MiB compressés (`gzip -6`) par image, embarqués dans 3 images (`mca-ci-tools` / `mca-quality-tools`, `mca-worker-repair`, `mca-worker-ui`) sans partage de couches dans `.local/offline-images/*.tar` → **~105 Mo compressés par architecture** (à mettre en regard des **~1 115 Mo** libérés par le retrait de SonarQube : le gain net dépasse 1 Go).
  - **Conformité LGPL-2.1 §4** : joindre une fois par version l'archive source complète correspondante d'`Opengrep 2.1.0` + notices dans le kit autonome.
  - **Entretien interne** : MCA assume la maintenance de son petit jeu de règles YAML (périmètre volontairement borné, pas un catalogue de 500 règles).
  - **Qualification** — Le lot L0 bis établit la faisabilité sur le corpus actuel. Le §6 indique les preuves encore nécessaires à l'intégration.

### 5.2 Solution 2 (Compromis 100 % Rust/Go sans suivi de flux — Option `16.2`) : `Biome 2.6.10` (`security` + 3 à 5 greffons GritQL)

**Principe** — Activer le groupe `security` de `Biome` et écrire 3 à 5 greffons GritQL (`.grit`) pour repérer des motifs dangereux simples en JS/TS. Les règles natives se configurent en JSON. Le Rust sert à compiler le moteur.

- **Atouts** :
  - **100 % Rust/Go**, zéro binaire supplémentaire, zéro surcoût disque, zéro obligation LGPL-2.1.
  - Sur le banc Alpine ARM64, 60 ms de temps médian avec le groupe complet et les quatre greffons (§6.2).
- **Limites structurantes** :
  - **Greffons fondés sur des motifs** — Les quatre greffons signalent les formes dangereuses du corpus, y compris quatre usages à données fixes du témoin complémentaire. Ce résultat décrit les règles testées et ne permet pas de déduire un taux de faux positifs sur d'autres applications.
  - Greffons GritQL de Biome 2 encore en **première itération** (maturité limitée).
  - **Limité à JS/TS** : ne pose aucun socle réutilisable pour Go, Python ou Java (`MCA-160`).

### 5.3 Solution 3 (Pragmatisme minimaliste / PoC pure — Option `16.3`) : aucun SAST applicatif dans `MCA-411`

**Principe** : avancer immédiatement avec les outils déjà qualifiés en L0 — `Biome` (bugs `correctness`) + `Trivy config`/SBOM (`Dockerfile`/manifestes) + `Kubeconform` (Kubernetes) — et documenter explicitement dans `docs/architecture/security.md` que le SAST sur le code applicatif n'est pas actif dans `MCA-411`.

- **Atouts** :
  - Simplicité maximale, zéro délai de qualification supplémentaire, empreinte minimale.
  - Parité complète avec ce que la porte Sonar bloquait déjà dans MCA (bugs `NaN`), plus les nouveaux contrôles `Dockerfile`, SBOM et Kubernetes.
  - Le contrat agnostique (`store.QualityResult`) permet d'ajouter un moteur SAST ultérieurement sans casser la chaîne.
- **Limites structurantes** :
  - **Abandon explicite de la détection des 5 familles de failles applicatives** (injections SQL/commande, `eval`, traversées de chemin, XSS DOM) dans `MCA-411`.
  - L'escalade bloquante sur faille de code applicatif (`11.1`) n'est plus démontrée dans ce ticket (seule la sécurité des dépendances via OSV et la sécurité de configuration via `Trivy config`/`Kubeconform` restent actives).

### 5.4 Synthèse comparative des trois solutions

| Critère | Solution 1 (`16.1`) : `Opengrep 2.1.0` + règles MCA | Solution 2 (`16.2`) : `Biome security` + greffons GritQL | Solution 3 (`16.3`) : Aucun SAST applicatif |
|---|---|---|---|
| **Détection des 5 cas de référence JS/TS** | **5/5 observés** avec les règles d'essai | **1/5** avec `security` seul, **5/5** avec quatre greffons | **Non** (angle mort documenté) |
| **Suivi de flux (*taint*)** | **Oui**, y compris le cas XSS entre fichiers avec l'option activée | Non pour les greffons GritQL | Sans objet |
| **Résistance au contournement par l'IA** | À vérifier sur un corpus indépendant et des variantes | Dépend des motifs choisis | Sans objet |
| **Escalade `11.1` sur le code** | À valider après intégration du verdict | Possible pour les interdictions retenues | **Non** |
| **Respect préférence Go/Rust** | Non (OCaml 5) | **Oui (Rust)** | **Oui (Rust/Go)** |
| **Poids disque ajouté (par arch)** | ~105 Mo compressés (3 images, contre -1 115 Mo Sonar) | **0 Mo** | **0 Mo** |
| **Licence & distribution kit** | **LGPL-2.1** (source complète + notices à joindre) | **MIT / Apache-2.0** | **MIT / Apache-2.0** |
| **Extensible Go / Python / Java (`MCA-160`)** | **Oui** (même moteur + règles MIT amont triées / règles MCA) | Non (JS/TS seul) | À concevoir plus tard |
| **Effort avant implémentation** | Faisabilité démontrée au §6.1 | Faisabilité et bruit mesurés au §6.2 | **Immédiat (0 délai)** |

### 5.5 Trajectoire cible à moyen terme (multi-langages, `MCA-160`)

Quelle que soit la décision immédiate dans `MCA-411`, l'état du marché dicte une architecture **modulaire et découplée** pour les futurs langages :

- **Contrat unique côté MCA** (`store.QualityResult`) : le contrôleur ne sait jamais quel analyseur a produit un constat `security_critical`.
- **Utiliser les meilleurs outils natifs là où ils existent en Go/Rust** :
  - **Go** : `golangci-lint` (avec `gosec`, déjà utilisé par MCA lui-même) ;
  - **Python** : `Ruff` (Rust, MIT, intègre nativement les règles SAST `Bandit` en quelques millisecondes).
- **S'appuyer sur un moteur de suivi de flux déclaratif là où les linters ne suffisent pas** :
  - **JS/TS et Java** : `Opengrep` (avec règles propres MCA et, pour Go/Python/Java plus tard, reprise sélective des seuls dossiers **MIT** de `gitlab-org/security-products/sast-rules` en excluant strictement `rules/gitlab/` et `rules/lgpl-cc/`), tout en gardant la porte ouverte à une réévaluation si un moteur Go/Rust avec *taint* (`Globstar` ou écosystème Oxc/Biome) atteint la maturité.

---

## 6. Garde-fous indispensables si un SAST applicatif est retenu

Si la Solution 1 (`16.1`) — ou, de façon allégée, la Solution 2 (`16.2`) — est retenue, six conditions techniques sont nécessaires pour garantir une sécurité réelle plutôt qu'un faux sentiment de sécurité :

1. **Provenance et conformité juridique vérifiées** : contrôle des empreintes SHA-256 et des signatures **Cosign** (`.sig`/`.cert`) contre le workflow de publication officiel `opengrep/opengrep`, archivage de la **source complète correspondante** (`LGPL-2.1 §4`) et inventaire des notices liées statiquement.
2. **Corpus anti-tautologie et anti-évasion figé avant toute règle** : commiter avant l'écriture de la première règle des variantes CommonJS (`require`), ESM `node:*` (import nommé, défaut, namespace), gestionnaires Express `(req, res)` et variantes d'évasion réalistes pour une IA (`execSync`, `spawn({ shell: true })`, `readFileSync`, `outerHTML`, `insertAdjacentHTML`, `pool.query`, alias d'import).
3. **Critère de recette clair sur les témoins sains** : `100 %` des variantes vulnérables déclarées détectées et **`0` constat `security_critical`** sur les variantes corrigées, les entrées saines et `code/demo-app/` (tout angle mort restant documenté explicitement dans `docs/architecture/security.md`).
4. **Fermeture *fail-closed* des analyses incomplètes et blocage des contournements** : chargement exclusif des règles MCA (`--config` explicite, zéro registre distant), désactivation des directives de suppression intégrées au moteur (`nosemgrep` / `biome-ignore`), exécution en mode `--strict` avec lecture du JSON structuré (résultats, erreurs, fichiers ignorés) renvoyant `unavailable` à la moindre analyse incomplète.
5. **Tenue réelle en mémoire et hors ligne** : mesure répétée (médiane et pic RSS) hors ligne avec sonde négative IP + DNS, sous la limite réelle du worker (`--cpus 1 --memory 2g`, `--jobs 1`), puis vérification de la cohabitation avec OpenHands dans le cgroup `2 Gi` et mesure du delta réel des 3 archives `.tar` dans `.local/offline-images/`.
6. **Preuve native multi-architecture (`arm64` + `amd64`)** : Rosetta sur Mac prouve le comportement fonctionnel en développement, mais une exécution native sur `miniserver` (`linux/amd64` réel) reste indispensable avant validation finale.

### 6.1 Résultat de l'essai hors ligne L0 bis

**Résultat — 5 cas de référence sur 5 détectés, 0 signalement sur les témoins sains analysés.** Le cas XSS entre fichiers est remonté seulement avec `--enable-interfile`. L'essai porte sur les règles expérimentales ci-dessous et sur le corpus déjà versionné.

Banc `MacStudio1`, Apple Silicon, Apple `container` en conteneurs autonomes, commit du corpus et de la démo `723f985`. Le moteur a analysé 32 fichiers JS/TS, dont les cinq corrections, les entrées innocentes, la copie de la démo dans le corpus et les sources JS/TS de `code/demo-app/`. Chaque exécution a vérifié l'architecture et l'absence de route IPv4. Sur Alpine ARM64, la sonde IP a renvoyé `Network unreachable` et la sonde DNS `Connection refused`. Les binaires proviennent de la [publication officielle v2.1.0](https://github.com/opengrep/opengrep/releases/tag/v2.1.0). Leurs SHA-256 concordent avec les empreintes des fichiers publiés par GitHub. Les signatures Cosign restent à vérifier.

| Cas | Cas vulnérable | Témoin corrigé |
|---|---|---|
| Injection SQL | `sql.ts:6` détecté | 0 signalement |
| Commande système | `command.js:4` détecté | 0 signalement |
| Exécution dynamique de code | `eval.js:2` détecté | 0 signalement |
| Traversée de chemin | `path.ts:5` détecté | 0 signalement |
| XSS DOM | `xss.js:2` détecté | 0 signalement |

| Environnement isolé, 1 CPU et 2 Gio | Passages | Constats et erreurs | Temps médian / pic RSS maximal |
|---|---:|---|---|
| Alpine 3.19.1, ARM64 natif | 3 | 6 constats, 0 erreur | 0,25 s / 414 Mio |
| Python 3.12 Bookworm, ARM64 natif | 3 | 6 constats, 0 erreur | Non mesurés |
| Playwright 1.64.0 Noble, ARM64 natif | 3 | 6 constats, 0 erreur | Non mesurés |
| Alpine 3.19.1, AMD64 émulé, image récupérée par empreinte | 3 | 6 constats, 0 erreur | 0,66 s / 527 Mio |

Les scans valides se sont terminés avec le code 0. Le sixième constat était `sast/interfile/sink.js:4`. Le scan de contrôle, avec le même YAML et sans `--enable-interfile`, n'a remonté que les cinq constats des fichiers positifs. Lors d'un premier passage, des alias YAML dans `pattern-sources` ont produit trois erreurs de schéma `InvalidRuleSchemaError` et le code 4, bien que deux règles aient fourni des résultats partiels. Le YAML ci-dessous répète les listes et passe en mode strict. Cette observation confirme que la CI devra lire le code de sortie et les erreurs JSON avant d'interpréter les constats.

Les règles ont été ajustées sur le corpus visible. Le résultat établit la faisabilité de l'option 16.1 sur ces cas. Il reste à mesurer la couverture sur des variantes indépendantes, vérifier le binaire AMD64 sur `miniserver`, et tester l'intégration CI, le rejeu sous OpenHands, l'escalade `11.1` et le poids des images finales.

#### Rejouer l'essai

Dans un répertoire temporaire, placer le binaire officiel ARM64 exécutable sous `opengrep-arm64`, copier `code/internal/cistep/testdata/quality-corpus/` sous `corpus/` et `code/demo-app/` sous `demo-mca/` au commit indiqué. Enregistrer le bloc YAML qui suit dans `rules.yaml`, puis lancer la commande depuis ce répertoire avec l'image Alpine déjà disponible.

```bash
container run --rm --arch arm64 --network none --no-dns --cpus 1 --memory 2g \
  --volume "$PWD:/bench:ro" alpine:3.19.1 \
  /bench/opengrep-arm64 scan --strict --disable-nosem --jobs 1 \
  --config /bench/rules.yaml --enable-interfile --dataflow-traces --json \
  /bench/corpus /bench/demo-mca
```

Le bloc YAML suivant reproduit les règles expérimentales. Il n'est pas chargé par la plateforme.

```yaml
rules:
  - id: mca-js-sql
    languages: [javascript, typescript]
    message: An untrusted request value reaches the SQL statement.
    severity: ERROR
    mode: taint
    options:
      taint_interfile: true
    pattern-sources:
      - pattern-either:
          - pattern: $REQ.query.$KEY
          - pattern: $REQ.body.$KEY
        exact: true
    pattern-sinks:
      - patterns:
          - pattern: $CLIENT.query($SQL, ...)
          - focus-metavariable: $SQL
  - id: mca-js-command
    languages: [javascript, typescript]
    message: An untrusted request value reaches a shell command.
    severity: ERROR
    mode: taint
    options:
      taint_interfile: true
    pattern-sources:
      - pattern-either:
          - pattern: $REQ.query.$KEY
          - pattern: $REQ.body.$KEY
        exact: true
    pattern-sinks:
      - patterns:
          - pattern: exec($CMD, ...)
          - pattern-inside: |
              import { exec } from "node:child_process";
              ...
          - focus-metavariable: $CMD
  - id: mca-js-eval
    languages: [javascript, typescript]
    message: An untrusted request value reaches dynamic code evaluation.
    severity: ERROR
    mode: taint
    options:
      taint_interfile: true
    pattern-sources:
      - pattern-either:
          - pattern: $REQ.query.$KEY
          - pattern: $REQ.body.$KEY
        exact: true
    pattern-sinks:
      - patterns:
          - pattern: eval($CODE)
          - focus-metavariable: $CODE
  - id: mca-js-path
    languages: [javascript, typescript]
    message: An untrusted request value reaches a file path.
    severity: ERROR
    mode: taint
    options:
      taint_interfile: true
    pattern-sources:
      - pattern-either:
          - pattern: $REQ.query.$KEY
          - pattern: $REQ.body.$KEY
        exact: true
    pattern-sinks:
      - patterns:
          - pattern: readFile($PATH, ...)
          - pattern-inside: |
              import { readFile } from "node:fs/promises";
              ...
          - focus-metavariable: $PATH
  - id: mca-js-dom-xss
    languages: [javascript, typescript]
    message: An untrusted URL parameter reaches an HTML assignment.
    severity: ERROR
    mode: taint
    options:
      taint_interfile: true
    pattern-sources:
      - pattern: new URLSearchParams(location.search).get(...)
        exact: true
    pattern-sinks:
      - patterns:
          - pattern: $ELEMENT.innerHTML = $HTML
          - focus-metavariable: $HTML
```

---

## 7. Essai hors ligne de Biome 2.6.10 (option 16.2)

**Résultat — 1/5 avec le groupe `security` seul, 5/5 avec quatre greffons GritQL.** Sur le témoin sain complémentaire aux entrées fixes, les greffons ont signalé quatre usages et les règles Opengrep du §6.1 n'en ont signalé aucun.

### 7.1 Protocole commun

Même banc `MacStudio1`, même corpus et même démo au commit `723f985`, exactement les 32 fichiers JS/TS analysés au §6.1. Même exécution avec Apple `container` en lecture seule, sans réseau ni DNS, avec 1 CPU et 2 Gio. Biome a utilisé un fil Rayon. Les sondes IP et DNS ont échoué sur Alpine ARM64. Les deux binaires musl de la [publication officielle Biome 2.6.10](https://github.com/biomejs/biome/releases/tag/@biomejs%2Fbiome@2.6.10) concordaient avec les empreintes SHA-256 publiées par GitHub.

Trois configurations ont été passées trois fois sur chacun des quatre environnements du §6.1, soit 36 scans.

1. **Groupe complet** — Les sept règles natives du groupe `security` sont activées en erreur, avec la base de règles générales désactivée.
2. **Option 16.2** — Même configuration avec quatre greffons GritQL pour les requêtes SQL interpolées, les commandes interpolées, les chemins interpolés et les écritures dans `innerHTML`. La règle native `noGlobalEval` couvre le cinquième cas.
3. **Comparaison ciblée** — Même option avec `noSecrets` désactivée dans le profil d'essai afin de mesurer séparément les cinq familles. Le résultat du groupe complet est conservé dans le comparatif.

### 7.2 Résultats sur le corpus commun

| Cas | Opengrep §6.1 | Biome `security` seul | Biome `security` + quatre greffons |
|---|---|---|---|
| Injection SQL, `sql.ts:6` | Détectée | Aucun signalement | Signalée par `sql.grit` |
| Commande système, `command.js:4` | Détectée | Aucun signalement | Signalée par `command.grit` |
| Exécution dynamique, `eval.js:2` | Détectée | Signalée par `noGlobalEval` | Signalée par `noGlobalEval` |
| Traversée de chemin, `path.ts:5` | Détectée | Aucun signalement | Signalée par `path.grit` |
| XSS DOM, `xss.js:2` | Détectée | Aucun signalement | Signalée par `dom-xss.grit` |
| Les cinq témoins corrigés et les entrées innocentes | 0 | 0 | 0 |
| Démo et sa copie dans le corpus | 0 | 4 signalements `noSecrets` | Les mêmes 4 signalements |
| Témoin XSS entre fichiers, `sast/interfile/sink.js:4` | Détecté avec le suivi entre fichiers | Aucun signalement | Signalé sur l'écriture `innerHTML` |

Les quatre signalements `noSecrets` correspondent à deux lignes présentes chacune dans la démo et sa copie. La règle a indiqué un fragment HTML généré dans `app.js:29` et le corps d'une requête de test dans `test.js:86`. L'essai ciblé a rendu exactement les mêmes six constats applicatifs (cinq références et un XSS entre fichiers) et zéro signalement sur la démo. Le diagnostic GritQL dans `sink.js` dépend de l'affectation visible dans ce fichier. Le diagnostic Opengrep dépend du flux depuis l'autre fichier, ce qu'a vérifié le scan de contrôle au §6.1.

| Environnement isolé | Groupe complet | Groupe + greffons | Comparaison ciblée | Opengrep §6.1 |
|---|---:|---:|---:|---:|
| Alpine 3.19.1, ARM64 natif | 30 ms / 99,5 Mio | 60 ms / 105,7 Mio | 50 ms / 100,3 Mio | 250 ms / 414 Mio |
| Python 3.12 Bookworm, ARM64 natif | 5 constats | 10 constats | 6 constats | 6 constats |
| Playwright 1.64.0 Noble, ARM64 natif | 5 constats | 10 constats | 6 constats | 6 constats |
| Alpine 3.19.1, AMD64 émulé | 250 ms / 164,3 Mio | 300 ms / 178,8 Mio | 280 ms / 169,3 Mio | 660 ms / 527 Mio |

Les mesures Alpine indiquent la durée médiane du processus et son RSS maximal sur trois passages, hors démarrage du conteneur. Les nombres de constats du tableau sont identiques sur les quatre environnements. Biome a analysé 32 fichiers à chaque passage, avec zéro fichier marqué ignoré ou diagnostic tronqué dans le résumé JSON. La sortie 1 de Biome correspond à la présence de diagnostics de linter de sévérité erreur. Les 36 rapports concordent par configuration, jusque dans les fichiers et lignes signalés.

### 7.3 Témoin sain supplémentaire pour les deux moteurs

Un fichier à part contient quatre opérations dont toutes les données sont fixées dans le source. Le profil Biome centré sur les cinq familles a remonté quatre diagnostics, un par greffon, et Opengrep a rendu zéro constat avec le YAML du §6.1. Les deux moteurs ont analysé le même fichier sous Alpine ARM64.

| Opération saine | Biome avec greffons | Opengrep |
|---|---|---|
| Insérer du HTML littéral | Signalée | 0 |
| Lancer une commande construite avec une constante | Signalée | 0 |
| Lire un chemin construit avec une constante | Signalée | 0 |
| Construire une requête avec un nom de table constant | Signalée | 0 |

Les deux jeux de règles ont été ajustés au corpus visible. La détection sur des variantes vulnérables indépendantes reste à mesurer.

### 7.4 Rejouer l'essai

Reprendre le répertoire temporaire du §6.1, y ajouter le binaire musl ARM64 sous `biome-arm64` et placer les fichiers de configuration et les greffons ci-dessous dans le sous-répertoire `biome-l0/`.

```bash
mkdir -p biome-l0
find corpus demo-mca -type f \( -name '*.js' -o -name '*.ts' \) \
  | sed 's@^@/bench/@' | sort > biome-l0/targets.txt
jq '. + {plugins:["./sql.grit","./command.grit","./path.grit","./dom-xss.grit"]}' \
  biome-l0/biome-security.json > biome-l0/biome-plugins.json
jq '.linter.rules.security.noSecrets = "off"' \
  biome-l0/biome-plugins.json > biome-l0/biome-five-families.json

profile=plugins
container run --rm --arch arm64 --network none --no-dns --cpus 1 --memory 2g \
  --env RAYON_NUM_THREADS=1 --volume "$PWD:/bench:ro" --entrypoint /bin/sh \
  alpine:3.19.1 -ec '
    cd /bench/biome-l0
    config="$1"
    set -- $(cat targets.txt)
    exec /usr/bin/time -v /bench/biome-arm64 lint --config-path="./biome-$config.json" \
      --reporter=json --max-diagnostics=none "$@"
  ' bench "$profile"
```

Le profil prend la valeur `security`, `plugins` ou `five-families`. Pour le témoin complémentaire, analyser uniquement `clean/constants.js` avec le profil `five-families`, puis avec le moteur, le YAML et l'activation du suivi entre fichiers du §6.1.

`biome-security.json`

```json
{
  "linter": {
    "rules": {
      "security": {
        "noBlankTarget": "error",
        "noDangerouslySetInnerHtml": "error",
        "noDangerouslySetInnerHtmlWithChildren": "error",
        "noGlobalEval": "error",
        "noScriptUrl": "error",
        "noSecrets": "error",
        "useIframeSandbox": "error"
      },
      "preset": "none"
    }
  }
}
```

`sql.grit`

```grit
`$db.query($sql)` as $call where {
  $sql <: contains JsTemplateElement(),
  register_diagnostic(span = $call, severity = "error", message = "Use a parameterized SQL query.")
}
```

`command.grit`

```grit
`exec($command)` as $call where {
  $command <: contains JsTemplateElement(),
  register_diagnostic(span = $call, severity = "error", message = "Use a fixed executable and separate arguments.")
}
```

`path.grit`

```grit
`readFile($path, $encoding)` as $call where {
  $path <: contains JsTemplateElement(),
  register_diagnostic(span = $call, severity = "error", message = "Select the path from known safe values.")
}
```

`dom-xss.grit`

```grit
`$element.innerHTML = $html` as $assignment where {
  register_diagnostic(span = $assignment, severity = "error", message = "Use textContent for plain text.")
}
```

`clean/constants.js`

```js
import { exec } from "node:child_process";
import { readFile } from "node:fs/promises";

export function renderHeading(element) {
  element.innerHTML = "<strong>Aperçu</strong>";
}

export function printLabel() {
  const label = "preview";
  return exec(`/usr/bin/printf '%s' ${label}`);
}

export function readLabel() {
  const label = "preview";
  return readFile(`fixtures/${label}.json`, "utf8");
}

export function listLabels(db) {
  const table = "fixtures";
  return db.query(`SELECT title FROM ${table}`);
}
```

---

## 8. Sources et références

- **OWASP** : [OWASP Benchmark](https://owasp.org/projects/benchmark), [OWASP Developer Guide — Static Analysis (Semgrep)](https://devguide.owasp.org/en/05-implementation/05-static-analysis/01-semgrep/)
- **NIST** : [NIST SSDF PW.7 — Review and/or Analyze Human-Readable Code](https://pages.nist.gov/nccoe-devsecops/example-implementation-1-2/appendix-c.html#c-3-7-practice-pw-7-review-and-or-analyze-human-readable-code-to-identify-vulnerabilities-and-verify-compliance-with-security-requirements)
- **SonarSource** : [Security-related rules (2025.1)](https://docs.sonarsource.com/sonarqube-server/2025.1/user-guide/rules/security-related-rules), [Security Hotspots (2025.1)](https://docs.sonarsource.com/sonarqube-server/2025.1/user-guide/security-hotspots)
- **Opengrep** : [Releases v2.0.0](https://github.com/opengrep/opengrep/releases/tag/v2.0.0) et [v2.1.0](https://github.com/opengrep/opengrep/releases/tag/v2.1.0), [LICENSE (LGPL-2.1)](https://github.com/opengrep/opengrep/blob/v2.1.0/LICENSE), [Documentation inter-fichiers](https://github.com/opengrep/opengrep/blob/v2.1.0/docs/interfile/05-cli-and-tools.md), [Archive `opengrep-rules`](https://github.com/opengrep/opengrep-rules)
- **Semgrep** : [Semgrep Rules License v1.0](https://semgrep.dev/legal/rules-license/), [Semgrep Community Edition](https://semgrep.dev/products/community-edition)
- **GitLab et Qodana** : [GitLab SAST Analyzers](https://docs.gitlab.com/user/application_security/sast/analyzers/), [Qodana `opengrep-sast-rules` License Summary](https://github.com/qodana/opengrep-sast-rules#license-summary), [Codacy Opengrep](https://github.com/codacy/codacy-opengrep)
- **Bearer** : [Supported Languages](https://docs.bearer.com/reference/supported-languages/), [Bearer CLI v2.1.3](https://github.com/Bearer/bearer/releases/expanded_assets/v2.1.3), [Bearer Rules](https://github.com/Bearer/bearer-rules), [Elastic License 2.0](https://www.elastic.co/licensing/elastic-license)
- **Biome** : [Règle `noGlobalEval`](https://biomejs.dev/linter/rules/no-global-eval/), [Linter Plugins (GritQL)](https://biomejs.dev/linter/plugins/)
- **Dossier du projet** : `MCA-411` (`sast-and-base-image-study.md`, `design.md`, `reviews.md`, `comments.md`), `docs/architecture/options/static-analysis-market-study.md`

---

## 9. Bilan pour MCA-411

**Recommandation pour la question 16 — retenir l'option 16.1, Biome pour les bugs et Opengrep pour les failles applicatives.** MCA doit pouvoir livrer rapidement une mise à jour de sécurité proposée par Renovate et escalader lorsqu'une faille grave est détectée dans le code applicatif. Dans cette boucle, une alerte est utile si elle signale une faille à examiner ou à corriger. Une alerte sur un usage sain peut retarder le correctif et envoyer le worker IA modifier du code qui fonctionne déjà.

| Ce que MCA attend de la porte qualité | Biome avec quatre greffons | Opengrep avec les règles MCA |
|---|---|---|
| Signaler les cinq failles du corpus | 5 sur 5 | 5 sur 5 |
| Laisser passer les cinq corrections du corpus | 5 sur 5 | 5 sur 5 |
| Laisser passer quatre usages supplémentaires à données fixes | 0 sur 4. Chaque greffon a signalé un motif. | 4 sur 4. Aucune entrée non fiable n'alimentait les opérations. |
| Expliquer le constat XSS entre fichiers | Le greffon signale l'écriture dans `innerHTML`. | Le moteur suit la donnée depuis sa source dans l'autre fichier jusqu'à `innerHTML`. |

Le cas XSS montre la différence. Les deux outils alertent quand l'application insère en HTML une valeur qui vient de l'URL. Sur le témoin qui insère un titre HTML écrit en dur, le greffon Biome alerte aussi, car il voit la même affectation. Opengrep laisse passer le titre fixe. Ses règles permettent de demander si une entrée non fiable atteint l'opération sensible, ce qui correspond au type de constat dont MCA a besoin pour motiver un blocage et orienter la réparation. Les quatre alertes `noSecrets` de la démo viennent d'une règle native distincte. Leur désactivation dans le profil ciblé ne change pas les quatre signalements des greffons sur les usages sains.

**Quand choisir 16.2** — Si la politique voulue est d'interdire systématiquement certaines écritures, par exemple toute affectation à `innerHTML`, même avec un contenu fixe, alors l'alerte Biome est justifiée et le greffon applique cette politique. Cette option réutilise le binaire déjà prévu pour les bugs et prend 60 ms sur le banc Alpine ARM64. Opengrep prend 250 ms et nécessite un binaire supplémentaire ainsi que des règles YAML à maintenir. Pour une porte qui vise les failles graves tout en laissant avancer les mises à jour de sécurité, la précision observée sur les usages sains justifie ce coût sur le banc.

L'essai confirme la faisabilité sur ces exemples. Le rejeu par le worker IA, le blocage et l'escalade dans MCA, et la couverture de variantes indépendantes restent à vérifier.
