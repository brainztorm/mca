# Supervision — MCA-388 (remise à niveau de la documentation)

> **Objet** : découpage en trois lots d'exécution, prompts recopiables et contrôles de supervision pour appliquer `plan.md` d'MCA-388 sans risque sur les fichiers lus par le code.

## 1. Avant de commencer

- **Accord exigé** :
  - Ce document, comme `plan.md`, n'est pas un feu vert (`AGENTS.md`, règles n° 1 à 3). Rien ne commence sans l'accord explicite de l'utilisateur pour passer MCA-388 dans `issues/present/` et exécuter le plan.
  - Si le travail est confié à des sous-agents, l'accord explicite d'orchestration (`AGENTS.md`, règle n° 2 : « orchestration OK » ou `/orchestration-ok`) doit figurer dans le message de lancement ; les outils `Agent` et `Workflow` demandent en plus confirmation à l'écran (`.claude/settings.json`). Sans cet accord, tout s'exécute au premier plan.
- **Message de lancement du superviseur** (à donner au modèle de supervision une fois le plan approuvé) :

```text
J'approuve le plan d'MCA-388 et son passage dans issues/present/. Orchestration OK pour superviser l'exécution des lots 1, 2 et 3 selon supervision.md d'MCA-388, sans fusionner dans main sans mon accord explicite.
```

- **Ce que fait le superviseur** : passer MCA-388 de `issues/future/` à `issues/present/` sur `main`, créer la branche `mca-388-mise-a-jour-documentation`, confier un lot à la fois, vérifier chaque lot indépendamment avant de passer au suivant, consigner son constat dans `comments.md` sur `main`, rendre compte et proposer la fusion.
- **Ce que le superviseur ne fait pas** : coder ni corriger lui-même à la place de l'exécuteur (hors gestes de ticket sur `main`), fusionner dans `main`, installer un outil, lire un secret, croire un compte rendu sans rejouer ses vérifications.
- **Dossier de travail du superviseur** : un clone dédié dans `/tmp/mca-supervision-388` (jamais le dossier d'un autre agent, MCA-324), mis à jour par `git fetch origin` avant chaque vérification :

```bash
git clone https://github.com/brainztorm/mca.git /tmp/mca-supervision-388
```

---

## 2. Tableau des lots

| Lot | Objet (renvoi au plan) | Gestes utilisateur | Durée indicative | Façon de confier |
|---|---|---|---|---|
| Lot 1 | Manuels et documents de référence ordinaires, écarts A1 à A5, B6 à B10 (manuels), C11 à C14 (manuels) (`plan.md` §2 Lot 1) | Aucun | 10 à 15 min | Sous-agent (ou session dédiée) |
| Lot 2 | Fichiers lus par le code et configuration : `config/mca.env`, `diagnostics.md`, `all-commands.md`, `user-acceptance-plan.md` (`plan.md` §2 Lot 2) | Aucun | 10 min | Sous-agent (ou session dédiée) |
| Lot 3 | Contrôle complet `bin/check_all.sh` sur la branche, alignement de `.claude/skills/controller-short-cycle/SKILL.md` sur `main` (`plan.md` §2 Lot 3) | Aucun | 10 min | Sous-agent (ou session dédiée) |

Le superviseur vérifie intégralement un lot avant de confier le suivant. En cas d'écart, il établit la cause et applique les décisions déjà prises dans `plan.md` ; tout choix nouveau engageant l'utilisateur suit la procédure `user-arbitration`.

---

## 3. Entrée de supervision dans le fil

Après chaque lot vérifié, le superviseur ajoute une entrée dans `comments.md` (sur `main`, un paragraphe par ligne, sans lien relatif ni chemin d'issue à dossier de temps) sous le titre :

```text
## AAAA-MM-JJ HH:MM — Claude (Opus 5.5, supervision)
```

Chaque contrôle y est consigné sous la forme `commande → résultat`, suivi du commit de suivi poussé sur `main`.

---

## 4. Détail des lots

### Lot 1 — Manuels et documents de référence ordinaires

**Prérequis vérifiés par le superviseur** :
- MCA-388 est dans `issues/present/` sur `main`, étiquette `in progress` posée, `question` retirée, accord de l'utilisateur cité mot pour mot dans `comments.md`, `main` poussé.
- La branche `mca-388-mise-a-jour-documentation` existe sur `origin`, alignée sur `main`, sans blocage noté au fil.

**Prompt complet du Lot 1** :

```text
Tu es l'IA d'exécution d'MCA-388 (Mettre à jour la documentation du dépôt après l'audit du 22/11/2026). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/mca, branche mca-388-mise-a-jour-documentation. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; plan.md d'MCA-388 (§1 et §2 Lot 1).

Accord de l'utilisateur : « J'autorise l'exécution du lot 1 du plan d'MCA-388 (manuels et documents de référence ordinaires), avec ses contrôles documentaires, et rien d'autre. »

Règles :
- Un sujet ou groupe cohérent = un commit `MCA-388 : …` de 72 caractères au plus, poussé aussitôt sur mca-388-mise-a-jour-documentation (jamais sur main).
- À la fin comme à tout arrêt : commit et push avant de rendre la main, le travail non vérifié compris (commit « WIP, non validé » sur ta branche, jamais sur main) ; git status --short et git log @{u}.. vides, dits dans le compte rendu (AGENTS.md §1).
- Ce lot ne modifie aucun fichier lu par le code ni aucun fichier de configuration : lance uniquement `python3 code/mca/tools/check_project_rules.py` à la fin du lot (ne lance pas `bin/check_all.sh`, réservé au lot 3 selon AGENTS.md §3).
- Interdits propres au lot : ne touche ni `config/mca.env`, ni `docs/manuals/administrator/diagnostics.md`, ni `docs/manuals/commands/all-commands.md`, ni `docs/testing/acceptance/user-acceptance-plan.md`, ni `.claude/skills/controller-short-cycle/SKILL.md`, ni `legacy/`, ni `issues/` ; aucune fusion, aucune commande sur un cluster, aucune lecture de secret.
- N'écris pas dans `comments.md` pendant ce lot (les tickets vivent sur main) : note tes relevés dans `.local/state/mca388-lot1-notes.txt`, ignoré par git, et rapporte-les dans ton compte rendu pour la supervision.
- Si la réalité contredit le plan, suspends le geste concerné et consigne pour la supervision le comportement observé, sa preuve et l'instruction en cause.

Vérifiable à la fin :
- Tous les fichiers listés dans `plan.md` §2 Lot 1 mis à jour exactement comme spécifié (A1 à A5, B6 à B10 partie manuels, C11 à C14 partie manuels).
- `python3 code/mca/tools/check_project_rules.py` → `RÈGLES DU PROJET : CONFORMES`, EXIT=0.
- `git status --short` et `git log @{u}..` vides sur `mca-388-mise-a-jour-documentation`.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur (dans `/tmp/mca-supervision-388`)** :
1. Récupérer la branche et vérifier la liste des fichiers touchés :
   ```bash
   git -C /tmp/mca-supervision-388 fetch origin
   git -C /tmp/mca-supervision-388 checkout -B mca-388-mise-a-jour-documentation origin/mca-388-mise-a-jour-documentation
   git -C /tmp/mca-supervision-388 diff --name-only origin/main..HEAD
   ```
   Attendu : uniquement les manuels ordinaires de `plan.md` §2 Lot 1 (aucun fichier du Lot 2, du Lot 3, de `legacy/` ou de `issues/`).
2. Vérifier les règles du projet :
   ```bash
   python3 /tmp/mca-supervision-388/code/mca/tools/check_project_rules.py --racine /tmp/mca-supervision-388
   ```
   Attendu : `RÈGLES DU PROJET : CONFORMES`, code 0.
3. Vérifier la disparition des écarts A, B et C ciblés dans le Lot 1 :
   ```bash
   grep -rn "≈ 13 min\|12 à 13 min\|de l'ordre de 20 secondes\|MCA_LAN_COMPUTERS=<peer>=192.168.64.1\|à réaliser dans MCA-350\|§5.4 du manuel\|> 30 Go\|21 images" \
     /tmp/mca-supervision-388/README.md \
     /tmp/mca-supervision-388/docs/architecture/ \
     /tmp/mca-supervision-388/docs/manuals/administrator/ \
     /tmp/mca-supervision-388/docs/manuals/developer/ \
     /tmp/mca-supervision-388/docs/testing/strategy.md || true
   ```
   Attendu : seules des mentions légitimes de `21 images` explicitement liées à `BUILD_UI_RUNNER=0` peuvent subsister.

---

### Lot 2 — Fichiers lus par le code et configuration

**Prérequis vérifiés par le superviseur** :
- Lot 1 vérifié vert et consigné dans `comments.md` sur `main`.
- Tête de `origin/mca-388-mise-a-jour-documentation` égale au dernier commit du Lot 1, aucun blocage ouvert.

**Prompt complet du Lot 2** :

```text
Tu es l'IA d'exécution d'MCA-388 (Mettre à jour la documentation du dépôt après l'audit du 22/11/2026). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/mca, branche mca-388-mise-a-jour-documentation. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/docs-read-by-code.md ; plan.md d'MCA-388 (§1 et §2 Lot 2).

Accord de l'utilisateur : « J'autorise l'exécution du lot 2 du plan d'MCA-388 (fichiers lus par le code et commentaires de config/mca.env), avec ses contrôles ciblés, et rien d'autre. »

Règles :
- Un sujet = un commit `MCA-388 : …` de 72 caractères au plus, poussé aussitôt sur mca-388-mise-a-jour-documentation (jamais sur main).
- À la fin comme à tout arrêt : commit et push avant de rendre la main, le travail non vérifié compris (commit « WIP, non validé » sur ta branche, jamais sur main) ; git status --short et git log @{u}.. vides, dits dans le compte rendu (AGENTS.md §1).
- En fin de lot, exécute uniquement les contrôles touchés :
  1. `python3 code/mca/tools/check_project_rules.py`
  2. `PYTHONPATH=code/tests python3 -m unittest test_console_catalogue test_console_manuel test_console_scenario test_diagnostic_helper`
  3. `code/tests/test_lan.sh`
  (Le contrôle complet `bin/check_all.sh` est exécuté au lot 3.)
- Interdits propres au lot :
  - Dans `config/mca.env` : ne modifie aucune affectation de variable, uniquement les commentaires L46–L47.
  - Dans `docs/manuals/administrator/diagnostics.md` : ne touche aucune ligne sous `## Catalogue fermé des constats`.
  - Dans `docs/manuals/commands/all-commands.md` : ne touche aucune ligne du tableau d'index ni aucune ancre de titre.
  - Dans `docs/testing/acceptance/user-acceptance-plan.md` : ne touche aucun titre de scénario `### <CODE> — …`.
  - Ne touche pas `.claude/skills/controller-short-cycle/SKILL.md` (lot 3 sur main), `legacy/`, ni `issues/` ; aucune fusion, aucune commande sur un cluster, aucune lecture de secret.
- Consigne tes relevés dans `.local/state/mca388-lot2-notes.txt` (ignoré par git) et rapporte-les dans ton compte rendu pour la supervision.
- Si la réalité contredit le plan, suspends le geste concerné et consigne pour la supervision le comportement observé, sa preuve et l'instruction en cause.

Vérifiable à la fin :
- `config/mca.env`, `docs/manuals/administrator/diagnostics.md`, `docs/manuals/commands/all-commands.md` et `docs/testing/acceptance/user-acceptance-plan.md` mis à jour exactement selon `plan.md` §2 Lot 2.
- `python3 code/mca/tools/check_project_rules.py` → `RÈGLES DU PROJET : CONFORMES`, EXIT=0.
- `PYTHONPATH=code/tests python3 -m unittest test_console_catalogue test_console_manuel test_console_scenario test_diagnostic_helper` → `OK`, EXIT=0.
- `code/tests/test_lan.sh` → EXIT=0.
- `git status --short` et `git log @{u}..` vides sur `mca-388-mise-a-jour-documentation`.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur (dans `/tmp/mca-supervision-388`)** :
1. Récupérer la branche et inspecter le diff exact des 4 fichiers du Lot 2 :
   ```bash
   git -C /tmp/mca-supervision-388 fetch origin
   git -C /tmp/mca-supervision-388 checkout -B mca-388-mise-a-jour-documentation origin/mca-388-mise-a-jour-documentation
   git -C /tmp/mca-supervision-388 diff origin/main..HEAD -- config/mca.env docs/manuals/administrator/diagnostics.md docs/manuals/commands/all-commands.md docs/testing/acceptance/user-acceptance-plan.md
   ```
   Attendu : aucune variable de `config/mca.env` modifiée, aucune ligne du catalogue fermé de `diagnostics.md` modifiée, aucun titre de scénario ni ancre d'index modifié.
2. Vérifier la disparition des écarts ciblés :
   ```bash
   grep -rn "relève de H2\|complétés au lot 5\|manuel développeur §6\|manuel administrateur" \
     /tmp/mca-supervision-388/docs/manuals/administrator/diagnostics.md \
     /tmp/mca-supervision-388/docs/manuals/commands/all-commands.md \
     /tmp/mca-supervision-388/docs/testing/acceptance/user-acceptance-plan.md || true
   ```
   Attendu : aucune occurrence de ces formulations obsolètes.
3. Rejouer les contrôles ciblés :
   ```bash
   python3 /tmp/mca-supervision-388/code/mca/tools/check_project_rules.py --racine /tmp/mca-supervision-388
   PYTHONPATH=/tmp/mca-supervision-388/code/tests python3 -m unittest test_console_catalogue test_console_manuel test_console_scenario test_diagnostic_helper
   ```
   Attendu : `RÈGLES DU PROJET : CONFORMES` et `OK`, code 0.

---

### Lot 3 — Contrôle complet `bin/check_all.sh` et alignement du skill sur `main`

**Prérequis vérifiés par le superviseur** :
- Lot 2 vérifié vert et consigné dans `comments.md` sur `main`.
- Ne pas démarrer d'avance le moteur Apple `container` (`bin/check_all.sh` le gère automatiquement pour `test_gitops_yaml`, MCA-380). Vérifier seulement qu'une image locale `mca-controller` est présente si nécessaire (`supervision-plan`, MCA-377).

**Prompt complet du Lot 3** :

```text
Tu es l'IA d'exécution d'MCA-388 (Mettre à jour la documentation du dépôt après l'audit du 22/11/2026). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/mca, branche mca-388-mise-a-jour-documentation puis main (uniquement pour le skill). Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; plan.md d'MCA-388 (§1 et §2 Lot 3).

Accord de l'utilisateur : « J'autorise l'exécution du lot 3 du plan d'MCA-388 (validation complète bin/check_all.sh sur la branche d'implémentation et alignement du skill controller-short-cycle sur main), et rien d'autre. »

Règles :
- Sur `mca-388-mise-a-jour-documentation` :
  1. Vérifie `python3 code/mca/tools/check_project_rules.py` (attendu : `RÈGLES DU PROJET : CONFORMES`, EXIT=0).
  2. Lance le contrôle complet obligatoire :
     `L=$(mktemp /tmp/check.XXXXXX); bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran " "$L"`
     Attendu : `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`, `Ran N tests` puis `OK`.
  3. Ne démarre pas le moteur `container` à la main avant `bin/check_all.sh` (le lanceur le gère seul, MCA-380).
- Sur `main` (règle des skills, AGENTS.md §1) :
  1. Bascule sur `main` à jour (`git pull --ff-only`).
  2. Mets à jour uniquement `.claude/skills/controller-short-cycle/SKILL.md` selon `plan.md` §2 Lot 3 (suppression de l'obligation de sourcer `.local/fast.env` à la main, généralisation de `gitops-test-fast-1`, mention de `--governance-align`).
  3. Vérifie `python3 code/mca/tools/check_project_rules.py` (attendu : `RÈGLES DU PROJET : CONFORMES`, EXIT=0). Ne relance pas `bin/check_all.sh` sur `main` (modification d'un skill seul, AGENTS.md §3).
  4. Commite (`MCA-388 : aligner le skill controller-short-cycle`, 72 caractères au plus) et pousse sur `main`.
- À la fin comme à tout arrêt : commit et push avant de rendre la main ; `git status --short` et `git log @{u}..` vides sur les deux branches, dits dans le compte rendu.
- Interdits absolus : aucune fusion (`git merge`) de `mca-388-mise-a-jour-documentation` dans `main`, aucune modification dans `issues/` ni `legacy/`, aucune commande sur un cluster, aucune lecture de secret.
- Consigne les sorties dans `.local/state/mca388-lot3-notes.txt` (ignoré par git) et rapporte-les intégralement dans ton compte rendu.
- Si la réalité contredit le plan ou si `bin/check_all.sh` échoue, arrête-toi et consigne la sortie exacte pour la supervision sans contourner aucun contrôle.

Vérifiable à la fin :
- `bin/check_all.sh` complet vert (`EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`) sur `mca-388-mise-a-jour-documentation`.
- `.claude/skills/controller-short-cycle/SKILL.md` aligné, commité et poussé sur `main` ; `check_project_rules.py` vert sur `main`.
- `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : commits, preuves exactes (`EXIT=0`, totaux de tests, durée), chaque fichier modifié et pourquoi.
```

**Vérification du superviseur (dans `/tmp/mca-supervision-388`)** :
1. Vérifier les deux branches distantes et le diff du skill sur `main` :
   ```bash
   git -C /tmp/mca-supervision-388 fetch origin
   git -C /tmp/mca-supervision-388 log --oneline -n 5 origin/main
   git -C /tmp/mca-supervision-388 log --oneline origin/main..origin/mca-388-mise-a-jour-documentation
   ```
   Attendu : seul le commit du skill sur `main`, et les commits documentaires sur `origin/mca-388-mise-a-jour-documentation`.
2. Vérifier la conformité des règles sur `origin/main` et sur `origin/mca-388-mise-a-jour-documentation` :
   ```bash
   git -C /tmp/mca-supervision-388 checkout -B main origin/main
   python3 /tmp/mca-supervision-388/code/mca/tools/check_project_rules.py --racine /tmp/mca-supervision-388
   git -C /tmp/mca-supervision-388 checkout -B mca-388-mise-a-jour-documentation origin/mca-388-mise-a-jour-documentation
   python3 /tmp/mca-supervision-388/code/mca/tools/check_project_rules.py --racine /tmp/mca-supervision-388
   ```
   Attendu : `RÈGLES DU PROJET : CONFORMES` dans les deux cas.
3. Vérifier le journal complet de `bin/check_all.sh` fourni au Lot 3 (`TOUS LES CONTRÔLES SONT VERTS`, `EXIT=0`, `OK`), ou le rejouer dans `/tmp/mca-supervision-388` en cas de doute.

---

## 5. Fin et proposition de fusion

1. Le superviseur consigne les résultats définitifs du Lot 3 dans `comments.md` sur `main`, coche les cases d'« Attendu » vérifiées dans `issue.md` (uniquement celles prouvées), commite et pousse sur `main`.
2. Le superviseur présente le compte rendu final à l'utilisateur et **propose** la fusion de `mca-388-mise-a-jour-documentation` dans `main`, **sans jamais la lancer sans accord explicite** (`AGENTS.md` §1) :
   ```bash
   git checkout main && git pull --ff-only && git merge --no-ff origin/mca-388-mise-a-jour-documentation && git push origin main
   ```
3. Seulement **après** l'accord explicite de l'utilisateur et la fusion effective :
   - retirer l'étiquette `in progress` de `issue.md` et noter la fusion dans `comments.md` (commit sur `main`),
   - déplacer le dossier d'MCA-388 vers `issues/past/` dans un commit de déplacement seul (`PROJECT_RULES.md` §4.1),
   - supprimer la branche `mca-388-mise-a-jour-documentation` (locale et distante) si l'utilisateur confirme, puis vérifier `git status --short` et `git log @{u}..` vides.
