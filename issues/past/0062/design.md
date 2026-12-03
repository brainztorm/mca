Ce document définit la conception fonctionnelle et les spécifications techniques complètes des deux jalons d'MCA-62 (Quick Start UAT d'interface autonome dans la console avec preuve par issue Forgejo, puis tests d'interface en chaîne CI/CD et navigateur dans l'agent de réparation), et consigne la décision d'arbitrage de l'utilisateur du 18/11/2026 (Option `1.1`).

---

## 1. Conception fonctionnelle cible

### 1.1 Premier jalon — Quick Start UAT d'interface autonome dans la page Tests de la console et preuve dans Forgejo (`R4`)

Depuis la page **Recette** (page des tests) de `bin/console_mca.sh` — ou en ligne de commande via `bin/console_mca.sh recette quick-start-ui --fil` — un quatrième parcours guidé autonome démontre directement à l'écran la valeur des tests d'interface pilotés par Playwright et l'IA locale sur `demo-app`, sans modifier le contrat permanent de `demo-app` :

1. **Fenêtre Chromium dédiée visible à l'écran** : la console ouvre une fenêtre dédiée du navigateur du Mac (selon l'ordre de préférence de `R17` : Chromium, Brave, Google Chrome ; repli headless uniquement en mode automatique sans écran `--repondre-oui`) avec un profil isolé appartenant à la plateforme (`R16`), et la referme proprement à la fin du test.
2. **Deux variantes rejouées coup sur coup sur `demo-app`** :
   - **Cas normal** : les tests unitaires applicatifs (`npm test`) passent ; dans la fenêtre Chromium visible, l'IA locale (`oMLX`) et Playwright ouvrent `/tasks`, saisissent une nouvelle tâche, cliquent une seule fois sur « Ajouter », rechargent la page et constatent qu'**un seul exemplaire** de la tâche figure dans la liste (assertions Playwright vertes + constat IA conforme + capture d'écran `normal.png`).
   - **Cas de régression (double soumission au clic sur « Ajouter »)** : un seul clic sur le bouton « Ajouter » soumet le formulaire deux fois côté navigateur et crée **deux lignes identiques**. Les tests applicatifs (`npm test`, une requête HTTP par test) continuent pourtant à passer au vert ! Dans la fenêtre Chromium visible, Playwright vérifie qu'après soumission et après rechargement un seul exemplaire est présent (`1 attendu, 2 reçus` → **échec détecté**), l'IA locale constate le doublon, et la capture `regression.png` montre visiblement les deux lignes identiques.
3. **Publication intégrale dans une issue du Forgejo de la plateforme (`R4`)** :
   - pour chacune des deux exécutions (cas normal et cas de régression), une issue est créée dans le dépôt `ci-admin/demo-app` du Forgejo de la plateforme (`http://forgejo.local`), avec la capture `.png` téléversée en **pièce jointe** de l'issue et référencée dans son corps aux côtés du mode joué, du résultat détaillé des assertions Playwright et du constat de l'IA locale ; rien n'est stocké durablement ailleurs sur le Mac ;
   - le parcours relit l'issue et ses pièces jointes via l'API Forgejo : si l'issue, les assertions, le constat IA ou la capture jointe manque, la console signale explicitement une **publication incomplète** et met l'étape en échec ; sinon elle affiche les **liens cliquables** des deux issues Forgejo et conclut positivement (variante normale acceptée, variante défectueuse détectée).

```mermaid
sequenceDiagram
    actor Obs as Observateur / Console MCA
    participant Runner as Moteur Quick Start UI<br/>(ui_quickstart.py + ui_driver.js)
    participant Chr as Fenêtre Chromium dédiée<br/>(visible sur le Mac, CDP)
    participant App as demo-app<br/>(variante normale puis régression)
    participant AI as IA locale (oMLX)
    participant FJ as Forgejo de la plateforme<br/>(issues ci-admin/demo-app)

    Obs->>Runner: Lance « Recette rapide d'interface »
    Runner->>Chr: Ouvre la fenêtre dédiée (profil isolé)
    loop 1. Variante normale puis 2. Variante régression (double soumission)
        Runner->>App: Exécute npm test (vert dans les 2 variantes)
        Runner->>Chr: Ouvre /tasks dans la fenêtre visible
        Runner->>AI: Transmet l'état de la page et demande le pilotage
        AI->>Chr: Saisit un titre, clique 1 fois sur « Ajouter », recharge
        Chr->>Runner: Assertions Playwright (1 exemplaire attendu) + capture PNG
        AI->>Runner: Constat structuré de l'IA (conforme / doublon détecté)
        Runner->>FJ: Crée l'issue + joint la capture PNG + vérifie la complétude
        FJ-->>Obs: Affiche le lien de l'issue (ou signale publication incomplète)
    end
    Runner->>Chr: Ferme proprement la fenêtre dédiée
```

### 1.2 Deuxième jalon — Chaîne CI/CD complète (Playwright + inspection IA + navigateur dans l'agent de réparation)

Lorsqu'une application hébergée déclare un bloc `ui` à son contrat (`demo-ui` en recette, ou tout projet activé par PR GitOps sur `infra-gitops`), chaque PR traverse après `preview-ready` (`/health` = 200) :

1. **Tests d'interface déterministes (`playwright-fixed`)** dans Chromium headless contre la préproduction éphémère.
2. **Inspection visuelle et fonctionnelle par l'IA (`ui-agent-request`, optionnelle par projet)** : agent OpenHands strictement confiné (`@playwright/mcp`, sans shell ni accès fichiers), captures PNG par parcours jointes au paquet de preuves, et recalcul déterministe de `must_observe` par le contrôleur.
3. **Réparation avec navigateur intégré (fin de la réparation « à l'aveugle »)** : le Job `repair` d'un projet doté d'interface tourne dans l'image `mca-ui-runner` ; l'agent IA peut lancer `/usr/local/bin/mca-ui-test` pendant sa réflexion, et `run_repair.py` refuse tout correctif tant que `npm test` **et** `mca-ui-test` (serveur local `127.0.0.1` + Playwright) ne sont pas tous deux verts.
4. **Filet de sécurité `security-first` (`R1`, `R4`)** : sur une PR de sécurité Renovate retirant ≥ 1 faille, si l'interface échoue encore après 3 tentatives IA (y compris 3 retours `no_patch`), le contrôleur pose une dérogation bornée au commit courant, relance une fois le pipeline pour recréer la préproduction et promeut en production avec l'étiquette `mca-degraded` dès lors que les tests unitaires et le démarrage passent. Sur une PR humaine (ou un contrat `strict`), l'échec ou un rapport incomplet escalade et bloque la fusion.

```mermaid
stateDiagram-v2
    [*] --> EchecUI : Échec de playwright-fixed ou ui-agent-request
    EchecUI --> EssaiIA : Essais < 3 (préproduction libérée)
    EssaiIA --> PatchPousse : Correctif vert en local (npm test + mca-ui-test)
    PatchPousse --> PipelineCI : Nouveau commit sur la PR
    EssaiIA --> SansPatch : Aucun diff valide (no_patch / diff rejeté / panne LLM)
    SansPatch --> EssaiIA : Essai suivant (< 3)
    SansPatch --> DecisionPol : 3 essais épuisés (repair_failed)
    DecisionPol --> Escalade : PR humaine ou policy strict
    DecisionPol --> RelanceDegradee : PR Renovate security-first (ui_repair_waiver sur ce SHA)
    RelanceDegradee --> PromotionDegradee : Préproduction recréée (/health = 200) + preuves publiées -> mca-degraded
```

---

## 2. Arbitrage de l'utilisateur (tranché le 2026-11-18 : Option `1.1`)

> **Décision de l'utilisateur du 2026-11-18** (citée dans `comments.md` et reportée dans `docs/manuals/administrator/business-rules.md` §`R4`) : *« suis tes recommandations. je n'ai pas de temps poru suivre ça ou faire des manipulations. »* → **Option `1.1` retenue**, avec exécution et preuves entièrement automatisées sans manipulation manuelle demandée à l'utilisateur.

### Rappel de la présentation fonctionnelle et des options soumises

1. **De quoi parle-t-on fonctionnellement ?**
   Du réglage par défaut des contrôles d'interface dans la chaîne automatique de mise en production à l'ouverture de la phase 2, à côté du nouveau Quick Start UAT d'interface autonome de la console.
2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - **Problème A** : phase 2 encore éteinte en CI/CD, réparation d'interface « à l'aveugle » sans navigateur dans le worker de réparation, et escalade à tort après 3 essais `no_patch` sur une PR de sécurité Renovate.
   - **Problème B** : pendant le Quick Start MCS (`demo-break`), la levée de la Pause active aussi Renovate sur `demo-app` ; activer par défaut l'inspection visuelle par l'IA sur `demo-app` en CI/CD mettrait ses inspections en file d'attente sur l'unique serveur oMLX du Mac en plein milieu de la réparation de `demo-break` (+3 à 6 min).
3. **Quel problème veut-on résoudre ?**
   Livrer et prouver de bout en bout les deux jalons d'MCA-62 (Quick Start UAT d'interface autonome dans la console sur `demo-app` + chaîne CI/CD complète avec navigateur de réparation sur `demo-ui` et image prête dans toute plateforme master et slave) sans ralentir ni perturber le Quick Start MCS ni les scénarios existants `CI-1` à `CI-8`.
4. **Options comparées et choix retenu** :
   - **Option `1.1` (retenue)** : ouvrir la phase 2, inclure `mca-ui-runner` dans toute plateforme installée (master et slave), garder `demo-app` et `demo-break` à 12 étapes par défaut en CI/CD, livrer le Quick Start UAT d'interface autonome dans la console + le projet dédié `demo-ui` pour prouver toute la chaîne CI/CD à 14 étapes (tout projet pouvant activer `ui:` par simple PR GitOps sur le master).
   - **Option `1.2` (écartée)** : activer par défaut Playwright + inspection IA sur `demo-app` en CI/CD (+3 à 6 min sur le Quick Start MCS).
   - **Option `1.3` (écartée)** : activer Playwright seul par défaut sur `demo-app` en CI/CD (13 étapes) et l'inspection IA sur `demo-ui`.
   - **Option `1.4` (écartée)** : maintenir le report de la phase 2.

---

## 3. Spécifications techniques détaillées

### 3.1 Jalon 1 — Quick Start UAT d'interface autonome (`quick-start-ui`) et publication dans Forgejo

1. **Entrée dans la console (`code/mca/console/`)** :
   - dans `code/mca/console/scenario.py`, ajout de `ID_QUICK_START_UI = "quick-start-ui"` dans `QUICK_STARTS` (`("quick-start-ui", "Recette rapide d'interface (Playwright + IA) / Quick Start UAT")`), associé au fichier `code/mca/console/scenarios/quick_start_ui.toml` ;
   - acceptation de `quick-start-ui` dans `code/mca/console/console.py`, `code/mca/console/commandes.toml`, `bin/console_mca.sh` (`--help`) et `docs/manuals/commands/all-commands.md` ;
   - le scénario `quick_start_ui.toml` vérifie la santé minimale (plateforme démarrée, Forgejo et oMLX joignables), exécute le cas normal puis le cas de régression via `bin/acceptance_mca.sh ui-quickstart`, affiche les liens des deux issues Forgejo créées et referme la fenêtre dédiée en sortie (y compris en cas d'interruption).
2. ** Environnement Playwright local appartenant à la plateforme (`.local/ui-playwright/`, `R16`)** :
   - aucune installation globale (`npm -g`, `brew`) : un sous-dossier `.local/ui-playwright/` est initialisé à partir des fichiers verrouillés `code/images/playwright-test/package.json` et `code/images/playwright-test/package-lock.json` avec `PLAYWRIGHT_SKIP_BROWSER_DOWNLOAD=1 npm ci` (≈ 10 Mio, aucun binaire navigateur téléchargé) ;
   - `bin/teardown_mca.sh` nettoie `.local/ui-playwright/` et `.local/navigateurs/` avec le reste des attributs locaux de la plateforme (`R16`).
3. **Fenêtre Chromium dédiée et pilotage par l'IA locale + Playwright (`code/mca/acceptance/ui_quickstart.py` et `code/mca/acceptance/ui_driver.js`)** :
   - en mode visuel (écran ou `--pas-a-pas` / `MCA_BROWSER_DEVTOOLS=1`), `ui_quickstart.py` utilise `code/mca/console/navigateurs.py` (`disponible()`, profil dédié `.local/navigateurs/<plateforme>-ui`, trace `instance.json` vérifiée par `possedee()`) avec `--remote-debugging-port=<port_libre_127.0.0.1>` ; `ui_driver.js` s'y attache via `chromium.connectOverCDP("http://127.0.0.1:<port>")` pour que toutes les navigations, saisies et clics se déroulent **sous les yeux de l'observateur dans cette fenêtre dédiée** (en mode `--repondre-oui` sans navigateur graphique disponible, repli propre ou refus explicite conforme à `R17`) ;
   - pour chacune des deux variantes (`normal` : code courant de `code/demo-app/` ; `regression` : copie isolée dans `/tmp` injectant dans `renderTasks()` de `app.js` l'écouteur défectueux qui soumet une seconde fois le formulaire au clic sur `#add`, tout en conservant `test.js` intact) :
     1. exécution de `npm test` (`node --test`) → vérifié vert (`0` échec) dans les deux variantes ;
     2. démarrage local de l'application sur `127.0.0.1:<port_app>` jusqu'à `/health` = 200 ;
     3. **pilotage par l'IA locale (`oMLX`, modèle `OMLX_UI_MODEL`)** : boucle d'appels d'outils OpenAI-compatible (`/v1/chat/completions` avec outils structurés `browser_navigate`, `browser_snapshot`, `browser_fill`, `browser_click`, `browser_reload`, `browser_finish_observation`) exécutés en direct par `ui_driver.js` dans la fenêtre Chromium ouverte sur `/tasks` (saisie du titre témoin, un seul clic sur `#add`, rechargement `/tasks`, lecture de la liste obtenue et formulation du constat en français par l'IA) ;
     4. **assertions déterministes Playwright** sur une instance propre du parcours : vérification de `/health`, de la présence des fixtures initiales, soumission d'un titre unique en **un seul clic** sur `#add`, puis vérification **avant et après `page.reload()`** que `page.locator('#task-list li', { hasText: titre })` vaut exactement `1` (`normal` : `observé = 1`, assertion **RÉUSSIE** ; `regression` : `observé = 2`, assertion **EN ÉCHEC — régression détectée**), et prise de la capture plein cadre (`normal.png` montrant 1 ligne / `regression.png` montrant les 2 lignes identiques).
4. **Publication et contrôle d'intégrité dans une issue Forgejo (`R4`)** :
   - fonction `publier_issue_ui_forgejo(...)` dans `ui_quickstart.py` :
     1. crée l'issue dans `ci-admin/demo-app` (`POST /api/v1/repos/ci-admin/demo-app/issues`) avec un titre explicite incluant le mode (`Quick Start UI — cas normal` / `Quick Start UI — cas de régression (double soumission)`) ;
     2. téléverse la capture PNG en pièce jointe (`POST /api/v1/repos/ci-admin/demo-app/issues/{index}/assets?name=<capture.png>`) ;
     3. met à jour le corps de l'issue (`PATCH .../issues/{index}`) pour intégrer en Markdown l'image jointe (`![capture](browser_download_url)`), le résumé des tests applicatifs (`npm test`), le détail des assertions Playwright (attendu vs observé) et le constat de l'IA locale ;
     4. **contrôle bloquant de publication complète** : relit `GET .../issues/{index}` et `GET .../issues/{index}/assets` et vérifie (a) code HTTP 200 et `html_url` non vide, (b) présence non vide de la section d'assertions Playwright et du constat de l'IA dans `body`, (c) présence d'au moins une pièce jointe de `size > 0` dont l'URL figure dans `body`. Si l'une de ces conditions manque, lève `PublicationIncompleteError` et affiche dans la console `PUBLICATION INCOMPLÈTE : <détail>` avec code de sortie non nul.

### 3.2 Jalon 2 — Architecture d'images : unification dans `mca-ui-runner`

1. **`code/images/Dockerfile.repair-node` reste inchangé** (568 Mio `.tar`) pour tous les projets sans bloc `ui`.
2. **`code/images/Dockerfile.ui-runner` et `code/images/locks/ui-runner.pip.txt`** :
   - ajout de `openhands-tools==1.53.0` avec les dépendances résolues pour l’image UI (écarts de verrous mesurés dans `research.md` §2.1) ;
   - copie dans `/opt/mca/` de `run_repair.py` et `llm_preflight.py` aux côtés de `mca_worker_common.py` et `run_ui_agent.py`, plus `/usr/local/bin/mca-ui-test` (exécutable `0755`) ;
   - maintien du contrôle bloquant `node /opt/mca/mca-browser-check.js` au `build`.
3. **Sélection d'image et mémoire dans `start_repair()` (`code/mca_controller.py:1600-1635`)** :
   - dès que `core.ui_settings(proj)` est présent, `start_repair()` utilise `core.local_image("ui_runner")` et porte la limite mémoire par défaut du Job `repair` à `3Gi` (sauf valeur explicite supérieure dans `proj["limits"]["repair_memory"]`).
4. **Catalogue hors-ligne et gouvernance GitOps (`bin/offline_images_download_script_kiac_mca.sh`, `bin/mca-init-day0-kiac_mca.sh`, `code/tests/test_download_script_helpers.sh`)** :
   - `BUILD_UI_RUNNER` passe par défaut à `1` (désactivable par `BUILD_UI_RUNNER=0`), activant la construction et la mise en cache de `mca-ui-runner` ;
   - dès que l'archive `mca-ui-runner` est présente, le Day-0 la charge dans les nœuds K3s et écrit `images.uiRunner` dans `values-published.yaml` (sur le master et sur le slave), rendant toute activation ultérieure de `ui:` par PR sur `infra-gitops` conforme à `infra-check`.

### 3.3 Exécution locale de Playwright dans `run_repair.py` (`/usr/local/bin/mca-ui-test`)

1. **Contrat (`code/mca_core.py`)** : champ optionnel `build.start` (défaut `"npm start"` pour `profile: node`), combiné à `runtime.health_path` (défaut `"/health"`) et `ui.fixed.config`.
2. **Utilitaire `/usr/local/bin/mca-ui-test`** (module Python `code/mca/workers/mca_ui_test.py` copié aussi sous `/usr/local/bin/mca-ui-test`) :
   - réserve un port libre sur `127.0.0.1`, lance `build.start` dans `/workspace/repo` avec `start_new_session=True`, `PORT=<port>`, `HOST=127.0.0.1`, `HOME=/tmp` ;
   - attend `HTTP 200` sur `http://127.0.0.1:<port><health_path>` (≤ 15 s) ;
   - exécute `/usr/local/bin/playwright test --config <ui.fixed.config> --output /workspace/repo/.mca/playwright/results` avec `CI=true`, `BASE_URL=http://127.0.0.1:<port>`, `NODE_PATH=/opt/mca/test/node_modules`, `PLAYWRIGHT_HTML_OPEN=never` ;
   - tue tout le groupe de processus (`SIGTERM` puis `SIGKILL` via `os.killpg`) dans un bloc `finally:` ;
   - `.mca/` étant déjà dans `.git/info/exclude`, `collect_repair_diff()` reste intact.
3. **Prompt et validation finale (`build_repair_prompt()`, `run_repair.py`)** :
   - `build_repair_prompt()` indique à l'agent qu'il peut lancer `mca-ui-test` dans son terminal lorsqu'un bloc `ui` est présent ;
   - après la réussite de `contract["test"]` à l'étape 9 de `run_repair.py`, si `ui.fixed.config` est défini, `run_repair.py` exécute `mca-ui-test` et rejette le correctif (`status="no_patch"`) s'il échoue.

### 3.4 Contrôleur (`ui_repair_waiver`), contrat `ui.ai` optionnel, `STEP_LABELS` et `run_ui_agent.py`

1. **Tolérance `security-first` après échec de réparation (`code/mca_controller.py`)** :
   - dans `repair_failed()` (lignes 405–423) et la reprise de Job perdu dans `reconcile_once()` (ligne 3976), pour `step in ("playwright-fixed", "ui-agent-request")` lorsque `step in pol["tolerated_steps"]` et `security_first(task, proj)` est vrai : pose `task["results"]["ui_repair_waiver"] = {"sha": task["head_sha"], "step": step, "reason": reason[:300]}`, passe `task["state"] = "awaiting-ci"` et appelle `restart_pipeline(...)` pour recréer la préproduction, rejouer `preview-ready` et `publish-evidence`, puis laisser `ui_tolerance()` promouvoir avec `mca-degraded`.
2. **Support du mode « Playwright seul » (`code/mca_core.py`, `code/mca_controller.py`)** :
   - ajout de `ui_ai_enabled(project)` (vrai ssi `ui.ai` est un dict non vide avec `enabled: True` par défaut et `journeys` non vide) ;
   - `ui_steps()`, `ui_agent_request()` et `validated_conditions()` n'émettent et n'exigent `ui-agent-request` que si `ui_ai_enabled(proj)` est vrai ; si `ui.ai.required` vaut `False`, un verdict `inconclusive` ou `infra` ne bloque pas la promotion tandis qu'un `fail` explicite reste traité.
3. **Libellés `STEP_LABELS` (`code/mca_core.py:1347`)** : ajout de `"playwright-fixed": "tests d'interface Playwright"` et `"ui-agent-request": "inspection d'interface par l'IA"`.
4. **Extraction brute dans `code/mca/workers/run_ui_agent.py` (constat `F29`)** :
   - dans `on_event_callback()`, extraction directe du texte de `event.llm_message.content` (lorsque `source == "agent"`) en plus de `event.action.message` vers `("agent-report", raw_text)`, et `json.loads(..., strict=False)` sur les deux branches de `parse_report()`.
5. **Renforcement de `code/demo-app/tests-ui/tasks.spec.js` et création de `code/mca/acceptance/demo-ui/`** :
   - dans `tasks.spec.js`, ajout du contrôle d'unicité `await expect(page.locator('#task-list li', { hasText: 'tâche playwright' })).toHaveCount(1)` après clic sur `#add` **et** après `await page.reload()` ;
   - création de `code/mca/acceptance/demo-ui/` (copie structurée comme `demo-break` / `demo-vuln`, avec `playwright.config.js`, `tests-ui/` et `contract.yaml` activant `ui.fixed` + `ui.ai` à 3 parcours `home`, `tasks`, `validation`, enregistrable et retirable par `bin/acceptance_mca.sh project add|remove demo-ui`).

---

## 4. Correspondance avec les cases d'« Attendu » d'MCA-62

| Case d'« Attendu » (`issue.md`) | Lot et preuves exigées (`plan.md`) |
|---|---|
| 1. Invite de réparation adaptée à l'étape qui a échoué | Déjà cochée (`build_repair_prompt`, complétée au Lot B avec `mca-ui-test`). |
| 2. Premier jalon : Quick Start UAT autonome dans la page Tests de la console ouvrant une fenêtre Chromium dédiée et montrant l'IA locale piloter `demo-app` avec Playwright (cas normal et cas de régression) | **Lot A** : tests unitaires + exécution réelle de `bin/console_mca.sh recette quick-start-ui --fil` avec fenêtre Chromium dédiée ouverte et refermée proprement, cas normal vert et régression de double soumission détectée. |
| 3. Publication dans une issue du Forgejo de la plateforme (assertions, constat IA, capture jointe) + lien affiché + publication incomplète signalée | **Lot A** : tests unitaires (dont simulation de pièce jointe ou constat manquant → `PUBLICATION INCOMPLÈTE`) + vérification API réelle des deux issues créées dans `ci-admin/demo-app` avec leurs captures PNG jointes. |
| 4. Décision de l'utilisateur de lancer la phase 2 | Cochée le 18/11/2026 (décision `1.1`, `comments.md`). |
| 5. Navigateur dans l'image de réparation : taille mesurée d'abord, puis image, contrat, worker et tests | **Lot B** : relevé `container image inspect` et taille `.tar` de `mca-ui-runner`, code `Dockerfile.ui-runner`, `mca_ui_test.py`, `run_repair.py`, `mca_core.py`, `mca_controller.py`, `run_ui_agent.py` et tests hors cluster verts. |
| 6. Scénarios d'interface rejoués en réel, dont le rapport de l'agent d'interface jugé absent | **Lot C** (puis validation finale **Lot D**) : rejeu réel sur cluster avec `demo-ui` des scénarios `UI-1` (nominal), `UI-2` (double soumission réparée en 1 essai grâce au navigateur local), `UI-3` (dérogation `security-first` après 3 `no_patch` → `mca-degraded`) et `UI-4` (blocage sur rapport incomplet + ≥ 5 inspections réelles sans faux rapport absent). |

## 6. Arbitrage 2 — Démarrer les tests sur une plateforme d’essai neuve

Sur `clone-mca62`, Woodpecker doit recevoir une PR et en exécuter les contrôles. Le Day-0 peut finir et laisser la plateforme en pause alors que la première connexion à Woodpecker manque encore. La recette montrerait une application ouverte dans Chromium mais ne pourrait pas prouver la réparation puis la décision de livraison. Le test MCA GitOps sait déjà activer sa propre CI. Il impose cependant une IA factice, incompatible avec les scénarios d’inspection d’MCA-62.

**Décision demandée.** L’autorisation d’acquérir automatiquement le jeton de test couvre actuellement le seul banc MCA GitOps. Son extension à un second banc est une décision de l’utilisateur. Les choix concernent uniquement la préparation de ce banc au lot C.

| Choix | Déroulement concret | Effort, exploitation et retour en arrière |
|---|---|---|
| 2.1 — Autoriser l’activation autonome de Woodpecker sur le banc jetable MCA-62 | La recette vérifie l’identité et la propriété de son clone avant de réutiliser le parcours OAuth de test avec les identifiants de laboratoire. Elle utilise la vraie IA, confirme l’activation du dépôt et le passage d’une PR dans Woodpecker. | Travail de développement et de tests du contrôle d’identité. Aucun geste de l’utilisateur. Le retrait du banc retire son jeton. Le parcours d’installation ordinaire conserve ses règles. |
| 2.2 — Garder la première connexion manuelle | À l’étape de finalisation de ce nouveau clone, son administrateur autorise Woodpecker dans Forgejo puis fournit le jeton au guide local par saisie masquée. Le superviseur reprend la recette après vérification de la CI. | Un rendez-vous avec l’administrateur par banc neuf. Aucun changement du mécanisme d’acquisition. Le retrait du banc retire son jeton. |

Pour les développeurs et les applications, les deux parcours conduisent aux mêmes PR et preuves de recette sur le clone. Aucune application d’une plateforme existante n’est concernée. **Décision du 19 novembre** : l’utilisateur a retenu 2.1 pour exécuter la recette avec la vraie IA sur le seul banc jetable `clone-mca62`. Vérifier la propriété du banc avant de créer ou réutiliser son jeton de laboratoire.

Détails vérifiés sur `431f094f` : `bin/mca-init-day0-kiac_mca.sh:4566` exige un terminal pour le jeton ordinaire ; à la ligne 5353, l’installation continue après un échec de finalisation. Les contrôles de la ligne 5078 et `code/mca/acceptance/gitops_prepare.py:336` lient le parcours géré à sa propre identité et à un modèle factice. L’exception historique est consignée dans MCA-354. La preuve minimale est une vraie PR au SHA attendu traitée par Woodpecker.

## 7. Arbitrage 4 — Cache privé des images de recette

La recette doit lancer le même contrôleur que celui publié sur la branche. Le cache d’échange construit à `2ed4fc30` contient déjà les deux workers vérifiés, mais le contrôleur livré à `54ead2fb` est plus récent. Installer la première archive prouverait le comportement de l’ancien contrôleur. Le script officiel dépose ses archives et son verrou dans `.local/offline-images` à la racine de son propre clone.

La revue automatique a refusé le cycle court `bin/offline_images_download_script_kiac_mca.sh --only controller` dans un clone privé sous `/tmp`, demandant l’accord spécifique pour la construction et la modification de ce cache. Le cache de l’atelier reste protégé. Ce choix concerne les ressources locales du Mac.

- **4.1** autorise pour MCA-62 la construction, l’export et la mise à jour des seules copies de cache des clones temporaires sous `/tmp`, par le script complet ou son cycle court. Le développeur livre sa branche normalement. La recette utilise le catalogue du SHA livré et rapporte les digests. Le coût est l’espace local des copies et le temps de build ; le répertoire de recette est jetable. C’est l’option recommandée.
- **4.2** conserve les images déjà construites. Les développements et tests hors cluster continuent. La preuve de livraison du nouveau contrôleur et le contrôle final avec cache aligné restent en attente.

L’utilisateur a retenu 4.1 le 19 novembre. Le constructeur peut exécuter le script complet ou le cycle court dans les copies temporaires sous `/tmp`. Les plateformes existantes et le cache de l’atelier restent hors du périmètre.
