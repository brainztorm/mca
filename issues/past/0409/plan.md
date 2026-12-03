# Plan et spécifications d'implémentation (v2) — Séparation du projet MCA (MCA-408)

Ce document est la **version 2 exécutable** des spécifications de création du projet autonome **MCA** (Maintien en Condition Opérationnelle et de Sécurité des applications, 100 % Go, mono-plateforme avec Argo CD, hors MCA GitOps multi-plateforme) à partir de MCA. Il intègre les **16 décisions tranchées** dans `design.md` et l'ensemble des corrections vérifiées des deux revues de `reviews.md` (défauts B1–B9, écarts E1–E11, déductions DD1–DD11 et les 4 corrections Codex). Le découpage opérationnel, les prompts prêts à coller et les contrôles de supervision figurent dans `supervision.md`.

> **État de cette version (v2)** : **prête pour exécution** après accord explicite de l'utilisateur (tous les arbitrages 1 à 16 sont clos ; aucune ambiguïté laissée à l'agent d'exécution).

> **Garde-fou absolu (`AGENTS.md` règles n° 1 à n° 3)** : ce plan reste une spécification tant que l'utilisateur n'a pas donné son accord explicite d'exécution et validé les prérequis L0. Le dépôt MCA (`/Users/fire/code/projects/arm/mca`, `https://github.com/brainztorm/mca`) et le cluster `mca-cluster` ne sont **jamais modifiés** par cette exécution.

---

## 1. Conventions cibles et table de vérité unique de MCA

### 1.1 Synthèse normative des 16 décisions et corrections retenues

| # | Décision / correction | Effet normatif obligatoire dans ce plan |
|---|---|---|
| **1.2 + DD9** | Argo CD mono-plateforme (`apps-gitops` + `infra-gitops` local) | Conserver `apps-gitops`, `infra-gitops`, `platform-values` et `infra-check` en mono-plateforme ; renommer le chart `governance` en **`services`** (`code/gitops/infra-gitops/mca/services`, application `mca-services`, valeurs `services.*`) ; retirer toute la **Couche 3** (master/slave, LAN 2 Mac, `mca-lan`, tunnels SSH, `fleet`, `witness.yaml`, `lan.yaml`, `ScreenChoisirMaster`). |
| **2.1 + 9 + B2** | Code MCA 100 % Go, périmètre CI + test d'isolation ; C-124 MCA-389 conservé | Zéro fichier suivi `.py`, `.sh` ou `.rb` dans MCA ; création du binaire Go `mca-ci-step` (11 sous-commandes CI contrat E1 + 12e sous-commande `netpol-probe` pour B2) et de l'image `local/mca-ci-tools` (avec `git`, `ca-certificates`, `helm` et `/bin/sh` d'Alpine ; zéro `bash`, `curl`, `jq`) ; conservation des commandes `sh -c` déjà tranchées par MCA-389 (C-124 dans `mca-controller` qui garde `wget`, lancements 1 ligne d'outils tiers, gestes système `chown`/`fstrim`/`sudo`/`nsenter`) ; outils tiers non-Go encapsulés dans leurs conteneurs et documentés (OpenHands 1.53.0 Python 3.12, Renovate 44.264.1 Node.js, Playwright 1.64.0 + `@playwright/mcp` 0.0.83 Node.js, SonarQube + `sonar-scanner-cli` Java/Node.js). |
| **3.1 + B3 + B9 + DD3** | Console Go V1 sans page Tests ni mécanique de démonstration | Conserver `mca-console` (Accueil, Commandes, Manuel, Tickets), `demo-app` et `mca-check` ; supprimer la page Tests, les recettes Python/Bash, les 8 paquets gelés, le banc Python↔Go, la retenue de démonstration (`POST /api/admin/demo-hold`, `DemoHold`), le mode « EN TEST » et le mode accéléré (`pace`), **tout en conservant la Pause** (`platform_pause`). |
| **4.1 + 10.3 + 12.1 + 14.2 + 16.2 + DD4** | Suivi `issues/` trié, préfixe unique `MCA-n`, `issues/past/` conservé et réécrit | Retirer 15 tickets ouverts hors périmètre (13 Couche 3/recette + `0402` par 12.1 + `0237` par DD4), fusionner `0123`+`0406` en Go, conserver 21 tickets ouverts MCO/MCS et 343 tickets fermés dans `issues/past/` (29 fiches MCA GitOps/doublons retirées, 2 relations formelles `0361`/`0366` converties en mention texte), remplacer **`MCA-n` → `MCA-n`** dans tous les tickets (`present/`, `future/`, `past/`), créer **`MCA-409`** (lot L1, DD6) et **`MCA-410`** (preuve réelle UI navigateur + IA, 14.2). |
| **5.1 + 7.1 + 8.1 + E4 + E5 + DD8** | Renommage complet `mca`/`MCA`, `*.mca.local`, retrait `legacy/` et `.zed/` | Renommer tout le code, les manifestes, `code/demo-app/` (`.gitignore`, `.dockerignore`, `playwright.config.js`, `contract.yaml`, `package.json`, `app.js`), la documentation vivante, les règles, les skills et les 308 messages `bin/*.sh` (B8) ; retirer `legacy/` (8.1) et `.zed/` (DD8) ; options CLI en anglais uniquement (DD4). |
| **6.1 + 11.1 + 15.1** | Chantier local, puis historique Git neuf sur `brainztorm/mca` | Lots **L1 à L7c** exécutés **100 % en local** dans `/Users/fire/code/projects/arm/mca` sur la branche `mca-409-separation` (remote `origin` supprimé dès L1 : zéro push vers MCA et zéro historique MCA sur GitHub ; tickets et règles sur cette branche selon 11.1). Au lot **L8** après accord explicite : branche orpheline `main`, commit racine unique `MCA-409 : initialiser le projet MCA en Go`, puis publication sur `https://github.com/brainztorm/mca`. |
| **12.1** | Une seule plateforme MCA par Mac | Retirer `--init-clone`, le paquet `code/internal/platform/fastenv/`, les appels `loadFastEnv` / `.local/fast.env` et le ticket `0402` du suivi MCA (la cohabitation MCA + MCA sur le même Mac est garantie par 5.1 + 7.1). |
| **13.2** | Commande Go automatique de PR de régression (`test-pr`) | Ajouter `mca-platform projects test-pr <projet> [--yes] [--json]` dans `code/internal/platform/projects/` pour déclencher automatiquement et sans afficher aucun secret la PR de régression de preuve/non-régression de la réparation IA sur un projet déclaré. |
| **14.2** | Qualification chaîne standard + ticket `MCA-410` | Qualifier la chaîne standard livrée par défaut de `demo-app` (bloc `ui` commenté) et créer `MCA-410` dans `issues/future/0410/` de MCA pour la preuve réelle Playwright + inspection IA. |
| **DD1, DD2, Codex 1–3** | Qualité, hors ligne, cohabitation en lecture seule | `golangci-lint` installé sur `MacStudio2` en L0 sur accord utilisateur et ajouté à `config/Brewfile` avec `go` (DD1/DD5) ; cache Go copié par clone APFS `cp -cR` (DD2) ; **jamais** de `--verify` sur MCA (relevés strictement en lecture seule avant/après L7b, Codex 1) ; séparation compilation hors ligne 3 cibles / construction images `linux/arm64` / cache `offline-images` (Codex 2) ; vérification delta du stock de tickets au clonage (B4/DD10/Codex 3). |

### 1.2 Table de correspondance MCA → MCA

| Élément | Valeur MCA (intacte dans `mca/`) | Valeur cible MCA (dans `mca/`) |
|---|---|---|
| Dossier local | `/Users/fire/code/projects/arm/mca` | `/Users/fire/code/projects/arm/mca` |
| Dépôt distant final (`origin`, lot L8) | `https://github.com/brainztorm/mca.git` | `https://github.com/brainztorm/mca.git` *(aucun remote pendant L1–L7c)* |
| Branche de chantier local (L1–L7c) | *(aucune modification dans MCA)* | `mca-409-separation` (locale uniquement), puis branche orpheline `main` au lot L8 |
| Module Go (`code/go.mod`) | `github.com/brainztorm/mca/code` | `github.com/brainztorm/mca/code` |
| Dossier des binaires compilés | `.local/bin/mca-go/<os>-<arch>/` | `.local/bin/mca/<os>-<arch>/` |
| Cluster kiac | `mca-cluster` | `mca-cluster` |
| Contexte `kubectl` | `mca-cluster-context` | `mca-cluster-context` |
| Cache `kubectl` | `/tmp/mca-kubecache` | `/tmp/mca-kubecache` |
| Adresses web & registre | `forgejo.local`, `woodpecker.local`, `sonarqube.local`, `argocd.local` | `forgejo.mca.local`, `woodpecker.mca.local`, `sonarqube.mca.local`, `argocd.mca.local` |
| Espaces de noms Kubernetes | `mca-system`, `mca-workers`, `mca-ci` | `mca-system`, `mca-workers`, `mca-ci` |
| Configuration principale | `config/mca.env`, `config/mca.secrets.env.example` | `config/mca.env`, `config/mca.secrets.env.example` |
| État plateforme | `.local/state/mca-etat.json` (`MCA_ETAT_FICHIER`) | `.local/state/mca-state.json` (`MCA_STATE_FILE`) |
| Variables d'environnement | `MCA_*` | `MCA_*` |
| Dépôt/dossier infra interne (DD9) | `code/gitops/infra-gitops/mca/governance` (`mca-root`, `mca-governance`) | `code/gitops/infra-gitops/mca/services` (`mca-root`, `mca-services`, valeurs `services.*`) |
| Service interne contrôleur | `http://mca-controller.mca-system.svc.cluster.local:8000` | `http://mca-controller.mca-system.svc.cluster.local:8000` |
| Répertoire de travail CI | `.mca/` | `.mca/` |
| En-têtes HTTP preuves | `X-Mca-Repo`, `X-Mca-Pr`, `X-Mca-Pipeline`, `X-Mca-Sha` | `X-Mca-Repo`, `X-Mca-Pr`, `X-Mca-Pipeline`, `X-Mca-Sha` |
| Label agent Woodpecker | `mca: "true"` | `mca: "true"` |
| Secret jeton CI Woodpecker | `mca_api_token` | `mca_api_token` |
| Statut Forgejo & labels PR | `mca/validated`, `mca-*` | `mca/validated`, `mca-*` |
| Porte de qualité SonarQube | `MCA` | `MCA` |
| Label OCI d'empreinte source | `org.mca.src-hash` | `org.mca.src-hash` |
| Racine fermée (`PROJECT_RULES.md`) | `README.md`, `AGENTS.md`, `PROJECT_RULES.md`, `bin/`, `code/`, `config/`, `issues/`, `docs/`, `legacy/`, `.claude/`, `.local/`, `.git/`, `.gitignore`, `.shellcheckrc`, `.zed/` | `README.md`, `AGENTS.md`, `PROJECT_RULES.md`, `code/`, `config/`, `issues/`, `docs/`, `.claude/`, `.local/`, `.git/`, `.gitignore` *(sans `bin/`, `.shellcheckrc`, `.zed/`, ni `legacy/` au départ)* |
| Préfixe tickets & branches (10.3) | `MCA-n`, branche `mca-<n>-<sujet>` | `MCA-n` partout (y compris hérités ≤ 408), branche `mca-<n>-<sujet>` |

### 1.3 Table de correspondance des messages `bin/*.sh` → commandes Go MCA (B8)

Toute mention de `bin/*.sh` dans les 60 fichiers Go hors tests (308 occurrences) et leurs tests doit être convertie selon cette table exacte :

| Ancienne commande MCA (`bin/*.sh`) | Commande cible MCA (Go) |
|---|---|
| `bin/setup_mca.sh` | `mca-platform setup` |
| `bin/offline_images_download_script_kiac_mca.sh` | `mca-platform offline-images` |
| `bin/mca-init-day0-kiac_mca.sh` | `mca-platform day0` |
| `bin/platform_mca.sh` | `mca-platform platform` |
| `bin/hosts_mca.sh` | `mca-platform hosts` |
| `bin/dump.sh` | `mca-platform dump` |
| `bin/restore.sh` | `mca-platform restore` |
| `bin/reset_mca.sh` | `mca-platform reset` |
| `bin/teardown_mca.sh` | `mca-platform teardown` |
| `bin/console_mca.sh` | `mca-console` |
| `bin/check_all.sh` | `mca-check --all` |
| `bin/acceptance_mca.sh project status` / `remove` | `mca-platform projects status` / `remove-declared` |
| `bin/acceptance_mca.sh quit`, `bin/pace_mca.sh`, `bin/switch_mca.sh` | **supprimés** (messages retirés avec la mécanique de démonstration et la Couche 3) |

### 1.4 Inventaire exact des 15 binaires Go et 8 images locales de MCA

Les **15 binaires Go** compilés hors ligne (`GOPROXY=off`) pour `darwin/arm64`, `linux/arm64` et `linux/amd64` :
1. `mca-build` · 2. `mca-check` · 3. `mca-ci-step` *(nouveau)* · 4. `mca-console` · 5. `mca-controller` · 6. `mca-llm-preflight` · 7. `mca-netpol-gate` · 8. `mca-osv-refresh` · 9. `mca-platform` (`setup`, `offline-images`, `day0`, `platform`, `projects` [`status`, `remove-declared`, `test-pr`], `hosts`, `dump`, `restore`, `reset`, `teardown`) · 10. `mca-restore` · 11. `mca-sonar-gate` · 12. `mca-tools` (`check-project-rules`, `diagnostic-helper`, `etat-format`) · 13. `mca-ui-test` · 14. `mca-worker-repair` · 15. `mca-worker-ui`.

Les **8 images locales** (`linux/arm64` construites sur MacStudio2 ; 7 Go + 1 outil tiers) :

| # | Rôle | Référence locale | Dockerfile | Binaires Go embarqués | Outils tiers encapsulés |
|---|---|---|---|---|---|
| 1 | `controller` | `local/mca-controller` | `code/cmd/mca-controller/Dockerfile` | `mca-controller`, `mca-netpol-gate`, `mca-sonar-gate` | `git`, `ca-certificates`, `wget` *(conservé pour C-124, question 9)* (Alpine 3.19.1) |
| 2 | `restore` | `local/mca-restore` | `code/cmd/mca-restore/Dockerfile` | `mca-restore` | `ca-certificates` (Alpine 3.19.1) |
| 3 | `renovate` | `local/mca-renovate` | `code/cmd/mca-osv-refresh/Dockerfile` | `mca-osv-refresh` | `ghcr.io/renovatebot/renovate:44.264.1` (Node.js) |
| 4 | `sonar-gate` | `local/mca-sonar-gate` | `code/cmd/mca-sonar-gate/Dockerfile` | `mca-sonar-gate` | `ca-certificates` (Alpine 3.19.1) |
| 5 | `ci-tools` | `local/mca-ci-tools` | `code/cmd/mca-ci-step/Dockerfile` | `mca-ci-step` | `git`, `ca-certificates`, `helm` (`infra-check`) et `/bin/sh` d'Alpine ; **zéro `bash`, `curl`, `jq`** |
| 6 | `repair-node` | `local/mca-worker-repair` | `code/cmd/mca-worker-repair/Dockerfile` | `mca-worker-repair`, `mca-llm-preflight`, `mca-netpol-gate` | OpenHands `1.53.0` (Python 3.12), Node.js `20.12.2` |
| 7 | `ui-runner` | `local/mca-worker-ui` | `code/cmd/mca-worker-ui/Dockerfile` | `mca-worker-ui`, `mca-worker-repair`, `mca-ui-test`, `mca-llm-preflight`, `mca-netpol-gate` | Playwright `1.64.0` + `@playwright/mcp` `0.0.83` (Node.js + `mca-browser-check.js`), OpenHands `1.53.0` (Python 3.12) |
| 8 | `sonar-scanner` | `local/sonar-scanner-cli` | `code/images/Dockerfile.sonar-scanner` | *(aucun)* | `sonar-scanner-cli` (Java + Node.js) — construit par `mca-platform offline-images` |

---

## 2. Vue d'ensemble des 11 lots d'exécution (L1–L7c) + prérequis (L0) et publication (L8)

Tous les lots **L1 à L7c** s'exécutent **strictement dans l'ordre**, un lot à la fois, **en local** dans `/Users/fire/code/projects/arm/mca` sur la branche `mca-409-separation` (aucun remote `origin` avant L8). Chaque lot est vérifié par le superviseur dans `/tmp/mca-supervision` avant de confier le suivant.

| Lot | Objet principal | Gestes utilisateur | Critère de sortie objectif |
|---|---|---|---|
| **L0** | Prérequis sur `MacStudio2` : installation de `golangci-lint` (accord DD1), ouverture du dossier `/Users/fire/code/projects/arm/mca`, création du dépôt privé vide `https://github.com/brainztorm/mca` (requis au plus tard avant L8), vérification du stock MCA | Accords + création dépôt privé vide | `which golangci-lint` présent, `test ! -e /Users/fire/code/projects/arm/mca`, stock MCA relevé |
| **L1** | Clonage local de MCA, suppression immédiate de `origin` (15.1), branche `mca-409-separation`, création `MCA-409` avec `plan.md` + `supervision.md` v2 (DD6), copie APFS `.local/go-cache` (DD2), purge Python/Bash/Ruby/`legacy/`/`.zed/`/Couche 3/paquets gelés/`fastenv`, renommage `go.mod` et `code/cmd/mca-*` | Aucun *(si L0 validé)* | `git remote -v` vide, branche `mca-409-separation`, `MCA-409` présent, 0 `.py`/`.sh`/`.rb` suivi, 0 `bin/`/`legacy/`/`.zed/`/`fastenv/` |
| **L2** | `mca-ci-step` (contrat E1 complet + `netpol-probe` B2) et `Dockerfile`, suppression `prelude.go`, réécriture `pipelines.go`, renommage `mca` du cœur, retrait `DemoHold` (B9, Pause conservée) | Aucun | Paquets cœur + `internal/cistep` + `cmd/mca-ci-step` passent `go vet` et `go test -race` |
| **L3a** | Plateforme `day0` et `ops` : retrait Couche 3, `--init-clone`/`fastenv` (12.1), mode « EN TEST » et mode accéléré (B9) ; `RenderNetpolTestJob` sur `mca-ci-step netpol-probe` (B2) ; conversion des 308 mentions `bin/*.sh` (B8) ; options CLI anglaises (DD4) ; C-124 `sh -c` MCA-389 conservé (question 9) | Aucun | `internal/platform/day0/...`, `internal/platform/ops/...`, `internal/platform/hostsfile/...` passent `go vet` et `go test -race` |
| **L3b** | Manifestes `code/gitops/` (`mca/services` DD9, suppression `renovate-osv-script` et `apply_gate.py`, `*.mca.local`), `config/` (`mca.env`, `Brewfile` avec `go` + `golangci-lint`), `code/demo-app/` (E4), `mca-build`, `mca-tools`, et `code/internal/platform/projects/` (`status`, `remove-declared`, **`test-pr`** 13.2) | Aucun | `cmd/mca-platform`, `cmd/mca-build`, `cmd/mca-tools`, `internal/platform/projects` passent `go vet` et `go test -race` ; `helm template` vert sur `infra-gitops` |
| **L4a** | Scission complète de `mca-console` (B3) : relocalisation explicite des 39 symboles partagés, retrait des 7 fichiers page Tests/LAN et de `ScreenChoisirMaster`, réécriture `code/internal/console/commands.toml` 100 % Go, options anglaises | Aucun | `internal/console/...` et `cmd/mca-console` passent `go vet` et `go test -race` ; zéro mention `bin/*.sh` |
| **L4b** | `mca-check` 100 % Go (retrait `yaml-relay` B7 et `FrozenGoPackages`), `check-project-rules` adapté MCA (préfixe unique `MCA-n` 10.3, racine fermée sans `bin/`/`.shellcheckrc`/`.zed/`, interdiction `.py`/`.sh`/`.rb` suivis), suppression de **toutes** les exclusions de `code/.golangci.yml` | Aucun | `go vet ./...`, `go test -race -count=1 ./...` et `golangci-lint run ./...` **100 % verts** sur tout `code/` |
| **L5** | Tri des tickets (`issues/`) selon 4.1 + 10.3 + 12.1 + 14.2 + 16.2 + DD4 : 15 ouverts retirés (`0402` et `0237` inclus), fusion `0123`+`0406` en Go, 29 fermés retirés + 2 relations converties (`0361`, `0366`), remplacement `MCA-n` → `MCA-n` dans tous les tickets (`present/`, `future/`, `past/`), création de `MCA-410` (preuve UI 14.2) | Aucun | `mca-tools check-project-rules --root /Users/fire/code/projects/arm/mca` → `RÈGLES DU PROJET : CONFORMES` |
| **L6** | Renommage complet de la documentation vivante, règles et skills (`README.md`, `AGENTS.md` < 200 lignes / < 15 Ko, `PROJECT_RULES.md`, `docs/**`, `.claude/**`), alignement `all-commands.md` et `controller.md`, audit `grep` résiduel | Aucun | `mca-check --all` → `TOUS LES CONTRÔLES SONT VERTS` ; audit `grep` résiduel propre |
| **L7a** | Fabrication sans cluster (Codex 2) : (1) compilation croisée hors ligne (`GOPROXY=off`, 15 binaires × 3 cibles), (2) construction des 7 images Go `linux/arm64` (prérequis réseau annoncé), (3) `mca-platform setup --check` et `mca-platform offline-images` + `--check` | Aucun | `MANIFEST.sha256` vérifié, 7 `*-image.ref` + `local/sonar-scanner-cli` vérifiés, `setup --check` GO |
| **L7b** | Préflight disque (≥ 100 Gio libres), relevés **en lecture seule** de MCA avant (Codex 1), installation cluster neuf `mca-cluster` (`mca-platform day0`, `/etc/hosts` `*.mca.local`, `--finalize`, `--verify` EXIT=0), relevés en lecture seule de MCA après, `mca-console --verify` EXIT=0 | Mot de passe Mac (`/etc/hosts`), jeton Woodpecker (`--finalize`) | `day0 --verify` EXIT=0, `mca-console --verify` EXIT=0, MCA intact en lecture seule |
| **L7c** | Preuve MCO/MCS réelle sur `demo-app` : passage PR sécurité Renovate → `mca-platform projects test-pr demo-app --yes` (13.2) → réparation IA (`mca-worker-repair`) → pipeline complet `mca-ci-step` → fusion fast-forward → promotion même digest en prod (`demo-app-prod`) → `mca-check --all` final vert | Aucun *(automatique grâce à 13.2)* | Preuves réelles (`MacStudio2`, `mca-cluster`, commit, PR, digest) consignées dans `MCA-409`, `mca-check --all` vert |
| **L8** | Publication initiale propre sur GitHub (15.1) : clôture `MCA-409`, création branche orpheline `main` portant l'arbre final validé en un unique commit initial MCA 100 % Go, suppression des branches locales de chantier, rattachement `origin` = `https://github.com/brainztorm/mca.git`, proposition du `git push -u origin main` | Accord explicite final de publication GitHub | `git log --oneline` = 1 seul commit MCA Go, `git branch -a` = `main` seul, `git remote -v` = `brainztorm/mca.git` |

---

## 3. Spécifications techniques détaillées par lot

### 3.0 Lot L0 — Prérequis avant tout lancement

1. **Accord utilisateur sur l'installation de `golangci-lint` (`MacStudio2`)** (B1 / DD1) : exécuter `brew install golangci-lint` puis relever `golangci-lint --version` (version reportée dans `config/Brewfile` au lot L3b).
2. **Dossier cible et dépôt GitHub** : l'utilisateur autorise explicitement les opérations dans `/Users/fire/code/projects/arm/mca` (actuellement inexistant : `test ! -e /Users/fire/code/projects/arm/mca`) et crée le dépôt privé **vide** `https://github.com/brainztorm/mca` (sans README ni licence, nécessaire au plus tard avant L8).
3. **Contrôle du stock de tickets de MCA** (B4 / DD10 / Codex 3) : avant L1, relever `git -C /Users/fire/code/projects/arm/mca rev-parse --short HEAD`, le plus grand numéro dans `issues/` (référence : `408`) et les décomptes (`present/` = 4, `future/` = 32, `past/` = 372). Tout commit purement éditorial sur MCA-408 est consigné sans bloquer ; si un ticket a été ajouté, déplacé ou changé de destination, ou si le numéro 409 est occupé, suspendre et soumettre le delta à l'utilisateur.

---

### 3.1 Lot L1 — Clonage local, coupure d'origine, `MCA-409`, cache Go et purge initiale

1. **Cloner localement et supprimer immédiatement `origin` (décision 15.1)** :
   - `git clone /Users/fire/code/projects/arm/mca /Users/fire/code/projects/arm/mca`
   - `git -C /Users/fire/code/projects/arm/mca remote remove origin`
   - Vérifier `git -C /Users/fire/code/projects/arm/mca remote -v` → **vide** (aucune poussée possible vers `brainztorm/mca`, et aucun historique MCA ne sera jamais poussé sur `brainztorm/mca`).
   - `git -C /Users/fire/code/projects/arm/mca switch -c mca-409-separation`
2. **Créer le ticket fondateur `MCA-409` dès le premier commit (DD6, sur la branche selon 11.1)** :
   - Créer `issues/present/0409/issue.md` (`title: Initialiser et qualifier le projet MCA en Go mono-plateforme`, `labels: [enhancement, in progress]`, cases d'acceptation couvrant L1 à L8), `comments.md` (première entrée notant le commit source de MCA et le contrôle du stock de tickets), et y copier `plan.md` v2 et `supervision.md` v2 depuis MCA-408 afin que MCA se suffise à lui-même et qu'aucun relevé utile à une reprise ne vive uniquement dans `/tmp` (MCA-361).
3. **Préparer le cache modules Go hors ligne par clone APFS (DD2)** :
   - `mkdir -p /Users/fire/code/projects/arm/mca/.local`
   - `cp -cR /Users/fire/code/projects/arm/mca/.local/go-cache /Users/fire/code/projects/arm/mca/.local/go-cache`
   - *(Note : si un nettoyage du cache est nécessaire un jour, faire `chmod -R u+w .local/go-cache` avant `rm -rf`.)*
4. **Purger l'ensemble du code Python, Bash, Ruby, `legacy/`, `.zed/`, `fastenv` et Couche 3 (`git rm -rf`)** :
   - Déplacer d'abord `code/mca/console/commandes.toml` vers `code/internal/console/commands.toml` (réécrit au lot L4a).
   - Supprimer :
     - `bin/`, `legacy/` (8.1), `.shellcheckrc`, `.zed/` (DD8 / E5)
     - `code/mca_controller.py`, `code/mca_core.py`, `code/forgejo_restore.py`, `code/mca/`
     - `code/tests/`
     - `code/images/Dockerfile.controller`, `code/images/Dockerfile.repair-node`, `code/images/Dockerfile.ui-runner`, `code/images/Dockerfile.ci-tools`, `code/images/mca-browser-install.sh`, `code/images/locks/controller.pip.txt`
     - `config/requirements-console.txt`
     - Commandes Go retirées : `code/cmd/mca-contract-bench`, `code/cmd/mca-core`, `code/cmd/mca-depprobe`, `code/cmd/mca-acceptance`
     - Paquets Go retirés (gelés / banc / Couche 3 / multi-plateforme local 12.1) : `code/internal/contractbench`, `code/internal/pyjson`, `code/internal/pyval`, `code/internal/pycompat`, `code/internal/acceptance/gitops`, `code/internal/acceptance/uiproof`, `code/internal/platform/fastenv`, `code/internal/tools/cartedestests`, `code/internal/tools/lancercontroles`, `code/internal/tools/gitopsimages`, `code/internal/tools/gitopstoken`, `code/internal/tools/governancediff`, `code/internal/tools/lanmacs`, `code/internal/tools/platformfleet`, `code/internal/tools/uicandidate`, `code/internal/tools/uitimeout`
   - Renommer `code/images/mca-browser-check.js` → `code/images/mca-browser-check.js`.
5. **Renommer le module Go et les 14 dossiers `code/cmd/mca-*` → `code/cmd/mca-*`** :
   - `code/go.mod` : `module github.com/brainztorm/mca/code`.
   - Remplacer tous les imports `github.com/brainztorm/mca/code` → `github.com/brainztorm/mca/code` dans tout `code/**/*.go`.
   - `git mv` des 14 dossiers `code/cmd/mca-*` restants vers `code/cmd/mca-*`.
6. **Commits locaux sur `mca-409-separation`** : commits atomiques ≤ 72 car. (`MCA-409 : ...`), le dernier marqué `WIP, non validé` puisque la compilation globale s'achève en L4b.

---

### 3.2 Lot L2 — `mca-ci-step` (contrat E1 + `netpol-probe` B2), pipelines CI et cœur MCA

#### 1. Spécification exacte de `code/cmd/mca-ci-step` et `code/internal/cistep`
Variables lues : `MCA_URL` (défaut `http://mca-controller.mca-system.svc.cluster.local:8000`), `MCA_TOKEN`, `CI_REPO`, `CI_COMMIT_SHA`, `CI_COMMIT_PULL_REQUEST`, `CI_PIPELINE_NUMBER`, `CI_PIPELINE_STATUS`, `CI_WORKSPACE`. Dossier de travail `.mca` créé en mode `0777`.

Contrat exact des **12 sous-commandes** (intégrant tous les constats **E1** et **B2** de `reviews.md`) :
1. `call <endpoint>` : POST JSON `{repo, sha, pr, pipeline, status}` (`pr` entier, `0` si vide ; `pipeline` entier) vers `$MCA_URL<endpoint>`. Jusqu'à **4 envois** (1 + 3 reprises espacées) sur erreur réseau et sur `408, 429, 500, 502, 503, 504`, timeout 180 s par appel. Écrit `.mca/resp.json` et l'affiche sur stdout. Codes : `2xx → 0`, `4xx → 1`, autre → `70`.
2. `security-gate` : lit `.mca/osv.rc` (défaut `127`) et `.mca/osv.json` (absent ou vide → corps `null`), POST vers `/api/candidate/security-gate?repo=...&pr=...&sha=...&pipeline=...&osv_rc=...` (jusqu'à 4 envois sur erreur réseau/transitoire, timeout 120 s). Codes : `2xx → 0`, `409 → 1`, `422 → 3`, autre → `70`.
3. `security-reference` : même lecture `.mca/osv.rc` + `.mca/osv.json`, POST vers `/api/reference/security?repo=...&sha=...&pipeline=...&osv_rc=...` (jusqu'à 4 envois : **toute réponse HTTP non-2xx et erreur réseau est réessayée**, timeout 120 s). Échec final : `1` pour `4xx`, `70` sinon.
4. `quality-gate` : lit `.mca/sonar.rc` (défaut `127`) et extrait la première ligne `ceTaskId=...` de `.mca/report-task.txt`, POST vers `/api/candidate/quality-gate?repo=...&pr=...&sha=...&pipeline=...&scan_rc=...&ce_task=...` (**aucune reprise**, timeout 330 s). Écrit `.mca/sonar.json` et l'affiche. Codes : `2xx → 0`, `409 → 1`, `422 → 3`, autre → `70`.
5. `preview-request` : lit `.mca/image.digest`, POST JSON `{repo, sha, pr, pipeline, status, digest}` vers `/api/preview`. Boucle jusqu'à `120` tentatives espacées de `10 s` (timeout `180 s` par appel) sur `HTTP 202`, **toute réponse 5xx** et toute erreur réseau ; `4xx → 1`, épuisement → `70` ; en succès écrit `.url` dans `.mca/preview.url` et `.preview_id` dans `.mca/preview.id`.
6. `preview-ready --loops N` : lit `.mca/image.digest` et `.mca/preview.id`, boucle `N` fois espacées de `5 s` (timeout `30 s` par appel) en GET `/api/preview/<id>/status?digest=<digest>`, écrit `.mca/ready.json`. Codes : `200 → 0`, `409 → 1`, épuisement → `70` avec message `délai de readiness dépassé`.
7. `ui-agent-request` : `call /api/ui-agent` avec `digest` (`.mca/image.digest`) et `url` (`.mca/preview.url`), extrait `.job` ; si non vide et non `null`, poll GET `/api/ui-agent/<job>` jusqu'à `180` tentatives espacées de `10 s` (timeout `60 s` par appel) : `200 → 0`, `409 → 1`, `422` (`verdict == "infra"` → `70`, sinon `3`), autres réponses/erreurs réseau → nouvel essai jusqu'à épuisement (`70`).
8. `publish-evidence` : crée `.mca/evidence.tgz` en Go pur (`archive/tar` + `compress/gzip`, en excluant `evidence.tgz` lui-même), puis POST binaire vers `/api/evidence` (sans `Content-Type` imposé, en-têtes `X-Mca-Repo`, `X-Mca-Pr`, `X-Mca-Pipeline`, `X-Mca-Sha`, jusqu'à 4 envois en réessayant toute erreur HTTP/réseau, timeout 300 s). Échec final : `1` pour `4xx`, `70` sinon.
9. `infra-check` : vérifie `helm version --short`, lance `helm template mca-root argocd-apps --set services.repoURL=http://forgejo.mca.local/ci-admin/infra-gitops.git --set services.revision=main --set platformValues.repoURL=http://forgejo.mca.local/ci-admin/platform-values.git`, écrit un `platform-values.yaml` synthétique mono-plateforme dans `os.TempDir()` contenant les valeurs synthétiques `platformName`, `omlxBaseUrl`, `omlxAllowCidr`, `nodeNet`, `gatewayNs` (sans `witness.yaml`), lance `helm template mca-services mca/services -f mca/services/values.yaml -f mca/services/values-published.yaml -f <tmp>`, vérifie les deux sorties non vides, affiche `infra-check : les deux graphiques se rendent`.
10. `apps-gitops-validate` : tourne désormais dans `local/mca-ci-tools` ; vérifie la présence de `bases`, `production`, `previews`, scanne les `.yaml` (interdit `:latest` et placeholders `{{MAJUSCULES}}`), avertit si un `kustomization.yaml` de `previews/` ou `production/` n'a pas `digest: sha256:`.
11. `noop` : affiche `push hors branche principale : la validation MCA se fait sur la pull request` et sort `0`.
12. `netpol-probe` *(correctif obligatoire B2)* : sonde HTTP/HTTPS (timeout 5 s par cible, TLS `InsecureSkipVerify: true` pour `apiserver`, sans proxy) sur les 5 cibles `apiserver` (`https://kubernetes.default.svc`), `forgejo` (`http://forgejo-http.forgejo.svc.cluster.local:3000`), `argocd` (`http://argocd-server.argocd.svc.cluster.local`), `woodpecker` (`http://woodpecker-server.woodpecker.svc.cluster.local`), `controller-health` (`http://mca-controller.mca-system.svc.cluster.local:8000/healthz`), imprime `REACHABLE <nom>` ou `BLOCKED <nom>` pour chacune, puis vérifie l'existence de `/var/run/secrets/kubernetes.io/serviceaccount/token` et imprime `TOKEN-MOUNTED` ou `NO-TOKEN` ; sort `0`.

`code/cmd/mca-ci-step/Dockerfile` :
```dockerfile
FROM docker.io/library/alpine:3.19.1
RUN apk add --no-cache git ca-certificates helm
COPY mca-ci-step /usr/local/bin/mca-ci-step
RUN chmod 0755 /usr/local/bin/mca-ci-step
ENTRYPOINT ["/usr/local/bin/mca-ci-step"]
```
*(Les étapes Woodpecker passent toujours par `/bin/sh` fourni par Alpine ; zéro `bash`, `curl`, `jq`.)*

#### 2. Pipelines, cœur MCA et retrait de la retenue de démonstration (B9 / DD3)
- Supprimer `code/internal/core/prelude.go` et réécrire `code/internal/core/pipelines.go` sur `mca-ci-step` (`MCA_URL`, `MCA_TOKEN`, `mca_api_token`, `.mca/`, `sonarqube.mca.local`, `mca: "true"`).
- Renommer `mca` / `MCA` → `mca` / `MCA` dans `internal/core`, `internal/controller`, `internal/store`, `internal/worker`, `internal/openhands`, `internal/llmpreflight`, `internal/uitest`, `internal/osvrefresh`, `internal/sonargate`, `internal/restore` et leurs `cmd/mca-*` + `Dockerfile` (en **conservant `wget`** dans `code/cmd/mca-controller/Dockerfile` pour C-124, question 9).
- **Retirer `DemoHold` du contrôleur** (B9) : supprimer la route `POST /api/admin/demo-hold`, le champ `DemoHold` et ses branches dans `reconcile.go`, `promote.go`, `candidate_result.go`, `workers.go`, `surveillance.go` et leurs tests ; **conserver intégralement la Pause** (`platform_pause` / `POST /api/admin/pause`).
- Vérifier `go vet` et `go test -race -count=1` sur tous ces paquets + audit `grep` anti-Python/Bash sur ces dossiers.

---

### 3.3 Lot L3a — Plateforme mono-plateforme (`day0`, `ops`, `hostsfile`)

1. **Retrait Couche 3 dans `code/internal/platform/day0/`** :
   - Supprimer les 19 fichiers de la Couche 3 (`governance.go`, `governance_ext.go`, `governance_runtime.go`, `governance_align_cache.go`, `governance_align_tunnel.go`, `hosts_lan.go`, `python_test_guard.go`, et les 12 `*_test.go` associés : `governance_*_test.go`, `lan_*_test.go`, `clone_parity_test.go`, `remove_governance_test.go`, `renovate_witness_test.go`).
   - Retirer tous les drapeaux Couche 3 et `--init-clone` (12.1) ; retirer `MCA_LAN_COMPUTERS`, `MCA_LAN_*`, NodePort `30080`, `witness.yaml`, `lan.yaml`, `loadFastEnv`, `.local/fast.env`, `patchRenovateManifestForGo`, `patchSonarGateManifestForGo`, branche `llm_preflight.py`, `pythonTestActive`.
   - **Convertir `RenderNetpolTestJob` (B2)** dans `day0/render.go` : supprimer la branche Python `waitLine` et remplacer `command: ["bash", "-c"]` + `curl` par `command: ["/usr/local/bin/mca-ci-step", "netpol-probe"]` dans `local/mca-ci-tools` (avec l'initContainer `netpol-gate` dans `local/mca-controller`). Mettre à jour les tests associés.
   - **Conserver intactes les commandes `sh -c` MCA-389 (question 9)** : `execControllerSh` / `postControllerJSON` / `queryControllerOperations` (C-124, renommées `mca-controller` / `MCA_API_TOKEN`) et `nsenter ... sh -c` de `install_cluster_net.go` (renommé `forgejo.mca.local` / `mca`).
2. **Retrait Couche 3, mode « EN TEST », mode accéléré et `fastenv` dans `code/internal/platform/ops/`** :
   - Supprimer `lan_status.go`, `platform_lan.go`, `platform_lan_test.go`, `status_governance.go`, `status_governance_test.go`, `pace.go`.
   - Retirer `fleet`, `--peer`, `pace`, `offlineCoexistenceSpecs`, le mode « EN TEST », l'état accéléré et toute lecture de `.local/fast.env` (y compris dans `owner.go` ; ne conserver que la garde mono-plateforme du cluster `mca-cluster`).
   - Retirer `DemoHold` de `day0/verify.go` (conserver `PlatformPause`).
3. **Remplacer les 308 mentions `bin/*.sh` (B8), les renvois UAT et les options françaises (DD4)** :
   - Appliquer la table du §1.3 dans tout `internal/platform/...` et ses tests ; retirer les renvois au « Quick Start UAT » et à `user-acceptance-plan.md`.
   - Passer les options CLI en anglais uniquement (`--only`, `--root`, `--sequential`, `--force`, `--verify`).
   - Renommer `mca` → `mca` et `*.local` → `*.mca.local` dans `day0`, `ops`, `hostsfile`.
4. Vérifier `go vet` et `go test -race -count=1` sur `./internal/platform/day0/...`, `./internal/platform/ops/...`, `./internal/platform/hostsfile/...`.

---

### 3.4 Lot L3b — Manifestes, `config/`, `demo-app`, `mca-build`, `mca-tools` et `projects` (avec `test-pr`)

1. **`code/gitops/`** :
   - `git mv code/gitops/infra-gitops/mca code/gitops/infra-gitops/mca` puis `git mv code/gitops/infra-gitops/mca/governance code/gitops/infra-gitops/mca/services` (DD9).
   - Supprimer `code/gitops/infra-gitops/mca/services/templates/lan.yaml` et `witness.yaml`.
   - Dans `renovate.yaml` : écrire nativement `command: ["/usr/local/bin/mca-osv-refresh", "/usr/local/sbin/renovate-entrypoint.sh", "renovate"]`, supprimer `ConfigMap renovate-osv-script`, volume/mount `osv-script` et `required "files/osv_db_refresh.py..."`.
   - Dans `sonarqube/resources/quality-gate.yaml` : `gate.json` avec `"name": "MCA"`, supprimer `apply_gate.py`, utiliser l'image Go `local/mca-sonar-gate` et `command: ["/usr/local/bin/mca-sonar-gate"]`.
   - Renommer partout `mca` → `mca`, `governance` → `services`, `*.local` → `*.mca.local`, `woodpecker-mca-agent`.
   - Dans `code/gitops/apps-gitops/` : `forgejo.mca.local`, `mca-system`, zéro mention `mca`.
   - Vérifier que `helm template` passe sur `argocd-apps` et `mca/services`.
2. **`config/` et `code/demo-app/` (E4)** :
   - `git mv config/mca.env config/mca.env` (`CLUSTER_NAME="mca-cluster"`, `KUBE_CONTEXT="mca-cluster-context"`, retrait des lignes LAN).
   - `git mv config/mca.secrets.env.example config/mca.secrets.env.example`.
   - `config/Brewfile` et `ops/setup_brew.go` : supprimer `python` et `shellcheck`, conserver `kubernetes-cli`, `helm`, `crane`, `cask "saiyam1814/tap/kiac"`, ajouter `go` et `golangci-lint` (avec version relevée en L0, DD1/DD5), mettre à jour `setup_brew_test.go`.
   - `config/projects.yaml`, `config/forgejo-values.yaml`, `config/downloads.txt` : `forgejo.mca.local`, `.mca/**`, commentaires MCA.
   - `code/demo-app/` (E4) : `.gitignore` (`.mca/`), `.dockerignore` (`.mca`), `playwright.config.js` (sorties `.mca/playwright/...`), `contract.yaml`, `package.json`, `app.js` (remplacer toute mention `mca` → `mca`).
3. **Paquet `code/internal/platform/projects/` (DD7 + décision 13.2)** :
   - Déplacer `code/internal/acceptance/project` vers `code/internal/platform/projects`, nettoyer toute mention `acceptance`/`gitops`/Couche 3/`bin/*.sh`.
   - Exposer dans `cmd/mca-platform/main.go` la sous-commande `mca-platform projects` avec 3 actions :
     - `status [NAME] [--json]`
     - `remove-declared NAME [--yes]`
     - **`test-pr NAME [--yes] [--json]`** (décision **13.2**) :
       - Valide que `NAME` est un projet déclaré et activé dans `config/projects.yaml` (refus explicite sinon).
       - Exige `--yes` hors terminal (ou confirmation interactive en TTY).
       - Charge `AdminUser` (`ci-admin`) et `AdminPass` via le chargeur de config/secrets de `day0` (**jamais** imprimés ni inclus dans un message d'erreur).
       - Via l'API HTTP Forgejo (`http://forgejo.mca.local/api/v1/repos/<repo>`), crée une branche `test-repair-<YYYYMMDD-HHMMSS>` depuis `default_branch`, lit le fichier modifiable autorisé (pour `demo-app` : `app.js`, altération déterministe faisant échouer un test protégé de `test.js` tout en restant syntaxiquement valide et réparable par l'agent IA), pousse le commit via API Contents, ouvre la PR (`title: "test: regression volontaire de non-regression MCA"`), et affiche `#<num>` + URL (ou JSON `{"project","repo","branch","pr","url"}` avec `--json`).
       - Tests unitaires `test_pr_test.go` avec `httptest.NewServer` couvrant : projet inconnu, absence de `--yes`, succès complet, et assertion qu'aucun mot de passe n'apparaît dans stdout/stderr.
4. **`cmd/mca-build/` et `cmd/mca-tools/`** :
   - `mca-build` : `requiredCmds` = 15 binaires (§1.4), `outRoot` = `.local/bin/mca`, `goImageSpecs` = 7 images Go `local/mca-*` avec `org.mca.src-hash`.
   - `mca-tools` : 3 sous-commandes (`check-project-rules`, `diagnostic-helper`, `etat-format`), épuration LAN/Python/mode test/`bin/*.sh`.
5. Vérifier `go vet` et `go test -race -count=1` sur `./cmd/mca-platform/...`, `./cmd/mca-build/...`, `./cmd/mca-tools/...`, `./internal/platform/...`, `./internal/tools/...`.

---

### 3.5 Lot L4a — Scission de la console Go V1 (`code/internal/console/`, `code/cmd/mca-console/`)

1. **Démêlage explicite avant suppression (B3)** :
   - Avant de retirer les 7 fichiers de la page Tests et du LAN (`deroule.go`, `moteur.go`, `navigateurs.go`, `scenario.go`, `conditions.go`, `releve.go`, `lan_parity.go`), extraire et relocaliser dans deux fichiers gardés (`helpers.go` et `types.go`) tous les symboles réellement utilisés par les fichiers conservés (`plateforme.go`, `execution.go`, `tui.go`, `chapitres.go`, `fil.go`, `cli.go`) :
     - aides de conversion (`asString`, `asMap`, `asMapSlice`, `asFloat`, `asInt`, `asStringSlice`, `strSet`, `sortedSetKeys`, `floatPtr`, `copyMap`, `toAnySlice`, `formatScalar`, `stringSliceStrict`, `texteCourt`, `nowEpoch`) ;
     - types Accueil (`LanceurScript`, `ResultatProcessus`, `GroupeReleves`, `NewGroupeReleves`, `RacineParDefaut`, `ErrTimeout`, `Action`) ;
     - types du fil d'événements (`Evenement`, `Lien`, `GraviteGrave`, `GraviteInfo`, `VerdictOK`, `VerdictKO`).
   - Retirer les identifiants Quick Start MCA GitOps (`IDsGitops`, `IDsGitopsLan`, `IDQuickStartGitopsRapide`…), les fonctions LAN de choix de master et `ScreenChoisirMaster`.
   - Supprimer les 7 fichiers devenus orphelins et leurs tests dédiés page Tests / LAN.
2. **Simplification et renommage MCA** :
   - `execution.go` : résolution directe des binaires Go `mca-*` dans `.local/bin/mca/<os>-<arch>/` ou `PATH`, zéro `bin/*.sh`, zéro `python3`.
   - Réécrire `code/internal/console/commands.toml` : uniquement les commandes Go MCA mono-plateforme (incluant `mca-platform projects test-pr`), alignées avec les futures ancres de `docs/manuals/commands/all-commands.md`.
   - Mettre à jour `IndexNonLancables` (zéro `.sh`, zéro `python3`), l'affichage des tickets (`MCA-n` partout selon 10.3), et passer les options CLI en anglais uniquement (`--verify`, `--root`, DD4).
3. Vérifier `go vet` et `go test -race -count=1` sur `./internal/console/...` et `./cmd/mca-console/...`.

---

### 3.6 Lot L4b — `mca-check`, `check-project-rules` et mise au vert globale (`golangci-lint` sans exclusions)

1. **`code/internal/check/` et `code/cmd/mca-check/`** :
   - **Supprimer `yamlrelay.go` et ses tests (B7)** ainsi que la sous-commande `yaml-relay` de `check.go`.
   - Supprimer `FrozenGoPackages` et `isFrozenGoPackage` dans `checkall.go` : 100 % des paquets Go sont testés avec `-race`.
   - Remplacer la dépendance à `lancercontroles` par un verrou fichier Go autonome `code/internal/check/lock.go` (`syscall.Flock` + gestion propre des signaux).
   - Renommer variables/chemins (`MCA_STATE_FILE`, `MCA_CHECK_PROCESSES`, `MCA_MAP`, `.local/test-tmp/go-test-map.json`) et options anglaises uniquement (`--all`, `--only`, `--root`, `--sequential`, `--processes`, `--no-auto-container`).
   - Vérifier `controllerdoc.go` sur `docs/architecture/controller.md` et `code/internal/controller`.
2. **`code/internal/tools/checkprojectrules/`** :
   - `racinePermise` : `README.md`, `AGENTS.md`, `PROJECT_RULES.md`, `code/`, `config/`, `issues/`, `docs/`, `.claude/`, `.local/`, `.git/`, `.gitignore` (sans `bin/`, `.shellcheckrc`, `.zed/` ; `legacy/` toléré seulement s'il existe plus tard).
   - `depotsEmbarques` : `code/gitops/`, `code/demo-app/`.
   - **Préfixe unique `MCA-n` (décision 10.3 + 16.2)** :
     - `motifRelationComplete` : `\A(Bloquée par|Partie de|Remplace|Doublon de) : MCA-(\d+)\.\z`
     - `motifZeroDeTete` : `\bMCA-(0\d*)\b`
     - `motifBranche` : `^mca-0*([1-9]\d*)(?:-|$)`
     - Interdire toute mention résiduelle `\bMCA-\d+\b` dans `issues/` et dans le contenu vivant (hors éventuelle phrase citant le dépôt `brainztorm/mca`).
   - **Garde-fou 100 % Go** : échouer si un fichier suivi dans le dépôt porte l'extension `.py`, `.sh` ou `.rb`.
   - Options anglaises uniquement (`--root`, DD4).
3. **`code/.golangci.yml` (B3)** :
   - Supprimer **toutes** les exclusions de chemins (les 8 paquets gelés supprimés et les 7 fichiers console).
   - Corriger toute dette de lint révélée dans les fichiers dégelés (`chapitres.go`, `identifiants.go`, etc.).
4. **Validation globale du code Go** :
   - Dans `/Users/fire/code/projects/arm/mca/code` avec `GOMODCACHE=/Users/fire/code/projects/arm/mca/.local/go-cache GOPROXY=off` :
     - `go vet ./...` → `EXIT=0`
     - `go test -race -count=1 ./...` → `EXIT=0`
     - `golangci-lint run ./...` → `EXIT=0` (0 avertissement)
   - Audit anti-Python/Bash sur `code/` : seules exceptions tolérées = `python3 -m openhands.agent_server`, `PYTHON*` dans les Dockerfiles workers, `renovate-entrypoint.sh`, et les chaînes d'installation `k3s`/Homebrew dans `ops`.

---

### 3.7 Lot L5 — Tri complet des tickets (`issues/`) selon 4.1, 10.3, 12.1, 14.2, 16.2 et DD4

1. **Supprimer les 15 tickets ouverts hors périmètre (`git rm -rf`)** :
   - Dans `present/` (3) : `0395`, `0400`, **`0402`** *(retiré par 12.1)*.
   - Dans `future/` (12) : `0237` *(clos sans objet par DD4)*, `0309`, `0311`, `0339`, `0357`, `0382`, `0385`, `0386`, `0396`, `0398`, `0406` *(fusionné dans `0123`)*, `0408`.
2. **Fusionner `0123` + `0406` en Go dans `issues/present/0123/`** :
   - Mettre à jour `issue.md` pour intégrer directement en Go dans `mca-controller` et `mca-worker-repair` : IA externe de secours, relais LLM, budgets/journal, suppression des clés d'API dans l'environnement des Jobs workers (`PR_SET_DUMPABLE=0`).
   - Ajouter une entrée dans `comments.md` notant la fusion de `MCA-406` en Go.
3. **Recentrer les 8 tickets ouverts mixtes restants** (`0010`, `0072`, `0223`, `0256`, `0292`, `0337`, `0341`, `0348`) et adapter les titres/contextes des 12 autres ouverts conservés (`0008`, `0022`, `0069`, `0098`, `0099`, `0160`, `0235`, `0346`, `0368`, `0369`, `0383`, `0390`) au vocabulaire MCA Go mono-plateforme (zéro `bin/*.sh`, zéro `api-textual.md`, zéro `user-acceptance-plan.md`, zéro Couche 3).
4. **Nettoyer `issues/past/` (décision 16.2)** :
   - Supprimer les 18 tickets fermés purement MCA GitOps/LAN : `0310`, `0312`, `0349`, `0350`, `0353`, `0354`, `0356`, `0363`, `0364`, `0365`, `0367`, `0376`, `0377`, `0378`, `0380`, `0381`, `0393`, `0394` *(garder `0384`)*.
   - Supprimer les 11 coquilles `duplicate` orphelines : `0250`, `0262`, `0264`, `0282`, `0283`, `0284`, `0289`, `0290`, `0300`, `0355`, `0359`.
   - Dans `issues/past/0361/issue.md` et `issues/past/0366/issue.md` : remplacer `Partie de : MCA-354.` par `Contexte historique : issu du chantier 354 (hors périmètre MCA).`.
5. **Remplacement mécanique `MCA-n` → `MCA-n` dans TOUS les tickets (décisions 10.3 + 16.2)** :
   - Remplacer `\bMCA-(\d+)\b` → `MCA-$1` et `\bmca-(\d+)-` → `mca-$1-` dans tous les fichiers de `issues/present/`, `issues/future/` et `issues/past/`.
   - *(Note : les contenus historiques de `issues/past/` sont conservés tels quels après cette substitution de préfixe, conformément à 16.2.)*
6. **Créer `MCA-410` dans `issues/future/0410/` (décision 14.2)** :
   - `title: Prouver en réel les contrôles d'interface navigateur et inspection IA sur MCA`
   - `labels: [enhancement]`
   - Contexte et cases d'« Attendu » : activer temporairement le bloc `ui` (`fixed` Playwright + `ai` parcours) de `demo-app` via `infra-gitops` sur `mca-cluster`, lancer une PR, observer sur une même préproduction l'exécution verte de `playwright-fixed` et le verdict de `ui-agent-request` (`mca-worker-ui`), consigner les preuves réelles (SHA, PR, pipeline, digest, verdicts), puis rétablir le contrat livré par défaut.
7. Vérifier : `go run ./cmd/mca-tools check-project-rules --root /Users/fire/code/projects/arm/mca` → `RÈGLES DU PROJET : CONFORMES` et `grep -rnE '\bMCA-[0-9]+\b' issues/` → **0 occurrence**.

---

### 3.8 Lot L6 — Documentation vivante, règles et skills

1. **Supprimer les documents obsolètes (`git rm`)** :
   - `docs/architecture/gitops.md`, `docs/manuals/administrator/governance-sync.md`, `docs/quickstart/gitops-lan-rapide.md`
   - `docs/testing/acceptance/user-acceptance-plan.md`, `docs/testing/acceptance/agent-acceptance-plan.md` (dossier `docs/testing/acceptance/` supprimé)
   - `docs/manuals/commands/go-version.md`
   - `docs/skills/plan-checks-before.md`, `docs/skills/plan-checks-after.md` (archives ponctuelles propres à MCA, retirées sans ambiguïté — B6)
2. **Réécrire les fichiers racine et `.claude/`** :
   - `README.md` : présentation MCA 100 % Go, installation sur Mac neuf (Homebrew + Go en 2 commandes, puis `go run ./cmd/mca-build` + `mca-platform setup`, DD5), sommaire `docs/`, contenu `.local/`.
   - `AGENTS.md` : **strictement < 200 lignes et < 15 Ko**, règles n° 1 à n° 6 conservées, cluster `mca-cluster` / `mca-cluster-context` / `/tmp/mca-kubecache`, `mca-check --all`, 2 documents lus par le code (`docs/manuals/commands/all-commands.md` et `docs/architecture/controller.md`), zéro `bin/`, zéro `legacy/`, zéro `.zed/`.
   - `PROJECT_RULES.md` : dépôt `brainztorm/mca`, racine fermée MCA, préfixe unique `MCA-n` et branches `mca-<n>-<sujet>`, garde-fou 100 % Go + outils tiers documentés, retrait de la règle « master/slave ».
   - `.claude/settings.json` : `deny` et `ask` adaptés à `mca-platform teardown|reset platform|reset all|--destroy`, `kiac delete`, PVC, secrets ; zéro `bin/*.sh` ni `mca-*`.
   - `.claude/rules/checks-and-tests.md`, `.claude/rules/docs-read-by-code.md` (réduit aux 2 documents), et les 8 skills de `.claude/skills/*/SKILL.md` renommés MCA.
3. **Mettre à jour `docs/**`** :
   - `docs/vision.md`, `docs/product/requirements.md`, `docs/architecture/*.md` (dont `controller.md` aligné exactement sur le contrôleur sans `demo-hold`, vérifié par `controller-doc`), `docs/manuals/glossary.md`, `docs/manuals/administrator/*.md`, `docs/manuals/developer/*.md` (`what-mca-does.md` → `what-mca-does.md`), `docs/quickstart/mca-quick-start.md`, `docs/manuals/commands/all-commands.md` (aligné 1:1 avec `code/internal/console/commands.toml`, incluant `mca-platform projects test-pr`) et `cheatsheet.md`, `docs/testing/strategy.md`, `docs/model-perfs.md`.
4. **Validation complète du lot L6** :
   - `go run ./cmd/mca-check --all` (journal `mktemp /tmp/mca-check.XXXXXX`) → `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`.
   - Audit `grep` hors `.git/`, `.local/` et `issues/past/` sur `mca|MCA|forgejo\.local|woodpecker\.local|sonarqube\.local|argocd\.local|MCA_LAN_|bin/[a-z0-9_-]+\.sh|\bMCA-[0-9]+\b` → **0 occurrence non justifiée**.

---

### 3.9 Lot L7a — Fabrication hors ligne, construction des images ARM64 et cache (sans cluster)

Conformément à la correction Codex 2, trois contrôles distincts sont consignés séparément dans `MCA-409` :
1. **Compilation croisée hors ligne (`GOPROXY=off`)** :
   - Dans `/Users/fire/code/projects/arm/mca/code` avec `GOMODCACHE=/Users/fire/code/projects/arm/mca/.local/go-cache GOPROXY=off` :
     - `go run ./cmd/mca-build`
     - `go run ./cmd/mca-build -verify`
   - Attendu : `15` binaires × `3` cibles (`darwin-arm64`, `linux-arm64`, `linux-amd64`) vérifiés dans `.local/bin/mca/MANIFEST.sha256`. *(Le compte rendu précise que la présence du binaire `linux-amd64` vérifie la compilation croisée, pas le démarrage d'une plateforme Linux AMD64.)*
2. **Construction des 7 images Go `linux/arm64` (prérequis réseau annoncé sur cache de build froid pour `apt-get`/`pip`/`npm`)** :
   - `go run ./cmd/mca-build -images-only`
   - `go run ./cmd/mca-build -verify`
   - Attendu : `7` fichiers `*-image.ref` (`controller`, `restore`, `renovate`, `sonar-gate`, `ci-tools`, `repair-node`, `ui-runner`) présents dans `container image ls` sous `local/mca-*`.
3. **Prérequis hôte et cache d'images MCA** :
   - `export PATH="/Users/fire/code/projects/arm/mca/.local/bin/mca/darwin-arm64:$PATH"`
   - `mca-platform setup --check` → GO (sans exiger `python` ni `shellcheck`).
   - `mca-platform offline-images` puis `mca-platform offline-images --check` (construit aussi `local/sonar-scanner-cli` et vérifie le cache OCI complet).

---

### 3.10 Lot L7b — Installation du cluster neuf `mca-cluster` et cohabitation en lecture seule avec MCA *(session utilisateur)*

> **Interdit absolu (`AGENTS.md` §2 + correction Codex 1)** : ne **jamais** exécuter `day0 --verify` sur MCA (qui fait `kubectl delete`/`apply`), ne **jamais** modifier `/Users/fire/code/projects/arm/mca`, ne **jamais** exécuter `container system stop` ni `restart`.

1. **Préflight disque et relevé en lecture seule de MCA AVANT installation** :
   - `df -g /` → exiger **au moins 100 Gio libres** (sinon arrêt immédiat, DD12).
   - Relevé MCA en lecture seule : `kubectl config current-context`, `grep -E 'forgejo|woodpecker|sonarqube|argocd' /etc/hosts`, `git -C /Users/fire/code/projects/arm/mca status --short`, et si `mca-cluster` tourne : `kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache get nodes,pods -n mca-system` (si arrêté, relever qu'il est arrêté).
2. **Installation et finalisation de `mca-cluster`** :
   - `export PATH="/Users/fire/code/projects/arm/mca/.local/bin/mca/darwin-arm64:$PATH"`
   - `mca-platform day0` (donner à l'utilisateur la commande `sudo` exacte pour `/etc/hosts` avec `forgejo.mca.local`, `woodpecker.mca.local`, `sonarqube.mca.local`, `argocd.mca.local`).
   - `mca-platform day0 --finalize` (gestes utilisateur guidés si jeton Woodpecker requis : connexion `ci-admin` sur `http://forgejo.mca.local`, OAuth2 sur `http://woodpecker.mca.local/user/cli-and-api`, mot de passe lu par l'utilisateur lui-même dans `.local/secrets/` de MCA, jeton copié dans le presse-papier).
   - `mca-platform day0 --verify` → **`EXIT=0`** (y compris le nouveau test d'isolation Go `mca-ci-step netpol-probe`).
   - `mca-console --verify` → **`EXIT=0`**.
3. **Relevé en lecture seule de MCA APRÈS installation** :
   - Rejouer exactement les mêmes lectures qu'au point 1 et vérifier qu'MCA est strictement inchangé (contexte, `/etc/hosts` des 4 noms MCA, état démarré/arrêté de MCA, `git status` de MCA vide).

---

### 3.11 Lot L7c — Preuve MCO/MCS réelle sur `demo-app` (automatique via `test-pr`) et contrôle final

1. **Assainissement initial de `main` par Renovate (B5)** :
   - Observer les PR de sécurité ouvertes par Renovate sur `ci-admin/demo-app`, vérifier le passage complet du pipeline `mca-ci-step`, la fusion fast-forward et la promotion du même digest en production (`demo-app-prod`) jusqu'à ce que `main` ne soit plus vulnérable.
2. **Déclenchement automatique de la preuve de réparation IA (décision 13.2)** :
   - Lancer `mca-platform projects test-pr demo-app --yes --json` (aucun mot de passe affiché).
   - Observer et relever sur la PR créée :
     1. Échec attendu des tests unitaires dans le pipeline central `mca-ci-step`.
     2. Lancement du Job isolé `mca-worker-repair` (`mca-netpol-gate`, `mca-llm-preflight`, OpenHands), réparation automatique, commit sur la PR.
     3. Nouveau passage complet vert (`security-gate`, tests, `sonar-scan`, `quality-gate` porte `MCA`, `build-image` Kaniko, `preview-request`/`preview-ready`, `publish-evidence`, `candidate-result`).
     4. Fusion fast-forward automatique, promotion du même digest `sha256:` via Argo CD (`apps-gitops`), démarrage sain de `demo-app-prod`.
   - Consigner explicitement la limite de qualification UI (contrat `ui` commenté par défaut, suivi par `MCA-410`, décision 14.2).
3. **Contrôle final complet et trace** :
   - `mca-check --all` (journal `mktemp /tmp/mca-check.XXXXXX`) → `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`.
   - Consigner toutes les preuves réelles (`scutil --get LocalHostName` = `MacStudio2`, cluster `mca-cluster`, commit exact, PR, digest) dans le fil de `MCA-409`.

---

### 3.12 Lot L8 — Publication initiale propre sur GitHub (décision 15.1, sur accord explicite)

> **Règle absolue** : ce lot ne s'exécute qu'**après** validation complète de L7c et **accord explicite** de l'utilisateur pour publier sur `https://github.com/brainztorm/mca`.

1. **Clôturer `MCA-409`** dans `mca` : cocher toutes les cases d'« Attendu », retirer l'étiquette `in progress`, déplacer `issues/present/0409/` vers `issues/past/0409/` (dans son propre commit local avant écrasement d'historique, ou directement dans l'état final validé) et vérifier `mca-tools check-project-rules --root /Users/fire/code/projects/arm/mca` → `CONFORMES`.
2. **Construire un historique Git neuf MCA 100 % Go (décision 15.1)** dans `/Users/fire/code/projects/arm/mca` :
   - Créer une branche orpheline `main-mca` (`git checkout --orphan main-mca`) contenant exactement l'arbre final validé (vérifié identique au `HEAD` qualifié de `mca-409-separation`).
   - Créer l'unique commit racine : `git commit -m "MCA-409 : initialiser le projet MCA en Go"`.
   - Supprimer les branches locales de chantier (`git branch -D main mca-409-separation` puis `git branch -m main-mca main`) et purger les objets non référencés (`git gc --prune=now`).
   - Vérifier : `git log --oneline` affiche **1 seul commit**, `git branch -a` affiche uniquement `main`, `mca-check --all` reste vert (`EXIT=0`).
3. **Rattacher `origin` et préparer la publication** :
   - `git remote add origin https://github.com/brainztorm/mca.git`
   - Vérifier `git remote -v` (uniquement `brainztorm/mca.git`).
   - **Proposer sans la lancer** (sauf si l'utilisateur l'a déjà autorisée explicitement pour ce lot) la commande finale :
     ```bash
     GIT_TERMINAL_PROMPT=0 git -c credential.https://github.com.helper= -c 'credential.https://github.com.helper=!/opt/homebrew/bin/gh auth git-credential' push -u origin main
     ```
4. **Résultat garanti** : `https://github.com/brainztorm/mca` apparaît sur GitHub comme un projet créé dès le premier commit en **MCA** et en **Go**, sans aucun historique Python/Bash de MCA ; `/Users/fire/code/projects/arm/mca` et `https://github.com/brainztorm/mca` restent 100 % intacts.
