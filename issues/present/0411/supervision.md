# Superviser l'allègement et l'accélération de MCA (MCA-411) : confier chaque lot, puis vérifier le travail rendu

Ce document permet à un agent de supervision de faire exécuter, lot par lot (**L0 à L8**), le plan d'implémentation de MCA-411 (`plan.md`), et de vérifier objectivement chaque lot avant de passer au suivant. Le détail technique est dans `plan.md` (§1 à §3) ; ce document ne le recopie pas : il précise qui fait quoi, l'ordre des lots, les prompts autonomes à confier à l'agent d'exécution et les commandes de contrôle du superviseur.

> **Garde-fou absolu (`AGENTS.md`, règles n° 1 à n° 3)** : ce `supervision.md`, comme `plan.md`, n'est jamais un feu vert d'exécution. Rien ne démarre tant que l'utilisateur n'a pas approuvé explicitement le plan et donné le message de lancement (ou lancé un lot précis).

---

## 1. Avant de commencer

### 1.1 Prérequis à confirmer par l'utilisateur avant L0

- **Accord explicite d'exécution du plan et d'orchestration** (`AGENTS.md` §1, règles n° 1 et n° 2), exprimé dans le message de lancement (§1.2).
- **Branche unique d'implémentation** : `mca-411-alleger-et-accelerer` (déjà existante sur `origin`). Aucune autre branche et aucun worktree ne sont créés sans accord explicite (règle n° 6). Les écritures de suivi de MCA-411 (`comments.md`, `issue.md`) vivent sur `main` (MCA-341).
- **Banc de test autorisé** (valeurs issues de `config/mca.env`) : machine `MacStudio2`, cluster `kiac` **`mca-cluster`**, contexte **`mca-cluster-context`** (`kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache`), hôtes **`*.mca.local`**, serveur IA local `http://192.168.64.1:8000/v1` (`oMLX`).
- **Interdits permanents sur le banc** : jamais `RECREATE_CLUSTER=1`, `--destroy`, `mca-platform teardown`, `mca-platform reset platform`, `kiac delete cluster`, suppression de PVC, modification de `.local/backups/forgejo-dump.zip`, ni **`container system stop` / `restart` dès qu'un cluster `kiac` existe** (MCA-389).

### 1.2 Message de lancement du superviseur (à coller tel quel pour lancer le mode supervisé)

```text
Tu es le superviseur de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test). J'autorise l'exécution du plan de MCA-411 et l'orchestration pour cette tâche : tu vérifies d'abord les prérequis, puis tu confies les lots L0 à L8 décrits dans le supervision.md de MCA-411, un par un dans l'ordre, à des agents d'exécution (en t'arrêtant pour mon arbitrage si L0 conclut NO-GO sur Bearer, et en me demandant d'ouvrir une session dédiée pour les lots longs sur banc réel L7 et L8). Lis d'abord AGENTS.md, PROJECT_RULES.md §4, puis design.md, plan.md et supervision.md de MCA-411 en entier. Tu ne codes rien, tu ne corriges rien, tu ne fusionnes rien sans mon accord explicite ; tu vérifies chaque lot dans ton propre clone jetable /tmp/mca-supervision avant de confier le suivant. À chaque écart qui engage un choix nouveau, tu t'arrêtes et tu me poses la question au format d'arbitrage.
```

*(Si l'utilisateur préfère piloter directement un agent d'exécution sans superviseur, il peut coller directement le prompt du lot L0 au §4 ci-dessous.)*

### 1.3 Ce que le superviseur fait et ne fait pas

- **Fait** : vérifier les prérequis de chaque lot ; confier **un seul lot à la fois** (§2) ; rejouer lui-même toutes les commandes de vérification (§4) dans son clone jetable `/tmp/mca-supervision` ; écrire l'entrée de supervision dans le `comments.md` de MCA-411 sur `main` (§3, uniquement après la fin de session de l'exécuteur) ; pousser `main` ; rendre compte à l'utilisateur ; à la fin de L8, proposer la commande de fusion sans l'exécuter.
- **Ne fait pas** : écrire du code, corriger un test, modifier `/Users/fire/code/projects/me/MCA` pendant qu'un agent d'exécution y travaille (MCA-324), lancer `git merge`, installer un outil hôte sans accord, supprimer un PVC, lancer `container system stop`/`restart`, lire un secret (`.local/secrets/`, `~/.omlx/api_key`), ni croire un compte rendu sans l'avoir vérifié par commande.

### 1.4 Le dossier de travail du superviseur

Après chaque lot terminé et poussé par l'exécuteur sur `origin/mca-411-alleger-et-accelerer`, le superviseur vérifie **toujours** le résultat depuis son propre clone jetable `/tmp/mca-supervision` avec la recette hors ligne Go :

```bash
rm -rf /tmp/mca-supervision
git clone -q --no-hardlinks /Users/fire/code/projects/me/MCA /tmp/mca-supervision
git -C /tmp/mca-supervision fetch -q origin
git -C /tmp/mca-supervision switch -q -C mca-411-alleger-et-accelerer origin/mca-411-alleger-et-accelerer
git -C /tmp/mca-supervision log -n 5 --oneline
export GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache
export GOPROXY=off
export MCA_STATE_FILE=/tmp/mca-supervision-state.json
```

Une fois le lot vérifié et la session de l'exécuteur close, le superviseur ajoute son entrée de supervision dans le `comments.md` de MCA-411 sur `main`, commite (`MCA-411 : supervision du lot Lx, vérifié`) et pousse `origin/main`, puis supprime `/tmp/mca-supervision` à la toute fin du chantier.

---

## 2. Comment confier un lot

| Lot | Objet (`plan.md`) | Gestes utilisateur | Durée indicative | Façon de confier |
|---|---|---|---|---|
| **L0** | §3 L0 : qualification hors ligne `Biome` + `Bearer` (règles `v0.48.4`, repli `Opengrep v2`) + `Trivy config`/SBOM + `Kubeconform` dans Apple `container` (`arm64` + `amd64`) + mesure jalon par jalon `reset reset` | Aucun (arbitrage seulement si NO-GO Bearer) | 30–60 min | Sous-agent d'exécution |
| **L1** | §3 L1 : `internal/platform/ops` (`Runner` + `t.Parallel()`), `mca-build` parallélisé multi-arch, dédoublonnage `mca-worker-ui` (`3.4`), retrait `woodpecker-agent-0`, PVC `maven-cache`, `argocd-dex`/`notifications`, nettoyage `.local/test-tmp/` | Aucun | 45–90 min | Sous-agent d'exécution |
| **L2** | §3 L2 : cycle court multi-rôles, `offline-images` sans triple hachage, `day0 --verify` parallélisé/`--quick`/digest sans réexport, `projects test-pr --watch`, remise à zéro parallélisée en Go avec `fstrim` (`4.2`) et correctif R15 | Aucun | 60–90 min | Sous-agent d'exécution |
| **L3** | §3 L3 : contrat `quality.static_analysis` + migration/rejet conflit + kit hors ligne multi-arch (`arm64` + `amd64`) et image `local/mca-quality-tools` (digests `sha256:` épinglés) | Aucun | 60–90 min | Sous-agent d'exécution |
| **L4** | §3 L4 : porte qualité CI standard (`10.1`, `11.1`), intégrité (avant `install`, anti-contournement humain+IA, `store.QualityResult` pipeline+empreinte, dette) et rejeu local exact dans `mca-worker-repair` | Aucun | 60–90 min | Sous-agent d'exécution |
| **L5** | §3 L5 : couverture LCOV native en Go (`2.1`), restitution Forgejo, mesure initiale unique + réutilisation PR fusionnée, distinction « non mesurée » vs `0 %`, retrait `coverage-main` | Aucun | 45–75 min | Sous-agent d'exécution |
| **L6** | §3 L6 : `trivy config` (`Dockerfile`/manifestes), SBOM CycloneDX informatif en preuve et `Kubeconform` (schémas K3s locaux) en CI standard (`12.1`) | Aucun | 45–75 min | Sous-agent d'exécution |
| **L7** | §3 L7 : recette réelle de bascule et preuve de retour arrière sur `mca-cluster` (`MacStudio2`) : CI-5, CI-6, `tests/legacy.js`, escalade `11.1`, PANNE-3, `test-pr --watch`, R15, retour arrière avant retrait Sonar | Mot de passe Mac uniquement si `/etc/hosts` à corriger | 60–90 min | **Session ouverte par l'utilisateur** (attentes banc réel) |
| **L8** | §3 L8 : retrait complet SonarQube (`1.1`, sans suppression de PVC), rédaction `docs/architecture/security.md`, alignement manuels/docs lus par le code, `mca-check --all` final et mesures avant/après | Accord éventuel séparé si suppression de PVC souhaitée plus tard | 60–90 min | **Session ouverte par l'utilisateur** (retrait et recette finale) |

---

## 3. Entrée de supervision dans le fil de MCA-411, après chaque lot vérifié

Après chaque lot vérifié, le superviseur écrit une entrée dans le `comments.md` de MCA-411 sur `main` :
- titre : `## AAAA-MM-JJ HH:MM — <nom du superviseur> (<modèle>, supervision)` ;
- un paragraphe = une seule ligne ; chaque contrôle en `commande → résultat` (sans secret) ; mention de la machine (`scutil --get LocalHostName`), du cluster (`mca-cluster`) et du commit exact pour toute preuve réelle (MCA-361) ; verdict `GO` ou `NO-GO` ;
- commit sur `main` : `MCA-411 : supervision du lot Lx, vérifié` (≤ 72 car.), poussé aussitôt sur `origin/main`.

---

## 4. Les lots : prérequis, prompt à confier, puis vérification du superviseur

### Lot L0 — Qualification hors ligne des analyseurs et mesure de référence `reset`

**Prérequis vérifiés par le superviseur** :
- `git -C /Users/fire/code/projects/me/MCA status --short` → vide.
- `git -C /Users/fire/code/projects/me/MCA branch -r | grep mca-411-alleger-et-accelerer` → présent.
- Apple `container` disponible et cluster `mca-cluster` (`mca-cluster-context`, `*.mca.local`) joignable sans redémarrer `container system`.

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L0 : qualification hors ligne des analyseurs et mesure de référence de la remise à zéro. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-411-alleger-et-accelerer. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; design.md, reviews.md et plan.md (§1, §2.2, §3 L0) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L0 du plan de MCA-411 (qualification hors ligne dans Apple container sur arm64 et amd64 de Biome, Bearer avec règles v0.48.4, Trivy config/SBOM et Kubeconform, plus mesure de référence jalon par jalon de reset reset), sans modifier aucun code de production, et rien d'autre. »

Règles :
- Aucune modification du code de production, des manifestes GitOps ni des secrets. Les scripts/fixtures temporaires de qualification vivent exclusivement dans /tmp/mca411-l0-qualif (et le relevé durable va dans .local/state/mca411-l0-notes.txt).
- Exécute les essais Linux exclusivement via Apple `container` (jamais `container system stop` ni `restart`, MCA-389).
- Prépare le corpus reproductible de `plan.md` §3 L0 : `code/demo-app/` sain, injection `title === NaN` + variante corrigée vérifiant que le titre littéral `'NaN'` reste accepté, `tests/legacy.js`, cas `demo-vuln`, 4 failles JS/TS (XSS, injection SQL/commande, traversée de chemin, eval/exécution arbitraire) + 4 variantes corrigées + entrées innocentes + 1 trajet inter-fichiers, `Dockerfile` sain/fautif, manifeste K8s valide/invalide.
- Teste à cache vide et réseau extérieur coupé (`--network none` ou équivalent Apple `container`) sur `linux/arm64` ET `linux/amd64` : Biome v2.6.10 (règles stables `lint/correctness/*`, hors formatage/style), Bearer v2.1.3 + `bearer-rules` v0.48.4 (`--disable-version-check --disable-default-rules --external-rule-dir`), Trivy >= v0.77.0 (`trivy config` + SBOM CycloneDX sans `trivy-db`, digest/SHA-256 vérifiés, jamais `get.trivy.dev`), Kubeconform (`-strict -summary` avec schémas locaux).
- Relève pour chaque outil et architecture : SHA-256 vérifié, durée, pic RAM, détections exactes (règle, fichier, ligne), faux positifs, et comparaison avec la référence SonarQube. Si Bearer échoue aux critères GO (réseau coupé ou cas cœur manqué), qualifie immédiatement le repli Opengrep v2.1.0 en précisant provenance et licence du pack de règles.
- Mesure aussi sur le banc `MacStudio2` (cluster `mca-cluster`, contexte `mca-cluster-context`, hôtes `*.mca.local`, état initial relevé puis rétabli) la durée jalon par jalon de `MCA_JALONS=1 mca-platform reset reset` (sans détruire le cluster ni toucher `.local/backups/forgejo-dump.zip`).
- Consigne tous les résultats chiffrés (machine, cluster, commit, architectures, émulation éventuelle) dans `.local/state/mca411-l0-notes.txt`, nettoie `/tmp/mca411-l0-qualif`, laisse `git status --short` vide et n'écris pas dans `comments.md` sur la branche de code (transmets la synthèse structurée prête à reporter au superviseur).
- Si la réalité contredit le plan, suspendre et consigner le fait pour le superviseur.

Vérifiable à la fin : fichier `.local/state/mca411-l0-notes.txt` complet avec tableau comparatif arm64/amd64, verdict GO ou NO-GO argumenté pour chaque outil, relevé jalon par jalon de `reset reset`, `git status --short` vide.

Puis arrête-toi et rends un compte rendu en français : résultats vérifiés, verdict GO/NO-GO, écarts éventuels et commandes lancées. Ne commence pas le lot suivant.
```

**Vérification du superviseur** :
1. `git -C /Users/fire/code/projects/me/MCA status --short` → vide (aucune altération du dépôt).
2. `test -s /Users/fire/code/projects/me/MCA/.local/state/mca411-l0-notes.txt` → présent, contenant les preuves `arm64` ET `amd64`, réseau coupé, les SHA-256 des binaires/règles, le comportement `'NaN'` littéral, les 4 failles + variantes corrigées + témoins sains, et le relevé `reset reset`.
3. Vérifier l'état du cluster (`mca-platform platform status`).
4. Si `NO-GO` sur Bearer → **arrêt et arbitrage utilisateur** avant L3. Si `GO` → reporter la synthèse dans le `comments.md` de MCA-411 sur `main`, commiter et pousser.

---

### Lot L1 — Accélération tests Go, `mca-build` multi-arch et nettoyage d'empreinte

**Prérequis vérifiés par le superviseur** :
- Lot L0 validé (`GO`) dans `comments.md`.
- `git -C /Users/fire/code/projects/me/MCA status --short` → vide.

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L1 : accélération des tests Go (`internal/platform/ops`), parallélisation de `mca-build` multi-arch, dédoublonnage `mca-worker-ui` (3.4) et nettoyage d'empreinte (C2, C3, C5). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-411-alleger-et-accelerer. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; design.md (§3 Axes A/B/C, §5.1 décisions 3.4 et 7.1) et plan.md (§2.7, §3 L1) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L1 du plan de MCA-411 (parallélisation `internal/platform/ops` avec Runner injectable, parallélisation `mca-build` multi-arch, alignement `playwright-core` sur `mca-worker-ui` en gardant les 3 navigateurs officiels, retrait de `woodpecker-agent-0`, PVC `maven-cache`, `argocd-dex-server` et `argocd-notifications-controller`, et purge automatique des résidus `.local/test-tmp/`), avec ses tests et ses documents, et rien d'autre. »

Règles :
- Travaille uniquement sur la branche `mca-411-alleger-et-accelerer` (jamais sur `main`).
- Un sujet réglé et vérifié = un commit `MCA-411 : …` de 72 caractères au plus, poussé aussitôt sur `origin/mca-411-alleger-et-accelerer`.
- Aucun test ne doit écrire dans `.local/state/mca-state.json` (exporter `MCA_STATE_FILE=/tmp/mca411-l1-state.json`).
- Dans `internal/platform/ops` : injecter une interface `Runner`, remplacer les forks `/bin/sh` + `t.Setenv("PATH", ...)` dans les tests unitaires sans retirer aucun scénario testé, activer `t.Parallel()`.
- Dans `code/cmd/mca-build` : paralléliser la compilation tout en gardant par défaut les 3 cibles (`darwin/arm64`, `linux/arm64`, `linux/amd64` pour `miniserver`) et ajouter les filtres rapides locaux.
- Dans `code/cmd/mca-worker-ui/Dockerfile` et `code/images/` : conserver les 3 navigateurs officiels (Chromium, Firefox, WebKit) et supprimer uniquement le second Chromium dupliqué (alignement `playwright-core` entre `@playwright/test` et `@playwright/mcp`).
- Retirer `woodpecker/woodpecker-agent-0`, le PVC orphelin `woodpecker/maven-cache`, et désactiver `argocd-dex-server` et `argocd-notifications-controller` dans `RenderArgoCDValues()`.
- Nettoyer `.local/test-tmp/` (résidu `mca-256-go-build`) et ajouter un nettoyage des dossiers temporaires obsolètes.
- Interdits propres au lot : aucune fusion, aucune modification du cluster, aucun secret lu, aucun retrait SonarQube.
- Lancer uniquement les contrôles ciblés touchés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off`) : `go -C code test -race -count=1 ./internal/platform/ops ./internal/platform/day0 ./cmd/mca-build`, `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules`, et `go -C code run ./cmd/mca-build -verify`. Ne pas lancer `mca-check --all` tant que ce n'est pas demandé.
- Consigner les chronométrages mesurés avant/après dans `.local/state/mca411-l1-notes.txt`.
- À la fin comme à tout arrêt : tout commiter et pousser ; `git status --short` et `git log @{u}..` vides, dits dans le compte rendu.
- Si la réalité contredit le plan, suspendre et consigner le fait pour le superviseur.

Vérifiable à la fin : commits poussés sur `origin/mca-411-alleger-et-accelerer`, `go -C code test -race -count=1 ./internal/platform/ops` vert avec durée mesurée réduite, `mca-build` 3 cibles + `-verify` verts, image `local/mca-worker-ui` contenant exactement 1 Chromium + Firefox + WebKit, `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : commits, mesures avant/après, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** (dans `/tmp/mca-supervision` avec `GOMODCACHE` et `GOPROXY=off`) :
1. `time go -C /tmp/mca-supervision/code test -race -count=1 ./internal/platform/ops ./internal/platform/day0 ./cmd/mca-build` → `PASS`, gain net mesuré sur `internal/platform/ops`.
2. `go -C /tmp/mca-supervision/code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules` → `EXIT=0`.
3. `go -C /tmp/mca-supervision/code run ./cmd/mca-build && go -C /tmp/mca-supervision/code run ./cmd/mca-build -verify` → `EXIT=0`, 3 architectures présentes dont `linux-amd64`.
4. Vérifier dans le Dockerfile/lockfiles de `mca-worker-ui` l'absence de double Chromium et la présence des 3 navigateurs officiels.

---

### Lot L2 — Cycle court multi-rôles, `offline-images`, `day0 --verify`, `test-pr --watch` et remise à zéro `4.2` + R15

**Prérequis vérifiés par le superviseur** :
- Lot L1 vérifié (`GO`) et entrée de supervision consignée sur `main`.
- Cluster `mca-cluster` sain (`mca-platform platform status`).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L2 : cycle court multi-rôles, optimisation `offline-images` et `day0 --verify`, `projects test-pr --watch`, remise à zéro parallélisée en Go avec `fstrim` (4.2) et correctif R15. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-411-alleger-et-accelerer. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; design.md (§3 Axes B/C/D, §5.1 décision 4.2), reviews.md (section R15 et documentation vérifiée par le code) et plan.md (§2.7, §3 L2) de MCA-411.

Accord de l'utilisateur : « J'autorise l'exécution du lot L2 du plan de MCA-411 (cycle court multi-rôles corrigeant `src-<hash>`, suppression triple hachage et `container builder stop`, parallélisation `day0 --verify` + `--quick` + comparaison digest sans export 2,1 Go, non-injection des images de base de build, `projects test-pr --watch`, parallélisation Go de la remise à zéro avec `fstrim` systématique et correctif R15), avec ses tests et ses documents (`commands.toml` et `all-commands.md` alignés), et rien d'autre. »

Règles :
- Travaille uniquement sur la branche `mca-411-alleger-et-accelerer` (jamais sur `main`).
- Un sujet réglé et vérifié = un commit `MCA-411 : …` de 72 caractères au plus, poussé aussitôt sur `origin/mca-411-alleger-et-accelerer`.
- Écrire d'abord les tests Go unitaires pour : l'ordre R15 (`preuvesSupprimer` avant `recetteVerifierVierge`), la protection stricte de `ci-admin/mca` et des preuves hors recette, la propagation complète d'erreurs, la comparaison de digest sans export massif dans `storeMatchesArchive`, `--only` multi-rôles, et `projects test-pr --watch`.
- Conserver `fstrim` systématique dans `reset reset` et `platform stop-and-reset`, exécuté en parallèle sur les nœuds en Go (`errgroup`).
- Mettre à jour `code/internal/console/commands.toml`, `docs/manuals/commands/all-commands.md` et `docs/manuals/administrator/controller-short-cycle.md` dans le même commit que les nouvelles options CLI (en anglais US standard).
- Mesurer sur `MacStudio2` (cluster `mca-cluster`, contexte `mca-cluster-context`, hôtes `*.mca.local`) les durées avant/après de `MCA_JALONS=1 mca-platform day0 --verify`, `--verify --quick`, du cycle court et de `MCA_JALONS=1 mca-platform reset reset`, et consigner dans `.local/state/mca411-l2-notes.txt`.
- Interdits propres au lot : aucune fusion, jamais `container system stop`/`restart`, aucun secret lu, aucune recréation de cluster ni suppression de PVC.
- Contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off`, `MCA_STATE_FILE=/tmp/mca411-l2-state.json`) : `go -C code test -race -count=1 ./internal/platform/... ./internal/console`, `go -C code run ./cmd/mca-console --verify --root "$PWD"`, `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules`.
- À la fin comme à tout arrêt : tout commiter et pousser ; `git status --short` et `git log @{u}..` vides.

Vérifiable à la fin : commits poussés, tests ciblés et `mca-console --verify` verts, mesures réelles consignées dans `.local/state/mca411-l2-notes.txt`, `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : commits, mesures avant/après, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** :
1. Dans `/tmp/mca-supervision` : `go -C /tmp/mca-supervision/code test -race -count=1 ./internal/platform/... ./internal/console` → `PASS`.
2. `go -C /tmp/mca-supervision/code run ./cmd/mca-console --verify --root /tmp/mca-supervision` → `EXIT=0`.
3. `go -C /tmp/mca-supervision/code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules` → `EXIT=0`.
4. Vérifier dans `.local/state/mca411-l2-notes.txt` les jalons chronométrés réels (`day0 --verify`, `--quick`, cycle court, `reset reset`) et le bon fonctionnement de R15.

---

### Lot L3 — Contrat projet (`quality.static_analysis`) et kit hors ligne multi-arch (`arm64` + `amd64`)

**Prérequis vérifiés par le superviseur** :
- Lots L0, L1, L2 validés (`GO`).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L3 : contrat projet `quality.static_analysis` + migration et kit hors ligne multi-architectures (`linux/arm64` + `linux/amd64`). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-411-alleger-et-accelerer. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; plan.md (§2.1, §2.2, §3 L3) et `.local/state/mca411-l0-notes.txt`.

Accord de l'utilisateur : « J'autorise l'exécution du lot L3 du plan de MCA-411 (migration contrat `quality.sonar` vers `quality.static_analysis` avec compatibilité transitoire et rejet des conflits, épinglage SHA-256 des outils qualifiés en L0, construction image `local/mca-quality-tools` et partage des versions dans `local/mca-worker-repair`, et support complet multi-arch `arm64`/`amd64` dans `mca-build`/`offline-images`/`oci`/`verify_images`), avec ses tests, et rien d'autre. »

Règles :
- Travaille uniquement sur la branche `mca-411-alleger-et-accelerer` (jamais sur `main`).
- Un sujet réglé et vérifié = un commit `MCA-411 : …` de 72 caractères au plus, poussé aussitôt sur `origin/mca-411-alleger-et-accelerer`.
- Écrire d'abord les tests Go pour : ancien contrat `quality.sonar` absent/actif/inactif/exclusions, nouveau contrat `quality.static_analysis`, rejet d'un conflit ancien+nouveau, lecture de l'historique d'état/dette existant, sélection d'architecture `arm64`/`amd64`, empreintes SHA-256 du paquet de règles, refus d'archive altérée ou d'architecture erronée.
- Épingler strictement tous les binaires et packs de règles validés en L0 par version + SHA-256 (jamais de tag mutable, jamais `get.trivy.dev`). Conserver les notices de licence (dont ELv2 si Bearer retenu).
- Vérifier l'import et l'exécution de `local/mca-quality-tools` et `local/mca-worker-repair` dans Apple `container` sur `linux/arm64` ET `linux/amd64`, cache d'analyse vide, réseau extérieur coupé. Consigner les preuves dans `.local/state/mca411-l3-notes.txt`.
- Interdits propres au lot : aucune fusion, ne pas modifier le cluster `mca-cluster`, ne pas supprimer SonarQube, jamais `container system stop`/`restart`, aucun secret lu, aucune archive `.tar` commitée dans Git.
- Contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off`, `MCA_STATE_FILE=/tmp/mca411-l3-state.json`) : `go -C code test -race -count=1 ./internal/core ./internal/store ./internal/cistep ./internal/platform/oci ./internal/platform/ops ./internal/platform/day0 ./cmd/mca-build` et `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules`.
- À la fin comme à tout arrêt : tout commiter et pousser ; `git status --short` et `git log @{u}..` vides.

Vérifiable à la fin : commits poussés, tests ciblés verts, preuves hors ligne `arm64` + `amd64` dans `.local/state/mca411-l3-notes.txt`, `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : commits, preuves multi-arch, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** :
1. Dans `/tmp/mca-supervision` : `go -C /tmp/mca-supervision/code test -race -count=1 ./internal/core ./internal/store ./internal/cistep ./internal/platform/oci ./internal/platform/ops ./internal/platform/day0 ./cmd/mca-build` → `PASS`.
2. `go -C /tmp/mca-supervision/code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules` → `EXIT=0`.
3. Vérifier l'absence de `.tar` ou de secret dans `git diff --stat main..HEAD` et la présence des preuves `arm64` + `amd64` hors réseau dans `.local/state/mca411-l3-notes.txt`.

---

### Lot L4 — Porte qualité CI standard (`10.1`, `11.1`), intégrité et rejeu local IA

**Prérequis vérifiés par le superviseur** :
- Lot L3 validé (`GO`).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L4 : porte qualité CI standard (10.1), escalade failles de code graves (11.1), intégrité anti-contournement humain+IA et rejeu local exact dans `mca-worker-repair`. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-411-alleger-et-accelerer. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; plan.md (§2.3, §2.4, §3 L4) et `docs/architecture/controller.md`.

Accord de l'utilisateur : « J'autorise l'exécution du lot L4 du plan de MCA-411 (placement de `quality-gate` avant `install`/tests en lecture seule avec config plateforme, blocage des directives de contournement pour PR humaines et patches IA, enrichissement `store.QualityResult` avec numéro de pipeline et empreinte politique, escalade 11.1 sur failles critiques en mode `security-first`, solde de dette fiable, rejeu local dans `mca-worker-repair` et alignement de `docs/architecture/controller.md`), avec ses tests, et rien d'autre. »

Règles :
- Travaille uniquement sur la branche `mca-411-alleger-et-accelerer` (jamais sur `main`).
- Un sujet réglé et vérifié = un commit `MCA-411 : …` de 72 caractères au plus, poussé aussitôt sur `origin/mca-411-alleger-et-accelerer`.
- Écrire d'abord les tests Go pour : modes strict et `security-first` (`bug` toléré en dégradé vs `security_critical` escaladé selon 11.1), rapport absent/illisible/0 fichier analysé (`unavailable`), fausse preuve candidate, directives de suppression (`// NOSONAR`, `biome-ignore`, `bearer:disable`, `nosemgrep`, `trivy:ignore`) sur PR humaine ET sur patch IA (`integrity_violation`), réponse tardive et 2 exécutions du même SHA, solde de dette refusé si `disabled`/`unavailable`, et boucle de réparation simulée de bout en bout (résultat propre, défaut persistant, moteur indisponible, patch hors périmètre, conservation du titre littéral `'NaN'` en CI-5).
- Mettre à jour `docs/architecture/controller.md` dans le même commit si les routes ou états changent.
- Interdits propres au lot : aucune fusion, ne pas toucher le cluster, ne pas retirer SonarQube, aucun secret lu.
- Contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off`, `MCA_STATE_FILE=/tmp/mca411-l4-state.json`) : `go -C code test -race -count=1 ./internal/core ./internal/cistep ./internal/controller ./internal/worker` et `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc`.
- À la fin comme à tout arrêt : tout commiter et pousser ; `git status --short` et `git log @{u}..` vides.

Vérifiable à la fin : commits poussés, tests ciblés et `controller-doc` verts, `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : commits, cas couverts, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** :
1. Dans `/tmp/mca-supervision` : `go -C /tmp/mca-supervision/code test -race -count=1 ./internal/core ./internal/cistep ./internal/controller ./internal/worker` → `PASS`.
2. `go -C /tmp/mca-supervision/code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc` → `EXIT=0`.

---

### Lot L5 — Couverture LCOV native en Go (`2.1`)

**Prérequis vérifiés par le superviseur** :
- Lot L4 validé (`GO`).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L5 : lecteur de couverture LCOV natif en Go (2.1), restitution Forgejo et suppression du doublon `coverage-main`. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-411-alleger-et-accelerer. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; plan.md (§2.5, §3 L5) et `code/demo-app/package.json`.

Accord de l'utilisateur : « J'autorise l'exécution du lot L5 du plan de MCA-411 (lecteur LCOV pur Go dans `mca-ci-step`, distinction « non mesurée » vs vrai `0 %`, résumé Forgejo + détail fichier/ligne durable, mesure initiale unique à l'inscription puis réutilisation du rapport de PR fusionnée et retrait du doublon `coverage-main` après vérification de la suite de tests `demo-app`), avec ses tests, et rien d'autre. »

Règles :
- Travaille uniquement sur la branche `mca-411-alleger-et-accelerer` (jamais sur `main`).
- Un sujet réglé et vérifié = un commit `MCA-411 : …` de 72 caractères au plus, poussé aussitôt sur `origin/mca-411-alleger-et-accelerer`.
- Aucun outil externe (`octocov` écarté) ; 100 % Go dans `code/internal/cistep/`.
- Écrire d'abord les tests Go pour : LCOV valide, fichiers dupliqués, vrai `0 %` (`LF > 0, LH == 0`), absent/vide/invalide (`non mesurée`), indépendance totale vis-à-vis de `build.test` (informatif, jamais bloquant), fusion fast-forward au même SHA, expiration preuve PR avec conservation durable de la dernière mesure `main`, et référence initiale `mainVerify` sans PR.
- Vérifier explicitement que la commande de tests avec couverture de `code/demo-app/` exécute exactement la même suite que `npm test` avant de supprimer le second passage `coverage-main`.
- Interdits propres au lot : aucune fusion, ne pas toucher le cluster, ne pas retirer SonarQube, aucun secret lu.
- Contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off`, `MCA_STATE_FILE=/tmp/mca411-l5-state.json`) : `go -C code test -race -count=1 ./internal/core ./internal/cistep ./internal/controller ./internal/store` et `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc`.
- À la fin comme à tout arrêt : tout commiter et pousser ; `git status --short` et `git log @{u}..` vides.

Vérifiable à la fin : commits poussés, tests ciblés verts, `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : commits, cas couverts, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** :
1. Dans `/tmp/mca-supervision` : `go -C /tmp/mca-supervision/code test -race -count=1 ./internal/core ./internal/cistep ./internal/controller ./internal/store` → `PASS`.
2. `go -C /tmp/mca-supervision/code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc` → `EXIT=0`.

---

### Lot L6 — Contrôles complémentaires CI standard (`12.1`) : `trivy config`, SBOM CycloneDX et `Kubeconform`

**Prérequis vérifiés par le superviseur** :
- Lot L5 validé (`GO`).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L6 : intégration CI standard de `trivy config`, génération de SBOM CycloneDX informatif en preuve et validation de schémas Kubernetes par `Kubeconform` (décision 12.1). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-411-alleger-et-accelerer. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; plan.md (§2.2, §2.6, §3 L6).

Accord de l'utilisateur : « J'autorise l'exécution du lot L6 du plan de MCA-411 (intégration en CI standard hors ligne de `trivy config` sur `Dockerfile` et manifestes, génération SBOM CycloneDX informatif archivé en preuve et validation `Kubeconform` des manifestes Kubernetes, sans `trivy image` ni `trivy-db`), avec ses tests, et rien d'autre. »

Règles :
- Travaille uniquement sur la branche `mca-411-alleger-et-accelerer` (jamais sur `main`).
- Un sujet réglé et vérifié = un commit `MCA-411 : …` de 72 caractères au plus, poussé aussitôt sur `origin/mca-411-alleger-et-accelerer`.
- Aucun `trivy image`, aucune `trivy-db` (hors périmètre MCA-411, suivi dans MCA-413), aucun accès réseau en exécution (`--skip-check-update --offline-scan --skip-version-check --disable-telemetry`, schémas locaux pour `Kubeconform`).
- Le SBOM CycloneDX est 100 % informatif (jamais bloquant) et archivé en preuve associée au digest `sha256:`.
- Écrire d'abord les tests Go pour : `Dockerfile` sain vs fautif, manifeste K8s valide vs invalide, génération SBOM + non-blocage si erreur SBOM, et preuve d'exécution hors ligne dans Apple `container` (`arm64` + `amd64`) consignée dans `.local/state/mca411-l6-notes.txt`.
- Interdits propres au lot : aucune fusion, ne pas toucher le cluster, ne pas retirer SonarQube, jamais `container system stop`/`restart`, aucun secret lu.
- Contrôles ciblés (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off`, `MCA_STATE_FILE=/tmp/mca411-l6-state.json`) : `go -C code test -race -count=1 ./internal/core ./internal/cistep ./internal/controller` et `go -C code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc`.
- À la fin comme à tout arrêt : tout commiter et pousser ; `git status --short` et `git log @{u}..` vides.

Vérifiable à la fin : commits poussés, tests ciblés verts, preuves hors ligne dans `.local/state/mca411-l6-notes.txt`, `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : commits, preuves, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** :
1. Dans `/tmp/mca-supervision` : `go -C /tmp/mca-supervision/code test -race -count=1 ./internal/core ./internal/cistep ./internal/controller` → `PASS`.
2. `go -C /tmp/mca-supervision/code run ./cmd/mca-check --only go-vet,golangci-lint,check-project-rules,controller-doc` → `EXIT=0`.
3. Vérifier dans `.local/state/mca411-l6-notes.txt` les preuves hors réseau `arm64` + `amd64` et l'absence totale de `trivy-db`.

---

### Lot L7 — Recette réelle de bascule et preuve de retour arrière sur `mca-cluster` (avant retrait Sonar)

**Prérequis vérifiés par le superviseur** :
- Lots L0 à L6 validés (`GO`).
- État initial du banc `MacStudio2` / `mca-cluster` relevé (à rétablir en fin de lot).
- Session dédiée ouverte par l'utilisateur (attentes longues sur banc réel).

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L7 : recette réelle de bascule et preuve de retour arrière sur le banc `MacStudio2` avant tout retrait de SonarQube. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-411-alleger-et-accelerer. Tu ne lis et n'écris que dans ce dossier et dans /tmp.
Banc autorisé (`config/mca.env`) : machine `MacStudio2`, cluster `kiac` `mca-cluster`, contexte `mca-cluster-context` (`kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache`), hôtes `*.mca.local`, oMLX `http://192.168.64.1:8000/v1`.

À lire d'abord, en entier : AGENTS.md (§2 inclus) ; PROJECT_RULES.md §4 ; `.claude/skills/cluster-health/SKILL.md` ; plan.md (§3 L7) et reviews.md (section Risques).

Accord de l'utilisateur : « J'autorise l'exécution du lot L7 du plan de MCA-411 (recette réelle de bascule vers la nouvelle chaîne qualité/couverture/Trivy-config/SBOM/Kubeconform, essais CI-5, CI-6, tests/legacy.js, escalade 11.1, PANNE-3, R15, test-pr --watch et preuve de retour arrière sur mca-cluster, sans supprimer SonarQube ni aucun PVC), et rien d'autre. »

Règles :
- Avant toute action sur le cluster, appliquer le skill `cluster-health` et noter l'état initial (ex. `Pause` ou `Production`) pour le rétablir à la fin.
- Interdits absolus : jamais `RECREATE_CLUSTER=1`, `--destroy`, `teardown`, `reset platform`, `kiac delete cluster`, suppression de PVC, modification de `.local/backups/forgejo-dump.zip`, ni `container system stop`/`restart` (MCA-389).
- Reconstruire les images locales nécessaires, mettre à jour le banc via le cycle court / `infra-gitops` et exécuter les 9 preuves listées dans `plan.md` §3 L7 (`offline-images --check`, `day0 --verify`, CI-5 avec vérification du titre littéral `'NaN'` et rejeu local IA, CI-6 + contre-preuve humaine, PR sécurité sur `tests/legacy.js` + escalade `11.1`, PANNE-3, `projects test-pr demo-app --yes --watch`, R15 avec `fstrim` et intégrité des preuves hors recette, puis preuve de retour à la révision GitOps précédente avant remise en état basculé).
- Annuler toute modification temporaire sur le cluster et consigner toutes les preuves réelles (machine `scutil --get LocalHostName`, cluster `mca-cluster`, commit exact, durées mesurées, digests promus, captures de verdict) dans `.local/state/mca411-l7-notes.txt`.
- Si une correction de code s'impose pendant la recette, commiter sur `mca-411-alleger-et-accelerer` (`MCA-411 : …`, ≤ 72 car.) et pousser aussitôt.
- À la fin comme à tout arrêt : rétablir l'état trouvé du cluster, tout commiter et pousser ; `git status --short` et `git log @{u}..` vides.

Vérifiable à la fin : `.local/state/mca411-l7-notes.txt` avec les 9 preuves réelles datées et chronométrées (dont le retour arrière réussi), `day0 --verify` = 0, cluster rétabli, `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : preuves observées, durées mesurées, corrections éventuelles et état du cluster. Ne commence pas le lot L8.
```

**Vérification du superviseur** :
1. Relire toutes les preuves dans `.local/state/mca411-l7-notes.txt` (9 points de `plan.md` §3 L7 complets, banc + cluster + commit nommés).
2. Vérifier `mca-platform day0 --verify` = 0 et `mca-platform platform status`.
3. Si un seul point manque ou échoue → `NO-GO` sur L8 tant que l'écart n'est pas résolu.

---

### Lot L8 — Retrait complet de SonarQube (`1.1`), documentation sécurité (`docs/architecture/security.md`) et clôture

**Prérequis vérifiés par le superviseur** :
- GO formel du superviseur sur le lot **L7** consigné dans `comments.md` sur `main`.
- Session dédiée ouverte par l'utilisateur.

**Prompt**

```text
Tu es l'IA d'exécution de MCA-411 (Alléger MCA et accélérer les cycles de développement et de test), lot L8 : retrait complet de SonarQube (1.1), rédaction du document de référence sécurité `docs/architecture/security.md`, mise à jour de toute la documentation, `mca-check --all` final et relevé complet avant/après. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-411-alleger-et-accelerer. Tu ne lis et n'écris que dans ce dossier et dans /tmp.
Banc autorisé (`config/mca.env`) : machine `MacStudio2`, cluster `kiac` `mca-cluster`, contexte `mca-cluster-context`, hôtes `*.mca.local`.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md (§4, §5, §8) ; plan.md (§2.8, §3 L8), design.md (§4) et reviews.md (section Documentation vérifiée par le code).

Accord de l'utilisateur : « J'autorise l'exécution du lot L8 du plan de MCA-411 (retrait complet de SonarQube dans le code, les manifestes et les outils sans suppression irréversible des PVC existants, rédaction de `docs/architecture/security.md`, alignement de tous les manuels et documents lus par le code, exécution de `mca-check --all` final et relevé mesuré avant/après), et rien d'autre. »

Règles :
- Travaille uniquement sur la branche `mca-411-alleger-et-accelerer` (jamais sur `main`).
- Un sujet réglé et vérifié = un commit `MCA-411 : …` de 72 caractères au plus, poussé aussitôt sur `origin/mca-411-alleger-et-accelerer`.
- Écrire d'abord les tests de rendu d'une installation neuve ET d'une mise à niveau depuis SonarQube 25.1 sans dépendance résiduelle à SonarQube.
- Ne supprimer **aucun PVC existant** sur le cluster (geste irréversible réservé à une demande distincte de l'utilisateur).
- Rédiger `docs/architecture/security.md` selon `plan.md` §2.8 : fonctionnel d'abord puis technique, schéma Mermaid, matrice précise des 4 couches (couvert vs non couvert avec renvoi explicite vers MCA-413 pour `trivy image`, justification de l'écartement de Gitleaks et des opérateurs permanents), défense en profondeur de la plateforme, arbitrages sécurité actés (`11.1`, `SSALv1`, `CVE-2026-33634`) et contrôles d'exploitation.
- Mettre à jour `docs/manuals/administrator/business-rules.md`, `docs/manuals/administrator/diagnostics.md`, `docs/manuals/commands/all-commands.md` + `code/internal/console/commands.toml`, `docs/architecture/controller.md`, `docs/architecture/overview.md`, `docs/manuals/developer/ai-repair.md`, `docs/vision.md` et `PROJECT_RULES.md` §5 (uniquement si un document d'architecture y est listé ; note : les modifications de `PROJECT_RULES.md` se signalent au superviseur pour report sur `main` afin de respecter MCA-341).
- Exécuter les contrôles obligatoires finaux (`GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off`, `MCA_STATE_FILE=/tmp/mca411-l8-state.json`) :
  - `go -C code run ./cmd/mca-console --verify --root "$PWD"`
  - `go -C code test -race -count=1 ./internal/tools/diagnostichelper`
  - `L=$(mktemp /tmp/mca-check.XXXXXX); go -C code run ./cmd/mca-check --all > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC" "$L"` -> attendu `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`.
- Relever sur `MacStudio2` / `mca-cluster` tous les indicateurs mesurables avant/après de `design.md` §4 (`kubectl top pods -A`, `du -sh .local/offline-images`, temps de démarrage pod le plus lent, durée `mca-check --all`, durée `day0 --verify`, cycle court, `reset reset`, `projects test-pr --watch`) et les enregistrer dans `.local/state/mca411-l8-notes.txt`.
- Interdits propres au lot : aucune fusion (`git merge`), aucune suppression de PVC, jamais `container system stop`/`restart`, aucun secret lu.
- À la fin comme à tout arrêt : rétablir l'état trouvé du cluster, tout commiter et pousser ; `git status --short` et `git log @{u}..` vides.

Vérifiable à la fin : zéro référence active résiduelle à SonarQube dans `code/` et `config/`, `docs/architecture/security.md` complet, `mca-console --verify` et `mca-check --all` verts, tableau avant/après mesuré dans `.local/state/mca411-l8-notes.txt`, `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : commits, résultats `mca-check --all`, tableau comparatif avant/après mesuré, chaque fichier modifié et pourquoi. Ne fusionne pas.
```

**Vérification du superviseur** (dans `/tmp/mca-supervision` avec `GOMODCACHE` et `GOPROXY=off`) :
1. `L=$(mktemp /tmp/mca-check.XXXXXX); go -C /tmp/mca-supervision/code run ./cmd/mca-check --all > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC" "$L"` → `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`.
2. `go -C /tmp/mca-supervision/code run ./cmd/mca-console --verify --root /tmp/mca-supervision` → `EXIT=0`.
3. `grep -rn -i sonar /tmp/mca-supervision/code/ /tmp/mca-supervision/config/` → vérifier qu'il ne reste aucune dépendance active (seulement éventuelles mentions de migration/rejet explicite si conservées).
4. Relire `/tmp/mca-supervision/docs/architecture/security.md` (présence des 4 couches, angle mort MCA-413, défense en profondeur, arbitrages).
5. Vérifier le tableau mesuré avant/après dans `.local/state/mca411-l8-notes.txt`.

---

## 5. Fin de chantier et clôture

1. Supprimer le clone jetable `/tmp/mca-supervision` et les fichiers temporaires `/tmp/mca-supervision-state.json`.
2. Reporter dans le `comments.md` de MCA-411 sur `main` le tableau comparatif final avant/après (avec machine, cluster et commit) et les preuves de `mca-check --all`.
3. **Ne jamais fusionner automatiquement** (`AGENTS.md` §1) : présenter le compte rendu final à l'utilisateur et proposer explicitement la commande de fusion en attendant son accord :
   ```bash
   git switch main && git merge --no-ff mca-411-alleger-et-accelerer && git push origin main
   ```
4. Une fois la fusion approuvée et réalisée par l'utilisateur (ou sur son ordre explicite) : cocher toutes les cases d'« Attendu » dans `issue.md`, retirer l'étiquette `in progress` (commit dédié sur `main`), déplacer le dossier de MCA-411 dans `past/` dans un **commit qui ne fait que déplacer** (`PROJECT_RULES.md` §4.1), pousser `main`, puis supprimer la branche `mca-411-alleger-et-accelerer` sur demande explicite.
