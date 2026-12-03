# Suite de l'accélération des tests : pistes restantes (document de reprise pour un nouveau fil)

> **Statut : ÉTUDE, rien n'est décidé ni implémenté** (règle n° 1 d'`AGENTS.md` : aucune implémentation sans l'accord explicite de l'utilisateur,
> pour cette chose précise). Ce document résume les mesures du 23/10/2026 et classe les pistes. Il se suffit à lui-même : un agent qui le lit
> doit pouvoir reprendre sans avoir vu la conversation d'origine. Après l'avoir présenté à l'utilisateur, **s'arrêter** (ne pas demander
> « voulez-vous que je l'implémente ? » : l'utilisateur donne le feu vert de lui-même).
> Travail précédent : tâche **T75** (`PLAN_OPTIMISATION_TESTS.md`, `ETUDE_VITESSE_TESTS.md`, journal de `PLAN_AND_REVIEW.md`), décision **D20**.

## 1. État de départ à connaître

- **Fusion faite le 23/10/2026 (ordre explicite de l'utilisateur : « ok fusionne avec main »)** : `optimisation-tests` a été fusionnée dans `main`
  en avance rapide (`7ee1bfa` → `main` = la branche, aucun commit de fusion). `main` porte donc le `./check_all.sh` parallèle, `--sequentiel`
  (ancien déroulé, ≈ 5 min), `--cible` et la carte des tests ; la branche `optimisation-tests` n'est plus nécessaire (non supprimée). Le texte
  qui suit décrit l'état au moment de l'étude, quand la branche n'était pas encore fusionnée.
- Sur la branche, `./check_all.sh` joue tout **en parallèle** (≈ 22 à 28 s au lieu de ≈ 5 min 40 s), garde `--sequentiel` (ancien déroulé),
  `--cible` (seulement les tests en lien avec la modification, d'après la carte des tests `.test-tmp/carte-des-tests.json`) et `MCA_CARTE=0`.
  Code : `mca/outils/` (`lancer_controles.py`, `relever_tests.py`, `carte_des_tests.py`). Détails : `ALL_COMMANDS.md` §7, `AGENTS.md` §3.
- **La branche a assoupli quatre fichiers de test existants** par rapport à `main` (voir `CHOIX_A_REVOIR.md` §7 et le journal T75) :
  `test_console_execution.py` (attentes raccourcies : 2,0 s → 0,5 s, 1,2 s → 0,6 s, 0,5 s → 0,2 s…, bornes hautes inchangées),
  `test_console_ui.py` (parcours de 26 s découpé en un test par commande + un test d'enchaînement, mode débogage d'asyncio coupé,
  assertion « -2 » → « code -2 »), `test_recette_helpers.sh` (dossier temporaire unique), `test_backup_restore.sh` (un cas ajouté). L'utilisateur
  tient à ne pas perdre en qualité de test : voir la piste 2.
- Tout est vert sur la branche (dernier rejeu complet : parallèle, séquentiel, ciblé, mêmes totaux : `Ran 855 tests` / `OK (skipped=1)` /
  `Ran 182 tests`).

## 2. Où passe le temps (mesures du 23/10/2026, Mac de 16 cœurs, Python 3.15.0, Textual 8.2.8)

| Famille | Horloge | CPU | Ce qui consomme |
|---|---:|---:|---|
| Tests d'écran, série entière, séquentiel (182 tests) | 201 s | 103 s | ≈ moitié attente, moitié calcul (voir ci-dessous) |
| Tests unitaires, échantillon de 661 tests (hors les 6 modules lents) | 12,4 s | ≈ 7 s | attente de processus 5,3 s ; **notre code 1,5 s** (dont `manuel._titres` 0,98 s) |
| Modules lents : `test_console_execution`, `test_osv_db_refresh`, `test_console_confirmations` | 9 à 15 s chacun | quelques s | attente de vrais processus et de délais |
| Contrôle complet parallèle | ≈ 22 à 28 s | — | limité par les paquets d'écran (≈ 19 s chacun, 12 paquets) puis par les modules lents |

**Profil des tests d'écran** (échantillon de 84 tests, `cProfile`, ralentissement ×1,5 à ×2 ; total profilé 164,8 s) : Textual 88,1 s (53,5 %) ;
fonctions internes de Python 64,1 s (38,9 %) dont **`kqueue.control` 40,6 s = la boucle d'événements qui attend** ; bibliothèque standard 6,9 s ;
asyncio 3,1 s ; Rich 2,1 s ; **notre code 0,3 s**. Le profil de Textual est très plat (`stylesheet.apply`, accès aux propriétés de style,
`reactive.__get__`, `hasattr`, `isinstance`, hachage… de 1 à 5 s chacun).

**D'où vient l'attente des tests d'écran** : pas du cluster (ces tests n'en ont aucun : tout lancement de processus y est remplacé par un faux).
`pilot.pause()` sans délai appelle `textual._wait.wait_for_idle(0)`, qui **dort au moins une tranche de 20 ms** (`SLEEP_GRANULARITY = 1/50`) tant que
le processus travaille. Mesure (échantillon de 84 tests) : 3026 appels de `wait_for_idle`, 60,5 s d'attente demandée ; `asyncio.sleep` écrit dans
nos propres tests : négligeable (0,1 s). `pilot.press()` attend, lui, que les événements soient traités (pas de plancher de 20 ms). Dans le code :
`test_console_ui.py` contient **94 `pilot.pause`** et **82 appels de `self.attendre`** ; `attendre` (`test_console_ui.py:277`) fait **toujours une pause
avant de vérifier la condition**, puis `asyncio.sleep(0.01)`.

**Borne haute mesurée de la piste 1** (essai jetable, rien d'appliqué au projet) : même échantillon de 84 tests d'écran, avec la tranche de Textual
abaissée de 20 ms à 4 ms par un lanceur placé dans `/tmp` : **92,0 s → 55,8 s (−40 %)**, 84 tests verts dans les deux cas. Cet essai touche à une
constante interne de Textual : c'est du « hacking » que l'utilisateur ne veut pas ; il ne sert qu'à connaître le plafond.

**Rust (PyO3, maturin)** : voir §4. **`textual-speedups`** (version 0.2.1 du 28/11/2025, par l'auteur de Textual) ne réécrit en Rust que `Offset`,
`Size`, `Region` et `Spacing` (`textual/geometry.py`) ; sur notre profil `geometry.py` pèse 2,3 s sur 164,8 s (**1,4 %**, 8,1 millions d'appels).
Roues publiées pour CPython 3.9 à 3.14 (macOS arm64 inclus), **aucune pour 3.15** (version de `.venv-console/`). Le README dit : « unless your app is
particularly complex, you might not even notice a difference » et prévient d'éventuels « edge cases… crashes or subtle differences ».

**Tenue sous charge des délais raccourcis** : `test_console_execution` seul, 8 passages sur 8 verts à vide, avec 16 boucles occupées en plus (une par
cœur) et avec 48 ; contrôle complet avec 32 boucles occupées en plus : 3 passages sur 3 verts (≈ 60 s au lieu de ≈ 25 s). Plus ≈ 50 contrôles
complets en parallèle sans faux rouge dû aux délais. Non vérifié : une machine bien plus lente que celle-ci.

## 3. Pistes, classées

### Piste 1 — réduire les pauses inutiles dans nos tests d'écran (la plus intéressante) — **FAITE le 23/10/2026** (accord de l'utilisateur)
- **Résultat** : `attendre` vérifie sa condition d'abord ; les 93 `pilot.pause()` nus sont devenus `pilot.pause(0)`. Série d'écran **207 s → 171 s (−18 %)** ; contrôle complet inchangé en pratique (22 à 27 s : il est borné par les modules lents). Le plafond de −40 % n'est pas atteignable par nos tests : sur 76 s d'un échantillon, **62 s** sont dans `App._press_keys` de Textual (deux attentes d'inactivité par touche, soit le montage des écrans). Seule piste restante : moins de touches par test (les parcours de navigation par flèches de `ouvrir` en font 360 sur l'échantillon) ; elle change ce que chaque test exerce, donc non faite. Preuves : 10 contrôles complets verts, 3 sous charge, 6 fautes injectées avec les mêmes tests rouges (journal de `PLAN_AND_REVIEW.md`, `CHOIX_A_REVOIR.md` §7 n° 4). **Suite (même jour, accord de l'utilisateur)** : tranche d'attente de Textual ramenée de 20 à 4 ms dans les tests d'écran (série d'écran 171 s → 111 s, ciblé d'écran ≈ −3 s, **contrôle complet inchangé** car borné par le calcul total, non par les attentes) ; 3 tests qui lisaient le pied de page trop tôt corrigés. Texte d'origine ci-dessous.
- **Quoi** (sans toucher à Textual) : dans `test_console_ui.py`, (a) faire d'abord vérifier la condition dans `attendre`, et ne pauser qu'ensuite ;
  (b) retirer les `await pilot.pause()` redondants juste après un `await pilot.press(...)`, qui attend déjà le traitement des événements ;
  (c) regrouper les touches (`pilot.press("down", "down", "enter")`) là où l'ordre et l'état intermédiaire n'ont pas d'importance.
- **Gain** : plafond mesuré −40 % sur la série d'écran ; **réaliste : une partie de cela**, soit un contrôle complet d'≈ 22 s à ≈ 16-17 s (estimation :
  les paquets d'écran, ≈ 19 s, sont aujourd'hui ce qui borne le contrôle ; ensuite viennent les modules lents, ≈ 13 à 15 s).
- **Risque** : une pause retirée à tort rend un test intermittent (un test d'écran qui lit l'état avant qu'il soit prêt). Les tests restent par état
  (`attendre` scrute une condition), ce qui limite le risque, mais pas les `pilot.pause()` nus.
- **Preuves à produire** : durée avant/après sur la série entière (`/usr/bin/time -p .venv-console/bin/python -m unittest test_console_ui`),
  **10 passages complets consécutifs verts** en parallèle, un passage sous charge (§5), et pour chaque test dont l'attente change, la preuve qu'il
  échoue encore quand on casse ce qu'il vérifie (copie jetable, §6).
- **À traiter avec** la règle n° 1 : l'utilisateur doit dire « fais-le » pour cette piste.

### Piste 2 — vérifier que la qualité des tests accélérés est équivalente (qualité, pas vitesse) — **FAITE le 23/10/2026** (accord de l'utilisateur, sans installer d'outil)
- **Résultat** : (1) bornes de 0,2 s : elles ne tenaient que de justesse (faute injectée : 0,176 s contre 0,2 s) ; elles se mesurent maintenant depuis l'interruption (0,001 s contre 0,2 s avec la faute). (2) Couverture de lignes par `sys.monitoring` sur les trois modules de test qui diffèrent de `main` : 3508 lignes avec `main`, 3511 avec la branche, aucune ligne perdue. (3) `MCA_TESTS_ASYNCIO_DEBUG=1` : 182 tests d'écran verts. Détails au journal de `PLAN_AND_REVIEW.md`. Texte d'origine ci-dessous.
- **Bornes basses à 0,2 s** (`test_console_execution.py` : `test_sigint_ignore_a_l_heritage_seul_sigterm_arrete_le_script` et
  `test_sigterm_apres_le_delai_si_sigint_ignore`) : le démarrage d'un processus prend déjà ≈ 0,25 s sur ce Mac, donc la borne seule ne prouve presque
  plus rien. Ces tests échouent bien quand le code est cassé (minuteur SIGTERM immédiat : 3 tests d'`InterruptionTests` rouges), mais **on n'a pas
  isolé quelle assertion les fait échouer**. À faire : mesurer la borne contre le temps de démarrage et, si elle ne prouve plus rien, la rapprocher d'une
  durée mesurée **depuis l'instant de l'interruption** (et non depuis le début du lancement).
- **Couverture de lignes de `main` et de la branche** : comparer objectivement ce que les tests exécutent. Il n'y a pas d'outil de couverture dans le
  projet : en installer un (par exemple `coverage` dans `.venv-console/`, ou un relevé par `sys.monitoring` comme `relever_tests.py`) demande l'accord de
  l'utilisateur (`AGENTS.md` §1 : rien d'installé sans accord).
- **Passage avec `MCA_TESTS_ASYNCIO_DEBUG=1`** : non lancé à ce jour ; il rétablit le mode débogage d'asyncio dans les tests d'écran (pour voir
  une coroutine jamais attendue avec sa pile).
- **Rappel d'équivalence déjà établie** : sur 907 tests de `main`, 906 existent encore sous le même identifiant ; le seul retiré est le parcours de 26 s,
  remplacé par 43 tests par commande + un test d'enchaînement + un test de couverture ; 131 tests ajoutés (outillage et écran).

### Piste 3 — petits gains simples — `manuel._titres` mémorisé le 23/10/2026 (l'équilibrage des paquets reste non retenu)
- **`manuel._titres`** (`mca/console/manuel.py`) : le manuel est relu à chaque test (≈ 1 s sur 12 s dans l'échantillon unitaire). Un cache règle cela.
  Gain faible ; c'est du Python pur.
- **Équilibrage des paquets d'écran** : 24 ou 32 processus donnaient ≈ 19-20 s au lieu de ≈ 22 s ; non retenu au plan (processus = cœurs) pour un gain marginal.

## 4. Pistes écartées (et pourquoi)
- **Rust par PyO3 + maturin** (Rust n'est pas installé ici : `cargo`, `rustc`, `maturin` absents ; l'utilisateur dit que l'installer n'est pas un
  problème). Le gain, lui, est faible : le calcul des tests d'écran est dans Textual (bibliothèque tierce épinglée, profil plat, code qui manipule des
  objets Python, ce que PyO3 n'accélère pas), notre code pèse 0,3 s ; `textual-speedups` ne couvre que `geometry.py` (≈ 1,4 %). Même si **tout** le calcul
  des tests d'écran devenait gratuit (impossible), le contrôle complet tomberait à ≈ 13-15 s, borné par les modules qui attendent des processus.
- **Réécriture des tests en Go ou en Rust** : étudiée au §4 de `ETUDE_VITESSE_TESTS.md` (impossible sans réécrire la console et sans Textual).
- **Modules qui attendent de vrais processus** : leur durée est de l'attente (démarrages, délais) ; aucune optimisation de code ne la raccourcit.
- **Animations de Textual** : `TEXTUAL_ANIMATIONS=none` donne 201,6 s → 198,1 s (≈ 2 %) ; non retenu.

## 5. Reproduire les mesures (lanceurs jetables dans `/tmp`, jamais dans le projet)

```bash
cd /Users/fire/code/projects/arm/mca
# Série d'écran seule : horloge et CPU
/usr/bin/time -p .venv-console/bin/python -m unittest test_console_ui

# Répartition par bibliothèque (échantillon représentatif : TestCommandes, TestEcranTestDeroule, TestChaqueCommandeLancable, TestRecette, TestLancementParMode)
.venv-console/bin/python -m cProfile -o /tmp/prof.out -m unittest test_console_ui.TestCommandes test_console_ui.TestEcranTestDeroule \
    test_console_ui.TestChaqueCommandeLancable test_console_ui.TestRecette test_console_ui.TestLancementParMode
# puis pstats.Stats("/tmp/prof.out").stats : regrouper tottime par chemin (textual/, rich/, asyncio/, projet, "~" = fonctions C)

# Plafond de la piste 1 (essai jetable : change la tranche de Textual dans CE processus seulement)
cat > /tmp/mesure_plancher.py <<'EOF'
import sys, os, time, unittest
sys.path.insert(0, os.getcwd())
import textual._wait as w
w.SLEEP_GRANULARITY = float(sys.argv[1]); w.SLEEP_IDLE = w.SLEEP_GRANULARITY / 20.0
t0 = time.monotonic()
prog = unittest.main(module=None, argv=["x", "test_console_ui.TestCommandes", "test_console_ui.TestEcranTestDeroule",
    "test_console_ui.TestChaqueCommandeLancable", "test_console_ui.TestRecette", "test_console_ui.TestLancementParMode"], exit=False, verbosity=0)
print(f"plancher {sys.argv[1]} s : {time.monotonic()-t0:.1f} s, réussi={prog.result.wasSuccessful()}", file=sys.stderr)
EOF
.venv-console/bin/python /tmp/mesure_plancher.py 0.02     # référence (≈ 92 s)
.venv-console/bin/python /tmp/mesure_plancher.py 0.004    # plafond (≈ 56 s)

# Qui demande des attentes (patch de asyncio.sleep, par appelant) : voir la sortie « _wait.py:wait_for_idle » / « _time.py:sleep »
# Tenue sous charge : lancer N boucles `python3 -c "while True: pass"` en arrière-plan, rejouer, puis TOUTES LES ARRÊTER (pkill -f "while True: pass")
```
Contrôle strict de `main` sur le code de la branche, sans rien toucher au dépôt : `git archive main | tar -x -C /tmp/.../p`, y copier le `dump.sh` corrigé de la
branche, lier `.venv-console` et `offline-images`, faux `kiac`/`sudo`/`ssh` en tête du `PATH` et `KUBECONFIG` vide, `git init` dans la copie, puis `./check_all.sh`.

## 6. Consignes pour l'agent qui reprend (retours de l'utilisateur pendant T75)
- **Faire exactement ce qui est demandé**, ni plus ni moins. Pas de « bricolage » ni de réécriture de règles non demandée ; pas de commentaires non
  demandés sur d'autres sujets. En cas de doute sur la portée : dire ce qu'on va faire et s'arrêter.
- **Ne pas affirmer qu'une vérification est impossible sans l'avoir essayée** : l'accès à internet existe (recherche web et lecture de pages, outils
  `WebSearch` et `WebFetch`) ; `timeout` n'existe pas sur macOS (utiliser un `subprocess` Python avec `timeout=`, ou ne pas l'utiliser).
- **Ne pas s'attribuer une idée de l'utilisateur** et ne pas inventer un coût : chiffrer à partir de mesures.
- Preuves qu'un test mord : **toujours dans une copie jetable** (`rsync` hors `.git`, `.venv-console`, `offline-images`, `.test-tmp`), faux outils en tête du
  `PATH` (`AGENTS.md` §5). Aucun accès au cluster pour ce sujet.
- Documentation à jour dans le même commit (`ALL_COMMANDS.md` §7, `AGENTS.md` §3, journal de `PLAN_AND_REVIEW.md`) ; un sujet = un commit, poussé aussitôt ;
  contrôle complet vert avant tout commit de code ; toute décision de l'utilisateur reportée au registre `ARCHITECTURE_ET_DECISIONS.md` §4.
- Ne pas laisser de processus de charge actifs après une mesure : `pgrep -f "while True: pass"` doit être vide.

## 7. Décisions qui reviennent à l'utilisateur
- **Quelles pistes lancer** (1, 2, 3, ou aucune), et dans quel ordre. Recommandation de l'agent : 1 puis 2 (le gain de la piste 1 est le seul qui compte
  encore, la piste 2 garantit qu'on ne perd pas en qualité), puis éventuellement la mise en cache de `_titres`. Une recommandation n'est pas une décision.
- **Installer un outil de couverture** (piste 2) : oui ou non.
- **Fusion de `optimisation-tests` dans `main`** : **faite le 23/10/2026** (voir §1).
