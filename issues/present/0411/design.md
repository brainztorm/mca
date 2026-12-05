# MCA-411 — Conception : pistes d'allègement, étude de marché qualité et arbitrages

Ce document présente les pistes d'allègement issues de `research.md`, les décisions déjà prises et les choix restant à trancher. La section 5.2 rassemble la matrice et les propositions mises à jour après les revues du 5 décembre. `plan.md` et `supervision.md` décrivent le plan antérieur et seront à aligner après les arbitrages.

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

Architecture de la chaîne et état des choix :

- **Retrait complet de SonarQube (`1.1`)** : au-delà de ses **2 897 MiB de RAM au repos (81,3 %)** et **81 s de démarrage**, SonarQube Community Build n'offre ni analyse de PR native, ni analyse de flux/taint SAST, n'est pas rejouable en local par le worker IA, et son analyseur **SonarJS 10.20** embarqué dans la 25.1 est sous licence **SSALv1** (excluant l'interprétation des diagnostics par une IA externe comme oMLX). Retrait après qualification (lot L0), preuve de bascule/retour arrière (lot L7) et arrêt explicite des charges existantes sans suppression automatique des PVC (lot L8b).
- **Remplacement léger qualifié en lot L0 (dans Apple `container`, `arm64` + `amd64`, réseau coupé prouvé)** :
  - **Biome** (`v2.6.10`, Rust, MIT/Apache-2.0) pour les **bugs JS/TS** (y compris `useIsNan` pour le cas de recette `title === NaN`), avec une liste courte de règles stables bloquantes (hors `nursery`, style et formatage) ;
  - **Analyse des failles dans le code applicatif** : Opengrep est admis (question 25). La répartition proposée avec Biome et le périmètre des vérifications figurent dans les questions 30 à 34. Le `NO-GO` de L0 concernait les catalogues bruts et demeure distinct du résultat de L0 bis avec les règles MCA.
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
| **C6** | **Passage de 2 VM à 1 seule VM K3s mono-nœud (`kiac --workers 0`) — piste ouverte à étudier et arbitrer plus tard dans MCA-411 (2026-12-05)** : aujourd'hui `MacKiacDriver` crée 2 VM (`control-plane` 4 Go + `worker-1` 16 Go = 20 Go). À qualifier ultérieurement sur banc (après retrait de SonarQube) avant tout arbitrage face à l'architecture Kubernetes standard à 2 nœuds : étanchéité de l'isolation réseau `mca-workers` (`verify-isolation` sur le même nœud que `apiserver`/`control-plane`), réseau `kiac --gateway` et stockage `local-path`, tenue mémoire pendant les pics Renovate (`5 Gi`) + CI/worker IA, et coût de migration (recréation de cluster pour les PVC `local-path` liés à `worker-1`) | Suppression du surcoût système d'une VM (~1,25 Gio sur `control-plane`) et division par 2 des injections d'images, de `verify-registre` et de `fstrim` | À étudier et arbitrer | À qualifier sur banc (`day0 --verify`, `verify-isolation`, pics CI/Renovate) | Moyenne (recréation de cluster) |

> **Note (2026-12-05) — Revue des pistes issues d'une étude externe du projet d'origine** : parmi les quatre pistes vérifiées sur MCA, le retrait de `argocd-dex-server` + `argocd-notifications-controller` (`C3`) et celui de l'agent Woodpecker historique (`C2`) étaient déjà intégrés à MCA-411 (lots L1b/L8b) ; le retrait de Renovate a été écarté pour MCA (cœur de la boucle MCO/MCS, 0 MiB au repos, doublon d'image de base déjà adressé par `C4`) ; le passage en K3s mono-nœud (`C6`) est inscrit ici pour étude et arbitrage ultérieurs dans MCA-411.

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

### 5.1 Décisions actées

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
- **Question 26 — Usage de `CodeQL`** : **tranchée (`26.1`)** le 2026-12-05 — `CodeQL` n'est ni livré ni branché ; le contrat SARIF permettrait de l'ajouter plus tard.
- **Question 22 — Domaine public `CC0-1.0`** : **tranchée et confirmée (`22.1`)** le 2026-12-05 (*« 22. 1 »*) — le domaine public (`CC0-1.0`, notamment la grammaire Clojure `sogaiu/tree-sitter-clojure` compilée dans `Opengrep 2.1.0`) est accepté dans le kit livré. Reporté dans `docs/manuals/administrator/business-rules.md` et `docs/architecture/tech-choices/README.md` §4.
- **Questions 27, 28 et 29 — Ce qu'Opengrep remplacerait** : **tranchées (`27.1`, `28.1`, `29.1`)** le 2026-12-05 et pleinement applicables : en Go, `gosec` autonome est gardé (`errcheck` garde les erreurs ignorées `G104`, `G101` hors escalade SAST) et `Opengrep` n'y tourne pas ; en Python, la courte liste `Ruff S` (hors `S608` et `S105`–`S107`) garde les appels dangereux et `Opengrep` ne reçoit que des règles de suivi de la donnée sans doublon ; les recours `Foxguard` (hors Rust), `Nyx` et `Joern` restent documentés sans essai comparatif.
- **Questions 25, 30, 31, 32 et 33 — Moteur SAST unifié hors Go (`25.3`)** : **toutes tranchées (`30.1`, `31.4`, `32.1`, `33.1`)** le 2026-12-05 (*« 30. 1 / 32. 1 / 33. 1 »* puis *« 31. 4 »*) — `Opengrep` (unique exception à l'exclusion d'OCaml) est le moteur SAST unique hors Go : greffons SAST `Biome` retirés (`30.1`, **questions 16 et 17 closes sans objet**), tout `eval()` direct bloqué via `Biome noGlobalEval` (`security_critical` `11.1`, symétrique à `Ruff S307` et conforme MDN/MITRE CWE-95/OWASP/ESLint/CSP) et règle `eval` retirée d'`Opengrep` sans doublon (`31.4`), `Pysa` non ajouté (`32.1`, recours documenté), `SpotBugs` + `Find Security Bugs` et `OpenTaint` non ajoutés (`33.1`, **question 24 close sans objet**, `SpotBugs` retiré aussi de la colonne qualité Java, contrôles sécurité Java utiles d'`Error Prone` maintenus à la compilation jusqu'à couverture équivalente par une règle `Opengrep` Java active).
- **Pas de campagne de mesure et portée du lot L0 (`34.4`)** : **tranchée (`34.4`)** le 2026-12-05 (*« 34. 4 »*) — aucune campagne de mesure sur corpus artificiel ; les preuves hors ligne L0 déjà acquises (`Biome`, `Trivy`, `Kubeconform`, `Opengrep`) sont réutilisées ; L0 est réduit aux seules briques nouvelles du kit (`kustomize`, schémas `Kubeconform`, signature Cosign d'`Opengrep`, preuve `amd64` native pour la livraison) ; la courte liste bloquante `trivy config` (`14.1`) est vérifiée directement sur les vrais rendus Helm (`infra-gitops`), Kustomize (`apps-gitops`) et `code/demo-app/Dockerfile` lors du câblage CI (lot L6).
- **Questions 18, 19, 20 et 21 — Kit CI hors ligne** : **tranchées (`18.1`, `19.1`, `20.1`, `21.1`)** le 2026-12-05 (*« 18. 1 / 19. 1 / 20. 1 / 21. 1 »*) — base **Alpine maintenue et épinglée** (`18.1`), **une seule image CI unifiée `local/mca-ci-tools`** (`19.1`, les deux workers IA embarquant le sous-ensemble code `mca-ci-step` + `Biome` + `Opengrep` + règles), **binaire officiel `kustomize` épinglé** (`20.1`), et **catalogue complet des schémas standards de la version Kubernetes livrée + extensions utilisées** (`Application`, `ApplicationSet`, `HTTPRoute`, `21.1`).
- **Question 23 — Contrôle automatisé en deux temps des langages compilés (MCA-160)** : **tranchée (`23.1`)** le 2026-12-05 (*« 23. 1 "Administrateur : contrôle rapide sur sources" encore une fois : la plate-forme est censée être automatisée ... néanmoins ça peut être bien si un humain veut voir ou donner son avis qu'il le puisse. »*) — la plateforme exécute **automatiquement** (1) le contrôle rapide sur sources avant exécution (rejoué à l'identique par l'agent IA dans 2 Go) puis (2) le contrôle après compilation (`Error Prone`, K2, `Clippy`) dans un job CI isolé sans réseau ni secret ; tous les constats restent visibles dans Forgejo afin qu'un humain puisse consulter et donner son avis s'il le souhaite.
- **Documentation justifiée obligatoire** : consigne de l'utilisateur du 2026-12-05 (*« Toutes ces règles doivent évidemment être dans la documentation ! Les choix doivent être justifiées et expliquer ! »*) — toutes ces décisions et leurs justifications sont reportées dans `docs/manuals/administrator/business-rules.md`, `docs/architecture/tech-choices/` (`README.md`, `code-quality.md`, `sast.md`, `sca.md`, `functional-overview.md`) et `docs/architecture/options/sast-rules-sources.md`.
- **Questions 35, 36, 37 et 38 — Exécutabilité du plan après les trois revues du 5 décembre** : **toutes tranchées (`35.1`, `36.1`, `37.1`, `38.2`)** le 2026-12-05 (*« 35. 1 / 37. 1 / 38. 2 »* puis *« 36. 1 ok »*) — mise à jour d'`infra-gitops` sur le banc existant par une vraie PR avec attente d'`infra-check` puis fusion API et réversion par PR (`35.1`, conforme à R12) ; recette réelle ciblée en L7 avec 3 scénarios qualité ajoutés à `projects test-pr` (`bug-nan`, `integrity`, `security-critical`, plus `regression` existant) sans panne factice `fault quality` ni montage Renovate à la demande sur le cluster (`36.1`, pannes d'analyseur et `security-first` hors périmètre couverts par les tests Go et essais hors ligne) ; blocage `Kubeconform` + liste critique `trivy config` maintenu sur les PR GitOps sans bloquer avant les écritures directes du contrôleur sur `apps-gitops` (`37.1`, conforme à `14.1`) ; ajout d'un lot dédié sur `miniserver` (`L8c`) dans MCA-411 pour obtenir la preuve `amd64` native avant clôture du ticket (`38.2`). Tous les arbitrages préalables à l'exécution (`Q1` à `Q38`) sont clos.
- **Question 39 — Comptes Forgejo supprimables lors de la remise à zéro R15** : **tranchée (`39.1`)** le 2026-12-05 (*« 39. 1 »*) — la remise à zéro (`reset acceptance` / `platform stop-and-reset`) supprime uniquement les comptes Forgejo dont l'identifiant commence par `test-` ou `recette-` (en excluant toujours les trois comptes techniques configurés : `ADMIN_USER`, `CONTROLLER_USER`, `RENOVATE_USER`). Tout autre compte humain ou tiers est protégé, conservé intact et vérifié présent à la relecture après inventaire complet paginé.

### 5.2 Arbitrages et historique des options

Pour les choix ouverts, utiliser la matrice « Recouvrements avec Opengrep après les revues du 5 décembre » ci-dessous. Les matrices antérieures retracent les hypothèses étudiées. L0 a rejeté les catalogues bruts. L0 bis a éprouvé les règles JS/TS écrites pour MCA. Le refus d'OCaml du 4 décembre a reçu une exception limitée à Opengrep le 5 décembre (question 25).

- **`Bearer` (ancienne Option C)** est écarté : catalogue de règles public gelé depuis > 12 mois, bug silencieux sur les règles externes en v2.1.3, format propriétaire, licence ELv2 non OSI et dépendance `glibc`.
- **`qodana/opengrep-sast-rules` (ancienne Option A)** est écarté : une fois exclue sa partie sous `Commons Clause`, le sous-ensemble libre ne couvre ni commande, ni chemin, ni DOM-XSS, ni SQL en TypeScript, ni Java.
- **Les spécialistes par langage (ancienne Option D)** et **`Semgrep CE`** sont écartés (dépendances Node/Python, fragmentation multi-outils ou licence non redistribuable sur `semgrep-rules`).

#### Qui fait quoi (ou est censé faire quoi) dans la chaîne cible MCA-411

| Composant / rôle | Ce qu'il est censé faire | Où il tourne | Statut |
|---|---|---|---|
| **`osv-scanner`** | Détecter les failles connues (CVE) dans les dépendances tierces (`package-lock.json`, etc.) | CI (`security-gate`) | **Acquis** |
| **`Biome 2.6.10`** (`correctness`) | Détecter les bugs de code JS/TS (ex. `title === NaN`) en ~50 ms | CI (`quality-gate`) + workers IA (`mca-worker-repair`, `mca-worker-ui`) | **Acquis (`GO` L0)** |
| **Analyse des failles JS/TS** | Recherche sur les sources, dont les flux entre fichiers couverts par les règles MCA + blocage direct d'`eval()` | CI (`quality-gate`) et images de réparation IA | **Acquis (`25.3`, `30.1`, `31.4`, `22.1`)** : `Biome noGlobalEval` bloquant sur tout `eval()` direct + `Opengrep` sur les flux (sans règle `eval` en double ni greffons `Biome`) |
| **Couverture LCOV (`mca-ci-step` en Go)** | Lire la couverture de tests existante et la publier en commentaire PR (informatif, non bloquant) | CI (`regression` / `mca-ci-step`) | **Acquis (`2.1`)** |
| **`Trivy 0.77.0` (`config` + SBOM)** | Contrôler les erreurs de configuration (`Dockerfile`, manifestes rendus : liste critique bloquante `14.1`, reste informatif) et générer le SBOM CycloneDX informatif (sans `trivy-db`) | CI uniquement (hors workers IA) | **Acquis (`12.1`, `14.1`)** |
| **`Helm` + binaire `kustomize`** | Assembler (rendre) les charts Helm (`infra-gitops`) et overlays Kustomize (`apps-gitops`) en manifestes Kubernetes complets avant validation | CI (`infra-check`, `apps-gitops-validate`) | **Acquis (`20.1`)** : `Helm` + binaire officiel `kustomize` épinglé |
| **`Kubeconform 0.6.7` + schémas K8s/CRD** | Vérifier hors ligne et en mode strict la validité des manifestes Kubernetes/CRD rendus avant Argo CD (bloquant) | CI (`infra-check`, `apps-gitops-validate`) | **Acquis (`21.1`)** : catalogue complet K8s livré + 3 CRD |
| **Image CI unifiée sur Alpine** | Distribuer hors ligne tous les outils CI et GitOps dans `local/mca-ci-tools` (Alpine épinglée) et le sous-ensemble code (`mca-ci-step`, `Biome`, `Opengrep` + règles) dans les deux workers IA | CI Woodpecker et workers de réparation | **Acquis (`18.1`, `19.1`)** |

**Tous les arbitrages préalables au plan d'implémentation (`Q1` à `Q34`) sont tranchés** (les questions 16, 17 et 24 sont closes sans objet suite à `30.1` et `33.1` ; la question 9 est abandonnée). Seule la piste ultérieure `C6` (K3s mono-nœud `kiac --workers 0`) reste inscrite pour étude sur banc après le retrait de SonarQube.

#### Arbitrages proposés case par case — matrice 6 langages × 3 disciplines (2026-12-05)

La matrice est le « tableau de vérité par langage » de `docs/architecture/options/static-analysis-market-study.md` §2, résumé dans `docs/architecture/tech-choices/README.md` §2. **Seule la ligne JS/TS est mise en œuvre dans MCA-411** (la démo `code/demo-app/` est en JavaScript avec `package-lock.json`). Les quinze autres cases fixent la **cible de MCA-160** et ne seront reportées dans `docs/architecture/tech-choices/` qu'une fois tranchées. Rien n'est implémenté sur cette base sans accord.

**Décisions déjà prises qui tranchent la plupart des cases** : aucun moteur OCaml (04/12) ; licences libres acceptées, copyleft compris, et *source-available* refusées (05/12, `business-rules.md`) ; aucun faux blocage sur du code sain (04/12) ; fonctionnement 100 % hors ligne ; courte liste bloquante qualifiée et reste informatif (`11.1`, `14.1`) ; contournements bloqués (`1.1`) ; le contrat projet exige déjà un lockfile (`security.osv.lockfile`, `code/internal/core/pipelines.go`). Une case qui s'en déduit est marquée « déduite » et n'appelle pas de vote. Une case encore ouverte renvoie à sa question.

| Langage | Discipline | Proposition | Bloquant / informatif | Nature |
|---|---|---|---|---|
| JS/TS | Qualité | `Biome 2.6.10` (`correctness`), version épinglée au correctif près. Le contrôle des types TS (`tsc --noEmit` ou `Oxlint` + `tsrs`) attend MCA-160, car la démo est en JS pur. | Liste fermée qualifiée en L0 bloquante, reste informatif | Déduite (acquis `GO` L0) |
| JS/TS | SAST | Plugins JS de `Biome 2.6.10` à deux niveaux : bloquant seulement sur un flux intra-fichier démontré, informatif sinon. `Sighthound` retiré (règles regex et exclusions de chemins *fail-open*). En cas d'échec de l'essai : arrêt et retour vers l'utilisateur. | Selon l'essai | **Questions 16 et 17** (+ standards : **questions 25 et 26**) |
| JS/TS | SCA | `osv-scanner --offline` sur `package-lock.json` (en place). Ajouter en MCA-160 `pnpm-lock.yaml` et `bun.lock` aux lockfiles acceptés. | Décision SCA existante | Déduite |
| Go | Qualité | `go vet` + `golangci-lint v2`, liste fermée de linters bloquants, `GOTOOLCHAIN=local`. Le copyleft étant accepté, plus rien ne justifie de le remplacer par des binaires séparés. | Liste fermée bloquante, reste informatif | Déduite (05/12) |
| Go | SAST | `gosec v2.30` en binaire autonome, **hors** `golangci-lint` (qui ignore ses erreurs d'analyse et laisse `#nosec` actif), avec `-nosec=true`. Une erreur d'analyse donne un état « indisponible », jamais un vert. | `G701`–`G710` bloquants après qualification, reste informatif | Déduite (`1.1`, `11.1`) |
| Go | SCA | `osv-scanner --offline` décide ; `govulncheck -db file://` enrichit l'avis (appel réel ou non) en informatif. Son rapport est lu, jamais son code de sortie. | `osv-scanner` selon la décision SCA existante ; `govulncheck` informatif | Déduite |
| Rust | Qualité | `cargo clippy` limité à `clippy::correctness` + `clippy::suspicious`, jamais `-D warnings`. Clippy compile le projet : son emplacement dépend de la question 23. | Liste fermée bloquante | Déduite, emplacement selon **question 23** |
| Rust | SAST | Angle mort documenté dans `docs/architecture/security.md`. `cargo-geiger` et `Miri` sortent de la colonne SAST (ils ne détectent pas d'injection et `Miri` exécute les tests). Candidats jeunes à évaluer depuis la vérification du 2026-12-05 : `Nyx` (Rust, GPL-3.0) et `Joern` (`rust2cpg`, Apache-2.0) ; `Opengrep` si la question 25 l'admet. `Foxguard` ne suit pas les données en Rust. | — | **Cas 3** (comparatif du 2026-12-05 ; **question 25**) |
| Rust | SCA | `osv-scanner` sur `Cargo.lock` + `cargo-deny --frozen` (≥ `0.19.1`) pour les licences, les sources et les bans, ce qui outille aussi la règle de licences. `cargo-audit` retiré (doublon des avis de `cargo-deny`). `cargo-auditable` renvoyé à MCA-413 (analyse d'image). | `osv-scanner` selon la décision SCA ; `cargo-deny` bloquant sur licence refusée | Déduite |
| Python | Qualité | `Ruff --isolated` (liste fermée) + un seul vérificateur de types, `ty` (même éditeur que Ruff, Rust, MIT). `Pyrefly` n'a plus d'avantage depuis que `Pysa` reste en OCaml. | Ruff bloquant sur liste fermée ; `ty` informatif sauf contrat projet explicite | Déduite |
| Python | SAST | Courte liste `Ruff S` qualifiée sans faux positif (`eval`/`exec`, `shell=True`, `yaml.load`, `pickle`…). `Pysa` exclu (moteur OCaml). Flux entre fonctions et fichiers : angle mort documenté. Candidats jeunes au suivi de flux depuis la vérification du 2026-12-05 : `Foxguard` (composant `CC0-1.0`, question 22), `Nyx` (GPL-3.0), `Joern` (`pysrc2cpg`, Apache-2.0) ; `Opengrep` si la question 25 l'admet. | Courte liste bloquante, reste informatif | **Cas 3** pour le suivi de flux (comparatif du 2026-12-05 ; **questions 22 et 25**) |
| Python | SCA | `osv-scanner --offline` sur un lockfile transitif complet (`uv.lock`, `poetry.lock`, `pylock.toml`, `pdm.lock`, `Pipfile.lock`), exigé à l'inscription comme le lockfile l'est déjà. `pip-audit` exclu (réseau). | Décision SCA existante | Déduite |
| Java | Qualité | `javac` + `Error Prone` (liste fermée) ; `NullAway` seulement si le projet est annoté JSpecify. `PMD` et `SpotBugs` sortent de la colonne qualité (style, doublons). | Error Prone bloquant sur liste fermée | Déduite, emplacement selon **question 23** |
| Java | SAST | Moteur de recherche de failles pour la JVM. | — | **Question 24** (+ standards : **questions 25 et 26**) |
| Java | SCA | `osv-scanner` avec résolution native depuis un miroir Maven local (sans build, avant toute exécution du code) ; SBOM CycloneDX Maven après build, en informatif. Le miroir local est un composant à concevoir en MCA-160. | Décision SCA existante | Déduite (miroir : MCA-160) |
| Kotlin | Qualité | Diagnostics du compilateur K2 en liste fermée (jamais `allWarningsAsErrors`) + `Detekt 2.0` en informatif tant qu'il est en pré-version. `Konsist` écarté (conventions, pas bugs). | K2 bloquant sur liste fermée ; Detekt informatif | Déduite, emplacement selon **question 23** |
| Kotlin | SAST | Même moteur que Java. | — | **Question 24** (+ standards : **questions 25 et 26**) |
| Kotlin | SCA | Verrouillage Gradle exigé à l'inscription (`gradle.lockfile`, `buildscript-gradle.lockfile`) + `osv-scanner` avant build ; SBOM CycloneDX Gradle après build, en informatif. | Décision SCA existante | Déduite |

#### Standards du marché réintroduits pour les cases mal couvertes (2026-12-05)

À la demande de l'utilisateur (*« enrichir cet arbitrage avec les autres logiciels qui sont considérés comme absolument standard dans leur domaine, même s'ils sont en OCaml, et même si leur licence bien qu'en partie open source ne l'est pas complètement. Uniquement dans les cas où nous n'avons pas trop de solutions qui soient parfaitement remplacées »*), les standards écartés reviennent **pour information et arbitrage**, sur les seules cases sans remplaçant satisfaisant.

**Cases concernées** : la colonne SAST hors Go (JS/TS, Python, Rust, Java, Kotlin). **Cases non concernées** : Go (gosec est le standard et il est conforme) ; toute la colonne Qualité (les standards Biome, golangci-lint, Ruff, Clippy, Error Prone et K2 sont déjà retenus, seule la place des outils qui compilent est ouverte, question 23) ; toute la colonne SCA (osv-scanner et les outils natifs remplacent réellement les standards en ligne).

| Standard | Langages de la matrice | Ce qu'il apporterait | Ce qui le bloquait | Fait mesuré ou vérifié |
|---|---|---|---|---|
| **`Opengrep`** (fork communautaire de Semgrep, moteur `LGPL-2.1`, entièrement libre) | JS/TS, Python, Java, Kotlin, Rust (et Go) | **Un seul moteur sur les cinq cases**, sur les sources, sans compilation ni Node.js ni Python, rejouable dans 2 Go ; suivi de la donnée entre fonctions d'un même fichier, et entre fichiers avec `--enable-interfile`. Règles **écrites par MCA** (aucun catalogue sous licence restrictive). | **OCaml** uniquement (décision du 04/12). Pas de catalogue libre réutilisable : MCA écrit et maintient ses règles. | Essai L0 bis (JS/TS, 2026-12-04) : **5/5 failles, 5/5 corrections laissées passer, 4/4 usages sains à constantes laissés passer**, XSS entre fichiers suivi avec `--enable-interfile`, **0,25 s / 414 Mio** (Alpine arm64), 0,66 s / 527 Mio (amd64 émulé). |
| **`Semgrep CE`** (moteur `LGPL-2.1`, règles officielles sous `Semgrep Rules License v1.0`) | Les mêmes | Le standard historique de l'analyse par motifs, très cité. | OCaml + interface Python ; suivi limité à **une seule fonction** dans l'édition libre (entre fichiers : édition payante) ; règles officielles non livrables dans un produit sans licence. | **Dominé par Opengrep** pour MCA : même moteur d'origine, sans Python, avec suivi entre fonctions et entre fichiers. |
| **`Pysa`** (Meta, `MIT`, entièrement libre) | Python | Suivi de la donnée **entre fonctions et entre fichiers** en Python (Django, Flask), utilisé en production chez Meta. | OCaml ; exige un environnement Python (`pyre-check`) et la description des sources et puits propres à chaque cadriciel. | Dépôt `facebook/Pysa`, moteur en OCaml (revue Claude du 2026-12-04, correction n° 1). |
| **`CodeQL`** (GitHub ; requêtes `MIT`, moteur fermé) | JS/TS, Python, Java, Kotlin, Rust (et Go) | **La référence technique** : suivi de la donnée entre fonctions et entre fichiers sur tous les langages de la matrice. | Licence : gratuit seulement pour le code open source hébergé sur GitHub ; code privé = licence payante GitHub par contributeur actif, pensée pour des dépôts GitHub (usage sur une forge Forgejo privée non couvert clairement) ; moteur non redistribuable dans le kit. Poids : GitHub recommande 8 Go de mémoire pour un petit dépôt ; Kotlin exige de compiler. | Documentation GitHub « About the CodeQL CLI » et « Recommended hardware resources for running CodeQL ». |
| **`SonarQube`** | — | — | L'édition Community (serveur `LGPL-3.0`, analyseurs sous `SSALv1`) **n'a pas de suivi de la donnée** ; il n'existe que dans les éditions commerciales, entièrement fermées. | **Ne comble aucun manque** : 0/5 sur le corpus L0 (SonarQube 25.1 Community). Hors du critère « en partie open source » pour les éditions qui le comblent. |

Les outils entièrement propriétaires (Checkmarx, Veracode, Fortify, Snyk Code, éditions commerciales de SonarQube) sont hors du périmètre demandé.


#### Exigences de l'utilisateur et classement des cases en trois cas (2026-12-05)

Les exigences restent la référence de cette analyse. Le classement ci-dessous retrace la comparaison avant admission d'Opengrep.

À la demande de l'utilisateur (*« Reprécise-moi les exigences que j'avais données. Refais-moi le tableau ensuite qui donne les cases avec les 3 cas possibles »*), cette section sépare les exigences qu'il a lui-même énoncées des contraintes ajoutées par les agents. Elle classe ensuite les 18 cases en trois cas : (1) alternative sans souci ; (2) aucune alternative, donc arbitrage sur les exigences ; (3) entre les deux. Le cas (3) se traitera après les arbitrages du cas (2).

**Exigences énoncées par l'utilisateur (citations du fil)** :

| N° | Exigence | Citation et date |
|---|---|---|
| E1 | Remplacer le cœur de métier de SonarQube par plus rapide, plus léger, plus efficace ; une petite régression est acceptée | *« l'important c'est de remplacer sonar par un truc plus rapide, moins lourd et plus efficace. Je peux aussi accepter une petite régression »* (03/12) |
| E2 | Privilégier Go ou Rust | *« Privilégié le language go ou rust »* (03/12) |
| E3 | Une chaîne MCO/MCS solide, au service du but du projet | *« pouvoir avoir une stack solide MCO/MCS … il ne faut pas oublier le but du projet »* (03/12) |
| E4 | Fonctionner sur `arm64` et sur `x86` | *« compatibilié x86 nécessaire pour mon "miniserver" »* (03/12) |
| E5 | Des outils reconnus, recommandés par des personnes sérieuses, trouvés par une recherche approfondie | *« regarder ce que tout le monde utilise … recommandé par plusieurs personnes sérieuses et reconnues »* (03/12) ; *« cités par les meilleurs experts »* (04/12) |
| E6 | Pas d'OCaml | *« l'histoire du OCaml scelle le sujet : trop vieux, pas maintenable »* ; *« on est dans une période où l'intelligence artificielle permet d'accélérer beaucoup les choses, surtout sur les langages connus. D'où mon aversion pour l'outil ocaml »* (04/12) |
| E7 | Un projet jeune ou en aperçu n'est pas un défaut | *« "Plugins JS en statut Developer Preview" pas grave, ça veut dire que ça va venir dans pas longtemps »* (04/12) |
| E8 | Couvrir au minimum Go, Rust, Java, Kotlin, Python, JS/TS | *« il va falloir traiter du Go, du RUST, du java, du kotlin, du python, du JS/TS a Minima »* (04/12) |
| E9 | Licence vraiment libre, copyleft accepté, « faux open source » refusé | *« Mon seul sujet c'est que la licence soit vraiment pleine source et pas du faux open source avec plein de contraintes »* (05/12) |
| E10 | Les contrôles se font simplement en CI, sans mécanique maison bizarre | *« ça se fait a la CI … je veux pas de trucs Kustum là chelou bizarre »* (03/12) |

**Contraintes ajoutées par les agents, jamais énoncées telles quelles par l'utilisateur** (elles dérivent de l'architecture ou de décisions plus larges) : fonctionnement 100 % hors ligne (architecture du projet, images hors ligne) ; aucun faux blocage sur du code sain (déduit de la boucle Renovate + IA et des décisions `11.1`/`13.1`) ; vérification avant toute exécution du code proposé, rejouée à l'identique dans l'agent IA limité à 2 Go ; kit librement redistribuable (déduit de la règle n° 4). Ces contraintes restent révisables par l'utilisateur.

**Classement des 18 cases** :

| Cas | Langage | Discipline | Outil retenu ou manque | Pourquoi ce cas |
|---|---|---|---|---|
| **1 — Alternative moderne** | JS/TS | Qualité | `Biome` | Projet montant qui remplace `ESLint` (standard historique, exige Node.js) ; Rust, MIT ; validé en L0. |
| **1 — Alternative moderne** | Python | Qualité | `Ruff` + `ty` | `Ruff` (Rust) a déjà supplanté `flake8`/`pylint` ; `ty` (Rust, même éditeur) est le successeur montant de `mypy`. |
| **1 — Alternative moderne** | JS/TS | SCA | `osv-scanner` | Remplace `npm audit` (exige le réseau) ; Go, Apache-2.0, porté par Google et la base OSV. |
| **1 — Alternative moderne** | Python | SCA | `osv-scanner` sur `uv.lock`/`poetry.lock` | Remplace `pip-audit` (exige le réseau). |
| **1 — Le standard est conforme** | Go | Qualité | `golangci-lint` + `go vet` | Standard du marché, Go, GPL accepté (E9). |
| **1 — Le standard est conforme** | Go | SAST | `gosec` | Standard du marché, Go, Apache-2.0, suivi de flux complet. |
| **1 — Le standard est conforme** | Go | SCA | `osv-scanner` + `govulncheck` | Outils officiels de l'écosystème Go. |
| **1 — Le standard est conforme** | Rust | Qualité | `Clippy` | Outil officiel de Rust. Où le lancer (il compile le projet) : question 23, qui porte sur une contrainte d'agent, pas sur une exigence. |
| **1 — Le standard est conforme** | Rust | SCA | `cargo-deny` + `osv-scanner` | Standards de l'écosystème Rust, en Rust. |
| **1 — Le standard est conforme** | Java | Qualité | `Error Prone` | Standard (Google), Apache-2.0. Emplacement : question 23. |
| **1 — Le standard est conforme** | Kotlin | Qualité | Compilateur K2 (+ `Detekt` informatif) | Diagnostics du compilateur officiel. Emplacement : question 23. |
| **1 — Le standard est conforme** | Java | SCA | Plugin CycloneDX Maven + `osv-scanner` | Standards OWASP et Google ; un miroir Maven local reste à concevoir en MCA-160. |
| **1 — Le standard est conforme** | Kotlin | SCA | Verrous Gradle + plugin CycloneDX + `osv-scanner` | Mêmes standards côté Gradle. |
| **3 — Entre les deux** *(reclassé le 2026-12-05)* | Rust | SAST | `Nyx`, `Joern` (`rust2cpg`) ou `Opengrep` | La vérification a trouvé deux candidats conformes à E9 mais jeunes : `Nyx` (Rust, GPL-3.0, un seul mainteneur) et l'analyseur Rust de `Joern` (Apache-2.0, apparu en avril 2026). `Foxguard` ne suit pas les données en Rust. |
| **3 — Entre les deux** *(reclassé le 2026-12-05)* | Python | SAST (suivi de flux) | `Foxguard`, `Nyx`, `Joern` (`pysrc2cpg`) ou `Opengrep` | Trois candidats conformes à E6 suivent une donnée en Python : `Foxguard` (MIT ou Apache-2.0, composant `CC0-1.0`), `Nyx` (GPL-3.0), `Joern` (Apache-2.0, JVM). Ils sont jeunes ou lourds. |
| **3 — Entre les deux** | JS/TS | SAST | Plugins JS de `Biome` (à essayer) | Projet montant conforme à E2, E6, E7 et E9, mais intra-fichier et encore non éprouvé ; `Opengrep` a été mesuré meilleur. |
| **3 — Entre les deux** | Java | SAST | `SpotBugs` + `Find Security Bugs` ou `OpenTaint` | Conformes en licence, mais FSB n'a plus de publication depuis juin 2025 et `OpenTaint` est pré-1.0 et demande 16 Go (contraire à E1). |
| **3 — Entre les deux** | Kotlin | SAST | `OpenTaint` | Seul outil conforme qui comprenne Kotlin ; pré-1.0 et 16 Go par analyse. |

**Vérification du cas 2 (2026-12-05, à la demande de l'utilisateur)** : aucune case ne reste en cas 2. Les deux cases qui y figuraient passent en cas 3, car des candidats conformes aux exigences existent ; ils restent jeunes ou lourds (voir « Vérification du cas 2 et comparatif des moteurs de suivi de flux »). Les questions 22 et 25 se traitent donc avec le cas 3, sur la base de ce comparatif.


#### Vérification du cas 2 et comparatif des moteurs de suivi de flux (2026-12-05)

L'utilisateur a demandé de reconsidérer `Opengrep` et d'examiner précisément `Foxguard` et les autres moteurs sous licence permissive. Pour la question 22, il a demandé de vérifier d'abord qu'aucune autre alternative n'existe (*« Opengrep manifestement à reconsidérer. Revoyons cela plus précisément ensemble, idem pour Foxguard ou autre avec des licences différentes mais quand même permissives »*). Faits relevés le 2026-12-05 sur les dépôts (API GitHub : métadonnées, README, `Cargo.toml`, publications, contributeurs, historique des commits) et par recherche Web. Aucun binaire n'a été exécuté.

**Résultat de la vérification** : il existe d'autres alternatives. Pour Rust, `Nyx` et l'analyseur Rust de `Joern` suivent les données ; pour Python, `Foxguard`, `Nyx` et `Joern` le font. Les deux cases quittent le cas 2 pour le cas 3. **Correction** : `Foxguard` ne suit pas les données en Rust, contrairement à ce que laissaient entendre l'étude et la question 22 (son propre tableau de couverture l'indique). Écartés après examen : `OpenTaint` (Python seulement prévu), `YASA` d'Ant Group (Apache-2.0, moteur en TypeScript, donc Node.js), `globstar` (MIT, motifs sans suivi de flux), l'analyseur `Datadog` (Apache-2.0, règles téléchargées depuis le service Datadog).

| Critère | `Opengrep` | `Foxguard` | `Nyx` | `Joern` |
|---|---|---|---|---|
| Langage du moteur | OCaml (contraire à E6) | Rust | Rust | Scala (JVM) |
| Licence | `LGPL-2.1` ; grammaire Clojure `sogaiu/tree-sitter-clojure` sous `CC0-1.0` compilée dans le binaire (même cas que `Foxguard`, question 22) | `MIT OR Apache-2.0` ; grammaire Clojure sous `CC0-1.0` (langage inutile à MCA) ; dossier `enterprise/` du même dépôt sous licence propriétaire séparée, hors du scanner | `GPL-3.0-or-later` (+ MIT de Z3 si l'option `smt` est activée) | `Apache-2.0` |
| Qui le porte | Consortium de cinq éditeurs (Aikido, Amplify, Endor Labs, Kodem, Orca Security) ; trois développeurs actifs (au moins 100 commits depuis le 1er septembre) ; reprend le code de Semgrep | Une société (0 Labs) et **un mainteneur principal** (4 242 commits, le suivant 75) ; dépôt autonome archivé, intégré au dépôt `0security` | **Un seul mainteneur** (669 commits) ; projet créé en juin 2025, 43 étoiles | Communauté universitaire et industrielle ; six contributeurs majeurs ; 3 691 étoiles |
| Rythme de publication | Hebdomadaire (v2.0.0 le 13/11, v2.1.0 le 25/11) | Plusieurs par semaine (v0.41 à v0.48 du 20/11 au 03/12) | Environ trimestriel (v0.8 en août, v0.9 le 02/12) | Quotidien |
| Suivi de la donnée | Entre fonctions et entre fichiers (`--enable-interfile`, depuis 2.0.0) | Entre fichiers : Python, JS/TS, Go, Java, Kotlin (+ Ruby, PHP, C#) ; **pas en Rust** | Entre fichiers : Python, JS/TS, Go, Java, Rust (+ PHP, Ruby) ; **pas Kotlin** | Graphe de code complet ; Python, Java, Kotlin, JS, Go ; Rust depuis avril 2026 (anomalies ouvertes en décembre) |
| Règles | À écrire par MCA (YAML) ; catalogues tiers non libres | Règles intégrées (Django, Flask, FastAPI, Express, Spring, Gin) + lecture des règles YAML Semgrep/Opengrep | Règles intégrées + règles maison | Aucune règle prête pour ces failles ; requêtes à écrire en Scala |
| Binaires Linux arm64 et x86 | Oui, signés (Cosign), sans Python depuis v2 | Oui (`linux-arm64`, `linux-x64`) ; libc à vérifier | glibc seulement (pas de `musl`) | JVM (JDK) + extracteur par langage |
| Hors ligne | Oui (mesuré en L0 bis) | À vérifier : client réseau `reqwest`, utilisé par le mode dépendances (`deps.rs`) | « local-first », mais vérification dynamique en bac à sable activée par défaut (`--no-verify` pour l'éviter) | Oui |
| Mesures disponibles | **Mesuré chez MCA** (JS/TS) : 5/5 failles, aucun blocage sur code sain, 0,25 s / 414 Mio | Banc de l'auteur (vitesse face à Semgrep) | Banc de l'auteur : précision 1,0 et rappel 0,996 sur son propre corpus ; CVE Rust et Python réelles détectées | Aucune chez MCA ; JVM gourmande (plusieurs Go) |
| E2 (Go ou Rust) | Non | Oui | Oui | Non |

**Lecture** :
- `Opengrep` est le plus mûr et le seul déjà mesuré chez MCA ; il couvre les cinq langages. Son seul écart avec les exigences est OCaml, que MCA ne compilerait ni ne modifierait.
- `Foxguard` est en Rust, sous licence permissive et riche en règles, mais il dépend d'une seule personne et change plusieurs fois par semaine ; il ne couvre pas Rust.
- `Nyx` est le seul candidat conforme à E6 qui suive les données en Rust, mais il dépend d'une seule personne et ne fournit pas de binaire `musl`.
- `Joern` est la plateforme la plus solide en dehors d'OCaml, mais il est lourd (JVM), n'a pas de règles prêtes, et son analyseur Rust est jeune.
- Seul un essai sur le même corpus (failles, corrections, usages sains) départagera ces candidats ; aucune des mesures publiées par les auteurs ne remplace l'essai.

**Essai proposé, soumis à l'accord de l'utilisateur** : essai comparatif hors ligne, sur `arm64` et `amd64`, de `Opengrep 2.1.0`, `Foxguard 0.48.0` et `Nyx 0.9.0` (`Joern` en option, vu son poids), sur le corpus JS/TS existant et sur un petit corpus Python et Rust à créer sur le même modèle. Critères : failles trouvées, corrections et usages sains laissés passer, temps, mémoire, absence de réseau, comportement en cas d'erreur. **Si `Opengrep` est admis**, cet essai n'est pas mené et ne se rouvre que pour le langage où la mesure d'`Opengrep` échouerait (`29.1`).

#### Matrice dans l'hypothèse où `Opengrep` est admis (`25.3` + `22.1`, 2026-12-05)

Cette hypothèse de travail précède l'admission du moteur. La matrice issue des revues du 5 décembre actualise les recouvrements et la couverture effective.

À la demande de l'utilisateur (*« Je veux voir la matrice, en admettant que l'on puisse accepter Opengrep. Je veux voir ce que ça change dans la matrice, quels sont les langages qui restent sans solution »*). **Hypothèse de travail, pas une décision** : les questions 25 et 22 restent ouvertes.

Fait vérifié le 2026-12-05 dans le code d'`Opengrep` (`src/call_graph/Lang_config.ml`, fonction `supports_intrafile`) : le suivi de la donnée entre fonctions est déclaré **pleinement pris en charge** pour Go, Java, JavaScript, TypeScript, Kotlin, Python et Rust, soit les six langages de la matrice. Le suivi entre fichiers (`--enable-interfile`, demandes de fusion 779 et 913 du dépôt `opengrep/opengrep`, v2.0.0) construit un graphe d'appels par langage, sans liste restrictive de langages. Seul JS/TS a été mesuré chez MCA.

| Langage | Qualité (bugs) | SAST (failles) | SCA (dépendances) |
|---|---|---|---|
| JS/TS | `Biome` — couvert, mesuré | **`Opengrep`** — couvert, **mesuré** (5/5, aucun faux blocage) ; remplace l'essai des plugins `Biome` | `osv-scanner` — couvert, en place |
| Go | `golangci-lint` + `go vet` — couvert | `gosec` — couvert (inchangé ; `Opengrep` possible mais inutile) | `osv-scanner` + `govulncheck` — couvert |
| Python | `Ruff` + `ty` — couvert | **`Opengrep`** (suivi de flux) + `Ruff S` (motifs) — couvert, **non mesuré** | `osv-scanner` sur lockfile — couvert |
| Rust | `Clippy` — couvert, emplacement : question 23 | **`Opengrep`** — couvert, **non mesuré** ; était un angle mort | `cargo-deny` + `osv-scanner` — couvert |
| Java | `Error Prone` — couvert, emplacement : question 23 | **`Opengrep`** sur les sources, sans compiler — couvert, **non mesuré** ; `SpotBugs`/`OpenTaint` deviennent inutiles | `osv-scanner` + CycloneDX — couvert ; miroir Maven local à concevoir (MCA-160) |
| Kotlin | Compilateur K2 (+ `Detekt` informatif) — couvert, emplacement : question 23 | **`Opengrep`** sur les sources — couvert, **non mesuré** ; `OpenTaint` (16 Go) devient inutile | Verrous Gradle + `osv-scanner` — couvert |

**Ce que l'hypothèse change** :
- **Aucune case ne reste sans solution.** Les angles morts Rust (SAST) et Python (suivi de flux) sont comblés, et Java et Kotlin sont analysés sur les sources, sans compilation, dans la mémoire de l'agent IA (414 Mio mesurés en JS/TS).
- **Un seul moteur de failles hors Go**, une seule écriture de règles (YAML) et un seul comportement en cas d'erreur à qualifier.
- **Questions qui tombent ou se simplifient** : 16 et 17 (plugins `Biome`) deviennent sans objet ; 24 (moteur JVM) est réglée ; l'essai comparatif `Foxguard` / `Nyx` / `Joern` devient facultatif (non mené, gardé en plan B : `29.1`).
- **Questions qui restent** : 22 (obligatoire : `Opengrep` compile une grammaire `CC0-1.0`) ; 23 (emplacement des outils de qualité qui compilent, indépendant d'`Opengrep`) ; 18 à 21 (outillage CI) ; piste `C6`.

**Ce qui reste à faire, même avec `Opengrep`** (rien n'est « sans solution », mais tout n'est pas prêt) :
- **Règles à écrire et à qualifier par MCA** pour Python, Rust, Java et Kotlin, sans aucun faux blocage sur du code sain. Les deux grands catalogues ne sont pas réutilisables (`opengrep-rules` sous `Commons Clause`, `semgrep-rules` sous `SRL v1.0`), mais des catalogues libres partiels existent (section suivante). C'est le vrai coût, renvoyé à MCA-160.
- **Cadriciels à décrire dans les règles** (sources et puits propres à Spring, Django, Flask, FastAPI, Axum…) : sans eux, le moteur ne sait pas qu'une donnée vient de l'utilisateur.
- **Mesure par langage** sur un corpus failles / corrections / usages sains, comme en L0 bis pour JS/TS. *Abandonnée le 2026-12-05 (§5.1, « Pas de campagne de mesure »).*
- **Pérennité** : moteur OCaml que MCA utilise sans le compiler ni le modifier (exigence E6 levée pour ce seul binaire).

#### Écrire et piloter nos propres règles `Opengrep` : ressources vérifiées (2026-12-05)

À la demande de l'utilisateur (*« vérifie bien que l'on peut piloter ça ! Que l'on peut écrire nous-mêmes les règles et que ça pose pas de problème … il doit bien y avoir des bonnes pratiques ou des sites qui listent ces règles ! Et que l'on pourra modifier ou créer ensuite »*). Faits relevés le 2026-12-05 par l'API GitHub, l'API GitLab et recherche Web ; aucun binaire exécuté. **Document de référence détaillé**, avec la méthode de récupération et les obligations par licence : [`docs/architecture/options/sast-rules-sources.md`](../../../docs/architecture/options/sast-rules-sources.md).

**1. Écrire les règles** : la syntaxe est celle de Semgrep (YAML), publique et très répandue ; un agent IA sait l'écrire, à condition que chaque règle soit prouvée par ses tests (point 4).

| Ressource | Licence | Contenu |
|---|---|---|
| Wiki `opengrep/opengrep` + dossier `docs/interfile/` | `LGPL-2.1` (dépôt) | Tutoriels du suivi de flux entre fonctions et des fonctions d'ordre supérieur ; 7 notes sur le suivi entre fichiers (architecture, graphe d'appels, particularités par langage) |
| `opengrep/skills` (`SKILL.md`) | `MIT` | Guide officiel destiné aux agents IA : structure d'une règle, opérateurs, mode `taint`, règles entre fichiers, pièges (identifiants dupliqués) |
| Documentation Semgrep « Writing rules » et « Testing rules » | Lecture seule | Référence de la syntaxe commune et des annotations de test |
| Trail of Bits : *Testing Handbook* et compétence `semgrep-rule-creator` (`trailofbits/skills`) | `CC-BY-SA-4.0` | Bonnes pratiques : tests écrits avant la règle, cas sains obligatoires, une règle par fichier, mode `taint` pour les injections, suppressions justifiées |

**Catalogues réutilisables, à vérifier règle par règle** :
- `gitlab-org/security-products/sast-rules` (actif le 02/12) est une mosaïque de licences :
  - **réutilisables** : les dossiers `java/`, `python/`, `javascript/`, `go/` (en-tête `License: MIT (c) GitLab Inc.`, dont une partie en mode `taint`) et `rules/lgpl/` (`LGPL`, notamment Kotlin et JavaScript) ;
  - **à exclure** : `rules/lgpl-cc/` (`Commons Clause`) et `rules/gitlab/` (licence GitLab EE, propriétaire).
- `trailofbits/semgrep-rules` (`AGPL-3.0`, copyleft accepté par E9) : Go, Python, JavaScript, un peu de Rust et de JVM.
- `elttam/semgrep-rules` (`MIT`) : surtout Java (règles d'audit) et Go.
- **Exclus** : `opengrep/opengrep-rules` (fork de `semgrep-rules` du 13/12/2024, `Commons Clause`, archivé) et `semgrep/semgrep-rules` (`SRL v1.0`). Ils ne doivent pas servir de modèle à recopier.

**2. Décrire les cadriciels** : les modèles de `CodeQL` (`github/codeql`, `MIT`) listent, par bibliothèque, les sources de données utilisateur et les puits dangereux. On peut les transcrire en règles `Opengrep` :

| Langage | Fichiers de modèles relevés | Exemples |
|---|---|---|
| Java (vaut aussi pour Kotlin, même JVM) | 417 (`java/ql/lib/ext`) | Spring, Jakarta/Javax Servlet, JDBC, Hibernate, MyBatis |
| Python | 111 (`python/ql/lib/semmle/python/frameworks`) | Django, Flask, FastAPI… |
| Go | 156 (`go/ql/lib/ext`) | Bibliothèques standard et web |
| Rust | 28 (`rust/ql/lib/codeql/rust/frameworks`) | `axum`, `actix-web`, `poem`, `rusqlite`, `postgres`, `mysql`, `reqwest` |
| JS/TS | 27 (`javascript/ql/lib/ext`) + modèles en QL | Express, etc. |

Listes de fonctions dangereuses complémentaires : `Bandit` (`Apache-2.0`, Python), `gosec` (`Apache-2.0`, Go), `Find Security Bugs` (`LGPL-3.0`, Java/Kotlin).

**3. Mesurer** (corpus utilisés pour les essais, jamais livrés dans le kit) :
- **Tests de sécurité de `CodeQL`** (`MIT`), classés par faille et par langage : Java, Python, JS, Go et Rust. Pour Rust, 18 dossiers, dont injection SQL (CWE-089), commande (CWE-078), chemin (CWE-022) et XSS (CWE-079).
- **`OWASP Benchmark`**, avec résultats attendus : Java (`GPL-2.0`) et Python (`GPL-3.0`).
- **Applications volontairement vulnérables** : `Juice Shop` (`MIT`, JS/TS) et `PyGoat` (`MIT`, Python).

**4. Piloter, modifier, créer** :
- **Où vivent les règles** : chaque règle est un fichier YAML versionné dans le dépôt, avec son fichier de test à côté. Le fichier de test porte des annotations `ruleid:` (doit alerter) et `ok:` (ne doit pas alerter), prises en charge par `Opengrep` (`src/osemgrep/cli_test/Test_annotation.mli`).
- **Contrôle en CI** : `opengrep test` vérifie chaque règle, et une règle qui casse un test est refusée comme tout code.
- **Contournements** : l'option `--disable-nosem` fait ignorer les commentaires `nosemgrep` posés dans le code (cohérent avec `1.1`, contournements bloqués).
- **Lisibilité** : la sortie SARIF et `--dataflow-traces` montrent le chemin de la donnée, de la source au puits.
- **Modifier ou créer une règle** passe par une PR sur le dépôt, revue, tracée et réversible : le mode GitOps du projet.

#### Ce qu'`Opengrep` remplacerait : arbitrage outil par outil (2026-12-05)

À la demande de l'utilisateur (*« Si on admet Opengrep est-ce que l'on peut enlever certain logiciels qui deviennent redondant et qui sont seul ? Je veux un arbitrage sur ce que remplace Opengrep potentiellement pour voir si on remplace vraiment par Opengrep ou si on conserve quand même parce que ça a une utilité c'est plus rapide vraiment ou utiliser plusieurs fois »*). **Hypothèse de travail** : `Opengrep` est admis (questions 25 et 22 toujours ouvertes). Aucun binaire exécuté pour cette section ; elle s'appuie sur les faits déjà consignés plus haut.

**Principe de tri** : `Opengrep` est un moteur de **recherche de failles par règles écrites par MCA**. Il ne compile pas, ne connaît pas les types, ne lit pas les verrous de dépendances et ne valide pas de schéma. Un outil n'est retiré que s'il fait **le même travail** et qu'`Opengrep` le fait **au moins aussi bien sans règles à écrire en plus**. Un outil qui tourne déjà (même binaire, quelques millisecondes) et dont les règles sont prêtes n'est pas retiré pour la seule symétrie.

| Outil | Rôle aujourd'hui (réel ou prévu) | Même travail qu'`Opengrep` ? | Verdict | Nature |
|---|---|---|---|---|
| Plugins JS de `Biome` (SAST JS/TS) | Prévu, jamais essayé (questions 16 et 17) | Oui, en moins bien (un seul fichier, non mesuré ; `Opengrep` mesuré 5/5) | **Retiré** si `25.3` ; reste premier choix si `25.2` | Suit la question 25 |
| `SpotBugs` + `Find Security Bugs`, `OpenTaint` (SAST Java/Kotlin) | Prévus, rien en place (question 24) | Oui ; eux exigent de compiler (et 16 Go pour `OpenTaint`) | **Retirés** : la question 24 tombe | Déduite |
| `Foxguard`, `Nyx`, `Joern` (SAST Python et Rust) | Candidats d'un essai comparatif, rien en place | Oui | **Plan B documenté**, essai non mené | Tranchée (`29.1`) |
| `Pysa` (Python, option `25.4`) | Option, rien en place | Oui, plus profond en Python | **Retiré** : second binaire OCaml et Python dans l'outillage, disproportionné (règle n° 4) | Déduite |
| `gosec` (SAST Go) | Prévu, standard du marché | Oui en théorie | **Gardé** ; `Opengrep` ne tourne pas sur Go | Tranchée (`27.1`) |
| Courte liste `Ruff S` (motifs Python) | Prévue, dans le binaire `Ruff` déjà lancé pour la qualité | En partie (motifs simples) | **Gardée** pour les appels dangereux ; `Opengrep` seulement pour le suivi de la donnée | Tranchée (`28.1`) |
| `Biome` (`correctness`), `golangci-lint` + `go vet`, `Ruff` + `ty`, `Clippy`, `Error Prone`, compilateur K2, `Detekt` | Détection des **bugs** (qualité) | **Non** : ils s'appuient sur les types ou la compilation ; `Opengrep` ne voit que la forme du code | **Gardés** ; la question 23 (où compiler) reste entière | Déduite |
| `osv-scanner`, `govulncheck`, `cargo-deny` | Failles connues des **dépendances** et licences | **Non** : `Opengrep` ne lit ni les verrous ni les bases de CVE | **Gardés** | Déduite |
| `Trivy` (`config` + SBOM) | Erreurs de configuration `Dockerfile` et manifestes, SBOM CycloneDX | **Non** pour le SBOM ; pour `config`, `Opengrep` lit `Dockerfile` et YAML mais sans aucune règle prête, alors que `Trivy` a son catalogue intégré | **Gardé** (le SBOM l'impose de toute façon) | Déduite |
| `Kubeconform` | Validité des manifestes face aux schémas Kubernetes | **Non** : validation de schéma, pas recherche de motifs | **Gardé** | Déduite |

**Bilan** : `Opengrep` remplace uniquement des outils **prévus mais jamais installés** (plugins `Biome`, `SpotBugs`/FSB, `OpenTaint`, `Foxguard`/`Nyx`/`Joern`, `Pysa`). Il ne remplace **aucun outil déjà acquis** dans la matrice. Les deux recouvrements réels (Go et motifs Python) et le sort de l'essai comparatif sont tranchés : questions 27, 28 et 29.

##### Question 27 — En Go, garder `gosec` ou confier aussi la recherche de failles à `Opengrep` ?

**Tranchée (`27.1`)** le 2026-12-05 (*« 27. 1 / 28. 1 / 29. 1 »*), applicable si `Opengrep` est admis.

- **Présentation fonctionnelle** :
  1. *De quoi parle-t-on ?* Quand une PR touche une application Go, la plateforme cherche les failles graves (SQL, commande, chemin, XSS) et escalade vers l'administrateur ; l'agent IA rejoue le contrôle avant de pousser.
  2. *Problème* : si `Opengrep` est admis, deux outils savent faire ce travail en Go. **Problème A** : en garder deux, c'est deux comportements d'erreur à qualifier. **Problème B** : passer à `Opengrep` en Go, c'est réécrire des règles que `gosec` fournit déjà.
  3. *Ce qu'on veut* : un seul outil de failles en Go, le plus sûr pour le moins d'effort.
  4. *Réponses* :
     - **27.1 (Recommandée) — Garder `gosec`** : règles prêtes et éprouvées (suivi de la donnée `G701`–`G710`), écrit en Go (E2), standard reconnu (E5), il s'appuie sur les types Go, donc plus précis qu'une recherche de motifs. `Opengrep` ne tourne pas sur Go.
     - **27.2 — `Opengrep` partout, `gosec` retiré** : une seule façon d'écrire les règles sur les six langages ; en échange, MCA écrit et qualifie des règles Go en plus, sans gain de détection attendu.
- *Pour les développeurs* : `27.1` alertes `gosec` connues ; `27.2` alertes au format commun. *Pour l'administrateur* : `27.1` deux outils de failles (un pour Go, un pour le reste) ; `27.2` un seul. *Pour les applications* : `27.1` couverture Go immédiate ; `27.2` couverture Go retardée jusqu'à l'écriture des règles. *Coût et réversibilité* : `27.1` nul ; `27.2` règles à écrire ; tous deux réversibles.
- **Si l'utilisateur ne décide pas** : `27.1` (matrice actuelle).
- **Recommandation** : **`27.1`**. Le gain de « moteur unique » ne compense pas la perte de règles prêtes et typées dans le langage du projet.
- **Tâches** : rien de bloqué dans MCA-411 (Go n'est pas dans le lot JS/TS) ; cadre MCA-160.
- **Détails techniques pour l'agent** : `gosec v2.30` hors `golangci-lint`, `-nosec=true`, erreur d'analyse ⇒ « indisponible » (ligne Go/SAST de la matrice).

##### Question 28 — En Python, garder la courte liste `Ruff S` à côté d'`Opengrep` ?

**Tranchée (`28.1`)** le 2026-12-05 (*« 27. 1 / 28. 1 / 29. 1 »*), applicable si `Opengrep` est admis.

- **Présentation fonctionnelle** :
  1. *De quoi parle-t-on ?* Sur une application Python, deux sortes de failles : les **appels dangereux en eux-mêmes** (`eval`, `pickle`, `yaml.load`, `shell=True`, vérification TLS coupée) et les **chemins de donnée** (une saisie utilisateur qui finit dans une requête SQL ou une commande).
  2. *Problème* : `Ruff S` voit les premiers instantanément mais pas les seconds ; `Opengrep` voit les seconds, et les premiers seulement si MCA réécrit ces règles. Si les deux signalent la même chose, l'utilisateur reçoit deux alertes, voire deux escalades.
  3. *Ce qu'on veut* : les deux sortes de failles couvertes, une seule alerte par faille.
  4. *Réponses* :
     - **28.1 (Recommandée) — Les deux, avec partage strict** : `Ruff S` garde les appels dangereux (règles prêtes, coût nul car `Ruff` tourne déjà pour la qualité, en millisecondes, aussi dans l'agent IA) ; `Opengrep` ne reçoit que des règles de chemin de donnée. Aucune règle n'est en double.
     - **28.2 — `Opengrep` seul** : la liste `Ruff S` est réécrite en règles `Opengrep` ; un seul rapport de failles, mais du travail en plus pour retrouver ce que `Ruff` donne déjà.
- *Pour les développeurs* : `28.1` deux sources d'alertes, chacune sur son terrain ; `28.2` une seule. *Pour l'administrateur* : `28.1` rien de plus à installer ; `28.2` plus de règles à maintenir. *Pour les applications* : couverture équivalente une fois les règles écrites. *Coût et réversibilité* : `28.1` nul ; `28.2` modéré ; réversibles.
- **Si l'utilisateur ne décide pas** : `28.1`.
- **Recommandation** : **`28.1`** : on n'écrit pas ce qui existe déjà gratuitement, et le partage par famille évite les doublons.
- **Tâches** : aucune dans MCA-411 ; cadre MCA-160.
- **Détails techniques pour l'agent** : familles `Ruff S` retenues (`S307`, `S301`, `S506`, `S602`, `S501`…) consignées dans la qualification ; les règles `Opengrep` Python en mode `taint` uniquement.

##### Question 29 — Abandonner l'essai comparatif `Foxguard` / `Nyx` / `Joern` ?

**Tranchée (`29.1`)** le 2026-12-05 (*« 27. 1 / 28. 1 / 29. 1 »*), applicable si `Opengrep` est admis.

- **Présentation fonctionnelle** :
  1. *De quoi parle-t-on ?* Un essai hors ligne prévu pour départager les moteurs de suivi de flux non-OCaml en Python et Rust.
  2. *Problème* : avec `Opengrep` admis, l'essai n'a plus de case à combler ; le faire quand même coûte un corpus Python et Rust et trois outils à qualifier. Mais `Opengrep` n'est mesuré qu'en JS/TS : s'il échoue en Rust ou en Python, il faudra une solution de secours.
  3. *Ce qu'on veut* : ne pas payer un essai inutile sans se retrouver sans recours.
  4. *Réponses* :
     - **29.1 (Recommandée) — Plan B documenté** : l'essai n'est pas mené. Les trois candidats restent notés ici ; l'essai n'est rouvert que pour le langage où la mesure d'`Opengrep` (MCA-160) échouerait.
     - **29.2 — Essai mené quand même** : comparaison réelle sur le même corpus, utile pour confirmer le choix, au prix d'un lot entier.
     - **29.3 — Abandon définitif** : les candidats sortent de l'étude.
- *Pour les développeurs et les applications* : aucun effet visible dans les trois cas tant qu'`Opengrep` tient ses mesures. *Pour l'administrateur* : `29.1` et `29.3` aucun outil de plus ; `29.2` du temps d'essai. *Coût et réversibilité* : `29.1` nul, réversible ; `29.2` un lot ; `29.3` nul, mais une recherche à refaire en cas d'échec.
- **Si l'utilisateur ne décide pas** : `29.1`.
- **Recommandation** : **`29.1`**.
- **Tâches** : aucune dans MCA-411.
- **Détails techniques pour l'agent** : protocole de l'essai et faits sur les candidats dans « Vérification du cas 2 et comparatif des moteurs de suivi de flux ».

#### Recouvrements avec Opengrep après les revues du 5 décembre

Lors d'une demande de fusion, MCA doit expliquer quel défaut empêche la fusion et permettre à l'agent de réparation de rejouer le même contrôle. Opengrep est admis pour rechercher les failles dans le code source. Le choix restant porte sur les contrôles complémentaires qui méritent de tourner à ses côtés, les cas où un même appel déclencherait deux diagnostics et les vérifications nécessaires avant de livrer le kit hors ligne.

Aujourd'hui, la CI applicative utilise OSV pour les dépendances puis SonarQube selon le contrat du projet. Les cinq règles JS/TS d'Opengrep ont été éprouvées en L0 bis et attendent leur intégration dans MCA-411. Pour Go, Python, Rust, Java et Kotlin, la matrice ci-dessous décrit la cible de MCA-160. Les règles des projets s'écrivent au besoin, conformément à la décision du 5 décembre.

##### Matrice proposée des six langages

| Langage | Bugs et qualité à conserver | Failles dans le code | Dépendances et inventaire | Recouvrement à traiter |
|---|---|---|---|---|
| JS/TS | Biome pour les bugs, y compris les incompatibilités React | `Biome noGlobalEval` bloquant sur tout `eval()` direct (`31.4`, `11.1`) ; `Opengrep` sur les flux couverts par les règles MCA (sans règle `eval` en double, `30.1`, `31.4`) ; 5 autres règles `security` sûres de `Biome` en informatif | OSV et verrou npm | Tranché (`30.1`, `31.4`) : greffons GritQL retirés ; `eval()` direct porté par `Biome noGlobalEval` seul ; `Opengrep` couvre SQL, commande, chemin, XSS DOM (et au besoin formes indirectes `new Function` / `setTimeout(chaîne)`). |
| Go | `golangci-lint` et `go vet` | `gosec` autonome (27.1) | OSV et `govulncheck` informatif sur les appels | Un seul passage `gosec`. Laisser `errcheck` traiter les erreurs ignorées (`G104`). Garder `G101` hors de la liste d'escalade de l'analyse du code. |
| Python | Ruff et `ty` | Courte liste `Ruff S` pour les appels ciblés (28.1), Opengrep pour les flux | OSV et verrou Python | Exclure `S608` et `S105`–`S107` de la liste de blocage. Lors de l'ajout d'une règle Opengrep, vérifier le partage avec Ruff sur la désérialisation (`S301`) et les commandes (`S602`). Question 32 pour Pysa. |
| Rust | Compilateur et Clippy | Opengrep sur les flux couverts par les règles actives | OSV et `cargo-deny` | Clippy ne fait pas le même travail. Miri et `cargo-geiger` signalent d'autres risques. Nyx et Joern restent des recours documentés si un besoin apparaît (29.1). Foxguard ne suit pas les données en Rust. |
| Java | `javac`, Error Prone et NullAway selon le projet | Opengrep avant compilation sur les règles actives. Contrôles de sécurité Java utiles d'Error Prone à la compilation jusqu'à couverture équivalente | OSV et CycloneDX Maven, miroir local à concevoir | Le recouvrement avec Error Prone est partiel. Retirer un contrôle Java seulement si une règle active reprend le même cas avec le verdict voulu. Questions 23 et 33. |
| Kotlin | Compilateur K2 et Detekt informatif | Opengrep sur les règles Kotlin actives | OSV, verrous Gradle et CycloneDX Gradle | Error Prone ne couvre pas Kotlin. Le suivi d'un trajet qui traverse Java et Kotlin reste à établir. Questions 23 et 33. |

Deux résultats d'essai permettent de chiffrer le recouvrement JS/TS. Sur les cinq cas du corpus, Opengrep et le groupe natif Biome ont signalé le même cas sur cinq (`eval`). Avec les quatre greffons GritQL essayés, Biome a signalé les cinq, avec quatre faux blocages sur les quatre usages sains à constantes. Opengrep a signalé les cinq, sans signalement sur les témoins corrigés, ainsi qu'un trajet inter-fichiers supplémentaire avec le mode activé. Ces chiffres décrivent le corpus et les règles essayés. Les futurs greffons JavaScript de Biome n'ont pas été évalués. Voir `docs/architecture/options/sast-market-study.md` §6.1–6.2.

Les contrôles suivants gardent chacun leur rôle :

- **Secrets**. `core.ScanSecrets` vérifie les correctifs de l'agent avant publication. Son existence ne démontre pas une couverture des demandes de fusion humaines. Garder `Biome noSecrets` hors du profil MCA et laisser la recherche générique de secrets hors du lot Opengrep.
- **Infrastructure et GitOps**. Garder les contrôles actuels sur les fichiers du dépôt, puis utiliser le même rendu Helm ou Kustomize pour vérifier la validité des schémas avec Kubeconform et les défauts de configuration avec Trivy. Le rapport CycloneDX inventorie les dépendances du dépôt. Le scan de l'image produite relève de MCA-413.
- **Rejeu de la porte**. Proposer le même binaire, les mêmes règles et options en CI et dans les deux images capables d'héberger la réparation IA. Le scanner isolé a atteint 414 Mio sur ARM64 et 527 Mio sur AMD64 émulé sur le petit corpus. La marge avec OpenHands reste à vérifier dans le worker, limité à 2 Gio par défaut et porté à 3 Gio dans l'image navigateur si la limite de départ vaut 2 Gio. Une analyse incomplète ou interrompue donne un rapport `infra` et suit la reprise technique avant publication du correctif. Un repli intra-fichier réservé au worker manquerait un cas déjà observé en CI.
- **Restitution**. Attribuer une opération commune à un seul contrôle bloquant. Si deux entrées distinctes atteignent la même opération, regrouper la présentation et conserver les deux chemins. La gravité d'escalade suit la règle MCA, le groupe `security` d'un linter ne la fixe pas.
- **Autres moteurs**. Conserver l'exclusion de Bearer, Semgrep CE, Sighthound et du moteur CodeQL. Les modèles publics de CodeQL restent des sources possibles pour écrire des règles, sous réserve de leur provenance. Foxguard peut servir de recours documenté hors Rust selon le besoin. Un même identifiant de famille de faille ne démontre pas l'équivalence de deux règles.
- **Retrait du serveur**. La décision 1.1 reste conditionnée à la preuve de bascule et de retour arrière. La couverture des tests reste prise en charge par LCOV (2.1). Le gain immédiat des questions 30, 32 et 33 est d'éviter l'intégration d'outils supplémentaires.

Les questions 30 à 34 ci-dessous remplacent leur première formulation. La cible recommandée est la variante 25.3, un moteur commun de suivi de données hors Go, complété par les contrôles natifs qui ont un rôle distinct. Les autres variantes de la question 25 restent des repères historiques. Les questions 18 à 21 portent sur le kit CI. La question 23 relève de MCA-160 et la piste mono-nœud C6 reste à étudier ultérieurement.

##### Question 30 — Confier la recherche de failles JS/TS à Opengrep sans greffons Biome ?

**Tranchée (`30.1`)** le 2026-12-05 (*« 30. 1 »*). Greffons SAST `Biome` retirés ; questions 16 et 17 closes sans objet.

Le développeur reçoit un verdict sur les failles de sa demande de fusion. Les deux pistes couvrent les mêmes cinq cas du corpus avec les règles essayées. L'équipe cherche un seul jeu de règles pour la démo, capable de suivre une donnée entre fichiers. La décision fixe la portée du remplacement de SonarQube.

- **30.1 (recommandée) — Retirer les greffons de la cible.** Biome conserve les bugs et les diagnostics natifs retenus en question 31. Les développeurs gardent un verdict sur les flux déjà éprouvés, l'administrateur maintient un seul jeu de règles de flux et la démo garde la détection entre fichiers. Le coût est celui de l'intégration d'Opengrep, déjà prévu par son admission. Les questions 16 et 17 deviennent sans objet.
- **30.2 — Garder les greffons Biome en premier choix.** Les développeurs utiliseraient des règles propres à JS/TS, l'administrateur maintiendrait un second mécanisme pour les autres langages et la démo dépendrait d'un nouveau travail sur les greffons. Ce choix rouvre la qualification des questions 16 et 17 et la discussion sur la campagne écartée. Il reste réversible.

Sans décision, la cible de la porte JS/TS reste ouverte. Les travaux d'accélération indépendants ne dépendent pas de ce choix.

##### Question 31 — Quel usage d'`eval` doit faire échouer une demande de fusion JS/TS ?

**Tranchée (`31.4`)** le 2026-12-05 (*« 31. 4 »*). Tout appel direct à `eval()` est bloqué par `Biome` (`noGlobalEval` mappé en `security_critical` `11.1`), la règle YAML `eval` redondante est retirée d'`Opengrep`, les cinq autres règles `security` sûres de `Biome` restent en informatif et `noSecrets` reste exclue.

*Enrichie le 2026-12-05 à la demande de l'utilisateur : utilité réelle de `Biome` (reste-t-il juste pour `eval` ?) et vérification sur Internet des bonnes pratiques du marché sur `eval()`.*

- **Présentation fonctionnelle** :
  1. *De quoi parle-t-on fonctionnellement ?* Sur un projet JavaScript ou TypeScript, deux outils tournent déjà côte à côte : `Biome` (qui remplace le cœur « bugs » de SonarQube en ~50 ms : `x === NaN`, promesses oubliées, variables non déclarées, erreurs React…) et `Opengrep` (qui cherche les failles de sécurité en suivant les données). **`Biome` ne reste absolument pas juste pour `eval`** : `Opengrep` ne sait pas remplacer un linter de bugs JS/TS. La question porte uniquement sur la manière de traiter l'appel `eval()` sans créer deux alertes sur la même ligne.
  2. *Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?*
     - **Problème A (doublon évité)** : si `Biome` et `Opengrep` signalent tous deux `eval()`, le développeur reçoit deux diagnostics sur la même ligne.
     - **Problème B (bonnes pratiques vérifiées sur Internet — MDN, MITRE CWE-95, OWASP, ESLint, Biome)** : contrairement à `db.query()` ou `readFile()` qui ont des usages légitimes partout, `eval()` direct est universellement déconseillé **même avec une constante** (MDN *« Never use direct `eval()`! »*) pour quatre raisons indépendantes des entrées utilisateur : surface d'injection directe (**CWE-95** : exécution dans la portée locale complète, RCE en Node.js / XSS navigateur), coût de performance (appel à l'interpréteur), désactivation des optimisations du moteur JS et incompatibilité avec une politique de sécurité navigateur stricte (**CSP** sans `'unsafe-eval'`). MITRE CWE-95 et OWASP recommandent en priorité d'**éliminer `eval()` par refactorisation** (`JSON.parse()`, `obj[key]`/`Map`, fonctions fléchées, parseur d'expressions dédié) plutôt que de filtrer ses arguments. C'est pourquoi **ESLint (`no-eval`)** et **Biome (`noGlobalEval`)** interdisent tout `eval()` direct par défaut (`recommended: true`), avec quasi zéro faux positif en pratique.
  3. *Quel problème veut-on résoudre ?* Appliquer une politique unique, claire et sans doublon sur `eval()`, en choisissant entre l'interdiction directe standard du marché (via `Biome`, déjà présent) ou le blocage limité aux flux non fiables reconnus (via `Opengrep`).
  4. *Quelles sont, fonctionnellement, les réponses proposées ?*
     - **31.4 (Recommandée après vérification des bonnes pratiques) — Interdire tout appel direct à `eval()` via `Biome` (`noGlobalEval` bloquant, escalade `11.1`) et retirer la règle `eval` d'`Opengrep`** :
       - *Développeurs* : une seule alerte, alignée sur MDN/OWASP/CWE-95/ESLint et symétrique à Python (`Ruff S307`, `28.1`) ; les rares usages d'`eval` sur constante doivent être remplacés par une écriture sûre (`JSON.parse()`, etc.).
       - *Administrateur* : zéro règle YAML à maintenir pour `eval()`, zéro angle mort si une source n'est pas modélisée ; `Opengrep` se concentre sur les flux (SQL, commande, chemin, HTML DOM et au besoin `new Function` / `setTimeout(chaîne)`).
       - *Applications* : compatibilité CSP stricte et aucun `eval()` direct laissé en place.
     - **31.1 — Bloquer uniquement un flux non fiable reconnu vers `eval()` via `Opengrep` (`noGlobalEval` désactivée dans `Biome`)** :
       - *Développeurs* : une seule alerte ; un appel `eval("constante")` reste autorisé sans bloquer (fidèle au jeu d'essai initial de la démo).
       - *Administrateur* : réutilise la règle `Opengrep` déjà écrite, mais accepte un angle mort si une source d'entrée n'est pas dans la règle.
       - *Applications* : utile seulement si une application existante repose volontairement sur `eval` à constante.

Dans les deux options, les cinq autres règles `security` sûres de `Biome` (`noScriptUrl`, `noBlankTarget`, `noDangerouslySetInnerHtml`, `noDangerouslySetInnerHtmlWithChildren` — erreur React — et `useIframeSandbox`) restent actives en informatif, et `noSecrets` reste exclue.

Sans décision, le verdict `eval` du profil JS/TS reste ouvert. Les deux options sont totalement réversibles par le profil et les règles versionnées.

- **Détails techniques et sources primaires vérifiées (2026-12-05)** : [MDN — `eval()` (Never use direct `eval()`!)](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/eval#never_use_direct_eval!) · [MITRE CWE-95 (Eval Injection)](https://cwe.mitre.org/data/definitions/95.html) · [ESLint `no-eval`](https://eslint.org/docs/latest/rules/no-eval) · [ESLint `no-implied-eval`](https://eslint.org/docs/latest/rules/no-implied-eval) · [Biome `noGlobalEval`](https://biomejs.dev/linter/rules/no-global-eval/) · [Erreur React 60](https://react.dev/errors/60). En cas de choix `31.4`, `mca-ci-step` mappe `lint/security/noGlobalEval` sur la gravité `security_critical` (`11.1`) et retire la règle YAML `eval` redondante du pack `Opengrep` JS/TS (qui conserve SQL, commande, chemin et XSS DOM, ainsi que les formes indirectes `new Function` / `setTimeout(chaîne)` si ajoutées au besoin).

##### Question 32 — Ajouter Pysa au contrôle des projets Python ?

**Tranchée (`32.1`)** le 2026-12-05 (*« 32. 1 »*). `Pysa` non ajouté, gardé en recours documenté.

Ruff couvre déjà certains appels en Python et Opengrep est prévu pour les flux. Pysa ajoute un second moteur, ses modèles et leur maintenance. L'objectif est de n'ajouter ce coût qu'en présence d'un besoin Python concret.

- **32.1 (recommandée) — Garder Pysa en recours documenté.** Les développeurs travaillent avec Ruff et les règles Opengrep utiles au projet, l'administrateur livre un seul moteur de flux et les applications peuvent motiver un recours si un cas reste mal couvert.
- **32.2 — Ajouter Pysa.** Les développeurs bénéficient de sa modélisation Python, l'administrateur entretient un moteur OCaml et un environnement de plus, et les projets doivent maintenir deux périmètres d'analyse. L'option demande de rouvrir l'exception OCaml, limitée à Opengrep.

Sans décision, Pysa reste hors du kit. Les choix Python concernent MCA-160 et ne bloquent pas la démo JS/TS. Les deux voies sont réversibles.

##### Question 33 — Ajouter SpotBugs et Find Security Bugs aux contrôles Java et Kotlin après compilation ?

**Tranchée (`33.1`)** le 2026-12-05 (*« 33. 1 »*). `Opengrep` seul pour le SAST JVM, `SpotBugs` retiré aussi de la qualité Java, question 24 close sans objet.

Les outils qui compilent et ceux qui lisent les sources peuvent voir des défauts différents. Ajouter un moteur de sécurité après compilation alourdirait la chaîne, tandis que retirer un contrôle Java existant de la cible avant que son remplaçant soit prêt ouvrirait un trou. La décision fixe les outils à prévoir pour les projets JVM.

- **33.1 (recommandée) — Garder Opengrep comme moteur de flux standard.** Les développeurs conservent les contrôles Java utiles d'Error Prone tant qu'une règle active ne couvre pas le même cas. L'administrateur n'ajoute pas SpotBugs, Find Security Bugs ni OpenTaint au kit standard. Les applications Kotlin ont leurs propres règles sur sources. Si cette option est retenue, aligner aussi la colonne qualité pour éviter de réintroduire SpotBugs et clore la question 24.
- **33.2 — Ajouter SpotBugs et Find Security Bugs après compilation.** Les développeurs obtiennent des diagnostics supplémentaires sur le code compilé. L'administrateur maintient un job et un catalogue en plus. La couverture et les recouvrements restent à établir selon les projets, notamment en Kotlin.

Sans décision, le choix reste ouvert en MCA-160, sans effet sur la démo JS/TS. Les deux options sont réversibles. La désérialisation, le chiffrement faible et JNDI restent des familles à couvrir selon les projets. Error Prone intervient à la compilation Java. Sa règle de désérialisation est listée comme expérimentale par l'amont. [Contrôles Error Prone](https://errorprone.info/bugpatterns).

##### Question 34 — Valider la liste bloquante Trivy sur les vrais rendus lors du câblage CI ?

**Tranchée (`34.4`)** le 2026-12-05 (*« 34. 4 »*). Preuves L0 réutilisées, L0 limité aux nouveautés du kit, liste bloquante `trivy config` vérifiée sur les vrais rendus au câblage L6.

La décision 14.1 prévoit une courte liste de défauts de configuration qui empêchent la fusion, qualifiée en L0. La consigne du 5 décembre abandonne les campagnes de détection. Vérifier le lancement du kit livré et vérifier que le pipeline applique le verdict attendu à nos propres déploiements répondent à deux problèmes différents. Le changement soumis à confirmation porte sur le moment et le support de la vérification Trivy.

- **34.4 (recommandée, variante 34-A des revues) — Réutiliser L0 et vérifier Trivy au câblage.** Pour l'administrateur, reprendre les preuves acquises puis vérifier les éléments nouveaux du kit réel, dont l'outil de rendu et les schémas retenus. Les preuves hors ligne existantes couvrent l'AMD64 émulé. Restent à établir la preuve AMD64 native prévue pour la livraison et la vérification de signature Opengrep. Pour les développeurs et leurs applications, vérifier à l'intégration L6 que la courte liste critique et le verdict CI concordent sur les vrais rendus Helm, Kustomize et le Dockerfile de la démo. Aucun corpus comparatif supplémentaire.
- **34.1 — Fixer la liste critique sur le catalogue.** Garder les vérifications du kit livré. L'administrateur choisit les règles sur le catalogue, les développeurs découvrent un éventuel faux blocage lors d'une demande de fusion et une application peut attendre une correction de la politique.
- **34.3 — Garder la validation de la liste en L0.** Les développeurs et l'administrateur gardent le point de contrôle antérieur à l'intégration, au prix d'une qualification séparée du câblage réel. La vérification du kit reste requise.

Sans confirmation, le placement de la vérification prévu en 14.1 reste la référence. L'arbitrage concerne l'intégration Trivy et ses critères de validation, indépendamment des travaux d'accélération. Pour la révision du plan, le L0 a relevé que `trivy config` rejette `--offline-scan` et qu'un constat critique peut apparaître dans le rapport JSON avec un statut de sortie 0. Le calcul du verdict bloquant doit suivre le rapport et la politique MCA.

#### Question 16 — Quelle couverture de sécurité sur le code applicatif (SAST) voulez-vous avec `Biome 2.6.10` seul dans MCA-411 ?

**Close sans objet** le 2026-12-05 (décision `30.1` : `Opengrep` retenu sans greffons `Biome`).

*Option historique liée à la piste des greffons Biome. Voir la question 30 pour la recommandation actualisée.*

- **Présentation fonctionnelle** :
  1. *De quoi parle-t-on fonctionnellement ?* Quand un développeur ou Renovate ouvre une PR applicative JS/TS, la chaîne CI exécute les contrôles statiques (rejoués à l'identique en local par le worker IA avant tout push). **`Opengrep` (OCaml) étant écarté** et **Biome 2.6.10** étant déjà acquis pour les bugs (`title === NaN`), il reste à décider si **Biome seul** peut aussi assurer une détection SAST pertinente sur les **5 familles de failles applicatives** (injection SQL, commande système, `eval`, accès fichier non maîtrisé, XSS DOM) **sans bloquer le code sain**, ou s'il vaut mieux assumer l'absence de SAST applicatif hors règles natives de Biome.
  2. *Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?*
     - **Problème A (règles `security` natives trop étroites et faux blocages de GritQL pur)** : le groupe `security` natif de Biome 2.6.10 ne comporte que 7 règles JS/TS (dont `noGlobalEval` utile et `noSecrets` bruyant déconseillé par Biome lui-même) et ne couvre ni SQL, ni commande, ni chemin, ni `innerHTML`. Les 4 greffons **GritQL** testés dans `docs/sast.md` n'ont **aucun accès au modèle sémantique** de Biome (`biomejs.dev/linter/plugins/`), ce qui explique les **`4/4` faux blocages** sur du code sain utilisant des constantes locales (`const label = "preview"`) — inacceptables dans la boucle Renovate + IA.
     - **Problème B (capacités réelles vs limites de Biome v2.6)** : la documentation officielle de **Biome v2.6** (oct. 2026, Developer Preview) introduit des **plugins JavaScript/TypeScript exécutés directement dans le binaire Rust par le moteur `boa` embarqué (zéro Node.js, 100 % hors ligne)** avec accès au **`SemanticModel` (`ctx.model.binding(...)`)** et au chemin du fichier. Cela peut potentiellement éliminer les faux blocages sur constantes locales et suivre des variables simples dans un même fichier, **mais Biome n'a pas de suivi de flux inter-fichiers (taint), pas encore de graphe de contrôle (CFG) ni d'inférence de types exposés aux plugins JS, aucune roadmap SAST officielle, et reste limité à l'écosystème Web (JS/TS/HTML/CSS/JSON/YAML/Markdown)**.
  3. *Quel problème veut-on résoudre ?* Vérifier factuellement (par un court essai hors ligne sur `Biome 2.6.10` + plugins JS `SemanticModel`) si **Biome seul** atteint un niveau SAST suffisant avec **`0` faux blocage sur le code sain** pour remplacer SonarQube et alimenter l'escalade `11.1`, ou si l'on documente honnêtement l'angle mort SAST (`16.3`).
  4. *Quelles sont, fonctionnellement, les réponses proposées ?*
     - **16.2 (Piste à qualifier par court essai hors ligne) — `Biome 2.6.10` seul : bugs (`correctness`) + règles `security` sans bruit + plugins JavaScript Biome v2.6 (`SemanticModel`) pour les 5 failles applicatives (exigence stricte : `0` faux blocage sur le code sain)** : 100 % Rust/Go, zéro binaire ajouté, licences MIT/Apache-2.0, zéro Node.js (`boa` embarqué), rejouable en local par l'IA. Limites assumées et documentées dans `docs/architecture/security.md` : plugins JS en Developer Preview (version Biome épinglée), analyse intra-fichier uniquement (angle mort inter-fichiers), pas de vrai moteur de taint ni d'extension vers Go/Python/Java (pour `MCA-160`, Go dispose déjà de `golangci-lint`/`gosec` et Python de `Ruff`).
     - **16.3 — `Biome 2.6.10` bugs + règles `security` natives sûres (`noGlobalEval`, `noScriptUrl`, `noDangerouslySetInnerHtml`, `noBlankTarget`, `useIframeSandbox`) sans plugins SAST sur les 4 autres familles** : démarrage immédiat sans maintenance de plugins Developer Preview, zéro faux blocage, parité (et même gain) par rapport à SonarQube Community qui n'avait pas de taint non plus, complété par `osv-scanner`, `Trivy config`/SBOM et `Kubeconform` ; abandon explicite de la détection SQL/commande/chemin/`innerHTML` dans le code applicatif (documenté comme angle mort dans `docs/architecture/security.md`).
- **Situation actuelle** : `Opengrep` (`16.1`) est écarté par décision utilisateur du 2026-12-04. L'essai précédent (`docs/sast.md` §7) n'a testé que des greffons **GritQL** (sans `SemanticModel`), d'où les `4/4` faux blocages sur constantes locales. Les **plugins JS Biome v2.6 (`ctx.model` / `SemanticModel` sous moteur Rust `boa`)** n'ont pas encore été testés hors ligne dans `biome-musl`.
- **Pourquoi c'est à l'utilisateur de décider** : choix direct entre embarquer des plugins JS Biome v2.6 (Developer Preview, intra-fichier, 0 faux blocage exigé) pour maintenir la démonstration SAST `11.1` en 100 % Rust/Go, ou se limiter aux règles natives stables de Biome (`16.3`) en assumant l'angle mort sur les 4 familles non couvertes nativement.
- **Options réalistes** :
  - **16.2** — *Ce qui se passe* : court essai hors ligne dédié aux plugins JS `Biome 2.6.10` (`{ semantic: true }`) sur le corpus + variantes + code sain (`0` faux blocage exigé). Si concluant, intégration de ces plugins dans la config Biome imposée par MCA, avec limites exactes (intra-fichier, Developer Preview, JS/TS seul) documentées dans `docs/architecture/security.md`. *Pour les développeurs* : analyse très rapide, zéro faux blocage sur constantes locales, rejouable par l'IA. *Pour l'administrateur* : 100 % Rust/Go, zéro binaire ajouté, licences MIT/Apache-2.0, escalade `11.1` démontrable sur les failles intra-fichier ; contrepartie : petit jeu de plugins JS à maintenir et API Developer Preview à surveiller lors des montées de version Biome. *Pour les applications* : couverture pragmatique intra-fichier des 5 familles critiques JS/TS (avec angle mort inter-fichiers assumé). *Coût et réversibilité* : 1 court essai hors ligne Biome seul ; totalement réversible.
  - **16.3** — *Ce qui se passe* : validation immédiate sans plugins SAST (`Biome` bugs + règles `security` natives sûres + `Trivy config`/SBOM + `Kubeconform`), répercussion de la réduction de couverture `11.1` dans `design.md`, `plan.md`, `supervision.md`, `issue.md` et `docs/architecture/security.md`. *Pour les développeurs* : analyse ~50 ms, zéro bruit, zéro règle custom. *Pour l'administrateur* : simplicité maximale, 100 % API stable, mais abandon de la détection code sur SQL/commande/chemin/`innerHTML`. *Pour les applications* : ces 4 familles de failles applicatives ne sont pas détectées en CI. *Coût et réversibilité* : coût nul ; réversible.
- **Si l'utilisateur ne décide pas** : arrêt maintenu avant intégration SAST et lots dépendants (`L3b` et suivants) ; aucun code modifié.
- **Recommandation** : exécuter d'abord le **court essai hors ligne centré sur `Biome 2.6.10` + plugins JS (`SemanticModel`)** avant de trancher entre **`16.2`** et **`16.3`** : si les plugins JS éliminent réellement les `4/4` faux blocages sur code sain tout en bloquant les failles intra-fichier et variantes dans `biome-musl` sans Node.js, **`16.2`** donne le meilleur compromis 100 % Rust/Go ; sinon repli propre sur **`16.3`**.
- **Tâches bloquées / qui peuvent avancer** :
  - **Bloquées jusqu'à essai Biome et décision** : `L3b`, `L4a`, `L4b`, `L7`, `L8a`/`L8b`.
  - **Indépendantes du choix SAST (peuvent avancer sur accord explicite)** : `L1a`, `L1b`, `L2`, `L3a`.
- **Détails techniques pour l'agent** : sources vérifiées le 2026-12-04 : `biomejs.dev/linter/plugins/`, `biomejs.dev/reference/javascript-plugins/`, `biomejs.dev/blog/biome-v2-6/`, `biomejs.dev/blog/roadmap-2026/`, `github.com/biomejs/biome/issues/11420`. Vérifier en essai hors ligne : fonctionnement du moteur Rust `boa` dans `biome-musl` (`arm64` + `amd64`) sans Node.js ni réseau, accès effectif à `ctx.model.binding(...)` + `binding.syntax()` + `binding.allWrites()`, `0` faux positif sur `sast/clean/`, `sast/fixed/`, `sast/variants-fixed/`, `sast/innocent/` et `code/demo-app/`, couverture réelle sur `positive/`, `variants-positive/` et `interfile/` (angle mort attendu), temps/RSS, et comportement sur erreur de syntaxe / `biome-ignore`.

#### Question 17 — Si vous choisissez `16.2`, que doit faire la plateforme si la qualification des plugins `Biome` échoue (`NO-GO`) ?

**Close sans objet** le 2026-12-05 (décision `30.1`).

*Option historique subordonnée à la question 16. Voir la question 30 pour la recommandation actualisée.*

*(Sans objet si vous choisissez `16.3`.)*

- **Présentation fonctionnelle** :
  1. *De quoi parle-t-on fonctionnellement ?* Avant d'intégrer les plugins JS `Biome 2.6.10` (`16.2`) dans la plateforme, un court essai hors ligne vérifie qu'ils tournent sans Node.js dans le binaire statique `biome-musl`, éliminent les faux blocages sur le code sain (`0` faux positif), détectent les failles intra-fichier et restent rapides et stables.
  2. *Quel problème observe-t-on et dans quel cas précis arrive-t-il ?* **Problème A** : si cet essai échoue sur l'un de ses critères obligatoires (par exemple faux blocages résiduels sur code sain, instabilité Developer Preview dans `biome-musl` ou limites trop fortes du `SemanticModel`), il faut savoir si l'on s'arrête pour rediscuter ou si l'on bascule directement sur `16.3` (Biome natif sans plugins SAST).
  3. *Quel problème veut-on résoudre ?* Éviter toute ambiguïté sur la conduite à tenir en cas d'échec de l'essai plugins `Biome` : protéger votre droit de regard avant toute baisse de couverture ou avancer automatiquement sur `16.3`.
  4. *Quelles sont, fonctionnellement, les réponses proposées ?*
     - **17.1 (Recommandée) — S'arrêter et revenir vers vous avant toute réduction de couverture** : si l'essai est `NO-GO`, l'exécution s'arrête et vous présente le constat exact pour décider en connaissance de cause si vous passez à `16.3`.
     - **17.2 — Basculer automatiquement sur `16.3` (`Biome` natif seul sans plugins SAST)** : si l'essai est `NO-GO`, le ticket passe directement en mode `Biome` (bugs + règles `security` natives sûres) + `Trivy config`/SBOM + `Kubeconform`, documente l'angle mort SAST dans `docs/architecture/security.md`, et enchaîne sans nouvel arbitrage.
- **Situation actuelle** : les deux revues ont exprimé deux sensibilités utiles sur ce point (Claude propose de pré-autoriser le repli vers `16.3` pour éviter un cycle supplémentaire ; Codex rappelle qu'abandonner la détection de code de `11.1` est une réduction de couverture qui mérite une décision explicite).
- **Pourquoi c'est à l'utilisateur de décider** : arbitrage entre sécurité/périmètre (ne jamais réduire la couverture sans validation) et vitesse d'exécution (éviter un arrêt supplémentaire).
- **Options réalistes** :
  - **17.1** — *Ce qui se passe* : arrêt propre en cas de `NO-GO` avec relevé factuel. *Développeurs / Applications* : aucune baisse de couverture sécurité décidée sans votre feu vert. *Administrateur* : maîtrise complète du périmètre `11.1`. *Coût et réversibilité* : 1 échange supplémentaire uniquement si l'essai échoue ; totalement réversible.
  - **17.2** — *Ce qui se passe* : bascule directe sur `16.3` si l'essai est `NO-GO`, avec mise à jour des spécifications et de `docs/architecture/security.md`. *Développeurs / Applications* : passage rapide au retrait de SonarQube, mais sans détection SAST sur SQL/commande/chemin/`innerHTML`. *Administrateur* : zéro aller-retour supplémentaire en cas d'échec. *Coût et réversibilité* : délai nul ; un plugin ou outil SAST reste ajoutable plus tard.
- **Si l'utilisateur ne décide pas** : application du défaut sûr **`17.1`** (aucune réduction silencieuse du périmètre sécurité, conforme à la règle n° 1).
- **Recommandation** : **`17.1`** — un `NO-GO` signifierait renoncer à la couverture code de `11.1`, ce qui mérite un feu vert explicite au vu de la cause réelle de l'échec.
- **Tâches bloquées / qui peuvent avancer** : ne bloque rien si `16.3` est choisie ; encadre uniquement la sortie de l'essai si `16.2` est choisie.
- **Détails techniques pour l'agent** : si `17.2` est retenue et que l'essai échoue, répercuter explicitement la bascule `16.3` dans `design.md`, `plan.md`, `supervision.md` et `issue.md` avant L3b.

#### Question 18 — Quelle base Linux pour l'image d'outillage CI ?

**Tranchée (`18.1`)** le 2026-12-05 (*« 18. 1 »*). Alpine maintenue et épinglée par empreinte.

L'administrateur livre une image qui exécute les contrôles hors ligne. Le plan antérieur favorisait Debian pour les besoins de Bearer. La cible avec Opengrep publié et les binaires retenus réouvre la voie à une base légère. La preuve sur Alpine 3.19.1 porte sur les binaires essayés, tandis que le kit final utilisera une branche maintenue. Les résultats des mêmes binaires et règles doivent concorder entre la CI et les images de réparation.

- **18.1 (recommandée) — Alpine maintenue et épinglée.** Pour les développeurs, le verdict reste identique entre CI et rejeu. L'administrateur livre une base CI légère et les applications gardent la même couverture. Alpine liste maintenant 3.25 comme branche stable prise en charge pour les dépôts main et community. Fixer la version et l'empreinte dans le plan après l'arbitrage. [Branches Alpine](https://alpinelinux.org/releases/).
- **18.2 — Debian slim épinglée.** Pour les développeurs et leurs applications, même contrôle. L'administrateur embarque une base plus volumineuse qui facilite l'ajout ultérieur d'un outil dépendant de `glibc`.

Les deux options sont réversibles et concernent uniquement l'image CI. Les bases Debian et Ubuntu des workers gardent leurs propres contraintes. Sans décision, le choix de la base du kit (L3b) reste en attente.

#### Question 19 — Livrer une image CI commune ou deux images spécialisées ?

**Tranchée (`19.1`)** le 2026-12-05 (*« 19. 1 »*). Une seule image CI unifiée `local/mca-ci-tools`.

Woodpecker lance une image pour vérifier le code et les déploiements. Les étapes GitOps appellent encore l'image CI existante alors que le plan place les nouveaux outils dans une autre. Le choix doit garantir que chacune trouve ses outils et déterminer combien d'images l'administrateur doit distribuer hors ligne.

- **19.1 (recommandée) — Une seule image `mca-ci-tools`.** Les développeurs et les applications gardent les mêmes contrôles. L'administrateur construit, archive et met à jour une seule image CI avec Opengrep, Biome et l'outillage GitOps. La réparation garde le sous-ensemble commun des outils de la porte applicative dans ses deux images.
- **19.2 — Deux images avec affectation explicite des étapes.** Les contrôles simples utilisent une image plus petite, la qualité et GitOps utilisent l'image complète. Les applications gardent les mêmes verdicts. L'administrateur distribue une archive de plus et une partie de l'outillage est dupliquée. Cette séparation peut se justifier si l'image commune cause un coût réel sur les tâches simples.

Les deux options sont réversibles. Aucun gain de démarrage n'a été démontré pour deux images sur le banc. Sans décision, l'organisation du kit et le câblage des pipelines (L3b et L5) restent ouverts.

#### Question 20 — Quel outil assemblera les déploiements Kustomize avant validation ?

**Tranchée (`20.1`)** le 2026-12-05 (*« 20. 1 »*). Binaire officiel `kustomize` épinglé.

La CI lit aujourd'hui des sources GitOps. Vérifier ce qu'Argo CD appliquera demande d'assembler d'abord les fichiers des différents environnements. Pour le développeur et son application, le besoin est un verdict fidèle au rendu réel. Pour l'administrateur, le choix porte sur le composant à maintenir hors ligne. [Documentation Kubernetes sur Kustomize](https://kubernetes.io/docs/tasks/manage-kubernetes-objects/kustomization/).

- **20.1 (recommandée) — Le binaire officiel Kustomize.** Il rend les fichiers avec une version épinglée compatible avec celle d'Argo CD. Les développeurs reconnaissent la commande usuelle, l'administrateur livre un petit binaire Go et les applications obtiennent un contrôle du manifeste rendu sans ajout à `go.mod`.
- **20.2 — La bibliothèque Go Kustomize dans MCA.** Même usage pour le développeur et l'application. L'administrateur ne distribue pas de second binaire, mais MCA porte et met à jour les dépendances de rendu dans son propre exécutable.
- **20.3 — Le client complet `kubectl`.** Même parcours, à version de rendu compatible. L'administrateur transporte et maintient le client complet pour une seule fonction de rendu.

Les trois choix sont réversibles. Sans décision, la validation des rendus Kustomize (L3b et L6) reste ouverte. Le binaire de rendu retenu et son fonctionnement hors ligne font partie du contrôle du kit en question 34.

#### Question 21 — Quels schémas Kubernetes fournir au contrôle hors ligne ?

**Tranchée (`21.1`)** le 2026-12-05 (*« 21. 1 »*). Catalogue standard complet de la version Kubernetes livrée + extensions utilisées.

Kubeconform valide les manifestes rendus à partir de schémas locaux. Le L0 a vérifié un seul type standard, Service, et trois types ajoutés par Argo CD et Gateway API. Une application qui emploie un objet standard absent d'un catalogue réduit peut voir sa fusion bloquée. Le choix fixe le coût de stockage et la maintenance nécessaire pour accueillir de nouveaux déploiements. [Schémas locaux et types personnalisés dans Kubeconform](https://github.com/yannh/kubeconform).

- **21.1 (recommandée) — Catalogue standard complet de la version Kubernetes livrée, plus schémas des extensions utilisées.** Les développeurs peuvent employer les types standards de la version du cluster. L'administrateur épingle et livre le catalogue complet en mode strict avec les schémas des extensions, notamment `Application`, `ApplicationSet` et `HTTPRoute`. Les applications restent soumises à la disponibilité de schémas pour leurs propres extensions. Le surcoût estimé dans l'étude est de l'ordre d'une dizaine de mégaoctets compressés.
- **21.2 — Liste limitée aux types utilisés par MCA, plus les mêmes extensions.** Le kit est plus léger. Quand une application introduit un autre objet standard, les développeurs attendent que l'administrateur complète et republie le catalogue.

Les deux options sont réversibles. Sans décision, le contenu exact du kit et la validation hors ligne des rendus réels (L3b et L6) restent ouverts. Vérifier la version Kubernetes effectivement livrée et épingler l'archive et son empreinte avant la bascule.

#### Question 22 — Autoriser les composants CC0 dans le kit livré ?

**Tranchée (`22.1`)** le 2026-12-05 (*« 22. 1 »*). Domaine public `CC0-1.0` accepté ; reporté dans `business-rules.md` et `docs/architecture/tech-choices/README.md`.

L'utilisateur a admis Opengrep et a demandé d'expliquer CC0. La revue de complétude a identifié cette mention dans la grammaire Clojure transitive à la révision épinglée par Opengrep 2.1.0, même si MCA n'analyse aucun projet Clojure. Le texte CC0 prévoit une renonciation aux droits d'auteur et une autorisation de repli, avec une exclusion expresse des droits de brevet et de marque. L'autorisation du moteur et la règle de licence du kit demandent chacune une trace. [Texte CC0 §2 à §4](https://creativecommons.org/publicdomain/zero/1.0/legalcode.en).

- **22.1 (recommandée) — Confirmer CC0.** Les développeurs disposent de la cible Opengrep une fois intégrée et les applications gardent le périmètre des règles retenues. L'administrateur peut livrer cette dépendance avec le moteur, ses notices et la source correspondante au titre de sa propre licence. Les autres règles de licence continuent de s'appliquer aux catalogues et aux outils.
- **22.2 — Écarter CC0.** L'administrateur ne livre pas le binaire examiné avec son composant CC0. Les développeurs et les applications gardent le contrôle actuel jusqu'à ce qu'une distribution conforme ou une autre solution soit arrêtée.

Sans confirmation, le manuel laisse CC0 ouvert et la diffusion du binaire examiné reste en attente. La règle est réversible avant diffusion. Pour adapter la référence après décision, voir « Licences des outils intégrés à MCA » dans `docs/manuals/administrator/business-rules.md`. [Arborescence Opengrep au tag 2.1.0](https://github.com/opengrep/opengrep/tree/v2.1.0/languages/lisp/tree-sitter).

#### Question 23 — Où vérifier le code des projets Java, Kotlin et Rust, dont les meilleurs outils doivent compiler le projet ?

**Tranchée (`23.1`)** le 2026-12-05 (*« 23. 1 »*). Contrôle entièrement automatisé en deux temps (sources avant exécution rejoué par l'IA, puis job CI isolé après compilation), avec visibilité complète dans Forgejo si un humain souhaite consulter ou donner son avis.

- **Présentation fonctionnelle** :
  1. *De quoi parle-t-on fonctionnellement ?* Quand une PR arrive sur un projet Java, Kotlin ou Rust (MCA-160), la plateforme vérifie le code avant de lancer les tests. L'agent IA qui répare une PR rejoue cette même vérification sur sa machine avant de pousser son correctif. Cet agent dispose de 2 Go de mémoire, partagés avec OpenHands.
  2. *Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?*
     - **Problème A** : les outils de référence de ces langages (`Error Prone`, compilateur Kotlin K2, `Clippy`, `SpotBugs`) travaillent sur le projet compilé. Compiler exécute déjà du code du projet (scripts Gradle, processeurs d'annotations, `build.rs`). C'est contraire à la règle actuelle : vérifier avant toute exécution du code proposé.
     - **Problème B** : une compilation JVM ou Rust dépasse souvent les 2 Go de l'agent IA, qui ne peut donc pas rejouer ces contrôles à l'identique.
     - **Ce qui marche déjà** : en JS/TS, Go et Python, tout se vérifie sur les sources, vite et dans 2 Go.
  3. *Quel problème veut-on résoudre ?* Garder les meilleurs outils sur ces trois langages sans exécuter de code non vérifié hors d'un environnement isolé et sans casser la boucle de réparation par l'IA.
  4. *Quelles sont, fonctionnellement, les réponses proposées ?*
     - **23.1 (Recommandée) — Vérification en deux temps** : (1) une vérification précoce sur les sources, avant toute exécution, rejouée à l'identique par l'agent IA (dépendances vulnérables, secrets, règles sur sources) ; (2) une vérification après compilation dans un job CI isolé, sans accès réseau ni secret, dont l'agent IA reçoit le rapport au lieu de le rejouer.
     - **23.2 — Parité complète avec un agent IA plus gros** : un agent IA dédié aux langages compilés, doté de plus de mémoire (de l'ordre de 6 à 8 Go), compile et rejoue tout.
     - **23.3 — Sources seulement** : aucune compilation dans la vérification ; ces outils sont abandonnés et l'angle mort est documenté.
- **Situation actuelle** : la porte qualité prévue tourne avant `install`/tests et doit être rejouable dans le worker (`design.md` §5.2, revues du 2026-12-04) ; aucun projet compilé n'est encore inscrit.
- **Pourquoi c'est à l'utilisateur de décider** : architecture de la chaîne et sécurité (exécution de code candidat), coût en mémoire sur le Mac.
- **Options réalistes** :
  - **23.1** — *Ce qui se passe* : deux étapes dans la chaîne des projets compilés. *Pour les développeurs* : les meilleurs outils de leur langage, sans règle bruyante. *Pour l'administrateur* : aucune mémoire ajoutée à l'agent IA ; un job CI isolé de plus. *Pour les applications* : quand l'IA corrige un défaut trouvé après compilation, la CI le confirme au tour suivant (un aller-retour de plus). *Coût et réversibilité* : conception en MCA-160 ; réversible.
  - **23.2** — *Ce qui se passe* : un second profil d'agent IA, plus gros, avec JDK, Gradle et `cargo`. *Pour les développeurs* : identique à 23.1. *Pour l'administrateur* : plusieurs Go de mémoire réservés en plus et des images lourdes ; la compilation dans l'agent doit aussi être isolée. *Pour les applications* : l'IA vérifie tout avant de pousser. *Coût et réversibilité* : élevé ; réversible.
  - **23.3** — *Ce qui se passe* : seules les règles sur sources tournent. *Pour les développeurs* : peu de détection de bugs en Java, Kotlin et Rust. *Pour l'administrateur* : le plus simple. *Pour les applications* : la qualité de ces langages est surtout couverte par les tests du projet. *Coût et réversibilité* : nul ; réversible.
- **Si l'utilisateur ne décide pas** : aucun effet sur MCA-411 ; la conception de la vérification Java/Kotlin/Rust reste bloquée en MCA-160.
- **Recommandation** : **`23.1`**. C'est la seule option qui garde à la fois les bons outils, l'isolement du code non vérifié et la sobriété mémoire ; l'aller-retour supplémentaire ne touche que les défauts visibles après compilation.
- **Tâches bloquées / qui peuvent avancer** : aucune tâche de MCA-411 ; cadre de MCA-160 (cases Qualité Java, Kotlin, Rust et SAST JVM de la matrice).
- **Détails techniques pour l'agent** : levier L5 de `docs/architecture/options/static-analysis-market-study.md` §3 ; contrainte C4 ; revue Codex du 2026-12-04 (`reviews.md`, « Position de la porte et ressources ») : lier le verdict post-build au même SHA et à l'artefact produit, compter JDK, compilateur, processus fils et OpenHands dans le cgroup.

#### Question 24 — Quel outil pour chercher les failles de sécurité dans le code Java et Kotlin ?

**Close sans objet** le 2026-12-05 (décision `33.1` : `Opengrep` seul sur sources, `SpotBugs` et `OpenTaint` non ajoutés).

*Options antérieures pour MCA-160. Voir la question 33, dont l'option recommandée rendrait celle-ci sans objet.*

- **Présentation fonctionnelle** :
  1. *De quoi parle-t-on fonctionnellement ?* Pour une application Java ou Kotlin (souvent Spring) inscrite en MCA-160, la plateforme doit repérer dans le code les failles classiques (requête SQL construite avec une donnée utilisateur, commande système, accès à un fichier choisi par l'utilisateur) et déclencher l'escalade prévue pour les failles graves.
  2. *Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?*
     - **Problème A** : les outils de référence du marché (`CodeQL`, `Semgrep`, `SonarQube`) sont exclus par les règles de licences et le refus d'OCaml.
     - **Problème B** : les deux candidats libres restants ont chacun un défaut. `SpotBugs` + `Find Security Bugs` (LGPL, désormais accepté) est l'outil historique, mais sa dernière publication date de juin 2025 et il couvre mal Kotlin. `OpenTaint` (Apache-2.0/MIT) suit les flux en Java et Kotlin/Spring, mais il n'a pas atteint la version 1.0 (v0.4.6) et recommande 16 Go de mémoire par analyse.
  3. *Quel problème veut-on résoudre ?* Fixer la cible SAST de la JVM pour MCA-160, avec ses limites connues.
  4. *Quelles sont, fonctionnellement, les réponses proposées ?*
     - **24.1 (Recommandée) — `SpotBugs` + `Find Security Bugs` après compilation** : courte liste bloquante (SQL, commande, chemin) qualifiée sans faux positif, reste informatif ; couverture Kotlin partielle documentée ; `OpenTaint` réexaminé à sa version 1.0.
     - **24.2 — `OpenTaint` après compilation, en informatif** : meilleure détection Java et Kotlin/Spring, mais aucun blocage tant qu'il n'est pas stable, et 16 Go de mémoire par analyse sur le Mac.
     - **24.3 — Angle mort documenté** : pas de SAST JVM ; seuls les tests du projet et la SCA protègent ces applications.
- **Situation actuelle** : aucun projet JVM inscrit ; la matrice propose les deux candidats sans trancher. Si la question 25 retient `25.2` ou plus, `Opengrep` couvre aussi Java et Kotlin sur les sources, avant compilation et dans 2 Go ; la présente question ne porte alors que sur un complément après compilation.
- **Pourquoi c'est à l'utilisateur de décider** : niveau de couverture sécurité et coût en mémoire.
- **Options réalistes** :
  - **24.1** — *Ce qui se passe* : un outil JVM de plus dans l'étape après compilation (question 23). *Pour les développeurs* : alertes connues du marché, peu de bruit grâce à la liste courte. *Pour l'administrateur* : obligations LGPL (sources fournies) assumées ; outil peu publié à surveiller. *Pour les applications* : failles Java courantes détectées ; Kotlin partiellement. *Coût et réversibilité* : modéré ; réversible.
  - **24.2** — *Ce qui se passe* : un moteur jeune et lourd en informatif. *Pour les développeurs* : rapports plus riches, sans blocage. *Pour l'administrateur* : 16 Go par analyse et suivi des changements d'un outil pré-1.0. *Pour les applications* : aucune escalade automatique des failles graves JVM. *Coût et réversibilité* : élevé en mémoire ; réversible.
  - **24.3** — *Ce qui se passe* : rien n'est ajouté. *Pour les développeurs* : aucune alerte de sécurité sur le code. *Pour l'administrateur* : le plus simple. *Pour les applications* : failles JVM non détectées par la plateforme. *Coût et réversibilité* : nul ; réversible.
- **Si l'utilisateur ne décide pas** : aucun effet sur MCA-411 ; la case SAST Java/Kotlin reste ouverte pour MCA-160.
- **Recommandation** : **`24.1`**, qui garde une escalade démontrable sur la JVM avec un outil connu et léger, en attendant la maturité d'`OpenTaint`.
- **Tâches bloquées / qui peuvent avancer** : aucune tâche de MCA-411 ; dépend de la question 23 (`24.1` et `24.2` supposent l'étape après compilation).
- **Détails techniques pour l'agent** : FSB 1.14.0 (2025-06-17), commits de novembre 2026 non publiés ; OpenTaint v0.4.6 (2026-09-04), `max_memory: 16G`, compile le projet, archive `opentaint-full` avec JRE (revue Claude du 2026-12-04, lignes 14 et 18 du tableau des corrections).

#### Question 25 — Lever l'exclusion d'OCaml pour un moteur standard de recherche de failles ?

**Admis le 2026-12-05**, comme seule exception à l'exclusion d'OCaml. La décision est citée en §5.1 et dans `comments.md`. La variante **25.3** est recommandée après les revues du 5 décembre. La répartition concrète des contrôles entre Opengrep et les outils natifs se décide aux questions 30 à 33. La confirmation sur la dépendance CC0 relève de la question 22.

Les variantes antérieures portaient sur l'exclusion d'OCaml (25.1), Opengrep en recours derrière les greffons Biome (25.2) et l'ajout de Pysa (25.4). La branche 25.2 correspond à 30.2 et l'ajout de Pysa à 32.2. La version d'Opengrep éprouvée en L0 bis et les limites des règles sont documentées dans `docs/architecture/options/sast-market-study.md` §6.1.

#### Question 26 — Prévoir l'usage de `CodeQL`, la référence du marché sous licence GitHub payante ?

- **Présentation fonctionnelle** :
  1. *De quoi parle-t-on fonctionnellement ?* `CodeQL` est l'outil de recherche de failles le plus reconnu : il suit une donnée à travers tout le programme, sur tous les langages de la matrice. Ses règles sont publiques, mais son moteur est fermé.
  2. *Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?*
     - **Problème A (licence)** : l'usage est gratuit seulement pour le code open source hébergé sur GitHub. Pour du code privé, il faut une licence GitHub payante par contributeur actif, pensée pour des dépôts GitHub. Le moteur ne peut pas être livré dans le kit MCA.
     - **Problème B (poids)** : GitHub recommande 8 Go de mémoire même pour un petit dépôt, au-delà des 2 Go de l'agent IA. Kotlin exige de compiler le projet.
  3. *Quel problème veut-on résoudre ?* Savoir si MCA doit prévoir un emplacement pour `CodeQL`, apporté par un administrateur qui posséderait déjà la licence.
  4. *Quelles sont, fonctionnellement, les réponses proposées ?*
     - **26.1 (Recommandée) — Ne pas prévoir `CodeQL`** : il n'est ni livré ni branché. Le contrat de résultats commun (SARIF) permettrait de l'ajouter plus tard.
     - **26.2 — Branchement facultatif apporté par l'administrateur** : MCA documente comment brancher un `CodeQL` sous licence propre en CI après compilation, en informatif. L'agent IA reçoit le rapport sans le rejouer.
- **Situation actuelle** : `CodeQL` est exclu depuis l'étude (licence) ; aucun usage dans MCA.
- **Pourquoi c'est à l'utilisateur de décider** : coût de licence et périmètre du produit.
- **Options réalistes** :
  - **26.1** — *Ce qui se passe* : rien. *Pour les développeurs* : rien ne change. *Pour l'administrateur* : aucune licence à acheter, kit librement redistribuable. *Pour les applications* : la couverture reste celle des questions 16, 24 et 25. *Coût et réversibilité* : nul ; réversible.
  - **26.2** — *Ce qui se passe* : une étape facultative et une documentation de branchement. *Pour les développeurs* : rapports `CodeQL` sur les PR si l'administrateur a la licence. *Pour l'administrateur* : licence GitHub à acquérir, conditions d'usage hors GitHub à faire valider, 8 Go de mémoire ou plus par analyse. *Pour les applications* : meilleure détection du marché, sans escalade automatique (informatif, non rejoué par l'IA). *Coût et réversibilité* : conception et essai en MCA-160 ; réversible.
- **Si l'utilisateur ne décide pas** : `26.1`.
- **Recommandation** : **`26.1`**. La licence lie l'usage à GitHub et à un achat, ce qui contredit le kit autonome et redistribuable. Pour une preuve de concept, la valeur ajoutée par rapport à `25.2` ne justifie ni le coût ni la mémoire (règle n° 4) ; le contrat SARIF laisse la porte ouverte.
- **Tâches bloquées / qui peuvent avancer** : aucune tâche de MCA-411.
- **Détails techniques pour l'agent** : https://docs.github.com/en/code-security/concepts/code-scanning/codeql/about-the-codeql-cli (usage gratuit sur dépôts publics GitHub.com, code privé sous licence GitHub Code Security) ; recommandations matérielles GitHub (8 Go pour moins de 100 000 lignes) ; Rust GA depuis octobre 2025 (étude SAST §1.1).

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
  - **13.1** — *Ce qui se passe* : escalade bloquante pure sur les règles `security_critical`. *Développeurs* : motif clair dans Forgejo, correction obligatoire avant fusion. *Administrateur* : zéro nouveau mécanisme à maintenir. *Applications* : ne déploient jamais une faille de code grave automatiquement, mais attendent la correction pour recevoir un patch CVE si la faille préexiste sur `main`. *Coût et réversibilité* : coût minimal, ajout d'exceptions datées possible plus tard.
  - **13.2** — *Ce qui se passe* : ajout d'un champ `quality.static_analysis.allowed_findings` (règle + fichier + motif + date d'expiration) validé via PR `infra-gitops`. *Développeurs* : voient la dette datée et son échéance. *Administrateur* : peut débloquer une urgence CVE via GitOps sans toucher au code applicatif. *Applications* : reçoivent le patch CVE même avec une faille de code préexistante assumée temporairement. *Coût et réversibilité* : effort supplémentaire en L3a/L4a (schéma contrat + vérification d'expiration + tests), réversible.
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
  - **14.1** — *Ce qui se passe* : blocage déterministe sur schémas K8s invalides + courte liste critique `trivy config` validée en L0 (ex. conteneur privilégié, `USER root` si applicable hors témoins sains) ; le reste en informatif. *Développeurs* : savent exactement quelles fautes graves bloquent. *Administrateur* : protection réelle contre les recettes dangereuses. *Applications* : pas de déploiement de conteneur manifestement non sécurisé. *Coût et réversibilité* : faible, passage en informatif trivial.
  - **14.2** — *Ce qui se passe* : `Kubeconform` bloque les manifestes invalides, `trivy config` publie un résumé informatif uniquement. *Développeurs* : zéro blocage supplémentaire sur le `Dockerfile`. *Administrateur* : visibilité sur les faiblesses sans blocage automatique. *Applications* : une recette dangereuse peut tout de même être déployée. *Coût et réversibilité* : minimal, passage en bloquant trivial plus tard.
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
  - **15.1** — *Ce qui se passe* : zéro suppression de PVC lors de MCA-411 ; nouvelles installations propres ; `maven-cache` reste `Pending` sur l'ancien banc jusqu'à un nettoyage manuel ultérieur. *Développeurs / Administrateur* : zéro risque de suppression non demandée. *Applications* : aucun impact. *Coût et réversibilité* : totalement réversible.
  - **15.2** — *Ce qui se passe* : suppression du seul fichier `cache-for-building-pvc.yaml` et disparition du PVC `Pending` `woodpecker/maven-cache` à la synchronisation GitOps (L7). *Développeurs / Administrateur* : banc existant immédiatement débarrassé du PVC bloqué en `Pending`. *Applications* : aucun impact (jamais monté par aucun pipeline MCA). *Coût et réversibilité* : suppression irréversible de ce PVC (qui est `Pending` / non lié).
- **Si l'utilisateur ne décide pas** : application stricte du défaut sûr **`15.1`** (aucune suppression de PVC, conformément à `AGENTS.md` §2).
- **Recommandation** : **`15.1`** (respect strict du garde-fou PVC par défaut ; `15.2` est toutefois sans danger fonctionnel si l'utilisateur souhaite nettoyer son banc existant d'un coup).
- **Tâches bloquées / qui peuvent avancer** : ne bloque pas L0 ni L1a ; concerne uniquement L1b/L7.

---

#### Arbitrages issus des revues d'exécutabilité du plan (2026-12-05)

##### Question 35 — Comment mettre à jour le dépôt d'infrastructure GitOps de la plateforme existante pendant les essais ?

**Tranchée (`35.1`)** le 2026-12-05 (*« 35. 1 »*). La mise à jour d'`infra-gitops` lors du cycle court et des bascules sur banc existant passe par une vraie demande de fusion (PR) sur la forge locale, attente du contrôle automatique (`infra-check`) et fusion par l'API (avec retour arrière par PR de réversion), sans réinstallation destructive du dépôt.

##### Question 36 — Jusqu'où aller dans les essais en direct sur le cluster avant de retirer SonarQube, et quels outils de test construire pour cela ?

**Tranchée (`36.1`)** le 2026-12-05 (*« 36. 1 ok »*). Recette réelle ciblée avec 3 scénarios qualité ajoutés à `projects test-pr` (`--scenario bug-nan|integrity|security-critical`, en plus de `regression`), sans panne factice `fault quality` ni montage Renovate vulnérable sur le cluster (cas `unavailable` strict/`security-first` et `legacy-out-of-scope.js` couverts par les tests Go L4a/L4b et essais conteneur hors ligne).

- **Présentation fonctionnelle** :
  1. **De quoi parle-t-on fonctionnellement ?** Avant de supprimer définitivement SonarQube de la plateforme de test, il faut prouver sur le vrai cluster que la nouvelle chaîne d'analyse de code et de réparation automatique fonctionne correctement de bout en bout, et qu'on sait revenir en arrière si besoin. Pour déclencher ces essais sur le cluster sans demander les mots de passe à l'administrateur ni manipuler la forge à la main, la plateforme dispose d'une commande de test qui ouvre automatiquement une fausse demande de fusion sur l'application de démonstration.
  2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
     - **Problème A (un seul scénario de test disponible aujourd'hui)** : la commande de test existante ne sait créer qu'un seul cas, une panne fonctionnelle simple sur l'application de démonstration. Elle ne sait pas provoquer sur demande un bug statique que l'IA doit réparer sans casser le comportement existant, ni une tentative de contournement par commentaire d'exclusion, ni une faille de sécurité grave qui doit escalader sans jamais être tolérée. Comme un agent ne doit pas lire les mots de passe administrateur pour fabriquer ces demandes de fusion à la main, ces preuves en direct sont aujourd'hui impossibles à jouer telles quelles.
     - **Problème B (aucune panne simulée pour un analyseur sans serveur)** : avec SonarQube, simuler une panne de l'analyseur revenait à arrêter son serveur séparé (et une commande de diagnostic savait détecter cette panne). Avec les nouveaux outils embarqués directement dans le conteneur d'exécution de la CI, il n'y a plus de serveur externe à arrêter : aucune commande n'existe aujourd'hui pour déclencher une panne simulée de l'analyseur. En créer une obligerait à introduire un interrupteur de panne artificielle dans la chaîne de la plateforme elle-même, uniquement pour les essais.
     - **Problème C (scénario « sécurité d'abord » difficile à monter sur commande)** : le mode dégradé (« sécurité d'abord ») ne s'active volontairement que lorsqu'une mise à jour automatique de dépendance corrige réellement une faille présente sur la branche principale, et le test d'un vieux défaut laissé hors zone autorisée de l'IA demande en plus de déposer un fichier fautif sur la branche principale protégée. Aucun outil ne prépare automatiquement ce montage aujourd'hui.
  3. **Quel problème veut-on résoudre ?** Choisir le bon équilibre entre la **confiance réelle sur le cluster avant de supprimer SonarQube** et le **volume d'outillage de test à développer et maintenir** (sachant que la preuve de concept vise d'abord un produit propre sans sur-outillage de test, et que tous les cas limites — y compris pannes d'analyseur et mode dégradé — sont déjà couverts par les tests automatisés hors cluster et par des essais hors ligne en conteneur).
  4. **Quelles sont, fonctionnellement, les réponses proposées ?**
     - **36.1 (Recommandée) — Recette réelle ciblée avec 3 scénarios qualité ajoutés à la commande de test, sans panne factice ni montage de dépendance vulnérable sur le cluster** : on étend la commande de test de demande de fusion pour qu'elle sache rejouer en un geste trois nouveaux cas réels sur l'application de démonstration (un bug statique corrigé par l'IA avec vérification locale, une tentative humaine de contournement refusée immédiatement, et une faille grave bloquée et escaladée), en plus du scénario fonctionnel existant, de la mise à niveau, du retour arrière réel vers SonarQube et de la remise à zéro. On n'ajoute pas d'interrupteur de panne factice dans la chaîne ni de montage de dépendance vulnérable à la demande : ces deux cas rares restent prouvés par les tests automatisés et les essais hors ligne en conteneur.
     - **36.2 — Recette réelle complète de tous les cas sur le cluster (scénarios étendus + panne simulée de l'analyseur + montage « sécurité d'abord »)** : on développe tout l'outillage nécessaire avant la recette pour rejouer en direct sur le cluster l'intégralité des cas, y compris une panne artificielle réversible de l'analyseur (avec son entrée dans le diagnostic) et un montage automatique de dépendance vulnérable avec fichier hors zone IA sur la branche principale.
     - **36.3 — Zéro nouvel outil de test : recette réelle limitée aux gestes déjà disponibles** : on n'ajoute aucun scénario ni panne simulée ; la recette sur le cluster vérifie la mise à niveau, l'intégrité du kit hors ligne, une demande de fusion nominale (qui traverse bien la nouvelle porte qualité, la couverture et l'inventaire logiciel, puis est réparée et promue), le retour arrière réel vers SonarQube et la remise à zéro. Tous les cas de blocage qualité (bug statique, contournement, faille grave, panne d'analyseur, mode dégradé) reposent uniquement sur les tests automatisés et les essais hors ligne en conteneur.
- **Situation actuelle** : la plateforme dispose aujourd'hui d'une seule commande de test automatisé sur cluster, qui injecte uniquement une régression fonctionnelle sur l'application de démonstration. Les anciennes commandes de déclenchement de panne simulée de l'époque des scripts n'ont jamais été portées en Go (seuls l'affichage et la remise à zéro d'éventuelles pannes résiduelles subsistent), et les essais historiques détaillés d'octobre avaient été conduits manuellement avec des comptes de test. Preuves exactes dans *Détails techniques pour l'agent*.
- **Question** : avant de retirer SonarQube de la plateforme de test, quel niveau de preuve en direct sur le cluster et quel investissement d'outillage de recette souhaitez-vous retenir (`36.1`, `36.2` ou `36.3`) ?
- **Pourquoi c'est à l'utilisateur de décider** : cet arbitrage touche à la fois au **périmètre de sécurité démontré en réel** avant un retrait structurant (SonarQube), au **coût de développement** d'outils de test (qui ne sont pas le produit final) et à l'**architecture** (introduire ou non un interrupteur de panne artificielle dans la chaîne d'exécution).
- **Options réalistes** :
  - **36.1 (Recommandée) — 3 scénarios qualité ajoutés à l'outil de test, sans panne factice ni montage de dépendance vulnérable sur le cluster** :
    - *Ce qui se passe* : dans un lot de code avant la recette sur cluster, on ajoute une option de scénario à la commande de test existante pour lancer sur demande : (a) le scénario fonctionnel actuel, (b) un bug statique corrigé par l'IA avec rejeu local et préservation du comportement nominal, (c) un commentaire de contournement refusé et escaladé, et (d) une faille de sécurité grave bloquée et escaladée. Sur le cluster, la recette prouve la mise à niveau, le retrait contrôlé du volume inutilisé, la conformité globale, ces 4 parcours complets (dont la couverture et l'inventaire logiciel générés sur de vraies demandes de fusion), le retour arrière réel vers SonarQube puis la réapplication, et la remise à zéro. La panne d'analyseur et le mode dégradé sur mise à jour de dépendance restent vérifiés par la suite de tests automatisés et les essais hors ligne en conteneur.
    - *Pour les développeurs* : quatre scénarios reproductibles en une commande pour démontrer et rejouer en conditions réelles les comportements visibles de la nouvelle chaîne (réparation IA sur bug statique, refus de contournement, escalade sécurité), sans polluer le code de production par une panne factice.
    - *Pour l'administrateur* : preuve en direct sur le cluster de tous les comportements courants et critiques de la porte qualité avant de supprimer SonarQube, sans nouvelle commande de panne artificielle à documenter ni entretenir.
    - *Pour les applications qui passent dans la chaîne* : aucun code de panne artificielle introduit dans le moteur d'exécution ; comportement réel vérifié sur l'application de démonstration en cas sain, bug réparable, contournement et faille critique.
    - *Coût et réversibilité* : coût faible et bien borné (extension d'une commande déjà existante, réutilisant les exemples déjà présents dans le dépôt) ; entièrement réversible.
  - **36.2 — Recette réelle exhaustive (tous les scénarios + panne simulée réversible + montage « sécurité d'abord »)** :
    - *Ce qui se passe* : on développe en plus de `36.1` une commande complète de panne simulée réversible de l'analyseur qualité (avec mécanisme d'injection de panne dans le contrôleur ou le pipeline, levée dans la remise à zéro et entrée dédiée dans le diagnostic), ainsi qu'un outillage capable de préparer temporairement une branche principale avec faille de dépendance et fichier hors périmètre IA pour simuler une mise à jour automatique en mode dégradé. Tous les cas sont joués en direct sur le cluster avant de retirer SonarQube.
    - *Pour les développeurs* : démonstration visuelle complète sur le cluster de chaque branche de décision, y compris les cas rares.
    - *Pour l'administrateur* : un outil de panne simulée utilisable aussi en démonstration de diagnostic, au prix d'une nouvelle commande documentée, d'un interrupteur de panne à maintenir et d'une recette plus longue à exécuter.
    - *Pour les applications qui passent dans la chaîne* : introduction d'une branche de panne simulée dans la chaîne active (à isoler et sécuriser soigneusement pour qu'elle ne puisse jamais s'activer par erreur hors test).
    - *Coût et réversibilité* : coût de développement, de tests et de documentation nettement plus élevé (outillage de test substantiel et temps de recette rallongé) ; réversible en retirant ensuite cet outillage.
  - **36.3 — Zéro nouvel outil de recette : preuves cluster limitées aux commandes déjà existantes** :
    - *Ce qui se passe* : aucun scénario ni panne simulée n'est ajouté. La recette sur le cluster vérifie la mise à niveau, l'intégrité hors ligne, le retrait du volume inutilisé, la conformité globale, le scénario fonctionnel déjà existant (qui traverse la nouvelle porte qualité en passant et déclenche la réparation IA fonctionnelle + couverture + inventaire), le retour arrière réel vers SonarQube puis la réapplication, et la remise à zéro. Les blocages qualité (bug statique, contournement, faille grave, panne d'analyseur, mode dégradé) sont prouvés uniquement par les tests automatisés hors cluster et les essais hors ligne en conteneur.
    - *Pour les développeurs* : aucun outil de test supplémentaire à écrire ni maintenir ; passage plus rapide à la suppression de SonarQube.
    - *Pour l'administrateur* : le retour arrière réel et la bascule sont bien prouvés, mais aucun blocage réel de la nouvelle porte qualité (ni aucune réparation IA déclenchée par l'analyseur statique) n'a été observé en direct sur le cluster avant la suppression de SonarQube.
    - *Pour les applications qui passent dans la chaîne* : risque un peu plus élevé de découvrir tardivement un détail d'intégration réel (par exemple le format de commentaire Forgejo ou le rejeu local de l'agent IA dans le pod Kubernetes sur un vrai blocage statique).
    - *Coût et réversibilité* : coût nul ; réversible (on pourrait toujours ajouter des scénarios plus tard, mais après retrait de SonarQube).
- **Si l'utilisateur ne décide pas** : le plan reste bloqué sur la préparation de la recette avant retrait de SonarQube (aucune écriture du plan final ni lancement de la séquence complète tant que ce point n'est pas tranché).
- **Recommandation** : **`36.1`** (recommandation uniquement, jamais une décision approuvée). Elle respecte l'équilibre du projet (preuve de concept solide sans sur-ingénierie d'outils de test, pas de code de panne artificielle dans la chaîne active), tout en prouvant en conditions réelles sur le cluster ce qui comporte le plus de risque d'intégration : un vrai blocage statique réparé par le worker IA dans son pod Kubernetes, un vrai refus de contournement humain et une vraie escalade de faille grave, plus le retour arrière complet avant suppression de SonarQube.
- **Tâches bloquées / qui peuvent avancer** :
  - **Bloquées jusqu'à décision** : finalisation du plan de recette (`L7`) et du lot de code préparatoire associé, puis lancement de la séquence complète.
  - **Indépendantes de cette question** : qualification complémentaire du kit (`L0`), accélérations de tests et de build (`L1a`, `L1b`), contrat et moteurs (`L3a`, `L3b`, `L4a`, `L4b`, `L5`, `L6`).
- **Détails techniques pour l'agent** :
  - `code/internal/platform/projects/test_pr.go:140-153` et `project.go:1705-1734` : `mca-platform projects test-pr` n'accepte aujourd'hui que `--yes` et `--json` et n'injecte que la régression `status: 'broken-for-mca-test'` via les identifiants Forgejo internes (sans les exposer à l'agent).
  - `code/internal/platform/ops/reset_teardown.go:73-140` et `internal_reset.go:23-26,407-520` : `mca-platform reset` n'a plus aucune sous-commande `fault <nom> on|off` (seuls `faultStatus` et `faultOffAll` subsistent pour nettoyer la ConfigMap `mca-recette-pannes`). La clé `sonar` dans `internal_reset.go:474-488` faisait un `scale statefulset sonarqube-sonarqube --replicas=0` ; sans serveur SonarQube, `PANNE-3` n'a plus de pod serveur dédié à arrêter.
  - `code/internal/tools/diagnostichelper/diagnostichelper.go:48` et `docs/manuals/administrator/diagnostics.md:71` : seul `sonarqube-injoignable` existe ; une panne simulée `fault quality` exigerait aussi une entrée cataloguée testée 1:1 par `TestCatalogueMatchesDocumentationAndRenderTail` (`docs/testing/strategy.md:54`).
  - `code/internal/cistep/testdata/quality-corpus/` contient déjà `ci5-nan-bug.js`, `ci5-nan-fixed.js`, `legacy-out-of-scope.js` et les exemples `sast/positive/` utilisables pour les scénarios `36.1` (`--scenario regression|bug-nan|integrity|security-critical`).
  - `config/projects.yaml:29-38` et `docs/manuals/administrator/business-rules.md:136` : le mode `security-first` exige l'acteur `renovate` **et** la correction effective d'au moins une faille OSV présente sur `main`. Dans l'historique (`MCA-121`, `results.md:20-21,42,98`), `CI-5`, `CI-6` et `PANNE-3` avaient été joués manuellement avec un compte `dev1` et un dépôt dédié `demo-break` (`marked` vulnérable + `renovate run`).
  - Compatibilité avec `AGENTS.md` règle n° 4 (outils de développement ≠ produit) et `docs/testing/strategy.md` (tests Go hors cluster `go test -race` + conteneurs hors ligne Apple `container` + banc réel `mca-cluster`). En `36.1`, `CI-6` (refus `.woodpecker.yml` déjà prouvé en `MCA-121` + tests Go) peut aussi être inclus ou complété par la contre-preuve `integrity` (`biome-ignore`/`nosemgrep`), tandis que `PANNE-3` (`unavailable` strict vs `security-first`) et `legacy-out-of-scope.js` restent prouvés dans la suite Go `L4a`/`L4b`.

##### Question 37 — Le blocage `Kubeconform` + liste critique `trivy config` doit-il rester limité aux PR GitOps ou aussi bloquer avant les écritures directes du contrôleur sur `apps-gitops` ?

**Tranchée (`37.1`)** le 2026-12-05 (*« 37. 1 »*). Le blocage `Kubeconform` + courte liste critique `trivy config` reste sur le périmètre des PR GitOps (`14.1`), sans embarquer les outils de rendu/validation dans l'image du contrôleur ni modifier son chemin d'écriture directe sur `apps-gitops` ; le job exécuté sur `push` reste un filet d'alerte.

##### Question 38 — La preuve native x86 (`amd64` sur `miniserver`) doit-elle être exécutée dans MCA-411 avant clôture ?

**Tranchée (`38.2`)** le 2026-12-05 (*« 38. 2 »*). Un lot dédié sur `miniserver` (avec session et accord dédiés pour ce banc Linux) est ajouté à MCA-411 pour établir la preuve `amd64` native avant clôture du ticket.

##### Question 39 — Quels comptes Forgejo la remise à zéro de recette peut-elle supprimer ?

**Tranchée (`39.1`)** le 2026-12-05 (*« 39. 1 »*). Lors d'une remise à zéro R15 (`reset acceptance` / `platform stop-and-reset`), seuls les comptes Forgejo dont le login commence par `test-` ou `recette-` sont ciblés pour suppression (les trois comptes techniques configurés `ADMIN_USER`, `CONTROLLER_USER`, `RENOVATE_USER` sont toujours protégés). Tout autre compte tiers est conservé intact, et la relecture finale après inventaire complet paginé confirme à la fois `0` compte de recette résiduel et la conservation de tous les comptes protégés. Décision reportée dans `docs/manuals/administrator/business-rules.md` (R15).
