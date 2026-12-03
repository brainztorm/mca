# Fonctionnement hors ligne de MCA GitOps et de MCA MCS par cache périodique : conception et arbitrage

Ce document propose l'architecture permettant de faire fonctionner MCA GitOps sans aucun accès Internet et MCA MCS de façon automatique en ne connectant la plateforme à Internet que brièvement (par exemple 5 minutes une fois par semaine), puis soumet au format d'arbitrage les choix de périmètre et d'outillage. Les faits et preuves sur le code existant sont dans `research.md`.

---

## 1. Architecture cible proposée

L'idée centrale consiste à **séparer complètement l'accès à Internet du fonctionnement automatique de la plateforme** :
- **MCA GitOps** n'utilise jamais Internet : ses règles, ses charts et ses contrôles résident intégralement dans le Forgejo local (sur un Mac ou entre deux Mac en réseau local).
- **MCA MCS** ne touche jamais Internet directement pendant la semaine : toute la chaîne (Renovate, CI, OSV, réparation IA, Kaniko, déploiement) lit exclusivement **trois caches locaux** présents dans le cluster, rafraîchis d'un seul geste lors de la courte fenêtre de connexion hebdomadaire.

```mermaid
flowchart LR
    subgraph Sync["Fenêtre en ligne (~5 min, ex. 1 fois / semaine)"]
        Internet["Internet<br/>(OSV, GitHub, registres de paquets)"] --> CmdSync["Commande / bouton<br/>Synchroniser le cache"]
    end

    subgraph Caches["Caches locaux dans la plateforme"]
        OSV1["Base OSV Renovate<br/>(osv-offline.zip sur PVC)"]
        OSV2["Base OSV Scanner & Contrôleur<br/>(all.zip par écosystème)"]
        PKG["Cache de paquets & images de base<br/>(NORA ou Verdaccio + Forgejo OCI)"]
    end

    CmdSync -->|Vérifie & remplace atomiquement| OSV1 & OSV2
    CmdSync -->|Pré-charge lockfiles + mises à jour candidates (.tgz)| PKG

    subgraph Semaine["Fonctionnement autonome hors ligne (7 j / 7, sans Internet)"]
        direction TB
        subgraph MCS["MCA MCS (automatique)"]
            Ren["Renovate"]
            CI["Woodpecker CI<br/>(osv-scanner --offline, npm ci, Kaniko)"]
            IA["Worker IA OpenHands + oMLX local"]
            Ctrl["mca-controller<br/>(scan prod, fusion, promotion)"]
        end
        subgraph GitOps["MCA GitOps (0 % Internet)"]
            Infra["Dépôt infra-gitops<br/>(charts inclus)"]
            Argo["Argo CD master / slave"]
        end
    end

    OSV1 --> Ren
    OSV2 --> CI & Ctrl
    PKG --> Ren & CI & IA
    Infra --> Argo
```

### Les quatre briques de la conception

1. **Brique 1 — MCA GitOps 100 % autonome (zéro Internet permanent)**
   - Embarquer dans `infra-gitops` les deux seuls charts Helm encore tirés sur Internet (`woodpecker` `3.7.1` et `sonarqube` `2025.1.0`), exactement comme `mca/governance` et `argocd-apps` y résident déjà.
   - Adapter `--verify` et `diagnose` pour qu'une coupure Internet ne soit plus traitée comme une panne lorsque le mode cache est actif ou lors d'un parcours GitOps.
   - **Effet** : sur un Mac isolé comme sur deux Mac reliés en réseau local, l'administration GitOps, les changements de règles, les contrôles `infra-check`, les redémarrages de Mac et les bascules master/slave fonctionnent **indéfiniment sans Internet**.

2. **Brique 2 — Double base locale de failles de sécurité (OSV)**
   - **Renovate** garde déjà sa base `osv-offline.zip` grâce à `MCA-142` / `MCA-162`. On adapte simplement `osv_db_refresh.py` pour qu'en mode hors ligne il n'attende pas 10 s un `github.com` coupé à chaque passage, et on aligne le seuil d'alerte (`OSV_DB_ALERT_HOURS`) sur la cadence choisie (par exemple **192 h = 8 jours** pour une synchronisation hebdomadaire).
   - **CI (`security`) et Contrôleur (`scan_production`)** partagent l'archive officielle `npm/all.zip` (~45 Mo) stockée sur le volume durable du contrôleur : `scan_production` la lit directement en Python, et l'étape CI `security` la récupère en une fraction de seconde auprès du contrôleur en HTTP interne avant de lancer `/osv-scanner scan source --offline --lockfile …`. Aucun appel à `api.osv.dev` pendant la semaine.

3. **Brique 3 — Cache local des dépendances et des images de base + fermeture réseau**
   - Un cache local de paquets dans le cluster sert les métadonnées et les archives `.tgz` à Renovate (`npmrc` + `registryUrls`, `fetchChangeLogs: "off"`), à la CI (`npm_config_registry`), à Kaniko et aux workers IA (`run_repair.py`), en mode `serve_stale` sans revalidation sortante hors synchronisation.
   - L'image de base des `Dockerfile` applicatifs (`node:20.12.2-bookworm-slim`, déjà présente dans `.local/offline-images/`) est poussée au Day-0 dans le registre OCI interne (`forgejo.local` ou NORA) et consommée par Kaniko via `--registry-map` / `--skip-default-registry-fallback`.
   - **Gain de sécurité majeur (`MCA-266`)** : hors fenêtre de synchronisation, `repair-internet-egress` et `ci-egress` sont fermés vers Internet. Même un paquet compromis exécuté pendant une réparation IA ne peut plus rien exfiltrer à l'extérieur.

4. **Brique 4 — La commande et le bouton « Synchroniser le cache » (pré-chargement actif)**
   - C'est la pièce maîtresse qui évite l'échec d'un simple proxy passif : lorsque l'administrateur branche Internet une fois par semaine et lance la synchronisation (`bin/platform_mca.sh sync` ou depuis la console), la plateforme :
     1. télécharge et vérifie atomiquement les deux bases de failles OSV (~125 Mo au total) ;
     2. pré-charge dans le cache local toutes les archives `.tgz` des `package-lock.json` actuels des projets surveillés (`main` et PR ouvertes) ;
     3. calcule à blanc les mises à jour candidates (patch, mineures groupées, majeures et correctifs OSV) des projets surveillés et **pré-télécharge toutes leurs métadonnées et archives `.tgz` directes et transitives** (~50 à 500 Mo) ;
     4. coupe la revalidation sortante, enregistre le reçu horodaté de synchronisation et lance immédiatement un `scan_production` pour ouvrir sans attendre les PR de sécurité de la semaine.
   - L'administrateur peut alors débrancher Internet dès la fin de la commande (2 à 5 minutes) : Renovate, la CI et l'IA traitent, réparent, rebasent et déploient les PR au fil de l'eau pendant toute la semaine.

---

## 2. Présentation fonctionnelle préalable à l'arbitrage

### 1. De quoi parle-t-on fonctionnellement ?
On parle de la capacité d'utiliser MCA au quotidien **sans connexion permanente à Internet** :
- côté **MCA GitOps**, administrer une ou deux plateformes (modifier une règle de gouvernance, vérifier et fusionner la PR d'administration, synchroniser le master et le slave sur un Mac ou deux Mac en réseau local) **sans jamais avoir besoin d'Internet** ;
- côté **MCA MCS**, brancher Internet **seulement quelques minutes par exemple une fois par semaine**, appuyer sur « Synchroniser le cache », débrancher Internet, et laisser MCA détecter les failles, ouvrir les PR de mise à jour, réparer le code cassé avec l'IA locale, tester et déployer en production automatiquement pendant toute la semaine.

### 2. Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?

**Problème A — MCA GitOps finit par échouer hors ligne malgré une gouvernance locale.**
- *Ce qui fonctionne déjà aujourd'hui :* les dépôts Git de gouvernance, la vérification CI `infra-check` et le tunnel réseau local entre deux Mac sont déjà 100 % locaux. Tant que le cache temporaire d'Argo CD est récent (moins de 24 h), une démonstration GitOps passe même sans Internet.
- *Ce que voit concrètement l'utilisateur quand le problème se produit :* les applications `woodpecker-app` et `sonarqube-app` passent en erreur de synchronisation dans Argo CD (`ComparisonError`), et le contrôle global de santé (`--verify`) échoue en rouge parce que sa sonde Internet vers npm ne répond pas.
- *Dans quel cas précis cela arrive :* lorsque le Mac travaille hors ligne depuis plus de 24 h, après un arrêt/redémarrage de la plateforme sans Internet, ou lorsqu'un administrateur modifie un réglage de Woodpecker ou de SonarQube dans le dépôt de gouvernance sans Internet.

**Problème B — MCA MCS s'arrête complètement dès qu'Internet est coupé (et déclenche une alerte au bout de 12 h).**
- *Ce qui fonctionne déjà aujourd'hui :* l'IA locale (oMLX), SonarQube, Forgejo, Argo CD et la base de failles de Renovate (`MCA-162`) survivent déjà à une brève coupure réseau.
- *Ce que voit concrètement l'utilisateur quand le problème se produit :* dès qu'Internet est coupé, **100 % des PR** (de sécurité comme de développeurs) sont bloquées dès la première minute à l'étape de scan de sécurité, l'installation des bibliothèques et la construction des images échouent, les réparations IA avortent faute de pouvoir installer les paquets, et au bout de 12 h la plateforme déclare Renovate en panne (`base de failles périmée`).
- *Dans quel cas précis cela arrive :* systématiquement dès que le Mac n'a pas d'accès Internet au moment exact où une PR passe dans la chaîne, même si les mises à jour ont été repérées plus tôt.

### 3. Quel problème veut-on résoudre ?
Obtenir une plateforme MCA capable de vivre **en vase clos** :
- **MCA GitOps** fonctionne **100 % du temps sans Internet**, sans limite de durée ;
- **MCA MCS** dispose d'un geste clair **« Synchroniser le cache »** (quelques minutes en ligne, par exemple une fois par semaine), affiche clairement dans la console et les contrôles l'âge de son cache (*« Synchronisé il y a 3 jours — autonome pour encore 5 jours »*), et exécute toute sa boucle automatique (Renovate, scan de failles, réparations IA, build, déploiement, et PR de développeurs sans nouvelle bibliothèque) **sans Internet le reste de la semaine**. L'installation initiale d'une plateforme neuve continue, elle, de se faire avec Internet.

### 4. Quelles sont, fonctionnellement, les réponses proposées ?

Deux choix complémentaires vous sont soumis (le second recoupe directement le ticket ouvert `MCA-368` sur le gestionnaire d'artefacts afin de trancher une seule fois de façon cohérente) :

- **Sur l'ampleur du mode hors ligne (Question 1) :**
  - **1.1 (recommandé) — MCA GitOps 0 % Internet + MCA MCS par synchronisation hebdomadaire du cache (installation initiale en ligne conservée) :** répond exactement au besoin exprimé, ferme l'accès Internet des réparations IA en cours de semaine, sans alourdir l'installation d'un Mac neuf.
  - **1.2 — Uniquement MCA GitOps 0 % Internet (MCA MCS reste connecté comme aujourd'hui) :** corrige en très peu d'effort les deux adhérences de MCA GitOps, mais laisse MCA MCS dépendant d'Internet à chaque PR.
  - **1.3 — Tout hors ligne, y compris l'installation et la recréation complète d'un cluster sans Internet :** ajoute à 1.1 un registre d'images sur le Mac hôte pour installer un cluster de zéro Wi-Fi coupé ; beaucoup plus lourd pour un geste qui ne sert qu'une fois (règle R12).
  - **1.4 — Ne rien changer pour l'instant :** conserver le fonctionnement en ligne actuel.

- **Sur le logiciel de cache de paquets dans le cluster, si 1.1 ou 1.3 est retenu (Question 2, liée à `MCA-368`) :**
  - **2.1 (recommandé) — NORA (léger, multi-langages : npm, Python, Maven, Go, images…) :** un seul petit programme (~15 Mo de mémoire), déjà doté d'une commande de pré-chargement de lockfile et cohérent avec la recommandation d'essai d'`MCA-368` (« pas JS only », philosophie Forgejo vs GitLab), mais projet jeune (2026).
  - **2.2 — Verdaccio (très éprouvé, mais JavaScript / npm uniquement) :** outil mûr et très connu, léger (~100 à 200 Mo de mémoire), sans surprise pour les démonstrations actuelles de MCA MCS (toutes en Node/npm), mais limité à npm si vous ajoutez Python ou Java plus tard.
  - **2.3 — Pulp 3 (éprouvé et multi-langages, mais plus lourd) :** projet Red Hat ancien avec PostgreSQL et plusieurs services ; plus lourd en mémoire sur le nœud de 16 Gio.

---

## 3. Arbitrage détaillé

### Situation actuelle
- **MCA GitOps** : 3 Applications Argo CD (`woodpecker-app`, `woodpecker-mca-agent-app`, `sonarqube-app`) référencent encore `https://woodpecker-ci.org/` et `https://SonarSource.github.io/helm-chart-sonarqube` (`code/gitops/infra-gitops/argocd-apps/templates/`), et `--verify` échoue si `https://registry.npmjs.org/vary` ne répond pas (`bin/mca-init-day0-kiac_mca.sh:5487`).
- **MCA MCS** : seule la base OSV de Renovate est gardée localement (`osv_db_refresh.py`, alerte à 12 h). La porte OSV de la CI (`code/mca_core.py:706`), le scan de production (`code/mca_controller.py:2396`), Renovate npm, les `npm ci` (CI, Kaniko, worker IA) et le `FROM` de Kaniko (`code/demo-app/Dockerfile:1`) exigent Internet en direct.

### Question 1 — Quel périmètre de fonctionnement hors ligne retenez-vous pour MCA ?
C'est à vous de décider : ce choix engage l'architecture de la chaîne MCS, la sécurité réseau des workers IA, le parcours d'exploitation hebdomadaire de l'administrateur et l'effort de réalisation (preuve de concept, règle n° 4).

| Option | Ce qui se passe | Pour les développeurs | Pour l'administrateur | Pour les applications dans la chaîne | Coût et réversibilité |
|---|---|---|---|---|---|
| **1.1 — GitOps 0 % Internet + MCS par cache hebdomadaire (recommandé)** | GitOps devient 100 % local. MCS reçoit une commande/bouton `sync` (2–5 min en ligne, ex. 1 fois/semaine) qui pré-charge les bases OSV et les paquets actuels + candidats ; le reste du temps, MCS tourne sans Internet et les workers IA n'ont plus de sortie Internet. | Peuvent ouvrir et fusionner leurs PR toute la semaine hors ligne tant qu'ils n'ajoutent pas une bibliothèque jamais vue ; les PR de sécurité ne ferment plus et passent toute la semaine. | 1 geste de synchronisation par semaine (~5 min avec Internet) ; âge du cache affiché dans la console, `--verify` et `diagnose` (seuil réglable, ex. 8 jours) ; installation initiale du Mac toujours faite avec Internet. | Mises à jour de sécurité découvertes à la synchro, puis réparées par l'IA, testées et déployées toute la semaine sans Internet ; isolation réseau renforcée pendant les réparations. | Chantier moyen (~4 à 6 lots : GitOps local, OSV local CI+contrôleur, cache paquets + Kaniko, commande `sync`, recette Wi-Fi coupé). Totalement réversible par réglage. |
| **1.2 — GitOps 0 % Internet uniquement** | Les charts de Woodpecker et SonarQube sont embarqués localement dans `infra-gitops` et les sondes s'adaptent aux parcours GitOps. Rien ne change dans MCS. | Rien ne change : toute PR applicative exige Internet. | Peut administrer et démontrer MCA GitOps sur 1 ou 2 Mac sans jamais avoir Internet. Pour MCA MCS, Internet reste requis en permanence. | Même comportement qu'aujourd'hui (MCS s'arrête sans Internet). | Très faible (~1 lot). Totalement réversible. |
| **1.3 — Tout hors ligne, installation initiale de zéro comprise** | Tout 1.1, plus un registre d'images local sur le Mac hôte et l'empaquetage hors ligne complet pour `kiac create cluster` et `setup_mca.sh` sans Wi-Fi. | Identique à 1.1. | Peut même détruire et réinstaller un cluster complet en avion ou en salle blanche à partir d'un dossier pré-préparé ; un composant supplémentaire à gérer sur le Mac hôte. | Identique à 1.1. | Élevé (ajoute 2 à 3 lots complexes liés à `kiac` et aux outils macOS, pour un geste d'installation unique selon R12). Réversible. |
| **1.4 — Ne rien changer maintenant** | Le fonctionnement actuel en ligne est conservé ; l'étude reste consignée dans `MCA-72`. | Identique à aujourd'hui. | Aucun service ni geste de synchronisation à gérer ; Internet requis pour MCS et au-delà de 24 h pour GitOps. | Identique à aujourd'hui. | Coût nul. Sans objet. |

### Question 2 — Si vous retenez le cache MCS (1.1 ou 1.3), quel gestionnaire de cache de paquets choisissez-vous (en lien avec `MCA-368`) ?
C'est à vous de décider : compromis entre maturité immédiate (npm seul) et ouverture multi-langages (philosophie d'`MCA-368`, ressources mémoire du Mac).

| Option | Ce qui se passe | Pour les développeurs | Pour l'administrateur | Pour les applications dans la chaîne | Coût et réversibilité |
|---|---|---|---|---|---|
| **2.1 — NORA (multi-langages, très léger — recommandé avec essai)** | Un seul petit service dans le cluster (~15 Mo de mémoire au repos), couvrant npm, Python/PyPI, Maven, Go, Cargo et images OCI, avec pré-chargement natif de lockfile. Tranche simultanément `MCA-368` (option 2). | Transparent pour npm aujourd'hui, et prêt le jour où un projet Python, Java ou Go est ajouté à MCA. | Empreinte mémoire négligeable sur le worker de 16 Gio ; un seul outil à surveiller. Risque identifié : projet jeune (janvier 2026), d'où validation sur critères lors du premier lot, avec repli prévu vers 2.2 si un blocage npm apparaissait. | Dépendances servies localement en quelques millisecondes ; sortie Internet des réparations fermée. | Intégré au chantier 1.1 ; réversible (le contrat entre MCA et le cache se résume à une URL de registre standard). |
| **2.2 — Verdaccio (spécialisé npm, très éprouvé)** | Service Node léger et très mûr dédié à npm uniquement. `MCA-368` (multi-langages) reste remis à plus tard. | Transparent pour tous les projets Node/npm ; ne couvre ni Python ni Maven ni Go. | ~150 Mo de mémoire ; comportement hors ligne connu de longue date, aucun risque de jeunesse logicielle pour les démonstrations actuelles. | Identique à 2.1 pour les applications Node/npm actuelles. | Légèrement plus simple que 2.1 (pré-chargement des `.tgz` écrit par un petit script de MCA), mais à remplacer le jour où un second langage arrive. |
| **2.3 — Pulp 3 (multi-langages établi, avec PostgreSQL)** | Déploiement de Pulp et d'une base PostgreSQL dédiée dans le cluster. | Couvre Python, Maven, images, RPM ; support pull-through npm moins documenté à vérifier en premier. | Plusieurs processus + PostgreSQL à faire tourner en plus de SonarQube et Renovate sur le worker de 16 Gio : risque de pression mémoire. | Identique à 2.1 si le module npm est validé. | Plus lourd à intégrer et à exploiter sur un seul Mac de 32 Go. |

### Si l'utilisateur ne décide pas
Rien n'est modifié dans le code ni sur la plateforme (`1.4`) : `MCA-72` et `MCA-368` restent dans `issues/future/` avec leur étude et leur conception prêtes, MCA MCS continue d'exiger Internet lors du passage des PR, et MCA GitOps garde ses deux charts Helm externes.

### Recommandation
1. **Option 1.1** sur le périmètre : rendre **MCA GitOps immédiatement 100 % sans Internet** (c'est très léger et supprime un vrai piège caché de démonstration) et doter **MCA MCS d'un cache à synchronisation hebdomadaire active**, sans complexifier l'installation initiale d'un Mac neuf (fidèle à la règle R12 et à la règle n° 4 de preuve de concept).
2. **Option 2.1 (NORA, avec repli immédiat sur 2.2 Verdaccio si un écart protocolaire npm est constaté au banc d'essai)** : cela résout d'une seule pierre `MCA-72` et `MCA-368` avec une empreinte mémoire minimale (~15 Mo) et sans enfermer MCA dans le seul langage JavaScript.

Une recommandation n'est jamais une décision approuvée. Conformément aux règles n° 1 et n° 3 d'`AGENTS.md`, aucune planification d'exécution (`plan.md` / `supervision.md`) ni aucune modification de code ne sera engagée avant votre décision.

### Tâches bloquées et tâches qui peuvent avancer
- **Bloquées par votre décision** : la rédaction du plan détaillé (`plan.md` et `supervision.md`) et toute mise en œuvre d'`MCA-72` (et d'`MCA-368` pour la Question 2).
- **Peuvent avancer indépendamment** : tous les autres tickets en cours (notamment `MCA-376`). À noter que la Brique 1 (embarquer les charts Woodpecker et SonarQube dans `infra-gitops` pour rendre MCA GitOps 100 % hors ligne) est totalement indépendante du choix du cache MCS et pourra constituer un tout premier lot autonome et rapide si vous retenez `1.1` ou `1.2`.

### Détails techniques pour l'agent (référence pour la future planification après arbitrage)
- **Brique 1 (MCA GitOps)** : télécharger les archives `woodpecker-3.7.1.tgz` et `sonarqube-2025.1.0.tgz` dans le script 1 (`bin/offline_images_download_script_kiac_mca.sh`), les extraire sous `code/gitops/infra-gitops/charts/woodpecker` et `code/gitops/infra-gitops/charts/sonarqube` (ou les pousser en OCI dans `forgejo.local` au Day-0), remplacer `repoURL: 'https://woodpecker-ci.org/'` et `repoURL: 'https://SonarSource.github.io/helm-chart-sonarqube'` dans `code/gitops/infra-gitops/argocd-apps/templates/{woodpecker-app,woodpecker-mca-agent-app,sonarqube-app}.yaml` par la source `governance.repoURL` (`path: charts/...`), et étendre `render_infra_check_pipeline` (`code/mca_core.py:1408`).
- **Brique 2 (OSV)** : ajouter sur le PVC du contrôleur `/var/lib/mca/osv-db/osv-scalibr/npm/all.zip` rafraîchi atomiquement lors de `sync` depuis `https://osv-vulnerabilities.storage.googleapis.com/npm/all.zip` ; exposer un endpoint interne authentifié `GET /api/internal/osv-db/npm/all.zip` sur `mca-controller` ; dans `code/mca_core.py:706,852`, télécharger cette archive dans `/tmp/osv-cache/osv-scalibr/npm/all.zip` puis lancer `/osv-scanner scan source --offline --lockfile …` avec `OSV_SCANNER_LOCAL_DB_CACHE_DIRECTORY=/tmp/osv-cache` ; dans `code/mca_controller.py:2379`, évaluer `package-lock.json` contre cette base locale (ou binaire `osv-scanner` / index JSON) ; dans `osv_db_refresh.py`, respecter un mode `OSV_OFFLINE_MODE=1` qui saute l'appel `latest_version()` hors `sync` et règle `OSV_DB_ALERT_HOURS=192`.
- **Brique 3 (Paquets, Kaniko & NetworkPolicies)** : déployer NORA (ou Verdaccio) sur PVC dédié dans `mca-system` ; pousser `docker.io/library/node:20.12.2-bookworm-slim` vers `forgejo.local/ci-admin/node:20.12.2-bookworm-slim` au Day-0 et passer `--registry-map="index.docker.io/library=forgejo.local/ci-admin"` + `--skip-default-registry-fallback` à Kaniko (`code/mca_core.py:742`) ainsi que `NPM_CONFIG_REGISTRY` dans l'environnement de build ; injecter `NPM_CONFIG_REGISTRY` dans `install`, `run_repair.py` et `npmrc` + `packageRules[].registryUrls` + `fetchChangeLogs: "off"` dans `render_renovate_config` (`bin/mca-init-day0-kiac_mca.sh:3839`) ; restreindre `repair-internet-egress` et `ci-egress` (`code/gitops/infra-gitops/mca/governance/templates/networkpolicies.yaml`) au seul service de cache interne lorsque le mode cache est actif.
- **Brique 4 (Synchronisation active & contrôles)** : sous-commande `bin/platform_mca.sh sync` ouvrant temporairement l'accès amont du cache (ou job dédié `mca-cache-sync` ayant seul la NetworkPolicy d'egress Internet), rafraîchissant `osv-offline.zip` + `npm/all.zip`, pré-chargeant les tarballs des lockfiles de tous les projets actifs + les tarballs résolus d'une passe Renovate `dryRun=full` / résolution des cibles OSV et `npm outdated`, enregistrant `.local/state/cache-sync.json` + ConfigMap, puis déclenchant `/api/admin/scan-now` ; adapter `--verify` (`bin/mca-init-day0-kiac_mca.sh:5486`) et `diagnose` (`code/mca/tools/diagnostic_helper.py:1084`) pour contrôler la santé du cache local et l'âge du dernier `sync`.
