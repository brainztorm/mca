Ce document établit l'état des lieux fonctionnel et technique, les mesures de faisabilité sur le banc `MacStudio2` et l'inventaire des écarts de spécification à corriger pour livrer le Quick Start UAT d'interface autonome de la console, les tests d'interface en chaîne CI/CD et le navigateur de réparation d'MCA-62.

---

## 1. Contexte fonctionnel et périmètre complet d'MCA-62

MCA-62 regroupe désormais **deux jalons complémentaires** (décisions des 14/10/2026 et 18/11/2026, voir `issue.md`, `comments.md` et `docs/manuals/administrator/business-rules.md` §`R4`) :

1. **Premier jalon — Quick Start UAT d'interface autonome dans la page Tests (`Recette`) de la console** :
   - ouvre une **fenêtre Chromium dédiée** sur le Mac (selon l'ordre de préférence de `R17` : Chromium, Brave, Google Chrome) et montre en direct l'IA locale (`oMLX`) piloter `demo-app` avec Playwright ;
   - démontre **le cas normal** et **le cas de régression** (un seul clic sur « Ajouter » soumet le formulaire deux fois et crée deux lignes identiques, alors que les tests unitaires applicatifs passent toujours avec une requête par action) ;
   - publie dans une **issue du Forgejo de la plateforme** (`ci-admin/demo-app`, unique stockage durable exigé par `R4`) les assertions Playwright, le constat de l'IA et la capture d'écran en pièce jointe, affiche le lien de l'issue dans la console et signale explicitement toute publication incomplète.
2. **Deuxième jalon — Phase 2 complète dans la chaîne CI/CD et navigateur dans l'image de réparation** :
   - validation des PR avant mise en production par deux étages après `preview-ready` : **tests Playwright déterministes** (`playwright-fixed`) et **inspection visuelle confinée par l'IA** (`ui-agent-request`, via `@playwright/mcp` sans terminal ni accès disque applicatif, avec recalcul déterministe de `must_observe`) ;
   - **navigateur intégré à l'environnement de réparation** pour que l'agent IA reproduise et vérifie localement les tests Playwright avant de soumettre son correctif (fin de la réparation « à l'aveugle ») ;
   - respect intégral de la règle `R4` (MCA-96) : sur une PR de sécurité Renovate retirant au moins une faille (`security-first`), un échec persistant de l'interface après 3 essais IA n'empêche pas la promotion en mode `mca-degraded` dès lors que les tests unitaires passent et que l'application démarre ;
   - rejeu en conditions réelles des scénarios d'interface (MCA-101, MCA-20, MCA-26) et vérification du correctif sur le rapport d'agent parfois jugé absent.

Entre le report initial (MCA-94, 14/10/2026) et aujourd'hui, la plateforme a évolué sur trois axes structurants pris en compte ici :

- **Gouvernance GitOps commune entre le master et le slave** (MCA-310, MCA-350 ; règles `R11`, `R12`, `R15`, `R17`, `R18`) : `config/projects.yaml` est copié à l'installation dans `infra-gitops` (`mca/governance/files/projects.yaml`) et gouverné ensuite par PR sur le master.
- **Quick Start UAT MCA MCS guidé et isolé sur `demo-break`** (`docs/testing/acceptance/user-acceptance-plan.md`, `code/mca/console/scenarios/quick_start.toml`) : la démonstration phare s'exécute sur `demo-break` mais lève la Pause (`bin/pace_mca.sh on`), ce qui active simultanément Renovate sur `demo-app`.
- **Tolérance à l'indisponibilité d'oMLX** (MCA-371 ; règle `R13`) : `code/mca/workers/llm_preflight.py` distingue déjà l'indisponibilité d'oMLX (`code 3`) et contrôle à la fois `OMLX_CODE_MODEL` et `OMLX_UI_MODEL`.

---

## 2. Faisabilité matérielle, disque, mémoire et hors-ligne (banc `MacStudio2`)

Les relevés non destructifs effectués sur le banc `MacStudio2` le `2026-11-18` lèvent complètement le blocage matériel qui avait motivé MCA-94 :

| Critère | État au report du 14/10/2026 (MCA-94) | Relevé sur `MacStudio2` (2026-11-18) | Verdict |
|---|---|---|---|
| Processeur et mémoire hôte | Mac ARM64 sous contrainte disque | **32 cœurs ARM64**, **512 Gio de RAM** | Très large marge |
| Espace disque libre (`/System/Volumes/Data`) | 15 à 42 Gio libres (96–99 % plein) | **417 Gio libres** sur 926 Gio (54 % utilisés) | Blocage disparu |
| Moteur Apple `container` | Snapshotter sensible à la saturation | `container` **1.5.0** actif (26 images en magasin) | Opérationnel |
| Navigateur local pour la fenêtre dédiée de la console (`R17`) | Non vérifié | `/Applications/Google Chrome.app/Contents/MacOS/Google Chrome` présent et géré par `code/mca/console/navigateurs.py` | Opérationnel sans installation |
| Image de base `mcr.microsoft.com/playwright:v1.64.0-noble` | À télécharger | **Déjà présente** dans `.local/offline-images/` (**915 Mio** `.tar`), condensat SHA-256 épinglé dans `bin/offline_images_download_script_kiac_mca.sh:81` | Aucun téléchargement lourd supplémentaire |
| Modèle d'inspection `OMLX_UI_MODEL` | `Qwen3.5-9B-MLX-4bit` | Identique à `OMLX_CODE_MODEL` dans `config/mca.env:19-22` (un seul modèle chargé dans oMLX) | Zéro empreinte VRAM supplémentaire |

### 2.1 Poids mesuré des images locales et non-duplication d'images

Archives présentes dans `.local/offline-images/` sur `MacStudio2` :

| Archive d'image (`.local/offline-images/`) | Taille `.tar` mesurée | Contenu principal |
|---|---|---|
| `mcr.microsoft.com_playwright_v1.64.0-noble.tar` | **915 Mio** | Ubuntu 24.04 ARM64 + Node 20 + Python 3.12 + navigateurs Playwright 1.64.0 |
| `mca-repair-node_1.0.tar` | **568 Mio** | `python:3.12-bookworm` + Node 20.12.2 + `openhands-sdk==1.53.0` + `openhands-tools==1.53.0` |
| `mca-controller_1.0.tar` | **384 Mio** | Contrôleur FastAPI + clients Kubernetes + OSV |
| `sonar-scanner-cli_11.2.tar` | **125 Mio** | JRE + SonarScanner CLI |
| `mca-ci-tools_1.0.tar` | **25 Mio** | Alpine + `git`, `curl`, `jq`, `crane` |
| `mca-ui-runner_1.0.tar` *(à construire depuis `Dockerfile.ui-runner`)* | **≈ 1,35 à 1,50 Go** *(estimé, 1,4 Go relevé dans `legacy/MCA_review.md:698`)* | Base Playwright 1.64.0 + `openhands-sdk==1.53.0` + `@playwright/test@1.64.0` + `@playwright/mcp@0.0.83` + Chromium MCP |

Comparer `code/images/locks/repair-node.pip.txt` et `code/images/locks/ui-runner.pip.txt` montre que `ui-runner` contient **déjà** Python 3.12, Node 20, `git`, `openhands-sdk==1.53.0`, `@playwright/test@1.64.0`, `@playwright/mcp@0.0.83` et les deux révisions de Chromium vérifiées à la construction par `code/images/mca-browser-check.js`. Le relevé des deux verrous donne 191 contraintes dans repair-node et 138 dans ui-runner, 53 noms présents seulement dans repair-node et 16 versions différentes parmi les noms communs. Le coût de l’ajout de `openhands-tools==1.53.0` dépend de la résolution dans la base UI. Il faut ensuite embarquer `run_repair.py`, `llm_preflight.py` et le lanceur local, puis mesurer l’image construite.

Ajouter ces éléments dans `Dockerfile.ui-runner` évite de dupliquer deux images Chromium de ~1,4 Go chacune (+1,4 Go économisés dans `.local/offline-images/`, ~2,5 Go dans le magasin `container` et ~2,8 Go dans les VM K3s) tout en gardant `mca-repair-node` légère (568 Mio) pour les projets sans interface.

---

## 3. Faisabilité technique du premier jalon (Quick Start UAT d'interface autonome dans la console)

L'inspection de `code/mca/console/` et `code/demo-app/` confirme que toutes les fondations nécessaires existent déjà :

1. **Page Tests (`RecetteScreen`) et scénarios de la console** :
   - `code/mca/console/scenario.py:16-22` déclare la liste `QUICK_STARTS` affichée dans `RecetteScreen` (`code/mca/console/ui/ecrans.py:703`) et exécutée en mode écran ou en ligne de commande (`bin/console_mca.sh recette <id> --fil|--json [--repondre-oui] [--pas-a-pas]`).
   - Ajouter `ID_QUICK_START_UI = "quick-start-ui"` avec son fichier `code/mca/console/scenarios/quick_start_ui.toml` rend le Quick Start immédiatement lançable depuis la page Tests de la console comme depuis le terminal, sans modifier l'architecture de Textual.
2. **Fenêtre Chromium dédiée sur le Mac sans installation globale (`R16`, `R17`)** :
   - `code/mca/console/navigateurs.py` sait déjà détecter le navigateur selon l'ordre exact de `R17` (`Chromium`, `Brave Browser`, `Google Chrome`, puis replis), isoler son profil dans `.local/navigateurs/<cible>`, tracer le processus possédé (`instance.json` avec PID + `lstart` + commande complète) et le refermer proprement (`fermer_instance`) sans jamais toucher aux fenêtres personnelles de l'utilisateur.
   - En ouvrant cette fenêtre dédiée avec `--remote-debugging-port=<port_libre_127.0.0.1>` et en installant localement dans `.local/ui-playwright/` (attribut de la plateforme au sens de `R16`, comme `.local/venv-console/`) les paquets verrouillés de `code/images/playwright-test/package-lock.json` avec `PLAYWRIGHT_SKIP_BROWSER_DOWNLOAD=1`, Playwright (`chromium.connectOverCDP`) pilote directement **cette fenêtre visible** sans télécharger de navigateur supplémentaire ni rien installer globalement sur le Mac (avec repli headless lorsque `--repondre-oui` tourne sans écran).
3. **Régression de double soumission sur `demo-app` (`code/demo-app/app.js`, `tests-ui/tasks.spec.js`)** :
   - Dans `code/demo-app/app.js:27-29`, le formulaire `<form method="post" action="/tasks">` contient `<button type="submit" id="add">Ajouter</button>`.
   - En mode régression, l'ajout d'un écouteur client sur `#add` appelant `form.submit()` sans `preventDefault()` provoque deux requêtes `POST /tasks` lors d'un seul clic utilisateur dans le navigateur et crée **deux lignes `<li>` identiques**, tandis que `npm test` (`code/demo-app/test.js`, qui envoie des requêtes HTTP unitaires directes) reste **100 % vert**.
   - Dans `code/demo-app/tests-ui/tasks.spec.js:9-14`, l'assertion actuelle se limitait à `toContainText('tâche playwright')` : la renforcer avec `toHaveCount(1)` sur l'élément filtré avant et après `page.reload()` détecte immédiatement le doublon.
4. **Publication durable dans une issue Forgejo avec capture en pièce jointe (`R4`)** :
   - Forgejo 16.0.2 fournit nativement `POST /api/v1/repos/{owner}/{repo}/issues` puis `POST /api/v1/repos/{owner}/{repo}/issues/{index}/assets?name=<fichier.png>` (multipart `attachment`) et `PATCH /api/v1/repos/{owner}/{repo}/issues/{index}` pour référencer l'URL de la pièce jointe directement en Markdown dans le corps de l'issue, suivi d'une relecture `GET` vérifiant la présence effective du corps complet et d'au moins un asset non vide (toute absence déclenchant un verdict explicite de **publication incomplète**).

---

## 4. État détaillé du code de la chaîne CI/CD (deuxième jalon) et six écarts identifiés

```mermaid
flowchart LR
    subgraph Existant["Déjà présent et testé hors cluster"]
        C1["code/mca_core.py<br/>validate_ui(), ui_steps(), build_repair_prompt()"]
        C2["code/images/Dockerfile.ui-runner<br/>mca-browser-install.sh / check.js"]
        C3["code/mca/workers/run_ui_agent.py<br/>MCP Playwright + double contrôle must_observe"]
        C4["code/demo-app/<br/>playwright.config.js + tests-ui/*.spec.js"]
        C5["networkpolicies.yaml<br/>ui-preview-egress (port 80 vers preview)"]
    end
    subgraph Ecarts["Écarts identifiés à combler (E1 à E6)"]
        E1["E1 : repair_failed() escalade UI<br/>au lieu de déroger en security-first"]
        E2["E2 : run_repair.py sans serveur local<br/>ni exécution Playwright avant patch"]
        E3["E3 : values-published.yaml sans uiRunner<br/>si aucun projet n'a ui: au Day-0"]
        E4["E4 : concurrence oMLX si demo-app<br/>active ui.ai pendant Quick Start MCS"]
        E5["E5 : ui.ai absent ou required:false<br/>mal géré dans core et controller"]
        E6["E6 : MessageEvent texte dans run_ui_agent.py<br/>et STEP_LABELS incomplets"]
    end
    Existant --> Ecarts
```

### Écart E1 (critique) — `repair_failed()` viole la règle `R1`/`R4` (`security-first`) quand la réparation ne produit pas de patch

Dans `code/mca_controller.py` :
- lorsqu'une PR Renovate retirant ≥ 1 faille échoue sur `playwright-fixed` ou `ui-agent-request` au 1er passage, `handle_failure()` (lignes 3164–3170) détruit la préproduction et lance `start_repair()` ;
- si les 3 essais de réparation renvoient `status == "no_patch"` (cas systématique pour un bogue d'interface insoluble dès que `run_repair.py` vérifie Playwright localement avant de soumettre !), atteignent `INFRA_RETRY_LIMIT` ou produisent un diff rejeté, `worker_patch_report()` appelle `repair_failed()` (lignes 405–423) — et `reconcile_once()` (ligne 3976) appelle `escalate()` sur Job perdu ;
- or `repair_failed()` ne pose une dérogation avec `restart_pipeline()` **que pour `step == "quality-gate"`** et escalade inconditionnellement `playwright-fixed` et `ui-agent-request` ! (`UiToleranceTests` dans `code/tests/test_mca_controller.py:1207` ne l'avait pas vu car il pré-remplissait `attempts=MAX_FIX_ATTEMPTS` avant `pipeline_failed()`.)

### Écart E2 (critique) — Exécution locale de Playwright dans `run_repair.py` sans préproduction ni modification de `playwright.config.js`

Dans le pod `repair` (`readOnlyRootFilesystem: True`, `/workspace` 2 Gio, `/tmp` 1 Gio, pas d'accès réseau à `preview-*`, `playwright.config.js` dans `paths.forbidden`), `run_repair.py` doit fournir `/usr/local/bin/mca-ui-test` démarrant l'application candidate sur `127.0.0.1:<port_libre>` dans son propre groupe de processus, attendant `HTTP 200` sur `runtime.health_path`, lançant `playwright test` avec sorties sous `.mca/playwright/` (déjà exclu de git), puis tuant le groupe de processus, avec mémoire du Job portée à `3Gi`.

### Écart E3 — Compatibilité avec la gouvernance GitOps master / slave (`R11`, `R12`)

`bin/offline_images_download_script_kiac_mca.sh:169` et `bin/mca-init-day0-kiac_mca.sh:786,2000` omettent `mca-ui-runner` et `images.uiRunner` de `values-published.yaml` si aucun projet n'active `ui:` au Day-0, ce qui bloque toute activation ultérieure par PR GitOps (`ci/woodpecker/pr/infra-check` en échec). En phase 2, `mca-ui-runner` doit être systématiquement construite et publiée dans `values-published.yaml` sur le master et sur le slave.

### Écart E4 — Concurrence oMLX pendant le Quick Start MCS si `demo-app` active `ui.ai` par défaut

Pendant `bin/console_mca.sh recette quick-start` (`demo-break`), `bin/pace_mca.sh on` lève la Pause et déclenche aussi les PR Renovate de `demo-app`. L'arbitrage n° 1 tranché par l'utilisateur le 18/11/2026 (Option `1.1`) résout proprement ce point : `demo-app` et `demo-break` restent à 12 étapes par défaut, le premier jalon pilote `demo-app` à la demande via `quick-start-ui`, et le second jalon démontre la chaîne CI/CD complète à 14 étapes sur un projet dédié `demo-ui`.

### Écart E5 — Mode « Playwright seul sans inspection IA » (`ui.ai` omis ou `ui.ai.required: false`) incomplet

`ui_steps()` (`code/mca_core.py:782-806`), `ui_agent_request()` (`code/mca_controller.py:1720-1721`, `KeyError: 'ai'` si `ui.ai` est omis) et `validated_conditions()` (`code/mca_controller.py:3290-3291`) exigent toujours `ui-agent-request`. Introduire `ui_ai_enabled(project)` permet de supporter proprement un contrat avec Playwright seul (13 étapes, zéro appel oMLX) comme un contrat complet (14 étapes).

### Écart E6 — Extraction du bloc `<report>` dans `run_ui_agent.py` (constat `F29`) et `STEP_LABELS`

Dans `code/mca/workers/run_ui_agent.py:119-143,243-255`, un appel à `finish` (`ActionEvent`) est lu sans échappement dans `agent-report`, mais un message texte final assistant (`MessageEvent`, `event.llm_message.content`) passe encore par `model_dump_json()` et `json.loads()` sans `strict=False`, ce qui casse les sauts de ligne échappés et fait juger le rapport « absent ». Extraire directement `event.llm_message.content` dans `agent-report` + `strict=False` partout élimine ce défaut ; `STEP_LABELS` (`code/mca_core.py:1347`) reçoit aussi les libellés français de `playwright-fixed` et `ui-agent-request`.
