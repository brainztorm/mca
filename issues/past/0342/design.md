# Un supervision.md pour toute implémentation planifiée : règle proposée et mise en place

Ce document propose le texte de la règle, l'endroit où l'écrire, le contenu attendu d'un `supervision.md`, et les points que l'utilisateur doit encore trancher avant la mise en place.

## 1. La règle, en une phrase

Quand un agent planifie l'implémentation d'une issue (son `plan.md`), il rédige aussi un `supervision.md` dans le dossier de l'issue : le travail découpé en lots qu'un agent d'exécution moins puissant peut faire sans se poser de question, avec pour chaque lot le prompt à lui confier et les contrôles qui prouvent que le lot est bien fait.

Mots de l'utilisateur (01/11/2026) : *« lorsqu'un agent planifie l'implémentation, il doit créer ce fichier supervision.md qui adapte le travail pour un agent moins animant et divise par lots pour qu'il soit adapté à cet agent moins intelligent. Dès lors l'agent moins intelligent n'aura plus à se poser de questions et saura exactement ce qu'il doit faire. »*

## 2. Où l'écrire

| Endroit | Ce qui y va | Raison |
|---|---|---|
| `PROJECT_RULES.md` §4.3 (contenu d'un dossier d'issue) | une ligne `supervision.md` dans l'arbre, après `plan.md` ; une phrase : tout `plan.md` d'implémentation s'accompagne d'un `supervision.md` | c'est là que le projet dit quels documents a une issue et quand ; la règle est générale, pas propre à des fichiers de code (sinon elle irait dans `.claude/rules/`) |
| une skill, par exemple `.claude/skills/supervision-plan/SKILL.md` | le gabarit et les critères de découpage (§3 ci-dessous) | une procédure répétable va dans une skill (`PROJECT_RULES.md` §8) ; elle ne se charge que lorsqu'on rédige un plan |
| skill `issue-workflow` | une ligne : planifier = `plan.md` + `supervision.md` | c'est la procédure que lisent les agents qui font avancer une issue |
| `AGENTS.md` (§6, discipline de travail) | une ligne de renvoi | les agents lisent `AGENTS.md` à chaque session ; il fait 13 533 octets sur `main` à `93d5697`, la place existe |

Ce sont des règles : elles se commitent directement sur `main` (MCA-323).

## 3. Ce qu'un supervision.md contient (d'après celui d'MCA-313)

1. **Objet** en une phrase, et le lien avec `plan.md` : le plan dit quoi faire, `supervision.md` dit qui le fait, dans quel ordre, et comment on vérifie ; il ne recopie pas le plan.
2. **Message de lancement du superviseur**, avec la phrase d'accord de l'utilisateur pour orchestrer (`AGENTS.md`, règle n° 2) ; sans elle, rien n'est confié.
3. **Rôle du superviseur** : confier, vérifier, écrire son constat dans le fil, rendre compte ; il ne code pas, ne corrige pas, ne fusionne pas, et ne croit aucun compte rendu sans le vérifier.
4. **Dossier de travail** du superviseur (son propre clone dans `/tmp`, jamais le dossier d'un autre agent, MCA-324) et la recette pour y rejouer les contrôles.
5. **Tableau des lots** : objet (renvoi au plan), gestes de l'utilisateur, durée indicative, façon de confier (sous-agent, ou session ouverte par l'utilisateur quand le lot demande ses gestes : un sous-agent ne lui parle pas).
6. **Pour chaque lot** : prérequis ; le prompt complet (rôle, dossier, fichiers à lire, accord de l'utilisateur écrit pour ce lot seulement, règles, ce qui doit être vérifiable à la fin, consigne de s'arrêter à la fin du lot) ; puis la vérification du superviseur, en liste numérotée de commandes à copier telles quelles et de résultats attendus.
7. **Fin** : dernière vérification, gestes de clôture de l'issue, compte rendu, commande de fusion proposée sans être lancée.

**Critères de découpage en lots** (à écrire dans la skill) :
- un lot tient dans une session de l'agent d'exécution, avec de la marge de contexte ;
- un lot finit dans un état vérifiable : commit poussé, contrôle vert, ou relevé daté ;
- un lot qui demande des gestes de l'utilisateur, ou de longues attentes, est séparé de ceux qui n'en demandent pas ;
- une fusion, une installation, une désinstallation ou tout geste difficile à défaire forme un lot à lui seul ;
- le prompt ne laisse aucun choix à l'agent : chaque décision est déjà prise dans le plan ; ce qui reste ouvert est une question à l'utilisateur, posée avant de confier le lot.

**Rédaction** : un prompt est écrit pour être collé tel quel. Pas de barre verticale dans un tableau quand elle fait partie d'une commande (elle s'y écrit `\|` et la commande copiée change de sens) : listes et blocs de code. Les textes attendus dans les journaux sont relevés dans le code, pas devinés.

## 4. Points à trancher par l'utilisateur avant la mise en place

Chacun se pose au format de la skill `user-arbitration` (question numérotée, options, effets pour les développeurs, l'administrateur et les applications de la chaîne, effet d'une non-réponse, recommandation).

1. **Quelles issues ?** Toutes celles dont on planifie l'implémentation, ou seulement celles dont le plan dépasse un lot (une petite correction n'aurait pas de `supervision.md`). Proposition de l'agent : toutes, avec un `supervision.md` d'un seul lot pour les petites, pour que la règle n'ait pas d'exception.
2. **Les issues déjà dans `present/`** (sur `main` au 01/11/2026 : MCA-10, MCA-38, MCA-120, MCA-149, MCA-186, MCA-202, MCA-204, MCA-214 ; MCA-313, dans `present/` sur sa branche, a déjà le sien ; et celles qui y entreront avant la mise en place) : en rédiger un au moment où l'on reprend leur plan, ou tout de suite. Proposition : au moment où l'on reprend leur plan.
3. **Un contrôle automatique ?** `PROJECT_RULES.md` §8 : « une règle qui ne souffre aucune exception devient un contrôle automatique ». Le contrôle des règles pourrait vérifier qu'une issue de `present/` qui a un `plan.md` a aussi un `supervision.md`. C'est du code (contrôle complet), et il faudrait d'abord régler le point 2. Proposition : oui, une fois le point 2 réglé.
4. **Quels modèles ?** Les mots de l'utilisateur parlent d'un agent « moins intelligent » ; aujourd'hui, Opus 5.5 planifie et supervise, Sonnet 5.5 exécute. La règle peut nommer ces rôles (planification et supervision, exécution) sans figer les modèles, pour survivre à leurs changements. Proposition : nommer les rôles, citer les modèles actuels en exemple.

## 5. Ce qui ne change pas

- Un `supervision.md`, comme un plan, n'est pas un feu vert : chaque lot ne s'exécute que sur l'accord explicite de l'utilisateur, écrit dans le prompt du lot qu'il confie ou approuve (`AGENTS.md`, règles n° 1 et n° 3).
- L'orchestration reste soumise à sa demande explicite pour la tâche en cours (règle n° 2), et les outils `Agent` et `Workflow` demandent son accord à l'écran (`.claude/settings.json`, MCA-336).
- Une relecture de ce document par l'utilisateur n'est jamais obligatoire (MCA-329) : seules ses décisions et ses accords le sont.

## 6. Décisions de l'utilisateur et question supplémentaire

Réponses de l'utilisateur aux quatre points du §4 (01/11/2026, citées mot pour mot dans le fil) : 1, toutes les issues planifiées, un seul lot pour les petites ; 2, une issue déjà planifiée reçoit son `supervision.md` seulement quand on reprend son plan ; 3, un contrôle automatique vérifie la présence du fichier, une fois le point 2 réglé ; 4, la règle nomme les rôles, planification et supervision (Opus), exécution (Sonnet).

**Le moment où naît le `supervision.md`** (précision de l'utilisateur, 01/11/2026, citée dans le fil) : la planification se fait dans `future/` comme dans `present/`, au fil de l'eau. Le `supervision.md` est obligatoire, et l'agent le rédige sans qu'on le lui demande, quand l'utilisateur prend une issue en main et demande que son implémentation soit travaillée : le plan d'implémentation et ses lots naissent ensemble, quel que soit le dossier de l'issue.

### La règle ne concerne que l'issue que l'on travaille

Une question 5, sur les autres issues, a été posée puis retirée : elle n'avait pas lieu d'être. L'utilisateur, 01/11/2026 : *« Il n'y a pas à traiter des tickets en avance. Quand je l'ai reprendrai et qu'on s'occupera de la partie implémentation, du plan et de ce qui doit être vraiment fait, là je veux qu'il y ait une règle qui me rappelle et qui rappelle à l'agent qu'un fichier supervision doit être fait pour pouvoir orchestrer au mieux le travail de la réalisation »*.

Ce que la règle doit faire : **rappeler**, à l'utilisateur et à l'agent, au moment où l'on reprend une issue pour travailler son implémentation (le plan, ce qui doit vraiment être fait), qu'un `supervision.md` doit être rédigé pour orchestrer la réalisation. Le rappel est écrit là où on le lit à ce moment-là : `PROJECT_RULES.md` §4.3, la skill `issue-workflow` (prendre en main une issue), la skill de rédaction, `AGENTS.md`.

Le contrôle automatique (réponse 3) suit la même idée : il ne s'occupe que de l'issue dont l'utilisateur travaille l'implémentation, jamais des autres issues, existantes ou non. Sa forme exacte (comment il reconnaît l'issue que l'on travaille) se décide dans le plan.

*Détails techniques pour l'agent* : `code/mca/tools/check_project_rules.py` ; test dans `code/tests/` qui échoue sans le contrôle (`.claude/rules/checks-and-tests.md`) ; `PROJECT_RULES.md` §9 décrit le contrôle.


## 7. Arbitrage 1 — validation bloquée par les restrictions d’exécution (16/11/2026)

Fonctionnellement, il s’agit de vérifier automatiquement la modification avant sa fusion. Le rappel de supervision fonctionne dans les tests dédiés ; le contrôle général rencontre des refus du bac à sable lorsqu’il cherche les processus locaux ou ouvre un serveur local de test. Cela empêche d’obtenir la preuve générale, sans démontrer un défaut du rappel lui-même. Le résultat attendu est une validation complète exploitable avant toute fusion.

Question 1 : faut-il autoriser une nouvelle exécution du même contrôle dans le clone jetable avec les permissions nécessaires, ou conserver la validation en attente ? La consigne d’arrêt au premier blocage imprévu impose de rendre cette décision à l’utilisateur.

| Option | Développeurs | Administrateur | Applications | Coût et réversibilité |
|---|---|---|---|---|
| 1.1 Rejouer le contrôle avec les permissions nécessaires (recommandé) | Obtiennent une preuve générale avant fusion | Aucun geste sur la plateforme ; processus et serveurs locaux de test autorisés | Aucun déploiement | Une exécution supplémentaire, durée à mesurer ; clone jetable |
| 1.2 Garder la validation en attente | Branche disponible mais sans validation générale | Aucun geste supplémentaire | Aucun déploiement | Aucun calcul supplémentaire ; reprise possible plus tard |

Sans réponse : branche poussée, aucune fusion, dernière case ouverte. Recommandation : 1.1, pour vérifier le changement dans les conditions requises par les tests sans modifier ceux-ci. Bloqués : validation générale et clôture. Disponibles : code et tests dédiés poussés, preuve rouge et verte, journal du contrôle conservé.

Détails techniques pour l’agent : Codex (GPT-6), machine MacStudio1 ; commit `6879f10e625e2f1298fa925b38f0f5ede8be8c04`. `bin/check_all.sh` lancé dans un clone propre sous `/tmp`, avec `MCA_VENV_CONSOLE` et `MCA_TEST_CONTROLLER_IMAGE` demandés. Refus observés : `Operation not permitted: 'ps'` dans `test_gitops_remove.sh` et `PermissionError: [Errno 1] Operation not permitted` à l’ouverture de sockets de test (notamment `test_sonar_gate`). Neuf groupes en échec immédiat, puis interruption SIGINT des dernières suites restées actives : EXIT=130 ; contrôle complet non validé. Réussite des tests d’écran non prouvée. Journal et code retour conservés dans `.local/state/mca342-20261116/`. Aucun changement des tests ni relance hors bac à sable sans décision.

### Décision et résultat de l’arbitrage 1

Le 2026-11-16 16:54, l’utilisateur répond « 1.1 » : relance autorisée avec les permissions nécessaires. Exécution par Codex (GPT-6) sur MacStudio1, même commit `6879f10e625e2f1298fa925b38f0f5ede8be8c04`, nouveau clone propre jetable. Résultat : EXIT=0, « TOUS LES CONTRÔLES SONT VERTS » ; 1 632 tests Python (un test individuel sauté), 336 tests Textual réussis, aucun groupe sauté. Journal : `.local/state/mca342-20261116/check-all-retry.log` ; code retour : `check-all-retry.exit`. Blocage levé, aucune fusion ni clôture autorisée par cette réponse.
