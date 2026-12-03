# Deuxième relecture du plan d'accélération des tests (`OPTIM_TESTS_ARGON.md`)

> **Statut : seconde relecture de [`PLAN_OPTIMISATION_TESTS.md`](PLAN_OPTIMISATION_TESTS.md) (version de 656 lignes intégrant la piste 4 / L2 bis et le guide d'implémentation du §11).**
> Rien n'est implémenté (règle n° 1 d'[`AGENTS.md`](AGENTS.md)).

Toutes les remarques de la première relecture ont été intégrées et vérifiées au §9 de [`PLAN_OPTIMISATION_TESTS.md`](PLAN_OPTIMISATION_TESTS.md).
Après vérification ligne à ligne de la nouvelle version du plan (lots L0 à L6 et guide pas à pas du §11), voici **6 remarques ciblées** (cohérences internes et pièges d'implémentation dans le guide §11) à prendre en compte.

---

## 1. Petite incohérence résiduelle entre L2 bis (§4.2 bis) et L3 (§4.4) sur le « test de 26 s »

- **Constat** :
  - Au **Lot L2 bis** ([`PLAN_OPTIMISATION_TESTS.md` §4.2 bis](PLAN_OPTIMISATION_TESTS.md#L95-L106) et [§11.4](PLAN_OPTIMISATION_TESTS.md#L470-L511)), `test_chaque_commande_lancable_du_catalogue_arrive_a_l_executeur_ou_a_la_suspension` (26 s) est **remplacé** par 43 méthodes individuelles dans `TestChaqueCommandeLancable` (chacune durant < 2 s).
  - Or au **Lot L3** ([`PLAN_OPTIMISATION_TESTS.md` §4.4](PLAN_OPTIMISATION_TESTS.md#L232-L236)), qui s'exécute **après** L2 bis, le texte dit encore : *« Le test de 26 s part **seul et en premier**, suivi de `test_console_execution` (16 s) et `test_osv_db_refresh` (10 s). Les 136 autres tests d'écran sont répartis en 10 à 12 paquets… »* (et mentionne 137 tests d'écran au lieu des **180** tests après L2 et L2 bis : $137 + 1 - 1 + 43 + 1 = 181$ méthodes dans `test_console_ui.py`).
- **Correction recommandée dans le §4.4** :
  - Après L2 bis, le test de 26 s n'existe plus et `test_console_execution` est tombé à ≈ 8 s : l'ordonnanceur lance simplement en premier les contrôles les plus longs (`test_osv_db_refresh`, `test_console_execution`, `test_console_confirmations`, `test_day0_generation.sh`, `test_recette_helpers.sh` et les **10 à 12 paquets équilibrés** des **181** tests de `test_console_ui.py`).

---

## 2. Lot L2 bis (`test_console_execution.py`) : deux détails dans les lignes 656–705

En vérifiant [`test_console_execution.py`](test_console_execution.py) :
1. **Trois tests `python -c` supplémentaires dans `TerminalSousScriptReelTests` (lignes 656–705)** :
   - La méthode [`TerminalSousScriptReelTests.sous_pty`](test_console_execution.py#L648-L657) lance `subprocess.Popen([sys.executable, "-c", programme], ...)` où `programme` importe `execution` et appelle `execution.executer_terminal(...)`.
   - Comme il s'agit d'un `python -c` sans fichier `.py` en argument, la règle des **tests non traçables** du §4.3 s'appliquera aussi à ces **3 tests** (`test_code_propage_saisie_masquee_absente_saisie_visible_presente`, `test_ctrl_c_interrompt_le_script_et_il_est_reconnu`, `test_code_127_si_le_programme_est_introuvable`), en plus de `test_console_fil.py:485` et `test_console_scenario.py:494`.
   - De plus, `sous_pty` fait un `time.sleep(0.3)` avant chaque saisie (`test_console_execution.py:671`, soit 0,9 s sur les 3 appels) : si `execution.py` est déjà dans la chaîne `programme`, le crochet d'audit peut reconnaître `"import execution"` dans l'argument de `-c` (ou bien rattacher explicitement ces 3 tests à `mca/console/execution.py`) afin d'éviter de payer ces 3 tests à chaque `--cible` sans rapport avec la console.
2. **Boucle `sleep` après SIGINT dans `InterruptionTests` (`test_console_execution.py:194–200`)** :
   - `interrompre_apres` scrute toutes les `0.05 s` (`time.sleep(0.05)`) et les faux scripts `long.sh` / `tetu.sh` font `for i in $(seq 1 100); do sleep 0.1; done`. En bash, `trap ... INT` ne s'exécute qu'**après** la fin de la commande `sleep 0.1` en cours. C'est bien sous le seuil de 0,2 s fixé au §4.2 bis, il n'y a donc rien à y toucher.

---

## 3. Lot L4 (`§11.7`) : `unittest.TestSuite` exécute `setUpModule` et `setUpClass` en interne sans passer par `TestResult`

Dans [`PLAN_OPTIMISATION_TESTS.md` §11.7](PLAN_OPTIMISATION_TESTS.md#L586-L590), le guide indique :
> *« `setUpModule` et `setUpClass` sont enveloppés après le chargement pour poser la clé. »*

- **Piège d'`unittest`** :
  - `TestSuite.run(result)` appelle `_handleModuleFixture(test, result)` et `_handleClassSetUp(test, result)` qui cherchent `setUpModule` dans `sys.modules[ nom_module ]` et `setUpClass` sur la classe `test.__class__`.
  - Si un module ou une classe **n'a pas** défini de `setUpModule` ou `setUpClass`, mais que ses sous-classes ou ses attributs de classe font du travail, ou si l'on enveloppe `setUpClass` sur une classe parente (`BaseEcran`), `setattr(cls, "setUpClass", ...)` sur chaque sous-classe doit bien être un `@classmethod`.
  - **Plus simple et sans toucher aux classes ni aux modules** : dans [`relever_tests.py`](PLAN_OPTIMISATION_TESTS.md#L573), surcharger `unittest.TestSuite._handleModuleFixture` et `unittest.TestSuite._handleClassSetUp` (ou fournir une sous-classe de `TestSuite` au `TestLoader` via `suiteClass`). Ainsi, **tous** les `setUpModule` et `setUpClass` sont entourés au même endroit, même lorsqu'ils sont hérités.

---

## 4. Lot L4 (`§11.7`) : attention aux `co_qualname` des fonctions décorées et des fermetures (`<locals>`)

Dans [`PLAN_OPTIMISATION_TESTS.md` §11.7](PLAN_OPTIMISATION_TESTS.md#L597-L601), `empreintes_python(texte)` associe à chaque fonction son `co_qualname` et le compare aux noms relevés par `sys.monitoring`.
- **Deux cas particuliers dans le code du projet** :
  1. **Fonctions imbriquées (`f.<locals>.g`)** : par exemple dans `mca/console/deroule.py`, `mca/console/console.py` (`_suspension_reelle`, `_fabrique_commande_reelle`), `mca_controller.py`. Si `empreintes_python` ne calcule les empreintes que pour les fonctions de premier niveau (`fonction`) et les méthodes de classe (`Classe.methode`), alors un `co_qualname` contenant `.<locals>.` peut être ramené à son préfixe `co_qualname.split(".<locals>.")[0]`. Comme l'AST de la fonction englobante inclut déjà le corps de toutes ses fonctions imbriquées, **normaliser `co_qualname.split(".<locals>.")[0]` à la fois au relevé et dans l'AST** simplifie le code et couvre automatiquement les fonctions imbriquées, les compréhensions et les `lambda`.
  2. **Propriétés et méthodes décorées (`@property`, `@staticmethod`, `@classmethod`, `@app.get(...)`)** :
     - Si seul le décorateur d'une fonction change (par ex. la route `@app.post("/...")` dans `mca_controller.py`), `decorator_list` fait partie du nœud `ast.FunctionDef`. Tant que `ast.dump(noeud)` inclut `decorator_list`, la modification du décorateur change bien l'empreinte de la fonction.

---

## 5. Lot L5 (`§11.8`) : que faire quand un test a échoué au dernier passage mais a été supprimé ou renommé ?

Au [§11.8 point 1.6](PLAN_OPTIMISATION_TESTS.md#L629), `--cible` rejoue toujours *« les tests en échec au dernier passage »*.
- **Détail à prévoir** : si le test qui avait échoué vient d'être **renommé ou supprimé** par la modification en cours (par ex. en corrigeant ou réorganisant un fichier de test), passer son ancien identifiant à `unittest` ferait échouer `unittest` avec `AttributeError: type object '...' has no attribute 'test_ancien_nom'`.
- **Parade en une ligne** : avant de rejouer un test issu de la liste `en_echec` de la carte, vérifier qu'il existe encore dans l'AST actuel de son fichier de test (s'il a été renommé, sa nouvelle méthode est déjà retenue par la règle 1.4 « méthodes de test changées ou nouvelles »).

---

## 6. Lot L0 (`§11.1`) : vérification de `git status --short` à l'étape 1

Au [§11.1 étape 1](PLAN_OPTIMISATION_TESTS.md#L415-L417), le guide écrit :
> *« `git status --short` doit montrer **seulement** : `?? ETUDE_VITESSE_TESTS.md`, `?? OPTIM_TESTS_ARGON.md`, `?? OPTIM_TESTS_FABLE.md`, `?? PLAN_OPTIMISATION_TESTS.md`. »*

- **À vérifier avant de lancer L0** : s'assurer qu'aucun autre fichier de relecture ou de note n'a été créé entre-temps dans le dépôt (ou lister explicitement les fichiers attendus au moment où l'utilisateur donne le feu vert), afin que la consigne *« Autre chose : s'arrêter et demander »* ne bloque pas l'agent de manière imprévue dès l'étape 1.
