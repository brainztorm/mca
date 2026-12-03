Ce document dit qui exécute le plan d'MCA-372, dans quel ordre, avec quel prompt, et comment chaque lot se vérifie ; ce qu'il faut faire est dans `plan.md`.

# Supervision d'MCA-372

## 1. Avant de commencer

- **Aucune fusion vers `main`**, à aucun moment (décision de l'utilisateur du 11/11/2026). La seule fusion du ticket est celle d'`mca-350-reseau-local` dans la branche de travail (lot 1). Sur `main`, les seuls commits permis sont ceux du fil de ce ticket.
- **Deux lots, dans l'ordre**, un à la fois. Chacun se confie dans une **session ouverte par l'utilisateur**, qui y colle le prompt tel quel : c'est lui qui donne l'accord écrit dans le prompt en le lançant.
- **Superviser** demande l'accord explicite de l'utilisateur (`AGENTS.md`, règle n° 2). Le superviseur vérifie, écrit son constat au fil et rend compte ; il ne code pas, ne corrige pas, ne fusionne pas, ne lit aucun secret, et ne croit aucun compte rendu sans le rejouer.
- **Dossier du superviseur** : son propre clone, `/tmp/mca-372-sup` (`git clone http://forgejo.local/ci-admin/mca.git /tmp/mca-372-sup`), jamais `/tmp/mca-372` ni le dossier `mca`.

Message de lancement du superviseur :

```text
Tu supervises MCA-372 (un démarrage inachevé est signalé, et son rejeu ne redate pas l'état). J'autorise la supervision : tu vérifies le lot que je t'indique en rejouant les contrôles de supervision.md, dans ton propre clone /tmp/mca-372-sup, au premier plan, sans sous-agent. Tu n'écris aucun code, tu ne fusionnes rien, tu ne touches à aucun cluster. Tu écris ton constat au fil du ticket sur main (un commit qui ne touche que ce fil) et tu me rends compte.
```

## 2. Les lots

| Lot | Objet | Gestes de l'utilisateur | Durée indicative | Façon de confier |
|---|---|---|---|---|
| 1 | Branche de travail et fusion d'`mca-350-reseau-local` (`plan.md` §2) | confirmer la fusion à l'écran | 10 min | session ouverte par l'utilisateur |
| 2 | Corrections, tests et manuel (`plan.md` §3) | aucun | 1 à 2 h | session ouverte par l'utilisateur |

Si un lot échoue à sa vérification, on s'arrête et la question est posée à l'utilisateur (skill `user-arbitration`).

Après chaque lot vérifié, le superviseur ajoute au fil une entrée `## AAAA-MM-JJ HH:MM — <nom> (<modèle>, supervision)`, chaque contrôle en commande → résultat, dans un commit de suivi poussé sur `main`.

## 3. Lot 1 : la branche de travail

Prérequis : aucune branche `mca-372-…` sur `banc-local` (`git ls-remote --heads http://forgejo.local/ci-admin/mca.git 'mca-372*'` → rien) ; `/tmp/mca-372` n'existe pas.

```text
Tu es l'IA d'exécution d'MCA-372 (un démarrage inachevé est signalé, et son rejeu ne redate pas l'état), lot 1 : créer la branche de travail. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle.

Dossiers : /tmp/mca-372 (la branche) et /tmp/mca-372-main (le fil du ticket, sur main). Tu ne lis et n'écris que dans ces deux dossiers et dans /tmp. Seule exception : lire l'identité git du dossier /Users/fire/code/projects/arm/mca (commandes ci-dessous). Tu ne touches à aucun cluster.

À lire d'abord, en entier, dans /tmp/mca-372 une fois cloné : AGENTS.md ; PROJECT_RULES.md §4 ; issues/present/0372/plan.md §1 et §2 (sur main).

Accord de l'utilisateur : « J'autorise l'exécution du lot 1 du plan d'MCA-372 : créer la branche mca-372-demarrage-inacheve à partir de main et y fusionner mca-350-reseau-local, et rien d'autre. Aucune fusion vers main. »

Étapes, dans l'ordre, sans rien ajouter :
1. test ! -e /tmp/mca-372 && git clone http://forgejo.local/ci-admin/mca.git /tmp/mca-372 && cd /tmp/mca-372
2. git config user.name "$(git -C /Users/fire/code/projects/arm/mca config user.name)" ; git config user.email "$(git -C /Users/fire/code/projects/arm/mca config user.email)"
3. git rev-parse --short origin/main origin/mca-350-reseau-local   (note les deux valeurs ; mca-350-reseau-local doit être a367a4d ; sinon arrête-toi et dis-le)
4. git checkout -b mca-372-demarrage-inacheve origin/main
5. git merge --no-ff origin/mca-350-reseau-local -m "MCA-372 : fusion d'mca-350-reseau-local dans la branche de travail"
   Résultat attendu : un seul conflit, « CONFLICT (content): Merge conflict in issues/past/0370/comments.md ». Tout autre conflit : git merge --abort, puis arrête-toi et dis-le.
6. git status --short | grep -E '^(UU|AA|DU|UD|AU|UA|DD)'   → une seule ligne : UU issues/past/0370/comments.md
7. git checkout --ours issues/past/0370/comments.md && git add issues/past/0370/comments.md
8. git diff --cached --quiet origin/main -- issues/past/0370/comments.md && echo IDENTIQUE_A_MAIN   → IDENTIQUE_A_MAIN (sinon arrête-toi)
9. git commit --no-edit
10. Contrôles :
    - git merge-base --is-ancestor origin/mca-350-reseau-local HEAD && echo CONTIENT_350   → CONTIENT_350
    - git diff --stat origin/mca-350-reseau-local HEAD -- bin code config   → rien (le code est celui d'mca-350-reseau-local)
    - bash -n bin/mca-init-day0-kiac_mca.sh && bash -n bin/platform_mca.sh && echo SYNTAXE_OK   → SYNTAXE_OK
    - python3 code/mca/tools/check_project_rules.py | tail -1   → RÈGLES DU PROJET : CONFORMES …
11. git push -u origin mca-372-demarrage-inacheve ; puis git status --short et git log @{u}.. : vides.
12. Le fil, sur main, dans un second clone : test ! -e /tmp/mca-372-main && git clone --branch main http://forgejo.local/ci-admin/mca.git /tmp/mca-372-main && cd /tmp/mca-372-main, même identité git qu'à l'étape 2. Ajoute à la fin de issues/present/0372/comments.md une entrée « ## <sortie de date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, exécution) », un paragraphe par ligne, chaque étape en commande → résultat, avec le commit de fusion. Puis :
    - python3 code/mca/tools/check_project_rules.py | grep -q CONFORMES && git add issues/present/0372/comments.md && git commit -m "MCA-372 : lot 1, branche de travail créée et poussée (fil)"
    - git diff --name-only origin/main HEAD   → exactement une ligne : issues/present/0372/comments.md (sinon ne pousse pas, arrête-toi)
    - git push origin main

Interdits : aucun git merge autre que celui de l'étape 5 ; aucune fusion vers main ; aucun push de la branche vers main ; jamais --force, reset --hard, stash, ni suppression de branche ; aucune modification de code ; aucun secret lu.

Si la réalité contredit ces étapes : arrête-toi, écris le constat dans le fil (étape 12), et pose la question au format de la skill user-arbitration (numérotée 1, 2, 3). Pas de correctif improvisé.

Puis arrête-toi et rends un compte rendu en français : les commits, ce qui a été vérifié ou non, et que git status --short et git log @{u}.. sont vides dans les deux dossiers. Ne commence pas le lot 2.
```

Vérification du superviseur (dans `/tmp/mca-372-sup`, après `git fetch origin`) :

1. `git merge-base --is-ancestor origin/mca-350-reseau-local origin/mca-372-demarrage-inacheve && echo OK` → `OK`
2. `git log --merges -1 --format='%s' origin/mca-372-demarrage-inacheve` → `MCA-372 : fusion d'mca-350-reseau-local dans la branche de travail`
3. `git diff --stat origin/mca-350-reseau-local origin/mca-372-demarrage-inacheve -- bin code config` → rien
4. `git diff --stat origin/main origin/mca-372-demarrage-inacheve -- issues/past/0370/comments.md` → rien
5. `git branch -r --contains "$(git log --merges -1 --format=%H origin/mca-372-demarrage-inacheve)"` → `origin/mca-372-demarrage-inacheve` seulement : la fusion n'est pas dans `main`
6. `git log --oneline -3 origin/main -- bin code config` → aucun commit du jour : `main` n'a reçu que le fil

## 4. Lot 2 : corrections, tests et manuel

Prérequis : lot 1 vérifié, entrée de supervision au fil ; tête de `origin/mca-372-demarrage-inacheve` = le commit de fusion du lot 1.

```text
Tu es l'IA d'exécution d'MCA-372 (un démarrage inachevé est signalé, et son rejeu ne redate pas l'état), lot 2 : les corrections, leurs tests et le manuel. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle.

Dossiers : /tmp/mca-372, branche mca-372-demarrage-inacheve (le code) ; /tmp/mca-372-main, branche main (le fil du ticket seulement) ; /tmp/mca-372-avant (clone jetable pour prouver que les tests échouent sans le code). Si /tmp a été vidé, reclone : git clone http://forgejo.local/ci-admin/mca.git /tmp/mca-372 && cd /tmp/mca-372 && git checkout mca-372-demarrage-inacheve, et l'identité git : git config user.name "$(git -C /Users/fire/code/projects/arm/mca config user.name)" ; git config user.email "$(git -C /Users/fire/code/projects/arm/mca config user.email)". Tu ne lis et n'écris que dans ces dossiers et dans /tmp. Tu ne touches à aucun cluster : tout se prouve hors cluster, avec les faux outils des tests.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/rules/checks-and-tests.md ; dans /tmp/mca-372-main (git pull --ff-only d'abord) : issues/present/0372/issue.md et issues/present/0372/plan.md §3 et §4 ; le fil d'MCA-350 sur main, entrée du 11/11/2026 à 14 h 29 (la cause).

Accord de l'utilisateur : « J'autorise l'exécution du lot 2 du plan d'MCA-372 (plan.md §3 : corrections dans bin/mca-init-day0-kiac_mca.sh et bin/platform_mca.sh, tests T1 à T5, manuel des commandes), sur la branche mca-372-demarrage-inacheve, et rien d'autre. Aucune fusion vers main. »

Ce que tu fais, exactement comme plan.md §3 le dit (noms de fonctions, textes affichés au caractère près, clés JSON) :
1. plan.md §3.1 et §3.2, sauf peer_run ; les tests T1 à T4 (plan.md §3.3), écrits dans le style des cas voisins de chaque fichier de test ; le manuel (plan.md §3.4, skill doc-check). Un seul commit : "MCA-372 : démarrage inachevé signalé, rejeu sans redater l'état", poussé aussitôt.
2. peer_run (plan.md §3.1) et son test T5. Un seul commit : "MCA-372 : peer_run ne transmet plus MCA_ETAT_FICHIER", poussé aussitôt.

Contrôles exigés avant chaque commit (résultats attendus) :
- bash -n bin/mca-init-day0-kiac_mca.sh && bash -n bin/platform_mca.sh   → aucun message
- shellcheck bin/mca-init-day0-kiac_mca.sh bin/platform_mca.sh code/tests/test_plateforme.sh code/tests/test_mac_hosts.sh code/tests/test_governance.sh   → aucun avertissement (jamais de « shellcheck disable » pour faire passer)
- bash code/tests/test_plateforme.sh   → dernière ligne « TOUS LES TESTS DE platform_mca.sh RÉUSSISSENT », aucun « KO »
- bash code/tests/test_mac_hosts.sh   → dernière ligne « TOUS LES CONTRÔLES DE /etc/hosts RÉUSSISSENT »
- bash code/tests/test_governance.sh   → dernière ligne « TOUS LES CONTRÔLES DE GOUVERNANCE RÉUSSISSENT »
- les tests existants passent sans être modifiés : tu n'ajoutes que des cas, tu n'assouplis et ne retires aucune assertion.

Preuve que chaque test nouveau échoue sans le code (obligatoire, à noter au fil) : git clone -q /tmp/mca-372 /tmp/mca-372-avant && cd /tmp/mca-372-avant && git checkout -q "$(git log --merges -1 --format=%H --grep='MCA-372 : fusion')" ; copie par-dessus les trois fichiers de test de /tmp/mca-372 ; lance chacun : il doit finir par « ÉCHEC » (code 1), et seuls tes cas nouveaux doivent être « KO ». Note pour chaque fichier le nombre de « KO » et leurs titres.

À la fin du lot, un contrôle ciblé, avec un journal à toi : cd /tmp/mca-372 && L=$(mktemp /tmp/check.XXXXXX); MCA_CHECK_PROCESSUS=6 bin/check_all.sh --cible > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERT|CIBLÉ|EN ÉCHEC|^Ran " "$L"   → EXIT=0 et « CONTRÔLE CIBLÉ VERT ». Si un test sans lien avec ta modification échoue, rejoue-le seul, note les deux résultats au fil et ne corrige rien. Le contrôle complet n'est pas à ton lot : le superviseur le lance à la validation.

Règles :
- Un sujet = un commit de 72 caractères au plus pour la première ligne, poussé aussitôt (git push) ; après chaque push : git status --short et git log @{u}.. vides.
- Le fil s'écrit une seule fois, à la fin du lot ou à tout arrêt, sur main, dans /tmp/mca-372-main (git pull --ff-only d'abord) : entrée « ## <sortie de date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, exécution) » à la fin de issues/present/0372/comments.md, un paragraphe par ligne, commande → résultat, machine (scutil --get LocalHostName) et commits. Tu ne coches aucune case d'issue.md : le superviseur le fait. Puis : python3 code/mca/tools/check_project_rules.py | grep -q CONFORMES && git add issues/present/0372/comments.md && git commit -m "MCA-372 : lot 2 terminé, tests hors cluster verts (fil)" ; git diff --name-only origin/main HEAD → exactement issues/present/0372/comments.md (sinon ne pousse pas) ; git push origin main. Pendant le lot, tes relevés vont dans /tmp/mca-372-lot2-notes.txt.
- Interdits : aucun git merge, aucune fusion vers main, aucun push de la branche vers main ; jamais --force, reset --hard, stash ni suppression ; aucun cluster, aucun kubectl, kiac ou sudo réels ; aucun secret lu ; aucune modification de .claude/, d'AGENTS.md ni de PROJECT_RULES.md ; aucun changement hors de plan.md §3 (pas de refonte, pas de renommage, --verify garde son démarrage automatique).
- Si la réalité contredit le plan (une fonction absente, un test existant qui casse, un texte impossible à tenir) : arrête-toi, écris le constat dans le fil, et pose la question au format de la skill user-arbitration (numérotée 1, 2, 3). Pas de correctif improvisé.

Vérifiable à la fin : deux commits sur origin/mca-372-demarrage-inacheve après la fusion du lot 1, avec ces deux sujets ; les trois tests verts ; la preuve d'échec sans le code notée ; contrôle ciblé vert ; une entrée au fil sur main ; git status --short et git log @{u}.. vides dans /tmp/mca-372 et /tmp/mca-372-main.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne fusionne rien.
```

Vérification du superviseur (dans `/tmp/mca-372-sup`, `git fetch origin && git checkout -q origin/mca-372-demarrage-inacheve`) :

1. `git log --format='%s' "$(git log --merges -1 --format=%H --grep='MCA-372 : fusion')"..HEAD` → les deux sujets du prompt, rien d'autre.
2. `git diff --stat "$(git log --merges -1 --format=%H --grep='MCA-372 : fusion')" HEAD` → seulement `bin/mca-init-day0-kiac_mca.sh`, `bin/platform_mca.sh`, les trois fichiers de test, `docs/manuals/commands/all-commands.md` et, s'il y en a, des documents de `docs/` ; rien sous `.claude/`, `config/`, `issues/`.
3. `bash code/tests/test_plateforme.sh` → `TOUS LES TESTS DE platform_mca.sh RÉUSSISSENT` ; `bash code/tests/test_mac_hosts.sh` → `TOUS LES CONTRÔLES DE /etc/hosts RÉUSSISSENT` ; `bash code/tests/test_governance.sh` → `TOUS LES CONTRÔLES DE GOUVERNANCE RÉUSSISSENT`.
4. Preuve rejouée : les trois fichiers de test de la tête, copiés dans un clone jetable placé sur le commit de fusion, finissent par `ÉCHEC`, avec les seuls cas nouveaux en `KO`.
5. `git diff "$(git log --merges -1 --format=%H --grep='MCA-372 : fusion')" HEAD -- code/tests` : aucune ligne retirée d'un test existant (seulement des ajouts).
6. `grep -c 'verify) plateforme_assurer_demarree' bin/mca-init-day0-kiac_mca.sh` → `1` : `--verify` garde son démarrage automatique.
7. Contrôle complet, seul sur le Mac, journal à soi, avec les réglages notés au fil d'MCA-350 (entrée de supervision du lot 6 : `MCA_CHECK_PROCESSUS=6` et image du contrôleur épinglée) : `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`.
8. `git branch -r --contains HEAD` → `origin/mca-372-demarrage-inacheve` seulement.

## 5. Fin

Quand le lot 2 est vérifié, le superviseur coche sur `main` les cases d'« Attendu » prouvées, écrit son entrée au fil et rend compte. Il ne déplace l'issue dans `past/` que si toutes les cases sont cochées (dans un commit qui ne fait que déplacer), après avoir retiré `in progress`.

Fusion : **aucune, sans l'accord explicite de l'utilisateur**. La branche `mca-372-demarrage-inacheve` contient `mca-350-reseau-local`, donc aussi MCA-370 et MCA-371 : la fusionner dans `main` y apporterait ces trois tickets. La commande n'est ni proposée à l'exécuteur ni lancée par le superviseur.

## 6. Clôture en une session (ajoutée le 11/11/2026)

Les deux lots sont exécutés et poussés, mais aucun n'a été vérifié. Cette section remplace les vérifications des §3 et §4 et la fin du §5 par une seule session : vérifier les deux lots, lancer le contrôle complet, puis clore. Elle tient compte de l'état réel, rejoué à blanc le 11/11/2026 à 17 h 55 (fil, même date) :
- le contrôle 3 du §3, écrit pour être joué juste après le lot 1, montre désormais le code du lot 2 : il se joue sur le commit de fusion ;
- le contrôle complet joue les tests d'écran de la console, parce que `all-commands.md`, que lit la console, a changé : l'environnement `.local/venv-console` du dossier `mca` est relié dans le clone ;
- les décisions de mécanique sont prises d'avance, pour que la session ne s'arrête que sur un vrai défaut.

La seule question ouverte (`design.md`, question 1) ne bloque pas la clôture. Si l'utilisateur répond 1.1, il colle le complément sous le prompt.

```text
Tu supervises et tu clos MCA-372 (« Un démarrage inachevé est signalé, et son rejeu ne redate pas l'état »). Les lots 1 et 2 sont exécutés et poussés sur la branche mca-372-demarrage-inacheve ; aucun n'a encore été vérifié.

Accord de l'utilisateur : « J'autorise la vérification des lots 1 et 2 d'MCA-372, le contrôle complet de validation sur la branche mca-372-demarrage-inacheve, puis la clôture du ticket sur main : cases cochées, fil, passage dans past/. Aucune fusion. »

Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu n'écris aucun code et tu ne corriges rien. Tu ne fusionnes rien, tu ne touches à aucun cluster et tu ne lis aucun secret. Le dossier /Users/fire/code/projects/arm/mca se lit seulement ; seul son .local/venv-console est relié dans ton clone (étape 0). Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle. Tu réponds en français.

À lire d'abord, dans ton clone une fois créé : AGENTS.md, puis sur main issues/present/0372/issue.md, plan.md, supervision.md (§3, §4, §5 et §6) et comments.md.

Décisions déjà prises, à ne pas reposer :
- Les deux lots se vérifient maintenant, ensemble. L'absence d'entrée de supervision entre les deux lots n'est pas un motif d'arrêt.
- Les trois écarts de l'exécuteur au plan sont acceptés (code relu par la planification le 11/11/2026). (a) Dans commande_demarrer, la ConfigMap d'état n'est relue que lorsque rien n'était arrêté : ses valeurs ne servent que dans ce cas. (b) Un cas a été ajouté à T1 : status sans cluster ne signale rien. (c) Deux phrases ont été ajoutées au manuel, sur MCA_ETAT_FICHIER et sur MCA_PEER_DIR.
- Le second volet de T3 (un démarrage réel repris met la date et le geste à jour) passe aussi sans le code. C'est voulu : c'est de la non-régression (« comme aujourd'hui »), pas un défaut de preuve.
- issue.md n'a pas l'étiquette in progress : il n'y a rien à retirer.
- Aucune preuve réelle sur mca-cluster dans ce ticket (plan.md §4).
- Seul banc-local (http://forgejo.local/ci-admin/mca.git) sert de dépôt. Que forgejostudio ou origin (10.0.0.2) ne répondent pas n'est pas un blocage.
- Une durée, un nombre de tests ou une ligne qui diffère légèrement de ce prompt n'est pas un échec. Seul un résultat contraire l'est : un KO, un EXIT différent, un fichier en trop, une ligne retirée d'un test.

Étape 0 : ton clone
D=$(mktemp -d /tmp/mca-372-cloture.XXXXXX); git clone -q http://forgejo.local/ci-admin/mca.git "$D/mca" && cd "$D/mca"
git config user.name "$(git -C /Users/fire/code/projects/arm/mca config user.name)"; git config user.email "$(git -C /Users/fire/code/projects/arm/mca config user.email)"
git checkout -q --detach origin/mca-372-demarrage-inacheve && git log -1 --format=%h   → 9da81f6. Si la tête est différente, arrête-toi et rends compte : quelqu'un a poussé après le lot 2.
M=$(git log --merges -1 --format=%H --grep='MCA-372 : fusion' origin/mca-372-demarrage-inacheve); git log -1 --format=%h "$M"   → 1fb45a1
mkdir -p .local && ln -s /Users/fire/code/projects/arm/mca/.local/venv-console .local/venv-console && test -x .local/venv-console/bin/python && echo VENV_OK   → VENV_OK
git status --short   → vide (.local est ignoré par git)
Les variables ne survivent pas d'une commande à l'autre : note dès maintenant les valeurs de D et de M, et redonne-les en tête de chaque commande qui s'en sert (D=/tmp/mca-372-cloture.… ; M=…).
Note tes relevés dans "$D/notes.txt".

Étape 1 : le lot 1 (supervision.md §3, avec le contrôle 3 joué sur le commit de fusion)
1. git merge-base --is-ancestor origin/mca-350-reseau-local origin/mca-372-demarrage-inacheve && echo OK   → OK
2. git log --merges -1 --format='%s' origin/mca-372-demarrage-inacheve   → MCA-372 : fusion d'mca-350-reseau-local dans la branche de travail
3. git diff --stat origin/mca-350-reseau-local "$M" -- bin code config   → rien
4. git diff --stat origin/main origin/mca-372-demarrage-inacheve -- issues/past/0370/comments.md   → rien
5. git branch -r --contains "$M"   → origin/mca-372-demarrage-inacheve seulement
6. git log --format='%h %ci %s' -3 origin/main -- bin code config   → aucun commit du 11/11/2026 (le plus récent : 2a3d4a1, du 09/11/2026)

Étape 2 : le lot 2 (supervision.md §4)
1. git log --format='%s' "$M"..origin/mca-372-demarrage-inacheve   → exactement deux sujets : « MCA-372 : peer_run ne transmet plus MCA_ETAT_FICHIER » et « MCA-372 : démarrage inachevé signalé, rejeu sans redater l'état »
2. git diff --stat "$M" origin/mca-372-demarrage-inacheve   → 7 fichiers exactement : bin/mca-init-day0-kiac_mca.sh, bin/platform_mca.sh, code/tests/test_governance.sh, code/tests/test_mac_hosts.sh, code/tests/test_plateforme.sh, docs/manuals/administrator/daily-operations.md, docs/manuals/commands/all-commands.md
3. bash code/tests/test_plateforme.sh   → « TOUS LES TESTS DE platform_mca.sh RÉUSSISSENT », aucun « KO » ; bash code/tests/test_mac_hosts.sh   → « TOUS LES CONTRÔLES DE /etc/hosts RÉUSSISSENT » ; bash code/tests/test_governance.sh   → « TOUS LES CONTRÔLES DE GOUVERNANCE RÉUSSISSENT »
4. Preuve sans le code : git clone -q "$D/mca" "$D/avant" && git -C "$D/avant" checkout -q "$M" && cp code/tests/test_plateforme.sh code/tests/test_mac_hosts.sh code/tests/test_governance.sh "$D/avant/code/tests/" ; puis, dans "$D/avant", lance chacun des trois. Chacun doit finir par « ÉCHEC » (code 1). Les seuls « KO » sont les cas nouveaux du lot 2 : 5 dans test_plateforme.sh (T1 ×3, T2, T3), 1 dans test_mac_hosts.sh (T4) et 1 dans test_governance.sh (T5), avec les titres notés au fil du lot 2. Note chaque titre.
5. git diff "$M" origin/mca-372-demarrage-inacheve -- code/tests | grep -c '^-[^-]'   → 0 (aucune ligne retirée d'un test existant)
6. grep -c 'verify) plateforme_assurer_demarree' bin/mca-init-day0-kiac_mca.sh   → 1 (--verify garde son démarrage automatique)
7. Le contrôle complet, seul sur le Mac et dans "$D/mca" :
   pgrep -fl 'check_all.sh|lancer_controles.py'   → rien. Sinon, attends qu'il se termine en le relevant toutes les 2 minutes : un seul contrôle à la fois sur le Mac.
   container system status | grep -q running && echo MOTEUR_OK   → MOTEUR_OK
   L=$(mktemp /tmp/check.XXXXXX); MCA_CHECK_PROCESSUS=6 MCA_TEST_CONTROLLER_IMAGE=docker.io/local/mca-controller:src-2b755b686f265d90 bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|SAUTÉS|^Ran " "$L"
   → EXIT=0 et « TOUS LES CONTRÔLES SONT VERTS ». Deux lignes « Ran N tests » (environ 1451 tests unitaires, puis environ 312 tests d'écran), chacune suivie d'OK. Aucune ligne « SAUTÉS ». Compte de 10 à 15 minutes.
   Si EXIT n'est pas 0 :
   - si un test en échec appartient à un fichier de l'étape 2.2, arrête-toi (règle d'arrêt plus bas) ;
   - sinon, rejoue ce test seul, sur la tête et sur un troisième clone jetable placé sur "$M" (git clone -q "$D/mca" "$D/base" && git -C "$D/base" checkout -q "$M"). Un script shell se rejoue par bash code/tests/NOM.sh, un module Python par cd code/tests && python3 -m unittest NOM, un test d'écran par le même module avec .local/venv-console/bin/python. Note les deux résultats, puis relance le contrôle complet entier, avec un nouveau journal. Les instables déjà connus sur ce Mac : un test d'écran en NoMatches('#activite'), test_confirmations_destruction.sh sous charge, test_gitops_yaml sans l'image épinglée.
   - Au plus trois contrôles complets en tout. La case « contrôle complet vert » ne se coche que sur un contrôle complet à EXIT=0. Après trois contrôles sans vert, arrête-toi.
8. git branch -r --contains origin/mca-372-demarrage-inacheve   → origin/mca-372-demarrage-inacheve seulement

Étape 3 : la clôture, sur main, dans "$D/mca"
git checkout -q main && git pull -q --ff-only
Dans issues/present/0372/issue.md, coche les sept cases ouvertes, chacune avec sa preuve :
- status signale → T1, contrôles 2.3 et 2.4 ;
- rejeu qui garde la date → T2 ;
- démarrage réel repris → T3 ;
- --update-hosts → T4 ;
- peer_run → T5 ;
- tests prouvés en échec et manuel à jour → contrôles 2.4 et 2.2 ;
- contrôle complet vert → contrôle 2.7.
Ajoute à la fin de issues/present/0372/comments.md une entrée « ## <sortie de date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, supervision) », un paragraphe par ligne. Elle donne :
- la machine (scutil --get LocalHostName) ;
- chaque contrôle des étapes 0 à 2, en commande → résultat, avec les journaux ;
- les décisions déjà prises ci-dessus, reprises en une phrase ;
- la phrase « Aucune fusion : la branche mca-372-demarrage-inacheve contient aussi MCA-350, MCA-370 et MCA-371 ».
python3 -I code/mca/tools/check_project_rules.py > "$D/regles.txt" 2>&1; echo "RC=$?"; tail -1 "$D/regles.txt"   → RC=0 et « RÈGLES DU PROJET : CONFORMES … ». Ne commite que si RC vaut 0.
git add issues/present/0372/issue.md issues/present/0372/comments.md && git commit -m "MCA-372 : clôture, cases cochées (supervision)" && git push origin main
git mv issues/present/0372 issues/past/0372 ; le contrôle des règles de nouveau, RC=0 exigé ; git commit -m "MCA-372 : de present à past (déplacement seul)" ; git diff --name-status HEAD~1 HEAD   → des renommages R100 seulement ; git push origin main
git status --short et git log @{u}..   → vides.

Règle d'arrêt : si un contrôle ne donne pas son résultat attendu (hors du cas des instables de l'étape 2.7), arrête-toi. Ne coche aucune case et ne déplace rien. Écris le constat au fil (étape 3, sans les cases), commite-le seul et pousse-le. Puis pose la question au format de la skill user-arbitration, numérotée 1, 2, 3. Pas de correctif improvisé.

Interdits : aucun git merge, aucune fusion vers main ou vers une autre branche ; jamais --force, reset --hard, stash, réécriture d'historique ni suppression de branche ; aucune modification hors de issues/present/0372/ et de issues/past/0372/ ; aucun cluster ; aucun secret lu.

Puis rends un compte rendu en français : chaque contrôle et son résultat, les commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi, et que git status --short et git log @{u}.. sont vides. Les clones jetables sont dans "$D" ; dis-le.
```

Complément, à coller sous le prompt seulement si l'utilisateur a répondu 1.1 à la question 1 de `design.md` :

```text
Complément, après la clôture seulement (MCA-372 dans past/, poussé) :

Accord de l'utilisateur : « Réponse 1.1 : j'autorise l'avance simple d'mca-350-reseau-local jusqu'à la tête d'mca-372-demarrage-inacheve, dans le dossier /Users/fire/code/projects/arm/mca, son push sur banc-local, puis la recréation de la plateforme de test MCA GitOps par la recette quick-start-gitops (et son retrait par gitops remove si la préparation le refuse). Aucune autre fusion. »

Ce complément lève, pour les étapes 4 et 5 seulement, quatre interdits du prompt ci-dessus. Ce n'est pas une contradiction à faire confirmer. Sont permis : (1) ce seul git merge --ff-only ; (2) les commandes du dossier /Users/fire/code/projects/arm/mca listées ci-dessous ; (3) l'action sur les plateformes par la recette et par gitops remove ; (4) l'écriture du fil d'MCA-350. Tout le reste reste interdit : aucune autre fusion, jamais --force, aucune autre commande sur un cluster, aucun secret lu. Le git merge sera confirmé à l'écran par l'utilisateur (.claude/settings.json) : c'est attendu.

Étape 4 : le correctif dans le dossier mca
cd /Users/fire/code/projects/arm/mca
Skill cluster-health d'abord (lecture seule), puis relève l'état de départ : bin/platform_mca.sh status > "$D/status-avant.txt" 2>&1 ; cat "$D/status-avant.txt"
git rev-parse --abbrev-ref HEAD   → mca-350-reseau-local ; git status --short et git log @{u}..   → vides. Sinon, arrête-toi.
git fetch -q banc-local && git merge-base --is-ancestor HEAD banc-local/mca-372-demarrage-inacheve && echo AVANCE_SIMPLE   → AVANCE_SIMPLE. Sinon, arrête-toi.
git merge --ff-only banc-local/mca-372-demarrage-inacheve   → « Fast-forward » ; git log -1 --format=%h   → 9da81f6
git push banc-local mca-350-reseau-local   → a367a4d..9da81f6 ; jamais --force
bin/platform_mca.sh status   → même état et même date que dans "$D/status-avant.txt", aucune ligne « démarrage inachevé » ; bin/platform_mca.sh status --json | jq .demarrage_inacheve   → false
bin/acceptance_mca.sh gitops status --json | jq -c '.peer | {state, compatible}'   → incompatible attendu : les sources ont changé
bin/console_mca.sh recette quick-start-gitops --fil --repondre-oui   → la plateforme de test est recréée (environ 11 min), puis les preuves G1 à G6, « Verdict : OK », EXIT=0.
Si la préparation est refusée (EXIT=2, par exemple « Configuration du peer modifiée ») : CONFIRM_GITOPS_REMOVE=test-gitops-1-mca-cluster bin/acceptance_mca.sh gitops remove   → EXIT=0, verdict GO ; puis la recette une seule fois de plus.
bin/acceptance_mca.sh gitops status --json | jq -c '.peer | {state, compatible}'   → compatible: true ; bin/platform_mca.sh status   → mca-cluster toujours en Pause ; git status --short dans le dossier mca   → vide.

Étape 5 : le fil d'MCA-350, sur main, dans "$D/mca"
git checkout -q main && git pull -q --ff-only. Ajoute à la fin de issues/present/0350/comments.md une entrée « ## <date> — <ton nom> (<ton modèle>) », qui donne :
- le nouveau commit de départ du lot 9 : 9da81f6, qui contient MCA-372 ;
- la plateforme de test recréée et compatible, avec le verdict de la recette ;
- l'état d'mca-cluster, inchangé.
Contrôle des règles (RC=0 exigé), puis git add issues/present/0350/comments.md && git commit -m "MCA-350 : départ du lot 9 avec MCA-372, plateforme de test recréée" && git push origin main ; git status --short et git log @{u}..   → vides.

En cas d'échec de la recette, applique la même règle d'arrêt que plus haut, dans le fil d'MCA-350 : constat, puis question numérotée.
```
