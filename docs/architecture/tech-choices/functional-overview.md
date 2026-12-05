# Comprendre MCA : boucle de maintenance, contrôles et choix technologiques

Ce document présente la finalité fonctionnelle de **MCA** (*Maintenance Continue Automatisée*), les risques couverts tout au long du cycle de vie d'une application, le rôle de chaque type de contrôle et les raisons des choix technologiques du projet.

> **Pour aller plus loin** : vision et feuille de route dans [`../../vision.md`](../../vision.md) ; architecture technique détaillée dans [`../overview.md`](../overview.md) ; règles de gestion faisant foi dans [`../../manuals/administrator/business-rules.md`](../../manuals/administrator/business-rules.md) ; choix d'outils par langage dans [`README.md`](README.md) et ses trois fiches ([`code-quality.md`](code-quality.md), [`sast.md`](sast.md), [`sca.md`](sca.md)).

---

## 1. La promesse et la boucle automatisée

**Déclarer une application une seule fois pour que MCA la maintienne à jour et sûre, automatiquement, jusqu'en production.**

Chaque semaine, de nouvelles vulnérabilités sont publiées dans les bibliothèques tierces qu'utilisent les applications. Les corriger manuellement suppose, pour chaque dépôt, de surveiller les alertes, mettre à jour les dépendances, adapter le code si une interface change, relancer les tests et redéployer. À l'échelle de plusieurs applications, ce travail devient rapidement ingérable et laisse des failles ouvertes en production.

MCA automatise l'ensemble de cette boucle de **maintien en condition opérationnelle et de sécurité** (MCO / MCS) :

```mermaid
flowchart LR
    PROP["1. Proposition<br/>Renovate · Développeur · Agent IA"] --> CTRL["2. Contrôles déterministes<br/>Politique · SCA · Qualité · SAST · Tests"]
    CTRL -->|"succès"| PRE["4. Préproduction éphémère<br/>Démarrage vérifié (+ UI optionnel)"]
    CTRL -->|"échec réparable<br/>(tests, qualité)"| AI["3. Réparation par l'IA locale<br/>Correctif testé localement (max 3 essais)"]
    AI -->|"nouveau commit"| CTRL
    CTRL -->|"faille bloquante, règle d'intégrité<br/>ou plafond d'essais atteint"| ESC["Escalade humaine<br/>Décision de l'administrateur"]
    PRE -->|"validée"| PROD["5. Fusion fast-forward & Production<br/>Même image, même empreinte (GitOps)"]
    PRE -->|"échec au démarrage"| AI
    PROD -->|"retour arrière auto si panne"| ESC
    PROD --> WATCH["6. Veille continue<br/>Nouvelles failles détectées dans le temps"]
    WATCH -.->|"nouvelle PR"| PROP
```

Le **A** de MCA (*Maintenance Continue **Automatisée***) est un principe structurant : la boucle ne repose jamais sur une action ou une validation humaine systématique en régime nominal. Tous les contrôles (sur sources comme après compilation) et décisions restent **entièrement visibles dans Forgejo** (commentaires structurés sur les Pull Requests, étiquettes, issue de dette de sécurité) afin qu'un humain puisse toujours consulter ce qui se passe et donner son avis s'il le souhaite ; son intervention n'est requise que par **escalade**, lorsqu'une décision relève de sa responsabilité (accepter un risque, traiter une faille grave ou reprendre un incident).

---

## 2. Les acteurs et la séparation des rôles

| Acteur | Rôle dans la chaîne | Limite de responsabilité |
|---|---|---|
| **Renovate** | Détecte les mises à jour et les correctifs de vulnérabilités de dépendances, puis ouvre les Pull Requests correspondantes. | Ne fusionne jamais et n'accède pas à la production. |
| **Développeur** | Fait évoluer l'application et ouvre des Pull Requests comme sur toute forge Git. | Ne peut ni contourner le pipeline imposé ni modifier la production en direct. |
| **Agent IA local** (réparation de code, inspection d'interface) | Diagnostique les régressions ou défauts signalés par la CI, élabore un correctif minimal, compile et rejoue localement les contrôles avant de proposer son patch. | Ne détient aucun jeton Git ni droit Kubernetes ; ne peut jamais ajouter de dépendance ni neutraliser un test. |
| **Contrôleur MCA** | Gardien déterministe de la plateforme : impose le pipeline, valide chaque diff, interprète les verdicts, décide réparation, fusion, promotion ou escalade. | Toute décision de sécurité reste déterministe : rien n'est laissé à l'appréciation d'un modèle d'IA. |
| **Administrateur** | Supervise l'état de la plateforme, arbitre les escalades et gère la configuration via le dépôt GitOps d'infrastructure. | N'est sollicité qu'en cas d'escalade ou d'évolution de gouvernance. |

**Principe d'égalité de traitement** : le code écrit par un développeur et le code généré par un agent IA traversent exactement les mêmes contrôles. Aucune source de code n'est présumée fiable par principe.

---

## 3. Les cinq surfaces de risque tout au long du cycle de vie

Les risques qui pèsent sur une application n'ont pas tous la même origine. Ils apparaissent à cinq moments distincts de la chaîne ; aucun outil isolé ne peut tous les couvrir.

```mermaid
flowchart TB
    PR["Pull Request<br/>Développeur · Renovate · Agent IA"]

    PR --> S1["1. Code source de l'application<br/>Qualité / bugs · SAST · Secrets · Anti-contournement"]
    PR --> S2["2. Dépendances tierces<br/>SCA : vulnérabilités (CVE), paquets malveillants, licences"]

    S1 --> S3["3. Environnement de construction<br/>Installation & compilation dans un bac à sable isolé"]
    S2 --> S3

    S3 --> S4["4. Assemblage et déploiement<br/>Tests · Conteneur · Manifestes · Préproduction · Production"]
    S4 --> S5["5. Évolution dans le temps<br/>Veille continue · Réanalyse après publication de nouvelles failles"]
    S5 -.->|"nouvelle mise à jour"| PR
```

### Surface 1 — Le code source de l'application

Qu'il soit rédigé par un développeur ou produit par un agent IA, le code propre à l'application peut contenir des erreurs logiques, des vulnérabilités ou des fuites d'informations sensibles.

| Risque | Exemples concrets | Contrôle associé | Discipline |
|---|---|---|---|
| **Erreur de logique ou de typage** | Comparaison toujours fausse (`x === NaN`), promesse asynchrone non attendue, variable non initialisée | Analyse statique de qualité (*linter*, vérificateur de types) | **1. Qualité & bugs** |
| **Faille de sécurité applicative** | Injection SQL, exécution de commande système, traversée de chemin, faille XSS, évaluation dynamique (`eval`) | Analyse statique de sécurité du code source | **2. SAST** |
| **Secret exposé** | Jeton d'API, mot de passe ou clé privée inscrit en clair dans le code ou dans l'historique Git | Détection dédiée de secrets | **Secrets** |
| **Contournement des contrôles** | Ajout d'une directive qui désactive une règle d'analyse ou neutralise un test au lieu de corriger le défaut | Garde déterministe appliqué sur le diff avant acceptation | **Intégrité** |

Le **risque de contournement** est particulièrement sensible avec des agents IA : pour faire aboutir sa Pull Request, un modèle peut tenter de supprimer un test, d'affaiblir une configuration ou d'insérer un commentaire d'exclusion plutôt que de corriger la cause racine. Les règles bloquantes et les fichiers de configuration des analyseurs sont donc fournis par la plateforme, jamais pilotés par le dépôt analysé.

### Surface 2 — Les dépendances tierces (chaîne d'approvisionnement logicielle)

Dans une application moderne, l'essentiel du code exécuté provient de bibliothèques externes. Leurs vulnérabilités sont invisibles à la seule lecture du code source du projet.

| Risque | Exemples concrets | Contrôle associé | Discipline |
|---|---|---|---|
| **Vulnérabilité connue (CVE)** | Faille publiée dans une dépendance directe ou transitive présente dans le fichier de verrouillage | Analyse des dépendances contre une base locale de vulnérabilités | **3. SCA** |
| **Paquet malveillant** | Usurpation de nom (*typosquatting*), compte de mainteneur compromis, version piégée | Contrôle des entrées « paquet malveillant » dans les bases de sécurité et interdiction d'ajout arbitraire de dépendances par l'IA | **3. SCA** |
| **Licence incompatible** | Dépendance distribuée sous une licence incompatible avec le cadre juridique du projet | Inventaire et vérification des licences | **3. SCA** |

Dans MCA, c'est **Renovate** qui propose les montées vers des versions corrigées ; l'agent IA de réparation ne choisit ni n'ajoute jamais de dépendances. Lorsqu'une Pull Request échoue à la porte SCA :
- sur une Pull Request de développeur, toute vulnérabilité non autorisée bloque et escalade ;
- sur une Pull Request de sécurité Renovate, la porte applique un mode **progressif** : elle passe si la mise à jour retire au moins une faille sans en introduire de nouvelle, tandis que les vulnérabilités restantes sont tracées dans l'issue de dette de sécurité ;
- si aucun correctif n'existe ou si un risque doit être accepté temporairement, la décision revient à l'administrateur (qui peut déclarer une exception documentée).

### Surface 3 — L'environnement de construction (isoler l'exécution du code non fiable)

Installer des dépendances ou compiler un projet **exécute déjà du code** issu du dépôt ou de ses bibliothèques : scripts d'installation npm, scripts de compilation Rust (`build.rs`), plugins Gradle ou processeurs d'annotations Java. Une dépendance ou une Pull Request malveillante peut donc agir avant même que les tests ne démarrent.

| Risque | Réponse de la plateforme |
|---|---|
| **Exécution de code malveillant à la construction** | Exécution dans un **environnement isolé et éphémère** : aucun secret ni jeton d'administration, pas d'accès réseau hors miroir local, ressources bornées, destruction complète en fin de tâche. |
| **Compromission d'un outil d'analyse** | Chaque outil intégré est figé par son empreinte cryptographique et sa signature vérifiée, jamais par un simple numéro de version flottant. |
| **Falsification d'un verdict par le code analysé** | Le pipeline est imposé et signé par le contrôleur ; les outils et règles sont montés en lecture seule ; les analyses ne nécessitant pas de compilation relisent les sources dans un conteneur vierge. |

Comme les agents IA compilent et testent fréquemment pour mettre au point leurs correctifs, la construction n'est pas un événement rare : **l'isoler** est indispensable pour préserver l'automatisation sans exposer la plateforme.

### Surface 4 — L'assemblage et le déploiement

Assembler le code applicatif, les dépendances, l'image conteneur et les manifestes de déploiement peut faire apparaître des défauts qu'aucun élément ne présentait isolément.

| Risque | Exemples concrets | Contrôle associé |
|---|---|---|
| **Régression fonctionnelle** | Une montée de bibliothèque modifie un comportement métier ou casse une interface utilisateur | **Tests unitaires et de non-régression** (obligatoires, réparables par l'IA) ; **tests d'interface navigateur** optionnels par contrat |
| **Configuration de conteneur risquée** | Conteneur exécuté en `root`, image de base non figée, privilèges excessifs | Analyse statique du fichier de construction (`Dockerfile`) |
| **Manifeste de déploiement invalide** | Ressource Kubernetes mal formée ou non conforme aux schémas | Validation des manifestes avant déploiement |
| **Vulnérabilité de la couche système** | Faille dans une bibliothèque du système d'exploitation embarqué dans l'image (OpenSSL, glibc, runtime) | Analyse de l'image conteneur construite |
| **Échec au démarrage** | Variable de configuration manquante, port bloqué, erreur d'initialisation | **Préproduction éphémère** obligatoire, puis promotion de **la même image** (même empreinte `sha256:`) en production, avec **retour arrière automatique** si le démarrage échoue |
| **Faille visible uniquement à l'exécution** | Défaut d'en-tête HTTP, erreur de contrôle d'accès ou interaction exploitable entre composants démarrés | Test de sécurité dynamique sur l'application en fonctionnement (**DAST**) |

### Surface 5 — L'évolution dans le temps

Une application parfaitement saine au moment de sa mise en production peut devenir vulnérable dès le lendemain si une faille est découverte dans l'une de ses dépendances ou dans sa couche système.

Deux mécanismes complémentaires répondent à ce risque :
- **La veille continue** : Renovate propose automatiquement les nouvelles versions dès publication des correctifs, et le contrôleur réanalyse périodiquement les dépendances de la branche principale pour mettre à jour la dette de sécurité (et déclencher sans attendre un passage Renovate lorsqu'un correctif de dépendance indirecte est atteignable).
- **L'inventaire logiciel archivé (SBOM)** : conserver la liste normalisée des composants embarqués dans chaque image déployée permet de réévaluer ce qui tourne réellement en production face à une base de vulnérabilités actualisée, sans avoir à tout reconstruire.

---

## 4. Comprendre les types de contrôles et les notions pérennes

Les outils évoluent, mais les grandes familles de contrôles et les concepts sur lesquels ils reposent restent stables. Ce repère résume à quoi sert chaque discipline et ce qu'elle ne peut pas faire à elle seule.

| Contrôle | Ce qu'il vérifie | Moment d'exécution | Ce qu'il ne couvre pas |
|---|---|---|---|
| **Qualité de code / Linter** | Erreurs de programmation probables, défauts de typage, bugs idiomatiques, maintenabilité. | Avant exécution (sur code source ou compilé) | Failles de sécurité complexes liées aux flux de données ; vulnérabilités des bibliothèques tierces. |
| **SAST** (*Static Application Security Testing*) | Failles de sécurité écrites dans le code applicatif (injections, traversée de chemin, XSS, exécution dynamique…). | Avant exécution (analyse du code source ou bytecode) | Vulnérabilités des bibliothèques tierces ; erreurs de configuration réseau ou serveur visibles uniquement à l'exécution. |
| **Détection de secrets** | Présence en clair de mots de passe, jetons d'accès ou clés privées dans le code ou les commits. | Avant exécution (sur le diff ou le dépôt) | Failles de logique ou vulnérabilités de dépendances. |
| **SCA** (*Software Composition Analysis*) | Vulnérabilités connues (CVE), paquets malveillants et licences dans les bibliothèques tierces listées dans les fichiers de verrouillage (*lockfiles*). | Avant installation et compilation | Bugs ou failles écrits directement dans le code de l'application. |
| **SBOM** (*Software Bill of Materials*) | Produit un inventaire normalisé (formats CycloneDX ou SPDX) de tous les composants logiciels embarqués dans une application ou une image. | À la construction (archivé avec la version) | Ce n'est pas un verdict en soi : c'est la carte d'identité qui permet ensuite de réanalyser une version dans le temps. |
| **Contrôle d'infrastructure et d'image** | Bonnes pratiques de sécurité du `Dockerfile`, validité des manifestes Kubernetes et vulnérabilités des paquets système de l'image. | À la construction et avant déploiement | Comportement métier de l'application. |
| **Tests fonctionnels** (unitaires, non-régression, E2E) | Conformité du comportement applicatif et absence de régression après une mise à jour. | À la construction puis sur la préproduction | Failles de sécurité non testées explicitement. |
| **DAST** (*Dynamic Application Security Testing*) | Comportement de sécurité de l'application démarrée, testée de l'extérieur par de vraies requêtes (en-têtes, authentification, injections réelles). | Sur application démarrée (préproduction) | Chemins de code non atteints pendant le test ; origine précise dans le code source. |

### Pourquoi le SAST ne se résume pas à une recherche de mots-clés : l'analyse de teinte

Un piège courant consiste à bloquer systématiquement certains appels sensibles (`db.query`, `exec`, `readFile`, `innerHTML`). Or une application légitime utilise ces fonctions en permanence avec des valeurs fixes ou correctement filtrées.

L'**analyse de teinte** (*taint analysis*) est la technique de référence du SAST moderne : elle suit le parcours d'une donnée externe non fiable depuis sa **source** (par exemple un paramètre HTTP) jusqu'à un **puits sensible** (*sink*, comme une requête SQL), en vérifiant si un **assainisseur** (*sanitizer*, comme une requête paramétrée) neutralise le danger en chemin.

```mermaid
flowchart LR
    CONST["Donnée interne constante<br/>(ex. libellé fixe du code)"] --> SINK1["Appel sensible<br/>(SQL, fichier, commande)"]
    SINK1 --> OK1["Autorisé<br/>Aucun faux blocage"]

    SRC1["Entrée externe non fiable<br/>(Source : requête HTTP, formulaire)"] --> PROP["Propagation<br/>(variables, concaténation)"]
    PROP --> SINK2["Appel sensible sans protection<br/>(Puits / Sink)"]
    SINK2 --> KO["Bloqué : faille SAST avérée"]

    SRC2["Entrée externe non fiable<br/>(Source)"] --> SAN["Assainisseur / Sanitizer<br/>(requête paramétrée, échappement)"]
    SAN --> SINK3["Appel sensible protégé"]
    SINK3 --> OK2["Autorisé"]
```

C'est ce mécanisme qui permet d'éviter à la fois les **faux négatifs** (laisser passer une injection réelle) et les **faux positifs** (bloquer du code sain, ce qui paralyserait une chaîne automatisée).

### Quelques notions transversales utiles pour lire les verdicts

- **Faux positif / Faux négatif** : un *faux positif* signale à tort un problème sur du code sain ; un *faux négatif* laisse passer une faille réelle. Dans une plateforme agentique, les faux positifs sont particulièrement coûteux car ils déclenchent des réparations IA inutiles sur du code valide.
- **Atteignabilité (*reachability*)** : en SCA, capacité à vérifier si la fonction vulnérable d'une bibliothèque tierce est réellement appelée par l'application, afin de distinguer une faille exploitable d'une alerte théorique.
- **Comportement sûr en cas d'incident (*fail-closed* vs *fail-open*)** : un contrôle *fail-open* renvoie « vert » si l'analyseur plante ou ne parvient pas à lire un fichier ; une porte de sécurité doit être ***fail-closed*** et déclarer le contrôle indisponible plutôt que de valider par défaut.
- **Empreinte cryptographique (*digest* `sha256:`)** : identifiant unique calculé à partir du contenu exact d'une image conteneur. Promouvoir par empreinte (et non par étiquette comme `latest`) garantit que la production exécute exactement l'image validée en préproduction.
- **Licence libre / Domaine public (`CC0-1.0`) vs *source-available*** : une licence libre (permissive comme `MIT`/`Apache-2.0`, copyleft comme `LGPL`/`GPL`) ou le domaine public (`CC0-1.0`) garantit le droit d'utiliser, modifier et redistribuer le logiciel sans restriction commerciale ; une licence *source-available* rend le code source lisible mais impose des restrictions d'usage ou de redistribution.

> Pour le vocabulaire technique détaillé des analyseurs (AST, CST, modèle sémantique, SSA…), voir [`README.md`](README.md#3-vocabulaire-commun). Pour le vocabulaire propre à la plateforme MCA (préproduction éphémère, GitOps, mode dégradé, oMLX…), voir [`../../manuals/glossary.md`](../../manuals/glossary.md).

---

## 5. Couverture fonctionnelle actuelle de MCA

| Surface de risque | En place | En cours d'étude ou de mise en place | Non couvert |
|---|---|---|---|
| **1. Code source** | Porte qualité SonarQube ; contrôle déterministe de chaque diff (chemins autorisés, tests non neutralisés, dépendances intactes, détection basique de secrets sur le diff) | Remplacement de SonarQube par des analyseurs natifs par langage ; scanner de secrets dédié sur le dépôt ; garde anti-contournement des directives d'analyseur | SAST avec analyse de teinte complète sur l'ensemble des langages cibles (couverture graduée selon les outils libres disponibles) |
| **2. Dépendances tierces** | Porte SCA sur les fichiers de verrouillage (`osv-scanner`), mode progressif sur les PR de sécurité Renovate, escalade et gestion d'exceptions | Fonctionnement intégralement hors ligne de la base de vulnérabilités | Contrôle automatisé des licences des dépendances applicatives |
| **3. Environnement de construction** | Pipeline central imposé et signé (Ed25519) par le contrôleur ; installation sans scripts (`--ignore-scripts`) ; workers IA sans droit Kubernetes et isolés par règles réseau | Bac à sable de construction étendu ; épinglage par empreinte et vérification de signature des outils | — |
| **4. Assemblage et déploiement** | Tests unitaires et de non-régression réparables par l'IA ; tests d'interface et inspection IA optionnels par contrat ; préproduction éphémère ; promotion GitOps du même digest ; retour arrière automatique | Analyse des fichiers `Dockerfile` et des manifestes Kubernetes ; analyse de la couche système des images conteneurs | Tests de sécurité dynamiques sur application démarrée (DAST) |
| **5. Évolution dans le temps** | Propositions de mise à jour par Renovate ; réanalyse périodique (toutes les 6 h) des dépendances de `main` avec suivi de la dette de sécurité et relance ciblée sur faille indirecte | Archivage d'un inventaire SBOM pour chaque version produite | Réanalyse périodique de l'image conteneur réellement déployée en production (couche système et écart éventuel avec `main`) |

---

## 6. Les choix technologiques du projet et leurs raisons

MCA ne cherche pas à reproduire une chaîne cloud classique avec des services SaaS. Ses choix technologiques découlent directement de son objectif : livrer une plateforme **autonome, souveraine, légère et fiable** pour exécuter une boucle de maintenance automatisée.

### 6.1 Les principes directeurs qui gouvernent les contrôles

Ces cinq exigences expliquent pourquoi MCA écarte parfois des outils pourtant répandus sur le marché :

1. **Autonomie locale et exécution hors ligne.** Le code source, les secrets et les modèles d'IA restent sur la machine. Un contrôle qui dépend d'une API cloud ou d'un compte SaaS au moment du scan est exclu.
2. **Zéro faux blocage sur du code sain.** Dans une boucle automatisée avec IA, un analyseur bruyant bloque des correctifs de sécurité légitimes et conduit l'agent IA à modifier du code qui n'avait aucun défaut. Seule une liste fermée de règles à très haute confiance est bloquante ; les autres constats restent informatifs.
3. **Des outils pleinement libres (y compris domaine public `CC0-1.0`).** Toute licence libre est acceptée, copyleft compris (`GPL`, `LGPL`), ainsi que le domaine public (`CC0-1.0`, `MCA-411`, décision `22.1`) ; les licences *source-available* qui ajoutent d'autres contraintes d'usage ou de redistribution sont refusées (règle de gestion : [`business-rules.md`](../../manuals/administrator/business-rules.md), « Licences des outils intégrés à MCA »).
4. **Parité stricte entre la CI et l'agent IA (et contrôle automatisé en deux temps pour les langages compilés).** Tout contrôle sur code source susceptible de déclencher une réparation est rejoué localement par l'agent IA avec les mêmes binaires, règles et options qu'en CI, afin que le correctif soit vérifié avant publication. Pour les langages compilés (Java, Kotlin, Rust), la plateforme exécute automatiquement une seconde passe isolée après compilation (`MCA-411`, décision `23.1`) afin de préserver les outils du compilateur sans alourdir l'agent IA. Tous les résultats sont normalisés au format standard unique `SARIF` et publiés dans Forgejo.
5. **Priorité à la sécurité, sans compromettre la stabilité.** Un correctif de sécurité passe avant les autres Pull Requests et peut être promu en mode dégradé tracé lorsqu'il subsiste un défaut non critique toléré par le contrat (par exemple un défaut mineur de qualité ou d'interface après épuisement des tentatives IA). En revanche, **trois garde-fous ne cèdent jamais** : les tests unitaires doivent passer, aucune faille applicative critique ne doit être introduite et l'application doit démarrer sainement (sinon retour arrière automatique ; voir [`business-rules.md`](../../manuals/administrator/business-rules.md), règles R1 à R3).

### 6.2 Les grands choix d'architecture de la plateforme

| Choix retenu | Rôle dans MCA | Pourquoi ce choix |
|---|---|---|
| **Exécution locale sur Mac Apple Silicon + IA locale (`oMLX`)** | Héberge la plateforme complète et les modèles de langage utilisés par les agents de réparation et d'inspection. | Souveraineté totale (aucune fuite de code ni abonnement cloud) et mémoire unifiée bien adaptée à l'inférence locale de modèles de code. |
| **Socle 100 % Go** | Un seul langage pour le contrôleur, le pipeline central, la CLI d'installation, la console interactive et les contrôles qualité. | Typage fort, maintenance unifiée, compilation en binaires autonomes hors ligne et absence totale de scripts shell ou Python dispersés dans le dépôt. |
| **Micro-VMs (`apple/container` + `kiac`) et `K3s`** | Exécute un cluster Kubernetes complet en local sans Docker Desktop. | Isolation matérielle légère, démarrage rapide et accès aux mécanismes standards de Kubernetes (règles réseau `NetworkPolicies`, déploiements déclaratifs). |
| **Forgejo + Woodpecker CI (pipeline imposé) + Argo CD (GitOps)** | Forge Git et registre d'images, exécution CI pilotée par le contrôleur, déploiements synchronisés exclusivement depuis Git. | Briques open source sobres ; le contrôleur impose et signe le pipeline pour empêcher tout contournement, tandis que GitOps garantit la traçabilité et la réversibilité de chaque mise en production. |
| **Analyseurs natifs rapides + moteur SAST unifié (`Opengrep` hors Go, `gosec` en Go)** | Assure la qualité de code (`Biome`, `golangci-lint`, `Ruff`, `Clippy`, `Error Prone`, K2), le SAST (`Opengrep`, `gosec`), le SCA (`osv-scanner`) et la validation GitOps (`Helm`, `kustomize`, `Kubeconform`, `Trivy config`) dans une seule image CI Alpine unifiée (`18.1`, `19.1`, `20.1`, `21.1`). | Remplace SonarQube Community (lourd, sans suivi de flux, non rejouable par l'IA) par des binaires statiques hors ligne rapides, sans multiplier les moteurs SAST (`25.3`, `30.1`, `32.1`, `33.1`) et en garantissant la parité entre la CI et les workers IA. |

> Le détail complet des choix de plateforme figure dans [`../../vision.md`](../../vision.md) et [`../overview.md`](../overview.md) ; le détail des outils d'analyse évalués et retenus sur les six langages cibles (JS/TS, Go, Rust, Python, Java, Kotlin) figure dans [`README.md`](README.md) et ses trois fiches.
