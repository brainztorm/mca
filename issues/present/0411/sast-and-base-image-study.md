# Étude SAST et distribution Linux de base (MCA-411)

Ce document évalue de manière sourcée et critique l'état de l'art SAST open source (2025–2026), les deux moteurs en lice (`Bearer` et `Opengrep`) face aux alternatives du marché, ainsi que le choix de la distribution Linux de base (`Alpine` vs `Debian slim` vs alternatives minimales `glibc`), afin de préparer une revue indépendante avant l'arbitrage de la Question 16 (`design.md`).

> **Statut** : document d'étude et de conception soumis à revue indépendante (`reviews.md`). **Aucune implémentation, aucune modification de code et aucune décision d'arbitrage** ne sont engagées à ce stade.

---

## 0. Contexte fonctionnel et autopsie factuelle du `NO-GO` L0

### 0.1 Ce que le lot L0 a réellement mesuré

Le lot L0 (exécuté par Codex GPT-6 sur le banc `MacStudio2`, corpus commité au SHA `351d6e056a0d5b54c64efa39782601b2fe6c4774` sur `origin/mca-411-alleger-et-accelerer`, relevés complets dans `.local/state/mca411-l0-notes.txt`) a éprouvé hors ligne (`--network none --no-dns`, cache vide) cinq outils sur 32 fichiers (dont 24 fichiers JS/TS couvrant `demo-app`, CI-5 `NaN`, 5 familles SAST positives + variantes corrigées + entrées saines + 1 cas inter-fichiers) sur 6 environnements (`alpine:3.19.1`, `python:3.12-bookworm`, `playwright:v1.64.0-noble` × `arm64` / `amd64` Rosetta).

| Outil testé | Verdict L0 | Résultat factuel observé |
|---|---|---|
| **Biome 2.6.10** | **GO** | 48–60 ms (`arm64`, 26–35 MiB RSS), 406–444 ms (`amd64` Rosetta). Détecte les deux comparaisons à `NaN`, accepte le correctif avec titre littéral `'NaN'`, 0 faux positif bloquant sur `demo-app`. Binaires `musl` (statique) et `glibc` disponibles. |
| **Trivy 0.77.0 + `trivy-checks` 2.3.1** | **GO technique** | Binaire Go statique (6/6 bases). `trivy config` v0.77.0 rejette `--offline-scan` mais fonctionne 100 % hors ligne avec `--skip-check-update` + bundle local (`policy/content` + `policy/metadata.json`). Détecte `DS-0002` (`USER root`), 0 blocage sur `Dockerfile.clean`. SBOM CycloneDX : 52 composants sans `trivy-db`. |
| **Kubeconform 0.6.7** | **GO** | Binaire Go statique (6/6 bases). Accepte Service v1.37 strict, CRD Argo CD et Gateway API ; rejette le champ inconnu. |
| **SonarQube 25.1 Community (référence `arm64`)** | Référence | **13 224 ms**, **680 MiB RSS** scanner, **5,05 Go** pic cgroup serveur + scanner. **2 constats seulement** (`javascript:S2688` sur les 2 fichiers `NaN`) et **0/5 sur `sast/positive/`**. |
| **Bearer 2.1.3 + `bearer-rules` 0.48.4** | **NO-GO** | Lié dynamiquement à `glibc` (rc 127/133 sur Alpine). Sur Debian/Ubuntu : 2,3 s / 130 MiB RSS (`arm64`), 3,2–3,3 s / 179 MiB RSS (`amd64` Rosetta) ; **2/5 familles SAST** (`command.js`, `eval.js`) ; manque `sql.ts`, `path.ts`, `xss.js` ; rejette `demo-app` sur 3 règles Express/logger. |
| **Opengrep 2.1.0 + `opengrep-rules@f1d2b562`** | **NO-GO** | Binaire OCaml statique (6/6 bases). **3/5 familles SAST** (`eval.js`, `sql.ts`, `xss.js`) ; manque `command.js` et `path.ts` ; rejette `demo-app` sur 3 règles `audit`/`correctness` ; durées/RSS Opengrep non mesurées en L0 §5 ; suivi inter-fichiers non démontré. |

### 0.2 Autopsie racine des échecs SAST (et défauts d'analyse pré-L0)

Deux erreurs de préparation en amont de L0 doivent être nommées explicitement :

1. **L'incompatibilité `glibc` de `Bearer` sur Alpine n'avait pas été vérifiée avant L0**, alors que les images MCA de services et `mca-ci-step` utilisent `alpine:3.19.1` tandis que les workers IA utilisent déjà Debian (`bookworm`) et Ubuntu (`noble`). Un simple contrôle `file`/`ldd` sur l'archive officielle de `Bearer 2.1.3` aurait immédiatement révélé `interpreter /lib/ld-linux-aarch64.so.1` et posé la question de l'image de base dès la conception.
2. **Les deux moteurs ont été exécutés en L0 avec leurs packs bruts complets, sans filtrage ni inspection préalable de la syntaxe attendue par leurs règles** :
   - Sur **`Bearer 2.1.3` + `bearer-rules 0.48.4`** (vérifié dans les YAML amont `Bearer/bearer-rules@v0.48.4`) :
     - *Pourquoi `sql.ts` a été manqué* : `sql_injection.yml` exige l'instanciation du client dans le même fichier (`new Client()`, `new Sequelize()`, `mysql.createConnection()`, `new sqlite3.Database()`) ; il ne reconnaît pas un paramètre typé `db: Client` (`import type { Client } from "pg"`).
     - *Pourquoi `path.ts` a été manqué* : `non_literal_fs_filename.yml` et `path_traversal.yml` filtrent les imports par `\A(?i)fs(\/promises)?\z` et `\Apath\z`, qui ne matchent ni le préfixe ESM Node 20 `node:fs/promises` ni les imports nommés `import { readFile } from "node:fs/promises"`.
     - *Pourquoi `xss.js` a été manqué* : `dangerous_insert_html.yml` ne matche qu'un identifiant simple (`element.innerHTML = x`) et considère un appel de méthode `$<RECEIVER>()` comme une fonction d'assainissement, ignorant `element.innerHTML = new URLSearchParams(...).get("title")`.
     - *Pourquoi `demo-app` a été bloqué* : `Bearer` a été lancé sans `--only-rule` ni `--skip-rule`, activant les règles de durcissement Express et de confidentialité (`javascript_express_helmet_missing`, `javascript_express_reduce_fingerprint`, `javascript_lang_logger_leak`).
   - Sur **`Opengrep 2.1.0` + `opengrep-rules@f1d2b562`** (vérifié dans les YAML amont) :
     - *Pourquoi `command.js` a été manqué* : `detect-child-process.yaml` ne matche pas `import { exec } from "node:child_process"`.
     - *Pourquoi `path.ts` a été manqué* : `path-join-resolve-traversal.yaml` inspecte `path.join`/`path.resolve`, pas un appel direct `readFile(...)`.
     - *Pourquoi `demo-app` a été bloqué* : le pack brut charge des règles `audit` et `correctness` non triées (`express-check-csurf-middleware-usage`, `html-in-template-string`, `useless-assignment`).

> **Enseignement clé** : ce constat ne prouve pas que « rien ne marche » ; il démontre qu'**aucun pack SAST générique livré en vrac ne peut être branché en porte bloquante sans curation des règles et vérification sur la syntaxe cible** (ESM `node:*`, TypeScript typé, zéro faux positif sur les témoins sains). Et surtout, il montre que **le choix du moteur est indissociable de la santé à long terme de son écosystème de règles et de ses licences**.

---

## 1. État de l'art et consensus du marché SAST local/CI (2025–2026)

### 1.1 Ce que recommandent les référentiels reconnus (OWASP, OpenSSF, praticiens DevSecOps)

Les guides de référence (OWASP *Source Code Analysis Tools*, OWASP *DevSecOps Guideline*, OWASP Benchmark Project, OpenSSF *Best Practices* et *Scorecard*) convergent sur quatre principes concrets pour un SAST intégré en CI :

1. **Ne pas confondre couverture marketing (nombre de règles) et précision réelle** : mesurer systématiquement le couple taux de détection / taux de faux positifs sur un corpus représentatif du stack (type OWASP Benchmark) avant de rendre une règle bloquante. Un SAST qui bloque à tort des PR saines est contourné ou désactivé par les développeurs.
2. **Standardiser la sortie sur SARIF 2.1.0 (ou JSON normalisé)** pour découpler la porte CI de l'outil d'analyse et pouvoir faire coexister ou remplacer des moteurs sans casser le contrôleur.
3. **Distinguer trois catégories d'outils aux compromis différents** :
   - **Moteurs SAST multi-langages à règles déclaratives (AST + taint)** : `Semgrep CE`, `Opengrep`, `Bearer CLI`. Rapides (secondes), faciles à intégrer en CI sans serveur, extensibles en YAML.
   - **Moteurs SAST sémantiques profonds à base de données de code** : `CodeQL` (GitHub), `Joern`, `SonarQube Developer/Enterprise`. Très forts sur le flux inter-fichiers, mais lourds (minutes, build complet requis) et/ou propriétaires/payants sur dépôts privés.
   - **Analyseurs spécialisés par langage** : `gosec` (Go), `Bandit` (Python), `SpotBugs` + `FindSecBugs` (Java/JVM), `eslint-plugin-security` / `njsscan` (JS/TS), `cargo-audit`/`clippy` (Rust). Haute précision sur leur langage, mais maintenance multi-outils à mesure que le nombre de langages augmente.
4. **Ne pas s'appuyer sur SonarQube Community Edition pour du SAST applicatif** : l'édition Community (gratuite) retire volontairement l'analyse de taint (injection SQL, XSS, path traversal, command injection sont des fonctionnalités **Developer Edition payante**). Le résultat L0 de SonarQube 25.1 Community (**0/5** sur `sast/positive/` malgré 5,05 Go de RAM) confirme fidèlement la matrice commerciale de SonarSource.

### 1.2 Paysage réel des moteurs SAST locaux / CI en 2026

Toutes les métriques GitHub/GitLab ci-dessous ont été relevées sur les dépôts officiels le **2026-12-03**.

| Outil | Statut de marché (2026) | Force principale | Limite bloquante ou point dur pour MCA |
|---|---|---|---|
| **Semgrep CE** (`semgrep/semgrep`, 18 174 ★, v1.188.0 du 2026-12-02) | Standard historique de facto du SAST rapide en CI | Écosystème de règles le plus connu (`semgrep/semgrep-rules`, 1 317 ★, actif nov. 2026), 30+ langages, documentation abondante | **1) Licence des règles incompatible avec un kit distribuable** : `Semgrep Rules License v1.0` limite à l'usage interne seul (*« This license does not allow you to distribute the rules, or to make them available to others as a service »*). **2) Dépendance Python** dans la CLI (alourdit l'image, complexité hors ligne). **3) Verrouillage Pro** : taint limité à une seule fonction en CE ; inter-fonctions et inter-fichiers payants. |
| **Opengrep** (`opengrep/opengrep`, 3 433 ★, 302 forks, v2.1.0 du 2026-11-25, commits du 2026-12-03) | Fork communautaire de Semgrep CE lancé en janv. 2025 par un consortium AppSec (Aikido, Endor Labs, Orca, Amplify, Kodem…), **adopté en 2026 par Codacy et JetBrains Qodana** | Moteur **LGPL-2.1**, **binaire statique OCaml 5 autonome sans Python** (`arm64` + `amd64`, signé Cosign), 30+ langages, taint inter-fonctions `--taint-intrafile` gratuit (et `--enable-interfile` en développement actif) | **Écosystème de règles fragmenté** : `opengrep/opengrep-rules` (6 ★, LGPL-2.1 + Commons Clause 1.0) a été **archivé le 2025-11-28**. Il faut donc choisir une source de règles libre active (ex. `qodana/opengrep-sast-rules`, `gitlab-org/security-products/sast-rules`, `AikidoSec/opengrep-rules`) et/ou maintenir un complément YAML MCA. Binaire volumineux (~154–158 MiB). |
| **Bearer CLI** (`Bearer/bearer`, 2 805 ★, 158 forks, v2.1.3 du 2026-10-28) | Outil SAST + découverte de flux de données sensibles (PII/RGPD), **racheté par Cycode en avril 2024** | Binaire Go compact (~16–17 MiB compressé), sortie claire, cartographie de 120+ types de données sensibles (PII/RGPD/HIPAA) | **1) Règles publiques figées** : `Bearer/bearer-rules` (41 ★) a **zéro commit de règle depuis le 2025-11-10** (> 12 mois ; seuls 2 commits Dependabot en mars 2026). **2) Moteur en maintenance minimale** (commits récents quasi exclusivement Dependabot/Go). **3) Licence ELv2** (source-available, non OSI, CLA Cycode). **4) `glibc` obligatoire** (incompatible Alpine). **5) 7 langages seulement** en CLI libre ; inter-fichiers réservé à Pro. |
| **CodeQL** (GitHub) | Référence sémantique profonde (taint inter-fichiers/inter-procédural complet) | Meilleure profondeur d'analyse sur gros dépôts multi-fichiers | **Éliminé pour MCA** : CLI sous licence propriétaire GitHub, gratuit uniquement sur dépôts publics open source, **payant (GitHub Advanced Security) sur dépôts privés**, lourd (build + base de données + centaines de Mo/Go). |
| **Spécialistes par langage** (`gosec`, `Bandit`, `SpotBugs/FindSecBugs`, `eslint-plugin-security`, `njsscan`) | Très répandus en complément ou dans les stacks mono-langage | Licences 100 % OSI (Apache-2.0 / MIT / LGPL-3.0), très ciblés | Aucun outil unique pour JS/TS + Go + Python + Java (MCA-160). En JS/TS, `eslint-plugin-security` requiert Node.js + ESLint (et a un historique de maintenance irrégulier), `njsscan` requiert Python (et ses règles sont d'ailleurs réintégrées en LGPL-3.0 dans GitLab/Qodana SAST rules !). |
| **SonarQube Community 25.1** | Très répandu en entreprise comme portail historique qualité/dette | Interface riche, suivi historique | Serveur lourd (2,9 Go RAM au repos, 5,05 Go pic cgroup en scan, PostgreSQL), licence SSALv1 restrictive sur l'usage IA (`SonarJS`), et **0/5 sur le SAST applicatif JS/TS** en Community Edition. |

---

## 2. Évaluation approfondie : `Bearer` vs `Opengrep` (face à `Semgrep CE` et aux spécialistes)

### 2.1 Tableau comparatif détaillé (vérifié au 2026-12-03)

| Critère | **Bearer CLI 2.1.3** | **Opengrep 2.1.0** | **Semgrep CE 1.188.0** *(repère)* |
|---|---|---|---|
| **Langage d'implémentation** | Go (avec CGO/Tree-sitter → lié `glibc`) | OCaml 5 (compilé statiquement, sans Python en v2) | OCaml (`semgrep-core`) + wrapper Python |
| **Langages SAST supportés** | **7 langages** en CLI libre : JS/TS, Ruby, Java, PHP, Go, Python, C# (couverture inégale selon langage) | **30+ langages** : JS/TS, Go, Python, Java, C/C++, C#, Rust, Ruby, PHP, Kotlin, Scala, Terraform, Dockerfile, YAML, Bash… | **30+ langages** (même socle historique) |
| **Compatibilité MCA-160 (JS/TS, Go, Python, Java)** | Couvre les 4 noms sur le papier, mais profondeur et fraîcheur des règles en berne | Couvre nativement les 4 + Terraform/YAML/Dockerfile | Couvre nativement les 4 |
| **Licence du moteur** | **ELv2** (Elastic License 2.0 — *source-available*, non OSI ; interdit de fournir le logiciel en service hébergé/géré tiers ; CLA vers Cycode) | **LGPL-2.1** (libre OSI) | **LGPL-2.1** (libre OSI) |
| **Licence des règles officielles** | `Bearer/bearer-rules` : **ELv2** (non OSI) | `opengrep/opengrep-rules` : **LGPL-2.1 + Commons Clause 1.0** (**archivé 2025-11-28**). Alternatives actives 2026 : **`qodana/opengrep-sast-rules`** (**MIT** + **LGPL-3.0**, hors dossier `jetbrains/` sous Commons Clause), `AikidoSec/opengrep-rules` (**MIT**), règles propres MCA (**MIT/Apache-2.0**) | `semgrep/semgrep-rules` : **Semgrep Rules License v1.0** (**usage interne uniquement ; redistribution strictement interdite**) |
| **Compatibilité juridique avec réparation IA (oMLX) et distribution du kit MCA** | ELv2 n'interdit pas l'usage IA local ni la distribution tant qu'on n'offre pas un SaaS SAST tiers concurrent, mais reste non OSI (source-available) | **100 % libre OSI** avec moteur LGPL-2.1 + règles MIT / LGPL-3.0 (en excluant `Commons Clause` et en conservant les notices LGPL) | **Non compatible** pour un kit MCA redistribuable embarquant `semgrep-rules` |
| **Profondeur d'analyse (taint / flux)** | Mono-fichier uniquement en CLI libre ; inter-fichiers réservé à Bearer Pro (et non annoncé pour JS/TS). Point fort unique : **120+ détecteurs PII/RGPD** | Mono-fichier + **taint intra-fichier inter-fonctions** (`--taint-intrafile`) gratuit + **inter-fichiers expérimental** (`--enable-interfile` en développement actif) | Mono-fonction seulement en CE ; inter-fonctions et inter-fichiers réservés à Semgrep Pro (payant) |
| **Gouvernance & vitalité réelle (2026-12-03)** | Racheté par **Cycode** (avril 2024). `Bearer/bearer` : 2 805 ★, v2.1.3 (2026-10-28), commits récents quasi exclusivement Dependabot/Go. **`Bearer/bearer-rules` : 41 ★, 0 commit de règle depuis 2025-11-10 (> 12 mois)**. Signal clair de mode maintenance minimal sur l'édition gratuite. | Consortium AppSec (Aikido, Endor Labs, Orca, Amplify, Kodem…), équipe cœur de ~3 mainteneurs sponsorisés principalement par Aikido. `opengrep/opengrep` : 3 433 ★, 959 PRs, v2.1.0 (2026-11-25), commits actifs **le 2026-12-03**. Adopté en 2026 par **Codacy** et **JetBrains Qodana** (qui maintient `qodana/opengrep-sast-rules`, commits en nov. 2026). Risque principal : dépendance financière à Aikido + fragmentation des règles. | Éditeur commercial (Semgrep, Inc.), très actif (v1.188.0 du 2026-12-02), mais stratégie de monétisation agressive (retrait de fonctions vers Pro et durcissement de licence fin 2024 à l'origine du fork Opengrep). |
| **Dépendances système (ABI / runtime)** | Dynamiquement lié **`glibc`** (`ld-linux-aarch64.so.1` / `ld-linux-x86-64.so.2`). **Échoue sur Alpine (`musl`)** (rc 127/133). Fonctionne sur Debian/Ubuntu. | **100 % statique**, zéro dépendance `glibc`, zéro Python. Fonctionne sur **Alpine, Debian et Ubuntu** (`arm64` + `amd64`). | Requiert **Python 3** + `glibc` (wheels manylinux). |
| **Taille exacte des binaires Linux (GitHub Releases)** | `arm64`: **15,95 MiB** `.tar.gz` · `amd64`: **17,21 MiB** `.tar.gz` (très compact) | `arm64`: **158,23 MiB** brut · `amd64`: **154,20 MiB** brut (~50–60 MiB compressé en couche OCI gzip/zstd) | Wheel + runtime Python + dépendances : **~150–250+ MiB** en image |
| **Signatures & provenance** | Empreintes SHA-256 publiées | Empreintes SHA-256 + **certificats/signatures Cosign** (`.cert`) publiés | PyPI / GitHub Releases |
| **Performance mesurée en L0 (24 fichiers JS/TS)** | `arm64` Debian/Ubuntu : **2,30–2,35 s**, **130–132 MiB RSS** · `amd64` Rosetta : **3,23–3,32 s**, **179–180 MiB RSS** | **Non mesurée en L0 §5** (angle mort du relevé L0 à mesurer impérativement en L0 bis avant tout choix définitif ; ordre de grandeur attendu : ~0,5–2 s en natif, mémoire à mesurer) | Non testé en L0 |
| **Résultats bruts L0 sur le corpus** | **2/5** (`command.js`, `eval.js`) ; manque `sql.ts`, `path.ts`, `xss.js` ; **bloque `demo-app`** sans filtrage | **3/5** (`eval.js`, `sql.ts`, `xss.js`) avec pack archivé ; manque `command.js`, `path.ts` ; **bloque `demo-app`** sans filtrage | Non testé en L0 |
| **Personnalisation et maintenabilité des règles** | Syntaxe YAML propriétaire Bearer (moins documentée, petite communauté, 41 ★ sur `bearer-rules`). Corriger `sql.ts`, `path.ts` et `xss.js` oblige à maintenir des surcharges Bearer locales sur un écosystème gelé. | Syntaxe YAML **Semgrep-compatible** (standard de facto le plus documenté et maîtrisé par la communauté et les LLM). Permet de combiner un pack libre curaté (`qodana/opengrep-sast-rules` MIT/LGPL-3.0) + quelques règles MCA testées avec `opengrep --test`. | Syntaxe YAML Semgrep (identique à Opengrep) |

### 2.2 Analyse honnête du point faible de chaque candidat

#### Le vrai problème de `Bearer` n'est pas seulement Alpine
Même si l'on bascule l'image `mca-quality-tools` sur `debian:bookworm-slim` (ce qui règle immédiatement le crash `glibc` pour +24 Mo compressés), **trois faiblesses structurelles demeurent sur `Bearer`** :
1. **Un catalogue public de règles à l'arrêt** : `Bearer/bearer-rules` n'a reçu aucune nouvelle règle ni correction de règle depuis le **10 novembre 2025** (plus de 12 mois). C'est précisément ce qui explique qu'en fin 2026 ses règles JS/TS ne reconnaissent ni les imports ESM `node:fs/promises` (Node 18/20+ standard), ni les paramètres TypeScript typés `db: Client`, ni `URLSearchParams.get()` vers `innerHTML`.
2. **Une gouvernance commerciale fermée** : racheté par Cycode en 2024, l'effort produit porte sur la plateforme commerciale Cycode/Bearer Pro. La CLI libre sous ELv2 reçoit des mises à jour de dépendances Go, pas une évolution active des moteurs/règles SAST.
3. **Un coût de maintenance propriétaire** : si MCA choisit `Bearer` malgré tout, MCA devra écrire et maintenir des règles personnalisées dans le format YAML spécifique de Bearer (très faible communauté externe) pour compenser un amont figé, tout en restant limité à 7 langages et sans analyse inter-fonctions/inter-fichiers.

#### Le vrai problème d'`Opengrep` n'est pas le moteur, ce sont les règles et le poids binaire
Le moteur `Opengrep 2.1.0` coche presque toutes les cases techniques et juridiques (LGPL-2.1, binaire statique sans Python, `arm64`/`amd64`, actif au quotidien, soutenu et adopté en 2026 par Codacy et JetBrains Qodana, syntaxe Semgrep standard). Mais **trois points de vigilance réels doivent être regardés en face** :
1. **L'empaquetage et la curation des règles sont à la charge de l'intégrateur** : `opengrep/opengrep-rules` est archivé (et pollué par la Commons Clause). Il n'existe pas encore un « `opengrep-rules` officiel unique » clé en main. En 2026, la meilleure source libre OSI vérifiée est **`qodana/opengrep-sast-rules`** (fork maintenu par JetBrains des règles GitLab SAST, nettoyé de toute Commons Clause et GitLab EE) :
   - répertoires racine (`c/`, `csharp/`, `go/`, `javascript/`, `python/`, `scala/`) sous **MIT** ;
   - `rules/lgpl/javascript/` (`crypto`, `database`, `eval`, `exec`, `headers`, `jwt`, `ssrf`, `traversal`, `xml`, `xss`, issu de `njsscan`) sous **LGPL-3.0** ;
   - **piège à éviter absolument** : le sous-dossier `jetbrains/` dans ce même dépôt est sous **LGPL-3.0 + Commons Clause** — il doit être **explicitement exclu** lors de l'extraction.
   - Par ailleurs, `qodana/opengrep-sast-rules` est jeune (créé avril 2026, 1 ★ publique, utilisé en interne par Qodana) : il faut donc aussi évaluer le lien avec son amont **`gitlab-org/security-products/sast-rules`** (actif le 2026-12-02) et prévoir un petit complément YAML MCA testé (`opengrep --test`) pour les motifs modernes Node 20/TS (`node:child_process`, `node:fs/promises`, etc.).
2. **Taille du binaire** : **158 MiB** (`arm64`) / **154 MiB** (`amd64`) non compressés (environ 10× plus gros que `Bearer` compressé, même si cela reste modeste face aux **1 115 MiB** d'images retirés avec SonarQube + PostgreSQL + `sonar-scanner-cli`).
3. **Performances non encore mesurées en L0** : le rapport L0 a mesuré la durée et le pic RSS de `Biome` et `Bearer`, mais **pas ceux d'`Opengrep`** (ni l'impact de `--taint-intrafile` ou `--enable-interfile`, ni le score exact de `qodana/opengrep-sast-rules` sur le corpus de 32 fichiers). Aucune décision définitive ne devrait valider `Opengrep` sans ces mesures.

---

## 3. PS — Comparatif sérieux des distributions Linux de base (`Alpine` vs `Debian slim` vs alternatives)

### 3.1 État réel des images dans MCA aujourd'hui (mesuré dans le dépôt et `.local/offline-images/`)

Contrairement à l'impression qu'MCA serait « tout Alpine », le dépôt utilise déjà **trois familles Linux différentes** selon le rôle du conteneur :

| Image MCA / amont | `FROM` exact dans le dépôt | Archive `.tar` locale | Bibliothèque C | Rôle |
|---|---|---|---|---|
| `local/mca-controller` | `alpine:3.19.1` | 20 Mo (base 3,2 Mo) | `musl` | Binaire Go statique pur |
| `local/mca-restore` | `alpine:3.19.1` | 6,8 Mo (base 3,2 Mo) | `musl` | Binaire Go statique pur |
| `local/mca-sonar-gate` *(à retirer)* | `alpine:3.19.1` | 5,9 Mo (base 3,2 Mo) | `musl` | Binaire Go statique pur |
| `local/mca-ci-tools` (`mca-ci-step`) | `alpine:3.19.1` (+ `git`, `helm`, `ca-certificates`) | 26 Mo (base 3,2 Mo) | `musl` | Enveloppe CI Go + `git`/`helm` |
| `local/sonar-scanner-cli` *(à retirer)* | **`debian:bookworm-slim`** | 125 Mo (**base 27 Mo**) | **`glibc`** | Ancien scanner qualité |
| `code/demo-app` | **`node:20.12.2-bookworm-slim`** | 68 Mo | **`glibc`** | Application de démonstration |
| `local/mca-worker-repair` | **`python:3.12-bookworm`** | 585 Mo (base 354 Mo) | **`glibc`** | Worker IA de réparation |
| `local/mca-worker-ui` | **`mcr.microsoft.com/playwright:v1.64.0-noble`** | 1,4 Go (base 915 Mo) | **`glibc`** | Worker IA + navigateurs UI |
| `local/mca-renovate` | `ghcr.io/renovatebot/renovate:44.264.1` | 417 Mo (base 415 Mo) | **`glibc`** (Ubuntu) | Mises à jour Renovate + OSV |

**Constat chiffré majeur** :
- `docker.io_library_debian_bookworm-slim.tar` (**27 Mo**) est **déjà dans `.local/offline-images/`** et servait déjà de base à l'ancien scanner qualité (`Dockerfile.sonar-scanner`).
- Les deux workers IA qui doivent **rejouer exactement les mêmes analyseurs** (`mca-worker-repair` et `mca-worker-ui`) sont **déjà en `glibc`** (Debian `bookworm` et Ubuntu `noble`).
- Le retrait de SonarQube supprime **~1 115 Mo** d'archives locales (`sonarqube` 879 Mo + `sonar-scanner-cli` 125 Mo + `postgresql` 105 Mo + `mca-sonar-gate` 5,9 Mo). Le surcoût d'une base `debian:*-slim` par rapport à `alpine` est de **~24 Mo compressés** (~2 % du gain réalisé).

### 3.2 Comparatif technique : `Alpine` (`musl`) vs `Debian slim` (`glibc`) vs alternatives minimales `glibc`

| Critère | **`alpine` (`musl`)** *(ex. 3.21–3.24 ; noter que `3.19` actuelle est datée)* | **`debian:bookworm-slim` / `debian:trixie-slim` (`glibc`)** | **Distroless (`gcr.io/distroless/base-debian12`) / Chainguard Wolfi / DHI** |
|---|---|---|---|
| **Taille base (compressée / décompressée)** | **~3,2–4 Mo** / ~8 Mo | **~27–29 Mo** / ~75–80 Mo | **~20 Mo** (Distroless base) / ~10–15 Mo (Wolfi/DHI) |
| **Compatibilité binaires Linux standards** | **Restrictive** : exige des binaires **statiques** ou compilés explicitement contre `musl`. Tout binaire tiers standard lié à `glibc` (Go avec CGO/Tree-sitter comme `Bearer`, `Biome-glibc`, addons natifs Node/Python, outils Java/Rust précompilés) échoue immédiatement (`ENOENT` sur le loader ELF). | **Universelle** : exécute sans friction **100 %** des binaires Linux standards (`glibc` et statiques), parité ABI totale avec `mca-worker-repair` (`bookworm`) et `mca-worker-ui` (`noble`). | Compatible `glibc`, mais **aucun shell ni gestionnaire de paquets** (`apt`/`apk`) : il faut copier manuellement `git`, certificats ou outils annexes via multi-stage. |
| **Performances (allocateur, threads, DNS)** | `musl` `mallocng` peut être **3 à 10× plus lent** sur des charges multithread riches en allocations mémoire (sauf binaire compilé avec `jemalloc`/`mimalloc`) ; pile thread par défaut plus petite (128 KiB vs 8 MiB) ; subtilités DNS `ndots`/IPv6 en Kubernetes. | Allocateur `glibc` mature et rapide en multithread ; pile thread 8 MiB ; résolution DNS standard. En L0, `Biome` sur `bookworm`/`noble` a tourné en **48 ms** vs **60 ms** sur `alpine` (`arm64`). | Identique à `glibc` (Debian/Wolfi). |
| **Surface d'attaque & CVE OS** | **Très faible** (~16–20 paquets de base, typiquement < 5 CVE connues). | **Modérée** (~125 paquets de base, 40–90+ CVE cataloguées dont beaucoup `low`/`no-dsa`, suivi Debian Security Tracker très réactif). | **Minimale** (pas de shell, pas d'outil système superflu, quasi zéro CVE). |
| **Maintenance & cycle de vie (au 2026-12-03)** | Branches supportées 2 ans. **`alpine:3.19.1` actuellement utilisée dans MCA approche ou dépasse la fin de support** ; montée de version souhaitable à terme. | **Debian 12 (`bookworm`)** : passé en **LTS en juillet 2026** (support sécurité jusqu'en juin 2028) — déjà présent dans MCA. **Debian 13 (`trixie`)** : stable courante (support standard jusqu'en août 2028, LTS jusqu'en 2030). | Distroless suit Debian ; Wolfi/DHI exigent un épinglage sur registres tiers (attention aux conditions d'accès sur les tags versionnés gratuits Chainguard). |
| **Cohérence d'exploitation MCA** | Excellente pour les conteneurs **purs Go statiques** (`mca-controller`, `mca-restore`, `mca-ci-step`). | Excellente pour les **images d'outillage CI et de runtimes** (`mca-quality-tools`, `mca-worker-repair`, `demo-app`). | Intéressant pour durcissement production (hors besoin immédiat PoC, règle n° 4), moins pratique pour le débogage CI. |

### 3.3 Principe d'architecture proposé pour les distributions Linux

Chercher à mettre **la même distribution partout** sans distinguer le rôle des images est un faux objectif :
- Les **services Go statiques** (`mca-controller`, `mca-restore`, `mca-ci-step`) n'ont besoin ni de `glibc` ni de runtimes tiers : `alpine` (épinglé par digest) y est parfaitement adapté et minimal.
- Les **workers et l'image d'outillage qualité (`mca-quality-tools`)** hébergent des binaires tiers et doivent exécuter **exactement les mêmes binaires** en CI et en rejeu IA dans `mca-worker-repair` (`bookworm`) et `mca-worker-ui` (`noble`).
  - Utiliser **`debian:bookworm-slim` (ou `debian:trixie-slim`)** pour `mca-quality-tools` coûte **+24 Mo compressés** (base `bookworm-slim` déjà présente dans `.local/offline-images/`), supprime définitivement le risque de panne `glibc` lors de l'ajout futur d'outils multi-langages (MCA-160), et permet d'utiliser **le même binaire unique** en CI et dans les deux workers (y compris `Biome-glibc` qui a même été 20 % plus rapide que `Biome-musl` en L0 `arm64` : 48 ms vs 60 ms).
  - Rester sur **`alpine`** pour `mca-quality-tools` n'est défendable **que** si **100 %** des outils retenus sont statiques (`Biome-musl` + `Opengrep` + `Trivy` + `Kubeconform`), ce qui économise ~24 Mo compressés mais oblige soit à embarquer deux variantes de `Biome` (`musl` en CI, `glibc` dans les workers), soit à utiliser `Biome-musl` partout (légèrement plus lent mais statique) et ferme la porte aux futurs analyseurs liés `glibc`.

```mermaid
flowchart TD
    Q1{"Rôle du conteneur MCA"}
    Q1 -->|"Service Go statique pur\n(mca-controller, mca-restore, mca-ci-step)"| A1["Alpine (musl, ~3-4 Mo)\nou Distroless à terme"]
    Q1 -->|"Workers IA existants\n(repair / ui)"| W1["Déjà glibc\n(Debian bookworm / Ubuntu noble)"]
    Q1 -->|"Outillage qualité CI\n(mca-quality-tools)"| Q2{"Moteur SAST retenu ?"}
    Q2 -->|"Opengrep (statique) +\nBiome + Trivy + Kubeconform"| D1["Choix ouvert :\n• debian:bookworm-slim / trixie-slim (+24 Mo, parité ABI totale avec workers & futurs outils MCA-160)\n• ou alpine (tout statique, -24 Mo, 0 glibc)"]
    Q2 -->|"Bearer (glibc) +\nBiome + Trivy + Kubeconform"| D2["debian:bookworm-slim / trixie-slim\nobligatoire (+24 Mo, déjà en cache)"]
    Q2 -->|"Aucun moteur SAST dédié\n(Biome + Trivy + Kubeconform)"| D3["alpine (tout statique)\nou debian:bookworm-slim"]
```

---

## 4. Options candidates préparées pour la revue indépendante (avant arbitrage Q16)

Afin que la revue indépendante puisse évaluer l'ensemble des options réalistes sans biais prématuré, cinq options SAST et deux options d'image de base sont formalisées ci-dessous. **Aucune n'est tranchée avant le retour de la revue dans `reviews.md` et l'arbitrage explicite de l'utilisateur.**

### 4.1 Options SAST

| Option | Stack SAST | Licences (moteur + règles) | Forces | Risques / coûts | Prérequis avant GO |
|---|---|---|---|---|---|
| **Option A** | **`Opengrep 2.1.0`** + sous-ensemble trié de **`qodana/opengrep-sast-rules`** (dossiers `javascript/` MIT + `rules/lgpl/javascript/` LGPL-3.0, **hors `jetbrains/`**) + court complément YAML MCA (imports `node:*` / TS typé) | **100 % libre OSI** (`LGPL-2.1` + `MIT` + `LGPL-3.0`, avec notices LGPL conservées) | Moteur actif et soutenu (Codacy/Qodana), 30+ langages (prêt MCA-160), binaire statique 6/6, règles maintenues par JetBrains/GitLab sans Commons Clause, syntaxe YAML standard testable (`opengrep --test`), taint intra-fichier gratuit | Binaire ~154–158 MiB brut ; curation initiale + respect des obligations de notices LGPL-3.0 ; dépôt Qodana récent (avr. 2026) dont il faut épingler le commit et vérifier la couverture réelle | **L0 bis obligatoire** : mesurer durée + RSS `arm64`/`amd64`, vérifier 5/5 familles + 0 FP sur `demo-app` + comportement inter-fichiers |
| **Option B** | **`Opengrep 2.1.0`** + **jeu court de règles YAML 100 % propres à MCA** (~10–20 règles ciblées sur les 5 familles critiques + motifs OWASP courants, sans pack tiers) | **100 % libre OSI** (`LGPL-2.1` + règles MCA) | Zéro dépendance à un dépôt de règles tiers, zéro bruit, périmètre parfaitement maîtrisé pour la preuve de concept, prêt à étendre plus tard | Couverture SAST limitée aux seuls motifs écrits par MCA (ne bénéficie pas de la base de règles communautaire hors des 5 familles) ; binaire ~154–158 MiB pour une dizaine de règles | **L0 bis obligatoire** : écrire/tester les règles, mesurer durée + RSS + 5/5 + 0 FP sur `demo-app` |
| **Option C** | **Conserver `Bearer 2.1.3`** en passant `mca-quality-tools` sur **`debian:bookworm-slim` (ou `trixie-slim`)** + `--only-rule` / `--skip-rule` (pour débloquer `demo-app`) + règles Bearer YAML surchargées pour `sql.ts`, `path.ts`, `xss.js` | **Source-available ELv2** (non OSI, CLA Cycode) | Binaire très compact (~16–17 MiB), 2,3 s / 130 MiB RSS déjà mesurés sur `arm64`, détection PII/RGPD native (120+ types) | **`Bearer/bearer-rules` gelé depuis > 12 mois** ; moteur en maintenance minimale sous Cycode ; MCA doit patcher des règles dans un format propriétaire peu répandu ; 7 langages max ; pas de taint inter-fichiers en CLI libre | **L0 bis obligatoire** : écrire les surcharges Bearer YAML, vérifier 5/5 + 0 FP sur `demo-app` sur Debian `arm64`/`amd64` |
| **Option D** | **Spécialistes par langage** (`eslint-plugin-security` ou `njsscan` pour JS/TS, puis `gosec` Go, `Bandit` Python, `SpotBugs` Java en MCA-160) — *`Semgrep CE` écarté à cause de la licence non redistribuable de `semgrep-rules` et de la dépendance Python* | **100 % libre OSI** | Spécialistes éprouvés sur Go (`gosec`), Python (`Bandit`), Java (`SpotBugs`) | En JS/TS, impose Node.js/ESLint ou Python dans `mca-quality-tools`, entretien de règles JS/TS vieillissant, architecture fragmentée (un parseur et un contrat par langage) | Qualification complète L0 bis sur les 32 fichiers |
| **Option E** | **Avancer sans moteur SAST applicatif dédié dans MCA-411** (`Biome 2.6.10` + `Trivy 0.77.0 config`/SBOM + `Kubeconform 0.6.7`), et documenter l'angle mort SAST dans `docs/architecture/security.md` (report éventuel à un ticket ultérieur) | **100 % libre OSI** (`MIT` + `Apache-2.0`) | **GO immédiat sans L0 bis**, ~50 ms en analyse JS/TS, image ultra-légère, couverture SAST réelle **égale à celle mesurée sur SonarQube Community 25.1** (0/5) + gains `Dockerfile`/K8s/SBOM | Ne détecte pas les injections SQL/commande/traversée de chemin dans le code applicatif ; réduit la portée de la démonstration `11.1` (escalade `security-first`) aux règles `security` de `Biome` et à `trivy config` | Aucun L0 bis requis (L0 déjà vert sur les 3 outils) |

### 4.2 Options d'image de base pour `mca-quality-tools`

- **Base 1 — `debian:bookworm-slim` (ou `debian:trixie-slim`)** : +24 Mo compressés par rapport à Alpine (`bookworm-slim` 27 Mo déjà présente dans `.local/offline-images/`), parité `glibc` totale avec `mca-worker-repair` (`bookworm`) et `mca-worker-ui` (`noble`), compatible avec tous les outils futurs (dont `Bearer` si Option C, ou tout binaire `glibc` en MCA-160), `Biome-glibc` 20 % plus rapide sur `arm64`. Si retenue, trancher entre `bookworm-slim` (déjà en cache, LTS jusqu'à juin 2028) et `trixie-slim` (Debian 13 stable courant, support standard jusqu'à août 2028 / LTS 2030).
- **Base 2 — `alpine` (version maintenue, épinglée par digest)** : -24 Mo compressés, surface CVE minimale, possible **uniquement** avec des binaires 100 % statiques (`Biome-musl` + `Opengrep` + `Trivy` + `Kubeconform` — exclut Option C `Bearer`).

### 4.3 Points précis soumis à l'examen critique de la revue indépendante

La revue indépendante (à consigner exclusivement dans `reviews.md` conformément à `PROJECT_RULES.md` §4.3) est invitée à vérifier et challenger les 7 points suivants :

1. **Vérification factuelle des sources externes** : confirmer ou corriger l'état réel de `Bearer/bearer`, `Bearer/bearer-rules`, `opengrep/opengrep`, `qodana/opengrep-sast-rules`, `gitlab-org/security-products/sast-rules`, `semgrep/semgrep-rules` et des alternatives SAST open source fin 2026 (un candidat sérieux a-t-il été oublié ?).
2. **Diagnostic L0 et validité du corpus de 32 fichiers** : les 5 cas positifs SAST de `code/internal/cistep/testdata/quality-corpus/` (dont `import type { Client }`, `node:fs/promises`, `node:child_process`, `URLSearchParams`) sont-ils représentatifs et équitables, ou biaisent-ils injustement `Bearer` / `Opengrep` ?
3. **Évaluation juridique des licences** : vérifier la compatibilité réelle de chaque combinaison (ELv2 pour `Bearer`, LGPL-2.1 + MIT/LGPL-3.0 pour `Opengrep` + `qodana/opengrep-sast-rules` hors `jetbrains/`, exclusion de la `Commons Clause` et de `Semgrep Rules License v1.0`) avec le modèle MCA (dépôt public/kit hors ligne + rejeu par IA locale oMLX).
4. **Faisabilité réelle de l'Option A (`qodana/opengrep-sast-rules`) vs Option B (règles MCA) vs Option C (`Bearer` sur Debian) vs Option E (sans SAST dans MCA-411)** : quelle option offre le meilleur rapport sécurité réelle / maintenabilité / simplicité pour une preuve de concept (Règle n° 4) tout en préparant proprement l'extension multi-langages (MCA-160) ?
5. **Binaire `Opengrep` (~154–158 MiB) et performances non mesurées en L0** : le poids du binaire OCaml et l'absence actuelle de mesure temps/RAM d'`Opengrep` (y compris sur `amd64` Rosetta et sur un petit serveur `miniserver`) constituent-ils un risque ou un blocage ? Quels critères exacts imposer au L0 bis ?
6. **Distribution Linux de base (`debian:bookworm-slim` vs `debian:trixie-slim` vs `alpine`)** : confirmer ou contester la séparation par rôle (services Go statiques sur Alpine vs `mca-quality-tools` sur Debian slim), vérifier l'impact sur les CVE OS (`trivy image` prévu en MCA-413), le cache hors ligne et la parité avec les workers `bookworm`/`noble`.
7. **Recommandation argumentée pour l'arbitrage Q16** : formuler un verdict clair et les conditions minimales d'un éventuel L0 bis avant de soumettre l'arbitrage final à l'utilisateur.
