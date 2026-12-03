# Limite de taille d'`AGENTS.md`

Ce document prépare la question 11 : quelle limite de taille garder pour `AGENTS.md`, et comment faire de la place aux règles à venir. Réécrit le 01/11/2026 à la demande de l'utilisateur (*« Je veux ré arbitrer sur ces problématiques de taille et ses règles concernant les tailles »*) ; la version précédente se lit dans git (commit `1284289`).

## 1. Situation actuelle

### La règle et son origine
- **La règle** (`PROJECT_RULES.md` §8) : *« `AGENTS.md` : moins de 200 lignes **et** moins de 15 Ko. C'est une carte (règles absolues, commandes de vérification, pièges, liens), sans historique … Une règle qui ne concerne que certains fichiers va dans `.claude/rules/` avec un filtre de chemins (`paths:`), chargé seulement quand l'agent touche ces fichiers. »* Le contrôle des règles refuse dès 15 000 octets (`code/mca/tools/check_project_rules.py:59`, `LIMITE_AGENTS_OCTETS = 15000`, comparaison stricte).
- **D'où vient le chiffre** : écrit le 30/10/2026 avec la réécriture des règles (MCA-308), sur la recommandation des deux relectures d'alors (MCA-308, `review-argon.md` l. 77 et `review-fable.md` §5.3). `AGENTS.md` faisait 241 lignes et 37 187 octets ; compter seulement les lignes poussait à écrire des paragraphes d'une seule ligne. Les deux relectures ont proposé d'ajouter une limite en octets, « par exemple 15 Ko » : c'est une estimation, pas une mesure.
- **Ce que dit la documentation de Claude Code** (https://code.claude.com/docs/en/memory, relue le 01/11/2026) : *« Size: target under 200 lines per CLAUDE.md file. Longer files consume more context and reduce adherence. Move instructions that matter for only part of the codebase into path-scoped rules, which load only when Claude works with matching files. »* ; *« If one of your instruction files is over the recommended length, you see a warning at startup and when you run `/status`. »* La longueur recommandée n'y est pas chiffrée en octets ; Claude Code ignore un fichier de plus de 4 Mio. Les règles sans `paths:` sont lues au démarrage comme `AGENTS.md` ; celles avec `paths:` seulement quand l'agent touche un fichier concerné ; un fichier importé (`@chemin`) ne réduit rien.

### Ce que chaque agent lit au début de chaque session
- `AGENTS.md` en entier : 14 980 octets, 98 lignes, 2 080 mots (`main` à `c778b8a`), soit environ 4 000 tokens (estimation : 3,5 à 4 caractères par token pour du français ; à mesurer avec le compteur de tokens de l'API pour un chiffre exact).
- Par partie : §1 Périmètre 5 517 octets (dont les règles n° 1 à 3, avec les mots de l'utilisateur), §2 Cluster 1 528, §3 Contrôle 1 145, §4 Où sont les choses 1 900, §5 Pièges connus 2 239, §6 Discipline 1 526, §7 Questions 408.
- Les deux règles de `.claude/rules/` ont un filtre `paths:` (lues seulement quand un agent touche `bin/`, `code/`, `config/` ou les documents lus par le code) ; des skills, seule la description est lue, le reste à l'appel.

### La pression constatée
- Taille d'`AGENTS.md` après chaque commit sur `main` : 14 793 octets le 30/10 à 20:49, 14 866 le 31/10 à 21:36, puis **neuf commits de règles en neuf heures** (31/10 23:06 → 01/11 08:02 : MCA-317, MCA-321, MCA-322, MCA-323, MCA-324, MCA-239, MCA-326, MCA-329, MCA-330), chacun entre 14 934 et 14 997 octets : chaque nouvelle règle a dû raccourcir d'autres phrases.
- Ce qui a déjà quitté `AGENTS.md` pour cette raison, sans être perdu (vérifié le 01/11/2026, MCA-313) : les chemins des skills (la règle générale reste : « procédures dans `.claude/skills/` ») ; « sujet de commit trop long et poussé : noté, jamais réécrit » (reste dans `PROJECT_RULES.md` §4.9 et la skill `commit-and-push`).
- **Fusion de `main` dans la branche d'MCA-313** (simulée par `git merge-tree`, `main` à `c778b8a`) : partie `main` des deux blocs en conflit, puis `.local/backups/forgejo-{dump.zip,db.sql}` → 14 996 octets ; en gardant `bin/reset_mca.sh platform|all` parmi les interdits (remarque de l'utilisateur, 01/11/2026 : *« C'est pourtant le cas pour l'instant. Elle sera traitée grâce au ticket que tu as fait »*) → **15 000 octets, refusé** ; avec en plus la ligne « Installation en une commande : `bin/setup_mca.sh` » → 15 083 octets. Cette ligne reste citée dans `README.md` et les manuels.

### Les autres limites de taille du projet (aucune n'est sous tension)

| Limite | Origine | Plus grand aujourd'hui |
|---|---|---|
| Skill : moins de 500 lignes, nom de 64 caractères, description de 1 024 caractères | spécification Agent Skills et Claude Code | 59 lignes, description de 225 caractères |
| Issue : titre de 255 caractères, corps de 65 536 ; entrée de fil de 65 536 | limites de GitHub (les forges : `PROJECT_RULES.md` §1, règle 1) | fiche de 8 898 caractères (MCA-313), entrée de 11 528 (MCA-218) |
| Étiquette : nom de 50 caractères, description de 100 | usages des forges | — |
| Sujet de commit : 72 caractères | usage de git | contrôlé avant chaque commit |

Les changer romprait la compatibilité avec les forges ou les outils : ils ne sont pas proposés ici.

## 2. Question, et pourquoi c'est à l'utilisateur
Quelle limite garder pour `AGENTS.md`, et comment faire de la place aux règles à venir ? C'est la règle qui décide de ce que chaque agent lit à chaque session, donc de la façon dont il suit les consignes ; elle touche aussi les mots de l'utilisateur inscrits dans `AGENTS.md` (règles n° 1 à 3).

## 3. Options

### 11.1 — Garder 15 Ko, et sortir les « pièges connus » là où ils servent (recommandée)
- *Ce qui se passe* : le §5 (2 239 octets) quitte `AGENTS.md`. Les pièges du cluster (noms `*.local` lents, `kiac`, filtrage réseau des nouveaux pods, StatefulSet et Argo CD, Arrêter et Démarrer, disques des machines virtuelles) vont dans la skill `cluster-health`, qu'`AGENTS.md` §2 impose déjà avant toute action sur le cluster ; les pièges d'écriture de scripts et de tests (un appel Bash = un nouveau shell, `sed -i ''`, assistant `fail`, preuve sur l'ancien script, chemin absolu de Sonar, `--add-project`) vont dans `.claude/rules/checks-and-tests.md`, lu dès qu'un agent touche `bin/`, `code/` ou `config/`. Le §5 garde une ligne de renvoi. `AGENTS.md` descend vers 13 000 octets, ligne d'installation et `|all` compris ; il reste environ 2 000 octets, de l'ordre d'une dizaine de règles comme celles du 31/10.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : les agents lisent moins à chaque session ; un agent qui ne touche ni au cluster ni aux scripts ne lit plus des pièges qui ne le concernent pas. Risque : un agent qui agirait sur le cluster sans lancer `cluster-health` les manquerait (c'est déjà une faute, `AGENTS.md` §2).
- *Pour les applications qui passent dans la chaîne* : aucun effet.
- *Coût et réversibilité* : un commit de règles sur `main`, documentation seule, moins d'une heure ; réversible.

### 11.2 — Relever la limite, par exemple à 20 Ko (toujours moins de 200 lignes)
- *Ce qui se passe* : rien n'est déplacé ; la ligne d'installation et `|all` entrent ; il reste environ 5 000 octets.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : chaque agent lit jusqu'à un tiers de plus à chaque session (environ 5 300 tokens au lieu de 4 000) ; la documentation de Claude Code dit que l'adhésion baisse quand le fichier s'allonge, sans donner de seuil ; au rythme du 31/10, la nouvelle limite serait atteinte en quelques jours de travail.
- *Pour les applications qui passent dans la chaîne* : aucun effet.
- *Coût et réversibilité* : `PROJECT_RULES.md` §8 et §9, le contrôle des règles et son test (c'est du code : contrôle complet) ; réversible.

### 11.3 — Garder 15 Ko et raccourcir au cas par cas (ce qui se fait aujourd'hui)
- *Ce qui se passe* : à la fusion d'MCA-313, garder `|all` oblige à raccourcir une autre phrase d'au moins un octet ; la ligne d'installation reste dehors ; chaque nouvelle règle en raccourcit une autre.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : `AGENTS.md` ne cite plus la commande d'installation (le README et les manuels la citent) ; des phrases de plus en plus serrées, et à chaque raccourci le risque de perdre une nuance (jusqu'ici, rien n'a été perdu : ce qui est sorti existe ailleurs).
- *Pour les applications qui passent dans la chaîne* : aucun effet.
- *Coût et réversibilité* : aucun travail aujourd'hui, un peu à chaque règle ; réversible.

### 11.4 — Faire des interdits des blocages automatiques, et raccourcir leur texte (combinable avec 11.1)
- *Ce qui se passe* : les gestes interdits deviennent des règles de permission de Claude Code (`.claude/settings.json`), comme le sont déjà la lecture des secrets, `git push --force` et `git reset --hard`. Ceux qui ne souffrent aucune exception sont refusés ; ceux qui sont permis « sur demande explicite de l'utilisateur » (`RECREATE_CLUSTER=1`, `bin/teardown_mca.sh`, `bin/reset_mca.sh platform|all`, `kiac delete cluster`, `git merge`, `sudo`, `brew install`…) font demander l'accord de l'utilisateur à l'écran avant de s'exécuter. `AGENTS.md` garde une phrase courte par famille et un renvoi. C'est ce que dit déjà `PROJECT_RULES.md` §8 (*« Une règle qui ne souffre aucune exception devient un contrôle automatique »*) et la documentation de Claude Code (*« To block an action regardless of what Claude decides, use a PreToolUse hook »*).
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : un geste interdit est arrêté même si l'agent oublie la règle ; dans une session où personne n'est devant l'écran, il est refusé. Le blocage se fait sur le début de la commande : une commande écrite autrement (par exemple lancée par un script) lui échappe, donc le texte reste en filet de sécurité. Le gain de place n'est pas chiffré (à mesurer en écrivant la liste ; probablement quelques centaines d'octets).
- *Pour les applications qui passent dans la chaîne* : aucun effet.
- *Coût et réversibilité* : un changement de configuration et un commit de règles (contrôle complet : c'est de la configuration), une à deux heures ; réversible.

## 4. Si l'utilisateur ne décide pas
11.3 de fait : le plan de la fusion d'MCA-313 (`plan.md` d'MCA-313, §9 ter.4 point 1) doit prescrire un raccourci de plus pour garder `|all` sous la limite ; la ligne d'installation reste dehors ; chaque nouvelle règle continue de raccourcir les autres.

## 5. Recommandation
11.1 maintenant : c'est ce que conseille la documentation de Claude Code (sortir ce qui ne concerne qu'une partie du travail), et la règle du projet le prévoit déjà ; puis 11.4 dans une issue à part si le rythme des règles continue. Une recommandation n'est pas une décision.

## 6. Tâches bloquées et tâches qui avancent
- Bloquée : la résolution d'`AGENTS.md` dans la fusion de `main` dans la branche d'MCA-313 (15 000 octets avec `|all`, refusée par le contrôle des règles), donc la fusion et la reprise de la preuve, jusqu'à la réponse (ou jusqu'au raccourci de 11.3).
- Peuvent avancer : les sous-lots 9 ter.1 à 9 ter.3 d'MCA-313 (Rosetta 2 commité, une seule définition de `kiac_connait_le_cluster`), et MCA-337 (dans `future/`).

*Détails techniques pour l'agent* : 11.1 = commit sur `main` (règle) : §5 d'`AGENTS.md` réduit à une ligne de renvoi ; pièges du cluster ajoutés à `.claude/skills/cluster-health/SKILL.md` ; pièges de scripts ajoutés à `.claude/rules/checks-and-tests.md` ; contrôle des règles ; puis le §9 ter.4 d'MCA-313 garde la ligne d'installation et `|all`. 11.2 = `LIMITE_AGENTS_OCTETS`, `PROJECT_RULES.md` §8 et §9, test du contrôle des règles (contrôle complet). 11.3 = le §9 ter.4 point 1 d'MCA-313 prescrit un raccourci précis d'au moins un octet. 11.4 = `permissions.deny` et `permissions.ask` de `.claude/settings.json` (préfixes `Bash(…)`), `PROJECT_RULES.md` §8, `AGENTS.md` §1 et §2 raccourcis ; contrôle complet (configuration).
