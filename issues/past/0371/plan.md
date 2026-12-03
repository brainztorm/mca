# Plan — les tests se passent d'oMLX quand il n'est pas disponible

Ce document dit quoi faire, dans quel ordre et quels fichiers toucher pour réaliser l'option retenue de `design.md` (1.2, 2.1, 3.1, 4.1, 5.1) ; le découpage en lots pour l'agent d'exécution est dans `supervision.md`. Les faits sont dans `research.md`. Aucun contrôle de code pour ce plan : documentation seule.

## 0. Contexte de travail

- Code sur la branche `mca-371-omlx-indisponible`, créée depuis `main` (`b8e5ba5`), poussée sur `banc-local` après chaque sujet. Tickets sur `main` (MCA-341).
- Clone de travail : `/tmp/mca-371` (distant : `banc-local`). Le dossier du projet (`mca`) n'est pas touché.
- Le code ajouté suit les conventions du script : bash 3.2 de macOS, commentaires en français, `shellcheck` propre (`bin/check_all.sh` le contrôle).
- Les tests se lancent un par un pendant le travail (`bash code/tests/test_day0_generation.sh`, `python3 -m unittest code/tests/test_llm_preflight.py`) ; le contrôle complet `bin/check_all.sh` une seule fois, à la fin (`AGENTS.md` §3).

## 1. Lot A — le pod dit pourquoi il échoue (`code/mca/workers/llm_preflight.py`)

1. Une constante `EXIT_INDISPONIBLE = 3`. Dans `main()` :
   - `GET /models` sans réponse (`status == 0`), hors en-tête invalide (`header_invalid`) : afficher `   oMLX INDISPONIBLE : arrêté ou injoignable`, rendre `3` ;
   - `GET /models` en `401` ou `403` : afficher `   oMLX INDISPONIBLE : clé refusée ou absente`, rendre `3` ;
   - en-tête invalide (Secret cassé), autre statut ≠ 200, modèle absent, appel minimal ou appel d'outil en échec : inchangés, code `1`.
2. Les lignes existantes (`oMLX injoignable (URLError)`, `accès refusé (HTTP 401)…`) restent, pour ne pas perturber les lecteurs actuels.
3. `code/tests/test_llm_preflight.py` : `test_oMLX_injoignable…` et `test_cle_refusee…` attendent `3` et la ligne `oMLX INDISPONIBLE` ; un test pour 403 ; un test pour 500 sur `/models` (reste `1`) ; le test de l'en-tête invalide garde `1`.
4. Sujet de commit : `MCA-371 : le préflight rend 3 quand oMLX est indisponible`.

## 2. Lot B — le Day-0 classe, résume et rend `3` (`bin/mca-init-day0-kiac_mca.sh`)

1. `ST_SKIPPED=()` à côté des cinq tableaux (ligne 182) ; `add_status skipped "texte"` (et son `case`).
2. `preflight_llm` rend `0` (réussi), `1` (échec) ou `3` (non joué) :
   - le Job réussit → `0` ;
   - le Job échoue : lire `terminated.exitCode` du pod `job-name=mca-llm-preflight` ; `3` → sonde du Mac (`omlx_sonde_mac`, ci-dessous) ;
   - la sonde est utile seulement pour le cas « arrêté ou injoignable » : repérée par la ligne `oMLX INDISPONIBLE : arrêté ou injoignable` dans le journal du pod ; pour « clé refusée », `3` direct ;
   - sonde : `curl_direct -s -o /dev/null -m 15 -w '%{http_code}' "$OMLX_BASE_URL/models"` (aucune clé) ; `000` → `3` ; toute autre valeur → le chemin des pods est cassé alors qu'oMLX répond → `1` avec un message qui le dit ;
   - tout autre code (Job sans pod, délai `2`, autre code) → `1`.
3. Texte de la cause : variable `OMLX_CAUSE` posée par `preflight_llm` (« arrêté ou injoignable » / « clé refusée ou absente »), reprise dans la ligne d'état.
4. Installation (`install_services_body`) : `preflight_llm` rend `3` → `add_status pending "préflight oMLX non joué : oMLX indisponible ($OMLX_CAUSE) — relancez --verify quand il l'est"` ; l'installation finit en `0`.
5. `--verify` : `preflight_llm` rend `3` → `add_status skipped "préflight oMLX : $OMLX_CAUSE"`. `SKIP_LLM_PREFLIGHT=1` : inchangé.
6. `validate_inputs` : `[ -s "$OMLX_API_KEY_FILE" ]` n'est plus exigé quand `MODE=verify` (il le reste pour `install` et `reconcile`).
7. `print_summary` : rubrique `NON JOUÉ (oMLX indisponible) :` entre « EN ATTENTE D'AMORÇAGE » et « ÉCHECS / NON CONCLUANT ».
8. `print_verdict` : quatrième cas (aucun échec, au moins un non joué) : ` ✔ VERDICT : LES TESTS PASSENT SAUF oMLX — N contrôle(s) réussi(s), aucun échec ; M contrôle(s) non joué(s) faute d'oMLX, détail dans « NON JOUÉ » ci-dessus.` ; avec des échecs, ajouter à la fin du verdict d'échec ` En plus, le contrôle d'oMLX n'a pas été joué.`
9. Fin du script : `[ "${#ST_FAILED[@]}" -eq 0 ] || exit 1` puis `[ "${#ST_SKIPPED[@]}" -eq 0 ] || exit 3`.
10. Tests (`code/tests/test_day0_generation.sh`) : `verdict_run` accepte un cinquième nombre (non joués) ; cas du quatrième verdict, singulier/pluriel, échecs + non joué ; rubrique « NON JOUÉ » présente ; aucun verdict hors `verify` ; la fenêtre des 20 dernières lignes garde les 5 échecs avec une rubrique de plus ; classification de `preflight_llm` avec faux `kc` et faux `curl_direct` : 0, 3 injoignable avec sonde sans réponse, `1` avec sonde qui répond, 3 clé refusée, 1 modèle absent, 1 Job sans pod ; l'exigence du fichier de clé : absent → `die` en `install`, pas en `verify`.
11. Sujet de commit : `MCA-371 : verdict « les tests passent sauf oMLX » et code 3`.

## 3. Lot C — ceux qui lisent le code de `--verify`

1. `bin/setup_mca.sh` (étape 12, ligne 871) : `3` n'arrête pas l'installation : `warn` « les tests passent sauf oMLX (non joué) », l'étape continue ; tout autre code ≠ 0 arrête comme avant.
2. `bin/reset_mca.sh` (ligne 77) : rien ne change dans le code ; le texte « contrôle final : code $RC » reste, le manuel dit que `3` signifie « sauf oMLX ».
3. `code/mca/console/deroule.py`, `diagnostic()` : si le code est `3` et que la sortie contient le verdict de `--verify`, la cause devient « le test n'est pas joué : l'IA locale (oMLX) n'est pas disponible » avec la commande `lancez l'application oMLX` ; les autres codes gardent leur diagnostic. Test dans `code/tests/test_console_deroule.py`.
4. Sujet de commit : `MCA-371 : l'installation et la console traitent le code 3`.

## 4. Lot D — documents (même commit que ce qu'ils décrivent, ou juste après)

- `docs/manuals/commands/all-commands.md` : §2.3 (`--verify` : codes `0`, `1`, `3`, rubrique « NON JOUÉ », verdict), §2.10 (`SKIP_LLM_PREFLIGHT` : inchangé, mais renvoi), §8 (`llm_preflight.py` : codes `0`, `1`, `3`), §12 (`setup`, étape 12). Ce fichier est lu par la console : traité comme du code.
- `docs/manuals/administrator/verification.md` : point 6 (oMLX non joué), « Lire la fin », arbre de décision.
- `docs/manuals/administrator/business-rules.md` : la règle « oMLX indisponible = non joué, jamais en échec » (décision fonctionnelle, `doc-check` point 8).
- `docs/testing/acceptance/agent-acceptance-plan.md` et `docs/manuals/administrator/installation.md` : seulement si un passage dit « échec » pour oMLX absent (recherche `grep`).
- Vérification : `grep -rn` sur `omlx`, `préflight`, `SKIP_LLM_PREFLIGHT` dans les `*.md` hors `legacy/`.

## 5. Lot E — preuves

1. **Tests vus en échec sans le correctif** : copie du code d'avant (`git archive main`) dans `/tmp/mca371-avant`, nouveaux tests copiés dessus, avec faux `kubectl`/`kiac`/`sudo` en tête du `PATH` (`checks-and-tests.md`) ; relevé des tests en échec.
2. **Essai réel sur `mca-cluster`** (`research.md` §1 : `--verify` complet impossible depuis un clone) : `MCA_SOURCE_ONLY=1` charge les fonctions du Day-0 de la branche ; le vrai Job de préflight tourne sur `mca-cluster` dans trois situations, chacune avec le résumé et le verdict réels :
   - oMLX arrêté (état naturel de ce Mac au 10/11/2026 14:49) ; l'application oMLX n'est pas touchée ;
   - clé refusée : faux serveur HTTP local dans `/tmp`, sur l'adresse `192.168.64.1` d'un port libre, qui répond `401` ; `OMLX_BASE_URL` pointe dessus pour l'essai seulement ;
   - oMLX disponible : faux serveur qui répond comme oMLX (`200`, un modèle, un appel d'outil), ou le vrai oMLX s'il tourne.
   Rétablissement : le faux serveur est arrêté ; aucun Secret n'est modifié.
3. **Essai complet de `--verify`** : rejoué sur une plateforme de clone (MCA-370), propriétaire de son dossier ; résultat ajouté au fil.
4. **Contrôle complet** `bin/check_all.sh` (`AGENTS.md` §3) : une fois, seul, avec `MCA_CHECK_PROCESSUS=6` et l'image du contrôleur épinglée ; `EXIT=0` exigé.
5. Cases d'« Attendu » cochées avec leur preuve au fil ; `in progress` retirée ; l'issue passe dans `past/` par un commit qui ne fait que déplacer.
6. Fusion : aucune (`AGENTS.md`) ; la commande est proposée au compte rendu.

## 6. Hors périmètre (idées, non faites)

- `SKIP_LLM_PREFLIGHT=1` en `--verify` ne laisse aucune trace dans le résumé (MCA-313, point I8) : non modifié, pour ne pas changer les plateformes d'essai d'MCA-354.
- `verifier-fin` de la console (fin de test) traite encore `3` comme un échec : une panne d'oMLX en cours de test reste signalée comme aujourd'hui.
- Un statut HTTP `5xx` de `/models` reste un échec.
- La garde de propriété qui interdit `--verify` depuis un clone (`research.md` §1) : à voir avec MCA-370.
