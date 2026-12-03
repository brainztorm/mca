# Étude : accélérer les contrôles rejoués à chaque modification (réécriture en Go ou en Rust ?)

> **Statut : étude réalisée.** Le 22/10/2026, l'utilisateur a retenu les pistes 1, 2, 3, 5 (ciblage test par test, console comprise) et,
> après explication, la piste 4. Plan de réalisation : [`PLAN_OPTIMISATION_TESTS.md`](PLAN_OPTIMISATION_TESTS.md). **Réalisée le 23/10/2026** sur
> la branche `optimisation-tests` (tâche T75, décision D20) : contrôle complet ≈ 22 s au lieu de ≈ 5 min 40 s, contrôle ciblé `--cible`. Aucun fichier du projet n'a été
> modifié pour les mesures : elles ont été faites par de petits lanceurs placés dans `/tmp/mca-vitesse/`.

## 1. La question de l'utilisateur
En regardant l'agent travailler, l'utilisateur voit qu'il attend longtemps certains traitements, en particulier les tests Python.
Il veut savoir :
1. combien de temps prendrait la traduction des tests (et éventuellement d'autres traitements Python) en Go ou en Rust ;
2. si cela imposerait aussi de réécrire la console, et en combien de temps ;
3. quel serait le gain ensuite, multiplié par le nombre de passages de `./check_all.sh` par jour (30 à 50 selon lui).

## 2. Où part le temps aujourd'hui (mesures, Mac de 16 cœurs, Python 3.15, Textual 8.2.8)

| Étape de `./check_all.sh` (lancées l'une après l'autre, comme aujourd'hui) | Durée | Part |
|---|---:|---:|
| `shellcheck` (21 scripts) | 4,2 s | 1 % |
| 9 tests shell (`test_day0_generation.sh` 5,7 s, `test_recette_helpers.sh` 4,8 s, les autres ≤ 2,9 s) | 20,8 s | 6 % |
| Tests unitaires Python (770 tests, 18 modules) | 37,6 s | 11 % |
| **Tests d'écran de la console** (`test_console_ui`, 137 tests, Textual) | **289,9 s** | **82 %** |
| **Total** | **≈ 353 s (≈ 6 min)** | |

### 2.1 Tests unitaires : surtout de l'attente, que tout langage subirait
- Démarrer Python ne coûte rien : `python3 -c pass` prend 0,02 s ; importer le contrôleur prend 24 ms.
- 34 s d'horloge pour **6,7 s de calcul** et 5,4 s de système (lancement de processus) : **≈ 65 % d'attente**.
- Les plus lents lancent de **vrais processus** ou **attendent des délais** : `test_console_execution` occupe 16,3 s d'horloge
  pour **0,5 s de calcul** (délais d'arrêt SIGINT → SIGTERM → SIGKILL) ; `test_osv_db_refresh` 10 s pour 1,6 s ;
  `test_console_confirmations` 6,7 s pour 2,2 s (vrais scripts bash avec de faux outils) ; `RealGitTests` 0,5 à 1,1 s par test (vrai `git`).
  Un programme Go ou Rust attendrait exactement autant.

### 2.2 Tests d'écran : du vrai calcul, mais aux deux tiers gaspillé par le mode débogage d'asyncio
- Le test le plus lent (`test_chaque_commande_lancable_du_catalogue_arrive_a_l_executeur_ou_a_la_suspension`, 38 à 44 s) consomme
  **25,7 s de calcul**. Le profil montre ≈ 26 s dans `traceback`, `linecache` et `os.stat`, contre **0,05 s pour notre propre code** :
  c'est le **mode débogage d'asyncio**, que `unittest.IsolatedAsyncioTestCase` active d'office. Il enregistre la pile d'appels de
  chaque tâche programmée, et Textual en programme des milliers. `test_console_ui.py:48` le savait déjà et n'en coupait que les messages.
- **Mode débogage coupé** (mesure seulement, par un lanceur dans `/tmp`) : ce test passe de 44 s à **26 s** (calcul 9,7 s) et
  toute la série d'écran de 290 s à **185 s** (calcul 91 s), avec les mêmes résultats.
- Ce qui reste est du calcul **dans Textual** (mise en page, rendu) et des attentes de l'état voulu (`attendre()` scrute toutes
  les 10 ms). Le traduire en Go ou en Rust oblige à **remplacer Textual**, donc à réécrire toute la console (§4).

### 2.3 Lancement en parallèle (sans rien réécrire)
Tout est lancé l'un après l'autre : les 16 cœurs restent presque inoccupés.

| Mesure (mode débogage d'asyncio coupé pour les tests d'écran) | Durée |
|---|---:|
| Tests d'écran, une classe par processus, 8 processus | 46 s |
| Tests d'écran, un test par processus, 12 processus | 36 s (limite : le test de 26 s) |
| Tests unitaires, un module par processus, 8 ou 16 processus | 24 s (limite : `test_console_execution`) |
| **Tout `check_all.sh` en même temps** (165 commandes), 12 processus | **35 s** |
| **Tout `check_all.sh` en même temps**, 16 processus | **28 s** |

Aucun test n'a échoué à cause du parallélisme. Un seul test a échoué, partout, pour la raison du §3.

## 3. Défaut trouvé au passage : un test d'écran échoue chaque soir de 20 h à minuit
`test_console_ui.TestLancementParMode.test_ctrl_c_pendant_un_script_qui_a_repris_le_terminal_s_affiche_interrompu`
(`test_console_ui.py:1659`) vérifie que « -2 » n'apparaît nulle part dans le journal de l'écran. Or ce journal contient le chemin
du dossier de session, horodaté `AAAAMMJJ-HHMMSS` (`…/20261022-202508-commande-…`) : entre 20 h 00 et 23 h 59, l'heure commence par 2,
le chemin contient donc « -2 » et le test échoue. **`./check_all.sh` est rouge tous les soirs**, quel que soit le code. Vérifié à 20 h 26 avec
la commande normale. Correction possible : chercher « code -2 » ou ne regarder que la ligne de bilan, sans toucher au comportement de la console.

## 4. Réécrire en Go ou en Rust : ce que cela impliquerait
- **On ne peut pas traduire « seulement les tests »** : un test Go ou Rust ne peut pas appeler des fonctions Python. Réécrire les
  tests, c'est réécrire **le code qu'ils testent**.
- Taille à réécrire (lignes mesurées) :

| Composant | Code | Tests |
|---|---:|---:|
| Contrôleur, cœur, workers (FastAPI, client Kubernetes, YAML, requêtes HTTP) | 5 240 | ≈ 3 900 |
| Autres programmes Python (`forgejo_restore.py`, `osv_db_refresh.py`, `etat_format.py`) | 880 | ≈ 740 |
| Console : noyau | 3 800 | ≈ 5 000 |
| Console : écrans (Textual) | 1 640 | 2 720 |
| **Total** | **≈ 11 600** | **≈ 12 400** |

- **La console : oui, il faudrait la réécrire**, car 82 % du temps vient de ses tests d'écran, liés à Textual. En Go : Bubble Tea ;
  en Rust : Ratatui. Cela revient sur la décision D16 (choix de Textual) et sur le plan de réalisation `CLI_PLAN_REALISATION.md`.
- **Estimation du travail de l'agent** (ordre de grandeur ; hypothèses : traduction fidèle, comportements et tests repris un à un,
  l'utilisateur relit). Il faut compter le code et les tests réécrits, la reconstruction des images, le Day-0, la re-vérification sur le
  cluster, la reprise de la recette et la mise à jour des manuels et de `ALL_COMMANDS.md` :

| Périmètre | Go | Rust |
|---|---|---|
| Console seule (noyau + écrans + tests) | 3 à 5 jours | 5 à 8 jours |
| Contrôleur, cœur, workers et autres programmes (+ tests, images, cluster) | 5 à 8 jours | 8 à 12 jours |
| **Tout** | **≈ 2 semaines** | **≈ 3 semaines** |

  Rust coûte plus cher : écriture plus lente, compilation plus longue (chaque `cargo test` recompile : plusieurs secondes à
  plusieurs dizaines de secondes, ce qui **reprend une partie du gain**). Pendant la réécriture, il faudrait geler les autres travaux,
  et des défauts nouveaux sont probables dans un code qui fonctionne aujourd'hui.

## 5. Gain comparé, multiplié par les passages quotidiens
Hypothèse de l'utilisateur : 30 à 50 passages de `./check_all.sh` par jour. Elle n'a pas été comptée : les journaux de session sont hors du projet.

| Solution | Durée d'un passage | Temps d'attente par jour (30 à 50 passages) | Coût pour y arriver |
|---|---:|---:|---|
| Aujourd'hui | ≈ 6 min | **3 h à 5 h** | — |
| Python, mode débogage d'asyncio coupé, rien d'autre | ≈ 4 min | 2 h à 3 h 20 | quelques lignes |
| **Python, débogage coupé + tout en parallèle (mesuré)** | **≈ 30 s** | **15 à 25 min** | **≈ une demi-journée** |
| Go ou Rust + parallèle (estimé : le calcul baisse, les attentes restent : `test_console_execution` 16 s, tests shell, `git`) | ≈ 15 à 25 s | 8 à 20 min | 2 à 3 semaines |

**Conclusion** : le langage n'est pas ce qui ralentit. Ce sont le mode débogage d'asyncio et le lancement séquentiel. Les corriger
fait gagner **2 h 45 à 4 h 35 par jour** pour une demi-journée de travail. Une réécriture en Go ou en Rust ajouterait ensuite au mieux
5 à 15 s par passage, soit **5 à 10 min par jour**, pour 2 à 3 semaines de travail et un risque de régression sur tout le projet. Elle ne vaut pas le coup pour la vitesse des tests.

## 6. Pistes proposées (à faire seulement avec l'accord de l'utilisateur)
1. **Corriger le test qui échoue le soir** (§3). Petit, sans effet sur la console.
2. **Couper le mode débogage d'asyncio dans les tests d'écran** (par exemple `loop_factory` ou `debug=False` dans `BaseEcran`). Ce mode
   ne sert qu'à signaler une coroutine jamais attendue ou une tâche trop lente. Python signale encore la première sans lui, mais sans la pile ;
   on peut le garder dans un passage occasionnel (avant un commit).
3. **Lancer `./check_all.sh` en parallèle** : un processus par module de tests et par test d'écran, plus longues d'abord, avec le même verdict
   et le même résumé final (`Ran … tests`, `TOUS LES CONTRÔLES SONT VERTS`). Garder un mode séquentiel (`--sequentiel`) pour lire une panne.
   À surveiller : les tests sensibles aux délais quand la machine est chargée (aucun échec observé sur 3 essais).
4. Facultatif : découper le test de 26 s (une commande par test) pour descendre sous les 20 s ; raccourcir les délais d'arrêt dans
   `test_console_execution` (comme T25 : réduire les délais, jamais la logique).
5. Facultatif, à décider par l'utilisateur car cela touche la règle d'`AGENTS.md` §3 : pendant le travail, ne rejouer que les tests
   concernés, et `./check_all.sh` complet avant de rendre la main et avant chaque commit. Avec la piste 3, l'intérêt devient faible.
