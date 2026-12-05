# Principes d'exploitation

> **Navigation** : [Vue fonctionnelle](../../architecture/tech-choices/functional-overview.md) · [Architecture](../../architecture/overview.md) · [Glossaire](../glossary.md) · [Stratégie de tests](../../testing/strategy.md)

Les principes qui gouvernent l'exploitation de MCA : où vivent les images conteneurs et ce que coûte chaque opération, gestion des mots de passe et jetons, et garde-fou automatique du code de la plateforme.

---

## Où vivent les images, et ce que coûte chaque opération

Les 23 images conteneurs (21 avec `BUILD_UI_RUNNER=0`, sans l'image des tests d'interface et sa base Playwright) — Forgejo, Argo CD, Woodpecker, Kaniko, Playwright, images MCA… — existent à **quatre endroits successifs** du disque. Comprendre cette chaîne est indispensable pour savoir ce que chaque commande détruit, écrit ou retélécharge.

```mermaid
flowchart LR
    REG["0. Registres Internet<br/>(docker.io, ghcr.io, mcr…)"] -->|"mca-platform offline-images<br/>(téléchargement, LONG)"| TAR["1. Archives .tar<br/>.local/offline-images/ (5,6 Go)"]
    TAR -->|"même commande : container image load<br/>(import local, rapide)"| STORE["2. Magasin d'images Apple container<br/>~/Library/Application Support/com.apple.container"]
    STORE -->|"mca-platform day0 : kiac load image<br/>(copie dans chaque nœud)"| NODE["3. Stockage containerd de chaque nœud K3s<br/>(à l'intérieur des 2 VM)"]
    NODE --> PODS["Pods du cluster"]
```

| # | Emplacement | Contenu | Créé par | Supprimé par |
|---|---|---|---|---|
| 1 | `.local/offline-images/` (local, ignoré par git, 5,6 Go) | 23 archives `.tar` par défaut (21 avec `BUILD_UI_RUNNER=0`) + `images.txt`, `versions.lock`, `SHA256SUMS` | `mca-platform offline-images` | aucune commande : jamais effacé par MCA (à la main : `rm -rf` affiché par `mca-platform teardown --check`) |
| 2 | Magasin `container` : `~/Library/Application Support/com.apple.container` → `content/` (couches compressées, ~6 Go) et `snapshots/` (**les mêmes images décompressées**, ~60 Go : `container` doit déplier chaque image pour démarrer une VM) | Images utilisables par `container` et `kiac` | Même commande (import des archives) | `mca-platform teardown --purge-images` |
| 3 | Même dossier, sous `containers/` (~90 Go sur disque pour les 2 VM + `buildkit`) | Disque de chaque nœud : copie des images dans son containerd + toutes les données du cluster (Forgejo, registre, volumes). Mesuré dans chaque nœud : ~23 Go de containerd (6 Go d'images compressées + 17 Go d'images décompressées) pour seulement ~1 Go de données applicatives. Les 2 nœuds reçoivent les 23 images (`kiac load image`) | `mca-platform day0` (`kiac load image`) | `mca-platform teardown` (suppression du cluster) |

Conséquence : une même image occupe de la place **jusqu'à trois fois** (archive compressée, version décompressée du magasin, copie dans chaque nœud), d'où un total de plus de 150 Go pour 5,6 Go d'archives. Mesurez-le avec `du -sh ~/Library/Application\ Support/com.apple.container/*` et `container system df`. Les niveaux de nettoyage retirent ces copies de l'aval vers l'amont.

> `--purge-images` ne supprime du magasin `container` **que les images de MCA** (celles de `.local/offline-images/images.txt`) : vos autres images sont toujours gardées (`container image list` pour les voir).

### Pourquoi les disques des VM grossissent sans fin, et comment récupérer l'espace

Le disque de chaque VM (`containers/<nœud>/rootfs.ext4`) est un **fichier creux (*sparse file*) de 513 Go** : le Mac n'alloue un bloc que lorsque la VM l'écrit, mais **ne le libère jamais de lui-même** quand la VM efface le fichier, car le disque de la VM est monté sans l'option `discard` et aucun `fstrim` n'y tourne. Comme la VM répartit ses nouveaux fichiers sur tout son disque, presque chaque bloc jamais écrit (espaces de travail des pipelines, images injectées, caches) **reste alloué sur le Mac**.

- **Mesurer l'écart** (sans rien écrire) : `du -sh ~/Library/Application\ Support/com.apple.container/containers/*` (côté Mac) et, pour l'occupation réelle vue par chaque nœud, `kubectl --context mca-cluster-context get --raw /api/v1/nodes/<nœud>/proxy/stats/summary` (champ `node.fs.usedBytes`, ou laissez `mca-platform day0 --verify` faire le calcul). Un écart de plus de 50 Go par VM mérite un nettoyage (`--verify` le mesure et alerte).
- **Récupérer l'espace** (sans risque pour les données : la VM ne fait que signaler ses blocs libres, le disque virtuel prend en charge le `discard`) :
  ```bash
  mca-platform day0 --trim-nodes
  ```
  Attendu : une ligne par nœud « `alloué sur le Mac … Go → … Go (utilisé dans la VM : … Go)` », puis « `espace libre sur le Mac : … Go → … Go` ». La commande lance, dans chaque nœud, un pod de diagnostic **privilégié** (`kubectl debug node/… --profile=sysadmin`, sans ce profil `fstrim` échoue « Operation not permitted ») qui exécute `fstrim -v /host`, puis supprime ce pod. L'image `alpine:3.19.1` fait partie du cache hors ligne.
- **Quand** (décision MCA-116, pas de service permanent) : la commande est lancée **automatiquement** à la fin du Day-0 complet, de `--reload-controller` (cycle court) et de `mca-platform projects project remove`. À la main : dès que `--verify` alerte (« disque « fantôme » … > 50 Go » ou « espace libre du Mac … < 50 Go »), après une campagne de recette, ou avant tout cycle long si le Mac a moins de 100 Go libres. `teardown` n'en a pas besoin (il supprime les VM et leurs disques).
- **Pourquoi `--verify` affiche moins que le Finder** : il compte l'espace libre **tout de suite**, en Go ; le Finder et les Réglages y ajoutent l'espace « purgeable » (caches, fichiers iCloud téléchargés…) que macOS ne libère qu'à la demande. `--verify` affiche les deux ; les seuils d'alerte portent sur le premier chiffre.
- **Si l'espace libre du Mac ne remonte pas après `--trim-nodes`** : ce sont les **instantanés locaux de Time Machine**, qui gardent une copie des anciens blocs des disques de VM. Exclure le dossier `com.apple.container` de Time Machine n'y change rien (l'exclusion concerne la sauvegarde, les instantanés portent sur tout le volume). `--trim-nodes` et `--verify` les comptent et affichent la commande ; à lancer par vous (`sudo`) : `tmutil listlocalsnapshots /System/Volumes/Data`, puis `sudo tmutil deletelocalsnapshots AAAA-MM-JJ-HHMMSS` pour chacun (la sauvegarde sur disque externe n'est pas touchée).
- **Seuils** : `PHANTOM_WARN_GB` (50) et `MAC_FREE_WARN_GB` (50), variables d'environnement.
- **Ne pas confondre** avec les images orphelines du magasin `container` du Mac (`container system df`, « reclaimable ») : les purger ne sert à rien tant que l'import hors ligne les recharge ; et `kiac` n'offre aucune option pour réduire la taille du disque des VM.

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
| Même commande, archives présentes | import local seulement si le magasin a été purgé | rien | aucun |
| `mca-platform day0` | 2 disques de VM (~95 Go alloués, croissent à l'usage), copie des images dans chaque nœud | rien | Léger (charts Helm, ...) |
| `mca-platform teardown` | rien | disques des 2 VM, contexte kube (et contexte courant de `kubectl` s'il désignait la plateforme), jeton, entrées `/etc/hosts`, mots de passe de la plateforme et clé d'oMLX de MCA (après avertissement) | aucun |
| `--purge-images` | rien | images de MCA du magasin `container` (~60 Go) | aucun |
| `--check` | rien | rien (essai à blanc) | aucun |

*Pourquoi ne pas détruire en routine* : un déploiement complet (injection des 23 images, initialisation de Forgejo, SonarQube, Argo CD et Woodpecker) demande entre 45 minutes et 2 heures. En exploitation normale, on privilégie la reprise (`daily-operations.md`) ou la réparation ciblée. Le détail de chaque option est dans [`teardown.md`](teardown.md) et [`docs/manuals/commands/all-commands.md`](../commands/all-commands.md).

---

## Mots de passe, secrets et jetons

**Mots de passe administrateur (Forgejo `ci-admin`, SonarQube `admin`).** Par défaut : `ChangeMe123!` et `SonarChangeMe123!`. Ces valeurs sont publiques (elles figurent dans ce manuel et dans le code) : acceptables pour un essai, **à changer pour toute installation durable**. Les commandes réutilisent ces mots de passe pour leurs appels d'API (installation, `--verify`, `--finalize`) ; il faut donc les changer **dans le fichier de secrets**, pas seulement dans l'interface :
```bash
mkdir -p .local/secrets && cp config/mca.secrets.env.example .local/secrets/mca.secrets.env && chmod 600 .local/secrets/mca.secrets.env
open -e .local/secrets/mca.secrets.env     # remplacez FORGEJO_ADMIN_PASSWORD et SONAR_ADMIN_PASSWORD
```
- Faites-le **avant l'installation** (`installation.md`) : les comptes sont alors créés directement avec vos mots de passe.
- Après l'installation : changez le mot de passe dans l'interface (Forgejo : avatar → *Configuration* → *Compte* ; SonarQube : avatar → *Mon compte* → *Sécurité*) **et** reportez la même valeur dans `.local/secrets/mca.secrets.env`, sinon les commandes ne pourront plus s'authentifier.
- Tant que les valeurs par défaut sont en service, l'installation l'affiche dans son résumé final.
- Le mot de passe de SonarQube de **chaque plateforme** n'est jamais dans la source commune de la gouvernance (`governance-sync.md`) : le Day-0 l'écrit dans le dépôt **privé** `platform-values` de la forge de cette plateforme (fichier `values-sonarqube.yaml`, lu par Argo CD en lecture seule). Après un changement dans `mca.secrets.env`, relancez le Day-0 : `platform-values` est mis à jour.
- `.local/secrets/mca.secrets.env` est ignoré par git (`.gitignore`) : il ne doit jamais être commité. Seul le modèle `config/mca.secrets.env.example` est versionné.
- **La désinstallation (`mca-platform teardown`) efface ce fichier**, une fois le cluster supprimé, après un avertissement qui donne la commande `cp -p` pour le **sauvegarder avant** de taper le nom du cluster (`teardown.md`) ; une reconstruction (`mca-platform reset platform`) le garde. Sans lui, une réinstallation prend les mots de passe d'exemple publics.

**Jetons** (`.local/secrets/woodpecker-token.txt`, `.local/secrets/sonar-token.txt`, clé oMLX `~/.omlx/api_key`) : ils confèrent des privilèges d'administration. La désinstallation efface aussi le fichier de clé d'oMLX de MCA (`~/.omlx/api_key` ; la clé reste dans les réglages d'oMLX) et propose de le sauvegarder avant. Ils sont enregistrés dans des fichiers locaux protégés (`chmod 600`), ignorés par `.gitignore`, et ne doivent **jamais** être commités.

---

## Garde-fou du code MCA : `mca-check --all`

**Quand** : à la validation avant fusion d'un changement de code dans le dépôt (`code/cmd/`, `code/internal/`, `code/gitops/`), et en fin de lot compliqué avec `--only`. Inutile en exploitation courante : il tourne entièrement **hors ligne** et ne touche pas au cluster. Détail complet dans [`docs/testing/strategy.md`](../../testing/strategy.md).

```bash
go -C code run ./cmd/mca-check --all --root "$PWD"                # contrôle complet, en parallèle
go -C code run ./cmd/mca-check --all --sequential --root "$PWD"   # déroulé un contrôle après l'autre (pour lire une panne)
go -C code run ./cmd/mca-check --only go-test --root "$PWD"       # contrôle ciblé pendant le développement
```

**Pourquoi** : le contrôleur MCA fusionne des PR et promeut en production sans humain ; une régression dans le code de la plateforme (contrôleur, pipeline, workers, installation, console) se paierait directement en production. `mca-check --all` est donc la barrière automatique (100 % Go) à franchir avant toute fusion :

| Contrôle (`--only`) | Ce qu'il vérifie | Pourquoi |
|---|---|---|
| `go-vet` | Analyse statique standard Go (`go vet ./...`) sur tout `code/` | Détecte les erreurs de formatage, d'appels ou de logique évidentes avant l'exécution |
| `go-test` | Suite complète `go test -race -count=1 ./...` sur tous les paquets Go (`core`, `controller`, `cistep`, `worker`, `platform/*`, `console`, `check`, `tools/*`), incluant les tests de cohérence 1:1 de la console et du catalogue de diagnostics | Vérifie chaque règle de sécurité (classification des pannes, garde-fous des diffs IA, confirmations de destruction, sauvegarde/restauration, machine d'état) et détecte les accès concurrents (*data races*) |
| `golangci-lint` | Linter Go complet (`golangci-lint run ./...`), zéro avertissement toléré, sans aucune exclusion de chemin | Évite les bugs silencieux, erreurs non vérifiées et pièges de concurrence |
| `check-project-rules` | Conformité du dépôt à `PROJECT_RULES.md` : racine fermée, dépôt 100 % Go (zéro `.py`/`.sh`/`.rb` suivi), absence de secrets ou d'archives, règles de suivi `issues/` | Empêche toute fuite de secret, dérive structurelle ou rupture de convention |
| `controller-doc` | Alignement exact entre `code/internal/controller/` et `docs/architecture/controller.md` (22 routes HTTP, 16 états) | Garantit que la documentation technique du contrôleur reste fidèle au code réellement exécuté |

*Attendu : dernière ligne `TOUS LES CONTRÔLES SONT VERTS`.* Aucun changement de code ne doit être fusionné sans cela.

---

## Adresses et identifiants par défaut (laboratoire)

* **Forgejo :** `http://forgejo.mca.local` — `ci-admin` / `ChangeMe123!`
* **Woodpecker :** `http://woodpecker.mca.local` — Connexion via OAuth2 Forgejo
* **SonarQube :** `http://sonarqube.mca.local` — `admin` / `SonarChangeMe123!`
* **Argo CD :** `http://argocd.mca.local` — interface officielle accessible sans connexion en lecture seule (`role:readonly`). Les mutations, dont la synchronisation, demandent une authentification autorisée. Le compte `admin` reste activé (mot de passe initial dans le Secret `argocd-initial-admin-secret`). HTTP est servi derrière la passerelle, avec résolution du quatrième nom par CoreDNS et le fichier d'hôtes géré.

> Ce sont les mots de passe **par défaut** ; pour les changer, voir `config/mca.secrets.env.example` et la section *Mots de passe, secrets et jetons* ci-dessus.
