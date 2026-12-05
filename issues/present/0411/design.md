# MCA-411 — Conception : pistes d'allègement, étude de marché qualité et arbitrages

Ce document rassemble les pistes d'allègement et d'accélération issues des mesures de `research.md` et l'ensemble des décisions actées (questions 1 à 15) qui cadrent les spécifications d'implémentation (`plan.md` et `supervision.md`), ainsi que les arbitrages ouverts suite au lot L0 et aux trois revues indépendantes (questions 16 à 22), sans engager aucune implémentation avant accord explicite (règles n° 1 et n° 3 d'`AGENTS.md`).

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
  - **SAST applicatif (arbitrage Q16 recentré sur `Biome` seul)** : `Bearer` et `Opengrep` (OCaml) étant écartés (§5.2), le lot de qualification restant évalue si les **plugins JavaScript de `Biome 2.6.10` avec `ctx.model` (`SemanticModel`)** permettent une détection SAST pertinente sans faux blocage sur du code sain (`16.2`), ou si l'on avance sans SAST applicatif sur les 4 familles non couvertes nativement (`16.3`) ;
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
- **Question 26 — Usage de `CodeQL`** : **tranchée (`26.1`)** le 2026-12-05 — `CodeQL` n'est ni livré ni branché ; le contrat SARIF permettrait de l'ajouter plus tard.
- **Question 22 — Domaine public `CC0-1.0`** : **`22.1` retenue sous condition** le 2026-12-05 (*« 22. 1 MAIS : vérifie avant qu'on est bien dans le cas deux, et qu'il n'y a pas d'autres alternatives actuellement que de reconsidérer cela »*). Vérification faite le même jour : aucune case ne reste en cas 2 (voir « Vérification du cas 2 et comparatif des moteurs de suivi de flux »). **Correction du même jour** : `CC0-1.0` ne concerne pas que `Foxguard`. `Opengrep` embarque la même grammaire Clojure de `sogaiu/tree-sitter-clojure` sous `CC0-1.0` (sous-module `languages/lisp/tree-sitter/semgrep-clojure`). Admettre `Opengrep` (question 25) suppose donc d'accepter `CC0-1.0`. La question 22 ne devient sans objet que si ni `Opengrep` ni `Foxguard` n'est retenu. La règle de licences n'est pas modifiée tant que l'utilisateur n'a pas confirmé l'application de `22.1` au vu de ce résultat.
- **Questions 27, 28 et 29 — Ce qu'`Opengrep` remplacerait** : **tranchées (`27.1`, `28.1`, `29.1`)** le 2026-12-05 (*« 27. 1 / 28. 1 / 29. 1 »*), **applicables si `Opengrep` est admis** (questions 25 et 22 ouvertes) : en Go, `gosec` est gardé et `Opengrep` n'y tourne pas ; en Python, la courte liste `Ruff S` garde les appels dangereux et `Opengrep` ne reçoit que des règles de suivi de la donnée, sans règle en double ; l'essai comparatif `Foxguard` / `Nyx` / `Joern` n'est pas mené et ne se rouvre que pour le langage où la mesure d'`Opengrep` (MCA-160) échouerait.
- **Question 25 — `Opengrep`** : **admis** le 2026-12-05 (*« 25. ok pour Opengrep pour le reste c'est justement pour ça que je te demande de faire une matrice pour les quatre tendancieux »*). La décision du 04/12 excluant OCaml est levée pour ce seul binaire, utilisé tel que publié. Le choix entre `25.2`, `25.3` et `25.4` suit les questions 30 à 33 (« Recouvrements avec `Opengrep` : inventaire complet et arbitrages »). Les questions 27, 28 et 29 s'appliquent désormais. La question 22 (`CC0-1.0`) reste à confirmer, car `Opengrep` l'impose.
- **Pas de campagne de mesure des outils retenus** : décidé le 2026-12-05 (*« Quant aux histoires de test je vois pas pourquoi on se fatiguerais à tester des trucs alors que on a choisi des outils qui sont censés marcher ! … on vas pas les re-tester à chaque fois sur nos cas d'utilisation qui sont loin d'être exotiques! on fera les règles quand on en aura besoin et voilà! »*). Les outils choisis par l'étude sont présumés fonctionner ; aucune mesure de détection par langage n'est prévue (Python, Rust, Java, Kotlin) ; les règles `Opengrep` s'écrivent quand un projet en a besoin. Les recours de `29.1` et `32.1` ne se rouvrent que sur un problème réel constaté à l'usage. Portée sur le lot L0 de MCA-411 : question 34.

### 5.2 Arbitrages ouverts (après revues des 2026-12-03/04, essai `docs/sast.md` et élimination d'`Opengrep`)

Suite au verdict `NO-GO` sur les packs bruts en L0, à l'étude révisée (`sast-and-base-image-study.md`), aux trois revues indépendantes (`reviews.md`), à l'essai comparatif hors ligne consigné dans `docs/sast.md` (§6.1, §7 et §9, commits `254d64a`, `e8a8f19`, `842075e` sur `origin/mca-411-alleger-et-accelerer`), et à la décision explicite de l'utilisateur du 2026-12-04 écartant définitivement `Opengrep` / OCaml ainsi que tout faux blocage sur du code sain, les options écartées ne sont plus soumises au vote :
- **`Opengrep` (OCaml, ancienne option `16.1`)** est **définitivement écarté par l'utilisateur** le 2026-12-04 (écosystème OCaml jugé trop ancien et trop peu maintenable à long terme). Le 2026-12-05, l'utilisateur a demandé de réintroduire pour arbitrage les standards du marché, même en OCaml ou sous licence partiellement ouverte, sur les seules cases mal couvertes : voir les questions 25 et 26.
- **`Bearer` (ancienne Option C)** est écarté : catalogue de règles public gelé depuis > 12 mois, bug silencieux sur les règles externes en v2.1.3, format propriétaire, licence ELv2 non OSI et dépendance `glibc`.
- **`qodana/opengrep-sast-rules` (ancienne Option A)** est écarté : une fois exclue sa partie sous `Commons Clause`, le sous-ensemble libre ne couvre ni commande, ni chemin, ni DOM-XSS, ni SQL en TypeScript, ni Java.
- **Les spécialistes par langage (ancienne Option D)** et **`Semgrep CE`** sont écartés (dépendances Node/Python, fragmentation multi-outils ou licence non redistribuable sur `semgrep-rules`).

#### Qui fait quoi (ou est censé faire quoi) dans la chaîne cible MCA-411

| Composant / rôle | Ce qu'il est censé faire | Où il tourne | Statut |
|---|---|---|---|
| **`osv-scanner`** | Détecter les failles connues (CVE) dans les dépendances tierces (`package-lock.json`, etc.) | CI (`security-gate`) | **Acquis** |
| **`Biome 2.6.10`** (`correctness`) | Détecter les bugs de code JS/TS (ex. `title === NaN`) en ~50 ms | CI (`quality-gate`) + workers IA (`mca-worker-repair`, `mca-worker-ui`) | **Acquis (`GO` L0)** |
| **SAST applicatif JS/TS dans `Biome 2.6.10`** (plugins JS avec `SemanticModel` vs aucun) | Détecter les 5 familles de failles de sécurité dans le code applicatif (SQL, commande, `eval`, chemin, XSS DOM) **avec `0` faux blocage sur du code sain** et déclencher l'escalade bloquante `11.1` | CI (`quality-gate`) + workers IA | **À qualifier puis arbitrer : Q16 et Q17** (`Opengrep` écarté) |
| **Couverture LCOV (`mca-ci-step` en Go)** | Lire la couverture de tests existante et la publier en commentaire PR (informatif, non bloquant) | CI (`regression` / `mca-ci-step`) | **Acquis (`2.1`)** |
| **`Trivy 0.77.0` (`config` + SBOM)** | Contrôler les erreurs de configuration (`Dockerfile`, manifestes rendus : liste critique bloquante `14.1`, reste informatif) et générer le SBOM CycloneDX informatif (sans `trivy-db`) | CI uniquement (hors workers IA) | **Acquis (`12.1`, `14.1`)** |
| **`Helm` + outil de rendu Kustomize** | Assembler (rendre) les charts Helm (`infra-gitops`) et overlays Kustomize (`apps-gitops`) en manifestes Kubernetes complets avant validation | CI (`infra-check`, `apps-gitops-validate`) | `Helm` acquis ; **Kustomize à arbitrer : Q20** |
| **`Kubeconform 0.6.7` + schémas K8s/CRD** | Vérifier hors ligne et en mode strict la validité des manifestes Kubernetes/CRD rendus avant Argo CD (bloquant) | CI (`infra-check`, `apps-gitops-validate`) | Outil acquis ; **jeu de schémas à arbitrer : Q21** |
| **Image CI + base Linux** | Contenir les outils CI (100 % Rust/Go statiques : 1 image unifiée `mca-ci-tools` ou 2 images) sur une base Linux maintenue (`Alpine 3.24` ou `Debian Trixie slim`) ; les workers IA gardent leurs bases `bookworm`/`noble` et n'embarquent que `mca-ci-step` + `Biome` | CI Woodpecker | **À arbitrer : Q18 et Q19** |

Onze décisions distinctes (**Questions 16 à 26**) restent à trancher par l'utilisateur avant de lancer l'implémentation, en concentrant d'abord la qualification sur la **Question 16 (`Biome 2.6.10` seul)**. (Les questions 13 à 15 déjà tranchées restent conservées en fin de section pour traçabilité.)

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

#### Recouvrements avec `Opengrep` : inventaire complet et arbitrages (2026-12-05, refait)

À la demande de l'utilisateur (*« si il y a d'autres recouvrement tu les mets évidemment … Redonne-moi la matrice refais les calculs de recouvrement pour voir si il faut arbitrer si on enlève ou on garde quelque chose par rapport à Opengrep et propose-moi les arbitrage nécessaires avec les recommandations »*). `Opengrep` est admis (question 25). Inventaire de **tous** les outils de la chaîne cible, en place ou prévus, comparés à ce que sait faire `Opengrep` : recherche de motifs et suivi de la donnée sur les sources, avec des règles écrites par MCA, sur les six langages et aussi sur `Dockerfile`, YAML et JSON. `Opengrep` ne compile pas, ne connaît pas les types, ne lit ni les verrous de dépendances ni les bases de CVE, ne valide pas de schéma et ne produit pas de SBOM. Aucun binaire exécuté pour cette section ; plus aucune campagne de mesure n'est prévue (décision du même jour, §5.1).

**Principe appliqué** (celui de `27.1` et `28.1`) : une seule règle par famille de faille et un seul outil qui déclenche l'escalade des failles graves (`11.1`, `13.1`) ; un outil déjà présent, gratuit et prêt est gardé ; un outil qui referait le travail d'un autre n'est pas ajouté.

| Outil | Rôle | Recouvrement avec `Opengrep` | Verdict | Statut |
|---|---|---|---|---|
| Plugins de `Biome` (JS/TS) | Failles, règles à écrire | **Total** (mêmes familles ; jamais essayés, la version GritQL bloquait 4 usages sains sur 4) | Remplacer | **Question 30** |
| Règles `security` natives de `Biome` (`noGlobalEval`, `noScriptUrl`, `noBlankTarget`, `useIframeSandbox`, `noDangerouslySetInnerHtml`) | Pratiques dangereuses JS/TS, prêtes, gratuites | **Partiel** : seulement `eval` | Garder, avec partage sur `eval` | **Question 31** |
| `noSecrets` de `Biome` | Secrets en clair | Aucun (pas le métier d'`Opengrep`) | Déjà exclu (4 faux positifs sur la démo) ; secrets hors périmètre | Acté |
| `gosec` (Go) | Failles Go, prêtes, typées | Total en théorie | Garder | **Tranchée `27.1`** |
| `gosec` intégré à `golangci-lint` | Doublon de `gosec` | Sans objet | Désactivé dans `golangci-lint` | Acté (matrice) |
| `Ruff S` (Python) | Appels dangereux, prêts, gratuits | Partiel | Garder, avec partage | **Tranchée `28.1`** |
| `Pysa` (Python) | Suivi de la donnée en Python | **Total** | Ne pas ajouter | **Question 32** |
| `Foxguard`, `Nyx`, `Joern` | Suivi de la donnée Python et Rust | Total | Secours documenté, non installé | **Tranchée `29.1`** |
| `SpotBugs` + `Find Security Bugs` (Java, Kotlin) | Failles après compilation | **Total** (mêmes familles) | Ne pas ajouter | **Question 33** |
| `OpenTaint` (Java, Kotlin) | Failles après compilation, 16 Go | Total | Écarté | Suit la question 33 |
| Contrôles de sécurité d'`Error Prone` (Java : JNDI, désérialisation, chiffrement faible…) | Livrés avec l'outil de bugs, prêts | Partiel | Garder ; aucune règle `Opengrep` en double sur ces cas | Déduit du principe (`28.1`) |
| `Biome` (`correctness`), `golangci-lint` + `go vet`, `Ruff` + `ty`, `Clippy`, `Error Prone`, compilateur K2, `Detekt` | Bugs, à partir des types ou de la compilation | Aucun : `Opengrep` ne voit que la forme du code | Garder | Déduit |
| `osv-scanner`, `govulncheck`, `cargo-deny` | Dépendances vulnérables, licences | Aucun | Garder | Déduit |
| `Trivy config` | `Dockerfile` et manifestes, catalogue prêt | Partiel : `Opengrep` lit ces fichiers mais sans aucune règle | Garder ; aucune règle `Opengrep` sur ces fichiers | Déduit |
| SBOM `Trivy` | Inventaire des composants | Aucun | Garder | Déduit |
| `Kubeconform` | Schémas Kubernetes | Aucun | Garder | Déduit |
| `SonarQube` | Ancienne porte qualité | Remplacé par l'ensemble de la chaîne | Retiré | **Tranchée `1.1`** |
| `CodeQL`, `Semgrep CE`, `Bearer`, `Sighthound` | Failles | Total | Écartés | Tranchés ou écartés (§5.2) |

**Bilan** : sur 19 lignes, **4 recouvrements restent à arbitrer** (questions 30 à 33). Tous les autres sont déjà tranchés ou se déduisent : les outils de bugs, de dépendances, de configuration et de schémas font un autre travail qu'`Opengrep`. Avec les recommandations, `Opengrep` devient le **moteur unique de recherche de failles hors Go** (variante `25.3`) ; les questions 16, 17 et 24 tombent.

##### Question 30 — En JS/TS, remplacer les plugins `Biome` par `Opengrep` ?

- **Présentation fonctionnelle** : les plugins `Biome` et `Opengrep` cherchent exactement les mêmes failles. Les plugins restent à écrire et leur version GritQL bloquait du code sain ; les règles `Opengrep` JS/TS sont écrites et ont donné 5 failles sur 5 sans bloquer de code sain.
- **30.1 (Recommandée) — Remplacer** : `Opengrep` seul ; questions 16 et 17 sans objet. *Développeurs* : un même comportement sur tous les langages. *Administrateur* : un seul outil de failles hors Go. *Applications* : suivi de la donnée entre fichiers. *Coût* : nul ; réversible.
- **30.2 — Garder les plugins `Biome` en premier choix** (`25.2`) : plugins à écrire, deux jeux de règles pour les mêmes failles. *Coût* : un lot de travail sans gain attendu.
- **Sans réponse** : questions 16 et 17 ouvertes, lot SAST JS/TS de MCA-411 arrêté. **Recommandation** : `30.1`.

##### Question 31 — En JS/TS, garder les règles `security` natives de `Biome` à côté d'`Opengrep` ?

- **Présentation fonctionnelle** : ces règles repèrent gratuitement des pratiques dangereuses en elles-mêmes (`eval`, lien `javascript:`, `target=_blank` sans protection, `iframe` sans bac à sable) ; `Opengrep` ne recoupe que `eval`.
- **31.1 (Recommandée) — Garder, avec partage** : `Biome` garde ces règles ; pour `eval`, seule la règle `Opengrep` déclenche l'escalade et `noGlobalEval` reste informative. *Coût* : nul ; réversible.
- **31.2 — Tout confier à `Opengrep`** : règles à réécrire pour retrouver l'existant.
- **31.3 — Garder sans partage** : `eval` bloqué deux fois.
- **Sans réponse** : `31.1`. **Recommandation** : `31.1`.

##### Question 32 — En Python, ajouter `Pysa` à `Opengrep` ?

- **Présentation fonctionnelle** : `Pysa` et `Opengrep` suivent tous deux une donnée en Python d'un fichier à l'autre ; `Pysa` est un second binaire OCaml qui embarque Python.
- **32.1 (Recommandée) — Ne pas ajouter** : `Opengrep` seul ; `Pysa` noté comme recours si un problème réel apparaît à l'usage. *Coût* : nul ; réversible.
- **32.2 — Ajouter** : outillage lourd et doubles alertes, pour un gain non démontré.
- **Sans réponse** : `32.1`. **Recommandation** : `32.1` (règle n° 4).

##### Question 33 — En Java et Kotlin, ajouter `SpotBugs` + `Find Security Bugs` après compilation, à côté d'`Opengrep` ?

- **Présentation fonctionnelle** : les deux cherchent les mêmes failles. `Opengrep` lit les sources avant toute compilation et l'agent IA rejoue l'analyse ; `SpotBugs` + `Find Security Bugs` exige la compilation, couvre mal Kotlin et n'a rien publié depuis juin 2025.
- **33.1 (Recommandée) — Ne pas ajouter** : `Opengrep` seul ; la question 24 tombe ; les détecteurs de `Find Security Bugs` et les règles Java libres de GitLab servent de modèles quand on écrira les règles. *Coût* : nul aujourd'hui ; réversible.
- **33.2 — Ajouter après compilation** : un job de plus, doubles alertes, outil peu entretenu.
- **Sans réponse** : `33.1`. **Recommandation** : `33.1`.

##### Question 34 — La fin des campagnes de mesure vaut-elle aussi pour le lot de qualification L0 de MCA-411 ?

- **Présentation fonctionnelle** : la décision du 05/12 supprime les mesures de détection par langage (Python, Rust, Java, Kotlin). Le lot L0 de MCA-411, case cochable de `issue.md` (*« Qualifier hors ligne sur `linux/arm64` et `linux/amd64` les analyseurs retenus … avant toute bascule »*), prévoit encore deux choses : (a) vérifier que chaque binaire se lance hors ligne sur les deux architectures, avec son empreinte et sa licence ; (b) établir sans faux positif la courte liste bloquante de `trivy config` (`14.1`). Les deux consignes se contredisent sur (b).
- **34.1 (Recommandée) — Garder (a), supprimer (b)** : (a) n'est pas un essai de détection mais la preuve que l'outil tourne dans notre kit hors ligne ; (b) devient la liste des contrôles `trivy config` jugés graves, reprise du catalogue sans essai. *Coût* : faible.
- **34.2 — Supprimer tout L0** : les binaires sont épinglés sans vérification de lancement ; un problème d'architecture ou de bibliothèque système apparaîtrait à l'intégration.
- **34.3 — Garder L0 tel quel** : la décision du 05/12 ne vaut que pour MCA-160.
- **Sans réponse** : L0 reste tel qu'écrit dans `plan.md`. **Recommandation** : `34.1`.

#### Question 16 — Quelle couverture de sécurité sur le code applicatif (SAST) voulez-vous avec `Biome 2.6.10` seul dans MCA-411 ?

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

#### Question 18 — Quelle distribution Linux de base choisir pour l'image d'outillage CI (`mca-ci-tools` si `19.1`, ou `mca-quality-tools` si `19.2`) ?

- **Présentation fonctionnelle** :
  1. *De quoi parle-t-on fonctionnellement ?* Les conteneurs de la plateforme ne jouent pas tous le même rôle : les workers IA ont déjà besoin de Debian/Ubuntu (à cause de Python et des navigateurs Playwright), tandis que les services Go de MCA tournent sur Alpine (très léger). Avec le retrait de SonarQube, MCA prépare l'image CI contenant les outils de contrôle qualité et GitOps, et il faut choisir sur quel Linux minimal la construire.
  2. *Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?*
     - **Problème A (fausse contrainte `glibc` une fois `Bearer` écarté)** : l'ancienne recommandation vers Debian reposait surtout sur `Bearer` (qui ne démarrait pas sur Alpine) et sur la présence de Debian dans le cache pour `sonar-scanner-cli`. Or `Bearer` et `Opengrep` sont écartés, `sonar-scanner-cli` est supprimé, et **tous les outils restants** (`Biome`, `Trivy`, `Kubeconform`, `Helm`, `Kustomize`) sont 100 % Rust/Go en binaires statiques autonomes qui tournent exactement à l'identique sur Alpine, Debian et Ubuntu.
     - **Problème B (versions obsolètes et compromis poids vs compatibilité future)** : l'Alpine actuelle de MCA (`3.19`) n'est plus maintenue depuis plus d'un an (il faut donc utiliser une version maintenue récente, `Alpine 3.24`). Par ailleurs, Alpine est beaucoup plus légère et contient très peu de paquets système, tandis que Debian (`Trixie slim`) est ~24 Mo plus lourde mais accepte sans effort n'importe quel outil Linux standard non statique qui serait ajouté plus tard (par exemple pour d'autres langages).
  3. *Quel problème veut-on résoudre ?* Choisir une base Linux maintenue et adaptée au rôle de l'image CI (légèreté et parité d'outils aujourd'hui vs compatibilité élargie avec de futurs outils non statiques demain), tout en laissant les workers IA sur leurs bases actuelles.
  4. *Quelles sont, fonctionnellement, les réponses proposées ?*
     - **18.1 (Recommandée par les deux revues) — Construire l'image CI sur `Alpine 3.24` (maintenue jusqu'en 2028, épinglée par empreinte)** : image la plus légère (~3–4 Mo de base, ~24 Mo de moins que Debian), surface système minimale (~16–20 paquets), et **exactement les mêmes binaires statiques** embarqués en CI et dans les deux workers IA (garantissant un comportement rigoureusement identique partout).
     - **18.2 — Construire l'image CI sur `Debian Trixie slim` (Debian 13 stable courant, maintenue jusqu'en 2030, épinglée par empreinte)** : ~24 Mo de plus et ~125 paquets système, mais permet d'exécuter immédiatement tout outil Linux standard (même non statique) qui serait ajouté plus tard pour d'autres langages sans changer d'image de base.
- **Situation actuelle** : les deux revues indépendantes (Claude Opus 5.5 et Codex GPT-6) inversent la conclusion initiale de l'étude et recommandent toutes deux **`alpine:3.24.x` épinglée par digest** dès lors que tous les outils qualité retenus sont statiques, avec le même `Biome-musl` dans les 3 images et vérification des outils annexes nécessaires (`git`, rendu GitOps). Les workers IA conservent leurs bases actuelles (`python:3.12-bookworm`, `playwright:v1.64.0-noble`).
- **Pourquoi c'est à l'utilisateur de décider** : choix d'architecture de distribution Linux explicitement demandé par l'utilisateur (compromis taille/surface système vs facilité d'accueil de futurs outils non statiques).
- **Options réalistes** :
  - **18.1** — *Ce qui se passe* : image CI basée sur `alpine:3.24.x` (digest `sha256:`), avec binaires statiques identiques (`Biome-musl`, `Trivy`, `Kubeconform`, `Helm`, `Kustomize`) dans l'image CI et `Biome-musl` dans les workers IA. *Développeurs* : transparent, même verdict en CI et en rejeu IA. *Administrateur* : archive plus légère (-24 Mo par architecture), surface CVE OS minimale, cohérence avec les autres images d'outillage Go de MCA. *Applications* : aucun impact. *Coût et réversibilité* : coût minimal ; passer sur Debian plus tard si un outil `glibc` devient nécessaire ne demande qu'un changement de `FROM`.
  - **18.2** — *Ce qui se passe* : image CI basée sur `debian:trixie-slim` (digest `sha256:`). *Développeurs* : transparent. *Administrateur* : +24 Mo compressés par architecture et surface OS plus large (~125 paquets), mais zéro contrainte statique pour d'éventuels outils futurs (MCA-160). *Applications* : aucun impact. *Coût et réversibilité* : faible, réversible.
- **Si l'utilisateur ne décide pas** : application de la recommandation convergente des revues (**`18.1`**, `alpine:3.24.x` épinglée par digest), sans surcoût inutile.
- **Recommandation** : **`18.1`** — tous les outils retenus sont 100 % Rust/Go statiques ; payer +24 Mo et ~125 paquets OS pour un besoin `glibc` hypothétique irait contre le principe « le minimum d'abord », d'autant qu'un changement de `FROM` resterait trivial plus tard.
- **Tâches bloquées / qui peuvent avancer** : concerne uniquement la base construite en L3b ; ne bloque pas `L1a`, `L1b`, `L2`, `L3a`.
- **Détails techniques pour l'agent** : `alpine:3.19.1` est hors support depuis le 2025-11-01 et `3.21` depuis le 2026-11-01 ; `alpine:3.24` est maintenue jusqu'au 2028-06-01 (`3.24.4` du 2026-11-05) ; `debian:trixie-slim` a un support standard jusqu'au 2028-08-09 et LTS jusqu'au 2030-06-30. Constats hors Q18 signalés à l'utilisateur (règles n° 4 et n° 5) : mise à jour des 4 images existantes en `alpine:3.19.1`, mise à jour de `node:20.12.2-bookworm-slim` (Node 20 EOL depuis le 2026-04-30, à rapprocher de MCA-413), et absence de fichier `LICENSE` à la racine du dépôt MCA.

#### Question 19 — Architecture des images d'outillage CI : une seule image CI unifiée ou deux images séparées ?

- **Présentation fonctionnelle** :
  1. *De quoi parle-t-on fonctionnellement ?* Quand la chaîne CI exécute un contrôle automatique (vérification de sécurité des dépendances, contrôle qualité du code, validation des déploiements d'infrastructure et des manifestes applicatifs), Woodpecker lance un conteneur contenant les outils de contrôle de MCA. Il faut décider si tous ces outils CI vivent dans **une seule image CI** ou dans **deux images distinctes**.
  2. *Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?*
     - **Problème A (incohérence du plan actuel)** : le plan d'implémentation créait une nouvelle image dédiée aux outils qualité (`mca-quality-tools`) tout en laissant les contrôles d'infrastructure et GitOps tourner dans l'ancienne image CI (`mca-ci-tools`), alors que les deux ont besoin des mêmes outils (`git`, `helm`, Kustomize, `Trivy`, `Kubeconform`). En l'état, les pipelines ne trouveraient pas leurs outils.
     - **Problème B (nombre d'images à gérer hors ligne)** : maintenir deux images CI séparées ajoute une huitième image locale dans le kit hors ligne de l'administrateur (construction, archive `.tar`, empreinte, chargement dans le cluster, réglage de version), tout en dupliquant la base Linux, `git` et l'exécutable de contrôle MCA dans deux archives différentes.
  3. *Quel problème veut-on résoudre ?* Avoir une organisation simple, cohérente et sans duplication inutile entre l'image CI existante et les nouveaux outils de contrôle, tout en garantissant que chaque étape de pipeline trouve bien tous ses outils.
  4. *Quelles sont, fonctionnellement, les réponses proposées ?*
     - **19.1 (Recommandée) — Fusionner dans une seule image CI unifiée (`local/mca-ci-tools`)** : toutes les étapes CI de contrôle (`security-gate`, `quality-gate`, `infra-check`, `apps-gitops-validate`, etc.) utilisent la même image CI construite sur la base choisie en Question 18, qui regroupe l'ensemble de l'outillage (`git`, `helm`, outil Kustomize, `Biome`, `Trivy`, `Kubeconform`, schémas). Une seule image à construire, archiver, charger et mettre à jour ; zéro duplication ; aucun surcoût de démarrage sur le cluster car l'image est déjà présente en cache local sur les nœuds.
     - **19.2 — Conserver deux images séparées (`local/mca-ci-tools` minimaliste + `local/mca-quality-tools` complète)** : `mca-ci-tools` reste réduite au strict minimum pour les étapes simples, et `mca-quality-tools` regroupe tous les outils d'analyse et de validation GitOps (y compris `git`, `helm` et Kustomize), en basculant explicitement les contrôles d'infrastructure et GitOps sur cette seconde image. Séparation nette des rôles, mais une image supplémentaire à maintenir dans le kit hors ligne et la configuration.
- **Situation actuelle** : `code/internal/core/pipelines.go:333-360` exécute `infra-check` et `apps-gitops-validate` dans `LocalImage("ci_tools")`, tandis que `plan.md` §2.2 crée une image distincte `local/mca-quality-tools` sans `git`/`helm`/Kustomize et sans basculer ces deux pipelines.
- **Pourquoi c'est à l'utilisateur de décider** : choix d'architecture du kit d'images livré à l'administrateur (simplicité d'exploitation et taille du kit hors ligne vs séparation stricte des images par rôle).
- **Options réalistes** :
  - **19.1** — *Ce qui se passe* : suppression du projet d'image supplémentaire `mca-quality-tools` ; enrichissement de `local/mca-ci-tools` (sur la base Linux de Q18) avec tous les outils qualité et GitOps. *Pour les développeurs* : transparent. *Pour l'administrateur* : 1 image locale en moins dans le kit hors ligne (zéro duplication d'OS/`git`/`mca-ci-step`), 1 seule clé dans `values-published.yaml` et 1 seule commande `--reload ci-tools`. *Pour les applications* : aucun impact (image déjà en cache sur les nœuds K3s). *Coût et réversibilité* : effort minimal et le plus simple ; séparer en 2 images plus tard reste trivial.
  - **19.2** — *Ce qui se passe* : `local/mca-ci-tools` allégée (`mca-ci-step` + `git` + `ca-certificates`) et `local/mca-quality-tools` complète (`git`, `helm`, Kustomize, `Biome`, `Trivy`, `Kubeconform`, schémas), avec bascule explicite de `infra-check` et `apps-gitops-validate` sur `quality_tools`. *Pour les développeurs* : transparent. *Pour l'administrateur* : séparation claire des rôles, mais +1 image dans `offline-images`, `values-published.yaml`, `mca-build` et `day0 --reload`, et duplication de la base Linux/`mca-ci-step`/`git`. *Pour les applications* : aucun impact. *Coût et réversibilité* : un peu plus de câblage en L3b/L5 ; réversible.
- **Si l'utilisateur ne décide pas** : application de **`19.1`** (une seule image CI unifiée, cohérente avec le principe de simplicité de la preuve de concept, règle n° 4).
- **Recommandation** : **`19.1`** — sur une plateforme hors ligne qui charge ses archives `.tar` individuellement par image, créer une huitième image locale pour séparer `helm` et `mca-ci-step` des outils qualité ajoute de la complexité et du poids dupliqué sans aucun gain de temps d'exécution.
- **Tâches bloquées / qui peuvent avancer** :
  - **Bloquées jusqu'à décision** : `L3b` (Dockerfile et catalogue d'images), `L5` (références d'images dans les pipelines).
  - **Indépendantes** : `L1a`, `L1b`, `L2`, `L3a`.
- **Détails techniques pour l'agent** : voir `reviews.md` (revue du 2026-12-04, §1.1). Les deux workers IA (`mca-worker-repair` et `mca-worker-ui`) restent inchangés dans leur périmètre d'outils (`mca-ci-step` + `Biome`, sans `Trivy`/`Kubeconform`/`Helm`/Kustomize). Si `19.1` est retenue, `mca-ci-tools` passe sur la base choisie en Q18 (remplaçant `alpine:3.19.1` obsolète) et absorbe le rôle prévu pour `mca-quality-tools` dans `plan.md` et `supervision.md`.

#### Question 20 — Quel composant utiliser pour rendre les configurations Kustomize avant leur contrôle Kubernetes ?

- **Présentation fonctionnelle** :
  1. *De quoi parle-t-on fonctionnellement ?* Les déploiements d'applications en préproduction et en production reposent sur des surcharges Kustomize (un socle commun + des adaptations par environnement). Pour que la chaîne CI puisse vérifier que les manifestes Kubernetes finaux sont valides avant leur déploiement par Argo CD, elle doit d'abord **assembler (rendre)** ces fichiers Kustomize en manifestes complets.
  2. *Quel problème observe-t-on et dans quels cas précis arrivent-ils ?* **Problème A** : aujourd'hui, la validation CI se contente de lire les fichiers YAML bruts par expressions régulières, sans exécuter Kustomize. Le plan indiquait « embarquer `kustomize` ou `kubectl kustomize` », mais aucun outil de rendu Kustomize n'a été téléchargé, vérifié ni testé en L0. Il faut choisir le composant exact à intégrer et qualifier hors ligne.
  3. *Quel problème veut-on résoudre ?* Disposer d'un moteur de rendu Kustomize léger, fiable hors ligne, fidèle à ce qu'Argo CD déploie réellement, et sans alourdir inutilement le dépôt Go ni les images de la plateforme.
  4. *Quelles sont, fonctionnellement, les réponses proposées ?*
     - **20.1 (Recommandée) — Embarquer le binaire officiel `kustomize` (`v5.8.3`, Go, Apache-2.0, ~4,5 Mo)** : petit outil autonome en Go, très léger, identique à la commande que l'administrateur peut lancer en local, fidèle aux versions modernes utilisées par Argo CD, sans toucher aux dépendances du code Go de MCA.
     - **20.2 — Intégrer Kustomize en bibliothèque Go directement dans le binaire MCA (`mca-ci-step`)** : aucun nouvel outil externe à télécharger ou épingler, tout s'exécute en mémoire. En contrepartie, alourdit fortement l'arbre de dépendances Go du projet et grossit l'exécutable `mca-ci-step`, y compris dans les deux images des workers IA qui n'utilisent jamais Kustomize.
     - **20.3 — Embarquer le client `kubectl` complet (`kubectl kustomize`)** : outil bien connu, mais ~11 fois plus lourd (~50 Mo+ compressés) pour une seule sous-commande, avec une surface inutile en CI et une version de Kustomize embarquée plus ancienne.
- **Situation actuelle** : `code/internal/cistep/checks.go:111-194` ne rend pas les overlays Kustomize (`code/gitops/apps-gitops/production/demo-app/kustomization.yaml`) ; `plan.md` §2.6 laisse le choix ouvert entre `kustomize` et `kubectl kustomize` sans qualification L0.
- **Pourquoi c'est à l'utilisateur de décider** : choix d'un composant tiers supplémentaire dans l'image CI (binaire externe léger vs dépendance interne Go lourde vs `kubectl`).
- **Options réalistes** :
  - **20.1** — *Ce qui se passe* : ajout du binaire statique `kustomize v5.8.3` (`4,34 MiB` `arm64` / `4,83 MiB` `amd64`), épinglé par SHA-256 et qualifié en L0 bis sur `apps-gitops`. *Pour les développeurs* : contrôle fidèle au rendu réel déployé par Argo CD. *Pour l'administrateur* : +4,5 Mo seulement dans l'image CI, 100 % Go (conforme `6.1`), licence Apache-2.0, zéro impact sur `code/go.mod`. *Pour les applications* : détection fiable des erreurs d'overlay avant déploiement. *Coût et réversibilité* : très faible, totalement réversible.
  - **20.2** — *Ce qui se passe* : import de `sigs.k8s.io/kustomize/api/krusty` dans `code/go.mod` et appel direct depuis `mca-ci-step`. *Pour les développeurs* : identique à l'usage. *Pour l'administrateur* : zéro binaire tiers supplémentaire à épingler, mais `go.mod` nettement alourdi, maintenance des versions Go/K8s plus fragile et binaire `mca-ci-step` grossi dans les 3 images (y compris les workers IA). *Pour les applications* : identique. *Coût et réversibilité* : effort moyen d'intégration et de mise à jour Go ; réversible.
  - **20.3** — *Ce qui se passe* : ajout du binaire `kubectl` (~50+ Mo compressés) dans l'image CI. *Pour les développeurs* : identique, avec risque de léger décalage de version Kustomize face à Argo CD. *Pour l'administrateur* : +50 Mo inutiles par architecture et surface élargie sans besoin. *Pour les applications* : identique. *Coût et réversibilité* : mauvais ratio poids/valeur ; réversible.
- **Si l'utilisateur ne décide pas** : application de **`20.1`** (binaire statique `kustomize v5.8.3`, le plus léger et le plus propre).
- **Recommandation** : **`20.1`** — `kustomize v5.8.3` est un binaire Go statique Apache-2.0 de 4,5 Mo, fidèle à Argo CD et isolé de `code/go.mod`, sans aucun des inconvénients de `kubectl` (50+ Mo) ni de `krusty` (alourdissement de `go.mod` et des workers IA).
- **Tâches bloquées / qui peuvent avancer** :
  - **Bloquées jusqu'à décision** : qualification L0 bis du rendu `apps-gitops`, `L3b` et `L6`.
  - **Indépendantes** : `L1a`, `L1b`, `L2`, `L3a`, `L4a`, `L4b`.
- **Détails techniques pour l'agent** : voir `reviews.md` (revue du 2026-12-04, §1.2). Tailles vérifiées sur `kubernetes-sigs/kustomize` `v5.8.3` : `kustomize_v5.8.3_linux_arm64.tar.gz` = 4 550 157 octets, `kustomize_v5.8.3_linux_amd64.tar.gz` = 5 059 714 octets.

#### Question 21 — Quel jeu de schémas Kubernetes embarquer hors ligne pour `Kubeconform` ?

- **Présentation fonctionnelle** :
  1. *De quoi parle-t-on fonctionnellement ?* Pour contrôler en mode hors ligne strict que chaque manifeste Kubernetes d'infrastructure ou d'application respecte la syntaxe officielle de Kubernetes (sans faute de champ ni API obsolète), `Kubeconform` a besoin d'un dictionnaire local des schémas Kubernetes embarqué dans l'image CI.
  2. *Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?*
     - **Problème A (test L0 incomplet)** : lors de l'essai L0, un seul schéma Kubernetes (`Service`) avait été téléchargé en plus des 3 extensions Argo CD / Gateway API. Or l'infrastructure et les applications réelles de MCA utilisent déjà plus de 15 types d'objets Kubernetes différents (`Deployment`, `ConfigMap`, `NetworkPolicy`, `CronJob`, `LimitRange`, rôles RBAC, etc.).
     - **Problème B (compromis poids vs accueil de futures applications)** : en mode hors ligne strict, si une future application embarquée sur MCA déclare un type d'objet Kubernetes standard dont le schéma n'est pas présent dans l'image (par exemple un autoscaler ou un budget de disponibilité), la chaîne CI bloquera la PR tant que l'image MCA n'aura pas été reconstruite avec ce schéma.
  3. *Quel problème veut-on résoudre ?* Choisir si l'image CI embarque dès le départ le catalogue complet des schémas standards de la version Kubernetes cible (~10 à 17 Mo compressés) ou seulement la liste minimale des objets déjà utilisés par MCA (< 1 Mo).
  4. *Quelles sont, fonctionnellement, les réponses proposées ?*
     - **21.1 (Recommandée) — Embarquer le jeu complet des schémas standards Kubernetes (`v1.37.0-standalone-strict`, ~1 500 schémas, ~10–17 Mo compressés) plus les 3 schémas CRD** : tous les déploiements actuels de MCA et toute future application utilisant des objets Kubernetes standards passent immédiatement en validation stricte hors ligne sans jamais devoir reconstruire l'image MCA.
     - **21.2 — Embarquer uniquement une liste fermée minimale des ~15 types d'objets actuellement utilisés par MCA plus les 3 schémas CRD (< 1 Mo)** : économise ~10–15 Mo dans l'image CI, mais oblige un mainteneur à ajouter le schéma manquant et reconstruire l'image CI dès qu'une future application introduit un nouveau type d'objet Kubernetes standard.
- **Situation actuelle** : L0 n'a qualifié qu'un seul schéma core (`service-v1.json`) et 3 CRD ; `plan.md` §2.2 ne précise pas l'étendue exacte du paquet de schémas ni son mécanisme d'épinglage SHA-256.
- **Pourquoi c'est à l'utilisateur de décider** : compromis entre autonomie d'exploitation de la plateforme pour de futures applications (produit remis à un administrateur, règle n° 4) et réduction de ~10–15 Mo de l'image CI.
- **Options réalistes** :
  - **21.1** — *Ce qui se passe* : archive figée (commit épinglé + SHA-256) du répertoire `v1.37.0-standalone-strict` de `yannh/kubernetes-json-schema` + 3 CRD (`Application`, `ApplicationSet`, `HTTPRoute`), qualifiée en L0 bis sur les vrais rendus `mca-root`, `mca-services` et `apps-gitops`. *Pour les développeurs* : zéro faux blocage hors ligne lors de l'ajout d'objets Kubernetes standards (`HPA`, `StatefulSet`, `PDB`, `Ingress`…). *Pour l'administrateur* : plateforme autonome sans maintenance d'image à chaque nouvelle application, pour ~10–17 Mo compressés dans l'image CI. *Pour les applications* : couverture Kubernetes complète en mode strict. *Coût et réversibilité* : très faible, réversible.
  - **21.2** — *Ce qui se passe* : liste fermée des ~15 schémas core utilisés aujourd'hui + 3 CRD (< 1 Mo). *Pour les développeurs* : blocage dès qu'une PR introduit un objet Kubernetes standard non prévu. *Pour l'administrateur* : image plus légère d'environ 10–15 Mo, mais maintenance manuelle requise à chaque nouvel objet K8s. *Pour les applications* : contraint les manifestes applicatifs à la liste pré-autorisée. *Coût et réversibilité* : risque de friction en exploitation ; passage vers `21.1` trivial.
- **Si l'utilisateur ne décide pas** : application de **`21.1`** (jeu complet `v1.37.0-standalone-strict` + 3 CRD, cohérent avec une plateforme livrée clé en main à un administrateur).
- **Recommandation** : **`21.1`** — ~10–17 Mo compressés dans une seule image CI représentent moins de 0,3 % du kit hors ligne et évitent tout blocage artificiel lorsque l'administrateur embarque de nouvelles applications via GitOps.
- **Tâches bloquées / qui peuvent avancer** :
  - **Bloquées jusqu'à décision** : qualification L0 bis de `Kubeconform` sur les vrais rendus, `L3b` et `L6`.
  - **Indépendantes** : `L1a`, `L1b`, `L2`, `L3a`, `L4a`, `L4b`.
- **Détails techniques pour l'agent** : voir `reviews.md` (revue du 2026-12-04, §1.3). `yannh/kubernetes-json-schema` `v1.37.0-standalone-strict` pèse ~62 Mo décompressés (~1 500 JSON), ~10–17 Mo compressés ; épingler par commit Git exact + SHA-256 de l'archive préparée. En L0 bis, valider impérativement les vrais rendus `helm template` (`mca-root`, `mca-services`) et `kustomize build` (`apps-gitops`), ainsi que `trivy config` sur ces mêmes rendus (vérification sans faux positif sur `controller.yaml` `state-perms` et `renovate.yaml`).

#### Question 22 — Accepter les outils dont une partie est versée au domaine public (`CC0-1.0`) ?

*Reformulée le 2026-12-05 : les anciennes options `22.3` (retour d'un moteur OCaml et de catalogues source-available) et `22.4` (refus du copyleft) sont tranchées par les décisions de l'utilisateur du 04/12 (aucun OCaml) et du 05/12 (copyleft accepté, source-available refusé, `business-rules.md`). La porte en deux temps des langages compilés devient la question 23. Il reste une seule décision : le domaine public.*

- **Présentation fonctionnelle** :
  1. *De quoi parle-t-on fonctionnellement ?* Certains outils livrés dans le kit MCA contiennent des morceaux dont l'auteur a renoncé à tout droit (« domaine public », texte `CC0-1.0`). Ces morceaux n'imposent aucune condition : ni attribution, ni obligation de publier le code. La règle de licences du projet accepte toute licence libre et refuse le « faux open source » ; elle laisse ce cas ouvert.
  2. *Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?*
     - **Problème A** : `Foxguard`, le seul moteur libre écrit en Rust qui suit le chemin d'une donnée entre fichiers sur plusieurs langages (JS/TS, Python, Kotlin/Spring, Go, Java selon l'étude), dépend d'un composant `CC0-1.0`. Tant que le cas reste ouvert, cet outil ne peut même pas être essayé. *Ajout du 2026-12-05* : `Opengrep` embarque la même grammaire Clojure sous `CC0-1.0`. La question se pose donc aussi si `Opengrep` est admis (question 25).
     - **Problème B** : l'organisme qui labellise les licences open source (OSI) n'a jamais approuvé `CC0-1.0`. La demande déposée en 2012 a été retirée parce que le texte écarte expressément toute licence de brevet. La Free Software Foundation et Debian le considèrent pourtant comme libre. Le seul risque est théorique : l'auteur pourrait faire valoir un brevet. Ce risque est nul en pratique pour un analyseur de code.
  3. *Quel problème veut-on résoudre ?* Savoir si un composant `CC0-1.0` est accepté dans le kit, afin de garder ou d'écarter `Foxguard` comme candidat de repli pour la recherche de failles en JS/TS (si l'essai `Biome` échoue) et comme candidat Python et Kotlin en MCA-160 (il ne suit pas les données en Rust).
  4. *Quelles sont, fonctionnellement, les réponses proposées ?*
     - **22.1 (Recommandée) — Accepter `CC0-1.0`** : la règle de licences précise que le domaine public est accepté ; `Foxguard` devient un candidat qualifiable. Il ne sera essayé que sur accord explicite (repli en cas d'échec de l'essai `Biome`, ou en MCA-160).
     - **22.2 — Refuser `CC0-1.0`** : seules les licences approuvées par l'OSI sont acceptées ; `Foxguard` reste exclu, et `Opengrep` aussi tant qu'il compile la grammaire Clojure `CC0-1.0` (correction du 2026-12-05) ; les candidats Python se limitent à `Nyx` et `Joern`.
- **Situation actuelle** : `business-rules.md`, ligne « Licences des outils intégrés à MCA », renvoie explicitement ce cas à la présente question.
- **Pourquoi c'est à l'utilisateur de décider** : politique de licences du kit distribué (juridique, irréversible une fois le kit diffusé).
- **Options réalistes** :
  - **22.1** — *Ce qui se passe* : une phrase ajoutée à la règle de licences ; aucun outil ajouté par ce seul choix. *Pour les développeurs* : rien ne change tant qu'aucun essai n'est lancé. *Pour l'administrateur* : notice `CC0-1.0` conservée avec les autres notices du kit, aucune obligation. *Pour les applications* : ouvre la possibilité d'une recherche de failles entre fichiers. *Coût et réversibilité* : nul ; réversible tant que le kit n'est pas diffusé.
  - **22.2** — *Ce qui se passe* : la règle précise « licence approuvée par l'OSI ». *Pour les développeurs* : rien ne change. *Pour l'administrateur* : critère de licence le plus simple à vérifier. *Pour les applications* : aucun moteur de suivi de flux entre fichiers hors Go à moyen terme. *Coût et réversibilité* : nul ; réversible.
- **Si l'utilisateur ne décide pas** : `CC0-1.0` reste non tranché ; `Foxguard` n'est ni essayé ni proposé en repli.
- **Recommandation** : **`22.1`**. Le critère énoncé par l'utilisateur (« vraiment pleine source et pas du faux open source avec plein de contraintes ») est rempli : le domaine public n'impose aucune contrainte. La réserve de l'OSI tient uniquement aux brevets, et ce risque est négligeable pour un outil d'analyse.
- **Tâches bloquées / qui peuvent avancer** : ne bloque aucun lot de MCA-411. Seule conséquence : la question 17 peut proposer `Foxguard` en repli.
- **Détails techniques pour l'agent** : `Foxguard` (`0sec-labs/0security` v0.48.0 / Cargo 0.14.3) dépend de `tree-sitter-clojure-orchard` (`CC0-1.0`), n'a pas de cible `musl` explicite et embarque `reqwest` (à verrouiller hors ligne) ; dépôt contenant un dossier `enterprise/` à exclure. `Opengrep` : sous-module `languages/lisp/tree-sitter/semgrep-clojure` (dépôt `opengrep/semgrep-clojure`), qui reprend `sogaiu/tree-sitter-clojure` avec son `COPYING.txt` `CC0-1.0` (`fyi/versions`, vérifié par l'API GitHub le 2026-12-05). Si `22.1` est retenue, compléter la ligne « Licences des outils intégrés à MCA » de `business-rules.md` et le tableau juridique de `docs/architecture/tech-choices/README.md` §4.

#### Question 23 — Où vérifier le code des projets Java, Kotlin et Rust, dont les meilleurs outils doivent compiler le projet ?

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

**Admis (`Opengrep`)** le 2026-12-05 ; la variante (`25.2`, `25.3` ou `25.4`) suit les questions 30 à 33.

*Question ouverte le 2026-12-05 à la demande de l'utilisateur. Elle remet en cause la décision du 2026-12-04 (« l'histoire du OCaml scelle le sujet : trop vieux, pas maintenable »). Un choix autre que `25.1` annule cette décision pour le seul moteur retenu.*

- **Présentation fonctionnelle** :
  1. *De quoi parle-t-on fonctionnellement ?* Quand une PR arrive, la plateforme cherche dans le code les failles graves (injection SQL, commande système, `eval`, chemin de fichier, injection HTML) pour déclencher l'escalade vers l'administrateur. L'agent IA rejoue la même recherche avant de pousser son correctif.
  2. *Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?*
     - **Problème A** : sans OCaml, chaque langage a sa solution partielle. En JS/TS, les plugins Biome restent à essayer et ne voient qu'un fichier. En Python, Ruff ne suit pas une donnée d'une ligne à l'autre. En Java et Kotlin, les outils doivent compiler le projet. En Rust et pour le suivi de flux en Python, seuls des candidats jeunes existent (`Nyx`, `Joern`, et `Foxguard` pour Python), d'après la vérification du 2026-12-05.
     - **Problème B** : les deux standards libres qui combleraient ces manques sont écrits en OCaml. `Opengrep` couvre tous les langages, sur les sources et dans 2 Go. `Pysa` couvre Python seul, en profondeur.
     - **Ce qui change par rapport au 04/12** : MCA n'aurait pas à modifier ni à compiler le moteur. Il utiliserait le binaire publié et n'écrirait que des règles en YAML. Le risque OCaml se réduit donc à la pérennité du projet amont, porté par un consortium de plusieurs éditeurs.
  3. *Quel problème veut-on résoudre ?* Décider si une couverture de failles homogène sur les cinq langages vaut l'entrée d'un binaire écrit en OCaml dans le kit.
  4. *Quelles sont, fonctionnellement, les réponses proposées ?*
     - **25.1 — Maintenir l'exclusion d'OCaml** : la matrice reste celle du tableau case par case. Les angles morts de Python, Rust et Kotlin, et du JS/TS au-delà d'un fichier, sont documentés.
     - **25.2 — Admettre `Opengrep` en recours** : il ne sert que sur les cases sans solution satisfaisante (Python, Rust, Java et Kotlin avant compilation), et en JS/TS seulement si l'essai Biome échoue. Biome reste le premier choix en JS/TS.
     - **25.3 — Admettre `Opengrep` comme moteur unique de recherche de failles** sur les cinq langages, JS/TS compris. Biome garde la détection des bugs.
     - **25.4 — Comme `25.3`, plus `Pysa` pour Python** : suivi entre fichiers dans les applications Django et Flask, au prix d'un environnement Python dans l'outillage.
- **Situation actuelle** : `Opengrep` et `Pysa` sont exclus depuis le 04/12. L'essai d'`Opengrep` sur la démo (archivé dans `docs/architecture/options/sast-market-study.md` §6.1) reste le meilleur résultat mesuré à ce jour en JS/TS.
- **Pourquoi c'est à l'utilisateur de décider** : il annulerait une décision de l'utilisateur ; périmètre de sécurité et pérennité du kit.
- **Options réalistes** :
  - **25.1** — *Ce qui se passe* : rien ne change. *Pour les développeurs* : outils natifs modernes, couverture inégale selon le langage. *Pour l'administrateur* : aucun binaire OCaml ; angles morts à connaître. *Pour les applications* : l'escalade des failles graves n'existe pleinement qu'en Go, et partiellement en JS/TS et Python. *Coût et réversibilité* : nul ; réversible.
  - **25.2** — *Ce qui se passe* : un binaire `Opengrep` et un jeu de règles MCA par langage, utilisés seulement là où rien d'autre ne convient. *Pour les développeurs* : alertes de failles sur tous les langages. *Pour l'administrateur* : un binaire OCaml de plus (environ 400 Mio de mémoire par analyse) ; deux mécanismes en JS/TS si Biome réussit. *Pour les applications* : escalade possible partout, avec le suivi entre fonctions d'un fichier, et entre fichiers sur option. *Coût et réversibilité* : règles à écrire et à qualifier par langage en MCA-160 ; réversible.
  - **25.3** — *Ce qui se passe* : un seul moteur et une seule façon d'écrire les règles pour tous les langages ; l'essai des plugins Biome devient inutile. *Pour les développeurs* : même comportement sur tous les projets. *Pour l'administrateur* : un seul outil de recherche de failles à suivre, mais écrit en OCaml. *Pour les applications* : meilleure couverture mesurée en JS/TS (5/5, aucun faux blocage, suivi entre fichiers). *Coût et réversibilité* : faible en JS/TS (règles déjà écrites et essayées) ; réversible.
  - **25.4** — *Ce qui se passe* : `25.3` plus `Pysa` pour Python. *Pour les développeurs* : détection Python la plus profonde du marché libre. *Pour l'administrateur* : deux binaires OCaml, et Python à embarquer dans l'outillage. *Pour les applications* : failles Python suivies d'un fichier à l'autre. *Coût et réversibilité* : élevé (modèles de cadriciels à écrire, outillage lourd) ; réversible.
- **Si l'utilisateur ne décide pas** : `25.1` s'applique, conformément à la décision du 04/12.
- **Recommandation** : **`25.2`**, si tu acceptes de rouvrir le sujet. C'est la seule option qui ferme les angles morts de Python, Rust et Kotlin sans compilation ni mémoire supplémentaire de l'agent IA. Ta décision sur Biome en JS/TS reste intacte. `25.3` serait plus simple, mais elle abandonne la piste Biome que tu as voulu privilégier. `25.4` est disproportionnée pour une preuve de concept (règle n° 4). Si l'argument de pérennité d'OCaml reste décisif pour toi, `25.1` est cohérente : ses angles morts sont documentés.
- **Tâches bloquées / qui peuvent avancer** : ne bloque pas MCA-411 si `25.1` ou `25.2` (Biome d'abord) ; `25.3` remplacerait l'essai des plugins Biome (lot dépendant de la question 16). Cadre la recherche de failles de MCA-160.
- **Détails techniques pour l'agent** : `Opengrep 2.1.0` (binaires publiés sans Python, SHA-256 vérifiés en L0 bis ; signatures Cosign à vérifier) ; règles MCA et protocole dans `sast-market-study.md` §6.1 ; exigence *fail-closed* constatée (erreurs de schéma `InvalidRuleSchemaError`, code 4 avec résultats partiels : lire le code de sortie et les erreurs JSON) ; `--taint-intrafile` et `--enable-interfile` ; aucun catalogue `opengrep-rules` (`Commons Clause`) ni `semgrep-rules` (`SRL v1.0`) embarqué. `Pysa` : dépôt `facebook/Pysa`, installation `pip install pyre-check`.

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
