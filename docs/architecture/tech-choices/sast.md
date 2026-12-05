# Choix technologiques — Catégorie 2 : SAST (sécurité du code applicatif)

> **Vue fonctionnelle** : [`functional-overview.md`](functional-overview.md) · **Sommaire des choix** : [`README.md`](README.md) · **Vocabulaire** : [`README.md#3-vocabulaire-commun`](README.md#3-vocabulaire-commun) · **Glossaire MCA** : [`../../manuals/glossary.md`](../../manuals/glossary.md) · **Étude de marché détaillée** : [`../options/sast-market-study.md`](../options/sast-market-study.md)

Cette fiche fixe le périmètre, les décisions actées, les options ouvertes et les garde-fous de MCA pour le **SAST** (*Static Application Security Testing*) : la détection de **failles de sécurité écrites directement dans le code source applicatif** sur les **6 langages cibles**.

Elle ne couvre **ni** les bugs généraux / linters ([`code-quality.md`](code-quality.md)) **ni** les vulnérabilités connues des bibliothèques tierces SCA ([`sca.md`](sca.md)).

### Où se situe ce contrôle dans la chaîne MCA ?

```mermaid
flowchart LR
    PR["Pull Request<br/>Renovate · Dev · IA"] --> SCA["3. SCA<br/>Dépendances"]
    SCA --> QUAL["1. Qualité & bugs"]
    QUAL --> SAST["▶ 2. SAST applicatif ◀<br/>(cette fiche)"]
    SAST --> BUILD["Tests & Image"]
    BUILD --> PROD["Préprod → Prod"]
    style SAST fill:#1d4ed8,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
```

> **En bref — De quoi parle-t-on et à quoi ça sert dans MCA ?**
> Le **SAST** inspecte le code source (ou le bytecode compilé) **sans exécuter l'application**, pour repérer des failles introduites dans le code du projet : **injection SQL** (requête base de données manipulée par une entrée utilisateur), **exécution de commande système**, **évaluation dynamique de code (`eval`)**, **traversée de chemin** (accès à un fichier non autorisé), **XSS DOM** (injection de script dans une page navigateur), **SSRF** (*Server-Side Request Forgery*, requête réseau interne déclenchée par un attaquant) ou **désérialisation non sûre**.
> **Pourquoi c'est délicat dans MCA** : un contrôle trop naïf (qui bloque un appel `db.query` ou `readFile` même avec une valeur fixe) crée des **faux positifs** qui paralysent la boucle automatisée et poussent l'agent IA à modifier du code sain. C'est pourquoi le SAST moderne s'appuie sur l'**analyse de teinte** (*taint analysis*, suivi d'une donnée non fiable de sa source jusqu'à son usage sensible ; voir schéma dans [`functional-overview.md`](functional-overview.md#pourquoi-le-sast-ne-se-r%C3%A9sume-pas-%C3%A0-une-recherche-de-mots-cl%C3%A9s--lanalyse-de-teinte)).

---

## 1. Rôle exact du SAST dans MCA

Le SAST alimente directement deux garanties de la plateforme :

1. **L'escalade bloquante sur faille grave (décision `11.1` de `MCA-411`)** : en mode *security-first*, une mise à jour de dépendance corrigeant une CVE peut avancer en mode dégradé même s'il subsiste un défaut mineur, **mais** toute faille grave de sécurité dans le code applicatif (catégorie `security_critical`) **bloque la promotion et déclenche une escalade vers l'administrateur**.
2. **La parité CI / worker IA hors ligne** : l'outil SAST doit tourner localement dans le worker IA sans accès réseau (dans sa limite mémoire Linux *cgroup* de `2 Gi` partagée avec OpenHands) et ne **jamais lever de faux blocage sur du code sain** (sinon l'IA modifie du code légitime et bloque des correctifs valides).

> **Nuance clé par rapport à SonarQube Community** : SonarQube Community **ne fournit pas d'analyse de teinte (*taint analysis*) SAST** (réservée aux éditions commerciales). En qualification L0 sur le corpus JS/TS de `MCA-411`, ses *Issues* ont renvoyé `0/5` sur les 5 familles SAST critiques. Mettre en place un vrai SAST applicatif est donc un **gain fonctionnel net** par rapport à SonarQube Community, et non un simple remplacement à l'identique.

---

## 2. Décisions déjà actées et lignes rouges

| Décision | Statut | Conséquence directe |
|---|---|---|
| **Exclusion d'`Opengrep` (OCaml 5)** | **Actée** | Moteur écarté définitivement pour risque de maintenabilité à long terme (écosystème OCaml trop restreint face à la dynamique Rust/Go/JS/TS). |
| **Refus des faux blocages sur usages sains** | **Actée** | `Biome + greffons GritQL purs` (qui ne lisent que la forme syntaxique et ont bloqué `4/4` usages sains à constantes dans `clean/constants.js`) est insuffisant en l'état. |
| **Exclusion des licences *source-available* et propriétaires** | **Actée** | `Semgrep CE` (`SRL v1.0`), `Bearer` (`ELv2` + crash `glibc` Alpine + règles gelées), `CodeQL` (payant sur dépôts privés), packs `Commons Clause` (`opengrep-rules`, `jetbrains/`, `rules/lgpl-cc/`), `SonarJS` (`SSALv1`) et `GitLab EE` sont écartés. En revanche, les licences libres copyleft (`GPL`, `LGPL`) sont acceptées ([`business-rules.md`](../../manuals/administrator/business-rules.md)). |
| **Architecture découplée par langage (`SARIF` → `store.QualityResult`)** | **Actée** | Aucun outil SAST libre léger ne couvre bien les 6 langages à lui seul : chaque langage utilise son meilleur analyseur libre derrière le format standard unique **SARIF** côté MCA. |

---

## 3. Choix et pistes par langage (6 langages cibles)

| Langage | Approche SAST libre retenue / candidate | Niveau d'analyse atteint | Statut MCA | Angles morts assumés / points d'attention |
|---|---|---|---|---|
| **JS / TS** | **En arbitrage (Q16 `MCA-411`)** :<br/>• **Option A** : **`Biome 2.6.10`** (règles `security` hors `noSecrets` + **plugins JS utilisant `SemanticModel` via le moteur Rust `boa`**, zéro Node.js)<br/>• **Option B** : **`Corgea/Sighthound`** (Rust, MIT, moteur de teinte dédié) en complément de `Biome` | Option A : **CST (arbre syntaxique complet) + modèle sémantique intra-fichier** (*Developer Preview*)<br/>Option B : **analyse de teinte** (intra-fichier, multi-fichiers jeune) | **À qualifier hors ligne (`MCA-411`)** | Option A : suivi inter-fichiers non encore exposé aux plugins JS en v2.6.<br/>Option B : projet jeune (`0.1.x`), pas de binaire précompilé standardisé, qualité du pack JS/TS à mesurer. |
| **Go** | **`gosec v2.30+`** (Apache-2.0, lancé en binaire autonome avec `-fmt sarif -nosec=true`) | **Analyse de teinte SSA native** (`G701`–`G710` : SQLi, commande, chemin, SSRF, XSS, logs, SMTP, SSTI, désérialisation, redirection ouverte) | **Cible (`MCA-160`)** | Meilleur niveau de maturité des 6 langages : 100 % Go, vrai suivi de flux SSA. Lancé hors `golangci-lint` pour garantir le mode *fail-closed* et neutraliser les commentaires `#nosec`. |
| **Python** | **`Ruff`** (règles **`Bandit` `S`**, Rust, MIT) + option **`Pysa` sur `Pyrefly`** (Meta, MIT) | `Ruff` : arbre syntaxique (AST) intra-fichier.<br/>`Pysa/Pyrefly` : **analyse de teinte inter-fichiers** | **Cible (`MCA-160`)** | `Ruff` seul ne fait pas de suivi de flux entre variables/fichiers ; `Pysa` reste écrit en OCaml et demande des modèles de sources/puits par framework (Django, FastAPI, Flask). |
| **Rust** | **`cargo-geiger`** (cartographie des blocs `unsafe`) + **`Miri`** (détection de comportements indéfinis / *UB* sur tests) + option **`dylint`** / **`RAPx`** / **`Kani`** si code `unsafe` critique | Sûreté mémoire & règles compilateur | **Cible (`MCA-160`)** | **Angle mort documenté** : Rust prévient nativement les failles mémoire hors `unsafe`, mais les injections applicatives (SQL/commande) en Rust restent peu couvertes par des moteurs SAST libres matures (hors `Nyx` GPL-3.0 ou `Joern` JVM). |
| **Java** | **`SpotBugs` + `OWASP Find Security Bugs`** (v1.14, LGPL-3.0) **ou** **`OpenTaint`** (`seqra/opentaint`, Apache-2.0/MIT) | Analyse de teinte sur bytecode (`FSB`) ou **analyse de teinte inter-fichiers formelle** (`OpenTaint`) | **Cible (`MCA-160`)** | Analyse sur bytecode compilé en CI post-build (hors worker `2 Gi`). Licence `LGPL-3.0` acceptée par MCA ; `OpenTaint` modélise Spring en profondeur mais est encore jeune et gourmand en RAM (8–16 Gio). |
| **Kotlin** | **`OpenTaint`** (`seqra/opentaint`, Java/Kotlin/Spring natif, Apache-2.0/MIT) — repli audit profond : **`Joern`** (`kotlin2cpg`, Apache-2.0) | **Analyse de teinte inter-fichiers** sur bytecode Kotlin/Spring | **Cible (`MCA-160`)** | **Angle mort connu du marché** : `SpotBugs + FindSecBugs` est bruyant et incomplet sur le bytecode Kotlin. `OpenTaint` est la piste libre la plus propre sur Kotlin/Spring, mais jeune et lourde → à qualifier lors de `MCA-160`. |

> **Note sur la détection de secrets inscrits en clair** : elle relève d'un contrôle dédié, distinct du SAST applicatif (pour éviter les faux positifs comme ceux observés avec `Biome noSecrets` sur `demo-app`). **`Gitleaks`** étant désormais figé, son successeur actif pur Go sous licence MIT est **`Betterleaks`** (par le créateur de Gitleaks, combinant recherche rapide multi-motifs et filtrage statistique, ~30× plus rapide).

---

## 4. Garde-fous obligatoires avant toute mise en service SAST

Toute solution SAST qualifiée pour MCA (JS/TS dans `MCA-411` ou analyseurs `MCA-160`) doit valider **six garde-fous techniques** :

1. **Provenance et licences vérifiées** : empreintes cryptographiques `SHA-256` et attestations de provenance (`Sigstore`/`Cosign` lorsqu'elles existent), conservation des licences et notices (et archives sources pour le copyleft) dans le kit hors ligne.
2. **Corpus de test indépendant et anti-contournement IA figé avant les règles** : couvrir les différentes syntaxes d'imports (`CommonJS` avec `require`, modules `ESM` avec préfixe `node:`, imports nommés, par défaut, namespace ou renommés) et les variantes d'évasion qu'un agent IA pourrait employer (`execSync`, `spawn({ shell: true })`, `readFileSync`, `outerHTML`, `insertAdjacentHTML`, `pool.query`).
3. **Zéro faux blocage sur le code sain** : `100 %` des variantes vulnérables déclarées détectées et **`0` constat `security_critical`** sur les témoins corrigés, `clean/constants.js` et `code/demo-app/` ; tout angle mort restant (ex. suivi inter-fichiers) doit être documenté explicitement dans cette fiche et dans [`functional-overview.md`](functional-overview.md).
4. **Comportement *fail-closed* et anti-contournement** : configuration chargée exclusivement depuis la plateforme, neutralisation des directives de suppression (`biome-ignore`, `#nosec`, etc.) sur les règles `security_critical`, et statut `unavailable` à la moindre erreur de scan ou fichier non analysé.
5. **Tenue réelle hors ligne et en mémoire** : exécution sans réseau (`--network none --no-dns --cpus 1 --memory 2g`) avec vérification d'absence de fuite IP/DNS, puis cohabitation mesurée avec OpenHands dans le budget mémoire `2 Gi` du worker.
6. **Preuve multi-architecture (`arm64` + `amd64`)** : validation sur Mac Apple Silicon (`arm64`) **et** exécution native sur serveur Linux `amd64` (`miniserver`) avant clôture.
