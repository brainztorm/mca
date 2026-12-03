# MCA-411 — Conception : pistes d'allègement, comparatif SonarQube et arbitrages

Ce document compare les pistes d'allègement et d'accélération issues des mesures de `research.md`, sans engager aucune implémentation avant accord explicite (règles n° 1 et n° 3 d'`AGENTS.md`).

---

## 1. Capacités à préserver pour la démonstration MCO/MCS (socle non négociable)

En cohérence avec `docs/vision.md` et la règle n° 4 (MCA est une preuve de concept destinée à démontrer le concept MCO/MCS, puis à être exploitée via `infra-gitops`), toute simplification doit préserver :

1. **Détection et proposition automatique des mises à jour** : Renovate + base OSV locale (`mca-osv-refresh`).
2. **Pipeline central imposé et signé par le contrôleur** : impossible pour une PR applicative de contourner les garde-fous (`mca-ci-step`, protection de branche `main` avec statut `mca/validated`).
3. **Porte sécurité dépendances (OSV)** : blocage des CVE connues, priorité `security-first`, exception administrateur (`allowed_vulnerabilities`) et traçabilité de la dette.
4. **Tests applicatifs + réparation automatique par IA locale (OpenHands + oMLX)** : diagnostic déterministe, périmètre modifiable borné, rejeu local dans le worker, escalade au plafond de tentatives.
5. **Contrôle statique de code sur PR** (à arbitrer : maintenu via SonarQube, remplacé par un analyseur CLI léger ou rendu optionnel) : capacité à démontrer qu'un bug ou une faille de code est bloqué sur PR et réparable par l'IA.
6. **Immuabilité et GitOps complet** : image construite par Kaniko (digest immuable), préproduction Argo CD vérifiée, fusion fast-forward par `mca-controller`, promotion du **même digest** en production, et retour arrière automatique si la prod ne démarre pas.
7. **Exploitation GitOps** : dépôt `infra-gitops` contrôlé, isolation réseau des workers (`NetworkPolicy`) et contrôle préflight (`--verify`).

---

## 2. Comparatif détaillé du cas n° 1 : SonarQube face aux alternatives plus légères

### 2.1 Les 4 options étudiées

- **Option S1 — Maintenir SonarQube tel quel** : statu quo (serveur SonarQube + PostgreSQL + `sonar-scanner` + porte `MCA` à 2 règles + UI couverture).
- **Option S2 — Rendre SonarQube optionnel (non déployé par défaut)** : ne déployer `sonarqube-app` / `sonarqube-resources` et ne cacher ses 4 images que si un projet active `quality.sonar.enabled: true` (ou profil explicite `--with-sonar`). Sur la démo par défaut, `quality.sonar.enabled: false`.
- **Option S3 — Remplacer SonarQube par une analyse statique CLI légère en étape CI** : exécuter un analyseur embarqué directement dans une étape Woodpecker (sans serveur ni base de données), produisant un rapport JSON normalisé (`règle, fichier, ligne, sévérité, message` + résumé couverture `lcov`) lu par `mca-ci-step quality-gate` → `mca-controller`.
  - Candidats CLI adaptés à Node.js (et extensibles multi-langages pour MCA-160) :
    - **S3a — Semgrep CE (Open Source)** : analyseur SAST + détection de bugs multi-langages (JS/TS, Go, Python, Java, Dockerfile…), sortie JSON native, règles locales hors ligne, **1 seul outil pour tous les futurs profils MCA-160**, ~150–250 Mo d'image, 2 à 5 s d'exécution sur `demo-app`.
    - **S3b — Outils natifs par écosystème** : pour Node.js **ESLint** (ou **Oxlint** / **Biome**, binaire natif < 30 Mo, < 0,2 s !) + plugin sécurité (`eslint-plugin-security`), et pour Go `golangci-lint` / `govulncheck`. Très léger (< 50 Mo) et rapide (< 2 s), mais une configuration par langage à maintenir.
    - **Couverture de tests (MCA-156)** : `node --test --experimental-test-coverage` produit déjà `lcov.info` et le pourcentage sur stdout ; au lieu d'une UI SonarQube à 2,9 Gio de RAM, `mca-ci-step` parse `lcov.info` (quelques lignes de Go) et publie le taux de couverture dans le **commentaire PR Forgejo** et les artefacts de preuve (ou un badge/statut dans Forgejo).
- **Option S4 — Retirer complètement la porte d'analyse statique du PoC** : conserver OSV + tests unitaires/non-régression + préproduction + promotion/rollback, et supprimer les 736 références Sonar.

### 2.2 Tableau comparatif

| Critère | S1 : Garder SonarQube | S2 : SonarQube optionnel (off par défaut) | S3 : Analyse statique CLI légère (ex. Semgrep CE ou ESLint/Oxlint) | S4 : Retirer la porte statique |
|---|---|---|---|---|
| **Contrôles utiles sur PR** | Bugs + vulnérabilités bloquants ; smells/hotspots informatifs | Aucun par défaut (actif si réactivé) | **Bugs + vulnérabilités bloquants** (règles équivalentes ou meilleures en SAST) ; avertissements informatifs | Aucun contrôle statique de code (OSV + tests uniquement) |
| **Restitution des résultats** | Commentaire PR + tableau de bord Web SonarQube + couverture `main` | Commentaire PR sans bloc qualité ; pas d'UI Sonar par défaut | **Commentaire PR enrichi** (liste défauts + taux couverture `lcov` + évolution), artefacts de preuve et issue `dette de sécurité` conservés ; pas d'UI Web dédiée | Commentaire PR simplifié ; couverture absente ou affichée via `tests` |
| **Effet sur la réparation par IA** | **Aveugle** : le worker IA ne peut pas lancer SonarQube en local (`common.go:424`), doit attendre un cycle CI complet pour vérifier son patch | Réparation qualité désactivée par défaut | **Nette amélioration** : le binaire CLI peut être embarqué dans `mca-worker-repair` → **l'agent IA rejoue l'analyseur localement** avant de soumettre le diff, comme il le fait pour `npm test` ! | Perte du scénario de démonstration « réparation IA d'une faille statique » |
| **Gain RAM cluster `[Mesuré/Estimé]`** | 0 (garde **2 897 MiB = 81,3 %**) | **-2 897 MiB (-81,3 %)** par défaut | **-2 897 MiB (-81,3 %)** permanent (0 pod permanent, 0 BDD) | **-2 897 MiB (-81,3 %)** permanent |
| **Gain disque `.local/offline-images/`** | 0 (garde **1,115 Go**) | **-1,115 Go (-19 %)** par défaut | **-0,9 à -1,05 Go** (image CLI 30 à 200 Mo vs 1,115 Go) | **-1,115 Go (-19 %)** |
| **Gain démarrage / arrêt / reset** | 0 (garde **81 s** boot pod `[Mesuré]`) | **-80 à -120 s** par boot/install/reset | **-80 à -120 s** par boot/install/reset | **-80 à -120 s** par boot/install/reset |
| **Gain durée pipeline PR** | 0 (garde `sonar-scan` + polling CE : ~25–60 s `[Estimé]`) | **-25 à -60 s** par PR + suppression `coverage-main`/`sonar-main` | **-20 à -50 s** par PR (analyse CLI en **1 à 5 s** dans l'étape `tests` ou dédiée, 0 polling CE) | **-25 à -60 s** par PR + suppression `coverage-main`/`sonar-main` |
| **Simplicité code (736 refs / 79 fichiers)** | 0 (tout conservé) | **Négatif à court terme** (ajoute des `if` partout tout en gardant les 736 refs) | **Très positif** : supprime PostgreSQL, 2 apps Argo CD, Job `mca-sonar-gate`, `sonar-token.txt`, `values-sonarqube.yaml`, API CE polling | **Maximal** : suppression nette de tout le sous-système |
| **Compatibilité multi-langages (MCA-160)** | Bonne (natif Sonar) | Bonne si réactivé | **Excellente** avec Semgrep CE (un seul contrat JSON multi-langages) ; moyenne avec outils par langage | Sans objet |
| **Effort d'implémentation** | Nul | **Faible** (conditionner Helm/Argo CD, `offline-images`, `platform stop/start`, `day0`) | **Moyen** (remplacer le backend `quality-gate` du contrôleur/cistep + image CLI + nettoyer les 79 fichiers) | **Faible à moyen** (nettoyage propre des 79 fichiers et tests) |
| **Réversibilité** | Immédiate | **Immédiate** (1 drapeau de config) | **Bonne** (contrat `quality-gate` reste abstrait côté contrôleur : on peut brancher un autre backend) | **Moyenne** (réintroduction depuis l'historique git) |

**Synthèse SonarQube** : garder un serveur Java + PostgreSQL de **2,9 Gio de RAM** et **81 s de démarrage** uniquement pour vérifier `bugs == 0`, `vulnerabilities == 0` et afficher un pourcentage `lcov` est disproportionné pour un PoC d'itération rapide. **L'option S3 (analyse statique CLI légère — Semgrep CE ou Oxlint/ESLint)** offre le meilleur équilibre : elle libère **81 % de la RAM cluster**, supprime **~1 Go** d'images et **> 80 s** au démarrage, **préserve la démonstration MCO/MCS complète** (blocage PR + réparation IA + couverture en commentaire PR) et **améliore même la boucle IA** en rendant l'analyse rejouable localement dans le worker. **L'option S2** est une alternative ultra-rapide si l'on veut garder l'option SonarQube activable à la demande, mais elle laisse le poids de maintenance des 79 fichiers.

---

## 3. Catalogue complet des pistes d'allègement et d'accélération (plateforme + outils de dev)

### Axe A — Validation Go locale (`mca-check` et tests unitaires)

| # | Piste | Gain attendu | Effort | Effet sur les tests | Réversibilité |
|---|---|---|---|---|---|
| **A1** | **Accélérer `internal/platform/ops` (98,8 % du temps de `go test`)** : injecter une interface `Runner` (comme `day0`) au lieu de muter `PATH` via `t.Setenv` + scripts `/bin/sh` sur disque, et activer `t.Parallel()` | **`mca-check --all` de ~145 s → ~25–30 s (gain ×5 `[Estimé sur mesure 20,7 s de day0]`)** | Moyen (refacto tests `ops`) | **Aucun retrait de couverture** : mêmes scénarios exécutés en mémoire en parallèle | Totale |
| **A2** | **Exploiter `mca-check --only` (mode incrémental auto déjà codé)** dans les procédures quotidiennes (en gardant `--all` avant fusion) | Validation pendant le dev : **0,16 s à ~5 s** `[Mesuré]` au lieu de 145 s | Très faible (doc / habitude / éventuellement drapeau `--fast` explicite) | Aucun (le contrôle complet reste exigé avant fusion) | Totale |

### Axe B — Cycle court de développement et redéploiement (`mca-build`, `offline-images`, `day0`)

| # | Piste | Gain attendu | Effort | Effet sur les tests | Réversibilité |
|---|---|---|---|---|---|
| **B1** | **Corriger le cycle court et créer une commande unique de boucle dev** (ex. `mca-platform dev reload --role controller\|ci-tools\|repair-node\|renovate`) : compile **1 seule cible (`linux/arm64`)**, construit **1 seule image**, la charge dans `kiac`, **met à jour le tag/image sur le cluster et redémarre le pod** (sans détruire/recréer `infra-gitops` dans Forgejo !), et supporte tous les rôles Go | Cycle modif Go → pod actif : **de ~4–6 min (5–6 commandes) → ~20–30 s (1 commande)** `[Estimé sur 7,6 s build + 2 s pod Ready]` ; débloque le cycle court pour `ci-tools`, `repair-node`, `renovate` | Moyen | **Énorme gain de vitesse d'itération** ; laisse l'alignement `infra-gitops` propre pour la validation finale (ou met à jour `values-published.yaml` par simple commit Git sans recréer le dépôt) | Totale (outil de dev) |
| **B2** | **Supprimer les redondances de `offline-images --only` et `day0 --reload-controller`** : ne pas hacher 3 fois les 5,8 Go (17,4 Go lus !), ne mettre à jour que la ligne modifiée de `SHA256SUMS`, ne pas exécuter `container builder stop` ni `RunTrimNodes` (2 pods `kubectl debug`) à chaque reload | **-20 à -45 s par itération** ; élimine le démarrage à froid du builder Apple `container` | Faible | Aucun sur la couverture ; préserve l'intégrité du cache | Totale |
| **B3** | **Alléger `mca-build` par défaut sur Mac** : ne compiler que les cibles utiles au poste (`darwin/arm64` + `linux/arm64`, en gardant `linux/amd64` derrière `-all-targets` pour release/Linux) et paralléliser les compilations indépendantes | **-33 % de binaires (30 au lieu de 45)** + gain ×3 à ×4 sur un rebuild complet `[Estimé]` | Faible | Aucun (`linux/amd64` reste testable à la demande) | Totale |
| **B4** | **Accélérer `day0 --verify`** (`70,67 s` `[Mesuré]`) : (1) **paralléliser** les 3 sondes K8s indépendantes (`verify-registre` 17,9 s, `verify-isolation` 28,3 s, `verify-ia` 9,5 s) ; (2) ajouter `--quick` (saute ces 3 sondes infra invariantes lors d'itérations métier) ; (3) dans `storeMatchesArchive`, comparer le digest sans exporter 2,1 Go via `container image save` à chaque run | `--verify` complet : **70,7 s → ~32–38 s** ; `--verify --quick` : **~5–8 s** `[Estimé sur mesures jalons]` | Faible à moyen | Le mode complet garde 100 % des 25 contrôles ; `--quick` sert en boucle dev | Totale |

### Axe C — Empreinte plateforme inutile ou optionnelle

| # | Piste | Gain attendu | Effort | Effet sur les tests | Réversibilité |
|---|---|---|---|---|---|
| **C1** | **Ne pas construire/cacher `mca-worker-ui` + `playwright` quand aucun projet n'utilise `ui:`** (`uiRunnerWanted` dans `offline.go` aligné sur `config/projects.yaml`, avec option `--with-ui` pour forcer) | **-2,315 Go (-40 % de `.local/offline-images/` `[Mesuré]`)**, gain majeur sur `offline-images`, `day0` (injection VM) et `storeMatchesArchive` | Très faible | Aucun sur `demo-app` par défaut (`ui:` déjà commenté) ; réactivable dès qu'un test UI est lancé | Immédiate |
| **C2** | **Supprimer l'agent Woodpecker générique redondant (`woodpecker/woodpecker-agent-0`) et le PVC orphelin `woodpecker/maven-cache` (5 Gi `Pending`)** | -1 pod, -1 PVC bloqué en `Pending`, -1 service dans `servicesStopOrder` (arrêt/démarrage plus simple et plus propre) | Très faible | Aucun (tous les pipelines MCA tournent sur `mca-ci/woodpecker-mca-agent-0`) | Totale |
| **C3** | **Désactiver `argocd-dex-server` et `argocd-notifications-controller`** dans `RenderArgoCDValues()` (`dex.enabled: false`, `notifications.enabled: false`) | -2 pods permanents, **-44 MiB RAM**, **-30 Mo** d'image (`dex`), démarrage Argo CD plus léger | Très faible (2 lignes Helm) | Aucun (ni Dex ni notifications utilisés par MCA) | Immédiate |
| **C4** | **Ne pas injecter dans le cluster ni dupliquer les images de base de build** (`renovate:44.264.1` 415 Mo, `python:3.12-bookworm` 354 Mo, `playwright` 915 Mo) une fois les images dérivées construites | **-769 Mo à -1,68 Go** d'archives/injection cluster `[Mesuré]` (selon C1) | Faible | Aucun à l'exécution cluster (seules les images `local/mca-*` tournent) ; conserver un cache de build local séparé si besoin hors ligne | Totale |
| **C5** | **Nettoyer `.local/test-tmp/`** (et purger automatiquement les répertoires temporaires obsolètes comme `mca-256-go-build`) | **-3,6 Go** immédiats sur le disque local `[Mesuré]` | Trivial | Aucun | Immédiate |

### Axe D — Chaîne CI, latences de scrutation et ergonomie des tests end-to-end

| # | Piste | Gain attendu | Effort | Effet sur les tests | Réversibilité |
|---|---|---|---|---|---|
| **D1** | **Ajouter `--watch` à `mca-platform projects test-pr`** : suivre automatiquement le pipeline Woodpecker, les étapes, les éventuelles réparations IA et afficher le verdict final avec durée totale et code retour | **Supprime les allers-retours manuels** (Forgejo + Woodpecker + `kubectl logs`) ; rend les essais réels reproductibles et mesurables en 1 commande | Faible à moyen | Améliore fortement l'ergonomie et la traçabilité des tests E2E | Totale |
| **D2** | **Réduire le nombre d'étapes (pods) dans le pipeline Woodpecker** (`code/internal/core/pipelines.go`) : ex. fusionner `osv-scan` + `security-gate` (ou `tests` + analyse statique CLI S3) et éviter de relancer `npm ci` dans un pipeline `main` secondaire si non requis | **-3 à -5 créations de pods K8s par PR** (**-20 à -45 s par PR** `[Estimé]`) ; moins de pression I/O sur `local-path` | Moyen | Conserve tous les verdicts et preuves ; réduit le bruit de logs | Totale |
| **D3** | **Raccourcir les périodes de scrutation en mode banc de test** (`CONTROLLER_POLL_SECONDS` 60 s → 15 s, Argo CD ApplicationSet `requeueAfterSeconds` 30 s → 10 s, `timeout.reconciliation` 60 s → 30 s) | **-20 à -60 s de temps mort** sur détection PR, préproduction et promotion prod `[Estimé]` | Très faible (réglages `config/mca.env` et templates) | Accélère tous les tests E2E (légère hausse CPU négligeable sur MacStudio2 : < 1 %) | Immédiate |
| **D4** | **Ajouter une remise à zéro rapide de recette (`reset --fast`)** : remet à zéro `demo-app` (PR, branches, préprod, état contrôleur) **sans** recréer `infra-gitops` ni rejouer le `day0 --verify` complet ni `TrimClusterNodes` | Remise à zéro entre 2 scénarios : **de ~3–5 min → ~15–30 s** `[Estimé]` | Moyen | Idéal pour enchaîner plusieurs tests MCO/MCS ; `stop-and-reset` complet reste disponible | Totale |

---

## 4. Critères mesurables de vérification des gains

Pour valider concrètement les simplifications qui seront retenues, chaque indicateur ci-dessous sera comparé à la référence mesurée le 2026-12-03 (`commit 7f21cdb`) :

| Indicateur | Référence actuelle (`7f21cdb`) | Cible visée (si les lots prioritaires sont retenus) | Commande de mesure |
|---|---|---|---|
| **RAM pods cluster au repos** | **3 564 MiB** `[Mesuré]` | **≤ 700 MiB** (-80 %, sans SonarQube ni pods inutiles) | `kubectl top pods -A` |
| **Taille `.local/offline-images/`** | **5,8 Go** `[Mesuré]` | **≤ 1,8 Go** (-70 %, sans UI par défaut, sans Sonar, sans bases dupliquées) | `du -sh .local/offline-images` |
| **Démarrage service le plus lent (`PodScheduled → Ready`)** | **81 s** (SonarQube) `[Mesuré]` | **≤ 15 s** (Forgejo) | Horodatages conditions pods K8s |
| **Durée `mca-check --all`** | **135–151 s** `[Mesuré]` | **≤ 30 s** (gain ×5 via `internal/platform/ops`) | Chrono `mca-check --all` |
| **Durée `day0 --verify`** | **70,7 s** `[Mesuré]` | **≤ 35 s** (complet parallèle) / **≤ 10 s** (`--quick`) | Chrono `mca-platform day0 --verify` |
| **Cycle modif Go (`mca-controller` ou `cistep`/`worker`) → actif sur cluster** | **~4–6 min, 5–6 commandes** `[Estimé]` | **≤ 30 s, 1 commande** | Chrono commande de reload dev |
| **Verdict PR nominale `demo-app`** | **~2,5–5 min** + suivi manuel `[Estimé]` | **≤ 90 s** en 1 commande (`test-pr --watch`) | Chrono `mca-platform projects test-pr --watch` |

---

## 5. Questions d'arbitrage à soumettre à l'utilisateur

Les points suivants nécessitent une décision explicite avant tout passage en planification ou implémentation :

1. **Sort de SonarQube** : maintenir tel quel (S1), désactiver par défaut en option (S2), remplacer par un analyseur statique CLI léger en CI rejouable par l'IA (S3 — Semgrep CE ou Oxlint/ESLint) ou retirer la porte statique (S4) ?
2. **Priorité sur les chantiers d'accélération de la boucle de développement** : quels lots retenir et dans quel ordre parmi : (a) `mca-check --all` / tests `ops` (×5), (b) cycle court unifié 1 commande tous rôles Go + `--verify` parallélisé/`--quick`, (c) allègement images/pods inutiles (UI optionnel, agent Woodpecker en double, PVC `maven-cache`, Argo CD Dex/Notifications, doublons de base), (d) accélération pipeline PR + `test-pr --watch` + `reset --fast` ?
3. **Couverture de tests (MCA-156)** : si SonarQube n'est plus déployé par défaut, suffit-il d'afficher la couverture `lcov` dans le commentaire PR Forgejo (et les preuves), ou faut-il conserver une interface dédiée ?
4. **Découpage des tickets** : garder la suite dans MCA-411 ou créer des tickets distincts par lot après validation du périmètre (règle n° 5 : aucune issue sans accord) ?
