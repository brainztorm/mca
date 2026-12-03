# Supervision — les tests se passent d'oMLX quand il n'est pas disponible

Ce document découpe `plan.md` d'MCA-371 en lots qu'un agent d'exécution fait sans se poser de question, avec le prompt de chaque lot et les contrôles que rejoue le superviseur. Le plan dit quoi faire ; ce document dit qui le fait, dans quel ordre et comment on le vérifie.

## Avant de commencer

- **Mission actuelle** : l'utilisateur n'a pas accordé l'orchestration (`AGENTS.md`, règle n° 2) ; la planification, l'exécution et la vérification sont faites par le même agent, seul, au premier plan. Ce document reste écrit pour un exécutant distinct, au cas où l'utilisateur voudrait en confier un lot.
- Dossier de travail : un clone de `main` sous `/tmp` (jamais `mca`), branche `mca-371-omlx-indisponible`. Rejouer les contrôles : `cd /tmp/mca-371 && git status --short && git log --oneline -5`.
- Le superviseur confie, vérifie, écrit son constat au fil et rend compte ; il ne code pas, ne corrige pas, ne fusionne pas, ne lit aucun secret.

## Lots

| Lot | Objet (renvoi au plan) | Gestes de l'utilisateur | Durée indicative | Façon de confier |
|---|---|---|---|---|
| A | le préflight du pod rend `3` (`plan.md` §1) | aucun | 20 min | session ou sous-agent |
| B | le Day-0 classe, résume et rend `3` (`plan.md` §2) | aucun | 1 h 30 | session ou sous-agent |
| C | installation et console traitent `3` (`plan.md` §3) | aucun | 30 min | session ou sous-agent |
| D | documents (`plan.md` §4) | aucun | 30 min | session ou sous-agent |
| E | preuves : avant/après, essai réel, contrôle complet (`plan.md` §5) | aucun | 1 h 30 | le superviseur seul |

Un lot à la fois, dans l'ordre. Si un lot échoue à la vérification, on s'arrête et on pose la question (skill `user-arbitration`).

## Gabarit commun des prompts

```text
Tu es l'IA d'exécution d'MCA-371 (les tests de la plateforme se passent d'oMLX quand il n'est pas disponible). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle.

Dossier : /tmp/mca-371, branche mca-371-omlx-indisponible. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; issues/future/0371/plan.md (sections du lot) ; design.md (options retenues).

Accord de l'utilisateur : « J'autorise l'exécution du lot <X> du plan d'MCA-371, avec ses tests et ses documents, et rien d'autre. »

Règles : un sujet = un commit « MCA-371 : … » de 72 caractères au plus, poussé aussitôt ; à l'arrêt comme à la fin, tout est commité et poussé (git status --short et git log @{u}.. vides, dits au compte rendu) ; pas de contrôle complet (réservé au lot E) ; aucun secret lu ; aucune fusion ; aucun cluster sauf indication du lot ; si la réalité contredit le plan, arrête-toi, écris le constat au fil et pose la question numérotée (skill user-arbitration).

Puis arrête-toi et rends un compte rendu en français : commits, vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

## Lot A — le préflight du pod rend `3`

- **Prérequis** : branche à `b8e5ba5` plus les commits de ticket ; arbre propre.
- **Prompt** : gabarit commun avec `<X>` = A. Travail : `plan.md` §1 (constante, deux cas, 403, tests). Vérifiable : `python3 -m unittest code/tests/test_llm_preflight.py` → `OK` ; un commit « MCA-371 : le préflight rend 3 quand oMLX est indisponible ».
- **Vérification du superviseur** : (1) `python3 -m unittest code/tests/test_llm_preflight.py 2>&1 | tail -3` → `OK` ; (2) `git show --stat HEAD` → deux fichiers (`llm_preflight.py`, `test_llm_preflight.py`) ; (3) `grep -n "INDISPONIBLE" code/mca/workers/llm_preflight.py` → deux lignes ; (4) le test de l'en-tête invalide attend toujours `1`.

## Lot B — le Day-0 classe, résume et rend `3`

- **Prérequis** : lot A vérifié.
- **Prompt** : gabarit commun avec `<X>` = B. Travail : `plan.md` §2, points 1 à 10, un seul sujet de commit « MCA-371 : verdict « les tests passent sauf oMLX » et code 3 ». Vérifiable : `bash code/tests/test_day0_generation.sh` → `TOUS LES CONTRÔLES DE GÉNÉRATION RÉUSSISSENT` ; `shellcheck bin/mca-init-day0-kiac_mca.sh` sans nouvel avertissement.
- **Vérification du superviseur** : (1) `bash code/tests/test_day0_generation.sh 2>&1 | tail -3` ; (2) les cas du quatrième verdict, de la rubrique « NON JOUÉ », de la classification et de la fenêtre de 20 lignes figurent dans la sortie en `ok` ; (3) `grep -n "exit 3" bin/mca-init-day0-kiac_mca.sh` → la ligne de fin ; (4) `SKIP_LLM_PREFLIGHT` : les lignes 3697 et 4174 d'origine sont inchangées dans leur effet (`git diff` relu).

## Lot C — installation et console

- **Prérequis** : lot B vérifié.
- **Prompt** : gabarit commun avec `<X>` = C. Travail : `plan.md` §3. Vérifiable : `python3 -m unittest code/tests/test_console_deroule.py` et `bash code/tests/test_setup.sh` → `OK` ; un commit « MCA-371 : l'installation et la console traitent le code 3 ».
- **Vérification du superviseur** : (1) les deux commandes ci-dessus ; (2) un test de console prouve la cause « n'est pas joué » pour le code 3 et l'ancien diagnostic pour un autre code.

## Lot D — documents

- **Prérequis** : lot C vérifié.
- **Prompt** : gabarit commun avec `<X>` = D. Travail : `plan.md` §4 ; `docs/manuals/commands/all-commands.md` est lu par la console : `python3 -m unittest code/tests/test_console_manuel.py` s'il existe, sinon le test qui charge ce manuel. Vérifiable : `grep -rn "SKIP_LLM_PREFLIGHT\|NON JOUÉ" docs/` cohérent ; un commit « MCA-371 : manuels, oMLX non joué ».
- **Vérification du superviseur** : relire les trois documents modifiés ; `python3 code/mca/tools/check_project_rules.py | tail -1` → `CONFORMES`.

## Lot E — preuves (le superviseur seul)

Voir `plan.md` §5 : preuve avant/après sur le code d'avant, essai réel sur `mca-cluster` dans les trois situations, contrôle complet, cases cochées, clôture. Aucune fusion.

## Fin

Dernière vérification : toutes les cases d'« Attendu » cochées avec leur preuve au fil ; `in progress` retirée ; déplacement dans `past/` seul dans son commit ; compte rendu ; fusion proposée **sans être lancée** : `git checkout main && git merge --no-ff mca-371-omlx-indisponible` (jamais sans l'accord de l'utilisateur).
