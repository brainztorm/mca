# Fonctionnement hors ligne de MCA GitOps et fonctionnement de MCA MCS par cache périodique : recherche

Ce document rassemble les faits vérifiés dans le dépôt de MCA et dans la documentation des outils embarqués afin d'établir dans quelle mesure MCA GitOps peut fonctionner sans aucun accès Internet et MCA MCS peut fonctionner automatiquement avec une courte fenêtre de connexion périodique (par exemple une fois par semaine).

---

## 1. État des tickets existants dans le projet

Trois groupes de tickets couvrent déjà une partie du sujet :

- **`MCA-72`** (*« Installation et fonctionnement entièrement hors ligne »*, dans `issues/future/`) : c'est le ticket dédié au hors ligne, repris de l'ancienne feuille de route technique (`R7`). Il ne contenait jusqu'ici qu'une note préliminaire du 13/10/2026 qui mélangeait l'installation d'un cluster neuf sans Wi-Fi (`kiac create cluster`) et le fonctionnement courant de la chaîne, sans `research.md` ni `design.md`.
- **`MCA-142`**, **`MCA-162`** et **`MCA-175`** (terminés, dans `issues/past/`) : ils ont déjà traité l'autonomie de **Renovate vis-à-vis de sa base de failles OSV**. Le script `code/mca/renovate/osv_db_refresh.py` garde sur le volume permanent `renovate-cache-w1` la dernière archive `osv-offline.zip` vérifiée (~80 Mo) et lance Renovate avec `OSV_OFFLINE_DISABLE_DOWNLOAD=true`. En cas de coupure de `github.com`, Renovate continue déjà de travailler sur sa base locale sans fermer les PR de sécurité en cours.
- **`MCA-368`** (*« Ajouter un gestionnaire de dépôts d'artefacts (type Nexus) à MCA : étude et choix »*, dans `issues/future/`, étiquette `question`) : son `research.md` et son `design.md` comparent sept gestionnaires multi-langages et six outils spécialisés. Ils montrent que Forgejo héberge déjà 23 formats de paquets internes (dont les images OCI et les charts Helm) mais ne sait pas mettre en cache les registres publics, tandis que **NORA** (licence MIT, un seul exécutable Rust d'environ 23 Mo, ~15 Mo de mémoire annoncés au repos, 17 formats dont npm, PyPI, Maven, Go, Cargo et OCI) ou **Verdaccio** (spécialisé npm) fournissent cette brique de cache local.

---

## 2. Trois besoins distincts que l'ancien inventaire confondait

L'étude du code et des règles de gestion (`docs/manuals/administrator/business-rules.md`, notamment R11, R12, R16 et R17) impose de séparer nettement trois régimes :

| Régime | Besoin d'Internet | Raison métier et technique |
|---|---|---|
| **1. Exploitation de MCA GitOps** (gouvernance d'une plateforme, ou master/slave sur 1 ou 2 Mac en réseau local) | **Aucun (0 % du temps)** une fois la plateforme installée | Les règles communes (`infra-gitops`), les valeurs propres (`platform-values`), la CI de gouvernance (`infra-check`) et les déploiements Argo CD ne manipulent que des sources locales hébergées dans Forgejo. |
| **2. Exploitation de MCA MCS par cache périodique** (par exemple **1 connexion de 5 à 10 min par semaine**, hors ligne le reste du temps) | **Uniquement pendant la fenêtre de synchronisation** | Connaître les nouvelles failles publiées (CVE/OSV) et récupérer les nouvelles versions des bibliothèques exige par nature un contact périodique avec l'extérieur ; en revanche, toute la chaîne de traitement (ouverture séquentielle des PR, CI, analyse Sonar, réparation par l'IA locale oMLX, préproduction, fusion, mise en production) peut tourner hors ligne toute la semaine sur ce qui a été mis en cache. |
| **3. Installation de zéro d'un Mac neuf sans Internet** (`setup_mca.sh`, `kiac create cluster`, Homebrew, oMLX, modèle d'IA) | Chantier séparé, lourd et hors usage courant | La règle R12 pose qu'une plateforme MCA s'installe **une fois**, puis s'administre par GitOps. Or `kiac create cluster` exécute un `container image pull` en ligne même quand l'image `rancher/k3s` est présente dans le magasin local (`MCA-72`). Exiger une installation initiale sans Internet imposerait un registre OCI supplémentaire sur le Mac hôte avant même l'existence du cluster, pour un geste qui ne se fait qu'une fois. |

---

## 3. Audit exhaustif des accès Internet dans le code actuel

### 3.1. Côté MCA GitOps : presque autonome, mais deux adhérences cachées

Sur le principe, MCA GitOps n'a aucun besoin d'Internet :
- les dépôts `infra-gitops`, `platform-values` et `apps-gitops` sont servis en HTTP local par Forgejo (`forgejo.local`, `forgejo.<master>.mca` ou le tunnel SSH entre deux Mac : `docs/architecture/gitops.md`) ;
- le pipeline `infra-check` (`code/mca_core.py:1408-1423`) tourne dans l'image locale `mca-ci-tools` (déjà injectée dans les nœuds) et exécute uniquement `helm template` sur les dossiers `argocd-apps` et `mca/governance` du dépôt cloné, sans aucun accès réseau externe ;
- l'application Argo CD `governance-app` (`code/gitops/infra-gitops/argocd-apps/templates/governance-app.yaml`) ainsi que `woodpecker-resources-app`, `sonarqube-resources-app` et les `ApplicationSet` ne lisent que Forgejo.

**Toutefois, l'inspection du code révèle deux points précis qui échouent encore si l'on coupe Internet :**

1. **Trois Applications Argo CD de `infra-gitops` tirent encore leur chart Helm sur Internet :**
   - `code/gitops/infra-gitops/argocd-apps/templates/woodpecker-app.yaml:9` : `repoURL: 'https://woodpecker-ci.org/'` (chart `woodpecker` `3.7.1`) ;
   - `code/gitops/infra-gitops/argocd-apps/templates/woodpecker-mca-agent-app.yaml:9` : `repoURL: 'https://woodpecker-ci.org/'` (chart `woodpecker` `3.7.1`) ;
   - `code/gitops/infra-gitops/argocd-apps/templates/sonarqube-app.yaml:9` : `repoURL: 'https://SonarSource.github.io/helm-chart-sonarqube'` (chart `sonarqube` `2025.1.0`).
   - **Effet réel hors ligne :** tant que le cache interne d'`argocd-repo-server` (Redis, durée par défaut 24 h) est chaud, Argo CD reste `Synced`. Dès que ce cache expire, que la plateforme est arrêtée puis redémarrée quelques jours plus tard, ou qu'une PR modifie les valeurs de SonarQube ou de Woodpecker dans `infra-gitops`, Argo CD tente de joindre `woodpecker-ci.org` et `SonarSource.github.io` et tombe en `ComparisonError`.
   - **Remède simple :** embarquer ces deux charts épinglés directement dans `infra-gitops` (comme `mca/governance` et `argocd-apps` le sont déjà) ou les pousser au Day-0 comme artefacts OCI dans le registre de Forgejo (`oci://forgejo.local/ci-admin/...`). Embarquer les charts dans `infra-gitops` est le plus pur en GitOps : toute règle et tout chart de la gouvernance résident alors à 100 % dans le dépôt Git du master, vérifiables par `infra-check` hors ligne.
2. **Les sondes de contrôle (`--verify`) et de diagnostic (`diagnose`) considèrent l'absence d'Internet comme une panne :**
   - `bin/mca-init-day0-kiac_mca.sh:5487` lance un pod éphémère qui exécute `wget https://registry.npmjs.org/vary` et met `--verify` en échec (`EXIT=1`) si Internet est coupé ;
   - `code/mca/tools/diagnostic_helper.py:1084-1086` interroge `https://registry.npmjs.org/marked/3.0.8` et `https://api.osv.dev/v1/query`.

### 3.2. Côté MCA MCS : les six points exacts qui touchent Internet en service

En suivant le parcours complet d'une mise à jour de sécurité sur MCA MCS, exactement six opérations sortent aujourd'hui sur Internet :

| # | Composant | Fichier et ligne | Appel externe actuel | Effet actuel quand Internet est coupé |
|---|---|---|---|---|
| **1** | **Renovate — base OSV** | `code/mca/renovate/osv_db_refresh.py:48,134` | `https://github.com/renovatebot/osv-offline/releases/latest/download/osv-offline.zip` (~80 Mo) | **Continue de fonctionner** grâce à la base gardée (`MCA-162`), mais attend un délai réseau de 10 s à chaque passage et déclenche une erreur `stale-db` dans `--verify` au bout de **12 h** (`OSV_DB_ALERT_HOURS=12`, `config/mca.env:39`). |
| **2** | **CI Woodpecker — étape `security`** | `code/mca_core.py:706` (PR) et `852` (`main`) | `/osv-scanner scan source --lockfile …` interroge `https://api.osv.dev` en direct | Code retour non nul → `security-gate` renvoie `unknown` → **toutes les PR sont bloquées** (`MCA-21`, aucun faux succès). |
| **3** | **Contrôleur — `scan_production` (toutes les 6 h)** | `code/mca_controller.py:83,2396-2401` | `POST https://api.osv.dev/v1/querybatch` et `GET /v1/vulns/{id}` | Échec enregistré dans `security_scan` ; la référence `vuln_baseline` et le déclenchement immédiat de Renovate sur faille indirecte (`MCA-231`) ne se mettent plus à jour. |
| **4** | **Renovate — versions npm et notes de version** | `bin/mca-init-day0-kiac_mca.sh:3839-3855` | Métadonnées sur `https://registry.npmjs.org` + notes de version (`changelogs`) sur `https://api.github.com` | Renovate ne découvre aucune version et ne peut régénérer aucun `package-lock.json` lors d'une création ou d'un rebase de PR. *(Note : les binaires `node 20.12.2` et `npm 10.5.0` utilisés par Renovate sont déjà gardés sur le PVC `renovate-cache-w1`.)* |
| **5** | **Installation des dépendances (`npm ci`)** | `code/mca_core.py:719` (CI `install`), `code/demo-app/Dockerfile:5` (Kaniko), `code/mca/workers/run_repair.py:200` (worker IA) | Téléchargement des archives `.tgz` listées dans `package-lock.json` (`https://registry.npmjs.org/...`) | Échec réseau (`ETIMEDOUT` / `ENETUNREACH`) à l'installation CI, à la construction de l'image ou au démarrage du Job de réparation IA. *(Note : le LLM oMLX tourne déjà à 100 % en local sur `192.168.64.1:8000`.)* |
| **6** | **Construction d'image Kaniko (`FROM …`)** | `code/mca_core.py:742-745` et `code/demo-app/Dockerfile:1` | Kaniko ne lit pas le magasin containerd du nœud : il tire `docker.io/library/node:20.12.2-bookworm-slim` sur Docker Hub à chaque build | Échec de l'étape `build-image` hors ligne, bien que l'image `node:20.12.2-bookworm-slim` figure déjà dans `.local/offline-images/`. |

*(Note sur SonarQube : le serveur SonarQube Community et `sonar-scanner-cli` tournent déjà à 100 % en local dans le cluster sans aucun appel Internet.)*

---

## 4. Faisabilité brique par brique et découverte du piège principal

### 4.1. Ce que les outils déjà présents dans MCA savent faire hors ligne

1. **OSV-Scanner v2.6.0 possède déjà un mode hors ligne natif et stable :**
   - L'image déjà épinglée dans MCA (`ghcr.io/google/osv-scanner:v2.6.0`, `code/mca_core.py:576`) est postérieure à la v2.5.1 (qui a stabilisé le moteur `osv-scalibr` et corrigé la variable `OSV_SCANNER_LOCAL_DB_CACHE_DIRECTORY`).
   - En lui fournissant l'archive officielle par écosystème (`$OSV_SCANNER_LOCAL_DB_CACHE_DIRECTORY/osv-scalibr/npm/all.zip`, ~45 Mo téléchargés depuis `https://osv-vulnerabilities.storage.googleapis.com/npm/all.zip`), la commande `/osv-scanner scan source --offline --lockfile …` fonctionne **sans aucun accès réseau** et produit exactement le même rapport JSON enrichi (`affected`, versions corrigées) qu'en ligne.
   - Mieux encore : cette archive `npm/all.zip` contient directement une fiche JSON standard OSV par vulnérabilité (`GHSA-….json` / `CVE-….json`), c'est-à-dire exactement le format attendu par `scan_production` dans `code/mca_controller.py:2396-2421`. Une **seule** archive locale sert donc à la fois la porte CI (`security`) et la surveillance périodique du contrôleur (`scan_production`).
2. **Kaniko v1.28.5 sait lire ses images de base sur un registre interne :**
   - Le fork maintenu déjà embarqué (`ghcr.io/osscontainertools/kaniko:v1.28.5-debug`) accepte `--registry-mirror` / `--registry-map` et `--skip-default-registry-fallback`.
   - Comme Forgejo embarque déjà un registre OCI local (`forgejo.local`), pousser au Day-0 l'image `node:20.12.2-bookworm-slim` (déjà présente dans `.local/offline-images/`) vers `forgejo.local` permet à Kaniko de construire toutes les images applicatives en quelques secondes sans jamais contacter Docker Hub, et sans obliger les développeurs à modifier la ligne `FROM` de leurs `Dockerfile`.
3. **Renovate v41.173.1 sait travailler intégralement contre un miroir interne :**
   - Avec `npmrc` + `packageRules[].registryUrls` pointant vers le cache local, `fetchChangeLogs: "off"` (pour ne pas tenter de joindre `api.github.com` afin de récupérer les notes de version des dépôts publics), `OSV_OFFLINE_DISABLE_DOWNLOAD=true` (déjà en place) et ses binaires `node`/`npm` déjà gardés sur `renovate-cache-w1`, Renovate n'émet plus aucune requête vers Internet.

### 4.2. Le piège majeur : pourquoi un simple cache passif (« pull-through ») ne suffit pas pour une connexion hebdomadaire

Si l'on se contentait d'installer un proxy passif (NORA ou Verdaccio) devant `registry.npmjs.org` et d'ouvrir Internet 10 minutes une fois par semaine, la chaîne casserait dès la coupure d'Internet pour **trois raisons mécaniques** :

1. **`package-lock.json` contient en dur les URL d'origine (`"resolved": "https://registry.npmjs.org/..."`) :** dans `demo-app/package-lock.json`, chaque paquet pointe vers `registry.npmjs.org`. Or `npm ci` utilise le champ `resolved` du lockfile sauf si le registre est explicitement redirigé ou réécrit ; surtout, lors d'une régénération par Renovate (`npm install --package-lock-only`), `npm` ne télécharge auprès du proxy que **les métadonnées JSON** des paquets, **pas les archives binaires `.tgz`**. Une fois Internet coupé, l'étape `install` de la CI demanderait les `.tgz` au proxy, qui ne les aurait pas en cache (`502 Bad Gateway`).
2. **Renovate limite volontairement le nombre de PR simultanées (`prConcurrentLimit: 2`, `branchConcurrentLimit: 2`) et MCA traite les PR de sécurité l'une après l'autre (règle R1) :** s'il y a 4 failles à corriger sur un projet (ou plusieurs projets), Renovate n'ouvre que les 2 premières branches pendant les 10 minutes en ligne. Les PR n° 3 et n° 4 — ainsi que la recréation/rebase de la PR n° 2 après la fusion de la PR n° 1 sur `main` (`rebaseWhen: behind-base-branch`) — auront lieu **plusieurs heures plus tard, alors qu'Internet est déjà coupé**.
3. **Les délais d'attente réseau d'un proxy dont l'amont est coupé :** par défaut, un proxy pull-through tente de revalider ses métadonnées vers `registry.npmjs.org` avant de servir son cache périmé (`serve_stale`). Sans bascule explicite en mode « hors ligne » (ou délai court), chaque requête attendrait l'expiration du délai TCP/DNS.

### 4.3. La solution : une « Synchronisation active ciblée » pendant la fenêtre hebdomadaire

On ne copie évidemment pas tout le registre public npm (plusieurs téraoctets), mais MCA connaît la **liste exacte et fermée des projets qu'il protège** (`projects.yaml`).

Pendant la courte fenêtre hebdomadaire où Internet est ouvert (5 à 10 minutes), une commande dédiée de synchronisation exécute un **pré-chargement actif (« warm-up »)** :

```mermaid
sequenceDiagram
    autonumber
    actor Admin as Administrateur (1 fois / semaine, ~5 min)
    participant Sync as Synchronisation MCA
    participant Net as Internet (OSV, GitHub, npm)
    participant Cache as Caches locaux du cluster (OSV + Paquets)
    participant MCS as Boucle MCA MCS (7 jours sans Internet)

    Admin->>Sync: Lance la synchronisation hebdomadaire (Internet branché)
    Sync->>Net: Télécharge osv-offline.zip (~80 Mo) + npm/all.zip (~45 Mo)
    Net-->>Cache: Bases OSV vérifiées et basculées atomiquement
    Sync->>Net: Pré-charge métadonnées + archives .tgz actuelles (lockfiles de main et PR)
    Sync->>Net: Simule les montées candidates (patch/minor/major/OSV) et pré-charge leurs .tgz (directs + transitifs)
    Net-->>Cache: Métadonnées et archives .tgz stockées localement (~50 à 500 Mo)
    Sync->>Cache: Passe le cache en mode autonome (zéro appel sortant) + écrit le reçu daté
    Admin->>Admin: Coupe Internet pour la semaine
    loop Toute la semaine, 100 % hors ligne
        MCS->>Cache: Renovate ouvre/rebase ses PR 2 par 2 + lit la base OSV locale
        MCS->>Cache: CI Woodpecker (osv-scanner --offline, npm ci, Kaniko image locale)
        MCS->>Cache: Worker IA OpenHands + oMLX local répare les régressions (npm ci local)
        MCS->>MCS: Préproduction -> Fusion -> Promotion GitOps en production
    end
```

Pour un portefeuille typique de projets sur MCA (1 à 10 applications), le volume à pré-charger chaque semaine représente :
- **~125 Mo** pour les deux bases de failles OSV (`osv-offline.zip` + `npm/all.zip`) ;
- **~50 à 500 Mo** d'archives `.tgz` et de métadonnées npm (uniquement les paquets réellement présents dans les arbres des projets surveillés et leurs montées candidates).

Durée totale de connexion nécessaire : **2 à 5 minutes une fois par semaine**, après quoi les `NetworkPolicies` des workers IA (`repair-internet-egress`) et de la CI (`ci-egress`) n'ont même plus besoin d'autoriser la sortie vers Internet.

---

## 5. Dans quelle mesure est-ce possible ? Synthèse et limites irréductibles

| Périmètre / Cas d'usage | Faisabilité sans Internet | Condition / Limite |
|---|---|---|
| **MCA GitOps** (modification d'une règle de gouvernance, PR + `infra-check`, synchronisation master/slave sur 1 ou 2 Mac en LAN, changement de master) | **100 % faisable sans jamais se connecter à Internet** | Internaliser les 2 charts Helm `woodpecker` et `sonarqube` dans `infra-gitops` (ou OCI Forgejo) et adapter la sonde `--verify`. |
| **MCA MCS — Détection des failles connues jusqu'à la dernière synchro** (Renovate + porte CI `security` + scan de production) | **100 % faisable toute la semaine hors ligne** | Seuil d'alerte d'âge des bases OSV réglé sur la période choisie (ex. 8 jours pour un rythme hebdomadaire). Une faille publiée le mardi n'est connue qu'à la synchro suivante (limite intrinsèque assumée). |
| **MCA MCS — Ouverture étalée des PR Renovate, réparations par l'IA, tests, build Kaniko, préprod et mise en prod** | **95 à 99 % des cas couverts automatiquement toute la semaine hors ligne** | Grâce au pré-chargement actif des versions actuelles et candidates (directes + transitives) lors de la synchro hebdomadaire et au miroir de l'image de base Kaniko dans Forgejo. |
| **PR de développeur pendant la semaine hors ligne** (code métier, corrections de bugs sans nouvelle bibliothèque) | **100 % faisable hors ligne** | Toutes les dépendances du `package-lock.json` de `main` sont dans le cache local. |
| **Ajout par un développeur d'une toute nouvelle bibliothèque jamais vue** pendant la semaine hors ligne | **Impossible hors ligne** (par nature) | Le cache ne contient pas une bibliothèque inconnue : message explicite indiquant d'attendre ou de lancer une synchronisation. |
| **Combinaison transitive rare au N-ième rebond** (après plusieurs fusions en cours de semaine, deux montées majeures combinées élisent une sous-dépendance intermédiaire non vue lors de la simulation du lundi) | **Cas limite résiduel (< 5 %)** | Échec propre et explicite « paquet absent du cache hors ligne : sera traité à la prochaine synchronisation », sans fermer la PR ni toucher à la production. |
| **Installation initiale du Mac de zéro sans Internet** (`setup_mca.sh` complet) | **Déconseillé au stade POC** (lourd pour un geste unique, règle R12) | On installe une fois avec Internet (ou on le traite plus tard dans un ticket séparé si le besoin apparaît). |

---

## 6. Sources

- Code de MCA vérifié au commit `6192fc98` (`main`) :
  - `code/mca/renovate/osv_db_refresh.py` (base OSV gardée de Renovate, `MCA-142` / `MCA-162`) ;
  - `code/mca_core.py` (l. 576 `OSV_IMAGE`, l. 579 `KANIKO_IMAGE`, l. 701-749 pipeline candidat, l. 1408-1423 `render_infra_check_pipeline`) ;
  - `code/mca_controller.py` (l. 83 et 2372-2454 `scan_production`, l. 2681-2770 surveillance de l'âge OSV de Renovate) ;
  - `code/mca/workers/run_repair.py` (l. 199-204 installation dans le worker IA) ;
  - `code/gitops/infra-gitops/argocd-apps/templates/` (`woodpecker-app.yaml`, `woodpecker-mca-agent-app.yaml`, `sonarqube-app.yaml`, `governance-app.yaml`) ;
  - `code/gitops/infra-gitops/mca/governance/templates/networkpolicies.yaml` (`repair-internet-egress`, `ci-egress`) ;
  - `bin/mca-init-day0-kiac_mca.sh` (l. 3823-3856 `render_renovate_config`, l. 5486-5488 sonde Internet de `--verify`) ;
  - `code/mca/tools/diagnostic_helper.py` (l. 1076-1120 sondes `reseau-mcs-npm` et `reseau-mcs-osv`).
- Étude existante sur les gestionnaires d'artefacts : `MCA-368`, `research.md` et `design.md` (NORA, Verdaccio, Pulp, Nexus, Forgejo Packages).
- Documentation officielle des outils embarqués :
  - OSV-Scanner v2 (`--offline`, `OSV_SCANNER_LOCAL_DB_CACHE_DIRECTORY`, sous-dossier `osv-scalibr/<Ecosystem>/all.zip` à partir de v2.5.1) : https://google.github.io/osv-scanner/usage/offline-mode/
  - Seau public des bases OSV par écosystème (`npm/all.zip`) : https://osv-vulnerabilities.storage.googleapis.com/npm/all.zip
  - Renovate self-hosted en environnement déconnecté (`npmrc`, `registryUrls`, `fetchChangeLogs: "off"`, `OSV_OFFLINE_DISABLE_DOWNLOAD`) : https://docs.renovatebot.com/self-hosted-configuration/
  - Kaniko (`osscontainertools/kaniko`, `--registry-mirror`, `--registry-map`, `--skip-default-registry-fallback`) : https://github.com/osscontainertools/kaniko
  - NORA (`nora mirror npm --lockfile`, `NORA_NPM_SERVE_STALE`, `NORA_NPM_REVALIDATE`) : https://getnora.dev/
  - Verdaccio (mode hors ligne et repli sur cache local) : https://verdaccio.org/docs/configuration/
