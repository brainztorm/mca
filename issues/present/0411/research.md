# MCA-411 — Recherche : état des lieux des cycles d'itération, ressources et empreinte de MCA

**Banc de mesure** : `MacStudio2` (Apple Silicon, 32 CPU, 512 Gio RAM, 387 Gio libres sur `/System/Volumes/Data`), cluster `kiac` `mca-cluster` (K3s `v1.37.0+k3s1`, 2 VM : `control-plane` 8 vCPU / 4 Gio RAM et `worker-1` 8 vCPU / 16 Gio RAM), dépôt sur commit `7f21cdb` (`main`), mesures réalisées le **2026-12-03** (plateforme en état `Pause`, 22 pods `Running`, 8 applications Argo CD `Synced`/`Healthy`).

Chaque chiffre ci-dessous porte la mention **`[Mesuré]`** (relevé direct sur le banc le 2026-12-03) ou **`[Estimé]`** (déduit du code source, des temporisations configurées ou des étapes non rejouées en écriture sur le cluster).

---

## 1. Empreinte mémoire, disque et démarrage de la plateforme

### 1.1 Consommation mémoire au repos (`kubectl top pods -A`) `[Mesuré]`

Total observé sur les 22 pods actifs au repos : **3 564 MiB** (hors surcoût noyau/K3s/containerd des 2 VM : 1 249 MiB sur `control-plane` et 5 448 MiB sur `worker-1`).

| Composant / namespace | Pods actifs | RAM au repos `[Mesuré]` | Part de la RAM pods | Temps `PodScheduled → Ready` `[Mesuré]` |
|---|---:|---:|---:|---:|
| **SonarQube (`sonarqube-sonarqube-0`)** | 1 | **2 768 MiB** (req 2 Gi / lim 4 Gi) | **77,7 %** | **81 s** |
| **PostgreSQL SonarQube (`sonarqube-postgresql-0`)** | 1 | **129 MiB** (req 200 Mi / lim 2 Gi) | **3,6 %** | **11 s** |
| **Sous-total SonarQube** | **2** | **2 897 MiB** | **81,3 %** | **81 s** (séquentiel après PG) |
| Argo CD (`argocd/*` : 7 pods dont `dex-server` 22 MiB et `notifications-controller` 22 MiB) | 7 | 358 MiB | 10,0 % | 0 à 11 s |
| Forgejo (`forgejo/forgejo`) | 1 | 127 MiB | 3,6 % | 15 s |
| Socle K8s / passerelle (`metrics-server`, `traefik`, `kindnet` ×2, `local-path`, `coredns`, `node-hosts` ×2) | 8 | 157 MiB | 4,4 % | — (boot cluster) |
| Woodpecker (`woodpecker-server` 29 MiB, `woodpecker-mca-agent` 21 MiB, `woodpecker-agent` 7 MiB) | 3 | 57 MiB | 1,6 % | 1 s chacun |
| Contrôleur MCA (`mca-system/mca-controller`) | 1 | 15 MiB | 0,4 % | 2 s |
| **Total plateforme (hors SonarQube)** | **20** | **667 MiB** | **18,7 %** | **≤ 15 s** |
| **Total plateforme complète** | **22** | **3 564 MiB** | **100 %** | **81 s** (goulot SonarQube) |

Constats clés sur le cluster :
- **SonarQube + PostgreSQL représentent 81,3 % de toute la RAM applicative au repos** (2 897 MiB sur 3 564 MiB) et imposent, conjointement avec le pic mémoire du CronJob Renovate (`requests/limits: 5Gi` dans `code/gitops/infra-gitops/mca/services/templates/renovate.yaml`), une VM `worker-1` de 16 Gio.
- **Temps de démarrage** : `sonarqube-sonarqube-0` met **81 s** `[Mesuré]` entre ordonnancement et état `Ready` (hors initialisation PostSync `mca-sonar-gate` et création du jeton Day-0), contre **1 à 15 s** pour tous les autres services (`forgejo` 15 s, `argocd` 11 s, `mca-controller` 2 s, `woodpecker` 1 s). Le code d'exploitation (`code/internal/platform/ops/internal_reset.go`, `platform.go`) attend explicitement SonarQube de façon séquentielle (plafond 600 s au démarrage, 1 200 s au Day-0).
- **Volumes persistants (PVC)** `[Mesuré]` : 9 PVC au total dont **2 × 5 Gi (10 Gi)** pour SonarQube/PostgreSQL, et **1 PVC `woodpecker/maven-cache` (5 Gi) bloqué en `Pending`** (vestige inutilisé déclaré dans `code/gitops/infra-gitops/woodpecker/resources/cache-for-building-pvc.yaml`).
- **Composants actifs non utilisés par MCA** `[Mesuré / lu dans le code]` :
  - `woodpecker/woodpecker-agent-0` (7 MiB) tourne dans le namespace `woodpecker` alors que tous les pipelines MCA ciblent l'agent dédié `mca-ci/woodpecker-mca-agent-0` (`mca=true`).
  - `argocd/argocd-dex-server` (22 MiB + image 30 Mo) et `argocd/argocd-notifications-controller` (22 MiB) tournent en permanence alors que `RenderArgoCDValues()` (`code/internal/platform/day0/render.go`) utilise `admin.enabled: true` et `users.anonymous.enabled: true`, sans SSO Dex ni notifications configurées.

### 1.2 Empreinte disque locale (`.local/`) `[Mesuré]`

| Dossier `.local/` | Taille `[Mesuré]` | Contenu principal et constats |
|---|---:|---|
| `.local/offline-images/` | **5,8 Go** (25 archives `.tar`) | Voir ventilation ci-dessous |
| `.local/test-tmp/` | **3,6 Go** | Dont `mca-256-go-build` (**3,6 Go** résiduel orphelin) + `mca-256-lint` (33 Mo) + `go-test-map.json` (120 Ko) |
| `.local/go-cache/` | **789 Mo** | Cache de compilation Go partagé |
| `.local/bin/` | **420 Mo** | 15 binaires Go × 3 cibles (`darwin/arm64`, `linux/arm64`, `linux/amd64`) = 45 exécutables |
| `.local/build/` | **100 Mo** | Artefacts intermédiaires de build |

Ventilation des **5,8 Go** de `.local/offline-images/` `[Mesuré]` :

| Famille d'images | Archives concernées | Taille `[Mesuré]` | Part du cache | Constat |
|---|---|---:|---:|---|
| **UI / Playwright** | `local/mca-worker-ui` (1,4 Go) + base `playwright:v1.64.0-noble` (915 Mo) | **2,315 Go** | **40 %** | **0 MiB de RAM au repos** (Job éphémère uniquement), mais `code/cmd/mca-worker-ui/Dockerfile` part de `mcr.microsoft.com/playwright:v1.64.0-noble` (Chromium + Firefox + WebKit + Ubuntu Noble = 915 Mo) **et** réinstalle en plus un second Chromium pour `@playwright/mcp` (`PLAYWRIGHT_SKIP_BROWSER_GC=1 ... install chromium`), portant l'image à 1,4 Go ; de plus `storeMatchesArchive` réexporte ces 1,4 Go vers `/tmp` à chaque `day0 --verify` (`verify_images.go:145`) |
| **SonarQube** | `sonarqube:25.1.0.102122-community` (879 Mo) + `sonar-scanner-cli` (125 Mo) + `postgresql:17.6.0` (105 Mo) + `mca-sonar-gate` (5,9 Mo) | **1,115 Go** | **19 %** | 4 images dédiées pour une porte de 2 règles (`bugs=0`, `vulnerabilities=0`) |
| **Worker réparation IA** | `local/mca-worker-repair` (585 Mo) + base `python:3.12-bookworm` (354 Mo) | **939 Mo** | **16 %** | Base `python:3.12-bookworm` conservée dans le bundle d'injection bien qu'elle ne serve qu'au build |
| **Renovate** | `local/mca-renovate` (417 Mo) + base `renovate:44.264.1` (415 Mo) | **832 Mo** | **14 %** | **Dupliqué ×2** : l'image de base n'est jamais lancée telle quelle sur le cluster |
| **Cœur plateforme** | 15 images (`argocd` 157 Mo, `osv-scanner` 93 Mo, `forgejo` 70 Mo, `node` 68 Mo, `traefik` 46 Mo, `dex` 30 Mo, `debian` 27 Mo, `kaniko` 27 Mo, `mca-ci-tools` 26 Mo, `plugin-git` 21 Mo, `mca-controller` 20 Mo, `woodpecker-server` 18 Mo, `redis` 18 Mo, `woodpecker-agent` 13 Mo, `mca-restore` 6,8 Mo, `alpine` 3,2 Mo) | **~630 Mo** | **11 %** | Léger et compact : l'ensemble de la chaîne MCO/MCS cœur tient dans ~600 Mo |

---

## 2. Parcours d'itération représentatifs : étapes, durées et frictions

### 2.1 Parcours P1 — Modification de code Go locale → verdict des tests unitaires et garde-fou

| Étape / commande | Durée `[Mesuré]` | Résultat / détail observé |
|---|---:|---|
| `go -C code test -race ./internal/core` (1 paquet ciblé) | **1,93 s** | Rapide et confortable |
| `go -C code test -race ./internal/controller` (1 paquet ciblé) | **4,19 s** | Rapide et confortable |
| `go -C code run ./cmd/mca-check --only` (mode incrémental auto, 0 modif) | **0,16 s** | Fonctionne déjà via `.local/test-tmp/go-test-map.json`, mais peu mis en avant (`--all` reste la commande par défaut) |
| `go -C code run ./cmd/mca-check --only controller-doc` | **0,11 s** | Quasi instantané |
| `go -C code run ./cmd/mca-check --only go-vet` | **1,46 s** | Rapide |
| `go -C code run ./cmd/mca-tools check-project-rules` | **1,84 s** | Rapide |
| `go -C code run ./cmd/mca-check --only golangci-lint` | **3,01 s** | Rapide |
| `go -C code run ./cmd/mca-check --only go-test` | **150,73 s** | **Goulot majeur** (2 min 31 s) |
| `go -C code run ./cmd/mca-check` (défaut = `--all`) | **134,59 s à 147,06 s** | Exécute tout à chaque fois si on oublie `--only` |

**Cause racine identifiée par profilage `[Mesuré]`** :
Sur `go -C code test -race -count=1 ./...` (**144,43 s** au total), **20 paquets sur 21 terminent en ≤ 20,7 s en parallèle** (`controller` 2,5 s, `core` 4,1 s, `cistep` 1,7 s, `worker` 7,4 s, `console` 13,5 s, `projects` 15,3 s, `day0` 20,7 s). Le seul paquet **`internal/platform/ops`** prend **`142,75 s`** avec `-race` (et **`118,13 s`** même sans `-race` !), soit **98,8 % du temps horloge total**.

Pourquoi `internal/platform/ops` est si lent (`setup_check_parity_test.go`, `offline_parity_test.go`, etc.) :
1. **Zéro parallélisme intra-paquet** : `0` appel à `t.Parallel()` dans tous les `*_test.go` de `internal/platform/ops` `[Mesuré]` car les tests mutent l'environnement global via `t.Setenv("PATH", ...)` au lieu d'injecter un `Runner` (contrairement à `internal/platform/day0`, qui utilise `Runner` et termine en 20,7 s).
2. **Centaines de `fork+exec` séquentiels de scripts `/bin/sh` simulés** sur macOS : les 10 tests les plus lents prennent chacun 5 à 10 s (`TestSetupCheckOMLXDetailsF33` **10,17 s**, `TestSetupRecoversOrRejectsRefusedOMLXKey` **9,05 s**, `TestSetupCheckParityH176H179` **8,13 s**, `TestSetupInstallsOrResumesOMLXAndVerifiesLocalModel` **7,78 s**, `TestOfflineParityH219H226` **7,72 s**, `TestSetupPreparesEngineConsoleAndVerifiesGateway` **7,41 s**, `TestSetupInstallsHomebrewBeforeBundle` **7,06 s**, `TestSetupChecksAndResumesVerifiedDownloads` **6,22 s**, `TestSetupAcceptsOperatorKeyOnlyAfterCheckingAuthentication` **5,00 s**).

### 2.2 Parcours P2 — Modification de `mca-controller` → déploiement effectif sur le cluster (« cycle court »)

Parcours documenté dans `docs/manuals/administrator/controller-short-cycle.md` :
1. Contrôle local (`mca-check --all` ou ciblé) : **1,9 à 147 s** `[Mesuré]`.
2. `go -C code run ./cmd/mca-build -images-only` :
   - Compilation d'un binaire seul : **4,22 s** (`darwin/arm64`) / **7,64 s** (`linux/arm64`) `[Mesuré]` ; `mca-build -verify` : **0,69 s** `[Mesuré]`.
   - **Friction 1** : sans `-targets` / `-cmds`, `mca-build` compile **45 binaires** (15 commandes × 3 plateformes dont `linux/amd64` inutile sur Mac) séquentiellement `[Estimé : 60–120 s à froid]`.
   - **Friction 2** : la commande documentée `mca-build -images-only` ne recompile pas le binaire et reconstruit **les 7 images** (y compris `mca-worker-repair` 585 Mo et `mca-worker-ui` 1,4 Go) si on n'ajoute pas `-image-roles controller` `[Estimé : 2 à 5 min au lieu de ~15–25 s]`.
3. `mca-platform offline-images --only controller` :
   - **Friction 3 (duplication)** : reconstruit l'image contrôleur déjà construite à l'étape 2, exporte le `.tar`, supprime l'image du magasin, la réimporte puis la resauvegarde vers `/dev/null` (`offline.go:1550-1600`).
   - **Friction 4 (double hachage complet)** : appelle `regenerateSHA256SUMS` sur **les 5,8 Go** de `.local/offline-images/`, puis à la ligne suivante (`offline.go:1595`) appelle `oci.VerifySHA256SUMSFile` qui **rehache les 5,8 Go une 2e fois** (~2,7 s par passe `[Mesuré via offline-images --check]`).
   - **Friction 5** : arrête le builder Apple `container` (`container builder stop`), imposant un redémarrage à froid au tour suivant.
4. `mca-platform day0 --reload-controller` (`ops_modes.go:561-610`, `reload_cache.go:21-44`) :
   - **Friction 6 (3e hachage complet)** : rappelle `oci.VerifySHA256SUMSFile` (**3e passe sur 5,8 Go = 17,4 Go hachés séquentiellement** pour une image de 20 Mo !).
   - **Friction 7 (piège critique du tag `src-<hash>`)** : le `Deployment` `mca-controller` sur le cluster référence une image étiquetée par empreinte des sources (`docker.io/local/mca-controller:src-6562412de57e2f88`, `imagePullPolicy: IfNotPresent` `[Mesuré]`). Or `RunReload` charge la nouvelle archive `src-<nouveauHash>` dans les nœuds via `kiac load image`, **mais ne met pas à jour le `Deployment` ni ne redémarre le pod** ! Après modification du code Go du contrôleur, le pod continue donc de tourner sur l'ancienne image, et `day0 --verify` échoue dans `workloadMatchesArchive` (`verify_images.go:149-192`).
   - **Friction 8** : `RunReload` exécute systématiquement `RunTrimNodes` (2 pods `kubectl debug node/...` avec `sleep 2; fstrim -v /host` sur les 2 nœuds, `[Estimé : 10–20 s]`) même après un chargement d'image de 20 Mo.
5. **Étape cachée obligatoire** : `CONFIRM_REINSTALL_INFRA=mca-cluster mca-platform day0 --reinstall-infra-repo` pour mettre à jour `values-published.yaml` dans `ci-admin/infra-gitops` (ce qui **supprime et recrée le dépôt `infra-gitops`**, réenregistre le webhook Woodpecker, réapplique `mca-root` et attend la resynchronisation Argo CD) `[Estimé : 30–60 s]`.
6. `mca-platform day0 --verify` : **`70,67 s` `[Mesuré]`**.

Décomposition réelle de `mca-platform day0 --verify` (`MCA_JALONS=1`) `[Mesuré]` :

| Jalon `day0 --verify` | Durée `[Mesuré]` | Part | Ce qui est exécuté |
|---|---:|---:|---|
| Prérequis / contexte | 0,50 s | 0,7 % | Vérification contexte kube et configuration |
| `verify-config` | 2,04 s | 2,9 % | Pods, ApplicationSets, protections Forgejo, SonarQube, contrôleur, dette |
| `verify-disques` + GitOps + `verifyLocalImageAlignment` | **8,66 s** | **12,3 %** | Disques VM, hosts, clone `infra-gitops`, + **`container image save` vers `/tmp` de chacune des 5 images locales (~2,1 Go)** dans `storeMatchesArchive` (`verify_images.go:129-147`) |
| `verify-registre` | **17,90 s** | **25,3 %** | Push + pull réel d'une image de test sur les 2 nœuds |
| `verify-isolation` | **28,34 s** | **40,1 %** | Exécution séquentielle du Job K8s `mca-netpol-test` |
| `verify-ia` | **9,47 s** | **13,4 %** | Exécution séquentielle du Job K8s `mca-llm-preflight` |
| `verify-internet` + santé prod | 3,73 s | 5,3 % | Accès OSV/npm + état de production des projets |
| **Total `day0 --verify`** | **70,67 s** | **100 %** | **55,7 s (79 %) dans 3 sondes K8s séquentielles** rarement impactées par un changement métier |

**Bilan P2** : **5 à 6 commandes manuelles** et **`~4 à 6 min` `[Estimé consolidé avec mesures]`** entre une modification Go de `mca-controller` et un cluster vérifié, alors que la compilation + chargement d'une image de 20 Mo + redémarrage du pod (2 s `[Mesuré]`) pourrait être très rapide en une commande dédiée.

### 2.3 Parcours P3 — Modification d'une autre image Go (`mca-ci-step`, `mca-worker-repair`, `mca-worker-ui`, `mca-osv-refresh`)

- **Aucun cycle court dédié** : `mca-platform offline-images --only` n'accepte aujourd'hui que `controller` (`offline.go:1547`).
- Modifier 1 ligne dans `mca-ci-step` (`code/internal/cistep/`) ou `mca-worker-repair` (`code/internal/worker/`) oblige à reconstruire tout ou partie du cache, réinjecter les images dans les nœuds, mettre à jour `values-published.yaml` (`--reinstall-infra-repo`) et attendre le redémarrage de `mca-controller` (qui lit `MCA_IMAGE_CI_TOOLS` / `MCA_IMAGE_REPAIR_NODE` dans ses variables d'environnement) `[Estimé : 4 à 8 min]`.

### 2.4 Parcours P4 — Boucle PR complète MCO/MCS (`projects test-pr` → verdict → fusion → prod)

Commandes : `mca-platform platform production` puis `mca-platform projects test-pr demo-app --yes --json` (ou PR Renovate).

- **Manipulation manuelle** : `projects test-pr` crée la branche/PR et **rend la main immédiatement** sans attendre ni afficher le suivi du pipeline Woodpecker ni le verdict final (`code/internal/platform/projects/test_pr.go`). L'opérateur ou l'agent doit ensuite interroger manuellement Forgejo, Woodpecker, les logs du contrôleur et `kubectl`.
- **Pipeline PR Woodpecker (`code/internal/core/pipelines.go`)** : génère **10 à 12 étapes séquentielles** sur le backend Kubernetes de Woodpecker, avec un PVC `local-path` de 5 Gi partagé par pipeline :
  1. `clone` → 2. `validate` (`mca-ci-step`) → 3. `osv-scan` (`osv-scanner`) → 4. `security-gate` (`mca-ci-step`) → 5. `tests` (`npm ci && node --test --experimental-test-coverage`) → 6. `sonar-scan` (`sonar-scanner`, 125 Mo, JVM + analyse) → 7. `quality-gate` (`mca-ci-step` → polling API Sonar CE toutes les 3 s jusqu'à 240 s) → 8. `build` (Kaniko, push vers registre Forgejo) → 9. `preview-request` → 10. `preview-ready` (polling toutes les 5 s ; ApplicationSet `apps-previews` `requeueAfterSeconds: 30`) → 11. `publish-evidence` → 12. `report` (`candidate-result`).
  - Sur fusion vers `main` : un 2e pipeline relance `osv-reference`, `coverage-main` (**réexécute `npm ci` + tests**) et `sonar-main` (**relance un scan SonarQube complet**), tous non bloquants.
- **Temps morts cumulés `[Estimé d'après le code]`** :
  - Chaque étape CI démarre un conteneur Kubernetes distinct (10–12 démarrages par PR).
  - `sonar-scan` + attente Compute Engine (`quality-gate`) ajoutent typiquement **25 à 60 s par PR** (et autant sur `main`) `[Estimé]`.
  - Si un test ou la porte qualité échoue : le worker IA `mca-worker-repair` démarre un Job K8s (`mca-worker-repair`, 585 Mo), réinstalle `npm ci`, lance OpenHands + oMLX, puis soumet un patch qui relance **intégralement** les 10–12 étapes du pipeline PR.
  - Scrutation contrôleur `CONTROLLER_POLL_SECONDS=60` s, détection pipeline absent `PIPELINE_MISSING_SECONDS=180` s, Argo CD `timeout.reconciliation: 60s` + `jitter: 30s`, ApplicationSet `requeueAfterSeconds: 30` s.
  - Durée totale d'une PR nominale `demo-app` jusqu'à la promotion prod : **`~2,5 à 5 min` `[Estimé]`** (jusqu'à **6 à 12 min** avec 1 cycle de réparation IA).

### 2.5 Parcours P5 — Remise à zéro et arrêt/redémarrage du banc

| Opération | Durée | Frictions observées dans le code |
|---|---|---|
| `mca-platform platform status` | **0,15 s** `[Mesuré]` | Très rapide |
| `mca-platform platform diagnose` | **6,10 s** `[Mesuré]` | Correct |
| `mca-platform setup --check` | **2,62 s** `[Mesuré]` | Rapide |
| `mca-platform offline-images --check` | **2,67 s** `[Mesuré]` | Rapide (1 passe SHA-256) |
| `mca-platform platform stop` / `start` | **`~1,5 à 3 min` par arrêt/démarrage** `[Estimé]` | Arrêt propre séquentiel de 7 services + arrêt VM ; au redémarrage, attente séquentielle dominée par **SonarQube (81 s `Ready` `[Mesuré]` + attente API)** |
| `mca-platform reset reset` / `platform stop-and-reset` | **`~1,5 à 4 min`** `[Estimé]` (le message CLI annonce « environ 2 min » hors arrêt VM) | `runInternalStopResetBody` (`internal_reset.go:692-819`) exécute tout en série : suppression/recréation de `demo-app` + appel complet `day0 --add-project demo-app`, recréation séquentielle de `infra-gitops` / `apps-gitops` / `platform-values` s'ils ont de l'historique, purge SonarQube, vérifications séquentielles `recetteVerifierVierge`, suppression séquentielle des preuves/comptes, levée des pannes (`kubectl` en série), puis `RunTrimNodes` (`kubectl debug` sur les 2 nœuds, sauf sur `stop-and-reset` qui enchaîne ensuite l'arrêt complet des services et des VM) |

### 2.6 Parcours P6 — Installation complète (`offline-images` + `day0` + `--finalize`)

- `mca-platform offline-images` complet : construit et exporte 25 archives (5,8 Go dont 2,315 Go d'images UI et 1,115 Go de SonarQube) `[Estimé : 8 à 15 min selon réseau/cache]`.
- `mca-platform day0` : création des 2 VM, injection des 25 images (5,8 Go), déploiement Helm Forgejo / Argo CD / Woodpecker / SonarQube + attente `waitForSonarQubeReady` (81 s+ `[Mesuré]`), configuration des comptes, `day0 --verify` (70,7 s `[Mesuré]`) `[Estimé : 6 à 10 min]` + étape manuelle OAuth2/jeton Woodpecker (`--finalize`).

---

## 3. Analyse détaillée du premier cas : SonarQube

### 3.1 Ce que SonarQube coûte aujourd'hui à MCA

- **Mémoire vive** : **2 897 MiB au repos = 81,3 %** de tous les pods du cluster `[Mesuré]` (`sonarqube` 2 768 MiB + `postgresql` 129 MiB).
- **Disque** : **1,115 Go** dans `.local/offline-images/` (19 % du cache, 4 images) + **10 Gi** de PVC (2 × 5 Gi) `[Mesuré]`.
- **Latence** : **81 s** de démarrage pod `[Mesuré]` (×5 à ×80 plus lent que chaque autre service) + **2 étapes CI** par PR (`sonar-scan` + `quality-gate` avec polling CE) + **2 étapes** à chaque fusion sur `main` (`coverage-main` + `sonar-main`).
- **Couplage code et maintenance** : **736 occurrences dans 79 fichiers** (`grep -rn -i sonar code/ config/` `[Mesuré]`), 2 applications Argo CD (`sonarqube-app`, `sonarqube-resources`), 1 Job PostSync (`mca-sonar-gate`), 1 Dockerfile dédié (`code/images/Dockerfile.sonar-scanner`), 1 secret (`sonar-token.txt` / `mca-sonar-token`), 1 fichier privé (`values-sonarqube.yaml`) et des contrôles dédiés dans `day0 --verify`, `platform stop/start` et `stop-and-reset`.

### 3.2 Ce que SonarQube fait réellement dans MCA aujourd'hui

Inspection directe de `code/gitops/infra-gitops/sonarqube/resources/quality-gate.yaml`, `code/internal/controller/routes_ci.go:789-996`, `code/internal/controller/workers.go:292-317`, `code/internal/worker/common.go:419-425` et `code/internal/core/pipelines.go` :

1. **Porte qualité bloquante (`MCA`)** : contient **strictement 2 conditions** : `bugs > 0` et `vulnerabilities > 0`.
2. **Informations non bloquantes affichées** : `code_smells`, `security_hotspots` (listés dans le commentaire PR pour information) et **couverture des tests** (`lcov.info` produit par `node --test --experimental-test-coverage` sur `main`, affiché dans l'UI SonarQube sans bloquer, MCA-156).
3. **Alimentation de la réparation par IA (`mca-worker-repair`)** : en cas d'échec de `quality-gate`, le contrôleur interroge `/api/issues/search` (`types=BUG,VULNERABILITY`) et `/api/hotspots/search`, formate la liste structurée `(règle, fichier, ligne, sévérité, message)` dans `failure.Logs`, et lance le worker IA.
   - **Limitation majeure pour l'IA** (`code/internal/worker/common.go:424-425`) : le prompt indique explicitement au worker : *« SonarQube n'est PAS exécutable dans cet environnement : n'affirme jamais avoir vérifié l'analyse »*. L'agent IA répare donc **à l'aveugle** sans pouvoir rejouer l'analyseur localement avant de soumettre son patch, ce qui oblige à relancer un pipeline PR complet (2–5 min) pour savoir si le correctif satisfait la porte !
4. **Mode dégradé sécurité (`security-first`)** : sur une PR de sécurité, si la réparation qualité échoue après `MAX_FIX_ATTEMPTS`, le contrôleur accorde une dérogation (`quality-waived`) et enregistre la dette dans l'issue `MCA — dette de sécurité` plutôt que de bloquer le correctif de CVE.
5. **Désactivation déjà partiellement prévue** : `quality.sonar.enabled: false` dans `config/projects.yaml` retire les étapes Sonar du pipeline Woodpecker et les contrôles Sonar de `day0 --verify`, **mais SonarQube et PostgreSQL restent déployés, démarrés et consommés en RAM/disque sur le cluster**.
