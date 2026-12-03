# Où obtenir chaque logiciel, comment vérifier qu'il est authentique, et un seul dossier pour tout installer sans Internet : recherche

> **Portée pour la première version** (décisions du 31/10/2026, MCA-313 `design.md`) : les outils viennent de Homebrew (décision 44.1) ; les adresses et empreintes des petits outils (§3.3), le noyau de `container` depuis un fichier (§3.4) et le Python autonome (§3.6) ne servent donc pas à la première version ; ils restent ici pour les versions fixées (MCA-310) et l'installation sans Internet (MCA-72). Le jeton Woodpecker sans navigateur (§3.7) est MCA-316.


Recherche du 31/10/2026, en lecture seule (API publiques de GitHub et de Hugging Face, signature de l'application installée). Elle répond aux remarques de l'utilisateur : *« on pourrait aussi avoir un dossier /installation à la racine du projet avec ce qui est compliqué d'avoir par homebrew ... ce serait peut-être plus simple. À ma connaissance jundot sur github est bien l'auteur du projet. »* et *« ça serait pas mal aussi même si ça serait un gros dossier à ne pas versionner évidemment, d'étudier la possibilité d'avoir un seul gros dossier avec tout ce qu'il faut pour qu'il n'y ait pas besoin d'Internet et donc pas besoin de télécharger pour installer toute la plate-forme. »*

---

## 1. Les sources officielles, une par logiciel

| Logiciel | Source officielle | Version constatée | Comment vérifier l'authenticité |
|---|---|---|---|
| oMLX (application) | versions publiées de `github.com/jundot/omlx` : `oMLX-<version>-macos15-sequoia.dmg` et `oMLX-<version>-macos26-27.dmg` (≈ 0,8 Go) | 0.7.2 installée ici ; la dernière publiée est `v0.7.3rc1` | empreinte SHA-256 publiée par GitHub pour chaque fichier (`sha256:…`) ; et, une fois installée, signature d'Apple : `spctl -a -vv` → « Notarized Developer ID », `Developer ID Application: Heejun Kim (PSK5Q5T46L)` ; on fixe l'identifiant d'équipe `PSK5Q5T46L` |
| Modèle d'IA `Qwen3.5-9B-MLX-4bit` | dépôt Hugging Face `mlx-community/Qwen3.5-9B-MLX-4bit`, public (pas d'accès restreint) ; c'est bien celui installé ici (`~/.omlx/models/mlx-community/Qwen3.5-9B-MLX-4bit`, `base_model: Qwen/Qwen3.5-9B`) | état du dépôt `938d8919941c…`, 13 fichiers, ≈ 5,7 Go | on fixe l'état du dépôt (`938d891…`) ; Hugging Face publie l'empreinte SHA-256 des 3 gros fichiers ; chaque fichier se télécharge par une simple adresse (`https://huggingface.co/mlx-community/Qwen3.5-9B-MLX-4bit/resolve/<état>/<fichier>`), sans outil à installer |
| `container` (Apple) | versions publiées de `github.com/apple/container` : `container-<version>-installer-signed.pkg` | 1.6.1 publiée ; 1.5.0 installée ici (Homebrew) | paquet signé par Apple (`pkgutil --check-signature`) ; son installation demande le mot de passe du Mac |
| `kiac` | versions publiées de `github.com/saiyam1814/kiac` : `kiac_<version>_darwin_arm64.tar.gz` | 0.9.0 (la même qu'ici) | fichier `checksums.txt` publié avec chaque version |
| `helm`, `crane`, `shellcheck`, `kubectl` | versions publiées de leurs projets (archives par système) | 4.3.1, 0.22.1, 0.11.0, 1.37.1 ici | empreintes publiées par chaque projet (*à relever au plan*) |
| `jq`, `curl`, `git`, `ruby`, `openssl`, `tar`, `shasum`, `base64` | fournis par macOS (et par les outils de développement d'Apple pour `git`) | — | — |
| Python récent (tests, préflight) | *à étudier au plan* : paquet de python.org, ou Homebrew | 3.15 ici, 3.9.6 sur le Mac Studio | signature du paquet python.org |

**Point d'attention** : les versions de test d'oMLX (`rc`, `dev`) ne sont pas marquées « préversion » sur GitHub ; la « dernière version » donnée par GitHub est donc `v0.7.3rc1`. Il faut **fixer la version** dans le dépôt (par exemple 0.7.2), jamais prendre « la dernière ».

---

## 2. Un seul dossier pour tout installer sans Internet

**Où le mettre.** `PROJECT_RULES.md` §3 : la racine est une liste fermée, et tout ce qui n'est pas versionné va dans `.local/<nature>/`, comme déjà `.local/offline-images/`. Le dossier proposé par l'utilisateur deviendrait donc `.local/install-kit/` (nom à fixer au plan), et sa **liste** (adresse, version, empreinte de chaque fichier) serait versionnée dans `config/`. C'est le même principe que le cache d'images d'aujourd'hui : `images.txt` et `versions.lock` décrivent, `.local/offline-images/` contient.

**Ce qu'il contiendrait et sa taille** :

| Contenu | Taille |
|---|---|
| Logiciels du Mac (`container`, `kiac`, `helm`, `crane`, `shellcheck`, `kubectl`, Python) | ≈ 0,3 Go (*à mesurer*) |
| Application oMLX | ≈ 0,8 Go |
| Modèle d'IA | ≈ 5,7 Go |
| Environnement de la console (paquets Python à empreinte fixée de `config/requirements-console.txt`) | quelques Mo |
| Cache d'images de la plateforme (existant, `.local/offline-images/`) | ≈ 5,6 Go |
| **Total** | **≈ 12 à 13 Go** |

**Comment il se remplit et voyage.** Une commande télécharge tout une fois, sur un Mac qui a Internet, et vérifie chaque empreinte ; on copie ensuite le dossier sur l'autre Mac (disque, réseau local), comme pour le cache d'images (décision 15.1 d'MCA-310). L'installation ne lit plus que ce dossier.

**Ce qui empêche encore une installation sans aucun accès à Internet** (déjà étudié dans MCA-72, « Installation et fonctionnement entièrement hors ligne ») :
- `kiac create cluster` tire **toujours** l'image de nœud `rancher/k3s` en ligne, même quand elle est déjà sur le Mac (constat du 13/10/2026) ;
- les graphiques Helm d'Argo CD, Woodpecker et SonarQube sont lus sur Internet, au Day-0 et par Argo CD.

**Ce qui restera toujours en ligne, par nature** : le fonctionnement de la plateforme, pas son installation : Renovate (registres), la porte de failles OSV (base en ligne), `npm` pour les pipelines. Une installation sans Internet donne donc une plateforme installée et vérifiée, mais pas une plateforme qui travaille sans Internet.

**Conséquence sur la question 25** : avec un tel dossier, chaque logiciel vient d'une adresse et d'une version fixées dans le dépôt ; tous les Mac ont alors **exactement les mêmes versions**, ce que Homebrew ne permet pas facilement (option 25.3, jugée lourde tant qu'on passait par Homebrew). Homebrew n'est plus nécessaire.

---

## Sources

- API de GitHub, versions publiées : `api.github.com/repos/jundot/omlx/releases`, `…/apple/container/releases/latest`, `…/saiyam1814/kiac/releases/latest` (noms des fichiers, empreintes `sha256:` publiées pour oMLX).
- API de Hugging Face : `huggingface.co/api/models/mlx-community/Qwen3.5-9B-MLX-4bit` (`?blobs=true` pour les empreintes des gros fichiers).
- Signature de l'application installée : `codesign -dv /Applications/oMLX.app`, `spctl -a -vv /Applications/oMLX.app`.
- [README d'oMLX](https://github.com/jundot/omlx).
- MCA-72, `issue.md` : dépendances réseau de l'installation (image de nœud de `kiac`, graphiques Helm).

---

## 3. Suite de la recherche (31/10/2026) : points « à vérifier » avant le plan

Lecture seule : code source publié des projets à la version visée, API publiques de GitHub, aides des commandes installées sur le MacBook Pro. Aucun fichier de réglages local d'oMLX n'a été lu (il contient la clé).

### 3.1 oMLX : régler la clé et l'adresse d'écoute sans le tableau de bord

| Constat (oMLX 0.7.2) | Source |
|---|---|
| L'application et la ligne de commande partagent **un seul fichier de réglages** : `<base>/settings.json`, la base étant `OMLX_BASE_PATH`, sinon le chemin écrit dans `~/Library/Application Support/oMLX/base-path`, sinon `~/.omlx` | `omlx/settings.py` (`resolve_default_base_path`, `DEFAULT_BASE_PATH`, `BASE_PATH_BOOTSTRAP_FILE`) ; `apps/omlx-mac/Sources/Config/AppConfig.swift` (« single source of truth ») |
| L'adresse d'écoute est `server.host` (défaut `127.0.0.1`, plusieurs adresses possibles séparées par des virgules), le port `server.port` (8000), le démarrage automatique `server.auto_start_on_launch` (vrai par défaut) | `omlx/settings.py` (`ServerSettings`) |
| La clé est `auth.api_key` (au moins 4 caractères ASCII, sans espace) ; elle sert aussi de mot de passe du tableau de bord ; le fichier est écrit en mode `0600` | `omlx/settings.py` (`AuthSettings`, `_save_data`) ; `Welcome/WelcomeWindow.swift` (`validateApiKey`) |
| Sans clé, une adresse autre que la boucle locale est **ramenée à `127.0.0.1`** au démarrage, avec un avertissement | `omlx/cli.py` ; `omlx/utils/network.py` (`network_auth_error`) |
| L'application lance le serveur par `python -m omlx.cli serve --base-path <base> --port <port>` ; `OMLX_HOST` et `OMLX_PORT` dans l'environnement priment sur le fichier | `Server/ServerProcess.swift` |
| L'**assistant de premier lancement** n'apparaît que si `settings.json` n'existe pas | `AppConfig.swift` (`hasExistingConfig`, « Used to gate the Welcome wizard ») |
| `omlx start` / `stop` / `restart` pilotent le serveur de l'application (et la lancent si besoin) ; outil dans `/Applications/oMLX.app/Contents/MacOS/omlx-cli` | `omlx/cli.py` (`lifecycle_command`) |
| L'application **cherche elle-même ses mises à jour** (canal stable, vérification automatique activée par défaut) et propose de les installer par une fenêtre ; réglages dans `~/Library/Application Support/oMLX/update-prefs.json` | `Updater/UpdateController.swift` |
| L'application n'écrit que dans `~/.omlx/bin` ; elle ne modifie les fichiers du shell (`.zshrc`…) qu'après une question | `Config/ShellEnvWriter.swift` |
| Aucune procédure officielle de désinstallation : l'application est un `.app` à mettre à la corbeille ; ses données sont dans `~/.omlx` et `~/Library/Application Support/oMLX` | README ; arborescence du dépôt (aucun script de désinstallation) |

**Conséquence** : la commande d'installation peut tout régler **sans tableau de bord ni fenêtre** : écrire `~/.omlx/settings.json` (adresse d'écoute, port, clé générée pour ce Mac) **avant** le premier lancement, ce qui évite aussi l'assistant, copier le modèle dans `~/.omlx/models/`, puis `omlx start` et `code/mca/workers/llm_preflight.py`. La clé existe alors en deux copies sur le Mac : `settings.json` (lu par oMLX) et `~/.omlx/api_key` (lu par MCA, `config/mca.env`), toutes deux en `0600`.

**Adresse d'écoute** : `192.168.64.1` n'existe sur le Mac que lorsque le réseau de `container` est démarré ; un oMLX qui démarre à l'ouverture de session avant lui ne pourrait pas s'y attacher. Le MacBook Pro écoute aujourd'hui sur `0.0.0.0` (`docs/manuals/administrator/installation.md`, « Routage réseau d'oMLX »), donc sur tous les réseaux du Mac, protégé par la clé (question 40).

### 3.2 oMLX : version à figer

| Version | Date | Nature |
|---|---|---|
| `v0.7.3rc1`, `v0.7.3.dev2`, `v0.7.3.dev1` | 24 au 27/10/2026 | versions de test, **non marquées « préversion »** sur GitHub |
| **`v0.7.2`** | 21/10/2026 | **dernière version stable** ; celle du MacBook Pro |

Fichiers de `v0.7.2` : `oMLX-0.7.2-macos26-27.dmg` (875 184 568 octets, `sha256:0ceddaf7a8901d440bc88acb3e033b294ad4d1b45b57d02fb73833c839d270b9`) et `oMLX-0.7.2-macos15-sequoia.dmg` (837 764 819 octets, `sha256:86e50d13ecbdf8531a5e39684619b0b0a609ec06e1c1fab866daa74e0e47b32e`). L'application elle-même suit la même règle : son canal stable écarte tout nom contenant `rc` ou `dev`, sans se fier au drapeau de GitHub (`Updater/ReleasesChecker.swift`). La commande doit donc **fixer `v0.7.2`** et choisir le fichier selon la version de macOS : `container` n'est pris en charge que sur macOS 26 (§3.4), c'est donc le fichier `macos26-27`.

### 3.3 Outils en ligne de commande : adresses officielles et empreintes (puce Apple)

| Outil | Version | Adresse officielle | Empreinte SHA-256 | Taille |
|---|---|---|---|---|
| `kiac` | 0.9.0 | `https://github.com/saiyam1814/kiac/releases/download/v0.9.0/kiac_0.9.0_darwin_arm64.tar.gz` | `57f641404217984ec792883fe1ec24a013185b0d4e98599dbdc85b2b0b8edf22` (aussi dans `checksums.txt`) | 20,9 Mo |
| `helm` | 4.3.1 | `https://get.helm.sh/helm-v4.3.1-darwin-arm64.tar.gz` | `6b4e61c8cd27d99e5a801e63ff25dd5c70b36875c2cd659d3e9ce6b76fc23198` (fichier `.sha256sum` publié à côté) | 18,8 Mo |
| `kubectl` | 1.37.1 | `https://dl.k8s.io/release/v1.37.1/bin/darwin/arm64/kubectl` | `fd65982c97ddad3106754b69ffa196d0e543aa591930ae52aed1adfb92f8c77f` (fichier `.sha256` publié à côté) | 59,6 Mo |
| `crane` | 0.22.1 | `https://github.com/google/go-containerregistry/releases/download/v0.22.1/go-containerregistry_Darwin_arm64.tar.gz` | `2231fc8df8806d20d680ff1225db44e095a55dd6ac1ae8eced4faf4b278b78fb` (aussi dans `checksums.txt`) | 15,4 Mo |
| `shellcheck` | 0.11.0 | `https://github.com/koalaman/shellcheck/releases/download/v0.11.0/shellcheck-v0.11.0.darwin.aarch64.tar.gz` | `339b930feb1ea764467013cc1f72d09cd6b869ebf1013296ba9055ab2ffbd26f` | 11,4 Mo |
| `container` | 1.6.1 | `https://github.com/apple/container/releases/download/1.6.1/container-1.6.1-installer-signed.pkg` | `cd47846819f06478d067060efe21e516b562ac0a9af8eecad6d5fea0b556b200` | 156 Mo |

Les versions sont celles du MacBook Pro, sauf `container` : 1.5.0 y est installé par Homebrew ; 1.6.1 est la dernière (23/10/2026), et 1.5.0 reste publiée (`sha256:a24808cb202318fa1c3bbee0c6c6887fe1225fe899d7b687a0ddd939bd6573f8`). Fournis par macOS 26 et les outils de développement d'Apple (déjà là, puisque `git clone` les exige) : `jq` 1.7.1, `curl`, `git`, `ruby` 2.6, `openssl`, `shasum`, `tar`, `base64`, `unzip`, `hdiutil`, et `installer`, `pkgutil`, `spctl` dans `/usr/sbin` (relevé sur le MacBook Pro, macOS 26.7.2).

### 3.4 `container` : installation, noyau depuis un fichier local, désinstallation

- **macOS 26 obligatoire** : *« `container` is supported on macOS 26 … We do not support older versions of macOS »* (README d'`apple/container`).
- **Installation** : paquet signé, à installer dans `/usr/local` avec le mot de passe du Mac. En Terminal : `sudo installer -pkg <paquet> -target /`, après `pkgutil --check-signature <paquet>`.
- **Noyau** : `container system start` demande s'il faut télécharger le noyau recommandé, sauf avec `--enable-kernel-install` ou `--disable-kernel-install`. Le noyau recommandé de la 1.6.1 est `kata-static-3.32.0-arm64.tar.zst` (697 Mo, `https://github.com/kata-containers/kata-containers/releases/download/3.32.0/kata-static-3.32.0-arm64.tar.zst`, `sha256:8736c054d9223974735394f822000823baef509e1c33405ec798240fa9b6e4b5`), fichier interne `opt/kata/share/kata-containers/vmlinux-6.18.35-197-debug` (`Sources/ContainerPersistence/ContainerSystemConfig.swift`, `KernelConfig`). Depuis le kit : `container system kernel set --tar <fichier du kit> --binary <fichier interne>` (`--digest` n'est exigé que pour une adresse distante ; l'empreinte est vérifiée par la commande avant). Le noyau change avec la version de `container` : il fait partie de la ligne de `container` dans la liste du kit.
- **Désinstallation officielle** : `/usr/local/bin/uninstall-container.sh -d` (enlève aussi les données : images, machines) ou `-k` (les garde) ; mot de passe du Mac.

### 3.5 `kiac` : suppression du cluster et données

`kiac delete cluster --name <nom>` supprime le cluster **et ses entrées du kubeconfig** ; `kiac doctor` vérifie que le Mac peut faire tourner des clusters (utile à l'essai à blanc). `~/.kiac/` garde un téléchargement de `kiac` (`cni-plugins-linux-arm64-v1.7.1.tgz`) : il sert à chaque création de cluster.

### 3.6 Un Python récent sans mot de passe

Le Mac Studio n'a que le Python 3.9.6 des outils d'Apple ; le manuel exige 3.12 ou plus (`installation.md`, prérequis). Deux sources :

| Source | Ce qu'elle pose | Mot de passe | Désinstallation |
|---|---|---|---|
| **Python autonome** de `astral-sh/python-build-standalone` (celui qu'utilise l'outil `uv`), version `20261026` : `cpython-3.13.18+20261026-aarch64-apple-darwin-install_only.tar.gz` (25,4 Mo, `sha256:e5af2fde6a937a0e0c795a0c595c4efb70578d57463a2657c819992b9b9acbac`), aussi 3.12.16 et 3.14.10, fichier `SHA256SUMS` publié | une archive à décompresser dans le projet (`.local/tools/`, décision 34.1) | non | effacer le dossier |
| Paquet de **python.org** | `/Library/Frameworks/Python.framework` et des liens dans `/usr/local/bin` | oui | à la main (aucun désinstalleur) |

La console s'installe déjà par `pip --require-hashes --only-binary :all:` (`bin/console_mca.sh`, `config/requirements-console.txt`) : ses paquets peuvent être mis dans le kit sous forme de fichiers à empreinte fixée (question 37).

### 3.7 Jeton Woodpecker sans navigateur

| Constat | Source |
|---|---|
| Woodpecker 3.17.0 (version de la plateforme) donne le jeton personnel par `POST /api/user/token` ; il est signé avec une valeur propre à l'utilisateur, donc le même tant qu'on ne le réinitialise pas (`DELETE /api/user/token`) | `server/api/user.go` (`PostToken`, `DeleteToken`), `server/router/api.go` |
| Cet appel exige une **session** : le cookie `user_sess`, posé à la fin de la connexion OAuth2 par Forgejo, et l'en-tête `X-CSRF-TOKEN`, que la page `web-config.js` donne (`window.WOODPECKER_CSRF`) | `server/api/login.go`, `server/router/middleware/session/user.go`, `shared/token/token.go`, `server/web/config.go` |
| L'utilisateur n'existe dans Woodpecker qu'**après sa première connexion OAuth2** : aucune autre voie ne le crée | `server/api/login.go` (`HandleAuth`) |
| Forgejo 16 affiche la page « Autoriser l'application » à la première connexion ; ensuite, pour une application confidentielle déjà autorisée, il redirige sans rien demander. L'API de Forgejo n'a aucune option pour sauter cette page | `routers/web/auth/oauth.go` (`AuthorizeOAuth`, « Redirect if user already granted access and the application is confidential ») ; `modules/structs/user_app.go` (`CreateOAuth2ApplicationOptions`) |

**Conséquence** : sans navigateur, une commande peut **jouer elle-même la connexion** avec le compte `ci-admin`, dont la plateforme connaît le mot de passe : formulaire de connexion de Forgejo, page d'autorisation, retour vers Woodpecker, puis `POST /api/user/token`. C'est environ six requêtes HTTP, sans outil nouveau. Ce sont des formulaires web et non une API stable, mais les versions de Forgejo et de Woodpecker sont figées : un changement de version se verrait au premier essai, et le repli resterait le geste guidé d'aujourd'hui. Ce serait une commande qui crée elle-même une session et un jeton : question 36, au regard de la règle d'`AGENTS.md` §2 (*« Ne jamais créer de jeton ou de session … à la place de l'utilisateur »*). **Geste guidé le plus court si l'on garde le navigateur** : la commande ouvre elle-même `http://woodpecker.local/authorize` (`open`), la personne se connecte à Forgejo et clique « Autoriser », puis la commande ouvre la page du jeton (`http://woodpecker.local/user/cli-and-api`). Il reste à copier le jeton ; la commande le lit dans le presse-papier.

### Sources de la suite

- oMLX 0.7.2 : `https://github.com/jundot/omlx/tree/v0.7.2`, fichiers `omlx/settings.py`, `omlx/cli.py`, `omlx/utils/network.py`, `apps/omlx-mac/Sources/Config/AppConfig.swift`, `…/Config/ShellEnvWriter.swift`, `…/Server/ServerProcess.swift`, `…/Updater/UpdateController.swift`, `…/Updater/ReleasesChecker.swift`, `…/Welcome/WelcomeWindow.swift` ; versions : `https://api.github.com/repos/jundot/omlx/releases`.
- `container` 1.6.1 : `https://github.com/apple/container` (README : macOS 26, installation, désinstallation), `docs/command-reference.md` (`container system kernel set`), `Sources/ContainerPersistence/ContainerSystemConfig.swift` ; `container system start --help` sur le MacBook Pro.
- `kiac` : `https://api.github.com/repos/saiyam1814/kiac/releases` ; `kiac --help`, `kiac delete cluster --help`.
- `helm` : `https://get.helm.sh/helm-v4.3.1-darwin-arm64.tar.gz.sha256sum` ; `kubectl` : `https://dl.k8s.io/release/v1.37.1/bin/darwin/arm64/kubectl.sha256` ; `crane` : `https://api.github.com/repos/google/go-containerregistry/releases/tags/v0.22.1` ; `shellcheck` : `https://api.github.com/repos/koalaman/shellcheck/releases/tags/v0.11.0`.
- Python : `https://api.github.com/repos/astral-sh/python-build-standalone/releases/latest`.
- Woodpecker 3.17.0 : `https://github.com/woodpecker-ci/woodpecker/tree/v3.17.0` (fichiers cités) ; Forgejo 16 : `https://codeberg.org/forgejo/forgejo/src/branch/v16.0/forgejo` (fichiers cités).

---

## 4. Compléments relevés avant le plan (31/10/2026)

Lecture seule : API publiques, requêtes d'en-tête (`curl -I`), code publié, aides des commandes du MacBook Pro.

### 4.1 Le modèle, fichier par fichier

Dépôt `mlx-community/Qwen3.5-9B-MLX-4bit`, public, sans accès restreint (`gated: false`) ; état fixé **`938d8919941c6e7efd3c7150eff7fe9d12afa631`** (modifié le 23/03/2026). Adresse de chaque fichier : `https://huggingface.co/mlx-community/Qwen3.5-9B-MLX-4bit/resolve/938d8919941c6e7efd3c7150eff7fe9d12afa631/<fichier>` ; elle répond sans compte (`HTTP 200` après redirection, en-tête `x-repo-commit` égal à l'état fixé ; pour les gros fichiers, `x-linked-etag` égal à l'empreinte SHA-256). Total : 5 977 074 591 octets. Les tailles sont identiques, fichier par fichier, à celles du modèle installé sur le MacBook Pro (`~/.omlx/models/mlx-community/Qwen3.5-9B-MLX-4bit/`).

| Fichier | Octets | Vérification |
|---|---|---|
| `.gitattributes` | 1 570 | identifiant git `52373fe24473b1aa44333d318f578ae6bf04b49b` |
| `README.md` | 1 954 | identifiant git `5d6f034671bacd78f078cbdce33e9d1218074b22` |
| `chat_template.jinja` | 7 756 | identifiant git `a585dec894e63da457d9440ec6aa7caa16d20860` |
| `config.json` | 3 331 | identifiant git `0435ae3f4b3c8b907f7359a2f8f7150d316f3435` |
| `model-00001-of-00002.safetensors` | 5 349 771 222 | SHA-256 `a68b87558c6ef43f74c2bd63ce7e9092ceddc3101f3def0030774bae5f42aadd` |
| `model-00002-of-00002.safetensors` | 600 449 850 | SHA-256 `b0a770bf8469c7f3f18756a0e0283f1c1174344a83e059a4e483f6af4907352d` |
| `model.safetensors.index.json` | 123 592 | identifiant git `d366fa524ccd8f4ed93a67c7857597dc56172b92` |
| `preprocessor_config.json` | 390 | identifiant git `2ea84a437d448ff71b08df68fdd949d5cc4ebb64` |
| `processor_config.json` | 1 300 | identifiant git `7ad6acdf4203f22b7b990e36ccc3a1fe38563d5e` |
| `tokenizer.json` | 19 989 343 | SHA-256 `87a7830d63fcf43bf241c3c5242e96e62dd3fdc29224ca26fed8ea333db72de4` |
| `tokenizer_config.json` | 1 139 | identifiant git `a068e2468cff426a9b105006e74e044030a6faf4` |
| `video_preprocessor_config.json` | 385 | identifiant git `3ba673a5ad7d4d13f54155ecd38b2a94a6dac8fe` |
| `vocab.json` | 6 722 759 | identifiant git `0aa0ce0658d60ac4a5d609f4eadb0e8e43514176` |

L'« identifiant git » d'un petit fichier se recalcule par `git hash-object <fichier>` (git est là dès le `git clone`). oMLX range un modèle sous `<dossier des modèles>/<organisation>/<modèle>` et l'expose sous le nom du dernier dossier (`omlx/model_discovery.py` : disposition « org/leaf ») : c'est bien `Qwen3.5-9B-MLX-4bit`, le nom de `config/mca.env`.

### 4.2 L'application oMLX

`https://github.com/jundot/omlx/releases/download/v0.7.2/oMLX-0.7.2-macos26-27.dmg` : `HTTP 200` sans compte, 875 184 568 octets, SHA-256 `0ceddaf7a8901d440bc88acb3e033b294ad4d1b45b57d02fb73833c839d270b9` (§3.2). `/Applications` appartient à `root:admin` en `drwxrwxr-x` : un utilisateur administrateur y copie l'application sans mot de passe. Version d'une application installée : `CFBundleShortVersionString` de `Contents/Info.plist`.

### 4.3 Homebrew

| Constat | Source |
|---|---|
| Installation sans question : `NONINTERACTIVE=1` ; dans ce mode, l'installeur appelle `sudo -n` et **échoue si le mot de passe n'a pas été donné juste avant** : il faut lancer `sudo -v` d'abord (une saisie du mot de passe), puis l'installeur | `install.sh` de `Homebrew/install` (`have_sudo_access`, branche `NONINTERACTIVE`) |
| L'installeur ne modifie pas `~/.zprofile` : il affiche la ligne à y ajouter, `eval "$(/opt/homebrew/bin/brew shellenv zsh)"` | `install.sh` (« Next steps », `shell_rcfile`) |
| Les outils de développement d'Apple, déjà là après `git clone`, ne sont pas réinstallés | `install.sh` |
| `brew bundle` est intégré à Homebrew (7.0.11 sur le MacBook Pro) | `brew bundle --help` |
| Noms : formules `container`, `kubernetes-cli`, `helm`, `crane`, `shellcheck`, `python` (aujourd'hui `python@3.15`, 3.15.2) ; `kiac` est une *cask* du dépôt `saiyam1814/tap` (`saiyam1814/tap/kiac`, 0.9.0), qui dépend de `kubernetes-cli` | `brew info` |

### 4.4 `container` et `kiac`

- `kiac` 0.9.0 demande *« apple/container 1.0.0+ (1.4.1 recommended; 1.2.0 is incompatible) »* (README, et avertissement de la *cask*). Le MacBook Pro tourne avec `container` 1.5.0 ; Homebrew installerait aujourd'hui 1.6.1, **jamais essayé avec `kiac`**. Les notes de version de 1.6.0 et 1.6.1 ne signalent aucun changement incompatible (aucune entrée marquée ⌨️ ou 👩‍💻). `kiac doctor` (lecture seule) sur le MacBook Pro : macOS 26.7.2, `container` 1.5.0, service démarré, `kubectl`, puce Apple : « all good ».
- `kiac get clusters` lit la liste des machines du moteur `container` (`pkg/cluster/status.go`, `m.rt.List("kiac-")`) : sans cluster, il répond « No kiac clusters found. » ; moteur arrêté, la commande échoue (code non nul).
- L'adresse `192.168.64.1` est celle de l'interface `bridge100`, présente sur le MacBook Pro pendant que les machines du cluster tournent (`ifconfig`). Qu'elle existe avant la première machine virtuelle n'a pas pu être vérifié sans arrêter le cluster : la conception ne s'y fie pas (oMLX est relancé une fois le cluster démarré, avant le préflight du Day-0).

### 4.5 Woodpecker : le geste guidé

La page du jeton est `http://woodpecker.local/user/cli-and-api` (route `user-cli-and-api`, `web/src/router.ts` de Woodpecker 3.17.0). Le Day-0 demande déjà le jeton quand il manque (`acquire_wp_token`) : saisie masquée, ou Entrée pour le lire dans le presse-papier (`pbpaste`).

### 4.6 macOS 27

macOS 27 est publié depuis le 14/09/2026 (annonce d'Apple rapportée par MacTech, 09/09/2026) : réinstaller un Mac aujourd'hui peut donc installer macOS 27 plutôt que 26.

### Sources des compléments

- `https://huggingface.co/api/models/mlx-community/Qwen3.5-9B-MLX-4bit?blobs=true` ; en-têtes des adresses `resolve/…` citées.
- `https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh`.
- `https://github.com/saiyam1814/kiac` (README de la version 0.9.0, `cmd/get.go`, `pkg/cluster/status.go`) ; `https://github.com/saiyam1814/homebrew-tap/blob/HEAD/Casks/kiac.rb`.
- `https://api.github.com/repos/apple/container/releases` (notes de 1.5.0, 1.6.0, 1.6.1).
- `https://github.com/woodpecker-ci/woodpecker/blob/v3.17.0/web/src/router.ts`.
- oMLX 0.7.2 : `omlx/model_discovery.py`.
- [MacTech, 09/09/2026](https://www.mactech.com/2026/09/09/macos-27-will-arrive-on-september-14-along-with-other-os-updates/amp/).

## 5. Relevés pour les décisions 55 à 57 (31/10/2026, Opus 5.5)

### 5.1 oMLX 0.7.2 : où sont les modèles, comment il les relit (code publié, tag `v0.7.2`)
- **Dossier de base** (`omlx/settings.py`, `resolve_default_base_path`) : variable `OMLX_BASE_PATH`, sinon le contenu du fichier `~/Library/Application Support/oMLX/base-path` (écrit par l'application quand l'utilisateur déplace ses données), sinon `~/.omlx`. Les réglages sont dans `<base>/settings.json`.
- **Dossiers de modèles** (`ModelSettings`) : section `model` de `settings.json`, liste `model_dirs` (l'ancien champ `model_dir` est relu par compatibilité) ; liste vide = `<base>/models`. Le premier dossier est celui où l'on range un nouveau modèle (`get_model_dir`).
- **Découverte** (`omlx/model_discovery.py`) : deux niveaux (`<dossier>/<organisation>/<modèle>/config.json`), le modèle est exposé sous le nom du dossier feuille (`Qwen3.5-9B-MLX-4bit`) ; **les dossiers dont le nom commence par un point sont ignorés** : une copie dans `.<nom>.copie.XXXXXX` puis un renommage est invisible à oMLX tant qu'elle n'est pas finie.
- **Relecture sans redémarrage** (`omlx/admin/routes.py`) : `POST /admin/api/reload` (« re-read model settings, re-discover models, preload pinned »), protégé par `require_admin` (`omlx/admin/auth.py`), qui accepte **la clé principale en `Authorization: Bearer`**. Un modèle ajouté est donc servi après cet appel, sans couper l'oMLX de l'utilisateur.
- **Clé** (`AuthSettings`) : `auth.api_key` (clé principale), `auth.sub_keys` (clés secondaires), `auth.skip_api_key_verification`, `auth.allow_unauthenticated_inference`.

### 5.2 Ce Mac Studio, tel qu'il est (lecture seule, aucune clé lue ni affichée)
- macOS 26.7.2, 451 Go libres ; Homebrew (`/opt/homebrew`) ; `container` 1.5.0, `kubernetes-cli` 1.37.1, `helm` 4.3.1, `crane` 0.22.1, `shellcheck` 0.11.0 (Homebrew) ; `kiac` v0.9.0 ; `python3` 3.15.0 (`/opt/homebrew/bin`) ; aucun cluster (`container list -a` vide).
- oMLX 0.7.2 dans `/Applications`, en service ; pas de fichier `base-path`, `OMLX_BASE_PATH` vide : base `~/.omlx` ; `~/.omlx/api_key` présent (sa concordance avec la clé d'oMLX n'est pas vérifiée : elle demande de lire la clé, ce que seul le script fera) ; `settings.json` : `model.model_dirs` = `/Volumes/WorkStudio_EXT2/OMLXModels` (disque externe), `server.host` = `::` (toutes les adresses du Mac, IPv4 compris), `server.port` = 8000, clé principale réglée, vérification de la clé active.
- **Le modèle de la plateforme n'est pas sur ce Mac** : le dossier de modèles contient `Jundot/` (2 modèles) et `mlx-community/` (3 modèles), aucun `Qwen3.5-9B-MLX-4bit` ; `~/.omlx/models/` est vide. Le nom n'apparaît que dans `~/.omlx/model_settings.json` (réglages par modèle, reste d'un ancien usage). Le constat d'MCA-317 (« connu d'oMLX mais rangé ailleurs ») est donc rectifié : le modèle manque, et l'installation devra le télécharger (≈ 5,7 Go) et le ranger dans `/Volumes/WorkStudio_EXT2/OMLXModels/mlx-community/`.

### 5.3 `kiac delete cluster` (code publié, tag `v0.9.0`)
- `pkg/cluster/cluster.go`, `Manager.Delete` : liste les nœuds dont le nom commence par `kiac-<cluster>-`, les supprime par `container rm -f <noms>` (`pkg/runtime/container.go`, `Remove`), puis retire les entrées du `kubeconfig`. Noms des nœuds : `kiac-<cluster>-control-plane` et `kiac-<cluster>-worker-<i>` (`ControlPlane`, `worker`).
- Sans `kiac`, la désinstallation peut donc faire la même chose avec `container` seul : `container list -a --format json`, noms **exacts** `kiac-<cluster>-control-plane` et `kiac-<cluster>-worker-<chiffres>` (le préfixe seul de `kiac` trouverait aussi `kiac-<cluster>-2-…`), `container rm -f`, puis nouvelle liste pour vérifier.

### Sources
`https://github.com/jundot/omlx/blob/v0.7.2/omlx/settings.py`, `…/omlx/model_discovery.py`, `…/omlx/admin/routes.py`, `…/omlx/admin/auth.py` ; `https://github.com/saiyam1814/kiac/blob/v0.9.0/pkg/cluster/cluster.go`, `…/pkg/runtime/container.go` ; commandes locales `jq` (section `model`, `server.host`, `server.port`, noms des clés de `auth` seulement), `ls`, `brew list --versions`, `kiac version`, `container list -a`.

## 6. Installation seule : oMLX déjà installé, oMLX absent (étude du 01/11/2026, corrigée le 01/11/2026 d'après `checkpoint.md`, lecture seule, rien d'exécuté)

**Cette version fait foi pour l'installation seule.** MCA-343 n'en garde qu'une copie ancienne (`research.md` §7 de sa branche `mca-343-cle-omlx-dette`), sans les corrections ci-dessous : elle sera reprise quand on traitera la dette (revue, m7). Demande de l'utilisateur : voir comment la clé arrive quand on installe seulement (sans désinstallation avant), dans les deux cas. Lignes relues le 01/11/2026 sur la branche `mca-313-setup` au commit `12a1da6` (ni `bin/setup_mca.sh` ni le Day-0 n'ont changé depuis `6dcd586`) ; code d'oMLX : tag `v0.7.2`, cloné seul dans `/tmp/mca313-checkpoint-sonnet-omlx`, lu sans rien exécuter. Corrigé d'après la revue : F3 (le contrôleur n'appelle pas oMLX), F6 et B1 (oMLX sans clé), F9 et B2 (fenêtre du premier lancement), F10 (`SKIP_LLM_PREFLIGHT=1`, le Day-0 continue après l'échec), I6 (gestes interactifs après « Installer ? »), m5 (contrôle local), chiffre de 6,9 Go. Contesté : un seul point de détail, l'endroit où s'arrête le cas « oMLX sans clé » (§6.1, A2).

### 6.1 Ce que fait aujourd'hui `bin/setup_mca.sh` sur un Mac sans `~/.omlx/api_key`
Ordre de l'installation : essai à blanc et tableau, question « Installer ? [o/N] » (`confirmer_installation`, l. 404-419, seul point où l'on peut répondre avant la longue partie), puis étapes 1 à 5 (Homebrew, outils, moteur, console, gros téléchargements), étape 6 (oMLX, sa clé, son modèle : `action_omlx`, l. 735), puis 7 à 13.

**Les gros téléchargements** (`config/downloads.txt`, 6,85 Go en tout : `.dmg` d'oMLX 0,88 Go, modèle 5,98 Go) ne sont pas tous dus à chaque fois : le `.dmg` n'est téléchargé que si l'application doit être installée ou remplacée (`telechargement_utile`, l. 222-224), le modèle que s'il manque à oMLX. « ≈ 6,9 Go » vaut donc pour un Mac sans oMLX ni modèle ; avec oMLX installé mais sans le modèle : ≈ 6,0 Go ; avec les deux : rien.

**Les gestes demandés après la question** ne sont pas « seulement le mot de passe du Mac et le jeton » : mot de passe du Mac pour installer Homebrew s'il manque (`sudo -v`, l. 435 : c'est le cas d'un Mac neuf) et pour `/etc/hosts` au Day-0 ; installation de Rosetta 2 (`softwareupdate`, l. 543 : demande peut-être le mot de passe, non vérifié) ; lancement d'oMLX (`omlx-cli start`, l. 638), où macOS peut afficher une fenêtre (voir §6.2, fait 2) ; jeton Woodpecker à l'étape 10. Après la question, tout n'est donc pas silencieux jusqu'à `/etc/hosts`.

Cas A, oMLX déjà installé (application dans `/Applications`, ou qui répond sur le port sans y être) :
- A1, ses réglages (`<base>/settings.json`) contiennent une clé principale (`auth.api_key`) : `omlx_assurer_cle` (l. 667-677) la copie dans `~/.omlx/api_key` avec `printf '%s\n'` (l. 674, saut de ligne final), après avoir renommé un éventuel ancien fichier en `api_key.avant-mca.<date>`. L'essai à blanc le dit : « clé de MCA absente ou refusée : la clé des réglages d'oMLX sera copiée dans … » (l. 266). Preuve en réel : la réinstallation du 01/11/2026 (journal, étape 6 : « la clé d'oMLX (de ses réglages) est écrite dans /Users/fire/.omlx/api_key »). Résultat : fichier de 33 octets. Le Day-0 le copie tel quel dans le Secret `omlx-credentials` (`--from-file`, `bin/mca-init-day0-kiac_mca.sh:1439-1441` : `kubectl create secret … --from-file=api-key=<fichier> --dry-run=client` d'un fichier `FAUXCLE\n` donne 8 octets, constaté par la revue) ; le préflight en pod échoue à l'étape 9. Il affiche « 1. GET /models -> 0 » puis « accès refusé ou injoignable (clé oMLX requise ?) » (`llm_preflight.py:131-135`) : les mêmes deux lignes pour un en-tête invalide et pour un port fermé, la cause reste invisible (revue : `Bearer FAUXCLE\n` donne `ValueError: Invalid header value`, reproduit avec une fausse clé).
- A2, ses réglages n'ont pas de clé. Ce que dit le code d'oMLX change la description faite d'abord : voir §6.2, fait 1. Ce que fait `bin/setup_mca.sh` : l'essai à blanc compte `omlx_cle_acceptee` (l. 193) pour vraie, puisque `omlx_cle_fichier` rend une chaîne vide quand le fichier n'existe pas, que l'appel part sans en-tête et que, d'après le code d'oMLX, un oMLX sans clé qui n'écoute que sur le Mac répond 200 : le tableau affiche « ✔ clé de MCA acceptée par oMLX » (l. 264) à tort, alors qu'aucun fichier de clé n'existe, et le cas n'est pas bloquant (`omlx_bloquants`, l. 275-294, ne vérifie que le port et le dossier de modèles). À l'étape 6, `omlx_assurer_cle` (l. 669) sort aussi sur « acceptée » sans rien écrire. `omlx_assurer_ecoute` (l. 678) ajoute l'adresse des machines virtuelles aux réglages et redémarre oMLX, qui la remet à `127.0.0.1` au démarrage faute de clé (§6.2, fait 1). Le `die` de la l. 671 (« mettez dans ~/.omlx/api_key la clé d'oMLX … ») n'est atteint que si oMLX refuse l'appel sans clé et n'a pas de clé dans ses réglages (écoute large, ou clé retirée sans que les réglages l'aient suivie). *Où cela s'arrête, d'après la lecture du code (non exécuté)* : l'étape 6 peut se terminer sans fichier de clé ; le Day-0 s'arrête alors à son contrôle de départ, `bin/mca-init-day0-kiac_mca.sh:506` (« OMLX_API_KEY_FILE … absent ou vide »), c'est-à-dire à l'étape 9, après l'étape 8 (cache d'images). La revue lit un arrêt à l'étape 6 sur le message général de reprise : je ne le retrouve pas dans `action_omlx`, et l'écart est à départager par un essai (second oMLX sans clé, sur accord). Dans les deux lectures, l'échec arrive tard, après des heures de travail, et rien ne demande de clé à l'utilisateur.

Cas B, oMLX absent (ni application, ni réponse sur le port) : `omlx_installer_auto` (l. 629-638) : port libre (sinon arrêt), copie de `oMLX.app` depuis le `.dmg` téléchargé (`hdiutil attach`, entrée standard coupée au cas où le `.dmg` afficherait une licence) dans un dossier caché de `/Applications` puis renommage, `omlx_reglages` (l. 601-615) écrit avant le premier lancement une clé générée par `openssl rand -hex 32 > ~/.omlx/api_key` (l. 607 : 65 octets, saut de ligne final) et `<base>/settings.json` (écoute `127.0.0.1,<adresse des VM>`, port, `auth.api_key` sans le saut de ligne : `rtrimstr("\n")`, droits 600 posés par `umask 077`), range le modèle, `omlx-cli start`, attend la réponse (`omlx-cli start` attend 60 s lui-même ; puis `attendre_omlx`, 120 s, l. 36 et 616). À la première erreur : `omlx_geste_guide` (l. 655-666) affiche quatre gestes à la main et rend un compte rendu ROUGE. Le fichier de clé généré contient lui aussi un saut de ligne : même échec à l'étape 9 que le cas A1, s'il passe l'étape 6 (§6.3).
- Annonce : `omlx_annonces` (l. 295-308), qui alimente la question « Installer ? », commence par `omlx_present || return 0` : quand oMLX est absent, la question ne dit rien d'oMLX. Seul le tableau écrit « bin/setup_mca.sh (installe oMLX 0.7.2, sa clé et son modèle) » (l. 364).

### 6.2 Trois faits du code d'oMLX 0.7.2 (tag `v0.7.2`, lus, non exécutés)
1. **Sans clé, oMLX accepte toute requête venue du Mac.** `omlx/server.py:383-386` : une clé absente est acceptée « seulement quand l'adresse d'écoute réglée est locale » ; sinon, 401 « API key required ». Et `omlx/cli.py:105-140` : au démarrage, si l'écoute contient une adresse non locale et qu'il n'y a pas de clé, oMLX **ramène l'écoute à `127.0.0.1` dans `settings.json`** et le dit (« The saved server address … was changed to 127.0.0.1 because API key authentication is required for access from other devices »). Conséquences : un oMLX sans clé ne peut pas servir les pods (qui arrivent par l'adresse des machines virtuelles) ; l'adresse ajoutée par MCA est défaite au redémarrage ; et l'essai « la clé de MCA est-elle acceptée ? » ne prouve rien, puisqu'il est vrai sans clé. Pour que les pods puissent parler à oMLX, **l'utilisateur doit donc créer une clé dans oMLX**, ce qui change son oMLX (réglages, et clé à renseigner dans ses autres outils) : décision à lui. Pour détecter le cas : `auth.api_key` vide dans les réglages, et/ou une requête avec une clé tirée au hasard qui rend 200 (la vérification est coupée).
2. **Une fenêtre bloque le premier lancement.** `apps/omlx-mac/Sources/App/AppDelegate.swift:175-181` : au lancement, avant `startControlServer()` (point de contact que `omlx start` attend), l'application règle son raccourci `omlx` ; si `~/.omlx/bin` n'est pas dans le `PATH` (cas d'un Mac neuf, `ShellEnvWriter.swift:113`), `handleCLISetupResult` (l. 202-222) affiche une fenêtre modale « Enable `omlx` in Terminal? » (`alert.runModal()`, l. 258) sauf si la préférence `suppressShellPathPrompt` est déjà écrite (`cli-path-prefs.json` dans `Application Support/oMLX`, `ShellEnvWriter.swift:125-131,244`). `omlx start` n'attend que 60 s par défaut (`omlx/cli.py:1162`). D'après le code, sur un Mac neuf, `omlx-cli start` échoue donc après 60 s tant que personne ne répond à la fenêtre. Les gestes guidés (`omlx_geste_guide`) disent alors « glissez oMLX dans Applications », où il est déjà. **Non vérifié en réel** : le lancement par `open -gj` (arrière-plan, caché) cache-t-il la fenêtre ? L'assistant de premier lancement, lui, n'apparaît que sans `settings.json` (`AppConfig.swift:270`, `AppDelegate.swift:187-198`) : l'écrire d'avance le contourne (§6.3), mais pas cette fenêtre.
3. **Droits du fichier de réglages, et clés secondaires.** Le serveur Python écrit `settings.json` en 0600 (`omlx/settings.py:1587`) ; l'application, quand elle l'écrit elle-même, n'en fixe aucun (`AppConfig.swift:358`, `Data.write(options: .atomic)`) : le 0600 n'est pas garanti après un enregistrement par l'application. Par ailleurs oMLX connaît des **clés secondaires** (`auth.sub_keys`) : valables pour l'inférence seulement, pas pour l'administration (`omlx/admin/auth.py:430-434`), créées et retirées par `POST` et `DELETE /admin/api/sub-keys` (`omlx/admin/routes.py:2078,2134`), qui exigent la clé principale (`Depends(require_admin)`). Pistes de l'étude : option 1.4 du `design.md` §15.

### 6.3 Faisabilité du cas B (oMLX absent) : prévue, codée, jamais éprouvée en réel, plus fragile qu'on ne l'avait écrit
- Étude du 31/10/2026 : §3.1 de ce document, d'après le code publié d'oMLX 0.7.2 : l'assistant de premier lancement n'apparaît que si `settings.json` n'existe pas, donc l'écrire avant le premier lancement le contourne ; l'adresse d'écoute, le port et la clé sont des champs de ce fichier ; `omlx start` lance l'application au besoin. **Incomplète** : elle ne voyait pas la fenêtre « Enable `omlx` in Terminal? » du §6.2, fait 2.
- Décision de l'utilisateur (question 46, fil d'MCA-313) : « Te prends pas la tête avec Omlx, il faudra simplement télécharger le .dmg et le mettre a dispo dans le dossier où il y aura aussi les gros trucs téléchargés » ; l'installation automatique a été codée ensuite (lots de l'étape 6) et testée avec de faux `hdiutil`, `openssl` et `omlx-cli` (`code/tests/test_setup.sh`).
- Jamais exécutée en réel : les deux Macs de l'issue avaient déjà oMLX 0.7.2 en service (constat de la question 55, fil d'MCA-313 ; le fil ne montre que des Macs où oMLX tournait déjà : l. 215, 325, 499). Non prouvé : que le serveur démarre avec un `settings.json` écrit à la main et sans l'assistant ; que `omlx-cli start` lance une application jamais ouverte et que la fenêtre ne le bloque pas ; que le `.dmg` n'affiche pas de licence ; la durée d'attente.
- **La preuve partielle proposée d'abord (second serveur sur un autre port, base temporaire `OMLX_BASE_PATH`) ne teste pas l'application** : elle lancerait le serveur Python sans passer par l'application Swift, donc sans la fenêtre, sans le raccourci `omlx`, sans le point de contact que `omlx start` attend. Elle ne prouverait que le contenu du `settings.json` (utile, mais ce n'est pas le point fragile). Preuve réelle : un compte macOS neuf (ou un Mac sans oMLX) ; elle demande l'accord de l'utilisateur.
- Piste pour traiter la fenêtre (à éprouver, non décidée) : écrire d'avance `{"suppressShellPathPrompt": true}` dans `~/Library/Application Support/oMLX/cli-path-prefs.json` (forme exacte à relever dans `ShellEnvWriter.swift:203-260`), ou lancer l'application visiblement et dire à l'utilisateur quelle réponse donner. Dans les deux cas c'est un réglage de l'application de l'utilisateur, annoncé dans « Installer ? ».

### 6.4 Pourquoi les tests n'ont pas vu le saut de ligne
`code/tests/test_setup.sh` écrit ses clés de test avec `printf '%s\n'` (fonction `cle_asp`, l. 434 ; fixtures l. 413-434) et compare avec `$(cat …)` (l. 402, 460, 465, 532) : la substitution de commande retire les sauts de ligne finaux, la différence est invisible (`[ "FAUXCLE" = "$(cat f)" ]` vrai, `cmp` faux : constaté par la revue). Le faux `openssl` (l. 138-141) répond 64 caractères et un saut de ligne, comme le vrai. Le faux oMLX rend 401 sans en-tête d'autorisation (l. 82, `[ -z "$CLE_ENTETE" ]`), alors que le vrai oMLX 0.7.2 sans clé rend 200 (§6.2, fait 1) : le cas A2 n'est donc testé que dans une version qui n'existe pas. Le faux `curl` reçoit une clé déjà nettoyée par `omlx_cle_fichier`. Les tests du Day-0 utilisent un faux `kubectl`, et aucun test ne cite `omlx-credentials` (`grep omlx-credentials code/tests/*.sh code/tests/*.py` → aucune ligne). Aucun test ne vérifie le contenu du Secret octet par octet.

### 6.5 Tout ce qui lit la clé du Secret est touché, mais pas de la même façon
- **Ce qui envoie la clé à oMLX** : `run_repair.py:55` et `run_ui_agent.py:51` (`os.environ["OMLX_API_KEY"]`, telle quelle), `llm_preflight.py:64` (la variable telle quelle ; seul le fichier est lu avec `.strip()`, l. 68). Avec un saut de ligne, l'en-tête est invalide : le préflight dit « 0 » (voir A1) et les agents s'arrêtent à leur propre contrôle (`mca_worker_common.py:157` : « oMLX injoignable : ValueError »).
- **Le contrôleur n'appelle pas oMLX.** `mca_controller.py:59` (`OMLX_API_KEY = _env("OMLX_API_KEY")`, sans nettoyage : `_env`, l. 45-46) sert deux choses : être injectée aux workers (l. 1279) et entrer dans `secret_values()` (l. 278-279), que `core.scan_secrets` (`mca_core.py:124-126`, test `v in text`) utilise pour bloquer une fuite de secret dans les modifications d'un agent (l. 1512). Avec un saut de ligne final, la valeur cherchée est « clé + saut de ligne » : une fuite en fin de ligne est vue, **une fuite au milieu d'une ligne passe sans message**. C'est un affaiblissement du repérage des fuites, pas une panne d'appel.
- **La relance du Day-0 ne redémarre pas le contrôleur.** Le déploiement du contrôleur (l. 2086) attend sa disponibilité mais ne le redémarre pas ; les redémarrages sont ailleurs (l. 776 mode contrôleur seul, l. 1708 nouveau jeton SonarQube, l. 2699 nouveau jeton Woodpecker) et le deuxième ne se déclenche pas quand le jeton SonarQube est encore valide (`return 0`, l. 1700-1701). Une variable d'environnement tirée d'un Secret n'est lue qu'au démarrage du pod : après avoir corrigé le Secret, il faut redémarrer le contrôleur (`rollout restart deployment/mca-controller`). Dans la preuve du 01/11/2026, c'est probablement `--finalize` (nouveau jeton Woodpecker) qui l'a fait, sans que le fil le dise.

### 6.6 `SKIP_LLM_PREFLIGHT=1` et ce que fait le Day-0 après l'échec du préflight
- `SKIP_LLM_PREFLIGHT=1` (documenté : `docs/manuals/commands/all-commands.md:250`) saute le préflight à l'installation (`day0:2973`, état « pending ») et à `--verify`/`--finalize` (l. 3071) : aucun échec n'est enregistré, le Day-0 sort en 0 avec une clé cassée. C'est le pire résultat : VERT, agents inutilisables. L'étape 12 (`--verify`) devrait au moins dire que le préflight d'IA a été sauté.
- Sans cette variable, l'échec du préflight (l. 2973-2979) est enregistré (`add_status failed`) mais **le Day-0 ne s'arrête pas** : il enchaîne le test du registre, l'isolation, puis `finalize || true` (l. 2982), qui demande le jeton Woodpecker, et ne sort en erreur qu'à la fin (`[ "${#ST_FAILED[@]}" -eq 0 ] || exit 1`, l. 3080). L'échec n'est donc pas « immédiat à l'étape 9 » : il se lit à la fin du Day-0, après le geste du jeton.
- Un fichier de clé propre mais **refusé** par oMLX est réécrit par `omlx_assurer_cle` depuis les réglages, en 33 octets : l'exception « fichier propre » du diagnostic ne vaut que pour un fichier propre **et accepté** (c'est le cas du fichier de 32 octets de la première installation de la preuve, `setup-4.log:16` « clé de MCA acceptée » ; fichier daté du 12/10/2026 15:57, d'auteur inconnu : relevé de la revue, non revérifié ici, le dossier `~/.omlx` étant protégé).

### 6.7 Le bon moment pour demander la clé
Avant la question « Installer ? », `--check` peut dire NO-GO sans rien changer : c'est le dernier endroit où l'on peut parler à l'utilisateur **sans avoir déjà fait des choses sur son Mac**, et le seul avant les gros téléchargements. (Raison corrigée : ce n'est pas « parce que plus rien n'est interactif ensuite », §6.1.) Sans terminal (`CONFIRM_SETUP=1`), on ne peut pas demander : le cas doit être bloquant dans l'essai à blanc (`--check` rend NO-GO avec la marche à suivre) et refusé avant toute installation. Modèle existant : le jeton Woodpecker est lu dans le presse-papier et refusé s'il n'a pas la forme attendue (`docs/manuals/administrator/installation.md`) ; la saisie du jeton est masquée (`day0:2603-2607`). Pour la clé, le contrôle ne peut plus être « oMLX répond 200 » seul : il faut l'essayer **et** vérifier qu'une clé tirée au hasard est refusée (§6.2, fait 1). L'écran exact où l'utilisateur crée ou copie la clé (réglages de l'application ou tableau de bord, adresse `/admin` sur le port d'oMLX) n'est pas vérifié ici : à relever avant d'écrire la marche à suivre.

### 6.8 Le contrôle local de l'étape 6 n'est pas aligné sur ce que reçoivent les pods
`omlx_preflight_local` (l. 725-733) lance `llm_preflight.py` avec `OMLX_API_KEY_FILE` et hérite de la variable `OMLX_API_KEY` si l'utilisateur l'a exportée ; `omlx_cle_fichier` (l. 192) retire `\n` et `\r` ; `llm_preflight.py` retire les espaces (`.strip()`, l. 68). Le contrôle local passe donc avec un fichier à 33 octets, alors que le pod, qui reçoit le fichier tel quel dans le Secret, échoue : un contrôle aligné (même octets que le Secret, sans la variable d'environnement de l'utilisateur) aurait vu le défaut dès l'étape 6, avant le cache d'images et le Day-0.

### 6.9 Pistes pour l'installation seule (non décidées ; le choix est au `design.md` §15)
1. **Base commune à toute option** : écrire la clé sans saut de ligne aux deux endroits de `bin/setup_mca.sh` (l. 607, `openssl rand -hex 32 | tr -d '\n'` ; l. 674, `printf '%s'`) ; retirer `\r\n` **à la création du Secret** dans le Day-0 (`--from-file=api-key=<(tr -d '\r\n' < "$OMLX_API_KEY_FILE")` : essai du 01/11/2026 avec une fausse clé et le bash 3.2 de macOS, 7 octets au lieu de 8 ; la clé ne passe pas en argument de `kubectl`, ce que ferait `--from-literal="$(tr …)"`, visible par `ps`) ; faire dire au préflight que l'en-tête est invalide (le type de l'erreur, jamais son texte ni la clé) ; aligner le contrôle local sur les pods (§6.8).
2. Rendre bloquant, dans l'essai à blanc, le cas « ni fichier de clé accepté ni clé dans les réglages d'oMLX », détecté par les réglages (`auth.api_key` vide) et par une clé tirée au hasard acceptée.
3. Inviter à créer ou coller la clé avant « Installer ? » dans ce cas seulement (presse-papier ou saisie masquée, essai auprès d'oMLX, écriture en 600 sans saut de ligne, jamais affichée, presse-papier vidé ensuite).
4. Annoncer oMLX dans la question « Installer ? » aussi quand il est absent, y compris la fenêtre du premier lancement (§6.2, fait 2).
5. Emplacement `/tmp` : usages possibles, voir la question 2 du `design.md` §15 (relève en partie d'MCA-343).
6. Tests octet par octet (`cmp`, `wc -c`) vus échouer avant le correctif ; faux oMLX qui se comporte comme oMLX 0.7.2 sans clé (200 sans en-tête, écoute ramenée à `127.0.0.1`) ; cas sans terminal ; test du contenu du Secret.
7. Clé secondaire propre à MCA (option 1.4) : avance une partie d'MCA-343.
