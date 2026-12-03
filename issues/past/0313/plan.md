# Installer et désinstaller la plateforme sur un Mac neuf : spécifications d'implémentation

Ce document est le **plan d'exécution** d'MCA-313. Il est écrit pour une IA d'exécution (par exemple Sonnet 5.5) qui n'a pas suivi la conception : tout ce qu'il faut savoir est ici, ou cité avec son chemin. La conception retenue est dans `design.md`, les faits et leurs sources dans `research.md`, les décisions de l'utilisateur dans le fil `comments.md`.

**Statut** : plan rédigé le 31/10/2026, lots L1 à L8 **approuvés** par l'utilisateur le 31/10/2026 (« fait l'implémentation d'MCA-313 ») ; lot L6 bis (§8 bis, corrections de la relecture, MCA-317) **approuvé** le 31/10/2026 et **exécuté** le même jour ; lot L6 ter (§8 ter : s'adapter à l'existant, décisions 55 à 59, et corrections de la seconde relecture) écrit le 31/10/2026, **en attente de l'accord explicite de l'utilisateur** ; la preuve L7 (§9) se fait sur ce Mac Studio, tel qu'il est ; arrêtée au Day-0 le 31/10/2026, elle reprend après le lot L7 bis (§9 bis, écrit le 01/11/2026 : corrections de ses quatre défauts).

---

## 0. Mode d'emploi pour l'IA qui exécute (à lire en entier avant toute chose)

### 0.1 Avant de commencer

1. Lire `AGENTS.md`, `PROJECT_RULES.md` §4, `.claude/rules/checks-and-tests.md`, `.claude/rules/docs-read-by-code.md`, puis ce plan en entier, puis `design.md`.
2. Vérifier que l'issue est dans `issues/present/0313/` **et** que le fil `comments.md` cite mot pour mot l'accord de l'utilisateur sur ce plan. Si l'issue est encore dans `issues/future/`, **s'arrêter** : rien n'est autorisé.
3. Vérifier la branche : `git branch --show-current` doit donner `mca-313-setup`. Ne jamais changer de branche, ne jamais fusionner (`git merge` interdit sans accord écrit), ne jamais créer de branche.
4. Poser l'étiquette `in progress` sur l'issue (skill `issue-workflow`), commiter et pousser ce seul changement.

### 0.2 Règles d'exécution

- **Un lot = un ou plusieurs commits `MCA-313 : …`** (72 caractères au plus), chacun poussé aussitôt (skill `commit-and-push`). Pas de commit qui mélange deux lots.
- **Avant chaque commit qui touche un script, du code, un test, une configuration, ou l'un des quatre `.md` lus par le code** :
  ```bash
  bin/check_all.sh > /tmp/check.log 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran " /tmp/check.log
  ```
  Commiter **seulement** si `EXIT=0` et `TOUS LES CONTRÔLES SONT VERTS`. Jamais `bin/check_all.sh | tail && git commit`. Pendant le travail, `bin/check_all.sh --cible` aide, mais ne vaut jamais pour un commit.
- **Chaque nouveau test doit d'abord échouer sans le code** : écrire le test, le lancer sur l'ancien code (ou en commentant la nouvelle ligne), constater l'échec, puis écrire le code. Le noter dans le fil (`comments.md`).
- **Jamais sur le vrai Mac pendant les tests** : `HOME` dirigé vers un dossier jetable, faux outils en tête du `PATH`, scripts copiés dans un dossier jetable (méthode de `code/tests/test_plateforme.sh`). Aucun test n'écrit dans `.local/state/`, `~/.zprofile`, `~/.omlx`, `/Applications`, `/etc/hosts`.
- **Interdits absolus pour l'IA d'exécution** : lancer `bin/setup_mca.sh` sans `--check` sur ce Mac (le Mac Studio de la preuve, avec l'oMLX en service de l'utilisateur : la preuve L7 est lancée par l'utilisateur) ; lancer `bin/teardown_mca.sh` ou `bin/reset_mca.sh platform` ; `sudo` ; `brew install` ou `brew bundle` réels ; télécharger le `.dmg` ou le modèle ; lire ou afficher `.local/secrets/*` ou `~/.omlx/api_key` ; modifier `.shellcheckrc` ; neutraliser un test.
- **Permis sans demander** (lecture seule) : `bin/setup_mca.sh --check` sur ce Mac une fois écrit, `bin/teardown_mca.sh --check`, `bin/platform_mca.sh status`, `container network inspect default`, `kiac get clusters`, `brew list --versions`, la lecture du code source publié d'oMLX sur GitHub.
- **Shell** : `bash` (`#!/bin/bash`, `set -Eeuo pipefail`), compatible avec le `bash` 3.2 de macOS (pas de `declare -A`, pas de `${x,,}`, pas de `mapfile`). `sed -i ''` sur macOS. Jamais de heredoc non protégé contenant des accents graves : utiliser `<<'TEXTE'` ou `printf`. Messages à l'utilisateur en **français** ; noms de commandes et d'options en **anglais** (`--check`, `setup`).
- **Style** : imiter le code voisin. Fonctions nommées en français comme dans `bin/platform_mca.sh` (`etat_releve`, `commande_demarrer`) ; commentaire d'une ligne après `{ #` pour chaque fonction ; messages `ok "…"` (`  ✔ …`), `warn "…"` (`  ⚠ …`), `say "…"` (`=== … ===`), `die "…"` (`Erreur : …`, code 1).
- **Si la réalité contredit ce plan** (une commande ne répond pas comme décrit, un test existant casse pour une raison non prévue, un fichier n'est pas là où le plan le dit) : **ne pas improviser une décision**. S'arrêter, écrire le constat dans `comments.md` (commande → résultat), et poser la question à l'utilisateur (format : skill `user-arbitration`, questions numérotées 1, 2, 3). Les choix de pure mécanique (nom d'une variable locale, ordre de deux lignes équivalentes) se tranchent seul.
- **Documentation** : dans le **même commit** que le code qu'elle décrit (skill `doc-check` : chercher par `git grep` tout ce qui est devenu faux).
- **Fil de l'issue** : à la fin de chaque lot, une entrée `## AAAA-MM-JJ HH:MM — <agent>` dans `comments.md` : ce qui a été fait, les tests ajoutés et la preuve qu'ils échouaient avant, la dernière ligne de `bin/check_all.sh`. Un paragraphe = une seule ligne (`PROJECT_RULES.md` §4.6).

### 0.3 Ordre des lots

| Lot | Objet | Dépend de |
|---|---|---|
| L1 | `status` dit « aucun cluster » quand `kiac` ne connaît pas le cluster | — |
| L2 | Relance d'oMLX quand il n'écoute que sur `127.0.0.1` (Day-0 et `start`) | — |
| L3 | Désinstallation : `teardown --check`, liste de ce qui reste, retrait de `--purge-all` et de `reset all` | — |
| L4a | `config/Brewfile`, `config/downloads.txt`, squelette de `bin/setup_mca.sh` et son essai à blanc `--check` | L1 |
| L4b | Installation, étapes 0 à 7 (Mac, Homebrew, outils, `container`, console, téléchargements, oMLX, adresse) | L4a |
| L4c | Installation, étapes 8 à 13 (script 1, Day-0, jeton Woodpecker guidé, `--verify`, Quick Start, Pause, compte rendu) | L4b, L2 |
| L5 | Console : Installer, Désinstaller, Remettre les tests à zéro, Reconstruire le cluster | L3, L4c |
| L6 | Documentation d'ensemble restante, règles, inventaire | L5 |
| L6 bis | Corrections de la relecture (MCA-317) : désinstallation qui aboutit, jeton d'une autre installation, installation sans arrêt muet, curseur de la console, documents | L6 |
| L6 ter | S'adapter à l'existant (décisions 55 à 59) et corrections de la seconde relecture : désinstallation sans `kiac`, `/etc/hosts`, oMLX déjà installé, outils compatibles, Production gardée, contrôle complet dans un clone neuf, console, documents | L6 bis |
| L7 | Preuve réelle sur ce Mac Studio tel qu'il est (lancée par l'utilisateur) | L6 ter |
| L7 bis | Corriger les quatre défauts de la preuve L7 (sortie silencieuse du Day-0, noyau, Rosetta 2, démarrage sans cluster), puis reprendre la preuve (§9 bis) | L7 (arrêtée au Day-0) |
| L7 ter | Finir MCA-313 (§9 ter) : Rosetta 2 commité, une seule définition de `kiac_connait_le_cluster`, fusion de `main` dans la branche, reprise de la preuve, désinstallation finale | L7 bis (D4, D3, D1 commités) |
| L8 | Clôture de l'issue | L7 ter |

Après chaque lot : `bin/check_all.sh` vert, commit, push, entrée dans le fil. Ne pas commencer un lot avant que le précédent soit commité et poussé.

---

## 1. Lot L1 — `status` sans cluster (`bin/platform_mca.sh`)

### 1.1 Le défaut

`etat_releve` (vers la ligne 50 de `bin/platform_mca.sh`) ne rend `aucun-cluster` que si le contexte `kubectl` `mca-cluster-context` manque (`if ! has_context`). Sur le Mac Studio, un contexte périmé existait sans aucun cluster : `status` concluait « arrêtée (Mac redémarré ?) ».

### 1.2 Le changement

Ajouter, juste avant `etat_releve`, la fonction :

```bash
kiac_connait_le_cluster() { # 0 = kiac liste le cluster ; 1 = kiac absent, ou kiac répond sans ce cluster ; 2 = kiac ne répond pas (moteur container arrêté…)
    local L
    command -v kiac >/dev/null 2>&1 || return 1
    L="$(kiac get clusters 2>/dev/null)" || return 2
    awk -v n="$CLUSTER_NAME" '$1 == n {f = 1} END {exit !f}' <<<"$L" && return 0
    return 1
}
```

(Le filtre `$1 == n` est celui d'`ensure_cluster` du Day-0. Sans cluster, `kiac get clusters` répond « No kiac clusters found. » avec le code 0 ; moteur arrêté, il échoue : `research.md` §4.4.)

Dans `etat_releve`, remplacer la condition `if ! has_context 2>/dev/null; then` par :

```bash
    local KC=0
    kiac_connait_le_cluster || KC=$?
    if [ "$KC" = 1 ] || ! has_context 2>/dev/null; then
```

(le reste du bloc, qui rend le JSON `aucun-cluster`, ne change pas ; déclarer `KC` avec les autres `local` en tête de la fonction).

Tableau du comportement obtenu (c'est celui de `design.md` §7) :

| `kiac` | contexte `kubectl` | État rendu |
|---|---|---|
| absent | quelconque | `aucun-cluster` |
| répond, sans le cluster | quelconque | `aucun-cluster` (même avec un fichier d'état du Mac) |
| ne répond pas | présent | comme avant : `arretee`, `coupure` ou `inconnu` selon le fichier d'état du Mac ; **jamais** `aucun-cluster` |
| ne répond pas | absent | `aucun-cluster` (comme avant) |
| liste le cluster | présent | comme avant |
| liste le cluster | absent | `aucun-cluster` (comme avant ; le Day-0 recrée le contexte) |

Messages à changer dans le même fichier :
- `commande_etat`, cas `aucun-cluster` : `plateforme non installée (aucun cluster : bin/setup_mca.sh)` ;
- `commande_demarrer` : `die "aucun cluster : installer d'abord (bin/setup_mca.sh)."` ;
- `commande_arreter` : `die "plateforme non installée : contexte $CTX introuvable (bin/setup_mca.sh)."`.

`bin/setup_mca.sh` n'existe pas encore à ce lot : c'est voulu, le message vise l'état final (la commande arrive en L4).

### 1.3 Tests (`code/tests/test_plateforme.sh`, section `# --- etat : arrêtée, services arrêtés, non installée ; jamais de démarrage ---`)

Le faux `kiac` sait déjà répondre à `get clusters` (fichier `$FAKE/no-cluster`). L'enrichir :
- avec `$FAKE/no-cluster` : afficher `No kiac clusters found.` (sortie réelle) au lieu de rien ;
- avec `$FAKE/kiac-down` : `get clusters` sort en code 1, sans rien afficher.

Ajouter ces cas (chacun avec `ok`/`ko` comme les voisins) :
1. `no-cluster` + contexte présent + fichier d'état du Mac `{"etat":"production",…}` + `api-down` → `status --json` donne `aucun-cluster`, `status` affiche `plateforme non installée` et cite `bin/setup_mca.sh` ; aucun `kiac resume`, `kiac stop`, `container system start` dans `$APPELS`.
2. `kiac-down` + contexte présent + `api-down` + fichier d'état `production` → `coupure` (jamais `aucun-cluster`).
3. `kiac-down` + contexte présent + `api-down` + fichier d'état `{"arretee":true,…}` → `arretee`.
4. `kiac` absent : créer `$TMP/bin-sans-kiac` avec un lien symbolique vers chaque faux de `$BIN` **sauf** `kiac`, puis lancer `PATH="$TMP/bin-sans-kiac:/usr/bin:/bin:/usr/sbin:/sbin" "$P/bin/platform_mca.sh" status --json` → `aucun-cluster`. (Jamais le `PATH` complet : un vrai `kiac` de `/opt/homebrew/bin` serait appelé.)
5. Le test existant « etat sans contexte » reste vert sans modification.

Vérifier que les cas 1 et 4 échouent avant le changement de `etat_releve`.

### 1.4 Documentation du lot

- `docs/manuals/commands/all-commands.md` §11 (`status`) : une phrase : « `aucun-cluster` quand `kiac` est absent ou ne connaît pas le cluster, même si un contexte `kubectl` ou un fichier d'état ancien existe ; si `kiac` ne répond pas (moteur `container` arrêté), l'état vient du fichier du Mac ». **Fichier lu par le code : contrôle complet.**
- `git grep -n "aucun cluster : bin/mca-init-day0"` et `git grep -n "installer d'abord (bin/mca-init-day0"` : mettre à jour chaque mention hors `legacy/` et hors `issues/past/`, **sauf** `code/mca/console/plateforme.py` et ses tests (lot L5).

Commit : `MCA-313 : status dit « aucun cluster » quand kiac ne le connaît pas`.

---

## 2. Lot L2 — relance d'oMLX (Day-0 et `start`)

### 2.1 Pourquoi

oMLX installé par MCA écoute sur `127.0.0.1,192.168.64.1` (décision 40.2). L'adresse `192.168.64.1` n'existe sur le Mac que lorsque le réseau des machines virtuelles est actif ; oMLX démarré avant ignore cette adresse et n'écoute que sur `127.0.0.1` (`design.md` §5). Les pods ne le joignent alors pas.

### 2.2 La fonction (dans `bin/mca-init-day0-kiac_mca.sh`)

Ajouter, juste avant `preflight_llm()` :

```bash
OMLX_CLI="${MCA_OMLX_CLI:-/Applications/oMLX.app/Contents/MacOS/omlx-cli}"   # remplaçable par les tests
OMLX_RELANCE_ATTENTE_SECONDES="${OMLX_RELANCE_ATTENTE_SECONDES:-60}"
omlx_relancer_si_besoin() { # oMLX répond sur 127.0.0.1 mais pas sur l'adresse de OMLX_BASE_URL → « omlx-cli restart » ; jamais fatal
    local PORT CODE T0
    [ -n "${OMLX_BASE_URL:-}" ] || return 0
    CODE="$(command curl -s -o /dev/null -m 15 -w '%{http_code}' "$OMLX_BASE_URL/models" 2>/dev/null || true)"
    case "$CODE" in 200|401) return 0 ;; esac
    PORT="$(printf '%s' "$OMLX_BASE_URL" | sed -E 's#^[a-z]+://[^/:]+:([0-9]+).*#\1#')"
    case "$PORT" in ''|*[!0-9]*) PORT=80 ;; esac
    CODE="$(command curl -s -o /dev/null -m 5 -w '%{http_code}' "http://127.0.0.1:$PORT/v1/models" 2>/dev/null || true)"
    case "$CODE" in 200|401) ;; *) return 0 ;; esac   # oMLX arrêté : rien à relancer (le préflight dira quoi faire)
    [ -x "$OMLX_CLI" ] || { warn "oMLX n'écoute que sur 127.0.0.1 ; relancez-le à la main pour que les pods le joignent ($OMLX_BASE_URL)"; return 0; }
    echo "  oMLX n'écoute que sur 127.0.0.1 : relance pour qu'il écoute aussi sur l'adresse vue des machines virtuelles ($OMLX_BASE_URL)"
    "$OMLX_CLI" restart >/dev/null 2>&1 || { warn "relance d'oMLX en échec ($OMLX_CLI restart)"; return 0; }
    T0=$SECONDS
    while [ $((SECONDS - T0)) -lt "$OMLX_RELANCE_ATTENTE_SECONDES" ]; do
        CODE="$(command curl -s -o /dev/null -m 5 -w '%{http_code}' "$OMLX_BASE_URL/models" 2>/dev/null || true)"
        case "$CODE" in 200|401) ok "oMLX relancé : il répond sur $OMLX_BASE_URL"; return 0 ;; esac
        sleep 5
    done
    warn "oMLX relancé mais ne répond toujours pas sur $OMLX_BASE_URL"
    return 0
}
```

(`command curl` : le Day-0 redéfinit `curl` pour ajouter `--resolve` ; ici on veut l'outil brut. Un oMLX qui écoute sur `0.0.0.0`, comme celui du MacBook Pro, répond au premier appel : rien n'est relancé.)

### 2.3 Les appels

- Day-0 : première ligne du corps de `preflight_llm()`, avant `say "Préflight oMLX depuis un pod worker"` : `omlx_relancer_si_besoin`. Le préflight sert à l'installation et à `--verify` : les deux en profitent.
- `bin/platform_mca.sh`, `commande_demarrer` : juste après `kc wait --for=condition=Ready nodes --all --timeout=300s … || warn …` (étape 4, machines reprises), ajouter `omlx_relancer_si_besoin`. La fonction est disponible : `platform_mca.sh` charge le kit de recette, qui charge le Day-0.

### 2.4 Tests

Dans `code/tests/test_plateforme.sh`, nouvelle section `# --- relance d'oMLX (MCA-313) ---` :
- Faux `omlx-cli` : `$TMP/omlx-cli`, qui écrit `restart` dans `$FAKE/omlx-appels` et crée `$FAKE/omlx-relance`. `export MCA_OMLX_CLI="$TMP/omlx-cli" OMLX_RELANCE_ATTENTE_SECONDES=1`.
- Le faux `curl` de ce fichier répond aujourd'hui `200` à tout `*models*`. L'enrichir : si `$FAKE/omlx-local-seul` existe et que l'adresse contient `192.168.64.1`, répondre `000` tant que `$FAKE/omlx-relance` n'existe pas ; si `$FAKE/omlx-arrete` existe, répondre `000` partout.
- Cas :
  1. `start` (plateforme arrêtée par `stop`, comme les tests voisins) avec `omlx-local-seul` → `restart` appelé une fois, après `kiac resume` (comparer les lignes de `$APPELS` et `$FAKE/omlx-appels` : l'ordre se prouve en écrivant aussi `omlx-cli restart` dans `$APPELS`) ; sortie contient `oMLX relancé`.
  2. `start` sans `omlx-local-seul` → `restart` jamais appelé.
  3. `start` avec `omlx-arrete` → `restart` jamais appelé (et l'avertissement existant « IA locale arrêtée » du verdict reste).
  4. Fonction seule, chargée depuis la copie du Day-0 (`MCA_SOURCE_ONLY=1 source "$P/bin/mca-init-day0-kiac_mca.sh"` dans un sous-shell) avec `MCA_OMLX_CLI` vers un chemin inexistant et `omlx-local-seul` → code 0 et avertissement `relancez-le à la main`.
- Le contrôle final existant « aucun outil interdit (sudo, omlx) » reste vert : le faux s'appelle `omlx-cli`, pas `omlx`.

### 2.5 Documentation du lot

- `docs/manuals/administrator/installation.md`, section « Routage réseau d'oMLX » : expliquer la relance automatique (Day-0 avant son préflight, `start` après la reprise des machines) et pourquoi.
- `docs/manuals/commands/all-commands.md` §2 (Day-0) et §11 (`start`) : une phrase chacun ; variable `MCA_OMLX_CLI` (tests seulement) et `OMLX_RELANCE_ATTENTE_SECONDES` (60 s). **Contrôle complet.**

Commit : `MCA-313 : relance d'oMLX s'il n'écoute que sur 127.0.0.1`.

---

## 3. Lot L3 — la désinstallation (`bin/teardown_mca.sh`, `bin/reset_mca.sh`)

### 3.1 `bin/teardown_mca.sh`

Options après ce lot :

| Option | Effet |
|---|---|
| *(aucune)* | inchangé : confirmation par le nom du cluster, `--destroy` du Day-0, puis la liste « Ce qui reste sur le Mac » (§3.1.3) |
| `--purge-images` | inchangé, plus la liste « Ce qui reste sur le Mac » |
| `--check` | essai à blanc (§3.1.2) : ne demande rien, ne modifie rien, code 0 |
| `--purge-all` | **refusé**, code 2, avant toute question, avec le message du §3.1.4 |
| `-h`, `--help` | aide |
| autre | `Option inconnue : … (voir --help)`, code 2 (inchangé) |

`--check` se combine avec `--purge-images` : `--check --purge-images` montre aussi la ligne des images ; avec `--check`, aucune action, dans tous les cas.

Réécrire l'en-tête (lignes de commentaire 2 à 17, lues par `--help`) en conséquence ; y écrire : « La désinstallation n'enlève jamais ce qui sert à réinstaller : `.local/downloads/`, `.local/offline-images/`, `.local/venv-console/` (décision 32 d'MCA-313). Aucune sauvegarde n'est faite : `bin/dump.sh` avant, si vous voulez garder Forgejo (décision 33.2). »

Variables lues (pour les tests ; valeurs par défaut entre parenthèses) : `CLUSTER_NAME` (inchangé), `MCA_MAC_HOSTS_FILE` (`/etc/hosts`, déjà la variable du Day-0), `MCA_APPLICATIONS_DIR` (`/Applications`), `MCA_BREW_PREFIX` (`/opt/homebrew`), `HOME`.

#### 3.1.1 Message de confirmation

Garder la confirmation actuelle (nom du cluster ; `CONFIRM_DESTROY` sans terminal). Remplacer la ligne `Sauvegarde conseillée avant : bin/dump.sh` par deux lignes :
```text
   Aucune sauvegarde n'est faite : les données de Forgejo seront perdues (pour les garder : bin/dump.sh avant).
   Gardé pour réinstaller : .local/downloads/, .local/offline-images/, .local/venv-console/.
```
Supprimer la ligne conditionnelle sur `PURGE_CACHE` et la variable `PURGE_CACHE` ; supprimer le bloc `rm -rf "$RACINE/.local/offline-images"`. **Après ce lot, `bin/teardown_mca.sh` ne contient plus aucun `rm`.**

#### 3.1.2 `--check`

Fonction `inventaire_a_enlever` (lecture seule, aucun `sudo`, aucune question). Elle affiche :
```text
Désinstallation, essai à blanc : rien n'est modifié.
Serait enlevé :
  - le cluster 'mca-cluster' (kiac) et toutes ses données          ← seulement si kiac le liste
  - contextes kubectl : mca-cluster-context, kiac-mca-cluster     ← ceux qui existent (kubectl config get-contexts -o name)
  - jeton Woodpecker : .local/secrets/woodpecker-token.txt              ← seulement s'il existe (test -s ; jamais lu)
  - 3 ligne(s) MCA de /etc/hosts (mot de passe du Mac demandé)       ← grep -cE "(forgejo|woodpecker|sonarqube|argocd)\.local"
  - les images inutilisées du moteur container                          ← seulement avec --purge-images
Rien à enlever : …                                                      ← si aucune des lignes ci-dessus
```
puis la liste « Ce qui reste sur le Mac » (§3.1.3), et sort en code 0. Le nom du contexte kiac : `kiac-$CLUSTER_NAME` (c'est `KIAC_CTX` du Day-0 ; le vérifier par `grep -n 'KIAC_CTX=' bin/mca-init-day0-kiac_mca.sh` et reprendre la même formule).

#### 3.1.3 « Ce qui reste sur le Mac »

Fonction `ce_qui_reste`, appelée à la fin de `--check` et à la fin d'une désinstallation réussie. Elle **n'exécute aucune des commandes qu'elle affiche**. Pour chaque élément **présent**, une ligne avec la commande exacte :

| Élément | Présent si | Commande affichée |
|---|---|---|
| chaque outil de `config/Brewfile` (§4.1) | `brew list --versions <nom>` réussit (`brew` cherché dans le `PATH`, sinon `$MCA_BREW_PREFIX/bin/brew` ; pas de `brew` : ligne omise) | `brew uninstall <nom>` ; pour la *cask* : `brew uninstall --cask saiyam1814/tap/kiac` |
| `container` installé par Homebrew | `brew list --versions container` réussit | `container system stop && brew uninstall container` |
| `container` du paquet d'Apple | sinon, `/usr/local/bin/uninstall-container.sh` existe | `/usr/local/bin/uninstall-container.sh -d   # mot de passe du Mac ; enlève aussi images et machines` |
| oMLX | `$MCA_APPLICATIONS_DIR/oMLX.app` existe | `"$APPS/oMLX.app/Contents/MacOS/omlx-cli" stop; rm -rf "$APPS/oMLX.app"` |
| données d'oMLX | `~/.omlx` ou `~/Library/Application Support/oMLX` existe | `rm -rf ~/.omlx "$HOME/Library/Application Support/oMLX"   # la clé et le modèle copié sont dedans` |
| données de kiac | `~/.kiac` existe | `rm -rf ~/.kiac` |
| ligne Homebrew du shell | `~/.zprofile` contient `brew shellenv` | `sed -i '' '/brew shellenv/d' ~/.zprofile` |
| Homebrew | `brew` trouvé | `NONINTERACTIVE=1 /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/uninstall.sh)"` |

Puis, sous le titre `Gardé exprès pour réinstaller (à enlever à la main seulement si vous ne réinstallerez pas) :`, pour chaque dossier présent parmi `.local/downloads/`, `.local/offline-images/`, `.local/venv-console/` : sa taille (`du -sh`) et `rm -rf <chemin absolu>`.

Titre de la liste : `Ce qui reste sur le Mac (rien n'a été enlevé de cette liste ; chaque commande est à lancer à la main si vous le voulez) :`.

#### 3.1.4 `--purge-all` refusé

```text
--purge-all est retiré (MCA-313) : la désinstallation garde toujours ce qui sert à réinstaller.
Pour désinstaller : bin/teardown_mca.sh --purge-images ; la liste de ce qui reste, avec les commandes pour l'enlever : bin/teardown_mca.sh --check
```
Code 2, sur la sortie d'erreur, avant tout affichage du bandeau et toute question.

### 3.2 `bin/reset_mca.sh`

- Niveau `all` : **refusé**, code 2, avant toute question, message :
  ```text
  « reset all » est retiré (MCA-313) : plus aucune commande n'efface le cache d'images.
  Pour désinstaller : bin/teardown_mca.sh --purge-images ; pour reconstruire le cluster avec les images gardées : bin/reset_mca.sh platform
  ```
- Supprimer `niveau_tout`, la variable `DOWNLOAD`, la ligne conditionnelle `[ "$1" = "all" ] && echo …` de `confirmer`.
- En-tête (lignes 2 à 12, lues par `usage`) : retirer `all` ; `platform` y est décrit comme « reconstruit le cluster (images gardées) ». Ajuster `usage()` (`sed -n '2,12p'`) au nouveau nombre de lignes.
- `acceptance` et `platform` : **inchangés**.

### 3.3 Tests (`code/tests/test_confirmations_destruction.sh`)

Les faux outils y sont créés par une boucle `for T in kiac kubectl sudo container omlx curl` ; ajouter `brew` à cette boucle (il journalise et sort en 0). Exporter pour tout le fichier `MCA_MAC_HOSTS_FILE="$TMP/hosts"`, `MCA_APPLICATIONS_DIR="$TMP/Applications"`, `MCA_BREW_PREFIX="$TMP/brew"`, `HOME="$TMP/home"` (créer ces dossiers).

Remplacer les tests de `--purge-all` (lignes 42 à 51 aujourd'hui) par :
1. `teardown --purge-all` (avec ou sans `CONFIRM_DESTROY`) → code 2, message `--purge-all est retiré`, `$LOG` vide, `.local/offline-images/images.txt` toujours là.
2. `teardown --purge-images` confirmé (`CONFIRM_DESTROY=mca-cluster`) → le Day-0 est appelé (`kiac delete cluster` dans `$LOG`), `container image prune --all` appelé, `.local/offline-images/images.txt` **toujours là**, sortie contient `Ce qui reste sur le Mac`.
3. `teardown --check` sans terminal ni confirmation → code 0 ; sortie contient `essai à blanc` et `le cluster 'mca-cluster'` ; `$LOG` ne contient **ni** `kiac delete`, **ni** `kubectl config delete`, **ni** `sudo`, **ni** `container image prune`.
4. `teardown --check` avec `$TMP/Applications/oMLX.app`, `$HOME/.kiac` et `$HOME/.zprofile` contenant `brew shellenv` → la sortie contient les trois commandes du tableau §3.1.3 ; les trois existent toujours après.
5. Annonce : avec `--purge-images`, la ligne « images inutilisées » est annoncée ; sans, elle ne l'est pas (remplace l'ancien test « la liste suit les options »).
6. `grep -c 'rm ' bin/teardown_mca.sh` vaut 0 (test simple dans le même fichier, sur la copie `$P/bin/teardown_mca.sh`).
7. `reset_mca.sh all` (avec ou sans `CONFIRM_RESET`) → code 2, message `« reset all » est retiré`, `$LOG` vide, cache intact.

Les autres tests de ce fichier restent verts sans modification.

### 3.4 Console, partie minimale de ce lot

`code/mca/console/commandes.toml`, entrée `teardown` : `index = "bin/teardown_mca.sh [--purge-images]"` ; `choix = ["", "--purge-images"]`. Entrées `remise-a-zero-*` : `index = "bin/reset_mca.sh acceptance|platform"`. **Supprimer** l'entrée `remise-a-zero-tout`. Ajouter :

```toml
[[commande]]
id = "teardown-check"
index = "bin/teardown_mca.sh --check"
commande = ["bin/teardown_mca.sh", "--check"]
risque = "vert"
ancre = "5.1"
lancable = true
confirmation_interne = false
saisie_possible = false
duree_s = 10
```

La console (accueil) garde provisoirement « Remettre à zéro… » avec deux niveaux : dans `code/mca/console/plateforme.py`, retirer `("tout", "Tout effacer", "remise-a-zero-tout")` de `NIVEAUX_REMISE`, `"tout"` de `NIVEAUX_AVEC_MOT` et de `DESCRIPTION_NIVEAUX`, et dans `libelle_accueil` le texte de `remettre-a-zero` devient `deux niveaux : les tests · reconstruire le cluster (images gardées)` ; libellé du niveau `plateforme` : `Reconstruire le cluster (images gardées)`. (Le lot L5 refait l'accueil ; ce lot ne fait que retirer ce qui n'existe plus.)

Tests de la console à mettre à jour dans ce lot, pour qu'ils ne citent plus `remise-a-zero-tout` ni `"tout"` :
- `code/tests/test_console_catalogue.py` : `test_vrai_index_35_lignes` (le nombre de lignes d'index passe de 45 à 46 : `teardown --check` ; le commentaire de la ligne dit pourquoi) ; `test_decisions_de_confirmation_du_plan` (retirer `remise-a-zero-tout`) ;
- `code/tests/test_console_confirmations.py` (ligne ~193) ; `code/tests/test_console_lancement.py` (lignes ~124-126 : utiliser `remise-a-zero-plateforme` à la place) ; `code/tests/test_console_execution.py` (ligne ~363) ; `code/tests/test_console_plateforme.py` (ligne ~133 et ~204 : `NIVEAUX_AVEC_MOT == ("plateforme",)`) ; `code/tests/test_console_ui.py` (lignes ~825-964 et ~3520 : remplacer `remise-a-zero-tout` par `remise-a-zero-plateforme`, retirer les vérifications du niveau « Tout effacer »).

Lancer `git grep -n "remise-a-zero-tout\|Tout effacer\|NIVEAUX_REMISE" -- code` pour n'en oublier aucun.

### 3.5 Documentation du lot (même commit)

| Fichier | Changement |
|---|---|
| `docs/manuals/commands/all-commands.md` (**lu par le code**) | index : `bin/teardown_mca.sh [--purge-images]` 🔴 « Désinstallation (confirmation : nom du cluster) ; garde ce qui sert à réinstaller » § 5.1 ; nouvelle ligne `bin/teardown_mca.sh --check` 🟢 « Essai à blanc : ce qui serait enlevé, et ce qui reste sur le Mac » § 5.1 ; `bin/reset_mca.sh acceptance\|platform` 🔴 / 🔴 « Remise à zéro des tests (`acceptance`, confirmation : taper `recette`) ou reconstruction du cluster, images gardées (`platform`) » § 5.2. §5.1 et §5.2 réécrits (retirer `--purge-all`, `all`, `tout` ; décrire `--check`, la liste de ce qui reste, les refus en code 2). Au passage, corriger dans §5.2 le bloc `bin/reset_mca.sh acceptance \| plateforme \| tout` et les niveaux `recette`/`plateforme`/`tout` du tableau, qui ne correspondent plus aux noms anglais `acceptance`/`platform` |
| `docs/testing/acceptance/user-acceptance-plan.md` (**lu par le code**) | ligne ~932 : remplacer la phrase sur `bin/reset_mca.sh all` par la désinstallation (`bin/teardown_mca.sh --purge-images`, qui garde le cache) |
| `docs/manuals/administrator/teardown.md` | tableau des options sans `--purge-all` ; `--check` ; « Ce qui reste sur le Mac » ; ligne `reset all` retirée |
| `docs/manuals/administrator/quick-start.md` | ligne ~40 `reset all` retirée ; renvoi à `teardown --check` |
| `docs/manuals/administrator/operating-principles.md` | lignes ~47 et ~58 : « Désinstallation totale » et ligne `--purge-all` retirées ; la règle « la désinstallation garde ce qui sert à réinstaller » |
| `docs/manuals/administrator/installation.md` | ligne ~68 « Tout supprimer » : remplacer par `bin/teardown_mca.sh --check` (liste et commandes) |
| `docs/manuals/commands/cheatsheet.md` | ligne ~222 `reset all` retirée |
| `README.md` | ligne ~100 : `bin/reset_mca.sh all` retiré ; désinstaller = `bin/teardown_mca.sh --purge-images` |
| `AGENTS.md` §2 | `bin/reset_mca.sh platform\|all` → `bin/reset_mca.sh platform` (voir §8.3 pour la taille) |
| `docs/manuals/administrator/business-rules.md` | nouvelle règle : « La désinstallation n'enlève jamais ce qui sert à réinstaller (téléchargements, cache d'images, console) ; aucune commande n'efface le cache d'images (MCA-313, décision 32). » |
| MCA-149, `issue.md` (dans `issues/present/0149/`) | remplacer la case `- [ ] \`reset_mca.sh all\` joué en réel par l'utilisateur` par `- [ ] Désinstallation jouée en réel : prouvée par MCA-313 (\`reset_mca.sh all\` retiré par MCA-313, décisions 35.1 et 41.1)` |
| MCA-149, `comments.md` | une entrée : « Case `reset_mca.sh all` remplacée : la commande est retirée par MCA-313 (décisions 35.1 et 41.1, citées dans le fil d'MCA-313) ; la désinstallation sera prouvée en réel par MCA-313. » |

Après le lot : `git grep -n -E "purge-all|reset_mca\.sh (all|acceptance\|platform\|all)|Tout effacer" -- ':!legacy' ':!issues/past' ':!issues/*/0313' ':!issues/present/0204'` ne doit plus rien donner hors des messages de refus et de leurs tests (MCA-204 est une conception passée : on ne la réécrit pas).

Commits (deux, dans cet ordre) : `MCA-313 : désinstallation, essai à blanc et liste de ce qui reste` puis `MCA-313 : MCA-149, case de reset all remplacée` (le second ne touche que `issues/present/0149/`).

---

## 4. Lot L4a — fichiers de configuration et essai à blanc de l'installation

### 4.1 `config/Brewfile` (nouveau)

Contenu exact :

```ruby
# config/Brewfile : outils du Mac pour MCA, installés par bin/setup_mca.sh (MCA-313, décision 44.1).
# « # ref X » = version relevée sur le MacBook Pro de référence le 31/10/2026 : un écart n'est qu'un avertissement (aligner les Mac : MCA-310).
# container n'est pas dans cette liste : bin/setup_mca.sh l'installe à part (brew install container), et seulement si aucune
# commande container n'existe (un container du paquet d'Apple est gardé : deux moteurs se disputeraient leurs services). # ref container 1.5.0
tap "saiyam1814/tap"
brew "kubernetes-cli"        # ref 1.37.1
brew "helm"                  # ref 4.3.1
brew "crane"                 # ref 0.22.1
brew "shellcheck"            # ref 0.11.0
brew "python"                # ref 3.15.0
cask "saiyam1814/tap/kiac"   # ref 0.9.0
```

### 4.2 `config/downloads.txt` (nouveau)

Contenu exact (les valeurs viennent de `research.md` §3.2, §4.1, §4.2 ; ne pas les retaper à la main : copier ce bloc) :

```text
# config/downloads.txt : gros fichiers téléchargés par bin/setup_mca.sh dans .local/downloads/ (MCA-313, décision 42.1).
# Une ligne par fichier, quatre champs séparés par une espace : CHEMIN TAILLE EMPREINTE ADRESSE
#   CHEMIN    relatif à .local/downloads/
#   TAILLE    en octets (premier contrôle, avant l'empreinte)
#   EMPREINTE sha256:<64 caractères> (shasum -a 256) ou git:<40 caractères> (git hash-object --no-filters)
#   ADRESSE   https, sans compte
# oMLX 0.7.2, version stable fixée (jamais « la dernière » : les versions rc et dev ne sont pas marquées préversion sur GitHub).
omlx/oMLX-0.7.2-macos26-27.dmg 875184568 sha256:0ceddaf7a8901d440bc88acb3e033b294ad4d1b45b57d02fb73833c839d270b9 https://github.com/jundot/omlx/releases/download/v0.7.2/oMLX-0.7.2-macos26-27.dmg
# Modèle mlx-community/Qwen3.5-9B-MLX-4bit, état fixé 938d8919941c6e7efd3c7150eff7fe9d12afa631 (13 fichiers, 5 977 074 591 octets).
models/mlx-community/Qwen3.5-9B-MLX-4bit/.gitattributes 1570 git:52373fe24473b1aa44333d318f578ae6bf04b49b https://huggingface.co/mlx-community/Qwen3.5-9B-MLX-4bit/resolve/938d8919941c6e7efd3c7150eff7fe9d12afa631/.gitattributes
models/mlx-community/Qwen3.5-9B-MLX-4bit/README.md 1954 git:5d6f034671bacd78f078cbdce33e9d1218074b22 https://huggingface.co/mlx-community/Qwen3.5-9B-MLX-4bit/resolve/938d8919941c6e7efd3c7150eff7fe9d12afa631/README.md
models/mlx-community/Qwen3.5-9B-MLX-4bit/chat_template.jinja 7756 git:a585dec894e63da457d9440ec6aa7caa16d20860 https://huggingface.co/mlx-community/Qwen3.5-9B-MLX-4bit/resolve/938d8919941c6e7efd3c7150eff7fe9d12afa631/chat_template.jinja
models/mlx-community/Qwen3.5-9B-MLX-4bit/config.json 3331 git:0435ae3f4b3c8b907f7359a2f8f7150d316f3435 https://huggingface.co/mlx-community/Qwen3.5-9B-MLX-4bit/resolve/938d8919941c6e7efd3c7150eff7fe9d12afa631/config.json
models/mlx-community/Qwen3.5-9B-MLX-4bit/model-00001-of-00002.safetensors 5349771222 sha256:a68b87558c6ef43f74c2bd63ce7e9092ceddc3101f3def0030774bae5f42aadd https://huggingface.co/mlx-community/Qwen3.5-9B-MLX-4bit/resolve/938d8919941c6e7efd3c7150eff7fe9d12afa631/model-00001-of-00002.safetensors
models/mlx-community/Qwen3.5-9B-MLX-4bit/model-00002-of-00002.safetensors 600449850 sha256:b0a770bf8469c7f3f18756a0e0283f1c1174344a83e059a4e483f6af4907352d https://huggingface.co/mlx-community/Qwen3.5-9B-MLX-4bit/resolve/938d8919941c6e7efd3c7150eff7fe9d12afa631/model-00002-of-00002.safetensors
models/mlx-community/Qwen3.5-9B-MLX-4bit/model.safetensors.index.json 123592 git:d366fa524ccd8f4ed93a67c7857597dc56172b92 https://huggingface.co/mlx-community/Qwen3.5-9B-MLX-4bit/resolve/938d8919941c6e7efd3c7150eff7fe9d12afa631/model.safetensors.index.json
models/mlx-community/Qwen3.5-9B-MLX-4bit/preprocessor_config.json 390 git:2ea84a437d448ff71b08df68fdd949d5cc4ebb64 https://huggingface.co/mlx-community/Qwen3.5-9B-MLX-4bit/resolve/938d8919941c6e7efd3c7150eff7fe9d12afa631/preprocessor_config.json
models/mlx-community/Qwen3.5-9B-MLX-4bit/processor_config.json 1300 git:7ad6acdf4203f22b7b990e36ccc3a1fe38563d5e https://huggingface.co/mlx-community/Qwen3.5-9B-MLX-4bit/resolve/938d8919941c6e7efd3c7150eff7fe9d12afa631/processor_config.json
models/mlx-community/Qwen3.5-9B-MLX-4bit/tokenizer.json 19989343 sha256:87a7830d63fcf43bf241c3c5242e96e62dd3fdc29224ca26fed8ea333db72de4 https://huggingface.co/mlx-community/Qwen3.5-9B-MLX-4bit/resolve/938d8919941c6e7efd3c7150eff7fe9d12afa631/tokenizer.json
models/mlx-community/Qwen3.5-9B-MLX-4bit/tokenizer_config.json 1139 git:a068e2468cff426a9b105006e74e044030a6faf4 https://huggingface.co/mlx-community/Qwen3.5-9B-MLX-4bit/resolve/938d8919941c6e7efd3c7150eff7fe9d12afa631/tokenizer_config.json
models/mlx-community/Qwen3.5-9B-MLX-4bit/video_preprocessor_config.json 385 git:3ba673a5ad7d4d13f54155ecd38b2a94a6dac8fe https://huggingface.co/mlx-community/Qwen3.5-9B-MLX-4bit/resolve/938d8919941c6e7efd3c7150eff7fe9d12afa631/video_preprocessor_config.json
models/mlx-community/Qwen3.5-9B-MLX-4bit/vocab.json 6722759 git:0aa0ce0658d60ac4a5d609f4eadb0e8e43514176 https://huggingface.co/mlx-community/Qwen3.5-9B-MLX-4bit/resolve/938d8919941c6e7efd3c7150eff7fe9d12afa631/vocab.json
```

**Vérification obligatoire avant le commit**, en lecture seule, sur le MacBook Pro qui a déjà le modèle (aucun secret : ce sont des fichiers publics) :
```bash
cd ~/.omlx/models/mlx-community/Qwen3.5-9B-MLX-4bit && for f in .gitattributes README.md chat_template.jinja config.json model.safetensors.index.json preprocessor_config.json processor_config.json tokenizer_config.json video_preprocessor_config.json vocab.json; do printf '%s %s\n' "$(git hash-object --no-filters "$f")" "$f"; done
```
Chaque identifiant doit être celui de la liste. S'il diffère : s'arrêter et le dire à l'utilisateur (règle du §0.2). (Pas de calcul des SHA-256 des gros fichiers ici : 6 Go, inutile, les tailles suffisent à ce contrôle croisé : `stat -f '%z %N' *`.)

### 4.3 `bin/setup_mca.sh` : squelette

En-tête (lu par `--help`, même mécanisme `awk` que `plateforme_usage` de `bin/platform_mca.sh`) :

```text
# setup_mca.sh — installer MCA sur un Mac neuf, en une commande, juste après « git clone » (MCA-313 ; conception : MCA-313, design.md).
#   bin/setup_mca.sh           affiche ce qui manque et ce qui va être fait, demande « Installer ? (o/N) », puis installe tout jusqu'au
#                                 verdict : Homebrew et les outils (config/Brewfile), le moteur container, la console, les gros téléchargements
#                                 (config/downloads.txt → .local/downloads/), oMLX et son modèle, le cache d'images (script 1), le Day-0,
#                                 le jeton Woodpecker (pages ouvertes pour vous), --verify, le Quick Start si vous le voulez, puis la Pause.
#                                 Relancée après une interruption, elle ne refait que ce qui manque. Sans terminal : CONFIRM_SETUP=1.
#   bin/setup_mca.sh --check   essai à blanc : ne modifie rien ; ce qui est prêt, ce qui manque (avec la commande exacte), verdict go / no-go.
#   bin/setup_mca.sh -h|--help cette aide.
# Code de sortie : 0 = plateforme installée et vérifiée (avec --check : go) ; 1 = sinon ; 2 = option inconnue.
# Mot de passe du Mac : pour installer Homebrew (s'il manque) et pour /etc/hosts (Day-0). Désinstaller : bin/teardown_mca.sh --purge-images.
```

Variables (en tête du script, chacune avec un commentaire d'une ligne ; les `MCA_…` ne servent qu'aux tests) :

| Variable | Valeur par défaut | Rôle |
|---|---|---|
| `RACINE`, `SCRIPT_DIR` | comme dans `bin/reset_mca.sh` | racine du projet |
| `DAY0` | `${MCA_DAY0_SCRIPT:-$SCRIPT_DIR/mca-init-day0-kiac_mca.sh}` | Day-0 |
| `SCRIPT1` | `${MCA_SCRIPT1:-$SCRIPT_DIR/offline_images_download_script_kiac_mca.sh}` | script 1 |
| `CONSOLE` | `${MCA_CONSOLE_SCRIPT:-$SCRIPT_DIR/console_mca.sh}` | console |
| `PLATEFORME` | `${MCA_PLATEFORME_SCRIPT:-$SCRIPT_DIR/platform_mca.sh}` | états de la plateforme |
| `BREW_PREFIX` | `${MCA_BREW_PREFIX:-/opt/homebrew}` | préfixe de Homebrew (puce Apple) |
| `BREWFILE` | `$RACINE/config/Brewfile` | liste des outils |
| `LISTE` | `${MCA_DOWNLOADS_LIST:-$RACINE/config/downloads.txt}` | liste des téléchargements |
| `DL` | `${MCA_DOWNLOADS_DIR:-$RACINE/.local/downloads}` | dossier des téléchargements |
| `APPS` | `${MCA_APPLICATIONS_DIR:-/Applications}` | dossier des applications |
| `OMLX_APP`, `OMLX_CLI` | `$APPS/oMLX.app`, `$OMLX_APP/Contents/MacOS/omlx-cli` | oMLX |
| `OMLX_VERSION_REF` | `0.7.2` | version de référence |
| `MODELE` | `mlx-community/Qwen3.5-9B-MLX-4bit` | modèle (chemin sous `models/`) |
| `PREFLIGHT` | `${MCA_LLM_PREFLIGHT:-$RACINE/code/mca/workers/llm_preflight.py}` | préflight d'oMLX |
| `RAPPORT` | `${MCA_SETUP_RAPPORT:-$RACINE/.local/state/setup-report.txt}` | compte rendu |
| `DISQUE` | `${MCA_SETUP_DISQUE:-/System/Volumes/Data}` | volume dont on mesure la place libre |
| `DISQUE_MIN_GO` | `100` | place libre exigée (`AGENTS.md` §5) |
| `HOMEBREW_INSTALL_URL` | `https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh` | installeur officiel |
| `MACOS_VERIFIE` | `26` | version majeure de macOS vérifiée (décision 39 bis) |

Lecture de `config/mca.env` sans l'exécuter, comme `bin/teardown_mca.sh` lit `CLUSTER_NAME` :

```bash
valeur_env() { # NOM : la variable d'environnement si elle existe, sinon sa valeur dans config/mca.env (${HOME} remplacé), sinon vide
    local V
    if [ -n "${!1+x}" ]; then printf '%s' "${!1}"; return 0; fi
    V="$(sed -n "s/^$1=\"\{0,1\}\([^\"]*\)\"\{0,1\}\$/\1/p" "$RACINE/config/mca.env" 2>/dev/null | head -1)"
    printf '%s' "${V//\$\{HOME\}/$HOME}"
}
```
Valeurs lues : `OMLX_BASE_URL`, `OMLX_API_KEY_FILE` (défaut `$HOME/.omlx/api_key` si vide), `CLUSTER_NAME` (défaut `mca-cluster`).

Fonctions d'affichage : `say`, `ok`, `warn`, `die` comme le Day-0 ; plus `a_faire "étape" "commande exacte"` (affiche `  ✖ à faire : <étape> → <commande>`) et `pret "étape"` (affiche `  ✔ prêt : <étape>`).

Structure du programme principal :

```bash
case "${1:-}" in
    "") MODE=installer ;;
    --check) MODE=check ;;
    -h|--help) usage; exit 0 ;;
    *) usage >&2; exit 2 ;;
esac
[ $# -le 1 ] || { usage >&2; exit 2; }
if [ "${MCA_SETUP_SOURCE_ONLY:-0}" = "1" ]; then return 0 2>/dev/null || exit 0; fi   # (tests : charger les fonctions sans rien exécuter)
```
(le test `SOURCE_ONLY` se place **après** les définitions de fonctions et **avant** le `case`, comme dans `bin/platform_mca.sh`.)

### 4.4 Les contrôles « déjà fait si » (une fonction par étape, sans aucun effet)

Chaque fonction `etape_N_faite` rend 0 si l'étape est faite, 1 sinon, **sans rien écrire ni démarrer**. Elles servent à `--check` et, en mode installation, à sauter une étape faite.

| N° | Fonction | Fait si |
|---|---|---|
| 0 | `mac_bloquants` | rend la liste des points bloquants (une ligne chacun, vide si aucun) : puce (`uname -m` = `arm64`, sinon « puce Intel : MCA exige une puce Apple ») ; place (`df -k "$DISQUE"`, colonne 4 en Kio → Go décimaux comme `mac_free_gb` du Day-0, au moins `DISQUE_MIN_GO`, sinon « N Go libres, 100 exigés : `bin/mca-init-day0-kiac_mca.sh --trim-nodes` si un ancien cluster existe, sinon libérez de la place ») ; droits (`id -Gn` contient le mot `admin`, sinon « l'utilisateur n'est pas administrateur du Mac ») ; Internet (`curl -sS -m 15 -o /dev/null -I https://github.com` **et** `https://huggingface.co` réussissent, sinon « pas d'accès à github.com / huggingface.co ») ; outils d'Apple (`xcode-select -p` réussit, sinon « outils de développement d'Apple absents : `xcode-select --install` ») |
| 0 | `mac_avertissements` | macOS : `sw_vers -productVersion`, partie avant le premier point ≠ `MACOS_VERIFIE` → « macOS X : non vérifié (MCA est vérifié sous macOS 26) ; l'installation continue » |
| 1 | `homebrew_fait` | `command -v brew` ou `[ -x "$BREW_PREFIX/bin/brew" ]` |
| 2 | `outils_faits` | `kubectl`, `helm`, `crane`, `shellcheck`, `kiac`, `container` trouvés par `command -v` (après `brew shellenv`, voir §5.2) **et** `python3 -c 'import sys; sys.exit(sys.version_info < (3, 10))'` réussit |
| 3 | `moteur_fait` | `container system status` réussit |
| 4 | `console_faite` | `"$CONSOLE" --verifier` réussit (sortie jetée) |
| 5 | `telechargements_faits` | chaque ligne de `$LISTE` : `fichier_intact CHEMIN TAILLE EMPREINTE` (§4.5) |
| 6 | `omlx_fait` | `$OMLX_APP` existe **et** `$HOME/.omlx/models/$MODELE/config.json` existe **et** la clé (`OMLX_API_KEY_FILE`) existe et n'est pas vide (`test -s`, jamais lue) **et** oMLX répond `200` ou `401` sur `http://127.0.0.1:<port de OMLX_BASE_URL>/v1/models` (`curl -s -o /dev/null -m 5 -w '%{http_code}'`) |
| 7 | `adresse_bonne` | `container network inspect default \| jq -r '.[0].status.ipv4Gateway'` (filtre du manuel `installation.md`) égale l'hôte de `OMLX_BASE_URL` |
| 8 | `cache_present` | `.local/offline-images/images.txt` existe (en mode installation, le script 1 est **toujours** lancé : il saute lui-même ce qui est fait) |
| 9 | `plateforme_installee` | `"$PLATEFORME" status --json \| jq -r .etat` ≠ `aucun-cluster` (et ≠ vide) |
| 10 | `jeton_present` | `test -s "$RACINE/.local/secrets/woodpecker-token.txt"` (jamais lu) |
| 13 | `en_pause` | `"$PLATEFORME" status --json \| jq -r .etat` = `pause` |

### 4.5 Fichiers téléchargés : contrôle

```bash
fichier_intact() { # CHEMIN TAILLE EMPREINTE : 0 si $DL/CHEMIN existe, a la taille et l'empreinte attendues
    local F="$DL/$1" T
    [ -f "$F" ] || return 1
    T="$(stat -f '%z' "$F")"; [ "$T" = "$2" ] || return 1
    case "$3" in
        sha256:*) [ "$(shasum -a 256 "$F" | awk '{print $1}')" = "${3#sha256:}" ] ;;
        git:*) [ "$(git hash-object --no-filters "$F")" = "${3#git:}" ] ;;
        *) return 1 ;;
    esac
}
```
`--no-filters` est obligatoire : sans lui, `git hash-object` lancé dans le dépôt MCA appliquerait les réglages du dépôt. La lecture de la liste ignore les lignes vides et celles qui commencent par `#` ; une ligne qui n'a pas quatre champs fait échouer la commande (`die "config/downloads.txt, ligne N : quatre champs attendus"`).

Le SHA-256 d'un fichier de 5,3 Go prend environ 15 s : `--check` le fait quand même (exactitude d'abord) et l'annonce (`vérification des empreintes des téléchargements (≈ 30 s)…`).

### 4.6 `--check`

Déroulé :
1. Titre : `Installation de MCA, essai à blanc : rien n'est modifié.`
2. Étape 0 : afficher chaque avertissement (`⚠`) et chaque point bloquant (`✖ bloquant : …`).
3. Si `plateforme_installee` : afficher `✔ une plateforme est déjà installée sur ce Mac (état : <état>) : contrôle complet : bin/mca-init-day0-kiac_mca.sh --verify` ; les étapes 1 à 13 sont quand même listées.
4. Étapes 1 à 13 : `pret` ou `a_faire` avec la commande exacte qu'exécuterait l'installation. Commandes à afficher :

| N° | Libellé | Commande affichée si à faire |
|---|---|---|
| 1 | Homebrew | `bin/setup_mca.sh (installeur officiel de Homebrew, mot de passe du Mac)` |
| 2 | Outils (`config/Brewfile`) | `brew bundle --file config/Brewfile --no-upgrade` ; si `container` manque : `brew install container` ; si `python3` < 3.10 : `python3 trop ancien (X.Y) : brew bundle installe la formule python` |
| 3 | Moteur `container` | `container system start --enable-kernel-install` |
| 4 | Console | `bin/console_mca.sh --installer` |
| 5 | Téléchargements (`config/downloads.txt`, ≈ 6,9 Go) | `bin/setup_mca.sh (télécharge N fichier(s) manquant(s) dans .local/downloads/, ≈ X Go)` |
| 6 | oMLX et son modèle | `bin/setup_mca.sh (installe oMLX 0.7.2, sa clé et son modèle)` ; si oMLX est installé mais ne répond pas : `ouvrez oMLX (/Applications/oMLX.app), puis : python3 code/mca/workers/llm_preflight.py` |
| 7 | Adresse du Mac vue des machines virtuelles | si le moteur tourne et l'adresse diffère : `✖ bloquant : les machines virtuelles voient le Mac en <A>, config/mca.env dit <B> : corrigez OMLX_BASE_URL dans config/mca.env` (c'est un **no-go**) ; si le moteur ne tourne pas : `à vérifier après l'étape 3` |
| 8 | Cache d'images | `bin/offline_images_download_script_kiac_mca.sh` |
| 9 | Plateforme, phase 1 (Day-0) | `bin/mca-init-day0-kiac_mca.sh` |
| 10 | Jeton Woodpecker | `bin/setup_mca.sh (ouvre les pages, puis lit le jeton dans le presse-papier)` |
| 11 | Plateforme, phase 2 | `bin/mca-init-day0-kiac_mca.sh --finalize` |
| 12 | Verdict | `bin/mca-init-day0-kiac_mca.sh --verify` (toujours « à faire » si la plateforme n'est pas installée ; sinon renvoi du point 3) |
| 13 | Pause | `bin/platform_mca.sh pause` |

5. Verdict : `GO : l'installation peut commencer (N étape(s) à faire) : bin/setup_mca.sh` (code 0) s'il n'y a aucun point bloquant (étape 0 et étape 7) ; sinon `NO-GO : <points bloquants séparés par « ; »>` (code 1).

`--check` n'appelle **jamais** : `brew install`, `brew bundle`, `sudo`, `curl -o`, `curl -C`, `hdiutil`, `cp`, `mkdir`, `container system start`, `omlx-cli`, `open`, le script 1, le Day-0, `"$PLATEFORME"` autre que `status --json`, `"$CONSOLE"` autre que `--verifier`. Il n'écrit pas `$RAPPORT`. Avant `--check`, si `brew` est à `$BREW_PREFIX/bin/brew` mais pas dans le `PATH`, on peut évaluer `brew shellenv` (cela ne change que l'environnement du processus).

### 4.7 Tests : `code/tests/test_setup.sh` (nouveau)

Construire sur le modèle de `code/tests/test_plateforme.sh` (lire ses 130 premières lignes avant d'écrire) :
- `TMP` jetable ; projet copié dans `$P` : `bin/setup_mca.sh`, `config/Brewfile`, `config/mca.env` ; liste de test `$TMP/downloads.txt` à deux petits fichiers (un `sha256:`, un `git:`), dont le contenu est fabriqué par le test et l'empreinte calculée par le test (`shasum`, `git hash-object --no-filters`) ;
- `export HOME="$TMP/home" MCA_APPLICATIONS_DIR="$TMP/Applications" MCA_BREW_PREFIX="$TMP/brew" MCA_DOWNLOADS_LIST="$TMP/downloads.txt" MCA_DOWNLOADS_DIR="$TMP/dl" MCA_SETUP_RAPPORT="$TMP/rapport.txt" MCA_SETUP_DISQUE="$TMP" MCA_DAY0_SCRIPT=… MCA_SCRIPT1=… MCA_CONSOLE_SCRIPT=… MCA_PLATEFORME_SCRIPT=… MCA_LLM_PREFLIGHT=… MCA_ETAT_FICHIER="$TMP/etat.json"` (les quatre scripts appelés sont des faux qui journalisent leurs arguments dans `$APPELS` et répondent selon des fichiers témoins de `$FAKE`) ;
- faux outils en tête du `PATH`, chacun journalisant `nom args` dans `$APPELS` : `uname` (`arm64`, ou `x86_64` si `$FAKE/intel`), `sw_vers` (`26.7.2`, ou le contenu de `$FAKE/macos`), `df` (place selon `$FAKE/go-libres`, défaut 300), `id` (`staff admin`, ou `staff` si `$FAKE/pas-admin`), `xcode-select` (0), `curl` (voir ci-dessous), `sudo` (journalise, sort en 0), `brew` (`shellenv bash` → `export PATH="$MCA_BREW_PREFIX/bin:$PATH"` ; `list --versions X` → `X 9.9.9` si `$FAKE/brew-X` existe ; `bundle …` → crée les faux outils manquants dans `$TMP/brew/bin` ; `install container` → crée le faux `container`), `container` (`system status` selon `$FAKE/moteur-arrete`, `system start …`, `network inspect default` → `[{"status":{"ipv4Gateway":"192.168.64.1"}}]` ou le contenu de `$FAKE/passerelle`, `--version`), `kiac`, `kubectl`, `helm`, `crane`, `shellcheck` (simples présences, créés par le faux `brew bundle` dans `$TMP/brew/bin` pour le scénario « Mac neuf »), `hdiutil` (`attach` → crée `$TMP/volume/oMLX.app/Contents/{Info.plist,MacOS/omlx-cli}` et affiche le point de montage ; échoue si `$FAKE/hdiutil-ko`), `open` (journalise l'adresse), `pbpaste`, `openssl` (`rand -hex 32` → une valeur fixe de test, `0123…`), `lsof` (vide, ou un processus si `$FAKE/port-pris`), `python3` **n'est pas faux** (le vrai Python lance le faux préflight `MCA_LLM_PREFLIGHT`, un petit script qui sort selon `$FAKE/preflight-ko`) ;
- faux `curl` : `-I https://github.com` et `https://huggingface.co` → 0, sauf `$FAKE/sans-internet` ; `…/install.sh` → affiche un script qui crée le faux `brew` dans `$TMP/brew/bin` ; adresse d'un fichier de la liste de test → écrit son contenu dans le fichier donné après `-o` (ou un contenu faux si `$FAKE/telechargement-faux`) ; `…/v1/models` → `200` si `$FAKE/omlx-repond`, sinon `000` ;
- l'outil `avec_terminal` de `code/tests/test_confirmations_destruction.sh` (copier la fonction) pour les cas qui demandent un terminal.

Cas de **L4a** (`--check`) :
1. Mac neuf (aucun `brew`, aucun outil, rien dans `$TMP/dl`) → code 0, `GO`, chaque étape 1 à 13 « à faire » avec sa commande ; ensuite `$HOME`, `$TMP/dl`, `$TMP/Applications`, `$TMP/rapport.txt` n'existent pas ou sont inchangés, et `$APPELS` ne contient aucun des appels interdits du §4.6.
2. `$FAKE/intel` → code 1, `NO-GO`, `puce Intel`.
3. `$FAKE/go-libres` = 40 → code 1, `40 Go libres, 100 exigés`.
4. `$FAKE/pas-admin` → code 1, `administrateur`.
5. `$FAKE/sans-internet` → code 1, `github.com`.
6. `$FAKE/macos` = `27.1` → code 0 et `non vérifié`.
7. Moteur en marche, `$FAKE/passerelle` = `[{"status":{"ipv4Gateway":"192.168.65.1"}}]` → code 1, `192.168.65.1`, `OMLX_BASE_URL`.
8. Téléchargements présents et intacts → étape 5 « prêt » ; un fichier modifié d'un octet → « à faire ».
9. Faux `status --json` qui rend `{"etat":"pause"}` → la sortie dit `une plateforme est déjà installée` et cite `--verify`.
10. Option inconnue → code 2, `$APPELS` vide.

### 4.8 Contrôles et documentation de L4a

- `bin/check_all.sh` : ajouter `bin/setup_mca.sh` et `code/tests/test_setup.sh` à `SCRIPTS=(…)`, et le contrôle :
  `CONTROLES+=(--shell "Installation en une commande (test_setup.sh)" 'code/tests/test_setup.sh | tee /dev/stderr | tail -1 | grep -q "RÉUSSISSENT"')`
  (le test finit par `TOUS LES TESTS DE setup_mca.sh RÉUSSISSENT`).
- `docs/manuals/commands/all-commands.md` (**lu par le code**) : nouveau §12 « Installer la plateforme en une commande : `bin/setup_mca.sh` », placé juste avant « Annexe A » (usage, options, codes de sortie, étapes et leur « déjà fait si », variables `CONFIRM_SETUP` et `MCA_…` de test) ; deux lignes d'index : `bin/setup_mca.sh` 🟠 « Installe la plateforme sur un Mac neuf, jusqu'au verdict (une confirmation o/N) » § 12, et `bin/setup_mca.sh --check` 🟢 « Essai à blanc de l'installation : prêt / à faire, go / no-go » § 12. Le nombre de lignes d'index passe à 48 : `test_vrai_index_35_lignes` (`code/tests/test_console_catalogue.py`) et les entrées du catalogue de la console (`code/mca/console/commandes.toml`) suivent dans ce même commit (voir L5 §7.1 pour les entrées `setup` et `setup-check` : les ajouter dès ce lot, sinon le test « chaque ligne d'index est couverte » échoue).

Commit : `MCA-313 : setup_mca.sh, listes et essai à blanc --check`.

---

## 5. Lot L4b — installation, étapes 0 à 7

### 5.1 Confirmation (une seule, avant toute installation)

En mode installation :
1. Afficher le même tableau que `--check` (§4.6, points 1 à 4), sans le verdict.
2. S'il y a un point bloquant : `NO-GO : …`, code 1, rien n'est fait.
3. Si `plateforme_installee` : ajouter `Une plateforme existe déjà sur ce Mac (état : X) : l'installation la reprend sans rien supprimer.`
4. Annoncer : `Le mot de passe du Mac sera demandé : pour installer Homebrew (s'il manque) et pour /etc/hosts. Vers la fin, un seul geste : copier le jeton Woodpecker (les pages s'ouvriront). Durée : 1 à 3 h selon Internet.`
5. Question : sans terminal (`[ -t 0 ]` faux) : refuser sauf `CONFIRM_SETUP=1` (`Refusé : pas de terminal pour confirmer. Relancez avec CONFIRM_SETUP=1. Rien n'a été fait.`, code 1). Avec terminal : `read -r -p "   Installer ? [o/N] "` ; seules `o`, `O`, `oui`, `Oui`, `OUI` continuent (même code que `confirmer_plateforme` de `bin/platform_mca.sh`) ; sinon `Refusé : réponse « … ». Rien n'a été fait.`, code 1.

Chaque étape ensuite : `say "N/13 — <libellé>"`, mesure de sa durée (`SECONDS`), puis soit `ok "déjà fait"` (fonction « déjà fait si » vraie), soit l'action, puis une seconde vérification par la même fonction : si elle est encore fausse, `die "<étape> : <ce qui manque> ; corrigez puis relancez bin/setup_mca.sh (les étapes faites ne seront pas refaites)."`. Ce message de reprise est le même partout.

### 5.2 Étape 1 — Homebrew

- Si `homebrew_fait` : rien à installer.
- Sinon : annoncer `Mot de passe du Mac : pour installer Homebrew.` ; `sudo -v` (en cas d'échec : `die`) ; puis `NONINTERACTIVE=1 /bin/bash -c "$(curl -fsSL "$HOMEBREW_INSTALL_URL")"` (`research.md` §4.3 : en mode non interactif l'installeur exige un `sudo -v` juste avant).
- Dans les deux cas : `eval "$("$BREW_PREFIX/bin/brew" shellenv bash)"` si `brew` n'est pas déjà dans le `PATH` ; puis, si `~/.zprofile` ne contient pas déjà la chaîne `brew shellenv`, y ajouter **une** ligne : `eval "$(/opt/homebrew/bin/brew shellenv zsh)"` (avec `$BREW_PREFIX` à la place de `/opt/homebrew`, pour les tests ; créer `~/.zprofile` s'il n'existe pas ; `ok "~/.zprofile : ligne Homebrew ajoutée"`).

### 5.3 Étape 2 — outils

- Si `outils_faits` : rien. Sinon :
  - si l'un de `kubectl`, `helm`, `crane`, `shellcheck`, `kiac` manque, ou `python3` < 3.10 : `brew bundle --file "$BREWFILE" --no-upgrade` ;
  - si `command -v container` échoue : `brew install container` (sinon le `container` présent est gardé, quel que soit son origine) ;
  - après, `hash -r` puis `outils_faits` doit être vrai.
- Relevé des versions (toujours, même si rien n'est installé ; texte gardé pour le compte rendu, §6.6) : pour chaque ligne `brew "X"  # ref V` et `cask "…/kiac"  # ref V` de `config/Brewfile`, la version installée (`brew list --versions X | awk '{print $2}'` ; pour un outil présent hors Homebrew, la première suite `chiffres.chiffres.chiffres` de `X --version`, de `kiac version` pour kiac, de `python3 --version`, de `kubectl version --client` pour kubernetes-cli) ; `container --version` et la référence `1.5.0` lue dans le commentaire `# ref container 1.5.0`. Chaque écart : `warn "<outil> <installé> (référence <ref>) : versions différentes du MacBook Pro ; aligner les Mac : MCA-310"`. Un écart n'arrête jamais rien.

### 5.4 Étape 3 — moteur `container`

Si `moteur_fait` : rien. Sinon `container system start --enable-kernel-install` (télécharge son noyau la première fois, ≈ 700 Mo). Puis `kiac doctor` est affiché pour information s'il existe (son code n'arrête rien).

### 5.5 Étape 4 — console

Si `console_faite` : rien. Sinon `"$CONSOLE" --installer` (Python de Homebrew, désormais en tête du `PATH`).

### 5.6 Étape 5 — gros téléchargements

Pour chaque ligne de `$LISTE` dont `fichier_intact` est faux :
1. `mkdir -p "$(dirname "$DL/$CHEMIN")"`.
2. Si `$DL/$CHEMIN` existe (donc faux) : `mv -f "$DL/$CHEMIN" "$DL/$CHEMIN.rejete"` et `warn "<chemin> : taille ou empreinte fausse : mis de côté (<chemin>.rejete, à effacer à la main) et retéléchargé"`.
3. `curl -fL --retry 3 --retry-delay 5 -C - -o "$DL/$CHEMIN.part" "$ADRESSE"` (`--progress-bar` si la taille dépasse 100 Mo, `-sS` sinon). `-C -` reprend un `.part` interrompu.
4. Si le `.part` n'a pas la bonne taille ou la bonne empreinte : `mv -f` en `.rejete` (même message), puis **un** nouvel essai depuis zéro ; second échec → `die`.
5. Sinon `mv "$DL/$CHEMIN.part" "$DL/$CHEMIN"` et `ok`.

Avant de commencer : afficher le nombre de fichiers et la taille totale à télécharger (somme des tailles des lignes manquantes, en Go à une décimale). **Aucun `rm` dans `bin/setup_mca.sh`** (un test le vérifie, §5.10).

### 5.7 Étape 6 — oMLX

Le port et l'hôte viennent de `OMLX_BASE_URL` (`http://192.168.64.1:8000/v1` → hôte `192.168.64.1`, port `8000`).

**Cas A, oMLX déjà installé** (`$OMLX_APP` existe et n'a pas été installé par cette commande) :
- version : `plutil -extract CFBundleShortVersionString raw "$OMLX_APP/Contents/Info.plist"` ; différente de `OMLX_VERSION_REF` → `warn` ;
- **aucun réglage n'est touché** : ni `~/.omlx/settings.json`, ni la clé ;
- si `$HOME/.omlx/models/$MODELE/config.json` manque : copie du modèle (point c du cas B) ;
- si oMLX ne répond pas sur `127.0.0.1:<port>` : `die "oMLX est installé mais ne répond pas : ouvrez-le (open \"$OMLX_APP\"), vérifiez dans ses réglages la clé (celle de ~/.omlx/api_key), l'adresse d'écoute (127.0.0.1,<hôte>) et le port (<port>), puis relancez bin/setup_mca.sh"`.

**Cas B, oMLX absent** :
- a. **Port** : si `lsof -nP -iTCP:<port> -sTCP:LISTEN` affiche quelque chose → `die "le port <port> est déjà pris : lsof -nP -iTCP:<port> -sTCP:LISTEN pour voir par qui"`.
- b. **Application** : `M="$(mktemp -d /tmp/mca-omlx.XXXXXX)"` ; `hdiutil attach -nobrowse -readonly -mountpoint "$M" "$DL/omlx/oMLX-0.7.2-macos26-27.dmg"` ; `cp -R "$M/oMLX.app" "$APPS/"` ; `hdiutil detach "$M"` (toujours, même après un échec de la copie : `trap` local ou appel dans les deux branches).
- c. **Réglages, avant le premier lancement** (l'assistant de premier lancement ne s'ouvre que si `settings.json` manque : `research.md` §3.1) :
  - `mkdir -p "$HOME/.omlx"` ; `chmod 700 "$HOME/.omlx"` ;
  - la clé : seulement si `OMLX_API_KEY_FILE` n'existe pas : `( umask 077; openssl rand -hex 32 > "$OMLX_API_KEY_FILE" )`. **Jamais** afficher la clé, jamais la passer en argument de commande, jamais l'écrire dans le compte rendu ;
  - `settings.json` : seulement s'il n'existe pas, écrit avec `umask 077` par
    ```bash
    jq -n --rawfile k "$OMLX_API_KEY_FILE" --arg h "127.0.0.1,$HOTE" --argjson p "$PORT" \
       '{server: {host: $h, port: $p}, auth: {api_key: ($k | rtrimstr("\n"))}}' > "$HOME/.omlx/settings.json"
    ```
    (`--rawfile` : la clé ne passe pas par la ligne de commande). Un fichier déjà présent n'est **jamais** remplacé.
  - **À vérifier avant d'écrire ce code** (lecture seule, sur GitHub) : dans `https://github.com/jundot/omlx/blob/v0.7.2/omlx/settings.py`, les noms exacts des clés `server.host`, `server.port`, `auth.api_key`, et qu'un fichier partiel est complété par les valeurs par défaut. Si ce n'est pas le cas : s'arrêter et le dire à l'utilisateur (§0.2).
- d. **Modèle** : `mkdir -p "$HOME/.omlx/models/mlx-community"` ; `cp -c -R "$DL/models/$MODELE" "$HOME/.omlx/models/mlx-community/"` (clone APFS : pas de place disque en plus) ; si `cp -c` échoue (volume non APFS), `cp -R` avec un `warn` (≈ 6 Go de plus).
- e. **Démarrage** : `"$OMLX_CLI" start` ; attendre au plus 120 s (pas de 5 s) que `http://127.0.0.1:<port>/v1/models` réponde `200` ou `401`.
- f. **Contrôle** : `python3 "$PREFLIGHT"` (il lit `config/mca.env` et la clé lui-même ; il vise `OMLX_BASE_URL`, qui n'existe peut-être pas encore : lui passer `OMLX_BASE_URL="http://127.0.0.1:<port>/v1"` dans son environnement pour ce contrôle local).

**Si a à f échoue** (code non nul d'une commande, ou délai dépassé) : afficher le geste guidé, puis `exit 1` :
```text
L'installation automatique d'oMLX n'a pas abouti ; faites-la à la main, puis relancez bin/setup_mca.sh :
  1. open .local/downloads/omlx/oMLX-0.7.2-macos26-27.dmg   puis glissez oMLX dans Applications
  2. ouvrez oMLX ; dans ses réglages : clé = celle du fichier ~/.omlx/api_key (pbcopy < ~/.omlx/api_key, puis collez),
     adresse d'écoute = 127.0.0.1,<hôte>, port = <port>
  3. modèle : cp -c -R .local/downloads/models/mlx-community/Qwen3.5-9B-MLX-4bit ~/.omlx/models/mlx-community/
  4. contrôle : python3 code/mca/workers/llm_preflight.py
```
(utiliser `printf` ou un heredoc protégé `<<'TEXTE'` avec substitution faite à part : le texte contient des caractères spéciaux.)

### 5.8 Étape 7 — adresse vue des machines virtuelles

`adresse_bonne` faux → `die "les machines virtuelles voient le Mac en <A>, config/mca.env dit <B> (OMLX_BASE_URL) : corrigez OMLX_BASE_URL dans config/mca.env, puis relancez bin/setup_mca.sh"`. Aucune autre action.

### 5.9 Ce que la commande ne fait jamais (à vérifier en relisant le code avant le commit)

Effacer un fichier (`rm`) ; recréer ou supprimer un cluster (`RECREATE_CLUSTER`, `--destroy`, `kiac delete`) ; modifier les réglages d'un oMLX qu'elle n'a pas installé ; lire, afficher ou recopier un secret (`.local/secrets/*`, la clé) ; installer quoi que ce soit avant la confirmation.

### 5.10 Tests de L4b (dans `code/tests/test_setup.sh`)

1. Sans terminal ni `CONFIRM_SETUP` → code 1, `CONFIRM_SETUP=1`, `$APPELS` ne contient ni `sudo`, ni `brew`, ni `curl -fL`, ni `hdiutil`.
2. Au terminal, réponse `n` → code 1, rien installé ; réponse `o` → l'installation commence.
3. Mac neuf, `CONFIRM_SETUP=1`, faux Day-0 et suivants qui réussissent : dans `$APPELS`, `sudo -v` **avant** l'appel à l'installeur de Homebrew ; `brew bundle --file … --no-upgrade` ; `brew install container` ; `container system start --enable-kernel-install` ; `--installer` de la console ; les deux téléchargements ; `hdiutil attach` puis `hdiutil detach` ; `omlx-cli start` ; préflight. Puis : `$HOME/.zprofile` contient **une** ligne `brew shellenv` ; `$HOME/.omlx/api_key` et `settings.json` existent en mode `600` (`stat -f '%Lp'` → `600`) ; `settings.json` contient `"127.0.0.1,192.168.64.1"` et le port `8000` ; la valeur fixe du faux `openssl` **n'apparaît pas** dans la sortie de la commande ni dans `$TMP/rapport.txt` ; le modèle est dans `$HOME/.omlx/models/mlx-community/…`.
4. Relance du cas 3 : aucun nouvel appel à `sudo`, `brew bundle`, `brew install`, `curl -fL`, `hdiutil`, `openssl` ; `~/.zprofile` a toujours **une seule** ligne `brew shellenv`.
5. `container` déjà présent (faux `container` dans `$BIN` dès le départ) → `brew install container` jamais appelé.
6. `settings.json` et clé déjà présents (contenus témoins) → inchangés après l'installation (comparer avec `cmp`).
7. oMLX déjà installé en version `0.7.1` (faux `Info.plist`) et qui répond → `warn` « 0.7.1 », `hdiutil` jamais appelé, `settings.json` non créé.
8. `$FAKE/hdiutil-ko` → code 1, le geste guidé est affiché (`glissez oMLX dans Applications`), le script 1 et le Day-0 ne sont pas appelés.
9. `$FAKE/telechargement-faux` au premier appel seulement → le fichier est mis en `.rejete`, retéléchargé, `ok` ; toujours faux → code 1.
10. `.part` présent d'un précédent essai → le faux `curl` reçoit `-C -`.
11. `$FAKE/port-pris` (oMLX absent) → code 1, `lsof -nP -iTCP:8000`.
12. `$FAKE/passerelle` différente → code 1 à l'étape 7, le script 1 n'est pas appelé.
13. `grep -c 'rm ' "$P/bin/setup_mca.sh"` vaut 0 ; `grep -c 'RECREATE_CLUSTER\|--destroy\|kiac delete' "$P/bin/setup_mca.sh"` vaut 0.
14. Un écart de version (faux `brew list --versions helm` → `helm 4.4.0`) → `warn` qui cite `4.3.1` et `MCA-310`, l'installation continue.

Commit : `MCA-313 : setup_mca.sh, étapes 0 à 7 (outils, oMLX)`.

---

## 6. Lot L4c — installation, étapes 8 à 13

### 6.1 Étape 8 — cache d'images

Toujours : `"$SCRIPT1"` (il saute ce qui est fait, `[Skip]`). Code non nul → `die` (message de reprise).

### 6.2 Étape 9 — Day-0, phase 1

Toujours (le Day-0 réutilise un cluster existant sans rien supprimer) : `MCA_GUIDE_JETON=1 "$DAY0"`. Le mot de passe du Mac y est demandé pour `/etc/hosts`. Le Day-0 enchaîne lui-même `finalize`, qui demande le jeton Woodpecker s'il manque (§6.3). Code non nul → `die` (message de reprise).

### 6.3 Étapes 10 et 11 — jeton Woodpecker (geste guidé raccourci, décision 45.1)

**Changement dans le Day-0**, fonction `acquire_wp_token` (vers la ligne 2514 de `bin/mca-init-day0-kiac_mca.sh`) : après la garde `[ -t 0 ] && [ -t 1 ] || return 1` et avant la question existante, ajouter :

```bash
    if [ "${MCA_GUIDE_JETON:-0}" = "1" ] && command -v open >/dev/null 2>&1; then
        echo "  Jeton Woodpecker : trois gestes dans le navigateur (les pages s'ouvrent pour vous)."
        echo "  1. Forgejo : connectez-vous avec $ADMIN_USER (mot de passe : FORGEJO_ADMIN_PASSWORD de .local/secrets/mca.secrets.env,"
        echo "     ou, si ce fichier n'existe pas, la valeur de config/mca.secrets.env.example)."
        open "http://$FORGEJO_HOST/user/login" >/dev/null 2>&1 || true
        read -r -p "     Entrée quand vous êtes connecté… " _ || true
        echo "  2. Woodpecker : cliquez Login, puis Autoriser dans Forgejo."
        open "http://$WOODPECKER_HOST" >/dev/null 2>&1 || true
        read -r -p "     Entrée quand Woodpecker vous a connecté… " _ || true
        echo "  3. Woodpecker : copiez le jeton personnel (Personal Access Token) de la page qui s'ouvre."
        open "http://$WOODPECKER_HOST/user/cli-and-api" >/dev/null 2>&1 || true
    fi
```
(La valeur du mot de passe n'est **jamais** affichée. Vérifier que `ADMIN_USER`, `FORGEJO_HOST`, `WOODPECKER_HOST` sont bien les noms de variables du Day-0 : `grep -n 'ADMIN_USER=\|FORGEJO_HOST=\|WOODPECKER_HOST=' bin/mca-init-day0-kiac_mca.sh`.) La question existante suit (« Collez-le ici … ou appuyez sur Entrée pour lire le presse-papier ») : rien d'autre ne change. Sans `MCA_GUIDE_JETON=1`, le comportement est exactement celui d'aujourd'hui.

**Dans `bin/setup_mca.sh`**, après l'étape 9 :
- si `jeton_present` : `ok` (étapes 10 et 11 déjà faites par le Day-0) ;
- sinon (jeton refusé ou geste abandonné) : `MCA_GUIDE_JETON=1 "$DAY0" --finalize` ; code non nul → `die` (message de reprise) ; `jeton_present` encore faux → `die "jeton Woodpecker absent : relancez bin/setup_mca.sh (les pages se rouvriront)"`.

### 6.4 Étape 12 — verdict et Quick Start

- `"$DAY0" --verify` ; code non nul → `die "contrôle final en échec (voir ci-dessus) ; corrigez puis relancez bin/setup_mca.sh"`.
- Puis, **seulement avec un terminal** : `read -r -p "   Lancer le Quick Start de recette ? [o/N] "` ; `o`/`oui` → `"$CONSOLE" recette quick-start --fil` (il pose lui-même « Lancer le test ? ») ; son code n'arrête pas l'installation (`warn` s'il est non nul). Sans terminal : la question n'est pas posée, `echo "  Quick Start : bin/console_mca.sh recette quick-start --fil"`.

### 6.5 Étape 13 — Pause

Si `en_pause` : `ok`. Sinon `"$PLATEFORME" pause` ; code non nul → `warn` (la plateforme est installée ; `bin/platform_mca.sh pause` à relancer) et le code final de la commande devient 1.

### 6.6 Compte rendu final

Affiché, et écrit dans `$RAPPORT` (`mkdir -p "$(dirname "$RAPPORT")"` ; fichier **remplacé** à chaque installation, par `>` ; jamais lu par la commande) :
```text
MCA — compte rendu d'installation (<date au format AAAA-MM-JJ HH:MM>, <nom du Mac : scutil --get ComputerName>, macOS <version>)
Versions : <une ligne par outil : nom installé (référence ref)>, container <v>, kiac <v>, oMLX <v>, Python <v>
Écarts avec le MacBook Pro de référence : <liste, ou « aucun »>
Durées : 1 Homebrew <s> · 2 outils <s> · … · 13 Pause <s> · total <min>
Verdict : <VERT : plateforme installée, vérifiée, en Pause | ROUGE : <raison>>
```
`$RAPPORT` n'est jamais écrit par `--check`, ni avant la confirmation. Si la commande s'arrête par `die` après la confirmation, le compte rendu est quand même écrit avec `Verdict : ROUGE : <message du die>` (fonction `rapport` appelée par `die` quand le mode est `installer` et la confirmation donnée ; attention au piège `set -e` dans un `trap` : `die` appelle `rapport || true`).

Dernière ligne de la commande en cas de succès : `✔ MCA est installé, vérifié et en Pause. Mettre en service : bin/platform_mca.sh production · console : bin/console_mca.sh`.

### 6.7 Tests de L4c

Dans `code/tests/test_setup.sh` :
1. Parcours complet (Mac déjà prêt pour les étapes 0 à 7) : ordre dans `$APPELS` : script 1, Day-0 avec `MCA_GUIDE_JETON=1` (le faux Day-0 journalise cette variable), `--verify`, `pause` ; code 0 ; `$TMP/rapport.txt` contient `Verdict : VERT` et `Durées`.
2. Faux Day-0 qui ne crée pas le jeton → `--finalize` appelé avec `MCA_GUIDE_JETON=1` ; s'il le crée → suite normale ; s'il ne le crée pas → code 1, `jeton Woodpecker absent`.
3. `--verify` en échec → code 1, `pause` non appelé, rapport `ROUGE`.
4. Au terminal, réponse `o` à la question du Quick Start → `recette quick-start --fil` appelé ; réponse vide → non appelé ; sans terminal → non appelé, la commande est affichée.
5. `status --json` déjà `pause` → `pause` non appelé.
6. Le rapport ne contient ni la valeur fixe du faux `openssl`, ni le contenu d'un faux `.local/secrets/woodpecker-token.txt`.

Dans `code/tests/test_plateforme.sh` (il copie déjà le Day-0) ou `code/tests/test_day0_generation.sh`, section `# --- jeton Woodpecker guidé (MCA-313) ---` : charger la copie du Day-0 (`MCA_SOURCE_ONLY=1`), redéfinir `load_wp_token() { return 0; }`, faux `open` et `pbpaste` en tête du `PATH`, `WOODPECKER_TOKEN_FILE` vers un fichier jetable ; dans `avec_terminal` (copié de `test_confirmations_destruction.sh`) répondre `Entrée` trois fois puis `Entrée` (lecture du presse-papier) :
- avec `MCA_GUIDE_JETON=1` → `open` reçoit, dans cet ordre, `http://forgejo.local/user/login`, `http://woodpecker.local`, `http://woodpecker.local/user/cli-and-api` ; le jeton du faux `pbpaste` est écrit ; la sortie ne contient pas la valeur de `FORGEJO_ADMIN_PASSWORD` (la poser à une valeur témoin dans l'environnement du test) ;
- sans la variable → `open` n'est jamais appelé.

### 6.8 Documentation de L4c (même commit)

- `docs/manuals/commands/all-commands.md` §12 complété (étapes 8 à 13, compte rendu, `MCA_GUIDE_JETON` dans §2.2 du Day-0). **Contrôle complet.**
- `docs/manuals/administrator/installation.md` : **réécrit en tête** : « Installer en une commande » (juste après `git clone` : `bin/setup_mca.sh --check`, puis `bin/setup_mca.sh` ; ce qui est demandé : mot de passe du Mac, jeton Woodpecker ; durée ; ce qui est posé sur le Mac et où ; une seule plateforme par Mac ; relancer après une interruption ; désinstaller : `bin/teardown_mca.sh --purge-images`) ; la procédure actuelle devient l'annexe « Installation à la main » ; prérequis Python corrigés (« Python 3.10 ou plus, bibliothèque standard seulement, pour les tests et le préflight ; Homebrew installe le sien » à la place de « Python 3.12+ avec `requests`, `fastapi`, `uvicorn`, `pyyaml` ») ; **remède** si le cluster ne se crée pas avec `container` 1.6.x de Homebrew : `brew uninstall container`, puis le paquet signé d'Apple 1.5.0 `https://github.com/apple/container/releases/download/1.5.0/container-1.5.0-installer-signed.pkg` (SHA-256 `a24808cb202318fa1c3bbee0c6c6887fe1225fe899d7b687a0ddd939bd6573f8`, à vérifier par `shasum -a 256`), `pkgutil --check-signature <paquet>`, `sudo installer -pkg <paquet> -target /`, puis relancer `bin/setup_mca.sh` (`research.md` §3.3, §3.4).
- `docs/manuals/administrator/business-rules.md` : « oMLX installé par MCA écoute seulement sur le Mac et le réseau des machines virtuelles (`127.0.0.1,<adresse de OMLX_BASE_URL>`), avec une clé propre au Mac ; un oMLX déjà installé n'est jamais réglé par MCA (MCA-313, décision 40.2). »
- `PROJECT_RULES.md` §3 (arborescence, ligne `.local/`) et `README.md` (paragraphe « Fichiers locaux ») : ajouter le sous-dossier `downloads/` (gros téléchargements de l'installation : `.dmg` d'oMLX, modèle d'IA).
- `AGENTS.md` §4 : ajouter `bin/setup_mca.sh` (installation en une commande) à la carte, en tête de la ligne « Script 1 … ; script 2 … » (voir §8.3 pour la taille).
- `docs/architecture/inventory.md` : `bin/setup_mca.sh`, `config/Brewfile`, `config/downloads.txt`.

Commit : `MCA-313 : setup_mca.sh, étapes 8 à 13 et jeton guidé`.

---

## 7. Lot L5 — la console

### 7.1 Catalogue (`code/mca/console/commandes.toml`)

Entrées à ajouter (les deux premières dès L4a, cf. §4.8) :

```toml
[[commande]]
id = "setup"
index = "bin/setup_mca.sh"
commande = ["bin/setup_mca.sh"]
risque = "orange"
ancre = "12"
lancable = true
confirmation_interne = true
saisie_possible = true
duree_s = 7200

[[commande]]
id = "setup-check"
index = "bin/setup_mca.sh --check"
commande = ["bin/setup_mca.sh", "--check"]
risque = "vert"
ancre = "12"
lancable = true
confirmation_interne = false
saisie_possible = false
duree_s = 60

[[commande]]
id = "teardown-purge-images"
index = "bin/teardown_mca.sh [--purge-images]"
commande = ["bin/teardown_mca.sh", "--purge-images"]
risque = "rouge"
ancre = "5.1"
lancable = true
confirmation_interne = true
saisie_possible = true
duree_s = 300
```

`code/tests/test_console_catalogue.py`, `test_decisions_de_confirmation_du_plan` : ajouter `"setup"` et `"teardown-purge-images"` à l'ensemble attendu.

### 7.2 Accueil (`code/mca/console/plateforme.py`)

Nouvelle liste, dans l'ordre de l'accueil :
```python
GESTES = ("installer", "quitter-le-test", "remettre-tests", "demarrer", "production", "pause", "arreter", "arreter-raz", "verifier",
          "desinstaller", "tests", "commandes", "quitter")
AVEC_CLUSTER = ("verifier",)                      # Tests et Remettre les tests à zéro aussi : ils démarrent d'abord le cluster arrêté (déc. 3, 31)
INSTALLEE = ("pause", "production", "test", "arretee", "coupure")   # états où une installation existe
CONFIRMES_PAR_LE_SCRIPT = ("installer", "desinstaller", "plateforme")   # la console n'ajoute aucune question ni CONFIRM_* : le script pose la sienne
```

`gestes_actifs(etat)` :

| État | Gestes actifs en plus de `tests`, `commandes`, `quitter` |
|---|---|
| `aucun-cluster` | `installer` |
| `arretee`, `coupure` | `demarrer`, `verifier`, `remettre-tests`, `desinstaller` |
| `pause` | `production`, `arreter`, `arreter-raz`, `verifier`, `remettre-tests`, `desinstaller` |
| `production` | `pause`, `arreter`, `arreter-raz`, `verifier`, `remettre-tests`, `desinstaller` |
| `test` | `quitter-le-test`, `arreter`, `arreter-raz`, `verifier`, `remettre-tests` (**pas** `desinstaller`) |
| `inconnu`, `None` | aucun |

Nouvelle fonction pure, testée :
```python
def geste_visible(cle, etat):
    """Vrai si l'entrée `cle` de l'accueil est affichée (active ou grisée). `installer` et `quitter-le-test` n'apparaissent que dans leur cas ;
    `desinstaller` et `remettre-tests` n'apparaissent que si une installation existe (grisés pendant un test pour Désinstaller)."""
```
Règle : `installer`, `quitter-le-test` → visibles seulement s'ils sont actifs ; `desinstaller`, `remettre-tests` → visibles si `(etat or {}).get("etat") in INSTALLEE` ; toutes les autres → toujours visibles.

`code/mca/console/ui/ecrans.py` : supprimer `CONDITIONNELLES` ; dans `maj_menu`, `item.display = plateforme.geste_visible(item.cle, self.etat)`.

`COMMANDE_DU_GESTE` : ajouter `"installer": "setup"`, `"desinstaller": "teardown-purge-images"` (garder `"remettre-tests": "remise-a-zero-recette"`).

`besoin_demarrage` : `return etat_arrete(etat) and cle in AVEC_CLUSTER + ("tests", "remettre-tests")`.

Supprimer `NIVEAUX_REMISE`, `NIVEAUX_AVEC_MOT`, `DESCRIPTION_NIVEAUX` ; garder une constante `DESCRIPTION_REMISE_TESTS` (le texte actuel de `DESCRIPTION_NIVEAUX["recette"]`). Dans `ecrans.py` : supprimer `EntreeNiveau` et `NiveauRemiseScreen`, la branche `elif cle == "remettre-a-zero"` de `on_list_view_selected` et la méthode `niveau_choisi` ; dans `ouvrir_panneau` : `libelle = plateforme.libelle_accueil(cle, self.etat).split("   ")[0]` et `avec_mot = cle in plateforme.CONFIRMES_PAR_LE_SCRIPT` ; dans `lancer_geste` : `commande_id = plateforme.COMMANDE_DU_GESTE.get(cle)` et `avec_panneau = cle not in plateforme.CONFIRMES_PAR_LE_SCRIPT`. (« Reconstruire le cluster » n'est plus à l'accueil : il reste lançable depuis « Toutes les commandes », entrée `remise-a-zero-plateforme`, où le script fait taper le nom du cluster.)

`libelle_accueil`, textes :
- `"installer"` : `("Installer la plateforme", "installe MCA sur ce Mac jusqu'au verdict (1 à 3 h) ; le script demande confirmation")` ;
- `"desinstaller"` : `("Désinstaller la plateforme", "supprime le cluster et ses données ; garde ce qui sert à réinstaller")` ;
- `"remettre-tests"` : si `test_coupe` est un nombre : texte actuel (« un test a été coupé le … : retire ses restes ») ; sinon `"retire les projets de démonstration et les restes des tests (2 à 5 min) ; l'installation est gardée"` ;
- supprimer l'entrée `"remettre-a-zero"`.

`panneau`, textes :
- `"installer"` :
  1. `Installe la plateforme MCA sur ce Mac : Homebrew et les outils, le moteur container, l'IA locale oMLX et son modèle (≈ 6 Go), le cache d'images, puis le cluster (Forgejo, CI, SonarQube, Argo CD, contrôleur) ; contrôle complet à la fin, plateforme laissée en Pause. Durée : 1 à 3 h selon Internet.`
  2. `« Lancer » ouvre le terminal : le script affiche ce qu'il va faire et demande « Installer ? (o/N) » ; il demandera aussi le mot de passe du Mac et, vers la fin, de copier le jeton Woodpecker (les pages s'ouvrent pour vous). Essai à blanc sans rien modifier : Toutes les commandes → setup-check.`
- `"desinstaller"` :
  1. `Supprime le cluster et toutes ses données (dépôts Forgejo, PR, pipelines, analyses SonarQube, productions), les images inutilisées du moteur container, les lignes MCA de /etc/hosts, les contextes kubectl et le jeton Woodpecker. Aucune sauvegarde n'est faite : bin/dump.sh avant, si vous voulez garder Forgejo.`
  2. `Gardé pour réinstaller : les téléchargements, le cache d'images, la console. Les outils, container et oMLX restent sur le Mac : les commandes pour les enlever sont affichées à la fin.`
  3. `« Lancer » ouvre le terminal : le script vous demande de taper le nom du cluster (c'est sa seule confirmation, la console n'en ajoute aucune).`
- `"remettre-tests"` : inchangé, avec `DESCRIPTION_REMISE_TESTS`.

`texte_ligne_etat`, état `aucun-cluster` : `"aucun cluster : « Installer la plateforme »"`.

### 7.3 Tests de la console

À mettre à jour ou à écrire (chacun doit échouer avant le changement) :
- `code/tests/test_console_plateforme.py` : `gestes_actifs` pour chaque ligne du tableau §7.2 ; `geste_visible` (installer seulement en `aucun-cluster` ; désinstaller visible et inactif en `test`, invisible en `aucun-cluster` et `inconnu` ; remettre-tests visible dans les cinq états de `INSTALLEE`) ; `COMMANDE_DU_GESTE` couvre `installer` et `desinstaller` ; `besoin_demarrage("remettre-tests", {"etat": "arretee"})` vrai, `besoin_demarrage("desinstaller", {"etat": "arretee"})` faux ; ligne d'état `aucun-cluster` ; les tests de `NIVEAUX_REMISE` / `NIVEAUX_AVEC_MOT` / `DESCRIPTION_NIVEAUX` sont remplacés par ceux de `CONFIRMES_PAR_LE_SCRIPT` et `DESCRIPTION_REMISE_TESTS`.
- `code/tests/test_console_ui.py` : les listes attendues par état (lignes ~506-516) suivent le tableau §7.2 (les entrées visibles et leur état actif) ; les tests de « Remettre à zéro… » (lignes ~825-964) deviennent : « Remettre les tests à zéro » ouvre son panneau Oui/Non et lance `remise-a-zero-recette` avec `CONFIRM_RECETTE=1` ; « Installer la plateforme » (état `aucun-cluster`) ouvre un panneau Lancer/Annuler puis lance `bin/setup_mca.sh` **par la suspension** du terminal, sans aucune variable `CONFIRM_*` ; « Désinstaller la plateforme » (état `pause`) : panneau Lancer/Annuler, `bin/teardown_mca.sh --purge-images` par la suspension, sans `CONFIRM_*` ; « Désinstaller » est grisé en état `test`. Les tests d'écran ne tournent qu'avec `.local/venv-console/` : il existe sur ce Mac (`bin/check_all.sh` les joue ; vérifier dans `/tmp/check.log` qu'ils ne sont pas « SAUTÉS »).
- `code/tests/test_console_lancement.py`, `test_console_confirmations.py`, `test_console_execution.py` : y ajouter `setup` et `teardown-purge-images` partout où la liste des commandes confirmées par leur script est vérifiée.
- `code/mca/console/api-textual.md` : **ne pas modifier** (aucun nom Textual nouveau). Si `test_console_ui.py` le réclame, régénérer par la commande écrite en tête du fichier et vérifier que `git diff` ne montre que le changement voulu.

### 7.4 Documentation de L5 (même commit)

- `docs/manuals/commands/all-commands.md` §10 (console, ligne d'index et paragraphe de l'accueil) : Installer, Désinstaller, Remettre les tests à zéro ; plus de « Remettre à zéro… ». **Contrôle complet.**
- `git grep -n "Remettre à zéro…\|trois niveaux\|Réinstaller la plateforme" -- ':!legacy' ':!issues'` : corriger chaque mention restante (manuels de la console, `docs/manuals/administrator/quick-start.md` §« Remettre à zéro »).

Commit : `MCA-313 : console, Installer et Désinstaller à l'accueil`.

---

## 8. Lot L6 — documentation d'ensemble et règles

### 8.1 Relecture

Skill `doc-check` sur l'ensemble des lots : `git grep -n -E "setup_mca|purge-all|reset_mca\.sh all|Tout effacer|aucun cluster|Python 3\.12|\.local/(downloads|offline-images)"` et lecture de chaque résultat hors `legacy/` et `issues/past/`. Les documents de `design.md` §9 doivent tous être à jour.

### 8.2 `docs/testing/strategy.md`

Ajouter `code/tests/test_setup.sh` à la liste des tests shell, avec une ligne sur ce qu'il prouve.

### 8.3 Taille d'`AGENTS.md`

`AGENTS.md` doit rester **sous 15 000 octets après la future fusion avec `main`** (`design.md` §12). `main` a 14 868 octets (MCA-315 ajouté) ; la branche en a 14 793. Mesurer, après les changements des lots L3 et L4c :
```bash
echo $(( $(git show main:AGENTS.md | wc -c) + $(wc -c < AGENTS.md) - $(git show "$(git merge-base main HEAD)":AGENTS.md | wc -c) ))
```
Le résultat doit être inférieur à 15 000. Sinon, raccourcir le texte **ajouté** par MCA-313 (jamais une règle existante) et le redire dans le fil.

Commit (documentation seule, **sans** contrôle complet, sauf si l'un des quatre `.md` lus par le code change) : `MCA-313 : documentation d'ensemble de l'installation`.

---

## 8 bis. Lot L6 bis — corrections de la relecture (MCA-317)

Ajouté le 31/10/2026 après la relecture des lots L1 à L6 (MCA-317, `design.md` : relevé, questions 48 à 54 et décisions). **Statut : en attente de l'accord explicite de l'utilisateur** ; rien de ce lot ne s'exécute avant que le fil d'MCA-313 cite cet accord. Décision 50 : ces corrections se font dans MCA-313, **avant** la preuve sur le Mac Studio (L7), pour ne faire cette preuve qu'une fois. Même branche `mca-313-setup` (règle « 1 issue = 1 branche », MCA-317, décision 54). Les règles du §0 s'appliquent toutes (test qui échoue d'abord, contrôle complet vert avant chaque commit, un commit par sous-lot, entrée dans le fil). Avant un commit de documentation seule : `python3 code/mca/tools/check_project_rules.py` (0,4 s, décision 49), jamais de test de code.

### 8 bis.1 La désinstallation aboutit, même moteur arrêté (décision 51.1)

Défaut : avec le moteur `container` arrêté, `kiac get clusters` échoue ; le bloc `--destroy` du Day-0 (`bin/mca-init-day0-kiac_mca.sh`, `if [ "$MODE" = "destroy" ]`) le prend pour « cluster non trouvé (déjà supprimé) », efface contextes, jeton et `/etc/hosts`, et `bin/teardown_mca.sh` annonce « ✔ Désinstallation terminée » alors que le cluster reste. Même chemin pour `bin/reset_mca.sh platform`.

Changement, dans le bloc `--destroy` du Day-0, **après** la confirmation et **avant** toute suppression :
1. Moteur : `container system status >/dev/null 2>&1 || { echo "  Moteur container arrêté : démarrage…"; container system start; }` puis `container system status >/dev/null 2>&1 || die "le moteur container ne démarre pas (diagnostic : kiac doctor). Rien n'a été supprimé."`.
2. Liste : `LISTE="$(kiac get clusters 2>&1)" || die "kiac ne répond pas (kiac get clusters : $LISTE). Rien n'a été supprimé : relancez quand kiac répond."`.
3. Présence, au nom exact (fini `grep -qw`, qui trouve `mca-cluster` dans `mca-cluster-2`) : `awk -v n="$CLUSTER_NAME" '$1 == n {f = 1} END {exit !f}' <<<"$LISTE"`.
4. Après `kiac delete cluster` : relister ; si le cluster est encore listé → `die "le cluster '$CLUSTER_NAME' existe encore après kiac delete cluster : rien d'autre n'a été supprimé ; relancez la désinstallation."` (retirer le `|| true` de `kiac delete cluster`, l'échec allant au même message).
5. Seulement ensuite : contextes, jeton, fichier d'état, `/etc/hosts`, comme aujourd'hui.

`bin/teardown_mca.sh` :
- `kiac_liste_le_cluster` : distinguer « kiac ne répond pas » ; dans `--check`, si `container system status` échoue : ligne `  - le cluster '$CLUSTER_NAME' s'il existe : le moteur container est arrêté, la désinstallation le démarrera pour le chercher` (aucun démarrage dans `--check`).
- Le Day-0 en échec : le script s'arrête avec son code, **sans** la ligne « ✔ Désinstallation terminée » (vérifier que `set -e` l'assure, sinon `|| exit $?`).
- Variable `MCA_TEARDOWN_SANS_RESTE=1` : pas de « Ce qui reste sur le Mac » à la fin ; `bin/reset_mca.sh platform` la pose en appelant le teardown (une reconstruction n'a pas à proposer de désinstaller Homebrew).

`bin/platform_mca.sh` : `cluster_existe` utilise `kiac_connait_le_cluster` (nom exact) au lieu de `grep -qw`.

Tests (`code/tests/test_confirmations_destruction.sh`, faux `container` et faux `kiac` en tête du `PATH`, jamais les vrais) : (1) moteur arrêté (faux `container system status` en échec jusqu'à `container system start`) → `container system start` appelé, puis `kiac delete cluster`, code 0 ; (2) moteur qui ne démarre pas → code ≠ 0, « Rien n'a été supprimé », aucun `kubectl config delete-context`, jeton et `/etc/hosts` jetable intacts, pas de « Désinstallation terminée » ; (3) `kiac get clusters` en échec avec moteur en marche → même chose ; (4) `kiac` ne liste que `mca-cluster-2` → aucun `kiac delete cluster` ; (5) cluster encore listé après la suppression → code ≠ 0, contextes intacts ; (6) `teardown --check` moteur arrêté → la ligne « le moteur container est arrêté », aucun `container system start` ; (7) `reset_mca.sh platform` (faux teardown) reçoit `MCA_TEARDOWN_SANS_RESTE=1` ; (8) `test_plateforme.sh` : `start` avec `kiac` qui ne liste que `mca-cluster-2` → « aucun cluster ». Chacun doit échouer sur le code actuel (le noter).

Documentation : `all-commands.md` §5.1 (moteur démarré si besoin, jamais de fausse réussite), `teardown.md`. Commit : `MCA-313 : désinstallation qui aboutit, même moteur arrêté`.

### 8 bis.2 Jeton Woodpecker d'une autre installation (décision 52)

Défaut : un fichier `.local/secrets/woodpecker-token.txt` resté d'une autre installation est compté « prêt » par `bin/setup_mca.sh` (`jeton_present`) ; `finalize` du Day-0 le refuse (`load_wp_token`) mais ne redemande rien tant que le fichier existe.

Changement :
1. Day-0, `finalize` (ligne `if ! load_wp_token && ! { [ ! -s "$WOODPECKER_TOKEN_FILE" ] && acquire_wp_token; }`) : si le fichier existe et que Woodpecker répond **401 ou 403** (`WP_CODE`), effacer le fichier (`rm -f`), `warn "jeton Woodpecker d'une autre installation, refusé par Woodpecker : effacé ; nouveau jeton demandé."`, puis `acquire_wp_token`. Woodpecker injoignable (`000`, `5xx`) : ne rien effacer (le jeton est peut-être bon), comportement actuel.
2. Sécurité (règle R1, choix de l'agent n° 4 ci-dessous) : dans `acquire_wp_token`, avant d'écrire le fichier et de l'envoyer à Woodpecker, refuser une valeur qui n'a pas la forme d'un jeton de Woodpecker (jeton JWT : `^eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$`) : `warn "le presse-papier (ou la saisie) ne contient pas un jeton Woodpecker : rien n'a été envoyé."`, code 1. Raison : le guide fait chercher le mot de passe de Forgejo ; s'il est encore dans le presse-papier, il partirait en clair vers Woodpecker. Forme vérifiée le 31/10/2026 dans le code publié de Woodpecker v3.17.0 (`shared/token/token.go`, `SignExpires` : `jwt.New(jwt.SigningMethodHS256)` puis `SignedString`) : un jeton est un JWT HS256, qui commence toujours par `eyJ`.
3. `bin/setup_mca.sh` : `jeton_present` vrai seulement si `plateforme_installee` **et** fichier non vide ; dans `--check`, l'étape 10 sans plateforme est « à faire ».

Tests : `test_plateforme.sh` (assistant `jeton`, faux `curl` qui rend 401 puis 200) : fichier refusé → effacé puis redemandé ; Woodpecker injoignable → fichier gardé ; presse-papier contenant un mot de passe → rien d'écrit, rien envoyé (le faux `curl` ne reçoit aucun appel). `test_setup.sh` : jeton présent sans plateforme → `--check` « à faire : 10/13 ». Documentation : `all-commands.md` §2.10 et §12, `installation.md` (le jeton). Commit : `MCA-313 : jeton d'une autre installation effacé et redemandé`.

### 8 bis.3 L'installation ne s'arrête jamais en silence, et reprend partout

Dans `bin/setup_mca.sh` :
1. `etape` : `"$4" || reprise "$2" "$5"` (aujourd'hui `"$4";` : avec `set -e` et sans piège ERR, un échec de `brew bundle`, de `container system start`, de la console ou de l'installeur de Homebrew arrête tout sans message ni compte rendu, avec le code de l'outil, parfois 2). Même chose pour `etape_toujours` (déjà `||`) : vérifier. Un échec donne toujours « Erreur : … corrigez puis relancez », le compte rendu ROUGE et le code 1.
2. oMLX, copie interrompue : copier dans un dossier temporaire du même volume puis renommer : `T="$(mktemp -d "$APPS/.oMLX-installation.XXXXXX")"`, `cp -R "$M/oMLX.app" "$T/"`, `mv "$T/oMLX.app" "$OMLX_APP"`, `rmdir "$T"`. Une copie coupée laisse un dossier caché, jamais un `oMLX.app` incomplet ; `bin/teardown_mca.sh` (« Ce qui reste ») liste les `"$APPS"/.oMLX-installation.*` restants avec `rm -rf` (affiché, jamais exécuté).
3. oMLX déjà installé sans `~/.omlx/settings.json` (cas d'une coupure entre la copie et les réglages) : `action_omlx`, cas « déjà installé », appelle `omlx_reglages` seulement si `settings.json` n'existe pas (un oMLX réglé par l'utilisateur garde ses réglages).
4. `hdiutil attach … < /dev/null` : si le `.dmg` affichait un accord de licence, la commande échoue (et passe au geste guidé) au lieu de se figer.
5. Le dossier de montage : `mktemp -d "${TMPDIR:-/tmp}/mca-omlx.XXXXXX"` ; `test_setup.sh` pose `TMPDIR` dans son dossier jetable (252 dossiers `/tmp/mca-omlx.*` trouvés le 31/10) ; le faux `hdiutil detach` vide le point de montage.
6. Étape 7, passerelle vide : comme `--check`, « à vérifier » : `warn "adresse vue des machines virtuelles illisible : le préflight du Day-0 la prouvera"`, et l'étape continue (plus de `die` avec une adresse vide).
7. Place libre : le seuil de 100 Go ne bloque que si la plateforme n'est pas encore installée (`plateforme_installee` faux) ; une reprise pour finir le jeton ou le verdict n'est plus refusée.
8. Fichiers faux : `mettre_de_cote` les range dans `$DL/.rejetes/<CHEMIN>.<AAAAMMJJ-HHMMSS>` (jamais écrasés, jamais copiés avec le modèle) ; le message donne ce chemin.
9. Étape 10 : si `--finalize` échoue sans jeton et sans terminal : « jeton Woodpecker absent : relancez bin/setup_mca.sh dans un terminal (les pages s'ouvriront) » (le message actuel est inatteignable avec le vrai Day-0).
10. Étape 13 (choix de l'agent n° 3, règle R1) : une plateforme trouvée **en Production** au début reste en Production (« laissée en Production : les mises à jour de sécurité continuent »), une plateforme trouvée **en test** reste en test ; la Pause ne se pose que dans les autres cas. Compte rendu VERT avec l'état final réel. La question de confirmation le dit.
11. Compte rendu : `Durées : 1 Homebrew 3 s · …` (forme du §6.6) ; Python une seule fois.
12. Dernière ligne : ajouter « ouvrez un nouveau terminal avant la console (Homebrew y sera chargé) ».

Tests (`test_setup.sh`) : `brew bundle` en échec → « corrigez puis relancez », compte rendu ROUGE, code 1 ; `container system start` en échec → idem ; copie d'oMLX coupée (faux `cp` en échec) → pas d'`oMLX.app`, relance → installation complète ; `oMLX.app` présent sans `settings.json` → réglages écrits ; `settings.json` présent → intact (cas existant) ; passerelle vide → l'installation continue ; 50 Go libres et plateforme installée → pas de refus ; fichier faux → `.rejetes/…` et le modèle copié n'en contient aucun ; Production au départ → aucun appel `pause` ; aucun dossier `mca-omlx.*` hors du dossier jetable après le test ; les deux codes de sortie non vérifiés (`.dmg` qui ne se monte pas, oMLX muet) → code 1 vérifié ; « `.part` repris » : le faux `curl` vérifie qu'il reçoit `-C -` **et** un `.part` existant, et complète au lieu de réécrire. `test_confirmations_destruction.sh` : les deux branches `container` de « Ce qui reste » (Homebrew, paquet d'Apple par `MCA_CONTAINER_UNINSTALL`) et la ligne `.oMLX-installation.*`. Documentation : `all-commands.md` §12, `installation.md`. Commit : `MCA-313 : installation sans arrêt muet, reprise d'oMLX et Production gardée`.

### 8 bis.4 Console : curseur de l'accueil et panneau (décision 53)

1. `code/mca/console/ui/ecrans.py`, `placer_curseur` : sans entrée mémorisée, le curseur va sur le premier geste actif **en sautant « Remettre les tests à zéro » sauf si un test a été coupé** (`etat.get("test_coupe")`) : sans installation → « Installer la plateforme » ; sinon le geste habituel d'avant MCA-313 (Démarrer, Production, Pause, Quitter le test). L'ordre affiché ne change pas.
2. `DESCRIPTION_REMISE_TESTS` (`plateforme.py`) : ajouter que la plateforme passe ensuite en Pause.
3. Docstrings périmées (« réinstaller ou tout effacer » dans `ouvrir_panneau` et plus bas) ; `CONFIRMES_PAR_LE_SCRIPT` sans `"plateforme"` si plus rien ne l'utilise (le vérifier par `git grep`) ; commentaire faux de `test_console_ui.py` (« Remettre les tests… : jamais atteints »).

Tests (`test_console_ui.py`) : curseur à l'ouverture pour `aucun-cluster` (Installer), `arretee` (Démarrer), `pause` (Production), `production` (Pause), `test` (Quitter le test), `pause` avec `test_coupe` (Remettre les tests à zéro) ; ils échouent aujourd'hui pour `arretee`, `pause` et `production`. Documentation : `all-commands.md` §10. Commit : `MCA-313 : accueil de la console ouvert sur le geste habituel`.

### 8 bis.5 Documentation et suivi (documentation seule : contrôle des règles, aucun test de code)

`operating-principles.md` ligne du cache (« Supprimé par » : plus aucune commande) ; `all-commands.md` §5.1 (`[--purge-images] [--check]`, les deux se combinent ; « n'exécute aucun `rm` »), §5.2 (le niveau `acceptance`, plus `recette`), ligne d'index de `bin/console_mca.sh` (Installer, Désinstaller), « Installer ? [o/N] » partout comme le script  ; une entrée du fil d'MCA-313 qui donne les heures réelles des entrées de planification (commits `5e1e68f` à `f9af302` : 14:40 à 14:57, entrées datées 16:30 à 17:40), sans réécrire les anciennes. `all-commands.md` est lu par le code : contrôle complet avant ce commit-là. Commit : `MCA-313 : documents alignés sur les corrections de la relecture`.

### 8 bis.6 Choix faits par l'agent en écrivant ce lot (à revoir par l'utilisateur, couverts par son accord)

1. **Désinstallation** : si `kiac` ne répond toujours pas une fois le moteur démarré, elle s'arrête sans rien effacer (« faire ce qui est nécessaire » ne va pas jusqu'à effacer à l'aveugle les fichiers des machines virtuelles).
2. **Jeton refusé** : effacé seulement sur un refus net de Woodpecker (401 ou 403), jamais quand Woodpecker est injoignable.
3. **Production gardée** (règle R1 : la sécurité d'abord) : relancer l'installation sur une plateforme en Production ne la met plus en Pause, ce qui arrêterait les mises à jour de sécurité ; en test, le test n'est pas interrompu.
4. **Forme du jeton vérifiée** (règle R1) : un mot de passe resté dans le presse-papier n'est jamais envoyé à Woodpecker.
5. **Curseur** : réglé dans `placer_curseur`, l'ordre des entrées de l'accueil ne change pas.
6. **Fichiers faux** rangés dans `.local/downloads/.rejetes/`, datés, jamais écrasés ni effacés.
7. **Restent à observer pendant L7** (non corrigés, non prouvés) : un oMLX déjà lancé qui ne verrait le modèle copié qu'après son redémarrage ; `kiac get clusters` qui se bloquerait pendant un démarrage du moteur.

### 8 bis.7 Pièges relevés dans le code et les tests (à lire avant d'écrire la première ligne)

Relevés le 31/10/2026 en lisant le code et les tests de la branche. Chacun ferait échouer un test existant pour une raison que le §8 bis ne dit pas. Ces adaptations font partie du lot : elles ne sont pas un assouplissement des tests (§0.2), car le contrat a changé.

1. **Faux `kiac` de `code/tests/test_confirmations_destruction.sh`** (boucle `for T in kiac kubectl sudo container omlx curl`) : `kiac get clusters` répond **toujours** `mca-cluster`, même après `kiac delete cluster`. Avec le nouveau contrôle « encore listé après la suppression » (§8 bis.1, point 4), le cas existant « Day-0 --destroy confirmé : … puis supprime » échouerait. Rendre ce faux `kiac` **à état** : il ne liste le cluster que si le fichier `$TMP/kiac-cluster` existe ; `kiac delete cluster` efface ce fichier ; la fonction `reset()` du test le recrée. Le faux `container` doit de même savoir répondre « arrêté » : `container system status` sort en 1 si `$TMP/moteur-arrete` existe, et `container system start` efface ce fichier ; `kiac get clusters` sort en 1 tant que ce fichier existe ; `$TMP/moteur-ne-demarre-pas` empêche `start` de l'effacer.
2. **Piège ERR du Day-0** : `bin/mca-init-day0-kiac_mca.sh` a `set -Eeuo pipefail` et `trap on_error ERR` (ligne 351) ; une substitution hérite du piège (`set -E`). Écrire `LISTE="$(trap - ERR; kiac get clusters 2>&1)" || die "…"`, comme `kiac_connait_le_cluster` de `bin/platform_mca.sh` (ligne 52), sinon le message « commande interrompue » du piège s'affiche avant le vôtre.
3. **Faux jetons des tests** : `code/tests/test_plateforme.sh` (faux `pbpaste` qui rend `jeton-du-presse-papier`, cas « jeton guidé ») et `code/tests/test_setup.sh` (fonction `jeton()`, `JETON-TEMOIN-SECRET`) utilisent des jetons qui n'ont pas la forme d'un JWT. Avec le contrôle de forme (§8 bis.2, point 2), le cas « jeton guidé » échouerait : remplacer la valeur du faux `pbpaste` par un JWT factice, par exemple `eyJhbGciOiJIUzI1NiJ9.eyJ0eXBlIjoidGVzdCJ9.dGVtb2lu`, et l'attendu du test en conséquence. Le témoin `JETON-TEMOIN-SECRET` de `test_setup.sh` ne passe jamais par `acquire_wp_token` (le Day-0 y est un faux) : le garder tel quel. Ajouter le cas « presse-papier = mot de passe » avec le faux `pbpaste` qui rend `MOT-DE-PASSE-TEMOIN`.
4. **`jeton_present` lié à la plateforme** (§8 bis.2, point 3) : dans `test_setup.sh`, les cas qui posent un jeton (`jeton`) alors que le faux `platform_mca.sh` répond `aucun-cluster` attendent aujourd'hui « prêt : 10/13 » ; les relire un à un et corriger l'attendu seulement là où la plateforme est absente.
5. **`cluster_existe`** (`bin/platform_mca.sh`, ligne 371) : `cluster_existe() { has_context && kiac_connait_le_cluster; }` ; dans `start`, distinguer le code 2 : `kiac_connait_le_cluster` → 2 = `die "kiac ne répond pas, même après le démarrage du moteur (diagnostic : kiac doctor)."`, 1 = le message actuel « aucun cluster ».
6. **`bin/reset_mca.sh`, ligne 21** : la lecture de `CLUSTER_NAME` dans `config/mca.env` n'a pas de `|| true` (le teardown l'a reçu au lot L3) : avec `set -Eeuo pipefail`, le script sort sans message si le fichier manque. Ajouter `|| true`, comme dans `bin/teardown_mca.sh`.
7. **Production gardée** (§8 bis.3, point 10) : comparer à `ETAT_EXISTANT`, relevé par `afficher_etat` **avant** l'étape 1 (le Day-0 de l'étape 9 et `--verify` ne doivent pas changer cette décision) : `production` ou `test` → aucune Pause ; tout autre état, ou plateforme absente au départ → Pause. Le texte de `confirmer_installation` le dit quand `ETAT_EXISTANT` vaut `production` ou `test`.
8. **Place libre** (§8 bis.3, point 7) : dans `mac_bloquants`, le contrôle des 100 Go devient `if ! plateforme_installee && [ "${G:-0}" -lt "$DISQUE_MIN_GO" ]; then …`. `plateforme_installee` appelle le faux `platform_mca.sh` dans `test_setup.sh` : le cas existant « place » doit garder une plateforme absente.
9. **`teardown --check`, moteur arrêté** (§8 bis.1) : dans `inventaire_a_enlever`, avant `kiac_liste_le_cluster` : `if command -v container >/dev/null 2>&1 && ! container system status >/dev/null 2>&1; then echo "  - le cluster '$CLUSTER_NAME' s'il existe : le moteur container est arrêté, la désinstallation le démarrera pour le chercher"; N=$((N + 1)); elif kiac_liste_le_cluster; then …` (la ligne actuelle) `fi`.
10. **Commandes, chaque appel Bash est un nouveau shell** (`AGENTS.md` §5) ; contrôle complet ≈ 8 min (1161 tests Python et 271 tests d'écran le 31/10) : le lancer une fois par sous-lot, juste avant le commit, et `bin/check_all.sh --cible` pendant le travail.

---

## 8 ter. Lot L6 ter — s'adapter à l'existant et corriger la seconde relecture (décisions 55 à 59)

**Statut** : écrit le 31/10/2026 (Opus 5.5) après la seconde relecture (MCA-317, `design.md` §8) et les réponses de l'utilisateur aux questions 55 à 59 (fil d'MCA-313, entrée de 18:49). Il remplace l'ancien §8 ter (cas d'un oMLX déjà installé, points à corriger ensuite) et l'ancien §8 quater (corrections de la seconde relecture) : tout ce qu'ils contenaient est repris ici. **Il ne s'exécute que sur l'accord explicite de l'utilisateur, cité mot pour mot dans le fil.** Méthode identique au lot L6 bis : §0 en entier, test écrit d'abord et échec constaté sur l'ancien code, contrôle complet vert avant chaque commit, une entrée de fil par sous-lot. Sous-lots dans l'ordre ci-dessous, un ou plusieurs commits chacun.

### 8 ter.0 La règle à appliquer partout (décision 57, mots de l'utilisateur)
*« S'il y a quelque chose de déjà là … on regarde si c'est compatible avec la plate-forme, si ça l'est tant mieux on garde sinon on complète ou on installe la bonne version. Si on désinstalle et qu'un composant est absent … pas besoin de l'enlever. »* Donc : **installer** = pour chaque composant, présent et compatible → gardé tel quel (« ✔ déjà là, compatible ») ; présent mais incomplet → complété ; présent mais trop ancien → la bonne version installée ; absent → installé. **Désinstaller** = enlever ce qui est là ; ce qui est déjà absent n'est pas une erreur. Jamais de fausse réussite (décision 51), jamais un fichier de l'utilisateur effacé (ce qu'MCA remplace est mis de côté, renommé, jamais supprimé).

### 8 ter.1 Désinstallation (`bin/teardown_mca.sh`, `--destroy` du Day-0, `bin/platform_mca.sh`)
1. **`kiac` absent** (décision 57, `research.md` §5.3) : dans `--destroy`, à la place de « sans `kiac`, `CLUSTER_PRESENT=0` » : si `kiac` manque et que `container` est là, lister `container list -a --format json` et ne garder que les noms **exacts** `kiac-<cluster>-control-plane` et `kiac-<cluster>-worker-<chiffres>` (`jq` puis `grep -E "^kiac-${CLUSTER_NAME}-(control-plane|worker-[0-9]+)$"`) ; s'il y en a, `container rm -f <noms>` (ce que fait `kiac delete cluster`), puis nouvelle liste : un nom encore là → `die` sans rien effacer d'autre (« Rien d'autre n'a été supprimé »). Si `container` manque aussi : aucune machine virtuelle ne peut tourner, la commande continue (contextes, jetons, `/etc/hosts`) et le dit en une ligne (« container absent : aucune machine virtuelle à enlever ») ; c'est une réussite. `--check` de `teardown` dit la même chose sans rien enlever. Tests (`code/tests/test_confirmations_destruction.sh`, faux `container` qui liste des nœuds en JSON) : `kiac` absent et deux nœuds → `container rm -f` appelé avec ces deux noms exactement, puis réussite ; nœud de `mca-cluster-2` jamais touché ; nœud encore listé après `rm` → code 1, jeton et contextes intacts ; ni `kiac` ni `container` → réussite avec la ligne attendue.
2. **`/etc/hosts` jamais vidé** : dans `mac_hosts_*` du Day-0, la commande `sudo` refuse d'écrire si sa source manque ou est vide : `test -s '<source>' && cp '<hosts>' '<hosts>.avant-mca' && cat '<source>' > '<hosts>'`. Quand la mise à jour n'a pas été faite (code 3, mot de passe refusé), le message final de `bin/teardown_mca.sh` et de `--destroy` ne renvoie plus à « la commande sudo affichée plus haut » mais à `bin/mca-init-day0-kiac_mca.sh --update-hosts`, à lancer dans un terminal. Tests : source absente → `/etc/hosts` simulé intact ; texte final.
3. **Lignes de `/etc/hosts`** comptées par `teardown` avec la même règle que le Day-0 (`mac_hosts_lignes` : noms exacts, lignes commentées ignorées ; appeler la fonction du Day-0 ou reprendre sa logique) ; « SAUF /etc/hosts » sort en **code 1** ; `du` en échec ne coupe plus `--check` (`|| true`, « taille inconnue »). Tests : `# 192.168.64.9 forgejo.local` et `my-forgejo.local` → rien à enlever ; `du` en échec → `--check` code 0.
4. **Jeton SonarQube** du cluster désinstallé : `.local/secrets/sonar-token.txt` enlevé par `--destroy` avec celui de Woodpecker (`rm -f`, sans jamais le lire), cité par `teardown --check`. Test : fichier factice dans le dossier jetable.
5. **`vms_en_marche`** (`bin/platform_mca.sh`) au nom exact (`awk` sur les deux formes de noms ci-dessus). Test : seuls des nœuds `mca-cluster-2` → `stop` n'en arrête aucun.
6. **« Ce qui reste sur le Mac »** (oMLX, décision 56) : la ligne d'oMLX dit « oMLX (le vôtre ou celui de MCA) : gardez-le si vous vous en servez », suivie des commandes affichées (jamais exécutées) ; elle cite en plus, s'ils existent, le modèle rangé par MCA dans le dossier de modèles d'oMLX (chemin réel, `rm -rf` affiché) et la copie `settings.json.avant-mca` (commande pour la remettre).
7. **Test « hosts intact » rendu probant** : faux `sudo` qui exécute vraiment sa commande et terminal simulé (comme `test_plateforme.sh`), pour que l'effacement trop tôt de `/etc/hosts` fasse échouer le test ; cas « `kiac` muet » et « `kiac` absent » vérifiés aussi sur `/etc/hosts`.

### 8 ter.2 oMLX déjà installé : vérifier, garder, compléter (décisions 56 et 57 ; `research.md` §5.1 et §5.2)
Nouvelles fonctions de `bin/setup_mca.sh` (noms indicatifs), toutes sans effet sauf `omlx_completer_*` :
- `omlx_base` : `OMLX_BASE_PATH` s'il est posé, sinon le contenu de `$HOME/Library/Application Support/oMLX/base-path` s'il existe et n'est pas vide, sinon `$HOME/.omlx`.
- `omlx_reglages_chemin` : `<base>/settings.json`. **Ne jamais afficher ni journaliser ce fichier** : il contient la clé ; ne lire que des champs précis avec `jq` (`.server.host`, `.server.port`, `.model.model_dirs`, `.model.model_dir`, `.auth.skip_api_key_verification`), et `.auth.api_key` seulement pour l'écrire dans le fichier de clé de MCA.
- `omlx_dossier_modeles` : premier élément de `.model.model_dirs`, sinon `.model.model_dir`, sinon `<base>/models` (`~` développé).
- `omlx_appel METHODE CHEMIN` : appel HTTP à `http://127.0.0.1:<port>` **avec la clé de MCA sans jamais la mettre dans la ligne de commande** : `printf 'header = "Authorization: Bearer %s"\n' "$(cat "$OMLX_API_KEY_FILE")" | command curl -s -K - …` (`printf` est intégré au shell : la clé n'apparaît pas dans `ps`).
- `omlx_sert_le_modele` : `omlx_appel GET /v1/models` rend 200 et `.data[].id` contient `$OMLX_CODE_MODEL` (`Qwen3.5-9B-MLX-4bit`).

Étape 6, nouvelle marche, dans cet ordre (chaque point est un contrôle, puis une action seulement s'il échoue) :
1. **Application** : `/Applications/oMLX.app` (variable `OMLX_APP` existante). Absente et rien ne répond sur le port → installation actuelle depuis le `.dmg` (inchangée). Absente mais un oMLX répond sur le port (installé autrement) → gardé, pas de `.dmg`. Présente : version lue ; **plus ancienne que 0.7.2** → remplacée par 0.7.2 (`.dmg` téléchargé, oMLX arrêté par `omlx-cli stop`, copie dans `/Applications/.oMLX-installation.XXXXXX` puis échange : l'ancienne application renommée `/Applications/oMLX-<version>.app`, jamais effacée) ; 0.7.2 ou plus récente → gardée (avertissement si plus récente, comme aujourd'hui). **Le `.dmg` n'est téléchargé que si l'application doit être installée ou remplacée** (`telechargements_faits` et `action_telechargements` filtrent la première ligne de `config/downloads.txt` en conséquence).
2. **Réglages absents** (`settings.json` manquant) : comportement actuel du lot L6 bis (réglages de MCA écrits) ; le reste de cette liste suppose un `settings.json`.
3. **Port** : `.server.port` (8000 par défaut) doit être celui de `OMLX_BASE_URL` ; sinon arrêt avec la marche à suivre (changer le port dans oMLX, ou `OMLX_BASE_URL` dans `config/mca.env`) : MCA ne change pas le port d'un oMLX qui sert à d'autres usages.
4. **Clé** : `omlx_appel GET /v1/models` avec le fichier de clé de MCA rend 200 → gardée. Sinon (fichier absent, vide, ou 401) : la clé principale `.auth.api_key` de `settings.json` est écrite dans `$OMLX_API_KEY_FILE` (`umask 077`, l'ancien fichier renommé `api_key.avant-mca.<date>`), puis nouvel essai ; toujours 401, ou aucune clé dans les réglages → arrêt avec la marche à suivre. La clé n'est jamais affichée.
5. **Écoute** : `.server.host` est compatible s'il contient `::`, `0.0.0.0`, `*` ou l'adresse de `OMLX_BASE_URL` ; sinon (par exemple `127.0.0.1` seul) → **complété** : `settings.json` copié une fois en `settings.json.avant-mca`, l'adresse de `OMLX_BASE_URL` ajoutée à `server.host` (séparateur virgule, `research.md` §3), écriture par fichier temporaire puis renommage, puis `omlx-cli restart` et attente de la réponse. `::` ou `0.0.0.0` → gardé, avec l'avertissement « oMLX écoute sur toutes les adresses du Mac, réseau local compris (votre réglage, gardé) ».
6. **Modèle** : `omlx_sert_le_modele` vrai → rien n'est téléchargé ni copié. Sinon : le dossier de modèles doit exister et être inscriptible (disque externe non branché → arrêt : « branchez le disque de <chemin>, puis relancez ») avec 7 Go libres ; les 13 fichiers du modèle sont téléchargés dans `.local/downloads/` et vérifiés (mécanique existante), copiés dans `<dossier de modèles>/mlx-community/.Qwen3.5-9B-MLX-4bit.copie.XXXXXX` (oMLX ignore les dossiers à point), puis renommés en `mlx-community/Qwen3.5-9B-MLX-4bit` ; un dossier de ce nom déjà présent mais non servi est renommé `.Qwen3.5-9B-MLX-4bit.incomplet.<date>` (jamais effacé) ; puis `omlx_appel POST /admin/api/reload` (relecture sans redémarrage) et nouvel `omlx_sert_le_modele` ; s'il est toujours faux → arrêt avec la marche à suivre. La copie par fichier caché puis renommage vaut aussi pour un oMLX installé par MCA (`~/.omlx/models`) : c'est la correction de la « copie interrompue prise pour complète ».
7. **Préflight local** (`llm_preflight.py`, sur `127.0.0.1`) : l'étape 6 n'est « faite » que si le préflight a réussi pour l'état présent (marque `.local/state/omlx-preflight-ok`, effacée avant chaque essai et à chaque échec) ; en cas d'échec, sa sortie est affichée (sans clé) et le geste guidé distingue « oMLX installé mais ne sert pas le modèle » de « oMLX à installer ».

`omlx_fait` devient : application ou oMLX qui répond, version ≥ 0.7.2, port juste, clé de MCA acceptée, écoute compatible, modèle servi, marque du préflight présente. `--check` joue les mêmes contrôles sans aucune action ni écriture et dit, pour chaque point, « ✔ déjà là, compatible » ou ce qui sera fait (« modèle absent du dossier <chemin> : il sera téléchargé (5,7 Go) et ajouté », « adresse des machines virtuelles ajoutée à l'écoute d'oMLX, qui sera redémarré une fois »). La question « Installer ? [o/N] » annonce de même ce qui sera changé chez l'utilisateur (réglages d'oMLX, redémarrage d'oMLX, modèle ajouté).

**Relance automatique d'oMLX** (`omlx_relancer_si_besoin` du Day-0, appelée par `start` et `--verify`) : ne redémarre oMLX que si son écoute réglée contient l'adresse de `OMLX_BASE_URL`, `::` ou `0.0.0.0` (il devrait répondre et ne le fait pas encore) ; sinon, aucun redémarrage et l'avertissement « oMLX n'écoute pas sur l'adresse des machines virtuelles : relancez bin/setup_mca.sh ». Elle lit les réglages par la même règle que `omlx_base` (copier la fonction dans le Day-0, avec le même nom).

Tests d'abord (`code/tests/test_setup.sh`, `HOME` jetable, faux `curl` qui comprend `/v1/models` avec et sans clé et `/admin/api/reload`, faux `omlx-cli`) : oMLX 0.7.2 qui sert le modèle → ni `.dmg` ni modèle téléchargés, réglages intacts (empreinte de `settings.json` identique) ; oMLX qui ne sert pas le modèle, dossier de modèles ailleurs (comme ce Mac) → modèle téléchargé, rangé dans ce dossier, `reload` appelé, `.dmg` non téléchargé, aucun redémarrage ; dossier de modèles absent → arrêt et message ; clé de MCA absente mais clé dans les réglages → fichier de clé écrit, jamais affiché (la sortie ne contient pas la clé témoin) ; clé refusée → arrêt ; écoute `127.0.0.1` → `settings.json.avant-mca` créé, adresse ajoutée, un seul `restart` ; écoute `::` → aucun changement, avertissement ; port 8001 → arrêt ; oMLX 0.7.1 → remplacé, ancienne application renommée ; `base-path` qui pointe ailleurs → réglages lus là ; préflight en échec puis relance → rejoué ; copie coupée → relance qui recopie. `code/tests/test_plateforme.sh` : relance seulement si l'écoute réglée contient l'adresse ; aucune relance avec `127.0.0.1` seul.

### 8 ter.3 Outils déjà installés : compatibles ou mis à niveau (décision 57)
`config/Brewfile` reçoit, en commentaire de fin de ligne, un minimum quand il est connu : `# min 3.10` pour Python (syntaxe du code), `# min 1.4.1` pour `container` (version recommandée par `kiac` 0.9.0, `research.md` §4.4), `# min 0.9.0` pour `kiac` ; les autres outils n'ont pas de minimum (un écart reste un avertissement, comme aujourd'hui). Un outil présent sous son minimum : installé par Homebrew → `brew upgrade <formule>` ; installé autrement (paquet d'Apple pour `container`) → arrêt avec la commande exacte. `--check` le dit. Tests : `container` 1.3.0 de Homebrew → `brew upgrade container` ; `container` 1.3.0 hors Homebrew → arrêt ; Python 3.9 → Python de Homebrew installé (comportement existant, vérifié).

### 8 ter.4 Installation : autres corrections
1. **Production et test gardés aussi après un redémarrage** : l'état de départ vaut « gardé » si `status --json` rend `production` ou `test`, ou `coupure`/`arretee` avec `dernier_etat` à `production` ou `test` ; `--check` et le tableau d'avant la question ne proposent jamais la Pause d'une plateforme gardée (« 13/13 Pause : non, laissée en Production ») ; le Quick Start n'est pas proposé sur une plateforme gardée (règle R1) ; l'état final du compte rendu est relu par `status --json` à la fin. Tests : `coupure` + `production` → aucune Pause ; `--check` en Production ; compte rendu.
2. **`settings.json` écrit par fichier temporaire puis renommage**, contrôlé par `-s`. Test : `jq` en échec → aucun fichier vide laissé.
3. **Phase 2 contrôlée** : l'étape 11 n'est « faite » que si la phase 2 a réussi (relire d'abord comment `--verify` contrôle Woodpecker et SonarQube, et réutiliser ce contrôle) ; sinon `--finalize` est relancé. Test : jeton présent, phase 2 en échec.
4. **Empreintes calculées une fois par passage** (mémo par chemin, taille et date de modification).
5. **Sites contrôlés par `--check`** : `github.com`, `raw.githubusercontent.com`, `huggingface.co`, `pypi.org`, `files.pythonhosted.org`, `docker.io`, `ghcr.io`, `quay.io`, `public.ecr.aws`, `mcr.microsoft.com` (liste dans le script) ; un site injoignable est bloquant. Test : faux `curl` qui refuse un site.

### 8 ter.5 Day-0 : message trompeur de Woodpecker injoignable
`trap - ERR` dans la substitution de `wp()` (comme `kiac_connait_le_cluster`). Test : faux `curl` en échec (code 7) → la sortie ne contient pas « installation interrompue ».

### 8 ter.6 Contrôle complet dans un clone neuf (décision 59.1)
`code/tests/test_download_script_helpers.sh` (lignes 23 à 28) : si `.local/offline-images/` n'existe pas, les cas « archive périmée » disent « non vérifiable : pas de cache d'images » et ne comptent pas comme échec ; quand le dossier existe, une archive périmée fait toujours échouer. Test : dossier de cache jetable absent, puis présent avec une archive périmée. Vérification : `bin/check_all.sh` vert dans un clone neuf de la branche (`/Users/fire/code/projects/mca_test`, dossier autorisé par l'utilisateur), en notant que les tests d'écran y sont ignorés sans `.local/venv-console/`.

### 8 ter.7 Console
1. `DESCRIPTION_REMISE_TESTS` : « Pendant un test, la plateforme passe ensuite en Pause ; hors test, son état ne change pas (la Production reste en Production). » ; tests en états `test` et `production`.
2. Test « Remettre les tests à zéro pendant un test » : lance réellement et vérifie l'`argv` et `CONFIRM_RECETTE=1`.
3. Docstring de `code/mca/console/lancement.py` (« Remettre à zéro → les tests ») à jour.

### 8 ter.8 Documents (même commit que le code qu'ils décrivent ; skill `doc-check`)
`docs/manuals/administrator/business-rules.md` : la règle d'oMLX (« un oMLX déjà installé n'est jamais réglé par MCA… ») remplacée par la règle d'adaptation (§8 ter.0 et §8 ter.2 : gardé s'il est compatible ; modèle ajouté s'il manque ; clé de MCA prise dans ses réglages ; adresse des machines virtuelles ajoutée à l'écoute s'il ne l'a pas, avec copie `.avant-mca` et un redémarrage ; port jamais changé) ; `installation.md` (ce qui se passe sur un Mac déjà équipé) ; `teardown.md` (réinstaller par `bin/setup_mca.sh` ; plus de « nettoyage d'oMLX » ; `kiac` absent) ; `README.md`, `quick-start.md`, `cheatsheet.md`, INST-1 de `user-acceptance-plan.md` (installation en une commande d'abord, la voie à la main ensuite) ; `all-commands.md` (§12 étapes 2, 3 et 6 ; `start` : « kiac ne répond pas » ; `-h` et code 2 de `teardown` et `reset` ; « SAUF /etc/hosts » en code 1 ; durée de `reset acceptance` unique, celle du script) ; `docs/testing/strategy.md` si un test change de rôle.

### 8 ter.9 Choix faits par l'agent en écrivant ce lot (à revoir par l'utilisateur ; couverts par son accord s'il ne les corrige pas)
1. **« Compléter » oMLX** comprend : ajouter le modèle, écrire la clé d'oMLX dans le fichier de MCA, ajouter l'adresse des machines virtuelles à l'écoute puis redémarrer oMLX une fois (copie `.avant-mca` gardée). Ne comprend pas : changer le port, restreindre une écoute déjà large (`::`), toucher aux autres modèles.
2. **Version d'oMLX** : minimum 0.7.2 ; plus ancienne → remplacée (l'ancienne renommée, jamais effacée) ; plus récente → gardée avec avertissement, le préflight tranche.
3. **Minimums d'outils** : Python 3.10, `container` 1.4.1, `kiac` 0.9.0 ; aucun pour les autres.
4. **Désinstallation sans `kiac`** : `container rm -f` des nœuds au nom exact, comme le fait `kiac delete cluster` ; sans `container` : réussite, rien à enlever.
5. **Modèle** rangé dans le premier dossier de modèles d'oMLX (ici le disque externe), relu par `POST /admin/api/reload` sans redémarrage.

### 8 ter.10 Pièges (à lire avant d'écrire la première ligne)
1. **Ce Mac est le Mac Studio de la preuve** (décision 55) : il a Homebrew, les outils, `container` 1.5.0 et l'oMLX en service de l'utilisateur ; tous les tests passent par `HOME` jetable et faux outils ; aucun test ne lit le vrai `~/.omlx`, `/Volumes/…` ni `~/Library/Application Support/oMLX`.
2. **Clé** : jamais dans un argument de commande, un message, le fil ni le compte rendu ; les tests vérifient que la sortie ne contient pas la clé témoin. L'agent ne lit jamais `~/.omlx/api_key` ni `~/.omlx/settings.json` en entier (seulement `jq` sur `.server`, `.model` et les noms des clés de `.auth`).
3. **Faux `curl`** de `test_setup.sh` : il doit distinguer `/v1/models` sans clé (401), avec la bonne clé (200 et un JSON `{"data":[{"id":…}]}`), avec une mauvaise (401), et `/admin/api/reload` ; avec `-K -`, l'en-tête arrive par l'entrée standard : le faux `curl` lit son entrée quand il voit `-K -`.
4. **Bash 3.2** de macOS : pas de `declare -A` pour le mémo des empreintes (fichier jetable ou variables nommées).
5. Piège ERR (`set -E`) dans toute nouvelle substitution du Day-0 : `$(trap - ERR; …)`.
6. Contrôle complet ≈ 8 min : `--cible` pendant le travail, le complet une fois par sous-lot juste avant le commit.
7. Messages de commit : 72 caractères au plus ; raccourcir un message trop long et le noter dans le fil.

---

## 9. Lot L7 — preuve réelle sur ce Mac Studio, tel qu'il est (décision 55)

**Remplacé pour la reprise de la preuve** : par le §9 bis.6, puis le §9 ter (l'IA lance elle-même installation, désinstallation et réinstallation ; décision de l'utilisateur du 01/11/2026). Texte d'origine : **Qui fait quoi** : l'IA d'exécution prépare le clone et joue les essais à blanc (`--check`), qui ne modifient rien ; **l'utilisateur lance lui-même, dans son Terminal, l'installation et la désinstallation** (mot de passe du Mac, pages du navigateur pour le jeton Woodpecker), puis l'IA relève les comptes rendus dans le fil. L'IA ne lance jamais `bin/setup_mca.sh` sans `--check`, ni `bin/teardown_mca.sh` sans `--check`, sauf demande explicite de l'utilisateur pour ce geste précis (`AGENTS.md` §2).

**Prérequis** (relevés le 31/10/2026, `research.md` §5.2) :
- **Machine** : ce Mac Studio (`Mac15,14`, nom « MacStudioS »), macOS 26.7.2 (décision 47.1), 451 Go libres (au moins 100 Go), l'utilisateur administrateur et présent (1 à 3 h).
- **État de départ, gardé tel quel** (décision 55) : Homebrew et les outils de `config/Brewfile` présents, `container` 1.5.0, `kiac` v0.9.0, oMLX 0.7.2 en service avec ses modèles sur `/Volumes/WorkStudio_EXT2/OMLXModels` (**ce disque doit être branché**), écoute `::` port 8000 ; **le modèle `Qwen3.5-9B-MLX-4bit` est absent** : l'installation doit le télécharger (≈ 5,7 Go) et l'ajouter à oMLX ; aucun cluster.
- **ForgejoStudio, le dépôt principal, doit survivre à la preuve** : il vit dans Homebrew (`/opt/homebrew/var/forgejo`, service `brew services` « forgejo », ports 3000 et 2222 du Mac). Ni Homebrew ni `forgejo` ne sont désinstallés, `/opt/homebrew/var/forgejo` n'est pas touché, les ports 3000 et 2222 ne sont pas utilisés ; si la preuve exigeait de retirer Homebrew : arrêt, question à l'utilisateur. Vérifié le 31/10/2026 : aucun script de MCA n'utilise ces ports sur le Mac, et la désinstallation n'enlève jamais Homebrew (décisions 41.1 et 61.2).
- **Dépôt** (décision 58.1) : le clone `mca_test/mca` tire de `forgejostudio:fire/mca.git` ; clone local de `origin` dans `/Users/fire/code/projects/mca_test` (dossier autorisé par l'utilisateur ; un éventuel clone `mca_test/mca` précédent est renommé `mca.ancien-<date>`, jamais effacé). `git bundle` n'est pas nécessaire sur ce Mac.
- **Internet** : les dix sites du §8 ter.4, point 5 (contrôlés par `--check`).
- **Lot L6 ter** commité, poussé, contrôle complet vert sur la branche **et** dans le clone (décision 59.1).

**Procédure** (dans le Terminal de l'utilisateur) :
```bash
cd /Users/fire/code/projects/mca_test/mca && git pull --ff-only && git log -1 --oneline   # clone déjà préparé ; attendu : la tête de origin/mca-313-setup
bin/setup_mca.sh --check                 # attendu : GO ; outils, container « déjà là, compatible » ; oMLX gardé, modèle « à ajouter »
bin/setup_mca.sh                         # répondre o ; mot de passe du Mac ; jeton Woodpecker (pages ouvertes) ; Quick Start : N
#   attendu : dernière ligne « ✔ MCA est installé, vérifié et en Pause » ; .local/state/setup-report.txt « Verdict : VERT »
#   attendu : rien réinstallé de ce qui était compatible ; le .dmg d'oMLX non téléchargé ; le modèle ajouté sans redémarrer oMLX
bin/platform_mca.sh status               # attendu : EN PAUSE
bin/teardown_mca.sh --check              # attendu : la liste de ce qui serait enlevé et de ce qui reste (oMLX : « gardez-le »)
bin/teardown_mca.sh --purge-images       # taper mca-cluster ; mot de passe du Mac
bin/platform_mca.sh status               # attendu : plateforme non installée (aucun cluster : bin/setup_mca.sh)
bin/setup_mca.sh --check                 # attendu : GO ; étapes 1 à 8 « prêt », 9 à 13 « à faire »
bin/setup_mca.sh                         # attendu : rien n'est retéléchargé (ni modèle, ni images) ; verdict VERT
```
Après la preuve, la plateforme de la preuve est désinstallée dans le clone `mca_test/mca` (décision 8.1 de la revue du 01/11/2026, MCA-328 ; détail : §9 ter.7) ; la réinstallation depuis `[ancien dossier]` n'est pas dans cette issue. À relever dans le fil (par l'IA, à partir des fichiers et de ce que l'utilisateur lui transmet) : les deux comptes rendus (`setup-report.txt`, sans secret), les durées, les avertissements de versions, ce qui a été gardé, complété ou installé, tout écart. Si `container` empêche la création du cluster : remède de `installation.md`, noté, puis preuve refaite. **Une preuve qui échoue ouvre une nouvelle issue dans `future/`** (défaut constaté) ; elle ne se corrige pas sans accord.

---

## 9 bis. Lot L7 bis — corriger les quatre défauts de la preuve L7, puis la reprendre (décisions 65 et 66)

**Statut** : écrit le 01/11/2026 (Opus 5.5, supervision) à partir de l'analyse des défauts de la preuve L7 (fil : entrée « 2026-10-31 23:58 — Claude (Sonnet 5.5, preuve L7) », puis entrées du 01/11/2026). Demande de l'utilisateur : *« OK modifie les spécifications en tenant compte des recommandations et corrections que tu as trouvé »*. Il ne s'exécute que sur l'accord explicite de l'utilisateur (règle n° 1 d'`AGENTS.md`), donné dans le message qui confie ce lot à l'IA d'exécution. Pour ces quatre défauts, il remplace la règle du §9 « une preuve qui échoue ouvre une issue dans `future/` » (décision 66).

**Où** : dans le clone de la preuve, `/Users/fire/code/projects/mca_test/mca`, branche `mca-313-setup` (la plateforme de la preuve y tourne, avec son `.local/`) ; commits poussés vers `origin` (`forgejostudio:fire/mca.git`). **Ordre** : 9 bis.1 (bloquant), 9 bis.2, 9 bis.3, 9 bis.4, puis 9 bis.5 (documents, dans les mêmes commits), puis 9 bis.6 (reprise de la preuve). **Un sous-lot = un commit**, contrôle complet vert avant chacun (§0.2) ; dans ce clone, la console n'est pas installée : « tests d'écran SAUTÉS » est attendu (décision 59.1).

### 9 bis.0 Ce qui est établi (ne pas le redécouvrir)

| Défaut | Symptôme | Cause prouvée | Preuve |
|---|---|---|---|
| D4 (bloquant) | Day-0 arrêté sans message après « SonarQube : porte « MCA » et jeton du contrôleur » | **Bug de `/bin/bash` 3.2** (celui de macOS, `#!/bin/bash` de tous les scripts) : un `command X` qui échoue **lance le piège ERR même sous `||` ou `if`** (`set -e`, lui, est bien ignoré). Le Day-0 pose `trap on_error ERR` avec `set -E` (l. 353) et sa fonction `curl()` appelle `command curl` (l. 434-441). L. 1668 : `sq …/show… >/dev/null 2>&1 || sq …/create…` ; la porte n'existe pas → 404 → code 22 → `on_error` s'exécute **dans la redirection `2>/dev/null`** (message perdu), puis `exit 22` : la branche `||` n'est jamais jouée | `access.log` de SonarQube : `22:44:06 GET /api/qualitygates/show?name=MCA 404`, puis plus aucune requête du Day-0. Sous bash 3.2.57 : `f() { command /usr/bin/false; }; f \|\| echo repli` → piège ERR, EXIT=1 ; `f() { /usr/bin/false; }` → « repli » ; `X="$(command false 2>/dev/null \|\| true)"` → piège, EXIT=9 |
| D1 | Étape 3 « prête » alors que le noyau de `container` manque ; le script 1 échoue ensuite (`default kernel not configured for architecture arm64`) | `moteur_fait` (`bin/setup_mca.sh:129`) ne regarde que `container system status`, qui ne dit rien du noyau | `container system status` : champs `status`, versions, `paths.appRoot`… aucun noyau ; le noyau est le lien `<paths.appRoot>/kernels/default.kernel-arm64` ; `container system start --enable-kernel-install` l'installe même moteur lancé (EXIT=0, 12 s, `/tmp/mca313-kernel.log`) |
| D2 | Builder de `container` en échec : `VZErrorDomain Code=2 "Rosetta is not installed"` | `container` 1.5.0 a par défaut `[build] rosetta = true` (code source d'Apple : `defaultRosetta = true`) : le builder exige Rosetta 2, même pour `linux/arm64` | `container system property list` → `rosetta = true` ; `pkgutil --pkg-info com.apple.pkg.RosettaUpdateAuto` → installé le 31/10/2026 23:28:45 (donc absent avant) alors que `RosettaLinux/` et `oahd` existaient : ces deux indices ne prouvent rien. `container system property set` **n'existe pas** en 1.5.0 (`Error: unknown command 'system property set'`) ; `container builder start` et `container build` n'ont pas d'option Rosetta |
| D3 | « Démarrer la plateforme » tenté avant que le cluster existe (« aucun cluster … ⚠ démarrage impossible … continue sans ») | `plateforme_assurer_demarree` (Day-0, l. 295) ne regarde que `has_context` (`~/.kube/config`) ; un contexte `mca-cluster-context` périmé existait (origine non établie) | Le message « cluster arrêté : je le démarre » (journal 3, l. 2263) n'est écrit que si `has_context` réussit ; `platform_mca.sh start`, lui, interroge `kiac` (`cluster_existe`, l. 373 → `kiac_connait_le_cluster`, l. 49) |

**Pourquoi D4 n'a jamais été vu** : `code/tests/test_day0_generation.sh:166` remplace toute la fonction `curl` (jamais `command curl`) ; sur le MacBook Pro, la porte existe déjà (`show` → 200). **Relancer sans correctif ne sert à rien** : la porte n'existe toujours pas, le Day-0 s'arrête au même endroit, à chaque fois.

### 9 bis.1 D4 — plus aucun `command curl` dans le Day-0 (bloquant)

**Tests d'abord** (`code/tests/test_day0_generation.sh`, qui charge le Day-0 avec `MCA_SOURCE_ONLY=1` : `trap on_error ERR` est donc actif dans le test, ce qui reproduit le défaut) :
1. **T-D4a, porte absente avec la vraie enveloppe `curl()`** : nouvelle fonction voisine de `sq_run` (l. 160), sans redéfinir `curl` : dans un sous-shell, un faux **exécutable** `"$OUT/faux-curl/curl"` (`#!/bin/bash`) en tête du `PATH` (posé **dans** le sous-shell), qui écrit `curl $*` dans `"$OUT/sq.log"` et répond : `*"/api/qualitygates/show"*` → code 22, sans sortie ; `*"/api/user_tokens/generate"*` → la même réponse JSON que le faux `curl` de `sq_run` (l. 173, jeton témoin `squ_SECRET123`) ; `*"/api/authentication/validate"*` → code 22 ; sinon `{}`. `kc` faux comme dans `sq_run`. L'appeler par `… || true` (sinon l'échec arrête tout le fichier de test). Attendu : `sq.log` contient `/api/qualitygates/create`, deux `create_condition` et `set_as_default`. **Avant correctif** : `sq.log` ne contient qu'une ligne `show` → KO.
2. **T-D4b, oMLX injoignable** : même faux exécutable, qui sort en **code 7** sans rien écrire, pour tout appel ; `( PATH="$OUT/faux-curl:$PATH"; omlx_relancer_si_besoin; echo "APRES" ) > "$OUT/omlx.out" 2>&1 || true` (`OMLX_BASE_URL` est déjà exporté en tête du fichier). Attendu : `APRES` dans la sortie. Avant correctif : absent (le Day-0 meurt en silence).
3. **T-D4c, garde-fou** : pour chaque `bin/*.sh` qui pose un piège ERR actif (`grep -lE "trap [^-].* ERR"` : aujourd'hui le Day-0, `platform_mca.sh`, `acceptance_mca.sh`, le script 1), aucune ligne de code ne contient `command ` suivi d'autre chose que `-v` (commentaires exclus). Message en cas d'échec : le fichier, la ligne, et « bash 3.2 : un `command X` en échec lance le piège ERR même sous || : utiliser curl_direct ou le chemin du binaire ». Avant correctif : KO sur les cinq lignes du Day-0.
4. **L. 87** du même fichier (`grep -q 'command curl --resolve'`) : remplacer par `grep -q 'curl_direct --resolve'`.

Prouver que T-D4a, T-D4b et T-D4c échouent sur l'ancien code (`git archive HEAD` dans un dossier jetable de `/tmp`, nouveaux tests sur l'ancien script) et le noter dans le fil. Ces tests ne mordent qu'avec bash 3.2 : c'est le cas sous macOS (`bin/check_all.sh` lance `/bin/bash`).

**Code** (`bin/mca-init-day0-kiac_mca.sh`) :
1. Juste avant `curl() {` (l. 434), ajouter (forme vérifiée sous bash 3.2.57 le 01/11/2026, y compris avec un faux `curl` mis dans le `PATH` après le chargement) :
   ```bash
   curl_direct() { # le vrai curl, sans « command » : sous le bash 3.2 de macOS, un « command curl » en échec lance le piège ERR même sous || ou if (MCA-313, preuve L7)
       local BIN
       BIN="$(type -P curl)" || die "curl introuvable dans le PATH"
       "$BIN" "$@"
   }
   ```
2. Dans `curl()` (l. 437 et 440) : `command curl` → `curl_direct` (le reste de la ligne, dont les trois `--resolve`, ne change pas).
3. Dans `omlx_relancer_si_besoin` (l. 2386, 2390, 2399) : `command curl` → `curl_direct`.
4. Vérifier : `grep -n "command curl" bin/mca-init-day0-kiac_mca.sh` → aucune ligne.
5. **Ne pas toucher** `bin/setup_mca.sh` (l. 132, 172, 174) : ce script n'a pas de piège ERR (seulement `trap - ERR` dans `die`), il n'est pas touché par le bug (vérifié : `set -Eeuo pipefail` sans piège, `command false || echo repli` → « repli ») et T-D4c ne le contrôle pas.
6. Ne pas « corriger » autre chose dans `setup_sonar_quality` : la logique est juste (rejouée avec le vrai `curl` contre un faux serveur : `GET show 404` puis `POST create`). Le message parasite possible de `for CID in $(sq … | jq …)` (si `show` échouait) n'est pas traité ici.

### 9 bis.2 D3 — ne pas « démarrer » un cluster que `kiac` ne connaît pas

**Test d'abord** (`code/tests/test_day0_generation.sh`, bloc « Démarrage annoncé », `ad_run`, l. 808) : ajouter dans le sous-shell d'`ad_run` la doublure `kiac_connait_le_cluster() { return "${AD_KIAC:-0}"; }` (0 par défaut : les cas existants ne changent pas). Nouveaux cas : `AD_KIAC=1 ad_run "installation ou mise à jour" --tolerant` → code 0, `plateforme.log` vide, la sortie ne contient ni « je le démarre » ni « démarrage impossible » ; `AD_KIAC=2 ad_run "installation ou mise à jour" --tolerant` (kiac muet) → comportement d'aujourd'hui (`plateforme start` appelé). Avant correctif, le premier cas appelle `plateforme start` → KO.

**Code** (`bin/mca-init-day0-kiac_mca.sh`) :
1. Copier `kiac_connait_le_cluster` de `bin/platform_mca.sh:49-55` **à l'identique** (mêmes codes : 0 connu, 1 absent ou `kiac` absent, 2 `kiac` muet ; `$(trap - ERR; kiac get clusters 2>/dev/null)`), à côté de `has_context` (l. 390). **Correction du 01/11/2026** : contrairement à ce qu'écrivait ce point, `bin/platform_mca.sh` charge le Day-0 (l. 28, par `bin/acceptance_mca.sh:48`) ; la copie de `platform_mca.sh` est donc retirée au §9 ter.2 (décision 2.1 de la revue du 01/11/2026).
2. Dans `plateforme_assurer_demarree`, juste après le bloc `if ! has_context; then … fi` (l. 295-298) :
   ```bash
   if [ "$TOL" = 1 ]; then   # contexte kubectl périmé (cluster supprimé hors MCA) : installation neuve, rien à démarrer
       local K=0; kiac_connait_le_cluster || K=$?
       [ "$K" != 1 ] || return 0
   fi
   ```
   Sans `--tolerant` (`--finalize`, `--verify`…), rien ne change : `platform_mca.sh start` dit déjà « aucun cluster ».

### 9 bis.3 D1 — le moteur n'est « prêt » qu'avec son noyau

**Tests d'abord** (`code/tests/test_setup.sh`) :
1. Faux `container` (l. 162) : `system status` écrit aussi la ligne `paths.appRoot       $HOME/Library/Application Support/com.apple.container/` (même alignement que le vrai : nom, espaces, chemin avec espaces) ; `system start` crée, si `$*` contient `--enable-kernel-install` et sans fichier `"$F/noyau-ko"`, le fichier `"$HOME/Library/Application Support/com.apple.container/kernels/default.kernel-arm64"`.
2. **Jeu d'essai commun** : les cas qui attendent « prêt : 3/13 » (dont celui de la l. 301) doivent avoir le noyau : le créer dans `outils_presents` (ou une fonction `noyau_present` appelée par elle), pour ne casser aucun cas existant.
3. **Nouveaux cas** : outils présents, moteur en marche, **sans** noyau → `--check` dit `à faire : 3/13 Moteur container` avec `container system start --enable-kernel-install`, et ne lance pas `container system start` (déjà dans `INTERDITS`) ; installation (`CONFIRM_SETUP=1`) → `container system start --enable-kernel-install` appelé, puis « fait » ; avec `noyau-ko` → arrêt `Erreur : Moteur container : …`, code 1. Avant correctif : « prêt : 3/13 » → KO.

**Code** (`bin/setup_mca.sh`, l. 129) :
```bash
moteur_repond() { command -v container >/dev/null 2>&1 && container system status >/dev/null 2>&1; }
moteur_noyau_present() { # le noyau par défaut de container pour cette puce (lien <paths.appRoot>/kernels/default.kernel-<arch>)
    local R
    R="$(container system status 2>/dev/null | awk '$1 == "paths.appRoot" { sub(/^[^ ]+ +/, ""); print }')"
    [ -n "$R" ] && [ -e "${R%/}/kernels/default.kernel-$(uname -m)" ]
}
moteur_fait() { moteur_repond && moteur_noyau_present && rosetta_ok; }   # rosetta_ok : 9 bis.4
```
(Lecture vérifiée sur ce Mac le 01/11/2026 : `appRoot` = `/Users/fire/Library/Application Support/com.apple.container/`, noyau présent.) L'étape 7 (l. 353, « à vérifier après l'étape 3 ») teste `moteur_repond` au lieu de `moteur_fait` (elle n'a besoin que du moteur). `action_moteur` (l. 522) garde `container system start --enable-kernel-install`. Le libellé d'erreur de l'étape 3 (l. 850) devient « le moteur container ne répond pas, ou son noyau ou Rosetta 2 manque (container system status) ».

### 9 bis.4 D2 — Rosetta 2 détecté, puis installé (décision 65 : remède A)

**Règle** : si le réglage du builder de `container` exige Rosetta (`[build] rosetta` vaut `true`, ou est illisible : c'est le défaut d'Apple) et que Rosetta 2 manque, l'installation l'installe (`softwareupdate --install-rosetta --agree-to-license`, qui accepte la licence d'Apple au nom de l'utilisateur : la confirmation le dit) ; `--check` le signale avec cette commande. **MCA ne modifie jamais le réglage de `container`** (remède B écarté : pas de commande pour le faire en 1.5.0, réglage global de l'utilisateur).

**Tests d'abord** (`code/tests/test_setup.sh`) :
1. Faux `arch` dans `"$BIN"` (toujours présent : sinon le vrai `/usr/bin/arch` serait lancé et le test dépendrait du Mac) : écrit `arch $*` dans `$APPELS` ; `-x86_64 …` → code 1 si `"$F/rosetta-absente"` existe, sinon 0.
2. Faux `softwareupdate` dans `"$BIN"` : écrit `softwareupdate $*` dans `$APPELS` ; `--install-rosetta` → supprime `"$F/rosetta-absente"`, code 0 (code 1 sans rien supprimer si `"$F/rosetta-ko"`).
3. Faux `container` : `system property list` écrit `[build]`, puis `rosetta = true` (ou `rosetta = false` si `"$F/build-rosetta-false"`), puis `[kernel]`.
4. Ajouter `^softwareupdate` à `INTERDITS` (l. 265).
5. **Nouveaux cas** : `rosetta-absente` → `--check` : `à faire : 3/13 Moteur container` et la commande `softwareupdate --install-rosetta --agree-to-license`, sans appel à `softwareupdate` ; installation → `softwareupdate --install-rosetta --agree-to-license` appelé une fois, puis « fait » ; la confirmation (avant « Installer ? ») contient « Rosetta 2 » et « licence » ; `rosetta-absente` + `build-rosetta-false` → « prêt : 3/13 », jamais `softwareupdate` ; `rosetta-ko` → arrêt à l'étape 3, code 1. Avant correctif : « prêt : 3/13 » → KO.

**Code** (`bin/setup_mca.sh`, à côté de `moteur_fait`) :
```bash
rosetta_requise() { # 0 sauf si le builder de container a « [build] rosetta = false » (illisible = défaut d'Apple : requise)
    [ "$(container system property list 2>/dev/null | awk '/^\[/ { s = $0; next } s == "[build]" && $1 == "rosetta" { print $3 }')" != "false" ]
}
rosetta_presente() { arch -x86_64 /usr/bin/true >/dev/null 2>&1; }
rosetta_ok() { ! rosetta_requise || rosetta_presente; }
```
(Lecture vérifiée sur ce Mac : `true` ; `arch -x86_64 /usr/bin/true` → EXIT=0 depuis l'installation de Rosetta. L'échec sans Rosetta n'a pas pu être rejoué ici : il est prouvé par les tests avec faux outils.)
- `action_moteur` : après `container system start --enable-kernel-install`, `if ! rosetta_ok; then echo "  Rosetta 2 (exigé par le builder de container) : installation, licence d'Apple acceptée"; softwareupdate --install-rosetta --agree-to-license; fi`, avant `kiac doctor`.
- `--check` (l. 329) : la commande de l'étape 3 se compose comme celle de l'étape 2 (l. 318-325) : `container system start --enable-kernel-install` si le moteur ne répond pas ou si le noyau manque, puis ` ; softwareupdate --install-rosetta --agree-to-license (Rosetta 2, exigé par le builder de container)` si `rosetta_ok` échoue. Moteur arrêté : `property list` est illisible, donc Rosetta est « requise » ; `arch` dit seul si elle est là.
- `confirmer_installation` (l. 397) : si `rosetta_ok` échoue, une ligne de plus avant la question : « Rosetta 2 sera installé (le builder de container l'exige) : la licence d'Apple sera acceptée en votre nom (softwareupdate --install-rosetta --agree-to-license). »
- Rien n'est bloquant (Rosetta s'installe) ; pas de `sudo` (prouvé sur ce Mac, compte administrateur, sans mot de passe).

### 9 bis.5 Documents (dans le commit du code qu'ils décrivent ; skill `doc-check`)
- `docs/manuals/commands/all-commands.md` (lu par le code : contrôle complet), l. 639, étape 3 : « **Moteur** : `container system start --enable-kernel-install` si le moteur ne répond pas ou si son noyau manque (noyau ≈ 30 Mo, relevé sur le Mac Studio), puis, si le builder de `container` l'exige et qu'il manque, Rosetta 2 (`softwareupdate --install-rosetta --agree-to-license`, licence d'Apple acceptée) ; puis `kiac doctor` pour information. »
- `docs/manuals/administrator/installation.md` : là où l'installation est résumée (l. 14 et le tableau de la l. 28) : le noyau et Rosetta 2.
- `docs/manuals/administrator/business-rules.md` : la règle « Moteur `container` de l'installation » est écrite (décision 65) ; la relire, la compléter si le code s'en écarte.
- Commentaire en tête de `curl_direct` (9 bis.1) : c'est la trace du piège ; `AGENTS.md` n'a plus de place (15 000 octets au plus) et ne change pas.

### 9 bis.6 Reprendre la preuve L7 (§9), une fois 9 bis.1 à 9 bis.5 commités, poussés et verts
1. État attendu au départ (lecture seule, skill `cluster-health`) : cluster `mca-cluster` à deux nœuds Ready, SonarQube UP, porte `MCA` absente ; plateforme « en pause (installation neuve) ».
2. `git log -1 --oneline` = la tête poussée ; `bin/setup_mca.sh --check` (essai à blanc) : étapes 1 à 8 prêtes, 3 comprise (noyau et Rosetta présents).
**Principe (utilisateur, 01/11/2026 : *« L'idée est quand même qu'il fasse le maximum de choses tout seul »*)** : l'IA d'exécution lance elle-même l'installation, la désinstallation et la réinstallation, sans terminal ; l'utilisateur ne fait que ce qu'un agent ne peut pas faire : **le mot de passe du Mac** (`sudo` pour `/etc/hosts`, impossible sans terminal) et **le jeton Woodpecker** (pages du navigateur et presse-papier ; un agent ne crée jamais de jeton à la place de l'utilisateur, `AGENTS.md` §2 ; l'automatisme est MCA-316). À chacun de ces gestes, l'IA donne la commande exacte, attend que l'utilisateur dise « fait », puis reprend seule.
3. **Installation** par l'IA, relancée sans rien recréer (le cluster est gardé ; jamais `RECREATE_CLUSTER=1`) : `CONFIRM_SETUP=1 bin/setup_mca.sh > /tmp/mca313-setup-4.log 2>&1`, en tâche de fond. Attendu : étapes 1 à 8 « déjà fait » ; le Day-0 reprend, crée la porte (`✔ porte « MCA » par défaut`), puis le préflight d'oMLX, les essais du registre et de l'isolation. Sans terminal, l'étape 10 (jeton Woodpecker) s'arrête sur « jeton Woodpecker absent : relancez bin/setup_mca.sh dans un terminal » : **geste de l'utilisateur**, dans son Terminal, `cd /Users/fire/code/projects/mca_test/mca && bin/setup_mca.sh` (répondre `o`, suivre les pages ouvertes, Quick Start : `N`) ; ce passage refait vite les étapes faites, puis va jusqu'au verdict. Attendu final : `✔ MCA est installé, vérifié et en Pause`, `setup-report.txt` « Verdict : VERT ».
4. Puis, par l'IA, dans l'ordre : `bin/platform_mca.sh status` (EN PAUSE) ; `bin/teardown_mca.sh --check` ; **désinstallation** `CONFIRM_DESTROY=mca-cluster bin/teardown_mca.sh --purge-images > /tmp/mca313-teardown-1.log 2>&1` (`CONFIRM_DESTROY` remplace le nom tapé quand il n'y a pas de terminal, `bin/teardown_mca.sh:265-267` ; l'avertissement propose de sauvegarder `~/.omlx/api_key` : l'IA ne le copie pas, ce n'est pas utile ici, la réinstallation réécrit ce fichier à partir des réglages d'oMLX). Sans terminal, elle se termine par « Désinstallation terminée, SAUF /etc/hosts » et le code 1 (attendu) : **geste de l'utilisateur**, `cd /Users/fire/code/projects/mca_test/mca && bin/mca-init-day0-kiac_mca.sh --update-hosts` (mot de passe du Mac ; sans cluster, il retire les lignes MCA) ; l'IA vérifie ensuite qu'aucune ligne `forgejo.local`, `woodpecker.local` ou `sonarqube.local` ne reste (`grep`) ; `status` (aucun cluster) ; `--check` (étapes 1 à 8 prêtes, 9 à 13 à faire).
5. **Réinstallation** par l'IA, comme au point 3 (`/tmp/mca313-setup-5.log`), avec deux gestes de l'utilisateur : `/etc/hosts` (le Day-0 affiche « pas de terminal pour demander le mot de passe » puis attend **10 min au plus** : l'IA prévient l'utilisateur **aussitôt**, commande `bin/mca-init-day0-kiac_mca.sh --update-hosts`) et le jeton Woodpecker (comme au point 3). Attendu : rien retéléchargé (ni modèle, ni images), verdict VERT.
6. Chaque arrêt imprévu : constat dans le fil (commande → résultat, sans secret), **pas de correctif sans accord** ; un nouveau défaut se décrit dans le fil et s'arbitre avec l'utilisateur.
7. Relevés au fil (§9) : comptes rendus, durées, ce qui a été gardé ou installé, tout écart ; puis le lot L8.

---

## 9 ter. Lot L7 ter — finir MCA-313 (état au 01/11/2026 08:00, et tout ce qui reste à faire)

**Statut** : écrit le 01/11/2026 par Opus 5.5 (conception), après la revue de la branche et les réponses de l'utilisateur (fil, entrées du 01/11/2026 08:05). Il s'exécute seulement sur l'accord explicite de l'utilisateur, donné dans le message qui confie ce lot à l'IA d'exécution. Pour la reprise de la preuve, il **remplace** le §9 bis.6 (dont les attendus restent valables) et les « Interdits absolus » du §0.2 qu'il contredit. Ordre strict : 9 ter.1, 9 ter.2, 9 ter.3, 9 ter.4, 9 ter.5, 9 ter.6, 9 ter.7, puis le lot L8 (§10). **Un sous-lot = un commit poussé**, contrôle complet vert avant chaque commit qui touche du code (§0.2). Pour confier ces sous-lots à des agents et vérifier chacun : `supervision.md` (lots A à E, prompts et contrôles du superviseur).

### 9 ter.0 Ce qui est établi (ne pas le redécouvrir)

- **Fait et poussé** (lot L7 bis) : D4 `e080aac` (`curl_direct`), D3 `a42bca4` (pas de démarrage d'un cluster inconnu de `kiac`), D1 `f161967` (noyau de `container`), chacun avec ses tests et un contrôle complet vert (celui de `f161967` rejoué dans un journal à part, fil 01:25).
- **Écrit, non commité** (dans le clone `mca_test/mca`) : D2, Rosetta 2. Fichiers modifiés : `bin/setup_mca.sh`, `code/tests/test_setup.sh`, `docs/manuals/administrator/installation.md`, `docs/manuals/commands/all-commands.md`. Les tests de D2 ont été prouvés sur l'ancien code (cinq KO, `/tmp/mca313-old4`, fil 01:25). Seul blocage : `code/tests/test_console_confirmations.py`, cas `setup`, refuse la lecture `container system property list` avant la question « Installer ? » (réglé au 9 ter.2, décision 5.1).
- **Cluster de la preuve** `mca-cluster` : deux nœuds, installé jusqu'à SonarQube, porte `MCA` absente, plateforme « en pause (installation neuve) ». **Sur le même Mac tournent `mca-fast-1` et `mca-fast-2`** (MCA-310) : n'y toucher jamais ; `kiac get clusters` doit encore les lister après chaque geste de la preuve.
- **`main` a avancé** depuis la base de la branche : console « Tickets » (MCA-319) et règles MCA-321 à MCA-329. Trois règles de `main` s'appliquent **dès maintenant**, même avant la fusion : (a) **le contrôle complet écrit dans un journal à soi** (MCA-326) ; la commande du §0.2 est remplacée par `L=$(mktemp /tmp/check.XXXXXX); bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran " "$L"` ; (b) **jamais le dossier d'un autre agent** (MCA-324) : on ne travaille que dans `/Users/fire/code/projects/mca_test/mca` et `/tmp`, jamais dans `[ancien dossier]` ni `[ancien dossier]` ou `-2` ; (c) aucune case d'« Attendu » ne demande une relecture par l'utilisateur (MCA-329).
- **Décisions de l'utilisateur** (revue du 01/11/2026, citées dans le fil) : 1.1 fusionner `origin/main` dans la branche **avant** la reprise de la preuve (9 ter.4) ; 2.1 une seule définition de `kiac_connait_le_cluster`, dans le Day-0 (9 ter.3) ; 3.1 l'utilisateur sauvegarde lui-même `~/.omlx/api_key` avant la désinstallation (9 ter.6) ; 5.1 la lecture `container system property list` est permise avant « Installer ? » (9 ter.2) ; 8.1 la preuve se termine par la désinstallation de sa plateforme (9 ter.7, MCA-328). 9.2 (MCA-335) : `bin/reset_mca.sh all` est **rétabli**, avec ses tests et ses documents, mais **n'est jamais joué en réel** (MCA-337 ; utilisateur : *« on ne la teste pas … Ce qui n'empêche pas de tout bien faire pour que le jour où on veut tester tout soit en place »*) ; précision du 01/11/2026 : il efface **tout ce qui concerne le projet, le dossier du projet compris**, et rien d'autre sur le Mac (*« on garde rien si on efface tout on efface tout … pas l'ordinateur … ce qui est supprimé c'est le dossier du projet »*). 5 (réponse du 01/11/2026) : la seconde case d'MCA-335 se coche sur sa propre branche, au lot L8 (*« il ira sur l'autre branche et la cochera si nécessaire »*). **Puis, le même jour, l'utilisateur a sorti « tout effacer » d'MCA-313** (*« … cette partie de suppression total devient maintenant un autre ticket futur. »*) : la décision 9.2 se réalisera dans MCA-337 (le 9 ter.4 bis est devenu son `plan.md`) ; dans MCA-313, `bin/reset_mca.sh all` reste refusé (lot L3).
- Le dossier non suivi `skills/` est dans `[ancien dossier]`, pas dans ce clone : rien à faire.

### 9 ter.1 Préparer (lecture seule)

```bash
cd /Users/fire/code/projects/mca_test/mca
git status --short                 # attendu : exactement les quatre fichiers de D2 (lignes « M ») ; autre chose : arrêt, constat, question
git fetch origin && git pull --ff-only && git log -1 --oneline   # récupère ce plan ; refus : arrêt, constat, question (ne jamais fusionner ici)
kiac get clusters                  # attendu : mca-cluster, mca-fast-1, mca-fast-2
df -h /System/Volumes/Data         # au moins 100 Go libres, sinon arrêt et question
```
Puis la skill `cluster-health` (lecture seule) sur `mca-cluster`. Lire `git show origin/main:AGENTS.md` (§1 à §3) pour les règles de `main`.

### 9 ter.2 D2 commité (décision 5.1)

1. Dans `code/tests/test_console_confirmations.py`, tuple `"setup"` de `LECTURES_PERMISES` (l. 40 à 45), ajouter à la fin du tuple, avant la parenthèse fermante, sur une nouvelle ligne précédée de ce commentaire :
   ```python
              # lot L7 bis (D2) : le réglage du builder de container (Rosetta 2) se lit avant la question, en lecture seule
              re.compile(r"^container system property list$"),
   ```
   (garder l'alignement des lignes voisines ; la virgule finale est permise dans un tuple). Concrètement, la dernière ligne du tuple, `re.compile(r"^(container|shellcheck|python3) --version$"), re.compile(r"^kubectl version --client\b")),`, perd sa parenthèse fermante (`…--client\b"),`), puis viennent les deux lignes ci-dessus, puis une ligne qui ne contient que `),` (alignée sous `re.compile`). Vérifier : `python3 -c "import ast,sys; ast.parse(open('code/tests/test_console_confirmations.py').read())"` ne dit rien.
2. Contrôle complet (forme MCA-326). Attendu : `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`. Si un autre test échoue : arrêt, constat, question.
3. Relire `docs/manuals/administrator/business-rules.md`, règle « Moteur `container` de l'installation » : conforme au code de D2 (déjà relue au fil 01:25 ; la corriger seulement si le code s'en écarte).
4. Entrée du fil (une ligne par paragraphe) : D2 fait ; décision 5.1 citée ; preuve que ses tests échouaient avant (cinq KO, `/tmp/mca313-old4`, déjà notée à 01:25) ; nouvelle ligne permise ; dernière ligne du contrôle complet.
5. Commit `MCA-313 : L7 bis D2, Rosetta 2 détecté puis installé`, poussé.

### 9 ter.3 Une seule définition de `kiac_connait_le_cluster` (décision 2.1)

`bin/platform_mca.sh` charge le Day-0 (l. 28, par `bin/acceptance_mca.sh:48`, en mode source) avant sa propre définition (l. 49-55), identique : la copie de `platform_mca.sh` est retirée, celle du Day-0 (l. 395) reste.

1. **Test d'abord**, dans `code/tests/test_day0_generation.sh`, juste après le garde-fou T-D4c (l. 243-248) :
   ```bash
   # MCA-313 (décision 2.1) : kiac_connait_le_cluster n'a qu'une définition, dans le Day-0 (platform_mca.sh la reçoit en chargeant le Day-0)
   DEFS="$(grep -l '^kiac_connait_le_cluster()' "$RACINE"/bin/*.sh | sed "s#^$RACINE/##" | tr '\n' ' ')"
   if [ "$DEFS" = "bin/mca-init-day0-kiac_mca.sh " ]; then echo "  ok  kiac_connait_le_cluster défini une seule fois (Day-0)"
   else echo "  KO  kiac_connait_le_cluster défini dans : $DEFS (attendu : le Day-0 seul)"; FAIL=1; fi
   ```
   Le lancer avant le code (`/bin/bash code/tests/test_day0_generation.sh`) : il doit dire `KO … bin/mca-init-day0-kiac_mca.sh bin/platform_mca.sh`. Le noter dans le fil.
2. **Code** : dans `bin/platform_mca.sh`, supprimer les lignes de la fonction `kiac_connait_le_cluster() { … }` (l. 49 à 55, de la ligne `kiac_connait_le_cluster() {` à son `}`), et mettre à la place cette seule ligne de commentaire :
   ```bash
   # kiac_connait_le_cluster (0 connu, 1 absent ou kiac absent, 2 kiac muet) : défini dans le Day-0, chargé ci-dessus par le kit de recette (MCA-313, décision 2.1)
   ```
3. Vérifier : `grep -n "kiac_connait_le_cluster" bin/*.sh` → une définition (Day-0 l. 395), les appels (Day-0 l. 300, `platform_mca.sh` l. 64 et 375 environ) et le commentaire ; le test du point 1 dit `ok`.
4. `plan.md` §11, ligne de `bin/platform_mca.sh` : « `kiac_connait_le_cluster` » devient « appels de `kiac_connait_le_cluster` (défini dans le Day-0 depuis L7 ter) ». `git grep -n kiac_connait_le_cluster docs` : aucune ligne aujourd'hui ; s'il y en a une, la corriger.
5. Contrôle complet vert, entrée du fil, commit `MCA-313 : L7 ter, kiac_connait_le_cluster défini une seule fois`, poussé.

### 9 ter.4 Fusion de `origin/main` dans la branche (décision 1.1)

**`bin/reset_mca.sh all`** : ce lot ne le rétablit pas (sorti d'MCA-313, MCA-337). `main` n'a touché ni `bin/reset_mca.sh` ni `bin/teardown_mca.sh` depuis la base de la branche (vérifié le 01/11/2026 par `git diff --stat $(git merge-base mca-313-setup origin/main) origin/main -- bin/reset_mca.sh bin/teardown_mca.sh`, sortie vide) : la fusion garde la version de la branche, où `all` est refusé.

Cette fusion est **la seule** autorisée par ce lot (règle absolue : aucune fusion sans accord ; l'accord vaut pour `git merge origin/main` dans `mca-313-setup`, une fois). Jamais `--force`, `rebase`, `reset`, `stash`.

```bash
git fetch origin
git log -1 --oneline origin/main            # noter la tête de main dans le fil
git merge --no-ff --no-commit origin/main
git diff --name-only --diff-filter=U        # les fichiers en conflit
```
Pendant la fusion, dans chaque bloc, la partie entre `<<<<<<< HEAD` et `=======` est **la branche**, celle entre `=======` et `>>>>>>> origin/main` est **`main`**. Conflits attendus (relevés le 01/11/2026 avec `main` à `4ec9dcb` et la branche à `e715a53`) ; **si un autre fichier est en conflit, ou si un bloc ne ressemble pas à ce qui suit : `git merge --abort`, constat, question**.

1. **`AGENTS.md`** (deux blocs) : garder **la partie `main`** des deux blocs. Puis deux changements : (a) ligne « **Interdit sans demande explicite de l'utilisateur** » (§2) : `` `bin/reset_mca.sh platform` `` (venu de la branche sans conflit) redevient `` `bin/reset_mca.sh platform|all` `` : la commande reste interdite jusqu'à MCA-337 (utilisateur, 01/11/2026 : *« C'est pourtant le cas pour l'instant. Elle sera traitée grâce au ticket que tu as fait »*) ; (b) §4, juste avant la ligne qui commence par « `- Script 1 (cache d'images` », la ligne de `main` devient : `` - Installation en une commande : `bin/setup_mca.sh` (`--check` : essai à blanc). Script 1 (cache d'images, `.local/offline-images/`) : `bin/offline_images_download_script_kiac_mca.sh` ; script 2 (Day-0) : `bin/mca-init-day0-kiac_mca.sh`. `` (ajout en tête de la ligne existante, rien d'autre ne change). **Taille** : la question 11 est tranchée (MCA-336, options 11.1 et 11.4 : pièges connus sortis d'`AGENTS.md`, `main` à `93d5697`) ; la partie `main` des deux blocs, (a) et (b) donnent 13 660 octets et 88 lignes (fusion simulée hors du dépôt le 01/11/2026), sous la limite de 15 000 : aucun autre raccourci. `wc -c AGENTS.md` : sous la limite ; au-delà : arrêt, question. Raisons : la règle « trop long et poussé » est maintenant sur `main` (`PROJECT_RULES.md` §4.9 et skill `commit-and-push`) ; la ligne « Règles du projet … MCA-308 » a été retirée sur `main` (MCA-308 est terminée ; `PROJECT_RULES.md` reste cité en tête d'`AGENTS.md`). La ligne « **Documentation seule : aucun test de code, jamais** … contrôle des règles permis (MCA-317) » arrive de la branche sans conflit : la garder. **Après la fusion, `.claude/settings.json` de `main` s'applique dans ce clone** (MCA-336) : `bin/teardown_mca.sh` (y compris précédé de `CONFIRM_DESTROY=…`), `RECREATE_CLUSTER=1`, `git merge` et les installations par `brew` font demander l'accord de l'utilisateur à l'écran, et sont refusés si personne n'est là ; aux 9 ter.6 et 9 ter.7, prévenir l'utilisateur avant de lancer la désinstallation.
2. **`.claude/skills/commit-and-push/SKILL.md`** (un bloc de deux lignes) : garder **la partie `main`**.
3. **`code/mca/console/plateforme.py`** (un bloc) : garder **la partie branche**, puis ajouter `"tickets"` juste avant `"quitter"` dans `GESTES` et dans `TOUJOURS`, ce qui donne :
   ```python
   GESTES = ("installer", "quitter-le-test", "remettre-tests", "demarrer", "production", "pause", "arreter", "arreter-raz", "verifier", "desinstaller",
             "tests", "commandes", "tickets", "quitter")
   TOUJOURS = ("tests", "commandes", "tickets", "quitter")         # jamais désactivés
   ```
   (`AVEC_CLUSTER`, `INSTALLEE` et `CONFIRMES_PAR_LE_SCRIPT` : ceux de la branche, inchangés.) Vérifier ensuite, hors bloc : le dictionnaire de `libelle_accueil` contient `"tickets"` (venu de `main`), `"installer"` et `"desinstaller"`, et plus `"remettre-a-zero"` ; `grep -n '"remettre-a-zero"' code/mca/console/*.py code/mca/console/ui/*.py` → aucune ligne.
4. **`code/tests/test_console_plateforme.py`** (une ligne) : `            for cle in ("demarrer", "commandes", "tickets", "quitter", "pause", "production", "arreter", "desinstaller", "installer"):` (la ligne de la branche, plus `"tickets"`).
5. **`code/tests/test_console_ui.py`** (bloc `ACTIFS_PAR_ETAT`) : les sept listes de la branche, avec `"tickets"` juste avant `"quitter"` dans chacune :
   ```python
       "pause": ["remettre-tests", "production", "arreter", "arreter-raz", "verifier", "desinstaller", "tests", "commandes", "tickets", "quitter"],
       "production": ["remettre-tests", "pause", "arreter", "arreter-raz", "verifier", "desinstaller", "tests", "commandes", "tickets", "quitter"],
       "test": ["quitter-le-test", "remettre-tests", "arreter", "arreter-raz", "verifier", "tests", "commandes", "tickets", "quitter"],   # Désinstaller grisé pendant un test
       "arretee": ["remettre-tests", "demarrer", "verifier", "desinstaller", "tests", "commandes", "tickets", "quitter"],
       "coupure": ["remettre-tests", "demarrer", "verifier", "desinstaller", "tests", "commandes", "tickets", "quitter"],
       "aucun-cluster": ["installer", "tests", "commandes", "tickets", "quitter"],
       "inconnu": ["tests", "commandes", "tickets", "quitter"],
   ```
6. **`docs/architecture/inventory.md`** (un bloc) : garder la ligne de `code/mca/console/tickets.py` de `main` (première ligne de sa partie), puis la ligne de la console **de la branche**, où « `entrée Tests ;` » devient « ``entrée Tests, entrée Tickets (les tickets de `issues/` en lecture seule, MCA-319) ;`` ».
7. **`docs/manuals/commands/all-commands.md`** (lu par le code ; un bloc d'une cellule de tableau) : garder **la partie branche**, puis : (a) « `Tests, Toutes les commandes, Quitter ;` » devient « `Tests, Toutes les commandes, Tickets, Quitter ;` » ; (b) recopier **tel quel**, à la fin de la cellule (avant le `|` de fin), le passage de la partie `main` qui commence par « `**Tickets** (MCA-319) :` » et finit par « `les tickets sont relus à chaque ouverture de l'écran.` », précédé d'une espace. Rien d'autre de la partie `main` : le reste décrit l'ancien « Remettre à zéro… », retiré par MCA-313.
8. **`issues/present/0149/issue.md`** (décision 9.2) : garder **la partie `main`** (la seule case « `reset_mca.sh all` joué en réel par l'utilisateur », qui reste **ouverte**) ; supprimer les deux lignes de la partie branche (« `reset_mca.sh platform` joué en réel », retirée sur `main` par l'utilisateur le 31/10 ; « Désinstallation jouée en réel : prouvée par MCA-313 », sans objet puisque `all` est rétabli).
9. **`issues/present/0149/comments.md`** : garder **les deux** entrées, dans l'ordre des heures (celle de 15:18 de la branche, puis celle de 21:35 de `main`), séparées par une ligne vide ; puis ajouter à la fin une entrée `## <AAAA-MM-JJ HH:MM> — Claude (Sonnet 5.5, exécution d'MCA-313)` d'une ligne : « Fusion de `main` dans `mca-313-setup`. Les deux entrées précédentes se contredisaient (`reset_mca.sh all` retiré par MCA-313, ou gardé à jouer) ; l'utilisateur a tranché (MCA-335, décision 9.2) : « 9.2 on garde cette décision, mais on ne la teste pas. » L'utilisateur a ensuite sorti la commande d'MCA-313 : elle sera rétablie par MCA-337 ; la case « `reset_mca.sh all` joué en réel par l'utilisateur » reste ouverte. »

Puis :
```bash
F="$(git diff --name-only --diff-filter=U)"; echo "$F"          # les neuf fichiers ci-dessus, et seulement eux
grep -nE '^(<<<<<<<|=======|>>>>>>>)' $F                     # attendu : aucune ligne (sinon : un bloc oublié)
git add $F
wc -c AGENTS.md                                              # moins de 15 000 (attendu : environ 13 660)
python3 code/mca/tools/check_project_rules.py             # attendu : « RÈGLES DU PROJET : CONFORMES (… exception(s) …) »
```
Contrôle complet (forme MCA-326). Attendu : `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`, **et la ligne des tests d'écran de la console jouée, pas « SAUTÉS »** (la console est installée dans ce clone depuis l'étape 4 de l'installation : `bin/console_mca.sh --verifier` doit réussir ; sinon arrêt, question). Un échec dû à une erreur de résolution ci-dessus se corrige ; tout autre échec : `git merge --abort` (la branche revient à son dernier commit, rien n'est perdu), constat, question.

Commit de fusion : `git commit -m "MCA-313 : fusion de main dans mca-313-setup (accord, décision 1.1)" -m "Co-Authored-By: …"` (72 caractères au plus), poussé. Entrée du fil d'MCA-313 : tête de `main` fusionnée, fichiers en conflit et leur résolution, taille d'`AGENTS.md`, dernière ligne du contrôle complet.

### 9 ter.4 bis (retiré d'MCA-313) `bin/reset_mca.sh all`

**Ne rien exécuter ici.** Ce sous-lot (tout effacer : la plateforme, puis le dossier du projet) a été sorti d'MCA-313 par l'utilisateur le 01/11/2026 (*« "reset_mca.sh all désinstalle la plateforme, puis efface le dossier du projet en entier," cette partie de suppression total devient maintenant un autre ticket futur. »*) : son texte est devenu le `plan.md` d'MCA-337 (branche `mca-337-tout-effacer`), avec le choix de l'agent à arbitrer (refus si du travail non sauvegardé se trouve dans le dossier) et la question de la console. Dans MCA-313, `bin/reset_mca.sh all` reste refusé (code 2, lot L3), et aucun fichier ne change pour lui dans ce lot.

### 9 ter.5 Reprendre l'installation (preuve, première partie)

Mêmes attendus que le §9 bis.6 points 1 à 3. Chaque geste de l'utilisateur : lui donner **la commande exacte**, attendre qu'il dise « fait », puis reprendre seul. Ne jamais lancer `RECREATE_CLUSTER=1`, ni toucher `mca-fast-1` ou `-2`.

1. `bin/setup_mca.sh --check` : GO ; étapes 1 à 8 prêtes (3 comprise : noyau et Rosetta présents).
2. `CONFIRM_SETUP=1 bin/setup_mca.sh > /tmp/mca313-setup-4.log 2>&1`, en tâche de fond ; suivre le journal (pas d'attente passive : relire le journal toutes les quelques minutes). Attendu : étapes 1 à 8 « déjà fait » ; le Day-0 reprend, écrit « ✔ porte « MCA » par défaut », passe le préflight d'oMLX et les essais. Si le Day-0 attend le mot de passe du Mac (« pas de terminal pour demander le mot de passe »), prévenir **aussitôt** l'utilisateur : `cd /Users/fire/code/projects/mca_test/mca && bin/mca-init-day0-kiac_mca.sh --update-hosts` (il attend 10 min au plus).
3. Sans terminal, l'étape 10 s'arrête sur « jeton Woodpecker absent : relancez bin/setup_mca.sh dans un terminal » : **geste de l'utilisateur**, dans son Terminal : `cd /Users/fire/code/projects/mca_test/mca && bin/setup_mca.sh` (répondre `o`, suivre les pages ouvertes, copier le jeton, Quick Start : `N`).
4. Relever : dernière ligne « ✔ MCA est installé, vérifié et en Pause » ; `.local/state/setup-report.txt` « Verdict : VERT » (le recopier dans le fil : il ne contient aucun secret) ; `bin/platform_mca.sh status` → EN PAUSE.

### 9 ter.6 Désinstaller puis réinstaller (preuve, seconde partie)

**Procédure provisoire de la clé oMLX (dette technique et de sécurité MCA-343 ; elle vaut le temps de finir la plateforme, avant la production, et disparaît quand la base commune de la question 1 du `design.md` §15 est livrée).** Accord de l'utilisateur, élargi : son message du 01/11/2026 cité dans l'entrée « 12:50 » du fil (poussée à 12:39) — *« Premier sujet, il faut adapter les choses en se servant de l'astuce /tmp pour la clé OMLX pour que tout se passe bien, au moins dans un premier temps le temps de finir la plateforme et avant qu'on s'occupe vraiment de la production. »* — vaut pour **chaque** désinstallation suivie d'une réinstallation de la plateforme de test ; l'entrée « 12:15 » du lot D (« valable pour ce geste seulement ») est dépassée sur ce point. Exception à `AGENTS.md` §1, donnée pour la plateforme de test seulement ; la clé n'est jamais lue ni affichée. Fait établi pendant la preuve : après une désinstallation, l'étape 6 de la réinstallation réécrit `~/.omlx/api_key` avec un saut de ligne final (33 octets), le Day-0 le copie dans le Secret `omlx-credentials` et le préflight oMLX échoue (« GET /models -> 0 »). Donc, à chaque désinstallation suivie d'une réinstallation :
- **avant** de désinstaller : copier vers `/tmp` **seulement si rien n'y existe déjà** : `F=/tmp/omlx_api_key.sauvegarde-mca313; if [ ! -e "$F" ] && [ ! -L "$F" ]; then cp -p ~/.omlx/api_key "$F" && chmod 600 "$F"; fi` (un fichier ou un lien déjà là n'est jamais écrasé ni suivi : s'il existe, s'arrêter et le dire à l'utilisateur), par l'IA, sans lire ni afficher le contenu ; contrôle `test -s` et `ls -l` (32 octets) seulement ;
- **après** la réinstallation, si le préflight oMLX échoue avec « GET /models -> 0 » : **d'abord vérifier la taille** du fichier de clé, `ls -l ~/.omlx/api_key` (33 octets au lieu de 32 : saut de ligne ; « 0 » veut dire aussi « oMLX injoignable » ou « clé refusée », causes qu'une copie ne répare pas) ; si 33 octets : `mv ~/.omlx/api_key ~/.omlx/api_key.mca313-avec-saut-de-ligne` (si ce nom existe déjà, en prendre un autre, daté : ne rien écraser), puis `cp -p /tmp/omlx_api_key.sauvegarde-mca313 ~/.omlx/api_key`, puis relancer le Day-0 seul, sans recréer le cluster (`bin/mca-init-day0-kiac_mca.sh`, `AGENTS.md` §2), puis **redémarrer le contrôleur** : `kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache -n mca-system rollout restart deployment/mca-controller` (le Secret est lu au démarrage du pod ; la relance du Day-0 ne le redémarre pas quand le jeton SonarQube est encore valide : `research.md` §6.5) ; le dire à l'utilisateur et le noter au fil (« option 2 utilisée ») ;
- **la copie en clair** `~/.omlx/api_key.mca313-avec-saut-de-ligne` (33 octets, droits 600) n'est pas listée par la désinstallation (`bin/teardown_mca.sh:227` ne liste que `api_key.avant-mca.*`) : la citer à l'utilisateur et lui **proposer de l'effacer** (`rm ~/.omlx/api_key.mca313-avec-saut-de-ligne`) ; lui seul décide, l'IA ne l'efface pas d'elle-même ; même chose pour `/tmp/omlx_api_key.sauvegarde-mca313` à la fin ;
- **ne jamais** afficher la clé : pas de pod de diagnostic qui imprime une exception d'en-tête (incident du 01/11/2026, fil d'MCA-313) ; un diagnostic n'affiche que le type de l'erreur ;
- si `/tmp` a été vidé (redémarrage du Mac) **après** que la désinstallation a effacé `~/.omlx/api_key` : « refaire la copie » est impossible, il n'y a plus rien à copier. **Geste de l'utilisateur** : copier la clé depuis le tableau de bord d'oMLX, puis `(umask 077; pbpaste | tr -d '\r\n' > ~/.omlx/api_key)` (fichier créé en 600, sans saut de ligne ni retour chariot) ; l'IA ne régénère pas la clé.
Le correctif (Secret sans saut de ligne, écriture sans saut de ligne, préflight qui nomme l'erreur) est la base commune de la question 1 du `design.md` §15, dans MCA-313 sur l'accord de l'utilisateur ; la sauvegarde ailleurs que dans `/tmp`, le moindre droit pour les workers, le remplacement de la clé affichée (question 5) et le Trousseau sont dans MCA-343 : rien n'est corrigé tant que l'utilisateur n'a pas dit « implémente ».

1. `bin/teardown_mca.sh --check > /tmp/mca313-teardown-check.log 2>&1` : relever ce qui serait enlevé et ce qui reste.
2. **Sauvegarde de la clé** : par l'IA vers `/tmp` comme ci-dessus (accord du 01/11/2026). Texte d'origine de la décision 3.1, valable si l'utilisateur ne redonne pas cet accord : **geste de l'utilisateur**, lui demander de lancer `cp -p ~/.omlx/api_key ~/.omlx/api_key.sauvegarde-mca313`, et attendre « fait » ; **ne jamais copier, lire ni afficher ce fichier soi-même** (`test -s ~/.omlx/api_key.sauvegarde-mca313 && echo present` est permis).
3. `CONFIRM_DESTROY=mca-cluster bin/teardown_mca.sh --purge-images > /tmp/mca313-teardown-1.log 2>&1`. Attendu sans terminal : « Désinstallation terminée, SAUF /etc/hosts », code 1. **Geste de l'utilisateur** : `cd /Users/fire/code/projects/mca_test/mca && bin/mca-init-day0-kiac_mca.sh --update-hosts`.
4. Vérifier : `grep -nE 'forgejo\.local|woodpecker\.local|sonarqube\.local' /etc/hosts` → aucune ligne ; `kiac get clusters` → plus d'`mca-cluster`, **`mca-fast-1` et `mca-fast-2` toujours là** (sinon : arrêt immédiat, prévenir l'utilisateur) ; `kubectl config get-contexts -o name` → plus d'`mca-cluster-context` ; `test -f .local/offline-images/images.txt && echo present` et `ls .local/downloads` (gardés) ; `bin/platform_mca.sh status` → aucun cluster ; `bin/setup_mca.sh --check` → étapes 1 à 8 prêtes, 9 à 13 à faire.
5. **Réinstallation** : comme au 9 ter.5 points 2 à 4, journal `/tmp/mca313-setup-5.log` ; deux gestes de l'utilisateur (`--update-hosts` pendant le Day-0, prévenu aussitôt ; jeton Woodpecker). Attendu : rien retéléchargé (ni modèle ni images : le dire d'après le journal), verdict VERT, `status` EN PAUSE.

### 9 ter.7 Désinstallation finale (décision 8.1, MCA-328)

**Sortie d'MCA-313 et transférée à MCA-328** (décision de l'utilisateur du 01/11/2026, fil : *« 6. Transfère ça dans un ticket dans le futur. »*). MCA-328, dans `future/`, la porte déjà (sa deuxième case d'« Attendu ») ; son exécution attend l'accord de l'utilisateur. Le texte ci-dessous est gardé tel quel, pour mémoire ; ses mentions de la procédure provisoire de la clé ne valent plus (remplacée par le sujet 1, fil, entrée de 19:21).

1. `CONFIRM_DESTROY=mca-cluster bin/teardown_mca.sh --purge-images > /tmp/mca313-teardown-2.log 2>&1` (la sauvegarde de la clé du 9 ter.6 reste valable : ne pas la redemander ; avant de lancer, `test -s /tmp/omlx_api_key.sauvegarde-mca313` et `ls -l ~/.omlx/api_key /tmp/omlx_api_key.sauvegarde-mca313` (32 octets chacun), et si la sauvegarde manque, la refaire sous l'accord élargi de l'utilisateur, selon la procédure provisoire du 9 ter.6, dont le garde « seulement si rien n'existe déjà » ; MCA-343) ; **geste de l'utilisateur** : `--update-hosts` comme au 9 ter.6 point 3 ; vérifications du 9 ter.6 point 4.
2. Dire à l'utilisateur : la plateforme de la preuve est enlevée ; sa sauvegarde `/tmp/omlx_api_key.sauvegarde-mca313` existe (32 octets, droits 600, vidée au redémarrage ; dette de sécurité MCA-343) et la copie en clair `~/.omlx/api_key.mca313-avec-saut-de-ligne` (33 octets, droits 600) aussi : **proposer** de les effacer (`rm` des deux), l'utilisateur seul décide ; si le Mac redémarre avant la réinstallation, le geste de l'utilisateur du 9 ter.6 (`(umask 077; pbpaste | tr -d '\r\n' > ~/.omlx/api_key)`) remplace la copie perdue ; la réinstallation depuis `[ancien dossier]` (MCA-328) attend son feu vert et **n'est pas** ce lot ; elle suivra la même procédure provisoire de la clé.
3. Relevés au fil (§9) : comptes rendus, durées, ce qui a été gardé, complété ou installé, tout écart ; chaque arrêt imprévu : constat, **pas de correctif sans accord** (un défaut nouveau se décrit dans le fil et s'arbitre avec l'utilisateur).

### 9 ter.8 Correspondance des cases d'« Attendu » encore ouvertes et de leurs preuves (pour le lot L8)

| Case d'`issue.md` | Preuve à citer dans le fil |
|---|---|
| Une commande mène le Mac jusqu'à une plateforme installée, vérifiée, en Pause | 9 ter.5 et 9 ter.6 point 5 : dernières lignes, `setup-report.txt` « VERT », `status` EN PAUSE, gestes de l'utilisateur limités au mot de passe et au jeton |
| `--check` dit ce qui est prêt, ce qui manque, go / no-go | sorties de `--check` du 9 ter.5 point 1 et du 9 ter.6 point 4 |
| Relancée après une interruption, elle reprend | journal `setup-4` : étapes 1 à 8 « déjà fait » après l'arrêt de la preuve L7 ; passage du jeton qui ne refait rien |
| `status` dit « aucun cluster » | 9 ter.6 point 4 et 9 ter.7 ; tests du lot L1 |
| Relance d'oMLX par le Day-0 et `start` | tests du lot L2 (`code/tests/test_plateforme.sh`, `test_day0_generation.sh`) ; en réel, oMLX écoutait déjà sur `::` : le dire |
| Outils par Homebrew, versions relevées, gros fichiers vérifiés et jamais retéléchargés, existant gardé | `setup-report.txt` (versions, écarts : aucun) ; journal `setup-5` (rien retéléchargé) |
| La désinstallation enlève cluster, images, lignes de `/etc/hosts`, contextes, jetons ; `--check` ; « Ce qui reste » | journaux `teardown-check`, `teardown-1`, vérifications du 9 ter.6 point 4 |
| Elle garde ce qui sert à réinstaller ; « tout effacer » hors de cette issue (MCA-337) ; après elle, `--check` et `status` | 9 ter.6 point 4 ; `--purge-all` et `reset all` refusés (tests du lot L3) |
| La console propose Installer, Désinstaller, Remettre les tests à zéro, Reconstruire le cluster | tests de la console verts après la fusion (9 ter.4) |
| Défauts de la preuve L7 corrigés avec leurs tests | commits `e080aac`, `a42bca4`, `f161967` et celui de 9 ter.2 |
| Prouvé en réel sur le Mac Studio : installer, désinstaller, réinstaller | 9 ter.5 et 9 ter.6 |
| Documents et règles de `design.md` §9 à jour ; case d'MCA-149 sur `reset all` gardée, avec une entrée dans son fil | skill `doc-check` sur les fichiers changés par L7 bis et L7 ter ; 9 ter.4 points 8 et 9 |
| `main` fusionné dans la branche, contrôle complet vert après la fusion | commit de fusion du 9 ter.4 et dernière ligne de son contrôle complet |
| `bin/check_all.sh` vert | le contrôle complet du dernier commit qui touche du code (la fusion du 9 ter.4, sauf correctif ultérieur accordé) ; les commits suivants ne touchent que le suivi : aucun contrôle de code pour eux (`AGENTS.md` §3, « Documentation seule ») |

---

## 10. Lot L8 — clôture

1. Toutes les cases d'« Attendu » d'`issue.md` sont vraies : les cocher **une à une**, chacune avec sa preuve dans le fil (commande → résultat ; correspondance : §9 ter.8). La case « Prouvé en réel sur le Mac Studio » ne se coche que sur les relevés de la preuve (§9 ter.5 et 9 ter.6). Une case qui n'a pas sa preuve reste ouverte : le dire à l'utilisateur, ne pas clore.
2. MCA-149 : sa case « `reset_mca.sh all` joué en réel par l'utilisateur » **reste ouverte** (décision 9.2 : pas de preuve réelle pour l'instant ; la commande sera rétablie par MCA-337) ; ne rien y cocher, ne pas la déplacer. MCA-335 (décision de l'utilisateur du 01/11/2026 : *« il ira sur l'autre branche et la cochera si nécessaire »*) : si sa seconde case (« MCA-149 et MCA-313 disent la même chose de l'effacement complet, dans la fiche et le fil d'MCA-149 ») est vraie après la fusion du 9 ter.4, la cocher **sur sa branche** : `git status --short` vide, puis `git fetch origin && git switch mca-335-reset-all-mca-149 && git pull --ff-only` ; cocher la case dans `issues/future/0335/issue.md`, ajouter une entrée au fil `issues/future/0335/comments.md` (preuve : fiche et fil d'MCA-149 après le commit de fusion du 9 ter.4) ; contrôle des règles (`python3 code/mca/tools/check_project_rules.py`, documentation seule : aucun contrôle complet) ; commit `MCA-335 : seconde case cochée (MCA-149 et MCA-313 d'accord)`, poussé ; puis `git switch mca-313-setup`. Ne pas déplacer MCA-335 ; si la case n'est pas vraie, ne rien cocher et le dire à l'utilisateur.
3. Retirer l'étiquette `in progress` (commit à part).
4. Déplacer l'issue dans `issues/past/` par un commit **qui ne fait que déplacer** (`PROJECT_RULES.md` §4.1).
5. Ne **pas** fusionner `mca-313-setup` dans `main` : la fusion attend l'accord écrit de l'utilisateur.

---

## 11. Récapitulatif des fichiers

| Fichier | Lot | Nature |
|---|---|---|
| `bin/platform_mca.sh` | L1, L2 | appels de `kiac_connait_le_cluster` (défini dans le Day-0 depuis L7 ter), `etat_releve`, messages ; appel de la relance d'oMLX dans `start` |
| `bin/mca-init-day0-kiac_mca.sh` | L2, L4c | `omlx_relancer_si_besoin` ; guide du jeton dans `acquire_wp_token` |
| `bin/teardown_mca.sh` | L3 | `--check`, `ce_qui_reste`, refus de `--purge-all`, plus aucun `rm` |
| `bin/reset_mca.sh` | L3 | refus de `all` |
| `config/Brewfile`, `config/downloads.txt` | L4a | nouveaux |
| `bin/setup_mca.sh` | L4a, L4b, L4c | nouveau |
| `bin/check_all.sh` | L4a | deux scripts, un contrôle |
| `code/tests/test_plateforme.sh` | L1, L2, L4c | nouveaux cas |
| `code/tests/test_confirmations_destruction.sh` | L3 | nouveaux cas, `--purge-all` |
| `code/tests/test_setup.sh` | L4a, L4b, L4c | nouveau |
| `code/mca/console/commandes.toml` | L3, L4a, L5 | entrées |
| `code/mca/console/plateforme.py`, `code/mca/console/ui/ecrans.py` | L3, L5 | accueil |
| `code/tests/test_console_*.py` | L3, L4a, L5 | à jour |
| `docs/manuals/commands/all-commands.md` (lu par le code) | L1 à L5 | §2, §5, §10, §11, §12, index |
| `docs/testing/acceptance/user-acceptance-plan.md` (lu par le code) | L3 | `reset all` |
| `docs/manuals/administrator/installation.md`, `teardown.md`, `quick-start.md`, `operating-principles.md`, `business-rules.md`, `docs/manuals/commands/cheatsheet.md`, `docs/architecture/inventory.md`, `docs/testing/strategy.md` | L2 à L6 | à jour |
| `README.md`, `PROJECT_RULES.md` §3, `AGENTS.md` §2 et §4 | L3, L4c | à jour |
| MCA-149 (`issue.md`, `comments.md`) | L3, L8 | case remplacée puis cochée |

---

## 12. Choix faits par l'agent en écrivant ce plan (à revoir par l'utilisateur)

Ces choix sont de la mécanique ; aucun ne change une décision de l'utilisateur. Ils sont listés pour qu'il puisse les corriger.

1. **`status` quand `kiac` ne répond pas et qu'aucun contexte n'existe** : `aucun-cluster`, comme aujourd'hui. `design.md` §7 dit « jamais aucun-cluster » quand `kiac` ne répond pas ; ce cas-là (pas de contexte du tout) est celui d'un Mac après la désinstallation dont le moteur est arrêté : il n'y a rien à rallumer, proposer Installer est juste.
2. **Le jeton Woodpecker** : le guide (pages ouvertes) est placé dans la question du jeton du Day-0, activé par `MCA_GUIDE_JETON=1` que pose seulement `bin/setup_mca.sh`. Raison : le Day-0 demande déjà le jeton à la fin de son installation ; un geste séparé dans `setup` arriverait après cette question. Sans la variable, le Day-0 ne change pas.
3. **Un téléchargement faux** n'est pas effacé : il est renommé `<nom>.rejete` (« la commande n'efface jamais un fichier », `design.md` §4.2).
4. **« Remettre les tests à zéro »** est actif aussi pendant un test (comme l'était « Remettre à zéro… → les tests »), et visible dès qu'une installation existe.
5. **Les noms des commandes de la console** : `setup`, `setup-check`, `teardown-check`, `teardown-purge-images` (anglais, `AGENTS.md` §6).
6. **La relance d'oMLX** se fait au début de `preflight_llm`, donc aussi à chaque `--verify`, pas seulement à l'installation.
7. **Le préflight local d'oMLX** (étape 6 f) vise `127.0.0.1` : l'adresse vue des machines virtuelles n'existe peut-être pas encore ; c'est le préflight du Day-0, depuis un pod, qui prouve l'adresse réelle.
