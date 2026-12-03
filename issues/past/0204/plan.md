# Plan d'implémentation — Démarrer, Arrêter, Pause, Production, Test ; base de failles en mémoire (T77)

> **Noms de commandes (note du 29/10/2026, T90)** : ce document a été écrit avant le renommage en anglais du 28/10 (T83, D23 : l'ancien nom n'existe plus). Correspondance : `remise-a-zero` → `reset`, `quitter` → `quit`, `projet ajouter|retirer` → `project add|remove`, `etat` → `status`, `panne` → `fault`, `retenue` → `hold`, `accelerer` → `fast`, `tempo off` → `./pace_mca.sh off`, `recette_mca.sh` → `acceptance_mca.sh`, `remise_a_zero_mca.sh` → `reset_mca.sh` (niveaux `acceptance`, `platform`, `all`). Les identifiants internes du catalogue de la console (`remise-a-zero-recette`, `recette-quitter`…) n'ont pas changé. Référence à jour : `ALL_COMMANDS.md`.

**Pour l'agent qui code.** Ce document dit **quoi coder, où, avec quels tests et quelles preuves**, lot par lot. La référence
fonctionnelle est [`ETUDE_MODES_PLATEFORME.md`](ETUDE_MODES_PLATEFORME.md) (« la spécification » ; décisions numérotées de 1 à 40
dans son §0, plus D18 et D19, citées ici « déc. N »). En cas de doute entre les deux, **la spécification l'emporte** ; un écart à
trancher se note dans `CHOIX_A_REVOIR.md` et se signale à l'utilisateur, jamais en silence.

**Ce document a été demandé par l'utilisateur** (27/10/2026 : *« je veux ce document d'implémentation comme je te l'ai demandé »*).
**Accord du 27/10/2026 sur la démarche.** Recommandation de l'agent, citée en entier : *« ultracode pour vérifier le plan, puis pour
relire chaque lot ; une réalisation lot par lot, l'une après l'autre ; et rien ne démarre sans votre demande »* ; réponse de
l'utilisateur : *« OK vas-y. Et s'il y a besoin d'agents, orchestre ce qu'il faut »*. Démarche : vérification du plan par plusieurs
agents (faite le 27/10 ; constats confirmés intégrés ici), puis réalisation lot par lot, chaque lot relu avant son commit. **Les
lots s'enchaînent sans nouvelle demande** (utilisateur, 27/10 : *« tu peux enchaîner »*) ; l'agent ne s'arrête que sur un point prévu
par le plan. Réponses de l'utilisateur du 27/10 au soir : décisions 34 à 40 de la spécification ; **plus aucune question ouverte**. Le plan ne couvre que les lots L1 à L5 (pas T78, pas la place disque d'une production
longue, §11 de la spécification).

Faits de code relevés le 27/10/2026 (numéros de ligne indicatifs : vérifier avant de modifier).

---

## 0. Règles à respecter (rappel d'`AGENTS.md`, à lire en entier avant de commencer)
0. **Avant L1, un commit de documents à part** (un sujet), poussé aussitôt : il aligne les documents sur l'accord du 27/10 : ce plan
   (en-tête et constats intégrés), l'en-tête de la spécification (`ETUDE_MODES_PLATEFORME.md`:3-4, qui dit encore « Rien n'est
   implémenté ni autorisé … il ne vaut pas feu vert »), `PLAN_AND_REVIEW.md` §4.1 (ligne T77, :178 « votre feu vert »), §4.2 (:188
   « l'utilisateur choisira quand lancer la réalisation ») et le journal §8 (entrée datée de l'accord, citation complète de la
   recommandation et de la réponse). `./check_all.sh` vert avant ce commit aussi.
1. **Un lot = un sujet = un commit, poussé aussitôt** (`git push`), après `./check_all.sh` **vert immédiatement avant** le commit ;
   `git diff --stat` relu. Après chaque commit poussé : `git log @{u}..` vide, et `git status --short` sans aucun fichier du lot
   (« vide pour le sujet », `AGENTS.md` §1). `skills/`, étranger à T77, n'est ni ajouté ni supprimé. Pendant le travail :
   `./check_all.sh --cible` (ne vaut jamais pour un commit). Jamais `--force`, `reset --hard`, `stash`, `checkout` qui écrase.
2. **Documentation dans le même commit** que le code (`AGENTS.md` §6.7) : grep des documents touchés (`*.md` hors `legacy/`) ; liste
   minimale dans la rubrique « Documents » de chaque lot, et au total celle du §8 de la spécification (contrôlée au §7).
   `PLAN_AND_REVIEW.md` : T77 est `EN COURS` (depuis l'accord) ; journal (§8) à chaque lot ; `TERMINÉE` seulement quand tous ses
   critères sont prouvés (§7).
3. **Petits tests d'abord**, preuve réelle sur le cluster de test ensuite (`AGENTS.md` §3). Un test qui doit échouer sans le code :
   le vérifier. **Danger** : ne jamais faire tourner une ancienne version d'un script contre le vrai cluster (`AGENTS.md` §5 : copie
   jetable, faux scripts à côté, faux `kubectl`/`kiac`/`sudo` en tête du `PATH`).
4. **Contrôleur** : on modifie `mca_controller.py` / `mca_core.py` **à la racine** ; `build-mca/` est un contexte régénéré
   (ne jamais l'éditer). Déploiement : `./offline_images_download_script_kiac_mca.sh --only controller` puis
   `./mca-init-day0-kiac_mca.sh --reload-controller` (`MANUEL_ADMINISTRATEUR.md` §9.4).
5. **Cluster** : `k() { kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache "$@"; }` ; santé avant d'agir
   (`PLAN_AND_REVIEW.md` §3.1) ; modifications temporaires annulées et notées au journal. Interdits sans demande explicite de
   l'utilisateur : recréer le cluster (`RECREATE_CLUSTER=1`), `--destroy`, `teardown`, remise à zéro `plateforme`/`tout`,
   suppression de PVC. Une preuve qui en aurait besoin est notée « non prouvé en réel » et demandée à l'utilisateur (§7).
6. **Console** : `mca/console/ui/` n'emploie que les noms de `mca/console/API_TEXTUAL.md`, n'importe ni `subprocess` ni `pty`,
   et seulement les modules du noyau autorisés (`test_console_ui.py`, classe `TestSources`) ; tout ce qui lance un processus va dans le
   noyau (`execution.py`, `lancement.py`).
7. **BSD sed** (`sed -i ''`) : vérifier chaque modification par `grep` / `git diff`. Pas de heredoc non protégé contenant des backticks.
8. **Tout nouveau script shell**, y compris un nouveau test shell → `SCRIPTS=(…)` de `check_all.sh` (:30) ; tout nouveau module de
   tests Python → `MODULES_PYTHON=(…)` (:36) ; tout nouveau test shell → aussi une ligne `CONTROLES+=(--shell …)` (:57-65), sa dernière
   ligne contient « RÉUSSISSENT ».
9. **Commande ajoutée = index d'`ALL_COMMANDS.md` + catalogue de la console, dans le même commit.** Chaque ligne de l'index doit avoir
   son entrée dans `mca/console/commandes.toml`, avec les mêmes niveaux de risque (`catalogue.py`:102-109 ; sinon
   `test_catalogue_reel_coherent` échoue et le commit est impossible). Les tests qui les comptent sont mis à jour dans ce même commit :
   `test_console_catalogue.py` (nombre de lignes de l'index, `test_vrai_index_35_lignes`, aujourd'hui 37 ; ensemble exact des
   commandes `confirmation_interne`, `test_decisions_de_confirmation_du_plan` :254-257) et `test_console_confirmations.py` (une
   entrée `MUTATIONS` :41-50 par script qui pose une question : `./platform_mca.sh`, et la question o/N de `acceptance quit` si
   elle ne passe pas par `confirmer_recette` ; identifiants attendus :184-187). L3 le fait pour `plateforme-etat`, `plateforme-pause`,
   `plateforme-production` et `recette-quitter` ; L4 pour `plateforme-demarrer`, `plateforme-arreter` et
   `plateforme-arreter-remettre-a-zero`. L5 n'ajoute que les écrans qui s'y branchent.
10. **Confirmations au clavier** : toute question posée en terminal par un script (o/N de `acceptance quit`, `platform_mca.sh
    stop`, `stop-and-reset`) se teste dans `test_confirmations_destruction.sh`, seul fichier qui simule un terminal
    (`avec_terminal`) : o → l'action démarre ; N ou autre → refus, rien d'appelé ; sans terminal ni variable → refus ; avec la variable
    (`CONFIRM_RECETTE=1`, `CONFIRM_PLATEFORME=1`) → aucune question. Les autres tests ne testent que l'enchaînement après confirmation.
11. **Fichier d'état du Mac** (`.mca-etat.json`, L3) : aucun test ne doit écrire le vrai. Tout test qui charge ou lance un script
    du projet sur place exporte en tête `MCA_ETAT_FICHIER` vers son dossier jetable (`.test-tmp/` ou `$TMPDIR`) ; `./check_all.sh`
    ne crée ni ne modifie le `.mca-etat.json` du dépôt (`check_all.sh`:7 : aucune modification hors `.test-tmp/` et `/tmp`).
12. **Ne pas élargir le périmètre** : pas de refonte au passage. Ce qui manque ou paraît faux dans la spécification →
    `CHOIX_A_REVOIR.md` + question à l'utilisateur à la fin du lot.

## 1. Vue d'ensemble
| Lot | Sujet | Fichiers principaux | Dépend de |
|---|---|---|---|
| L1 | Remise à zéro de la recette : arrêter le passage de Renovate au lieu de l'attendre (D18 = B) | `acceptance_mca.sh`, `test_recette_helpers.sh`, `mca/console/scenarios/quick_start.toml`, `test_console_chapitres.py` | — |
| L2 | Base de failles de Renovate en mémoire (déc. 6) | `mca-init-day0-kiac_mca.sh` (`render_renovate_cronjob`), `test_day0_generation.sh` | — |
| L3 | État de la plateforme, **Pause** et **Production** ; `acceptance quit` (déc. 8, 16, 18-23, 27, 32) | `mca_controller.py`, `test_mca_controller.py`, nouveaux `platform_mca.sh` et `test_plateforme.sh`, `acceptance_mca.sh`, Day-0, `mca/recette/etat_format.py`, `.gitignore` ; `ALL_COMMANDS.md` + `commandes.toml` + `test_console_catalogue.py` / `test_console_confirmations.py` (§0 point 9) ; `test_confirmations_destruction.sh` | L1 |
| L4 | **Arrêter**, **Arrêter et remettre à zéro**, **Démarrer**, démarrage annoncé (déc. 1-5, 12, 23, 25, 26, 28, 30, 31) | `platform_mca.sh`, `test_plateforme.sh`, `resume-and-update-kiac-ips.sh`, Day-0, `acceptance_mca.sh`, `dump.sh`/`restore.sh` ; `ALL_COMMANDS.md` + `commandes.toml` + tests du catalogue (§0 point 9) ; `test_confirmations_destruction.sh` | L3 |
| L5 | Console : accueil, panneaux, ligne d'état, « Quitter le test », fin du test 5 min après, fermeture sans effet (déc. 7, 9-15, 17, 19, 20, 24, 29, 33) | `mca/console/**` (écrans et noyau ; `commandes.toml` seulement pour brancher les panneaux sur les entrées de L3 et L4), tests de la console | L3, L4 |

**Sous-lots** (un commit chacun, `./check_all.sh` vert avant) : L3a contrôleur puis L3b scripts (§4) ; L4a Arrêter / Démarrer puis
L4b démarrage annoncé (§5) ; L5.1 à L5.6 (§6).

Ordre : **L2 → L1 → L3 → L4 → L5** (spécification §8 : L1 et L2 indépendants, L2 d'abord, c'est lui qui règle la place disque ;
Arrêter s'appuie sur la Pause ; la console s'appuie sur `./platform_mca.sh status`). Chaque lot a sa preuve réelle avant le suivant ;
un point de preuve réelle interdit à l'agent (§0 point 5) est noté « non prouvé en réel » et n'empêche pas le lot suivant.

---

## 2. L1 — Arrêter le passage de Renovate au lieu de l'attendre (spécification §7)
**Fichiers** (à reporter aussi dans le tableau du §1) : `acceptance_mca.sh`, `test_recette_helpers.sh`,
`mca/console/scenarios/quick_start.toml`, `test_console_chapitres.py` (à la racine), et les documents listés plus bas.

**Aujourd'hui** (`acceptance_mca.sh`, sous `set -Eeuo pipefail` (:29) avec `trap on_error ERR` (:45-46)) : `renovate_pause` (:469-477)
suspend le CronJob puis appelle `renovate_attendre_fin_passage` (:456-468), qui boucle jusqu'à `RECETTE_ATTENTE_RENOVATE_SECONDES`
(180 s) en émettant `jalon renovate-attente` et `attente_jalon renovate-attente`. `renovate_jobs_actifs` (:451-455) liste les Jobs dont
le nom commence par `renovate` et qui ne sont ni terminés ni en échec : cela inclut `renovate-preflight` (essai à blanc,
`mca-init-day0-kiac_mca.sh:483-539`). `renovate_pause` est appelée par `projet_retirer` (:511), `demo_app_a_neuf` (:609) et
`remise_a_zero` (:662, après `confirmer_recette`, `need_cluster`, `retenue_lever_tout`) ; `renovate_attendre_fin_passage` n'a pas
d'autre appelant (grep du 27/10). Pour un jalon prévu par le scénario, la console affiche **le texte du scénario**, pas celui du
script (`mca/console/chapitres.py:162-163`). macOS : `/bin/bash` 3.2 (pas de `mapfile`).

**À faire**
1. Nouvelle fonction `renovate_arreter_passage`, appelée par `renovate_pause` à la place de `renovate_attendre_fin_passage` :
   - lire **une fois** les Jobs actifs : `renovate_jobs_actifs`, en séparant `renovate-preflight` des autres. Attention à `set -e` /
     `pipefail` : un `grep -v` qui ne garde rien rend 1 et ferait échouer l'affectation `X="$(…)"` (`{ grep … || true; }`) ; en
     bash 3.2, un tableau vide `"${T[@]}"` sous `set -u` échoue : ne l'utiliser que non vide (ou `read -r -a` sur une chaîne) ;
   - aucun Job à arrêter → `ok "aucun passage de Renovate en cours"` (inchangé), rien d'autre ;
   - sinon, **une seule fois** et avant la suppression :
     `jalon renovate-arret "Le passage de Renovate en cours est arrêté pour démarrer tout de suite"` (écrit littéralement ainsi :
     `test_console_chapitres.py:48-56` cherche `jalon renovate-arret ` dans `acceptance_mca.sh` ou le Day-0), puis
     `echo "  un passage de Renovate est en cours (<noms>) : arrêt (au plus ${LIMITE} s)…"` ;
   - supprimer **tous** les Jobs en **un seul appel**, jamais sans `||` (avec `set -e` et le piège ERR, un échec arrêterait la remise
     à zéro) :
     `kc -n mca-system delete job <noms> --ignore-not-found --cascade=foreground --wait=true --timeout="${LIMITE}s" >/dev/null || warn "…"`,
     avec `LIMITE="${RECETTE_ARRET_RENOVATE_SECONDES:-60}"`. `--ignore-not-found` couvre le Job fini et effacé entre la lecture et la
     suppression. Avec la suppression au premier plan, le Job ne disparaît qu'**après** ses pods (vérifié sur le cluster :
     `blockOwnerDeletion: true`, `terminationGracePeriodSeconds 30`) : **pas de seconde attente**. Un seul contrôle, sans boucle :
     pour chaque Job, `kc -n mca-system get pods -l job-name=<J> -o name` vide, sinon `warn` ;
   - réussite → `ok "passage de Renovate arrêté pour démarrer tout de suite ; le prochain passage reprendra son travail"` (texte de la
     spécification §7) ;
   - échec ou délai dépassé (suppression en échec, ou pod encore là) → `warn "le passage de Renovate (<noms>) n'a pas pu être arrêté
     en ${LIMITE} s : le travail continue ; ce passage peut échouer sur un dépôt supprimé et \`--verify\` le signalerait jusqu'au
     passage suivant"`, code 0, jamais d'échec (comme aujourd'hui) ;
   - **`renovate-preflight`** n'est **pas** supprimé par la remise à zéro ni par le retrait d'un projet : c'est un essai à blanc
     (`RENOVATE_DRY_RUN=full`, aucune écriture dans Forgejo), pas un « passage » au sens de la spécification ; le supprimer ferait
     tourner à vide `--renovate-preflight` jusqu'à son délai de 1700 s (il lit son Job en boucle, :520-522). S'il est actif :
     `warn "essai à blanc de Renovate en cours (renovate-preflight) : laissé tel quel (il n'écrit rien) ; son verdict peut être
     faussé par la remise à zéro : relancez --renovate-preflight ensuite si besoin"`, sans l'attendre. À **Arrêter** (L4, déc. 25 :
     tout est coupé), il est supprimé aussi : prévoir un paramètre (ex. `renovate_arreter_passage --avec-preflight`).
2. Retirer `renovate_attendre_fin_passage` et la variable `RECETTE_ATTENTE_RENOVATE_SECONDES` (aucun autre appelant). Mettre à jour
   le commentaire d'en-tête (:445-449) et celui de `renovate_pause` (:469 : « attend la fin » → « arrête le passage en cours »).
3. **Jalons de la console** : dans `mca/console/scenarios/quick_start.toml` (:326 et :520), changer l'identifiant **et** le texte :
   `{ jalon = "renovate-arret", texte = "Le passage de Renovate en cours est arrêté pour démarrer tout de suite" }` (le texte du
   scénario est celui qui s'affiche). Aucune ligne `::attente::` n'est plus émise par cette étape.
4. La fonction servira aussi à Arrêter (L4) : son corps n'utilise que `renovate_jobs_actifs`, `kc`, `jq`, `jalon`, `ok` et `warn`,
   tous définis avant la garde `RECETTE_SOURCE_ONLY` (:890) ou dans le Day-0 que le kit source (`ok`/`warn`/`jalon`/`kc` :
   `mca-init-day0-kiac_mca.sh:153-175`) ; donc disponibles pour `platform_mca.sh`, qui source le kit (§4.3).

**Tests** — `test_recette_helpers.sh` (section 6 ter bis, T67) :
- **Étendre le faux `kc`** (:176-193) : `*"delete job "*` → écrire `delete job <noms>` dans `RLOG`, rendre 1 si `RZ_DELETE_ECHEC=1` ;
  `*"get pods -l job-name="*` → sortie vide par défaut, un nom de pod si `RZ_POD_RESTE=1` ; `get jobs -o json` → ajouter un
  `renovate-preflight` actif aux éléments si `RZ_PREFLIGHT=1`. Pour l'absence de boucle d'attente, **ne rien écrire dans `RLOG`**
  (les comparaisons exactes de :228, :232, :244 et :249-254 casseraient) : compter les appels à `sleep` dans un fichier à part (`$OUT/sleeps`, via
  le faux `sleep` de :195) et vérifier qu'aucune ligne `::attente::` n'est écrite avec `MCA_JALONS=1`.
- **Trois contrôles existants vérifient l'ancienne attente : ils sont remplacés, pas assouplis**, parce que le comportement change
  (décision D18 = B ; à dire au journal) :
  - :237-238 (« passage de Renovate terminé », compteur `jobs_actifs` à 0) → Job actif : `RLOG` exactement
    `renovate:suspendu|delete job renovate-123|demo_app_a_neuf|preuves|comptes|fault off --all|accelerer_off|renovate:réactivé|`,
    message « passage de Renovate arrêté », aucun `sleep`, et `renovate-100` (terminé), `renovate-99` (en échec), `autre-job`
    (étranger) **jamais** passés à `delete` ;
  - :239-240 (`RECETTE_ATTENTE_RENOVATE_SECONDES=4`, « n'est pas terminé après 4 s ») → `RZ_DELETE_ECHEC=1` puis `RZ_POD_RESTE=1` :
    avertissement « n'a pas pu être arrêté », code 0, `renovate:réactivé` en dernier ;
  - :276 (`project remove` seul, « un passage de Renovate est en cours ») → cherche le message d'arrêt et `delete job renovate-123`
    entre `renovate:suspendu` et `fj_expect 204 DELETE`.
- Aucun Job : les séquences exactes de :228 et :232 (aucun `delete`) restent telles quelles (non-régression T67, ordre
  `renovate:suspendu` … `renovate:réactivé` conservé).
- `RZ_PREFLIGHT=1` seul : aucun `delete`, avertissement « essai à blanc… laissé tel quel ».
- Le test de format :415 (`attente_jalon renovate-attente 20 180`) reste tel quel : il teste le format `::attente::`, pas l'étape.

`test_console_chapitres.py` (à la racine) :
- `TableauDesChapitres.SORTIES` (:331-332) : `::jalon:: renovate-attente Il termine son passage` → `::jalon:: renovate-arret Arrêt du
  passage` ; texte attendu :352 → `("✔", "Le passage de Renovate en cours est arrêté pour démarrer tout de suite")`.
- `::attente:: renovate-attente 20 180` (:253 et :331) : ces lignes servent à tester l'affichage générique d'une attente dans la
  remise à zéro (:259-260, :356, :361-364). Remplacer seulement l'identifiant par `attente` (attente générique de `wait_for`, Day-0
  :282, réellement émise pendant une remise à zéro, ex. `acceptance_mca.sh:548`) en gardant `20 180` : les assertions chiffrées ne
  changent pas. À :253, remplacer l'avertissement simulé par le nouveau (« n'a pas pu être arrêté »).
- Ne pas toucher la classe `Alertes` (:276-303 : lignes réelles du 23/10 et exemples d'alertes, toujours valables pour le
  classement des lignes) ni `Progression` au-delà de :253.
- Vérifier que chaque test modifié **échoue sans le code** (copie jetable, `AGENTS.md` §5), puis `./check_all.sh --cible` pendant le
  travail, `./check_all.sh` complet avant le commit.

**Preuve réelle** (cluster de test, santé vérifiée avant ; `k() { kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache "$@"; }`) :
- enchaîner **sans délai** `./acceptance_mca.sh renovate run && time CONFIRM_RECETTE=1 ./reset_mca.sh acceptance` : un
  passage ne dure qu'une vingtaine de secondes avec `demo-app` seule (23 s le 27/10), et la remise à zéro passe d'abord par
  `confirmer_recette`, `need_cluster` et `retenue_lever_tout` ;
- la preuve n'est valable que si la sortie contient « passage de Renovate arrêté » et **pas** « aucun passage de Renovate en cours » ;
  sinon, recommencer ;
- noter au journal le nom du Job arrêté (`renovate-recette-<horodatage>`, affiché par `renovate run`) ; vérifier
  `k -n mca-system get job <J>` → `NotFound` et `k -n mca-system get pods -l job-name=<J>` vide (l'étiquette `job-name` est
  sur les pods, pas sur le Job) ;
- la commande a duré bien moins qu'avant (plus d'attente de 3 min) : noter la durée mesurée ; puis `./mca-init-day0-kiac_mca.sh --verify`
  vert (aucun Job Renovate en échec).

**Documents** (même commit) :
- `ALL_COMMANDS.md` §5.2 (:371-372, remise à zéro), §6.1 (:394, `project remove` : « attend la fin d'un passage » → « arrête le
  passage en cours ») et §6.1 variables (:423 : `RECETTE_ATTENTE_RENOVATE_SECONDES` retirée, `RECETTE_ARRET_RENOVATE_SECONDES`
  ajoutée, défaut 60, ce qu'il se passe au-delà ; `renovate-preflight` laissé tel quel).
- `MANUEL_ADMINISTRATEUR.md` :122, :729 et §9.3 :770 (ligne de la variable remplacée par `RECETTE_ARRET_RENOVATE_SECONDES`, `60`).
- `USER_ACCEPTANCE_TEST_PLAN.md` :98 (« attend la fin d'un passage en cours »), :104 (message attendu : « passage de Renovate
  arrêté… ») et :573 (dépannage).
- `CONSOLE_UAT_USER_FRIENDLY.md` :262 (écran d'exemple : ligne d'attente remplacée par la ligne d'arrêt), :309 et :490 (nom de la
  fonction).
- `CHOIX_A_REVOIR.md` n° 3 (T67 : attente remplacée par l'arrêt, D18 = B).
- `AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md` R7 (:156) : seulement une mention « attente remplacée par l'arrêt du passage (T77,
  L1) », sans réécrire le constat.
- Après la preuve réelle, revoir **avec la durée mesurée** les durées fixes devenues trop longues : `duree` des chapitres
  `remise-a-zero` (`quick_start.toml:322`, « 10 s à 6 min ») et `remise-en-etat` (:514, « 3 à 6 min »), « de quelques secondes à
  6 min » de `USER_ACCEPTANCE_TEST_PLAN.md:98` et de `CLI_PLAN_REALISATION.md` :430 et :576. Écrire la durée mesurée, pas une
  soustraction supposée de 3 min.
- Ne pas toucher aux lignes datées du journal (`PLAN_AND_REVIEW.md` :798, :1007) ni à `legacy/`. Finir par le grep d'`AGENTS.md`
  §6.7 sur `renovate-attente`, `renovate_attendre_fin_passage` et `RECETTE_ATTENTE_RENOVATE` (hors `legacy/`, `.claude/worktrees/`
  et journal daté) : seule reste attendue `test_recette_helpers.sh:415`.

**Décision de l'utilisateur** (27/10, déc. 34) : délai d'arrêt **60 s** (`RECETTE_ARRET_RENOVATE_SECONDES`, défaut 60) ; d'ordinaire
l'arrêt prend ≈ 30 s.

---

## 3. L2 — Base de failles en mémoire (spécification §6, §11)
**Aujourd'hui** (`mca-init-day0-kiac_mca.sh`, `render_renovate_cronjob` :1672-1727) : volume `osv-work` = `emptyDir: {}` (:1725)
monté sur `/tmp/osv-offline` (:1719) ; ressources `requests` 100m / 4Gi, `limits` 2 / 4Gi, **écrites en dur** (:1699 ; aucune variable
dans `mca.env`) ; `NODE_OPTIONS=--max-old-space-size=3072` (:1713) ; Job gardé 1 h après la fin (`successfulJobsHistoryLimit: 1`
:1681, `ttlSecondsAfterFinished: 3600` :1687). `mca/renovate/osv_db_refresh.py` (`copy_to_work` :250-264) vide déjà tout le dossier
de travail (`remove_tree` de chaque entrée) avant la copie des `*.nedb`. L'essai à blanc (`renovate_preflight_job` :486-494) recopie le
CronJob et ne remplace que le volume `config` ; `renovate_preflight` (:511) mesure le pic par `kubectl top` toutes les 10 s et rend
« go » sous `RENOVATE_PREFLIGHT_MAX_MI` = 3584 Mi (:485), seuil calé sur 4 Gi ; il n'applique le CronJob qu'en cas de go (:546-547).

**À faire**
1. `osv-work` → `emptyDir: {medium: Memory, sizeLimit: 1500Mi}` (:1725).
2. Mémoire du conteneur : requests et limits **5Gi** (:1699, valeur en dur : la changer là). Ne pas toucher `NODE_OPTIONS`.
3. `copy_to_work` vide bien tout le dossier (fichiers temporaires `*.nedb~` compris) ; aucun test de `test_osv_db_refresh.py` ne le
   couvre : en ajouter un (fichiers `npm.nedb~` et un fichier quelconque déposés dans le dossier de travail avant l'étape → absents après,
   copie complète présente).
4. `RENOVATE_PREFLIGHT_MAX_MI` **reste à 3584 Mi** (déc. 35) : dernier pic mesuré par
   l'essai à blanc 1353 Mi (`PLAN_AND_REVIEW.md` :856), plus ≈ 1 Gio de dossier en mémoire, soit ≈ 2,4 Gio : la marge reste large.
   Toute modification du seuil met à jour dans le même commit `test_day0_generation.sh:447`, `MANUEL_ADMINISTRATEUR.md:481`,
   `ALL_COMMANDS.md:170` et `:238`.
5. Commentaires et docstring devenus faux (même commit) : Day-0 :1620 (« reçoit donc 4 Gi… » → 5 Gi, dossier de la base en mémoire,
   taille plafond 1500Mi) et :2388 (« les 4 Gi du CronJob » → « les 5 Gi ») ; `osv_db_refresh.py` docstring point 5 (:17, « disque
   temporaire du pod » → dossier en mémoire, taille plafond 1500Mi). Le commentaire :1652 (historique du volume lié au control-plane)
   reste vrai : ne pas y toucher.

**Tests** (`test_day0_generation.sh`, contrôles du CronJob par `render_renovate_cronjob | yaml2json` + `jq`, :96-121 ; essai à blanc
:444-460)
- **Modifier** le contrôle existant :97 (ne pas en ajouter un second) : `requests.memory == "5Gi"` et `limits.memory == "5Gi"`, message
  « 5 Gi (placement sur worker-1) et plafond de tas Node 3072 Mo » ; il échoue tel quel après le changement.
- Compléter le contrôle :104-108 : volume `osv-work` avec `emptyDir.medium == "Memory"` et `emptyDir.sizeLimit == "1500Mi"` ; dans
  le message :109, remplacer « copie de travail sur disque temporaire » par « copie de travail en mémoire (taille plafond 1500Mi) ».
  Le reste du CronJob est inchangé (volumes `cache`, `tmp`, env `OSV_*`) et reste vérifié par les contrôles actuels.
- Nouveau contrôle près de :456 : le Job `renovate-preflight` garde le volume `osv-work` (`medium == "Memory"`, `sizeLimit == "1500Mi"`),
  identique à celui du CronJob (l'essai à blanc doit mesurer la configuration qu'il active).
- `test_osv_db_refresh.py` : le test du point 3 d'« À faire ».
- Vérifier que chaque contrôle modifié ou ajouté **échoue** sans le changement du Day-0.

**Mise en place** : lancer **`./mca-init-day0-kiac_mca.sh --renovate-preflight` seul** (pas `--reconcile-projects`, qui
appliquerait le CronJob avant de l'avoir validé, contrairement à D08, et rejouerait tous les projets et le contrôleur). Il joue l'essai
à blanc avec 5Gi et le dossier en mémoire, et n'applique le CronJob qu'en cas de go. Vérifier ensuite
`k -n mca-system get cronjob renovate -o yaml` (5Gi en requests et limits ; `osv-work` en `medium: Memory`, `sizeLimit: 1500Mi`).
**No-go** : s'arrêter et le dire à l'utilisateur, sans lancer `project add` (son `--add-project` réappliquerait le CronJob non
validé) ; en particulier, un no-go dû au seul seuil (pic entre 3584 et 4608 Mi) **ne se corrige pas en changeant le seuil** sans
réponse de l'utilisateur.

**Preuve réelle** (cluster de test, 2 dépôts suivis par Renovate : `demo-app` et `demo-break`). Pour **chaque passage mesuré**,
vérifier dans son journal (`k -n mca-system logs <pod>`) la ligne « MCA (base de failles OSV) : base de failles à jour : … »
(statut `"current"` dans la ligne `MCA-OSV-DB`) ou « … base de failles gardée : … » (statut `"kept"`, github.com injoignable) : ces
deux cas ne téléchargent rien. Un passage au statut `"updated"` (nouvelle base téléchargée, ≈ 6 par jour avec `OSV_DB_CHECK_MINUTES=0`)
ou `"none"` (Renovate télécharge lui-même) est **écarté** de la mesure : en relancer un autre.
0. **Référence hors passage** (aucun pod `renovate-*` en cours) : `k describe node kiac-mca-cluster-worker-1` (mémoire demandée,
   « Allocated resources ») et `k top node` (mémoire utilisée) ; noter les deux chiffres (ils corrigent la spécification §6, voir
   « Documents ») et garder `k top node` comme niveau de référence pour l'étape 4.
1. `./acceptance_mca.sh project add demo-break` (projet de recette, retiré à la fin). Laisser le passage suivant ouvrir ses PR, puis
   attendre la fin des pipelines et réparations qu'elles déclenchent.
2. **Écriture d'un passage**. Mesurer un passage où Renovate n'a plus rien à ouvrir (PR de `demo-break` déjà ouvertes au passage
   précédent), **sans pipeline ni réparation en cours** pendant la mesure : `k get pods -A` avant et après, aucun pod actif dans
   `woodpecker`, `mca-ci` (pipelines) ni `mca-workers` (réparations) ; le noter. Lancer le passage par
   `./acceptance_mca.sh renovate run` (Job `renovate-recette-<epoch>`). Script de relevé à réécrire dans `/tmp` (modèle :
   `SPACE_BUG.md`, « Script de relevé ») : toutes les **3 s**, `k get --raw /api/v1/nodes/kiac-mca-cluster-worker-1/proxy/metrics/cadvisor`,
   compteur du **conteneur Renovate seul** :
   `container_blkio_device_usage_total{pod=~"renovate-.*",container="renovate",device="/dev/vdb",operation="Write"}`. Ne pas additionner
   la série du pod (`container=""`) et celle du conteneur (on compterait deux fois). Garder la **dernière valeur lue avant la disparition
   du conteneur** (la série disparaît quand il se termine). **Critère : ≤ 0,2 Go** pour ce compteur (avant : 1 674 Mo pour le pod
   Renovate seul, `SPACE_BUG.md`). Le total du nœud (`id="/"`, avant/après) est noté pour information seulement (il compte les autres
   pods). Critère non tenu : noter la mesure, **s'arrêter et le dire à l'utilisateur**.
3. **Pic de mémoire**, mesuré **dans le conteneur** (cAdvisor et `kubectl top` ne se rafraîchissent que toutes les 10 à 15 s et peuvent
   manquer le surcoût bref du plus gros fichier, 394 Mo, en double pendant sa réécriture ; ils ne servent que de recoupement) :
   - dès que le pod du passage est `Running`, vérifier le cgroup v2 :
     `k -n mca-system exec <pod> -c renovate -- cat /sys/fs/cgroup/cgroup.controllers` ;
   - pendant tout le passage, **chaque seconde** : `k -n mca-system exec <pod> -c renovate -- cat /sys/fs/cgroup/memory.current
     /sys/fs/cgroup/memory.stat`, en notant `anon` et `shmem` (`shmem` = le dossier en mémoire), et dans le même appel
     `df -k /tmp/osv-offline` (occupation exacte du dossier en mémoire ; la taille affichée doit être ≈ 1500Mi, sinon le noter : la
     taille plafond n'est alors appliquée que par le kubelet) ;
   - à la dernière lecture, `memory.peak` (borne haute : il compte aussi le cache disque récupérable ; absent selon le noyau → le noter) ;
   - après la fin : motif de fin du conteneur
     (`k -n mca-system get pod <pod> -o jsonpath='{.status.containerStatuses[0].state.terminated.reason}'`, attendu `Completed`,
     jamais `OOMKilled`) ;
   - **critère : le plus haut relevé de `memory.current` laisse une marge ≥ 0,5 Gio sous 5 Gio** (≤ 4,5 Gio). Sinon : **s'arrêter et le
     dire à l'utilisateur** (monter à 6 Gio ou réduire le tas change le dimensionnement décidé en D01).
   - Recoupement du dossier en mémoire : occupation maximale du volume `osv-work` du pod `renovate-*` dans
     `k get --raw /api/v1/nodes/kiac-mca-cluster-worker-1/proxy/stats/summary` (rafraîchi lentement, comme cAdvisor) ; marge sous
     1500Mi à noter (le `df` de l'étape précédente fait foi).
4. **Mémoire rendue** : une fois le passage terminé (pod `Completed`, gardé 1 h), `k top node` sur `worker-1` revient au niveau de
   référence de l'étape 0 (à la variation normale près) : le dossier en mémoire du pod terminé est bien rendu. Le noter.
5. `CONFIRM_RECETTE=1 ./acceptance_mca.sh project remove demo-break`, puis `./mca-init-day0-kiac_mca.sh --verify` vert.
6. **Non prouvés en réel** (à écrire tels quels au journal de `PLAN_AND_REVIEW.md` §8 et au compte rendu) : le chemin « sans base
   gardée » (Renovate télécharge lui-même : archive ≈ 80 Mo + extraction 574 Mio + réécriture du plus gros fichier 394 Mo ≈ 1,05 Gio
   estimé, sous 1500Mi) ; le message affiché quand la taille plafond est dépassée (spécification §6 : « un message lisible » ; le témoin
   du contrôleur ne reconnaît aujourd'hui que « Unable to read vulnerability information », `mca_controller.py:1935`).

**Documents**
- `ARCHITECTURE_ET_DECISIONS.md` : mémoire de Renovate 4 → 5 Gio, §2.1 (:55), R8 (:137), ligne D01 (:164) — mention « D22, 27/10 ».
- `MANUEL_ADMINISTRATEUR.md` :74 (« CronJob à 4 Gi de mémoire ») et :106 (« les 4 Gi de mémoire de Renovate ») → 5 Gi ; :481
  (« pic < 3,5 Gi ») inchangé tant que le seuil reste à 3584 Mi.
- `ALL_COMMANDS.md` :170 et :238 (seuil 3,5 Gi, `RENOVATE_PREFLIGHT_MAX_MI`) : inchangés tant que le seuil reste à 3584 Mi.
- `readme_mca.md` : **ne pas réécrire** la ligne d'historique T11 (:614, seule mention de 4 Gi) ; n'y ajouter qu'une ligne de
  résultat de L2 si le tableau de recette l'appelle.
- `SPACE_BUG.md` : résultat mesuré (écriture du conteneur Renovate, pic de mémoire, occupation du dossier en mémoire).
- Spécification `ETUDE_MODES_PLATEFORME.md` : §6 (:293) « worker-1 : 16,1 Gio allouables, 2,8 Gio demandés au repos » → « 15,7 Gio
  allouables (16493616Ki) ; mémoire demandée et utilisée au repos : <chiffres de l'étape 0> ; une demande de 5 Gio tient » ; §11.3 :
  chiffre mesuré à la place de l'estimation (0,07 Go par passage).
- Commentaires du Day-0 (:1620, :2388) et docstring d'`osv_db_refresh.py` (:17) : point 5 d'« À faire ».

**Décision de l'utilisateur** (27/10, déc. 35) : `RENOVATE_PREFLIGHT_MAX_MI` **reste à 3584 Mi** ; réexaminé avec l'utilisateur à partir
du pic réel mesuré à l'étape 3 de la preuve.

---

## 4. L3 — État de la plateforme, Pause, Production (spécification §5, §5.2, §5.4)
**Deux commits** (chacun : `./check_all.sh` vert juste avant, preuve réelle, documents, journal) :
- **L3a — Contrôleur** (§4.2) : la Pause dans `mca_controller.py` et ses tests. Seul, il ne change aucun comportement : aucun
  script ne pose encore la Pause. Mise en place par le cycle court (`--only controller` puis `--reload-controller`).
- **L3b — Scripts** (§4.1, §4.3 à §4.7) : état enregistré, `platform_mca.sh`, kit de recette, Day-0, `--verify`. **Ne pas le
  couper davantage** : un Day-0 qui finit en Pause sans `accelerer_on`/`accelerer_off` adaptés ni commande `production` laisserait
  les tests (Renovate suspendu pendant un test) et la mise en service cassés entre deux commits.

Numéros de ligne indicatifs (relevés le 27/10, avant L1 et L2) : vérifier avant de modifier.

### 4.1 Modèle d'état (L3b)
- **ConfigMap `mca-plateforme-etat`** (namespace `mca-system`), source de vérité dans le cluster. Clés : `etat` (`pause` |
  `production` | `test`), `depuis` (epoch), `geste` (texte court : « Pause », « Production », « fin du test », « installation »,
  « mise à jour », « Démarrer »…), `fin_test_prevue` (epoch, vide sinon ; utilisé par L5).
- **Fichier d'état du Mac** `.mca-etat.json` à la racine du projet (ajouter à `.gitignore`) : copie du dernier état connu +
  champs de L4 (`arretee`, `par`, `quand`, `replicas`, `duree_demarrage_s`, `duree_remise_recette_s`). Écrit à chaque passage d'état,
  de façon atomique (fichier temporaire du même dossier puis `mv`). Chemin remplaçable par `MCA_ETAT_FICHIER`.
  **Les tests ne doivent jamais toucher le vrai fichier** (il porte `arretee=true` après un vrai Arrêter) : exporter
  `MCA_ETAT_FICHIER="$OUT/etat.json"` en tête de **tout** test qui charge ou lance le Day-0, le kit, `pace_mca.sh`,
  `reset_mca.sh` ou `platform_mca.sh`, avant le chargement (`grep -l` sur `test_*.sh test_*.py` : au moins
  `test_recette_helpers.sh`, `test_day0_generation.sh`, `test_plateforme.sh`, `test_confirmations_destruction.sh`,
  `test_kube_context.sh`, `test_mac_hosts.sh`, et les tests de la console qui lancent un script). Contrôle ajouté à
  `mca/outils/lancer_controles.py` (avec son test dans `test_lancer_controles.py`) : empreinte de `.mca-etat.json` (ou son
  absence) identique avant et après le contrôle complet, sinon échec « un test a écrit le fichier d'état du Mac ».
- **Qui écrit** : seuls le Day-0 (`plateforme_etat_initial`) et les gestes (pause, production, entrée et sortie de test ; Arrêter et
  Démarrer en L4). **Une lecture n'écrit jamais rien** (`./platform_mca.sh status`, que la console relira souvent).
- **Fonctions communes, dans le Day-0** (le kit et `platform_mca.sh` le chargent ; le Day-0 lancé seul en a besoin). **Aucune
  n'appelle de fonction de `acceptance_mca.sh`** : `accel_active`, `panne_saved`, `retenue_cles` n'existent pas dans le Day-0 lancé
  seul (sous un `if`, une commande introuvable rend 127 sans déclencher `set -e` : le tempo rapide serait vu inactif en silence), et
  `retenues_actives` (:161) attend le JSON de `--verify` en argument. Chaque lecture est tolérée (`|| true`).
  - `plateforme_etat_cm` : champ `etat` de la ConfigMap, vide si absente.
  - `plateforme_etat_deduire` (**lecture seule**) → `ÉTAT RAISON`, règles dans cet ordre (déc. 22 et 32, spécification §5.4) :
    1. CronJob `renovate` absent, ou aucun projet dans `mca-validated-projects` (`validated_projects_json` :1603) → `pause`, raison
       `installation` (installation neuve ou inachevée : une installation interrompue puis relancée a `CLUSTER_CREATED=0`) ;
    2. tempo rapide (`kc -n mca-system get configmap mca-recette-accelere`, comme :1883), retenue du kit
       (`renovate_retenu_par_recette` :160), retenue du contrôleur (`demo_hold` non vide dans `/api/state`) ou `/healthz`
       `accelerated=true` → `pause`, raison `test` (le contrôleur n'est lu que s'il répond) ;
    3. `.spec.suspend` du CronJob vrai sans panne simulée `renovate` (`kc -n mca-system get configmap mca-recette-pannes -o
       jsonpath='{.data.renovate}'`) → `pause`, raison `suspendu` ;
    4. sinon → `production`.
  - `plateforme_etat_lire` : `plateforme_etat_cm`, sinon l'état déduit (sans rien écrire).
  - `plateforme_etat_ecrire ÉTAT GESTE` : ConfigMap (`create … --dry-run=client -o yaml | kc apply -f -`) puis fichier du Mac ;
    `depuis` gardé si l'état ne change pas.
  - `plateforme_etat_initial` (**Day-0 seulement**, appelée en tête de `deploy_mca_system`, §4.4 point 5) :
    `CLUSTER_CREATED=1` (cluster créé par ce passage : installation neuve, `RECREATE_CLUSTER=1`, `reset_mca.sh
    platform` ; :434-459) → écrit `pause`, geste `installation` ; ConfigMap présente → **rien, état gardé, même en mode `install`**
    (le mode `install` est aussi celui de la mise à jour : cluster réutilisé, données conservées, :6-7 et `ALL_COMMANDS.md` §2.1) ;
    ConfigMap absente → `plateforme_etat_deduire`, écrit l'état déduit (geste `installation` pour la raison 1, `mise à jour` sinon) et
    l'annonce (« état d'avant la mise à jour : production → reprise en production » ; « … : un test était en cours → Pause » ; « … :
    Renovate suspendu → Pause ») ; raison `test` → `PLATEFORME_QUITTER_TEST=1` (§4.4 point 5). Pas d'écriture plus tôt (après
    `setup_namespaces`) : la règle 1 couvre l'installation interrompue puis relancée.
  - `renovate_reste_suspendu` : **seule condition de tout `suspend:false`** du CronJob `renovate` ; vrai (raison sur la sortie) si
    panne simulée `renovate` (lecture directe ci-dessus), retenue du kit, ou `plateforme_etat_lire` ni `production` ni `test`.
  - `plateforme_pause_api ACTION` (`poser` | `lever`) : sur le modèle du mode `resume` (:2592-2603) :
    `kc -n mca-system exec deploy/mca-controller -c controller -- python3 -c "…" "$ACTION"`, réponse JSON sur la sortie, code ≠ 0
    si HTTP ≠ 2xx. **Ne pas passer par `controller_exec_py` du Day-0** (:1906) : il ne transmet pas d'argument (seule la version du kit,
    `acceptance_mca.sh:49`, le fait, et elle n'existe pas dans le Day-0 lancé seul). Le kit et `platform_mca.sh` la réutilisent.
  - `plateforme_reappliquer_pause` : si `plateforme_etat_lire` = `pause` → `plateforme_pause_api poser` ; dépôts `non_retenus` cités
    en avertissement ; échec → `warn` (jamais d'échec de la commande) ; « token Woodpecker non configuré » → « Pause du contrôleur posée
    à la fin de --finalize ». État `production`/`test` avec `/healthz` `paused=true` → avertissement seulement, **rien n'est levé
    d'office** (« contrôleur en pause alors que l'état enregistré est production : ./platform_mca.sh production »).

### 4.2 L3a — Contrôleur : la Pause = retenue de démonstration étendue (spécification §5.2, « Comment la Pause est réalisée »)
Existant (`mca_controller.py`) : `demo_hold(name)` :1481 (retenue non expirée), `demo_held(name, gate)` :1488, portes
`DEMO_HOLD_GATES` :100, route `POST /api/admin/demo-hold` :1570-1628 (409 hors tempo rapide :1582), `demo_hold_set_approval` :1504,
`demo_hold_approve_blocked` :1511, `demo_hold_lift` :1539 (erreurs collectées, retenue retirée quand même), `expire_demo_holds` :1556.
Appelants de la retenue : `expire_rebase_waits` :452, `start_repair` :1088, `scan_production_due` :1846, `validate_candidate` :2484,
`reconcile_merges` :2577, `cleanup_previews` :2798, file `queued-fix` de `reconcile_once` :2951, `relaunch_lost_pipelines` :2983
(aucun ne lit les champs de la retenue hors `demo_held`). **Le témoin `renovate_watch` n'appelle pas `demo_hold()`** : il lit
`S.data["demo_hold"]` (:2034). Non retenus aujourd'hui : `retrying` → `restart_pipeline` (:2946-2950), rappels de `sync_debt_issue`
(:2218-2226), reprise des promotions par `reconcile_merges` (:2579-2582 → `resume_stuck` → `promote()` :2555), délai des rebases
(la porte saute l'escalade mais le temps court : à la levée, tout part d'un coup ; test :3433-3438).

**À faire**
1. **État** `S.data["platform_pause"] = {"pose": epoch, "par": texte, "approbation_avant": {repo: valeur}, "avertis": [clés
   repo#pr]}` (absent = pas de pause ; **pas d'expiration**). Fonction `platform_paused()`. Exposé par `/healthz` (:687, `"paused":
   bool`) et `/api/state` (:3070, `platform_pause`).
2. **Route `POST /api/admin/platform-pause`** (même authentification que `demo-hold`), actions `poser` | `lever`, `admin_log`
   `platform-pause-poser` / `platform-pause-lever` :
   - **`poser`** : permis **quel que soit le tempo**. Appels réseau hors du verrou global.
     - Projets du contrat `enabled:false` ignorés. Recherche `/repos/lookup/<repo>` avec `ok=(200, 404)` : **404 = dépôt absent de
       Woodpecker** (projet pas encore activé, `demo-app` avec `DEMO_ENABLED=0` :2366, activation échouée) → ignoré, cité dans la
       réponse (`non_retenus`) et dans `admin_log`, sans échec.
     - **Idempotent dépôt par dépôt** : pour chaque dépôt trouvé, relire `require_approval` ; s'il n'est pas `all_events`, le poser.
       La valeur d'avant n'est mémorisée que si le dépôt n'est pas déjà dans `approbation_avant` (un dépôt recréé sous le même nom, comme
       `demo-app` à chaque remise à zéro, `acceptance_mca.sh:611`, garde la valeur mémorisée la première fois). Une Pause déjà posée
       complète donc les dépôts nouveaux ou revenus à la valeur par défaut, au lieu de ne rien faire.
     - **Retenue de démonstration encore posée** (possible : `retenue_lever_tout` ignore les erreurs, `acceptance_mca.sh:746`) :
       la Pause l'**absorbe** au lieu de la lever (lever approuverait les pipelines retenus en pleine Pause) : si
       `pipelines == "retenus"`, la valeur d'avant mémorisée pour ce dépôt est `h["approbation_avant"]` (ou
       `DEMO_HOLD_APPROVAL_DEFAULT`), **pas** la valeur lue (`all_events`) ; la retenue est retirée de `S.data["demo_hold"]` à la fin
       d'un `poser` réussi, sans approbation (`admin_log` `demo-hold-lift`, raison « absorbée par la Pause »).
     - **Autre erreur** (Woodpecker injoignable, 5xx, PATCH refusé, jeton absent) → **502** ; ce que cet appel a changé est défait
       (PATCH de la valeur lue), `platform_pause` retiré s'il a été créé par cet appel, retenues inchangées.
     - Réponse : `{"pause": …, "retenus": [...], "non_retenus": [...]}`.
   - **`lever`** (modèle `demo_hold_lift`, **jamais bloqué par un dépôt disparu**) : pour chaque dépôt de `approbation_avant` :
     rétablir la valeur, puis approuver les pipelines « blocked » (`demo_hold_approve_blocked`) ; **404 = dépôt retiré entre-temps →
     ignoré sans erreur** ; autres erreurs collectées dépôt par dépôt. Puis, sous `S.lock` :
     - délais des rebases **figés** (spécification §5.2) : pour chaque tâche `awaiting-rebase` avec `rebase_wait`,
       `since += now − max(since, pose)` (une attente commencée pendant la Pause n'est décalée que de sa propre durée) ;
     - témoin : `r = S.data.setdefault("renovate", {})` ; `r["window_since"] = now` ; `r["window_minutes"] = 2 *
       RENOVATE_INTERVAL_MINUTES` (`S.data["renovate"]` peut valoir `None` : contrôleur neuf, API en erreur au premier tour) ;
       `S.data["platform_pause_levee"] = now` ;
     - `platform_pause` effacé **dans tous les cas** ; erreurs restantes rendues (`"erreurs"`) et notées dans `admin_log`. Réponse 200
       (aussi sans Pause posée : rien à faire).
3. **Portes** : `demo_hold(name)` et `demo_held(name, gate)` renvoient vrai pour tout projet quand `platform_paused()` (couvre
   les portes listées ci-dessus, **pas le témoin**, point 5). Pendant la Pause, les textes des portes deviennent : `fix-held`
   « plateforme en pause : réparation à la sortie de la Pause » (:1094), `merge-held` « plateforme en pause : fusion à la sortie de la
   Pause » (:2490), réponse au pipeline « validé ; fusion retenue (plateforme en pause) » (:2496) ; pendant une retenue, textes actuels.
4. **Portes en plus, pendant la Pause seulement** :
   - branche `retrying` de `reconcile_once` : pas de `restart_pipeline` (la tâche reste `retrying`, reprise au tour qui suit la levée) ;
   - rappels de sécurité de `sync_debt_issue` : aucun commentaire de rappel (le texte de l'issue continue d'être mis à jour) ;
   - **reprise des promotions** (`reconcile_merges` :2579) : une tâche `merged` dont la promotion vaut `None` ou `committing` (commit
     GitOps pas encore fait) **n'est pas reprise** : sa mise en production part au premier tour qui suit la levée. Une promotion
     `waiting` (commit déjà poussé, Argo CD déploie de toute façon) **est reprise** : `finish_promotion` vérifie la production et revient
     en arrière si besoin (« ce qui était déjà lancé va à son terme »). Une promotion en cours dans le processus (`IN_FLIGHT`) va à son
     terme. Sans cela, tout redémarrage du contrôleur (`--reload-controller`, Day-0, Démarrer en L4) mettrait en production en Pause ;
   - `expire_demo_holds` : pendant la Pause, aucune approbation rétablie ni pipeline approuvé ; une retenue expirée est simplement
     oubliée (notée dans `demo_hold_expired`), la Pause gardant la main sur `require_approval` ;
   - maintenance du lockfile : côté Renovate (CronJob suspendu), rien au contrôleur.
5. **Témoin `renovate_watch`** (:2034-2044, pas couvert par le point 3) : `holding = platform_paused() or any(…)`. Pendant la Pause,
   statut `ok`/`none` : pas d'alerte, détail « plateforme en pause depuis HH h MM (Renovate suspendu exprès) » (au lieu du texte de
   la démonstration). Statut `stale-db` : pas d'alerte si la base n'était pas déjà trop vieille au dernier passage réussi
   (`osv_db_age_hours(osv, last_success) <= limit`), détail « plateforme en pause depuis … ; base de failles vieille de N h,
   renouvelée au premier passage après la Pause » ; base déjà trop vieille au dernier passage : alerte. `failed` et `degraded` restent
   des alertes. **Course avec `lever`** : le témoin lit l'ancien `window_since` sans verrou en tête de tour et réécrit tout
   `S.data["renovate"]` à la fin ; sous le verrou de l'écriture finale, si `S.data.get("platform_pause_levee", 0) >= now` (début du
   tour), ne rien écrire (le tour suivant recalcule).
6. **Message sur les PR** (spécification §5.2, déc. 27) : nouvelle fonction `pause_notify_prs()`, appelée par `reconcile_once`
   pendant la Pause seulement (`try/except`, jamais bloquante ; à ajouter à la liste de `quiet_reconcile` des tests). Pour chaque projet
   `enabled` dont le dépôt est connu de Woodpecker : PR ouvertes (Forgejo, comme `relaunch_lost_pipelines`) ; une PR est concernée si sa
   tête porte un pipeline « blocked » (liste des pipelines Woodpecker, champ du SHA — `commit` — à vérifier en Woodpecker 3.17) ou si sa
   tâche est retenue par une porte pendant la Pause (`queued-fix` retenu, `validated` retenu). Commentaire **une fois par PR et par
   Pause** : « **MCA : plateforme en pause depuis HH h MM.** Rien n'est construit, fusionné ni déployé tant que dure la Pause ; le
   pipeline partira au passage en Production ou au prochain test. » Marque dans `platform_pause["avertis"]` (`repo#pr`), **pas dans la
   tâche** : une PR de développeur poussée pendant la Pause n'a pas de tâche (son pipeline retenu n'appelle jamais le contrôleur).
   Une nouvelle Pause repart d'une liste vide. Erreur Forgejo ou Woodpecker : réessai au tour suivant.
7. **`forget_project`** (:1455-1466) : retire aussi le dépôt du projet de `platform_pause["approbation_avant"]` et ses clés de
   `avertis` (le retrait d'un projet de recette pendant la Pause est le cas normal : test fini, puis remise à zéro en Pause).
8. **Liste à écrire en commentaire au-dessus de `platform_paused()`** (et dans `ARCHITECTURE_ET_DECISIONS.md` §3 en L3b).
   *Continuent pendant la Pause* (ménage et suites de ce qui était déjà lancé) : nettoyage des préproductions terminées et des projets
   Sonar (`cleanup_previews` sauf l'expiration, `cleanup_sonar_projects`), oubli des escalades fermées, purge quotidienne des preuves
   (`purge_evidence` :3058), mise à jour du texte de l'issue de dette (sans rappel), suites d'un pipeline déjà parti (mise à jour de
   branche `rebase_if_behind` :2278, classement d'un échec `handle_failure` :2304), escalade d'un Job de réparation perdu (:2918-2939),
   vérification d'une promotion déjà commitée (`waiting`). *Ne partent pas* : réparations, fusions, promotions non commitées et
   reprises, scans, relances de pipeline (`retrying`, PR perdues), rappels de sécurité, escalades pour délai de rebase.

**Tests** (`test_mca_controller.py`, nouvelle classe `PlatformPauseTests` ; modèles : `DemoHoldTestCase` :3219,
`DemoHoldRenovateWatchTests` :3440, temps simulé en reculant les horodatages, `quiet_reconcile`, `run_until_ready`). `FakeWoodpecker`
(:3181) ne simule qu'un dépôt (n° 48), répond 200 à toute recherche et n'a qu'une panne globale : écrire un simulateur **à plusieurs
dépôts** (dictionnaire nom → `{id, require_approval, pipelines}`, 404 pour un dépôt inconnu, panne réglable dépôt par dépôt, journal
des PATCH et approbations) et remplacer `C.PROJECTS` par un contrat à deux projets dans `setUp` (rétabli par `addCleanup`). Les tests
de la retenue gardent le simulateur actuel (le test :3433-3438 reste inchangé). Cas :
- `poser` sans tempo rapide → 200 (et non 409) ; `all_events` sur chaque dépôt, valeurs d'avant mémorisées ; projet `enabled:false`
  ignoré ; dépôt inconnu (404) → 200, cité dans `non_retenus`, l'autre retenu ;
- `poser` avec panne sur le 2e dépôt après la réussite du 1er → 502, le 1er revient à sa valeur, `platform_pause` absent ;
- `poser` deux fois : dépôt revenu à `forks` entre-temps (recréé) → `all_events`, valeur mémorisée inchangée ; dépôt ajouté au contrat
  entre-temps → retenu, valeurs des autres intactes ;
- retenue de démonstration aux pipelines retenus (`approbation_avant=forks`, valeur actuelle `all_events`) puis `poser` → valeur
  d'avant mémorisée = `forks`, retenue retirée sans approbation ; 30 min simulées + `reconcile_once` → aucun PATCH ni approbation ;
  `lever` → `forks` ;
- pendant la Pause : réparation mise en file (`queued-fix`, aucun Job) ; fusion retenue (`validated`, pas de `claim_flight`) ; pas de
  scan ; pas de `restart_pipeline` d'une tâche `retrying` ; pas de rappel de sécurité ; préproduction de plus de
  `PREVIEW_MAX_AGE_SECONDS` non expirée ; évènement `merge-held` au texte de la Pause ;
- tâche `merged`, promotion `None`, `IN_FLIGHT` vide, Pause posée → `reconcile_once` ne fait aucun commit GitOps ; après `lever`, la
  promotion a lieu ; promotion `waiting` → `finish_promotion` appelé ;
- témoin : statut `ok` ancien → pas d'alerte, détail de la Pause ; `failed` → alerte ; dernier passage réussi avec une base de 2 h,
  horloge avancée de 20 h → pas d'alerte ; base déjà vieille de 20 h au dernier passage → alerte ; `platform_pause_levee` postérieure
  au début du tour → rien d'écrit ;
- la Pause **n'expire pas** (`reconcile_once` après 2 h simulées : toujours posée) ;
- rebase : PR `awaiting-rebase` depuis 10 min à la pose, Pause de 2 h simulée, `lever`, `expire_rebase_waits` → toujours
  `awaiting-rebase` ;
- `lever` : approbations rétablies, pipelines bloqués approuvés, `window_since` = maintenant, réparation et fusion reprennent au tour
  suivant ; dépôt devenu absent (404) → 200, Pause levée, aucune erreur ; `poser`, `forget-project` d'un projet, `lever` → 200 ;
  état sans clé `renovate` → 200, Pause levée ;
- message : PR ouverte au pipeline « blocked », deux tours → un seul commentaire ; `lever` puis nouvelle Pause → un nouveau
  commentaire ; Forgejo en erreur au premier tour → commentaire au tour suivant ;
- `/healthz` (`paused`) et `/api/state` (`platform_pause`) exposent la Pause.

**Preuve réelle (L3a)** : cycle court ; `poser` par `kc … exec … -c controller -- python3 -c …` (route appelée dans le pod, jeton jamais
affiché) → `/healthz` `paused=true`, `require_approval=all_events` sur `demo-app` (API Woodpecker) ; pousser une branche sur `demo-app`
et ouvrir une PR → pipeline « blocked », commentaire de Pause sur la PR au tour suivant ; `lever` → valeur d'avant rétablie, pipeline
approuvé et lancé ; fermer la PR, supprimer la branche ; état d'avant rétabli, journal.

**Documents (L3a)** : `PLAN_AND_REVIEW.md` (journal) ; documents qui listent les routes d'administration du contrôleur
(`grep -rn "demo-hold" *.md` hors `legacy/`) : nouvelle route `platform-pause`. Le reste en L3b.

### 4.3 Nouveau script `platform_mca.sh` (L3b ; porte d'entrée unique, console et terminal)
- En tête : usage (lignes de commentaire), `set -Eeuo pipefail`, puis `RECETTE_SOURCE_ONLY=1 . "$SCRIPT_DIR/acceptance_mca.sh"` (qui
  source le Day-0 : `kc`, `jalon`, `trim_nodes`, fonctions du §4.1, `accelerer_*`, `retenue_*`, `renovate_*`). **Après** le chargement,
  redéfinir `on_error` et `die` (« Erreur : commande plateforme interrompue (code …, ligne …) ») et reposer le `trap … ERR` : le kit
  installe les siens (« recette interrompue », `acceptance_mca.sh:45-47`). **Ne pas réutiliser `MCA_RECETTE_SCRIPT`** : ailleurs, il
  désigne un faux kit **exécuté** (`pace_mca.sh:12,46`), pas chargé. Ajouter à `SCRIPTS=(…)` de `check_all.sh`.
- Sous-commandes de L3 : `etat [--json]`, `pause`, `production`. (L4 ajoute `start`, `stop`, `stop-and-reset`.)
- **`etat`** : ne démarre **jamais** le cluster (déc. 31) et **n'écrit jamais rien**. ConfigMap lue si l'API répond en 5 s
  (`--request-timeout=5s`) ; ConfigMap absente mais API joignable → état déduit (`plateforme_etat_deduire`, `source: deduit`, « état
  non encore enregistré : production d'après Renovate actif ; il sera enregistré au prochain Day-0 ou geste ») ; API injoignable →
  fichier du Mac (`source: mac`). Pas de `need_cluster` (il meurt sans contexte). Sortie humaine (« EN PAUSE depuis 2 h — aucune mise à
  jour de sécurité », « EN PRODUCTION depuis 3 h », « EN TEST (…) », « ARRÊTÉE depuis 2 j ») et `--json` (`etat`, `depuis`, `geste`,
  `fin_test_prevue`, `source` = `cluster` | `deduit` | `mac`).
- **`pause`** : test en cours (`etat=test`, tempo rapide ou retenue du kit) → `accelerer_off` (fin du test → Pause, §4.4 point 2) ;
  sinon : `plateforme_pause_api poser` (échec → `die` « Pause refusée par le contrôleur : … ; rien n'a changé » : `poser` a tout défait),
  dépôts `non_retenus` en avertissement ; CronJob `suspend:true` (le passage déjà lancé va à son terme, spécification §5.2) ;
  `plateforme_etat_ecrire pause Pause`. Déjà en Pause : `poser` rejoué (idempotent), « déjà en pause ».
- **`production`** : **refusée pendant un test** (`etat=test`, tempo rapide ou retenue du kit ; la spécification n'a pas de passage
  Test → Production, déc. 19) : « un test est en cours : quittez-le d'abord (./acceptance_mca.sh quit), la plateforme passera en
  Pause ; puis ./platform_mca.sh production », code ≠ 0, rien modifié. Sinon : `plateforme_pause_api lever` (erreurs rendues →
  avertissements, on continue : la Pause est levée), `plateforme_etat_ecrire production Production`, `renovate_reprendre` (respecte la
  panne simulée), puis, si le CronJob n'est pas suspendu, **un passage lancé aussitôt**
  (`kc -n mca-system create job --from=cronjob/renovate renovate-production-<epoch>`) ; si la base de failles a plus de 12 h, le
  dire (spécification §4 étape 4). Déjà en Production : « déjà en production », code 0.
- Confirmations en terminal : aucune pour `etat`, `pause`, `production` (non destructifs) ; la console pose sa question Oui/Non (L5).

### 4.4 Raccords dans les scripts existants (L3b)
1. **Entrée en Test** (`accelerer_on`, `acceptance_mca.sh:168-189`) : `plateforme_pause_api lever` (échec → `die` « Pause non levée :
   le test n'a pas commencé ») ; `plateforme_etat_ecrire test test` (`depuis` remis à maintenant, **sauf** quand le Day-0 réapplique
   le tempo d'un test en cours : `MCA_TEMPO_REAPPLICATION=1`, point 5) ; tempo posé comme aujourd'hui ; puis **`renovate_reprendre`** :
   `accel_apply` ne patche que `schedule` (:156), un test parti de la Pause garderait Renovate suspendu (aucun passage à la minute).
2. **Sortie de Test → Pause** (`accelerer_off`, :190-210 ; déc. 19 : toujours Pause, même si l'on venait de la Production). Ne joue que
   si le tempo rapide est actif **ou** `etat=test` ; sinon « rien à faire », **état inchangé** (une production n'est jamais quittée sans
   geste). Ordre : `plateforme_etat_ecrire pause "fin du test"` **d'abord** (sinon `retenue_lever_tout` → `retenue_lever_kit` →
   `renovate_reprendre` réactiverait Renovate) ; `plateforme_pause_api poser` (échec → `warn` « Pause du contrôleur non posée :
   ./platform_mca.sh pause », on continue : le test doit finir) ; `retenue_lever_tout` ; délais d'origine avec
   `"suspend":true` au lieu de `false` (:198) ; redémarrage du contrôleur **après** `poser` (la Pause est sur son disque : portes fermées
   dès le démarrage). Tempo inactif mais `etat=test` : CronJob `suspend:true` seulement.
3. **Remise à zéro de la recette** (`remise_a_zero`, :654-686) :
   - état : `test` → finit en Pause (par `accelerer_off`) ; **`production` ou `pause` : inchangé** (une remise à zéro n'est pas un
     test ; la production n'est jamais quittée sans geste ; choix de l'agent → `CHOIX_A_REVOIR.md`) ;
   - `renovate_reprendre` (:478-489) : condition `renovate_reste_suspendu` (Renovate laissé suspendu en Pause) ;
   - durée mesurée, écrite dans le fichier du Mac (`duree_remise_recette_s`) et annoncée au début : « Remise à zéro de la recette :
     environ N min (dernière fois : M min S s) » (déc. 15) ;
   - **place rendue au Mac une seule fois, à la fin** (déc. 30, aussi quand aucun projet n'est retiré) : `jalon trim …` puis
     `trim_nodes || warn "espace des VM non rendu au Mac ; à relancer : ./mca-init-day0-kiac_mca.sh --trim-nodes"` (échec =
     avertissement). `remise_a_zero` pose `local -x RECETTE_TRIM_DIFFERE=1` : `projet_retirer` (:549-551) saute alors son propre rendu
     (sinon un rendu par projet retiré). `MCA_SANS_TRIM=1` (posée par `platform_mca.sh` en L4 : Arrêter et « Arrêter et remettre
     à zéro » rendent la place à leur étape 4) saute le rendu de la remise à zéro.
4. **Nouvelle sous-commande `./acceptance_mca.sh quit`** (« Quitter le test », déc. 10) : `CONFIRM_RECETTE=1 remise_a_zero` puis
   Pause (si le test était en cours, c'est déjà fait par 3 ; la place est rendue par 3). Confirmation : Oui/Non (`o/N`) sur un terminal,
   `CONFIRM_RECETTE=1` sans terminal (déc. 29 : jamais de mot à taper pour une remise à zéro des tests). Ajouter sa ligne d'usage dans
   l'en-tête, `quitter) quitter_test ;;` à l'aiguillage (:894-915) et corriger `recette_usage` (:51, plage fixe `sed -n '2,25p'` : une
   ligne de plus ferait perdre la dernière) : lire l'en-tête jusqu'à la première ligne qui n'est pas un commentaire.
5. **Day-0** (`mca-init-day0-kiac_mca.sh`) :
   - **`plateforme_etat_initial` en tête de `deploy_mca_system`** (:1729), avant le heredoc qui rend le CronJob (:1877) ;
   - `render_renovate_cronjob` (:1680) : `suspend: false` seulement si au moins un projet est validé, aucune retenue du kit **et**
     `plateforme_etat_lire` = `production` ou `test` ; sinon `true`. **Aucune règle propre pour une ConfigMap absente** (elle vient d'être
     écrite par `plateforme_etat_initial`) ;
   - tempo rapide réappliqué (:1882-1886), ConfigMap `mca-recette-accelere` présente : `etat=test` →
     `MCA_TEMPO_REAPPLICATION=1 ./pace_mca.sh on` ; sinon (`PLATEFORME_QUITTER_TEST=1`, ou état enregistré `pause` /
     `production` avec un tempo resté posé) → `./pace_mca.sh off` (fin du test : retenue levée, délais normaux, Pause ; déc. 32 :
     « en test → Pause ») avec un avertissement. Sans ce changement, `on` réécrirait aussitôt `etat=test` ;
   - `validate_project_reference` (:2440-2446) : `renovate_reste_suspendu` remplace `renovate_retenu_par_recette` (raison affichée) ;
   - **Pause du contrôleur reposée à la fin des étapes qui activent des dépôts dans Woodpecker** (`plateforme_reappliquer_pause`) :
     fin de `finalize()` (après la boucle `validate_project_reference` et `renovate_preflight`, avant `return 0` : couvre `--finalize`
     et l'installation) ; fin de la branche `install` (après `finalize || true` :2584 : si `finalize` a échoué faute de jeton, 502
     toléré) ; fin de la branche `reconcile` (`--add-project`, `--reconcile-projects`), **après** la boucle
     `activate_woodpecker_repo` / `validate_project_reference` (:2621-2626 ; extraire cette boucle dans une fonction
     `reconcile_activer_projets` pour la tester) ; fin de la branche `reload` (`--reload-controller` : c'est par lui qu'arrive un
     nouveau contrôleur, spécification §5.2). **Pas juste après `deploy_mca_system`** : en mode reconcile, il passe avant
     l'activation (le dépôt d'un projet ajouté en Pause ne serait jamais retenu ; `demo-app` est recréé ainsi à chaque remise à zéro),
     et avant `--finalize` le contrôleur n'a pas de jeton Woodpecker (`wp()` :171-173). Le pipeline de référence d'un projet ajouté en
     Pause s'exécute donc avant la retenue de son dépôt. Avant `--finalize`, une installation neuve n'a que la ConfigMap `etat=pause` et
     le CronJob suspendu : c'est attendu (avertissement, pas d'échec) ;
   - **fin du mode `install`** : message « plateforme installée, en pause : ./platform_mca.sh production pour la mettre en service,
     ou lancez un test » (déc. 22) **seulement si** `etat=pause` et `geste=installation` ; installation existante : « état gardé :
     <état> » (ou l'annonce de l'état déduit). Même message à la fin de `reset_mca.sh platform` (:77-79), à la place de
     « Renovate assainit demo-app dans le quart d'heure » ;
   - `--verify` (`verify_operations` :2022-2085) : ajouter `'platform_pause': s.get('platform_pause')` au dictionnaire `OPS` (:2036 ;
     `/healthz`, donc `paused`, y est déjà). Pause posée → avertissement (`add_status pending`, pas d'échec) « plateforme en pause depuis
     <date de `platform_pause.pose`> : aucune mise à jour de sécurité n'est appliquée » ; `etat=pause` sans Pause du contrôleur →
     `pending` « Pause du contrôleur non posée (jeton Woodpecker absent ? --finalize ; sinon ./platform_mca.sh pause) ». **Pendant la
     Pause, une préproduction active depuis plus de `PREVIEW_MAX_AGE_SECONDS`** (:2079-2083, aujourd'hui un échec) est un
     avertissement « préproduction(s) gardée(s) pendant la Pause : la fusion attend la Production : … » : le contrôleur les épargne
     exprès ; hors Pause, inchangé. En Test : « EN TEST depuis … » (date lue dans la ConfigMap, lecture tolérée ; le tempo rapide est
     déjà signalé).
6. **`./acceptance_mca.sh status --json`** (`projet_etat` :854-885) : champ `plateforme` (`etat`, `depuis`, `fin_test_prevue`) ;
   `mca/recette/etat_format.py` l'affiche (et `test_recette_etat.py`).
7. **Autres réactivations de Renovate** (`grep -n 'suspend\\*":false' *.sh` : tout `suspend:false` passe par `renovate_reste_suspendu`) :
   - `renovate_lancer` (:696-703 ; `./acceptance_mca.sh renovate run`, entrée `recette-renovate-lancer` de la console) : **en Pause,
     refus** « plateforme en pause : ./platform_mca.sh production, ou lancez un test », code ≠ 0, rien modifié (solution par défaut,
     question au §4.8) ; en test ou en production : inchangé ;
   - `panne_renovate_off` (:303 ; aussi appelée par `fault off --all`, donc par chaque remise à zéro) : `panne_forget renovate` puis
     `renovate_reprendre` (Renovate laissé suspendu en Pause) ; message selon le cas.

### 4.5 Tests (L3b)
- **`test_recette_helpers.sh`** (faux `kc` qui journalise, `MCA_ETAT_FICHIER` temporaire) : `accelerer_on` depuis `etat=pause` →
  `lever`, `etat=test`, patch `"suspend":false` ; avec une retenue du kit → aucun `suspend:false` ; `accelerer_off` → `etat=pause`
  écrit **avant** `retenue_lever_tout`, `poser` **avant** le redémarrage, `"suspend":true` (adapter le contrôle de :118, qui attend
  aujourd'hui `suspend:false`) ; `accelerer_off` en `production` sans tempo → rien, état inchangé ; remise à zéro hors test : état
  inchangé ; remise à zéro sans projet en place → **un** rendu de place ; avec deux projets retirés → toujours **un** ; sous
  `MCA_SANS_TRIM=1` → aucun ; `quitter` = remise à zéro + Pause, `o/N` ; durée annoncée lue du fichier du Mac ; `renovate run` en
  Pause → refus, aucun appel `kc` qui modifie ; en test → comportement actuel ; `fault renovate off` en Pause → aucun `suspend:false` ;
  `./acceptance_mca.sh --help` affiche les lignes de `quitter` et de `--help`.
- **Nouveau `test_plateforme.sh`** (dans `SCRIPTS` et `CONTROLES` de `check_all.sh`, dernière ligne « RÉUSSISSENT ») : copie de
  `platform_mca.sh`, du vrai kit et du vrai Day-0 dans un dossier jetable, faux `kubectl`, `kiac`, `container`, `sudo`, `curl` en
  tête du `PATH` (`kc` est une fonction : on ne la remplace que par un faux `kubectl` ; `AGENTS.md` §5 : jamais le vrai cluster). Cas :
  `etat` sans cluster → lit le fichier du Mac, **aucun** appel qui démarre (faux `kiac`/`container` qui échouent si appelés) ; `etat`
  avec ConfigMap absente → `source: deduit`, **aucune écriture** (journal du faux `kubectl` sans `apply`/`create`/`patch`) ; `pause`
  → ordre `poser` → `suspend:true` → ConfigMap, rien lancé ; `pause` pendant un test → `accelerer_off` ; `production` → `lever` →
  ConfigMap → `suspend:false` → `create job` ; `production` pendant un test → refus, rien modifié ; erreur → message « commande
  plateforme interrompue ».
- **`test_day0_generation.sh`** (Day-0 chargé **seul**, sans le kit : prouve qu'aucune fonction du kit n'est appelée) : déduction —
  CronJob absent ou aucun projet validé → `pause` ; tempo rapide → `pause` + `PLATEFORME_QUITTER_TEST=1` ; retenue du kit → `pause` ;
  CronJob suspendu sans panne → `pause` ; suspendu avec panne `renovate` → `production` ; actif → `production` ;
  `plateforme_etat_initial` — `CLUSTER_CREATED=1` → `pause`/`installation` ; ConfigMap présente `production` en mode `install` → reste
  `production` ; ConfigMap absente → état déduit écrit et annoncé ; `render_renovate_cronjob` → `suspend: true` en `pause`, `false` en
  `production` avec projets validés ; bloc du tempo (faux `pace_mca.sh` qui journalise) → `on` avec
  `MCA_TEMPO_REAPPLICATION=1` si `etat=test`, `off` si test déduit ou état ≠ `test` ; `reconcile_activer_projets` → l'appel
  `platform-pause poser` vient **après** `activate_woodpecker_repo` et `validate_project_reference` ; `declare -f finalize` →
  `plateforme_reappliquer_pause` après la boucle de référence ; `validate_project_reference` en Pause → aucun `suspend:false`.
- **`vo_run`** (:230) : le faux `kc` renvoie aujourd'hui le JSON des Jobs à **toute** lecture : lui faire distinguer `get configmap
  mca-plateforme-etat` (état fourni par le test) de `get jobs`. Cas : Pause posée → avertissement « en pause » sans échec ; Pause
  posée et `old_previews` non vide → `PENDING`, aucun `FAILED` ; sans Pause, même `old_previews` → `FAILED` comme aujourd'hui ;
  `etat=test` → « EN TEST depuis … ».
- **Ordonnanceur** : test du contrôle d'empreinte de `.mca-etat.json` (§4.1) dans `test_lancer_controles.py`.

### 4.6 Preuve réelle (L3b, cluster de test)
1. Premier `./mca-init-day0-kiac_mca.sh --reconcile-projects` après L3b (ConfigMap absente) : état déduit annoncé (« production →
   reprise en production » si Renovate était actif), rien d'autre ne change ; `./platform_mca.sh status` d'accord.
2. `./platform_mca.sh pause` ; pendant **20 min** : aucun Job Renovate, aucune fusion, réparation ni scan (journal du contrôleur,
   `/api/state`). **Travail en attente réel** (déc. 27) : pousser un commit sur une branche de `demo-app` et ouvrir une PR : pipeline
   « blocked » dans Woodpecker pendant les 20 min, commentaire de Pause sur la PR ; `--verify` vert avec l'avertissement.
3. Toujours en Pause : `./acceptance_mca.sh project add demo-break` → le pipeline de référence passe, **puis** le dépôt est en
   `all_events` (API Woodpecker), CronJob toujours suspendu. Vérifier si `require_approval=all_events` retient aussi un pipeline manuel
   (`POST /repos/<id>/pipelines` sur `main` de `demo-break`, Woodpecker 3.17) et noter le résultat au journal (si oui : l'ordre ci-dessus
   est indispensable, le garder tel quel). Puis `CONFIRM_RECETTE=1 ./acceptance_mca.sh project remove demo-break`.
4. `./platform_mca.sh production` : un passage de Renovate part aussitôt, le pipeline de la PR est approuvé et part, aucune fausse
   alerte du témoin. Fermer la PR, supprimer la branche.
5. Test court : `./pace_mca.sh on` (`etat=test`, CronJob actif à la minute) puis `./acceptance_mca.sh quit`
   (`CONFIRM_RECETTE=1`) : durée annoncée, place rendue **une** fois, `etat` passe test → pause.
6. **Remettre l'état d'avant la preuve** (Production si c'était le cas) et tout noter au journal.

### 4.7 Documents (L3b)
`ALL_COMMANDS.md` (nouveau script et ses sous-commandes, `acceptance quit`, états, `MCA_ETAT_FICHIER`, `MCA_SANS_TRIM` ; §2.1 et
§2.2 : fin d'installation et finalisation en Pause ; §6.2 : `tempo off` = délais normaux **puis Pause**, CronJob suspendu, au lieu de
« retour exact aux valeurs d'exploitation » ; `renovate run` refusé en Pause), `MANUEL_ADMINISTRATEUR.md` (règles de gestion : quatre
états, production explicite, Pause = plus de correctifs, ce qui continue et ce qui ne part pas pendant la Pause ; Quick Start :
installation finie en Pause ; §9.1 tableau des scripts ; §9.3 variables), `MANUEL_DEVELOPPEUR.md` (en Pause, les pipelines attendent et
la PR le dit), `USER_ACCEPTANCE_TEST_PLAN.md` (:42 « remet exactement les valeurs d'origine » ; scénarios d'installation et de première
CI : la première PR de Renovate arrive après « Production » ou au premier test), `AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md`,
`AIDE_MEMOIRE_COMMANDES.md`, `readme_mca.md`, `README.md` (:80-84 : installation, `--finalize`, `--verify`, puis
`./platform_mca.sh production`), `CONSOLE_UAT_USER_FRIENDLY.md` (:131, :243 : fin de test = Pause, plus « délais normaux » seuls),
`AGENTS.md` §4 **dès L3** (nouveau script, fichier `.mca-etat.json`), `ARCHITECTURE_ET_DECISIONS.md` §3 (règles de gestion, liste du
§4.2 point 8) et §4.2 (D22 : « réalisé en partie »), en-têtes de `acceptance_mca.sh` (ligne `accelerer`) et de
`pace_mca.sh` (:6, « retour EXACT »), `CHOIX_A_REVOIR.md` (remise à zéro hors test sans changement d'état ; `renovate run`
refusé en Pause ; Pause qui absorbe une retenue restée posée ; PR averties = pipeline retenu ou tâche retenue).

### 4.8 Questions à l'utilisateur
**Tranché le 27/10 au soir (déc. 39) : option a, refuser.** `renovate_lancer` en Pause : message « plateforme en pause : passez en
Production, ou lancez un test », code 1, aucun appel qui modifie (test dans `test_recette_helpers.sh`). Texte d'origine de la question :
**`./acceptance_mca.sh renovate run` pendant la Pause** (aussi « recette-renovate-lancer » dans les commandes de la console).
*Situation* : aujourd'hui, la commande réactive Renovate pour de bon (`suspend:false`, `acceptance_mca.sh:700`) puis lance un passage ;
en Pause, elle relancerait Renovate toutes les 15 min, contre les décisions 16 et 27. La spécification ne dit pas ce qu'elle doit faire.
*Options* :
- **a. Refuser en Pause** (« plateforme en pause : Production, ou lancez un test ») : rien ne bouge ; pour un passage, il faut passer
  en Production ou lancer un test. Simple à revenir dessus.
- **b. Un seul passage, Renovate reste suspendu** : Renovate passe une fois et peut ouvrir des PR de sécurité ; leurs pipelines
  attendent (Pause), rien n'est construit ni déployé avant la Production. Utile pour regarder ce que Renovate proposerait sans
  remettre la plateforme en marche ; mais c'est un passage pendant une Pause qui en principe n'en fait aucun.
*Sans réponse* : a (posé par défaut dans ce plan, noté dans `CHOIX_A_REVOIR.md`). *Recommandation* : a, la plus fidèle à « en Pause,
plus aucun passage » ; b se rajoute en une ligne si le besoin apparaît.

### 4.9 Compléments venus de la vérification transverse (à appliquer avec L3b)
**L3 — §4.1 (Modèle d'état), à ajouter après la puce « Fichier d'état du Mac »** :
« Tout test qui charge ou lance un script du projet sur place exporte en tête `MCA_ETAT_FICHIER` vers son dossier jetable :
`test_recette_helpers.sh` (:7-13, `source ./acceptance_mca.sh`), `test_day0_generation.sh` (:14, `source` du Day-0),
`test_mac_hosts.sh`, puis `test_plateforme.sh` et les tests de la console qui lancent un script. Un contrôle (dans
`test_repo_hygiene.sh` ou en fin de `check_all.sh`) vérifie que le `.mca-etat.json` du dépôt n'est ni créé ni modifié (empreinte ou
absence, avant/après). »

**L3 — §4.4 « Tests », remplacer « `quitter` = remise à zéro + Pause, `o/N` » par** : « `quitter` = remise à zéro puis Pause (après
confirmation, `CONFIRM_RECETTE=1`) » ; **et ajouter** : « `test_confirmations_destruction.sh` : la question o/N de `acceptance quit`
(o → l'action démarre, faux `kubectl` appelé ; N ou autre → refus, rien d'appelé ; sans terminal ni `CONFIRM_RECETTE=1` → refus ;
avec `CONFIRM_RECETTE=1` → aucune question) ; `avec_terminal` (:56-72, ne répond aujourd'hui qu'à une invite contenant « tapez »)
répond aussi quand l'invite contient « [o/N] » ; le fichier copie aussi `platform_mca.sh` (:19). » **Et** : « Catalogue (§0
point 9) : entrées `plateforme-etat` (vert), `plateforme-pause`, `plateforme-production` (orange), `recette-quitter` (rouge) dans
`commandes.toml`, lignes d'index d'`ALL_COMMANDS.md` dans le même commit ; `confirmation_interne` et `saisie_possible` selon la règle
du §6 point 4 ; nouveau compte dans `test_vrai_index_35_lignes` ; `test_console_catalogue.py`, `test_console_confirmations.py`
(`MUTATIONS`) et `test_console_lancement.py` dans la liste des tests de L3. »

**L3 — §4.4 « Preuve réelle », ajouter** : « Fin d'installation en Pause : prouvée hors cluster par `test_day0_generation.sh`
(cas `CLUSTER_CREATED=1` : `etat=pause` dans la ConfigMap, CronJob suspendu, Pause posée, message final). La preuve réelle demande une
réinstallation (`./reset_mca.sh platform`), interdite à l'agent sans demande explicite : question 2 du §7. Tant qu'elle
n'est pas faite, le critère est noté « non prouvé en réel » au journal et T77 reste `EN COURS`. »

**L3 — §4.4 « Documents », ajouter** : « `AGENTS.md` §4 (« Où sont les choses » : ligne du nouveau script `platform_mca.sh` :
`etat`, `pause`, `production`), car le script arrive avec ce commit. »

**L3 — §4.4 « Tests », `test_plateforme.sh`** : il est **nouveau en L3** (le tableau du §1 le donnait en L4) : `SCRIPTS` et
`CONTROLES` de `check_all.sh` dès L3.

---

## 5. L4 — Arrêter, Arrêter et remettre à zéro, Démarrer (spécification §3, §4, §5 tableau des passages, §5.4 ; déc. 1-5, 12, 18, 23, 25, 26, 28, 30, 31)
**Deux commits, poussés l'un après l'autre** (chacun avec `./check_all.sh` vert juste avant, sa preuve réelle et ses documents) :
- **L4a — les trois gestes** (§5.1 à §5.5) : `./platform_mca.sh stop`, `stop-and-reset`, `start`, et leurs
  retouches (`etat`, `production`, `--destroy`, script de reprise). Cohérent seul : rien ne déclenche ces gestes, sauf la main de
  l'exploitant ; une commande lancée sur un cluster arrêté échoue comme aujourd'hui.
- **L4b — le démarrage annoncé** (§5.6) : toute commande **qui agit** démarre le cluster arrêté en l'annonçant ; les lectures, jamais.
  Il dépend de L4a (`start`).

### 5.1 Modèle d'état complété (à reporter aussi au §4.1)
- **ConfigMap `mca-plateforme-etat`**, clés ajoutées par L4 : `replicas` (JSON `{"ns/kind/nom": n}`), `selfheal` (JSON
  `{application: true|false}`), `arretee_par` (`Arrêter`), `arretee_depuis` (epoch), `test_coupe` (epoch d'un test coupé par une
  coupure ou d'une remise à zéro des tests ratée pendant Arrêter ; effacée par toute remise à zéro des tests réussie, donc aussi par
  « Quitter le test »). Écriture par `kc patch configmap … --type merge -p "$(jq -nc …)"`.
- **Fichier du Mac** (`${MCA_ETAT_FICHIER:-$SCRIPT_DIR/.mca-etat.json}`), champs ajoutés : `arretee` (bool), `par`, `quand`,
  `replicas` et `selfheal` (copies), `pause_posee` (bool), `test_coupe`, `duree_demarrage_s`, `memoire_rendue_go`, `place_rendue_go`,
  `place_non_rendue` (bool).
- **`etat --json`** expose en plus `arretee`, `services_arretes` (bool, §5.4), `test_coupe`, `duree_demarrage_s`, `memoire_rendue_go`
  (la console de L5 en tire ses panneaux : « un test a été coupé le … : Remettre les tests à zéro ? » tant que `test_coupe` existe ;
  la mémoire rendue citée d'après la dernière mesure).
- **Règle de décision** : l'état d'arrivée de Démarrer se lit **dans la ConfigMap** (source de vérité, spécification §5.4), jamais
  dans le seul fichier du Mac. Le fichier du Mac sert à afficher l'état quand le cluster ne répond pas : `arretee=true` (écrit par
  Arrêter, effacé par Démarrer) traduit le « fichier présent et plus récent que le dernier état du cluster » de la spécification §5.4,
  sans comparaison de dates (fragile : Arrêter écrit les deux à la même seconde).
- **Tout test** qui charge ou lance un script exporte `MCA_ETAT_FICHIER` vers son dossier jetable (jamais le vrai fichier du Mac).

### 5.2 `./platform_mca.sh stop` (L4a)
Chaque étape est annoncée par un `jalon` (la console les coche). `export MCA_DEMARRAGE_EN_COURS=1` dès le début (aucun
`need_cluster_ou_demarrer` de L4b ne doit redémarrer un cluster en cours d'arrêt ; exporté car la remise à zéro tourne dans un autre
processus).
0. **Cluster déjà arrêté ?** API sondée en 5 s (`kc get nodes --request-timeout=5s`). Pas de réponse **et** aucune VM du cluster en
   marche (`container list -q | grep "^kiac-$CLUSTER_NAME-"` vide ; moteur `container` arrêté = aucune) → « déjà arrêtée (depuis …,
   d'après le fichier du Mac) », code 0, rien d'autre (ni démarrage, ni écriture). Pas de réponse **mais** des VM en marche → refus,
   **Arrêter attend** (déc. 36) : il sonde l'API toutes les 10 s pendant au plus `PLATEFORME_ATTENTE_API_SECONDES` (180 s) en
   l'annonçant (« le cluster ne répond pas encore : j'attends qu'il réponde pour un arrêt propre (au plus 3 min) ») ; s'il répond,
   l'arrêt propre continue ; sinon code 1 : « le cluster ne répond pas : arrêt propre impossible. Pour éteindre quand même les
   machines sans arrêt propre : ./platform_mca.sh force-stop » (§5.7). Pas de contexte `$CTX` → « plateforme non installée », code 1.
1. **Test en cours, annoncé AVANT la confirmation** (déc. 12 ; spécification §3 étape 1 : « le panneau le dit ») : `etat=test` dans
   la ConfigMap, ou retenue posée (`retenue_cles` non vide), ou tempo rapide actif (`accel_active`) → « un test est en cours : il sera
   quitté (projets de démonstration retirés, demo-app à neuf, tempo normal ; environ N min, d'après `duree_remise_recette_s`), puis la
   plateforme sera arrêtée ». Puis la confirmation : `o/N` sur un terminal (invite terminée par `[o/N]`), `CONFIRM_PLATEFORME=1` sans
   terminal (passé par la console après son Oui/Non) ; sinon « refusé : rien n'a été fait », code 1.
2. **Mesures « avant »** : empreinte mémoire des VM = somme, sur les processus `com.apple.Virtualization.VirtualMachine`
   (`pgrep -f`), de la colonne `mem` de `top -l 1 -pid PID -stats mem` (suffixes K/M/G ; la mesure du Moniteur d'activité : 19,2 Go
   le 27/10, alors que la RSS de `ps` en donne 16,9 et ne compte pas la mémoire compressée) ; place libre du Mac `df -k
   /System/Volumes/Data`.
3. **Quitter le test** (si étape 1 positive) : la remise à zéro tourne **dans un processus séparé**, jamais dans un sous-shell testé
   par `||` ou `if` (bash y coupe `set -e`, et `remise_a_zero` compte sur lui pour s'arrêter au premier échec) :
   `if ! CONFIRM_RECETTE=1 MCA_SANS_TRIM=1 "${MCA_RECETTE_SCRIPT:-$SCRIPT_DIR/acceptance_mca.sh}" remise-a-zero; then warn
   "remise à zéro des tests incomplète : relancez Remettre à zéro → les tests après Démarrer"; TEST_COUPE=1; fi` (`MCA_SANS_TRIM`
   vient de L3 : la place est rendue une seule fois, à l'étape 6 ; si L3 ne l'a pas livrée, l'ajouter ici). L'arrêt **continue**
   (déc. 25 : « si on commande d'arrêter le système, tu arrêtes ») ; `TEST_COUPE=1` → `test_coupe` écrit à l'étape 7, pour que la
   console propose la remise à zéro à la prochaine ouverture. Raison : `platform_mca.sh` source le kit, dont `die` fait `exit`
   (`acceptance_mca.sh:47`) : un échec appelé dans le même processus tuerait l'arrêt.
4. **Travail automatique coupé sans attendre** (déc. 25) : CronJob `suspend:true` ; `renovate_arreter_passage` (L1) ; route
   `platform-pause poser` (fonction de L3, la même que `pause`). Refus de la route (502) → `warn`, l'arrêt continue, `pause_posee=false`
   au fichier du Mac (Démarrer repose la Pause, §5.3 étape 6). Puis ConfigMap `etat=pause`, `geste=Arrêter`, `depuis=now` (le
   contrôleur est en Pause : le noter dans le cluster évite qu'une coupure ultérieure ramène en Production, déc. 18 et 23).
5. **Arrêt propre des services avec données**, dans l'ordre de la spécification §3 étape 3 (relevé sur le cluster le 27/10) :
   `mca-system/deploy/mca-controller` ; `mca-ci/sts/woodpecker-mca-agent` et `woodpecker/sts/woodpecker-agent` ;
   `woodpecker/sts/woodpecker-server` ; `sonarqube/sts/sonarqube-sonarqube` ; `sonarqube/sts/sonarqube-postgresql` ;
   `forgejo/deploy/forgejo` (un Deployment). Avant le premier :
   - **réparation automatique d'Argo CD suspendue** sur l'union des quatre applications de la spécification (`sonarqube-app`,
     `sonarqube-resources`, `woodpecker-app`, `woodpecker-mca-agent`) et de toute application dont `status.resources` porte un des
     objets ci-dessus (`kc -n argocd get application -o json`) ; aujourd'hui `sonarqube-resources` et `woodpecker-resources` ne portent
     aucun objet arrêté (sans effet, sans danger) ; `prod-demo-app` n'est pas touchée (la production reste servie jusqu'à l'arrêt des
     VM). Valeur mémorisée dans la clé `selfheal` (ConfigMap **et** fichier du Mac), **jamais** dans `mca-recette-pannes` (elle y
     écraserait la panne simulée « sonar », `acceptance_mca.sh:273-287`) ;
   - pour chaque objet : nombre d'instances mémorisé dans `replicas` **avant** le `scale --replicas=0`, puis attente qu'aucun pod de
     l'objet (sélecteur de l'objet) n'existe plus, bornée par `PLATEFORME_ATTENTE_ARRET_SECONDES` (120 s par défaut ; au-delà `warn`
     et on continue).
   - **Une valeur déjà mémorisée n'est jamais remplacée** (objet déjà à 0, application déjà à `selfHeal=false` : la valeur du premier
     arrêt reste). Ainsi `stop` se relance sans perte après un arrêt inachevé (sinon il mémoriserait 0 et `false`, et Démarrer
     « rétablirait » 0 et `false`).
6. **Place rendue au Mac** (déc. 5, 30) : `if ! trim_nodes; then PLACE_NON_RENDUE=1; fi` (appel en condition : `trim_nodes` rend 1
   en cas d'échec, `mca-init-day0-kiac_mca.sh:639-658`, et son `kc get nodes` non protégé déclencherait sinon le trap ERR).
   `stop` ne finit **pas** par le test `ST_FAILED` du Day-0 (`:2690-2691`) : l'entrée `failed` ajoutée par `trim_nodes` ne change
   pas son code.
7. **État noté** : ConfigMap `arretee_par=Arrêter`, `arretee_depuis=now` (et `test_coupe` si `TEST_COUPE=1`) ; fichier du Mac
   `arretee=true`, `par="Arrêter"`, `quand`, copies de `replicas`/`selfheal`, `pause_posee`, `etat=pause`.
8. **Arrêt des VM, l'une juste après l'autre**, worker d'abord : noms relevés par `kc get nodes --no-headers -o
   custom-columns=NAME:.metadata.name | sort -r` (comme `setup_node_registry`, Day-0 :976-979), `kiac stop node <nœud> --name
   "$CLUSTER_NAME" || warn …`. Ensuite, si `container list -q` montre encore une VM du cluster → code 1, « arrêt inachevé : VM … encore
   en marche ; relancez Arrêter » (`etat` affichera « SERVICES ARRÊTÉS », §5.4). Les services Apple `container` restent. **L'IA locale
   n'est pas touchée** (déc. 26).
9. **Message final et code** : mémoire rendue (avant − après, même mesure qu'à l'étape 2) et place rendue (`df -k` avant/après),
   écrites au fichier du Mac (`memoire_rendue_go`, `place_rendue_go`) ; si `PLACE_NON_RENDUE=1` : « place non rendue :
   ./mca-init-day0-kiac_mca.sh --trim-nodes au prochain démarrage » (`place_non_rendue=true`) ; avertissements des étapes 3 et 4
   rappelés ; « ./platform_mca.sh start pour reprendre ». Code 0 dès que les VM sont arrêtées, quels que soient les
   avertissements.

`./platform_mca.sh stop-and-reset` (déc. 28) : mêmes étapes, l'étape 3 étant jouée **toujours** (test en cours ou
non) ; l'annonce d'avant la confirmation dit la remise à zéro et sa durée ; **une seule** confirmation `o/N` (déc. 29).

### 5.3 `./platform_mca.sh start [--for-test|--for-pause]` (L4a)
`export MCA_DEMARRAGE_EN_COURS=1` au début (garde contre la récursion : `accelerer_off`, appelé à l'étape 6, passera par
`need_cluster_ou_demarrer` en L4b).
1. **Cluster existant ?** Contexte `$CTX` présent, puis (moteur démarré par `container system status || container system start`)
   `kiac get clusters` qui le connaît (même test que `ensure_cluster`, Day-0 :438). Sinon « aucun cluster : installer d'abord
   (./mca-init-day0-kiac_mca.sh) », code 1 (spécification §4 étape 7).
2. **Déjà démarrée ?** Seulement si les quatre conditions sont réunies : l'API répond en 5 s ; le fichier du Mac ne dit pas
   `arretee=true` ; la ConfigMap n'a ni `replicas`, ni `selfheal`, ni `arretee_par` ; tous les nœuds sont `Ready`. Alors « déjà
   démarrée (état …) », puis **seulement** le contrôle go/no-go de l'étape 7, dont le verdict fait le code. Sinon toutes les étapes
   (après un arrêt inachevé, l'API répond alors que les services sont à 0 : il faut les remettre).
3. **Annonce** : « Démarrage : environ N min (dernière fois : M min S s) », N lu de `duree_demarrage_s` ; la première fois « 5 à 8 min ».
4. **Reprise des VM** : `"${MCA_REPRISE_SCRIPT:-$SCRIPT_DIR/resume-and-update-kiac-ips.sh}"` lancé avec
   `MCA_REPRISE_SANS_VERIF_FORGEJO=1` (moteur `container`, `kiac resume cluster`, contexte, passerelle, `/etc/hosts` avec le mot de
   passe du Mac **seulement si l'adresse a changé**, déc. 4). Le script de reprise est complété, sans changer son rôle pour
   l'après-redémarrage du Mac :
   - `kiac resume cluster` (:16) devient tolérant : `|| echo "  ⚠ kiac resume a retourné une erreur (cluster déjà démarré ?)"`, comme
     `ensure_cluster` (Day-0 :454) ; sinon, sous `set -e`, des VM encore en marche (arrêt inachevé) arrêteraient le script ;
   - avec `MCA_REPRISE_SANS_VERIF_FORGEJO=1`, l'étape 4 saute le `curl` de Forgejo (:54) : après un Arrêter, Forgejo est encore à 0
     et le script afficherait un faux « HTTP 503 / injoignable » ; le contrôle se fait au go/no-go ;
   - lancé seul, il garde son contrôle et finit, si le fichier du Mac dit `arretee=true`, par « VM reprises ; services et état : lancez
     ./platform_mca.sh start ».
5. **Services remis en route**, dans l'ordre inverse de l'arrêt (Forgejo, PostgreSQL de SonarQube, SonarQube, serveur Woodpecker,
   agents, contrôleur), avec les nombres mémorisés (ConfigMap, à défaut la copie du fichier du Mac) ; puis `selfHeal` rétabli sur
   **exactement** les applications mémorisées ; attente qu'ils soient prêts (`rollout status`, SonarQube 2 à 3 min), bornée par
   `PLATEFORME_ATTENTE_PRETS_SECONDES` (600 s par défaut) ; pod de StatefulSet jamais prêt → supprimé une fois (`AGENTS.md` §5) ; pod
   resté `Terminating` plus de 60 s après que son nœud est `Ready` → `kc -n NS delete pod P --grace-period=0 --force`, `warn`, cité au
   message final (un `delete` simple ne fait qu'attendre : le pod a déjà son `deletionTimestamp`). Ensuite seulement, `replicas` et
   `selfheal` effacés de la ConfigMap et du fichier du Mac. Après une coupure, rien n'est mémorisé : seulement attendre.
6. **État d'arrivée** (déc. 18, 23 ; spécification §4 étape 4), lu dans la ConfigMap :
   - `--for-test` (Démarrer lancé par un test, L4b) : **aucun** état d'arrivée appliqué (ni `production`, ni `accelerer_off`) :
     `accelerer_on` pose ensuite le Test (Pause levée, `etat=test`), avec un seul redémarrage du contrôleur ;
   - `arretee_par=Arrêter`, ou `--for-pause` (geste `pause` sur un cluster arrêté, L4b) → **Pause** ;
   - sinon (coupure) : `etat=production` → **Production** (`production` du §4.3) avec « elle était en production avant la coupure
     du … : reprise en production » ; `etat=test` → **Pause** par `accelerer_off` (tempo normal, retenues levées), **projets de test
     laissés**, `test_coupe=now` (ConfigMap et fichier du Mac), « un test a été coupé le … : Remettre les tests à zéro ? » ;
     `etat=pause` → **Pause**. (`--for-pause` sur une coupure en test : même traitement que `etat=test`.)
   - **Toute arrivée en Pause applique la Pause complète**, sans la supposer posée (la route a pu refuser à l'étape 4 d'Arrêter) :
     `accelerer_off` si le tempo rapide est encore actif, CronJob `suspend:true`, route `poser` (idempotente) ; `pause_posee=true`.
   - **Dans tous les cas** : ConfigMap `depuis=now`, `geste=Démarrer` (et `etat` s'il n'a pas été écrit par le geste appliqué),
     `arretee_par` et `arretee_depuis` effacés ; fichier du Mac `arretee=false`, `par` et `quand` effacés, copie de l'état. (Sans cet
     effacement, après Arrêter → Démarrer → Production, une coupure ramènerait en Pause au lieu de Production.)
7. **Contrôle go/no-go** : nœuds `Ready` ; Forgejo par `curl -m 15 …/api/healthz` (fonction `curl` du Day-0, qui passe par l'adresse
   de la passerelle ; jamais `-m 5`, mDNS) ; applications Argo CD `Synced`/`Healthy` ; `/healthz` du contrôleur (`paused` conforme à
   l'état d'arrivée) ; **`/etc/hosts`** : `gateway_ip` puis `mac_hosts_ok "$TRAEFIK_LB_IP"` → no-go « /etc/hosts en retard :
   ./mca-init-day0-kiac_mca.sh --update-hosts » (pas `verify_mac_hosts`, qui rend toujours 0, `:869-877`) ; aucun pod
   `Terminating`. IA locale qui ne répond pas → avertissement « IA locale arrêtée : lancez oMLX ; les réparations attendront »
   (jamais un no-go). Durée écrite (`duree_demarrage_s`). Verdict « GO » (code 0) ou « NO-GO : … » (code 1, liste des points).

### 5.4 Autres retouches de L4a
- **`etat`** (L3) affiche aussi : API muette + `arretee=true` → « ARRÊTÉE depuis … (par Arrêter) » ; API muette sans `arretee=true`
  → « arrêtée (Mac redémarré ?) — dernier état connu : … » ; API qui répond + (`arretee=true`, ou `replicas`/`arretee_par` dans la
  ConfigMap) → « SERVICES ARRÊTÉS (arrêt ou démarrage inachevé) : ./platform_mca.sh start » (`services_arretes=true`) ; pas de
  contexte `$CTX` → « plateforme non installée » (jamais le fichier du Mac, qui peut être périmé). `etat` ne démarre jamais rien.
- **`production`** (L3) ne lance son passage de Renovate que si `renovate_jobs_actifs` est vide ; sinon « un passage de Renovate est
  déjà en cours (NOM) : il tient lieu de premier passage » (après une coupure, le CronJob, jamais suspendu et sans
  `startingDeadlineSeconds`, relance de lui-même le passage manqué au redémarrage, Day-0 :1679 ; deux passages sur la même PVC
  `renovate-cache-w1` sont à éviter).
- **`--destroy`** (Day-0 :2527) efface aussi le fichier d'état : `rm -f "${MCA_ETAT_FICHIER:-$SCRIPT_DIR/.mca-etat.json}"`, à
  côté de `woodpecker-token.txt`.
- **`remise_a_zero`** (`acceptance_mca.sh:654`) efface `test_coupe` (ConfigMap et fichier du Mac) quand elle réussit.
- **`platform_mca.sh`** honore `PLATEFORME_SOURCE_ONLY=1` (même garde que `acceptance_mca.sh:890`) pour que les tests
  redéfinissent `trim_nodes` ou `remise_a_zero` au besoin.
- **Catalogue de la console** (règle du §0) : `plateforme-demarrer` (orange), `plateforme-arreter`, `plateforme-arreter-remettre-a-zero`
  (rouge, `confirmation_interne`) entrent dans `mca/console/commandes.toml` **et** l'index d'`ALL_COMMANDS.md` dans ce commit ;
  `test_console_catalogue.py` (nombre de lignes de l'index, ensemble des `confirmation_interne`) et `test_console_confirmations.py`
  (entrée `MUTATIONS` pour la question `o/N` de `platform_mca.sh`, identifiants attendus) mis à jour. L5 ne fait que brancher
  les panneaux.

### 5.5 L4a : tests, preuve réelle, documents
**Tests** — nouveau `test_plateforme.sh` (dans `SCRIPTS` et `CONTROLES` de `check_all.sh`, dernière ligne « RÉUSSISSENT ») : copie
de `platform_mca.sh`, du vrai kit, du vrai Day-0 et du vrai script de reprise dans un dossier jetable ; faux `kubectl`, `kiac`,
`container`, `sudo`, `curl`, `top`, `pgrep` en tête du `PATH` (`AGENTS.md` §5) ; le faux `kubectl` **renvoie des valeurs** selon ses
arguments (noms des nœuds, IP de la passerelle — sans quoi le script de reprise boucle 30 × 2 s —, nombres d'instances, `selfHeal`,
`status.resources`, ConfigMap d'état, Job Renovate actif ou non, pod `Terminating`) et sait échouer sur `debug` (trim) ou sur tout
appel (API muette) ; `PLATEFORME_ATTENTE_*_SECONDES=1` ; `MCA_ETAT_FICHIER`, `MCA_MAC_HOSTS_FILE` temporaires ;
`MCA_DAY0_SCRIPT` et `MCA_REPRISE_SCRIPT` sur des doublures qui journalisent. Cas :
- `stop` : ordre exact (suspend → delete job → `platform-pause poser` → `etat=pause` → selfHeal off → scale 0 dans l'ordre → trim
  → `arretee_par` → kiac stop worker puis control-plane) ; `replicas`/`selfheal` mémorisés dans la ConfigMap et le fichier du Mac ;
  **lancé deux fois** (le faux `kubectl` rend 0 instance et `selfHeal=false` au second passage) puis `start` → nombres d'origine et
  `selfHeal=true` rétablis ; trim en échec → `kiac stop` appelé pour chaque nœud, code 0, message « place non rendue » ; remise à zéro
  en échec (doublure de kit qui sort en 1) → l'arrêt va jusqu'à `kiac stop`, `test_coupe` écrit ; route en 502 → arrêt complet,
  `pause_posee=false` ; test en cours → annonce avant la question ; cluster déjà arrêté (API muette, aucune VM) → « déjà arrêtée »,
  code 0, aucun `kiac`, fichier du Mac inchangé ; API muette avec VM en marche → refus, code 1 ; `kiac stop` en échec → code 1 ;
- `stop-and-reset` : remise à zéro jouée sans test en cours, une seule confirmation ;
- `start` : sans cluster → « aucun cluster : installer d'abord », code 1 ; déjà démarrée → seul le go/no-go ; script de reprise
  appelé avec `MCA_REPRISE_SANS_VERIF_FORGEJO=1` ; services dans l'ordre inverse puis selfHeal, clés effacées ; arrivées : après
  Arrêter → Pause (Pause complète rejouée, `poser` appelé) ; coupure en production → Production (message) ; coupure en test → Pause,
  `accelerer_off`, `test_coupe`, projets laissés ; coupure en pause → Pause ; `--for-test` → ni `create job renovate-production`, ni
  `accelerer_off` ; `--for-pause` après une coupure en production → Pause, aucun `create job` ; **Arrêter → Démarrer → Production →
  coupure simulée (VM arrêtées sans Arrêter) → Démarrer → Production** ; `production` avec un Job Renovate actif → aucun `create job` ;
  arrêt inachevé (faux `kiac stop` en échec, API qui répond) → `start` remet les services ; pod `Terminating` → suppression forcée
  journalisée après le contrôle des nœuds ; `/etc/hosts` temporaire avec une autre adresse → NO-GO, code 1 ; IA locale muette →
  avertissement seulement ; `duree_demarrage_s` écrit ; coupure en test → un seul appel au script de reprise (pas de récursion) ;
- `etat` : « ARRÊTÉE », « arrêtée (Mac redémarré ?) », « SERVICES ARRÊTÉS », « plateforme non installée », sans aucun appel à
  `kiac`/`container start` ;
- script de reprise (vrai script, faux outils) : `kiac resume` en échec → le script continue ; `MCA_REPRISE_SANS_VERIF_FORGEJO=1`
  → aucun `curl`.

`test_confirmations_destruction.sh` : copie aussi `platform_mca.sh` ; `avec_terminal` répond aussi à une invite qui contient
« [o/N] » ; `stop` et `stop-and-reset` : `o` → l'action démarre, `N` ou autre → refus sans aucun appel, sans terminal
ni variable → refus, `CONFIRM_PLATEFORME=1` → aucune question ; `--destroy` confirmé → le fichier d'état n'existe plus.
Tests de la console cités au §5.4. Tests du contrôleur existants qui couvrent la reprise du travail coupé (à relire, pas à modifier) :
`RepairLoopTests` (réparation terminée sans rapport relancée), classement 137/143 en panne technique (`mca_core.classify_failure`).

**Preuve réelle** (cluster de test ; prévenir l'utilisateur : mot de passe du Mac si l'adresse change, pod privilégié du rendu de
place). **Avant** : `df -h /System/Volumes/Data` ≥ 100 Go libres et santé du cluster (`PLAN_AND_REVIEW.md` §3.1).
- **Trois cycles `stop` → `start` de suite.** Après chaque `start` : `./platform_mca.sh status` = « EN PAUSE » et
  `/healthz` `paused=true` (déc. 18) ; **puis `./platform_mca.sh production`** ; puis `--verify` vert et une mise à jour qui va
  jusqu'en production (projet de recette, puis retrait). Constater aussi : base de failles gardée présente, tâches du contrôleur
  intactes, liste des pipelines Woodpecker lisible, aucun pod `Terminating`, `selfHeal=true` sur les quatre applications de la
  spécification (et sur toute autre mémorisée).
- Un des trois cycles lancé **pendant** un passage de Renovate, un pipeline ou une réparation : constater la reprise **après le geste
  `production`** (rien ne repart en Pause).
- **Coupure simulée en Production** (`kiac stop node` des deux nœuds, worker d'abord, sans Arrêter) → `start` → Production, avec
  le message ; aucun double passage de Renovate.
- Un `stop-and-reset` suivi d'un `start` : `./acceptance_mca.sh status` sans reste de test, état Pause.
- Noter pour chaque cycle : durée, adresse avant/après, mémoire rendue (empreinte `top` **et** RSS `ps`, pour comparer au chiffre
  de la spécification), place rendue (`df`). **Remettre la plateforme dans son état d'avant les essais** et le noter au journal.

**Documents** : `ALL_COMMANDS.md` (§3 reprise : `start` devient la commande de reprise, le script de reprise une étape ; nouvelles
commandes ; `CONFIRM_PLATEFORME` ; index), `MANUEL_ADMINISTRATEUR.md` (règles de gestion : Arrêter/Démarrer, état d'arrivée ; §5 et
§5.1 reprise par `start` ; place disque ; §9.1 scripts ; §9.3 variables `CONFIRM_PLATEFORME`, `MCA_ETAT_FICHIER`),
`MANUEL_DEVELOPPEUR.md` (plateforme arrêtée : Forgejo, la CI et les préproductions injoignables jusqu'à Démarrer),
`AIDE_MEMOIRE_COMMANDES.md`, `USER_ACCEPTANCE_TEST_PLAN.md` (scénario de reprise après redémarrage du Mac, :848-854 : `start` ;
démarrage avant une campagne), `AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md` (`start`/`stop` dans les commandes de l'agent),
`ARCHITECTURE_ET_DECISIONS.md` (inventaire des scripts, :97), `CLI_PLAN_REALISATION.md` (commande de reprise), `AGENTS.md` §4 (ligne
de `platform_mca.sh` complétée) et §5 (pièges : arrêt des VM, `kiac resume` tolérant, `Terminating` forcé), `readme_mca.md`,
`CHOIX_A_REVOIR.md` (section T77 : arrêt poursuivi malgré une remise à zéro ou une Pause en échec, déc. 25 ; applications Argo CD
prises comme union ; mémoire mesurée par `top` et non `ps` ; décision sur la ConfigMap plutôt que par comparaison de dates ;
`--for-pause` ; réponse par défaut à la question n° 1 tant qu'elle n'est pas tranchée).

### 5.6 L4b — Démarrage annoncé (déc. 3, 31)
**À faire**
1. **`plateforme_assurer_demarree "raison" [--for-test|--for-pause] [--tolerant]`**, définie dans le Day-0 (partie des fonctions,
   avant la garde `MCA_SOURCE_ONLY`), donc disponible dans le Day-0, le kit et `platform_mca.sh` :
   - `MCA_DEMARRAGE_EN_COURS=1` → rend 0 sans rien faire ;
   - pas de contexte `$CTX` → `--tolerant` : rend 0 (installation neuve) ; sinon `die "aucun cluster : installer d'abord
     (./mca-init-day0-kiac_mca.sh)"` ;
   - même règle « déjà démarrée » que `start` (§5.3 étape 2 : API en 5 s, pas d'`arretee=true`, ni `replicas`/`selfheal`/
     `arretee_par`, nœuds `Ready`) → rend 0 ;
   - sinon : « cluster arrêté : je le démarre (environ N min) — pour : raison », puis `"${MCA_PLATEFORME_SCRIPT:-$SCRIPT_DIR/
     platform_mca.sh}" start [--for-test|--for-pause]` en **processus séparé** ; échec → `die "démarrage impossible : la
     commande « raison » n'a pas été lancée"` (avec `--tolerant` : `warn` et on continue).
   - Nouvelle sous-commande `./platform_mca.sh ensure-started "raison"`, qui l'enveloppe (pour les scripts qui ne sourcent pas
     le Day-0).
2. **Kit (`acceptance_mca.sh`)** : `need_cluster` (:361) **ne démarre jamais** ; il gagne, après `has_context`, une sonde de l'API en
   5 s → `die "plateforme arrêtée : ./platform_mca.sh start"` (sans elle, `gateway_ip` attendrait le délai de connexion
   TCP). Nouvelle `need_cluster_ou_demarrer [--for-test|--for-pause]` = `plateforme_assurer_demarree "acceptance_mca.sh …" "$@"`
   puis `need_cluster`, appelée **à la place** de `need_cluster` (donc après les confirmations, qui la précèdent déjà) dans les
   fonctions qui agissent : `accelerer_on` (:169, avec `--for-test`), `accelerer_off` (:191), `projet_ajouter` (:387),
   `projet_retirer` (:508), `remise_a_zero` (:659, et par elle `quitter`), `renovate_lancer` (:697), `panne` pour `on`, `off` et
   `off --tout` (son `need_cluster` de :340 passe **après** le tri de l'action ; `fault status` garde `need_cluster`), `retenue` hors
   `etat` (:761). **Gardent `need_cluster`** (répondent « plateforme arrêtée », ne démarrent rien) : `accelerer_etat` (:212, donc
   `./pace_mca.sh status` et `./pace_mca.sh` sans argument), `fault status`, `retenue NOM etat`, `projet_etat` (:858,
   `./acceptance_mca.sh status [--json]`) et, en L5, `fin-programmee` (qui doit appeler `need_cluster` **avant** `accelerer_off` : sur
   un cluster arrêté, rien à faire). Choix écarté : un argument « lecture » à `need_cluster` qui démarrerait par défaut (une lecture
   ajoutée plus tard sans l'argument démarrerait le cluster ; ici l'oubli ne fait qu'un message « plateforme arrêtée »).
   `pace_mca.sh` n'est **pas** modifié (`on`/`off` passent par `accelerer_on`/`accelerer_off`).
3. **Day-0** : un seul appel juste avant `case "$MODE"` (:2553), après `validate_inputs`/`normalize_context` : mode `install` →
   `plateforme_assurer_demarree "installation ou mise à jour" --tolerant`, **sauf** `RECREATE_CLUSTER=1` (inutile de démarrer un
   cluster qu'on va supprimer) ; `finalize`, `resume`, `reconcile` (`--reconcile-projects`, `--add-project`), `renovate-preflight`,
   `reload`, `trim`, `verify` → `plateforme_assurer_demarree "--<mode>"`. `hosts` et `destroy` sortent avant (:2500-2550) : ils ne
   démarrent jamais (le script de reprise appelle `--update-hosts` : pas de récursion). Mettre la décision mode → appel dans une petite
   fonction (`plateforme_assurer_pour_mode MODE`) pour la tester en sourçant le Day-0. Raison pour `install` : sinon
   `ensure_cluster` (:454) relance les VM par `kiac resume` sans remettre les services mémorisés ni l'état d'arrivée, et le fichier du
   Mac resterait à `arretee=true` ; un no-go n'y est qu'un avertissement (l'installation peut justement réparer).
4. **`platform_mca.sh pause` et `production`** sur un cluster arrêté (tableau des passages : « Démarrer puis Production »,
   « Démarrer » pour la Pause) : `plateforme_assurer_demarree "pause" --for-pause` / `"production"`, puis leur geste. **`etat` et
   `stop` ne démarrent jamais** (§5.2 étape 0).
5. **`dump.sh` et `restore.sh`** ne sourcent pas le Day-0 (ils ont leurs `kc`/`die`, sans `set -E` ; le sourcer chargerait
   `mca.secrets.env` et poserait des traps qui écraseraient celui de `restore.sh`). Ils lancent `"${MCA_PLATEFORME_SCRIPT:-
   $SCRIPT_DIR/platform_mca.sh}" ensure-started "sauvegarde de Forgejo"` (ou « restauration de Forgejo ») ; échec → `die` avec
   la raison. `dump.sh` : après le traitement des options (:13-16), avant la recherche du pod. `restore.sh` : après l'étape 1
   (vérifications sur le Mac, :35-46), avant l'étape 2 (aperçu, qui interroge Forgejo) ; il exporte ensuite `MCA_PLATEFORME_ASSUREE=1`,
   que `dump.sh` honore (pas de second appel lors de la sauvegarde de sécurité de l'étape 3, :105).

**Tests**
- `test_recette_helpers.sh` (`MCA_PLATEFORME_SCRIPT` sur une doublure qui journalise, `MCA_ETAT_FICHIER` temporaire) : sur un
  cluster arrêté (faux `kubectl` muet), `fast status`, `fault status`, `retenue NOM etat`, `etat --json` → message « plateforme
  arrêtée », **aucun** appel à la doublure ni à `kiac`/`container` ; `fast on` → doublure appelée avec `start --for-test` ;
  `remise-a-zero`, `project add`, `renovate run`, `fault sonar on` → doublure appelée, après la confirmation quand il y en a une ;
  `MCA_DEMARRAGE_EN_COURS=1` → aucun appel.
- `test_day0_generation.sh` (Day-0 sourcé) : `plateforme_assurer_demarree` — garde `EN_COURS` ; sans contexte → `die` / rien avec
  `--tolerant` ; joignable et sans arrêt noté → rien ; `arretee=true` → annonce puis `start` ; échec de `start` → `die` / `warn`
  avec `--tolerant` ; `plateforme_assurer_pour_mode` : `install` + `RECREATE_CLUSTER=1` → aucun appel, `install` → `--tolerant`,
  chacun des autres modes → appel, `hosts`/`destroy` → jamais.
- `test_plateforme.sh` : `pause` et `production` sur un cluster arrêté → `start` puis le geste (`--for-pause` pour `pause`) ;
  `stop` et `etat` sur un cluster arrêté → aucun démarrage ; `ensure-started` → mêmes cas.
- `test_backup_restore.sh` (copie aussi une doublure de `platform_mca.sh`, `MCA_PLATEFORME_SCRIPT`) : `dump.sh` → doublure
  appelée **avant** tout `kubectl` ; `restore.sh` refusé à l'étape 1 → doublure **jamais** appelée ; `restore.sh` → un seul appel
  (pas de second par le `dump.sh` interne). `test_confirmations_destruction.sh` relancé (son faux `kubectl` répond 0 : le cluster y
  paraît démarré), adapté dans le même commit s'il échoue.

**Preuve réelle** (cluster de test, après un `stop`) : `./platform_mca.sh status`, `./acceptance_mca.sh status`,
`./pace_mca.sh status` → « arrêtée », VM toujours arrêtées (`container list`) ; puis `./mca-init-day0-kiac_mca.sh --verify`
→ « cluster arrêté : je le démarre (environ N min) », Démarrer, puis le contrôle ; nouvel `stop`, puis `./dump.sh
/tmp/mca-preuve-L4b.zip` (**jamais** `forgejo-dump.zip`) → démarrage annoncé puis sauvegarde (fichier `/tmp` supprimé ensuite) ;
nouvel `stop`, puis `./platform_mca.sh production` → Démarrer puis Production. Remettre l'état d'avant, noter au journal.

**Documents** : `ALL_COMMANDS.md` (démarrage annoncé dans chaque commande concernée, lectures qui ne démarrent pas, `dump.sh`/
`restore.sh`), `MANUEL_ADMINISTRATEUR.md` (règle « une commande qui agit démarre le cluster », §5.8 sauvegarde/restauration),
`AIDE_MEMOIRE_COMMANDES.md`, `AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md`, `CHOIX_A_REVOIR.md` (`need_cluster` qui ne démarre jamais
par défaut ; installation qui démarre un cluster arrêté avec un no-go seulement signalé).

**Variantes écartées** (relectures du 27/10) : un argument « lecture » de `need_cluster` démarrant par défaut (remplacé par
`need_cluster_ou_demarrer`, plus sûr) ; une comparaison de dates entre fichier du Mac et ConfigMap (fragile, la ConfigMap décide) ;
Arrêter qui garderait `etat` inchangé dans la ConfigMap (la Pause est réellement posée à l'étape 4 ; écrire `etat=pause` garde Démarrer
juste même si `arretee_par` se perd) ; un code de sortie dédié à « plateforme arrêtée » (aucun appelant ne s'en sert) ; une
sous-coquille `( … ) || warn` pour la remise à zéro (coupe `set -e` à l'intérieur).

### 5.7 Décision 36 : Arrêter attend, « force-stop » n'attend pas (L4a)
*« fais arrêter qui attend et kill qui n'attend pas »* (27/10). Lecture retenue (à signaler à l'utilisateur dans le compte rendu de L4a) :
- `stop` : l'arrêt propre décrit au §5.2, qui attend que le cluster réponde (étape 0) puis attend chaque étape.
- **Nouveau `./platform_mca.sh force-stop`** (« kill ») : n'attend rien. Confirmation `o/N` (sans terminal :
  `CONFIRM_PLATEFORME=1`), avec l'avertissement « les services qui gardent des données (Forgejo, CI, SonarQube) seront coupés sans arrêt
  propre, comme une coupure de courant ». Puis, sans aucun appel au cluster : `kiac stop node` de chaque nœud (worker d'abord, noms
  relevés par `container list`), fichier du Mac `arretee=true, par="force-stop", quand=…`. Pas de remise à zéro, pas de Pause posée
  (le contrôleur est injoignable), pas de rendu de place (il passe par le cluster) : le message final le dit (« place non rendue :
  elle le sera au prochain Arrêter »).
- **Démarrer après `force-stop`** : comme après Arrêter, la plateforme arrive en **Pause** (geste volontaire, déc. 18) ; la Pause du
  contrôleur, qui n'a pas pu être posée à l'arrêt, est posée au démarrage avant le contrôle go/no-go. Un test en cours au moment du
  forçage est traité comme une coupure en test (§5.3 étape 5).
- Catalogue (§0 point 9) : `plateforme-forcer-arret` (rouge), index d'`ALL_COMMANDS.md`, `test_confirmations_destruction.sh`.
  Console (L5) : le panneau Arrêter, quand le cluster ne répond pas, propose « Forcer l'arrêt » avec le même avertissement.
- Tests (`test_plateforme.sh`) : `stop` sur API muette puis qui répond → arrêt propre ; API muette jusqu'au délai → code 1 et
  message `force-stop` ; `force-stop` → aucun appel `kubectl`, `kiac stop node` worker puis control-plane, fichier du Mac écrit ;
  `start` après `force-stop` → Pause posée.

### 5.8 Compléments venus de la vérification transverse
**L4 — §5.4 Tests, remplacer « refus sans terminal ni `CONFIRM_PLATEFORME=1` » par** : « les confirmations au clavier d'`stop` et
d'`stop-and-reset` (o, N, sans terminal, `CONFIRM_PLATEFORME=1`) sont testées dans `test_confirmations_destruction.sh`
(§0 point 10) ; `test_plateforme.sh` ne teste que l'enchaînement après confirmation. » **Et ajouter** : « Catalogue (§0 point 9) :
`plateforme-demarrer` (orange), `plateforme-arreter`, `plateforme-arreter-remettre-a-zero` (rouge) dans `commandes.toml` et l'index
d'`ALL_COMMANDS.md`, même commit ; compte de l'index, `confirmation_interne`, `MUTATIONS` (`./platform_mca.sh`) mis à jour. »

**L4 — §5.5 Preuve réelle, ajouter** : « Après chaque `start` (cycle après un Arrêter) : constater `./platform_mca.sh status` =
« EN PAUSE » et `/healthz` `paused=true` (Démarrer → Pause, déc. 18), et le noter au journal. »

**L4 — §5.5 « Documents », ajouter** : « `USER_ACCEPTANCE_TEST_PLAN.md` (démarrage avant une campagne) ;
`AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md` (`start` / `stop` dans les commandes de l'agent). »

---

## 6. L5 — Console (spécification §2, §4 étapes 6-7, §5, §5.1, §5.3 ; déc. 3, 4, 7, 9-15, 19, 20, 24, 29-31, 33)
Lire d'abord `CLI_PLAN_REALISATION.md` §3.1-3.2, §4.7, §4.8, §5.1-5.3 et `mca/console/API_TEXTUAL.md` ; les mettre à jour dans le
commit du sous-lot qui les rend faux. **L5 est découpé en six sous-lots** (§6.3 à §6.8) : chacun est un commit cohérent seul, précédé
de `./check_all.sh` vert, poussé aussitôt. Ordre : L5.1 → L5.2 → L5.3 → L5.4 → L5.5 → L5.6 (L5.2 et L5.3 sont indépendants de L5.1).

### 6.1 Prérequis venus de L3 et L4 (à vérifier avant L5.1 ; ce qui manque est fait dans le sous-lot indiqué et noté au journal)
1. **Entrées du catalogue** (`commandes.toml`, ajoutées par L3 et L4 en même temps que leurs lignes d'index d'`ALL_COMMANDS.md` :
   sans cela `test_console_catalogue.py` aurait été rouge) : `plateforme-etat` (vert), `plateforme-pause`, `plateforme-production`,
   `plateforme-demarrer` (orange, `saisie_possible = true` : mot de passe du Mac, déc. 4), `plateforme-arreter`,
   `plateforme-arreter-remettre-a-zero`, `recette-quitter` (rouge, `confirmation_interne = true` **et** `saisie_possible = true`,
   règle 8 de `catalogue.verifier` :141) ; `MUTATIONS` de `test_console_confirmations.py` (:41-50) couvrant `./platform_mca.sh` et
   la question o/N de `acceptance quit` ; les deux `stop*` posent leur question **avant** tout appel à `kubectl`/`kiac`/`container`
   (sinon lectures déclarées dans `LECTURES_PERMISES`, :37-39). L5 n'ajoute **aucune** ligne d'index : le compte de
   `test_vrai_index_35_lignes` (`test_console_catalogue.py:104-105`) ne bouge pas en L5.
2. **Schéma de `./platform_mca.sh status --json`** (la console ne lit que lui) : `etat` ∈ `arretee` | `coupure` | `aucun-cluster` |
   `pause` | `production` | `test` | `inconnu` ; `depuis`, `geste`, `fin_test_prevue`, `test_coupe` (epoch de la coupure d'un test,
   L4), `source` (`cluster` | `mac`), `duree_demarrage_s`, `duree_remise_recette_s`, `mac_go_libres` (`df -k /System/Volumes/Data`,
   calculé sans cluster) ; tout champ peut être vide. Option de lecture **`--work`** (pas une nouvelle sous-commande, donc pas de
   ligne d'index) : ajoute `travail_en_cours` (Jobs `renovate*` actifs, Jobs de réparation actifs, pipelines Woodpecker en cours, mises
   en production en cours lues dans `/api/state` par `controller_exec_py`) et `place_a_rendre_go` (somme de `phantom_gb` par nœud, comme
   `verify_vm_disks`, Day-0 :659) ; jamais de démarrage du cluster ; appelée **seulement** à l'ouverture du panneau Arrêter (elle est plus
   lente que `etat`, relu à chaque retour à l'accueil). Écarté : un champ `travail_en_cours` dans tout `etat --json` (constat L5#11), une
   sous-commande `avant-arret` (nouvelle ligne d'index), un champ `cause` séparé, les noms `mac_libre_go` / `test_coupe_le`.
   S'il manque : l'ajouter en L5.1 dans `platform_mca.sh`, testé dans `test_plateforme.sh`.
3. **Chaque écriture d'état** (fonction commune de L3 : `quitter`, `pause`, `production`, `stop`, `accelerer_on`, `accelerer_off`,
   remise à zéro qui finit en Pause) **vide `fin_test_prevue`** ; seule `fin-programmee` (§6.5) l'écrit. Sinon : L5.3.
4. **`start` sans terminal** (pseudo-terminal de la console, `stdin=/dev/null`, `execution.py:301`) et adresse changée : s'arrête
   sur « mot de passe du Mac nécessaire : lancez ./platform_mca.sh start dans un terminal » (code ≠ 0), sans rien laisser à
   moitié (L4 §5.2) ; testé dans `test_plateforme.sh`.
5. Tout test qui lance un script du projet exporte `MCA_ETAT_FICHIER` vers son dossier jetable (le `.mca-etat.json` du dépôt
   n'est jamais écrit par `./check_all.sh`).

### 6.2 Règles communes à tous les sous-lots
- **Navigation** (déc. 33) : tout se fait aux flèches et à Entrée (entrées de l'accueil, boutons des panneaux, Oui / Non, « Quitter le
  test », « Rester pour regarder ») ; **aucun nouveau raccourci** ; les raccourcis existants restent (`q`, `d`, `t`, `j`, `o`, `n`…).
- **Une seule confirmation** (D17, déc. 14 et 29) : un panneau Oui/Non (ou la question de fin d'un test) vaut confirmation ; la console
  transmet alors `CONFIRM_RECETTE=1` ou `CONFIRM_PLATEFORME=1` au script, qui ne repose pas la question. Depuis « Toutes les
  commandes », rien ne change : jamais de `CONFIRM_*`, le script pose sa question dans le vrai terminal (suspension). Le mot à taper
  (nom du cluster) reste pour « réinstaller » et « tout effacer », posé par le script.
- **`ui/` ne lance jamais rien** (`TestSources`, `test_console_ui.py:2918`) : tout effet est injecté (`ConsoleApp`, `deroule.Effets`).
  Aucun test d'écran ne lance de processus : la garde existante (`tearDown`, « un processus a été lancé », :252-253) le vérifie.
- **Fermer la console ne change jamais rien** (déc. 24) : `q`, Ctrl+Q, Échap pendant un test et la fin de l'application ne lancent,
  ne lèvent, ne quittent et ne remettent à zéro rien ; une fin programmée déjà lancée suit son cours. Seule la commande que l'écran
  suivait à cet instant s'arrête avec lui (spécification §5.3, comme aujourd'hui).
- Tout nom de Textual nouveau **employé par `ui/`** (par exemple l'évènement de retour sur un écran, ou `Widget.disabled` s'il est lu
  sans être affecté) s'ajoute à `mca/console/outils/generer_api_textual.py`, puis la fiche est régénérée (tests
  `test_ui_n_importe_que_l_api_documentee`, `test_ui_n_utilise_que_des_attributs_documentes`). `disabled=` en paramètre de constructeur
  est déjà documenté.
- Les choix faits par l'agent vont dans `CHOIX_A_REVOIR.md` (section T77) ; les trois questions du §6.10 sont posées à l'utilisateur
  **avant** les sous-lots qu'elles concernent (L5.4 pour la première, L5.6 pour la deuxième, L5.2 à L5.6 pour la troisième) ; sans
  réponse, l'agent applique la solution par défaut indiquée et le dit.

### 6.3 L5.1 — Noyau : état de la plateforme, gestes, confirmations transmises par un panneau (aucun changement visible)
1. **Nouveau module du noyau `mca/console/plateforme.py`** (bibliothèque standard ; à ajouter au §3.1 de `CLI_PLAN_REALISATION.md`,
   et à la liste des modules permis de `TestSources` (`test_console_ui.py:2976`) si `ui/` l'importe par `from`) :
   - `relever(racine, travail=False, lanceur=None, delai=20)` → dict : lance `./platform_mca.sh status --json` (+ `--work`) par un
     lanceur injectable de même forme que `releve.lancer_script` (`releve.py:39`, `stdin=DEVNULL`) ; code ≠ 0, JSON invalide ou délai
     dépassé → `{"etat": "inconnu", "erreur": "…"}` ; ne lance jamais autre chose ;
   - `gestes_actifs(etat)` → n-uplet de clés, fonction pure ; table (tableau des passages, spécification §5) :

     | `etat` | gestes actifs |
     |---|---|
     | `arretee`, `coupure` | Démarrer ; Vérifier, Remettre à zéro…, Tests (chacun précédé de Démarrer, §6.8 point 6) ; Toutes les commandes ; Quitter |
     | `pause` | Production, Arrêter, Arrêter et remettre à zéro, Vérifier, Remettre à zéro…, Tests, Toutes les commandes, Quitter |
     | `production` | Pause, Arrêter, Arrêter et remettre à zéro, Vérifier, Remettre à zéro…, Tests (avertissement, déc. 19), Toutes les commandes, Quitter |
     | `test` | **Quitter le test**, Arrêter, Arrêter et remettre à zéro (les deux quittent d'abord le test, déc. 12), Vérifier, Remettre à zéro…, Tests, Toutes les commandes, Quitter |
     | `aucun-cluster`, `inconnu`, relevé en cours | Tests, Toutes les commandes, Quitter (et le message « aucun cluster : installer d'abord » ou la cause) |

     Pas de Production depuis Arrêtée ni depuis Test, pas de Pause depuis Test (tableau du §5 : « Quitter le test » y mène) ;
   - `texte_ligne_etat(etat, maintenant, chapitre=None)` (pure) : « MCA — plateforme : EN PAUSE depuis 2 h (aucune mise à jour de
     sécurité) · Mac : 254 Go libres », « EN PRODUCTION depuis 3 h », « EN TEST depuis 12 min » (+ « (Quick Start, chapitre 4) »
     seulement si `chapitre` est donné, c'est-à-dire si cette console joue le test ; + « · fin du test programmée à 15 h 42 » si
     `fin_test_prevue` et `etat=test`), « ARRÊTÉE depuis 2 j, mémoire libérée », « arrêtée (Mac redémarré ?) » (`coupure`), « aucun
     cluster : installer d'abord », « état non relevé (cause) » ; durées formatées « environ N min (dernière fois : M min S s) » à
     partir de `duree_*_s` (« 5 à 8 min » sans mesure).
2. **Confirmations transmises** (`execution.py`) :
   - `COMMANDE_CONFIRMATION_RECETTE` (:30) devient `COMMANDES_CONFIRMATION_RECETTE = frozenset({"remise-a-zero-recette",
     "recette-quitter"})`, utilisée par `environnement()` (:107-110) et par `deroule.py:315` (remise de `tempo_pose` et `retenue_posee` à
     faux après une remise à zéro **ou** un « quitter » réussis). `scenario.py` n'importe pas `execution` : `_COMMANDE_CONFIRMEE` (:247)
     devient l'ensemble `_COMMANDES_CONFIRMEES` (mêmes deux ids ; message :470 adapté) et un test vérifie l'égalité des deux ensembles.
   - `CONFIRM_PLATEFORME=1` : `verifier_env_sup(env_sup, argv=None)` (:125-129) accepte comme aujourd'hui `CONFIRM_RECETTE=1` et
     `MCA_JALONS=1`, et `CONFIRM_PLATEFORME=1` **seulement** si `tuple(argv[:2])` vaut `("./platform_mca.sh", "stop")` ou
     `("./platform_mca.sh", "stop-and-reset")` (constante `ARGV_CONFIRMATION_PLATEFORME`) ; appelée avec l'argv par
     `executer` (:283), `executer_terminal` (:417), `console._suspension_reelle` (:130…) et `lancement`. Le contrôle se fait sur l'argv et
     non sur l'id (constat L5#5 (d), adapté) : `executer` ne reçoit que l'argv, et le contrat de `Effets.executer` reste inchangé.
     `CONFIRM_RESET` et `CONFIRM_DESTROY` restent refusés partout. `VARIABLES_CONFIRMATION` (:34) et son commentaire nomment aussi
     `CONFIRM_PLATEFORME` (déjà retirée de l'environnement hérité par le préfixe `CONFIRM_`).
   - **Voie des panneaux** : `lancement.preparer_geste(commande, racine, base_sessions=BASE_SESSIONS)` → `Plan`, appelée **seulement après
     le Oui d'un panneau** ; `env_sup` lu dans une table fermée : `plateforme-arreter`, `plateforme-arreter-remettre-a-zero` →
     `CONFIRM_PLATEFORME=1` ; `remise-a-zero-recette`, `recette-quitter` → `CONFIRM_RECETTE=1` ; toute autre commande → `{}` ; mode de
     confirmation `"panneau"` (ajouté à `MODES`, :26) ; `saisie_possible` repris du catalogue. `preparer` (:129-140) ne change pas
     (`env_sup` toujours `{}` depuis la liste : `test_console_lancement.py:194-205` et `test_console_confirmations.py:261-269` restent vrais).
   - Docstrings d'`execution.py` (:1-10) et de `lancement.py` (:6-10) réécrites (la règle énoncée change).

**Tests** : nouveau `test_console_plateforme.py` (ajouté à `MODULES_PYTHON` de `check_all.sh`) : `relever` avec un faux lanceur (argv
exact, `--work`, code ≠ 0 / JSON invalide / délai → `inconnu`) ; `gestes_actifs` pour chaque état ; `texte_ligne_etat` (chaque état,
Mac, chapitre, fin programmée, durées). `test_console_execution.py` : `CONFIRM_PLATEFORME` refusé pour tout autre argv (`executer`,
`executer_terminal`, sans rien lancer) et accepté pour les deux ; `environnement()` donne `CONFIRM_RECETTE` à `recette-quitter`.
`test_console_lancement.py` : table de `preparer_geste` (les quatre ids, `{}` pour les autres) ; `preparer` ne donne jamais de
`CONFIRM_*`. `test_console_scenario.py` : `confirmation_recette` permise pour `recette-quitter`, refusée ailleurs ; égalité des deux
ensembles. `test_console_confirmations.py` : `ARGV_CONFIRMATION_PLATEFORME` égal à la `commande` des deux entrées du catalogue ;
`preparer_geste` ne donne `CONFIRM_*` qu'aux quatre ids.
**Preuve** : tests seulement (rien de visible). **Documents** : `CLI_PLAN_REALISATION.md` §3.1, §3.2, §4.7 ; `readme_mca.md`
(inventaire : `plateforme.py`, `test_console_plateforme.py`).

### 6.4 L5.2 — Oui / Non aux flèches dans les écrans existants (déc. 33)
Aujourd'hui seul `TestScreen` répond aux flèches (`ecrans.py:718-720`, `check_action` :1160) ; `OuiNonScreen` (:1420-1460 : `o`, `n`,
clic, Échap) et la question d'interruption d'`ExecutionScreen` (`QUESTION_INTERROMPRE` « (o/n) » :1298, liaisons :1502-1507,
`poser_sortie` :1711) non. Leur donner la mécanique de `TestScreen` : ←→ déplacent le choix surligné (`MARQUE_CHOIX`, classe
`surligne`), Entrée valide, `o` / `n` et le clic restent, Échap = Non ; choix surligné à l'ouverture : **Non** (prudent, comme
« Quitter le suivi ? » :1209 ; question 3 du §6.10) ; dans `ExecutionScreen`, ←→ et Entrée ne sont actifs que si la question est
affichée (sinon ils restent au journal). Un petit assistant commun, sans refonte de `TestScreen`. Les panneaux de L5.6 réutilisent
`OuiNonScreen` (ou la même mécanique). Textes d'aide `TEXTE_AIDE_OUI_NON` (:53) et `TEXTE_AIDE_EXECUTION` mis à jour.
**Tests** (`test_console_ui.py`) : pour chacun des deux écrans, ←→ déplacent le surlignage, Entrée valide le choix surligné, défaut Non
(Entrée seule ne lance rien), `o` / `n` toujours valables ; sans question, ←→ ne font rien dans `ExecutionScreen`.
**Preuve** : tests d'écran. **Documents** : `ALL_COMMANDS.md` (paragraphe de la console, :533 : « Lancer ? (o/n) »),
`CLI_PLAN_REALISATION.md` §5.2ter.

### 6.5 L5.3 — Fin du test 5 min après : `./acceptance_mca.sh scheduled-end` et lanceur détaché
1. **`./acceptance_mca.sh scheduled-end SECONDES`** (commande interne lancée par la console ; usage en tête du script, :2-25) :
   - exporte `MCA_SANS_DEMARRAGE=1` : `need_cluster` et `plateforme_assurer_demarree` (L4 §5.3) ne démarrent **jamais** le cluster
     sous cette variable (cluster injoignable → code ≠ 0, « cluster injoignable : rien n'est démarré ») ;
   - au départ : lit l'état (`kc --request-timeout=5s`) ; si `etat` ≠ `test` ou cluster injoignable → journal « fin programmée sans
     objet (état : …) », code 0, rien d'écrit ; sinon écrit `fin_test_prevue = maintenant + SECONDES` dans la ConfigMap et le fichier du
     Mac, et retient cette valeur (son « jeton ») ;
   - dort `SECONDES` ;
   - au réveil, n'agit qu'à **trois conditions** : le cluster répond sans être démarré, `etat` vaut exactement `test`, et
     `fin_test_prevue` est encore **son** jeton (Quitter le test, remise à zéro, Pause, Production, Arrêter et un nouveau test l'ont
     sinon vidé ou remplacé, §6.1 point 3 ; la vérification de `depuis` proposée par le constat L5#2 est inutile avec le jeton) ; alors
     `accelerer_off` (→ Pause, L3 §4.4.2 ; aucune remise à zéro, projets de test laissés visibles, place non rendue : déc. 13, 30) ;
     sinon journal « fin programmée sans objet (état : production…) » et rien d'autre.
   Fermer la console, la retenue levée 30 min après ou un Ctrl+C dans le terminal ne l'arrêtent pas (session à part).
2. **`./acceptance_mca.sh status`** et `mca/recette/etat_format.py` : « fin du test programmée à 15 h 42 » quand `etat=test` et
   `fin_test_prevue` posé (si L3 ne l'a pas déjà fait).
3. **`execution.lancer_detache(argv, racine, journal, env_sup=None)`** → pid : refuse `--oui`, appelle `verifier_env_sup(env_sup, argv)`,
   crée le dossier du journal (`os.makedirs`), puis `subprocess.Popen(argv, cwd=racine, env=environnement_herite(env_sup),
   stdin=DEVNULL, stdout=journal, stderr=STDOUT, start_new_session=True, close_fds=True)`. Le chemin du journal est donné par l'appelant
   (base `MCA_CONSOLE_SESSIONS`, sinon `/tmp/mca-console/` ; fichier `fin-test-<date>.log`). Personne ne l'appelle encore (L5.4).
4. `ALL_COMMANDS.md` §6.1 (`acceptance_mca.sh`) : une ligne pour `fin-programmee SECONDES` dans le tableau du §6.1, **pas dans l'Index**
   (aucune entrée de catalogue ; jamais une quatrième ligne non lançable, `catalogue.INDEX_NON_LANCABLES` :20-24) : « commande interne,
   lancée par la console à la fin d'un test ; utilisable à la main ».

**Tests** : `test_recette_helpers.sh` (faux `kc` qui journalise, `SECONDES=0`, `MCA_ETAT_FICHIER` jetable) : cas normal
(`accelerer_off` une fois, `fin_test_prevue` vidé) ; Production lancée pendant le délai → aucun `accelerer_off` ; Pause ; nouveau test
(jeton remplacé) ; cluster injoignable → aucun appel à `kiac`, à `container` ni à `platform_mca.sh start` ; `etat` ≠ `test` au
départ → rien d'écrit ; affichage par `etat` et `etat --json`. `test_console_execution.py` : `lancer_detache` refuse `--oui` et tout
`CONFIRM_*` ; crée le dossier ; journal écrit ; environnement hérité sans `CONFIRM_*` ; nouvelle session (`os.getsid(pid) !=
os.getsid(0)`) ; **survit au parent** (un processus Python enfant appelle `lancer_detache` sur un faux script d'un dossier jetable puis se
termine ; le fichier du faux script apparaît ensuite).
**Preuve réelle** (cluster de test) : `./pace_mca.sh on`, puis `./acceptance_mca.sh scheduled-end 60 &` : `etat` affiche la
fin programmée ; 60 s après, `etat=pause`. Une seconde fois avec `./platform_mca.sh production` pendant le délai : la plateforme
**reste** en Production, journal « sans objet ». Remettre l'état d'avant, noter au journal. **Documents** : `ALL_COMMANDS.md` §6.1,
`CLI_PLAN_REALISATION.md` §4.7.

### 6.6 L5.4 — Fins d'un test dans le déroulé : « Quitter le test » / « Rester pour regarder », fermeture sans effet
1. **Effets** (`deroule.py:90-104`) : deux derniers champs avec valeur par défaut (la construction par position de
   `test_console_deroule.py:123` reste valable) : `lancer_detache=None` (`(argv, racine, journal) -> pid`) et `etat_plateforme=None`
   (`() -> dict`). Réels dans `console._effets_reels` (:81-99 : `execution.lancer_detache`, `plateforme.relever`), qui sert l'écran **et**
   le mode terminal `--fil` / `--json` ; `effets_de_rejeu` (:800) reçoit des faux (aucun lancement ; ligne « fin programmée (rejeu : rien
   lancé) » ; état `None`) ; `MontageFactice` (`test_console_ui.py:73`) aussi. Le déroulé n'appelle **jamais** `execution.lancer_detache`
   lui-même. Il écrit le pid et le chemin du journal de la fin programmée dans `deroule.log`.
2. **Table des fins** (remplace `QUESTION_REMISE` :58, `_proposer_remise` :352-387, `_arreter` :389-397 et le chemin `_SansReponse`
   :399-416 ; « tempo posé » = `tempo_pose`, la plateforme est en Test) :

   | Fin | Ce qui se passe |
   |---|---|
   | (1) Verdict (OK, KO, NON CONCLUANT), tempo posé | fin programmée lancée (`lancer_detache` de `./acceptance_mca.sh scheduled-end 300`) **avant** la question ; puis question « Quitter le test » / « Rester pour regarder » |
   | (2) Interruption, tempo posé : prérequis, mise en place ou action en échec, Ctrl+C, refus d'une question `si_refus = "arreter"` | **par défaut** comme (1), la cause affichée au-dessus de la question (déc. 9 et tableau du §5 : une interruption mène à la Pause) — question 1 du §6.10 |
   | (3) Échec ou refus avant que le tempo soit posé, refus de l'avertissement Production | rien (`sans_objet`, comme aujourd'hui) |
   | (4) Question sans réponse (`--json` sans `--repondre-oui`) | fin programmée lancée si le tempo est posé ; retenue levée comme aujourd'hui ; rien d'autre |
   | (5) Fermeture : `q`, Ctrl+Q, Échap pendant un test, fin de l'application | **rien** n'est lancé ni levé (ni retenue, ni question, ni commande) ; une fin programmée déjà lancée suit son cours (déc. 24) |
   | (6) « Quitter le test » demandé par le bouton | L5.5 |

   - **Question de fin** : `QUESTION_FIN = ("fin-du-test", <texte>, ("Quitter le test", "Rester pour regarder"))` ; indice 0 = Quitter
     (`--repondre-oui` quitte, comme il remettait en état). Elle **est** le Oui/Non de la déc. 14 : pas de seconde question (D17).
     Quitter → actions `fin` du scénario (point 4) dans le chapitre « Quitter le test », qui vident aussi `fin_test_prevue` ; Rester →
     message « vous restez pour regarder : la plateforme passera d'elle-même en Pause à HH h MM ; « Quitter le test » ou `./acceptance_mca.sh
     quit` pour le faire tout de suite » (`Issue.remise = "gardee"`).
   - **Fermeture** : attribut `deroule.fermeture`, posé par l'écran **avant** de lever `arret` : dans `TestScreen.liberer` (:800, appelé
     aussi par `ConsoleApp.on_unmount` → `trace.liberer`, `app.py:81-86`) et dans `repondre_sortie` sur Oui (:1212). Avec lui, `_arreter`
     et le chemin `_SansReponse` rendent l'issue sans `_lever_retenue` (:701), sans question ni commande.
   - `QUESTION_SORTIE` (`ecrans.py:621`) : pour `q` / Ctrl+Q, le texte de la spécification §5.3 « Fermer la console ? Le test reste en
     cours ; vous pourrez le quitter à la prochaine ouverture. » ; pour Échap, la même idée pour un retour à l'accueil (texte : question 3
     du §6.10) ; `repondre_sortie` (:1221-1227) réécrit selon la table (plus de « dernière question propose de la remettre en état »).
3. **Avertissement Production** (déc. 19) : avant les prérequis (`_derouler` :462, `_derouler_chapitres` :600, après
   `QUESTION_LANCER`), si `effets.etat_plateforme` existe : `etat=production` → question « Attention : si vous lancez ce test, la
   production sera suspendue » (Oui → test, puis Pause à la fin ; Non → `Issue` « refus », rien n'est lancé) ; `inconnu` → la même
   question, précédée de « état de la plateforme non relevé : elle est peut-être en production » (prudent : la production n'est jamais
   quittée sans geste, déc. 8) ; effet absent (rejeu) → pas de question. Posée aussi en mode écran (distincte de « Mettre en place le
   test », qui ne la remplace pas).
4. **Scénario** (`quick_start.toml`) : l'action `remise-a-zero-fin` (:75-80) devient `quitter-le-test` (commande `recette-quitter`,
   `quand = "fin"`, `confirmation_recette = true`, explication réécrite : remise à zéro, tempo normal, **Pause**, place rendue au Mac,
   déc. 30) ; `verifier-fin` est gardé (contrôle final ; l'avertissement « en pause » est attendu, pas un échec). Chapitre
   `remise-en-etat` (:510-527) : `id` et `moment` inchangés (`scenario.MOMENTS`, `chapitres.py:210`), titre « Quitter le test »,
   `fonctionnel` / `technique` / `constater` réécrits (Pause), `sous_etapes` = jalons réellement émis par `./acceptance_mca.sh quit`
   (relever `grep -n "jalon " acceptance_mca.sh` après L1 et L3). `TITRES_ACTIONS` (`deroule.py:60-76`) suit. Retenu : la voie B du
   constat L5#6 (une seule commande pour « Quitter le test » partout : spécification §10.1, plan point 6) ; écartée : la voie A (garder
   `remise-a-zero-recette` dans le scénario).
5. **Durée annoncée de la remise à zéro** (déc. 15) : le chapitre qui contient l'action `remise-a-zero` affiche « environ N min
   (dernière fois : M min S s) » à partir de `duree_remise_recette_s` d'`etat_plateforme` ; à défaut, la durée écrite du scénario.
6. Textes du mode terminal : aide de `console.py` (:34, `--repondre-oui` « … et Quitter le test »), en-tête de `deroule.py` (:18-19).
7. Ne pas toucher au texte « `omlx start` » (`deroule.py:178`) : c'est T78.

**Tests** : `test_console_deroule.py`, un test par ligne de la table : (1) `lancer_detache` appelé une fois avec l'argv exact, **avant**
la question de fin ; Quitter → `recette-quitter` lancé avec `CONFIRM_RECETTE=1`, puis `verifier-fin` ; Rester → aucune commande ; (2)
idem après un prérequis en échec et après une interruption ; (3) rien ; (4) `lancer_detache` une fois, aucune autre commande ; (5) aucune
commande, aucune levée de retenue, aucune question ; avertissement Production (Non → aucune commande ; `inconnu` → variante) ; durée
annoncée. À adapter : `test_console_chapitres.py:181` ; `test_console_fil.py:253`, :264 (textes de fin en `--fil` et `--json`) ;
`test_console_scenario.py:159`, :169 ; `test_console_ui.py` (`repondre_jusqu_a_la_fin` :974-981, et :1014, :1204, :1240, :1580, :1612,
:1647, :1680, :1687, :1715, :1750 : nouveaux textes ; Échap ou `q` pendant un test → aucune commande exécutée par `MontageFactice`).
**Preuve réelle** (cluster de test, `./console_mca.sh recette quick-start --fil`) : un test fini → « Rester », console fermée → Pause
5 min après (`platform_mca.sh status`, journal `fin-test-*.log`) ; un test fini → « Quitter le test » → Pause, place rendue ; depuis
la Production → avertissement, Non → rien ne bouge. Remettre l'état d'avant. **Documents** : `CLI_PLAN_REALISATION.md` §4.8 (:442),
§5.1 (:473), §5.2 (:514), §5.2ter (:543) ; `ALL_COMMANDS.md` (:533, :536) ; `CONSOLE_UAT_USER_FRIENDLY.md` ;
`USER_ACCEPTANCE_TEST_PLAN.md` (Quick Start) ; `AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md` (question de fin en `--json`) ;
`ARCHITECTURE_ET_DECISIONS.md` §3 « Console interactive » (:91) et §4.2 D17 (:180) : `CONFIRM_RECETTE` transmis par le déroulé à
`remise-a-zero-recette` et `recette-quitter` ; `CHOIX_A_REVOIR.md` (Échap traité comme une fermeture ; `verifier-fin` gardé ;
réponse ou défaut de la question 1).

### 6.7 L5.5 — Bouton « Quitter le test » sur l'écran Test (déc. 10, 14, 33)
Aujourd'hui aucun bouton de `TestScreen` n'est focalisable (`can_focus = False`, :784-787 ; focus sur le journal, où ↑↓ défilent) ; ←→
et Entrée sont réservés aux choix de la question en cours et inactifs sans question (:718-720, :1160-1164) ; la zone `#question` est
masquée sans question (:1137). Mécanique à coder :
1. Une **rangée fixe, toujours visible**, sous le journal, porte le bouton « Quitter le test » (pas de liaison de touche dédiée).
   ←→ parcourent les choix de la question en cours **puis** ce bouton ; sans question, ← ou → surligne le bouton (`check_action` adapté) ;
   Entrée valide l'élément surligné et **ne fait rien** si rien n'est surligné ; ↑↓ restent au défilement. Bouton inactif (grisé) quand
   il n'y a rien à quitter (refus, fin sans tempo, « Quitter le test » déjà en cours).
2. Validation → question locale Oui / Non aux flèches (comme `question_sortie`, défaut **Non**) : « Quitter le test ? La recette sera
   remise à zéro (environ N min), puis la plateforme passera en Pause. »
3. Oui, **pendant le déroulé** : l'écran pose `deroule.quitter_demande = True`, lève `arret`, interrompt la commande en cours et libère
   la question en attente ; `_arreter` voit `quitter_demande` et lance les actions `fin` (`quitter-le-test`, `verifier-fin`) par
   `effets.executer`, sans reposer de question (ligne (6) de la table du §6.6), quel que soit le moment (même avant le tempo : le test
   a été lancé). Oui, **après la fin du déroulé** (« Rester ») : l'écran ouvre `ExecutionScreen` avec
   `lancement.preparer_geste(recette-quitter)` (`CONFIRM_RECETTE=1`, terminal rendu car `saisie_possible`).
4. `q` ferme toujours la console sans quitter le test (déc. 33).

**Tests** : `test_console_ui.py` : surlignage aux flèches avec et sans question ; Entrée sur le bouton → Oui/Non ; Non → rien ; Oui
pendant le suivi → `recette-quitter` exécutée par `MontageFactice`, aucune question de fin ; Oui après « Rester » → la suspension
factice reçoit `CONFIRM_RECETTE=1` ; Entrée sans surlignage → rien ; aucune liaison de touche « quitter le test ».
`test_console_deroule.py` : `quitter_demande` pendant le suivi et pendant un prérequis → actions `fin`, `Issue.remise = "faite"`.
**Preuve réelle** : un test court quitté par le bouton (Pause, recette à zéro). **Documents** : `ALL_COMMANDS.md` (:533),
`CLI_PLAN_REALISATION.md` §5.2, `CONSOLE_UAT_USER_FRIENDLY.md`, `USER_ACCEPTANCE_TEST_PLAN.md`.

### 6.8 L5.6 — Accueil, ligne d'état, panneaux (spécification §2 ; déc. 3, 4, 7, 20, 29, 31)
1. **Relevé injecté** : `ConsoleApp(…, releve_plateforme=None)` (`app.py:34`) : `releve_plateforme(travail=False) -> dict` ; le vrai est
   passé par `console._ecran` (:190 : `plateforme.relever`), un faux par `BaseEcran.app()` (`test_console_ui.py:255-261` ; chaque test
   choisit l'état : pause, production, test, arrêtée, coupure, inconnu, test coupé). Jamais dans le fil de l'écran : `@work(thread=True)`
   puis `call_from_thread` ; en attendant, ligne « état en cours de relevé… » et seuls Tests, Toutes les commandes et Quitter actifs.
   Relu à l'ouverture, au retour sur l'accueil et après chaque geste.
2. **Accueil** (`AccueilScreen` :158-176, `EntreeMenu` :152) : entrées de la spécification §2, dans l'ordre : Démarrer, Production, Pause,
   Arrêter, Arrêter et remettre à zéro, Vérifier, Remettre à zéro…, Tests (`RecetteScreen`), Toutes les commandes (`CommandesScreen`),
   Quitter ; plus, en tête du groupe Plateforme, « Quitter le test » quand `etat=test` (déc. 20 ; aussi pendant les 5 min de la fin
   programmée : l'état est encore `test`) et « Remettre les tests à zéro (un test a été coupé le …) » quand `test_coupe` est posé.
   Entrées actives selon `plateforme.gestes_actifs` (L5.1), les autres `disabled` (sautées par les flèches).
3. **Ligne d'état** (remplace `TEXTE_ETAT_CLUSTER` :56 et sa zone :165) : `plateforme.texte_ligne_etat`, avec le chapitre seulement si
   cette console suit un test ; « un test est resté en cours depuis … » quand `etat=test` sans test suivi par cette console.
4. **Panneaux** : un écran par geste, texte de la spécification §2 (durées et « dernière fois » lues dans `etat --json`), Oui / Non aux
   flèches (mécanique de L5.2, Non par défaut). Arrêter : relevé `travail=True` à l'ouverture, dans un fil (« relevé du travail en
   cours… », puis la liste et la place à rendre ; en échec : « travail en cours : non relevé », Arrêter reste possible) ; en Test, le
   panneau dit que le test sera d'abord quitté (déc. 12). Remettre à zéro… : choix du niveau aux flèches ; « les tests » → Oui/Non
   (déc. 29) ; « réinstaller » / « tout effacer » → le panneau explique puis « Lancer » / « Annuler », et le **script** fait taper le nom
   du cluster (une seule confirmation, D17).
5. **Lancement après le Oui** : `lancement.preparer_geste` (L5.1) puis `ExecutionScreen`. Démarrer, Arrêter, Arrêter et remettre à
   zéro, Quitter le test et les remises à zéro passent par la **suspension** (`saisie_possible`) : le mot de passe du Mac se tape au vrai
   clavier (déc. 4) et fermer la console ne peut pas les interrompre (déc. 24) — défaut, question 2 du §6.10. Pause, Production et
   Vérifier tournent dans l'écran Exécution ; leur question d'interruption dit « la Pause (la Production) resterait à moitié posée :
   relancez le même geste ».
6. **Démarrage préalable** (déc. 3, 31) : plateforme `arretee` ou `coupure` et geste qui a besoin du cluster (Vérifier, Remettre à zéro →
   les tests, Tests) : le panneau (ou la présentation du test) le dit, puis, après le Oui, la console lance `plateforme-demarrer` par la
   suspension avec l'annonce « cluster arrêté : je le démarre (environ N min) », et seulement s'il réussit (code 0) le geste ou le test ;
   sinon rien d'autre, avec la raison. Pas de démarrage préalable pour « Toutes les commandes » ni pour le mode `--fil` / `--json` : le
   script démarre lui-même le cluster (L4 §5.3, déc. 31) et, sans terminal avec une adresse changée, s'arrête sur le message du §6.1
   point 4. Écartés : `saisie_possible = true` pour toute entrée qui peut démarrer le cluster (constat spec#11 : change le comportement
   de toute la liste) et l'arrêt du déroulé quand le cluster est arrêté (constat L5#12 : contraire à la déc. 31 en terminal).
7. **« aucune console ouverte »** (spécification §5.3, §10.1) : `console._ecran` crée `<base>/presence/<pid>` (base :
   `MCA_CONSOLE_SESSIONS`, sinon `/tmp/mca-console`) à l'ouverture et le retire en sortant (`finally`) ; `--verify` (Day-0,
   `verify_operations`, à côté de l'avertissement « EN TEST depuis … » de L3) ajoute « aucune console ouverte » quand aucun de ces pid
   ne vit.
8. **Navigation des tests d'écran** : `ouvrir(pilot, n, app)` (`test_console_ui.py:303-308`) devient `ouvrir_entree(pilot, cle, app)`
   (place `ListView.index` sur l'`EntreeMenu` de clé `cle`, échoue si elle est inactive, puis Entrée) ; à reprendre dans `ouvrir_commandes`
   (:308), `ouvrir_recette` (:582), `lancer` (:961) et le tableau `ECRANS` (:787).

**Tests** : `test_console_ui.py` : accueil pour chaque état (entrées, actives, ordre), relevé en cours, ligne d'état (chaque format, Mac,
fin programmée, test resté en cours, test coupé) ; chaque panneau (texte, durées, Oui/Non, Non → rien) ; après le Oui, la commande et
l'`env_sup` reçus par l'exécuteur ou la suspension factices (`CONFIRM_PLATEFORME=1` pour les deux Arrêter, `CONFIRM_RECETTE=1` pour les
tests et Quitter, `{}` sinon) ; démarrage préalable (Démarrer puis le geste ; Démarrer en échec → rien) ; `TestSources` respecté.
`test_day0_generation.sh` (ou le test de `vo_run`) : « aucune console ouverte » avec un pid mort, absent avec un pid vivant.
**Preuve réelle** (l'agent, depuis la console, sur le cluster de test) : Pause, Production, Vérifier ; Arrêter puis Démarrer (mot de
passe du Mac si l'adresse change : à l'utilisateur) ; un test quitté par l'entrée de l'accueil après fermeture de la console en cours de
test ; remettre l'état d'avant. Puis **essai à l'écran par l'utilisateur** (critère de T77). **Documents** : `ALL_COMMANDS.md`
(paragraphe de la console, :533 : accueil, gestes, confirmations transmises), `MANUEL_ADMINISTRATEUR.md` (console), `CLI_PLAN_REALISATION.md`
§5.1, §5.3, §7, §8 ; `ARCHITECTURE_ET_DECISIONS.md` §3 (:91) et §4.2 D17 (:180) : `CONFIRM_PLATEFORME` transmis après le Oui des
panneaux d'Arrêter, `CONFIRM_RECETTE` après le Oui de toute remise à zéro des tests (déc. 29), jamais depuis la liste (à reprendre au
§7 « Fin de T77 ») ; `CONSOLE_UAT_USER_FRIENDLY.md`, `USER_ACCEPTANCE_TEST_PLAN.md`, `AIDE_MEMOIRE_COMMANDES.md` si la console y figure.

### 6.9 Rappel
Lancer `./console_mca.sh --installer` si `.venv-console/` manque (les tests d'écran ne tournent qu'avec lui). Chaque sous-lot :
`./check_all.sh --cible` pendant le travail, `./check_all.sh` complet juste avant le commit, journal (§8 de `PLAN_AND_REVIEW.md`).

### 6.10 Questions à l'utilisateur
**Réponses du 27/10 au soir** : question 2 → **terminal** (déc. 37) ; question 3 → **textes acceptés**, Non surligné par défaut
(déc. 38). Question 1 **tranchée** (déc. 40) : étape qui plante, Ctrl+C, « Non » à une question qui arrête le test → **comme une fin normale**
(cause affichée, « Quitter le test » / « Rester pour regarder », Pause 5 min après) : c'est le défaut (*a*) ci-dessous.

1. **Que se passe-t-il quand un test s'interrompt** (une étape échoue, vous l'interrompez par Ctrl+C, ou vous répondez « non » à une
   question qui l'arrête), une fois le temps accéléré ? Aujourd'hui la console demande « Remettre en état maintenant ? ». La
   spécification dit qu'une interruption mène à la Pause, sans dire quand.
   - *a (défaut appliqué)* : comme une fin normale : la plateforme passera d'elle-même en Pause 5 min après, et la console propose
     « Quitter le test » ou « Rester pour regarder », avec la cause de l'arrêt. Vous gardez 5 min pour regarder ce qui a échoué ; le
     temps accéléré continue ces 5 min (écritures disque) ; un seul mécanisme pour toutes les fins.
   - *b* : Pause **tout de suite** (temps normal, projets de test laissés en place, sans remise à zéro), puis « Quitter le test » ou
     « Garder pour inspecter ». Plus rien d'accéléré dès l'arrêt ; mais les pipelines et la plateforme se figent aussitôt, ce qui gêne
     l'observation de la panne.
   - *c* : « Quitter le test » d'office (remise à zéro puis Pause). Le plus économe ; mais tout ce qu'il faudrait regarder pour
     comprendre l'échec est effacé.
   Sans réponse : *a*. Réversible en quelques lignes. Recommandation : *a*.
2. **Arrêter, Démarrer, Arrêter et remettre à zéro, Quitter le test (depuis l'accueil) et les remises à zéro : dans le terminal ou dans
   l'écran de la console ?**
   - *a (défaut appliqué)* : la console **rend le terminal** au script le temps du geste (comme aujourd'hui pour la remise à zéro depuis
     « Toutes les commandes ») : vous voyez la sortie du script, puis « Entrée pour revenir » ; le mot de passe du Mac se tape
     normalement si l'adresse a changé ; rien ne peut couper le geste en fermant la console. En contrepartie, pas de sous-étapes cochées
     dans la console pendant ce temps.
   - *b* : le geste tourne **dans l'écran de la console**, sous-étapes cochées. Mais Démarrer ne peut alors pas demander le mot de passe
     (il faudrait le relancer dans un terminal), et fermer la console au milieu d'un Arrêter laisserait la plateforme à moitié arrêtée
     (services éteints, machines allumées) : contraire à « fermer la console ne change jamais rien ».
   Sans réponse : *a*. Recommandation : *a*.
3. **Textes et choix par défaut que la spécification ne donne pas** (défaut appliqué : les propositions ci-dessous, modifiables d'un mot) :
   question de fin « Test terminé (verdict …). Quitter le test maintenant ? » (« Quitter le test » / « Rester pour regarder ») ; après
   « Rester » : « La plateforme passera d'elle-même en Pause à HH h MM ; Quitter le test pour le faire tout de suite » ; Échap pendant un
   test : « Revenir à l'accueil ? Le test reste en cours ; vous pourrez le quitter depuis l'accueil. » ; panneau de « Quitter le test » :
   « Quitter le test ? La recette sera remise à zéro (environ N min), puis la plateforme passera en Pause. » ; sur toute question Oui/Non
   d'un panneau ou d'une confirmation, le choix surligné à l'ouverture est **Non** (Entrée par mégarde ne lance rien) ; « Quitter le
   test » apparaît en tête de l'accueil pendant un test. Sans réponse : ces textes. Recommandation : les garder, sauf préférence.

---

## 7. Fin de T77
- Tous les critères d'acceptation de T77 (`PLAN_AND_REVIEW.md` §6) prouvés et notés au journal avec les commandes et leurs résultats.
  Un critère qui n'a pu être prouvé qu'hors cluster est noté tel quel, « non prouvé en réel », au journal et au compte rendu ; **T77
  reste `EN COURS`** tant qu'il en reste un. Cas connus : la **fin d'installation en Pause** (sa preuve réelle demande une réinstallation,
  `./reset_mca.sh platform`, interdite à l'agent sans demande explicite : question 2 ci-dessous ; hors cluster, elle est
  prouvée par `test_day0_generation.sh`) et l'**essai de l'accueil à l'écran par l'utilisateur**.
- Documents : chacun de ceux du §8 de la spécification est à jour (`ALL_COMMANDS.md`, `MANUEL_ADMINISTRATEUR.md`,
  `AIDE_MEMOIRE_COMMANDES.md`, `USER_ACCEPTANCE_TEST_PLAN.md`, `CONSOLE_UAT_USER_FRIENDLY.md`, `CLI_PLAN_REALISATION.md`,
  `AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md`, `readme_mca.md`, `ARCHITECTURE_ET_DECISIONS.md`, `AGENTS.md` §4 et §5) ; dernier
  `grep -rn` sur `*.md` hors `legacy/` (`platform_mca.sh`, `quitter`, `CONFIRM_PLATEFORME`, « pause », `renovate-attente`) ;
  documents vérifiés et modifiés cités au compte rendu.
- Spécification : §0 inchangé ; l'état de l'en-tête devient « Réalisé le … (lots L1-L5) » ; chiffres mesurés reportés (§6, §11.3).
- Registre `ARCHITECTURE_ET_DECISIONS.md` §4.2 : D18 et D22 « réalisés » ; §3 : règles de gestion des quatre états.
- `PLAN_AND_REVIEW.md` : T77 `TERMINÉE` (ou `EN COURS` avec l'écart), ligne T77 du §4.1 mise à jour, journal §8.
- `CHOIX_A_REVOIR.md` : nouvelle section T77 avec chaque choix fait par l'agent (au moins : remise à zéro hors test sans changement
  d'état ; Renovate laissé finir son passage à l'entrée en Pause).
- Compte rendu à l'utilisateur en français : ce qui est fait, prouvé, non prouvé, fichiers modifiés, dernière ligne de `./check_all.sh` ;
  `git log @{u}..` vide.
- Ensuite seulement : la place disque d'une production longue (spécification §11.3) se décide avec l'utilisateur, à partir d'une
  journée de mesure en Production avec au moins une PR réelle.

**Réponses de l'utilisateur (27/10 au soir)**
1. Les lots **s'enchaînent** sans nouvelle demande (*« tu peux enchaîner »*).
2. **Preuve réelle de la fin d'installation en Pause : faite par l'utilisateur** pendant sa campagne de mise en service (T38) ;
   `PLAN_AND_REVIEW.md` §4.3, ligne U6. **L'agent le lui rappelle quand il demande ce qu'il reste à faire.** T77 reste `EN COURS` sur ce
   seul point tant qu'elle n'est pas faite.
