# MCA-411 — Conception : pistes d'allègement, étude de marché qualité et arbitrages

Ce document rassemble les pistes d'allègement et d'accélération issues des mesures de `research.md`, les décisions déjà prises et les arbitrages ouverts, sans engager aucune implémentation avant accord explicite (règles n° 1 et n° 3 d'`AGENTS.md`).

---

## 1. Capacités à préserver pour la démonstration MCO/MCS (socle non négociable)

En cohérence avec `docs/vision.md` et la règle n° 4 (MCA est une preuve de concept destinée à démontrer le concept MCO/MCS, puis à être exploitée via `infra-gitops`), toute simplification doit préserver :

1. **Détection et proposition automatique des mises à jour** : Renovate + base OSV locale (`mca-osv-refresh`).
2. **Pipeline central imposé et signé par le contrôleur** : impossible pour une PR applicative de contourner les garde-fous (`mca-ci-step`, protection de branche `main` avec statut `mca/validated`).
3. **Porte sécurité dépendances (OSV)** : blocage des CVE connues, priorité `security-first`, exception administrateur (`allowed_vulnerabilities`) et traçabilité de la dette.
4. **Tests applicatifs + réparation automatique par IA locale (OpenHands + oMLX)** : diagnostic déterministe, périmètre modifiable borné, rejeu local dans le worker, escalade au plafond de tentatives.
5. **Contrôle statique de code sur PR** (voir l'étude de marché `docs/architecture/options/static-analysis-market-study.md` sur la branche `mca-411-alleger-et-accelerer`) : capacité à démontrer qu'un bug ou une faille de code est bloqué sur PR et réparable par l'IA, idéalement en module activable/désactivable depuis la console sans pénaliser les performances au repos.
6. **Immuabilité et GitOps complet** : image construite par Kaniko (digest immuable), préproduction Argo CD vérifiée, fusion fast-forward par `mca-controller`, promotion du **même digest** en production, et retour arrière automatique si la prod ne démarre pas.
7. **Exploitation GitOps et compatibilité multi-architectures** : dépôt `infra-gitops` contrôlé, isolation réseau des workers (`NetworkPolicy`), contrôle préflight (`--verify`), et compatibilité **`linux/arm64` + `linux/amd64`** (serveur x86 `miniserver`).

---

## 2. Synthèse de l'étude de marché (analyse statique, couverture et modularité console)

L'étude de marché complète demandée par l'utilisateur (cadrée par les décisions `6.1`, `7.1` + compatibilité x86 `miniserver`, `8.1`) est publiée dans **`docs/architecture/options/static-analysis-market-study.md`** (sur la branche `mca-411-alleger-et-accelerer`).

Principaux enseignements (données vérifiées fin 2026) :

- **Limites réelles de SonarQube Community Build** : au-delà de ses **2,9 Go de RAM** et **81 s de démarrage**, la version Community Build ne propose **ni analyse de PR native** (MCA contourne cela en créant/supprimant un projet temporaire par PR), **ni analyse de flux/taint SAST** (réservée à l'édition payante Developer), et n'est **pas rejouable en local par le worker IA**.
- **Meilleurs remplaçants légers (Go/Rust privilégiés, 100 % locaux, `linux/arm64` + `linux/amd64`, rejouables par l'IA)** :
  - **Cœur bugs + qualité par langage (Rust / Go)** : **Biome** (Rust, MIT/Apache-2.0, 750+ règles JS/TS/HTML/CSS/JSON + groupe `security`, inter-fichiers, millisecondes), **golangci-lint + gosec** (Go, déjà utilisé par MCA), **Ruff** (Rust, Python + règles Bandit).
  - **SAST multi-langages (sécurité OWASP/CWE)** :
    - **Bearer CLI v2.1** (**Go**, binaire unique, 470+ règles OWASP/CWE + secrets + PII embarquées hors ligne, 7 langages ; binaires `arm64`+`amd64`, image MCA à construire depuis les binaires officiels ; licence ELv2 source-available, gratuit en usage interne) ;
    - **Opengrep v2.x** (OCaml 5, binaire unique **zéro Python**, pure licence OSI LGPL-2.1, `arm64`+`amd64` glibc & musl, **taint inter-fichiers** intégré ; nécessite d'embarquer un pack de règles local versionné) ;
    - **Semgrep CE** (OCaml 5 + Python 3.10+, registre communautaire prêt à l'emploi, mais wrapper Python et licence de règles source-available) ;
    - *Autres outils Go/Rust évalués* : **Datadog Static Analyzer** (Rust, Apache-2.0, mais glibc/Deno et outillage orienté Datadog), **Globstar** (Go, MIT, encore jeune v0.7), **ast-grep** (Rust, MIT, sans règles SAST intégrées ni taint).
  - **Couverture des tests sans serveur** : parsing LCOV / Go coverprofile directement en Go dans `mca-ci-step` ou via **`octocov`** (Go, MIT, `arm64`+`amd64`, multi-formats, résumés Markdown PR).
- **Modularité activable/désactivable via la console (`8.1`)** : séparation nette entre modules éphémères CI (0 RAM / 0 s de démarrage au repos) et modules persistants (ex. SonarQube, à `0` réplica / désactivé dans `infra-gitops` quand `OFF`, activable à la carte depuis `mca-console` via commit GitOps sans casser R12).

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
| **B2** | **Supprimer les redondances de `offline-images --only` et `day0 --reload-controller`** : ne plus hacher 3 fois tout `.local/offline-images/` (17,4 Go lus pour une image de 20 Mo), ne plus arrêter le builder Apple `container` à chaque reload, et accélérer le `fstrim` (voir question 4) | Élimine des temps morts inutiles et le démarrage à froid du builder à chaque itération | Faible | Aucun sur la couverture ; préserve l'intégrité du cache | Totale |
| **B3** | **Paralléliser `mca-build`** tout en conservant la compatibilité complète **`darwin/arm64` + `linux/arm64` + `linux/amd64`** (nécessaire pour `miniserver` x86), avec option de ciblage rapide en boucle locale | Reconstructions nettement plus rapides sans jamais casser la cible x86 `miniserver` | Faible | Aucun (`linux/amd64` reste un citoyen de premier rang) | Totale |
| **B4** | **Accélérer `day0 --verify`** (`70,67 s` `[Mesuré]`) : (1) **paralléliser** les 3 sondes K8s indépendantes (`verify-registre`, `verify-isolation`, `verify-ia`) ; (2) ajouter une option rapide `--quick` pour les itérations métier ; (3) dans `storeMatchesArchive`, comparer le digest sans exporter ~2,1 Go vers `/tmp` à chaque exécution | Réduction nette de la durée du `--verify` complet et vérifications d'itération beaucoup plus rapides | Faible à moyen | Le mode complet conserve 100 % des contrôles | Totale |

### Axe C — Empreinte plateforme inutile ou allégeable

| # | Piste | Effet attendu | Effort | Effet sur les tests | Réversibilité |
|---|---|---|---|---|---|
| **C1** | **Image navigateur `local/mca-worker-ui`** (0 RAM au repos, 2,315 Go sur disque aujourd'hui) : aligner `playwright-core` entre `@playwright/test` (`1.64.0`) et `@playwright/mcp` (`1.64.0-alpha`) pour supprimer le **second Chromium en double** tout en gardant les 3 navigateurs officiels (Chromium + Firefox + WebKit), ou alléger encore à Chromium seul (voir question 3) | Supprime la duplication de Chromium dans l'image sans rien perdre | Faible | Aucun retrait de capacité UI | Totale |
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
| **D4** | **Accélérer directement l'unique remise à zéro (`mca-platform reset reset` / `stop-and-reset`) tout en protégeant l'espace disque Mac (`fstrim`)** : mesurer jalon par jalon, paralléliser les opérations indépendantes, alléger le réenregistrement `demo-app`, et paralléliser/accélérer `fstrim` sur les nœuds (voir question 4) | Remise à zéro nettement plus rapide sans multiplier les commandes ni laisser gonfler les disques virtuels Apple `container` | Moyen | Conserve un seul geste fiable et conforme à R15 | Totale |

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
- **Question 5 — Découpage en tickets** : **tranchée (`5.2`)** — tout reste dans MCA-411, aucune nouvelle issue créée.
- **Questions 6, 7 et 8 — Cadrage de l'étude de marché** : **tranchées (`6.1` + Go/Rust privilégiés + cœur de métier Sonar + stack MCO/MCS solide ; `7.1` + compatibilité `linux/amd64` pour `miniserver` ; `8.1` volet modularité console)** — l'étude est rédigée et publiée dans `docs/architecture/options/static-analysis-market-study.md` (branche `mca-411-alleger-et-accelerer`).

---

### Question 3 (précisée) — Image navigateur des tests d'interface (`local/mca-worker-ui`)

- **Situation actuelle** : au repos, cette image consomme **0 Mo de RAM** (Job éphémère uniquement). Son image de base officielle Microsoft (`playwright:v1.64.0-noble`, 915 Mo) contient bien les **3 navigateurs** (Chromium + Firefox + WebKit). **Pourquoi l'image finale montait à 1,4 Go ?** Uniquement à cause d'un décalage mineur de version entre deux paquets NPM : `@playwright/test` (`1.64.0`) utilise `playwright-core 1.64.0`, tandis que `@playwright/mcp` (`0.0.83`) tirait `playwright-core 1.64.0-alpha-1790635538000`, qui ne retrouvait pas le Chromium déjà présent et forçait le Dockerfile à **télécharger et installer un second Chromium** en double !
  *Détails techniques pour l'agent* : `code/images/playwright-test/package-lock.json` (`playwright-core@1.64.0`) vs `code/images/mcp/package-lock.json` (`playwright-core@1.64.0-alpha-1790635538000`) et `code/cmd/mca-worker-ui/Dockerfile:20-24`. Par ailleurs `verify_images.go:145` réexporte 1,4 Go vers `/tmp` à chaque `day0 --verify` (corrigé par B4).
- **Pourquoi c'est à l'utilisateur de décider** : choisir si l'on conserve les 3 navigateurs officiels (en supprimant juste le second Chromium en double), si l'on réduit à Chromium seul, ou si on laisse tel quel.
- **Options réalistes** :
  - **`3.4` (Nouvelle recommandation) — Garder les 3 navigateurs officiels (Chromium + Firefox + WebKit) préparés par défaut (R4 intacte), et supprimer uniquement le second Chromium en double** (en alignant `playwright-core` / en pointant `@playwright/mcp` sur le Chromium déjà fourni par l'image officielle)
    - *Ce qui se passe* : on garde les 3 navigateurs complets prêts par défaut (Firefox/WebKit inclus si un projet les utilise) tout en supprimant le téléchargement et stockage redondant du second Chromium.
    - *Pour les développeurs* : zéro RAM au repos, image plus propre et rapide à reconstruire, pas d'impact sur `day0 --verify` une fois B4 en place.
    - *Pour l'administrateur* : règle R4 totalement inchangée (activation UI par simple PR GitOps).
    - *Pour les applications qui passent dans la chaîne* : capacité multi-navigateurs (Chromium, Firefox, WebKit) intégralement conservée.
    - *Coût et réversibilité* : effort très faible ; réversibilité totale.
  - **`3.3` — Réduire l'image à un seul navigateur (Chromium uniquement, sans Firefox ni WebKit)** tout en la gardant préparée par défaut (R4 intacte)
    - *Ce qui se passe* : gain disque plus élevé, mais perte de Firefox et WebKit.
    - *Pour les développeurs / administrateur / applications* : plus léger sur disque, mais limité à Chromium seul.
    - *Coût et réversibilité* : effort faible à moyen ; réversibilité totale.
  - **`3.2` — Ne pas toucher au Dockerfile navigateur** (garder tel quel, en corrigeant uniquement l'export inutile dans `day0 --verify` via B4)
    - *Coût et réversibilité* : effort nul ; réversibilité immédiate.
- **Si l'utilisateur ne décide pas** : statu quo (`3.2`).
- **Recommandation** : **`3.4`** — conserve les 3 navigateurs que vous jugez utiles, corrige la vraie anomalie (le doublon Chromium), garde R4 intacte et ne coûte 0 RAM au repos.
- **Tâches bloquées / qui peuvent avancer** : indépendante des autres lots.

---

### Question 4 (refaite avec contrainte `fstrim` / Apple `container`) — Comment accélérer l'unique remise à zéro sans dégrader la libération d'espace disque ?

- **Situation actuelle — Pourquoi `fstrim` est là, et pourquoi la remise à zéro est lente** :
  1. **Pourquoi `fstrim` est indispensable sur Apple `container`** : les VM Linux d'Apple `container` utilisent des fichiers disques virtuels sur le Mac. Quand une remise à zéro supprime des dépôts Forgejo, des pipelines Woodpecker, des preuves ou des images dans la VM, Linux marque les blocs comme libres *dans* la VM, **mais Apple `container` ne rend pas automatiquement cette place au disque du Mac** tant qu'un `fstrim -v /host` n'est pas lancé dans chaque nœud. Sans `fstrim`, le disque virtuel gonfle au fil des essais jusqu'à saturer le Mac (incident déjà vécu dans MCA-64 / MCA-69) et dégrader les performances I/O.
  2. **Pourquoi la remise à zéro actuelle (`mca-platform reset reset` / `platform stop-and-reset`) est lente aujourd'hui** :
     - **Exécution 100 % séquentielle** : suppression/recréation de `demo-app`, puis appel complet `day0 --add-project demo-app`, puis destruction/recréation un par un de `infra-gitops` / `apps-gitops` / `platform-values` (dès qu'ils ont de l'historique), puis purge SonarQube, puis vérifications `recetteVerifierVierge` dépôt par dépôt, puis suppression des preuves une par une, puis levée des pannes par appels `kubectl` en série.
     - **`fstrim` lent par sa méthode d'exécution** : aujourd'hui `TrimClusterNodes` (`code/internal/platform/day0/ops_modes.go:376-405`) crée un **pod Kubernetes `kubectl debug node/<node>` avec un `sleep 2` forcé puis nettoyage de pod, nœud par nœud en série** !
     - Sur `platform stop-and-reset`, on enchaîne en plus l'arrêt propre séquentiel de tous les services puis des 2 VM (et au redémarrage `start`, SonarQube impose 81 s).
  *Détails techniques pour l'agent* : `runInternalStopResetBody` (`code/internal/platform/ops/internal_reset.go:692-819`), `TrimClusterNodes` (`code/internal/platform/day0/ops_modes.go:355-415`), et `container exec <node>` déjà utilisé dans `verify_images.go:59`.
- **Pourquoi c'est à l'utilisateur de décider** : confirmer qu'on garde **un seul mode de remise à zéro** ET arbitrer la stratégie de `fstrim` entre exécution systématique accélérée (parallèle / sans pod `kubectl debug`) ou exécution conditionnelle selon un seuil de gonflement disque.
- **Options réalistes** :
  - **`4.2` (Recommandée) — Garder une seule remise à zéro, conserver `fstrim` systématiquement dedans, et accélérer à la fois la remise à zéro et le `fstrim`**
    - *Ce qui se passe* : on mesure jalon par jalon, on parallélise les purges/vérifications/appels indépendants, on allège le réenregistrement `demo-app`, et on exécute `fstrim` **en parallèle sur les 2 nœuds** (en vérifiant lors de l'implémentation s'il peut tourner directement dans la VM via `container exec` sans le surcoût d'un pod `kubectl debug` + `sleep 2`).
    - *Pour les développeurs* : un seul geste sans confusion, nettement plus rapide, et **aucune dérive d'espace disque ni de performances sur le Mac** même en enchaînant de nombreux essais.
    - *Pour l'administrateur* : surface de commandes inchangée, règle R15 intacte, espace disque Mac protégé automatiquement à chaque remise à zéro.
    - *Pour les applications qui passent dans la chaîne* : aucun impact en production.
    - *Coût et réversibilité* : effort moyen ; réversibilité totale.
  - **`4.3` — Garder une seule remise à zéro accélérée, avec `fstrim` déclenché automatiquement seulement si l'espace gonflé dépasse un seuil** (ex. écart alloué/utilisé > 2 Go sur une VM)
    - *Ce qui se passe* : on saute `fstrim` quand les VM ont peu écrit (zéro temps passé sur les petits essais), et on le lance automatiquement dès que les disques virtuels ont gonflé ; `day0 --trim-nodes` reste appelable à tout moment.
    - *Pour les développeurs* : encore plus rapide sur les tout petits essais, tout en conservant un filet automatique contre la saturation disque.
    - *Pour l'administrateur* : ajoute une règle de seuil à surveiller/expliquer.
    - *Pour les applications* : aucun impact.
    - *Coût et réversibilité* : effort moyen ; réversibilité totale.
  - **`4.1` — Créer un second mode `reset --fast` séparé pour le développement**
    - *Ce qui se passe* : deux commandes distinctes avec des garanties différentes (déconseillé puisque l'idéal est un seul mode).
    - *Coût et réversibilité* : effort moyen ; réversibilité totale.
- **Si l'utilisateur ne décide pas** : aucune modification de la remise à zéro.
- **Recommandation** : **`4.2`** — un seul mode, `fstrim` toujours exécuté pour protéger les performances et le disque du Mac sous Apple `container`, mais rendu beaucoup plus rapide (en parallèle et sans le surcoût séquentiel actuel).
- **Tâches bloquées / qui peuvent avancer** : indépendante des autres lots.

---

### Prochains arbitrages à trancher après lecture de l'étude de marché (`docs/architecture/options/static-analysis-market-study.md`)

Une fois l'étude de marché relue, les **questions 1 et 2** pourront être tranchées sur base factuelle (choix du moteur d'analyse statique, de la restitution de couverture et du schéma d'activation modulaire via la console) avant de passer à la planification (`plan.md` + `supervision.md`).
