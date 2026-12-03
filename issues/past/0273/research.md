# MCA-273 — État du parcours de réparation

Lecture du 03/11/2026 sur la révision `71d955e`. Références distantes actualisées par
`git fetch --all` ; aucune branche MCA-273 préexistante. Branche de conception créée :
`mca-273-reference-correctif`. Aucun code ni cluster modifié, aucun test de code exécuté.

## 1. Deux dépôts, deux responsabilités

Dans `code/mca_controller.py`, `start_repair` (ligne 1307) fige le commit de la PR à réparer.
Le contrôleur crée une archive du code à ce commit, sans les métadonnées `.git`, et transmet
séparément son identifiant dans `spec["sha"]`.

Dans `code/mca/workers/run_repair.py`, `main` crée un nouveau dépôt Git dans la copie
temporaire, sans serveur distant. Son premier commit est donc un commit local de référence,
distinct du commit de la PR dans Forgejo. Le worker installe ensuite les dépendances,
lance OpenHands, rejoue les tests et transmet un rapport au contrôleur.

Le worker ne pousse pas les commits locaux de l'IA vers Forgejo. Le contrôleur reçoit un
patch, vérifie les règles, l'applique à une copie de la branche distante puis crée son propre
commit. Cette séparation est visible dans `validate_and_publish` (ligne 1501).

## 2. Cause du défaut

À la fin du worker (lignes 242–251), les fichiers sont ajoutés à l'index, puis le patch est
calculé par `git diff --cached --binary HEAD`. `HEAD` désigne alors le dernier commit local,
pas nécessairement le premier commit créé par le worker.

Conséquences déduites du code et de la sémantique Git :

- correction entièrement commitée par l'IA : patch vide ;
- correction partiellement commitée : seules les différences restantes avec le dernier
  commit sont transmises ; le patch peut être incomplet, même s'il n'est pas vide ;
- plusieurs commits ou modification du premier commit par amendement : la référence bouge
  également ; utiliser seulement le commit précédent ne suffit pas.

`decide_repair_report`, dans `code/mca/workers/mca_worker_common.py` (ligne 264),
transforme des tests réussis et un patch vide en `no_patch`, avec le motif « Aucune
modification de fichier produite par l'agent ».

Ces scénarios n'ont pas été rejoués pendant cette conception. Il s'agit d'un diagnostic
statique, pas d'une preuve d'exécution ou d'une mesure de fréquence du défaut avec le modèle.

## 3. Erreurs actuellement non distinguées

Les codes de sortie des commandes de préparation Git (lignes 136–145), de l'ajout final
à l'index et du calcul du patch ne sont pas contrôlés. Un échec peut être confondu avec
l'absence de modification, ou laisser traiter une sortie incomplète.

Le helper `execute_shell` rassemble stdout et stderr et ne conserve que les 4 000 derniers
caractères. Il ne convient pas pour récupérer le contenu complet d'un patch. Le calcul actuel
du patch utilise heureusement un appel distinct à `subprocess.run` ; cette propriété doit
être conservée.

Le contrôleur sait déjà distinguer `infra`, `no_patch` et `patch` (`worker_patch_report`,
ligne 1573). `infra` restitue la tentative de réparation et utilise un compteur de relances
techniques borné ; `no_patch` suit les règles existantes de nouvelle tentative ou d'escalade.

## 4. Garde-fous et limites à préserver

Le contrôleur vérifie la taille du patch, les chemins autorisés, les neutralisations de
tests détectées, les secrets, l'applicabilité, les scripts de package et les dépendances.
Il refuse également une PR fermée ou une branche dont le commit a changé. Une correction
publiée repart en CI. Aucun de ces contrôles ne dépend de l'historique Git local de l'IA.

L'ajout initial des fichiers suit aujourd'hui les règles d'exclusion Git ; le worker ajoute
notamment `node_modules/` et `.mca/` à ses exclusions locales. Il ne reçoit pas l'inventaire
des fichiers suivis du dépôt d'origine. La fidélité de cet inventaire pour des projets qui
versionneraient des fichiers également ignorés n'est pas prouvée par cette lecture.
MCA-273 ne doit pas promettre de résoudre tous les problèmes d'extraction ou de fichiers ignorés.

La référence mémorisée ne constituera pas une isolation de sécurité vis-à-vis d'un processus
qui pourrait modifier ou supprimer la base d'objets Git. Le contrôleur reste la frontière de
confiance ; une référence devenue illisible doit provoquer un refus explicite du worker.

## 5. Compatibilité avec MCA-354

Comparaison avec `origin/mca-354-recette-et-doc-gitops` à `593082c` : aucun changement par
rapport à `main` dans les workers, `code/tests/test_repair_prompt.py` ou le manuel
`docs/manuals/developer/ai-repair.md`. Le plan MCA-354 prévoit toutefois des changements de
vocabulaire transversaux et modifie `bin/check_all.sh` et la documentation du contrôleur.
L'absence de conflit futur ne peut donc pas être garantie.

Les tests Python sont inscrits explicitement dans `MODULES_PYTHON` de `bin/check_all.sh`.
Un nouveau module de tests de réparation nécessitera cette petite modification partagée.
Le worker est copié dans l'image par `code/images/Dockerfile.repair-node` : sa correction
future ne sera effective sur un cluster qu'après reconstruction et chargement de l'image.

## 6. Sources consultées

- [Git : diff](https://git-scm.com/docs/git-diff), formes `--cached <commit>` et `--binary` :
  comparaison de l'index à un commit explicite ; `HEAD` est la référence usuelle, pas une
  obligation. Sans `--exit-code`, un patch non vide n'est pas en soi une erreur.
- [Git : add](https://git-scm.com/docs/git-add), option `-A` : prise en compte des ajouts,
  modifications et suppressions ; les nouveaux fichiers ignorés ne sont pas ajoutés normalement.
- [Git : rev-parse](https://git-scm.com/docs/git-rev-parse), `--verify` et `^{commit}` :
  résolution d'un identifiant et vérification du type d'objet.
- Références internes relues : `docs/manuals/administrator/business-rules.md`,
  `docs/manuals/developer/ai-repair.md`, `docs/architecture/controller.md`,
  `docs/architecture/inventory.md`, `docs/manuals/commands/all-commands.md`,
  `.claude/rules/checks-and-tests.md`, MCA-241 (`report.md`), MCA-273 (`comments.md`).

La conception ne change pas le comportement livré ; ces documents de référence ne sont
donc pas réécrits pour annoncer une correction qui n'existe pas encore.
