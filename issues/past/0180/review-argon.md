# CLI_PLAN_RECO_PHASE1_ARGON — Vision, audit critique et recommandations pour la Phase 1

> **Auteur** : Agent Argon (évaluation indépendante de la Phase 1 de [`CLI_PLAN.md`](CLI_PLAN.md))
> **Date** : 21/10/2026
> **Destinataires** : Décideur humain (arbitrages D16 et D17) et **panel d'intelligences artificielles** chargées d'auditer, de synthétiser ou d'implémenter la console interactive d'MCA.
> **Périmètre** : Étude et plan de la Phase 1 uniquement. Conformément à la règle n° 1 d'[`AGENTS.md`](AGENTS.md), **aucun code ni script n'est modifié**.

---

## 1. Synthèse exécutive (TL;DR pour le décideur et les IA)

Le document [`CLI_PLAN.md`](CLI_PLAN.md) pose une base saine, fidèle à la philosophie d'MCA (couche de pilotage pure, zéro logique métier dupliquée, tests hors cluster dans `./check_all.sh`). Toutefois, **une lecture croisée du plan avec le code réel du dépôt** (`recette_mca.sh`, `mca/recette/etat_format.py`, `mca_controller.py`, `USER_ACCEPTANCE_TEST_PLAN.md`, `test_confirmations_destruction.sh`) révèle **cinq angles morts techniques** qui, s'ils ne sont pas corrigés dès la Phase 1, ralentiront ou fragiliseront les Phases 2 et 3.

### Mes positions sur les arbitrages
1. **Arbitrage D16 (Choix du framework) → Recommandation ferme : Option A — `Textual` (Python) + noyau Python standard sans dépendance**, avec **deux garde-fous supplémentaires** pour neutraliser la dérive d'API de Textual chez les LLM et sécuriser Python 3.15 (§3).
2. **Arbitrage D17 (Commandes destructrices 🔴) → Recommandation : Option A corrigée (« Option A+ »)**. L'inspection du code montre que 4 commandes 🔴 sur 6 posent une question interactive sur le terminal (`--destroy`, `teardown_mca.sh`, `restore.sh`, `remise_a_zero_mca.sh plateforme|tout`), mais que **2 commandes classées 🔴 n'en posent aucune** (`recette_mca.sh projet retirer` et `recette_mca.sh remise-a-zero`). Appliquer l'Option A telle quelle lancerait ces 2 commandes 🔴 dès la touche `Entrée` sans confirmation, alors que les commandes 🟠 demandent `Lancer ? (o/n)`. L'Option A+ corrige cette asymétrie (§4).

### Les 5 améliorations architecturales majeures recommandées pour la Phase 1 (§5)
- **R1 — Unifier l'observation dans `recette_mca.sh etat --json` plutôt que d'interroger Forgejo/Woodpecker depuis la console Python** (évite de manipuler les secrets côté Python et comble l'absence actuelle des pipelines Woodpecker et des commentaires de PR dans `etat_format.py`).
- **R2 — Remplacer les numéros fixes de PR/pipelines (`PR #2`, `pipeline #7`) par des sélecteurs sémantiques dynamiques dans `quick_start.toml`** (indispensable face aux inversions de numéros Renovate et aux tentatives multiples de réparation IA documentées dans `USER_ACCEPTANCE_TEST_PLAN.md`).
- **R3 — Séparer strictement le mode d'exécution terminal selon l'interactivité (`pty` intégré pour 🟢/🟠 sans saisie vs `App.suspend()` natif pour toute commande lisant `stdin`)**.
- **R4 — Résoudre le paradoxe « écran jamais effacé » vs TUI plein écran** par une architecture hybride : panneau défilant figé par étape + impression automatique du journal complet dans le tampon d'historique natif (*scrollback*) du terminal à la sortie de la console.
- **R5 — Figer un contrat d'API Textual local (`TEXTUAL_API_CONTRACT.md`) dès le lot 2.1** pour empêcher les LLM d'halluciner des méthodes dépréciées des versions 0.x–1.x.

---

## 2. Faits vérifiés dans l'environnement et le dépôt (Base de vérité pour les IA)

Pour éviter aux autres IA de raisonner sur des hypothèses, voici les faits vérifiés sur la machine et dans le code le 21/10/2026 :

| Élément | État vérifié (`[Vérifié]`) | Impact direct sur la Phase 1 |
|---|---|---|
| **Environnement d'exécution** | `Python 3.15.0` installé ; `node v26.12.0` installé ; `go` et `rust` absents | Python et Node sont disponibles immédiatement ; Python 3.15 est une version très récente (sortie en octobre 2026). |
| **Nature des paquets `Textual` / `Rich`** | `textual`, `rich`, `markdown-it-py`, `pygments`, `platformdirs`, `typing-extensions`, `linkify-it-py`, `uc-micro-py` sont **100 % Python pur** (roues universelles `py3-none-any.whl`, aucune extension C/Rust compilée par version de Python) `[Documenté]` | Le risque lié à Python 3.15 pointé en §3.3 de `CLI_PLAN.md` est **beaucoup plus faible que redouté** : aucune compilation C ni roue spécifique `cp315` n'est requise (`pip install --only-binary :all:` suffit). |
| **Contenu réel de `./recette_mca.sh etat NOM --json`** | Généré par `projet_etat()` (`recette_mca.sh:581-602`) et formaté par `mca/recette/etat_format.py:16-54`. Rend : `pull_requests` (n°, état, étiquettes, titre), `taches` (état contrôleur, tentatives, promotion), `arrete`, `dette`, `renovate_temoin`, `reference`, `production`, `previews`, `renovate_job`, `jobs_reparation`, `issue_dette`. | **Lacune critique pour la Phase 3** : `etat --json` **ne retourne pas** l'identifiant du dépôt Woodpecker (`/repos/<id>`), ni la liste des pipelines Woodpecker (`#1` à `#17`, leur état, leur branche, l'étape en échec), ni les commentaires des PR. |
| **Accès Woodpecker existant** | `mca_controller.py:1546` (`woodpecker_pipeline_info`) et `recette_mca.sh:413` utilisent déjà `wp GET "/repos/lookup/$REPO"` et `/repos/$RID/pipelines/...` via `load_wp_token`. | La brique d'accès à Woodpecker existe déjà dans les scripts bash du projet sans exposer de jeton à de nouveaux composants. |
| **Confirmations des scripts 🔴** | `teardown_mca.sh`, `mca-init-day0-kiac_mca.sh --destroy`, `restore.sh` et `remise_a_zero_mca.sh plateforme|tout` exigent une saisie clavier sur un vrai terminal (`[ -t 0 ]`). En revanche, `recette_mca.sh projet retirer` (`L404`) et `recette_mca.sh remise-a-zero` (`L538`) **ne demandent aucune confirmation clavier**. | Si la console délègue 100 % de la confirmation des commandes 🔴 au script appelé (D17 Option A brute), deux commandes 🔴 partiront sans aucune confirmation. |

---

## 3. Analyse approfondie de l'arbitrage D16 — Choix du framework

### 3.1 Évaluation multicritère destinée aux agents IA

Pour un projet maintenu à 90 % par des agents LLM sous contrainte stricte de non-régression (`./check_all.sh`), le choix d'un framework ne doit pas optimiser la « beauté théorique du composant », mais **minimiser la probabilité d'erreur d'un agent et le coût de vérification hors cluster**.

| Critère d'ingénierie IA | **Option A : Textual (Python)** | **Option B : Ink (TS / React)** | **Option C : Bubble Tea (Go)** | **Option D : `curses` (stdlib)** |
|---|---|---|---|---|
| **Unicité de la pile technique** | **10/10** — Python est déjà le langage du contrôleur, des workers, de `etat_format.py` et des 335 tests `unittest`. | **4/10** — Introduit npm, `package.json`, `tsconfig.json`, `node_modules` dans un dépôt Bash/Python. | **3/10** — Introduit Go (`go.mod`, `go.sum`, toolchain Homebrew) pour un seul outil. | **10/10** — Python standard. |
| **Réutilisation directe du code métier/observation** | **10/10** — `import mca.recette.etat_format` direct ; partage des structures et des tests. | **2/10** — Tout doit passer par sérialisation/sous-processus ; duplication des types. | **2/10** — Réécriture complète du parsing et des modèles en Go. | **10/10** — Import direct. |
| **Richesse des composants pour la Phase 2** (arbre/liste filtrable, panneau détail, modale F1, formulaires) | **9/10** — `OptionList`, `Tree`, `RichLog`, `Markdown`, `ModalScreen`, `Input` fournis nativement. | **5/10** — Ink ne fournit que `<Box>` et `<Text>`. Les listes, tableaux et défilements reposent sur `@inkjs/ui` ou des paquets tiers limités. | **8/10** — `Bubbles` (`list`, `viewport`, `textinput`) + `Glamour` (Markdown) très complets mais verbeux. | **1/10** — Tout est à coder (calcul de géométrie, wrapping UTF-8, redimensionnement `SIGWINCH`, souris). |
| **Adéquation naturelle à la Phase 3** (déroulé incrémental + bandeau d'état) | **8/10** — Bandeau `dock: top` + `RichLog` / `VerticalScroll` incrémental + `App.run(inline=True)` ou export final. | **9.5/10** — `<Static>` est conçu exactement pour figer les étapes passées dans le scrollback au-dessus d'un composant vivant. | **8.5/10** — `tea.Println` au-dessus de la `View()` vivante fonctionne très bien. | **3/10** — Très pénible à maintenir proprement avec des textes riches multilignes et des liens OSC 8. |
| **Cession du terminal à un script interactif** (`teardown`, `restore`) | **9.5/10** — `with app.suspend():` est natif, restaure le mode canonique du TTY et reprend l'écran ensuite. | **5/10** — Pas de primitive native propre : il faut démonter l'instance Ink (`unmount()`), gérer `process.stdin.setRawMode(false)`, spawner, puis remonter. | **9.5/10** — `tea.ExecProcess` est natif et très fiable. | **8/10** — `curses.endwin()` puis `stdscr.refresh()`. |
| **Testabilité déterministe dans `./check_all.sh` (sans vrai TTY)** | **9.5/10** — `async with app.run_test(size=(120, 40)) as pilot:` permet de simuler touches, clics et de vérifier l'arbre DOM ou le texte rendu dans `unittest` (`IsolatedAsyncioTestCase`). | **7/10** — `ink-testing-library` (`lastFrame()`) fonctionne mais impose `vitest`/`jest` dans `./check_all.sh`. | **7.5/10** — `teatest` (golden files) nécessite `go test`. | **2/10** — Requiert un harnais `pty` complexe et un émulateur VT100 pour vérifier l'écran. |
| **Hygiène du dépôt et chaîne d'approvisionnement** (`test_repo_hygiene.sh`) | **9/10** — 6 à 8 roues `.whl` Python pures épinglées par SHA-256 (`--require-hashes`) dans `.venv-console/`. | **4/10** — Des dizaines ou centaines de paquets npm dans `node_modules/`. | **7/10** — Arbre `go.sum` modéré, binaire compilé. | **10/10** — Zéro dépendance. |
| **Risque d'hallucination LLM sur l'API** | **6/10** — Point faible connu : Textual a changé d'API entre 0.x, 1.x et 8.x. **Se corrige totalement avec un contrat d'API local (§5.5).** | **8.5/10** — Modèle React stable, mais pièges fréquents sur les hooks de mesure terminal et ESM/CommonJS. | **7.5/10** — Modèle Elm simple, mais confusion fréquente entre Bubble Tea v1 et v2 (`charm.land`). | **5/10** — API stable mais erreurs arithmétiques constantes (`curses.error: addwstr() returned ERR` en bord d'écran). |
| **TOTAL PONDÉRÉ** | **89 / 100 (Recommandé)** | **56 / 100** | **60 / 100** | **55 / 100** |

### 3.2 Pourquoi écarter Ink malgré son composant `<Static>` ?
Un autre agent IA pourrait être tenté de recommander **Ink (Option B)** au motif que Claude Code et Gemini CLI l'utilisent et que `<Static>` correspond visuellement à la Phase 3. Ce serait une **erreur d'architecture pour MCA** pour quatre raisons :
1. **La Phase 2 précède la Phase 3** : la Phase 2 est un explorateur structuré de 31 commandes avec filtrage instantané, panneau de synthèse multi-champs, formulaires de paramètres typés, lecture de manuel Markdown (`F1`) et exécution en sous-terminal. Ink est pauvre en widgets de mise en page 2D (gestion du focus clavier entre panneaux, défilement interne d'un panneau droit pendant que la liste gauche reste fixe, fenêtres modales). Construire la Phase 2 en Ink oblige à réinventer un gestionnaire de focus et de défilement que Textual offre nativement.
2. **Coût de friction avec `App.suspend()`** : céder proprement le descripteur de fichier `/dev/tty` à `teardown_mca.sh` ou `restore.sh` puis reprendre la console est trivial avec `with app.suspend():` dans Textual, alors qu'il est notoirement délicat avec la boucle d'événements `stdin` de Node/Ink.
3. **Rupture d'outillage dans `./check_all.sh`** : MCA repose sur un garde-fou unique et rapide (`bash -n` + `shellcheck` + `python3 -m unittest`). Y greffer `npm`, `tsc` et `vitest` alourdit la maintenance pour un gain nul sur le cœur métier.
4. **Le rendu « étape par étape sans effacer » se réalise aussi bien en Textual** grâce à la recommandation **R4** (§5.4).

**Verdict sur D16 : Voter Option A (`Textual`), en intégrant les recommandations R1 à R5 ci-dessous.**

---

## 4. Analyse approfondie de l'arbitrage D17 — Commandes destructrices (🔴)

### 4.1 Ce que révèle l'inspection des 6 commandes 🔴
Le catalogue cible compte 6 commandes classées 🔴 dans [`ALL_COMMANDS.md`](ALL_COMMANDS.md). Or elles appartiennent à **deux catégories techniquement très différentes** :

| Commande 🔴 | Confirmation intégrée au script bash ? | Ce qu'elle détruit réellement | Fréquence d'usage |
|---|---|---|---|
| `./mca-init-day0-kiac_mca.sh --destroy` | **OUI** (`test_confirmations_destruction.sh` : exige de taper `mca-cluster` sur un vrai TTY) | Tout le cluster Kubernetes (`mca-cluster`) | Exceptionnelle |
| `./teardown_mca.sh` (`--purge-all`…) | **OUI** (exige de taper `mca-cluster` sur un vrai TTY) | Tout le cluster + hôtes + images/cache selon options | Exceptionnelle |
| `./remise_a_zero_mca.sh plateforme \| tout` | **OUI** (délègue à `--destroy` / `teardown_mca.sh`) | Toute la plateforme ou tout le laboratoire | Rare (fin de campagne ou panne grave) |
| `./restore.sh <zip> <sql>` | **OUI** (`restore.sh:96-98` : aperçu + confirmation interactive sur TTY) | Remplace les dépôts, PR et issues de Forgejo par la sauvegarde | Rare |
| `./recette_mca.sh projet retirer NOM` | **NON** (`recette_mca.sh:404` : s'exécute immédiatement !) | Retire uniquement un projet de démonstration (`demo-break`, `demo-vuln` ; refuse `demo-app`) | **Fréquente en recette** (étape 8 de chaque scénario) |
| `./recette_mca.sh remise-a-zero` | **NON** (`recette_mca.sh:538` : s'exécute immédiatement !) | Efface uniquement les résidus de recette (identique à `./remise_a_zero_mca.sh recette`, qui est d'ailleurs classée 🟠 !) | **Fréquente en recette** (avant chaque scénario) |

### 4.2 Le piège de l'Option A brute et ma recommandation « Option A+ »
Dans [`CLI_PLAN.md`](CLI_PLAN.md) (§4.2 et §5 D17) :
- Les commandes 🟠 demandent `Lancer ? (o/n)` dans la console avant de démarrer.
- Pour les commandes 🔴 en **Option A**, la console lance le script directement sur `Entrée` en comptant sur le fait que *« le script pose sa question habituelle »*.
- **Conséquence** : si l'utilisateur sélectionne `./recette_mca.sh remise-a-zero` (🔴) ou `./recette_mca.sh projet retirer demo-break` (🔴) et appuie par erreur sur `Entrée`, **le script part immédiatement pour 4 minutes de suppression sans aucune question**, ni de la console ni du script !

**Recommandation pour D17 : Option A+ (Option A enrichie d'un attribut `confirmation_script` au catalogue)** :
1. **Autoriser le lancement des 6 commandes 🔴 depuis la console** (rejeter l'Option C qui oblige à quitter la console en pleine recette pour lancer `projet retirer` ou `remise-a-zero`).
2. Dans `mca/console/commandes.toml`, distinguer explicitement par un booléen `confirmation_interne = true | false` :
   - **Cas 1 : `risque = "rouge"` et `confirmation_interne = true`** (`--destroy`, `teardown_mca.sh`, `restore.sh`, `remise_a_zero_mca.sh plateforme|tout`) → **Une seule confirmation, celle du script lui-même** (dans un vrai terminal via `App.suspend()`). On évite ainsi la double confirmation de l'Option B qui engendre de l'inattention.
   - **Cas 2 : `risque = "rouge"` et `confirmation_interne = false`** (`recette_mca.sh projet retirer`, `recette_mca.sh remise-a-zero`) → **La console demande `Lancer cette remise à zéro / ce retrait de recette ? (o/n)`** exactement comme pour une commande 🟠 avant de lancer le script.
3. **Garde-fou d'invariance (déjà prévu mais à renforcer)** : un test unitaire vérifie que le constructeur de ligne de commande de la console n'injecte **jamais** `CONFIRM_DESTROY` dans l'environnement ni `--oui` dans les arguments.

---

## 5. Cinq recommandations architecturales critiques pour bonifier le plan de Phase 1

Ces recommandations visent à rendre la réalisation des Phases 2 et 3 plus simple, plus rapide et sans mauvaise surprise au lot 2.1.

### R1 — Enrichir `./recette_mca.sh etat NOM --json` plutôt que d'appeler les API depuis la console Python
- **Constat dans `CLI_PLAN.md` (§4.1 P5 et lot 3.1)** : le plan prévoit que la console appelle *à la fois* `./recette_mca.sh etat NOM --json`, l'*« API de Forgejo en lecture (PR, commentaires, statuts des commits) »* et `kubectl get`.
- **Pourquoi c'est risqué** :
  1. **Sécurité des secrets (`AGENTS.md` §1)** : si le code Python de la console interroge directement Forgejo ou Woodpecker, il doit connaître les identifiants/jetons (`mca.secrets.env`, `woodpecker-token.txt`), ce qui viole le principe d'isolation et oblige à gérer l'authentification à deux endroits.
  2. **Insuffisance des statuts de commits Forgejo** : contrairement à l'hypothèse du §4.1 (P5), les statuts de commits Forgejo (`/repos/{repo}/statuses/{sha}`) ne suffisent pas pour le Quick Start UAT (étapes 5.1 à 5.9). Ils ne donnent ni la liste ordonnée des 17 pipelines du dépôt (y compris les pipelines `manual` #1, les pipelines `push` sans effet #3/#5/#6, ou les pipelines `killed` #14), ni le nom exact de l'étape Woodpecker qui a cassé (`regression` en 5.4 vs `security-gate` en 5.3 vs `preview-ready` en 5.9), ni l'extrait d'erreur (`marked is not a function`).
- **Solution recommandée** :
  - Faire de **`./recette_mca.sh etat NOM --json` l'unique source d'observation** de la console (Zéro appel réseau ni `kubectl` direct depuis l'interface, hormis un léger état d'en-tête).
  - Ajouter dans `projet_etat()` (`recette_mca.sh:581`) et `mca/recette/etat_format.py` trois rubriques en lecture seule (filtrées par liste blanche, sans aucun secret) :
    1. `"woodpecker_repo_id"` (entier, ex. `12`, obtenu via `wp GET "/repos/lookup/$REPO"` déjà présent dans `recette_mca.sh`) → permet de construire immédiatement le lien cliquable `http://woodpecker.local/repos/12` !
    2. `"pipelines"` (les 20 derniers pipelines via `wp GET "/repos/$RID/pipelines"` : `numero`, `evenement`, `branche`, `statut`, `etape_echec`) → fournit en une requête toute la matière des étapes 5.1 à 5.10.
    3. `"evenements_pr"` (résumé des commentaires signés `MCA :` sur les PR ouvertes/récentes : `reparation_lancee`, `correction_publiee`, `candidat_valide`, `escalade`, avec la liste des fichiers modifiés `lib.js`).
  - **Double bénéfice** : cela ne rajoute que ~0,2 s à `etat --json` (qui reste sous ~1,4 s), **élimine toute gestion de secrets ou d'API dans la console**, et sert immédiatement à l'agent de recette autonome (`AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md`, Phase 5) !
  - *Note vis-à-vis du §4.6 (« Ce qui ne change pas »)* : enrichir la sortie JSON de `recette_mca.sh etat --json` (sans toucher aux rubriques existantes ni au contrôleur) est un enrichissement purement additif du kit d'observation.

### R2 — Principe P6bis : Identification sémantique des PR et pipelines (jamais de numéros codés en dur)
- **Constat dans `CLI_PLAN.md` (§3.1 et §4.3)** : le plan laisse entendre que le scénario Quick Start attend `PR #2`, `PR #3`, `PR #5` et `pipeline #1` à `#17` par leurs numéros.
- **Pourquoi cela échouera en conditions réelles** :
  1. `USER_ACCEPTANCE_TEST_PLAN.md` (ligne 206) documente explicitement : *« Deux numéros voisins peuvent être inversés d'un passage à l'autre (Renovate pousse deux branches presque en même temps) : fiez-vous alors à la colonne "Comment le reconnaître". »* La PR de sécurité peut donc porter le numéro `#3` et la maintenance du lockfile le numéro `#2`.
  2. Si le modèle local oMLX réussit la réparation à la 2ᵉ tentative au lieu de la 1ʳᵉ (cas normal prévu au §5.6 du plan de recette), tous les numéros de pipelines à partir de `#6` sont décalés.
- **Solution recommandée** :
  - Dans `mca/console/scenarios/quick_start.toml`, identifier les objets par **prédicats sémantiques** (exactement comme la colonne *« Comment le reconnaître »* du plan de recette) et les lier dynamiquement :
    - `pr_securite` : `auteur == "renovate-bot"` et `"security" in etiquettes`
    - `pr_lockfile` : `auteur == "renovate-bot"` et `"lock file maintenance" in titre`
    - `pr_mineure` : `auteur == "renovate-bot"` et `"security" not in etiquettes` et `"lock file" not in titre`
  - Les messages affichés à l'écran et les liens cliquables interpolent le **vrai numéro observé** (`PR #{pr_securite.numero}`, `pipeline #{pipe_echec.numero}`). Si `pr_securite` porte le n° `#3`, la console affiche `PR #3` et ouvre `.../pulls/3` sans jamais induire l'utilisateur en erreur.

### R3 — Séparation franche entre flux `pty` intégré (Phase 2 lecture/action) et `App.suspend()` (commandes interactives)
- **Constat dans `CLI_PLAN.md` (§3.1 et lot 2.5)** : le texte hésite entre *« faire tourner le script dans un pseudo-terminal »* et *« lui rendre l'écran le temps de sa question »*.
- **Pourquoi il faut trancher dès la Phase 1** :
  - Émuler un terminal interactif complet en lecture/écriture (saisie clavier de `read -r` relayée vers un `pty` esclave) *à l'intérieur* d'un widget Textual (`RichLog`) est une source classique de bogues : écho doublé, conflit avec les raccourcis de la console (`q`, `/`, `F1`), gestion de `Ctrl+C`.
  - À l'inverse, exécuter une commande non interactive (comme `--verify` ou `recette_mca.sh etat`) avec `subprocess.PIPE` fait perdre les couleurs ou le comportement TTY de certains outils qui testent `[ -t 1 ]`.
- **Règle d'architecture recommandée (P2bis)** :
  1. **Commandes sans saisie clavier (`interactive_stdin = false`, soit 27 commandes sur 31)** : lancées en tâche de fond via un `pty.openpty()` en **sortie seule** (`stdin` fermé ou `/dev/null`), décodées au fil de l'eau avec `rich.text.Text.from_ansi()` et affichées en direct dans le panneau droit (`RichLog`), pendant que le reste de la console reste réactif.
  2. **Commandes avec saisie clavier sur le terminal (`interactive_stdin = true`, les 4 commandes 🔴 destructrices de plateforme)** : lancées via **`with app.suspend():`**, ce qui restitue temporairement le vrai terminal macOS au script bash (`[ -t 0 ]` et `[ -t 1 ]` vrais nativement), tout en tee-ant la sortie vers `/tmp/mca-console/` pour qu'elle apparaisse aussi dans l'historique de la console au retour.

### R4 — Résoudre proprement l'exigence « l'écran n'est jamais effacé » (Phase 3)
- **Constat** : l'utilisateur souhaite voir le déroulé de la recette se construire de haut en bas sans que l'écran soit effacé, tout en ayant un bandeau `Maintenant : ...` mis à jour en haut et des raccourcis clavier (`[1]`..`[9]`, déplier une étape).
- **Nuance technique importante** :
  - Un framework TUI (Textual, Bubble Tea, `curses`) utilise par défaut l'*Alternate Screen Buffer* du terminal : tant qu'on est dans l'application, les étapes s'empilent dans un conteneur `VerticalScroll` (aucune étape passée n'est effacée), mais dès que l'utilisateur quitte (`q`), le terminal restaure l'écran d'avant le lancement et le déroulé disparaît de la fenêtre du terminal.
- **Solution recommandée** :
  1. **Pendant l'exécution (dans Textual)** : utiliser un conteneur `VerticalScroll` où chaque étape franchie (`✔ 5.1`, `✔ 5.2`…) ajoute un widget `StepCard` immuable (jamais supprimé, jamais réécrit quand une étape suivante arrive ; seule l'étape en cours `…` passe à `✔` avec sa durée réelle). Un bouton ou raccourci `d` déplie/replie le détail pédagogique du paragraphe `5.x` correspondant.
  2. **À la sortie de l'écran de suivi (ou à la fermeture de la console)** : dès la sortie du contexte Textual (retour à l'écran principal du terminal), **imprimer automatiquement sur `stdout` le journal complet coloré de la session de recette qui vient de se jouer** (ainsi que le chemin du fichier `/tmp/mca-console/...`). Ainsi, l'utilisateur retrouve **toutes les étapes et tous les liens dans le défilement natif (*scrollback*) de son terminal macOS**, même après avoir quitté la console !

### R5 — Neutraliser la dérive d'API de Textual pour les futurs agents IA (Lot 2.1)
- **Constat** : `CLI_PLAN.md` identifie justement que l'API de Textual a beaucoup évolué entre 0.x et 8.x et que les LLM proposent parfois d'anciens noms (`ScrollView` au lieu de `VerticalScroll`, `TextLog` au lieu de `RichLog`, anciens décorateurs `@on`).
- **Solution recommandée dès le lot 2.1** :
  - Lors du lot 2.1 (après installation de la version épinglée de Textual dans `.venv-console/`), générer par introspection Python (`inspect`) un court fichier de référence **`mca/console/TEXTUAL_API_CONTRACT.md`** (~60 lignes) listant uniquement les 8 classes et signatures exactes autorisées dans la couche d'écran (`App`, `Screen`, `Header`, `Footer`, `OptionList`, `RichLog`, `VerticalScroll`, `ModalScreen`, `App.run_test`, `Pilot`).
  - Tout agent IA intervenant aux lots 2.4, 2.5 et 3.3 lit ce fichier avant d'écrire la couche UI : le taux d'erreur d'API tombe à zéro.

---

## 6. Ajustements recommandés sur le découpage des lots (§4.4 de `CLI_PLAN.md`)

Le découpage en lots 2.1 à 2.7 et 3.1 à 3.5 de [`CLI_PLAN.md`](CLI_PLAN.md) est très bon. Je recommande trois ajustements précis pour accélérer la réalisation et renforcer les preuves :

1. **Lot 2.1 (Preuve de faisabilité dans `/tmp`, ½ j) — Préciser les 5 critères mesurables de Go/No-Go** :
   - **(a)** `python3 -m venv /tmp/mca-poc-venv && /tmp/mca-poc-venv/bin/pip install --only-binary :all: textual==<version>` s'installe en 0 erreur sous **Python 3.15.0** (vérification de l'absence de compilation native).
   - **(b)** Exécution d'un script coloré via `pty.openpty()` affiché en temps réel dans `RichLog` sans blocage de la boucle `asyncio`.
   - **(c)** Test de `with app.suspend():` avec un script factice qui vérifie `[ -t 0 ] && [ -t 1 ]` et lit une ligne au clavier (`read -r`).
   - **(d)** Test unitaire sans terminal (`async with app.run_test() as pilot:`) lancé via `python3 -m unittest` en moins de 1 seconde.
   - **(e)** Vérification par l'utilisateur dans son terminal macOS : clic souris sur un lien OSC 8 **et** ouverture directe dans le navigateur via la touche numérique `[1]` (`open http://forgejo.local/...`), de sorte que même un terminal ne supportant pas OSC 8 offre l'ouverture en une touche.
2. **Lot 2.2 (Catalogue `commandes.toml`) — Vérification bidirectionnelle stricte avec `ALL_COMMANDS.md`** :
   - Utiliser `tomllib` (inclus dans la bibliothèque standard Python depuis 3.11, donc zéro dépendance pour le noyau !).
   - Chaque entrée de `commandes.toml` doit déclarer : `id`, `famille`, `titre`, ` patron_commande`, `risque` (`"vert" | "orange" | "rouge"`), `confirmation_interne` (`bool`), `interactive_stdin` (`bool`), `duree_indicative`, `resume_mca`, `touche_a`, `prerequis`, `section_all_commands` (ex. `"§2.3"`).
   - Le test de cohérence dans `./check_all.sh` doit non seulement vérifier que les 31 commandes de l'index d'[`ALL_COMMANDS.md`](ALL_COMMANDS.md) sont présentes, mais aussi que chaque ancre `section_all_commands` existe réellement dans `ALL_COMMANDS.md` et que le niveau de risque (🟢/🟠/🔴) est identique des deux côtés.
3. **Lot 3.1 (Noyau d'observation) — S'appuyer sur `etat --json` enrichi (R1)** :
   - Au lieu de coder un client HTTP Forgejo/Woodpecker dans `mca/console/`, étendre d'abord `recette_mca.sh etat NOM --json` et `mca/recette/etat_format.py` (testé par `test_recette_helpers.sh`), puis faire consommer ce JSON unique par le moteur de scénarios.

---

## 7. Tableau récapitulatif pour synthèse inter-IA

Si plusieurs intelligences artificielles comparent leurs recommandations sur la Phase 1, voici la fiche de positionnement d'Argon :

| Question soumise à arbitrage / revue | Position d'Argon | Justification principale |
|---|---|---|
| **D16 — Quel framework ?** | **Option A : `Textual` (Python)** dans `.venv-console/` + noyau Python standard (`tomllib`, `pty`, `unittest`) | Seul choix qui préserve l'homogénéité Python du dépôt, s'intègre nativement au `unittest` de `./check_all.sh`, offre tous les composants de la Phase 2, supporte `App.suspend()` nativement, et utilise des roues `py3-none-any.whl` compatibles Python 3.15.0. |
| **D17 — Commandes 🔴 dans la console ?** | **Option A+ : Oui**, avec confirmation du script via `App.suspend()` quand elle existe (4 commandes), **et** confirmation `o/n` de la console pour les 2 commandes 🔴 de recette qui n'ont pas de `read` interne (`projet retirer`, `remise-a-zero`) | Évite à la fois la gêne de l'Option C en recette, la double confirmation de l'Option B sur `teardown`/`restore`, et le trou de sécurité d'un lancement immédiat sans question sur `projet retirer` / `remise-a-zero`. |
| **Architecture d'observation (Phase 3)** | **Tout passer par `./recette_mca.sh etat NOM --json` enrichi** (`woodpecker_repo_id`, `pipelines`, `evenements_pr`) | Zéro secret lu côté Python, zéro duplication des appels API `fj`/`wp` déjà écrits dans les scripts bash, réutilisable tel quel par l'agent de recette autonome. |
| **Modélisation des scénarios (`quick_start.toml`)** | **Sélecteurs sémantiques dynamiques** (jamais de `PR #2` ou `pipeline #7` codés en dur) | Résiste aux inversions de numéros de PR Renovate (`#2`/`#3`) et aux réparations IA en 2 ou 3 tentatives qui décalent les numéros de pipelines. |
| **Ouverture des liens dans le suivi en direct** | **Double mécanisme** : lien cliquable OSC 8 à la souris **+** touche clavier `[1]`..`[9]` appelant `open <url>` (macOS) | Garantit à 100 % que l'ouverture du bon écran (Forgejo, Woodpecker, SonarQube) fonctionne en une seconde, quel que soit l'émulateur de terminal macOS utilisé. |
