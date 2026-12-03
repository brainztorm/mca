# CLI_PLAN_REALISATION — plan de réalisation de la console MCA (phase 2 de `CLI_PLAN.md`)

> **Noms de commandes (note du 29/10/2026, T90)** : ce document a été écrit avant le renommage en anglais du 28/10 (T83, D23 : l'ancien nom n'existe plus). Correspondance : `remise-a-zero` → `reset`, `quitter` → `quit`, `projet ajouter|retirer` → `project add|remove`, `etat` → `status`, `panne` → `fault`, `retenue` → `hold`, `accelerer` → `fast`, `tempo off` → `./pace_mca.sh off`, `recette_mca.sh` → `acceptance_mca.sh`, `remise_a_zero_mca.sh` → `reset_mca.sh` (niveaux `acceptance`, `platform`, `all`). Les identifiants internes du catalogue de la console (`remise-a-zero-recette`, `recette-quitter`…) n'ont pas changé. Référence à jour : `ALL_COMMANDS.md`.

> **Statut** : **version 2.1** (21/10/2026), après les relectures de Fable ([`legacy/CLI_PLAN_REALISATION_FABLE.md`](legacy/CLI_PLAN_REALISATION_FABLE.md)) et
> d'Argon ([`legacy/CLI_PLAN_REALISATION_ARGON.md`](legacy/CLI_PLAN_REALISATION_ARGON.md)), vérifiées dans le code et intégrées (bilan : §13), puis une
> vérification indépendante de la version 2 (références au code et cohérence entre documents ; corrections : §13.2).
> **État** : les phases 3 et 4 sont livrées et validées ; la phase 5 (lancer les commandes depuis la liste, lots L5.1 à L5.5) est livrée, dans l'attente de la
> validation de l'utilisateur ; la phase 6 n'est pas commencée. Chaque phase ne démarre que sur accord explicite de l'utilisateur (règle n° 1 d'[`AGENTS.md`](AGENTS.md)).
> **Ce document est la référence des agents qui coderont** : arborescence, formats, comportements, lots, critères d'acceptation, tests.
> Le *pourquoi* (choix du framework, principes P1 à P10, revues croisées) est dans [`CLI_PLAN.md`](CLI_PLAN.md).
> Marqueurs : `[Vérifié]` constaté dans le code (fichier:ligne) ; `[À vérifier Lx.y]` à confirmer pendant le lot indiqué ; `[Choix]`
> décision de conception prise ici.

---

## 1. Périmètre

| Phase de `CLI_PLAN.md` | Ce qui est livré | Critère de fin |
|---|---|---|
| **3 — structure et liste des commandes** | La console s'ouvre sur un menu principal ; l'écran « Commandes » liste **toutes** les commandes d'`ALL_COMMANDS.md` et, pour celle sous le curseur, affiche ses informations ; l'écran « Recette » liste les tests ; « Recette rapide / Quick Start UAT » y est sélectionnable et, lancé, affiche « Ce test sera effectivement lancé lorsque la phase 4 sera implémentée » ; on navigue et on revient en arrière. **Aucune commande n'est lancée** depuis la console dans cette phase (décision de l'utilisateur) | L'utilisateur peut : (1) parcourir la liste des commandes avec les flèches ; (2) voir s'afficher les informations de la commande sélectionnée ; (3) ouvrir le sous-menu « Recette » ; (4) y choisir et lancer « Recette rapide / Quick Start UAT », qui affiche « Ce test sera effectivement lancé lorsque la phase 4 sera implémentée » sans rien exécuter |
| **4 — Quick Start UAT de bout en bout** (objectif prioritaire) | Depuis « Recette », lancer le Quick Start : remise à zéro préalable, tempo, contrôle de conformité, vérification de l'état de départ, enregistrement de `demo-break`, suivi en direct étape par étape (5.1 à 5.10), verdict, remise en état. Chaque commande lancée explique ce qu'elle fait à la plateforme (P10). Rendu « fil » en texte pur (`--fil`, `--json`, **sans** l'environnement de Textual) et écran Textual | L'agent puis l'utilisateur jouent le Quick Start en entier depuis la console |
| **5 — lancer toutes les commandes depuis la liste** | Dans « Commandes », Entrée sur une commande lançable : formulaire des paramètres, **une seule** confirmation selon le risque (🟢 aucune ; 🟠 « Lancer ? (o/n) » ; 🔴 la question du script lui-même), écran « Exécution » en direct (ou terminal rendu au script pour les commandes à saisie), code de sortie, durée, journal, historique de la session (§7, « Phase 5 ») | Chaque commande lancée depuis la console donne le même code et la même sortie qu'en terminal ; aucune 🔴 sans confirmation ; invariant exécuté sur les scripts concernés |

**Hors périmètre** : les autres scénarios du plan de recette (phase 6) ;
toute modification du contrôleur, des pipelines, des manifestes ou du Day-0.

**Décisions qui s'imposent** (registre `ARCHITECTURE_ET_DECISIONS.md` §4.2) :
- **D16 = A** : Textual, version épinglée, dans `.venv-console/` ; le noyau n'utilise que la bibliothèque standard de Python.
- **D17 = A+**, précisée : une commande 🔴 n'est jamais lancée sans **une** confirmation, et une seule. Un test de recette est unitaire
  (P9) : **sa remise à zéro préalable et son « Quitter le test » de fin font partie du test** : la première est
  `./reset_mca.sh acceptance`, le second `./acceptance_mca.sh quit` (T77 : la même remise à zéro, puis la **Pause** ; comme à l'étape 8 du plan de recette, il retire aussi `demo-break` et remet les délais normaux).
  « Lancer le test ? » (modes `--fil` / `--json`) ou, dans l'écran, le bouton « Mettre en place le test » de la présentation confirme la remise à zéro préalable (ce qu'elle efface est annoncé) ; « Quitter le test maintenant ? » (Quitter le test) confirme
  celle de fin. Pour cette **seule** commande, et dans ces deux cas seulement, la console transmet `CONFIRM_RECETTE=1` ; elle ne passe
  **jamais** `--oui`, `CONFIRM_DESTROY` ni `CONFIRM_RESET`.
- **T61 = oui** : `project remove` et `remise-a-zero` demandent une confirmation quand l'utilisateur les tape lui-même (lot L4.1).
- **P9** (un test est unitaire) et **P10** (chaque commande lancée par un test explique ce qu'elle change) : `CLI_PLAN.md` §4.1.

## 2. Faits de départ [Vérifié le 21/10/2026]

| Fait | Preuve | Utilisé par |
|---|---|---|
| `etat --json` est assemblé par `projet_etat` : PR (`limit=10`, porté à 30 en L4.2), issues (`limit=50`), état du contrôleur (`state_json`, lu dans le pod), image et pods prêts de la production, préproductions, dernier Job Renovate, Jobs de réparation ; mis en forme par une **liste blanche** | `acceptance_mca.sh:579-602`, `:343` ; `mca/recette/etat_format.py:19-54` | L4.2 |
| Le relevé exige le cluster (`need_cluster`) ; 1,24 s sur `demo-app` ; sur un projet **absent** (`demo-break` non enregistré) : `EXIT=0`, `pull_requests = []`, `dette = null`, `production = {}`, `issue_dette = []` | `acceptance_mca.sh:583` ; mesures du 21/10 | L4.2, L4.6 (état de départ) |
| Les tâches du relevé (`taches`) ne contiennent **pas** la raison d'une escalade : seulement `pr, etat, tentatives, digest, promotion, degrade` ; le contrôleur l'enregistre pourtant dans la tâche (`stop_reason`), par exemple « plafond de 3 tentatives de correction atteint » | `etat_format.py:34-36` ; `mca_controller.py:452`, `:1092`, `:1284` | L4.2 (champ `raison`) |
| La rubrique `pannes` du relevé est un **texte** (lignes « ✔ normal » / « ⚠ COUPÉ », puis « → aucune panne simulée en cours ») ; `issue_dette[].etat` est l'état brut de Forgejo (`open` / `closed`), alors que les PR sont déjà traduites (`ouverte` / `fusionnée` / `fermée`) | `acceptance_mca.sh:304-314` ; `etat_format.py:27`, `:52-53` | L4.2, L4.3 |
| Woodpecker : identifiant du dépôt par `GET /repos/lookup/<dépôt>` ; détail d'un pipeline par `GET /repos/<id>/pipelines/<n>` → `workflows[].children[]` (`name`, `state`) ; première étape en `failure` / `error` / `killed` = étape en échec ; fonctions bash `wp` et `load_wp_token` | `mca_controller.py:1546-1560` ; `acceptance_mca.sh:413-416` ; `mca-init-day0-kiac_mca.sh:216` (`wp`), `:2051` (`load_wp_token`) | L4.2 |
| Un pipeline de PR se reconnaît à sa référence `refs/pull/<n>/head` (le contrôleur la lit ainsi) ; la colonne « branche » du plan de recette ne sert qu'aux pipelines `push` | `mca_core.py:395` ; `USER_ACCEPTANCE_TEST_PLAN.md`, Quick Start, tableau des pipelines | L4.2, L4.3 |
| Titres des commentaires du contrôleur sur les PR : « réparation par l'IA locale lancée (tentative a/b) », « correction de l'IA publiée (tentative a/b) », « la tentative a/b de réparation n'a pas abouti », « candidat validé », « candidat validé en MODE DÉGRADÉ », « intervention humaine requise » (suivi de « Raison : … »), « cette PR est en conflit avec `main` », « rappel », « PR fermée sans fusion », « la promotion a échoué et un rollback GitOps a été committé » (suivi de « Cause : … ») | `mca_core.py:1130`, `:1157` ; `mca_controller.py:432`, `:464`, `:1279`, `:1700`, `:1963`, `:2344`, `:2481` | L4.2, L4.3 |
| Titre de l'issue de dette : « MCA — dette de sécurité » | `mca_controller.py:81` | L4.3 |
| Adresses des services fixées dans le Day-0 : `forgejo.local`, `woodpecker.local`, `sonarqube.local`, compte `ci-admin` | `mca-init-day0-kiac_mca.sh:99-104` | L4.2 (rubrique `hotes`) |
| `project add` attend le pipeline de référence (jusqu'à 15 min ; 33 s observées) : à t0, le pipeline de référence est **déjà** vert et la dette **déjà** à 2 failles | `acceptance_mca.sh:389-390` ; `USER_ACCEPTANCE_TEST_PLAN.md`, Quick Start étape 3 | L4.4 (5.1, t0) |
| Lancé sans terminal (`stdin` fermé), le Day-0 ne pose aucune question : le jeton Woodpecker manquant rend une erreur ; un `/etc/hosts` faux ne modifie rien, propose `./mca-init-day0-kiac_mca.sh --update-hosts` (T60) et attend jusqu'à 10 min. `--verify` rend 0 avec des ⚠, 1 s'il y a des échecs | `mca-init-day0-kiac_mca.sh:783-792`, `:2059`, `:2456` | L4.5, L4.6 |
| `project remove` et `remise-a-zero` ne posent aucune question ; `reset_mca.sh acceptance` fait `exec acceptance_mca.sh reset` ; `remise_a_zero` appelle `projet_retirer` pour chaque projet de démonstration en place ; trois tests existants s'appuient sur l'absence de question | `acceptance_mca.sh:404`, `:537-545` ; `reset_mca.sh:40-42` ; `test_recette_helpers.sh:193`, `:196`, `:207` | L4.1 |
| La remise à zéro remet les délais normaux : le tempo rapide doit donc être posé **après** elle | `USER_ACCEPTANCE_TEST_PLAN.md`, « Remettre à zéro avant de commencer » | L4.4, L4.6 |
| Index d'`ALL_COMMANDS.md` : 32 lignes ; lignes groupées (`a\|b`, `·`, options entre crochets, alias entre parenthèses), lignes non lançables (`./test_*.sh, python3 -m unittest test_…`, `source mca/recette/outils_agent.sh`, `python3 forgejo_restore.py …`), ancres de niveau `##` (`1`, `2`, `3`, `7`, `8`) ou `###` (`2.3`…). Index aligné sur ses paragraphes le 21/10 (remise à zéro de recette 🔴, `fault status` 🟢 sur sa ligne, `fast status` 🟢) | `ALL_COMMANDS.md:18-53` ; commits `536de24`, `3478288` | L3.2 |
| Le plan de recette compte 35 scénarios titrés `### <ID> — <titre>` (motif `^### ([A-Z]+-\d+) — `, qui exclut « ### Étape 0 — … ») ; les étapes `**5.1 — ` à `**5.10 — ` existent ; il n'y a pas de ligne pour « 5.7b » (la baisse de la dette est décrite dans 5.7) ; ses verdicts sont OK, KO, NON CONCLUANT, NON JOUÉ ; son tableau « Si ça ne se passe pas comme prévu » classe « plafond de 3 tentatives » en NON CONCLUANT et « vulnérabilité … nouvelle » comme écart sur le kit (SEC-6) | `USER_ACCEPTANCE_TEST_PLAN.md` §0.2 et Quick Start | L3.4, L4.3 |
| `check_all.sh` : tests Python par `python3` du système (sans `-I`), modules listés (`:35`) ; ligne finale « TOUS LES CONTRÔLES SONT VERTS » si `FAIL = 0` (`:38`) | `check_all.sh:35-38` | L3.3 |
| Les tests importent les modules par `sys.path.insert` (aucun `__init__.py` dans `mca/`) | `test_recette_etat.py:9-12` | tous |
| TOML : `a = 1; b = 2` est invalide (`tomllib.TOMLDecodeError`) | essai du 21/10 | L3.2 |
| Python 3.15.0 ; aucune bibliothèque tierce ; aucun `.venv*` ; `.gitignore` sans `venv` | `python3 --version` ; `.gitignore` | L3.1, L3.3 |

## 3. Architecture

### 3.1 Arborescence (fichiers créés ; aucun autre fichier n'est créé)
```
console_mca.sh                    lanceur bash (§3.3)
requirements-console.txt             textual==<version> et ses dépendances, épinglés avec empreintes (pip --require-hashes)
.venv-console/                       environnement Python de l'écran (ignoré par git, créé par --installer)
mca/console/
  console.py                         point d'entrée : arguments, choix du rendu ; n'importe ui/ que pour l'écran
  manuel.py                  [noyau] lecture d'ALL_COMMANDS.md : lignes d'index, paragraphes par ancre (§4.1)
  catalogue.py               [noyau] lecture et validation de commandes.toml, rapprochement avec manuel.py
  commandes.toml                     catalogue (champs machine seulement, §4.1)
  releve.py                  [noyau] un relevé = `./acceptance_mca.sh status NOM --json` ; cadence, enregistrement, rejeu (§4.3)
  conditions.py              [noyau] conditions nommées, sélecteurs d'objets, liens (§4.5)
  moteur.py                  [noyau] fonction pure avancer() (§4.6)
  scenario.py                [noyau] lecture et validation des scénarios TOML (§4.4) ; liste des tests du plan de recette
  execution.py               [noyau] lancement d'une commande en pseudo-terminal (§4.7)
  deroule.py                 [noyau] déroulé d'un test (§4.8) ; effets injectés
  fil.py                     [noyau] rendu texte (fil) et JSON Lines (§4.9)
  lancement.py               [noyau] lancement depuis la liste : paramètres, règle de confirmation, session, historique (phase 5, §7) ; `preparer_geste` (T77 L5.1 : après le Oui d'un panneau)
  plateforme.py              [noyau] état de la plateforme (T77, L5.1) : `relever` (`./platform_mca.sh status --json [--work]`), `gestes_actifs`, `texte_ligne_etat`
  scenarios/quick_start.toml         le Quick Start UAT en données (en-tête [test] dès L3.4, le reste en L4.4)
  ui/__init__.py, ui/app.py, ui/ecrans.py, ui/console.tcss    couche d'écran Textual (§5) — seul code qui importe textual
  API_TEXTUAL.md                     fiche de référence générée (L3.1) : classes et signatures de la version épinglée
  outils/generer_api_textual.py      générateur de cette fiche
  donnees_test/quick_start_reel/     relevés réels enregistrés pour le rejeu (L4.8) : seulement des releves/*.json, sans secret
test_console_catalogue.py, test_console_scenario.py, test_console_releve.py, test_console_conditions.py, test_console_moteur.py,
test_console_execution.py, test_console_deroule.py, test_console_fil.py, test_console_lancement.py,
test_console_plateforme.py           (noyau : état de la plateforme, gestes actifs, ligne d'état ; T77 L5.1)
test_console_confirmations.py        (noyau : toujours exécutés par python3 du système ; le second exécute les vrais scripts à confirmation propre, copiés, avec de faux outils)
test_console_lanceur.sh              (lanceur bash : copie jetable, faux python3 et faux pip)
test_console_ui.py                   (écran : exécuté par .venv-console/bin/python s'il existe, sinon « SAUTÉS », §8)
```
Fichiers existants modifiés : `acceptance_mca.sh` et `mca/recette/etat_format.py` (L4.1, L4.2), `reset_mca.sh` (L4.1),
`test_recette_helpers.sh`, `test_recette_etat.py`, `test_confirmations_destruction.sh`, `check_all.sh`, `.gitignore`, `AGENTS.md` §3
(ligne finale attendue de `check_all.sh`), et la documentation listée par lot.

### 3.2 Règles de dépendance et conventions (vérifiées par un test, L3.2)
- **Imports à plat** [Choix] : les modules du noyau s'importent par leur nom (`import moteur`) ; `mca/console` est placé en tête de
  `sys.path` par `console.py` et par chaque test (comme `test_recette_etat.py:9-12`). `ui/` est un paquet (`ui/__init__.py`) importé par
  `console.py` seulement dans la branche « écran ».
- Les modules **[noyau]** n'importent que la bibliothèque standard et d'autres modules du noyau ; un test lit leurs `import` et échoue
  sinon. Seul `ui/` importe `textual`.
- Le noyau ne lit ni ne transmet aucun secret ; il ne fait **aucun** appel réseau ni `kubectl` : il lance des scripts du projet et lit
  du JSON (`CLI_PLAN.md` P5).
- Chemins : la racine du projet est déduite de l'emplacement de `console.py` ; elle peut être remplacée par `MCA_CONSOLE_RACINE`
  (tests seulement). Écritures : `/tmp/mca-console/` seulement (journaux, relevés), plus `.test-tmp/` pour les tests.
- Langue : tous les textes affichés en français, vocabulaire du plan de recette.

### 3.3 Lanceur `console_mca.sh`
| Appel | Interpréteur | Effet |
|---|---|---|
| `./console_mca.sh` | `.venv-console/bin/python` | écran Textual ; si l'environnement manque : message « ./console_mca.sh --installer » et code 1 |
| `./console_mca.sh --installer` | `python3` du système | explique ce qu'il installe (le contenu de `requirements-console.txt`, version comprise) et où (`.venv-console/`), puis l'installe ; relançable |
| `./console_mca.sh recette quick-start --fil` / `--json [--repondre-oui]` | **`python3` du système** | joue le test (phase 4) en texte ou JSON Lines ; `--rejeu DOSSIER` rejoue des relevés sans lancer aucune commande ; codes de sortie : 0 OK ou refus, 1 KO, 2 arguments, 3 NON CONCLUANT, 4 arrêt motivé, 5 question sans réponse ; **n'a pas besoin** de `.venv-console/` (filet de P3bis, et outil de l'agent de recette) |
| `./console_mca.sh --help` | — | aide, sans rien lancer |

## 4. Spécifications du noyau

### 4.1 Catalogue (`commandes.toml`) et lecture de la page de manuel [Choix]
Une entrée par **commande lançable distincte** ; les variantes d'une même ligne d'index sont des entrées séparées. Champs :
```toml
[[commande]]
id = "day0-verify"                                   # unique, minuscules, tirets
index = "./mca-init-day0-kiac_mca.sh --verify"    # 1re colonne de la ligne d'index qu'elle couvre, normalisée (voir ci-dessous)
commande = ["./mca-init-day0-kiac_mca.sh", "--verify"]   # gabarit ; {NOM}, {RAISON}, {FICHIER} = paramètres
risque = "vert"                                      # "vert" | "orange" | "rouge"
ancre = "2.3"                                        # paragraphe d'ALL_COMMANDS.md (titre « ## 2. » ou « ### 2.3 »)
lancable = true                                      # false : affichée pour information seulement (test_*, source …, forgejo_restore.py)
confirmation_interne = false                         # le script pose-t-il lui-même sa question ?
saisie_possible = false                              # le script peut-il lire le clavier (sudo, jeton, nom à taper) ? (P2bis)
duree_s = 120                                        # durée indicative (nombre)
parametres = [ { nom = "NOM", type = "projet", obligatoire = true } ]   # facultatif ; type : projet | texte | fichier | choix
```
Le rôle, les effets et ce qui est touché **ne sont pas** recopiés : l'écran les lit dans l'index (colonne « Rôle ») et dans le paragraphe
`ancre` (`manuel.py`). La **famille** affichée est déduite de l'ancre (titre `##` de son numéro principal), jamais déclarée.
**Variantes** [Choix] : une entrée par action distincte de la commande (`project list`, `project add`, `project remove`…) ; les options
facultatives entre crochets sont des **paramètres** de type `choix` d'une seule entrée (`teardown_mca.sh` : `options = ["", "--purge-images",
"--purge-all"]`) ; un alias entre parenthèses (`--destroy` / `--teardown`) ne crée pas d'entrée ; aucun gabarit ne
contient `--oui` (`restore.sh` : le fichier seulement ; sa confirmation reste celle du script).

`manuel.py` :
- `lire_index(texte) -> list[LigneIndex(cellule, risques: set, role, ancre)]` : lit les lignes du tableau `## Index` ; `cellule` = 1re
  colonne **normalisée** : accents graves retirés, `\|` remplacé par `|`, espaces multiples réduits ; `·`, crochets et parenthèses gardés
  (ex. `./acceptance_mca.sh fault NOM on|off · fault off --all`) ; `index` du catalogue s'écrit sous cette même forme ; `risques` = **ensemble** des pastilles 🟢 / 🟠 / 🔴 de la 2e colonne. **Aucun découpage des variantes** : c'est
  le catalogue qui les déclare (règle d'Argon, plus robuste que l'analyse de la syntaxe libre de l'index).
- `paragraphe(texte, ancre) -> str` : du titre `^#{2,3} <ancre>[. ]` au titre suivant de niveau égal ou supérieur. Pour une ancre de
  niveau `##` (ex. `2`), le paragraphe comprend son introduction et ses sous-paragraphes.

**Test de cohérence** (`test_console_catalogue.py`, sur le vrai `ALL_COMMANDS.md`) : (1) chaque ligne d'index est couverte par au moins
une entrée (`index` = `cellule`) ; (2) l'ensemble des risques des entrées d'une ligne **égale** l'ensemble des pastilles de la ligne ;
(3) chaque `index` du catalogue correspond à une ligne d'index (sinon erreur) ; (4) chaque `ancre` existe ; (5) `id` uniques ;
(6) paramètres du gabarit déclarés ; (7) les entrées `lancable = false` sont exactement celles des trois lignes
`./test_*.sh, python3 -m unittest test_…`, `source mca/recette/outils_agent.sh` et `python3 forgejo_restore.py …` ;
(8) `confirmation_interne = true` implique `saisie_possible = true`. Toute commande ajoutée à la page de
manuel sans entrée au catalogue fait échouer le test.

### 4.2 Relevé enrichi (`etat --json`, L4.2)
Ajouts **par la liste blanche** d'`etat_format.py` ; rubriques existantes inchangées ; sortie texte enrichie de deux rubriques
(« Pipelines », « Commentaires MCA ») ; l'en-tête « Pull Requests (10 dernières …) » devient « (30 dernières …) ». Nouveaux champs :
```json
"hotes": {"forgejo": "forgejo.local", "woodpecker": "woodpecker.local", "sonarqube": "sonarqube.local", "depot": "ci-admin/demo-break"},
"woodpecker_depot": 12,
"pipelines": [{"numero": 7, "evenement": "pull_request", "ref": "refs/pull/2/head", "branche": "main",
               "statut": "success", "etape_en_echec": null, "message": "fix(mca): correction automatique…", "debut": 1760000000, "fin": 1760000150}],
"commentaires_mca": [{"pr": 2, "type": "reparation_lancee", "tentative": 1, "heure": 1760000260}],
"taches": [{"pr": 2, "…": "rubriques existantes", "raison": "plafond de 3 tentatives de correction atteint"}],
"pannes_actives": [],
"noeuds": {"prets": 2, "total": 2},
"avertissements": []
```
- `pull_requests` : **30** dernières (`limit=30`).
- `pipelines` : les **20** derniers (`GET /repos/<id>/pipelines?perPage=20` ; constaté en L4.2 : 50 par page par défaut, du plus récent au plus ancien, `perPage` lu, `per_page` ignoré). **Un pipeline de PR se sélectionne
  par `ref`**, jamais par `branche` (constaté en L4.2 : pour un `pull_request`, `branch` = branche **cible** (`main`), `ref` = `refs/pull/<n>/head`, `refspec` = `source:cible` ; pour un `push`, `branch` = branche poussée ; heures `created` / `started` / `finished` en secondes, `0` → `null` ; un dépôt **inactif** dans Woodpecker est traité comme inconnu). `etape_en_echec` = nom
  de la **première** étape (`workflows[].children[]`) en `failure` / `error` / `killed`, `null` sinon ; détail demandé pour les **3**
  pipelines en échec les plus récents seulement. `message` tronqué à 60 caractères. `debut` / `fin` en secondes (`null` si absent).
- `commentaires_mca` : PR **ouvertes**, et PR fusionnées ou fermées depuis moins de 30 min ; commentaires dont la première ligne
  commence par `**MCA :` ; `type` déduit du titre (table du §2) : `reparation_lancee`, `correction_publiee`, `tentative_echouee`,
  `candidat_valide`, `candidat_valide_degrade`, `intervention_humaine`, `conflit`, `rappel`, `fermee_sans_fusion`, `rollback`, `autre`.
  Seuls `pr`, `type`, `tentative` (entier, le « a » de « a/b », sinon `null`) et `heure` (secondes) sont repris ; jamais le corps.
  Ordre de reconnaissance : « candidat validé en MODE DÉGRADÉ » **avant** « candidat validé ».
- **`taches[].raison`** : la raison d'arrêt enregistrée par le contrôleur (`stop_reason`, 120 caractères au plus), par la liste blanche ;
  c'est la source de la raison d'une escalade (plus fiable que le texte d'un commentaire).
- **`pannes_actives`** : liste des noms des pannes simulées coupées (`osv`, `sonar`, `omlx`, `renovate`, `prod`), calculée comme
  `panne_etat` (`panne_saved`) ; la rubrique texte `pannes` reste inchangée.
- Toutes les heures des nouvelles rubriques sont en **secondes depuis 1970** ; `horodatage` (existant) reste inchangé.
- Sans jeton Woodpecker : `woodpecker_depot` et `pipelines` valent `null`, et `avertissements` le dit ; dépôt inconnu de Woodpecker
  (projet pas encore enregistré) : `woodpecker_depot = null`, `pipelines = []` ; jamais d'échec.
- `hotes` comprend aussi `projet` (nom du projet relevé).
- **Durée** : mesurée avant / après sur `demo-break` ; objectif < 3 s ; au-delà, réduire d'abord les commentaires, puis les détails.

### 4.3 Relevé, cadence, enregistrement, rejeu (`releve.py`)
- `Releveur(racine, projet, lanceur)` : `relever() -> Releve(heure, donnees: dict | None, erreur: str | None, duree_s)` ; `lanceur` est
  injecté (tests : un faux qui rend des fichiers).
- Cadence **5 s** ; jamais deux relevés à la fois ; un tour sauté est signalé (`releve_saute`) ; un relevé en erreur ne fait pas échouer
  le suivi : il est signalé et le suivant est tenté.
- Enregistrement : `/tmp/mca-console/<AAAAMMJJ-HHMMSS>-<test>/releves/<NNNN>.json` (`{"heure":…, "donnees":…, "duree_s":…}`, plus `"erreur"` pour un relevé en erreur), `deroule.log` (le fil)
  et `sorties/<action>.log` (sorties complètes des commandes). Rejeu : `RejeuReleveur(dossier)` rend les relevés enregistrés, dans
  l'ordre, avec leur heure ; il **ne lance jamais** le script (le relevé exige le cluster).

### 4.4 Format d'un scénario (`scenarios/*.toml`) [Choix]
```toml
[test]
id = "quick-start"
titre = "Recette rapide / Quick Start UAT — la raison d'être du projet"
projet = "demo-break"
duree_min = 20
plan = { titre = "Quick Start UAT" }              # §4.4.2 : texte du titre avant « — », emojis ignorés
prerequis_texte = "Plateforme installée (Quick Start administrateur) ; IA locale démarrée (lancez l'application oMLX) ; navigateur ouvert."
identifiants = [ { service = "Forgejo", adresse = "http://forgejo.local", identifiant = "ci-admin", mot_de_passe = "FORGEJO_ADMIN_PASSWORD" },
                 { service = "Woodpecker", adresse = "http://woodpecker.local", identifiant = "connexion via Forgejo (bouton Login) : mêmes identifiants que Forgejo", mot_de_passe = "FORGEJO_ADMIN_PASSWORD" },
                 { service = "SonarQube", adresse = "http://sonarqube.local", identifiant = "admin", mot_de_passe = "SONAR_ADMIN_PASSWORD" } ]
                                                  # `mot_de_passe` (facultatif) = NOM de variable en majuscules, JAMAIS la valeur : le scénario
                                                  # ne contient aucun mot de passe (test dédié). Règle d'affichage ci-dessous.
but = """Une faille connue … déployée en production, sans intervention humaine."""
efface = """…ce que la remise à zéro préalable efface (§6)…"""
limite_min = 35                                   # au-delà : verdict NON CONCLUANT (délai dépassé) si l'objectif n'est pas atteint
etape_finale = "5.10"                             # étape qui termine le suivi (§4.6.2), déclarée ici, jamais codée dans le moteur
depart = [ { nom = "aucune_panne" }, { nom = "objet_absent", type = "pr" }, { nom = "production_absente" } ]   # §4.8, étape 3

[objets]                                          # sélecteurs (P6bis), résolus à chaque relevé, puis figés (§4.5)
pr_securite = { type = "pr", auteur = "renovate-bot", etiquette = "security" }
pr_lockfile = { type = "pr", auteur = "renovate-bot", titre_contient = "lock file maintenance" }
pr_mineure  = { type = "pr", auteur = "renovate-bot", sans_etiquette = "security", titre_ne_contient_pas = "lock file" }
issue_dette = { type = "issue_dette" }
pipeline_reference = { type = "pipeline", evenement = "manual", branche = "main" }

[[action]]                                        # commandes lancées par le test (P9, P10)
id = "remise-a-zero"
commande = "remise-a-zero-recette"                # id du catalogue
quand = "prerequis"                               # "prerequis" | "mise-en-place" | "si-retard" | "fin" — ordre du fichier respecté
confirmation_recette = true                       # transmet CONFIRM_RECETTE=1 : permis seulement pour la commande remise-a-zero-recette (§1)
explication = """…texte P10, §6 (au moins 200 caractères, cite un effet sur la plateforme)…"""
reussite = "code_sortie_0"                        # seule valeur pour l'instant

[[action]]
id = "ajouter-demo-break"
commande = "recette-projet-ajouter"
quand = "mise-en-place"
parametres = { NOM = "{projet}" }                 # valeurs des paramètres du gabarit ({projet} = [test].projet)
explication = """…§6…"""

[[action]]
id = "renovate-lancer"
commande = "recette-renovate-lancer"
quand = "si-retard"                               # lancée automatiquement, une seule fois, si l'étape tarde
etape = "5.2"
explication = """…§6…"""

[[question]]                                      # zone fixe du bas (§5.2)
id = "navigateur"
avant_action = "ajouter-demo-break"
texte = "La plateforme est en place. Vos onglets sont-ils ouverts et connectés ? Une fois le test lancé, tout va aller vite : vous n'aurez plus qu'à regarder."
choix = ["Lancer le test", "Pas encore"]            # le vrai lancement : la mise en place (prérequis) est déjà faite
si_refus = "attendre"                             # "attendre" (reposer la question) | "arreter" (fin du test)

[[etape]]
id = "5.4"
titre = "Les tests de non-régression de la PR de sécurité cassent (voulu)"
apres = ["5.2"]                                   # prérequis : les étapes forment un ensemble (P6ter)
condition = { nom = "pipeline_pr", objet = "pr_securite", statut = "failure", etape = "regression" }
obligatoire = true                                # compte pour le verdict
duree_attendue_s = 60                             # facultatif (sans : pas d'alerte de retard) ; depuis que les prérequis sont remplis ; ⚠ au-delà de 2×
# relance_sur = { commentaire = "tentative_echouee" }   # facultatif : remet le compteur de durée à l'heure de ce commentaire (utilisé en 5.6)
reference = "5.4"                                 # facultatif ; §4.4.2 : ligne « **5.4 — » du plan de recette
court = "pipeline #{pipeline.numero} rouge sur « regression » : en version 4, marked ne s'utilise plus de la même façon"
explication = """…repris du §5.4 du plan de recette…"""
liens = [ { objet = "pipeline", libelle = "pipeline #{pipeline.numero}" }, { objet = "pr_securite", libelle = "PR #{pr_securite.numero}" } ]
```

#### 4.4.1 Les étapes du Quick Start et leurs conditions (contenu de `quick_start.toml`)
Source : `USER_ACCEPTANCE_TEST_PLAN.md`, Quick Start, étapes 3 et 5.1 à 5.10. Durées en tempo rapide, comptées depuis que les prérequis
sont remplis [À vérifier L4.8].

| Étape | Prérequis | Condition | Obligatoire | Durée attendue |
|---|---|---|---|---|
| **t0** — `demo-break` enregistré (référence : titre « Étape 3 ») | — | `commande_reussie(action = "ajouter-demo-break")` | oui | aucune (durée du script) |
| **5.1** — la plateforme constate la faille | t0 | `toutes(pipeline_objet(pipeline_reference, success), dette(failles >= 1), objet_existe(issue_dette))` — déjà vraie au premier relevé après t0, c'est normal | oui | 1 min |
| **5.2** — Renovate ouvre la PR de sécurité | t0 | `objet_existe(pr_securite)` ; si elle tarde : action `si-retard` « renovate run » | oui | 3 min |
| **5.3** — la PR de maintenance est bloquée (normal) | t0 | `une_parmi(pr_etiquette(pr_lockfile, mca-escalated), commentaire(pr_lockfile, attente_securite))` (T85 : elle peut aussi attendre la PR de sécurité) | non | 3 min |
| **5.4** — les tests de la PR de sécurité cassent (voulu) | 5.2 | `pipeline_pr(pr_securite, failure, etape = "regression")` | oui | 1 min |
| **5.5** — l'IA locale est appelée | 5.4 | `commentaire(pr_securite, reparation_lancee)` | oui | 1 min |
| **5.6** — l'IA corrige, commite, pousse | 5.5 | `commentaire(pr_securite, correction_publiee)` ; `relance_sur = tentative_echouee` | oui | 3 min |
| **5.7a** — la chaîne revérifie tout : la correction est validée (23/10/2026, Quick Start pas à pas : c'est l'arrêt avant la fusion) | 5.6 | `une_parmi(commentaire(pr_securite, candidat_valide), commentaire(pr_securite, candidat_valide_degrade))` | non | 4 min |
| **5.7** — la CI rejoue tout, fusion, production | 5.6 | `toutes(pr_etat(pr_securite, fusionnée), production_prete(1))` | oui | 6 min |
| **5.7c** — les failles corrigées par la PR de sécurité quittent la dette (référence : « 5.7 » ; T86 (b), 29/10/2026) | 5.7 | `dette_sans_librairie(paquet = "marked")` : d'autres failles peuvent rester, dans des librairies indirectes que la PR de maintenance corrige ensuite | oui | 3 min |
| **5.7b** — la dette tombe à 0, l'issue se ferme (référence : « 5.7 ») ; au chapitre « la vie normale reprend » depuis T86 (b) : aussitôt après la PR de sécurité s'il n'y avait que les failles de marked, après la PR de maintenance sinon | 5.7c | `toutes(dette(failles = 0), issue_etat(issue_dette, fermée))` | oui | 10 min |
| **5.8** — la mise à jour mineure passe seule | 5.7 | `pr_etat(pr_mineure, fusionnée)` | non | 5 min |
| **5.9** — la maintenance du lockfile repart seule | 5.7 | `pr_etat(pr_lockfile, fusionnée)` | non | 9 min |
| **5.10** — le calme revient (étape finale) | 5.7b | `toutes(aucun_pipeline_actif(depuis_s = 60), aucune_pr_ouverte(auteur = "renovate-bot"))` : sans la seconde condition, le calme passager entre la fusion de la PR de sécurité et l'arrivée de la PR mineure terminerait le suivi trop tôt | non | 10 min |

Fin du suivi et verdict : §4.6.2.

#### 4.4.2 Validation (`scenario.py`) et liste des tests
- Champs obligatoires ; `etape_finale` existe ; `apres` sans cycle et vers des étapes existantes ; paramètres d'action = paramètres
  obligatoires du gabarit de la commande ; chaque `condition.nom` existe dans `conditions.py` avec des
  paramètres acceptés ; chaque objet cité est déclaré ; chaque `commande` d'action existe au catalogue ; chaque action a une
  `explication` d'au moins 200 caractères ; `confirmation_recette = true` seulement pour la commande `remise-a-zero-recette` ; une action `si-retard`
  cite une étape existante.
- **Ancres vers le plan de recette** : `plan.titre` correspond à un titre `##` / `###` d'`USER_ACCEPTANCE_TEST_PLAN.md` dont le texte
  avant « — » (emojis et espaces de tête ignorés) est égal ; `reference = "5.4"` (facultative) correspond à une ligne commençant par `**5.4 — `, ou à un titre `### ` dont le texte avant « — » est
  égal (`reference = "Étape 3"`).
- **Liste des tests** (écran « Recette ») : les titres du plan de recette qui suivent le motif `^### ([A-Z]+-\d+) — ` (35), précédés de « Recette rapide / Quick
  Start UAT » ; un test est **lançable** si son fichier de scénario existe — convention retenue en L3.4 : `scenarios/<id, tirets remplacés par _>.toml`
  (`quick-start` → `quick_start.toml`, `SEC-2` → `SEC_2.toml`) — sinon « bientôt ».
- `lire_entete(fichier)` lit seulement `[test]` : c'est ce qu'utilise l'écran « Recette » dès la phase 3 (L3.4).

#### 4.4.3 Identifiants complets : règle d'affichage des mots de passe (décision de l'utilisateur du 22/10/2026 ; remplace « mots de passe jamais affichés »)
- **Source** (`identifiants.py`, noyau, bibliothèque standard) : exactement comme le Day-0 (`load_env_file`) — variable d'environnement, puis
  `mca.env`, puis `mca.secrets.env` (lecture ligne à ligne, jamais exécuté) ; pour une variable absente, la valeur de laboratoire de
  `mca.secrets.env.example` (égale à la valeur par défaut du Day-0). Variables : `FORGEJO_ADMIN_PASSWORD`, `SONAR_ADMIN_PASSWORD`. Aucune
  valeur dans le code ni dans le TOML (`mot_de_passe` ne porte que le nom de la variable ; test).
- **Écran Présentation** : service, adresse, identifiant, **mot de passe**, toujours. Valeurs de laboratoire : mention « mots de passe de
  laboratoire par défaut : à changer pour un usage durable (`MANUEL_ADMINISTRATEUR.md` §2.2) ». Rien trouvé : « mot de passe : voir mca.secrets.env ».
- **Fil et accueil de l'écran Test** : les mots de passe figurent dans l'évènement `accueil` seulement si l'appelant l'a décidé
  (`Deroule(montrer_mots_de_passe=…)`, faux par défaut ; `console.py` le met à vrai pour `--fil` et pour l'écran **quand `sys.stdout` est un
  terminal**). `--json`, `--fil` redirigé ou lu par un agent : « mot de passe : masqué (sortie non interactive) ».
- **Jamais** dans le JSON, dans `deroule.log` (le déroulé y écrit toujours l'exemplaire masqué de l'accueil), dans `sorties/`, `releves/`
  ni dans aucun enregistrement de session (tests).

### 4.5 Conditions, sélecteurs et liens (`conditions.py`)
Une condition = `(releve, contexte, parametres) -> Resultat(vrai: bool, valeurs: dict)` ; `contexte` = objets résolus et faits du déroulé
(actions réussies, heure) ; `valeurs` alimente textes et liens. Registre `CONDITIONS = {nom: (fonction, parametres_acceptes)}`.

| Nom | Paramètres | Vrai quand |
|---|---|---|
| `commande_reussie` | `action` | l'action du scénario a rendu le code 0 |
| `objet_existe` | `objet` | le sélecteur trouve l'objet |
| `objet_absent` | `type` | aucun objet de ce type dans le relevé (état de départ) |
| `production_absente` | — | `production` vide ou `ready = 0` (état de départ) |
| `aucune_panne` | — | `pannes_actives` est vide |
| `pr_etat` | `objet`, `etat` (`ouverte` / `fusionnée` / `fermée`) | la PR est dans cet état |
| `pr_etiquette` | `objet`, `etiquette`, `presente` (vrai par défaut) | l'étiquette est (ou n'est plus) posée |
| `commentaire` | `objet`, `type`, `tentative` (facultatif) | un commentaire MCA de ce type existe sur la PR ; expose `commentaire` |
| `pipeline_pr` | `objet` (PR), `statut`, `etape` (facultatif), `evenement` (`pull_request` par défaut) | **il existe** un pipeline de la PR (`ref = refs/pull/<n>/head`, cet évènement) avec ce statut (et cette étape en échec) ; le plus récent de ceux-là est exposé comme `pipeline`. Une condition vraie le reste quand un nouveau pipeline démarre |
| `pipeline_objet` | `objet` (pipeline), `statut` | idem pour un pipeline sélectionné directement ; expose `pipeline` |
| `dette` | `failles` (nombre), `comparaison` (`=`, `>=`) | `dette.failles` du relevé |
| `dette_sans_librairie` | `paquet` | aucune faille de la librairie `paquet` dans `dette_bibliotheques` du relevé (d'autres peuvent rester), ou `dette.failles` = 0 ; sans le détail des librairies, seule une dette à 0 compte (T86 (b)) |
| `issue_etat` | `objet`, `etat` (`ouverte` / `fermée`) | l'issue est dans cet état (la condition traduit `open` → `ouverte`, `closed` → `fermée`) |
| `aucune_pr_ouverte` | `auteur` (facultatif) | aucune PR ouverte (de cet auteur) dans le relevé |
| `production_prete` | `pods_min` (1) | `production.ready >= pods_min` |
| `aucun_pipeline_actif` | `depuis_s` (60) | aucun pipeline `pending` / `running` / `blocked` **et** `maintenant - max(fin)` ≥ `depuis_s` (calcul pur sur le relevé courant) |
| `toutes` / `une_parmi` | `conditions` (liste) | composition (sans autre logique) |

**Sélecteurs** : `type` = `pr`, `pipeline` ou `issue_dette` (la seule issue du relevé : rubrique `issue_dette` ; une liste générique
d'issues viendra en phase 6 si un scénario en a besoin) ; critères `auteur`, `etiquette`, `sans_etiquette`, `titre`, `titre_contient`,
`titre_ne_contient_pas`, `evenement`, `branche`, `ref`. Plusieurs candidats → le plus ancien (numéro le plus petit). Une fois résolu, un
objet garde son numéro (`contexte.objets`) ; **exception** : si sa PR est fermée **sans fusion** (Renovate la recrée après un conflit,
`mca_controller.py:432`), l'objet est **résolu de nouveau** parmi les candidats plus récents, l'ancien numéro va dans
`objets_precedents` et un évènement `objet_remplace` l'explique.

**Valeurs et liens** : un nom dans un texte ou un lien (`{pipeline.numero}`, `objet = "pipeline"`) est cherché d'abord dans les `valeurs`
de la condition de l'étape, puis dans les objets résolus, puis parmi les **liens fixes** (`prs`, `pipelines`, `sonarqube`). Adresses
(relevé, rubrique `hotes`) :
`pr` → `http://{forgejo}/{depot}/pulls/{n}` ; `issue_dette` → `http://{forgejo}/{depot}/issues/{n}` ;
`pipeline` → `http://{woodpecker}/repos/{woodpecker_depot}/pipeline/{n}` ; `pipelines` → `http://{woodpecker}/repos/{woodpecker_depot}` ;
`prs` → `http://{forgejo}/{depot}/pulls` ; `sonarqube` → `http://{sonarqube}/dashboard?id={projet}` `[À vérifier L4.4]` (liens fixes : `prs`, `pipelines`, `sonarqube`).

### 4.6 Moteur (`moteur.py`) — fonction pure
```python
avancer(scenario, avancement, releve_precedent, releve_courant, maintenant, faits_deroule) -> (avancement, evenements)
```
- `avancement` : `{etapes: {id: Etat(etat, depuis, fin)}, objets: {nom: numero}, objets_precedents: {nom: [numeros]},
  imprevus_vus: set, retards_signales: set, actions_secours_lancees: set, objectif_atteint: bool}` ; `etat` ∈ `attente` (prérequis
  non remplis), `en_cours` (prérequis remplis, condition fausse), `faite`, `sans_objet` (au verdict).
- À chaque appel : résoudre les objets ; pour **toutes** les étapes dont les prérequis sont `faite`, évaluer la condition ; une étape
  devient `faite` au plus une fois (une condition redevenue fausse ne la défait pas) ; plusieurs étapes peuvent se faire au même relevé
  (ordre d'affichage : ordre du fichier) ; `relance_sur` remet `depuis` à l'heure du commentaire cité.
- Évènements du moteur (liste complète des types : §4.9) : `etape_en_cours`, `etape_faite`, `retard` (une fois par étape, au-delà de
  2 × `duree_attendue_s`), `action_secours` (demande au déroulé de lancer une action `si-retard`, une seule fois, au premier retard de
  l'étape citée), `objet_remplace`, `imprevu` (§4.6.1), `releve_en_erreur`, `objectif_atteint`, `verdict`.
- **Objets obligatoires** : un objet est obligatoire s'il est cité par au moins une étape `obligatoire = true` (Quick Start :
  `pr_securite`, `issue_dette`, `pipeline_reference` ; pas `pr_lockfile` ni `pr_mineure`).
- Aucune lecture d'horloge, de fichier ni de réseau ; tests : relevés écrits à la main, puis enregistrés (L4.8) ; 50 relevés réels
  rejoués en moins de 0,5 s.

#### 4.6.1 Imprévus généraux (valables pour tout scénario)
| Imprévu | Détecté par | Effet | Explication affichée |
|---|---|---|---|
| Escalade d'un objet **obligatoire**, raison contenant « plafond » | étiquette `mca-escalated` ou commentaire `intervention_humaine` ; raison = `taches[].raison` de la PR | fin du suivi, verdict **NON CONCLUANT** | « l'IA locale n'a pas trouvé la correction (aléa du modèle) : remettre à zéro et rejouer une fois ; deux échecs = KO » |
| Escalade d'un objet obligatoire, raison contenant « vulnérabilité » | idem | fin du suivi, verdict **NON CONCLUANT**, avec « écart sur le kit » | « la montée de version corrige une faille mais en ajoute une autre : refus voulu de la plateforme (scénario SEC-6) ; le kit est à corriger (autre version cible) » |
| Escalade d'un objet obligatoire, autre raison ou raison absente | idem | fin du suivi, verdict **KO** | la raison du relevé (ou « raison non relevée ») |
| Escalade d'un objet non obligatoire | idem | information | « normal tant que `main` est vulnérable ; elle repartira seule » |
| Réparation à retenter | commentaire `tentative_echouee` | information | « l'IA réessaie, jusqu'à 3 fois » |
| Mode dégradé | commentaire `candidat_valide_degrade` | information | ce qui n'a pas pu être analysé |
| Retour arrière ou projet arrêté | commentaire `rollback` (raison) ou rubrique `arrete` | fin du suivi, verdict **KO** | cause et commande de reprise |
| Panne simulée active | rubrique `pannes` | fin du suivi, verdict **NON CONCLUANT** | panne et commande pour la lever |
| Pipeline arrêté (« killed ») | `pipelines[].statut = killed` | information | « remplacé par un pipeline plus récent » |
| Relevé impossible | `releve_en_erreur` 3 fois de suite | avertissement | cause (cluster, réseau, jeton) |
| PR remplacée | `objet_remplace` | information | « Renovate a recréé la PR après un conflit ; le suivi continue sur #n » |

#### 4.6.2 Fin du suivi et verdict (vocabulaire du plan de recette, §0.2)
- Dès que toutes les étapes `obligatoire = true` sont `faite` : évènement **`objectif_atteint`** (« ✔ Cœur du Quick Start validé :
  production en ligne, 0 faille — le suivi continue jusqu'au retour au calme »), le suivi **continue**.
- **Verdict** (fin du suivi) : **OK** quand l'objectif est atteint **et** que toutes les étapes sont faites, ou l'`etape_finale` du
  scénario faite, ou `limite_min` atteinte ; **KO** / **NON CONCLUANT** sur un imprévu de fin (§4.6.1) ; **NON CONCLUANT** si `limite_min` est atteinte sans
  l'objectif, ou si l'utilisateur quitte le suivi avant le verdict. Au verdict, les étapes non obligatoires restées `attente` /
  `en_cours` passent à `sans objet` (`–`). Le verdict cite les étapes obligatoires non faites et les imprévus.

#### 4.6.3 Choix faits en L4.3 (à respecter par la suite)
- `releve_precedent` ne sert qu'aux textes et liens quand le relevé courant est en erreur ; `Avancement` porte en plus `debut`,
  `releves_en_erreur`, `imprevus`, `ecart_kit`, `verdict` (une fois le verdict posé, `avancer` ne rend plus rien) ; `debut(scenario,
  maintenant)` est appelé par le déroulé **à t0** (`limite_min` compte depuis t0).
- Une PR fermée sans fusion n'est jamais choisie ; tant que Renovate ne l'a pas recréée, l'ancien numéro reste. `titre_contient` /
  `titre_ne_contient_pas` ignorent la casse ; `titre` exige l'égalité.
- Un nom introuvable dans un texte devient « ? » ; un lien sans adresse est omis ; le lien d'un commentaire mène à sa PR.
- `aucun_pipeline_actif` est faux si `pipelines = null` (pas de jeton). Plusieurs imprévus de fin dans un relevé : KO l'emporte. Un
  retour arrière sur n'importe quelle PR du projet termine le suivi (KO).
- Gravités : imprévu de fin et KO → `grave` ; retard, relevé en erreur, NON CONCLUANT → `avertissement` ; le reste → `info`.
- Texte d'`objectif_atteint` générique dans le moteur ; champ facultatif `texte_objectif` dans `[test]` pour le texte propre au scénario
  (L4.4).

### 4.7 Exécution d'une commande (`execution.py`, phase 4)
- `executer(argv, racine, env_sup, sortie_ligne, journal) -> Resultat(code, duree_s, interrompu, dernieres_lignes)` ; `pty.openpty()`,
  `subprocess.Popen(argv, stdin=DEVNULL, stdout=esclave, stderr=esclave, start_new_session=True, cwd=racine)` ; fermer l'esclave dans le
  parent ; lire le maître **jusqu'à `OSError` (EIO, normal sur macOS en fin de processus) ou EOF, puis `wait()`** ; découper sur `\n`
  **et** `\r` ; `decode("utf-8", errors="replace")` ; codes ANSI conservés (l'écran les convertit) ; tout est écrit au journal.
- Interruption demandée par l'utilisateur (Ctrl+C) : `os.killpg(pgid, SIGINT)`, puis `SIGTERM` après 10 s si le script vit encore (jamais `SIGKILL`) ;
  arrêt d'urgence sur défaut de la console seulement : SIGINT, `SIGTERM` après 10 s, `SIGKILL` 10 s plus tard. Dans les deux cas, le
  nettoyage du script (par exemple la réactivation de Renovate) a le temps de se faire ; la console continue.
- Environnement ajouté : `CONFIRM_RECETTE=1`, seulement pour une action `confirmation_recette = true` (commandes `remise-a-zero-recette` et, depuis T77,
  `recette-quitter`) ou après le Oui d'un panneau (`lancement.preparer_geste`, table fermée `ENV_PANNEAU`) ; `CONFIRM_PLATEFORME=1`, **seulement** quand l'`argv`
  est `./platform_mca.sh stop` ou `stop-and-reset` (`verifier_env_sup(env_sup, argv)`), après le Oui d'un panneau ; depuis la liste
  « Toutes les commandes », **jamais** aucune confirmation (le script pose sa question) ; tout autre ajout
  (`CONFIRM_DESTROY`, `CONFIRM_RESET`, `--oui` dans `argv`) lève une erreur (test dédié). Variables **retirées** de l'environnement hérité du terminal :
  `CONFIRM_DESTROY`, `CONFIRM_RESET`, `CONFIRM_RECETTE`, `CONFIRM_RECREATE`, `RECREATE_CLUSTER` et tout nom en `CONFIRM_*` (liste unique `VARIABLES_CONFIRMATION`).
- `lancer_detache(argv, racine, journal, env_sup=None) -> pid` (T77 L5.3) : lance une commande **à part** et ne l'attend pas (`Popen(…, stdin=DEVNULL, stdout=journal,
  stderr=STDOUT, start_new_session=True, close_fds=True)`, dossier du journal créé, un fil ramasse le code de sortie) ; elle survit à la console (déc. 24). Seule voie de
  `./acceptance_mca.sh scheduled-end` (fin d'un test 5 min après). Refuse `--oui` et **toute** variable `CONFIRM_*` (une commande détachée ne confirme rien) ; confirmations
  héritées retirées comme partout ; `MCA_JALONS=1` seul permis. Personne ne l'appelle encore avant L5.4.
- `stdin` fermé rend le comportement déterministe : aucune commande du Quick Start ne peut attendre une saisie (§2). Un `/etc/hosts` faux
  est détecté avant, par `--verify` (prérequis).

### 4.8 Déroulé d'un test (`deroule.py`)
Automate, effets injectés (`executer`, `relever`, `demander`, `afficher`, `maintenant`, `attendre`) → testable sans cluster ni écran :
1. **Accueil** : but, durée, identifiants du navigateur (utilisateur **et mot de passe**, règle du §4.4.3), ce que la remise à zéro va effacer
   (`efface`) ; question « Lancer le test ? » (oui / non). Oui = confirmation de la remise à zéro (D17 précisée). L'écran de la console ne la pose
   pas (`Deroule(mise_en_place_confirmee=True)`) : son bouton « Mettre en place le test » vaut confirmation (demande de l'utilisateur, 23/10/2026) ;
   les modes `--fil` et `--json` la posent toujours.
2. **Prérequis, dans cet ordre imposé** : **remise à zéro** de la recette (`CONFIRM_RECETTE=1`, de quelques secondes à 2 min) →
   **contrôle de conformité** (`--verify`) → **tempo rapide**. Le tempo vient après la remise à zéro (qui remet les délais normaux, §2) **et
   après le contrôle**, pour vérifier la plateforme dans son réglage d'exploitation (à l'origine, en L4.8, pour éviter une fausse alerte
   du témoin Renovate juste après le tempo ; ce défaut, T66, est corrigé depuis : l'ordre « tempo puis contrôle » marcherait aussi) ; chacun précédé de son explication (P10). Un échec
   arrête le test avec la cause et la commande corrective (ex. « l'IA locale ne répond pas : lancez l'application oMLX » ; « les noms `*.local` ne
   mènent pas au cluster : `./resume-and-update-kiac-ips.sh` »).
3. **État de départ** : un relevé ; conditions `depart` du scénario (aucune panne, aucune PR, pas de production) ; sinon arrêt motivé
   (« le test ne peut pas partir de cet état : … ; faites … »).
4. **Questions de mise en place** (navigateur connecté), puis **actions de mise en place** (enregistrer `demo-break`) ; t0 = fin réussie
   de l'enregistrement.
5. **Suivi** : relevé toutes les 5 s → `moteur.avancer` → évènements affichés ; un évènement `action_secours` lance l'action `si-retard`
   avec son explication ; jusqu'au verdict (§4.6.2).
6. **Fin** (T77 L5.4, décisions 9, 13, 14, 24, 40 ; remplace l'ancienne question « Remettre en état maintenant ? ») : dès que le tempo rapide a été posé,
   **à chaque arrêt** — verdict (OK, KO, NON CONCLUANT), prérequis ou mise en place en échec, Ctrl+C, refus d'une question qui arrête le test, question
   sans réponse — le déroulé **programme à part** la fin du test (`./acceptance_mca.sh scheduled-end 300`, lancée par `execution.lancer_detache` : la
   plateforme passe d'elle-même en **Pause** 5 min après, console fermée ou non) **avant** de poser la question de fin, la cause d'un arrêt étant affichée
   au-dessus. Question : « Test terminé (verdict …). Quitter le test maintenant ? » / « Test interrompu. Quitter le test maintenant ? » —
   `[Quitter le test]` / `[Rester pour regarder]` (indice 0 = Quitter : `--repondre-oui` quitte). Elle **est** le Oui / Non de la décision 14 (une seule
   confirmation, D17). Quitter = les actions `fin` du scénario dans le chapitre « Quitter le test » : `quitter-le-test` (`./acceptance_mca.sh quit`,
   `CONFIRM_RECETTE=1` : remise à zéro de la recette, délais normaux, **Pause**, place rendue au Mac) puis `verifier-fin` (`--verify`, lecture seule ;
   l'avertissement « en pause » est attendu). Rester = « Vous restez pour regarder : la plateforme passera d'elle-même en Pause à HH h MM » et le
   rappel de `./acceptance_mca.sh quit` ; le prochain test commencera par sa propre remise à zéro. **Avant le tempo** (prérequis en échec,
   refus) : rien n'est programmé ni demandé. **Fermer la console** (`q`, Ctrl+Q, Échap + Oui, fin de l'application) ne lance, ne lève et ne demande
   rien (`Deroule.fermeture`, posé par l'écran avant de lever `arret` ; décision 24) ; une fin programmée déjà lancée suit son cours.
   **Avertissement Production** (décision 19) : avant les prérequis, si `effets.etat_plateforme()` rend `production` (ou `inconnu`, avec le motif), question
   « Attention : si vous lancez ce test, la production sera suspendue » ; Non = rien n'est lancé ; absent (rejeu) = pas de question.
   **Durée annoncée** (décision 15) : le chapitre qui contient `remise-a-zero` ou `quitter-le-test` affiche « environ N min (dernière fois : M min S s) »
   d'après `duree_remise_recette_s`, à défaut la durée écrite du scénario. Effets ajoutés à `deroule.Effets` (valeur par défaut `None`) : `lancer_detache`
   et `etat_plateforme`.
- **Sorties des commandes** : dans le déroulé, chaque action affiche son en-tête (`▶ titre — commande`), son explication (toujours
  visible) et, pendant l'exécution, sa dernière ligne de sortie ; à la fin, une ligne `✔ terminé en N s` (ou `✖` avec les 20 dernières
  lignes). La sortie complète reste dans `sorties/<action>.log` et se déplie et se replie à l'écran (touche `d`, 23/10/2026 : toutes les sorties, chacune à sa place sous sa ligne de fin ; le journal est réécrit d'après le modèle des lignes reçues, aucun évènement n'est perdu). Les choix d'une question se parcourent aussi aux flèches ← → et se valident par Entrée.
- Mode `--json` (agent de recette) : les questions reçoivent la réponse `oui` **seulement** avec l'option explicite `--repondre-oui` ;
  sans elle, le mode `--json` s'arrête à la première question avec un évènement `question_sans_reponse`.

### 4.9 Rendu « fil » et JSON (`fil.py`)
- Une ligne par évènement : `HH:MM:SS  <symbole> <étape> — <texte court>` ; symboles `▶` action, `✔` faite, `…` en cours, `⚠` imprévu
  ou retard, `✖` échec, `?` question, `–` sans objet ; détails et explications indentés de 10 espaces ; liens `[n] <libellé>  http://…` ;
  les numéros `[n]` sont attribués dans l'ordre d'apparition et restent valables tout le test.
- Couleurs ANSI seulement si la sortie est un terminal. Rien n'est jamais effacé ni réécrit.
- **Types d'évènements** (liste complète) : `accueil`, `question`, `reponse`, `question_sans_reponse`, `action_debut`, `action_ligne`
  (fil : dernière ligne seulement ; JSON : chaque ligne), `action_fin`, `etat_depart`, `arret_motive`, `releve_saute`, `releve_en_erreur`,
  `etape_en_cours`, `etape_faite`, `retard`, `action_secours`, `objet_remplace`, `imprevu`, `objectif_atteint`, `verdict`.
- `--json` : JSON Lines, un objet par évènement : `{"heure", "type", "etape", "gravite" ("info" | "avertissement" | "grave"), "texte",
  "liens": [{"n", "libelle", "url"}]}` ; l'évènement `verdict` ajoute `"resultat"` (`OK` / `KO` / `NON CONCLUANT`), `"etapes_manquantes"`
  et `"imprevus"`.
- Le même flux d'évènements alimente l'écran Textual (§5.2) : un seul format, deux rendus.

## 5. Écrans et navigation (couche Textual, `ui/`)

### 5.1 Pile d'écrans
```
Accueil ── Commandes ── (F1) Manuel de la commande
   │  ├──── Panneau d'un geste (Démarrer, Production, Pause, Arrêter, Arrêter et remettre à zéro, Vérifier, Quitter le test, Remettre les tests à zéro)
   │  │         ── (Oui) Exécution (écran) ou terminal rendu au script
   │  └──── Remettre à zéro… ── niveau (les tests · réinstaller · tout effacer) ── Panneau ── Exécution / terminal
   └──── Tests (ex-Recette) ── Présentation du test ── Test (déroulé) ── (fenêtre) Fermer la console ? / Revenir à l'accueil ?
```
- **Échap** = revenir à l'écran précédent ; **q** = quitter la console (avec confirmation si un test est suivi) ; les flèches choisissent ;
  Entrée valide ; `/` filtre une liste ; F1 ouvre l'aide ou le manuel de l'élément choisi.
- **Accueil** (T77 L5.6, spécification §2 ; mise en page T87, point 1) : un bloc centré, large de 100 colonnes au plus (toute la largeur d'un terminal de 80 colonnes) : bandeau MCA, ligne d'état **au-dessus** du menu, puis le menu sur deux colonnes (libellé en gras et en couleur, explication atténuée ; Tests, Toutes les commandes et Quitter séparés des gestes par une ligne vide) ; sur un terminal trop bas, seul le menu défile ; les entrées, dans l'ordre (`plateforme.GESTES`) : [Quitter le test, Remettre les tests à zéro
  — seulement dans leur cas, déc. 20], Démarrer, Production, Pause, Arrêter, Arrêter et remettre à zéro, Vérifier, Remettre à zéro…, **Tests** (ex-« Recette »),
  Toutes les commandes, Quitter ; une **ligne d'état** (`plateforme.texte_ligne_etat`). L'état vient de `app.releve_plateforme(travail=False)` (réel :
  `plateforme.relever`, qui lance `./platform_mca.sh status --json` et **ne démarre jamais le cluster**), appelé dans un fil de travail (`@work(thread=True)`,
  jamais dans celui de l'écran) à l'ouverture, au retour sur l'accueil (`on_screen_resume`) et après chaque geste ; en attendant : « état de la plateforme en cours
  de relevé… » et seuls Tests, Toutes les commandes et Quitter sont actifs. **Seuls les gestes possibles depuis l'état sont actifs** (`plateforme.gestes_actifs`) ; les
  autres sont grisés et sautés par les flèches ; le curseur revient à l'entrée qu'il occupait si elle est encore possible, sinon au premier geste possible.
  Le chapitre est cité dans la ligne d'état seulement si CETTE console joue le test ; sinon « un test est resté en cours : Quitter le test ? ».
- **Panneaux des gestes** (`PanneauScreen`, textes du noyau `plateforme.panneau`) : ce qui va se passer, combien de temps (« environ N min (dernière fois : M min S s) »
  d'après `etat --json`), ce qu'on perd ou pas ; puis **Oui / Non aux flèches, Non surligné d'abord** (déc. 33 et 38) ; réinstaller et tout effacer : **Lancer / Annuler**, et
  c'est le **script** qui fait taper le nom du cluster (une seule confirmation, D17). Arrêter relève le travail en cours (`releve_plateforme(travail=True)`) dans un fil à
  l'ouverture (« relevé en cours… », puis la liste et la place à rendre ; en échec : « non relevé », Arrêter reste possible) ; en Test, le panneau dit que le test sera d'abord
  quitté (déc. 12). **Après le Oui** : `lancement.preparer_geste` (confirmation transmise par la table fermée `ENV_PANNEAU` : `CONFIRM_PLATEFORME=1` pour les deux Arrêter,
  `CONFIRM_RECETTE=1` pour « les tests » et Quitter le test) puis `ExecutionScreen` ; Démarrer, Arrêter, Arrêter et remettre à zéro, Quitter le test et les remises à zéro passent
  par la **suspension** (terminal rendu au script : le mot de passe du Mac se tape au vrai clavier, déc. 4 et 37 ; fermer la console ne peut pas les interrompre) ; Pause,
  Production et Vérifier tournent dans l'écran Exécution. « Remettre à zéro… » : `NiveauRemiseScreen` (niveau aux flèches) puis le panneau du niveau.
- **Démarrage préalable** (déc. 3 et 31) : cluster `arretee` ou `coupure` et geste qui a besoin du cluster (Vérifier, Remettre à zéro → les tests, Tests) : le panneau (ou la
  présentation du test) le dit ; après le Oui la console lance Démarrer par la suspension avec l'annonce « Cluster arrêté : je le démarre (environ N min) », et le geste (ou le test)
  ne part que si Démarrer réussit (`ExecutionScreen.apres`, `switch_screen`) ; sinon rien d'autre, la raison reste à l'écran. Pas de démarrage préalable pour « Toutes les
  commandes » ni pour `--fil` / `--json` : le script démarre lui-même le cluster (L4 §5.3).
- **Présence** : la console pose `<base>/presence/<pid>` à l'ouverture et le retire en sortant ; `--verify` dit « aucune console ouverte » d'un test resté en cours quand aucun
  de ces pid ne vit.
- **Commandes** (phase 3) : à gauche la liste groupée par familles, filtrable ; à droite le panneau d'information de la commande sous le
  curseur (rôle de l'index, risque en couleur, durée, commande exacte, paragraphe d'`ALL_COMMANDS.md` défilable) ; il se met à jour à chaque
  déplacement. Entrée lance la commande (phase 5 : paramètres, une seule confirmation, écran « Exécution » ; §7, « Phase 5 ») ; pour une entrée
  `lancable = false` : « commande interne ou de contrôle, affichée pour information ».
- **Recette** (sous-menu) : la liste des tests (§4.4.2), « Recette rapide / Quick Start UAT » en tête ; à droite : but, durée, prérequis
  (lus dans l'en-tête `[test]`). Entrée sur le Quick Start ouvre sa **présentation** (but, durée, ce que la remise à zéro effacera) avec
  « Mettre en place le test » (23/10/2026 : ex-« Lancer le test » ; la présentation liste aussi les onglets à ouvrir, adresses cliquables
  tirées de `suivi_adresse` / `suivi_titre` des identifiants du scénario) ; **en phase 3**, ce bouton affichait « Ce test sera effectivement lancé lorsque la phase 4 sera implémentée » et
  n'exécutait rien ; en phase 4, il lance le déroulé (mise en place : prérequis ; le vrai lancement est la question « navigateur »). Les autres tests : « bientôt ».
- **Test** : voir §5.2.

### 5.2 Écran « Test » : zone fixe en haut, zone défilante au centre, zone fixe en bas
```
┌ Quick Start UAT — demo-break · t0 + 04:12 · étape 5.6 · attendu : production vers t0 + 7 min ───────────────┐  zone fixe
│ Chapitre 7/12 : L'IA locale répare le code                                                                  │
│ Maintenant : 3 PR ouvertes · production : aucune · dette : 2 failles · tempo rapide · aucune panne · relevé 14:06:15 │
├────────────────────────────────────────────────────────────────────────────────────────────────────────────┤
│ Journal du test (↑↓ PgUp PgDn : faire défiler) — ↑ 84 lignes plus haut                                     │  zone
│ 14:01:12  ▶ Remise à zéro de la recette                                                                     │  défilante
│           Je remets la plateforme dans l'état de départ du test …                                          │  (tout le
│                                                                                                             │  déroulé)
│ 14:05:40  ✔ Remise à zéro de la recette : terminé                                                           │
│ …                                                                                                           │
│ ━━ Chapitre 7/12 : L'IA locale répare le code ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━ │
│                                                                                                             │
│ 14:06:15  … 5.5 — L'IA locale est appelée                                                                   │
├────────────────────────────────────────────────────────────────────────────────────────────────────────────┤
│ ? Êtes-vous prêt pour la suite ?     [ Oui ]  [ Pas encore ]                                                 │  zone fixe
│ ⏵ En continu : tout s'enchaîne sans arrêt.                                                                  │
│ ↑↓ PgUp PgDn défiler · Fin suivre · 1-9 ouvrir un lien · d déplier/plier · ←→ Entrée répondre · Ctrl+C …   │
└────────────────────────────────────────────────────────────────────────────────────────────────────────────┘
(T87 : une ligne vide entre deux entrées, en-tête de chaque entrée en gras, ligne de séparation à chaque chapitre, ligne « Journal du
test » qui dit combien de lignes sont cachées ; ni commande interne du kit de recette, ni durée ni nombre de lignes à la fin d'une
commande ; le mode de déroulé en bas, avec les touches.)
```
- **Zone défilante** : tout le déroulé depuis le lancement, sans limite de la taille de la fenêtre ; on remonte à volonté (flèches,
  PgUp, molette). Elle **suit le bas** tant qu'on n'a pas remonté ; dès qu'on remonte, elle reste où l'on est et la zone du bas indique
  « nouveaux évènements ↓ » ; Fin reprend le suivi. Rien n'y est jamais effacé.
- **Zone fixe du haut** : seule partie mise à jour en place (chronomètre, étape, « Maintenant »).
- **Zone fixe du bas** : la question en cours, avec ses choix (boutons, ou touches `o` / `n`), et l'aide des touches. Tant qu'une
  question attend, le déroulé continue de s'afficher au-dessus.
- **Ctrl+C** : liaison explicite (priorité haute) → interrompre la commande en cours ; sans commande en cours, rien `[À vérifier L3.1 :
  liaison par défaut de la version épinglée]`.
- **Échap** pendant un suivi : question « Revenir à l'accueil ? Le test reste en cours ; vous pourrez le quitter depuis l'accueil. » ; **q** / Ctrl+Q : « Fermer la console ? Le test reste en cours ; vous pourrez le quitter à la prochaine ouverture. » (Oui / Non aux flèches, Non d'abord). Oui ne lance, ne lève et ne demande rien (T77 L5.4, décision 24) ; la ligne qui suit dit où le déroulé est enregistré.
- **Bouton « Quitter le test »** (T77 L5.5, décisions 10, 14, 33) : rangée fixe `#rangee-quitter`, toujours visible, sous le journal ; **aucune liaison de touche dédiée**. ←→ parcourent les
  choix de la question en cours **puis** le bouton (retour au premier choix ensuite) ; sans question, ← ou → le surligne (la touche suivante l'éteint) ; Entrée valide l'élément surligné et ne fait rien si rien
  n'est surligné ; ↑↓ restent au défilement. Grisé (`inactif`) quand il n'y a rien à quitter (`quitter_possible()` : déroulé démarré, pas fini sans tempo posé, ni quitté ni demandé).
  Validation = question locale Oui / Non (`question_sortie` de type `quitter`, Non d'abord) « Quitter le test ? La recette sera remise à zéro (environ N min), puis la plateforme passera en Pause. »
  (`Deroule.duree_remise` : dernière mesure, sinon durée écrite du chapitre). Oui **pendant le déroulé** : `deroule.quitter_demande = True` AVANT de lever `arret`, commande en cours interrompue,
  question en attente libérée ; le déroulé lance alors les actions `fin` (`quitter-le-test`, `verifier-fin`) sans question, quel que soit le moment (ligne (6) de la table des fins). Oui **après la fin du
  déroulé** (« Rester pour regarder ») : `ExecutionScreen` avec `lancement.preparer_geste(recette-quitter)` (`CONFIRM_RECETTE=1`, terminal rendu car `saisie_possible`). `q` ferme toujours la console sans quitter le test.
- **Liens** : touche `1`…`9` (puis `0` suivi de deux chiffres pour les liens 10 à 99, retenu en L4.7) → `open <url>` ; clic sur le lien → même action [À vérifier L3.1 dans
  iTerm2 et le terminal de Zed].
- **À la sortie de la console** (P7bis) : si un déroulé a eu lieu pendant la session, `console.py` réimprime son fil sur la sortie
  standard, puis le chemin de `deroule.log` : tout reste dans l'historique du terminal.

### 5.2bis Constats du lot L3.1 (Textual 8.2.8 sous Python 3.15.0) — à appliquer par L3.4 et L4.7
- Installation : 9 paquets, tous en Python pur (`py3-none-any`) : `textual 8.2.8`, `rich 15.0.0`, `markdown-it-py 4.2.0`, `mdit-py-plugins
  0.6.1`, `mdurl 0.1.2`, `linkify-it-py 2.2.0`, `platformdirs 4.13.5`, `Pygments 2.21.0`, `typing_extensions 4.16.0` ; `requirements-console.txt`
  les liste **tous**, avec leurs empreintes (`--require-hashes`). Python 3.15 n'est pas dans les classifiers de Textual, mais tout fonctionne.
- **`RichLog.auto_scroll` (vrai par défaut) ramène toujours en bas**, même si l'utilisateur a remonté : mettre `auto_scroll=False` et gérer
  le suivi (sous-classe : `watch_scroll_y` — suivi actif si en bas, coupé si l'on remonte ; chaque `write(…, scroll_end=suivre)`).
  `max_lines=None` par défaut : rien n'est effacé.
- `Binding("end", …, priority=True)` au niveau de l'application pour que Fin marche sans focus ; boutons de la zone basse en
  `can_focus=False` pour que le journal garde flèches et PgUp.
- **Liens cliquables dans un `RichLog`** : segment `rich.text.Text` avec `Style(link=url, meta={"@click": "app.ouvrir(n)"})` (le clic
  appelle l'action ; `link` donne en plus un lien OSC 8) ; ouverture par `open <url>` via un « ouvreur » remplaçable dans les tests
  (`App.open_url(url, *, new_tab=True)` existe aussi).
  **Une marque propre à chaque ligne de lien** dans `meta` (ex. `"ligne": n° d'occurrence`) : sans elle, un même lien redonné par
  plusieurs étapes a un style identique, Rich met en cache les styles égaux et leur donne le même identifiant de lien, et le survol
  d'une ligne illumine toutes les autres (constat de l'utilisateur, T74).
- **Ctrl+C** : par défaut `Binding("ctrl+c", "help_quit", system=True)` (notification « Press ctrl+q to quit ») ; Ctrl+Q quitte. La console
  lie explicitement `ctrl+c` (priorité haute) à « interrompre » ; sans commande en cours, rien.
- Pseudo-terminal : `\n` devient `\r\n` (ignorer les segments vides) ; fin du maître signalée par `OSError` (EIO) ; fermer l'esclave
  dans le parent ; lecture dans un `@work(thread=True)`, affichage par `call_from_thread`.
- Tests : `App.run_test()` + `Pilot` sous `IsolatedAsyncioTestCase` : 0,23 s par test simple.

### 5.2ter Retours de l'utilisateur sur la phase 3 (21/10/2026) — règles d'ergonomie, valables pour tous les écrans
- **Oui / Non aux flèches (T77, L5.2 ; déc. 33 et 38)** : toute question Oui / Non (confirmation « Lancer ? (o/n) », question d'interruption de l'écran
  d'exécution) se répond aux flèches ←→ et à Entrée, comme les questions de l'écran « Test » ; `o`, `n`, le clic et Échap (= Non) restent ; **Non est
  surligné à l'ouverture** (Entrée par mégarde ne lance rien) ; le choix surligné est plein, en gras et marqué « ▶ ».
- **Mêmes touches partout** : **Échap revient toujours à l'écran précédent**, sur **tous** les écrans, y compris l'écran « Test » (avec la
  question « Revenir à l'accueil ? » si un test est suivi) ; `q` / Ctrl+Q quittent partout ; flèches, Entrée, `/`, F1, Fin et les touches
  numériques des liens ont le même sens partout où elles existent ; la ligne d'aide des touches se trouve toujours au même endroit : juste au-dessus du pied de page, sur tous les écrans. Un test
  vérifie que chaque écran lie Échap et que l'aide l'affiche (constat : la maquette de L3.1 n'avait pas Échap).
- **Une question bloque ce que la console allait faire** : « Êtes-vous prêt pour la suite ? » est posée **avant** une action de la console
  (lancer une commande, passer à l'étape suivante du déroulé) et **rien n'est lancé tant qu'on n'a pas répondu** (constat : dans la
  maquette, les évènements continuaient sans attendre la réponse). **Règle révisée le 23/10/2026 (décision D21 = C de l'utilisateur,
  `CONSOLE_UAT_USER_FRIENDLY.md`)** : le Quick Start est présenté en chapitres fonctionnels ; en **pas à pas** (bouton « Mettre en place le
  test », option `--pas-a-pas` des modes texte), la console s'arrête à la fin de chaque chapitre et, après t0, la plateforme est **retenue**
  (retenue de démonstration de `demo-break` : Renovate, pipelines Woodpecker « en attente d'approbation », réparation, fusion, scan de la
  production) jusqu'à « J'ai vu — chapitre suivant » ; « Tout enchaîner », un arrêt du test ou la sortie du suivi la lèvent. Le temps
  passé à regarder est retiré des délais du moteur (retards, durée limite). En **continu** (« En continu », ou sans `--pas-a-pas`), rien
  ne change : la plateforme avance seule après t0 et la console se contente de montrer ce qui se passe.
- **Chapitres** (`[[chapitre]]` du scénario, noyau `chapitres.py` pour l'écran) : un chapitre regroupe des actions et des étapes sans rien
  changer à leurs conditions ; il porte le texte fonctionnel, la partie technique, les sous-étapes attendues (jalons `::jalon::` écrits
  par les scripts quand `MCA_JALONS=1`), les liens et les constats ; ses crochets `au_debut`, `a_la_fin`, `pour_continuer` lancent les
  actions `quand = "pas-a-pas"` (retenue), en pas à pas seulement. `scenario.valider` vérifie que chaque action et chaque étape est dans
  un seul chapitre, dans l'ordre. L'écran affiche la carte du chapitre au-dessus du journal ; l'accueil du déroulé ne répète plus but ni
  identifiants (la présentation les a donnés) ; une ligne de sortie n'est une alerte que si le script la déclare comme telle.
- **Plus de couleurs** : risque (vert / orange / rouge) en fond ou en pastille bien visible, titres et familles en couleur, élément choisi
  en surbrillance franche, bandeau MCA en couleur, zone de question du bas sur fond distinct, symboles du déroulé colorés (✔ vert,
  … bleu, ⚠ orange, ✖ rouge, ▶ cyan) ; lisible sur fond sombre et clair.

### 5.3 Règles pour la couche d'écran
- N'utiliser que les classes et méthodes listées dans `mca/console/API_TEXTUAL.md` (générée en L3.1 à partir de la version
  installée) ; un test vérifie que chaque nom de cette fiche existe dans la version installée.
- Aucune logique dans `ui/` : l'écran affiche les évènements du noyau et transmet les choix de l'utilisateur.
- Tests d'écran (`App.run_test()`) : vérifier des **textes et des états** (élément choisi, contenu du panneau, présence d'une ligne dans le
  déroulé, question affichée) ; pas de capture d'écran de référence.

## 6. Explications des commandes lancées par le Quick Start (P10) — premier jet, à relire
Ces textes vont dans `quick_start.toml` (`[[action]].explication`). Ils disent ce que la commande change sur la plateforme, de quoi à
quoi, et ce que cela permet d'observer. Les valeurs viennent d'`ALL_COMMANDS.md` §6.2 et du plan de recette.

- **Remise à zéro de la recette** (`./reset_mca.sh acceptance`, de quelques secondes à 2 min ; au début **et** à la fin du test) : « Je remets la plateforme dans l'état de départ
  du test, quoi qu'il se soit passé avant : je retire les projets de démonstration restés en place, je recrée `demo-app` avec le même
  code mais sans ses PR, issues et analyses de test, je supprime les preuves des pipelines et les comptes de test, je rétablis les
  composants qu'un test de panne aurait coupés, et je remets les délais normaux. Je ne touche ni à l'installation, ni aux images, ni à
  la production de `demo-app`, qui continue de tourner. Ainsi, ce test ne dépend d'aucun test précédent. »
- **Tempo rapide** (`./pace_mca.sh on`, 5 à 40 s) : texte de `CLI_PLAN.md` §4.3 (Renovate 15 min → 1 min ; contrôleur 60 s →
  5 s ; scan des failles en production 6 h → 2 min ; attente du démarrage 300 → 90 s ; relances 60 → 10 s ; ce qui ne s'accélère pas).
- **Contrôle de conformité** (`./mca-init-day0-kiac_mca.sh --verify`, 1 à 2 min) : « Je vérifie, sans rien modifier, que la
  plateforme est prête : registre d'images joignable depuis chaque nœud, isolation réseau des agents d'IA, IA locale qui répond,
  accès Internet sortant du cluster, production de `demo-app` saine. Si un point échoue, le test s'arrête ici : il ne prouverait rien
  sur une plateforme abîmée. »
- **Enregistrement de `demo-break`** (`./acceptance_mca.sh project add demo-break`, 30 s à 2 min) : « Je crée dans Forgejo le dépôt
  `demo-break`, une petite application dont la bibliothèque `marked` est volontairement en 3.0.8, version qui a des failles connues.
  Je l'enregistre dans la chaîne : protection de `main` (seul MCA peut fusionner), pipelines Woodpecker, et un premier contrôle de
  `main` qui doit trouver les failles connues (preuve que le détecteur fonctionne). Il n'y a pas encore de production : l'enregistrement
  ne met jamais `main` en production, la première mise en production viendra de la première PR validée par la chaîne. » (Texte revu
  par T87 : aucun nombre de failles écrit en dur, il est lu dans les données ; la commande interne du kit de recette n'est pas écrite
  dans le journal, seule celle des commandes d'administration réelles comme `--verify` l'est.)
- **Passage de Renovate immédiat** (`./acceptance_mca.sh renovate run`, action `si-retard` sur 5.2) : « Renovate n'a pas encore
  ouvert la PR de sécurité ; je le fais passer tout de suite au lieu d'attendre son prochain passage. Cela ne change rien d'autre. »
- **Remise en état de fin** (`./reset_mca.sh acceptance` puis `./mca-init-day0-kiac_mca.sh --verify`, étape 8 du plan de
  recette) : « Je retire tout ce que ce test a créé (dépôt `demo-break`, ses PR, pipelines, analyses et sa production), je lève les pannes
  éventuelles et je remets les délais d'exploitation, puis je vérifie que la plateforme est saine. Elle est prête pour un autre test, qui
  commencera de toute façon par sa propre remise à zéro. »

## 7. Lots

Chaque lot : un sous-agent (modèle indiqué), qui ne touche **que** les fichiers listés, termine par `./check_all.sh` vert, écrit son
compte rendu ; l'agent principal relit le diff, relance `./check_all.sh`, commite (un commit par lot, message en français), met à jour le
journal de `PLAN_AND_REVIEW.md` §8. Un lot qui ne peut pas satisfaire un critère s'arrête et le dit (jamais de critère assoupli).
`check_all.sh` est implicitement autorisé à **tout** lot qui crée un module de test ou un script (lignes `unittest` et `SCRIPTS`).

### Phase 3 — structure et liste des commandes (aucun lancement)
| Lot | Objectif | Fichiers | Critères d'acceptation | Modèle | Temps agent |
|---|---|---|---|---|---|
| **L3.1** | Preuve de faisabilité dans `/tmp/mca-poc/` (jetable, rien dans le projet sauf le verdict au journal et `API_TEXTUAL.md`) | `/tmp` ; `mca/console/API_TEXTUAL.md`, `mca/console/outils/generer_api_textual.py` | (a) Textual épinglé installé sous 3.15 sans compilation (`--only-binary :all:`) ; sinon arrêt et question à l'utilisateur (plan B : Python 3.14 installé pour la console seule, avec son accord) ; (b) script coloré en pseudo-terminal affiché en direct ; (c) `App.run_test()` sous `unittest` < 1 s ; (d) **l'utilisateur** ouvre un lien par touche et par clic dans iTerm2 et dans Zed (informatif : la touche suffit) ; (e) `Ctrl+C` lié explicitement n'arrête que le script ; (f) date et Python déclarés de la dernière version de Textual ; (g) `TERM_PROGRAM` ; (h) maquette de §5.2 (zones fixes, zone défilante qui suit le bas sauf si l'on remonte, question oui / non) ; (i) durée de `GET /repos/<id>/pipelines` mesurée par les fonctions du kit (`RECETTE_SOURCE_ONLY=1`, `load_wp_token`, `wp`), sans jamais afficher le jeton. Les essais `App.suspend()`, redimensionnement et `sudo` sont pour la phase 5 | Sonnet 5.5, élevé | 1 h + 2 min de l'utilisateur |
| **L3.2** | Lecture de la page de manuel et catalogue | `manuel.py`, `catalogue.py`, `commandes.toml`, `test_console_catalogue.py`, `check_all.sh` | §4.1 et §3.2 ; test de cohérence vert sur le vrai `ALL_COMMANDS.md` ; test des règles de dépendance ; le test échoue si l'on retire une entrée ou si l'on change un risque | Sonnet 5.5, élevé | 1 h 30 |
| **L3.3** | Lanceur et installation | `console_mca.sh`, `requirements-console.txt`, `.gitignore`, `check_all.sh`, `AGENTS.md` §3 | §3.3 ; l'agent lance `--installer` (dans le projet) ; la sortie de `--installer` cite `requirements-console.txt`, `.venv-console/` et la version ; `--help` ; `shellcheck` sans avertissement ; sans environnement, message clair et code 1 ; `check_all.sh` : tests d'écran par `.venv-console/bin/python` s'il existe, sinon la ligne finale devient « TOUS LES CONTRÔLES SONT VERTS (tests d'écran SAUTÉS : ./console_mca.sh --installer) » ; `AGENTS.md` §3 mis à jour en conséquence | Sonnet 5.5, élevé | 45 min |
| **L3.4** | Écrans Accueil, Commandes, Manuel (F1), Recette et Présentation du test ; navigation (Échap, q) | `console.py`, `ui/__init__.py`, `ui/app.py`, `ui/ecrans.py`, `ui/console.tcss`, `scenario.py` (`lire_entete`, liste des tests), `scenarios/quick_start.toml` (section `[test]` seulement), `test_console_ui.py`, `test_console_scenario.py`, `check_all.sh` | §5.1 ; le panneau suit le curseur ; chaque commande du catalogue s'affiche sans erreur (test qui parcourt toute la liste) ; Entrée n'exécute rien ; la liste « Recette » compte 36 entrées (Quick Start + 35) ; « Lancer le test » affiche le message prévu et n'exécute rien (faux exécuteur qui fait échouer le test s'il est appelé) ; aucun texte du test codé en dur dans `ui/` ; test : chaque nom d'`API_TEXTUAL.md` existe dans la version installée ; **tests d'écran exécutés** (pas de « SAUTÉS » accepté pour ce lot) | Sonnet 5.5, élevé | 2 h |
| **L3.5** | Documentation et validation | `ALL_COMMANDS.md` (nouvelle commande `./console_mca.sh`), `commandes.toml` (son entrée), `README.md`, `readme_mca.md`, `MANUEL_ADMINISTRATEUR.md`, `AIDE_MEMOIRE_COMMANDES.md`, `AGENTS.md` §4, `PLAN_AND_REVIEW.md`, `CLI_PLAN.md` (état des phases) | `grep` des documents impactés (règle d'`AGENTS.md` §6.7) ; **l'utilisateur** valide les quatre points du critère de la phase 3 (§1) | agent principal | 30 min + l'utilisateur |

### Phase 4 — Quick Start UAT de bout en bout
| Lot | Objectif | Fichiers | Critères d'acceptation | Modèle | Temps agent |
|---|---|---|---|---|---|
| **L4.1** | T61 : confirmation dans `project remove` et `remise-a-zero` | `acceptance_mca.sh`, `reset_mca.sh`, `test_confirmations_destruction.sh`, `test_recette_helpers.sh` (lignes 193, 196, 207 : passer `CONFIRM_RECETTE=1`, et ajouter le cas « refus sans confirmation »), `commandes.toml` (`confirmation_interne = true` et `saisie_possible = true` pour ces trois commandes), `ALL_COMMANDS.md`, `USER_ACCEPTANCE_TEST_PLAN.md` (étape 8, remise à zéro), `AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md` §7, `MANUEL_ADMINISTRATEUR.md` | Les trois commandes (`project remove NOM`, `remise-a-zero`, `reset_mca.sh acceptance`) : si `CONFIRM_RECETTE=1` est présent, **aucune question** ; sinon, avec terminal, il faut taper le nom (ou `recette`) ; sans terminal, refus en code 1 sans rien appeler. `reset_mca.sh acceptance` pose la question **une seule fois** puis transmet `CONFIRM_RECETTE=1` à `acceptance_mca.sh reset` ; une remise à zéro confirmée ne redemande rien pour chaque `projet_retirer` interne (`acceptance_mca.sh:545`). Ancienne version prouvée en échec **dans une copie isolée** (piège du 21/10) | Sonnet 5.5, élevé | 1 h 15 |
| **L4.2** | Relevé enrichi (§4.2) | `acceptance_mca.sh` (`projet_etat`), `mca/recette/etat_format.py`, `test_recette_etat.py`, `test_recette_helpers.sh`, `USER_ACCEPTANCE_TEST_PLAN.md` (en-tête « 30 dernières »), `ALL_COMMANDS.md` §6.1 | Nouveaux champs présents (dont `taches[].raison`, `pannes_actives`, `hotes.projet`), rubriques existantes inchangées (test de non-régression sur l'ancien jeu d'essai) ; aucun corps de commentaire ni jeton dans la sortie (seule la première ligne de `raison`, 120 caractères) ; sans jeton Woodpecker : `null` + avertissement ; projet absent : `EXIT=0` ; sémantique de `branche` pour un `pull_request` constatée et notée ; durée réelle mesurée sur `demo-break` < 3 s | **Opus 5.5, élevé** | 2 h |
| **L4.3** | Conditions, sélecteurs, liens, moteur, imprévus, verdict (§4.5, §4.6) | `conditions.py`, `moteur.py`, `test_console_conditions.py`, `test_console_moteur.py`, `check_all.sh` | Tests écrits à la main : 5.3 / 5.4 dans un ordre ou dans l'autre ; calme passager entre deux PR (5.10 ne doit pas se faire) ; numéros de PR inversés ; nouveau pipeline `running` après un échec (5.4 reste faite) ; réparation réussie à la 2ᵉ tentative (`relance_sur`) ; PR fermée sans fusion puis recréée (`objet_remplace`) ; pipeline `killed` ; escalade « plafond » → NON CONCLUANT, « vulnérabilité » → NON CONCLUANT (écart sur le kit), autre ou sans raison → KO, sur objet non obligatoire → information ; retard puis `action_secours` une seule fois ; `objectif_atteint` puis suivi jusqu'à 5.10 ; `limite_min` ; étapes `sans objet` au verdict ; relevé en erreur ; 50 relevés rejoués en < 0,5 s | **Opus 5.5, élevé** | 5 h |
| **L4.4** | Le Quick Start en données et sa validation (§4.4, §6) | `scenario.py`, `scenarios/quick_start.toml`, `test_console_scenario.py`, `check_all.sh` | Validation §4.4.2 verte ; étapes conformes au tableau §4.4.1 ; chaque action a son explication (≥ 200 caractères, un effet sur la plateforme) ; ancres vers le plan de recette vérifiées | Sonnet 5.5, élevé | 2 h |
| **L4.5** | Exécution en pseudo-terminal (§4.7) et relevés (§4.3) | `execution.py`, `releve.py`, `test_console_execution.py`, `test_console_releve.py`, `check_all.sh` | Faux scripts seulement : sortie colorée, lignes avec `\r`, octets invalides, code ≠ 0, script long interrompu ; dernière ligne jamais perdue ; refus de tout environnement interdit ; rejeu fidèle sans appel au script ; cadence sans recouvrement | Sonnet 5.5, élevé | 1 h 30 |
| **L4.6** | Déroulé d'un test et rendu fil / JSON (§4.8, §4.9) ; `./console_mca.sh recette quick-start --fil` par `python3` du système | `deroule.py`, `fil.py`, `console.py`, `console_mca.sh`, `test_console_deroule.py`, `test_console_fil.py`, `check_all.sh` | Déroulé complet en rejeu avec faux effets : accueil, refus (non), ordre des prérequis, prérequis en échec → arrêt motivé **et** question de remise en état, état de départ incompatible → arrêt motivé, question, t0, action de secours, `objectif_atteint`, verdict, fin oui / non ; fil produit = fil de référence ; `--json` sans `--repondre-oui` s'arrête à la première question ; `gravite` et `verdict` présents ; `--fil` marche sans `.venv-console/` | Sonnet 5.5, élevé | 2 h |
| **L4.7** | Écran « Test » (§5.2) et activation du Quick Start dans « Recette » | `ui/ecrans.py`, `ui/app.py`, `ui/console.tcss`, `console.py` (réimpression à la sortie), `test_console_ui.py` | Zone défilante qui suit le bas sauf si l'on remonte ; zones fixes ; question oui / non ; sorties repliées après succès, dépliables (`d`) ; liens par touche ; Ctrl+C ; Échap → question de sortie ; fil réimprimé à la sortie ; tests d'états en rejeu ; **tests d'écran exécutés** (pas de « SAUTÉS » accepté) | Sonnet 5.5, élevé | 1 h 30 |
| **L4.8** | Passages réels, jeu de rejeu, mise au point, documentation | `mca/console/donnees_test/` (seulement des `releves/*.json`), ajustements de `quick_start.toml` (conditions, durées), `USER_ACCEPTANCE_TEST_PLAN.md` (« à jouer aussi depuis la console »), `MANUEL_ADMINISTRATEUR.md`, `ALL_COMMANDS.md`, `PLAN_AND_REVIEW.md`, `CLI_PLAN.md` | 1 passage enregistré, 1 à 2 passages de mise au point, 1 passage final : verdict **OK** et **aucun ⚠ `retard` sur une étape obligatoire** ; relevés versionnés sans secret (`test_repo_hygiene.sh`) ; jamais `deroule.log` ni une sortie de commande versionnés ; tout défaut d'MCA découvert devient une fiche `Txx` (jamais corrigé au passage) ; puis **l'utilisateur** joue le test | **Opus 5.5, élevé** | 2 à 3 h + passages réels (≈ 25 min chacun) |

**Lot ajouté après la validation de la phase 3** : **L3.6** — couleurs et Échap partout (§5.2ter) sur les écrans de la phase 3 ; fichiers `ui/ecrans.py`, `ui/app.py`, `ui/console.tcss`, `test_console_ui.py` ; critères : chaque écran lie Échap (test), aide identique, couleurs du §5.2ter ; Sonnet 5.5, élevé, 45 min.

**Ordre** : L3.1 → L3.2 → L3.3 → L3.4 → L3.5 (validation) → L3.6 → L4.1 → L4.2 → L4.3 → L4.4 → L4.5 → L4.6 → L4.7 → L4.8. Possibles en
parallèle : L4.1, L4.2 et L4.3 (fichiers disjoints) [Choix : séquentiel par défaut, plus simple à relire].

**Temps total d'agent** : phase 3 ≈ 6 h ; phase 4 ≈ 17 à 20 h, passages réels compris [estimation d'origine ; réel : phase 3 en 36 min, phase 4 en ≈ 5 h, passages réels compris].

### Phase 5 — lancer toutes les commandes depuis la liste (accord du 21/10/2026 ; plan du 22/10/2026)
Règles qui s'imposent : D17 précisée (§1) ; P2 et P2bis de `CLI_PLAN.md` §4.1 ; §5.2ter (mêmes touches partout, une question bloque) ;
le noyau `execution.py` (§4.7 : seul `CONFIRM_RECETTE=1`, jamais `--oui`, `CONFIRM_DESTROY`, `CONFIRM_RESET` ; `CONFIRM_*` hérités retirés).

**Comportement** : dans « Commandes », Entrée sur une commande `lancable = true` :
1. **Paramètres** : un formulaire demande les paramètres du gabarit (`projet` : choix parmi les projets de `mca/projects.yaml` et de
   `mca/recette/` ; `choix` : liste ; `texte`, `fichier` : saisie ; facultatif laissé vide = omis). Échap annule.
2. **Confirmation** (une seule, jamais zéro, §1) : 🟢 aucune ; 🟠 « Lancer ? (o/n) » avec la commande exacte ; 🔴 avec
   `confirmation_interne = true` : la question du script lui-même (pas de question de la console) ; 🔴 sans confirmation interne (aucune aujourd'hui,
   depuis T61) : la console ferait taper un mot (le nom du projet, sinon l'`id` de la commande). `console-recette-fil` ouvre l'écran « Test » du Quick Start (même
   déroulé). Aucun lancement d'une commande `lancable = false`.
3. **Exécution** :
   - `saisie_possible = false` : écran « Exécution » (même journal défilant que l'écran « Test » : rien n'est effacé, suit le bas sauf si l'on
     remonte, Fin reprend ; zone fixe haute : commande, risque, chronomètre ; zone basse : aide, Ctrl+C interrompt) ; sortie en direct par
     `execution.executer` en pseudo-terminal ; à la fin : code de sortie, durée, chemin du journal.
   - `saisie_possible = true` : la console **rend l'écran** au script (`App.suspend()`) : il pose ses questions dans le vrai terminal
     (mot de passe du Mac, jeton, nom du cluster) ; sa sortie est recopiée dans le journal `sortie.log` par `script -q` (macOS, avec un vrai
     terminal ; jamais `-k`, donc les touches tapées ne sont pas enregistrées : les saisies masquées sont absentes du journal, les saisies
     visibles y figurent) ; sous `script`, un enfant tué rend le numéro nu du signal : si `^C` figure dans la copie et que le code vaut 2, 9 ou 15, la console rapporte 128 + code (130, 137, 143) et marque la commande interrompue (T72) ; au retour, l'écran « Exécution » affiche le code de sortie, la durée et les 20 dernières lignes de la sortie.
   - Journal de chaque lancement : `/tmp/mca-console/<AAAAMMJJ-HHMMSS>-commande-<id>/sortie.log`.
4. **Historique** de la session (touche `h` dans « Commandes ») : heure, commande, code, durée, journal.

| Lot | Contenu | Fichiers | Critères d'acceptation | Modèle |
|---|---|---|---|---|
| **L5.1** | Noyau du lancement : `lancement.py` (paramètres → `argv` par `execution.construire_argv`, règle de confirmation par commande, liste des projets, session et historique) | `mca/console/lancement.py`, `test_console_lancement.py`, `check_all.sh` | Règle de confirmation testée pour **chaque** commande du catalogue (aucune 🔴 sans confirmation, aucune double question) ; `--oui` et `CONFIRM_*` impossibles ; paramètres facultatifs omis ; liste des projets lue sans cluster | Sonnet 5.5 |
| **L5.2** | Écrans : formulaire de paramètres, confirmation, « Exécution » (pseudo-terminal), `App.suspend()` pour les commandes à saisie, historique | `ui/ecrans.py`, `ui/app.py`, `ui/console.tcss`, `test_console_ui.py`, `console.py` si besoin | Tests d'écran avec exécuteur factice : chaque niveau de risque, refus, Échap partout, Ctrl+C, suivi du bas, `suspend` appelé pour les commandes à saisie (faux), aucun processus réel | Sonnet 5.5 |
| **L5.3** | Invariant **exécuté** des confirmations (§4.3 de la relecture Fable) : pour chaque commande `confirmation_interne = true`, le vrai script, copié dans un dossier jetable avec de faux outils en tête du `PATH` et sans terminal, refuse sans rien appeler | `test_console_confirmations.py` (ou extension de `test_confirmations_destruction.sh`), `check_all.sh` | Toutes les commandes concernées couvertes (le test échoue si une entrée du catalogue n'est pas couverte) ; jamais le vrai cluster (piège du 21/10) | Sonnet 5.5 |
| **L5.4** | Essais réels depuis le chemin de lancement de la console : toutes les commandes 🟢 lançables, puis les 🟠 réversibles (`tempo on`/`off`, `renovate run`) ; **interdit** sans l'utilisateur : 🔴 réelles, `sudo`, commandes à mot de passe ou jeton, `dump.sh` vers `forgejo-dump.zip` | journal, corrections éventuelles de la console | Chaque commande essayée : même code de sortie et même sortie qu'en terminal ; plateforme remise dans son état d'avant | Opus 5.5 |
| **L5.5** | Documentation (`ALL_COMMANDS.md` §10, manuels, aide-mémoire, `CLI_PLAN.md`), validation par l'utilisateur à son retour | documents | `grep` des documents impactés | agent principal |

## 8. Tests et contrôles
- Nouveaux modules du noyau ajoutés à la ligne `python3 -m unittest …` de `check_all.sh` (`python3` du système). Tests d'écran lancés
  par `.venv-console/bin/python -m unittest test_console_ui` s'il existe ; sinon `check_all.sh` le dit dans sa ligne finale : « TOUS LES
  CONTRÔLES SONT VERTS (tests d'écran SAUTÉS : ./console_mca.sh --installer) » ; un test sauté n'est jamais compté comme réussi : la ligne finale le dit, le compte rendu de chaque lot la cite telle quelle, et les lots
  qui touchent `ui/` (L3.4, L4.7) exigent que les tests d'écran soient exécutés.
- **Aucun test n'atteint le vrai cluster** : effets injectés (noyau), faux scripts dans un dossier jetable désigné par
  `MCA_CONSOLE_RACINE` (exécution), faux `kubectl` / `kiac` / `sudo` en tête du `PATH` (scripts bash). Rappel : piège du 21/10
  (`AGENTS.md` §5).
- Jeux d'essai : relevés écrits à la main, puis relevés réels enregistrés (L4.8) ; aucun secret (liste blanche d'`etat_format.py` ;
  `test_repo_hygiene.sh`).
- `./check_all.sh` vert à la fin de chaque lot et immédiatement avant chaque commit.

## 9. Règles pour les agents qui codent
- Lire avant de commencer : `AGENTS.md`, ce document (§1 à §8), `CLI_PLAN.md` §4.1 (principes), et pour la couche d'écran
  `mca/console/API_TEXTUAL.md`.
- Ne toucher que les fichiers du lot ; un défaut trouvé ailleurs devient une fiche `Txx` dans `PLAN_AND_REVIEW.md` §6.
- Le noyau ne dépend que de la bibliothèque standard ; imports à plat (§3.2) ; textes affichés en français ; aucun secret lu, affiché ou
  enregistré.
- Ne jamais assouplir un test ; prouver qu'un nouveau test échoue sans le code (dans une copie isolée pour les scripts bash).
- Pas de `sudo`, pas d'installation hors `.venv-console/`, rien hors du projet et de `/tmp`.
- Compte rendu de fin de lot : fichiers modifiés (raison), critères satisfaits (commande → résultat), non vérifié, dernière ligne de
  `./check_all.sh`.

## 10. Orchestration par l'agent principal
- Un lot = un sous-agent (modèle du §7), lancé avec un prompt qui cite ce document, le lot, ses fichiers et ses critères ; l'agent
  principal relit, contrôle, commite, journalise, et parle seul à l'utilisateur.
- Arrêts prévus pour l'utilisateur : critère (d) de L3.1 (liens), fin de L3.5 (validation de la phase 3), fin de L4.8 (son passage du
  Quick Start).
- **Limite d'utilisation de l'abonnement** : au lancement, l'agent programme une reprise automatique à l'heure de remise à zéro donnée
  par l'utilisateur ; à la reprise, il relit le journal et `git status` et reprend le lot interrompu depuis son dernier état vérifié
  (un lot interrompu n'est jamais commité). La session doit rester ouverte.

## 11. Points ouverts restants
| # | Point | Où il se tranche |
|---|---|---|
| 1 | Clic sur un lien dans le terminal de Zed (souris reçue par Textual ?) ; la touche numérique reste toujours disponible | **Tranché** : liens par touche et par clic vérifiés par l'utilisateur dans iTerm2 et dans Zed (L3.1 (d)) |
| 2 | Pagination de `GET /repos/<id>/pipelines` ; sémantique de `branche` pour un `pull_request` | **Tranché** par les constats de L4.2 (§4.2) : `perPage` lu (`per_page` ignoré), 50 par page par défaut ; pour un `pull_request`, `branch` = branche cible, la PR se reconnaît à `ref` |
| 3 | Comportement d'`auto_scroll` et liaison par défaut de `ctrl+c` dans la version épinglée | **Tranché** en L3.1 : `auto_scroll=False` avec suivi géré par la console, constats au §5.2bis |
| 4 | Python 3.15 très récent (plan B : Python 3.14 local à la console, avec l'accord de l'utilisateur) | **Tranché** en L3.1 (a) : Python 3.15 accepté (tout fonctionne, §5.2bis), plan B inutile |
| 5 | Adresse exacte du tableau de bord SonarQube d'un projet | **Tranché dans le code** : `http://<hôte SonarQube>/dashboard?id=<projet>` (`mca/console/conditions.py`) ; non vérifié en réel dans un navigateur |

Tranchés depuis la version 1 (par les relectures, §13) : `--verify` reste un prérequis ; objet = le plus ancien puis figé, sauf PR fermée
sans fusion ; question en fin de test pour la remise en état ; remise à zéro de quelques secondes à 6 min acceptée.

## 12. Pour les modèles relecteurs
**Ce qu'on vous demande** : trouver ce qui empêcherait un agent de coder sans encombre. Répondez dans un fichier
`CLI_PLAN_REALISATION_RELECTURE_<modèle>.md`, en trois parties : (1) erreurs factuelles (avec fichier:ligne) ; (2) manques ou
ambiguïtés qui obligeraient un agent à deviner ; (3) propositions, classées par gain.

**Vérifications utiles** (lecture seule) :
```bash
sed -n 579,602p acceptance_mca.sh; sed -n 19,54p mca/recette/etat_format.py   # relevé actuel et liste blanche
sed -n 1546,1560p mca_controller.py                                           # API Woodpecker utilisée
grep -n '\*\*MCA' mca_controller.py mca_core.py                         # titres des commentaires
sed -n 18,54p ALL_COMMANDS.md                                                    # index
grep -n '^### \|^\*\*5\.' USER_ACCEPTANCE_TEST_PLAN.md | sed -n 1,40p             # étapes du Quick Start
sed -n 30,40p check_all.sh                                                       # lancement des tests Python
```

## 13. Relectures intégrées (version 2)
Chaque constat a été vérifié dans le code avant d'être retenu. « Retenu » = intégré au paragraphe indiqué.

| Constat (relecteur) | Verdict | Où |
|---|---|---|
| TOML invalide avec `;` (Fable E1) | Retenu, vérifié (`TOMLDecodeError`) | §4.1 |
| Pipeline de PR reconnu par `ref`, pas par `branche` (Fable E2) | Retenu | §2, §4.2 |
| Raison de l'escalade absente du relevé ; verdicts du plan de recette (Fable E3) | Retenu, vérifié (`etat_format.py:34-36`, §0.2) | §4.2 (`raison`), §4.6.1, §4.6.2 |
| `CONFIRM_RECETTE` : prérequis **et** fin (Fable E4) | Retenu comme application de D17 (une seule confirmation par action destructrice : la question de fin vaut confirmation) ; en 2.1, la fin est la remise à zéro de la recette, comme à l'étape 8 du plan de recette | §1, §4.4, §4.7, §4.8 ; registre |
| Grammaire de l'index (Fable E5, A2 ; Argon EF-2) | Retenu, sous la forme d'Argon (couverture et ensembles de risques, sans découpage) ; index d'`ALL_COMMANDS.md` aligné sur ses paragraphes (commit `536de24`) | §4.1 |
| Ancres `##` et `###` (Argon EF-2) | Retenu, vérifié | §4.1 |
| Ligne finale de `check_all.sh` avec « SAUTÉS » (Fable E6) | Retenu, vérifié (`check_all.sh:38`) | §8, L3.3 |
| Day-0 sans terminal : pas de question, attente possible sur `/etc/hosts` (Fable E7) | Retenu | §2, §4.7, §4.8 |
| Remise à zéro de recette 🟠 dans l'index, 🔴 dans le paragraphe (Argon EF-1) | Retenu, corrigé dans `ALL_COMMANDS.md` et `AIDE_MEMOIRE_COMMANDES.md` | §2 |
| Tests existants qui supposent l'absence de question (Argon EF-3) | Retenu, vérifié (`test_recette_helpers.sh:171`, `:175`, `:195`) | L4.1 |
| 5.1 déjà vraie à t0, lien vers l'issue (Argon EF-4, Fable Q1) | Retenu | §4.4.1 |
| Étape en échec = première étape en échec (Argon EF-5) | Retenu | §4.2 |
| `pipeline_pr` « il existe », pas « le plus récent » (Argon A-1) | Retenu : sans cela, 5.4 deviendrait fausse dès le pipeline suivant | §4.5 |
| Calme depuis N s : calcul pur sur `fin` (Argon A-2) plutôt qu'un état mémorisé (Fable A7) | Retenu (Argon) | §4.5 |
| Valeurs de condition puis objets ; gabarits d'adresses (Argon A-3) | Retenu | §4.5 |
| Action de secours `renovate run` (Argon B-1, Fable A1) | Retenu : automatique, une fois, avec son explication (proposition d'Argon ; une question, proposée par Fable, interromprait un test qui se veut de bout en bout) | §4.4, §4.6, §4.8 |
| Fin du suivi : `objectif_atteint` puis verdict (Argon B-2) | Retenu | §4.6.2 |
| `etat` sur projet absent pourrait échouer (Argon B-3) | **Non retenu** : mesuré, `EXIT=0` (§2) ; le critère « projet absent : `EXIT=0` » est ajouté à L4.2 | L4.2 |
| En-tête `[test]` et liste des tests dès la phase 3 (Argon A-4, P-8 ; Fable A13) | Retenu | §4.4.2, L3.4 |
| `check_all.sh` absent des fichiers des lots (Argon P-1) | Retenu (autorisé à tout lot qui crée un test) | §7 |
| `reset_mca.sh acceptance` sous `CONFIRM_RECETTE=1` : aucune question (Argon A-5, Fable A14) | Retenu | L4.1 |
| Sorties des commandes repliées après succès (Argon A-6, P-9) | Retenu | §4.8, §5.2, L4.7 |
| Réimpression du fil à la sortie (Argon A-7, P-7) | Retenu | §5.2, L4.7 |
| Avis sur les points ouverts 3, 4, 5 (Argon Q6) | Retenu | §11 |
| Fil et JSON sans environnement (Fable A3) | Retenu | §3.3, L4.6 |
| Convention d'import (Fable A4) | Retenu | §3.2 |
| Règle d'ancre vers le plan de recette (Fable A5) | Retenu | §4.4.2 |
| Le relevé n'a qu'une issue (Fable A6) | Retenu (sélecteur `issue_dette`) | §4.5 |
| `relance_sur` (Fable A8) | Retenu | §4.4, §4.6 |
| Objets obligatoires dérivés des étapes (Fable A9) | Retenu | §4.6 |
| PR fermée et recréée : nouvelle résolution (Fable A10) | Retenu | §4.5 |
| Limites des commentaires et détails (Fable A11) | Retenu | §4.2 |
| Ordre imposé des prérequis (Fable A12) | Retenu | §4.8 |
| Dépendances de fichiers entre lots (Fable A15) | Retenu | L3.5, L4.1, L4.2 |
| Pièges du pseudo-terminal (Fable A16) | Retenu | §4.7 |
| Liaison Ctrl+C (Fable A17) | Retenu | §5.2, L3.1 |
| Ne versionner que les relevés (Fable A18) | Retenu | §3.1, L4.8 |
| Pas d'alerte de durée sur t0 (Fable A19) | Retenu | §4.4.1 |
| Étapes « sans objet » au verdict (Fable A20) | Retenu | §4.6.2 |
| `gravite` et `verdict` dans le JSON (Fable A21) | Retenu | §4.9 |
| Sélecteur « après tel objet » (Fable A22) | Reporté à la phase 6 (sans effet sur le Quick Start) | — |
| Critères vérifiables par une commande (Fable Q3) | Retenu | L3.3, L4.4, L4.8 |
| +2 h sur le moteur (Fable) ; test de performance (Fable P12) | Retenu | L4.3 |

### 13.2 Vérification indépendante de la version 2 (corrections de la version 2.1)
| Constat | Correction |
|---|---|
| Lignes citées des tests qui supposent l'absence de question : `:171`, `:175`, `:195` sont des commentaires et un `grep` | `test_recette_helpers.sh:193`, `:196`, `:207` (§2, L4.1) |
| `issue_dette[].etat` en `open` / `closed`, conditions en français | traduction dans `issue_etat` (§4.5) |
| `pannes` est un texte | champ structuré `pannes_actives` (§4.2), utilisé par `aucune_panne` |
| Aucun moyen de passer `NOM` à une action | `parametres = { NOM = "{projet}" }` et sa validation (§4.4, §4.4.2) |
| t0 et 5.7b sans ligne `**… — ` dans le plan de recette | `reference` facultative ; t0 → « Étape 3 », 5.7b → « 5.7 » (§4.4.1, §4.4.2) |
| `saisie_possible` faux après T61 | L4.1 passe aussi `saisie_possible = true` ; règle (8) du test ; chiffre « 7 » retiré |
| Normalisation `index` / `cellule`, règle des lignes non lançables, règle inverse | §4.1 |
| `fast status` 🟠 dans l'index alors qu'il est en lecture seule | `ALL_COMMANDS.md` corrigé (🟠 / 🟠 / 🟢, commit `3478288`) |
| Escalade « vulnérabilité » classée KO, alors que le plan de recette parle de refus voulu et d'écart sur le kit | NON CONCLUANT avec « écart sur le kit » (§4.6.1) |
| `CLI_PLAN.md` §4.7 disait la sortie texte inchangée | `CLI_PLAN.md` aligné |
| `[test]` sans prérequis ni identifiants (texte codé en dur sinon) | `prerequis_texte` et `identifiants` avec le NOM de la variable du mot de passe (jamais sa valeur) ; valeurs lues par `identifiants.py` (§4.4) |
| `CONFIRM_RECETTE` permis à toute action de prérequis ou de fin | seulement la commande `remise-a-zero-recette` (§1, §4.4, §4.7) |
| Confirmations en cascade dans `remise-a-zero` | L4.1 |
| Fin du test différente de l'étape 8 du plan de recette ; tempo laissé actif si le test s'arrête | fin = remise à zéro de la recette puis `--verify` ; même question à tout arrêt après le tempo (§4.8) |
| 5.10 pouvait se faire pendant un calme passager ; `5.10` codé dans le moteur | condition `aucune_pr_ouverte` ajoutée ; `etape_finale` dans le scénario (§4.4.1, §4.6.2) |
| Exemple TOML et tableau divergents sur `relance_sur` ; formats d'heure ; type de `tentative` ; texte réel de la raison ; ordre de reconnaissance « MODE DÉGRADÉ » ; raison absente | corrigés (§4.2, §4.4, §4.6.1) ; raison lue dans `stop_reason` (`mca_controller.py:452`) |
| Dépôt inconnu de Woodpecker ; liens fixes ; `{projet}` ; types d'évènements dispersés ; champs facultatifs ; `si_retard` / `si-retard` ; valeurs de `reussite` | §4.2, §4.4, §4.5, §4.9 |
| Variantes `teardown`, `--destroy (--teardown)`, `restore.sh [--oui]` ; `famille` redondante | §4.1 |
| Lettres des critères de L3.1 ; plan B Python 3.14 ; mesure Woodpecker sans lire le jeton ; qui lance `--installer` ; tests d'écran SAUTÉS dans les lots `ui/` ; test d'`API_TEXTUAL.md` rattaché | L3.1, L3.3, L3.4, L4.7, §8 |
| Écarts avec `CLI_PLAN.md` (nom de la commande du fil, `outils_agent.sh`, 31 → 32 lignes, 20 / 25 min) et numéros de lots du registre D17 | `CLI_PLAN.md` et `ARCHITECTURE_ET_DECISIONS.md` alignés |
| Durée de la remise à zéro (2 à 6 min), `:538` → `:537`, `load_wp_token` à `:2051`, motif de la liste des tests | §2, §4.4.2, §6, §11 |
