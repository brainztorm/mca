---
name: orchestration-ok
description: Accord de l'utilisateur, pour la seule tâche de son message, d'orchestrer des sous-agents quand c'est pertinent. Déclenché uniquement par l'utilisateur (/orchestration-ok, ou la phrase « orchestration OK » dans son message) ; jamais par l'agent.
disable-model-invocation: true
argument-hint: "[workflow] [max N]"
---
# Orchestration accordée (règle n° 2 d'`AGENTS.md`)

L'utilisateur vient d'écrire `/orchestration-ok` (ou « orchestration OK », MCA-318). Précisions éventuelles : $ARGUMENTS

## Ce que l'accord permet, et seulement cela
- L'accord explicite couvre les délégations de la tâche jusqu'à sa fin. À chaque délégation, transmettre la citation de l'utilisateur, le ticket, les opérations approuvées et les limites applicables. Le superviseur reprend ces mêmes accords après un changement d'agent, de clone ou de session.
- Il lève l'interdit d'orchestrer de la règle n° 2, **rien d'autre** : il ne vaut pas accord d'implémenter, de commiter, de fusionner, ni d'agir sur le cluster (règles n° 1 et n° 3, `AGENTS.md` §2) ; les sous-agents restent en lecture seule sauf si l'exécution de la tâche a été approuvée par ailleurs.
- Workflow multi-agents : seulement si l'argument contient `workflow`.

## Quand orchestrer (sinon, travailler seul au premier plan)
- Oui : des parties **indépendantes** à mener en parallèle (relectures de parties distinctes du code, recherches sur plusieurs sources, lecture longue pendant qu'un test tourne) ; une relecture qui doit rester indépendante de l'avis de l'agent principal.
- Non : une suite d'étapes dépendantes ; une poignée de commandes ; une vérification rapide au premier plan ; un travail déjà confié à un autre agent.

## Quels agents
- **Choisir le modèle et l'effort selon la tâche** (MCA-389) : confier l'exécution de lots ou l'écriture de code/tests à un modèle rapide et bon en code ; réserver les modèles de raisonnement profond aux audits indépendants, conceptions et causes complexes. Ne jamais réduire l'effort sur une relecture ou une conception.
- **Peu d'agents à la fois** (MCA-123) : au plus 2 sous-agents simultanés, sauf `max N` dans l'argument ; un agent seulement quand le travail le justifie vraiment.
- Agents qui écrivent (exécution approuvée seulement) : chacun dans son arbre de travail dédié, sans commit non autorisé ; l'agent principal vérifie, réunit et contrôle selon `AGENTS.md` §3.

## La consigne de chaque agent (il ne sait que ce qu'on lui écrit)
- **Aucune commande soumise à confirmation** (MCA-389) : un sous-agent ne peut pas répondre aux fenêtres `ask` de `.claude/settings.json`. Lui interdire `git restore`, `git checkout -- <fichier>`, `git stash`, `git clean`, `git branch -D`, `git commit --amend`, les installations (`brew`/`pip`/`npm`) et les gestes protégés de la plateforme hors tests unitaires.
- Fournir explicitement : but, fichiers et documents à lire, ce qui est déjà vérifié ou écarté, interdits recopiés (aucune écriture sauf exécution approuvée, aucun secret lu, aucune commande sur le cluster, pas de `mca-check` pendant qu'un autre tourne, aucun commit non prévu), format du rapport (`fichier:ligne`, scénario concret, gravité, certitude).

## Après
- Revérifier soi-même dans le code ou par une commande chaque constat important avant de le rapporter.
- Dans le compte rendu et le fil de l'issue : combien d'agents, pour quoi, avec quel modèle, ce qui a été revérifié.
