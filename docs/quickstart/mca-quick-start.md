# Quick Start MCA (100 % Go, mono-plateforme)

Ce guide permet de démarrer une plateforme MCA de zéro sur un Mac Apple Silicon, de vérifier sa conformité et d'observer une boucle complète de Maintenance Continue Automatisée (MCO / MCS).

Présentation de MCA en [anglais](../../README.md) et en [français](../../README.fr.md).

---

## 1. Amorcer Homebrew et Go (Mac neuf)

Si Homebrew ou Go ne sont pas encore installés sur votre Mac :

```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
brew install go
```

---

## 2. Compiler les binaires Go MCA

Depuis la racine du dépôt :

```bash
go -C code run ./cmd/mca-build
export PATH="$PWD/.local/bin/mca/darwin-arm64:$PATH"
```

Vérifier les prérequis du Mac :

```bash
mca-platform setup --check
```

Le tableau de `setup --check` indique ce qui est déjà prêt et ce qui sera complété.

---

## 3. Installer la plateforme

### En une commande

```bash
mca-platform setup
```

`setup` complète les outils `config/Brewfile`, Apple `container`, oMLX + modèle local, les images OCI, le Day-0, la finalisation Woodpecker, `--verify`, puis laisse la plateforme `EN PAUSE`.

### Ou étape par étape

```bash
mkdir -p .local/secrets
cp config/mca.secrets.env.example .local/secrets/mca.secrets.env   # renseigner vos mots de passe
go -C code run ./cmd/mca-build -images-only                        # 7 images Go linux/arm64
mca-platform offline-images                                        # cache OCI local
mca-platform day0                                                  # cluster mca-cluster + services
# Copier le jeton Woodpecker depuis http://woodpecker.mca.local/user/cli-and-api dans .local/secrets/woodpecker-token.txt
mca-platform day0 --finalize
mca-platform day0 --verify                                         # EXIT=0 attendu
```

---

## 4. Mettre en service et observer la boucle MCO/MCS

Sortir de la Pause et ouvrir une PR de régression contrôlée sur `demo-app` :

```bash
mca-platform platform production
mca-platform projects test-pr demo-app
```

Observez ensuite dans votre navigateur :
- **Forgejo** : http://forgejo.mca.local (`ci-admin`) — la PR ouverte, le commit de réparation IA, les commentaires du contrôleur, la fusion fast-forward et l'issue « MCA — dette de sécurité » ;
- **Woodpecker CI** : http://woodpecker.mca.local — le pipeline central `mca-ci-step` (OSV, tests, SonarQube, Kaniko, préproduction, preuves) ;
- **SonarQube** : http://sonarqube.mca.local (`admin`) — la porte qualité `MCA` ;
- **Argo CD** : http://argocd.mca.local (`admin`) — la préproduction éphémère puis la promotion du même digest en production (`demo-app-prod`).

---

## 5. Remettre en Pause ou arrêter la plateforme

```bash
mca-platform platform pause        # suspend Renovate et les travaux automatiques
mca-platform platform stop         # arrête proprement les VM sans rien effacer
mca-platform platform start        # redémarre les VM et met à jour /etc/hosts
```

Pour piloter toutes ces actions depuis une interface terminal guidée :

```bash
mca-console --verify
mca-console
```
