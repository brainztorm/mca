# Supervision : arrêt d'un groupe de processus terminés

Ce document dit qui réalise `plan.md`, dans quel ordre et comment chaque lot se vérifie. Il n'est pas un feu vert.

## 1. Avant de commencer

Il faut le feu vert explicite de l'utilisateur pour l'implémentation (règle n° 1) et, pour confier un lot à un sous-agent, son accord explicite d'orchestrer (règle n° 2). Sans ce second accord, l'utilisateur ouvre lui-même une session d'exécution et y colle le prompt du lot.

```text
Tu es le superviseur d'MCA-403 (arrêt des processus sous macOS). Tu reprends l'issue sans rien redemander de ce qui est tranché.

Dossier : /tmp/mca-403-sup, clone de https://github.com/brainztorm/mca.git. S'il manque, refais-le. Commence par : git fetch --all --prune, git checkout main, git pull --ff-only, puis git branch -r pour chercher une branche mca-403-* déjà poussée. N'écris jamais dans /Users/fire/code/projects/arm/ (un autre agent travaille dans mca), sauf mca-studio3 au lot 5. Sur MacStudio3, ne lance rien depuis /Users/fire/code/projects/arm/mca-studio : ce dossier agit sous le nom de MacStudio1.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md ; dans issues/present/0403 sur main : issue.md, design.md, plan.md, supervision.md, comments.md.

Déjà décidé, à ne pas reposer :
- durcir aussi run_repair.py, lancer_controles.py et console/execution.py ;
- banc : MacStudio3, clone de MacStudio1 ; ce sont deux Mac, MacStudio1 est conservé et son entrée dans MCA ne change pas ;
- MacStudio3 reçoit une plateforme neuve mca-studio3, dans mca-studio3.
Encore ouvert : le sort de la copie d'mca-studio sur MacStudio3 (design.md §8, question 2). Sans ma réponse 2.1 écrite, elle reste à l'arrêt et rien n'est supprimé. Cela ne bloque aucun lot.

Mon feu vert d'implémentation, mot pour mot : « <à écrire par moi ; laissé vide : aucun code> »
Mon accord d'orchestration, mot pour mot : « <à écrire par moi ; laissé vide : aucun sous-agent> »
Ces deux lignes sont mes seuls accords. Feu vert vide : vérifie l'état (main, branches, fil, banc), écris-le moi et arrête-toi. Feu vert donné sans orchestration : donne-moi le prompt du premier lot, préambule de supervision.md §3 compris et ma citation recopiée, pour que j'ouvre la session d'exécution ; tu ne codes pas le lot. Orchestration accordée : confie chaque lot à un sous-agent, un seul à la fois.

Ensuite, lots 1 à 4 dans l'ordre : vérifie chaque lot toi-même avec les commandes de supervision.md §4 et §7 avant de confier le suivant, et écris ton constat au fil, sur main. Tu peux corriger sur la branche un défaut certain et local d'un lot livré. Après le lot 4, contrôle complet (supervision.md §5), puis propose la fusion sans la lancer : elle attend mon accord explicite. Lot 5 après la fusion, dans une session que j'ouvre.

Prérequis du lot 5, qui me reviennent : nom du Mac (sudo scutil --set ComputerName MacStudio3 && sudo scutil --set LocalHostName MacStudio3), Internet dans les VM, jeton Woodpecker, mot de passe du Mac. Donne-moi la commande ou l'adresse exacte au moment utile.

Attention : mca-395-banc-studios modifie les mêmes lignes de config/mca.env ; si elle a été fusionnée, garde l'entrée de MacStudio3 et signale-le. Aucun secret lu, rien installé, aucune nouvelle issue. Réponds en français ; à tout arrêt, tout est commité et poussé, et dis-le.
```

Le superviseur confie, vérifie, écrit au fil et rend compte. Il peut corriger sur la branche un défaut certain et local d'un lot livré (accord d'MCA-377). Il ne fusionne pas sans accord, n'installe rien, ne lit aucun secret et ne croit aucun compte rendu sans le rejouer.

Son dossier : un clone neuf dans `/tmp`.

```bash
git clone https://github.com/brainztorm/mca.git /tmp/mca-403-sup
cd /tmp/mca-403-sup
git fetch -q origin
git checkout mca-403-eperm-groupe
```

(Si le clone existe : `cd /tmp/mca-403-sup`, `git fetch -q origin`, `git checkout mca-403-eperm-groupe`, `git pull -q --ff-only`.) Les sondes se rejouent avec les scripts du §7.

## 2. Les lots

| Lot | Objet | Gestes de l'utilisateur | Durée | Façon de confier |
|---|---|---|---|---|
| 1 | Workers, `plan.md` §3 | aucun | 45 min | sous-agent ou session |
| 2 | Outils et recette, `plan.md` §4 | aucun | 1 h 30 | sous-agent ou session |
| 3 | Console et manuel, `plan.md` §5 | aucun | 1 h 30 | sous-agent ou session |
| 4 | MacStudio3 dans MCA, `plan.md` §6 | aucun | 45 min | sous-agent ou session |
| — | Contrôle complet, puis fusion, `plan.md` §7 | accord de fusion | 30 min | superviseur |
| 5 | Plateforme de MacStudio3, `plan.md` §8 | nom du Mac, réseau des VM, jeton Woodpecker, mot de passe du Mac | 1 à 2 h | session ouverte par l'utilisateur |

Après chaque lot, entrée au fil sur `main` : `## AAAA-MM-JJ HH:MM — Claude (Opus 5.5, supervision)`, commande → résultat, commit poussé.

## 3. Règles communes aux prompts

Chaque prompt commence par ce préambule, suivi du bloc du lot.

```text
Tu es l'IA d'exécution d'MCA-403 (arrêt d'un groupe de processus terminés). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle.

Dossier : /tmp/mca-403-exec, clone de https://github.com/brainztorm/mca.git, branche mca-403-eperm-groupe. Crée-la depuis origin/main si elle n'existe pas sur origin, sinon reprends sa tête poussée. Tu ne lis et n'écris que dans ce dossier et dans /tmp, jamais dans /Users/fire/code/projects/arm/.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md ; dans issues/present/0403 : design.md, plan.md §1 et §2, puis la section de ton lot.

Accord de l'utilisateur, complété par le superviseur au lancement : « <citation exacte> ». Il couvre ce lot, ses tests et ses documents, et rien d'autre.

Règles :
- Un sujet = un commit « MCA-403 : … » de 72 caractères au plus, poussé aussitôt. À tout arrêt, tout est commité et poussé ; le non vérifié en « WIP, non validé ». git status --short et git log @{u}.. vides, dits au compte rendu.
- Seuls les tests nommés par ton lot, jamais bin/check_all.sh.
- Aucune fusion, aucun cluster, aucune image, aucun secret, aucune installation.
- Aucun test existant n'est assoupli ni supprimé. Seul test adaptable : celui que nomme plan.md §5.3.
- Écris chaque test, vérifie qu'il échoue sur l'ancien code quand le tableau le dit, puis corrige.
- Le fil s'écrit une seule fois, à la fin : comments.md sur main, depuis un second clone /tmp/mca-403-fil, titre « ## <date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, exécution) », un paragraphe par ligne.
- Si la réalité contredit le plan, arrête ce geste et note le comportement, sa preuve et l'instruction en cause.

À la fin, arrête-toi : compte rendu en français avec commits, vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

## 4. Lots 1 à 4

### Lot 1

Prérequis : `origin/main` contient `plan.md` ; aucun blocage au fil.

```text
Lot 1 : réalise plan.md §3. Fichiers permis : code/mca/workers/mca_ui_test.py, code/mca/workers/run_repair.py, code/tests/test_run_repair.py.
Contrôle : PYTHONPATH=code/tests python3 -m unittest test_run_repair test_repair_prompt test_run_ui_agent → OK.
```

Vérification du superviseur :
1. `git diff --stat origin/main...HEAD` → les trois fichiers, et eux seuls.
2. `PYTHONPATH=code/tests python3 -m unittest test_run_repair test_repair_prompt test_run_ui_agent` → `OK`.
3. Ancien code (§7.1) avec `test_run_repair` : échouent exactement les quatre tests notés « échoue » de `plan.md` §3.3.
4. `python3 /tmp/mca403-arret.py "$PWD"` (§7.2) → `{'ok': 300}`, code 0.
5. `python3 /tmp/mca403-e2e.py "$PWD" 100` (§7.3) → codes 0, 3, 70, 70, aucune trace, code 0.

### Lot 2

Prérequis : lot 1 vérifié au fil.

```text
Lot 2 : réalise plan.md §4. Fichiers permis : code/mca/tools/diagnostic_helper.py, code/mca/tools/lancer_controles.py, code/mca/acceptance/gitops_prepare.py, ui_quickstart.py et gitops_lan.py du même dossier, et les tests test_diagnostic_helper.py, test_lancer_controles.py, test_gitops_prepare_parts.py, test_ui_quickstart.py, test_gitops_lan.py de code/tests/.
Contrôle : PYTHONPATH=code/tests python3 -m unittest test_diagnostic_helper test_lancer_controles test_gitops_prepare_parts test_ui_quickstart test_gitops_lan → OK.
```

Vérification du superviseur :
1. `git diff --stat` depuis la tête du lot 1 → ces dix fichiers, et eux seuls.
2. La commande de contrôle du prompt → `OK`.
3. Ancien code (§7.1) avec les cinq modules : échouent exactement les sept tests notés « échoue » de `plan.md` §4.4.
4. `grep -n 'os.killpg' code/mca/acceptance/*.py` → une ligne par fichier, dans `signaler_groupe`.
5. `grep -n 'post_exit' code/mca/tools/diagnostic_helper.py` → aucune ligne.

### Lot 3

Prérequis : lot 2 vérifié au fil.

```text
Lot 3 : réalise plan.md §5. Fichiers permis : code/mca/console/releve.py, code/mca/console/execution.py, code/tests/test_console_releve.py, code/tests/test_console_execution.py, docs/manuals/commands/all-commands.md.
Contrôle : PYTHONPATH=code/tests python3 -m unittest test_console_releve test_console_execution test_console_catalogue test_console_fil → OK.
```

Vérification du superviseur :
1. `git diff --stat` depuis la tête du lot 2 → ces cinq fichiers, et eux seuls.
2. La commande de contrôle du prompt → `OK`.
3. Ancien code (§7.1) avec `test_console_releve` et `test_console_execution` : échouent exactement les cinq tests notés « échoue » de `plan.md` §5.3.
4. Le diff de `test_budget_commun_et_erreur_de_signal_visible` ne touche aucune assertion.

### Lot 4

Prérequis : lot 3 vérifié au fil.

```text
Lot 4 : réalise plan.md §6. Fichiers permis : config/mca.env, code/mca/console/plateforme.py, bin/mca-init-day0-kiac_mca.sh (le seul message de la ligne 1853), code/mca/tools/diagnostic_helper.py (le seul message de la ligne 929), README.md, les cinq documents du point 5, code/tests/test_lan.sh, code/tests/test_console_plateforme.py. mca-studio=MacStudio1 et MCA_LAN_DEFAULT_MASTER ne changent pas.
Contrôle : bash code/tests/test_lan.sh, puis PYTHONPATH=code/tests python3 -m unittest test_console_plateforme test_platform_fleet test_lan_macs test_diagnostic_helper test_console_catalogue → OK ; python3 code/mca/tools/check_project_rules.py → CONFORMES.
```

Vérification du superviseur :
1. `git diff --stat` depuis la tête du lot 3 → les fichiers permis, et eux seuls.
2. Les commandes de contrôle du prompt → succès.
3. `grep -E '^MCA_LAN_COMPUTERS|^MCA_LAN_DIRS' config/mca.env` → les trois entrées d'avant, inchangées, puis `mca-studio3`.
4. Ancien code (§7.1) avec `test_console_plateforme` : le nouveau test échoue.
5. `grep -rnEi 'trois (mac|machines)' README.md config docs/manuals` → seulement des citations de l'utilisateur ou des phrases qui parlent de trois Mac branchés.

## 5. Contrôle complet et fusion

Le contrôle complet exige l'image locale du contrôleur du code contrôlé. Sur `macstudio3`, le magasin contient `local/mca-controller:src-211e1f195944e6a2` (relevé le 25/11) ; entre `e92f806c` et `14622432`, `Dockerfile.controller` et le verrou pip sont identiques. Revérifier avec `git diff --stat e92f806c HEAD -- code/images/Dockerfile.controller code/images/locks/controller.pip.txt` (vide), puis :

```bash
L=$(mktemp /tmp/check.XXXXXX); MCA_TEST_CONTROLLER_IMAGE=docker.io/local/mca-controller:src-211e1f195944e6a2 bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran " "$L"
```

Attendu : `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`. Les tests d'écran demandent l'environnement de la console (`bin/console_mca.sh --installer` installe : accord de l'utilisateur) ou `MCA_VENV_CONSOLE=/Users/fire/code/projects/arm/mca/.local/venv-console`, en lecture ; un saut se dit au compte rendu. Ne pas démarrer `container` d'avance : le lanceur le démarre et le remet à l'arrêt.

Puis proposer, sans la lancer, la fusion à l'utilisateur :

```bash
git checkout main && git pull --ff-only && git merge --no-ff origin/mca-403-eperm-groupe && git push
```

## 6. Lot 5

Prérequis, vérifiés par le superviseur : fusion faite ; sur MacStudio3, `scutil --get LocalHostName` → `MacStudio3` ; Internet dans les VM : `container run --rm alpine:3.19.1 nc -z -w 4 1.1.1.1 443; echo $?` → 0 (service `container` démarré) ; au moins 100 Go libres.

Retrait de la copie, **seulement si l'utilisateur a écrit la réponse 2.1**, citée au fil (au 25/11, question 2 sans réponse : sauter ce geste), par la session ouverte avec l'utilisateur, qui confirme à l'écran :

```bash
(
[ "$(scutil --get LocalHostName)" = MacStudio3 ] || { echo "PAS MacStudio3 : arrêt"; exit 1; }
kiac get clusters
kiac delete cluster --name mca-studio
kubectl config delete-context mca-studio-context
kubectl config delete-cluster kiac-mca-studio
kubectl config delete-user kiac-mca-studio
mv /Users/fire/code/projects/arm/mca-studio /Users/fire/code/projects/arm/mca-studio-copie-macstudio1
)
```

```text
Lot 5 : réalise plan.md §8, points 3 à 5, sur MacStudio3 seulement. Dossiers ouverts : /Users/fire/code/projects/arm/mca-studio3 (à créer) et /tmp ; /Users/fire/code/projects/arm/mca en lecture, pour --cache-from. Avant tout : scutil --get LocalHostName rend MacStudio3, sinon arrête-toi ; skill cluster-health. Le jeton Woodpecker et le mot de passe du Mac reviennent à l'utilisateur : donne la commande exacte, l'adresse de la page, puis reprends. Interdits : toute action vers MacStudio1, MacStudio2 ou FastBookPro, RECREATE_CLUSTER, --destroy, teardown, reset platform ou all, suppression de PVC, lecture d'un secret. Note au fil : machine, contexte mca-studio3-context, commit, commandes et résultats.
```

Vérification du superviseur :
1. Le journal du lot montre `EXIT=0` pour `--verify`, le SHA du dossier et `MacStudio3`.
2. `bin/mca-init-day0-kiac_mca.sh --governance-status` depuis `mca-studio3` → aucun écart.
3. Références des images `ui-runner` et `repair-node` en service = `src-…` du cache reconstruit.
4. `kiac get clusters` → `mca-studio3`, et `mca-studio` absente (réponse 2.1) ou arrêtée (réponse 2.2 ou aucune réponse).

## 7. Contrôles rejouables

### 7.1 Les nouveaux tests sur l'ancien code

Ils tournent sur une copie jetable de la base de la branche. `MODULES` : ceux du lot.

```bash
MODULES="test_run_repair"
A=$(mktemp -d /tmp/mca403-ancien.XXXXXX)
git archive "$(git merge-base origin/main HEAD)" | tar -x -C "$A"
for m in $(echo $MODULES); do cp "code/tests/$m.py" "$A/code/tests/"; done
(cd "$A" && PYTHONPATH=code/tests python3 -m unittest $(echo $MODULES) 2>&1 | grep -E '^(FAIL|ERROR|Ran|OK|FAILED)')
```

Après la fusion, remplacer `git merge-base …` par `14622432`.

### 7.2 Arrêts répétés de `stop_group`, à écrire dans `/tmp/mca403-arret.py`

Sur l'ancien code, 2 EPERM sur 300 le 25/11 à `14622432` ; le nombre varie avec la charge. La preuve déterministe est dans les tests.

```python
import collections, importlib.util, subprocess, sys, time
s = importlib.util.spec_from_file_location('u', sys.argv[1] + '/code/mca/workers/mca_ui_test.py'); u = importlib.util.module_from_spec(s); s.loader.exec_module(u)
c = collections.Counter(); t = time.monotonic()
for _ in range(300):
    p = subprocess.Popen('exec sleep 30', shell=True, start_new_session=True); time.sleep(.02)
    try: u.stop_group(p); c['ok'] += 1
    except PermissionError: c['EPERM'] += 1; p.wait()
print(dict(c), round(time.monotonic() - t, 1), 's'); sys.exit(c['EPERM'] > 0)
```

### 7.3 Lanceur complet, à écrire dans `/tmp/mca403-e2e.py`

Garde de non-régression : l'ancien code y passe le plus souvent (15 fois sur 15 pour chaque cas le 25/11).

```python
"""Contrôle de bout en bout d'mca-ui-test : usage python3 e2e.py RACINE_DU_CLONE ESSAIS"""
import collections, json, os, subprocess, sys, tempfile
from pathlib import Path
lanceur, n = str(Path(sys.argv[1]) / 'code/mca/workers/mca_ui_test.py'), int(sys.argv[2])
SERVEUR = ("import http.server,os\nclass H(http.server.BaseHTTPRequestHandler):\n"
           " def do_GET(s): s.send_response(200); s.end_headers()\n def log_message(s,*a): pass\n"
           "http.server.HTTPServer(('127.0.0.1',int(os.environ['PORT'])),H).serve_forever()\n")
faux = False
for attendu, corps in ((0, 'exit 0'), (3, 'exit 3'), (70, None), (70, 'kill -9 $$')):
    codes, traces = collections.Counter(), 0
    for _ in range(n):
        with tempfile.TemporaryDirectory(dir='/tmp') as d:
            d = Path(d); (d / 'serveur.py').write_text(SERVEUR); (d / 'bin').mkdir()
            if corps is not None:
                (d / 'bin/playwright').write_text('#!/bin/sh\n' + corps + '\n'); (d / 'bin/playwright').chmod(0o755)
            spec = dict(config='c.js', health_path='/', start=sys.executable + ' serveur.py', timeout_seconds=15)
            r = subprocess.run([sys.executable, lanceur], cwd=d, capture_output=True, text=True, timeout=40,
                               env=dict(os.environ, MCA_UI_TEST=json.dumps(spec), PATH=f'{d}/bin:/usr/bin:/bin'))
            codes[r.returncode] += 1; traces += 'Traceback' in r.stderr
    faux |= codes != {attendu: n} or traces > 0
    print(f'attendu {attendu} ({corps}) : codes {dict(codes)}, traces {traces}')
sys.exit(1 if faux else 0)
```

## 8. Fin

Le superviseur écrit au fil d'MCA-389 les entrées de `plan.md` §9, coche les cases prouvées, retire `in progress`, pousse, puis déplace l'issue dans `past/` dans un commit seul. La branche fusionnée est supprimée. Compte rendu à l'utilisateur : chaque case, sa preuve, ce qui reste.
