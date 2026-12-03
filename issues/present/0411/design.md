# MCA-411 — Conception : pistes d'allègement, étude de marché qualité et arbitrages

Ce document rassemble les pistes d'allègement et d'accélération issues des mesures de `research.md` et l'ensemble des décisions actées (questions 1 à 15) qui cadrent les spécifications d'implémentation (`plan.md` et `supervision.md`), sans engager aucune implémentation avant accord explicite (règles n° 1 et n° 3 d'`AGENTS.md`).

---

## 1. Capacités à préserver pour la démonstration MCO/MCS (socle non négociable)

En cohérence avec `docs/vision.md` et la règle n° 4 (MCA est une preuve de concept destinée à démontrer le concept MCO/MCS, puis à être exploitée via `infra-gitops`), toute simplification doit préserver :

1. **Détection et proposition automatique des mises à jour** : Renovate + base OSV locale (`mca-osv-refresh`).
2. **Pipeline central imposé par le contrôleur (requête Woodpecker signée Ed25519)** : impossible pour une PR applicative de contourner les garde-fous (`mca-ci-step`, protection de branche `main` avec statut `mca/validated`).
3. **Porte sécurité dépendances (OSV)** : blocage des CVE connues, priorité `security-first`, exception administrateur (`allowed_vulnerabilities`) et traçabilité de la dette.
4. **Tests applicatifs + réparation automatique par IA locale (OpenHands + oMLX)** : diagnostic déterministe, périmètre modifiable borné, rejeu local dans le worker, escalade au plafond de tentatives.
5. **Contrôle statique de code sur PR** (voir l'étude de marché `docs/architecture/options/static-analysis-market-study.md` sur la branche `mca-411-alleger-et-accelerer`) : capacité à démontrer qu'un bug ou une faille de code est bloqué sur PR en CI standard et réparable par l'IA, sans serveur permanent.
6. **Immuabilité et GitOps complet** : image construite par Kaniko (digest immuable), préproduction Argo CD vérifiée, fusion fast-forward par `mca-controller`, promotion du **même digest** en production, et retour arrière automatique si la prod ne démarre pas.
7. **Exploitation GitOps et compatibilité multi-architectures** : dépôt `infra-gitops` contrôlé, isolation réseau des workers (`NetworkPolicy`), contrôle préflight (`--verify`), et compatibilité **`linux/arm64` + `linux/amd64`** (serveur x86 `miniserver`).

---

## 2. Synthèse de l'étude de marché et des revues (analyse statique, couverture et compléments MCS)

L'étude de marché complète demandée par l'utilisateur (cadrée par les décisions `6.1`, `7.1` + compatibilité x86 `miniserver`, `8.1`) est publiée dans **`docs/architecture/options/static-analysis-market-study.md`** (sur la branche `mca-411-alleger-et-accelerer`). Trois revues indépendantes (consignées dans `comments.md` et `reviews.md`) ont ensuite complété cette étude puis audité la première version des spécifications.

Architecture retenue (données vérifiées le 03/12/2026) :

- **Retrait complet de SonarQube (`1.1`)** : au-delà de ses **2 897 MiB de RAM au repos (81,3 %)** et **81 s de démarrage**, SonarQube Community Build n'offre ni analyse de PR native, ni analyse de flux/taint SAST, n'est pas rejouable en local par le worker IA, et son analyseur **SonarJS 10.20** embarqué dans la 25.1 est sous licence **SSALv1** (excluant l'interprétation des diagnostics par une IA externe comme oMLX). Retrait après qualification (lot L0), preuve de bascule/retour arrière (lot L7) et arrêt explicite des charges existantes sans suppression automatique des PVC (lot L8b).
- **Remplacement léger qualifié en lot L0 (dans Apple `container`, `arm64` + `amd64`, réseau coupé prouvé)** :
  - **Biome** (`v2.6.10`, Rust, MIT/Apache-2.0) pour les **bugs JS/TS** (y compris `useIsNan` pour le cas de recette `title === NaN`), avec une liste courte de règles stables bloquantes (hors `nursery`, style et formatage) ;
  - **Bearer CLI** (`v2.1.3`, Go, ELv2) pour le **SAST** (en embarquant et épinglant le paquet de règles hors ligne `v0.48.4` à éprouver sans Internet), avec **Opengrep v2** (`v2.1.0`, OCaml 5 sans Python, LGPL-2.1, taint inter-fichiers) comme repli qualifié soumis à arbitrage utilisateur si Bearer échoue en L0 ;
  - **Lecture de couverture LCOV directement en Go dans `mca-ci-step`** (sans serveur et sans `octocov`, qui ne commente nativement que sur GitHub), découplée du SAST, avec mesure initiale unique à l'inscription puis réutilisation du rapport de PR fusionnée (`2.1`).
- **Sécurité et intégrité de la chaîne** : analyse statique standard en CI (`10.1`, sans mécanique différentielle custom) exécutée **après `security-gate` et avant `install`/`regression`** sur les fichiers suivis du SHA candidat en lecture seule avec une configuration imposée par la plateforme ; transmission directe du rapport authentifié au contrôleur avant exécution du code candidat ; verrouillage des directives de contournement (`// NOSONAR`, `biome-ignore`, `bearer:disable`, `bearer.ignore`, `nosemgrep`, `nosem`, `trivy:ignore`) pour les PR humaines et les patches IA (en distinguant une directive réelle d'une chaîne littérale) ; rattachement du verdict au numéro de pipeline et à l'empreinte des moteurs/règles/périmètre ; escalade à l'administrateur pour les failles de code graves sur une mise à jour de sécurité (`11.1`).
- **Abandon de la bascule de modules depuis la console (`9`)** : pas de framework de modules ni de bascule console dédiée ; le contrat par projet existant dans `config/projects.yaml` suffit.
- **Compléments rapides intégrés en CI standard (`12.1`)** :
  - **Trivy** (`v0.77.0`, Go, Apache-2.0, GitHub Releases `aquasecurity/trivy`, strictement épinglé par SHA-256 et provenance vérifiée suite à `CVE-2026-33634`, sans jamais appeler `get.trivy.dev`) pour `trivy config` (`Dockerfile` applicatif et manifestes GitOps rendus, zéro `trivy-db`) et la génération d'un **SBOM CycloneDX** informatif (inventaire sources/dépendances) archivé en preuve ;
  - **Kubeconform** (Go, Apache-2.0, version et SHA-256 figés en L0) pour la validation stricte (`-strict -summary`) des schémas OpenAPI/CRD des manifestes Kubernetes/Helm rendus dans `infra-check` et `apps-gitops-validate` avant Argo CD ;
  - **Hors périmètre MCA-411** : le scan des CVE OS/runtime de l'image produite (`trivy image`, `12.2`, base `trivy-db` ~1,6 Go + PVC cache) est porté par **MCA-413** (`future/`) ; **Gitleaks** (en maintenance) et les opérateurs permanents (`Trivy Operator`, `Kubescape`) sont écartés.
- **Document de référence sécurité dédié** : création de **`docs/architecture/security.md`** exposant précisément les 4 couches de sécurité, ce qui est couvert vs non couvert (avec renvoi explicite vers MCA-413), le fonctionnement concret dans MCA et les choix d'architecture/outils retenus.

---

## 3. Catalogue complet des pistes d'allègement et d'accélération (plateforme + outils de dev)

### Axe A — Validation Go locale (`mca-check` et tests unitaires)

| # | Piste | Effet attendu | Effort | Effet sur les tests | Réversibilité |
|---|---|---|---|---|---|
| **A1** | **Accélérer `internal/platform/ops` (98,8 % du temps de `go test`)** : injecter une interface `Runner` (comme `day0`), isoler l'environnement et les ressources partagées au lieu de muter `PATH` via `t.Setenv` + scripts `/bin/sh` sur disque, et activer `t.Parallel()` | Réduction majeure du temps de `mca-check --all` (aujourd'hui ~135–151 s, dont 142,75 s dans ce seul paquet) | Moyen (lot dédié L1a) | **Aucun retrait de couverture** : mêmes scénarios exécutés en mémoire en parallèle | Totale |
| **A2** | **Exploiter `mca-check --only` (mode incrémental auto déjà codé)** dans les procédures quotidiennes (en gardant `--all` avant fusion) | Validation ciblée pendant le dev très rapide (`0,16 s` à quelques secondes `[Mesuré]`) | Très faible | Aucun (le contrôle complet reste exigé avant fusion) | Totale |

### Axe B — Cycle court de développement et redéploiement (`mca-build`, `offline-images`, `day0`)

| # | Piste | Effet attendu | Effort | Effet sur les tests | Réversibilité |
|---|---|---|---|---|---|
| **B1** | **Corriger le cycle court et unifier le rechargement multi-rôles** (`mca-platform day0 --reload <role>`, alias `--reload-controller` conservé) : compile la cible utile, construit 1 image, met à jour son archive, la charge dans `kiac`, publie `values-published.yaml` par simple commit GitOps dans `infra-gitops` (respectant `selfHeal: true`, sans détruire/recréer le dépôt) et vérifie l'effet selon le rôle | Remplace 5–6 commandes manuelles, corrige le piège `src-<hash>` et débloque le cycle court pour tous les rôles Go | Moyen | Laisse l'alignement `infra-gitops` propre | Totale (outil de dev) |
| **B2** | **Supprimer les redondances de `offline-images --only` et `day0 --reload`** : mise à jour incrémentale cohérente de `SHA256SUMS` (recalcul de toutes les entrées modifiées dont `images.txt`, `versions.lock`, `offline-resources.tar.gz` et `.tar`, retrait des obsolètes, conservation des autres sans triple hachage complet), ne plus arrêter le builder Apple `container` à chaque cycle court | Élimine des temps morts inutiles et le démarrage à froid du builder à chaque itération | Faible | Préserve l'intégrité du cache vérifiée par `offline-images --check` | Totale |
| **B3** | **Paralléliser `mca-build`** (worker pool borné, publication atomique et triée de `MANIFEST.sha256`, respect de `GOMODCACHE` externe) tout en conservant les filtres existants (`-cmds`, `-targets`) et les 3 cibles par défaut (`darwin/arm64`, `linux/arm64`, `linux/amd64` pour `miniserver`) | Reconstructions nettement plus rapides sans jamais casser la cible x86 `miniserver` ni les clones de supervision | Faible | Aucun (`linux/amd64` reste un citoyen de premier rang) | Totale |
| **B4** | **Accélérer `day0 --verify` complet** (`70,67 s` `[Mesuré]`) sans multiplier les options CLI : (1) **paralléliser** les 3 sondes K8s indépendantes (`testRegistryPull`, `verifyNetworkIsolation`, `PreflightLLM`) en préservant l'ordre de sortie et les codes `0`, `1`, `3` (R13) ; (2) dans `storeMatchesArchive`, comparer le digest du manifeste de la bonne plateforme sans exporter ~2,1 Go vers `/tmp` si le magasin l'expose de façon fiable (sinon garder le repli) ; horodater les jalons `MCA_JALONS` | Réduction nette de la durée du `--verify` complet sans doubler la surface CLI ni affaiblir le contrôle | Faible à moyen | Le mode complet conserve 100 % des contrôles | Totale |

### Axe C — Empreinte plateforme inutile ou allégeable

| # | Piste | Effet attendu | Effort | Effet sur les tests | Réversibilité |
|---|---|---|---|---|---|
| **C1** | **Image navigateur `local/mca-worker-ui` (décision `3.4`)** : garder les 3 navigateurs officiels (Chromium + Firefox + WebKit) préparés par défaut (R4 intacte) et aligner `playwright-core` entre `@playwright/test` (`1.64.0`) et `@playwright/mcp` (`1.64.0-alpha`) pour supprimer uniquement le **second Chromium en double** (avec contrôle réel des 3 navigateurs et repli documenté si `@playwright/mcp` casse) | Supprime la duplication de Chromium dans l'image sans rien perdre | Faible | Aucun retrait de capacité UI | Totale |
| **C2** | **Supprimer l'agent Woodpecker générique redondant (`woodpecker/woodpecker-agent-0`)** et retirer le PVC orphelin `woodpecker/maven-cache` (5 Gi `Pending`, retrait explicitement autorisé : décision `15.2`) | -1 pod, arrêt/démarrage et diagnostic plus propres | Très faible | Aucun (tous les pipelines MCA tournent sur `mca-ci/woodpecker-mca-agent-0`) | Totale (hors suppression PVC) |
| **C3** | **Désactiver `argocd-dex-server` et `argocd-notifications-controller`** dans `RenderArgoCDValues()` (avec commande `helm upgrade` documentée pour banc existant) | -2 pods permanents, -44 MiB RAM, -30 Mo d'image | Très faible | Aucun (ni Dex ni notifications utilisés par MCA) | Immédiate |
| **C4** | **Ne pas injecter dans les nœuds K3s les images de base de build** (`renovate`, `python`, base navigateur) qui ne tournent jamais telles quelles en pod (tout en les gardant dans le kit de build) | Moins de données injectées dans les VM au Day-0 | Faible | Aucun à l'exécution cluster | Totale |
| **C5** | **Nettoyer `.local/test-tmp/`** (et purger automatiquement les répertoires temporaires obsolètes comme `mca-256-go-build`, 3,6 Go) | Récupération immédiate de 3,6 Go sur le disque local | Trivial | Aucun | Immédiate |

### Axe D — Chaîne CI, remise à zéro et ergonomie des tests end-to-end

| # | Piste | Effet attendu | Effort | Effet sur les tests | Réversibilité |
|---|---|---|---|---|---|
| **D1** | **Ajouter `--watch` à `mca-platform projects test-pr`** : suivre automatiquement la PR (y compris les relances de réparation IA changeant le SHA ou le pipeline) jusqu'à l'issue terminale avec délai, code retour et durée mesurée | Supprime les allers-retours manuels entre Forgejo, Woodpecker et `kubectl` | Faible à moyen | Améliore nettement la reproductibilité et la lisibilité des essais réels | Totale |
| **D2** | **Réduire les exécutions redondantes dans le pipeline Woodpecker** (`code/internal/core/pipelines.go`) : une seule étape `quality-gate` avant `install`, suppression de la double exécution de tests dans `regression` après preuve d'équivalence `demo-app`, et suppression des étapes `sonar-main` / `coverage-main` post-fusion (L5) | Moins de créations de pods K8s par PR et sur `main`, moins d'I/O sur `local-path` | Moyen | Conserve tous les verdicts et preuves | Totale |
| **D3** | **Optimisation des périodes de scrutation** : conservées en l'état par défaut (les réglages `CONTROLLER_POLL_SECONDS`, etc. sont déjà paramétrables dans `values-published.yaml`, sans sur-ingénierie supplémentaire) | Pas de dérive de stabilité en recette | Nul | Aucun | Immédiate |
| **D4** | **Corriger R15 puis accélérer l'unique remise à zéro (`mca-platform reset acceptance` / `platform stop-and-reset`) en Go tout en protégeant l'espace disque Mac (`fstrim`) — décision `4.2`** : corriger d'abord R15 (`recetteDir`, messages `reset reset` → `reset acceptance`, ordre `preuvesSupprimer` avant `recetteVerifierVierge`, filtrage strict liste fermée, pagination complète, propagation d'erreurs), mesurer une référence propre en mode séquentiel, puis paralléliser les opérations indépendantes et `RunTrimNodes` en Go (`errgroup`, une seule passe de trim par nœud) | Remise à zéro fiable, conforme à R15 et nettement plus rapide sans laisser gonfler les disques virtuels Apple `container` | Moyen | Conserve un seul geste fiable et conforme à R15 | Totale |

---

## 4. Critères mesurables de vérification des gains (comparaison avant / après)

Conformément à la consigne de l'utilisateur du 2026-12-03, aucun seuil chiffré arbitraire n'est imposé a priori : chaque chantier retenu sera évalué factuellement en comparant les mesures **après** à la référence mesurée le 2026-12-03 (`commit 7f21cdb`, ou référence L2 post-correctif R15 pour `reset acceptance`) avec les mêmes commandes, états, périmètres et caches :

| Indicateur | Référence mesurée (`7f21cdb`) | Commande de mesure |
|---|---|---|
| **RAM pods cluster au repos** | **3 564 MiB** `[Mesuré]` (dont SonarQube + PG : 2 897 MiB) | `kubectl top pods -A` |
| **Taille `.local/offline-images/`** | **5,8 Go** `[Mesuré]` (dont UI : 2,315 Go, Sonar : 1,115 Go) | `du -sh .local/offline-images` |
| **Démarrage service le plus lent (`PodScheduled → Ready`)** | **81 s** (SonarQube) ; autres services ≤ **15 s** `[Mesuré]` | Horodatages conditions pods K8s |
| **Durée `mca-check --all`** | **135–151 s** `[Mesuré]` (dont `internal/platform/ops` : 142,75 s) | Chrono `mca-check --all` |
| **Durée `day0 --verify`** | **70,67 s** `[Mesuré]` | Chrono `MCA_JALONS=1 mca-platform day0 --verify` |
| **Cycle modif Go → actif sur cluster** | **5–6 commandes manuelles** (à chronométrer de bout en bout) | Chrono `mca-platform day0 --reload <role>` |
| **Durée `mca-platform reset acceptance`** | Référence à mesurer en L2 (R15 corrigé, encore séquentiel) puis après parallélisation | Chrono `MCA_JALONS=1 CONFIRM_RECETTE=1 mca-platform reset acceptance` |
| **Verdict PR nominale `demo-app`** | Référence PR avant bascule puis après bascule (et mesure séparée de `--watch`) | Chrono `mca-platform projects test-pr demo-app --yes --watch` |

---

## 5. État des arbitrages

### 5.1 Décisions actées (2026-12-03)

- **Pas d'objectifs chiffrés arbitraires** : acté — comparaison factuelle avant/après sur les indicateurs de la section 4.
- **Question 1 — Exploitation après remplacement de SonarQube** : **tranchée (`1.1`)** — retirer complètement le serveur SonarQube après qualification des analyseurs légers (lot L0) et preuve de bascule/retour arrière (lot L7) ; restitution dans Forgejo.
- **Question 2 — Couverture des tests à l'inscription d'un projet** : **tranchée (`2.1`)** — lecture LCOV native en Go dans `mca-ci-step` (sans serveur ni `octocov`), mesure initiale unique à l'inscription puis réutilisation du rapport de la PR fusionnée (sans relancer les tests après fusion), distinction explicite entre « non mesurée » et `0 %`, informatif non bloquant.
- **Question 3 — Image navigateur des tests d'interface (`local/mca-worker-ui`)** : **tranchée (`3.4`)** — garder les 3 navigateurs officiels (Chromium + Firefox + WebKit) préparés par défaut (règle R4 intacte), et supprimer uniquement le second Chromium en double dû au décalage `playwright-core` entre `@playwright/test` et `@playwright/mcp`.
- **Question 4 — Remise à zéro et `fstrim` sous Apple `container`** : **tranchée (`4.2`)** — garder une seule remise à zéro (`reset acceptance` / `platform stop-and-reset`), conserver `fstrim` systématiquement dedans, et accélérer la remise à zéro et `fstrim` en exploitant le parallélisme natif de Go (goroutines / `errgroup`) sur les opérations et nœuds indépendants.
- **Question 5 — Découpage en tickets** : **tranchée (`5.2`)** — tout reste dans MCA-411 (seul l'ajout ultérieur `trivy image` fait l'objet de MCA-413 sur demande explicite de l'utilisateur).
- **Questions 6, 7 et 8 — Cadrage de l'étude de marché** : **tranchées (`6.1` + Go/Rust privilégiés + cœur de métier Sonar + stack MCO/MCS solide ; `7.1` + compatibilité `linux/amd64` pour `miniserver` ; `8.1`)**.
- **Question 9 — Activation/désactivation de modules depuis la console** : **abandonnée** par l'utilisateur — pas de système de modules activables/désactivables dans la console ; le réglage standard du contrat projet dans `config/projects.yaml` suffit.
- **Question 10 — Portée du contrôle qualité en CI** : **tranchée (`10.1`)** — fonctionnement CI standard sur le périmètre déclaré, sans mécanique différentielle custom ; la dette reste visible jusqu'à sa résolution effective.
- **Question 11 — Mise à jour de dépendance vulnérable avec faille de code grave** : **tranchée (`11.1`)** — escalader à l'administrateur sur une courte liste de failles de code graves qualifiées, tout en conservant le mode dégradé pour les petits bugs fonctionnels.
- **Question 12 — Ajouts rapides complémentaires en CI standard** : **tranchée (`12.1`)** — intégrer en CI standard `Trivy` statique (`trivy config` sur `Dockerfile` et manifestes) + génération d'un SBOM CycloneDX informatif en preuve + `Kubeconform` (schémas Kubernetes), tous épinglés par SHA-256 / digest `sha256:`. L'option `12.2` (`trivy image` pour les CVE OS/runtime de l'image produite) est consignée dans **MCA-413** (`future/`).
- **Documentation sécurité dédiée** : ajout explicite de la rédaction de **`docs/architecture/security.md`** (couverture effective des 4 couches, angles morts assumés dont renvoi MCA-413, fonctionnement MCA et choix d'architecture).
- **Question 13 — Action de l'administrateur après escalade d'une faille de code grave (`11.1`)** : **tranchée (`13.1`)** — escalade bloquante simple jusqu'à correction effective du code ; aucun mécanisme d'exception manuelle qualité.
- **Question 14 — Politique de blocage de `trivy config` (`12.1`)** : **tranchée (`14.1`)** — `Kubeconform` bloquant sur les schémas Kubernetes invalides + courte liste critique `trivy config` bloquante qualifiée sans faux positif en L0 ; tous les autres constats publiés en informatif.
- **Question 15 — Sort du PVC `woodpecker/maven-cache` (5 Gi `Pending`) sur le cluster existant** : **tranchée (`15.2`)** — retrait explicitement autorisé de cet unique PVC `Pending` sans pod consommateur (`code/gitops/infra-gitops/woodpecker/resources/cache-for-building-pvc.yaml` retiré en L1b, contrôle préalable `Pending`/0 pod consommateur avant synchronisation GitOps en L7). Tout autre PVC demeure strictement protégé (`AGENTS.md` §2).

### 5.2 Arbitrages ouverts

Aucun arbitrage ouvert (toutes les questions 1 à 15 sont tranchées ; seul un éventuel `NO-GO` d'un outil obligatoire en L0 ouvrirait un arbitrage de repli). Le dossier de décision des questions 13 à 15 est conservé ci-dessous pour traçabilité.

#### Question 13 — Action de l'administrateur après escalade d'une faille de code grave (`11.1`)

- **Présentation fonctionnelle** :
  1. *De quoi parle-t-on ?* Lorsqu'une mise à jour automatique de sécurité (Renovate corrigeant une faille de dépendance) rencontre une faille de code grave dans le projet que l'IA ne parvient pas à corriger, la plateforme arrête la promotion automatique et alerte l'administrateur dans Forgejo (décision `11.1`).
  2. *Quel problème observe-t-on et dans quel cas ?* **Problème A** : si cette faille de code grave existe déjà sur la branche principale avant la mise à jour (puisque toute la base de code déclarée est contrôlée selon `10.1`), chaque PR Renovate de sécurité sera escaladée tant que la faille n'est pas corrigée. Aujourd'hui, MCA ne possède aucun mécanisme d'acceptation manuelle d'une faille de code : seule la dérogation automatique existe.
  3. *Quel problème veut-on résoudre ?* Définir clairement ce que l'administrateur peut faire une fois alerté : soit exiger la correction du code avant tout déploiement, soit pouvoir accepter temporairement et nominativement ce risque de code dans le contrat du projet pour laisser passer le correctif de dépendance.
  4. *Réponses proposées* :
     - **13.1 (Recommandée, défaut sûr dans `plan.md`) — Escalade bloquante simple** : la PR reste bloquée jusqu'à ce qu'un développeur corrige la faille de code (ou retire le code fautif), puis la PR de sécurité repart normalement.
     - **13.2 — Exception datée dans `config/projects.yaml`** : permettre à l'administrateur d'inscrire une exception temporaire (règle, fichier, motif, date d'expiration, sur le modèle d'`allowed_vulnerabilities` pour OSV) par PR sur `infra-gitops` afin de débloquer le correctif de dépendance tout en gardant la dette tracée.
- **Situation actuelle** : seule la dérogation automatique existe (`code/internal/controller/workers.go:292-317`) ; aucune route ni clé de contrat ne gère une dérogation manuelle qualité.
- **Pourquoi c'est à l'utilisateur de décider** : arbitrage sécurité/exploitation qui change le geste administrateur en cas de double risque (dépendance vulnérable + faille de code préexistante).
- **Options réalistes** :
  - **13.1** — *Ce qui se passe* : escalade bloquante pure sur les règles `security_critical`. *Développeurs* : motif clair dans Forgejo, correction obligatoire avant fusion. *Administrateur* : zéro nouveau mécanisme à maintenir. *Applications* : ne déploient jamais une faille de code grave automatiquement, mais attendent la correction pour recevoir un patch CVE si la faille préexiste sur `main`. *Coût / réversibilité* : coût minimal, ajout d'exceptions datées possible plus tard.
  - **13.2** — *Ce qui se passe* : ajout d'un champ `quality.static_analysis.allowed_findings` (règle + fichier + motif + date d'expiration) validé via PR `infra-gitops`. *Développeurs* : voient la dette datée et son échéance. *Administrateur* : peut débloquer une urgence CVE via GitOps sans toucher au code applicatif. *Applications* : reçoivent le patch CVE même avec une faille de code préexistante assumée temporairement. *Coût / réversibilité* : effort supplémentaire en L3a/L4a (schéma contrat + vérification d'expiration + tests), réversible.
- **Si l'utilisateur ne décide pas** : application du défaut sûr **`13.1`** (escalade bloquante simple, conforme à `11.1` sans sur-ingénierie).
- **Recommandation** : **`13.1`** (le minimum d'abord pour la preuve de concept, cohérent avec Règle n° 4).
- **Tâches bloquées / qui peuvent avancer** : ne bloque ni L0, ni L1a/L1b, ni L2, ni L3b ; concerne uniquement L3a/L4a.

#### Question 14 — Politique de blocage de `trivy config` sur les recettes de conteneur et manifestes (`12.1`)

- **Présentation fonctionnelle** :
  1. *De quoi parle-t-on ?* En CI standard (décision `12.1`), MCA contrôle le `Dockerfile` des applications et les manifestes Kubernetes/Helm avec `Kubeconform` (validité des schémas Kubernetes) et `trivy config` (bonnes pratiques et erreurs de sécurité de configuration, par exemple un conteneur lancé en `root` ou privilégié).
  2. *Quel problème observe-t-on et dans quel cas ?* **Problème A** : un manifeste Kubernetes invalide casserait le déploiement Argo CD, il doit donc bloquer. **Problème B** : pour `trivy config`, la décision `12.1` n'a pas encore tranché si certains défauts graves du `Dockerfile` ou des manifestes doivent **empêcher la fusion de la PR** ou rester **purement informatifs** dans le commentaire Forgejo.
  3. *Quel problème veut-on résoudre ?* Fixer à l'avance une règle prévisible pour le développeur et l'administrateur sur ce qui bloque une PR vs ce qui est simplement signalé.
  4. *Réponses proposées* :
     - **14.1 (Recommandée, défaut sûr dans `plan.md`) — `Kubeconform` bloquant + courte liste critique `trivy config` bloquante** : les schémas Kubernetes invalides bloquent la PR GitOps, et une courte liste fermée d'erreurs critiques `trivy config` qualifiée sans faux positif en L0 bloque la PR ; tous les autres constats `trivy config` sont publiés en informatif.
     - **14.2 — `Kubeconform` bloquant, tout `trivy config` informatif** : seuls les schémas Kubernetes invalides bloquent ; tous les constats `trivy config` (même critiques) sont publiés dans le commentaire PR sans bloquer la fusion.
- **Situation actuelle** : ni `Kubeconform` ni `trivy config` ne sont encore exécutés en CI (`code/internal/core/pipelines.go`, `code/internal/cistep/checks.go`).
- **Pourquoi c'est à l'utilisateur de décider** : arbitrage sécurité vs friction développeur directement visible sur les PR applicatives et GitOps.
- **Options réalistes** :
  - **14.1** — *Ce qui se passe* : blocage déterministe sur schémas K8s invalides + courte liste critique `trivy config` validée en L0 (ex. conteneur privilégié, `USER root` si applicable hors témoins sains) ; le reste en informatif. *Développeurs* : savent exactement quelles fautes graves bloquent. *Administrateur* : protection réelle contre les recettes dangereuses. *Applications* : pas de déploiement de conteneur manifestement non sécurisé. *Coût / réversibilité* : faible, passage en informatif trivial.
  - **14.2** — *Ce qui se passe* : `Kubeconform` bloque les manifestes invalides, `trivy config` publie un résumé informatif uniquement. *Développeurs* : zéro blocage supplémentaire sur le `Dockerfile`. *Administrateur* : visibilité sur les faiblesses sans blocage automatique. *Applications* : une recette dangereuse peut tout de même être déployée. *Coût / réversibilité* : minimal, passage en bloquant trivial plus tard.
- **Si l'utilisateur ne décide pas** : application du défaut sûr **`14.1`** (liste critique fermée validée en L0, réversible).
- **Recommandation** : **`14.1`** (cohérent avec le rôle de porte MCS et validé sans faux positif sur `demo-app` dès L0).
- **Tâches bloquées / qui peuvent avancer** : ne bloque pas L0 (L0 observe les constats réels sur `demo-app` et les fixtures) ni L1a à L5 ; concerne uniquement L6.

#### Question 15 — Sort du volume persistant `woodpecker/maven-cache` (5 Gi `Pending`) sur le cluster existant

- **Présentation fonctionnelle** :
  1. *De quoi parle-t-on ?* Un ancien volume persistant nommé `maven-cache` (5 Gi, inutilisé, bloqué en état `Pending`) existe encore dans le dépôt GitOps de Woodpecker (`code/gitops/infra-gitops/woodpecker/resources/cache-for-building-pvc.yaml`) et sur le cluster de test `mca-cluster`.
  2. *Quel problème observe-t-on et dans quel cas ?* **Problème A** : l'application Argo CD `woodpecker-resources` a le nettoyage automatique (`prune: true`) activé. Si l'on retire simplement ce fichier du dépôt GitOps, Argo CD **supprimera automatiquement ce PVC** lors de la mise à niveau du cluster existant, alors que les règles permanentes (`AGENTS.md` §2) interdisent toute suppression de PVC sans demande explicite.
  3. *Quel problème veut-on résoudre ?* Décider proprement si ce PVC précis doit être préservé sur le banc existant lors de la mise à niveau ou si sa suppression est explicitement autorisée.
  4. *Réponses proposées* :
     - **15.1 (Recommandée, défaut sûr dans `plan.md`) — Ne plus créer en neuf, protéger l'existant** : ne plus créer ce PVC sur les nouvelles installations, mais empêcher sa suppression automatique sur le banc existant (annotation `Prune=false` / conservation en place), en laissant son retrait éventuel à un geste distinct ultérieur.
     - **15.2 — Autoriser explicitement le retrait de cet unique PVC `woodpecker/maven-cache`** : après vérification qu'il est bien `Pending` et sans aucun pod consommateur, autoriser Argo CD à le supprimer lors de la mise à niveau pour nettoyer aussi le banc existant.
- **Situation actuelle** : `code/gitops/infra-gitops/woodpecker/resources/cache-for-building-pvc.yaml:4` déclare `maven-cache` dans `woodpecker`, géré par `code/gitops/infra-gitops/argocd-apps/templates/woodpecker-resources-app.yaml:17-18` (`prune: true`, `selfHeal: true`).
- **Pourquoi c'est à l'utilisateur de décider** : geste irréversible touchant un PVC sur le cluster de test, explicitement encadré par `AGENTS.md` §2.
- **Options réalistes** :
  - **15.1** — *Ce qui se passe* : zéro suppression de PVC lors de MCA-411 ; nouvelles installations propres ; `maven-cache` reste `Pending` sur l'ancien banc jusqu'à un nettoyage manuel ultérieur. *Développeurs / Administrateur* : zéro risque de suppression non demandée. *Applications* : aucun impact. *Coût / réversibilité* : totalement réversible.
  - **15.2** — *Ce qui se passe* : suppression du seul fichier `cache-for-building-pvc.yaml` et disparition du PVC `Pending` `woodpecker/maven-cache` à la synchronisation GitOps (L7). *Développeurs / Administrateur* : banc existant immédiatement débarrassé du PVC bloqué en `Pending`. *Applications* : aucun impact (jamais monté par aucun pipeline MCA). *Coût / réversibilité* : suppression irréversible de ce PVC (qui est `Pending` / non lié).
- **Si l'utilisateur ne décide pas** : application stricte du défaut sûr **`15.1`** (aucune suppression de PVC, conformément à `AGENTS.md` §2).
- **Recommandation** : **`15.1`** (respect strict du garde-fou PVC par défaut ; `15.2` est toutefois sans danger fonctionnel si l'utilisateur souhaite nettoyer son banc existant d'un coup).
- **Tâches bloquées / qui peuvent avancer** : ne bloque pas L0 ni L1a ; concerne uniquement L1b/L7.
