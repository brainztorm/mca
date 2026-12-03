# Plan d'MCA-361 : protéger les plateformes d'essai et remettre le contrôle complet en état

Ce plan dit quoi faire, lot par lot, sans laisser de choix à l'agent d'exécution ; les faits sont dans `research.md`, les raisons dans `design.md`, les prompts et les contrôles du superviseur dans `supervision.md`. Un plan n'est pas un feu vert : chaque lot attend l'accord explicite de l'utilisateur (`AGENTS.md`, règles n° 1 à 3). Ce qui est déjà décidé est au §0.8 et ne se repose pas.

## 0. Cadre commun

### 0.1 Dossiers et rôles

- **Exécution** : `/Users/fire/code/projects/arm/gitops-test-fast-1`, branche `mca-361-protections-banc`, et `/tmp`. Le second clone `/Users/fire/code/projects/arm/gitops-test-fast-2` n'est ouvert qu'à la clôture.
- **Supervision** : un clone neuf dans `/tmp`, jamais le dossier de l'exécuteur (`supervision.md` §1).
- **Machine** : aucune n'est imposée, et rien dans ce plan ne dépend de son nom : les plateformes d'essai passent d'un Mac à l'autre (décision de l'utilisateur, §0.8). Ce qui compte se constate : dossier, branche, commit, cache, reçu, trace. `scutil --get LocalHostName` nomme la machine dans les preuves, sans être comparé, et le contrôle de banc reçoit `--host "$(hostname -s)"`, qui note le nom sans rien exiger. L'exécution commence sur MacStudio1 (`MacStudioS`), où `forgejostudio` vise `localhost:2222` et où `origin` est local.
- **Plateformes** : `mca-fast-1` (master) et `mca-fast-2` (slave), arrêtées. Seul P10 démarre fast-1. Aucun lot ne démarre fast-2. D'autres clusters peuvent exister selon la machine : aucun lot n'y touche. L'état se lit par `kiac get clusters | grep -E '^mca-fast-[12] '` : deux lignes `0/2 stopped`.
- **Moteur `container`** : prérequis du contrôle complet depuis la fusion. Il reste démarré de P01 à la clôture, plateformes arrêtées, et s'arrête à la fin de la clôture.
- **Rosetta 2** : prérequis du builder de `container build`, donc du script 1. Sur toute machine, `arch -x86_64 /usr/bin/true ; echo EXIT=$?` doit rendre `EXIT=0` ; c'est le cas sur MacStudio1, relevé du 04/11/2026.
- **Exécuteur** : n'importe quel agent qui sait lancer une commande shell et écrire un fichier. Le plan ne suppose aucun outil particulier (§0.5).

### 0.2 Le contrôle complet (C8)

À lancer **tel quel**, détaché : c'est la recette du §0.5, sans la garde. Durée mesurée sur MacStudio2 : 23 min avant P03, environ 6 à 8 min après. Deux réglages sont dans la commande, pour qu'elle marche sur toute machine. La référence du contrôleur : `test_gitops_yaml` échoue sans elle dès que le magasin en porte plusieurs, ce qui dépend de la machine. Le plafond de quatre processus : sans lui, deux tests de la console ont dépassé leur délai pendant L07, alors qu'ils passent seuls en 1,5 s.

```bash
cd /Users/fire/code/projects/arm/gitops-test-fast-1
container system status >/dev/null 2>&1 || container system start
L=$(mktemp /tmp/check.XXXXXX); echo "LOG=$L"
python3 -c "import subprocess as s,sys; s.Popen(['/bin/bash','-c',sys.argv[1]],stdin=s.DEVNULL,stdout=open(sys.argv[2],'wb'),stderr=s.STDOUT,start_new_session=True)" 'env -u MCA_ETAT_FICHIER -u CLUSTER_NAME -u KUBE_CONTEXT -u MCA_MAC_HOSTS_FILE -u SKIP_LLM_PREFLIGHT -u OMLX_API_KEY_FILE -u MCA_PEER_NAME -u MCA_PEER_CONTEXT -u MCA_PEER_DIR -u MCA_PAS_A_PAS_DIR MCA_CHECK_PROCESSUS=4 MCA_TEST_CONTROLLER_IMAGE=docker.io/local/mca-controller:src-09976d22dc11c6fa bin/check_all.sh ; echo "FIN EXIT=$?"' "$L"
```

Noter le chemin affiché par `LOG=` : c'est le `JOURNAL` du suivi du §0.5. Une fois `FIN EXIT=` paru :

```bash
grep -aE "^FIN EXIT=|ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran " JOURNAL
```

Attendu : `FIN EXIT=0`, précédée de `TOUS LES CONTRÔLES SONT VERTS`, et deux totaux `Ran N tests`, chacun suivi de `OK` dans le journal. Le verdict est la ligne `FIN EXIT=`, pas le code du `grep`.

Échecs connus et conduite, sans rien changer d'autre :

- `MCA-288 : moteur indisponible` : le moteur est arrêté ; le démarrer et relancer.
- `MCA-288 : sélection locale controller ambiguë` : la variable manque à la commande ; la remettre telle qu'écrite ci-dessus et relancer.
- `KO  archive périmée` : le cache est périmé ; c'est un arrêt, sauf au début de P01.
- Tout autre échec : arrêt, constat au fil. Aucun test n'est assoupli.

### 0.3 Le contrôle des règles

Avant tout commit, documents compris :

```bash
python3 code/mca/tools/check_project_rules.py | grep -q CONFORMES && echo CONFORMES || echo NON-CONFORMES
git diff --check
```

Attendu : `CONFORMES`, puis rien. Un commit qui ne touche que `issues/` ou un document ordinaire ne joue aucun test de code (`AGENTS.md` §3). Seules exceptions, P01 et P11 : leur commit ne touche que `issues/`, mais C8 y est l'objet du lot (preuve du cache, preuve du candidat). Leur accord le demande, et déroge pour ces deux lots à `AGENTS.md` §3.

### 0.4 Prouver qu'un test échoue sans le code

Chaque nouveau test est prouvé en échec, sur une copie jetable, **avant** le commit. `BASE` est la tête de la branche au début du lot.

```bash
P=$(mktemp -d /tmp/mca361-preuve.XXXXXX)
git clone -q /Users/fire/code/projects/arm/gitops-test-fast-1 "$P/repo"
git -C "$P/repo" checkout -q "$BASE"
mkdir -p "$P/fakes"
for t in kubectl kiac container sudo crane helm open; do printf '#!/bin/bash\necho "INTERDIT $0 $*" >&2\nexit 99\n' > "$P/fakes/$t"; chmod +x "$P/fakes/$t"; done
```

Puis copier le test modifié au même chemin dans `$P/repo`, lancer ce test seul avec `PATH="$P/fakes:$PATH"`, et relever `EXIT=` et les lignes `KO` : l'ancien code doit le faire échouer. Les faux outils évitent que l'ancien script n'atteigne le vrai cluster (`.claude/rules/checks-and-tests.md`).

Un cas de garde est déjà vrai dans l'ancien code (un refus qui existait) : il se prouve par **mutation**. Dans la copie jetable, retirer la garde du nouveau code : le cas doit échouer. La fiche de chaque lot dit lesquels.

**Lots P02 et P04 à P08** : ces preuves sont outillées. Si `/tmp/mca361-proof-replay.py` est absent, le créer en copiant le bloc de `implementation-spec.md`, « Commande de rejeu autonome des preuves négatives ». Puis, à la racine du dossier, avec `BASE` réécrit en clair, le lot n'étant pas encore commité :

```bash
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P04 before
```

en remplaçant `P04` par le lot, puis chaque ligne du bloc du lot dans `implementation-spec.md`, « Autres commandes exactes de mutation ». Chaque ligne doit afficher un `EXIT=` non nul. `mutation absente` ou `preuve négative non discriminante` est un arrêt. Une ligne prend jusqu'à 20 s : les lancer par petits groupes, moins de 100 s par appel.

### 0.5 Traitements longs et pièges de cet environnement

**Traitement long** (script 1, C8, suite découpée de P03, commandes de plateforme de P10). Aucun outil particulier n'est exigé : ni délai réglable, ni outil de suivi, ni session longue. Il suffit de lancer une commande shell : le traitement part **détaché**, et sa fin se lit dans son journal, à la ligne `FIN EXIT=N`. Il part dans sa propre session, par `python3 -c … start_new_session=True` : certains outils tuent tout le groupe de processus à la fin de leur appel, et `nohup` n'en protège pas (script 1 de P01 et deux C8 de P02 coupés sous Codex). Essayé le 04/11/2026 sur MacStudio1 avec le vrai C8, en tuant le groupe comme le ferait l'outil : `nohup` coupé à 0 octet, session à part toujours vivante.

Lancer, une seule fois. `COMMANDE` et `JOURNAL` viennent de la fiche, et la fiche donne le plus souvent la ligne déjà écrite :

```bash
cd /Users/fire/code/projects/arm/gitops-test-fast-1
python3 -c "import subprocess as s,sys; s.Popen(['/bin/bash','-c',sys.argv[1]],stdin=s.DEVNULL,stdout=open(sys.argv[2],'wb'),stderr=s.STDOUT,start_new_session=True)" 'COMMANDE ; echo "FIN EXIT=$?"' JOURNAL
```

Avec la garde, pour le script 1 et toute commande de plateforme :

```bash
cd /Users/fire/code/projects/arm/gitops-test-fast-1
python3 -c "import subprocess as s,sys; s.Popen(['/bin/bash','-c',sys.argv[1]],stdin=s.DEVNULL,stdout=open(sys.argv[2],'wb'),stderr=s.STDOUT,start_new_session=True)" 'set -a; . .local/fast.env; set +a; [ "${CLUSTER_NAME%-[12]}" = mca-fast ] && COMMANDE ; echo "FIN EXIT=$?"' JOURNAL
```

Suivre, autant de fois qu'il faut ; chaque appel rend la main en moins de 100 s, sous le délai par défaut de tout outil :

```bash
cd /Users/fire/code/projects/arm/gitops-test-fast-1
for I in 1 2 3 4 5 6 7 8 9; do grep -a -m1 '^FIN EXIT=' JOURNAL && break; sleep 10; done
tail -1 JOURNAL | cut -c1-120
pgrep -fl 'check_al[l]\.sh|offline_images_downloa[d]|mca-init-day[0]|platform_mc[a]' | cut -c1-80
```

- Tant que `FIN EXIT=` n'est pas dans le journal, le traitement n'est pas fini : rester dans la session et relancer le suivi. On ne rend pas la main pendant un traitement, et on ne lance rien d'autre à sa place.
- Un outil qui sait attendre seul (exécution de fond, surveillance) peut attendre cette même ligne : la commande et le journal ne changent pas.
- Aucune ligne `FIN EXIT=` et plus aucun processus listé : le traitement a été coupé. Pour le script 1 ou C8, qui se rejouent sans risque, relancer **une seule fois** la même commande, journal suffixé `-2`. Une seconde coupure du script 1 ou de C8 n'arrête pas encore le lot : dernier essai, même commande sans `python3 -c`, au premier plan, dans une session de l'outil qui reste ouverte jusqu'à `FIN EXIT=`. Si l'outil ne le permet pas, ou si cet essai est coupé, c'est un arrêt. Une coupure pendant P10 est un arrêt. Un journal vide et aucun processus juste après le lancement ne sont pas une coupure, à aucun lot, P10 compris : rien n'a commencé, on relance une fois la même commande, journal suffixé `-2`. C'est arrivé au script 1 de P01 sous Codex, cause inconnue.
- `FIN EXIT=1` sans aucune autre ligne au journal : la garde a refusé, `.local/fast.env` ne désigne pas une plateforme d'essai. C'est un arrêt.

**Pièges** :

- L'outil shell de l'agent est **zsh** : pas de `PIPESTATUS`, pas de découpage des mots dans une variable. Relever un code par `R=$?` juste après la commande, redirection dans un fichier.
- `#!/bin/bash` est **bash 3.2** sur ce Mac : pas de `;;&`, de `mapfile`, de `declare -A`.
- Sous zsh, `$VAR:x` applique un modificateur à la variable : `"$BASE:code/…"` devient `<sha>ode/…`. Écrire `"${BASE}:code/…"`. Une chaîne de `=` en tête de mot, comme `echo =====`, y est aussi une erreur.
- Un `cd` ne persiste pas d'un appel à l'autre. Une lecture après un `cd "$(…)"` peut être refusée par la protection de la session : écrire le chemin en clair.
- Une variable ne persiste pas non plus : `BASE`, `C` et `CANDIDAT` se réécrivent dans chaque appel, à partir du SHA noté dans les relevés du lot (§0.7).
- Un bloc de code placé dans une liste porte l'indentation de la liste : elle ne fait pas partie de la commande.
- `/tmp` se vide au redémarrage du Mac : le résultat va au fil, le journal utile à une reprise va dans `.local/state/`.
- Une commande courte de plateforme s'écrit avec la même garde (`MCA-310`, `plan.md` §0.6, point 10) :

  ```bash
  cd /Users/fire/code/projects/arm/gitops-test-fast-1 && set -a && . .local/fast.env && set +a && [ "${CLUSTER_NAME%-[12]}" = mca-fast ] && <commande>
  ```

  Les tests et C8 se lancent au contraire **sans** ces variables (§0.2).

### 0.6 Interdits communs

Aucun sous-agent ni workflow. Aucune fusion, sauf les fusions explicitement autorisées dans P12 et la clôture. Aucune suppression, aucun `git stash`, `reset --hard`, `--force`. Aucun secret lu : présence seulement, par `test -s`. Aucun `--reinstall-infra-repo`, `RECREATE_CLUSTER`, `--destroy`, `bin/reset_mca.sh platform|all`. **Aucun `DELETE` d'un enregistrement Woodpecker à la main, ni dans un nouveau code** : le seul appel qui reste est celui qui existe déjà dans `demo_app_a_neuf`. Ne pas modifier le cache hors de P01 et de la clôture. Si la réalité contredit le plan : arrêt, constat au fil, question au format de la skill `user-arbitration`, commit et push du constat.

### 0.7 Le fil et la fin d'un lot

**Le fil s'écrit une seule fois**, à la fin du lot ou à l'arrêt (décision de l'utilisateur, « 3.1 validé », 04/11/2026, étendue ici à tous les lots). Pendant le lot, les relevés (commande → résultat, durées, SHA) vont dans `.local/state/mca361-<lot>-notes.txt`, ignoré par git : le dépôt reste propre pour les contrôles `git status --short` et pour le contrôle de banc.

Fin d'un lot, dans cet ordre : C8 vert ; entrée au fil, et case d'« Attendu » si la fiche le dit ; §0.3 ; **un seul commit de lot**, code, documents, fil et case ensemble ; push ; `git status --short` et `git log @{u}..` vides. Écrire le fil après C8 ne demande pas un nouveau C8 (`AGENTS.md` §3). P08, P10 et P11 ont leur ordre propre, dans leur fiche.

Une entrée : titre `## <date> — <nom réel de l'agent> (<modèle réel>, exécution)`, où `<date>` est la sortie de `date '+%Y-%m-%d %H:%M'`, jamais estimée ; un paragraphe par ligne ; machine (`scutil --get LocalHostName`), cluster, commit, commande → résultat. Un fichier de l'issue s'y cite par son seul nom, `p02.patch`, jamais par un chemin `issues/…` : le contrôle des règles le refuserait.

### 0.8 Ce qui est décidé, et ce qui n'est pas un arrêt

Décisions de l'utilisateur, à ne pas reposer :

- **Usage exclusif du dossier** (option 1.1, 04/11/2026) : en donnant le prompt, l'utilisateur confie le dossier à l'exécuteur. Le seul contrôle est celui du prompt : `git status --short` vide, et aucun traitement lourd listé par `pgrep`.
- **Entrées du fil groupées** (option 3.1, 04/11/2026) : §0.7.
- **Rosetta 2** (option 4.1, 04/11/2026) : tranchée pour MacStudio2 ; présente sur MacStudio1, §0.1.
- **Lots restants** (option 8.1, 04/11/2026, `design.md` §15) : P04 à P08 enchaînés, P09 en parallèle, rejeu du superviseur une seule fois à la fin de P08. Réponse de l'utilisateur : « ok 8.1 ».
- **Reprise de P08** (question 9, 04/11/2026, `design.md` §16) : réponse de l'utilisateur : « Regarde le problème en P08 et trouve une solution. » Deux scripts à l'index avant C8, fiche P08 ; patchs et tests inchangés. P08 repart par son propre prompt, pas par la chaîne.
- **Machine d'exécution** (option 6.1, 04/11/2026) : MacStudio1, `design.md` §14. Réponse de l'utilisateur : « Sur celle ou tu es : MacStudio1 (MacStudioS) », puis : « Donc oui ça va évoluer ces deux plates-formes de test tout simplement donc là les corrections elles doivent prendre ça en compte et elles doit certainement pas dépendre de ça ! » Aucun contrôle ne compare donc le nom de la machine.
- **Traitements longs** : la question 5 du fil est sans objet, le §0.5 ne demande aucun outil particulier.

Ne sont pas des arrêts, et ne se demandent pas :

- d'autres sessions d'agents dont ce dossier est le répertoire courant : ni `ps` ni `lsof` ne sont à consulter, cette présence ne prouve aucune activité ;
- un refus du bac à sable de l'outil sur une commande du plan (`git fetch`, `container`, réseau, écriture dans `.git`) : redemander la même commande avec la permission nécessaire. Le script 1 et C8 ont besoin du moteur et du réseau : ils se lancent hors du bac à sable. Seule une permission refusée est un arrêt ;
- un outil sans réglage de délai ni suivi : §0.5 ;
- un exécuteur qui n'est pas le modèle attendu : il signe de son vrai nom ;
- une heure plus ancienne que celle de la dernière entrée du fil : l'entrée s'ajoute quand même à la fin, rien ne se réécrit.

## 1. Les lots

Un lot à la fois, accepté par le superviseur avant le suivant, sauf deux aménagements (décision 8.1, §0.8). P04 à P08 s'enchaînent dans une seule session : dans cette chaîne, « P0n accepté » veut dire que ce lot est commité et poussé, C8 vert ; le superviseur contrôle tout à la fin de P08. P09 peut partir à tout moment, en parallèle des autres lots.

| Lot | Objet | Cas d'« Attendu » | Plateforme |
|---|---|---|---|
| P01 | Cache : `repair-node` reconstruite, premier C8 vert dans fast-1 | cache | non |
| P02 | Un échec se voit dès qu'il survient | échec visible | non |
| P03 | `test_gitops_prepare.sh` découpé en parties parallèles | durée | non |
| P04 | La remise à zéro confirme Woodpecker avant Forgejo | suppression de demo-app | non |
| P05 | Un orphelin actif est rattaché sans suppression | `activate_woodpecker_repo` | non |
| P06 | `--verify` contrôle webhook et rattachement | `--verify` | non |
| P07 | `--adopt-platform` sort de l'impasse de démarrage | plateforme sans reçu | non |
| P08 | Contrôle de banc en lecture seule | contrôle de banc | non |
| P09 | Règle sur les preuves, sur `main` | règle | non |
| P10 | Preuve réelle sur fast-1 | preuves de P06 à P08 | **fast-1** |
| P11 | L07.1 sur le candidat gelé | L07.1, `check_all` vert | non |
| P12 | Fusion dans `mca-354-recette-et-doc-gitops`, **dernier lot, à part** | fusion | non |

Après P12, une clôture sans code range l'issue et aligne le banc pour L08 (fiche « Clôture »).

## P01 — Cache : `repair-node` reconstruite, premier C8 vert

- **Entrée** : la fusion est sur la branche. Le prompt pose lui-même la branche : `git switch mca-361-protections-banc` la crée si elle manque et ne change rien sinon, quelle que soit la branche de départ ; essayé le 04/11/2026 depuis `mca-354-recette-et-doc-gitops`, deux fois de suite. `df -h /System/Volumes/Data` donne au moins 100 Go libres. Rosetta 2 : `arch -x86_64 /usr/bin/true ; echo EXIT=$?` rend `EXIT=0`. Sinon arrêt : le builder ne démarrerait pas, et c'est à l'utilisateur de lancer `softwareupdate --install-rosetta --agree-to-license`.
- **Fichiers** : `.local/offline-images/` (ignoré par git) ; `issue.md`, `comments.md`. Aucun fichier de code.
- **Déjà essayé** : ce chemin a été joué de bout en bout le 04/11/2026 sur MacStudio2, sur une copie du cache, avec la recette du §0.5 (`implementation-spec.md`, « Répétition générale »). Le vrai cache n'a pas été touché : P01 reste à jouer ici. Sur MacStudio1, le même chemin a été rejoué le 04/11/2026, sur une copie du cache : script 1 `FIN EXIT=0` en 100 s, `[Build]` de `repair-node`, test du cache `EXIT=0`, puis C8 de la chaîne P02 à P08 `FIN EXIT=0` en 346 s.
- **Travail** :
  1. Constater l'état : `bash code/tests/test_download_script_helpers.sh > /tmp/mca361-p01-avant.log 2>&1 ; echo EXIT=$?`. Attendu : `EXIT=1`, une seule ligne `KO  archive périmée`, pour `docker.io/local/mca-repair-node:src-bc8607e4cf8b3132`. C'est l'état relevé le 04/11 sur une copie de ce cache, avec 2 lignes `ok  archive à jour`.
  2. Démarrer le moteur si besoin, puis lancer le script 1 **sans option**, détaché, avec sa garde (§0.5). Environ une minute à l'essai sur MacStudio2 ; jusqu'à 30 min si le cache de construction a été perdu.

     ```bash
     cd /Users/fire/code/projects/arm/gitops-test-fast-1
     container system status >/dev/null 2>&1 || container system start
     python3 -c "import subprocess as s,sys; s.Popen(['/bin/bash','-c',sys.argv[1]],stdin=s.DEVNULL,stdout=open(sys.argv[2],'wb'),stderr=s.STDOUT,start_new_session=True)" 'set -a; . .local/fast.env; set +a; [ "${CLUSTER_NAME%-[12]}" = mca-fast ] && bin/offline_images_download_script_kiac_mca.sh ; echo "FIN EXIT=$?"' .local/state/mca361-p01-cache.log
     ```

     Suivre selon le §0.5, `JOURNAL` valant `.local/state/mca361-p01-cache.log`, jusqu'à `FIN EXIT=0`.
  3. Relire : `grep -aE '\[(Build|Skip)\] docker.io/local/mca-repair-node|archive d.une ancienne version retirée|=== CACHE PRÊT ===|^FIN EXIT=' .local/state/mca361-p01-cache.log`. Attendu, quatre lignes : `[Build] docker.io/local/mca-repair-node:src-bc8607e4cf8b3132`, ou `[Skip]` après une relance ; `archive d'une ancienne version retirée : docker.io_local_mca-repair-node_src-5cb816044d6215a7.tar` ; `=== CACHE PRÊT ===` ; `FIN EXIT=0`. Le retrait de cette archive est un effet voulu du script : l'accord du lot le couvre, l'image reste dans le magasin et sur les nœuds.
  4. `git status --short` : aucune ligne, le fil n'étant pas encore écrit (§0.7). Un fichier de `code/images/locks/` modifié est un arrêt.
  5. Vérifier : `bash code/tests/test_download_script_helpers.sh > /tmp/mca361-p01-apres.log 2>&1 ; echo EXIT=$?` rend `EXIT=0`, et `grep -c 'ok  archive à jour' /tmp/mca361-p01-apres.log` rend `3` ; `(cd .local/offline-images && shasum -a 256 -c SHA256SUMS > /tmp/mca361-p01-sums.log 2>&1 ; echo EXIT=$?)` rend `EXIT=0`.
  6. Lancer C8 (§0.2), **dans fast-1**. C'est le premier contrôle complet vert de l'arbre fusionné avec son cache réel. 23 min.
  7. Fil (§0.7) : machine, cluster aucun, commit, durée du script 1, ancienne et nouvelle référence, résultat de C8. Cocher le cas du cache. §0.3, puis commit `MCA-361 : cache à niveau, repair-node src-bc8607e4cf8b3132`, push.
- **Arrêts propres au lot** : `FIN EXIT=` différent de 0 au script 1 ou à C8, `Rosetta is not installed` au journal, image exigée absente de la liste (dérive), échec réseau, journal sans `=== CACHE PRÊT ===`. Ne jamais relancer avec `STRICT_DRIFT=0`.
- **Sortie** : C8 `FIN EXIT=0` dans fast-1. Le cache vaut pour tout MCA-361, aucun lot suivant ne touchant aux sources d'une image.

## P02 — Un échec se voit dès qu'il survient

- **Entrée** : P01 accepté.
- **Fichiers** : `code/mca/tools/lancer_controles.py`, `code/tests/test_lancer_controles.py`, `docs/testing/strategy.md`, `docs/manuals/commands/all-commands.md`.
- **Référence** : `implementation-spec.md`, section P02. `p02.patch` porte le code et les tests, `p02-docs.patch` les documents.
- **Application**, à la racine du dossier d'exécution, après les prérequis du lot, code et documents ensemble :

  ```bash
  git apply --check issues/present/0361/p02.patch issues/present/0361/p02-docs.patch && git apply issues/present/0361/p02.patch issues/present/0361/p02-docs.patch
  ```

  Un refus de `git apply --check` arrête le lot : noter le constat, sans résolution manuelle ni application partielle. Puis `git apply --reverse --check issues/present/0361/p02.patch` : `EXIT=0`. Les textes de `p02-docs.patch` sont définitifs : rien à rédiger, rien d'autre à chercher dans `docs/`.
- **Preuves**, dans l'ordre :
  1. `PYTHONPATH=code/tests python3 -m unittest test_lancer_controles > /tmp/mca361-p02-suite.log 2>&1 ; echo EXIT=$?` : `EXIT=0`, `Ran 47 tests`.
  2. Lignes `P02 before` et mutation du §0.4.
  3. L'incident rejoué, ci-dessous : le contrôle du cache échoue en 2 s, et cela doit se voir en moins d'une minute.
  4. C8.
- **Sortie** : un commit, `MCA-361 : un échec du contrôle complet se voit aussitôt`, case cochée.

**L'incident rejoué**, avant le commit, dans une copie jetable portant le lot et la carte des durées : sans elle, le contrôle court partirait en dernier. Le faux échec s'ajoute **en tête** du vrai test, sans le remplacer : `test_carte_des_tests` vérifie que ce test dépend toujours du script 1, et le remplacer le ferait échouer à sa place.

```bash
cd /Users/fire/code/projects/arm/gitops-test-fast-1
Q=$(mktemp -d /tmp/mca361-p02.XXXXXX)
git clone -q /Users/fire/code/projects/arm/gitops-test-fast-1 "$Q/repo"
git diff HEAD > "$Q/lot.diff"
git -C "$Q/repo" apply "$Q/lot.diff"
mkdir -p "$Q/repo/.local/test-tmp"
cp .local/test-tmp/carte-des-tests.json "$Q/repo/.local/test-tmp/"
T="$Q/repo/code/tests/test_download_script_helpers.sh"
{ printf '#!/bin/bash\necho faux-echec-du-cache\nexit 1\n'; cat "$T"; } > "$Q/faux-test.sh"
cat "$Q/faux-test.sh" > "$T"
cat > "$Q/essai.sh" <<'ESSAI'
#!/bin/bash
cd "$1/repo" || exit 2
env -u MCA_ETAT_FICHIER -u CLUSTER_NAME -u KUBE_CONTEXT MCA_CHECK_PROCESSUS=4 MCA_TEST_CONTROLLER_IMAGE=docker.io/local/mca-controller:src-09976d22dc11c6fa bin/check_all.sh > "$1/journal" 2>&1 &
PID=$!
for I in $(seq 1 60); do
    if grep -q 'ÉCHEC IMMÉDIAT.*test_download_script_helpers' "$1/journal"; then echo "VU APRÈS ${I} s"; kill -TERM "$PID"; wait "$PID"; exit 0; fi
    sleep 1
done
echo "PAS VU EN 60 s"; kill -TERM "$PID"; wait "$PID"; exit 1
ESSAI
bash "$Q/essai.sh" "$Q" ; echo EXIT=$?
grep -E 'ÉCHEC IMMÉDIAT|INTERROMPU' "$Q/journal"
```

Attendu : `VU APRÈS N s` avec N inférieur à 60, `EXIT=0`, une ligne `ÉCHEC IMMÉDIAT` qui nomme `test_download_script_helpers.sh`, puis `INTERROMPU`. La copie n'ayant pas de venv, les tests d'écran y sont sautés : sans effet ici. Le moteur étant démarré, toute autre ligne `ÉCHEC IMMÉDIAT` est un arrêt.

## P03 — `test_gitops_prepare.sh` découpé en parties parallèles

- **Entrée** : P02 accepté.
- **Fichiers** : `code/tests/test_gitops_prepare.sh`, nouveau `code/tests/test_gitops_prepare_parts.py`, `bin/check_all.sh` (`MODULES_PYTHON` seulement), `docs/testing/strategy.md`, `docs/architecture/inventory.md`, `docs/manuals/commands/all-commands.md`.
- **Principe** : aucune ligne de test ne bouge, aucune n'est modifiée. Le script reçoit un bloc de tête, un `if`/`fi` autour du premier programme, une ligne de lancement changée pour le second, et 12 marques `#@parts:` en commentaire. Sans argument, il se relance une fois par partie, en parallèle. Essayé sur une copie jetable : 238,68 s au lieu de 1 267,85 s, neuf parties vertes, 109 scénarios identiques (`research.md` §7).
- **Référence** : `implementation-spec.md`, section P03. `p03.patch` porte le script et le module, `p03-docs.patch` `bin/check_all.sh` et les documents.
- **Application**, à la racine du dossier d'exécution, après les prérequis du lot, code et documents ensemble :

  ```bash
  git apply --check issues/present/0361/p03.patch issues/present/0361/p03-docs.patch && git apply issues/present/0361/p03.patch issues/present/0361/p03-docs.patch
  ```

  Un refus de `git apply --check` arrête le lot : noter le constat, sans résolution manuelle ni application partielle. Puis `git apply --reverse --check issues/present/0361/p03.patch` : `EXIT=0`. Les textes de `p03-docs.patch` sont définitifs : rien à rédiger, rien d'autre à chercher dans `docs/`.
- **Preuves**, dans l'ordre, `BASE` réécrit en clair :
  1. Corps inchangé : aucune ligne `<` sauf `python3 - <<'PY'`, celle du second programme.

     ```bash
     git show "${BASE}:code/tests/test_gitops_prepare.sh" > /tmp/mca361-p03-avant.sh
     grep -v '^ *#@parts: ' code/tests/test_gitops_prepare.sh > /tmp/mca361-p03-apres.sh
     diff /tmp/mca361-p03-avant.sh /tmp/mca361-p03-apres.sh > /tmp/mca361-p03.diff ; grep '^<' /tmp/mca361-p03.diff
     ```

  2. La suite entière, détachée, 4 à 6 min (§0.5). Puis `grep -aE '^real|^PARTIE|^TOUTES|^FIN EXIT=' .local/state/mca361-p03-suite.log`. Attendu : neuf lignes `PARTIE … : OK`, `TOUTES LES PARTIES DE GITOPS PREPARE RÉUSSISSENT`, `real` sous 300 sur la machine au repos, `FIN EXIT=0`.

     ```bash
     cd /Users/fire/code/projects/arm/gitops-test-fast-1
     python3 -c "import subprocess as s,sys; s.Popen(['/bin/bash','-c',sys.argv[1]],stdin=s.DEVNULL,stdout=open(sys.argv[2],'wb'),stderr=s.STDOUT,start_new_session=True)" '/usr/bin/time -p env -u CLUSTER_NAME -u KUBE_CONTEXT bash code/tests/test_gitops_prepare.sh ; echo "FIN EXIT=$?"' .local/state/mca361-p03-suite.log
     ```

  3. Mêmes scénarios, sur ce journal. Attendu : `EXIT=0`, 109 lignes des deux côtés.

     ```bash
     grep -aE '^SCÉNARIO|^  faute ' .local/state/mca361-p03-suite.log | LC_ALL=C sort > /tmp/mca361-p03-apres.txt
     sed -E 's/^ *[0-9.]+  //' issues/present/0361/prepare-scenarios-baseline.txt | grep -E '^SCÉNARIO|^  faute ' | LC_ALL=C sort > /tmp/mca361-p03-reference.txt
     diff /tmp/mca361-p03-reference.txt /tmp/mca361-p03-apres.txt ; echo EXIT=$?
     wc -l /tmp/mca361-p03-reference.txt /tmp/mca361-p03-apres.txt
     ```

  4. Le module échoue sur l'ancien script, puis la mutation d'une assertion. Attendu : `EXIT=1` et `FAILED (failures=3)`, puis `EXIT=1` et `FAILED (failures=1)`. `test_aucune_assertion_perdue` passe sur l'ancien script : c'est pourquoi il a sa mutation.

     ```bash
     cd /Users/fire/code/projects/arm/gitops-test-fast-1
     P=$(mktemp -d /tmp/mca361-p03-preuve.XXXXXX)
     git clone -q /Users/fire/code/projects/arm/gitops-test-fast-1 "$P/repo"
     cp code/tests/test_gitops_prepare_parts.py "$P/repo/code/tests/"
     (cd "$P/repo" && PYTHONPATH=code/tests python3 -m unittest test_gitops_prepare_parts > "$P/avant.log" 2>&1 ; echo EXIT=$?)
     grep -E '^FAILED|^OK' "$P/avant.log"
     cp code/tests/test_gitops_prepare.sh "$P/repo/code/tests/test_gitops_prepare.sh"
     python3 -c "import sys; p=sys.argv[1]; t=open(p).read(); n=t.replace('    assert ','    pass  # ',1); assert n!=t; open(p,'w').write(n)" "$P/repo/code/tests/test_gitops_prepare.sh"
     (cd "$P/repo" && PYTHONPATH=code/tests python3 -m unittest test_gitops_prepare_parts.PartiesTests.test_aucune_assertion_perdue > "$P/mut.log" 2>&1 ; echo EXIT=$?)
     grep -E '^FAILED|^OK' "$P/mut.log"
     ```

  5. Une partie en échec fait échouer la suite, dans cette même copie, détachée, 4 à 6 min. `P` y est écrit en clair. Attendu : `FIN EXIT=1`, `PARTIE final-preuves : ÉCHEC`.

     ```bash
     cd /Users/fire/code/projects/arm/gitops-test-fast-1
     cp code/tests/test_gitops_prepare.sh <P>/repo/code/tests/test_gitops_prepare.sh
     python3 -c "import sys; p=sys.argv[1]; m='        #@parts: final-preuves\n'; t=open(p).read(); assert t.count(m)==1; open(p,'w').write(t.replace(m,m+'        assert False\n'))" <P>/repo/code/tests/test_gitops_prepare.sh
     cd <P>/repo && python3 -c "import subprocess as s,sys; s.Popen(['/bin/bash','-c',sys.argv[1]],stdin=s.DEVNULL,stdout=open(sys.argv[2],'wb'),stderr=s.STDOUT,start_new_session=True)" 'env -u CLUSTER_NAME -u KUBE_CONTEXT bash code/tests/test_gitops_prepare.sh ; echo "FIN EXIT=$?"' <P>/partie.log
     ```

     Puis `grep -aE '^PARTIE final-preuves|^FIN EXIT=' <P>/partie.log`.
  6. `bash code/tests/test_gitops_prepare.sh --part inconnue > /dev/null 2>&1 ; echo EXIT=$?` : `EXIT=2`.
  7. C8.
- **Sortie** : un commit, `MCA-361 : test_gitops_prepare en parties parallèles`, case cochée ; C8 limité ensuite par les autres suites, environ 6 à 8 min avec quatre processus.

## P04 — La remise à zéro confirme Woodpecker avant Forgejo

- **Entrée** : P03 accepté.
- **Fichiers** : `bin/acceptance_mca.sh`, `code/tests/test_recette_helpers.sh`, `docs/testing/strategy.md`, `docs/manuals/commands/all-commands.md`.
- **Référence** : `implementation-spec.md`, section P04. `p04.patch` porte le code et les tests, `p04-docs.patch` les documents.
- **Application**, à la racine du dossier d'exécution, après les prérequis du lot, code et documents ensemble :

  ```bash
  git apply --check issues/present/0361/p04.patch issues/present/0361/p04-docs.patch && git apply issues/present/0361/p04.patch issues/present/0361/p04-docs.patch
  ```

  Un refus de `git apply --check` arrête le lot : noter le constat, sans résolution manuelle ni application partielle. Puis `git apply --reverse --check issues/present/0361/p04.patch` : `EXIT=0`. Les textes de `p04-docs.patch` sont définitifs : rien à rédiger, rien d'autre à chercher dans `docs/`.
- **Preuves**, dans l'ordre :
  1. `bash -n bin/acceptance_mca.sh` puis `bash -n code/tests/test_recette_helpers.sh` ; `shellcheck --rcfile=.shellcheckrc bin/acceptance_mca.sh code/tests/test_recette_helpers.sh` : `EXIT=0`, sortie vide.
  2. `bash code/tests/test_recette_helpers.sh > /tmp/mca361-p04-suite.log 2>&1 ; echo EXIT=$?` : `EXIT=0`, sept lignes `ok  MCA-361 P04`, dernière ligne `LES TESTS DU KIT DE RECETTE RÉUSSISSENT`.
  3. Lignes `P04 before` et mutations du §0.4 : les sept cas `KO` sur `BASE`.
  4. C8.
- **Sortie** : un commit, `MCA-361 : la remise à zéro confirme Woodpecker avant Forgejo`, case cochée.

## P05 — Un orphelin actif est rattaché sans suppression

- **Entrée** : P04 accepté.
- **Fichiers** : `bin/mca-init-day0-kiac_mca.sh`, `code/tests/test_day0_generation.sh`, `docs/testing/strategy.md`, `docs/manuals/administrator/projects.md`.
- **Référence** : `implementation-spec.md`, section P05. `p05.patch` porte le code et les tests, `p05-docs.patch` les documents.
- **Application**, à la racine du dossier d'exécution, après les prérequis du lot, code et documents ensemble :

  ```bash
  git apply --check issues/present/0361/p05.patch issues/present/0361/p05-docs.patch && git apply issues/present/0361/p05.patch issues/present/0361/p05-docs.patch
  ```

  Un refus de `git apply --check` arrête le lot : noter le constat, sans résolution manuelle ni application partielle. Puis `git apply --reverse --check issues/present/0361/p05.patch` : `EXIT=0`. Les textes de `p05-docs.patch` sont définitifs : rien à rédiger, rien d'autre à chercher dans `docs/`.
- **Non-régression** : `awr_run '{"id":4,"active":true}'` reste « rien touché », et `reinstall_wp_essai` de `test_governance_verify.sh` reste vert : l'absence du champ est un cas « rien à faire ».
- **Preuves**, dans l'ordre :
  1. `bash -n bin/mca-init-day0-kiac_mca.sh` puis `bash -n code/tests/test_day0_generation.sh` ; `shellcheck --rcfile=.shellcheckrc bin/mca-init-day0-kiac_mca.sh code/tests/test_day0_generation.sh` : `EXIT=0`, sortie vide.
  2. `bash code/tests/test_day0_generation.sh > /tmp/mca361-p05-suite.log 2>&1 ; echo EXIT=$?` : `EXIT=0`, six lignes `ok  MCA-361 P05`. `bash code/tests/test_governance_verify.sh > /tmp/mca361-p05-gouv.log 2>&1 ; echo EXIT=$?` : `EXIT=0`.
  3. Lignes `P05 before` et mutations du §0.4 : les six cas `KO` sur `BASE`.
  4. C8.
- **Sortie** : un commit, `MCA-361 : rattacher un enregistrement Woodpecker orphelin`, case cochée.

## P06 — `--verify` contrôle webhook et rattachement

- **Entrée** : P05 accepté.
- **Fichiers** : `bin/mca-init-day0-kiac_mca.sh`, `code/tests/test_day0_generation.sh`, `docs/manuals/commands/all-commands.md`, `docs/manuals/administrator/verification.md`, `docs/testing/strategy.md`.
- **Référence** : `implementation-spec.md`, section P06. `p06.patch` porte le code et les tests, `p06-docs.patch` les documents.
- **Application**, à la racine du dossier d'exécution, après les prérequis du lot, code et documents ensemble :

  ```bash
  git apply --check issues/present/0361/p06.patch issues/present/0361/p06-docs.patch && git apply issues/present/0361/p06.patch issues/present/0361/p06-docs.patch
  ```

  Un refus de `git apply --check` arrête le lot : noter le constat, sans résolution manuelle ni application partielle. Puis `git apply --reverse --check issues/present/0361/p06.patch` : `EXIT=0`. Les textes de `p06-docs.patch` sont définitifs : rien à rédiger, rien d'autre à chercher dans `docs/`.
- **Preuves**, dans l'ordre :
  1. `bash -n bin/mca-init-day0-kiac_mca.sh` puis `bash -n code/tests/test_day0_generation.sh` ; `shellcheck --rcfile=.shellcheckrc bin/mca-init-day0-kiac_mca.sh code/tests/test_day0_generation.sh` : `EXIT=0`, sortie vide.
  2. `bash code/tests/test_day0_generation.sh > /tmp/mca361-p06-suite.log 2>&1 ; echo EXIT=$?` : `EXIT=0`, huit lignes `ok  MCA-361 P06`.
  3. Lignes `P06 before` et mutations du §0.4 : la fonction n'existe pas dans l'ancien Day-0, les huit cas sont `KO`.
  4. C8.
- **Sortie** : un commit, `MCA-361 : --verify contrôle webhook et rattachement Woodpecker`. La case se coche à P10, après la preuve réelle.

## P07 — `--adopt-platform` sort de l'impasse de démarrage

- **Entrée** : P06 accepté.
- **Fichiers** : `code/mca/tools/platform_folder.sh`, `bin/mca-init-day0-kiac_mca.sh` (commentaire d'en-tête seulement), `code/tests/test_platform_owner.sh`, `docs/manuals/commands/all-commands.md`, `docs/manuals/administrator/installation.md`, `docs/architecture/inventory.md`, et dans MCA-354 `implementation-contract.md` (C1) et `plan.md` §0.
- **Référence** : `implementation-spec.md`, section P07. `p07.patch` porte le code et les tests, `p07-docs.patch` les documents et le changement du contrat C1 d'MCA-354.
- **Application**, à la racine du dossier d'exécution, après les prérequis du lot, code et documents ensemble :

  ```bash
  git apply --check issues/present/0361/p07.patch issues/present/0361/p07-docs.patch && git apply issues/present/0361/p07.patch issues/present/0361/p07-docs.patch
  ```

  Un refus de `git apply --check` arrête le lot : noter le constat, sans résolution manuelle ni application partielle. Puis `git apply --reverse --check issues/present/0361/p07.patch` : `EXIT=0`. Les textes de `p07-docs.patch` sont définitifs : rien à rédiger, rien d'autre à chercher dans `docs/`.
- **Preuves**, dans l'ordre :
  1. `bash -n code/mca/tools/platform_folder.sh`, `bash -n bin/mca-init-day0-kiac_mca.sh`, `bash -n code/tests/test_platform_owner.sh` ; `shellcheck --rcfile=.shellcheckrc code/mca/tools/platform_folder.sh bin/mca-init-day0-kiac_mca.sh code/tests/test_platform_owner.sh` : `EXIT=0`, sortie vide.
  2. `bash code/tests/test_platform_owner.sh > /tmp/mca361-p07-suite.log 2>&1 ; echo EXIT=$?` : `EXIT=0`, dix lignes `ok  MCA-361 P07`, dernière ligne `TOUS LES TESTS DE PROPRIÉTÉ RÉUSSISSENT`.
  3. Lignes `P07 before` et mutations du §0.4 : sur `BASE`, les cas 1 et 2 passent et les cas 3 à 10 sont `KO` ; les cas 1 et 2 se prouvent par leurs mutations.
  4. C8. La preuve réelle est à P10.
- **Sortie** : un commit, `MCA-361 : --adopt-platform démarre une plateforme sans reçu`. La case se coche à P10.

## P08 — Contrôle de banc en lecture seule

- **Entrée** : P07 accepté.
- **Fichiers** : nouveaux `code/mca/tools/bench_check.sh` et `code/tests/test_bench_check.sh` ; `bin/check_all.sh` (`SCRIPTS` et `CONTROLES`) ; `docs/manuals/commands/all-commands.md` (§7, hors index, à côté de `governance_scenario.sh`) ; `docs/architecture/inventory.md` ; `docs/testing/strategy.md`.
- **Référence** : `implementation-spec.md`, section P08. `p08.patch` porte l'outil et ses tests, `p08-docs.patch` `bin/check_all.sh` et les documents.
- **Application**, à la racine du dossier d'exécution, après les prérequis du lot, code et documents ensemble :

  ```bash
  git apply --check issues/present/0361/p08.patch issues/present/0361/p08-docs.patch && git apply issues/present/0361/p08.patch issues/present/0361/p08-docs.patch
  ```

  Un refus de `git apply --check` arrête le lot : noter le constat, sans résolution manuelle ni application partielle. Puis `git apply --reverse --check issues/present/0361/p08.patch` : `EXIT=0`. Les textes de `p08-docs.patch` sont définitifs : rien à rédiger, rien d'autre à chercher dans `docs/`.
- **Preuves**, dans l'ordre :
  1. `bash -n code/mca/tools/bench_check.sh` puis `bash -n code/tests/test_bench_check.sh` ; `shellcheck --rcfile=.shellcheckrc code/mca/tools/bench_check.sh code/tests/test_bench_check.sh` : `EXIT=0`, sortie vide.
  2. `bash code/tests/test_bench_check.sh > /tmp/mca361-p08-suite.log 2>&1 ; echo EXIT=$?` : `EXIT=0`, 24 lignes `ok  MCA-361 P08`, dernière ligne `TOUS LES TESTS DU CONTRÔLE DE BANC RÉUSSISSENT`.
  3. Lignes `P08 before` et mutations du §0.4, l'outil n'existant pas avant ce lot.
  4. Inscrire les deux nouveaux scripts à l'index : `git add code/mca/tools/bench_check.sh code/tests/test_bench_check.sh`, puis `git diff --cached --check` : sortie vide. `test_shell_inventory` compare `SCRIPTS` aux fichiers de l'index : sans cet ajout, C8 rend `FIN EXIT=1` (arrêt du 04/11/2026, `design.md` §16).
  5. C8.
- **Arrêt après l'étape 4** : `git restore --staged code/mca/tools/bench_check.sh code/tests/test_bench_check.sh` d'abord, puis `git apply --reverse` des deux patchs, après `--check`. `git status --short` : vide.
- **Fin du lot, ordre propre** : le contrôle réel exige un dépôt propre et poussé, il vient donc après le commit.
  1. Commit `MCA-361 : contrôle de banc en lecture seule`, sans le fil, push.
  2. Depuis fast-1, plateformes arrêtées : `bash code/mca/tools/bench_check.sh --host "$(hostname -s)" --branch mca-361-protections-banc --commit "$(git rev-parse HEAD)" --platform stopped --peer stopped > .local/state/mca361-p08-banc.log 2>&1 ; echo EXIT=$?` : `EXIT=0`, dernière ligne `BANC : GO`.
  3. Fil (§0.7), §0.3, commit `MCA-361 : contrôle de banc relevé au fil`, push.
- **Sortie** : deux commits. La case se coche à P10.

## P09 — Règle sur les preuves, sur `main`

- **Entrée** : aucun lot requis, P09 part à tout moment (§0.8) : il ne touche ni fast-1 ni la branche d'MCA-361, et ne joue aucun contrôle complet. Le prompt porte la règle, que l'utilisateur énonce en le donnant ; sans cela, le lot ne se lance pas.
- **Fichiers** : sur `main` : `PROJECT_RULES.md`, `.claude/skills/issue-workflow/SKILL.md`. Sur `mca-361-protections-banc` : `issue.md`, `comments.md`.
- **Texte proposé**, dans `PROJECT_RULES.md` §4.4, juste avant la ligne `- Chaque entrée fait au plus **65 536 caractères**` :

  ```markdown
  - **Une preuve réelle nomme son banc** (règle de l'utilisateur, AAAA-MM-JJ, MCA-361) : toute preuve sur une plateforme dit sa machine (`scutil --get LocalHostName`), son cluster et le commit du code lancé. Une preuve faite sur une autre machine ne vaut pas pour ce banc, et une case d'« Attendu » ne se coche que là où elle est vraie. Ce qui sert à une reprise n'est jamais seulement dans `/tmp`, vidé au redémarrage du Mac : le résultat va dans le fil, le journal et la sauvegarde dans `.local/state/`.
  ```

  Dans la skill, point 4 de « Discipline de travail », ajouter juste après « exécuté n'est pas un test réussi. », sur la même ligne : « Une preuve réelle nomme sa machine, son cluster et son commit ; rien d'utile à une reprise n'est seulement dans `/tmp` (`PROJECT_RULES.md` §4.4, MCA-361). » `AGENTS.md` n'est pas touché : 14 966 octets sur 15 000. Ces deux ancres ont été retrouvées sur `main` le 04/11/2026, et le contrôle des règles y reste CONFORMES.
- **Travail** : dans un clone jetable de `main`, jamais dans fast-1 :

  ```bash
  R=$(mktemp -d /tmp/mca361-regle.XXXXXX)
  git clone -q --branch main forgejostudio:fire/mca.git "$R/repo"
  ```

  Y faire les deux modifications, avec la date du jour, contrôle des règles CONFORMES, puis commit `MCA-361 : une preuve réelle nomme sa machine et son commit` sur `main` et `git push origin main`. C'est un commit de règle, pas une fusion (`AGENTS.md` §1). Documentation seule : aucun test de code. Ensuite, entre deux lots, le superviseur écrit le fil avec le SHA et la règle citée, coche la case et commite `MCA-361 : règle des preuves publiée sur main`.
- **Preuves** : `git log -1 --format=%s origin/main` ; `git show origin/main:PROJECT_RULES.md | grep -c 'Une preuve réelle nomme son banc'` rend 1.
- **Sortie** : `main` a un commit de plus, repris à P12.

## P10 — Preuve réelle sur fast-1

- **Entrée** : P08 et P09 acceptés. Skill `cluster-health` lue. fast-1 et fast-2 arrêtées. Seule plateforme touchée : fast-1. `test -s .local/secrets/woodpecker-token.txt && echo present` rend `present`.
- **Fichiers** : `issue.md`, `comments.md` ; journaux dans `.local/state/mca361-p10-*`. Aucun code.
- **Modification temporaire** : le reçu mis de côté, remis à l'identique à l'étape 6, noté au fil.
- **Travail**, `C` étant `git rev-parse HEAD`, réécrit en clair. Une étape marquée **courte** s'écrit avec la garde courte du §0.5. Une étape marquée **détachée** passe par la recette avec garde du §0.5, `COMMANDE` et `JOURNAL` donnés, et se suit jusqu'à `FIN EXIT=` :
  1. Courte : `bash code/mca/tools/bench_check.sh --host "$(hostname -s)" --branch mca-361-protections-banc --commit <C> --platform stopped --peer stopped --json .local/state/mca361-p10-avant.json` : `BANC : GO`.
  2. `mv .local/state/platform-installation.json .local/state/platform-installation.json.mca361-p10`.
  3. Courte : `bin/platform_mca.sh start > .local/state/mca361-p10-start.log 2>&1 ; echo EXIT=$?` : `EXIT=2`, le journal contient `CONFIRM_ADOPT=mca-fast-1 bin/mca-init-day0-kiac_mca.sh --adopt-platform`. `kiac get clusters` : `mca-fast-1  0/2 stopped`.
  4. Courte : `CONFIRM_ADOPT=mca-fast-2 bin/mca-init-day0-kiac_mca.sh --adopt-platform > .local/state/mca361-p10-refus.log 2>&1 ; echo EXIT=$?` : `EXIT=2`, plateforme toujours arrêtée, reçu toujours absent.
  5. Détachée, 4 min environ : `COMMANDE` = `CONFIRM_ADOPT=mca-fast-1 bin/mca-init-day0-kiac_mca.sh --adopt-platform`, `JOURNAL` = `.local/state/mca361-p10-adoption.log` : `FIN EXIT=0`, API joignable.
  6. Comparer puis restaurer : `jq -S 'del(.state)' .local/state/platform-installation.json > /tmp/mca361-recu-neuf.json` ; `jq -S 'del(.state)' .local/state/platform-installation.json.mca361-p10 > /tmp/mca361-recu-ancien.json` ; `diff /tmp/mca361-recu-ancien.json /tmp/mca361-recu-neuf.json ; echo EXIT=$?` : `EXIT=0`. Puis `mv -f .local/state/platform-installation.json.mca361-p10 .local/state/platform-installation.json`.
  7. Courte : `command -v crane` doit donner `/Users/fire/code/projects/arm/gitops-test-fast-1/.local/state/bin/crane`. Puis détachée : `COMMANDE` = `bin/mca-init-day0-kiac_mca.sh --verify`, `JOURNAL` = `.local/state/mca361-p10-verify.log`. Attendu : `FIN EXIT=1`, avec **pour seul échec** `registre : pull en échec` (MCA-310, `plan.md` §0.6, points 3 et 4), et trois lignes `webhook actif, enregistrement Woodpecker rattaché au dépôt Forgejo` au moins : `apps-gitops`, `infra-gitops`, `demo-app`. C'est la preuve que `forge_remote_id` existe bien dans le vrai Woodpecker. Lire les échecs par `sed -n '/^ÉCHECS \/ NON CONCLUANT/,/^$/p' .local/state/mca361-p10-verify.log` : l'en-tête, puis une seule ligne, `  - registre : pull en échec`. Pas de `grep` sur `  - ` : le résumé imprime ce préfixe pour tout ce qui est installé, configuré ou testé.
  8. Détachée : `COMMANDE` = `bin/mca-init-day0-kiac_mca.sh --add-project demo-app`, `JOURNAL` = `.local/state/mca361-p10-add.log` : `FIN EXIT=0`, ligne `déjà activé dans Woodpecker`.
  9. Détachée : `COMMANDE` = `bash code/mca/tools/bench_check.sh --host "$(hostname -s)" --branch mca-361-protections-banc --commit <C> --platform running --peer stopped --json .local/state/mca361-p10-marche.json`, `JOURNAL` = `.local/state/mca361-p10-marche.log` : `FIN EXIT=0`, `BANC : GO`.
  10. Rendre l'état trouvé. Détachée : `COMMANDE` = `CONFIRM_PLATEFORME=1 bin/platform_mca.sh stop`, `JOURNAL` = `.local/state/mca361-p10-stop.log` : `FIN EXIT=0` ; `kiac get clusters | grep -E '^mca-fast-[12] '` : deux lignes `0/2 stopped`. Contrôle de l'étape 1 de nouveau : `BANC : GO`.
  11. Fil (§0.7) : machine, cluster, commit, chaque commande, code, durée, et les limites : l'orphelin réel n'a pas été recréé (il faudrait un `DELETE` pour nettoyer) : le geste `move` reste prouvé à la main le 04/11 sur fast-2 ; le cas « aucune trace » de l'adoption est prouvé par les doubles seulement. Cocher `--verify`, plateforme sans reçu, contrôle de banc. §0.3, commit `MCA-361 : preuve réelle sur fast-1, adoption et webhooks`, push.
- **Arrêts propres au lot** : tout échec de `--verify` autre que le registre ; étape 5 rendant autre chose que 0 ; plateforme non rendue arrêtée. Un NO-GO de `start` affiché pendant l'étape 5 n'est pas un arrêt si le journal finit par `FIN EXIT=0`.
- **Sortie** : plateforme arrêtée, reçu d'origine remis, preuves au fil. Les relevés restent dans les journaux ignorés de `.local/state/` jusqu’au dernier contrôle de banc ; le fil s'écrit ensuite, sinon `depot` devient NO-GO. Avant tout arrêt imprévu : remettre le reçu s'il a été mis de côté, par le `mv -f` de l'étape 6 ; puis, détachée, `COMMANDE` = `CONFIRM_PLATEFORME=1 bin/platform_mca.sh stop`, `JOURNAL` = `.local/state/mca361-p10-stop-arret.log`. Cette commande contrôle seule la propriété : elle rend `EXIT=2` sans rien éteindre si la trace n'est pas celle de ce dossier, si reçu et trace divergent, ou si l'API ne répond pas. Un refus se constate tel quel : on ne force rien, et on ne suit pas le conseil `démarrer en premier` de son message, aucun `start` n'étant permis ici. Puis consigner et pousser le constat.

### Reprise de P10 après l'arrêt du 05/11/2026

- **Pourquoi** : le premier passage s'est arrêté à l'étape 7 sur une fausse alerte (`design.md` §17). Au rallumage, l'ancienne adresse du worker est devenue celle du control-plane, et l'API a joint le mauvais kubelet pendant quelques minutes : la sortie des deux pods de contrôle, placés sur le control-plane, est restée illisible. Ces deux contrôles n'ont donc rien prouvé, ni dans un sens ni dans l'autre. La reprise attend que chaque kubelet réponde, puis joue `--verify`.
- **Acquis, à ne pas rejouer** : étapes 1 à 6, sur `4b70cfa`, au fil. Aucun fichier de `bin`, `code`, `config` ni `docs` n'a changé depuis.
- **Entrée** : fast-1 et fast-2 arrêtées ; `shasum -a 256 -c .local/state/mca361-p10-recu.sha256` : `OK`. Le reçu reste en place, rien n'est mis de côté.
- **Travail**, `C` étant `git rev-parse HEAD`, réécrit en clair ; **courte** et **détachée** comme dans la fiche :
  1. Détachée, 4 min environ : `COMMANDE` = `bin/platform_mca.sh start`, `JOURNAL` = `.local/state/mca361-p10-reprise-start.log` : `FIN EXIT=0`, ligne `GO : la plateforme est démarrée`.
  2. Créer `/tmp/mca361-noeuds.sh` en copiant le bloc ci-dessous, tel quel, puis détachée, 6 min au plus : `COMMANDE` = `bash /tmp/mca361-noeuds.sh`, `JOURNAL` = `.local/state/mca361-p10-noeuds.log` : `FIN EXIT=0`, ligne `NOEUDS : OK`.
  3. Étape 7 de la fiche, avec `JOURNAL` = `.local/state/mca361-p10-verify-2.log`, dans son `sed` aussi. Le premier journal reste tel quel.
  4. Étapes 8 à 11 de la fiche, telles quelles. Le contrôle de banc de l'étape 10 reprend la commande de l'étape 1. À l'étape 11, le fil cite les deux passages, et le commit est `MCA-361 : reprise de P10, webhooks et banc prouvés`.
- **Arrêts propres à la reprise** : démarrage rendant autre chose que `FIN EXIT=0` ; `NOEUDS : DÉLAI` ou `NOEUDS : KUBE_CONTEXT vide` ; les arrêts de la fiche. Aucun `--verify` sans `NOEUDS : OK`.
- **Sortie** : plateforme arrêtée, `shasum -a 256 -c .local/state/mca361-p10-recu.sha256` : `OK`, preuves au fil. Avant tout arrêt imprévu : détachée, `COMMANDE` = `CONFIRM_PLATEFORME=1 bin/platform_mca.sh stop`, `JOURNAL` = `.local/state/mca361-p10-stop-arret-2.log`, avec la conduite de la fiche si elle refuse. Puis consigner et pousser le constat.

Bloc de l'étape 2 :

```bash
cat > /tmp/mca361-noeuds.sh <<'FIN-NOEUDS'
#!/bin/bash
# MCA-361 P10 : attend que l'API joigne le bon kubelet sur chaque nœud, en lecture seule. Rend 0 après deux tours bons de suite, 1 au délai.
ATTENTE="${1:-360}"; PAS="${2:-10}"
[ -n "${KUBE_CONTEXT:-}" ] || { echo "NOEUDS : KUBE_CONTEXT vide"; exit 2; }
K=(kubectl --context "$KUBE_CONTEXT" --cache-dir /tmp/mca-kubecache --request-timeout=10s)
T0=$SECONDS; BONS=0
while [ $((SECONDS - T0)) -lt "$ATTENTE" ]; do
    TOUS=1
    NOEUDS="$("${K[@]}" get nodes -o 'jsonpath={.items[*].metadata.name}' 2>/dev/null)"
    [ -n "$NOEUDS" ] || TOUS=0
    for N in $NOEUDS; do
        R="$("${K[@]}" get --raw "/api/v1/nodes/$N/proxy/stats/summary" 2>/dev/null | jq -r '.node.nodeName // empty' 2>/dev/null)"
        if [ "$R" = "$N" ]; then echo "$((SECONDS - T0)) s : $N répond"; else echo "$((SECONDS - T0)) s : $N ne répond pas"; TOUS=0; fi
    done
    if [ "$TOUS" = 1 ]; then BONS=$((BONS + 1)); else BONS=0; fi
    if [ "$BONS" -ge 2 ]; then echo "NOEUDS : OK"; exit 0; fi
    sleep "$PAS"
done
echo "NOEUDS : DÉLAI"
exit 1
FIN-NOEUDS
```

## P11 — L07.1 sur le candidat gelé

- **Entrée** : P10 accepté. Aucun code à venir : c'est le dernier lot avant la fusion.
- **Gel** : le SHA final est fixé après le commit documentaire de l’étape 3. L’arbre `bin code config docs` doit aussi être identique au SHA de la preuve P10 (étape 2). P09 a avancé `main` seulement : sa règle sera reprise dans P12, sans modifier cet arbre.
- **Pourquoi ici** : `design.md` §11. L07.1 cherchait un C8 vert puis un rejeu indépendant sur le code de L07 ; ce code est dans la branche. Le candidat devient la tête de `mca-361-protections-banc`.
- **Fichiers** : MCA-354 : `plan.md`, `supervision.md`, `comments.md`. MCA-361 : `issue.md`, `comments.md`. Aucun code.
- **Travail** :
  1. Repointer les fiches L07.1 d'MCA-354, texte exact : `git apply --check issues/present/0361/p11-docs.patch && git apply issues/present/0361/p11-docs.patch`. Le patch remplace la ligne **Entrée** de la fiche L07.1 de `plan.md`, le prompt L07.1 de `supervision.md`, et son contrôle spécifique. Un refus du `--check` arrête le lot.
  2. `git diff --exit-code <SHA-P10> HEAD -- bin code config docs ; echo EXIT=$?` : `EXIT=0`, `<SHA-P10>` étant le commit de la preuve P10, noté à son fil.
  3. MCA-354, `comments.md`, nouvelle entrée en fin de fichier (§0.7) : « L07.1 se joue dans MCA-361, lot P11, sur la branche `mca-361-protections-banc` : le candidat n'est plus `6c82d9c`, c'est le commit noté au fil d'MCA-361. La fiche L07.1 de `plan.md` et le prompt L07.1 de `supervision.md` sont repointés en conséquence. » §0.3, commit `MCA-361 : L07.1 repointée sur le candidat d'MCA-361`, push.
  4. Geler : `CANDIDAT` est la sortie de `git rev-parse HEAD`, notée dans les relevés du lot.
  5. C8 (§0.2) sur ce commit, dans fast-1.
  6. Fil d'MCA-361 (§0.7) : `CANDIDAT`, commit testé, `FIN EXIT=`, totaux, ligne de verdict, machine. §0.3, commit `MCA-361 : C8 du candidat L07.1 vert`, push. Aucun fichier hors `issues/`.
- **Vérification** : `git diff --stat "$CANDIDAT" HEAD -- bin code config docs` vide. Puis le superviseur rejoue C8 (`supervision.md`, fiche P11) et, s'il est vert, écrit l'acceptation de L07 au fil d'MCA-354 et coche les cas L07.1 et `check_all`.
- **Arrêts propres au lot** : un dépassement de temps dans un test de console n'est ni relancé ni masqué : constat au fil et arrêt.
- **Sortie** : L07 accepté. L08 reste bloqué jusqu'au lancement par l'utilisateur.

## P12 — Fusion dans `mca-354-recette-et-doc-gitops`

- **Entrée** : P11 accepté. L'accord de ce lot est distinct. Les fusions demandent la confirmation à l'écran de l'utilisateur (`.claude/settings.json`) : session ouverte par lui. Rien d'autre dans ce lot.
- **Travail**, dans fast-1 :
  1. `git fetch --all --prune`.
  2. `main` : vérifier que `origin/main` est exactement le SHA de règle consigné par P09 (sinon arrêt), puis `git merge-base --is-ancestor origin/main HEAD ; echo EXIT=$?`. Si `EXIT=1` : `git diff --name-only HEAD...origin/main` ne doit lister que `PROJECT_RULES.md`, `.claude/skills/issue-workflow/SKILL.md` et `.claude/skills/supervision-plan/SKILL.md` : les deux commits de règle de `main`, `27d274b` du 04/11/2026 et celui de P09. Si oui : `git merge --no-ff --no-commit origin/main`, puis contrôle des règles CONFORMES et `git diff --check` avant `git commit -m "MCA-361 : reprendre les règles publiées sur main" -m "<ligne Co-Authored-By du modèle>"`, puis `git push`. Un conflit arrête le lot sans résolution improvisée. Documents seuls : aucun test de code. Tout autre fichier est un arrêt.
  3. Le candidat reste valable : `git diff --stat "$CANDIDAT" HEAD -- bin code config docs` vide.
  4. Avance rapide possible : `git merge-base --is-ancestor origin/mca-354-recette-et-doc-gitops HEAD ; echo EXIT=$?` rend `EXIT=0`. Sinon, arrêt : MCA-354 a bougé, la fusion n'est plus celle qui a été validée.
  5. `git switch mca-354-recette-et-doc-gitops` ; `git pull --ff-only` ; `git merge --ff-only origin/mca-361-protections-banc` ; `git push`.
  6. Vérifier, tout à `EXIT=0` ou vide : `git diff --stat origin/mca-361-protections-banc origin/mca-354-recette-et-doc-gitops` vide ; `git merge-base --is-ancestor origin/main origin/mca-354-recette-et-doc-gitops` ; `git merge-base --is-ancestor origin/354-bis-lot7 origin/mca-354-recette-et-doc-gitops` ; `git ls-tree --name-only origin/mca-354-recette-et-doc-gitops code/tests/test_run_repair.py code/tests/test_gitops_yaml.py code/tests/gitops_yaml_suite.py code/tests/test_shell_inventory.py code/tests/test_bench_check.sh code/tests/test_gitops_prepare_parts.py` : six lignes.
  7. Revenir sur la branche d'MCA-361 : `git switch mca-361-protections-banc`. Fil : SHA avant et après. Commit `MCA-361 : fusionnée dans mca-354-recette-et-doc-gitops`, push.
- **Aucune fusion dans `main`.** Aucun contrôle complet à rejouer : avance rapide, l'arbre de code est celui du candidat, ce que l'étape 3 et l'étape 6 prouvent.
- **Sortie** : la 354 porte les correctifs, les tests additionnels de 354-bis-lot7 et `main`.

## Clôture — Alignement du banc pour L08

Cette clôture nécessite son accord distinct : elle comprend une seconde avance rapide, la mise à jour de fast-2 et la copie de son cache. Aucun code nouveau. Elle reprend sur la 354 les commits de clôture de l'issue, puis met le banc en état de lancer L08.

- **Entrée** : P12 accepté ; le superviseur a écrit la clôture (`supervision.md`, « Fin ») sur `mca-361-protections-banc`. Le `git merge --ff-only` de l'étape 1 demande la confirmation à l'écran de l'utilisateur (`.claude/settings.json`), comme à P12 : session ouverte par lui, et il reste présent.
- **Dossiers** : fast-1 et, **pour cette clôture seulement**, `/Users/fire/code/projects/arm/gitops-test-fast-2`.
- **Travail** :
  1. fast-1 : `git fetch --all --prune` ; `git switch mca-354-recette-et-doc-gitops` ; `git pull --ff-only` ; `git merge --ff-only origin/mca-361-protections-banc` ; `git push`. Clôture reprise sur la 354.
  2. fast-2 : `git -C /Users/fire/code/projects/arm/gitops-test-fast-2 status --short` vide ; `git -C /Users/fire/code/projects/arm/gitops-test-fast-2 branch --show-current` rend `mca-354-recette-et-doc-gitops` ; `git -C /Users/fire/code/projects/arm/gitops-test-fast-2 pull --ff-only`. Un clone modifié est un arrêt.
  3. Cache : `cp -f /Users/fire/code/projects/arm/gitops-test-fast-1/.local/offline-images/* /Users/fire/code/projects/arm/gitops-test-fast-2/.local/offline-images/` ; `(cd /Users/fire/code/projects/arm/gitops-test-fast-2/.local/offline-images && shasum -a 256 -c SHA256SUMS > /tmp/mca361-cloture-sums.log 2>&1 ; echo EXIT=$?)` : `EXIT=0`. On n'y supprime rien : l'ancienne archive reste (MCA-310, `plan.md` §0.3).
  4. Contrôle de banc, dans chaque clone, avec sa garde et sa propre valeur de `$PWD` : `bash code/mca/tools/bench_check.sh --host "$(hostname -s)" --branch mca-354-recette-et-doc-gitops --commit "$(git rev-parse HEAD)" --platform stopped --peer stopped --json .local/state/mca361-cloture.json` : `BANC : GO` deux fois.
  5. Fil d'**MCA-354**, le fil d'MCA-361 étant clos, sur `mca-354-recette-et-doc-gitops`, dans fast-1 : machine, SHA, état des deux clones. Rappel pour L08 : au prochain rallumage, `--governance-follow mca-fast-1` sur le slave (MCA-310, `plan.md` §0.6, point 1), et un Day-0 réinjectera toutes les images (manifeste changé). Le banc est celui de la machine notée dans cette entrée : la ligne « Banc réel » du §0 de `plan.md` d'MCA-354, qui dit Mac Studio 2, n'est plus à jour et n'est pas modifiée ici. Commit `MCA-354 : banc aligné après MCA-361, L08 possible`, push.
  6. `git -C /Users/fire/code/projects/arm/gitops-test-fast-2 pull --ff-only`, pour que les deux clones soient au même commit. `git -C /Users/fire/code/projects/arm/gitops-test-fast-2 status --short` vide.
  7. `container system stop`. `container system status` : arrêté. Le banc revient à l'état trouvé : plateformes et moteur arrêtés.
- **Sortie** : banc prêt pour L08, qui attend le lancement de l'utilisateur.

## 2. Correspondance avec « Attendu »

| Cas | Lot | Preuve |
|---|---|---|
| Échec visible | P02 | test à verrou par fichier, essai réel de moins de 60 s |
| Durée de la suite | P03 | moins de 300 s, 109 scénarios identiques, diff du corps |
| Cache et plateformes | P01 | `research.md` §4 et §5, C8 vert dans fast-1 |
| Suppression de demo-app | P04 | sept cas, faux Woodpecker en panne |
| Orphelin actif | P05 | six cas, geste réel du 04/11 |
| `--verify` | P06, P10 | huit cas, `--verify` réel |
| Plateforme sans reçu | P07, P10 | dix cas, adoption réelle sur fast-1 |
| Contrôle de banc | P08, P10, clôture | matrice, verdicts réels |
| Règle sur les preuves | P09 | commit sur `main` |
| L07.1 | P11 | C8 et rejeu sur le candidat |
| `bin/check_all.sh` vert | P11 | C8 |
| Fusion dans la 354 | P12 | avance rapide, six contrôles |

## 3. Ce qui arrête tout

Un lot s'arrête, écrit son constat au fil, le commite, le pousse et pose sa question, si : un prérequis manque ; un test existant doit être assoupli ; une image doit changer ; une plateforme doit démarrer hors de P10 ; une fusion vers MCA-354 n'est pas une avance rapide à P12 ou à la clôture ; `origin/main` porte autre chose que ces deux commits de règle ; le travail demande un `DELETE`, une suppression ou `--reinstall-infra-repo`. Un écart du plan n'est jamais corrigé par une improvisation. Ce que le §0.8 liste n'est pas un arrêt.
