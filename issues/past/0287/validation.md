# Validation d'MCA-287

Cette preuve concerne le garde-fou de complétude des contrôles statiques shell. Aucun script inventorié n'est exécuté par ce garde-fou.

## Reproduction du défaut et correction

Le dépôt contient 26 scripts `.sh` suivis sous `bin/` et `code/`. Avant l'inscription de `code/images/mca-browser-install.sh`, le nouveau module exécuté sur le dépôt réel donne `Ran 18 tests`, un échec, avec le diagnostic `scripts suivis absents de SCRIPTS : code/images/mca-browser-install.sh`. Les 17 tests de fixtures passent déjà. Journal local : `/tmp/mca287-red.yTF4Xv`.

Après cette inscription et celle du module Python dans `MODULES_PYTHON`, la même commande donne `Ran 18 tests in 1.174s`, `OK`, code 0. Journal : `/tmp/mca287-green.wL5a86`.

```bash
env PATH="$PWD/.local/venv-console/bin:/opt/homebrew/bin:$PATH" PYTHONPATH=code/tests python3 -m unittest -v test_shell_inventory
bash -n bin/check_all.sh code/images/mca-browser-install.sh
shellcheck bin/check_all.sh code/images/mca-browser-install.sh
```

Les deux contrôles statiques rendent le code 0 sans avertissement. L'installateur du navigateur n'a nécessité aucune modification et n'a jamais été exécuté sur le Mac.

## Cas réellement exercés

Les fixtures sont de vrais dépôts Git jetables : dépôt conforme ; nouvel oubli suivi après un commit ; nouveau test shell ajouté à l'index avant le premier commit ; retrait d'une inscription ; correction par inscription ; chemin entre guillemets contenant des espaces ; archives et fichiers locaux, ignorés ou non suivis exclus ; répertoire dont le nom finit par `.sh` exclu ; commentaires sans effet sur l'inventaire ; déclaration absente, multiple, inachevée ou dynamique refusée ; chemin invalide ou entrée périmée nommés ; fichier suivi absent du disque ou remplacé par un lien refusé ; erreur Git et index vide refusés. Des marqueurs prouvent que ni le lanceur, ni les scripts, ni une substitution de commande ne sont exécutés.

## Protocole de sensibilité rejouable

Depuis la racine du dépôt, avec le Python existant, exécuter ce bloc. Il copie seulement le module dans deux dossiers temporaires, puis désactive le calcul des oublis dans l'une des copies. Le témoin doit réussir ; le mutant doit échouer sur les assertions attendues, sans erreur d'environnement. Les mini-dépôts sont ceux des mêmes tests, qui appellent la vraie fonction du module chargé. Aucun fichier du dépôt n'est modifié par le protocole.

```python
import os
from pathlib import Path
import subprocess
import sys
import tempfile

source = Path("code/tests/test_shell_inventory.py").read_text(encoding="utf-8")
needle = "missing = sorted(tracked - declared)"
assert source.count(needle) == 1
workspace = Path(tempfile.mkdtemp(prefix="mca287-mutation-"))
for name, content in (("witness", source), ("mutant", source.replace(needle, "missing = []"))):
    root = workspace / name
    root.mkdir()
    (root / "test_shell_inventory.py").write_text(content, encoding="utf-8")
    environment = dict(os.environ, PYTHONPATH=str(root), PYTHONDONTWRITEBYTECODE="1")
    result = subprocess.run(
        [sys.executable, "-m", "unittest", "-v", "test_shell_inventory.ShellInventoryFixtureTests"],
        cwd=root, env=environment, capture_output=True, text=True,
    )
    output = result.stdout + result.stderr
    log = workspace / (name + ".log")
    log.write_text(output, encoding="utf-8")
    assert "Ran 17 tests" in output, output
    if name == "witness":
        assert result.returncode == 0 and output.rstrip().endswith("OK"), output
    else:
        assert result.returncode != 0 and "AssertionError not raised" in output, output
        assert "\nERROR:" not in output and "FAILED (failures=" in output, output
    print(name, "EXIT=" + str(result.returncode), "LOG=" + str(log))
    print("\n".join(output.rstrip().splitlines()[-4:]))
print("Preuve de sensibilité validée")
```

Protocole extrait de ce document et rejoué le 04/11/2026 : témoin, 17 tests en 1.162 s, code 0, `OK` ; mutant, 17 tests en 1.101 s, code 1, cinq échecs d'assertion et aucune erreur. Le programme de preuve rend le code 0. Journaux locaux : `/var/folders/gp/1k9774z15wn42hd877w661bm0000gn/T/mca287-mutation-5do1mu1b/witness.log` et `mutant.log` dans le même dossier.

## Contrôle complet et limites

Le contrôle complet final utilise le verrou normal, quatre processus et l'environnement Python déjà présent. Le clone est jetable ; les tests isolent leur état. Aucun `MCA_ETAT_FICHIER` global n'est imposé : le test des destructions attend le fichier de sa propre copie du projet, et le lanceur surveille son état de plateforme. Aucun logiciel installé, aucun cluster ni secret consulté.

```bash
L=$(mktemp /tmp/mca287-check.XXXXXX)
env -u MCA_ETAT_FICHIER PATH="$PWD/.local/venv-console/bin:/opt/homebrew/bin:$PATH" MCA_CHECK_PROCESSUS=4 bin/check_all.sh > "$L" 2>&1
R=$?
printf 'LOG=%s\nEXIT=%s\n' "$L" "$R"
rg 'ÉCHEC|VERTS|EN ÉCHEC|^Ran |^OK' "$L"
```

Première livraison `3246b80`, le 04/11/2026 : `/tmp/mca287-check.qSNY0U`, `EXIT=0` ; `Ran 1207 tests in 119.822s`, `OK (skipped=1)` ; `Ran 292 tests in 343.560s`, `OK` ; dernière ligne `TOUS LES CONTRÔLES SONT VERTS`. Les 18 tests ajoutés n'ont aucun saut. Les contrôles statiques incluent les 26 scripts suivis. Les permissions d'outil nécessaires aux processus et sockets des tests ont été accordées pour cette même commande hors cluster ; aucun test ni assertion n'a été neutralisé. Ce contrôle précède les ajustements de revue détaillés ci-dessous.

La garantie concerne `bash -n` et ShellCheck via `SCRIPTS`. L'exécution des suites shell dépend toujours de `CONTROLES` ; ce ticket ne prétend pas en prouver la complétude. Les constats de revue indépendante et de clôture figurent ci-dessous et dans le fil.

## Ajustements après revue indépendante

La supervision a rejoué les 18 tests et le protocole de mutation exact sur `3246b80`, avec succès du témoin et cinq échecs d'assertion du mutant. Sa simulation textuelle d'intégration, sans fusion, a ensuite conduit à déplacer le nom du module dans `MODULES_PYTHON` et la section de stratégie pour éviter deux collisions avec MCA-253 et MCA-354. Ces déplacements ne changent pas la garantie.

Le groupe de tests commun aux quatre branches a révélé une dépendance de la fixture « sans dépôt » au dossier temporaire global : le module historique du contrôleur place `tempfile.tempdir` sous le dépôt, et Git y découvre légitimement ce dépôt parent. La fixture est rendue déterministe : son dossier est toujours créé sous son propre mini-dépôt Git ; `GIT_CEILING_DIRECTORIES` limite temporairement la recherche au parent résolu, puis l'environnement est restauré. L'erreur Git avant initialisation et le refus de l'index vide après `git init` restent exigés. Aucun changement de l'algorithme d'inventaire ni des tests historiques.

Reproduction en sous-processus avec un dossier temporaire forcé sous le dépôt, avant de charger le cas :

```bash
env PATH="$PWD/.local/venv-console/bin:/opt/homebrew/bin:$PATH" PYTHONPATH=code/tests python3 - <<'PY'
from pathlib import Path
import tempfile
import unittest
with tempfile.TemporaryDirectory(prefix='mca287-inherited-', dir=Path('.local/test-tmp').resolve()) as inherited:
    tempfile.tempdir = inherited
    suite = unittest.defaultTestLoader.loadTestsFromName('test_shell_inventory.ShellInventoryFixtureTests.test_git_error_and_empty_index_are_not_successes')
    result = unittest.TextTestRunner(verbosity=2).run(suite)
    raise SystemExit(not result.wasSuccessful())
PY
```

Avant correction : un test, un échec d'assertion, code 1 (`index Git illisible` attendu, inventaire vide observé), journal `/tmp/mca287-inherited-red.znmUjm`. Après correction : un test en 0.096 s, `OK`, code 0, journal `/tmp/mca287-inherited-green.U9DMcB`. Module complet : 18 tests en 1.174 s, `OK`, code 0, journal `/tmp/mca287-adjust-green.anTuJL`. Le protocole de mutation ci-dessus est rejoué sur le module corrigé : témoin 17 tests en 1.137 s, `OK`, code 0 ; mutant 17 tests en 1.117 s, cinq échecs d'assertion, aucune erreur, code 1 ; programme de preuve code 0, journaux dans `/var/folders/gp/1k9774z15wn42hd877w661bm0000gn/T/mca287-mutation-zqn6to2c`.

Le ciblé des deux déplacements a aussi réussi : `/tmp/mca287-adjust-target.id9ndT`, code 0, 93 tests Python, verdict `CONTRÔLE CIBLÉ VERT : 102 tests sur 1510`. Ce verdict reste distinct du contrôle complet final obligatoire après les ajustements.

Contrôle complet final du 04/11/2026 après les trois ajustements, même commande et banc que ci-dessus : `/tmp/mca287-adjust-check.UJkIH8`, `EXIT=0` ; `Ran 1207 tests in 115.840s`, `OK (skipped=1)` ; `Ran 292 tests in 361.206s`, `OK` ; dernière ligne `TOUS LES CONTRÔLES SONT VERTS`. Aucun code modifié après ce verdict ; seuls les résultats documentaires sont complétés avant commit. La répétition est justifiée par les modifications de revue ; aucun contrôle complet supplémentaire n'est demandé sans nouveau changement ou doute.

## Verdict indépendant final

La supervision approuve `bf6a68f` le 04/11/2026. Dans son clone exclusif `/tmp/mca-final-integration.396r5rns/repo`, elle réunit les sources d'MCA-354 `448b72cdbe73c025ec6ed6629bae1f3ffcb2eb8b` et les changements publiés exacts d'MCA-253 `0e796dc`, MCA-358 `9b48767`, MCA-288 `b65a72c` et MCA-287 `bf6a68f`, puis exécute dans un seul processus :

```bash
PYTHONPATH=code:code/tests python3 -m unittest test_mca_controller test_lancer_controles test_gitops_yaml test_shell_inventory
```

Résultat communiqué par le superviseur : 423 tests en 19.469 s, code 0, aucun saut, avec exécution des neuf cas YAML internes réels ; journal `/tmp/mca-four-final-on354.B0omdQ`. Aucun patch externe de fixture ni d'environnement Git dans cette exécution : la correction du dépôt parent est celle de `bf6a68f`. Les preuves ciblées et mutations revues restent vertes : module 18 tests ; témoin 17 tests ; mutant cinq échecs d'assertion sur 17, sans erreur d'environnement.

La comparaison textuelle à trois versions des fichiers communs, par `git merge-file -p` sur copies, ne trouve aucun conflit dans `bin/check_all.sh`, `docs/testing/strategy.md` et `docs/architecture/inventory.md` après les déplacements. Aucune fusion de branche n'a eu lieu. La compatibilité est prouvée sur la tête d'MCA-354 citée, pas sur ses futurs commits ; le runtime réel des cas YAML est `v1`, les tags `src-*` sont couverts par des fixtures. Aucune validation de cluster n'est revendiquée.

Les critères de l'issue sont remplis. Clôture documentaire seule, contrôles des règles et de mise en forme ; aucun nouveau test de code. Le complet final du code reste `/tmp/mca287-adjust-check.UJkIH8`.
