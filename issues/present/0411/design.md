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

## 5. Dossier d'arbitrage (présentation fonctionnelle et questions numérotées)

### 5.1 Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?**
   Du confort, du poids et de la vitesse quotidienne pour faire évoluer et tester MCA : démarrer ou réinitialiser la plateforme locale, modifier un composant de MCA et voir la modification tourner sur le cluster, lancer les tests automatiques du dépôt, puis ouvrir une demande de fusion de démonstration (PR) et observer son verdict jusqu'à la production.

2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - **Problème A — Un service d'analyse qualité très lourd au démarrage et en mémoire** : à chaque démarrage, installation ou remise à zéro de la plateforme, SonarQube et sa base de données consomment **81 % de la mémoire de tous les services du cluster** (~2,9 Go sur 3,5 Go), **1,1 Go d'images** et imposent **81 secondes d'attente** (contre 1 à 15 s pour tous les autres services), alors qu'en pratique MCA ne vérifie que « 0 bug, 0 vulnérabilité » et un taux de couverture non bloquant. De plus, lorsqu'un problème qualité bloque une PR, l'IA de réparation ne peut pas rejouer SonarQube en local et doit réparer à l'aveugle, ce qui oblige à relancer tout un pipeline de 2 à 5 minutes pour savoir si le correctif fonctionne.
   - **Problème B — Un cache d'images très volumineux pour des briques inactives par défaut** : **40 % des 5,8 Go d'images locales** (2,3 Go) servent uniquement aux tests d'interface navigateur (Playwright), alors que les tests d'interface sont désactivés par défaut sur l'application de démonstration. Cela ralentit la préparation des images, l'installation et les contrôles d'alignement.
   - **Problème C — Des boucles de développement et de test trop lentes** : vérifier tout le dépôt localement prend ~2 min 25 (dont 99 % dus à une seule suite de tests exécutée séquentiellement) ; redéployer une modification du contrôleur sur le cluster exige 5 à 6 commandes et ~4 à 6 minutes (avec un défaut actuel qui ne bascule même pas le pod sur la nouvelle image sans réinstaller tout le dépôt d'infrastructure) ; vérifier la plateforme prend 71 s ; remettre à zéro entre deux essais prend 3 à 5 min ; et suivre une PR de test demande plusieurs commandes manuelles.
   - **Problème D — Des petits vestiges inutilisés qui encombrent la plateforme** : un second agent CI jamais sollicité, un volume de cache bloqué en attente, deux composants Argo CD inactifs (authentification SSO et notifications) et 3,6 Go de fichiers temporaires résiduels.

3. **Quel problème veut-on résoudre ?**
   Rendre MCA **beaucoup plus léger** (diviser par 5 la mémoire au repos, réduire fortement la taille des images et le temps de démarrage) et **beaucoup plus rapide à faire évoluer et tester** (tests locaux sous 30 s, redéploiement d'une modification en une commande en ~20 à 30 s, remise à zéro rapide en développement, verdict de PR lisible en une commande), **sans rien perdre de la démonstration complète MCO/MCS** (mises à jour automatiques, blocage des failles, tests + réparation par IA locale, préproduction vérifiée, déploiement GitOps immuable et retour arrière automatique).

4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **Allègements techniques inclus d'office dans le futur plan (ne changent aucun comportement visible)** : paralléliser les tests locaux sans en supprimer aucun (A1), unifier et corriger le cycle court en une seule commande pour tous les composants Go (B1–B3), paralléliser la vérification de plateforme et proposer un mode rapide pour le développement (B4), supprimer les vestiges inutilisés (C2–C5), réduire les étapes redondantes et les temps morts de scrutation en test (D2–D3) et ajouter un suivi en direct des PR de test (D1).
   - **Cinq choix structurants soumis à votre arbitrage** : le sort de SonarQube (**question 1**), l'affichage de la couverture de tests si SonarQube n'est plus déployé par défaut (**question 2**), le chargement à la demande de l'image navigateur de 2,3 Go (**question 3**), l'ajout d'une remise à zéro rapide de développement à côté de la remise à zéro complète de recette (**question 4**), et le découpage en tickets pour la suite (**question 5**).

---

### Question 1 — Quel sort réserver à SonarQube dans la chaîne MCA ?

- **Situation actuelle** : SonarQube et sa base PostgreSQL tournent en permanence sur le cluster, analysent chaque PR (porte bloquante « 0 bug, 0 vulnérabilité ») puis la branche principale, et fournissent un tableau de bord web.
  *Détails techniques pour l'agent* : `sonarqube-sonarqube-0` (2 768 MiB, 81 s `PodScheduled → Ready`) + `sonarqube-postgresql-0` (129 MiB) = 2 897 MiB (81,3 % des 3 564 MiB pods) ; 4 images = 1,115 Go ; 736 occurrences dans 79 fichiers (`code/` et `config/`) ; le worker IA ne peut pas lancer SonarQube en local (`code/internal/worker/common.go:424-425`) ; règles concernées dans `docs/manuals/administrator/business-rules.md` (R1, R4, R10, R15, R18 et section « Politique sécurité d'abord, Sonar et dette de sécurité »).
- **Pourquoi c'est à l'utilisateur de décider** : choix structurant d'architecture, de coût en ressources (81 % de la RAM cluster), de périmètre fonctionnel (présence ou non d'un tableau de bord web qualité) et de règles de gestion.
- **Options réalistes** :
  - **`1.1` (Recommandée) — Remplacer SonarQube par un analyseur statique léger lancé directement dans le pipeline (ex. Semgrep CE)**
    - *Ce qui se passe* : suppression du serveur SonarQube, de PostgreSQL et du tableau de bord web dédié ; à la place, une étape rapide dans le pipeline analyse le code (bugs et vulnérabilités), applique la même porte qualité (y compris la tolérance « sécurité d'abord ») et publie les constats dans le commentaire de PR. Variante ultra-légère limitée à Node.js si souhaité : Oxlint/ESLint (< 50 Mo).
    - *Pour les développeurs* : retour beaucoup plus rapide sur chaque PR (-20 à -50 s) ; constats lisibles directement dans le commentaire de PR, sans onglet web séparé ; l'IA de réparation peut rejouer l'analyseur localement avant de pousser son correctif (moins d'allers-retours).
    - *Pour l'administrateur* : plus de serveur SonarQube ni de base de données à démarrer, sauvegarder, réinitialiser ou surveiller ; démarrage plateforme ramené à ~15 s ; -81 % de RAM au repos ; -1 Go d'images ; code et manifestes nettement simplifiés.
    - *Pour les applications qui passent dans la chaîne* : même niveau de blocage des bugs et failles de code, meilleure efficacité de la réparation IA, compatibilité multi-langages native avec Semgrep CE.
    - *Coût et réversibilité* : effort moyen (remplacer le connecteur qualité et nettoyer les 79 fichiers) ; bonne réversibilité (le contrôleur reste découplé du moteur d'analyse).
  - **`1.2` — Garder SonarQube disponible, mais désactivé par défaut**
    - *Ce qui se passe* : la plateforme standard ne déploie ni ne met en cache SonarQube ; un projet qui le souhaite peut toujours l'activer explicitement.
    - *Pour les développeurs* : plus d'analyse statique active par défaut sur la démo, sauf activation volontaire.
    - *Pour l'administrateur* : même gain mémoire/disque/démarrage par défaut, mais tout le code et les 79 fichiers liés à SonarQube restent à maintenir avec deux chemins (avec/sans Sonar).
    - *Pour les applications qui passent dans la chaîne* : pas de contrôle statique de code par défaut sur la démo.
    - *Coût et réversibilité* : effort faible ; réversibilité immédiate (un réglage).
  - **`1.3` — Retirer complètement le contrôle statique de code**
    - *Ce qui se passe* : suppression nette de SonarQube sans remplacement ; la chaîne conserve l'analyse des dépendances (OSV), les tests automatiques, la préproduction et le déploiement GitOps.
    - *Pour les développeurs* : pipeline plus court et plus simple, mais les bugs ou failles statiques du code applicatif ne sont plus détectés par la plateforme.
    - *Pour l'administrateur* : allègement maximal (RAM, disque, démarrage et suppression complète des 79 fichiers).
    - *Pour les applications qui passent dans la chaîne* : perte du scénario de démonstration « faille ou bug de code statique réparé par l'IA ».
    - *Coût et réversibilité* : effort faible à moyen ; réversibilité moyenne (réintroduction via historique Git).
  - **`1.4` — Conserver SonarQube tel quel**
    - *Ce qui se passe* : statu quo complet sur la partie qualité.
    - *Pour les développeurs* : conservation du tableau de bord web SonarQube, mais pipelines plus longs et réparation IA toujours aveugle sur les défauts qualité.
    - *Pour l'administrateur* : conservation de 81 % de la RAM cluster, 81 s de démarrage et 1,1 Go d'images.
    - *Pour les applications qui passent dans la chaîne* : comportement inchangé.
    - *Coût et réversibilité* : effort nul ; réversibilité immédiate.
- **Si l'utilisateur ne décide pas** : SonarQube reste déployé tel quel (`1.4`), ce qui bloque l'essentiel du gain mémoire (-81 %) et temps de démarrage (-81 s).
- **Recommandation** : **`1.1`** (remplacement par un analyseur statique léger en CI, avec **Semgrep CE** comme moteur par défaut pour couvrir aussi les futurs langages de MCA-160). C'est la seule option qui libère 81 % de la RAM et 81 s au démarrage tout en conservant — et même en améliorant — la démonstration de réparation par IA.
- **Tâches bloquées / qui peuvent avancer** : bloque la refonte qualité et le nettoyage du socle Sonar ; n'empêche pas d'accélérer les tests locaux (`A1`), le cycle court (`B1–B4`) et le ménage des vestiges (`C2–C5`).

---

### Question 2 — Si SonarQube n'est plus déployé par défaut (choix `1.1`, `1.2` ou `1.3`), comment restituer la couverture des tests ?

- **Situation actuelle** : la couverture des tests est mesurée sans bloquer la PR et envoyée à SonarQube pour affichage sur la branche principale.
  *Détails techniques pour l'agent* : décision MCA-151 / MCA-156 ; `node --test --experimental-test-coverage` produit `.mca/lcov.info` ; étapes `regression` et `coverage-main` dans `code/internal/core/pipelines.go`.
- **Pourquoi c'est à l'utilisateur de décider** : sans serveur SonarQube, l'interface web de couverture disparaît ; c'est un choix sur ce qui reste visible pour le développeur et lors des démonstrations.
- **Options réalistes** :
  - **`2.1` (Recommandée) — Publier le taux de couverture dans le commentaire de PR et les preuves enregistrées**
    - *Ce qui se passe* : la chaîne lit le fichier de couverture déjà produit par les tests et affiche le pourcentage global (et par fichier si besoin) dans le commentaire de la PR et les preuves de la forge.
    - *Pour les développeurs* : information immédiatement visible dans la PR, sans outil externe.
    - *Pour l'administrateur* : zéro service supplémentaire, suppression de l'étape redondante qui relançait les tests après fusion sur `main`.
    - *Pour les applications qui passent dans la chaîne* : couverture toujours mesurée sans bloquer, aucun changement de contrat.
    - *Coût et réversibilité* : effort très faible ; réversibilité totale.
  - **`2.2` — Publier en plus un rapport de couverture consultable fichier par fichier dans les artefacts de la forge**
    - *Ce qui se passe* : en plus du résumé en commentaire PR, la chaîne génère et dépose un rapport HTML consultable dans les artefacts de la forge.
    - *Pour les développeurs* : vue détaillée ligne par ligne conservée, sans serveur permanent.
    - *Pour l'administrateur* : pas de service permanent, mais un peu plus d'artefacts stockés et une génération HTML à maintenir.
    - *Pour les applications qui passent dans la chaîne* : léger temps supplémentaire en fin de test.
    - *Coût et réversibilité* : effort faible ; réversibilité totale.
  - **`2.3` — Retirer la mesure de couverture de tests**
    - *Ce qui se passe* : les tests tournent normalement sans générer ni publier de taux de couverture.
    - *Pour les développeurs* : plus d'indicateur de couverture visible sur la PR.
    - *Pour l'administrateur* : pipeline encore légèrement simplifié.
    - *Pour les applications qui passent dans la chaîne* : aucun effet sur la sécurité ni sur la fiabilité des tests.
    - *Coût et réversibilité* : effort très faible ; réversibilité totale.
- **Si l'utilisateur ne décide pas** : la question reste sans objet si `1.4` est retenue ; si SonarQube est retiré, aucun affichage de couverture de remplacement n'est prévu.
- **Recommandation** : **`2.1`**, qui préserve l'information utile au bon endroit (la PR) pour un coût quasi nul.
- **Tâches bloquées / qui peuvent avancer** : conditionne l'adaptation du pipeline et des commentaires PR uniquement si `1.1`, `1.2` ou `1.3` est choisie.

---

### Question 3 — Faut-il ne construire et charger l'image navigateur des tests d'interface (2,3 Go) qu'à la demande ?

- **Situation actuelle** : les tests d'interface sont désactivés par défaut sur l'application de démonstration, mais la préparation des images construit, archive et charge malgré tout l'image navigateur complète (**2,3 Go = 40 %** du cache d'images local).
  *Détails techniques pour l'agent* : `local/mca-worker-ui` (1,4 Go) + `playwright:v1.64.0-noble` (915 Mo) = 2,315 Go sur 5,8 Go ; `uiRunnerWanted` vaut `true` par défaut dans `code/internal/platform/ops/offline.go:206-210`. **Attention — retour sur deux consignes antérieures** (règle n° 3 d'`AGENTS.md`) : la règle R4 (`docs/manuals/administrator/business-rules.md`) prévoit que « le master publie le catalogue d'images avec le navigateur » pour permettre d'activer le bloc `ui` par une simple PR sur `infra-gitops`, et la décision 14.2 de MCA-408 (citée dans MCA-410) maintenait `local/mca-worker-ui` construite et livrée par défaut.
- **Pourquoi c'est à l'utilisateur de décider** : revient explicitement sur une consigne antérieure (R4 et décision 14.2 de MCA-408) et change le geste d'activation des tests d'interface, contre un gain de **40 % du poids des images**.
- **Options réalistes** :
  - **`3.1` (Recommandée) — Ne construire et charger l'image navigateur qu'à la demande**
    - *Ce qui se passe* : tant qu'aucun projet n'active les tests d'interface dans son contrat, l'image navigateur n'est ni construite ni chargée dans le cluster ; elle reste activable en une option explicite (`--with-ui`) ou automatiquement dès qu'un projet active les tests d'interface (par exemple pour exécuter MCA-410).
    - *Pour les développeurs* : préparation des images, installation et vérifications nettement plus rapides ; 2,3 Go économisés par plateforme.
    - *Pour l'administrateur* : activer les tests d'interface sur un premier projet nécessitera d'exécuter une commande de préparation de l'image navigateur avant la PR GitOps (au lieu d'une PR seule).
    - *Pour les applications qui passent dans la chaîne* : aucun effet tant que les tests d'interface ne sont pas activés ; fonctionnement identique dès qu'ils le sont.
    - *Coût et réversibilité* : effort très faible ; réversibilité immédiate.
  - **`3.2` — Continuer à construire et charger l'image navigateur dès l'installation par défaut**
    - *Ce qui se passe* : statu quo conforme à R4 et à la décision 14.2 de MCA-408.
    - *Pour les développeurs* : on conserve 2,3 Go d'images construites, hachées et injectées même quand on ne touche pas aux tests d'interface.
    - *Pour l'administrateur* : activer les tests d'interface reste une simple PR GitOps sans préparation préalable.
    - *Pour les applications qui passent dans la chaîne* : comportement inchangé.
    - *Coût et réversibilité* : effort nul ; réversibilité immédiate.
- **Si l'utilisateur ne décide pas** : conservation des règles R4 et 14.2 (`3.2`), avec les 2,3 Go maintenus en permanence.
- **Recommandation** : **`3.1`**, qui retire à elle seule 40 % du cache d'images tout en gardant intact le code des tests d'interface et leur qualification future (MCA-410).
- **Tâches bloquées / qui peuvent avancer** : conditionne l'allègement du cache d'images (C1) et la mise à jour de R4 ; n'empêche aucun des autres lots.

---

### Question 4 — Faut-il ajouter une remise à zéro rapide de développement (~15 à 30 s) à côté de la remise à zéro complète de recette ?

- **Situation actuelle** : la seule commande de remise à zéro supprime et recrée tous les dépôts de la plateforme (y compris l'infrastructure GitOps), réinitialise la démo et relance toute la vérification complète (~3 à 5 minutes).
  *Détails techniques pour l'agent* : `mca-platform platform stop-and-reset` (règle R15 de `docs/manuals/administrator/business-rules.md`) : recrée `demo-app`, `infra-gitops`, `apps-gitops`, `platform-values`, exécute `day0 --verify` complet (70,7 s) et `TrimClusterNodes`.
- **Pourquoi c'est à l'utilisateur de décider** : crée un second mode de remise à zéro réservé au développement, à côté de la garantie R15 (« historiques vierges + vérification complète ») qui reste obligatoire pour les recettes officielles.
- **Options réalistes** :
  - **`4.1` (Recommandée) — Ajouter un mode rapide de développement (`reset --fast`) en gardant intact `stop-and-reset` pour les recettes**
    - *Ce qui se passe* : en développement, une commande rapide remet à neuf uniquement l'application de démonstration (PR, branches, préproduction, mémoire du contrôleur) en ~15 à 30 s sans toucher au dépôt d'infrastructure ni relancer les sondes d'infrastructure invariantes ; la commande complète `stop-and-reset` reste inchangée et obligatoire avant toute campagne de recette.
    - *Pour les développeurs* : enchaîner plusieurs scénarios de test devient 6 à 10 fois plus rapide.
    - *Pour l'administrateur* : aucun impact sur le produit ni sur la recette officielle ; une commande de développement en plus à connaître.
    - *Pour les applications qui passent dans la chaîne* : aucun impact en production.
    - *Coût et réversibilité* : effort moyen ; réversibilité totale.
  - **`4.2` — Ne conserver qu'une seule remise à zéro complète**
    - *Ce qui se passe* : pas de mode rapide séparé ; on profite uniquement de l'accélération naturelle de la remise à zéro complète grâce aux autres chantiers (~1 à 2 min au lieu de 3 à 5 min).
    - *Pour les développeurs* : un seul geste sans risque de confusion, mais attente plus longue entre deux essais.
    - *Pour l'administrateur* : surface de commandes plus simple.
    - *Pour les applications qui passent dans la chaîne* : aucun impact.
    - *Coût et réversibilité* : effort nul ; réversibilité immédiate.
- **Si l'utilisateur ne décide pas** : maintien d'une seule commande complète (`4.2`), sans mode rapide de développement.
- **Recommandation** : **`4.1`**, clairement libellée comme outil de développement (dans l'esprit de R12), afin de garder un vrai rythme d'itération sans affaiblir R15.
- **Tâches bloquées / qui peuvent avancer** : ne bloque aucun autre lot.

---

### Question 5 — Comment découper la suite en tickets une fois vos choix validés ?

- **Situation actuelle** : MCA-411 porte l'étude d'allègement et d'accélération (4 cases sur 5 déjà réalisées ; seule la validation des choix et critères reste ouverte). Aucune implémentation n'est engagée.
  *Détails techniques pour l'agent* : règle n° 5 d'`AGENTS.md` (« aucune nouvelle issue sans autorisation ») ; règle n° 6 (« 1 ticket = 1 branche »).
- **Pourquoi c'est à l'utilisateur de décider** : la création de tout nouveau ticket nécessite votre autorisation explicite, et ce choix détermine si l'on livre par petits lots vérifiés et fusionnés rapidement ou dans un chantier unique.
- **Options réalistes** :
  - **`5.1` (Recommandée) — Clôturer MCA-411 une fois les décisions consignées, puis créer 3 tickets d'implémentation ciblés**
    - *Ce qui se passe* : MCA-411 se termine proprement comme ticket d'étude avec ses décisions et critères de mesure ; on crée ensuite 3 tickets ciblés (dans l'ordre de retour sur investissement immédiat) :
      1. **Vitesse des tests locaux et du cycle court de développement** (tests `ops` ×5, cycle court unifié 1 commande tous rôles Go, suppression des hachages redondants, `day0 --verify` parallélisé + `--quick`, `mca-build` allégé) — accélère immédiatement tous les chantiers suivants ;
      2. **Allègement de la plateforme et sort de SonarQube** (mise en œuvre des choix 1, 2 et 3 + ménage des vestiges C2–C5) ;
      3. **Accélération et ergonomie de la boucle PR** (`test-pr --watch`, allègement des étapes/délais en test, et `reset --fast` selon le choix 4).
    - *Pour les développeurs* : on profite du gain ×5 sur les tests et du cycle court de 30 s dès le premier lot, pour exécuter beaucoup plus vite les lots 2 et 3 ; chaque lot reste petit, testable et fusionnable indépendamment.
    - *Pour l'administrateur* : historique propre, suivi clair de chaque gain par rapport à la référence mesurée.
    - *Pour les applications qui passent dans la chaîne* : risque de régression réduit grâce aux livraisons incrémentales.
    - *Coût et réversibilité* : effort d'organisation très faible ; réversibilité totale.
  - **`5.2` — Garder toute l'implémentation dans MCA-411**
    - *Ce qui se passe* : aucun nouveau ticket n'est créé ; on rédige un `plan.md` et un `supervision.md` uniques dans MCA-411 et on implémente tous les lots retenus sur une seule branche `mca-411-...`.
    - *Pour les développeurs* : un seul ticket à suivre, mais une branche très large qui accumule de nombreux changements hétérogènes avant fusion.
    - *Pour l'administrateur* : moins de tickets, mais plus difficile à relire ou à livrer par étapes.
    - *Pour les applications qui passent dans la chaîne* : fusion plus tardive de l'ensemble.
    - *Coût et réversibilité* : effort nul ; réversibilité moyenne une fois la branche engagée.
- **Si l'utilisateur ne décide pas** : aucune nouvelle issue n'est créée ; MCA-411 reste ouvert sur sa 5e case en attente de vos réponses.
- **Recommandation** : **`5.1`**, en commençant par le lot 1 (tests locaux ×5 + cycle court 30 s) afin que les lots 2 et 3 bénéficient déjà de ces gains pendant leur développement.
- **Tâches bloquées / qui peuvent avancer** : bloque l'ouverture de la phase de planification (`plan.md` + `supervision.md`) sur les lots retenus.
