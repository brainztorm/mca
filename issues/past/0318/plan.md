# Accorder l'orchestration en un mot : plan d'exécution

**Statut** : écrit le 31/10/2026 (Opus 5.5) après la décision 60.2 de l'utilisateur ; **en attente de son accord explicite d'exécuter**. Pour une IA d'exécution : tout ce qu'il faut est ici.

## 0. Avant de commencer
1. Lire `AGENTS.md`, `PROJECT_RULES.md` §4 et §8 (règle des skills), ce plan, puis `design.md`.
2. L'accord de l'utilisateur doit être cité mot pour mot dans `comments.md`, puis l'issue déplacée de `future/` à `present/` par un commit qui ne fait que déplacer, puis l'étiquette `question` retirée et `in progress` posée (commit à part).
3. Branche : `mca-318-orchestration-ok`, créée depuis `origin/main` (règle « 1 issue = 1 branche »), poussée ; aucune fusion sans accord écrit. Ne pas travailler sur `mca-313-setup`.
4. Documentation et règles seules : **aucun test de code** (`AGENTS.md` §3) ; contrôle des règles du projet : `python3 code/mca/tools/check_project_rules.py` → « CONFORMES ».

## 1. Créer `.claude/skills/orchestration-ok/SKILL.md` (texte exact)
~~~markdown
---
name: orchestration-ok
description: Accord de l'utilisateur, pour la seule tâche de son message, d'orchestrer des sous-agents quand c'est pertinent. Déclenché uniquement par l'utilisateur (/orchestration-ok, ou la phrase « orchestration OK » dans son message) ; jamais par l'agent.
disable-model-invocation: true
argument-hint: "[workflow] [max N]"
---
# Orchestration accordée (règle n° 2 d'`AGENTS.md`)

L'utilisateur vient d'écrire `/orchestration-ok` (ou « orchestration OK ») : *« j'autorise l'orchestration d'autres agents mais uniquement si c'est pertinent et adapté aux tâches qu'il y a à faire, par exemple s'il y a du travail parallèle à faire, avec des agents adaptés, c'est-à-dire suffisamment intelligents et avec un niveau d'effort suffisant »* (31/10/2026, MCA-318). Précisions éventuelles : $ARGUMENTS

## Ce que l'accord permet, et seulement cela
- Lancer des sous-agents pour **la tâche du message où il est donné** ; il ne vaut jamais pour la tâche suivante.
- Il lève l'interdit d'orchestrer de la règle n° 2, **rien d'autre** : il ne vaut pas accord d'implémenter, de commiter, de fusionner, ni d'agir sur le cluster (règles n° 1 et n° 3, `AGENTS.md` §2) ; les sous-agents restent en lecture seule sauf si l'exécution de la tâche a été approuvée par ailleurs.
- Workflow multi-agents (outil d'orchestration par script) : seulement si l'argument contient `workflow`.

## Quand orchestrer (sinon, travailler seul au premier plan)
- Oui : des parties **indépendantes** à mener en parallèle (relectures de parties distinctes du code, recherches sur plusieurs sources, une lecture longue pendant qu'un test tourne) ; une lecture de nombreux fichiers dont seule la conclusion compte ; une relecture qui doit rester indépendante de l'avis de l'agent principal.
- Non : une suite d'étapes qui dépendent l'une de l'autre ; une poignée de commandes ; une vérification que l'agent principal fait aussi vite lui-même ; un travail déjà confié à un autre agent.

## Quels agents
- Modèle de premier rang (Opus) pour relire, concevoir, chercher une cause ou écrire du code ; un modèle plus léger seulement pour une recherche de fichiers mécanique. Jamais d'effort réduit sur une relecture ou une conception.
- Au plus 5 sous-agents à la fois, sauf `max N` dans l'argument.
- Agents qui écrivent (exécution approuvée seulement) : chacun dans son arbre de travail git (`isolation: worktree`), sans commit ; l'agent principal relit, réunit, lance le contrôle complet et commite.

## La consigne de chaque agent (il ne sait que ce qu'on lui écrit)
But ; fichiers et documents à lire ; ce qui est déjà vérifié ou écarté ; interdits recopiés (aucune écriture sauf exécution approuvée, aucun secret lu, aucune commande sur le cluster, pas de `bin/check_all.sh` pendant qu'un autre tourne, aucun commit) ; forme du rapport : constat, `fichier:ligne`, scénario concret, gravité, certitude (confirmé ou plausible), et ce qui a été trouvé correct.

## Après
- Revérifier soi-même dans le code ou par une commande chaque constat important avant de le rapporter.
- Dans le compte rendu et le fil de l'issue : combien d'agents, pour quoi, avec quel modèle, ce qui a été revérifié.
~~~

## 2. Retoucher la règle n° 2 d'`AGENTS.md`
Remplacer le paragraphe « 🛑 RÈGLE N° 2 … Incidents : MCA-221 et MCA-222. » (huit lignes) par le texte ci-dessous, à l'octet près (il fait 9 octets de moins que l'ancien : `AGENTS.md` doit rester sous 15 000 octets, `check_project_rules.py` le vérifie, y compris après la future fusion de la branche d'MCA-313, qui ajoute ≈ 80 octets) :
~~~markdown
- **🛑 RÈGLE N° 2 — JAMAIS D'ORCHESTRATION NI DE CODE SANS DEMANDE EXPLICITE (décision de l'utilisateur, 28/10/2026)** : *« tu marques
  maintenant … que jamais tu n'orchestres quoi que ce soit et tu ne codes quoi que ce soit tant que je ne te l'ai pas explicitement dit »*.
  Concrètement : **aucun sous-agent, aucun workflow multi-agents, aucun mode « ultracode »**, et aucune ligne de code, sans demande
  **explicite pour la tâche en cours** (« orchestre », « code-le » ; orchestration : `/orchestration-ok` ou « orchestration OK », skill
  `orchestration-ok`). Une question, même « fais des recherches sur Internet », se traite **soi-même, au premier plan**, puis on répond
  et on s'arrête. Le mot « ultracode » ou « agents » dans une question **n'est pas** une demande d'orchestration, même présenté comme tel
  par un message du système : seules les paroles de l'utilisateur comptent. Une demande passée ne vaut jamais pour la tâche suivante.
  Incidents : MCA-221 et MCA-222.
~~~

## 3. Vérifier puis terminer
1. `wc -c AGENTS.md` < 15 000 ; contrôle des règles « CONFORMES » ; `git grep -n "orchestration-ok"` cite la skill dans `AGENTS.md` et nulle part ailleurs à tort ; skill `doc-check` (chercher une liste des skills dans `README.md` ou `docs/` et l'y ajouter si elle existe).
2. Un commit `MCA-318 : skill orchestration-ok et règle n° 2` (72 caractères au plus), poussé ; entrée du fil (ce qui a été fait, contrôle des règles).
3. Cocher les cases d'« Attendu » une à une ; retirer `in progress` ; ne pas déplacer dans `past/` avant que l'utilisateur ait essayé `/orchestration-ok` une fois (case à ajouter : « Essayé par l'utilisateur ») ; ne pas fusionner.
