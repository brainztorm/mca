# Choix technologiques — Catégorie 2 : SAST (sécurité du code applicatif)

> **Sommaire général** : [`README.md`](README.md) · **Étude de marché détaillée, sources 2026 et archives des essais hors ligne** : [`../options/sast-market-study.md`](../options/sast-market-study.md)

Cette fiche fixe le périmètre, les décisions actées, les options ouvertes et les garde-fous de MCA pour le **SAST pur** (*Static Application Security Testing*) : la détection de **failles de sécurité écrites dans le code source applicatif** (injections SQL, exécution de commande système, évaluation dynamique de code, traversée de chemin, XSS DOM, SSRF, désérialisation non sûre…) sur les **6 langages cibles**.

Elle ne couvre **ni** les bugs idiomatiques / linters ([`code-quality.md`](code-quality.md)) **ni** les CVE de dépendances tierces ([`sca.md`](sca.md)).

---

## 1. Rôle exact du SAST dans MCA

Le SAST alimente directement deux garanties de la plateforme :

1. **L'escalade bloquante sur faille grave (décision `11.1` de `MCA-411`)** : en mode *security-first*, une mise à jour de dépendance CVE peut avancer même s'il subsiste un défaut mineur, **mais** toute faille grave de sécurité dans le code applicatif (catégorie `security_critical`) **bloque la promotion et déclenche une escalade vers l'administrateur**.
2. **La parité CI / worker IA hors ligne** : l'outil SAST doit tourner localement dans le worker IA sans accès réseau (cgroup `2 Gi` partagé avec OpenHands) et ne **jamais lever de faux blocage sur du code sain** (sinon l'IA modifie du code légitime et bloque des correctifs valides).

> **Nuance clé par rapport à SonarQube Community** : SonarQube Community **ne fournit pas de *taint analysis* SAST** (réservée aux éditions commerciales). En L0 sur le corpus JS/TS de `MCA-411`, ses *Issues* ont renvoyé `0/5` sur les 5 familles SAST critiques. Mettre en place un vrai SAST applicatif est donc un **gain fonctionnel net** par rapport à SonarQube Community, et non un simple remplacement à l'identique.

---

## 2. Décisions déjà actées et lignes rouges

| Décision | Statut | Conséquence directe |
|---|---|---|
| **Exclusion d'`Opengrep` (OCaml 5)** | **Actée (2026-12-04)** | Moteur écarté définitivement par l'utilisateur pour risque de maintenabilité à long terme (écosystème OCaml trop restreint face à la dynamique Rust/Go/JS/TS accélérée par l'IA). |
| **Refus des faux blocages sur usages sains** | **Actée (2026-12-04)** | `Biome + greffons GritQL purs` (qui a bloqué `4/4` usages sains à constantes dans `clean/constants.js`) est insuffisant en l'état. |
| **Exclusion des licences non OSI / propriétaires** | **Actée** | `Semgrep CE` (`SRL v1.0`), `Bearer` (`ELv2` + crash `glibc` Alpine + règles gelées), `CodeQL` (payant sur dépôts privés), packs `Commons Clause` (`opengrep-rules`, `jetbrains/`, `rules/lgpl-cc/`) et `GitLab EE` sont écartés. |
| **Architecture découplée par langage (`SARIF` → `store.QualityResult`)** | **Actée** | Aucun outil SAST libre léger en 2026 ne couvre bien les 6 langages à lui seul : chaque langage utilise son meilleur analyseur OSI derrière un contrat unique côté MCA. |

---

## 3. Choix et pistes par langage (6 langages cibles)

| Langage | Approche SAST OSI retenue / candidate (2026) | Niveau d'analyse atteint | Statut MCA | Angles morts assumés / points d'attention |
|---|---|---|---|---|
| **JS / TS** | **En arbitrage (Q16 `MCA-411`)** :<br/>• **Option A** : **`Biome 2.6.10`** (`security` hors `noSecrets` + **plugins JS `SemanticModel` via `boa`**, zéro Node.js)<br/>• **Option B** : **`Corgea/Sighthound`** (Rust, MIT, moteur taint dédié) en complément de `Biome` | Option A : **CST + `SemanticModel` intra-fichier** (Developer Preview)<br/>Option B : **taint** (intra-fichier, multi-fichiers jeune) | **À qualifier hors ligne (`MCA-411`)** | Option A : inter-fichiers non encore exposé aux plugins JS en v2.6.<br/>Option B : projet jeune (`0.1.x`, ~290 ★), pas de binaire précompilé standardisé, qualité du pack JS/TS à mesurer. |
| **Go** | **`gosec v2.30+`** (Apache-2.0, embarqué dans `golangci-lint v2`) | **Taint SSA natif** (`G701`–`G710` depuis fév. 2026 : SQLi, Cmdi, Path, SSRF, XSS, Log, SMTP, SSTI, Deser, OpenRedirect) | **Cible (`MCA-160`)** | Meilleur niveau de maturité des 6 langages : 100 % Go, vrai taint SSA, zéro binaire supplémentaire si `golangci-lint v2` est déjà utilisé. |
| **Python** | **`Ruff`** (règles **`Bandit` `S`**, Rust, MIT) + option **`Pysa` sur `Pyrefly`** (Meta, MIT, migré d'OCaml → **Rust** en 2026) | `Ruff` : AST intra-fichier.<br/>`Pysa/Pyrefly` : **taint inter-procédural** | **Cible (`MCA-160`)** | `Ruff` seul ne fait pas de suivi de flux ; `Pysa/Pyrefly` comble ce manque en 100 % Rust mais demande des modèles de sources/puits par framework (Django, FastAPI, Flask). |
| **Rust** | **`cargo-geiger`** (cartographie `unsafe`) + **`Miri`** (UB sur tests) + option **`dylint`** (Trail of Bits) / **`RAPx`** / **`Kani`** si code `unsafe` critique | Sûreté mémoire & règles compilateur | **Cible (`MCA-160`)** | **Angle mort documenté** : Rust prévient les failles mémoire hors `unsafe`, mais les injections applicatives (SQL/commande) en Rust restent peu couvertes par des moteurs SAST libres matures (hors `Nyx` GPL-3.0 ou `Joern` JVM). `Rudra` est archivé. |
| **Java** | **`SpotBugs` + `OWASP Find Security Bugs`** (v1.14, LGPL-3.0) **ou** **`OpenTaint`** (`seqra/opentaint`, Apache-2.0/MIT) | Bytecode taint (`FSB`) ou **taint inter-procédural formel** (`OpenTaint`) | **Cible (`MCA-160`)** | Analyse sur bytecode compilé dans l'image de build Java. **`OpenTaint`** évite le copyleft LGPL, modélise Spring en profondeur et est pensé pour la distillation de règles par IA + rejeu déterministe. |
| **Kotlin** | **`OpenTaint`** (`seqra/opentaint`, Java/Kotlin/Spring natif, Apache-2.0/MIT) — repli audit profond : **`Joern`** (`kotlin2cpg`, Apache-2.0) | **Taint inter-procédural** sur bytecode Kotlin/Spring | **Cible (`MCA-160`)** | **Angle mort connu du marché** : `SpotBugs + FindSecBugs` est bruyant et incomplet sur le bytecode Kotlin (déprécié par GitLab). `OpenTaint` est aujourd'hui la piste OSI la plus propre, mais jeune (~179 ★) → à qualifier lors de `MCA-160`. |

> **Note sur la détection de secrets codés en dur** : elle relève d'un contrôle dédié, pas du SAST applicatif (comme l'a illustré le bruit de `Biome noSecrets` sur `demo-app`). En 2026, **`Gitleaks`** est gelé (« feature complete » depuis mai 2026) et son successeur actif pur Go sous licence MIT est **`Betterleaks`** (`v1.10+` / `v2.0-rc`, par le créateur de Gitleaks, Aho-Corasick + efficacité BPE, ~30× plus rapide).

---

## 4. Garde-fous obligatoires avant toute mise en service SAST

Toute solution SAST qualifiée pour MCA (Option A `Biome 2.6` plugins JS, Option B `Sighthound`, ou un analyseur `MCA-160`) doit valider **six garde-fous techniques** :

1. **Provenance et licences vérifiées** : empreintes SHA-256 (et attestations Sigstore/Cosign lorsqu'elles existent), conservation des licences et notices dans le kit hors ligne.
2. **Corpus anti-tautologie et anti-évasion IA figé avant les règles** : variantes CommonJS (`require`), ESM `node:*` (import nommé, défaut, namespace, alias), gestionnaires HTTP, et variantes d'évasion typiques d'un agent IA (`execSync`, `spawn({ shell: true })`, `readFileSync`, `outerHTML`, `insertAdjacentHTML`, `pool.query`).
3. **Zéro faux blocage sur le code sain** : `100 %` des variantes vulnérables déclarées détectées et **`0` constat `security_critical`** sur les témoins corrigés, `clean/constants.js` et `code/demo-app/` ; tout angle mort restant (ex. inter-fichiers) doit être documenté explicitement dans `docs/architecture/security.md`.
4. **Fermeture *fail-closed* et anti-contournement** : configuration chargée exclusivement depuis la plateforme, neutralisation des directives de suppression (`biome-ignore`, etc.) sur les règles `security_critical`, et statut `unavailable` à la moindre erreur de scan ou fichier non analysé.
5. **Tenue réelle hors ligne et en mémoire** : exécution `--network none --no-dns --cpus 1 --memory 2g` avec sonde négative IP+DNS, puis cohabitation mesurée avec OpenHands dans le cgroup `2 Gi` du worker.
6. **Preuve multi-architecture (`arm64` + `amd64`)** : validation sur Mac Apple Silicon **et** exécution native sur `miniserver` (`linux/amd64`) avant clôture.
