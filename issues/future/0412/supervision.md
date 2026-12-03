# Superviser MCA-412 : README orienté utilisateur et auteur Brainztorm

Ce document permet à un agent de supervision de faire exécuter les lots L1 à L4 de `plan.md` un par un et de vérifier chacun avant le suivant. Le quoi-faire est dans `plan.md` ; ce document dit qui fait quoi, les prompts à confier et les contrôles à rejouer. Il n'est pas un feu vert (`AGENTS.md`, règles n° 1 à 3).

## 1. Avant de commencer

### 1.1 Prérequis

- Accord explicite d'exécution du plan de MCA-412 et, pour le mode supervisé, d'orchestration (`AGENTS.md`, règles n° 1 et 2), dans le message de lancement (§1.2).
- Dès cet accord (avant le lot L1, sur `main`, `PROJECT_RULES.md` §4.1) : déplacer l'issue vers `present/` par un commit qui ne fait que déplacer (`git mv issues/future/0412 issues/present/0412`), puis dans un second commit retirer `question`, poser `in progress`, cocher `[x] Plan d'exécution (plan.md, supervision.md) accepté` et citer l'accord mot pour mot dans `comments.md` (poussé sur `main`, réécrit au lot L1 si besoin).
- Dérogation à `AGENTS.md` §1 pour `~/.gitconfig`, déjà donnée par l'utilisateur pour ce plan seulement (`design.md` §5, décision 3).
- Exclusivité sur MCA-412 (décision 1.1) : aucun autre agent ne travaille dans `/Users/fire/code/projects/me/MCA` jusqu'à la clôture de MCA-412.
- L'utilisateur est présent pour le lot L1 (approbation de `git filter-repo`, `gh auth refresh`, page des notifications, poussée forcée).

### 1.2 Message de lancement

```text
Tu es le superviseur de MCA-412 (README orienté utilisateur et auteur Brainztorm). J'autorise l'exécution du plan de MCA-412 (plan.md et supervision.md), avec la dérogation déjà donnée pour ~/.gitconfig et les décisions 1.1, 2.1 et 3.1, et l'orchestration pour cette tâche. Lis d'abord AGENTS.md, PROJECT_RULES.md §4, puis research.md, design.md, plan.md et supervision.md de MCA-412 en entier. Passe d'abord l'issue dans present/ (commit de déplacement seul, puis retrait de question, pose de in progress, case du plan cochée et mon accord cité dans comments.md). Le lot L1 se fait dans cette session avec moi ; tu confies ensuite L2 puis L3 à un agent d'exécution, un à la fois, en vérifiant chacun dans ton clone /tmp/mca-412-supervision. Tu t'arrêtes avant le lot L4 et tu me demandes l'accord de fusion. Tu ne codes rien, tu ne corriges rien ; à tout écart qui engage un choix nouveau, tu t'arrêtes et tu me poses la question numérotée.
```

Sans superviseur : coller directement le prompt du lot L1 (§4) dans une session ouverte par l'utilisateur (il inclut le passage préalable de l'issue dans `present/` s'il n'est pas encore fait), puis les prompts L2 et L3 (en fin de L3 sans superviseur, lancer l'unique `mca-check --all` de `plan.md` §4.3).

### 1.3 Ce que le superviseur fait et ne fait pas

- **Fait** : passer l'issue de `future/` à `present/` sur accord ; vérifier les prérequis de chaque lot ; confier un seul lot à la fois ; rejouer lui-même les contrôles du §4 (y compris l'unique `mca-check --all` en fin de L3) ; écrire l'entrée de supervision dans le fil après chaque lot ; rendre compte à l'utilisateur.
- **Ne fait pas** : écrire du code ou de la documentation, corriger un test, fusionner sans accord explicite, pousser en force, toucher au cluster autrement qu'en lecture (L1, §2.5 du plan), lire un secret, croire un compte rendu sans le vérifier par commande.

### 1.4 Dossier de vérification

Après chaque lot de la branche `mca-412-readme` :

```bash
rm -rf /tmp/mca-412-supervision
git clone -q --no-hardlinks /Users/fire/code/projects/me/MCA /tmp/mca-412-supervision
git -C /tmp/mca-412-supervision switch -q mca-412-readme
mkdir -p /tmp/mca-412-supervision/.local
ln -sfn /Users/fire/code/projects/me/MCA/.local/go-cache /tmp/mca-412-supervision/.local/go-cache
```

Les contrôles Go s'y lancent avec `GOMODCACHE=/tmp/mca-412-supervision/.local/go-cache GOPROXY=off`. Le dossier est supprimé à la fin du chantier (lot L4).

## 2. Comment confier un lot

| Lot | Objet (`plan.md`) | Gestes de l'utilisateur | Durée indicative | Façon de confier |
|---|---|---|---|---|
| L1 | §2 : identité, notifications, réécriture de l'historique (toutes branches, 1.1), relevés (2.1) | Approbation de `filter-repo`, `gh auth refresh`, page des notifications, poussée forcée | 20 à 30 min | Session ouverte par l'utilisateur |
| L2 | §3 : `README.fr.md` permis, garde-fou de l'ancien nom, `PROJECT_RULES.md` | Aucun | 20 à 40 min | Sous-agent d'exécution |
| L3 | §4 : deux README, `installation.md`, quickstart ; puis `mca-check --all` unique par le superviseur | Aucun | 45 à 90 min | Sous-agent d'exécution |
| L4 | §5 : fusion, suppression branche, `AGENTS.md` + `doc-check` (3.1), nettoyage `/tmp`, clôture `past/` | Accord de fusion et confirmation suppression distante | 10 min | Session de l'utilisateur |

## 3. Entrée de supervision dans le fil

Après chaque lot vérifié, dans `issues/<temps>/0412/comments.md` sur `main` : titre `## AAAA-MM-JJ HH:MM — <nom> (<modèle>, supervision)`, un paragraphe par ligne, chaque contrôle en commande → résultat, verdict « vérifié » ou écart ; commit `MCA-412 : supervision du lot Lx, vérifié`, poussé. Aucune entrée ne contient l'ancien nom de l'auteur.

## 4. Les lots

### Lot L1 — Identité git et réécriture de l'historique

Prérequis : `git -C /Users/fire/code/projects/me/MCA status --short` vide ; aucun autre agent ne travaille dans le dossier (décision 1.1).

```text
Tu es l'IA d'exécution de MCA-412 (README orienté utilisateur et auteur Brainztorm), lot L1. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle.

Dossier : /Users/fire/code/projects/me/MCA, branche main. Tu ne lis et n'écris que dans ce dossier, dans /tmp et dans ~/.gitconfig (dérogation de l'utilisateur pour ce lot seulement).

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; plan.md de MCA-412 §1 et §2.

Accord de l'utilisateur : « J'autorise l'exécution du lot L1 du plan de MCA-412 (passage dans present/, identité git Brainztorm, notifications, réécriture de l'historique sur toutes les branches, relevés selon décisions 1.1 et 2.1), et rien d'autre. »

Règles :
- Si le dossier de l'issue est encore dans `issues/future/0412`, passe-le d'abord dans `issues/present/0412` sur `main` avant la réécriture (PROJECT_RULES.md §4.1) : commit 1 qui ne fait que déplacer (`git mv issues/future/0412 issues/present/0412`), puis commit 2 retirant l'étiquette `question`, posant `in progress`, cochant `[x] Plan d'exécution (plan.md, supervision.md) accepté` dans `issue.md` et citant mon accord ci-dessus mot pour mot dans `comments.md` ; pousse `main` (ces commits seront inclus dans la réécriture). Signe ces commits en Brainztorm (`git -c user.name=Brainztorm -c user.email=347085+brainztorm@users.noreply.github.com commit ...`) ou juste après §2.2.
- Suis plan.md §2.2 à §2.6 dans l'ordre, commandes telles qu'écrites. N'écris jamais l'ancien nom de l'auteur, ni dans un fichier, ni dans le fil, ni dans un commit, ni dans ton compte rendu : utilise le motif 'gil[b]ert'.
- Gestes de l'utilisateur : demande-les au moment voulu, avec la commande ou l'adresse exacte, puis attends sa réponse : `gh auth refresh -h github.com -s user,notifications` ; la page https://github.com/settings/notifications ; l'approbation de `git filter-repo` (lancé depuis /Users/fire/code/projects/me/MCA sans `-C`) ; la poussée `git -C /Users/fire/code/projects/me/MCA push --force origin --all` (décision 1.1 : réécriture conjointe de main et mca-411-alleger-et-accelerer). Tu ne lances jamais toi-même de poussée forcée.
- Si un contrôle de l'état de départ (§2.4, point 1, y compris absence d'étiquettes) échoue, arrête-toi avant toute écriture et rends compte.
- Cluster (décision 2.1) : lecture seule ; si le cluster est arrêté, NE L'ALLUME PAS et consigne dans le fil que `ci-admin/mca` reste à vérifier au prochain démarrage ; s'il est déjà allumé, exécute le relevé en lecture seule de plan.md §2.5 sur `forgejo-0`.
- Supprime /tmp/mca-412-mailmap dès que la réécriture et la poussée forcée sont vérifiées (le bundle et les fichiers d'arbres restent jusqu'en L4).
- Le fil s'écrit une seule fois en fin de lot (ou à tout arrêt) : titre `## <date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, exécution)`, un paragraphe par ligne, commande → résultat. Les copies de l'historique trouvées hors du dépôt y sont listées, chacune avec une question numérotée pour l'utilisateur.
- Un seul commit `MCA-412 : identité Brainztorm et historique réécrit` sur main, poussé normalement après la poussée forcée de l'utilisateur ; `git status --short` et `git log @{u}..` vides, dits dans le compte rendu.

Vérifiable à la fin : issue dans `present/` avec `in progress` ; plan.md §2.4 points 6 et 8 ; `git -C /Users/fire/code/projects/me/MCA config --show-origin --get-all user.name` ne rend que Brainztorm ; bundle et fichiers d'arbres présents dans /tmp ; /tmp/mca-412-mailmap supprimé.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

Vérification du superviseur :
1. `git -C /Users/fire/code/projects/me/MCA log --all --format='%an <%ae> | %cn <%ce>' | sort -u` → une ligne, `Brainztorm <347085+brainztorm@users.noreply.github.com> | Brainztorm <347085+brainztorm@users.noreply.github.com>`.
2. `git -C /Users/fire/code/projects/me/MCA log --all --format=%B | grep -i -c -E 'gil[b]ert'` → affiche `0` (`EXIT=1` normal).
3. `git -C /Users/fire/code/projects/me/MCA ls-remote --heads origin` → chaque tête égale à la branche locale de même nom ; `git -C /Users/fire/code/projects/me/MCA log --remotes --format='%an %cn' | sort -u` → `Brainztorm Brainztorm`.
4. `git -C /Users/fire/code/projects/me/MCA config --show-origin --get-all user.name` et `user.email` → global et local, `Brainztorm` et l'adresse noreply seulement.
5. `gh api repos/brainztorm/mca/subscription --jq .subscribed` → `true`.
6. Contenu intact sur chaque branche :
   - pour `main` : `git -C /Users/fire/code/projects/me/MCA log --format=%T main | tail -n +2 | diff /tmp/mca-412-arbres-avant-main.txt -` → aucune sortie (on saute l'unique commit de fin de lot L1) ;
   - pour chaque autre branche locale `b` (ex. `mca-411-alleger-et-accelerer`) : `git -C /Users/fire/code/projects/me/MCA log --format=%T "$b" | diff "/tmp/mca-412-arbres-avant-${b}.txt" -` → aucune sortie.
7. `test ! -e /tmp/mca-412-mailmap && echo OK` → `OK` ; le fil liste les relevés Forgejo `ci-admin/mca` (ou mention cluster arrêté selon 2.1), `.local/backups/` et l'ancien dossier, chacun avec sa question si une copie existe.

### Lot L2 — Garde-fou et liste fermée de la racine

Prérequis : lot L1 vérifié ; `git ls-remote origin` sans branche `mca-412-readme`.

```text
Tu es l'IA d'exécution de MCA-412 (README orienté utilisateur et auteur Brainztorm), lot L2. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle.

Dossier : /Users/fire/code/projects/me/MCA. Crée la branche mca-412-readme depuis main à jour (`git switch main && git pull --ff-only && git switch -c mca-412-readme`), poussée avec `git push -u origin mca-412-readme`. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §3, §4, §7 et §9 ; plan.md de MCA-412 §3 ; dans code/internal/tools/checkprojectrules/, la fonction controlerAncienNomProjet et le test TestAncienNomProjetDansLesFichiersIndexes.

Accord de l'utilisateur : « J'autorise l'exécution du lot L2 du plan de MCA-412 (README.fr.md permis à la racine, garde-fou de l'ancien nom de l'auteur, PROJECT_RULES.md), avec ses tests, et rien d'autre. »

Règles :
- Réalise plan.md §3.1 à §3.3 exactement. Construis le nom de famille de l'ancien auteur en mémoire à partir de ses codes ASCII `[]byte{103, 105, 108, 98, 101, 114, 116}` ; jamais la chaîne en clair, ni dans le code, ni dans les tests, ni dans un message d'écart.
- Un sujet = un commit `MCA-n : …` de 72 caractères au plus sur mca-412-readme, jamais sur main : `MCA-412 : permettre README.fr.md à la racine` (code, tests, PROJECT_RULES.md §3 et §7), puis `MCA-412 : interdire l'ancien nom de l'auteur` (code, tests, PROJECT_RULES.md §9). Poussés sur mca-412-readme.
- Contrôles : `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C code test -race -count=1 ./internal/tools/checkprojectrules/` puis `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C code run ./cmd/mca-check --only check-project-rules`. Pas de `mca-check --all` dans ce lot.
- Interdits : fusion, cluster, secrets, tout fichier hors de plan.md §3.
- Le fil s'écrit une seule fois, à la fin, sur main (`git switch main && git pull --ff-only`) : titre `## <date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, exécution)`, un paragraphe par ligne, commande → résultat, commit `MCA-412 : fil du lot L2` sur main, poussé ; revenir ensuite sur `mca-412-readme` ou laisser propre.
- Si la réalité contredit le plan, suspends et consigne le fait pour le superviseur.

Vérifiable à la fin : deux commits sur mca-412-readme, tests et contrôle verts, `git grep -i -c -E 'gil[b]ert'` sans sortie, `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

Vérification du superviseur, dans `/tmp/mca-412-supervision` (§1.4, avec `GOMODCACHE=/tmp/mca-412-supervision/.local/go-cache GOPROXY=off`) :
1. `git log --oneline main..mca-412-readme` → les deux commits du lot.
2. `GOMODCACHE=/tmp/mca-412-supervision/.local/go-cache GOPROXY=off go -C code test -race -count=1 ./internal/tools/checkprojectrules/` → `ok`.
3. `GOMODCACHE=/tmp/mca-412-supervision/.local/go-cache GOPROXY=off go -C code run ./cmd/mca-tools check-project-rules` → `EXIT=0`, `RÈGLES DU PROJET : CONFORMES`.
4. Essai à rebours :
   - écrire dans le clone un fichier suivi contenant l'ancien nom (construit dans la commande : `printf 'x %s\n' "$(printf '\x67\x69\x6c\x62\x65\x72\x74')" > docs/essai.md && git add docs/essai.md`), relancer `check-project-rules` → écart contenant `ancien nom de l'auteur` (sans réafficher l'ancien nom) ;
   - puis `touch docs/README.fr.md && git add docs/README.fr.md`, relancer `check-project-rules` → écart `ce nom en majuscules n'existe qu'à la racine`. Le clone est jeté ensuite.
5. `git grep -i -n -E 'gil[b]ert'` → aucune sortie (`EXIT=1`, aucune chaîne en clair, code et tests compris).

### Lot L3 — README et documentation

Prérequis : lot L2 vérifié.

```text
Tu es l'IA d'exécution de MCA-412 (README orienté utilisateur et auteur Brainztorm), lot L3. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle.

Dossier : /Users/fire/code/projects/me/MCA, branche mca-412-readme (`git switch mca-412-readme && git pull --ff-only`). Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 et §8 ; research.md, design.md (§1, §2) et plan.md (§4) de MCA-412 ; le README.md actuel ; docs/vision.md ; docs/manuals/administrator/business-rules.md (R1 à R8) ; docs/architecture/overview.md ; docs/manuals/administrator/projects.md ; docs/manuals/administrator/installation.md ; docs/quickstart/mca-quick-start.md ; la skill doc-check.

Accord de l'utilisateur : « J'autorise l'exécution du lot L3 du plan de MCA-412 (README.md anglais, README.fr.md français, installation.md, quickstart), avec ses contrôles, et rien d'autre. »

Règles :
- Réalise plan.md §4.1 et §4.2 exactement : les 14 sections de design.md §2 dans l'ordre, quatre schémas Mermaid, le démarrage rapide de plan.md §4.1 mot pour mot. Aucune affirmation absente des documents de référence lus ; les limites sont dites telles que research.md §3 les donne.
- README.md en anglais, README.fr.md en français (tous deux à la racine) : même contenu, même structure, lien de bascule en première ligne.
- Auteur : Brainztorm. Jamais l'ancien nom de l'auteur.
- Un sujet = un commit, messages de plan.md §4.3, poussés sur mca-412-readme, jamais sur main.
- Contrôles : `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C code run ./cmd/mca-tools check-project-rules` (`EXIT=0`, `RÈGLES DU PROJET : CONFORMES`), vérification des liens relatifs et `grep -i -E 'gil[b]ert' README.md README.fr.md` (aucune sortie). Ne lance pas `mca-check --all` si tu es lancé sous supervision : le superviseur exécute l'unique `mca-check --all` final avant fusion (zéro doublon, AGENTS.md §3). Si tu travailles sans superviseur, lance une seule fois l'unique `mca-check --all` de plan.md §4.3.
- Interdits : fusion, cluster, secrets, docs/manuals/commands/all-commands.md, docs/architecture/controller.md, tout fichier hors de plan.md §4.
- Le fil s'écrit une seule fois, à la fin, sur main (`git switch main && git pull --ff-only`) : titre `## <date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, exécution)`, un paragraphe par ligne, commande → résultat, la liste des liens relatifs vérifiés ; commit `MCA-412 : fil du lot L3` sur main, poussé.
- Si la réalité contredit le plan, suspends et consigne le fait pour le superviseur.

Vérifiable à la fin : quatre commits sur mca-412-readme ; `check-project-rules` EXIT=0 et `RÈGLES DU PROJET : CONFORMES` ; `git status --short` et `git log @{u}..` vides.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

Vérification du superviseur, dans `/tmp/mca-412-supervision` (§1.4) :
1. `git log --oneline main..mca-412-readme` → six commits (L2 et L3).
2. ``grep -c '```mermaid' README.md README.fr.md`` → `4` pour chacun.
3. `head -1 README.md README.fr.md` → liens de bascule (`[Français](README.fr.md)` et `[English](README.md)`).
4. `grep -n -E 'mca-platform (setup|platform production|projects test-pr)' README.md README.fr.md docs/quickstart/mca-quick-start.md` → mêmes commandes, même ordre.
5. Chaque lien relatif des deux README (URL externes et ancres internes exclues) :
   ```bash
   grep -o -E '\]\([^)#]+' README.md README.fr.md | sed 's/.*](//' | grep -v -E '^[a-zA-Z][a-zA-Z0-9+.-]*:' | sort -u | while read -r f; do test -e "$f" || echo "absent : $f"; done
   ```
   → aucune sortie (`EXIT=0`).
6. `grep -n -i '\.local/' docs/manuals/administrator/installation.md` → section « Ce que contient `.local/` » présente ; `grep -c 'go-cache' README.md README.fr.md` → `0` pour les deux fichiers.
7. Relecture des affirmations des README contre `research.md` §3 : chaque bénéfice chiffré (15 min, 6 h, 3 tentatives, même digest) a sa source ; écart noté dans le fil.
8. Unique exécution de `mca-check --all` avant fusion (couvrant L2 et L3, zéro doublon, `AGENTS.md` §3) :
   ```bash
   L=$(mktemp /tmp/mca-check.XXXXXX); GOMODCACHE=/tmp/mca-412-supervision/.local/go-cache GOPROXY=off go -C code run ./cmd/mca-check --all > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC" "$L"
   ```
   → `EXIT=0` et `TOUS LES CONTRÔLES SONT VERTS`.

### Lot L4 — Fusion, règles sur `main` et clôture

Prérequis : lots L1 à L3 vérifiés (dont `mca-check --all` vert en fin de L3) ; accord de fusion de l'utilisateur, cité mot pour mot dans le fil.

Le superviseur propose la fusion sans la lancer ; sur accord explicite de l'utilisateur, l'exécuteur (ou le superviseur, si l'utilisateur le lui confie) suit `plan.md` §5 points 2 à 6 :
- fusion `mca-412-readme` dans `main`, suppression branche locale `-d` et distante `--delete` ;
- décision 3.1 : commit `MCA-412 : citer README.fr.md dans AGENTS.md et doc-check` sur `main` (`AGENTS.md` §4 et `.claude/skills/doc-check/SKILL.md`) ;
- contrôle « nulle part » (`plan.md` §5 point 4) et nettoyage `/tmp` (`plan.md` §5 point 5) ;
- commit de mise à jour de `issue.md` sans `in progress` + cases cochées + `comments.md`, puis commit de déplacement seul `git mv issues/present/0412 issues/past/0412`, contrôle `check-project-rules` et `git push origin main`.

Vérification du superviseur :
1. `plan.md` §5 point 4 → aucune sortie pour `git grep`, `Brainztorm` seul dans `git log --all` et `git config`, `main` synchronisée avec `origin/main` et `mca-412-readme` absente de `git ls-remote --heads origin`.
2. `find /tmp -maxdepth 1 -name 'mca-412-*'` → aucune sortie (`EXIT=0`).
3. `grep -n 'README\.fr\.md' AGENTS.md .claude/skills/doc-check/SKILL.md` → 2 correspondances ; `AGENTS.md` < 200 lignes et < 15 000 octets.
4. Issue dans `past/`, étiquette `in progress` retirée, toutes les cases d'« Attendu » cochées ; `GOMODCACHE=/Users/fire/code/projects/me/MCA/.local/go-cache GOPROXY=off go -C code run ./cmd/mca-tools check-project-rules` → `EXIT=0`, `RÈGLES DU PROJET : CONFORMES`.
5. `git status --short` et `git log @{u}..` vides.

## 5. Fin

Compte rendu à l'utilisateur : commits de chaque lot, contrôles rejoués, copies de l'ancien historique trouvées hors du dépôt et réponses attendues, rappel de la demande possible au support GitHub (`plan.md` §2.5).
