# MCA-411 — Conception : pistes d'allègement, étude de marché qualité et arbitrages

Ce document rassemble les pistes d'allègement et d'accélération issues des mesures de `research.md`, les décisions déjà prises et l'arbitrage restant, sans engager aucune implémentation avant accord explicite (règles n° 1 et n° 3 d'`AGENTS.md`).

---

## 1. Capacités à préserver pour la démonstration MCO/MCS (socle non négociable)

En cohérence avec `docs/vision.md` et la règle n° 4 (MCA est une preuve de concept destinée à démontrer le concept MCO/MCS, puis à être exploitée via `infra-gitops`), toute simplification doit préserver :

1. **Détection et proposition automatique des mises à jour** : Renovate + base OSV locale (`mca-osv-refresh`).
2. **Pipeline central imposé et signé par le contrôleur** : impossible pour une PR applicative de contourner les garde-fous (`mca-ci-step`, protection de branche `main` avec statut `mca/validated`).
3. **Porte sécurité dépendances (OSV)** : blocage des CVE connues, priorité `security-first`, exception administrateur (`allowed_vulnerabilities`) et traçabilité de la dette.
4. **Tests applicatifs + réparation automatique par IA locale (OpenHands + oMLX)** : diagnostic déterministe, périmètre modifiable borné, rejeu local dans le worker, escalade au plafond de tentatives.
5. **Contrôle statique de code sur PR** (voir l'étude de marché `docs/architecture/options/static-analysis-market-study.md` sur la branche `mca-411-alleger-et-accelerer`) : capacité à démontrer qu'un bug ou une faille de code est bloqué sur PR en CI standard et réparable par l'IA, sans serveur permanent.
6. **Immuabilité et GitOps complet** : image construite par Kaniko (digest immuable), préproduction Argo CD vérifiée, fusion fast-forward par `mca-controller`, promotion du **même digest** en production, et retour arrière automatique si la prod ne démarre pas.
7. **Exploitation GitOps et compatibilité multi-architectures** : dépôt `infra-gitops` contrôlé, isolation réseau des workers (`NetworkPolicy`), contrôle préflight (`--verify`), et compatibilité **`linux/arm64` + `linux/amd64`** (serveur x86 `miniserver`).

---

## 2. Synthèse de l'étude de marché et des revues (analyse statique, couverture et compléments MCS)

L'étude de marché complète demandée par l'utilisateur (cadrée par les décisions `6.1`, `7.1` + compatibilité x86 `miniserver`, `8.1`) est publiée dans **`docs/architecture/options/static-analysis-market-study.md`** (sur la branche `mca-411-alleger-et-accelerer`). Deux avis indépendants ont ensuite complété cette étude : le 2e avis (Claude, consigné dans `comments.md`) et le 3e avis (Codex / GPT-6, consigné dans `reviews.md`).

ConsensusConsensus dégagé par les trois avisretenu (données vérifiées lele 03/12/2026) :

- **Limites majeures de SonarQube Community Build** : au-delà de ses **2 897 MiB de RAM au repos (81,3 %)** et **81 s de démarrage**, la version Community Build ne propose **ni analyse de PR native**, **ni analyse de flux/taint SAST**, n'est **pas rejouable en local par le worker IA**, et son analyseur **SonarJS 10.20** embarqué dans la 25.1 est sous licence **SSALv1** (qui exclut l'interprétation des diagnostics par une IA externe comme oMLX).
- **Remplacement léger à qualifier en lot 0 (dans Apple `container`, `arm64` + `amd64`, réseau coupé)** :
  - **Biome** (`v2.6.10`, Rust, MIT/Apache-2.0) pour les **bugs JS/TS** (y compris `useIsNan` pour le cas de recette `title === NaN`), avec une liste courte de règles bloquantes (hors style/formatage) ;
  - **Bearer CLI** (`v2.1.3`, Go, ELv2) pour le **SAST** (en embarquant et épinglant le paquet de règles hors ligne `v0.48.4` à éprouver sans Internet), avec **Opengrep v2** (`v2.1.0`, OCaml 5 sans Python, LGPL-2.1, taint inter-fichiers) comme repli/arbitre si Bearer ne satisfait pas la qualification ;
  - **Lecture de couverture LCOV directement en Go dans `mca-ci-step`** (sans serveur et sans `octocov`, qui ne commente nativement que sur GitHub).
- **Sécurité et intégrité de la chaîne** : analyse statique exécutée **avant** `install`/tests sur le code suivi en lecture seule avec une configuration imposée par la plateforme ; verrouillage des directives de contournement (`biome-ignore`, `bearer:disable`, etc.) pour les PR humaines et les patches IA ; rattachement du verdict au numéro de pipeline et à l'empreinte des moteurs/règles.
- **Compléments rapides MCO/MCS étudiés (`Trivy`, SBOM, `Kubeconform`)** :
  - **Trivy** (`v0.77.0`, Go, Apache-2.0, `trivy.dev` / `github.com/aquasecurity/trivy`, à épingler par digest `sha256:` suite à `CVE-2026-33634` et la panne DNS `get.trivy.dev` de nov. 2026) couvre les misconfigurations `Dockerfile`/Kubernetes (`trivy config`, zéro base CVE, ~1–2 s), la génération de **SBOM** CycloneDX/SPDX informatif, et optionnellement les CVE OS de l'image produite (`trivy image`, qui nécessite une base locale `trivy-db`).
  - **Kubeconform** (Go, Apache-2.0, < 1 s) valide les schémas OpenAPI/CRD des manifestes Kubernetes/Helm avant déploiement Argo CD.
  - **Gitleaks** (en maintenance, successeur Betterleaks) et les opérateurs permanents en cluster (`Trivy Operator`, `Kubescape`) sont écartés à ce stade (risque de bruit en itération ou pods permanents en RAM).
- **Retrait complet de SonarQube (`1.1`)** : au-delà de ses **2 897 MiB de RAM au repos (81,3 %)** et **81 s de démarrage**, SonarQube Community Build n'offre ni analyse de PR native, ni analyse de flux/taint SAST, n'est pas rejouable en local par le worker IA, et son analyseur **SonarJS 10.20** embarqué dans la 25.1 est sous licence **SSALv1** (excluant l'interprétation des diagnostics par une IA externe comme oMLX). Retrait après qualification (lot 0) et preuve de bascule/retour arrière.
- **Remplacement léger à qualifier en lot 0 (dans Apple `container`, `arm64` + `amd64`, réseau coupé)** :
  - **Biome** (`v2.6.10`, Rust, MIT/Apache-2.0) pour les **bugs JS/TS** (y compris `useIsNan` pour le cas de recette `title === NaN`), avec une liste courte de règles bloquantes (hors style/formatage) ;
  - **Bearer CLI** (`v2.1.3`, Go, ELv2) pour le **SAST** (en embarquant et épinglant le paquet de règles hors ligne `v0.48.4` à éprouver sans Internet), avec **Opengrep v2** (`v2.1.0`, OCaml 5 sans Python, LGPL-2.1, taint inter-fichiers) comme repli/arbitre si Bearer ne satisfait pas la qualification ;
  - **Lecture de couverture LCOV directement en Go dans `mca-ci-step`** (sans serveur et sans `octocov`, qui ne commente nativement que sur GitHub), avec mesure initiale unique à l'inscription puis réutilisation du rapport de PR fusionnée (`2.1`).
- **Sécurité et intégrité de la chaîne** : analyse statique standard en CI (`10.1`, sans mécanique différentielle custom) exécutée **avant** `install`/tests sur le code suivi en lecture seule avec une configuration imposée par la plateforme ; verrouillage des directives de contournement (`biome-ignore`, `bearer:disable`, etc.) pour les PR humaines et les patches IA ; rattachement du verdict au numéro de pipeline et à l'empreinte des moteurs/règles ; escalade à l'administrateur pour les failles de code graves sur une mise à jour de sécurité (`11.1`).
- **Abandon de la bascule de modules depuis la console (`9`)** : pas de framework de modules ni de bascule console dédiée ; le contrat par projet existant dans `config/projects.yaml` suffit.
- **Compléments rapides MCO/MCS étudiés (`Trivy`, SBOM, `Kubeconform`)** :
  - **Trivy** (`v0.77.0`, Go, Apache-2.0, `trivy.dev` / `github.com/aquasecurity/trivy`, à épingler par digest `sha256:` suite à `CVE-2026-33634` et la panne DNS `get.trivy.dev` de nov. 2026) couvre les misconfigurations `Dockerfile`/Kubernetes (`trivy config`, zéro base CVE, ~1–2 s), la génération de **SBOM** CycloneDX/SPDX informatif, et optionnellement les CVE OS de l'image produite (`trivy image`, qui nécessite une base locale `trivy-db`).
  - **Kubeconform** (Go, Apache-2.0, < 1 s) valide les schémas OpenAPI/CRD des manifestes Kubernetes/Helm avant déploiement Argo CD.
  - **Gitleaks** (en maintenance, successeur Betterleaks) et les opérateurs permanents en cluster (`Trivy Operator`, `Kubescape`) sont écartés.

---

## 3. Catalogue complet des pistes d'allègement et d'accélération (plateforme + outils de dev)

### Axe A — Validation Go locale (`mca-check` et tests unitaires)

| # | Piste | Effet attendu | Effort | Effet sur les tests | Réversibilité |
|---|---|---|---|---|---|
| **A1** | **Accélérer `internal/platform/ops` (98,8 % du temps de `go test`)** : injecter une interface `Runner` (comme `day0`) au lieu de muter `PATH` via `t.Setenv` + scripts `/bin/sh` sur disque, et activer `t.Parallel()` | Réduction majeure du temps de `mca-check --all` (aujourd'hui ~135–151 s, dont 142,75 s dans ce seul paquet) | Moyen (refacto tests `ops`) | **Aucun retrait de couverture** : mêmes scénarios exécutés en mémoire en parallèle | Totale |
| **A2** | **Exploiter `mca-check --only` (mode incrémental auto déjà codé)** dans les procédures quotidiennes (en gardant `--all` avant fusion) | Validation ciblée pendant le dev très rapide (`0,16 s` à quelques secondes `[Mesuré]`) | Très faible | Aucun (le contrôle complet reste exigé avant fusion) | Totale |

### Axe B — Cycle court de développement et redéploiement (`mca-build`, `offline-images`, `day0`)

| # | Piste | Effet attendu | Effort | Effet sur les tests | Réversibilité |
|---|---|---|---|---|---|
| **B1** | **Corriger le cycle court et créer une commande unique de boucle dev** (tous rôles Go : `controller`, `ci-tools`, `repair-node`, `renovate`) : compile la cible utile, construit 1 image, la charge dans `kiac`, met à jour la référence et redémarre le pod sans détruire/recréer `infra-gitops` | Remplace 5–6 commandes manuelles et corrige le défaut actuel du tag `src-<hash>` ; débloque le cycle court pour tous les composants Go | Moyen | Laisse l'alignement `infra-gitops` propre (mise à jour par simple commit Git si besoin) | Totale (outil de dev) |
| **B2** | **Supprimer les redondances de `offline-images --only` et `day0 --reload-controller`** : ne plus hacher 3 fois tout `.local/offline-images/` (17,4 Go lus pour une image de 20 Mo), ne plus arrêter le builder Apple `container` à chaque reload, et accélérer le `fstrim` (décision `4.2`) | Élimine des temps morts inutiles et le démarrage à froid du builder à chaque itération | Faible | Aucun sur la couverture ; préserve l'intégrité du cache | Totale |
| **B3** | **Paralléliser `mca-build`** tout en conservant la compatibilité complète **`darwin/arm64` + `linux/arm64` + `linux/amd64`** (nécessaire pour `miniserver` x86), avec option de ciblage rapide en boucle locale | Reconstructions nettement plus rapides sans jamais casser la cible x86 `miniserver` | Faible | Aucun (`linux/amd64` reste un citoyen de premier rang) | Totale |
| **B4** | **Accélérer `day0 --verify`** (`70,67 s` `[Mesuré]`) : (1) **paralléliser** les 3 sondes K8s indépendantes (`verify-registre`, `verify-isolation`, `verify-ia`) ; (2) ajouter une option rapide `--quick` pour les itérations métier ; (3) dans `storeMatchesArchive`, comparer le digest sans exporter ~2,1 Go vers `/tmp` à chaque exécution | Réduction nette de la durée du `--verify` complet et vérifications d'itération beaucoup plus rapides | Faible à moyen | Le mode complet conserve 100 % des contrôles | Totale |

### Axe C — Empreinte plateforme inutile ou allégeable

| # | Piste | Effet attendu | Effort | Effet sur les tests | Réversibilité |
|---|---|---|---|---|---|
| **C1** | **Image navigateur `local/mca-worker-ui` (décision `3.4`)** : garder les 3 navigateurs officiels (Chromium + Firefox + WebKit) préparés par défaut (R4 intacte) et aligner `playwright-core` entre `@playwright/test` (`1.64.0`) et `@playwright/mcp` (`1.64.0-alpha`) pour supprimer uniquement le **second Chromium en double** | Supprime la duplication de Chromium dans l'image sans rien perdre | Faible | Aucun retrait de capacité UI | Totale |
| **C2** | **Supprimer l'agent Woodpecker générique redondant (`woodpecker/woodpecker-agent-0`) et le PVC orphelin `woodpecker/maven-cache` (5 Gi `Pending`)** | -1 pod, -1 PVC bloqué en `Pending`, arrêt/démarrage plus propre | Très faible | Aucun (tous les pipelines MCA tournent sur `mca-ci/woodpecker-mca-agent-0`) | Totale |
| **C3** | **Désactiver `argocd-dex-server` et `argocd-notifications-controller`** dans `RenderArgoCDValues()` | -2 pods permanents, -44 MiB RAM, -30 Mo d'image | Très faible | Aucun (ni Dex ni notifications utilisés par MCA) | Immédiate |
| **C4** | **Ne pas injecter dans le cluster les images de base de build** (`renovate`, `python`, base navigateur) qui ne tournent jamais telles quelles | Moins de données injectées dans les VM au Day-0 | Faible | Aucun à l'exécution cluster | Totale |
| **C5** | **Nettoyer `.local/test-tmp/`** (et purger automatiquement les répertoires temporaires obsolètes comme `mca-256-go-build`, 3,6 Go) | Récupération immédiate de 3,6 Go sur le disque local | Trivial | Aucun | Immédiate |

### Axe D — Chaîne CI, remise à zéro et ergonomie des tests end-to-end

| # | Piste | Effet attendu | Effort | Effet sur les tests | Réversibilité |
|---|---|---|---|---|---|
| **D1** | **Ajouter `--watch` à `mca-platform projects test-pr`** : suivre automatiquement le pipeline, les éventuelles réparations IA et afficher le verdict final avec durée mesurée | Supprime les allers-retours manuels entre Forgejo, Woodpecker et `kubectl` | Faible à moyen | Améliore nettement la reproductibilité et la lisibilité des essais réels | Totale |
| **D2** | **Réduire le nombre d'étapes (pods) dans le pipeline Woodpecker** (`code/internal/core/pipelines.go`) et éviter les relances redondantes sur `main` | Moins de créations de pods K8s par PR et moins d'I/O sur `local-path` | Moyen | Conserve tous les verdicts et preuves | Totale |
| **D3** | **Raccourcir les périodes de scrutation en mode banc de test** (`CONTROLLER_POLL_SECONDS`, Argo CD `requeueAfterSeconds`, `timeout.reconciliation`) | Réduit les temps morts sur la détection PR, la préproduction et la promotion prod | Très faible | Accélère tous les essais E2E | Immédiate |
| **D4** | **Accélérer directement l'unique remise à zéro (`mca-platform reset reset` / `stop-and-reset`) en Go tout en protégeant l'espace disque Mac (`fstrim`) — décision `4.2`** : mesurer jalon par jalon, paralléliser les opérations indépendantes en Go (goroutines / `errgroup`), alléger le réenregistrement `demo-app`, et paralléliser/accélérer `fstrim` sur les nœuds | Remise à zéro nettement plus rapide sans multiplier les commandes ni laisser gonfler les disques virtuels Apple `container` | Moyen | Conserve un seul geste fiable et conforme à R15 | Totale |

---

## 4. Critères mesurables de vérification des gains (comparaison avant / après)

Conformément à la consigne de l'utilisateur du 2026-12-03, aucun seuil chiffré arbitraire n'est imposé a priori : chaque chantier retenu sera évalué factuellement en comparant les mesures **après** à la référence mesurée le 2026-12-03 (`commit 7f21cdb`) avec les mêmes commandes :

| Indicateur | Référence mesurée (`7f21cdb`) | Commande de mesure |
|---|---|---|
| **RAM pods cluster au repos** | **3 564 MiB** `[Mesuré]` (dont SonarQube + PG : 2 897 MiB) | `kubectl top pods -A` |
| **Taille `.local/offline-images/`** | **5,8 Go** `[Mesuré]` (dont UI : 2,315 Go, Sonar : 1,115 Go) | `du -sh .local/offline-images` |
| **Démarrage service le plus lent (`PodScheduled → Ready`)** | **81 s** (SonarQube) ; autres services ≤ **15 s** `[Mesuré]` | Horodatages conditions pods K8s |
| **Durée `mca-check --all`** | **135–151 s** `[Mesuré]` (dont `internal/platform/ops` : 142,75 s) | Chrono `mca-check --all` |
| **Durée `day0 --verify`** | **70,67 s** `[Mesuré]` | Chrono `MCA_JALONS=1 mca-platform day0 --verify` |
| **Cycle modif Go → actif sur cluster** | **5–6 commandes manuelles** (à chronométrer de bout en bout) | Chrono commande de cycle court |
| **Durée `mca-platform reset reset`** | À mesurer jalon par jalon avant optimisation | Chrono `MCA_JALONS=1 mca-platform reset reset` |
| **Verdict PR nominale `demo-app`** | À mesurer avant/après en réel | Chrono `mca-platform projects test-pr --watch` |

---

## 5. État des arbitrages

### 5.1 Décisions actées (2026-12-03)

- **Pas d'objectifs chiffrés arbitraires** : acté — comparaison factuelle avant/après sur les indicateurs de la section 4.
- **Question 1 — Exploitation après remplacement de SonarQube** : **tranchée (`1.1`)** — retirer complètement le serveur SonarQube après qualification des analyseurs légers (lot 0) et preuve de bascule/retour arrière ; restitution dans Forgejo.
- **Question 2 — Couverture des tests à l'inscription d'un projet** : **tranchée (`2.1`)** — lecture LCOV native en Go dans `mca-ci-step` (sans serveur ni `octocov`), mesure initiale unique à l'inscription puis réutilisation du rapport de la PR fusionnée (sans relancer les tests après fusion), distinction explicite entre « non mesurée » et `0 %`, informatif non bloquant.
- **Question 3 — Image navigateur des tests d'interface (`local/mca-worker-ui`)** : **tranchée (`3.4`)** — garder les 3 navigateurs officiels (Chromium + Firefox + WebKit) préparés par défaut (règle R4 intacte), et supprimer uniquement le second Chromium en double dû au décalage `playwright-core` entre `@playwright/test` et `@playwright/mcp`.
- **Question 4 — Remise à zéro et `fstrim` sous Apple `container`** : **tranchée (`4.2`)** — garder une seule remise à zéro, conserver `fstrim` systématiquement dedans, et accélérer la remise à zéro et `fstrim` en exploitant le parallélisme natif de Go (goroutines / `errgroup`) sur les opérations et nœuds indépendants.
- **Question 5 — Découpage en tickets** : **tranchée (`5.2`)** — tout reste dans MCA-411, aucune nouvelle issue créée.
- **Questions 6, 7 et 8 — Cadrage de l'étude de marché** : **tranchées (`6.1` + Go/Rust privilégiés + cœur de métier Sonar + stack MCO/MCS solide ; `7.1` + compatibilité `linux/amd64` pour `miniserver` ; `8.1`)**.
- **Question 9 — Activation/désactivation de modules depuis la console** : **abandonnée** par l'utilisateur — pas de système de modules activables/désactivables dans la console ; le réglage standard du contrat projet dans `config/projects.yaml` suffit.
- **Question 10 — Portée du contrôle qualité en CI** : **tranchée (`10.1`)** — fonctionnement CI standard sur le périmètre déclaré, sans mécanique différentielle custom ; la dette reste visible jusqu'à sa résolution effective.
- **Question 11 — Mise à jour de dépendance vulnérable avec faille de code grave** : **tranchée (`11.1`)** — escalader à l'administrateur sur une courte liste de failles de code graves qualifiées, tout en conservant le mode dégradé pour les petits bugs fonctionnels.

---

### 5.2 Dernier ouverts avant planificationarbitrage ouvert (question 12,, 2, 9, 10, 11 reformulée 12sans notion de module)

######## PrésentationPrésentation fonctionnellefonctionnelle

1. **De quoi parle-t-on fonctionnellement ?**
   Suite à l'abandon des modules activables dans la console (question 9), la seule question restante porte sur l'intégration directe, en étapes standard de la chaîne CI, d'outils complémentaires rapides (Trivy, SBOM, Kubeconform) dans MCA-411.
2. **Quel problème observe-t-on et dans quel cas arrive-t-il ?**
   Aujourd'hui, lorsqu'une application passe dans la chaîne CI, MCA vérifie les failles de ses bibliothèques (`osv-scanner`) et bientôt la qualité/sécurité du code source (`Biome` + `Bearer`), mais ne vérifie pas les erreurs de sécurité dans la recette du conteneur (`Dockerfile`) ni dans les manifestes Kubernetes, ne contrôle pas les schémas Kubernetes avant Argo CD, et ne produit pas d'inventaire SBOM des composants embarqués.
3. **Quel problème veut-on résoudre ?**
   Décider clairement ce qui entre dans la chaîne CI standard dès MCA-411 (avec les gains de cohérence MCO/MCS) par rapport à ce qui est gardé pour plus tard afin de ne pas alourdir ni ralentir les itérations actuelles.
4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   Quatre niveaux de périmètre standard en CI (`12.1` à `12.4`), tous sans serveur permanent (0 RAM au repos) et sans mécanique de bascule console.

2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - **Problème A (lourdeur et blocage licence de SonarQube)** : à chaque démarrage, arrêt, remise à zéro ou simple attente au repos, le serveur SonarQube consomme plus des quatre cinquièmes de la mémoire des services, impose près d'une minute trente d'attente au démarrage, interdit à l'IA de vérifier localement ses corrections, et embarque une licence JS qui restreint l'interprétation de ses diagnostics par une IA externe.
   - **Problème B (couverture des tests couplée à SonarQube)** : aujourd'hui, un projet qui n'a pas encore de mesure affiche `0 %` (ce qui se confond avec un projet sans aucun test), et chaque fusion sur la branche principale relance une seconde fois les tests uniquement pour envoyer la couverture au serveur Sonar.
   - **Problème C (portée de l'interrupteur dans la console)** : on veut pouvoir activer ou désactiver l'analyse statique depuis la console sans pénaliser les performances quand elle est coupée, mais la portée du geste (un projet à la fois ou toute la plateforme d'un coup) n'est pas encore fixée.
   - **Problème D (défauts anciens présents dès l'import d'un projet)** : lorsqu'une équipe modifie un fichier propre dans un dépôt qui contient déjà un vieux bug ailleurs, il faut savoir si la plateforme bloque toute PR tant que le vieux bug existe ou seulement si la PR en introduit un nouveau.
   - **Problème E (conflit entre deux risques de sécurité sur la même mise à jour)** : si une mise à jour corrige une faille connue dans une bibliothèque mais qu'une faille de code grave existe dans l'application, la règle actuelle traite de la même manière un petit bug fonctionnel et une faille de code grave (elle laisse passer en mode dégradé).
   - **Problème F (couverture conteneur et manifestes Kubernetes)** : MCA vérifie les failles des bibliothèques applicatives, mais ne vérifie pas encore les erreurs de sécurité dans la recette de construction du conteneur, les manifestes Kubernetes, ni ne produit la liste des composants embarqués (SBOM).

3. **Quel problème veut-on résoudre ?**
   Obtenir une chaîne qualité et sécurité légère (zéro serveur permanent au repos), rapide, rejouable localement par l'IA, pilotable proprement depuis la console, avec des règles claires pour les développeurs et l'administrateur, tout en renforçant la crédibilité de la démonstration MCO/MCS sans ralentir ni gêner nos itérations de développement.

4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   Les six décisions indépendantes ci-dessous (questions **1, 2, 9, 10, 11 et 12**) fixent le comportement attendu avant la rédaction du plan d'implémentation (`plan.md` + `supervision.md`). Dans tous les cas, aucun changement ne sera déployé avant une qualification préalable (lot 0) vérifiant que les outils légers détectent bien les bugs et failles attendus hors ligne sur Mac ARM et sur `miniserver` x86.

---

#### Question 1 — Exploitation après remplacement de SonarQube

- **Situation actuelle** : SonarQube et sa base PostgreSQL tournent en permanence sur le cluster, même si un projet désactive l'analyse. Les résultats sont résumés en commentaire de PR dans Forgejo et consultables dans l'interface web SonarQube.
  - *Détails techniques pour l'agent* : 2 897 MiB / 3 564 MiB de RAM au repos, 81 s `PodScheduled → Ready`, 1,115 Go dans `.local/offline-images/`, 736 occurrences dans 79 fichiers (`research.md` §1.1 et §3), SonarJS `10.20.0.29356` sous licence `SSALv1` (`reviews.md`).
- **Question précise (architecture, coût, licence)** : **Une fois les analyseurs légers qualifiés et la bascule (plus le retour arrière) démontrée, faut-il retirer complètement le serveur SonarQube de MCA ou le garder comme tableau de bord optionnel activable depuis la console ?**
- **Options réalistes** :
  - **1.1 — Retirer complètement SonarQube après qualification et preuve de bascule/retour arrière** *(recommandé — consensus des 3 avis)*
    - *Ce qui se passe* : on qualifie d'abord les outils légers (lot 0), on prouve la bascule complète et le retour arrière, puis on retire le serveur SonarQube, sa base et ses manifestes. Les diagnostics et la couverture vivent dans Forgejo (commentaires PR + preuves).
    - *Pour les développeurs* : même verdict clair dans Forgejo, plus rapide, et l'IA peut rejouer l'analyse avant de proposer son correctif (moins d'allers-retours). Plus d'interface web Sonar séparée.
    - *Pour l'administrateur* : plus aucun serveur lourd à démarrer, sauvegarder, mettre à jour ni maintenir ; mémoire libérée et démarrages/remises à zéro nettement plus rapides ; plus de risque de licence `SSALv1` avec l'IA locale.
    - *Pour les applications qui passent dans la chaîne* : contrôle statique exécuté en quelques secondes dans le pipeline de PR, 0 ressource consommée entre deux PR.
    - *Coût et réversibilité* : effort de nettoyage unique mais gain durable de maintenance ; réversible pendant la transition tant que l'ancienne révision GitOps et les volumes ne sont pas purgés.
  - **1.2 — Remplacer par défaut par les outils légers, mais garder SonarQube comme module optionnel éteint par défaut dans la console**
    - *Ce qui se passe* : par défaut, SonarQube est éteint (0 pod, 0 RAM au repos), mais l'administrateur peut le rallumer depuis la console si une équipe veut retrouver le tableau de bord historique.
    - *Pour les développeurs* : accès ponctuel possible à l'interface Sonar si l'administrateur l'active, mais sans rejeu local IA dans ce mode.
    - *Pour l'administrateur* : zéro RAM tant que c'est éteint, mais charge permanente de maintenir les deux mécanismes (manifestes, jeton, diagnostics, tests) et nécessité de clarifier la licence `SSALv1` avant tout usage avec l'IA.
    - *Pour les applications qui passent dans la chaîne* : deux comportements possibles selon le module actif, plus complexes à tester et à expliquer.
    - *Coût et réversibilité* : coût de maintenance le plus élevé (double chaîne) ; très facile de passer ensuite à `1.1`.
- **Si l'utilisateur ne décide pas** : SonarQube reste actif en l'état (2,9 Go de RAM au repos, 81 s de boot, dette de licence `SSALv1` non résolue).
- **Recommandation** : **1.1** (unanime dans les 3 avis : cohérent avec la preuve de concept sobre, l'objectif d'allègement et le point juridique `SSALv1`).
- **Tâches bloquées / pouvant avancer** : bloque les lots de retrait Sonar et le schéma console ; les optimisations de tests Go (`A1`), de cycle court (`B1`–`B4`), d'image UI (`C1`) et de remise à zéro (`D4`) restent indépendantes.

---

#### Question 2 — Affichage de la couverture des tests à l'inscription d'un projet

- **Situation actuelle** : la couverture est informative (jamais bloquante). Elle est produite sur la branche principale par un second passage des tests après chaque fusion, puis affichée dans SonarQube. Lorsqu'aucune mesure n'existe, l'affichage indique `0 %`. Avec la suppression du serveur Sonar, la lecture du rapport de couverture se fera directement dans la chaîne Go (sans outil tiers ni serveur), avec restitution dans Forgejo (commentaire PR + détail par fichier/ligne en preuve) et distinction claire entre « non mesurée » et un vrai `0 %`.
  - *Détails techniques pour l'agent* : `code/internal/core/pipelines.go:200`, `coverage-main` relance `npm ci` + tests après fusion fast-forward ; `docs/manuals/administrator/business-rules.md` assimile aujourd'hui absence et `0 %` ; `octocov` écarté car publication PR limitée à GitHub (`comments.md`, `reviews.md`).
- **Question précise (comportement visible)** : **Pour la branche principale d'un projet, quand doit apparaître la première mesure de couverture des tests ?**
- **Options réalistes** :
  - **2.1 — Réutiliser le rapport de la PR fusionnée, et mesurer une seule fois le commit initial lorsqu'un projet vient d'être inscrit** *(recommandé)*
    - *Ce qui se passe* : dès qu'un projet est inscrit, une mesure initiale donne sa couverture de départ sur la branche principale. Ensuite, à chaque fusion, on réutilise directement le rapport déjà calculé par la PR fusionnée sans relancer les tests une deuxième fois. En l'absence de rapport valide, la plateforme affiche « non mesurée » (et non `0 %`).
    - *Pour les développeurs* : ils voient un taux de couverture fiable dès le premier jour, puis à chaque fusion, sans confusion entre « non mesurée » et `0 %`.
    - *Pour l'administrateur* : préserve le comportement habituel à l'inscription tout en supprimant le double passage de tests après chaque PR.
    - *Pour les applications qui passent dans la chaîne* : une exécution unique à l'inscription, puis zéro exécution supplémentaire après fusion.
    - *Coût et réversibilité* : faible ; réversible facilement vers `2.2`.
  - **2.2 — Réutiliser uniquement le rapport de la PR fusionnée, et afficher « non mesurée » jusqu'à la première PR**
    - *Ce qui se passe* : aucune exécution de couverture n'est lancée à l'inscription d'un projet ; la branche principale affiche « non mesurée » tant qu'aucune PR n'a été fusionnée.
    - *Pour les développeurs* : l'état initial est explicite (« non mesurée »), mais aucun chiffre n'est disponible avant la première PR.
    - *Pour l'administrateur* : inscription de projet plus rapide et plus simple (aucun cas initial particulier à déclencher).
    - *Pour les applications qui passent dans la chaîne* : zéro exécution à l'inscription et zéro après fusion.
    - *Coût et réversibilité* : minimal ; réversible facilement vers `2.1`.
- **Si l'utilisateur ne décide pas** : le pipeline post-fusion actuel reste couplé à l'existant et l'absence continue de s'afficher comme `0 %`.
- **Recommandation** : **2.1** (conserve la visibilité immédiate dès l'inscription tout en éliminant le doublon de tests à chaque fusion).
- **Tâches bloquées / pouvant avancer** : bloque le lot 5 (couverture consultable) et la suppression de l'étape `coverage-main`.

---

#### Question 9 — Portée de l'interrupteur d'activation dans la console

- **Situation actuelle** : l'activation de l'analyse qualité est déjà configurée projet par projet dans le fichier de contrats de la plateforme, mais il n'existe pas encore de geste dédié dans la console pour la basculer par demande GitOps.
  - *Détails techniques pour l'agent* : `quality.sonar.enabled` dans `config/projects.yaml` → `mca/services/files/projects.yaml` dans `infra-gitops` ; le rechargement passe par le checksum de `code/gitops/infra-gitops/mca/services/templates/controller.yaml` (`reviews.md`).
- **Question précise (exploitation console et périmètre d'action)** : **Lorsque l'administrateur active ou désactive un module d'analyse depuis la console, son action doit-elle porter sur un projet choisi ou sur tous les projets de la plateforme d'un seul coup ?**
- **Options réalistes** :
  - **9.1 — Activer ou désactiver projet par projet depuis la console** *(recommandé)*
    - *Ce qui se passe* : dans la console, l'administrateur choisit le projet et le module à activer/désactiver ; la console propose la modification GitOps correspondante et distingue clairement « demande en attente » et « actif ». Quand un module est éteint pour un projet, aucune étape ni image dédiée n'est lancée pour lui.
    - *Pour les développeurs* : un projet prêt bénéficie des contrôles pendant qu'un projet en cours d'intégration peut les activer progressivement sans bloquer les autres équipes.
    - *Pour l'administrateur* : contrôle fin et prévisible, cohérent avec le fichier de contrats actuel ; un geste sur un projet ne surprend pas les autres.
    - *Pour les applications qui passent dans la chaîne* : chaque application applique uniquement les contrôles déclarés dans son propre contrat.
    - *Coût et réversibilité* : aligné sur l'existant, effort faible ; une action globale pourra toujours s'ajouter plus tard si besoin.
  - **9.2 — Basculer tous les projets de la plateforme en une seule action globale**
    - *Ce qui se passe* : un seul interrupteur de plateforme allume ou coupe l'analyse pour tous les projets hébergés en même temps.
    - *Pour les développeurs* : toutes les applications ont exactement les mêmes contrôles, sans exception possible pour un projet en onboarding.
    - *Pour l'administrateur* : geste ultra-simple tant qu'il n'y a qu'un ou deux projets de démonstration, mais trop brutal dès qu'un projet a besoin d'un réglage propre.
    - *Pour les applications qui passent dans la chaîne* : tout ou rien sur l'ensemble du parc.
    - *Coût et réversibilité* : effort équivalent, mais impose ensuite une migration si on veut revenir à un réglage par projet.
- **Si l'utilisateur ne décide pas** : la configuration reste manuelle par projet dans le dépôt d'infrastructure, sans bascule dédiée dans la console.
- **Recommandation** : **9.1** (conforme à la granularité actuelle du contrat et prévisible pour plusieurs projets).
- **Tâches bloquées / pouvant avancer** : bloque le lot 6 (console et administration GitOps).

---

#### Question 10 — Traitement des défauts déjà présents dans un projet avant une PR

- **Situation actuelle** : la porte qualité examine tout le périmètre de code déclaré pour le projet et exige zéro bug et zéro vulnérabilité sur l'ensemble. Si un défaut ancien existe dans un fichier non modifiable par l'IA, une PR ordinaire est bloquée (et une mise à jour de sécurité peut passer en mode dégradé avec inscription en dette).
  - *Détails techniques pour l'agent* : `code/gitops/infra-gitops/sonarqube/resources/quality-gate.yaml`, `code/internal/controller/promote.go` (efface la dette sur `pass`), `tests/legacy.js` dans les recettes (`reviews.md`).
- **Question précise (comportement de la porte qualité)** : **Si un projet contient déjà un bug ou une faille avant l'ouverture d'une PR, cette PR doit-elle être bloquée tant que le défaut existe sur le périmètre déclaré, ou uniquement si la PR introduit un nouveau défaut ?**
- **Options réalistes** :
  - **10.1 — Examiner tout le périmètre déclaré et garder la dette visible jusqu'à sa résolution réelle** *(recommandé)*
    - *Ce qui se passe* : la porte analyse tous les fichiers du périmètre déclaré avec une courte liste de règles fiables et bloquantes. Tant qu'un défaut bloquant existe, il reste visible (et la dette n'est soldée que lorsqu'une analyse complète constate sa disparition).
    - *Pour les développeurs* : règle simple et déterministe (« zéro défaut bloquant sur le projet »), sans surprise ni écart lié à l'historique Git ; l'IA peut rejouer exactement le même contrôle localement sur l'archive du projet.
    - *Pour l'administrateur* : aucune base de référence par commit de départ à maintenir ; les recettes actuelles (dont le défaut dans un fichier figé) restent directement valides.
    - *Pour les applications qui passent dans la chaîne* : niveau d'exigence constant sur tout le code déclaré ; les fichiers hérités peuvent être exclus explicitement dans le contrat si nécessaire.
    - *Coût et réversibilité* : le plus simple et le plus fiable ; évolution ultérieure vers un mode différentiel toujours possible.
  - **10.2 — Ne bloquer que les nouveaux constats introduits par la PR**
    - *Ce qui se passe* : la plateforme compare les défauts de la PR à ceux du commit de base (analysé avec exactement les mêmes versions d'outils et de règles) et laisse passer une PR qui n'ajoute pas de nouveau défaut, en conservant la dette antérieure séparément.
    - *Pour les développeurs* : permet de livrer une évolution sur un fichier propre même si un vieux défaut traîne ailleurs dans le dépôt.
    - *Pour l'administrateur* : plus complexe à fiabiliser (gestion de la référence absente, stabilité des constats quand des lignes bougent, absence d'historique Git dans l'archive du worker IA).
    - *Pour les applications qui passent dans la chaîne* : un projet hérité peut entrer plus vite dans MCA sans tout corriger d'un coup, mais la dette ancienne risque de stagner.
    - *Coût et réversibilité* : effort nettement plus élevé et plus de cas limites à tester ; réversible vers `10.1`.
- **Si l'utilisateur ne décide pas** : le comportement actuel sur tout le périmètre déclaré (`10.1`) reste la référence.
- **Recommandation** : **10.1** (simple, fiable sans historique Git dans le worker, aligné sur les recettes existantes et la sobriété d'une preuve de concept).
- **Tâches bloquées / pouvant avancer** : bloque le lot 3 (porte PR et politique de dette) et le lot 4 (rejeu IA).

---

#### Question 11 — Mise à jour d'une dépendance vulnérable quand le code contient aussi une faille de code grave

- **Situation actuelle** : en application du principe *security-first*, lorsqu'une mise à jour corrige une faille connue dans une bibliothèque et que la réparation IA échoue sur un problème qualité, la plateforme autorise quand même la mise en production en mode dégradé et ouvre une dette. Elle ne distingue pas un petit bug fonctionnel d'une faille de code critique (ex. injection SQL ou exécution de code arbitraire).
  - *Détails techniques pour l'agent* : `docs/vision.md` (« Principe directeur 14/10/2026 »), `code/internal/controller/promote.go` et dérogation `quality-waived` (`reviews.md`).
- **Question précise (arbitrage sécurité)** : **Lorsqu'une mise à jour automatique corrige une faille de dépendance mais que l'analyse statique révèle aussi une faille de code grave dans l'application, faut-il escalader à l'administrateur ou laisser passer en mode dégradé ?**
- **Options réalistes** :
  - **11.1 — Escalader à l'administrateur pour une courte liste de failles de code graves, et garder la tolérance dégradée pour les bugs fonctionnels** *(recommandé)*
    - *Ce qui se passe* : un petit bug fonctionnel ne bloque toujours pas un correctif de dépendance vulnérable (mode dégradé + dette, fidèle au principe directeur). En revanche, une faille de code grave issue d'une liste courte et qualifiée (ex. injection de commande/SQL, XSS critique) demande un feu vert explicite de l'administrateur avant déploiement.
    - *Pour les développeurs* : même fluidité pour les bugs ordinaires ; alerte nette lorsqu'une faille applicative grave est en jeu.
    - *Pour l'administrateur* : évite de déployer automatiquement une faille applicative critique sous couvert d'un patch de dépendance, tout en gardant la main par dérogation manuelle.
    - *Pour les applications qui passent dans la chaîne* : meilleure cohérence sécurité (on n'échange pas une faille contre une autre sans validation humaine).
    - *Coût et réversibilité* : effort faible (simple distinction de gravité/catégorie dans le verdict) ; immédiatement réversible vers `11.2`.
  - **11.2 — Garder la priorité absolue au correctif de dépendance dans tous les cas**
    - *Ce qui se passe* : dès qu'une mise à jour retire une faille de dépendance et que les tests passent, elle est promue en mode dégradé même en présence d'une faille de code grave, qui est simplement consignée en dette.
    - *Pour les développeurs* : aucune différence de parcours entre bug fonctionnel et faille de code.
    - *Pour l'administrateur* : aucune escalade supplémentaire sur les mises à jour de sécurité, mais exposition possible si une faille de code grave passe en production automatiquement.
    - *Pour les applications qui passent dans la chaîne* : délai minimal pour patcher les dépendances vulnérables, au prix d'une tolérance large sur les failles applicatives.
    - *Coût et réversibilité* : aucun changement de règle métier ; réversible vers `11.1`.
- **Si l'utilisateur ne décide pas** : la règle actuelle (`11.2`, priorité systématique au correctif de dépendance avec dette consignée) reste en vigueur.
- **Recommandation** : **11.1** (protège le MCS contre les failles applicatives critiques sans remettre en cause le passage rapide des correctifs de dépendances face aux petits bugs fonctionnels).
- **Tâches bloquées / pouvant avancer** : bloque la finalisation des règles de verdict du lot 3 et la mise à jour de `docs/manuals/administrator/business-rules.md`.

---

#### Question 12 — Ajouts rapides complémentaires de sécurité et conformité (Trivy, SBOM, Kubeconform)

- **Situation actuelle** : MCA contrôle les vulnérabilités des bibliothèques applicatives (`osv-scanner`), mais ne contrôle ni les erreurs de sécurité dans les `Dockerfile` et manifestes Kubernetes, ni les schémas OpenAPI/CRD Kubernetes avant déploiement, ni les failles système de l'image produite, et ne génère pas encore de SBOM (inventaire des composants embarqués) dans les preuves de mise en production. Les outils Go candidats (`Trivy` `v0.77.0` épinglé par digest `sha256:` suite à `CVE-2026-33634`, et `Kubeconform`) tournent en CLI éphémère (0 RAM au repos, `arm64` + `amd64`).
  - *Détails techniques pour l'agent* : `trivy.dev` / `github.com/aquasecurity/trivy` (`v0.77.0`, Go, Apache-2.0) ; `trivy config` et SBOM CycloneDX sans base CVE (~1–2 s) ; `trivy image` impose une base locale `trivy-db` rafraîchie périodiquement ; `Kubeconform` (Go, Apache-2.0, < 1 s). `Gitleaks` (en maintenance) et les opérateurs permanents sont écartés.
- **Question précise (périmètre MCA-411 et valeur MCO/MCS vs charge en itération)** : **Souhaitez-vous intégrer dès MCA-411 des contrôles complémentaires rapides en modules activables/désactivables (Trivy, SBOM, Kubeconform), et jusqu'à quel niveau ?**
- **Options réalistes** :
  - **12.1 — Ajouter en modules activables `Trivy` statique (`Dockerfile` / manifestes) + génération d'un SBOM informatif en preuve + `Kubeconform` (schémas Kubernetes), sans scan CVE d'image pour l'instant** *(recommandé)*
    - *Ce qui se passe* : zéro base CVE supplémentaire à synchroniser, zéro serveur permanent ; chaque PR vérifie la sécurité du `Dockerfile`/manifestes (`trivy config`), la validité des schémas Kubernetes (`Kubeconform`) et archive un SBOM CycloneDX dans les preuves de la release (informatif, jamais bloquant). Tout est activable/désactivable sans coût à l'arrêt.
    - *Pour les développeurs* : quasiment aucune gêne (~1 à 3 s), pas de faux positifs de secrets, et les erreurs de `Dockerfile` ou de YAML Kubernetes sont attrapées avant Argo CD (et réparables).
    - *Pour l'administrateur* : démonstration MCO/MCS nettement enrichie (sécurité conteneur + manifestes + traçabilité SBOM) sans alourdir l'exploitation ni gérer une seconde base de vulnérabilités.
    - *Pour les applications qui passent dans la chaîne* : garantie supplémentaire sur l'emballage conteneur et le déploiement, avec inventaire SBOM attaché au digest promu.
    - *Coût et réversibilité* : effort modéré, 2 petits binaires Go épinglés par digest `sha256:` dans le kit hors ligne ; totalement réversible et désactivable par module.
  - **12.2 — Idem `12.1`, en ajoutant aussi le scan des CVE système de l'image construite (`trivy image`)**
    - *Ce qui se passe* : après la construction de l'image par Kaniko, Trivy scanne en plus les paquets OS de l'image (Debian/Alpine, `openssl`, `glibc`…) grâce à une base locale `trivy-db` rafraîchie périodiquement (comme la base OSV).
    - *Pour les développeurs* : détection complète des failles OS en plus des dépendances applicatives, mais risque de blocages liés à l'image de base pendant nos itérations si configuré bloquant (ou informatif au départ).
    - *Pour l'administrateur* : couverture MCS maximale, mais ajoute une 2e base hors ligne (`trivy-db`) à embarquer, rafraîchir et diagnostiquer.
    - *Pour les applications qui passent dans la chaîne* : temps de PR légèrement allongé (+ quelques secondes après Kaniko) et visibilité complète des CVE système.
    - *Coût et réversibilité* : effort sensiblement plus élevé (gestion de la base `trivy-db` hors ligne + renouvellement) ; réversible en désactivant le module.
  - **12.3 — Ajouter uniquement `Trivy` statique (`Dockerfile` / manifestes) + SBOM informatif, sans `Kubeconform`**
    - *Ce qui se passe* : un seul binaire complémentaire (`Trivy`), couvrant les erreurs de sécurité conteneur/K8s et le SBOM, sans validation stricte de schémas OpenAPI/CRD.
    - *Pour les développeurs* : même confort que `12.1`, sans validation de schéma YAML avant Argo CD.
    - *Pour l'administrateur* : un seul nouvel outil tiers à épingler et mettre à jour.
    - *Pour les applications qui passent dans la chaîne* : sécurité `Dockerfile`/K8s + SBOM, sans garde-fou sur les champs Kubernetes dépréciés ou mal orthographiés.
    - *Coût et réversibilité* : effort faible ; `Kubeconform` reste ajoutable plus tard.
  - **12.4 — Ne rien ajouter dans MCA-411 et concentrer tout l'effort sur l'allègement et le remplacement de SonarQube d'abord**
    - *Ce qui se passe* : MCA-411 se concentre uniquement sur la performance, le cycle court et le remplacement de SonarQube ; Trivy, le SBOM et Kubeconform seront envisagés après stabilisation.
    - *Pour les développeurs* : livraison plus rapide des gains de vitesse de dev et de test.
    - *Pour l'administrateur* : chantier plus court et moins risqué à qualifier d'un coup, mais les angles morts conteneur/SBOM restent ouverts en attendant.
    - *Pour les applications qui passent dans la chaîne* : périmètre sécurité identique à aujourd'hui (OSV + nouveau contrôle statique de code).
    - *Coût et réversibilité* : effort minimal ; tout reste ajoutable ensuite grâce à l'interrupteur modulaire posé par MCA-411.
- **Si l'utilisateur ne décide pas** : aucun outil complémentaire n'est ajouté (`12.4` par défaut) ; seul le remplacement de SonarQube et les gains de performance sont planifiés.
- **Recommandation** : **12.1** (forte cohérence avec l'objectif MCO/MCS — sécurité conteneur + manifestes + SBOM informatif — pour un surcoût quasi nul, zéro base supplémentaire et zéro gêne en itération ; planifiable en lot dédié après la bascule Sonar pour ne pas retarder les premiers gains).
- **Tâches bloquées / pouvant avancer** : détermine la présence ou non d'un lot dédié dans `plan.md` et `supervision.md` ; ne bloque pas le lot 0 de qualification qualité.
#### Question 12 — Intégration directe en CI standard de Trivy, SBOM et Kubeconform dans MCA-411

- **Situation actuelle** : la chaîne CI exécute le scan des dépendances (`osv-scanner`), les tests, et exécutera l'analyse statique de code remplaçant SonarQube. Aucun outil ne vérifie aujourd'hui le `Dockerfile`, les schémas/sécurité des manifestes Kubernetes, ni ne génère de SBOM.
  - *Détails techniques pour l'agent* : `Trivy` `v0.77.0` (Go, Apache-2.0, `trivy.dev` / `github.com/aquasecurity/trivy`, épinglé par digest `sha256:` suite à `CVE-2026-33634`) ; `trivy config` + SBOM CycloneDX sans base CVE (~1–2 s) ; `trivy image` impose une base locale `trivy-db` rafraîchie périodiquement ; `Kubeconform` (Go, Apache-2.0, < 1 s).
- **Question précise (périmètre CI standard de MCA-411)** : **Sans système de modules à basculer, lesquels de ces contrôles rapides souhaitez-vous intégrer directement dans la chaîne CI standard dès MCA-411 ?**
- **Options réalistes** :
  - **12.1 — Intégrer en CI standard `Trivy` statique (`Dockerfile` / manifestes) + génération d'un SBOM informatif en preuve + `Kubeconform` (schémas Kubernetes), sans scan CVE d'image** *(recommandé)*
    - *Ce qui se passe* : zéro base CVE supplémentaire, zéro serveur permanent ; chaque PR vérifie `Dockerfile`/manifestes (`trivy config`), la validité des schémas Kubernetes (`Kubeconform`) et archive un SBOM CycloneDX informatif dans les preuves de release.
    - *Pour les développeurs* : ~1 à 3 s de plus par PR, zéro faux positif de secrets, erreurs `Dockerfile`/YAML détectées avant Argo CD.
    - *Pour l'administrateur* : démonstration MCO/MCS renforcée (conteneur + manifestes + SBOM attaché au digest promu) sans 2e base CVE à gérer.
    - *Pour les applications qui passent dans la chaîne* : emballage conteneur et manifestes vérifiés + SBOM archivé (informatif, jamais bloquant).
    - *Coût et réversibilité* : 2 petits binaires Go épinglés par digest `sha256:` ; facilement ajustable.
  - **12.2 — Idem `12.1` + scan des CVE système de l'image construite (`trivy image`)**
    - *Ce qui se passe* : après Kaniko, Trivy scanne aussi les paquets OS de l'image (Debian/Alpine, `openssl`, `glibc`…) avec une base locale `trivy-db` rafraîchie périodiquement.
    - *Pour les développeurs* : visibilité complète des failles OS, mais risque de blocages liés à l'image de base pendant nos itérations (sauf en mode informatif).
    - *Pour l'administrateur* : couverture MCS maximale, au prix d'une 2e base hors ligne (`trivy-db`) à embarquer, rafraîchir et diagnostiquer.
    - *Pour les applications qui passent dans la chaîne* : quelques secondes supplémentaires après la construction d'image + couverture CVE OS.
    - *Coût et réversibilité* : effort plus élevé (gestion `trivy-db` hors ligne) ; réversible en retirant l'étape.
  - **12.3 — Intégrer uniquement `Trivy` statique (`Dockerfile` / manifestes) + SBOM informatif, sans `Kubeconform`**
    - *Ce qui se passe* : un seul nouvel outil Go (`Trivy`) en CI standard pour les erreurs de sécurité conteneur/K8s et le SBOM, sans validation stricte de schémas OpenAPI/CRD.
    - *Pour les développeurs* : même confort que `12.1` (~1–2 s), sans contrôle de schéma Kubernetes avant Argo CD.
    - *Pour l'administrateur* : un seul binaire complémentaire à épingler et maintenir.
    - *Pour les applications qui passent dans la chaîne* : sécurité `Dockerfile`/K8s + SBOM.
    - *Coût et réversibilité* : effort faible ; `Kubeconform` ajoutable plus tard.
  - **12.4 — Ne rien ajouter dans MCA-411 : se concentrer uniquement sur l'allègement, les perfs et le remplacement de SonarQube**
    - *Ce qui se passe* : MCA-411 livre uniquement les gains de performance, le cycle court et le remplacement de SonarQube.
    - *Pour les développeurs* : gains de rapidité livrés plus vite, zéro nouveau contrôle susceptible de gêner les itérations.
    - *Pour l'administrateur* : chantier plus court et plus simple à qualifier d'un coup.
    - *Pour les applications qui passent dans la chaîne* : périmètre sécurité inchangé (OSV + nouvelle analyse statique de code).
    - *Coût et réversibilité* : effort minimal ; tout reste ajoutable ultérieurement.
- **Si l'utilisateur ne décide pas** : aucun outil complémentaire n'est ajouté (`12.4`).
- **Recommandation** : **12.1** (forte cohérence MCO/MCS pour ~1–3 s et zéro 2e base CVE, planifiable en lot dédié juste après la bascule Sonar).
- **Tâches bloquées / pouvant avancer** : fixe uniquement la présence ou non d'un lot dédié dans `plan.md` et `supervision.md`.
