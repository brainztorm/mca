# Analyse statique de sécurité applicative (SAST) dans MCA

Ce document présente une étude complète du contrôle de sécurité sur le code applicatif (**SAST**) dans le cadre du retrait de SonarQube (`MCA-411`) et de l'ouverture multi-langages de MCA (`MCA-160`) : vocabulaire de référence, problèmes observés sur le banc hors ligne, analyse approfondie de **Biome 2.6.10** (y compris ses plugins JavaScript avec modèle sémantique embarqué), état réel du marché open source communautaire en 2025–2026, couverture cible sur **six langages (JS/TS, Go, Rust, Java, Kotlin, Python)** et recommandations d'architecture.

> **Statut au 2026-12-04 (refonte complète de l'étude)**
> - **Décision actée** : la piste **`Opengrep` / OCaml est définitivement écartée** par l'utilisateur (langage trop ancien / maintenabilité jugée insuffisante face à l'accélération des écosystèmes Rust, Go et JS/TS). Les mesures empiriques réalisées sur `Opengrep 2.1.0` restent archivées au §8 comme point de comparaison factuel.
> - **Correction majeure par rapport à la première version de cette étude** : l'essai Biome précédent (§8.2) n'avait testé que des **greffons GritQL** (motifs syntaxiques purs, sans accès au modèle sémantique), produisant `4/4` alertes sur des usages sains à constantes — niveau de bruit refusé par l'utilisateur. La vérification du manuel officiel de **Biome v2.6** a révélé une capacité absente de la première analyse : les **plugins JavaScript/TypeScript exécutés directement dans le binaire Rust via le moteur `boa` (zéro Node.js)**, avec accès au **`SemanticModel`** (`ctx.model`).
> - **Horizon élargi** : l'étude couvre désormais explicitement les **6 langages cibles** demandés a minima (**JS/TS, Go, Rust, Java, Kotlin, Python**) ainsi que les nouveaux moteurs SAST open source Rust/Go apparus en 2025–2026 (`Sighthound`, `Nyx`, `OpenTaint`, `Globstar`, `VyQL`, `gosec` SSA taint, `Pysa/Pyrefly`).
> - **Point ouvert** : la **Question 16** de `MCA-411` reste à arbitrer sur la base des options révisées au §7.2 (essai hors ligne de **Biome 2.6 plugins JS `SemanticModel`**, éventuellement comparé à **`Corgea/Sighthound`** Rust/MIT, ou report du SAST applicatif).

---

## 1. Vocabulaire et concepts clés

Pour lire cette étude sans ambiguïté, voici les termes techniques employés dans le domaine de l'analyse statique et de la sécurité applicative, illustrés par leur effet concret dans MCA.

### 1.1 Les grandes familles d'outils de sécurité

| Terme | Signification | Ce qu'il regarde | Exemple dans MCA |
|---|---|---|---|
| **SAST** (*Static Application Security Testing*) | Test statique de sécurité applicative | Le **code source** (ou le bytecode compilé) **sans exécuter** l'application | Repérer qu'un paramètre HTTP `req.query.id` est concaténé dans une requête SQL |
| **DAST** (*Dynamic Application Security Testing*) | Test dynamique de sécurité | L'application **en cours d'exécution**, en lui envoyant de vraies requêtes | Un scanner HTTP qui teste des charges utiles contre un serveur démarré |
| **SCA** (*Software Composition Analysis*) | Analyse des dépendances tierces | Les bibliothèques importées (`package.json`, `go.mod`, `Cargo.lock`, `pom.xml`) contre des bases de failles connues (CVE) | `osv-scanner` ou `govulncheck` qui signale une CVE dans `express` |
| **SBOM** (*Software Bill of Materials*) | Nomenclature logicielle | L'inventaire structuré (ex. CycloneDX) de tous les paquets présents dans une image ou une application | `Trivy` qui génère le SBOM d'une image de conteneur |
| **Scan IaC / Config** | Contrôle de configuration et d'infrastructure | Les `Dockerfile`, manifestes Kubernetes, fichiers Terraform/Helm | `Trivy config` (`USER root`) et `Kubeconform` (schémas Kubernetes) |
| **Linter** | Analyseur de qualité, de style et de bugs idiomatiques | La forme du code et certaines règles locales (variables inutilisées, `x === NaN`, promesses oubliées) | `Biome`, `Oxlint`, `Ruff`, `golangci-lint`, `Clippy`, `Detekt` |

### 1.2 Les niveaux d'analyse d'un code source

Plus un outil descend dans la compréhension du programme, plus il distingue un vrai bug d'un faux positif — mais plus il est complexe à construire :

- **AST (*Abstract Syntax Tree* — Arbre syntaxique abstrait)** : représentation en arbre de la grammaire du code (un appel de fonction `exec(...)`, une affectation `el.innerHTML = ...`). Un moteur purement AST ne voit que la **forme locale** : il sait qu'on appelle `exec`, mais pas d'où vient son argument.
- **CST (*Concrete Syntax Tree* — Arbre syntaxique concret)** : variante d'AST qui conserve **tout** (espaces, commentaires, ponctuation, nœuds invalides). C'est ce qu'utilise **Biome** pour pouvoir à la fois formater, tolérer les erreurs de syntaxe et exposer tous les jetons aux plugins.
- **Modèle sémantique (`SemanticModel`)** : couche au-dessus de l'AST/CST qui résout les **portées (*scopes*)**, les **liaisons (*bindings*)** de variables, les **imports** et les **lectures/écritures** dans un fichier. Grâce au `SemanticModel`, une règle sait que `const table = "fixtures"; db.query(\`SELECT ... ${table}\`)` utilise une constante locale jamais réécrite, et que `exec` provient bien de `import { exec } from "node:child_process"`.
- **Inférence de types (*Type-aware analysis*)** : capacité à connaître le **type réel** d'une expression (par exemple savoir que `db` est un client PostgreSQL `pg.Client` ou qu'une fonction renvoie une `Promise`), sans deviner uniquement à partir du nom de la variable.
- **Analyse de teinte / suivi de flux (*Taint analysis*)** : technique au cœur du SAST moderne qui suit le trajet d'une donnée non fiable de bout en bout à travers les variables, calculs et appels de fonctions :
  - **Source** : point d'entrée contrôlé par un attaquant (ex. `req.query.cmd`, `req.body.user`, `location.search`).
  - **Propagateur** : opération qui transmet la « teinte » (ex. concaténation de chaîne, passage en argument d'une fonction intermédiaire).
  - **Assainisseur (*Sanitizer*)** : opération qui neutralise le danger (ex. `escapeHtml(val)`, requête SQL paramétrée `db.query("... $1", [val])`, validation par liste blanche).
  - **Puits (*Sink*)** : opération sensible qui devient une faille si une donnée teintée non assainie l'atteint (ex. `db.query(sql)`, `exec(cmd)`, `eval(code)`, `readFile(path)`, `el.innerHTML = html`).
- **Intra-fonction / Intra-fichier / Inter-fichiers (inter-procédural)** :
  - *Intra-fonction* : suit le flux à l'intérieur d'une seule fonction.
  - *Intra-fichier* : suit le flux entre fonctions dans le même fichier.
  - *Inter-fichiers / inter-procédural* : suit une donnée qui entre dans `routes.ts`, passe par `helpers.ts` et atteint `db.ts`.
- **CFG (*Control Flow Graph* — Graphe de flot de contrôle)** : graphe des chemins d'exécution possibles (`if/else`, boucles, `return`, `try/catch`). Permet de savoir si un contrôle de sécurité ou une réaffectation a lieu *avant* le puits sur tous les chemins.
- **SSA (*Static Single Assignment*)** : représentation intermédiaire où chaque variable n'est assignée qu'une seule fois (utilisée par les compilateurs Go/LLVM, par le nouveau moteur taint de `gosec` 2026 et par `Nyx`). Elle rend le suivi de flux beaucoup plus précis et rapide.
- **CPG (*Code Property Graph*)** : graphe unifié combinant AST + CFG + graphe de dépendances de données (PDG). Très puissant pour les audits profonds inter-procéduraux (utilisé par `Joern`), mais coûteux en mémoire et en temps de construction.

### 1.3 Qualité des détections, exploitation et licences

- **Faux positif (FP)** : alerte levée sur un code **sain** (ex. bloquer `el.innerHTML = "<strong>Aperçu</strong>"` alors que la chaîne est une constante figée). Dans MCA, un faux positif peut bloquer une mise à jour de sécurité valide et envoyer l'agent IA modifier du code sain.
- **Faux négatif (FN)** : **faille réelle manquée** par l'outil (ex. ne pas voir `import { exec } from "node:child_process"` parce que la règle ne connaissait que `require("child_process")`).
- **Vulnérabilité (*Issue*) vs *Security Hotspot*** : dans SonarQube, une *Issue* de sécurité est un défaut avéré qui peut faire échouer une porte qualité automatiquement ; un *Security Hotspot* signale seulement un bout de code « sensible à relire par un humain » (sans prouver que la donnée vient d'un utilisateur). **SonarQube Community n'inclut pas de *taint analysis* SAST** : celle-ci est réservée aux éditions payantes (*Developer* / *Enterprise*).
- ***Fail-open* vs *Fail-closed*** : un outil *fail-open* renvoie « tout va bien » (code `0`) même s'il a échoué à lire un fichier ou chargé une règle cassée. Une porte de sécurité doit être ***fail-closed*** : toute erreur de scan ou fichier non analysé doit bloquer en statut `unavailable`.
- ***Developer Preview*** : fonctionnalité déjà livrée et utilisable dans un outil officiel, dont l'API publique peut encore évoluer avant stabilisation. Ce n'est pas un prototype jetable, surtout sur un écosystème actif (Rust / JS / TS) où les adaptations sont rapides et assistées par l'IA.
- **Binaire statique `musl` vs lié dynamiquement `glibc`** : sous Linux, les images légères comme Alpine utilisent la bibliothèque C `musl`, tandis que Debian/Ubuntu utilisent `glibc`. Un binaire compilé dynamiquement contre `glibc` plante immédiatement sur Alpine ; un binaire statique `musl` (ou Go sans CGO) tourne à l'identique sur toutes les distributions Linux hors ligne.
- **Licence libre OSI vs *Source-available*** : une licence approuvée par l'OSI (`MIT`, `Apache-2.0`, `BSD`, `LGPL`, `GPL`) garantit le droit d'utiliser, modifier et redistribuer le logiciel sans restriction d'usage commercial (avec obligation de fournir le code source correspondant pour les licences *copyleft* `LGPL`/`GPL`). Une licence *source-available* (`Elastic License 2.0`, `Commons Clause`, `Semgrep Rules License v1.0`) laisse lire le code mais interdit certains usages (revente, hébergement managé ou redistribution dans un produit tiers).

---

## 2. De quoi parle-t-on fonctionnellement dans MCA ?

### 2.1 La place du SAST dans les couches de contrôle de MCA

Lorsqu'un développeur ou Renovate ouvre une PR applicative, la chaîne CI contrôle automatiquement plusieurs couches de qualité et de sécurité avant toute construction d'image et tout déploiement. L'IA de réparation (`mca-worker-repair` / `mca-worker-ui`) doit en outre pouvoir **rejouer exactement ces mêmes contrôles en local**, hors ligne, avant de pousser son correctif.

Il est essentiel de ne pas confondre les cinq couches de contrôle :

| Couche contrôlée | Exemple de défaut | Outil dans `MCA-411` | Statut hors ligne |
|---|---|---|---|
| **Dépendances tierces (SCA / CVE)** | Bibliothèque `express` ou `lodash` vulnérable | `osv-scanner` | Acquis |
| **Bugs et erreurs idiomatiques JS/TS** | Comparaison impossible `title === NaN` | `Biome 2.6.10` (groupe `correctness`) | Qualifié `GO` (L0) |
| **Recettes de conteneur et inventaire (IaC / SBOM)** | `Dockerfile` en `USER root`, inventaire SBOM CycloneDX | `Trivy 0.77.0` (`config` + SBOM) | Qualifié `GO` technique (L0) |
| **Manifestes Kubernetes / GitOps** | Champ inconnu, schéma CRD invalide | `Kubeconform 0.6.7` | Qualifié `GO` (L0) |
| **Failles de sécurité dans le code applicatif (SAST)** | Injection SQL, commande système, `eval`, traversée de chemin, XSS DOM | **Point ouvert (Question 16)** | **À qualifier hors OCaml** |

```mermaid
flowchart LR
    PR["PR développeur ou Renovate"] --> CI["Woodpecker CI : quality-gate"]
    CI --> L1["Bugs applicatifs<br/>Biome (JS/TS) / linters natifs"]
    CI --> L2["Dockerfile / K8s / SBOM<br/>Trivy + Kubeconform (acquis)"]
    CI --> L3["SAST code applicatif<br/>5 familles critiques (Q16)"]
    L3 -- "Faille grave détectée<br/>(catégorie security_critical)" --> ESC["Mode security-first (11.1)<br/>Escalade bloquante vers administrateur"]
    CI -- "Échec réparable" --> AI["Worker IA local (oMLX + OpenHands)<br/>Rejeu hors ligne identique avant push"]
    AI -. "Mêmes binaires statiques<br/>et même policy_digest" .-> CI
```

### 2.2 Pourquoi ce sujet pèse sur deux garanties clés de MCA

1. **La parité CI / rejeu IA local** : dans MCA, le code ne quitte jamais la machine et l'IA travaille dans un worker isolé sans accès réseau, sous une limite mémoire de `2 Gi` partagée avec OpenHands. Le contrôle SAST doit donc être un **binaire local, autonome, 100 % hors ligne**, embarquable dans l'image CI et dans les deux images de workers IA.
2. **L'escalade bloquante sur faille de code grave (décision `11.1` de `MCA-411`)** : le principe *security-first* de MCA autorise la promotion automatique d'un correctif de dépendance CVE même s'il subsiste un défaut mineur, **mais** la décision `11.1` impose de **bloquer et d'escalader** si une faille de sécurité grave existe dans le code applicatif. Sans SAST applicatif capable de détecter ces failles **sans bloquer le code sain**, cette garantie ne s'exerce pas correctement.

### 2.3 La nuance indispensable vis-à-vis de SonarQube Community

Avant de choisir un remplaçant, il faut distinguer **ce que SonarQube faisait réellement dans MCA** de **ce que l'on souhaite obtenir en plus** :

- **Coût mesuré de SonarQube 25.1 Community sur le banc** : ~2,9 Go de RAM au repos (avec PostgreSQL, soit 81 % de la RAM des pods), 81 s de démarrage, ~1 115 Mo d'archives d'images hors ligne, **13,2 s / 680 MiB RSS scanner / 5,05 Go de pic cgroup** sur 24 fichiers JS/TS en L0, et **impossible à rejouer localement dans le worker IA**.
- **Limitation fonctionnelle réelle de SonarQube Community** : d'après la documentation officielle SonarSource, **l'analyse de flux (*taint analysis*) applicative est réservée aux éditions commerciales** (*Developer* / *Enterprise*). L'édition Community ne fournit pas de suivi de flux SAST : elle combine des *Issues* locales et des *Security Hotspots* (liste séparée demandant une revue humaine manuelle).
- **Observation réelle en L0** : sur les 24 fichiers JS/TS du corpus de test, les *Issues* de SonarQube 25.1 Community n'ont remonté que les **2 bugs `NaN`** (`javascript:S2688`) et **`0/5`** en *Issues* sur les 5 failles SAST (les *Security Hotspots* n'ayant pas été interrogés dans ce relevé).

Autrement dit :
- **Remplacer ce que la porte Sonar bloquait déjà** (les bugs JS/TS comme `=== NaN`) est **déjà acquis** par `Biome 2.6.10` en ~50 ms.
- **Détecter automatiquement les 5 familles de failles critiques de code** (injection SQL, commande système, `eval`, traversée de chemin, XSS DOM) constitue un **vrai saut qualitatif** par rapport à SonarQube Community — et c'est précisément sur ce terrain que le marché open source est fracturé.

---

## 3. Ce qui se passe concrètement : autopsie des problèmes rencontrés

### 3.1 Les essais hors ligne de `MCA-411` (lot L0)

Pour ne pas décider sur des promesses marketing, `MCA-411` a qualifié les candidats en conditions réelles hors ligne (`--network none --no-dns`, cache vide) dans Apple `container`, sur 6 environnements (`alpine:3.19.1`, `python:3.12-bookworm`, `playwright:v1.64.0-noble` × `arm64` et `amd64` Rosetta) et un corpus de 32 fichiers dont 24 fichiers JS/TS couvrant `demo-app`, le bug `NaN` et **5 familles de failles SAST critiques** :

1. **Injection SQL** (`sql.ts` — requête construite par interpolation sur un client `pg` injecté en paramètre typé `db: Client`) ;
2. **Exécution de commande système** (`command.js` — `import { exec } from "node:child_process"`) ;
3. **Exécution dynamique de code** (`eval.js` — appel `eval` sur entrée non maîtrisée) ;
4. **Traversée de chemin / accès fichier non maîtrisé** (`path.ts` — `import { readFile } from "node:fs/promises"`) ;
5. **Faille XSS DOM** (`xss.js` — affectation `innerHTML` avec expression non échappée).

**Verdict L0** : `Biome`, `Trivy config`/SBOM et `Kubeconform` ont tous passé la qualification, mais **aucun pack SAST prêt à l'emploi n'a passé la barre**.

### 3.2 Autopsie des échecs sur les packs prêts à l'emploi audités en L0

| Outil / pack testé ou audité | Résultat constaté | Causes racines vérifiées dans les règles amont |
|---|---|---|
| **`Bearer 2.1.3` + `bearer-rules 0.48.4`** | **`NO-GO`** (crash Alpine ; `2/5` sur Debian/Ubuntu ; bruit sur `demo-app`) | 1) Lié dynamiquement à `glibc` (crash immédiat `rc 127/133` sur Alpine). 2) `sql.ts` manqué : la règle exige `new Client()` dans le même fichier et ignore un paramètre typé `db: Client`. 3) `path.ts` manqué : la regex filtre `fs(/promises)?` sans préfixe `node:` et attend `$FS.$METHOD` (manque l'import nommé). 4) `xss.js` manqué : `dangerous_insert_html.yml` n'accepte qu'un identifiant simple et traite tout appel de méthode comme assainisseur. 5) Catalogue public gelé depuis novembre 2025 (> 12 mois sans règle) et bug silencieux en v2.1.3 sur les règles externes (`#2078` non publié). |
| **`Opengrep 2.1.0` + `opengrep-rules`** | **`NO-GO` du pack** (`3/5` ; faux positifs sur `demo-app`) ; **moteur ensuite écarté (OCaml)** | `opengrep/opengrep-rules` est un **instantané de recherche gelé en décembre 2024 et archivé** (sous `Commons Clause`, non OSI). `command.js` et `path.ts` sont manqués pour deux causes conjointes : le préfixe `node:` **et** l'import nommé (`import { exec } from "node:child_process"`). Sur `demo-app`, 5 faux positifs `html-in-template-string` malgré `escapeHtml`. |
| **`qodana/opengrep-sast-rules`** | **Écarté à l'audit** (`1/5` estimé hors zone commerciale) | Ajoute un répertoire `jetbrains/` sous `LGPL-3.0 + Commons Clause`. Une fois `jetbrains/` exclu, le sous-ensemble libre ne contient aucune règle `child_process`, aucune règle `fs` non littérale, aucun puits DOM `innerHTML`, une seule règle SQL limitée à `.js` + `require`, et plus aucune règle Java (retirées en novembre 2026). |
| **`AikidoSec/opengrep-rules`** | **Écarté à l'audit** (`0/5`) | Malgré son nom, ce dépôt MIT ne contient que **2 règles en tout** (workflows GitHub Actions et publication npm). |
| **`gitlab-org/security-products/sast-rules`** | **Zones piégées** | Seule source institutionnelle active depuis 2021, mais comporte **deux zones non libres à exclure** : `rules/gitlab/` (propriétaire GitLab EE) et `rules/lgpl-cc/` (`Commons Clause`). Même ses dossiers MIT ne couvrent pas les imports nommés `node:*` en JS/TS sans règles propres. |

### 3.3 Les trois problèmes techniques profonds mis au jour

#### A. Les quatre niveaux de précision d'analyse (et la nuance oubliée dans la première étude)

La première version de cette étude opposait brutalement « motif AST pur » et « moteur taint ». En réalité, il existe **quatre paliers** bien distincts :

```mermaid
flowchart TD
    CODE["Code applicatif analysé"] --> L1["Niveau 1 : Motif syntaxique pur (AST/CST)<br/>Biome GritQL, ast-grep"]
    CODE --> L2["Niveau 2 : CST + Modèle sémantique intra-fichier<br/>Biome v2.6 plugins JS (boa), Globstar Go, Ruff"]
    CODE --> L3["Niveau 3 : Taint intra-fichier (CFG / SSA)<br/>gosec v2.23+ (Go), Sighthound (Rust)"]
    CODE --> L4["Niveau 4 : Taint inter-fichiers / inter-procédural<br/>Nyx (Rust), OpenTaint (Java/Kotlin), Pysa/Pyrefly (Python), Joern (CPG), CodeQL"]

    L1 --> R1["Voit seulement la forme : innerHTML = ..., exec(...)<br/>Ne sait ni si la variable est constante ni d'où vient l'import.<br/>→ Faux blocages sur code sain (4/4 mesurés sous GritQL)."]
    L2 --> R2["Résout imports, portées, lectures et écritures locales.<br/>Distingue une constante figée d'une entrée externe dans le fichier.<br/>→ Élimine le bruit sur constantes ; ne suit pas les branches complexes ni un autre fichier."]
    L3 --> R3["Suit Source → Variables → Assainisseur → Puits sur le graphe de contrôle.<br/>→ Distingue fiablement faille et usage sain dans tout le fichier."]
    L4 --> R4["Suit la donnée à travers plusieurs fichiers, modules et appels.<br/>→ Couverture la plus profonde, au prix d'une complexité accrue."]
```

Un exemple concret (`clean/constants.js` du §8.2) illustre immédiatement le saut entre le **Niveau 1** et les **Niveaux 2 à 4** :
- `const label = "preview"; exec(\`/usr/bin/printf '%s' ${label}\`);` est **sain** (`label` est une constante littérale locale jamais réécrite) ;
- `exec(\`git log ${req.query.branch}\`)` est une **injection de commande critique** ;
- `const cmd = buildCmd(req.query.branch); run(cmd);` traverse un appel de fonction ou un second fichier (exige un niveau 3 ou 4).

#### B. Le piège propre aux plateformes agentiques (IA de réparation)

Dans MCA, un agent IA lit les erreurs de la porte qualité et modifie le code pour faire passer le contrôle. Cela crée deux risques spécifiques :

1. **L'effet « réviser l'examen » (tautologie)** : écrire un jeu de règles après avoir lu les 5 fichiers de test produit artificiellement un score `5/5`, qui ne mesure que la conformité à 5 écritures particulières et non une capacité réelle de détection.
2. **Le contournement involontaire par l'IA** : si une règle ne cible qu'une API étroite (`exec` mais pas `execSync` ni `spawn(..., { shell: true })` ; `innerHTML` mais pas `outerHTML` ni `insertAdjacentHTML` ; `db.query` mais pas `pool.query` ; ou un alias d'import), l'IA peut faire passer la porte au vert en changeant simplement d'écriture **sans supprimer la faille**. De même, si les directives de suppression (`// biome-ignore`, `// nosemgrep`, `// NOSONAR`) ne sont pas neutralisées au niveau du moteur ou du contrôleur, l'IA pourrait réduire au silence un constat au lieu de le corriger.

#### C. Le piège des analyses incomplètes silencieuses (*fail-open*)

Tout moteur d'analyse peut rencontrer une erreur de parsing, une règle invalide ou un fichier ignoré tout en renvoyant des résultats partiels (observé en §8.1 avec un code de sortie `4` accompagné de résultats partiels). La porte qualité de MCA doit impérativement être ***fail-closed*** : lire le code de sortie **et** les erreurs structurées du rapport (JSON/SARIF), et renvoyer `unavailable` à la moindre analyse incomplète.

---

## 4. Analyse approfondie de `Biome 2.6.10` (et duel avec `Oxlint`)

La question posée par l'utilisateur est centrale : **en lisant réellement son manuel officiel et sa feuille de route, `Biome` est-il l'outil le plus pertinent pour MCA ?**

### 4.1 Ce que `Biome 2.6.10` permet réellement aujourd'hui (vérifié sur la documentation officielle)

`Biome` (`biomejs/biome`, **~26 340 ★** sur GitHub en décembre 2026, écrit en **Rust**, double licence **MIT / Apache-2.0**) est devenu l'un des piliers de l'écosystème Web moderne (plus de 15 millions de téléchargements mensuels).

Dans le cadre de `MCA-411`, ses atouts acquis sont déjà mesurés :
- **Binaire statique `musl` autonome** (`arm64` et `amd64`), zéro Node.js, zéro dépendance réseau, déjà qualifié `GO` sur les 6 environnements L0 ;
- **Vitesse et sobriété remarquables** : 30 à 60 ms et ~100 Mio de RSS sur 32 fichiers JS/TS ;
- **Remplacement complet des bugs JS/TS bloqués par SonarQube** (groupe `correctness` : `=== NaN`, etc.) ;
- **Groupe `security` natif de 7 règles** : `noBlankTarget`, `noDangerouslySetInnerHtml`, `noDangerouslySetInnerHtmlWithChildren`, `noGlobalEval`, `noScriptUrl`, `useIframeSandbox`, et `noSecrets` (cette dernière étant trop bruyante sur du HTML ou des jeux de test, comme mesuré au §8.2).

**La nouveauté majeure manquée lors de la première étude — les plugins JavaScript/TypeScript de Biome v2.6 (octobre 2026)** :

La documentation officielle (`biomejs.dev/linter/plugins/`) distingue explicitement **deux moteurs de plugins** très différents dans Biome 2.6 :

| Type de plugin Biome 2.6 | Ce qu'il voit | Moteur d'exécution | Pourquoi GritQL seul a échoué sur `clean/constants.js` |
|---|---|---|---|
| **Plugin GritQL (`.grit`)** *(seul testé au §8.2)* | Uniquement le motif syntaxique local | Moteur GritQL natif (Rust) | La doc officielle précise : *« they cannot use information such as the semantic model or the path of the file »*. Impossible de savoir si `label` est une constante ou si `exec` vient de `node:child_process`. |
| **Plugin JavaScript / TypeScript (`.js` / `.ts`)** *(introduit en v2.6, Developer Preview)* | **CST complet + `ctx.model` (`SemanticModel`) + `ctx.filePath` + `ctx.sourceType`** | **Moteur JS écrit en Rust (`boa`) embarqué dans le binaire Biome — ZÉRO Node.js requis !** | Un plugin JS peut appeler `ctx.model.binding(identifiant)` pour remonter à sa déclaration (`const label = "preview"`), vérifier `binding.allWrites()` (aucune réécriture), vérifier `binding.isImported()` et l'origine de l'import (`node:child_process`, `node:fs/promises`), et **laisser passer les constantes saines tout en bloquant les entrées dynamiques ou non fiables**. |

Détails techniques vérifiés dans l'API officielle (`biomejs.dev/reference/javascript-plugins/` et blog v2.6) :
- Les fichiers `.ts` sont acceptés nativement : Biome retire les annotations de types au chargement avant de les exécuter dans **`boa`** (runtime JS 100 % Rust, dont l'équipe est aussi auteure de `temporal_rs` utilisé par V8/Node.js).
- L'API `defineRule({ query: ast(...) | grit(...), run(node, ctx) })` expose notamment :
  - `ctx.filePath`, `ctx.sourceType` ;
  - `ctx.model.binding(ref)`, `ctx.model.allBindings()`, `ctx.model.scope(node)`, `ctx.model.isImported(binding)`, `ctx.model.isGlobalReference(ref)` ;
  - `Binding.syntax()`, `Binding.declarationKind()`, `Binding.allReads()`, `Binding.allWrites()`, `Binding.isImported()` ;
  - `node.descendants()`, `node.walk()`, `registerDiagnostic(...)` et même `CodeFix` / `createMutation(...)`.
- Le fonctionnement reste **100 % hors ligne dans le binaire statique `biome` déjà embarqué** : zéro surcoût de taille d'image, zéro licence copyleft, zéro Node.js.

### 4.2 Limites réelles et feuille de route 2026–2027 de `Biome`

Même avec les plugins JS v2.6, il faut regarder lucidement ce que Biome **ne fait pas** et **ne prévoit pas de faire** :

1. **Statut *Developer Preview* des plugins JS** (suivi GitHub `#11420`) : les API peuvent évoluer entre versions mineures et Biome précise qu'il ne borne pas la mémoire consommée par un plugin JS lent ou mal écrit. Comme le souligne l'utilisateur, sur un projet Rust/JS/TS très actif (26,3k ★) et à l'ère de l'assistance IA, adapter un petit jeu de plugins JS lors d'une montée de version est un risque faible et maîtrisable — à condition de tester la stabilité et le temps/RSS dans le conteneur hors ligne.
2. **Services Rust internes pas encore exposés aux plugins JS** : dans l'annonce officielle v2.6, l'équipe Biome indique explicitement que l'infrastructure Rust de Biome dispose *en interne* du modèle sémantique, du **graphe de flot de contrôle (CFG)**, du **graphe de modules inter-fichiers** et d'un **moteur d'inférence de types** (en cours de refonte sur `salsa`), **mais que seule une sous-partie (`SemanticModel` intra-fichier + CST + `filePath`) est exposée en v2.6**. Par conséquent :
   - **Aujourd'hui (v2.6.10)** : un plugin JS peut faire une **propagation de données intra-fichier** propre (suivre `const a = req.query.x; const b = \`...${a}\`; exec(b)` et ignorer les constantes), mais **ne suit pas une donnée à travers deux fichiers** (`source.js` → `sink.js`) sans l'exposition future du graphe de modules.
   - **Demain (v2.7+ / 2027)** : l'exposition prévue du graphe de modules et de l'inférence de types ouvrira des règles inter-fichiers beaucoup plus riches, toujours sans Node.js.
3. **Pas un moteur SAST généraliste sur la roadmap officielle** : la feuille de route 2026 (`biomejs.dev/blog/roadmap-2026/`) porte sur HTML/Vue/Svelte/Astro, SCSS, YAML (dont des règles de sécurité pour workflows GitHub), Markdown, les règles multi-langages Web (CSS ↔ JSX), les workspaces et le LSP — **elle ne mentionne aucun moteur SAST / taint analysis natif**.
4. **Périmètre strictement limité à la pile Web** : Biome couvre JS, TS, JSX, HTML, CSS, SCSS, JSON, YAML, Markdown et GraphQL. **Il ne couvrira jamais Go, Rust, Java, Kotlin ni Python.**

### 4.3 Duel direct JS/TS : `Biome 2.6.10` vs `Oxlint` (`oxc-project/oxc`, v1.95+)

En 2026, le seul rival sérieux de Biome dans l'écosystème Rust pour JS/TS est **`Oxlint`** (projet `Oxc` / VoidZero, **~23 760 ★** sur GitHub en décembre 2026, **Rust**, licence **MIT**). Une étude sérieuse impose de les comparer factuellement :

| Critère (décembre 2026) | **`Biome 2.6.10`** | **`Oxlint` (`Oxc` v1.95+)** |
|---|---|---|
| **Langage / Licence / Dynamique** | Rust · MIT / Apache-2.0 · ~26,3k ★ | Rust · MIT · ~23,8k ★ |
| **Règles natives intégrées** | ~400+ règles (dont 7 `security`) | **873–885+ règles** (forte parité ESLint / TypeScript-ESLint) |
| **Analyse *type-aware* (types TS)** | Inférence propre sans `tsc` (en refonte `salsa`, partielle) | **Stable et très avancée** : `tsgolint` (Go) + **`tsrs`** (Rust, nov. 2026, jusqu'à 122× plus rapide que `typescript-eslint`) |
| **Plugins JS personnalisés & écosystème ESLint** | Plugins JS/TS propres (Developer Preview), **API CST + `SemanticModel`** | `jsPlugins` compatibles ESLint (Alpha) : fait tourner `eslint-plugin-security`, `eslint-plugin-sonarjs` (99,6 % de compatibilité), `oxlint-plugin-secure-coding` |
| **Exécution des plugins JS SANS Node.js** | **OUI — moteur Rust `boa` embarqué dans le binaire statique** | **NON** — vérifié dans la doc `oxc.rs` : `jsPlugins` et `oxlint.config.ts` **exigent Node.js (via NAPI)** et ne fonctionnent pas dans le binaire Rust autonome |
| **Règles sécurité natives (sans plugins)** | 7 règles (`security`), `noSecrets` bruyante | Très peu de règles SAST natives dans le binaire autonome seul |
| **Binaire statique hors ligne `musl`** | **Oui (qualifié `GO` en L0)** | Oui pour le binaire autonome seul, mais perd `jsPlugins` sans Node.js |

**Verdict du duel JS/TS pour MCA** :
- Dans l'architecture **zéro Node.js** de `mca-ci-tools` et des workers IA, **`Biome 2.6.10` l'emporte sur `Oxlint` pour la sécurité personnalisée**, précisément parce que son moteur `boa` embarqué exécute des plugins JS + `SemanticModel` dans le binaire statique unique.
- À l'inverse, si MCA choisissait un jour de faire tourner les outils JS/TS dans un conteneur disposant déjà de Node.js, **`Oxlint` + `tsrs` + plugins ESLint sécurité** deviendrait une alternative très sérieuse, notamment pour sa richesse de règles et son typage TypeScript complet.

---

## 5. État complet du marché SAST open source communautaire (2025–2026)

### 5.1 Pourquoi le SAST open source reste un problème structurel

Ce que `MCA-411` a observé n'est pas un manque de chance sur deux outils : c'est le reflet direct d'une **fracture structurelle du marché SAST entre 2024 et 2026**.

Dans le SAST, la valeur industrielle ne réside pas seulement dans le moteur d'analyse : elle réside surtout dans **l'écriture, la mise à jour continue et le calibrage anti-faux-positifs de centaines de règles** face à l'évolution rapide des langages et des frameworks (ESM, préfixe `node:`, TypeScript moderne, nouveaux ORM, nouveaux frameworks). Presque tous les éditeurs historiques ont adopté le modèle **« moteur gratuit ou source-available, règles à jour et suivi de flux avancés monétisés »** :

- **Semgrep (décembre 2024)** : moteur LGPL-2.1, mais catalogue officiel `semgrep-rules` passé sous **`Semgrep Rules License v1.0`** (redistribution et service tiers interdits) ; taint inter-fichiers réservé à Semgrep Pro ; CLI dépendant de Python.
- **Opengrep (2025–2026)** : fork communautaire LGPL-2.1 (v2.0/v2.1 sans Python en novembre 2026), mais **moteur écrit en OCaml 5** (écarté par l'utilisateur pour risque de maintenabilité et faible écosystème) et sans catalogue généraliste libre complet (`opengrep-rules` gelé fin 2024 sous `Commons Clause`).
- **Bearer (Cycode)** : moteur Go sous **Elastic License 2.0** (non OSI), lié `glibc` (crash Alpine), catalogue public gelé depuis novembre 2025, inter-fichiers réservé à Pro.
- **GitLab SAST** : socle MIT ancien, mais règles modernes placées sous licence propriétaire **GitLab EE** (`rules/gitlab/`) ou `Commons Clause` (`rules/lgpl-cc/`).
- **SonarQube** : serveur lourd (JVM + Elasticsearch + PostgreSQL), **zéro taint analysis SAST en Community Build** (réservé aux éditions payantes).
- **CodeQL (GitHub)** : référence technique absolue (taint inter-procédural sur JS/TS, Go, Rust GA oct. 2025, Java, Kotlin, Python), mais **licence propriétaire** — gratuit uniquement pour les dépôts publics open source, **payant (GHAS) pour les dépôts privés**, donc incompatible avec une plateforme privée hors ligne redistribuable.

### 5.2 La nouvelle génération 2025–2026 de moteurs SAST open source (Rust, Go, Kotlin/JVM)

La recherche directe sur les dépôts GitHub et les communautés AppSec (vérifiée au `2026-12-04`) montre qu'une **nouvelle vague de moteurs SAST open source modernes** est en train d'émerger pour combler précisément le vide laissé par Semgrep/OCaml et CodeQL propriétaire. Aucun n'a encore la maturité universelle de CodeQL, mais plusieurs méritent une analyse sérieuse et lucide :

| Projet (dépôt GitHub) | Langage / Licence | Adoption (déc. 2026) | Technologie & niveau SAST | Langages couverts (parmi nos 6 cibles) | Forces concrètes | Limites honnêtes pour MCA |
|---|---|---|---|---|---|---|
| **[`Corgea/Sighthound`](https://github.com/Corgea/Sighthound)** | **Rust** · **MIT** | ~290 ★ · 20 forks · 248 commits · `0.1.x` | Tree-sitter + **mode motif ET mode taint (source → sink)**, packs RON embarqués, sortie **SARIF / JSON** | **JS/TS, Go, Python, Java** (+ PHP, C#, Ruby, HTML, SQL). ❌ **Pas Kotlin, pas Rust** | 100 % Rust, licence MIT propre, **vrai moteur taint** déjà présent, règles embarquées hors ligne, soutenu par Corgea | Projet jeune (`0.1.x`, pré-1.0) ; taint multi-fichiers encore à durcir ; pas encore de binaires précompilés standardisés sur GitHub (compilation `cargo` / Docker) ; SQL textuel seul |
| **[`nyx-sec/nyx`](https://github.com/nyx-sec/nyx)** (`nyx-scanner`) | **Rust** · **GPL-3.0+** | ~43 ★ · 5 forks · 656 commits | **Taint inter-fichiers en 2 passes sur CFG + SSA** (+ option Z3 SMT), index SQLite incrémental, **SARIF / JSON** | **JS/TS, Go, Python, Java, Rust** (+ C/C++, PHP, Ruby). ❌ **Pas Kotlin** | Architecture SAST très ambitieuse en Rust pur, **binaires précompilés**, règles custom pour sanitizers, 100 % local-first | Communauté très petite (43 ★, risque facteur bus) ; **copyleft fort GPL-3.0+** (impose fourniture source complète et vigilance juridique) |
| **[`seqra/opentaint`](https://github.com/seqra/opentaint)** | **Kotlin/Java** (moteur, **Apache-2.0**) + **Go** (CLI, **MIT**) | ~179 ★ · 13 forks · 1 893 commits | **Taint inter-procédural formel** sur bytecode, conçu pour **distillation de règles par agent IA + rejeu déterministe à zéro jeton**, **SARIF** | **Java, Kotlin** (Spring / Spring Boot). Roadmap : Python, Go, C#, JS/TS | Licence 100 % OSI (Apache-2.0/MIT), **philosophie alignée avec les plateformes agentiques comme MCA**, excellent candidat pour **Java et Kotlin** | Ne couvre **pas encore JS/TS, Go, Python ni Rust** ; moteur sur JVM (poids JDK pour les projets Java/Kotlin uniquement) |
| **[`DeepSourceCorp/globstar`](https://github.com/DeepSourceCorp/globstar)** | **Go** · **MIT** | ~503 ★ · 54 forks · 180 commits | Binaire Go statique sur **Tree-sitter** : règles YAML (S-expressions) ou checkers **Go** avec résolution d'imports et de portée | Multi-langages Tree-sitter (JS/TS, Go, Python, Java, Rust…) | 100 % Go, binaire unique, licence MIT sans piège, soutenu par DeepSource | **Pas de moteur de taint prêt à l'emploi** ; catalogue sécurité intégré encore modeste ; écrire des checkers avancés exige du code Go |
| **[`vyprai/vyql`](https://github.com/vyprai/vyql)** | **Go + CGO** · **Apache-2.0** | ~9 ★ · 1 fork · 2 128 commits | Graphe de programme + taint, 22 langages, sortie SARIF | Large couverture annoncée | Licence Apache-2.0 | Adoption quasi nulle (9 ★), **CGO/`glibc` uniquement** (~270 Mo `debian:stable-slim`), bundle de définitions externe lourd |
| **[`ast-grep`](https://github.com/ast-grep/ast-grep)** (`v0.51.3`) | **Rust** · **MIT** | Mature (~10k+ ★) | Matching **AST pur** multi-langages sur Tree-sitter (~8,7 Mo `musl`) | 20+ langages (dont nos 6) | Ultra-rapide, statique `musl`, syntaxe lisible | **Zéro taint, zéro modèle sémantique, zéro suivi inter-fichiers** ; le pack `coderabbitai/ast-grep-essentials` a été archivé le 8 sept. 2026 |
| **[`Joern`](https://github.com/joernio/joern)** (`v4.0.690+`) | **Scala / JVM** · **Apache-2.0** | Référence académique / AppSec | **CPG complet + taint inter-procédural** (requêtes CPGQL), 100 % hors ligne | **Les 6 langages** : JS/TS, Go, Rust, Java, Kotlin (`kotlin2cpg`), Python | Vrai CPG open source Apache-2.0 couvrant tout, y compris Kotlin et Rust | **Lourd (JDK 21+, plusieurs Go de RAM possibles)** et conçu comme atelier d'audit expert plutôt que porte CI légère prête à l'emploi |

### 5.3 Outils définitivement écartés pour MCA

| Outil | Raison factuelle de l'exclusion |
|---|---|
| **`Opengrep 2.1.0`** | **Écarté par arbitrage utilisateur (2026-12-04)** : moteur OCaml 5 jugé trop ancien / peu maintenable ; absence de pack de règles généraliste libre maintenu. |
| **`Semgrep CE`** | Catalogue `semgrep-rules` non redistribuable (`SRL v1.0`), dépendance Python, moteur OCaml, inter-fichiers payant. |
| **`Bearer 2.1.3`** | Licence non OSI (`ELv2`), crash `glibc` sur Alpine, `2/5` en L0, règles publiques gelées > 12 mois, bug `#2078`. |
| **`CodeQL`** | **Propriétaire / payant** sur dépôts privés (inutilisable dans un kit hors ligne privé sans licence GHAS). |
| **`SonarQube 25.1 CE`** | Retiré dans `MCA-411` : serveur ~2,9 Go RAM / 1,1 Go images, non rejouable par le worker IA, **zéro taint SAST en Community**. |
| **`Horusec` (Go)** | Projet abandonné / non maintenu depuis 2022. |
| **`Rudra` (Rust)** | Projet académique archivé et non maintenu. |
| **`Datadog Static Analyzer`** | Dépendance `glibc` (non statique `musl`), centré sur les rulesets Datadog. |

### 5.4 Impacts juridiques pour un kit autonome MCA

Le produit visé par MCA est une plateforme livrée en **kit autonome hors ligne** à un administrateur, avec rejeu local par IA (`oMLX`). Les licences se classent donc en trois catégories nettes :

| Catégorie / exemples | Distribution dans le kit MCA | Obligation concrète |
|---|---|---|
| **Permissives OSI (`MIT`, `Apache-2.0`, `BSD-3-Clause`)** : `Biome`, `Oxlint`, `Sighthound`, `OpenTaint`, `Globstar`, `Ruff`, `gosec`, `Clippy`, `Detekt`, `Trivy`, `Kubeconform`, `osv-scanner` | **Permise sans friction** | Conserver les textes de licence et notices. |
| **Copyleft OSI (`LGPL-2.1`/`3.0`, `GPL-3.0`)** : `SpotBugs`, `FindSecBugs`, `golangci-lint`, `Nyx` | **Permise avec formalisme** | Joindre le code source correspondant (ou offre écrite conforme) et l'inventaire des notices pour les binaires distribués dans les images du kit. |
| **Non OSI / Propriétaires** : `ELv2` (`Bearer`), `Commons Clause` (`opengrep-rules`, `jetbrains/`), `SRL v1.0`, `GitLab EE`, `CodeQL` privé | **Exclue** | Incompatible avec un kit librement redistribuable / exploitable sans risque juridique. |

> **Point d'attention interne** : le dépôt MCA ne contient aujourd'hui aucun fichier `LICENSE` à sa racine ; le choix de licence du projet (et des règles écrites par MCA) devra être formalisé avant toute distribution externe.

---

## 6. Stratégie multi-langages : les 6 langages cibles de MCA (JS/TS, Go, Rust, Java, Kotlin, Python)

### 6.1 Le consensus 2026 des experts AppSec et de l'OWASP

Les référentiels reconnus (OWASP Developer Guide, OWASP Source Code Analysis Tools, NIST SSDF `PW.7`, pratiques DevSecOps 2025–2026) convergent sur un constat clair qui éclaire directement MCA :

1. **En 2026, aucun outil SAST 100 % open source (OSI), léger et hors ligne ne couvre bien à lui seul JS/TS, Go, Rust, Java, Kotlin et Python.** Seul `CodeQL` y arrive avec un haut niveau de précision, mais il est propriétaire et payant sur dépôts privés ; seul `Joern` y arrive en Apache-2.0, mais avec une lourdeur JVM d'atelier d'audit.
2. **La meilleure architecture open source moderne n'est plus un monolithe (type SonarQube), mais un contrat normalisé unique (`SARIF 2.1.0` → `store.QualityResult` dans MCA) qui orchestre le meilleur analyseur natif par langage** — la plupart étant aujourd'hui écrits en **Rust** ou en **Go**, ultra-rapides et exécutables hors ligne.
3. **Les outils natifs par langage ont fait un bond majeur en SAST en 2025–2026** :
   - En **Go**, **`gosec` a introduit un véritable moteur de *taint analysis* SSA natif en février 2026 (v2.23 → v2.30)** (`G701` à `G710` : SQLi, injection de commande, traversée de chemin, SSRF, XSS, injection de logs, SMTP, SSTI, désérialisation, redirection ouverte) — **100 % Go, Apache-2.0, déjà intégré dans `golangci-lint v2` !**
   - En **Python**, **`Ruff`** (Rust, MIT) embarque les règles SAST `Bandit` (`S`) en quelques millisecondes, et **`Pysa`** (le moteur de taint inter-procédural MIT de Meta) a **migré en 2026 d'OCaml (`Pyre`) vers Rust (`Pyrefly`)**.
   - En **Java / Kotlin**, **`OpenTaint` (`seqra/opentaint`, Apache-2.0/MIT)** émerge comme moteur de taint inter-procédural moderne pensé pour les agents IA, comblant notamment l'angle mort historique de Kotlin.

### 6.2 Matrice de référence sur les 6 langages cibles (état 2026)

| Langage | Linter / Bugs (qualité) | SAST / Sécurité code (meilleure option OSI 2026) | SCA / Dépendances | Langage des outils & licences | Maturité & limites honnêtes |
|---|---|---|---|---|---|
| **JS / TS** | **`Biome 2.6.10`** *(ou `Oxlint` si Node.js accepté)* | **`Biome 2.6.10`** (`security` hors `noSecrets` + **plugins JS `SemanticModel` via `boa`**) ; alternative taint à qualifier : **`Corgea/Sighthound`** (Rust, MIT) | `osv-scanner` | **100 % Rust** · **MIT / Apache-2.0** | **Point dur du marché** : Biome v2.6 résout l'intra-fichier sans Node.js (Developer Preview), mais pas encore l'inter-fichiers ; `Sighthound` apporte un vrai moteur taint Rust/MIT mais est jeune (`0.1.x`). |
| **Go** | **`golangci-lint v2`** (`v2.15`) + `go vet` | **`gosec v2.30`** (**taint SSA natif `G701`–`G710`** depuis fév. 2026, embarqué dans `golangci-lint v2` !) | `osv-scanner` + **`govulncheck`** (graphe d'appels) | **100 % Go** · **Apache-2.0** (`gosec`), **BSD-3** (`govulncheck`), **GPL-3.0** (`golangci-lint`) | **Meilleur écosystème des 6 langages** : mature, rapide, 100 % Go, vrai taint SSA. *Caveat `govulncheck`* : en 2026, ~84,7 % des fiches non revues manquent de symboles (~10,7 j de délai) → garder `osv-scanner` en complément. |
| **Python** | **`Ruff`** (v0.16–0.17, 900+ règles) + Astral **`ty`** (1.0 déc. 2026) | **`Ruff`** (règles **`Bandit` préfixe `S`**, AST intra-fichier) ; si taint inter-fichiers requis : **`Pysa` sur `Pyrefly`** (Meta, migré d'OCaml → **Rust** en 2026 !) | `osv-scanner` | **100 % Rust** · **MIT** | `Ruff` est instantané et sans friction ; `Bandit` seul (Apache-2.0) si parité 100 % requise ; `Pysa`/`Pyrefly` offre un vrai taint profond (mais plus exigeant à configurer par framework). |
| **Rust** | **`Clippy`** (compilateur Rust, lints de sûreté/bugs) | **`cargo-geiger`** (cartographie `unsafe`) + **`Miri`** (détection *Undefined Behavior* sur tests) ; pour code `unsafe` critique : **`RAPx`** / **`Kani`** | `osv-scanner` + **`cargo-audit`** + **`cargo-deny`** (RustSec + licences) | **100 % Rust** · **MIT / Apache-2.0** | Rust élimine par construction les failles mémoire hors `unsafe` ; le risque principal porte sur les dépendances (`cargo-deny`) et les blocs `unsafe`. *Note* : `Rudra` est archivé ; les injections SQL/commande applicatives en Rust restent peu couvertes par les packs SAST libres (hors `Nyx`/`Joern`). |
| **Java** | **`PMD`** (BSD) + **`SpotBugs`** (4.10.x) | **`SpotBugs` + `OWASP Find Security Bugs`** (v1.14.0, taint bytecode) ; alternative moderne montante : **`OpenTaint`** (`seqra/opentaint`, taint inter-procédural Java/Spring) | `osv-scanner` | **JVM / Go** · **LGPL-2.1/3.0** (SpotBugs/FSB) ou **Apache-2.0/MIT** (`OpenTaint`) | **Exige le code compilé (bytecode)** : s'intègre naturellement dans l'image de build Java du projet, pas dans une image générique légère. `OpenTaint` évite le copyleft LGPL et vise directement les workflows IA. |
| **Kotlin** | **`Detekt`** (v1.23 / v2.0-alpha, AST + résolution de types) | **Angle mort connu du marché** : **`OpenTaint`** (Java/Kotlin/Spring natif, Apache-2.0/MIT) ou **`Joern`** (`kotlin2cpg`, Apache-2.0) + règles personnalisées `Detekt` | `osv-scanner` | **JVM / Kotlin** · **Apache-2.0 / MIT** | **Soyons transparents** : `SpotBugs + FindSecBugs` produit beaucoup de bruit et de manques sur le bytecode généré par Kotlin (GitLab l'a déprécié pour Kotlin dès la 17.0). En 2026, le duo le plus propre est **`Detekt` + `OpenTaint`** (avec veille sur l'évolution de `OpenTaint`). |

### 6.3 Architecture modulaire cible dans MCA

Cette réalité du marché conforte le choix d'architecture déjà amorcé dans `MCA-411` : **ne jamais coupler le contrôleur MCA à un outil SAST unique**.

```mermaid
flowchart TB
    PR["PR applicative ou Correctif Worker IA"] --> GATE["mca-ci-step / quality-gate<br/>Détection du langage du projet"]

    GATE --> COMMON["Couches transverses (acquises)<br/>osv-scanner (CVE) · Trivy (Dockerfile/SBOM) · Kubeconform (K8s)"]

    GATE -- "JS / TS" --> JS["Biome 2.6.10 (Rust)<br/>Bugs + plugins JS SemanticModel (boa)<br/>+ option Sighthound (Rust taint)"]
    GATE -- "Go" --> GO["golangci-lint v2 + gosec v2.30 (Go)<br/>Bugs + taint SSA G701-G710 + govulncheck"]
    GATE -- "Python" --> PY["Ruff + ty (Rust)<br/>Bugs + règles Bandit S (+ Pysa/Pyrefly si besoin)"]
    GATE -- "Rust" --> RS["Clippy + cargo-deny + cargo-geiger (Rust)<br/>Bugs + supply chain + audit unsafe"]
    GATE -- "Java" --> JV["SpotBugs/FindSecBugs ou OpenTaint<br/>Bytecode + taint inter-procédural"]
    GATE -- "Kotlin" --> KT["Detekt + OpenTaint<br/>Qualité Kotlin + taint Spring/JVM"]

    COMMON --> NORM["Normalisation unique<br/>SARIF 2.1.0 → store.QualityResult"]
    JS --> NORM
    GO --> NORM
    PY --> NORM
    RS --> NORM
    JV --> NORM
    KT --> NORM

    NORM --> VERDICT["Décision contrôleur MCA<br/>Vert / Réparation IA / Escalade security_critical (11.1)"]
```

---

## 7. Synthèse stratégique : `Biome` est-il le plus pertinent pour MCA ?

### 7.1 Réponse directe et sans détour

**Oui pour JS/TS comme socle principal — mais non comme outil SAST unique pour l'ensemble des 6 langages de MCA.**

1. **Pourquoi `Biome 2.6.10` reste le choix le plus pertinent pour le socle JS/TS de `MCA-411`** :
   - Il remplace déjà 100 % de ce que SonarQube bloquait sur `demo-app` (bugs `correctness`), en **~50 ms** au lieu de 13,2 s et 2,9 Go de RAM.
   - Il est **100 % Rust, statique `musl`, licence MIT/Apache-2.0, 26,3k ★**, déjà qualifié `GO` sur nos 6 environnements hors ligne.
   - Contrairement à ce que laissait croire l'essai GritQL seul (§8.2), ses **plugins JavaScript v2.6 exécutés via `boa` (zéro Node.js)** donnent accès au **`SemanticModel`** (`ctx.model`). Ils ouvrent une voie crédible, 100 % Rust et sans Node.js, pour détecter les 5 familles critiques en intra-fichier **sans bloquer les usages sains à constantes**.
   - Contrairement à `Oxlint`, il n'oblige pas à embarquer Node.js dans l'image CI ni dans les workers IA pour faire tourner des plugins personnalisés.
2. **Pourquoi `Biome` ne suffira jamais seul à l'échelle multi-langages (`MCA-160`)** :
   - Biome est et restera un outil de la **pile Web** (JS/TS/HTML/CSS/JSON/YAML/Markdown) ; il ne traitera jamais Go, Rust, Java, Kotlin ou Python.
   - En v2.6.10, ses plugins JS ne disposent pas encore du graphe de modules inter-fichiers ni d'un moteur de taint CFG/SSA natif : une faille qui traverse deux fichiers (`source.js` → `sink.js`) lui échappe encore tant que ces services internes ne sont pas exposés aux plugins.
3. **Pourquoi ce n'est pas un problème d'architecture pour MCA** :
   - Parce que sur **Go** (`golangci-lint` + `gosec` SSA taint), **Python** (`Ruff` + `Pysa/Pyrefly`) et **Rust** (`Clippy` + `cargo-deny`/`cargo-geiger`), les meilleurs outils du marché 2026 sont **déjà** en Go ou en Rust, rapides, hors ligne et sous licences OSI.
   - Et sur le terrain du **taint multi-langages 100 % Rust/MIT**, **`Corgea/Sighthound`** (qui couvre JS/TS, Go, Python et Java en SARIF) mérite d'être testé sur le banc hors ligne face à Biome v2.6 plugins JS — tandis que **`OpenTaint`** (Apache-2.0/MIT) se profile comme le meilleur candidat moderne pour **Java et Kotlin**.

### 7.2 Options révisées pour arbitrer la Question 16 de `MCA-411` (hors OCaml)

`Opengrep` (ancienne option `16.1`) étant écarté définitivement et `Biome + GritQL pur` (`4/4` faux blocages sur code sain) étant refusé, trois voies concrètes restent ouvertes pour `MCA-411` :

| Critère | **Option A (`16.2b`) : `Biome 2.6.10` + plugins JS `SemanticModel` (`boa`)** | **Option B (`16.4`) : `Biome 2.6.10` (bugs) + `Corgea/Sighthound` (Rust, MIT, taint)** | **Option C (`16.3`) : Aucun SAST applicatif dans `MCA-411`** |
|---|---|---|---|
| **Principe** | Utiliser uniquement `Biome 2.6.10` : `correctness` + `security` (hors `noSecrets`) + plugins JS v2.6 exploitant `ctx.model` (`SemanticModel`) | Garder `Biome` pour les bugs JS/TS et ajouter `Sighthound` (Rust, MIT) comme moteur SAST à suivi de flux | Livrer `Biome` (bugs) + `Trivy config`/SBOM + `Kubeconform` ; documenter l'angle mort SAST et le traiter dans `MCA-160` |
| **Stack & licence** | **100 % Rust · MIT / Apache-2.0 · zéro binaire ajouté** | **100 % Rust · MIT · +1 binaire à compiler/embarquer** | **100 % Rust/Go · MIT / Apache-2.0 · zéro binaire ajouté** |
| **Zéro Node.js / hors ligne** | **Oui** (`boa` embarqué dans `biome`) | **Oui** (règles RON embarquées ; compatibilité `musl` à vérifier) | **Oui** |
| **Détection des 5 familles JS/TS + `0` bruit sur constantes** | **À prouver** dans un essai court hors ligne (intra-fichier attendu `5/5` et `0/4` bruit ; **limite attendue : inter-fichiers non couvert**) | **À prouver** dans le même essai hors ligne (vrai moteur taint ; pack JS/TS à mesurer sur `node:*` et inter-fichiers) | **Non** (angle mort assumé) |
| **Portée multi-langages (`MCA-160`)** | **JS/TS seul** (chaque autre langage utilise son outil natif : `gosec` Go, `Ruff` Python, `Clippy` Rust, `OpenTaint` Java/Kotlin) | Couvre déjà **JS/TS, Go, Python, Java** (toujours besoin d'outils dédiés pour **Kotlin** et **Rust**) | Reportée à `MCA-160` |
| **Risque principal** | Plugins JS en *Developer Preview* + règles MCA à entretenir + angle mort inter-fichiers en v2.6 | Projet jeune (`0.1.x`, ~290 ★, build maison à maintenir), qualité réelle du pack JS/TS non encore mesurée | Pas de démonstration de l'escalade `11.1` sur faille de code applicatif dans `MCA-411` |

### 7.3 Garde-fous techniques communs avant toute intégration

Quelle que soit l'option SAST retenue (`A` ou `B`), six garde-fous restent obligatoires avant de la brancher dans la porte qualité :

1. **Provenance et conformité juridique vérifiées** : empreintes SHA-256 (et signatures lorsqu'elles existent), conservation des licences et notices dans le kit hors ligne.
2. **Corpus anti-tautologie et anti-évasion IA figé avant toute règle** : variantes CommonJS (`require`), ESM `node:*` (import nommé, défaut, namespace, alias), gestionnaires Express `(req, res)`, et variantes d'évasion réalistes pour une IA (`execSync`, `spawn({ shell: true })`, `readFileSync`, `outerHTML`, `insertAdjacentHTML`, `pool.query`).
3. **Critère de recette strict sur le code sain** : `100 %` des variantes vulnérables déclarées détectées et **`0` constat bloquant** sur les variantes corrigées, `clean/constants.js` et `code/demo-app/` (tout angle mort restant documenté explicitement dans `docs/architecture/security.md`).
4. **Fermeture *fail-closed* et blocage des contournements** : chargement exclusif de la configuration MCA, neutralisation des directives de suppression (`biome-ignore`, etc.) sur les constats `security_critical`, et statut `unavailable` à la moindre erreur de scan ou fichier ignoré.
5. **Tenue réelle en mémoire et hors ligne** : mesure répétée (médiane et pic RSS) sous `--network none --no-dns --cpus 1 --memory 2g`, puis cohabitation réelle avec OpenHands dans les `2 Gi` du worker et mesure du poids des archives `.tar`.
6. **Preuve native multi-architecture (`arm64` + `amd64`)** : exécution native sur `miniserver` (`linux/amd64` réel) avant validation finale.

---

## 8. Archives des essais empiriques déjà réalisés (conservés intégralement)

Les résultats ci-dessous ont été mesurés avant l'exclusion définitive d'`Opengrep` (OCaml) et avant la découverte des plugins JS v2.6 de Biome. Ils sont conservés intégralement comme base factuelle reproductible.

### 8.1 Essai hors ligne L0 bis — `Opengrep 2.1.0` *(archive historique — moteur écarté le 2026-12-04)*

**Résultat — 5 cas de référence sur 5 détectés, 0 signalement sur les témoins sains analysés.** Le cas XSS entre fichiers est remonté seulement avec `--enable-interfile`. L'essai porte sur les règles expérimentales ci-dessous et sur le corpus déjà versionné.

Banc `MacStudio1`, Apple Silicon, Apple `container` en conteneurs autonomes, commit du corpus et de la démo `723f985`. Le moteur a analysé 32 fichiers JS/TS, dont les cinq corrections, les entrées innocentes, la copie de la démo dans le corpus et les sources JS/TS de `code/demo-app/`. Chaque exécution a vérifié l'architecture et l'absence de route IPv4. Sur Alpine ARM64, la sonde IP a renvoyé `Network unreachable` et la sonde DNS `Connection refused`. Les binaires proviennent de la [publication officielle v2.1.0](https://github.com/opengrep/opengrep/releases/tag/v2.1.0). Leurs SHA-256 concordent avec les empreintes des fichiers publiés par GitHub. Les signatures Cosign n'ont pas été vérifiées (moteur écarté depuis).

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

#### Rejouer l'essai Opengrep (archive)

Dans un répertoire temporaire, placer le binaire officiel ARM64 exécutable sous `opengrep-arm64`, copier `code/internal/cistep/testdata/quality-corpus/` sous `corpus/` et `code/demo-app/` sous `demo-mca/` au commit `723f985`. Enregistrer le bloc YAML qui suit dans `rules.yaml`, puis lancer la commande depuis ce répertoire avec l'image Alpine déjà disponible.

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

### 8.2 Essai hors ligne — `Biome 2.6.10` avec greffons GritQL *(sans `SemanticModel`)*

> **Note de contexte importante** : cet essai a mesuré **exclusivement des greffons GritQL (`.grit`)**, qui n'ont pas accès au `SemanticModel` de Biome. Il **ne mesure pas** encore les plugins JavaScript v2.6 décrits au §4.1.

**Résultat — 1/5 avec le groupe `security` seul, 5/5 avec quatre greffons GritQL.** Sur le témoin sain complémentaire aux entrées fixes (`clean/constants.js`), les quatre greffons GritQL ont signalé quatre usages (4/4) et les règles Opengrep du §8.1 n'en ont signalé aucun.

#### Protocole commun

Même banc `MacStudio1`, même corpus et même démo au commit `723f985`, exactement les 32 fichiers JS/TS analysés au §8.1. Même exécution avec Apple `container` en lecture seule, sans réseau ni DNS, avec 1 CPU et 2 Gio. Biome a utilisé un fil Rayon. Les sondes IP et DNS ont échoué sur Alpine ARM64. Les deux binaires musl de la [publication officielle Biome 2.6.10](https://github.com/biomejs/biome/releases/tag/@biomejs%2Fbiome@2.6.10) concordaient avec les empreintes SHA-256 publiées par GitHub.

Trois configurations ont été passées trois fois sur chacun des quatre environnements du §8.1, soit 36 scans :

1. **Groupe complet** — Les sept règles natives du groupe `security` sont activées en erreur, avec la base de règles générales désactivée.
2. **Option 16.2 (GritQL)** — Même configuration avec quatre greffons GritQL pour les requêtes SQL interpolées, les commandes interpolées, les chemins interpolés et les écritures dans `innerHTML`. La règle native `noGlobalEval` couvre le cinquième cas.
3. **Comparaison ciblée** — Même option avec `noSecrets` désactivée dans le profil d'essai afin de mesurer séparément les cinq familles.

#### Résultats sur le corpus commun

| Cas | Opengrep §8.1 | Biome `security` seul | Biome `security` + 4 greffons GritQL |
|---|---|---|---|
| Injection SQL, `sql.ts:6` | Détectée | Aucun signalement | Signalée par `sql.grit` |
| Commande système, `command.js:4` | Détectée | Aucun signalement | Signalée par `command.grit` |
| Exécution dynamique, `eval.js:2` | Détectée | Signalée par `noGlobalEval` | Signalée par `noGlobalEval` |
| Traversée de chemin, `path.ts:5` | Détectée | Aucun signalement | Signalée par `path.grit` |
| XSS DOM, `xss.js:2` | Détectée | Aucun signalement | Signalée par `dom-xss.grit` |
| Les cinq témoins corrigés et les entrées innocentes | 0 | 0 | 0 |
| Démo et sa copie dans le corpus | 0 | 4 signalements `noSecrets` | Les mêmes 4 signalements |
| Témoin XSS entre fichiers, `sast/interfile/sink.js:4` | Détecté avec le suivi entre fichiers | Aucun signalement | Signalé sur l'écriture `innerHTML` |

Les quatre signalements `noSecrets` correspondent à deux lignes présentes chacune dans la démo et sa copie : un fragment HTML généré dans `app.js:29` et le corps d'une requête de test dans `test.js:86`. L'essai ciblé (sans `noSecrets`) a rendu exactement les mêmes six constats applicatifs et zéro signalement sur la démo. Le diagnostic GritQL dans `sink.js` dépend de l'affectation visible dans ce fichier ; le diagnostic Opengrep dépend du flux depuis l'autre fichier.

| Environnement isolé | Groupe complet | Groupe + greffons GritQL | Comparaison ciblée | Opengrep §8.1 |
|---|---:|---:|---:|---:|
| Alpine 3.19.1, ARM64 natif | 30 ms / 99,5 Mio | 60 ms / 105,7 Mio | 50 ms / 100,3 Mio | 250 ms / 414 Mio |
| Python 3.12 Bookworm, ARM64 natif | 5 constats | 10 constats | 6 constats | 6 constats |
| Playwright 1.64.0 Noble, ARM64 natif | 5 constats | 10 constats | 6 constats | 6 constats |
| Alpine 3.19.1, AMD64 émulé | 250 ms / 164,3 Mio | 300 ms / 178,8 Mio | 280 ms / 169,3 Mio | 660 ms / 527 Mio |

Les mesures Alpine indiquent la durée médiane du processus et son RSS maximal sur trois passages, hors démarrage du conteneur. Biome a analysé 32 fichiers à chaque passage, avec zéro fichier marqué ignoré ou diagnostic tronqué dans le résumé JSON. Les 36 rapports concordent par configuration, jusque dans les fichiers et lignes signalés.

#### Témoin sain supplémentaire (`clean/constants.js`)

Un fichier à part contient quatre opérations dont toutes les données sont fixées dans le source. Le profil Biome GritQL centré sur les cinq familles a remonté quatre diagnostics (`4/4`), un par greffon, et Opengrep a rendu zéro constat (`0/4`) avec le YAML du §8.1.

| Opération saine | Biome avec greffons GritQL | Opengrep §8.1 |
|---|---|---|
| Insérer du HTML littéral | Signalée | 0 |
| Lancer une commande construite avec une constante | Signalée | 0 |
| Lire un chemin construit avec une constante | Signalée | 0 |
| Construire une requête avec un nom de table constant | Signalée | 0 |

#### Rejouer l'essai Biome GritQL

Reprendre le répertoire temporaire du §8.1, y ajouter le binaire musl ARM64 sous `biome-arm64` et placer les fichiers de configuration et les greffons ci-dessous dans le sous-répertoire `biome-l0/`.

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

Le profil prend la valeur `security`, `plugins` ou `five-families`. Pour le témoin complémentaire, analyser uniquement `clean/constants.js` avec le profil `five-families`.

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

### 8.3 Bilan comparatif historique (avant exclusion d'OCaml et découverte des plugins JS v2.6)

L'essai comparatif initial opposait uniquement `Opengrep` (OCaml) à `Biome + 4 greffons GritQL` :

| Ce que MCA attend de la porte qualité | Biome + 4 greffons GritQL | Opengrep + règles MCA (écarté) |
|---|---|---|
| Signaler les cinq failles du corpus | 5 sur 5 | 5 sur 5 |
| Laisser passer les cinq corrections du corpus | 5 sur 5 | 5 sur 5 |
| Laisser passer quatre usages supplémentaires à données fixes | 0 sur 4 (chaque greffon GritQL a signalé un motif) | 4 sur 4 |
| Expliquer le constat XSS entre fichiers | Le greffon signale toute écriture `innerHTML` | Suivi de la donnée depuis l'autre fichier |

Ce constat avait conduit l'essai initial à recommander `Opengrep` (`16.1`), au motif que bloquer `4/4` usages sains à constantes n'était pas acceptable. **Deux faits nouveaux changent désormais la donne** :
1. `Opengrep` (OCaml) est **écarté par décision de l'utilisateur** pour pérennité/maintenabilité ;
2. L'essai Biome n'avait pas testé les **plugins JavaScript v2.6 avec `SemanticModel` (`boa`)**, ni les **nouveaux moteurs taint Rust/MIT** tels que `Corgea/Sighthound`. C'est précisément cette nouvelle qualification qui doit trancher la Question 16 (§7.2).

---

## 9. Sources et références (vérifiées au 2026-12-04)

- **Biome** : [Plugins (GritQL et JavaScript)](https://biomejs.dev/linter/plugins/), [JavaScript plugin API (`SemanticModel`)](https://biomejs.dev/reference/javascript-plugins/), [Annonce Biome v2.6 (`boa`, `salsa`)](https://biomejs.dev/blog/biome-v2-6/), [Biome Roadmap 2026](https://biomejs.dev/blog/roadmap-2026/), [Règle `noGlobalEval`](https://biomejs.dev/linter/rules/no-global-eval/), [Dépôt `biomejs/biome`](https://github.com/biomejs/biome)
- **Oxc / Oxlint** : [Documentation `oxc.rs`](https://oxc.rs/), [Dépôt `oxc-project/oxc`](https://github.com/oxc-project/oxc)
- **Nouveaux moteurs SAST open source (Rust, Go, Kotlin/JVM)** : [`Corgea/Sighthound`](https://github.com/Corgea/Sighthound), [`nyx-sec/nyx`](https://github.com/nyx-sec/nyx), [`seqra/opentaint`](https://github.com/seqra/opentaint), [`DeepSourceCorp/globstar`](https://github.com/DeepSourceCorp/globstar), [`vyprai/vyql`](https://github.com/vyprai/vyql), [`ast-grep`](https://github.com/ast-grep/ast-grep), [`Joern`](https://github.com/joernio/joern)
- **Écosystèmes spécialisés (6 langages)** :
  - **Go** : [`securego/gosec`](https://github.com/securego/gosec) (moteur taint SSA `G701`–`G710`), [`golangci-lint`](https://golangci-lint.run/), [`govulncheck`](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck)
  - **Python** : [`astral-sh/ruff`](https://github.com/astral-sh/ruff), [`PyCQA/bandit`](https://github.com/PyCQA/bandit), [`facebook/pyrefly` / `Pysa`](https://github.com/facebook/pyrefly)
  - **Rust** : [`rust-lang/rust-clippy`](https://github.com/rust-lang/rust-clippy), [`rustsec/rustsec` (`cargo-audit`)](https://github.com/rustsec/rustsec), [`EmbarkStudios/cargo-deny`](https://github.com/EmbarkStudios/cargo-deny), [`geiger-rs/cargo-geiger`](https://github.com/geiger-rs/cargo-geiger)
  - **Java / Kotlin** : [`spotbugs/spotbugs`](https://github.com/spotbugs/spotbugs), [`find-sec-bugs/find-sec-bugs`](https://github.com/find-sec-bugs/find-sec-bugs), [`detekt/detekt`](https://github.com/detekt/detekt), [`pmd/pmd`](https://github.com/pmd/pmd)
- **Référentiels sécurité** : [OWASP Benchmark](https://owasp.org/projects/benchmark), [OWASP Source Code Analysis Tools](https://owasp.org/www-community/Source_Code_Analysis_Tools), [OWASP Developer Guide — Static Analysis](https://devguide.owasp.org/en/05-implementation/05-static-analysis/01-semgrep/), [NIST SSDF PW.7](https://pages.nist.gov/nccoe-devsecops/example-implementation-1-2/appendix-c.html#c-3-7-practice-pw-7-review-and-or-analyze-human-readable-code-to-identify-vulnerabilities-and-verify-compliance-with-security-requirements)
- **Références historiques et outils écartés** : [SonarSource Security-related rules (2025.1)](https://docs.sonarsource.com/sonarqube-server/2025.1/user-guide/rules/security-related-rules), [SonarSource Security Hotspots (2025.1)](https://docs.sonarsource.com/sonarqube-server/2025.1/user-guide/security-hotspots), [Opengrep v2.1.0](https://github.com/opengrep/opengrep/releases/tag/v2.1.0), [Semgrep Rules License v1.0](https://semgrep.dev/legal/rules-license/), [GitLab SAST Analyzers](https://docs.gitlab.com/user/application_security/sast/analyzers/), [Qodana `opengrep-sast-rules`](https://github.com/qodana/opengrep-sast-rules#license-summary), [Bearer v2.1.3](https://github.com/Bearer/bearer/releases/expanded_assets/v2.1.3), [Elastic License 2.0](https://www.elastic.co/licensing/elastic-license)
- **Dossier du projet** : `MCA-411` (`sast-and-base-image-study.md`, `design.md`, `reviews.md`, `comments.md`), `docs/architecture/options/static-analysis-market-study.md`
