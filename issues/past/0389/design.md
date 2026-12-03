# Questions d'arbitrage de la Phase 0 du chantier « tube migration »

Ce document pose à l'utilisateur les questions dont la réponse change l'architecture, les bibliothèques, le sort des scripts
shell, les tests ou leurs outils de mesure dans la migration de MCA vers Go (MCA-389) ; les faits et les liens vérifiés sont dans
`research.md`.

État au 2026-11-25 : les questions 1 à 16 et 18 sont tranchées (« Décision retenue » ou recommandation retenue de chaque question) ;
la proposition 17 est acceptée (MCA-403) ; la question 19 est remplacée par les questions 22 et 23. La question 24 est tranchée :
la partie « Tests » de la console sort du ticket (règle absolue, `tests-perimeter.md`), ce qui clôt les questions 21 à 23. Les
questions 25, 26, 20 (20.1), 27 (27.1) et 28 (28.1) sont tranchées. Aucune question n'attend l'utilisateur.

Chaque question suit la procédure `user-arbitration` : présentation fonctionnelle en quatre volets, puis situation actuelle,
question, options, effet sans décision, recommandation, tâches bloquées. Une recommandation n'est jamais une décision. Les
bibliothèques citées sont toutes open source et vérifiées le 2026-11-22 (lien, licence, dernière version : `research.md` §7 pour
Go, §9 pour les outils de mesure en Python).

## Ce qui est retenu sans question

Ces points se déduisent du mandat et des règles du projet ; l'utilisateur peut les corriger en répondant.

- **Tests existants** : un test Python qui appelle directement une fonction Python ne peut pas juger une version Go. Chaque test
  existant sera donc soit couvert par un test de contrat (boîte noire, jouable contre les deux versions), soit transposé en test Go
  par l'agent de traduction, avec une table de correspondance. Le banc propre à MCA a lui aussi une cible Go. Les premiers tests de référence Python et les cas attendus servent à vérifier la transition.
- **Niveau de parité** : identique à l'octet près pour ce qu'une machine relit ou ce qui est écrit dans un dépôt git (corps JSON,
  fichiers de déploiement, codes de retour, lignes lues par un script) ; pour les textes destinés aux humains, identique aussi, sauf
  là où le texte actuel n'est qu'un détail interne de Python (trace d'exception) : chaque exception aura sa décision écrite dans
  `semantics.md`.
- **Défauts constatés** : le comportement observé fait foi, défauts compris. La version Go reproduit un défaut constaté (par
  exemple le choix des fusions oubliées après un redémarrage, `research.md` §8) ; chaque défaut est écrit dans `risks.md` et sa
  correction est proposée à part, après la bascule du composant : rien n'est corrigé en cours de traduction (`AGENTS.md` §6,
  point 2). Un défaut de sécurité est signalé à l'utilisateur dès qu'il est constaté.
- **Version Python/Bash strictement intacte — ajout seul de Go (règle impérative de l'utilisateur, 2026-11-22)** : la version
  Python et Bash actuelle **ne bouge absolument pas**. Personne n'y touche, aucun fichier existant (`bin/*.sh`, `code/*.py`,
  `code/mca/`, images ou tests existants) n'est modifié, déplacé ni archivé dans `legacy/`. MCA-389 **ajoute uniquement** la
  version Go en parallèle (module Go sous `code/`, binaires, points d'entrée et images Go dédiés, banc de comparaison boîte noire).
  La version Go doit néanmoins relire l'état, les fichiers et les dépôts produits par Python et inversement (compatibilité
  bidirectionnelle vérifiée par le banc). Tout retrait ou remplacement ultérieur de la version Python/Bash est **hors périmètre**
  d'MCA-389 et ne fait l'objet d'aucune question ni d'aucun autre ticket. À la fin du ticket, les deux versions sont
  interchangeables sur une même plateforme, processus entier par processus entier et sans aucun geste (décision 18).
- **Noms** : tout nom visible de l'extérieur (adresses, clés JSON, variables d'environnement, sous-commandes, messages) reste
  celui d'aujourd'hui ; dans le code Go, fonctions et types reprennent les noms du Python à la forme de Go, pour qu'on retrouve
  chaque fonction d'une version à l'autre ; aucun renommage pendant la migration.
- **Outils propres à Python** (`relever_tests.py`, `carte_des_tests.py`) : c'est le service rendu qui est le contrat
  (`bin/check_all.sh --cible` ne joue que les tests liés à une modification), pas la technique ; elle sera refondée sur les outils de
  Go. Le générateur de la documentation de l'API d'écran Textual (`generer_api_textual.py`, `api-textual.md`, C-080) et les
  contrôles du code Python et Bash (`code/tests/`) ne servent que ce code : ils disparaissent avec lui, sans équivalent Go
  (question 19).
- **Autres bibliothèques** (TOML, client HTTP, ligne de commande, expressions régulières, SQLite, diff, verrou de fichier) : elles ne
  changent pas l'architecture ; candidats et recommandations seront dans `semantics.md` et listés au rapport final pour validation.
- **Dépendances hors ligne** : quelle que soit la réponse à la question 2, `go.mod` et `go.sum` sont versionnés et les dépendances
  sont préparées par une commande du projet dans `.local/`, comme les images et la console (MCA-373).

---

## Question 1 — Jusqu'où retire-t-on Python de la plateforme ?

### Décision sur Linux

L’utilisateur a retenu l’option C. Linux est une cible pour l’installation et l’exploitation de toute la plateforme, démonstration comprise.

Aujourd’hui, la cible Linux du cadrage concerne les programmes dans les conteneurs du cluster. Pour installer et démarrer ce cluster, le parcours documenté suppose un Mac Apple Silicon, le moteur de conteneurs d’Apple et kiac (`README.md`, section installation, et `bin/setup_mca.sh`). Compiler les programmes en Go pour Linux ne suffit donc pas à fournir une installation autonome.

- **A. Poste d’administration Linux.** L’administrateur utilise la console et les commandes depuis Linux pour piloter une plateforme hébergée ailleurs. Le travail porte sur les outils du poste et leurs accès à la plateforme.
- **B. Installation sur un cluster Kubernetes déjà prêt.** L’administrateur installe et exploite MCA depuis Linux sans Mac. La préparation du cluster reste à sa charge. Il faut distinguer dans l’installation actuelle la préparation des machines et le déploiement de MCA.
- **C. Machine Linux autonome.** L’administrateur part d’une machine Linux, y installe toute la plateforme, puis la démarre, l’arrête et la met à jour sans Mac. Le cadrage doit aussi étudier comment fournir le cluster sous Linux.

Le cadrage devra identifier les dépendances propres au Mac et décrire le parcours de vérification sur un hôte Linux. Les distributions et architectures de cet hôte restent à préciser. L’utilisateur retient 1.2 pour Linux et macOS. L’administrateur peut installer et exploiter MCA sans installer Python. Le banc cible passe en Go. Python reste temporairement pour la comparaison et, selon 8.2, dans le moteur tiers OpenHands.

### Présentation fonctionnelle

1. **De quoi parle-t-on ?** Pour faire tourner MCA aujourd'hui, il faut Python à quatre endroits : sur le Mac (les commandes de
   `bin/` et la console), dans l'image du contrôleur, dans les images des workers d'IA, et dans deux images qui ne sont pas les
   nôtres (celle de Renovate, et une image Python qui règle la porte de qualité de SonarQube). La question : une fois la migration
   finie, où reste-t-il du Python ?
2. **Quels problèmes, dans quels cas ?**
   - **Problème A — du Python hors de la liste des 46 fichiers.** Ce qui est clair : les 46 fichiers du périmètre. Ce qu'on
     découvre : les commandes contiennent en plus 28 morceaux de Python écrits à l'intérieur des scripts (environ 865 lignes, dont
     680 dans le seul script de la plateforme d'essai MCA GitOps), et une trentaine d'endroits où un script entre dans le pod du
     contrôleur pour y lancer du Python : c'est ainsi que `--verify`, `status`, la Pause, la reprise ou l'oubli d'un projet lisent
     et commandent le contrôleur. La restauration de Forgejo emprunte aussi l'image du contrôleur pour y lancer un fichier Python.
     Cela ne se voit pas tant que l'image du contrôleur contient Python ; le jour où elle n'en contient plus, ces commandes
     s'arrêtent.
   - **Problème B — du Python livré comme un simple fichier.** La base de failles de Renovate est tenue par un script Python que le
     dépôt d'infra livre et que le Python de l'image de Renovate exécute. Un programme Go ne se livre pas ainsi.
   - **Problème C — le second Mac.** La préparation d'un autre Mac lui envoie un programme Python par SSH : elle suppose Python sur
     ce Mac.
3. **Que veut-on résoudre ?** Dire l'état final : ce qu'il faut installer sur un Mac et ce que contiennent les images, sans qu'une
   commande casse en route.
4. **Réponses proposées.**
   - **1.1 Les 46 fichiers seulement** : les morceaux de Python des scripts et les appels dans les pods restent.
   - **1.2 Plus de Python pour faire tourner la plateforme** : tout ce qui s'exécute en service passe en Go ; Python ne reste que
     pour jouer les tests de contrat (et dans les workers d'IA si la question 8 le décide).
   - **1.3 Plus de Python du tout** : comme 1.2, puis les tests de contrat sont eux aussi réécrits en Go à la fin.

### Situation actuelle

Relevé dans `research.md` §3. Le périmètre du mandat compte 46 fichiers et environ 28 200 lignes ; le Python hors de cette liste
représente environ 865 lignes dans les scripts, une trentaine d'appels dans le pod du contrôleur, deux scripts dans des manifestes,
un programme envoyé par SSH.

Un second langage interprété sert aussi : Ruby, celui que livre macOS (2.6.10, constaté sur macOS 26.7.3). L'installation le
vérifie parmi ses prérequis ; elle et le kit de recette s'en servent pour lire le contrat et les valeurs publiées (`yaml2json`,
une trentaine d'appels), pour extraire la porte de qualité publiée (11 lignes) et pour régler le budget de l'agent d'interface
pendant la recette (39 lignes). La logique Ruby propre à MCA entre dans le portage Go.

### Question, et pourquoi c'est à l'utilisateur

Le périmètre annoncé est « tout le code Python », compté sur 46 fichiers. Décider si le Python caché dans les scripts et les pods
en fait partie change le coût, les fichiers de `bin/` à toucher et la liste des prérequis d'un Mac : c'est une décision de
périmètre.

### Options

**1.1 Les 46 fichiers seulement**
- *Ce qui se passe* : les 46 fichiers deviennent du Go. L'image du contrôleur garde Python à côté du programme Go, et le Mac garde
  Python, pour que les scripts continuent de marcher sans y toucher.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : Python reste un prérequis du Mac, Go s'y ajoute ; l'image du contrôleur ne maigrit pas.
- *Pour les applications dans la chaîne* : rien ne change.
- *Coût et réversibilité* : le moins cher ; on peut passer à 1.2 plus tard. Mais le but (une base facile à faire évoluer) n'est
  atteint qu'à moitié : deux langages restent en service.

**1.2 Plus de Python pour faire tourner la plateforme (retenue)**
- *Ce qui se passe* : en plus des 46 fichiers, les morceaux de Python des scripts deviennent des sous-commandes d'un outil Go du
  projet, les appels dans le pod deviennent une sous-commande du programme du contrôleur, la base de failles de Renovate et le
  réglage de la porte SonarQube sont livrés par une image du projet, et le second Mac reçoit l'outil Go avec son clone. Les
  commandes gardent leur nom, leurs options, leurs sorties et leurs codes de retour.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : à terme, l’installation et l’exploitation sont autonomes sur Linux et macOS. Les comparaisons du chantier utilisent encore le Python d’origine.
- *Pour les applications dans la chaîne* : rien ne change ; le risque est celui de chaque bascule, bordé par les tests de contrat.
- *Coût et réversibilité* : environ 900 lignes de plus à traduire et une trentaine d'appels à remplacer ; chaque bascule se défait
  en revenant au commit précédent.

**1.3 Plus de Python du tout**
- *Ce qui se passe* : comme 1.2, puis le banc des tests de contrat est réécrit en Go ; les workers d'IA doivent aussi quitter
  Python (question 8).
- *Pour les développeurs* : rien ne change, sauf si la question 8 remplace l'IA de réparation.
- *Pour l'administrateur* : plus aucun Python, y compris pour les contrôles.
- *Pour les applications dans la chaîne* : voir la question 8.
- *Coût et réversibilité* : le plus cher ; la réécriture du banc en Go n'apporte rien à la plateforme elle-même et peut se décider
  après la migration.

### Si l'utilisateur ne décide pas

La Phase 1 ne commence pas : l'inventaire des contrats ne sait pas s'il doit couvrir les morceaux de Python des scripts et les
appels dans les pods. Rien ne change sur la plateforme.

### Recommandation

**1.2 retenue pour l’installation.** Le banc de tests MCA rejoint aussi la cible Go. Le moteur OpenHands conserve ses dépendances tierces (8.2).

### Tâches bloquées, tâches qui peuvent avancer

Bloquées : `contracts.md` (périmètre de l'inventaire), `migration-plan.md` (lots sur `bin/`). Peuvent avancer : rien d'autre,
puisque la Phase 1 attend toutes les réponses.

*Détails techniques pour l'agent* : `research.md` §3 ; `controller_exec_py` (`bin/mca-init-day0-kiac_mca.sh:4486`) ;
`bin/restore.sh:137-164` ; `code/gitops/infra-gitops/mca/governance/templates/renovate.yaml:54` ;
`code/gitops/infra-gitops/sonarqube/resources/quality-gate.yaml` ; `code/mca/acceptance/gitops_lan_bootstrap.py:901` ;
`code/mca_controller.py:1270-1289` (`NETPOL_GATE`). Exemple de remplacement d'un appel dans le pod :
`kubectl exec … -- mca-controller call GET /api/state`. Ruby : `bin/mca-init-day0-kiac_mca.sh:680` (`yaml2json`), `:741`
(prérequis vérifié), `:3389-3401` (`governance_gate_yaml`) ; `code/mca/acceptance/ui_timeout.rb` ; appels de `yaml2json` dans
`bin/acceptance_mca.sh`, `code/mca/acceptance/ui_governance.sh`, `code/mca/tools/bench_check.sh` ; neuf modules de test
lancent aussi Ruby ; lecture YAML de Ruby : `research.md` §6.

---

## Question 2 — Où range-t-on le code Go, et où fabrique-t-on les programmes ?

**Portée des options pour Linux et macOS.** En 2.1 et 2.3, Go est un prérequis sur la machine qui compile. Chaque hôte doit pouvoir fabriquer ses propres outils et les programmes Linux des images. En 2.2, le compilateur est fourni par une image disponible pour l’hôte. Le moteur de conteneurs doit donc être utilisable avant cette étape, sur les deux systèmes. Dans les trois options, le plan doit prévoir une fabrication sans réseau après préparation du cache. L’option 2.3 change aussi le rangement du module et les règles de la racine du dépôt.

### Présentation fonctionnelle

1. **De quoi parle-t-on ?** Aujourd'hui l'installation copie des fichiers Python dans les images et les scripts lancent
   `python3 fichier.py`. Un programme Go, lui, se fabrique (se compile) : il faut un endroit pour son code et une étape qui produit
   un programme pour le Mac et un pour les conteneurs, y compris sans Internet une fois le cache prêt.
2. **Quels problèmes, dans quels cas ?**
   - **Problème A — l'emplacement.** La racine du dépôt est une liste fermée (`PROJECT_RULES.md` §3). L'habitude en Go est de poser
     le fichier `go.mod` à la racine ; le mandat prévoit `code/` sauf arbitrage.
   - **Problème B — la fabrication.** Soit on compile sur le Mac (il faut alors Go parmi les prérequis, comme `helm`), soit dans un
     conteneur (il faut alors une image de plus dans le cache et les dépendances copiées dans le dépôt). Cela se voit à
     l'installation et à chaque mise à jour d'un composant.
3. **Que veut-on résoudre ?** Un emplacement conforme aux règles et une fabrication simple, rejouable hors ligne.
4. **Réponses proposées.**
   - **2.1 Sous `code/`, fabrication sur Linux ou macOS pour les deux systèmes.**
   - **2.2 Sous `code/`, fabrication dans un conteneur.**
   - **2.3 À la racine du dépôt** (liste fermée modifiée), fabrication sur le Mac.

### Situation actuelle

`bin/offline_images_download_script_kiac_mca.sh` construit cinq images depuis `code/images/Dockerfile.*` avec des verrous pip.
Go 1.27.3 est installé sur ce Mac mais n'est pas dans `config/Brewfile`. Toutes les bibliothèques recommandées dans les questions 3
à 7 sont annoncées en Go pur : la compilation pour Linux depuis le Mac ne demande alors aucun compilateur C. Un seul point pourra
demander un choix « Go pur ou CGo » en Phase 1 : SQLite, pour la restauration de Forgejo.

### Question, et pourquoi c'est à l'utilisateur

Où vit le code Go et où il est compilé : la réponse touche la liste fermée de la racine, les prérequis d'un Mac et le contenu du
cache hors ligne (règles du projet, exploitation).

### Options

**2.1 Sous `code/`, fabrication sur Linux ou macOS (préférence de l’utilisateur)**
- *Ce qui se passe* : un seul module Go (`code/go.mod`, `code/go.sum`), les programmes dans `code/cmd/`, le code partagé dans
  `code/internal/`. L'objectif est de produire depuis chaque hôte un exécutable par couple système/processeur pris en charge, y compris les exécutables Linux des images. Le repli demandé garde Linux vers Linux et Mac vers les deux systèmes si une dépendance indispensable empêche Linux vers Mac. Les images contiennent le programme et ce
  dont il a besoin (`git` pour le contrôleur). Les dépendances sont téléchargées une fois dans `.local/`, puis tout se refait sans
  réseau.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : une ligne de plus dans `config/Brewfile` (Go) ; plus de verrou pip pour le contrôleur ; images plus
  petites (à mesurer) ; le cycle court du contrôleur reste une recompilation suivie d'un rechargement.
- *Pour les applications dans la chaîne* : rien ne change.
- *Coût et réversibilité* : le plus simple ; réversible (les `Dockerfile` actuels restent dans git).

**2.2 Sous `code/`, fabrication dans un conteneur**
- *Ce qui se passe* : même emplacement, mais la compilation se fait dans une image `golang` ajoutée au cache hors ligne, et les
  sources des dépendances sont copiées dans le dépôt (`code/vendor/`).
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : rien à installer sur le Mac ; une grosse image de plus à télécharger ; le moteur de conteneurs doit
  tourner même pour refaire l'outil du Mac ; le dépôt git grossit de plusieurs dizaines de Mo de code tiers.
- *Pour les applications dans la chaîne* : rien ne change.
- *Coût et réversibilité* : fabrication plus lente et plus de pièces ; réversible.

**2.3 À la racine du dépôt, fabrication sur le Mac**
- *Ce qui se passe* : `go.mod` et `go.sum` à la racine, comme la plupart des projets Go ; le reste comme 2.1.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : comme 2.1.
- *Pour les applications dans la chaîne* : rien ne change.
- *Coût et réversibilité* : il faut modifier `PROJECT_RULES.md` §3 et son contrôle automatique ; aucun gain fonctionnel.

### Si l'utilisateur ne décide pas

La Phase 1 ne commence pas : `architecture.md` et `migration-plan.md` ne peuvent pas décrire l'organisation cible ni l'effet sur
les images.

### Recommandation

**2.1.** Elle respecte la liste fermée, garde la logique actuelle (le script 1 prépare, `.local/` garde le cache) et donne les
builds les plus simples. Go devient un prérequis déclaré, au même titre que `helm` ou `kubectl`.

### Tâches bloquées, tâches qui peuvent avancer

Bloquées : `architecture.md` (module cible), `migration-plan.md` (effet sur `Dockerfile.*` et le script 1).

*Détails techniques pour l'agent* : `GOOS=linux GOARCH=arm64 CGO_ENABLED=0` pour les images, `darwin/arm64` pour le Mac ;
`GOFLAGS=-mod=readonly`, `GOPROXY=off` et `GOTOOLCHAIN=local` une fois `GOMODCACHE` préparé sous `.local/` ; le Day-0 recalcule
l'empreinte des sources des images (`versions.lock`, lignes `SRC`) et son inventaire d'images ne lit que `*.yaml`, `*.py`, `*.sh`
et `Dockerfile*` : à adapter au lot concerné ; noms des programmes fixés dans `architecture.md`.

---

## Question 3 — Avec quoi refaire l'écran de la console ?

### Présentation fonctionnelle

1. **De quoi parle-t-on ?** La console (`bin/console_mca.sh`) : une quinzaine d'écrans (accueil avec l'état de la plateforme et ses gestes,
   catalogue des commandes et manuel, page « Tests » et suivi d'un test en direct, tickets), une soixantaine de raccourcis clavier,
   des panneaux Oui / Non, et la capacité de rendre le terminal à une commande qui demande une saisie.
2. **Quels problèmes, dans quels cas ?** L'écran est écrit avec Textual, qui n'existe qu'en Python. Aucun outil Go n'en est la
   copie : pas de feuille de style, pas les mêmes composants. Cela ne concerne que l'écran : ce qui lance les commandes, lit l'état
   et déroule les tests (le noyau) se traduit sans outil d'écran. Le mandat interdit d'écrire nous-mêmes un tel outil.
3. **Que veut-on résoudre ?** Les mêmes écrans, parcours, touches, règles d'activation des gestes, bandeaux et confirmations, et
   toujours « fermer la console ne change rien » ; l'apparence, elle, suit les habitudes de l'outil retenu.
4. **Réponses proposées.**
   - **3.1 Bubble Tea v2 et sa famille** (Bubbles, Lip Gloss, Glamour).
   - **3.2 tview** (sur tcell).
   - **3.3 Un autre candidat vérifié** : gocui, termdash, termui, ou tcell seul.

### Situation actuelle

Textual 8.2.8 et Rich 15.0.0 dans `.local/venv-console/` ; 2 950 lignes d'écran, une feuille de style de 577 lignes, 273 tests
d'écran. L'écran ne lance lui-même aucun processus (un test l'impose) : il passe par le noyau. Détail : `research.md` §4.

### Question, et pourquoi c'est à l'utilisateur

Le mandat demande que le choix de chaque bibliothèque revienne à l'utilisateur, liens à l'appui. Celui-ci engage l'apparence de la
console en démonstration et le coût de la réécriture de l'écran.

### Options

**3.1 Bubble Tea v2 et sa famille (retenue)**
- Liens : https://github.com/charmbracelet/bubbletea (moteur), https://github.com/charmbracelet/bubbles (listes, zone défilante,
  champ de saisie, aide des raccourcis), https://github.com/charmbracelet/lipgloss (styles et mise en page),
  https://github.com/charmbracelet/glamour (rendu Markdown du manuel et des tickets). MIT, Go pur ; dernières versions de la ligne 2
  publiées en novembre 2026 (juin 2026 pour Glamour) ; 45 837 étoiles pour le moteur, activité quotidienne.
- *Ce qui se passe* : l'écran est réécrit comme une suite d'états et de messages ; les travaux de fond, la suspension du terminal
  pour une commande à saisie et les minuteries sont fournis. La pile d'écrans et la mise en page s'écrivent dans notre code (le
  moteur n'en impose pas).
- *Pour les développeurs* : rien (la console est un outil d'administration et de démonstration).
- *Pour l'administrateur* : mêmes écrans et mêmes touches, apparence différente ; plus d'environnement Python à préparer pour la
  console : elle démarre tout de suite.
- *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : 273 tests d'écran à transposer ; ils deviennent plus simples à rendre exacts (un écran est une fonction
  de son état). Changer d'outil plus tard reviendrait à refaire l'écran, pas le noyau.

**3.2 tview**
- Liens : https://github.com/rivo/tview, sur https://github.com/gdamore/tcell. MIT et Apache-2.0, Go pur, 14 154 étoiles ; dernière
  version v0.42.0 d'août 2025, dernier mouvement du dépôt en août 2026.
- *Ce qui se passe* : un jeu de composants plus proche de Textual (pages empilées, listes, zone de texte défilante, formulaires,
  suspension du terminal) : moins de code d'assemblage. Pas de rendu Markdown (il faudrait y brancher Glamour), raccourcis et pied
  de page à faire à la main.
- *Pour les développeurs* : rien.
- *Pour l'administrateur* : comme 3.1, avec une autre apparence.
- *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : réécriture un peu plus courte, mais projet au rythme plus lent et tests d'écran moins directs (les
  composants gardent leur propre état).

**3.3 Un autre candidat vérifié (non recommandé)**
- https://github.com/awesome-gocui/gocui (BSD-3-Clause ; dernière version de 2022) : très minimal, il faudrait écrire listes,
  formulaires et défilement nous-mêmes.
- https://github.com/mum4k/termdash (Apache-2.0) et https://github.com/gizak/termui (MIT ; inactif depuis juillet 2025) : faits pour
  des tableaux de bord, pas pour des écrans à formulaires et parcours.
- https://github.com/gdamore/tcell seul (Apache-2.0) : c'est la couche basse ; s'en servir seul reviendrait à réécrire un outil
  d'écran, ce que le mandat interdit.
- *Pour chacun* : développeurs et applications non concernés ; pour l'administrateur, mêmes écrans promis mais un coût et un risque
  de réécriture nettement plus élevés.

### Si l'utilisateur ne décide pas

La Phase 1 ne commence pas : la spécification transposable des parcours d'écran et le plan de la console dépendent de l'outil.

### Recommandation

**3.1.** L'ensemble le plus vivant et le plus utilisé, tout en Go pur, qui fournit ce dont l'écran a le plus besoin (travaux de
fond, suspension du terminal, Markdown) et dont les tests se prêtent le mieux à une parité prouvée.

### Tâches bloquées, tâches qui peuvent avancer

Bloquées : la partie écran de `test-strategy.md` et de `migration-plan.md`.

*Détails techniques pour l'agent* : `research.md` §4 et §7 ; rapport d'agent `.local/state/mca389-inv-ui.md` (écrans, 63
déclarations de raccourcis, capacités) ; `tea.ExecProcess` pour `app.suspend()` (`code/mca/console/console.py:193`) ;
`api-textual.md` et son générateur n'auront plus d'objet à la bascule de la console (archivage dans `legacy/`, test à remplacer).

---

## Question 4 — Avec quoi servir les adresses HTTP du contrôleur ?

### Présentation fonctionnelle

1. **De quoi parle-t-on ?** Le contrôleur est un service web : 23 adresses, appelées par les étapes du pipeline, par les Jobs d'IA,
   par Woodpecker et par les commandes d'administration.
2. **Quels problèmes, dans quels cas ?** FastAPI, qui sert ces adresses aujourd'hui, n'existe pas en Go. Ce qui doit rester
   identique : le code de réponse et le corps JSON de chaque adresse, car le pipeline décide sur le code (succès, échec ou panne).
   Cas particulier : quand un appel arrive sans corps ou sans paramètre obligatoire, c'est FastAPI lui-même qui répond, avec son
   propre texte ; il publie aussi des pages de documentation automatiques que rien n'utilise.
3. **Que veut-on résoudre ?** Les mêmes réponses aux mêmes appels, avec le moins possible de bibliothèques à suivre dans le temps.
4. **Réponses proposées.**
   - **4.1 La bibliothèque standard de Go, seule.**
   - **4.2 chi**, un routeur léger posé sur la bibliothèque standard.
   - **4.3 Un cadre complet** : Gin, Echo, Fiber ou Huma.

### Situation actuelle

`fastapi` 0.111.0 servi par `uvicorn` 0.29.0 ; les routes n'utilisent ni modèle de validation ni injection : un corps JSON libre,
deux paramètres typés. Détail : `research.md` §4.

### Question, et pourquoi c'est à l'utilisateur

Choix d'une dépendance du seul composant de confiance de la plateforme : maintenance et sécurité.

### Options

**4.1 La bibliothèque standard de Go (retenue)**
- Lien : https://github.com/golang/go (paquet `net/http`, licence BSD-3-Clause, livré avec Go).
- *Ce qui se passe* : les 23 adresses sont déclarées avec le routeur de la bibliothèque standard, qui sait depuis Go 1.22 distinguer
  la méthode et les morceaux variables d'une adresse. Aucune dépendance.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : rien à suivre ni à mettre à jour en dehors de Go lui-même.
- *Pour les applications dans la chaîne* : rien ne change.
- *Coût et réversibilité* : le plus simple ; passer à chi plus tard ne demande que de changer les déclarations d'adresses.

**4.2 chi**
- Lien : https://github.com/go-chi/chi (MIT, Go pur, v5.5.0 d'octobre 2026, 23 140 étoiles, aucune dépendance).
- *Ce qui se passe* : comme 4.1, avec des facilités de regroupement d'adresses et de traitements communs.
- *Pour les développeurs*, *l'administrateur*, *les applications* : rien ne change ; une dépendance de plus à suivre.
- *Coût et réversibilité* : faible ; réversible vers 4.1.

**4.3 Un cadre complet**
- Liens : https://github.com/gin-gonic/gin (MIT, v1.12.0), https://github.com/labstack/echo (MIT, v4.16.6 et v5.4.7),
  https://github.com/gofiber/fiber (MIT, v3.7.0, fondé sur un autre moteur HTTP que celui de Go),
  https://github.com/danielgtaylor/huma (MIT, v2.41.0 ; le plus proche de FastAPI : documentation et validation automatiques).
- *Ce qui se passe* : plus de fonctions prêtes à l'emploi, dont le contrôleur ne se sert pas aujourd'hui ; davantage de
  dépendances indirectes à garder dans le cache hors ligne et à surveiller.
- *Pour les développeurs*, *les applications* : rien ne change.
- *Pour l'administrateur* : plus de bibliothèques tierces dans le composant de confiance.
- *Coût et réversibilité* : en sortir demande de réécrire les déclarations et les traitements communs.

### Si l'utilisateur ne décide pas

La Phase 1 ne commence pas. Rien ne change sur la plateforme.

### Recommandation

**4.1.** Vingt-trois adresses sans validation automatique ne justifient pas un cadre ; moins de dépendances, c'est moins de
failles à suivre dans le composant qui décide de tout.

### Tâches bloquées, tâches qui peuvent avancer

Bloquées : `semantics.md` (remplacement de `fastapi` et `uvicorn`), `architecture.md`.

*Détails techniques pour l'agent* : routes `body: dict = Body(...)` (422 automatique de FastAPI), `digest: str` obligatoire sur
`/api/preview/{pid}/status` ; pages `/docs`, `/redoc`, `/openapi.json` ; réponses `JSONResponse` ; à constater en boîte noire en
Phase 1 et à trancher une par une dans `semantics.md`.

---

## Question 5 — Avec quoi vérifier la signature des requêtes de Woodpecker ?

### Présentation fonctionnelle

1. **De quoi parle-t-on ?** Quand Woodpecker demande au contrôleur quel pipeline exécuter, sa requête est signée. Le contrôleur
   refuse toute requête mal signée, vieille de plus de cinq minutes, ou dont le contenu ne correspond pas à la signature. C'est la
   porte d'entrée de sécurité de la chaîne : c'est elle qui garantit que le pipeline imposé vient bien du contrôleur.
2. **Quels problèmes, dans quels cas ?** La vérification actuelle tient en 90 lignes écrites pour MCA, plus une bibliothèque Python
   pour le calcul. En Go, on peut soit traduire ces 90 lignes et prendre le calcul dans la bibliothèque standard, soit tout confier
   à une bibliothèque tierce. Une bibliothèque tierce n'acceptera et ne refusera pas exactement les mêmes requêtes dans les cas
   limites (en-tête mal formé, élément non signé).
3. **Que veut-on résoudre ?** Exactement les mêmes acceptations et les mêmes refus qu'aujourd'hui, prouvés par les mêmes tests.
4. **Réponses proposées.**
   - **5.1 La bibliothèque standard de Go et la traduction de nos 90 lignes.**
   - **5.2 httpsign**, la bibliothèque dont Woodpecker se sert pour signer.
   - **5.3 httpsig de Common Fate.**

### Situation actuelle

`code/mca_core.py:479-567` : lecture des en-têtes, reconstruction du texte signé, contrôle du contenu, fenêtre de 300 secondes,
puis vérification Ed25519 par `cryptography` 43.0.0. Échec fermé : sans clé publique, tout est refusé.

### Question, et pourquoi c'est à l'utilisateur

C'est un choix de sécurité sur la seule entrée signée de la plateforme.

### Options

**5.1 Bibliothèque standard et traduction de nos 90 lignes (retenue)**
- Lien : https://github.com/golang/go (paquets `crypto/ed25519`, `crypto/x509`, `encoding/pem` ; BSD-3-Clause).
- *Ce qui se passe* : le calcul vient de la bibliothèque standard ; les règles d'acceptation sont celles d'aujourd'hui, ligne pour
  ligne, vérifiées par des requêtes de référence signées (bonnes, expirées, altérées, mal formées).
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : aucune dépendance de sécurité tierce à suivre.
- *Pour les applications dans la chaîne* : le pipeline imposé reste protégé exactement comme aujourd'hui.
- *Coût et réversibilité* : faible ; passer à 5.2 plus tard reste possible.

**5.2 httpsign**
- Lien : https://github.com/yaronf/httpsign (Apache-2.0, Go pur, v0.6.5 du 2026-11-21, 29 étoiles ; Woodpecker l'utilise pour
  signer).
- *Ce qui se passe* : la bibliothèque applique toute la norme ; nos règles propres (contenu obligatoirement couvert, fenêtre de
  temps) se règlent par ses options. Les cas limites peuvent être jugés autrement qu'aujourd'hui.
- *Pour les développeurs* : rien ne change dans le cas normal.
- *Pour l'administrateur* : une dépendance de sécurité à suivre, peu répandue.
- *Pour les applications dans la chaîne* : même protection dans le cas normal ; écarts possibles sur des requêtes anormales, à
  recenser un par un.
- *Coût et réversibilité* : moins de code à nous, plus de comportements à comparer ; réversible.

**5.3 httpsig de Common Fate**
- Lien : https://github.com/common-fate/httpsig (MIT, Go pur, v0.2.1 de novembre 2024, 11 étoiles).
- *Ce qui se passe* : comme 5.2, avec une bibliothèque moins active.
- *Pour chacun* : comme 5.2.
- *Coût et réversibilité* : comme 5.2.

Écartée : https://github.com/go-fed/httpsig (BSD-3-Clause) suit un ancien brouillon de la norme, pas celle que Woodpecker
utilise, et n'a plus bougé depuis janvier 2024.

### Si l'utilisateur ne décide pas

La Phase 1 ne commence pas. Rien ne change sur la plateforme.

### Recommandation

**5.1.** Sur une porte de sécurité, la parité stricte prime : on garde nos règles et on ne fait confiance, pour le calcul, qu'à la
bibliothèque standard.

### Tâches bloquées, tâches qui peuvent avancer

Bloquées : `semantics.md` (remplacement de `cryptography`), tests de contrat de la signature.

*Détails techniques pour l'agent* : `_parse_sig_headers`, `signature_base`, `verify_content_digest`,
`verify_woodpecker_signature` ; cas à figer : étiquettes différentes, composant `@` inconnu, `content-digest` non couvert, `created`
absent, base64 invalide, clé publique d'un autre type qu'Ed25519.

---

## Question 6 — Avec quoi lire le YAML du contrat et des déploiements ?

### Présentation fonctionnelle

1. **De quoi parle-t-on ?** Le contrôleur lit deux sortes de fichiers YAML : le contrat des projets, écrit par l'administrateur, et
   le fichier de production de chaque projet dans le dépôt des déploiements, qu'il relit avant chaque mise en production et chaque
   retour arrière, puis réécrit avec la nouvelle image.
2. **Quels problèmes, dans quels cas ?** La bibliothèque Python lit le YAML selon l'ancienne norme : `yes`, `no`, `on`, `off` sont
   vrai ou faux, `017` vaut 15, `1:30` vaut 90, `2026-01-01` est une date. Les bibliothèques Go suivent la norme récente, où ces
   mêmes écritures donnent d'autres valeurs. Cela n'arrive que si un fichier emploie une de ces écritures : un contrat qui écrit
   `enabled: yes` serait alors compris autrement après la migration, sans aucun message. Second point : le fichier de production
   est réécrit dans l'ordre où il a été lu ; une bibliothèque qui perd cet ordre changerait le fichier à chaque mise en production.
3. **Que veut-on résoudre ?** Qu'un fichier lu aujourd'hui soit compris pareil demain, et que le fichier de production réécrit soit
   identique à l'octet près.
4. **Réponses proposées.**
   - **6.1 go-yaml de l'organisation YAML, avec une table de lecture « ancienne norme » vérifiée contre l'existant.**
   - **6.2 goccy/go-yaml, avec la même table.**
   - **6.3 Une bibliothèque Go telle quelle, norme récente**, en refusant au démarrage les écritures ambiguës.
   - **6.4 Les bibliothèques de Kubernetes** (`sigs.k8s.io/yaml`, kyaml).

### Situation actuelle

`PyYAML` 6.0.1, uniquement en lecture (`yaml.safe_load`). Le contrôleur n'écrit jamais de YAML « classique » : il écrit du JSON
indenté, qui est du YAML valide. Lecture constatée dans l'image du contrôleur : `research.md` §6.

Aucun des huit fichiers YAML du projet examinés (le contrat `config/projects.yaml`, les cinq `contract.yaml` des projets de
démonstration, les deux fichiers Kustomize de l'application de démonstration) n'emploie une écriture dont le sens changerait
(relevé du 2026-11-22). Le contrat est aussi lu, pendant l'installation et la recette, par un second lecteur, en Ruby, que la
migration ne touche pas ; il ne comprend déjà pas toutes ces écritures comme le contrôleur : `1:30` vaut 5 400 pour lui et 90
pour le contrôleur, `YeS` vaut vrai pour lui et reste un texte pour le contrôleur. Cet écart existe aujourd'hui, reste tel quel
dans toutes les options et sera écrit dans `risks.md`.

### Question, et pourquoi c'est à l'utilisateur

Choix d'une bibliothèque, et choix de compatibilité : garder la lecture d'aujourd'hui ou adopter la norme récente.

### Options

**6.1 go-yaml de l'organisation YAML et une table de lecture « ancienne norme » (retenue)**
- Lien : https://github.com/yaml/go-yaml (Apache-2.0, Go pur ; v3.0.6 d'octobre 2026, v4.0.0 de novembre 2026). C'est la suite
  officielle de https://github.com/go-yaml/yaml, archivé en avril 2025.
- *Ce qui se passe* : la bibliothèque analyse le fichier et rend chaque valeur avec son texte d'origine et dans l'ordre du
  fichier ; une table d'une centaine de lignes, à nous, décide du type de chaque valeur comme le fait PyYAML. Cette table est
  comparée à PyYAML sur plusieurs centaines d'écritures dans les tests de contrat. Ce n'est pas un analyseur réécrit : l'analyse
  reste celle de la bibliothèque.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : un contrat qui marche aujourd'hui marche pareil.
- *Pour les applications dans la chaîne* : le fichier de production garde son ordre et ses valeurs ; aucune différence dans le
  dépôt des déploiements.
- *Coût et réversibilité* : une table à maintenir, entièrement couverte par des tests ; réversible.

**6.2 goccy/go-yaml et la même table**
- Lien : https://github.com/goccy/go-yaml (MIT, Go pur, v1.19.2 de janvier 2026, dernier mouvement en avril 2026, 2 248 étoiles).
- *Ce qui se passe* : comme 6.1 avec un autre analyseur, aux messages d'erreur plus lisibles.
- *Pour chacun* : comme 6.1.
- *Coût et réversibilité* : comme 6.1 ; moins répandue que la précédente dans l'écosystème de Kubernetes.

**6.3 Norme récente, écritures ambiguës refusées**
- Liens : les mêmes bibliothèques que 6.1 ou 6.2, sans table.
- *Ce qui se passe* : le contrôleur lit selon la norme récente et refuse de démarrer si le contrat contient une écriture dont le
  sens changerait (`yes`, `017`, une date nue…), en disant laquelle.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : un contrat accepté aujourd'hui peut être refusé demain, avec un message qui dit quoi corriger ; aucun
  fichier livré par le projet n'emploie ces écritures (relevé du 2026-11-22, situation actuelle).
- *Pour les applications dans la chaîne* : un fichier de production contenant une telle écriture bloquerait sa mise en production
  jusqu'à correction.
- *Coût et réversibilité* : moins de code ; c'est un changement de comportement voulu, à documenter.

**6.4 Les bibliothèques de Kubernetes (non recommandée)**
- Liens : https://github.com/kubernetes-sigs/yaml (MIT et BSD) et kyaml dans https://github.com/kubernetes-sigs/kustomize
  (Apache-2.0).
- *Ce qui se passe* : la première perd l'ordre des clés ; la seconde modifie le fichier sur place en gardant sa mise en forme, ce
  qui n'est pas le comportement d'aujourd'hui.
- *Pour les applications dans la chaîne* : le fichier de production changerait de forme à la première mise en production.
- *Coût et réversibilité* : dépendances plus lourdes ; écart de comportement à assumer.

### Si l'utilisateur ne décide pas

La Phase 1 ne commence pas. Rien ne change sur la plateforme.

### Recommandation

**6.1.** Parité stricte sans réécrire d'analyseur, avec la bibliothèque que tout l'écosystème Go de Kubernetes utilise déjà. Je
propose la ligne v3 (stable, la v4 vient de sortir) ; ce détail se confirmera en Phase 1.

### Tâches bloquées, tâches qui peuvent avancer

Bloquées : `semantics.md` (YAML, ordre des clés, sérialisation), tests de contrat de la promotion et du retour arrière.

*Détails techniques pour l'agent* : `yaml.safe_load` (`code/mca_controller.py:131`, `:3842`, `:3921`) ; `core.to_yaml` et
`apply_production_digest` (`code/mca_core.py:909-952`) ; API `yaml.Node` (ordre, style « plain » ou cité) ; résolveurs YAML 1.1
de PyYAML (booléens, entiers octaux, sexagésimaux, flottants, nul, dates, clé de fusion `<<`) ; `test_gitops_yaml` (neuf cas).
Relevé des huit fichiers : arbre de Psych (`Psych.parse_stream`), scalaires « plain » sans étiquette comparés aux motifs de
résolution de YAML 1.1 et de YAML 1.2, témoin de huit cas tous reconnus ; script hors git
`.local/state/mca389-verif/yaml_ambigus.rb`. Lecteur Ruby : 2.6.10, Psych 3.1.0 (`YAML.load` puis `JSON.dump`,
`bin/mca-init-day0-kiac_mca.sh:680`).

---

## Question 7 — Avec quoi parler à Kubernetes ?

### Présentation fonctionnelle

1. **De quoi parle-t-on ?** Le contrôleur demande à Kubernetes de lancer les Jobs d'IA et un passage de Renovate, lit l'état des
   pods des préproductions et de la production, et lit puis rafraîchit les applications d'Argo CD.
2. **Quels problèmes, dans quels cas ?** Le client Python de Kubernetes n'existe pas en Go ; il en existe plusieurs autres, de
   tailles très différentes. Le contrôleur n'emploie qu'une dizaine d'appels simples : il n'est pas un « opérateur » et n'observe
   rien en continu.
3. **Que veut-on résoudre ?** Les mêmes appels, avec le client le plus standard possible, sans réécrire un client nous-mêmes.
4. **Réponses proposées.**
   - **7.1 client-go**, le client officiel.
   - **7.2 controller-runtime**, la boîte à outils des opérateurs.
   - **7.3 Des appels HTTP directs à l'API**, sans bibliothèque.

### Situation actuelle

`kubernetes` 30.1.0 : Jobs (lister, lire, créer), CronJob (lire), pods (lister, lire un journal), applications Argo CD (lire,
annoter) : neuf appels distincts. Détail :
`research.md` §4.

### Question, et pourquoi c'est à l'utilisateur

Choix d'une dépendance lourde du composant de confiance : taille, cache hors ligne, suivi des versions de Kubernetes.

### Options

**7.1 client-go (retenue)**
- Lien : https://github.com/kubernetes/client-go (Apache-2.0, Go pur, v0.37.2 d'octobre 2026, 9 916 étoiles).
- *Ce qui se passe* : mêmes appels qu'aujourd'hui avec le client officiel ; il fournit aussi de faux clients pour les tests.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : le programme du contrôleur grossit de plusieurs dizaines de Mo (à mesurer) et le cache hors ligne garde
  plusieurs dizaines de modules ; la version du client suit celle de Kubernetes.
- *Pour les applications dans la chaîne* : rien ne change.
- *Coût et réversibilité* : standard, bien documenté ; réversible.

**7.2 controller-runtime**
- Lien : https://github.com/kubernetes-sigs/controller-runtime (Apache-2.0, Go pur, v0.25.3 de novembre 2026).
- *Ce qui se passe* : une couche de plus au-dessus de client-go, pensée pour des opérateurs qui observent des ressources en
  continu ; le contrôleur n'en a pas l'usage.
- *Pour chacun* : comme 7.1, avec plus de dépendances.
- *Coût et réversibilité* : sur-équipement pour une preuve de concept.

**7.3 Appels HTTP directs (non recommandée)**
- Lien : https://github.com/golang/go (`net/http`).
- *Ce qui se passe* : aucune dépendance et un programme petit, mais une dizaine d'appels, leurs erreurs et leur authentification
  écrits à la main : c'est réécrire un petit client Kubernetes, ce que le mandat interdit.
- *Pour l'administrateur* : cache hors ligne plus léger.
- *Coût et réversibilité* : code à nous à maintenir à chaque évolution de Kubernetes.

### Si l'utilisateur ne décide pas

La Phase 1 ne commence pas. Rien ne change sur la plateforme.

### Recommandation

**7.1**, avec le client typé pour les Jobs et les pods, et son client générique pour les applications d'Argo CD (sans importer le
code d'Argo CD).

### Tâches bloquées, tâches qui peuvent avancer

Bloquées : `semantics.md` (remplacement de `kubernetes`), doublures Kubernetes du banc.

*Détails techniques pour l'agent* : `BatchV1Api`, `CoreV1Api`, `CustomObjectsApi` ; `sanitize_for_serialization` du CronJob
(`code/mca_controller.py:2627-2633`) ; hors cluster, `BATCH = CORE = CUSTOM = None` et aucune boucle (`:156-163`).

---

## Question 8 — Que fait-on des workers d'IA, qui reposent sur OpenHands ?

### Présentation fonctionnelle

1. **De quoi parle-t-on ?** Deux programmes tournent dans des Jobs isolés : l'un fait réparer par l'IA locale le code d'une PR dont
   les tests cassent, l'autre fait inspecter par l'IA l'interface d'une préproduction. Tous deux pilotent l'IA avec OpenHands, un
   outil open source écrit en Python.
2. **Quels problèmes, dans quels cas ?** Il n'existe pas d'OpenHands en Go, et aucun outil Go vérifié n'en est l'équivalent
   éprouvé : le plus proche, Eino avec ses extensions, fournit des briques (éditeur de fichiers, exécution de commandes,
   navigateur) qu'il faudrait assembler et régler nous-mêmes. La qualité des
   corrections dépend de cet outil et du modèle local : elle ne se prouve pas par des tests de contrat, seulement par des recettes
   réelles. Le mandat demande dans ce cas un arbitrage, pas une réécriture.
3. **Que veut-on résoudre ?** Décider si ces deux programmes sortent de la migration, y entrent en gardant OpenHands, ou changent
   d'outil d'IA.
4. **Réponses proposées.**
   - **8.1 Les deux programmes d'IA restent en Python.**
   - **8.2 Un programme Go pilote OpenHands par son serveur.**
   - **8.3 OpenHands est remplacé par un outil Go.**

### Situation actuelle

`openhands-sdk` et `openhands-tools` 1.53.0 dans les images `mca-repair-node` et `mca-ui-runner` (Python 3.12 et Node 20).
Les deux programmes sont une mince couche autour du SDK (environ 760 lignes) ; la logique qui les entoure est déterministe et déjà
testée. Leur dialogue avec le contrôleur est une frontière HTTP nette.

### Question, et pourquoi c'est à l'utilisateur

Aucune alternative Go équivalente : c'est le cas prévu par le mandat. La décision engage le périmètre et la qualité des
réparations.

### Options

**8.1 Les deux programmes d'IA restent en Python**
- Lien : https://github.com/OpenHands/software-agent-sdk (MIT ; 1.63.1 publiée, 1.53.0 épinglée).
- *Ce qui se passe* : `run_repair.py`, `run_ui_agent.py` et leur module commun restent tels quels, comme exception écrite ; leur
  dialogue avec le contrôleur est figé par des tests de contrat, que le contrôleur Go devra passer. Ce qui n'utilise pas OpenHands
  autour d'eux (contrôle du modèle local, rejeu des tests d'interface, garde réseau des Jobs) passe en Go.
- *Pour les développeurs* : les réparations de leurs PR restent exactement ce qu'elles sont.
- *Pour l'administrateur* : les deux images d'IA gardent Python et leur verrou pip.
- *Pour les applications dans la chaîne* : rien ne change.
- *Coût et réversibilité* : le plus sûr ; on pourra y revenir quand un outil Go équivalent existera.

**8.2 MCA pilote OpenHands depuis Go, par son API (retenue)**
- Lien : le même dépôt, paquet `openhands-agent-server` (« REST/WebSocket interface », 1.63.1).
- *Ce qui se passe* : MCA en Go demande à Kubernetes les conteneurs nécessaires, transmet une tâche à OpenHands par son API et récupère le résultat. Aujourd’hui les appels à `Conversation.run()` se font directement dans les workers Python. L’API remplace ces appels. OpenHands utilise Python dans son propre environnement d’exécution. Le contrôleur Go et la machine hôte n’en ont pas besoin.
- *Pour les développeurs* : réparations en principe identiques, à reprouver.
- *Pour l'administrateur* : deux variantes à distinguer au cadrage. Avec un Agent Server éphémère par tâche, son processus vit le temps du Job. Avec un service partagé, il faut vérifier comment isoler l’espace de travail, les outils et les accès de chaque tâche. Le pilotage depuis Go ne détermine pas à lui seul le nombre de serveurs.
- *Pour les applications dans la chaîne* : risque de régression des réparations pendant la mise au point.
- *Coût et réversibilité* : vérifier que l’API de la version retenue permet de lancer les deux types de tâches et d’en récupérer les résultats. MCA maintient les appels qu’il fait à cette API. OpenHands maintient son serveur.

**8.3 OpenHands est remplacé par un outil Go**
- Liens : https://github.com/cloudwego/eino (Apache-2.0), https://github.com/google/adk-go (Apache-2.0),
  https://github.com/charmbracelet/fantasy (Apache-2.0), https://github.com/tmc/langchaingo (MIT),
  https://github.com/genkit-ai/genkit (Apache-2.0), avec https://github.com/modelcontextprotocol/go-sdk ou
  https://github.com/mark3labs/mcp-go pour le navigateur.
- *Ce qui se passe* : l'agent est reconstruit avec un de ces outils. Eino fournit dans ses extensions
  (https://github.com/cloudwego/eino-ext, Apache-2.0) un éditeur de fichiers et l'exécution de commandes ; les autres non. Dans
  tous les cas, les consignes de réparation et leur réglage sur le modèle local sont à refaire. Ce n'est plus une traduction : le
  comportement de l'IA change.
- *Pour les développeurs* : des corrections différentes de celles d'aujourd'hui, meilleures ou moins bonnes.
- *Pour l'administrateur* : images plus légères ; les recettes rapides MCA MCS, avec et sans interface, sont à rejouer en réel avant
  toute bascule.
- *Pour les applications dans la chaîne* : c'est le seul choix qui peut changer ce qui est corrigé puis déployé.
- *Coût et réversibilité* : le plus cher et le plus risqué ; c'est un chantier à part.

### Si l'utilisateur ne décide pas

La Phase 1 ne commence pas. Les workers continuent de tourner en Python.

### Recommandation

**Décision 8.2.** Le code propre à MCA pour la réparation et l’inspection passe en Go et pilote OpenHands par son API. Le moteur tiers garde sa dépendance interne à Python. Le choix entre service partagé et exécution éphémère reste ouvert et dépend de l’isolation des tâches.

### Tâches bloquées, tâches qui peuvent avancer

Bloquées : périmètre de `contracts.md` et de `migration-plan.md` pour la famille 3.

*Détails techniques pour l'agent* : `code/mca/workers/run_repair.py:217-253`, `run_ui_agent.py:208-274` ;
`is_infra_error` lit le nom des classes d'exception ; routes `/api/worker/*` ; `NETPOL_GATE` (`python3 -c` dans l'image du
worker) ; `llm_preflight.py` (codes 0, 3, 1) ; `mca_ui_test.py`.

---

## Question 9 — Quels scripts shell complexes absorbe-t-on en Go ?

### Présentation fonctionnelle

1. **De quoi parle-t-on ?** Les commandes de MCA sont des scripts Bash : environ 13 600 lignes hors tests, dont l'installation (Day-0,
   6 090 lignes), le kit de recette (1 580), l'installation en une commande (1 008), la plateforme d'essai MCA GitOps (950), le
   cache d'images (774) et les états de la plateforme (716).
2. **Quels problèmes, dans quels cas ?**
   - **Problème A.** Le script de la plateforme d'essai MCA GitOps (`gitops.sh` : préparer, statut, retirer) est fait aux trois
     quarts de Python écrit dans du Bash. Si la question 1 retire Python, il faut de toute façon le réécrire.
   - **Problème B.** Les autres gros scripts sont du Bash qui enchaîne `kubectl`, `helm` et `kiac` ; ils sont tenus par 24 suites de
     tests (13 500 lignes) qui en appellent les fonctions une à une. Les absorber reviendrait à réécrire ces tests aussi.
3. **Que veut-on résoudre ?** Décider où s'arrête la migration côté scripts, en gardant à l'identique tout ce qui reste en Bash.
4. **Réponses proposées.**
   - **9.1 Aucun script absorbé** : seuls les appels à Python sont remplacés.
   - **9.2 `gitops.sh` absorbé.**
   - **9.3 `gitops.sh` et les états de la plateforme** (`bin/platform_mca.sh`) absorbés.
   - **9.4 Le Day-0 absorbé lui aussi.**

### Situation actuelle

Relevé dans `research.md` §2, §3 et §5, et dans les rapports d'agent `.local/state/mca389-inv-shell.md` et
`.local/state/mca389-inv-day0.md`.

### Question, et pourquoi c'est à l'utilisateur

Le mandat réserve à l'arbitrage toute absorption d'un script en Go : périmètre, coût et risque sur les commandes d'exploitation.

### Options

**9.1 Aucun script absorbé**
- *Ce qui se passe* : chaque `python3 fichier.py` devient l'appel du programme Go équivalent ; selon la question 1, les morceaux de
  Python écrits dans les scripts deviennent des sous-commandes Go. `gitops.sh` reste un script Bash qui appelle beaucoup de
  sous-commandes.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : mêmes commandes, mêmes sorties.
- *Pour les applications dans la chaîne* : rien ne change.
- *Coût et réversibilité* : le minimum ; `gitops.sh` garde sa forme difficile à lire (une coquille Bash autour de programmes).

**9.2 `gitops.sh` absorbé**
- *Ce qui se passe* : comme 9.1, et la préparation, le statut et le retrait de la plateforme d'essai MCA GitOps deviennent un seul
  programme Go ; il reste dans le script une fine couche qui garde les noms de fonctions, les sorties et les codes de retour
  attendus par `bin/acceptance_mca.sh` et `bin/platform_mca.sh`.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : mêmes commandes (`gitops prepare`, `status`, `remove`) et mêmes résultats.
- *Pour les applications dans la chaîne* : rien ne change (c'est un outil de recette).
- *Coût et réversibilité* : faible en plus de la question 1, puisque ce Python doit être traduit de toute façon. Ses trois suites de
  tests (2 300 lignes) provoquent aujourd'hui des pannes à l'intérieur du Python embarqué : elles sont à adapter dans toutes les
  options, dès que `gitops_prepare.py`, qui fait partie des 46 fichiers, passe en Go.

**9.3 `gitops.sh` et les états de la plateforme absorbés**
- *Ce qui se passe* : en plus, `status`, Pause, Production, Arrêter, Démarrer et le diagnostic passent en Go (716 lignes, une
  machine à états et du JSON assemblé à la main).
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : mêmes commandes ; `status --json` est lu par la console et par l'installation, il doit rester identique
  à l'octet près.
- *Pour les applications dans la chaîne* : rien ne change.
- *Coût et réversibilité* : ce script « source » le kit de recette, qui « source » le Day-0 : en sortir une partie en Go oblige à
  dénouer cette chaîne et à réécrire `test_plateforme.sh` (1 420 lignes).

**9.4 Le Day-0 absorbé lui aussi (retenue)**
- *Ce qui se passe* : l'installation elle-même est réécrite en Go.
- *Pour l'administrateur* : risque maximal sur l'installation et sur `--verify`, les deux commandes qui prouvent la plateforme.
- *Coût et réversibilité* : 6 090 lignes, 342 fonctions et une dizaine de suites de tests à refaire ; hors de proportion pour une
  preuve de concept.

### Si l'utilisateur ne décide pas

La Phase 1 ne commence pas. Tous les scripts restent en Bash.

### Recommandation

**Décision 9.4.** La logique du banc GitOps, la gestion des états de la plateforme et le Day-0, vérification comprise, passent en Go. L’utilisateur privilégie le typage et les contrôles du compilateur lors des refactorisations, en réutilisant les bibliothèques existantes. Le plan distinguera les points d’entrée à conserver pour les appelants, la logique MCA à migrer et les programmes tiers invoqués. Le bilan du code hors Go figure dans `research.md` §11.

### Tâches bloquées, tâches qui peuvent avancer

Bloquées : `contracts.md` (contrats des scripts appelants), `migration-plan.md`, `risks.md`.

*Détails techniques pour l'agent* : `code/mca/acceptance/gitops.sh:4-284`, `:309`, `:400-774`, `:797` (Python en ligne,
`runpy`) ; chaîne `platform_mca.sh:64` → `acceptance_mca.sh:138-141` → Day-0 → `gitops.sh` ; `MCA_SOURCE_ONLY=1` ;
`yaml2json` par Ruby (`bin/mca-init-day0-kiac_mca.sh:680`).

---

## Point 10 — Garder Python et Go en parallèle le temps de la comparaison

Les mêmes entrées sont soumises aux deux versions. On compare les réponses, les codes de sortie, les fichiers et les effets observables. Le contrôleur Python actuel fournit la référence ; son image locale contient déjà ses dépendances exactes (`research.md` §6). Le choix de la référence est réglé. L’image est un moyen technique disponible pour le plan. Aucun paquet ou outil supplémentaire n’est approuvé par ce choix.

Piste technique étudiée pour le plan, conditionnée au choix des outils du point 11 :

*Détails techniques pour l'agent* : modèle `code/tests/test_gitops_yaml.py:118-141` (`container run --rm --network none --no-dns`,
un cœur, 512 Mo, nom propre, retrait du conteneur) ; `--user 0` et fichiers sous `/var/run/secrets/kubernetes.io/serviceaccount/` ;
dépôts git nus servis par `FORGEJO_GIT=file://…` ; outils préparés par `pip` dans un conteneur de la même image, ou, sans réseau
dans le conteneur, roues téléchargées sur le Mac (`pip download --platform manylinux_2_28_aarch64 --python-version 3.12
--only-binary=:all:`) puis installées hors réseau ; le cœur est aussi atteint, sans serveur, par un pilote JSON
(entrée et sortie JSON) rangé sous `code/tests/contract/`, que la version Go devra fournir à l'identique. Le dossier des outils
n'est jamais sur le chemin d'import du contrôleur lancé : PyYAML 6.0.4, tiré par `libcst` si `mutmut` 3 est retenu, y masquerait
le 6.0.1 de service ; le serveur se lance avec l'environnement de l'image seul.

---

## Question 11 — Avec quel outil mesurer le score de mutation des tests de contrat, et avec quels paquets ?

**Décision 11.4.** MCA compare les versions Python et Go sur les mêmes entrées et vérifie leurs résultats et effets observables. La couverture de branches reste mesurée. L’utilisateur écarte la mesure de mutation. Les options et listes de paquets ci-dessous documentent l’arbitrage initial.

### Présentation fonctionnelle

1. **De quoi parle-t-on ?** Avant de confier la traduction à un autre agent, il faut prouver que les tests de contrat repèrent une
   erreur de traduction. Le mandat initial envisageait un score de mutation d'au moins 80 % sur les modules critiques. Un outil glisse
   volontairement une petite erreur dans le code Python (une condition inversée, un nombre ou un texte changé), une à la fois, rejoue
   les tests et compte la part des erreurs qu'au moins un test a repérées. Une erreur que les tests laissent passer ici, ils la
   pourraient aussi laisser passer dans la version Go.
2. **Quels problèmes, dans quels cas ?**
   - **Problème A — l'outil autorisé ne voit pas les tests de contrat.** `mutmut`, dans sa version actuelle (3.8.1 du 2026-10-28),
     ne relie un test au code qu'il exerce que si ce code tourne dans le même programme que le test (constaté dans son code source).
     Or un test de contrat lance, par construction, le vrai programme à part : le contrôleur comme un serveur, chaque commande comme
     un programme séparé ; c'est ce qui lui permettra de juger la version Go sans changer une ligne. Face à ces tests, `mutmut`
     conclut qu'aucun test ne couvre le code et s'arrête ; mêlé à des tests qui chargent le code Python directement, il ne compte
     que ceux-là. Ce qui marche : `mutmut` mesure bien les tests actuels, qui chargent le code Python ; la couverture de branches
     (`coverage` 7.17.4) sait, elle, suivre un programme lancé à part. Quand cela arrive : dès la première mesure sur les tests de
     contrat, dans toutes les familles (contrôleur, console, kit de recette, outils).
   - **Problème B — l'accord d'installation ne cite que quatre noms.** Installer un outil Python installe aussi les paquets dont il
     a besoin pour marcher. Les quatre outils autorisés en tirent seize autres (relevé sur PyPI le 2026-11-22, les mêmes pour le Mac
     et pour le conteneur) ; `mutmut` 3 en apporte onze à lui seul, dont Textual et Rich (les bibliothèques d'écran de la console,
     pour son propre écran de résultats) et PyYAML. Lu strictement, l'accord (« pour tout autre outil ou paquet, demande mon
     accord ») arrête l'installation au premier jour de la Phase 1.
3. **Que veut-on résoudre ?** Mesurer le score de mutation sur les tests de contrat eux-mêmes, ceux qui jugeront la version Go,
   sans les modifier et dans un temps raisonnable ; savoir exactement ce qui peut être installé pour cela.
4. **Réponses proposées.** La réponse vaut accord pour la liste exacte de paquets de l'option choisie, versions épinglées dans un
   fichier versionné, installée seulement dans `.local/venv-tube-migration/` (sur le Mac, et dans le conteneur si la question 10
   retient 10.1). Dans toutes les options restent `coverage`, `pytest` et `hypothesis`, avec les cinq petits paquets qu'ils
   exigent (`iniconfig`, `packaging`, `pluggy`, `pygments`, `sortedcontainers`) : ce socle compte huit paquets.
   - **11.1 Cosmic Ray à la place de `mutmut`** : il écrit l'erreur dans le fichier même, sur une copie jetable du code, puis lance
     la commande de test qu'on lui donne ; il voit donc les tests qui lancent le programme à part.
   - **11.2 `mutmut` 3.8.1 avec un lanceur réservé à la mesure** : pour la seule mesure, le banc fait tourner le code Python à
     l'intérieur du programme de test ; les tests ne changent pas.
   - **11.3 L'ancienne ligne de `mutmut` (2.5.1)** : même principe que Cosmic Ray, dans une version d'août 2024 qui n'évolue plus.
   - **11.4 Pas de score de mutation sur les tests de contrat** : la couverture de branches seule.

### Situation actuelle

Aucun outil de mesure n'est installé : `.local/venv-tube-migration/` n'existe pas encore. Les tests actuels (2 213 fonctions)
chargent presque tous le code Python directement ; aucun score de mutation n'est mesuré dans le projet aujourd'hui. Détail et
preuves : `research.md` §9.

### Question, et pourquoi c'est à l'utilisateur

L'accord d'installation est une liste fermée, et il prévoit un arbitrage si l'un de ses outils bute sur une incompatibilité
bloquante : c'est le cas. La réponse fixe aussi la force de la preuve que le mandat exige avant la traduction.

### Options

**11.1 Cosmic Ray à la place de `mutmut`**
- Lien : https://github.com/sixty-north/cosmic-ray (MIT ; 8.9.0 du 2026-11-10).
- *Ce qui se passe* : pour chaque erreur, Cosmic Ray modifie le fichier dans une copie jetable du code (sous `.local/test-tmp/` ou
  `/tmp`), lance les tests de contrat du module, puis remet le fichier d'origine. Le programme est démarré pour de vrai à chaque
  essai : la mesure porte exactement sur les tests qui jugeront Go. Ce redémarrage coûte du temps de calcul : la durée se mesure
  sur un premier module ; pour le contrôleur, compter plusieurs heures, une fois par lot, sur plusieurs copies en parallèle. Si une
  mesure complète dépasse une nuit pour un module, le score est estimé sur 400 erreurs tirées au hasard (à environ 4 points près),
  et c'est écrit dans le fil.
- *Pour les développeurs* : rien.
- *Pour l'administrateur* : rien sur la plateforme ; dans `.local/`, 34 paquets (le socle, Cosmic Ray et 25 paquets qu'il exige,
  dont `aiohttp`, SQLAlchemy, GitPython et Rich) ; `mutmut` n'est pas installé. Python déclaré jusqu'à 3.13 : sans risque dans le
  conteneur (3.12) ; sur le Mac (3.15), il lit le code avec la grammaire de Python 3.14, suffisante pour le nôtre, à confirmer au
  premier essai.
- *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : un outil de plus que la liste fermée ; mesure plus lente qu'avec `mutmut` ; réversible (rien n'est
  livré à la plateforme).

**11.2 `mutmut` 3.8.1 avec un lanceur réservé à la mesure**
- Lien : https://github.com/boxed/mutmut (BSD-3-Clause ; 3.8.1 du 2026-10-28).
- *Ce qui se passe* : pour la mesure seulement, le banc démarre le contrôleur dans un fil du programme de test et appelle les
  commandes comme des fonctions ; `mutmut` voit alors les tests et ne rejoue, pour chaque erreur, que ceux qui passent par le code
  modifié : c'est rapide. Mais ce n'est plus le vrai programme qui est mesuré : le contrôleur fait au chargement une grande part de
  son travail (lecture du contrat, ouverture de l'état, boucle de réconciliation) et ne se laisse pas arrêter puis relancer
  proprement à l'intérieur d'un autre programme ; les tests de reprise après redémarrage seraient mal mesurés, voire pas du tout.
  Ce lanceur ne sert jamais à juger Go.
- *Pour les développeurs* : rien.
- *Pour l'administrateur* : dans `.local/`, 20 paquets (le socle, `mutmut` et les onze paquets du problème B).
- *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : du code de banc en plus, propre à Python ; mesure rapide mais moins fidèle ; réversible.

**11.3 L'ancienne ligne de `mutmut`, 2.5.1**
- Lien : https://github.com/boxed/mutmut (BSD ; 2.5.1 du 2024-08-15).
- *Ce qui se passe* : comme 11.1 (fichier modifié, commande de test au choix), avec un outil qui porte le nom autorisé ; mais cette
  ligne n'évolue plus depuis 2024, n'est publiée qu'en sources, ne fait qu'un essai à la fois, et sa compatibilité avec Python 3.12
  et 3.15 n'est pas vérifiée.
- *Pour les développeurs* : rien.
- *Pour l'administrateur* : dans `.local/`, 16 paquets (le socle, `mutmut` 2.5.1 et sept autres : `click`, `glob2`, `junit-xml`,
  `parso`, `pony`, `six`, `toml`).
- *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : plus lent que 11.1 (aucun essai en parallèle) ; risque de panne sur une version récente de Python ;
  réversible.

**11.4 Comparaison directe et couverture, sans outil de mutation (retenue)**
- *Ce qui se passe* : comparer directement Python et Go avec les mêmes cas et résultats attendus est possible avec un banc ordinaire. Seule la couverture de branches (au moins 90 %) est mesurée ; elle dit qu'un test passe par chaque branche,
  pas qu'il en vérifie le résultat.
- *Pour les développeurs* : rien.
- *Pour l'administrateur* : dans `.local/`, les huit paquets du socle.
- *Pour les applications dans la chaîne* : un test qui passe partout sans rien vérifier ne serait plus repéré avant la traduction ;
  une erreur de traduction qu'il aurait dû voir pourrait atteindre la plateforme.
- *Coût et réversibilité* : le moins cher ; c'est un abaissement de l'exigence du mandat ; une mesure de mutation peut s'ajouter
  plus tard.

### Si l'utilisateur ne décide pas

La Phase 1 ne commence pas : rien n'est installé, et la preuve de qualité que le mandat exige des tests de contrat ne peut pas être
mesurée.

### Recommandation

**11.4.** La comparaison directe porte sur les résultats, les codes de sortie, les fichiers écrits et les autres effets observables.

### Tâches bloquées, tâches qui peuvent avancer

La stratégie de tests et le guide de rédaction peuvent s’appuyer sur la comparaison directe et la couverture de branches. Les précisions ci-dessous conservent les éléments techniques examinés pour comparer les options.

*Détails techniques pour l'agent* : `mutmut` 3.8.1 : `record_trampoline_hit` n'enregistre que dans la mémoire du processus
(`mutmut/stats.py:150-171`) ; `run_stats_collection` s'arrête si aucun test n'est associé (`mutmut/__main__.py:319-350`, message
« Stopping early, because we could not find any test case for any mutant ») ; l'erreur active se lit dans `MUTANT_UNDER_TEST`
(`mutmut/mutation/trampoline.py:54`), qu'un sous-processus hérite, mais l'association test → fonction ne remonte pas. Cosmic Ray
8.9.0 : `use_mutation` écrit l'erreur dans le fichier (`cosmic_ray/mutating.py:98`) ; `run_tests` lance la commande avec
`PYTHONDONTWRITEBYTECODE=1` (`cosmic_ray/testing.py:56`) ; travailleurs en parallèle par `HttpDistributor`
(`cosmic_ray/distribution/http.py:34`), chacun sur sa copie ; toujours travailler sur une copie (un arrêt brutal laisserait le
fichier modifié) ; `parso` 0.8.7 plafonne la grammaire à 3.14 (`parso/grammar.py:245`). `coverage` 7.17.4 :
`[run] patch = subprocess` et `sigterm = true` (`coverage/config.py:426`, `:431`) pour suivre serveur et commandes. Échantillon :
n = 400, p ≈ 0,8 → intervalle de confiance à 95 % de ± 3,9 points. Fichier des versions épinglées sous `code/tests/contract/` (le
mandat interdit `config/`). Listes exactes et versions : `research.md` §9.


---

## Question 12 — Quelle machine Linux cible-t-on en priorité pour la plateforme autonome (système et processeur) ?

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** Du type d'ordinateur ou de serveur Linux sur lequel l'administrateur va installer, démarrer, arrêter, mettre à jour et démontrer toute la plateforme MCA sans utiliser de Mac.
2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - Aujourd'hui, le parcours complet existe uniquement sur Mac Apple Silicon.
   - Sous Linux, il existe plusieurs grandes familles de systèmes (Debian/Ubuntu, Red Hat/Fedora/Rocky, etc.) et deux grandes familles de processeurs (PC/serveurs Intel ou AMD 64 bits, et machines ARM 64 bits comme les machines virtuelles Linux sur Mac Apple Silicon ou certains serveurs).
   - Sans cible précise, l'installation hors ligne ne sait pas quels programmes ni quelles archives d'images préparer, et le plan ne sait pas sur quelle machine Linux la preuve réelle devra être validée.
3. **Quel problème veut-on résoudre ?** Fixer la cible Linux officielle de la preuve de concept pour dimensionner exactement le cache hors ligne, les scripts d'installation Linux et la vérification réelle.
4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **12.1 Debian / Ubuntu LTS sur les deux processeurs courants (Intel/AMD 64 bits et ARM 64 bits)** : fonctionne sur un PC ou serveur Linux standard comme dans une machine virtuelle Linux sur Mac.
   - **12.2 Debian / Ubuntu LTS sur un seul processeur (Intel/AMD 64 bits uniquement, ou ARM 64 bits uniquement)** : cache hors ligne deux fois plus léger, mais une seule famille de machines Linux prise en charge.
   - **12.3 Debian / Ubuntu LTS et famille Red Hat (RHEL / Rocky / Fedora)** : couvre les deux mondes Linux d'entreprise dès le départ, au prix d'une installation hors ligne nettement plus lourde.

### Situation actuelle

La décision 1-C retient une machine Linux autonome complète. `architecture.md` laisse explicitement la distribution et les architectures processeur à préciser.

### Question, et pourquoi c'est à l'utilisateur

Choisir la cible Linux engage le matériel sur lequel MCA sera démontré, la taille des caches hors ligne à préparer et l'effort de maintenance : c'est une décision de périmètre produit.

### Options

**12.1 Debian / Ubuntu LTS sur Intel/AMD 64 bits et ARM 64 bits (Recommandée)**
- *Ce qui se passe* : MCA Go est préparé et documenté pour Ubuntu LTS / Debian (ex. Ubuntu 24.04 LTS, Debian 12/13) sur les deux architectures processeur (`amd64` et `arm64`). Les binaires Go sont compilés pour les deux cibles, et le cache d'images prend en charge l'architecture de la machine Linux visée.
- *Pour les développeurs* : même fonctionnement quel que soit le poste de test ; possibilité de vérifier le parcours Linux directement dans une machine virtuelle Linux ARM sur Mac avant même de disposer d'un serveur PC Linux.
- *Pour l'administrateur* : fonctionne sur la grande majorité des serveurs Linux courants et des machines virtuelles sans gestion de paquets de sécurité propriétaires.
- *Pour les applications qui passent dans la chaîne* : leurs images sont fabriquées pour l'architecture de la machine hôte, sans changement fonctionnel.
- *Coût et réversibilité* : coût faible pour Go (compilation croisée standard) ; ajouter une autre distribution plus tard reste possible sans casser l'existant.

**12.2 Debian / Ubuntu LTS sur une seule architecture (Intel/AMD 64 bits seul, ou ARM 64 bits seul)**
- *Ce qui se passe* : une seule architecture Linux est préparée et vérifiée (à préciser dans ta réponse : `amd64` ou `arm64`).
- *Pour les développeurs* : un seul jeu d'archives hors ligne à tester, mais impossible de valider un parcours PC `amd64` nativement dans une machine virtuelle ARM sur Mac sans émulation lente.
- *Pour l'administrateur* : cache hors ligne plus petit, mais bloqué si le matériel Linux disponible utilise l'autre processeur.
- *Pour les applications qui passent dans la chaîne* : identique sur la cible retenue.
- *Coût et réversibilité* : coût minimal à court terme ; facilement extensible ensuite.

**12.3 Debian / Ubuntu LTS + famille Red Hat (RHEL / Rocky / Fedora)**
- *Ce qui se passe* : l'installation gère deux systèmes de paquets et les règles de sécurité renforcées propres à Red Hat, y compris hors ligne.
- *Pour les développeurs* : deux environnements Linux complets à vérifier à chaque évolution de l'installation.
- *Pour l'administrateur* : compatible d'emblée avec des serveurs Red Hat d'entreprise, mais installation hors ligne plus complexe (paquets système supplémentaires à transporter).
- *Pour les applications qui passent dans la chaîne* : rien ne change.
- *Coût et réversibilité* : surcoût important pour une preuve de concept ; mieux vaut n'ajouter Red Hat que si tu as un serveur RHEL/Rocky réel à servir tout de suite.

### Si l'utilisateur ne décide pas

Le plan d'installation Linux et le cahier des charges du cache hors ligne restent incomplets sur les cibles matérielles à couvrir.

### Décision retenue (utilisateur, 2026-11-22)

**Cible prioritaire Linux `x86_64` (`linux/amd64`) sur Ubuntu 26.04.1 LTS**, validée par inspection directe de la machine cible `miniserver` (Intel Core i7-8700B 6 cœurs / 12 threads, 61 Gio RAM, 93 Gio disque libre, `research.md` §12). La matrice de compilation Go couvre `darwin/arm64` (poste Mac), `linux/arm64` (conteneurs sur Mac Apple Silicon) et `linux/amd64` (poste et conteneurs sur `miniserver`).

### Tâches bloquées, tâches qui peuvent avancer

Bloquées : spécification du parcours Linux autonome (`C-143`) et de la fabrication hors ligne Linux (`C-142`). Peuvent avancer : tout le cadrage commun (contrôleur, console, outils, tests de comparaison).

*Détails techniques pour l'agent* : cibles Go `linux/amd64` et `linux/arm64` (`CGO_ENABLED=0`) ; `research.md` §10 et §12.

---

## Question 13 — Comment héberge-t-on le cluster Kubernetes sur une machine Linux autonome (sans Mac) ?

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** Du moteur qui crée et fait tourner le cluster Kubernetes sur la machine Linux de l'administrateur, afin d'héberger Forgejo, Woodpecker, Argo CD, SonarQube et le contrôleur MCA.
2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - Sur Mac aujourd'hui, l'installation repose sur des outils propres à Apple qui créent des machines virtuelles contenant Kubernetes (`k3s`). Ces outils n'existent pas sous Linux.
   - Sous Linux, il faut une solution capable de démarrer toute seule sans Internet une fois le cache copié, d'arrêter la plateforme puis de la redémarrer en retrouvant toutes les données (dépôts, historique, état), et d'exposer les services web locaux.
3. **Quel problème veut-on résoudre ?** Choisir le socle Kubernetes Linux le plus simple, fiable en démonstration et compatible hors ligne, sans empiler de couches inutiles.
4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **13.1 k3s installé directement sur la machine Linux (sans Docker)** : un seul service léger intégré au système Linux, avec stockage, accès web et import d'images hors ligne déjà prêts.
   - **13.2 kind dans Docker (ou Podman)** : le cluster tourne dans un conteneur sur la machine Linux, pratique pour des essais jetables mais demande Docker en plus et des briques réseau à ajouter.
   - **13.3 k3d (k3s dans Docker)** : permet plusieurs clusters sur un même Linux avec Docker, mais impose une double gestion d'images hors ligne beaucoup plus lourde.

### Situation actuelle

Sur Mac, `kiac` déploie déjà `k3s` à l'intérieur de conteneurs virtuels Apple. Aucun fournisseur Linux n'est encore retenu (`architecture.md` § « Linux autonome et fabrication », `research.md` §12).

### Question, et pourquoi c'est à l'utilisateur

Ce choix détermine les prérequis de la machine Linux (droits administrateur système vs dépendance à Docker), la procédure d'arrêt/redémarrage et la simplicité de la livraison hors ligne : c'est un choix d'architecture et d'exploitation.

### Options

**13.1 k3s directement sur la machine Linux, sans Docker (retenue)**
- *Ce qui se passe* : l'installation met en place un service Linux `k3s` unique à partir de trois fichiers hors ligne (le programme, son script d'installation et l'archive d'images système). Les images de MCA sont chargées directement dans son dossier d'images. Arrêter et redémarrer la plateforme revient à arrêter et redémarrer le service en gardant toutes les données sur disque.
- *Pour les développeurs* : même distribution Kubernetes (`k3s`) que sur le Mac, donc comportement identique des services, du stockage local et des règles réseau.
- *Pour l'administrateur* : aucun besoin d'installer ni maintenir Docker hors ligne ; démarrage rapide ; données persistantes nativement sur la machine Linux. Exige les droits administrateur (`sudo`) une fois à l'installation.
- *Pour les applications qui passent dans la chaîne* : comportement identique à la plateforme Mac actuelle.
- *Coût et réversibilité* : le plus simple à maintenir hors ligne ; réversible avant l'implémentation du module d'installation Linux.

**13.2 kind dans Docker ou Podman**
- *Ce qui se passe* : le cluster tourne dans un conteneur lancé par Docker/Podman à partir d'une image de nœud unique. Il faut aussi installer et livrer hors ligne le contrôleur d'accès réseau (Ingress/LoadBalancer) qui n'est pas inclus.
- *Pour les développeurs* : pratique pour créer et détruire des clusters d'essai jetables.
- *Pour l'administrateur* : impose d'installer et maintenir Docker ou Podman hors ligne en plus de MCA, plus la configuration réseau supplémentaire.
- *Pour les applications qui passent dans la chaîne* : légères différences réseau possibles par rapport à `k3s`.
- *Coût et réversibilité* : surcoût de configuration réseau et de maintenance hors ligne ; réversible avant implémentation.

**13.3 k3d (k3s dans Docker)**
- *Ce qui se passe* : fait tourner `k3s` dans des conteneurs Docker. Pour fonctionner hors ligne, il faut préparer deux étages d'images (trois images Docker sur l'hôte et l'archive d'images internes de `k3s`).
- *Pour les développeurs* : permet plusieurs clusters simultanés sur une seule machine Linux.
- *Pour l'administrateur* : installation hors ligne la plus complexe des trois, avec Docker obligatoire en plus.
- *Pour les applications qui passent dans la chaîne* : identique à `k3s`.
- *Coût et réversibilité* : complexité hors ligne non justifiée pour une plateforme autonome ; réversible avant implémentation.

### Si l'utilisateur ne décide pas

Le parcours d'installation, d'arrêt, de redémarrage et de vérification sous Linux autonome (`C-143`) ne peut pas être spécifié concrètement dans `migration-plan.md`.

### Décision retenue (utilisateur, 2026-11-22)

**13.1 (`k3s` natif Linux, sans Docker).** `k3s` tourne directement en service `systemd` sur `miniserver` (Ubuntu 26.04.1 LTS `x86_64`), avec import d'images hors ligne `linux/amd64` dans `/var/lib/rancher/k3s/agent/images/` ou via `k3s ctr images import`.

### Tâches bloquées, tâches qui peuvent avancer

Bloquées : conception détaillée de l'installation et de la gestion d'état Linux (`C-143`). Peuvent avancer : tout le reste du cadrage (cœur, contrôleur, console, tests de comparaison).

*Détails techniques pour l'agent* : `INSTALL_K3S_SKIP_DOWNLOAD=true`, `/var/lib/rancher/k3s/agent/images/`, `k3s ctr images import`, service `systemd` `k3s` ; sources dans `research.md` §12.

---

## Question 14 — Quel moteur local d'IA utilise-t-on par défaut sous Linux (à la place d'oMLX du Mac) ?

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** Du service local installé sur la machine Linux qui exécute le modèle d'intelligence artificielle chargé de réparer automatiquement le code cassé d'une PR et d'inspecter les écrans de préproduction.
2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - Sur Mac aujourd'hui, MCA utilise `oMLX`, qui repose sur la puce Apple et ne fonctionne pas sous Linux.
   - Les agents d'IA de MCA ont besoin d'un serveur local qui fonctionne sans Internet, gère une grande fenêtre de conversation (sinon les consignes et les outils sont coupés silencieusement) et comprenne correctement les appels d'outils du modèle (lecture/édition de fichiers, commandes, navigateur).
   - Selon le moteur choisi, la machine Linux doit soit posséder une grosse carte graphique dédiée, soit peut aussi tourner en mode mixte carte graphique + mémoire centrale (ou processeur seul pour les essais).
3. **Quel problème veut-on résoudre ?** Choisir le moteur local par défaut fourni et vérifié par l'installation Linux, tout en gardant la possibilité pour l'administrateur de brancher un autre serveur compatible OpenAI s'il en possède déjà un.
4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **14.1 `llama-server` (llama.cpp) par défaut, compatible tout serveur OpenAI** : un seul programme léger sans télémétrie, un seul fichier de modèle, qui marche sur carte graphique NVIDIA/AMD, en mode mixte ou sur processeur seul.
   - **14.2 vLLM par défaut** : performances maximales et appels d'outils les plus stricts, mais exige une carte graphique dédiée assez grande pour tout le modèle et une installation hors ligne lourde.
   - **14.3 Ollama par défaut** : très simple à installer, mais impose des contournements pour éviter la troncature du contexte et présente des limites connues sur le forçage d'appels d'outils.

### Situation actuelle

Sur Mac, `config/mca.env` pointe sur `oMLX` via une adresse compatible OpenAI (`/v1`, modèle Qwen3.5 9B). Les travailleurs d'IA dialoguent déjà uniquement par protocole OpenAI standard (`llm_preflight.py`, `run_repair.py`, `run_ui_agent.py`). Aucun moteur Linux n'est encore choisi (`research.md` §12).

### Question, et pourquoi c'est à l'utilisateur

Ce choix conditionne le matériel Linux nécessaire (GPU obligatoire ou non), la facilité de livraison hors ligne et la fiabilité des réparations par l'IA : c'est un arbitrage matériel, d'exploitation et de qualité.

### Options

**14.1 `llama-server` (`llama.cpp`) par défaut, avec adresse OpenAI librement configurable (Recommandée)**
- *Ce qui se passe* : l'installation Linux déploie un unique binaire `llama-server` et un fichier de modèle local (`.gguf`), sans aucun accès réseau ni télémétrie, avec la taille de contexte et le format de raisonnement réglés explicitement. Si l'administrateur dispose déjà d'un serveur vLLM ou autre compatible OpenAI, il lui suffit d'indiquer son adresse.
- *Pour les développeurs* : les réparations et inspections d'interface fonctionnent sur des machines Linux très variées (poste avec carte graphique moyenne, serveur GPU ou machine virtuelle de test).
- *Pour l'administrateur* : livraison hors ligne la plus simple (un exécutable + un fichier modèle), pas de dépendance Python/CUDA lourde à gérer.
- *Pour les applications qui passent dans la chaîne* : bonne fiabilité des réparations et inspections, avec le même réglage explicite de contexte sur toutes les machines.
- *Coût et réversibilité* : coût le plus faible ; totalement réversible puisqu'MCA ne parle au moteur que via l'interface OpenAI standard.

**14.2 vLLM par défaut**
- *Ce qui se passe* : l'installation Linux embarque un serveur GPU `vLLM` réglé hors ligne, avec parseurs dédiés aux appels d'outils et au raisonnement.
- *Pour les développeurs* : réponses rapides et très bonne fiabilité sur les enchaînements complexes d'outils, y compris si plusieurs agents tournent en parallèle.
- *Pour l'administrateur* : exige une carte graphique NVIDIA ou AMD capable de contenir tout le modèle en mémoire vidéo ; archive hors ligne lourde (environnement Python/CUDA complet) et variables de blocage réseau/télémétrie à maintenir.
- *Pour les applications qui passent dans la chaîne* : excellente qualité de réparation lorsque le matériel GPU est présent ; inutilisable sur une machine Linux sans GPU suffisant.
- *Coût et réversibilité* : coût matériel et d'empaquetage élevé pour une preuve de concept ; réversible via l'interface OpenAI.

**14.3 Ollama par défaut**
- *Ce qui se passe* : l'installation Linux s'appuie sur le service local `Ollama` configuré hors ligne avec une taille de contexte forcée côté service.
- *Pour les développeurs* : prise en main très familière, mais risque plus élevé d'erreurs d'appel d'outils sur certains modèles ou de coupure de contexte si le réglage service est oublié.
- *Pour l'administrateur* : installation rapide, transfert du dossier de modèles hors ligne simple.
- *Pour les applications qui passent dans la chaîne* : fiabilité moindre sur le forçage d'outils par rapport à `llama-server` ou `vLLM`.
- *Coût et réversibilité* : coût faible ; réversible via l'interface OpenAI.

### Si l'utilisateur ne décide pas

Le parcours d'installation Linux autonome (`C-143`) ne sait pas quel moteur d'IA local installer ni quels prérequis matériels vérifier au démarrage.

### Décision retenue (utilisateur, 2026-11-22)

**API externe compatible OpenAI, aucune IA interne sur la machine Linux** (pas de GPU suffisant sur `miniserver`). Aucun moteur LLM local ni fichier modèle n'est installé sur Linux ; les workers IA consomment l'API externe configurée (URL, modèles et clé API par Secret Kubernetes). La `NetworkPolicy` des workers sous Linux autorise la sortie vers l'API configurée tout en maintenant le blocage strict de l'API Kubernetes (`netpol-gate`).

### Tâches bloquées, tâches qui peuvent avancer

Bloquées : prérequis matériels et installation du service IA dans le parcours Linux (`C-143`). Peuvent avancer : tout le reste du cadrage.

*Détails techniques pour l'agent* : `llama-server -m <modele>.gguf --jinja --reasoning-format deepseek --no-context-shift -c 32768` ; `llm_preflight` reste agnostique (HTTP `/v1/models` + `/v1/chat/completions`) ; sources dans `research.md` §12.

---

## Question 15 — Comment fait-on tourner le serveur OpenHands piloté depuis Go (un serveur jetable par tâche ou un serveur partagé permanent) ?

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** De la manière dont le moteur d'agent IA (OpenHands) est démarré et isolé lorsque MCA lance une réparation automatique de code ou une inspection d'interface utilisateur, maintenant que le pilote MCA est écrit en Go (décision 8.2).
2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - Aujourd'hui, chaque réparation de PR ou inspection d'interface démarre dans un conteneur jetable isolé qui n'a accès qu'aux fichiers de cette PR, sans accès au reste du cluster, et qui disparaît dès que la tâche est finie.
   - Comme la version Go pilote OpenHands par son serveur d'API, deux organisations existent : soit un serveur OpenHands jetable qui vit uniquement dans le conteneur isolé de cette tâche, soit un serveur OpenHands permanent partagé entre toutes les tâches de tous les projets.
   - Avec un serveur partagé, deux réparations en parallèle sur deux projets différents risquent de mélanger leurs fichiers, leurs commandes ou leurs navigateurs si l'isolation interne n'est pas parfaitement verrouillée.
3. **Quel problème veut-on résoudre ?** Choisir une organisation simple qui garantit qu'aucune tâche d'IA ne peut polluer un autre projet, ne consomme pas de mémoire inutilement au repos et reste facile à redémarrer en cas de panne.
4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **15.1 Un serveur OpenHands jetable par tâche, dans son conteneur isolé** : démarre uniquement quand une réparation ou une inspection est lancée, ne voit que ce projet, et disparaît à la fin.
   - **15.2 Un serveur OpenHands partagé permanent dans le cluster** : tourne en continu et traite toutes les tâches, ce qui économise quelques secondes de démarrage mais demande de concevoir une isolation interne entre projets.

### Situation actuelle

La décision 8.2 a retenu le pilotage d'OpenHands depuis Go via `openhands-agent-server`, en laissant explicitement ouverte la topologie (éphémère par Job vs service partagé, `design.md` Question 8 et `architecture.md` § « Linux autonome et fabrication »). Les vérifications d'API sont consignées dans `research.md` §12.

### Question, et pourquoi c'est à l'utilisateur

Ce choix engage la sécurité et l'isolation entre projets, la consommation mémoire de la plateforme au repos et la complexité d'exploitation : c'est un arbitrage d'architecture et de sécurité.

### Options

**15.1 Un serveur OpenHands éphémère dédié à chaque tâche, dans le même Job isolé (retenue)**
- *Ce qui se passe* : lorsque le contrôleur lance un Job de réparation ou d'inspection UI, le pilote Go démarre `openhands-agent-server` sur la boucle locale du Job, lui soumet la tâche par API HTTP/WebSocket, récupère le diff ou le rapport et les captures, puis tout le Job est détruit à la fin.
- *Pour les développeurs* : même comportement d'isolation qu'aujourd'hui ; une tâche bloquée ou plantée n'affecte jamais la PR d'un autre développeur.
- *Pour l'administrateur* : zéro mémoire consommée au repos quand aucune réparation ne tourne ; même sécurité réseau qu'aujourd'hui (aucun accès à Kubernetes, aucune exposition réseau du serveur OpenHands hors du Job) ; pas de nouveau service permanent à surveiller ni sauvegarder.
- *Pour les applications qui passent dans la chaîne* : isolation stricte garantie entre deux projets (fichiers, shell, navigateur Playwright et jetons séparés).
- *Coût et réversibilité* : surcoût de quelques secondes de démarrage du serveur local par tâche (négligeable devant le temps du modèle d'IA) ; la plus simple à implémenter et facile à faire évoluer plus tard si besoin.

**15.2 Un serveur OpenHands partagé permanent dans le cluster**
- *Ce qui se passe* : un déploiement permanent héberge `openhands-agent-server` dans le cluster ; les pilotes Go de chaque Job s'y connectent sur le réseau interne pour créer des conversations et lancer des outils.
- *Pour les développeurs* : démarrage légèrement plus rapide d'une tâche (quelques secondes gagnées), mais un plantage du serveur partagé interrompt toutes les tâches d'IA en cours.
- *Pour l'administrateur* : mémoire immobilisée en permanence même sans tâche active ; un service de plus à surveiller, sécuriser (jetons d'API inter-pods, règles réseau) et purger.
- *Pour les applications qui passent dans la chaîne* : risque de fuite d'état, de fichiers temporaires ou de sessions navigateur entre deux projets si l'isolation des espaces de travail et de Playwright n'est pas parfaitement cloisonnée.
- *Coût et réversibilité* : complexité de sécurité et de recette nettement supérieure pour un gain marginal en preuve de concept ; coûteux à défaire une fois les contrats réseau posés.

### Si l'utilisateur ne décide pas

Les contrats détaillés des workers d'IA Go (`C-066`, `C-067`, `C-069`), l'empaquetage de leurs images Go et leur lot dans `migration-plan.md` restent bloqués.

### Décision retenue (utilisateur, 2026-11-22)

**15.1 (serveur OpenHands éphémère dédié à chaque tâche dans son Job isolé).** Le pilote Go démarre `openhands-agent-server` sur la boucle locale `127.0.0.1` du Job avec une clé de session jetable, lui soumet la tâche par API HTTP/WebSocket, récupère les résultats puis le Job est détruit.

### Tâches bloquées, tâches qui peuvent avancer

Bloquées : spécification des workers IA Go (`C-066`, `C-067`, `C-069`) et de leur lot dans `migration-plan.md`. Peuvent avancer : contrôleur, cœur, console, outils et tests de comparaison hors workers IA.

*Détails techniques pour l'agent* : `python -m openhands.agent_server --host 127.0.0.1 --port 8000` dans le même conteneur/pod que le pilote Go (avec `OH_SESSION_API_KEYS_0` jetable), `netpol-gate` conservé en `initContainer`, même `/workspace` et même navigateur Playwright local pour l'UI ; routes vérifiées dans `research.md` §12.

---

## Question 16 — Comment accepter un lot de la version Go : sur quelques fichiers de tests que l'agent peut modifier, ou sur tout le banc, figé, contrat par contrat ?

*Question posée le 2026-11-25 par Claude (Opus 5.5), après la fiabilisation du banc (`check-tests.md` §9).*

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** De la façon dont on accepte, lot après lot, le travail de l'agent qui écrit la version Go de MCA. À la fin d'un lot, un superviseur rejoue les tests de contrat, qui comparent la version Go à la version Python actuelle, puis coche le lot comme reçu. Ces tests sont l'arbitre : ce sont eux qui empêchent une version Go qui se comporte autrement de remplacer un jour la version Python sur la plateforme de démonstration.
2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - **Ce qui fonctionne déjà.** Le banc fiabilisé compare la version Go à la version Python actuelle, refuse un cas qui ne vérifie rien et rend un rapport contrat par contrat. Un outil compare le rapport d'un lot à celui du lot précédent et signale tout cas qui passait et ne passe plus, ou qui a disparu.
   - **Problème A : la réception d'un lot ne joue qu'une petite partie de ses contrats.** Chaque lot s'accepte sur une liste de fichiers, et ces fichiers ne portent que quelques contrats. Des 34 contrats des adresses et du fonctionnement du contrôleur, la réception de son lot n'en joue que 4 ; celle du lot de l'installation n'en joue qu'un. En tout, avant le dernier lot, les réceptions jouent 26 contrats sur 107. Le 23/11, les lots 0 à 8 ont ainsi été reçus, alors que la même version Go, rejouée sur tout le banc fiabilisé, échoue sur 54 contrats, dont la transmission de la clé du modèle d'IA et du jeton du Job aux commandes d'installation d'un projet.
   - **Problème B : l'agent peut modifier les tests qui le jugent.** Le contrôle commun du superviseur accepte, dans un lot Go, des modifications des fichiers ajoutés par ce chantier, tests et sorties attendues compris. 16 des 22 fichiers de tests ont été écrits dans les mêmes commits que le code Go qu'ils jugeaient. Cela arrive dans tout lot où l'agent touche à la fois au code Go et aux tests ; cela n'arrive pas si les tests sont figés pendant le lot.
3. **Quel problème veut-on résoudre ?** Qu'un lot ne soit reçu que si tous ses contrats passent, sur des tests que l'agent n'a pas touchés, et que rien de ce qui passait avant ne casse. Un test réellement faux se corrige à part, prouvé d'abord sur la version Python.
4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **16.1 Tout le banc, figé, contrat par contrat.** À chaque lot, le superviseur rejoue tout le banc. Le lot est reçu si tous ses contrats sont verts, si aucun cas qui passait ne casse ni ne disparaît, et si l'agent n'a touché à aucun test. Un test faux arrête l'agent ; il se corrige dans un commit à part.
   - **16.2 Listes corrigées, tests modifiables mais relus.** La réception reste par fichiers, avec la vraie liste des fichiers de chaque contrat. L'agent peut toujours modifier les tests, et le superviseur relit chaque modification.
   - **16.3 Rien ne change.** Listes et contrôle actuels.

### Situation actuelle

Les commandes de réception des lots Go 1 à 8 (`supervision.md`) désignent des fichiers qui ne prouvent que 26 contrats ; seul le lot 9 rejoue tout le banc. Rejouées telles quelles sur le banc fiabilisé, elles échouent aux lots 2, 3 et 6, et celle du lot 5 cite un fichier qui n'existe pas ; elles passent aux lots 1, 4, 7 et 8. Le contrôle commun 2 accepte les modifications des fichiers ajoutés par MCA-389, donc des tests. Le README du banc interdit déjà de modifier un test ou une sortie attendue dans le commit qui fait passer du code Go, mais aucun contrôle du superviseur ne le vérifie. Détail et preuves : `check-tests.md` §9.1 (points 1 et 7) et §9.4.

### Question, et pourquoi c'est à l'utilisateur

Faut-il recevoir chaque lot Go sur tout le banc, figé, contrat par contrat ? Le choix change les contrôles du plan d'exécution que l'utilisateur a approuvé, la durée de chaque réception et ce que l'agent d'exécution a le droit de faire : c'est un arbitrage d'exploitation du chantier et de fiabilité de la plateforme.

### Options

**16.1 Tout le banc, figé, contrat par contrat (recommandée)**
- *Ce qui se passe* : à la fin d'un lot, le superviseur vérifie que les commits du lot ne touchent aucun fichier du banc (tests, sorties attendues, doublures). Il rejoue tout le banc sur la version Go, une demi-heure environ sur `MacStudio1`. Le lot est reçu si tous ses contrats sont verts dans le rapport et si la comparaison avec le rapport du lot précédent ne montre aucun cas cassé ni retiré. Si l'agent trouve un test faux, il s'arrête et le signale ; la correction se fait dans un commit sans code Go, rejouée trois fois sur la version Python.
- *Pour les développeurs* : l'agent ne peut plus rendre un lot vert en changeant ses tests ; il voit à chaque lot la liste exacte des contrats qui lui restent. Un test faux lui coûte un arrêt et un échange avec le superviseur.
- *Pour l'administrateur* : la version Go n'arrive sur la plateforme qu'avec, pour chaque lot, la preuve que tout ce qui passait passe encore. Une demi-heure de machine par réception au lieu de quelques minutes ; rien de plus à faire de sa part.
- *Pour les applications qui passent dans la chaîne* : un défaut comme la transmission des secrets aux commandes d'installation d'un projet, ou une garde réseau qui dépend encore de Python dans les Jobs, bloque le lot au lieu d'arriver en production.
- *Coût et réversibilité* : réécrire les contrôles de réception de `supervision.md` et les listes de `migration-plan.md` et `test-strategy.md`, sans code. Les lots 0 à 8 sont à recevoir de nouveau sur cette base. Réversible en revenant au texte actuel.

**16.2 Listes corrigées, tests modifiables mais relus**
- *Ce qui se passe* : chaque lot se reçoit sur la vraie liste des fichiers de ses contrats, à tenir à jour à chaque nouveau fichier. L'agent peut modifier tests et sorties attendues ; le superviseur relit chaque modification de test avant de recevoir.
- *Pour les développeurs* : moins d'arrêts. Un test affaibli dans le même commit que le code passe si la relecture le manque, ce qui s'est produit avant le 23/11.
- *Pour l'administrateur* : réceptions plus courtes ; la confiance repose sur la relecture des modifications de tests.
- *Pour les applications qui passent dans la chaîne* : un défaut peut atteindre la production si un test a été affaibli sans que la relecture le voie.
- *Coût et réversibilité* : mettre à jour les listes des quatre documents du ticket, puis à chaque nouveau fichier de tests ; réversible.

**16.3 Rien ne change**
- *Ce qui se passe* : un lot se reçoit sur ses fichiers actuels, qui ne jouent qu'une partie de ses contrats. Les scénarios du contrôleur ne sont joués qu'au dernier lot, et l'agent peut modifier les tests.
- *Pour les développeurs* : aucun changement ; tous les écarts se découvrent au dernier lot.
- *Pour l'administrateur* : les lots intermédiaires reçus prouvent peu ; le tri des contrats en échec se fait à la fin.
- *Pour les applications qui passent dans la chaîne* : le risque reste celui qui a laissé passer les défauts du 23/11.
- *Coût et réversibilité* : aucun.

### Si l'utilisateur ne décide pas

Le plan reste tel qu'il est (16.3). Un prochain lot Go serait reçu sur des listes partielles, avec des tests que l'agent peut modifier : le README du banc lui demande de ne pas le faire, mais aucun contrôle ne le refuse. Les cases « Lots Go 2 à 5 » et « Lots Go 6 et 7 » restent décochées, puisque leurs propres commandes échouent.

### Recommandation

**16.1.** C'est la seule option où « l'agent est encadré par les tests » est vrai à chaque lot et pas seulement au dernier. Elle s'appuie sur des outils qui existent déjà dans le banc : réception stricte, rapport par contrat et comparaison de deux rapports. Son coût est du temps de machine, pas du temps humain.

### Décision retenue (utilisateur, 2026-11-25)

**16.1 (tout le banc, figé, contrat par contrat).** Réponse de l'utilisateur, mot pour mot : « 16. 1 ». Chaque lot Go se reçoit sur tout le banc de contrat, rejoué en réception stricte sur la version Go. Un lot est reçu quand chacun de ses contrats a au moins un cas de comportement réussi et aucun cas en échec, qu'aucun saut n'est inattendu, que la comparaison avec le rapport du lot précédent ne montre aucun cas cassé ni retiré, et que les commits du lot ne touchent ni le banc ni le ticket, où le banc lit la liste des contrats. La preuve différée de `plan.md` §5 permet seulement de passer au lot suivant : le lot n'est reçu qu'une fois ses cas différés verts. Un test faux arrête l'agent ; il se corrige dans un commit sans code Go, prouvé par trois passages consécutifs sur la version Python. Les lots 0 à 8 se reçoivent de nouveau sur cette base ; mesurés sur le banc figé, aucun ne l'est aujourd'hui (fil du même jour). Le report de la décision dans `supervision.md`, `migration-plan.md`, `test-strategy.md`, `test-writing-guide.md` et le README du banc était encore à faire quand elle a été consignée.

*Détails techniques pour l'agent* : gel : `git diff --name-status <SHA de P>..<SHA de L> -- code/tests/contract issues` → vide ; le banc lit son catalogue dans `issues/*/0389/contracts.md` du clone (`conftest.py`, `catalogue()`), et le commit `06eaebf` de la branche a déjà modifié `comments.md` du ticket. Critère par contrat `C` du lot, dans `.local/test-tmp/<L>/rapport-go.json` : `C` absent de `contracts_without_case` et de `contracts_facade_only`, `contracts[C].passed` non vide, `contracts[C].failed` vide hormis les cas différés nommés au fil avec leur lot ; `unexpected_skips == {}` ; `tools/compare_reports.py` → code 0.

### Tâches bloquées, tâches qui peuvent avancer

Bloquées : la reprise des lots Go et leur nouvelle réception ; la mise à jour des listes de fichiers de `supervision.md`, `migration-plan.md`, `test-strategy.md` et `test-writing-guide.md`, dont la forme dépend de l'option. Peuvent avancer : les cas des 30 contrats encore sans preuve de comportement, écrits et reçus sur la version Python (`check-tests.md` §9.5).

*Détails techniques pour l'agent* : pour 16.1, réception d'un lot `L` après le lot `P` : `git diff --name-status <SHA de P>..<SHA de L> -- code/tests/contract` → vide ; `MCA_CONTRACT_TARGET=go MCA_CONTRACT_STRICT=1 MCA_CONTRACT_RUN_ID=<L> .local/venv-tube-migration/bin/python -m pytest -q code/tests/contract` ; dans `.local/test-tmp/<L>/rapport-go.json`, `contracts[C-xxx].failed == []` pour chaque contrat du lot et `unexpected_skips == {}` ; `code/tests/contract/tools/compare_reports.py <rapport de P> <rapport de L>` → code 0. La réception stricte sort encore en 1 tant que les 30 contrats sans preuve existent : ce code n'est pas le critère d'un lot. Contrats prouvés par les fichiers cités aujourd'hui : `test_c020_c029_controller_http_ci.py` C-020, `test_c030_c043_controller_http_admin.py` C-043, `test_c050_c059_controller_runtime.py` C-052 et C-059, `test_c110_c124_platform_and_pod_cli.py` C-124, `test_c090_c101_acceptance_gitops.py` C-091, C-097 et C-100, `test_c130_c138_tools_and_bench.py` C-130 et C-132 ; `test_openhands_api_go.py` (lot 5) et `test_c009_c011_formats_yaml.py` n'existent pas. Mesure : banc `06e3e4d`, rapport `fin4-go`.

---

## Question 17 — Faut-il ouvrir une issue pour le défaut de la version Python sous macOS (EPERM) ?

*Proposition faite au fil le 2026-11-25 (entrées de 03:12 à 04:47). Le défaut et sa mesure sont dans `check-tests.md` §9.1, point 6, et §9.5 F. Le banc l'excuse pour la seule cible python, sur sa signature exacte.*

**Décision (utilisateur, 2026-11-25)**, mot pour mot : « 17. proposition accépté, a mettre dans présent. me donnner le temps nécessair et la complexité (facile ? complqué a faire ?). bien décrire ce nouveau ticket. indiquer que le probleme a deja été suffisement reproduit "Mesuré sur une copie isolée, il échoue 222 fois sur 300, contre 0 sous Linux," et qui faut maintenant concevoir le correctif, pas besoin de re-constater le soucis. »

Le ticket est MCA-403, dans `present/`. Le correctif du Python se fait là, pas dans MCA-389. Il reste à MCA-389, une fois ce correctif sur `main`, à faire avancer la référence du banc et à retirer l'excuse du défaut (`check-tests.md` §9.5 C et F).

---

## Question 18 — Après le ticket, peut-on utiliser l'une ou l'autre version de MCA sur une même plateforme, et comment ?

*Question posée le 2026-11-25 par le superviseur qui a contre-vérifié la section 10 de `check-tests.md`, tranchée le même jour par l'utilisateur.*

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** À la fin du ticket, le dossier de MCA contiendra deux versions : la console et les commandes actuelles, en Python et en Bash, et leurs équivalents en Go. Les deux pilotent la même plateforme : mêmes dépôts, mêmes services, mêmes données.
2. **Quels problèmes, et dans quels cas ?** Plusieurs commandes (état, Pause, vérification) ne savent parler qu'au contrôleur de leur propre version. Le cas se présente quand on installe ou qu'on travaille avec une version, puis qu'on lance une commande de l'autre.
3. **Que veut-on résoudre ?** Savoir ce que « utiliser indifféremment l'une ou l'autre version » promet, donc ce qu'il faut construire et tester.
4. **Réponses proposées.** 18.1 : une version à la fois, un geste bascule tout dans les deux sens, données gardées. 18.2 : mélange libre, l'image Go répondant aussi aux commandes Python. 18.3 : deux plateformes séparées, une par version.

### Décision retenue (utilisateur, 2026-11-25)

Réponse de l'utilisateur, mot pour mot : « 18. NON donc plutot reponse 1 MAIS une fois ce ticket réalisé, j'aurais une console GO et la console actuel en python/bash pour opérer MCA. pas de "geste" ou je ne sais quoi : les 2 consoles et le code derriere ces consoles pour piloter la stack mca sont intergeageable pour faire un processus fonctionnel entier ( 1 test/UAT complet par exemple ... evidement pas la moitié d'un test/UAT). Je dois pouvoir n'utilise que la console GO 3 jourts et si je veux ou que la console python pendant 1 jour ensuite. »

**Ce que la décision fixe.**

- **L'unité est le processus fonctionnel entier.** Une recette de la console, de « Lancer » à « Quitter le test » ; une installation ; une vérification ; un passage en Production ou en Pause ; un arrêt ; un démarrage ; une sauvegarde ; une restauration ; une remise à zéro ; une désinstallation. Un processus commencé avec une version se termine avec elle. Changer de console au milieu d'un test n'est pas promis.
- **Aucun geste entre deux processus.** Ni commande de bascule, ni réglage, ni réparation, ni réinstallation. On ouvre la console de son choix et on lance le processus suivant.
- **Dans les deux sens, autant de fois qu'on veut**, sans perte de données : trois jours avec la console Go, puis un jour avec la console Python, puis de nouveau la console Go.
- L'option 18.1 est retenue pour « une version à la fois » ; son geste de bascule est écarté. Le mélange libre (18.2) et les deux plateformes séparées (18.3) sont écartés.

**Ce que les faits imposent** (relevés dans la référence `4bfb5b11`, le 2026-11-25) :

1. La version Python ne bouge pas (règle du 2026-11-22). Pour lire l'état du contrôleur, poser la Pause, vérifier la plateforme, oublier un projet ou poser une retenue, elle entre dans le conteneur du contrôleur et y lance du Python : 33 appels dans ses scripts et ses outils. Elle ne saurait donc pas piloter un contrôleur qui n'a pas Python.
2. Ses contrôles refusent une plateforme qui fait tourner autre chose que ses propres images. La vérification jouée au début et à la fin des deux recettes complètes MCA MCS exige que le dépôt d'infra, les nœuds, le magasin d'images du Mac, le Deployment du contrôleur et les deux fichiers Python du contrôleur en service correspondent au code du dossier. Les recettes MCA GitOps exigent que les images publiées par le master soient celles du cache du dossier. Le 2026-11-23, deux constructions différentes des mêmes images ont suffi à arrêter un Quick Start à 26 contrôles réussis sur 27 (MCA-402).
3. Conséquence : tant que la version Python est dans le dossier, la plateforme fait tourner, entre deux processus, ce que la version Python déclare, c'est-à-dire ses images, inscrites dans le dépôt d'infra. C'est la seule façon de ne demander aucun geste sans toucher au Python.
4. La version Go s'y adapte, sans rien demander :
   - ses commandes pilotent le contrôleur en service quelle que soit son image : celle de Python pendant la coexistence, celle de Go ensuite ;
   - à l'installation et à l'alignement, elle déclare les images de la version présente dans le dossier ;
   - elle lit et écrit les mêmes fichiers du Mac, les mêmes objets du cluster et les mêmes dépôts, sous les mêmes noms et dans les mêmes formats : la version Python reprend après elle sans rien remarquer, et inversement ;
   - le jour de la suppression, le dossier n'a plus ni Python ni Bash ; la version Go déclare alors ses propres images, par une PR sur le dépôt d'infra (le geste d'administration habituel, `--governance-align`), sans perte de données.
5. Un choix reste ouvert : pendant un test lancé de la console Go, le contrôleur et les agents d'IA de la plateforme sont-ils ceux de Go ou ceux de Python ? C'est la question 21.

**Ce qui se teste.** Le nouveau contrat C-145 (`contracts.md`) : pour chaque processus de la liste fermée, les enchaînements Go puis Python puis Go, et Python puis Go puis Python, sur une même plateforme doublée, sans aucune action entre deux. Après un processus Go, les contrôles de la version Python (vérification, état, état de la gouvernance, statut MCA GitOps) rendent le même verdict qu'après un processus Python. La preuve réelle se fait au lot Go 9.

*Détails techniques pour l'agent* : appels au conteneur du contrôleur : `controller_exec_py` (`bin/acceptance_mca.sh:150`, `bin/mca-init-day0-kiac_mca.sh:4499`), 33 sites relevés dans `bin/` et `code/mca/`, dont `bin/restore.sh:137-164`, qui emprunte l'image du contrôleur. Vérification de l'alignement : `verify_local_images_alignment` (`bin/mca-init-day0-kiac_mca.sh:4008-4051`, appelée par `--verify` à `:6098`), dont `controleur_pod_egal_depot` (`:2452-2463`). Recettes MCA GitOps : `check_images_alignment` (`code/mca/acceptance/gitops_images.py`). Le dépôt d'infra est la source du Deployment : application `mca-governance`, `selfHeal: true` (`code/gitops/infra-gitops/argocd-apps/templates/governance-app.yaml`). Recettes et commandes : `code/mca/console/scenarios/*.toml`. Constat d'MCA-402 : `issue.md` d'MCA-402, Contexte.

### Tâches bloquées, tâches qui peuvent avancer

Bloqués par la question 21 : les cas de prise et de remise du contrôleur pendant un test Go. Peuvent avancer : le reste de C-145, le pilotage par les commandes Go du contrôleur Python, les noms et formats partagés.

---

## Question 19 — Quels outils de banc acceptez-vous de perdre le jour de la suppression ?

*Question posée le 2026-11-25, remplacée le même jour.*

Réponse de l'utilisateur, mot pour mot : « 19. pas sufisemenet clair, je ne peux pas me prononcer : fait un arbitrage bien expliquer et précis pour que je puisse prendre une décision ... j'ai aussi l'impression qu'il y a plusieurs questions en 1 ici ! »

La question mêlait quatre sujets. Deux se déduisent du but du ticket et ne se demandent pas. Les deux autres deviennent les questions 22 et 23.

- **Retenu sans question : le changement de démonstration sur un même Mac** (`bin/switch_mca.sh mcs|lan`, MCA-402). L'utilisateur l'a demandé le 2026-11-23 pour préparer ses démonstrations sans refaire les gestes à la main. Il sert directement les missions de MCA : il est porté (C-150).
- **Disparaissent avec ce qu'ils servent, sans question :** les contrôles du code Python et Bash (`code/tests/`, ligne « contrôles un par un » du catalogue) et la documentation de l'API d'écran Textual (C-080). Ils ne testent ou ne décrivent que du code qui n'existera plus. La version Go a ses propres contrôles : `mca-check` et `go test` (exigence du 2026-11-23 09:13, C-136, C-144).
- **Question 22** : la campagne de test d'interface du banc `clone-mca62`.
- **Question 23** : les trois outils que seuls les agents lancent.

---

## Question 20 — Avant de clore le ticket, faut-il faire tourner pour de vrai, sur un Mac, une plateforme installée et utilisée avec la seule version Go ?

*Question posée le 2026-11-25, mise en attente par l'utilisateur (« 20. Dépend du 19, a arbitrer ensuite »), reposée réduite le même jour : les démonstrations en sortent avec la partie « Tests » (décision 24), et la preuve sur `miniserver` n'existe plus (décision 26).*

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** À la fin du ticket, la version Go saura installer MCA sur un Mac, puis l'exploiter : vérifier, mettre en Production, traiter les PR, mettre en Pause, arrêter, démarrer, sauvegarder, restaurer, mettre à jour, désinstaller. La question est de savoir si on le fait une fois pour de vrai, dans un dossier sans aucun fichier Python ni Bash de MCA.
2. **Quels problèmes, et dans quels cas ?**
   - **Ce qui fonctionne déjà dans le plan.** Un banc compare les deux versions sur des services simulés. Deux tâches d'IA réelles se jouent au lot 5. Une partie du parcours Linux se joue en conteneur. Sur votre plateforme habituelle, les deux consoles alternent en réel.
   - **Problème A : le contrôleur et les agents Go n'exploitent jamais une vraie plateforme.** Tant que la version Python est dans le dossier, votre plateforme garde le contrôleur et les agents Python, même quand vous utilisez la console Go. Le moteur Go, celui qui suit les PR, fusionne et met en production, n'est donc vu au travail que sur des simulations, et peut-être en conteneur.
   - **Problème B : l'installation Go n'est jamais jouée en entier.** Un défaut d'installation, de réseau du Mac ou de droits ne se voit pas sur des services simulés.
   - **Cas concernés.** Le jour où vous supprimerez le Python, ou une première installation avec la seule version Go. L'usage d'ici là n'est pas touché.
3. **Que veut-on résoudre ?** Savoir si, à la clôture, la version Go a déjà fait vivre une plateforme, ou si cela reste à découvrir plus tard.
4. **Réponses proposées.**
   - **20.1 Un cycle de vie complet** : installer, vérifier, passer en Production, mener une PR de `demo-app` jusqu'à la mise en production, Pause, arrêt, démarrage, sauvegarde et restauration, mise à jour par le dépôt d'infra, désinstallation.
   - **20.2 Un cycle court** : installer, vérifier, arrêter, démarrer, désinstaller, sans PR.
   - **20.3 Aucune plateforme entièrement Go** : le plan reste tel quel.

### Situation actuelle

Le plan prévoit en réel les deux tâches d'IA du lot 5, l'alternance des deux consoles sur la plateforme du banc au lot 9 et le parcours Linux en conteneur, limité à ce qui s'y joue. Aucune plateforme entièrement Go n'est prévue. Deux plateformes d'un même Mac ne tournent pas ensemble : l'essai demande d'arrêter la plateforme habituelle de ce Mac le temps de l'essai, sans y toucher.

### Question, et pourquoi c'est à l'utilisateur

C'est le niveau de preuve exigé pour clore, donc le risque accepté le jour de la suppression, contre du temps de machine et quelques gestes de l'utilisateur.

### Options

**20.1 Un cycle de vie complet (recommandée)**
- *Ce qui se passe* : dans un dossier à part, sans Python ni Bash de MCA, la version Go installe une plateforme d'essai, la fait vivre, puis la désinstalle. La plateforme habituelle du Mac est arrêtée avant et redémarrée après.
- *Pour les développeurs* : une PR de `demo-app` suit toute la chaîne avec le contrôleur Go ; commentaires, étiquettes et verdicts se comparent à ceux de la version Python.
- *Pour l'administrateur* : une journée environ, dont 1 à 3 h d'installation ; la plateforme habituelle de ce Mac est indisponible pendant l'essai. Deux gestes lui reviennent : le mot de passe du Mac pour les noms locaux, et le jeton Woodpecker de la finalisation. La place disque nécessaire se mesure avant de commencer.
- *Pour les applications qui passent dans la chaîne* : `demo-app` est construite, testée, préproduite et mise en production par la version Go, sur la plateforme d'essai seulement.
- *Coût et réversibilité* : une session d'agent et le temps machine. Réversible : la plateforme d'essai est désinstallée.

**20.2 Un cycle court**
- *Ce qui se passe* : mêmes précautions, sans PR, ni sauvegarde, ni mise à jour.
- *Pour les développeurs* : rien n'est prouvé de la chaîne.
- *Pour l'administrateur* : une demi-journée environ, mêmes gestes.
- *Pour les applications qui passent dans la chaîne* : aucune ne passe par le moteur Go.
- *Coût et réversibilité* : moitié moindre. Réversible de même ; 20.1 reste possible ensuite.

**20.3 Aucune plateforme entièrement Go**
- *Ce qui se passe* : rien ne s'ajoute.
- *Pour les développeurs* : rien.
- *Pour l'administrateur* : aucun geste ; la première vraie plateforme Go sera celle du jour de la suppression.
- *Pour les applications qui passent dans la chaîne* : leur premier passage par le moteur Go se fera ce jour-là.
- *Coût et réversibilité* : rien. Réversible : l'essai peut se faire plus tard, par exemple dans MCA-404.

### Si l'utilisateur ne décide pas

Le plan garde 20.3. Le ticket peut se clore, et le bilan écrit que la version Go n'a jamais exploité une vraie plateforme.

### Recommandation

**20.1.** Sans les démonstrations et sans `miniserver`, c'est la seule preuve que la version Go fait vivre MCA. 20.2 laisse de côté ce que fait MCA : traiter une PR jusqu'à la production.

### Tâches bloquées, tâches qui peuvent avancer

Bloquée : la dernière preuve réelle, après Go 9. Peuvent avancer, si vous les lancez : B0, T1 à T8 et Go 0 à Go 9. Le Mac de l'essai se choisit au moment de le faire.

### Décision retenue (utilisateur, 2026-11-25)

Mot pour mot : « 20. 1 ». L'option 20.1 est retenue : un cycle de vie complet d'une plateforme entièrement Go, après Go 9 (`plan.md` §6, lot Go 10). Le Mac et le dossier se désignent au lancement.

*Détails techniques pour l'agent* : deux plateformes d'un Mac, même port 30080, mêmes noms `.local`, même magasin d'images (`bin/switch_mca.sh`, en-tête) ; durée d'installation, `code/mca/console/plateforme.py` (`installer`, « 1 à 3 h ») ; dossier à part, `--init-clone --cache-from` ; images Go et manifestes, C-147 et C-148 ; copie sans Python ni Bash, C-146 ; le risque est R-31.

---

## Question 21 — Pendant que les deux versions coexistent, quand vous lancez un test avec la console Go, qui fait le travail dans la plateforme : le contrôleur et les agents d'IA de Go, ou ceux de Python ?

*Question posée le 2026-11-25, à la suite de la décision 18.*

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** Un test MCA MCS fait travailler deux parties. Sur le Mac, la console et ses commandes : démarrer, remettre à zéro, accélérer les délais, ajouter le projet de démonstration, quitter le test. Dans la plateforme, le contrôleur, qui suit les PR, lance les pipelines, appelle l'IA, fusionne et met en production, et les agents d'IA, qui réparent le code et inspectent l'interface. Ces deux parties existent en Python aujourd'hui et existeront en Go.
2. **Quels problèmes, et dans quels cas ?**
   - **Ce qui fonctionne déjà.** La plateforme fait tourner le contrôleur et les agents Python. La console Python vérifie, au début et à la fin d'une recette MCA MCS complète, que ce sont bien les siens.
   - **Problème A : la console Python bloquée.** Si la version Go laissait son contrôleur en place après un test, le test suivant lancé de la console Python s'arrêterait à sa vérification (« alignement des images »). Comme la version Python ne bouge pas et que vous ne voulez aucun geste, la plateforme fait tourner la version Python entre deux tests (décision 18).
   - **Problème B : le contrôleur Go jamais exercé.** Si, pendant un test lancé de la console Go, le contrôleur et les agents restent ceux de Python, vos tests Go n'exercent jamais le contrôleur ni les agents Go, c'est-à-dire la moitié du code de MCA. Un défaut ne se verrait alors que sur une plateforme entièrement Go, ou le jour de la suppression.
   - **Cas concernés.** Tous les tests MCA MCS lancés de la console Go : recette complète, recette d'interface, versions rapides, démonstration publique. Les démonstrations MCA GitOps ne le sont pas : elles prouvent que les deux plateformes appliquent ce que déclare leur dépôt d'infra, donc le contrôleur y reste celui que ce dépôt déclare, celui de Python pendant la coexistence.
3. **Que veut-on résoudre ?** Décider ce que vous voyez travailler quand vous lancez un test de la console Go, sans jamais gêner la console Python.
4. **Réponses proposées.**
   - **21.1 La version Go entière, le temps du test.** Au début du test, quand le contrôleur redémarre déjà pour raccourcir les délais (5 à 40 s), la console Go met en place le contrôleur et les agents Go, sur les mêmes données. À la fin, quand les délais redeviennent normaux, la plateforme revient d'elle-même au contrôleur et aux agents Python. Vous voyez les PR, les commentaires, les réparations et les mises en production faits par le code Go, sur votre plateforme habituelle.
   - **21.2 La console et les commandes Go seulement.** La plateforme garde le contrôleur et les agents Python jusqu'au jour de la suppression. Le contrôleur et les agents Go sont prouvés ailleurs : sur le banc de tests, sur le serveur Linux et sur une plateforme du Mac installée par la seule version Go (question 20).

### Situation actuelle

Les recettes MCA MCS qui accélèrent les délais (recette complète, recette avec interface et sa version rapide) redémarrent déjà le contrôleur au début et à la fin. À l'accélération, la réparation automatique d'Argo CD est suspendue (dérogation « tempo »), le Deployment est modifié, puis le contrôleur redémarre. À la fin du test, les délais d'origine sont remis et la réparation automatique est rétablie : Argo CD remet alors ce que déclare le dépôt d'infra. La démonstration publique modifie de même le Deployment à l'ajout de son projet et le rétablit à son retrait. Ces recettes commencent par une remise à zéro, ou par le retrait du projet pour la démonstration publique, qui met fin à un test resté en cours. La recette rapide d'interface ne touche pas au contrôleur.

### Question, et pourquoi c'est à l'utilisateur

Le choix fixe ce que prouve votre usage quotidien de la console Go et ajoute, ou non, un mécanisme qui n'existe que pendant la coexistence. C'est un arbitrage de périmètre, d'architecture et de fiabilité des démonstrations.

### Options

**21.1 La version Go entière, le temps du test**
- *Ce qui se passe* : au début du test, au moment où le contrôleur redémarre déjà, la console Go fait tourner le contrôleur et les agents Go sur les mêmes données. À la fin du test, Argo CD remet le contrôleur et les agents que déclare le dépôt d'infra, ceux de Python. Si le test est coupé (Mac éteint, console fermée), le test suivant, lancé de l'une ou l'autre console, commence par sa propre remise à zéro, qui termine le test coupé et rend aussi le contrôleur Python ; les tests le prouvent dans les deux sens. Pendant la coexistence, l'image Go du contrôleur contient un interpréteur Python, sans aucun code de MCA, pour que les commandes de la console Python fonctionnent si elles trouvent le contrôleur Go après un test coupé. Il disparaît avec la version Python.
- *Pour les développeurs* : pendant un test Go, les PR du projet de démonstration sont traitées par le contrôleur Go, avec les mêmes commentaires, étiquettes et verdicts ; toute différence est un défaut de la version Go, visible aussitôt.
- *Pour l'administrateur* : rien à faire. Le début et la fin d'un test ne durent pas plus longtemps. Après chaque construction des images Go, leur premier chargement dans les nœuds prend une à deux minutes, une fois. Pendant le test, l'état de la gouvernance dit ÉCART, comme aujourd'hui en tempo rapide.
- *Pour les applications qui passent dans la chaîne* : le temps du test, le contrôleur Go surveille aussi `demo-app` en production ; un défaut Go peut l'affecter le temps du test, sur une plateforme de démonstration.
- *Coût et réversibilité* : une session Go pour la prise et la remise, une session de tests (cas normal, refus, test coupé dans les deux sens), une preuve réelle sur le Mac. Réversible : retirer la prise ramène à 21.2.

**21.2 La console et les commandes Go seulement (recommandée)**
- *Ce qui se passe* : la console et les commandes Go pilotent le contrôleur et les agents Python de la plateforme ; rien ne change dans le cluster pendant le test. Le contrôleur et les agents Go ne travaillent que sur des plateformes entièrement Go : le banc de tests, le serveur Linux (lot 8), une plateforme du Mac installée par la seule version Go (question 20) et, après la suppression, partout.
- *Pour les développeurs* : pendant les tests, mêmes PR, commentaires et verdicts qu'aujourd'hui, ceux du contrôleur Python.
- *Pour l'administrateur* : rien à faire, aucune transition, aucun risque de trouver le contrôleur Go en ouvrant la console Python. Pour voir le contrôleur Go travailler sur un Mac, il faut une plateforme entièrement Go (question 20).
- *Pour les applications qui passent dans la chaîne* : aucun changement pendant la coexistence.
- *Coût et réversibilité* : rien de plus que ce que la décision 18 impose déjà. 21.1 peut s'ajouter plus tard, sans rien refaire.

### Si l'utilisateur ne décide pas

Le plan applique 21.2 : rien de plus n'est construit et les cas de prise et de remise ne sont pas écrits. Le contrôleur et les agents Go ne travaillent pas sur votre plateforme habituelle avant la suppression.

### Recommandation

**21.2.** Le minimum d'abord (`PROJECT_RULES.md` §1, règle 6) : aucun mécanisme qui n'existerait que pendant la coexistence, aucun risque pour la console Python. La plateforme entièrement Go doit de toute façon être prouvée avant la suppression (question 20). Choisissez 21.1 si vous voulez voir, sur votre plateforme habituelle, le contrôleur et les agents Go au travail à chaque test lancé de la console Go.

### Tâches bloquées, tâches qui peuvent avancer

Bloqués : avec 21.1 seulement, la prise et la remise du contrôleur, leurs cas et leur preuve réelle. Peuvent avancer : tout le reste, dont le pilotage du contrôleur Python par les commandes Go, nécessaire dans les deux options.

### Réponse reçue (utilisateur, 2026-11-25), en attente de confirmation

Mot pour mot : « 21.  dans la console, dans le menu principale, il y a une partie tests. Cette partie test est exclue maintenant de ce ticket. » Cette réponse contredit le but écrit du ticket et la décision 18. Elle n'est donc pas appliquée tant que l'utilisateur ne l'a pas confirmée (`AGENTS.md`, règle n° 3) : c'est la question 24. Si elle est confirmée, la question 21 devient sans objet, puisque la console Go ne lance plus aucun test.

**Close le 2026-11-25** : l'exclusion est confirmée (question 24). La question 21 est sans objet.

*Détails techniques pour l'agent* : accélération : `accel_apply` et `accelerer_off` (`bin/acceptance_mca.sh:292-364`), dérogation (`bin/mca-init-day0-kiac_mca.sh:3266-3299`) ; démonstration publique : `public_ui_runner_preparer` (`bin/acceptance_mca.sh:575-586`) ; remise à zéro en tête des recettes MCA MCS : `remise-a-zero-recette` dans `code/mca/console/scenarios/quick_start*.toml` ; application `mca-governance` : `selfHeal: true`, `ignoreDifferences` limité à `restartedAt` et au `suspend` de Renovate. Avec 21.1 : pendant le test, image et variables `MCA_IMAGE_REPAIR_NODE`, `MCA_IMAGE_UI_RUNNER` du Deployment remplacées sous la même dérogation que le tempo, valeurs d'origine mémorisées avec celles du tempo, images Go chargées dans les nœuds avant ; reprise de `state.json` dans les deux sens : C-141.

---

## Question 22 — Faut-il pouvoir rejouer, avec la version Go seule, la campagne de test d'interface du banc `clone-mca62` ?

*Question posée le 2026-11-25, issue de la question 19.*

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** Les 18 et 19 novembre, la phase 2 de MCA (tests d'interface par Playwright et inspection par l'IA, MCA-62) a été prouvée par une campagne en conditions réelles, sur une troisième plateforme jetable nommée `clone-mca62`. La campagne ouvre des PR « humaines » préparées sur le projet `demo-ui` : parcours normal, double soumission, cinq inspections, inspection incomplète. Elle publie puis retire le contrat de `demo-ui` par des PR sur le dépôt d'infra, raccourcit puis rétablit le délai de l'agent d'interface. Trois commandes du kit de recette la pilotent : `ui-activate-ci`, `ui-candidate` et `ui-governance`. Elles refusent de s'exécuter ailleurs que sur `clone-mca62`. Le plan de recette utilisateur en décrit le déroulé (« Campagne CI d'interface »).
2. **Quels problèmes, et dans quels cas ?**
   - **Ce qui reste porté dans tous les cas.** La fonction elle-même : tests d'interface dans la chaîne, inspection par l'IA, réparation par l'IA d'un défaut d'interface. Et vos démonstrations d'interface : la recette rapide d'interface, la recette MCA MCS + interface et sa version rapide.
   - **Ce qui disparaît sans version Go.** La possibilité de rejouer cette campagne après la suppression du Python et du Bash. Ses trois commandes, deux scripts Bash et un fichier Ruby ne servent qu'à elle.
   - **Quand cela gêne.** Seulement si vous voulez rejouer un jour cette campagne de preuve, par exemple après une évolution profonde des tests d'interface. Elle n'a été jouée qu'une fois.
3. **Que veut-on résoudre ?** Fermer la liste de ce que la version Go doit savoir faire.
4. **Réponses proposées.**
   - **22.1 Ne pas la porter** : la campagne reste jouable avec la version Python jusqu'à la suppression ; ses scripts partent ensuite dans `legacy/`, et le plan de recette dit qu'elle n'existe plus.
   - **22.2 La porter** : les trois commandes et leur garde passent en Go, avec leurs tests ; la campagne se rejoue telle quelle avec la version Go.

### Situation actuelle

Les trois commandes sont dans `bin/acceptance_mca.sh`, avec leur garde de plateforme. Leur logique est dans `ui_bench.sh` (89 lignes), `ui_governance.sh` (154 lignes) et `ui_timeout.rb` (39 lignes). La version Go a déjà les deux outils internes qu'elles appellent (C-097 et C-100, verts sur Go au banc du 2026-11-25), mais aucune des trois commandes. MCA-62 est close depuis le 2026-11-19.

### Question, et pourquoi c'est à l'utilisateur

C'est le périmètre de ce que la suppression peut retirer.

### Options

**22.1 Ne pas la porter (recommandée)**
- *Ce qui se passe* : rien de plus à construire. Le jour de la suppression, les trois commandes et leurs scripts vont dans `legacy/` ; le chapitre du plan de recette est retiré.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : une campagne de preuve de moins après la suppression ; les démonstrations d'interface restent.
- *Pour les applications qui passent dans la chaîne* : rien ne change ; la fonction d'interface reste prouvée par le banc (C-033 à C-036, C-066 à C-068, C-097 à C-101).
- *Coût et réversibilité* : nul. Réversible : la campagne peut se porter plus tard.

**22.2 La porter**
- *Ce qui se passe* : les trois commandes, leur garde et leurs relectures de la gouvernance passent en Go ; la campagne se rejoue avec la version Go.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : la campagne reste disponible ; la rejouer exige une troisième plateforme sur le Mac, environ une demi-journée.
- *Pour les applications qui passent dans la chaîne* : rien ne change.
- *Coût et réversibilité* : environ deux sessions (code et tests), plus une preuve réelle si vous la voulez ; réversible.

### Si l'utilisateur ne décide pas

Le plan applique 22.1 : rien n'est porté, la campagne disparaît le jour de la suppression.

### Recommandation

**22.1.** La campagne a prouvé une fois une fonction qui, elle, reste portée et testée ; la rejouer relève des outils de développement (`AGENTS.md`, règle n° 4).

### Tâches bloquées, tâches qui peuvent avancer

Bloqués : avec 22.2 seulement, les cas des trois commandes. Peuvent avancer : tout le reste.

*Détails techniques pour l'agent* : `bin/acceptance_mca.sh:59-61` (usage), `:80-112` (garde `clone-mca62`), `:1772-1777` (aiguillage) ; `code/mca/acceptance/ui_bench.sh`, `ui_governance.sh`, `ui_timeout.rb` ; `docs/testing/acceptance/user-acceptance-plan.md`, « Campagne CI d'interface » ; `docs/manuals/commands/all-commands.md` §6.1 ; `ui_candidate.py` sert aussi la recette rapide d'interface (`ui_quickstart.py:24`) et reste donc porté (C-097).

### Réponse reçue (utilisateur, 2026-11-25)

Mot pour mot : « 22. cf en lien avec 21 ? ». Oui, la question 22 est liée à la question 21. La campagne `clone-mca62` est une campagne de test, jouée par le kit de recette. Si l'exclusion de la partie « Tests » est confirmée (question 24), elle sort du ticket avec le reste, sans autre question : elle n'est pas portée, comme en 22.1. `ui_candidate.py` sort alors aussi, puisque la recette rapide d'interface qu'il sert est un test.

**Close le 2026-11-25** : l'exclusion est confirmée (question 24). La campagne n'est pas portée (`tests-perimeter.md`).

---

## Question 23 — Faut-il refaire en Go les trois outils que seuls les agents lancent ?

*Question posée le 2026-11-25, issue de la question 19.*

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** Trois petits outils Bash aident les agents d'IA qui développent MCA. Vous ne les lancez jamais.
   - **Les fonctions de l'agent de recette** (`outils_agent.sh`, 28 lignes) : ouvrir une PR comme le ferait un développeur, attendre qu'elle soit fusionnée ou escaladée, attendre une mise en production, tenir un journal horodaté. Elles servent à la recette que l'agent joue avant la vôtre (plan de recette de l'agent, campagnes d'octobre).
   - **Le scénario de gouvernance de l'agent** (`governance_scenario.sh`, 117 lignes) : sur les deux plateformes d'essai d'un Mac, vérifier, prouver, prouver la protection, changer de master, prouver, revenir, prouver. Dernier usage relevé : le 2026-11-03 (MCA-310).
   - **Le contrôle de banc** (`bench_check.sh`, 123 lignes) : avant un lot, comparer en lecture seule l'état réel du banc (machine, branche, cache, reçu, plateforme, webhooks, gouvernance) à ce que le lot suppose. Dernier usage relevé : le 2026-11-05 (MCA-361, MCA-354).
2. **Quels problèmes, et dans quels cas ?**
   - **Ce qui fonctionne déjà.** Chacun a un remplaçant parmi les commandes portées : la recette MCA GitOps de la console joue les mêmes sept étapes que le scénario (`recette quick-start-gitops --fil --repondre-oui`, que la procédure du cycle court emploie déjà) ; l'état de la plateforme, le diagnostic, l'état de la gouvernance et `git` couvrent l'essentiel du contrôle de banc ; les fonctions de l'agent sont quelques appels à `git` et à l'API de Forgejo.
   - **Ce qui disparaît sans version Go.** Ces trois raccourcis. Les agents emploient alors les commandes ci-dessus, ou écrivent l'appel dont ils ont besoin.
   - **Quand cela gêne.** Seulement un agent, pendant une campagne ou avant un lot de banc ; jamais vous, jamais une démonstration.
3. **Que veut-on résoudre ?** Fermer la liste de ce que la version Go doit savoir faire.
4. **Réponses proposées.**
   - **23.1 N'en porter aucun.**
   - **23.2 Porter les trois.**
   - **23.3 Porter seulement les fonctions de l'agent de recette**, les deux autres ayant un remplaçant direct.

### Situation actuelle

Les trois outils sont documentés comme outils de développement dans `docs/manuals/commands/all-commands.md` (§6.3 et §7). La version Go n'en a aucun équivalent.

### Question, et pourquoi c'est à l'utilisateur

C'est le périmètre de ce que la suppression peut retirer ; la règle n° 4 d'`AGENTS.md` dit que nos outils de développement ne sont pas le produit, mais le manuel les liste.

### Options

**23.1 N'en porter aucun (recommandée)**
- *Ce qui se passe* : le jour de la suppression, les trois outils vont dans `legacy/`. Le plan de recette de l'agent et la procédure du cycle court indiquent les commandes qui les remplacent.
- *Pour les développeurs* : rien ne change ; les agents emploient les commandes portées.
- *Pour l'administrateur* : rien ne change.
- *Pour les applications qui passent dans la chaîne* : rien ne change.
- *Coût et réversibilité* : nul ; chaque outil peut se porter plus tard.

**23.2 Porter les trois**
- *Ce qui se passe* : trois sous-commandes Go de plus, avec leurs tests.
- *Pour les développeurs* : les agents gardent leurs raccourcis.
- *Pour l'administrateur* : rien ne change.
- *Pour les applications qui passent dans la chaîne* : rien ne change.
- *Coût et réversibilité* : environ une session de code et une de tests ; réversible.

**23.3 Porter seulement les fonctions de l'agent de recette**
- *Ce qui se passe* : une sous-commande Go de plus ; le scénario et le contrôle de banc vont dans `legacy/`.
- *Pour les développeurs* : l'agent de recette garde ses fonctions.
- *Pour l'administrateur* : rien ne change.
- *Pour les applications qui passent dans la chaîne* : rien ne change.
- *Coût et réversibilité* : moins d'une session ; réversible.

### Si l'utilisateur ne décide pas

Le plan applique 23.1.

### Recommandation

**23.1.** Les trois outils ne servent que les agents (`AGENTS.md`, règle n° 4) et chacun a un remplaçant parmi les commandes portées.

### Tâches bloquées, tâches qui peuvent avancer

Bloqués : avec 23.2 ou 23.3 seulement, les cas des outils portés. Peuvent avancer : tout le reste.

*Détails techniques pour l'agent* : `code/mca/acceptance/outils_agent.sh` (catalogue : `outils-agent`, non lançable, `code/mca/console/catalogue.py:23`) ; `docs/testing/acceptance/agent-acceptance-plan.md` §2 et §7 ; `code/mca/tools/governance_scenario.sh`, appelé par `code/tests/test_governance_verify.sh:506` ; `code/mca/tools/bench_check.sh`, contrôlé par `code/tests/test_bench_check.sh` ; `.claude/skills/controller-short-cycle/SKILL.md`, étape 6.

### Réponse reçue (utilisateur, 2026-11-25)

Mot pour mot : « 23. cf en lien avec 21 ? ». Oui, la question 23 est liée à la question 21. Les trois outils ne servent qu'aux tests joués par les agents : la recette de l'agent, le scénario de gouvernance, qui double la recette MCA GitOps, et le contrôle du banc d'essai avant un lot. Si l'exclusion est confirmée (question 24), ils sortent du ticket sans autre question, comme en 23.1.

**Close le 2026-11-25** : l'exclusion est confirmée (question 24). Aucun des trois outils n'est porté (`tests-perimeter.md`).

---

## Question 24 — Confirmez-vous que la partie « Tests » de la console sort de ce ticket, sachant que la version Python ne pourra alors pas être supprimée à la fin du ticket ?

*Question posée le 2026-11-25, à la suite de la réponse à la question 21. C'est une demande de confirmation : la réponse contredit deux consignes antérieures (`AGENTS.md`, règle n° 3).*

Les trois consignes, mot pour mot :

- But du ticket, 2026-11-25 07:17 (`issue.md`, Contexte) : « le but est de pouvoir supprimer, du jour au lendemain, quand je le souhaite, le code existant python/bash ecrit pour MCA ET que le code go puisse le remplacer, et donc convrir le meme périmetre avec a minima la meme efficacité pour servir les missions du projet MCA ».
- Décision 18, 2026-11-25 : « les 2 consoles et le code derriere ces consoles pour piloter la stack mca sont intergeageable pour faire un processus fonctionnel entier ( 1 test/UAT complet par exemple ... evidement pas la moitié d'un test/UAT) ».
- Réponse à la question 21, 2026-11-25 : « dans la console, dans le menu principale, il y a une partie tests. Cette partie test est exclue maintenant de ce ticket. »

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** L'accueil de la console a une entrée « Tests — Quick Start et scénarios de recette ». Elle ouvre la page qui lance les onze démonstrations et recettes rapides : MCA MCS, MCA MCS + interface, MCA GitOps sur un Mac et sur deux Mac, la démonstration publique, la recette rapide d'interface. La même page lance les scénarios du plan de recette (installation, intégration continue, déploiement, sécurité). Deux entrées de l'accueil ne servent qu'aux tests : « Quitter le test » et « Remettre les tests à zéro ». Derrière, le kit de recette fournit les commandes que seuls les tests emploient : tempo rapide, pannes simulées, banc MCA GitOps, deux Mac en réseau local, démonstration publique, campagne `clone-mca62`.
2. **Quels problèmes, et dans quels cas ?**
   - **Problème A : le but de suppression.** Les tests de la version Python parlent au contrôleur Python : ils entrent dans son conteneur et y lancent du Python (décision 18, fait 1). Tant que les tests restent en Python, la version Python doit donc rester entière, contrôleur compris. Avec l'exclusion, la suppression complète du Python et du Bash « du jour au lendemain » ne sera plus possible à la fin de ce ticket : elle attendra que les tests soient portés en Go.
   - **Problème B : l'exemple de la décision 18.** Son exemple de processus entier est un test complet. Avec l'exclusion, l'interchangeabilité des deux consoles porte sur tous les autres processus : installation, vérification, Production et Pause, arrêt et démarrage, sauvegarde et restauration, ajout et retrait d'un projet, désinstallation. Un test, lui, se joue seulement avec la console Python.
   - **Ce qui ne change pas.** Le contrôleur, les agents d'IA, les services de la plateforme, l'installation, les états de la plateforme et le parcours Linux restent dans le ticket.
3. **Que veut-on résoudre ?** Savoir si le ticket se réduit à tout ce qui n'est pas un test, avec une suppression du Python différée, ou s'il garde les tests, comme le plan le prévoit aujourd'hui.
4. **Réponses proposées.**
   - **24.1 Confirmer l'exclusion.** À la fin du ticket, la console Go a tout sauf la page « Tests » et ses deux entrées. Vous opérez MCA avec l'une ou l'autre console. Les démonstrations et recettes se jouent avec la console Python. Le Python et le Bash ne se suppriment qu'après le portage des tests, dans un autre ticket : il ne sera créé que sur votre accord, aucun ne l'est aujourd'hui.
   - **24.2 Garder les tests dans le ticket.** Le plan reste tel quel, et les questions 21 à 23 se reposent telles qu'elles sont écrites.

### Situation actuelle

Le plan porte tout en Go, tests compris. Le lot 7 porte le kit de recette, le banc MCA GitOps et les deux Mac. Le lot 6 porte la console avec ses scénarios de recette et leur déroulé. Le contrat C-145 porte l'interchangeabilité, avec un test complet comme exemple. La branche contient déjà du code Go pour les tests : `code/internal/acceptance/` (15 fichiers), une partie de `code/internal/console/`.

### Question, et pourquoi c'est à l'utilisateur

C'est le périmètre du ticket et le moment où le Python peut disparaître : seul l'utilisateur en décide. La réponse reçue est claire sur l'exclusion. Elle contredit le but écrit et l'exemple de la décision 18, et la règle n° 3 demande une confirmation avant d'agir.

### Options

**24.1 Confirmer l'exclusion**
- *Ce qui se passe* : on retire du plan la page « Tests », « Quitter le test », « Remettre les tests à zéro » et tout ce qui ne sert qu'aux tests. Ce qui sert aussi en dehors des tests reste : les commandes d'administration, le contrôleur, les agents d'IA et les services. La liste exacte se tire contrat par contrat de `contracts.md` et de `commands.md`, et vous est rendue avant tout changement du plan. Les questions 21 à 23 se ferment comme dit plus haut. La question 20 se repose réduite : il ne reste à décider que de la preuve, sur un Mac, d'une plateforme installée et opérée par la seule version Go, sans démonstration. Une question suit sur le code Go déjà écrit pour les tests dans la branche : le garder hors réception ou le retirer.
- *Pour les développeurs* : rien ne change dans la chaîne.
- *Pour l'administrateur* : deux consoles interchangeables pour opérer MCA. Les démonstrations et recettes restent sur la console Python.
- *Pour les applications qui passent dans la chaîne* : rien ne change.
- *Coût et réversibilité* : le ticket s'allège nettement, avec une grande partie du lot 7, une partie du lot 6 et les preuves réelles des démonstrations en moins. La suppression complète du Python attend le portage des tests. Réversible : les tests peuvent revenir dans un ticket ultérieur.

**24.2 Garder les tests dans le ticket**
- *Ce qui se passe* : rien ne change dans le plan, et les questions 20 à 23 restent à trancher.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : à la fin du ticket, tout se joue avec l'une ou l'autre console, tests compris, et le Python peut être supprimé du jour au lendemain.
- *Pour les applications qui passent dans la chaîne* : rien ne change.
- *Coût et réversibilité* : le coût du plan actuel. Réversible : les tests peuvent sortir plus tard.

### Si l'utilisateur ne décide pas

Rien n'est retiré, et le plan reste tel quel. Les questions 20 à 23 restent en attente. Aucun lot n'est lancé sans votre accord, de toute façon.

### Recommandation

**24.1**, puisque c'est votre demande et qu'elle allège nettement le ticket. Elle a un prix, à accepter en connaissance de cause : le Python ne pourra être supprimé qu'après un second ticket qui porte les tests.

### Tâches bloquées, tâches qui peuvent avancer

Bloqués : la révision du plan, des contrats, des lots 6 et 7, de C-145 et des questions 20 à 23. Peuvent avancer, si vous les lancez : le lot B0 du banc et les lots Go 0 à 5, qui ne touchent pas aux tests.

*Détails techniques pour l'agent* : accueil, `code/mca/console/plateforme.py:19-21` (`GESTES`, `TOUJOURS`) et `:280` (libellé « Tests ») ; page, `code/mca/console/scenario.py:16-37` (`QUICK_STARTS`) et `liste_tests` (`:271-285`, scénarios `### ID — titre` du plan de recette) ; appels Python dans le conteneur du contrôleur, `controller_exec_py` (`bin/acceptance_mca.sh:150`) ; lots, `migration-plan.md` §2, lots 6 et 7.

### Décision retenue (utilisateur, 2026-11-25)

Mot pour mot : « 24. 1 confirmé : Verifie la regle absolue de ce ticket : dans la console, dans le menu principale, il y a une partie tests. Cette partie test est exclue maintenant du périmetre de ce ticket. toute code python ou bash qui n'est utile que à cette partie test est expclue du périmtre GO et ne doit pas etre converti en GO. »

L'option 24.1 est retenue comme **règle absolue du ticket**. Son critère, la liste de ce qui sort et de ce qui reste, et ce qui en découle sans question sont dans `tests-perimeter.md`. Ce document prévaut sur le plan et les autres documents du ticket jusqu'à leur révision.

---

## Question 25 — Que fait-on du code Go déjà écrit, dans la branche, pour la partie « Tests » ?

*Question posée le 2026-11-25, à la suite de la décision 24.*

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** Avant la décision 24, des sessions ont déjà traduit en Go une partie de ce qui sert aux tests. La branche `mca-389-tube-migration` contient le moteur des scénarios et du déroulé d'un test dans la console Go, et le kit de recette en Go : banc MCA GitOps, deux Mac, projets de recette, preuves d'interface.
2. **Quels problèmes, et dans quels cas ?**
   - **Problème A : du code qui ne sera ni testé ni reçu.** La règle de la décision 24 dit que cette partie ne se convertit pas en Go. Ce code n'aura donc ni contrat, ni cas, ni lot. Gardé tel quel, il ressemble à une version Go des tests, alors que personne ne garantit qu'il marche.
   - **Problème B : une partie est mixte.** Quelques morceaux servent aussi hors des tests. C'est le cas du retrait, à la désinstallation, d'une plateforme GitOps de test possédée, du choix du master du Day-0, du jeton Woodpecker de la finalisation, du retrait d'un projet déclaré. Ils restent dans le périmètre (`tests-perimeter.md` §2).
   - **Ce qui fonctionne déjà.** Rien de ce code ne tourne sur une plateforme : il n'existe que dans la branche.
3. **Que veut-on résoudre ?** Que la branche ne contienne en Go que ce que le ticket doit livrer et prouver.
4. **Réponses proposées.**
   - **25.1 Retirer de la branche le code Go qui ne sert qu'aux tests**, et garder les morceaux mixtes. Le retrait se fait par un commit sur la branche : l'historique le garde, et le code peut revenir si les tests sont portés plus tard.
   - **25.2 Le garder dans la branche, hors réception** : il n'est ni testé, ni reçu, ni maintenu, et il est marqué comme tel.

### Situation actuelle

Mesuré dans la branche, à sa tête du jour. Les six fichiers de la console Go qui ne servent qu'aux tests font environ 8 100 lignes avec leurs tests : `chapitres.go`, `conditions.go`, `deroule.go`, `fil.go`, `moteur.go` et `scenario.go`, dans `code/internal/console/`. Le kit de recette en Go fait environ 13 700 lignes, dont une partie mixte : `code/internal/acceptance/` et `code/cmd/mca-acceptance/`.

### Question, et pourquoi c'est à l'utilisateur

C'est une suppression de code écrit, et une suppression ne se fait que sur la demande de l'utilisateur (`AGENTS.md` §1).

### Options

**25.1 Retirer le code Go qui ne sert qu'aux tests (recommandée)**
- *Ce qui se passe* : une session sur la branche. Elle retire ce code et garde les morceaux mixtes. Elle vérifie que les binaires Go restants se construisent hors ligne et que les cas du banc des contrats qui restent ne changent pas de verdict.
- *Pour les développeurs* : rien ne change dans la chaîne.
- *Pour l'administrateur* : rien ne change : la console Go n'a pas de page « Tests ».
- *Pour les applications qui passent dans la chaîne* : rien ne change.
- *Coût et réversibilité* : une session. Réversible par l'historique de la branche.

**25.2 Le garder hors réception**
- *Ce qui se passe* : le code reste. Le banc et la réception l'ignorent, et un marquage dit qu'il n'est pas garanti.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : rien ne change.
- *Pour les applications qui passent dans la chaîne* : rien ne change.
- *Coût et réversibilité* : rien tout de suite. Ce code, jamais vérifié, vieillit à mesure que le reste évolue. Réversible.

### Si l'utilisateur ne décide pas

Le code reste dans la branche, et rien n'est retiré sans votre demande. Le banc et la réception l'ignorent, comme en 25.2.

### Recommandation

**25.1.** La règle dit que cette partie ne se convertit pas en Go. Du code non vérifié qui imite des tests trompe le prochain agent comme le lecteur, et l'historique le garde au besoin.

### Tâches bloquées, tâches qui peuvent avancer

Bloqué : le nettoyage de la branche. Peuvent avancer : la révision du plan et des documents, le lot B0 et les lots Go 0 à 5, si vous les lancez.

### Décision retenue (utilisateur, 2026-11-25)

Mot pour mot : « 25 : 2, gardé le code et le lié ,via une branche, idniqué dans une nouvelle issue dans futur "Terminer la ré-écriture des tests/recettes/UAT en GO" »

L'option 25.2 est retenue. Le code reste dans `mca-389-tube-migration`, hors réception : le banc et la réception d'MCA-389 l'ignorent. Il est relié à MCA-404, « Terminer la ré-écriture des tests/recettes/UAT en GO », créée dans `future/`, par la branche `mca-404-tests-go`. Cette branche est créée à `347fe833`, tête de `mca-389-tube-migration` le 2026-11-25, sans commit nouveau. Rien n'est retiré.

*Détails techniques pour l'agent* : relevé par `git archive origin/mca-389-tube-migration` et `wc -l`, le 2026-11-25. Imports Python de référence : `scenario.py`, `deroule.py`, `chapitres.py`, `fil.py`, `moteur.py` et `conditions.py` ne sont importés que par `console.py` (`recette ID`), `deroule.py`, `moteur.py`, `scenario.py` et `ui/ecrans.py`. Morceaux mixtes : `tests-perimeter.md` §2.

---

## Question 26 — Le parcours réel du lot 8 sur le serveur Linux `miniserver` reste-t-il permis, maintenant que les tests sous Linux ne se font qu'avec Apple `container` ?

*Question posée le 2026-11-25. C'est une demande de confirmation : la nouvelle règle contredit les décisions 12 et 13 et le plan (`AGENTS.md`, règle n° 3).*

Les consignes, mot pour mot ou résumées :

- Nouvelle règle, 2026-11-25 : « si beosin de faire des tests sous linux, le seul outil autorisé, sauf dérogation de ma part, est Apple container, l'outil de conteneurs d'Apple. »
- Décision 12, 2026-11-22 : cible Linux prioritaire, `x86_64` sous Ubuntu 26.04.1 LTS, validée sur la machine `miniserver`.
- Décision 13, 2026-11-22 : « `k3s` natif Linux, sans Docker », en service `systemd` sur `miniserver`.
- Le plan (`plan.md` §6, lot 8) et une case d'« Attendu » demandent de prouver sur `miniserver` l'installation autonome, la persistance après arrêt et redémarrage et la mise à jour GitOps avec retour arrière.

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** La version Go doit aussi installer et faire tourner toute la plateforme sur une machine Linux sans Mac. Le plan prévoit de le prouver pour de vrai sur votre serveur `miniserver`.
2. **Quels problèmes, et dans quels cas ?**
   - **Ce qui ne pose pas de question.** Sur le Mac, tout test qui a besoin de Linux passe par Apple `container`. C'est déjà le cas du banc de contrat, et la règle l'impose désormais.
   - **Problème : la preuve sur `miniserver` n'est pas un conteneur.** On y installe `k3s` comme service du système et on fait tourner la plateforme sur la machine elle-même. Lue à la lettre, la règle l'interdit, sauf dérogation de votre part. Un conteneur du Mac ne prouve ni l'installation de `k3s` comme service du système sur un vrai hôte, ni le matériel de `miniserver`.
3. **Que veut-on résoudre ?** Savoir si le parcours Linux se prouve sur `miniserver` ou seulement dans des conteneurs Apple du Mac.
4. **Réponses proposées.**
   - **26.1 Dérogation pour `miniserver`** : la preuve réelle du lot 8 se fait sur `miniserver`, comme prévu. Partout ailleurs, et pour tout test sous Linux sur le Mac, Apple `container` reste le seul outil.
   - **26.2 Pas de dérogation** : le parcours Linux ne se prouve que dans des conteneurs Apple du Mac. La preuve sur `miniserver` et sa case d'« Attendu » sortent du ticket.

### Situation actuelle

Aucun travail n'a encore eu lieu sur `miniserver` pour ce ticket : le lot 8 n'est pas commencé.

### Question, et pourquoi c'est à l'utilisateur

Seul l'utilisateur peut accorder une dérogation à sa règle, et la réponse change le périmètre prouvé.

### Options

**26.1 Dérogation pour `miniserver` (recommandée)**
- *Ce qui se passe* : au lot 8, la version Go s'installe sur `miniserver`, s'arrête, redémarre et se met à jour, comme le plan le prévoit. Sur le Mac, Apple `container` seul.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : l'installation sous Linux est prouvée sur un vrai serveur. Le bloc de commandes qui demande les droits d'administrateur vous revient, comme prévu.
- *Pour les applications qui passent dans la chaîne* : rien ne change.
- *Coût et réversibilité* : celui du plan actuel. La dérogation peut se retirer.

**26.2 Pas de dérogation**
- *Ce qui se passe* : le parcours Linux se joue dans des conteneurs Apple du Mac. L'installation sur un vrai hôte Linux reste non prouvée.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : la première installation réelle sous Linux se fera sans preuve préalable.
- *Pour les applications qui passent dans la chaîne* : rien ne change.
- *Coût et réversibilité* : la session réelle du lot 8 en moins. Il faut écrire ce qui se joue en conteneur à la place, si c'est faisable : à vérifier au lot 8. Réversible.

### Si l'utilisateur ne décide pas

La règle s'applique à la lettre : rien ne se lance sur `miniserver`. Le lot 8 ne peut pas cocher sa case de preuve réelle.

### Recommandation

**26.1.** `miniserver` est la machine cible que vous avez choisie : la prouver est le seul moyen de savoir que l'installation sous Linux marche. La règle reste entière pour tous les tests sous Linux faits sur le Mac.

### Tâches bloquées, tâches qui peuvent avancer

Bloqué : la preuve réelle du lot 8. Peut avancer : tout le reste.

*Détails techniques pour l'agent* : règle, `AGENTS.md` §3 et `.claude/rules/checks-and-tests.md` ; décisions 12 et 13, ci-dessus ; `plan.md` §6 et lot 8 ; `migration-plan.md` §3 ; `issue.md`, case du lot Go 8.

### Décision retenue (utilisateur, 2026-11-25)

Mot pour mot : « 26.2 ».

Pas de dérogation : aucune preuve ne se fait sur `miniserver`, et la règle d'Apple `container` s'applique sans exception. Le parcours Linux autonome se prouve dans des conteneurs Apple `container` du Mac, pour ce qui s'y joue ; ce qui ne s'y joue pas reste non prouvé et se dit comme tel au lot 8. La case d'« Attendu » du lot 8 est réécrite. La cible Linux des décisions 12 et 13 reste celle que la version Go vise : `x86_64` sous Ubuntu 26.04.1 LTS, `k3s` natif. Seule la preuve sur la machine réelle sort du ticket.

---

## Question 27 — Que fait « Arrêter » dans la console Go quand un test lancé de la console Python est en cours ?

*Question posée le 2026-11-25, à la suite de la relecture du code de référence pendant la révision des documents.*

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** Vous lancez un test avec la console Python. Avant de l'avoir quitté, vous ouvrez la console Go et vous choisissez « Arrêter », pour éteindre la plateforme.
2. **Quels problèmes, et dans quels cas ?**
   - **Ce qui fonctionne déjà.** La console Python, dans ce cas, remet d'abord tous les tests à zéro (2 à 5 min) : projets de démonstration retirés, `demo-app` recréée à neuf, historiques et pannes simulées effacés. Puis elle éteint la plateforme. Son entrée « Arrêter et remettre à zéro » fait la même chose, test en cours ou non.
   - **Problème.** Cette remise à zéro est du code de test, que votre règle interdit de convertir en Go. Mais « Arrêter » n'est pas un test : il s'en sert. La première liste de ce qui sort ne l'avait pas vu et disait que l'arrêt rend seulement les délais normaux.
   - **Cas concernés.** Seulement un arrêt demandé à la console Go pendant un test Python non quitté. Un test coupé par une panne du Mac n'est pas concerné : il est déjà signalé au démarrage suivant. Hors test, « Arrêter » est le même dans les deux consoles.
3. **Que veut-on résoudre ?** Que l'arrêt lancé de la console Go soit sûr pendant un test, en respectant votre règle.
4. **Réponses proposées.**
   - **27.1 Comme la console Python** : la console Go remet les tests à zéro, puis éteint. Elle a aussi « Arrêter et remettre à zéro ».
   - **27.2 Refuser** : la console Go n'éteint rien et demande de quitter d'abord le test avec la console Python.
   - **27.3 Éteindre sans remettre à zéro** : la console Go rend les délais normaux, note que le test a été coupé, puis éteint. Les restes du test attendent ; la console Python propose de les retirer au démarrage suivant.

### Situation actuelle

La branche Go lance le script Bash de remise à zéro dans ce cas, ce que le ticket n'accepte pas. Rendre les délais normaux et lever les retenues sert déjà à la Pause : cette partie se porte dans tous les cas. Noter un test coupé sert déjà à Démarrer.

### Question, et pourquoi c'est à l'utilisateur

27.1 convertit en Go du code de test, que la règle absolue écarte, mais qu'un geste hors des tests emploie. 27.2 et 27.3 changent ce que voit l'utilisateur quand il arrête pendant un test. Le choix touche la règle du ticket et l'exploitation.

### Options

**27.1 Comme la console Python**
- *Ce qui se passe* : l'arrêt dure 2 à 5 min de plus et laisse une plateforme propre.
- *Pour les développeurs* : les projets de démonstration et leur historique sont effacés, comme aujourd'hui.
- *Pour l'administrateur* : les deux consoles se comportent de même. « Arrêter et remettre à zéro » existe dans les deux.
- *Pour les applications qui passent dans la chaîne* : `demo-app` garde sa production.
- *Coût et réversibilité* : deux sessions environ, code et tests : la remise à zéro touche Forgejo, Woodpecker, SonarQube, les pannes simulées et MCA GitOps. Ce code de test entre dans MCA-389. Réversible.

**27.2 Refuser**
- *Ce qui se passe* : « Arrêter » répond qu'un test est en cours, donne le geste à faire, et ne change rien.
- *Pour les développeurs* : rien.
- *Pour l'administrateur* : il ouvre la console Python, quitte le test, puis arrête avec l'une ou l'autre. La console Go n'a pas « Arrêter et remettre à zéro ».
- *Pour les applications qui passent dans la chaîne* : rien.
- *Coût et réversibilité* : presque rien. Réversible.

**27.3 Éteindre sans remettre à zéro (recommandée)**
- *Ce qui se passe* : l'arrêt marche tout de suite. Au démarrage suivant, la plateforme arrive en Pause et l'accueil de la console Python dit qu'un test a été coupé, comme après une panne du Mac.
- *Pour les développeurs* : les projets de démonstration restent en place jusqu'à leur retrait.
- *Pour l'administrateur* : il n'est jamais bloqué. Pour retirer les restes : « Remettre les tests à zéro » dans la console Python, quand il le veut, et de toute façon au début de tout test qui commence par une remise à zéro. La console Go n'a pas « Arrêter et remettre à zéro ».
- *Pour les applications qui passent dans la chaîne* : une panne simulée du test reste posée jusqu'à la remise à zéro ; la plateforme étant en Pause, rien n'est mis en production entre-temps.
- *Coût et réversibilité* : une demi-session, car les deux morceaux sont déjà portés pour la Pause et Démarrer. Réversible.

### Si l'utilisateur ne décide pas

Rien n'est construit pour ce cas. Le banc et les tests avancent jusqu'à T6. Le lot T7 ne se reçoit pas sans réponse, et l'ordre strict du plan retient alors T8 et les lots Go.

### Recommandation

**27.3.** Elle respecte la règle à la lettre, n'empêche jamais d'éteindre et réemploie un comportement que la plateforme a déjà après une coupure.

### Tâches bloquées, tâches qui peuvent avancer

Bloqués : les cas de l'arrêt pendant un test (T7), donc T8 et les lots Go qui suivent. Peuvent avancer, si vous les lancez : B0 et T1 à T6.

### Décision retenue (utilisateur, 2026-11-25)

Mot pour mot : « 27. 1 ». L'option 27.1 est retenue : pendant un test, « Arrêter » remet les tests à zéro puis éteint, et « Arrêter et remettre à zéro » existe dans la console Go. La remise à zéro se porte pour l'arrêt seulement ; « Remettre les tests à zéro » et « Quitter le test » restent hors périmètre (décision 24).

*Détails techniques pour l'agent* : arrêt, `bin/platform_mca.sh:407-414` (`"$RECETTE_EXEC" reset` si `RAZ=1` ou `test_en_cours`) ; `test_en_cours`, `:218-219` ; remise à zéro, `bin/acceptance_mca.sh:1299-1380` et les fonctions qu'elle appelle (`:389-520`, `:941-1265`), plus la transaction `reset` de `gitops.sh` ; délais normaux, `accelerer_off` (`:332`) ; test coupé, `bin/platform_mca.sh:642-645` ; Go, `internal/platform/ops/platform.go:751-752`. Retenu sans question (décision 18) : le Day-0 Go refuse de redéployer le contrôleur pendant un test (`reappliquer_tempo_apres_redeploiement`, `bin/mca-init-day0-kiac_mca.sh:4471-4480`). Contrats : C-119, C-122, C-145.

---

## Question 28 — Faut-il vous faire confirmer à l'écran les commandes Go qui détruisent une plateforme, comme c'est déjà le cas pour les commandes Bash ?

*Proposée le 2026-11-25 à 08:30 (`risks.md` R-27), restée sans réponse, posée dans les formes le même jour.*

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** Quand un agent veut lancer une commande Bash qui détruit une plateforme (désinstaller, reconstruire, détruire le cluster), une demande de confirmation s'affiche chez vous avant.
2. **Quels problèmes, et dans quels cas ?**
   - **Ce qui fonctionne déjà.** Les commandes Bash sont protégées. La règle écrite interdit aussi ces gestes aux agents sans votre demande, quelle que soit la commande.
   - **Problème.** Les commandes Go équivalentes ne déclenchent aucune demande à l'écran. Un agent qui se trompe de dossier ou de plateforme pourrait détruire sans que vous le voyiez.
   - **Cas concernés.** Les lots qui construisent et essaient ces commandes (Go 8 et Go 10), sur un Mac où une vraie plateforme est installée. Les tests du banc jouent sur des services simulés et sont confinés.
3. **Que veut-on résoudre ?** La même protection à l'écran pour les deux versions.
4. **Réponses proposées.**
   - **28.1 Ajouter les mêmes confirmations pour les commandes Go.**
   - **28.2 Ne rien changer** : la règle écrite reste la seule protection.

### Situation actuelle

`.claude/settings.json` fait confirmer `bin/teardown_mca.sh`, `bin/reset_mca.sh platform|all`, le Day-0 `--destroy`, `RECREATE_CLUSTER=1` et `kiac delete`. Aucune ligne ne nomme un binaire Go.

### Question, et pourquoi c'est à l'utilisateur

C'est une règle de sécurité des agents et un changement de configuration, qui demande son accord.

### Options

**28.1 Ajouter les confirmations (recommandée)**
- *Ce qui se passe* : quelques lignes s'ajoutent à `.claude/settings.json` pour la désinstallation, la reconstruction et la destruction par les commandes Go.
- *Pour les développeurs* : rien.
- *Pour l'administrateur* : une confirmation de plus à l'écran, seulement quand un agent lance une de ces commandes.
- *Pour les applications qui passent dans la chaîne* : rien.
- *Coût et réversibilité* : quelques minutes. Réversible.

**28.2 Ne rien changer**
- *Ce qui se passe* : rien.
- *Pour les développeurs* : rien.
- *Pour l'administrateur* : aucune demande à l'écran pour une destruction lancée par un binaire Go.
- *Pour les applications qui passent dans la chaîne* : une plateforme détruite par erreur doit être réinstallée.
- *Coût et réversibilité* : rien. Réversible.

### Si l'utilisateur ne décide pas

Rien ne change (28.2).

### Recommandation

**28.1**, avant tout lot Go qui touche ces commandes.

### Tâches bloquées, tâches qui peuvent avancer

Aucune n'est bloquée.

### Décision retenue (utilisateur, 2026-11-25)

Mot pour mot : « 28. 1 commit et pousse bien tout sur github ». L'option 28.1 est retenue et appliquée sur `main` : dix règles de confirmation ajoutées à `.claude/settings.json`. Précision de l'utilisateur, le même jour, sur la forme Bash `--teardown` du Day-0 : « elle porte aussi sur bash evidement ! » ; deux règles ajoutées pour elle.

*Détails techniques pour l'agent* : `.claude/settings.json`, `permissions.ask` ; équivalents Go : `mca-platform teardown`, `reset platform|all`, `day0 --destroy`, et les entrées Go du même nom que les scripts de `bin/` sous `.local/bin/mca-go/<os>-<arch>/bin/` (décision 1.2). R-27.

---

## 29. Installer trois outils Python dans l'environnement isolé du banc de test pour lire l'écran de la console et les fichiers de configuration simulés

1. **De quoi on parle.** Le banc de tests automatiques qui compare la version actuelle de MCA (Python/Bash) à la future version Go fonctionne dans un petit environnement Python privé et isolé, réservé aux tests sur la machine de développement (jamais livré dans MCA). Pour tester automatiquement la console interactive sans la regarder à l'œil nu, ce banc a besoin d'un lecteur d'écran de terminal capable de comprendre ce que la console affiche vraiment après chaque touche pressée, ainsi que d'un lecteur fiable pour les fichiers de configuration YAML simulés du cluster.
2. **Problème et cas concernés.**
   - **Problème.** Aujourd'hui, la règle du projet interdit d'installer le moindre paquet supplémentaire sur la machine sans votre accord. Sans outil dédié pour lire un vrai écran de terminal, le banc devrait reconstruire lui-même un décodeur de terminal à la main : si ce décodeur fait une petite erreur entre l'affichage de la console actuelle et celui de la future console Go, les tests risquent soit de rejeter à tort un écran pourtant bon, soit de laisser passer un écran cassé.
   - **Cas concernés.** Les tests de la console interactive (lot T4), la simulation des manifestes du cluster (lot T2) et les tests de conformité des fichiers YAML (lot T8). Aucune plateforme en service ni aucun binaire livré aux utilisateurs n'est concerné.
3. **Que veut-on résoudre ?** Disposer d'une lecture fiable et fidèle des écrans de la console et des manifestes simulés pendant les tests, tout en respectant l'interdiction de toucher au système du Mac ou d'alourdir le produit livré.
4. **Réponses proposées.**
   - **29.1 Autoriser l'installation de trois paquets Python épinglés (`pyte`, `wcwidth`, `PyYAML`) dans le seul dossier privé du banc de test (recommandée).**
   - **29.2 N'installer aucun nouveau paquet** : écrire un petit lecteur de terminal et un petit lecteur YAML maison avec les seuls outils déjà présents dans Python.

### Situation actuelle

L'environnement isolé du banc de test (`.local/venv-tube-migration`) ne contient aujourd'hui que trois outils déjà installés pour exécuter les tests (`pytest`, `coverage`, `hypothesis`). Aucun lecteur d'écran de terminal ni lecteur YAML n'y est installé ; rien n'a été téléchargé ni installé en attendant votre décision. Par ailleurs, `PyYAML` est déjà utilisé à la même version dans les images existantes du produit ; seul l'émulateur de terminal (`pyte`, licence LGPLv3, avec son compagnon `wcwidth`, licence MIT) est nouveau, uniquement pour le banc de test.

### Question, et pourquoi c'est à l'utilisateur

Toute installation d'un paquet externe (téléchargement depuis Internet et ajout d'une bibliothèque sous licence LGPLv3 dans l'environnement local de test) demande votre accord explicite selon les règles du projet (`AGENTS.md` §1).

### Options

**29.1 Installer les trois paquets épinglés dans l'environnement isolé du banc de test (recommandée)**
- *Ce qui se passe* : les trois paquets à version exacte sont installés uniquement dans le dossier privé du banc (`.local/venv-tube-migration`), sans toucher au Python du Mac ni au produit MCA. Le lecteur d'écran de terminal du banc s'appuie sur un émulateur éprouvé ; la simulation du cluster et les essais YAML lisent tous les fichiers sans bricolage.
- *Pour les développeurs* : les tests d'écran de la console (lot T4) et de cluster simulé (lot T2) sont plus simples, plus rapides à écrire et moins sujets aux faux échecs liés au rendu du terminal.
- *Pour l'administrateur* : aucun changement sur la plateforme installée ; le produit livré n'embarque aucun de ces paquets.
- *Pour les applications qui passent dans la chaîne* : aucun effet direct ; meilleure détection des écarts d'interface avant la livraison de la console Go.
- *Coût et réversibilité* : une commande d'installation (quelques secondes, < 2 Mo dans un dossier local ignoré par Git). Entièrement réversible en supprimant `.local/venv-tube-migration`.

**29.2 N'installer aucun nouveau paquet externe**
- *Ce qui se passe* : zéro téléchargement supplémentaire. Le banc embarque un décodeur de terminal minimal et un lecteur YAML minimal écrits en Python standard.
- *Pour les développeurs* : code de test supplémentaire à écrire et à maintenir ; risque plus élevé d'écarts d'interprétation entre les séquences d'affichage de Textual (Python) et de Bubble Tea v2 (Go), donc risque de faux échecs ou de régressions visuelles manquées.
- *Pour l'administrateur* : aucun changement sur la plateforme.
- *Pour les applications qui passent dans la chaîne* : aucun effet direct.
- *Coût et réversibilité* : surcoût d'écriture et de mise au point sur les lots T2 et T4 (plusieurs heures). Réversible plus tard en remplaçant le lecteur maison par `pyte` et `PyYAML`.

### Si l'utilisateur ne décide pas

Rien n'est installé ; les lots qui en dépendent pour la lecture d'écran (T4) et la lecture YAML du simulateur (T2) attendent votre réponse, ou repartent sur la solution sans paquet externe seulement sur votre accord.

### Recommandation

**29.1**, car ces trois paquets restent strictement confinés dans `.local/venv-tube-migration` (jamais dans MCA), évitent de réinventer un émulateur de terminal fragile pour comparer Textual et Bubble Tea v2, et `PyYAML==6.0.3` est déjà connu et épinglé dans le projet.

### Tâches bloquées, tâches qui peuvent avancer

- **Peuvent avancer sans cette décision** : B0 (préparation du banc) et T1 (contrôleur, services et workers).
- **Dépendent de cette décision** : T2 (si `PyYAML` est utilisé dans `fakes/cluster_cli.py`), T4 (`harness/termscreen.py` sur `pyte`), et les propriétés C-011 de T8.

### Décision retenue (utilisateur, 2026-11-25)

Mot pour mot : « 29. 1 ». L'option 29.1 est retenue : l'installation de `pyte==0.8.2`, `wcwidth==0.9.5` et `PyYAML==6.0.3` est autorisée dans `.local/venv-tube-migration` uniquement (jamais sur le système ni dans le produit MCA), au moment des lots qui les utilisent (`supervision.md`, lots T2 et T4). Rien n'est installé à ce stade.

*Détails techniques pour l'agent* : paquets épinglés (non installés) dans `test-design.md` §2 : `pyte==0.8.2` (LGPLv3, `pyte-0.8.2-py3-none-any.whl`, SHA-256 `85db42a35798a5aafa96ac4d8da78b090b2c933248819157fc0e6f78876a0135`), `wcwidth==0.9.5` (MIT, `wcwidth-0.9.5-py3-none-any.whl`, SHA-256 `ef205150ff317032d633de2d8ca26d03dc8d5ba6a00294f6acfd1d0cfe1365d6`), `PyYAML==6.0.3` (MIT, déjà présent dans `code/images/locks/repair-node.pip.txt` et `ui-runner.pip.txt`). Installation stricte dans `.local/venv-tube-migration` seul (`--only-binary=:all:`), jamais sur le système.

## 30. Corriger les défauts bloquants d'installation, d'images autonomes et de restauration avant de lancer les essais réels sur Mac (avec mise à jour préalable de la branche depuis `main`)

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** Il s'agit de savoir dans quel ordre terminer la migration Go de MCA avant de mobiliser votre Mac et votre temps (mot de passe système, jeton Woodpecker, arrêt temporaire de votre plateforme habituelle) pour les deux dernières preuves réelles : alterner console Go et console Python sur la plateforme habituelle, puis installer et exploiter une plateforme d'essai entièrement en Go, de l'installation à la désinstallation, sans aucun script Python ni Bash de MCA.
2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - *Ce qui fonctionne déjà* : la logique du contrôleur Go, les services pris individuellement, la console Go hors menu « Tests » et le banc automatique de comparaison passent au vert ; la version Python/Bash historique est strictement intacte.
   - *Problème A — Restauration de la forge en échec* : lors d'une restauration Forgejo lancée depuis Go, la plateforme arrête Forgejo puis échoue à démarrer le programme de restauration (image absente des nœuds et mauvais emplacement appelé dans le conteneur). Arrive systématiquement sur une vraie plateforme Mac ; masqué au banc simulé.
   - *Problème B — Installation à neuf 100 % Go impossible sans les anciens fichiers Python* : depuis un dossier ne contenant que Go, la préparation des images réclame encore les anciens scripts/images Python de MCA, la mise en route ne déploie pas Forgejo et laisse un contrôleur et des accès incomplets, et les tâches de contrôle qualité SonarQube et de mise à jour des failles échouent faute d'image embarquant leurs programmes Go. Arrive dès qu'on installe sur un cluster vierge sans scripts de MCA ; masqué au banc simulé.
   - *Problème C — Décalage avec `main`* : trois documents lus par les contrôles automatiques ont évolué sur `main` depuis la divergence de la branche Go ; tester sans mise à jour préalable exposerait à un échec juste après fusion.
3. **Quel problème veut-on résoudre ?** Éviter des essais réels sur Mac voués à l'échec et garantir que les preuves réelles portent exactement sur l'arbre qui sera fusionné, avec une installation à neuf, une restauration et une autonomie sans Python/Bash de MCA qui fonctionnent réellement.
4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **30.1 (Recommandée, présentée comme 1.1 dans le chat)** : Mettre la branche Go à jour depuis `main` (en gardant le fil de `main`), rouvrir provisoirement la case d'autonomie, corriger en un lot ciblé (lot C-bis) la restauration, la fabrication autonome des images Go et l'installation à neuf complète, puis revalider au banc avant tout essai réel sur Mac.
   - **30.2 (1.2 dans le chat)** : Séparer en deux temps — mettre la branche à jour et corriger la seule restauration pour prouver d'abord l'interchangeabilité sur la plateforme habituelle, puis corriger l'installation à neuf et les images autonomes pour le cycle 100 % Go.
   - **30.3 (1.3 dans le chat)** : Lancer les essais réels sur Mac sans corriger au préalable, pour observer les échecs sur le terrain avant correction.

### Situation actuelle et pourquoi c'est à l'utilisateur de décider

La branche Go (`01b939ae`) a passé le Bloc C au banc simulé, mais les relectures d'Astra et d'Antigravity (`checkpoint.md`) ont mis en évidence des défauts bloquants sur la restauration réelle, la fabrication autonome des images Go et l'installation complète Day-0 sur cluster vierge. Ce choix engage une fusion (`main` → `mca-389-tube-migration`), un lot de corrections hors de l'accord 1.1 initial et la mobilisation du Mac et du temps de l'utilisateur.

### Options réalistes

- **30.1 (Recommandée)** : mise à jour `main` → `mca-389-tube-migration`, réouverture de la case d'autonomie, lot C-bis corrigeant les trois familles d'écarts + tests + contrôles qualité, puis Bloc D sur une base saine. *Développeurs* : aucun impact sur Python intact ; cycle complet Go fonctionnel à l'issue. *Administrateur* : une seule mobilisation du Mac et de sa présence. *Applications* : garanties réelles sur mise en production, SonarQube, Renovate/OSV et restauration. *Coût* : un lot de corrections ciblées avant le Bloc D. *Réversibilité* : totale sur la branche Go.
- **30.2** : deux séquences distinctes (restauration puis C-145, ensuite images/Day-0 puis cycle 100 % Go). *Développeurs* : preuve d'interchangeabilité plus tôt, même fin. *Administrateur* : deux mobilisations du Mac. *Applications* : maintenance et installation 100 % Go différées. *Coût* : plus élevé en cumulé. *Réversibilité* : totale sur la branche Go.
- **30.3** : lancement immédiat du Bloc D sans correction préalable. Échec garanti à la restauration et à l'installation à neuf, perte de temps machine et humain, nettoyage d'une plateforme d'essai avortée.

### Si l'utilisateur ne décide pas

La branche Go reste figée à `01b939ae` ; aucune fusion de mise à jour ni correction n'est lancée et le Bloc D reste bloqué.

### Recommandation

**30.1**, pour ne mobiliser le Mac qu'une seule fois sur l'arbre exact qui sera fusionné et sans défauts bloquants connus.

### Tâches bloquées, tâches qui peuvent avancer

Toute exécution restante d'MCA-389 (lot C-bis, Bloc D, clôture et fusion finale) attend cette décision.

### Décision retenue (utilisateur, 2026-11-28)

Mot pour mot : « 1. 1 oui ». L'option **30.1** (1.1 dans le chat) est retenue : la mise à jour de `mca-389-tube-migration` depuis `origin/main` (en gardant `comments.md` de `main`), la réouverture provisoire de la case d'autonomie dans `issue.md`, et l'exécution du lot **C-bis** (corrections des 3 familles d'écarts + tests renforcés + `mca-check` + `bin/check_all.sh`) sont approuvées avant tout essai réel sur Mac (Bloc D).

*Détails techniques pour l'agent* : relevés complets dans `checkpoint.md` (avis d'Astra et d'Antigravity sur `origin/main` à `ee9df698` et `origin/mca-389-tube-migration` à `01b939ae`) : `backup.go:205-213,390`, `cmd/mca-restore/Dockerfile:5`, `offline.go:241,595-610`, `day0/config.go:916-924`, `cmd/mca-worker-{repair,ui}/Dockerfile`, `cmd/mca-build/images.go:25-54`, `day0/render.go:470-489,613-647`, `day0/install.go:495-633,937`, et les 3 docs modifiés sur `main` (`docs/architecture/controller.md`, `docs/manuals/commands/all-commands.md`, `docs/testing/acceptance/user-acceptance-plan.md`).

## 31. Réunir les preuves réelles d'IA (réparation automatique et inspection d'interface) dans le cycle complet 100 % Go

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** Lors du cycle complet 100 % Go sur la plateforme d'essai, une PR sur l'application de démonstration est menée jusqu'en production. Aucune vraie tâche d'IA OpenHands (réparation automatique ni inspection visuelle d'interface) n'a encore tourné depuis les workers Go. Il s'agit de décider si ces deux preuves se jouent pendant ce cycle complet ou dans une session séparée.
2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - *Ce qui fonctionne déjà* : les workers Go passent au banc contre un faux serveur OpenHands et leurs images sont construites.
   - *Ce qui manque* : aucune réparation réelle ni inspection visuelle réelle n'a encore tourné avec un vrai moteur d'IA. L'inspection d'interface est désactivée par défaut sur l'application de démonstration : elle demande une PR d'administration sur la plateforme d'essai et un moteur d'IA joignable (oMLX local ou API externe).
3. **Quel problème veut-on résoudre ?** Prouver en réel les deux workers IA Go sans multiplier les sessions sur Mac, tout en gardant un scénario clair.
4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **31.1 (Recommandée, présentée comme 2.1 dans le chat)** : Intégrer les deux preuves d'IA directement dans l'étape 3 du cycle complet 100 % Go (activation temporaire de l'inspection d'interface par PR d'infra sur la plateforme d'essai, puis PR `demo-app` avec régression volontaire réparée, inspectée et mise en production par Go).
   - **31.2 (2.2 dans le chat)** : Garder deux essais séparés (cycle complet 100 % Go avec PR simple sans IA, puis session dédiée aux deux preuves IA en réel).

### Situation actuelle et pourquoi c'est à l'utilisateur de décider

Ce choix engage le déroulé de la validation sur Mac (Bloc D) et la disponibilité d'un modèle d'IA joignable le jour de l'essai.

### Options réalistes

- **31.1 (Recommandée)** : une seule session de plateforme d'essai prouvant d'un seul tenant la chaîne complète avec réparation IA et inspection visuelle. *Développeurs* : scénario identique à la démonstration complète. *Administrateur* : une seule session, exige un modèle d'IA joignable + une PR d'administration sur la plateforme d'essai. *Applications* : preuve de bout en bout. *Coût* : quelques minutes d'inférence en plus, économise une session complète. *Réversibilité* : facile (repli possible sur 31.2 si le modèle est indisponible le jour J).
- **31.2** : deux sessions séparées. Permet de jouer le cycle sans modèle d'IA allumé, mais double la mobilisation de la plateforme et du temps opérateur.

### Si l'utilisateur ne décide pas

Les preuves OpenHands réelles restent sans mode opératoire arrêté pour le Bloc D.

### Recommandation

**31.1**, qui évite une session supplémentaire et prouve la démonstration complète en une seule fois.

### Tâches bloquées, tâches qui peuvent avancer

Bloque la rédaction finale du déroulé du Bloc D ; n'empêche pas l'exécution du lot C-bis.

### Décision retenue (utilisateur, 2026-11-28)

Mot pour mot : « 2. 1 oui ». L'option **31.1** (2.1 dans le chat) est retenue : les preuves réelles OpenHands (réparation et inspection d'interface, avec activation temporaire de `ui.ai` par PR d'infra sur la plateforme d'essai) sont intégrées à l'étape 3 du cycle complet 100 % Go (`plan.md` §6).

## 32. Utilisation séquentielle des consoles Python et Go pendant la coexistence (hors périmètre de l'usage simultané)

### Décision retenue (utilisateur, 2026-11-29)

Mot pour mot : « " Tant que les deux versions coexistent (historique et nouvelle), un administrateur peut lancer un test complet depuis la console historique pendant qu’une autre session regarde l’état de la plateforme dans la nouvelle console : celle-ci doit alors afficher que la plateforme est « en test » et empêcher toute désinstallation accidentelle, puis lever ce verrou dès que le test se termine." probleme hors scope. les consoles ne seront pas utilisé en meme temps, mais l'un après l'autre. »

Conséquence : l'usage simultané des deux consoles pendant un test complet lancé depuis la console Python est explicitement **hors périmètre** d'MCA-389. Pendant la coexistence, les deux consoles s'utilisent **l'une après l'autre** (séquentiellement). Le point A5 relevé lors des contre-audits du 29 novembre est donc levé : aucun test complet Python lancé en parallèle d'une session console Go n'est exigé pour clore C-145 (la vérification PTY déjà effectuée sur le bandeau `EN TEST` / verrouillage-déverrouillage reste acquise).

## 33. Rejouer en réel l'installation Go neuve après les corrections du 29 novembre

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** De l'installation de la plateforme avec la seule version Go, depuis un dossier neuf. C'est le premier geste de l'administrateur et le début de la démonstration rapide. Elle a été prouvée en réel le 28 novembre sur une plateforme d'essai (Bloc D2), sur le code de ce jour-là.
2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - *Ce qui fonctionne déjà* : le 29 novembre, les corrections demandées par les contre-audits ont ajouté des contrôles à l'installation. Le dépôt des réglages de la plateforme, qui contient le mot de passe de SonarQube, doit être privé et lisible par le contrôleur avant toute publication. Les réglages des dépôts (étiquettes, fusion rapide uniquement) doivent être confirmés par Forgejo. Le registre doit être confirmé sur chaque nœud. Au banc, ces contrôles passent, et leurs tests échouent si on les neutralise. Sur la plateforme habituelle, la vérification Go du 29 a réussi le contrôle du registre.
   - *Ce que verrait l'utilisateur* : si le vrai Forgejo répond autrement que sa doublure du banc, la première installation Go neuve s'arrête sur un refus, par exemple « visibilité de platform-values non confirmée ». Cela peut arriver pendant une démonstration.
   - *Dans quel cas* : seulement à une installation neuve. L'exploitation courante d'une plateforme déjà installée n'est pas concernée. La restauration, le démarrage et l'ajout de projet, qui ont aussi changé, se rejouent sur la plateforme habituelle sans question (l'accord du 29 novembre couvre les reprises).
3. **Quel problème veut-on résoudre ?** Savoir, avant la fusion, que l'installation Go neuve va jusqu'au bout avec ses nouveaux contrôles.
4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **33.1 (Recommandée)** : rejouer seulement l'installation Go sur une plateforme d'essai neuve, c'est-à-dire les étapes 1 et 2 de `plan.md` §6 : installation, vérification, ajout puis retrait d'un projet. Puis la désinstaller et vérifier que la plateforme habituelle a retrouvé son état. Les preuves OpenHands et la mise en production ne sont pas rejouées, car les workers n'ont pas changé.
   - **33.2** : se contenter du banc pour l'installation et fusionner après les seuls rejeux sur la plateforme habituelle.

### Situation actuelle et pourquoi c'est à l'utilisateur de décider

L'installation complète a changé en trois endroits (`install.go`, `install_cluster_net.go`, `install_forgejo.go`) après la preuve D2. Ces chemins ne sont parcourus que par une installation complète. La plateforme habituelle a été installée en Python. Y lancer une installation Go ne prouverait pas la création d'un dépôt neuf, et pourrait remplacer ses images par celles de Go. Le plan accepté le 29 novembre prévoit de rejouer un parcours reçu lorsqu'un correctif le modifie. C'est le coût du rejeu qui revient à l'utilisateur : une plateforme d'essai, sa présence pour deux gestes, et l'espace disque. Relevés : `checkpoint.md`, vérification d'Opus du 29 novembre à 12:21, écart E1.

### Options réalistes

- **33.1 (Recommandée)** : *Administrateur* : environ une heure de plateforme. Sa présence est nécessaire pour deux gestes : le mot de passe du Mac pour `/etc/hosts` et le jeton Woodpecker de la plateforme d'essai. *Démonstration* : l'installation livrée est prouvée en réel sur le code fusionné. *Coût* : de l'espace disque (115 Go libres sur MacStudio1 le 29 novembre), sans modèle d'IA. *Réversibilité* : la plateforme d'essai est désinstallée à la fin.
- **33.2** : *Administrateur* : aucun geste, fusion plus tôt. *Démonstration* : un refus reste possible à la prochaine installation neuve, découvert à ce moment-là. *Coût* : nul maintenant, et une correction à faire plus tard si le refus se produit.

### Si l'utilisateur ne décide pas

La fusion reste en attente. Les rejeux sur la plateforme habituelle (restauration, démarrage, ajout de projet) et la correction du seuil du témoin Renovate peuvent avancer.

### Recommandation

**33.1**. L'installation est le produit (règle n° 4 d'`AGENTS.md`) et la démonstration doit être fiable. Les nouveaux contrôles ne sont jamais passés face au vrai Forgejo.

### Tâches bloquées, tâches qui peuvent avancer

La décision de fusion attend cette réponse. Les étapes 1, 3 et 4 de l'ordre recommandé dans `checkpoint.md` peuvent avancer.

### Décision retenue (utilisateur, 2026-11-29)

Mot pour mot : « 1. 1 ». L'option **33.1** (1.1 dans le chat) est retenue : rejouer uniquement l'installation Go neuve sur une plateforme d'essai (étapes 1 et 2 de `plan.md` §6 : installation, vérification, ajout puis retrait d'un projet, puis désinstallation de la plateforme d'essai et vérification du retour à l'état initial de la plateforme habituelle), **sans** rejouer les preuves IA OpenHands ni la mise en production (déjà acquises au Bloc D2, MCA-350).
## 34. Corriger le contrôle et la qualification de l'image de restauration Go avant la passe finale, ou conserver le candidat `67bbb427` gelé

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** De la commande Go de restauration d'une sauvegarde Forgejo sur Mac (`mca-platform restore`), qui doit vérifier que son image d'aide est prête sur les deux nœuds du cluster — et la charger automatiquement si elle manque — **avant** d'arrêter Forgejo.
2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - *Ce qui fonctionne déjà* : le remplacement réel des données Forgejo en Go a réussi (4 dépôts restaurés, dépôt témoin supprimé, SHAs identiques, indisponibilité 50 s) et le chemin normal de l'administrateur (sans variable d'environnement manuelle) qualifie déjà le nom d'image depuis le fichier de référence du build ou le verrou d'images hors ligne.
   - *Ce que verrait l'utilisateur quand le problème se produit* : Forgejo est arrêté, puis le pod de restauration échoue à démarrer (`ImagePullBackOff`) et Forgejo doit être relancé sans que la restauration ait eu lieu (aucune donnée perdue, mais 3 minutes d'indisponibilité inutile).
   - *Dans quels cas précis cela arrive* : (a) si un administrateur ou un script fournit manuellement un nom court d'image via `RESTORE_HELPER_IMAGE` (sans le préfixe `docker.io/`) ; (b) si une image vient d'être supprimée des nœuds alors que le cache d'inventaire interne de Kubernetes annonce encore sa présence (ce qui a été provoqué artificiellement lors de l'essai 2 du 29 novembre après un nettoyage manuel du cache d'images).
3. **Quel problème veut-on résoudre ?** Garantir que la restauration Go sur Mac ne coupe jamais Forgejo si l'image exacte exigée par les nœuds n'est pas réellement présente dans leur moteur de conteneurs, et que le chargement automatique fonctionne même si un nom court est fourni.
4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **34.1 (Recommandée, présentée comme 1.1 dans le chat)** : Intégrer un dernier micro-correctif dans le programme de restauration Go (normaliser toujours la référence d'image en forme complète et vérifier directement le moteur de conteneurs des nœuds sur Mac avant d'arrêter Forgejo), ajouter deux tests automatiques correspondants, reconstruire une dernière fois les binaires/images et rejouer une restauration autonome sans préchargement manuel avant de terminer la réception.
   - **34.2 (1.2 dans le chat)** : Ne plus modifier de code Go, garder le candidat `67bbb427` gelé, prouver la restauration autonome par la commande normale de l'administrateur (sans variable `RESTORE_HELPER_IMAGE` manuelle) et accepter que les deux cas limites ci-dessus restent hors correction dans cette preuve de concept.

### Situation actuelle et pourquoi c'est à l'utilisateur de décider

L'accord d'implémentation du 29 novembre couvrait uniquement le mini-lot E3/N2/A3 (`67bbb427`). Toute modification supplémentaire de code Go exige votre accord explicite (`AGENTS.md`, règle n° 1). De plus, le choix arbitre entre une ultime micro-correction de robustesse avant la passe finale et le gel immédiat du code candidat.

### Options réalistes

- **34.1 — Corriger le contrôle et la qualification de l'image de restauration Go maintenant (Recommandée)**
  - *Ce qui se passe* : un unique micro-commit corrige la qualification de l'image et interroge directement le moteur de conteneurs des nœuds `kiac` avant l'arrêt de Forgejo ; deux cas de test C-121 verrouillent le comportement ; les binaires/images sont reconstruits une fois et la restauration autonome est prouvée sans préchargement manuel ni variable forcée, suivie du reste de la réception (cycle projet, 33.1, validations automatiques finales).
  - *Pour les développeurs* : ~15 à 20 lignes de Go et 2 tests ciblés ; aucun impact sur le code Python/Bash intact ni sur le reste du code Go.
  - *Pour l'administrateur* : restauration fiable y compris avec `RESTORE_HELPER_IMAGE` en nom court ou inventaire Kubernetes périmé ; zéro coupure inutile de Forgejo si l'image manque ; aucun geste supplémentaire de l'utilisateur.
  - *Pour les applications qui passent dans la chaîne* : aucune indisponibilité inutile de Forgejo en cas d'image manquante lors d'une restauration.
  - *Coût et réversibilité* : faible (~10 min de code + rebuild de 2 min + 1 min de restauration réelle ; `mca-check`, `bin/check_all.sh` et 33.1 n'ayant pas encore été joués sur `67bbb427`, aucun travail déjà fait n'est perdu). Totalement réversible sur la branche.
- **34.2 — Garder `67bbb427` gelé sans modifier le code**
  - *Ce qui se passe* : zéro modification de code et zéro rebuild ; on rejoue la restauration Go sans `RESTORE_HELPER_IMAGE` (chemin nominal qui qualifie déjà `restore-image.ref`) puis on enchaîne directement sur la fin du rejeu, 33.1 et les validations automatiques finales.
  - *Pour les développeurs* : évite un commit supplémentaire sur la branche.
  - *Pour l'administrateur* : le chemin normal sans variable manuelle fonctionne, mais passer `RESTORE_HELPER_IMAGE=local/...` à la main ou tomber sur un cache d'inventaire Kubernetes périmé provoque encore un arrêt suivi d'un échec (sans perte de données).
  - *Pour les applications qui passent dans la chaîne* : risque limité d'une indisponibilité temporaire de Forgejo de ~3 min dans ces deux cas limites.
  - *Coût et réversibilité* : économise ~10–15 min maintenant ; corrigeable facilement plus tard si besoin.

### Si l'utilisateur ne décide pas

Aucune correction n'est écrite et la réception reste en pause sur `67bbb427`, en attente de savoir sur quel SHA exécuter la fin du rejeu, la plateforme neuve 33.1 et les contrôles automatiques finaux.

### Recommandation

**34.1**, car le correctif est minuscule, très localisé, supprime un vrai défaut observé sur Mac, et son coût marginal est quasi nul puisque les validations finales (`mca-check`, `bin/check_all.sh` et 33.1) n'ont pas encore été lancées sur `67bbb427`.

### Tâches bloquées, tâches qui peuvent avancer

Bloque la poursuite de la réception finale (rejeu restauration, 33.1, validations automatiques finales et demande de fusion) afin de ne pas exécuter les essais sur un SHA qui serait aussitôt remplacé.

*Détails techniques pour l'agent* : `code/internal/platform/ops/backup.go` (`resolveRestoreHelperImage` lignes 208-252 : qualifier `local/` → `docker.io/local/` sur toutes les branches y compris `RESTORE_HELPER_IMAGE` et `DefaultRestoreImage` ; `hasRestoreImage` lignes 271-289 : exiger la référence exacte qualifiée côté runtime `containerd` au lieu d'assimiler `local/` à `docker.io/local/` ; `ensureRestoreHelperImageLoaded` lignes 309-379 : sur `kiac`, vérifier `kiacRestoreImagePresent` sur chaque nœud éligible au lieu de conclure sur le seul cache `Node.status.images`) ; 2 cas C-121 ajoutés dans `code/tests/contract/test_c110_c124_platform_and_pod_cli.py` (tag court seul et inventaire Kubernetes faussement positif prouvant l'absence de `scale --replicas=0` en cas d'échec).

### Décision retenue (utilisateur, 2026-11-29)

Mot pour mot : « 1. 1 ». L'option **34.1** (1.1 dans le chat) est retenue : accord explicite pour un dernier micro-correctif de `code/internal/platform/ops/backup.go` (qualification systématique `local/` → `docker.io/local/` quelle que soit la source, comparaison exacte dans `containerd`, vérification du runtime de chaque nœud éligible sur `kiac` avant tout arrêt de Forgejo) avec deux cas C-121, `platform.go` strictement inchangé, puis unique reconstruction des binaires et images Go et règle de gel ensuite (plus aucun changement de code sauf blocage physique d'une preuve).

## 35. Purger les anciennes images Go obsolètes et dossiers temporaires d'MCA-389 avant la plateforme d'essai neuve (Décision 33.1)

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** De l'espace disque disponible sur votre Mac (`MacStudio1`) avant de créer temporairement la seconde plateforme d'essai Go (`mca389-d3`, Décision 33.1) qui doit prouver l'installation à neuf.
2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - *Ce qui fonctionne déjà* : votre plateforme habituelle (`mca-cluster`) tourne normalement.
   - *Ce que l'on observe* : il ne reste plus que **94 Go libres (91 % du disque utilisé)** sur `/System/Volumes/Data`, contre 261 Go au début des essais réels. Les nombreux builds successifs d'MCA-389 ont laissé **91 images Go** dans Apple `container` (dont **85 anciennes versions obsolètes** qui ne servent plus à rien) ainsi que des dizaines d'anciens dossiers de travail temporaires dans `/tmp/mca389-*`.
   - *Dans quel cas cela devient un problème* : la création de la plateforme d'essai `mca389-d3` (2 machines virtuelles + images chargées + clone de travail) va consommer environ 15 à 25 Go supplémentaires, ce qui rapprocherait dangereusement le Mac de la saturation disque.
3. **Quel problème veut-on résoudre ?** Retrouver une marge confortable d'espace disque sur `MacStudio1` avant l'essai 33.1, sans jamais toucher aux images Python/tierces, au cache hors ligne ni aux sauvegardes.
4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **35.1 (Recommandée, présentée comme 2.1 dans le chat)** : Supprimer uniquement les 85 anciennes images Go obsolètes (`local/mca-*-go:src-*` autres que les 6 du candidat final) dans Apple `container` et les anciens dossiers temporaires `/tmp/mca389-*` ; ne toucher ni au cache hors ligne (`.local/offline-images/`), ni aux sauvegardes (`.local/backups/`), ni à aucune image Python ou tierce.
   - **35.2 (2.2 dans le chat)** : Ne rien supprimer maintenant et lancer la plateforme d'essai 33.1 avec les 94 Go libres actuels (nettoyage éventuel plus tard).

### Situation actuelle et pourquoi c'est à l'utilisateur de décider

Les règles du projet (`AGENTS.md` §1) interdisent toute suppression de fichiers ou d'artefacts sans votre accord explicite.

### Options réalistes

- **35.1 — Purger les anciennes images Go obsolètes et `/tmp/mca389-*` (Recommandée)**
  - *Ce qui se passe* : suppression ciblée des 85 tags obsolètes `local/mca-*-go:src-*` (les 6 images du SHA final restent intactes) et des dossiers jetables `/tmp/mca389-*` ; libère plusieurs dizaines de Go en moins d'une minute.
  - *Pour les développeurs* : aucun impact ; les images actuelles et les preuves dans `.local/state/` restent intégralement conservées.
  - *Pour l'administrateur* : exécution sereine de la plateforme d'essai 33.1 sans risque de disque plein sur le Mac ; aucun geste manuel requis.
  - *Pour les applications qui passent dans la chaîne* : aucun impact (les images Python et tierces ne sont pas touchées).
  - *Coût et réversibilité* : < 1 min ; les anciennes images d'anciens commits non fusionnés n'ont plus d'utilité (reconstructibles depuis Git si jamais nécessaire).
- **35.2 — Ne rien supprimer avant 33.1**
  - *Ce qui se passe* : 33.1 démarre avec 94 Go libres.
  - *Pour les développeurs* : aucun changement.
  - *Pour l'administrateur* : risque que le disque passe sous 65–70 Go libres (93–94 % plein) pendant la création des VM et le chargement des images, voire échoue sur manque d'espace.
  - *Pour les applications qui passent dans la chaîne* : aucun impact tant que le disque ne sature pas.
  - *Coût et réversibilité* : nul maintenant, mais risque d'interruption en cours d'essai.

### Si l'utilisateur ne décide pas

Rien n'est supprimé ; si la réception continue, 33.1 démarre avec 94 Go libres.

### Recommandation

**35.1**, qui est strictement ciblée sur les restes obsolètes d'MCA-389, préserve intégralement les preuves, les sauvegardes et le cache hors ligne, et sécurise l'essai 33.1 sur votre Mac.

### Tâches bloquées, tâches qui peuvent avancer

Ne bloque pas le correctif `backup.go` ni le rejeu sur `mca-cluster` ; sécurise directement le lancement de la plateforme d'essai 33.1.

*Détails techniques pour l'agent* : sur `MacStudio1`, `container image ls` liste 91 images `local/mca-*-go:src-*` (conserver les 6 tags exacts du SHA final et les éventuelles images Python/tierces, ne jamais toucher `.local/offline-images/`, `.local/backups/`, `.local/state/` ni `.local/secrets/`), et supprimer les répertoires obsolètes `/tmp/mca389-*` et `/tmp/mca-389-*` issus des lots antérieurs.

### Décision retenue (utilisateur, 2026-11-29)

Mot pour mot : « 2. 1 ». L'option **35.1** (2.1 dans le chat) est retenue : après le rebuild final de 34.1 et l'archivage des 5 scripts de preuve dans `.local/state/mca389-reception-<SHA>/scripts-archive/`, purger uniquement les entrées `/tmp/mca389-*` et `/tmp/mca-389-*` modifiées il y a plus de 8 heures (en excluant impérativement `/tmp/mca389-venv-modele`) ainsi que les anciennes images `local/mca-*-go:src-*` et `docker.io/local/mca-*-go:src-*` autres que les 6 du SHA final, sans jamais toucher `.local/offline-images/`, `.local/backups/`, `.local/state/`, `.local/secrets/` ni aucune image Python ou tierce.

## 36. Ajout et remise en ordre des projets par la version Go : compléter avant la fusion, ou fusionner avec une limite écrite

Question ouverte par l'avis d'Opus du 2026-11-29 à 22:35 (`checkpoint.md`).

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** De deux gestes d'administrateur faits avec la version Go : « ajouter un projet à la plateforme » et « remettre en ordre tous les projets ». Ce sont les équivalents de `bin/mca-init-day0-kiac_mca.sh --add-project NOM` et `--reconcile-projects`.
2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - *Ce qui fonctionne déjà* :
     - à l'installation, la version Go prépare les projets exactement comme Bash ;
     - à l'ajout, elle inscrit le dépôt dans Woodpecker, pose le webhook et interdit le push direct sur `main`, et Argo CD crée l'application de production. C'est prouvé le 29/11 sur `mca-cluster` et sur `mca389-d3`.
   - **Problème A — un projet ajouté par Go n'est pas pris en charge par MCA.** Le verdict affiche « TOUT FONCTIONNE », mais :
     - MCA ne valide pas le projet et ne le surveille pas ;
     - les comptes du contrôleur et de Renovate n'ont pas accès au dépôt ;
     - la fusion n'est pas réservée à MCA, et un administrateur peut passer outre la protection ;
     - les PR de sécurité de Renovate arrivent sans étiquette ;
     - quand la plateforme est en Pause, le nouveau projet n'est pas mis en pause.

     Le problème se produit à chaque ajout de projet par Go, jamais par Bash.
   - **Problème B — une remise en ordre par Go affaiblit les projets déjà installés.** La protection de `main` de chaque projet, par exemple `demo-app`, est réécrite sans « fusion réservée à MCA » ni « règles appliquées aussi aux administrateurs ». Cela arrive avec la remise en ordre en Go, ou quand on ajoute par Go un projet déjà installé. Une remise en ordre par Bash rétablit la protection.
3. **Quel problème veut-on résoudre ?** Qu'un projet ajouté ou remis en ordre par Go se retrouve dans le même état que par Bash, et que rien n'affaiblisse jamais une protection. C'est la condition pour pouvoir supprimer Python sans effet sur MCA.
4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **36.1 (recommandée)** : compléter la version Go maintenant, sur la branche du ticket. Un test compare tout l'état du dépôt entre les deux versions, puis le geste est rejoué une fois en réel.
   - **36.2** : fusionner tel quel et écrire la limite : pour ajouter ou remettre en ordre un projet, utiliser la commande Bash. La possibilité de supprimer Python du jour au lendemain attend alors un autre ticket.
   - **36.3** : ne corriger que le danger. La version Go refuse ces deux gestes et donne la commande Bash à utiliser ; elle sera complétée plus tard.

### Situation actuelle et pourquoi c'est à l'utilisateur de décider

La règle de gel posée avec la décision 34 interdit tout nouveau changement de code, sauf un défaut qui empêche une preuve en cours. Celui-ci n'en empêche aucune. Le choix engage trois choses qui reviennent à l'utilisateur :
- le périmètre : le remplacement intégral de Python promis par le ticket ;
- la sécurité : la règle « seul MCA fusionne » ;
- la date de la fusion.

Tout code demande en outre son accord explicite (règle n° 1).

### Options réalistes

- **36.1 — Compléter la version Go avant la fusion (recommandée)**
  - *Ce qui se passe* : un lot unique sur `mca-389-tube-migration`.
    - Il porte les étapes manquantes : collaborateurs, étiquettes, fusion en avance rapide, protection complète identique à l'installation, contrôle des dossiers GitOps, contrat local appliqué au cluster avec redémarrage du contrôleur, configuration de Renovate réécrite, validation initiale du projet, Pause reposée et message d'erreur aligné.
    - Le test C-113 est renforcé ; il doit échouer sur `60b4edb4`.
    - Une seule refabrication, puis une preuve réelle sur `mca-cluster` : ajout par Go et validation initiale réussie, remise en ordre par Go sans affaiblissement, retrait par Bash.
    - Enfin, les deux contrôles automatiques complets.
  - *Pour les développeurs* : un projet ajouté par l'une ou l'autre version se comporte de la même façon : ses PR sont validées, fusionnées par MCA et promues.
  - *Pour l'administrateur* : choisir Go ou Bash pour ajouter un projet n'a plus d'effet. La fusion recule d'une soirée environ. Une plateforme est nécessaire pour la preuve (question 37).
  - *Pour les applications qui passent dans la chaîne* : la règle « seul MCA fusionne » s'applique à tous les projets, quelle que soit la version utilisée.
  - *Coût et réversibilité* : estimation à confirmer ; elle suppose que les fonctions Go de l'installation sont réutilisables.
    - De l'ordre de 150 à 250 lignes de Go et de tests.
    - Environ 5 minutes de refabrication.
    - 30 à 45 minutes de preuve réelle.
    - Environ 10 minutes de contrôles automatiques.

    Le lot est réversible sur la branche.
- **36.2 — Fusionner `60b4edb4` tel quel avec une limite écrite**
  - *Ce qui se passe* : fusion après la réponse à 37. Les cases 44 et 45 sont réécrites en excluant ces deux gestes, et la limite est écrite dans la fiche et le fil.
  - *Pour les développeurs* : aucun effet tant que les projets sont ajoutés par Bash. Un projet ajouté par Go n'est pas mené jusqu'à la production par MCA.
  - *Pour l'administrateur* : il doit retenir de passer par Bash pour ces deux gestes. Si un agent, ou le diagnostic Go qui propose cette commande, lance la remise en ordre en Go, les protections sont affaiblies sans alerte.
  - *Pour les applications qui passent dans la chaîne* : sur un projet affaibli, une fusion peut se faire en dehors de MCA.
  - *Coût et réversibilité* : rien maintenant. La correction revient au ticket qui supprimera Python, à créer sur l'accord de l'utilisateur, pour un coût au moins égal.
- **36.3 — Faire refuser ces deux gestes par la version Go**
  - *Ce qui se passe* : un petit correctif fait refuser ces deux commandes par Go, avant toute action, avec un message qui donne la commande Bash. Suivent un test de contrat, une refabrication, les deux contrôles automatiques complets, puis la fusion.
  - *Pour les développeurs* : aucun effet.
  - *Pour l'administrateur* : plus de piège : la version Go dit clairement de passer par Bash pour ce geste. L'interchangeabilité exclut alors ce geste.
  - *Pour les applications qui passent dans la chaîne* : les protections ne sont jamais affaiblies.
  - *Coût et réversibilité* : environ 30 lignes et un test, sans preuve réelle sur une plateforme, puisque le refus a lieu avant toute action. Réversible.

### Si l'utilisateur ne décide pas

Rien n'est écrit ni fusionné, et la branche reste à `60b4edb4`. Les cases 44 et 45 de `issue.md` restent cochées sur une preuve incomplète : il faut les décocher.

### Recommandation

**36.1.** C'est le seul écart connu qui reste entre les deux versions. Il touche la gouvernance, donc la sécurité. Le but du ticket est un remplacement sans aucun effet sur MCA. Enfin, le coût est borné : il s'agit de recopier en Go des étapes que l'installation Go sait déjà faire.

### Tâches bloquées, tâches qui peuvent avancer

- *Bloquées* : la fusion et la clôture.
- *Peuvent avancer* : la question 37, c'est-à-dire l'essai avec des clusters jetables et la réinstallation d'`mca-cluster`, qui sert de banc à 36.1.

*Détails techniques pour l'agent* :
- **Go** : le mode `reconcile` est dans `code/internal/platform/day0/day0.go:425-485`. `setBranchProtection` (`install.go:279-294`) fait un `PATCH` qui met `enable_merge_whitelist` et `apply_to_admins` à faux, ces champs n'ayant pas d'`omitempty`. La protection complète de l'installation est dans `install.go:584-594`, et les collaborateurs, étiquettes et réglages de fusion dans `install.go:571-583`.
- **Bash** : `reconcile_project` est dans `bin/mca-init-day0-kiac_mca.sh:4356-4382`, et le mode `reconcile` dans `6006-6025`. Ce mode appelle `deploy_mca_system`, `contrat_local_appliquer`, `reconcile_activer_projets`, `validate_project_reference` et `plateforme_reappliquer_pause`.
- **Test** : C-113 se trouve dans `code/tests/contract/test_c110_c124_platform_and_pod_cli.py:2981-2989`.
- **Relevés réels** : `.local/state/mca389-reception-60b4edb4d4dfea143a97bc6817fc45f4b18df3c3/rejeu-mca-cluster/after-add-go.log` montre des étiquettes `[]`, `CM_MCA_PROJECTS_HAS_DEMO_VULN=0` et `CM_VALIDATED_PROJECTS=["demo-app"]`.
- **Diagnostic** : la commande est proposée par `code/internal/tools/diagnostichelper/layers.go:2203`.

### Décision retenue (utilisateur, 2026-11-30)

Unifiée dans la question 38 : **38.2 (= 1.2)** retenue (*« 1. 2 ok avec l'unanimité »*). Les défauts d'ajout et de remise en ordre de projet sont corrigés dans le dernier lot de parité (`table-parite.md`, `M01`, `P01`–`P05`).

## 37. Plateforme habituelle `mca-cluster` disparue pendant l'essai 33.1 : la réinstaller, et chercher d'abord la cause ?

Question ouverte par l'avis d'Opus du 2026-11-29 à 22:35 (`checkpoint.md`).

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** De votre plateforme d'essai habituelle sur le Mac Studio, `mca-cluster`, celle de la console et des démonstrations. Après l'essai de la plateforme Go neuve (33.1), elle n'existe plus : ni cluster, ni machines virtuelles. « Démarrer » répond « PANNE : cluster disparu ».
2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - *Ce qui fonctionne* :
     - le dossier du projet est intact : jetons, cache d'images hors ligne et sauvegardes de Forgejo, dont une prise automatiquement le 29/11 à 14:39 UTC ;
     - la plateforme Go d'essai a été installée, vérifiée et désinstallée proprement.
   - *Ce que voit l'utilisateur* : la console ne peut pas démarrer la plateforme. Les adresses `forgejo.local`, `woodpecker.local`, `sonarqube.local` et `argocd.local` pointent vers la plateforme d'essai, qui n'existe plus.
   - *Dans quel cas cela arrive* : la plateforme habituelle était arrêtée de 14:51 à 18:05 UTC, pendant qu'une autre plateforme était créée, utilisée puis supprimée. La même disparition s'était produite le 28/11 dans une situation semblable. La cause n'est pas connue :
     - le code Go ne vise que son propre cluster ;
     - le moteur de conteneurs n'a pas redémarré ;
     - aucun relevé n'a été pris entre l'arrêt et le constat.
3. **Quel problème veut-on résoudre ?**
   - Retrouver la plateforme habituelle en état de marche.
   - Terminer 33.1, qui prévoyait de la vérifier au retour.
   - Savoir si la présence de deux plateformes sur le Mac peut effacer celle qui est arrêtée, ce qui compterait aussi en démonstration.
4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **37.1** : réinstaller tout de suite `mca-cluster`, comme le 28/11, sans chercher la cause.
   - **37.2 (recommandée)** : d'abord un essai de 10 à 15 minutes avec deux petits clusters jetables, sans MCA, pour voir si l'outil `kiac` efface un cluster arrêté quand on en crée ou en supprime un autre ; puis réinstaller comme en 37.1.
   - **37.3** : ne rien réinstaller maintenant.

### Situation actuelle et pourquoi c'est à l'utilisateur de décider

Recréer ou supprimer un cluster est interdit sans la demande explicite de l'utilisateur (`AGENTS.md` §2 : recréation, `kiac delete cluster`). La réinstallation demande en outre deux gestes qui lui reviennent : le mot de passe du Mac pour `/etc/hosts` et la création du jeton Woodpecker.

### Options réalistes

- **37.1 — Réinstaller `mca-cluster` tout de suite**
  - *Ce qui se passe* :
    - le reçu périmé est archivé dans `/tmp` ;
    - le Day-0 Bash recrée le cluster en 5 minutes environ ;
    - l'utilisateur fait ses deux gestes ;
    - `--finalize`, puis vérifications en Bash et en Go.

    Forgejo repart neuf et la démonstration est réinitialisée, sauf si l'utilisateur veut restaurer la sauvegarde du 29/11. Dans ce cas, il faut ensuite supprimer le dépôt témoin qu'elle contient.
  - *Pour les développeurs* : les PR de démonstration repartent de zéro.
  - *Pour l'administrateur* : environ 5 minutes de son temps pour les deux gestes, et une plateforme disponible dans l'heure. La cause reste inconnue, et la disparition peut se reproduire au prochain essai à deux plateformes.
  - *Pour les applications qui passent dans la chaîne* : aucune n'est en production réelle.
  - *Coût et réversibilité* : 20 à 30 minutes de machine. Réversible : c'est une plateforme d'essai.
- **37.2 — Chercher d'abord la cause avec des clusters jetables, puis réinstaller (recommandée)**
  - *Ce qui se passe* :
    - on crée deux petits clusters jetables, sans MCA, et on arrête le premier ;
    - on crée puis on supprime le second, en relevant la liste des conteneurs et des clusters à chaque étape ;
    - à la fin, les clusters jetables sont supprimés.

    Si le premier disparaît, le défaut vient de `kiac` ou d'Apple `container`, en dehors de MCA. Il est signalé à l'utilisateur, sans issue, et on garde une seule plateforme sur le Mac pendant un essai. S'il survit, la cause est ailleurs, et c'est noté. Dans les deux cas, on réinstalle ensuite comme en 37.1.
  - *Pour les développeurs* : comme 37.1.
  - *Pour l'administrateur* : 10 à 15 minutes de machine en plus, sans aucun geste. On sait ensuite si une démonstration à deux plateformes sur un même Mac est sûre.
  - *Pour les applications qui passent dans la chaîne* : aucune n'est en production réelle.
  - *Coût et réversibilité* : faible. L'essai ne touche ni la plateforme habituelle, déjà absente, ni aucun dossier de MCA.
- **37.3 — Ne rien réinstaller maintenant**
  - *Ce qui se passe* : la plateforme habituelle reste absente et 33.1 n'est pas terminé.
  - *Pour les développeurs* : pas de plateforme de démonstration.
  - *Pour l'administrateur* : la console reste inutilisable sur ce Mac. La preuve réelle de 36.1, si elle est retenue, demanderait une plateforme Go jetable, avec les mêmes deux gestes.
  - *Pour les applications qui passent dans la chaîne* : aucune n'est en production réelle.
  - *Coût et réversibilité* : nul maintenant.

### Si l'utilisateur ne décide pas

Rien n'est recréé. La plateforme habituelle reste absente, et `/etc/hosts` continue de pointer vers une adresse qui n'existe plus.

### Recommandation

**37.2.** Pour 10 à 15 minutes de machine, on sait si l'outil de clusters efface une plateforme arrêtée. Sans cette réponse, le prochain essai à deux plateformes peut refaire perdre la plateforme habituelle, en démonstration comme en test. La réinstallation qui suit termine 33.1 et sert de banc à 36.1.

### Tâches bloquées, tâches qui peuvent avancer

- *Bloquées* : la fin de 33.1 et la preuve réelle de 36.1.
- *Peuvent avancer* : le code et les tests de 36.1, s'ils sont retenus.

*Détails techniques pour l'agent* :
- **Journaux** : dans `.local/state/mca389-reception-60b4edb4d4dfea143a97bc6817fc45f4b18df3c3/mca389-d3/`, voir `df-before.log` (3 conteneurs actifs à 14:51Z), `stop-mca-cluster.log` (`STOP_EXIT` vide), `teardown.log` (`No kiac clusters found.` à 18:05:28Z) et `restart-mca-cluster.log`, qui donne la preuve `cluster-disparu` et le contenu de `/etc/hosts`.
- **Moteur** : `container-apiserver` tourne depuis le 28/11 à 11:23 heure de Paris, et `container system logs` ne remonte qu'à 18:05:27Z.
- **Code Go** : `internal/platform/drivers/mac_kiac.go:211-231` et `296-326` ; toutes les commandes `kiac` portent `--name <cluster>`.
- **Réinstallation du 28/11** : `comments.md`, entrée « Préparation d'`mca-cluster` pour le Bloc D1 ». Le reçu périmé avait été archivé dans `/tmp/mca389-old-state/`, et `bin/teardown_mca.sh` n'avait pas été lancé parce qu'il efface le fichier de clé oMLX de MCA.
- **Sauvegarde utilisable** : `.local/backups/forgejo-dump-avant-restauration-20261129-153951.zip`.

### Complément d'enquête du 2026-11-30 (disparitions du 28/11 et du 29/11)

Les vérifications croisées d'Opus et d'Antigravity du 30/11 précisent la situation de la question 37 :

- Les dossiers de conteneurs sur le disque sont vides : les machines ont bien été effacées sur le disque, pas seulement oubliées par l'inventaire.
- **Disparition du 28/11** : un défaut connu du moteur de conteneurs du Mac efface sur le disque tout conteneur qu'il n'arrive pas à recharger au démarrage ; les agents avaient arrêté et redémarré ce moteur au moins deux fois entre le 27/11 soir et le 28/11 matin. Ce sujet fait l'objet de la question 39.
- **Disparition du 29/11** : le moteur de conteneurs n'a jamais redémarré depuis le 28/11 à 11 h 23 ; les machines arrêtées de la plateforme habituelle et le constructeur d'images ont pourtant été effacés entre 15 h 55 et 19 h 05. La cause n'est pas encore prouvée (ni le code MCA ni le binaire de gestion de clusters installé sur le Mac ne contiennent d'appel de nettoyage global des conteneurs arrêtés).
- **Option complémentaire 37.4 (= 2.4 au chat) — Faire uniquement l'essai jetable de 10 minutes d'abord, sans réinstaller tout de suite** :
  - *Ce qui se passe* : un essai court sur un conteneur témoin arrêté et un cluster d'essai sans MCA vérifie l'inventaire après chaque geste (création, reprise, suppression, arrêt du constructeur d'images), puis nettoie ses conteneurs d'essai et s'arrête. La réinstallation de la plateforme habituelle (avec Forgejo neuf, décision 3.1 déjà acquise) attend le résultat de cet essai.
  - *Pour les développeurs* : pas encore de plateforme de démonstration tant que la réinstallation n'est pas lancée.
  - *Pour l'administrateur* : aucun geste manuel pendant l'essai (environ 10 minutes machine) ; il décide ensuite en connaissance de cause quand réinstaller et quelles précautions garder.
  - *Pour les applications qui passent dans la chaîne* : aucun effet (aucune application en production réelle).
  - *Coût et réversibilité* : environ 10 minutes machine, zéro risque (aucun autre conteneur n'existe aujourd'hui sur ce Mac). Entièrement réversible.

### Décision retenue (utilisateur, 2026-11-30)

**Option 37.2 (= 2.1)** retenue (*« 2. 1 »*) : exécuter d'abord l'essai court (~10 min) sur conteneurs jetables pour isoler la cause de la disparition du 29/11, puis réinstaller `mca-cluster` avec un Forgejo neuf (décision **3.1** déjà acquise).

## 38. Étendue du dernier lot de mise en parité Go avant fusion (inclure ou refuser proprement la gouvernance à deux plateformes)

Consigne et met à jour l'arbitrage 1 (unifiant la question 36, la question 38 d'Opus dans `checkpoint.md`, les constats A1–A5 et l'avis conjoint des deux superviseurs dans `table-parite.md` §5).

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** Du périmètre exact du dernier lot de corrections sur la version Go de MCA avant la fusion de la branche de migration. L'objectif est qu'une plateforme installée et administrée avec la version Go offre les mêmes garanties de sécurité, de contrôle et de fonctionnement que la version historique (scripts Bash et Python), sans qu'aucune commande locale ne cache encore un appel aux anciens scripts.
2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - *Ce qui fonctionne déjà* : l'installation de base, la démonstration d'une PR menée par l'IA jusqu'en production, la sauvegarde et la restauration, l'arrêt, le démarrage, l'affichage d'état et les contrôles automatiques sans Python sont prouvés en réel.
   - **Problème A — Sur une plateforme seule (19 écarts relevés par les deux superviseurs)** :
     - la configuration de mise à jour automatique déployée par Go ne détecte pas les failles connues, ne bloque pas les scripts malveillants, ne regroupe pas les mises à jour mineures et inclut des projets non validés ;
     - tant que les anciens scripts sont présents dans le dossier du projet, l'installation Go continue d'utiliser l'ancien script Python pour la base de failles au lieu de son propre programme Go ;
     - la commande de vérification globale en Go saute la moitié des contrôles (qualité du code, webhooks, adresses locales, disques, alignement des images, réseau local, accès Internet) et peut annoncer « tout fonctionne » sur une plateforme dégradée ;
     - ajouter un projet ou remettre en ordre les projets par Go laisse le projet sans validation initiale et affaiblit la protection « seul MCA fusionne » ; la fin d'installation et le rechargement du contrôleur oublient la Pause ; la reprise d'un projet répond « réussi » avant de savoir si la production est rétablie ; en cas de configuration illisible en service, Go relit silencieusement le fichier local ;
     - le diagnostic et la gestion du parc appellent encore en cachette d'anciens scripts locaux (et échouent donc sur une installation 100 % Go).
     Ces défauts arrivent à chaque usage de ces gestes avec la version Go, jamais avec la version historique.
   - **Problème B — Avec deux plateformes en gouvernance partagée (2 écarts)** :
     - les commandes Go qui font suivre un autre Mac ou qui changent de plateforme maître basculent la configuration sans vérifier que les images nécessaires existent localement (ce qui casse les applications de la plateforme), sans nettoyer l'ancienne source ni gérer le tunnel réseau.
     Cela arrive quand deux plateformes ne sont pas au même niveau de version. Sur ce Mac, il n'existe aujourd'hui plus aucune seconde plateforme (toutes ont disparu le 28/11), donc aucune preuve réelle à deux plateformes n'a pu être faite en Go.
3. **Quel problème veut-on résoudre ?** Livrer un dernier lot fermé (21 écarts vérifiés dans `table-parite.md`, avec les corrections convenues entre les deux superviseurs), mettre fin à la boucle des audits successifs, et garantir qu'aucune commande Go ne soit silencieusement incomplète ou dangereuse avant la fusion.
4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **38.1 (= 1.1 au chat) — Tout corriger dans ce lot, y compris la gouvernance à deux plateformes** : la version Go devient complète sur une plateforme et sur deux plateformes ; cela exige de remonter une seconde plateforme sur le Mac pour faire la preuve réelle à deux plateformes avant de fusionner.
   - **38.2 (= 1.2 au chat, recommandée par les deux superviseurs) — Parité complète sur une plateforme + refus propre pour le changement de maître à deux plateformes** : la version Go devient 100 % fiable, autonome et complète sur une plateforme (les 19 écarts du problème A corrigés et prouvés). Pour les deux commandes de bascule entre deux plateformes, la version Go refuse proprement avant de rien modifier et renvoie vers la commande historique qui reste disponible. Aucune seconde plateforme n'est à remonter pour clore ce ticket.
   - **38.3 (= 1.3 au chat) — Ne rien corriger de plus et fusionner tel quel avec des limites écrites** : les défauts du problème A (mises à jour de sécurité, vérification globale incomplète, protection affaiblie, scripts appelés en cachette) restent présents en Go et sont reportés à plus tard.

### Situation actuelle et pourquoi c'est à l'utilisateur de décider

La règle de gel empêche toute modification de code sans accord explicite (règle n° 1 d'`AGENTS.md`). Ce choix engage :
- le **périmètre** fonctionnel livré par MCA-389 (mono-plateforme complet seul ou avec bascule multi-plateforme en Go) ;
- la **sécurité** (détection des failles, blocage des scripts, règle « seul MCA fusionne ») ;
- le **coût et le délai avant fusion** (monter ou non une seconde plateforme sur le Mac et jouer les gestes manuels associés).

### Options réalistes

- **38.1 (= 1.1) — Parité complète 1 + 2 plateformes dans ce lot**
  - *Ce qui se passe* : mise à jour de la table de parité avec les ajustements convenus entre superviseurs, implémentation des 21 écarts en Go typé avec tests qui échouent sur la version actuelle et passent après correction, une seule reconstruction des binaires et images, preuves réelles des seuls parcours modifiés sur la plateforme habituelle puis sur une seconde plateforme montée sur le Mac, puis contrôles automatiques complets.
  - *Pour les développeurs* : comportement identique en Go et en Bash, sur une comme sur deux plateformes.
  - *Pour l'administrateur* : interchangeabilité totale entre Go et Bash partout. En contrepartie, il faut installer une seconde plateforme sur le Mac (avec nouveaux gestes manuels et exposition au risque du 29/11 tant qu'il n'est pas élucidé) et la fusion recule d'environ une journée supplémentaire.
  - *Pour les applications qui passent dans la chaîne* : toutes les sécurités (failles connues, blocage des scripts, protection « seul MCA fusionne », garde-fou d'images avant bascule de maître) sont garanties en Go.
  - *Coût et réversibilité* : 21 écarts à coder et tester + montage/démontage d'une seconde plateforme (environ 2 soirées + gestes manuels). Réversible sur la branche avant fusion.

- **38.2 (= 1.2) — Parité complète mono-plateforme + refus propre et testé pour la bascule à deux plateformes (recommandée)**
  - *Ce qui se passe* : même mise à jour de la table et même correction complète des 19 écarts sur une plateforme (mises à jour de sécurité, autonomie sans scripts cachés, vérification globale complète, ajout/remise en ordre/Pause/reprise/rechargement). Les deux commandes de bascule à deux plateformes en Go refusent explicitement avant toute modification, avec un test qui prouve qu'elles ne touchent pas au cluster et une limite documentée dans la fiche du ticket ; la version historique coexistant dans le dépôt garde cette fonction. Une seule reconstruction, preuves réelles sur une seule plateforme, puis contrôles automatiques complets.
  - *Pour les développeurs* : sur une plateforme, comportement strictement identique entre Go et la version historique.
  - *Pour l'administrateur* : aucune mauvaise surprise ni danger sur une plateforme ; s'il tente la bascule multi-plateforme avec Go, l'outil le bloque proprement et lui indique la commande historique disponible. Pas de seconde plateforme à installer ni à maintenir pour clore le ticket.
  - *Pour les applications qui passent dans la chaîne* : toutes les sécurités de MCA MCS sont garanties sur la plateforme ; le risque de casser les applications lors d'une bascule multi-plateforme est supprimé puisque Go refuse.
  - *Coût et réversibilité* : 19 écarts + 2 refus testés, sans seconde plateforme ni gestes manuels supplémentaires (environ 1 soirée à 1 soirée et demie). Réversible ; le portage complet de ces 2 commandes pourra être fait plus tard sur un banc à deux Mac.

- **38.3 (= 1.3) — Fusionner la version actuelle telle quelle avec des limites écrites**
  - *Ce qui se passe* : aucun nouveau code ; les limites sont inscrites dans la fiche du ticket.
  - *Pour les développeurs* : une plateforme installée en Go ne crée pas les PR de sécurité attendues et peut laisser passer un projet non validé.
  - *Pour l'administrateur* : la vérification globale en Go reste incomplète, certains diagnostics échouent sans les anciens scripts, et la remise en ordre en Go affaiblit les protections.
  - *Pour les applications qui passent dans la chaîne* : exposition directe aux défauts de sécurité et de gouvernance dès qu'on utilise la version Go.
  - *Coût et réversibilité* : nul maintenant, mais reporte tout le travail à un futur ticket et empêche de considérer la version Go comme remplaçante fiable.

### Si l'utilisateur ne décide pas

Aucun fichier de code n'est modifié, la table de parité reste en statut de proposition, et la branche reste gelée sans fusion.

### Recommandation

**38.2 (= 1.2)** (recommandation conjointe d'Opus et d'Antigravity). Elle garantit une version Go irréprochable, autonome et sans piège sur une plateforme, supprime le danger sur deux plateformes par un refus propre et testé, respecte le cadre preuve de concept (règle n° 4 d'`AGENTS.md`) et évite de reconstruire artificiellement une seconde plateforme sur le Mac uniquement pour clore ce ticket alors que la version historique reste coexistante. Cette recommandation ne vaut pas feu vert d'implémentation.

### Tâches bloquées, tâches qui peuvent avancer

- *Bloquées* : mise au propre finale de la table de parité comme cahier des charges fermé, planification (`plan.md` / `supervision.md`) puis implémentation du dernier lot et fusion.
- *Peuvent avancer* : la décision sur la plateforme habituelle et l'essai jetable (question 37 / question 2), ainsi que les règles de travail (question 39 / question 4).

*Détails techniques pour l'agent* :
- Cahier des charges détaillé et avis des superviseurs : `table-parite.md` (ajustements convenus en §5 : passage à 21 écarts avec `O03` en garde-fou §1, §4.2 comportemental `C-146` en `SCRIPT_COUNT=0` + `grep` appels d'exécution, chapeau Zone 2 « 9 familles manquantes sur 18 », `P01` testé par égalité `jq -S`, `P02` étendu à `governance_ext.go:1510-1526`, `O01` étendu à l'appel SSH `layers.go:1897`, banc §4.5 et réserve §3).
- Les 2 entrées multi-plateformes concernées par 38.1 vs 38.2 : `G01` (`day0 --governance-follow`) et `G02` (`day0 --governance-switch`) dans `code/internal/platform/day0/governance.go:845-1080`.

### Décision retenue (utilisateur, 2026-11-30)

**Option 38.2 (= 1.2)** retenue (*« 1. 2 ok avec l'unanimité »*) : cahier des charges fermé de `table-parite.md` consolidé avec les trois avis (Opus, Codex, Antigravity) — **21 écarts mono-plateforme** (dont `P06` et `P07`) + **refus propre et testé** avant toute action pour toutes les entrées de bascule multi-plateforme (`--governance-follow NOM`, `--governance-follow self`, `--governance-switch`, `--governance-master`, `gitops-lan master`, forme `ALIAS:` de `--cache-from`), avec mise à jour du cas `C-115` correspondant et conservation de la bascule multi-plateforme côté Bash coexistant.

## 39. Interdire aux agents d'arrêter ou de redémarrer le moteur de conteneurs quand des plateformes existent sur le Mac

Question ouverte à la suite de l'enquête d'Opus du 2026-11-30 sur la disparition du 28/11 (`comments.md`).

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** Des gestes techniques que les agents font parfois sur le moteur de conteneurs du Mac pendant le développement ou les tests, lorsqu'une ou plusieurs plateformes MCA sont installées sur ce Mac.
2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - *Ce qui fonctionne déjà* : démarrer et arrêter une plateforme MCA elle-même (sans toucher au moteur global du Mac) fonctionne normalement.
   - *Ce que voit l'utilisateur* : le 28/11, les trois plateformes présentes sur le Mac (`mca-cluster`, `mca-studio`, `test-gitops-1-mca-cluster`) ont toutes disparu du disque en même temps.
   - *Dans quel cas précis cela arrive* : un défaut connu du moteur de conteneurs d'Apple efface définitivement sur le disque tout conteneur qu'il ne parvient pas à recharger lorsqu'on arrête puis redémarre ce moteur global. Entre le 27/11 soir et le 28/11 matin, les agents avaient arrêté puis relancé ce moteur au moins deux fois alors que les machines des trois plateformes étaient à l'intérieur. Cela n'arrive pas tant que le moteur global reste démarré.
3. **Quel problème veut-on résoudre ?** Éviter qu'un agent ne déclenche à nouveau la perte complète de vos plateformes sur le Mac par un redémarrage du moteur de conteneurs.
4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **39.1 (= 4.1 au chat, recommandée)** : ajouter une règle permanente interdisant aux agents d'arrêter ou redémarrer le moteur de conteneurs sans votre accord explicite dès qu'au moins une plateforme existe sur le Mac (règle inscrite dans `AGENTS.md`).
   - **39.2 (= 4.2 au chat)** : ne pas poser de règle permanente et laisser les agents libres de redémarrer le moteur s'ils le jugent utile.

### Situation actuelle et pourquoi c'est à l'utilisateur de décider

Aujourd'hui, `AGENTS.md` §2 interdit de détruire un cluster mais ne interdit pas explicitement d'arrêter le moteur de conteneurs du Mac. Ajouter une règle permanente de comportement des agents et de protection du poste de travail relève de la décision de l'utilisateur (risque irréversible de perte de plateformes locales).

### Options réalistes

- **39.1 (= 4.1) — Poser la règle permanente d'interdiction dans `AGENTS.md` (recommandée)**
  - *Ce qui se passe* : ajout d'une ligne claire dans `AGENTS.md` §2 interdisant tout arrêt ou redémarrage du moteur de conteneurs sans demande explicite de l'utilisateur lorsqu'un cluster existe ; le changement est commité et poussé sur `main`.
  - *Pour les développeurs* : aucun impact.
  - *Pour l'administrateur* : protège immédiatement toute future plateforme réinstallée sur le Mac contre le défaut connu au démarrage du moteur ; si un redémarrage du moteur est vraiment nécessaire un jour, l'agent demande d'abord l'accord explicite.
  - *Pour les applications qui passent dans la chaîne* : aucune perte inopinée de l'environnement de démonstration.
  - *Coût et réversibilité* : quasi nul (une ligne de documentation, aucun test de code). Entièrement réversible lorsque le défaut amont d'Apple sera corrigé et installé.

- **39.2 (= 4.2) — Ne pas poser de règle permanente**
  - *Ce qui se passe* : rien n'est changé dans `AGENTS.md`.
  - *Pour les développeurs* : aucun impact.
  - *Pour l'administrateur* : un prochain agent confronté à une lenteur ou un nettoyage sur le Mac peut relancer un arrêt/redémarrage du moteur et provoquer à nouveau la disparition de toutes les plateformes présentes.
  - *Pour les applications qui passent dans la chaîne* : risque persistant de perte de la plateforme de démonstration.
  - *Coût et réversibilité* : nul maintenant, coût élevé en cas de nouvelle disparition (réinstallation complète et gestes manuels).

### Si l'utilisateur ne décide pas

Aucune règle n'est ajoutée ; le risque qu'un agent redémarre le moteur de conteneurs persiste.

### Recommandation

**39.1 (= 4.1).** Coût nul, protection immédiate contre un défaut amont avéré et non corrigé dans la version installée sur le Mac.

### Tâches bloquées, tâches qui peuvent avancer

- *Bloquées* : aucune tâche technique, mais la règle sécurise la future réinstallation d'`mca-cluster`.
- *Peuvent avancer* : toutes les autres décisions d'MCA-389.

*Détails techniques pour l'agent* :
- Défaut amont : Apple `container` (signalé sous les numéros 2033 et 2127, encore reproduit en 1.7.1, présent dans la 1.5.0 installée sur `MacStudio1`). Commande à interdire sans accord explicite dès que `kiac get clusters` ou `container ls -a` n'est pas vide : `container system stop` / `container system restart`.
- Fichier cible si 39.1 retenue : `AGENTS.md` §2 (plus rappel dans `.claude/settings.json` si l'utilisateur le souhaite ultérieurement).

### Décision retenue (utilisateur, 2026-11-30)

**Option 39.1 (= 4.1)** retenue (*« 4. 1 »*) : règle permanente ajoutée immédiatement dans `AGENTS.md` §2 interdisant `container system stop` et `container system restart` sans demande explicite de l'utilisateur dès qu'au moins un cluster `kiac` ou conteneur de plateforme existe sur le Mac.

## 40. Messages des commandes Go qui conseillent encore d'anciens scripts dans une installation 100 % Go

Question ouverte par l'avis d'Opus du 2026-11-30 (`table-parite.md` §5).

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** Des messages d'aide et des commandes « à lancer ensuite » affichés à l'écran par les outils Go (par exemple après un diagnostic, un ajout de projet ou une vérification), lorsque MCA est installé uniquement avec les binaires Go, sans les anciens scripts Bash ni Python.
2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - *Ce qui fonctionne déjà* : une fois les appels internes cachés supprimés (sujet de la question 38), les commandes Go exécutent bien tout leur travail sans aucun ancien script.
   - *Ce que voit l'utilisateur* : certains messages affichés à l'écran continuent de suggérer de taper une ancienne commande de script (par exemple « Contrôle conseillé : `bin/mca-init-day0-kiac_mca.sh --verify` » ou une commande de reprise en `.sh`). Si l'utilisateur copie-colle cette ligne dans un dossier 100 % Go où ces scripts n'existent pas, la commande dit « fichier introuvable ».
   - *Dans quel cas précis cela arrive* : uniquement dans une installation où les anciens scripts ont été retirés. Tant que les anciens scripts et les binaires Go coexistent dans le dépôt (comme après fusion d'MCA-389), la commande conseillée fonctionne encore.
3. **Quel problème veut-on résoudre ?** Décider si ce toilettage des textes affichés doit être fait dès maintenant dans le dernier lot d'MCA-389, ou laissé pour le moment où les anciens scripts seront retirés.
4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **40.1 (= 5.1 au chat, recommandée par les deux superviseurs)** : ne pas modifier ces messages dans ce lot (rester sur la parité fonctionnelle stricte) et traiter leur réécriture lors du retrait futur des anciens scripts.
   - **40.2 (= 5.2 au chat)** : inclure dans le dernier lot d'MCA-389 la réécriture des messages affichés par les outils Go pour qu'ils conseillent toujours les commandes Go (et jamais un fichier `.sh`).

### Situation actuelle et pourquoi c'est à l'utilisateur de décider

En parité stricte, les messages actuels reproduisent exactement ceux de la version historique (les tests de contrat existants vérifient d'ailleurs une partie de ces textes). Modifier plus de 200 lignes de messages change ce que voit l'administrateur à l'écran et élargit le périmètre et le risque de casser des tests existants : c'est donc un arbitrage de périmètre qui revient à l'utilisateur.

### Options réalistes

- **40.1 (= 5.1) — Laisser hors de ce lot et garder la parité stricte des messages (recommandée)**
  - *Ce qui se passe* : seuls les vrais appels exécutés à des scripts sont éliminés dans ce lot ; les textes affichés restent alignés sur la version historique tant que les deux versions coexistent dans le dépôt.
  - *Pour les développeurs* : aucun changement.
  - *Pour l'administrateur* : tant que les anciens scripts restent présents dans le dépôt, les commandes conseillées à l'écran fonctionnent toutes ; dans un essai isolé sans scripts, il sait utiliser la commande Go équivalente.
  - *Pour les applications qui passent dans la chaîne* : aucun effet.
  - *Coût et réversibilité* : nul maintenant, aucun risque de casser les tests de parité de sortie existants. Réversible ultérieurement au moment où les anciens scripts seront supprimés.

- **40.2 (= 5.2) — Réécrire tous les messages conseillant des scripts dans ce lot**
  - *Ce qui se passe* : audit et réécriture de l'ensemble des messages d'aide et de remédiation dans les outils Go (console, opérations, diagnostic, Day-0), et adaptation des tests de contrat qui comparent les sorties texte entre les deux versions.
  - *Pour les développeurs* : aucun changement.
  - *Pour l'administrateur* : même dans un dossier 100 % Go sans aucun script, chaque commande suggérée à l'écran peut être copiée-collée telle quelle.
  - *Pour les applications qui passent dans la chaîne* : aucun effet.
  - *Coût et réversibilité* : touche environ 260 lignes réparties dans plusieurs paquets Go + mise à jour des tests de comparaison de sorties ; rallonge le dernier lot et crée un écart volontaire de texte entre les deux versions tant qu'elles coexistent. Réversible sur la branche.

### Si l'utilisateur ne décide pas

Les messages ne sont pas touchés dans ce lot (comportement 40.1 par défaut, conforme à la parité stricte).

### Recommandation

**40.1 (= 5.1)** (recommandation conjointe d'Opus et d'Antigravity). C'est hors parité fonctionnelle stricte, les anciens scripts coexistent encore dans le dépôt après MCA-389, et la règle n° 4 d'`AGENTS.md` (preuve de concept, pas de perfectionnement hors besoin immédiat) recommande de garder le dernier lot concentré sur les vrais écarts fonctionnels.

### Tâches bloquées, tâches qui peuvent avancer

- *Bloquées* : rien n'est bloqué, sauf l'intégration éventuelle de ce point dans le périmètre de la table de parité si 40.2 est choisie.
- *Peuvent avancer* : toutes les autres décisions et travaux d'MCA-389.

*Détails techniques pour l'agent* :
- Exemples relevés sur `60b4edb4` : `code/internal/tools/diagnostichelper/layers.go:1509` (`bin/platform_mca.sh production`) et `:1515` (`bin/acceptance_mca.sh hold`), sortie `mca389-d3/project-add-remove-go-clean.log:38` (`bin/mca-init-day0-kiac_mca.sh --verify`), plus ~260 occurrences textuelles dans `console`, `platform/ops`, `day0`, `diagnostichelper`.

### Décision retenue (utilisateur, 2026-11-30)

**Option 40.1 (= 5.1)** retenue (*« 5. 1 »*) : les messages affichés par les commandes Go qui conseillent encore d'anciens scripts restent hors de ce lot de parité stricte tant que les deux versions coexistent.

## 41. Ce que la vérification Go dit de la base des failles de Renovate

Question posée par Codex à la remise pour audit (`comments.md`, 2026-11-30 14:13, question 1), reprise et complétée par Claude (Opus 5.5, supervision) le 2026-11-30 : la question d'origine ne couvrait que l'état inconnu, alors que le cas le plus utile est celui d'une base gardée sans mise à jour. Questions 41 à 43 = questions 1 à 3 du chat du 2026-11-30 après-midi.

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** Du contrôle de santé de la plateforme (« Vérifier », `--verify`). L'administrateur y lit, entre autres, si la base des failles connues dont Renovate se sert pour ouvrir les PR de sécurité est à jour. La plateforme garde sa propre copie de cette base, téléchargée depuis github.com, pour que les PR de sécurité continuent même quand github.com ne répond pas.
2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - *Ce qui fonctionne déjà* : dans les deux versions, une base de plus de 12 heures fait échouer la vérification, et une base à jour est affichée comme réussie, avec sa version.
   - **Problème A — base gardée sans mise à jour.** Quand le dernier passage de Renovate n'a pas pu rafraîchir la base (github.com injoignable ou qui limite les téléchargements) et que la base a moins de 12 heures, la version Bash affiche un avertissement : « base de failles gardée sans mise à jour, version X (âge N h ; seuil d'alerte 12 h) : raison ». La version Go affiche « ✔ base de failles gardée, version X », sans âge, sans raison et sans avertissement. L'administrateur ne l'apprend avec Go qu'à la 12e heure, quand la vérification échoue. Ce cas n'arrive ni avec une base à jour, ni au-delà de 12 heures.
   - **Problème B — état inconnu.** Quand le dernier passage terminé de Renovate n'a rien noté sur la base (plateforme neuve où Renovate n'a pas encore tourné, ou passage antérieur à cette fonction), la version Bash ajoute la réserve « état de sa base de failles inconnu » ; la version Go n'affiche rien. Constaté le 30/11 sur `mca-cluster`, sur le même état : trois réserves pour Go, quatre pour Bash. Verdict et code de sortie identiques.
   - **Problème C — pas de base gardée.** La version Bash dit pourquoi et ce que cela entraîne (« Renovate télécharge lui-même, une coupure de github.com fermerait de nouveau les PR de sécurité ») ; la version Go dit seulement « aucune base de failles gardée ».
3. **Quel problème veut-on résoudre ?** Décider si, avant la fusion, la vérification Go doit donner sur la base des failles les mêmes informations que la version Bash. Cette rubrique ne fait pas partie des 23 lignes du lot fermé de `table-parite.md` : elle appartient aux neuf familles que le Go jouait déjà avant ce lot, et que personne n'avait comparées ligne à ligne.
4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **41.1 (= 1.1 au chat, recommandée) — Compléter la vérification Go** : dans les trois cas, la version Go affiche les mêmes avertissements et réserves que la version Bash, avec l'âge, le seuil et la raison.
   - **41.2 (= 1.2 au chat) — Laisser en l'état** : l'écart est écrit comme connu dans le ticket et sera traité au retrait de la version Bash.

### Situation actuelle et pourquoi c'est à l'utilisateur de décider

Le lot est fermé par votre décision du 2026-11-30 pour arrêter la boucle des audits (`table-parite.md` §4). Ajouter cette rubrique étend ce lot : une demande qui revient sur une consigne déjà donnée se fait confirmer (règle n° 3 d'`AGENTS.md`). Le sujet touche à la sécurité, puisqu'il dit à l'administrateur si les PR de sécurité reposent sur une base fraîche.

### Options réalistes

- **41.1 (= 1.1) — Compléter la vérification Go (recommandée)**
  - *Ce qui se passe* : correction dans le lot F1 de la clôture, avant la fabrication finale ; tests qui échouent sur `0d6d5c50` et passent après ; la preuve réelle est le passage Go puis Bash déjà prévu sur le même état.
  - *Pour les développeurs* : rien ne change.
  - *Pour l'administrateur* : même information quelle que soit la version. Il sait dès la vérification que la base n'a pas été rafraîchie, depuis combien d'heures et pourquoi, sans attendre l'échec de la 12e heure.
  - *Pour les applications qui passent dans la chaîne* : aucun effet sur ce qui est déployé. L'administrateur est prévenu plus tôt qu'une faille publiée entre-temps peut ne pas encore déclencher de PR de sécurité.
  - *Coût et réversibilité* : une trentaine de lignes Go, leurs tests et deux cas de contrat ; la fabrication finale et le passage réel étant déjà nécessaires, rien d'autre ; de l'ordre d'une heure. Réversible sur la branche.

- **41.2 (= 1.2) — Laisser en l'état**
  - *Ce qui se passe* : aucun code ; l'écart est écrit dans le fil et dans `commands.md`.
  - *Pour les développeurs* : rien ne change.
  - *Pour l'administrateur* : avec la version Go, une base qui n'a pas pu être rafraîchie paraît saine jusqu'à la 12e heure ; sur une plateforme neuve, une réserve de moins qu'avec Bash.
  - *Pour les applications qui passent dans la chaîne* : les PR de sécurité sont les mêmes (la base est la même) ; seule l'information de l'administrateur diffère.
  - *Coût et réversibilité* : nul aujourd'hui ; à reprendre au retrait de la version Bash.

### Si l'utilisateur ne décide pas

Le lot F1 de la clôture traite seulement le pare-feu (retenu sans question, `plan.md`, section « Clôture »). La fabrication finale (lot F2) attend les réponses aux questions 41 et 42, qui décident du code à fabriquer. Sans réponse, rien n'est fabriqué ni fusionné.

### Recommandation

**41.1 (= 1.1).** Le ticket demande que la version Go remplace la version Bash « avec a minima la même efficacité » (`issue.md`). Ici, c'est une information de sécurité qui disparaît. Le coût est marginal, puisque la fabrication finale et le passage réel restent à faire. Cette recommandation n'est pas un feu vert.

### Tâches bloquées, tâches qui peuvent avancer

- *Bloquées* : fabrication finale (F2) et tout ce qui suit.
- *Peuvent avancer* : le correctif du pare-feu (F1.a) et le suivi.

*Détails techniques pour l'agent* :
- Référence : `renovate_base_failles`, `bin/mca-init-day0-kiac_mca.sh:4606-4627`, et son appel `:4713-4721` (base non évaluée quand `.renovate.alert == true` et `last_status == "stale-db"`). Âge : `floor((now − (published // installed)) / 3600)`, `?` si illisible ; seuil `alert_hours`, 12 par défaut.
- Go à `0d6d5c50` : `code/internal/platform/day0/verify.go:429-436` (tous les champs utiles existent déjà dans la structure, `verify.go:149-156`).
- Preuve : `.local/state/mca389-reception-0d6d5c5095229fdf04a8c73799b6eb98975d76a6/verify-bash.log` (réserve « état de sa base de failles inconnu »), absente de `verify-go.log`.

### Décision retenue (utilisateur, 2026-11-30)

**Option 41.1 (= 1.1)** retenue : *« 1. 1 je ne comprends pas comment ça se fait que ça a été écarté ? J'ai bien demandé d'avoir une version GO du code qui a été développé pour cette plate-forme en python et bash ... »*. Règle qui en découle pour tout le ticket : un effet observable de la référence Bash/Python absent de la version Go est un défaut à corriger, jamais une extension de périmètre à arbitrer. Restent seules hors de la version Go les exclusions déjà décidées : partie « Tests » (décision 24), bascule entre deux plateformes (décision 38.2), messages qui conseillent d'anciens scripts (décision 40.1).

## 42. Rappel des mots de passe administrateur par défaut dans les résumés Go

Relevé par Claude (Opus 5.5, supervision) le 2026-11-30 en comparant les deux vérifications faites sur le même état.

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** Du résumé affiché à la fin de l'installation, de la finalisation et de la vérification. La version Bash y rappelle, quand c'est le cas : « ⚠ Mots de passe administrateur PAR DÉFAUT en service (Forgejo ci-admin et/ou SonarQube admin) », puis comment les changer pour une installation durable.
2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - *Ce qui fonctionne déjà* : les deux versions installent et vérifient la plateforme avec les mêmes mots de passe.
   - *Ce que voit l'utilisateur* : la version Go n'affiche jamais ce rappel.
   - *Dans quel cas* : sur toutes nos plateformes d'essai, qui gardent les valeurs par défaut (règle n° 4 d'`AGENTS.md`). Le cas ne se présente pas si les deux mots de passe ont été changés. Le verdict et le code de sortie ne changent pas.
3. **Quel problème veut-on résoudre ?** Décider si la version Go doit afficher ce rappel avant la fusion. Il ne fait pas partie des 23 lignes du lot fermé.
4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **42.1 (= 2.1 au chat, recommandée) — Ajouter le rappel** : la version Go l'affiche dans les mêmes cas et avec les mêmes lignes que la version Bash.
   - **42.2 (= 2.2 au chat) — Ne rien ajouter** : l'écart est écrit comme connu.

### Situation actuelle et pourquoi c'est à l'utilisateur de décider

Même raison que la question 41 : extension du lot fermé (règle n° 3 d'`AGENTS.md`), sur un message de sécurité.

### Options réalistes

- **42.1 (= 2.1) — Ajouter le rappel (recommandée)**
  - *Ce qui se passe* : correction dans le lot F1, avant la fabrication finale ; tests rouge puis vert ; le rappel est vu dans le passage réel déjà prévu.
  - *Pour les développeurs* : rien ne change.
  - *Pour l'administrateur* : même rappel quelle que soit la version ; en démonstration, il apparaît en fin de résumé, comme avec Bash aujourd'hui.
  - *Pour les applications qui passent dans la chaîne* : aucun effet.
  - *Coût et réversibilité* : une dizaine de lignes et leurs tests, moins d'une heure. Réversible sur la branche.

- **42.2 (= 2.2) — Ne rien ajouter**
  - *Ce qui se passe* : aucun code ; l'écart est écrit dans le fil et dans `commands.md`.
  - *Pour les développeurs* : rien ne change.
  - *Pour l'administrateur* : avec Go, aucun rappel. En preuve de concept, les valeurs par défaut sont voulues ; l'oubli ne gênerait qu'une future installation durable.
  - *Pour les applications qui passent dans la chaîne* : aucun effet.
  - *Coût et réversibilité* : nul.

### Si l'utilisateur ne décide pas

Comme pour la question 41 : la fabrication finale attend la réponse ; rien n'est fabriqué ni fusionné.

### Recommandation

**42.1 (= 2.1)** : rappel de sécurité présent dans la version remplacée, pour un coût minime. Cette recommandation n'est pas un feu vert.

### Tâches bloquées, tâches qui peuvent avancer

- *Bloquées* : fabrication finale (F2) et la suite.
- *Peuvent avancer* : F1.a (pare-feu), F1.b si la question 41 est tranchée.

*Détails techniques pour l'agent* :
- Référence : `print_summary`, `bin/mca-init-day0-kiac_mca.sh:5436-5458` ; condition `ADMIN_PASS = ChangeMe123!` ou `SONAR_ADMIN_PASS = SonarChangeMe123!` ; appelé en fin de script (`:6121`) et à l'échec de la finalisation (`:5983`).
- Go : aucun résumé n'affiche ce rappel (`git grep "PAR DÉFAUT" -- 'code/internal/**/*.go'` ne trouve que le motif de la console, `code/internal/console/deroule.go:112`). Résumés Go : `PrintSummary`, appelé dans `day0.go:350-353, 542` et `install.go:1582-1662`.
- Preuve : `verify-bash.log` de la réception `0d6d5c50` (avant-dernière section), absent de `verify-go.log`.

### Décision retenue (utilisateur, 2026-11-30)

**Option 42.1 (= 2.1)** retenue (*« 2. 1 »*).

## 43. Mode d'emploi de la version Go pour l'administrateur

Relevé par Claude (Opus 5.5, supervision) le 2026-11-30 en préparant la clôture.

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** De ce que doit savoir l'administrateur, vous puis toute personne qui reprendra MCA, pour se servir de la version Go après la fusion : fabriquer les programmes Go, lancer la console Go et les commandes Go, revenir à la version Bash, et connaître ce que la version Go ne fait pas (partie « Tests », bascule entre deux plateformes, messages qui citent encore d'anciens scripts).
2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - *Ce qui fonctionne déjà* : la version Go est complète dans le périmètre du ticket, et le mode d'emploi du banc de tests explique comment fabriquer les programmes.
   - *Ce que voit l'utilisateur* : aucun manuel de `docs/` ne mentionne la version Go. La table des 62 commandes du ticket ne donne pas la commande Go correspondante.
   - *Dans quel cas* : dès la fusion, pour quiconque veut utiliser la version Go sans relire le ticket. La règle du ticket interdit de modifier les manuels existants, ce qui exclut de compléter `docs/manuals/commands/all-commands.md`, lu par la console Python.
3. **Quel problème veut-on résoudre ?** Décider où et quand écrire ce mode d'emploi.
4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **43.1 (= 3.1 au chat, recommandée) — Une page nouvelle dans `docs/`** : `docs/manuals/commands/go-version.md`, publiée sur `main` juste après la fusion, avec une ligne de renvoi dans `README.md`. Aucun manuel existant n'est modifié.
   - **43.2 (= 3.2 au chat) — Rien dans `docs/` avant le retrait de la version Bash** : le mode d'emploi reste dans le ticket (colonne « commande Go » ajoutée à `commands.md`).

### Situation actuelle et pourquoi c'est à l'utilisateur de décider

La règle d'`AGENTS.md` §6.7 demande une documentation à jour. La règle du ticket fige la version Bash/Python, manuels compris. Une page nouvelle ne modifie rien d'existant, mais elle ajoute la version Go à la documentation du produit : c'est un choix de périmètre et d'exploitation.

### Options réalistes

- **43.1 (= 3.1) — Page nouvelle publiée après la fusion (recommandée)**
  - *Ce qui se passe* : au lot F5, juste après la fusion, un commit de documentation ajoute la page et la ligne de `README.md`. Contenu : fabriquer le kit, où sont les programmes, lancer la console Go, équivalents Go des commandes du périmètre, passage d'une version à l'autre processus par processus, limites (partie « Tests », bascule entre deux plateformes, messages qui citent des scripts).
  - *Pour les développeurs* : rien ne change.
  - *Pour l'administrateur* : un seul endroit pour savoir utiliser la version Go et ses limites.
  - *Pour les applications qui passent dans la chaîne* : aucun effet.
  - *Coût et réversibilité* : une page d'environ 80 lignes, une demi-heure, aucun test de code (documentation seule). Réversible.

- **43.2 (= 3.2) — Mode d'emploi gardé dans le ticket**
  - *Ce qui se passe* : `commands.md` reçoit la commande Go de chaque ligne ; `docs/` ne change pas.
  - *Pour les développeurs* : rien ne change.
  - *Pour l'administrateur* : il doit connaître le ticket ; un nouveau venu ne sait pas que la version Go existe.
  - *Pour les applications qui passent dans la chaîne* : aucun effet.
  - *Coût et réversibilité* : faible aujourd'hui ; la page de `docs/` sera à écrire au retrait de la version Bash.

### Si l'utilisateur ne décide pas

La fusion peut avoir lieu sans la page ; la documentation reste celle de la version Bash et le mode d'emploi de la version Go n'est que dans le ticket.

### Recommandation

**43.1 (= 3.1)** : le ticket livre une version utilisable « indifféremment » ; sans mode d'emploi hors du ticket, elle ne l'est que pour qui a suivi le ticket. Cette recommandation n'est pas un feu vert.

### Tâches bloquées, tâches qui peuvent avancer

- *Bloquées* : la seule étape « documentation » du lot F5.
- *Peuvent avancer* : F1 à F4.

*Détails techniques pour l'agent* :
- `git grep -l "mca-go\|version Go" origin/main -- docs README.md` ne trouve aucune page sur la version Go (seules des mentions sans rapport).
- Mode d'emploi du banc : `code/tests/contract/README.md` (branche), qui donne la commande de fabrication hors ligne.
- Le critère d'intangibilité (`table-parite.md` §4.3) interdit tout changement de `docs/` sur la branche : la page se publie donc sur `main`, après la fusion.

### Décision retenue (utilisateur, 2026-11-30)

**Option 43.1 (= 3.1)** retenue (*« 3. 1 »*).

## 44. Contrôler, avant la fusion, que la version Go fait tout ce que fait la version Bash/Python pour les 45 commandes déjà reçues

Ouverte par Claude (Opus 5.5, supervision) le 2026-11-30 à la suite de la décision 41.1. Question 44 = question 4 du chat.

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** Des 45 commandes du périmètre qui ne faisaient pas partie du dernier lot : sauvegarde, restauration, démarrage, arrêt, Pause, Production, état de la plateforme, installation du poste, désinstallation, contrôles de gouvernance, retrait d'un projet, etc. Elles sont déclarées « prouvées » parce que le banc de contrats compare, sur ses cas, ce que font Go et Python/Bash.
2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - *Ce qui fonctionne déjà* : sur les cas que le banc joue, Go et Python/Bash donnent le même résultat. Les parcours réels déjà faits (restauration, démarrage, état, installation et désinstallation d'une plateforme d'essai) ont réussi.
   - *Ce que l'on a constaté* : le banc ne joue pas tout. Deux informations absentes du Go viennent de familles réputées prouvées : le pare-feu macOS dans le contrôle du réseau local, et l'état de la base des failles dans la vérification. Le rapport du banc lui-même classe plusieurs contrats « partiels » et plusieurs commandes « sans cas ». Personne n'a relu ces 45 commandes en confrontant, ligne à ligne, le code Bash/Python au code Go.
   - *Dans quel cas* : un avertissement, un contrôle ou un effet que la version Bash produit et que le Go a oublié ne se voit qu'en utilisant la commande Go dans la situation précise qui le déclenche. Tant que la version Bash reste dans le dépôt, on peut toujours revenir à elle ; le jour où elle sera retirée, l'oubli deviendra une perte.
3. **Quel problème veut-on résoudre ?** Avoir l'assurance, promise par le ticket, que la version Bash/Python pourra être retirée « du jour au lendemain » sans rien perdre, et pas seulement sur les 17 commandes du dernier lot.
4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **44.1 (= 4.1 au chat, recommandée) — Relecture complète avant la fusion** : un relecteur d'une autre famille de modèles que les auteurs du code Go confronte, commande par commande, la référence au code Go et dresse la liste de tout ce qui manque. Tout ce qu'il trouve est corrigé dans le lot F1, avant la fabrication finale.
   - **44.2 (= 4.2 au chat) — Pas de relecture complète** : on s'en tient aux contrats, aux preuves déjà faites et aux corrections déjà connues. Les oublis éventuels seront découverts à l'usage ou au moment du retrait de la version Bash.

### Situation actuelle et pourquoi c'est à l'utilisateur de décider

La décision 41.1 dit quoi faire d'un écart trouvé : le corriger. Elle ne dit pas jusqu'où chercher avant la fusion. Chercher partout a un coût et un délai réels, et rouvre une relecture sur des commandes déclarées reçues.

### Options réalistes

- **44.1 (= 4.1) — Relecture complète avant la fusion (recommandée)**
  - *Ce qui se passe* : un lot F0 de lecture seule, avant F1. Le relecteur suit `commands.md` commande par commande ; pour chacune il lit le code Bash/Python appelé et le code Go correspondant, et note chaque effet de la référence absent ou différent en Go : contrôle fait ou non, statut, avertissement, information affichée, fichier ou objet écrit, code de sortie. Le résultat, `parite-hors-lot.md` dans le ticket, liste chaque écart avec la ligne de référence et la ligne Go. Le lot F1 les corrige tous, avec tests ; F3 rejoue en réel les seules commandes touchées.
  - *Pour les développeurs* : rien ne change.
  - *Pour l'administrateur* : l'assurance que la version Go fait tout ce que fait la version Bash dans le périmètre, et une liste écrite de ce qui a été vérifié.
  - *Pour les applications qui passent dans la chaîne* : aucun effet direct ; moins de risque qu'un garde-fou de la chaîne manque en Go.
  - *Coût et réversibilité* : la relecture porte sur environ 12 000 lignes de Bash et 6 000 lignes de Python d'outils, hors partie « Tests » : une session de relecteur, de l'ordre d'une demi-journée. Les corrections dépendent de ce qui sera trouvé, ce qui ne se chiffre qu'après F0 ; la fusion recule d'environ un jour si la liste est courte. Réversible.

- **44.2 (= 4.2) — Pas de relecture complète**
  - *Ce qui se passe* : F1 à F4 tels que prévus.
  - *Pour les développeurs* : rien ne change.
  - *Pour l'administrateur* : la fusion arrive plus tôt. Les deux versions restent disponibles ; un oubli du Go se contourne en utilisant la commande Bash, mais il faudra le trouver avant de retirer la version Bash.
  - *Pour les applications qui passent dans la chaîne* : aucun effet tant que la version Bash est là.
  - *Coût et réversibilité* : nul aujourd'hui ; la relecture reste à faire avant tout retrait de la version Bash.

### Si l'utilisateur ne décide pas

F1 commence par les corrections déjà connues ; la fabrication finale (F2) attend la réponse, car 44.1 ajouterait des corrections avant elle.

### Recommandation

**44.1 (= 4.1)**. Le ticket promet un retrait de la version Bash sans surprise, et les deux écarts trouvés aujourd'hui viennent justement de commandes réputées prouvées. Cette recommandation n'est pas un feu vert.

### Tâches bloquées, tâches qui peuvent avancer

- *Bloquées* : F2 et la suite.
- *Peuvent avancer* : F1 sur les corrections déjà connues.

*Détails techniques pour l'agent* :
- Rapport du banc à `0d6d5c50` (`contracts-go.log`) : « CONTRATS PARTIELS (39) », « COMMANDES SANS CAS » sur la sélection jouée.
- Taille de la référence : `wc -l bin/*.sh` → 11 738 lignes ; `code/mca/tools/*.py *.sh` → 5 775 lignes ; partie « Tests » exclue selon `tests-perimeter.md`.
- Choix du relecteur d'après `docs/model-perfs.md` §4 (« spécification contre le code ») : Claude Fable 5.2, sinon Claude Opus 5.5 ; jamais l'auteur du code Go (Codex, Antigravity).

## Question 45 — Comment reprendre l’installation si oMLX refuse la clé attribuée à MCA ?

**Contexte.** Sur un Mac où oMLX est déjà installé, la clé prévue pour MCA peut avoir été révoquée ou remplacée. La référence Bash récupère alors la clé principale dans les réglages privés d’oMLX. Le Day-0 distribue ensuite le contenu du fichier de clé de MCA aux agents. Le manuel des règles de gestion décrit ce comportement hérité d’MCA-313. L’exécuteur suspend le portage de cette récupération automatique après un refus. Le Mac neuf et le cas d’une clé valide restent dans H127.

**45.1 — Demander une clé attribuée à MCA.** En cas de refus, l’installateur attend au terminal que l’administrateur fournisse une clé valide. Sans terminal, il rend un verdict rouge et précise le geste de reprise. Le projet peut éprouver les deux cas avec des valeurs factices. Pour l’administrateur, un geste est nécessaire quand l’accès de MCA a changé. Les agents reçoivent la clé fournie pour leur usage. Cette variante réutilise la saisie masquée de H129 et reste réversible.

**45.2 — Arrêter l’installation et la relancer après correction.** L’installateur indique à l’administrateur comment remplacer la clé attribuée à MCA et s’arrête. L’administrateur relance l’installation après le remplacement. Les applications attendent cette relance. La variante demande une branche de traitement plus courte et reste réversible.

**Sans décision.** Les contrôles indépendants avancent. La parité de H127 pour la reprise après un refus et la réception complète de F1-5 restent ouvertes. Recommandation de l’exécuteur : 45.1 pour terminer la reprise dans le terminal déjà ouvert. Une réponse à cette question modifierait explicitement l’attendu de H127 pour ce seul cas.

Détails techniques pour l’agent : `bin/setup_mca.sh`, fonctions `omlx_assurer_cle` et `omlx_saisir_cle`. Aucun essai sur une installation réelle.

**45.3 — Faire comme la version Bash (option ajoutée par la supervision le 2026-11-30, dictée par la règle de complétude).** Quand oMLX refuse la clé de MCA, l’installation prend la clé inscrite dans les réglages d’oMLX, l’écrit dans le fichier de clé de MCA (l’ancien fichier est gardé sous `api_key.avant-mca.<date>`), la revérifie et continue. Si les réglages n’ont aucune clé, ou si oMLX refuse aussi celle-là, elle s’arrête avec la marche à suivre. L’essai à blanc l’annonce. *Développeurs* : rien ne change. *Administrateur* : aucun geste, même résultat qu’en Bash. *Applications* : aucun délai. *Coût* : faible, éprouvé avec des réglages factices. *Réversibilité* : totale. C’est le comportement écrit dans les règles de gestion (ligne « oMLX installé par MCA », MCA-313), que la branche ne peut pas modifier (`docs/` et `bin/` protégés) ; 45.1 et 45.2 auraient créé un écart entre les deux versions. Le gain de sécurité de 45.1 est faible : quand MCA installe oMLX lui-même, la clé de MCA est déjà la clé des réglages (`bin/setup_mca.sh:683-693`).

**Décision de l’utilisateur (2026-11-30 21:54) : « 45. 3 ».** Option 45.3 retenue. La version Go porte `omlx_assurer_cle` (`bin/setup_mca.sh:748-760`) et l’annonce de l’essai à blanc (`:338`) à l’identique ; c’est le dernier point de H127 dans F1-5. La règle de gestion ne change pas.

## Question 46 — Comment obtenir la preuve réelle de M02 malgré les deux PR ouvertes de demo-app ?

**Contexte.** M02 est la ligne de `table-parite.md` où la version Go de `day0 --resume-project` attend désormais la remise en production du projet, comme la version Bash. La preuve réelle demande un projet arrêté après un vrai retour arrière, puis sa reprise jusqu’au verdict final. Pour provoquer ce retour arrière sur le projet jetable demo-vuln, il faut ouvrir une fenêtre de Production. Le 1er décembre, le précontrôle de l’essai s’est arrêté : demo-app avait deux PR Renovate ouvertes en validation, nº 2 (mises à jour npm mineures) et nº 3 (express 5). Pendant la fenêtre, le contrôleur les aurait traitées aussi, et demo-app aurait pu changer de version.

**46.1 — Fermer les deux PR sans les fusionner pendant l’essai.** demo-app ne change pas. L’essai se joue isolé sur demo-vuln, puis demo-vuln est retiré.

**46.2 — Laisser les deux PR aboutir pendant une fenêtre de Production, avant l’essai.** demo-app peut passer à express 5, ou subir lui-même un retour arrière.

**46.3 — Renoncer à la preuve réelle.** Le banc et le refus constaté en réel suffisent ; le critère de fermeture nº 5 change.

**Décision de l’utilisateur (2026-12-01) : « Question 1 = a ».** Option 46.1 retenue. Précision de la supervision, dictée par `AGENTS.md` §2 (modification temporaire toujours annulée) : les deux PR sont rouvertes à la fin de l’essai, sur les mêmes branches et les mêmes commits. Renovate traite une PR fermée sans fusion comme un refus de cette mise à jour : il ne recréerait pas la PR d’express 5. Si le passage de Renovate lancé par la fenêtre de Production a supprimé une de leurs branches, elle est recréée à la même tête avant la réouverture. La reprise est jouée par la version Go seule, chemin modifié ; la référence Bash n’a pas changé et ne se rejoue pas (MCA-350). Prompt : `supervision.md`, lot « F3-M02 ».

## Question 47 (= Question 1 au chat, 2026-12-02) — Accepter la mise à jour de Renovate dans la version historique et autoriser la fusion d’MCA-389 sur `main` ?

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?**
   De la mise en service sur la branche principale (`main`) de toute la version Go livrée par MCA-389, qui s’accompagne d’un correctif rendu nécessaire en cours d’essai : la mise à jour de l’outil de détection de failles Renovate (de `41.173.1` vers `44.264.1`), l’ajout de la permission de lecture d’organisation sur son jeton d’accès Forgejo et la mise à jour du cache local d’images sur le Mac.

2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - **Ce qui fonctionne déjà** : la nouvelle version Go et la version historique passent 100 % de leurs contrôles automatiques, la fusion se fait sans conflit, et la plateforme de test (`mca-cluster`) tourne déjà avec le nouveau Renovate qui ouvre de nouveau des PR de sécurité.
   - **Problème A (écart de règle de périmètre)** : MCA-389 prévoyait initialement de ne toucher à aucun fichier de la version historique. Pour débloquer les essais réels (l’ancien Renovate rejetait la base publique de failles OSV), quatre fichiers existants ont été modifiés sur la branche, ainsi que le cache local d’images. De plus, les trois questions posées oralement le 1er décembre pour valider ce changement n’ont pas été consignées par écrit dans le ticket.
   - **Problème B (désalignement actuel de `main`)** : tant que cette branche n’est pas fusionnée, la branche principale (`main`) continue d’attendre l’ancien Renovate qui ne détecte plus les failles, et son propre contrôle de vérification de la plateforme échoue sur le banc actuel.

3. **Quel problème veut-on résoudre ?**
   Rendre de nouveau la branche principale cohérente avec la plateforme de test et capable de produire des PR de sécurité dans les deux versions (historique et Go), tout en actant explicitement et proprement la dérogation à l’intangibilité initiale avant de clore le ticket.

4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **47.1 (= 1.1, recommandée) — Accepter les quatre fichiers modifiés (Renovate `44.264.1` et jeton élargi) et autoriser la fusion sur `main` (clôture F5)** : la version Go entre sur `main`, la version historique retrouve la détection de failles, le contrôle de la plateforme sur `main` redevient vert aussitôt après la fusion, la documentation d’usage Go est publiée et le ticket est clos.
   - **47.2 (= 1.2) — Retirer les modifications de la version historique avant de fusionner** : on conserve intacte la version historique sur `main` et on ne fusionne que le code Go ; la version historique reste toutefois incapable d’ouvrir des PR de sécurité et le contrôle de la plateforme sur `main` reste rouge jusqu’à un correctif séparé.
   - **47.3 (= 1.3) — Différer la fusion pour ajouter d’abord des essais complémentaires** (essai réel de renouvellement automatique du jeton, test comportemental sur le script historique, précontrôle Renovate sur la nouvelle version) : `main` reste désaligné avec la plateforme et bloqué pendant ce délai supplémentaire.

### Situation actuelle

Les quatre vérifications indépendantes du 2 décembre 2026 confirment que le candidat `df1bfaef` est 100 % vert aux contrôles automatiques, sans conflit de fusion, et que la plateforme de test fonctionne en Renovate `44.264.1` alors que `main` attend encore `41.173.1`.

### Question et pourquoi c'est à l'utilisateur de décider

Acceptes-tu explicitement la dérogation à l’intangibilité pour ces quatre fichiers historiques et la fusion de `mca-389-tube-migration` sur `main` ? Seul l’utilisateur peut autoriser une fusion (`AGENTS.md` §1) et une exception à une règle de périmètre qu’il a lui-même posée.

### Options réalistes

- **47.1 (= 1.1, recommandée) — Accepter la mise à jour Renovate dans le périmètre et fusionner F5**
  - *Ce qui se passe* : consignation des trois décisions du 1er décembre dans `design.md`, mise à jour de `issue.md` et `commands.md`, fusion sans avance rapide sur `main`, vérification immédiate de la plateforme depuis `main`, publication de la page d’usage Go (décision 43.1), archivage du ticket dans `past/` et suppression de la branche fusionnée.
  - *Pour les développeurs* : les PR de sécurité Renovate fonctionnent de nouveau de bout en bout.
  - *Pour l'administrateur* : `main` et le banc de test sont de nouveau alignés ; le contrôle complet depuis `main` redevient vert ; les deux versions (Go et historique) sont immédiatement disponibles avec leur mode d’emploi.
  - *Pour les applications qui passent dans la chaîne* : aucune interruption ; reprise normale des correctifs de sécurité.
  - *Coût et réversibilité* : environ 20 minutes, zéro suite de code à rejouer (MCA-350) ; réversible par `git revert` du commit de fusion.

- **47.2 (= 1.2) — Retirer les modifications de la version historique avant fusion**
  - *Ce qui se passe* : un commit supplémentaire retire les 4 modifications de la version historique sur la branche, puis il faut rejouer le contrôle complet avant de fusionner ; `main` reste en Renovate `41.173.1`.
  - *Pour les développeurs* : pas de PR de sécurité tant qu’un autre ticket ne met pas à jour Renovate.
  - *Pour l'administrateur* : le contrôle de la plateforme sur `main` reste en échec et le cache local reste incohérent avec `main`.
  - *Pour les applications qui passent dans la chaîne* : pas de détection OSV sur la version historique.
  - *Coût et réversibilité* : un tour complet de tests (~30–40 min) plus un futur ticket de mise à jour Renovate ; réversible.

- **47.3 (= 1.3) — Différer la fusion le temps de preuves complémentaires**
  - *Ce qui se passe* : la branche reste ouverte ; des tests supplémentaires sont conçus et exécutés avant toute fusion.
  - *Pour les développeurs* : aucun changement immédiat.
  - *Pour l'administrateur* : `main` reste rouge au contrôle de la plateforme et la clôture d’MCA-389 est repoussée.
  - *Pour les applications qui passent dans la chaîne* : aucun gain direct pour une preuve de concept déjà validée.
  - *Coût et réversibilité* : une demi-journée ou plus selon les essais choisis ; réversible.

### Si l'utilisateur ne décide pas

Aucune fusion n’est exécutée. `main` reste désaligné avec la plateforme de test (contrôle en échec) et le ticket reste ouvert dans `issues/present/`.

### Recommandation

**47.1 (= 1.1)**. Le changement de Renovate est techniquement indispensable pour que la démonstration de sécurité fonctionne, il est déjà prouvé en réel sur la plateforme, et la fusion rétablit immédiatement l’alignement de `main`. Cette recommandation n’est pas un feu vert.

### Tâches bloquées, tâches qui peuvent avancer

- *Bloquées* : fusion F5, documentation 43.1, archivage du ticket dans `past/`, suppression de la branche.
- *Peuvent avancer* : aucune autre action tant que l’utilisateur n’a pas tranché.

*Détails techniques pour l'agent* :
- Candidat : `origin/mca-389-tube-migration` = `df1bfaefae89461143403c0ad426127bda612d97`.
- 4 fichiers existants modifiés depuis `08b483c1` : `bin/mca-init-day0-kiac_mca.sh`, `bin/offline_images_download_script_kiac_mca.sh`, `code/tests/gouvernance_fixture.sh`, `docs/product/requirements.md`.
- Cache local actualisé le 2026-12-01 à 20:57 : `.local/offline-images/` (`ghcr.io_renovatebot_renovate_44.264.1.tar`, `images.txt`, `versions.lock`, `SHA256SUMS`).
- Contrôle post-fusion immédiat sur `main` : `bin/mca-init-day0-kiac_mca.sh --verify` (`EXIT=0` attendu).

## Question 48 (= Question 2 au chat, 2026-12-02) — Reconstruire les six images conteneurs Go sur le commit final avant de clore le ticket ?

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?**
   Des six images conteneurs prêtes à l’emploi de la version Go stockées localement sur le Mac de test (contrôleur, restauration, Renovate, porte Sonar, worker de réparation et worker d’interface).

2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - **Ce qui fonctionne déjà** : les 54 programmes Go sur le Mac ont bien été reconstruits sur le dernier commit, et le code métier embarqué dans les 6 images conteneurs n’a pas changé depuis le commit précédent.
   - **Problème observé** : lors du tout dernier correctif (qui ne touchait que le script historique), les 54 programmes ont été reconstruits mais pas les 6 images conteneurs. Les fichiers d’empreinte des images sur le Mac pointent donc vers la fabrication précédente (de 21 h) au lieu de la dernière (de 23 h 17). Cela arrive dès qu’on vérifie la correspondance entre les programmes du kit et leurs images, et contredit formellement le critère de clôture nº 4.

3. **Quel problème veut-on résoudre ?**
   Avoir un kit local Go 100 % cohérent (54 programmes et 6 images issus exactement du même commit final) afin de satisfaire intégralement les critères de clôture du ticket.

4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **48.1 (= 2.1, recommandée) — Reconstruire les six images Go sur le commit final avant la clôture** : en quelques minutes, sans toucher à git ni rejouer aucun test, les six images et leurs fichiers d’empreinte s’alignent exactement sur les 54 programmes finaux.
   - **48.2 (= 2.2) — Conserver les six images Go déjà présentes** : aucune attente aujourd’hui et même comportement fonctionnel, mais les empreintes locales restent décalées par rapport aux exécutables finaux et le critère nº 4 reste formellement partiel.

### Situation actuelle

Les 6 fichiers `*-image.ref` sous `.local/bin/mca-go/` datent de 20:59–21:02 (`17118d39`) alors que `MANIFEST.sha256` et les 54 exécutables datent de 23:17 (`df1bfaef`). Le code embarqué dans les 6 images est fonctionnellement identique (seule la révision VCS intégrée dans les binaires diffère).

### Question et pourquoi c'est à l'utilisateur de décider

Veux-tu exécuter cette reconstruction rapide des 6 images Go avant de clore le ticket, ou accepter l’écart de forme ? Toute exécution sur le poste demande l’accord de l’utilisateur (règle n° 1).

### Options réalistes

- **48.1 (= 2.1, recommandée) — Reconstruire les 6 images Go sur `df1bfaef`**
  - *Ce qui se passe* : reconstruction des 6 images depuis les binaires Linux déjà compilés et vérification du kit ; aucun code modifié, aucun test ni essai réel à rejouer.
  - *Pour les développeurs* : aucun impact.
  - *Pour l'administrateur* : kit local intégralement aligné sur la version fusionnée, zéro doute sur les empreintes lors d’une future utilisation ou démonstration Go.
  - *Pour les applications qui passent dans la chaîne* : aucun impact sur la plateforme actuelle.
  - *Coût et réversibilité* : quelques minutes sur le Mac ; entièrement réversible.

- **48.2 (= 2.2) — Garder les 6 images de `17118d39`**
  - *Ce qui se passe* : rien n’est reconstruit ; on note l’écart de forme dans la clôture.
  - *Pour les développeurs* : aucun impact.
  - *Pour l'administrateur* : les images fonctionnent à l’identique, mais leurs empreintes ne correspondent pas aux exécutables compilés sur disque.
  - *Pour les applications qui passent dans la chaîne* : aucun impact.
  - *Coût et réversibilité* : coût nul ; reconstructible à tout moment plus tard.

### Si l'utilisateur ne décide pas

Les 6 images restent sur l’empreinte `17118d39` et le critère nº 4 reste incomplet.

### Recommandation

**48.1 (= 2.1)**. Coût minimal (quelques minutes, zéro risque, aucun test à rejouer) pour rendre le kit local et le critère nº 4 irréprochables. Cette recommandation n’est pas un feu vert.

### Tâches bloquées, tâches qui peuvent avancer

- *Bloquées* : levée du critère nº 4.
- *Peuvent avancer* : la fusion git elle-même (le kit est hors git dans `.local/`).

*Détails techniques pour l'agent* :
- Commande sur `df1bfaef` (ou juste après fusion sur `main`, même arbre `code/`) : `(cd code && go run ./cmd/mca-build -images-only && go run ./cmd/mca-build -verify)`.
- Rappel : `code/cmd/mca-build/main.go` (`verifyManifest`) ne contrôle que `MANIFEST.sha256` ; vérifier aussi que les 6 fichiers `.local/bin/mca-go/*-image.ref` portent bien les empreintes calculées (`d0c16cfa03abdf4f`, `8062aca1806d9d6c`, `1b66dca0f40e3665`, `ed6e520f9de404e0`, `3e62d06fee93a8b7`, `afc5ba95601f6559`) et sont présents dans `container image ls`.

## Question 49 (= Question 3 au chat, 2026-12-02) — Supprimer aussi l’ancienne branche orpheline `origin/mca-389-local-ssh-note` à la clôture ?

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?**
   Du nettoyage des branches GitHub liées au ticket MCA-389 au moment de sa clôture. En plus de la branche de travail principale (`mca-389-tube-migration`), une ancienne branche documentaire du 22 novembre (`origin/mca-389-local-ssh-note`) existe encore sur GitHub.

2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - **Ce qui fonctionne déjà** : la clôture F5 prévoit déjà de supprimer la branche principale `mca-389-tube-migration` après fusion et de conserver `mca-404-tests-go`.
   - **Problème observé** : `origin/mca-389-local-ssh-note` contient un unique commit ancien sur deux fichiers préparatoires déplacés depuis longtemps ; la laisser en place laisse une branche morte rattachée à un ticket clos.

3. **Quel problème veut-on résoudre ?**
   Laisser le dépôt GitHub propre après la clôture d’MCA-389, sans supprimer une branche sans accord explicite.

4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **49.1 (= 3.1, recommandée) — Supprimer `origin/mca-389-local-ssh-note` lors de la clôture F5** : plus aucune branche orpheline d’MCA-389 ne reste sur le dépôt (`mca-404-tests-go` reste intacte).
   - **49.2 (= 3.2) — Conserver `origin/mca-389-local-ssh-note`** : seule la branche principale `mca-389-tube-migration` est supprimée après fusion.

### Situation actuelle

`origin/mca-389-local-ssh-note` pointe sur `2e8af30b` (22 novembre 2026, deux fichiers dans `issues/future/0389/` : `comments.md` et `migration-plan.md`).

### Question et pourquoi c'est à l'utilisateur de décider

Autorises-tu la suppression de la branche distante `origin/mca-389-local-ssh-note` lors du nettoyage F5 ? La règle permanente interdit toute suppression sans demande explicite (`AGENTS.md` §1).

### Options réalistes

- **49.1 (= 3.1, recommandée) — Supprimer `origin/mca-389-local-ssh-note` à la clôture**
  - *Ce qui se passe* : suppression de la branche distante obsolète en même temps que `mca-389-tube-migration`.
  - *Pour les développeurs* : liste des branches plus lisible.
  - *Pour l'administrateur* : plus de branche résiduelle associée à un ticket archivé.
  - *Pour les applications qui passent dans la chaîne* : aucun effet.
  - *Coût et réversibilité* : immédiat ; peu réversible à distance une fois purgée, mais le commit ne porte aucun code (uniquement 8 lignes préparatoires du 22/11).

- **49.2 (= 3.2) — Conserver `origin/mca-389-local-ssh-note`**
  - *Ce qui se passe* : la branche reste sur GitHub.
  - *Pour les développeurs / administrateur / applications* : aucun effet fonctionnel, une branche morte subsiste.
  - *Coût et réversibilité* : nul ; supprimable plus tard.

### Si l'utilisateur ne décide pas

La branche `origin/mca-389-local-ssh-note` est conservée.

### Recommandation

**49.1 (= 3.1)**. Branche préparatoire obsolète sans code, plus aucune utilité après clôture d’MCA-389. Cette recommandation n’est pas un feu vert.

### Tâches bloquées, tâches qui peuvent avancer

- *Bloquées* : aucune.
- *Peuvent avancer* : toute la clôture F5 indépendamment de ce nettoyage.

*Détails techniques pour l'agent* :
- Commit unique : `2e8af30b04a7824fb649142d217dbd9478df1f92` (`issues/future/0389/comments.md`, `issues/future/0389/migration-plan.md`).
- Commande si 49.1 : `git push origin --delete mca-389-local-ssh-note`.

## Décisions 47.1, 48.1 et 49.1 retenues le 2 décembre 2026

> J’approuve les options 1.1, 2.1 et 3.1 des arbitrages d’MCA-389 (questions 47, 48 et 49 de design.md) :
> - 1.1 : j’accepte explicitement la dérogation sur les 4 fichiers existants modifiés pour Renovate 44.264.1 et read:organization (et la mise à jour de .local/offline-images/) et j’autorise la fusion F5 de origin/mca-389-tube-migration (df1bfaefae89461143403c0ad426127bda612d97) sur main ;
> - 2.1 : j’autorise la reconstruction des 6 images Go sur df1bfaef (-images-only et -verify) sans rejouer aucun test ni essai réel ;
> - 3.1 : j’autorise la suppression des branches mca-389-tube-migration et origin/mca-389-local-ssh-note après fusion (en laissant mca-404-tests-go intacte).

### Trace des questions du 1er décembre 2026

Les questions sont reformulées à partir des traces de l’intervention. La réponse de l’utilisateur est citée mot pour mot.

1. Comment rétablir la détection OSV sur le banc ? Réponse 1.2. Passer à Renovate `44.264.1` pour les deux versions et actualiser les archives et l’index de `.local/offline-images/` pour cette version.
2. Quelle permission donner à Renovate quand Forgejo refuse la lecture de l’organisation ? Réponse 2.1. Ajouter la portée `read:organization` au jeton Renovate.
3. Faut-il ouvrir un ticket séparé pour le correctif ? Réponse de l’utilisateur. Le correctif reste dans MCA-389.

> 1. 2 — 2. 1 — 3. NON ! on reste sur le 389

La décision 47.1 confirme explicitement le périmètre des quatre fichiers existants et la mise à jour du cache.

— Codex (GPT-6, OpenAI)
