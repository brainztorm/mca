# Relecture du plan d'accélération des tests (avis de Claude Fable 5.1, 22/10/2026, deuxième passe)

> **Statut : avis, rien n'est décidé ni implémenté** (règle n° 1 d'`AGENTS.md`). Version relue : [`PLAN_OPTIMISATION_TESTS.md`](PLAN_OPTIMISATION_TESTS.md)
> à 656 lignes, telle que commitée dans `bdba74c` (§1 à §11, guide d'implémentation compris). Ma première passe (sur la version de 241 lignes)
> a été intégrée au plan (§10) : je ne la répète pas, je confirme ses reprises. Toutes les affirmations ci-dessous ont été **vérifiées dans le code**
> (fichier:ligne) ou par une commande sans effet (lecture, `git log`, comptage des commandes du catalogue) ; aucun test n'a été lancé (tests
> suspendus) ; aucun fichier du projet n'a été modifié en dehors de celui-ci.

## 1. Ce que j'ai vérifié dans la nouvelle version et qui tient
| Point du plan | Vérification | Verdict |
|---|---|---|
| §4.2 bis a) : assistants que le code du guide (§11.4) suppose | `BaseLancement` (`test_console_ui.py:1521`), `BaseLancement.commande(id_)` (l. 1527), `ouvrir_commandes` (l. 289), `selectionner`, `lancement.COMMANDE_TEST` / `COMMANDE_CONSOLE` (`mca/console/lancement.py:23-24`), `app.historique.entrees()` existent ; `re`, `asyncio`, `os`, `lancement` sont déjà importés (l. 8, 15, 16, 36) | ✅ |
| §4.2 bis a) : noms de méthode engendrés | aucun identifiant de commande ne contient autre chose que lettres, chiffres, `-` et `_` ; `re.sub(r"[^0-9A-Za-z]", "_", id)` ne produit **aucune collision** (compté sur le catalogue) | ✅ |
| §4.2 bis b) : la table des attentes | `sleep 2`, bornes ≥ 2,0 / < 7,0, délais 8 s / 4 s (`test_console_execution.py:462-472`) ; 0,6 + 0,6 et ≥ 1,2 (l. 474-487) ; `delai_term=1.0`, deux sous-tests (l. 150-168) ; `delai_term=0.5` aux l. 215, 229, 242, 261 avec bornes basses ≥ 0,5 (l. 225, 238) qui suivent la réduction ; `sleep 0.3` aux l. 84 et 124 | ✅ exact |
| §11.2 : la formule de fuseau | `d = (22 − h + 24) mod 24` ; `Etc/GMT-d` pour d ≤ 14 (UTC+d, borne 14 respectée), `Etc/GMT+(24−d)` sinon (24−d ∈ 1..9) : donne toujours 22 h locales. Le nom du dossier vient de `time.localtime()` (`lancement.py:115`), qui lit `TZ` au démarrage du processus | ✅ |
| §11.3 : `asyncSetUp` | aucune sous-classe de `BaseEcran` n'a d'`asyncSetUp` aujourd'hui (`grep` vide) ; `IsolatedAsyncioTestCase.asyncSetUp` existe et ne fait rien, `await super().asyncSetUp()` est sûr | ✅ |
| §11.5 : `unittest --durations` | option présente depuis Python 3.12 ; 3.15 des deux côtés | ✅ |
| §11.7 : identifiant d'outil `COVERAGE_ID` (1) | libre (`sys.monitoring.get_tool(1)` → `None`), comme 0 et 2 | ✅ (prévoir un repli sur 2–5 si un jour `coverage` tourne en même temps) |

## 2. À corriger

### 2.1 Le lot L0 décrit un état git qui n'existe plus (le plus urgent)
- Le plan dit en tête « **Aucun commit de ce plan sur `main`** » et le §11.1 exige, à l'étape 1, que `git status --short` montre **seulement** quatre
  fichiers non suivis (`ETUDE_VITESSE_TESTS.md`, `OPTIM_TESTS_ARGON.md`, `OPTIM_TESTS_FABLE.md`, `PLAN_OPTIMISATION_TESTS.md`), puis les commite en L0.
- **Réalité** : `git status` est vide, branche `main`, et le commit `bdba74c` (« Étude et plan d'accélération des tests (T75, non implémenté) ») contient
  déjà ces quatre fichiers **et** `AGENTS.md`, sur `main`. L'étape 1 de L0 s'arrêterait donc immédiatement (« autre chose : s'arrêter et demander »),
  et l'étape 4 n'aurait rien à commiter.
- **À réécrire** : en tête, « les documents de l'étude et du plan sont sur `main` (`bdba74c`) ; **tout le code** et toute modification ultérieure de
  ces documents vont sur la branche » ; §11.1 : étape 1 = `git status --short` **vide** (sinon s'arrêter) ; étape 4 = commit de la fiche T75 dans
  `PLAN_AND_REVIEW.md` **et** des corrections du plan et des avis (dont celles de cette relecture, si vous les retenez) ; §8, troisième point, à
  mettre d'accord (les documents ne « forment plus leur propre commit avant tout code » : c'est fait).

### 2.2 Lot L2 bis a) : la « morsure » proposée ne mord pas
Le §11.4 (étape 2) veut prouver que les tests engendrés mordent en « faussant l'argv d'une seule commande, par exemple dans
`mca/console/commandes.toml` ». Or le test compare ce que reçoit le faux exécuteur à `execution.construire_argv(commande, valeurs)`
(`test_console_ui.py:1774`, repris tel quel dans le squelette du guide), **calculé depuis la même entrée du catalogue** : fausser le `.toml` change
l'attendu et le reçu de la même façon, le test reste vert. La morsure doit casser **le chemin de l'écran**, pas le catalogue : dans la copie jetable,
faire que l'écran altère l'argv d'un seul identifiant (par exemple, à l'appel de `lancement.preparer` dans `mca/console/ui/ecrans.py:389`,
retirer une valeur ou ajouter `--oui` quand `commande.id == "day0-verify"`) : **seul** `test_day0_verify` doit échouer (et, avec `--oui`, les faux
le refusent d'eux-mêmes). Même remarque pour le critère d'acceptation de L2 bis au §5.

### 2.3 Lot L2 bis a) : une propriété disparaît avec le découpage, la garder dans un petit test
Le test de 26 s parcourt les 43 commandes **dans une seule application**, en revenant chaque fois à la liste (`escape`, puis attente de
`app.screen is screen`, l. 1777-1778). Il prouve donc aussi que l'écran **s'enchaîne** : après un lancement, la liste est de nouveau utilisable pour
le suivant, et l'historique s'allonge (l. 1782). Un test par commande, chacun dans sa propre application, ne le prouve plus. Garder un test court
d'enchaînement (deux ou trois commandes à la suite, dont une avec saisie, ≈ 1 à 2 s) à côté des 43 tests engendrés, et le dire au §4.2 bis.

### 2.4 Chiffres du §4.2 bis à rectifier
Compté sur le catalogue : **45** commandes lançables, dont 43 testées (le test et la console exclus), parmi lesquelles **12** demandent une saisie.
Le plan écrit « 43 commandes lançables, dont 12 qui demandent une saisie » : 43 est le nombre de commandes **testées**, pas de commandes lançables.
Le test de couverture (`len(lancables) - 2 == 43`) est juste.

### 2.5 Lots L4–L5 : `test_console_confirmations` lance les scripts **depuis une copie du dépôt**, hors de la racine relevée
`Bac.nouvelle_copie()` (`test_console_confirmations.py:115-127`, `copier_depot`) copie le dépôt dans un dossier temporaire et les tests y lancent
`recette_mca.sh`, `remise_a_zero_mca.sh`, etc. Les chemins vus par l'évènement `subprocess.Popen` sont donc **sous `/tmp/mca-confirmations.…`**,
pas sous la racine `R` : le relevé « scripts lancés » ne verra **aucun** script du projet pour ces tests (le §4.3 et le §11.7 filtrent sur « fichiers
de `R` »). Par un heureux hasard, la copie **ouvre** tous les fichiers suivis (évènement `open`, en lecture, dans `setUpClass`), ce qui rattache ces
classes à **tous** les fichiers du projet : elles seront jouées à chaque `--cible`, quoi qu'on modifie (≈ 6,7 s). Deux conséquences à écrire dans le plan :
1. ce rattachement « par la copie » est le **seul** lien de ces tests avec les scripts qu'ils exercent : si un jour on filtre les ouvertures faites
   par `shutil.copy*` pour réduire le bruit, on perd ce lien sans s'en apercevoir. Le plus net : marquer **non traçable** (donc toujours joué) tout
   test qui lance un processus **depuis une copie du dépôt** (exécutable ou `cwd` hors de `R` mais contenant un fichier du projet copié), au même
   titre que `python -c` ; ou bien faire remonter les chemins de la copie vers `R` (la copie est un miroir : chemin relatif identique) ;
2. le coût plancher d'un `--cible`, quel que soit le fichier modifié, est donc d'environ 7 s + `test_repo_hygiene.sh`, et non « quelques secondes »
   (§2, deuxième ligne). À dire dans le § « revers assumé ».

### 2.6 Lots L4–L5 : les racines du graphe des imports doivent venir des tests, pas d'une liste fixe
Le §11.7 (`graphe_des_imports`) fixe `mca/console`, `mca/recette`, `mca/workers`, `mca/renovate`. Relevé dans les tests : `sys.path.insert`
vers `mca/console` (7 fois, plus 4 par la variable `CONSOLE`), `mca/recette` (5), `mca/workers` (2) et la racine `HERE` (1) ; **jamais**
`mca/renovate` (`test_osv_db_refresh.py` n'importe pas le module : il lance le script en sous-processus, `-I`). Dériver les racines des
`sys.path.insert` lus dans les fichiers de test (par `ast`, même passe que le graphe), sinon la liste vieillira au premier dossier ajouté.

## 3. À ajouter ou préciser dans le guide §11
1. **Coût connu du ciblage sur les fichiers lus à l'import des tests d'écran** : `test_console_ui.py:50-53` lit `ALL_COMMANDS.md`, `commandes.toml` et le
   scénario `quick-start` au chargement ; par la règle « niveau module », **toute** modification de l'un d'eux rejoue les 137 tests d'écran (≈ 20 à 30 s).
   C'est juste (le manuel est analysé par la console), mais à écrire dans le « revers assumé » du §4.3 : une retouche d'`ALL_COMMANDS.md` coûte la série d'écran.
2. **`restart_events()` réarme aussi le code hors projet** : à chaque test, chaque fonction de Textual traversée coûte de nouveau **une** interception
   (rappel qui renvoie `DISABLE`). Des milliers de fonctions × 137 tests : quelques millisecondes par test, acceptable, mais c'est la part du surcoût à
   mesurer en L4 ; le plan dit « quasi nul », mieux vaut « une interception par fonction distincte et par test, projet ou non ».
3. **Deux fichiers d'état** dans `.test-tmp/` : `durees-des-tests.json` (L3, pour les paquets) et `carte-des-tests.json` (L4). Soit les fusionner en L4
   (la carte garde déjà les durées, §4.3), soit documenter les deux dans `ALL_COMMANDS.md`. Et dire qu'au **premier** contrôle complet de L3, sans
   durées, le repli « une classe par paquet » s'applique : les 10 passages du critère commencent au deuxième.
4. **Premier lancement de L3 sans terminal** : l'ordonnanceur lance chaque contrôle avec `stdin=DEVNULL` et `start_new_session=True`. Aujourd'hui, les
   tests tournent dans le processus de `check_all.sh`, qui hérite du terminal (ou non, quand c'est l'agent qui lance). Les tests qui dépendent de la
   disposition de SIGINT (`test_console_execution.py:150-168`, cause de T69) la fixent eux-mêmes ; je n'ai rien trouvé qui lise `isatty`, mais le critère
   « mêmes totaux qu'en `--sequentiel` » est la bonne preuve, à condition que `--sequentiel` passe **aussi** par l'ordonnanceur (même environnement).
5. **§11.4 b), `InterruptionTests`** : les bornes basses `≥ 0,5` des l. 225 et 238 doivent passer à `≥ 0,2` avec `delai_term=0.2`, comme le dit la règle
   du §4.2 bis ; le `sleep 0.1` des boucles des faux scripts suffit (le script est tué au plus 0,2 s après SIGINT). Rien à changer aux bornes hautes (8 s).
6. **§11.7, crochet d'audit** : les évènements à écouter sont `open`, `subprocess.Popen`, `os.system`, `os.posix_spawn`, `os.exec` ; dans les tests
   d'écran, `subprocess.Popen` et `os.*` sont **remplacés par un faux** (`BaseEcran.setUp`, `test_console_ui.py:217-228`) : aucun évènement n'est émis,
   et c'est voulu (les tests d'écran ne lancent rien de réel ; leur lien avec les scripts passe par `commandes.toml`, lu à l'import). À dire pour qu'un
   implémenteur ne cherche pas un défaut du relevé.

## 4. Remarques de fond (inchangées, pas des demandes de changement)
- Le point d'étape après L3 (§5, §11.6) est la bonne garde : avec L2 bis, le contrôle complet devrait passer sous 20 s, et le gain restant du ciblage
  par passage devient inférieur à 20 s, plancher d'environ 7 s compris (§2.5). La décision L4–L5 se prendra sur des chiffres réels.
- `TEXTUAL_ANIMATIONS=none` : mesure prévue au point d'étape, sans rien changer ; rien à ajouter.

## 5. Ce qui n'a pas été vérifié
- Aucune mesure nouvelle : les durées citées sont celles de l'étude.
- Le comportement de `set_debug(False)` pendant que la boucle tourne ; le test-témoin de L2 le prouvera.
- L'analyse du texte des scripts shell (§4.3) n'a pas été essayée face aux globs (`mca/gitops/**`) et aux chemins construits par variables ; le dernier
  critère de L5 est la bonne preuve.
- Le découpage du test de 26 s n'a pas été chronométré : « le plus long < 3 s » (§5) est une estimation (une application par commande, dont 12 avec
  saisie et formulaire).
