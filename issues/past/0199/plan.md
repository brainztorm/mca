# Plan : accélérer les contrôles rejoués à chaque modification (`./check_all.sh`)

> **Statut : IMPLÉMENTÉ (23/10/2026) sur la branche `optimisation-tests`**, lots L0 à L6, un commit par lot ; mesures, preuves et écarts au journal de
> `PLAN_AND_REVIEW.md` (T75). **Fusion dans `main` : faite le 23/10/2026, sur ordre explicite de l'utilisateur (avance rapide).** Le texte qui suit est le plan tel qu'il a été suivi
> (accord explicite du 22/10/2026 puis du 23/10/2026 : « implémente… tu fais tout jusqu'à la fin »).
> Étude et mesures à l'origine de ce plan : [`ETUDE_VITESSE_TESTS.md`](ETUDE_VITESSE_TESTS.md).
> Identifiants : tâche **T75**, décision **D20** (reportée au registre `ARCHITECTURE_ET_DECISIONS.md` §4.2).
>
> **🌿 TOUTE l'implémentation se fait sur une branche séparée, `optimisation-tests`** (exigence de l'utilisateur) : code, tests et documents
> modifiés par les lots. **Aucun commit d'implémentation sur `main`.** La branche est créée avant la toute première modification, poussée à
> chaque commit, et fusionnée dans `main` seulement avec l'accord de l'utilisateur (§3). Seuls l'étude, ce plan et les deux relectures, sujet
> déjà réglé, sont sur `main` (commités et poussés le 22/10/2026).
>
> **Agent qui implémente : suivre le guide pas à pas du §11**, après avoir lu les §1, §3, §4 et §5. Commencer seulement quand
> l'utilisateur a dit explicitement de le faire (accord donné le 22/10/2026 pour tous les lots, **sans arrêt au point d'étape**, §5).
>
> **Tests suspendus : levée le 23/10/2026** (lot L6). Pendant la réalisation, seuls les tests qu'exigeait ce plan ont été lancés ; le contrôle
> complet est de nouveau obligatoire avant chaque commit (`AGENTS.md` §3), dans sa forme optimisée.

## 1. Ce que l'utilisateur a décidé (22/10/2026)

| Piste de l'étude | Décision |
|---|---|
| 1. Corriger le test d'écran qui échoue chaque soir de 20 h à minuit | **oui** |
| 2. Couper le mode débogage d'asyncio dans les tests d'écran | **oui** |
| 3. Lancer `./check_all.sh` en parallèle, même verdict et même résumé | **oui** |
| 4. Découper le test de 26 s, raccourcir les délais d'arrêt de `test_console_execution` | **oui, les deux** (d'abord refusée, puis acceptée une fois expliquée, 22/10/2026) |
| 5. Pendant le travail, ne rejouer **que les tests en lien avec la modification** | **oui** |
| 5 bis. Même règle pour la console : ses tests ne sont joués que s'ils sont en lien avec la modification | **oui** |
| Contrôle avant commit | **complet, console comprise** (option (a), validée) |
| Tests en attendant | **suspendus** jusqu'à l'implémentation de ce plan |

Précisions de l'utilisateur sur la piste 5 :
- **Pas de rejeu par groupe** : modifier la console ne rejoue pas tous les tests de la console, seulement ceux qui sont en lien
  avec la modification. Il en va de même pour tout le reste du projet.
- **Pas de rejeu complet par précaution** : un fichier modifié qu'aucun test ne concerne ne déclenche pas tous les tests. Seuls les tests
  en lien avec lui sont joués, et s'il n'y en a aucun, on le dit.
- **Le filet** reste le contrôle complet, joué avant chaque commit et avant chaque compte rendu, en ≈ 15 à 20 s grâce au parallélisme et à la piste 4 (estimé).

## 2. Résultat attendu (chiffres mesurés dans l'étude, Mac de 16 cœurs)

| Contrôle | Aujourd'hui | Après le plan |
|---|---:|---:|
| Complet (avant commit et avant compte rendu) | ≈ 6 min | **≈ 15 à 20 s** (estimé). Sans la piste 4 : 28 s mesurés sur 16 processus, 35 s sur 12, la limite étant le test de 26 s. Une fois ce test découpé, la limite devient le test d'écran suivant, de 10 à 16 s. Plus le relevé de la carte (§4.3, surcoût à mesurer, plafond 45 s) |
| Ciblé, modification d'une fonction du contrôleur, d'un script, d'un document | ≈ 6 min | **quelques secondes** (estimé : les seuls tests qui passent par cette fonction ou ce fichier) |
| Ciblé, modification d'un écran de la console | ≈ 6 min | **quelques secondes à ≈ 20 s** (estimé : selon le nombre de tests d'écran qui passent par le code modifié) |
| Ciblé, modification du lancement des commandes (`mca/console/execution.py`) | ≈ 6 min | **≈ 8 s** au lieu de ≈ 16 s pour `test_console_execution` (estimé, piste 4 ; à mesurer) |

Soit, pour 30 à 50 passages par jour, **de l'ordre de 5 à 25 min d'attente au lieu de 3 à 5 h** (à confirmer par la mesure après L4).

## 3. Branche de travail (obligatoire au moment de l'implémentation)
- **Créer une branche dédiée avant la toute première modification** : `git switch -c optimisation-tests` depuis `main` à jour.
  Les modifications non commitées en cours suivent la branche sans être perdues : vérifier `git status` avant et après, et ne jamais
  utiliser `stash`, un `checkout` qui écrase, ni `reset` (`AGENTS.md` §1).
- **Tous les commits d'implémentation vont sur cette branche**, du premier (L0) au dernier (L6), et chacun est **poussé aussitôt** (`git push -u origin optimisation-tests` la première fois). Rien sur `main` avant la fusion.
- **Un commit par sujet, donc par lot** (consigne de l'utilisateur : « à chaque sujet son commit ») : L0, L1, L2, L2 bis, L3, L4, L5, L6
  ont chacun leur commit. Chacun est fait après le contrôle complet vert. Avant L3 (pas encore de parallélisme), ce contrôle est séquentiel
  et dure de 3 à 6 min. À partir de L3, il est aussi lancé **dans l'ancien mode séquentiel** (`--sequentiel`), jusqu'à ce que le nouveau
  mode ait fait ses preuves (critères §5).
- **Fusion dans `main` seulement avec l'accord de l'utilisateur**, après le dernier lot ; poussée de la branche selon D06 ; aucune
  réécriture d'historique (pas de `--force`, pas de `rebase` de ce qui est déjà poussé).

## 4. Conception

### 4.1 Lot L1 : le test qui échoue le soir (piste 1)
- `test_console_ui.py:1659` : `assertNotIn("-2", " ".join(ecran.texte_journal))` doit vérifier qu'aucun code négatif n'est affiché. Mais il
  tombe sur l'horodatage du chemin du journal (`…/20261022-202508-…`). Le remplacer par une vérification de ce qu'on veut vraiment exclure :
  `assertNotIn("code -2", …)`. La ligne d'état est déjà vérifiée à l'égalité juste au-dessus (`ecran.etat`, ligne 1654), il n'y a rien à y ajouter.
  « code -2 » ne peut pas apparaître dans un chemin : le test ne dépend plus de l'heure, par construction.
- **Preuve que le test mord toujours** : dans une copie jetable où la console afficherait de nouveau « code -2 » (le défaut que ce test
  garde, corrigé par T70), le nouveau test doit échouer.
- **Preuve que l'heure n'y joue plus, à n'importe quelle heure** (relecture Fable, qui remplace l'heure forcée dans le test proposée par
  Argon) : le nom du dossier vient de `time.localtime()` (`mca/console/lancement.py:115`), donc du fuseau `TZ`. Lancer le test avec un
  fuseau qui place l'heure courante entre 20 h et 23 h reproduit le défaut sans rien changer au code, par exemple
  `TZ=Etc/GMT-3 .venv-console/bin/python -m unittest test_console_ui.TestLancementParMode.test_ctrl_c_pendant_un_script_qui_a_repris_le_terminal_s_affiche_interrompu`
  (décalage à choisir selon l'heure du moment). L'ancien test **échoue** avec ce `TZ` ; le test corrigé **passe** avec et sans.
  On ne force pas l'heure dans le test lui-même : l'écran appelle `lancement.preparer` sans horloge (`mca/console/ui/ecrans.py:389`),
  il faudrait donc soit modifier la console pour ce seul test, soit remplacer `time` dans tout le processus, qui est partagé avec Textual et asyncio.
- **Audit de la même faute ailleurs** : fait par la relecture Fable, aucun autre cas. Le refaire d'une recherche au moment de la correction
  (`assertNotIn`/`assertIn` d'un nombre sur `texte_journal`, `Journal :`, `sortie.log`).

### 4.2 Lot L2 : mode débogage d'asyncio coupé dans les tests d'écran (piste 2)
- Dans `BaseEcran` (`test_console_ui.py:208`), couper le mode débogage de la boucle dès son démarrage, par l'interface publique
  (`asyncio.get_running_loop().set_debug(False)` dans un `asyncSetUp` à **ajouter** : `BaseEcran` n'a aujourd'hui qu'un `setUp` synchrone).
  Ne pas surcharger `_setupAsyncioRunner`, méthode interne de `unittest` susceptible de changer. `loop_factory` ne suffit pas : le `Runner`
  remet le mode débogage après avoir créé la boucle (vérifié par la relecture Fable dans `unittest/async_case.py`).
- **Test-témoin** : un test d'écran vérifie que la boucle n'est pas en mode débogage ; sans lui, les tests redeviendraient lents sans que
  personne ne le voie. Prouver qu'il échoue sans le changement.
- **Passage occasionnel avec débogage** : la variable `MCA_TESTS_ASYNCIO_DEBUG=1` le rétablit, pour détecter une coroutine jamais
  attendue avec sa pile d'appels. À documenter dans `ALL_COMMANDS.md` (rubrique `check_all.sh`) ; le test-témoin la respecte.
- La ligne 48 (`logging.getLogger("asyncio").setLevel(logging.ERROR)`) reste : elle sert encore au passage avec débogage.
- Gain mesuré : tests d'écran 290 s → 185 s en séquentiel.

### 4.2 bis Lot L2 bis : découper le test de 26 s et raccourcir les attentes des tests de lancement (piste 4)
**a) Découper le test de 26 s.** `test_console_ui.TestLancementParMode.test_chaque_commande_lancable_du_catalogue_arrive_a_l_executeur_ou_a_la_suspension`
(`test_console_ui.py:1748`) parcourt à la suite, en une seule application, **43** des **45** commandes lançables du catalogue (toutes sauf le
test de recette, qui a son écran, et la console elle-même), dont 12 qui demandent une saisie (chiffres comptés par la relecture Fable). Le remplacer par **un test par commande**, engendré depuis le catalogue (une nouvelle classe `TestChaqueCommandeLancable(BaseLancement)`,
des méthodes `test_<identifiant de la commande>` créées en boucle). Chaque test refait le même parcours pour sa commande et vérifie la même
chose : un seul plan reçu par le bon faux (exécuteur ou suspension), égal à `execution.construire_argv(commande, valeurs)`, une entrée
d'historique, jamais `--oui` ni `CONFIRM_*` (les faux le vérifient). Un test à part, `test_la_liste_couvre_toutes_les_commandes_lancables`, garde
la vérification d'ensemble : autant de tests engendrés que de commandes lançables moins deux (le test de recette et la console). Les noms de
test sont stables (identifiant de la commande), ce qui compte pour la carte. Le temps de calcul total augmente un peu (une application par
commande), mais les 43 tests se répartissent sur les processus, et le plus long passe de 26 s à moins de 2 s (estimé, non chronométré).

Le parcours d'origine prouvait aussi, sans le dire, que **l'écran s'enchaîne** : après chaque lancement, Échap ramène à la liste, qui sert de
nouveau pour la commande suivante, et l'historique s'allonge (`test_console_ui.py:1777-1782`). Un test par commande, chacun dans sa propre
application, ne le prouve plus (relecture Fable). On garde donc **un test court d'enchaînement**, `test_trois_lancements_a_la_suite_dans_la_meme_application` :
trois commandes à la suite dans la même application, dont une avec saisie (suspension), avec retour à la liste et un historique de trois entrées
(≈ 1 à 2 s).

**b) Raccourcir les attentes des tests de lancement** (`test_console_execution.py`, 82 tests, 16 s d'horloge pour 0,5 s de calcul). Les attentes
choisies **par les tests** (et non les valeurs de la console) sont réduites, sans changer ce qui est vérifié. Cas relevés :

| Test (ligne) | Attente aujourd'hui | Proposé |
|---|---|---|
| `test_un_defaut_de_la_console_laisse_au_script_le_temps_de_se_nettoyer` (462-472) | nettoyage du faux script `sleep 2` ; bornes ≥ 2,0 s et < 7,0 s ; délais 8 s / 4 s | `sleep 0.5` ; bornes ≥ 0,5 s et < 7,0 s ; délais inchangés (le test prouve qu'on n'attend **pas** tout le délai) |
| `test_sigkill_seulement_apres_les_deux_delais` (474-487) | 0,6 s + 0,6 s ; borne ≥ 1,2 s | 0,3 s + 0,3 s ; borne ≥ 0,6 s |
| `test_erreur_du_rappel_arrete_le_processus_et_remonte` (150-168) | `delai_term=1.0`, deux sous-tests | `delai_term=0.3` ; la borne < 5 s est inchangée |
| `InterruptionTests` avec `delai_term=0.5` (215, 229, 242, 261) | 0,5 s ; bornes basses ≥ 0,5 s (lignes 225, 238) | 0,2 s ; bornes basses ≥ 0,2 s ; bornes hautes (8 s) inchangées. Les boucles `sleep 0.1` des faux scripts suffisent : le script est arrêté au plus 0,2 s après SIGINT |
| autres attentes fixes des faux scripts (`sleep 0.3`, lignes 84 et 124 ; boucles `sleep 0.1`) | à examiner une par une | réduites seulement si la propriété vérifiée ne dépend pas de leur durée |

Règles : les **bornes basses** (« a bien attendu au moins… ») suivent la réduction. Les **bornes hautes** (« n'a pas attendu tout le délai ») restent
larges, car ce sont elles qui échouent quand la machine est chargée (cf. T70, test de délai insensible à la charge). On ne descend jamais sous 0,2 s,
pour qu'un démarrage de processus lent ne fasse pas échouer le test. `test_delai_par_defaut_du_kill_est_d_au_moins_10_secondes` reste tel quel :
il garde les vraies valeurs de la console. Chaque test modifié doit encore échouer quand on casse ce qu'il vérifie (§11). Cible : `test_console_execution`
en ≈ 8 s au lieu de ≈ 16 s (estimation revue : les 16 s sont réparties sur 82 tests, et une bonne part est du lancement de processus,
incompressible ; l'estimation de « 2 à 3 s » donnée au chat était trop optimiste).

### 4.3 Lots L4 et L5 : contrôle ciblé, test par test (pistes 5 et 5 bis)
**Principe** : chaque contrôle complet relève, test par test, **ce que chaque test traverse réellement** : les fonctions du projet qu'il
exécute, les fichiers du projet qu'il ouvre et les scripts du projet qu'il lance. C'est la **carte des tests**. Pendant le travail,
`./check_all.sh --cible` compare les modifications à cette carte et ne joue que les tests concernés. Aucune liste n'est tenue à la main
pour les tests Python : la carte se refait toute seule à chaque contrôle complet, donc elle ne peut pas vieillir sans qu'on le voie.

**Relevé de la carte (pendant le contrôle complet, tests Python : unitaires et d'écran)** — bibliothèque standard seulement, rien à installer :
- *fonctions exécutées* : `sys.monitoring` (Python ≥ 3.12, présent) avec l'événement de début de fonction (`PY_START`), limité aux fichiers
  du projet (hors `.venv-console/`, hors bibliothèques). On note, pour chaque test, les fonctions et méthodes traversées par leur **nom qualifié**
  (`co_qualname` : `fonction`, `Classe.methode`, `f.<locals>.g`). **Surcoût faible** (relecture Argon ; chiffrage précisé par la relecture Fable) : dès qu'une fonction est notée pour
  le test en cours, le rappel renvoie `sys.monitoring.DISABLE`, et Python cesse de l'intercepter. `sys.monitoring.restart_events()` réarme
  tout au début du test suivant. Le rappel renvoie aussi `DISABLE` tout de suite pour une fonction hors du projet (Textual, bibliothèques).
  Chaque fonction n'est donc interceptée **une fois par test, qu'elle soit du projet ou non**, même si Textual l'appelle des milliers de fois.
  Comme `restart_events()` réarme tout à chaque test, chaque fonction de Textual traversée coûte de nouveau une interception par test :
  quelques millisecondes par test, c'est la part du surcoût à mesurer au lot L4. Sans `DISABLE`, le plafond de 45 s du §5 ne tiendrait
  probablement pas. `sys.monitoring` et les audit hooks valent pour tout le processus : les fils d'exécution de Textual et de
  la console sont couverts ;
- *ce qui se passe hors des tests* (relectures Argon et Fable) : le relevé commence **avant l'import du module de test**. Ce qui est relevé à
  l'import et dans `setUpModule` est rattaché à **tous les tests du module** ; ce qui est relevé dans `setUpClass` l'est à **tous les tests de la
  classe**. Sans cela, la carte ne verrait pas que `test_console_ui.py` lit `ALL_COMMANDS.md`, `commandes.toml` et le scénario Quick Start au
  chargement (`TEXTE_MANUEL`, `LIGNES`, `COMMANDES`, `ENTETE`, lignes 49 à 52), ni ce que préparent `setUpModule` (`test_console_ui.py:61`) et
  les `setUpClass` de `test_console_confirmations.py` (lignes 177, 229, 253 : chargement du catalogue, copies du dépôt) ;
- *fichiers ouverts* : un « audit hook » (`sys.addaudithook`, événement `open`) note les fichiers du projet lus par le test
  (`ALL_COMMANDS.md`, `USER_ACCEPTANCE_TEST_PLAN.md`, `mca/projects.yaml`, `contract.yaml`…). Les ouvertures de `.py` et `.pyc` faites par
  les imports sont ignorées (relecture Fable) : le relevé des fonctions et le graphe des imports s'en chargent ; seuls les fichiers de données
  sont gardés (`.md`, `.yaml`, `.toml`, `.json`, `.sh`…) ;
- *scripts lancés* : le même mécanisme (événement `subprocess.Popen`) note les fichiers du projet qu'un test exécute. On examine **tous les
  arguments**, pas seulement le premier (relecture Argon : dans `bash ./dump.sh` ou `python3 -I mca_core.py`, le fichier du projet vient
  en second), on les résout par rapport au `cwd` passé, et on découpe aussi la chaîne d'un `bash -c "…"`. Ce que fait le script lui-même est
  couvert par l'analyse des scripts shell ci-dessous ;
- **scripts lancés depuis une copie du dépôt** (relecture Fable) : `test_console_confirmations` copie le dépôt dans un dossier temporaire
  (`copier_depot`, `test_console_confirmations.py:79-88`, par `shutil.copy2`) et lance les scripts **de la copie**. Leurs chemins sont hors de
  la racine, et le relevé ne les verrait pas. On écoute donc aussi l'évènement d'audit `shutil.copyfile` (émis par `shutil.copy2`) : il donne
  la source et la destination de chaque fichier copié, ce qui permet de **ramener tout chemin de la copie au fichier d'origine**. Un script
  lancé depuis la copie compte comme le script du projet. Les lectures faites **pour copier** ne comptent pas comme des lectures du test. Sans
  cela, ces tests seraient rattachés à tous les fichiers du projet (ils les lisent tous pour les copier), et joués à chaque `--cible` quoi qu'on
  modifie (≈ 7 s à chaque fois). Une modification que le test applique à sa copie (paramètre `mutations` de `nouvelle_copie`) ne change rien :
  le lien reste vers le fichier d'origine ;
- **tests d'écran : aucun processus relevé, c'est normal** (relecture Fable) : `BaseEcran.setUp` remplace `subprocess.Popen` et `os.*` par un
  faux (`test_console_ui.py:217-228`). Aucun évènement de lancement n'est donc émis. Le lien de ces tests avec les scripts passe par
  `commandes.toml`, lu à l'import. Ce n'est pas un défaut du relevé ;
- **Python lancé avec `-c`** (relectures Fable, puis Argon) : ce qui tourne dans ce sous-processus échappe au relevé des fonctions. On lit donc
  le **texte du programme** passé à `-c` avec `ast` : chaque module du projet qu'il importe (`import execution`, `import console`), résolu avec
  les mêmes dossiers que le graphe des imports (y compris ceux qu'il ajoute lui-même par `sys.path.insert`), est rattaché au test **au niveau
  du fichier**, avec tous les fichiers que ce module importe de proche en proche. Toute modification de ces fichiers fait jouer le test. Cas
  réels : `test_console_fil.py:485` et `test_console_scenario.py:494` (`import console`, pour prouver que le mode texte marche sans Textual),
  et les trois tests de `TerminalSousScriptReelTests` (`test_console_execution.py:654-660`, `import execution`, dans un vrai pseudo-terminal) ;
- **tests « non traçables »** : seulement quand un interpréteur Python est lancé sans fichier du projet en argument **et** sans import du projet
  reconnaissable dans son programme (`-m`, programme illisible, script hors projet). Ils sont marqués ainsi dans la carte et **toujours joués**
  par `--cible`. Aucun cas connu aujourd'hui : la règle reste comme filet. Les lancements `sys.executable -I <fichier du projet>` restent
  traçables, puisque le fichier figure dans les arguments ;
- **la carte garde aussi l'état du code au moment du relevé** : pour chaque fonction, l'empreinte de son arbre syntaxique (`ast`, voir la
  sélection) ; pour chaque fichier relevé, l'empreinte de son contenu ; pour chaque test, sa durée (utilisée pour répartir les paquets, §4.4) ;
  et la liste des tests en échec ;
- la carte est écrite dans `.test-tmp/carte-des-tests.json` (dossier ignoré par git, jamais commitée), de façon **atomique** (relecture Argon) :
  écriture dans un fichier temporaire voisin, puis `os.replace` une fois le contrôle complet terminé. Un contrôle interrompu (Ctrl+C) laisse
  donc l'ancienne carte intacte.

**Tests shell et scripts lancés** : bash ne se suit pas de cette façon. Leurs dépendances sont **calculées par analyse du texte**, sans liste
tenue à la main (relecture Argon, sous une forme plus automatique : Argon proposait une déclaration `# cible:` écrite à la main et vérifiée par
cette analyse ; si l'analyse est assez sûre pour vérifier la déclaration, elle est assez sûre pour la remplacer) :
- toute mention, dans le script, d'un fichier ou d'un dossier suivi par git (`git ls-files`), y compris sous la forme `$HERE/…` ou `$SCRIPT_DIR/…`,
  par exemple `test_kube_context.sh:11`, qui extrait par `sed` une fonction de `mca-init-day0-kiac_mca.sh` ;
- la **fermeture** des scripts du projet sourcés ou lancés, de proche en proche. Par exemple, `test_recette_helpers.sh` source
  `acceptance_mca.sh` (ligne 12), qui source le Day-0 (`acceptance_mca.sh:38`), lequel mentionne `mca/gitops/**`, `mca/projects.yaml`, etc. ;
- une ligne `# cible: …` en tête d'un test shell reste possible, **seulement pour ajouter** ce que l'analyse ne peut pas voir. On ne s'en sert pas
  pour retirer ce qu'elle voit ;
- la même analyse s'applique aux scripts lancés par un test Python : modifier un fichier que `acceptance_mca.sh` source concerne les tests qui
  lancent `acceptance_mca.sh`.
- Revers assumés (on préfère un test de trop à un test oublié) :
  - la fermeture par le Day-0, qui mentionne beaucoup de fichiers, fait jouer `test_recette_helpers.sh` (4,8 s) assez souvent ;
  - `test_console_ui.py` lit `ALL_COMMANDS.md`, `commandes.toml` et le scénario Quick Start **à l'import** (lignes 49 à 52). Par la règle « niveau
    module », toute modification de l'un d'eux rejoue **toute** la série d'écran (≈ 20 à 30 s en parallèle). C'est juste, puisque la console
    analyse ces fichiers, mais une simple retouche d'`ALL_COMMANDS.md` coûte la série d'écran (relecture Fable).

**Sélection pendant le travail (`./check_all.sh --cible`)** :
- **référence = l'état du code relevé dans la carte**, et non le dernier commit. On compare le disque d'aujourd'hui à ce que la carte a vu. La
  carte reste juste même si le dernier contrôle complet a été fait sur des modifications non commitées, et les décalages de lignes n'ont aucun effet ;
- **fichier Python du projet** (relecture Argon, comparaison par l'arbre syntaxique plutôt que par les numéros de ligne de `git diff -U0`) : on
  analyse le fichier (`ast.parse`), on calcule l'empreinte de chaque fonction et méthode, désignée par son nom qualifié, et on la compare à celle
  de la carte. Seuls les tests qui ont traversé une fonction **changée** sont joués. Un changement hors des fonctions (import, constante,
  décorateur, corps de classe hors méthodes) concerne les tests qui ont traversé ce fichier **ou un fichier qui l'importe, de proche en proche**
  (relecture Fable : graphe statique des imports du projet, calculé par `ast` en quelques millisecondes). Sans ce graphe, une constante lue
  sans qu'aucune fonction du module ne soit appelée, ou un module déjà importé par un module de test précédent dans le même processus,
  échapperait au relevé. Un commentaire ou une ligne vide modifiés ne
  changent pas l'arbre et ne font jouer aucun test. Une fonction imbriquée modifiée change aussi la fonction qui la contient : elle est retrouvée ;
- **tests en échec au dernier passage** et **tests non traçables** : toujours rejoués par `--cible` (les premiers jusqu'à ce qu'ils passent) ;
- **fichier de test** : on joue les tests dont le corps a changé, et ceux qui passent par un assistant modifié (relevés eux aussi) ;
- **script, document, YAML** : on joue les tests qui l'ont ouvert ou lancé, directement ou par la fermeture des scripts lancés (un script lancé entraîne les fichiers du projet qu'il nomme : `console_mca.sh` → `mca/console/console.py`, cas relevé par Fable dans `test_console_fil.py`), plus les tests shell qui en dépendent ;
- **fichier qu'aucun test ne concerne** : aucun test n'est joué pour lui, et c'est **dit en clair** (« aucun test ne passe par
  `MANUEL_ADMINISTRATEUR.md` ») ;
- **fichier ou test nouveau** (absent de la carte) : on joue le test nouveau, ou les tests du fichier de test nouveau ; un module nouveau
  est forcément appelé par du code modifié, donc retrouvé par ce biais ;
- **outillage du contrôle modifié** (`check_all.sh`, l'ordonnanceur, le relevé de la carte) : on joue les tests de l'outillage ;
- **toujours**, en ≈ 2 s : `bash -n` et `shellcheck` des scripts modifiés, et `test_repo_hygiene.sh` ;
- **carte absente ou illisible** (premier lancement, `.test-tmp/` effacé) : c'est le seul cas où `--cible` lance le contrôle complet,
  puisqu'il n'y a rien à comparer, et il l'annonce. Ce contrôle complet refait la carte.

**Affichage** : en tête, pour chaque test retenu, ce qui l'a déclenché (« `test_console_execution.SortieTests.test_duree_mesuree` ← fonction
`execution.lire_sortie` modifiée »), la liste des fichiers modifiés qu'aucun test ne concerne et les tests non traçables joués d'office.
**Le verdict ciblé ne peut pas passer pour le verdict complet** (relecture Fable) : la phrase `TOUS LES CONTRÔLES SONT VERTS` reste réservée au
contrôle complet, qui est celui qu'exigent le commit et le compte rendu (option (a)). Le contrôle ciblé finit par une ligne distincte :
`CONTRÔLE CIBLÉ VERT : 7 tests sur 907 — ce n'est pas le contrôle complet exigé avant commit et compte rendu`, ou `CONTRÔLE CIBLÉ EN ÉCHEC : …`
avec un code de sortie non nul. La commande de lecture d'`AGENTS.md` §3 (`grep -E "ÉCHEC|VERTS|EN ÉCHEC|^Ran "`) affiche bien l'échec, mais
pas la ligne verte, puisque « VERT : » ne contient pas « VERTS ». On y ajoute donc `CIBLÉ` (§6).

**Tests de l'outillage** (nouveau `test_check_all_cibles.py`), avec de petits projets jetables :
- une fonction modifiée ne déclenche que les tests qui l'ont traversée ;
- un changement au niveau du module déclenche les tests qui ont traversé le fichier ;
- un document lu par un test le déclenche ; un document lu par aucun test n'en déclenche aucun et apparaît dans la liste « aucun test » ;
- un script lancé par un test Python, avec le fichier du projet en second argument ou dans un `bash -c "…"`, déclenche ce test ;
- un fichier lu à l'import d'un module de test ou dans `setUpModule` déclenche les tests de ce module ;
- une fonction modifiée seulement par un commentaire ne déclenche rien ; une fonction déplacée sans changement non plus ;
- un fichier sourcé indirectement par un test shell (test → script → script) déclenche ce test ;
- un test en échec au dernier passage est rejoué, sauf s'il n'existe plus (renommé ou supprimé : il est écarté, et c'est dit) ;
- un test qui lance `python -c "import execution; …"` est joué quand `mca/console/execution.py` ou un fichier qu'il importe change, et pas sinon ;
  un test qui lance Python sans import du projet reconnaissable est toujours joué ;
- un script lancé entraîne les fichiers du projet qu'il nomme (`console_mca.sh` → `mca/console/console.py`) ;
- une constante modifiée dans un module que le test n'a fait qu'importer, sans en appeler de fonction, déclenche le test par le graphe des imports ;
- ce que traverse un `setUpClass` déclenche tous les tests de la classe, et seulement eux ;
- le verdict ciblé ne contient jamais la phrase `TOUS LES CONTRÔLES SONT VERTS` ;
- carte absente ⇒ contrôle complet annoncé ; contrôle complet interrompu ⇒ l'ancienne carte est intacte ;
- sur les vrais tests shell du projet : l'analyse trouve au moins les fichiers relevés à la main pendant la relecture (`test_kube_context.sh`
  → `mca-init-day0-kiac_mca.sh` ; `test_recette_helpers.sh` → `acceptance_mca.sh` → `mca-init-day0-kiac_mca.sh` ;
  `test_download_script_helpers.sh` → `offline_images_download_script_kiac_mca.sh` → `mca/projects.yaml`).

### 4.4 Lot L3 : lancement en parallèle (piste 3)
- `check_all.sh` lance ses contrôles par un petit ordonnanceur en Python standard (proposé : `mca/outils/lancer_controles.py`, sans
  dépendance), qui reçoit la liste des contrôles retenus, complète ou ciblée :
  - un processus par script de test shell et par module de tests unitaires, `shellcheck` en un seul processus ;
  - **tests d'écran en paquets équilibrés plutôt qu'un processus par test** (relecture Argon). Chaque processus d'écran réimporte Textual et
    refait le haut de `test_console_ui.py` (lecture du manuel, du catalogue, du scénario, puis `setUpModule`) : 181 fois, ce serait du temps
    perdu et 181 morceaux de carte à fusionner. **Après L2 et L2 bis, le test de 26 s n'existe plus** et `test_console_ui.py` compte **181 tests**
    (137, plus le témoin de L2, moins le parcours de 26 s, plus les 43 tests par commande et le test de couverture). Les contrôles partent
    simplement **du plus long au plus court** : `test_osv_db_refresh` (≈ 10 s), `test_console_execution` (≈ 8 s après L2 bis),
    `test_console_confirmations`, `test_day0_generation.sh`, `test_recette_helpers.sh`, et les **10 à 12 paquets de durée voisine** des tests
    d'écran, d'après les durées gardées dans la carte (à défaut, une classe par paquet). Mesures de l'étude, avant L2 bis : 36 s avec un
    processus par test, 46 s avec une classe par processus ;
  - en mode `--cible` : les tests d'écran retenus sont passés par leur nom à `unittest`, en un seul processus s'ils sont peu nombreux,
    sinon en paquets selon la même règle ;
  - autant de processus que de cœurs sur le Mac (`os.cpu_count()`, 16 ici), nombre réglable par `MCA_CHECK_PROCESSUS` ;
  - **chaque sortie est gardée à part** et n'est affichée qu'en cas d'échec, en entier, sous le nom du contrôle ;
  - **résumé identique à aujourd'hui**, pour ne rien casser chez les agents ni dans les manuels : les lignes `OK  …`/`ÉCHEC  …` par contrôle,
    les totaux `Ran 770 tests` / `OK (skipped=1)` (somme des modules) puis `Ran 181 tests` pour l'écran (après L2 et L2 bis), et la ligne de verdict.
    Les `skipped` s'additionnent eux aussi (relecture Fable : le total vaut 1 ou 2 selon la machine, à cause de `test_mca_core.py:586`,
    sauté sans `cryptography`, et de `test_console_execution.py:639`, sauté sans `script(1)`). Un échec se recompose à l'identique :
    `FAILED (failures=…, errors=…, skipped=…)`. La commande de lecture d'`AGENTS.md` §3 (`grep -E "ÉCHEC|VERTS|EN ÉCHEC|^Ran "`) continue de fonctionner ;
  - **la liste des modules de tests Python reste dans `check_all.sh`** (relecture Fable), dans un tableau `MODULES_PYTHON=(…)` passé à
    l'ordonnanceur : la règle « nouveau module de tests ⇒ l'ajouter à `check_all.sh` » reste vraie et visible au même endroit ;
  - l'ordonnanceur fusionne les morceaux de carte relevés par chaque processus.
- **Option `--sequentiel`** : l'ancien déroulé, un contrôle après l'autre, sortie complète en direct, pour lire une panne ou comparer. Il passe
  **lui aussi par l'ordonnanceur**, avec le même environnement que le mode parallèle (`stdin` fermé, nouvelle session ; relecture Fable). La
  comparaison « mêmes totaux qu'en `--sequentiel` » prouve donc le parallélisme seul, sans écart d'environnement. Aucun test ne lit `isatty`
  aujourd'hui, et ceux qui dépendent de la disposition de SIGINT la fixent eux-mêmes (T69).
- **Durées des tests** : au lot L3, un fichier `.test-tmp/durees-des-tests.json` les garde pour équilibrer les paquets. Au lot L4, elles passent
  dans la carte (§4.3), et ce fichier disparaît : il n'y a plus qu'**un** fichier d'état. Au **premier** contrôle complet, sans durées, le repli
  « une classe par paquet » s'applique : c'est pourquoi les 10 passages du critère de L3 se comptent **à partir du deuxième**.
- **Un seul contrôle à la fois** : verrou `fcntl.flock` sur `/tmp/mca-check-all.lock`, tenu par l'ordonnanceur pendant tout le contrôle
  (relecture Argon). Le système le libère de lui-même quand le processus se termine, même après un arrêt brutal (`kill -9`) : aucun verrou
  fantôme à effacer à la main. Le second contrôle attend le premier et l'annonce, avec un délai maximal.
- **Isolation des chemins fixes** : `test_recette_helpers.sh:8` (`OUT="$HERE/.test-tmp/recette"; rm -rf "$OUT"`) devient
  `OUT="$(mktemp -d "$HERE/.test-tmp/recette.XXXXXX")"`, comme le fait déjà `test_console_lanceur.sh:8`. Le nettoyage par `trap` (ligne 9) est
  inchangé. **C'est le seul chemin fixe partagé** (audit de la relecture Fable) : `test_console_catalogue.py:268` et `test_mca_controller.py:115`
  ne font qu'un `makedirs(.test-tmp)` suivi d'un dossier temporaire ; `test_forgejo_restore.py:50`, `test_console_lanceur.sh:8` et
  `test_console_confirmations.py:95` utilisent déjà des dossiers temporaires ; `/tmp/mca-releve-absent.json` (`test_recette_etat.py:78`) est un
  chemin qui doit **ne pas** exister. Aucun port réseau fixe dans les tests.
- **Charge** : les tests sensibles aux délais (`test_console_execution`, mesures de durée de T70) ont passé en parallèle pendant l'étude ;
  le critère du §5 l'exige sur 10 passages consécutifs.

### 4.5 Ce qui ne change pas
- La logique des tests ; leurs délais, sauf ceux que réduit le lot L2 bis (§4.2 bis) ; aucun test assoupli ; aucune exception nouvelle à `shellcheck` ;
  les valeurs réelles de la console (`DELAI_TERM_S`, `DELAI_KILL_S` = 10 s dans `mca/console/execution.py`) ne changent pas.
- `./check_all.sh` sans option reste le contrôle **complet** : même code de sortie (0 = vert), même dernière ligne.
- Les tests d'écran restent sautés, avec la même mention, quand `.venv-console/` manque.

## 5. Lots, ordre et critères d'acceptation

| Lot | Contenu | Critères d'acceptation |
|---|---|---|
| L0 | Branche `optimisation-tests` créée depuis `main`, `git status` relu avant et après, tâche T75 `EN COURS` dans `PLAN_AND_REVIEW.md` | branche active et poussée, aucune modification perdue ; commit de la fiche T75 seule, sans code |
| L1 | Test du soir corrigé (commit à part) | avec `TZ` réglé pour qu'il soit entre 20 h et 23 h (§4.1), l'ancien test échoue et le nouveau passe ; le nouveau passe aussi sans `TZ` ; il échoue encore si la console affiche « code -2 » |
| L2 | Débogage d'asyncio coupé (`asyncSetUp` ajouté à `BaseEcran`), test-témoin, `MCA_TESTS_ASYNCIO_DEBUG=1` | tests d'écran ≤ 200 s en séquentiel ; mêmes 137 tests verts, plus le témoin ; le témoin échoue sans le changement ; avec la variable, le mode débogage revient. Commit à part, après un contrôle complet séquentiel (≈ 4 min) |
| L2 bis | Test de 26 s découpé en un test par commande lançable ; attentes des tests de lancement raccourcies (§4.2 bis) | 43 tests engendrés, le test de couverture et le test d'enchaînement, tous verts ; le plus long < 3 s ; morsure par le chemin de l'écran (§11.4), pas par le catalogue ; `test_console_execution` ≤ 9 s en séquentiel ; chaque test modifié échoue encore quand on casse ce qu'il vérifie (preuves au journal) ; 5 passages consécutifs de `test_console_execution` verts. Commit à part, après un contrôle complet séquentiel (≈ 3 min) |
| L3 | Ordonnanceur parallèle, paquets d'écran équilibrés, `--sequentiel`, verrou, `MODULES_PYTHON`, isolation de `test_recette_helpers.sh` (§4.4) | contrôle complet ≤ 45 s sur ce Mac ; **10 passages consécutifs verts** sans échec intermittent, comptés à partir du deuxième (le premier n'a pas encore de durées) ; mêmes totaux (`Ran …`, `skipped`) qu'en séquentiel ; un échec provoqué (test cassé exprès dans une copie jetable) est signalé en `ÉCHEC`, avec sa sortie, et donne un code de sortie non nul |
| **Point d'étape** | **Mesures notées au journal, sans arrêt** (décision de l'utilisateur, 22/10/2026 : « enchaîne sans arrêt ») : durée réelle du contrôle complet sur ce Mac, ce que le ciblage peut encore faire gagner par passage et par jour, et tests d'écran avec et sans `TEXTUAL_ANIMATIONS=none` (sans rien changer) | mesures au journal et au compte rendu final ; L4 suit directement |
| L4 | Relevé de la carte pendant le contrôle complet (fonctions avec `DISABLE`, import, `setUpModule` et `setUpClass`, fichiers de données ouverts, tous les arguments des processus lancés, tests non traçables, empreintes, durées, tests en échec), graphe des imports, écriture atomique, analyse des scripts shell | carte écrite à chaque contrôle complet, l'ancienne intacte après une interruption ; surcoût mesuré et noté au journal ; contrôle complet toujours ≤ 45 s |
| L5 | `--cible` et `test_check_all_cibles.py` (§4.3) | tous les cas du §4.3 vérifiés par test ; essai réel : modifier une fonction de `mca/console/execution.py` ne lance que les tests qui y passent, et aucun test d'écran qui n'y passe pas ; le verdict ciblé est conforme au complet sur 5 modifications réelles prises dans l'historique git (rejouées dans une copie jetable) |
| L6 | Documentation et décision (§6) ; levée de la suspension des tests ; demande de fusion dans `main` à l'utilisateur | documents à jour dans le même commit ; fusion seulement sur accord |

L'ordre met le parallélisme (L3) avant le ciblage (L4, L5) : le contrôle complet rapide est le filet du ciblage, il doit exister d'abord.
Chaque lot est prouvé par ses petits tests avant les passages complets (`AGENTS.md` §3). Aucun accès au cluster : tout ce plan est hors cluster.

## 6. Documentation à mettre à jour (au moment de l'implémentation, dans le commit du lot concerné)
- `ARCHITECTURE_ET_DECISIONS.md` §4 : décision **D20** (texte du §1).
- `AGENTS.md` §3 : nouvelle règle « `./check_all.sh --cible` après chaque modification pendant le travail ; `./check_all.sh` complet
  avant de rendre la main et immédiatement avant `git commit` ; le verdict ciblé (`CONTRÔLE CIBLÉ VERT`) ne vaut jamais pour un commit ni un compte
  rendu » ; commande de lecture complétée par `CIBLÉ` (`grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran "`) ; valeurs attendues formulées sans chiffre
  qui vieillit (relecture Fable : « le total affiché, qui ne fait que croître », au lieu des `Ran 713 tests` / `Ran 130 tests` périmés) ;
  « nouveau module de tests Python ⇒ l'ajouter à `MODULES_PYTHON` dans `check_all.sh` » ; « un test shell ne déclare à la main (`# cible:`)
  que ce que l'analyse ne voit pas ». §4 : ajouter `OPTIM_TESTS_ARGON.md` et `OPTIM_TESTS_FABLE.md` à la ligne des avis d'IA (rien n'y est décidé).
  Retrait de la note de suspension des tests (§1 de ce plan). §1 (commit) : le contrôle complet reste obligatoire.
- `ALL_COMMANDS.md` : `check_all.sh` avec `--cible`, `--sequentiel`, `MCA_CHECK_PROCESSUS`, `MCA_TESTS_ASYNCIO_DEBUG`, la carte des tests.
- `PLAN_AND_REVIEW.md` : T75 (statut, journal des mesures réellement faites), §0 si le format de compte rendu cite `check_all.sh`.
- À vérifier par recherche (`grep -rn check_all` hors `legacy/`), et à mettre à jour si un passage devient faux : `MANUEL_ADMINISTRATEUR.md`,
  `MANUEL_DEVELOPPEUR.md`, `readme_mca.md`, `README.md`, `AIDE_MEMOIRE_COMMANDES.md`, `AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md`,
  `USER_ACCEPTANCE_TEST_PLAN.md`, `CLI_PLAN_REALISATION.md` (qui cite `check_all.sh` comme critère des lots de la console).
- `ETUDE_VITESSE_TESTS.md` : statut « réalisée », renvoi vers ce plan.

## 7. Risques et parades
| Risque | Parade |
|---|---|
| Le ciblage oublie un test concerné : contrôle ciblé vert à tort | carte relevée sur l'exécution réelle, refaite à chaque contrôle complet ; tests de l'outillage (§4.3) ; comparaison avec le complet sur 5 modifications réelles (L5) ; **contrôle complet obligatoire avant tout commit et tout compte rendu** |
| Lien invisible au relevé : un test dépend d'un fichier qu'il ne lit pas lui-même (lu par un script qu'il lance, ou dans un sous-processus Python) | tous les arguments des processus lancés sont relevés ; un script lancé entraîne, de proche en proche, les fichiers du projet qu'il nomme ; un test qui lance Python sans fichier du projet en argument (`python -c`) est non traçable, donc toujours joué ; une constante lue sans appel de fonction est retrouvée par le graphe des imports ; le reste est rattrapé par le contrôle complet, et les cas trouvés sont notés au journal |
| Un agent prend un contrôle ciblé vert pour le contrôle complet exigé avant commit | verdict ciblé distinct, sans la phrase `TOUS LES CONTRÔLES SONT VERTS` (§4.3) |
| Carte périmée après de grosses modifications non commitées | la sélection compare le disque à l'état gardé dans la carte (empreintes des fonctions et des fichiers), pas au dernier commit : pas de décalage de lignes ; le contrôle complet d'avant commit la refait |
| Contrôle complet interrompu pendant l'écriture de la carte | écriture atomique (`os.replace`) : l'ancienne carte reste utilisable |
| Surcoût du relevé sur le contrôle complet | chaque fonction n'est interceptée qu'une fois par test (`sys.monitoring.DISABLE`, réarmé par `restart_events()`) ; relevé limité aux fichiers du projet et aux débuts de fonction ; mesuré au lot L4, plafond 45 s |
| Fil d'exécution d'un test précédent encore actif (la console utilise des fils) : ses fonctions sont attribuées au test suivant | sans danger : un test de trop dans la carte, jamais un test oublié |
| Échec intermittent dû à la charge en parallèle | 10 passages consécutifs avant d'adopter ; `--sequentiel` pour trancher ; `MCA_CHECK_PROCESSUS` pour réduire la charge |
| Deux contrôles lancés en même temps se marchent dessus | verrou dans `/tmp` (§4.4) |
| Le mode débogage d'asyncio revient sans qu'on le voie (tests de nouveau lents) | test-témoin (§4.2) |
| Perte de la détection « coroutine jamais attendue » avec sa pile | Python la signale encore sans la pile ; passage occasionnel avec `MCA_TESTS_ASYNCIO_DEBUG=1` |
| Les agents lisent le résultat comme avant et se trompent | résumé et verdict inchangés, mention `(contrôle CIBLÉ : …)` explicite |

**Coût estimé** : une journée et demie à deux journées et demie de travail de l'agent pour les lots L0 à L6. La relecture Argon ajoute
environ une demi-journée (comparaison par l'arbre syntaxique, analyse des scripts shell, paquets équilibrés). Le ciblage test par test
(L4, L5) représente environ la moitié de ce temps. Tout est réversible : supprimer l'option `--cible` et faire de `--sequentiel` le défaut ramène exactement le
comportement d'aujourd'hui.

## 8. Points à confirmer par l'utilisateur avant l'implémentation
- **Nom de la branche** : `optimisation-tests` proposé. Sans réponse, c'est ce nom.
- **Message de fin du contrôle ciblé** : **confirmé par l'utilisateur** (22/10/2026). La ligne distincte `CONTRÔLE CIBLÉ VERT : 7 tests sur 907 —
  ce n'est pas le contrôle complet exigé avant commit et compte rendu`, la phrase `TOUS LES CONTRÔLES SONT VERTS` étant réservée au complet.
- **Un commit par sujet** (rappel de l'utilisateur, 22/10/2026 : « à chaque sujet son commit »). Les fiches D18 et D19 de `PLAN_AND_REVIEW.md`,
  sans rapport avec ce plan, ont été commitées à part (`d383d1e`). L'étude, ce plan et les deux relectures forment eux aussi leur propre
  commit, sur `main`, avec la note de suspension d'`AGENTS.md` (déjà faits, avant toute implémentation).
- **Point d'étape après L3** : **sans arrêt** (décision de l'utilisateur, 22/10/2026 : « enchaîne sans arrêt »). Les mesures sont faites et notées, puis L4 et L5 suivent.
- **Fusion dans `main`** : plus tard, sur décision de l'utilisateur (« tout va dans une branche, on teste bien et plus tard on verra si on fusionne »). L6 ne demande pas la fusion : il la laisse en attente.
- **Animations de Textual** (relecture Fable) : **à mesurer au point d'étape, sans rien changer** (décision de l'utilisateur, 22/10/2026). Il s'agit de
  comparer la durée des tests d'écran avec et sans `TEXTUAL_ANIMATIONS=none`, puis de rendre compte à l'utilisateur, qui décide.
- La portée du contrôle d'avant commit (complet) et la granularité du ciblage (test par test, pas de rejeu complet par précaution) ont été
  tranchées par l'utilisateur.

## 9. Relecture Argon (`OPTIM_TESTS_ARGON.md`) : ce qui est repris
Chaque remarque a été vérifiée dans le code avant d'être reprise.

| Remarque | Verdict | Où dans le plan |
|---|---|---|
| 1. `sys.monitoring.DISABLE` et `restart_events()` pour un relevé presque gratuit | **reprise** : juste, et indispensable avec Textual | §4.3, §7 |
| 2. Tests d'écran en 10 à 12 paquets équilibrés plutôt que 137 processus | **reprise** : moins de démarrages et de morceaux de carte, même plancher ; les paquets sont équilibrés d'après les durées gardées dans la carte | §4.4 |
| 3.1 Relevé avant l'import du module de test et pendant `setUpModule` | **reprise** : vérifié, `test_console_ui.py:49-52` lit le manuel, le catalogue et le scénario au chargement | §4.3 |
| 3.2 Fonctions modifiées repérées par l'arbre syntaxique plutôt que par `git diff -U0` | **reprise et étendue** : la comparaison se fait avec les empreintes gardées dans la carte, et non avec le dernier commit. La carte reste ainsi juste même relevée sur des modifications non commitées | §4.3, §7 |
| 3.3 Examen de tous les arguments de `subprocess.Popen` | **reprise**, étendue au contenu d'un `bash -c "…"` | §4.3 |
| 4. `mktemp` pour `test_recette_helpers.sh`, carte écrite de façon atomique, verrou `fcntl.flock` | **reprise** telle quelle | §4.3, §4.4, §7 |
| 5. Dépendances des tests shell : fermeture des scripts sourcés | **reprise sous une forme plus automatique** : l'analyse calcule les dépendances, `# cible:` sert seulement à en ajouter. Deux détails de la relecture sont inexacts sans changer la conclusion : `acceptance_mca.sh` ne source que le Day-0 (`acceptance_mca.sh:38`), pas `mca/recette/outils_agent.sh` ; `test_download_script_helpers.sh:33` ne lit pas `mca/projects.yaml` lui-même, il appelle une fonction du script 1 qui le lit (`offline_images_download_script_kiac_mca.sh:139`), ce que la fermeture retrouve | §4.3 |
| 6.1 Heure forcée à 20 h 25 dans le test du soir, pour une preuve à chaque passage | **reprise** : l'horloge est déjà injectable (`mca/console/lancement.py:129`) | §4.1 |
| 6.2 Compteurs périmés dans `AGENTS.md` §3 (`713` et `130` au lieu de 770 et 137) | **reprise**, à corriger au lot L6 avec le reste du §3 | §6 |

Ajouts du plan nés de cette relecture : rejouer en `--cible` les tests en échec au dernier passage, et noter que les fils d'exécution de la
console peuvent ajouter un test de trop à la carte, jamais en faire oublier un.

## 10. Relecture Fable (`OPTIM_TESTS_FABLE.md`) : ce qui est repris
Chaque remarque a été vérifiée dans le code avant d'être reprise.

| Remarque | Verdict | Où dans le plan |
|---|---|---|
| 2.1 L'horloge n'est pas transmise par l'écran ; preuve par `TZ` ; `ecran.etat` déjà vérifié ; audit déjà fait | **reprise** : vérifié (`ecrans.py:389`). Elle remplace l'heure forcée dans le test, reprise de la relecture Argon, qui aurait exigé de modifier la console ou de remplacer `time` dans tout le processus | §4.1, §5 |
| 2.2 Sous-processus Python lancés avec `-c` ; script qui lance du Python | **reprise** : vérifié (`test_console_fil.py:485`, `test_console_scenario.py:494`). Tests « non traçables » toujours joués ; le second cas était déjà couvert par la fermeture des scripts lancés, précisée | §4.3, §7 |
| 2.3 Empreinte de la carte différente de `HEAD` | **déjà résolu** : la relecture porte sur la version d'avant la relecture Argon. Le plan compare désormais le disque aux empreintes gardées dans la carte, et non à `HEAD` | §4.3 |
| 2.4 Verdict ciblé distinct du verdict complet | **reprise**, à confirmer (§8). Correction : « VERT : » ne contient pas « VERTS », la commande de lecture d'`AGENTS.md` doit donc ajouter `CIBLÉ` | §4.3, §6, §8 |
| 2.5 `setUpClass` et `setUpModule` | **reprise** : rattachement à la classe pour `setUpClass`, au module pour l'import et `setUpModule` | §4.3 |
| 2.6 Graphe statique des imports | **reprise** : couvre aussi un module déjà importé par un module de test précédent dans le même processus | §4.3 |
| 3.1 `DISABLE` aussi pour le code hors projet | **reprise** | §4.3 |
| 3.2 Fils d'exécution couverts ; ignorer les `open` de `.py`/`.pyc` | **reprise** | §4.3 |
| 3.3 Verrou par fichier `O_EXCL` parce que « `flock` n'est pas disponible sur macOS » | **non reprise** : c'est la commande `flock` qui manque sur macOS ; la fonction Python `fcntl.flock` existe (vérifié : `python3 -c "import fcntl; fcntl.flock"`) et libère le verrou à la mort du processus, ce qu'un fichier `O_EXCL` ne fait pas | §4.4 |
| 3.4 Somme des `skipped`, `FAILED (…)` recomposé | **reprise** : vérifié (`test_mca_core.py:586`, `test_console_execution.py:639`) | §4.4 |
| 3.5 Liste des modules gardée dans `check_all.sh` | **reprise** (`MODULES_PYTHON`) | §4.4, §6 |
| 3.6 Contrôles longs nécessaires pour L1 et L2 ; les regrouper | **reprise en partie** : les contrôles longs sont annoncés, mais chaque lot garde son propre commit (consigne de l'utilisateur : « à chaque sujet son commit ») | §3, §5 |
| 3.7 Commiter les documents de l'étude sur la branche | **reprise**, en commit à part (un sujet par commit, consigne de l'utilisateur) ; les fiches D18/D19, d'un autre sujet, ont été commitées séparément (`d383d1e`) | §5, §8 |
| 3.8 Compteurs d'`AGENTS.md` formulés sans chiffre ; avis d'IA ajoutés à `AGENTS.md` §4 | **reprise** | §6 |
| 4. Point d'étape après L3 | **reprise** : arrêt et accord de l'utilisateur avant L4-L5, conforme à la règle n° 1 | §5, §8 |
| 4. `TEXTUAL_ANIMATIONS=none` | **mesure au point d'étape**, sans rien changer (décision de l'utilisateur) | §5, §8 |

Au passage, les titres du §4 ont été remis en accord avec le §5 : le parallélisme est le lot L3 (§4.4), le ciblage les lots L4 et L5 (§4.3).

## 11. Guide d'implémentation pas à pas (pour l'agent qui code, par exemple Sonnet 5.5)
Ce guide dit **quoi faire, dans quel ordre, avec quelles commandes et quelles preuves**. La conception est aux §4.1 à §4.4, les critères au §5.
Les numéros de ligne cités sont ceux du 22/10/2026 : les vérifier par `grep -n` avant chaque modification.

### 11.0 Règles du chantier (à relire avant chaque lot)
1. **Feu vert** : ne commencer que si l'utilisateur a dit explicitement d'implémenter ce plan (ou un lot précis). Ne **pas** lui demander
   « Voulez-vous que je l'implémente ? » (`AGENTS.md` §1) : il le dit de lui-même.
2. **Branche** : tout se fait sur `optimisation-tests` (§3). Avant chaque commit : `git branch --show-current` doit afficher `optimisation-tests`.
3. **Ordre strict, un lot = un sujet = un commit** : L0 → L1 → L2 → L2 bis → L3 → **point d'étape (ARRÊT)** → L4 → L5 → L6.
   Ne jamais mélanger deux lots dans un commit. Ne jamais commencer un lot avant que le précédent soit commité **et poussé**
   (`git push`, sur la branche ; `git log origin/optimisation-tests..` doit être vide avant de passer au lot suivant).
4. **Tests suspendus** (§ en tête) : ne lancer que les tests du lot en cours, puis le contrôle complet juste avant le commit du lot.
5. **Hors cluster** : aucun `kubectl`, `kiac`, Day-0 ni script de recette lancé directement ; les tests existants utilisent déjà des faux.
6. **Éditer avec les outils d'édition** (Edit / Write), pas avec `sed` (BSD sur macOS, échecs silencieux) ; jamais de heredoc non protégé
   contenant des backticks. Après chaque modification : `git diff` relu.
7. **Prouver qu'un test mord** (qu'il échoue quand on casse ce qu'il vérifie), **toujours dans une copie jetable**, jamais dans le projet :
   ```bash
   C=/tmp/mca-t75/<lot>; rm -rf "$C"; mkdir -p "$C/bin"
   rsync -a --exclude .git --exclude .venv-console --exclude offline-images --exclude .test-tmp ./ "$C/projet/"
   for o in kubectl kiac sudo ssh; do printf '#!/bin/sh\necho "faux %s appelé" >&2; exit 99\n' "$o" > "$C/bin/$o"; chmod +x "$C/bin/$o"; done
   # casser le comportement visé dans $C/projet (outil Edit), puis, depuis $C/projet :
   cd "$C/projet" && PATH="$C/bin:$PATH" python3 -m unittest <module.Classe.test>        # tests d'écran : /Users/…/mca/.venv-console/bin/python
   ```
   (incident du 21/10 : une ancienne version d'un script, testée sans faux outils, a touché le vrai cluster ; `AGENTS.md` §5).
8. **Ne jamais assouplir un test** pour le faire passer. Si un test sans rapport avec le lot échoue : s'arrêter, le noter au journal, rendre compte.
9. **Journal** : chaque validation réellement faite (commande et résultat, durée) va dans la fiche T75 de `PLAN_AND_REVIEW.md`.
10. **Documentation** : à chaque lot, rechercher (`grep -rn` sur les `*.md` hors `legacy/`) ce que le lot change, et mettre à jour (§6).
11. **Au moindre doute** (résultat inattendu, critère impossible à tenir, choix non prévu ici) : s'arrêter et poser une question qui se suffit à
    elle-même (`AGENTS.md` §7).
12. **Corriger jusqu'au vert, et corriger les défauts rencontrés** (autorisation de l'utilisateur, 22/10/2026 : « si un ou l'autre test ne passe
    pas, tu corriges évidemment jusqu'à ce que ça passe. Idem pour les bugs quand tu en vois un, tu corriges selon tes recommandations, je verrai
    si je change ce que tu as fait demain ») :
    - un test qui échoue est corrigé **à sa cause** (code ou test réellement faux), **jamais assoupli** (règle 8) ; la preuve qu'il mord reste exigée ;
    - un défaut trouvé en chemin, même hors du lot, est corrigé selon la recommandation de l'agent, **dans son propre commit** sur la branche
      (un sujet, un commit), avec son test qui échoue avant et passe après ;
    - chaque correction de ce genre est notée dans `CHOIX_A_REVOIR.md` §7 (ce qui a été fait, les alternatives, comment revenir dessus) et au journal ;
    - restent interdits sans demande : le cluster (`AGENTS.md` §2), la fusion dans `main`, toute action difficilement réversible. Pour cela,
      ou si une correction demanderait de trancher une question de fond (comportement de la chaîne, sécurité), s'arrêter et le dire.

Commandes de base :
```bash
./check_all.sh > /tmp/check.log 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|EN ÉCHEC|^Ran " /tmp/check.log     # contrôle complet (≈ 6 min avant L3)
python3 -m unittest --durations 20 <module>[.Classe[.test]]                                          # tests unitaires (sans -I)
.venv-console/bin/python -m unittest --durations 20 test_console_ui[.Classe[.test]]                  # tests d'écran
```
Avant le commit de L1, le contrôle complet est rouge de 20 h à minuit à cause du défaut que L1 corrige : c'est attendu, et c'est dit au journal.

### 11.1 L0 — branche, fiche T75, documents de l'étude
1. `git status --short` doit être **vide**, et `git log origin/main..main` aussi (tout est commité et poussé : l'étude, ce plan, les relectures et
   la note de suspension sont déjà sur `main`). `git switch main && git pull --ff-only` si besoin. Si `git status` montre une **nouvelle relecture
   ou une note** arrivée entre-temps (relecture Argon : ne pas bloquer pour cela), la regarder : si c'est un document sans rapport avec le code,
   la commiter seule sur `main` et la pousser (un sujet, un commit, `AGENTS.md` §1), puis continuer. Tout autre écart (code, script, configuration
   modifiés) : s'arrêter et demander.
2. `git switch -c optimisation-tests` ; `git branch --show-current` → `optimisation-tests`.
3. `PLAN_AND_REVIEW.md` §6 : fiche `### T75 — Accélérer les contrôles rejoués à chaque modification (./check_all.sh) — EN COURS (accord explicite
   de l'utilisateur, <date>)`, au-dessus de T74, dans le format des fiches voisines : objectif (6 min → ≈ 20 s, ciblage test par test), lots,
   renvoi à ce plan. Une ligne au journal (§8). Tableau « Où en est-on » mis à jour si T75 y a sa place.
4. Commit (document seulement ; pas de contrôle complet, puisque les tests sont suspendus et qu'aucun code ne change) : `git add PLAN_AND_REVIEW.md`,
   message : « T75 L0 : fiche de la tâche d'accélération des tests, sur la branche optimisation-tests » ; puis `git push -u origin optimisation-tests`.

### 11.2 L1 — le test du soir
Fichier : `test_console_ui.py` (ligne 1659 seulement).
1. **Reproduire le défaut à n'importe quelle heure** (fuseau qui met l'heure locale à 22 h) :
   ```bash
   h=$(date -u +%H); d=$(( (22 - 10#$h + 24) % 24 )); if [ "$d" -le 14 ]; then TZS="Etc/GMT-$d"; else TZS="Etc/GMT+$((24 - d))"; fi
   TZ=$TZS date +%H                                         # doit afficher 22
   T=test_console_ui.TestLancementParMode.test_ctrl_c_pendant_un_script_qui_a_repris_le_terminal_s_affiche_interrompu
   TZ=$TZS .venv-console/bin/python -m unittest $T          # attendu AVANT correction : FAILED, « '-2' unexpectedly found »
   ```
2. Remplacer `self.assertNotIn("-2", " ".join(ecran.texte_journal))` par `self.assertNotIn("code -2", " ".join(ecran.texte_journal))`.
3. `TZ=$TZS … $T` → OK ; sans `TZ` → OK.
4. **Morsure** (règle 7) : dans la copie, faire écrire au journal de l'écran d'exécution une ligne contenant « code -2 » (repérer l'écriture du
   bilan « Interrompu (code …) … Journal : » par `grep -n "Journal :" mca/console/ui/ecrans.py`) : le test doit échouer sur la ligne 1659.
5. Recherche de la même faute : `grep -nE 'assert(Not)?In\("-?[0-9]' test_*.py` ; tout cas qui porte sur un texte contenant un chemin ou une heure
   est corrigé de la même façon (aucun attendu, d'après la relecture Fable).
6. Contrôle complet (≈ 6 min) vert ; journal ; commit : « T75 L1 : le test d'écran de Ctrl+C ne dépend plus de l'heure (il échouait chaque soir de
   20 h à minuit) ».

### 11.3 L2 — mode débogage d'asyncio coupé
Fichiers : `test_console_ui.py` (`BaseEcran`, nouveau test-témoin), `ALL_COMMANDS.md` (rubrique de `check_all.sh`).
1. Mesure avant : `.venv-console/bin/python -m unittest --durations 10 test_console_ui` (≈ 290 s) → journal.
2. Dans `BaseEcran` (après `setUp`, `test_console_ui.py:209`) ; vérifier qu'`asyncio` est importé en tête du module (sinon l'ajouter) :
   ```python
   async def asyncSetUp(self):
       await super().asyncSetUp()
       # IsolatedAsyncioTestCase impose le mode débogage d'asyncio, qui enregistre la pile de chaque tâche programmée (≈ 40 % du temps
       # des tests d'écran). MCA_TESTS_ASYNCIO_DEBUG=1 le rétablit, pour un passage occasionnel (coroutine jamais attendue, avec sa pile).
       asyncio.get_running_loop().set_debug(os.environ.get("MCA_TESTS_ASYNCIO_DEBUG") == "1")
   ```
   Aucune sous-classe n'a d'`asyncSetUp` aujourd'hui (`grep -n asyncSetUp test_console_ui.py` vide) ; toute future sous-classe qui en ajoute un
   doit appeler `await super().asyncSetUp()`.
3. Test-témoin :
   ```python
   class TestBoucleHorsModeDebogage(BaseEcran):
       """Les tests d'écran tournent hors du mode débogage d'asyncio (sinon ils redeviennent lents sans que personne ne le voie)."""

       async def test_la_boucle_n_est_pas_en_mode_debogage_sauf_demande(self):
           self.assertEqual(asyncio.get_running_loop().get_debug(), os.environ.get("MCA_TESTS_ASYNCIO_DEBUG") == "1")
   ```
4. Preuves : témoin vert ; `MCA_TESTS_ASYNCIO_DEBUG=1 … TestBoucleHorsModeDebogage` vert (le mode revient) ; dans la copie, sans
   `asyncSetUp` : témoin rouge. Mesure après : série d'écran ≤ 200 s, 138 tests verts.
5. `ALL_COMMANDS.md` : `MCA_TESTS_ASYNCIO_DEBUG` (effet, quand s'en servir). Contrôle complet vert ; commit : « T75 L2 : tests d'écran hors du
   mode débogage d'asyncio (≈ 290 s → ≈ 185 s) ; MCA_TESTS_ASYNCIO_DEBUG=1 le rétablit ».

### 11.4 L2 bis — découpage du test de 26 s, attentes des tests de lancement
**a) Découpage** (`test_console_ui.py`) :
1. Remplacer la méthode `test_chaque_commande_lancable_du_catalogue_arrive_a_l_executeur_ou_a_la_suspension` (ligne 1748) par :
   ```python
   LANCABLES = [c for c in COMMANDES if c.lancable and c.id not in (lancement.COMMANDE_TEST, lancement.COMMANDE_CONSOLE)]


   class TestChaqueCommandeLancable(BaseLancement):
       """Chaque commande lançable du catalogue, une par test (T75) : parcours par les écrans avec les valeurs de formulaire par défaut ;
       exécuteur si pas de saisie, suspension sinon ; jamais `--oui` ni `CONFIRM_*` (les faux le vérifient à chaque appel)."""

       async def parcourir(self, id_):
           commande = self.commande(id_)
           app = self.app()
           async with app.run_test(size=TAILLE) as pilot:
               screen = await self.ouvrir_commandes(pilot, app)
               # … corps de la boucle d'origine (lignes 1756 à 1778), pour cette seule commande, qui remplit `valeurs` …
           attendu = [execution.construire_argv(commande, valeurs)]
           recu, rien = (self.suspensions.argv, self.commandes_lancees.argv) if commande.saisie_possible else (self.commandes_lancees.argv, self.suspensions.argv)
           self.assertEqual(recu, attendu)
           self.assertEqual(rien, [])
           self.assertEqual(len(app.historique.entrees()), 1)


   def _test_de_la_commande(id_):
       async def test(self):
           await self.parcourir(id_)
       test.__doc__ = f"« {id_} » arrive à l'exécuteur ou à la suspension avec l'argv attendu."
       return test


   for _commande in LANCABLES:
       setattr(TestChaqueCommandeLancable, "test_" + re.sub(r"[^0-9A-Za-z]", "_", _commande.id), _test_de_la_commande(_commande.id))


   class TestCouvertureDesCommandesLancables(unittest.TestCase):
       def test_un_test_par_commande_lancable(self):
           noms = [n for n in dir(TestChaqueCommandeLancable) if n.startswith("test_")]
           self.assertEqual(len(noms), len([c for c in COMMANDES if c.lancable]) - 2)     # sauf le test (écran dédié) et « console »
   ```
   (`import re` en tête si absent ; deux identifiants qui donneraient le même nom de méthode feraient échouer le test de couverture, puisque
   `setattr` écraserait l'un par l'autre.)
2. Garder la propriété d'enchaînement (§4.2 bis) dans la même classe :
   ```python
       async def test_trois_lancements_a_la_suite_dans_la_meme_application(self):
           "Après un lancement, Échap ramène à la liste, qui sert de nouveau ; l'historique s'allonge (propriété du parcours d'origine)."
           # trois identifiants pris dans LANCABLES : deux sans saisie, un avec saisie ; même corps que parcourir(), dans UNE application,
           # avec `await pilot.press("escape")` et `await self.attendre(pilot, lambda: app.screen is screen)` après chacun ;
           # à la fin : argv reçus par chaque faux dans l'ordre, et len(app.historique.entrees()) == 3
   ```
3. Preuves : 43 tests engendrés, le test de couverture et le test d'enchaînement verts ; le plus long < 3 s
   (`--durations 5 test_console_ui.TestChaqueCommandeLancable`). **Morsure par le chemin de l'écran, pas par le catalogue** (relecture Fable) :
   fausser `mca/console/commandes.toml` ne mord pas, car l'attendu (`execution.construire_argv`) est calculé depuis la même entrée du catalogue
   et change avec lui. Dans la copie, faire plutôt altérer par l'écran l'argv d'un seul identifiant : à l'appel de `lancement.preparer`
   (`mca/console/ui/ecrans.py:389`), retirer une valeur quand `commande.id == "day0-verify"`. **Seul** `test_day0_verify` doit échouer. En
   ajoutant `--oui` au lieu d'en retirer, les faux le refusent d'eux-mêmes.

**b) Attentes des tests de lancement** (`test_console_execution.py`, table du §4.2 bis) :
1. Mesure avant : `python3 -m unittest --durations 30 test_console_execution` → journal.
2. Un test à la fois : réduire l'attente choisie **par le test** et sa borne basse ; laisser la borne haute ; jamais sous 0,2 s ; ne pas
   toucher `mca/console/execution.py` ni `test_delai_par_defaut_du_kill_est_d_au_moins_10_secondes`.
3. Après chaque test modifié : 5 passages verts (`for i in 1 2 3 4 5; do python3 -m unittest <id> || break; done`) et une morsure dans la copie.
   Exemples : pour `test_un_defaut_…_de_se_nettoyer`, faire envoyer SIGTERM tout de suite (délai 0) → le nettoyage n'a pas lieu → rouge ;
   pour `test_sigkill_seulement_apres_les_deux_delais`, faire tuer tout de suite → durée < borne basse → rouge.
4. Mesure après : module ≤ 9 s. `ALL_COMMANDS.md` : rien (comportement de la console inchangé).
5. Contrôle complet vert ; commit : « T75 L2 bis : un test par commande lançable au lieu d'un parcours de 26 s ; attentes des tests de
   lancement raccourcies (≈ 16 s → ≈ 8 s), valeurs réelles de la console inchangées ».

### 11.5 L3 — lancement en parallèle
Fichiers : `check_all.sh` ; nouveaux `mca/outils/lancer_controles.py` et `test_lancer_controles.py` ; `test_recette_helpers.sh:8`.
`mca/outils/` n'entre dans aucune image (les `Dockerfile.*` et le script 1 copient des fichiers nommés : vérifié par la relecture Fable).
1. **`check_all.sh`** garde ses tableaux et la même liste de contrôles, dans le même ordre d'affichage :
   - `SCRIPTS=(…)` (inchangé) : `bash -n` reste en bash, avant l'ordonnanceur (≈ 0,1 s) ;
   - chaque contrôle shell garde **exactement** sa commande de verdict d'aujourd'hui (`bash -c './test_day0_generation.sh | tail -3 | … | grep -q "RÉUSSISSENT"'`…),
     passée telle quelle à l'ordonnanceur avec son titre : la logique de verdict ne change pas ;
   - `MODULES_PYTHON=(test_mca_core … test_osv_db_refresh test_lancer_controles)` : la ligne `python3 -m unittest …` devient ce tableau ;
   - options : `--sequentiel` (ancien déroulé, sortie en direct) ; plus tard `--cible` (L5). Variable `MCA_CHECK_PROCESSUS`.
2. **`lancer_controles.py`** (Python standard ; lancé par `python3`) :
   - entrée : la liste des contrôles (titre, commande, type : `shell`, `shellcheck`, `unittest` module, `ecran` liste d'identifiants), le Python
     des tests d'écran (`.venv-console/bin/python`, absent ⇒ mention « SAUTÉS » d'aujourd'hui), le nombre de processus ;
   - tests d'écran : identifiants obtenus par `unittest.defaultTestLoader` (comme dans l'étude), répartis en paquets par l'algorithme
     « le plus long d'abord dans le paquet le moins chargé », d'après `.test-tmp/durees-des-tests.json` (écrit à chaque contrôle complet à partir
     de `--durations 0` ; remplacé par la carte au lot L4) ; à défaut (premier passage), une classe par paquet ;
   - `--sequentiel` passe par le même ordonnanceur, un contrôle à la fois, sortie en direct : même environnement qu'en parallèle ;
   - tous les contrôles triés du plus long au plus court (durées connues, sinon : écran, puis modules, puis shell) ;
   - chaque processus : `start_new_session=True`, `stdin=subprocess.DEVNULL`, sortie capturée ; Ctrl+C ou SIGTERM de l'ordonnanceur ⇒ SIGTERM à
     chaque groupe de processus, SIGKILL 5 s après, code de sortie 130 ;
   - verrou : `fcntl.flock(fd, LOCK_EX | LOCK_NB)` sur `/tmp/mca-check-all.lock`, nouvel essai chaque seconde, message unique
     « un autre ./check_all.sh est en cours : attente… », abandon après 15 min ;
   - affichage **à la fin, dans l'ordre d'aujourd'hui** : `=== titre ===` puis `  OK  titre` ou `  ÉCHEC  titre` (avec, en cas d'échec, toute la
     sortie capturée du contrôle) ; totaux des tests unitaires `Ran N tests` (somme) puis `OK (skipped=k)` ou `FAILED (failures=a, errors=b, skipped=k)`,
     idem pour l'écran ; ligne de verdict d'aujourd'hui (`TOUS LES CONTRÔLES SONT VERTS` + mentions, ou `AU MOINS UN CONTRÔLE EN ÉCHEC`) ;
     pendant l'attente, une seule ligne de progression sur la sortie d'erreur (`[37/165] …`) ;
   - code de sortie 0 si et seulement si tout est vert.
3. `test_recette_helpers.sh:8` : `mkdir -p "$HERE/.test-tmp"; OUT="$(mktemp -d "$HERE/.test-tmp/recette.XXXXXX")"` (le `trap` de la ligne 9 reste).
4. **`test_lancer_controles.py`** (faux contrôles dans un dossier temporaire : petits scripts shell et petits modules `unittest`) : verdict vert et rouge,
   sortie d'un échec affichée en entier, sommes de `Ran` et de `skipped`, `FAILED (…)` recomposé, ordre d'affichage fixe quel que soit l'ordre de fin,
   paquets équilibrés (durées données), repli une classe par paquet, verrou (un second lanceur attend), Ctrl+C qui arrête aussi les petits-enfants,
   `--sequentiel` au même verdict, code de sortie.
5. Preuves : `test_lancer_controles` vert ; un premier contrôle complet (il écrit les durées) puis **10 contrôles complets consécutifs verts**
   (`for i in $(seq 10); do /usr/bin/time -p ./check_all.sh > /tmp/check.$i.log 2>/tmp/temps.$i || echo "ÉCHEC $i"; done`), durées notées ;
   mêmes totaux qu'avec `--sequentiel` ; un test cassé exprès dans la copie → `ÉCHEC`, sortie affichée, code ≠ 0 ; `shellcheck` sans avertissement.
6. Documents : `ALL_COMMANDS.md` (`--sequentiel`, `MCA_CHECK_PROCESSUS`, verrou), `AGENTS.md` §3 (liste des étapes, `MODULES_PYTHON`).
   Contrôle complet vert ; commit : « T75 L3 : ./check_all.sh en parallèle (≈ 6 min → ≈ N s), même verdict ; --sequentiel pour l'ancien déroulé ».

### 11.6 Point d'étape — mesures, sans arrêt
1. Mesurer : 3 contrôles complets (durée de chacun) ; série d'écran avec et sans `TEXTUAL_ANIMATIONS=none` (même commande, la variable devant),
   sans rien changer au projet.
2. Noter au journal (et reprendre au compte rendu final) : durée réelle du contrôle complet, gain par jour (30 à 50 passages), ce que le ciblage
   (L4, L5) peut encore faire gagner par passage, effet mesuré des animations de Textual.
3. **Continuer avec L4** : l'utilisateur a décidé d'enchaîner sans arrêt (22/10/2026).

### 11.7 L4 — relevé de la carte
Fichiers : nouveaux `mca/outils/relever_tests.py` (lanceur `unittest` instrumenté) et `mca/outils/carte_des_tests.py` (fonctions pures :
empreintes, graphe des imports, analyse des scripts shell, fusion, lecture et écriture) ; `lancer_controles.py` (utilise le relevé en mode
complet) ; nouveau `test_carte_des_tests.py` (dans `MODULES_PYTHON`).
1. **`relever_tests.py`** : `python relever_tests.py --racine R --partielle F.json ID…` se comporte comme `python -m unittest ID…` (même sortie, même
   code de sortie) et écrit en plus sa carte partielle. Squelette :
   ```python
   M = sys.monitoring
   OUTIL = next(i for i in (M.COVERAGE_ID, 2, 3, 4, 5) if M.get_tool(i) is None)   # 1 est libre aujourd'hui ; repli si `coverage` l'occupe
   M.use_tool_id(OUTIL, "mca-carte-des-tests")

   def au_debut(code, _offset):
       if dans_le_projet(code.co_filename):            # chemin réel sous R, hors .venv-console/ et .test-tmp/
           releve.noter_fonction(code.co_filename, code.co_qualname)
       return M.DISABLE                                # plus jamais rappelé pour ce code avant le prochain restart_events()

   M.register_callback(OUTIL, M.events.PY_START, au_debut)
   M.set_events(OUTIL, M.events.PY_START)
   sys.addaudithook(crochet)                           # « open », « subprocess.Popen », « os.system », « os.posix_spawn », « os.exec »
   ```
   - clé courante du relevé : `("module", nom)` pendant l'import de chaque module de test (les importer un par un par `importlib.import_module`
     **avant** de charger les tests) et pendant `setUpModule` ; `("classe", module.Classe)` pendant `setUpClass` ; l'identifiant du test entre
     `startTest` et `stopTest` (sous-classe de `unittest.TextTestResult`). **À chaque changement de clé : `M.restart_events()`** ;
   - pose de la clé pendant `setUpModule` et `setUpClass` (relecture Argon : `unittest` les appelle lui-même, hors de `TestResult`, et
     `setUpClass` est souvent **hérité**, par exemple de `BaseEcran` ou `BaseLancement`). Après le chargement, pour **chaque classe concrète** du
     lot à jouer, envelopper la méthode **telle que cette classe la voit**, héritée ou non :
     ```python
     def envelopper_setupclass(cls):
         origine = cls.setUpClass                       # méthode de classe déjà liée à cls (héritée ou propre, ou celle, vide, de TestCase)
         def setUpClass(klass):
             releve.poser_cle(("classe", f"{klass.__module__}.{klass.__qualname__}"))
             try:
                 origine()
             finally:
                 releve.poser_cle(None)
         cls.setUpClass = classmethod(setUpClass)        # posé sur cls seulement : les autres classes gardent leur propre enveloppe
     ```
     Même principe pour `setUpModule` : remplacer l'attribut `setUpModule` du module (`sys.modules[nom]`) s'il existe. Argon proposait plutôt de
     surcharger `unittest.TestSuite._handleClassSetUp` et `_handleModuleFixture` : plus court, mais ce sont des méthodes **internes** de `unittest`,
     susceptibles de changer d'une version de Python à l'autre (même raison qu'au §4.2 pour `_setupAsyncioRunner`). On ne s'en sert que si
     l'enveloppe ci-dessus se révèle impossible, et on le note au journal ;
   - crochet d'audit : ne jamais lever d'exception ; ignorer ce qui est hors de `R` ; `open` : garder seulement les fichiers de données (pas
     `.py`, `.pyc`) ; `subprocess.Popen` (`executable, args, cwd, env`) : découper `args` (liste, ou chaîne par `shlex.split`, y compris celle d'un
     `bash -c`), résoudre chaque élément par rapport à `cwd`, ramener au fichier d'origine tout chemin d'une copie du dépôt, garder les fichiers de
     `R` ; `shutil.copyfile` (`src, dst`) : noter la correspondance copie → origine, et ne pas compter comme lecture du test l'ouverture faite
     pour copier ; si l'exécutable est un Python lancé avec `-c` : lire le
     programme avec `ast`, relever ses `sys.path.insert(0, "…")` littéraux et ses `import` du projet (rattachés au niveau du fichier, §4.3) ; si
     l'exécutable est un Python sans fichier `.py` de `R` ni import du projet reconnu ⇒ test **non traçable** ;
   - en fin de passage : carte partielle (JSON) avec, pour chaque clé, fonctions `[fichier, nom qualifié]`, fichiers lus, fichiers lancés,
     `non_tracable`, durée, résultat (`ok`, `echec`, `saute`).
2. **`carte_des_tests.py`** :
   - `empreintes_python(texte)` → `{"fonctions": {nom_qualifié: sha256}, "module": sha256}` par `ast` : empreinte d'une fonction =
     `ast.dump(noeud)` (sans positions, donc insensible aux lignes et aux commentaires) ; empreinte du module = l'arbre **sans** les fonctions ni
     les méthodes (une fonction déplacée ne change rien) ; noms qualifiés construits comme `co_qualname` (`Classe.methode`) ;
   - **normalisation des noms** (relecture Argon), la même au relevé et dans l'arbre : on garde ce qui précède le premier `.<locals>.`
     (`co_qualname.split(".<locals>.")[0]`). Une fonction imbriquée, une `lambda` ou une compréhension est ainsi rattachée à la fonction de premier
     niveau, ou à la méthode, qui la contient, dont l'arbre inclut déjà le corps. Exemples dans le projet : les fonctions internes de
     `mca/console/console.py` (`_suspension_reelle`, `_fabrique_commande_reelle`), de `deroule.py` et d'`mca_controller.py`. Un nom introuvable
     après normalisation est rattaché au module ;
   - **décorateurs** : `ast.dump` d'un `FunctionDef` inclut sa `decorator_list`. Changer seulement un décorateur (une route `@app.post("/…")` du
     contrôleur, `@property`) change donc l'empreinte de la fonction ;
   - **noms en double** dans un même fichier (un `@property` et son `@x.setter`, qui portent le même nom qualifié ; une fonction définie dans les
     deux branches d'un `if`) : l'empreinte du nom est celle de **l'ensemble** des définitions, dans l'ordre du fichier. Changer l'une d'elles
     change le nom ;
   - `graphe_des_imports(racine)` : `Import` et `ImportFrom` résolus dans la racine et dans les dossiers que les tests ajoutent à `sys.path`.
     **Ces dossiers sont lus dans les tests**, pas fixés dans une liste (relecture Fable) : même passe `ast` sur les `test_*.py`, qui relève leurs
     `sys.path.insert(…)`, chemin littéral ou construit depuis `HERE` ou une constante comme `CONSOLE`. Aujourd'hui, cela donne la racine,
     `mca/console`, `mca/recette` et `mca/workers`, mais jamais `mca/renovate` (`test_osv_db_refresh.py` lance son script, il ne
     l'importe pas). `from ui import ecrans` → `mca/console/ui/ecrans.py`. Un chemin que l'analyse ne sait pas évaluer est signalé à l'écran ;
   - `dependances_shell(script)` : fichiers suivis par git (`git ls-files`) mentionnés dans le texte (chemin complet, ou `./nom` et `nom` pour les
     scripts de la racine ; dossier mentionné ⇒ ses fichiers), fermeture par les `.sh` trouvés, plus les lignes `# cible: …` ;
   - fusion des partielles et écriture **atomique** de `.test-tmp/carte-des-tests.json` (`….tmp` voisin puis `os.replace`) avec : version, date,
     tests (dont les tests shell, avec leurs dépendances), entrées de module et de classe, empreintes de chaque fichier relevé (contenu, et
     fonctions et module pour un `.py`), graphe des imports, durées, tests en échec.
3. **`test_carte_des_tests.py`** (mini-projet dans un dossier temporaire) : fonctions relevées test par test ; un seul rappel par fonction et par test
   (compteur) ; attribution import, `setUpModule`, `setUpClass` (propre, **hérité** d'une classe parente, **absent**) ; fichier de données lu ;
   `bash ./x.sh`, `python3 -I x.py`, `bash -c "…"` ; `python -c "import m"` ⇒ rattaché à `m.py` et à ses imports ; `python -c` sans import du
   projet ⇒ non traçable ; script lancé depuis une copie faite par `shutil.copy2` ⇒ rattaché au script d'origine, et les lectures faites pour
   copier ne rattachent rien ; empreintes : commentaire changé = même, fonction déplacée = même, corps changé = différent, fonction imbriquée et
   `lambda` (rattachées à la fonction qui les contient), décorateur seul changé = différent, `@property` et son `setter` (un seul nom), constante
   de module ; graphe des imports ; dépendances shell sur les vrais scripts (les trois cas du §4.3) ; écriture atomique (erreur simulée
   pendant l'écriture ⇒ ancienne carte intacte).
4. Preuves : surcoût = contrôle complet avec et sans relevé (variable `MCA_CARTE=0` pour la mesure, documentée), ≤ 45 s ; carte écrite ;
   10 contrôles complets consécutifs verts. Documents : `ALL_COMMANDS.md` (la carte, `MCA_CARTE`). Commit : « T75 L4 : carte des tests relevée
   à chaque contrôle complet (fonctions, fichiers, scripts lancés), surcoût N s ».

### 11.8 L5 — `./check_all.sh --cible`
Fichiers : `check_all.sh` (option), `carte_des_tests.py` (`choisir(carte, racine)`), `lancer_controles.py` (mode ciblé), nouveau
`test_check_all_cibles.py` (dans `MODULES_PYTHON`).
1. **Sélection** (règles du §4.3, dans cet ordre) :
   1. carte absente, illisible ou d'une autre version ⇒ contrôle complet annoncé (« carte des tests absente : contrôle complet, qui la crée ») ;
   2. fichiers à comparer : `git ls-files -co --exclude-standard` ; empreinte différente de la carte = modifié ; absent de la carte = nouveau ;
      présent dans la carte et disparu = modifié ;
   3. `.py` modifié : fonctions dont l'empreinte change ⇒ tests (et entrées de module ou de classe) qui les ont traversées ; empreinte du module
      changée ⇒ tests qui ont traversé ce fichier **ou** un fichier qui l'importe, de proche en proche ;
   4. fichier de test : méthodes de test changées ou nouvelles ⇒ jouées ; assistants ⇒ par la règle 3 ;
   5. autre fichier : tests qui l'ont lu ou lancé (y compris par la fermeture des scripts lancés), tests shell qui en dépendent ;
   6. toujours : tests en échec au dernier passage **qui existent encore** (relecture Argon : un identifiant renommé ou supprimé ferait échouer
      `unittest` ; on vérifie la présence de la méthode dans l'arbre actuel de son fichier de test, on écarte les autres et on le dit ; un test
      renommé est de toute façon retenu par la règle 4), tests non traçables, `bash -n` et `shellcheck` des scripts modifiés, `test_repo_hygiene.sh` ;
   7. `check_all.sh` ou `mca/outils/**` modifié ⇒ `test_lancer_controles`, `test_carte_des_tests`, `test_check_all_cibles`.
2. **Lancement** : tests unitaires par identifiant, regroupés par module ; tests d'écran en un processus s'ils sont peu nombreux (≤ 10), sinon en
   paquets ; tests shell entiers. `--cible` ne refait pas la carte, il met seulement à jour la liste des tests en échec (écriture atomique).
3. **Affichage** : en tête, chaque test retenu et sa raison, les fichiers modifiés qu'aucun test ne concerne ; en fin
   `CONTRÔLE CIBLÉ VERT : N tests sur M — ce n'est pas le contrôle complet exigé avant commit et compte rendu` (code 0) ou
   `CONTRÔLE CIBLÉ EN ÉCHEC : …` (code 1). **Jamais** la phrase `TOUS LES CONTRÔLES SONT VERTS`.
4. **`test_check_all_cibles.py`** : la liste du §4.3 (« Tests de l'outillage »), cas par cas, sur un mini-projet avec une carte fabriquée.
5. **Essai réel** : 5 modifications prises dans l'historique (`git log --stat`, commits qui touchent du code) ; pour chacune, dans une copie jetable
   au commit parent : contrôle complet (crée la carte), application du diff, puis **une faute injectée dans le code modifié** (par exemple une
   exception en tête de la fonction changée) : `--cible` doit être rouge comme le complet, et ne jouer qu'une petite partie des tests (nombre noté).
   Plus le cas du §5 : une fonction de `mca/console/execution.py` modifiée ne lance que les tests qui y passent.
6. Documents : `ALL_COMMANDS.md` (`--cible`), `AGENTS.md` §3 (règle et commande de lecture, §6). Contrôle complet vert ; commit : « T75 L5 :
   ./check_all.sh --cible ne joue que les tests en lien avec la modification ; verdict distinct du contrôle complet ».

### 11.9 L6 — documents, décision, clôture
1. Documents du §6, un par un (recherche `grep -rn check_all` hors `legacy/`) ; retirer la note de suspension en tête d'`AGENTS.md` §3 et de ce
   plan ; `AGENTS.md` §4 : ajouter `ETUDE_VITESSE_TESTS.md`, ce plan, `OPTIM_TESTS_ARGON.md`, `OPTIM_TESTS_FABLE.md`.
2. `ARCHITECTURE_ET_DECISIONS.md` §4 : ligne **D20** — « Contrôles rejoués à chaque modification : contrôle complet en parallèle avant chaque commit et
   chaque compte rendu ; pendant le travail, `./check_all.sh --cible` ne joue que les tests en lien avec la modification (test par test, console
   comprise, sans rejeu complet par précaution) ; verdict ciblé distinct ; pistes 1 à 5 de l'étude retenues » ; justification ; renvois.
3. `PLAN_AND_REVIEW.md` : T75 `TERMINÉE` avec les mesures finales ; journal. `ETUDE_VITESSE_TESTS.md` : statut « réalisée ».
4. Contrôle complet vert ; commit : « T75 L6 : documentation, décision D20, fin de la suspension des tests » ; poussée de la branche (D06).
4 bis. **Rejeu final de tous les tests** (demande de l'utilisateur, 22/10/2026 : « tu rejoueras tous les tests à la fin pour être sûr que tout
   fonctionne bien »), après le commit de L6 et sur la branche poussée : `./check_all.sh` (parallèle) **et** `./check_all.sh --sequentiel`,
   chacun vert ; mêmes totaux (`Ran …`, `skipped`) dans les deux ; tests d'écran compris (`.venv-console/` présent) ; `./check_all.sh --cible`
   juste après, sans modification, qui doit dire qu'aucun test n'est concerné. Résultats (les trois dernières lignes de chacun, durées) au journal
   et au compte rendu final.
5. Compte rendu final (`AGENTS.md` §6) : fichiers modifiés et pourquoi, mesures avant et après, ce qui a été vérifié et ce qui ne l'a pas été,
   dernière ligne du contrôle complet. **Pas de fusion dans `main`** : la branche reste testée telle quelle, l'utilisateur décidera plus tard (22/10/2026).

## 12. Deuxième relecture Argon (`OPTIM_TESTS_ARGON.md`, version actuelle) : ce qui est repris
Le fichier `OPTIM_TESTS_ARGON.md` contient maintenant la **deuxième** relecture d'Argon. La première, résumée au §9, n'a jamais été commitée : il
n'en reste que ce résumé. Chaque remarque a été vérifiée dans le code avant d'être reprise.

| Remarque | Verdict | Où dans le plan |
|---|---|---|
| 1. Le §4.4 parlait encore du test de 26 s et de 137 tests d'écran, alors que L2 bis passe avant L3 | **reprise** : après L2 et L2 bis, 181 tests d'écran ; ordre « du plus long au plus court », sans test de 26 s | §4.4 |
| 2.1 Trois tests de plus lancent `python -c` (`TerminalSousScriptReelTests`, `test_console_execution.py:654-660`) ; lire le programme pour y reconnaître `import execution` | **reprise et généralisée** : le programme de tout `python -c` est lu avec `ast`, et ses imports du projet sont rattachés au test (niveau fichier, avec leurs propres imports). Les cinq cas connus deviennent traçables ; « non traçable » ne reste qu'un filet | §4.3, §11.7 |
| 2.2 Boucles `sleep 0.1` des faux scripts d'interruption : rien à changer | **d'accord** : déjà sous le plancher de 0,2 s du §4.2 bis | — |
| 3. `setUpModule` et `setUpClass` appelés par `unittest` hors de `TestResult`, souvent hérités | **reprise pour le constat, pas pour le moyen** : enveloppe posée sur chaque classe concrète, héritage compris (modèle de code au §11.7), plutôt que de surcharger des méthodes internes de `unittest` ; tests « hérité » et « absent » ajoutés | §11.7 |
| 4.1 `co_qualname` des fonctions imbriquées : normaliser avant le premier `.<locals>.` | **reprise** : même normalisation au relevé et dans l'arbre | §11.7 |
| 4.2 Décorateurs inclus dans l'empreinte | **reprise**, avec un cas de plus trouvé en vérifiant : `@property` et son `setter` portent le même nom qualifié, d'où une empreinte commune aux définitions en double | §11.7 |
| 5. Test en échec au dernier passage, puis renommé ou supprimé | **reprise** : écarté s'il n'existe plus, et c'est dit | §4.3, §11.8 |
| 6. Étape 1 de L0 trop stricte si une relecture arrive entre-temps | **reprise** : une nouvelle relecture ou note est commitée seule sur `main` et poussée, puis on continue ; seul un écart de code arrête l'agent | §11.1 |

## 13. Deuxième relecture Fable (`OPTIM_TESTS_FABLE.md`, version actuelle) : ce qui est repris
La première passe de Fable reste dans l'historique git (`bdba74c`) et son verdict au §10. Chaque remarque a été vérifiée dans le code ou dans
l'historique git avant d'être reprise.

| Remarque | Verdict | Où dans le plan |
|---|---|---|
| 1. Vérifications de la nouvelle version (assistants, noms engendrés, table des attentes, fuseau, `asyncSetUp`, `--durations`, identifiant d'outil) | **d'accord** ; ajout du repli sur un autre identifiant d'outil si `coverage` occupe le premier | §11.7 |
| 2.1 Le lot L0 décrirait un état git qui n'existe plus | **déjà fait** : Fable a relu une version antérieure. Le commit `bdba74c` contient déjà l'en-tête « aucun commit d'implémentation sur `main` » et l'étape 1 « `git status` vide » (vérifié par `git show bdba74c:PLAN_OPTIMISATION_TESTS.md`). Le §8 est d'accord avec ces deux passages | — |
| 2.2 La morsure par `commandes.toml` ne mord pas | **reprise** : juste, l'attendu change avec le catalogue. Morsure par le chemin de l'écran (`ecrans.py:389`), un seul identifiant | §11.4, §5 |
| 2.3 Le découpage perd la preuve que l'écran s'enchaîne | **reprise** : test court de trois lancements à la suite | §4.2 bis, §11.4, §5 |
| 2.4 45 commandes lançables, dont 43 testées | **reprise** | §4.2 bis |
| 2.5 Scripts lancés depuis une copie du dépôt, hors de la racine | **reprise, avec un moyen plus précis** que ceux proposés : l'évènement d'audit `shutil.copyfile` ramène chaque chemin de la copie à son origine. Ces tests ne sont donc ni oubliés, ni joués à chaque fois ; le plancher de 7 s par `--cible` n'existe pas | §4.3, §11.7 |
| 2.6 Racines du graphe des imports lues dans les tests | **reprise** | §11.7 |
| 3.1 Une retouche d'`ALL_COMMANDS.md` rejoue toute la série d'écran | **reprise** dans les revers assumés | §4.3 |
| 3.2 `restart_events()` réarme aussi le code hors projet | **reprise** : « une interception par fonction distincte et par test, projet ou non », part du surcoût à mesurer | §4.3 |
| 3.3 Deux fichiers d'état ; premier passage sans durées | **reprise** : les durées passent dans la carte au lot L4 ; les 10 passages de L3 se comptent à partir du deuxième | §4.4, §5, §11.5 |
| 3.4 `--sequentiel` doit passer par l'ordonnanceur | **reprise** | §4.4, §11.5 |
| 3.5 Bornes basses de `InterruptionTests` à ≥ 0,2 s | **reprise**, explicitée dans la table | §4.2 bis |
| 3.6 Les tests d'écran ne relèvent aucun lancement de processus, c'est voulu | **reprise** pour éviter une fausse piste | §4.3 |
| 4. Point d'étape, animations de Textual | **d'accord**, rien à changer | — |
