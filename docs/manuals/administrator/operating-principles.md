# Principes d'exploitation

Les principes qui gouvernent l'exploitation de MCA : où vivent les images et ce que coûte chaque opération, mots de passe et jetons, garde-fou du code.

## Où vivent les images, et ce que coûte chaque opération
Les 23 images conteneurs (21 avec `BUILD_UI_RUNNER=0`, sans l'image des tests d'interface et sa base Playwright) (Forgejo, Argo CD, Woodpecker, Kaniko, Playwright, images MCA…) existent à **quatre endroits successifs** du disque. Comprendre cette chaîne est indispensable pour savoir ce que chaque commande détruit, écrit ou retélécharge.

```mermaid
flowchart LR
    R["0. Registres Internet<br/>(docker.io, ghcr.io, mcr…)"] -->|"mca-platform offline-images<br/>(téléchargement, LONG)"| T["1. Archives .tar<br/>.local/offline-images/ (5,6 Go)"]
    T -->|"même script : container image load<br/>(import local, rapide)"| S["2. Magasin d'images Apple container<br/>~/Library/Application Support/com.apple.container"]
    S -->|"mca-platform day0 : kiac load image<br/>(copie dans chaque nœud)"| N["3. Stockage containerd de chaque nœud K3s<br/>(à l'intérieur des 2 VM)"]
    N --> P["Pods du cluster"]
```

| # | Emplacement | Contenu | Créé par | Supprimé par |
|---|---|---|---|---|
| 1 | `.local/offline-images/` (local, ignoré par git, 5,6 Go) | 23 archives `.tar` par défaut (21 avec `BUILD_UI_RUNNER=0`) + `images.txt`, `versions.lock`, `SHA256SUMS` | `mca-platform offline-images` | aucune commande : jamais effacé par MCA (à la main : `rm -rf` affiché par `mca-platform teardown --check`) |
| 2 | Magasin `container` : `~/Library/Application Support/com.apple.container` → `content/` (couches compressées, ~6 Go) et `snapshots/` (**les mêmes images décompressées**, ~60 Go : `container` doit déplier chaque image pour démarrer une VM) | Images utilisables par `container` et `kiac` | Même script (import des archives) | `mca-platform teardown --purge-images` |
| 3 | Même dossier, sous `containers/` (~90 Go sur disque pour les 2 VM + `buildkit`) | Disque de chaque nœud : copie des images dans son containerd + toutes les données du cluster (Forgejo, registre, volumes). Mesuré dans chaque nœud : ~23 Go de containerd (6 Go d'images compressées + 17 Go d'images décompressées) pour seulement ~1 Go de données applicatives. Les 2 nœuds reçoivent les 23 images (`kiac load image`) | `mca-platform day0` (`kiac load image`) | `mca-platform teardown` (suppression du cluster) |

Conséquence : une même image occupe de la place **jusqu'à trois fois** (archive compressée, version décompressée du magasin, copie dans chaque nœud), d'où un total de plus de 150 Go pour 5,6 Go d'archives. Mesurez-le avec `du -sh ~/Library/Application\ Support/com.apple.container/*` et `container system df`. Les niveaux de nettoyage retirent ces copies de l'aval vers l'amont.

> `--purge-images` ne supprime du magasin `container` **que les images de MCA** (celles de `.local/offline-images/images.txt`) : vos autres images sont toujours gardées (`container image list` pour les voir).

### Pourquoi les disques des VM grossissent sans fin, et comment récupérer l'espace (constat relevé en exploitation)
Le disque de chaque VM (`containers/<nœud>/rootfs.ext4`) est un **fichier creux de 513 Go** : le Mac n'alloue un bloc que lorsque la VM l'écrit, mais **ne le libère jamais de lui-même** quand la VM efface le fichier, car le disque de la VM est monté sans l'option `discard` et aucun `fstrim` n'y tourne. Comme la VM répartit ses nouveaux fichiers sur tout son disque de 504 Go, presque chaque octet jamais écrit (espaces de travail des pipelines, images injectées, caches) **reste alloué sur le Mac**. Mesuré le 15/10/2026 : worker **176 Gio** et control-plane **55 Gio** sur le Mac pour **16,8 Go et 16,3 Go** réellement utilisés dedans ; le Mac n'avait plus que 20 Go libres.

- **Mesurer l'écart** (sans rien écrire) : `du -sh ~/Library/Application\ Support/com.apple.container/containers/*` (côté Mac) et, dans chaque VM, `kubectl --context mca-cluster-context get --raw /api/v1/nodes/<nœud>/proxy/stats/summary | python3 -c 'import json,sys; print(json.load(sys.stdin)["node"]["fs"]["usedBytes"]/1e9, "Go utilisés")'`. Un écart de plus de 50 Go par VM mérite un nettoyage (`--verify` le mesure et alerte).
- **Récupérer l'espace** (sans risque pour les données : la VM ne fait que signaler ses blocs libres, le disque virtuel prend en charge le `discard`) :
  ```bash
  mca-platform day0 --trim-nodes
  ```
  Attendu : une ligne par nœud « `alloué sur le Mac … Go → … Go (utilisé dans la VM : … Go)` », puis « `espace libre sur le Mac : … Go → … Go` ». Le script lance, dans chaque nœud, un pod de diagnostic **privilégié** (`kubectl debug node/… --profile=sysadmin`, sans ce profil `fstrim` échoue « Operation not permitted ») qui exécute `fstrim -v /host`, puis supprime ce pod. L'image `alpine:3.19.1` fait partie du cache hors ligne.
- **Quand** (décision MCA-116 = B, pas de service permanent) : la commande est lancée **automatiquement** à la fin du Day-0 complet, de `--reload-controller` (cycle court) et de `mca-platform projects project remove`. À la main : dès que `--verify` alerte (« disque « fantôme » … > 50 Go » ou « espace libre du Mac … < 50 Go »), après une campagne de recette, avant tout cycle long si le Mac a moins de 100 Go libres. `--teardown` n'en a pas besoin (il supprime les VM et leurs disques).
- **Pourquoi `--verify` affiche moins que le Finder** : il compte l'espace libre **tout de suite**, en Go ; le Finder et les Réglages y ajoutent l'espace « purgeable » (caches, fichiers iCloud téléchargés…) que macOS ne libère qu'à la demande. `--verify` affiche les deux, par exemple « 294 Go (macOS en affiche 358 : il y ajoute 64 Go « purgeables », libérables à la demande seulement) » ; les seuils d'alerte portent sur le premier chiffre.
- **Si l'espace libre du Mac ne remonte pas après `--trim-nodes`** (constaté : 24 Go avant et après, alors que les VM avaient rendu ≈ 500 Go chacune) : ce sont les **instantanés locaux de Time Machine**, qui gardent une copie des anciens blocs des disques de VM. Exclure le dossier `com.apple.container` de Time Machine n'y change rien (l'exclusion concerne la sauvegarde, les instantanés portent sur tout le volume). `--trim-nodes` et `--verify` les comptent et affichent la commande ; à lancer par vous (`sudo`) : `tmutil listlocalsnapshots /System/Volumes/Data`, puis `sudo tmutil deletelocalsnapshots AAAA-MM-JJ-HHMMSS` pour chacun (la sauvegarde sur disque externe n'est pas touchée). Résultat constaté : 24 Go → 298 Go libres.
- **Seuils** : `PHANTOM_WARN_GB` (50) et `MAC_FREE_WARN_GB` (50), variables d'environnement.
- **Ne pas confondre** avec les images orphelines du magasin `container` du Mac (`container system df`, « reclaimable ») : les purger ne sert à rien tant que le script 1 les réimporte ; et `kiac` n'offre aucune option pour réduire la taille du disque des VM.

### Niveaux de destruction : commandes exactes, effets et coûts
| Besoin | Commandes à lancer, dans l'ordre | Supprimé | Conservé | Coût de la réinstallation |
|---|---|---|---|---|
| **Repartir d'une recette vierge** (décision MCA-155 : aucun résidu des tests précédents) | `mca-platform reset platform acceptance` (confirmation : taper `recette`, ou `CONFIRM_RECETTE=1` sans terminal) | Projets de démonstration (`demo-break`, `demo-vuln`) ; historique de `demo-app` (PR, issues, pipelines, analyses SonarQube) ; preuves des pipelines ; comptes créés pour les tests ; pannes provoquées ; tempo rapide | L'installation, les images, le code de `demo-app` et sa production (même image), l'historique du dépôt GitOps | Aucun : de quelques secondes à 2 min |
| **Repartir d'un cluster neuf** (test, corruption) | `mca-platform reset platform` (une commande), ou à la main : 1. `mca-platform teardown`<br/>2. `mca-platform day0` (puis `installation.md`) | Niveau 3 : cluster, dépôts Forgejo, comptes, secrets, données | Niveaux 1 et 2 | 45 min à 2 h de déploiement ; **aucun téléchargement, aucun import** |
| **Libérer le disque** (~60 Go) | 1. `mca-platform teardown --purge-images`<br/>2. `mca-platform offline-images`<br/>3. `mca-platform day0` (puis `installation.md`) | Niveaux 3 et 2 | Niveau 1 | Idem + import des archives dans le magasin (quelques minutes, **sans téléchargement**) |
| **Désinstallation** (règle : elle garde ce qui sert à réinstaller) | `mca-platform teardown --purge-images` ; `mca-platform teardown --check` pour la liste de ce qui reste sur le Mac, avec les commandes pour l'enlever | Niveaux 3 et 2 | Niveau 1 (cache d'images), téléchargements, console, outils, oMLX et code du dépôt | Réimport des archives (quelques minutes), **sans téléchargement** |
| **Recréer le cluster sans passer par le teardown** | `RECREATE_CLUSTER=1 CONFIRM_RECREATE=mca-cluster mca-platform day0` | Niveau 3 | Niveaux 1 et 2 | Idem première ligne (la variable `CONFIRM_RECREATE` doit être égale au nom du cluster : garde-fou contre l'erreur) |

### Impact sur le serveur (écritures, suppressions, téléchargements)
| Opération | Écrit sur le disque | Supprime | Réseau |
|---|---|---|---|
| `mca-platform offline-images` (1re fois) | ~5,6 Go d'archives + couches dans le magasin (plusieurs dizaines de Go) | rien | **Gros téléchargement** (registres, npm, pip) |
| Même script, archives présentes | import local seulement si le magasin a été purgé | rien | aucun |
| `mca-platform day0` | 2 disques de VM (~95 Go alloués, croissent à l'usage), copie des images dans chaque nœud | rien | Léger (charts Helm, ...) |
| `mca-platform teardown` | rien | disques des 2 VM, contexte kube (et contexte courant de `kubectl` s'il désignait la plateforme), jeton, entrées `/etc/hosts`, mots de passe de la plateforme et clé d'oMLX de MCA (après avertissement) | aucun |
| `--purge-images` | rien | images de MCA du magasin (~60 Go) | aucun |
| `--check` | rien | rien (essai à blanc) | aucun |

*Pourquoi ne pas détruire en routine* : un déploiement complet (injection des 23 images, initialisation de Forgejo, SonarQube, Argo CD et Woodpecker) demande entre 45 minutes et 2 heures. En exploitation normale, on privilégie la reprise (`daily-operations.md`) ou la réparation ciblée. Le détail de chaque option est en `teardown.md` et `docs/manuals/commands/all-commands.md`.

## Mots de passe, secrets et jetons
**Mots de passe administrateur (Forgejo `ci-admin`, SonarQube `admin`).** Par défaut : `ChangeMe123!` et `SonarChangeMe123!`. Ces valeurs sont publiques (elles figurent dans ce manuel et dans le code) : acceptables pour un essai, **à changer pour toute installation durable**. Les scripts réutilisent ces mots de passe pour leurs appels d'API (installation, `--verify`, `--finalize`) ; il faut donc les changer **dans le fichier de secrets**, pas seulement dans l'interface :
```bash
mkdir -p .local/secrets && cp config/mca.secrets.env.example .local/secrets/mca.secrets.env && chmod 600 .local/secrets/mca.secrets.env
open -e .local/secrets/mca.secrets.env     # remplacez FORGEJO_ADMIN_PASSWORD et SONAR_ADMIN_PASSWORD
```
- Faites-le **avant l'installation** (`installation.md`) : les comptes sont alors créés directement avec vos mots de passe.
- Après l'installation : changez le mot de passe dans l'interface (Forgejo : avatar → *Configuration* → *Compte* ; SonarQube : avatar → *Mon compte* → *Sécurité*) **et** reportez la même valeur dans `.local/secrets/mca.secrets.env`, sinon les scripts ne pourront plus s'authentifier.
- Tant que les valeurs par défaut sont en service, l'installation l'affiche dans son résumé final.
- Le mot de passe de SonarQube de **chaque plateforme** n'est jamais dans la source commune de la gouvernance (`governance-sync.md`) : le Day-0 l'écrit dans le dépôt **privé** `platform-values` de la forge de cette plateforme (fichier `values-sonarqube.yaml`, lu par Argo CD en lecture seule). Après un changement dans `mca.secrets.env`, relancez le Day-0 : `platform-values` est mis à jour.
- `.local/secrets/mca.secrets.env` est ignoré par git (`.gitignore`) : il ne doit jamais être commité. Seul le modèle `config/mca.secrets.env.example` est versionné.
- **La désinstallation (`mca-platform teardown`) efface ce fichier**, une fois le cluster supprimé, après un avertissement qui donne la commande `cp -p` pour le **sauvegarder avant** de taper le nom du cluster (`teardown.md`) ; une reconstruction (`mca-platform reset platform`) le garde. Sans lui, une réinstallation prend les mots de passe d'exemple publics.

**Jetons** (`.local/secrets/woodpecker-token.txt`, `.local/secrets/sonar-token.txt`, clé oMLX `~/.omlx/api_key`) : ils confèrent des privilèges d'administration. La désinstallation efface aussi le fichier de clé d'oMLX de MCA (`~/.omlx/api_key` ; la clé reste dans les réglages d'oMLX) et propose de le sauvegarder avant. Ils sont enregistrés dans des fichiers locaux protégés (`chmod 600`), ignorés par `.gitignore`, et ne doivent **jamais** être commités.

## Garde-fou du code MCA : `mca-check --all`
**Quand** : à la validation d'un changement d'un script du dépôt ou du code du contrôleur, juste avant sa fusion, et à la fin de chaque lot d'un changement à plusieurs lots compliqués (`code/internal/controller/`, `code/internal/core/`, `code/mca/workers/*.py`). Inutile en exploitation courante : il ne touche pas au cluster. Les contrôles sont lancés **en parallèle** (≈ 5 min en parallèle sur MacStudio1 ; détail dans `docs/testing/strategy.md`) ; un seul `mca-check --all` tourne à la fois (un second attend le premier).
```bash
mca-check --all                # contrôle complet, en parallèle
mca-check --all --sequentiel   # l'ancien déroulé, un contrôle après l'autre, sortie en direct (pour lire une panne)
mca-check --all --cible        # pendant le travail : seulement les tests en lien avec les modifications (verdict « CONTRÔLE CIBLÉ VERT », qui ne remplace jamais le contrôle complet)
```
**Pourquoi** : le contrôleur MCA fusionne des PR et promeut en production sans humain ; une régression dans ce code (ou dans un script d'installation) se paierait directement en production. `mca-check --all` est donc la barrière qu'il faut franchir avant de valider un changement. Il enchaîne :
| Contrôle | Ce qu'il vérifie | Pourquoi |
|---|---|---|
| Syntaxe Bash (`bash -n`) | Chaque script se lit sans erreur de syntaxe | Un script cassé échouerait en pleine installation |
| `shellcheck` (0 avertissement toléré) | Analyse statique : guillemets oubliés, variables non définies, pièges Bash | Évite des bugs silencieux (ex. un `rm` sur une variable vide) |
| `code/tests/test_day0_generation.sh` | Les manifests Kubernetes générés par le Day-0 sont corrects | Détecte une régression avant de la déployer |
| `code/tests/test_download_script_helpers.sh` | Les fonctions du script de cache d'images (hash, étiquettes, archives) | Garantit un cache fiable |
| `code/tests/test_confirmations_destruction.sh` | `--destroy` et `mca-platform teardown` refusent toute destruction sans confirmation, de même que le retrait d'un projet de recette et la remise à zéro de recette (copies des scripts, outils factices) | Une destruction par erreur est irréversible |
| `code/tests/test_kube_context.sh`, `code/tests/test_recette_helpers.sh`, `code/tests/test_repo_hygiene.sh` | Gestion du contexte `kubectl` ; kit de recette (contrats, base GitOps, projets de démonstration) ; aucun secret, archive ni gros fichier suivi par git | Un mauvais contexte, un kit de recette faussé ou un secret publié se paient cher |
| `code/tests/test_console_lanceur.sh` et tests d'écran de la console (environnement conforme réutilisé ou préparé automatiquement sous verrou, tous les pins vérifiés ; premier téléchargement avec réseau, échec bloquant, modes ciblé/séquentiel inclus) | Lanceur et écrans de la console interactive | La console lance des commandes réelles : ses confirmations ne doivent jamais se perdre |
| `code/tests/test_backup_restore.sh` | Sauvegarde et restauration de Forgejo avant toute action sur le cluster : chemin par défaut, sauvegarde refusée, confirmation exigée, ancienne sauvegarde jamais écrasée par une ratée | Une restauration fausse détruit des données |
| Tests unitaires Python (plusieurs centaines) | Logique du contrôleur : classification des pannes (`infra`/`security`/`policy`/`code`), garde-fous sur les diffs de l'IA (pas de test désactivé, pas de dépendance ajoutée), machine d'état des PR, plafonds de tentatives, agent UI | Chaque règle de sécurité décrite dans le manuel développeur y est testée ; sans eux, une modification pourrait les désactiver sans que personne ne le voie |

*Attendu : dernière ligne `TOUS LES CONTRÔLES SONT VERTS`.* Aucun changement ne doit être validé sans cela.

## Adresses et identifiants par défaut (laboratoire)

* **Forgejo :** `http://forgejo.mca.local` — `ci-admin` / `ChangeMe123!`
* **Woodpecker :** `http://woodpecker.mca.local` — Connexion via OAuth2 Forgejo
* **SonarQube :** `http://sonarqube.mca.local` — `admin` / `SonarChangeMe123!`
* **Argo CD :** `http://argocd.mca.local` — interface officielle accessible sans connexion en lecture seule (`role:readonly`). Les mutations, dont la synchronisation, demandent une authentification autorisée. Le compte `admin` reste activé (mot de passe initial dans le Secret `argocd-initial-admin-secret`). HTTP est servi derrière la passerelle, avec résolution du quatrième nom par CoreDNS et le fichier d’hôtes géré.

> Ce sont les mots de passe **par défaut** ; pour les changer, voir `config/mca.secrets.env.example` et le manuel administrateur : `docs/manuals/administrator/operating-principles.md`.
