# Recherche de la Phase 0 du chantier « tube migration »

Ce document rassemble les faits relevés pendant la Phase 0 du cadrage d'MCA-389 : périmètre mesuré, usages réels de Python,
tests existants, banc de test possible et bibliothèques Go candidates vérifiées. Les questions qui en découlent sont dans `design.md`.

## 1. Méthode et limites

- Relevé fait le 2026-11-22 sur le Mac `FastBookPro`, dossier de travail en HEAD détaché sur `origin/main` (`e0b18063`, puis
  `ea65d0c4` après la création du ticket). Aucun fichier du projet n'a été modifié hors du dossier du ticket.
- Lu par l'architecte : `AGENTS.md`, `PROJECT_RULES.md`, les règles et skills cités par le mandat, `docs/vision.md`,
  `docs/architecture/overview.md`, `docs/architecture/controller.md`, `docs/testing/strategy.md`, les règles de gestion,
  `code/mca_core.py` en entier, `code/mca_controller.py` par zones (configuration, clients, signature, routes, GitOps, Jobs,
  boucle, promotion), les cinq fichiers de `code/mca/workers/`, `bin/check_all.sh`, les `Dockerfile` du contrôleur et des workers.
- Relevés mécaniques confiés à de petits agents en lecture seule (huit d'abord : sept Sonnet, un Haiku), sur l'autorisation de l'utilisateur citée
  dans le fil : kit de recette, outils internes, noyau de la console (deux lots), écran Textual, scripts shell hors Day-0, script
  Day-0, tests existants ; puis un neuvième (Sonnet) pour le relevé complet du contrôleur. Leurs rapports détaillés (avec
  `fichier:ligne`) sont gardés hors git dans
  `.local/state/mca389-inv-*.md`. Les constats repris ici ont été recoupés dans le code par l'architecte ; ce qui ne l'a pas été est
  marqué « relevé d'agent ».
- Les bibliothèques Go ont été vérifiées en ligne le 2026-11-22 : API publique de GitHub (existence, licence, archivage, dernière
  activité, étoiles) et proxy des modules Go (dernière version publiée et sa date). « Go pur » vient de la documentation et de
  l'usage connu de chaque projet : aucune n'a encore été compilée (`CGO_ENABLED=0`) ; cette preuve appartient au premier lot
  d'exécution.
- Reprise du cadrage, le même jour (architecte seul, sans agent) : métadonnées publiques de PyPI (API JSON, sans authentification)
  pour les outils de mesure et les paquets qu'ils exigent ; roues de `mutmut` 3.8.1, `coverage` 7.17.4, Cosmic Ray 8.9.0 et
  `parso` 0.8.7 téléchargées et dépliées dans `/tmp`, lues sans être installées ni exécutées ; lecture YAML du Ruby de macOS essayée
  sur un texte en mémoire ; huit fichiers YAML du dépôt examinés par l'analyseur de Ruby (arbre seulement, sans rien écrire).
  Scripts gardés hors git dans `.local/state/mca389-verif/` (`closure.py`, `yaml_ambigus.rb` et son témoin).

## 2. Périmètre mesuré

| Famille | Fichiers | Lignes | Dépendances tierces | Où cela s'exécute |
|---|---|---|---|---|
| 1. Contrôleur et cœur | `code/mca_controller.py`, `code/mca_core.py` | 5 804 | `fastapi` 0.111.0, `uvicorn` 0.29.0, `requests` 2.31.0, `PyYAML` 6.0.1, `kubernetes` 30.1.0, `cryptography` 43.0.0 | pod `mca-controller` (image `python:3.12-bookworm`) |
| 2. Services autonomes | `code/forgejo_restore.py`, `code/mca/renovate/osv_db_refresh.py` | 638 | aucune (`sqlite3`, `zipfile`, `fcntl` ; binaire `curl`) | pod d'aide à l'image du contrôleur ; conteneur de l'image de Renovate |
| 3. Workers d'IA | `code/mca/workers/*.py` (5) | 1 368 | `openhands-sdk` et `openhands-tools` 1.53.0, `pydantic` ; serveur MCP `playwright-mcp` (Node) | Jobs éphémères (`mca-repair-node`, `mca-ui-runner`) ; `llm_preflight.py` aussi sur le Mac |
| 4. Console | `code/mca/console/` (16 modules de noyau, 2 d'écran, 1 générateur) | 9 958 | noyau : aucune ; écran : `textual` 8.2.8, `rich` 15.0.0 | Mac (`bin/console_mca.sh`, venv `.local/venv-console/`) |
| 5. Kit de recette | `code/mca/acceptance/*.py` (9) | 5 434 | aucune | Mac ; un programme envoyé par SSH sur l'autre Mac |
| 6. Outils et harnais | `code/mca/tools/*.py` (8) | 4 581 | aucune | Mac (`bin/check_all.sh`, `bin/platform_mca.sh`, Day-0) |

Scripts shell hors tests : 13 600 lignes environ (11 300 dans `bin/`), dont `bin/mca-init-day0-kiac_mca.sh` 6 090 (342 fonctions, 312 appels `jq`),
`bin/acceptance_mca.sh` 1 580, `bin/setup_mca.sh` 1 008, `code/mca/acceptance/gitops.sh` 950,
`bin/offline_images_download_script_kiac_mca.sh` 774, `bin/platform_mca.sh` 716. Tests : 48 modules Python (34 500 lignes,
environ 2 200 fonctions de test) et 24 suites shell (13 500 lignes).

## 3. Python en dehors des 46 fichiers du périmètre

| Usage | Nombre | Où | Conséquence pour une migration |
|---|---|---|---|
| Appel d'un fichier Python du projet par un script | 20 | 15 hors Day-0, 5 dans le Day-0 (`mca_core.py validate-contract`, `lan_macs.py route`, `governance_diff.py diff`, `gitops_token.py`, `gitops_lan.py`) | contrat de ligne de commande à garder à l'identique |
| Python écrit dans un script shell (`python3 -c`, `python3 - <<'PY'`) | 28, environ 865 lignes | `code/mca/acceptance/gitops.sh` : environ 680 lignes sur 950 (verrou `fcntl`, `runpy` de `gitops_images.py` et `gitops_prepare.py`) ; `image_archive.sh`, `platform_folder.sh`, `teardown`, `console_venv.sh`, `outils_agent.sh` ; Day-0 : 7 morceaux, environ 65 lignes | Python reste requis sur le Mac tant qu'ils existent |
| Python exécuté dans le pod du contrôleur (`kubectl exec … -- python3 -c`) | une trentaine de sites | `controller_exec_py` et appels directs : Day-0 (11), `acceptance` (une dizaine), `platform` (4), `ui_governance.sh` (2), `ui_bench.sh` (1), `diagnostic_helper.py` (2 programmes) | l'image du contrôleur doit contenir `python3` : `--verify`, `status`, Pause, reprise et oubli d'un projet, retenue en dépendent |
| Python dans un autre pod | 1 | `bin/restore.sh:137-164` : pod d'aide lancé avec l'image du contrôleur, `forgejo_restore.py` copié puis lancé | même dépendance à l'image du contrôleur |
| Python livré comme fichier par le dépôt d'infra | 1 | `osv_db_refresh.py`, copié dans le graphique de gouvernance (ConfigMap) et lancé par `/usr/bin/python3 -I` de l'image de Renovate (`code/gitops/infra-gitops/mca/governance/templates/renovate.yaml:54`) | un binaire Go ne se livre pas dans une ConfigMap : le mode de livraison change |
| Python écrit dans un manifeste | 2 | `quality-gate.yaml` : `apply_gate.py`, 72 lignes, image `python:3.12-bookworm` ; garde réseau `NETPOL_GATE` des Jobs d'IA (`code/mca_controller.py:1270-1289`) | hors des 46 fichiers ; à décider |
| Python envoyé sur l'autre Mac | 1 | `gitops_lan_bootstrap.py:117-299` et `:901` : programme `HELPER` lancé par SSH (`python3 -I -B -c`) | suppose `python3` sur le Mac distant |
| Tests | 48 modules, 97 appels `python3` dans les suites shell | `code/tests/` | la plupart importent les modules Python : ils ne peuvent pas tourner contre Go |

Le YAML est converti en JSON par Ruby dans le Day-0 (`yaml2json`, `bin/mca-init-day0-kiac_mca.sh:680`), pas par Python.
`config/Brewfile` déclare `python` (3.15.0, minimum 3.10) ; il ne déclare ni `go` ni `jq`.

Ruby, second langage interprété de MCA (hors du mandat, qui ne vise que Python) : c'est celui de macOS (`/usr/bin/ruby` 2.6.10,
Psych 3.1.0, constaté sur macOS 26.7.3) ; `jq` vient aussi de macOS (`/usr/bin/jq` 1.7.1).

| Usage de Ruby | Où |
|---|---|
| Prérequis vérifié par l'installation | `bin/mca-init-day0-kiac_mca.sh:741` (`ruby` dans la liste des commandes exigées) |
| `yaml2json` (`YAML.load_file` puis `JSON.dump`) | défini `bin/mca-init-day0-kiac_mca.sh:680` ; une trentaine d'appels : Day-0, `bin/acceptance_mca.sh` (9), `code/mca/acceptance/ui_governance.sh`, `code/mca/tools/bench_check.sh`, commande écrite par `code/mca/acceptance/gitops_prepare.py:457` |
| Programme en ligne de 11 lignes : porte de qualité publiée | `governance_gate_yaml`, `bin/mca-init-day0-kiac_mca.sh:3389-3401` |
| Fichier Ruby du projet (39 lignes) : budget de l'agent d'interface pendant la recette | `code/mca/acceptance/ui_timeout.rb`, appelé par `code/mca/acceptance/ui_governance.sh` |
| Tests | neuf modules de `code/tests/` lancent Ruby |

## 4. Faits structurants par famille

### Contrôleur et cœur

- Démarrage : `uvicorn mca_controller:app --host 0.0.0.0 --port 8000` (`code/images/Dockerfile.controller:10`). À l'import, le
  module lit le contrat, exige les images locales, ouvre l'état et charge la configuration Kubernetes du pod ; hors cluster il
  continue sans Kubernetes et sans boucle de réconciliation (`code/mca_controller.py:156-163`, `:4317-4320`).
- 23 routes HTTP. Les routes à corps JSON sont déclarées `body: dict = Body(...)` : c'est FastAPI qui répond 422 quand le corps
  manque. `FastAPI(title=…)` sans autre réglage expose aussi les pages automatiques `/docs`, `/redoc` et `/openapi.json` (à
  constater en boîte noire en Phase 1).
- État : `core.Store` réécrit `state.json` en entier, de façon atomique (fichier temporaire du même dossier, `fsync`,
  `os.replace`), sous un verrou réentrant (`code/mca_core.py:960-1002`). Trois verrous au total, plus des réservations en
  mémoire ; fils : boucle de 60 s, classement d'échec, fusion et promotion.
- YAML : seulement de la lecture, par `yaml.safe_load` (contrat des projets, fichier de production relu avant promotion et retour
  arrière : `code/mca_controller.py:131`, `:3842`, `:3921`). Ce que le contrôleur écrit est du JSON indenté de 2
  (`core.to_yaml`, `code/mca_core.py:909-911`), dans l'ordre des clés du fichier lu.
- Signature : analyse des en-têtes RFC 9421 par expressions régulières, 90 lignes propres au projet
  (`code/mca_core.py:479-567`) ; Ed25519 par `cryptography` ; fenêtre de 300 s ; corps couvert par `Content-Digest`.
  Woodpecker signe avec `github.com/yaronf/httpsign` v0.6.5 (son `go.mod`, relevé le 2026-11-22).
- Kubernetes : neuf appels distincts — créer, lire et lister des Jobs, lire un CronJob (puis le convertir en dictionnaire), lister
  des pods, lire le journal d'un pod (`code/mca_controller.py:2798`), lire et annoter les applications Argo CD.
- Git : en ligne de commande (`git clone`, `commit`, `push` sans `--force`) : l'image doit contenir `git`.
- Ligne de commande : `python3 mca_core.py validate-policy|validate-contract` (projet en JSON sur l'entrée standard ; code 1 et
  une ligne par problème), appelée par le Day-0.

### Services autonomes

- `osv_db_refresh.py` : tourne dans l'image de Renovate, « rien d'installé, Python standard + curl » ; verrou `fcntl`, bascule
  atomique d'un lien symbolique, ligne `MCA-OSV-DB {json}` lue par le contrôleur.
- `forgejo_restore.py` : `inspecter`, `preparer`, `annuler`, `finaliser` ; reconstruit une base SQLite depuis l'export SQL
  (`sqlite3`) : en Go, il faudra un moteur SQLite, en Go pur ou avec CGo (choix à présenter en Phase 1).

### Workers d'IA

- `run_repair.py` et `run_ui_agent.py` sont une mince orchestration autour du SDK OpenHands : `LLM`, `Agent`, `Conversation`,
  outils `TerminalTool` et `FileEditorTool` pour la réparation, serveur MCP `playwright-mcp` et outil `finish` pour l'inspection.
  Le classement « panne technique » lit le nom des classes d'exception Python (`mca_worker_common.py:174-187`).
- Autour : logique déterministe testée (prompt, décision du rapport, attribution des captures, lecture du bloc `<report>`).
- Sans OpenHands : `llm_preflight.py` (codes 0, 3, 1 ; aussi lancé sur le Mac) et `mca_ui_test.py` (groupes de processus).
- Le contrat avec le contrôleur est déjà une frontière HTTP : `/api/worker/task`, `/snapshot`, `/patch`, `/ui-artifact`,
  `/ui-report`, jeton de Job, variables d'environnement.
- Le SDK publie aussi `openhands-agent-server` (« REST/WebSocket interface », 1.63.1 sur PyPI) ; le projet épingle la 1.53.0.

### Console

- Noyau (relevé d'agent, recoupé sur `execution.py` et `console.py`) : pseudo-terminal, groupes de processus, escalade SIGINT puis
  SIGTERM puis SIGKILL à délais, `/usr/bin/script`, lectures bornées à 0,5 s, identité de processus par `ps` en `LC_ALL=C`, relais
  SSH, fenêtres de navigateur à profil isolé ; `commandes.toml` (112 commandes) ; lecture de `all-commands.md` et de
  `user-acceptance-plan.md` ; mode sans écran `recette ID --fil|--json` (codes 0 à 5).
- Écran : 17 classes d'écran, application et classe de base comprises (`Screen` empilés, aucun `ModalScreen`), widgets `ListView`, `Button`, `Footer`, `Input`, `Label`, `ListItem`,
  `Markdown`, `RichLog`, `Static`, conteneurs `Horizontal`, `Vertical`, `VerticalScroll` ; une soixantaine de raccourcis (dont
  prioritaires et conditionnels) ; travaux de fond `@work(thread=True)` et `call_from_thread` ; `app.suspend()` pour rendre le
  terminal à une commande ; feuille de style `console.tcss` de 577 lignes ; 273 tests d'écran pilotés par `run_test` de Textual ;
  `api-textual.md` généré par introspection de Textual et contrôlé par un test.

### Kit de recette et outils (relevés d'agent)

- Appels système propres à macOS et Linux par `ctypes` (`clonefile`, `renamex_np`, `renameat2`), superviseur de processus au
  premier plan du terminal (`tcsetpgrp`), travailleur annulable à identité de processus, OAuth Forgejo et Woodpecker avec
  `HTMLParser` et un fichier de cookies au format Mozilla.
- `relever_tests.py` (`sys.monitoring`, `unittest`) et `carte_des_tests.py` (`ast`) instrumentent des tests Python : ils n'ont pas
  d'équivalent direct en Go ; c'est la fonction rendue (`bin/check_all.sh --cible`) qui est le contrat.
- Expressions régulières que le moteur de Go (RE2) ne sait pas lire : `check_project_rules.py:86`, `:89`, `:157`, `:287`, `:291`,
  `:293` ; `console/manuel.py:43` ; `console/tickets.py:23` ; `acceptance/gitops_lan_bootstrap.py:600` ;
  `code/mca_core.py:1139`.

## 5. Tests existants

- 48 modules Python : 17 en boîte blanche pure, 25 mixtes, 5 ou 6 en boîte noire (relevé d'agent). `test_mca_core` : 93
  tests ; `test_mca_controller` : 405 ; `test_console_ui` : 273.
- `test_mca_controller.py` remplace `fastapi`, `kubernetes`, `requests` et `yaml` par de faux modules ; son faux
  `yaml.safe_load` appelle `json.loads`. La pile réelle du contrôleur n'est exercée que par `test_gitops_yaml` (neuf cas joués
  dans l'image locale du contrôleur, sans réseau).
- Les 24 suites shell lancent les vrais scripts avec de faux outils en tête du `PATH` ; une dizaine « sourcent » le Day-0 par
  `MCA_SOURCE_ONLY=1` ou en extraient des fonctions par `sed`.
- `test_controleur_doc.py` compare `docs/architecture/controller.md` au code source Python du contrôleur.

## 6. Banc possible pour l'oracle Python du contrôleur

- Le Python du Mac (3.15.0) n'a aucune des six bibliothèques du contrôleur ; les versions épinglées visent Python 3.12.
- L'image locale des sources courantes existe : `local/mca-controller:src-211e1f195944e6a2` (empreinte recalculée comme
  `code/tests/test_gitops_yaml.py`).
- Sonde non destructive, sans réseau (`container run --rm --network none --no-dns --user 0 … python3 -c …`, 2026-11-22) :
  Python 3.12.15, `linux/aarch64`, `fastapi` 0.111.0, `uvicorn` 0.29.0, `starlette` 0.37.2, `pydantic` 2.14.1, `requests` 2.31.0,
  `PyYAML` 6.0.1 (avec libyaml), `kubernetes` 30.1.0, `cryptography` 43.0.0 ; `git`, `openssl`, `curl`, `bash`, `pip` présents,
  `jq` absent ; écriture possible sous `/var/run/secrets/kubernetes.io/serviceaccount/` ; boucle locale utilisable sans réseau.
  Le conteneur de la sonde a été retiré.
- Lecture YAML constatée dans cette image : `yes` → vrai, `no` → faux, `on` → vrai, `017` → 15, `1:30` → 90, `2026-01-01` → une
  date, `1e3` → le texte `1e3`, `0o17` → le texte `0o17`.
- Lecture du même texte par le Ruby de macOS (`YAML.load` puis `JSON.dump`, comme `yaml2json`, constaté le 2026-11-22) : `yes` →
  vrai, `YeS` → vrai (texte pour PyYAML), `017` → 15, `1:30` → 5 400 (90 pour PyYAML), `2026-01-01` → le texte `2026-01-01`,
  `1e3` → texte, `0o17` → texte, `y` → texte, `1_000` → 1 000, `~` → nul. Le contrat est donc déjà lu de deux façons, par
  l'installation et la recette (Ruby) et par le contrôleur (PyYAML), dès qu'il emploie ces écritures.
- Relevé des écritures dont le sens change entre YAML 1.1 (PyYAML) et YAML 1.2 (bibliothèques Go) dans les fichiers YAML du
  projet : `config/projects.yaml`, les cinq `contract.yaml` (`code/demo-app/`, `code/mca/acceptance/demo-break/`, `demo-mcs-ui/`,
  `demo-ui/`, `demo-vuln/`), `code/gitops/apps-gitops/production/demo-app/kustomization.yaml` et
  `code/gitops/apps-gitops/bases/demo-app/kustomization.yaml` → aucune. Méthode : arbre de Psych, scalaires « plain » sans
  étiquette comparés aux motifs des booléens, entiers, flottants et dates de YAML 1.1, aux formes `1e3` et `0o17` de YAML 1.2, et
  aux clés `<<` et `=` ; un fichier témoin de huit écritures à reconnaître et de deux à ignorer (un `"yes"` cité, un bloc `|`)
  donne le résultat attendu.

## 7. Bibliothèques Go candidates vérifiées le 2026-11-22

Toutes sont open source et existent. Colonnes : licence relevée par GitHub ; dernière version publiée sur le proxy Go et sa date ;
dernière activité du dépôt ; étoiles.

### Écran de la console (remplacer Textual et Rich)

| Candidat | Lien | Licence | Go pur | Dernière version | Activité | Étoiles |
|---|---|---|---|---|---|---|
| Bubble Tea v2 | https://github.com/charmbracelet/bubbletea | MIT | oui | v2.1.2, 2026-11-18 (`charm.land/bubbletea/v2`) | 2026-11-20 | 45 837 |
| Bubbles v2 (composants) | https://github.com/charmbracelet/bubbles | MIT | oui | v2.2.2, 2026-11-20 | 2026-11-22 | 9 070 |
| Lip Gloss v2 (styles, mise en page) | https://github.com/charmbracelet/lipgloss | MIT | oui | v2.1.1, 2026-11-15 | 2026-11-22 | 12 038 |
| Glamour v2 (rendu Markdown) | https://github.com/charmbracelet/glamour | MIT | oui | v2.0.1, 2026-06-12 | 2026-11-01 | 3 762 |
| Huh v2 (formulaires, Oui / Non) | https://github.com/charmbracelet/huh | MIT | oui | v2.0.3, 2026-03-10 | 2026-10-01 | 7 266 |
| teatest (tests, expérimental) | https://github.com/charmbracelet/x | MIT | oui | pseudo-version du 2026-11-22 | 2026-11-22 | 331 |
| tview | https://github.com/rivo/tview | MIT | oui | v0.42.0, 2025-08-27 | 2026-08-11 | 14 154 |
| tcell (socle de tview) | https://github.com/gdamore/tcell | Apache-2.0 | oui | v2.13.10, 2026-05-06 ; v3.6.0, 2026-10-10 | 2026-11-16 | 5 240 |
| gocui | https://github.com/awesome-gocui/gocui | BSD-3-Clause | oui | v1.1.0, 2022-01-13 | 2026-08-25 | 386 |
| termdash | https://github.com/mum4k/termdash | Apache-2.0 | oui | v0.22.0, 2026-06-09 | 2026-09-14 | 3 048 |
| termui | https://github.com/gizak/termui | MIT | oui | (dépôt) | 2025-07-10 | 13 587 |
| creack/pty (pseudo-terminal du noyau) | https://github.com/creack/pty | MIT | oui | v1.1.24, 2024-10-31 | 2026-06-01 | 2 123 |

### Serveur HTTP du contrôleur (remplacer FastAPI et Uvicorn)

| Candidat | Lien | Licence | Go pur | Dernière version | Activité | Étoiles |
|---|---|---|---|---|---|---|
| `net/http` de la bibliothèque standard | https://github.com/golang/go | BSD-3-Clause | oui | livré avec Go 1.27.3 | — | — |
| chi | https://github.com/go-chi/chi | MIT | oui | v5.5.0, 2026-10-14 | 2026-11-07 | 23 140 |
| Gin | https://github.com/gin-gonic/gin | MIT | oui | v1.12.0, 2026-02-28 | 2026-10-10 | 89 564 |
| Echo | https://github.com/labstack/echo | MIT | oui | v4.16.6 et v5.4.7, 2026-11-20 | 2026-11-20 | 32 822 |
| Fiber | https://github.com/gofiber/fiber | MIT | oui | v3.7.0, 2026-11-09 | 2026-11-22 | 40 313 |
| Huma | https://github.com/danielgtaylor/huma | MIT | oui | v2.41.0, 2026-11-17 | 2026-11-21 | 4 550 |

### Signature Ed25519 des requêtes de Woodpecker

| Candidat | Lien | Licence | Go pur | Dernière version | Activité | Étoiles |
|---|---|---|---|---|---|---|
| `crypto/ed25519`, `crypto/x509`, `encoding/pem` (bibliothèque standard) | https://github.com/golang/go | BSD-3-Clause | oui | livré avec Go 1.27.3 | — | — |
| httpsign (RFC 9421 ; celle qu'utilise Woodpecker pour signer) | https://github.com/yaronf/httpsign | Apache-2.0 | oui | v0.6.5, 2026-11-21 | 2026-11-21 | 29 |
| httpsig de Common Fate (RFC 9421) | https://github.com/common-fate/httpsig | MIT | oui | v0.2.1, 2024-11-12 | 2026-04-27 | 11 |
| httpsig de go-fed (ancien brouillon, pas la RFC 9421) | https://github.com/go-fed/httpsig | BSD-3-Clause | oui | (dépôt) | 2024-01-19 | 80 |

### YAML (remplacer PyYAML)

| Candidat | Lien | Licence | Go pur | Dernière version | Activité | Étoiles |
|---|---|---|---|---|---|---|
| go-yaml de l'organisation YAML (`go.yaml.in/yaml/v3`, `/v4`) | https://github.com/yaml/go-yaml | Apache-2.0 | oui | v3.0.6, 2026-10-13 ; v4.0.0, 2026-11-04 | 2026-11-21 | 571 |
| go-yaml d'origine (`gopkg.in/yaml.v3`) | https://github.com/go-yaml/yaml | Apache-2.0 et MIT | oui | v3.0.1, 2022-05-27 | archivé le 2025-04-01 | 7 012 |
| goccy/go-yaml | https://github.com/goccy/go-yaml | MIT | oui | v1.19.2, 2026-01-08 | 2026-04-11 | 2 248 |
| `sigs.k8s.io/yaml` | https://github.com/kubernetes-sigs/yaml | MIT et BSD | oui | v1.6.0, 2025-07-24 | 2025-12-14 | 355 |
| kyaml de Kustomize | https://github.com/kubernetes-sigs/kustomize | Apache-2.0 | oui | v0.21.3, 2026-10-07 | 2026-11-22 | 12 210 |

### Kubernetes (remplacer le client Python `kubernetes`)

| Candidat | Lien | Licence | Go pur | Dernière version | Activité | Étoiles |
|---|---|---|---|---|---|---|
| client-go | https://github.com/kubernetes/client-go | Apache-2.0 | oui | v0.37.2, 2026-10-28 | 2026-11-21 | 9 916 |
| controller-runtime | https://github.com/kubernetes-sigs/controller-runtime | Apache-2.0 | oui | v0.25.3, 2026-11-15 | 2026-11-19 | 2 999 |

### Workers d'IA (remplacer `openhands-sdk`)

| Candidat | Lien | Licence | Langage | Dernière version | Activité | Étoiles |
|---|---|---|---|---|---|---|
| OpenHands SDK (l'existant) | https://github.com/OpenHands/software-agent-sdk | MIT | Python | 1.63.1 sur PyPI (1.53.0 épinglée) | 2026-11-22 | 1 417 |
| Eino | https://github.com/cloudwego/eino | Apache-2.0 | Go | v0.9.23, 2026-11-09 | 2026-11-19 | 13 697 |
| LangChainGo | https://github.com/tmc/langchaingo | MIT | Go | v0.1.15, 2026-10-05 | 2026-11-11 | 9 786 |
| ADK pour Go | https://github.com/google/adk-go | Apache-2.0 | Go | v1.10.0, 2026-11-19 (`google.golang.org/adk`) | 2026-11-20 | 8 991 |
| Genkit (SDK Go) | https://github.com/genkit-ai/genkit | Apache-2.0 | TypeScript et Go | v1.14.0, 2026-10-19 (`github.com/firebase/genkit/go`) | 2026-11-22 | 6 613 |
| Fantasy | https://github.com/charmbracelet/fantasy | Apache-2.0 | Go | v0.48.2, 2026-11-19 | 2026-11-19 | 1 071 |
| SDK MCP officiel pour Go | https://github.com/modelcontextprotocol/go-sdk | MIT, en transition vers Apache-2.0 | Go | v1.8.0, 2026-09-04 | 2026-11-20 | 5 381 |
| mcp-go | https://github.com/mark3labs/mcp-go | MIT | Go | v1.6.0, 2026-11-18 | 2026-11-19 | 9 246 |
| Client OpenAI officiel pour Go | https://github.com/openai/openai-go | Apache-2.0 | Go | v3.105.0, 2026-11-20 | 2026-11-22 | 3 545 |
| go-openai | https://github.com/sashabaranov/go-openai | Apache-2.0 | Go | v1.43.0, 2026-09-29 | 2026-09-29 | 10 811 |

Écarté : Crush (https://github.com/charmbracelet/crush) est sous licence FSL-1.1-MIT, qui n'est pas une licence open source.
Aucun de ces projets Go n'est l'équivalent éprouvé de l'agent de réparation d'OpenHands. Le plus proche est Eino avec ses
extensions (https://github.com/cloudwego/eino-ext, Apache-2.0, actif le 2026-11-20, 840 étoiles) : elles contiennent un éditeur de
fichiers, un exécuteur de commandes en bac à sable, un client MCP et un outil de navigateur (dossier `components/tool/`, constaté le
2026-11-22). L'assemblage, les consignes de réparation et leur réglage sur le modèle local resteraient à faire et à prouver en
recette réelle.

### Autres dépendances relevées, à présenter en Phase 1 dans `semantics.md`

| Besoin | Candidats vérifiés |
|---|---|
| Client HTTP (`requests`, `urllib`) | bibliothèque standard ; https://github.com/go-resty/resty (MIT, v2.17.2) ; https://github.com/hashicorp/go-retryablehttp (MPL-2.0, v0.7.8) |
| TOML (`tomllib`) | https://github.com/BurntSushi/toml (MIT, v1.6.0) ; https://github.com/pelletier/go-toml (MIT, v2.4.3) |
| Expressions régulières hors RE2 | réécriture équivalente des dix motifs ; https://github.com/dlclark/regexp2 (MIT, v1.12.0) |
| Ligne de commande (`argparse`) | bibliothèque standard `flag` ; https://github.com/spf13/cobra (Apache-2.0, v1.10.2) ; https://github.com/alecthomas/kong (MIT, v1.17.0) ; https://github.com/urfave/cli (MIT, v3.14.0) |
| Verrou de fichier (`fcntl`) | `golang.org/x/sys/unix` ; https://github.com/gofrs/flock (BSD-3-Clause, v0.13.2) |
| Git | commande `git` (comme aujourd'hui) ; https://github.com/go-git/go-git (Apache-2.0, v5.19.3) |
| SQLite (`sqlite3`) | https://github.com/mattn/go-sqlite3 (MIT, CGo, v1.14.53) ; https://github.com/ncruces/go-sqlite3 (MIT, Go pur, v0.38.0) ; `modernc.org/sqlite` (Go pur, v1.62.0, hébergé sur GitLab) |
| Diff unifié (`difflib`) | https://github.com/pmezard/go-difflib (portage de `difflib`, v1.0.0 de 2016, dernier mouvement en 2023) |
| Navigateur piloté | https://github.com/mxschmitt/playwright-go (MIT, v0.6401.0) ; https://github.com/chromedp/chromedp (MIT, v0.24.0) ; https://github.com/go-rod/rod (MIT, v0.116.2) |
| Tests de propriétés en Go (plus tard) | https://github.com/flyingmutant/rapid (MPL-2.0, v1.3.0) ; `testing/quick` et le fuzzing de la bibliothèque standard |

Go 1.27.3 est déjà présent sur ce Mac ; sa bibliothèque standard contient `encoding/json/v2` et `encoding/json/jsontext`
(constaté par `go list`), utiles pour écrire du JSON dans un ordre de clés imposé.

## 8. Constats à reporter dans `risks.md` en Phase 1

- La branche locale `main` de ce dossier de travail a 86 commits de retard sur `origin/main` ; son unique commit propre est déjà
  dans `origin/main` sous un autre identifiant (`git cherry`). Le cadrage travaille en HEAD détaché sur `origin/main` et pousse par
  `git push origin HEAD:main`.
- `docs/architecture/controller.md` §2.1 annonce environ 3 450 et 1 180 lignes pour le contrôleur et le cœur ; ils en font 4 344
  et 1 460.
- `docs/testing/strategy.md` parle de 379 tests d'écran ; `code/tests/test_console_ui.py` contient 273 fonctions de test (l'écart
  peut venir des sous-tests ; à établir).
- `bin/check_all.sh` exige Python 3.11 alors que `relever_tests.py` utilise `sys.monitoring`, apparu en 3.12 (relevé d'agent).
- Les relevés de la console héritent de tout l'environnement, sans le retrait des variables `CONFIRM_*` appliqué aux commandes
  (relevé d'agent, `releve.py`).
- La docstring de `catalogue.py:93` annonce trois lignes non lançables, le code en compte quatre (relevé d'agent).
- `docs/architecture/controller.md` §2.4 (document lu par un test) ne liste pas toutes les réponses du code : `GET /api/ui-agent/{job}`
  répond aussi 404 « job inconnu » (`code/mca_controller.py:2435`, recoupé) ; d'après le relevé d'agent, il manque aussi un 409
  de `ui-report`, les 403 « dépôt ou PR inconnu » et, pour `quality-gate`, un 409, un 403 et un 200 « skipped ». Le test
  `test_controleur_doc.py` compare les routes et les états, pas les codes de réponse.
- `trim_merged_shas` (`code/mca_controller.py:3740-3747`, recoupé) retire les premières clés du dictionnaire `merged_shas` en
  comptant sur l'ordre d'insertion ; or `state.json` est écrit avec `sort_keys=True` : après un redémarrage, l'ordre est celui des
  identifiants triés, et ce ne sont plus les fusions les plus anciennes qui partent. Sans effet tant qu'il y a moins de 2 000
  fusions ; c'est un exemple de comportement lié à l'ordre des dictionnaires, à trancher dans `semantics.md`.
- Relevé d'agent sur le contrôleur, à recouper en Phase 1 : toute exception non rattrapée donne un 500 en texte brut (clé `sha`
  absente, `osv_rc` non numérique, service amont en erreur) ; les routes à corps JSON répondent 422 avant le contrôle du jeton ;
  cinq routes `async def` font des appels bloquants ; la boucle attend 60 s après chaque tour (et non toutes les 60 s) ;
  `S.save()` écrit tout l'état avec `fsync` sous le verrou global.
- Plusieurs suites provoquent des pannes en remplaçant des fonctions de Python pendant l'exécution (`os.replace`, `runpy.run_path` :
  `code/tests/test_gitops_prepare.sh:285-415`, `:875-884`). `docs/testing/strategy.md` pose qu'aucun interrupteur de simulation
  n'est ajouté au produit : prouver en Go les mêmes coupures (écriture atomique, reprise après SIGKILL) demandera un autre moyen, à
  décider dans `semantics.md` et `test-strategy.md`.
- Le contrat est lu par deux lecteurs qui ne s'accordent pas sur toutes les écritures (Ruby dans l'installation et la recette,
  PyYAML dans le contrôleur : §6) ; aucun fichier livré n'en emploie, mais un contrat écrit par l'administrateur le pourrait. L'écart
  préexiste à la migration et reste tel quel ; sa correction se propose à part.
- `mutmut` 3 tire PyYAML 6.0.4 (par `libcst`) : installé à côté du PyYAML 6.0.1 de l'image du contrôleur, il ne doit jamais se
  trouver sur le chemin d'import du contrôleur qui sert de référence (§9).

## 9. Outils de mesure des tests de contrat (Python)

Relevé le 2026-11-22 sur PyPI ; dernière version de chaque outil. « Exigés en plus » compte les paquets que l'outil installe avec
lui en plus des autres outils de la ligne « socle », relevés de proche en proche pour Python 3.15 sur macOS et pour Python 3.12 sur
Linux : les listes sont les mêmes dans les deux cas. Tous les paquets compilés ont une roue prête pour les deux cibles
(`libcst`, `setproctitle`, PyYAML, `aiohttp`, `multidict`, `propcache`, `yarl`, SQLAlchemy ; `frozenlist` par sa roue universelle) :
aucun compilateur n'est nécessaire.

| Outil | Lien | Licence | Dernière version | Exigés en plus | Remarque |
|---|---|---|---|---|---|
| socle : `coverage`, `pytest`, `hypothesis` | https://github.com/coveragepy/coveragepy, https://github.com/pytest-dev/pytest, https://github.com/HypothesisWorks/hypothesis | Apache-2.0, MIT, MPL-2.0 | 7.17.4 (2026-11-20), 9.2.0 (2026-10-27), 6.170.17 (2026-11-20) | 5 : `iniconfig` 2.3.1, `packaging` 26.3, `pluggy` 1.7.0, `pygments` 2.21.0, `sortedcontainers` 2.4.0 | `coverage` suit un programme lancé à part : `[run] patch = subprocess`, `sigterm = true` (`coverage/config.py:426`, `:431`) |
| `mutmut` 3 | https://github.com/boxed/mutmut | BSD-3-Clause | 3.8.1 (2026-10-28) | 11 : `click` 8.5.1, `libcst` 1.9.0, `markdown-it-py` 4.3.0, `mdit-py-plugins` 0.7.0, `mdurl` 0.1.2, `platformdirs` 4.14.8, PyYAML 6.0.4, `rich` 15.0.0, `setproctitle` 1.3.8, `textual` 8.2.8, `typing-extensions` 4.16.0 | ne relie un test au code que dans son propre processus (ci-dessous) |
| `mutmut` 2 | https://github.com/boxed/mutmut | BSD | 2.5.1 (2024-08-15, sources seulement) | 7 : `click`, `glob2`, `junit-xml`, `parso`, `pony`, `six`, `toml` | modifie le fichier sur le disque et lance une commande de test au choix ; ligne arrêtée, un essai à la fois |
| Cosmic Ray | https://github.com/sixty-north/cosmic-ray | MIT | 8.9.0 (2026-11-10) | 25 : `aiohappyeyeballs`, `aiohttp`, `aiosignal`, `anybadge`, `attrs`, `click`, `decorator`, `exit-codes`, `frozenlist`, `gitdb`, GitPython, `idna`, `markdown-it-py`, `mdurl`, `multidict`, `parso` 0.8.7, `propcache`, `rich`, `smmap`, SQLAlchemy 2.1.9, `stevedore`, `toml`, `typing-extensions`, `yarl`, `yattag` | modifie le fichier sur le disque et lance une commande de test au choix ; travailleurs en parallèle ; Python déclaré de 3.9 à 3.13 |

- Les quatre outils de l'accord (le socle et `mutmut` 3) tirent ensemble seize paquets.
- `mutmut` 3.8.1 : pendant la collecte, `record_trampoline_hit` note la fonction touchée dans la mémoire du processus des tests
  (`mutmut/stats.py:150-171`) ; `run_stats_collection` s'arrête si aucun test n'est relié à aucune fonction
  (`mutmut/__main__.py:319-350`, « Stopping early, because we could not find any test case for any mutant ») ; l'erreur à activer
  se lit dans `MUTANT_UNDER_TEST` (`mutmut/mutation/trampoline.py:54`), qu'un sous-processus hérite, mais ce qu'il touche ne
  remonte pas. Un test qui lance le programme à part ne relie donc aucune fonction : `mutmut` ne le compte pas.
- Cosmic Ray 8.9.0 : `use_mutation` écrit l'erreur dans le fichier (`cosmic_ray/mutating.py:98`) et le remet à la sortie ;
  `run_tests` lance la commande de test dans un sous-processus avec `PYTHONDONTWRITEBYTECODE=1` (`cosmic_ray/testing.py:56`) ;
  `HttpDistributor` répartit les essais entre travailleurs (`cosmic_ray/distribution/http.py:34`). Son analyseur `parso` 0.8.7 lit
  au plus la grammaire de Python 3.14 (`parso/grammar.py:245`).
- Aucun de ces outils n'est installé : `.local/venv-tube-migration/` n'existe pas.

## 10. Compiler pour Linux et macOS depuis les deux systèmes

Go distingue la machine de compilation de la cible (`GOOS`, `GOARCH`). Sa chaîne standard prend en charge les quatre directions avec du code compatible et `CGO_ENABLED=0`. Si une dépendance impose cgo, la compilation croisée exige aussi un compilateur C et les bibliothèques de la cible. SQLite pour la restauration est le point identifié au §7. Le pilote `modernc.org/sqlite` fournit une option sans cgo. Sources : https://go.dev/doc/install/source#environment, https://pkg.go.dev/cmd/cgo et https://pkg.go.dev/modernc.org/sqlite.

Sonde indépendante du futur code MCA, sur FastBookPro à la révision `16eee5fb`, hors cluster. Go 1.27.3 sur macOS arm64 a compilé la commande standard `cmd/gofmt` pour `darwin/arm64` et `linux/arm64`, avec `CGO_ENABLED=0`, `GOTOOLCHAIN=local` et `GOPROXY=off`. La commande `file` identifie respectivement Mach-O arm64 et ELF aarch64. Les deux binaires ont exécuté `-h` avec un code de sortie 0, sur macOS et dans un conteneur Debian Linux arm64 jetable sans réseau. La compilation depuis Linux relève ici de la documentation de Go. Les exécutables MCA et leurs dépendances finales resteront à compiler depuis chaque système et à exécuter sur leurs cibles. L’installation de la plateforme Linux relève du parcours distinct de la question 1.

## 11. Ce qui reste hors Go après les décisions 1.2, 8.2 et 9.4

Le périmètre décidé inclut le Python de fonctionnement propre à MCA, même embarqué ou envoyé par SSH (§3), le banc GitOps, les états et le Day-0. Ce dernier inclut `--verify`. Les noms de commandes et les sorties consommées par les scripts restent des contrats.

| Élément | Situation après ces décisions |
|---|---|
| Autres scripts et commandes générées par MCA | Le plan porte en Go la logique MCA des scripts et des pipelines générés. Les interfaces imposées par les outils restent utilisables. |
| Ruby propre à MCA | Les traitements MCA écrits en Ruby passent en Go, en vérifiant les comportements existants des deux lecteurs YAML (§6). |
| JavaScript propre à MCA | Le JavaScript du navigateur et le pilotage Playwright restent en JavaScript, notamment les pilotes de recette et le contrôle des deux installations Node dans l’image. |
| Tests et projets exemples | Le banc MCA passe en Go. Les versions Python et Go coexistent pendant la comparaison. Le plan rattache chaque ancien test à son contrat ou à un test Go ; les exemples et tests JavaScript du navigateur gardent leur usage de démonstration. |
| Logiciels tiers | OpenHands garde son moteur Python. Playwright, son serveur MCP et le navigateur gardent leurs dépendances. Les services et outils de la plateforme gardent leur implémentation amont. La plateforme Linux autonome demande aussi de vérifier les solutions pour l’hébergement du cluster et le service de modèle local aujourd’hui utilisés sur Mac. |
| Configuration et stockage | Manifestes Kubernetes/Argo CD, modèles Helm, contrats YAML, JSON, TOML, Dockerfiles, SQL et documents lus par le produit gardent les formats attendus de leurs consommateurs. Les noms de clés, arguments de commandes et échanges HTTP entre systèmes nécessitent des contrôles de contrat en plus du compilateur. |

## 12. Compléments pour les arbitrages Linux autonome et OpenHands (2026-11-22)

Recherches documentaires en ligne (sans installation ni test sur machine Linux) pour instruire les quatre choix ouverts d'`architecture.md` § « Linux autonome et fabrication » :

### OpenHands (`openhands-agent-server`)

- Le dépôt `OpenHands/software-agent-sdk` sépare quatre paquets Python : `openhands-sdk`, `openhands-tools`, `openhands-workspace` et `openhands-agent-server` (serveur FastAPI exposant une API REST et WebSocket, lancé par `python -m openhands.agent_server --host 127.0.0.1 --port 8000`).
- Authentification par en-tête `X-Session-API-Key` (`OH_SESSION_API_KEYS_0`), chiffrement des secrets persistés par `OH_SECRET_KEY`.
- Routes principales vérifiées dans la documentation officielle : santé (`/health`, `/alive`, `/ready`, `/server_info`), conversations (`POST /api/conversations`, `GET /api/conversations/{id}`, `POST /api/conversations/{id}/events`, `GET /api/conversations/{id}/events`, `POST /api/conversations/{id}/secrets`), exécution dans l'espace de travail (`POST /api/bash/execute_bash_command`, `/api/file/...`) et flux temps réel (`WS /sockets/events/{conversation_id}`).
- Dans l'architecture de MCA, un Job de réparation ou d'inspection UI tourne déjà dans un pod isolé (NetworkPolicy bloquant l'API Kubernetes via `netpol-gate`, `/workspace` dédié, navigateur Playwright dédié pour l'UI). Exécuter `openhands-agent-server` en local dans le pod du Job (éphémère, boucle locale `127.0.0.1`) conserve exactement cette frontière d'isolation sans exposer de service partagé entre projets.

### Hébergement Kubernetes hors ligne sur Linux autonome (`k3s`, `kind`, `k3d`)

- **k3s (natif Linux, sans Docker)** : service `systemd` unique avec `containerd` embarqué ; fournit CoreDNS, Traefik, ServiceLB et `local-path` par défaut (même distribution Kubernetes que les nœuds `kiac` actuels sur Mac). Installation hors ligne officielle en trois artefacts : binaire `k3s`, `install.sh` (`INSTALL_K3S_SKIP_DOWNLOAD=true`) et archive `k3s-airgap-images-<arch>.tar.zst` déposée dans `/var/lib/rancher/k3s/agent/images/` (chargement automatique des `.tar`/`.tar.zst` d'application au démarrage, ou `k3s ctr images import`). Sur RHEL/Rocky avec SELinux actif, exige en plus les paquets RPM `container-selinux` et `k3s-selinux`.
- **kind (Kubernetes dans Docker ou Podman)** : requiert Docker ou Podman installé hors ligne sur l'hôte ; image unique `kindest/node` embarquant CoreDNS, kindnet et `local-path`, chargement d'images par `kind load image-archive`. Ne fournit pas de contrôleur Ingress ni de LoadBalancer par défaut.
- **k3d (k3s dans Docker)** : requiert Docker sur l'hôte et impose deux couches d'images hors ligne (trois images Docker hôte `rancher/k3s`, `k3d-proxy`, `k3d-tools` + l'archive `k3s-airgap-images` à l'intérieur).

### Moteur local d'IA sous Linux (`llama-server`, `vLLM`, `Ollama`)

- **`llama-server` (`llama.cpp`)** : binaire C++ autonome sans télémétrie, modèle en un fichier `.gguf`, fonctionne sur NVIDIA CUDA, AMD ROCm/Vulkan, hybride GPU+CPU (`-ngl`, `--n-cpu-moe`) ou CPU seul. API compatible OpenAI (`/v1/chat/completions`, `/v1/models`), prise en charge native du gabarit Jinja et de la séparation du raisonnement Qwen3 (`--jinja`, `--reasoning-format deepseek`, `--no-context-shift`). Limite connue : `tool_choice` nommé partiellement supporté selon le gabarit, mais `auto`/`none` fonctionne.
- **vLLM** : meilleure conformité OpenAI pour `tool_choice` (`auto`, `required`, nommé), parseurs dédiés Qwen3 (`--reasoning-parser qwen3`, `--tool-call-parser hermes` ou `qwen3_xml`) et cache de préfixe (`--enable-prefix-caching`) utile aux boucles d'agent. Limites : exige un GPU où tout le modèle tient en VRAM (pas de débordement fluide sur RAM), dépendance Python/CUDA lourde à livrer hors ligne et variables explicites requises pour couper télémétrie et Hub (`HF_HUB_OFFLINE=1`, `TRANSFORMERS_OFFLINE=1`, `VLLM_NO_USAGE_STATS=1`, `DO_NOT_TRACK=1`).
- **Ollama** : installation simple et transfert du dossier `OLLAMA_MODELS` hors ligne (`OLLAMA_NO_CLOUD=1`), mais deux limites notables pour les agents : fenêtre de contexte réduite par défaut à 4 096 jetons sous 24 Gio de VRAM (non modifiable par requête OpenAI ; exige `OLLAMA_CONTEXT_LENGTH` côté service) et `tool_choice` non pris en charge sur `/v1/chat/completions`.

### Machine Linux cible réellement inspectée (`ssh miniserver`, 2026-11-22, lecture seule)

Relevé direct en lecture seule sur la machine cible `miniserver` désignée par l'utilisateur (aucune modification ni installation effectuée) :

- **Système** : `Ubuntu 26.04.1 LTS (Resolute Raccoon)`, noyau `Linux miniserver 7.3.5-1-t2-resolute #1 SMP PREEMPT_DYNAMIC x86_64 GNU/Linux` (Mac mini Intel T2 sous Linux).
- **Processeur** : `Intel(R) Core(TM) i7-8700B CPU @ 3.20GHz`, 6 cœurs physiques, 2 threads par cœur (`12` CPU logiques), architecture **`x86_64` (`linux/amd64`)**.
- **Mémoire et disque** : `61 GiB` RAM (`60 GiB` disponibles), `2.0 GiB` swap ; `/dev/nvme0n1p2` `111 GiB` (`93 GiB` disponibles sur `/`).
- **Réseau** : Wi-Fi `wlp3s0` (`192.168.1.100/24`), Tailscale `tailscale0` (`100.89.130.83/32`).
- **Compte et droits** : `uid=1000(fire)` membre du groupe `sudo`, `sudo -n true` → `NO` (mot de passe demandé, donc les commandes privilégiées d'installation `k3s` ou `/etc/hosts` passent par l'utilisateur selon `AGENTS.md` §1).
- **Outils présents** : `systemctl`, `sudo`, `git 2.53.0`, `curl`, `jq`, `python3`.
- **Outils absents (à prévoir à l'installation ou hors ligne)** : `go`, `kubectl`, `helm`, `k3s`, `docker`, `podman`, `sqlite3`, `node`, `npm`.
- **Conséquence directe pour la matrice de compilation et d'images** :
  - `darwin/arm64` (outils Go sur le Mac Apple Silicon) ;
  - `linux/arm64` (conteneurs sur le Mac Apple Silicon) ;
  - **`linux/amd64`** (outils Go **et** conteneurs sur `miniserver` Ubuntu 26.04.1 LTS).
- **Conséquence directe de la décision 14 (API externe compatible OpenAI, pas d'IA interne sur Linux)** :
  - Aucun moteur LLM local ni fichier modèle multi-Go à installer sur `miniserver` ;
  - `LLM_BASE_URL` pointe vers une API compatible OpenAI externe (ou un Mac du LAN/Tailscale exposant oMLX), avec clé API injectée par Secret Kubernetes ;
  - La `NetworkPolicy` des pods workers sur Linux doit autoriser la sortie vers l'adresse/port de cette API externe (et DNS si nom de domaine) tout en maintenant le blocage strict de l'API Kubernetes (`netpol-gate`, `C-069`).
