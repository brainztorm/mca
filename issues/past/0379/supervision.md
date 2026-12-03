# Superviser la réalisation d'MCA-379 par lots

Ce document donne les deux mandats de reprise, leurs points d'arrêt et les preuves que le superviseur vérifie avant de proposer la clôture. La spécification technique est dans `plan.md` §6.

## 1. Point de départ

| Travail déjà rendu | Résultat acquis |
|---|---|
| Lots A, B et C sur `mca-379-uat-mcs-ui` | Témoin à quatre états de référence, publication séparée des réparations et parcours de console. Reprise C vérifiée à `2ea7956a7ca740cda75cb1a2e0760a4827019df9`. |
| Ouverture du lot D à ce SHA, sur MacStudio2 | `bin/check_all.sh` vert (1 780 tests Python, deux sauts expliqués, 360 tests d'écran). Préflight navigateur GO. |
| Essai continu, PR de sécurité 2 | `NON CONCLUANT`, code 3. La ligne I.1 du journal raconte un doublon. Les relevés prouvent un échec Playwright et la mesure indépendante donne 1/2/1/1. Le premier correctif touche `app.js` et `lib.js`, le second `lib.js`. Seul le préfixe du digest candidat est enregistré. |
| Sortie et état laissé par cet essai | Atelier sur `main` à `2cd7b3224a6b6753ab93f74b7141893dee7dfbf7`, seul distant `origin`, plateforme, démon et oMLX arrêtés. Gouvernance sur `self` après l'échec SSH vers le master initial. `--verify` à 0 avec réserves, dont les noms du Mac. |

Le détail de l'essai est au fil à `8443e68`. Les anciens prompts des lots A à D se consultent dans Git à `20fee75`. Le mandat courant commence au §3. Les numéros de PR et de pipelines, SHA de l'application, digests et durées du 19/11 ne sont jamais des constantes de la recette.

## 2. Transmission

| Mandat | Prérequis | Remise attendue |
|---|---|---|
| Reprise hors cluster (§3) | Accord explicite de l'utilisateur pour implémenter `plan.md` §6.1 et §6.2 depuis `2ea7956` | SHA corrigé poussé sur la branche, résultats ciblés et fil sur `main`. |
| Nouvel essai du lot D (§5 et §6) | Reprise vérifiée par le superviseur (§4), accord de l'utilisateur nommant le SHA corrigé, l'atelier et les gestes temporaires | Journal d'une exécution, preuves par critère, état restitué et verdict. |

L'utilisateur peut transmettre le mandat dans une session directe. L'exécuteur travaille seul au premier plan et signe de son vrai nom et de son vrai modèle. Un éventuel mandat de délégation s'obtient séparément. L'accord précédent pour l'essai à `2ea7956` est consigné au fil avec son résultat.

Pour chaque mandat, lire `AGENTS.md`, `PROJECT_RULES.md` §4 et le ticket sur `main`. Utiliser deux clones appartenant à l'exécuteur, l'un pour `mca-379-uat-mcs-ui`, l'autre pour `main`. Si la session est nouvelle, créer les siens, par exemple dans le même shell :

```bash
export PATH="/opt/homebrew/bin:/usr/local/bin:$PATH"
BASE=$(mktemp -d /tmp/mca379-exec.XXXXXX)
CODE="$BASE/code"
TICKET="$BASE/ticket"
git clone --branch mca-379-uat-mcs-ui https://github.com/brainztorm/mca.git "$CODE"
git clone --branch main --single-branch https://github.com/brainztorm/mca.git "$TICKET"
```

Noter les chemins absolus. Dans chaque nouvel appel shell, rétablir `PATH` et les variables nécessaires avec les valeurs réellement relevées. Dans les deux clones, vérifier la branche, l'amont, `git pull --ff-only` et `git status --short`. Une divergence avec le SHA convenu arrête le mandat avant toute modification. Le ticket reste sur `main`. Suivre `commit-and-push` pour les commits, y compris à un arrêt. Aucun mandat de ce document n'autorise une fusion.

## 3. Prompt de la reprise hors cluster

```text
Tu es l'exécuteur d'MCA-379. Travaille seul au premier plan sur MacStudio2. Le message de lancement doit donner l'accord pour la reprise hors cluster de plan.md §6.1 et §6.2, y compris la préparation locale des dépendances de test dans ton clone. Le ticket est dans le dépôt GitHub brainztorm/mca, sur main. Reprends les clones et la préparation du §2 de supervision.md. Au premier appel, vérifie python3 -c 'import sys; print(sys.executable, sys.version.split()[0]); assert sys.version_info >= (3, 11)'. Vérifie dans le clone de code que git rev-parse HEAD vaut 2ea7956a7ca740cda75cb1a2e0760a4827019df9.

Lis issue.md, design.md, plan.md §1 et §6 et le compte rendu du 19/11 à 20:52 dans comments.md. Tes entrées de travail sont le code de cette branche et les faits déjà vérifiés. La PR 2 et ses paquets ont été retirés. Tu peux construire des rapports de test hors ligne à partir de leur format. Marque-les comme simulés.

Suis les sept points du §6.1. À I.1, affiche ce que la condition sait. À I.3, rapproche l'assertion de préproduction et le geste rejoué sur le même commit. Relis le rapport et les PNG dans Forgejo avant le nettoyage et publie aussi la raison d'un échec. Relève séparément les deux digests complets. Le projet de démonstration garde sa vraie PR Renovate et ses vrais correctifs IA. Les assertions protégées, les autres recettes et le budget de trois tentatives gardent leur portée.

Vérifie les cas du §6.2 à partir de l'entrée normale du kit et de la console. Depuis le clone de code, lance les contrôles du §4 qui couvrent tes modifications. Le test du nouveau pilote utilise Chromium sur une application locale jetable. Note les commandes et leurs résultats. Arrête-toi si le code contredit une hypothèse du plan et décris précisément laquelle. Ce mandat s'effectue entièrement dans tes clones.

Pousse le travail sur mca-379-uat-mcs-ui. Ajoute le compte rendu et le SHA complet dans comments.md du clone de main, vérifie les règles et pousse. Rends le SHA proposé pour la recette, les fichiers touchés et la preuve de chaque résultat. L'essai réel relève du mandat suivant.
```

## 4. Vérification de la reprise

Dans son propre clone, le superviseur vérifie le diff depuis `2ea7956`, les résultats du §6.2 et les chemins réellement modifiés. Commandes ciblées depuis la racine du code :

```bash
export PATH="/opt/homebrew/bin:/usr/local/bin:$PATH"
git diff --check 2ea7956..HEAD
git diff --stat 2ea7956..HEAD
PYTHONPATH=code/tests python3 -m unittest test_mcs_ui_proof test_console_scenario test_console_moteur test_console_deroule test_console_chapitres
node --check code/mca/acceptance/mcs_ui_driver.js
MCA_MATRICE_UI=1 PYTHONPATH=code/tests python3 -m unittest test_mcs_ui_proof.PiloteReel
bash code/tests/test_recette_helpers.sh
bash -n bin/acceptance_mca.sh
shellcheck bin/acceptance_mca.sh
python3 code/mca/tools/check_project_rules.py
```

Les suites touchées doivent rendre `OK`, le kit `LES TESTS DU KIT DE RECETTE RÉUSSISSENT`, les analyses de syntaxe le code 0 et le contrôle des règles `CONFORMES`. La commande dédiée à `PiloteReel` doit exécuter ses deux observations sur MacStudio2 et rendre `OK` sans saut. Le superviseur lit les assertions des cas négatifs. Le cas simulé « rouge sur l'aperçu seulement » doit nommer ce test. Le cas « CI a mesuré deux, Chromium a mesuré un » doit conserver les deux comptages au même SHA. Le cas « même préfixe, digests différents » doit échouer. Une livraison avec une seule réparation doit pouvoir produire le diagnostic avant « Quitter le test ». Le nominal doit encore exiger les deux réparations et les quatre captures relues. Le résultat de cette revue et le SHA complet vont au fil. Les simulations valident la collecte et le verdict. Seul le §6 peut prouver la démonstration réelle.

## 5. Prompt du nouvel essai

```text
Tu es l'exécuteur du nouvel essai du lot D d'MCA-379. Travaille seul au premier plan sur MacStudio2. Le message de lancement doit donner le SHA complet validé au §4 et l'accord pour ce seul essai sur /Users/fire/code/projects/arm/mca-studio2, cluster mca-studio2. Le périmètre couvre le contrôle complet d'ouverture, le démarrage temporaire du démon container, d'oMLX et de la plateforme, le suivi temporaire de self si nécessaire, le cache, la réinstallation de l'infra, la sortie automatique et la restitution. L'ajustement de duree_min dépend du succès complet. Un éventuel second essai se limite au cas précis de plan.md §6.3 point 4 et à l'accord donné.

Prends les clones du §2. Lis issue.md, plan.md §6, la vérification de reprise au fil, AGENTS.md §2, la procédure cluster-health et docs/manuals/administrator/controller-short-cycle.md. Définis SHA_RECETTE avec la valeur de l'accord. Suis les étapes du §6 de supervision.md dans l'ordre. Reprends PATH à chaque appel shell. Un écart dans la preuve entraîne le relevé des pièces puis la restitution. Ne cherche pas une nouvelle PR ni un correctif manuel.

Consigne les neuf critères dans comments.md sur main, avec le verdict, le SHA du banc et l'état effectivement rendu. Les cases d'issue.md relèvent du superviseur. Pousse les modifications autorisées et vérifie la propreté des clones. Rends la main à la fin de ce mandat.
```

## 6. Conduite du nouvel essai

1. **Ouvrir sur le bon code.** Vérifier `scutil --get LocalHostName` (`MacStudio2`), `git -C "$CODE" rev-parse HEAD` (exactement `$SHA_RECETTE`) et le Python Homebrew ≥ 3.11 dans le shell qui exécutera le contrôle. Noter `container system status`. Si le démon est arrêté, démarrer le démon seul avec `container system start`. Laisser le sélecteur de `test_gitops_yaml` prendre l'image exacte si elle est présente. Si seules plusieurs anciennes images sont disponibles, la solution vérifiée au premier essai est `local/mca-controller:src-2b6ef9b3885ad0e6` avec le code du clone monté par le test. Utiliser cette solution seulement si `container image list --quiet` confirme sa présence et si le Dockerfile du contrôleur et son verrou Python sont identiques à ceux de `2ea7956`. Dans ce cas, ajouter dans le sous-shell ci-dessous la ligne `export MCA_TEST_CONTROLLER_IMAGE=local/mca-controller:src-2b6ef9b3885ad0e6` après le `cd`. Une sélection non résolue arrête le contrôle.

```bash
(
  export PATH="/opt/homebrew/bin:/usr/local/bin:$PATH"
  cd "$CODE" || exit 1
  test "$(git rev-parse HEAD)" = "$SHA_RECETTE" || exit 1
  python3 -c 'import sys; print(sys.executable, sys.version.split()[0]); assert sys.version_info >= (3, 11)' || exit 1
  D=$(mktemp -d /tmp/mca379-D.XXXXXX) || exit 1
  RC=0
  MCA_ETAT_FICHIER="$D/state.json" bin/check_all.sh > "$D/check.log" 2>&1 || RC=$?
  printf 'EXIT=%s  %s\n' "$RC" "$D/check.log"
  grep -E 'ÉCHEC|VERTS|^Ran |^OK|^FAILED' "$D/check.log"
  test "$RC" -eq 0 && grep -Fq 'TOUS LES CONTRÔLES SONT VERTS' "$D/check.log"
)
```

   Exiger le succès du sous-shell, le bilan Python et les tests d'écran exécutés. Expliquer les sauts, dont la matrice réelle déjà prouvée au lot A. À l'échec, arrêter le démon si on l'a démarré, noter le résultat et rendre la main. Le fichier d'état jetable et l'éventuelle image de test sont propres à ce sous-shell.

2. **Relever l'atelier avant de le modifier.** Dans `/Users/fire/code/projects/arm/mca-studio2`, exiger `git status --short` vide, branche `main`, HEAD égal à `git rev-parse origin/main`, seul distant `origin` à `forgejostudio:fire/mca.git`. Noter les valeurs exactes et la sortie de `bin/platform_mca.sh status`. Vérifier que la branche locale `mca-379-uat-mcs-ui` et le distant `github` sont disponibles pour un usage temporaire. Conserver l'état initial d'oMLX (application, écoute locale et écoute sur l'adresse des VM). Relever l'espace par `df -h /System/Volumes/Data` et le diagnostic par `bin/platform_mca.sh diagnose`. Pour la suite de l'essai, toute sortie passe par l'étape 6.
3. **Démarrer et déployer.** Utiliser `bin/platform_mca.sh start --for-pause`. Vérifier que l'atelier cible `mca-studio2-context`. Pour oMLX, HTTP 200 ou 401 sur `http://127.0.0.1:8000/v1/models` et `http://192.168.64.1:8000/v1/models` établit la joignabilité. Si nécessaire, `open /Applications/oMLX.app`, puis `/Applications/oMLX.app/Contents/MacOS/omlx-cli restart` si l'écoute reste locale. Relever `bin/mca-init-day0-kiac_mca.sh --governance-status` et le master suivi. Si l'atelier est slave, `bin/mca-init-day0-kiac_mca.sh --governance-follow self` doit rendre GO. Vérifier le diagnostic en fonctionnement. Ajouter le distant temporaire avec `git remote add github https://github.com/brainztorm/mca.git`, puis `git fetch --no-tags github mca-379-uat-mcs-ui` et `git switch -c mca-379-uat-mcs-ui --track github/mca-379-uat-mcs-ui`. Vérifier le SHA exact avant de toucher au cache. Les lectures réseau Git de l'atelier utilisent uniquement ce distant temporaire. Reconstruire le cache avec `bin/offline_images_download_script_kiac_mca.sh`. Exécuter `CONFIRM_REINSTALL_INFRA=mca-studio2 bin/mca-init-day0-kiac_mca.sh --reinstall-infra-repo` (GO), `--finalize` si l'outil le demande, puis `bin/mca-init-day0-kiac_mca.sh --verify` (0). Inscrire les réserves réellement émises.
4. **Préflight et lancement.** Exiger `bin/acceptance_mca.sh mcs-ui-proof --check` à 0 avec `PRÉFLIGHT MCS + UI : GO`. Depuis l'atelier, dans le même appel shell, enregistrer la sortie et le code de la console :

```bash
export PATH="/opt/homebrew/bin:/usr/local/bin:$PATH"
cd /Users/fire/code/projects/arm/mca-studio2 || exit 1
mkdir -p .local/state || exit 1
L=$(mktemp .local/state/mca379-D.XXXXXX) || exit 1
DEBUT=$(date +%s)
RC=0
bin/console_mca.sh recette quick-start-mcs-ui --fil --repondre-oui > "$L" 2>&1 || RC=$?
printf 'EXIT=%s  secondes=%s  journal=%s/%s\n' "$RC" "$(($(date +%s) - DEBUT))" "$PWD" "$L"
```

5. **Lire l'exécution qui vient de finir.** Noter le dossier exact de session, les codes de la commande de preuve et de la console, le tableau par SHA avec son assertion CI, le lien de l'issue et la relecture des quatre PNG, les deux digests et le pod prêt. Rapprocher les durées des tentatives des horodatages des commentaires de la PR et la durée de la preuve des événements d'action. Les numéros et mesures proviennent de cette session uniquement. Pour un succès, exiger code console 0, `Verdict : OK` et `QUICK START MCS + UI : PREUVE CONFORME`. En cas d'écart, reporter le motif exact, les faits acquis et les valeurs manquantes. La sortie MCS retire les données de Forgejo. Les seules pièces locales prévues sont les journaux texte et relevés standard. Vérifier l'absence de `.local/state/mcs-ui-proof`.
6. **Restituer selon les gestes effectivement engagés, y compris après un échec.** Si l'atelier a changé de branche, `git switch main` et vérifier le HEAD initial. Retirer la branche temporaire créée par l'essai avec `git branch -d mca-379-uat-mcs-ui` après avoir vérifié sa tête et son amont, puis `git remote remove github` si l'essai l'a ajouté. Si la modification du cache ou de l'infra a commencé, refaire le cache et la réinstallation à ce HEAD par les commandes de l'étape 3, puis `--verify` à 0. Si le rôle initial était slave, tenter `bin/mca-init-day0-kiac_mca.sh --governance-follow "$MASTER_INITIAL"` avec le nom relevé à l'étape 3. En cas d'échec SSH, appliquer le repli sur `self`, vérifier le verdict et l'absence de tunnel, et signaler l'écart. Respecter l'état initial de la plateforme (`CONFIRM_PLATEFORME=1 bin/platform_mca.sh stop` si elle était arrêtée), du service et de l'application oMLX (si lancés pour l'essai, arrêter le service par `/Applications/oMLX.app/Contents/MacOS/omlx-cli stop`, quitter l'application et vérifier l'écoute) et du démon (`container system stop` si nécessaire). Vérifier branche, SHA, arbre propre, distant unique, rôle final et état des services. MacStudio1, les clusters fast, les PVC et les réglages système restent hors du mandat.
7. **Publier.** Seulement après succès complet, y compris la restitution convenue, ajuster `duree_min` dans `code/mca/console/scenarios/quick_start_mcs_ui.toml` à la minute mesurée, lancer `PYTHONPATH=code/tests python3 -m unittest test_console_scenario test_console_chapitres` et pousser sur la branche. À tout verdict, consigner dans `comments.md` les preuves effectives, les réserves et le bilan des neuf cases. Contrôler les règles et pousser sur `main`. Vérifier dans chacun des deux clones `git status --short` et `git log @{u}..` vides. Le contrôle complet final est du ressort du superviseur.

## 7. Décision du superviseur

| Cases d'`issue.md` | Sources à confronter |
|---|---|
| 1 et 9. Accès console, modes, sortie et anciens parcours | Tests ciblés d'accès et de chargement, déroulé du mode réellement joué, retrait du projet et état final. Distinguer couverture automatique et observation en continu. |
| 2 et 3. Départ et réparation unitaire | Référence vulnérable, tests verts et une ligne persistante, PR de sécurité, pipeline de régression, SHA de la correction publiée et retour au vert avec la nouvelle dépendance. |
| 4 et 5. Origine et réparation du doublon | Quatre états sur la même PR. À l'état intermédiaire précis, tests verts, assertion CI de comptage et mesure 2/2/2 (envois réussis, avant, après). Après le second correctif, suite verte et 1/1/1. |
| 6. Rapports | Assertions et résultats associés à leur pipeline et à leur SHA, constat de l'IA, URL et quatre captures relues dans Forgejo avant la sortie. |
| 7. Promotion | Validation, retrait OSV, PR fusionnée par MCA, deux digests complets égaux et production prête. |
| 8. Exécution continue | Deux correctifs IA publiés sur la PR suivie, budget de tentatives respecté, déroulé autonome, preuve conforme et verdict final. |

Une case partiellement prouvée reste ouverte. À la validation finale seulement, appliquer `AGENTS.md` §3 au SHA proposé à la fusion. La clôture suit `issue-workflow` et toute fusion exige l'accord explicite de l'utilisateur.

## 8. Reprise ciblée du harnais après l'essai du 20/11

Après le verdict `NON CONCLUANT` au SHA `c747bca1e7f3c892ea43490b0a9cbba2ab576eae` (fil à `1f22ffc`), deux défauts isolés du harnais (`plan.md` §6.4) se corrigent hors cluster avant un nouvel essai du lot D :

- **Point de départ** : branche `mca-379-uat-mcs-ui` à `c747bca1e7f3c892ea43490b0a9cbba2ab576eae` ; aucun accès au cluster ni à `/Users/fire/code/projects/arm/mca-studio2` ; aucun fichier protégé touché (`ui_quickstart.py` compris).
- **Contrôles exigés** (mêmes commandes ciblées qu'au §4 depuis la racine du clone de code, avec `git diff --check c747bca1..HEAD` et `git diff --stat c747bca1..HEAD`) :
  - `PYTHONPATH=code/tests python3 -m unittest test_mcs_ui_proof test_console_scenario test_console_moteur test_console_deroule test_console_chapitres` → `OK` (`skipped=1` attendu)
  - `MCA_MATRICE_UI=1 PYTHONPATH=code/tests python3 -m unittest -v test_mcs_ui_proof.PiloteReel` → `OK` sans saut
  - `bash code/tests/test_recette_helpers.sh` → `LES TESTS DU KIT DE RECETTE RÉUSSISSENT`
  - `node --check code/mca/acceptance/mcs_ui_driver.js`, `bash -n bin/acceptance_mca.sh`, `shellcheck bin/acceptance_mca.sh` → code 0
  - `python3 code/mca/tools/check_project_rules.py` → `CONFORMES`
- **Remise attendue** : un commit poussé sur `mca-379-uat-mcs-ui` (nouveau SHA de recette), compte rendu sur `main`, `git status --short` et `git log @{u}..` vides dans les deux clones. Le superviseur vérifie ce SHA avant de préparer l'accord du nouvel essai du lot D (§5 et §6).
