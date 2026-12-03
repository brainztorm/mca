# Supervision — MCA-373

Ce document fournit les prérequis, les prompts d'exécution et les contrôles de supervision du plan révisé ; le détail des opérations et des matrices est uniquement dans `plan.md` et les contrats dans `design.md`.

**Phase courante : validation d’atelier indépendante d’MCA-325.** Le code est livré à `84292e13fae5b90887f909a89ceacce428774c92` ; le complet du clone est acquis avec les limites consignées au fil. Le prochain lancement est le lot 4 du plan et le prompt §8 de supervision. Les anciens prompts de code sont conservés comme références, sans être à réexécuter. La combinaison avec MCA-325 sera validée lors de l’intégration du second ticket, pas comme préalable à la fin du premier.


## 1. Autorisation et rôles

Ces prompts sont préparatoires. Leur présence dans le dépôt n'est pas un accord. 1A, le groupe **1B → 3A → 3B** et ses compléments sont acquis ; 3C et 2 sont livrés ; la session courante est la preuve d’atelier du §8. Les prompts §4/§5 gardent les contrats des étapes antérieures ; §8 régit le prochain lancement. Les étapes du groupe sont enchaînées sans remise intermédiaire à l’utilisateur. Chaque lot doit être couvert par un accord utilisateur explicite sur cette version du plan ; un accord portant sur tout le plan couvre ses lots, sans nouvelle demande d'autorisation entre eux. Le lancement reste séquentiel. Dans le groupe, l’exécuteur vérifie, commite et pousse chaque étape puis poursuit ; le superviseur relit toutes les étapes à la remise finale. Aucune branche d'implémentation, étiquette `in progress`, action de plateforme ou fusion n'est déclenchée par la revue.

Mode par défaut : le superviseur travaille seul et donne le prompt d'une session d'exécution ouverte par l'utilisateur. Aucun sous-agent ni workflow. Une orchestration nécessiterait une demande distincte pour la tâche en cours ; aucun des prompts ci-dessous ne la donne à la place de l'utilisateur.

Message de lancement du superviseur, à utiliser seulement lorsque l'utilisateur décide de lancer cette phase :

```text
Tu es le superviseur d'MCA-373. Lis AGENTS.md, PROJECT_RULES.md §3/4/7/8/9, les règles checks-and-tests et docs-read-by-code, les skills supervision-plan, issue-workflow, doc-check et commit-and-push, puis les six documents d'MCA-373 sur main et les documents actuels d'MCA-325.
Travaille seul au premier plan, dans ton propre clone neuf /tmp/mca-373-sup ; aucun sous-agent, workflow ou worktree. Tu signes de ton vrai nom et modèle.
Je te demande de préparer le lancement selon la version révisée du dossier. Fixe le SHA du cadrage et vérifie les prérequis ; ceux que seul l'utilisateur peut fournir (plan.md §0 : machine d'exécution, chemin autorisé de l'environnement de la console pour les lots 2 et 4, preuve de l'atelier FastBookPro) lui sont demandés avant le lot concerné, en une question numérotée. Chaque lot de code attend un accord explicite qui le couvre, propre au lot ou commun au plan ; le présent message n'autorise ni code ni fusion. Ne pose in progress et ne crée la branche qu'après le premier accord d'exécution. Donne le prompt correspondant à coller dans la session de l'exécuteur ; ne visite pas son clone.
Vérifie les diffs et les preuves publiés, consigne le suivi sur main et rends compte. Aucune lecture de /Users/fire/code/projects/arm/mca, d'un autre clone ou de banc-local ; aucune installation. Les validations sur un atelier sont remises par son propriétaire ou un agent explicitement autorisé. Ne promets pas une absence de conflit avec une branche MCA-325 qui n'existe pas encore.
```

Le superviseur ne code pas les lots. Il ne rejoue pas les tests déjà prouvés sur le même arbre sans cause nouvelle ; il vérifie leur couverture, leurs codes et leur SHA. Les preuves manquantes ou contradictoires restent explicites.

## 2. Préparation des clones et branches

Chaque rôle crée **son propre** dossier si le chemin n'existe pas ; un chemin déjà occupé n'est ni lu ni réutilisé sans en avoir établi la propriété. L'exemple de chemin est remplacé dans le prompt si un autre nom a été attribué.

```bash
# Superviseur uniquement, depuis /tmp :
git clone ssh://fire@macstudio1:2222/fire/mca.git /tmp/mca-373-sup
cd /tmp/mca-373-sup
git fetch origin
git branch -r --list '*mca-373*' '*mca-325*'
git status --short
git rev-parse origin/main
```

Ne pas employer `fetch --all` ni ajouter `banc-local`. Si le remote est inaccessible, ne pas cloner automatiquement depuis l'atelier interdit. La portabilité du produit sur un Mac isolé ne remplace pas le prérequis de publication Git de cette session ; signaler l'impossibilité de pousser sans inventer une autorisation d'accès.

Après accord du premier lot : publier sur `main` l'accord cité mot pour mot, `in progress`, le SHA de cadrage et la règle `PROJECT_RULES.md` prévue au lot 1A. Contrôle des règles, commit et push. Reprendre une branche MCA-373 existante après lecture de ses commits ; si aucune n'existe, créer `mca-373-portabilite-controles` depuis ce `origin/main` publié puis `git push -u origin mca-373-portabilite-controles`. Ne pas supprimer ou réécrire une branche existante.

L'exécuteur crée ensuite lui-même son clone :

```bash
git clone -b mca-373-portabilite-controles ssh://fire@macstudio1:2222/fire/mca.git /tmp/mca-373-exec
```

Le suivi ne se copie jamais sur la branche de code pour « la mettre à jour ». Le superviseur transmet deux SHA complets dans chaque message : `MCA373_CADRAGE` (révision du dossier approuvée) et `MCA373_BASE` (base de code avant 1A). L’exécuteur les exporte dans son shell. Les prompts lisent le cadrage figé ; ils refusent une évolution technique du dossier sur `origin/main`. Une simple nouvelle entrée de suivi ou l’étiquette `in progress` ne change pas le cadrage. Comparer aussi les critères de la fiche courante à ceux du cadrage : seul le suivi (étiquette, cases déjà prouvées) peut différer sans nouvelle décision technique. Toute révision technique ultérieure se présente d'abord au superviseur.

Prérequis commun à **chaque shell**, superviseur compris : `export PATH=/opt/homebrew/bin:$PATH`, `command -v python3`, puis `python3 -c 'import sys, tomllib; assert sys.version_info >= (3, 11)'`. Le Python 3.9 de `/usr/bin` ne suffit pas ; utiliser le Python compatible déjà installé, sans installation automatique. Ce PATH doit aussi être transmis aux tests shell et au contrôle complet.

### Environnement Textual, avant les lots 2 et 4

**Accord 1.1 acquis pour le lot 2** : sur Mac-001.lan, l’exécuteur prépare son propre clone `/private/tmp/mca-373-exec-codex` avec `/bin/bash bin/console_mca.sh --installer`, puis `--verifier` et le contrôle de tous les pins ci-dessous. Il enchaîne directement le lot console si conforme, sans nouvel accord ni remise pour la seule installation. Aucun `--forcer`, autre Python à installer, substitution de version ou environnement extérieur. Pour un autre banc de validation, vérifier l’environnement et les autorisations qui le couvrent avant de lancer ; aucun test sauté déclaré vert.

Dans le même `/bin/bash` que les tests, à la racine du clone :

```bash
export PYTHONDONTWRITEBYTECODE=1
export PATH=/opt/homebrew/bin:$PATH
# MCA_VENV_CONSOLE : uniquement si un chemin existant a été autorisé.
source code/mca/tools/console_venv.sh
MCA373_VENV=$(console_venv_trouver "$PWD") || exit 1
MCA373_PY=${MCA373_VENV%%$'\t'*}
[ -x "$MCA373_PY" ] || exit 1
printf '%s\n' "$MCA373_VENV"
"$MCA373_PY" - <<'PY'
import importlib.metadata
import pathlib
import re
pins = re.findall(r'^([A-Za-z0-9_.-]+)==([^\s]+)', pathlib.Path('config/requirements-console.txt').read_text(), re.M)
assert pins
for package, expected in pins:
    actual = importlib.metadata.version(package)
    assert actual == expected, (package, actual, expected)
print('CONSOLE_ENV_OK')
PY
```

Cette vérification n'installe rien. Le résolveur seul ne valide pas les versions d'un chemin explicite ; ne pas le remplacer par un pipeline avec `cut` qui cacherait son échec. Les variables du shell doivent être résolues à nouveau si le shell change.

## 3. Lots et transmission des preuves

| Session | Contenu | Prérequis | Remise |
|---|---|---|---|
| Groupée | 1B puis 3A puis 3B, plan §1.2/3.1/3.2 | 1A validé, accord sur le groupe, moteur et image disponibles | Un compte rendu couvrant les trois étapes, chacune testée et poussée |
| Suite groupée courante | 3C puis 2 si encore nécessaire, plan §3.3/§2 | Groupe acquis, prompt §7 transmis par utilisateur, Python/shellcheck présents, MCA-325 relu | Un compte rendu, chaque étape testée et poussée |
| Validation | 4, plan §4 | Étapes acquises, preuves d'atelier et refs finales | Bilan avant fusion, accord de fusion distinct |

Les étapes internes restent petites pour limiter les erreurs ; elles ne sont plus des interruptions de session. L'exécuteur corrige les erreurs ordinaires dans le périmètre autorisé et continue après les contrôles verts. Un écart invalidant le contrat ou nécessitant un autre fichier arrête la session ; aucun élargissement improvisé.

Si 1B a déjà démarré avec le prompt précédent, le nouveau prompt s'applique au prochain point propre après ses tests et son push. Aucun changement silencieux de cadrage pendant l'étape. Une preuve déjà acquise est conservée, pas rejouée.

Après la session ou un arrêt réel, publier sur main une entrée datée avec auteur/modèle réels, un paragraphe par ligne : pour chaque étape, SHA, machine, nature du banc, commandes/codes, rouge fonctionnel, résultat et limites. Le superviseur ne lit pas les notes dans le clone de l'exécuteur ; elles lui sont remises. Contrôle documentaire et git diff --check avant publication ; aucun rejeu de test acquis non touché.

## 4. Prompt autonome — session groupée 1B, 3A et 3B

Avant remise : transmettre le SHA complet de ce cadrage révisé et vérifier l'accord sur le groupe. MCA373_BASE reste f6609788e34b9a72997abf80de4dc31fec8313e1. 1A est validé à 1ec511da5562bf88d252b0ab8f05aa1b5337f902. Le moteur et les images ont été vérifiés sur FastBookPro dans le fil. La présente préparation n'exécute aucun lot.

```text
Tu exécutes la session groupée d'MCA-373 : 1B → 3A → 3B, dans cet ordre. Travaille seul, au premier plan, sans sous-agent ni workflow ; signe de ton vrai nom et modèle.
Utilise ton propre clone /tmp/mca-373-exec sur mca-373-portabilite-controles, forge ssh://fire@macstudio1:2222/fire/mca.git. Aucun autre clone, atelier, secret, cluster, navigateur, SSH de plateforme ou installation. Les tests LAN utilisent leur faux SSH ; les accès Git à la forge sont permis.
Vérifie l'accord utilisateur couvrant cette session groupée et le SHA MCA373_CADRAGE transmis. MCA373_BASE reste f6609788e34b9a72997abf80de4dc31fec8313e1 ; 1A est acquis à 1ec511da5562bf88d252b0ab8f05aa1b5337f902. Ne refais pas 1A.
Si tu as déjà commencé 1B, termine d'abord cette étape avec son cadrage précédent : tests, commit, push. Lis le nouveau cadrage au point propre avant 3A. Si 1B est déjà validé et poussé, conserve ses preuves et commence directement 3A ; ne rejoue pas ses tests.
Dans /bin/bash depuis ton clone :
  export PATH=/opt/homebrew/bin:$PATH
  export PYTHONDONTWRITEBYTECODE=1
  unset MCA_TEST_CONTROLLER_IMAGE
  export MCA373_BASE=f6609788e34b9a72997abf80de4dc31fec8313e1
  python3 -c 'import sys, tomllib; assert sys.version_info >= (3, 11)' || exit 1
  test -z "$(git status --porcelain)" || exit 1
  test "$(git branch --show-current)" = mca-373-portabilite-controles || exit 1
  git fetch origin || exit 1
  : "${MCA373_CADRAGE:?SHA du cadrage groupé requis}"
  git cat-file -e "$MCA373_CADRAGE^{commit}" || exit 1
  git diff --exit-code "$MCA373_CADRAGE" origin/main -- issues/present/0373/research.md issues/present/0373/design.md issues/present/0373/plan.md issues/present/0373/supervision.md || exit 1
  git merge-base --is-ancestor 1ec511da5562bf88d252b0ab8f05aa1b5337f902 HEAD || exit 1
  git show origin/main:issues/present/0373/comments.md || exit 1
  for MCA373_DOC in issue research design plan supervision; do git show "$MCA373_CADRAGE:issues/present/0373/$MCA373_DOC.md" || exit 1; done
Lis AGENTS.md, PROJECT_RULES.md, checks-and-tests, docs-read-by-code et les skills commit-and-push/doc-check. Aucun merge ou rebase pour récupérer le suivi. Aucun changement technique ultérieur consommé silencieusement.

1B : applique plan §1.2 et design §2. Trois fichiers : code/tests/test_gitops_yaml.py, docs/testing/strategy.md et seulement le paragraphe YAML du §7 de docs/manuals/commands/all-commands.md. Garde les messages/mocks, le hash indépendant, les replis HEAD puis origin/main à runtime identique, les processus Git récoltés et les sources courantes montées. Aucun versions.lock ni téléchargement. Matrice complète puis tests ciblés du plan, dont les neuf cas YAML réels sans sélection manuelle ni saut. Commit et push, puis continue directement 3A.

3A : applique plan §3.1 et design §4. Deux fichiers : code/mca/acceptance/gitops_lan.py (run_action et helpers internes) et code/tests/test_gitops_lan.py. Pas de changement du worker/control de production. Reproduis les défauts avant correction, notamment le délai de 1,5 s avec ancien faux bail avant de corriger run_action. La preuve terminale de nettoyage est distincte du cancel reçu ; conserve l'erreur initiale, codes, session, contexte et signaux. Horloge locale injectable, jamais time.monotonic global patché. Bail factice armé après demande d'évènement et copie restaurée avant reconnexion. Couvre la matrice entière et exécute les contrôles de §3.1. Commit et push, puis continue directement 3B. Le lot console 2 n'est pas requis.

3B : applique plan §3.2 et design §5. Trois fichiers : code/mca/tools/diagnostic_helper.py, code/tests/test_diagnostic_helper.py, docs/manuals/administrator/diagnostics.md. Fixtures isolées sans chemins/secrets hérités, vrais contrats de gouvernance et de collecte LAN ; absence normale des pairs en info pour le master autonome, panne du master distant conservée pour un slave, données inconnues non maquillées. Matrice complète et contrôles de §3.2 ; test_plateforme.sh est exécuté mais reste inchangé. Commit et push.

Chaque étape garde son rouge pertinent, ses tests ciblés et sa documentation au même commit. Vérifie le diff de l'étape et les codes retour. Un échec ordinaire se corrige dans les fichiers autorisés ; ne demande pas une décision pour chaque correction mécanique. Arrête-toi si un prérequis manque, si une décision de périmètre manque ou si le contrat est contredit. Ne poursuis pas avec une étape non validée.
Aucun check_all.sh, aucun rejeu de test acquis non touché, aucune modification de console, de script bin/, du contrôleur des règles ou d'MCA-325. Aucun fichier issues/ sur la branche de code. Un sujet vérifié = commit MCA-373 : … de 72 caractères maximum et push immédiat ; travail non validé en WIP à tout arrêt.
Conserve tes preuves par étape dans ton .local/state/mca373-notes.txt. Aucun retour utilisateur obligatoire entre les étapes vertes, aucune attente d'une entrée intermédiaire sur main. Remets à la fin les preuves complètes au superviseur pour publication du fil.
Rends un seul compte rendu en français : pour chaque étape, SHA, fichiers/raisons, commandes/codes, rouges et verts, limites ; git status --short et git log @{u}.. vides. Arrête-toi après 3B, sans commencer 2 ni 4 et sans fusion.
```

Vérification du superviseur à la remise : comparer les fichiers par commit aux trois périmètres et examiner chaque ligne des matrices de plan §1.2/3.1/3.2. Contrôler les preuves et SHA de chaque étape sans rejouer les tests acquis. Publier ensuite le bilan groupé sur main, avec cases seulement prouvées.

## 5. Prompt autonome — lot 2

Prérequis : session groupée publiée et vérifiée, accord du lot 2, installation du venv autorisée par 1.1, frontières et état MCA-325 relus.

```text
Tu es l'exécuteur du lot 2 d'MCA-373 : fermeture de TestScreen sans callback sur écran démonté. Travaille seul, sans sous-agent ni workflow, signe de ton vrai nom et modèle.
Dossier exclusif /private/tmp/mca-373-exec-codex sur Mac-001.lan, branche mca-373-portabilite-controles, temporaires uniques sous /tmp. Aucun autre clone ni lecture de /Users/fire/code/projects/arm/mca ; venv existant seulement dans ton clone ou au chemin explicitement autorisé pour cette session. Aucun cluster, navigateur, SSH de plateforme ou secret. Seule installation autorisée : le venv console de ton clone par la commande existante du projet, sans --forcer.
Vérifie l'accord utilisateur explicite couvrant le lot 2, le SHA de cadrage approuvé et la preuve de la session groupée sur main. Ce prompt préparatoire ne vaut pas accord.
Dans /bin/bash depuis ce clone :
  export PATH=/opt/homebrew/bin:$PATH
  python3 -c 'import sys, tomllib; assert sys.version_info >= (3, 11)' || exit 1
  test -z "$(git status --porcelain)" || exit 1
  test "$(git branch --show-current)" = mca-373-portabilite-controles || exit 1
  git fetch origin || exit 1
  git pull --ff-only || exit 1
  git rev-parse origin/main HEAD || exit 1
  : "${MCA373_CADRAGE:?SHA de cadrage requis}" "${MCA373_BASE:?SHA de base requis}"
  git cat-file -e "$MCA373_CADRAGE^{commit}" || exit 1
  git merge-base --is-ancestor "$MCA373_BASE" HEAD || exit 1
  git diff --exit-code "$MCA373_CADRAGE" origin/main -- issues/present/0373/research.md issues/present/0373/design.md issues/present/0373/plan.md issues/present/0373/supervision.md || exit 1
  MCA373_ISSUE=$(git ls-tree -r --name-only origin/main -- issues | grep -E '/0373/issue[.]md$' | sed 's,/issue[.]md$,,')
  test "$MCA373_ISSUE" = issues/present/0373 || exit 1
  git show "origin/main:$MCA373_ISSUE/comments.md" || exit 1
  for MCA373_DOC in issue research design plan supervision; do git show "$MCA373_CADRAGE:$MCA373_ISSUE/$MCA373_DOC.md" || exit 1; done
Lis AGENTS.md, PROJECT_RULES.md, les règles checks-and-tests/docs-read-by-code, les skills commit-and-push/doc-check. Si arbre sale, mauvaise branche, plan changé ou interaction MCA-325 non résolue : arrêt documenté, aucun écrasement.
Applique plan.md §2 et design.md §3/6. Fichiers autorisés : TestScreen._dom_intact, appeler, jouer, rafraichir_haut dans code/mca/console/ui/ecrans.py ; ajouts dans TestEcranTestQuestions de code/tests/test_console_ui.py après test_q_et_ctrl_q_quittent_au_clavier_seul. Ne modifie ni on_unmount, fin, liberer, compose, on_mount, __init__, autres écrans, api-textual.md, TestSources ou BaseEcran.
La garde repose sur le cycle de vie public de l'écran et s'évalue dans la boucle UI ; aucun comptage d'enfants ni accès au DOM dans le thread. appeler rend False si le callback n'a pas été exécuté ; les vrais NoMatches et les erreurs internes du callback restent visibles. La préparation de sortie MCA-325 doit encore laisser fin déclencher exit.
Construis le banc de démontage synchronisé et borné en suivant exactement la recette et les pièges de design.md §3.2 : app.pop_screen() gardé sans l'attendre, enfant-barrière, attente de la disparition de #haut, appels à appeler UNIQUEMENT par await asyncio.to_thread(ecran.appeler, …) (un appel direct depuis la coroutine rend False et donne un faux vert), aucune commande pilot pendant la barrière, barrières libérées en finally. Puis couvre toute la matrice : descendants imbriqués, minuteur, callback déjà posté, question jamais affichée, erreur saine, fin normale, Oui/Non, retour à l'accueil. Aucun clic dans un écran volontairement détruit ni rouge sur API inexistante.
L’option 1.1 est approuvée : depuis ton clone, exécute /bin/bash bin/console_mca.sh --installer puis /bin/bash bin/console_mca.sh --verifier, chaque code contrôlé. Sans --forcer, installation globale ni modification des pins. Résous ensuite MCA373_PY et vérifie tous les pins/CONSOLE_ENV_OK selon supervision.md §2, dans le même shell. Poursuis directement le lot console si conforme, sans retour utilisateur après le seul venv. Exécute les trois classes ciblées et les contrôles de plan.md §2.3, pas check_all.sh. Un échec d’installation réel se rapporte précisément, aucun contournement par un saut de tests.
Relis les diffs par méthode, sans te fier aux anciens numéros de lignes. Commit MCA-373 : … ≤72 caractères, attribution réelle, push immédiat. Aucun fichier issues/ sur la branche de code ; notes locales transmises au superviseur pour publication sur main. À tout arrêt, code non validé en WIP sur cette branche ; pas de merge, rebase, stash ou suppression.
Rends en français SHA, fichiers/raisons, commandes/codes, preuves et limites, et git status --short / git log @{u}.. vides. Arrête-toi après ce lot ; la validation 4 revient au superviseur.
```

Vérification du superviseur : diff limité aux méthodes prévues, retour booléen fidèle, aucune garde sur une simple intention de sortie, preuve du vrai démontage et des sélecteurs sains, `TestSources` non modifié. Vérifier les résultats réels des classes, pas seulement les noms des tests ajoutés. Publier le suivi sur `main`.

## 7. Lot 4 et remise

Le superviseur applique **`plan.md` §4**, sans recopier ni remplacer ses commandes de contrôle. Préparer avant fusion la preuve de l’atelier par la session explicitement autorisée et la compatibilité avec main. MCA-325 non intégré ne bloque pas MCA-373 ; la combinaison revient au second ticket intégré. `merge-tree --write-tree` vérifie une possibilité de fusion textuelle à des SHA précis ; ce n'est ni un merge autorisé ni une preuve fonctionnelle.

Le complet du clone à 84292e13 reste acquis : aucun nouveau lancement sur ce clone. La première preuve du vrai dossier d’atelier suit plan §4 et le prompt §8. Il revient sur `main` propre, publie les résultats et les cases seulement acquises. Le rapport liste chaque fichier modifié, raison, preuves et limites ; états Git vides. L'issue reste présente tant que la validation et la fusion autorisée ne sont pas accomplies.

Aucune invitation automatique à implémenter, aucune fusion, suppression de branche ou ouverture d'issue sans décision de l'utilisateur. L'accord de fusion, lorsqu'il sera donné, est distinct ; la clôture suit ensuite les commits de suivi puis de déplacement pur prévus au plan.


## 7. Prompt antérieur — session 3C puis 2 (code livré)

Ce prompt remplace les anciens lancements pour la suite. Dernière tête d'exécution vérifiée : d281ba60b80e3f4c07592fccc06f967658a68cf0. Le superviseur transmet le SHA complet du commit publiant ce cadrage dans MCA373_CADRAGE ; MCA373_BASE reste f6609788e34b9a72997abf80de4dc31fec8313e1. L'utilisateur donne l'accord de 3C en transmettant le prompt ci-dessous ; aucun accord d'implémentation de 3C n'est déduit de sa simple rédaction.

```text
Je t'autorise à exécuter le lot 3C du plan MCA-373 au cadrage transmis, puis le lot 2 s'il n'est pas déjà terminé, avec leurs tests ciblés et documentation. L'installation locale de console dans ton clone est autorisée par l'accord 1.1 déjà donné. Fais ces étapes dans une seule session, avec un commit/push vérifié après chacune, sans remise intermédiaire après une étape verte. Aucune fusion ni contrôle complet réel dans cette session.

Travaille seul au premier plan, sans sous-agent ni workflow, dans ton propre clone /private/tmp/mca-373-exec-codex sur Mac-001.lan, branche mca-373-portabilite-controles. Ne visite aucun autre clone/atelier. Git vers ta forge origin est permis ; aucun SSH de plateforme, cluster, secret, installation globale, changement de pins, --forcer ou worktree. Tu signes de ton vrai nom et modèle.

Avant le préflight : si le lot 2 est déjà commencé avec des modifications locales, termine d'abord cette étape autorisée selon son ancien cadrage, vérifie, commite et pousse. Adopte ensuite ce cadrage au point propre. Ne démarre pas 3C au milieu d'un lot 2 non commité.

Préflight dans /bin/bash, depuis ton clone :
  export PATH=/opt/homebrew/bin:$PATH
  export PYTHONDONTWRITEBYTECODE=1
  export MCA373_BASE=f6609788e34b9a72997abf80de4dc31fec8313e1
  : "${MCA373_CADRAGE:?SHA complet transmis avec ce prompt requis}"
  python3 -c 'import sys, tomllib; assert sys.version_info >= (3, 11)' || exit 1
  command -v shellcheck || exit 1
  test "$(git branch --show-current)" = mca-373-portabilite-controles || exit 1
  test -z "$(git status --porcelain)" || exit 1
  test -z "$(git log '@{u}..' --oneline)" || exit 1
  git fetch origin || exit 1
  git cat-file -e "$MCA373_CADRAGE^{commit}" || exit 1
  git merge-base --is-ancestor d281ba60b80e3f4c07592fccc06f967658a68cf0 HEAD || exit 1
  git diff --exit-code "$MCA373_CADRAGE" origin/main -- issues/present/0373/design.md issues/present/0373/plan.md issues/present/0373/supervision.md || exit 1
  for MCA373_DOC in issue design plan supervision; do git show "$MCA373_CADRAGE:issues/present/0373/$MCA373_DOC.md" || exit 1; done

Lis AGENTS.md, PROJECT_RULES.md, checks-and-tests, docs-read-by-code, doc-check et commit-and-push. Le dossier de cadrage se lit avec git show depuis le SHA fixé : ne fusionne/rebase pas main et ne copie pas les tickets sur ta branche. Le présent message utilisateur vaut accord : aucune entrée supplémentaire sur main à attendre avant de commencer. Une modification d'MCA-325 sur main ne change pas le cadrage MCA-373. Lis les refs et diffs publiés d'MCA-325 depuis ton clone avant les zones partagées ; ne bloque que sur un recouvrement réel du contrat, pas sur un simple nouveau commit documentaire.

Préserve les preuves des lots 1A/1B/3A/3B et des compléments déjà poussés ; ne les rejoue pas. Si le lot 2 est déjà achevé, relève son SHA et ses preuves sans le refaire. N'écrase aucun travail local.

Étape 3C — applique design.md §8 et plan.md §3.3, dans l'ordre décrit. Ne te bloque pas sur un venv absent : les tests de ce lot sont factices, sans installation réelle. Trois fichiers de code autorisés : bin/check_all.sh, code/mca/tools/console_venv.sh, code/mca/tools/lancer_controles.py. Deux bancs : code/tests/test_console_venv.sh et code/tests/test_lancer_controles.py. Quatre documents : docs/testing/strategy.md, docs/manuals/commands/all-commands.md (seulement les passages check_all/tests d'écran du §7), docs/architecture/inventory.md (ligne du lanceur), docs/manuals/administrator/operating-principles.md (passage des contrôles de console).

Conserve l'interface sans effet de bord de console_venv_trouver et l'installateur actuel. Implémente vérification de tous les pins et préparation locale, puis branche celle-ci sous le verrou de l'ordonnanceur via son mécanisme de tâches surveillées. Garde l'aide sans installation et les modes normal/séquentiel/ciblé. Aucun faux vert si une dépendance manque, si l'installation échoue ou si le résultat est invalide. Toute la matrice §3.3.3 est obligatoire, notamment deux processus concurrents, SIGINT/SIGTERM avec descendant, pin non-Textual incorrect, absence du module écran et les priorités de candidats. Rouge préalable sur le vrai check_all copié qui omet le contrôle écran ; pas sur une nouvelle fonction encore absente. Les copies jetables du lanceur n'exécutent jamais les vraies suites du projet ni un vrai pip.

Lance exactement les contrôles ciblés §3.3.4, vérifie séparément chaque code retour, corrige les défauts ordinaires dans les neuf fichiers autorisés. Conserve le SHA de départ de 3C, relis son diff complet et les paragraphes voisins des docs. Un sujet vérifié = commit MCA-373 : … de 72 caractères maximum, puis push immédiat. Ne modifie aucun fichier issues/, règle, requirements, installateur ou dossier MCA-325. Pas de check_all réel pour ce lot : les tests de son câblage sur fixtures sont prévus dans les tests ciblés.

Étape 2 si encore nécessaire — enchaîne sans retour utilisateur. Prépare le venv de TON clone par /bin/bash bin/console_mca.sh --installer (accord 1.1), puis --verifier et tous les pins selon supervision.md §2 ; contrôle chaque code. Si le venv a déjà été préparé et tous ses pins vérifiés, réutilise-le sans réinstaller. Aucun --forcer ni substitution de versions. Résous MCA373_PY dans le même shell que les tests.

Applique strictement plan.md §2 et design.md §3/6 : uniquement TestScreen._dom_intact, appeler, jouer, rafraichir_haut dans code/mca/console/ui/ecrans.py ; ajouts dans TestEcranTestQuestions dans code/tests/test_console_ui.py. Ne touche pas on_unmount, fin, compose, on_mount, __init__, les autres écrans, BaseEcran, TestSources ou api-textual.md. Lis le protocole de démontage §3.2 : vraie barrière, pop_screen sans l'attendre immédiatement, appeler par asyncio.to_thread, pas de pilot pendant la barrière, libération en finally. Exige un rouge fonctionnel, la matrice complète et les trois classes ciblées §2.3 avec le Python conforme, sans saut. Contrôle des règles et git diff --check, puis commit et push du lot 2. Aucun autre lot.

Ne demande pas confirmation pour chaque correction mécanique dans le périmètre. Arrêt seulement si un prérequis réel reste impossible, un contrat est contredit ou une décision hors périmètre manque ; à tout arrêt, code non vérifié en WIP sur ta branche et poussé, jamais sur main. Aucun merge, rebase, stash ou suppression.

Conserve les preuves dans .local/state/mca373-notes.txt et remets-les au superviseur pour publication. Un seul compte rendu final : machine, SHA de départ/final de chaque étape, fichiers et raisons, commandes/codes, rouge observé et matrice prouvée, versions retenues, limites. Vérifie git status --short et git log @{u}.. vides. Signale explicitement que le contrôle complet final, l'atelier et l'intégration restent au lot 4. Arrête-toi, sans fusion.
```

### Revue du superviseur à la remise

1. Lire les diffs publiés par étape depuis leurs SHA de départ, vérifier la liste de neuf fichiers de 3C et les limites de méthode de 2. Comparer les derniers diffs MCA-325 ; aucune garantie de non-collision future déduite de sa seule tête actuelle.
2. Examiner le rouge du vrai check_all sur copie, les assertions de chaque ligne de la matrice, la preuve de versions autre que Textual et celle du verrou/descendants. Le compte de tests seul ne suffit pas. Vérifier les codes et l'absence de réseau/pip réel dans les fixtures ; aucun rejeu de preuve acquise non touchée.
3. Vérifier que l'installateur, les pins, le résolveur historique et le mode générique de l'ordonnanceur n'ont pas été remplacés. Vérifier le périmètre des docs du manuel partagé, le statut et les push.
4. Consigner les preuves réellement remises sur main. Ne cocher le critère du parcours humain qu'après la preuve complète pertinente du lot 4, avec tests d'écran effectivement exécutés ; les contrôles ciblés de 3C seuls ne valent pas contrôle complet du ticket.


## 8. Prompt courant — validation d’atelier indépendante

À transmettre à une session à laquelle l’utilisateur confie l’atelier disponible. La publication de ce texte n’autorise pas l’agent de préparation à l’exécuter. `MCA373_CADRAGE_ATELIER` est le SHA complet du commit publiant cette révision ; le superviseur le donne avec le prompt. Les restrictions anciennes interdisant tout accès à l’atelier restent vraies pour les anciennes sessions, pas pour cette session expressément mandatée.

```text
Je t’autorise à réaliser uniquement le lot 4 du plan MCA-373 au cadrage MCA373_CADRAGE_ATELIER transmis avec ce prompt : validation dans mon atelier /Users/fire/code/projects/arm/mca sur FastBookPro, bascule temporaire sans fusion vers le SHA livré, restauration de l’état Git initial et publication du suivi sur main. La préparation locale du venv de console par le projet, si nécessaire aux contrôles, est autorisée. Aucune correction de code, fusion ou clôture.

Travaille seul, au premier plan, sans sous-agent ni workflow. Cette session reçoit l’atelier pour ce lot ; si tu sais qu’un autre agent y travaille, ou y trouves du travail suivi non commité, arrête-toi avant toute bascule. Ne touche aucun clone d’MCA-325 ni celui de l’ancien exécuteur. Un clone neuf créé par toi dans /tmp est autorisé uniquement pour lire le cadrage et publier le suivi.

Code attendu : 84292e13fae5b90887f909a89ceacce428774c92.
Base : f6609788e34b9a72997abf80de4dc31fec8313e1.
Cadrage historique de code : 1581ff4eeeb44095243e0939076b1d91374d12dd.
Forge autorisée : ssh://fire@macstudio1:2222/fire/mca.git.

Crée ton clone de suivi main dans un nouveau répertoire mktemp sous /tmp. Lis au SHA MCA373_CADRAGE_ATELIER : issues/present/0373/plan.md §4, supervision.md §8 et issue.md ; lis aussi AGENTS.md, PROJECT_RULES.md, checks-and-tests, issue-workflow et commit-and-push. Le plan §4 contient les commandes et critères exacts : applique-le sans inventer une campagne supplémentaire.

1. Vérifie les références, la compatibilité avec main et les prérequis du §4.2. MCA-325 encore sur sa branche n’est ni un prérequis ni un motif d’attente. S’il est déjà intégré à main, examiner réellement ce contexte ; aucune fusion improvisée.
2. Relève et conserve l’état initial de l’atelier. Prépare la restauration avant git switch --detach vers le SHA livré. Ne supprime aucun artefact d’agent, image ou donnée locale. Pas de stash, reset, force, worktree ou installation globale.
3. Exécute une seule fois le contrôle complet du §4.3 dans ce vrai dossier d’atelier. Ne le relance pas dans un clone. Conserve le code retour, le journal, la carte, les versions/provenance du venv, la sélection YAML et tous les sauts. Pas de variable de sélection d’image. L’état utilisé par les tests est jetable, selon la commande du plan.
4. Lis cluster-health, puis exécute seulement le diagnostic autonome JSON prévu au §4.4. Aucun démarrage, réparation ou campagne MCA-350. Distingue les informations normales d’absence de pairs, les vraies pannes et les cas non observables ; ne fabrique pas de vert.
5. Restaure la branche/le SHA et l’état Git initial de l’atelier, même si un contrôle échoue, sans écraser de modification inattendue. Aucun changement de plateforme à annuler puisque ce lot ne la modifie pas.
6. Dans ton clone de suivi main, publie résultats et restauration dans comments.md et coche seulement les critères prouvés dans issue.md. Contrôle documentaire, commit MCA-373 : … de 72 caractères maximum puis push immédiat. Les journaux restent dans .local/state de l’atelier ; leurs résultats utiles figurent dans le fil. Aucun test de code pour le suivi.

Rends une seule remise après les étapes réalisables : machine/dossier/SHA, résultats et limites, fichiers de suivi modifiés et raisons, commit poussé, état de restauration. Un succès signifie « MCA-373 prêt pour fusion sur accord », pas fusionné ni clôturé. En cas de défaut, conserve les preuves et décris précisément ce qui bloque ; ce prompt n’autorise pas son correctif. Ne crée aucune issue. L’atelier doit retrouver son état initial ; le clone de suivi doit avoir git status --short et git log @{u}.. vides.
```

Vérification du superviseur : vérifier les SHA et les résultats publiés, le caractère réel du dossier, l’absence de sélection manuelle d’image, l’exécution de Textual/YAML, le détail des sauts et du diagnostic, puis la restauration. Aucun rejeu des contrôles acquis. La fusion demeure une étape distincte sur accord explicite.
