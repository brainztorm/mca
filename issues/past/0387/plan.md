Plan d’exécution d’MCA-387 : accélérer `bin/check_all.sh` en corrigeant quatre goulets d’étranglement dans les scripts de tests shell sans réduire la couverture.

## 1. Périmètre et règles
- Branche d’implémentation : `mca-387-accelerer-check-all` (créée depuis `main`).
- Fichiers touchés : uniquement les 4 scripts de tests shell listés ci-dessous (aucun code produit modifié, aucun réglage macOS modifié).
- Chaque lot vérifié (test + `shellcheck` + mesure avant/après) donne lieu à un commit `MCA-387 : …` poussé aussitôt sur la branche.
- Aucune fusion dans `main` sans l’accord explicite de l’utilisateur.

## 2. Lots
### Lot 1 — `code/tests/test_governance_verify.sh`
- Dans `switch_essai`, définir `governance_diff_run() { :; }` (même principe que `code/tests/test_governance.sh`) afin d’éviter les appels réels `git clone http://10.0.0.1/ci-admin/infra-gitops.git` en timeout de 30 s.
- Contrôle : `code/tests/test_governance_verify.sh` et `shellcheck code/tests/test_governance_verify.sh`.

### Lot 2 — `code/tests/test_plateforme.sh`
- Dans `avec_entrees`, accepter une liste explicite d’invites (ou l’option non guidée ne demandant que `Jeton : `) pour supprimer le blocage mort de 60 s sur `jeton sans MCA_GUIDE_JETON` tout en gardant la vérification stricte des deux invites `connecté… ` pour les cas guidés.
- Dans le bloc `PYDIAG`, paralléliser l’exécution des 155 cas `diagnose --json` sur un pool de workers (`ThreadPoolExecutor`, plafonné à 12 workers) avec un dossier de travail isolé par slot de worker et partage en lecture seule des 17 faux binaires déjà validés par macOS. Conserver l’ensemble des assertions et la vérification de `diag.IDS`.
- Contrôle : `code/tests/test_plateforme.sh < /dev/null` et `shellcheck code/tests/test_plateforme.sh`.

### Lot 3 — `code/tests/test_setup.sh`
- Créer une seule fois les faux binaires (`$FAKES/brew-simple`, `$FAKES/*`, `$TMP/oMLX-template/oMLX.app/Contents/MacOS/omlx-cli`) et les exposer par liens symboliques dans `$OUTILS`, `$TMP/brew/bin`, `$MCA_BREW_PREFIX/bin` et `oMLX.app/Contents/MacOS/omlx-cli` (tout en copiant `Info.plist` pour `app_omlx`), afin de réutiliser le même inode et d’éviter les scans `syspolicyd` répétés.
- Contrôle : `code/tests/test_setup.sh` et `shellcheck code/tests/test_setup.sh`.

### Lot 4 — `code/tests/test_gitops_prepare.sh`
- Créer une seule fois les 10 scripts wrappers exécutables (`kiac`, `kubectl`, `container`, `sudo`, `curl`, `open`, `helm`, `crane`, `sleep`, `python3`) au niveau du lanceur parent (avant le fork des 10 parties), lisant le chemin du dispatcher dans une variable d’environnement par partie, au lieu de les réécrire et `chmod 0o755` à chaque appel de `services_fixture`.
- Contrôle : `code/tests/test_gitops_prepare.sh` et `shellcheck code/tests/test_gitops_prepare.sh`.

### Lot 5 — Validation complète et préparation MCA-384
- Lancer `bin/check_all.sh` complet sur `mca-387-accelerer-check-all` et relever la durée totale.
- Sur un clone temporaire dans `/tmp` combinant `mca-387-accelerer-check-all` et `origin/mca-384-sonarqube-day0` (`4abea3ef`), vérifier que `bin/check_all.sh` complet passe 100 % au vert (`EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`) et relever sa durée.
- Rendre compte à l’utilisateur et demander son accord explicite avant toute fusion dans `main`.
