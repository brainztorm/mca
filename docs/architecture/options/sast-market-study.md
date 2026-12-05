# Étude de marché (2026) — Catégorie 2 : SAST pur (sécurité du code applicatif, 6 langages)

> **Index des études** : [`static-analysis-market-study.md`](static-analysis-market-study.md) · **Choix retenus pour MCA** : [`../tech-choices/sast.md`](../tech-choices/sast.md) · **Vocabulaire** : [`../tech-choices/README.md#3-vocabulaire-commun`](../tech-choices/README.md#3-vocabulaire-commun) · **Écrire nos propres règles** : [`sast-rules-sources.md`](sast-rules-sources.md)

Cette étude analyse l'état réel du marché **SAST open source communautaire en 2025–2026**, les problèmes structurels rencontrés sur le banc hors ligne `MCA-411`, les capacités exactes de **Biome 2.6.10** (incluant ses plugins JS `SemanticModel` via `boa`), les nouveaux moteurs SAST Rust/Go/Kotlin émergents, la couverture des **6 langages cibles (JS/TS, Go, Rust, Java, Kotlin, Python)**, et archive l'intégralité des essais empiriques déjà menés.

> **Périmètre strict** : uniquement la détection de vulnérabilités écrites dans le code source applicatif. Pour la qualité de code et les bugs idiomatiques, voir [`code-quality-market-study.md`](code-quality-market-study.md) ; pour les dépendances tierces (SCA/SBOM), voir [`sca-market-study.md`](sca-market-study.md).

### Où se situe cette étude dans la chaîne MCA ?

```mermaid
flowchart LR
    PR["Pull Request<br/>Renovate · Dev · IA"] --> SCA["3. SCA<br/>Dépendances"]
    SCA --> QUAL["1. Qualité & bugs"]
    QUAL --> SAST["▶ 2. SAST applicatif ◀<br/>(cette étude)"]
    SAST --> BUILD["Tests & Image"]
    BUILD --> PROD["Préprod → Prod"]
    style SAST fill:#1d4ed8,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
```

> **En bref — À quoi sert cette étude pour MCA ?**
> Le **SAST** (*Static Application Security Testing*) détecte les failles de sécurité écrites directement dans le code de l'application (injections SQL, commande système, traversée de chemin, XSS, `eval`…) sans l'exécuter. Dans une boucle automatisée avec IA, le défi est de trouver des outils **100 % libres et hors ligne** capables de suivre le flux des données (**analyse de teinte**) afin d'éviter les faux blocages sur du code sain. Pour une vue accessible avant le détail technique, voir [`../tech-choices/functional-overview.md`](../tech-choices/functional-overview.md) et [`../tech-choices/sast.md`](../tech-choices/sast.md).

---

## 1. Pourquoi le SAST open source est un point dur structurel en 2025–2026

### 1.1 Le modèle « moteurs libres, règles monétisées »

Dans le SAST, la valeur industrielle ne réside pas uniquement dans le parseur : elle réside surtout dans **l'écriture, la mise à jour continue et le calibrage anti-faux-positifs de centaines de règles** face aux évolutions rapides des langages et frameworks (ESM, préfixe `node:`, TypeScript moderne, nouveaux ORM et frameworks web).

Entre fin 2024 et fin 2026, la quasi-totalité des éditeurs historiques ont verrouillé leurs règles à jour ou leur suivi de flux avancé :

- **Semgrep (décembre 2024)** : moteur LGPL-2.1, mais catalogue officiel `semgrep-rules` passé sous **`Semgrep Rules License v1.0`** (redistribution et usage tiers interdits) ; taint inter-fichiers réservé à Semgrep Pro ; CLI dépendant de Python 3.10+.
- **Opengrep (2025–2026)** : fork communautaire LGPL-2.1 (v2.0/v2.1 sans Python en novembre 2026), mais **moteur écrit en OCaml 5** (définitivement écarté par l'utilisateur le `2026-12-04` pour risque de maintenabilité et écosystème restreint) et sans catalogue généraliste libre maintenu (`opengrep-rules` figé fin 2024 sous `Commons Clause`).
- **Bearer (Cycode)** : moteur Go sous **Elastic License 2.0** (non OSI), lié dynamiquement à `glibc` (crash Alpine), catalogue public gelé depuis novembre 2025 (> 12 mois), bug `#2078` sur règles externes, inter-fichiers réservé à Pro.
- **GitLab SAST** : dépôt `sast-rules` actif, mais règles modernes placées sous licence propriétaire **GitLab EE** (`rules/gitlab/`) ou `Commons Clause` (`rules/lgpl-cc/`).
- **SonarQube Community** : **zéro *taint analysis* SAST** (réservée aux éditions Developer/Enterprise) ; les *Issues* de SonarQube 25.1 CE ont donné **`0/5`** sur les 5 failles SAST JS/TS du corpus L0 de `MCA-411`.
- **CodeQL (GitHub)** : référence technique absolue (taint inter-procédural sur JS/TS, Go, Rust GA oct. 2025, Java, Kotlin, Python), mais **propriétaire et payant (GHAS)** sur dépôts privés — incompatible avec une plateforme privée hors ligne redistribuable.

### 1.2 Les quatre niveaux de précision d'analyse (et pourquoi le niveau compte pour une IA)

```mermaid
flowchart TD
    CODE["Code applicatif analysé"] --> L1["Niveau 1 : Motif syntaxique pur (AST/CST)<br/>Biome GritQL, ast-grep"]
    CODE --> L2["Niveau 2 : CST + Modèle sémantique intra-fichier<br/>Biome v2.6 plugins JS (boa), Globstar Go, Ruff Bandit"]
    CODE --> L3["Niveau 3 : Taint intra-fichier (CFG / SSA)<br/>gosec v2.23+ (Go), Sighthound (Rust)"]
    CODE --> L4["Niveau 4 : Taint inter-fichiers / inter-procédural<br/>Nyx (Rust), OpenTaint (Java/Kotlin), Pysa/Pyrefly (Python), Joern (CPG), CodeQL"]

    L1 --> R1["Voit seulement la forme : innerHTML = ..., exec(...)<br/>Ne sait ni si la variable est constante ni d'où vient l'import.<br/>→ 4/4 faux blocages mesurés sur clean/constants.js."]
    L2 --> R2["Résout imports, portées, lectures et écritures locales.<br/>Distingue une constante figée d'une entrée externe dans le fichier.<br/>→ Élimine le bruit sur constantes ; limité à un seul fichier."]
    L3 --> R3["Suit Source → Variables → Assainisseur → Puits sur le graphe de contrôle.<br/>→ Distingue fiablement faille et usage sain dans tout le fichier."]
    L4 --> R4["Suit la donnée à travers plusieurs fichiers, modules et appels.<br/>→ Couverture la plus profonde, au prix d'une complexité accrue."]
```

Deux risques spécifiques aux plateformes agentiques (worker IA de réparation) s'ajoutent aux enjeux SAST classiques :
1. **L'effet « réviser l'examen » (tautologie)** : ajuster des règles sur un corpus de 5 fichiers déjà connu produit un `5/5` trompeur.
2. **Le contournement involontaire par l'IA** : si la règle ne couvre que `exec` (pas `execSync` ni `spawn({ shell: true })`), `innerHTML` (pas `outerHTML` ni `insertAdjacentHTML`) ou `db.query` (pas `pool.query`), ou laisse passer `// biome-ignore` / `// nosemgrep`, l'IA peut faire passer le contrôle au vert **sans corriger la vulnérabilité**.

---

## 2. Autopsie des packs prêts à l'emploi audités en L0 (`MCA-411`)

Lors du lot L0 (`--network none --no-dns`, 6 environnements `alpine:3.19.1`, `python:3.12-bookworm`, `playwright:v1.64.0-noble` × `arm64`/`amd64`, corpus de 32 fichiers dont 5 familles critiques JS/TS : SQLi `sql.ts`, commande `command.js`, `eval.js`, traversée de chemin `path.ts`, XSS DOM `xss.js`) :

| Outil / pack prêt à l'emploi | Résultat constaté | Causes racines vérifiées dans les règles amont |
|---|---|---|
| **`Bearer 2.1.3` + `bearer-rules 0.48.4`** | **`NO-GO`** (crash Alpine ; `2/5` Debian/Ubuntu ; bruit `demo-app`) | Lié `glibc` (crash `rc 127/133` sur Alpine) ; `sql.ts` exige `new Client()` dans le fichier ; `path.ts` ignore `node:fs/promises` + import nommé ; `xss.js` traite tout appel de méthode comme assainisseur ; règles gelées > 12 mois + bug `#2078`. |
| **`Opengrep 2.1.0` + `opengrep-rules`** | **`NO-GO` du pack** (`3/5` ; 5 FP sur `demo-app`) ; **moteur écarté ensuite (OCaml)** | Instantané archivé déc. 2024 (`Commons Clause`) ; `command.js` et `path.ts` manqués à cause du préfixe `node:` + import nommé (`import { exec } from "node:child_process"`) ; 5 FP `html-in-template-string` malgré `escapeHtml`. |
| **`qodana/opengrep-sast-rules`** | **Écarté à l'audit** (`1/5` estimé hors `Commons Clause`) | Ajoute `jetbrains/` sous `LGPL-3.0 + Commons Clause` ; hors cette zone, aucune règle `child_process`, `fs` non littéral ni `innerHTML`, 1 règle SQL `.js`+`require` seulement, règles Java retirées en nov. 2026. |
| **`AikidoSec/opengrep-rules`** | **Écarté à l'audit** (`0/5`) | Dépôt MIT contenant uniquement 2 règles (GitHub Actions / publication npm). |
| **`gitlab-org/security-products/sast-rules`** | **Zones non libres à exclure** | Contient `rules/gitlab/` (GitLab EE propriétaire) et `rules/lgpl-cc/` (`Commons Clause`) ; les dossiers MIT seuls ne couvrent pas les imports nommés `node:*` sans règles propres. |

---

## 3. Analyse approfondie de `Biome 2.6.10` comme candidat SAST JS/TS

### 3.1 La différence capitale entre GritQL et les plugins JavaScript v2.6 (`boa`)

Lors de l'essai précédent (§6.2), seuls des **greffons GritQL** avaient été testés. Or la documentation officielle de Biome (`biomejs.dev/linter/plugins/` et `biomejs.dev/reference/javascript-plugins/`) établit une séparation nette :

| Moteur de plugin dans `Biome 2.6.10` | Capacités vérifiées dans le manuel officiel | Exécution hors ligne / Node.js | Conséquence sur le bruit (`clean/constants.js`) |
|---|---|---|---|
| **GritQL (`.grit`)** *(testé au §6.2)* | Motifs syntaxiques locaux uniquement ; **aucun accès au modèle sémantique ni au chemin du fichier** | Natif Rust | Ne peut pas distinguer `const label = "preview"` d'une variable externe → **`4/4` faux blocages mesurés**. |
| **JavaScript / TypeScript (`.js` / `.ts`)** *(introduit en v2.6, Developer Preview)* | **CST complet + `ctx.model` (`SemanticModel`) + `ctx.filePath` + `ctx.sourceType`** (`binding`, `declarationKind`, `allReads`, `allWrites`, `isImported`, `scope`, `isGlobalReference`) | **Exécuté dans le moteur JS Rust `boa` embarqué dans le binaire `biome` — ZÉRO Node.js requis !** | Permet de remonter à la déclaration de `label` / `table`, vérifier qu'il n'y a aucune réécriture (`allWrites`) et que c'est un littéral, vérifier l'import exact (`node:child_process`, `node:fs/promises`) → **piste concrète pour `5/5` intra-fichier et `0/4` bruit sur constantes**. |

### 3.2 Limites réelles et feuille de route 2026–2027 de Biome

- **Statut *Developer Preview*** (suivi GitHub `#11420`) : l'API peut évoluer entre versions mineures (risque faible et maîtrisable à l'ère de l'IA sur un projet Rust/JS à 26,3k ★) ; Biome ne borne pas la mémoire consommée par un plugin JS mal écrit (d'où la nécessité de mesurer RSS/temps dans le cgroup `2 Gi`).
- **Services Rust pas encore exposés en v2.6** : Biome possède en interne un CFG, un graphe de modules inter-fichiers et un moteur d'inférence de types (`salsa`), mais **ne les expose pas encore aux plugins JS en v2.6**. Un plugin JS v2.6 ne détecte donc pas un flux traversant deux fichiers (`source.js` → `sink.js`).
- **Pas un moteur SAST multi-langages** : la roadmap 2026 (`biomejs.dev/blog/roadmap-2026/`) vise HTML/Vue/Svelte/Astro, SCSS, YAML (règles sécurité GitHub Actions), Markdown et le LSP — aucun moteur taint SAST natif annoncé, et **aucun support hors pile Web** (jamais Go, Rust, Java, Kotlin ni Python).
- **Comparaison directe SAST avec `Oxlint`** : `Oxlint` peut exécuter `eslint-plugin-security` / `eslint-plugin-sonarjs` via `jsPlugins`, **mais uniquement avec Node.js (NAPI)** — pas dans son binaire Rust autonome. Dans un conteneur sans Node.js, `Biome 2.6` est le seul des deux à offrir des plugins sémantiques embarqués.

---

## 4. Panorama 2025–2026 des moteurs SAST open source communautaires (hors OCaml)

Relevé direct sur les dépôts GitHub au `2026-12-04` des projets open source (OSI) modernes en Rust, Go et JVM :

| Projet (GitHub) | Langage / Licence | Adoption (déc. 2026) | Technologie SAST | Couverture parmi nos 6 langages | Forces concrètes | Limites honnêtes pour MCA |
|---|---|---|---|---|---|---|
| **[`Corgea/Sighthound`](https://github.com/Corgea/Sighthound)** | **Rust** · **MIT** | ~290 ★ · 20 forks · 248 commits · `0.1.x` | Tree-sitter + **mode motif ET vrai mode taint (source → sink)**, packs RON embarqués, **SARIF/JSON** | **JS/TS, Go, Python, Java** (+ PHP, C#, Ruby, HTML, SQL). ❌ Pas Kotlin, pas Rust | 100 % Rust, MIT propre, vrai moteur taint déjà intégré, 100 % hors ligne, soutenu par Corgea | Pré-1.0 (`0.1.x`), multi-fichiers encore à durcir, pas encore de binaires précompilés standardisés sur GitHub (build `cargo`/Docker), SQL textuel seul |
| **[`seqra/opentaint`](https://github.com/seqra/opentaint)** | **Kotlin/Java** (moteur **Apache-2.0**) + **Go** (CLI **MIT**) | ~179 ★ · 13 forks · 1 893 commits | **Taint inter-procédural formel** sur bytecode, pensé pour **distillation de règles par IA + rejeu déterministe à zéro jeton**, **SARIF** | **Java, Kotlin** (Spring / Spring Boot). Roadmap : Python, Go, C#, JS/TS | 100 % OSI, philosophie idéale pour une plateforme agentique comme MCA, **comble le trou historique de Kotlin** | Ne couvre pas encore JS/TS, Go, Python ni Rust ; nécessite la JVM pour analyser Java/Kotlin |
| **[`nyx-sec/nyx`](https://github.com/nyx-sec/nyx)** (`nyx-scanner`) | **Rust** · **GPL-3.0+** | ~43 ★ · 5 forks · 656 commits | **Taint inter-fichiers en 2 passes (CFG + SSA)** + option Z3 SMT, index SQLite, **SARIF/JSON** | **JS/TS, Go, Python, Java, Rust** (+ C/C++, PHP, Ruby). ❌ Pas Kotlin | Architecture SAST très ambitieuse en Rust pur, binaires précompilés, sanitizers configurables, 100 % local | Communauté très réduite (43 ★, facteur bus) ; **copyleft fort GPL-3.0+** |
| **[`DeepSourceCorp/globstar`](https://github.com/DeepSourceCorp/globstar)** | **Go** · **MIT** | ~503 ★ · 54 forks · 180 commits | Binaire Go statique sur Tree-sitter (YAML S-expressions ou checkers **Go** avec résolution d'imports/portée) | Multi-langages Tree-sitter | 100 % Go, binaire unique, MIT pur, soutenu par DeepSource | **Pas de moteur de taint prêt à l'emploi** ; catalogue sécurité intégré encore modeste |
| **[`Joern`](https://github.com/joernio/joern)** (`v4.0.690+`) | **Scala / JVM** · **Apache-2.0** | Référence académique / AppSec | **CPG complet + taint inter-procédural** (CPGQL), 100 % hors ligne | **Les 6 langages** : JS/TS, Go, Rust, Java, Kotlin (`kotlin2cpg`), Python | Seul moteur OSI couvrant les 6 langages en taint profond | **Lourd (JDK 21+, plusieurs Go RAM)** ; atelier d'audit expert plutôt que porte CI légère prête à l'emploi |
| **[`ast-grep`](https://github.com/ast-grep/ast-grep)** (`v0.51.3`) | **Rust** · **MIT** | Mature (~10k+ ★) | Matching **AST pur** Tree-sitter (~8,7 Mo `musl`) | 20+ langages | Rapide, statique `musl`, lisible | **Zéro taint, zéro modèle sémantique, zéro inter-fichiers** ; `ast-grep-essentials` archivé le 8 sept. 2026 |
| **[`vyprai/vyql`](https://github.com/vyprai/vyql)** | **Go + CGO** · **Apache-2.0** | ~9 ★ · 1 fork | Graphe de programme + taint, SARIF | Large annoncée | Apache-2.0 | Adoption quasi nulle (9 ★), `glibc`/CGO uniquement (~270 Mo `debian:stable-slim`) |

### Outils SAST définitivement écartés pour MCA
- **`Opengrep 2.1.0`** : OCaml 5 (écarté par arbitrage utilisateur `2026-12-04`) + pas de pack généraliste libre maintenu.
- **`Semgrep CE`** : `SRL v1.0` non redistribuable, Python requis, OCaml, inter-fichiers payant.
- **`Bearer 2.1.3`** : `ELv2` non OSI, `glibc` seul, `2/5` en L0, règles gelées > 12 mois, bug `#2078`.
- **`CodeQL`** : propriétaire/payant sur dépôts privés.
- **`SonarQube 25.1 CE`** : serveur ~2,9 Go RAM, zéro taint SAST en Community, non rejouable IA.
- **`Horusec`** (Go) : inactif/archivé ; **`Rudra`** (Rust) : archivé ; **`Datadog Static Analyzer`** : `glibc` seul + centré rulesets Datadog.

---

## 5. Meilleurs spécialistes SAST open source par langage (6 langages cibles, 2026)

Au-delà des moteurs polyglottes, les spécialistes par langage ont fait un saut majeur en 2025–2026 :

| Langage | Spécialiste SAST OSI n° 1 (2026) | Technologie & niveau réel | Licence & stack | Commentaire lucide |
|---|---|---|---|---|
| **JS / TS** | **`Biome 2.6.10`** (plugins JS `boa`) **vs** **`Corgea/Sighthound`** (taint) | `SemanticModel` intra-fichier vs taint Tree-sitter | MIT / Apache-2.0 · **Rust** | **Cœur de l'arbitrage Q16 (`MCA-411`)** : aucun pack clé en main mature 100 % libre sans Node.js ni OCaml → qualification hors ligne indispensable. |
| **Go** | **`gosec v2.30.0`** (intégré dans `golangci-lint v2`) | **Moteur de taint SSA natif depuis fév. 2026 (v2.23+)** : `G701`–`G710` (SQLi, Cmdi, Path, SSRF, XSS, Log, SMTP, SSTI, Deser, OpenRedirect) + `G120` | **Apache-2.0** · **100 % Go** | **Meilleur SAST OSI des 6 langages** : mature, rapide, vrai taint SSA, hors ligne. |
| **Python** | **`Ruff`** (règles **`Bandit` préfixe `S`**) + **`Pysa` sur `Pyrefly`** (Meta) | `Ruff` : AST mono-fichier (instantané). **`Pysa`** : **taint inter-procédural**, **migré en 2026 d'OCaml (`Pyre`) vers Rust (`Pyrefly`) !** | **MIT** · **100 % Rust** | `Bandit` seul (Apache-2.0) si parité 100 % requise ; `Pysa/Pyrefly` apporte un vrai taint profond sans OCaml, au prix d'une modélisation par framework. |
| **Rust** | **`cargo-geiger`** (`v0.14`) + **`Miri`** + **`dylint`** / **`RAPx`** / **`Kani`** | Cartographie `unsafe`, détection UB à l'exécution des tests, lints sécurité custom, vérification formelle | MIT / Apache-2.0 / MPL-2.0 · **Rust** | Couvre bien la sûreté mémoire ; **angle mort réel** sur les injections applicatives (SQL/commande) en Rust hors `Nyx` (GPL-3.0) ou `Joern` (JVM). |
| **Java** | **`SpotBugs 4.10` + `OWASP Find Security Bugs v1.14`** **ou** **`OpenTaint`** (`seqra/opentaint`) | Taint bytecode (`FSB`) ou taint inter-procédural formel Spring/Java (`OpenTaint`) | **LGPL-3.0** (`FSB`) / **Apache-2.0 + MIT** (`OpenTaint`) | S'exécute dans l'image de build Java sur le bytecode compilé ; `OpenTaint` évite le copyleft LGPL et vise directement les workflows IA. |
| **Kotlin** | **`OpenTaint`** (`seqra/opentaint`) — repli : **`Joern`** (`kotlin2cpg`) | Taint inter-procédural bytecode Kotlin/Spring | **Apache-2.0 + MIT** | **Angle mort connu** : `SpotBugs + FindSecBugs` est déprécié par GitLab pour Kotlin (bruit/manques sur le bytecode généré par `kotlinc`). `OpenTaint` est la piste la plus prometteuse à qualifier en `MCA-160`. |

> **Complément — Détection de secrets (distinct du SAST)** : `Gitleaks` est officiellement gelé (« feature complete », correctifs de sécurité seuls) depuis mai 2026. Son successeur actif en Go pur sous licence MIT est **`Betterleaks`** (`v1.10.1` / `v2.0.0-rc`, créé par Zach Rice avec Aikido Security), utilisant Aho-Corasick + efficacité BPE (98,6 % recall / 57,3 % précision sur CredData contre 70,4 % / 21,1 % pour Gitleaks, ~30× plus rapide, compatible `.gitleaks.toml` en v1).

---

## 6. Archives complètes des essais empiriques déjà réalisés (conservées intégralement)

Les résultats ci-dessous ont été mesurés avant l'exclusion définitive d'`Opengrep` (OCaml) et avant la découverte des plugins JS v2.6 de Biome. Ils sont conservés intégralement comme référence factuelle reproductible.

### 6.1 Essai hors ligne L0 bis — `Opengrep 2.1.0` *(archive historique — moteur écarté le 2026-12-04)*

**Résultat — 5 cas de référence sur 5 détectés, 0 signalement sur les témoins sains analysés.** Le cas XSS entre fichiers est remonté seulement avec `--enable-interfile`.

Banc `MacStudio1`, Apple Silicon, Apple `container` en conteneurs autonomes, commit du corpus et de la démo `723f985`. Le moteur a analysé 32 fichiers JS/TS, dont les cinq corrections, les entrées innocentes, la copie de la démo dans le corpus et les sources JS/TS de `code/demo-app/`. Sondes réseau sur Alpine ARM64 : IP `Network unreachable`, DNS `Connection refused`. Binaires de la [publication officielle v2.1.0](https://github.com/opengrep/opengrep/releases/tag/v2.1.0) (SHA-256 vérifiés ; signatures Cosign non vérifiées suite à l'abandon du moteur).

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

Le sixième constat était `sast/interfile/sink.js:4` (absent sans `--enable-interfile`). Lors d'un premier passage, des alias YAML dans `pattern-sources` ont produit trois erreurs de schéma `InvalidRuleSchemaError` et le code 4 avec résultats partiels — confirmant l'exigence *fail-closed* (lecture stricte du code de sortie et des erreurs JSON).

#### Commande et règles YAML de l'essai Opengrep (archive)

```bash
container run --rm --arch arm64 --network none --no-dns --cpus 1 --memory 2g \
  --volume "$PWD:/bench:ro" alpine:3.19.1 \
  /bench/opengrep-arm64 scan --strict --disable-nosem --jobs 1 \
  --config /bench/rules.yaml --enable-interfile --dataflow-traces --json \
  /bench/corpus /bench/demo-mca
```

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

### 6.2 Essai hors ligne — `Biome 2.6.10` avec greffons GritQL *(sans `SemanticModel`)*

> **Contexte** : cet essai a mesuré **exclusivement des greffons GritQL (`.grit`)**, qui n'ont pas accès au `SemanticModel`. Il **ne mesure pas** encore les plugins JavaScript v2.6 (`boa`) décrits au §3.1.

**Résultat — 1/5 avec le groupe `security` seul, 5/5 avec quatre greffons GritQL, mais `4/4` faux blocages sur `clean/constants.js` (et `4` faux positifs `noSecrets` sur `demo-app`).**

Même banc `MacStudio1`, mêmes 32 fichiers JS/TS au commit `723f985`, Apple `container` hors ligne (`--network none --no-dns --cpus 1 --memory 2g`, `RAYON_NUM_THREADS=1`), binaires musl officiels [Biome 2.6.10](https://github.com/biomejs/biome/releases/tag/@biomejs%2Fbiome@2.6.10) (SHA-256 vérifiés), 36 scans au total.

| Cas | Opengrep §6.1 | Biome `security` seul | Biome `security` + 4 greffons GritQL |
|---|---|---|---|
| Injection SQL, `sql.ts:6` | Détectée | Aucun signalement | Signalée par `sql.grit` |
| Commande système, `command.js:4` | Détectée | Aucun signalement | Signalée par `command.grit` |
| Exécution dynamique, `eval.js:2` | Détectée | Signalée par `noGlobalEval` | Signalée par `noGlobalEval` |
| Traversée de chemin, `path.ts:5` | Détectée | Aucun signalement | Signalée par `path.grit` |
| XSS DOM, `xss.js:2` | Détectée | Aucun signalement | Signalée par `dom-xss.grit` |
| Les cinq témoins corrigés et les entrées innocentes | 0 | 0 | 0 |
| Démo et sa copie dans le corpus | 0 | 4 signalements `noSecrets` (`app.js:29`, `test.js:86`) | Les mêmes 4 signalements |
| Témoin XSS entre fichiers, `sast/interfile/sink.js:4` | Détecté (flux inter-fichiers) | Aucun signalement | Signalé sur l'écriture `innerHTML` |

| Environnement isolé | Groupe complet | Groupe + greffons GritQL | Comparaison ciblée (sans `noSecrets`) | Opengrep §6.1 |
|---|---:|---:|---:|---:|
| Alpine 3.19.1, ARM64 natif | 30 ms / 99,5 Mio | 60 ms / 105,7 Mio | 50 ms / 100,3 Mio | 250 ms / 414 Mio |
| Python 3.12 Bookworm, ARM64 natif | 5 constats | 10 constats | 6 constats | 6 constats |
| Playwright 1.64.0 Noble, ARM64 natif | 5 constats | 10 constats | 6 constats | 6 constats |
| Alpine 3.19.1, AMD64 émulé | 250 ms / 164,3 Mio | 300 ms / 178,8 Mio | 280 ms / 169,3 Mio | 660 ms / 527 Mio |

#### Témoin sain supplémentaire (`clean/constants.js`)

| Opération saine à données fixes | Biome avec greffons GritQL | Opengrep §6.1 |
|---|---|---|
| Insérer du HTML littéral | **Signalée** | 0 |
| Lancer une commande construite avec une constante | **Signalée** | 0 |
| Lire un chemin construit avec une constante | **Signalée** | 0 |
| Construire une requête avec un nom de table constant | **Signalée** | 0 |

#### Protocole et fichiers de l'essai Biome GritQL (reproductibles)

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

### 6.3 Bilan comparatif historique (avant exclusion d'OCaml et découverte des plugins JS v2.6)

L'essai comparatif initial opposait uniquement `Opengrep` (OCaml) à `Biome + 4 greffons GritQL` :

| Ce que MCA attend de la porte qualité | Biome + 4 greffons GritQL | Opengrep + règles MCA (écarté) |
|---|---|---|
| Signaler les cinq failles du corpus | 5 sur 5 | 5 sur 5 |
| Laisser passer les cinq corrections du corpus | 5 sur 5 | 5 sur 5 |
| Laisser passer quatre usages supplémentaires à données fixes | 0 sur 4 (chaque greffon GritQL a signalé un motif) | 4 sur 4 |
| Expliquer le constat XSS entre fichiers | Le greffon signale toute écriture `innerHTML` | Suivi de la donnée depuis l'autre fichier |

Ce constat avait conduit l'essai initial à recommander `Opengrep` (`16.1`), au motif que bloquer `4/4` usages sains à constantes n'était pas acceptable. **Deux faits nouveaux changent désormais la donne** :
1. `Opengrep` (OCaml) est **écarté par décision de l'utilisateur** pour pérennité/maintenabilité ;
2. L'essai Biome n'avait pas testé les **plugins JavaScript v2.6 avec `SemanticModel` (`boa`)**, ni les **nouveaux moteurs taint Rust/MIT** tels que `Corgea/Sighthound`. C'est précisément cette nouvelle qualification qui doit trancher la Question 16 (§7).

---

## 7. Synthèse décisionnelle SAST (Question 16 de `MCA-411`, hors OCaml)

Deux pistes 100 % Rust / MIT méritent désormais la qualification hors ligne (face à l'option C de report hors `MCA-411`) :

| Critère | **Option A : `Biome 2.6.10` + plugins JS `SemanticModel` (`boa`)** | **Option B : `Biome` (bugs) + `Corgea/Sighthound` (Rust, MIT, taint)** | **Option C : Report hors `MCA-411`** |
|---|---|---|---|
| **Stack & licence** | 100 % Rust · MIT/Apache-2.0 · **0 binaire ajouté** | 100 % Rust · MIT · +1 binaire à compiler/embarquer | 0 binaire ajouté |
| **Zéro Node.js & hors ligne** | **Oui** (`boa` embarqué) | **Oui** (règles RON embarquées ; `musl` à vérifier) | Oui |
| **Précision attendue (5 failles + `0` bruit)** | Intra-fichier à prouver (`0/4` sur `clean/constants.js`) ; **inter-fichiers absent en v2.6** | Vrai moteur taint à mesurer sur `node:*`, `clean/constants.js` et inter-fichiers | Angle mort assumé |
| **Portée 6 langages** | JS/TS seul (chaque autre langage utilise son spécialiste : `gosec`, `Ruff`/`Pysa`, `OpenTaint`, `Clippy`/`geiger`) | JS/TS + Go + Python + Java (Kotlin et Rust restent à part) | Reporté à `MCA-160` |

---

## 8. Sources vérifiées (décembre 2026)

- **Biome** : [Plugins](https://biomejs.dev/linter/plugins/), [JavaScript plugin API](https://biomejs.dev/reference/javascript-plugins/), [Biome v2.6 (`boa`, `salsa`)](https://biomejs.dev/blog/biome-v2-6/), [Roadmap 2026](https://biomejs.dev/blog/roadmap-2026/), [`biomejs/biome`](https://github.com/biomejs/biome)
- **Moteurs SAST Rust/Go/JVM** : [`Corgea/Sighthound`](https://github.com/Corgea/Sighthound), [`seqra/opentaint`](https://github.com/seqra/opentaint), [`nyx-sec/nyx`](https://github.com/nyx-sec/nyx), [`DeepSourceCorp/globstar`](https://github.com/DeepSourceCorp/globstar), [`joernio/joern`](https://github.com/joernio/joern), [`ast-grep`](https://github.com/ast-grep/ast-grep), [`vyprai/vyql`](https://github.com/vyprai/vyql)
- **Spécialistes par langage** : [`securego/gosec`](https://github.com/securego/gosec) (taint SSA `G701`–`G710`), [`facebook/pyrefly` / `Pysa`](https://github.com/facebook/pyrefly), [`find-sec-bugs/find-sec-bugs`](https://github.com/find-sec-bugs/find-sec-bugs), [`geiger-rs/cargo-geiger`](https://github.com/geiger-rs/cargo-geiger), [`trailofbits/dylint`](https://github.com/trailofbits/dylint), [`betterleaks/betterleaks`](https://github.com/betterleaks/betterleaks)
- **Référentiels & historiques** : [OWASP Benchmark](https://owasp.org/projects/benchmark), [OWASP Source Code Analysis Tools](https://owasp.org/www-community/Source_Code_Analysis_Tools), [NIST SSDF PW.7](https://pages.nist.gov/nccoe-devsecops/example-implementation-1-2/appendix-c.html#c-3-7-practice-pw-7-review-and-or-analyze-human-readable-code-to-identify-vulnerabilities-and-verify-compliance-with-security-requirements), [SonarSource Security Rules (2025.1)](https://docs.sonarsource.com/sonarqube-server/2025.1/user-guide/rules/security-related-rules), [Opengrep v2.1.0](https://github.com/opengrep/opengrep/releases/tag/v2.1.0), [Semgrep Rules License v1.0](https://semgrep.dev/legal/rules-license/), [GitLab SAST Analyzers](https://docs.gitlab.com/user/application_security/sast/analyzers/), [Bearer v2.1.3](https://github.com/Bearer/bearer/releases/expanded_assets/v2.1.3)
