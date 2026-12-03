# PROJECT_RULES_ARGON.md — Revue critique et recommandations sur `PROJECT_RULES.md`

> **Objet** : analyse critique de [`PROJECT_RULES.md`](PROJECT_RULES.md) croisée avec [`AGENTS.md`](AGENTS.md) et l'état réel du dépôt, pour identifier les failles, les angles morts, les contradictions et les améliorations concrètes avant la mise en œuvre (§0).

---

## 1. Synthèse exécutive

[`PROJECT_RULES.md`](PROJECT_RULES.md) pose une architecture saine : **une seule source de vérité**, **le système de fichiers comme base de données**, et **la compatibilité native avec les trois forges (GitHub, GitLab, Forgejo)**.

Cependant, poussées à l'extrême sans soupapes, plusieurs règles créent des **impasses techniques ou opérationnelles** :
1. **Paradoxe des chemins et de l'immuabilité** : déplacer un dossier d'issue (`future/` → `present/` → `past/`) casse tous les chemins vers ses propres fichiers et images, alors même que les liens relatifs sont interdits (§4.4) et que `past/` est immuable (§4.1).
2. **Opacité au quotidien (« numéros muets »)** : des dossiers nommés uniquement `0042/` sans titre ni index obligent à ouvrir chaque fichier pour savoir ce qui est en cours, en contradiction avec l'exigence de lisibilité d'[`AGENTS.md`](AGENTS.md) §7.
3. **Angles morts des API des trois forges** : que deviennent `research.md`, `design.md` et `plan.md` sur une forge ? Comment relier un jalon par son titre alors que les API exigent un identifiant numérique ? Comment distinguer dans `past/` une issue livrée d'une issue abandonnée ?
4. **Contradictions directes avec [`AGENTS.md`](AGENTS.md)** : disparition de l'endroit où noter les preuves d'exécution en cours de tâche, incompatibilité entre le gabarit `issue.md` à 2 sections et le format obligatoire des arbitrages à 6 rubriques, et conflit d'emplacement pour les skills (`.agents/skills/` vs `skills/`).
5. **Risque élevé lors de la bascule (§3 et §9)** : mélanger dans une même opération le déplacement du code (`bin/`, `code/`, `config/`) et la reprise de ~150 tâches/décisions passées risque de casser les scripts, les tests et la console tout en noyant le dépôt.

> **Exemple immédiat (effet miroir)** : la création même de ce fichier `PROJECT_RULES_ARGON.md` à la racine du dépôt viole déjà deux règles de [`PROJECT_RULES.md`](PROJECT_RULES.md) qui « s'appliquent dès maintenant » (§0) : la liste fermée de la racine (§3) et la liste fermée des fichiers en majuscules (§6).

---

## 2. Failles critiques (bloquantes ou génératrices de bogues)

### 2.1 Le piège des chemins cassés à chaque changement d'état (§4.1, §4.4)
- **Ce que dit la règle** :
  - L'état d'une issue est son dossier : `issues/future/0042/` → `issues/present/0042/` → `issues/past/0042/` (§4.1).
  - *« Aucun lien relatif : on écrit le chemin du fichier. […] Une image utile est rangée dans le dossier de l'issue et le corps cite son chemin. »* (§4.4).
  - *« Une issue de `past/` ne se réécrit pas. »* (§4.1).
- **Ce qui va casser** :
  - Si `issue.md` (ou un autre document) écrit `issues/future/0042/schema.png` ou `issues/future/0042/design.md`, ce chemin devient **faux** dès que l'issue passe dans `present/`, puis à nouveau faux quand elle passe dans `past/`.
  - S'il faut réécrire les chemins dans `issue.md` à chaque `git mv`, alors le déplacement de dossier n'est plus un simple changement d'état, et tout autre document qui citait ce chemin se retrouve avec une référence morte.
- **Recommandation** :
  - Dans un dossier d'issue, citer les fichiers annexes **uniquement par leur nom local** (`design.md`, `schema.png`) ou via la référence logique `MCA-42/design.md` (que l'outil de synchronisation ou l'agent résout quel que soit le dossier `future/`, `present/` ou `past/`).
  - Hors de l'issue, ne jamais écrire `issues/<temps>/0042/...`, mais toujours citer `MCA-42` (ou `MCA-42 (design.md)`).

### 2.2 Perte de l'historique Git lors d'un déplacement + modification simultanés (§4.1, §1.5)
- **Ce que dit la règle** :
  - Au passage de `future/` à `present/`, si l'option retenue par l'utilisateur change le travail, *« la section Attendu est corrigée dans le même commit »* que le `git mv` (§4.1).
- **Ce qui va casser** :
  - Git ne stocke pas les renommages : il les déduit après coup par un score de similarité (50 % par défaut). Comme `issue.md` est un fichier très court (souvent 10 à 20 lignes), réécrire la section `## Attendu` dans le même commit que `git mv issues/future/0042 issues/present/0042` fait régulièrement passer la similarité sous 50 %.
  - Conséquence : Git enregistre une **suppression** + une **création**, brisant `git log --follow` alors que git est censé être l'unique journal du projet (§1, règle 5).
- **Recommandation** :
  - Soit imposer que le `git mv` d'un dossier d'issue se fasse sans réécriture lourde du fichier (ou après la mise à jour de `## Attendu` tant qu'elle est dans `future/`), soit documenter l'usage de `git log --follow -M20%`.

### 2.3 Que deviennent `research.md`, `design.md` et `plan.md` sur les trois forges ? (§1.1, §4.3)
- **Ce que dit la règle** :
  - *« Tout ce que contient une issue doit pouvoir être transféré et synchronisé par les API des versions gratuites de GitHub, GitLab et Forgejo »* (§1.1).
  - Un dossier d'issue contient `issue.md`, mais aussi `research.md`, `design.md`, `plan.md` et des images (§4.3).
- **L'angle mort** :
  - Sur GitHub, GitLab et Forgejo, l'objet `Issue` de l'API ne possède **qu'un seul champ `body`** (et un fil de commentaires) : il n'a pas de sous-documents.
  - Si `research.md`, `design.md` et `plan.md` ne sont pas synchronisés, une issue portant l'étiquette `awaiting-approval` sur la forge ne montrera ni l'étude, ni les options d'arbitrage, ni le plan à approuver.
  - S'ils sont concaténés au `body` ou postés en commentaires à l'export, la limite de **65 536 caractères** (GitHub, §4.4) s'applique à **l'ensemble** (ou par commentaire), et non au seul fichier `issue.md`.
- **Recommandation** :
  - Préciser dès maintenant au §4.3 la règle de projection sur les forges : par exemple, `issue.md` forme le `body` de l'issue, et chacun des fichiers `research.md`, `design.md`, `plan.md` correspond à un commentaire dédié (identifié par son titre `# Recherche`, `# Conception`, `# Planification`) mis à jour via l'API des commentaires, chacun soumis à la limite des 65 536 caractères.

### 2.4 Le grand déménagement (`code/`, `bin/`, `config/`, `docs/`) va casser la chaîne s'il n'est pas isolé (§3, §5, §8)
- **Ce que dit la règle** :
  - Tout le code et les tests vont dans `code/` (`code/tests/`), les scripts dans `bin/`, la configuration dans `config/`, la référence dans `docs/`.
- **Ce qui va casser dans le dépôt actuel** :
  1. **Scripts shell (`bin/`)** : tous les scripts actuels (`check_all.sh`, `mca-init-day0-kiac_mca.sh`, `platform_mca.sh`, `acceptance_mca.sh`…) résolvent leurs dépendances via `SCRIPT_DIR` à la racine. Les déplacer dans `bin/` pendant que `mca/` va dans `code/mca/` et `mca.env` dans `config/` casse tous les chemins internes et toutes les doublures des tests shell (`AGENTS.md` §5).
  2. **Quatre fichiers Markdown lus par le code (`AGENTS.md` §3)** : `ALL_COMMANDS.md` (lu par `mca/console/manuel.py`), `USER_ACCEPTANCE_TEST_PLAN.md` (lu par `mca/console/scenario.py`), `mca/console/API_TEXTUAL.md` (lu par `test_console_ui.py`) et `CONTROLEUR_MCA.md` (vérifié par `test_controleur_doc.py`). S'ils sont déplacés dans `docs/` et renommés en anglais minuscule (§5 et §6), la console et les tests tombent immédiatement en échec.
  3. **Carte des tests (`.test-tmp/carte-des-tests.json`) et `lancer_controles.py`** : les chemins des modules Python et des scripts cibles y sont codés par rapport à la racine actuelle.
- **Recommandation** :
  - Inscrire au §0 et au §9 un **découpage obligatoire en 3 lots indépendants** :
    - **Lot 1 (sans impact sur le code)** : création de `issues/` (`labels.yaml`, `milestones.yaml`, `template.md`) et reprise documentaire dans `issues/` et `docs/` (hors les 4 fichiers `.md` lus par le code).
    - **Lot 2 (les 4 fichiers `.md` couplés au code)** : déplacement dans `docs/` + mise à jour atomique des chemins dans `manuel.py`, `scenario.py`, `test_console_ui.py`, `test_controleur_doc.py` avec `./check_all.sh` vert.
    - **Lot 3 (réorganisation `bin/`, `code/`, `config/`)** : migration dédiée du code et des scripts avec adaptation de `check_all.sh` et validation sur le cluster de test.

---

## 3. Contradictions avec `AGENTS.md` à trancher

| Sujet | Ce que dit `AGENTS.md` | Ce que dit `PROJECT_RULES.md` | Problème concret et solution proposée |
|---|---|---|---|
| **Preuves de validation pendant le travail** | §6.4 : *« Noter au journal (§8) les validations réellement effectuées (commande + résultat, sans secret). »* | §1.5 : *« Il n'y a pas de journal à part. »*<br>§4.3 : *« N'y figurent jamais : […] l'historique. »* | Tant qu'une issue est en cours dans `present/`, où l'agent note-t-il les preuves de tests au fil de l'eau (surtout si la tâche prend plusieurs étapes ou s'interrompt sur un blocage) ?<br>👉 **Solution** : autoriser un fichier facultatif `verification.md` (ou une section dans `plan.md`) dans le dossier de l'issue, ou préciser que le message du commit de clôture contient obligatoirement le bloc de preuves. |
| **Format des arbitrages** | §7 : fiche obligatoire en **6 rubriques** (Situation actuelle, Question, Options avec 3 points de vue : développeurs / admin / applications, Non-décision, Recommandation, Tâches bloquées). | §2 : une question à trancher est une issue.<br>§4.3 : `issue.md` n'a que **deux sections** (`## Contexte` et `## Attendu`). | Si l'arbitrage est dans `design.md`, `issue.md` ne se suffit pas à lui-même ; si l'arbitrage est dans `issue.md`, les 2 sections `Contexte` / `Attendu` ne permettent pas de loger les 6 rubriques d'`AGENTS.md` §7.<br>👉 **Solution** : préciser au §4.3 que les 6 rubriques d'`AGENTS.md` §7 se rédigent dans `design.md` (ou autoriser une section `## Options` dans `issue.md` tant que l'issue est dans `future/`). |
| **Longueur de `AGENTS.md`** | Fait actuellement **241 lignes** (et 37 Ko avec des lignes de 500+ caractères). | §3 et §7 : *« `AGENTS.md` : moins de 200 lignes »*. | Compter uniquement les lignes pousse à entasser des paragraphes géants sur une seule ligne pour passer sous 200 lignes.<br>👉 **Solution** : fixer une limite en **octets / mots** (ex. `< 15 Ko` ou `< 2 500 mots`) en plus des 200 lignes, après transfert de la table §4 d'`AGENTS.md` vers `docs/` ou `README.md`. |
| **Emplacement des skills** | Utilise l'environnement courant (où existe déjà `skills/system/run-workflow/SKILL.md`). | §3 et §7 : impose uniquement `.agents/skills/<nom>/SKILL.md`. | Certains outils d'agents lisent `skills/` ou `.claude/`, d'autres `.agents/skills/`.<br>👉 **Solution** : vérifier quel chemin est réellement chargé par les outils utilisés sur le projet avant de déplacer `skills/`. |
| **Revues par d'autres modèles (`*_ARGON.md`, `*_FABLE.md`)** | §4 cite de nombreuses revues `*_ARGON.md` et `*_FABLE.md` créées puis archivées dans `legacy/`. | §3 : racine fermée.<br>§6 : majuscules fermées, suffixes interdits. | Aucune place n'est prévue quand l'utilisateur demande un avis contradictoire à un modèle.<br>👉 **Solution** : prévoir au §4.3 que tout avis de modèle s'écrit dans le dossier de l'issue concernée sous le nom `review-<modele>.md` (ex. `issues/future/0001/review-argon.md`). |

---

## 4. Problèmes d'ergonomie et de passage à l'échelle

### 4.1 Le syndrome des « dossiers muets » (`0001/`, `0002/`, …) (§4.2)
- **Le problème** :
  - Avec des dossiers nommés uniquement `issues/present/0042/`, un `ls issues/present/`, un arbre de fichiers ou un `git status` n'affiche qu'une suite de numéros anonymes.
  - Pour savoir quelle issue traite de Renovate ou de la console, un humain ou un agent doit lire tous les fichiers `issue.md` un par un (ou lancer `grep`).
  - De plus, pour attribuer le prochain numéro libre, il faut inspecter simultanément `future/`, `present/` et `past/` pour trouver le maximum.
- **Recommandation** :
  - Tout en gardant `0042/` comme nom de dossier (pour ne jamais avoir à renommer un dossier si le titre change), fournir une sous-commande légère dans `bin/` (ex. `bin/mca-issue list`, `bin/mca-issue next-id`, `bin/mca-issue show 42`) qui affiche à la volée le tableau `[MCA-42] [present] Titre (labels)` sans rien stocker en double (§1, règle 2 respectée).

### 4.2 Deux états manquants dans le cycle de vie des issues (§4.1, §4.5)
- **Dans `issues/present/` (« à faire » vs « en cours »)** :
  - `issues/present/` mélange les 15 sujets approuvés qui attendent leur tour (« à faire ») et le sujet précis sur lequel l'agent est en train de travailler (« en cours »).
  - Or `AGENTS.md` §6.1 exige de marquer explicitement la tâche `EN COURS` avant d'y toucher.
- **Dans `issues/past/` (« fait » vs « abandonné / rejeté »)** :
  - `issues/past/` reçoit à la fois les fonctionnalités livrées et les idées refusées (« ne pas faire », §2) ou abandonnées (§4.1).
  - Comme rien dans `issue.md` n'indique l'état (§4.3) et qu'aucune étiquette n'est prévue dans `labels.yaml` (§4.5) pour les abandons, un dossier dans `past/` dont les cases `- [ ]` ne sont pas cochées est ambigu : est-ce un oubli de cochage à la clôture ou un abandon ?
  - De plus, Forgejo ne possède pas le champ `state_reason: not_planned` de GitHub dans son API standard : sur les trois forges, seule une étiquette permet de distinguer une issue fermée par réalisation d'une issue fermée par abandon.
- **Recommandation** :
  - Ajouter deux étiquettes dans `issues/labels.yaml` (§4.5) :
    - `in-progress` (ou `doing`) : posée sur l'issue de `present/` actuellement travaillée (au plus une à la fois) ;
    - `abandoned` (ou `wontfix`) : posée sur une issue déplacée dans `past/` sans avoir été réalisée (« ne pas faire »).
  - Préciser au §4.3 qu'une issue réalisée doit avoir toutes ses cases `- [x]` cochées dans `## Attendu` au moment où elle entre dans `past/`.

### 4.3 La règle « Un paragraphe = une seule ligne » (§4.4)
- **Le problème** :
  - Écrire chaque paragraphe sur une seule ligne produit des lignes de 400 à 1 200 caractères.
  - Dans Git, le moindre mot modifié dans un paragraphe fait apparaître **tout le paragraphe** en rouge/vert dans `git diff`, rendant la relecture avant commit (`AGENTS.md` §1) beaucoup plus difficile.
  - Par ailleurs, CommonMark (utilisé par GitHub, GitLab et Forgejo/Codeberg) traite un retour à la ligne simple comme un espace tant que l'option *hard wraps* n'est pas activée, ou bien l'outil de synchronisation peut lui-même déplier (`unwrap`) les paragraphes lors de l'envoi à l'API !
- **Recommandation** :
  - Soit laisser l'outil de synchronisation joindre les lignes consécutives d'un même paragraphe à l'export (ce qui permet de garder des fichiers `.md` lisibles à ~100–120 colonnes dans git), soit limiter la règle « une ligne par paragraphe » au seul fichier `issue.md` (qui est très court) et ne pas l'imposer à `research.md`, `design.md`, `plan.md` et `docs/`.

### 4.4 Les jalons (`milestones.yaml`) référencés par leur titre (§4.6)
- **Le problème** :
  - `PROJECT_RULES.md` §4.6 utilise le `title` du jalon comme identifiant dans `issue.md` (`milestone: production-ready`).
  - Si le titre contient des espaces ou des accents, ou s'il est renommé plus tard, il faudrait modifier toutes les issues de `past/` qui le citent — ce qu'interdit le §4.1 (*« Une issue de `past/` ne se réécrit pas »*).
- **Recommandation** :
  - Utiliser dans `issues/milestones.yaml` une clé courte immuable (`id: production-ready` en `kebab-case`) distincte du `title` affichable (`title: Prêt pour la production`), exactement comme les étiquettes ont un `name` technique en minuscules et tirets (§4.5).

### 4.5 Le coût d'une micro-modification documentaire (3 commits par issue) (§2, §4.1, §5)
- **Le problème** :
  - Selon §4.1 et §5, toute modification de `docs/` passe par une issue :
    1. création dans `future/` + commit ;
    2. passage dans `present/` sur accord + commit ;
    3. modification + passage dans `past/` + commit.
  - Quand l'utilisateur donne directement un ordre immédiat (*« corrige cette phrase dans tel manuel »* ou *« ajoute ce piège dans `AGENTS.md` »*), créer une issue en 3 étapes successives est une friction artificielle.
- **Recommandation** :
  - Prévoir explicitement au §4.1 le **chemin direct sur ordre explicite** : quand la demande initiale de l'utilisateur est déjà un ordre d'exécution immédiat ne nécessitant ni recherche ni conception, l'issue est créée directement avec son résultat dans `past/` en **un seul commit** (ou `present/` → `past/`).

### 4.6 La règle « Un fichier remplacé va dans `legacy/` » + « Aucun suffixe `_v2`, `_old` » (§3, §6)
- **Le problème** :
  - Si un fichier `docs/architecture/controller.md` est remplacé une première fois, l'ancien va dans `legacy/controller.md`. S'il est remplacé une deuxième fois six mois plus tard, comment le range-t-on dans `legacy/` puisque les suffixes (`_v2`, `_old`) et les dates de version sont interdits (§6) ?
  - De plus, `legacy/` ne sert que lorsqu'un document est **supprimé ou remplacé par un autre fichier de nom différent** ; quand un fichier évolue sous le même nom, Git garde déjà toutes ses versions (§1.5).
- **Recommandation** :
  - Préciser au §3 que `legacy/` ne reçoit que les fichiers **abandonnés ou remplacés par une nouvelle structure** (comme lors de la reprise §9), jamais les versions successives d'un même fichier (qui restent dans l'historique Git), et qu'en cas d'homonymie dans `legacy/`, le chemin d'origine ou la date d'archivage (`AAAA-MM-JJ`) sert de sous-dossier.

---

## 5. Failles de la reprise de l'existant (§9)

### 5.1 Le mirage de la renumérotation chronologique totale
- **Ce que dit le §9** :
  - *« Chaque ancienne fiche devient une issue, numérotée dans l'ordre chronologique de création, comme si elle avait toujours existé. »*
- **Pourquoi c'est risqué** :
  - Le projet compte déjà les séries historiques `A1..An`, `B1..Bn`, `C`, `F`, `G1..G9` (dans `legacy/MCA_review.md`), `T01..T90` (dans `PLAN_AND_REVIEW.md`), `D01..D29` (dans `ARCHITECTURE_ET_DECISIONS.md`), plusieurs campagnes de recette et l'audit du 28/10 (64 constats).
  - Beaucoup de fiches `Txx` et `Dxx` ont été créées par lots dans le même commit. Reconstituer un ordre chronologique strict entre ~150 éléments mélangerait les numéros (`T12` deviendrait `MCA-34`, `D05` deviendrait `MCA-35`, `T13` deviendrait `MCA-36`), rendant la correspondance mentale impossible.
- **Recommandation** :
  - Numéroter par grands blocs logiques documentés (ou garder un tableau de correspondance unique `legacy/reprise-correspondance.md` / script de recherche `T89` → `MCA-xxx`) plutôt que de chercher une chronologie entrelacée à l'heure près.

### 5.2 Perte de la recherche rapide des anciens identifiants (`Txx`, `Dxx`)
- **Ce que dit le §9** :
  - *« L'ancienne référence (`T89`, `D29`) est écrite une seule fois, dans le corps de l'issue reprise (« Reprise de T89. »). »*
- **Le problème** :
  - Des centaines de messages de commits Git, de commentaires de tests (`# T75/D20`, `# T84`) et d'archives dans `legacy/` citent `Txx` et `Dxx`.
  - Sans table d'index (interdite par une lecture trop stricte du §1.2), retrouver `T75` oblige à faire un `grep -rn "Reprise de T75" issues/` à chaque lecture de l'historique.
- **Recommandation** :
  - Comme `Txx` et `Dxx` sont des identifiants **figés et historiques** (leur liste ne changera plus jamais après la reprise), soit la commande `bin/mca-issue` permet `bin/mca-issue find T89`, soit le commit de reprise génère une table figée dans `legacy/`.

### 5.3 Explosion du volume à rédiger pour les tâches déjà closes
- **Le problème** :
  - Réécrire manuellement ~120 fiches `issues/past/00xx/issue.md` avec en-tête YAML, `## Contexte` et `## Attendu` pour des tâches terminées depuis le 12/10 va consommer énormément de temps et de contexte, avec un risque de synthétiser moins bien que le texte existant.
- **Recommandation** :
  - Automatiser par un script de migration (vérifié sur un échantillon approuvé par l'utilisateur) la génération des issues de `past/` à partir de `PLAN_AND_REVIEW.md` et `ARCHITECTURE_ET_DECISIONS.md`, et concentrer l'effort de rédaction sur les issues vivantes (`present/` et `future/`) ainsi que sur `docs/`.

---

## 6. Récapitulatif des amendements proposés pour `PROJECT_RULES.md`

| Priorité | Section | Modification recommandée |
|---|---|---|
| **P1 — Bloquant** | **§0 et §9** | Découper la mise en place en **3 lots séparés** : (1) `issues/` + `docs/` non lus par le code, (2) les 4 fichiers `.md` lus par le code/tests, (3) déplacement du code vers `bin/`, `code/`, `config/`. |
| **P1 — Bloquant** | **§4.4** | Autoriser les chemins locaux au dossier de l'issue (`design.md`, `image.png`) et les références logiques `MCA-n` au lieu des chemins `issues/<temps>/0042/...` qui cassent à chaque changement d'état. |
| **P1 — Bloquant** | **§4.3** | Définir comment `research.md`, `design.md` et `plan.md` sont synchronisés vers les forges (ex. un commentaire par fichier, soumis chacun à la limite de 65 536 caractères) et comment ils accueillent les 6 rubriques d'arbitrage d'`AGENTS.md` §7. |
| **P2 — Important** | **§4.5** | Ajouter dans `issues/labels.yaml` les étiquettes `in-progress` (distinguer *en cours* de *à faire* dans `present/`) et `abandoned` (distinguer *abandonné/refusé* de *réalisé* dans `past/`, indispensable sur Forgejo). |
| **P2 — Important** | **§4.6** | Ajouter un champ `id` immuable en `kebab-case` aux jalons dans `issues/milestones.yaml` pour que renommer le `title` d'un jalon n'oblige pas à réécrire les issues de `past/`. |
| **P2 — Important** | **§4.1 et §4.3** | Préciser où vont les preuves d'exécution exigées par `AGENTS.md` §6.4 (dans `plan.md` / `verification.md` pendant le travail, puis dans le message du commit qui déplace l'issue vers `past/`) et exiger que les cases `- [x]` de `## Attendu` soient cochées à la clôture. |
| **P3 — Confort** | **§4.1** | Autoriser la création directe dans `past/` en un seul commit lorsque l'utilisateur ordonne explicitement une micro-correction immédiate sans phase d'étude. |
| **P3 — Confort** | **§4.2** | Prévoir un utilitaire léger (`bin/mca-issue`) pour lister les issues avec leur titre, calculer le prochain numéro libre et résoudre les anciennes références `Txx` / `Dxx`. |
| **P3 — Confort** | **§4.3 et §6** | Prévoir une convention pour les revues de modèles (`review-<modele>.md` dans le dossier de l'issue) afin de ne plus créer de fichiers `*_ARGON.md` / `*_FABLE.md` hors règles à la racine. |
