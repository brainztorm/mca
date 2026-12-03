# Plan — « Démarrer » proposé dès que la plateforme est arrêtée

Ce document dit ce qu'il faut faire pour réaliser la correction d'MCA-351 (`design.md` §2), dans quel ordre, dans quels fichiers,
et comment on prouve que c'est fait ; `supervision.md` dit qui le fait et comment on le vérifie. Rien n'est réalisé sans le feu vert
de l'utilisateur (`AGENTS.md`, règles n° 1 à 3).

## 1. Ce que fait ce plan, et ce qu'il ne fait pas

Fait :

- le relevé d'état (`status`) regarde d'abord les machines virtuelles du cluster (`design.md` §2.1) ;
- l'essai de l'API devient une seule requête bornée à 5 s, `kubectl get --raw /readyz` (`design.md` §2.2) ;
- les tests, vus en échec sans la correction (`design.md` §2.5) ;
- la documentation de `status` (`design.md` §2.7) ;
- l'essai réel sur le cluster de test (troisième case d'« Attendu »).

Ne fait pas (`AGENTS.md`, règle n° 4 : ce qui marche d'abord) :

- `design.md` §2.3, le relevé de la gouvernance sur la branche d'MCA-310 : avec les deux corrections ci-dessus, le relevé de cette
  branche tient en 6 s environ sur une plateforme arrêtée (moins d'une seconde pour les machines, 5 s au plus pour l'essai de la
  gouvernance), sous les 20 s de la console. L'économie de ces 5 s reste à MCA-310 ;
- `design.md` §2.6, le texte « arrêtée (Mac redémarré ?) » : il reste tel quel ; il ne gêne pas « Démarrer » ;
- la vérification lancée hors du dossier d'installation (`design.md` §5) : aucun changement de code.

## 2. Ordre de réalisation

### 2.1 Les tests d'abord : `code/tests/test_plateforme.sh`

1. Faux `kubectl` (sa fonction `down`, ligne 78 ; son entrée `"get --raw "*)`, ligne 129) :
   - une entrée `"get --raw /readyz") down; echo ok ;;`, placée **avant** l'entrée générale `"get --raw "*)`. Cette dernière répond
     toujours, sans regarder si l'API est joignable : sans l'entrée nouvelle, l'essai de l'API réussirait toujours et les cas
     « cluster arrêté » qui existent déjà changeraient de sens ;
   - une attente simulée, seulement quand le fichier `$F/api-lente` existe : `down()` attend le nombre de secondes écrit dans ce
     fichier avant d'échouer, comme le vrai `kubectl` attend une API éteinte. Les cas existants ne créent pas ce fichier : leur durée
     ne change pas.
2. Trois cas nouveaux, dans la partie « etat », juste après le cas « etat sans cluster ni fichier » (ligne 179) :
   - **A — machines arrêtées, sans fichier d'état du Mac** : `reset; : > "$FAKE/vms"; echo 4 > "$FAKE/api-lente"`, puis
     `pf status --json`, durée mesurée avec `SECONDS`. Attendu : `etat` = `coupure`, `dernier_etat` nul, `source` = `mac`, moins de
     3 s, et aucune ligne `kubectl` du journal `$APPELS` autre que `kubectl config …` (aucun appel au cluster) ;
   - **B — machines arrêtées, fichier d'état du Mac tel qu'Arrêter l'écrit** (`arretee: true`, `par: "Arrêter"`, `etat: "pause"` :
     la forme que vérifie le cas « stop : état noté », ligne 233). Attendu : `etat` = `arretee`, `source` = `mac`, aucun appel au
     cluster ;
   - **C — machines en marche, API muette, sans fichier** : `reset; touch "$FAKE/api-down"`. Attendu : `etat` = `inconnu` (inchangé),
     et **un seul** appel au cluster dans le journal :
     `kubectl --context mca-cluster-context --request-timeout=5s get --raw /readyz`.

   Le cas existant « etat sans cluster ni fichier : « état inconnu » » reste tel quel : `reset` y met les machines en marche, et
   c'est le seul cas où `inconnu` reste possible.
3. Preuve que les cas A, B et C échouent avec l'ancien script (`.claude/rules/checks-and-tests.md`, MCA-179) : une copie jetable du
   dépôt au commit de départ (`git archive`), le nouveau `test_plateforme.sh` copié dedans et lancé là. Attendu : une ligne `KO` pour
   chacun des trois cas et `ÉCHEC` à la fin. Le test recopie lui-même les scripts dans un dossier jetable et met ses faux outils en
   tête du `PATH` : l'ancien script n'atteint jamais le vrai cluster.

### 2.2 Le code

1. `bin/mca-init-day0-kiac_mca.sh`, `api_repond` (ligne 277) devient
   `kubectl --context "$CTX" --request-timeout=5s get --raw /readyz >/dev/null 2>&1`, avec ce commentaire : une seule requête, sans
   découverte de l'API, donc 5 s au plus quand l'API ne répond pas (`get nodes` : 25 à 30 s, MCA-351). Ses appelants (`deja_demarree`,
   Arrêter et son attente du cluster, `bin/acceptance_mca.sh:389`) ne changent pas.
2. `bin/platform_mca.sh`, `etat_releve` (ligne 50) :
   - juste après le cas « aucun cluster », lire une fois les machines en marche : `VMS="$(vms_en_marche)"` (`VMS` ajoutée à la
     liste `local`) ;
   - l'essai `if kc get nodes >/dev/null 2>&1; then` devient `if [ -n "$VMS" ] && api_repond; then` : machines éteintes, le cluster
     n'est jamais interrogé ;
   - dans la branche du fichier du Mac, la ligne qui donne `inconnu` devient
     `[ -n "$DERNIER" ] || [ "$E" = "arretee" ] || [ -z "$VMS" ] || E="inconnu"` : machines éteintes, jamais `inconnu` ;
   - la fonction `kc` (6 s par requête) reste, pour les lectures qui suivent un essai réussi ; son commentaire est corrigé
     (« 6 s au plus par appel » est faux : l'option borne chaque requête, pas la commande ; l'essai de l'API est fait par
     `api_repond`).
3. `bin/platform_mca.sh`, `etat_travail` (ligne 89) : `if kc get nodes >/dev/null 2>&1; then` devient `if api_repond; then`.
4. Rien d'autre : ni la console (`code/mca/console/`), ni ses règles, ni son délai de 20 s, ni Démarrer, ni les textes affichés.

### 2.3 Les documents

- `docs/manuals/commands/all-commands.md`, ligne 600, rubrique `status` : « Source : le cluster (réponse en 6 s au plus) » est
  remplacé par ce qui est vrai après la correction : l'état vient d'abord des machines virtuelles du cluster (moins d'une seconde) ;
  éteintes, du fichier d'état du Mac de ce dossier, sans interroger le cluster (`arretee` après Arrêter, sinon `coupure`, jamais
  `inconnu`) ; allumées, du cluster (un seul essai, 5 s au plus) ; `inconnu` seulement si les machines tournent, que le cluster ne
  répond pas et que ce dossier n'a pas de fichier d'état. Ce document est lu par le code : contrôle complet.
- Skill `doc-check` pour le reste. Relevé du 02/11 : aucune autre mention fausse (ligne 574, « relevée sans jamais démarrer le
  cluster », reste vraie).

### 2.4 Contrôle, commit, poussée

- Pendant le travail : `bin/check_all.sh --cible`, qui ne vaut jamais pour un commit.
- Juste avant le commit : contrôle complet (`AGENTS.md` §3). Attendu : `EXIT=0`, « TOUS LES CONTRÔLES SONT VERTS », deux lignes
  `Ran N tests` suivies de `OK`, aucune ligne « SAUTÉS ».
- Un commit, poussé aussitôt : `MCA-351 : relevé d'état, machines d'abord, un seul essai de l'API`.
- Une entrée dans le fil : le commit de départ, les lignes `KO` de l'ancien script, le verdict du test, la dernière ligne du contrôle
  complet.

### 2.5 L'essai réel sur le cluster de test

Prérequis : le code vérifié (§2.1 à §2.4) ; la plateforme du cluster de test EN PAUSE, l'état trouvé ; le bloc « santé du cluster »
vert (skill `cluster-health`). Depuis un clone sans fichier d'état du Mac :

1. Relevé, plateforme en marche : `status --json` → `pause`, source `cluster`, moins de 3 s.
2. Arrêter : `CONFIRM_PLATEFORME=1 bin/platform_mca.sh stop` ; `kiac get clusters` → `mca-cluster 0/2 stopped`.
3. Relevés, plateforme arrêtée, chacun chronométré :
   - avec le fichier qu'Arrêter vient d'écrire dans ce clone → `arretee`, moins de 3 s ;
   - sans fichier (`MCA_ETAT_FICHIER` vers un fichier absent de `/tmp`) → `coupure`, `dernier_etat` nul, moins de 3 s ;
   - le relevé de la console, appelé à part, sans fichier → `coupure`, « demarrer » parmi les gestes actifs, ligne d'état
     « MCA — plateforme : arrêtée … ».
4. L'utilisateur ouvre la console depuis ce clone, sans fichier d'état : il voit la plateforme arrêtée et « Démarrer » actif, lance
   Démarrer et tape le mot de passe du Mac s'il est demandé. Attendu : « GO : la plateforme est démarrée (pause) ».
5. Retour à l'état trouvé : `status` → EN PAUSE ; bloc « santé du cluster » vert ; fichier jetable de `/tmp` effacé.
6. Une entrée dans le fil : chaque relevé (commande → résultat, durée), ce qu'a vu l'utilisateur, l'arrêt et le redémarrage
   (modification temporaire annulée, MCA-91).

### 2.6 Clôture

- Cases d'« Attendu » cochées, chacune avec sa preuve du fil ; étiquette `in progress` retirée ; issue déplacée dans `past/` (un
  commit qui ne fait que déplacer).
- Fusions proposées, jamais lancées sans l'accord de l'utilisateur : cette branche dans `main` ; puis, pour la console du dossier
  d'MCA-310, `main` dans `mca-310-spec` (travail d'MCA-310).

## 3. Fichiers touchés

| Fichier | Pourquoi |
|---|---|
| `code/tests/test_plateforme.sh` | faux `kubectl` (`/readyz`, attente simulée) ; cas A, B et C |
| `bin/mca-init-day0-kiac_mca.sh` | `api_repond` : une seule requête, bornée à 5 s |
| `bin/platform_mca.sh` | `etat_releve` : machines d'abord ; `etat_travail` : `api_repond` |
| `docs/manuals/commands/all-commands.md` | rubrique `status` (document lu par le code) |
| fichiers de l'issue | fil (`comments.md`), cases d'« Attendu » (`issue.md`) |

## 4. Risques et parades

- `/readyz` répond par une erreur tant que l'API n'est pas prête (pendant un démarrage) : l'essai échoue, comme `get nodes`
  aujourd'hui, et Démarrer comme Arrêter attendent déjà dans ce cas. À surveiller pendant l'essai réel : une durée de Démarrer
  proche des 3 min 18 s du 02/11 (`research.md` §6).
- `container` absent, ou moteur arrêté : `vms_en_marche` rend une liste vide, donc « machines éteintes », et l'état est `coupure` ou
  `arretee`. C'est juste : moteur arrêté, machines arrêtées.
- Une seule machine en marche : la liste n'est pas vide, l'API est essayée (5 s au plus) ; le comportement d'aujourd'hui est gardé.
- Branche d'MCA-310 après le report de `main` : environ 6 s (§1).
