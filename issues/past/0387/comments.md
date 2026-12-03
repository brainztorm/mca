## 2026-11-22 08:05 — Antigravity (ouverture et accord d’exécution)

Mesure initiale réalisée sur MacStudio1 (Apple M3 Ultra, 32 cœurs) : `code/tests/test_plateforme.sh` > 600 s (blocage mort de 60,0 s à la ligne 781 + > 457 s sur 1 cœur pour les 155 cas `PYDIAG`), `code/tests/test_governance_verify.sh` 383,6 s (~330 s de `git clone http://10.0.0.1/...` en timeout dans `switch_essai`), `code/tests/test_setup.sh` 320,5 s (copies répétées de faux binaires scannés 145–204 ms par `syspolicyd`), `code/tests/test_gitops_prepare.sh` 269,2 s (réécriture des 10 wrappers à chaque appel de `services_fixture`).

L’utilisateur valide l’Option A (accélération purement dans les 4 scripts de tests, sans changement système macOS), l’Option 1 (accélérer `bin/check_all.sh` avant de valider et fusionner MCA-384), l’ouverture d’MCA-387 et l’exécution des lots 1 à 5 sur la branche `mca-387-accelerer-check-all`.

## 2026-11-22 08:47 — Antigravity (lots 1 à 5 terminés et vérifiés, en attente d’accord de fusion)

Tous les lots de `plan.md` ont été exécutés, vérifiés, commités et poussés sur la branche `mca-387-accelerer-check-all` (aucune fusion faite dans `main`, aucune modification du code produit ni des réglages macOS) :

- **Lot 1** (`9872865e`, `code/tests/test_governance_verify.sh`) : doublage `governance_diff_run() { :; }` dans `switch_essai`. Vérifié : `shellcheck` + `bash -n` OK ; `code/tests/test_governance_verify.sh` **383,6 s → 21,4 s** (`RC=0`, `TOUS LES CONTRÔLES DE VÉRIFICATION DE LA GOUVERNANCE RÉUSSISSENT`).
- **Lot 2** (`93aff95f`, `code/tests/test_plateforme.sh`) : `MCA_TEST_SANS_GUIDE=1` pour supprimer le blocage mort de 60 s sur `jeton sans MCA_GUIDE_JETON` tout en gardant les invites strictes sur les appels guidés + parallélisation des 155 cas `PYDIAG` (jusqu’à 12 workers isolés partageant les 17 faux binaires en lecture seule). Vérifié : `shellcheck` + `bash -n` OK ; `code/tests/test_plateforme.sh < /dev/null` **> 600 s → 131,5 s** (`RC=0`, `155 cas, 78 identifiants observés`, `TOUS LES TESTS DE platform_mca.sh RÉUSSISSENT`).
- **Lot 3** (`32280095`, `code/tests/test_setup.sh`) : partage des faux binaires par liens symboliques (`ln -sf`, même inode) pour éviter les scans `syspolicyd` répétés. Vérifié : `shellcheck` + `bash -n` OK ; `code/tests/test_setup.sh` **320,5 s → 137,9 s** (`RC=0`, `TOUS LES TESTS DE setup_mca.sh RÉUSSISSENT`).
- **Lot 4** (`17db826b`, `code/tests/test_gitops_prepare.sh` et `code/tests/test_gitops_prepare_parts.py`) :
  - `code/tests/test_gitops_prepare.sh` : pré-création parent des faux binaires de cache et du dispatch `#!<python>` partagé (1 seul inode, sans sous-shell `/bin/bash` ni `dirname`), raccourci bash pur pour `crane`/`sleep`/`container` (`system status` / `image inspect`), et imports paresseux (`os.path`, `re`, `signal`) dans `service/external.py`.
  - `code/tests/test_gitops_prepare_parts.py` (partie `cli-lan` de `test_gitops_prepare.sh`, également jouée dans `MODULES_PYTHON`) : partage d’un unique binaire exécutable en `setUpClass` via liens symboliques dans `CaptureCliTests.fixture` (au lieu de recréer 14 scripts `#!python3` par sous-test).
  - Vérifié : `shellcheck` + `bash -n` OK ; `test_gitops_prepare_parts` **144,6 s → 78,0 s** (`Ran 23 tests in 77.961s, OK`) ; `code/tests/test_gitops_prepare.sh` **269,2 s → 189,3 s** (`RC=0`, `TOUTES LES PARTIES DE GITOPS PREPARE RÉUSSISSENT`).
- **Lot 5 (validation complète)** :
  - `bin/check_all.sh` complet sur `mca-387-accelerer-check-all` : **283,4 s** (4 min 43 s, contre > 600 s avant), `Ran 1916 tests` (`OK (skipped=2)`), `Ran 379 tests` (`OK`), unique échec attendu `code/tests/test_governance.sh` (`Table alignement en échec : import`, déjà corrigé par MCA-384 `4abea3ef`).
  - `bin/check_all.sh` complet sur un clone temporaire `/tmp` combinant `mca-387-accelerer-check-all` + `origin/mca-384-sonarqube-day0` (`4abea3ef`) : **288,6 s** (4 min 49 s), **`EXIT=0`**, **`TOUS LES CONTRÔLES SONT VERTS`**, `Ran 1916 tests` (`OK (skipped=2)`), `Ran 379 tests` (`OK`), zéro flocon à concurrence par défaut (32 cœurs). Clone temporaire supprimé.

En attente de l’accord explicite de l’utilisateur pour fusionner `mca-387-accelerer-check-all` et `origin/mca-384-sonarqube-day0` dans `main`, puis clôturer `0387` et `0384` dans `issues/past/`.

## 2026-11-22 08:49 — Antigravity (fusion et clôture)

Accord explicite de l’utilisateur (« oui »). Branche `mca-387-accelerer-check-all` fusionnée dans `main` (`2c002b60`), suivie de `origin/mca-384-sonarqube-day0` (`3bf4719b`). Étiquette `in progress` retirée et fiche prête pour déplacement dans ``past/``.
