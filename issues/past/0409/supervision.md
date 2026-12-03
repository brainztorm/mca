# Superviser la séparation du projet MCA (v2 — MCA-408 / MCA-409) : confier chaque lot, puis vérifier le travail rendu

Ce document permet à un agent de supervision de faire exécuter, lot par lot (**L1 à L7c**, puis publication initiale **L8**), la version 2 exécutable du plan de séparation de MCA vers le projet autonome **MCA** (`plan.md`), et de vérifier lui-même chaque lot avant de passer au suivant. Le quoi-faire détaillé est dans `plan.md` (§1 à §3) ; ce document ne le recopie pas : il précise qui fait quoi, dans quel ordre, quels prompts confier à l'agent d'exécution et quelles commandes rejouer pour vérifier objectivement le résultat.

> **État de cette version (v2)** : **prête pour exécution** après accord explicite de l'utilisateur (les 16 arbitrages de `design.md` sont clos et toutes les corrections de `reviews.md` sont intégrées).

> **Garde-fou absolu (`AGENTS.md`, règles n° 1 à n° 3)** : ce `supervision.md`, comme `plan.md`, n'est jamais un feu vert d'exécution. Rien ne démarre tant que l'utilisateur n'a pas approuvé explicitement le plan v2 et donné le message de lancement.

---

## 1. Avant de commencer

### 1.1 Prérequis du lot L0 à confirmer par l'utilisateur avant L1

- **Accord explicite d'exécution du plan v2 (et d'orchestration si mode superviseur)** (`AGENTS.md` §1, règles n° 1 et n° 2), écrit dans le message de lancement (§1.2).
- **Accord explicite d'installation de `golangci-lint` sur `MacStudio2`** (`brew install golangci-lint`, DD1 / B1) : sans lui, les lots L4b, L6 et L7c ne peuvent pas passer.
- **Ouverture explicite du dossier cible `/Users/fire/code/projects/arm/mca`** (`AGENTS.md` §1 : lecture/écriture hors `mca/` uniquement sur autorisation explicite).
- **Dépôt GitHub privé vide `https://github.com/brainztorm/mca`** (sans README ni licence) : nécessaire au plus tard avant le lot **L8** (aucun `git push` vers GitHub pendant L1–L7c selon la décision **15.1**).
- **Intangibilité de MCA** : `/Users/fire/code/projects/arm/mca`, `https://github.com/brainztorm/mca` et le cluster `mca-cluster` ne sont **jamais modifiés** par les lots L1 à L8 (relevés strictement en lecture seule ; jamais de `--verify` sur MCA).

### 1.2 Message de lancement du superviseur (à coller tel quel pour lancer le mode supervisé)

```text
Tu es le superviseur de la séparation du projet MCA (plan v2 MCA-408, suivi MCA-409). J'autorise l'exécution du plan v2 et l'orchestration pour cette tâche : tu vérifies d'abord les prérequis L0 (j'autorise l'installation de `golangci-lint` sur MacStudio2 via `brew install golangci-lint` si absent), puis tu confies les lots L1, L2, L3a, L3b, L4a, L4b, L5, L6, L7a, L7b et L7c décrits dans le supervision.md v2 d'MCA-408, un par un dans l'ordre, à des agents d'exécution (en me demandant d'ouvrir une session pour le lot L7b qui exige mes gestes, et en t'arrêtant avant le lot L8 de publication GitHub). J'ouvre explicitement le dossier /Users/fire/code/projects/arm/mca pour cette tâche. Lis d'abord AGENTS.md, PROJECT_RULES.md §4, puis design.md, plan.md et supervision.md d'MCA-408 en entier. Tu ne codes rien, tu ne corriges rien, tu ne pousses rien sur GitHub sans mon accord explicite (chantier 100 % local jusqu'à L8, décision 15.1) ; tu vérifies chaque lot dans ton propre clone jetable /tmp/mca-supervision avant de confier le suivant. À chaque écart qui engage un choix nouveau, tu t'arrêtes et tu me poses la question au format d'arbitrage.
```

*(Si vous préférez piloter directement un agent d'exécution sans superviseur, utilisez directement le prompt du Lot L1 au §4 ci-dessous après avoir installé `golangci-lint`.)*

### 1.3 Ce que le superviseur fait et ne fait pas

- **Fait** : vérifier les prérequis L0 et les prérequis de chaque lot ; confier **un seul lot à la fois** (§2) ; rejouer lui-même toutes les commandes de vérification (§4) dans son clone jetable local `/tmp/mca-supervision` ; écrire l'entrée de supervision dans `issues/present/0409/comments.md` (§3, uniquement après la fin de session de l'exécuteur) ; rendre compte à l'utilisateur ; à la fin de L7c, demander l'accord explicite pour le lot **L8** (historique Git neuf + publication sur `https://github.com/brainztorm/mca`).
- **Ne fait pas** : écrire du code, corriger un test, éditer `/Users/fire/code/projects/arm/mca` pendant qu'un agent d'exécution y travaille (MCA-324), ajouter un remote `origin` avant L8, pousser l'historique de MCA vers GitHub, toucher à `mca-cluster` (jamais `--verify` sur MCA), lancer `container system stop`/`restart`, lire un secret, ni croire un compte rendu sans l'avoir vérifié par commande.

### 1.4 Le dossier de travail du superviseur (chantier local, décision 15.1)

Aucun remote GitHub n'existe pendant les lots L1 à L7c (décision **15.1**). Après chaque lot terminé par l'exécuteur, le superviseur vérifie **toujours** le résultat depuis son propre clone jetable local `/tmp/mca-supervision` (jamais directement dans `/Users/fire/code/projects/arm/mca` pendant le contrôle) :

```bash
rm -rf /tmp/mca-supervision
git clone -q --no-hardlinks /Users/fire/code/projects/arm/mca /tmp/mca-supervision
git -C /tmp/mca-supervision switch -q mca-409-separation
git -C /tmp/mca-supervision log -1 --oneline
ln -sfn /Users/fire/code/projects/arm/mca/.local/go-cache /tmp/mca-supervision/.local/go-cache
```

Une fois la vérification passée, et seulement parce que la session de l'agent d'exécution est terminée, le superviseur ajoute son entrée de supervision dans `/Users/fire/code/projects/arm/mca/issues/present/0409/comments.md`, la commite sur `mca-409-separation` (`MCA-409 : supervision du lot Lx, vérifié`), puis supprime `/tmp/mca-supervision` à la toute fin du chantier.

---

## 2. Comment confier un lot

| Lot | Objet (`plan.md`) | Gestes utilisateur | Durée indicative | Façon de confier |
|---|---|---|---|---|
| **L1** | §3.1 : clonage local, suppression `origin`, branche `mca-409-separation`, création `MCA-409` + cache Go APFS, purge Python/Bash/Ruby/`legacy/`/`.zed/`/Couche 3/`fastenv`, renommage `go.mod` et `code/cmd/mca-*` | Aucun *(L0 validé)* | 20–40 min | Sous-agent d'exécution |
| **L2** | §3.2 : `mca-ci-step` (contrat E1 + `netpol-probe` B2), `Dockerfile`, `pipelines.go`, renommage cœur MCA, retrait `DemoHold` (B9, Pause gardée) | Aucun | 45–90 min | Sous-agent d'exécution |
| **L3a** | §3.3 : `day0`/`ops`/`hostsfile` mono-plateforme, retrait Couche 3/`--init-clone`/`fastenv`/mode test/accéléré, `RenderNetpolTestJob` sur `netpol-probe`, conversion des 308 mentions `bin/*.sh`, options anglaises | Aucun | 60–90 min | Sous-agent d'exécution |
| **L3b** | §3.4 : `code/gitops/` (`mca/services`), `config/`, `demo-app`, `mca-build`, `mca-tools`, `internal/platform/projects/` (`status`, `remove-declared`, **`test-pr`** 13.2) | Aucun | 45–90 min | Sous-agent d'exécution |
| **L4a** | §3.5 : scission console Go V1 (relocalisation 39 symboles B3, retrait page Tests/LAN/`ScreenChoisirMaster`, `commands.toml` 100 % Go, options anglaises) | Aucun | 60–90 min | Sous-agent d'exécution |
| **L4b** | §3.6 : `mca-check` sans `yaml-relay` ni paquets gelés, `check-project-rules` (`MCA-n` unique + anti-`.py`/`.sh`/`.rb`), retrait de toutes les exclusions `.golangci.yml`, vert complet sur tout `code/` | Aucun | 45–90 min | Sous-agent d'exécution |
| **L5** | §3.7 : tri des tickets (`issues/`), fusion `0123`+`0406`, retrait `0402`/`0237`/13 ouverts/29 fermés, conversion 2 relations, substitution `MCA-n` → `MCA-n` partout, création `MCA-410` (14.2) | Aucun | 30–60 min | Sous-agent d'exécution |
| **L6** | §3.8 : documentation vivante, règles et skills (`README.md`, `AGENTS.md`, `PROJECT_RULES.md`, `docs/**`, `.claude/**`), alignement `all-commands.md` et `controller.md`, `mca-check --all` vert | Aucun | 60–90 min | Sous-agent d'exécution |
| **L7a** | §3.9 : compilation croisée hors ligne (`mca-build`), construction 7 images Go `linux/arm64`, `setup --check`, `offline-images` + `--check` (sans cluster) | Aucun | 30–60 min | Sous-agent d'exécution |
| **L7b** | §3.10 : préflight disque ≥ 100 Gio, relevés MCA en lecture seule avant/après, installation `mca-cluster` (`day0`, `--finalize`, `--verify`), `mca-console --verify` | Mot de passe Mac (`/etc/hosts`), jeton Woodpecker (`--finalize`) | 45–90 min | **Session ouverte par l'utilisateur** |
| **L7c** | §3.11 : attente PR sécurité Renovate → `mca-platform projects test-pr demo-app --yes` → réparation IA → promotion même digest → `mca-check --all` final | Aucun *(automatique via 13.2)* | 45–90 min | Sous-agent d'exécution (ou session dédiée si longue attente) |
| **L8** | §3.12 : clôture `MCA-409`, historique Git neuf en 1 commit initial MCA Go (15.1), ajout `origin` = `brainztorm/mca.git`, proposition du `git push -u origin main` | Accord explicite final de publication GitHub | 10–15 min | **Session ouverte par l'utilisateur** (après accord) |

---

## 3. Entrée de supervision dans le fil de `MCA-409`, après chaque lot vérifié

`MCA-409` existe dès la fin du lot L1 (DD6) : aucune note de supervision ne reste seulement dans `/tmp`. Après chaque lot vérifié, le superviseur ajoute une entrée dans `/Users/fire/code/projects/arm/mca/issues/present/0409/comments.md` :
- titre : `## AAAA-MM-JJ HH:MM — <nom du superviseur> (<modèle>, supervision)` ;
- un paragraphe = une seule ligne ; chaque contrôle en `commande → résultat` (sans secret) ; verdict « vérifié » ou écart constaté ;
- commit local `MCA-409 : supervision du lot Lx, vérifié` (≤ 72 car.) sur `mca-409-separation`.

---

## 4. Les lots : prérequis, prompt à confier, puis vérification du superviseur

### Lot L1 — Clonage local, coupure d'origine, `MCA-409`, cache Go et purge initiale

**Prérequis vérifiés par le superviseur (L0)** :
- `which golangci-lint` → présent (installé via `brew install golangci-lint` sur accord utilisateur) et version relevée dans le compte rendu.
- `test ! -e /Users/fire/code/projects/arm/mca && echo ABSENT` → `ABSENT`.
- `git -C /Users/fire/code/projects/arm/mca status --short` → vide ; `git -C /Users/fire/code/projects/arm/mca log @{u}..` → vide.
- Contrôle du stock de tickets de MCA : `ls /Users/fire/code/projects/arm/mca/issues/present | wc -l` = `4`, `future` = `32`, `past` = `372`, plus grand numéro = `408`. Si un ticket a changé de destination ou si `0409` existe, arrêt et arbitrage.

**Prompt**

```text
Tu es l'IA d'exécution de la séparation MCA (plan v2 MCA-408, suivi MCA-409, lot L1 : clonage local, coupure d'origine, MCA-409, cache Go et purge initiale). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et tes relevés de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier cible à créer : /Users/fire/code/projects/arm/mca, branche locale mca-409-separation. Tu lis /Users/fire/code/projects/arm/mca uniquement en lecture (pour lire le plan d'MCA-408 et cloner) et tu n'écris QUE dans /Users/fire/code/projects/arm/mca et /tmp. Tu ne modifies RIEN dans /Users/fire/code/projects/arm/mca et tu ne pousses RIEN sur GitHub (chantier 100 % local jusqu'au lot L8, décision 15.1).

À lire d'abord, en entier : /Users/fire/code/projects/arm/mca/AGENTS.md ; /Users/fire/code/projects/arm/mca/PROJECT_RULES.md §4 ; le plan.md v2 d'MCA-408 (§1, §2, §3.0 et §3.1).

Accord de l'utilisateur : « J'autorise l'exécution du lot L1 du plan v2 d'MCA-408 (clonage local dans /Users/fire/code/projects/arm/mca, suppression du remote origin, branche mca-409-separation, création de MCA-409 avec plan.md et supervision.md v2, copie APFS du cache Go, purge Python/Bash/Ruby/legacy/.zed/Couche 3/paquets gelés/fastenv, renommage go.mod et code/cmd/mca-*), et rien d'autre. »

Règles :
- Premier geste impératif après `git clone /Users/fire/code/projects/arm/mca /Users/fire/code/projects/arm/mca` : exécuter `git -C /Users/fire/code/projects/arm/mca remote remove origin` et vérifier que `git -C /Users/fire/code/projects/arm/mca remote -v` est strictement vide. Ne crée aucun remote et ne lance aucun `git push`.
- Crée la branche locale `mca-409-separation`. Tous tes commits vont uniquement sur `mca-409-separation`, jamais sur `main`.
- Premier commit sur `mca-409-separation` : créer `issues/present/0409/issue.md`, `comments.md` (notant le commit source de MCA et les décomptes vérifiés 4 / 32 / 372), et copier `plan.md` et `supervision.md` v2 depuis `/Users/fire/code/projects/arm/mca/issues/future/0408/`.
- Copie le cache Go par clone APFS (`mkdir -p .local && cp -cR /Users/fire/code/projects/arm/mca/.local/go-cache .local/go-cache`), sans aucun téléchargement réseau.
- Avant de supprimer `code/mca/`, déplace `code/mca/console/commandes.toml` vers `code/internal/console/commands.toml`.
- Applique exactement la liste de suppressions et renommages du §3.1 de `plan.md` v2 (y compris `legacy/`, `.zed/`, `.shellcheckrc`, `bin/`, `code/internal/platform/fastenv`, `code/images/mca-browser-check.js` -> `code/images/mca-browser-check.js`, `code/go.mod`, imports et les 14 dossiers `code/cmd/mca-*`).
- Un sujet = un commit `MCA-409 : …` de 72 caractères au plus (avec mention `WIP, non validé` sur le dernier commit car la compilation globale s'achève au lot L4b). À la fin comme à tout arrêt : `git status --short` vide dans `/Users/fire/code/projects/arm/mca`.
- Ne lance aucun test global Go à ce lot, ne touche à aucun cluster, ne lis aucun secret, ne fais aucune fusion.
- Écris une entrée finale dans `issues/present/0409/comments.md` (`## <date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, exécution)`, un paragraphe par ligne, commande -> résultat) et commite-la sur `mca-409-separation`.
- Si la réalité contredit le plan, suspends le geste concerné et consigne le comportement observé, sa preuve et l'instruction en cause dans `issues/present/0409/comments.md`.

Vérifiable à la fin :
- `git -C /Users/fire/code/projects/arm/mca remote -v` est vide.
- `git -C /Users/fire/code/projects/arm/mca branch --show-current` = `mca-409-separation`.
- `git -C /Users/fire/code/projects/arm/mca status --short` est vide.
- `test -f /Users/fire/code/projects/arm/mca/issues/present/0409/plan.md && test -f /Users/fire/code/projects/arm/mca/code/internal/console/commands.toml && test -d /Users/fire/code/projects/arm/mca/.local/go-cache` réussit.
- `git -C /Users/fire/code/projects/arm/mca ls-files '*.py' '*.sh' '*.rb'` est vide.
- `test ! -e /Users/fire/code/projects/arm/mca/bin && test ! -e /Users/fire/code/projects/arm/mca/legacy && test ! -e /Users/fire/code/projects/arm/mca/.zed && test ! -e /Users/fire/code/projects/arm/mca/code/internal/platform/fastenv` réussit.
- `head -n 1 /Users/fire/code/projects/arm/mca/code/go.mod` = `module github.com/brainztorm/mca/code`.
- `ls /Users/fire/code/projects/arm/mca/code/cmd` liste exactement les 14 dossiers `mca-*` (avant création de `mca-ci-step` en L2).
- `git -C /Users/fire/code/projects/arm/mca status --short` est vide.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque groupe de fichiers modifiés et pourquoi. Ne commence pas le lot L2.
```

**Vérification du superviseur** (dans `/tmp/mca-supervision`) :
1. `git -C /Users/fire/code/projects/arm/mca remote -v` → vide ; `git -C /Users/fire/code/projects/arm/mca status --short` → vide ; `git -C /Users/fire/code/projects/arm/mca status --short` → vide.
2. Cloner localement dans `/tmp/mca-supervision` (§1.4) et vérifier :
   - `git -C /tmp/mca-supervision ls-files '*.py' '*.sh' '*.rb'` → vide.
   - `test ! -e /tmp/mca-supervision/bin && test ! -e /tmp/mca-supervision/legacy && test ! -e /tmp/mca-supervision/.zed && test ! -e /tmp/mca-supervision/code/internal/platform/fastenv && echo OK` → `OK`.
   - `head -n 1 /tmp/mca-supervision/code/go.mod` → `module github.com/brainztorm/mca/code`.
   - `ls /tmp/mca-supervision/code/cmd | wc -l` → `14` (tous préfixés `mca-`).
   - `test -f /tmp/mca-supervision/issues/present/0409/plan.md && test -f /tmp/mca-supervision/issues/present/0409/supervision.md && echo OK` → `OK`.

---

### Lot L2 — `mca-ci-step` (contrat E1 + `netpol-probe` B2), pipelines CI et cœur MCA

**Prérequis vérifiés par le superviseur** : lot L1 vérifié et consigné dans `MCA-409` ; `git status --short` vide.

**Prompt**

```text
Tu es l'IA d'exécution de la séparation MCA (plan v2 MCA-408, suivi MCA-409, lot L2 : mca-ci-step, pipelines CI 100 % Go, renommage du cœur MCA et retrait de DemoHold). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et tes relevés de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/mca, branche locale mca-409-separation (aucun remote, aucun git push). Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; issues/present/0409/plan.md (§1 et §3.2).

Accord de l'utilisateur : « J'autorise l'exécution du lot L2 du plan v2 d'MCA-408 (création de mca-ci-step et de son Dockerfile selon le contrat E1 + netpol-probe B2, suppression de prelude.go, réécriture de pipelines.go, renommage mca du cœur et des Dockerfiles associés, retrait de DemoHold en gardant la Pause, avec leurs tests), et rien d'autre. »

Règles :
- Travaille hors ligne avec `GOMODCACHE=/Users/fire/code/projects/arm/mca/.local/go-cache GOPROXY=off`.
- Implémente exactement les 12 sous-commandes de `mca-ci-step` décrites au §3.2 de `plan.md` (y compris les règles exactes de reprises/timeouts E1, `infra-check` utilisant `mca/services` et `services.*`, `apps-gitops-validate` dans `ci-tools`, et `netpol-probe` B2).
- Conserve `wget` dans `code/cmd/mca-controller/Dockerfile` (requis par les commandes C-124 conservées selon la question 9). N'inclus ni `bash`, ni `curl`, ni `jq` dans `code/cmd/mca-ci-step/Dockerfile`.
- Retire complètement `POST /api/admin/demo-hold`, `DemoHold` et ses branches du contrôleur (B9) en conservant intacte la Pause (`platform_pause`).
- Un sujet = un commit `MCA-409 : …` ≤ 72 caractères sur `mca-409-separation` ; `git status --short` vide à la fin ou à tout arrêt.
- Ne modifie pas `internal/platform/`, `internal/console/`, `internal/check/`, `issues/` (hors entrée finale dans `issues/present/0409/comments.md`) ni `docs/`.
- Ne touche à aucun cluster, ne lis aucun secret, ne fais aucune fusion.
- Pendant le lot, mets tes notes temporaires dans `.local/state/mca409-L2-notes.txt`. À la fin, écris une entrée unique dans `issues/present/0409/comments.md` et commite-la.

Vérifiable à la fin (dans code/ avec GOMODCACHE=.../.local/go-cache GOPROXY=off) :
- `go vet ./cmd/mca-ci-step/... ./cmd/mca-controller/... ./cmd/mca-llm-preflight/... ./cmd/mca-netpol-gate/... ./cmd/mca-osv-refresh/... ./cmd/mca-restore/... ./cmd/mca-sonar-gate/... ./cmd/mca-worker-repair/... ./cmd/mca-worker-ui/... ./cmd/mca-ui-test/... ./internal/cistep/... ./internal/core/... ./internal/controller/... ./internal/store/... ./internal/worker/... ./internal/openhands/... ./internal/llmpreflight/... ./internal/uitest/... ./internal/osvrefresh/... ./internal/sonargate/... ./internal/restore/...` -> EXIT=0.
- `go test -race -count=1` sur les mêmes paquets -> EXIT=0.
- `test ! -e code/internal/core/prelude.go` réussit.
- `grep -rn 'DemoHold\|demo-hold' code/internal/controller/ code/internal/core/` -> vide.
- `grep -rn 'mca\|MCA' code/internal/cistep/ code/internal/core/ code/internal/controller/ code/internal/store/ code/internal/worker/ code/internal/openhands/ code/internal/llmpreflight/ code/internal/uitest/ code/internal/osvrefresh/ code/internal/sonargate/ code/internal/restore/ code/cmd/mca-ci-step/ code/cmd/mca-controller/ code/cmd/mca-worker-repair/ code/cmd/mca-worker-ui/ code/cmd/mca-restore/ code/cmd/mca-sonar-gate/ code/cmd/mca-osv-refresh/ code/cmd/mca-llm-preflight/ code/cmd/mca-netpol-gate/ code/cmd/mca-ui-test/` -> vide.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot L3a.
```

**Vérification du superviseur** (dans `/tmp/mca-supervision`) : rejouer exactement les 5 commandes du bloc « Vérifiable à la fin » dans `/tmp/mca-supervision/code` (avec `GOMODCACHE=/tmp/mca-supervision/.local/go-cache GOPROXY=off`) et vérifier `EXIT=0` + sorties vides.

---

### Lot L3a — Plateforme mono-plateforme (`day0`, `ops`, `hostsfile`)

**Prérequis vérifiés par le superviseur** : lot L2 vérifié et consigné dans `MCA-409` ; `git status --short` vide.

**Prompt**

```text
Tu es l'IA d'exécution de la séparation MCA (plan v2 MCA-408, suivi MCA-409, lot L3a : plateforme mono-plateforme day0/ops/hostsfile). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et tes relevés de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/mca, branche locale mca-409-separation (aucun remote, aucun git push). Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; issues/present/0409/plan.md (§1.2, §1.3 et §3.3).

Accord de l'utilisateur : « J'autorise l'exécution du lot L3a du plan v2 d'MCA-408 (épuration Couche 3, --init-clone/fastenv, mode EN TEST et mode accéléré dans day0/ops/hostsfile ; conversion de RenderNetpolTestJob sur mca-ci-step netpol-probe ; remplacement des 308 mentions bin/*.sh selon §1.3 ; options CLI en anglais ; renommage mca et *.mca.local ; avec leurs tests), et rien d'autre. »

Règles :
- Travaille hors ligne avec `GOMODCACHE=/Users/fire/code/projects/arm/mca/.local/go-cache GOPROXY=off`.
- Conserve les commandes `sh -c` déjà tranchées par MCA-389 (C-124 `execControllerSh`/`postControllerJSON`/`queryControllerOperations` et `nsenter ... sh -c` de `install_cluster_net.go`, renommées en `mca` et `forgejo.mca.local`, question 9).
- Dans `day0/render.go`, supprime la branche Python `waitLine` et convertis `RenderNetpolTestJob` sur `command: ["/usr/local/bin/mca-ci-step", "netpol-probe"]` dans `local/mca-ci-tools` (B2).
- Retire `DemoHold` de `day0/verify.go`, retire mode « EN TEST » et mode accéléré de `ops/`, mais conserve intacte la Pause (`platform_pause`).
- Retire toute lecture de `.local/fast.env` / `loadFastEnv` et tout drapeau `--init-clone` (décision 12.1).
- Remplace toutes les mentions `bin/*.sh` dans `internal/platform/` selon la table exacte du §1.3 de `plan.md` et retire les renvois au « Quick Start UAT » et à `user-acceptance-plan.md`.
- Passe toutes les options CLI en anglais uniquement (`--only`, `--root`, `--sequential`, `--force`, `--verify`, DD4).
- Renomme `governance` -> `services` et `mca-governance` -> `mca-services` dans le rendu infra-gitops (DD9).
- Ne touche pas à `code/gitops/`, `config/`, `code/demo-app/`, `internal/console/`, `internal/check/`, `docs/` ni `issues/` (hors entrée finale dans `issues/present/0409/comments.md`).
- Un sujet = un commit `MCA-409 : …` ≤ 72 caractères ; `git status --short` vide à la fin ou à tout arrêt ; notes temporaires dans `.local/state/mca409-L3a-notes.txt`.

Vérifiable à la fin (dans code/ avec GOMODCACHE=.../.local/go-cache GOPROXY=off) :
- `go vet ./internal/platform/day0/... ./internal/platform/ops/... ./internal/platform/hostsfile/...` -> EXIT=0.
- `go test -race -count=1 ./internal/platform/day0/... ./internal/platform/ops/... ./internal/platform/hostsfile/...` -> EXIT=0.
- `grep -rnE 'bin/[a-z0-9_-]+\.sh|/bin/bash|fast\.env|DemoHold|demo-hold|user-acceptance-plan|mca|MCA|forgejo\.local|woodpecker\.local|sonarqube\.local|argocd\.local' code/internal/platform/day0/ code/internal/platform/ops/ code/internal/platform/hostsfile/` -> vide (seule exception autorisée : la ligne de désinstallation Homebrew dans `teardown_kept.go`).

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot L3b.
```

**Vérification du superviseur** (dans `/tmp/mca-supervision`) : rejouer les 3 commandes du bloc « Vérifiable à la fin » dans `/tmp/mca-supervision`.

---

### Lot L3b — Manifestes, `config/`, `demo-app`, `mca-build`, `mca-tools` et `projects` (dont `test-pr`)

**Prérequis vérifiés par le superviseur** : lot L3a vérifié et consigné dans `MCA-409` ; `git status --short` vide.

**Prompt**

```text
Tu es l'IA d'exécution de la séparation MCA (plan v2 MCA-408, suivi MCA-409, lot L3b : manifestes GitOps, config, demo-app, mca-build, mca-tools et sous-commande projects incluant test-pr). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et tes relevés de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/mca, branche locale mca-409-separation (aucun remote, aucun git push). Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; issues/present/0409/plan.md (§1.2, §1.4 et §3.4).

Accord de l'utilisateur : « J'autorise l'exécution du lot L3b du plan v2 d'MCA-408 (manifestes code/gitops/ avec chart mca/services, config/ dont Brewfile avec go et golangci-lint, renommage code/demo-app/, mca-build, mca-tools, et paquet internal/platform/projects avec status, remove-declared et test-pr selon 13.2, avec leurs tests), et rien d'autre. »

Règles :
- Travaille hors ligne avec `GOMODCACHE=/Users/fire/code/projects/arm/mca/.local/go-cache GOPROXY=off`.
- Relève la version installée via `golangci-lint --version` pour la déclarer dans `config/Brewfile` (DD1).
- Renomme `code/gitops/infra-gitops/mca/governance` en `code/gitops/infra-gitops/mca/services` (DD9), supprime `lan.yaml`, `witness.yaml`, `ConfigMap renovate-osv-script` et `apply_gate.py`, et convertis nativement `renovate.yaml` et `quality-gate.yaml` en Go.
- Renomme toutes les mentions `.mca`/`mca` dans `code/demo-app/` (`.gitignore`, `.dockerignore`, `playwright.config.js`, `contract.yaml`, `package.json`, `app.js`, E4).
- Déplace `code/internal/acceptance/project` vers `code/internal/platform/projects` et implémente `mca-platform projects test-pr <projet> [--yes] [--json]` selon §3.4.3 de `plan.md` (refus projet inconnu/désactivé, refus sans `--yes` hors TTY, lecture silencieuse des identifiants Forgejo sans jamais afficher aucun secret, branche `test-repair-<horodatage>`, régression déterministe dans un fichier `agent_modifiable`, ouverture PR API Forgejo, tests `httptest.NewServer`).
- Aligne `mca-build` sur les 15 binaires (§1.4), `outRoot = .local/bin/mca` et les 7 images Go `local/mca-*` (`org.mca.src-hash`), et `offline.go` sur les 8 images locales.
- Aligne `mca-tools` sur `check-project-rules`, `diagnostic-helper`, `etat-format` (sans LAN/Python/mode test/`bin/*.sh`).
- Ne touche pas à `internal/console/`, `internal/check/`, `docs/` ni `issues/` (hors entrée finale dans `issues/present/0409/comments.md`).
- Un sujet = un commit `MCA-409 : …` ≤ 72 caractères ; `git status --short` vide ; notes temporaires dans `.local/state/mca409-L3b-notes.txt`.

Vérifiable à la fin (dans code/ avec GOMODCACHE=.../.local/go-cache GOPROXY=off) :
- `go vet ./cmd/mca-platform/... ./cmd/mca-build/... ./cmd/mca-tools/... ./internal/platform/... ./internal/tools/diagnostichelper/... ./internal/tools/etatformat/...` -> EXIT=0.
- `go test -race -count=1 ./cmd/mca-platform/... ./cmd/mca-build/... ./cmd/mca-tools/... ./internal/platform/... ./internal/tools/diagnostichelper/... ./internal/tools/etatformat/...` -> EXIT=0.
- `helm template mca-root gitops/infra-gitops/argocd-apps --set services.repoURL=http://forgejo.mca.local/ci-admin/infra-gitops.git --set services.revision=main --set platformValues.repoURL=http://forgejo.mca.local/ci-admin/platform-values.git > /dev/null` -> EXIT=0.
- `grep -rnE 'mca|MCA|forgejo\.local|woodpecker\.local|sonarqube\.local|argocd\.local|osv_db_refresh\.py|apply_gate\.py' code/gitops/ config/ code/demo-app/ code/cmd/mca-build/ code/cmd/mca-platform/ code/cmd/mca-tools/ code/internal/platform/projects/` -> vide.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot L4a.
```

**Vérification du superviseur** (dans `/tmp/mca-supervision`) : rejouer les 4 commandes du bloc « Vérifiable à la fin » dans `/tmp/mca-supervision`.

---

### Lot L4a — Scission de la console Go V1 (`code/internal/console/`, `code/cmd/mca-console/`)

**Prérequis vérifiés par le superviseur** : lot L3b vérifié et consigné dans `MCA-409` ; `git status --short` vide.

**Prompt**

```text
Tu es l'IA d'exécution de la séparation MCA (plan v2 MCA-408, suivi MCA-409, lot L4a : scission de la console Go V1). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et tes relevés de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/mca, branche locale mca-409-separation (aucun remote, aucun git push). Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; issues/present/0409/plan.md (§1.2, §1.3 et §3.5).

Accord de l'utilisateur : « J'autorise l'exécution du lot L4a du plan v2 d'MCA-408 (scission de la console Go V1 avec relocalisation des 39 symboles partagés, retrait des 7 fichiers page Tests/LAN et de ScreenChoisirMaster, réécriture de commands.toml 100 % Go, options anglaises et préfixe MCA-n, avec ses tests), et rien d'autre. »

Règles :
- Travaille hors ligne avec `GOMODCACHE=/Users/fire/code/projects/arm/mca/.local/go-cache GOPROXY=off`.
- Extrais d'abord dans `code/internal/console/helpers.go` et `code/internal/console/types.go` tous les symboles listés au §3.5 de `plan.md` utilisés par `plateforme.go`, `execution.go`, `tui.go`, `chapitres.go`, `fil.go`, `cli.go`, puis supprime les 7 fichiers orphelins (`deroule.go`, `moteur.go`, `navigateurs.go`, `scenario.go`, `conditions.go`, `releve.go`, `lan_parity.go`), `ScreenChoisirMaster` et les identifiants/fonctions LAN.
- Supprime toute correspondance `bin/*.sh` et `python3` dans `execution.go` et `catalogue.go` ; réécris `code/internal/console/commands.toml` pour les seules commandes Go MCA (incluant `mca-platform projects test-pr`).
- Passe les options CLI en anglais uniquement (`--verify`, `--root`, DD4) et l'affichage des tickets au préfixe unique `MCA-n` (décision 10.3).
- Ne touche pas encore à `code/.golangci.yml`, `internal/check/`, `checkprojectrules/`, `docs/` ni `issues/` (hors entrée finale dans `issues/present/0409/comments.md`). Si un test de console vérifie `docs/manuals/commands/all-commands.md` qui sera renommé en L6, veille à ce que le test passe dès L4a ou reste aligné en L6 sans laisser de test cassé.
- Un sujet = un commit `MCA-409 : …` ≤ 72 caractères ; `git status --short` vide ; notes temporaires dans `.local/state/mca409-L4a-notes.txt`.

Vérifiable à la fin (dans code/ avec GOMODCACHE=.../.local/go-cache GOPROXY=off) :
- `go vet ./internal/console/... ./cmd/mca-console/...` -> EXIT=0.
- `go test -race -count=1 ./internal/console/... ./cmd/mca-console/...` -> EXIT=0.
- `grep -rnE 'bin/[a-z0-9_-]+\.sh|ScreenChoisirMaster|mca|MCA|python3' code/internal/console/ code/cmd/mca-console/` -> vide.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot L4b.
```

**Vérification du superviseur** (dans `/tmp/mca-supervision`) : rejouer les 3 commandes du bloc « Vérifiable à la fin » dans `/tmp/mca-supervision`.

---

### Lot L4b — `mca-check`, `check-project-rules` et mise au vert globale (`golangci-lint` sans exclusions)

**Prérequis vérifiés par le superviseur** : lot L4a vérifié et consigné dans `MCA-409` ; `git status --short` vide.

**Prompt**

```text
Tu es l'IA d'exécution de la séparation MCA (plan v2 MCA-408, suivi MCA-409, lot L4b : mca-check 100 % Go, check-project-rules MCA, suppression des exclusions .golangci.yml et vert complet sur tout code/). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et tes relevés de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/mca, branche locale mca-409-separation (aucun remote, aucun git push). Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; issues/present/0409/plan.md (§1.2 et §3.6).

Accord de l'utilisateur : « J'autorise l'exécution du lot L4b du plan v2 d'MCA-408 (suppression de yaml-relay et FrozenGoPackages dans mca-check, lock.go autonome, adaptation de checkprojectrules au préfixe unique MCA-n et au garde-fou anti-.py/.sh/.rb, suppression de toutes les exclusions de code/.golangci.yml et mise au vert de go vet, go test -race et golangci-lint sur tout code/), et rien d'autre. »

Règles :
- Travaille hors ligne avec `GOMODCACHE=/Users/fire/code/projects/arm/mca/.local/go-cache GOPROXY=off`.
- Supprime `code/internal/check/yamlrelay.go` et ses tests (B7), supprime `FrozenGoPackages` et `isFrozenGoPackage`, et remplace `lancercontroles` par `code/internal/check/lock.go` (`syscall.Flock`).
- Adapte `code/internal/tools/checkprojectrules/` selon §3.6.2 de `plan.md` : racine fermée MCA sans `bin/`, `.shellcheckrc` ni `.zed/` ; préfixe unique `MCA-n` et branches `mca-<n>-<sujet>` (interdiction de `\bMCA-\d+\b` dans `issues/` et le contenu vivant) ; échec sur tout fichier suivi `.py`, `.sh` ou `.rb` ; option anglaise `--root`.
- Supprime TOUTES les exclusions de chemins de `code/.golangci.yml` et corrige toute dette de lint révélée dans les fichiers dégelés.
- Ne modifie pas `issues/` (hors entrée finale dans `issues/present/0409/comments.md`) ni `docs/` (traités aux lots L5 et L6).
- Un sujet = un commit `MCA-409 : …` ≤ 72 caractères ; `git status --short` vide ; notes temporaires dans `.local/state/mca409-L4b-notes.txt`.

Vérifiable à la fin (dans code/ avec GOMODCACHE=.../.local/go-cache GOPROXY=off) :
- `go vet ./...` -> EXIT=0.
- `go test -race -count=1 ./...` -> EXIT=0.
- `golangci-lint run ./...` -> EXIT=0.
- `grep -rnE '\.py\b|python|/bin/bash|bin/[a-z0-9_-]+\.sh' code/` ne retourne QUE les exceptions nommées autorisées (OpenHands `python3 -m openhands.agent_server`, `PYTHON*` dans les Dockerfiles workers, `renovate-entrypoint.sh`, installeurs `k3s`/Homebrew dans `ops`).

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot L5.
```

**Vérification du superviseur** (dans `/tmp/mca-supervision`) : rejouer les 4 commandes du bloc « Vérifiable à la fin » dans `/tmp/mca-supervision/code` (y compris `golangci-lint run ./...` → EXIT=0).

---

### Lot L5 — Tri complet des tickets (`issues/`) et création de `MCA-410`

**Prérequis vérifiés par le superviseur** : lot L4b vérifié et consigné dans `MCA-409` ; `git status --short` vide.

**Prompt**

```text
Tu es l'IA d'exécution de la séparation MCA (plan v2 MCA-408, suivi MCA-409, lot L5 : tri complet des tickets issues/, préfixe unique MCA-n partout et création de MCA-410). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et tes relevés de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/mca, branche locale mca-409-separation (aucun remote, aucun git push). Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; issues/present/0409/plan.md (§1.1 et §3.7).

Accord de l'utilisateur : « J'autorise l'exécution du lot L5 du plan v2 d'MCA-408 (tri des tickets ouverts et fermés selon 4.1, 10.3, 12.1, 14.2, 16.2 et DD4, fusion 0123+0406 en Go, remplacement MCA-n -> MCA-n dans tous les tickets y compris issues/past/, création de MCA-410 pour la preuve réelle UI), et rien d'autre. »

Règles :
- Applique exactement le §3.7 de `plan.md` :
  1. Supprimer 15 tickets ouverts : `present/` (`0395`, `0400`, `0402`), `future/` (`0237`, `0309`, `0311`, `0339`, `0357`, `0382`, `0385`, `0386`, `0396`, `0398`, `0406`, `0408`).
  2. Fusionner `0123` + `0406` en Go dans `issues/present/0123/`.
  3. Recentrer les 8 mixtes (`0010`, `0072`, `0223`, `0256`, `0292`, `0337`, `0341`, `0348`) et adapter les 12 autres conservés.
  4. Supprimer les 18 tickets fermés MCA GitOps/LAN + les 11 coquilles `duplicate` listés au §3.7.4 et convertir les 2 relations formelles de `0361` et `0366`.
  5. Remplacer mécaniquement `\bMCA-(\d+)\b` -> `MCA-$1` et `\bmca-(\d+)-` -> `mca-$1-` dans TOUS les fichiers de `issues/present/`, `issues/future/` et `issues/past/` (décisions 10.3 + 16.2), sans altérer le reste du contenu historique de `issues/past/`.
  6. Créer `issues/future/0410/issue.md` et `comments.md` (titre : `Prouver en réel les contrôles d'interface navigateur et inspection IA sur MCA`, décision 14.2).
- Vérifie strictement les règles de rédaction de `PROJECT_RULES.md` §4.6 (un paragraphe = une ligne dans `issue.md` et `comments.md`, pas de lien relatif, pas de chemin `issues/<temps>/...`).
- Ne touche pas à `code/` ni `docs/`.
- Un sujet = un commit `MCA-409 : …` ≤ 72 caractères ; `git status --short` vide ; notes temporaires dans `.local/state/mca409-L5-notes.txt` ; entrée finale dans `issues/present/0409/comments.md`.

Vérifiable à la fin (dans code/ avec GOMODCACHE=.../.local/go-cache GOPROXY=off) :
- `go run ./cmd/mca-tools check-project-rules --root /Users/fire/code/projects/arm/mca` -> `RÈGLES DU PROJET : CONFORMES`.
- `grep -rnE '\bMCA-[0-9]+\b' /Users/fire/code/projects/arm/mca/issues/` -> vide.
- Décomptes : `ls /Users/fire/code/projects/arm/mca/issues/present | wc -l` = `2` (`0123`, `0409`), `ls /Users/fire/code/projects/arm/mca/issues/future | wc -l` = `21` (20 conservés + `0410`), `ls /Users/fire/code/projects/arm/mca/issues/past | wc -l` = `343`.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque groupe de tickets modifiés et pourquoi. Ne commence pas le lot L6.
```

**Vérification du superviseur** (dans `/tmp/mca-supervision`) : rejouer les 3 commandes du bloc « Vérifiable à la fin » en pointant `--root /tmp/mca-supervision`.

---

### Lot L6 — Documentation vivante, règles et skills

**Prérequis vérifiés par le superviseur** : lot L5 vérifié et consigné dans `MCA-409` ; `git status --short` vide.

**Prompt**

```text
Tu es l'IA d'exécution de la séparation MCA (plan v2 MCA-408, suivi MCA-409, lot L6 : documentation vivante, règles et skills). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et tes relevés de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/mca, branche locale mca-409-separation (aucun remote, aucun git push). Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 et §8 ; issues/present/0409/plan.md (§1.2, §1.3 et §3.8).

Accord de l'utilisateur : « J'autorise l'exécution du lot L6 du plan v2 d'MCA-408 (suppression des docs Couche 3/recettes Python/plan-checks-*, réécriture de README.md, AGENTS.md, PROJECT_RULES.md, .claude/** et docs/** en MCA 100 % Go, alignement exact de all-commands.md et controller.md, et contrôle mca-check --all vert), et rien d'autre. »

Règles :
- Travaille hors ligne avec `GOMODCACHE=/Users/fire/code/projects/arm/mca/.local/go-cache GOPROXY=off`.
- Applique exactement le §3.8 de `plan.md` :
  - Supprimer `docs/architecture/gitops.md`, `docs/manuals/administrator/governance-sync.md`, `docs/quickstart/gitops-lan-rapide.md`, `docs/testing/acceptance/`, `docs/manuals/commands/go-version.md`, `docs/skills/plan-checks-before.md`, `docs/skills/plan-checks-after.md`.
  - Maintenir `AGENTS.md` strictement sous 200 lignes et sous 15 Ko.
  - Aligner `docs/manuals/commands/all-commands.md` 1:1 avec `code/internal/console/commands.toml` (incluant `mca-platform projects test-pr`).
  - Aligner `docs/architecture/controller.md` exactement sur le contrôleur Go sans `demo-hold` (contrôlé par `controller-doc`).
  - Renommer `docs/manuals/developer/what-mca-does.md` en `docs/manuals/developer/what-mca-does.md` et créer `docs/quickstart/mca-quick-start.md`.
- Un sujet = un commit `MCA-409 : …` ≤ 72 caractères ; `git status --short` vide ; notes temporaires dans `.local/state/mca409-L6-notes.txt` ; entrée finale dans `issues/present/0409/comments.md`.

Vérifiable à la fin (dans code/ avec GOMODCACHE=.../.local/go-cache GOPROXY=off) :
- `L=$(mktemp /tmp/mca-check.XXXXXX); go run ./cmd/mca-check --all > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|EN ÉCHEC" "$L"` -> `EXIT=0` et `TOUS LES CONTRÔLES SONT VERTS`.
- `wc -l /Users/fire/code/projects/arm/mca/AGENTS.md` (< 200) et `wc -c /Users/fire/code/projects/arm/mca/AGENTS.md` (< 15360).
- Audit `grep -rnE 'mca|MCA|forgejo\.local|woodpecker\.local|sonarqube\.local|argocd\.local|MCA_LAN_|bin/[a-z0-9_-]+\.sh|\bMCA-[0-9]+\b' README.md AGENTS.md PROJECT_RULES.md docs/ .claude/ config/ code/` -> 0 occurrence non justifiée (seule la phrase de `PROJECT_RULES.md` renvoyant au dépôt `brainztorm/mca` ou la ligne Homebrew de `teardown_kept.go` est permise).

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot L7a.
```

**Vérification du superviseur** (dans `/tmp/mca-supervision`) : rejouer les 3 commandes du bloc « Vérifiable à la fin » dans `/tmp/mca-supervision`.

---

### Lot L7a — Fabrication hors ligne, construction des images ARM64 et cache (sans cluster)

**Prérequis vérifiés par le superviseur** : lot L6 vérifié et consigné dans `MCA-409` ; `git status --short` vide.

**Prompt**

```text
Tu es l'IA d'exécution de la séparation MCA (plan v2 MCA-408, suivi MCA-409, lot L7a : compilation hors ligne, construction des 7 images Go linux/arm64 et cache offline-images, sans cluster). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et tes relevés de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/mca, branche locale mca-409-separation (aucun remote, aucun git push). Tu ne modifies RIEN dans /Users/fire/code/projects/arm/mca et tu ne touches à AUCUN cluster ni à `container system stop/restart`.

À lire d'abord, en entier : AGENTS.md ; issues/present/0409/plan.md (§1.4 et §3.9).

Accord de l'utilisateur : « J'autorise l'exécution du lot L7a du plan v2 d'MCA-408 (compilation croisée hors ligne des 15 binaires × 3 cibles, construction des 7 images Go linux/arm64, setup --check et offline-images + --check dans /Users/fire/code/projects/arm/mca, sans créer ni toucher aucun cluster), et rien d'autre. »

Règles :
- Distingue explicitement les 3 contrôles demandés au §3.9 de `plan.md` :
  1. Compilation croisée hors ligne (`GOMODCACHE=/Users/fire/code/projects/arm/mca/.local/go-cache GOPROXY=off go run ./cmd/mca-build` puis `-verify`) : 15 binaires × 3 cibles (`darwin-arm64`, `linux-arm64`, `linux-amd64`), en précisant dans le compte rendu que le binaire `linux-amd64` vérifie la compilation croisée mais pas le démarrage d'une plateforme Linux AMD64.
  2. Construction des 7 images Go `linux/arm64` (`go run ./cmd/mca-build -images-only` puis `-verify`), en consignant si le cache de build était chaud ou froid (prérequis réseau `apt-get`/`pip`/`npm` sur cache froid).
  3. `export PATH="/Users/fire/code/projects/arm/mca/.local/bin/mca/darwin-arm64:$PATH"`, `mca-platform setup --check`, `mca-platform offline-images` puis `mca-platform offline-images --check`.
- Ne crée aucun cluster, ne touche pas à `mca-cluster`, ne lis aucun secret.
- Consigne les 3 relevés (machine `scutil --get LocalHostName`, commit exact, commande -> résultat) dans `issues/present/0409/comments.md` et commite-la sur `mca-409-separation`. `git status --short` doit être vide.

Vérifiable à la fin :
- `go run ./cmd/mca-build -verify` -> EXIT=0 (15 binaires × 3 cibles + 7 images Go vérifiés).
- `mca-platform setup --check` -> EXIT=0.
- `mca-platform offline-images --check` -> EXIT=0.
- `git -C /Users/fire/code/projects/arm/mca status --short` -> vide.
- `git -C /Users/fire/code/projects/arm/mca status --short` -> vide.

Puis arrête-toi et rends un compte rendu en français avec les 3 résultats séparés. Ne commence pas le lot L7b.
```

**Vérification du superviseur** : vérifier dans `/Users/fire/code/projects/arm/mca` (en lecture seule, après fin de session) que `MANIFEST.sha256`, les 7 `*-image.ref` et le cache `.local/offline-images/` sont présents et que `mca-build -verify` et `offline-images --check` rendent `EXIT=0`.

---

### Lot L7b — Installation du cluster neuf `mca-cluster` et cohabitation en lecture seule avec MCA *(session utilisateur)*

**Prérequis vérifiés par le superviseur** : lot L7a vérifié et consigné dans `MCA-409` ; `df -g /` ≥ 100 Gio libres.

**Prompt (à coller dans une session ouverte par l'utilisateur)**

```text
Tu es l'IA d'exécution de la séparation MCA (plan v2 MCA-408, suivi MCA-409, lot L7b : installation du cluster neuf mca-cluster, finalisation, vérification et preuve en lecture seule qu'MCA reste intact). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et tes relevés de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/mca, branche locale mca-409-separation (aucun remote, aucun git push).

À lire d'abord, en entier : AGENTS.md ; .claude/skills/cluster-health/SKILL.md ; issues/present/0409/plan.md (§3.10).

Accord de l'utilisateur : « J'autorise l'exécution du lot L7b du plan v2 d'MCA-408 (préflight disque ≥ 100 Gio, relevés en lecture seule de MCA avant et après, installation de mca-cluster via mca-platform day0, --finalize et --verify, et mca-console --verify), et rien d'autre. »

Interdits absolus :
- Ne lance JAMAIS `day0 --verify` sur MCA (qui fait `kubectl delete`/`apply`).
- Ne touche JAMAIS à `/Users/fire/code/projects/arm/mca` ni à `mca-cluster`.
- Ne lance JAMAIS `container system stop` ni `restart`.
- Ne lance JAMAIS `sudo` toi-même : donne la commande exacte à l'utilisateur.
- Ne lis JAMAIS un secret (`.local/secrets/`, `~/.omlx/api_key`).

Étapes exactes :
1. Préflight : vérifier `df -g /` (≥ 100 Gio libres, sinon arrêt) et consigner les relevés EN LECTURE SEULE de MCA avant installation : `kubectl config current-context`, `grep -E 'forgejo|woodpecker|sonarqube|argocd' /etc/hosts`, `git -C /Users/fire/code/projects/arm/mca status --short`, et état de `mca-cluster` en lecture seule (arrêté ou pods `mca-system`).
2. `export PATH="/Users/fire/code/projects/arm/mca/.local/bin/mca/darwin-arm64:$PATH"` puis `mca-platform day0` (si `/etc/hosts` doit être mis à jour, donne la commande `sudo` exacte à l'utilisateur et attends son retour).
3. `mca-platform day0 --finalize` (si le jeton Woodpecker est requis, guide l'utilisateur exactement : `http://forgejo.mca.local`, compte `ci-admin`, mot de passe lu par l'utilisateur lui-même dans `.local/secrets/` de MCA, puis `http://woodpecker.mca.local/user/cli-and-api`, jeton copié dans le presse-papier).
4. `mca-platform day0 --verify` -> EXIT=0 (vérifie notamment le test d'isolation Go `mca-ci-step netpol-probe`).
5. `mca-console --verify` -> EXIT=0.
6. Rejoue les relevés EN LECTURE SEULE de MCA du point 1 et vérifie qu'MCA est strictement intact.
7. Consigne toutes les preuves réelles (`scutil --get LocalHostName`, cluster `mca-cluster`, commit exact, commandes -> résultats) dans `issues/present/0409/comments.md` et commite-la sur `mca-409-separation`. `git status --short` doit être vide.

Puis arrête-toi et rends un compte rendu en français. Ne commence pas le lot L7c.
```

**Vérification du superviseur** : rejouer en lecture seule `kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache get nodes,pods -A`, `mca-console --verify`, vérifier les 4 entrées `*.mca.local` et les relevés MCA en lecture seule consignés dans `MCA-409`.

---

### Lot L7c — Preuve MCO/MCS réelle sur `demo-app` (automatique via `test-pr`) et contrôle final

**Prérequis vérifiés par le superviseur** : lot L7b vérifié (`day0 --verify` EXIT=0) et consigné dans `MCA-409` ; oMLX joignable.

**Prompt**

```text
Tu es l'IA d'exécution de la séparation MCA (plan v2 MCA-408, suivi MCA-409, lot L7c : preuve MCO/MCS réelle sur demo-app via Renovate puis mca-platform projects test-pr, et contrôle final mca-check --all). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et tes relevés de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/mca, branche locale mca-409-separation (aucun remote, aucun git push).

À lire d'abord, en entier : AGENTS.md ; issues/present/0409/plan.md (§3.11).

Accord de l'utilisateur : « J'autorise l'exécution du lot L7c du plan v2 d'MCA-408 (observation de l'assainissement Renovate sur demo-app, déclenchement automatique via mca-platform projects test-pr demo-app --yes, suivi de la réparation IA, validation, fusion et promotion en prod, et contrôle final mca-check --all), et rien d'autre. »

Règles :
- `export PATH="/Users/fire/code/projects/arm/mca/.local/bin/mca/darwin-arm64:$PATH"`.
- Ne lis aucun secret, ne touche pas à `mca-cluster`, ne fais aucune fusion Git ni aucun `git push`.
- Étape 1 : observe l'assainissement de `main` de `ci-admin/demo-app` par les PR de sécurité Renovate (pipeline `mca-ci-step`, fusion fast-forward, promotion en `demo-app-prod`) jusqu'à ce que `main` soit sain.
- Étape 2 : lance `mca-platform projects test-pr demo-app --yes --json` (vérifie qu'aucun secret n'est affiché), puis suis la PR de régression jusqu'à la réparation IA (`mca-worker-repair`), la validation complète (`mca-ci-step`, porte Sonar `MCA`, Kaniko, préproduction, preuves), la fusion fast-forward et la promotion du même digest `sha256:` dans `demo-app-prod`.
- Étape 3 : exécute `L=$(mktemp /tmp/mca-check.XXXXXX); mca-check --all > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|EN ÉCHEC" "$L"` -> `EXIT=0` et `TOUS LES CONTRÔLES SONT VERTS`.
- Étape 4 : consigne dans `issues/present/0409/comments.md` toutes les preuves réelles (machine `scutil --get LocalHostName`, cluster `mca-cluster`, commit, PR Renovate, PR `test-pr`, digest promu, `mca-check --all`, et mention explicite de la limite UI suivie par `MCA-410`), commite sur `mca-409-separation` et vérifie `git status --short` vide.

Puis arrête-toi et rends un compte rendu complet en français. Ne lance PAS le lot L8 : il exige l'accord explicite final de l'utilisateur.
```

**Vérification du superviseur** : vérifier dans `mca-cluster` (lecture seule) le digest déployé de `demo-app-prod`, rejouer `mca-check --all` dans `/tmp/mca-supervision` → `EXIT=0`, vérifier `git -C /Users/fire/code/projects/arm/mca status --short` vide, puis rendre compte à l'utilisateur pour solliciter son accord explicite sur le lot **L8**.

---

### Lot L8 — Publication initiale propre sur GitHub (décision 15.1, sur accord explicite final)

**Prérequis vérifiés par le superviseur** : lot L7c vérifié et consigné dans `MCA-409` ; l'utilisateur a confirmé que le dépôt privé `https://github.com/brainztorm/mca` est créé et **vide**, et a donné son **accord explicite** pour la création de l'historique Git neuf et la publication.

**Prompt (à confier uniquement après accord explicite de l'utilisateur)**

```text
Tu es l'IA d'exécution de la séparation MCA (plan v2 MCA-408, suivi MCA-409, lot L8 : clôture de MCA-409, création de l'historique Git neuf MCA 100 % Go et publication sur https://github.com/brainztorm/mca). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes relevés de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/mca. Tu ne modifies RIEN dans /Users/fire/code/projects/arm/mca.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; issues/present/0409/plan.md (§3.12).

Accord de l'utilisateur : « J'autorise l'exécution du lot L8 du plan v2 d'MCA-408 (clôture de MCA-409, création de l'historique Git neuf en un unique commit initial MCA 100 % Go sur main, suppression des branches locales de chantier, rattachement de origin vers https://github.com/brainztorm/mca.git et poussée initiale sur origin/main), et rien d'autre. »

Étapes exactes :
1. Clôturer `MCA-409` : cocher toutes les cases d'« Attendu » dans `issues/present/0409/issue.md`, retirer l'étiquette `in progress`, déplacer `issues/present/0409/` vers `issues/past/0409/` et vérifier `go run ./cmd/mca-tools check-project-rules --root /Users/fire/code/projects/arm/mca` -> `RÈGLES DU PROJET : CONFORMES`.
2. Vérifier que le dossier de travail est propre puis créer la branche orpheline `main-mca` portant exactement cet arbre validé :
   - `git checkout --orphan main-mca`
   - `git add -A`
   - `git commit -m "MCA-409 : initialiser le projet MCA en Go"`
   - `git branch -D main mca-409-separation`
   - `git branch -m main-mca main`
   - `git gc --prune=now`
3. Vérifier `git log --oneline` (exactement 1 commit), `git branch -a` (`main` seul) et `mca-check --all` -> `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`.
4. Rattacher `origin` et publier :
   - `git remote add origin https://github.com/brainztorm/mca.git`
   - `git remote -v` (uniquement `https://github.com/brainztorm/mca.git`)
   - `GIT_TERMINAL_PROMPT=0 git -c credential.https://github.com.helper= -c 'credential.https://github.com.helper=!/opt/homebrew/bin/gh auth git-credential' push -u origin main`
5. Vérifier `git status --short` vide et `git log @{u}..` vide.

Puis arrête-toi et rends le compte rendu final en français.
```

---

## 5. Fin et clôture

1. Supprimer le clone jetable du superviseur : `rm -rf /tmp/mca-supervision`.
2. Vérifier une dernière fois que `/Users/fire/code/projects/arm/mca` a `git status --short` et `git log @{u}..` vides.
3. Si l'utilisateur le demande, clôturer ensuite **MCA-408** côté MCA (`main` de `brainztorm/mca`) en consignant le lien vers `https://github.com/brainztorm/mca`, en retirant l'étiquette `question` et en déplaçant `0408/` dans `past/` (commit dédié au déplacement seul, `PROJECT_RULES.md` §4.1).
