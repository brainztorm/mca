# MCA-411 — Conception : pistes d'allègement, étude de marché qualité et arbitrages

Ce document rassemble les pistes d'allègement et d'accélération issues des mesures de `research.md` et l'ensemble des décisions actées avant rédaction des spécifications d'implémentation (`plan.md` et `supervision.md`), sans engager aucune implémentation avant accord explicite (règles n° 1 et n° 3 d'`AGENTS.md`).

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

Architecture retenue (données vérifiées le 03/12/2026) :

- **Retrait complet de SonarQube (`1.1`)** : au-delà de ses **2 897 MiB de RAM au repos (81,3 %)** et **81 s de démarrage**, SonarQube Community Build n'offre ni analyse de PR native, ni analyse de flux/taint SAST, n'est pas rejouable en local par le worker IA, et son analyseur **SonarJS 10.20** embarqué dans la 25.1 est sous licence **SSALv1** (excluant l'interprétation des diagnostics par une IA externe comme oMLX). Retrait après qualification (lot 0) et preuve de bascule/retour arrière.
- **Remplacement léger qualifié en lot 0 (dans Apple `container`, `arm64` + `amd64`, réseau coupé)** :
  - **Biome** (`v2.6.10`, Rust, MIT/Apache-2.0) pour les **bugs JS/TS** (y compris `useIsNan` pour le cas de recette `title === NaN`), avec une liste courte de règles bloquantes (hors style/formatage) ;
  - **Bearer CLI** (`v2.1.3`, Go, ELv2) pour le **SAST** (en embarquant et épinglant le paquet de règles hors ligne `v0.48.4` à éprouver sans Internet), avec **Opengrep v2** (`v2.1.0`, OCaml 5 sans Python, LGPL-2.1, taint inter-fichiers) comme repli/arbitre si Bearer ne satisfait pas la qualification ;
  - **Lecture de couverture LCOV directement en Go dans `mca-ci-step`** (sans serveur et sans `octocov`, qui ne commente nativement que sur GitHub), avec mesure initiale unique à l'inscription puis réutilisation du rapport de PR fusionnée (`2.1`).
- **Sécurité et intégrité de la chaîne** : analyse statique standard en CI (`10.1`, sans mécanique différentielle custom) exécutée **avant** `install`/tests sur le code suivi en lecture seule avec une configuration imposée par la plateforme ; verrouillage des directives de contournement (`biome-ignore`, `bearer:disable`, etc.) pour les PR humaines et les patches IA ; rattachement du verdict au numéro de pipeline et à l'empreinte des moteurs/règles ; escalade à l'administrateur pour les failles de code graves sur une mise à jour de sécurité (`11.1`).
- **Abandon de la bascule de modules depuis la console (`9`)** : pas de framework de modules ni de bascule console dédiée ; le contrat par projet existant dans `config/projects.yaml` suffit.
- **Compléments rapides intégrés en CI standard (`12.1`)** :
  - **Trivy** (`v0.77.0` ou ultérieure, Go, Apache-2.0, `trivy.dev` / `github.com/aquasecurity/trivy`, strictement épinglé par digest `sha256:` suite à `CVE-2026-33634` et la panne DNS `get.trivy.dev` de nov. 2026) pour les misconfigurations `Dockerfile`/manifestes (`trivy config`, zéro base CVE, ~1–2 s) et la génération d'un **SBOM CycloneDX** informatif archivé en preuve ;
  - **Kubeconform** (Go, Apache-2.0, < 1 s) pour la validation stricte des schémas OpenAPI/CRD des manifestes Kubernetes/Helm avant Argo CD ;
  - **Hors périmètre MCA-411** : le scan des CVE OS/runtime de l'image produite (`trivy image`, `12.2`, base `trivy-db` ~1,6 Go + PVC cache) est porté par **MCA-413** (`future/`) ; **Gitleaks** (en maintenance) et les opérateurs permanents (`Trivy Operator`, `Kubescape`) sont écartés.
- **Document de référence sécurité dédié** : création de **`docs/architecture/security.md`** exposant précisément les 4 couches de sécurité, ce qui est couvert vs non couvert (avec renvoi explicite vers MCA-413), le fonctionnement concret dans MCA et les choix d'architecture/outils retenus.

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
| **D4** | **Accélérer directement l'unique remise à zéro (`mca-platform reset reset` / `stop-and-reset`) en Go tout en protégeant l'espace disque Mac (`fstrim`) — décision `4.2`** : mesurer jalon par jalon, paralléliser les opérations indépendantes en Go (goroutines / `errgroup`), alléger le réenregistrement `demo-app`, corriger l'ordre R15 (`recetteVerifierVierge` / `preuvesSupprimer`), et paralléliser/accélérer `fstrim` sur les nœuds | Remise à zéro nettement plus rapide sans multiplier les commandes ni laisser gonfler les disques virtuels Apple `container` | Moyen | Conserve un seul geste fiable et conforme à R15 | Totale |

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
- **Question 5 — Découpage en tickets** : **tranchée (`5.2`)** — tout reste dans MCA-411 (seul l'ajout ultérieur `trivy image` fait l'objet de MCA-413 sur demande explicite de l'utilisateur).
- **Questions 6, 7 et 8 — Cadrage de l'étude de marché** : **tranchées (`6.1` + Go/Rust privilégiés + cœur de métier Sonar + stack MCO/MCS solide ; `7.1` + compatibilité `linux/amd64` pour `miniserver` ; `8.1`)**.
- **Question 9 — Activation/désactivation de modules depuis la console** : **abandonnée** par l'utilisateur — pas de système de modules activables/désactivables dans la console ; le réglage standard du contrat projet dans `config/projects.yaml` suffit.
- **Question 10 — Portée du contrôle qualité en CI** : **tranchée (`10.1`)** — fonctionnement CI standard sur le périmètre déclaré, sans mécanique différentielle custom ; la dette reste visible jusqu'à sa résolution effective.
- **Question 11 — Mise à jour de dépendance vulnérable avec faille de code grave** : **tranchée (`11.1`)** — escalader à l'administrateur sur une courte liste de failles de code graves qualifiées, tout en conservant le mode dégradé pour les petits bugs fonctionnels.
- **Question 12 — Ajouts rapides complémentaires en CI standard** : **tranchée (`12.1`)** — intégrer en CI standard `Trivy` statique (`trivy config` sur `Dockerfile` et manifestes) + génération d'un SBOM CycloneDX informatif en preuve + `Kubeconform` (schémas Kubernetes), tous épinglés par digest `sha256:`. L'option `12.2` (`trivy image` pour les CVE OS/runtime de l'image produite) est consignée dans **MCA-413** (`future/`).
- **Documentation sécurité dédiée** : ajout explicite de la rédaction de **`docs/architecture/security.md`** (couverture effective des 4 couches, angles morts assumés dont renvoi MCA-413, fonctionnement MCA et choix d'architecture).

### 5.2 Arbitrages ouverts

Aucun arbitrage ouvert : la conception de MCA-411 est close et détaillée dans `plan.md` et `supervision.md`.
