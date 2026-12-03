# CLI_PLAN — la console interactive d'MCA

> **Noms de commandes (note du 29/10/2026, T90)** : ce document a été écrit avant le renommage en anglais du 28/10 (T83, D23 : l'ancien nom n'existe plus). Correspondance : `remise-a-zero` → `reset`, `quitter` → `quit`, `projet ajouter|retirer` → `project add|remove`, `etat` → `status`, `panne` → `fault`, `retenue` → `hold`, `accelerer` → `fast`, `tempo off` → `./pace_mca.sh off`, `recette_mca.sh` → `acceptance_mca.sh`, `remise_a_zero_mca.sh` → `reset_mca.sh` (niveaux `acceptance`, `platform`, `all`). Les identifiants internes du catalogue de la console (`remise-a-zero-recette`, `recette-quitter`…) n'ont pas changé. Référence à jour : `ALL_COMMANDS.md`.

> **État** : les phases 3 (structure et liste des commandes) et 4 (le Quick Start UAT suivi en direct) sont **livrées et validées** ; la phase 5
> (lancer toutes les commandes depuis la liste, lots L5.1 à L5.5) est **livrée**, dans l'attente de votre validation ; la phase 6 (autres
> scénarios) n'est pas commencée. Décisions prises le 21/10/2026 (§5) : la console est écrite avec **Textual** (Python), et une commande qui
> détruit des données n'est jamais lancée sans une confirmation. Le **plan de réalisation** détaillé, référence des agents qui codent :
> [`CLI_PLAN_REALISATION.md`](CLI_PLAN_REALISATION.md).
> Votre brouillon d'origine est conservé dans l'historique git (commits `b725c33` et `1b6b1ab`).
> Deux revues croisées par d'autres IA ([`legacy/CLI_PLAN_RECO_PHASE1_ARGON.md`](legacy/CLI_PLAN_RECO_PHASE1_ARGON.md),
> [`legacy/CLI_PLAN_FABLE.md`](legacy/CLI_PLAN_FABLE.md)) ont été vérifiées dans le code et intégrées ; ce qui en est retenu, corrigé ou nuancé est
> au §6. Durée de réalisation par une IA et modèle conseillé : §4.5.
> Règle n° 1 du projet : ce plan n'est pas un feu vert ; chaque phase ne démarre que sur votre accord explicite.

---

## 1. Objectif

Aujourd'hui, MCA se pilote avec **17 scripts** et une trentaine de commandes (**32 lignes** d'index dans [`ALL_COMMANDS.md`](ALL_COMMANDS.md)), dont un
script principal de 2 456 lignes (`mca-init-day0-kiac_mca.sh`) et ses dix options. Pour agir, il faut connaître le nom du script,
la bonne option, ses paramètres et son niveau de risque, puis lire la page de manuel pour savoir ce qu'il va se passer. Pour suivre
un test de recette, il faut garder trois onglets du navigateur ouverts, les recharger toutes les 20 à 30 s et relancer
`./acceptance_mca.sh status` dans le terminal.

**Le but : une console interactive** (une application qui occupe le terminal et se pilote au clavier comme à la souris) qui sert à
deux choses, dans cet ordre :

1. **Piloter MCA sans retenir les commandes.** On choisit une commande dans une liste au lieu de la taper. Avant de la lancer, le
   haut de l'écran explique ce qu'elle va faire sur MCA : rôle, niveau de risque, durée, ce qu'elle touche, la commande exacte.
   On la lance, et elle s'exécute exactement comme si on l'avait tapée dans un terminal, avec sa sortie affichée en direct.
2. **Jouer la recette en la regardant se dérouler.** On choisit un test du [plan de recette](USER_ACCEPTANCE_TEST_PLAN.md), en
   commençant par le **Quick Start UAT**. La console relève l'état de départ, puis affiche **chaque étape au moment où elle se
   produit** sur le cluster, dans Forgejo, Woodpecker et SonarQube. Les étapes s'empilent les unes sous les autres et **l'écran n'est
   jamais effacé** : on voit le déroulé se construire. **Cette exigence est absolue pour la recette** (phase 4
   et tous les tests du plan de recette) : il faut voir les phases s'enchaîner jusqu'au résultat, sans perdre le contexte. Ailleurs,
   elle n'est pas absolue : l'affichage **s'adapte à la commande**. Une commande dont il est utile de suivre le déroulé le garde à
   l'écran ; la liste des commandes et son panneau d'information se mettent à jour normalement quand on se déplace. Chaque étape explique ce qui se passe, pourquoi, et où en sont le test et le
   système. Elle donne aussi des **liens cliquables** qui ouvrent la bonne page du bon logiciel dans le navigateur.

**Ce que la console ne fait pas.** Elle ne remplace aucun script : elle les lance. Elle ne contient aucune logique d'MCA en propre
et ne contourne aucune confirmation. Les scripts restent utilisables seuls, comme aujourd'hui. Rien ne change pour la chaîne
(contrôleur, pipelines, Renovate) ni pour les applications qu'elle déploie.

## 2. Les phases

| Phase | Contenu | État |
|---|---|---|
| **1** | Étude (choix du framework) et principes | **terminée** (§3, §4.1 à §4.3) ; décisions prises (§5) |
| **2** | **Plan de réalisation** : arborescence, formats, comportements, écrans, lots, critères d'acceptation, tests — [`CLI_PLAN_REALISATION.md`](CLI_PLAN_REALISATION.md) | **version 2**, après les relectures de Fable et d'Argon (intégrées, bilan au §13 du plan de réalisation) |
| **3** | **Structure de la console et liste des commandes** : menu principal, écran « Commandes » (on parcourt toutes les commandes d'[`ALL_COMMANDS.md`](ALL_COMMANDS.md) avec les flèches, chacune affiche ses informations), sous-menu « Recette ». **Aucune commande n'est lancée.** **Validée quand vous pouvez** : (1) parcourir la liste des commandes avec les flèches ; (2) voir s'afficher les informations de la commande sélectionnée ; (3) ouvrir le sous-menu « Recette » ; (4) y choisir et lancer « Recette rapide / Quick Start UAT », qui affiche « Ce test sera effectivement lancé lorsque la phase 4 sera implémentée » sans rien exécuter | **livrée** (lots L3.1 à L3.4 et documentation L3.5, 21/10/2026) ; **en attente de votre validation** (les quatre points, et l'essai des liens dans iTerm2 et Zed) |
| **4** | **Le Quick Start UAT joué de bout en bout et suivi en direct** : **objectif prioritaire**. Le test lance lui-même ses commandes (remise à zéro, contrôle, tempo, enregistrement du projet, remise en état), chacune avec l'explication de ce qu'elle change sur la plateforme | **livrée** (lots L4.1 à L4.8, 21-22/10/2026) : joué en réel depuis la console, verdict **OK** en ≈ 25 min |
| **5** | Lancer **toutes** les commandes depuis la liste, avec les vérifications que chaque lancement donne le bon résultat | **livrée** (lots L5.1 à L5.5, 22/10/2026) ; **en attente de votre validation** (essai d'une commande à saisie dans un vrai terminal) |
| **6** | Les autres scénarios du plan de recette | à planifier une fois la phase 4 prouvée |
| **7** | Pistes, à voir selon ce qui se révélera utile (§4.6) | idées seulement |

---

## 3. Phase 1 — Étude : quel framework ?

### 3.1 Ce dont on part [Vérifié le 21/10/2026]
- **Langages du projet** : bash (scripts) et Python (contrôleur, workers, `mca/recette/etat_format.py`, plusieurs centaines de tests `unittest`).
  `./check_all.sh` enchaîne `shellcheck` et `unittest` ; il n'existe aucun outillage Node, Go ni Rust.
- **Installation : ce n'est pas une contrainte** (précision de l'utilisateur) : on peut installer ce qu'on veut (Go, Rust, Node,
  bibliothèques Python…). Ce qui est déjà présent sur le Mac n'entre donc pas dans le choix du framework.
- **Terminaux : aucune exigence de compatibilité à ce stade** (précision de l'utilisateur). La console visera les terminaux courants de
  macOS ; une compatibilité particulière ne deviendra un critère que si vous en exprimez le souhait.
- **Source d'observation déjà prête** : `./acceptance_mca.sh status NOM --json` rend en **1,2 s** (mesuré sur `demo-app`) 17 rubriques :
  PR et étiquettes, tâches du contrôleur, projet arrêté, dette de sécurité, production, préproductions, Renovate, Jobs de réparation,
  issue de dette, tempo, pannes. C'est assez rapide pour un relevé toutes les 3 à 5 s.
- **Les commandes dangereuses posent leur question dans un vrai terminal** : `teardown_mca.sh:59` et `restore.sh:96` refusent de
  continuer sans terminal. La console devra donc soit faire tourner le script dans un pseudo-terminal, soit lui rendre l'écran le
  temps de sa question.
- **Le Quick Start UAT est déjà écrit comme une suite d'étapes observables** (`USER_ACCEPTANCE_TEST_PLAN.md`, étapes 0 à 8 et 5.1 à
  5.10, avec les numéros de PR et de pipelines attendus) : c'est déjà presque la spécification du suivi en direct.

### 3.2 Critères
Vos quatre critères (C1 à C4), complétés par six autres qui pèsent pour ce projet :

| # | Critère | Ce qu'on regarde |
|---|---|---|
| C1 | Licence | Open source standard (MIT, Apache 2, BSD, GPL), sans clause maison |
| C2 | Rapidité de réalisation | Composants prêts à l'emploi (listes, filtres, journaux, formulaires) ou tout à écrire |
| C3 | Maintenance et évolutions | Quantité de code par écran, stabilité de l'API, vitalité du projet |
| C4 | Adapté aux LLM | Langage et framework bien connus des modèles, garde-fous (typage, compilation), tests automatiques possibles |
| C5 | Cohérence avec le projet | Réutiliser le code et les tests existants ou introduire un nouveau langage |
| C6 | Installation (information seulement) | Ce qu'il faut installer : pas un critère de choix, l'installation étant libre |
| C7 | Capacités indispensables | Journal qui s'allonge sans effacer l'écran ; liens cliquables ; script lancé dans un vrai terminal ; suivi en direct pendant qu'on navigue |
| C8 | Tests sans terminal | Simuler touches et clics dans `./check_all.sh`, comparer l'écran à une capture de référence |
| C9 | Pérennité | Âge du projet, mainteneurs, rythme des versions |
| C10 | Chaîne d'approvisionnement | Nombre de dépendances tirées, versions épinglables |

### 3.3 Les candidats

| Framework | Langage | Licence (C1) | À installer (C6) | Verdict |
|---|---|---|---|---|
| **Textual** (+ Rich) | Python | MIT | environnement Python local dans le projet + 6 à 8 paquets | **recommandé** |
| **Ink** | TypeScript / React | MIT | paquets npm locaux (quelques dizaines) + TypeScript | finaliste |
| **Bubble Tea** (+ Bubbles, Lip Gloss) | Go | MIT | Go, sur toute la machine (Homebrew) | finaliste |
| Ratatui | Rust | MIT | Rust, sur toute la machine (≈ 1 Go) | écarté |
| tview | Go | MIT | Go | écarté |
| OpenTUI | TypeScript + Zig | MIT | Bun | écarté (trop jeune) |
| gum (Charm) | outil appelé depuis bash | MIT | Homebrew | écarté pour le cœur (aucun écran permanent) |
| prompt_toolkit | Python | BSD-3 | paquet Python | écarté (fait pour les invites de saisie, pas pour un suivi en direct) |
| curses | Python (fourni avec Python) | licence de Python (PSF) | **rien** | écarté de fait : son seul atout (ne rien installer) ne compte plus (option D de la fiche D16) |

Les trois finalistes, et `curses` pour mémoire, **pour ce projet** :

**Textual (Python)**
- ➕ **Même langage que le reste du projet** : la console réutilise directement `etat_format.py` et la lecture des relevés ; ses tests
  entrent dans le `unittest` de `./check_all.sh`, sans nouvel outillage (C5, C8).
- ➕ **Composants prêts** (C2) : listes filtrables, arbres, onglets, tableaux, formulaires, journal qui s'allonge (`RichLog`), affichage
  Markdown (une page d'`ALL_COMMANDS.md` peut s'afficher telle quelle), palette de commandes intégrée (Ctrl+P) : c'est précisément
  « choisir une commande dans une liste ».
- ➕ **Les capacités indispensables existent** (C7) : rendre l'écran à un script le temps de sa question (`App.suspend()`), tâches de fond
  pour suivre le cluster pendant qu'on navigue, liens cliquables dans le texte, mode « inline » qui laisse le déroulé dans
  l'historique du terminal après la sortie.
- ➕ **Tests sans terminal** (C8) : `App.run_test()` simule touches et clics ; capture d'écran SVG pour comparer à une référence.
- ➖ **Python 3.15 est très récent** : la série 8.x de Textual (versions publiées en 2026) est annoncée jusqu'à 3.14 [Documenté, PyPI].
  Le risque est faible : Textual et ses dépendances sont écrits entièrement en Python, sans partie compilée à refaire pour chaque
  version de Python [Documenté, revue Argon]. La compatibilité reste à **prouver en premier** (lot L3.1, critère a).
- ➖ **API qui a beaucoup bougé** (série 0.x, puis 1.0, puis 8.x en trois ans) : un LLM propose parfois une API ancienne. Parade : version
  épinglée, tests, et une couche d'écran mince (§4.1, P3). La société Textualize a cessé son activité commerciale en 2025 ; le projet
  continue en open source et publie toujours des versions [Documenté, à revérifier au lot L3.1].
- ➖ Démarrage en ≈ 0,5 s ; pas de binaire unique. Ce n'est pas un problème ici : la console vit à côté des scripts qu'elle lance.

**Ink (TypeScript / React)**
- ➕ Son composant `<Static>` fait **exactement** ce que demande le suivi de recette (phase 4) : les lignes terminées restent figées au-dessus, une petite
  zone vivante en dessous. Claude Code et Gemini CLI sont construits ainsi.
- ➕ React et TypeScript sont parmi les technologies les mieux connues des LLM ; TypeScript attrape les erreurs avant l'exécution (C4).
- ➖ **Nouveau langage et nouvel outillage** dans le projet : npm, compilation TypeScript, outil de test (vitest, ink-testing-library),
  à ajouter à `./check_all.sh`. Aucune réutilisation du code Python.
- ➖ **Beaucoup de dépendances npm** (C10) : plus de paquets à épingler et à surveiller.
- ➖ Listes, tableaux et défilement viennent de composants tiers de qualité inégale. Rendre la main à un script interactif se fait à la
  main (démonter l'interface, lancer, remonter).

**Bubble Tea (Go)**
- ➕ Très mature et très utilisé. Modèle clair (un état, une fonction qui l'affiche). Impression « au-dessus » de la zone vivante,
  comme `<Static>`. `tea.ExecProcess` rend l'écran à un script. Écosystème complet : listes, défilement, styles, formulaires, Markdown.
- ➕ Binaire unique ; Go est simple et bien connu des LLM, avec un compilateur strict et `go test`.
- ➖ **Quatrième langage du projet** (Go). Aucune réutilisation du code Python : la lecture
  des relevés est à réécrire, ou il faut appeler le script et relire sa sortie.
- ➖ Le modèle « un état, une fonction » est verbeux : beaucoup de code par écran. La v2 est récente et les LLM mélangent souvent
  v1 et v2 [Hypothèse].

**Sans dépendance : `curses` (fourni avec Python)**
- ➕ Rien à installer ni à épingler, même langage que le projet (atout devenu sans poids : l'installation est libre).
- ➖ Tout est à écrire à la main : défilement, couleurs, souris, liens, redimensionnement, formulaires. Il faut compter **deux à trois
  fois plus de temps**, et le code obtenu est plus fragile. Les LLM connaissent `curses`, mais les erreurs d'affichage y sont
  fréquentes et difficiles à tester.

**Pourquoi les autres sont écartés.** **Ratatui** : excellent pour des outils très rapides, mais c'est un langage de plus, sans rien réutiliser. Il redessine
tout l'écran à chaque image, donc le journal qui s'allonge est à gérer soi-même. La compilation est lente et la boucle d'essai d'un
LLM plus longue. Il ne réutilise rien du projet. **tview** : widgets classiques, moins souple que Bubble Tea pour du texte riche mis à
jour en direct, avec le même inconvénient d'un langage de plus (Go). **OpenTUI** : prometteur mais jeune, et repose sur Bun, encore peu répandu. **gum** :
idéal pour ajouter un menu à un script bash en dix lignes, mais il n'offre ni écran permanent ni suivi en direct, donc pas de
suivi de recette. **prompt_toolkit** : fait pour les invites de saisie, pas pour un tableau de bord.

### 3.4 Lesquels conviennent le mieux aux LLM ?
« Adapté aux LLM » recouvre sept choses : le modèle connaît-il le langage, connaît-il le framework, l'API est-elle stable,
des garde-fous attrapent-ils ses erreurs, peut-on tester sans terminal, la boucle d'essai est-elle rapide, et le projet cadre-t-il
déjà son travail (règles, tests, contrôles) ?

| Aspect | Textual | Ink | Bubble Tea | Ratatui | curses |
|---|---|---|---|---|---|
| Connaissance du langage | forte | forte | forte | moyenne | forte |
| Connaissance du framework | moyenne | moyenne (React forte) | moyenne | moyenne | forte |
| Stabilité de l'API | faible | forte | moyenne | faible | forte |
| Garde-fous (typage, compilation) | faibles | forts | forts | très forts | faibles |
| Tests sans terminal | forts (simulation + captures) | moyens (dernière image en texte) | moyens (captures de référence) | moyens | faibles |
| Boucle d'essai | immédiate | compilation | compilation rapide | compilation lente | immédiate |
| Cadrage par **ce** projet | **fort** (`unittest`, `check_all.sh`, règles existantes) | faible (tout à créer) | faible (tout à créer) | faible | fort |

**Lecture.** Dans l'absolu, **Ink et Bubble Tea sont un peu plus sûrs pour un LLM** grâce au typage et à la compilation. Dans **ce**
projet, **Textual l'emporte** : le LLM travaille dans le langage, les tests et les règles qui encadrent déjà tout le reste. Son point
faible, une API qui bouge, se neutralise par une version épinglée, des tests de chaque écran et une couche d'écran mince au-dessus
d'un noyau sans dépendance. Un mauvais appel à Textual casse alors un test, jamais la logique.

### 3.5 Recommandation (retenue par l'utilisateur le 21/10/2026, §5)
**Textual**, installé dans un environnement Python local au projet, avec une version épinglée, et l'architecture du §4.1. En second
choix : **Ink**, si vous préférez les garde-fous de TypeScript et acceptez un deuxième outillage.

---

## 4. Principes, ce que vous verrez, et organisation (le détail des lots : `CLI_PLAN_REALISATION.md`)

### 4.1 Principes (valables quel que soit le framework)
- **P1 — La console lance, elle ne refait rien.** Chaque action est une commande d'`ALL_COMMANDS.md`. Elle est affichée telle quelle avant le lancement et reste copiable.
- **P2 — Aucune confirmation contournée.** Jamais de `--oui` ni de `CONFIRM_DESTROY` passés à la place de l'utilisateur. Le script
  pose sa propre question dans un vrai terminal, mot pour mot comme aujourd'hui. Une commande 🔴 dont le script ne pose **aucune**
  question reçoit la confirmation de la console : on tape un nom (décision du 21/10/2026, §5).
- **P2bis — Deux façons de lancer une commande, choisies au catalogue** (revue Argon, R3, corrigée) :
  - **sans saisie possible** : la commande tourne en fond dans un pseudo-terminal en sortie seule (entrée fermée) ; sa sortie s'affiche
    en direct, en couleurs, pendant que la console reste utilisable ;
  - **avec une saisie possible** : la console **rend l'écran** au script le temps de son exécution (`App.suspend()`) ; il pose ses
    questions dans le vrai terminal, et sa sortie est recopiée dans `/tmp/mca-console/` pour l'historique. Sept commandes peuvent
    demander une saisie [Vérifié, code] : le Day-0 sans option (mot de passe du Mac pour `/etc/hosts`, `mca-init-day0-kiac_mca.sh:783` ;
    jeton Woodpecker, `:2062`), `--finalize` (jeton), `--destroy` (nom du cluster, `:2291`, puis mot de passe, `:2309`),
    `resume-and-update-kiac-ips.sh` (mot de passe, `:51`), `teardown_mca.sh` (`:60`), `restore.sh` (`:98`),
    `reset_mca.sh platform|tout` (`:35`). Une question qui n'apparaît que parfois (mot de passe déjà mémorisé, jeton
    déjà présent) suffit à classer la commande « avec saisie possible ».
- **P3 — Deux couches.** Un **noyau sans dépendance** (Python seul) contient le catalogue des commandes, le relevé de l'état, le calcul
  de ce qui a changé et le déroulé des scénarios ; il est entièrement testé par `./check_all.sh`. Par-dessus, une **couche d'écran
  mince** (le framework). Changer de framework plus tard ne demandera de réécrire que cette couche.
- **P3bis — Un deuxième rendu, en texte pur : le « fil »** (revue Fable). Sur le même noyau, `./console_mca.sh recette quick-start
  --fil` écrit le déroulé ligne après ligne sur la sortie standard (heure, ✔ / … / ⚠, explication, liens numérotés),
  sans jamais rien effacer, jusqu'au verdict. Python seul, sans Textual. Ce rendu satisfait l'exigence du suivi de recette
  (« l'écran n'est jamais effacé », absolue pour la recette, §1) par construction ; il sert de filet si Textual déçoit ; il donne à l'agent de recette les mêmes scénarios que vous (avec une variante
  `--json`) ; il rend les tests du moteur indépendants de tout écran (fil produit en rejeu comparé à un fil de référence). Dans l'écran
  Textual, le suivi devient : le fil, plus le bandeau « Maintenant ».
- **P4 — Une seule source pour les commandes, et pas de deuxième copie de la prose** (précisé par la revue Fable). Le catalogue
  `mca/console/commandes.toml` ne contient que ce qu'une machine ne peut pas lire dans la page de manuel : identifiant, gabarit de
  commande et paramètres (nom, type `projet` | `texte` | `fichier` | `choix`, obligatoire ou non), famille, risque, confirmation propre
  au script, saisie possible, durée indicative (un nombre, pour l'alerte ⚠), paragraphe d'`ALL_COMMANDS.md`. Les explications affichées
  (rôle, effets, ce qui est touché) sont **lues dans `ALL_COMMANDS.md`** : la colonne « Rôle » de l'index et le paragraphe de la
  commande. Test de cohérence **par paragraphe et par variante**, pas par comptage : plusieurs lignes de l'index regroupent des
  variantes de risques différents (`project list|ajouter|retirer` : 🟢 / 🟠 / 🔴) ; chacune a sa propre entrée, avec son risque.
- **P5 — Une seule source d'observation, en lecture seule : `./acceptance_mca.sh status NOM --json`, enrichi** (revue Argon, R1). La
  console n'appelle ni Forgejo, ni Woodpecker, ni `kubectl` elle-même, **pas même pour le bandeau de santé** (revue Fable : on ajoute
  « nœuds prêts » au relevé, qui contient déjà tempo et pannes). Elle n'a ni client réseau ni identifiant : elle lance un script et lit
  du JSON. Il manque aujourd'hui à ce relevé
  ce que la phase 4 doit montrer [Vérifié : 17 rubriques, aucune sur les pipelines ni les commentaires] ; on lui ajoute, sans toucher aux
  rubriques existantes : l'identifiant Woodpecker du dépôt (pour le lien `http://woodpecker.local/repos/<id>`), les derniers pipelines
  (numéro, évènement, branche, état, étape en échec) et les commentaires « MCA : … » des PR (réparation lancée, correction publiée,
  candidat validé, escalade). Les accès à Forgejo et Woodpecker existent déjà dans le kit (`acceptance_mca.sh:414`, `wp GET
  "/repos/lookup/…"`). Bénéfices : les identifiants restent lus à un seul endroit, et l'agent de recette profite du même relevé.
  Durée du relevé à mesurer aux lots L3.1 et L4.2 (aujourd'hui 1,2 s ; objectif : moins de 3 s). **Cadence** : un relevé toutes les 5 s, jamais
  deux à la fois (si le précédent n'est pas fini, le tour est sauté et le bandeau le dit). **Deux limites du relevé actuel à relever**
  [Vérifié] : 10 PR au plus (`acceptance_mca.sh:586`, suffisant pour le Quick Start, juste pour une campagne : passer à 30) ; le relevé
  exige le cluster (`:583`), donc le rejeu (P7) lit des fichiers et n'appelle jamais le script. Les nouvelles rubriques passent par la
  liste blanche d'`etat_format.py` (aucun secret possible). Jamais d'écriture pour observer, aucun secret affiché, aucun jeton créé.
- **P6 — Les scénarios de recette décrits en données.** Un fichier par scénario (`mca/console/scenarios/quick_start.toml`…) liste
  les étapes : commande éventuelle, condition qui prouve que l'étape a eu lieu, explication, liens, durée attendue. Un test vérifie que
  chaque étape renvoie à un paragraphe existant d'`USER_ACCEPTANCE_TEST_PLAN.md`.
- **P6ter — Le moteur de scénarios** (revue Fable ; c'est le vrai travail de la phase 4) :
  - **pas de mini-langage dans le fichier TOML** : il cite des **conditions nommées**, écrites et testées en Python dans le noyau, avec
    des paramètres (« PR ouverte par `renovate-bot` étiquetée `security` », « pipeline de cette PR en échec sur `regression` »,
    « production prête », « dette à 0 faille »). La phase 6 ajoute des conditions, pas un langage ;
  - **les étapes forment un ensemble, pas une file** : chacune déclare les étapes qui doivent la précéder ; à chaque relevé, le moteur
    examine toutes celles dont les prérequis sont ✔. Dans le Quick Start, 5.3 et 5.4 arrivent dans un ordre variable et 5.9 chevauche
    5.8 : un moteur « étape suivante » resterait bloqué ;
  - **les imprévus sont des règles générales**, valables pour tous les scénarios : PR escaladée, projet arrêté, panne active, 2ᵉ
    tentative de réparation, pipeline arrêté (« killed »), chacun avec l'explication du tableau « Si ça ne se passe pas comme prévu » ;
  - **le moteur est une fonction pure** : (scénario, avancement, relevé précédent, relevé courant, heure) → (nouvel avancement,
    évènements). Ni réseau, ni horloge interne : rejouer, c'est fournir une liste de relevés horodatés.
- **P6bis — Reconnaître les PR et les pipelines à ce qu'ils sont, jamais à leur numéro** (revue Argon, R2). Les numéros changent d'un
  passage à l'autre : deux PR de Renovate peuvent s'inverser (`USER_ACCEPTANCE_TEST_PLAN.md`, Quick Start, étape 5), et une réparation
  réussie à la 2ᵉ tentative décale tous les pipelines suivants. Le scénario décrit donc chaque objet comme la colonne « Comment le
  reconnaître » du plan de recette (« la PR de `renovate-bot` étiquetée `security` », « le pipeline `pull_request` de cette PR en échec
  sur `regression` »). L'écran et les liens affichent ensuite le **numéro réellement observé**.
- **P7 — Enregistrer et rejouer.** Chaque suivi enregistre ses relevés dans `/tmp/mca-console/`. Le mode « rejeu » les réaffiche sans
  cluster, ce qui permet des tests rapides, de mettre au point les explications et de faire une démonstration hors ligne.
- **P7bis — Le déroulé de la recette reste dans le terminal après la sortie** (revue Argon, R4). Pendant le suivi, chaque étape franchie est un bloc
  qui ne change plus ; seule l'étape en cours évolue. Quand on quitte, la console réimprime le déroulé complet (étapes, heures, liens)
  dans le terminal normal : il reste consultable en remontant l'historique, en plus du fichier enregistré dans `/tmp/mca-console/`.
  Cette réimpression, c'est le fil (P3bis) ; en mode fil, rien à réimprimer.
- **P9 — Un test est unitaire** (précision de l'utilisateur). Chaque test du plan de recette part d'un état de départ connu, jamais d'un
  état laissé par un test précédent. Lancer un test, c'est donc lancer d'abord ses prérequis : **remise à zéro de la recette**, tempo
  rapide, vérification de l'état de départ. Si cet état n'est pas compatible avec le test (plateforme en échec, panne restée active…),
  le test ne démarre pas et la console dit pourquoi et quoi faire. La remise à zéro fait partie du test : l'écran d'accueil du test dit
  ce qu'elle va effacer, et **lancer le test vaut confirmation** (une seule action ; décision du 21/10/2026, §5). De même, la remise en état de
  fin fait partie du test : la question « Remettre en état maintenant ? » vaut confirmation de la remise à zéro de fin (`./reset_mca.sh acceptance`, qui retire le projet de démonstration, comme à l'étape 8 du plan de recette).
- **P10 — Chaque commande lancée par un test explique ce qu'elle fait à la plateforme** (précision de l'utilisateur). Avant et pendant
  son exécution, la console dit, en mots simples, **quels composants elle modifie, de quoi à quoi, et ce que cela vous permettra
  d'observer**. Ces explications sont écrites dans le scénario, à côté de la commande ; la sortie du script s'affiche ensuite telle
  quelle. Exemple pour le tempo rapide (§4.3).
- **P8 — Les règles du projet s'appliquent.** Fichiers dans le projet et `/tmp` seulement, nouveau script ajouté à `check_all.sh`,
  `ALL_COMMANDS.md` et les manuels mis à jour dans le même commit, préflight en une commande (règle P3 du projet).

### 4.2 Phase 3 (structure et liste des commandes) puis phase 5 (lancement) : ce que vous verrez
Une seule commande à retenir : `./console_mca.sh` (nom aligné sur les scripts de la racine ; à confirmer). Au démarrage : un bandeau MCA, puis l'écran ci-dessous.
```
┌ MCA — console ─────────────── cluster ✔ 2 nœuds prêts · tempo : normal · pannes : aucune ┐
│ ./mca-init-day0-kiac_mca.sh --verify                               🟢 lecture seule        │
│ Contrôle complet de conformité : registre, isolation réseau, IA locale, production…           │
│ Durée ≈ 1 à 2 min · ne modifie rien · relançable à volonté · ALL_COMMANDS §2.3                │
│ Commande exacte : ./mca-init-day0-kiac_mca.sh --verify                                     │
├──────────────────────────────────┬────────────────────────────────────────────────────────────┤
│ Installation et exploitation     │ (sortie de la commande, en direct, une fois lancée)        │
│   ▸ Contrôle de conformité   🟢  │                                                            │
│     Prendre en compte un projet🟠│                                                            │
│ Recette                          │                                                            │
│     État d'un projet         🟢  │                                                            │
│     Tempo des tests          🟠  │                                                            │
│ Sauvegarde et restauration       │                                                            │
│     Restaurer Forgejo        🔴  │                                                            │
└ ↑↓ choisir · / filtrer · Entrée lancer · F1 manuel · h historique · q quitter ────────────────┘
```
- **Liste groupée par familles** (celles d'`ALL_COMMANDS.md`), filtrable en tapant quelques lettres.
- **Panneau du haut** (le cœur de la demande) : ce que la commande fait **sur MCA**, son risque 🟢 🟠 🔴, sa durée, ce qu'elle
  touche, ce qu'il faut avoir fait avant et la commande exacte, lus dans `ALL_COMMANDS.md` (P4). F1 ouvre le paragraphe complet.
- **Paramètres** demandés dans un petit formulaire : `NOM` choisi dans la liste des projets, raison de `--resume-project`, fichier de
  sauvegarde…
- **Lancement depuis la liste** (livré en phase 5) : 🟢 sur Entrée ; 🟠 après
  « Lancer ? (o/n) » ; 🔴 avec une seule confirmation (décision du 21/10/2026, §5 : la question du script, posée dans le vrai terminal ; depuis T61 toutes les commandes 🔴 lançables en posent une, donc la console n'ajoute aucune question ; elle ne ferait taper un nom que pour une commande 🔴 sans confirmation propre, ce qui n'existe plus : 🟠 = on répond o/n, 🔴 = on répond au script). Commandes « avec saisie possible » : l'écran est rendu au script (P2bis). Sortie en direct avec ses couleurs, code de
  sortie et durée à la fin. Chaque lancement est noté dans l'historique de la session, et sa sortie est enregistrée dans
  `/tmp/mca-console/`.
- **Affichées pour information seulement** (non lançables) : `source mca/recette/outils_agent.sh` (il ne s'exécute pas, il se charge dans un terminal), les contrôles un par un et le moteur de la restauration ; les points d'entrée internes (`ALL_COMMANDS.md` §9) ne sont pas listés ; leur page reste lisible par F1.

### 4.3 Phase 4 — Le Quick Start UAT : ce que vous verrez
On choisit « Recette → Quick Start UAT ». La console présente le test : son but, sa durée (≈ 20 min), les identifiants du navigateur,
et **ce que la remise à zéro préalable va effacer** (P9). On lance le test : à partir de là, tout s'enchaîne sans autre action de votre
part, de la remise à zéro au verdict. Chaque commande lancée par le test commence par expliquer ce qu'elle fait à la plateforme
(P10), par exemple :
```
14:01:12  ▶ Tempo rapide de recette — ./pace_mca.sh on
            J'accélère les délais d'attente de la plateforme, pour que vous voyiez en ≈ 20 min ce qui prendrait des heures :
            · Renovate, le robot des mises à jour, passera toutes les minutes au lieu de toutes les 15 min :
              la PR de sécurité apparaîtra dans la minute ;
            · le contrôleur MCA regardera les PR toutes les 5 s au lieu de 60 s : chaque étape s'enchaînera aussitôt ;
            · le scan des failles en production aura lieu toutes les 2 min au lieu de 6 h : vous verrez l'issue « dette de
              sécurité » se mettre à jour, puis se fermer ;
            · l'attente du démarrage d'une nouvelle version passera de 300 à 90 s, les relances après panne de 60 à 10 s.
            Ce qui ne s'accélère pas : la réflexion de l'IA locale, les pipelines, le démarrage des applications.
            Tout reviendra aux valeurs normales à la fin du test.
14:01:15  ✔ Tempo rapide actif (5 s).
```
À partir de « ✔ projet demo-break activé » (t0), la console suit seule :
```
Quick Start UAT — demo-break                 t0 + 04:12 · étape 5.6 sur 5.10 · attendu : production vers t0 + 7 min
Maintenant : 3 PR ouvertes · production : aucune (0 pod) · dette : 2 failles · tempo rapide · aucune panne
─────────────────────────────────────────────────────────────────────────────────────────────────────────────
14:02:10  ✔ Étape 3 — demo-break enregistré (t0). La faille est connue de la plateforme ; Renovate passe dans la minute.
            [1] PR  http://forgejo.local/ci-admin/demo-break/pulls     [2] pipelines  http://woodpecker.local/repos/12
14:02:31  ✔ 5.1 — La plateforme constate la faille : pipeline #1 vert ; issue #1 « dette de sécurité » : 2 failles (marked 3.0.8)
            [3] issue #1
14:03:05  ✔ 5.2 — Renovate ouvre la PR de sécurité #2 « update dependency marked to v4 [security] »
            Seuls package.json et package-lock.json changent : personne n'a encore touché au code.   [4] PR #2
14:03:40  ✔ 5.4 — Les tests cassent (voulu) : pipeline #2 rouge sur « regression », « marked is not a function »
            [5] pipeline #2
14:04:20  … 5.5 — L'IA locale est appelée : réparation 1/3 en cours (Job repair-demo-break-2-…)
```
- **L'état de départ** est relevé et affiché avant t0 : « avant : aucune PR, 2 failles, pas de production ». S'il n'est pas celui que
  le test attend, le test s'arrête avant de commencer et dit pourquoi (P9).
- **Chaque étape s'ajoute sous la précédente** quand sa condition est observée (✔), avec l'heure. L'étape en cours porte « … ».
  L'écran n'est jamais effacé ; le bandeau « Maintenant » est la seule partie qui se met à jour.
- **Explications** : pour chaque étape, ce qui se passe et pourquoi, repris des paragraphes 5.1 à 5.10 du plan de recette. Une touche
  déplie l'explication complète.
- **Liens** : cliquables à la souris, et ouvrables au clavier par leur numéro (`[4]`, qui lance `open <adresse>` : marche même si le
  terminal ne sait pas rendre un lien cliquable). Chaque lien mène à la page exacte : telle PR, tel pipeline, l'issue de dette,
  SonarQube. Les numéros affichés (`PR #2`, `pipeline #7`…) sont ceux observés, pas ceux du plan de recette (P6bis).
- **Imprévus** : un évènement que le scénario n'attend pas (PR escaladée, projet arrêté, panne) s'affiche en ⚠ avec son explication.
  Une étape qui dure plus de deux fois sa durée attendue affiche ⚠ et renvoie au tableau « Si ça ne se passe pas comme prévu ».
- **Fin** : verdict (« la PR #2 est fusionnée, l'issue #1 fermée, la production tourne sur la version corrigée »), puis la remise en
  état de l'étape 8 (retrait de `demo-break`, délais normaux), lancée par le test avec son explication. Refaire le même test ou en
  lancer un autre recommence par la remise à zéro (P9). Le déroulé complet est enregistré pour votre fiche de résultat (§0.4 du plan de recette) et
  réimprimé dans le terminal à la sortie (P7bis).

### 4.4 Ordre de réalisation (résumé ; la référence est `CLI_PLAN_REALISATION.md` §7)
| Phase | Lots | Contenu |
|---|---|---|
| **3** — structure et liste (validée) | L3.1 → L3.5 | preuve de faisabilité (dont les liens dans iTerm2 et Zed, les zones fixes et défilante, la question oui / non) ; lecture d'`ALL_COMMANDS.md` et catalogue ; lanceur `./console_mca.sh` ; écrans Accueil, Commandes, Manuel, Recette et navigation ; documentation et **votre validation** |
| **4** — Quick Start (validée) | L4.1 → L4.8 | confirmation dans `project remove` et `remise-a-zero` (T61) ; relevé enrichi ; moteur de suivi ; le Quick Start en données avec les explications de chaque commande ; exécution des commandes du test ; déroulé du test et rendu « fil » ; écran du test ; passages réels puis **votre passage** |
| **5** — toutes les commandes (livrée) | L5.1 → L5.5 | lancement depuis la liste (paramètres, une seule confirmation selon le risque, écran « Exécution », historique), invariant exécuté des confirmations de toutes les commandes 🔴 sur les vrais scripts copiés avec de faux outils, commandes qui demandent une saisie (terminal rendu au script, sortie recopiée), essais réels comparés au terminal, documentation ; **votre validation attendue** |
| **6** — autres scénarios | à détailler | dans l'ordre des campagnes du plan de recette (§8 : R — Raison d'être, puis M — Mise en service, puis le reste de C — Complète, les pannes en dernier) ; chaque scénario = un fichier de données et, au besoin, de nouvelles conditions ; ½ h à 2 h par scénario une fois le moteur prouvé ; scénarios longs (SEC-8, SEC-10) en tempo rapide |

### 4.5 Durée de réalisation par une IA, et organisation
| Phase | Temps de travail de l'agent | Temps réel avec vos vérifications | Ce qui fixe la durée |
|---|---|---|---|
| **3 — structure et liste** | **36 min réelles** (estimé : ≈ 6 h) | — | Faite le 21/10/2026, de 18 h 46 à 19 h 22 |
| **4 — Quick Start** | **≈ 3 h réelles** (L4.1 à L4.6 : 1 h 50, de 20 h 02 à 21 h 54 ; estimé à l'origine : 17 à 20 h) | dans la soirée | Le code et ses tests ne demandent **aucune attente** : relevés rejoués et faux scripts, `./check_all.sh` en ≈ 1 min 20. Seul L4.8 touche le vrai cluster, **toujours en tempo rapide** (`./pace_mca.sh on`) : un passage enregistré (arrêté dès le cœur du test validé, ≈ 7 à 10 min), les corrections en rejeu (secondes), un passage final complet (≈ 20 min, plus la remise à zéro). Ce qui ne s'accélère pas : la réflexion de l'IA locale, les pipelines, le démarrage des applications |
| **5 — toutes les commandes** | **≈ 1 h 20 réelles** (22/10/2026, de 01 h 06 à 02 h 28) | — | Essais réels des commandes, une par une |

[Hypothèse : cluster sain, accords donnés sans attente.] **Modèles** : Sonnet 5.5 en effort élevé pour la plupart des lots ; **Opus 5.5
en effort élevé** pour le relevé enrichi (L4.2), le moteur (L4.3) et les passages réels (L4.8) ; l'agent principal orchestre, relit,
lance `./check_all.sh`, commite et vous rend compte (détail : `CLI_PLAN_REALISATION.md` §7 et §10). Un sous-agent ne peut pas vous poser
de question ; vos vérifications restent les vôtres (liens au lot L3.1, validation au lot L3.5, passage du Quick Start au lot L4.8) ;
chaque phase ne démarre qu'avec votre accord (règle n° 1).

**Limite d'utilisation de votre abonnement.** L'agent ne voit pas votre pourcentage d'utilisation ni ce qu'il reste : il ne peut donc
pas s'arrêter de lui-même avant la limite. Quand elle est atteinte, tout s'arrête (agent principal et sous-agents), au milieu d'un lot
s'il le faut ; les fichiers déjà écrits restent sur le disque, et chaque lot terminé est commité (un lot interrompu ne l'est jamais).
L'agent programme au lancement une **reprise automatique à l'heure de remise à zéro** que vous lui donnez ; à cette heure, si la session
est inactive, il relit le journal et `git status` et reprend le lot interrompu depuis son dernier état vérifié. Conditions : la session
Claude Code (la fenêtre Zed) reste ouverte ; mécanisme pas encore éprouvé dans Zed [Hypothèse].

### 4.6 Phase 7 — pistes (rien n'est proposé à ce stade)
- **Mêmes scénarios pour l'agent et pour vous** : le fil et sa variante `--json` (P3bis) le permettent dès la phase 4 ; reste à
  réécrire le prompt de l'agent de recette (`AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md`) pour qu'il s'en serve ; `wait_pr` et
  `wait_prod` (`mca/recette/outils_agent.sh`) en deviennent des cas particuliers.
- **Fiche de résultat et registre des campagnes remplis automatiquement** à partir du déroulé enregistré.
- **Tableau de bord permanent** : santé de la plateforme, dette de sécurité, PR en attente d'un humain, tempo ou panne oubliés.
- **Aide contextuelle** : les manuels lisibles dans la console, ouverts au bon paragraphe.
- **Export du déroulé** (HTML ou SVG) à joindre au registre de recette.

### 4.7 Ce qui ne change pas
Aucune règle de gestion, ni le contrôleur, ni les pipelines, ni le cluster ne sont modifiés par les phases 3 à 5. Deux scripts de recette
changent : `./acceptance_mca.sh status --json` reçoit quelques rubriques de plus, par ajout (lot L4.2), et les deux commandes de recette qui
effacent sans rien demander reçoivent leur confirmation (T61, lot L4.1). Les rubriques actuelles du relevé restent les mêmes ; sa sortie
texte gagne deux rubriques (pipelines, commentaires MCA) et passe de 10 à 30 PR.
Si la console révèle un défaut d'un script, il devient une fiche `Txx` séparée, jamais une correction « au passage ».

---

## 5. Arbitrages

### Décisions prises par l'utilisateur le 21/10/2026 (« ok pour tes recommandations »)
Registre : `ARCHITECTURE_ET_DECISIONS.md` §4.2 ; texte intégral des fiches et de leurs options : `legacy/ARBITRAGES_2026-10-21.md`.

- **Avec quoi la console est construite (D16)** : **Textual**, une bibliothèque Python. La console est écrite dans le même langage que
  le contrôleur et les tests du projet ; ses bibliothèques s'installent une fois, dans le dossier du projet. Écartés : Ink
  (TypeScript), Bubble Tea (Go), `curses`.
- **Les commandes qui détruisent des données (🔴) depuis la console (D17)** : **lançables, jamais sans une confirmation, et une seule**.
  Quand le script pose déjà sa question (taper le nom du cluster, confirmer après un aperçu), c'est elle, dans le vrai terminal. Depuis
  T61, les commandes de recette qui effacent (`project remove`, `remise-a-zero`) en posent aussi une (taper le nom du projet, ou `recette`) :
  la console ne pose alors aucune question et ne fait taper aucun nom (un tel mode n'existerait que pour une commande 🔴 sans confirmation propre :
  il n'y en a aucune). Règle visible : 🟠 = on répond o/n à la console, 🔴 = on répond au script.
  **Précision de l'utilisateur** : quand la remise à zéro est le prérequis d'un test (P9), elle fait partie du test ; l'écran d'accueil
  du test dit ce qu'elle va effacer, et lancer le test vaut confirmation. Symétriquement, la remise en état de fin fait partie du test :
  « Remettre en état maintenant ? » vaut confirmation de la remise à zéro de fin (`./reset_mca.sh acceptance`, qui retire le projet de démonstration, comme à l'étape 8 du plan de recette) (relecture Fable du plan de réalisation).
  Ce sont les deux seuls cas où la console transmet elle-même la confirmation au script (`CONFIRM_RECETTE=1`, après T61) ; jamais
  `--oui` ; et la console retire de l'environnement qu'elle transmet `CONFIRM_DESTROY`, `CONFIRM_RESET`, `CONFIRM_RECETTE`, `CONFIRM_RECREATE`,
  `RECREATE_CLUSTER` et tout `CONFIRM_*` hérité de votre terminal.
- **Les deux commandes de recette qui effacent sans rien demander (T61)** : **elles demandent une confirmation** (réalisé, lot L4.1) quand vous les tapez
  vous-même dans un terminal (taper le nom du projet, ou `recette`) ; lancées par un test, elles n'en redemandent pas (lot L4.1).

---

## 6. Revues croisées : ce qui est retenu
> Les numéros de lots et de phases cités dans ce paragraphe sont ceux de la version du plan d'alors (avant l'ajout de la phase 2,
> plan de réalisation) ; la référence à jour est `CLI_PLAN_REALISATION.md` §7.

### 6.1 Revue Argon
La revue [`legacy/CLI_PLAN_RECO_PHASE1_ARGON.md`](legacy/CLI_PLAN_RECO_PHASE1_ARGON.md) a été vérifiée point par point dans le code. Elle converge sur
**D16 = A (Textual)** et apporte des corrections utiles, intégrées ci-dessus.

| Point de la revue | Verdict | Vérification et ce qui en est fait |
|---|---|---|
| D16 : Textual | **Retenu** (même conclusion ; **retenu le 21/10/2026**) | Les notes sur 100 de la revue reposent sur des poids non expliqués ; la conclusion tient pour les raisons du §3.4 |
| D17 : option A+ | **Retenu, devient la recommandation** | Confirmé : `acceptance_mca.sh:404` et `:538` ne posent aucune question. Option A+ ajoutée à D17 ; **retenue le 21/10/2026** |
| R1 : tout observer par `etat --json` enrichi | **Retenu** (P5, lot 3.1) | Confirmé : le relevé n'a ni pipelines ni commentaires ; les accès Woodpecker existent (`acceptance_mca.sh:414`). **Nuance** : l'argument « secrets » est exagéré (un programme peut lire les identifiants comme le font les scripts ; la règle interdit à l'agent de les afficher) ; la vraie raison est d'avoir un seul endroit et un relevé utile aussi à l'agent. Le gain annoncé (« + 0,2 s ») n'est pas mesuré : à mesurer au lot 2.1. §4.7 corrigé : ce script change, par ajout seulement |
| R2 : reconnaître les objets, pas les numéros | **Retenu** (P6bis) | Confirmé par le plan de recette (numéros voisins inversés, tentatives de réparation) |
| R3 : deux façons de lancer | **Retenu et corrigé** (P2bis) | La revue compte 4 commandes avec saisie ; le code en montre **7** : il oublie le mot de passe du Mac (`/etc/hosts`) et le jeton Woodpecker du Day-0, de `--finalize` et de la reprise après redémarrage |
| R4 : déroulé conservé après la sortie | **Retenu** (P7bis) | Exact : un écran plein terminal disparaît à la sortie ; réimpression du déroulé ajoutée |
| R5 : fiche de référence de l'API Textual | **Retenu, ramené à sa juste portée** (lot 2.1) | Utile, mais elle réduit le risque sans « l'annuler » : la version épinglée et les tests de chaque écran restent les vrais garde-fous ; un test vérifie que la fiche correspond à la version installée |
| Lot 2.1 : cinq critères go / no-go | **Retenu** | Repris tels quels, avec la mesure du relevé enrichi |
| Lot 2.2 : champs du catalogue, même risque des deux côtés | **Retenu** | A révélé un désaccord de risque dans `ALL_COMMANDS.md` (T61, §7) |
| Python 3.15 : risque faible (paquets en Python pur) | **Retenu comme probable** | [Documenté] par la revue, non vérifié par installation : critère (a) du lot 2.1 |

### 6.2 Revue Fable
La revue [`legacy/CLI_PLAN_FABLE.md`](legacy/CLI_PLAN_FABLE.md) a été vérifiée dans le code (`acceptance_mca.sh:586` : 10 PR au plus ;
`reset_mca.sh:41` : le niveau `acceptance` lance `remise-a-zero` ; `.gitignore` sans environnement Python ; `[ -t 0 ]` dans les
quatre scripts graves ; quelques numéros de ligne décalés d'une à cinq lignes, sans effet sur le fond). Elle converge sur D16 = A et
D17 = A+, et apporte surtout ce qui manquait au plan : **comment le moteur de la phase 3 fonctionne**.

| Point de la revue | Verdict | Ce qui en est fait |
|---|---|---|
| Rendu « fil » en texte pur sur le même noyau | **Retenu, recommandation la plus utile** | P3bis ; lot 3.5, avant l'écran du suivi (lot 3.6, réduit à ½ j) |
| Moteur : conditions nommées en Python, étapes en ensemble, imprévus généraux, fonction pure | **Retenu** | P6ter ; lot 3.2 dédié. Exact : 5.3 et 5.4 n'ont pas d'ordre fixe dans le plan de recette |
| Catalogue sans prose, cohérence par paragraphe et par variante | **Retenu** | P4 et lot 2.2. Exact : l'index regroupe des variantes de risques différents |
| Aucun `kubectl` dans la console, cadence 5 s sans recouvrement, limite de 10 PR | **Retenu** | P5 ; lot 3.1 |
| Critère (e) non éliminatoire ; critères (f) à (j) | **Retenu** | Lot 2.1. Le Terminal de macOS sans liens cliquables : [Documenté], non vérifié ici |
| Python 3.15 refusé → Python 3.14 local, pas retour à D16 | **Retenu** | Lot 2.1. Juste : une version de Python ne justifie pas de changer de langage |
| Tests d'écran sur des textes et états, pas des captures | **Retenu** (corrige le plan) | Lots 2.4 et 3.6 |
| Invariant de D17 exécuté contre les vrais scripts | **Retenu** | Lots L4.1 et L4.5 (commandes du Quick Start) et phase 5, lot L5.3 (toutes les commandes) |
| D17 : 🔴 = taper un nom ; question mise dans les scripts (T61) | **Retenu** | D17 A+ précisé ; T61 réalisée (lot L4.1) : la question est dans les scripts, la console n'en ajoute pas |
| Fiche d'API Textual générée par script et testée | **Retenu** | Lot 2.1 |
| Phase 3 : 5½ à 6 j, ou 4½ à 5 j avec le fil d'abord | **Retenu** (≈ 5 j) | §4.4 ; en temps d'agent : §4.5 |
| Voie courte (suivi en fil avant l'écran des commandes) | **Proposée, non appliquée** | Votre ordre est conservé ; question 2 du §7 |
| Trois questions à vous poser | **Reprises** | §7 |

Point où je nuance Fable : son plan B Python 3.14 cite `uv`, absent de la machine ; l'installation étant libre, ce n'est qu'un outil
de plus à installer. Il est sans objet si le critère (a) passe.

---

## 7. Ce qu'il vous reste à décider
Réponses reçues le 21/10/2026 :
- **Framework** : Textual. **Commandes qui détruisent des données** : une seule confirmation, jamais zéro (§5).
- **Ordre** : phase 2 (plan de réalisation, relu par plusieurs modèles), phase 3 (structure et liste, **aucun lancement**), puis
  phase 4, prioritaire.
- **Terminal** : iTerm2 ou celui de Zed ; les deux sont essayés au lot L3.1.
- **Confirmation dans `project remove` et `remise-a-zero` (T61)** : **oui** quand l'utilisateur les tape lui-même ; lancées par un test,
  elles font partie de ce test et ne redemandent rien (P9) ; réalisée au lot L4.1.
- **Reprise automatique après la limite d'utilisation** : accord (§4.5).

Relectures de Fable et d'Argon intégrées (version 2 du plan de réalisation). État actuel : phases 3 et 4 livrées et validées ; phase 5 livrée, à valider par vous (dont l'essai réel d'une commande qui reprend le terminal) ; la phase 6 (autres scénarios) ne démarre que sur votre accord.
