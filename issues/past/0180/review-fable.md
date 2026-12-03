# CLI_PLAN_FABLE — Vision et recommandations de Fable pour la phase 1 de la console

> **Auteur** : Claude (Fable 5.1), lecture indépendante de [`CLI_PLAN.md`](CLI_PLAN.md) et de la revue
> [`CLI_PLAN_RECO_PHASE1_ARGON.md`](CLI_PLAN_RECO_PHASE1_ARGON.md), **vérifiée dans le code** le 21/10/2026.
> **Destinataires** : l'utilisateur (arbitrages D16 et D17) et le panel d'IA chargé de comparer et combiner plusieurs avis.
> **Périmètre** : la phase 1 seulement (étude du framework, plan des phases 2 et 3, arbitrages). **Aucun code, script ni
> configuration n'est modifié** (règle n° 1 d'[`AGENTS.md`](AGENTS.md)) ; ce document n'engage rien tant que vous n'avez pas tranché.
> **Marqueurs** : `[Vérifié]` = constaté dans le code ou sur la machine (fichier:ligne, commande) ; `[Documenté]` = tiré d'une
> documentation que je n'ai pas pu exécuter ; `[Hypothèse]` = mon estimation ; `[Non vérifié]` = à prouver au lot 2.1.
> **Pour une IA qui synthétise** : le §1 donne mes positions, le §8 les divergences avec le plan et avec Argon, le §9 les commandes qui
> permettent de nous départager sans nous croire sur parole.

---

## 1. Mes positions en une page

| Question | Position de Fable | Confiance | En deux mots |
|---|---|---|---|
| **D16 — framework** | **A — Textual (Python)**, comme le plan et Argon | haute | Mais le choix qui compte vraiment n'est pas le framework : c'est le **noyau sans dépendance** (P3) **plus un rendu « fil » en texte pur** (§3.2) qui rend la console utilisable, testable et démontrable même sans Textual |
| **D17 — commandes 🔴** | **A+** pour la console, **tout de suite** ; et une fiche séparée pour mettre la question **dans les deux scripts qui n'en posent pas** (§4.2), après quoi A+ se réduit à A | haute | La protection doit vivre dans le script, pas seulement dans la console : elle protège aussi celui qui tape la commande dans un terminal |
| Observation (phase 3) | **Une seule source : `etat --json` enrichi** (R1 d'Argon, P5 du plan) ; j'y ajoute une cadence et deux limites à relever (§5.2) | haute | Et j'irais jusqu'au bout : **aucun `kubectl` dans la console**, même pour le bandeau de santé |
| Scénarios en données | TOML pour les données, **prédicats nommés en Python** pour les conditions, étapes traitées comme un **ensemble** (pas une file) (§5.3) | haute | Dans le Quick Start, 5.3 et 5.4 n'ont pas d'ordre fixe ; un moteur « étape suivante » se bloquerait |
| Ordre de réalisation | Je respecte votre ordre (commandes puis recette). Je propose en option une **voie courte** qui livre le suivi du Quick Start en mode texte avant l'écran des commandes (§5.7) | moyenne | C'est le suivi (20 min à trois onglets) qui vous fait perdre le plus de temps, pas la liste des commandes |
| Liens cliquables | Le lien cliquable OSC 8 **n'est pas rendu par Terminal.app** `[Documenté]` ; la touche `[n]` → `open` est donc **le** mécanisme, le clic un bonus ; le critère (e) du lot 2.1 **ne doit pas être un no-go** (§3.3) | haute | Je ne sais pas quel terminal vous utilisez (§7) |
| Python 3.15 | Si Textual ne s'installe pas sous 3.15, **plan B = Python 3.14 géré dans l'environnement local du projet**, pas un retour à D16 (§3.3) | haute | Un problème de version de Python ne doit pas remettre en cause un choix d'architecture |
| Tests d'écran | Simuler touches et clics, **vérifier des textes et des états**, pas des captures SVG (quelques-unes au plus) (§5.6) | haute | Les captures cassent à chaque changement de version ou de largeur ; elles font « rougir » sans rien détecter |
| Durées | Phase 2 ≈ 3 j : d'accord. Phase 3 ≈ 4½ j : **optimiste**, je dirais 5½ à 6 j, ou 4½ j si le rendu « fil » vient avant l'écran (§5.7) | moyenne | Le moteur de scénarios et ses prédicats sont le vrai travail de la phase 3 |

---

## 2. Faits que j'ai vérifiés moi-même (base de vérité, 21/10/2026)

| Fait | Preuve | Conséquence |
|---|---|---|
| Python **3.15.0**, pip **26.2.1**, node **v26.12.0** ; `go`, `cargo`, `bun` **absents** ; `tomllib`, `pty`, `curses` importables | `python3 --version`, `pip3 --version`, `which go cargo bun`, `python3 -c "import tomllib, pty, curses"` `[Vérifié]` | Le noyau (TOML, pseudo-terminal) ne demande **rien** à installer ; seul Textual s'installe |
| Aucun environnement Python local (`.venv*`) ; `.gitignore` ignore `node_modules/` mais **pas** `.venv-console/` | `ls -d .venv*` → rien ; `.gitignore:44` `[Vérifié]` | À ajouter à `.gitignore` au lot 2.3 ; `test_repo_hygiene.sh:23` ne parcourt que `git ls-files`, donc un environnement ignoré ne déclenche pas le contrôle « > 5 Mo » |
| Les scripts graves refusent sans terminal : `teardown_mca.sh:59`, `restore.sh:96`, `remise_a_zero_mca.sh:34`, `mca-init-day0-kiac_mca.sh:2290` (`[ -t 0 ]`) ; saisies possibles aussi en `:783`, `:2059`, `:2309` (mot de passe du Mac, jeton) | `grep -n -- "-t 0"` `[Vérifié]` | P2bis du plan (sept commandes « avec saisie possible ») est exact |
| `./recette_mca.sh projet retirer` (`recette_mca.sh:404`) et `remise-a-zero` (`:538`) ne posent **aucune** question | lecture du code `[Vérifié]` | Le trou de l'option A de D17 est réel |
| `./remise_a_zero_mca.sh recette` fait **exactement** `exec recette_mca.sh remise-a-zero` (`remise_a_zero_mca.sh:41`) | lecture du code `[Vérifié]` | Classer l'une 🟠 et l'autre 🔴 (`ALL_COMMANDS.md`, index) est incohérent : même risque, je propose 🔴 pour les deux |
| `etat --json` (`recette_mca.sh:579-602`) lit : Forgejo (**PR limitées à 10**, `limit=10&sort=recentupdate`, `recette_mca.sh:586`, et issues), l'état du contrôleur, puis `kubectl` 4 à 5 fois (production, namespaces, jobs) ; la mise en forme `etat_format.py:19-54` ne reprend que des rubriques listées (**liste blanche**, aucun secret) | lecture du code `[Vérifié]` | Les ajouts du lot 3.1 doivent passer par la liste blanche ; la limite de 10 PR est à relever (§5.2) |
| Le Quick Start décrit ses étapes 5.1 à 5.10 avec une colonne « Comment le reconnaître » (PR par auteur + étiquette + titre, pipelines par évènement + branche + étape) ; il prévient que les numéros peuvent s'inverser | `USER_ACCEPTANCE_TEST_PLAN.md:230-260`, `:271-420` `[Vérifié]` | P6bis (objets reconnus, pas numérotés) est **indispensable**, pas un raffinement |
| L'index d'`ALL_COMMANDS.md` compte **31 lignes**, mais plusieurs lignes regroupent **plusieurs commandes** (`projet liste\|ajouter\|retirer`, `remise_a_zero recette\|plateforme\|tout`, `panne …`, `tempo on\|off\|etat`) avec des risques différents sur une même ligne (`🟢 / 🟠 / 🔴`) | `ALL_COMMANDS.md:18-52` `[Vérifié]` | Le test « 31 commandes des deux côtés » du lot 2.2 doit comparer **par ancre de paragraphe et par variante**, pas par comptage |
| `test_confirmations_destruction.sh` copie les scripts dans un dossier jetable, met de faux `kiac`/`kubectl`/`sudo` en tête du `PATH` et vérifie le refus avec `stdin < /dev/null` | `test_confirmations_destruction.sh:13-40` `[Vérifié]` | Le modèle exact pour tester l'invariant de D17 (§4.3) existe déjà |
| Le mode « console inline » de Textual et l'état du projet Textual après l'arrêt de l'activité commerciale de Textualize (2025) | `[Documenté]`, **non vérifié par installation** depuis cette machine (pas d'accès réseau utilisé) | Critère (h) ajouté au lot 2.1 (§5.5) : date de la dernière version, Python déclarés, tickets ouverts |

---

## 3. D16 — ma lecture

### 3.1 Pourquoi Textual, dit autrement
Le plan et Argon arrivent à Textual par des critères (plan : tableau §3.4 ; Argon : notes sur 100). J'y arrive par une question plus
simple, celle qui compte quand ce sont des agents qui écrivent et maintiennent le code : **où les erreurs de l'agent seront-elles
attrapées, et à quel prix ?**

- Avec **Textual**, une erreur d'affichage casse un test `unittest` qui tourne déjà dans `./check_all.sh` (`check_all.sh:35`), écrit par
  un agent qui connaît déjà les conventions du projet (`.test-tmp/`, pas de `python3 -I` pour les tests, faux outils en tête du `PATH`).
  Le noyau (catalogue, relevés, moteur de scénarios) est en Python standard et **réutilise `etat_format.py` tel quel**. L'erreur typique
  d'un LLM sur Textual (un nom d'API d'une ancienne version) se voit à la première exécution du test, pas en production.
- Avec **Ink** ou **Bubble Tea**, le typage attrape plus d'erreurs **avant** l'exécution, c'est vrai. Mais le prix est un deuxième
  outillage de test à inventer et à brancher dans `./check_all.sh`, et un noyau qui ne peut plus importer `etat_format.py` : il
  faut soit le réécrire, soit appeler `etat --json` et redéfinir ses structures. Pour un outil qui lance des scripts bash et lit du JSON
  produit par du Python, c'est payer un deuxième langage pour ne rien gagner sur le fond.
- **`curses`** : la seule raison de le choisir (rien à installer) ne compte plus (D16-D). Je l'écarte aussi.

Je confirme donc **A**. Point d'honnêteté : je suis moi-même exécuté dans une application Ink, et `<Static>` fait réellement ce que la
phase 3 demande. Si la phase 2 (deux panneaux, filtre, formulaire, manuel) n'existait pas, Ink serait un choix défendable. Elle existe,
et elle vient en premier.

### 3.2 Ce qui compte plus que le framework : le noyau et le rendu « fil »
C'est ma recommandation principale, et elle ne figure ni dans le plan ni chez Argon sous cette forme.

Le plan prévoit un noyau sans dépendance (P3) et une couche d'écran mince. Je propose d'ajouter **un deuxième rendu, en texte pur, sur
le même noyau : le mode « fil »** (`./console_mca.sh suivre quick_start --fil`, nom à confirmer). Il écrit sur la sortie standard,
ligne après ligne, exactement le déroulé maquetté au §4.3 du plan (heure, ✔/…/⚠, explication, liens numérotés), sans jamais effacer
quoi que ce soit, et il s'arrête au verdict. Il n'a besoin que de la bibliothèque standard (couleurs par codes ANSI ; Rich en option
s'il est présent).

Ce que cela apporte, concrètement :
1. **L'exigence « l'écran n'est jamais effacé » est satisfaite par construction**, sans mode inline, sans réimpression à la sortie (P7bis
   devient inutile en mode fil : le défilement natif du terminal garde tout).
2. **Un filet de sécurité pour D16** : si Textual déçoit (Python 3.15, maintenance, terminal), le suivi du Quick Start existe quand même.
3. **La phase 5 « mêmes scénarios pour l'agent et pour vous » arrive gratuitement** : l'agent de recette lit le fil (ou son équivalent
   `--json`) ; une seule description de chaque test, jouée de la même façon par l'agent puis par vous. Les fonctions `wait_pr` et
   `wait_prod` d'`mca/recette/outils_agent.sh:30-31` deviennent des cas particuliers du moteur.
4. **Les tests du moteur n'ont plus besoin d'écran** : on compare le fil produit en rejeu (P7) à un fil de référence, texte contre texte.
5. **Une démonstration hors ligne** (rejeu d'un enregistrement) et un déroulé à coller dans la fiche de résultat (§0.4 du plan de recette)
   sans export particulier.

Dans l'écran Textual de la phase 3, le suivi devient alors : **le fil, plus un bandeau « Maintenant »**. Rien d'autre.

### 3.3 Les risques réels de Textual et leurs parades
| Risque | Probabilité | Parade |
|---|---|---|
| **API qui a bougé** (0.x → 1.0 → 8.x) : un agent écrit un nom d'une ancienne version | élevée, mais bénigne | Version épinglée avec empreintes ; **fiche de référence de l'API extraite de la version installée** (R5 d'Argon, ramenée à sa juste portée par le plan : elle réduit le risque, elle ne l'annule pas) ; un test par écran ; une couche d'écran mince. Je recommande en plus que la fiche soit **générée par un script** (`inspect`) et **comparée** à la bibliothèque installée par un test : une fiche écrite à la main se périme |
| **Python 3.15** (sorti le 09/10/2026 `[Vérifié : `python3 -c "import sys; print(sys.version)"`]`) non déclaré par Textual | moyenne | Critère (a) du lot 2.1. **Si no-go : ne pas revenir à D16.** Plan B : un Python 3.14 **géré dans l'environnement local du projet** (par exemple avec `uv python install 3.14`, qui n'installe rien hors du projet si on lui fixe son dossier), ce qui respecte « installation libre ». Un problème de version de Python ne doit pas coûter un changement de langage |
| **Maintenance du projet Textual** après l'arrêt de Textualize (2025) `[Documenté]` | faible à moyenne | Critère (h) ajouté au lot 2.1 : date de la dernière version, rythme des correctifs, Python déclarés. Si le projet s'arrêtait un jour, la couche mince (P3) limite la réécriture à quelques écrans |
| **Terminal.app ne rend pas les liens OSC 8** `[Documenté]` (iTerm2, Ghostty, Kitty, WezTerm les rendent) | dépend de votre terminal (§7) | Le mécanisme principal est la touche `[n]` → `open <adresse>` ; l'adresse **en clair** est aussi affichée (Terminal.app l'ouvre par ⌘+double-clic). Le critère (e) « vous ouvrez un lien à la souris » devient **informatif**, pas éliminatoire |
| **Pseudo-terminal et `Ctrl+C`** : un `Ctrl+C` pendant un `--verify` de 2 min doit interrompre le script, pas la console | moyenne | Critère (f) ajouté au lot 2.1 (§5.5) |
| **`App.suspend()` et `sudo`** : le Day-0 demande le mot de passe du Mac (`:783`) ; `sudo` lit `/dev/tty`, pas `stdin` | faible | Critère (j) au lot 2.1 : un faux script qui appelle `sudo -v` sous `suspend()` reçoit bien l'invite |

### 3.4 Où je choisirais autrement
- **Un seul binaire à poser sur une autre machine** (ce n'est pas le cas : la console vit à côté des scripts) → Bubble Tea.
- **Pas de phase 2** (seulement le suivi qui s'empile) → Ink, ou même pas de framework du tout : le mode fil + Rich `Live` suffirait.

---

## 4. D17 — ma lecture

### 4.1 A+ pour la console, maintenant
Je rejoins le plan et Argon : **une seule confirmation par commande 🔴, toujours** ; celle du script quand il en pose une (quatre
commandes, dans le vrai terminal via `App.suspend()`), celle de la console pour les deux commandes de recette qui n'en posent pas.
Nuance de forme : pour ces deux-là, je ferais taper **un mot** (le nom du projet pour `projet retirer demo-break`, `recette` pour
`remise-a-zero`) plutôt que `o/n`, pour que la règle visible reste simple : **🟠 = on répond o/n, 🔴 = on tape un nom**, comme dans les
scripts (`remise_a_zero_mca.sh:35`). Option C (jamais) gênerait réellement la recette ; option B (double question) fabrique l'habitude
de valider sans lire.

### 4.2 Traiter la cause : la question dans les scripts eux-mêmes (fiche séparée, non bloquante)
Le trou n'est pas dans la console : il est dans `recette_mca.sh`. Quelqu'un qui tape `./recette_mca.sh projet retirer demo-break`
dans un terminal efface le projet sans question, console ou pas. Je recommande d'ouvrir une fiche `Txx` **indépendante de la console** :
- `projet_retirer` (`:404`) et `remise_a_zero` (`:538`) posent la question quand un terminal est présent (`[ -t 0 ]`) ; sans terminal,
  ils **refusent** sauf `CONFIRM_RECETTE=1` (même modèle que `CONFIRM_DESTROY`, `teardown_mca.sh:59`), ce que l'agent de recette et
  `remise_a_zero_mca.sh recette` utilisent explicitement.
- Effets à documenter : étape 8a du Quick Start (une question de plus), prompt de l'agent (`AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md` §7),
  `ALL_COMMANDS.md` (les deux portes d'entrée passent 🔴, ce qui règle le « point connexe »), `test_confirmations_destruction.sh` (deux cas).
- Une fois fait, la case `confirmation_interne` du catalogue passe à `oui` pour ces deux commandes et **A+ devient A** : la console
  n'a plus aucune logique de confirmation à maintenir.
Ce n'est pas un prérequis de la phase 2 : A+ fonctionne sans ; c'est une correction de fond qui simplifie ensuite la console.

### 4.3 L'invariant à tester, pas seulement à déclarer
Un booléen `confirmation_interne` au catalogue dérive dès qu'un script change. Le test du lot 2.5 doit donc **exécuter le vrai script**
(copié dans un dossier jetable, faux outils en tête du `PATH`, `stdin < /dev/null`, exactement comme `test_confirmations_destruction.sh:13-28`)
pour **chaque** commande déclarée `confirmation_interne = oui`, et exiger un refus sans aucun appel aux faux outils. Pour chaque commande
déclarée `non`, le test vérifie que la console pose sa question. Et, comme le plan le prévoit, un test lit toutes les lignes de commande
et environnements que la console construit : **jamais** `--oui`, `CONFIRM_DESTROY`, `CONFIRM_RESET` (ni `CONFIRM_RECETTE` si §4.2 est fait).

---

## 5. Le plan des phases 2 et 3 : ce que je garderais, ce que je changerais

### 5.1 Catalogue (lot 2.2) : des champs machine, pas une deuxième page de manuel
Le plan fait décrire chaque commande dans `commandes.toml` par une dizaine de champs dont plusieurs en prose (rôle, durée, effet, ce
qu'elle touche, prérequis). C'est **une deuxième copie d'`ALL_COMMANDS.md`**, et deux copies divergent toujours, test ou pas. Je garde
au catalogue **ce que la page de manuel ne sait pas dire à une machine** :
`id`, `commande` (gabarit avec ses paramètres), `famille`, `risque`, `confirmation_interne`, `saisie_possible`, `parametres` (nom,
type : `projet` | `texte` | `fichier` | `choix`, obligatoire ou non), `ancre` (le paragraphe d'`ALL_COMMANDS.md`), `duree_indicative`
(un nombre, pour l'alerte ⚠). Le **panneau du haut** affiche la colonne « Rôle » de la ligne d'index et le paragraphe du manuel
(composant Markdown de Textual) : **une seule source pour la prose**. Le test de cohérence : chaque ligne d'index ↔ au moins une
entrée du catalogue de même ancre et de même risque ; chaque ancre existe ; chaque variante d'une ligne groupée (`liste|ajouter|retirer`)
a sa propre entrée avec **son** risque. Le comptage « 31 » n'est pas un critère (§2).

### 5.2 Observation (lot 3.1) : une seule source, une cadence, deux limites à relever
- **D'accord avec R1/P5** : tout vient de `./recette_mca.sh etat NOM --json`, enrichi par ajout (identifiant Woodpecker, pipelines
  avec étape en échec, commentaires « MCA : … »). J'irais plus loin : **aucun `kubectl` dans la console**, même pour le bandeau de
  santé ; `tempo` et `pannes` sont déjà dans le relevé, il suffit d'y ajouter « nœuds prêts » si on y tient. La console ne lit ni
  identifiant ni jeton, n'a aucun client HTTP : elle lance un script et lit du JSON.
- **Cadence** : un relevé toutes les **5 s**, **jamais deux en même temps** (si le précédent n'est pas fini, on saute le tour, on l'affiche
  dans le bandeau). Le plan dit 3 à 5 s ; à 3 s avec un relevé enrichi de 2 s, on serait en permanence en recouvrement.
- **Deux limites vues dans le code** : les PR sont lues **10 au plus** (`recette_mca.sh:586`) : suffisant pour le Quick Start (3 PR),
  juste pour une campagne (passer à 30 avec `state=all`) ; et le relevé exige un cluster (`need_cluster`, `:583`) : le mode rejeu (P7) doit
  donc lire des fichiers, jamais appeler le script.
- **Mesure** : la durée du relevé enrichi se mesure au lot 2.1 (le « + 0,2 s » d'Argon n'est pas mesuré) ; objectif < 3 s, sinon lecture
  des pipelines limitée aux 20 derniers.

### 5.3 Moteur de scénarios (lots 3.1 à 3.3) : la vraie difficulté de la phase 3
Ni le plan ni Argon ne disent **comment une condition s'écrit**. C'est le point qui décide du coût de la phase 3 et de la phase 4.
- **Pas de mini-langage d'expressions dans le TOML** (à analyser, à sécuriser, à tester). Le TOML référence des **prédicats nommés**,
  écrits et testés en Python dans le noyau, avec des paramètres : `pr_ouverte(auteur="renovate-bot", etiquette="security")`,
  `pipeline_echoue(pr=pr_securite, etape="regression")`, `production_prete(projet)`, `issue_dette(failles=0)`. Un test vérifie que chaque
  prédicat cité existe et que ses paramètres sont ceux attendus. La phase 4 ajoute des prédicats (pannes, exceptions), pas un langage.
- **Les objets sont des sélecteurs** (P6bis) résolus à chaque relevé : `pr_securite = {auteur="renovate-bot", etiquettes_contient="security"}`.
  L'écran et les liens affichent le numéro réellement observé.
- **Les étapes forment un ensemble, pas une file.** Dans le Quick Start, 5.3 (PR de maintenance bloquée) et 5.4 (tests cassés) arrivent
  dans un ordre variable ; 5.9 (lockfile) chevauche 5.8. Chaque étape déclare `apres = ["5.2"]` (ses prérequis) et le moteur évalue à chaque
  relevé **toutes** les étapes dont les prérequis sont ✔. Un moteur « étape suivante uniquement » resterait bloqué sur un ordre que le
  cluster ne respecte pas.
- **Les imprévus sont des règles générales**, hors scénario : étiquette `mca-escalated`, projet arrêté, panne active, tentative de
  réparation ≥ 2, pipeline `killed`. Elles s'affichent ⚠ avec l'explication du tableau « Si ça ne se passe pas comme prévu »
  (`USER_ACCEPTANCE_TEST_PLAN.md:528-541`), quel que soit le scénario.
- **Le moteur est une fonction pure** : `avancer(scenario, etat_du_scenario, relevé_précédent, relevé_courant, heure) → (nouvel état,
  évènements)`. Aucun accès réseau, aucune horloge interne : le rejeu (P7) consiste à rejouer une liste de relevés horodatés. C'est ce qui
  rend les tests rapides (« petits tests d'abord », `AGENTS.md` §3).
- **Deux rendus sur les mêmes évènements** : le fil (§3.2) et l'écran Textual.

### 5.4 Ce que je garde tel quel du plan
P1 (la console lance, elle ne refait rien), P2 et P2bis (deux façons de lancer, sept commandes avec saisie possible : exact), P4 (une
seule source pour les commandes, avec la correction du §5.1), P6bis, P7, P8 ; les maquettes des §4.2 et §4.3 ; le lanceur
`./console_mca.sh` avec `--installer`, `--verifier` (règle P3 du projet : préflight go/no-go) et `--help` ; les lots 2.6 et 2.7
(documentation dans le même commit, essai réel par l'agent puis par vous).

### 5.5 Lot 2.1 : critères que j'ajoute
Aux cinq critères (a)–(e) du plan : **(f)** `Ctrl+C` pendant une commande en pseudo-terminal interrompt le script et laisse la console
intacte ; **(g)** redimensionner la fenêtre pendant une commande ne casse ni l'affichage ni le script ; **(h)** état du projet Textual :
date de la dernière version, Python déclarés, correctifs récents (verdict écrit au journal) ; **(i)** identification du terminal
(`TERM_PROGRAM`) et test de l'ouverture par `[n]` **avant** le clic ; **(j)** un faux script qui lance `sudo -v` sous `App.suspend()`
reçoit l'invite. Et je **retire le caractère éliminatoire** de (e) (§3.3). Durée inchangée (½ j) : ce sont des essais de quelques minutes.

### 5.6 Tests : ce qui tient dans le temps
- Les tests d'écran simulent touches et clics (`App.run_test()`) et **vérifient des textes et des états** (« la ligne sélectionnée est
  `--verify` », « le panneau contient 🟢 », « la commande construite est … »). **Pas de captures SVG de référence**, ou deux au plus :
  elles changent à chaque version de Textual et à chaque largeur de terminal, et un test qui rougit pour rien finit ignoré.
- Les tests d'écran tournent dans `./check_all.sh` **quand l'environnement local existe** ; sinon la ligne de résumé dit
  `SAUTÉS : N tests d'écran (environnement absent)` et le total n'est **jamais** vert par omission. `./console_mca.sh --verifier`
  signale aussi cet état.
- L'essentiel de la couverture est dans le noyau : catalogue (cohérence), moteur (rejeu), prédicats (relevés enregistrés), invariant de
  D17 (§4.3). Ces tests tournent toujours, sans Textual.

### 5.7 Ordre et durées
- **Phase 2 ≈ 3 j** : d'accord.
- **Phase 3** : le plan dit 4½ j. Avec un moteur à prédicats, des sélecteurs, un ensemble d'étapes et des fixtures de rejeu, je dirais
  **5½ à 6 j** `[Hypothèse]`. Si le rendu fil (§3.2) est fait **avant** l'écran Textual du suivi, l'écran ne coûte plus que ½ j (le fil
  plus un bandeau) et l'on retombe vers 4½ à 5 j, avec un produit utilisable dès le milieu de la phase.
- **Voie courte (option, à votre choix seulement)** : 2.1 → 2.2 → 3.1 → 3.2 → mode fil (≈ 3 j) livre le suivi du Quick Start en texte
  avant l'écran des commandes. C'est le gain de temps le plus grand pour vous (les trois onglets rechargés pendant 20 min) ; l'écran des
  commandes est un confort. Vous avez écrit « dans cet ordre » : je ne change pas l'ordre, je signale le choix.

### 5.8 Petites choses à régler au passage (sans décision à prendre)
Renommer `CLI_PLAN.md` en `CLI_PLAN.md` (l'espace et les deux-points cassent les liens et certains outils) ; `.venv-console/` dans
`.gitignore` ; enregistrements dans `/tmp/mca-console/` seulement, et les relevés versionnés pour le rejeu (lot 3.4) passent par la
liste blanche d'`etat_format.py` (aucun secret possible, à confirmer par `test_repo_hygiene.sh`) ; nom `./console_mca.sh` conforme aux
scripts de la racine ; nouveau script ⇒ `SCRIPTS=(…)` de `check_all.sh`, nouveau module de tests ⇒ ligne `unittest` (`AGENTS.md` §3).

---

## 6. Risques classés

| # | Risque | Probabilité | Impact | Parade | Qui le voit |
|---|---|---|---|---|---|
| 1 | Le moteur de scénarios est sous-estimé et la phase 3 déborde | moyenne | +1 à 2 j | Prédicats nommés, étapes en ensemble, rejeu pur (§5.3) ; fil avant écran | Journal des lots |
| 2 | Textual ne s'installe pas sous Python 3.15 | moyenne | ½ j | Plan B : Python 3.14 géré localement (§3.3) | Lot 2.1 (a) |
| 3 | Un agent écrit une API Textual périmée | élevée | minutes | Fiche générée + test de correspondance ; test par écran | `./check_all.sh` |
| 4 | Une commande 🔴 part sans question | faible après A+ | perte d'un projet de test (3 à 6 min) | §4.2 (question dans le script) + invariant exécuté (§4.3) | `test_confirmations_destruction.sh` |
| 5 | Le relevé enrichi dépasse la cadence | moyenne | suivi en retard | Cadence 5 s, pas de recouvrement, pipelines limités (§5.2) | Bandeau « relevé en cours » |
| 6 | Le lien cliquable ne marche pas dans votre terminal | dépend | aucun si `[n]` existe | `[n]` → `open`, adresse en clair (§3.3) | Lot 2.1 (i) |
| 7 | Le catalogue et `ALL_COMMANDS.md` divergent | élevée sans test | confusion | Prose non dupliquée (§5.1), test par ancre et risque | `./check_all.sh` |
| 8 | Les captures SVG rougissent à chaque mise à jour | élevée si on en fait | tests ignorés | Vérifier des états, pas des images (§5.6) | Revue de code |

---

## 7. Ce que je vous demanderais (trois questions, pas plus)
1. **Quel terminal utilisez-vous** (Terminal.app, iTerm2, Ghostty, autre) ? Cela décide si le clic sur un lien est possible ou si seule la
   touche `[n]` compte. (Depuis ma session, `TERM_PROGRAM` est vide : je ne peux pas le savoir.)
2. **Ordre strict (commandes puis recette) ou voie courte** (§5.7) ? Les deux sont viables ; la voie courte livre plus tôt ce qui vous
   fait gagner le plus de temps.
3. **Acceptez-vous qu'une fiche `Txx` soit ouverte pour mettre la question dans `projet retirer` et `remise-a-zero`** (§4.2) ?
   Elle est indépendante de la console et règle aussi le désaccord de risque 🟠/🔴 d'`ALL_COMMANDS.md`.

---

## 8. Où je diverge (du plan et d'Argon) — pour la synthèse inter-IA

| Sujet | Plan (`CLI_PLAN.md`) | Argon | Fable | Pourquoi |
|---|---|---|---|---|
| Méthode de choix D16 | critères C1–C10, tableau LLM | notes sur 100, poids implicites | question unique : « où l'erreur de l'agent est-elle attrapée ? » ; même conclusion | Les notes donnent une impression de précision que les poids ne justifient pas ; la conclusion tient sans elles |
| Rendu en texte pur (mode fil) | non prévu (P7bis réimprime à la sortie) | non prévu | **rendu de première classe**, avant l'écran de suivi | Filet pour D16, phase 5 gratuite, tests sans écran, exigence « jamais effacé » par construction |
| Critère (e) du lot 2.1 (clic sur un lien) | go/no-go | go/no-go | **informatif** ; `[n]` est le mécanisme | Terminal.app ne rend pas OSC 8 `[Documenté]` |
| No-go sur Python 3.15 | « retour à D16 » | non traité | **Python 3.14 géré localement**, pas de retour à D16 | Un problème de version ne doit pas coûter un changement de langage |
| Contenu du catalogue | ≈ 10 champs dont prose | ≈ 12 champs dont prose | **champs machine seulement**, prose lue dans `ALL_COMMANDS.md` | Deux copies divergent toujours |
| Test « 31 commandes des deux côtés » | comptage | comptage | **par ancre et par variante** | Les lignes d'index regroupent plusieurs commandes à risques différents (§2) |
| Bandeau de santé | « sauf le petit bandeau » en `kubectl` | idem | **aucun `kubectl` dans la console** | Un seul chemin de lecture, aucun outil réseau dans la console |
| Conditions des scénarios | « condition qui prouve » (forme non définie) | sélecteurs sémantiques (objets) | sélecteurs **et prédicats nommés en Python**, étapes en ensemble, moteur pur | C'est ce qui décide du coût de la phase 3 et de la phase 4 |
| Cadence des relevés | 3 à 5 s | « + 0,2 s » (non mesuré) | 5 s, jamais deux relevés en même temps, limite de 10 PR à relever | Relevé enrichi ≈ 2 s probable ; recouvrement sinon |
| D17 | A+ | A+ | A+ **et** cause traitée dans les scripts (fiche séparée) ; invariant **exécuté** contre les vrais scripts ; 🔴 = taper un nom | La protection doit exister aussi hors console ; un booléen au catalogue dérive |
| Tests d'écran | simulation + captures de référence | simulation + arbre/texte | simulation + **états et textes, captures au minimum** | Les captures cassent sans rien détecter |
| Fiche d'API Textual (R5) | retenue, « réduit sans annuler » | « taux d'erreur tombe à zéro » | retenue, **générée par script et testée** contre la version installée | Une fiche écrite à la main se périme ; « zéro » est une surpromesse |
| Durée de la phase 3 | 4½ j | découpage « très bon » | 5½ à 6 j, ou 4½ à 5 j avec le fil d'abord | Moteur, prédicats et fixtures sont le vrai travail |
| Argument « secrets » de R1 | nuancé (§6 du plan) | central | **d'accord avec la nuance du plan** ; la vraie raison est l'unicité du chemin de lecture | Un programme peut lire les identifiants comme les scripts ; c'est l'affichage qui est interdit |

Convergences complètes : D16 = A, D17 = A+, P2bis (sept commandes avec saisie), P6bis, enrichissement additif de `etat --json`,
lots 2.6 et 2.7, lanceur avec `--installer` / `--verifier`.

---

## 9. Pour une IA qui synthétise : comment nous départager sans nous croire
Chaque affirmation ci-dessous se vérifie en moins d'une minute, sans rien modifier (`AGENTS.md` §1 : lire et mesurer sont permis) :
```bash
python3 -c "import sys; print(sys.version)"                                  # 3.15.0 ; date de compilation
grep -n -- "-t 0" teardown_mca.sh restore.sh remise_a_zero_mca.sh mca-init-day0-kiac_mca.sh   # qui exige un terminal
sed -n 404,406p recette_mca.sh; sed -n 538,540p recette_mca.sh         # aucune question dans projet_retirer / remise_a_zero
sed -n 40,42p remise_a_zero_mca.sh                                        # niveau recette = exec recette_mca.sh remise-a-zero
sed -n 586p recette_mca.sh                                                # limit=10 sur les PR
sed -n 18,52p ALL_COMMANDS.md | grep -c '^| `'                               # 31 lignes d'index, plusieurs regroupent des variantes
sed -n 19,54p mca/recette/etat_format.py                                  # liste blanche des rubriques
grep -n "venv" .gitignore || echo "aucune ligne venv"                        # .venv-console/ à ajouter
grep -n "Comment le reconnaître" USER_ACCEPTANCE_TEST_PLAN.md                # objets reconnus, pas numérotés
time ./recette_mca.sh etat demo-app --json > /dev/null                    # durée du relevé actuel (cluster requis, lecture seule)
```
Ce qui reste **à prouver au lot 2.1** et que personne n'a pu vérifier depuis cette machine : l'installation de Textual sous Python 3.15,
l'état de maintenance de Textual, le comportement d'`App.suspend()` avec `sudo`, le rendu des liens dans **votre** terminal, la durée du
relevé enrichi.

---

**Rien n'est implémenté et ce document ne décide rien.** La prochaine étape vous appartient : D16 et D17 (recommandations A et A+,
comme le plan), et les trois réponses du §7. Si vous retenez le mode fil (§3.2) et le moteur à prédicats (§5.3), ils entrent dans
`CLI_PLAN.md` §4 avant tout lot, sur votre accord.
