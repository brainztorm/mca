# Supervision — MCA-391 (bandeau d'accueil relevé uniquement au démarrage)

> **Objet** : découpage en un lot unique d'exécution, prompt recopiable et contrôles de supervision pour appliquer `plan.md` d'MCA-391.

## 1. Avant de commencer

- **Accord exigé** :
  - Ce document, comme `plan.md`, n'est pas un feu vert (`AGENTS.md`, règles n° 1 à 3). Rien ne commence sans l'accord explicite de l'utilisateur pour passer MCA-391 dans `issues/present/` et exécuter le plan.
  - Si le travail est confié à un sous-agent, l'accord explicite d'orchestration (`AGENTS.md`, règle n° 2 : « orchestration OK » ou `/orchestration-ok`) doit figurer dans le message de lancement ; sans cet accord, tout s'exécute au premier plan.
- **Message de lancement du superviseur** (à donner au modèle de supervision une fois le plan approuvé) :

```text
J'approuve le plan d'MCA-391 et son passage dans issues/present/. Orchestration OK pour superviser l'exécution du lot 1 selon supervision.md d'MCA-391, sans fusionner dans main sans mon accord explicite.
```

- **Ce que fait le superviseur** : passer MCA-391 de `issues/future/` à `issues/present/` sur `main`, créer la branche `mca-391-bandeau-demarrage-unique`, confier le lot 1, vérifier indépendamment les fichiers modifiés et les contrôles, consigner son constat dans `comments.md` sur `main`, rendre compte et proposer la fusion.
- **Ce que le superviseur ne fait pas** : coder ni corriger lui-même à la place de l'exécuteur (hors gestes de ticket sur `main`), fusionner dans `main`, installer un outil, lire un secret, croire un compte rendu sans rejouer ses vérifications.
- **Dossier de travail du superviseur** : un clone dédié dans `/tmp/mca-supervision-391` (jamais le dossier d'un autre agent, MCA-324), mis à jour par `git fetch origin` avant vérification :

```bash
git clone https://github.com/brainztorm/mca.git /tmp/mca-supervision-391
```

---

## 2. Tableau des lots

| Lot | Objet (renvoi au plan) | Gestes utilisateur | Durée indicative | Façon de confier |
|---|---|---|---|---|
| Lot 1 | Relevé unique au démarrage dans `ecrans.py`, tests dans `test_console_ui.py`, documentation dans `all-commands.md`, contrôles ciblés puis `bin/check_all.sh` complet (`plan.md` §2 et §3) | Aucun | 10 à 15 min | Sous-agent (ou session dédiée) |

En cas d'écart, le superviseur en établit la cause et applique les décisions déjà prises dans `design.md` et `plan.md` ; tout choix nouveau engageant l'utilisateur suit la procédure `user-arbitration`.

---

## 3. Entrée de supervision dans le fil

Après vérification du lot 1, le superviseur ajoute une entrée dans `comments.md` (sur `main`, un paragraphe par ligne, sans lien relatif ni chemin d'issue à dossier de temps) sous le titre :

```text
## AAAA-MM-JJ HH:MM — Claude (Opus 5.5, supervision)
```

Chaque contrôle y est consigné sous la forme `commande → résultat`, suivi du commit de suivi poussé sur `main`.

---

## 4. Détail du lot

### Lot 1 — Relevé unique au démarrage, tests et documentation

**Prérequis vérifiés par le superviseur** :
- MCA-391 est dans `issues/present/` sur `main`, étiquette `in progress` posée, `question` retirée, accord de l'utilisateur cité mot pour mot dans `comments.md`, `main` poussé.
- La branche `mca-391-bandeau-demarrage-unique` existe sur `origin`, alignée sur `main`, sans blocage noté au fil.

**Prompt complet du Lot 1** :

```text
Tu es l'IA d'exécution d'MCA-391 (Relever le bandeau de l'accueil de la console uniquement au démarrage). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/mca, branche mca-391-bandeau-demarrage-unique. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/docs-read-by-code.md ; plan.md et design.md d'MCA-391.

Accord de l'utilisateur : « J'autorise l'exécution du lot 1 du plan d'MCA-391 (relevé unique au démarrage du bandeau d'accueil de la console, sans entrée Rafraîchir), avec ses tests et sa documentation, et rien d'autre. »

Règles :
- Un sujet = un commit `MCA-391 : …` de 72 caractères au plus, poussé aussitôt sur mca-391-bandeau-demarrage-unique (jamais sur main).
- À la fin comme à tout arrêt : commit et push avant de rendre la main, le travail non vérifié compris (commit « WIP, non validé » sur ta branche, jamais sur main) ; git status --short et git log @{u}.. vides, dits dans le compte rendu (AGENTS.md §1).
- Pendant le travail, tu peux exécuter les contrôles ciblés :
  1. `python3 code/mca/tools/check_project_rules.py`
  2. `PYTHONPATH=code/tests .local/venv-console/bin/python -m unittest test_console_ui test_console_plateforme test_console_manuel test_console_catalogue`
- En fin de lot (validation du ticket avant proposition de fusion), exécute le contrôle complet `bin/check_all.sh` (sans démarrer d'avance le moteur Apple `container`) :
  `L=$(mktemp /tmp/check.XXXXXX); bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran " "$L"`
  Attendu : `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`, `Ran N tests` puis `OK`.
- Interdits propres au lot :
  - Ne touche pas `code/mca/console/plateforme.py` (aucune entrée « Rafraîchir » : option 1.3).
  - Ne touche pas `bin/platform_mca.sh`, `bin/mca-init-day0-kiac_mca.sh`, `code/mca/console/console.py`, `code/mca/console/commandes.toml`, `legacy/`, ni `issues/`.
  - Dans `docs/manuals/commands/all-commands.md`, ne touche aucune ligne du tableau d'index ni aucun titre/ancre.
  - Aucune fusion, aucune commande sur un cluster, aucune lecture de secret.
- N'écris pas dans `comments.md` pendant ce lot (les tickets vivent sur main) : note tes relevés dans `.local/state/mca391-lot1-notes.txt`, ignoré par git, et rapporte-les dans ton compte rendu pour la supervision.
- Si la réalité contredit le plan, suspends le geste concerné et consigne pour la supervision le comportement observé, sa preuve et l'instruction en cause.

Vérifiable à la fin :
- `code/mca/console/ui/ecrans.py` : `AccueilScreen` ne lance `releve_en_fond()` qu'une seule fois au démarrage (`self.releve_lance`) et ne réinitialise plus `self.etat` au retour sur l'accueil.
- `code/tests/test_console_ui.py` : le test de retour sur l'accueil prouve qu'aucun second relevé n'est lancé (depuis Commandes, Tickets, Tests, panneau annulé, et retour pendant un premier relevé en cours).
- `docs/manuals/commands/all-commands.md` : indique le relevé unique au démarrage de la console (quitter et relancer pour actualiser).
- `python3 code/mca/tools/check_project_rules.py` → `RÈGLES DU PROJET : CONFORMES`, EXIT=0.
- `bin/check_all.sh` → `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`.
- `git status --short` et `git log @{u}..` vides sur `mca-391-bandeau-demarrage-unique`.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi.
```

**Vérification du superviseur (dans `/tmp/mca-supervision-391`)** :
1. Récupérer la branche et vérifier les fichiers modifiés :
   ```bash
   git -C /tmp/mca-supervision-391 fetch origin
   git -C /tmp/mca-supervision-391 checkout -B mca-391-bandeau-demarrage-unique origin/mca-391-bandeau-demarrage-unique
   git -C /tmp/mca-supervision-391 diff --name-only origin/main..HEAD
   ```
   Attendu : exactement `code/mca/console/ui/ecrans.py`, `code/tests/test_console_ui.py` et `docs/manuals/commands/all-commands.md`.
2. Vérifier les règles du projet :
   ```bash
   python3 /tmp/mca-supervision-391/code/mca/tools/check_project_rules.py --racine /tmp/mca-supervision-391
   ```
   Attendu : `RÈGLES DU PROJET : CONFORMES`, code 0.
3. Rejouer les tests d'écran de la console depuis le clone principal (qui dispose de `.local/venv-console/`) ou avec le python du venv sur le clone de supervision :
   ```bash
   PYTHONPATH=/tmp/mca-supervision-391/code/tests /Users/fire/code/projects/arm/mca/.local/venv-console/bin/python -m unittest test_console_ui test_console_plateforme test_console_manuel test_console_catalogue
   ```
   Attendu : `OK`, code 0.
4. Contrôler le résultat complet de `bin/check_all.sh` consigné par le lot 1 (ou le rejouer sur la branche si le moindre doute subsiste).

---

## 5. Fin

Une fois le lot 1 vérifié vert :
1. Sur `main` : consigner les preuves dans `comments.md`, cocher les cases d'« Attendu » de `issue.md` et retirer `in progress` (commit dédié poussé sur `main`).
2. Proposer à l'utilisateur la fusion de `mca-391-bandeau-demarrage-unique` dans `main` **sans la lancer** (`AGENTS.md` §1 : aucune fusion sans accord explicite) :
   ```bash
   git checkout main && git merge --no-ff mca-391-bandeau-demarrage-unique && git push origin main
   ```
3. Après accord et fusion de la branche (puis suppression de la branche locale et distante), déplacer MCA-391 de `issues/present/` vers `issues/past/` dans un commit de déplacement seul et pousser `main`.
