# Manuel des commandes MCA

Ce document est la page de référence de toutes les commandes Go publiques de MCA, alignée 1:1 avec le catalogue de la console interactive (`code/internal/console/commands.toml`).

Toutes les commandes supposent que `.local/bin/mca/darwin-arm64` est dans votre `PATH` (après `go -C code run ./cmd/mca-build`). Elles fonctionnent aussi via `go -C code run ./cmd/<binaire>`.

**Légende des risques** : 🟢 lecture seule ou essai à blanc · 🟠 modification réversible ou opération courante · 🔴 action destructive ou irréversible (confirmation exigée).

---

## Index

| Commande | Risque | Rôle | Section |
|---|---|---|---|
| `mca-platform offline-images` | 🟠 | Télécharge les images OCI de la plateforme et construit les images locales manquantes | 1 |
| `mca-platform offline-images --check` | 🟢 | Contrôle l'intégrité du cache d'images OCI sans rien télécharger | 1 |
| `mca-platform offline-images --only ROLE` | 🟠 | Reconstruit l'image du rôle et met à jour le cache existant | 1 |
| `mca-platform offline-images --delete-builder` | 🟠 | Recrée le cache d'images après suppression du builder local | 1 |
| `mca-platform day0` | 🟠 | Installe ou réconcilie la plateforme MCA (cluster `mca-cluster`, Forgejo, Woodpecker, SonarQube, Argo CD, contrôleur) | 2 |
| `mca-platform day0 --finalize` | 🟠 | Finalise la phase 2 du Day-0 après enregistrement du jeton Woodpecker | 2.2 |
| `mca-platform day0 --verify` | 🟢 | Exécute le contrôle de conformité complet de la plateforme (verdict GO/NO-GO) | 2.3 |
| `mca-platform day0 --reconcile-projects` | 🟠 | Réaligne tous les projets déclarés sur le contrat en service | 2.4 |
| `mca-platform day0 --add-project NOM` | 🟠 | Enregistre un projet déclaré dans Forgejo, Woodpecker, Argo CD et le contrôleur | 2.4 |
| `mca-platform day0 --remove-project NOM` | 🔴 | Retire complètement un projet déclaré (Woodpecker, Forgejo, Argo CD, contrôleur) | 2.4 |
| `mca-platform day0 --resume-project NOM "RAISON"` | 🟠 | Lève l'arrêt automatique d'un projet en consignant la raison | 2.5 |
| `mca-platform day0 --renovate-preflight` | 🟠 | Exécute un essai à blanc de Renovate sans pousser de PR | 2.6 |
| `mca-platform day0 --reload ROLE` | 🟠 | Reconstruit et injecte une image, puis la publie par PR infra-gitops | 2.7 |
| `mca-platform day0 --trim-nodes` | 🟠 | Exécute `fstrim` dans les nœuds du cluster pour rendre l'espace disque au Mac | 2.8 |
| `mca-platform day0 --destroy` | 🔴 | Supprime le cluster `mca-cluster` et nettoie son contexte local | 2.9 |
| `mca-platform hosts --update-hosts` | 🟠 | Met à jour `/etc/hosts` pour `*.mca.local` avec les adresses IP courantes des VM | 2.11 |
| `mca-platform day0 --reinstall-infra-repo` | 🔴 | Réinitialise le dépôt `infra-gitops` du banc de test après confirmation (outil de développement) | 2.12 |
| `mca-platform dump [FICHIER.zip]` | 🟠 | Sauvegarde Forgejo en service dans une archive ZIP | 4.1 |
| `mca-platform restore [FICHIER.zip]` | 🔴 | Restaure Forgejo par remplacement complet depuis une archive ZIP | 4.2 |
| `mca-restore …` | 🔴 | Binaire interne de restauration Forgejo exécuté dans le pod d'aide | 4.3 |
| `mca-platform teardown [--purge-images]` | 🔴 | Désinstalle la plateforme (et purge le cache d'images si `--purge-images`) | 5.1 |
| `mca-platform teardown --check` | 🟢 | Essai à blanc de désinstallation listant ce qui serait retiré ou conservé | 5.1 |
| `mca-platform reset platform` | 🔴 | Supprime puis réinstalle la plateforme à partir du cache d'images local | 5.2 |
| `mca-platform projects status [NAME] [--json]` | 🟢 | Affiche l'état détaillé des projets déclarés et de leur déploiement | 6.1 |
| `mca-platform projects remove-declared NAME` | 🔴 | Retire un projet déclaré (hors `demo-app`) avec vérification complète | 6.1 |
| `mca-platform projects test-pr NAME [--json] [--watch]` | 🟠 | Ouvre une PR de régression contrôlée pour éprouver la boucle MCO/MCS et la réparation IA | 6.1 |
| `mca-tools etat-format FICHIER.json [--json]` | 🟢 | Met en forme un fichier d'état JSON de la plateforme | 6.4 |
| `mca-check --all` | 🟢 | Lance les 5 contrôles automatiques du dépôt (`go-vet`, `go-test`, `golangci-lint`, `check-project-rules`, `controller-doc`) | 7 |
| `mca-tools check-project-rules` | 🟢 | Vérifie la conformité du dépôt aux règles de `PROJECT_RULES.md` | 7 |
| `mca-build -verify` | 🟢 | Vérifie l'intégrité des binaires compilés (`MANIFEST.sha256`) et des images Go construites | 7 |
| `mca-llm-preflight` | 🟢 | Teste la joignabilité, la clé d'API et la réponse du serveur oMLX local | 8 |
| `mca-console` | 🟢 | Ouvre la console interactive TUI de MCA | 10 |
| `mca-console --verify` | 🟢 | Contrôle l'environnement de la console interactive (GO/NO-GO) | 10 |
| `mca-platform platform status [--json]` | 🟢 | Affiche l'état courant de la plateforme (`EN PAUSE`, `EN PRODUCTION` ou arrêtée) | 11 |
| `mca-platform platform diagnose [--json]` | 🟢 | Diagnostique toutes les couches locales (moteur, cluster, services, oMLX, contrôleur) sans rien réparer | 11 |
| `mca-platform platform pause` | 🟠 | Met la plateforme en Pause (suspend Renovate et les travaux automatiques) | 11 |
| `mca-platform platform production` | 🟠 | Met la plateforme en Production (lève la Pause et relance Renovate) | 11 |
| `mca-platform platform start [--for-pause]` | 🟠 | Redémarre la plateforme arrêtée (VM, services, mise à jour `/etc/hosts`) | 11 |
| `mca-platform platform stop` | 🔴 | Arrête proprement les VM du cluster sans rien effacer | 11 |
| `mca-platform platform stop-and-reset` | 🔴 | Remet à zéro les données de test puis arrête proprement la plateforme | 11 |
| `mca-platform platform force-stop` | 🔴 | Arrête immédiatement les VM sans attendre l'arrêt gracieux | 11 |
| `mca-platform setup` | 🟠 | Installe ou complète la plateforme complète en une commande jusqu'au verdict et à la Pause | 12 |
| `mca-platform setup --check` | 🟢 | Essai à blanc complet des prérequis Mac et de l'avancement d'installation (GO/NO-GO) | 12 |

---

## 1. Cache d'images hors ligne (`mca-platform offline-images`)

Prépare `.local/offline-images/` (archives OCI, manifeste et construction locale de `local/sonar-scanner-cli` et des images Go `local/mca-*`).

```bash
mca-platform offline-images                  # prépare ou complète le cache complet
mca-platform offline-images --check          # contrôle l'intégrité sans téléchargement
mca-platform offline-images --only ROLE       # reconstruit l'image du rôle et met à jour le cache
mca-platform offline-images --delete-builder # nettoie le builder avant reconstruction
```

Variables utiles : `config/mca.env`, `.local/bin/mca/*-image.ref`.

---

## 2. Installation Day-0 et administration du cluster (`mca-platform day0` et `hosts`)

Déploie et maintient le cluster K3s `mca-cluster` (contexte `mca-cluster-context`, domaine `*.mca.local`) via Apple `container` et `kiac`. La commande sans option est idempotente et non destructive ; elle n'efface jamais un cluster existant sans `RECREATE_CLUSTER=1` et `CONFIRM_RECREATE=mca-cluster`.

```bash
mca-platform day0
```

### 2.2 Finalisation phase 2 (`mca-platform day0 --finalize`)

Active Woodpecker après copie du jeton OAuth2 dans `.local/secrets/woodpecker-token.txt`, initialise les dépôts embarqués (`infra-gitops`, `apps-gitops`, `demo-app`) et laisse la plateforme `EN PAUSE`.

```bash
mca-platform day0 --finalize
```

### 2.3 Contrôle de conformité (`mca-platform day0 --verify`)

Vérifie nœuds, pods, applications Argo CD, endpoints HTTP (`forgejo.mca.local`, `woodpecker.mca.local`, `sonarqube.mca.local`, `argocd.mca.local`), contrôleur Go, isolation réseau (`mca-ci-step netpol-probe`), base OSV et oMLX. Retourne `EXIT=0` sur verdict `GO`.

```bash
mca-platform day0 --verify
```

### 2.4 Gestion des projets déclarés (`--reconcile-projects`, `--add-project`, `--remove-project`)

Synchronise les projets de `config/projects.yaml` (ou de la ConfigMap `mca-projects` issue d'`infra-gitops`) avec Forgejo, Woodpecker, Argo CD et le contrôleur.

```bash
mca-platform day0 --reconcile-projects
mca-platform day0 --add-project NOM
mca-platform day0 --remove-project NOM
```

`--remove-project` exige une confirmation (ou `CONFIRM_REMOVE_PROJECT=NOM` sans terminal) et retire Woodpecker d'abord, puis Forgejo, Argo CD et l'état du contrôleur.

### 2.5 Reprise d'un projet arrêté (`--resume-project`)

Lève le statut `halted` posé après un retour arrière de production et consigne la raison dans l'audit du contrôleur.

```bash
mca-platform day0 --resume-project NOM "RAISON"
```

### 2.6 Essai à blanc Renovate (`--renovate-preflight`)

Lance un Job Renovate en mode essai à blanc (`--dry-run`) afin de vérifier la configuration, la base OSV et l'accès à Forgejo sans ouvrir de PR.

```bash
mca-platform day0 --renovate-preflight
```

### 2.7 Rechargement rapide d'une image (`--reload ROLE`)

Reconstruit l'image du rôle, met à jour son archive et charge l'image dans les nœuds. La commande ouvre une PR sur `infra-gitops` qui modifie `values-published.yaml`, attend le succès d'`infra-check` et fusionne par l'API Forgejo.

```bash
mca-platform day0 --reload controller
```

Rôles pour `day0 --reload` et `offline-images --only` : `controller`, `ci-tools`, `repair-node`, `ui-runner`, `renovate` et `restore`. L'alias `--reload-controller` reste disponible.

### 2.8 Récupération d'espace disque des nœuds (`--trim-nodes`)

Exécute `fstrim` dans les VM du cluster afin de libérer l'espace disque non utilisé sur le Mac.

```bash
mca-platform day0 --trim-nodes
```

### 2.9 Suppression du cluster (`--destroy`)

Supprime le cluster `mca-cluster`, son contexte `mca-cluster-context` et ses données Kubernetes après confirmation explicite.

```bash
mca-platform day0 --destroy
```

### 2.11 Mise à jour de `/etc/hosts` (`mca-platform hosts --update-hosts`)

Associe `forgejo.mca.local`, `woodpecker.mca.local`, `sonarqube.mca.local` et `argocd.mca.local` à l'adresse IP courante du cluster (requiert le mot de passe administrateur du Mac).

```bash
mca-platform hosts --update-hosts
```

### 2.12 Réinitialisation du dépôt `infra-gitops` (`--reinstall-infra-repo`)

Outil de développement uniquement (non lançable depuis la console). Efface et recrée le dépôt `infra-gitops` dans Forgejo après confirmation `CONFIRM_REINSTALL_INFRA=mca-cluster`, puis attend la resynchronisation Argo CD.

```bash
CONFIRM_REINSTALL_INFRA=mca-cluster mca-platform day0 --reinstall-infra-repo
```

---

## 4. Sauvegarde et restauration Forgejo

### 4.1 Sauvegarde (`mca-platform dump`)

Crée une archive cohérente de Forgejo en service (dépôts, base de données, réglages). Sans chemin fourni, écrit `.local/backups/forgejo-dump.zip`.

```bash
mca-platform dump [FICHIER.zip]
```

### 4.2 Restauration (`mca-platform restore`)

Remplace intégralement les données Forgejo depuis l'archive donnée après aperçu, confirmation `RESTAURER` et sauvegarde de sécurité préalable. Détail : `docs/manuals/administrator/backup-restore.md`.

```bash
mca-platform restore [FICHIER.zip]
```

### 4.3 Moteur interne (`mca-restore`)

Binaire Go exécuté à l'intérieur du pod d'aide Kubernetes lors de la restauration (non lançable directement depuis la console).

```bash
mca-restore --help
```

---

## 5. Désinstallation et remise à zéro

### 5.1 Désinstallation (`mca-platform teardown`)

Supprime le cluster, ses disques, les jetons locaux et les entrées `/etc/hosts` après confirmation. Par défaut, le cache `.local/offline-images/` est conservé ; `--purge-images` l'efface également. `--check` liste ce qui serait retiré ou gardé sans rien modifier.

```bash
mca-platform teardown --check
mca-platform teardown [--purge-images]
```

### 5.2 Remise à zéro plateforme (`mca-platform reset platform`)

Supprime le cluster puis relance une installation Day-0 complète à partir du cache d'images local (sans retélécharger).

```bash
mca-platform reset platform
```

---

## 6. Projets et outils

### 6.1 Commandes projets (`mca-platform projects`)

Consulte l'état des projets déclarés, retire un projet déclaré hors `demo-app`, ou déclenche une PR de régression contrôlée pour éprouver la boucle MCO/MCS (réparation IA + pipeline central `mca-ci-step` + préproduction + promotion production).

```bash
mca-platform projects status [NAME] [--json]
mca-platform projects remove-declared NAME
mca-platform projects test-pr NAME [--json] [--watch]
```

Utilisez `--yes` pour confirmer en mode automatisé. Avec `--watch`, le suivi continue après la fusion jusqu'au résultat de la promotion. `--timeout DURATION` fixe le délai du suivi (15 minutes par défaut). `--json` produit un objet JSON à l'ouverture, ou un objet par ligne et par changement d'état avec `--watch`.

Le suivi renvoie 0 pour `promoted` (digest confirmé) ou `superseded` (promotion couverte par une PR suivante), 1 pour `rolled-back`, `escalated` ou `closed`, et 124 pour `timeout`.

### 6.4 Formatage d'état (`mca-tools etat-format`)

Lit un fichier JSON d'état de la plateforme (`.local/state/mca-state.json`) et l'affiche en texte lisible ou en JSON normalisé.

```bash
mca-tools etat-format FICHIER.json [--json]
```

---

## 7. Contrôles qualité et fabrication Go

Les contrôles automatiques du dépôt sont 100 % Go, hors ligne (`GOMODCACHE=$PWD/.local/go-cache GOPROXY=off`) et ne touchent pas au cluster :

```bash
mca-check --all                  # go-vet, go-test (-race -count=1), golangci-lint, check-project-rules, controller-doc
mca-tools check-project-rules    # contrôle des règles de PROJECT_RULES.md et du garde-fou 100 % Go
mca-build -verify                # vérifie MANIFEST.sha256 (15 binaires × 3 cibles) et les 7 images *-image.ref
```

Options utiles de `mca-check` : `--root DIR`, `--only <nom...>`, `--sequential`, `--list`.

---

## 8. Contrôle de l'IA locale (oMLX)

Vérifie la joignabilité du serveur oMLX, la validité de la clé (`~/.omlx/api_key`) et l'exécution d'une complétion courte sur le modèle configuré. Codes de sortie : `0` OK, `3` serveur indisponible ou clé refusée, `1` autre erreur.

```bash
mca-llm-preflight
```

---

## 10. Console interactive (`mca-console`)

Lance l'interface terminal interactive (TUI Go) regroupant état, diagnostic, exécution guidée des commandes du catalogue et lecture du manuel.

```bash
mca-console --verify   # contrôle binaire, commands.toml et all-commands.md (GO/NO-GO)
mca-console            # ouvre la console interactive
```

---

## 11. États et cycle de vie de la plateforme (`mca-platform platform`)

Pilote les états de la plateforme mono-machine `mca-cluster` :

```bash
mca-platform platform status [--json]      # état courant sans démarrer le cluster
mca-platform platform diagnose [--json]    # diagnostic complet en lecture seule (catalogue : diagnostics.md)
mca-platform platform pause                # passe EN PAUSE (suspend Renovate et les travaux auto)
mca-platform platform production           # passe EN PRODUCTION (relance Renovate et la boucle MCO/MCS)
mca-platform platform start [--for-pause]  # redémarre les VM arrêtées et les services (arrive en Pause si --for-pause)
mca-platform platform stop                 # arrête proprement les VM sans rien effacer
mca-platform platform stop-and-reset       # nettoie les artefacts de test puis arrête proprement
mca-platform platform force-stop           # arrêt immédiat des VM en cas de blocage
```

---

## 12. Installation complète en une commande (`mca-platform setup`)

Installe ou reprend l'installation complète sur un Mac Apple Silicon après amorçage de Homebrew et Go : vérification des prérequis, outils `config/Brewfile`, Apple `container`, oMLX et modèle local, cache OCI, Day-0, finalisation Woodpecker, `--verify` et mise `EN PAUSE`.

```bash
mca-platform setup --check   # essai à blanc complet (GO / NO-GO, ne modifie rien)
mca-platform setup           # installe ou complète jusqu'au verdict final
```
