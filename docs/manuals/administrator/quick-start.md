# Quick Start administrateur

Ce guide présente le chemin le plus court pour installer, vérifier et mettre en service la plateforme MCA sur Mac Apple Silicon.

Pour le détail des prérequis et de chaque option, consultez [`installation.md`](installation.md) et [`docs/manuals/commands/all-commands.md`](../commands/all-commands.md).

---

## 1. Amorcer Homebrew et Go (si absents)

```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
brew install go
```

---

## 2. Construire les binaires Go et vérifier l'environnement

```bash
go -C code run ./cmd/mca-build
export PATH="$PWD/.local/bin/mca/darwin-arm64:$PATH"
mca-platform setup --check
```

`setup --check` affiche un tableau détaillé des prérequis et rend `GO` ou `NO-GO` sans rien modifier.

---

## 3. Installer la plateforme

```bash
mca-platform setup
```

Ou étape par étape :
1. Préparer les secrets locaux : `mkdir -p .local/secrets && cp config/mca.secrets.env.example .local/secrets/mca.secrets.env` (changer les mots de passe administrateur).
2. Construire les 7 images Go `linux/arm64` : `go -C code run ./cmd/mca-build -images-only`.
3. Préparer le cache OCI : `mca-platform offline-images`.
4. Lancer le Day-0 : `mca-platform day0`.
5. Récupérer le jeton Woodpecker dans http://woodpecker.mca.local/user/cli-and-api (`ci-admin`) et le copier dans `.local/secrets/woodpecker-token.txt`.
6. Finaliser et vérifier :
   ```bash
   mca-platform day0 --finalize
   mca-platform day0 --verify
   ```

Attendu : `EXIT=0` et verdict `GO` (l'installation laisse la plateforme `EN PAUSE`).

---

## 4. Passer en Production et éprouver la boucle MCO/MCS

```bash
mca-platform platform production
mca-platform projects test-pr demo-app --yes --json
```

Vérifier ensuite l'état global ou ouvrir la console interactive :

```bash
mca-platform platform status
mca-platform platform diagnose
mca-console
```
