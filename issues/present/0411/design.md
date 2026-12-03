# MCA-411 — Conception : pistes d'allègement, comparatif SonarQube et arbitrages

Ce document compare les pistes d'allègement et d'accélération issues des mesures de `research.md`, sans engager aucune implémentation avant accord explicite (règles n° 1 et n° 3 d'`AGENTS.md`).

---

## 1. Capacités à préserver pour la démonstration MCO/MCS (socle non négociable)

En cohérence avec `docs/vision.md` et la règle n° 4 (MCA est une preuve de concept destinée à démontrer le concept MCO/MCS, puis à être exploitée via `infra-gitops`), toute simplification doit préserver :

1. **Détection et proposition automatique des mises à jour** : Renovate + base OSV locale (`mca-osv-refresh`).
2. **Pipeline central imposé et signé par le contrôleur** : impossible pour une PR applicative de contourner les garde-fous (`mca-ci-step`, protection de branche `main` avec statut `mca/validated`).
3. **Porte sécurité dépendances (OSV)** : blocage des CVE connues, priorité `security-first`, exception administrateur (`allowed_vulnerabilities`) et traçabilité de la dette.
4. **Tests applicatifs + réparation automatique par IA locale (OpenHands + oMLX)** : diagnostic déterministe, périmètre modifiable borné, rejeu local dans le worker, escalade au plafond de tentatives.
5. **Contrôle statique de code sur PR** (en attente de l'étude de marché demandée par l'utilisateur) : capacité à démontrer qu'un bug ou une faille de code est bloqué sur PR et réparable par l'IA, idéalement en module activable/désactivable sans coût en performance au repos.
6. **Immuabilité et GitOps complet** : image construite par Kaniko (digest immuable), préproduction Argo CD vérifiée, fusion fast-forward par `mca-controller`, promotion du **même digest** en production, et retour arrière automatique si la prod ne démarre pas.
7. **Exploitation GitOps** : dépôt `infra-gitops` contrôlé, isolation réseau des workers (`NetworkPolicy`) et contrôle préflight (`--verify`).

---

## 2. Premier aperçu du cas n° 1 : SonarQube face aux alternatives plus légères

> Ce comparatif initial sert de base de départ ; suite à la demande de l'utilisateur du 2026-12-03, une **étude de marché approfondie** (publiée dans `docs/`) précédera tout choix d'outil ou d'architecture modulaire, après cadrage commun de son périmètre (questions 6 à 8 ci-dessous).

### 2.1 Les 4 orientations initialement identifiées

- **Option S1 — Maintenir SonarQube tel quel** : statu quo (serveur SonarQube + PostgreSQL + `sonar-scanner` + porte `MCA` à 2 règles + UI couverture).
- **Option S2 — Rendre SonarQube optionnel (non déployé par défaut)** : ne déployer `sonarqube-app` / `sonarqube-resources` que lorsqu'il est activé (par exemple depuis la console), sans coût en RAM ni en temps de démarrage quand il est désactivé.
- **Option S3 — Remplacer SonarQube par une analyse statique CLI légère en étape CI** : exécuter un analyseur embarqué directement dans une étape Woodpecker (sans serveur ni base de données), rejouable localement par le worker IA, produisant un rapport JSON normalisé lu par `mca-ci-step quality-gate` → `mca-controller` (candidats à comparer dans l'étude de marché : Semgrep CE, Oxlint/ESLint/Biome, Trivy/Checkov, etc.).
- **Option S4 — Retirer complètement la porte d'analyse statique du PoC** : conserver OSV + tests unitaires/non-régression + préproduction + promotion/rollback.

### 2.2 Tableau comparatif préliminaire

| Critère | S1 : Garder SonarQube | S2 : SonarQube activable à la demande | S3 : Analyse statique CLI légère (ex. Semgrep CE ou autre selon étude) | S4 : Retirer la porte statique |
|---|---|---|---|---|
| **Contrôles utiles sur PR** | Bugs + vulnérabilités bloquants ; smells/hotspots informatifs | Identiques quand activé ; inactif sinon | **Bugs + vulnérabilités bloquants** ; avertissements informatifs | Aucun contrôle statique de code (OSV + tests uniquement) |
| **Restitution des résultats** | Commentaire PR + tableau de bord Web SonarQube + couverture `main` | Tableau de bord disponible uniquement quand activé | **Commentaire PR enrichi** (défauts + couverture selon étude), artefacts de preuve et issue `dette de sécurité` | Commentaire PR simplifié |
| **Effet sur la réparation par IA** | **Aveugle** : le worker IA ne peut pas lancer SonarQube en local (`common.go:424`), doit attendre un cycle CI complet | Identique quand activé | **Rejouable localement dans le worker IA** avant de soumettre le diff | Perte du scénario « réparation IA d'une faille statique » |
| **RAM cluster au repos** | Garde **2 897 MiB (81,3 %)** | **0 MiB** tant que désactivé | **0 MiB permanent** (0 pod permanent, 0 BDD) | **0 MiB permanent** |
| **Démarrage / arrêt / reset** | Garde **81 s** de démarrage pod `[Mesuré]` | **0 s** tant que désactivé | Suppression permanente du délai SonarQube | Suppression permanente |
| **Complexité code (736 refs / 79 fichiers)** | Tout conservé | Conserve les 79 fichiers + conditionnement | Nettoyage important du socle | Suppression maximale |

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
| **B1** | **Corriger le cycle court et créer une commande unique de boucle dev** (tous rôles Go : `controller`, `ci-tools`, `repair-node`, `renovate`) : compile `linux/arm64` seul, construit 1 image, la charge dans `kiac`, met à jour la référence et redémarre le pod sans détruire/recréer `infra-gitops` | Remplace 5–6 commandes manuelles et corrige le défaut actuel du tag `src-<hash>` ; débloque le cycle court pour tous les composants Go | Moyen | Laisse l'alignement `infra-gitops` propre (mise à jour par simple commit Git si besoin) | Totale (outil de dev) |
| **B2** | **Supprimer les redondances de `offline-images --only` et `day0 --reload-controller`** : ne plus hacher 3 fois tout `.local/offline-images/` (17,4 Go lus pour une image de 20 Mo), ne plus arrêter le builder Apple `container` ni lancer `RunTrimNodes` à chaque reload | Élimine des temps morts inutiles et le démarrage à froid du builder à chaque itération | Faible | Aucun sur la couverture ; préserve l'intégrité du cache | Totale |
| **B3** | **Alléger `mca-build` par défaut sur Mac** : compiler les cibles du poste (`darwin/arm64` + `linux/arm64`, en gardant `linux/amd64` derrière `-all-targets`) et paralléliser les compilations indépendantes | Moins de binaires compilés au quotidien et reconstructions plus rapides | Faible | Aucun (`linux/amd64` reste compilable à la demande) | Totale |
| **B4** | **Accélérer `day0 --verify`** (`70,67 s` `[Mesuré]`) : (1) **paralléliser** les 3 sondes K8s indépendantes (`verify-registre`, `verify-isolation`, `verify-ia`) ; (2) ajouter une option rapide `--quick` pour les itérations métier ; (3) dans `storeMatchesArchive`, comparer le digest sans exporter ~2,1 Go vers `/tmp` à chaque exécution | Réduction nette de la durée du `--verify` complet et vérifications d'itération beaucoup plus rapides | Faible à moyen | Le mode complet conserve 100 % des contrôles | Totale |

### Axe C — Empreinte plateforme inutile ou allégeable

| # | Piste | Effet attendu | Effort | Effet sur les tests | Réversibilité |
|---|---|---|---|---|---|
| **C1** | **Alléger l'image navigateur `local/mca-worker-ui`** (aujourd'hui 1,4 Go + base 915 Mo = 2,315 Go, 0 RAM au repos) : partir d'une base légère avec **un seul Chromium** aligné (au lieu de l'image Microsoft contenant Chromium + Firefox + WebKit **plus** un 2e Chromium réinstallé pour `@playwright/mcp`), ou rendre son chargement optionnel (à trancher en question 3) | Réduction importante de la taille de l'image, du temps de build et du chargement dans les VM, sans perte fonctionnelle | Faible à moyen | Aucun retrait de capacité UI | Totale |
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
| **D4** | **Accélérer directement l'unique remise à zéro (`mca-platform reset reset` / `stop-and-reset`)** plutôt que créer un second mode : mesurer jalon par jalon, paralléliser les appels indépendants (purges, vérifications `recetteVerifierVierge`, levée de pannes), éviter `RunTrimNodes` (`kubectl debug` ×2) à chaque passage et alléger le réenregistrement `demo-app` | Remise à zéro nettement plus rapide sans multiplier les commandes ni affaiblir les garanties d'historiques vierges (R15) | Moyen | Conserve un seul geste fiable et conforme à R15 | Totale |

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

## 5. DossierÉtat des (présentationarbitrages fonctionnelleet etcadrage de questions numérotées)étude de marché

###### 5.1 Décisions déjà prises et 5.1 Présentationcours(suivi2026-12-03)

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
- **Pas d'objectifs chiffrés arbitraires** : acté — on compare factuellement avant/après sur les indicateurs de la section 4.
- **Question 5 — Découpage en tickets** : **tranchée (`5.2`)** — tout reste dans MCA-411, aucune nouvelle issue créée.
- **Questions 1 et 2 — Sort de SonarQube et restitution de la couverture** : **suspendues en attente d'une étude de marché publiée dans `docs/`**, avec intérêt exprimé pour un **module activable/désactivable via la console** sans impact sur les performances quand il est inactif (uniquement un peu d'espace disque). Le périmètre de cette étude fait l'objet des **questions 6, 7 et 8** ci-dessous.
- **Questions 3 et 4** : mises à jour ci-dessous suite aux constats précis dans le code (`Dockerfile` navigateur et fonctionnement réel de la remise à zéro).

---

### Question 3 (mise à jour) — Que faire de l'image navigateur des tests d'interface (2,3 Go) ?

- **Situation actuelle** : au repos, l'image navigateur consomme **0 Mo de RAM** (c'est uniquement un Job éphémère qui tourne quand un projet active les tests d'interface). Aujourd'hui, elle pèse **2,3 Go sur le disque** (1,4 Go pour `local/mca-worker-ui` + 915 Mo pour sa base), et elle ralentit aujourd'hui `day0 --verify` uniquement parce qu'une vérification actuelle exporte inutilement 1,4 Go vers `/tmp` à chaque contrôle (défaut corrigé par B4).
  *Détails techniques pour l'agent* : `code/cmd/mca-worker-ui/Dockerfile` part de `mcr.microsoft.com/playwright:v1.64.0-noble` (915 Mo, qui embarque Chromium + Firefox + WebKit + Ubuntu Noble) **et** réinstalle en plus un **second Chromium** (`PLAYWRIGHT_SKIP_BROWSER_GC=1 ... install chromium`) pour `@playwright/mcp` ; `verify_images.go:145` exporte l'image vers `/tmp` à chaque `day0 --verify`. Règle R4 (`docs/manuals/administrator/business-rules.md`) et décision 14.2 de MCA-408 (MCA-410) gardent l'image livrée par défaut.
- **Pourquoi c'est à l'utilisateur de décider** : arbitrer entre alléger l'image tout en la gardant prête par défaut (conformément à R4), ne la charger qu'à la demande (changement de R4), ou ne pas y toucher.
- **Options réalistes** :
  - **`3.3` (Recommandée) — Garder l'image navigateur préparée par défaut (R4 intacte), mais la reconstruire beaucoup plus légère** (base légère + **un seul Chromium** partagé, sans Firefox, sans WebKit ni doublon)
    - *Ce qui se passe* : on supprime Firefox, WebKit et le second Chromium en double ; l'image reste construite et chargée par défaut, prête dès qu'une PR GitOps active les tests d'interface.
    - *Pour les développeurs* : image nettement plus légère et rapide à construire/injecter ; zéro impact RAM au repos ; zéro manipulation en plus pour lancer MCA-410.
    - *Pour l'administrateur* : règle R4 préservée à l'identique (activation par simple PR GitOps).
    - *Pour les applications qui passent dans la chaîne* : fonctionnement identique des tests Playwright + inspection IA (Chromium seul est utilisé).
    - *Coût et réversibilité* : effort faible à moyen (adapter le `Dockerfile` et vérifier `mca-browser-check.js`) ; réversibilité totale.
  - **`3.1` — Ne construire et charger l'image navigateur qu'à la demande** (option explicite ou dès qu'un projet active les tests d'interface)
    - *Ce qui se passe* : retrait complet par défaut du cache et du cluster ; demande un chargement préalable avant la première PR GitOps activant les tests d'interface (revient sur R4 et 14.2 de MCA-408).
    - *Pour les développeurs* : zéro coût disque tant qu'on ne teste pas l'interface, mais une étape en plus le jour où on active les tests UI.
    - *Pour l'administrateur* : modifie R4.
    - *Pour les applications* : identique une fois chargée.
    - *Coût et réversibilité* : effort très faible ; réversibilité immédiate.
  - **`3.2` — Ne pas toucher à l'image navigateur** (garder les 2,3 Go tels quels, en corrigeant uniquement l'export inutile dans `day0 --verify` via B4)
    - *Ce qui se passe* : statu quo sur le disque, plus d'impact sur `day0 --verify`.
    - *Pour les développeurs / administrateur / applications* : aucun changement, mais on garde ~2,3 Go dont 2 navigateurs inutilisés (Firefox/WebKit) et un Chromium en double.
    - *Coût et réversibilité* : effort nul ; réversibilité immédiate.
- **Si l'utilisateur ne décide pas** : statu quo (`3.2`).
- **Recommandation** : **`3.3`**, qui répond à votre remarque (un navigateur plus léger sans remettre en cause R4).
- **Tâches bloquées / qui peuvent avancer** : indépendante de l'étude de marché et des autres lots.

---

### Question 4 (mise à jour) — Remise à zéro : optimiser l'unique remise à zéro plutôt que créer un second mode ?

- **Situation actuelle** : pourquoi la remise à zéro actuelle (`mca-platform reset reset` et `platform stop-and-reset`) est lente ? Parce qu'elle exécute toutes ses étapes **une par une en série** : suppression/recréation de `demo-app` suivie d'un appel complet `day0 --add-project demo-app`, destruction/recréation séquentielle des dépôts d'infra/GitOps dès qu'ils ont de l'historique, purge SonarQube, vérifications séquentielles de propreté, suppression des preuves/comptes en série, appels `kubectl` séquentiels pour les pannes, puis sur `reset reset` un `fstrim` par pods `kubectl debug` sur les 2 nœuds (et sur `stop-and-reset`, en plus, l'arrêt propre séquentiel de tous les services et des 2 VM).
  *Détails techniques pour l'agent* : `runInternalStopResetBody` dans `code/internal/platform/ops/internal_reset.go:692-819`, `demoAppANeuf` / `reregisterDemoApp` / `depotsANeufSiHistorique` / `recetteVerifierVierge` dans `internal_reset_steps.go`. Contrairement à une estimation initiale corrigée dans `research.md`, `reset reset` ne relance pas `day0 --verify` complet.
- **Pourquoi c'est à l'utilisateur de décider** : confirmer l'orientation « un seul mode de remise à zéro, mais optimisé » plutôt que deux modes (`reset --fast` + complet).
- **Options réalistes** :
  - **`4.2` (Nouvelle recommandation) — Garder une seule remise à zéro et l'accélérer directement** (chronométrer chaque jalon, paralléliser les purges/vérifications/appels indépendants, sortir le `fstrim` des remises à zéro courantes, alléger le réenregistrement `demo-app`)
    - *Ce qui se passe* : un seul geste pour le développement comme pour la recette, nettement plus rapide, qui conserve toutes les garanties d'historiques vierges (R15).
    - *Pour les développeurs* : aucune confusion entre deux modes ; remise à zéro nettement plus fluide.
    - *Pour l'administrateur* : surface de commandes inchangée et R15 intacte.
    - *Pour les applications qui passent dans la chaîne* : aucun impact en production.
    - *Coût et réversibilité* : effort moyen ; réversibilité totale.
  - **`4.1` — Ajouter tout de même un second mode `reset --fast` réservé au développement** (qui saute la réinitialisation des dépôts GitOps et certaines vérifications)
    - *Ce qui se passe* : deux commandes distinctes avec des garanties différentes.
    - *Pour les développeurs* : légèrement plus rapide encore quand seul `demo-app` a bougé, mais risque d'oubli ou de confusion avant une vraie recette.
    - *Pour l'administrateur* : une commande supplémentaire à maintenir et documenter.
    - *Pour les applications* : aucun impact.
    - *Coût et réversibilité* : effort moyen ; réversibilité totale.
- **Si l'utilisateur ne décide pas** : aucune modification de la remise à zéro.
- **Recommandation** : **`4.2`** — un seul mode propre et optimisé vaut mieux que deux modes concurrents.
- **Tâches bloquées / qui peuvent avancer** : indépendante de l'étude de marché.

---

### Cadrage de l'étude de marché (publiée dans `docs/`) — Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?**
   Avant de remplacer SonarQube ou de concevoir des modules activables depuis la console, rédiger et publier dans `docs/` une **étude de marché objective** comparant les solutions disponibles pour contrôler la qualité et la sécurité du code dans MCA (et afficher la couverture de tests), ainsi que la façon dont ces briques peuvent s'activer ou se désactiver à la demande.

2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - **Problème E — Choisir un outil à l'intuition sans comparaison rigoureuse** : citer « Semgrep CE » comme piste ne suffit pas ; il faut comparer plusieurs candidats réels sur des critères clairs (licences, fonctionnement hors ligne / local, bruit/faux positifs, rejouabilité par l'IA, couverture de tests, empreinte RAM/disque, maturité).
   - **Problème F — Besoin d'un périmètre clair avant d'enquêter** : une étude trop étroite peut manquer un outil clé (par exemple sur les Dockerfile/Kubernetes ou sur la couverture) ; une étude trop large risque de se disperser sur des produits cloud payants ou inadaptés à un Mac local.

3. **Quel problème veut-on résoudre ?**
   Se mettre d'accord ensemble sur le **périmètre exact** de l'étude de marché (types de contrôles, langages/contraintes, volet modularité console) afin de produire un document de référence utile, complet et directement exploitable pour trancher ensuite les questions 1 et 2.

4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   Trois décisions simples pour cadrer l'étude : quels contrôles évaluer (**question 6**), quels langages et familles d'outils inclure (**question 7**), et faut-il intégrer dans cette même étude le volet « modules activables/désactivables via la console » (**question 8**).

---

### Question 6 — Quels contrôles doit couvrir l'étude de marché ?

- **Situation actuelle** : SonarQube couvre aujourd'hui la détection statique de bugs/vulnérabilités sur PR (bloquante) et l'affichage de la couverture des tests (non bloquant). Les vulnérabilités de dépendances sont déjà couvertes à part par OSV.
  *Détails techniques pour l'agent* : `quality-gate.yaml` (`bugs > 0`, `vulnerabilities > 0`), `lcov.info` (MCA-151 / MCA-156), OSV déjà en place via `osv-scanner` et `mca-osv-refresh`.
- **Pourquoi c'est à l'utilisateur de décider** : définit le cahier des charges fonctionnel sur lequel tous les outils du marché seront évalués à armes égales.
- **Options réalistes** :
  - **`6.1` (Recommandée) — Analyse statique du code (bugs, failles de sécurité SAST, maintenabilité) + restitution de la couverture des tests**
    - *Pour les développeurs* : compare exactement ce que SonarQube apporte aujourd'hui (y compris comment afficher la couverture sans serveur lourd).
    - *Pour l'administrateur* : périmètre ciblé et directement comparable à l'existant.
    - *Pour les applications* : garantit qu'on ne perd aucune capacité existante.
    - *Coût et réversibilité* : étude ciblée, rapide à mener ; extensible ensuite.
  - **`6.2` — Périmètre élargi : `6.1` + détection de secrets et contrôle des fichiers d'infrastructure (Dockerfile, manifestes Kubernetes/Helm)**
    - *Pour les développeurs* : permet de voir si un outil léger peut aussi détecter en amont un secret oublié ou une mauvaise pratique Dockerfile/K8s.
    - *Pour l'administrateur* : vision sécurité plus complète sur la chaîne conteneurs, au prix d'une étude un peu plus large.
    - *Pour les applications* : ouvre des contrôles utiles supplémentaires sur les dépôts applicatifs.
    - *Coût et réversibilité* : étude légèrement plus longue ; très bonne visibilité globale.
  - **`6.3` — Analyse statique du code uniquement (bugs et failles SAST), sans la couverture de tests**
    - *Pour les développeurs* : la question de la couverture reste traitée à part.
    - *Pour l'administrateur* : étude plus courte mais incomplète pour trancher la question 2.
    - *Pour les applications* : couverture hors champ de la comparaison.
    - *Coût et réversibilité* : étude minimale ; nécessitera un second échange sur la couverture.
- **Si l'utilisateur ne décide pas** : l'étude de marché ne peut pas démarrer.
- **Recommandation** : **`6.1`** (ou **`6.2`** si vous voulez profiter de l'étude pour regarder aussi la détection de secrets et le scan Dockerfile/K8s).
- **Tâches bloquées / qui peuvent avancer** : bloque la rédaction de l'étude de marché dans `docs/` et donc les questions 1 et 2.

---

### Question 7 — Quels langages et familles d'outils inclure dans l'étude de marché ?

- **Situation actuelle** : aujourd'hui `demo-app` est en Node.js (JavaScript), la plateforme MCA elle-même est en Go, et la feuille de route prévoit l'ouverture à d'autres langages (MCA-160). Tout doit pouvoir tourner localement sur Mac Apple Silicon (souveraineté, pas d'abonnement cloud obligatoire).
  *Détails techniques pour l'agent* : `docs/vision.md` (Mac Apple Silicon tout en local, souveraineté, multi-langages MCA-160) ; `mca-worker-repair` sur `linux/arm64`.
- **Pourquoi c'est à l'utilisateur de décider** : détermine quels candidats entrent dans le comparatif (outils CLI multi-langages, linters natifs par langage, et/ou autres serveurs auto-hébergés avec interface web).
- **Options réalistes** :
  - **`7.1` (Recommandée) — Outils open source 100 % locaux, gratuits et compatibles `linux/arm64`, comparant : (a) outils CLI multi-langages (JS/TS, Go, Python, Java, Dockerfile), (b) linters/analyseurs natifs par écosystème, et (c) SonarQube CE en référence — avec critère explicite « rejouable localement par le worker IA »**
    - *Pour les développeurs* : comparaison complète entre approche « un seul outil pour tous les langages » et approche « outil natif ultra-rapide par langage », en vérifiant que l'IA peut rejouer l'analyse avant de pousser son correctif.
    - *Pour l'administrateur* : tous les candidats respectent la philosophie locale, gratuite et ARM64 de MCA.
    - *Pour les applications* : prépare l'arrivée d'autres langages (MCA-160) sans enfermer MCA sur Node.js seul.
    - *Coût et réversibilité* : étude structurée et directement alignée sur MCA ; réversibilité totale.
  - **`7.2` — Se limiter aux outils spécialisés Node.js / JavaScript** (et Go éventuellement)
    - *Pour les développeurs* : étude très courte centrée sur la légèreté maximale pour `demo-app`.
    - *Pour l'administrateur* : il faudra refaire une étude le jour où un projet Python ou Java arrivera.
    - *Pour les applications* : optimisé pour Node.js, non générique.
    - *Coût et réversibilité* : étude plus courte ; risque de devoir réétudier plus tard.
  - **`7.3` — Inclure en plus d'autres plateformes web auto-hébergées avec interface graphique** (en plus des CLI et de SonarQube CE)
    - *Pour les développeurs* : vérifie s'il existe une interface web qualité plus légère que SonarQube.
    - *Pour l'administrateur* : étude plus large, incluant des serveurs permanents alternatifs à évaluer en RAM/démarrage.
    - *Pour les applications* : potentiellement une UI dédiée conservée si un candidat léger existe.
    - *Coût et réversibilité* : étude un peu plus longue ; réversibilité totale.
- **Si l'utilisateur ne décide pas** : l'étude de marché ne démarre pas.
- **Recommandation** : **`7.1`** (ou **`7.3`** si vous tenez à vérifier s'il existe une interface web auto-hébergée nettement plus légère que SonarQube).
- **Tâches bloquées / qui peuvent avancer** : bloque la rédaction de l'étude de marché.

---

### Question 8 — Faut-il intégrer dans cette même étude le volet « modules activables / désactivables via la console » ?

- **Situation actuelle** : aujourd'hui, un composant déployé (comme SonarQube) reste actif en permanence sur le cluster même si aucun projet ne l'utilise ; seule une partie du pipeline peut être désactivée projet par projet dans `config/projects.yaml`.
  *Détails techniques pour l'agent* : `quality.sonar.enabled` retire les étapes Woodpecker, mais les applications Argo CD `sonarqube-app` / `sonarqube-resources` restent actives en RAM et au démarrage ; la console TUI (`mca-console`) pilote déjà les états plateforme (`Pause`, `Production`, `Arrêtée`).
- **Pourquoi c'est à l'utilisateur de décider** : c'est une idée d'architecture nouvelle (modularité pilotée par la console, coût zéro en RAM/démarrage quand désactivé, uniquement un peu de place disque) qui peut soit orienter directement l'étude de marché, soit être étudiée séparément ensuite.
- **Options réalistes** :
  - **`8.1` (Recommandée) — Oui, ajouter dans l'étude un volet dédié « modularité activable/désactivable depuis la console »**
    - *Ce qui se passe* : pour chaque outil évalué (y compris SonarQube, les outils CLI et d'éventuels autres modules comme les tests UI), l'étude analyse comment le rendre **activable/désactivable à la demande depuis la console** avec **zéro impact sur la RAM et le temps de démarrage** lorsqu'il est éteint (uniquement de l'espace disque), tout en respectant le principe GitOps.
    - *Pour les développeurs* : permet d'allumer un module lourd uniquement quand on veut le démontrer ou le tester, sans ralentir le travail quotidien.
    - *Pour l'administrateur* : plateforme à la carte pilotée simplement depuis la console.
    - *Pour les applications* : la chaîne s'adapte proprement aux modules actifs, sans faux blocages.
    - *Coût et réversibilité* : ajoute une section structurante à l'étude ; grande valeur pour la décision finale.
  - **`8.2` — Non, traiter d'abord uniquement le comparatif des outils d'analyse**, et étudier l'activation par la console dans un second temps
    - *Ce qui se passe* : étude plus courte centrée sur les outils ; le mécanisme d'activation console sera conçu après choix de l'outil.
    - *Pour les développeurs / administrateur / applications* : deux étapes séparées au lieu d'une vision d'ensemble dès le départ.
    - *Coût et réversibilité* : étude plus rapide ; risque de devoir revoir le choix d'outil selon son intégration modulaire.
- **Si l'utilisateur ne décide pas** : l'étude de marché ne démarre pas.
- **Recommandation** : **`8.1`**, qui intègre directement votre idée de modules activables depuis la console dans les critères d'évaluation.
- **Tâches bloquées / qui peuvent avancer** : bloque la rédaction de l'étude de marché.
