# RULES.md — Règles d'organisation, de nommage et de documentation d'MCA

> **Objet** : dire où se range chaque fichier, comment il se nomme et comment la documentation vit, pour que le projet reste ordonné
> et lisible par les humains comme par les agents d'IA, au lieu de diverger en fichiers et dossiers « dans tous les sens ».
>
> **Statut** : proposition rédigée à la demande de l'utilisateur, **en attente de son adoption**. L'organisation cible (§2) **n'est pas
> encore appliquée** : la migration (§11) ne se fait que sur son accord explicite (règle n° 1 d'`AGENTS.md`). Les points encore à trancher
> sont au §12.
>
> **Comment lire ce document** : chaque règle porte sa source entre crochets (`[S3]`, voir §13). Une règle marquée **[projet]** est un
> choix propre à MCA, pas un standard : elle se discute. Tout le reste vient de standards ou d'usages bien établis.

---

## 0. Pourquoi ces règles

Un agent ne connaît du projet que ce qui est **dans le dépôt** : *« ce que l'agent ne peut pas lire dans le dépôt n'existe pas pour
lui »* [S9]. Il s'oriente avec les **noms de dossiers, les noms de fichiers et les dates**, qui sont pour lui des signaux sur l'usage de
chaque fichier [S1]. Trop de contexte le dessert : *« l'efficacité d'un agent baisse quand il reçoit trop de contexte »* [S6]. Un
dépôt bien rangé, avec des fichiers courts et à un seul sujet, est donc la condition d'un travail fiable avec des agents. Il en va de même
pour un humain qui reprend le projet.

---

## 1. Principes (ils priment sur tout le reste)

| N° | Principe | Source |
|---|---|---|
| P1 | **Le dépôt est la seule source de vérité.** Décisions, plans, revues et règles y sont écrits en Markdown. Ce qui n'est que dans un chat, une mémoire d'agent ou une tête n'existe pas. | [S9] [S7] [S12] |
| P2 | **Un fichier = un sujet = une nature.** On ne mélange pas dans un même fichier un plan, un journal, des décisions et des revues, ni un tutoriel, un guide pratique, une référence et une explication. | [S14] [S7] [S8] |
| P3 | **Séparer ce qui guide (stable) de ce qui change (daté).** Ce qui guide décrit l'état présent, en un seul fichier par sujet. Ce qui change s'écrit en fichiers datés, un par événement, archivés tels quels. | [S9] [S12] [projet, idée de l'utilisateur] |
| P4 | **Chaque information à un seul endroit** ; ailleurs, un lien. *« La duplication est un mal. »* | [S10] |
| P5 | **La documentation change dans le même commit que ce qu'elle décrit.** | [S10] [S11] |
| P6 | **Documentation minimale et élaguée** *« comme un bonsaï »*. Ce qui est faux ou mort sort aussitôt (dans `legacy/`). | [S10] |
| P7 | **Écrire pour un humain d'abord**, en mots fonctionnels, puis la partie technique et les schémas. | [S10] [projet] |
| P8 | **Le fichier d'instructions des agents est court et sert de carte** (moins de 200 lignes) : il renvoie vers les documents au lieu de les contenir. | [S2] [S3] [S6] [S9] |
| P9 | **Divulgation progressive** : index → document → détail. L'agent ne charge que ce dont la tâche a besoin. | [S1] [S4] [S6] |
| P10 | **Une règle sans exception devient un contrôle automatique** (test, hook, règle de refus), pas une phrase de plus. *« Si vous renforcez sans cesse une ligne et que l'agent l'oublie encore, cette ligne doit devenir un hook. »* | [S3] [S9] |
| P11 | **Un document daté ne se réécrit pas.** Une décision acceptée, une revue ou une entrée de journal reste telle quelle. Si la situation change, on écrit un **nouveau** document qui renvoie à l'ancien. | [S7] [S8] [S13] |

---

## 2. Organisation cible des dossiers

```
mca/
├── README.md              présentation publique du projet (humains)
├── AGENTS.md              carte pour les agents : règles absolues, commandes, garde-fous, liens (< 200 lignes)
├── RULES.md               ce document : organisation, nommage, documentation
├── CHANGELOG.md           (facultatif) ce qui a changé, en mots fonctionnels, pour les humains
├── *.sh                   COMMANDES D'ENTRÉE que l'administrateur tape (platform, acceptance, reset, Day-0…)
├── mca.env, *.example, requirements-*.txt, .gitignore, .shellcheckrc   configuration lue par les outils
├── mca/                code de la plateforme (contrôleur, console, workers, GitOps, recette, outils)
├── tests/                 TOUT le code de test (test_*.py, test_*.sh) + tests/README.md (comment les lancer)
├── docs/
│   ├── README.md          SOMMAIRE : une ligne par document, toujours à jour
│   ├── governance/        CE QUI GUIDE : stable, un seul fichier par sujet, décrit l'état présent, sans date
│   │   ├── vision.md            objectifs, périmètre, phases, hors périmètre
│   │   ├── requirements.md      cahier des charges : exigences et scénarios attendus
│   │   ├── architecture.md      vue d'ensemble : contexte, composants, déploiement, limites connues
│   │   ├── controller.md        architecture détaillée d'un composant (un fichier par composant important)
│   │   ├── business-rules.md    règles de gestion (ce qui bloque, priorités, phases)
│   │   └── decisions/           UNE DÉCISION PAR FICHIER : 0001-titre.md … ; README.md = registre
│   ├── design/            ÉTUDES ET CONCEPTIONS : une par sujet, statut en tête ; réalisée ou abandonnée → legacy/
│   ├── supervision/       CE QUI CHANGE : daté, un fichier par événement, jamais réécrit (sauf le tableau de bord)
│   │   ├── dashboard.md         où en est-on, reste à faire, décisions attendues (court, réécrit à chaque point)
│   │   ├── tasks/               une fiche par tâche ouverte : t094-titre.md ; tasks/done/ quand elle est terminée
│   │   ├── journal/             journal d'avancement, ajout seulement : un fichier par mois, 2026-10.md
│   │   └── reviews/             revues, audits, points d'étape, check-ups : AAAA-MM-JJ-sujet[-relecteur].md
│   ├── manuals/           MANUELS : administrator.md, developer.md, commands.md, commands-cheatsheet.md…
│   ├── testing/           TESTS ET RECETTE : stratégie de non-régression, plans de recette, campagnes
│   │   ├── strategy.md          ce que couvre chaque famille de tests, carte des tests, contrôle complet ou ciblé
│   │   ├── acceptance-plan.md   plan de recette utilisateur (UAT)
│   │   ├── agent-acceptance-plan.md   recette jouée par l'agent
│   │   └── campaigns/           une campagne de recette par fichier : AAAA-MM-JJ-sujet.md (résultats, défauts)
│   └── assets/            schémas et images (.drawio, .png, .svg)
├── legacy/                SEUL dossier d'archives (anciens scripts et documents) ; legacy/README.md dit ce qu'il contient
├── .agents/skills/<nom>/SKILL.md   procédures répétables pour les agents (standard ouvert Agent Skills)
├── .claude/settings.json  règles imposées par la machine (hooks, refus) ; rien de personnel
└── .local/                (ignoré par git) jetons, clés, dumps, archives d'images : jamais lu par un agent
```

### 2.1 Règles de rangement

- **R1 — Racine en liste fermée** [S9] [projet]. À la racine, seulement : les fichiers conventionnels (§3.2), les commandes d'entrée
  `*.sh`, la configuration lue par les outils et les dossiers de l'arborescence ci-dessus. **Aucun nouveau document à la racine** :
  il va dans `docs/`.
- **R2 — `docs/governance/` : ce qui guide** [S12] [S15] [projet]. Un seul fichier par sujet, qui dit **l'état présent** : vers où l'on va,
  quelle est l'architecture, quels sont les choix en vigueur. Pas de date ni d'historique dans le texte ; l'historique est dans git, dans
  `decisions/` et dans `supervision/journal/`. Quand un choix change, on modifie le document **et** on ajoute une décision.
- **R3 — `docs/governance/decisions/` : une décision par fichier** [S7] [S8] [S13] (détail au §5). Le registre est `decisions/README.md` :
  une ligne par décision, avec son statut.
- **R4 — `docs/design/` : études et conceptions** [S9] [S10]. Une étude, une spécification ou un plan de réalisation par sujet, avec en tête
  son statut (`brouillon`, `en arbitrage`, `adoptée`, `réalisée`, `abandonnée`). Une fois réalisée, ce qu'elle a décidé passe dans
  `governance/` (architecture, décisions) et l'étude part dans `legacy/`. Les avis d'autres modèles sur une étude vont dans
  `supervision/reviews/`.
- **R5 — `docs/supervision/` : ce qui change** [S9] [S5] [S16] [projet]. Fichiers datés, un par événement. Seul `dashboard.md` se
  réécrit : il est **court** (cible : moins de 150 lignes [projet]) et ne garde pas d'historique.
- **R6 — `docs/manuals/` : les manuels**, rangés par public (administrateur, développeur) et par usage (guide pratique ou référence) [S14].
- **R7 — `docs/testing/` : tout ce qui documente les tests et la recette** [projet, demande de l'utilisateur]. Plans, stratégie de
  non-régression, campagnes datées. **Le code des tests n'y est pas** : il est dans `tests/` à la racine.
- **R8 — `tests/` à la racine : tout le code de test** [S17]. Les tests sont séparés du code de l'application, ce qui permet aussi de les
  lancer contre ce qui est réellement livré. Les dossiers jetables (`.test-tmp/`) restent ignorés par git.
- **R9 — Documentation propre à un dossier de code** [S10]. Elle peut rester à côté du code, dans un `README.md` de ce dossier (exemple :
  `mca/console/API_TEXTUAL.md`, lu par un test). Le sommaire `docs/README.md` y renvoie.
- **R10 — Un seul dossier d'archives : `legacy/`** [S10] [projet]. On n'y exécute rien ; on ne s'en inspire pas sans vérification.
  On ne supprime pas : on archive, et on ajoute une ligne à `legacy/README.md`.
- **R11 — Aucun secret ni artefact lourd dans l'arbre de travail commun** [projet]. Jetons, clés, dumps et archives d'images vont dans
  `.local/` (ignoré par git) ; les scripts les y cherchent. Le contrôle d'hygiène du dépôt continue de vérifier qu'aucun n'est suivi par git.
- **R12 — Pas de dossier vide ni de dossier « au cas où »** [S14]. On crée un dossier quand le premier fichier arrive.

---

## 3. Nommage

### 3.1 Dossiers

- **N1 — Minuscules, en anglais, mots séparés par des tirets, caractères ASCII seulement** [S11] [S4] (`docs/governance/`,
  `docs/supervision/reviews/`). Raisons : convention dominante, et macOS ne distingue pas les majuscules des minuscules alors que git
  les distingue, d'où des renommages piégeux [S18].
- **N2 — Exceptions imposées par les outils**, et elles seules : dossiers cachés (`.github/`, `.claude/`, `.agents/`), paquets Python en
  `snake_case` (un tiret est interdit dans un nom importable).

### 3.2 Fichiers en MAJUSCULES : liste fermée

Les majuscules signalent un fichier **que tout le monde, outils compris, reconnaît par son nom** ; elles remontent en tête des listes
[S19]. Liste permise : `README.md`, `AGENTS.md`, `CLAUDE.md`, `CHANGELOG.md`, `CONTRIBUTING.md`, `SECURITY.md`, `LICENSE`, `CODEOWNERS`,
`REVIEW.md`, `SKILL.md` [S2] [S3] [S4] [S20] [S21], plus **`RULES.md`** (choix du projet). **Aucun autre fichier en majuscules.**
Exemples : pas de `PLAN.md` ni de `SPACE_BUG.md`, mais `docs/supervision/dashboard.md` et `docs/design/vm-disk-space.md`.

### 3.3 Autres documents

- **N3 — Nom en minuscules avec tirets, en anglais ; contenu en français** [S11] [projet] (cohérent avec la règle « commandes en
  anglais » d'`AGENTS.md`).
- **N4 — Le nom dit le contenu** : 2 à 5 mots, pas d'identifiant seul ni d'abréviation interne. `T89.md` ne dit rien ;
  `0029-security-label.md` dit tout.
- **N5 — Dates au format ISO `AAAA-MM-JJ`, en tête du nom**, pour les documents datés seulement (revues, campagnes, journal) [S13] [S22].
  Le tri alphabétique devient alors le tri chronologique. **Jamais** de date dans le nom d'un document stable, jamais d'autre format
  (`29_OCT_26` ou `2026-10-28` en fin de nom sont exclus).
- **N6 — Numéros** : décisions sur 4 chiffres, `0001-…`, croissants et **jamais réutilisés** [S7] [S8] [S13] ; tâches sur 3 chiffres,
  `t094-…` [projet]. Dans le texte, les identifiants restent `D29` et `T94`. Correspondance : `D29` = `0029-…`, `T94` = `t094-…`.
- **N7 — Aucun suffixe de version ou d'état** : `_v2`, `_final`, `_new`, `_old`, `.bak`, `-copie` sont interdits. Git garde les versions ; les
  anciennes vont dans `legacy/` [S10].
- **N8 — Le nom du relecteur ou du modèle n'apparaît que dans les revues** : `2026-10-21-console-plan-argon.md`.
- **N9 — Ni espace, ni accent, ni caractère spécial** [S11]. Pour changer seulement la casse sous macOS, renommer en deux temps avec
  `git mv` (`a` → `a-tmp` → `A`) ; ne jamais toucher à `core.ignorecase` [S18].

### 3.4 Code

- **N10 — Conventions du langage** : Python en `snake_case.py` ; tests `test_<sujet>.py` et `test_<sujet>.sh`, nom qui permet la
  découverte automatique [S17]. Shell : minuscules.
- **N11 — Noms de commandes en anglais US** (`start`, `stop`, `status`), règle déjà en vigueur dans `AGENTS.md`. Les noms de scripts
  existants ne changent que sur décision (chantier de renommage, voir D23).

---

## 4. Documentation : comment elle vit

- **D1 — En-tête de chaque document** : une phrase d'objet, le public visé, puis, pour une étude, une décision ou une tâche, le statut.
  Une décision ou une tâche porte sa date ; un document stable n'en porte pas [S8] [projet].
- **D2 — Fonctionnel d'abord, technique ensuite** (avec schémas : séquence, interactions, architecture, états) [projet].
- **D3 — Ne pas mélanger les natures** (Diátaxis) [S14] : un **tutoriel** fait apprendre, un **guide pratique** fait atteindre un but, une
  **référence** décrit (options, routes, formats), une **explication** fait comprendre le pourquoi. Un manuel peut contenir des guides et
  une référence, mais dans des sections séparées. Les documents de `governance/` sont des explications.
- **D4 — Tailles** :
  - `AGENTS.md` : moins de 200 lignes, cible 100 à 150 [S2] [S3] [S9] ;
  - `SKILL.md` : moins de 500 lignes [S4] ;
  - une décision : une à deux pages [S7] [S13] ;
  - `dashboard.md` : moins de 150 lignes [projet] ;
  - au-delà d'environ 800 lignes, un document se scinde par sujet [projet].
- **D5 — Liens relatifs**, vers des fichiers et des titres stables. Tout document nouveau, déplacé ou archivé est reporté dans
  `docs/README.md` **dans le même commit**.
- **D6 — Vérifier la documentation à chaque changement** : chercher avec `grep` le nom touché dans tous les `.md` (hors `legacy/`) et
  corriger ce qui est devenu faux (règle permanente de l'utilisateur, `AGENTS.md` §6.7) [S10] [S11].
- **D7 — Distinguer les faits des affirmations** : `[Vérifié]`, `[Documenté]`, `[Hypothèse]`, `[Manquant]` (usage déjà en place) [projet].
- **D8 — Pas de copie d'un document dans un autre** : un résumé de trois lignes et un lien suffisent [S10].
- **D9 — Les documents lus par le code ou par un test** (aujourd'hui `ALL_COMMANDS.md`, `USER_ACCEPTANCE_TEST_PLAN.md`,
  `mca/console/API_TEXTUAL.md`, `CONTROLEUR_MCA.md`) se traitent comme du code : contrôle complet avant commit. Leur liste est tenue
  dans `AGENTS.md` §3.

---

## 5. Décisions (ADR : *Architecture Decision Records*)

- **A1 — Une décision par fichier**, dans `docs/governance/decisions/NNNN-titre-court.md`, en Markdown, dans le dépôt [S7] [S8] [S13].
- **A2 — Contenu** (gabarit MADR, en français) [S8] [S13] :
  - titre ;
  - en-tête avec `statut`, `date`, `décideurs` ;
  - **contexte et problème** ;
  - **options étudiées**, avec leurs avantages et inconvénients ;
  - **décision** (« Nous… ») ;
  - **conséquences** : toutes, pas seulement les bonnes.

  Le plus important en premier, le détail ensuite. Pour une décision demandée à l'utilisateur, la fiche suit en plus le format
  obligatoire d'`AGENTS.md` §7.
- **A3 — Statuts** : `proposée` (en arbitrage) → `acceptée` ou `rejetée` ; plus tard `dépréciée` ou `remplacée par NNNN` [S7] [S8] [S13].
  Un arbitrage ouvert est donc une décision au statut `proposée` ; le tableau de bord en donne la liste.
- **A4 — Une décision acceptée ne se modifie plus.** Pour la changer, on écrit une nouvelle décision qui la remplace, et on ne touche dans
  l'ancienne que son statut et le lien vers la nouvelle [S7] [S13].
- **A5 — Le registre** `decisions/README.md` donne une ligne par décision : numéro, titre, statut et date. Une décision absente du registre
  n'est pas prise (règle déjà en vigueur).
- **A6 — Une décision fonctionnelle** se reporte aussi dans `governance/business-rules.md` et dans le manuel concerné, dans le même commit
  (règle déjà en vigueur).

---

## 6. Plan, tâches et journal (`docs/supervision/`)

- **T1 — Une fiche par tâche** : `tasks/tNNN-titre.md`, sur le gabarit actuel (objectif, prérequis, chemins touchés, critères
  d'acceptation, vérifications). Le statut est en tête : `PRÊTE`, `EN COURS`, `BLOQUÉE (cause)`, `TERMINÉE`. Une tâche terminée part dans
  `tasks/done/` : le dossier dit l'état [S1] [S9].
- **T2 — Une tâche à la fois, vérifiée avant d'être déclarée terminée**, puis commitée [S5]. Un test non exécuté n'est pas un test
  réussi (règle déjà en vigueur).
- **T3 — Le tableau de bord** (`dashboard.md`) répond à trois questions et rien d'autre : **où en est-on**, **ce qui reste**, **ce que
  l'utilisateur doit faire ou décider**. Il renvoie aux fiches ; il ne les recopie pas et ne garde pas les états précédents.
- **T4 — Le journal** (`journal/AAAA-MM.md`) **s'écrit uniquement par ajout**, une entrée datée par événement : ce qui a été fait, les
  commandes lancées et leur résultat, sans secret. C'est la « mémoire de progression » qu'un agent relit en reprenant le travail [S5] [S16].
- **T5 — Rien de durable dans la mémoire privée d'un agent** : ce qui doit survivre à la conversation s'écrit dans le dépôt [S1] [S9].

---

## 7. Revues et check-ups (`docs/supervision/reviews/`)

- **V1 — Un fichier par revue, daté, jamais réécrit** : `AAAA-MM-JJ-sujet[-relecteur].md`. Cela vaut pour tous les types :
  - revue de code ;
  - point d'étape ou check-up périodique ;
  - audit ;
  - revue externe par un autre modèle ;
  - revue de l'utilisateur (que l'agent ne modifie jamais) ;
  - analyse d'incident.

  Les revues s'accumulent sans grossir aucun fichier [S13] [S16].
- **V2 — Contenu type** :
  - le **périmètre** (ce qui a été regardé) ;
  - la **méthode** (commandes, outils, relecteur) ;
  - les **constats classés par gravité**, chacun avec sa preuve (fichier:ligne, commande → résultat) ;
  - **ce qui n'a pas été vérifié** ;
  - les **suites proposées**.
- **V3 — Chaque constat a une suite écrite ailleurs** : une fiche de tâche, une décision `proposée`, ou un rejet motivé. La suite se suit
  dans le tableau de bord et dans les fiches, pas en rouvrant la revue. *« Une revue sans suite n'a jamais existé. »* [S16]
- **V4 — Ce qu'on regarde dans une revue de code**, dans l'ordre :
  1. conception ;
  2. fonctionnement ;
  3. complexité ;
  4. tests (échouent-ils vraiment quand le code est cassé ?) ;
  5. noms ;
  6. commentaires (le pourquoi) ;
  7. documentation mise à jour.

  On approuve ce qui **améliore** l'état du projet, même si ce n'est pas parfait. Les questions de goût sont marquées « détail » et ne
  bloquent pas [S11].
- **V5 — Relecteur indépendant** : la revue se fait avec un contexte neuf, sans la conversation qui a produit le travail, et **par rapport
  à la spécification** (critères d'acceptation, décision). On lui demande d'écarter le style, sinon il trouvera toujours quelque chose [S3].
- **V6 — Critères de revue propres au projet** : s'ils se multiplient, ils vont dans un `REVIEW.md` à la racine (convention du service de
  revue de Claude, qui le lit en plus d'`AGENTS.md`/`CLAUDE.md`) [S21].
- **V7 — Rythme** : un point d'étape à chaque jalon (fin de lot, avant une campagne de recette, avant une mise en service), et un
  check-up complet périodique, à la fréquence que fixe l'utilisateur [projet].

---

## 8. Fichiers pour les agents

- **G1 — `AGENTS.md`**, standard ouvert lu par la plupart des agents (Codex, Cursor, Copilot, Gemini CLI, Zed, Jules…) et par Claude Code
  quand aucun `CLAUDE.md` n'existe [S2] [S3] [S23]. Il contient **seulement ce que l'agent ne peut pas deviner en lisant le code** [S3] :
  - les règles absolues ;
  - les commandes pour vérifier un travail ;
  - les pièges ;
  - les décisions qui ne se voient pas dans le code ;
  - ce qu'on a déjà dû corriger deux fois ;
  - la **carte** des documents.

  L'historique et les citations datées vont dans les décisions et le journal.
- **G2 — Pas de `CLAUDE.md`** tant qu'`AGENTS.md` suffit. **Jamais de `CLAUDE.local.md`** : sa seule présence fait que Claude Code cesse de
  lire `AGENTS.md` [S3].
- **G3 — `AGENTS.md` imbriqués** : un sous-ensemble autonome (par exemple `mca/console/`) peut avoir le sien ; le plus proche du
  fichier modifié l'emporte [S2].
- **G4 — Procédures répétables = *Skills*** [S4] [S24]. Exemples : bloc santé du cluster, cycle court du contrôleur, commit puis push,
  rédaction d'un arbitrage, vérification de la documentation.
  - Une procédure par dossier `.agents/skills/<nom>/SKILL.md`.
  - `nom` en minuscules et tirets, identique au nom du dossier.
  - `description` qui dit **quoi et quand**.
  - Corps de moins de 500 lignes, détails dans `references/`.

  Codex lit `.agents/skills/`. Claude Code lit `.claude/skills/` : une seule source, l'autre emplacement pointant vers elle (à vérifier
  au moment de la mise en place). L'agent ne charge que le nom et la description, puis le reste à la demande.
- **G5 — Règles sans exception = hooks et règles de refus** dans `.claude/settings.json`, commité [S3]. Candidats : interdire la lecture des
  fichiers secrets, `git push --force`, le lancement de sous-agents sans demande. On garde cet ensemble **petit** : un hook pour une
  préférence est de trop [S3].
- **G6 — Commencer petit et élaguer** : ajouter une consigne quand un défaut est observé, et retirer celles devenues inutiles quand les
  modèles progressent [S6] [S1].

---

## 9. Tests

- **E1 — Code des tests dans `tests/`** à la racine, nommé `test_<sujet>.py` ou `test_<sujet>.sh` [S17]. Des sous-dossiers par composant sont
  possibles quand le nombre le justifie (`tests/console/`).
- **E2 — Documentation des tests dans `docs/testing/`** : ce que couvre chaque famille, comment lancer le contrôle complet ou ciblé, ce
  qu'est la carte des tests (R7).
- **E3 — Recette** : le plan dans `docs/testing/acceptance-plan.md` ; chaque campagne jouée dans `docs/testing/campaigns/AAAA-MM-JJ-….md`,
  avec résultats, défauts et renvoi vers les fiches ouvertes.
- **E4 — Les règles d'`AGENTS.md` §3 restent** : contrôle complet avant tout commit de code, jamais d'assouplissement d'un test, aucun
  contrôle pour la documentation seule.

---

## 10. Faire respecter ces règles automatiquement (proposition)

Selon P10, ces règles devraient être vérifiées par le contrôle d'hygiène du dépôt (`test_repo_hygiene.sh`), et pas seulement écrites ici.
Rien de ceci n'est codé ; ce sera fait **sur accord** :
- racine en liste fermée (R1) ;
- majuscules réservées à la liste du §3.2 ;
- noms de documents en minuscules avec tirets sous `docs/` ;
- dates au format `AAAA-MM-JJ-` dans `reviews/`, `campaigns/` et `journal/` ;
- numéros de décision uniques et sans trou réutilisé ;
- tout document de `docs/` cité dans `docs/README.md` ;
- `AGENTS.md` de moins de 200 lignes ;
- aucun suffixe interdit (N7).

---

## 11. Correspondance avec l'existant et ordre de migration

### 11.1 Où va chaque document actuel

| Aujourd'hui (racine) | Cible | Remarque |
|---|---|---|
| `AGENTS.md` (229 lignes) | `AGENTS.md` allégé (100 à 150 lignes) | historique et citations → décisions et journal ; procédures → skills |
| `README.md` | inchangé | |
| `PLAN_AND_REVIEW.md` (1 398 lignes) | `supervision/dashboard.md` + `supervision/tasks/tNNN-*.md` + `supervision/journal/2026-10.md` | §0 (mode d'emploi) → `AGENTS.md` et skills ; §2-§3 et §7 (historiques) → `legacy/` |
| `ARCHITECTURE_ET_DECISIONS.md` | `governance/vision.md` (§1, §6), `architecture.md` (§2, §5), `business-rules.md` (§3), `decisions/0001…` (§4), §7 → `AGENTS.md` | |
| `T89.md` | `governance/decisions/0029-security-label.md` | c'est le document de la décision D29 |
| `plan_mca.md` | `governance/requirements.md` | |
| `CONTROLEUR_MCA.md` | `governance/controller.md` | lu par un test : code à adapter |
| `MANUEL_ADMINISTRATEUR.md`, `MANUEL_DEVELOPPEUR.md` | `manuals/administrator.md`, `manuals/developer.md` | cités par des scripts et par le cœur |
| `ALL_COMMANDS.md`, `AIDE_MEMOIRE_COMMANDES.md` | `manuals/commands.md`, `manuals/commands-cheatsheet.md` | `ALL_COMMANDS.md` est lu par la console |
| `readme_mca.md` | `manuals/operations-guide.md` ; résultats de recette (§8.3) → `testing/campaigns/` | |
| `USER_ACCEPTANCE_TEST_PLAN.md` | `testing/acceptance-plan.md` | lu par la console ; 1 872 lignes, à scinder par cas d'usage |
| `AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md` | `testing/agent-acceptance-plan.md` + `testing/campaigns/…` | séparer le plan du suivi |
| `CLI_PLAN.md`, `CLI_PLAN_REALISATION.md`, `CONSOLE_UAT_USER_FRIENDLY.md` | `design/console.md`, `design/console-implementation-plan.md`, `design/console-guided-quick-start.md` | cités par le code de la console |
| `ETUDE_MODES_PLATEFORME.md`, `…_IMPLEMENTATION.md` | `design/platform-modes.md`, `design/platform-modes-implementation-plan.md` | réalisé (T77) : à archiver après report dans `governance/` |
| `COMPARATIF_GITLAB_ET_FEUILLE_DE_ROUTE.md`, `SPACE_BUG.md` | `design/gitlab-comparison-roadmap.md`, `design/vm-disk-space.md` | |
| `AUDIT_CONCEPTION_2026-10-28.md`, `POINT_ETAPE_29_OCT_26.md` | `supervision/reviews/2026-10-28-design-audit.md`, `supervision/reviews/2026-10-29-checkpoint.md` | |
| `CHOIX_A_REVOIR.md` | `supervision/reviews/2026-10-22-agent-choices-to-review.md` | |
| `CONSOLE_UAT_REVIEW.md` | `supervision/reviews/AAAA-MM-JJ-console-quick-start-user.md` | revue de l'utilisateur : déplacée seulement si l'utilisateur l'accepte, jamais modifiée |
| `MCA_entry_network.drawio` | `docs/assets/mca-entry-network.drawio` | |
| `test_*.py`, `test_*.sh` (41 fichiers) | `tests/` | code : `check_all.sh`, ordonnanceur, carte des tests et imports à adapter |
| jetons, clés, dumps, archives (ignorés par git) | `.local/` | scripts à adapter |
| `.agents/skills/`, `.gemini/skills/` (vides) | `.agents/skills/` rempli ; `.gemini/` retiré s'il ne sert pas | |

### 11.2 Ordre conseillé (chaque étape = un commit, sur accord de l'utilisateur)

1. **Documents non lus par le code**, déplacés avec `git mv` (l'historique est conservé). Liens corrigés à l'aide de `grep`, sommaire
   `docs/README.md` créé. Documentation seule : aucun contrôle.
2. **Découpage** de `PLAN_AND_REVIEW.md` (tableau de bord, fiches, journal) et d'`ARCHITECTURE_ET_DECISIONS.md` (gouvernance et décisions).
   Allègement d'`AGENTS.md`.
3. **Documents cités par le code ou par un test** (D9, et les noms cités en commentaire dans `mca/console/`, les scripts et le cœur).
   C'est du code : contrôle complet avant commit.
4. **`tests/`**, puis **`.local/`** : code, contrôle complet, preuve sur le cluster de test pour les scripts.
5. **Skills, hooks, contrôle automatique** de ces règles (§10).

Le **déplacement des commandes d'entrée** `*.sh` vers un sous-dossier n'est **pas** proposé. Ce sont les commandes que l'administrateur
tape ; elles sont citées partout, et leur place à la racine est un usage courant pour les points d'entrée d'un projet.

---

## 12. Points encore à trancher par l'utilisateur

1. **Casse des dossiers de `docs/`** : `GOVERNANCE/`, `SUPERVISION/` en majuscules (proposition de l'utilisateur : ils ressortent en tête),
   ou `governance/`, `supervision/` en minuscules (état de l'art, §3.1 ; évite les pièges de casse de macOS). Ce document suit les minuscules
   en attendant.
2. **Nom de ce fichier** : `RULES.md` (demandé) ou `CONTRIBUTING.md`, le nom reconnu par GitHub et par les outils pour « comment contribuer
   et quelles conventions suivre » [S20].
3. **Langue des noms de documents** : anglais (proposé, comme les dossiers et les commandes) ou français.
4. **Lancement de la migration** (§11.2) : quelles étapes, quand.

---

## 13. Sources

| Réf. | Source | Ce qu'on en retient |
|---|---|---|
| S1 | Anthropic, [*Effective context engineering for AI agents*](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents) | contexte minimal et utile ; noms, dossiers et dates comme signaux ; notes persistantes (`NOTES.md`) ; chargement à la demande |
| S2 | [agents.md](https://agents.md/) (Agentic AI Foundation, Linux Foundation) | `AGENTS.md` à la racine, imbriqués possibles, le plus proche l'emporte |
| S3 | Claude Code : [mémoire et `AGENTS.md`](https://code.claude.com/docs/en/memory), [bonnes pratiques](https://code.claude.com/docs/en/best-practices) | moins de 200 lignes ; seulement ce que l'agent ne peut pas deviner ; hooks pour les règles sans exception ; skills pour les procédures ; revue indépendante par rapport à la spécification |
| S4 | [Agent Skills — spécification](https://agentskills.io/specification) | `SKILL.md`, nom en minuscules et tirets, moins de 500 lignes, divulgation progressive |
| S5 | Anthropic, [*Effective harnesses for long-running agents*](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents) | fichier de progression, une fonctionnalité à la fois, vérifiée puis commitée |
| S6 | Martin Fowler / Birgitta Böckeler, [*Context engineering for coding agents*](https://martinfowler.com/articles/exploring-gen-ai/context-engineering-coding-agents.html) | trop de contexte nuit ; commencer petit ; règles et skills chargés à la demande ; hooks |
| S7 | Martin Fowler, [*Architecture Decision Record*](https://martinfowler.com/bliki/ArchitectureDecisionRecord.html) | une décision par fichier, numérotée, dans le dépôt ; brève ; on remplace au lieu de modifier |
| S8 | [MADR](https://adr.github.io/madr/) | `docs/decisions/NNNN-titre-avec-tirets.md`, gabarit, statuts, en-tête `status`, `date` |
| S9 | OpenAI, *Harness engineering* (original inaccessible ici ; résumés : [1](https://ai-playbooks.pages.dev/reviews/harness-engineering-leveraging-codex-in-an-agent-first-world), [2](https://codenote.pages.dev/en/posts/harness-engineering-ai-agent-era)) | `AGENTS.md` d'environ 100 lignes comme carte ; `docs/` structuré (design-docs, exec-plans actifs et terminés) ; contrôles automatiques de la documentation |
| S10 | Google, [*Documentation best practices*](https://google.github.io/styleguide/docguide/best_practices.html) | documentation minimale, mise à jour dans le même changement, documentation morte supprimée, duplication interdite, humains d'abord |
| S11 | Google, [noms de fichiers](https://developers.google.com/style/filenames) et [revue de code](https://google.github.io/eng-practices/review/reviewer/looking-for.html) | minuscules et tirets, ASCII ; quoi regarder en revue ; approuver ce qui améliore |
| S12 | Karpathy, *LLM Wiki* ([résumé](https://denser.ai/blog/llm-wiki-karpathy-knowledge-base/)) ; définition du *context engineering* ([article](https://pureai.com/Articles/2025/09/23/Karpathy-Puts-Context-at-the-Core-of-AI-Coding.aspx)) | sources brutes intactes, documents de travail tenus par l'agent, un index et un journal chronologique ; mettre « juste la bonne information » dans le contexte |
| S13 | Michael Nygard, [*Documenting Architecture Decisions*](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions) | numéros jamais réutilisés ; statut ; décision remplacée mais gardée ; toutes les conséquences |
| S14 | [Diátaxis](https://diataxis.fr/) | tutoriel, guide pratique, référence, explication : quatre besoins, quatre formes |
| S15 | [arc42](https://arc42.org/overview) | sections d'un document d'architecture (objectifs, contexte, blocs, déploiement, risques, glossaire) |
| S16 | Google SRE, [*Postmortem culture*](https://sre.google/sre-book/postmortem-culture/) | un document par incident, gabarit, dépôt des analyses, suites suivies |
| S17 | pytest, [*Good integration practices*](https://docs.pytest.org/en/stable/explanation/goodpractices.html) | `tests/` hors du code de l'application ; `test_*.py` |
| S18 | Git sous macOS : [casse des noms](https://adamj.eu/tech/2022/12/09/git-change-case-of-filenames/) | renommer la casse avec `git mv` en deux temps ; ne pas changer `core.ignorecase` |
| S19 | [README (Wikipédia)](https://en.wikipedia.org/wiki/README) | majuscules : usage Unix pour faire ressortir quelques fichiers connus |
| S20 | GitHub, [fichiers de santé communautaire](https://docs.github.com/en/communities/setting-up-your-project-for-healthy-contributions/creating-a-default-community-health-file) | `CONTRIBUTING.md`, `SECURITY.md`… à la racine, dans `docs/` ou dans `.github/` |
| S21 | Claude Code, [personnaliser la revue de code](https://code.claude.com/docs/en/code-review-customize) | `REVIEW.md` : critères propres à la revue |
| S22 | [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) | `CHANGELOG.md` pour les humains, dates ISO 8601, pas de copie du journal git |
| S23 | Thoughtworks Technology Radar, [AGENTS.md](https://www.thoughtworks.com/radar/techniques/agents-md) | convention simple, point de départ des instructions d'un dépôt |
| S24 | OpenAI Codex, [Agent Skills](https://developers.openai.com/codex/skills) | skills du dépôt dans `.agents/skills/` |
