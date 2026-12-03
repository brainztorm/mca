# Plan d'implémentation — MCA-373

Ce document ordonne les modifications proposées et leurs preuves ; les contrats de `design.md` font foi et les prompts de `supervision.md` regroupent les étapes exécutables sans intervention du superviseur.

**Phase courante : validation d’atelier indépendante d’MCA-325.** Le code est livré à `84292e13fae5b90887f909a89ceacce428774c92` ; le complet du clone est acquis avec les limites consignées au fil. Le prochain lancement est le lot 4 du plan et le prompt §8 de supervision. Les anciens prompts de code sont conservés comme références, sans être à réexécuter. La combinaison avec MCA-325 sera validée lors de l’intégration du second ticket, pas comme préalable à la fin du premier.


## 0. Préparation et règles communes

**Organisation révisée à la demande de l'utilisateur :** 1A est acquis. Les étapes **1B → 3A → 3B** forment désormais une seule session de travail, le groupe est acquis à d281ba60 avec ses compléments. La session **3C (dépendances du contrôle) → 2 (console)** a livré le code ; la prochaine session est la validation d’atelier du §4. Les numéros des sections restent stables. Chaque étape garde ses tests, son commit et son push immédiats, mais une étape verte ne provoque plus de retour de main à l'intérieur de la session groupée. Un seul compte rendu est remis à sa fin. Accord explicite sur la version révisée du plan requis. Le superviseur travaille sur `main` dans son clone ; l'exécuteur sur `mca-373-portabilite-controles` dans le sien. Chercher la branche avant de la créer. Aucun worktree, accès au dossier d'un autre agent, `banc-local`, installation ou merge implicite.

- Fixer dans le fil le SHA du cadrage approuvé (`MCA373_CADRAGE`) et la base de code avant 1A (`MCA373_BASE`, SHA immuable commun à toutes les étapes), ainsi que les SHA des refs MCA-325 disponibles. Les changements ultérieurs du cadrage ne se consomment pas silencieusement au milieu d'un lot.
- Base examinée ici : code `ecf3285d`, puis documents MCA-325 `e1a32c66` (réservations explicites, `fin` maintenu actif, quatrième fermeture `lancer_quitter_apres_la_fin`, option 3.1 depuis approuvée dans MCA-325 sur main à `b5057827`). Relire toute mise à jour avant le lot concerné ; aucun arbitrage ancien à reposer.
- Les règles (`PROJECT_RULES.md`) et les tickets se publient sur `main`. Le code, `.gitignore`, les tests et les manuels de comportement vont sur la branche de code. Le superviseur prépare la règle de §1.1 après accord du lot, avant de créer la branche si elle n'existe pas ; sinon l'exécuteur la lit depuis `origin/main`, sans fusion pour ce seul suivi.
- Contrôles dans `/bin/bash`, depuis la racine du clone, `PYTHONDONTWRITEBYTECODE=1`. Employer `grep -E` dans les commandes livrées. Vérifier séparément chaque code retour ; un dernier `echo` ne valide pas une commande précédente.
- Préparer **chaque shell** par `export PATH=/opt/homebrew/bin:$PATH`, puis `python3 -c 'import sys, tomllib; assert sys.version_info >= (3, 11)'` et `command -v python3`. Ici le Python système 3.9 échoue à l'import de `tomllib` ; le Homebrew déjà installé convient. Si aucun Python compatible n'existe, arrêt sans installation. Même PATH pour les scripts qui appellent `python3` et pour `check_all.sh`.
- Aucun complet aux lots 1–3. Un test rouge pertinent échoue sur le défaut via une API existante. Un `NameError`, import manquant, argument invalide ou timeout dû au banc n'est pas une preuve. Les tests des API ajoutées et les non-régressions peuvent être seulement verts après ajout ; ne pas fabriquer leur échec.
- Chaque fichier autorisé est nommé ci-dessous. Se repérer aux classes, fonctions et paragraphes, pas aux lignes anciennes. Aucune mise en forme globale.
- Nouveau comportement documenté au même commit. Chaque sujet vérifié est commité et poussé immédiatement, titre `MCA-373 : …` de 72 caractères maximum. Si non validé : WIP sur la branche de code. Aucun nombre de commits ou de tests fixé artificiellement.
- Notes de l'exécuteur dans son `.local/state/mca373-notes.txt`, puis transmises au superviseur pour publication dans le fil sur `main`, sans accès croisé aux clones. Aucune clôture sur la seule foi d'un « OK ».

### Regroupement et passage entre étapes

- Les suites YAML, relais LAN et diagnostic ne dépendent pas de la correction de TestScreen. Les fichiers de 1B, 3A et 3B sont disjoints ; leurs tests n'importent pas l'écran corrigé en 2. L'ancien prérequis « 2 acquis avant 3A » était une séquence de supervision, pas une dépendance fonctionnelle ; il est retiré.
- Une seule autorisation de la session groupée couvre 1B, 3A et 3B. L'exécuteur poursuit automatiquement après les contrôles ciblés verts et le push de l'étape, sans attendre une publication intermédiaire du superviseur sur main.
- Si 1B est déjà en cours, terminer cette étape avec son cadrage initial. Prendre le nouveau cadrage au point propre suivant (tests, commit et push), avant 3A. Ne pas refaire une étape acquise ni changer de contrat au milieu d'un travail non commité. Cette transition explicite ne nécessite ni fusion ni rebase.
- Un test en échec se corrige dans le périmètre de l'étape ; il n'impose pas immédiatement un retour utilisateur. Arrêt si une décision manque, si le contrat est contredit, si un prérequis reste indisponible ou si la correction nécessite un fichier interdit. Ne pas poursuivre avec une étape non validée.
- Les traces sont tenues au fil de l'eau dans le fichier local de notes prévu, avec SHA, commandes et résultats par étape. Le superviseur publie ensuite une entrée pour la session entière et vérifie chaque étape ; ses contrôles ne sont pas supprimés, seulement regroupés.
- Aucun contrôle complet supplémentaire entre les étapes ou à la fin de ce regroupement : il reste réservé à la validation finale §4. Aucun rejeu d'une suite déjà prouvée et non touchée.
- La console reste séparée : environnement Textual compatible autorisé et état d'MCA-325 à vérifier avant de la confier. Sa réalisation n'est pas un prérequis des trois étapes groupées. La validation finale et la fusion restent distinctes.

### Prérequis que seul l'utilisateur peut fournir (contre-vérification du 16/11)

Le superviseur les obtient **avant** le lot concerné, dans le message de lancement ; sans eux, l'exécuteur s'arrête au lieu de deviner :

1. L'accord explicite d'exécution (plan entier ou lot).
2. La machine d'exécution (Mac Studio ou FastBookPro) : les images locales, le moteur `container` et l'environnement de la console en dépendent.
3. **Lot 2 : prérequis résolu par l’accord 1.1.** Sur Mac-001.lan, dans `/private/tmp/mca-373-exec-codex`, l’exécuteur installe le venv du clone par la commande du projet, vérifie tous les pins puis enchaîne le lot console, sans nouvelle demande ni remise intermédiaire (design.md §7). Aucun environnement extérieur nécessaire. **Lot 4 :** préparer de même le venv du banc de validation avec les autorisations qui le couvrent ; aucun saut de tests d’écran accepté.
4. **Lot 4** : la preuve de l'atelier FastBookPro, produite par l'utilisateur ou un agent autorisé sur ce dossier.

## 1. Étapes 1A et 1B — Hygiène puis images locales

### 1.1 Sujet A : règle et artefacts

**Sur `main`, superviseur :** compléter la tolérance de `PROJECT_RULES.md` §3 : `.DS_Store` (Finder) et `/skills/system/` (artefacts locaux ACP rapportés), ignorés lorsqu'ils ne sont pas suivis ; `/skills/` n'est pas un emplacement de skills de projet. Ne pas modifier les listes du contrôleur. Contrôle des règles, commit de règle et push.

**Sur branche, exécuteur :** `.gitignore` et `code/tests/test_check_project_rules.py` seulement.

1. Dans `ProjetConforme`, après `test_fichier_ignore_par_git_non_examine`, ajouter un cas utilisant `shutil.copyfile` pour copier le vrai `.gitignore` dans le mini-dépôt de `RegleTest`. Créer les fichiers synthétiques `skills/system/run-workflow/SKILL.md` et `skills/system/run-workflow/references/api.md` avec `ecrire`.
2. Attendre zéro écart : c'est le rouge fonctionnel avant correction. Ajouter `/skills/system/` juste après `.zed/`, puis vérifier ce cas.
3. Dans le même mini-dépôt, créer `skills/autre/SKILL.md` ; exiger les deux écarts existants de racine et d'emplacement de `SKILL.md`. Dans un cas indépendant, forcer un `SKILL.md` système dans l'index jetable par `git add -f` et vérifier son refus. Ne jamais utiliser `-f` sur le dépôt de travail.
4. Contrôler une fois le module touché et les règles :

```bash
(cd code/tests && PYTHONDONTWRITEBYTECODE=1 python3 -m unittest test_check_project_rules)
PYTHONDONTWRITEBYTECODE=1 python3 code/mca/tools/check_project_rules.py
```

Résultats exigés : codes 0, `OK`, `RÈGLES DU PROJET : CONFORMES`. Commit/push de ces deux fichiers seulement.

### 1.2 Sujet B : sélection d'image

**Fichiers :** `code/tests/test_gitops_yaml.py`, `docs/testing/strategy.md`, uniquement le paragraphe commençant par « La suite YAML obligatoire » en §7 de `docs/manuals/commands/all-commands.md` (ligne 645 à la base).

1. Rouge par l'API existante `select_local_image('/fake/container')` : le mock `image list` expose l'image au hash des quatre sources réelles du module et deux tags anciens. Construire la référence attendue indépendamment du futur helper ; l'ancien sélecteur refuse l'ambiguïté. Aucun moteur réel pour ce rouge. Ne pas passer `code_dir` avant que cette option existe.
2. Ajouter `hashlib`, `re` et les helpers définis au §2.3 de la conception (`source_reference`, `expected_source_reference`, `_git_blob_bytes`, `compatible_base_references`). Modifier la signature du sélecteur (`code_dir=CODE`) et la transmission de `code_dir` depuis `run_yaml_suite`. Les quatre fichiers de l'empreinte sont précisément ceux du contrat ; aucune lecture de `.local/build` ni de `.local/offline-images/versions.lock`.
3. Recopier la forme attendue de `select_local_image` (conception §2.2). Le chemin `src-test`/`v1`, l'absence d'image et le candidat unique n'appellent pas Git. Garder les assertions existantes inchangées.
4. Dans `GitOpsYamlRelayTests`, ajouter les cas de la matrice ci-dessous. Pour les sources synthétiques, écrire avec `write_bytes`, y compris absence de LF et CRLF ; vérifier une référence fixe ou une référence obtenue par le flux shell indépendant `printf chemin; cat fichier; shasum`. Ne pas calculer attendu et obtenu par le même helper. Doubler `_git_blob_bytes` pour contrôler chaque révision et ses erreurs. Un test séparé peut utiliser `Popen` dans un mini-dépôt Git créé par le test, sans réseau ; récolter aussi ses processus et fixer sa configuration seulement localement.

| Cas | Attendu |
|---|---|
| Variable explicite présente/absente, préfixe abrégé | Contrats MCA-288 existants inchangés |
| Sources exactes présentes, plusieurs tags (cas FastBookPro : `src-2b6ef9b3885ad0e6` parmi quatre `src-*` et `v1`) | Image exacte, aucun Git |
| Python local changé, runtime identique à HEAD | Référence HEAD locale |
| HEAD absent/non local, runtime compatible avec origin/main | Référence origin/main locale |
| HEAD et origin/main tous deux présents et compatibles | HEAD |
| Dockerfile puis pip modifiés | Aucun repli HEAD/origin incompatible ; image exacte permise |
| Sources/blobs absents, Git absent/non nul/timeout, option no-lazy-fetch absente | Pas d'image arbitraire ni téléchargement implicite ; Git temporisé récolté |
| Zéro candidat, deux tags synthétiques, candidat unique | Assertions existantes et nombre d'appels conservés, aucun Git |
| Suite exécutée | Montage du `code_dir` transmis et contrôle PyYAML inchangés |

5. Adapter les deux paragraphes de documentation : candidat unique, image exacte, HEAD/origin compatibles, variable explicite et limites de runtime. Retirer le nombre fixe de tests hôte. Ne pas promettre un clone sur machine dépourvue de moteur/images ; c'est une portabilité du clone sur un Mac équipé.
6. Contrôles de fin de sujet, sans rejouer `test_check_project_rules` déjà acquis en 1A :

```bash
(cd code/tests && PYTHONDONTWRITEBYTECODE=1 python3 -m unittest -v test_gitops_yaml test_console_catalogue)
PYTHONDONTWRITEBYTECODE=1 python3 code/mca/tools/check_project_rules.py
git diff --check
git diff -U0 -- docs/manuals/commands/all-commands.md
```

Le test réel YAML nécessite le moteur et une image locale existants, sans `MCA_TEST_CONTROLLER_IMAGE`. Exiger code 0, `OK` et la preuve des neuf cas internes sans saut. Un moteur ou runtime manquant est un prérequis absent, pas une permission de télécharger. Le diff du manuel reste limité au paragraphe identifié, même si son numéro a bougé. Commit/push du sujet.

## 2. Lot 2 — Cycle de vie de TestScreen

**Fichiers :** `code/mca/console/ui/ecrans.py`, uniquement `TestScreen._dom_intact`, `appeler`, `jouer`, `rafraichir_haut` ; tests ajoutés dans `TestEcranTestQuestions` de `code/tests/test_console_ui.py`, après `test_q_et_ctrl_q_quittent_au_clavier_seul`. Pas de modification de `__init__`, `compose`, `on_mount`, `on_unmount`, `fin` ou des autres écrans.

### 2.1 Banc et ordre

1. Avant ce lot, le superviseur relit les nouveaux diffs MCA-325 et la séquence de sortie de son lot B. Arrêt si le contrat ou les méthodes réservées ont changé. L'absence de branche MCA-325 est notée, pas assimilée à un contrôle d'intégration vert.
2. Préparer l’environnement Textual selon `supervision.md` §2 : installation locale explicitement autorisée par l’option 1.1, vérification complète des pins, puis exécution du lot dans la même session. Aucun accès à un autre clone ni installation globale.
3. Les nouveaux tests héritent de `BaseTest` (comme la classe `TestEcranTestQuestions`) et arrivent à l'écran par `await self.lancer(pilot, app)`. Pour le démontage, suivre **exactement** la recette et les pièges de la conception §3.2 : enfant-barrière monté dans un conteneur, `app.pop_screen()` gardé sans l'attendre, attente de l'entrée de la barrière et de la disparition de `#haut`, appels par `await asyncio.to_thread(ecran.appeler, …)` (jamais un appel direct depuis la coroutine : faux vert), aucune commande `pilot` pendant la barrière, libération en `finally` puis `await asyncio.wait_for(…, 5)`. Aucun sleep d'une seconde servant de preuve, aucun clic pour terminer un écran détruit.
4. Rouge fonctionnel : callback en cours de démontage qui touche un widget déjà retiré, ou `appeler` qui rend `True` alors que le callback n'est pas exécuté. Décrire le symptôme réellement obtenu ; ne pas exiger un type d'erreur imaginé. Démontrer également le cas de disparition imbriquée avant retrait du conteneur direct.
5. Implémenter le §3 de la conception. Aucun comptage de widgets ni accès au DOM depuis le thread. Les callbacks sont synchrones ; le test de cycle de vie et leur exécution restent dans le même tour de boucle UI.

### 2.2 Matrice obligatoire

- Écran monté : callback exécuté exactement une fois, retour `True`, premier rafraîchissement visible.
- Mauvais sélecteur sur écran vivant : `NoMatches` remonte depuis `appeler`. Suppression erronée d'un widget sur cet écran toujours actif : même erreur, pas d'assimilation silencieuse à la fermeture.
- Callback accepté par le thread mais exécuté après le début du démontage : pas d'appel de la fonction, retour `False` ; `demander_depuis_fil` ne reste pas bloqué.
- Écran fermé, détaché ou application arrêtée : aucun nouvel accès aux widgets. `rafraichir_haut` appelé pendant la barrière de démontage ne lève pas, même pour un descendant imbriqué.
- `jouer` : fin normale et erreur ordinaire sur écran vivant utilisent encore `fin` ; un vrai `NoMatches` n'est pas transformé en succès ; après démontage aucune nouvelle écriture.
- Erreur `RuntimeError` dans la fonction appelée : elle remonte ; erreur de transport avant callback : retour `False`.
- Oui à q/Ctrl+Q : `fin` peut encore terminer et demander `exit`. Non : fonctionnement maintenu. Retour à l'accueil et nouveau Test : rafraîchissement et callbacks restent actifs. Garder les tests existants de raccourcis.

### 2.3 Vérification

Dans le même shell où `MCA373_PY` a été résolu :

```bash
(cd code/tests && PYTHONDONTWRITEBYTECODE=1 "$MCA373_PY" -m unittest -v test_console_ui.TestSources test_console_ui.TestEcranTestQuestions test_console_ui.TestRaccourcisGlobaux)
PYTHONDONTWRITEBYTECODE=1 python3 code/mca/tools/check_project_rules.py
git diff --check
git diff -U0 -- code/mca/console/ui/ecrans.py code/tests/test_console_ui.py
```

Codes 0, `OK`, aucun test sauté, aucune attente résiduelle ni exception de fermeture. Pas de changement d'API générée ou de relâchement de `TestSources`. Commit/push, puis arrêt du lot.

## 3. Étapes 3A et 3B — Nettoyage LAN puis diagnostic

### 3.1 Sujet A : run_action et faux bail

**Fichiers :** `code/mca/acceptance/gitops_lan.py` (seulement `run_action` et ses helpers internes), `code/tests/test_gitops_lan.py` (`EventRelay`, test de déconnexion et auxiliaires de son banc). `worker` et `control` de production restent inchangés.

1. Les tests unitaires de `run_action` vont dans une nouvelle classe `RunActionCleanup`, placée juste après `EventRelay`. Prendre `platform = lan.tables(VALUES)[STUDIO]`, ou les quatre arguments nommés du dataclass. Effacer les variables de pas à pas héritées sauf dans les cas qui en ont besoin. Doubler `lan.subprocess.Popen` et `transport.run` ; passer l'horloge par le nouveau paramètre `clock=` (conception §4.1), jamais par un patch global de `time.monotonic`. Aucun vrai SSH/processus pour les tests de chemins d'erreur. Les flux `StringIO`, retours `poll/wait` et réponses des probes sont explicites, pas des `Mock` implicitement vrais.
2. Rouge par l'API existante : sortie 143 ou 255 et annulation impossible, absence de `details['nettoyage']`. Autre rouge : échec d'event suivi d'un résultat terminal nettoyé, clé non concluante encore présente. Le cas d'annulation dont le probe lève un timeout doit montrer l'attente sautée ou l'erreur initiale remplacée avant correction.
3. **Avant toute correction**, réaliser aussi le rouge du banc décrit à l’étape 5 (délai de 1,5 s avec ancien bail). Ensuite appliquer la machine de décision du §4.1 de la conception. Aucun `setdefault` qui conserve un verdict provisoire, aucun simple `cancel → ok` assimilé à une preuve de nettoyage. Conserver les codes, la session, l'opération et la restitution de l'erreur d'origine.
4. Matrice déterministe à horloge factice, sans attendre réellement 65 s. Pour chaque JSON invalide (texte illisible ou JSON non objet), exiger session et contrôle ; pour marqueur inattendu et fin avant acquittement, exiger session et opération après lancement. Messages/codes initiaux conservés :

| Erreur d'action | Annulation / attente / résultat | Attendu |
|---|---|---|
| Sortie 143, puis 255 | Cancel en échec, résultat indisponible | Code public existant, `code_distant`, session et NON CONCLUANT |
| Même erreur | Cancel accepté, process fini, résultat nettoyé | Refus d'action conservé, pas de clé non concluante |
| Échec event | Cancel et résultat réussis | Aucun verdict provisoire NON CONCLUANT résiduel |
| Échec event | Cancel non nul, JSON invalide, ok faux, OSError, timeout | Attente toujours tentée ; erreur initiale conservée |
| Toute erreur | Cancel accepté mais attente expirée ou résultat absent/faux | NON CONCLUANT |
| Toute erreur | Cancel perdu mais résultat terminal nettoyé | Nettoyage confirmé, action toujours refusée |
| Annulation à t=0 puis seuil 65 s dépassé | Résultat final nettoyé/non nettoyé | Refus de délai, classification finale exacte |
| Résultat d'interruption déjà reçu | Transport ensuite indisponible | Preuve terminale conservée, code 130/143 préservé |
| Commande refusée / Popen échoue / préparation échoue après Popen | Doubles vérifiant les appels | Aucun nettoyage fictif avant lancement ; nettoyage après lancement ; signaux restaurés |

5. Recette du banc de déconnexion, dont la phase rouge est exécutée à l’étape 3 avant correction (conception §4.2, forme attendue à recopier) : **d'abord** ajouter au faux script de `WorkerIntegration.setUp` la lecture de `MCA_TEST_WORKER_EVENT_DELAY` (`time.sleep(float(os.environ.get('MCA_TEST_WORKER_EVENT_DELAY', '0')))` juste avant l'écriture de `1.json`, après l'installation du gestionnaire TERM) et la fixer à `'1.5'` dans l'environnement du seul test de déconnexion (`patch.dict` **et** `lan.Transport(BOOK, environ=…)`). Avec l'ancien code, constater le rouge déterministe `KeyError: 'nettoyage'` : c'est la reproduction de FastBookPro. **Ensuite** appliquer le correctif de `run_action` (étape 3). **Enfin** remplacer le bail accéléré par le témoin, ajouter l'assertion de l'appel `event` dans `seen`, restaurer module et témoin en `finally` avant `_resume_after_disconnect()`.
6. Ne rien changer à `helper_argv`, au faux `ssh` ni au `PATH` du banc : les autres tests de `WorkerIntegration` les utilisent déjà avec succès. La reconnexion garde ses helpers actuels, le bail nominal et une nouvelle session ; GO vérifié seulement après acquittement du nouvel évènement.
7. Les attentes du banc restent bornées ; en échec, ne récolter que ses propres processus.
8. Contrôler puis commiter/pousser :

```bash
(cd code/tests && PYTHONDONTWRITEBYTECODE=1 python3 -m unittest -v test_gitops_lan)
PYTHONDONTWRITEBYTECODE=1 python3 code/mca/tools/check_project_rules.py
```

### 3.2 Sujet B : diagnostic mono-Mac

**Fichiers :** `code/mca/tools/diagnostic_helper.py`, `code/tests/test_diagnostic_helper.py`, `docs/manuals/administrator/diagnostics.md`. Scripts shell, catalogue des identifiants et `test_plateforme.sh` inchangés.

1. Dans `ReportTests`, créer les fixtures sous `TemporaryDirectory` avec `patch.dict(os.environ, env, clear=True)` **avant** `Diagnostic()`. Tables séparées par espaces. `MCA_DIAG_ROOT`, receipt, répertoire d'applications, état et jeton factice pointent tous dans ce temporaire. Doubler budget/bridge, HTTP, Woodpecker et réseau du cluster ; tout appel non prévu échoue. Ne jamais consulter le dossier fixe `/tmp/diag-single-mac`, `/Applications` ou un jeton hérité.
2. Rouge par `collect(parcours)` existant : substituer les couches sans rapport, garder les vraies couches gouvernance/démonstration et `finish`, fournir les JSON du shell. Prouver le pending mono-Mac et l'appel distant inutile. Pas de `TypeError` dû à une nouvelle signature utilisé comme rouge.
3. Implémenter §5.2 de la conception. Ne pas changer `remote_platform` ou `master_layer` pour masquer une panne. `demonstration_layer` garde la suite navigateur/jeton/réseau hors du garde `self.api`.
4. Couvrir chaque ligne de la matrice §5.1 et, en particulier : deux adresses de pair absentes ; lien local présent/absent ; second pair joignable et troisième éteint ; master distant inaccessible ; gouvernance inconnue ; table absente/locale seule ; tous emplacements partagés ; conflit d'identité ; SSH prêt mais HTTP muet ; collecte LAN manquante/expirée ; dossier distant absent ; arrêt local avec et sans parcours LAN. Copier les **vrais** libellés de `lan_peers_check`, pas des paraphrases de fixtures.
5. Vérifier à la fois `constats`, `solutions`, `non_releves`, verdict global et liste exacte des pairs sondés. Le cas slave exerce réellement `master_layer` avec transport doublé ; un mock de cette méthode ne prouve pas le maintien d'une panne.
6. Mettre à jour les paragraphes et lignes `commits-mac-decales` et `reseau-local-pair` du manuel. Aucun ajout/suppression d'identifiant. Distinguer « absence constatée » de « non sondé car API locale indisponible ».
7. Contrôles de fin du sujet :

```bash
(cd code/tests && PYTHONDONTWRITEBYTECODE=1 python3 -m unittest -v test_diagnostic_helper)
/bin/bash code/tests/test_plateforme.sh
PYTHONDONTWRITEBYTECODE=1 python3 code/mca/tools/check_project_rules.py
git diff --exit-code "$MCA373_BASE" HEAD -- code/tests/test_plateforme.sh
git diff --exit-code HEAD -- code/tests/test_plateforme.sh
git diff --check
```

`test_catalogue_exact` est compris dans `test_diagnostic_helper`. `test_console_catalogue` n'est pas rejoué ici : le catalogue de commandes n'est pas touché depuis le lot 1. Exiger codes 0 et les sorties réellement produites, sans nombre fixé. Un écart avec le banc shell se corrige dans le helper ou ses fixtures nouvelles, jamais en assouplissant `test_plateforme.sh`. Commit/push du sujet.

## 3.3 Lot 3C — préparation automatique des dépendances de contrôle

Ce lot implémente design.md §8. Il est indépendant des corrections de TestScreen et se place **avant le lot 2 encore à faire**, puis validation 4. Si le lot 2 a déjà été terminé entre-temps, conserver ses preuves et faire seulement 3C. Une seule session peut faire 3C, commit/push, puis 2, commit/push, avec un seul compte rendu. Aucun rejeu de 1A/1B/3A/3B.

### 3.3.1 Périmètre fermé : neuf fichiers

| Fichier | Modification |
|---|---|
| `bin/check_all.sh` | Déclaration écran obligatoire et indicateur interne ; retrait des sauts ; aide/en-tête exacts |
| `code/mca/tools/console_venv.sh` | Vérification complète et préparation ; résolveur existant compatible |
| `code/mca/tools/lancer_controles.py` | Préparation surveillée sous le verrou, affectation du Python et sorties propres |
| `code/tests/test_console_venv.sh` | Matrice des candidats, versions et installation factice |
| `code/tests/test_lancer_controles.py` | Préparation, verrou, interruption, câblage réel de check_all sur copie jetable |
| `docs/testing/strategy.md` | Parcours complet/ciblé et preuves de préparation |
| `docs/manuals/commands/all-commands.md` | Seulement les lignes de check_all et tests d'écran au §7, sans changer ancres/index/YAML |
| `docs/architecture/inventory.md` | Seulement la ligne du lanceur de contrôles |
| `docs/manuals/administrator/operating-principles.md` | Seulement le passage des contrôles de console |

Ne pas modifier l'installateur `bin/console_mca.sh`, `setup_mca.sh`, les requirements, la carte des tests, la sélection YAML, les règles, l'UI ou les fichiers MCA-325 dans ce lot. Aucun nouveau module Python à inscrire dans l'inventaire. Les anciennes interdictions de toucher bin/ concernent les anciens lots ; cette liste autorise exactement check_all pour 3C.

### 3.3.2 Ordre et preuves

1. Relever le SHA de départ de 3C, les refs main/MCA-325 et les diff pertinents ; lire design.md §8 et les fonctions existantes. Vérifier Python >= 3.11 et shellcheck disponibles. Les paquets de console ne sont **pas** requis pour les bancs factices de 3C : ne pas bloquer ce lot sur un venv absent.
2. Ajouter d'abord dans les tests d'ordonnanceur un banc qui copie le **vrai** check_all dans un projet jetable, intercepte les commandes externes et substitue un ordonnanceur factice qui enregistre les arguments et simule le verdict actuel. Le cas sans venv doit exiger la présence du contrôle écran et la demande de préparation : rouge sur le shell actuel qui les omet, pas sur l'absence d'une nouvelle API. Aucun lancement de la suite complète du vrai dépôt.
3. Ajouter les fonctions du helper selon les contrats §8.2. Garder les tests du résolveur existant. Étendre le banc shell pour exercer les versions réelles lues par la fonction : exécuter son Python de vérification contre des métadonnées factices contrôlées dans un processus jetable (wrapper vers le vrai Python, metadata et import Textual simulés), pas un faux Python qui renvoie toujours 0. Inclure un mauvais pin **autre que Textual**. L'installateur factice journalise ses appels et peut laisser un environnement conforme, incomplet ou une erreur.
4. Ajouter la préparation à l'ordonnanceur et brancher check_all selon §8.3. Les tests d'ordonnanceur utilisent leur verrou privé, helper/installateur factices, petits modules unittest et chemins avec espaces. Exercer l'intégration au verrou avec deux processus réels et des marqueurs de synchronisation, puis la gestion des signaux avec un installateur factice et son descendant. Attentes bornées, nettoyage en finally ; aucun sleep long servant de preuve. Ne pas utiliser le verrou machine par défaut dans ces tests.
5. Mettre à jour les quatre documents au même commit. Rechercher les mentions devenues fausses dans le périmètre ; ne pas réécrire le paragraphe YAML ni les sections MCA-325.
6. Exécuter les contrôles ci-dessous, relire le diff depuis le SHA de départ de 3C, commiter et pousser. Poursuivre directement le lot 2 si prévu par le prompt, sans attendre la transcription des preuves sur main.

### 3.3.3 Matrice obligatoire

| Cas | Assertions utiles |
|---|---|
| Clone neuf, origine SSH, aucun venv | Installateur local appelé une fois, validation après installation, contrôle écran déclaré et lancé avec le Python retenu |
| Venv local conforme, réseau indisponible | Aucun appel installateur/pip ; contrôle écran exécuté |
| Paquet manquant, mauvais pin non-Textual, import Textual cassé | Détection ; une réparation locale ; seconde vérification obligatoire |
| Venv local incomplet sans Python | Tentative locale ; pas de repli qui masque l'échec |
| Installateur non nul ; installateur 0 mais venv toujours invalide | Code non nul, diagnostic conservé, aucune suite et aucun verdict vert |
| Variable explicite valide/invalide et priorité du local | Priorités conservées ; externe valide en lecture seule ; externe choisi invalide refusé sans modification/repli |
| Origine locale conforme ou défectueuse | Réutilisation si conforme ; sinon préparation du clone, origine inchangée |
| Helper : requirements absent/vide, Python trop ancien | Refus explicite ; aucun faux résultat conforme |
| Résultat de préparation absent/malformé/Python inexécutable | Ordonnanceur en échec, pas de découverte ni de contrôle lancé |
| Module écran absent | Erreur avant installation ; pas de mention « pas encore écrits » |
| Deux contrôles simultanés | Second en attente ; aucune préparation concurrente ; une seule installation, puis réutilisation |
| SIGINT et SIGTERM pendant préparation | Code 130 conventionnel, installateur et descendant arrêtés/récoltés, aucun test lancé, verrou réacquis ensuite |
| Modes normal, séquentiel et ciblé | Préparation avant découverte/sélection ; Python transmis ; ciblé reste ciblé, repli complet existant conservé |
| Python système absent/trop ancien | Diagnostic de prérequis, code non nul, aucune installation ni ordonnanceur lancé |
| Aide et option invalide | Codes 0/2 ; zéro préparation, réseau ou installation |
| Ordonnanceur sans --prepare-console | Contrat générique inchangé, y compris les sauts volontairement présents dans ses fixtures |

Deux couches sont nécessaires : preuve du câblage du **vrai shell** sur copie jetable, et preuve du **vrai ordonnanceur** avec ses petits contrôles factices. Un ordonnanceur factice seul ne prouve ni verrouillage ni lancement réel des tests. Une fixture qui préinstalle toujours le venv ne prouve pas le clone neuf.

### 3.3.4 Contrôles ciblés à copier

Dans `/bin/bash`, racine du clone d'exécution ; vérifier le code de chaque commande et arrêter sur échec :

```bash
export PATH=/opt/homebrew/bin:$PATH
export PYTHONDONTWRITEBYTECODE=1
python3 -c 'import sys, tomllib; assert sys.version_info >= (3, 11)'
/bin/bash -n bin/check_all.sh
/bin/bash -n code/mca/tools/console_venv.sh
/bin/bash -n code/tests/test_console_venv.sh
shellcheck bin/check_all.sh code/mca/tools/console_venv.sh code/tests/test_console_venv.sh
/bin/bash code/tests/test_console_venv.sh
(cd code/tests && python3 -m unittest -v test_lancer_controles test_check_all_cibles test_console_catalogue)
python3 code/mca/tools/check_project_rules.py
git diff --check
```

Attendus : tous codes 0 ; verdict shell contenant RÉUSSISSENT ; unittest OK sans saut des nouveaux cas ; règles CONFORMES. Le catalogue est pertinent car all-commands est lu par le code ; les tests ciblés protègent la sélection modifiée en amont. Aucun test du lanceur console non modifié à rejouer, aucun test YAML/LAN/diagnostic ni UI au titre de 3C. **Aucun vrai bin/check_all.sh ici** : les lancements sur copies et petits modules factices ci-dessus sont des tests ciblés du lanceur. Le complet réel reste au lot 4 sur l'arbre final.

La validation 4 exigera la preuve de la préparation/réutilisation affichée par check_all et l'exécution réelle des écrans, en plus de la matrice factice. Aucun venv réel supprimé pour fabriquer un « clone neuf ». Le défaut d'absence est prouvé dans les fixtures ; le complet final utilise l'environnement du banc autorisé.

## 4. Lot 4 — Preuve d’atelier et remise indépendante

### 4.1 Périmètre et acquis

La transmission du prompt §8 autorise le banc d’atelier décrit ici ; la préparation documentaire ne l’exécute pas. MCA-373 n’attend pas la branche MCA-325. Le premier ticket prêt se valide avec `main` ; le second intégré devra valider la combinaison. Si du code MCA-325 entre dans `main` avant ce passage, examiner ce nouveau contexte : ne pas ignorer du code déjà intégré et ne pas conclure sur un arbre ancien.

Code livré : `84292e13fae5b90887f909a89ceacce428774c92`, base `f6609788e34b9a72997abf80de4dc31fec8313e1`. Cadrage de code historique : `1581ff4eeeb44095243e0939076b1d91374d12dd` ; le commit publiant le présent lot devient `MCA373_CADRAGE_ATELIER`. Ne rejouer aucun lot de code. Preuve transmise du clone : 2 001 tests OK, dont 340 Textual, un test de signature sauté ; YAML réel OK, neuf cas internes annoncés. L’extrait de carte transmis porte le SHA-256 `a4b0b0f10e5f91def4fb84e4743a9b197cd1acbfc73579d716f383454d204366`. Ce hash est déclaré par l’exécuteur, non recalculé ici. Les journaux de signature sont mentionnés mais leur résultat ne figure pas dans l’extrait reçu : ne pas inventer leur succès. Aucun nouveau test de signature ni installation cryptography demandé dans ce lot.

Atelier exact : `/Users/fire/code/projects/arm/mca`, machine `scutil --get LocalHostName` = `FastBookPro`. Mac-001.lan est l’autre nom rapporté de ce Mac, pas la preuve d’un autre banc. Seule une session à laquelle l’utilisateur confie cet atelier disponible peut exécuter le lot. L’agent MCA-325 conserve son propre dossier ; si cet atelier lui sert actuellement, ne pas y agir. Aucun accès au clone de l’ancien exécuteur, même pour récupérer ses journaux.

### 4.2 Préflight, références et bascule réversible

1. Lire les règles et le présent cadrage depuis un **clone de suivi neuf**, créé dans un répertoire `mktemp -d /tmp/mca373-atelier-followup.XXXXXX`, cloné depuis `ssh://fire@macstudio1:2222/fire/mca.git`, branche `main`. Ne pas réutiliser le dossier d’un autre agent. Exporter dans chaque shell `PATH=/opt/homebrew/bin:$PATH` et `PYTHONDONTWRITEBYTECODE=1` ; exiger Python >= 3.11, shellcheck et moteur container déjà disponibles. Aucun outil global à installer.
2. Dans ce clone, relever les SHA `origin/main` et `origin/mca-373-portabilite-controles`. La tête MCA-373 doit rester celle ci-dessus. Comparer le main courant au cadrage historique par `git diff --name-only 1581ff4eeeb44095243e0939076b1d91374d12dd origin/main`. Des changements limités au suivi `issues/` ne remettent pas en cause le complet. Tout changement supplémentaire est à examiner avant lancement ; s’il change le code destiné à l’intégration, rendre le constat précis, sans fusion improvisée. `git merge-tree --write-tree origin/main 84292e13fae5b90887f909a89ceacce428774c92` doit réussir ; conserver son code et son arbre. Aucune collecte répétée de la tête mouvante MCA-325 nécessaire.
3. Dans l’atelier disponible, relever hostname, LocalHostName, `pwd -P`, branche, HEAD, upstream, `git status --short`, `git log @{u}..` si upstream, et `git ls-files --others --exclude-standard`. Conserver ces résultats dans un nouveau dossier ignoré `.local/state/mca373-atelier-<horodatage>/`. Ne pas lire les secrets. Vérifier que tous les fichiers suivis et l’index sont propres, aucune opération Git en cours, aucun commit local non publié. Si travail suivi présent ou propriétaire concurrent : arrêt avant bascule, sans stash, reset ou commit du travail d’autrui. Les seuls artefacts non suivis tolérés pour ce lot sont les préexistants sous `skills/system/` et `.DS_Store` ; les conserver tels quels.
4. Conserver la branche et le SHA d’entrée. Fetch explicite de la forge autorisée (remote existant correspondant à cette URL, jamais banc-local) et vérifier la présence du SHA livré. Préparer **avant** la bascule une restauration sur sortie normale, erreur et interruption : retour à la branche d’entrée, ou au SHA d’entrée si déjà détaché, sans option de forçage. Refuser la restauration automatique si un travail suivi inattendu apparaît ; le signaler et préserver ce travail. Ne jamais effacer un fichier pour réussir la restauration.
5. `git switch --detach 84292e13fae5b90887f909a89ceacce428774c92` dans l’atelier ; aucune branche avancée ni fusion. Vérifier HEAD, index et fichiers suivis propres. Conserver les artefacts d’agent, toutes les images et les données locales réelles : aucun nettoyage préparatoire, téléchargement d’image ou copie synthétique de l’atelier.

### 4.3 Contrôle réel dans le dossier d’atelier

Il s’agit du **premier contrôle complet dans ce dossier sur le code corrigé**, pour prouver la portabilité dans cet environnement ; ce n’est pas un rejeu du clone temporaire. Ne pas ajouter de suites ciblées avant ou après ce complet sauf échec nouveau à analyser. Pas de campagne manuelle MCA-350, de faux SSH réel ou de changement de plateforme.

Dans `/bin/bash`, à la racine de l’atelier, `MCA373_PROOF` désigne le dossier de preuves créé au préflight :

```bash
export PATH=/opt/homebrew/bin:$PATH
export PYTHONDONTWRITEBYTECODE=1
unset MCA_TEST_CONTROLLER_IMAGE MCA_VENV_CONSOLE
python3 -c 'import sys, tomllib; assert sys.version_info >= (3, 11)'
container image list > "$MCA373_PROOF/images-before.txt"
L="$MCA373_PROOF/check-all.log"
if MCA_ETAT_FICHIER="$MCA373_PROOF/test-state.json" bin/check_all.sh >"$L" 2>&1; then
    MCA373_RC=0
else
    MCA373_RC=$?
fi
printf 'EXIT=%s LOG=%s\n' "$MCA373_RC" "$L"
grep -E 'ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran |^OK|SAUTÉS' "$L"
```

Vérifier séparément chaque prérequis et son retour, ne pas continuer après un prérequis absent. L’installation/réparation **locale** de `.local/venv-console` par la procédure du projet est couverte par le prompt transmis, seulement si nécessaire au contrôle ; aucun venv extérieur, nouvelle version ou installation globale. Exiger code 0, verdict complet vert, Textual réellement exécuté et YAML réel sans sélection manuelle. Conserver le journal et la carte JSON `.local/test-tmp/carte-des-tests.json` dans le dossier de preuves avant toute autre commande de tests. Lire les résultats/sauts de la carte, la provenance du venv dans le journal et les versions épinglées via `console_venv_verifier` du code testé. Le résultat du sélecteur peut être relevé sans relancer la suite YAML. En cas d’échec : conserver la preuve ; aucun correctif de code autorisé par ce lot.

### 4.4 Diagnostic et restauration

Lire `cluster-health` avant cette phase ; seule sa commande initiale de diagnostic est pertinente ici. Retirer toute surcharge `MCA_ETAT_FICHIER` pour lire l’état réel, puis exécuter une seule fois `bin/platform_mca.sh diagnose --json` dans l’atelier corrigé et conserver sortie et code. C’est le diagnostic autonome, sans `--peer` ni parcours LAN. Aucun démarrage, réparation, Day-0, contrôle complet de cluster ou modification de gouvernance pour fabriquer du vert. Les sondes intégrées à ce diagnostic sont autorisées ; aucun SSH manuel vers un pair.

Vérifier le contrat mono-Mac : pour un master autonome, un pair absent est informatif ; pour un slave dépendant d’un master distant, une absence de master reste une vraie panne. Une API indisponible ou une gouvernance inconnue ne doit pas être présentée comme une preuve de pairs absents correctement sondés. Le verdict global peut signaler une vraie panne locale hors ticket : conserver sa cause et distinguer le comportement corrigé observé d’un diagnostic entièrement vert. Ne pas transformer artificiellement ce banc en master autonome. Si le contexte ne permet pas de prouver une assertion, la noter non observable sur ce banc ; les matrices unitaires déjà acquises ne se rejouent pas.

Restaurer la branche/le SHA d’entrée dès les contrôles terminés, même en cas d’échec. Comparer l’état Git à l’état initial : aucun changement suivi, artefacts préexistants conservés, aucune avance créée sur une branche. Le venv éventuellement préparé et les preuves sont les seuls ajouts locaux attendus ; les caches temporaires normaux des contrôles restent ignorés. La plateforme n’a pas été modifiée, donc aucun cycle arrêt/démarrage à réaliser. Si le statut initial comportait des artefacts non suivis tolérés, annoncer « état initial rétabli » et leur liste, pas « status vide ».

### 4.5 Suivi et remise avant fusion

Dans le clone de suivi sur `main`, écrire une entrée dans `comments.md` avec l’accord transmis, machine, atelier, SHA, commande et code de chaque contrôle, image retenue, provenance/pins du venv, totaux, sauts, diagnostic et restauration. Les résultats utiles à la reprise doivent être dans le fil, pas seulement dans un chemin local. Les journaux complets restent conservés dans l’atelier ; ne pas commiter d’archive, de secret ou de fichier `.local/`. Distinguer les preuves rapportées du clone et celles réellement exécutées dans l’atelier.

Relire les critères et cocher uniquement ceux couverts par les preuves et la revue. Le dernier critère n’attend plus MCA-325 non intégré ; il reste ouvert si la preuve d’atelier échoue ou manque. En cas de succès, annoncer « prêt pour fusion sur accord », conserver l’issue dans `present/` avec `in progress`. Aucun merge, déplacement dans `past/`, suppression de branche, nouveau ticket ou modification d’MCA-325.

Seuls `issue.md` et `comments.md` d’MCA-373 peuvent être modifiés par l’exécuteur dans le clone de suivi. Contrôle documentaire des règles, `git diff --check`, commit `MCA-373 : valider le dossier atelier` (ou constat précis d’échec), push immédiat sur main. Si main avance pendant la session, repartir dans un nouveau clone main propre et y reporter seulement les modifications de suivi relues, sans écraser les entrées concurrentes ni réécrire l’historique. Fin : clone de suivi propre et `git log @{u}..` vide ; atelier restauré, états initiaux et finaux explicités. Ne relancer aucun test de code pour ces documents.

## 5. Correspondance entre demandes et preuves

Le superviseur vérifie ces huit lignes avant de cocher les huit critères de la fiche. Un nom de test seul ne prouve pas son résultat : joindre SHA, commande, code retour et assertions réellement exécutées.

| Critère de la fiche, dans son ordre | Session | Preuve exigée |
|---|---|---|
| Artefacts d'agent | 1A | Mini-index : deux artefacts ignorés, skill extérieure et fichier forcé refusés ; règle publiée |
| Images locales | 1B | Matrice du sélecteur et hash indépendant ; YAML réel sans variable, montage courant |
| Cycle de vie de TestScreen | 2 | Matrice §2.2 sur Textual compatible, aucun saut ; fermeture réelle synchronisée |
| Nettoyage de run_action | 3A | Matrice §3.1 : erreur initiale et session conservées, preuve terminale distincte du cancel |
| Faux bail de déconnexion | 3A | Rouge avant correctif, puis évènement observé après délai, copie restaurée et reconnexion |
| Diagnostic mono-Mac | 3B | Matrice §5 de la conception, catalogue et banc shell inchangés |
| Dépendances du contrôle complet | 3C | Matrice §3.3.3, préparation sous verrou, échecs explicites et écrans réellement joués au complet final |
| Intégration et atelier | 4 | Compatibilité avec main, complet acquis du clone et première preuve du dossier FastBookPro ; combinaison à la charge du second ticket intégré |

Pour chaque fichier annoncé inchangé, comparer **la base et HEAD**, puis HEAD et le répertoire de travail. Un `git diff` sans base après commit ne prouve que l'absence de modification non commitée ; il ne prouve pas que la branche a respecté son périmètre. Le superviseur relève aussi `git diff --name-only "$MCA373_BASE" HEAD` sur la branche de code.
