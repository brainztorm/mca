# Étude SAST et distribution Linux de base (MCA-411)

Ce document évalue de manière sourcée et critique l'état de l'art SAST open source (2025–2026), les moteurs en lice (`Opengrep`, `Bearer`, `Biome`, `Semgrep CE` et spécialistes) ainsi que le choix de la distribution Linux de base (`Alpine` vs `Debian slim` vs alternatives minimales `glibc`).

> **Statut (révisé après double revue indépendante du 2026-12-03)** : ce document intègre les corrections factuelles, juridiques et méthodologiques des deux revues consignées dans `reviews.md` (Claude Opus 5.5 et Codex GPT-6) afin de fonder les arbitrages ouverts dans `design.md` (Questions 16, 17 et 18). **Aucune implémentation, aucune modification de code et aucune décision d'arbitrage** ne sont engagées à ce stade.

---

## 0. Contexte fonctionnel et autopsie factuelle du `NO-GO` L0

### 0.1 Ce que le lot L0 a réellement mesuré

Le lot L0 (exécuté par Codex GPT-6 sur le banc `MacStudio2`, corpus commité au SHA `351d6e056a0d5b54c64efa39782601b2fe6c4774` sur `origin/mca-411-alleger-et-accelerer`, relevés complets dans `.local/state/mca411-l0-notes.txt`) a éprouvé hors ligne (`--network none --no-dns`, cache vide) cinq outils sur 32 fichiers (dont 24 fichiers JS/TS couvrant `demo-app`, CI-5 `NaN`, 5 familles SAST positives + variantes corrigées + entrées saines + 1 cas exploratoire inter-fichiers) sur 6 environnements (`alpine:3.19.1`, `python:3.12-bookworm`, `playwright:v1.64.0-noble` × `arm64` / `amd64` Rosetta).

| Outil testé | Verdict L0 | Résultat factuel observé et limites du relevé |
|---|---|---|
| **Biome 2.6.10** | **GO** | 48–60 ms (`arm64`, 26–35 MiB RSS), 406–444 ms (`amd64` Rosetta) — une seule exécution par combinaison. Détecte les deux comparaisons à `NaN`, accepte le correctif avec titre littéral `'NaN'`, 0 faux positif bloquant sur `demo-app`. Binaires `musl` (statique, fonctionnel 6/6) et `glibc` disponibles. Seul le groupe `correctness` a été testé (les règles `security` et greffons GritQL n'ont pas été mesurés). |
| **Trivy 0.77.0 + `trivy-checks` 2.3.1** | **GO technique** | Binaire Go statique (6/6 bases). `trivy config` v0.77.0 rejette `--offline-scan` mais fonctionne 100 % hors ligne avec `--skip-check-update` + bundle local (`policy/content` + `policy/metadata.json`). Détecte `DS-0002` (`USER root`) dans le JSON avec code de sortie `0` (le blocage CI sur la liste approuvée reste à prouver en L6), 0 blocage sur `Dockerfile.clean`. SBOM CycloneDX : 52 composants sans `trivy-db`. |
| **Kubeconform 0.6.7** | **GO** | Binaire Go statique (6/6 bases). Accepte Service v1.37 strict, CRD Argo CD et Gateway API ; rejette le champ inconnu. |
| **SonarQube 25.1 Community (référence `arm64`)** | Référence | Observation unique : **13 224 ms**, **680 MiB RSS** scanner, **5,05 Go** pic cgroup serveur + scanner. Sur les *Issues* interrogées dans la configuration testée : **2 constats** (`javascript:S2688` sur les 2 fichiers `NaN`) et **0/5 sur `sast/positive/`**. **Nuance importante** : les *Security Hotspots* (qui forment une liste séparée demandant revue manuelle) n'ont pas été interrogés dans L0 ; il faut donc distinguer la parité avec la porte MCA actuelle (bugs `NaN`) de la couverture SAST supplémentaire demandée par `11.1`. |
| **Bearer 2.1.3 + `bearer-rules` 0.48.4** | **NO-GO** | Lié dynamiquement à `glibc` (rc 127/133 sur Alpine). Sur Debian/Ubuntu : 2,3 s / 130 MiB RSS (`arm64`), 3,2–3,3 s / 179 MiB RSS (`amd64` Rosetta) ; **2/5 familles SAST** (`command.js`, `eval.js`) ; manque `sql.ts`, `path.ts`, `xss.js` ; signale `demo-app` sur 3 règles Express/logger. |
| **Opengrep 2.1.0 + `opengrep-rules@f1d2b562`** | **NO-GO** *(du pack archivé)* | Binaire OCaml statique `musl` (6/6 bases). Avec l'instantané archivé de déc. 2024 : **3/5 familles SAST** (`eval.js`, `sql.ts`, `xss.js`) ; manque `command.js` et `path.ts` ; signale `demo-app` sur 3 règles `audit`/`correctness`. **Limites du relevé L0** : lancé une seule fois sur tout le corpus (code de sortie global recopié par ligne), durées/RSS non mesurés en L0 §5, et suivi inter-fichiers non prouvé (aucune règle testée ne portait `options.taint_interfile: true`). |

### 0.2 Autopsie racine des échecs SAST et limites du corpus L0

Les revues confirment que le `NO-GO` de L0 vaut pour les deux packs bruts essayés sur ce corpus, avec trois enseignements majeurs :

1. **Incompatibilité `glibc` de `Bearer` sur Alpine** : non vérifiée avant L0 (`ld-linux-aarch64.so.1`).
2. **Causes exactes des échecs des deux packs bruts** :
   - **`Bearer 2.1.3` + `bearer-rules 0.48.4`** :
     - `sql.ts` : `sql_injection.yml` exige l'instanciation du client dans le même fichier (`new Client()`, etc.) et ignore un paramètre typé `db: Client` ;
     - `path.ts` : `non_literal_fs_filename.yml` filtre l'import par `\A(?i)fs(\/promises)?\z` et attend `$<FS>.$<METHOD>`, manquant à la fois le préfixe `node:` et l'import nommé ;
     - `xss.js` : `dangerous_insert_html.yml` n'accepte qu'un identifiant simple (`$<UNSANITIZED_INPUT:identifier>`) et traite `$<RECEIVER>()` comme assainisseur ;
     - `demo-app` : lancement sans filtrage, mélangeant vrais positifs de durcissement non critiques (`javascript_express_helmet_missing`) et faux positifs (`javascript_lang_logger_leak`).
   - **`Opengrep 2.1.0` + `opengrep-rules@f1d2b562`** (instantané de recherche gelé en décembre 2024, créé et archivé le 2025-11-28) :
     - `command.js` (`detect-child-process.yaml`) et `path.ts` (`javascript/lang/security/audit/detect-non-literal-fs-filename.yaml`) ont été manqués pour **deux causes conjointes** : le préfixe `node:` **et** l'import nommé (`import { exec } from "node:child_process"`, `import { readFile } from "node:fs/promises"`), alors que les règles attendent `require(...)`, `import * as $M` ou `import $M from ...` suivi de `$M.methode` ;
     - `demo-app` : mélange de vrai positif de durcissement non critique (`express-check-csurf-middleware-usage`) et de faux positifs (`html-in-template-string` ×5 malgré `escapeHtml`). Le bon critère de recette est **« 0 constat `security_critical` sur les témoins sains »**, non « 0 constat de durcissement ».
3. **Limites méthodologiques du corpus L0 (à corriger avant tout L0 bis)** :
   - Les 5 positifs emploient une seule variante par famille ; deux d'entre eux cumulent `node:` + import nommé (angle mort commun à tous les packs communautaires inspectés), aucun positif n'est en CommonJS alors que `demo-app` est en CommonJS, et `command.js`/`eval.js` passent `req` à une fonction ordinaire plutôt qu'à un gestionnaire Express `(req, res)`.
   - **Risque « réviser l'examen » et contournement par l'IA** : écrire des règles après avoir lu 5 fichiers donne 5/5 par construction et n'empêche pas l'IA de réparation de contourner une règle étroite par un alias ou une variante (`execSync`, `spawn({shell: true})`, `readFileSync`, `outerHTML`, `pool.query`). Tout L0 bis devra donc **figer les variantes d'acceptation et d'évasion dans un commit antérieur à la première règle**.

---

## 1. État de l'art et consensus du marché SAST local/CI (2025–2026)

### 1.1 Pratiques documentées par les référentiels reconnus

Les références vérifiées — [OWASP Benchmark](https://owasp.org/projects/benchmark), [OWASP Developer Guide (Semgrep)](https://devguide.owasp.org/en/05-implementation/05-static-analysis/01-semgrep/), [NIST SSDF PW.7](https://pages.nist.gov/nccoe-devsecops/example-implementation-1-2/appendix-c.html#c-3-7-practice-pw-7-review-and-or-analyze-human-readable-code-to-identify-vulnerabilities-and-verify-compliance-with-security-requirements) et [GitLab SAST Analyzers](https://docs.gitlab.com/user/application_security/sast/analyzers/) — convergent sur trois principes applicables à MCA :

1. **Mesurer précision et faux positifs sur un jeu de référence représentatif** (paires sain/fautif + application témoin) avant toute règle bloquante, sans confondre nombre de règles catalogue et capacité réelle.
2. **Choisir une technique d'analyse adaptée au périmètre** : moteurs multi-langages à règles déclaratives (famille Semgrep/Opengrep) pour un SAST rapide local en CI ; moteurs profonds à base de code (`CodeQL`, `Joern`) lorsque le coût de build et/ou de licence est justifié ; spécialistes par langage (`gosec`, `Bandit`, `SpotBugs`) sur des stacks mono-langage.
3. **Standardiser le contrat de résultat** (JSON structuré / SARIF normalisé en `store.QualityResult` dans MCA) pour découpler la porte qualité du moteur.

Par ailleurs, d'après la documentation officielle SonarSource ([règles de sécurité](https://docs.sonarsource.com/sonarqube-server/2025.1/user-guide/rules/security-related-rules), [Security Hotspots](https://docs.sonarsource.com/sonarqube-server/2025.1/user-guide/security-hotspots)), l'analyse de flux (*taint*) applicative est réservée aux éditions commerciales de SonarQube, tandis que l'édition Community combine des issues classiques et des *Security Hotspots* destinés à une revue manuelle.

### 1.2 Paysage réel des candidats SAST locaux / CI (vérifié au 2026-12-03)

Conformément à la décision `6.1` (*privilégier Go ou Rust lorsque c'est pertinent, sans bloquer un remplacement plus efficace*), le langage d'implémentation est suivi explicitement.

| Outil | Langage | Statut de marché (2026-12-03) | Force principale | Limite bloquante ou point dur pour MCA |
|---|---|---|---|---|
| **Opengrep 2.1.0** (`opengrep/opengrep`) | **OCaml 5** *(hors préférence Go/Rust)* | 3 434 ★, 302 forks, commits actifs le 2026-12-03. Ligne v2 sans Python récente (**v2.0.0 du 2026-11-13**, 3 semaines ; v1.33.1 maintenue en parallèle). Facteur bus : **3 auteurs principaux** sur les 100 derniers commits. Adopté par Codacy (`codacy/codacy-opengrep`) et JetBrains Qodana. | Moteur **LGPL-2.1**, **binaire statique `musl`** (construit dans `alpine:3.22`, zéro Python, 6/6 bases), 30+ langages, taint intra-fichier gratuit (`--taint-intrafile`), syntaxe Semgrep standard testable (`opengrep --test`). | 1) **Aucun pack de règles clé en main libre et complet** pour le corpus MCA (voir §2.2). 2) **Poids multiplié par 3 images** : ~35,1 MiB (`gzip -6`) / ~32,4 MiB (`zstd -3`) sur `arm64`, embarqué dans `mca-quality-tools`, `mca-worker-repair` et `mca-worker-ui` → **~105 MiB compressés par architecture** dans `.local/offline-images/`. 3) **LGPL-2.1 §4** : joindre la source complète correspondante + notices dans le kit autonome. 4) Signatures Cosign, perfs/RSS sous 2 Gi et contrôle strict des analyses incomplètes (`--strict`, JSON) non encore qualifiés. |
| **Biome 2.6.10 (sécurité + greffons GritQL)** | **Rust** *(conforme 6.1)* | Déjà qualifié `GO` en L0 pour `correctness` (~50 ms, binaire `musl` statique). | Zéro nouveau binaire, zéro surcoût disque, ultra-rapide, MIT/Apache-2.0. | Groupe `security` très réduit (ex. `noGlobalEval` signale `eval` sans vérifier si l'entrée est non fiable) ; greffons GritQL en **première itération** (motifs AST **sans taint**), limités à JS/TS (ne prépare pas Go/Python/Java pour MCA-160). |
| **Bearer CLI 2.1.3** (`Bearer/bearer`) | **Go** *(conforme 6.1)* | 2 805 ★, v2.1.3 (2026-10-28). Quelques correctifs Cycode sur `main` après v2.1.3 (PR 2065, PR 2078 non publiés). **`Bearer/bearer-rules` : 0 commit de règle depuis le 2025-11-10 (> 12 mois)**. | Binaire compact (~16–17 MiB), 2,3 s / 130 MiB mesurés sur `arm64` Debian, 120+ détecteurs PII/RGPD. | **Écarté** : `glibc` obligatoire (crash Alpine), catalogue public gelé (2/5 en L0), bug silencieux en v2.1.3 sur les surcharges externes important une règle partagée (PR 2078 non publiée), syntaxe propriétaire, licence **ELv2 non OSI** (interdit tout service hébergé ou géré tiers donnant accès à une part substantielle des fonctions), 7 langages max (C# et inter-fichiers Pro). |
| **Semgrep CE 1.188.0** | OCaml + Python | 18 174 ★, actif (2026-12-02). | Standard historique, syntaxe identique à Opengrep. | **Écarté** : dépendance Python dans la CLI, taint limité à une fonction en CE, et `Semgrep Rules License v1.0` interdit toute redistribution du pack officiel (`semgrep-rules`) dans un kit. (Peut techniquement exécuter des règles propres à MCA, mais sans avantage face au binaire autonome d'Opengrep.) |
| **`ast-grep` 0.51.3** | **Rust** *(conforme 6.1)* | 16 856 ★, actif (2026-11-16), archive `musl` ~8,7 Mo, MIT. | Rapide, léger, statique, multi-langages. | Recherche de motifs AST uniquement (**aucune analyse de taint**). |
| **Spécialistes par langage** (`eslint-plugin-security`, `njsscan`, `gosec`, `Bandit`, `SpotBugs`) | Multiples | `eslint-plugin-security` (Apache-2.0, actif oct. 2026), `njsscan` (LGPL-3.0, actif oct. 2026). | Spécialistes éprouvés sur Go/Python/Java. | **Écarté** : impose Node.js/ESLint ou Python dans `mca-quality-tools` pour JS/TS, architecture fragmentée (un moteur et un parseur par langage), contraire au « minimum d'abord ». |
| **CodeQL / Joern** | Propriétaire / JVM | Références sémantiques profondes. | Meilleur taint inter-fichiers. | **Écarté** : propriétaire payant sur dépôts privés (`CodeQL`) ou JVM lourde (`Joern`). |

---

## 2. Vérification des paquets de règles SAST et des licences (au 2026-12-03)

### 2.1 Pourquoi aucun paquet de règles tiers n'est retenu en Q16

Les revues indépendantes ont inspecté les dépôts tiers identifiés lors de la première version de l'étude :

- **`opengrep/opengrep-rules`** (LGPL-2.1 + **Commons Clause 1.0**) : instantané de recherche gelé en décembre 2024, créé et archivé le 2025-11-28 ; non maintenu et non OSI.
- **`qodana/opengrep-sast-rules`** (1 ★, 0 fork, créé avr. 2026) : documente les exclusions de licences GitLab à la racine (`MIT`) et en `rules/lgpl/` (`LGPL-3.0`), mais déclare séparément sa propre zone `jetbrains/` sous `LGPL-3.0-or-later + Commons Clause`. **Point bloquant révélé par la revue** : une fois `jetbrains/` exclu, le sous-ensemble libre (`javascript/` + `rules/lgpl/javascript/`) ne contient aucune règle `child_process` (seulement `shelljs`), aucune règle `fs` non littérale, aucun puits DOM `innerHTML`, une seule règle SQL limitée à `javascript` (ignore `.ts`) + `require`, et **plus aucune règle Java** (`java-basic` retiré le 2026-11-11). À la lecture des règles, il ne couvrirait au plus que `eval.js` (1/5). L'ancienne « Option A » perd donc tout intérêt face à un jeu de règles propres à MCA et est **retirée de la Q16**.
- **`AikidoSec/opengrep-rules`** (43 ★, MIT) : ne contient que **2 règles** (workflows GitHub et publication npm) — **ce n'est pas une source SAST applicative**.
- **`gitlab-org/security-products/sast-rules`** (actif le 2026-12-02) : source amont institutionnelle depuis 2021, mais comporte **deux zones piégées à exclure impérativement** : `rules/gitlab/` sous **licence GitLab EE propriétaire** (souscription requise) et `rules/lgpl-cc/` sous **LGPL-2.1 + Commons Clause**. Ses dossiers MIT (`go/`, `python/`, `java/`) pourront éventuellement servir de référence ultérieure pour MCA-160 (perfectionnement hors Q16), mais ne couvrent pas non plus les imports nommés `node:*` du corpus JS/TS sans règles propres.

### 2.2 Tableau juridique consolidé (distribution du kit hors ligne + rejeu IA locale oMLX)

| Composant / Licence | Distribution dans un kit autonome MCA | Obligation ou restriction déterminante | Compatibilité oMLX |
|---|---|---|---|
| **Opengrep 2.1.0 (`LGPL-2.1`)** | Permise | **LGPL-2.1 §4** : distribuer le binaire statique dans des images OCI impose de fournir le **code source complet correspondant** de la v2.1.0 (une fois par version dans le kit, avec fichiers nécessaires à la construction) **et** les notices des composants liés statiquement (à inventorier à l'acquisition). | Compatible |
| **Biome (`MIT`/`Apache-2.0`), Trivy (`Apache-2.0`), Kubeconform (`Apache-2.0`)** | Permise | Conserver les textes de licence et notices. | Compatible |
| **Bearer (`ELv2`)** | Permise (notices jointes) | Non OSI : interdit de fournir le logiciel à des tiers en service hébergé ou géré donnant accès à une part substantielle de ses fonctions. | Compatible |
| **`Commons Clause 1.0`** (`opengrep-rules`, `jetbrains/`, `rules/lgpl-cc/`) | Gratuite non interdite en PoC pure | Non OSI : interdit toute commercialisation (hébergement ou support payant). Exclue par cohérence avec le produit visé. | Compatible |
| **`GitLab EE`** (`rules/gitlab/`) / **`Semgrep Rules License v1.0`** | **Interdite** | Propriétaire / usage interne seul, redistribution interdite. | Non applicable |
| **Règles écrites par MCA** | **Licence du dépôt non définie** | **Constat important** : le dépôt MCA ne contient aujourd'hui **aucun fichier `LICENSE`** à la racine. Ne pas revendiquer « MIT/Apache-2.0 » tant que la licence du projet n'est pas choisie par l'utilisateur (non bloquant pour la PoC locale). | Compatible |

---

## 3. Distribution Linux de base : `Alpine` (`musl`) vs `Debian slim` (`glibc`)

### 3.1 État actuel des images MCA (mesuré dans le dépôt et `.local/offline-images/`)

MCA sépare déjà ses images par rôle :
- **Services Go statiques** (`mca-controller` 20 Mo, `mca-restore` 6,8 Mo, `mca-ci-tools` 26 Mo) : `alpine:3.19.1` (`musl`, base 3,2 Mo).
- **Ancien scanner qualité** (`local/sonar-scanner-cli` 125 Mo, **retiré en L8a**) : seul consommateur de `debian:bookworm-slim` (base 27 Mo).
- **Application témoin et workers IA** : `demo-app` (`node:20.12.2-bookworm-slim`), `mca-worker-repair` (`python:3.12-bookworm`, 585 Mo), `mca-worker-ui` (`playwright:v1.64.0-noble`, 1,4 Go), `mca-renovate` (417 Mo) — tous déjà en `glibc` par contrainte de leurs runtimes.

### 3.2 Pourquoi la conclusion pour `mca-quality-tools` s'inverse dès que `Bearer` est écarté

Les deux revues convergent sur l'analyse technique suivante :

1. **Tous les outils retenus hors `Bearer` sont 100 % statiques** : `Opengrep 2.1.0` est lui-même compilé **statiquement contre `musl` dans `alpine:3.22`** ; `Biome-musl` démarre dans les 6 environnements testés en L0 ; `Trivy` et `Kubeconform` sont en Go statique.
2. **Parité stricte sans double binaire** : embarquer exactement les mêmes binaires statiques (`Biome-musl`, `Opengrep` si retenu, `Trivy`, `Kubeconform`) dans `mca-quality-tools`, `mca-worker-repair` et `mca-worker-ui` garantit le même `policy.digest` et le même comportement partout, quelle que soit la distribution hôte du conteneur.
3. **Correction des arguments de performance et de cache** :
   - L'argument « allocateur `musl` 3 à 10× plus lent » ne s'applique pas ici (`Opengrep` embarque déjà sa propre `musl` statique même sur Debian, et Go utilise son propre allocateur).
   - L'écart 48 ms (`Biome-glibc`) vs 60 ms (`Biome-musl`) en L0 provient d'une seule mesure changeant simultanément de base et de binaire : il n'est pas exploitable.
   - L'argument « `bookworm-slim` déjà en cache » disparaît dès le retrait de `sonar-scanner-cli` en L8a.
   - Les nombres de CVE OS sans digest ni inventaire ne permettent pas un classement chiffré ; Alpine conserve toutefois une surface système nettement plus réduite (~16–20 paquets vs ~125 paquets sur Debian slim). Par ailleurs, **MCA-413** vise les images des applications produites par la CI, pas l'outillage interne MCA.
4. **Cycles de vie vérifiés (au 2026-12-03)** :
   - **`alpine:3.19`** : **hors support depuis le 2025-11-01** (13 mois) ; **`alpine:3.21`** : hors support depuis le 2026-11-01. Versions maintenues : `3.22` (2027-05-01), `3.23` (2027-11-01), **`3.24`** (**2028-06-01**, `3.24.4` du 2026-11-05).
   - **`debian:bookworm-slim`** : déjà en LTS (fin 2028-06-30). **`debian:trixie-slim`** (Debian 13) : support standard jusqu'au 2028-08-09, LTS jusqu'au 2030-06-30.
5. **Distroless / Wolfi** : écartés pour la preuve de concept (règle n° 4, pas de shell/outils annexes simples comme `git`).

**Conclusion d'architecture Linux** :
- Garder la séparation par rôle : workers IA sur leurs bases actuelles (`bookworm`/`noble`), services Go statiques sur Alpine.
- Pour **`mca-quality-tools`** :
  - **Recommandé avec tous outils statiques** : **`alpine:3.24.x` épinglée par digest** (avec vérification sur l'image assemblée des outils annexes requis comme `git` et le rendu GitOps, et `Biome-musl` partagé dans les 3 images).
  - **Alternative ouverte (Question 18)** : **`debian:trixie-slim` épinglée par digest** uniquement si l'utilisateur souhaite anticiper dès maintenant des analyseurs `glibc` futurs (MCA-160) au prix de ~24 Mo compressés supplémentaires et d'une surface OS plus large.
- **Constats de maintenance hors Q16 (signalés sans créer d'issue, règles n° 4 et n° 5)** : les 4 images existantes en `alpine:3.19.1` (EOL depuis 13 mois) et `node:20.12.2-bookworm-slim` (Node 20 EOL depuis le 2026-04-30, utilisé par la CI, `demo-app` et `mca-worker-repair`, à rapprocher de MCA-413).

---

## 4. Conditions obligatoires d'un lot L0 bis (si `16.1` ou `16.2` est retenue)

Les deux revues imposent que toute qualification L0 bis respecte ces critères vérifiables (échec sur un critère = `NO-GO`) :

1. **Provenance et licences** : SHA-256 vérifiés ; pour `Opengrep 2.1.0`, vérification des signatures **Cosign** (`.sig`/`.cert`) contre le workflow de publication officiel `opengrep/opengrep`, et vérification/archivage de la **source complète correspondante** (LGPL-2.1 §4) + inventaire des notices liées statiquement.
2. **Corpus anti-tautologie et anti-évasion figé avant les règles** : un commit poussé **antérieur** au premier commit de règles (vérifiable par `git log`) enrichit le corpus JS/TS pour chaque famille avec : formes CommonJS (`require`), ESM `node:*` (import nommé, défaut, namespace), gestionnaire Express `(req, res)` et fonction ordinaire, plus variantes d'évasion qu'une IA de réparation pourrait produire (alias, `execSync` / `spawn` avec `shell: true`, `readFileSync`, `outerHTML` / `insertAdjacentHTML`, `pool.query`).
3. **Matrice de détection et témoins sains** : 5/5 sur `sast/positive/` et 100 % des variantes déclarées pour `16.1` (ou périmètre explicitement déclaré et documenté pour `16.2`) ; **0 constat `security_critical`** sur `sast/fixed/`, `sast/innocent/`, `demo-app/` du corpus et l'arbre réel `code/demo-app/` ; tout angle mort documenté dans `docs/architecture/security.md`.
4. **Fermeture des analyses incomplètes (P0)** : chargement exclusif des règles MCA (`--config` explicite, zéro registre), suppressions intégrées au moteur désactivées, qualification de l'invocation avec `--strict` et lecture du JSON structuré (résultats, erreurs, fichiers ignorés, règles actives par langage) ; toute erreur d'analyse ou périmètre incomplet rend `unavailable` même si d'autres fichiers ont produit des constats. Validation des règles via `opengrep validate` et `opengrep --test` (dans un conteneur, sans rien installer sur le Mac).
5. **Hors ligne et ressources réelles (P1)** : sonde négative IP + DNS et cache/HOME vides ; 5 exécutions par base (`alpine:3.24.x` par digest, `python:3.12-bookworm`, `playwright:v1.64.0-noble`) et par architecture (`arm64` et `amd64` Rosetta, ce dernier comme preuve fonctionnelle seulement), médiane et maximum de durée et RSS (`wait4`) sous `container run --cpus 1 --memory 2g` avec `--jobs 1` (`NO-GO` sur `OOM`, sans seuil chiffré arbitraire). En L3b/L4b/L7 : mesure du delta réel des **3 archives `.tar`** dans `.local/offline-images/`, vérification de la cohabitation mémoire avec OpenHands dans le cgroup `2Gi`, et **preuve native sur `miniserver` (`amd64` réel) exigée avant L7** pour déclarer `7.1` satisfaite.
6. **Alignement Trivy** : reporter dans `plan.md` l'invocation `trivy config` qualifiée sans `--offline-scan` et prouver en L6 le blocage effectif sur `DS-0002` (le binaire renvoyant `exit 0` avec le constat dans le JSON).
