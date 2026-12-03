# MCA — Maintenance Continue Automatisée (MCO / MCS)

**MCA** est une plateforme locale, mono-machine et **100 % Go**, de maintenance en condition opérationnelle et en condition de sécurité (**MCO / MCS**) pour des applications conteneurisées : **détecter les failles de dépendances le plus vite possible, mettre à jour automatiquement, réparer les régressions par l'IA locale si besoin, valider en préproduction éphémère, puis promouvoir le même digest immuable en production via GitOps.**

```
faille connue ──► Renovate ouvre une PR « security » ──► tests, scan OSV, SonarQube, image immuable
                                                              │
                        tests cassés ? ──► IA locale (OpenHands + oMLX) : correctif minimal, vérifié, commité, poussé ──► CI rejouée
                                                              │
                 préproduction éphémère qui démarre et répond ──► fusion fast-forward par le contrôleur ──► même digest promu en production (GitOps)
                                                              │
                                   ne démarre pas ? ──► retour arrière automatique, projet arrêté, administrateur prévenu
```

Chaque décision est traçable : commentaire structuré sur la PR, étiquettes (`mca-escalated`, `mca-degraded`, `security`), issue « MCA — dette de sécurité » par dépôt, commande de conformité `mca-platform day0 --verify`.

**Pourquoi un contrôleur dédié ?** Aucun outil standard n'assemble cette chaîne sur une forge auto-hébergée. Renovate propose les mises à jour mais ne couvre que les dépendances directes ; la CI exécute mais ne décide pas ; Argo CD déploie sans vérifier ce qui a été validé. Le contrôleur Go (`mca-controller`) relie ces briques standards : veille continue des failles en production, priorité aux correctifs de sécurité, contrôle strict des diffs générés par l'IA, préproduction éphémère, fusion fast-forward, promotion du digest testé et retour arrière automatique. Détail : [`docs/architecture/controller.md`](docs/architecture/controller.md).

## Architecture (tout local, 100 % Go)

| Composant | Rôle |
|---|---|
| **Mac Apple Silicon** + Apple `container` + **kiac** | Cluster **K3s** local `mca-cluster` (control-plane 4 Go, worker 16 Go, contexte `mca-cluster-context`) |
| **Forgejo** (`http://forgejo.mca.local`) | Dépôts Git, Pull Requests, registre OCI et preuves |
| **Renovate** (CronJob + `mca-osv-refresh`) | Propose les mises à jour et les PR de sécurité OSV dédiées ; **ne fusionne jamais** |
| **Woodpecker CI** (`http://woodpecker.mca.local`) + `mca-ci-step` | Exécute le **pipeline central imposé par le contrôleur** (la config CI d'une PR est ignorée) : porte OSV, tests, SonarQube, Kaniko |
| **`mca-controller`** (Go, seul composant de confiance) | Extension Woodpecker signée (Ed25519), politique de diff, verdicts, préproductions, fusion, promotion, retour arrière, dette de sécurité |
| **`mca-worker-repair` / `mca-worker-ui`** (Jobs éphémères, sans droit Kubernetes, réseau restreint) | Réparation des régressions via OpenHands + oMLX local ; chaque diff est vérifié par le contrôleur ; support optionnel des tests d'interface Playwright et de l'inspection visuelle |
| **SonarQube Community** (`http://sonarqube.mca.local`) | Porte qualité `MCA` (0 bug, 0 vulnérabilité, projet éphémère par PR) |
| **Argo CD** (`http://argocd.mca.local`) + `apps-gitops` | Seule source de vérité des déploiements : une préproduction par PR, la production par projet, **même digest** |

## Installation sur un Mac neuf

Prérequis : Mac Apple Silicon sous macOS 26, compte administrateur, outils de développement Apple (`xcode-select --install`), ≈ 160 Go libres, 32 Go de mémoire, accès Internet pour la première préparation (détail : [`docs/manuals/administrator/installation.md`](docs/manuals/administrator/installation.md)).

### 1. Amorcer Homebrew et Go (2 commandes)

```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
brew install go
```

### 2. Construire les binaires Go et installer la plateforme

```bash
go -C code run ./cmd/mca-build
export PATH="$PWD/.local/bin/mca/darwin-arm64:$PATH"

mca-platform setup --check     # essai à blanc : ce qui est prêt, ce qui manque, verdict GO / NO-GO
mca-platform setup             # installe les outils (Brewfile), Apple container, oMLX + modèle, cache OCI, Day-0, --finalize, --verify, Pause
mca-platform teardown --check  # l'inverse : inventaire avant désinstallation (puis mca-platform teardown [--purge-images])
```

Ce qui est déjà installé et compatible est conservé ; seul ce qui manque est complété.

### 3. Étapes manuelles équivalentes (pour comprendre ou reprendre)

```bash
mkdir -p .local/secrets && cp config/mca.secrets.env.example .local/secrets/mca.secrets.env   # renseigner les mots de passe administrateur
go -C code run ./cmd/mca-build -images-only          # construit les 7 images Go linux/arm64 (local/mca-*)
mca-platform offline-images                          # prépare le cache OCI local (et local/sonar-scanner-cli)
mca-platform day0                                    # installation Day-0 (relançable, non destructive)
# Copier le jeton Woodpecker depuis http://woodpecker.mca.local/user/cli-and-api, puis :
mca-platform day0 --finalize
mca-platform day0 --verify                           # contrôle de conformité : EXIT=0 attendu
mca-platform platform production                     # sortie de Pause (l'installation finit EN PAUSE)
mca-platform projects test-pr demo-app               # ouvre une PR de régression contrôlée pour observer la boucle MCO/MCS
```

La console interactive Go regroupe l'état, le diagnostic, les commandes et la documentation :

```bash
mca-console --verify
mca-console
```

## Documentation

| Besoin | Document |
|---|---|
| Prise en main rapide MCA | [`docs/quickstart/mca-quick-start.md`](docs/quickstart/mca-quick-start.md) |
| Manuel administrateur (installation, exploitation, diagnostic, sauvegarde, désinstallation) | [`docs/manuals/administrator/`](docs/manuals/administrator/) — [`quick-start.md`](docs/manuals/administrator/quick-start.md), [`installation.md`](docs/manuals/administrator/installation.md), [`daily-operations.md`](docs/manuals/administrator/daily-operations.md), [`diagnostics.md`](docs/manuals/administrator/diagnostics.md), [`backup-restore.md`](docs/manuals/administrator/backup-restore.md), [`teardown.md`](docs/manuals/administrator/teardown.md) |
| Règles de gestion (source unique) | [`docs/manuals/administrator/business-rules.md`](docs/manuals/administrator/business-rules.md) |
| Toutes les commandes du projet (page de manuel lue par `mca-console`) | [`docs/manuals/commands/all-commands.md`](docs/manuals/commands/all-commands.md) |
| Aide-mémoire d'observation (`kubectl`, `k9s`, diagnostic) | [`docs/manuals/commands/cheatsheet.md`](docs/manuals/commands/cheatsheet.md) |
| Manuel développeur (PR, réparation IA, Renovate, escalade) | [`docs/manuals/developer/`](docs/manuals/developer/) — [`quick-start.md`](docs/manuals/developer/quick-start.md), [`what-mca-does.md`](docs/manuals/developer/what-mca-does.md), [`access-and-tools.md`](docs/manuals/developer/access-and-tools.md), [`principles.md`](docs/manuals/developer/principles.md), [`pull-request-lifecycle.md`](docs/manuals/developer/pull-request-lifecycle.md), [`ai-repair.md`](docs/manuals/developer/ai-repair.md), [`renovate-updates.md`](docs/manuals/developer/renovate-updates.md), [`escalation.md`](docs/manuals/developer/escalation.md) |
| Vocabulaire du projet | [`docs/manuals/glossary.md`](docs/manuals/glossary.md) |
| Architecture (vue d'ensemble, contrôleur, inventaire, workers) | [`docs/architecture/overview.md`](docs/architecture/overview.md), [`docs/architecture/controller.md`](docs/architecture/controller.md), [`docs/architecture/inventory.md`](docs/architecture/inventory.md), [`docs/architecture/workers.md`](docs/architecture/workers.md), [`docs/architecture/options/k3d-vs-kiac-entry-network.drawio`](docs/architecture/options/k3d-vs-kiac-entry-network.drawio) |
| Vision, périmètre et cahier des charges | [`docs/vision.md`](docs/vision.md), [`docs/product/requirements.md`](docs/product/requirements.md) |
| Stratégie de tests et performances des modèles locaux | [`docs/testing/strategy.md`](docs/testing/strategy.md), [`docs/model-perfs.md`](docs/model-perfs.md) |
| Suivi du travail et règles du projet | [`issues/`](issues/) (`future/`, `present/`, `past/`, [`labels.yaml`](issues/labels.yaml), [`template.md`](issues/template.md)) et [`PROJECT_RULES.md`](PROJECT_RULES.md) |
| Règles et procédures des agents d'IA | [`AGENTS.md`](AGENTS.md), [`.claude/rules/`](.claude/rules/), [`.claude/skills/`](.claude/skills/) |

## Garde-fous du dépôt

```bash
go -C code run ./cmd/mca-check --all    # ou mca-check --all : go vet, go test -race -count=1, golangci-lint (0 exclusion), check-project-rules, controller-doc
```

Les 5 contrôles sont 100 % Go, hors ligne avec le cache `.local/go-cache`, et sans accès au cluster. Aucun fichier `.py`, `.sh` ou `.rb` n'est suivi dans le dépôt. Détail : [`docs/testing/strategy.md`](docs/testing/strategy.md).

## Contenu de `.local/` (local uniquement, ignoré par Git)

Le Finder macOS masque les dossiers commençant par un point (`Cmd + Maj + .` pour l'afficher). `.local/` contient uniquement des données propres à la machine :

- `secrets/` : mots de passe administrateur (`mca.secrets.env`) et jetons locaux (`woodpecker-token.txt`) — **jamais versionnés ni lus par un agent** ;
- `offline-images/` : cache d'images OCI (`images.txt`, archives, `MANIFEST`) ;
- `bin/mca/` : binaires Go compilés (`darwin-arm64/`, `linux-arm64/`, `linux-amd64/`, `MANIFEST.sha256`) et références d'images `*-image.ref` ;
- `go-cache/` : cache hors ligne des modules Go (`GOMODCACHE`) ;
- `downloads/` : téléchargements volumineux de l'installation (`.dmg` oMLX, modèle IA) ;
- `backups/` : sauvegardes Forgejo (`forgejo-dump.zip`, `forgejo-db.sql`) ;
- `state/` : état de la plateforme (`mca-state.json`) et journaux locaux ;
- `build/`, `test-tmp/` : répertoires temporaires régénérables.

## Feuille de route et limites connues

Évolutions identifiées dans [`issues/future/`](issues/future/) et [`issues/present/`](issues/present/) : priorité de file aux failles critiques (`MCA-98`), notifications d'équipe (`MCA-99`), IA externe de secours avec relais LLM et budgets (`MCA-123`), fonctionnement intégralement hors ligne (`MCA-72`), PR ciblée pour dépendance indirecte (`MCA-235`), preuve réelle des contrôles d'interface navigateur et inspection IA (`MCA-410`), comparatif multi-langages (`MCA-160`).

Limites connues : la qualité des correctifs dépend du modèle local oMLX ; la porte OSV progressive refuse toute faille **ajoutée** par une mise à jour ; le scan de la production lit les dépendances de `main` ; Woodpecker sur SQLite peut perdre un événement de PR sous charge (rattrapé par le contrôleur, `MCA-129`). Détail : [`docs/architecture/overview.md`](docs/architecture/overview.md).

---
*Licence : non précisée à ce jour.*
