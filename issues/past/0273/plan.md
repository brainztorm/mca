# MCA-273 — Plan d'implémentation du calcul du correctif

Ce plan fixe les changements, leur ordre et les preuves nécessaires pour qu'un commit local de l'IA ne fasse plus perdre son correctif ; `supervision.md` fournit les prompts d'exécution et de vérification.

## 1. Statut et périmètre

Le 03/11/2026, l'utilisateur demande de documenter l'implémentation de la solution décrite
dans `design.md`. Cela autorise ce plan, pas le code, l'orchestration, le déploiement ou
une fusion. L'issue reste dans `future/`, avec `question`, jusqu'à un accord d'exécution.
Référence de conception : `f011fe5`, branche `mca-273-reference-correctif`.

L01 et L02 se font hors cluster et peuvent avancer indépendamment d'MCA-354 une fois
autorisés. L03 prépare la preuve réelle ; L04 ne se lance qu'après la réservation d'un
banc compatible, l'accord correspondant et la fin de toute utilisation concurrente.
L05 ferme l'issue seulement après les preuves. Un lot échoué bloque les suivants.

Hors périmètre : nouvelle API, modification du contrôleur ou de ses politiques, nouvelle
dépendance, nouvelle option d'installation, changement de gouvernance, isolation complète
du dépôt de l'IA, traitement général des fichiers ignorés, couverture exhaustive MCA-285.
Pas de retouche d'MCA-354 pour faciliter ce ticket.

## 2. Contrats techniques à respecter

### 2.1 Fonctions locales au worker

Ajouter dans `code/mca/workers/run_repair.py`, sans nouveau module de production :

| Élément | Contrat |
|---|---|
| `RepairGitError` | Exception dédiée aux opérations nécessaires au calcul du patch ; message construit à partir d'une étape connue et d'un code de sortie ou type d'échec, jamais à partir de stdout/stderr |
| `run_repair_git(args, cwd, operation)` | Appelle Git avec une liste d'arguments, `shell=False`, stdout/stderr séparés, sortie texte et délai de 900 s comme le helper existant ; retourne stdout complet seulement si la commande réussit |
| `initialize_repair_repository(work_dir)` | Prépare le dépôt et retourne l'identifiant complet du premier commit local vérifié |
| `collect_repair_diff(work_dir, initial_commit)` | Vérifie la référence, actualise l'index, retourne le patch complet ou lève `RepairGitError` ; ne crée aucun commit et ne change pas la référence |

Les noms ci-dessus sont ceux attendus par les nouveaux tests. Le corps des helpers reste
petit ; pas de classe de gestion de dépôt ni de refonte de `execute_shell`.
`work_dir` est explicite : aucun test ne doit écrire dans `/workspace/repo`.

`run_repair_git` transforme un code de sortie non nul, `OSError`, `TimeoutExpired` ou une
erreur de décodage en `RepairGitError`, sans conserver une sortie sensible dans son message.
Un échec reste un échec même si stdout contient du texte. Les autres erreurs de programmation
ne sont pas absorbées par un `except Exception` général.

`initialize_repair_repository` conserve l'ordre actuel : `git init -q`, identité Git
locale `worker@mca.local` / `mca-worker`, exclusions `node_modules/` et `.mca/`,
`git add -A`, commit `mca: initial snapshot`. Écrire les exclusions par l'API de fichiers
Python en conservant le contenu existant ; convertir l'échec de cette écriture en erreur
de préparation. Aucun réglage Git global, aucun remote, aucun `--force`.

Résoudre ensuite `git rev-parse --verify HEAD^{commit}` ; exiger une sortie non vide sur
une ligne, conserver l'identifiant complet. La vérification du type commit est assurée par
Git. Un échec initial arrête le parcours avant l'installation et l'IA. Ne pas autoriser un
commit vide pour masquer une préparation anormale.

`collect_repair_diff` exécute dans `work_dir`, dans cet ordre :

1. `git rev-parse --verify <initial_commit>^{commit}` ; vérifier qu'il résout l'identifiant mémorisé.
2. `git add -A` ; les nouveaux fichiers ignorés restent ignorés.
3. `git diff --cached --binary --no-ext-diff --no-textconv --no-color <initial_commit> --`.

Les expressions entre chevrons sont des valeurs passées en arguments par Python, jamais
des fragments de shell à évaluer. Ne pas ajouter `--exit-code`, ne pas tronquer stdout,
ne pas retirer les chemins interdits du patch. Ne pas employer `HEAD`, `HEAD~1`, un nom de
branche, le SHA distant de la PR ou uniquement deux commits comme substituts à ce calcul.

### 2.2 Raccordement à `main`

Remplacer le bloc de préparation Git actuel par un appel à `initialize_repair_repository`
après extraction de l'archive, avant la commande d'installation. Garder sa valeur dans
`initial_commit`, locale à cette invocation. Ne jamais la recalculer après l'IA.

Sur `RepairGitError` à cette étape : envoyer exactement un rapport `infra` dont le motif
commence par « Préparation du correctif impossible : », puis retourner. Ne pas lancer
l'installation ni OpenHands. Ne pas ajouter le patch, la sortie de Git ou l'exception brute.

Conserver le parcours OpenHands, ses limites et le traitement des erreurs MCA-20. Après
les tests finaux : si leur code est non nul, laisser `decide_repair_report` produire le
rapport actuel ; si le code est zéro, appeler `collect_repair_diff`. Sur `RepairGitError`,
envoyer un seul rapport `infra` avec le même préfixe, puis retourner. Sinon transmettre
le patch à `decide_repair_report`, y compris s'il est vide. Ne pas envoyer deux rapports
par chute dans la fin de `main` après un retour d'erreur.

Dans `mca_worker_common.py`, remplacer uniquement le motif du patch vide par
« Aucune différence de fichier par rapport au code de départ », en conservant le suffixe
éventuel sur l'erreur de l'IA et les autres branches de décision. Mettre à jour son test.
Aucun changement dans `worker_patch_report` ou `validate_and_publish` du contrôleur.

### 2.3 Tests et environnement

Nouveau module `code/tests/test_run_repair.py`, bibliothèque standard et exécutable Git
déjà présent. Pas d'installation de SDK, de npm, de service HTTP ou de modèle local.
Déclarer une seule fois `test_run_repair` dans `MODULES_PYTHON` de `bin/check_all.sh`.

Les tests utilisent des répertoires temporaires qui leur appartiennent, des valeurs
factices d'environnement et `MCA_ETAT_FICHIER` dans ce répertoire. Restaurer les variables
et les entrées de `sys.modules` remplacées avec `unittest.mock` et les nettoyages du test.
L'import du worker exige quatre variables d'environnement ; les fournir artificiellement
avant cet import, jamais depuis un fichier de secrets. Aucun réglage global de Git.

Pour les helpers, utiliser le vrai Git : préparer un petit dépôt avec des fichiers texte,
garder une copie indépendante des fichiers initiaux, effectuer les opérations de l'IA,
puis appeler le helper. Appliquer le patch produit à la copie initiale et vérifier les
contenus et la liste des fichiers attendus. Les amendements et changements de branche
ne sont permis que dans ces dépôts jetables ; jamais dans le dépôt MCA.

Pour `main`, utiliser une petite archive synthétique, un faux contrôleur, un préflight
réussi et un agent OpenHands simulé. Les imports différés de `openhands.sdk`, de ses outils
et de `pydantic` sont remplacés dans `sys.modules` pendant le test. Le faux agent modifie
et commite réellement les fichiers dans le répertoire temporaire ; le calcul Git du worker
reste réel. Simuler uniquement les commandes d'installation/tests via `execute_shell` ;
leur double peut modifier un fichier pour vérifier l'ordre des opérations. Ne pas lancer npm.
Le faux agent termine immédiatement ; aucun sommeil réel pour les tests de délai.

Pour les pannes Git, remplacer le helper d'appel sur une opération identifiée ou simuler
son résultat système ; ne pas casser le Git de la machine. Tester séparément la conversion
en `RepairGitError` et sa transformation en rapport `infra` par `main`.

## 3. Lots d'exécution

### 3.1 L01 — Calcul Git isolé et preuves de résultat

**Entrée** : accord explicite L01 ; branche synchronisée ; accord cité au fil, issue déplacée
dans `present/` par un commit de déplacement seul, puis étiquette `in progress` dans un
commit de suivi distinct. Ce changement de statut n'est pas effectué pendant la planification.

**Fichiers permis** : `run_repair.py`, nouveau `test_run_repair.py`, `bin/check_all.sh`,
`docs/architecture/inventory.md` pour le module de tests si nécessaire, fil de l'issue.

Implémenter les helpers du §2.1 et leurs tests, sans remplacer encore les appels de `main`.
Documenter les contrats dans les docstrings. Couvrir les cas suivants dans une classe
`RepairGitTests` : sans commit ; tout commité ; deux commits et une modification finale ;
index préparé puis fichier modifié ; amendement initial ; ajout/suppression/renommage ;
retour au contenu initial ; fichier ignoré ; patch de plus de 4 000 caractères ; fichier
protégé toujours présent dans le patch. Ajouter dans `RepairGitErrorTests` les échecs de
commande, exception système, délai, sortie partielle sur échec, référence indisponible,
écriture des exclusions et index verrouillé. Un verrou synthétique appartient au test.

**Preuve du défaut** : nommer le test principal
`test_committed_fix_is_included_and_applies`. Il doit aussi montrer que l'ancienne commande
contre `HEAD`, exécutée dans la même fixture après le commit de l'IA, renvoie un patch vide,
alors que le helper renvoie un patch applicable rétablissant le résultat attendu. Cela
montre la différence de comportement sans modifier temporairement le dépôt MCA.

**Sortie** : helpers et tests verts ; aucun changement du comportement livré encore annoncé.
Contrôle ciblé pendant le travail, contrôle complet avant le commit de code et push immédiat.

### 3.2 L02 — Utilisation dans le worker et preuves du parcours

**Entrée** : L01 vérifié et poussé, accord explicite L02. Relire le fil avant toute reprise.

**Fichiers permis** : `run_repair.py`, `mca_worker_common.py`, `test_run_repair.py`,
`test_repair_prompt.py`, `docs/manuals/developer/ai-repair.md`, fil. Relire
`docs/architecture/controller.md` et le modifier seulement si le comportement décrit devient
faux ; consigner le motif du changement, car ce fichier est lu par le code et partagé avec MCA-354.

Appliquer le §2.2. Ajouter la classe `RepairMainTests` selon le §2.3 avec :

- correction commitée transmise en `patch`, appliquée à la copie de départ avec résultat exact ;
- installation modifiant un fichier suivi : cette différence reste incluse (référence prise avant) ;
- préparation Git impossible : un seul `infra`, aucune installation et aucun appel à l'agent ;
- échec de collecte, même avec sortie partielle : un seul `infra`, aucun patch ;
- tests échoués : `no_patch`, collecte non appelée ;
- tests réussis sans différence : `no_patch`, motif exact ;
- erreur non transitoire de l'IA après un commit correct : patch conservé ;
- panne transitoire et expiration du délai de l'IA : comportement actuel conservé, aucune collecte.

Les tests du contrôleur `RepairLoopTests` et `RealGitTests` couvrent déjà les refus de
fichiers protégés et de diff obsolète, ainsi que la publication par le contrôleur. Les rejouer,
sans modifier ce module. Si une régression est révélée, arrêter et documenter : ne pas
étendre le lot au contrôleur. Actualiser le manuel développeur et les tests de texte dans
le même commit que le comportement. Ne pas changer le prompt de l'IA pour lui interdire de commiter.

**Sortie** : chaque critère de `design.md` §4 associé dans le fil à un test ou à la preuve
réelle encore attendue ; contrôle complet vert et commit poussé. Code prêt pour revue,
pas encore déclaré effectif dans le cluster. Les cases de clôture restent ouvertes.

### 3.3 L03 — Préparer la preuve sur plateforme sans la modifier

**Entrée** : L02 vérifié ; accès en lecture autorisé au dossier de plateforme choisi.
La préparation est un lot documentaire ; aucune reconstruction, installation ou recette.

Le superviseur rédige `validation.md` avant de confier L04. Il fixe, avec des valeurs
réelles et des commandes complètes : le dossier d'installation autorisé, le nom et le
contexte du cluster, la révision source, l'état initial à restaurer, le projet de recette,
les étapes de mise en service et de preuve, les preuves d'image et le nettoyage ciblé.
Lire `cluster-health` avant toute lecture du cluster. Si un de ces éléments manque,
L04 reste indisponible ; l'exécuteur ne choisira pas lui-même une plateforme.

**Compatibilité impérative** : MCA-273 part d'un `main` qui n'inclut pas l'ensemble du travail
d'MCA-354. Lancer son Day-0 sur une plateforme qui exécute MCA-354 pourrait revenir à un
ancien contrôleur ou à d'anciens manifestes. Attendre l'intégration autorisée des branches
et vérifier la révision compatible, ou faire décider un banc séparé. L'absence de conflit
dans `run_repair.py` n'autorise pas la mise en service du reste de cette branche.

`validation.md` doit aussi établir l'absence d'utilisation du magasin d'images Apple
`container` et du cache concerné par MCA-354 au moment du build : les tags locaux sont
partagés sur le Mac, même entre deux dossiers. Ne jamais construire en concurrence.

Les commandes existantes à intégrer au protocole, après vérification de la révision cible,
sont le script d'images **sans `--only controller`**, puis le Day-0 sans recréation et
`--verify`. Il n'existe pas de `--only repair-node` ni de `--reload-worker` dans la référence
examinée. Ne pas inventer ces options. Le contrôle complet doit être vert sur la révision
exacte qui servira à construire. Le coût indicatif de la skill est 10–60 min pour les images
puis environ 15 min pour Day-0, hors recette ; ce n'est pas une durée mesurée pour MCA-273.

La recette MCA MCS existante utilise `demo-break`, qui peut déjà appartenir à une campagne.
Ne pas lancer aveuglément le Quick Start : sa remise à zéro touche plusieurs projets.
Préparer un parcours ciblé à partir des commandes existantes et réserver le projet seulement
s'il est libre ; aucun effacement d'une campagne pour faire de la place. Les références sont
le scénario `quick_start.toml` et le plan de recette, mais leurs commandes doivent être relues
sur la révision réellement mise en service.

**Sortie** : protocole précis, contrôlé et poussé ; lancement L04 conditionné à l'accord
explicite couvrant reconstruction du cache de cette installation et intervention sur ce
banc. Ne pas fournir un prompt d'installation avec des paramètres encore à deviner.

### 3.4 L04 — Rendre effectif et prouver sur le banc réservé

**Entrée** : `validation.md` complété, accord explicite sur son contenu, MCA-354 ne partage
plus les ressources pendant ce lot, révision compatible et propre pour le code.

Session au premier plan ouverte par l'utilisateur si un geste Mac ou une longue attente
est nécessaire. Suivre exclusivement les commandes de `validation.md`. Prérequis : santé,
100 Go libres avant cycle long, état initial consigné, outils déjà disponibles.
Ne pas lire de secrets ; les outils existants peuvent utiliser leurs fichiers sans les afficher.
Un besoin d'installation ou de `sudo` n'est pas une autorisation implicite.

Reconstruire, charger, puis prouver que le Job utilise la nouvelle image : identifiant
d'image effectif et empreinte du fichier `run_repair.py` comparée à la source, sans afficher
le programme ni les variables du Job. Un tag `v1` identique ne constitue pas une preuve.
Obtenir une réparation par le vrai parcours, observer le commit publié par le contrôleur et
la CI relancée. La preuve déterministe des commits de l'IA reste celle de L01/L02 ; on ne
force pas le vrai modèle à commiter en changeant son prompt pour la recette.

Nettoyer uniquement les ressources créées pour ce lot, rétablir l'état initial de la
plateforme, puis `--verify` à code 0. Conserver dans le fil la révision, l'image, la PR,
le commit de réparation, les verdicts et les limites réellement observées. Sur échec,
arrêter sans correctif improvisé, sans reset global et sans effacer les preuves.

**Sortie** : preuve de mise en service et preuve de réparation, fil poussé. Aucun changement
de code dans ce lot ; si le code doit changer, retour à la planification, sans clôture.

### 3.5 L05 — Clôturer sans fusionner

**Entrée** : L01–L04 prouvés, toutes les cases rattachées à des preuves, aucun blocage.

Cocher seulement les critères réellement satisfaits, retirer `in progress`, consigner la
synthèse et les vérifications dans un commit de suivi poussé. Déplacer ensuite le dossier
dans `past/` dans un commit distinct qui ne modifie aucun contenu, et pousser. Contrôles
documentaires seulement. Proposer la fusion avec son périmètre ; ne pas exécuter `git merge`,
ne pas supprimer la branche. Si L04 attend encore son banc, l'issue reste ouverte.

## 4. Contrôles et arrêts communs

Commandes depuis la racine autorisée du clone MCA-273. Les tests L01/L02 exigent leur code
de retour zéro ; les modules nouveaux ne doivent comporter aucun test sauté.

```bash
PYTHONDONTWRITEBYTECODE=1 PYTHONPATH=code/tests python3 -m unittest -v test_run_repair
PYTHONDONTWRITEBYTECODE=1 PYTHONPATH=code/tests python3 -m unittest -v test_repair_prompt test_mca_controller.RepairLoopTests test_mca_controller.RealGitTests
bin/check_all.sh --cible
```

Avant tout commit qui touche au code, et avant de rendre un lot de code :

```bash
L=$(mktemp /tmp/check.XXXXXX)
bin/check_all.sh > "$L" 2>&1
CHECK_RC=$?
echo "EXIT=$CHECK_RC"
grep -E 'ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran |^OK|SAUT' "$L"
tail -1 "$L"
test "$CHECK_RC" -eq 0 && grep -q 'TOUS LES CONTRÔLES SONT VERTS' "$L"
```

Exiger `EXIT=0`, les totaux `Ran N tests` suivis de `OK`, et la ligne finale verte.
Consigner les tests sautés existants avec leur raison ; aucun saut nouveau ne prouve le lot.
Un manque d'environnement ou de cache n'autorise ni installation implicite ni assouplissement
du contrôle. Ne pas reprendre le journal d'un autre agent comme preuve. Le verrou machine
de `check_all.sh` est conservé ; informer pendant l'attente, ne pas le contourner.

Contrôles documentaires et fin de lot :

```bash
python3 code/mca/tools/check_project_rules.py | grep -q CONFORMES
git diff --check
git status --short
git log --oneline '@{u}..'
```

Documentation seule : pas de tests de code. `config/projects.yaml` possède au moment de
la planification une modification de recette préexistante : ne jamais la commiter, l'effacer
ou la restaurer pour obtenir artificiellement un état propre. Le compte rendu doit nommer
cette exception si elle subsiste. Aucun fichier MCA-273 modifié ou commit non poussé ne
doit rester à la fin. Staging par chemins explicites, jamais `git add -A` à la racine MCA.

Si le code a changé depuis `f011fe5` dans les zones du lot, relire le diff avant de commencer ;
si les contrats de ce plan ne s'appliquent plus, revenir au superviseur. Arrêt obligatoire
sur conflit de branche, résultat de test inexpliqué, besoin d'élargissement, ressource prise
par MCA-354 ou cible de plateforme incertaine. Consigner et pousser le constat juste ;
ne pas commiter un correctif douteux ou des tests rouges pour satisfaire la règle de push.
