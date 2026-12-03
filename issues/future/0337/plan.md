# Tout effacer en une commande : plan de réalisation (brouillon repris d'MCA-313)

Ce document est le plan de réalisation d'MCA-337 : rétablir `bin/reset_mca.sh all`, qui désinstalle la plateforme puis efface le dossier du projet en entier.

## 1. D'où vient ce plan, et ce qu'il faut revoir avant de l'exécuter

**Origine** : écrit le 01/11/2026 par Opus 5.5 (conception) comme sous-lot 9 ter.4 bis du lot L7 ter d'MCA-313 (`plan.md` d'MCA-313), puis **sorti d'MCA-313** le même jour par l'utilisateur : *« "reset_mca.sh all désinstalle la plateforme, puis efface le dossier du projet en entier," cette partie de suppression total devient maintenant un autre ticket futur. »* Le texte du §2 est repris tel quel, à quelques mots près (numéros de commit, de question et de dossier jetable).

**Statut** : brouillon d'une issue de `future/`. Il ne s'exécute que sur l'accord explicite de l'utilisateur (règles n° 1 et n° 3 d'`AGENTS.md`), après le passage d'MCA-337 dans `present/`.

**À revoir avant toute exécution** :
1. **Prérequis** : MCA-313 fusionnée dans `main` (elle a retiré `all`, lot L3, et réécrit les documents que le §2 modifie). Relever de nouveau chaque texte cité dans `bin/reset_mca.sh`, `bin/teardown_mca.sh`, les deux fichiers de test et les documents : les numéros de ligne du §2 sont ceux de la branche `mca-313-setup` à `95c1673`.
2. **Question 12 de `design.md`** (refus quand du travail non sauvegardé se trouve dans le dossier, choix de l'agent) : le §2 applique l'option 12.1. Avec 12.2, retirer `travail_non_sauvegarde`, l'appel correspondant de `verifier_dossier_effacable` et les cas `rz-c` et `rz-d` ; avec 12.3, la liste passe dans `confirmer()` sans refus, et les cas `rz-c` et `rz-d` vérifient que la liste s'affiche et que l'effacement a lieu après confirmation.
3. **Question 10 de `design.md`** (« Tout effacer » dans la console) : le §2 ne touche pas la console. Avec 10.1 ou 10.2, ajouter un lot (entrée du catalogue, fermeture de la console avant la commande, tests ; détails techniques au §4 de `design.md`).
4. **`AGENTS.md` §2** : la ligne des interdits garde `bin/reset_mca.sh platform|all` jusqu'ici (utilisateur, 01/11/2026 : *« C'est pourtant le cas pour l'instant. Elle sera traitée grâce au ticket que tu as fait »* ; MCA-313 la garde à sa fusion) : vérifier qu'elle y est toujours, rien à y ajouter. Taille d'`AGENTS.md` : question 11 d'MCA-336.
5. **Jamais lancé en réel** (décision 9.2) : seuls les tests automatiques sur des dépôts jetables font tourner la commande ; la preuve réelle reste la case d'MCA-149, que l'utilisateur jouera quand il le voudra.
6. Commits `MCA-337 : …`, fil d'MCA-337, branche `mca-337-tout-effacer`.

## 2. Le lot : `bin/reset_mca.sh all` rétabli, tout effacer, dossier du projet compris (décision 9.2, précisée le 01/11/2026)

**Numéros de ligne** : ils ont été relevés sur la branche `mca-313-setup` (tête `95c1673`), avant la fusion de `main` dans cette branche et avant celle d'MCA-313 dans `main`, qui les décaleront : se repérer toujours au **texte cité**, jamais au seul numéro ; si un texte cité est introuvable : arrêt, constat, question.

**Ce que fait la commande** (décision de l'utilisateur, à respecter à la lettre : *« on garde rien si on efface tout on efface tout … pas l'ordinateur mais tout ce qui concerne le projet … ce qui est supprimé c'est le dossier du projet »*) :
1. **Avant toute question, sans rien changer**, elle vérifie que le dossier à effacer est bien celui du projet (la racine d'un dépôt git qui contient `AGENTS.md` et `bin/reset_mca.sh`, jamais `/` ni le dossier personnel) et qu'**aucun travail non sauvegardé** ne s'y trouve (fichier non commité, commit non poussé, mise de côté `git stash`) ; sinon elle refuse (code 1) en listant ce qui serait perdu. (Choix de l'agent : question 12 de `design.md`, à trancher avant l'exécution ; il sert à ce qu'un « tout effacer » ne perde jamais un travail qui n'existe que là ; les fichiers ignorés par git, dont `.local/`, ne bloquent pas : ils font partie de ce qu'on efface.)
2. Elle annonce ce qui sera effacé, puis demande de taper le nom du cluster (ou `CONFIRM_RESET=<nom>`).
3. Elle lance `bin/teardown_mca.sh --purge-images` en lui transmettant la confirmation (`CONFIRM_DESTROY`), **sans** `MCA_TEARDOWN_SANS_RESTE` : cluster, images de MCA du moteur, lignes de `/etc/hosts`, contextes, jetons, fichier de mots de passe et fichier de clé d'oMLX de MCA sont enlevés, et « Ce qui reste » s'affiche.
4. **Seulement si** la désinstallation a réussi, elle efface **le dossier du projet en entier** (code, `config/`, `.local/` : mots de passe, sauvegardes de Forgejo `.local/backups/`, cache d'images, téléchargements, console ; rien n'est gardé).
5. Elle dit comment réinstaller : `git clone <adresse de origin> <dossier> && cd <dossier> && bin/setup_mca.sh`.

Ce qu'elle **ne touche pas** (« pas l'ordinateur ») : Homebrew et ses outils, `container`, `kiac`, oMLX et ses données, tout ce qui est hors du dossier du projet (déjà listé par « Ce qui reste »). Elle **ne réinstalle rien**. La console n'est **pas** changée par ce lot (question 10 de `design.md`, ouverte). Elle **n'est jamais lancée en réel** par l'IA (`AGENTS.md` §2 ; utilisateur : *« on ne teste pas cette suppression complète »*) : seuls des tests automatiques, sur des dépôts jetables de `$OUT` ou de `/tmp`, la font tourner.

**🛑 Piège mortel, à lire avant tout** : `code/tests/test_recette_helpers.sh` lance aujourd'hui **le vrai** `bin/reset_mca.sh` du dépôt (fonction `rz`, l. 364). Avec le nouveau `all`, ce test effacerait **le clone entier**. D'où l'ordre imposé ci-dessous : **le banc d'essai d'abord**, le code ensuite ; et **jamais** `bin/reset_mca.sh all` lancé depuis le dépôt (seulement depuis un dépôt jetable).

1. **Banc d'essai d'abord** (`code/tests/test_recette_helpers.sh`, §6 quater, l. 357-364), **avant toute modification de `bin/reset_mca.sh`** : juste avant la ligne `rz() { … }`, ajouter
   ```bash
   depot_rz() { # NOM : dépôt git jetable dans $OUT, propre et poussé vers un faux origin, avec une COPIE de reset_mca.sh (jamais le vrai dépôt)
       local D="$OUT/$1"
       rm -rf "$D" "$D.git"; mkdir -p "$D/bin" "$D/.local/offline-images" "$D/.local/backups"
       cp bin/reset_mca.sh "$D/bin/"; echo "copie de test" > "$D/AGENTS.md"; printf '/.local/\n' > "$D/.gitignore"
       echo témoin > "$D/.local/offline-images/images.txt"; echo témoin > "$D/.local/backups/forgejo-dump.zip"
       git init -q --bare "$D.git"
       git -C "$D" init -q; git -C "$D" add -A; git -C "$D" -c user.name=test -c user.email=test@example.invalid commit -q -m initial
       git -C "$D" remote add origin "$D.git"; git -C "$D" push -q -u origin HEAD 2>/dev/null
       echo "$D"
   }
   RZ="$(depot_rz rz-base)"
   DEPOT_REEL_AVANT=0; [ -f bin/reset_mca.sh ] && [ -e .git ] && DEPOT_REEL_AVANT=1   # témoin : le vrai dépôt doit survivre à ces tests
   ```
   et, dans `rz()`, remplacer `bin/reset_mca.sh "$@"` par `"$RZ/bin/reset_mca.sh" "$@"`. Lancer `/bin/bash code/tests/test_recette_helpers.sh` : tout doit rester vert (l'ancien `all` est encore refusé). Ne rien commiter encore.
2. **Nouveaux cas** (même fichier), à la place de la ligne 373 (l'ancien cas « reset all : refusé (code 2) même confirmé ») ; ils viennent **avant** la ligne qui remplace le faux `day0` par un faux en échec, et chacun prend **son propre** dépôt jetable :
   ```bash
   RZ="$(depot_rz rz-a)"; : > "$CALLS"; ( rz all > "$OUT/r5a.txt" 2>&1 ) && ko "reset all accepté sans confirmation" || { [ ! -s "$CALLS" ] && [ -f "$RZ/bin/reset_mca.sh" ] && grep -q "Refusé : pas de terminal" "$OUT/r5a.txt" && ok "reset all sans confirmation (pas de terminal) : refusé, rien lancé, dossier intact" || ko "reset all sans confirmation : $(cat "$CALLS") / $(tail -2 "$OUT/r5a.txt")"; }
   RZ="$(depot_rz rz-b)"; : > "$CALLS"; ( CONFIRM_RESET=autre rz all > "$OUT/r5b.txt" 2>&1 ) && ko "reset all : mauvais nom accepté" || { [ ! -s "$CALLS" ] && [ -f "$RZ/bin/reset_mca.sh" ] && ok "reset all, mauvais nom de cluster : refusé, rien lancé, dossier intact" || ko "reset all mauvais nom : $(cat "$CALLS")"; }
   RZ="$(depot_rz rz-c)"; echo brouillon > "$RZ/brouillon.txt"; : > "$CALLS"; ( CONFIRM_RESET=mca-cluster rz all > "$OUT/r5c.txt" 2>&1 ) && ko "reset all : fichier non commité ignoré" || { [ ! -s "$CALLS" ] && [ -f "$RZ/brouillon.txt" ] && grep -q "travail non sauvegardé" "$OUT/r5c.txt" && grep -q "brouillon.txt" "$OUT/r5c.txt" && ok "reset all : fichier non commité → refusé avant la question, listé, rien lancé" || ko "reset all non commité : $(tail -3 "$OUT/r5c.txt")"; }
   RZ="$(depot_rz rz-d)"; echo v2 >> "$RZ/AGENTS.md"; git -C "$RZ" -c user.name=test -c user.email=test@example.invalid commit -q -am local; : > "$CALLS"; ( CONFIRM_RESET=mca-cluster rz all > "$OUT/r5d.txt" 2>&1 ) && ko "reset all : commit non poussé ignoré" || { [ ! -s "$CALLS" ] && [ -f "$RZ/bin/reset_mca.sh" ] && grep -q "non poussé" "$OUT/r5d.txt" && ok "reset all : commit non poussé → refusé, listé, rien lancé" || ko "reset all non poussé : $(tail -3 "$OUT/r5d.txt")"; }
   RZ="$(depot_rz rz-e)"; : > "$CALLS"; rm -f "$OUT/confirm_destroy"; CONFIRM_RESET=mca-cluster rz all > "$OUT/r5e.txt" 2>&1 && ok "reset all confirmé, dépôt propre : EXIT=0" || ko "reset all confirmé : $(tail -3 "$OUT/r5e.txt")"
   [ "$(tr '\n' '|' < "$CALLS")" = "teardown --purge-images|" ] && ok "reset all : désinstallation avec --purge-images, et aucune réinstallation" || ko "reset all : appels $(tr '\n' '|' < "$CALLS")"
   [ "$(cat "$OUT/confirm_destroy" 2>/dev/null)" = "mca-cluster" ] && ok "reset all : la confirmation est transmise à teardown" || ko "reset all : CONFIRM_DESTROY non transmis"
   [ ! -e "$RZ" ] && ok "reset all : le dossier du projet est effacé en entier" || ko "reset all : dossier encore là ($(ls -A "$RZ" | tr '\n' ' '))"
   grep -q "rien n'est gardé" "$OUT/r5e.txt" && grep -q "Tout est effacé" "$OUT/r5e.txt" && grep -qF "git clone $RZ.git" "$OUT/r5e.txt" && grep -q "bin/setup_mca.sh" "$OUT/r5e.txt" && ok "reset all : annonce que rien n'est gardé, puis dit comment réinstaller (git clone, setup)" || ko "reset all : messages"
   printf '#!/bin/bash\necho "teardown $*" >> "%s"; exit 1\n' "$CALLS" > "$FAKE/teardown"
   RZ="$(depot_rz rz-f)"; : > "$CALLS"; ( CONFIRM_RESET=mca-cluster rz all > "$OUT/r5f.txt" 2>&1 ) && ko "reset all : désinstallation en échec ignorée" || { [ -f "$RZ/bin/reset_mca.sh" ] && [ -f "$RZ/.local/backups/forgejo-dump.zip" ] && grep -q "le dossier du projet n'est pas effacé" "$OUT/r5f.txt" && ok "reset all : désinstallation en échec → code 1, dossier intact" || ko "reset all (échec) : $(tail -3 "$OUT/r5f.txt")"; }
   # shellcheck disable=SC2016  # $* et $CONFIRM_DESTROY sont évalués par le faux teardown, pas ici
   printf '#!/bin/bash\necho "teardown $*" >> "%s"\necho "$CONFIRM_DESTROY" > "%s"\n' "$CALLS" "$OUT/confirm_destroy" > "$FAKE/teardown"
   RZ="$OUT/rz-g"; rm -rf "$RZ"; mkdir -p "$RZ/bin"; cp bin/reset_mca.sh "$RZ/bin/"; echo "copie de test" > "$RZ/AGENTS.md"; : > "$CALLS"
   ( CONFIRM_RESET=mca-cluster rz all > "$OUT/r5g.txt" 2>&1 ) && ko "reset all : dossier hors dépôt git effacé" || { [ ! -s "$CALLS" ] && [ -f "$RZ/bin/reset_mca.sh" ] && grep -q "racine d'un dépôt git" "$OUT/r5g.txt" && ok "reset all : dossier qui n'est pas la racine d'un dépôt git → refusé, rien lancé, intact" || ko "reset all hors git : $(tail -2 "$OUT/r5g.txt")"; }
   RZ="$(depot_rz rz-base)"
   { [ "$DEPOT_REEL_AVANT" = 0 ] || { [ -f bin/reset_mca.sh ] && [ -e .git ]; }; } && ok "le vrai dépôt n'a pas été touché" || ko "LE VRAI DÉPÔT A ÉTÉ TOUCHÉ"
   ```
   (Le dernier `RZ="$(depot_rz rz-base)"` rend aux cas suivants du fichier un dépôt jetable intact. `$OUT` est dans `.local/test-tmp/` du vrai dépôt : un dossier jetable **sans** son propre `.git`, comme `rz-g`, a donc pour racine git le vrai dépôt, et le garde-fou le refuse ; c'est voulu, et c'est ce que vérifie le cas « hors dépôt git ».)
3. **`code/tests/test_confirmations_destruction.sh`**, bloc « reset_mca.sh all : retiré (MCA-313) » (l. 399-403). Il travaille sur une copie `$P` qui **n'est pas** un dépôt git : le nouveau `all` y refuse avant la question. Remplacer le titre par `# --- reset_mca.sh all : jamais hors de la racine d'un dépôt git, jamais sans confirmation (MCA-313, décision 9.2) ---` et les deux cas par :
   ```bash
   reset; OUT="$("$P/bin/reset_mca.sh" all 2>&1 < /dev/null)"; RC=$?
   [ "$RC" -eq 1 ] && [[ "$OUT" == *"racine d'un dépôt git"* ]] && [ ! -s "$LOG" ] && [ -f "$P/.local/offline-images/images.txt" ] && ok "reset_mca.sh all hors d'un dépôt git : refusé (code 1), rien appelé, rien effacé" || ko "reset all : RC=$RC appels=$(cat "$LOG") $OUT"
   reset; OUT="$(CONFIRM_RESET=mca-cluster "$P/bin/reset_mca.sh" all 2>&1 < /dev/null)"; RC=$?
   [ "$RC" -eq 1 ] && [ ! -s "$LOG" ] && [ -f "$P/.local/offline-images/images.txt" ] && ok "reset_mca.sh all même confirmé, hors d'un dépôt git : refusé, rien appelé, rien effacé" || ko "reset all confirmé : RC=$RC appels=$(cat "$LOG")"
   ```
4. **Preuve que les tests mordent** : `mkdir /tmp/mca337-old && git archive HEAD | tar -x -C /tmp/mca337-old`, copier les deux fichiers de test modifiés dans `/tmp/mca337-old/code/tests/`, puis `cd /tmp/mca337-old && /bin/bash code/tests/test_recette_helpers.sh` et `/bin/bash code/tests/test_confirmations_destruction.sh`. Attendu sur l'ancien code (qui refusait `all` en code 2) : dans `test_recette_helpers.sh`, `KO` pour « sans confirmation » (l'ancien message n'est pas « Refusé : pas de terminal »), « fichier non commité », « commit non poussé », « confirmé, dépôt propre », « --purge-images », « confirmation transmise », « dossier effacé », « messages », « désinstallation en échec » et « hors dépôt git » ; `ok` pour « mauvais nom » et le témoin (normal : l'ancien code refusait tout) ; dans `test_confirmations_destruction.sh`, `KO` pour les deux cas. Noter la liste dans le fil. (`/tmp/mca337-old` n'est pas un dépôt git et n'a pas de vrai cache : rien à craindre.)
5. **Code** (`bin/reset_mca.sh`) :
   - En-tête : après les quatre lignes de `platform` (l. 5-8), ajouter :
     ```bash
     #   bin/reset_mca.sh all       TOUT EFFACER (quelques minutes) : désinstalle la plateforme (cluster, images de MCA du moteur container,
     #                                         /etc/hosts, mots de passe et clé de MCA), PUIS efface le dossier du projet en entier (code, config/,
     #                                         .local/ : sauvegardes, cache d'images, téléchargements, console) ; rien n'est gardé. Refuse si du
     #                                         travail non sauvegardé s'y trouve (non commité, non poussé). Réinstaller : git clone, puis
     #                                         bin/setup_mca.sh. Les logiciels du Mac restent (MCA-149 ; MCA-313, décision 9.2).
     ```
     et la ligne `# Le niveau « platform » demande de taper le nom du cluster pour confirmer …` devient `# Les niveaux « platform » et « all » demandent de taper le nom du cluster pour confirmer (ou CONFIRM_RESET=<nom du cluster>) ;`.
   - `usage()` (l. 25) devient la forme de `bin/setup_mca.sh`, qui suit l'en-tête quelle que soit sa longueur : `usage() { awk 'NR >= 2 { if ($0 !~ /^#/) exit; sub(/^# ?/, ""); print }' "${BASH_SOURCE[0]}"; }`.
   - Dans `confirmer()`, juste après la ligne `echo "   (dépôts Forgejo, PR, …)."` (l. 31) :
     ```bash
         if [ "$1" = "all" ]; then
             echo "   Puis TOUT le reste : les images de MCA du moteur container, et le dossier du projet $RACINE en entier, rien n'est gardé :"
             echo "   code, réglages (config/), mots de passe et clé de MCA, sauvegardes de Forgejo (.local/backups/), cache d'images, téléchargements, console."
             echo "   Copiez avant, hors de ce dossier, ce que vous voulez garder. Les logiciels du Mac (Homebrew, outils, container, oMLX) restent."
         fi
     ```
   - Avant `case "${1:-}" in` :
     ```bash
     travail_non_sauvegarde() { # une ligne par élément qui serait perdu avec le dossier (non commité, non poussé, mis de côté) ; vide si rien
         git -C "$RACINE" status --porcelain 2>/dev/null | sed 's/^/  non commité : /' || true
         git -C "$RACINE" log --branches --not --remotes --oneline 2>/dev/null | sed 's/^/  non poussé : /' || true
         git -C "$RACINE" stash list 2>/dev/null | sed 's/^/  mis de côté : /' || true
     }
     verifier_dossier_effacable() { # avant toute question, sans rien changer : le dossier est celui du projet, et rien de non sauvegardé ne s'y trouve
         local P TOP W
         P="$(cd "$RACINE" && pwd -P)"
         TOP="$(git -C "$P" rev-parse --show-toplevel 2>/dev/null || true)"
         if [ -z "$TOP" ] || [ "$(cd "$TOP" && pwd -P)" != "$P" ] || [ ! -f "$P/AGENTS.md" ] || [ ! -f "$P/bin/reset_mca.sh" ] || [ "$P" = "/" ] || [ "$P" = "$(cd "$HOME" && pwd -P)" ]; then
             echo "Refusé : $P n'est pas la racine d'un dépôt git du projet (AGENTS.md, bin/reset_mca.sh) : rien n'a été fait." >&2
             exit 1
         fi
         W="$(travail_non_sauvegarde)"
         if [ -n "$W" ]; then
             echo "Refusé : du travail non sauvegardé serait perdu avec le dossier $P :" >&2
             printf '%s\n' "$W" >&2
             echo "Commitez et poussez ce travail (ou enlevez-le), puis relancez bin/reset_mca.sh all. Rien n'a été fait." >&2
             exit 1
         fi
     }

     niveau_tout() { # tout effacer : la plateforme, puis le dossier du projet en entier (MCA-149 ; MCA-313, décision 9.2) ; ne réinstalle rien
         verifier_dossier_effacable
         local P ORIGIN
         P="$(cd "$RACINE" && pwd -P)"
         ORIGIN="$(git -C "$P" remote get-url origin 2>/dev/null || true)"
         confirmer all
         etape "1/2 — Désinstallation : cluster, images de MCA du moteur, /etc/hosts, contextes, jetons, mots de passe et clé de MCA"
         if ! CONFIRM_DESTROY="$CLUSTER_NAME" "$TEARDOWN" --purge-images; then   # déjà confirmé par confirmer()
             echo "⚠ Désinstallation incomplète (voir ci-dessus) : le dossier du projet n'est pas effacé. Corrigez, puis relancez bin/reset_mca.sh all." >&2
             exit 1
         fi
         etape "2/2 — Dossier du projet : $P"
         cd / && rm -rf -- "${P:?}"   # bash a déjà lu cette fonction et le « case » qui l'appelle : effacer son propre fichier ne l'interrompt pas
         if [ -e "$P" ]; then echo "Erreur : le dossier du projet n'a pas pu être effacé entièrement : $P" >&2; exit 1; fi
         echo
         echo "✔ Tout est effacé : la plateforme, et le dossier du projet $P (code, réglages, mots de passe, sauvegardes, cache d'images, téléchargements, console)."
         echo "  Les logiciels du Mac listés plus haut dans « Ce qui reste » sont gardés ; les dossiers « gardés pour réinstaller » viennent d'être effacés."
         echo "  Réinstaller (Internet, plusieurs heures) : git clone ${ORIGIN:-<adresse de votre dépôt>} \"$P\" && cd \"$P\" && bin/setup_mca.sh"
     }
     ```
   - Dans le `case`, les trois lignes de `all)` (l. 85-88) deviennent `    all) niveau_tout ;;`.
6. **`bin/teardown_mca.sh`** : l. 20 de l'en-tête devient `#   (--purge-all est retiré : la désinstallation garde toujours ce qui sert à réinstaller ; tout effacer, dossier du projet compris : bin/reset_mca.sh all.)` ; l. 54, le message devient `--purge-all est retiré (MCA-313) : la désinstallation garde toujours ce qui sert à réinstaller ; tout effacer, dossier du projet compris : bin/reset_mca.sh all.` (garder la l. 55 telle quelle : un test y cherche `teardown_mca.sh --check`).
7. **Documents, dans le même commit** (skill `doc-check`) :
   - `docs/manuals/commands/all-commands.md` (lu par le code) : l. 43 (index), la ligne devient `` | `bin/reset_mca.sh acceptance\|platform\|all` | 🔴 / 🔴 / 🔴 | Remise à zéro des tests (`acceptance`, confirmation : taper `recette`), reconstruction du cluster, images gardées (`platform`), ou tout effacer, dossier du projet compris (`all`) | 5.2 | `` ; §5.1, ligne `--purge-all` : ajouter à la fin de sa description `` ; tout effacer, dossier du projet compris : `bin/reset_mca.sh all` (§5.2) `` ; §5.2, bloc de code : `bin/reset_mca.sh acceptance | platform | all` ; §5.2, la ligne `all` du tableau devient `` | `all` | 🔴 | quelques minutes (réinstaller : plusieurs heures) | **Tout effacer** (MCA-149 ; MCA-313, décision 9.2) : refuse d'abord si le dossier n'est pas la racine d'un dépôt git du projet ou si du travail non sauvegardé s'y trouve (non commité, non poussé, mis de côté) ; puis `bin/teardown_mca.sh --purge-images` (cluster, images de MCA du moteur, mots de passe et clé de MCA, « Ce qui reste » affiché), **puis** le dossier du projet en entier, rien n'est gardé (dont `.local/backups/`) ; désinstallation incomplète : dossier gardé, code 1 ; ne réinstalle rien : `git clone` puis `bin/setup_mca.sh` ; les logiciels du Mac restent ; pas encore joué en réel | `` ; dans le paragraphe qui suit, « `platform` demande de **taper le nom du cluster** » devient « `platform` et `all` demandent de **taper le nom du cluster** », et ajouter à la fin de ce paragraphe : « `all` transmet aussi la confirmation à `bin/teardown_mca.sh --purge-images`, mais sans `MCA_TEARDOWN_SANS_RESTE` : « Ce qui reste » s'affiche, le fichier de mots de passe et le fichier de clé d'oMLX de MCA sont effacés, puis le dossier du projet (la question de `all` le dit avant). »
   - `code/mca/console/commandes.toml` : les deux lignes `index = "bin/reset_mca.sh acceptance|platform"` (l. 259 et 270) deviennent `index = "bin/reset_mca.sh acceptance|platform|all"` ; **aucune entrée nouvelle** dans ce lot (la console : question 10 de `design.md`).
   - `docs/manuals/administrator/teardown.md` : l. 19, « plus aucune commande n'efface le cache d'images (décision 32 d'MCA-313) » devient « la désinstallation n'efface jamais le cache d'images (décision 32 d'MCA-313) ; seul `bin/reset_mca.sh all` efface tout, dossier du projet compris (décision 9.2) » ; l. 41, « deux niveaux » devient « trois niveaux » ; l. 47, la ligne devient `` | `bin/reset_mca.sh all` | Refus si le dossier n'est pas la racine d'un dépôt git du projet ou si du travail non sauvegardé s'y trouve ; confirmation (taper `mca-cluster`) ; `bin/teardown_mca.sh --purge-images` (avec « Ce qui reste » ; mots de passe et clé de MCA effacés) ; puis le dossier du projet en entier, rien n'est gardé ; dossier gardé si la désinstallation est incomplète | quelques minutes | Réinstaller : `git clone`, puis `bin/setup_mca.sh` (plusieurs heures) | ``.
   - `docs/manuals/administrator/business-rules.md` l. 118 : « aucune commande n'efface le cache d'images (`--purge-all` et `reset all` retirés, MCA-313, décision 32) » devient « la désinstallation n'efface jamais le cache d'images (`--purge-all` retiré, MCA-313, décision 32) ; seule `bin/reset_mca.sh all` efface tout, le dossier du projet compris, après avoir vérifié qu'aucun travail non sauvegardé ne s'y trouve et fait taper le nom du cluster (MCA-149 ; MCA-313, décision 9.2) ».
   - `docs/testing/acceptance/user-acceptance-plan.md` (lu par le code : ne toucher à aucun titre ni ancre) : à la fin du paragraphe « **Variante en une commande.** » (l. 930-933), ajouter : « Pour tout effacer, dossier du projet compris (rien n'est gardé) : `bin/reset_mca.sh all` (taper `mca-cluster`) ; réinstaller : `git clone`, puis `bin/setup_mca.sh` (plusieurs heures). »
   - `docs/manuals/commands/cheatsheet.md`, après la ligne de `bin/reset_mca.sh platform` (l. 222) : `` | `bin/reset_mca.sh all` | Tout effacer : la plateforme, puis le dossier du projet en entier (rien n'est gardé ; refusé s'il reste du travail non commité ou non poussé) ; demande de taper `mca-cluster` ; réinstaller : `git clone`, puis `bin/setup_mca.sh` | ``.
   - `git grep -n "plus aucune commande n'efface\|« reset all » est retiré"` sur `bin code docs README.md` : plus aucune ligne, hors fils d'issues.
8. Contrôle complet vert ; entrée du fil (fait, preuve des KO, dernière ligne du contrôle ; « jamais joué en réel, décision 9.2 ») ; commit `MCA-337 : reset all rétabli, tout effacer, dossier du projet compris`, poussé.
