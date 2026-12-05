---
name: supervision-plan
description: Rédige le supervision.md qui accompagne tout plan d'implémentation (lots, prompts autonomes pour l'agent d'exécution, contrôles du superviseur). Obligatoire avec tout plan.md (MCA-342).
---
# Rédiger le supervision.md d'une issue

Cette procédure dit quand rédiger le `supervision.md` d'une issue, ce qu'il contient et comment découper le travail en lots ; la règle est dans `PROJECT_RULES.md` §4.3.

## Quand

- **Dès que l'utilisateur prend une issue en main et demande que son implémentation soit travaillée** (`future/` ou `present/`), l'agent rédige `plan.md` **et** `supervision.md` sans qu'on le lui demande (MCA-342). Les deux se présentent ensemble à l'utilisateur.
- **Toute issue planifiée, petite comprise** : une petite issue a un `supervision.md` d'un seul lot.
- **Seulement l'issue que l'on travaille** : aucune autre issue n'est complétée d'avance.

## Les rôles

- **Planification et supervision** : rédige `plan.md` et `supervision.md` ; puis, sur l'accord de l'utilisateur, confie chaque lot, vérifie le travail rendu, écrit son constat dans le fil et rend compte.
- **Exécution** (le modèle choisi par l'utilisateur) : réalise un lot exactement comme le prompt le dit, puis s'arrête.
- Le document et les prompts nomment les rôles, jamais le modèle de l'exécuteur (MCA-361). L'exécuteur signe le fil et les commits de son vrai nom et de son vrai modèle.

## Ce que le supervision.md contient

Modèle : le `supervision.md` de MCA-409. Dans l'ordre :

1. **Objet** en une phrase, et lien avec `plan.md` (renvoi « `plan.md` §3.2 » sans recopie).
2. **Avant de commencer** :
   - accord explicite d'orchestrer (`AGENTS.md`, règle n° 2) ;
   - message de lancement du superviseur en bloc `text` ;
   - ce que le superviseur fait et ne fait pas (coder, corriger, fusionner, installer, lire un secret, croire un compte rendu sans vérifier) ;
   - **son dossier de travail** : son worktree détaché, créé avec `git worktree add --detach /tmp/mca-agent-<id> origin/main` après actualisation d'`origin/main`. Indiquer le chemin absolu et la recette hors ligne (`GOMODCACHE=... GOPROXY=off`) pour y rejouer les contrôles. Chaque agent utilise son propre worktree (MCA-324).
3. **Comment confier un lot** : tableau (lot, objet avec renvoi au plan, gestes utilisateur, durée indicative, façon de confier). Le superviseur vérifie chaque lot avant le suivant.
   - Un sous-agent quand le lot ne demande aucun geste utilisateur ; une **session ouverte par l'utilisateur** quand le lot demande ses gestes ou de longues attentes.
4. **L'entrée de supervision dans le fil**, après chaque lot vérifié : titre `## AAAA-MM-JJ HH:MM — <nom> (<modèle>, supervision)`, chaque contrôle en commande → résultat, commit de suivi.
5. **Pour chaque lot** : prérequis vérifiés, prompt complet en bloc `text`, liste numérotée de commandes de vérification avec résultats attendus.
6. **Fin**. Vérifier la publication sur `main`, effectuer la clôture de l'issue (`past/` seul dans son commit), pousser le commit de clôture et rendre compte. Proposer une commande de fusion seulement si l'utilisateur avait demandé une branche d'exception. Son exécution exige son accord explicite.

## Découper en lots

- Un lot tient dans une session de l'agent d'exécution, avec de la marge de contexte, et finit dans un état vérifiable (commit, contrôle vert ou relevé daté).
- Un lot qui demande des gestes de l'utilisateur ou de longues attentes est séparé de ceux qui n'en demandent pas.
- Une fusion, installation, désinstallation ou geste difficile à défaire forme un lot à lui seul.
- **Le prompt ne laisse aucun choix à l'agent** : chaque décision est déjà prise dans le plan.
- Avant de remettre un lot touchant le banc réel, spécifier directement depuis `config/mca.env` le cluster (`mca-cluster`), le contexte (`mca-cluster-context`), les hôtes (`*.mca.local`) et l'état de départ attendu ; ne jamais démarrer ou redémarrer `container system` lorsqu'un cluster `kiac` existe (MCA-389).

## Gabarit du prompt d'un lot

```text
Tu es l'IA d'exécution de MCA-<n> (<titre>). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Ton dossier de travail est /tmp/mca-agent-<id>, un worktree détaché depuis origin/main. Depuis MCA/, exécute git fetch origin puis git worktree add --detach /tmp/mca-agent-<id> origin/main. Tu lis et écris uniquement dans ton worktree et les fichiers temporaires de ta tâche sous /tmp, sauf pour la synchronisation Git du dossier principal. Renseigner une branche mca-<n>-<sujet> ici seulement si l'utilisateur l'a demandée explicitement.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; <plan.md, sections du lot>.

Accord de l'utilisateur : « J'autorise l'exécution du lot <X> du plan de MCA-<n> (<objet>), avec ses tests et ses documents, et rien d'autre. »

Règles :
- Un sujet = un commit `MCA-<n> : …` de 72 caractères au plus.
- Synchronise avec `git fetch origin && git rebase origin/main` avant le contrôle final. Applique les contrôles proportionnés d'AGENTS.md §3. Pour la documentation ordinaire, les règles et le suivi, exécute uniquement check-project-rules. Pour les documents lus par le code, ajoute les contrôles ciblés. Pour le code ou la configuration, exécute mca-check --all une seule fois en fin de ticket avant le push final. Pour les lots intermédiaires, cible les contrôles touchés. Indique les commandes du lot et, pour le mode hors ligne, le chemin du cache Go avec GOMODCACHE=<chemin> GOPROXY=off.
- Pousse chaque commit validé aussitôt sur origin avec `git push origin HEAD:main` ou vers la branche d'exception prévue. Vérifie que le push est arrivé sur GitHub et qu'aucun commit validé ne reste local.
- Après le push, retire ton worktree depuis MCA/ avec `git worktree remove /tmp/mca-agent-<id>`, puis exécute `git pull --ff-only` dans MCA/ si le dossier est propre et sur main.
- En cas d'arrêt avant validation (AGENTS.md §1), conserve le chantier dans ton worktree et indique son chemin et son état exact au compte rendu. Réserve tout commit WIP à la branche d'exception explicitement demandée. Main reçoit uniquement du travail vérifié.
- Interdits propres au lot : fusion, cluster, secrets, fichiers hors périmètre.
- Le fil s'écrit une seule fois, à la fin du lot ou à tout arrêt : titre `## <date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, exécution)`, un paragraphe par ligne, commande → résultat. Pendant le lot, les relevés vont dans `.local/state/mca<n>-<lot>-notes.txt`.
- Si la réalité contredit le plan, suspendre et consigner le fait pour le superviseur.

Vérifiable à la fin : <commits attendus, fichiers, commandes et résultats>.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

Un `supervision.md`, comme un plan, n'est jamais un feu vert (`AGENTS.md`, règles n° 1 à 3).

## Rédaction

- Un prompt s'écrit pour être collé tel quel, avec les chemins absolus, les commandes complètes et les textes attendus. Préciser la branche uniquement en cas d'exception.
- Pas de barre verticale dans un tableau quand elle fait partie d'une commande : commandes en listes et en blocs de code.
- Les textes attendus dans les journaux et sorties sont relevés dans le code Go, jamais devinés.
- Le document suit `PROJECT_RULES.md` §8 (une phrase d'objet en tête).
