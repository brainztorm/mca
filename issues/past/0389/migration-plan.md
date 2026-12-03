# Plan de construction de la version Go en parallèle et parcours Linux autonome — MCA-389

> **RÈGLE IMPÉRATIVE DE PÉRIMÈTRE (décision utilisateur, 2026-11-22) :**
> La version Python/Bash actuelle **ne bouge absolument pas**. Aucun fichier existant (`code/*.py`, `code/mca/`, `bin/*.sh`, `config/`, `code/gitops/`) n’est modifié, déplacé ni archivé dans `legacy/` pendant MCA-389. Ce plan construit uniquement la **version Go en parallèle** (`code/go.mod`, `code/cmd/`, `code/internal/`, binaires `.local/bin/mca-go/`, images `local/mca-*-go:src-<hash>`) et la valide par comparaison boîte noire contre la référence Python/Bash intacte.

> **PARTIE « TESTS » HORS PÉRIMÈTRE (règle absolue, décision 24) :** ce qui ne sert qu’à la partie « Tests » de la console ne se convertit pas en Go. Liste : `tests-perimeter.md`. MCA-404 la reprend.

## 1. Vue d’ensemble des 10 lots (0 à 9) et prérequis

- **Prérequis absolu avant le lot 0 :** les lots B0 et T1 à T8 reçus (`plan.md` §3 bis) : la suite de tests de contrat de référence `code/tests/contract/` (branche `mca-389-tube-migration`) est verte **3 fois de suite** contre la référence Python/Bash intacte avec ≥ 90 % de couverture de branches, registre des contrats partiels vide et chaque commande du périmètre (`commands.md`) couverte (`test-writing-guide.md` §5).
- **Deux versions interchangeables (décision 18) :** chaque lot livre des commandes qui pilotent le contrôleur en service quelle que soit son image, et lit et écrit les noms et formats de la référence (`architecture.md`, « Deux versions interchangeables sur une même plateforme »).
- **Contrôle de dérive avant chaque lot (`risks.md` `R-11`) :** vérifier `git diff` sur `main` depuis la dernière révision rapprochée et rattacher toute nouvelle commande de `docs/manuals/commands/all-commands.md` ou `code/mca/console/commandes.toml` à un contrat `C-xxx`, ou la noter hors périmètre si elle ne sert qu’à la partie « Tests ».
- **Cibles de compilation croisée (`CGO_ENABLED=0`, décisions 2.1 et 12) :**
  - `darwin/arm64` (outils du poste Mac) ;
  - `linux/arm64` (conteneurs sur le cluster kiac Mac) ;
  - `linux/amd64` (hôte et conteneurs d’un serveur Linux `x86_64` sous Ubuntu 26.04.1 LTS, la cible visée ; aucune preuve sur `miniserver`, décision 26).

---

## 2. Ordre de construction en lots vérifiables

Chaque lot se reçoit sur tout le banc, figé, contrat par contrat (décision 16.1 ; `supervision.md`, contrôles communs 2 et 3). Les lignes « Tests de comparaison » nomment les modules de `code/tests/contract/` qui portent les contrats du lot. La correspondance exacte entre contrats et cas est le rapport par contrat du banc.

### Lot 0 — Socle Go, cache hors ligne et chaîne de compilation croisée
- **Contrats :** `C-142` (socle Go + `GOMODCACHE` hors ligne).
- **Livrables Go :** `code/go.mod`, `code/go.sum`, script/cible de build Go pur (`CGO_ENABLED=0`) produisant `.local/bin/mca-go/<os>-<arch>/*` et peuplant `.local/go-cache/` (`GOMODCACHE`) + vérification `GOPROXY=off`.
- **Tests de comparaison / validation :** compilation réussie sans réseau (`GOPROXY=off`) pour `darwin/arm64`, `linux/arm64` et `linux/amd64` ; contrôle `file` sur les 3 exécutables ; puis réception sur tout le banc. Modules : `test_c142_c144_offline_linux_bench.py`, `test_c137_c138_c143_c144_check_linux_bench.py`.
- **Pièges :** vérifier que **toutes** les dépendances de `semantics.md` §7 compilent réellement avec `CGO_ENABLED=0` sur les 3 cibles (en particulier `modernc.org/sqlite`, `k8s.io/client-go`, `bubbletea` v2, `creack/pty`).

### Lot 1 — Cœur pur, magasin d’état et lecteurs YAML
- **Contrats :** `C-001` à `C-011`, `C-058`.
- **Livrables Go :** `code/internal/core/`, `code/internal/store/`, `code/internal/yamlcompat/`, `code/cmd/mca-core/`.
- **Tests de comparaison :** réception sur tout le banc. Modules : `test_c001_c008_core_pure.py` (`C-001`) ; `test_c021_c029_routes_ci.py`, `test_c030_c042_routes_workers_admin.py` et `test_c050_c058_fonctionnement.py` (`C-002` à `C-011` et `C-058`, par le contrôleur du lot 2 : Niveau B sur `state.json` et les commits GitOps, contrat YAML lu comme PyYAML). Les propriétés prévues pour `C-002`, `C-003`, `C-006`, `C-010` et `C-011` (`test-strategy.md` §7) ne sont pas écrites.
- **Pièges :**
  - Encodeur `state.json` exact (`indent=1`, clés triées, `\uXXXX` pour non-ASCII, `<&>` non échappés, pas de `\n` final, préservation des clés inconnues, `R-02` `trim_merged_shas`) ;
  - Profils distincts PyYAML 6.0.1 vs Ruby Psych 3.1.0 vs 4 lecteurs stricts (`R-03`, `R-14`).

### Lot 2 — Contrôleur HTTP, boucle de réconciliation, appels locaux du pod et garde réseau
- **Contrats :** `C-020` à `C-043`, `C-050` à `C-059`, `C-069` (`netpol-gate` et specs Jobs), `C-124` (sous-commandes locales dans le pod contrôleur), `C-140`, `C-141` (reprise croisée bidirectionnelle).
- **Livrables Go :** `code/internal/controller/`, `code/internal/k8s/`, `code/cmd/mca-controller/` (serveur HTTP `net/http` + boucle + sous-commandes locales `C-124` + `netpol-gate`), Dockerfile parallèle produisant `local/mca-controller-go:src-<hash>`, sans Python de MCA ni image de base qui en contient (C-147). Un argument inconnu de `mca-controller` sort en erreur d’usage, sans démarrer de serveur ; les appelants de `C-124` obtiennent le même résultat avec l’image Python et avec l’image Go.
- **Tests de comparaison :** réception sur tout le banc. Modules : `test_c020_c029_controller_http_ci.py`, `test_c021_c029_routes_ci.py`, `test_c030_c042_routes_workers_admin.py`, `test_c030_c043_controller_http_admin.py`, `test_c050_c058_fonctionnement.py`, `test_c050_c059_controller_runtime.py`, `test_c069_jobs_et_garde_reseau.py`, `test_c110_c124_platform_and_pod_cli.py` (`C-124`) et `test_c140_c141_cross_compat.py` (Python → Go **et** Go → Python aux **5 jalons persistés** de `C-052`).
- **Pièges :**
  - Ordre validation `422` vs auth `401/403` (`C-043`) et `500` sur clé Ed25519 mal formée (`R-04`) ;
  - Livrer `C-124` **dans ce même lot** (`R-13`) ;
  - Reproduire sans corriger `R-01` (`platform_pause_poser`) et `R-05` (`reconcile_once`, `last_purge=0`).

### Lot 3 — Services embarqués autonomes (restauration Forgejo, OSV Renovate, Sonar Gate)
- **Contrats :** `C-060`, `C-061`, `C-062`, `C-063`, `C-064`, `C-121` (image dédiée de restauration).
- **Livrables Go :** `code/cmd/mca-restore/` (+ image dédiée `local/mca-restore-go:src-<hash>`, ne plus emprunter l’image contrôleur), `code/cmd/mca-osv-refresh/` (+ image Renovate parallèle `local/mca-renovate-go:src-<hash>`), `code/cmd/mca-sonar-gate/` (+ image `local/mca-sonar-gate-go:src-<hash>`).
- **Tests de comparaison :** réception sur tout le banc. Modules : `test_c060_c061_forgejo_restore.py` (Niveau L SQLite + `unistr()` + `annuler`), `test_c062_c063_osv_refresh.py` (vrai `flock` inter-processus Python/Go + vrai `syscall.Exec` même PID), `test_c064_c065_sonar_llm.py` (`C-064`), `test_c090_c123_acceptance_platform.py` (`C-121`, dont les cas lancent `mca-platform dump`, du lot 8).
- **Pièges :** disponibilité de `unistr()` dans `modernc.org/sqlite` (`R-16`), compatibilité du verrou `flock` entre Python et Go (`semantics.md` §4).

### Lot 4 — Préflight LLM, lanceur UI et noyau déterministe des workers
- **Contrats :** `C-065`, `C-068`, parties déterministes de `C-066` et `C-067` (préparation dépôt, consigne, diff initial, tests locaux, extraction `<report>`, attribution captures, appels `/api/worker/*`).
- **Livrables Go :** `code/cmd/mca-llm-preflight/`, `code/cmd/mca-ui-test/`, `code/internal/worker/`.
- **Tests de comparaison :** réception sur tout le banc. Modules : `test_c064_c065_sonar_llm.py` (`C-065`), `test_c066_c069_workers_and_ui.py` (`C-068` nettoyage double groupe de processus), `test_c066_worker_de_reparation.py` (`C-066`, dont les cas lancent `mca-worker-repair`, du lot 5). `C-067` n’a pas encore de cas.
- **Pièges :** gestion des groupes de processus (`Setpgid: true`) et nettoyage garanti sur timeout 70 (`C-068`), absence de fuite de clé API OpenAI (`R-17`).

### Lot 5 — Pilotes OpenHands éphémères en Go (preuve de faisabilité + intégration)
- **Contrats :** `C-066`, `C-067`, `C-069` (capacité nouvelle Go, décisions 8.2 et 15.1).
- **Images (C-147) :** les images des deux workers Go ne dérivent d’aucune image Python de MCA ; le paquet serveur OpenHands est épinglé dans leur verrou.
- **Livrables Go :** `code/internal/openhands/` (cycle de vie du sous-processus local `python -m openhands.agent_server --host 127.0.0.1 --port <port>` avec `OH_SESSION_API_KEYS_0`, `/ready`, REST `/api/conversations`, WebSocket `github.com/coder/websocket` + polling de repli, arrêt propre), `code/cmd/mca-worker-repair/`, `code/cmd/mca-worker-ui/`, images parallèles `local/mca-worker-go:src-<hash>` et `local/mca-ui-worker-go:src-<hash>`.
- **Validation spécifique (`R-12`) :**
  1. **Jalon de preuve de faisabilité** : épingler une distribution serveur compatible avec le SDK et les outils 1.53.0 dans l’image parallèle, vérifier les métadonnées résolues et démarrer son vrai point d’entrée dans un conteneur local isolé pour relever les octets réels des événements REST/WS et fixer le mapping `is_infra_error` ;
  2. Réception sur tout le banc, face au faux moteur `fakes/openhands-fake/` (serveur local pour Go). Modules : `test_c066_worker_de_reparation.py` (`C-066`), `test_c021_c029_routes_ci.py` et `test_c069_jobs_et_garde_reseau.py` (`C-069`) ; `C-067` n’a pas encore de cas ;
  3. Essai réel en fin de lot sur le banc de test Mac déjà prévu pour les images linux/arm64. Utiliser un namespace et des ressources de démonstration propres à MCA-389, les images Go du lot, des volumes et dépôts de tâche dédiés et une API externe compatible OpenAI. Vérifier dans ce banc le résultat d’une réparation et celui d’une inspection UI avec leur Job respectif. Consigner le contexte, l’état initial et la remise en état selon `cluster-health`. Ce parcours permet de recevoir les workers avant l’installation Linux du lot 8. Si le service externe est indisponible, conserver les preuves sur double et laisser les deux preuves réelles ouvertes jusqu’à leur réalisation.
- **Pièges :** version épinglée d’OpenHands (les verrous Python contiennent le SDK et les outils 1.53.0. Le paquet serveur doit être fourni dans l’image worker Go), extinction garantie du sous-processus local sur timeout ou signal `SIGTERM`.

### Lot 6 — Console interactive en Bubble Tea v2
- **Contrats :** `C-070`, `C-071`, `C-074` à `C-077`, `C-079`, sans leur partie de test ; `C-080` se joue sur la seule référence (Textual, hors parité Go).
- **Commandes :** la console Go lance les entrées Go de la décision 1.2 (`architecture.md`, « Noms des commandes »), jamais un script Bash du catalogue. Elle n’a ni page « Tests », ni « Quitter le test », ni « Remettre les tests à zéro », ni « Retirer le test GitOps », ni `recette ID`, et sa page « Commandes » ne montre que les commandes du périmètre (`commands.md`). Pendant un test Python, sa ligne d’état dit « EN TEST » et qu’il se quitte avec la console Python.
- **Livrables Go :** `code/internal/console/` (catalogue, manuel, lancement, PTY portable `creack/pty`, sessions, état de la plateforme, en-tête LAN et « Choisir le master »), `code/cmd/mca-console/` (Bubble Tea v2 + Bubbles + Lip Gloss + Glamour). Les six fichiers de scénario et de déroulé déjà écrits restent dans la branche, hors réception (décision 25) : la console livrée ne les appelle pas.
- **Tests de comparaison :** réception sur tout le banc. Module : `test_c070_c080_console.py`. Restent à couvrir par les cas du lot T4 : écran sous pseudo-terminal, concurrence même seconde, PTY portable Linux (conteneur Apple) + macOS, cohérence `commandes.toml` / `all-commands.md`.
- **Pièges :** remplacer `/usr/bin/script` BSD par `creack/pty` (`C-075`), préserver la règle sur `CONFIRM_*` (`R-07`), vérifier que les raccourcis et libellés clés correspondent sur macOS et Linux, ne pas modifier `commandes.toml`.

### Lot 7 — Commandes gardées du kit et outils internes
- **Contrats :** `C-091`, `C-092` (transactions `teardown` et `reset`), `C-095` (`master` et lecture), `C-130` à `C-138`.
- **Commandes à livrer** (`commands.md`) : `status`, `project remove-declared`, `gitops-lan master`, les appels internes `fast off` (Pause, Démarrer) et `reset` (arrêt, décision 27.1), sans commande publique, et les outils du parc et du diagnostic sans `python3`. Le reste du kit ne se livre pas.
- **Livrables Go :** `code/cmd/mca-acceptance/` pour ces seules commandes (`etat_format`, retrait d’un projet déclaré, retrait d’une plateforme de test possédée, remise à zéro interne, `master` et lecture LAN), `code/cmd/mca-tools/` (`lan_macs`, `platform_fleet`, `governance_diff`, `diagnostic_helper`, `check_project_rules`, `carte_des_tests`). Le reste de `code/internal/acceptance/` reste dans la branche, hors réception (décision 25) ; aucune entrée livrée ne l’appelle.
- **Tests de comparaison :** réception sur tout le banc. Modules : `test_c090_c123_acceptance_platform.py`, `test_c093_c133_tools_pack1.py`, `test_c130_c138_tools_and_bench.py`, `test_c134_c138_tools_pack2.py`, `test_c137_c138_c143_c144_check_linux_bench.py` (`C-138`, dont les cas lancent `mca-check`, du lot 9).
- **Pièges :** rejet strict des clés dupliquées dans `governance_diff` (`R-14`), dossier tiers jamais touché par le retrait, aucun fichier de recette commité dans `config/projects.yaml`.

### Lot 8 — Installation, états de la plateforme, Day-0 et parcours Linux autonome
- **Contrats :** `C-110` à `C-115`, `C-117` à `C-122`, `C-142`, `C-143`, `C-146` à `C-148`.
- **Commandes à livrer** (`commands.md`) : les modes du Day-0 « non pris en charge » (`day0.go:163`), l’installation complète (dépôt d’infra publié), `--destroy` qui détruit, `setup` qui joue la vérification, le cache qui télécharge et construit, et les entrées de `bin/` sous leurs noms (décision 1.2). L’installation et l’alignement déclarent les images de la version présente dans le dossier (décision 18) ; le dépôt d’infra rendu pour Go ne contient aucun script Python (C-148). Pendant un test Python, le Day-0 Go refuse de redéployer le contrôleur ; l’arrêt remet les tests à zéro comme la référence (décision 27.1).
- **Livrables Go :** `code/cmd/mca-platform/` (remplacement parallèle en Go des logiques de `setup_mca.sh`, `offline_images_download`, `mca-init-day0`, `platform_mca.sh`, `governance`, `dump`/`restore`, `reset platform`, `teardown`, avec pilote `kiac` sur Mac et pilote `k3s` natif sur Linux). `pace` ne se livre pas.
- **Tests de comparaison :** réception sur tout le banc. Modules : `test_c090_c123_acceptance_platform.py` (face aux stubs `PATH`), `test_c137_c138_c143_c144_check_linux_bench.py`, `test_c142_c144_offline_linux_bench.py` + **parcours Linux en conteneur (§3 ci-dessous)**.
- **Pièges :** séparation `sudo` (`R-20`), construction d’images `linux/amd64` sans Docker (`R-18`), `NetworkPolicy` worker vers API OpenAI externe (`R-19`), jalons Linux non jouables en conteneur (`R-29`).

### Lot 9 — Portage du banc de tests MCA en Go et mise en parité finale
- **Contrats :** `C-140`, `C-141`, `C-144`, `C-145` (interchangeabilité, décision 18).
- **Livrables Go :** `code/cmd/mca-check/` (remplacement parallèle du harnais `check_all.sh` / `lancer_controles.py` / `relever_tests.py` en Go) + portage en `go test` de la suite de contrats `code/tests/contract/` capable de piloter `MCA_CONTRACT_TARGET=python` **et** `MCA_CONTRACT_TARGET=go` et de comparer leurs verdicts (`C-144`).
- **Validation finale :** réception sur tout le banc, sans cas différé, sur les 97 contrats du périmètre ; la version Go des contrôles ne rejoue pas les anciens tests de la partie « Tests » (MCA-404). Modules : `test_c140_c141_cross_compat.py`, `test_c137_c138_c143_c144_check_linux_bench.py` (`C-144`). Puis :
  - Les deux suites (référence Python `code/tests/contract/` et banc Go `go test ./...`) passent sur Python intact **et** sur Go parallèle avec verdicts identiques (`C-144`) ;
  - `bin/check_all.sh` existant reste 100 % vert et intact (`git diff origin/main -- code/*.py code/mca/ bin/ config/` = 0 ligne).

---

## 3. Parcours sur hôte Linux autonome (`C-143`), joué en conteneur

**Hôte visé** (décisions 12 à 14) : Ubuntu 26.04.1 LTS `x86_64`, `k3s` natif, sans Docker ni Mac, API externe compatible OpenAI. `miniserver` a servi à dimensionner cet hôte (`research.md` §12) ; aucun essai ne s’y fait (décision 26).

**Où l’on prouve.** Dans des conteneurs Apple `container` du Mac, seul outil permis pour un essai sous Linux (`AGENTS.md` §3). Le cluster kiac du Mac fait déjà tourner K3s dans de tels conteneurs, ce qui rend le parcours plausible, sans le prouver.

**Sonde d’abord.** Le lot commence par une sonde, dans des conteneurs neufs et propres à l’essai. Elle répond, avec sa commande et sa sortie, à chaque question : un conteneur Ubuntu démarre-t-il `systemd` ? `k3s` s’y installe-t-il en service, avec ses images importées hors ligne ? Les `NetworkPolicy` s’y appliquent-elles ? Les données survivent-elles à l’arrêt puis au redémarrage du conteneur ? `linux/amd64` s’y exécute-t-il, ou seulement `linux/arm64` ? La réponse fixe, jalon par jalon (§3.6), ce qui se prouve. Ce qui ne se joue pas est écrit « non prouvé », avec sa cause. Aucun repli sur un autre outil : une dérogation se demande à l’utilisateur.

### 3.1 Préparation du paquet autonome hors ligne (`C-142`)
Pour cet essai, préparer le paquet sur le Mac, puis le copier dans le conteneur. L’hôte Linux l’installe et l’exploite de façon autonome. L’assemblage rassemble dans `.local/offline-linux-amd64/` avec manifeste `SHA256SUMS` :
1. Les binaires Go statiques `linux/amd64` (`CGO_ENABLED=0`) : `mca-platform`, `mca-console`, `mca-acceptance`, `mca-tools` (aucun Python ni Go requis à l’exécution sur l’hôte), et leurs équivalents `linux/arm64` si la sonde les exige.
2. Le paquet airgap `k3s` `linux/amd64` : binaire `k3s`, script `install.sh`, archive `k3s-airgap-images-amd64.tar.zst`, ainsi que Helm linux/amd64, les charts et CRD Gateway API nécessaires aux HTTPRoute et le chart et l’image Traefik compatibles. Épingler les versions et empreintes. `k3s kubectl` fournit le client Kubernetes.
3. Les archives OCI `linux/amd64` de la plateforme :
   - Images tierces (Forgejo, Woodpecker server/agent, Argo CD, SonarQube, PostgreSQL, Registry local, Renovate base, OpenHands/Playwright base `linux/amd64`) ;
   - Images Go MCA `linux/amd64` (`local/mca-controller-go`, `local/mca-restore-go`, `local/mca-renovate-go`, `local/mca-sonar-gate-go`, `local/mca-worker-go`, `local/mca-ui-worker-go`).
4. Configuration externe de l’IA (décision 14) : `LLM_BASE_URL` (ex. `https://api.openai.com/v1` ou point de terminaison compatible OpenAI), `LLM_MODEL` et clé stockée uniquement dans `.local/secrets/mca.secrets.env` (`chmod 600`, jamais committée).

Pour les seuls essais OpenAI du lot 5 et du parcours Linux en conteneur, utiliser `LLM_BASE_URL=https://api.openai.com/v1` et `LLM_MODEL=gpt-5-nano` si le projet y a accès. Le tarif standard relevé le 22 novembre 2026 est de 0,05 USD par million de jetons en entrée et 0,40 USD en sortie. OpenAI annonce son retrait le 11 décembre 2026. Si le modèle est indisponible au lancement de la recette, comparer les tarifs alors publiés et choisir le modèle accessible le moins cher prenant en charge Chat Completions et les appels d’outils. Limiter les appels réels au préflight et aux scénarios prévus. Les suites de contrat utilisent le faux service local. [Modèle et tarifs](https://developers.openai.com/api/docs/models/gpt-5-nano) · [Calendrier des retraits](https://developers.openai.com/api/docs/deprecations)

Pour éviter tout écart entre le paquet et le déploiement, produire les références OCI et les valeurs de déploiement Go à partir du même inventaire (nom, architecture, tag et digest), sous `.local/` et dans les dépôts de démonstration dédiés. L’image Renovate s’appelle `local/mca-renovate-go` et contient `mca-osv-refresh`. Ajouter les composants hôte nécessaires à `--check`, notamment `mca-llm-preflight`, au paquet linux/amd64. Pour les comparaisons sur doublures, l’adaptateur traduit la même URL, le même modèle et le même jeton synthétique vers les variables historiques `OMLX_*` attendues par Python et les paramètres externes du profil Go Linux. En essai réel, la plateforme reçoit la configuration privée du fournisseur par le mécanisme de secrets prévu au §3.1. Tester le préflight depuis le Job et conserver uniquement son verdict.

### 3.2 Étape 1 — Installation sur l’hôte Linux (zéro prérequis cluster)
1. **Contrôle préalable sans privilège (`--check`) :**
   `mca-platform setup --platform linux-k3s --check` vérifie l’architecture `x86_64`, RAM (≥ 16 GiB), disque libre (≥ 40 GiB), intégrité SHA-256 du cache hors ligne, validité de `config/projects.yaml`, présence du fichier secrets et joignabilité de `LLM_BASE_URL` (`mca-llm-preflight`).
2. **Bloc privilégié unique affiché à l’administrateur (`R-20`, `AGENTS.md` §1)** ; dans le conteneur d’essai, l’agent le joue en `root`, sans `sudo` sur le Mac **:**
   Installer `k3s` natif avec le paquet local, préparer les archives avant le démarrage du service, et donner au compte d’administration l’accès au kubeconfig selon le groupe prévu. L’option `--disable traefik` réserve la passerelle au Day-0 Go. Celui-ci installe depuis le paquet hors ligne une seule instance Traefik avec le fournisseur Gateway API actif, les CRD nécessaires, sa GatewayClass et la Gateway `kiac` dans `kiac-gateway`, dont les listeners acceptent les routes des namespaces applicatifs. Les manifestes de référence contiennent déjà ces `parentRefs`. Vérifier Gateway programmée, HTTPRoute acceptées, références résolues puis réponse du service par son nom. Un pod Traefik prêt seul ne valide pas ce parcours.

   Associer dans `/etc/hosts` les noms effectivement exposés par les routes à l’adresse joignable de la passerelle. Le contrôleur fournit l’URL de préproduction sous la forme `http://<workload>.<namespace>.svc.cluster.local:<port>` ; vérifier cette URL depuis son consommateur dans le cluster. La preuve ne dépend d’aucune entrée joker dans le fichier hosts.
3. **Day-0 et finalisation sans `sudo` :**
   `mca-platform init-day0 --platform linux-k3s` déploie les charts/manifestes sur `k3s` (avec `NetworkPolicy` worker autorisant `LLM_BASE_URL` et bloquant l’API Kubernetes, `C-069`), crée l’organisation/dépôts Forgejo, pousse `apps-gitops`, configure Woodpecker, Argo CD et SonarQube, puis enchaîne `--finalize` et `--verify`.
   - **Preuve attendue :** `mca-platform init-day0 --verify` retourne `EXIT=0`, tous les pods sont `Ready`, `netpol-gate` passe (API K8s bloquée, API OpenAI joignable).

### 3.3 Étape 2 — Mise en Production, sans démonstration
La démonstration complète est hors périmètre (décision 24). Passer en Production, vérifier l’état et les routes, le préflight LLM vers l’API externe depuis un Job, `GET /api/state` cohérent et l’absence de clé dans les journaux.

### 3.4 Étape 3 — Arrêt propre puis redémarrage avec persistance
1. **Arrêt :** `mca-platform stop --platform linux-k3s` pose la Pause plateforme si nécessaire, sauvegarde l’état dans `MCA_ETAT_FICHIER` et met au repos les charges applicatives avant l’arrêt du service `k3s`, en préservant les PVC (`local-path` de `k3s` sous `/var/lib/rancher/k3s/storage/`) et `state.json`.
   - **Preuve d’arrêt :** `mca-platform status --json` renvoie l’état arrêté ; charges applicatives effectivement arrêtées (vérifier aussi les conteneurs après l’arrêt du service) ; données PVC présentes sur disque. Le démarrage rétablit les charges selon l’état sauvegardé.
2. **Redémarrage :** `mca-platform start --platform linux-k3s` relance `k3s`, attend la disponibilité de Forgejo, Woodpecker, Argo CD, SonarQube et du contrôleur Go, puis rétablit l’état de production.
   - **Preuve de redémarrage :** `mca-platform init-day0 --verify` retourne `EXIT=0` ; les dépôts Forgejo, le dernier commit `apps-gitops`, l’historique `state.json` et l’application déployée avant arrêt sont **intacts et identiques**.

### 3.5 Étape 4 — Mise à jour par gouvernance GitOps (produit visé, `AGENTS.md` §1 règle n° 4)
1. Préparer une nouvelle version d’image ou de réglage dans le dépôt d’infra GitOps (sans relancer le Day-0).
2. Exécuter le parcours administrateur : `mca-platform governance status` → `governance diff` → `governance apply` (et vérification de `governance rollback` sur un cas de retour arrière).
3. Vérifier qu’Argo CD synchronise la mise à jour, que le contrôleur Go redémarre sans perte de `state.json`, et que `mca-platform init-day0 --verify` reste `EXIT=0`.

### 3.6 Grille de vérification du parcours Linux (`C-143`)
| Jalon | Condition de succès | Trace à archiver dans le ticket |
|---|---|---|
| 0. Sonde | chaque question du §3 a une réponse prouvée ; jalons jouables et non jouables nommés | commandes et sorties de la sonde |
| 1. Zéro Python de MCA | binaires Go statiques, aucun appel Python hors pod OpenHands, dans un conteneur sans Python | sortie `file` + `mca-platform setup --check` |
| 2. Installation `k3s` + Day-0 | `init-day0 --verify` → `EXIT=0`, `netpol-gate` vert (K8s bloqué, OpenAI OK) | journal horodaté + `kubectl get pods -A` |
| 3. Production | état Production, préflight LLM vert depuis un Job, `GET /api/state` cohérent | sortie `status --json`, verdict du préflight |
| 4. Arrêt / redémarrage | état arrêté vérifié, puis redémarrage `verify` → `EXIT=0` avec mêmes données/SHA | `status --json` avant/après + hash `state.json` |
| 5. Mise à jour GitOps | `governance diff` + `apply` + `verify` → `EXIT=0` (sans relancer Day-0), puis retour arrière | diff de gouvernance + révision Argo CD synchronisée |

Restent non prouvés quoi qu’il arrive : le matériel d’un vrai hôte, son démarrage, son `sudo`, et l’absence totale de Mac, puisque les conteneurs tournent sur un Mac.
