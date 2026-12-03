# Supervision — MCA-325

Ce document conserve les consignes de réalisation et les preuves attendues d'MCA-325. **Travail terminé et validé** : lots A/B/C livrés, contrôle complet de la branche puis contrôle complet de sa combinaison avec MCA-373 verts, fusion finale `46c893e6` poussée sur `main`. Les preuves détaillées et leurs limites sont dans `comments.md`.

## État final

La combinaison `7fa6c829` a passé `bin/check_all.sh` : code 0, 23 suites shell vertes, 1 687 tests Python (un saut local de signature couvert séparément dans l'image du contrôleur), 355 tests écran sans saut. La fusion finale a conservé exactement ce code testé ; seuls les fichiers de suivi diffèrent. Les neuf critères d'acceptation sont acquis. L'accord utilisateur du 16/11 à 23:53 couvrait explicitement les opérations Git nécessaires aux tickets MCA-325 et MCA-373 en parallèle ; aucune nouvelle question n'a été posée.

Les préparations et prompts ci-dessous sont conservés comme consignes historiques de réalisation. **Ne pas les relancer : les lots et la validation sont terminés.** Aucun essai manuel validé non touché n'a été rejoué, aucun seuil n'a été assoupli, aucun changement de code supplémentaire n'a été nécessaire après la livraison B/C.

### Préparation du PATH, de `TMPDIR`, de l'accès Git SSH à `origin` (`MacStudio1`), de `.local/venv-console` et de l'image `controller`

1. **Accès Git SSH déterministe sur `MacStudio1` (cause de l'incident corrigée) :**
   Sur `MacStudio1`, la forge locale écoute sur `127.0.0.1:2222` et `~/.ssh/config` définit l'alias **`forgejostudio`** (`HostName localhost`, `Port 2222`, `User fire`, `IdentitiesOnly yes`, `IdentityFile ~/.ssh/id_ed25519_forgejostudio`, `HostKeyAlias forgejostudio`, clé connue dans `~/.ssh/known_hosts` sous le nom `forgejostudio`).
   - Dans un bac à sable d'agent sans réseau (`Seatbelt`), `mDNSResponder` (résolution de `localhost`) et le socket TCP local `127.0.0.1:2222` sont bloqués : **les commandes Git vers `origin` (`git clone`, `git fetch`, `git pull`, `git push`) doivent être lancées hors bac à sable (escalade autorisée pour la forge Git)** en conservant impérativement le remote **`forgejostudio:fire/mca.git`** avec **`GIT_SSH_COMMAND='ssh -o BatchMode=yes -o HostName=127.0.0.1'`**.
   - Ne jamais remplacer `forgejostudio:fire/mca.git` par `ssh://macstudio1:2222/…` (`macstudio1` n'est pas dans `/etc/hosts` sur `MacStudio1` lui-même) ni par `ssh://fire@127.0.0.1:2222/…` (qui contourne `Host forgejostudio`, perd `id_ed25519_forgejostudio` et bloque sur la question interactive `known_hosts` pour `[127.0.0.1]:2222`).

2. **Python >= 3.11, `TMPDIR=/tmp` et `.local/venv-console` :**
   Sur macOS, `/usr/bin/python3` est Python 3.9 (sans `tomllib`) tandis que Homebrew fournit Python >= 3.11 dans `/opt/homebrew/bin` ; préfixer systématiquement `PATH` par `/opt/homebrew/bin:/usr/local/bin` et fixer `TMPDIR=/tmp` dès l'entrée. Depuis la racine de son nouveau clone, dans le même shell `/bin/bash` :

```bash
export PATH="/opt/homebrew/bin:/usr/local/bin:$PATH"
export PYTHONDONTWRITEBYTECODE=1
export TMPDIR=/tmp
if [ "$(scutil --get LocalHostName 2>/dev/null)" = "MacStudio1" ]; then
  export GIT_SSH_COMMAND='ssh -o BatchMode=yes -o HostName=127.0.0.1'
else
  export GIT_SSH_COMMAND='ssh -o BatchMode=yes'
fi
python3 -c 'import tomllib, sys; assert sys.version_info >= (3, 11)' || exit 1
for MCA325_CAND in "$PWD/.local/venv-console" "$HOME/code/projects/arm/mca-studio/.local/venv-console" "$HOME/code/projects/arm/mca/.local/venv-console" "$HOME/code/projects/arm/mca-studio2/.local/venv-console"; do
  if [ -x "$MCA325_CAND/bin/python" ]; then
    export MCA_VENV_CONSOLE="$MCA325_CAND"
    break
  fi
done
source code/mca/tools/console_venv.sh
MCA325_VENV=$(console_venv_trouver "$PWD") || exit 1
MCA325_PY=${MCA325_VENV%%$'\t'*}
[ -x "$MCA325_PY" ] || exit 1
"$MCA325_PY" - <<'PY' || exit 1
import importlib.metadata, pathlib, re
pins = re.findall(r'^([A-Za-z0-9_.-]+)==([^\s]+)', pathlib.Path('config/requirements-console.txt').read_text(), re.M)
assert pins
for pkg, exp in pins:
    act = importlib.metadata.version(pkg)
    assert act == exp, (pkg, act, exp)
print('CONSOLE_ENV_OK')
PY
printf '%s\n' "$MCA325_VENV"
```

L'accès à `MCA_VENV_CONSOLE` est strictement en lecture seule pour l'interpréteur Python/Textual uniquement (`PYTHONDONTWRITEBYTECODE=1`), jamais pour les données ou secrets de l'atelier.

3. **Image locale `controller` et service XPC `/opt/homebrew/bin/container` pour `bin/check_all.sh` final :**
   Tant qu'MCA-373 1B n'est pas fusionnée dans la branche, `MacStudio1` détenant sept images locales `local/mca-controller:*`, exporter de façon purement locale (sans appeler le démon `container` pendant la préparation) la référence canonique `docker.io/local/mca-controller:src-<sha256[:16]>` calculée sur les quatre sources du contrôleur (`Dockerfile.controller`, `controller.pip.txt`, `mca_core.py`, `mca_controller.py` → `docker.io/local/mca-controller:src-2b6ef9b3885ad0e6`, déjà vérifiée présente sur `MacStudio1` et `FastBookPro`). Lors de l'unique exécution finale de `bin/check_all.sh` (qui lance la suite YAML réelle via `/opt/homebrew/bin/container`), **exécuter `bin/check_all.sh` hors bac à sable si le bac à sable bloque le service XPC local `container`** :

```bash
if [ -z "${MCA_TEST_CONTROLLER_IMAGE:-}" ]; then
  MCA325_SRC_REF=$(python3 - <<'PY'
import hashlib, pathlib
h = hashlib.sha256()
for p in ("code/images/Dockerfile.controller", "code/images/locks/controller.pip.txt", "code/mca_core.py", "code/mca_controller.py"):
    h.update((p + "\n").encode("utf-8"))
    h.update(pathlib.Path(p).read_bytes())
print("docker.io/local/mca-controller:src-" + h.hexdigest()[:16])
PY
)
  export MCA_TEST_CONTROLLER_IMAGE="$MCA325_SRC_REF"
fi
```

## Prompt complet de reprise — Réalisation autonome des lots B et C + contrôle complet final sur la branche (prêt à coller)

Ce prompt reprend le lot B incomplet au WIP `0067dec75be97396c7f55b06ca53e8acb85e437b`, au-dessus du lot A validé (`ecb2fbcd68753967532f813fc3ecf35ec3c35a08`), règle d'emblée l'accès Git SSH à la forge locale sur `MacStudio1` (`GIT_SSH_COMMAND='ssh -o BatchMode=yes -o HostName=127.0.0.1'` sur le remote `forgejostudio:fire/mca.git`, hors bac à sable si Seatbelt bloque les sockets locaux), exécute dans l'ordre le **lot B** puis le **lot C** avec commit et push séparés dès que chaque lot est vérifié, puis enchaîne dans la même session les contrôles de non-collision (`merge-tree`) et une unique exécution de `bin/check_all.sh` sur l'arbre final de la branche, **sans modifier `issues/` et sans fusionner vers `main`**.

```text
Tu es l'IA d'exécution d'MCA-325 (« Finitions de la console : sortie immédiate, accueil, avertissement, mots de passe »). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et ton compte rendu de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier exclusif : nouveau clone créé à l’Étape 0 sous /tmp/mca-325-reprise.XXXXXX, branche mca-325-finitions-console. Ne consulte pas /tmp/mca-325-exec, atelier du précédent exécuteur. Tu ne lis et n'écris que dans ton propre clone et tes fichiers jetables sous /tmp ; seule exception en lecture seule stricte (PYTHONDONTWRITEBYTECODE=1) : l'interpréteur Python/Textual d'un environnement .local/venv-console déjà présent sur ce Mac. Interdiction absolue de lire ou modifier tout autre fichier d'un atelier existant ($HOME/code/projects/arm/mca*, /tmp/mca-325-sup, /tmp/mca-373-*) ou tout secret (.local/secrets/, ~/.omlx/api_key, clés privées ~/.ssh/id_*), ou d'agir sur un vrai cluster, un vrai navigateur ou un SSH de plateforme MCA.

AUTORISATION EXPLICITE D'ACCÈS LOCAL HORS BAC À SABLE POUR GIT ET LE CONTRÔLE FINAL :
- Les accès Git SSH vers la forge `origin` (`forgejostudio:fire/mca.git`, qui utilise automatiquement `~/.ssh/config` et `~/.ssh/known_hosts`) ainsi que l'appel local à `/opt/homebrew/bin/container` lors de l'unique `bin/check_all.sh` final sont EXPLICITEMENT AUTORISÉS, y compris hors bac à sable (escalade réseau/IPC local) dès que ton bac à sable bloque `mDNSResponder`, le socket TCP local `127.0.0.1:2222` ou le service XPC local `container`.
- RÈGLE GIT IMPÉRATIVE SUR `MacStudio1` : sur `MacStudio1`, la forge écoute localement sur `127.0.0.1:2222` et `~/.ssh/config` définit `Host forgejostudio` (`Port 2222`, `User fire`, `IdentitiesOnly yes`, `IdentityFile ~/.ssh/id_ed25519_forgejostudio`, `HostKeyAlias forgejostudio`). Garde TOUJOURS le remote `origin` égal à `forgejostudio:fire/mca.git` et exporte dans chaque shell Git :
    export GIT_SSH_COMMAND='ssh -o BatchMode=yes -o HostName=127.0.0.1'
  Cela remplace `localhost` par l'IPv4 numérique `127.0.0.1` (zéro résolution DNS) tout en conservant l'entrée `Host forgejostudio`, sa clé dédiée et son `known_hosts` sans aucune invite interactive. N'utilise JAMAIS `macstudio1` (absent de `/etc/hosts` sur `MacStudio1`) ni `ssh://fire@127.0.0.1:2222/...` (qui perd la clé et bloque sur `known_hosts`).

Accord explicite de l'utilisateur (16/11/2026) : « 3. 1 / OK si tout est bon de ton côté, fais-moi un prompt pour l'exécuteur » et « prepare la suite que l'executeur puisse faire un max en 1 prompt/session sans gréver la qualité et fabilité de l'execution et resolution du ticket » — le lot A est acquis et validé au commit ecb2fbcd68753967532f813fc3ecf35ec3c35a08 ; tu es autorisé à exécuter dans une seule session le lot B puis le lot C du plan finalisé d'MCA-325 sur mca-325-finitions-console (avec commit et push vérifiés à la fin de B puis à la fin de C), puis à lancer les vérifications de non-collision et le contrôle automatique complet bin/check_all.sh sur cette branche, SANS AUCUNE FUSION VERS main et sans modifier aucun fichier sous issues/.

Reprise après arrêt du précédent exécuteur :
- Base obligatoire : WIP 0067dec75be97396c7f55b06ca53e8acb85e437b, lot B INCOMPLET, lot C non commencé. Conserver son historique et poursuivre par de nouveaux commits ; ne pas recommencer A.
- Blocage levé : tu peux modifier TestScreen.ouvrir_liens_plateformes en plus des trois méthodes de fermeture. Applique la validité irréversible propre à l’écran de design.md §2.B ; ne te limite pas à l’interdiction globale de l’application, ne modifie pas les méthodes MCA-373 et ne contourne pas la limite par remplacement dynamique de méthode.
- Résultats RAPPORTÉS sur MacStudio1, non rejoués par le superviseur : sortie directe 2,049427 → 0,045645 s ; action Quitter 2,047257 → 0,046119 s ; démontage 2,043288 → 0,048210 s, sur une version intermédiaire ; aucun survivant synthétique dans ces mesures. Première reproduction API : 1,831558 s ; quatre cas LAN inutiles rouges. Les 91 tests releve/plateforme étaient verts ; les trois nouveaux tests de groupe donnaient deux succès et une erreur ps interdit ; test_console_ui : 336 tests, deux erreurs liées à sortie_preparee/preparer_sortie sur les doubles.
- Pour ps interdit par le bac à sable, utiliser l’escalade prévue par l’environnement pour le seul banc synthétique borné, si disponible ; ne pas lancer de navigateur réel, ne pas supprimer la vérification d’absence de survivants et ne pas compter une erreur comme un succès. Si l’escalade est refusée, rapporter le refus exact ; ce n’est pas une preuve de défaut du code.
- B doit être entièrement validé et poussé avant C. L’objectif de session unique ne justifie aucune réduction des preuves ; si un blocage réel subsiste, sauvegarder et pousser le WIP puis rendre le constat exact.

Étape 0 — Préparation du PATH, de TMPDIR=/tmp, de GIT_SSH_COMMAND (exécute les commandes git fetch/pull hors bac à sable si ton bac à sable bloque le socket local 127.0.0.1:2222), vérification du lot A, résolution de Python/Textual et de l'image controller :
  export PATH="/opt/homebrew/bin:/usr/local/bin:$PATH"
  export PYTHONDONTWRITEBYTECODE=1
  export TMPDIR=/tmp
  if [ "$(scutil --get LocalHostName 2>/dev/null)" = "MacStudio1" ]; then
    export GIT_SSH_COMMAND='ssh -o BatchMode=yes -o HostName=127.0.0.1'
  else
    export GIT_SSH_COMMAND='ssh -o BatchMode=yes'
  fi
  python3 -c 'import tomllib, sys; assert sys.version_info >= (3, 11)' || exit 1
  MCA325_WORK=$(mktemp -d /tmp/mca-325-reprise.XXXXXX) || exit 1
  git clone -b mca-325-finitions-console forgejostudio:fire/mca.git "$MCA325_WORK" || exit 1
  cd "$MCA325_WORK" || exit 1
  printf 'WORKDIR=%s\n' "$PWD"
  [ -z "$(git status --short)" ] || { echo "ERROR: working tree is not clean"; exit 1; }
  [ "$(git branch --show-current)" = "mca-325-finitions-console" ] || { echo "ERREUR : mauvaise branche"; exit 1; }
  if [ "$(scutil --get LocalHostName 2>/dev/null)" = "MacStudio1" ]; then
    [ "$(git remote get-url origin)" = "forgejostudio:fire/mca.git" ] || git remote set-url origin forgejostudio:fire/mca.git
  fi
  git fetch origin || exit 1
  git pull --ff-only origin mca-325-finitions-console || exit 1
  git merge-base --is-ancestor ecb2fbcd68753967532f813fc3ecf35ec3c35a08 HEAD || { echo "ERREUR : lot A (ecb2fbcd) absent de HEAD"; exit 1; }
  git merge-base --is-ancestor 0067dec75be97396c7f55b06ca53e8acb85e437b HEAD || { echo "ERROR: expected WIP is missing"; exit 1; }
  git log --oneline 0067dec75be97396c7f55b06ca53e8acb85e437b..HEAD
  # If HEAD is newer, inspect its changes and ownership before editing; never overwrite concurrent work.
  MCA325_ISSUE=$(git ls-tree -r --name-only origin/main -- issues | grep '/0325/issue[.]md$' | sed 's,/issue[.]md$,,')
  [ "$MCA325_ISSUE" = "issues/present/0325" ] || { echo "ERREUR : MCA-325 attendu dans issues/present/0325, trouvé : $MCA325_ISSUE"; exit 1; }
  mkdir -p .local/state
  MCA325_TMP=$(mktemp -d /tmp/mca325-docs.XXXXXX)
  for MCA325_DOC in issue design plan research supervision; do
    git show "origin/main:$MCA325_ISSUE/$MCA325_DOC.md" > "$MCA325_TMP/$MCA325_DOC.md" || exit 1
  done
  for MCA325_CAND in "$PWD/.local/venv-console" "$HOME/code/projects/arm/mca-studio/.local/venv-console" "$HOME/code/projects/arm/mca/.local/venv-console" "$HOME/code/projects/arm/mca-studio2/.local/venv-console"; do
    if [ -x "$MCA325_CAND/bin/python" ]; then
      export MCA_VENV_CONSOLE="$MCA325_CAND"
      break
    fi
  done
  source code/mca/tools/console_venv.sh
  MCA325_VENV=$(console_venv_trouver "$PWD") || exit 1
  MCA325_PY=${MCA325_VENV%%$'\t'*}
  [ -x "$MCA325_PY" ] || exit 1
  "$MCA325_PY" - <<'PY' || exit 1
import importlib.metadata, pathlib, re
pins = re.findall(r'^([A-Za-z0-9_.-]+)==([^\s]+)', pathlib.Path('config/requirements-console.txt').read_text(), re.M)
assert pins
for pkg, exp in pins:
    act = importlib.metadata.version(pkg)
    assert act == exp, (pkg, act, exp)
print('CONSOLE_ENV_OK')
PY
  MCA325_SRC_REF=$(python3 - <<'PY'
import hashlib, pathlib
h = hashlib.sha256()
for p in ("code/images/Dockerfile.controller", "code/images/locks/controller.pip.txt", "code/mca_core.py", "code/mca_controller.py"):
    h.update((p + "\n").encode("utf-8"))
    h.update(pathlib.Path(p).read_bytes())
print("docker.io/local/mca-controller:src-" + h.hexdigest()[:16])
PY
)
  export MCA_TEST_CONTROLLER_IMAGE="$MCA325_SRC_REF"
  printf 'ORIGIN_MAIN=%s\nVENV=%s\nDOCS=%s\nIMG=%s\n' "$(git rev-parse origin/main)" "$MCA325_VENV" "$MCA325_TMP" "$MCA_TEST_CONTROLLER_IMAGE"

DISCIPLINE DE CONTEXTE ET DE FIABILITÉ (pour mener B + C + check_all au bout dans cette unique session) :
- Le lot A (ecb2fbcd) est acquis et vérifié : NE RELIS PAS bin/mca-init-day0-kiac_mca.sh, bin/platform_mca.sh, code/tests/test_plateforme.sh, comments.md ni supervision.md, et NE REJOUE PAS les tests du lot A avant bin/check_all.sh final (.claude/rules/checks-and-tests.md, règle du 15/11/2026).
- Lis d'abord AGENTS.md, PROJECT_RULES.md (§4, §7, §8, §9), .claude/rules/checks-and-tests.md, .claude/rules/docs-read-by-code.md, .claude/skills/commit-and-push/SKILL.md, .claude/skills/doc-check/SKILL.md et "$MCA325_TMP/issue.md".
- Procède EN LECTURE JUSTE-À-TEMPS : pour B, lis uniquement "$MCA325_TMP/design.md" (§2.B, §3, §5), "$MCA325_TMP/plan.md" (§0, §2) et "$MCA325_TMP/research.md" (§3.1) ; ne lis les sections du lot C ("$MCA325_TMP/design.md" §2.C–E et "$MCA325_TMP/plan.md" §3) ni deroule.py / test_console_deroule.py / test_console_fil.py QU'APRÈS le commit et le push du lot B.
- Sur les fichiers volumineux (ui/ecrans.py 2700 lignes, test_console_ui.py 4799 lignes, deroule.py 1388 lignes, test_console_deroule.py 1878 lignes, all-commands.md 869 lignes), lis par tranches ciblées (grep -n / sed -n) au lieu de charger tout le fichier en contexte.
- Utilise exclusivement grep (jamais rg, absent du PATH). Conserve `export PATH="/opt/homebrew/bin:/usr/local/bin:$PATH" PYTHONDONTWRITEBYTECODE=1 TMPDIR=/tmp` (et `export GIT_SSH_COMMAND='ssh -o BatchMode=yes -o HostName=127.0.0.1'` sur `MacStudio1` lors de chaque commande Git réseau) dans chaque sous-shell. Ne modifie jamais un fichier pendant qu'une commande de test est en train de le lire ou de l'exécuter.
- Pendant les preuves rouges avant correction, lance uniquement la nouvelle classe ou méthode de test ciblée (rapide et lisible) ; lance la suite complète du lot après implémentation, avant chaque commit. Consigne au fil de l'eau preuves rouges, durées exactes et verdicts dans .local/state/mca325-notes.txt (ignoré par git).

BARRIÈRE ANTI-CONFLIT ABSOLUE AVEC MCA-373 (exécutée en parallèle) :
- Ne modifie JAMAIS : code/mca/acceptance/gitops_lan.py (Transport.__init__ accepte déjà run=subprocess.run), code/tests/test_gitops_lan.py, code/mca/tools/diagnostic_helper.py, code/tests/test_gitops_yaml.py, docs/testing/strategy.md, ni aucun fichier sous issues/.
- Dans docs/manuals/commands/all-commands.md : ne touche JAMAIS la ligne 645 (§7, La suite YAML obligatoire / MCA_TEST_CONTROLLER_IMAGE), ni le nombre de lignes de l'index, ni les ancres.
- Dans code/mca/console/ui/ecrans.py : ne touche JAMAIS les méthodes internes de TestScreen réservées à MCA-373 (__init__, on_mount, _dom_intact, jouer, appeler, rafraichir_haut — repères de lignes 1093, 1116, 1184-1206, 1450 à la base) ; tes interventions dans TestScreen se limitent à on_unmount (vers 1126 : is_running + tolérance RefusNavigateur), lancer_quitter_apres_la_fin (vers 1630 : tolérance RefusNavigateur sans bloquer pop_screen), repondre_sortie (vers 1691 : préparation en deux phases dès le Oui de sortie d'application, en gardant le callback fin actif sans poser fermee trop tôt) et ouvrir_liens_plateformes (worker Test : référence stable à l’application, validité propre à l’écran transmise aux deux chemins d’ouverture). La limite antérieure à trois méthodes est remplacée par ces QUATRE méthodes. Voir la précision de reprise de design.md §2.B et plan.md §2.2 point 10 ; aucun changement des méthodes MCA-373.
- Dans code/tests/test_console_ui.py : n'insère RIEN dans ou juste autour de TestEcranTestQuestions (vers la ligne 2424) ; place tes nouvelles classes de tests tout à la fin du fichier.

1. ÉTAPE 1 — LOT B ("$MCA325_TMP/plan.md" §2, "$MCA325_TMP/design.md" §2.B, §3 et §5) :
   - Fichiers autorisés : code/mca/console/releve.py, plateforme.py, console.py, navigateurs.py, ui/app.py, ui/ecrans.py (hors méthodes MCA-373), code/tests/test_console_releve.py, test_console_plateforme.py, test_console_navigateurs.py, test_console_ui.py (en fin de fichier), docs/manuals/commands/all-commands.md (hors ligne 645) et docs/architecture/overview.md. execution.py, gitops_lan.py et api-textual.md restent strictement intacts ; aucun import subprocess dans ui/, aucun assouplissement de TestSources ni de BaseEcran.
   - Respecte intégralement les contrats établis :
     a) GroupeReleves POSIX dans releve.py : Popen(..., start_new_session=True, stdin=DEVNULL), deux tubes, mode UTF-8 errors="replace" pour lancer_script(argv, racine, delai) (signature publique à 3 arguments conservée + paramètres optionnels env/groupe sans casser les doublures à 3 arguments), verrou jamais tenu pendant communicate/wait, course création/fermeture protégée sans signaler un PID récolté, tuer tout le groupe à l'expiration même si le chef a déjà terminé mais qu'un descendant garde le tube, budget global partagé de 0,5 s maximum commun à tous les groupes et toutes les phases de fermeture (épuisement ou erreur de signalisation hors disparition normale = erreur visible, jamais masquée), sous-classe d'OSError après fermeture, code retour non nul pour un processus tué, événement d'arrêt réveillable.
     b) Cadence._attendre (releve.py:164-174) : appel direct à arret.wait(max(0.0, prochain - self.horloge())) lorsque self.dormir is time.sleep, self.horloge is time.monotonic et que arret expose wait ; boucle par pas de 0,25 s conservée intacte pour les horloges/sommeils factices.
     c) Adaptateur run de Transport(local, run=...) : respecte exactement stdin, capture_output, text, timeout, env (et cwd éventuel) sans `**_` silencieux, et conserve la sémantique text=True stricte de subprocess.run (UnicodeDecodeError restant une ValueError).
     d) Signatures optionnelles et câblage : session_lan(racine, peer=None, run=None), relever_entete_lan(racine, travail=False, lanceur=None, run=None), relever_gitops_lan(racine, peer=None, lanceur=None, run=None), choix_master_lan(racine, lanceur=None, run=None) ; injection du groupe dans les 4 relevés d'_ecran (releve_plateforme, releve_gitops, releve_gitops_lan, choix_master_lan) et dans _fabrique_effets_reels / _effets_reels (Releveur, ReleveurGouvernance, ReleveurGouvernanceLan, etat_plateforme, statut_gitops, et Effets.attendre réveillable sur l'écran).
     e) Gardes réseau 3.1 dans plateforme.py : _lien_lan_monte(adapter, racine, lanceur=None, run=None) (True si adapter sans dict platforms contenant adapter.local, ou si lanceur is None and run is not None, ou aucun préfixe IPv4 /24 distant distinct, ou ifconfig code != 0 ; sinon exécute ["ifconfig"] délai 2 s et teste la présence d'un inet local dans l'un des préfixes /24 distants) ; relever_entete_lan retourne immédiatement etat sans session_lan ni observe() si travail est vrai, si etat.get("erreur"), ou si gouvernance_autre a verdict == "SANS LIEN" ou (verdict == "SILENCIEUSE" et ssh is False), ou après session_lan si not _lien_lan_monte(...), et appelle observe() complet dans tous les autres cas (dont JOIGNABLE, ÉCART, SILENCIEUSE+ssh=True, ou local arrêté avec lien /24 monté) ; relever_gitops_lan et choix_master_lan lèvent ValueError("Lien direct absent : aucune adresse de ce Mac sur le réseau local des autres plateformes.") si not _lien_lan_monte(...).
     f) Séquence de sortie 1.1 en deux phases et navigateurs : préparation idempotente dans ConsoleApp (interdire les ouvertures sans attendre RLock, poser Deroule.fermeture, libérer questions, réveiller arrêts, fermer le groupe des lectures, sans poser fermee sur les écrans afin que fin puisse encore tourner) appelée dès le Oui de fermeture d'application dans Test/Exécution, dans ConsoleApp.exit(result=None, return_code=0, message=None) surchargé, dans on_unmount de Test/Exécution si not app.is_running avant fermeture des fenêtres, dans ConsoleApp.on_unmount et en filet dans le finally d'_ecran ; un Non ou un simple retour à l'accueil garde le groupe et le gestionnaire utilisables ; validité de demande d'écran revérifiée sous RLock pour éviter toute ouverture tardive ; ps de propriété et transport navigateur hors groupe fermé ; protection des 8 workers (dont ChoixMasterScreen et notification de liens de PresentationTestScreen) ; tolérance RefusNavigateur aux 4 sites de fermer() (dont lancer_quitter_apres_la_fin sans bloquer pop_screen, et remontée d'échec explicite au terminal à la sortie globale).
   - Commence par la revue du diff ecb2fbcd..0067dec : le WIP est une base partielle, pas une validation. Les mesures historiques sont rapportées plus haut et ne valent pas preuve sur HEAD. Ne rejoue pas les rouges historiques acquis ; ajoute la reproduction ciblée du worker Test encore défectueux sur le WIP, puis sa preuve verte, ainsi que les preuves manquantes du plan. Corrige les deux régressions de doubles connues sans assouplir BaseEcran/TestSources ni toucher les zones MCA-373. Termine tous les contrats de B et ses documents, consigne les durées sur le code final dans .local/state/mca325-notes.txt, puis vérifie :
       (cd code/tests && PYTHONDONTWRITEBYTECODE=1 python3 -m unittest test_console_releve test_console_plateforme test_console_navigateurs test_console_catalogue)
       (cd code/tests && PYTHONDONTWRITEBYTECODE=1 "$MCA325_PY" -m unittest test_console_ui)
       PYTHONDONTWRITEBYTECODE=1 python3 code/mca/tools/check_project_rules.py | grep -q CONFORMES
       git diff --check
   - Commite avec un sujet `MCA-325 : …` <= 72 caractères (vérifié par `wc -m`), signé de ton vrai nom et modèle, pousse aussitôt (`GIT_SSH_COMMAND='ssh -o BatchMode=yes -o HostName=127.0.0.1' git push origin mca-325-finitions-console` sur `MacStudio1`, hors bac à sable si requis), puis ENCHAÎNE IMMÉDIATEMENT l'Étape 2 dans cette même session.

2. ÉTAPE 2 — LOT C ("$MCA325_TMP/plan.md" §3, "$MCA325_TMP/design.md" §2.C, §2.D et §2.E) :
   - Lis maintenant "$MCA325_TMP/design.md" (§2.C, §2.D, §2.E) et "$MCA325_TMP/plan.md" (§3), ainsi que les zones ciblées de plateforme.py, deroule.py (_avertir_production et ses deux appels, _tableau_plateforme) et all-commands.md (§10/§11).
   - Fichiers autorisés : code/mca/console/plateforme.py, deroule.py, docs/manuals/commands/all-commands.md (hors ligne 645), code/tests/test_console_plateforme.py, test_console_deroule.py, test_console_fil.py, test_console_ui.py (en fin de fichier). Vocabulaire obligatoire : « le master », « le slave » (jamais « le maître » ni « la maître »).
   - Contrats à respecter :
     a) MCA-277 (plateforme.py) : activer "demarrer" lorsque services_arretes est vrai en pause, production et test ; ne conseiller Démarrer dans la bannière que si "demarrer" est effectivement actif ; adapter libellé et panneau au rétablissement des services d'un cluster allumé selon l'arrivée réelle de platform_mca.sh:586-616 (Pause après arrêt explicite, Production si mémorisée sans arrêt explicite, et depuis Test arrivée en Pause avec tempo rapide levé et test_coupe posé sans arrêt explicite ; services_arretes rendant deja_demarree faux). Ne modifier ni les transitions de plateforme, ni geste_visible, ni besoin_demarrage, ni la logique de priorité du curseur.
     b) MCA-278 (deroule.py et plateforme._tableau_plateforme) : appliquer la matrice complète de design.md §2.D dans les deux branches de Deroule (y compris avec mise_en_place_confirmee=True, dernier_etat == "production" après coupure et dernier_etat absent/null/inconnu après coupure ; pause/test après coupure sans question ; exclusion stricte de tous les scénarios releve="gouvernance" locaux et LAN ; refus sans aucune commande ni relevé ; code 5 en JSON à la première question sans réponse et émission/validation avec --repondre-oui) et annoncer dans _tableau_plateforme (seulement avec avec_remise=True) la suspension certaine ou possible (« La production peut être suspendue pendant le test (dernier état non relevé). »).
     c) MCA-279 (non-régressions de rendu et confidentialité) : vérifier avec valeurs synthétiques factices (`abc=`, `def==`, `=`) l'affichage intact sur PresentationTestScreen, l'accueil de TestScreen et RenduFil interactif, et l'absence totale de valeur privée dans deroule.log, records/*.json, sorties de session, JSON et fil redirigé (aucun faux échec rouge à fabriquer pour ces non-régressions).
     d) Manuel : aligner les descriptions d'accueil, de Démarrer pour services arrêtés et du lancement depuis coupure dans docs/manuals/commands/all-commands.md (§10/§11, hors ligne 645, ancres et index intacts).
   - Constate d'abord l'échec rouge préalable ciblé des nouveaux cas MCA-277 et MCA-278 avant modification du code de C, applique les correctifs et le manuel, puis vérifie :
       (cd code/tests && PYTHONDONTWRITEBYTECODE=1 python3 -m unittest test_console_plateforme test_console_deroule test_console_fil test_console_catalogue)
       (cd code/tests && PYTHONDONTWRITEBYTECODE=1 "$MCA325_PY" -m unittest test_console_ui)
       PYTHONDONTWRITEBYTECODE=1 python3 code/mca/tools/check_project_rules.py | grep -q CONFORMES
       git diff --check
   - Commite (`MCA-325 : …` <= 72 caractères) et pousse aussitôt sur mca-325-finitions-console (`GIT_SSH_COMMAND='ssh -o BatchMode=yes -o HostName=127.0.0.1'` sur `MacStudio1`, hors bac à sable si requis), puis ENCHAÎNE IMMÉDIATEMENT l'Étape 3.

3. ÉTAPE 3 — CONTRÔLE DE NON-COLLISION ET CONTRÔLE AUTOMATIQUE COMPLET FINAL ("$MCA325_TMP/plan.md" §4) :
   - Vérifie l'absence totale d'écriture sous issues/ et hors périmètre, les lignes touchées dans les fichiers partagés et la compatibilité de fusion sans écriture avec origin/main et origin/mca-373-portabilite-controles (`git fetch origin` avec `GIT_SSH_COMMAND` hors bac à sable si requis) :
       git fetch origin
       git diff --name-only origin/main...HEAD
       git diff -U0 origin/main...HEAD -- docs/manuals/commands/all-commands.md code/mca/console/ui/ecrans.py code/tests/test_console_ui.py
       git merge-tree --write-tree origin/main HEAD >/dev/null && echo "MERGE_MAIN_OK"
       if git show-ref --verify --quiet refs/remotes/origin/mca-373-portabilite-controles; then
         git merge-tree --write-tree origin/mca-373-portabilite-controles HEAD >/dev/null && echo "MERGE_MCA373_OK"
       fi
   - Lance UNE SEULE FOIS bin/check_all.sh sur l'arbre final poussé avec MCA_VENV_CONSOLE et MCA_TEST_CONTROLLER_IMAGE actifs (hors bac à sable si ton bac à sable bloque le démon XPC local `/opt/homebrew/bin/container` requis par `test_gitops_yaml.py`) :
       L=$(mktemp /tmp/check.XXXXXX)
       PYTHONDONTWRITEBYTECODE=1 bin/check_all.sh > "$L" 2>&1
       MCA325_RC=$?
       printf 'EXIT=%s LOG=%s\n' "$MCA325_RC" "$L"
       grep -E 'ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran |^OK|SAUTÉS|venv-console' "$L"
     Attendu : EXIT=0, TOUS LES CONTRÔLES SONT VERTS, tous les groupes Python OK et tests d'écran réellement exécutés (aucune mention « SAUTÉS »). Si un défaut imputable à tes changements apparaît, corrige-le proprement sur la branche, commite, pousse et revalide ; si un blocage externe hors périmètre survient ou si la réalité contredit le plan, arrête-toi sans improviser et consigne le constat exact.

Règles d'arrêt absolues :
- NE FUSIONNE RIEN DANS main, ne bascule pas sur main, ne modifie aucun fichier sous issues/, ne supprime aucune branche et n'utilise ni --force, ni reset --hard, ni stash, ni worktree.
- À la fin comme à tout arrêt (même partiel à la frontière entre B et C si un blocage imprévu survenait, ou en WIP non validé sur mca-325-finitions-console) : tout travail modifié est commité et poussé sur origin/mca-325-finitions-console ; vérifie que `git status --short` (hors .local/ ignoré) et `git log @{u}..` sont strictement vides, et nettoie le dossier temporaire `$MCA325_TMP`.
- Rends un compte rendu complet en français pour le superviseur : machine (`scutil --get LocalHostName`), SHA de base origin/main lu et SHA de chaque commit poussé (B et C, au-dessus du WIP 0067dec), preuves rouges préalables observées sur B et C, toutes les durées exactes mesurées en secondes pour la sortie < 1 s du processus Python (avec exécuteur asyncio et absence de survivants), commandes de vérification et résumé exact de bin/check_all.sh (incluant le nombre de tests et l'exécution effective des tests d'écran), liste de chaque fichier modifié et pourquoi, confirmations `MERGE_MAIN_OK` et `MERGE_MCA373_OK`, et confirmation que `git status --short` et `git log @{u}..` sont vides.
```

## Lots et état d'avancement

| Lot | Objet | État | Intervention humaine pendant le lot |
|---|---|---|---|
| A | Gardes locales, marqueur `ssh` de `governance_releve_lan` (3.1) et lecteur `=` ; `plan.md` §1 | **Validé et poussé** (`ecb2fbcd68753967532f813fc3ecf35ec3c35a08`, `MacStudio1`) | Aucune |
| B + C + Contrôle final | Relevés annulables, gardes réseau `plateforme.py` (3.1), sortie < 1 s (`plan.md` §2), états MCA-277, avertissement MCA-278, rendus MCA-279 (`plan.md` §3), `merge-tree` et `bin/check_all.sh` (`plan.md` §4.1–4.2) | **Validés, combinaison MCA-373 verte (`7fa6c829`)** | Aucune, banc synthétique |
| Clôture superviseur | Revue du diff final à trois points, suivi et cases sur `main`, proposition de la commande de fusion ; `plan.md` §4.3–4.4 | **Terminée ; fusion `46c893e6` poussée** | Accord utilisateur acquis le 16/11 à 23:53 |

## Prompts de secours par étape (uniquement si un imprévu interrompait la session groupée après le push du lot B)

### Secours — Lot C + contrôle complet final (si B est déjà poussé et validé)

```text
Tu es l'IA d'exécution de la fin d'MCA-325 (lot C : MCA-277, MCA-278, MCA-279 + contrôle complet final sur branche). Travaille seul au premier plan, sans sous-agent ni workflow. Signe de ton vrai nom et modèle.
Dossier exclusif : nouveau clone créé par l’Étape 0, branche mca-325-finitions-console ; lecture seule de .local/venv-console existant sur ce Mac avec PYTHONDONTWRITEBYTECODE=1 et TMPDIR=/tmp. Les accès Git vers origin (`forgejostudio:fire/mca.git` avec `GIT_SSH_COMMAND='ssh -o BatchMode=yes -o HostName=127.0.0.1'` sur MacStudio1) et l'appel à `/opt/homebrew/bin/container` lors du `bin/check_all.sh` final sont autorisés hors bac à sable.
Accord explicite de l'utilisateur (16/11/2026) : exécution de plan.md §3 et §4.1–4.2 sur mca-325-finitions-console, sans toucher issues/ ni fusionner vers main.

Exécute l'Étape 0 du prompt principal de supervision.md (vérification de l'arbre propre, git fetch/pull avec GIT_SSH_COMMAND, extraction de design.md et plan.md depuis origin/main, résolution de MCA325_PY avec contrôle des pins et de MCA_TEST_CONTROLLER_IMAGE), vérifie que les commits des lots A et B sont bien poussés sans rejouer les tests du lot A, puis exécute intégralement l'Étape 2 (Lot C) suivie de l'Étape 3 (merge-tree + bin/check_all.sh unique) du prompt principal. Rends la main avec SHA, preuves rouges/vertes de C, résumé complet de bin/check_all.sh, MERGE_MAIN_OK / MERGE_MCA373_OK et états Git vides.
```

## Clôture par le superviseur sur `main`

Après réception du compte rendu final (lots B et C poussés + `bin/check_all.sh` vert), le superviseur inspecte sur `origin/mca-325-finitions-console` (sans lire `/tmp/mca-325-exec`) tous les commits depuis `1b2c9297`, vérifie le diff complet `origin/main...origin/mca-325-finitions-console`, `git merge-tree --write-tree` avec `origin/main` et `origin/mca-373-portabilite-controles`, ainsi que les preuves et le verdict complet de `bin/check_all.sh` (avec tests d'écran exécutés), publie le suivi et coche sur `main` les cases d'« Attendu » acquises, garde l'issue dans `present/` et présente sans l'exécuter :

```bash
git switch main
git pull --ff-only
git merge --no-ff origin/mca-325-finitions-console
git push
```

Après accord explicite de fusion et fusion effective seulement : retirer `in progress`, compléter le suivi et pousser sur `main`, puis déplacer seul le dossier vers `past/` dans un commit de déplacement dédié.
