# Inventaire des composants du dépôt MCA

Ce document recense l'ensemble des fichiers, paquets Go, images, manifestes GitOps et outils du dépôt `brainztorm/mca`, organisés par domaine.

---

## 1. Vue d'ensemble des 6 domaines

```mermaid
flowchart LR
    CFG["1. Configuration<br/>config/ (mca.env,<br/>projects.yaml, Brewfile)"]
    CMD["2. Binaires & Console<br/>code/cmd/mca-* (15 binaires)<br/>code/internal/console/"]
    IMG["3. Images OCI<br/>code/cmd/*/Dockerfile<br/>code/images/"]
    CORE["4. Contrôleur, CI & Workers<br/>code/internal/controller, core,<br/>cistep, worker, osvrefresh"]
    GIT["5. GitOps & Démo<br/>code/gitops/ (infra, apps)<br/>code/demo-app/"]
    TST["6. Contrôles & Docs<br/>mca-check, check-project-rules,<br/>docs/, issues/"]

    CFG --> CMD --> IMG --> CORE --> GIT --> TST
```

---

## 2. Configuration (`config/`)

| Fichier | Rôle |
|---|---|
| `config/mca.env` | Configuration centrale : `CLUSTER_NAME` (`mca-cluster`), `KUBE_CONTEXT` (`mca-cluster-context`), URL et modèles oMLX, paramètres de boucle et OSV. |
| `config/mca.secrets.env.example` | Modèle des mots de passe administrateur (copié localement dans `.local/secrets/mca.secrets.env`, ignoré par Git). |
| `config/projects.yaml` | Modèle initial du contrat des projets (`demo-app`, avec bloc `ui` commenté par défaut). |
| `config/Brewfile` | Outils hôtes macOS installés par `mca-platform setup` (`kubernetes-cli`, `helm`, `crane`, `go`, `golangci-lint`, `kiac`). |
| `config/downloads.txt` | URL et empreintes des téléchargements volumineux de l'installation (oMLX, modèle local). |
| `config/forgejo-values.yaml` | Valeurs Helm de déploiement de Forgejo. |

---

## 3. Les 15 binaires Go (`code/cmd/mca-*`)

Tous les binaires sont compilés hors ligne pour `darwin-arm64`, `linux-arm64` et `linux-amd64` par `go -C code run ./cmd/mca-build` dans `.local/bin/mca/` avec empreintes `MANIFEST.sha256`.

| Binaire | Rôle | Image OCI associée (`local/mca-*`) |
|---|---|---|
| `mca-build` | Compile les 15 binaires (3 cibles), construit les 7 images `linux/arm64` (`-images-only`) et vérifie le manifeste (`-verify`). | — |
| `mca-check` | Garde-fou unique du dépôt (`--all`, `--only`, `--sequential`, `--list`). | — |
| `mca-console` | Console interactive TUI Go (`--verify`, catalogue `commands.toml`). | — |
| `mca-platform` | CLI d'exploitation (`setup`, `offline-images`, `day0`, `hosts`, `platform`, `projects`, `dump`, `restore`, `reset`, `teardown`). | — |
| `mca-tools` | Outils internes (`check-project-rules`, `diagnostic-helper`, `etat-format`). | — |
| `mca-controller` | Serveur HTTP Go du contrôleur (`net/http`, 22 routes, boucle 60 s) et sous-commandes `pod`. | `local/mca-controller` |
| `mca-ci-step` | Exécuteur Go des étapes du pipeline central Woodpecker et sonde `netpol-probe`. | `local/mca-ci-tools` |
| `mca-worker-repair` | Worker IA de réparation (OpenHands + oMLX). | `local/mca-repair-node` |
| `mca-worker-ui` | Worker IA d'inspection visuelle (Playwright MCP + oMLX). | `local/mca-ui-runner` |
| `mca-ui-test` | Exécuteur Playwright local pendant une réparation UI. | `local/mca-ui-runner` |
| `mca-netpol-gate` | `initContainer` vérifiant le blocage de l'API Kubernetes avant démarrage des workers. | `local/mca-repair-node`, `local/mca-ui-runner` |
| `mca-llm-preflight` | Contrôle de joignabilité, clé d'API et inférence courte d'oMLX. | `local/mca-repair-node`, `local/mca-ui-runner` |
| `mca-osv-refresh` | Rafraîchissement contrôlé de la base OSV gardée localement pour Renovate. | `local/mca-renovate` |
| `mca-sonar-gate` | Configuration de la porte qualité `MCA` dans SonarQube (Job PostSync). | `local/mca-sonar-gate` |
| `mca-restore` | Moteur de restauration Forgejo exécuté dans le pod d'aide. | `local/mca-restore` |

---

## 4. Paquets Go internes (`code/internal/`)

| Paquet | Responsabilité |
|---|---|
| `internal/core` | Logique pure : validation de diff, politiques, verdicts OSV, génération de pipelines Woodpecker, signatures Ed25519, textes de commentaires. |
| `internal/controller` | Serveur HTTP (22 routes), clients Forgejo/Woodpecker/SonarQube/Kubernetes/Argo CD, boucle de réconciliation, workers et état. |
| `internal/store` | Persistance atomique de `state.json` sous verrou. |
| `internal/cistep` | Contrat complet des étapes CI (`candidate-policy`, `security-gate`, `quality-gate`, `preview`, `evidence`, `candidate-result`, `netpol-probe`). |
| `internal/worker`, `internal/llmpreflight`, `internal/uitest` | Exécution des workers `repair` et `ui`, préflight oMLX et rejeu Playwright. |
| `internal/osvrefresh`, `internal/sonargate`, `internal/restore` | Rafraîchissement OSV, porte SonarQube et restauration Forgejo. |
| `internal/platform/{day0,ops,projects,drivers,hostsfile,oci,kit}` | Installation Day-0, cycle de vie plateforme, gestion des projets (`status`, `remove-declared`, `test-pr`), pilote `kiac`/K3s, `/etc/hosts` et cache OCI. |
| `internal/console` | Console interactive TUI, parseur du manuel `all-commands.md`, catalogue `commands.toml` et vérificateur 1:1. |
| `internal/check` | Ordonnanceur `mca-check` (`go-vet`, `go-test`, `golangci-lint`, `check-project-rules`, `controller-doc`). |
| `internal/tools/{checkprojectrules,diagnostichelper,etatformat}` | Règles du projet, diagnostic multi-couches lecture seule et formatage d'état. |
| `internal/yamlcompat` | Lecture/écriture YAML compatible. |

---

## 5. Images, dépôts GitOps et application de démonstration

| Dossier | Rôle |
|---|---|
| `code/cmd/*/Dockerfile` et `code/images/` | 7 Dockerfiles des images Go `local/mca-*`, `Dockerfile.sonar-scanner`, `mca-browser-check.js`, verrous `locks/*.pip.txt`, `mcp/` et `playwright-test/`. |
| `code/gitops/infra-gitops/` | Chart `argocd-apps/` et chart `mca/services/` (`namespaces.yaml`, `networkpolicies.yaml`, `rbac.yaml`, `controller.yaml`, `renovate.yaml`, `witness.yaml`), porte SonarQube et valeurs Helm. |
| `code/gitops/apps-gitops/` | Dépôt Kustomize (`bases/demo-app/`, `previews/`, `production/demo-app/`), écrit uniquement par `mca-controller`. |
| `code/demo-app/` | Application Node.js de démonstration (Express + lodash, tests unitaires, `/health`, Dockerfile, scénarios `tests-ui/`). |

---

## 6. Repères locaux d'identité et d'état (`.local/`)

- `.local/state/platform-installation.json` : reçu local d'installation comparé à la trace Kubernetes `mca-system/mca-installation` avant toute mutation.
- `.local/state/mca-state.json` : copie locale de l'état de la plateforme (`EN PAUSE`, `EN PRODUCTION`, arrêtée).
- `.local/secrets/` : secrets locaux (`mca.secrets.env`, `woodpecker-token.txt`), jamais versionnés ni lus par un agent.
