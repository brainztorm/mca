# Recherche — revue contradictoire d'MCA-373

Ce document confronte les propositions initiales au code de `main` à `ecf3285d`, aux six documents d'MCA-325 et aux sources publiées de Textual 8.2.8. La mise à jour documentaire d'MCA-325 à `e1a32c66`, reçue pendant la revue, est prise en compte ; elle ne change aucun code.

## 1. Méthode et limites

Revue de Codex (GPT-6), seul au premier plan, dans son propre clone neuf `/tmp/mca-373-revue.S2icL2`, créé depuis `ssh://fire@macstudio1:2222/fire/mca.git`. Aucun accès au dossier d'atelier `/Users/fire/code/projects/arm/mca`, à un autre clone, au remote `banc-local`, aux secrets ou au cluster. Aucun correctif applicatif exécuté. Les contrôles documentaires réellement exécutés sont consignés dans `comments.md` ; le contrôle complet est exclu de cette revue.

Le journal `/tmp/check.SwxGQB`, la présence de cinq images sur FastBookPro et les artefacts ACP sont des observations rapportées dans l'entrée précédente du fil, pas des mesures refaites ici. Le symptôme `KeyError: 'nettoyage'` ne prouve pas à lui seul quel chemin temporel a été emprunté. Les causes possibles ci-dessous résultent de la lecture des chemins d'exécution ; leur reproduction déterministe appartient à l'implémentation future.

MCA-325 se trouve dans `future/` sur ce `main`, avec `question`. Les revues jusqu'à `de74eb05` sont documentaires. Seule `origin/mca-325-console-sortie-rapide` est présente dans le clone lors du relevé ; aucune branche `mca-325-finitions-console` n'est encore disponible pour une comparaison d'implémentations. On peut comparer les contrats, pas garantir par avance une fusion sans conflit.

## 2. Sujet 1A — Outillage d'agent

`check_project_rules.py:fichiers_visibles` (120–126) utilise `git ls-files --cached --others --exclude-standard`. `/skills/system/` ignore récursivement les deux artefacts rapportés, `run-workflow/SKILL.md` et `run-workflow/references/api.md`, et les autres fichiers non suivis sous ce sous-arbre. Cette règle ancrée ne masque pas `skills/autre/SKILL.md`. Un fichier déjà suivi reste contrôlé même si son chemin est ignoré ensuite.

Le choix ciblé est bon ; ne modifier ni le contrôleur de règles ni sa liste fermée. Il manque un cas sur `references/api.md` et un cas de fichier forcé dans l'index. Aucun inventaire universel des fichiers créés par toutes les versions d'Antigravity ACP n'est établi : l'affirmation initiale « tous les artefacts ACP » doit rester limitée au sous-arbre observé. Un nouveau chemin serait un constat, pas une permission d'ignorer `/skills/`.

## 3. Sujet 1B — Images locales

### 3.1 Référence réelle du hachage

Les fonctions `controller_source_hash` et `controller_local_image_ref` citées initialement **n'existent pas** sur le `main` examiné. Le contrat réel est `hash_files`, `files_for controller`, `hash_for`, `local_ref`, dans `bin/offline_images_download_script_kiac_mca.sh:65–89`. L'ordre proposé des quatre fichiers et l'algorithme Python sont néanmoins corrects : chemin relatif UTF-8, LF, octets bruts, sans séparateur supplémentaire, SHA-256 tronqué à seize caractères.

Un calcul de lecture seule, reproduisant le flux de `hash_files` sur les quatre sources de ce clone, donne `2b6ef9b3885ad0e60054e4ea2edd012ade92a9c5be35ee24e5c3ff34f757015b`. Le tag attendu est donc bien `src-2b6ef9b3885ad0e6`. Aucune liste d'images de l'atelier n'a été interrogée ici.

### 3.2 Replis et preuves manquantes

- `run_yaml_suite` monte le `code_dir` courant en lecture seule dans `/mca-code`. Une image antérieure peut donc servir d'environnement Python : les sources testées restent celles du clone. Ce n'est pas une preuve que l'image a été reconstruite avec ces sources.
- Le verrou contient `LOCALIMAGE`, `SRC` et des chemins `SRCFILE`, **pas les empreintes individuelles du Dockerfile et du verrou pip**. Lire seulement `LOCALIMAGE controller` ne prouve pas la compatibilité du runtime. Le plan initial accepte cette image même après modification locale du Dockerfile, avant d'atteindre le repli Git censé la refuser.
- Le test proposé du hash calcule sa référence attendue avec la fonction qu'il teste : il ne détecte pas un ordre erroné ou l'oubli d'un LF. Il manque une référence indépendante et les cas `origin/main`, verrou absent/invalide/périmé, verrou pip modifié, normalisation et erreurs de lecture.
- Le plan annonce quatre nouveaux tests et en donne trois. Le premier échec annoncé est `NameError`, pas une reproduction fonctionnelle. Les assertions existantes MCA-288 et `self.run.call_count == 1` restent des contraintes valides.
- Le choix de `Popen` pour lire Git évite de traverser le mock de `subprocess.run`, mais ne prouve pas l'absence de sous-processus. Le helper proposé laisse un processus Git non récolté en cas de timeout. Les nouveaux tests doivent interdire explicitement tout Git dans les chemins simples et doubler le helper dans les autres cas.
- Une lecture `cat-file` peut déclencher la récupération d'un objet manquant dans un clone partiel. Le contrat hors ligne doit employer `--no-lazy-fetch`, décrit dans la [documentation officielle de Git](https://git-scm.com/docs/git), et ne pas relancer sans cette option si elle n'est pas reconnue.

La conception révisée conserve les priorités, en conditionnant le repli automatique du verrou à une base Git identifiée et compatible. Le comportement historique du candidat unique et du choix explicite reste distinct, avec le contrôle PyYAML réel existant.

## 4. Sujet 2 — Fermeture de TestScreen

Sources primaires consultées pour la version épinglée : [App](https://raw.githubusercontent.com/Textualize/textual/v8.2.8/src/textual/app.py), [Widget](https://raw.githubusercontent.com/Textualize/textual/v8.2.8/src/textual/widget.py), [MessagePump](https://raw.githubusercontent.com/Textualize/textual/v8.2.8/src/textual/message_pump.py). Aucun venv d'un autre clone n'a été lu.

`App._prune` poste aux nœuds demandés et marque les descendants ; la propagation aux enfants et l'attente de leur fin passent par `Widget._message_loop_exit`. Les enfants imbriqués peuvent disparaître avant leur conteneur direct. Compter seulement `TestScreen.children` ne prouve donc pas la présence de `#carte-texte`, `#texte-question` ou `#quitter-test`. Le minuteur appelle directement `rafraichir_haut`, qui utilise aussi ces descendants.

`MessagePump._process_messages` met `is_running` à faux avant la destruction des descendants ; la propriété est vraie pendant `on_mount`. `is_attached` devient également faux quand l'application a demandé sa sortie. Le cycle de vie public de **l'écran** fournit donc une garde plus précise qu'un comptage de widgets. Un callback synchrone protégé sur la boucle UI ne cède pas la main entre cette garde et ses recherches.

`call_from_thread` transmet le résultat ou l'exception du callback. Le plan initial rend pourtant `True` même si le callback a été abandonné : `demander_depuis_fil` peut alors attendre une question qui n'a jamais été affichée. Lire le DOM dans `jouer`, depuis le worker, est également inutile. Enfin, supprimer artificiellement `#haut` sur un écran vivant puis tenter une sortie par ses boutons ne reproduit pas un démontage : le test peut attendre `fin`, que sa propre garde empêche désormais d'exécuter.

Solution retenue : garde de cycle de vie sur la boucle UI, retour booléen fidèle, aucun rattrapage général de `NoMatches`, et banc de véritable démontage synchronisé. `is_running`, `is_attached` et `NoMatches` sont déjà des attributs/noms acceptés par `TestSources` et le catalogue ; pas de modification de `api-textual.md`.

## 5. Sujet 3A — Annulation et bail

`run_action:345–431` présente bien une incohérence de détails lors d'une sortie principale non nulle. Le correctif initial par `setdefault` est toutefois insuffisant :

1. `probe('event')` pose déjà `nettoyage='NON CONCLUANT'` dès une réponse non nulle ; une annulation et un nettoyage réussis ensuite ne retirent jamais cette valeur.
2. `probe` ne traduit pas `TimeoutExpired` ou `OSError`. Si le contrôle d'annulation lève l'une de ces exceptions, le bloc de nettoyage n'attend plus le processus et peut remplacer l'erreur initiale.
3. `control('cancel')` ne fait qu'écrire une demande et rendre `ok`. La fin du client SSH ne démontre pas, seule, le nettoyage du processus distant ; `control('result')` et `nettoyage_termine` fournissent la preuve déjà disponible dans le protocole.
4. Le test proposé construit `Platform` avec trois arguments alors que ses champs sont `name`, `address`, `alias`, `directory` : il échoue en `TypeError` avant d'atteindre le défaut.
5. Activer le bail court après la seule existence de `1.json` laisse la course entre cette écriture, l'émission du marqueur et sa lecture par le parent. Une pause CPU peut dépasser la seconde dans cette fenêtre. La reconnexion sous bail nominal est une bonne correction, mais la restauration doit être dans un `finally`.

La révision établit le résultat du nettoyage après les tentatives, conserve les codes d'action et synchronise le faux bail sur l'observation effective de l'évènement par le parent, sans changer le bail de production.

## 6. Sujet 3B — Diagnostic autonome

`table()` découpe les entrées avec `split()` : elles sont séparées par des **espaces**, pas des virgules. Les fixtures initiales donnent donc une seule clé, provoquant des constats `non-reconnu` à la place de pairs. Autres écarts vérifiés :

- Le vrai libellé partagé est `emplacement partagé avec cette plateforme : autre machine non branchée`, pas `même emplacement partagé…`.
- Sans adresse de lien direct, le vrai détail commence par `lien direct absent : ce Mac n'a aucune adresse sur le réseau de `.
- La sélection `peer_check is None` relance encore des SSH sans preuve LAN, contrairement au contrat annoncé « uniquement les pairs effectivement relevés ».
- `if not self.api: return` supprime tout constat LAN quand la plateforme est arrêtée ; filtrer uniquement `demonstration_layer` évite des SSH mais n'assure pas l'information demandée.
- Le déclassement en `info` n'était pas conditionné à un master autonome connu. `master_layer` doit rester prioritaire pour un slave, et une gouvernance inconnue ne doit pas être déclarée autonome.
- Un parcours LAN avec table absente, aucun contrôle de pair, ou seulement des emplacements partagés peut ne produire aucun obstacle. Il faut un constat explicite sans inventer un nouveau numéro de catalogue.

`test_plateforme.sh` utilise le collecteur réel avec outils factices. Son cas « pair non déclaré » exige toujours `non_releves` ; ses cas master inaccessible, SSH connecté mais bloqué et budget restent à conserver. `test_catalogue_exact` compare exactement les identifiants du manuel et du code. Aucun changement du script de tests ni des scripts de plateforme n'est nécessaire pour exprimer les corrections proposées.

## 7. MCA-325 : séparation des responsabilités, pas garantie anticipée

| Fichier partagé | MCA-373 | MCA-325 et interaction à contrôler |
|---|---|---|
| `ecrans.py` | `TestScreen.appeler`, `jouer`, `rafraichir_haut`, prédicat de cycle de vie adjacent | B touche les workers, la sortie confirmée, les navigateurs et `on_unmount`. Sa préparation doit laisser `fin` agir tant que l'écran vit. Les deux corrections partagent cette sémantique. |
| `test_console_ui.py` | Nouveaux tests dans `TestEcranTestQuestions`, après `test_q_et_ctrl_q_quittent_au_clavier_seul` | B et C testent aussi les questions, les sorties et les rendus. La réservation manquait jusqu'à `de74eb05` ; `e1a32c66` réserve explicitement cette classe à MCA-373. |
| `all-commands.md` | Paragraphe de suite YAML en §7, ligne 645 à `ecf3285d` | A et C modifient d'autres paragraphes ; faible risque textuel, mais les insertions déplacent les numéros. |

La promesse initiale « zéro recouvrement fonctionnel » est fausse. Des limites de méthodes et un contrôle du diff réel sont utiles ; des numéros de lignes immuables ne constituent pas une réservation opposable à l'autre ticket.

À `e1a32c66`, MCA-325 exclut explicitement les quatre méthodes de TestScreen et les fichiers de recette/diagnostic réservés à MCA-373 ; il réserve aussi `__init__` et `on_mount`, que la présente révision n'a plus besoin de modifier. Son lot B conserve `fin` actif pendant la préparation de sortie et recense maintenant le quatrième site de fermeture `TestScreen.lancer_quitter_apres_la_fin`. La séparation documentaire est donc renforcée, sans preuve d'intégration de code à ce stade. Son nouvel arbitrage 3 porte sur les sondes redondantes de la console et sur le panneau Arrêter, dans les scripts et `plateforme.py` interdits à MCA-373. Il reste à traiter dans MCA-325 ; aucune de ses options n'est décidée par cette revue. Les durées annoncées par cet autre dossier ne sont pas des mesures réalisées ici.

Le pipeline `git merge-tree BASE A B | grep -E '^<<<<<<<' ...` ne prouve rien : la forme historique peut sortir avec code 0 malgré un conflit, ses marqueurs sont dans un diff et peuvent commencer par `+<<<<<<<`, et une erreur de Git peut être masquée. La forme `git merge-tree --write-tree A B` donne un code exploitable ; 0 = fusion textuelle possible, 1 = conflit, autre = erreur. Elle n'actualise ni branche ni index, mais écrit des objets Git. Le contrôle s'effectue aussi contre le `main` courant et doit être refait si une tête change.

## 8. Qualité des instructions initiales

À retirer : chiffres fixes de tests/commits, temps de réalisation promis, échec rouge sur API inexistante, fichiers temporaires partagés `/tmp/mca373-*.md`, orchestration autorisée par défaut dans le prompt, clone automatique depuis un atelier interdit, lecture automatique de son venv, règle `PROJECT_RULES.md` placée sur la branche de code, contrôle complet vert acceptant des écrans sautés, validation de l'atelier seulement après fusion.

Pendant cette revue, la commande demandée `python3 -m unittest test_console_catalogue` a réellement échoué à l'import : le PATH minimal résout `/usr/bin/python3` (3.9), sans `tomllib`. `/opt/homebrew/bin/python3` existe déjà et annonce 3.15.0. Les prompts doivent préparer le PATH du shell et vérifier Python ≥3.11, pas seulement remplacer `rg` par `grep`. Aucun paquet n'a été installé ; le résultat du contrôle relancé avec l'interpréteur existant est consigné au fil.

La stratégie révisée donne des contrats et matrices vérifiables, des chemins d'édition par symbole, des prérequis explicites, un prompt commun autonome et les instructions de chaque lot. Une preuve manquante reste manquante ; aucune exécution ni garantie d'intégration n'est déduite de cette revue.

## 9. Contre-vérification sur l'atelier FastBookPro (16/11/2026)

Seconde vérification menée par Claude (Opus 5.5), au premier plan, dans le dossier d'atelier `/Users/fire/code/projects/arm/mca` ouvert par l'utilisateur pour cette tâche, `main` à `37b86aae` (code identique à `ecf3285d`). Lecture seule du code, du journal `/tmp/check.SwxGQB`, des sources Textual 8.2.8 installées dans `.local/venv-console` et des images locales ; aucun code modifié, aucun test lancé.

- **1A** : seul `skills/system/run-workflow/SKILL.md` est présent sur l'atelier ; `references/api.md` n'y figure pas. Le test qui couvre les deux reste utile, mais un seul artefact est observé. Le journal confirme les deux écarts (`skills/` hors racine, `SKILL.md` hors `.claude/skills/`).
- **1B** : le flux de `hash_files` recalculé sur les quatre sources donne `2b6ef9b3885ad0e6`. `container image list --quiet` liste bien `src-2b6ef9b3885ad0e6`, trois autres `src-*` et `v1` ; l'étape « sources exactes » suffit à corriger l'échec de l'atelier. La ligne `LOCALIMAGE controller` de `.local/offline-images/versions.lock` vise la même image ; elle ne sélectionnerait jamais une image que les bases Git compatibles ne trouvent pas déjà, et n'existe pas dans un clone neuf : l'étape du verrou est retirée de la conception. Git d'Apple 2.54 accepte `--no-lazy-fetch`.
- **2** : le journal montre que la garde actuelle `not self.fermee and self.is_attached` laisse passer `recevoir` puis `fin` alors que `#haut` et `#activite` ont disparu. Cause lue dans Textual 8.2.8 : `run_test` se termine par `App._shutdown()` → `_close_all()` → `_prune(écran)` **sans** poser `_exit`, donc `is_attached` reste vrai ; `MessagePump._process_messages` met `_running` à faux avant `Widget._message_loop_exit`, qui retire les enfants ; `on_unmount` (qui pose `fermee`) vient en dernier. `App.call_from_thread` rend le résultat du callback et lève `RuntimeError` s'il est appelé depuis le fil de l'application : un test qui appellerait `appeler` directement depuis sa coroutine obtiendrait `False` sans rien prouver. `pop_screen()` planifie le retrait par `call_next` sans qu'il faille l'attendre.
- **3A** : le journal donne `KeyError: 'nettoyage'`. Chemin établi : le bail d'une seconde du faux worker court dès son démarrage ; si le faux script tarde plus d'une seconde à écrire `1.json`, le worker le termine (143) et `run_action` lève « Action en échec » sans `nettoyage`. Le même bail accéléré, laissé en place pendant `_resume_after_disconnect`, menace aussi la reconnexion (seconde course latente). Un délai de démarrage de 1,5 s dans le faux script rend ce rouge déterministe. `os` est déjà importé par `gitops_lan.py` ; `environment()` transmet au faux script les variables qui ne commencent pas par `MCA_LAN_`.
- **3B** : sur une plateforme autonome, `governance_collect` rend `maitre` égal à `CLUSTER_NAME` : la condition « master autonome confirmé » est remplie dans le cas visé. `config/mca.env` déclare `mca-studio` et `mca-studio2` à la même adresse `10.0.0.2`. Le cas `pair non déclaré` de `test_plateforme.sh` exige `non_releves` ; l'ordre de la boucle des pairs est précisé pour le préserver. Une plateforme arrêtée est déjà `INCOMPLET` par `api_layer` ; le ticket n'y change rien.
- **Prérequis d'exécution** : un clone neuf sous `/tmp` n'a ni `.local/venv-console` ni origine locale ; `console_venv_trouver` échoue et les tests d'écran seraient sautés sans `MCA_VENV_CONSOLE` autorisé. Ce prérequis est désormais demandé à l'utilisateur avant les lots 2 et 4 (`plan.md` §0).
- **MCA-325 à `1b2c9297`** (reçu au moment de publier) : passé dans `present/` avec accord d'exécution, branche `mca-325-finitions-console` créée. Son lot A touche `governance_releve_lan` (champ `ssh` ajouté à `SILENCIEUSE`) et `load_env_file` dans `bin/mca-init-day0-kiac_mca.sh`, et étend `test_plateforme.sh` ; il ne touche ni `lan_peers_check`, dont la conception 3B recopie les libellés, ni `diagnostic_helper.py`. Il réserve à MCA-373 `gitops_lan.py`, `test_gitops_lan.py`, `diagnostic_helper.py`, la ligne 645 du manuel, `TestEcranTestQuestions` et les méthodes `__init__`, `on_mount`, `_dom_intact`, `jouer`, `appeler`, `rafraichir_haut` de `TestScreen`. Les frontières d'MCA-373 ne changent pas ; `test_plateforme.sh` étendu par MCA-325 sera rejoué sur l'arbre combiné au lot 4.


## 10. Préparation du contrôle complet sur clone neuf

Lecture au 16/11/2026 : main 43d5a3bd, branche MCA-373 d281ba60, MCA-325 ecb2fbcd. Les trois fichiers bin/check_all.sh, code/mca/tools/console_venv.sh et code/mca/tools/lancer_controles.py ainsi que les tests de helper/ordonnanceur sont identiques entre la branche MCA-373 et main. Aucun accès au clone de l'exécuteur.

Le shell omet actuellement le contrôle d'écran lorsque le résolveur ne trouve rien ; --mention ne fait pas échouer le verdict. Le résolveur vérifie l'exécutable et, pour l'origine locale seulement, l'égalité des requirements, mais pas les versions installées. L'installateur de console utilise déjà pip avec versions et empreintes imposées ; --verifier ne vérifie que Textual. L'installation complète de la plateforme appelle cet installateur à son étape 4.

Le verrou machine est pris dans lancer_controles.main avant le parcours ciblé, la découverte et la construction des groupes. executer gère session de processus, EN_COURS et récolte via communicate ; interrompre signale le groupe puis escalade après le délai existant. C'est l'emplacement retenu pour la préparation, sans deuxième verrou. Le mode ciblé peut découvrir des tests d'écran et retomber sur le complet : même préflight nécessaire. Le garde-fou d'inventaire des modules reconnaît une déclaration CONTROLES+=(--ecran ...) sur une seule ligne.

Les bancs existants test_console_venv.sh et test_lancer_controles.py permettent des fixtures jetables sans installation réelle ; les verrous des tests d'ordonnanceur sont déjà isolés. Les mentions de tests d'écran conditionnels sont dans strategy.md, all-commands.md §7, inventory.md et operating-principles.md. Le lot B/C d'MCA-325 prévoit des modifications du manuel §10/§11 ; ses derniers fichiers publiés n'empiètent pas sur le code du complément. Ces constats de lecture ne constituent ni une exécution ni une preuve verte du correctif.
