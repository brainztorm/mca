# MCA-123 — supervision : confier chaque lot à l'agent d'exécution, puis le vérifier

Ce document dit qui réalise `plan.md`, dans quel ordre, et comment le superviseur vérifie chaque lot ; il ne recopie pas le plan, il y renvoie (« `plan.md` §3.1 »).

## 1. Avant de commencer

### 1.1 Ce qu'il faut pour superviser

- L'accord explicite de l'utilisateur pour orchestrer, dans le message de lancement (`AGENTS.md`, règle n° 2). Pour cette réalisation : « orchestration OK » et « tu as le droit d'orchestrer un agent codeur et d'en changer régulierement pour optimiser le contexte du codeur […]. Mais il ne doit en avoir qu'un a la fois. Toi tu reste superviseur et l'aide si il ne trouve pas ou si il bloque sur quelque chose. » (fil, entrée de 23:41).
- Limites de l'utilisateur, à recopier dans chaque prompt : « Les agents qui relisent ou cherchent peuvent être en parallèle. Un agent qui écrit du code travaille seul, sur la branche du ticket, sans worktree ni autre branche, et ne commite pas. Tu revérifies leurs constats importants. »
- L'accord d'implémentation d'MCA-123 (fil, entrée de 23:30) : code, scripts, configuration, manifestes, documentation, commits, pushes, tests, déploiement sur `mca-studio2` ; ni fusion ni suppression de branche.

### 1.2 Message de lancement du superviseur

```text
orchestration OK. Tu supervises la réalisation d'MCA-123 sur MacStudio2, d'après issues/present/0123/plan.md et supervision.md. Tu confies les lots 1 à 9 un par un à un agent codeur au contexte neuf (un seul à la fois, sur la branche mca-123-ia-externe du clone /tmp/mca-123, sans worktree, sans commit), tu vérifies chaque lot, tu commites et pousses, puis tu fais toi-même le lot 10 (plateforme d'essai, preuves, contrôle complet, ticket Go, compte rendu). Aucune fusion, aucune suppression de branche.
```

### 1.3 Ce que le superviseur fait et ne fait pas

- Fait : vérifier les prérequis ; confier le lot ; relire le diff ; rejouer les contrôles du lot ; corriger la spécification quand la réalité la contredit et que les décisions prises suffisent à trancher ; commiter (`MCA-123 : …`, 72 caractères au plus) et pousser ; écrire l'entrée de supervision au fil (sur `main`, clone `/tmp/mca-123-tickets`) ; aider l'agent quand il bloque ; faire le lot 10.
- Ne fait pas : fusionner, supprimer une branche, lire un secret, croire un compte rendu sans le vérifier, lancer deux agents codeurs à la fois.

### 1.4 Dossiers

- Code : `/tmp/mca-123`, branche `mca-123-ia-externe` (née de `7a6dba05`). L'agent codeur y travaille seul ; le superviseur n'y écrit pas pendant qu'il travaille.
- Tickets : `/tmp/mca-123-tickets`, branche `main` ; après chaque poussée, `git -C /Users/fire/code/projects/arm/mca pull --ff-only`.
- Plateforme d'essai : `/Users/fire/code/projects/arm/mca-studio2`, cluster `mca-studio2`, contexte `mca-studio2-context` (lot 10 seulement).

## 2. Comment confier un lot

| Lot | Objet (`plan.md`) | Gestes de l'utilisateur | Durée indicative | Façon de confier |
|---|---|---|---|---|
| 1 | §3.1 à §3.4, §3.6 : logique pure du cœur | aucun | 1 à 2 h | sous-agent, contexte neuf |
| 2 | §3.7 : simulateur des API | aucun | 1 h | sous-agent, contexte neuf |
| 3 | §3.1 à §3.4 : relais, budgets, journal, routes d'administration | aucun | 2 h | sous-agent, contexte neuf |
| 4 | §2, §3.6 : plan des tentatives, bascule, escalades, messages | aucun | 1 à 2 h | sous-agent, contexte neuf |
| 5 | §3.5 : workers, MCA-405, test sous Linux | aucun | 1 à 2 h | sous-agent, contexte neuf |
| 6 | §3.5, §3.3, §3.4 : manifestes et Day-0 | aucun | 1 à 2 h | sous-agent, contexte neuf |
| 7 | §3.7 : script de gestion et outil du simulateur sur le cluster | aucun | 1 à 2 h | sous-agent, contexte neuf |
| 8 | §3.7 : console | aucun | 1 à 2 h | sous-agent, contexte neuf |
| 9 | documentation | aucun | 1 h | sous-agent, contexte neuf |
| 10 | §5.5, §6 : plateforme, preuves, contrôle complet, ticket Go | aucun (l'utilisateur est absent) | 3 à 5 h | superviseur |

Le superviseur vérifie chaque lot avant de confier le suivant. Un écart : il en établit la cause, applique les décisions déjà prises (spécification du fil, recommandations a à m), le note au fil.

## 3. L'entrée de supervision dans le fil

Après chaque lot vérifié : `## AAAA-MM-JJ HH:MM — Claude (Opus 5.5, supervision)`, un paragraphe par ligne : commits, chaque contrôle en commande → résultat, écarts et leur règlement. Commit de suivi poussé sur `main`.

## 4. Les lots

Les prompts complets sont rédigés au moment de confier chaque lot, à partir du gabarit ci-dessous et des renvois au plan ; ils sont recopiés dans le fil avec l'entrée de supervision du lot. Chaque prompt contient : l'accord et ses limites (§1.1), le dossier et la branche, les fichiers à lire, les décisions du plan qui le concernent (sans choix laissé à l'agent), les tests à écrire, les contrôles ciblés à jouer, les interdits (aucun commit, aucun secret lu, aucune commande sur un cluster, pas de `bin/check_all.sh` complet), et la forme du compte rendu.

```text
Tu es l'agent d'exécution du lot <n> d'MCA-123 (réparation de secours par une IA externe). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow.
Accord de l'utilisateur, transmis par le superviseur : « orchestration OK » ; « Un agent qui écrit du code travaille seul, sur la branche du ticket, sans worktree ni autre branche, et ne commite pas. »
Dossier : /tmp/mca-123, branche mca-123-ia-externe. Tu ne lis et n'écris que dans ce dossier et dans /tmp. Tu ne commites pas, tu ne pousses pas : le superviseur relit et commite.
À lire d'abord : AGENTS.md ; .claude/rules/checks-and-tests.md ; issues/present/0123/plan.md (sur main : git show origin/main:issues/present/0123/plan.md) §<…>.
Travail : <décisions du lot, fichiers, fonctions, comportements>.
Tests : <tests à écrire, et la preuve qu'ils échouent sans le code quand c'est demandé>.
Contrôles à jouer : <commandes ciblées>.
Interdits : aucun commit ; aucun secret lu (rien sous .local/secrets/, ni ~/.omlx/api_key) ; aucune commande kubectl ni action sur un cluster ; pas de bin/check_all.sh complet ; aucun test assoupli ; aucune installation sur le Mac ; tests sous Linux par Apple container seulement.
Compte rendu en français : fichiers modifiés et pourquoi, tests écrits, contrôles joués avec leur résultat exact, ce qui n'est pas fait ou pas vérifié, questions.
```

### 4.1 Vérification commune à chaque lot

1. `cd /tmp/mca-123 && git status --short && git diff --stat` : seuls les fichiers attendus.
2. Relecture du diff par le superviseur (logique, sécurité, aucune clé affichée, aucun test assoupli).
3. Contrôles ciblés du lot, rejoués par le superviseur : `python3 -m unittest -q <modules>` depuis `code/tests` ; `bash -n` et `shellcheck` des scripts touchés ; `python3 code/mca/tools/check_project_rules.py | tail -1` → `CONFORMES`.
4. Commit `MCA-123 : …` (72 caractères au plus), push, `git log @{u}..` vide.

## 5. Fin

- Contrôle complet dans `/tmp/mca-123` : `L=$(mktemp /tmp/check.XXXXXX); bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran " "$L"` → `EXIT=0`, « TOUS LES CONTRÔLES SONT VERTS ».
- Cases d'« Attendu » cochées sur preuve ; la case de l'essai réel reste ouverte ; l'issue reste dans `present/` avec `in progress` (accord de l'utilisateur : « ça reste sur la branche on teste ensemble puis au verra »).
- Ticket Go créé dans `future/` (accord de l'utilisateur, réponse 11).
- Aucune commande de fusion lancée ; celle qui servira est donnée au compte rendu.
