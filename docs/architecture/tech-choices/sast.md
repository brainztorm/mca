# Choix technologiques — Catégorie 2 : SAST (sécurité du code applicatif)

> **Vue fonctionnelle** : [`functional-overview.md`](functional-overview.md) · **Sommaire des choix** : [`README.md`](README.md) · **Vocabulaire** : [`README.md#3-vocabulaire-commun`](README.md#3-vocabulaire-commun) · **Glossaire MCA** : [`../../manuals/glossary.md`](../../manuals/glossary.md) · **Étude de marché détaillée** : [`../options/sast-market-study.md`](../options/sast-market-study.md) · **Sources et écriture des règles** : [`../options/sast-rules-sources.md`](../options/sast-rules-sources.md)

Cette fiche fixe et justifie le périmètre, les décisions actées, les frontières sans doublon et les garde-fous de MCA pour le **SAST** (*Static Application Security Testing*) : la détection de **failles de sécurité écrites directement dans le code source applicatif** sur les **6 langages cibles**.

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
> Le **SAST** inspecte le code source **sans exécuter l'application**, pour repérer des failles introduites dans le code du projet : **injection SQL** (requête base de données manipulée par une entrée utilisateur), **exécution de commande système**, **évaluation dynamique de code (`eval`)**, **traversée de chemin** (accès à un fichier non autorisé), **XSS DOM** (injection de script dans une page navigateur), **SSRF** (*Server-Side Request Forgery*, requête réseau interne déclenchée par un attaquant) ou **désérialisation non sûre**.
> **Pourquoi c'est délicat dans MCA** : un contrôle trop naïf (qui bloque un appel `db.query` ou `readFile` même avec une valeur fixe) crée des **faux positifs** qui paralysent la boucle automatisée et poussent l'agent IA à modifier du code sain. C'est pourquoi le SAST moderne s'appuie sur l'**analyse de teinte** (*taint analysis*, suivi d'une donnée non fiable de sa source jusqu'à son usage sensible ; voir schéma dans [`functional-overview.md`](functional-overview.md#pourquoi-le-sast-ne-se-r%C3%A9sume-pas-%C3%A0-une-recherche-de-mots-cl%C3%A9s--lanalyse-de-teinte)).

---

## 1. Rôle exact du SAST dans MCA

Le SAST alimente directement deux garanties de la plateforme :

1. **L'escalade bloquante sur faille grave (`MCA-411`, décisions `11.1` et `13.1`)** : en mode *security-first*, une mise à jour de dépendance corrigeant une CVE peut avancer en mode dégradé même s'il subsiste un défaut mineur toléré, **mais** toute faille grave de sécurité dans le code applicatif (catégorie `security_critical`) **bloque la promotion et déclenche une escalade vers l'administrateur** jusqu'à correction effective du code (sans mécanisme d'exception manuelle qualité).
2. **La parité CI / worker IA hors ligne** : le moteur SAST tourne localement dans les deux images de workers IA (`mca-worker-repair` et `mca-worker-ui`) sans accès réseau, avec strictement le même binaire, les mêmes règles et les mêmes options qu'en CI (`--enable-interfile`, `--disable-nosem`), et ne **lève aucun faux blocage sur du code sain**. En cas d'échec d'analyse ou de manque de mémoire dans le worker, un rapport d'incident d'infrastructure (`infra`) est remonté au contrôleur — jamais un repli silencieux qui affaiblirait le contrôle.

> **Nuance clé par rapport à SonarQube Community** : SonarQube Community **ne fournit pas d'analyse de teinte (*taint analysis*) SAST** (réservée aux éditions commerciales). En qualification L0 sur le corpus JS/TS de `MCA-411`, ses *Issues* ont renvoyé `0/5` sur les 5 familles SAST critiques. Déployer un vrai SAST avec suivi de flux est donc un **gain fonctionnel net** par rapport à SonarQube Community.

---

## 2. Décisions actées et justifications

| Décision | Référence | Justification et conséquence directe |
|---|---|---|
| **Admission d'`Opengrep 2.1.0` comme moteur SAST unique hors Go (unique exception OCaml)** | `MCA-411` (`25.3`, `30.1`, `32.1`, `33.1`) | Couvre à lui seul JS/TS, Python, Rust, Java et Kotlin **sur les sources, sans compilation et rejouable par l'IA**, avec suivi de flux intra-fichier et inter-fichiers (`--enable-interfile`). Mesuré `5/5` failles, `0` faux blocage sur constantes et suivi inter-fichiers sur le corpus JS/TS (`0,25 s` / `414 Mio` sur Alpine `arm64`). MCA utilise le binaire statique `musl` publié (`LGPL-2.1`) sans compiler ni modifier d'OCaml et n'écrit que des règles YAML. L'exception OCaml vaut exclusivement pour `Opengrep`. |
| **Acceptation du domaine public (`CC0-1.0`)** | `MCA-411` (`22.1`) | `Opengrep 2.1.0` embarque la grammaire transitive `sogaiu/tree-sitter-clojure` sous `CC0-1.0` (inutilisée par MCA). `CC0-1.0` n'impose aucune restriction d'usage (acceptée par la FSF et Debian ; risque brevet négligeable sur une grammaire inutilisée). Notices et sources amont `LGPL-2.1` sont conservées dans le kit. |
| **Exclusion des catalogues *source-available* et propriétaires ; règles MCA écrites au besoin** | `MCA-411` (`26.1`, `34.4`) | `CodeQL` (payant sur dépôts privés, 8 Go de RAM), `Semgrep CE` (`SRL v1.0`), `Bearer` (`ELv2` + crash `glibc` Alpine + règles gelées), `Sighthound` (regex et exclusions *fail-open*), packs `Commons Clause` (`opengrep-rules`, `jetbrains/`, `rules/lgpl-cc/`), `SonarJS` (`SSALv1`) et `GitLab EE` sont exclus. Les règles YAML MCA sont versionnées dans le dépôt, écrites au besoin (à partir de ressources libres vérifiées : [`sast-rules-sources.md`](../options/sast-rules-sources.md)) et prouvées par `opengrep test`, sans campagne comparative sur corpus artificiel. |
| **Un seul contrôle bloquant par opération et partage strict avec les outils natifs** | `MCA-411` (`27.1`, `28.1`, `30.1`, `31.4`, `32.1`, `33.1`) | En Go, `gosec` autonome (typé, règles prêtes) évite de réécrire des règles (`Opengrep` ne tourne pas sur Go). En JS/TS (`Biome noGlobalEval`, `31.4`) comme en Python (`Ruff S`, `28.1`), le linter déjà présent bloque sans surcoût les appels intrinsèquement dangereux (`eval`, `pickle`, `yaml.load`…) et `Opengrep` assure le suivi de flux sans règle en double. Aucune duplication d'escalade sur une même ligne ; si deux entrées distinctes atteignent le même puits en mode inter-fichiers, Forgejo regroupe l'affichage en conservant les deux chemins. |

---

## 3. Choix retenus et frontières par langage (6 langages cibles)

| Langage | Approche SAST retenue | Niveau d'analyse atteint | Statut MCA | Frontières sans doublon et points d'attention |
|---|---|---|---|---|
| **JS / TS** | **`Biome 2.6.10`** (`noGlobalEval` bloquant en `security_critical` `11.1` sur tout `eval()` direct ; `noScriptUrl`, `noBlankTarget`, `noDangerouslySetInnerHtml`, `noDangerouslySetInnerHtmlWithChildren`, `useIframeSandbox` en informatif ; `noSecrets` exclue) + **`Opengrep 2.1.0`** (suivi de flux sur sources, `--enable-interfile`, règles MCA : SQL, commande, chemin, XSS DOM et au besoin formes indirectes `new Function` / `setTimeout(chaîne)`) | `Biome` : CST/sémantique instantané ; `Opengrep` : **suivi de flux intra et inter-fichiers** sur sources | **Actif (`MCA-411`, `30.1`, `31.4`)** | Greffons SAST `Biome` retirés (`30.1`). Règle YAML `eval` retirée d'`Opengrep` (`31.4`, zéro doublon) : conformément aux bonnes pratiques MDN (*Never use direct `eval()`!*), MITRE CWE-95, OWASP et ESLint (`no-eval`), tout `eval()` direct — même sur constante — est banni (sécurité de la portée locale, performance, compatibilité CSP stricte, zéro angle mort si une source n'est pas modélisée ; symétrique à `Ruff S307` en Python). Si une future règle `Opengrep` couvre aussi les attributs React ou liens `javascript:`, un seul outil porte le blocage. |
| **Go** | **`gosec v2.30+`** (Apache-2.0, binaire autonome avec `-fmt sarif -nosec=true`) | **Analyse de teinte SSA native** (`G701`–`G710` : SQLi, commande, chemin, SSRF, XSS, logs, SMTP, SSTI, désérialisation, redirection ouverte) | **Cible (`MCA-160`, `27.1`)** | `Opengrep` ne tourne pas sur Go (`27.1`). Lancé hors `golangci-lint` pour garantir le mode *fail-closed* et neutraliser `#nosec`. Les erreurs ignorées (`G104`) restent traitées par `errcheck` dans `golangci-lint` ; `G101` (secrets) reste hors escalade SAST. |
| **Python** | Courte liste fermée **`Ruff S`** (appels dangereux : `S307`, `S301`, `S506`, `S602`, `S501`…) + **`Opengrep 2.1.0`** (suivi de flux, règles écrites au besoin) | `Ruff` : AST instantané sur appels dangereux ; `Opengrep` : **suivi de flux intra et inter-fichiers** | **Cible (`MCA-160`, `28.1`, `32.1`)** | **`S608`** (SQL heuristique) et **`S105`–`S107`** (secrets) exclus de la liste bloquante `Ruff S` (évite tout doublon avec `Opengrep` et la détection de secrets). Vérifier l'absence de doublon sur `S301` (`pickle`) et `S602` (`shell=True`) lors de tout import de règle. **`Pysa` non ajouté** (`32.1`, recours documenté à arbitrer séparément si besoin réel). |
| **Rust** | **`Opengrep 2.1.0`** sur sources avant compilation (règles écrites au besoin pour les cadriciels du projet, ex. `axum`, `actix-web`, `sqlx`) | **Suivi de flux intra et inter-fichiers** sur sources (blocs `impl` pris en charge ; macros compilateur non expansées) | **Cible (`MCA-160`, `25.3`, `29.1`)** | `cargo-geiger` (`unsafe`) et `Miri` (UB sur tests) ne détectent pas les injections et sortent de la colonne SAST applicatif. Recours documentés si besoin réel à l'usage (`29.1`) : **`Nyx`** (GPL-3.0) et **`Joern`** (Apache-2.0) ; `Foxguard` ne suit pas les flux en Rust. |
| **Java** | **`Opengrep 2.1.0`** sur sources avant compilation (rejouable par l'IA) + maintien des contrôles sécurité Java utiles d'**`Error Prone`** à la compilation jusqu'à couverture équivalente | **Suivi de flux intra et inter-fichiers** sur sources, avant build | **Cible (`MCA-160`, `33.1`)** | **`SpotBugs` + `Find Security Bugs`** et **`OpenTaint`** (16 Go) non ajoutés (`33.1`). `Error Prone` tournant après compilation (hors worker IA, `BanSerializableRead` expérimental), les règles JVM de sécurité (`JNDI`, désérialisation, chiffrement faible, injections) sont portées prioritairement dans `Opengrep` ; un contrôle `Error Prone` n'est retiré qu'une fois une règle `Opengrep` Java active équivalente en place. |
| **Kotlin** | **`Opengrep 2.1.0`** sur sources avant compilation (rejouable par l'IA, règles écrites au besoin) | **Suivi de flux intra et inter-fichiers** sur sources (fonctions de portée `let`/`also`/`?:` prises en charge) | **Cible (`MCA-160`, `33.1`)** | **`SpotBugs` + `Find Security Bugs`** et **`OpenTaint`** non ajoutés (`33.1`). `Error Prone` ne couvre pas Kotlin ; le suivi d'un trajet mixte Java↔Kotlin reste un point de vigilance connu à vérifier si un projet hybride est inscrit. |

> **Note sur la détection de secrets inscrits en clair** : elle relève d'un contrôle dédié, distinct du SAST applicatif (afin d'éviter les faux positifs comme ceux observés avec `Biome noSecrets` sur `demo-app`). MCA applique déjà `core.ScanSecrets` (`code/internal/core/diff.go`) sur les correctifs proposés par l'agent IA avant publication (ce contrôle ne couvre pas encore les PR humaines). Aucune règle « secrets » n'est ajoutée dans `Opengrep`, `Ruff S` ou `gosec`. Pour une couverture dédiée de dépôt à terme, **`Betterleaks`** (Go, MIT, successeur de `Gitleaks` figé) est la piste de référence identifiée.

---

## 4. Garde-fous d'intégration SAST dans MCA

Toute intégration SAST dans MCA respecte **six garde-fous techniques** :

1. **Provenance et licences vérifiées** : empreintes cryptographiques `SHA-256` et vérification de signature (`Sigstore`/`Cosign` pour `Opengrep`), conservation des licences, notices (`LGPL-2.1`, `CC0-1.0`) et accès aux sources amont dans le kit hors ligne.
2. **Tests unitaires de chaque règle MCA (`opengrep test`)** : chaque règle YAML écrite au besoin est versionnée avec son fichier de tests (`ruleid:` pour les cas vulnérables et `ok:` pour les usages sains et assainis) et contrôlée en CI — sans campagne comparative sur corpus artificiel (`34.4`).
3. **Zéro faux blocage sur le code sain** : `0` constat `security_critical` sur les usages sains et constantes ; tout angle mort assumé (macros Rust non expansées, profondeur inter-fichiers bornée à 3 par défaut, sources/puits non encore modélisés) reste documenté explicitement.
4. **Comportement *fail-closed* et anti-contournement** : configuration et règles fournies exclusivement par la plateforme, neutralisation des directives d'exclusion (`--disable-nosem`, `-nosec=true`, `biome-ignore` contrôlé), lecture stricte des codes de sortie et erreurs JSON (`InvalidRuleSchemaError`, jeu de règles manquant → statut `unavailable`, jamais vert).
5. **Parité stricte CI / workers IA et tenue hors ligne** : exécution sans réseau (`--network none --no-dns`) avec les mêmes binaires, règles et options en CI et dans les deux workers IA ; un incident mémoire ou d'analyse dans le worker produit un rapport `infra` traité par le contrôleur.
6. **Preuve multi-architecture (`arm64` + `amd64`)** : validation sur Mac Apple Silicon (`arm64`) et preuve sur serveur Linux `amd64` natif (`miniserver`) pour la livraison du kit (`34.4`).
