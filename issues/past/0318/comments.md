## 2026-10-31 18:31 — utilisateur
« je voudrais savoir si je peux faire un skills de ça ... parce qu'à chaque fois je suis obligé de réécrire tout ça ... je voudrais qu'en un mot par exemple exemple orchestration OK; eh bien tu reprennes ce que veut dire pour moi orchestration OK : c'est-à-dire j'autorise l'orchestration d'autres agent mais uniquement si c'est pertinent et adapté aux tâches qu'il y a à faire, par exemple si il y a du travail parallèle à faire et que l'agent peut orchestrer des agents adaptés pour cela c'est-à-dire suffisamment intelligent et avec un niveau d'effort suffisant. Tu peux compléter en faisant une recherche sur Internet mais l'idée est de ne pas me répéter à chaque fois et de pouvoir déclencher les choses par quelques mots seulement »

## 2026-10-31 18:50 — Claude (Opus 5.5, conception)
Issue créée sur `main` dans `future/` avec l'étiquette `question`. Recherche : page « Skills » de la documentation officielle de Claude Code (en-tête `disable-model-invocation`, appel par `/<nom>`, arguments). Proposition et question 60 dans `design.md`. Rien d'autre n'est écrit : la skill et la retouche d'`AGENTS.md` attendent la décision et l'accord de l'utilisateur. Documentation seule : contrôle des règles, aucun test de code.

## 2026-10-31 18:49 — utilisateur
Réponse à la question 60, dans le fil d'MCA-313 (question numérotée 6 dans le chat) : « 6. Également OK avec ton avis/recommendation. »

## 2026-10-31 19:00 — Claude (Opus 5.5, planification)
Décision 60.2 reportée dans `design.md` (§4) ; première case d'« Attendu » cochée. `plan.md` écrit : texte exact de la skill `orchestration-ok` (`disable-model-invocation: true`, arguments `workflow` et `max N`) et de la règle n° 2 d'`AGENTS.md` (9 octets de moins que l'actuelle), branche `mca-318-orchestration-ok` depuis `origin/main`, contrôle des règles. L'étiquette `question` reste : le plan attend l'accord explicite de l'utilisateur. Documentation seule : contrôle des règles, aucun test de code.

## 2026-10-31 18:52 — utilisateur
Accord d'exécuter le plan : « Exécute MCA-318 selon [le plan.md d'MCA-318 ; chemin retiré, PROJECT_RULES.md §4.6] (branche mca-318-orchestration-ok depuis origin/main) : c'est mon accord explicite pour ce plan. »

## 2026-10-31 18:55 — Claude (Opus 5.5, exécution)
Branche `mca-318-orchestration-ok` créée depuis `origin/main` et poussée ; issue passée dans `present/` (commit de déplacement seul) ; étiquette `question` retirée, `in progress` posée. Correction de l'entrée précédente : la citation mot pour mot de l'accord contenait le chemin de l'issue, que le contrôle des règles refuse (§4.6) ; ce chemin seul est remplacé par une mention entre crochets, le reste est inchangé.

## 2026-10-31 18:58 — Claude (Opus 5.5, exécution)
Fait selon `plan.md` : skill `.claude/skills/orchestration-ok/SKILL.md` créée avec le texte exact du plan (§1 ; `disable-model-invocation: true`, 30 lignes) ; règle n° 2 d'`AGENTS.md` remplacée par le texte exact du plan (§2). Vérifications : `wc -c AGENTS.md` → 14 859 octets (14 868 avant, −9 comme prévu ; 98 lignes) ; `python3 code/mca/tools/check_project_rules.py` → « RÈGLES DU PROJET : CONFORMES » ; `git grep -n "orchestration-ok"` hors des issues → `AGENTS.md` seulement (lignes 19 et 20) ; skill `doc-check` : aucune liste des skills dans `README.md` ni `docs/`, rien à ajouter. Documentation et règles seules : aucun test de code. Cases cochées, case « Essayé par l'utilisateur » ajoutée et laissée ouverte ; étiquette `in progress` retirée ; l'issue reste dans `present/` jusqu'à cet essai ; aucune fusion sans accord.

## 2026-11-07 18:59 — utilisateur
Réponse à la question 4 du bilan du projet du 07/11/2026 (fusionner la branche d'MCA-318, l'accord d'orchestration en un mot, puis l'essayer une fois), citée mot pour mot : « 4.1 ». Réponse à la question 5 (relancer le contrôle complet, puis pousser s'il est vert) : « 5.1 ».

## 2026-11-07 18:59 — Claude (Sonnet 5.5)
Branche fusionnée dans `main` (commit `a63c46b`) : l'issue est dans `present/`, la skill `orchestration-ok` (`disable-model-invocation: true`) et la règle n° 2 d'`AGENTS.md` sont en service, `AGENTS.md` à 14 969 octets et 96 lignes. Reste la dernière case, qui est à vous : taper une fois `/orchestration-ok` (ou « orchestration OK ») pour l'essayer. Rien n'a été orchestré avec cette skill aujourd'hui. Preuve sur FastBookPro (`scutil --get LocalHostName`), cluster `mca-cluster` non sollicité par le contrôle, `main` au commit `a63c46b` (tête des trois fusions), avec `MCA_TEST_CONTROLLER_IMAGE=docker.io/local/mca-controller:src-2b755b686f265d90` (sans elle, le test `test_gitops_yaml` s'arrête : deux images du contrôleur sont présentes, `src-…` et `v1`) : `bin/check_all.sh` → `EXIT=0`, 1 445 tests Python puis 311 tests d'écran, « TOUS LES CONTRÔLES SONT VERTS ». Historique du jour : un premier passage a échoué seulement sur cette ambiguïté d'image ; un deuxième a échoué sur `test_la_question_bloque_le_deroule_jusqu_a_la_reponse` (`NoMatches('#activite')`, la machine étant chargée) puis a été interrompu à sa limite de durée ; ce test passe seul 3 fois sur 3 en 1,2 s (instabilité déjà notée, MCA-208) ; le troisième passage est entièrement vert. Aucun fichier de `bin/`, `code/` ni `config/` n'a changé depuis le matin (`git diff --stat 8f90363 main -- bin code config` vide). Documentation seule pour cette entrée : contrôle des règles, aucun test de code.

## 2026-11-25 22:56 — utilisateur et Claude (Sonnet 5.5), clôture sans l’essai

Ordre de l'utilisateur, mot pour mot : « MCA-318 -> clos ».

La skill `orchestration-ok` et la règle n° 2 d'`AGENTS.md` restent en service (entrée du 2026-11-07 18:59). L'essai par l'utilisateur, seule case restante, **n'a pas eu lieu** : la case est réécrite pour le dire, puis cochée, sur cet ordre. Étiquettes inchangées, déplacement dans `past/` dans un commit à part. Tests non lancés (suivi seul).
