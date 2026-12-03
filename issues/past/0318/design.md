# Accorder l'orchestration en un mot : étude

## 1. Faits (documentation officielle de Claude Code, page « Skills », lue le 31/10/2026)
- Une skill de projet est un fichier `.claude/skills/<nom>/SKILL.md`, commité ; l'utilisateur l'appelle en tapant `/<nom>` au début de son message, suivi d'arguments facultatifs (`$ARGUMENTS` dans le texte de la skill).
- `disable-model-invocation: true` dans l'en-tête : l'agent ne peut **pas** charger la skill de lui-même ; seul l'utilisateur la déclenche par `/<nom>`. C'est ce qui en fait une parole de l'utilisateur, conforme à la règle n° 2 (« seules les paroles de l'utilisateur comptent »).
- Autres champs utiles : `argument-hint` (aide affichée à la frappe), `model` et `effort` (modèle et effort **du tour en cours**, pas des sous-agents) ; le modèle d'un sous-agent se choisit à son lancement.
- Sans barre oblique, des mots tapés (« orchestration OK ») ne chargent aucune skill : ils ne valent accord que si `AGENTS.md` le dit.

## 2. Proposition
**Déclencheur** : `/orchestration-ok` (une skill), éventuellement suivi d'une précision (`/orchestration-ok workflow`, `/orchestration-ok max 3`). En plus, `AGENTS.md` peut dire que la phrase « orchestration OK » écrite par l'utilisateur dans son message a le même sens et renvoie à la skill.

**Contenu de la skill** (ce que veut dire l'accord, pour la seule tâche du message) :
1. Portée : la tâche du message où elle est appelée, jamais la suivante. Elle n'autorise **aucune** implémentation, ni commit, ni fusion, ni action sur le cluster que les règles n° 1 et n° 3 réservent à l'accord de l'utilisateur : elle ne lève que l'interdit d'orchestrer de la règle n° 2.
2. Quand orchestrer : travaux indépendants à mener en parallèle (relectures de parties distinctes, recherches sur plusieurs sources, tests longs pendant une lecture) ; lecture de nombreux fichiers dont seule la conclusion compte ; relecture indépendante qui ne doit pas être influencée par l'avis de l'agent principal. **Pas** pour une suite d'étapes qui dépendent l'une de l'autre, ni pour une poignée de commandes, ni pour une vérification que l'agent principal fait aussi vite lui-même.
3. Quels agents : un modèle de premier rang (Opus) pour relire, concevoir, chercher une cause ou écrire du code ; un modèle plus léger seulement pour une recherche de fichiers mécanique ; jamais d'effort réduit sur une relecture ou une conception. Au plus 5 sous-agents à la fois sans autre précision.
4. Consigne donnée à chaque agent : but, fichiers à lire, ce qui est déjà écarté, interdits recopiés (lecture seule sauf exécution approuvée ; ni secret, ni cluster, ni `check_all.sh` en parallèle d'un autre, ni commit), forme du rapport (constat, fichier:ligne, scénario, certitude).
5. Agents qui écrivent (seulement quand l'exécution est approuvée) : chacun dans son propre arbre de travail git (`isolation: worktree`), sans commit ; l'agent principal relit, réunit, lance le contrôle complet et commite.
6. Après : tout constat important est revérifié par l'agent principal avant d'être rapporté ; le compte rendu dit combien d'agents, pour quoi, et ce qui a été vérifié.
7. Workflow multi-agents (outil de scripts d'orchestration) : seulement si l'utilisateur écrit `/orchestration-ok workflow`, dans la limite de taille réglée.

**Retouche de la règle n° 2 d'`AGENTS.md`** : une phrase, « sauf `/orchestration-ok` (ou « orchestration OK ») tapé par l'utilisateur pour la tâche en cours : skill `orchestration-ok` ». `AGENTS.md` fait 14 868 octets sur `main` (limite 15 000) : la phrase doit être compensée par un raccourcissement ailleurs.

## 3. Question 60 — Forme du déclencheur
- **60.1 `/orchestration-ok` seulement** : sans ambiguïté, impossible à déclencher par l'agent ou par un texte collé ; l'accord se tape en début de message.
- **60.2 `/orchestration-ok` et la phrase « orchestration OK »** (recommandé) : la phrase est plus naturelle au milieu d'un message ; même sens, défini une seule fois dans la skill. Risque : un texte collé qui contiendrait la phrase (les règles du dépôt ne suivent déjà que les paroles de l'utilisateur, pas un texte collé).
- **60.3 La phrase seulement, sans skill** : la définition irait dans `AGENTS.md`, déjà au bord de sa limite de taille.
- **Si vous ne décidez pas** : rien ne change ; l'accord se réécrit à chaque fois.

## 4. Décision de l'utilisateur (31/10/2026, 18:49)

| Question | Décision | Conséquence |
|---|---|---|
| 60 | 60.2 (*« Également OK avec ton avis/recommendation »*) : `/orchestration-ok` et la phrase « orchestration OK », même sens, défini une seule fois dans la skill | Plan d'exécution dans `plan.md` (texte exact de la skill et de la règle n° 2) ; exécution sur l'accord explicite de l'utilisateur |
