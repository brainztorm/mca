# Superviser l'exécution d'MCA-361

Ce document dit qui fait le travail de `plan.md`, dans quel ordre, et comment on vérifie : il donne le prompt de chaque lot et les contrôles que le superviseur rejoue. Il ne recopie pas le plan, il y renvoie. Un prompt n'est pas un feu vert : c'est l'utilisateur qui donne l'accord, en lançant le lot (`AGENTS.md`, règles n° 1 à 3).

## 1. Avant de commencer

**Ce qu'il faut pour superviser.** L'accord explicite de l'utilisateur, écrit dans le message de lancement ci-dessous. Sans lui, rien n'est confié. Les sous-agents et les workflows demandent en plus son accord à l'écran : les lots se donnent donc par des sessions que l'utilisateur ouvre lui-même.

**Message de lancement du superviseur**, à donner au modèle de supervision :

```text
Tu supervises l'exécution d'MCA-361 (protéger les plateformes d'essai). Dossier de travail : un clone neuf dans /tmp, selon supervision.md §1 ; jamais /Users/fire/code/projects/arm/gitops-test-fast-1. J'ouvre ce dossier en lecture seule pour trois choses : copier .local/venv-console, lire .local/offline-images/versions.lock et les journaux cités au fil. Pour la clôture seulement, j’autorise aussi la lecture du SHA et du relevé de banc dans fast-2 ; aucune écriture du superviseur dans les deux clones. Tu lis AGENTS.md, PROJECT_RULES.md §4, les skills supervision-plan, issue-workflow, commit-and-push, puis dans le dossier d'MCA-361 issue.md, comments.md, research.md, design.md, plan.md, supervision.md et implementation-spec.md. Tu vérifies les prérequis de chaque lot, tu me donnes le prompt, je le colle dans une session d'exécution, et quand je t'écris « lot fini » tu rejoues les contrôles de sa fiche, tu écris le constat au fil, tu pousses et tu me rends compte. Tu ne codes pas, tu ne corriges pas, tu ne fusionnes pas, tu n'installes rien, tu ne lis aucun secret, tu ne crois aucun compte rendu sans le vérifier. Aucun sous-agent, aucun workflow. Tu ne reposes aucune question déjà tranchée (plan.md §0.8). Un lot qui échoue à la vérification t'arrête : tu poses la question au format de la skill user-arbitration.
```

**Ce que fait le superviseur** : vérifier les prérequis ; relever `BASE` ; remettre le prompt ; rejouer les contrôles ; écrire le fil ; rendre compte. **Ce qu'il ne fait pas** : coder, corriger, fusionner, installer, lire un secret, démarrer une plateforme, accepter un lot sur la seule foi du compte rendu.

**Son dossier de travail.** Un clone neuf dans `/tmp`, avec une **copie** du venv de la console, jamais un lien : les tests d'écran y tournent ainsi sans toucher au dossier de l'exécuteur. Copie vérifiée le 04/11/2026 : 36 Mo, `textual` s'importe.

```bash
S=$(mktemp -d /tmp/mca361-sup.XXXXXX)
echo "$S"
git clone -q --branch mca-361-protections-banc forgejostudio:fire/mca.git "$S/repo"
mkdir -p "$S/repo/.local"
cp -R /Users/fire/code/projects/arm/gitops-test-fast-1/.local/venv-console "$S/repo/.local/venv-console"
"$S/repo/.local/venv-console/bin/python" -c 'import textual; print(textual.__version__)'
```

Noter le chemin affiché : `$S` ne survit pas d'un appel à l'autre. Dans ce qui suit, `<S>` est ce chemin écrit en clair. `/tmp` se vide au redémarrage du Mac : le clone se refait, le fil garde les résultats.

**Le rejeu complet (RC8)**, dans ce clone, à la tête livrée, jamais en même temps que l'exécuteur (un seul contrôle à la fois sur la machine) :

```bash
cd <S>/repo && git pull --ff-only
container system status >/dev/null 2>&1 || container system start
L=$(mktemp /tmp/check.XXXXXX); echo "LOG=$L"
python3 -c "import subprocess as s,sys; s.Popen(['/bin/bash','-c',sys.argv[1]],stdin=s.DEVNULL,stdout=open(sys.argv[2],'wb'),stderr=s.STDOUT,start_new_session=True)" 'env -u MCA_ETAT_FICHIER -u CLUSTER_NAME -u KUBE_CONTEXT -u MCA_MAC_HOSTS_FILE -u SKIP_LLM_PREFLIGHT -u OMLX_API_KEY_FILE -u MCA_PEER_NAME -u MCA_PEER_CONTEXT -u MCA_PEER_DIR -u MCA_PAS_A_PAS_DIR MCA_CHECK_PROCESSUS=4 MCA_TEST_CONTROLLER_IMAGE=docker.io/local/mca-controller:src-09976d22dc11c6fa bin/check_all.sh ; echo "FIN EXIT=$?"' "$L"
```

Suivre selon `plan.md` §0.5, puis `grep -aE "^FIN EXIT=|ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran " <LOG>`, `<LOG>` étant le chemin affiché.

Attendu : `FIN EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`. Limite à dire au fil : ce clone n'a pas de cache, le contrôle de fraîcheur y rend « non vérifiable ». C'est le C8 de l'exécuteur, dans fast-1, qui prouve le cache.

**Le contrôle de portée (CP)**, après chaque lot :

```bash
cd <S>/repo && git fetch origin
git log --format='%h %s' "<BASE>..origin/mca-361-protections-banc"
git diff --stat "<BASE>" origin/mca-361-protections-banc
git log --format=%s "<BASE>..origin/mca-361-protections-banc" > /tmp/mca361-sujets.txt
python3 -c 'import sys; print([l for l in open(sys.argv[1]) if len(l.rstrip("\n"))>72 or not l.startswith("MCA-361 : ")])' /tmp/mca361-sujets.txt
```

Attendu : seuls les fichiers de la fiche ; dernière ligne `[]`.

## 2. Comment confier un lot

Un lot à la fois, dans l'ordre, sauf décision 8.1 (`plan.md` §0.8) : P04 à P08 se donnent par le prompt « Chaîne P04 à P08 », et P09 part à tout moment, en parallèle. Le prompt se donne tel quel. Si un lot échoue à la vérification, on s'arrête et on pose la question. Tous les lots passent par une **session ouverte par l'utilisateur** : il colle le prompt, ce qui vaut accord pour ce lot. Les prompts ne supposent aucun outil ni aucun modèle : tout agent qui sait lancer une commande shell et écrire un fichier convient, et il signe de son vrai nom. Durées mesurées ou estimées, contrôle complet compris.

| Lot | Objet | Plan | Gestes de l'utilisateur | Durée indicative |
|---|---|---|---|---|
| P01 | Cache | fiche P01 | coller le prompt | 30 min |
| P02 | Échec visible | fiche P02 | coller le prompt | 50 min |
| P03 | Durée de la suite | fiche P03 | coller le prompt | 40 min |
| P04 | Remise à zéro | fiche P04 | coller le prompt | 30 min |
| P05 | Orphelin réparé | fiche P05 | coller le prompt | 30 min |
| P06 | `--verify` | fiche P06 | coller le prompt | 30 min |
| P07 | Adoption | fiche P07 | coller le prompt | 40 min |
| P08 | Contrôle de banc | fiche P08 | coller le prompt | 1 h |
| P09 | Règle sur les preuves | fiche P09 | **énoncer la règle** en collant le prompt | 15 min |
| P10 | Preuve réelle | fiche P10 | coller le prompt, rester joignable | 40 min |
| P11 | L07.1 | fiche P11 | coller le prompt | 30 min |
| P12 | Fusion, dernier lot | fiche P12 | **confirmer les fusions à l'écran** | 15 min |

Après P12, la clôture du §5 : coller son prompt, **confirmer la fusion à l'écran**, 15 min.

Avant chaque lot, le superviseur note `BASE` : `git -C <S>/repo rev-parse origin/mca-361-protections-banc`.

## 3. L'entrée de supervision

Après chaque lot vérifié, au fil d'MCA-361, un paragraphe par ligne : titre `## AAAA-MM-JJ HH:MM — Claude (Opus 5.5, supervision)`, le lot, `BASE`, la tête livrée, la machine, chaque contrôle en commande → résultat, ce qui n'a pas été rejoué. Contrôle des règles, commit `MCA-361 : supervision P0n, résultat vérifié`, push. Un constat d'écart ne valide pas le lot.

## 4. Les lots

### P01 — Cache

**Prérequis** : fusion présente (`git -C <S>/repo merge-base --is-ancestor 40c0229 origin/mca-361-protections-banc`) ; plan et supervision poussés ; aucune question ouverte au fil, les questions 5 et 6 étant réglées (`plan.md` §0.8) ; moteur arrêté, ou `kiac get clusters | grep -E '^mca-fast-[12] '` à deux lignes `0/2 stopped` ; `arch -x86_64 /usr/bin/true ; echo EXIT=$?` rend `EXIT=0`.

```text
Tu es l'IA d'exécution d'MCA-361 (protéger les plateformes d'essai), lot P01 : remettre le cache d'images à niveau. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/gitops-test-fast-1, branche mca-361-protections-banc. Tu ne lis et n'écris que dans ce dossier et dans /tmp. Jamais gitops-test-fast-2, jamais /Users/fire/code/projects/arm/3/mca, jamais un clone du superviseur.

Dossier de départ : ta session peut démarrer ailleurs, cela ne déplace pas le travail. Dirige toutes tes commandes vers ce dossier, avec le paramètre de dossier de l'outil, sinon par « cd /Users/fire/code/projects/arm/gitops-test-fast-1 && … » dans chaque appel : un cd ne persiste pas. Tes deux premières commandes : pwd -P ; git status --short. Attendu : ce chemin, aucune ligne. Puis git fetch --all --prune ; git switch mca-361-protections-banc ; git pull --ff-only ; git branch --show-current. Attendu : mca-361-protections-banc. Le switch crée la branche locale si elle manque, et ne change rien sinon. Puis pgrep -fl 'check_al[l]\.sh|offline_images_downloa[d]|mca-init-day[0]|platform_mc[a]' : attendu aucune ligne. Tout autre résultat à l'un de ces contrôles est un arrêt : décris le fait, aucun repli dans un autre clone. Ne demande pas « ici ou ailleurs » : ce prompt fixe le dossier. Ce prompt te confie ce dossier : ne cherche pas d'autres sessions d'agents, leur présence n'est pas un arrêt (plan.md §0.8).

Outils : des commandes shell et l'écriture de fichiers te suffisent, aucun outil particulier n'est exigé : ni délai réglable, ni outil de suivi (plan.md §0.5). Un refus du bac à sable de ton outil n'est pas un écart au plan : redemande la même commande avec la permission nécessaire (plan.md §0.8).

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md ; les fichiers .claude/skills/<nom>/SKILL.md de commit-and-push, doc-check et issue-workflow ; dans issues/present/0361 : issue.md, la dernière entrée de comments.md, research.md §4 et §5, plan.md §0 et la fiche P01.

Accord de l'utilisateur : « J'autorise l'exécution du lot P01 du plan d'MCA-361 : mettre ce dossier sur la branche mca-361-protections-banc, démarrer le moteur container, reconstruire le cache de .local/offline-images/ par le script 1 sans option, ce qui retire l'archive périmée de repair-node, puis jouer le contrôle complet, et rien d'autre. »

Travail : vérifie d'abord l'entrée de la fiche, Rosetta comprise. Puis exécute les étapes 1 à 7 de la fiche P01 dans l'ordre, sans en changer une commande. Le script 1 et C8 partent détachés, par les commandes de la fiche et de plan.md §0.2 ; tu les suis selon plan.md §0.5 jusqu'à la ligne FIN EXIT=, sans les interrompre, sans autre option, et tu ne rends pas la main avant. Une seule image doit être reconstruite, repair-node, src-bc8607e4cf8b3132.

Règles :
- Un sujet = un commit « MCA-361 : … » de 72 caractères au plus, avec la ligne Co-Authored-By de ton modèle, poussé aussitôt (garde-fou de .claude/skills/commit-and-push/SKILL.md).
- Ce lot ne touche que issue.md et comments.md : pas de code. C8 de plan.md §0.2 se joue quand même, tel quel, comme preuve : il déroge à AGENTS.md §3 par l'accord ci-dessus. Exigé : FIN EXIT=0, précédée de TOUS LES CONTRÔLES SONT VERTS.
- Avant le commit : plan.md §0.3, CONFORMES et git diff --check.
- Interdits de plan.md §0.6. Ne démarre aucune plateforme. Le moteur reste démarré à la fin du lot.
- Le fil s'écrit une seule fois, à la fin du lot ou à l'arrêt (plan.md §0.7) : une entrée, titre de plan.md §0.7 (ton vrai nom, ton vrai modèle, l'heure lue par la commande date), un paragraphe par ligne, commande → résultat, avec la machine, le cluster et le commit. Pendant le lot, tes relevés vont dans .local/state/mca361-p01-notes.txt, ignoré par git.
- Si la réalité contredit le plan : arrête-toi, écris le constat au fil, pose la question au format de .claude/skills/user-arbitration/SKILL.md, numérotée à la suite du fil. Pas de correctif improvisé.
- À la fin comme à tout arrêt : commit et push avant de rendre la main ; git status --short et git log @{u}.. vides, dits dans le compte rendu.

Vérifiable à la fin : un commit « MCA-361 : cache à niveau, repair-node src-bc8607e4cf8b3132 » ; test_download_script_helpers.sh à EXIT=0 ; C8 à FIN EXIT=0 ; journal du script 1 dans .local/state/mca361-p01-cache.log ; case du cache cochée.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** :

1. CP. Attendu : seuls `issue.md` et `comments.md`.
2. `awk -F'\t' '$1=="LOCALIMAGE"' /Users/fire/code/projects/arm/gitops-test-fast-1/.local/offline-images/versions.lock`. Attendu : `repair-node` à `src-bc8607e4cf8b3132` ; `controller` à `src-09976d22dc11c6fa`, `ci-tools` à `src-5ff87e700bb5d6ea`, `sonar-scanner` à `src-25f13d58a76ab953`.
3. Dans `<S>/repo` : `bash -c 'export MCA_SOURCE_ONLY=1; source bin/offline_images_download_script_kiac_mca.sh >/dev/null; hash_for repair-node'`. Attendu : `bc8607e4cf8b3132`.
4. `grep -acE 'archive d.une ancienne version retirée : docker.io_local_mca-repair-node_src-5cb816044d6215a7.tar|=== CACHE PRÊT ===|^FIN EXIT=0' /Users/fire/code/projects/arm/gitops-test-fast-1/.local/state/mca361-p01-cache.log`. Attendu : `3`.
5. Lire le journal du C8 cité au fil : `grep -aE '^FIN EXIT=|ÉCHEC|VERTS|^Ran ' <journal>`. Attendu : aucune ligne `ÉCHEC`, `TOUS LES CONTRÔLES SONT VERTS`, `FIN EXIT=0`.
6. `kiac get clusters | grep -E '^mca-fast-[12] '`. Attendu : deux lignes `0/2 stopped`.

### P02 — Échec visible

**Prérequis** : P01 accepté au fil ; `BASE` noté.

```text
Tu es l'IA d'exécution d'MCA-361 (protéger les plateformes d'essai), lot P02 : un échec du contrôle complet se voit dès qu'il survient. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/gitops-test-fast-1, branche mca-361-protections-banc. Tu ne lis et n'écris que dans ce dossier et dans /tmp. Jamais gitops-test-fast-2, jamais /Users/fire/code/projects/arm/3/mca, jamais un clone du superviseur.

Dossier de départ : ta session peut démarrer ailleurs, cela ne déplace pas le travail. Dirige toutes tes commandes vers ce dossier, avec le paramètre de dossier de l'outil, sinon par « cd /Users/fire/code/projects/arm/gitops-test-fast-1 && … » dans chaque appel : un cd ne persiste pas. Tes trois premières commandes : pwd -P ; git branch --show-current ; git status --short. Attendu : ce chemin, mca-361-protections-banc, aucune ligne. Puis git fetch --all --prune et git pull --ff-only. Puis pgrep -fl 'check_al[l]\.sh|offline_images_downloa[d]|mca-init-day[0]|platform_mc[a]' : attendu aucune ligne. Tout autre résultat à l'un de ces contrôles est un arrêt : décris le fait, aucun repli dans un autre clone. Ne demande pas « ici ou ailleurs » : ce prompt fixe le dossier. Ce prompt te confie ce dossier : ne cherche pas d'autres sessions d'agents, leur présence n'est pas un arrêt (plan.md §0.8).

Outils : des commandes shell et l'écriture de fichiers te suffisent, aucun outil particulier n'est exigé : ni délai réglable, ni outil de suivi (plan.md §0.5). Un refus du bac à sable de ton outil n'est pas un écart au plan : redemande la même commande avec la permission nécessaire (plan.md §0.8).

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md ; les fichiers .claude/skills/<nom>/SKILL.md de commit-and-push, doc-check et issue-workflow ; dans issues/present/0361 : issue.md, la dernière entrée de comments.md, research.md §6, design.md §2, plan.md §0 et la fiche P02, implementation-spec.md « Mode d’emploi commun » et section P02.

Accord de l'utilisateur : « J'autorise l'exécution du lot P02 du plan d'MCA-361 (échec visible aussitôt), avec ses tests et ses documents, et rien d'autre. »

Travail : note BASE=$(git rev-parse HEAD) dans tes relevés, et réécris ce SHA en clair à chaque appel. Applique la fiche P02 de plan.md, dans l'ordre, sans en changer une commande : le patch de code et le patch de documents par la commande de la fiche, puis chaque preuve de la fiche, puis C8, puis la fin de lot de plan.md §0.7. Référence : implementation-spec.md, « Mode d’emploi commun » et section P02. Si git apply --check échoue, arrête-toi et consigne le constat : aucune adaptation ni application partielle. Aucun comportement, aucune assertion, aucun texte de document à inventer ou à assouplir.

Règles :
- Un sujet = un commit « MCA-361 : … » de 72 caractères au plus, avec la ligne Co-Authored-By de ton modèle, poussé aussitôt (garde-fou de .claude/skills/commit-and-push/SKILL.md).
- Avant le commit : C8 de plan.md §0.2, tel quel, détaché, sans l'interrompre. Exigé : FIN EXIT=0, précédée de TOUS LES CONTRÔLES SONT VERTS. Cite cette ligne. Pas de --cible : le code vient d'un patch essayé.
- Chaque nouveau test est prouvé en échec sans le code, plan.md §0.4, avant le commit ; le test du drapeau d'arrêt par mutation. L'incident rejoué de la fiche se joue lui aussi avant le commit. Note chaque preuve dans tes relevés, puis au fil.
- Avant le commit : plan.md §0.3. Les documents sont ceux du patch de documents : la recherche de la skill doc-check a été faite pour ce lot, il n'y a rien d'autre à chercher ni à rédiger. all-commands.md est lu par le code : C8 s'applique.
- Interdits de plan.md §0.6. Aucune plateforme, aucun changement de cache.
- Le fil s'écrit une seule fois, à la fin du lot ou à l'arrêt (plan.md §0.7) : une entrée, titre de plan.md §0.7 (ton vrai nom, ton vrai modèle, l'heure lue par la commande date), un paragraphe par ligne, commande → résultat, avec la machine, le cluster et le commit. Pendant le lot, tes relevés vont dans .local/state/mca361-p02-notes.txt, ignoré par git.
- Si la réalité contredit le plan : arrête-toi, écris le constat au fil, pose la question au format de .claude/skills/user-arbitration/SKILL.md, numérotée à la suite du fil. Pas de correctif improvisé.
- À la fin comme à tout arrêt : commit et push avant de rendre la main ; git status --short et git log @{u}.. vides, dits dans le compte rendu.

Vérifiable à la fin : commit « MCA-361 : un échec du contrôle complet se voit aussitôt » ; essai de la fiche : VU APRÈS N s avec N < 60, une seule ligne ÉCHEC IMMÉDIAT, celle de test_download_script_helpers.sh, puis INTERROMPU ; C8 FIN EXIT=0 ; case cochée.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** :

1. CP. Attendu : `code/mca/tools/lancer_controles.py`, `code/tests/test_lancer_controles.py`, `docs/testing/strategy.md`, `docs/manuals/commands/all-commands.md`, `issue.md`, `comments.md`.
2. Dans `<S>/repo`, après `git pull --ff-only` : `PYTHONPATH=code/tests python3 -m unittest test_lancer_controles.EchecImmediatTests`. Attendu : `Ran 4 tests`, `OK`.
3. Lire `test_un_echec_est_annonce_pendant_qu_un_autre_controle_tourne` : il doit attendre un fichier, sans `sleep` de synchronisation côté test.
4. RC8. Le journal ne doit contenir aucune ligne `ÉCHEC IMMÉDIAT`.
5. Rejouer l'essai de la fiche P02 avec `Q` tiré de `<S>/repo` au lieu de fast-1, la carte de `<S>/repo/.local/test-tmp/` laissée par RC8, et sans les deux lignes `git diff HEAD` et `git -C "$Q/repo" apply`, le lot étant commité. Attendu : `VU APRÈS N s`, N inférieur à 60 ; une seule ligne `ÉCHEC IMMÉDIAT`, celle de `test_download_script_helpers.sh` ; `INTERROMPU`.

**Complément de contrôle** : `git apply --reverse --check issues/present/0361/p02.patch` et `git apply --reverse --check issues/present/0361/p02-docs.patch` doivent réussir sur la livraison du lot ; reprendre les sorties exactes et les mutations de `implementation-spec.md`, P02.

### P03 — Durée de la suite

**Prérequis** : P02 accepté ; `prepare-scenarios-baseline.txt` présent dans le dossier de l'issue ; `BASE` noté.

```text
Tu es l'IA d'exécution d'MCA-361 (protéger les plateformes d'essai), lot P03 : découper code/tests/test_gitops_prepare.sh en parties parallèles sans perdre une assertion. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/gitops-test-fast-1, branche mca-361-protections-banc. Tu ne lis et n'écris que dans ce dossier et dans /tmp. Jamais gitops-test-fast-2, jamais /Users/fire/code/projects/arm/3/mca, jamais un clone du superviseur.

Dossier de départ : ta session peut démarrer ailleurs, cela ne déplace pas le travail. Dirige toutes tes commandes vers ce dossier, avec le paramètre de dossier de l'outil, sinon par « cd /Users/fire/code/projects/arm/gitops-test-fast-1 && … » dans chaque appel : un cd ne persiste pas. Tes trois premières commandes : pwd -P ; git branch --show-current ; git status --short. Attendu : ce chemin, mca-361-protections-banc, aucune ligne. Puis git fetch --all --prune et git pull --ff-only. Puis pgrep -fl 'check_al[l]\.sh|offline_images_downloa[d]|mca-init-day[0]|platform_mc[a]' : attendu aucune ligne. Tout autre résultat à l'un de ces contrôles est un arrêt : décris le fait, aucun repli dans un autre clone. Ne demande pas « ici ou ailleurs » : ce prompt fixe le dossier. Ce prompt te confie ce dossier : ne cherche pas d'autres sessions d'agents, leur présence n'est pas un arrêt (plan.md §0.8).

Outils : des commandes shell et l'écriture de fichiers te suffisent, aucun outil particulier n'est exigé : ni délai réglable, ni outil de suivi (plan.md §0.5). Un refus du bac à sable de ton outil n'est pas un écart au plan : redemande la même commande avec la permission nécessaire (plan.md §0.8).

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md ; les fichiers .claude/skills/<nom>/SKILL.md de commit-and-push, doc-check et issue-workflow ; dans issues/present/0361 : issue.md, la dernière entrée de comments.md, research.md §7, design.md §3, plan.md §0 et la fiche P03, implementation-spec.md « Mode d’emploi commun » et section P03.

Accord de l'utilisateur : « J'autorise l'exécution du lot P03 du plan d'MCA-361 (durée de test_gitops_prepare.sh), avec ses tests et ses documents, et rien d'autre. »

Travail : note BASE=$(git rev-parse HEAD) dans tes relevés, et réécris ce SHA en clair à chaque appel. Applique la fiche P03 de plan.md, dans l'ordre, sans en changer une commande : le patch de code et le patch de documents par la commande de la fiche, puis chaque preuve de la fiche, puis C8, puis la fin de lot de plan.md §0.7. Référence : implementation-spec.md, « Mode d’emploi commun » et section P03. Si git apply --check échoue, arrête-toi et consigne le constat : aucune adaptation ni application partielle. Aucun comportement, aucune assertion, aucun texte de document à inventer ou à assouplir.

Règles :
- Un sujet = un commit « MCA-361 : … » de 72 caractères au plus, avec la ligne Co-Authored-By de ton modèle, poussé aussitôt (garde-fou de .claude/skills/commit-and-push/SKILL.md).
- Avant le commit : C8 de plan.md §0.2, tel quel, détaché, sans l'interrompre. Exigé : FIN EXIT=0, précédée de TOUS LES CONTRÔLES SONT VERTS. Cite cette ligne. Pas de --cible : le code vient d'un patch essayé.
- Les preuves de la fiche sont obligatoires avant le commit : corps inchangé, mêmes scénarios, durée, preuves en échec. Note chaque résultat dans tes relevés, puis au fil. Une ligne de test touchée, ou un scénario manquant, est un arrêt. Si la machine porte une autre charge, une durée au-dessus de 300 s n'est pas un arrêt : note-la.
- Avant le commit : plan.md §0.3. Les documents sont ceux du patch de documents : la recherche de la skill doc-check a été faite pour ce lot, il n'y a rien d'autre à chercher ni à rédiger.
- Interdits de plan.md §0.6. Aucune plateforme, aucun changement de cache.
- Le fil s'écrit une seule fois, à la fin du lot ou à l'arrêt (plan.md §0.7) : une entrée, titre de plan.md §0.7 (ton vrai nom, ton vrai modèle, l'heure lue par la commande date), un paragraphe par ligne, commande → résultat, avec la machine, le cluster et le commit. Pendant le lot, tes relevés vont dans .local/state/mca361-p03-notes.txt, ignoré par git.
- Si la réalité contredit le plan : arrête-toi, écris le constat au fil, pose la question au format de .claude/skills/user-arbitration/SKILL.md, numérotée à la suite du fil. Pas de correctif improvisé.
- À la fin comme à tout arrêt : commit et push avant de rendre la main ; git status --short et git log @{u}.. vides, dits dans le compte rendu.

Vérifiable à la fin : commit « MCA-361 : test_gitops_prepare en parties parallèles » ; suite seule sous 300 s ; diff des scénarios vide, 109 lignes ; C8 FIN EXIT=0 ; case cochée.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** :

1. CP. Attendu : `code/tests/test_gitops_prepare.sh`, `code/tests/test_gitops_prepare_parts.py`, `bin/check_all.sh`, `docs/testing/strategy.md`, `docs/architecture/inventory.md`, `docs/manuals/commands/all-commands.md`, `issue.md`, `comments.md`.
2. Corps inchangé, dans `<S>/repo` :

   ```bash
   git show <BASE>:code/tests/test_gitops_prepare.sh > /tmp/mca361-sup-avant.sh
   grep -v '^ *#@parts: ' code/tests/test_gitops_prepare.sh > /tmp/mca361-sup-apres.sh
   diff /tmp/mca361-sup-avant.sh /tmp/mca361-sup-apres.sh | grep '^<'
   ```

   Attendu : une seule ligne, `< python3 - <<'PY'`, celle du second programme.
3. Assertions : `python3 -c "import re,sys; print(len(re.findall(r'\bassert\b', open('code/tests/test_gitops_prepare.sh').read())))"`. Attendu : `173`.
4. Durée et scénarios :

   ```bash
   L=$(mktemp /tmp/mca361-sup-prepare.XXXXXX); echo "LOG=$L"
   python3 -c "import subprocess as s,sys; s.Popen(['/bin/bash','-c',sys.argv[1]],stdin=s.DEVNULL,stdout=open(sys.argv[2],'wb'),stderr=s.STDOUT,start_new_session=True)" '/usr/bin/time -p env -u CLUSTER_NAME -u KUBE_CONTEXT bash code/tests/test_gitops_prepare.sh ; echo "FIN EXIT=$?"' "$L"
   ```

   Suivre selon `plan.md` §0.5, puis, `<LOG>` étant le chemin affiché :

   ```bash
   grep -aE '^real|^PARTIE|^TOUTES|^FIN EXIT=' <LOG>
   grep -aE '^SCÉNARIO|^  faute ' <LOG> | LC_ALL=C sort > /tmp/mca361-sup-apres.txt
   sed -E 's/^ *[0-9.]+  //' issues/present/0361/prepare-scenarios-baseline.txt | grep -E '^SCÉNARIO|^  faute ' | LC_ALL=C sort > /tmp/mca361-sup-ref.txt
   diff /tmp/mca361-sup-ref.txt /tmp/mca361-sup-apres.txt ; echo EXIT=$?
   wc -l /tmp/mca361-sup-ref.txt /tmp/mca361-sup-apres.txt
   ```

   Attendu : `FIN EXIT=0`, `EXIT=0` au `diff`, neuf lignes `PARTIE … : OK`, `TOUTES LES PARTIES…`, `real` sous 300, 109 lignes de chaque côté.
5. Une partie en échec fait échouer la suite : dans une copie `git clone -q <S>/repo <S>/mut`, insérer `        assert False` juste après la ligne `        #@parts: final-preuves`, puis lancer détaché : `python3 -c "import subprocess as s,sys; s.Popen(['/bin/bash','-c',sys.argv[1]],stdin=s.DEVNULL,stdout=open(sys.argv[2],'wb'),stderr=s.STDOUT,start_new_session=True)" 'bash <S>/mut/code/tests/test_gitops_prepare.sh ; echo "FIN EXIT=$?"' /tmp/mca361-sup-mut.log`. Attendu : `FIN EXIT=1`, ligne `PARTIE final-preuves : ÉCHEC`.
6. `bash code/tests/test_gitops_prepare.sh --part inconnue ; echo EXIT=$?`. Attendu : `EXIT=2`.
7. Décision 8.1 : pas de RC8 ici, il se joue une seule fois, à la fin de P08.

**Complément de contrôle** : `git apply --reverse --check issues/present/0361/p03.patch` et `git apply --reverse --check issues/present/0361/p03-docs.patch` doivent réussir sur la livraison du lot.

### Chaîne P04 à P08

Décision 8.1 : un seul prompt pour ces cinq lots. Les fiches P04 à P08 ci-dessous restent la référence de leurs contrôles.

**Prérequis** : P03 accepté ; `BASE` noté, tête de la branche avant P04.

```text
Tu es l'IA d'exécution d'MCA-361 (protéger les plateformes d'essai), lots P04, P05, P06, P07 et P08 enchaînés, dans cet ordre. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/gitops-test-fast-1, branche mca-361-protections-banc. Tu ne lis et n'écris que dans ce dossier et dans /tmp. Jamais gitops-test-fast-2, jamais /Users/fire/code/projects/arm/3/mca, jamais un clone du superviseur.

Dossier de départ : ta session peut démarrer ailleurs, cela ne déplace pas le travail. Dirige toutes tes commandes vers ce dossier, avec le paramètre de dossier de l'outil, sinon par « cd /Users/fire/code/projects/arm/gitops-test-fast-1 && … » dans chaque appel : un cd ne persiste pas. Tes trois premières commandes : pwd -P ; git branch --show-current ; git status --short. Attendu : ce chemin, mca-361-protections-banc, aucune ligne. Puis git fetch --all --prune et git pull --ff-only. Puis pgrep -fl 'check_al[l]\.sh|offline_images_downloa[d]|mca-init-day[0]|platform_mc[a]' : attendu aucune ligne. Tout autre résultat à l'un de ces contrôles est un arrêt : décris le fait, aucun repli dans un autre clone. Ne demande pas « ici ou ailleurs » : ce prompt fixe le dossier. Ce prompt te confie ce dossier : ne cherche pas d'autres sessions d'agents, leur présence n'est pas un arrêt (plan.md §0.8).

Outils : des commandes shell et l'écriture de fichiers te suffisent, aucun outil particulier n'est exigé : ni délai réglable, ni outil de suivi (plan.md §0.5). Un refus du bac à sable de ton outil n'est pas un écart au plan : redemande la même commande avec la permission nécessaire (plan.md §0.8).

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md ; .claude/rules/docs-read-by-code.md ; les fichiers .claude/skills/<nom>/SKILL.md de commit-and-push, doc-check et issue-workflow ; dans issues/present/0361 : issue.md, la dernière entrée de comments.md, plan.md §0, implementation-spec.md « Mode d’emploi commun ». Puis, au début de chaque lot, sa fiche de plan.md, sa section de implementation-spec.md, et dans research.md et design.md : P04 §8.1 et §5 ; P05 §8.2 et §6 ; P06 §8.3 et §7 ; P07 §8.4 et §8 ; P08 §8.5 et §9.

Accord de l'utilisateur : « J'autorise l'exécution des lots P04 à P08 du plan d'MCA-361, enchaînés dans cet ordre : P04 (garde de la remise à zéro de demo-app), P05 (rattachement d'un orphelin Woodpecker), P06 (contrôle du webhook et du rattachement par --verify), P07 (--adopt-platform démarre une plateforme arrêtée sans reçu sur confirmation du nom exact, lit sa trace et refuse si elle appartient à un autre dossier, avec le changement du contrat C1 d'MCA-354), P08 (contrôle de banc en lecture seule), avec leurs tests et leurs documents, et rien d'autre. »

Travail, pour chaque lot, dans l'ordre : note BASE=$(git rev-parse HEAD) dans tes relevés, et réécris ce SHA en clair à chaque appel. Applique la fiche du lot de plan.md, dans l'ordre, sans en changer une commande : le patch de code et le patch de documents par la commande de la fiche, puis chaque preuve de la fiche, puis C8, puis la fin de lot de plan.md §0.7 ; pour P08, la fin de lot propre à sa fiche. Référence : implementation-spec.md, « Mode d’emploi commun » et section du lot. Si git apply --check échoue, arrête-toi et consigne le constat : aucune adaptation ni application partielle. Aucun comportement, aucune assertion, aucun texte de document à inventer ou à assouplir. Quand un lot est commité et poussé, C8 vert, passe au suivant sans attendre de réponse.

Règles :
- Un sujet = un commit « MCA-361 : … » de 72 caractères au plus, avec la ligne Co-Authored-By de ton modèle, poussé aussitôt (garde-fou de .claude/skills/commit-and-push/SKILL.md). Sujets exacts : ceux des fiches.
- Avant chaque commit de lot : C8 de plan.md §0.2, tel quel, détaché, sans l'interrompre. Exigé : FIN EXIT=0, précédée de TOUS LES CONTRÔLES SONT VERTS. Cite cette ligne. Pas de --cible : le code vient d'un patch essayé.
- Chaque nouveau test est prouvé en échec sans le code, plan.md §0.4, avant le commit. Pour P08, l'outil n'existant pas avant ce lot, chaque contrôle se prouve par mutation : plan.md §0.4 et implementation-spec.md, P08. Note chaque preuve dans tes relevés, puis au fil.
- Avant chaque commit : plan.md §0.3. Les documents sont ceux du patch de documents : la recherche de la skill doc-check a été faite pour ces lots, il n'y a rien d'autre à chercher ni à rédiger. all-commands.md est lu par le code. Les inscriptions de bin/check_all.sh sont dans le patch de P08.
- Cases d'« Attendu » : coche celles de P04 et P05. Ne coche pas celles de P06, P07 et P08 : elles se cochent à P10, après la preuve réelle.
- Interdits de plan.md §0.6. Aucune plateforme, aucune remise à zéro réelle, aucun changement de cache : les tests utilisent des doubles. À P08, tu peux lancer l'outil sur le banc réel, plateformes arrêtées : il ne démarre rien.
- Le fil : une entrée par lot, à la fin du lot ou à l'arrêt (plan.md §0.7), titre de plan.md §0.7 (ton vrai nom, ton vrai modèle, l'heure lue par la commande date), un paragraphe par ligne, commande → résultat, avec la machine, le cluster et le commit. Pendant un lot, tes relevés vont dans .local/state/mca361-p0N-notes.txt, N étant le numéro du lot, ignoré par git.
- Au premier échec, ou si la réalité contredit le plan : arrête-toi, ne commence pas le lot suivant, retire le lot en cours s'il n'est pas commité par git apply --reverse, écris le constat au fil, pose la question au format de .claude/skills/user-arbitration/SKILL.md, numérotée à la suite du fil. Les lots déjà commités restent acquis. Pas de correctif improvisé.
- À la fin comme à tout arrêt : commit et push avant de rendre la main ; git status --short et git log @{u}.. vides, dits dans le compte rendu.

Vérifiable à la fin : commits « MCA-361 : la remise à zéro confirme Woodpecker avant Forgejo », « MCA-361 : rattacher un enregistrement Woodpecker orphelin », « MCA-361 : --verify contrôle webhook et rattachement Woodpecker », « MCA-361 : --adopt-platform démarre une plateforme sans reçu », « MCA-361 : contrôle de banc en lecture seule », « MCA-361 : contrôle de banc relevé au fil » ; cas verts 7, 6, 8, 10 et 24 ; C8 FIN EXIT=0 pour chaque lot ; BANC : GO sur le banc réel arrêté ; cases de P04 et P05 cochées.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas P09 ni P10.
```

**Vérification du superviseur** : les contrôles des fiches P04 à P08 ci-dessous, lot par lot, `<BASE>` étant le parent du commit du lot, puis RC8 une seule fois, sur la tête livrée. Chaque contrôle de portée se fait commit par commit.

### P04 — Remise à zéro

**Prérequis** : P03 accepté ; `BASE` noté.

```text
Tu es l'IA d'exécution d'MCA-361 (protéger les plateformes d'essai), lot P04 : la remise à zéro confirme Woodpecker avant de supprimer le dépôt Forgejo de demo-app. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/gitops-test-fast-1, branche mca-361-protections-banc. Tu ne lis et n'écris que dans ce dossier et dans /tmp. Jamais gitops-test-fast-2, jamais /Users/fire/code/projects/arm/3/mca, jamais un clone du superviseur.

Dossier de départ : ta session peut démarrer ailleurs, cela ne déplace pas le travail. Dirige toutes tes commandes vers ce dossier, avec le paramètre de dossier de l'outil, sinon par « cd /Users/fire/code/projects/arm/gitops-test-fast-1 && … » dans chaque appel : un cd ne persiste pas. Tes trois premières commandes : pwd -P ; git branch --show-current ; git status --short. Attendu : ce chemin, mca-361-protections-banc, aucune ligne. Puis git fetch --all --prune et git pull --ff-only. Puis pgrep -fl 'check_al[l]\.sh|offline_images_downloa[d]|mca-init-day[0]|platform_mc[a]' : attendu aucune ligne. Tout autre résultat à l'un de ces contrôles est un arrêt : décris le fait, aucun repli dans un autre clone. Ne demande pas « ici ou ailleurs » : ce prompt fixe le dossier. Ce prompt te confie ce dossier : ne cherche pas d'autres sessions d'agents, leur présence n'est pas un arrêt (plan.md §0.8).

Outils : des commandes shell et l'écriture de fichiers te suffisent, aucun outil particulier n'est exigé : ni délai réglable, ni outil de suivi (plan.md §0.5). Un refus du bac à sable de ton outil n'est pas un écart au plan : redemande la même commande avec la permission nécessaire (plan.md §0.8).

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md ; les fichiers .claude/skills/<nom>/SKILL.md de commit-and-push, doc-check et issue-workflow ; dans issues/present/0361 : issue.md, la dernière entrée de comments.md, research.md §8.1, design.md §5, plan.md §0 et la fiche P04, implementation-spec.md « Mode d’emploi commun » et section P04.

Accord de l'utilisateur : « J'autorise l'exécution du lot P04 du plan d'MCA-361 (garde de la remise à zéro de demo-app), avec ses tests et ses documents, et rien d'autre. »

Travail : note BASE=$(git rev-parse HEAD) dans tes relevés, et réécris ce SHA en clair à chaque appel. Applique la fiche P04 de plan.md, dans l'ordre, sans en changer une commande : le patch de code et le patch de documents par la commande de la fiche, puis chaque preuve de la fiche, puis C8, puis la fin de lot de plan.md §0.7. Référence : implementation-spec.md, « Mode d’emploi commun » et section P04. Si git apply --check échoue, arrête-toi et consigne le constat : aucune adaptation ni application partielle. Aucun comportement, aucune assertion, aucun texte de document à inventer ou à assouplir.

Règles :
- Un sujet = un commit « MCA-361 : … » de 72 caractères au plus, avec la ligne Co-Authored-By de ton modèle, poussé aussitôt (garde-fou de .claude/skills/commit-and-push/SKILL.md).
- Avant le commit : C8 de plan.md §0.2, tel quel, détaché, sans l'interrompre. Exigé : FIN EXIT=0, précédée de TOUS LES CONTRÔLES SONT VERTS. Cite cette ligne. Pas de --cible : le code vient d'un patch essayé.
- Chaque nouveau test est prouvé en échec sans le code, plan.md §0.4, avant le commit. Note la preuve dans tes relevés, puis au fil.
- Avant le commit : plan.md §0.3. Les documents sont ceux du patch de documents : la recherche de la skill doc-check a été faite pour ce lot, il n'y a rien d'autre à chercher ni à rédiger.
- Interdits de plan.md §0.6. Aucune plateforme, aucune remise à zéro réelle.
- Le fil s'écrit une seule fois, à la fin du lot ou à l'arrêt (plan.md §0.7) : une entrée, titre de plan.md §0.7 (ton vrai nom, ton vrai modèle, l'heure lue par la commande date), un paragraphe par ligne, commande → résultat, avec la machine, le cluster et le commit. Pendant le lot, tes relevés vont dans .local/state/mca361-p04-notes.txt, ignoré par git.
- Si la réalité contredit le plan : arrête-toi, écris le constat au fil, pose la question au format de .claude/skills/user-arbitration/SKILL.md, numérotée à la suite du fil. Pas de correctif improvisé.
- À la fin comme à tout arrêt : commit et push avant de rendre la main ; git status --short et git log @{u}.. vides, dits dans le compte rendu.

Vérifiable à la fin : commit « MCA-361 : la remise à zéro confirme Woodpecker avant Forgejo » ; sept cas au test ; preuve sur BASE avec des lignes KO ; C8 FIN EXIT=0 ; case cochée.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** :

1. CP. Attendu : `bin/acceptance_mca.sh`, `code/tests/test_recette_helpers.sh`, `docs/testing/strategy.md`, `docs/manuals/commands/all-commands.md`, `issue.md`, `comments.md`.
2. `git diff <BASE> origin/mca-361-protections-banc -- bin/acceptance_mca.sh | grep -c '^+.*wp DELETE'`. Attendu : `1`, la même ligne réécrite. `git diff <BASE> origin/mca-361-protections-banc -- bin/acceptance_mca.sh | grep -c '^-.*wp DELETE'`. Attendu : `1`. Aucun `DELETE` nouveau.
3. Rien hors de `demo_app_a_neuf` : `git diff -U0 <BASE> origin/mca-361-protections-banc -- bin/acceptance_mca.sh | grep '^@@'`. Attendu : un seul bloc, dans `demo_app_a_neuf`.
4. `bash code/tests/test_recette_helpers.sh > /tmp/mca361-sup-p04.log 2>&1 ; echo EXIT=$?`. Attendu : `EXIT=0`, `LES TESTS DU KIT DE RECETTE RÉUSSISSENT`.
5. Preuve indépendante : plan §0.4 depuis `<S>/repo` sur `<BASE>`, avec le test livré. Attendu : `EXIT=1`, des `KO` pour `sans-jeton`, `lecture-500`, `injoignable`, `retrait-refuse`, `retrait-sans-effet`, `retire`, `absent`.
6. Décision 8.1 : pas de RC8 ici, il se joue une seule fois, à la fin de P08.

**Complément de contrôle** : `git apply --reverse --check issues/present/0361/p04.patch` et `git apply --reverse --check issues/present/0361/p04-docs.patch` doivent réussir sur la livraison du lot ; reprendre les sorties exactes et les mutations de `implementation-spec.md`, P04.

### P05 — Orphelin réparé

**Prérequis** : P04 accepté ; `BASE` noté.

```text
Tu es l'IA d'exécution d'MCA-361 (protéger les plateformes d'essai), lot P05 : activate_woodpecker_repo rattache un enregistrement actif orphelin, sans suppression. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/gitops-test-fast-1, branche mca-361-protections-banc. Tu ne lis et n'écris que dans ce dossier et dans /tmp. Jamais gitops-test-fast-2, jamais /Users/fire/code/projects/arm/3/mca, jamais un clone du superviseur.

Dossier de départ : ta session peut démarrer ailleurs, cela ne déplace pas le travail. Dirige toutes tes commandes vers ce dossier, avec le paramètre de dossier de l'outil, sinon par « cd /Users/fire/code/projects/arm/gitops-test-fast-1 && … » dans chaque appel : un cd ne persiste pas. Tes trois premières commandes : pwd -P ; git branch --show-current ; git status --short. Attendu : ce chemin, mca-361-protections-banc, aucune ligne. Puis git fetch --all --prune et git pull --ff-only. Puis pgrep -fl 'check_al[l]\.sh|offline_images_downloa[d]|mca-init-day[0]|platform_mc[a]' : attendu aucune ligne. Tout autre résultat à l'un de ces contrôles est un arrêt : décris le fait, aucun repli dans un autre clone. Ne demande pas « ici ou ailleurs » : ce prompt fixe le dossier. Ce prompt te confie ce dossier : ne cherche pas d'autres sessions d'agents, leur présence n'est pas un arrêt (plan.md §0.8).

Outils : des commandes shell et l'écriture de fichiers te suffisent, aucun outil particulier n'est exigé : ni délai réglable, ni outil de suivi (plan.md §0.5). Un refus du bac à sable de ton outil n'est pas un écart au plan : redemande la même commande avec la permission nécessaire (plan.md §0.8).

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md ; les fichiers .claude/skills/<nom>/SKILL.md de commit-and-push, doc-check et issue-workflow ; dans issues/present/0361 : issue.md, la dernière entrée de comments.md, research.md §8.2, design.md §6, plan.md §0 et la fiche P05, implementation-spec.md « Mode d’emploi commun » et section P05.

Accord de l'utilisateur : « J'autorise l'exécution du lot P05 du plan d'MCA-361 (rattachement d'un orphelin Woodpecker), avec ses tests et ses documents, et rien d'autre. »

Travail : note BASE=$(git rev-parse HEAD) dans tes relevés, et réécris ce SHA en clair à chaque appel. Applique la fiche P05 de plan.md, dans l'ordre, sans en changer une commande : le patch de code et le patch de documents par la commande de la fiche, puis chaque preuve de la fiche, puis C8, puis la fin de lot de plan.md §0.7. Référence : implementation-spec.md, « Mode d’emploi commun » et section P05. Si git apply --check échoue, arrête-toi et consigne le constat : aucune adaptation ni application partielle. Aucun comportement, aucune assertion, aucun texte de document à inventer ou à assouplir.

Règles :
- Un sujet = un commit « MCA-361 : … » de 72 caractères au plus, avec la ligne Co-Authored-By de ton modèle, poussé aussitôt (garde-fou de .claude/skills/commit-and-push/SKILL.md).
- Avant le commit : C8 de plan.md §0.2, tel quel, détaché, sans l'interrompre. Exigé : FIN EXIT=0, précédée de TOUS LES CONTRÔLES SONT VERTS. Cite cette ligne. Pas de --cible : le code vient d'un patch essayé.
- Chaque nouveau test est prouvé en échec sans le code, plan.md §0.4, avant le commit. Note la preuve dans tes relevés, puis au fil.
- Avant le commit : plan.md §0.3. Les documents sont ceux du patch de documents : la recherche de la skill doc-check a été faite pour ce lot, il n'y a rien d'autre à chercher ni à rédiger.
- Interdits de plan.md §0.6. Aucune plateforme.
- Le fil s'écrit une seule fois, à la fin du lot ou à l'arrêt (plan.md §0.7) : une entrée, titre de plan.md §0.7 (ton vrai nom, ton vrai modèle, l'heure lue par la commande date), un paragraphe par ligne, commande → résultat, avec la machine, le cluster et le commit. Pendant le lot, tes relevés vont dans .local/state/mca361-p05-notes.txt, ignoré par git.
- Si la réalité contredit le plan : arrête-toi, écris le constat au fil, pose la question au format de .claude/skills/user-arbitration/SKILL.md, numérotée à la suite du fil. Pas de correctif improvisé.
- À la fin comme à tout arrêt : commit et push avant de rendre la main ; git status --short et git log @{u}.. vides, dits dans le compte rendu.

Vérifiable à la fin : commit « MCA-361 : rattacher un enregistrement Woodpecker orphelin » ; six cas ; preuve sur BASE ; C8 FIN EXIT=0 ; case cochée.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** :

1. CP. Attendu : `bin/mca-init-day0-kiac_mca.sh`, `code/tests/test_day0_generation.sh`, `docs/testing/strategy.md`, `docs/manuals/administrator/projects.md`, `issue.md`, `comments.md`.
2. `git diff <BASE> origin/mca-361-protections-banc -- bin/mca-init-day0-kiac_mca.sh | grep -E '^\+' | grep -c DELETE`. Attendu : `0`.
3. `git diff <BASE> origin/mca-361-protections-banc -- bin/mca-init-day0-kiac_mca.sh | grep -c 'move?to='`. Attendu : `1`.
4. `bash code/tests/test_day0_generation.sh > /tmp/mca361-sup-p05.log 2>&1 ; echo EXIT=$?`. Attendu : `EXIT=0`. Puis `grep -cE '^  KO' /tmp/mca361-sup-p05.log`. Attendu : `0`.
5. Preuve indépendante : plan §0.4 sur `<BASE>`, test livré. Attendu : `EXIT=1`, `KO` pour les nouveaux cas.
6. `bash code/tests/test_governance_verify.sh > /tmp/mca361-sup-p05b.log 2>&1 ; echo EXIT=$?`. Attendu : `EXIT=0` : l'absence du champ reste un cas sans effet.
7. Décision 8.1 : pas de RC8 ici, il se joue une seule fois, à la fin de P08.

**Complément de contrôle** : `git apply --reverse --check issues/present/0361/p05.patch` et `git apply --reverse --check issues/present/0361/p05-docs.patch` doivent réussir sur la livraison du lot ; reprendre les sorties exactes et les mutations de `implementation-spec.md`, P05.

### P06 — `--verify`

**Prérequis** : P05 accepté ; `BASE` noté.

```text
Tu es l'IA d'exécution d'MCA-361 (protéger les plateformes d'essai), lot P06 : --verify contrôle le webhook et le rattachement Woodpecker. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/gitops-test-fast-1, branche mca-361-protections-banc. Tu ne lis et n'écris que dans ce dossier et dans /tmp. Jamais gitops-test-fast-2, jamais /Users/fire/code/projects/arm/3/mca, jamais un clone du superviseur.

Dossier de départ : ta session peut démarrer ailleurs, cela ne déplace pas le travail. Dirige toutes tes commandes vers ce dossier, avec le paramètre de dossier de l'outil, sinon par « cd /Users/fire/code/projects/arm/gitops-test-fast-1 && … » dans chaque appel : un cd ne persiste pas. Tes trois premières commandes : pwd -P ; git branch --show-current ; git status --short. Attendu : ce chemin, mca-361-protections-banc, aucune ligne. Puis git fetch --all --prune et git pull --ff-only. Puis pgrep -fl 'check_al[l]\.sh|offline_images_downloa[d]|mca-init-day[0]|platform_mc[a]' : attendu aucune ligne. Tout autre résultat à l'un de ces contrôles est un arrêt : décris le fait, aucun repli dans un autre clone. Ne demande pas « ici ou ailleurs » : ce prompt fixe le dossier. Ce prompt te confie ce dossier : ne cherche pas d'autres sessions d'agents, leur présence n'est pas un arrêt (plan.md §0.8).

Outils : des commandes shell et l'écriture de fichiers te suffisent, aucun outil particulier n'est exigé : ni délai réglable, ni outil de suivi (plan.md §0.5). Un refus du bac à sable de ton outil n'est pas un écart au plan : redemande la même commande avec la permission nécessaire (plan.md §0.8).

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md ; .claude/rules/docs-read-by-code.md ; les fichiers .claude/skills/<nom>/SKILL.md de commit-and-push, doc-check et issue-workflow ; dans issues/present/0361 : issue.md, la dernière entrée de comments.md, research.md §8.3, design.md §7, plan.md §0 et la fiche P06, implementation-spec.md « Mode d’emploi commun » et section P06.

Accord de l'utilisateur : « J'autorise l'exécution du lot P06 du plan d'MCA-361 (contrôle du webhook et du rattachement par --verify), avec ses tests et ses documents, et rien d'autre. »

Travail : note BASE=$(git rev-parse HEAD) dans tes relevés, et réécris ce SHA en clair à chaque appel. Applique la fiche P06 de plan.md, dans l'ordre, sans en changer une commande : le patch de code et le patch de documents par la commande de la fiche, puis chaque preuve de la fiche, puis C8, puis la fin de lot de plan.md §0.7. Référence : implementation-spec.md, « Mode d’emploi commun » et section P06. Si git apply --check échoue, arrête-toi et consigne le constat : aucune adaptation ni application partielle. Aucun comportement, aucune assertion, aucun texte de document à inventer ou à assouplir.

Règles :
- Un sujet = un commit « MCA-361 : … » de 72 caractères au plus, avec la ligne Co-Authored-By de ton modèle, poussé aussitôt (garde-fou de .claude/skills/commit-and-push/SKILL.md).
- Avant le commit : C8 de plan.md §0.2, tel quel, détaché, sans l'interrompre. Exigé : FIN EXIT=0, précédée de TOUS LES CONTRÔLES SONT VERTS. Cite cette ligne. Pas de --cible : le code vient d'un patch essayé.
- Chaque nouveau test est prouvé en échec sans le code, plan.md §0.4, avant le commit. Note la preuve dans tes relevés, puis au fil.
- Avant le commit : plan.md §0.3. Les documents sont ceux du patch de documents : la recherche de la skill doc-check a été faite pour ce lot, il n'y a rien d'autre à chercher ni à rédiger. all-commands.md est lu par le code.
- Ne coche pas la case de --verify : elle se coche à P10, après la preuve réelle.
- Interdits de plan.md §0.6. Aucune plateforme.
- Le fil s'écrit une seule fois, à la fin du lot ou à l'arrêt (plan.md §0.7) : une entrée, titre de plan.md §0.7 (ton vrai nom, ton vrai modèle, l'heure lue par la commande date), un paragraphe par ligne, commande → résultat, avec la machine, le cluster et le commit. Pendant le lot, tes relevés vont dans .local/state/mca361-p06-notes.txt, ignoré par git.
- Si la réalité contredit le plan : arrête-toi, écris le constat au fil, pose la question au format de .claude/skills/user-arbitration/SKILL.md, numérotée à la suite du fil. Pas de correctif improvisé.
- À la fin comme à tout arrêt : commit et push avant de rendre la main ; git status --short et git log @{u}.. vides, dits dans le compte rendu.

Vérifiable à la fin : commit « MCA-361 : --verify contrôle webhook et rattachement Woodpecker » ; huit cas ; preuve sur BASE ; C8 FIN EXIT=0.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** :

1. CP. Attendu : `bin/mca-init-day0-kiac_mca.sh`, `code/tests/test_day0_generation.sh`, `docs/manuals/commands/all-commands.md`, `docs/manuals/administrator/verification.md`, `docs/testing/strategy.md`, `comments.md`.
2. Lecture seule : `sed -n '/^verify_repo_chain() {/,/^verify_chains() {/p' bin/mca-init-day0-kiac_mca.sh | grep -cE ' (POST|PATCH|PUT|DELETE) '`. Attendu : `0`. `sed -n '/^verify_repo_chain() {/,/^verify_chains() {/p' bin/mca-init-day0-kiac_mca.sh | grep -cE 'die|fj_expect'`. Attendu : `0`.
3. `sed -n '/^    verify)$/,/^        ;;$/p' bin/mca-init-day0-kiac_mca.sh | grep -n verify_chains`. Attendu : une ligne, après la boucle des protections.
4. `bash code/tests/test_day0_generation.sh > /tmp/mca361-sup-p06.log 2>&1 ; echo EXIT=$?`. Attendu : `EXIT=0`.
5. Preuve indépendante : plan §0.4 sur `<BASE>`, test livré. Attendu : `EXIT=1`.
6. Décision 8.1 : pas de RC8 ici, il se joue une seule fois, à la fin de P08.

**Complément de contrôle** : `git apply --reverse --check issues/present/0361/p06.patch` et `git apply --reverse --check issues/present/0361/p06-docs.patch` doivent réussir sur la livraison du lot ; reprendre les sorties exactes et les mutations de `implementation-spec.md`, P06.

### P07 — Adoption

**Prérequis** : P06 accepté ; `BASE` noté.

```text
Tu es l'IA d'exécution d'MCA-361 (protéger les plateformes d'essai), lot P07 : --adopt-platform sort de l'impasse d'une plateforme arrêtée sans reçu. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/gitops-test-fast-1, branche mca-361-protections-banc. Tu ne lis et n'écris que dans ce dossier et dans /tmp. Jamais gitops-test-fast-2, jamais /Users/fire/code/projects/arm/3/mca, jamais un clone du superviseur.

Dossier de départ : ta session peut démarrer ailleurs, cela ne déplace pas le travail. Dirige toutes tes commandes vers ce dossier, avec le paramètre de dossier de l'outil, sinon par « cd /Users/fire/code/projects/arm/gitops-test-fast-1 && … » dans chaque appel : un cd ne persiste pas. Tes trois premières commandes : pwd -P ; git branch --show-current ; git status --short. Attendu : ce chemin, mca-361-protections-banc, aucune ligne. Puis git fetch --all --prune et git pull --ff-only. Puis pgrep -fl 'check_al[l]\.sh|offline_images_downloa[d]|mca-init-day[0]|platform_mc[a]' : attendu aucune ligne. Tout autre résultat à l'un de ces contrôles est un arrêt : décris le fait, aucun repli dans un autre clone. Ne demande pas « ici ou ailleurs » : ce prompt fixe le dossier. Ce prompt te confie ce dossier : ne cherche pas d'autres sessions d'agents, leur présence n'est pas un arrêt (plan.md §0.8).

Outils : des commandes shell et l'écriture de fichiers te suffisent, aucun outil particulier n'est exigé : ni délai réglable, ni outil de suivi (plan.md §0.5). Un refus du bac à sable de ton outil n'est pas un écart au plan : redemande la même commande avec la permission nécessaire (plan.md §0.8).

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md ; .claude/rules/docs-read-by-code.md ; les fichiers .claude/skills/<nom>/SKILL.md de commit-and-push, doc-check et issue-workflow ; dans issues/present/0361 : issue.md, la dernière entrée de comments.md, research.md §8.4, design.md §8, plan.md §0 et la fiche P07, implementation-spec.md « Mode d’emploi commun » et section P07.

Accord de l'utilisateur : « J'autorise l'exécution du lot P07 du plan d'MCA-361 : --adopt-platform démarre une plateforme arrêtée sans reçu sur confirmation du nom exact, lit sa trace et refuse si elle appartient à un autre dossier, avec le changement du contrat C1 d'MCA-354, ses tests et ses documents, et rien d'autre. »

Travail : note BASE=$(git rev-parse HEAD) dans tes relevés, et réécris ce SHA en clair à chaque appel. Applique la fiche P07 de plan.md, dans l'ordre, sans en changer une commande : le patch de code et le patch de documents par la commande de la fiche, puis chaque preuve de la fiche, puis C8, puis la fin de lot de plan.md §0.7. Référence : implementation-spec.md, « Mode d’emploi commun » et section P07. Si git apply --check échoue, arrête-toi et consigne le constat : aucune adaptation ni application partielle. Aucun comportement, aucune assertion, aucun texte de document à inventer ou à assouplir.

Règles :
- Un sujet = un commit « MCA-361 : … » de 72 caractères au plus, avec la ligne Co-Authored-By de ton modèle, poussé aussitôt (garde-fou de .claude/skills/commit-and-push/SKILL.md).
- Avant le commit : C8 de plan.md §0.2, tel quel, détaché, sans l'interrompre. Exigé : FIN EXIT=0, précédée de TOUS LES CONTRÔLES SONT VERTS. Cite cette ligne. Pas de --cible : le code vient d'un patch essayé.
- Chaque nouveau test est prouvé en échec sans le code, plan.md §0.4, avant le commit. Note la preuve dans tes relevés, puis au fil.
- Avant le commit : plan.md §0.3. Les documents sont ceux du patch de documents : la recherche de la skill doc-check a été faite pour ce lot, il n'y a rien d'autre à chercher ni à rédiger. all-commands.md est lu par le code.
- Ne coche pas la case de la plateforme sans reçu : elle se coche à P10, après la preuve réelle.
- Interdits de plan.md §0.6. Aucune plateforme réelle : les tests utilisent des doubles.
- Le fil s'écrit une seule fois, à la fin du lot ou à l'arrêt (plan.md §0.7) : une entrée, titre de plan.md §0.7 (ton vrai nom, ton vrai modèle, l'heure lue par la commande date), un paragraphe par ligne, commande → résultat, avec la machine, le cluster et le commit. Pendant le lot, tes relevés vont dans .local/state/mca361-p07-notes.txt, ignoré par git.
- Si la réalité contredit le plan : arrête-toi, écris le constat au fil, pose la question au format de .claude/skills/user-arbitration/SKILL.md, numérotée à la suite du fil. Pas de correctif improvisé.
- À la fin comme à tout arrêt : commit et push avant de rendre la main ; git status --short et git log @{u}.. vides, dits dans le compte rendu.

Vérifiable à la fin : commit « MCA-361 : --adopt-platform démarre une plateforme sans reçu » ; dix cas ; preuves et mutations ; C8 FIN EXIT=0.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** :

1. CP. Attendu : `code/mca/tools/platform_folder.sh`, `bin/mca-init-day0-kiac_mca.sh`, `code/tests/test_platform_owner.sh`, `docs/manuals/commands/all-commands.md`, `docs/manuals/administrator/installation.md`, `docs/architecture/inventory.md`, MCA-354 `implementation-contract.md` et `plan.md`, `comments.md`.
2. Le Day-0 ne change que par son commentaire : `git diff -U0 <BASE> origin/mca-361-protections-banc -- bin/mca-init-day0-kiac_mca.sh | grep -E '^[-+][^-+]'`. Attendu : deux lignes, l'ancien et le nouveau commentaire.
3. La variable reste privée : `grep -rn MCA_ADOPT_START docs ; echo EXIT=$?`. Attendu : `EXIT=1`, aucune ligne.
4. Le contrôle de reprise reste entier : `grep -n 'platform_owner_check mutate' bin/platform_mca.sh bin/resume-and-update-kiac-ips.sh`. Attendu : les appels de `research.md` §8.4 sont toujours là.
5. `bash code/tests/test_platform_owner.sh > /tmp/mca361-sup-p07.log 2>&1 ; echo EXIT=$?`. Attendu : `EXIT=0`, dernière ligne `TOUS LES TESTS DE PROPRIÉTÉ RÉUSSISSENT`.
6. Preuve indépendante : plan §0.4 sur `<BASE>`, test livré. Attendu : `EXIT` non nul.
7. Mutation : dans une copie, remplacer `[ "${CONFIRM_ADOPT:-}" = "${CLUSTER_NAME:-mca-cluster}" ] ||` par `true ||` dans `platform_folder.sh`. Attendu : le test échoue.
8. Lire C1 dans `implementation-contract.md` : plus de contradiction avec le code.
9. Décision 8.1 : pas de RC8 ici, il se joue une seule fois, à la fin de P08.

**Complément de contrôle** : `git apply --reverse --check issues/present/0361/p07.patch` et `git apply --reverse --check issues/present/0361/p07-docs.patch` doivent réussir sur la livraison du lot ; reprendre les sorties exactes et les mutations de `implementation-spec.md`, P07.

### P08 — Contrôle de banc

**Prérequis** : P07 accepté ; `BASE` noté.

**Reprise** : la chaîne s'est arrêtée à P08 le 04/11/2026, P04 à P07 livrés. P08 repart par le prompt ci-dessous, l'ajout à l'index étant dans sa fiche de `plan.md` (`design.md` §16).

```text
Tu es l'IA d'exécution d'MCA-361 (protéger les plateformes d'essai), lot P08 : contrôle de banc en lecture seule. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/gitops-test-fast-1, branche mca-361-protections-banc. Tu ne lis et n'écris que dans ce dossier et dans /tmp. Jamais gitops-test-fast-2, jamais /Users/fire/code/projects/arm/3/mca, jamais un clone du superviseur.

Dossier de départ : ta session peut démarrer ailleurs, cela ne déplace pas le travail. Dirige toutes tes commandes vers ce dossier, avec le paramètre de dossier de l'outil, sinon par « cd /Users/fire/code/projects/arm/gitops-test-fast-1 && … » dans chaque appel : un cd ne persiste pas. Tes trois premières commandes : pwd -P ; git branch --show-current ; git status --short. Attendu : ce chemin, mca-361-protections-banc, aucune ligne. Puis git fetch --all --prune et git pull --ff-only. Puis pgrep -fl 'check_al[l]\.sh|offline_images_downloa[d]|mca-init-day[0]|platform_mc[a]' : attendu aucune ligne. Tout autre résultat à l'un de ces contrôles est un arrêt : décris le fait, aucun repli dans un autre clone. Ne demande pas « ici ou ailleurs » : ce prompt fixe le dossier. Ce prompt te confie ce dossier : ne cherche pas d'autres sessions d'agents, leur présence n'est pas un arrêt (plan.md §0.8).

Outils : des commandes shell et l'écriture de fichiers te suffisent, aucun outil particulier n'est exigé : ni délai réglable, ni outil de suivi (plan.md §0.5). Un refus du bac à sable de ton outil n'est pas un écart au plan : redemande la même commande avec la permission nécessaire (plan.md §0.8).

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md ; .claude/rules/docs-read-by-code.md ; les fichiers .claude/skills/<nom>/SKILL.md de commit-and-push, doc-check et issue-workflow ; dans issues/present/0361 : issue.md, la dernière entrée de comments.md, research.md §8.5, design.md §9, plan.md §0 et la fiche P08, implementation-spec.md « Mode d’emploi commun » et section P08.

Accord de l'utilisateur : « J'autorise l'exécution du lot P08 du plan d'MCA-361 (contrôle de banc en lecture seule), avec ses tests et ses documents, et rien d'autre. »

Travail : note BASE=$(git rev-parse HEAD) dans tes relevés, et réécris ce SHA en clair à chaque appel. Applique la fiche P08 de plan.md, dans l'ordre, sans en changer une commande : le patch de code et le patch de documents par la commande de la fiche, puis chaque preuve de la fiche, puis C8, puis la fin de lot propre à P08, dans sa fiche. Référence : implementation-spec.md, « Mode d’emploi commun » et section P08. Si git apply --check échoue, arrête-toi et consigne le constat : aucune adaptation ni application partielle. Aucun comportement, aucune assertion, aucun texte de document à inventer ou à assouplir.

Règles :
- Un sujet = un commit « MCA-361 : … » de 72 caractères au plus, avec la ligne Co-Authored-By de ton modèle, poussé aussitôt (garde-fou de .claude/skills/commit-and-push/SKILL.md).
- Avant le commit : C8 de plan.md §0.2, tel quel, détaché, sans l'interrompre. Exigé : FIN EXIT=0, précédée de TOUS LES CONTRÔLES SONT VERTS. Cite cette ligne. Pas de --cible : le code vient d'un patch essayé.
- L'outil n'existant pas avant ce lot, chaque contrôle se prouve par mutation : plan.md §0.4 et implementation-spec.md, P08. Note chaque preuve dans tes relevés, puis au fil.
- Avant le commit : plan.md §0.3. Les documents sont ceux du patch de documents : la recherche de la skill doc-check a été faite pour ce lot, il n'y a rien d'autre à chercher ni à rédiger. all-commands.md est lu par le code. Les inscriptions de bin/check_all.sh sont dans ce patch.
- Ne coche pas la case du contrôle de banc : elle se coche à P10.
- Interdits de plan.md §0.6. Tu peux lancer l'outil sur le banc réel, plateformes arrêtées : il ne démarre rien. Tu ne démarres aucune plateforme.
- Le fil s'écrit une seule fois, à la fin du lot ou à l'arrêt (plan.md §0.7) : une entrée, titre de plan.md §0.7 (ton vrai nom, ton vrai modèle, l'heure lue par la commande date), un paragraphe par ligne, commande → résultat, avec la machine, le cluster et le commit. Pendant le lot, tes relevés vont dans .local/state/mca361-p08-notes.txt, ignoré par git.
- Si la réalité contredit le plan : arrête-toi, écris le constat au fil, pose la question au format de .claude/skills/user-arbitration/SKILL.md, numérotée à la suite du fil. Pas de correctif improvisé.
- À la fin comme à tout arrêt : commit et push avant de rendre la main ; git status --short et git log @{u}.. vides, dits dans le compte rendu.

Vérifiable à la fin : commits « MCA-361 : contrôle de banc en lecture seule » puis « MCA-361 : contrôle de banc relevé au fil » ; BANC : GO sur le banc réel arrêté, entre les deux ; 24 cas verts ; C8 FIN EXIT=0.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** :

1. CP. Attendu : les deux nouveaux fichiers, `bin/check_all.sh`, `docs/manuals/commands/all-commands.md`, `docs/architecture/inventory.md`, `docs/testing/strategy.md`, `comments.md`.
2. Conformité exacte au patch, dans `<S>/repo`, immédiatement après livraison de P08 : `git apply --reverse --check issues/present/0361/p08.patch`. Attendu : code 0, aucune sortie. Le script ne s’extrait plus de `plan.md`.
3. `grep -nE 'validate_inputs|governance-check' code/mca/tools/bench_check.sh`. Attendu : la seule ligne de commentaire.
4. `bash code/tests/test_bench_check.sh > /tmp/mca361-sup-p08.log 2>&1 ; echo EXIT=$?`. Attendu : `EXIT=0`, dernière ligne `TOUS LES TESTS DU CONTRÔLE DE BANC RÉUSSISSENT`.
5. Mutation : dans une copie, `sed -i '' 's/note machine ko/note machine ok/' code/mca/tools/bench_check.sh`, puis le test. Attendu : `EXIT` non nul.
6. RC8, le seul de la chaîne. Noter sa durée : environ 6 à 8 min.

**Complément de contrôle** : `git apply --reverse --check issues/present/0361/p08.patch` et `git apply --reverse --check issues/present/0361/p08-docs.patch` doivent réussir sur la livraison du lot ; reprendre les sorties exactes et les mutations de `implementation-spec.md`, P08.

### P09 — Règle sur les preuves

**Prérequis** : aucun lot requis, il part à tout moment (décision 8.1). L'utilisateur relit le texte de la règle dans la fiche et peut le changer dans le prompt.

```text
Tu es l'IA d'exécution d'MCA-361 (protéger les plateformes d'essai), lot P09 : publier sur main la règle sur les preuves. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : un clone jetable de main dans /tmp, et rien d'autre. Un autre agent peut travailler en même temps dans /Users/fire/code/projects/arm/gitops-test-fast-1 : tu n'ouvres jamais ce dossier ni aucun autre clone, tu ne lances aucun contrôle complet, et tu ne pousses jamais sur mca-361-protections-banc.

Première commande, telle quelle : R=$(mktemp -d /tmp/mca361-regle.XXXXXX); git clone -q --branch main forgejostudio:fire/mca.git "$R/repo"; echo "$R". Note le chemin affiché : ni un cd ni une variable ne persistent d'un appel à l'autre, écris-le en clair dans chaque commande.

Outils : des commandes shell et l'écriture de fichiers te suffisent. Un refus du bac à sable de ton outil n'est pas un écart au plan : redemande la même commande avec la permission nécessaire.

À lire d'abord, en entier, dans ce clone : AGENTS.md ; PROJECT_RULES.md §4 ; les fichiers .claude/skills/<nom>/SKILL.md de commit-and-push et issue-workflow. La fiche P09 est sur une autre branche, tu la lis sans en changer : git show origin/mca-361-protections-banc:issues/present/0361/plan.md.

Accord et règle de l'utilisateur : « J'énonce cette règle : une preuve réelle nomme sa machine, son cluster et son commit, et ce qui sert à une reprise n'est jamais seulement dans /tmp. J'autorise l'exécution du lot P09 du plan d'MCA-361 : écrire cette règle sur main, comme le prévoit AGENTS.md, et rien d'autre. »

Travail : applique la fiche P09 dans ce clone : les deux modifications, texte de la fiche, la date du jour à la place de AAAA-MM-JJ. Aucun autre fichier. Tu n'écris ni fil ni case : le superviseur le fera.

Règles :
- Commit sur main : « MCA-361 : une preuve réelle nomme sa machine et son commit », avec la ligne Co-Authored-By de ton modèle, git push origin main. C'est un commit de règle (AGENTS.md §1), pas une fusion : aucune commande git merge.
- Avant le commit : python3 code/mca/tools/check_project_rules.py doit dire CONFORMES, et git diff --check rien. Documents seuls : aucun test de code.
- Ne touche pas à AGENTS.md : il n'a plus la place.
- Aucune plateforme, aucune fusion, aucun secret.
- Si main n'a plus les lignes de la fiche, ou si le push est refusé : arrête-toi sans rien forcer et décris le fait dans ton compte rendu.
- À la fin : git status --short et git log @{u}.. vides dans le clone, dits dans le compte rendu.

Vérifiable à la fin : git show origin/main:PROJECT_RULES.md | grep -c 'Une preuve réelle nomme son banc' rend 1.

Puis arrête-toi et rends un compte rendu en français : SHA du commit sur main, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi.
```

**Vérification du superviseur** :

1. `git -C <S>/repo fetch origin` ; `git -C <S>/repo log -1 --format='%h %s' origin/main`. Attendu : le commit de règle.
2. `git -C <S>/repo diff --name-only origin/main~1 origin/main`. Attendu : `PROJECT_RULES.md`, `.claude/skills/issue-workflow/SKILL.md`, rien d'autre.
3. `git -C <S>/repo show origin/main:PROJECT_RULES.md | grep -c 'Une preuve réelle nomme son banc'`. Attendu : `1`.
4. Entre deux lots, jamais pendant que l'exécuteur travaille : entrée au fil avec le SHA et la règle citée, case cochée, commit `MCA-361 : règle des preuves publiée sur main`, push.

### P10 — Preuve réelle

**Prérequis** : P08 et P09 acceptés ; `kiac get clusters | grep -E '^mca-fast-[12] '` montre deux lignes `0/2 stopped` ; `BASE` noté. Aucun autre agent sur les plateformes.

```text
Tu es l'IA d'exécution d'MCA-361 (protéger les plateformes d'essai), lot P10 : preuve réelle sur fast-1. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/gitops-test-fast-1, branche mca-361-protections-banc. Tu ne lis et n'écris que dans ce dossier et dans /tmp. Jamais gitops-test-fast-2, jamais /Users/fire/code/projects/arm/3/mca, jamais un clone du superviseur. Seule plateforme touchée : mca-fast-1. Tu ne démarres pas mca-fast-2.

Dossier de départ : ta session peut démarrer ailleurs, cela ne déplace pas le travail. Dirige toutes tes commandes vers ce dossier, avec le paramètre de dossier de l'outil, sinon par « cd /Users/fire/code/projects/arm/gitops-test-fast-1 && … » dans chaque appel : un cd ne persiste pas. Tes trois premières commandes : pwd -P ; git branch --show-current ; git status --short. Attendu : ce chemin, mca-361-protections-banc, aucune ligne. Puis git fetch --all --prune et git pull --ff-only. Puis pgrep -fl 'check_al[l]\.sh|offline_images_downloa[d]|mca-init-day[0]|platform_mc[a]' : attendu aucune ligne. Tout autre résultat à l'un de ces contrôles est un arrêt : décris le fait, aucun repli dans un autre clone. Ne demande pas « ici ou ailleurs » : ce prompt fixe le dossier. Ce prompt te confie ce dossier : ne cherche pas d'autres sessions d'agents, leur présence n'est pas un arrêt (plan.md §0.8).

Outils : des commandes shell et l'écriture de fichiers te suffisent, aucun outil particulier n'est exigé : ni délai réglable, ni outil de suivi (plan.md §0.5). Un refus du bac à sable de ton outil n'est pas un écart au plan : redemande la même commande avec la permission nécessaire (plan.md §0.8).

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; les fichiers .claude/skills/<nom>/SKILL.md de cluster-health, commit-and-push et issue-workflow ; dans issues/present/0361 : issue.md, la dernière entrée de comments.md, design.md §8 et §9, plan.md §0 et la fiche P10.

Accord de l'utilisateur : « J'autorise l'exécution du lot P10 du plan d'MCA-361 : sur mca-fast-1 seule, mettre de côté le reçu puis le remettre à l'identique, adopter et donc démarrer la plateforme, lancer --verify et --add-project demo-app, lancer le contrôle de banc, puis arrêter la plateforme, et rien d'autre. »

Travail : exécute les étapes 1 à 11 de la fiche P10 dans l'ordre, sans en changer une commande : une étape courte avec la garde courte de plan.md §0.5, une étape détachée par la recette avec garde de plan.md §0.5, suivie jusqu'à FIN EXIT=. Chaque commande de plateforme charge .local/fast.env dans le même appel. Une coupure pendant ce lot est un arrêt, sauf un journal vide juste après le lancement (plan.md §0.5). Aucun geste direct sur une API. Aucun DELETE. Aucun jeton ni session créés.

Règles :
- Lot sans code : documents seuls, aucun test de code. Commit « MCA-361 : preuve réelle sur fast-1, adoption et webhooks », avec la ligne Co-Authored-By de ton modèle, poussé aussitôt.
- Avant le commit : plan.md §0.3.
- Toute preuve nomme sa machine, son cluster et son commit. Journaux dans .local/state/mca361-p10-*, jamais seulement dans /tmp.
- Le reçu mis de côté est une modification temporaire : note-la au fil, et remets-le à l'identique à l'étape 6, quoi qu'il arrive à l'étape 5. Si l'étape 5 échoue : remets le reçu d'abord, puis lance, détachée, CONFIRM_PLATEFORME=1 bin/platform_mca.sh stop, journal .local/state/mca361-p10-stop-arret.log (fiche P10, Sortie). Cette commande contrôle seule la propriété de fast-1. Si elle refuse, EXIT=2, constate-le tel quel : tu ne forces rien et tu ne suis pas son conseil de démarrer, aucun start n'est permis ici.
- Si la plateforme ne s'arrête pas à l'étape 10 : ne force rien, décris le fait.
- Interdits de plan.md §0.6.
- Chaque étape produit un relevé dans .local/state/ ; le fil s'écrit une seule fois, après le dernier BANC : GO, pour ne pas salir le dépôt pendant ses contrôles (plan.md §0.7). Titre de plan.md §0.7 (ton vrai nom, ton vrai modèle, l'heure lue par la commande date), un paragraphe par ligne, commande → résultat.
- Si la réalité contredit le plan, notamment un échec de --verify autre que le registre : arrête-toi, écris le constat au fil, pose la question au format de .claude/skills/user-arbitration/SKILL.md, numérotée à la suite du fil. Pas de correctif improvisé.
- À la fin comme à tout arrêt : commit et push avant de rendre la main ; git status --short et git log @{u}.. vides, dits dans le compte rendu.

Vérifiable à la fin : trois verdicts BANC : GO ; adoption EXIT=0 ; --verify avec le seul échec du registre ; plateforme arrêtée ; reçu d'origine remis ; trois cases cochées.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** :

1. CP. Attendu : `issue.md`, `comments.md`.
2. `kiac get clusters | grep -E '^mca-fast-[12] '`. Attendu : deux lignes `0/2 stopped`.
3. `jq -c '{machine,cluster,verdict}' /Users/fire/code/projects/arm/gitops-test-fast-1/.local/state/mca361-p10-avant.json /Users/fire/code/projects/arm/gitops-test-fast-1/.local/state/mca361-p10-marche.json`. Attendu : `machine` renseignée, `mca-fast-1`, `GO`, deux fois.
4. `sed -n '/^ÉCHECS \/ NON CONCLUANT/,/^$/p' /Users/fire/code/projects/arm/gitops-test-fast-1/.local/state/mca361-p10-verify.log`. Attendu : l'en-tête, puis une seule ligne, `  - registre : pull en échec`.
5. `grep -c 'webhook actif, enregistrement Woodpecker rattaché' /Users/fire/code/projects/arm/gitops-test-fast-1/.local/state/mca361-p10-verify.log`. Attendu : au moins `3`.
6. `grep -c 'CONFIRM_ADOPT=mca-fast-1 bin/mca-init-day0-kiac_mca.sh --adopt-platform' /Users/fire/code/projects/arm/gitops-test-fast-1/.local/state/mca361-p10-start.log`. Attendu : `1`.
7. `test -s /Users/fire/code/projects/arm/gitops-test-fast-1/.local/state/platform-installation.json && echo present` ; `ls /Users/fire/code/projects/arm/gitops-test-fast-1/.local/state/ | grep -c mca361-p10$`. Attendu : `present`, `0`.

### Reprise de P10

**Prérequis** : le constat de `design.md` §17 est au fil ; `kiac get clusters | grep -E '^mca-fast-[12] '` montre deux lignes `0/2 stopped` ; `BASE` noté. Aucun autre agent sur les plateformes.

```text
Tu es l'IA d'exécution d'MCA-361 (protéger les plateformes d'essai), reprise du lot P10 : preuve réelle sur fast-1. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/gitops-test-fast-1, branche mca-361-protections-banc. Tu ne lis et n'écris que dans ce dossier et dans /tmp. Jamais gitops-test-fast-2, jamais /Users/fire/code/projects/arm/3/mca, jamais un clone du superviseur. Seule plateforme touchée : mca-fast-1. Tu ne démarres pas mca-fast-2.

Dossier de départ : ta session peut démarrer ailleurs, cela ne déplace pas le travail. Dirige toutes tes commandes vers ce dossier, avec le paramètre de dossier de l'outil, sinon par « cd /Users/fire/code/projects/arm/gitops-test-fast-1 && … » dans chaque appel : un cd ne persiste pas. Tes trois premières commandes : pwd -P ; git branch --show-current ; git status --short. Attendu : ce chemin, mca-361-protections-banc, aucune ligne. Puis git fetch --all --prune et git pull --ff-only. Puis pgrep -fl 'check_al[l]\.sh|offline_images_downloa[d]|mca-init-day[0]|platform_mc[a]' : attendu aucune ligne. Tout autre résultat à l'un de ces contrôles est un arrêt : décris le fait, aucun repli dans un autre clone. Ne demande pas « ici ou ailleurs » : ce prompt fixe le dossier. Ce prompt te confie ce dossier : ne cherche pas d'autres sessions d'agents, leur présence n'est pas un arrêt (plan.md §0.8).

Outils : des commandes shell et l'écriture de fichiers te suffisent, aucun outil particulier n'est exigé : ni délai réglable, ni outil de suivi (plan.md §0.5). Un refus du bac à sable de ton outil n'est pas un écart au plan : redemande la même commande avec la permission nécessaire (plan.md §0.8).

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; les fichiers .claude/skills/<nom>/SKILL.md de cluster-health, commit-and-push et issue-workflow ; dans issues/present/0361 : issue.md, la dernière entrée de comments.md, design.md §17, plan.md §0, la fiche P10 et sa section « Reprise de P10 ».

Accord de l'utilisateur : « J'autorise la reprise du lot P10 du plan d'MCA-361 : sur mca-fast-1 seule, démarrer la plateforme avec son reçu, attendre en lecture seule que l'API joigne le kubelet de chaque nœud, lancer --verify et --add-project demo-app, lancer le contrôle de banc, puis arrêter la plateforme, et rien d'autre. »

Travail : exécute les étapes 1 à 4 de la section « Reprise de P10 » de plan.md, dans l'ordre, sans en changer une commande : une étape courte avec la garde courte de plan.md §0.5, une étape détachée par la recette avec garde de plan.md §0.5, suivie jusqu'à FIN EXIT=. Chaque commande de plateforme charge .local/fast.env dans le même appel. Une coupure pendant ce lot est un arrêt, sauf un journal vide juste après le lancement (plan.md §0.5). Ne rejoue pas les étapes 1 à 6 de la fiche : elles sont acquises. Le reçu reste en place. Aucun geste direct sur une API. Aucun DELETE. Aucun jeton ni session créés.

Règles :
- Lot sans code : documents seuls, aucun test de code. Commit « MCA-361 : reprise de P10, webhooks et banc prouvés », avec la ligne Co-Authored-By de ton modèle, poussé aussitôt.
- Avant le commit : plan.md §0.3.
- Toute preuve nomme sa machine, son cluster et son commit. Journaux dans .local/state/mca361-p10-*, jamais seulement dans /tmp.
- Aucun --verify sans la ligne NOEUDS : OK. Si le démarrage échoue, ou si l'attente rend autre chose que NOEUDS : OK : ne va pas plus loin, puis lance, détachée, CONFIRM_PLATEFORME=1 bin/platform_mca.sh stop, journal .local/state/mca361-p10-stop-arret-2.log (section Reprise, Sortie). Cette commande contrôle seule la propriété de fast-1. Si elle refuse, EXIT=2, constate-le tel quel : tu ne forces rien.
- Si la plateforme ne s'arrête pas à l'étape 10 : ne force rien, décris le fait.
- Interdits de plan.md §0.6.
- Chaque étape produit un relevé dans .local/state/ ; le fil s'écrit une seule fois, après le dernier BANC : GO, pour ne pas salir le dépôt pendant ses contrôles (plan.md §0.7). Titre de plan.md §0.7 (ton vrai nom, ton vrai modèle, l'heure lue par la commande date), un paragraphe par ligne, commande → résultat.
- Si la réalité contredit le plan, notamment un échec de --verify autre que le registre : arrête-toi, écris le constat au fil, pose la question au format de .claude/skills/user-arbitration/SKILL.md, numérotée à la suite du fil. Pas de correctif improvisé.
- À la fin comme à tout arrêt : commit et push avant de rendre la main ; git status --short et git log @{u}.. vides, dits dans le compte rendu.

Vérifiable à la fin : démarrage FIN EXIT=0 ; NOEUDS : OK ; --verify avec le seul échec du registre, isolation et Internet testés ; --add-project FIN EXIT=0 ; deux nouveaux verdicts BANC : GO, plateforme en marche puis arrêtée ; plateforme arrêtée ; empreinte du reçu OK ; trois cases cochées.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** :

1. CP. Attendu : `issue.md`, `comments.md`.
2. `kiac get clusters | grep -E '^mca-fast-[12] '`. Attendu : deux lignes `0/2 stopped`.
3. `jq -c '{machine,cluster,verdict}' /Users/fire/code/projects/arm/gitops-test-fast-1/.local/state/mca361-p10-avant.json /Users/fire/code/projects/arm/gitops-test-fast-1/.local/state/mca361-p10-marche.json`. Attendu : `machine` renseignée, `mca-fast-1`, `GO`, deux fois.
4. `grep -c 'NOEUDS : OK' /Users/fire/code/projects/arm/gitops-test-fast-1/.local/state/mca361-p10-noeuds.log`. Attendu : `1`.
5. `sed -n '/^ÉCHECS \/ NON CONCLUANT/,/^$/p' /Users/fire/code/projects/arm/gitops-test-fast-1/.local/state/mca361-p10-verify-2.log`. Attendu : l'en-tête, puis une seule ligne, `  - registre : pull en échec`.
6. `grep -E '^  (BLOCKED|REACHABLE|NO-TOKEN)' /Users/fire/code/projects/arm/gitops-test-fast-1/.local/state/mca361-p10-verify-2.log`. Attendu : `BLOCKED` pour `apiserver`, `forgejo`, `argocd`, `woodpecker`, puis `REACHABLE controller-health`, `NO-TOKEN`.
7. `grep -c 'accès Internet sortant du cluster (registre npm) opérationnel' /Users/fire/code/projects/arm/gitops-test-fast-1/.local/state/mca361-p10-verify-2.log`. Attendu : `1`.
8. `grep -c 'webhook actif, enregistrement Woodpecker rattaché' /Users/fire/code/projects/arm/gitops-test-fast-1/.local/state/mca361-p10-verify-2.log`. Attendu : au moins `3`.
9. `test -s /Users/fire/code/projects/arm/gitops-test-fast-1/.local/state/platform-installation.json && echo present` ; `ls /Users/fire/code/projects/arm/gitops-test-fast-1/.local/state/ | grep -c mca361-p10$`. Attendu : `present`, `0`.

### P11 — L07.1

**Prérequis** : P10 accepté ; aucun code à venir ; `BASE` noté.

```text
Tu es l'IA d'exécution d'MCA-361 (protéger les plateformes d'essai), lot P11 : L07.1 d'MCA-354 sur le candidat gelé. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/gitops-test-fast-1, branche mca-361-protections-banc. Tu ne lis et n'écris que dans ce dossier et dans /tmp. Jamais gitops-test-fast-2, jamais /Users/fire/code/projects/arm/3/mca, jamais un clone du superviseur.

Dossier de départ : ta session peut démarrer ailleurs, cela ne déplace pas le travail. Dirige toutes tes commandes vers ce dossier, avec le paramètre de dossier de l'outil, sinon par « cd /Users/fire/code/projects/arm/gitops-test-fast-1 && … » dans chaque appel : un cd ne persiste pas. Tes trois premières commandes : pwd -P ; git branch --show-current ; git status --short. Attendu : ce chemin, mca-361-protections-banc, aucune ligne. Puis git fetch --all --prune et git pull --ff-only. Puis pgrep -fl 'check_al[l]\.sh|offline_images_downloa[d]|mca-init-day[0]|platform_mc[a]' : attendu aucune ligne. Tout autre résultat à l'un de ces contrôles est un arrêt : décris le fait, aucun repli dans un autre clone. Ne demande pas « ici ou ailleurs » : ce prompt fixe le dossier. Ce prompt te confie ce dossier : ne cherche pas d'autres sessions d'agents, leur présence n'est pas un arrêt (plan.md §0.8).

Outils : des commandes shell et l'écriture de fichiers te suffisent, aucun outil particulier n'est exigé : ni délai réglable, ni outil de suivi (plan.md §0.5). Un refus du bac à sable de ton outil n'est pas un écart au plan : redemande la même commande avec la permission nécessaire (plan.md §0.8).

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md ; les fichiers .claude/skills/<nom>/SKILL.md de commit-and-push et issue-workflow ; dans issues/present/0361 : issue.md, la dernière entrée de comments.md, design.md §11, plan.md §0 et la fiche P11 ; dans issues/present/0354 : la fiche L07.1 de plan.md et sa section de supervision.md.

Accord de l'utilisateur : « J'autorise l'exécution du lot P11 du plan d'MCA-361 : repointer les fiches L07.1 d'MCA-354 sur le candidat d'MCA-361, puis jouer le contrôle complet sur ce candidat, et rien d'autre. »

Travail : exécute les étapes 1 à 6 de la fiche P11 dans l'ordre. Aucun changement de bin, code, config ni docs. Le gel est la tête après le commit de l'étape 3 ; son arbre bin/code/config/docs doit être identique au SHA prouvé par P10. Lance C8 une seule fois, détaché, sans l'interrompre, sans le relancer pour un échec temporel ; seule une coupure au sens de plan.md §0.5 permet sa relance. Tu n'écris pas qu'L07 est accepté : c'est le superviseur qui le fera, après son rejeu.

Règles :
- Un sujet = un commit « MCA-361 : … » de 72 caractères au plus, avec la ligne Co-Authored-By de ton modèle, poussé aussitôt (garde-fou de .claude/skills/commit-and-push/SKILL.md).
- C8 de plan.md §0.2, tel quel, détaché : il déroge à AGENTS.md §3 par l'accord ci-dessus. Exigé : FIN EXIT=0, précédée de TOUS LES CONTRÔLES SONT VERTS. Consigne au fil le commit testé, le code, les totaux, la ligne de verdict, la machine.
- Avant chaque commit : plan.md §0.3. Documents seuls : aucun autre test de code.
- Interdits de plan.md §0.6. Aucune plateforme, aucune fusion.
- Le fil s'écrit une seule fois, à la fin du lot ou à l'arrêt (plan.md §0.7) : une entrée, titre de plan.md §0.7 (ton vrai nom, ton vrai modèle, l'heure lue par la commande date), un paragraphe par ligne, commande → résultat, avec la machine, le cluster et le commit. Pendant le lot, tes relevés vont dans .local/state/mca361-p11-notes.txt, ignoré par git.
- Si la réalité contredit le plan, ou si C8 n'est pas vert : arrête-toi, écris le constat au fil, pose la question au format de .claude/skills/user-arbitration/SKILL.md, numérotée à la suite du fil. Pas de correctif improvisé.
- À la fin comme à tout arrêt : commit et push avant de rendre la main ; git status --short et git log @{u}.. vides, dits dans le compte rendu.

Vérifiable à la fin : fiches L07.1 repointées ; CANDIDAT noté au fil ; C8 FIN EXIT=0 sur ce commit ; git diff --stat <CANDIDAT> HEAD -- bin code config docs vide.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** :

1. CP. Attendu : seulement des fichiers de `issues/`.
2. `git -C <S>/repo diff --stat <CANDIDAT> origin/mca-361-protections-banc -- bin code config docs`. Attendu : vide.
3. `git -C <S>/repo merge-base --is-ancestor 6c82d9c <CANDIDAT> ; echo EXIT=$?`. Attendu : `EXIT=0`.
4. `git -C <S>/repo checkout -q <CANDIDAT>` dans son clone, puis RC8 sans `git pull`. Attendu : `FIN EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`, deux totaux `OK`. Revenir ensuite : `git -C <S>/repo switch mca-361-protections-banc`.
5. Aucun échec temporel masqué : `grep -anE 'ÉCHEC|FAILED|Timeout' <journal de l'exécuteur> <journal du rejeu>`. Attendu : aucune ligne.
6. Vert : écrire au fil d'**MCA-354** l'entrée d'acceptation : « L07 accepté sur `<CANDIDAT>`, machine, deux C8 verts, candidat repointé par MCA-361 » ; cocher dans MCA-361 les cas L07.1 et `check_all`. Commit `MCA-361 : L07 accepté sur le candidat, rejeu vert`. L08 reste à lancer par l'utilisateur.

### P12 — Fusion dans la 354

**Prérequis** : P11 accepté ; `L07 accepté` au fil d'MCA-354 ; l'utilisateur est présent, les fusions demandent sa confirmation à l'écran ; `BASE` noté.

```text
Tu es l'IA d'exécution d'MCA-361 (protéger les plateformes d'essai), lot P12 : fusion d'MCA-361 dans mca-354-recette-et-doc-gitops. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /Users/fire/code/projects/arm/gitops-test-fast-1. Tu ne lis et n'écris que dans ce dossier et dans /tmp. Jamais gitops-test-fast-2, jamais /Users/fire/code/projects/arm/3/mca, jamais un clone du superviseur.

Dossier de départ : ta session peut démarrer ailleurs, cela ne déplace pas le travail. Dirige toutes tes commandes vers ce dossier, avec le paramètre de dossier de l'outil, sinon par « cd /Users/fire/code/projects/arm/gitops-test-fast-1 && … » dans chaque appel : un cd ne persiste pas. Tes trois premières commandes : pwd -P ; git branch --show-current ; git status --short. Attendu : ce chemin, mca-361-protections-banc, aucune ligne. Puis git fetch --all --prune et git pull --ff-only. Puis pgrep -fl 'check_al[l]\.sh|offline_images_downloa[d]|mca-init-day[0]|platform_mc[a]' : attendu aucune ligne. Tout autre résultat à l'un de ces contrôles est un arrêt : décris le fait, aucun repli dans un autre clone. Ne demande pas « ici ou ailleurs » : ce prompt fixe le dossier. Ce prompt te confie ce dossier : ne cherche pas d'autres sessions d'agents, leur présence n'est pas un arrêt (plan.md §0.8).

Outils : des commandes shell et l'écriture de fichiers te suffisent, aucun outil particulier n'est exigé : ni délai réglable, ni outil de suivi (plan.md §0.5). Un refus du bac à sable de ton outil n'est pas un écart au plan : redemande la même commande avec la permission nécessaire (plan.md §0.8).

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; le fichier .claude/skills/commit-and-push/SKILL.md ; dans issues/present/0361 : issue.md, la dernière entrée de comments.md, design.md §10 à §12, plan.md §0 et la fiche P12.

Accord de l'utilisateur : « J'autorise l'exécution du lot P12 du plan d'MCA-361 : reprendre dans mca-361-protections-banc les règles publiées sur main si elles y manquent, puis fusionner mca-361-protections-banc dans mca-354-recette-et-doc-gitops par avance rapide, et rien d'autre. Aucune fusion dans main. »

Travail : exécute les étapes 1 à 7 de la fiche P12 dans l'ordre, sans en changer une commande. CANDIDAT est le SHA noté au fil par P11. La fusion dans la 354 est une avance rapide ou rien : git merge --ff-only. Si elle refuse, tu t'arrêtes. origin/main doit être exactement le SHA de règle P09 noté au fil. La fusion de main n'est permise que si elle n'apporte que PROJECT_RULES.md, .claude/skills/issue-workflow/SKILL.md et .claude/skills/supervision-plan/SKILL.md. Si l'écran te demande une confirmation, c'est à l'utilisateur de répondre : attends.

Règles :
- Commit de fusion de main : message exact de la fiche. Documents seuls : contrôle des règles, aucun test de code.
- Commit de suivi : « MCA-361 : fusionnée dans mca-354-recette-et-doc-gitops », avec la ligne Co-Authored-By de ton modèle, sur mca-361-protections-banc, poussé.
- Jamais --force, jamais de réécriture, jamais de push vers main.
- Interdits de plan.md §0.6.
- Entrée au fil, titre de plan.md §0.7 (ton vrai nom, ton vrai modèle, l'heure lue par la commande date), un paragraphe par ligne, avec les SHA avant et après, commande → résultat.
- Si une étape ne rend pas ce que dit la fiche : arrête-toi, écris le constat au fil, pose la question au format de .claude/skills/user-arbitration/SKILL.md, numérotée à la suite du fil. Pas de fusion improvisée.
- À la fin comme à tout arrêt : commit et push avant de rendre la main ; git status --short et git log @{u}.. vides, dits dans le compte rendu.

Vérifiable à la fin : les quatre contrôles de l'étape 6 ; six lignes de ls-tree ; dossier revenu sur mca-361-protections-banc.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Vérification du superviseur** :

1. `git -C <S>/repo fetch origin`.
2. `git -C <S>/repo diff --stat <CANDIDAT> origin/mca-354-recette-et-doc-gitops -- bin code config docs`. Attendu : vide. La 354 a l'arbre validé.
3. `git -C <S>/repo merge-base --is-ancestor origin/main origin/mca-354-recette-et-doc-gitops ; echo EXIT=$?`. Attendu : `EXIT=0`.
4. `git -C <S>/repo merge-base --is-ancestor origin/354-bis-lot7 origin/mca-354-recette-et-doc-gitops ; echo EXIT=$?`. Attendu : `EXIT=0`.
5. `git -C <S>/repo merge-base --is-ancestor c9ff10e origin/mca-354-recette-et-doc-gitops ; echo EXIT=$?`. Attendu : `EXIT=0`.
6. `git -C <S>/repo log --oneline -1 origin/main`. Attendu : `main` n'a pas bougé par ce lot, c'est le commit de règle de P09.
7. `git -C <S>/repo ls-tree --name-only origin/mca-354-recette-et-doc-gitops code/tests/test_run_repair.py code/tests/test_gitops_yaml.py code/tests/gitops_yaml_suite.py code/tests/test_shell_inventory.py code/tests/test_bench_check.sh code/tests/test_gitops_prepare_parts.py`. Attendu : six lignes.

## 5. Fin

Après P12, dans `<S>/repo`, sur `mca-361-protections-banc` :

1. Dernière vérification : relire les contrôles de P12, puis cocher la dernière case d'« Attendu », celle de la fusion, qu'aucun lot ne coche. Toutes les cases sont alors cochées et prouvées au fil ; `in progress` retirée de `issue.md`, entrée de clôture au fil. Contrôle des règles, commit `MCA-361 : Attendu vérifié, prête à clore`, push.
2. Déplacement seul : `git mv issues/present/0361 issues/past/0361`, commit `MCA-361 : terminée, passe dans past`, push.
3. Donner à l'utilisateur le prompt de clôture ci-dessous : il reprend ces deux commits sur la 354 et aligne le banc.
4. Compte rendu à l'utilisateur, après la clôture : ce qui est prouvé, ce qui ne l'a pas été en réel (`plan.md`, fiche P10, étape 11), et ce qui reste hors périmètre (`design.md` §13). L08 d'MCA-354 attend son lancement.
5. Commande proposée, **sans être lancée** : la branche `mca-361-protections-banc` est fusionnée ; sa suppression demande l'accord de l'utilisateur :

   ```bash
   git push origin --delete mca-361-protections-banc
   ```

   Aucune fusion dans `main` n'est proposée ici : la 354 y ira par sa propre décision.

### Clôture du banc

**Prérequis** : P12 accepté ; étapes 1 et 2 ci-dessus faites ; `kiac get clusters | grep -E '^mca-fast-[12] '` montre `0/2 stopped` deux fois ; l'utilisateur est présent, la fusion demande sa confirmation à l'écran.

```text
Tu es l'IA d'exécution d'MCA-361 (protéger les plateformes d'essai), clôture : aligner le banc pour L08. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossiers : /Users/fire/code/projects/arm/gitops-test-fast-1 et, pour cette clôture seulement, /Users/fire/code/projects/arm/gitops-test-fast-2. Tu ne lis et n'écris que là et dans /tmp. Jamais /Users/fire/code/projects/arm/3/mca, jamais un clone du superviseur.

Dossier de départ : ta session peut démarrer ailleurs, cela ne déplace pas le travail. Dirige toutes tes commandes vers ces dossiers, avec le paramètre de dossier de l'outil, sinon par « cd <chemin> && … » dans chaque appel : un cd ne persiste pas. Tes trois premières commandes, dans fast-1 : pwd -P ; git branch --show-current ; git status --short. Attendu : /Users/fire/code/projects/arm/gitops-test-fast-1, mca-361-protections-banc, aucune ligne. Puis git fetch --all --prune et git pull --ff-only. Puis pgrep -fl 'check_al[l]\.sh|offline_images_downloa[d]|mca-init-day[0]|platform_mc[a]' : attendu aucune ligne. Tout autre résultat à l'un de ces contrôles est un arrêt : décris le fait, aucun repli dans un autre clone. Ce prompt te confie ces dossiers : ne cherche pas d'autres sessions d'agents (plan.md §0.8).

Outils : des commandes shell et l'écriture de fichiers te suffisent, aucun outil particulier n'est exigé : ni délai réglable, ni outil de suivi (plan.md §0.5). Un refus du bac à sable de ton outil n'est pas un écart au plan : redemande la même commande avec la permission nécessaire (plan.md §0.8).

À lire d'abord, en entier : AGENTS.md ; le fichier .claude/skills/commit-and-push/SKILL.md ; dans issues/past/0361, où MCA-361 vient d'être rangée : la dernière entrée de comments.md, plan.md §0 et la fiche « Clôture ».

Accord de l'utilisateur : « J'autorise l'exécution de la clôture du plan d'MCA-361 : avance rapide d'mca-354-recette-et-doc-gitops sur la clôture d'MCA-361, mise à jour de fast-2 par git pull --ff-only, copie du cache de fast-1 vers fast-2, contrôle de banc sur les deux clones, arrêt du moteur container, et rien d'autre. »

Travail : exécute les étapes 1 à 7 de la fiche « Clôture » dans l'ordre, sans en changer une commande. Aucune plateforme démarrée. Dans le cache de fast-2, tu ne supprimes rien. Chaque contrôle de banc se lance depuis son clone, avec sa garde. Le fil étant clos, ton entrée va au fil d'MCA-354, sur la branche mca-354-recette-et-doc-gitops.

Règles :
- Avance rapide seulement : git merge --ff-only. Si elle refuse, arrête-toi. Si l'écran te demande une confirmation, c'est à l'utilisateur de répondre : attends.
- Un clone fast-2 modifié est un arrêt : aucun écrasement, ni stash, ni checkout.
- Commit de suivi sur mca-354-recette-et-doc-gitops : « MCA-354 : banc aligné après MCA-361, L08 possible », avec la ligne Co-Authored-By de ton modèle, poussé. Contrôle des règles avant ; documents seuls, aucun test de code.
- Interdits de plan.md §0.6.
- Entrée au fil d'MCA-354, titre de plan.md §0.7 (ton vrai nom, ton vrai modèle, l'heure lue par la commande date), un paragraphe par ligne, machine, SHA, commande → résultat, avec le rappel de l'étape 5.
- Si la réalité contredit le plan : arrête-toi, écris le constat au fil, pose la question au format de .claude/skills/user-arbitration/SKILL.md, numérotée à la suite du fil.
- À la fin comme à tout arrêt : commit et push avant de rendre la main ; git status --short et git log @{u}.. vides dans les deux clones, dits dans le compte rendu.

Vérifiable à la fin : deux verdicts BANC : GO ; shasum à EXIT=0 ; moteur arrêté ; les deux clones au même commit de la 354.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi.
```

**Vérification du superviseur** :

1. `git -C <S>/repo fetch origin` ; `git -C /Users/fire/code/projects/arm/gitops-test-fast-1 rev-parse HEAD` ; `git -C /Users/fire/code/projects/arm/gitops-test-fast-2 rev-parse HEAD` ; `git -C <S>/repo rev-parse origin/mca-354-recette-et-doc-gitops`. Attendu : trois fois le même SHA.
2. `jq -c '{machine,cluster,verdict}' /Users/fire/code/projects/arm/gitops-test-fast-1/.local/state/mca361-cloture.json /Users/fire/code/projects/arm/gitops-test-fast-2/.local/state/mca361-cloture.json`. Attendu : `GO` deux fois, `mca-fast-1` puis `mca-fast-2`.
3. `container system status`. Attendu : arrêté.
4. `git -C <S>/repo merge-base --is-ancestor origin/main origin/mca-354-recette-et-doc-gitops ; echo EXIT=$?`. Attendu : `EXIT=0`.
