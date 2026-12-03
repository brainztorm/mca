# Installer et désinstaller la plateforme sur un Mac neuf : conception retenue

Ce document décrit la conception retenue pour MCA-313 : la première version, simple, de l'installation en une commande après un `git clone`, et de la désinstallation, avec leurs entrées dans la console.

Les questions 24 à 46 ont été tranchées par l'utilisateur le 31/10/2026 ; ses réponses, citées mot pour mot, et le débat (options étudiées, avis) sont dans le fil `comments.md`. La version de travail précédente de ce document, qui garde toutes les options et leur analyse, se lit dans git : `git show b82e13c:<chemin de ce fichier>`. Les faits et leurs sources sont dans `research.md`.

Aucun code, script ni configuration ne change à ce stade (règles n° 1 et n° 3 d'`AGENTS.md`).

---

## 1. En bref

- **Installer** : `bin/setup_mca.sh`, lancée dans un Terminal juste après le `git clone`, mène le Mac jusqu'à une plateforme installée, vérifiée et en Pause. Elle installe Homebrew et les outils, `container`, oMLX et son modèle, puis enchaîne la console, le script 1, le Day-0, `--finalize` et `--verify`, et propose le Quick Start. Une seule confirmation au début ; ensuite, la personne ne tape que le mot de passe du Mac et fait un seul geste : copier le jeton Woodpecker.
- **Essai à blanc** : `bin/setup_mca.sh --check` dit, sans rien modifier, ce qui est prêt et ce qui manque, avec la commande exacte pour chaque manque, et rend un verdict go / no-go.
- **Reprise** : relancée après une interruption, la commande refait seulement ce qui manque ; chaque étape regarde l'état réel du Mac (aucun fichier d'état).
- **Désinstaller** : `bin/teardown_mca.sh --purge-images`, qui existe déjà, enlève le cluster et ses traces hors du projet ; il ne touche jamais à ce qui sert à réinstaller et affiche à la fin ce qui reste sur le Mac, avec la commande pour enlever chacun.
- **Console** : « Installer la plateforme » quand il n'y a aucun cluster ; « Désinstaller la plateforme » à la place de « Tout effacer » ; « Remettre les tests à zéro » directement à l'accueil ; « Reconstruire le cluster (images gardées) » seulement dans « Toutes les commandes ».
- **Défaut corrigé** : `bin/platform_mca.sh status` dit « aucun cluster » quand `kiac` est absent ou ne connaît pas le cluster, même avec un contexte `kubectl` périmé.

---

## 2. Les décisions retenues

| N° | Décision | Remplace |
|---|---|---|
| 24.1 | La commande installe elle-même, après une seule confirmation | — |
| 26.2 et 46.2 | Elle installe aussi l'application oMLX et son modèle ; si une étape d'oMLX échoue, elle bascule sur une installation à la main guidée | — |
| 27.3 | À la fin : `--verify`, puis « Lancer le Quick Start de recette ? (o/N) » | — |
| 29.1 | Pas d'installation sans Internet dans cette issue (MCA-72) | — |
| 30.1 et 41.1 | Deux commandes, installer et désinstaller ; pas de commande de réinstallation ; désinstaller = `bin/teardown_mca.sh --purge-images` existant ; `container`, oMLX et Homebrew restent sur le Mac, la désinstallation affiche les commandes pour les enlever | le détail de 30.1 (relevé de ce que pose l'installation, désinstallation de `container` et d'oMLX) |
| 32 | La désinstallation n'enlève jamais ce qui sert à réinstaller : téléchargements, cache d'images, console | l'effacement du cache par `bin/reset_mca.sh all` et `--purge-all` |
| 33.2 | Pas de sauvegarde de Forgejo avant la désinstallation ; la confirmation avertit de la perte (sauvegarde et reprise : MCA-314) | — |
| 35.1 | Accueil : Installer, Désinstaller, Remettre les tests à zéro ; « Reconstruire le cluster (images gardées) » (`bin/reset_mca.sh platform`, inchangé) dans « Toutes les commandes » seulement ; « Tout effacer » retiré | les trois niveaux de « Remettre à zéro… » (MCA-149) |
| 39 bis | macOS 26 pour l'instant ; sur un autre macOS, avertissement « non vérifié », sans blocage ; pas de contrôle de la mémoire | 39 (26 ou 27) |
| 47.1 | La preuve sur le Mac Studio se fait sous **macOS 26** (*« 47.1 »*) ; si sa réinstallation a donné macOS 27, macOS 26 est réinstallé avant la preuve | — |
| 40.2 | oMLX installé par la commande écoute seulement sur le Mac et le réseau des machines virtuelles (`127.0.0.1,192.168.64.1`), avec une clé propre au Mac | — |
| 42.1 | Les gros téléchargements sont dans le projet (`.local/downloads/`) | — |
| 44.1 | Les outils viennent de Homebrew ; versions relevées, avertissement si elles diffèrent de celles du MacBook Pro | 25.1, 28.2 (kit à versions fixées) et 34.1 (outils dans `.local/tools/`) pour les outils |
| 45.1 | Jeton Woodpecker : geste guidé raccourci ; l'automatisme sans navigateur est MCA-316 | 36.1 |
| 37 et 38 | Pas de Python autonome (Python de Homebrew) ; ce qui est déjà installé est utilisé tel quel, avec un avertissement si la version diffère | — |
| 55 | La preuve réelle se fait **sur ce Mac Studio, tel qu'il est** (Homebrew, outils, `container` et oMLX déjà présents) : *« c'est un bon test puisque il y a déjà des choses installées … on verra donc si l'installation et la désinstallation sont résilientes et peuvent s'adapter »* | le « Mac neuf » de la preuve (47.1 reste : macOS 26) |
| 56 | oMLX déjà installé : vérifié et respecté (56.1), mais **le modèle de la plateforme est toujours assuré** : *« s'il n'en dispose pas, il faut le télécharger pour faire en sorte que OMLX soit conforme à la plate-forme »* | « oMLX utilisé tel quel » (38) pour oMLX |
| 57 | **Principe d'adaptation**, installation et désinstallation : *« s'il y a quelque chose de déjà là … on regarde si c'est compatible avec la plate-forme, si ça l'est tant mieux on garde sinon on complète ou on installe la bonne version. Si on désinstalle et qu'un composant est absent … pas besoin de l'enlever »* | « utilisé tel quel » (38) ; options 57.1 à 57.3 |
| 58.1 | Le Mac de la preuve clone depuis `origin` (sur ce Mac Studio : clone local dans `/Users/fire/code/projects/mca_test`) ; `git bundle` en secours. Depuis le 31/10/2026 au soir, `origin` est le dépôt principal `forgejostudio:fire/mca.git` (ForgejoStudio, Forgejo de Homebrew sur ce Mac Studio, hors plateforme) ; le dépôt d'iCloud n'est plus qu'une copie de secours, on n'y pousse plus | — |
| 59.1 | Le contrôle complet dit « non vérifiable » pour les archives du cache d'images tant que `.local/offline-images/` n'existe pas, et reste exigeant quand il existe | — |
| 61.2 | La désinstallation n'enlève jamais les logiciels généraux (Homebrew, outils, `container`, `kiac`, oMLX et leurs données) ; « Ce qui reste » garde pour chacun la commande pour l'enlever, **avec un avertissement sur chaque ligne** (« peut-être le vôtre » ; « efface aussi les autres projets » pour le désinstalleur d'Apple avec `-d`, Homebrew et `~/.kiac`) | 61.1 et 61.3 |
| 63.2 et 64.2 | La désinstallation **efface** le fichier de vos mots de passe de la plateforme (`.local/secrets/mca.secrets.env`) et le fichier de clé d'oMLX de MCA (`~/.omlx/api_key`) ; les anciennes copies `api_key.avant-mca.<date>` sont gardées et citées ; **avant la confirmation**, elle prévient l'utilisateur et lui propose de sauvegarder ces deux fichiers (utilisateur : *« 3.2 ok Me prévenir l'utilisateur avant la désinstallation, s'il souhaite sauvegarder ce fichier. idem pour la question 4 »*) | 63.1, 63.3, 64.1, 64.3 |
| 62.1 | Le builder de `container` (~23 Go, partagé avec tout autre usage de `container build`) est gardé et signalé dans « Ce qui reste », avec la commande de MCA qui l'enlève | 62.2 (enlevé par `--purge-images`) et 62.3 |
| 65 | **Rosetta 2** : si le builder de `container` l'exige (`[build] rosetta = true`, le défaut d'Apple) et qu'il manque, l'installation l'installe (`softwareupdate --install-rosetta --agree-to-license`, licence d'Apple acceptée au nom de l'utilisateur, annoncée avant la confirmation) et `--check` le signale ; MCA ne modifie jamais le réglage de `container` (utilisateur, 01/11/2026 : *« OK modifie les spécifications en tenant compte des recommandations et corrections que tu as trouvé »*, recommandation du remède A ; `plan.md` §9 bis.4) | B : `[build] rosetta = false` dans le réglage de `container` (aucune commande pour le faire en 1.5.0, réglage global de l'utilisateur) |
| 66 | Les quatre défauts de la preuve L7 (sortie silencieuse du Day-0 sous bash 3.2, noyau de `container`, Rosetta 2, démarrage tenté sans cluster) se corrigent **dans MCA-313** (lot L7 bis, `plan.md` §9 bis), confiés à l'IA d'exécution, puis la preuve reprend (même citation) | Une issue de `future/` par défaut (règle du §9 de `plan.md`) |
| Revue du 01/11/2026 : 1.1, 2.1, 3.1, 5.1 | Fusion de `main` dans la branche avant la reprise de la preuve ; une seule définition de `kiac_connait_le_cluster` (dans le Day-0) ; l'utilisateur sauvegarde lui-même `~/.omlx/api_key` avant la désinstallation ; lecture `container system property list` permise avant « Installer ? » (utilisateur : *« ok avec ta recommendation »* ; `plan.md` §9 ter) | 1.2 (fusion seulement à la fin), 2.2 (deux copies), 3.2 (aucune sauvegarde), 5.2 (lecture après la confirmation) |
| Revue du 01/11/2026 : 8.1 (MCA-328) | La preuve se termine par la désinstallation de sa plateforme dans `mca_test/mca` ; `[ancien dossier]` réinstallera la sienne, hors de cette issue (utilisateur : *« 8.1 »*) | 8.2 (la plateforme de la preuve devient le cluster de test), 8.3 (personne ne réinstalle) |
| Revue du 01/11/2026 : 9.2 (MCA-335) | **Sorti d'MCA-313 le même jour (ligne suivante).** **`bin/reset_mca.sh all` est rétabli** : tout effacer, c'est-à-dire la plateforme puis **le dossier du projet en entier**, rien n'est gardé, les logiciels du Mac restent (précision de l'utilisateur, 01/11/2026 : *« on garde rien si on efface tout on efface tout … pas l'ordinateur mais tout ce qui concerne le projet … ce qui est supprimé c'est le dossier du projet »*), après la confirmation où l'on tape le nom du cluster ; refusé si du travail non sauvegardé s'y trouve (choix de l'agent) ; réinstaller : `git clone`, puis `bin/setup_mca.sh` ; **jamais joué en réel pour l'instant** (*« on ne teste pas cette suppression complète »*) (utilisateur : *« 9.2 on garde cette décision, mais on ne la teste pas. Ça va prendre trop de temps et je n'ai pas le temps. Ce qui n'empêche pas de tout bien faire pour que le jour où on veut tester tout soit en place. »* ; `plan.md` §9 ter.4 bis). Remplace, pour cette commande seulement, « plus aucune commande n'efface le cache d'images » des décisions 35.1 et 41.1 ; la désinstallation (`bin/teardown_mca.sh`) garde toujours le cache, et « Tout effacer » reste absent de la console | 9.1 (plus de commande « tout effacer ») |
| 01/11/2026, après la revue : « tout effacer » hors d'MCA-313 | **La réalisation de la décision 9.2 sort d'MCA-313 et devient MCA-337** (conception, plan repris du 9 ter.4 bis, choix de l'agent à arbitrer, question 10 de la console) ; dans MCA-313, `bin/reset_mca.sh all` reste refusé (lot L3), et la case d'MCA-149 « `reset_mca.sh all` joué en réel » reste ouverte (utilisateur : *« "reset_mca.sh all désinstalle la plateforme, puis efface le dossier du projet en entier," cette partie de suppression total devient maintenant un autre ticket futur. »*) | réaliser `all` dans MCA-313 (lot 9 ter.4 bis) |

---

## 3. Situation actuelle (constatée le 31/10/2026)

| Fait | Preuve |
|---|---|
| L'installation de zéro est une suite d'étapes à la main : prérequis, oMLX, script 1, Day-0, `/etc/hosts`, jeton Woodpecker, `--finalize`, `--verify` | `docs/manuals/administrator/installation.md` |
| Le Day-0 vérifie ses outils et s'arrête au premier qui manque, sans dire comment l'installer | `bin/mca-init-day0-kiac_mca.sh` : `for C in kiac container helm kubectl jq curl openssl shasum tar git ruby base64` |
| Le Day-0 réutilise un cluster existant sans rien supprimer | `ensure_cluster` : « Cluster existant : contexte … utilisé, aucune suppression. » |
| Le Day-0 demande le jeton Woodpecker quand il manque : saisie masquée, ou Entrée pour lire le presse-papier | `acquire_wp_token` |
| La console n'a aucune entrée pour installer ; elle offre « Remettre à zéro… » à trois niveaux : les tests, « Réinstaller la plateforme » (`bin/reset_mca.sh platform`), « Tout effacer » (`bin/reset_mca.sh all`) | `code/mca/console/plateforme.py` (`GESTES`, `NIVEAUX_REMISE`), `code/mca/console/commandes.toml` (`remise-a-zero-plateforme`, `remise-a-zero-tout`, `teardown`) |
| `bin/teardown_mca.sh` supprime le cluster (par `--destroy` du Day-0), les contextes, le jeton et les lignes de `/etc/hosts` ; `--purge-images` vide les images inutilisées du moteur ; `--purge-all` efface aussi `.local/offline-images/` | `bin/teardown_mca.sh` |
| `status` ne dit « aucun cluster » que si le contexte `kubectl` manque ; un contexte périmé le trompe | `bin/platform_mca.sh` (`if ! has_context`) |
| Le code demande Python 3.10 ou plus (syntaxe `X \| Y`, `match` dans 7 fichiers, dont `code/mca_controller.py` et `code/mca/console/moteur.py`) ; les tests et le préflight n'utilisent que la bibliothèque standard (les tests simulent `fastapi`, `requests`, `yaml`) | `code/tests/test_mca_controller.py` ; `code/mca/workers/llm_preflight.py` |
| Le manuel demande encore « Python 3.12+ avec `requests`, `fastapi`, `uvicorn`, `pyyaml` » : c'est inutile hors de l'image du contrôleur | `installation.md`, prérequis |
| Mac Studio, après `git clone` (relevé du 31/10/2026, avant sa réinstallation) : ni Homebrew, ni `container`, `kiac`, `helm`, `crane`, `shellcheck` ; Python 3.9.6 ; `kubectl` de Docker Desktop | relevé en lecture seule |
| MacBook Pro de référence (Homebrew) : `container` 1.5.0, `kiac` 0.9.0, `kubernetes-cli` 1.37.1, `helm` 4.3.1, `crane` 0.22.1, `shellcheck` 0.11.0, Python 3.15.0 ; oMLX 0.7.2 réglé à la main, écoutant sur `0.0.0.0` ; macOS 26.7.2 | `brew list --versions`, `brew info`, `kiac doctor` |

---

## 4. L'installation : `bin/setup_mca.sh`

### 4.1 Usage

| Commande | Effet |
|---|---|
| `bin/setup_mca.sh` | affiche ce qui manque et ce qui va être fait, demande « Installer ? (o/N) », puis installe ; sans terminal, refuse sauf `CONFIRM_SETUP=1` |
| `bin/setup_mca.sh --check` | essai à blanc : ne modifie rien ; tableau prêt / à faire, commande exacte pour chaque manque, verdict go / no-go |
| `bin/setup_mca.sh -h` | aide |

Code de sortie : 0 si la plateforme finit installée et vérifiée (ou, avec `--check`, si le verdict est go) ; 1 sinon ; 2 pour une option inconnue.

### 4.2 Les étapes

Chaque étape regarde d'abord si elle est déjà faite (colonne « Déjà fait si ») ; si oui, elle l'annonce et passe. Relancer la commande après une interruption reprend donc là où elle s'était arrêtée.

| N° | Étape | Déjà fait si | Action | Mot de passe du Mac |
|---|---|---|---|---|
| 0 | Le Mac convient | — | macOS 26 (sinon avertissement « non vérifié ») ; puce Apple ; au moins 100 Go libres (`AGENTS.md` §5) ; utilisateur administrateur ; accès à `github.com` et `huggingface.co` ; outils de développement d'Apple (`xcode-select -p`, forcément là après `git clone`). Bloquant : puce, place, droits, Internet | — |
| 1 | Homebrew | `brew` trouvé | `sudo -v`, puis l'installeur officiel avec `NONINTERACTIVE=1` (`research.md` §4.3) ; ajout de `eval "$(/opt/homebrew/bin/brew shellenv zsh)"` à `~/.zprofile` s'il n'y est pas ; la même ligne évaluée dans la commande elle-même | oui |
| 2 | Outils | chaque outil trouvé | `brew bundle --file config/Brewfile --no-upgrade` : `kubernetes-cli`, `helm`, `crane`, `shellcheck`, `python`, et la *cask* `saiyam1814/tap/kiac` ; **`container` à part** : `brew install container` seulement si aucune commande `container` n'existe (un `container` installé autrement, par exemple par le paquet d'Apple, est gardé : deux moteurs se disputeraient leurs services) | non |
| 3 | Moteur `container` | `container system status` répond | `container system start --enable-kernel-install` (télécharge son noyau la première fois) | non |
| 4 | Console | `bin/console_mca.sh --verifier` vert | `bin/console_mca.sh --installer` (Python de Homebrew) | non |
| 5 | Gros téléchargements | chaque fichier présent dans `.local/downloads/` avec la bonne empreinte | téléchargement depuis la liste `config/downloads.txt` (destination, adresse, empreinte), reprise d'un fichier interrompu (`curl -C -`), vérification ; un fichier faux est rejeté et retéléchargé | non |
| 6 | oMLX | voir §5 | voir §5 | non |
| 7 | Adresse du Mac vue des machines virtuelles | `container network inspect default` donne l'adresse de `OMLX_BASE_URL` | aucune : no-go avec l'explication si elle diffère | — |
| 8 | Cache d'images | ce que dit le script 1 (`[Skip]`…) | `bin/offline_images_download_script_kiac_mca.sh` | non |
| 9 | Plateforme, phase 1 | — (le Day-0 réutilise un cluster existant) | `bin/mca-init-day0-kiac_mca.sh` | oui, pour `/etc/hosts` |
| 10 | Jeton Woodpecker | `.local/secrets/woodpecker-token.txt` présent | geste guidé (§4.4), puis `--finalize` demande le jeton | — |
| 11 | Plateforme, phase 2 | — | `bin/mca-init-day0-kiac_mca.sh --finalize` | — |
| 12 | Verdict | — | `bin/mca-init-day0-kiac_mca.sh --verify` ; puis « Lancer le Quick Start de recette ? (o/N) » → `bin/console_mca.sh recette quick-start --fil` | — |
| 13 | Pause | `bin/platform_mca.sh status` dit « en pause » | `bin/platform_mca.sh pause` | — |

**Compte rendu final** : versions installées (`brew list --versions` des outils, `container --version`, `kiac version`, version d'oMLX), écarts avec les versions de référence, durée de chaque étape, verdict ; affiché et écrit dans `.local/state/setup-report.txt` (remplacé à chaque lancement ; jamais lu pour reprendre).

**Ce que la commande ne fait jamais** : effacer un fichier ; recréer ou supprimer un cluster ; modifier les réglages d'un oMLX qu'elle n'a pas installé ; lire, afficher ou recopier un secret (la clé d'oMLX est générée et écrite sans être affichée) ; installer quoi que ce soit avant la confirmation.

### 4.3 L'essai à blanc (`--check`)

Il joue la colonne « Déjà fait si » de chaque étape, sans aucune action : rien n'est installé, téléchargé, démarré ni écrit (pas même le compte rendu). Verdict **go** si les points bloquants de l'étape 0 sont bons ; tout le reste est listé « à faire », avec la commande exacte. Si la plateforme est déjà installée, il le dit et renvoie à `bin/mca-init-day0-kiac_mca.sh --verify`.

### 4.4 Le jeton Woodpecker (geste guidé raccourci, décision 45.1)

Si le jeton manque, la commande affiche les trois gestes, ouvre elle-même les pages (`open`), puis lance `--finalize`, qui lit le jeton :
1. `http://forgejo.local` : se connecter avec `ci-admin` (mot de passe : `.local/secrets/mca.secrets.env`, sinon la valeur de laboratoire de `config/mca.secrets.env.example`) ;
2. `http://woodpecker.local` : **Login**, puis **Autoriser** dans Forgejo ;
3. `http://woodpecker.local/user/cli-and-api` : copier le jeton personnel, puis Entrée dans le Terminal.

---

## 5. oMLX par la commande (décisions 26.2, 40.2 et 46.2)

| Cas | Ce que fait la commande |
|---|---|
| oMLX déjà installé (par vous ou par MCA, n'importe où) | s'adapte (décisions 56 et 57) : ce qui est compatible est gardé, ce qui manque est complété (modèle téléchargé et rangé dans son dossier de modèles, puis relu par oMLX sans redémarrage ; clé connue de MCA ; adresse des machines virtuelles ajoutée à l'écoute si elle manque) ; version plus ancienne que 0.7.2 remplacée ; détail : `plan.md` §8 ter.2 |
| oMLX absent | les étapes a à e ci-dessous |

a. **Application** : `hdiutil attach -nobrowse -readonly` du `.dmg` de `.local/downloads/`, copie de `oMLX.app` dans `/Applications` (pas de mot de passe pour un administrateur, `research.md` §4.2), `hdiutil detach`.
b. **Réglages, avant le premier lancement** (l'assistant de premier lancement ne s'ouvre alors pas) : clé générée pour ce Mac (`openssl rand -hex 32`), écrite dans `~/.omlx/api_key` (`0600`, le fichier que lit MCA, `config/mca.env`) et dans `~/.omlx/settings.json` (`0600`) avec l'adresse d'écoute `127.0.0.1,<adresse de OMLX_BASE_URL>` et le port de `OMLX_BASE_URL`. Un fichier déjà présent n'est jamais remplacé.
c. **Modèle** : copie par clone APFS (`cp -c`, sans place disque en plus) de `.local/downloads/models/mlx-community/Qwen3.5-9B-MLX-4bit/` vers `~/.omlx/models/mlx-community/Qwen3.5-9B-MLX-4bit/` (même chemin que sur le MacBook Pro ; oMLX l'expose sous le nom `Qwen3.5-9B-MLX-4bit`).
d. **Démarrage** : `/Applications/oMLX.app/Contents/MacOS/omlx-cli start`, attente de la réponse sur `127.0.0.1`.
e. **Contrôle** : `python3 code/mca/workers/llm_preflight.py` (celui du manuel).

**Si une étape échoue** : la commande s'arrête sur un geste guidé (ouvrir le `.dmg` de `.local/downloads/`, glisser oMLX dans Applications, le lancer, régler la clé avec `pbcopy < ~/.omlx/api_key`, l'adresse et le port), puis reprend quand on la relance.

**L'adresse `192.168.64.1`** n'existe sur le Mac que lorsque le réseau des machines virtuelles est actif (vérifié pendant que le cluster tourne, `research.md` §4.4). oMLX démarré avant le cluster ignore cette adresse et n'écoute que sur `127.0.0.1` (`omlx/cli.py`, `serve_command`). Donc :
- le Day-0, **avant son préflight d'IA** (job `mca-llm-preflight`), et `bin/platform_mca.sh start`, **après la reprise du cluster**, relancent oMLX (`omlx-cli restart`) s'il répond sur `127.0.0.1` mais pas sur l'adresse de `OMLX_BASE_URL` ; une seule fonction, dans le Day-0, dont `bin/platform_mca.sh` dispose déjà (il charge le kit de recette, `RECETTE_SOURCE_ONLY=1 source …/acceptance_mca.sh`, qui charge lui-même le Day-0) ;
- un oMLX qui écoute sur `0.0.0.0` (le MacBook Pro) répond toujours : rien n'est relancé.

---

## 6. La désinstallation : `bin/teardown_mca.sh`

| Changement | Détail |
|---|---|
| Essai à blanc | `bin/teardown_mca.sh --check` : liste ce qui serait enlevé, sans rien faire ni demander |
| Ce qui reste, affiché à la fin | commandes exactes, **non exécutées** : outils de Homebrew (`brew uninstall …`, la liste de `config/Brewfile` présente sur le Mac), `container` (`brew uninstall container`, ou `/usr/local/bin/uninstall-container.sh -d` s'il vient du paquet d'Apple), oMLX (`/Applications/oMLX.app`, `~/.omlx`, `~/Library/Application Support/oMLX`), `~/.kiac`, la ligne `brew shellenv` de `~/.zprofile`, Homebrew lui-même (désinstalleur officiel) ; et, gardés exprès pour réinstaller : `.local/downloads/`, `.local/offline-images/`, `.local/venv-console/` |
| Retiré | `--purge-all` (refusé avec un message qui renvoie à la liste ci-dessus) ; le niveau `all` de `bin/reset_mca.sh` (même refus) |
| Inchangé | la confirmation par le nom du cluster (`CONFIRM_DESTROY` sans terminal), `--purge-images`, l'appel à `--destroy` du Day-0 |

« Désinstaller la plateforme », dans la console, lance `bin/teardown_mca.sh --purge-images`. Après la désinstallation, `bin/setup_mca.sh --check` dit que la plateforme manque (les outils, `container` et oMLX restant présents), et `status` dit « aucun cluster ».

---

## 7. `status` sans cluster (`bin/platform_mca.sh`)

| Situation | État rendu |
|---|---|
| `kiac` absent | `aucun-cluster` |
| `kiac get clusters` répond, sans le cluster | `aucun-cluster`, même si le contexte `kubectl` ou un ancien fichier d'état existe |
| `kiac get clusters` échoue (moteur `container` arrêté, par exemple après un redémarrage du Mac) | comme aujourd'hui : `arretee`, `coupure` ou `inconnu` selon le fichier d'état du Mac ; **jamais** `aucun-cluster`, sinon la console proposerait d'installer une plateforme qui n'est qu'arrêtée |
| le cluster est listé | comme aujourd'hui |

---

## 8. La console

| Endroit | Changement |
|---|---|
| Accueil, état `aucun-cluster` | « Installer la plateforme » → `bin/setup_mca.sh`, qui reprend le terminal (mot de passe du Mac, confirmation, jeton) ; remplace le texte « aucun cluster : installer d'abord (bin/mca-init-day0-kiac_mca.sh) » |
| Accueil, plateforme installée (hors test en cours) | « Désinstaller la plateforme » → `bin/teardown_mca.sh --purge-images`, qui reprend le terminal et fait taper le nom du cluster |
| Accueil | « Remettre les tests à zéro » directement ; le menu « Remettre à zéro… » disparaît |
| Toutes les commandes | nouvelles entrées `setup` et `setup --check`, `teardown --check` ; `remise-a-zero-plateforme` affichée « Reconstruire le cluster (images gardées) » ; `remise-a-zero-tout` retirée |

La console n'ajoute jamais de `CONFIRM_*` (règle actuelle) : c'est le script qui pose sa question dans le terminal.

---

## 9. Documents et règles à mettre à jour

| Fichier | Pourquoi |
|---|---|
| `docs/manuals/administrator/installation.md` | l'installation devient une commande ; la procédure à la main reste en annexe ; prérequis Python corrigés |
| `docs/manuals/commands/all-commands.md` (**lu par le code**) | `setup_mca.sh`, `teardown --check`, retrait de `--purge-all` et de `reset all`, nouveaux libellés |
| `docs/testing/acceptance/user-acceptance-plan.md` (**lu par le code**) | il cite `bin/reset_mca.sh all` |
| `docs/manuals/administrator/teardown.md`, `quick-start.md`, `operating-principles.md`, `docs/manuals/commands/cheatsheet.md`, `README.md` | ils citent `--purge-all`, `reset all` ou « Tout effacer » |
| `docs/manuals/administrator/business-rules.md` | règles fonctionnelles : la désinstallation n'enlève jamais ce qui sert à réinstaller ; oMLX installé par MCA écoute en local avec une clé |
| `PROJECT_RULES.md` §3 et `README.md` | nouveau sous-dossier `.local/downloads/` |
| `AGENTS.md` §2 et §4 | `bin/reset_mca.sh platform\|all` reste parmi les interdits jusqu'à MCA-337 (remarque de l'utilisateur du 01/11/2026) ; `bin/setup_mca.sh` dans la carte (la taille le permet depuis MCA-336, options 11.1 et 11.4) |
| `code/mca/console/api-textual.md` (**lu par le code**) | seulement si de nouveaux noms Textual servent ; fichier **généré** : passer par son générateur |
| MCA-149, `issue.md` et `comments.md` | sa case « `reset_mca.sh all` joué en réel par l'utilisateur » gardée ouverte (décision 9.2 ; la commande sera rétablie par MCA-337), avec une entrée dans son fil |

---

## 10. Ce qui peut mal se passer

| Situation | Ce que fait la commande |
|---|---|
| `container` 1.6.1 (Homebrew aujourd'hui) avec `kiac` 0.9.0, jamais essayés ensemble (`kiac` recommande 1.4.1 ; le MacBook Pro tourne avec 1.5.0 ; aucun changement incompatible annoncé en 1.6) | si le cluster ne se crée pas sur le Mac Studio : remède écrit dans `installation.md` : installer le paquet signé d'Apple 1.5.0 (adresse et empreinte : `research.md` §3.3) à la place, puis relancer |
| Mot de passe du Mac demandé plusieurs fois (Homebrew, `/etc/hosts`) | chaque demande est annoncée avant |
| Coupure d'Internet pendant un téléchargement | reprise du fichier ; empreinte fausse → rejeté et retéléchargé |
| Moins de 100 Go libres, puce Intel, utilisateur non administrateur | no-go à l'étape 0, avant toute installation |
| macOS autre que 26 | avertissement « non vérifié », l'installation continue |
| Port 8000 déjà pris | no-go : commande pour voir qui le prend (`lsof -i :8000`) |
| Adresse vue des machines virtuelles différente de `OMLX_BASE_URL` | no-go avec l'explication (étape 7) |
| oMLX démarré avant le réseau des machines virtuelles | relancé par le Day-0 et par `start` (§5) |
| Premier lancement d'oMLX inattendu | bascule sur l'installation à la main guidée |
| Terminal bloqué par la confidentialité « Réseau local » de macOS | message déjà connu du Day-0 |
| Installation interrompue | relancer : seules les étapes manquantes sont refaites |
| Une ancienne installation sur le Mac | `status` et `--check` la signalent ; la désinstaller d'abord |
| Deux copies du projet sur le même Mac | une seule plateforme par Mac : le manuel le dit ; la seconde installation reprendrait le cluster de la première |
| Désinstaller pendant un test de recette | la console grise « Désinstaller » pendant un test |

---

## 11. Hors de cette issue

| Sujet | Où |
|---|---|
| Installation sans Internet (image de nœud de `kiac`, graphiques Helm, noyau gardé) | MCA-72 |
| Versions fixées, identiques sur les deux Mac | MCA-310 (gouvernance), MCA-72 |
| Sauvegarde de Forgejo et reprise dans une nouvelle installation | MCA-314 |
| Jeton Woodpecker sans navigateur | MCA-316 |
| Enlever `container`, oMLX, Homebrew | commandes affichées par la désinstallation, à lancer à la main |
| macOS 27 | plus tard, sur un vrai Mac (une machine virtuelle macOS ne peut pas faire tourner `container`) |

---

## 12. Points d'attention pour le plan

- **Tests sans rien toucher du vrai Mac** : `HOME` dirigé vers un dossier jetable (la commande écrit `~/.zprofile` et `~/.omlx`), dossier des applications réglable par une variable (par défaut `/Applications`), faux `brew`, `sudo`, `curl`, `hdiutil`, `container`, `kiac`, `kubectl`, `omlx-cli`, `open`, `pbpaste`, `openssl` en tête du chemin de commandes, scripts copiés dans un dossier jetable (méthode de `code/tests/test_plateforme.sh`, piège d'MCA-179) ; chaque nouveau test doit échouer sans le code. Le faux `kiac` de `code/tests/test_plateforme.sh` doit apprendre `get clusters`. Le compte rendu (`.local/state/setup-report.txt`) se dirige vers un dossier jetable par une variable, comme `MCA_ETAT_FICHIER` : aucun test n'écrit dans `.local/state/`.
- **Contrôles** : nouveaux scripts et tests shell dans `SCRIPTS=(…)` de `bin/check_all.sh` ; `bin/check_all.sh` complet avant chaque commit de code, et pour les trois documents lus par le code.
- **`AGENTS.md`** doit rester sous 15 000 octets **après** la future fusion avec `main` (14 868 octets sur `main`, avec MCA-315).
- **Branche** : travail sur `mca-313-setup` ; `main` porte MCA-314, MCA-315 et MCA-316, non fusionnés ici ; la prochaine issue créée prendra le numéro 317 ; aucune fusion sans l'accord écrit de l'utilisateur.
- **Preuve réelle** sur le Mac Studio : lancée par l'utilisateur, ou par l'agent sur sa demande explicite ; jamais sur le MacBook Pro (sa plateforme et son oMLX sont en service).

---

## 13. Question 47 (tranchée : 47.1)

### Question 47 : sous quel macOS sera le Mac Studio pour la preuve ?

**Situation** : la décision 39 bis retient macOS 26 pour l'instant. Or macOS 27 est publié depuis le 14/09/2026 (`research.md` §4.6) : la réinstallation du Mac Studio, en cours, peut donc l'avoir mis sous macOS 27. Une machine virtuelle macOS ne peut pas faire tourner `container` : le seul essai possible de macOS 27 est un vrai Mac. **Pourquoi c'est à l'utilisateur** : lui seul sait ce que sa réinstallation a installé, et choisit ce que doit prouver le Mac Studio.

- **47.1 macOS 26** : la preuve se fait dans les conditions de la décision 39 bis. Si la réinstallation a donné macOS 27, il faut réinstaller macOS 26 (installeur complet de macOS 26, par exemple obtenu par `softwareupdate --fetch-full-installer`, sur une clé de démarrage).
- **47.2 macOS 27** : la preuve sert aussi de premier essai de macOS 27. Si `container` ou `kiac` y échoue, la preuve d'MCA-313 attend une version qui le prenne en charge, ou se refait sous macOS 26.
- *Sans réponse* : la commande vérifie le macOS à l'étape 0 et avertit s'il n'est pas 26 ; la preuve se fait sur ce qui est installé. *Recommandation* : 47.1 si le Mac Studio est déjà sous macOS 26 ; 47.2 s'il est déjà sous macOS 27, pour ne pas réinstaller une fois de plus.

**Pour la preuve, quel que soit le choix** : le Mac Studio doit être dans l'état « juste après `git clone` » quand `bin/setup_mca.sh` sera prête. Ce qui y aura été installé à la main entre-temps (Homebrew, outils, oMLX) sera utilisé tel quel par la commande, et ces étapes ne seront alors pas prouvées ; les commandes de nettoyage qu'affiche la désinstallation (§6) permettent d'y revenir.

## 14. Questions 61 à 64 : ce que la désinstallation enlève, garde, et propose d'enlever (toutes tranchées : 61.2, 62.1, 63.2 et 64.2)

### Situation actuelle (vérifiée dans le code le 31/10/2026)

Déjà décidé : la désinstallation n'exécute rien sur les outils ni sur oMLX, elle affiche seulement les commandes pour les enlever (décisions 30.1 et 41.1 : *« `container`, oMLX et Homebrew restent sur le Mac »*) ; elle n'enlève jamais ce qui sert à réinstaller (décision 32) ; un composant déjà absent n'est pas une erreur (décision 57). `container`, `kiac` et Homebrew ne sont donc **jamais désinstallés** aujourd'hui.

**A. Enlevé par la désinstallation, après la confirmation (nom du cluster tapé)** — `bin/mca-init-day0-kiac_mca.sh:2848-2913`, `bin/teardown_mca.sh` :

| # | Élément | Contient | Propre à MCA ? |
|---|---|---|---|
| A1 | Le cluster `mca-cluster` (ses machines virtuelles) | toutes les données de la plateforme : dépôts Forgejo, PR, pipelines, analyses, productions | oui ; les autres clusters `kiac` ne sont jamais touchés (nom exact) |
| A2 | Les entrées de MCA dans `~/.kube/config` (`mca-cluster-context`, `kiac-mca-cluster`) | l'accès au cluster | oui ; les autres contextes restent |
| A3 | Les jetons `.local/secrets/woodpecker-token.txt` et `sonar-token.txt` | jetons du cluster supprimé | oui |
| A4 | L'état `.local/state/mca-etat.json` et `.local/test-tmp/` | état de la plateforme, fichiers de tests | oui |
| A5 | Les lignes de MCA de `/etc/hosts` (`forgejo.local`…) | noms de la plateforme ; mot de passe du Mac | oui ; les autres lignes restent |
| A6 | Avec `--purge-images` (ce que lance la console) : les images de MCA du moteur `container` (liste `.local/offline-images/images.txt`) | ~60 Go ; réimportées depuis le cache à la réinstallation, en quelques minutes | oui ; les autres images restent |

**B. Gardé, mais cité dans « Ce qui reste » avec une commande à lancer soi-même** (`bin/teardown_mca.sh`, `ce_qui_reste`) :

| # | Élément | Commande affichée aujourd'hui | Risque si on la recopie |
|---|---|---|---|
| B1 | Homebrew | désinstalleur officiel de Homebrew | enlève **tous** les logiciels installés par Homebrew, pas seulement ceux de MCA |
| B2 | Outils de `config/Brewfile` présents : `kubectl`, `helm`, `crane`, `shellcheck`, `python`, `kiac` | `brew uninstall <outil>` | casse tout ce qui s'en sert ailleurs (Python surtout) |
| B3 | `container` | `brew uninstall container`, ou le désinstalleur d'Apple avec `-d` | le désinstalleur d'Apple avec `-d` efface **toutes** les images et machines virtuelles, de tous les projets |
| B4 | oMLX (`/Applications/oMLX.app`) | `omlx-cli stop; rm -rf oMLX.app` | coupe l'IA locale ; texte : « le vôtre ou celui de MCA : gardez-le si vous vous en servez » |
| B5 | Données d'oMLX (`~/.omlx`, `~/Library/Application Support/oMLX`) | `rm -rf` | efface vos réglages, votre clé et vos modèles d'oMLX |
| B6 | Le modèle de la plateforme dans le dossier de modèles d'oMLX (≈ 6 Go) | `rm -rf` du dossier du modèle | aucun si vous ne vous en servez pas ailleurs |
| B7 | La copie des réglages d'oMLX faite par MCA (`settings.json.avant-mca`) | `mv` pour remettre vos réglages d'avant | remet l'écoute d'avant MCA |
| B8 | Une copie d'oMLX interrompue (`/Applications/.oMLX-installation.*`) | `rm -rf` | aucun (déchet de MCA) |
| B9 | Les données de `kiac` (`~/.kiac`) | `rm -rf ~/.kiac` | efface les données des **autres** clusters `kiac` |
| B10 | La ligne Homebrew de `~/.zprofile` | `sed` qui l'enlève | Homebrew n'est plus trouvé par le shell |
| B11 | `.local/downloads/`, `.local/offline-images/`, `.local/venv-console/` (« gardé exprès pour réinstaller ») | `rm -rf` | réinstaller retélécharge des dizaines de Go |

**C. Gardé, et cité nulle part** :

| # | Élément | Taille, contenu |
|---|---|---|
| C1 | Le « builder » de `container` (machine virtuelle de construction d'images, et son cache) | ~23 Go ; **partagé** avec tout autre usage de `container build` ; s'enlève par `bin/offline_images_download_script_kiac_mca.sh --delete-builder` |
| C2 | `.local/secrets/mca.secrets.env` | vos mots de passe de la plateforme, écrits par vous (jamais lu ici) |
| C3 | `.local/backups/` | vos sauvegardes de Forgejo |
| C4 | `.local/state/setup-report.txt` et la marque du préflight d'oMLX | compte rendu de l'installation ; la marque évite de rejouer le préflight |
| C5 | Le fichier de clé de MCA `~/.omlx/api_key` et les anciens `api_key.avant-mca.<date>` | clé d'oMLX (jamais lue ici) |
| C6 | L'image de nœud `rancher/k3s` dans le moteur `container` | ~85 Mo, tirée par `kiac` |
| C7 | Le moteur `container`, laissé démarré | — |

### Question 61 : que doit afficher « Ce qui reste » pour les logiciels généraux (B1 à B5, B9, B10) ?

Pourquoi c'est à l'utilisateur : ce sont peut-être **ses** logiciels, d'avant MCA (c'est le cas sur le Mac Studio) ; une commande recopiée sans y penser peut casser d'autres travaux (exploitation, réversibilité).

- **61.1 — Les nommer sans commande.** « Ce qui reste » se coupe en deux : *ce qu'MCA a laissé* (B6, B7, B8, B11) avec la commande pour chacun ; *les logiciels généraux* (Homebrew, outils, `container`, `kiac`, oMLX et leurs données) seulement nommés, avec la phrase « gardés : ils servent peut-être à autre chose ; enlevez-les vous-même si vous le voulez ». *Administrateur* : aucune commande dangereuse à portée de copier-coller ; pour enlever un outil, il le fait lui-même. *Développeurs et applications de la chaîne* : rien ne change (la plateforme est désinstallée de la même façon). *Coût* : petit (texte et tests de `teardown`). *Réversible* : oui.
- **61.2 — Garder les commandes, avec un avertissement par ligne** (« peut-être le vôtre », « efface aussi les autres projets » pour `-d` et `~/.kiac`). *Administrateur* : tout est prêt à copier, mais le risque reste. *Coût* : très petit. *Réversible* : oui.
- **61.3 — Ne plus rien afficher sur les logiciels généraux.** *Administrateur* : il ne sait plus ce qu'MCA a pu poser sur le Mac. *Coût* : très petit. *Réversible* : oui.

Sans décision : l'état actuel, proche de 61.2 sans avertissement pour B1, B2, B3 et B9.
Recommandation : **61.1**, parce que la désinstallation de MCA ne doit jamais devenir, par une copie de commande, la désinstallation d'outils dont d'autres travaux dépendent.

### Question 62 : que fait la désinstallation du « builder » de `container` (C1, ~23 Go) ?

Pourquoi c'est à l'utilisateur : place disque contre usage partagé avec d'autres projets.

- **62.1 — Gardé, et cité dans « Ce qui reste »** avec la commande de MCA qui l'enlève et la mention « partagé avec tout autre usage de `container build` ». *Administrateur* : il décide lui-même de libérer les ~23 Go. *Coût* : très petit. *Réversible* : oui.
- **62.2 — Enlevé par `--purge-images`.** *Administrateur* : ~23 Go rendus sans geste de plus ; un autre projet qui construit des images avec `container` perd son cache et reconstruit plus lentement. *Coût* : petit. *Réversible* : le builder est recréé à la prochaine construction.
- **62.3 — Rien ne change** (gardé, cité nulle part).

Sans décision : 62.3, les ~23 Go restent sans que l'administrateur le sache.
Recommandation : **62.1**, même raison que 61.1 : MCA n'enlève pas ce qui est partagé, il le signale.

### Question 63 : que fait la désinstallation du fichier de vos mots de passe de la plateforme (C2) ?

Situation : `.local/secrets/mca.secrets.env` n'est **jamais écrit par MCA** : c'est vous qui l'avez créé (copie de `config/mca.secrets.env.example`, valeurs changées ; `bin/mca-init-day0-kiac_mca.sh:2814`). Le Day-0 le lit à chaque installation (`:71-73`) : les comptes de la plateforme (Forgejo, etc.) prennent ces mots de passe. Après une désinstallation, il ne sert **que si vous réinstallez** ; sans lui, une réinstallation prend les mots de passe d'exemple du dépôt, connus de quiconque lit le dépôt.

- **63.1 — Gardé, et cité dans « Ce qui reste » avec la commande pour l'effacer** (« vos mots de passe de la plateforme : utiles seulement pour réinstaller »). *Administrateur* : une réinstallation garde ses mots de passe ; s'il ne réinstalle pas, il l'efface lui-même. *Coût* : très petit. *Réversible* : oui.
- **63.2 — Effacé par la désinstallation.** *Administrateur* : plus aucun mot de passe sur le Mac ; mais une réinstallation prend les mots de passe d'exemple, sauf s'il recrée le fichier avant. *Sécurité* : risque d'une plateforme réinstallée avec des mots de passe publics. *Réversible* : non (le fichier est perdu).
- **63.3 — Rien ne change** (gardé, cité nulle part).

Sans décision : 63.3. Recommandation : **63.1** (même logique que 61.2 : c'est votre fichier, la désinstallation le signale sans l'effacer).

### Question 64 : que fait la désinstallation du fichier de clé d'oMLX de MCA (C5) ?

Situation : `~/.omlx/api_key` est **écrit par MCA** : une clé tirée au hasard si MCA a installé oMLX, sinon une copie de la clé principale de vos réglages d'oMLX (`bin/setup_mca.sh` : clé tirée au hasard par `omlx_reglages`, l. 601-615, écrite l. 607 ; copie par `omlx_assurer_cle`, l. 667-677, écrite l. 674 ; lignes relevées le 01/11/2026, commit `12a1da6`) ; l'ancien fichier, s'il y en avait un, est gardé sous `api_key.avant-mca.<date>`. La plateforme s'en sert pour parler à oMLX. La clé elle-même reste dans les réglages d'oMLX : si le fichier manque, une réinstallation le réécrit depuis ces réglages. Il ne sert donc plus à rien une fois la plateforme désinstallée, **sauf** si un autre de vos outils lit ce fichier (je ne peux pas le savoir).

- **64.1 — Gardé, et cité dans « Ce qui reste » avec la commande pour l'effacer**, ainsi que les copies `api_key.avant-mca.<date>` (« la clé d'oMLX reste dans les réglages d'oMLX »). *Administrateur* : rien ne casse ; il efface s'il veut. *Coût* : très petit. *Réversible* : oui.
- **64.2 — `~/.omlx/api_key` effacé par la désinstallation ; les copies `api_key.avant-mca.<date>` gardées et citées** (elles peuvent être votre ancien fichier). *Administrateur* : plus de copie de la clé laissée par MCA ; une réinstallation la réécrit. Risque : un autre outil qui lirait ce fichier ne le trouve plus. *Réversible* : oui tant que la clé est dans les réglages d'oMLX.
- **64.3 — Rien ne change.**

Sans décision : 64.3. Recommandation : **64.1**, pour la même raison que 63.1 ; 64.2 si vous êtes sûr qu'aucun autre outil ne lit ce fichier.

*Détails techniques pour l'agent* : `ce_qui_reste` de `bin/teardown_mca.sh` ; tests dans `code/tests/test_confirmations_destruction.sh` (cas « Ce qui reste ») ; documents `teardown.md`, `all-commands.md` §5.1 (lu par le code), `business-rules.md` (règle de la désinstallation). Tâches bloquées : la preuve L7 (étape de désinstallation) ; tâches qui avancent : aucune autre de cette issue.

---

## 15. Questions 1, 2, 4 et 5 du 01/11/2026 : l'installation seule et la clé d'oMLX (tranchées : 1.1, 2.1, 4.a et 5.2)

**Décisions de l'utilisateur (01/11/2026, citées dans le fil)** : question 1 → **1.1** (lue ainsi : « 1. 1 », option 1.1), avec la base commune ; question 2 → **2.1** ; question 4 → **4.a** (installation automatique d'oMLX telle quelle, annoncée dans « Installer ? » ; pas de traitement de la fenêtre ni de preuve sur compte neuf pour l'instant) ; question 5 → **5.2** (clé affichée remplacée plus tard, dans MCA-343). Elles ne sont pas un « implémente » : le code attend le mot explicite de l'utilisateur, puis un plan présenté.

Ce qui suit est le texte des questions tel qu'il a été posé.

Recopié d'MCA-343 (`design.md`) à la demande de l'utilisateur (01/11/2026), puis **réécrit le 01/11/2026 d'après la revue indépendante** (`checkpoint.md`, Claude Opus 5.5) et vérifié dans le code (`research.md` §6, version qui fait foi). La question 3 (où écrire la revue) est close : 3.1, `checkpoint.md` dans cette issue. Les questions 1 et 2 gardent leur numéro ; « oMLX absent », qui n'était qu'un paragraphe « hors question », devient la question 4 ; la clé affichée par l'agent devient la question 5. Position de l'utilisateur (01/11/2026) : la suite se fait dans MCA-313 ; la dette technique et de sécurité (MCA-343 : sauvegarde de la clé ailleurs que dans `/tmp`, moindre droit des agents, remplacement de la clé, Trousseau) est à faire plus tard. **Quand une option d'ici touche à ces sujets, elle le dit.** Lien avec la décision 64.2 (§14) : la désinstallation efface `~/.omlx/api_key` et une réinstallation la réécrit ; c'est cette réécriture qui produit le saut de ligne fautif. Rien n'est implémenté ; une recommandation n'est jamais une décision.

**Objectif de ces questions** : qu'une installation neuve de la plateforme se passe sans encombre. Les causes connues d'un échec sont (a) le saut de ligne à la fin de la clé, qui casse le contrôle d'oMLX par les pods ; (b) un oMLX qui n'a pas de clé ; (c) un oMLX absent, que l'installation automatique n'a jamais installé en réel.

### Question 1 — Comment l'installation obtient-elle la clé d'oMLX quand oMLX est déjà installé et qu'MCA n'a pas encore sa copie de la clé ?

#### 1. Situation actuelle
- Sur un Mac où oMLX est déjà installé et a une clé dans ses réglages, `bin/setup_mca.sh` va chercher seul cette clé et la recopie dans `~/.omlx/api_key` (`omlx_assurer_cle`, l. 667-677), avec un saut de ligne à la fin (l. 674). Preuve en réel : la réinstallation du 01/11/2026 (« la clé d'oMLX (de ses réglages) est écrite dans … », fichier de 33 octets au lieu de 32). Quand c'est MCA qui installe oMLX, la clé est tirée au hasard avec le même défaut (l. 607).
- Le Day-0 recopie ce fichier tel quel dans le Secret des pods (`bin/mca-init-day0-kiac_mca.sh:1439-1441`). L'en-tête d'authentification devient invalide ; le contrôle d'oMLX fait par un pod, à l'étape 9, répond « 0 », message identique à « oMLX injoignable » (`llm_preflight.py:131-135`) : la cause est invisible. L'installation finit ROUGE à l'étape 9, après la réussite des étapes 1 à 8. Ce n'est donc pas réservé à la réinstallation : toute installation neuve échoue ainsi, sauf si un fichier de clé propre **et accepté par oMLX** existe déjà (c'était le cas à la première installation de la preuve : 32 octets, d'origine non documentée).
- Aucun test n'a vu le défaut : ils comparent la clé avec `$(cat …)`, qui retire le saut de ligne, et leur faux oMLX répond 401 sans clé alors que le vrai répond 200 (`research.md` §6.4).
- Si oMLX n'a **aucune clé** dans ses réglages, le cas est mal décrit jusqu'ici : oMLX 0.7.2 accepte alors toute requête venue du Mac, et ramène son écoute à `127.0.0.1` au démarrage (`research.md` §6.2, fait 1). L'essai à blanc affiche « ✔ clé de MCA acceptée » à tort, le verdict reste GO, aucun fichier de clé n'est écrit, et l'échec arrive tard (au Day-0, `bin/mca-init-day0-kiac_mca.sh:506`, d'après la lecture du code ; la revue lit un arrêt à l'étape 6 : l'écart se départage par un essai).
- `SKIP_LLM_PREFLIGHT=1` (documenté) fait finir le Day-0 VERT avec une clé cassée ; sans cette variable, le Day-0 n'est pas arrêté par l'échec du préflight : il continue, demande le jeton Woodpecker, et ne sort en erreur qu'à la fin (`research.md` §6.6).

#### 2. Question, et pourquoi c'est à l'utilisateur de décider
Qui manipule la clé (l'installation seule, vous par un copier-coller, ou une clé propre à MCA) et que fait-on quand oMLX n'a pas de clé ? C'est à vous de décider parce que le choix touche à la sécurité (qui voit passer la clé, dans un terminal ou un presse-papier), à votre oMLX (certaines options y ajoutent ou y font créer une clé) et à l'exploitation (combien de gestes pour l'administrateur, et à quel moment).

**Base commune à toutes les options** (ce n'est pas une option : ce qui répare l'installation neuve dans tous les cas, de la correction minimale à la plus complète)
- Le Day-0 retire le saut de ligne **à la création du Secret** des pods, sans mettre la clé en argument de `kubectl` (où `ps` la montrerait) : la clé est lue par substitution de processus (essai du 01/11/2026 avec une fausse clé sous le bash 3.2 de macOS : 7 octets au lieu de 8). Cela répare aussi un fichier de clé fait à la main avec un saut de ligne final.
- Le préflight des pods **nomme l'erreur** : « en-tête d'authentification invalide » est distingué de « oMLX injoignable » (le type de l'erreur, jamais son texte ni la clé).
- Le contrôle local de l'étape 6 de l'installation voit **les mêmes octets que les pods** (aujourd'hui il nettoie la clé et prend celle de l'environnement s'il y en a une : il passe alors que le pod échoue ; `research.md` §6.8) ; il aurait vu le défaut dès l'étape 6, avant le cache d'images et le Day-0.
- Les tests comparent octet par octet (`cmp`, `wc -c`), ont été vus échouer avant le correctif, et le faux oMLX des tests se comporte comme le vrai 0.7.2 sans clé.
- Je recommande d'y ajouter, pour toutes les options sauf la 1.0 : `bin/setup_mca.sh` **écrit** la clé sans saut de ligne (l. 607 et 674). Coût de deux lignes ; sans cela le fichier reste à 33 octets et chacun de ses lecteurs doit se souvenir de le nettoyer.

#### 3. Options

**1.0 — La base commune seulement (correctif minimal, dans le Day-0)**
- *Ce qui se passe* : le Day-0 nettoie la clé à la création du Secret, le préflight nomme l'erreur, le contrôle local est aligné. L'installateur continue d'écrire `~/.omlx/api_key` avec son saut de ligne (33 octets), ce qui devient sans effet. Rien ne change pour un oMLX sans clé : le cas reste GO à l'essai à blanc et échoue tard.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : une installation neuve ou une réinstallation passe l'étape 9 sans geste ; un fichier fait à la main passe aussi. Si oMLX n'a pas de clé : le même échec tardif qu'aujourd'hui, avec un message plus clair.
- *Pour les applications qui passent dans la chaîne* : rien ne change ; les agents reçoivent la clé valide.
- *Coût et réversibilité* : très petit (une ligne du Day-0, un message du préflight, un contrôle local, leurs tests, le manuel). Réversible.
- *Ce qui touche MCA-343* : seulement la première de ses pistes (Secret sans saut de ligne), qui est aussi celle qui répare l'installation.

**1.1 — La base commune, plus la récupération automatique corrigée, et le cas « oMLX sans clé » arrêté dès le début**
- *Ce qui se passe* : dans le cas courant (oMLX a sa clé), rien n'est demandé : la clé est lue dans les réglages d'oMLX comme aujourd'hui, mais écrite proprement ; le contrôle passe. Dans le cas « oMLX sans clé », l'essai à blanc répond **NO-GO** avec la marche à suivre ; le cas est reconnu non pas par « la clé de MCA est acceptée » (vrai à tort) mais par l'absence de clé dans les réglages d'oMLX **et** par le fait qu'une clé tirée au hasard est acceptée (la vérification est coupée). **Vous devez alors créer une clé dans oMLX** : cela change votre oMLX (sa clé principale, à renseigner dans vos autres outils qui l'appellent) et c'est votre décision, jamais celle de MCA. Dans un terminal, juste avant « Installer ? », la commande vous dit de copier la clé puis d'appuyer sur Entrée ; elle la lit par une saisie **masquée** (comme le jeton Woodpecker) ou depuis le presse-papier, vérifie auprès d'oMLX qu'elle marche **et** qu'une clé au hasard est refusée, l'enregistre en 600 sans saut de ligne, ne l'affiche jamais, et **vide le presse-papier** après lecture (il peut passer sur vos autres appareils). Sans terminal : elle refuse de commencer, avant tout téléchargement. Variante non proposée, à demander si vous la voulez : qu'MCA écrive lui-même une première clé dans les réglages d'oMLX, comme il y ajoute déjà l'adresse d'écoute (copie des réglages gardée, un redémarrage d'oMLX).
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : aucun geste dans le cas courant ; dans le cas « oMLX sans clé », un geste (créer la clé dans oMLX, la coller) **au tout début, jamais après des heures d'installation** ; plus de message « 0 » trompeur ; l'essai à blanc ne dit plus « clé acceptée » à tort.
- *Pour les applications qui passent dans la chaîne* : rien ne change ; les agents reçoivent la même clé, mais valide ; le repérage des fuites de secret par le contrôleur retrouve toute sa portée (avec un saut de ligne, une clé collée au milieu d'une ligne d'un correctif d'agent n'était pas repérée ; `research.md` §6.5).
- *Coût et réversibilité* : petit à moyen (la base commune, plus une fonction d'invite et le cas « sans clé » dans `bin/setup_mca.sh`, le faux oMLX et les tests, le manuel d'installation). Réversible en rétablissant l'ancien comportement.
- *Ce qui touche MCA-343* : rien de plus que la base commune.

**1.2 — Toujours demander, jamais de récupération automatique** (votre première formulation)
- *Ce qui se passe* : à chaque première installation avec un oMLX déjà installé, avant « Installer ? », la commande demande de copier la clé depuis oMLX (même saisie masquée, même contrôle, même écriture propre, presse-papier vidé). MCA ne va plus chercher la clé dans les réglages d'oMLX **pour l'écrire**. Attention : « le script ne lit plus jamais le fichier de réglages » est faux tant que deux fonctions le lisent encore pour autre chose : `omlx_cle_admin` (l. 694 : oMLX n'accepte le rechargement de ses modèles qu'avec sa clé **principale**) et `omlx_sert_le_modele` (l. 199-205). Pour que la phrase soit vraie, il faut les réécrire : la clé collée doit être la clé principale (elle est alors de toute façon dans le fichier de MCA), ou le rechargement est remplacé par un redémarrage d'oMLX.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : un copier-coller à chaque première installation, même quand il n'était pas nécessaire ; en échange, la récupération automatique disparaît. Sans terminal : NO-GO tant que le fichier de clé n'existe pas.
- *Pour les applications qui passent dans la chaîne* : rien ne change.
- *Coût et réversibilité* : petit à moyen (même code que 1.1, plus la réécriture des deux fonctions et le retrait de la récupération, qui demande votre accord). Réversible.
- *Ce qui touche MCA-343* : rien de plus que la base commune.

**1.3 — La base commune, plus un geste préalable documenté** (peu de code : la base commune seulement)
- *Ce qui se passe* : le manuel et le tableau d'état disent : avant d'installer, copiez la clé depuis oMLX puis lancez `(umask 077; pbpaste | tr -d '\r\n' > ~/.omlx/api_key)` (le fichier est créé en 600 d'emblée, et sans saut de ligne ni retour chariot ; l'ancienne ligne `pbpaste | tr -d '\n' > … && chmod 600 …` créait le fichier avec les droits par défaut et gardait un éventuel `\r`). L'installateur accepte ce fichier et ne réécrit rien.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : un geste obligatoire, à connaître avant de commencer. S'il est oublié, l'installation écrit la clé elle-même (récupération automatique, qui reste) et, grâce à la base commune, passe quand même l'étape 9 ; un oMLX sans clé reste le même échec tardif qu'en 1.0.
- *Pour les applications qui passent dans la chaîne* : rien ne change.
- *Coût et réversibilité* : la base commune, plus de la documentation. Réversible.
- *Ce qui touche MCA-343* : rien de plus que la base commune.

**1.4 — La base commune, plus une clé secondaire propre à MCA (retirée à la désinstallation)**
- *Ce qui se passe* : oMLX connaît des clés secondaires, valables pour l'inférence seulement, pas pour l'administration. L'installation en crée une pour MCA (nommée `mca`) par l'interface d'administration d'oMLX, l'écrit proprement dans le fichier de MCA et dans le Secret, et la désinstallation la retire. Les agents n'ont plus la clé principale d'oMLX ; elle ne sort plus de ses réglages. Créer la clé secondaire exige la clé principale une seule fois (lue dans les réglages, jamais enregistrée par MCA). **Limite** : un oMLX sans clé principale reste à régler comme en 1.1 (la clé secondaire n'a de sens qu'avec une clé principale).
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : **une entrée est ajoutée aux réglages de votre oMLX** (annoncée dans « Installer ? », avec votre accord) ; si la désinstallation n'est pas jouée, elle reste ; la désinstallation doit joindre oMLX pour la retirer ; un oMLX trop ancien pour les clés secondaires n'est pas géré. En échange, une fuite d'un agent n'ouvre plus l'administration d'oMLX.
- *Pour les applications qui passent dans la chaîne* : les agents tournent avec une clé de moindre droit ; rien d'autre ne change.
- *Coût et réversibilité* : moyen à grand (appels à l'API d'administration d'oMLX, désinstallation, tests avec un faux oMLX plus fidèle, documents). Réversible, mais la clé principale déjà affichée n'est pas remplacée par ce biais (question 5).
- *Ce qui touche MCA-343* : **avance une partie de la dette** (moindre droit des agents ; la clé principale cesse de se promener) ; c'est la seule option qui le fait, et elle ne la solde pas (sauvegarde de la clé, remplacement, Trousseau restent là-bas).

*Détails techniques pour l'agent* : base commune = `bin/mca-init-day0-kiac_mca.sh:1440` (`--from-file=api-key=<(tr -d '\r\n' < "$OMLX_API_KEY_FILE")` pour les deux namespaces) ; `llm_preflight.py` (ligne du type d'exception, sans le texte) ; `omlx_preflight_local` (l. 725-733) sans la variable `OMLX_API_KEY` de l'environnement et sans le nettoyage de `omlx_cle_fichier` (l. 192) ; `bin/setup_mca.sh:607` (`openssl rand -hex 32 | tr -d '\n'`) et `:674` (`printf '%s'`). 1.1 : cas A2 ajouté à `omlx_bloquants` (l. 275), détecté par `omlx_champ .auth.api_key` vide et une requête avec une clé tirée au hasard qui rend 200 ; invite appelée par `confirmer_installation` avant la question ; `read -s` puis repli `pbpaste`, vidage par `pbcopy < /dev/null` ; faux oMLX de `test_setup.sh:76-90` corrigé (200 sans en-tête quand `auth.api_key` est vide, écoute ramenée à `127.0.0.1`). 1.4 : `POST` et `DELETE /admin/api/sub-keys` (`omlx/admin/routes.py:2078,2134`).

#### 4. Si l'utilisateur ne décide pas
Le comportement d'aujourd'hui reste : toute installation neuve où MCA doit produire le fichier de clé s'arrête en ROUGE à l'étape 9, avec le message « 0 » trompeur ; le cas « oMLX sans clé » échoue tard et sans demander de clé ; `SKIP_LLM_PREFLIGHT=1` finit VERT avec des agents cassés. La case de cette issue « une commande mène un Mac neuf jusqu'à une plateforme en Pause » n'est pas tenue. Pour la réinstallation de la preuve, la procédure provisoire de `plan.md` §9 ter.6 (copie propre dans `/tmp`, remède, redémarrage du contrôleur) continue de s'appliquer.

#### 5. Recommandation
**1.1, avec l'écriture sans saut de ligne (l. 607 et 674).** Pourquoi : l'objectif est qu'une installation neuve passe sans encombre. 1.0 répare le cas courant mais laisse échouer tard le cas « oMLX sans clé » et laisse trois lecteurs devoir nettoyer eux-mêmes un fichier à 33 octets ; 1.3 demande un geste à tout le monde pour un défaut que le code peut corriger ; 1.2 impose un copier-coller là où la récupération automatique suffit, et sa promesse (ne plus lire les réglages) ne se tient pas sans réécrire deux fonctions. 1.1 couvre les trois cas (clé dans les réglages, pas de clé, oMLX installé par MCA) et arrête le seul cas qui ne peut pas réussir avant les téléchargements. 1.4 est utile mais relève d'MCA-343 (elle touche aux réglages de votre oMLX, à la désinstallation et aux agents) et ne règle pas le cas sans clé : à décider dans MCA-343, pas à poser sur le chemin de l'installation. Désaccord avec la revue sur un seul point : elle recommanderait 1.4 en plus si vous acceptez qu'MCA ajoute une clé à votre oMLX ; je préfère le faire plus tard, sans bloquer l'installation.

#### 6. Tâches bloquées et tâches qui peuvent avancer
Bloquées : la planification puis l'écriture du code de l'installation seule (base commune comprise) et de son premier test d'installation neuve. Peuvent avancer : la désinstallation finale d'MCA-313 (la procédure provisoire suffit), la question 4 (oMLX absent) et la question 5 (clé affichée), qui ne dépendent pas de celle-ci.

### Question 2 — À quoi sert l'emplacement `/tmp` à l'installation seule ?

#### 1. Situation actuelle
Pour la réinstallation de la preuve, la clé est copiée à la main (par l'IA, avec votre accord du 01/11/2026) dans `/tmp/omlx_api_key.sauvegarde-mca313` (droits 600) avant la désinstallation ; si l'installation échoue à cause du saut de ligne, la copie est remise dans `~/.omlx/api_key`. L'installateur ne connaît pas ce fichier. `/tmp` est un dossier partagé par tous les comptes du Mac, vidé au redémarrage ; `~/.omlx` (0755) est lui aussi sauvegardé par Time Machine (`tmutil isexcluded` → `[Included]` pour les deux, constat de la revue), ce qui retire à `/tmp` l'avantage « hors sauvegarde » qu'on lui prêtait. Une fois la base commune de la question 1 livrée, la réinstallation n'a plus besoin de copie propre : le Day-0 nettoie.

#### 2. Question, et pourquoi c'est à l'utilisateur de décider
Vous avez écrit : « tu pourrais suivre le même emplacement dans /tmp, de cette manière ce serait cohérent avec le premier sujet ». Le code de MCA doit-il lui-même lire ou écrire cet emplacement, et lequel ? C'est à vous de décider : chaque copie de la clé en clair est de la dette de sécurité (MCA-343), un dossier partagé ajoute des risques propres (un fichier posé d'avance par un autre programme ou compte, un lien symbolique, la perte au redémarrage), et une installation lancée par l'IA, sans terminal, ne peut pas recevoir la clé par copier-coller.

#### 3. Options

**2.1 — Procédure seulement : l'installateur ignore `/tmp`**
- *Ce qui se passe* : la copie dans `/tmp` reste une précaution faite à la main (par vous ou l'IA) avant une désinstallation, comme aujourd'hui, avec les corrections du plan (vérifier la taille du fichier de clé, redémarrer le contrôleur, ne pas écraser un fichier déjà là).
- *Pour les développeurs* : rien. *Pour l'administrateur* : rien de plus ; aucune clé de plus en clair. *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : nul. *Ce qui touche MCA-343* : rien ; la sauvegarde propre reste à faire là-bas.

**2.2 — L'installateur lit `/tmp` en secours (il n'y écrit jamais)**
- *Ce qui se passe* : si `~/.omlx/api_key` est absent ou refusé par oMLX et qu'un fichier existe à l'emplacement de `/tmp`, l'installateur l'essaie auprès d'oMLX et l'enregistre dans `~/.omlx/api_key` (sans saut de ligne). Une installation lancée sans terminal peut ainsi recevoir la clé : on la dépose à cet endroit.
- **Risques, et garde-fous qu'il faudrait** : « seulement si oMLX l'accepte » ne protège pas, parce qu'un oMLX sans clé accepte tout (question 1) ; et un lien symbolique posé dans `/tmp` ferait lire un tout autre fichier. Garde-fous exigés : refuser les liens, exiger que le fichier appartienne à votre compte, qu'il soit en 600, de taille et de forme plausibles, et vérifier qu'une clé tirée au hasard est refusée par oMLX. Cette option fait aussi **doublon** : `~/.omlx/api_key` sert déjà de dépôt sans terminal (l'installateur le lit s'il est accepté).
- *Pour les développeurs* : rien. *Pour l'administrateur* : un endroit de plus où déposer la clé ; le fichier disparaît au redémarrage ; aucune copie de plus n'est écrite par MCA. *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : petit à moyen (une fonction, ses garde-fous et leurs tests) ; réversible. *Ce qui touche MCA-343* : rien d'ajouté, mais un nouveau point d'entrée à sécuriser.

**2.3 — L'installateur écrit la copie dans `/tmp` (il n'y lit jamais)**
- *Ce qui se passe* : après avoir obtenu la clé (récupérée ou collée), l'installateur laisse une copie en 600 à cet emplacement et le dit, pour qu'une réinstallation puisse la retrouver. Sans lecture par l'installateur, elle ne sert qu'à vous.
- *Pour les développeurs* : rien. *Pour l'administrateur* : chaque installation laisse un secret en clair dans un dossier partagé jusqu'au règlement d'MCA-343 ; l'écriture doit refuser un fichier ou un lien déjà là. *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : petit ; la dette de sécurité grandit à chaque installation ; réversible. *Ce qui touche MCA-343* : **ajoute** de la dette.

**2.4 — 2.2 et 2.3 ensemble : l'installateur y range la clé, puis l'y reprend**
- *Ce qui se passe* : c'est la lecture la plus littérale de vos mots (« suivre le même emplacement dans /tmp, … cohérent avec le premier sujet ») : l'installation écrit la copie (2.3) et, à la réinstallation, la reprend si besoin (2.2, avec ses garde-fous).
- *Pour les développeurs* : rien. *Pour l'administrateur* : une réinstallation se passe de tout geste, même sans terminal ; mais un secret en clair dans `/tmp` à chaque installation, un point d'entrée à sécuriser, et une copie perdue au redémarrage (le cas qui rendait la procédure provisoire impossible : le fichier de clé est déjà effacé par la désinstallation). *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : moyen ; réversible. *Ce qui touche MCA-343* : **ajoute** de la dette et un point d'entrée.

**2.5 — Le même principe dans `$TMPDIR` (dossier privé de votre compte) au lieu de `/tmp`**
- *Ce qui se passe* : mêmes usages que 2.2, 2.3 ou 2.4 (à choisir en réponse), mais dans le dossier temporaire privé de votre compte (`$TMPDIR`, en 0700), que les autres comptes du Mac ne lisent pas. Le fichier est effacé par macOS selon ses règles (non vérifié ici).
- *Pour les développeurs* : rien. *Pour l'administrateur* : plus de dossier partagé ni de lien posé par un autre compte ; l'emplacement n'est plus `/tmp` (donc plus « le même » que celui du premier sujet) ; l'IA et vous devez connaître le chemin (il change d'un compte à l'autre). *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : comme l'option choisie ; réversible. *Ce qui touche MCA-343* : même dette, risque plus faible.

**2.6 — Trousseau macOS** (relève d'MCA-343 : à ne décider ici que pour l'écarter ou l'annoncer)
- *Ce qui se passe* : la clé est rangée dans le Trousseau de votre compte (`security add-generic-password`) : pas de fichier en clair, la copie survit au redémarrage.
- *Pour les développeurs* : rien. *Pour l'administrateur* : macOS peut demander l'autorisation par une fenêtre, qui bloque une installation lancée sans écran ; chiffrement et sauvegarde gérés par macOS. *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : moyen à grand ; réversible. *Ce qui touche MCA-343* : c'est une de ses pistes, la plus propre ; la traiter ici serait la lui prendre.

*Détails techniques pour l'agent* : le nom actuel du fichier porte « mca313 » (l'issue qui l'a créé) ; si le code l'utilise, un nom neutre (`/tmp/omlx_api_key.sauvegarde-mca`) et l'ancien accepté en lecture seraient plus propres. Écriture sûre : créer avec `umask 077`, refuser si le fichier ou un lien existe (`[ ! -e F ] && [ ! -L F ]`). L'installateur utilise déjà `${TMPDIR:-/tmp}` pour ses montages (`bin/setup_mca.sh:620`).

#### 4. Si l'utilisateur ne décide pas
2.1 : l'installateur ne lit ni n'écrit `/tmp`, comme aujourd'hui. Une installation lancée sans terminal, où oMLX n'a pas de clé, s'arrête avec la consigne de préparer `~/.omlx/api_key` à la main.

#### 5. Recommandation
**2.1.** Une fois la base commune de la question 1 livrée, `/tmp` n'apporte plus rien à l'installation : la réinstallation n'a pas besoin d'une copie propre, et `~/.omlx/api_key` sert déjà de dépôt sans terminal. Lire un dossier partagé ajoute un risque (2.2) ou une dette (2.3 et 2.4) sans bénéfice. Je ne présente plus 2.2 comme « la plus fidèle » à votre phrase : la lecture la plus littérale est 2.4 (y ranger la clé, puis l'y reprendre). Si vous voulez quand même un dépôt pour les installations sans terminal, 2.5 (`$TMPDIR`, avec les garde-fous de 2.2) est moins risquée que `/tmp`. La procédure provisoire de la preuve (copie à la main dans `/tmp`) continue en attendant, avec les corrections de `plan.md` §9 ter.6.

#### 6. Tâches bloquées et tâches qui peuvent avancer
Bloquée : la partie « emplacement temporaire » du plan de l'installation seule (inutile si 2.1). Peuvent avancer : tout le reste, y compris la question 1 et la procédure provisoire d'MCA-313.

### Question 3 — close
Où écrire la revue : 3.1 (`checkpoint.md` dans cette issue), réponse de l'utilisateur du 01/11/2026, citée dans le fil.

### Question 4 — Que fait l'installation quand oMLX est absent du Mac ?

#### 1. Situation actuelle
Vous demandiez si la faisabilité d'une installation d'oMLX par MCA a été regardée, avec comme repli un prérequis installé à la main. Elle l'a été (31/10/2026), elle est prévue (votre réponse à la question 46 : « Te prends pas la tête avec Omlx, il faudra simplement télécharger le .dmg et le mettre a dispo dans le dossier où il y aura aussi les gros trucs téléchargés ») et codée, testée avec de faux outils, mais **jamais éprouvée sur un Mac sans oMLX** : vos deux Macs l'avaient déjà. Et la lecture du code d'oMLX 0.7.2 montre un point que l'étude du 31/10 ne voyait pas : au premier lancement, l'application affiche une fenêtre « Enable `omlx` in Terminal? » quand `omlx` n'est pas dans le `PATH` (cas d'un Mac neuf) ; elle est bloquante, `omlx-cli start` n'attend que 60 s, donc l'installation automatique échouera probablement sur un Mac neuf, et les gestes à la main qui s'afficheront alors (« glissez oMLX dans Applications ») ne correspondent pas à la situation (`research.md` §6.2, fait 2). **Non vérifié en réel** : le lancement caché de l'application masque-t-il cette fenêtre ?
La question « Installer ? » ne dit rien d'oMLX quand il est absent (`omlx_annonces` sort tout de suite) ; seul le tableau parle de « installe oMLX 0.7.2, sa clé et son modèle ». L'ancien paragraphe « hors question » décidait de garder l'automatique et concluait par « dites-le » : une décision de l'agent sans numéro ni format d'arbitrage, corrigée ici.

#### 2. Question, et pourquoi c'est à l'utilisateur de décider
Faut-il garder l'installation automatique d'oMLX (et dans quel état), ou exiger qu'oMLX soit installé à la main avant ? C'est à vous de décider parce que cela touche à l'exploitation (un Mac neuf passe-t-il en une commande ?), à votre promesse d'origine (« une commande, juste après le `git clone` ») et à ce qui est modifié sur votre Mac (application, réglages d'oMLX, préférences de l'application).

#### 3. Options

**4.a — L'installation automatique telle quelle, mais annoncée**
- *Ce qui se passe* : « Installer ? » dit qu'oMLX sera installé par MCA, que cette installation n'a pas encore été essayée sur un Mac sans oMLX, qu'une fenêtre d'oMLX peut demander une réponse (« Enable `omlx` in Terminal? ») et qu'en cas d'échec des gestes à la main s'afficheront ; elle donne l'adresse du `.dmg` de la version 0.7.2 (`https://github.com/jundot/omlx/releases/download/v0.7.2/oMLX-0.7.2-macos26-27.dmg`) pour le prérequis manuel. Le code d'installation est inchangé.
- *Pour les développeurs* : rien. *Pour l'administrateur* : un Mac neuf risque de s'arrêter en ROUGE à l'étape 6 (après les ≈ 6 Go de téléchargements, qui sont gardés) ; les gestes affichés sont partiellement faux tant que le message n'est pas corrigé ; une relance après la réponse à la fenêtre peut suffire. *Pour les applications dans la chaîne* : rien, tant que la plateforme n'est pas installée.
- *Coût et réversibilité* : très petit (le texte de l'annonce et un test) ; réversible.

**4.b — L'installation automatique avec la fenêtre traitée, puis une preuve réelle sur un compte macOS neuf**
- *Ce qui se passe* : en plus de l'annonce, MCA traite la fenêtre : soit il écrit d'avance la préférence qui la supprime (`suppressShellPathPrompt` dans `~/Library/Application Support/oMLX/cli-path-prefs.json`, un réglage de l'application, annoncé), soit il lance l'application visiblement et dit quelle réponse donner ; les gestes guidés sont corrigés. Puis la preuve : une installation complète sur un compte macOS neuf du Mac (création du compte par vous, mot de passe administrateur ; la preuve partielle d'un second serveur sur un autre port **ne passe pas par l'application** et ne verrait pas la fenêtre).
- *Pour les développeurs* : rien. *Pour l'administrateur* : un Mac neuf passe en une commande, une fois la preuve faite ; un compte de test à créer et à supprimer ; l'application reçoit une préférence qu'elle n'avait pas. *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : moyen (code, tests, une journée de preuve en supposant qu'elle passe du premier coup, sinon plus) ; réversible (la préférence se supprime).

**4.c — Prérequis manuel (NO-GO) jusqu'à la preuve**
- *Ce qui se passe* : l'essai à blanc répond NO-GO tant qu'oMLX est absent, avec la marche à suivre exacte (télécharger le `.dmg`, le glisser dans Applications, répondre à la fenêtre, créer la clé, régler l'adresse d'écoute). Le code d'installation automatique est gardé, désactivé (le retirer demande votre accord).
- *Pour les développeurs* : rien. *Pour l'administrateur* : plus de mauvaise surprise au milieu de l'installation, mais plus de gestes à la main sur un Mac neuf, et la promesse « une commande après le clone » n'est plus tenue pour un Mac sans oMLX. *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : petit (le blocage de l'essai à blanc, le texte, les tests) ; réversible (on réactive l'automatique après la preuve).

#### 4. Si l'utilisateur ne décide pas
Comportement d'aujourd'hui : la question « Installer ? » reste muette sur oMLX ; sur un Mac neuf, l'installation automatique est tentée sans avoir été éprouvée et échoue probablement à l'étape 6 avec des gestes à la main qui ne correspondent pas à la situation.

#### 5. Recommandation
**4.b**, avec l'annonce de 4.a dès maintenant. Pourquoi : votre décision 46 est un choix voulu (la condition « si ce n'est pas prévu » de votre repli n'est pas remplie) et le but de l'issue est qu'une commande mène un Mac neuf jusqu'à une plateforme installée ; 4.c abandonnerait cela sur la foi d'un risque qu'une preuve peut lever. En attendant la preuve, 4.a (annonce et repli manuel) évite le silence. Si vous préférez ne rien risquer avant la preuve, 4.c est la seule option qui ne peut pas échouer au milieu ; je la déconseille parce qu'elle contredit la promesse de l'issue, pas parce qu'elle serait fausse.

#### 6. Tâches bloquées et tâches qui peuvent avancer
Bloquées : l'annonce d'oMLX absent dans « Installer ? », le traitement de la fenêtre et la preuve sur un compte neuf (aucun essai réel d'oMLX n'est fait sans votre accord). Peuvent avancer : la base commune de la question 1, qui ne dépend pas de celle-ci.

### Question 5 — Faut-il remplacer maintenant la clé principale d'oMLX que l'agent a affichée le 01/11/2026 ?

#### 1. Situation actuelle
Pendant la preuve, un message d'erreur d'un pod de diagnostic a affiché la valeur de la clé principale d'oMLX dans la sortie de l'agent (entrée du fil du 01/11/2026 12:15, notée comme contraire à `AGENTS.md` §1). Elle n'est pas dans un fichier du dépôt, mais elle figure dans la trace de cette session, donc chez le service qui fait tourner l'IA. Cette clé ouvre l'administration d'oMLX, et oMLX écoute sur `::`, réseau local compris (journal `setup-5.log`, ligne 52, relevé de la revue). Vous aviez répondu « aucun impact » (banc de test). MCA-343 ne prévoit de la remplacer que « si la plateforme sort du test ».

#### 2. Question, et pourquoi c'est à l'utilisateur de décider
La remplace-t-on maintenant ou plus tard ? C'est votre décision parce qu'elle touche à la sécurité de votre Mac et à vos autres outils qui utilisent cette clé, et parce que **l'IA ne régénère jamais une clé** : c'est vous qui en créez une nouvelle dans oMLX ; l'IA ne la lit ni ne l'affiche.

#### 3. Options

**5.1 — La remplacer maintenant**
- *Ce qui se passe* : vous créez une nouvelle clé principale dans le tableau de bord d'oMLX (l'ancienne cesse de marcher) ; l'installation (ou son essai à blanc) constate que la clé de MCA est refusée, la remplace par la nouvelle (comme pour 1.1 ou la procédure provisoire), le Day-0 est relancé pour mettre à jour le Secret, et le contrôleur est redémarré.
- *Pour les développeurs* : rien, sauf une coupure brève du contrôleur au redémarrage. *Pour l'administrateur* : quelques minutes de gestes ; vos autres outils qui appelaient oMLX avec l'ancienne clé doivent recevoir la nouvelle. *Pour les applications dans la chaîne* : rien, hors le redémarrage du contrôleur.
- *Coût et réversibilité* : petit ; irréversible pour l'ancienne clé (c'est le but).
- *Ce qui touche MCA-343* : elle en solde une partie (le remplacement) ; le reste de la dette demeure.

**5.2 — La remplacer plus tard, dans MCA-343, au plus tard avant que la plateforme sorte du test**
- *Ce qui se passe* : rien ne change maintenant. Risque conservé : la clé reste valable alors qu'elle figure dans la trace de la session ; quiconque la lirait et atteindrait oMLX (réseau local, puisqu'il écoute sur `::`) pourrait l'administrer. Elle n'a pas circulé sur le réseau local, mais elle a transité par la session de l'agent.
- *Pour les développeurs* : rien. *Pour l'administrateur* : rien aujourd'hui, un remplacement à ne pas oublier. *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : nul aujourd'hui ; réversible (on peut toujours la remplacer plus tard).

**5.3 — La garder** (banc de test, vous l'avez jugé sans impact)
- *Ce qui se passe* : jamais remplacée par ce biais ; MCA-343 ne la remplacerait que si la plateforme sort du test et que vous le décidez alors.
- *Pour les développeurs / l'administrateur / les applications* : rien ; le risque de 5.2 devient permanent.
- *Coût et réversibilité* : nul ; réversible.

#### 4. Si l'utilisateur ne décide pas
5.2 de fait : la clé reste, la dette est notée dans MCA-343.

#### 5. Recommandation
**5.1, une fois le correctif de la question 1 en place**, parce que ce remplacement sert alors de premier essai de bout en bout de la nouvelle voie (clé neuve, écrite proprement, Secret mis à jour, contrôleur redémarré) et supprime le doute sur une clé déjà exposée. Si vous préférez ne faire aucun geste maintenant, 5.2 est raisonnable pour un banc de test qui reste chez vous : le risque est borné (il faut avoir lu la trace de la session ET atteindre oMLX), et il est noté.

#### 6. Tâches bloquées et tâches qui peuvent avancer
Bloquées : le remplacement de la clé (votre geste), et sa mise en pratique par l'IA (Day-0 relancé, contrôleur redémarré). Peuvent avancer : tout le reste.

## 16. Questions 6 et 7 du 01/11/2026 : les deux copies en clair de la clé d'oMLX laissées par la procédure provisoire (tranchées : 6.1 et 7.4)

**Décisions de l'utilisateur (01/11/2026, citées dans le fil)** : *« OK si tout marche bien : 6. 1 fait. 7. non »*. Question 6 → **6.1** : l'utilisateur a effacé lui-même `~/.omlx/api_key.mca313-avec-saut-de-ligne` ; vérifié par `ls -l ~/.omlx/` (le fichier n'existe plus ; `api_key`, 32 octets, intact). Question 7 → « non », lu comme **7.4** : la copie `/tmp/omlx_api_key.sauvegarde-mca313` n'est pas effacée, ni par l'IA ni par l'utilisateur, aucune note n'est ajoutée au plan ; elle reste jusqu'au prochain redémarrage du Mac (lecture à corriger par l'utilisateur s'il voulait 7.3, l'effacement au moment de la désinstallation finale).

Ce qui suit est le texte des questions tel qu'il a été posé.

Ces deux copies ont été faites pendant la preuve du 01/11/2026 par la procédure provisoire de `plan.md` §9 ter.6, sous l'exception que l'utilisateur avait accordée. Depuis le sujet 1 (commit `c806e7c`) et la preuve de 19:13 (fil, entrée de 19:21), cette procédure est remplacée : la réinstallation a réécrit la clé de MCA depuis les réglages d'oMLX, sans saut de ligne et sans ces copies. Elles ne servent donc plus. Les effacer est définitif, elles contiennent la clé principale d'oMLX (celle qui ouvre son administration), et l'une d'elles est hors du dossier du projet : la décision revient à l'utilisateur. Ces deux questions remplacent la phrase « À vous de décider » du compte rendu de 19:21, posée sans le format d'arbitrage (remarque de l'utilisateur, fil, MCA-330). Rien n'est effacé tant que l'utilisateur n'a pas répondu ; une recommandation n'est jamais une décision.

### Question 6 — Que faire de la copie en clair `~/.omlx/api_key.mca313-avec-saut-de-ligne` ?

#### 1. Situation actuelle
- Le fichier est dans le dossier personnel de l'utilisateur, à côté du fichier de clé de MCA : `ls -l ~/.omlx/` → `-rw------- 33 Nov 1 11:25 api_key.mca313-avec-saut-de-ligne`. Droits 600 : lisible par le seul compte de l'utilisateur (et par un administrateur du Mac). Contenu jamais lu ni affiché.
- Origine : à 11:25, l'étape 6 de la réinstallation a écrit dans `~/.omlx/api_key` la clé principale des réglages d'oMLX suivie d'un saut de ligne (le défaut corrigé depuis par le sujet 1) ; la procédure provisoire a renommé ce fichier ainsi avant de remettre la copie de `/tmp` (fil, entrée de 12:15, « option 2 »). Il contient donc la clé principale d'oMLX avec un saut de ligne final.
- Il ne sert plus : la clé de MCA (`~/.omlx/api_key`, 32 octets, réécrite à 18:54) et les réglages d'oMLX suffisent ; la preuve de 19:13 (verdict VERT, Secret `omlx-credentials` de 32 octets dans les deux namespaces, préflight oMLX à 200) s'en est passée.
- La désinstallation ne le voit pas : `bin/teardown_mca.sh:227` ne liste que les copies `api_key.avant-mca.*`. Il resterait après la désinstallation finale, sans que rien ne le signale.
- Time Machine sauvegarde ce dossier : `tmutil isexcluded ~/.omlx` → `[Included]`, sauvegarde active sur le disque `WorkStudio_EXT1` (`tmutil destinationinfo`). Une sauvegarde faite depuis 11:25 le contient probablement déjà ; l'effacer ne le retire pas des sauvegardes faites. Ce qui rend toutes ces copies sans valeur, c'est le remplacement de la clé (question 5, décision 5.2 : plus tard, MCA-343).
- Règles en jeu : l'agent n'écrit ni n'efface rien hors du projet et de `/tmp` (`AGENTS.md` §1), et n'efface rien sans demande ; `plan.md` §9 ter.6 prévoyait de proposer à l'utilisateur de l'effacer, « lui seul décide ».

#### 2. Question, et pourquoi c'est à l'utilisateur de décider
Faut-il effacer cette copie, et qui le fait ? C'est la décision de l'utilisateur : c'est l'effacement définitif d'un fichier de son dossier personnel qui contient une clé d'administration (sécurité, geste irréversible), et le faire faire par l'IA demande une exception à une règle du projet.

#### 3. Options

**6.1 — L'utilisateur l'efface lui-même, maintenant (une commande)**
- *Ce qui se passe* : l'utilisateur tape une commande ; il ne reste de la clé principale d'oMLX que dans les réglages d'oMLX et dans le fichier de clé de MCA (et dans les sauvegardes Time Machine déjà faites). L'IA vérifie ensuite, par la liste du dossier, que le fichier n'existe plus, et le note au fil.
- *Pour les développeurs* : rien ne change ; aucune PR ni aucun pipeline ne dépend de ce fichier.
- *Pour l'administrateur* : une commande, quelques secondes ; un fichier secret de moins sur le Mac, rien à surveiller ensuite.
- *Pour les applications dans la chaîne* : rien ; la plateforme se sert du fichier de clé de MCA et du Secret du cluster, qui ne sont pas touchés ; les agents de réparation continuent de joindre l'IA locale.
- *Coût et réversibilité* : nul ; irréversible, mais rien n'est perdu (la clé reste dans les réglages d'oMLX).

**6.2 — L'IA l'efface, sur la réponse de l'utilisateur**
- *Ce qui se passe* : même résultat que 6.1, sans geste de l'utilisateur ; l'IA vérifie avant (nom exact, 33 octets) et après (fichier absent). Exception à `AGENTS.md` §1 (effacer hors du projet), limitée à ce fichier et à ce geste, citée au fil.
- *Pour les développeurs* : rien.
- *Pour l'administrateur* : aucun geste ; une exception de plus aux règles, tracée dans le fil.
- *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : nul ; irréversible, rien n'est perdu.

**6.3 — Le garder**
- *Ce qui se passe* : le fichier reste indéfiniment dans le dossier personnel et dans les sauvegardes ; la désinstallation ne le signale jamais. Il ne vaudra plus rien quand la clé sera remplacée (MCA-343), mais restera un fichier secret oublié.
- *Pour les développeurs* : rien.
- *Pour l'administrateur* : un secret de plus à ne pas oublier ; si le compte de l'utilisateur ou une sauvegarde était lu par quelqu'un d'autre, ce fichier donnerait l'administration d'oMLX tant que la clé n'est pas remplacée.
- *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : nul ; réversible (on peut l'effacer plus tard).

#### 4. Si l'utilisateur ne décide pas
6.3 de fait : le fichier reste, oublié, jusqu'à ce que quelqu'un y pense.

#### 5. Recommandation
**6.1** : même résultat que 6.2, sans exception aux règles du projet, pour un geste de quelques secondes ; rien ne justifie de garder une copie inutile d'une clé d'administration.

#### 6. Tâches bloquées et tâches qui peuvent avancer
Bloqué : le seul effacement de ce fichier. Peut avancer : tout le reste d'MCA-313 (fusion de `main`, désinstallation finale, preuves sur un compte macOS neuf) et MCA-344, chacun sous son propre accord.

*Détails techniques pour l'agent* : 6.1 : commande à donner, `rm ~/.omlx/api_key.mca313-avec-saut-de-ligne` ; vérification après, `ls -l ~/.omlx/ | grep mca313` → rien. 6.2 : `ls -l ~/.omlx/` (nom exact, 33 octets), puis la même commande `rm`, sans `-f`, sans motif, aucun autre fichier ; jamais de lecture du contenu.

### Question 7 — Que faire de la copie en clair `/tmp/omlx_api_key.sauvegarde-mca313` ?

#### 1. Situation actuelle
- `ls -l /tmp/` → `-rw-------@ 32 Oct 12 15:57 omlx_api_key.sauvegarde-mca313`. Droits 600 ; la date est celle du fichier de clé de la première installation (12/10), gardée par `cp -p`. Contenu jamais lu ni affiché.
- Origine : copie faite par l'IA le 01/11 vers 11:23, avant la première désinstallation (fil, entrée de 12:15), sous l'exception de l'utilisateur (réponse 1.3, puis accord élargi cité dans l'entrée de 12:50). Elle contient la clé principale d'oMLX, sans saut de ligne.
- Elle ne sert plus : depuis le sujet 1, la réinstallation est autonome (décision 2.1 : l'installateur ne lit ni n'écrit `/tmp`) ; prouvé à 19:13 sans elle.
- `/tmp` est un dossier commun à tous les comptes du Mac (le fichier, lui, n'est lisible que par le compte de l'utilisateur et par un administrateur). macOS le vide en principe au redémarrage (dit par le plan ; non vérifié ici). Sauvegarde par Time Machine : `tmutil isexcluded /private/tmp` → `[Included]`, mais cette commande ne voit pas forcément les exclusions propres au système : non établi.
- `plan.md` §9 ter.7 (désinstallation finale) demande encore de vérifier cette copie avant de désinstaller, et de la refaire si elle manque ; le fil (entrée de 19:21) dit que la procédure ne doit plus servir, mais le texte du plan reste (l'utilisateur a demandé de ne pas la supprimer).
- Règles en jeu : `/tmp` est dans la zone de travail de l'agent (`AGENTS.md` §1) : l'effacer par l'IA ne demande aucune exception, seulement la demande de l'utilisateur (aucune suppression sans demande).

#### 2. Question, et pourquoi c'est à l'utilisateur de décider
Faut-il effacer cette copie, quand, et qui le fait ? C'est la décision de l'utilisateur : effacement définitif d'une copie d'une clé d'administration (sécurité, irréversible), faite sous son exception ; c'est à lui d'y mettre fin.

#### 3. Options

**7.1 — L'IA l'efface maintenant, sur la réponse de l'utilisateur**
- *Ce qui se passe* : effacée aussitôt, vérifiée absente, notée au fil. Dans `plan.md` §9 ter.7, une note est ajoutée (rien n'est supprimé du plan) : « copie effacée le 01/11/2026 (question 7) : ne pas la refaire », pour qu'aucun agent ne recopie la clé dans `/tmp` en suivant le plan à la lettre.
- *Pour les développeurs* : rien.
- *Pour l'administrateur* : aucun geste ; plus aucune copie de la clé dans un dossier commun du Mac.
- *Pour les applications dans la chaîne* : rien ; la plateforme ne lit jamais `/tmp`.
- *Coût et réversibilité* : nul ; irréversible, rien n'est perdu.

**7.2 — L'utilisateur l'efface lui-même (une commande)**
- *Ce qui se passe* : même résultat que 7.1 ; l'IA vérifie ensuite qu'elle a disparu et ajoute la même note au plan.
- *Pour les développeurs* : rien.
- *Pour l'administrateur* : une commande, quelques secondes.
- *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : nul ; irréversible, rien n'est perdu.

**7.3 — La garder jusqu'à la désinstallation finale, puis l'effacer**
- *Ce qui se passe* : elle reste dans `/tmp` jusqu'à la désinstallation finale (§9 ter.7, qui attend l'autorisation de l'utilisateur), ou disparaît si le Mac redémarre avant. Elle servirait de filet si la réinstallation suivante échouait à cause de la clé : un filet devenu inutile (preuve de 19:13), et qu'un redémarrage fait disparaître.
- *Pour les développeurs* : rien.
- *Pour l'administrateur* : une copie de la clé reste dans un dossier commun, des jours ou des semaines de plus ; un effacement à ne pas oublier au moment de la désinstallation finale.
- *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : nul ; réversible tant qu'elle existe.

**7.4 — Ne rien faire : elle disparaîtra au prochain redémarrage du Mac**
- *Ce qui se passe* : elle reste tant que le Mac ne redémarre pas, ce qui peut durer des semaines. Le plan continue de dire de la refaire si elle manque : un agent qui le suivrait à la lettre pourrait recopier la clé dans `/tmp`.
- *Pour les développeurs* : rien.
- *Pour l'administrateur* : aucun geste ; le risque de 7.3, plus longtemps.
- *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : nul ; réversible tant qu'elle existe.

#### 4. Si l'utilisateur ne décide pas
7.4 de fait : la copie reste jusqu'au prochain redémarrage du Mac, et le plan garde l'instruction de la refaire.

#### 5. Recommandation
**7.1** : la copie ne sert plus, elle est dans un dossier commun, l'IA peut l'effacer sans exception aux règles, et la note au plan empêche qu'elle soit recréée.

#### 6. Tâches bloquées et tâches qui peuvent avancer
Bloqués : l'effacement de cette copie et la note au plan. Peut avancer : tout le reste ; la désinstallation finale (§9 ter.7), qui attend l'autorisation de l'utilisateur, n'a plus besoin de cette copie, quelle que soit la réponse.

*Détails techniques pour l'agent* : 7.1 : `ls -l /tmp/ | grep omlx_api_key` (nom exact, 32 octets), puis `rm /tmp/omlx_api_key.sauvegarde-mca313`, sans `-f`, sans motif ; `ls -l /tmp/ | grep omlx_api_key` → rien ; note ajoutée aux points 1 et 2 de `plan.md` §9 ter.7, sans rien supprimer ; jamais de lecture du contenu.

## 17. Questions 8 à 17 du 01/11/2026 : les dix cases encore ouvertes d'« Attendu » sont-elles légitimes ? (tranchées)

**Décisions de l'utilisateur (01/11/2026, citées dans le fil)** : question 8 → la case « une commande mène un Mac neuf » sort d'MCA-313 (*« Hors sujet ici. Tu peux enlever la case de ce ticket 313 »*) ; elle est recopiée mot pour mot dans MCA-346 (« Installer MCA sur un Mac neuf, de A à Z », `future/`), qui la porte pour plus tard. Questions 9 à 17 → **9.1, 10.1, 11.1, 12.1, 13.1, 14.1, 15.1, 16.1, 17.1** ; pour la 10, précision reportée dans les prérequis : *« on doit avoir un OMLX qui tourne … L'adresse par défaut c'est bien »*. Ce qui suit est le texte des questions tel qu'il a été posé.

Demande de l'utilisateur (fil, 01/11/2026) : *« pour les autres cases vérifie leur légitimité. Mon objectif c'est de pouvoir installer une plate-forme via la console même si la machine doit avoir certains prérequis … donne plus de détails que l'on valide si ces cas sont légitimes ou pas façon arbitrage »*. **Critère** : l'objectif d'MCA-313 est d'installer la plateforme, **depuis la console**, sur un Mac conforme aux **prérequis du manuel administrateur** (`docs/manuals/administrator/installation.md`, « Prérequis du Mac », écrits le 01/11/2026). Une question par case, dans l'ordre d'`issue.md`. Pour chacune : ce que la case demande, ce qui est fait, ce qui est prouvé (tests, preuves réelles citées), ce qui manque. **Pourquoi c'est à l'utilisateur de décider, pour toutes** : ces cases disent quand MCA-313 est fini (périmètre) ; une case retirée ou réécrite change ce qui est promis à ceux qui installeront MCA ; aucune ne se coche sans sa preuve. **Si l'utilisateur ne décide pas, pour toutes** : la case reste ouverte et MCA-313 ne peut pas être fermée (`plan.md` §10 : toutes les cases cochées), donc la branche n'est pas proposée à la fusion dans `main`, et un `git clone` ordinaire ne donne toujours pas l'installateur. **Pour les développeurs et pour les applications dans la chaîne, sauf mention contraire** : aucune option ne change le code ni le comportement de la plateforme ; ce qui change, c'est ce qui est promis et prouvé. Rien n'est coché ni réécrit tant que l'utilisateur n'a pas répondu ; une recommandation n'est jamais une décision.

**Bloqué par ces dix questions** : la clôture d'MCA-313 (lot L8), puis la proposition de fusionner la branche dans `main`. **Peut avancer** : MCA-328 (désinstallation finale, réinstallation depuis `[ancien dossier]`), MCA-344, MCA-343, chacun sous son propre accord.

### Question 8 — La case « une commande mène un Mac neuf jusqu'à une plateforme installée » (`issue.md`, 1re case ouverte)

#### 1. Situation actuelle
- Elle demande : un Mac **neuf**, juste après `git clone`, mené en une commande jusqu'à une plateforme installée, vérifiée et en Pause, **y compris** `container`, l'application oMLX et son modèle (oMLX n'écoutant que sur le Mac et le réseau des machines virtuelles), le jeton Woodpecker par geste guidé, avec des arrêts limités au mot de passe du Mac, à la fenêtre des outils d'Apple et à ce qui ne s'automatise pas.
- Fait et prouvé en réel, sur ce Mac Studio **tel qu'il est** (décision 55 : Homebrew, outils, `container` et oMLX déjà présents) : installation VERTE le 01/11 à 11:11 et, après désinstallation, à 19:13 ; arrêts : mot de passe du Mac (`/etc/hosts`) et jeton Woodpecker ; `--verify` puis la question du Quick Start (le Quick Start lui-même échoue sur une plateforme neuve : MCA-344, hors d'MCA-313).
- Jamais fait en réel : un Mac sans Homebrew, outils, `container` ni oMLX (installation de Homebrew, `brew bundle`, `container`, oMLX depuis son `.dmg` avec sa fenêtre du premier lancement). Couvert par `code/tests/test_setup.sh`, avec des outils simulés. « oMLX n'écoutant que sur le Mac et le réseau des machines virtuelles » ne vaut que pour un oMLX installé par MCA : celui de ce Mac écoute partout (`::`), réglage de l'utilisateur gardé (règle de gestion « oMLX installé par MCA »). La fenêtre des outils d'Apple est devenue un prérequis (`xcode-select --install` avant tout).
- Un compte macOS neuf sur ce Mac ne ferait pas un « Mac neuf » : Homebrew (`/opt/homebrew`) et `/Applications/oMLX.app` sont communs à tous les comptes.

#### 2. Question
Que doit promettre cette case, maintenant que l'installation se fonde sur des prérequis ?

#### 3. Options
**8.1 — La réécrire sur les prérequis et la cocher sur les preuves du Mac Studio** : « Une commande mène un Mac conforme aux prérequis du manuel administrateur, juste après `git clone`, jusqu'à une plateforme installée, vérifiée et en Pause … ; ce que l'installation apporte d'elle-même quand il manque (Homebrew, outils, `container`, oMLX) est couvert par les tests, sans preuve réelle ». La preuve réelle sur un Mac sans Homebrew ni oMLX devient une issue de `future/`.
- *Ce qui se passe* : la case est vraie aujourd'hui ; la limite est écrite (elle l'est déjà dans les prérequis).
- *Pour l'administrateur* : un Mac conforme et déjà équipé s'installe en une commande (prouvé deux fois) ; sur un Mac sans Homebrew ni oMLX, l'installation les apporte, sans preuve réelle : risque d'un arrêt qui demande un geste à la main (fenêtre d'oMLX), annoncé avant « Installer ? ».
- *Coût et réversibilité* : quelques minutes de rédaction ; réversible.

**8.2 — La garder telle quelle et la prouver sur un vrai Mac neuf**
- *Ce qui se passe* : il faut un Mac (ou une machine virtuelle macOS) sans Homebrew, outils, `container` ni oMLX, puis une installation complète, 1 à 3 h avec les téléchargements ; MCA-313 reste ouverte jusque-là.
- *Pour l'administrateur* : la promesse la plus forte (un Mac vierge s'installe seul) ; il faut trouver la machine et suivre l'installation, avec le risque de la fenêtre d'oMLX.
- *Coût et réversibilité* : une demi-journée et une machine ; réversible.

**8.3 — Mettre aussi Homebrew, les outils, `container` et oMLX (avec sa clé) dans les prérequis**
- *Ce qui se passe* : l'utilisateur les installe avant (commandes données dans les prérequis) ; la case réécrite est entièrement prouvée par le Mac Studio ; le code qui sait les installer reste, sans être promis.
- *Pour l'administrateur* : plus de gestes avant l'installation (Homebrew, `brew bundle --file config/Brewfile`, oMLX et sa clé), mais aucun chemin non prouvé.
- *Coût et réversibilité* : rédaction ; réversible.

#### 4. Si l'utilisateur ne décide pas
La case reste ouverte ; voir l'en-tête du §17.

#### 5. Recommandation
**8.1** : c'est ce que dit « on va se baser sur des prérequis », sans retirer ce que l'installation sait déjà faire, et la promesse reste exacte. 8.3 si vous ne voulez aucun chemin non prouvé.

#### 6. Tâches bloquées et tâches qui peuvent avancer
Bloquées : la réécriture de la case, l'issue de `future/` de la preuve sur Mac neuf (8.1). Peut avancer : tout le reste.

*Détails techniques pour l'agent* : 8.1 : réécrire la case dans `issue.md` (un commit à part, sans déplacer l'issue), créer l'issue de la preuve sur Mac neuf sur sa branche, cocher en citant les entrées du fil de 11:11, 12:15 et 19:21.

### Question 9 — La case « `status` dit « aucun cluster » » (2e case ouverte)

#### 1. Situation actuelle
- Elle demande : `bin/platform_mca.sh status` dit « aucun cluster » quand `kiac` est absent ou ne connaît pas le cluster, même avec un contexte `kubectl` périmé ou un ancien fichier d'état ; quand `kiac` ne répond pas (moteur arrêté), il garde l'état (« arrêtée », « coupure »).
- Fait (lot L1) ; tests : `code/tests/test_plateforme.sh` (sans contexte → « plateforme non installée » ; `kiac` absent → `aucun-cluster` ; `kiac` muet → `coupure` ou `arretee`, jamais `aucun-cluster`). Preuve réelle : après la désinstallation de 11:23, `status` → « plateforme non installée (aucun cluster) » (fil, entrée de 12:15). Le cas « moteur arrêté » n'est prouvé que par les tests : l'arrêter ici couperait aussi `mca-fast-1` et `-2`, interdits.
- Légitimité : centrale pour l'objectif : la console ne propose « Installer la plateforme » que si `status` dit « aucun cluster » (`code/mca/console/plateforme.py`, `gestes_actifs`).

#### 2. Question
Peut-on la cocher sur ces preuves ?

#### 3. Options
**9.1 — La cocher sur les tests et la preuve réelle de 12:15**
- *Pour l'administrateur* : rien ne change ; la promesse est tenue (la console voit « aucun cluster » après une désinstallation).
- *Coût et réversibilité* : nul ; réversible.

**9.2 — Attendre une preuve réelle du cas « moteur arrêté »**
- *Ce qui se passe* : impossible sur ce Mac sans arrêter les clusters `mca-fast-1` et `-2` ; il faudrait un autre Mac.
- *Pour l'administrateur* : rien de plus pour lui, MCA-313 reste ouverte.
- *Coût et réversibilité* : une autre machine ; réversible.

#### 4. Si l'utilisateur ne décide pas
Voir l'en-tête du §17.

#### 5. Recommandation
**9.1**.

#### 6. Tâches bloquées et tâches qui peuvent avancer
Bloquée : la coche. Peut avancer : tout le reste.

### Question 10 — La case « le Day-0 et `start` relancent oMLX » (3e case ouverte)

#### 1. Situation actuelle
- Elle demande : avant le contrôle de l'IA, le Day-0 et `bin/platform_mca.sh start` relancent oMLX quand il répond sur `127.0.0.1` mais pas sur l'adresse de `OMLX_BASE_URL`. Situation visée : après un redémarrage du Mac, un oMLX réglé pour écouter sur le Mac et sur le réseau des machines virtuelles démarre avant ce réseau, n'écoute alors que sur le Mac, et les agents de réparation ne joignent plus l'IA.
- Fait (lot L2, `omlx_relancer_si_besoin`) ; tests : `code/tests/test_plateforme.sh` (relance une seule fois quand le réglage contient l'adresse des machines virtuelles ; jamais quand il ne contient que `127.0.0.1` ; rien sans réglages lisibles ; dossier `base-path` ; pas de relance d'un oMLX qui répond déjà ou qui est arrêté ; message sans `omlx-cli` ; clé jamais affichée) et `code/tests/test_day0_generation.sh` (une relance impossible n'arrête pas le Day-0). Preuve réelle impossible ici sans changer le réglage de l'oMLX de l'utilisateur, qui écoute partout (`::`).
- Légitimité : oui pour un Mac dont oMLX a été installé par MCA, c'est-à-dire probablement l'autre Mac.

#### 2. Question
Peut-on la cocher sans preuve réelle ?

#### 3. Options
**10.1 — La cocher sur les tests**
- *Pour l'administrateur* : sur l'autre Mac, après un redémarrage, `start` relance oMLX si besoin (prouvé par les tests seulement).
- *Pour les applications dans la chaîne* : les réparations par l'IA reprennent sans geste à la main, si le code fait ce que les tests disent.
- *Coût et réversibilité* : nul ; réversible.

**10.2 — La prouver en réel sur l'autre Mac, puis la cocher**
- *Ce qui se passe* : après l'installation sur l'autre Mac (oMLX réglé par MCA), redémarrer le Mac puis lancer `start` ; MCA-313 reste ouverte jusque-là.
- *Pour l'administrateur* : un redémarrage et une commande ; la promesse est vérifiée là où elle sert.
- *Coût et réversibilité* : une heure sur l'autre Mac ; réversible.

**10.3 — La retirer d'MCA-313** (le code reste, sans promesse)
- *Pour l'administrateur* : si la relance ne marche pas, l'IA reste injoignable après un redémarrage jusqu'à ce qu'il relance oMLX à la main.
- *Coût et réversibilité* : nul ; réversible.

#### 4. Si l'utilisateur ne décide pas
Voir l'en-tête du §17.

#### 5. Recommandation
**10.1** : douze contrôles de `code/tests/test_plateforme.sh` couvrent les cas, et la preuve réelle demanderait de changer l'oMLX de l'utilisateur ; 10.2 si vous voulez la voir sur l'autre Mac.

#### 6. Tâches bloquées et tâches qui peuvent avancer
Bloquée : la coche (et, en 10.2, la preuve sur l'autre Mac). Peut avancer : tout le reste.

### Question 11 — La case « les outils par Homebrew, les gros fichiers vérifiés, l'existant gardé » (4e case ouverte)

#### 1. Situation actuelle
- Elle demande : outils installés par Homebrew depuis `config/Brewfile`, Homebrew installé s'il manque ; versions relevées, avec un avertissement si elles diffèrent du MacBook Pro ; gros fichiers téléchargés dans le projet, vérifiés par leur empreinte, jamais retéléchargés s'ils sont intacts ; l'existant compatible gardé, mis à niveau sinon (décision 57).
- Fait ; tests : `code/tests/test_setup.sh` (installation, minimums, mise à niveau, empreintes, reprise d'un `.part`, fichiers rejetés gardés). Prouvé en réel sur le Mac Studio : outils gardés (compatibles), versions relevées (compte rendu : « Écarts avec le MacBook Pro de référence : aucun »), rien retéléchargé (« rien à télécharger ni à copier », images reprises des archives). Jamais en réel : l'installation de Homebrew et des outils absents (déjà là).

#### 2. Question
Que doit promettre cette case ?

#### 3. Options
**11.1 — La cocher : en réel pour « garder, relever, vérifier, ne pas retélécharger », par les tests pour « installer s'il manque »** (même logique que 8.1, limite écrite dans les prérequis)
- *Pour l'administrateur* : sur un Mac déjà équipé, rien n'est réinstallé ni retéléchargé (prouvé) ; sur un Mac sans Homebrew, l'installation l'apporte (prouvé par les tests).
- *Coût et réversibilité* : nul ; réversible.

**11.2 — La garder ouverte jusqu'à la preuve sur un vrai Mac neuf** (celle de 8.2)
- *Coût et réversibilité* : la même machine et la même demi-journée que 8.2 ; réversible.

**11.3 — La réécrire sans « installer s'il manque »**, si les outils deviennent des prérequis (8.3)
- *Pour l'administrateur* : il installe Homebrew et les outils lui-même avant.
- *Coût et réversibilité* : rédaction ; réversible.

#### 4. Si l'utilisateur ne décide pas
Voir l'en-tête du §17.

#### 5. Recommandation
**11.1**, cohérent avec 8.1 (11.3 si vous choisissez 8.3).

#### 6. Tâches bloquées et tâches qui peuvent avancer
Bloquée : la coche. Peut avancer : tout le reste.

### Question 12 — La case « la désinstallation enlève … et affiche ce qui reste » (5e case ouverte)

#### 1. Situation actuelle
- Elle demande : `bin/teardown_mca.sh`, après la confirmation où l'on tape le nom du cluster, enlève le cluster, ses images, les lignes MCA de `/etc/hosts`, les contextes `kubectl` et les jetons ; son essai à blanc liste sans rien modifier ; à la fin, elle affiche ce qui reste sur le Mac, avec la commande exacte pour chaque élément.
- Prouvé en réel deux fois (01/11 à 11:23 et à 18:54, journaux `/tmp/mca313-teardown-check.log` et `/tmp/mca313-teardown-1.log`) : cluster, contexte, jetons Woodpecker et SonarQube, fichier de clé de MCA enlevés ; 21 images de MCA supprimées (`--purge-images`) ; essai à blanc à EXIT=0 sans rien modifier ; « Ce qui reste » avec une commande par élément. Lignes de `/etc/hosts` : sans terminal, la désinstallation s'arrête sur « SAUF /etc/hosts » et donne la commande ; après le geste de l'utilisateur, plus aucune ligne (entrée de 12:15). La confirmation en tapant le nom du cluster a été donnée par `CONFIRM_DESTROY` (sans terminal) ; au clavier, elle n'est prouvée que par `code/tests/test_confirmations_destruction.sh`.
- Légitimité : oui (deux commandes en tout, installer et désinstaller ; la console propose « Désinstaller la plateforme »).

#### 2. Question
Peut-on la cocher sur ces preuves ?

#### 3. Options
**12.1 — La cocher**
- *Pour l'administrateur* : rien ne change ; la promesse est tenue.
- *Coût et réversibilité* : nul ; réversible.

**12.2 — Attendre une preuve réelle de la confirmation au clavier**, par exemple la désinstallation par la console (question 14, option 14.3) ou celle d'MCA-328
- *Coût et réversibilité* : vient avec 14.3 ou MCA-328 ; réversible.

#### 4. Si l'utilisateur ne décide pas
Voir l'en-tête du §17.

#### 5. Recommandation
**12.1** ; avec 14.3, la confirmation au clavier sera prouvée en plus.

#### 6. Tâches bloquées et tâches qui peuvent avancer
Bloquée : la coche. Peut avancer : tout le reste.

### Question 13 — La case « la désinstallation n'enlève rien de ce qui sert à réinstaller » (6e case ouverte)

#### 1. Situation actuelle
- Elle demande : téléchargements, cache d'images, console et son Python gardés ; « tout effacer » (`bin/reset_mca.sh all`) n'est pas dans cette issue (MCA-337) et y reste refusé ; après la désinstallation, l'essai à blanc dit que la plateforme manque et `status` dit « aucun cluster ».
- Prouvé en réel (entrée de 12:15, et le 01/11 à 18:54) : `.local/downloads/`, `.local/offline-images/` et `.local/venv-console/` gardés (« Gardé exprès pour réinstaller ») ; réinstallation sans rien retélécharger ; `status` → « aucun cluster » (12:15) ; `--check` après la désinstallation : « 9/13 à 13/13 à faire » (12:15 et 18:54). `reset all` refusé : tests du lot L3, et interdit d'`AGENTS.md` §2.

#### 2. Question
Peut-on la cocher sur ces preuves ?

#### 3. Options
**13.1 — La cocher**
- *Pour l'administrateur* : rien ne change ; une réinstallation ne retélécharge rien.
- *Coût et réversibilité* : nul ; réversible.

**13.2 — La garder ouverte** jusqu'à une nouvelle désinstallation (MCA-328) pour relever `status` le même jour
- *Coût et réversibilité* : attend MCA-328 ; réversible.

#### 4. Si l'utilisateur ne décide pas
Voir l'en-tête du §17.

#### 5. Recommandation
**13.1**.

#### 6. Tâches bloquées et tâches qui peuvent avancer
Bloquée : la coche. Peut avancer : tout le reste.

### Question 14 — La case « la console propose Installer, Désinstaller, Remettre les tests à zéro, Reconstruire » (7e case ouverte)

#### 1. Situation actuelle
- Elle demande : la console propose « Installer la plateforme » quand il n'y a aucun cluster, « Désinstaller la plateforme » quand une installation existe, « Remettre les tests à zéro » à l'accueil, « Reconstruire le cluster (images gardées) » seulement dans « Toutes les commandes » ; chaque entrée lance la commande correspondante.
- Fait : `code/mca/console/plateforme.py` (« Installer » seulement sans cluster ; « Désinstaller » quand une installation existe ; la console n'ajoute aucune question, le script pose la sienne) ; catalogue `code/mca/console/commandes.toml` (`bin/setup_mca.sh`, saisie possible au clavier). Tests : `code/tests/test_console_plateforme.py` (entrées et libellés selon l'état) et `code/tests/test_console_ui.py` (écrans : « Installer » et « Désinstaller » lancés puis annulés, le script pose sa question).
- Jamais fait en réel : une installation ou une désinstallation **lancée depuis la console**. Les deux de ce jour l'ont été par les commandes.
- Légitimité : c'est **l'objectif lui-même** (« installer une plate-forme via la console »).

#### 2. Question
Comment prouver que l'on installe réellement depuis la console ?

#### 3. Options
**14.1 — La cocher sur les tests d'écran**
- *Ce qui se passe* : aucun geste ; l'objectif n'est prouvé que par des écrans simulés.
- *Pour l'administrateur* : la première installation réelle par la console se fera sur l'autre Mac, sans filet.
- *Coût et réversibilité* : nul ; réversible.

**14.2 — La prouver par la réinstallation d'MCA-328, faite depuis la console d'`[ancien dossier]`**
- *Ce qui se passe* : MCA-328 désinstalle la plateforme de la preuve puis la réinstalle depuis `[ancien dossier]` ; si cette réinstallation passe par « Installer la plateforme » de la console, elle prouve la case. MCA-313 reste ouverte jusqu'à MCA-328, qui attend votre accord.
- *Pour l'administrateur* : un seul cycle pour deux issues ; les gestes : mot de passe du Mac (`/etc/hosts`), jeton Woodpecker, dans la console.
- *Coût et réversibilité* : le temps d'MCA-328 (≈ 15 min de machine, hors gestes) ; réversible.

**14.3 — La prouver tout de suite, dans MCA-313 : désinstaller puis réinstaller depuis la console d'`mca_test/mca`**
- *Ce qui se passe* : « Désinstaller la plateforme » (confirmation au clavier : taper le nom du cluster), puis « Installer la plateforme », jusqu'au verdict VERT ; la plateforme reste installée et en Pause à la fin. La désinstallation finale reste à MCA-328.
- *Pour l'administrateur* : ≈ 15 min de machine ; trois gestes : la confirmation, le mot de passe du Mac (`/etc/hosts`), le jeton Woodpecker. Prouve aussi la confirmation au clavier (question 12).
- *Pour les applications dans la chaîne* : la plateforme de test est indisponible le temps du cycle ; rien en production réelle.
- *Coût et réversibilité* : ≈ 30 min avec les gestes ; réversible (la plateforme est réinstallée).

#### 4. Si l'utilisateur ne décide pas
Voir l'en-tête du §17 ; l'objectif reste non prouvé en réel.

#### 5. Recommandation
**14.3** : c'est l'objectif d'MCA-313, il mérite une preuve réelle, et elle peut se faire maintenant sans attendre MCA-328 ; 14.2 si vous préférez un seul cycle.

#### 6. Tâches bloquées et tâches qui peuvent avancer
Bloquées : la coche, et la preuve réelle (14.2 : attend MCA-328 ; 14.3 : attend votre accord pour ce cycle). Peut avancer : tout le reste.

*Détails techniques pour l'agent* : 14.3 : depuis `mca_test/mca`, `bin/console_mca.sh` ; entrée « Désinstaller la plateforme » (`bin/teardown_mca.sh --purge-images` lancé par la console), geste `--update-hosts` si demandé ; puis « Installer la plateforme » ; relever le compte rendu, `status`, `--verify` ; journal de la console sous `/tmp/mca-console/`.

### Question 15 — La case « défauts de la preuve L7 corrigés avec leurs tests » (8e case ouverte)

#### 1. Situation actuelle
- Elle demande : le Day-0 ne s'arrête plus sans message sous le bash 3.2 de macOS (plus aucun `command curl`) ; l'étape « Moteur » exige le noyau de `container` et Rosetta 2 quand le builder l'exige (installé s'il manque) ; le Day-0 ne tente plus de démarrer un cluster que `kiac` ne connaît pas.
- Fait, commits et tests : `e080aac` (D4), `a42bca4` (D3), `f161967` (D1), `6dcd586` (D2), tous dans `bin/check_all.sh`. Prouvé en réel le 01/11 : le Day-0 est allé au bout sous bash 3.2 (aucun arrêt muet) ; l'étape « Moteur » n'a été prête qu'avec son noyau ; après la désinstallation, le Day-0 a créé le cluster au lieu de tenter d'en démarrer un inconnu. Jamais en réel : l'installation de Rosetta 2 (déjà présente).

#### 2. Question
Peut-on la cocher ?

#### 3. Options
**15.1 — La cocher** (Rosetta 2 : prouvée par les tests)
- *Pour l'administrateur* : rien ne change.
- *Coût et réversibilité* : nul ; réversible.

**15.2 — Attendre une preuve réelle de l'installation de Rosetta 2** (un Mac qui ne l'a pas)
- *Coût et réversibilité* : une autre machine ; réversible.

#### 4. Si l'utilisateur ne décide pas
Voir l'en-tête du §17.

#### 5. Recommandation
**15.1**.

#### 6. Tâches bloquées et tâches qui peuvent avancer
Bloquée : la coche. Peut avancer : tout le reste.

### Question 16 — La case « documents et règles de `design.md` §9 à jour ; case d'MCA-149 gardée ouverte » (9e case ouverte)

#### 1. Situation actuelle
- Elle demande : `installation.md`, `all-commands.md` et les autres documents et règles de `design.md` §9 à jour (neuf lignes, une quinzaine de fichiers), et la case d'MCA-149 sur `reset_mca.sh all` gardée ouverte, avec une entrée dans son fil.
- MCA-149 : fait et vérifié (entrée de 10:48 : case ouverte, entrées 15:18, 21:35 et 10:37 dans son fil). Documents : mis à jour commit par commit (skill `doc-check`), dont, ce jour, les prérequis du Mac ; mais aucune relecture finale de la liste du §9 contre le code n'est notée.

#### 2. Question
Que faut-il pour la cocher ?

#### 3. Options
**16.1 — Une relecture finale par l'IA, puis la coche** : chaque fichier du §9 relu contre le code et les décisions ; ce qui est faux corrigé (documentation seule, contrôle des règles ; contrôle complet si l'un des quatre fichiers lus par le code change) ; constats notés au fil.
- *Pour l'administrateur* : des manuels exacts pour l'installation sur l'autre Mac.
- *Coût et réversibilité* : ≈ 1 h de lecture ; réversible.

**16.2 — La cocher sur les mises à jour déjà faites**, sans relecture finale
- *Pour l'administrateur* : risque d'un passage resté faux.
- *Coût et réversibilité* : nul ; réversible.

#### 4. Si l'utilisateur ne décide pas
Voir l'en-tête du §17.

#### 5. Recommandation
**16.1**.

#### 6. Tâches bloquées et tâches qui peuvent avancer
Bloquées : la relecture et la coche. Peut avancer : tout le reste.

### Question 17 — La case « `main` fusionné dans la branche avant la reprise de la preuve » (10e case ouverte)

#### 1. Situation actuelle
- Elle demande : `main` fusionné **dans** la branche avant la reprise de la preuve (décision 1.1 de la revue du 01/11/2026), contrôle complet vert après la fusion.
- Fait : accord de l'utilisateur le 01/11 à 08:05 (*« 1. ok avec ta recommendation »*, option 1.1 : « fusionner `origin/main` dans la branche avant la reprise de la preuve ») ; fusion à 10:42 (commit `dd386e4`, parents `3b72291` et `f59dd0a`) ; contrôle complet vert juste après (entrées de 10:42 et 10:48 : `Ran 1183 tests`, `Ran 292 tests`, « TOUS LES CONTRÔLES SONT VERTS »). La case n'a simplement pas été cochée. Depuis, `main` a un commit de plus (`5a960e3`, MCA-342, fichiers de suivi), qui ne concerne pas la preuve.
- À ne pas confondre : la fusion de la branche **dans** `main` n'est pas faite et n'est pas une case ; elle se propose à la fin, sur accord.

#### 2. Question
Peut-on la cocher ?

#### 3. Options
**17.1 — La cocher sur ces preuves**
- *Pour l'administrateur* : rien ne change.
- *Coût et réversibilité* : nul ; réversible.

**17.2 — Refaire d'abord une fusion de `main` (le commit d'MCA-342), puis cocher** : non exigé par la case ; une fusion demande votre accord explicite.
- *Coût et réversibilité* : quelques minutes et un contrôle complet ; une fusion se défait mal.

#### 4. Si l'utilisateur ne décide pas
Voir l'en-tête du §17.

#### 5. Recommandation
**17.1**.

#### 6. Tâches bloquées et tâches qui peuvent avancer
Bloquée : la coche. Peut avancer : tout le reste.
