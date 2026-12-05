# Installation de la plateforme MCA

Ce document détaille les prérequis matériels et logiciels, l'installation en une commande (`mca-platform setup`), l'installation étape par étape, la configuration (`config/mca.env`, secrets) et la création manuelle des comptes développeurs.

---

## 1. Prérequis du Mac

| Élément | Exigence |
|---|---|
| Machine | Mac Apple Silicon (`arm64`) sous macOS 26 |
| Mémoire | ≥ 32 Go de mémoire unifiée recommandés (control-plane 4 Go, worker 16 Go, oMLX + modèle local) |
| Disque | ≥ 160 Go libres sur `/System/Volumes/Data` (≥ 100 Go avant un cycle long) |
| Compte | Compte administrateur macOS (pour `/etc/hosts` et installation Homebrew) |
| Outils Apple | Outils de ligne de commande Xcode (`xcode-select --install`) |
| Amorce Mac neuf | Homebrew + Go (`brew install go`) |
| IA locale | Application **oMLX** installée, démarrée avec une clé d'API (port 8000, écoute `127.0.0.1` + passerelle VM `192.168.64.1`) |
| Réseau | Accès Internet pour le premier téléchargement des outils, du cache OCI et du modèle local |

---

## 2. Amorçage sur Mac neuf et fabrication Go

```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
brew install go

git clone <url-du-depot-mca> MCA
cd MCA
go -C code run ./cmd/mca-build
export PATH="$PWD/.local/bin/mca/darwin-arm64:$PATH"
```

Outils hôtes installés automatiquement par `mca-platform setup` depuis `config/Brewfile` : `kubernetes-cli`, `helm`, `crane`, `go`, `golangci-lint`, `kiac`, ainsi que `container` (Apple `container`, installé séparément s'il est absent).

---

## 3. Installation en une commande (`mca-platform setup`)

```bash
mca-platform setup --check   # essai à blanc : GO / NO-GO, ne modifie rien
mca-platform setup           # installe ou complète jusqu'au verdict et à la Pause
```

`setup` conserve tout ce qui est déjà installé et compatible (Homebrew, outils, Apple `container`, oMLX et ses modèles) et enchaîne :
1. Vérification des prérequis Mac et outils `config/Brewfile` ;
2. Démarrage d'Apple `container` (noyau Linux + Rosetta si requis par le builder) ;
3. Contrôle d'oMLX (clé `~/.omlx/api_key` sans saut de ligne, écoute sur `127.0.0.1` et passerelle VM, présence du modèle `OMLX_CODE_MODEL`) ;
4. Construction des images locales Go et cache OCI (`mca-platform offline-images`) ;
5. Day-0 (`mca-platform day0`), enregistrement du jeton Woodpecker, `--finalize` et `--verify` ;
6. Mise `EN PAUSE`.

---

## 4. Installation étape par étape

1. **Secrets locaux** (jamais versionnés) :
   ```bash
   mkdir -p .local/secrets
   cp config/mca.secrets.env.example .local/secrets/mca.secrets.env
   ```
   Modifiez `FORGEJO_ADMIN_PASSWORD` et `SONAR_ADMIN_PASSWORD` dans `.local/secrets/mca.secrets.env`.
2. **Images Go et cache OCI** :
   ```bash
   go -C code run ./cmd/mca-build -images-only
   mca-platform offline-images
   ```
3. **Day-0 phase 1** (idempotent et non destructif) :
   ```bash
   mca-platform day0
   ```
   Crée `mca-cluster` (`kiac`), configure la passerelle Traefik Gateway API, `coredns-custom`, `mca-node-hosts`, `/etc/hosts` (`*.mca.local`), déploie Forgejo, Argo CD, `infra-gitops` (`mca/services`), `apps-gitops`, Woodpecker, SonarQube et `mca-controller`.
4. **Jeton Woodpecker** :
   - Ouvrez http://woodpecker.mca.local et cliquez sur **Login** (`ci-admin`).
   - Ouvrez http://woodpecker.mca.local/user/cli-and-api et copiez le jeton personnel dans `.local/secrets/woodpecker-token.txt` (sans espaces superflus).
5. **Day-0 phase 2 et conformité** :
   ```bash
   mca-platform day0 --finalize
   mca-platform day0 --verify
   ```
   Attendu : `EXIT=0` et `Verdict : GO`.

---

## 5. Configuration centrale (`config/mca.env`)

| Variable | Valeur par défaut | Rôle |
|---|---|---|
| `CLUSTER_NAME` | `mca-cluster` | Nom du cluster `kiac` |
| `KUBE_CONTEXT` | `mca-cluster-context` | Contexte `kubectl` |
| `OMLX_BASE_URL` | `http://192.168.64.1:8000/v1` | Passerelle VM vers oMLX sur le Mac hôte |
| `OMLX_CODE_MODEL` | `Qwen3.5-9B-MLX-4bit` | Modèle IA de réparation du code |
| `OMLX_UI_MODEL` | `Qwen3.5-9B-MLX-4bit` | Modèle IA d'inspection visuelle UI |
| `OMLX_API_KEY_FILE` | `${HOME}/.omlx/api_key` | Fichier de clé d'API oMLX (mode `600`, sans saut de ligne) |
| `MAX_FIX_ATTEMPTS` | `3` | Plafond de tentatives de réparation IA par PR |
| `RENOVATE_INTERVAL_MINUTES` | `15` | Cadence du CronJob Renovate |
| `OSV_DB_ALERT_HOURS` | `12` | Seuil d'alerte de fraîcheur de la base OSV gardée |
| `CONTROLLER_POLL_SECONDS` | `60` | Période de la boucle de réconciliation du contrôleur |

---

## 6. Comptes développeurs (procédure manuelle)

1. Connectez-vous sur http://forgejo.mca.local avec le compte administrateur `ci-admin`.
2. Ouvrez *Administration du site → Comptes utilisateurs → Créer un compte*.
3. Ajoutez le compte comme collaborateur (droit *Write*) sur le dépôt applicatif concerné. La branche `main` reste protégée : seul `mca-controller` peut fusionner.

---

## 7. Propriété de la plateforme

L'installation enregistre un reçu local `.local/state/platform-installation.json` comparé à la ConfigMap `mca-system/mca-installation` avant toute opération destructive afin d'éviter toute confusion de dossier ou de cluster.

---

## Ce que contient `.local/`

Le Finder macOS masque les dossiers commençant par un point (`Cmd + Maj + .` pour l'afficher). `.local/` contient uniquement des données propres à la machine :

- `secrets/` : mots de passe administrateur (`mca.secrets.env`) et jetons locaux (`woodpecker-token.txt`) — **jamais versionnés ni lus par un agent** ;
- `offline-images/` : cache d'images OCI (`images.txt`, archives, `MANIFEST`) ;
- `bin/mca/` : binaires Go compilés (`darwin-arm64/`, `linux-arm64/`, `linux-amd64/`, `MANIFEST.sha256`) et références d'images `*-image.ref` ;
- `go-cache/` : cache hors ligne des modules Go (`GOMODCACHE`) ;
- `downloads/` : téléchargements volumineux de l'installation (`.dmg` oMLX, modèle IA) ;
- `backups/` : sauvegardes Forgejo (`forgejo-dump.zip`, `forgejo-db.sql`) ;
- `state/` : état de la plateforme (`mca-state.json`) et journaux locaux ;
- `build/`, `test-tmp/` : répertoires temporaires régénérables ; `mca-check` purge à chaque lancement les dossiers de `test-tmp/` inchangés depuis plus de 7 jours.
