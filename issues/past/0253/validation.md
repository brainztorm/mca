# Validation des tests de mise en production

Ce document conserve les vérifications d'MCA-253 et permet de reproduire les preuves de sensibilité dans des copies jetables.

## Résultats ciblés

- Avant ajout : `PYTHONPATH=code/tests python3 -m unittest test_mca_controller` → code 0, 331 tests, `OK`.
- Après ajout : `PYTHONPATH=code/tests python3 -m unittest -v test_mca_controller.ProductionReadinessTests` → code 0, 17 tests, `OK` (0,018 s).
- Module après ajout : `PYTHONPATH=code/tests python3 -m unittest test_mca_controller` → code 0, 348 tests, `OK` (4,948 s), journal `/tmp/mca253-controller.r4qidY`.
- Aucun test ciblé sauté. La classe exerce les vraies fonctions `wait_production`, `app_synced_at`, `revision_reached`, `readiness_timeout` et `finish_promotion`. Les états de tâche des deux derniers cas sont écrits dans un dossier jetable.

## Preuve de sensibilité

Exécution : `python3 /tmp/mca253-mutation-proof.py /tmp/mca-tests-night.fB3EXH/mca-253` → code 0 ; journaux et copies de preuve dans `/tmp/mca253-mutations-parxkqsb`.

| Version du contrôleur | Suite | Résultat |
|---|---|---|
| Intacte | 17 nouveaux tests | Code 0, `OK` |
| Contrôle Argo contourné | 17 nouveaux tests | Code 1, 5 échecs d'assertion |
| Réponse HTTP acceptée sans vérifier 200 | 17 nouveaux tests | Code 1, 4 échecs d'assertion |
| Argument `rolling=True` omis | 17 nouveaux tests | Code 1, 1 échec d'assertion |
| Même mutant HTTP permissif | 331 tests historiques de `71d955e` | Code 0, `OK` |

Chaque mutant est refusé par une assertion de comportement, sans erreur d'import. Le témoin historique prouve que l'ancienne suite laissait passer au moins cette régression. Les copies ne contiennent que le contrôleur, le cœur, le module de tests, le contrat de projet et l'application de démonstration nécessaires aux tests ; aucun secret, image ou cluster. Les sources du dépôt ne sont jamais mutées.

## Reproduction de la preuve

Depuis la racine d'un clone contenant la livraison, avec `python3`, `ruby` et `git` déjà disponibles :

```bash
python3 - "$PWD" <<'PYPROOF'
"""Preuve jetable MCA-253 : trois mutants et un témoin historique, sans cluster."""
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile

source = Path(sys.argv[1]).resolve()
proof = Path(tempfile.mkdtemp(prefix="mca253-mutations-", dir="/tmp"))
controller = (source / "code/mca_controller.py").read_text()
current_tests = (source / "code/tests/test_mca_controller.py").read_text()
old_tests = subprocess.check_output(
    ["git", "show", "71d955e:code/tests/test_mca_controller.py"], cwd=source, text=True)
start = controller.index("def wait_production(")
end = controller.index("\ndef rollback(", start)
original = controller[start:end]
cases = [
    ("intact", None, None, current_tests, "test_mca_controller.ProductionReadinessTests", 0),
    ("argo-bypassed", "        if ok:\n", "        if True:\n", current_tests, "test_mca_controller.ProductionReadinessTests", 1),
    ("http-permissive", "                    if r.status_code == 200:\n", "                    if True:\n", current_tests, "test_mca_controller.ProductionReadinessTests", 1),
    ("rolling-omitted", "digest, rolling=True)", "digest)", current_tests, "test_mca_controller.ProductionReadinessTests", 1),
    ("historical-http-permissive", "                    if r.status_code == 200:\n", "                    if True:\n", old_tests, "test_mca_controller", 0),
]
for name, before, after, tests, target, expected in cases:
    folder = proof / name
    for relative in ("code/mca_core.py", "config/projects.yaml"):
        destination = folder / relative
        destination.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(source / relative, destination)
    shutil.copytree(source / "code/demo-app", folder / "code/demo-app",
                    ignore=shutil.ignore_patterns("node_modules", ".mca"))
    selected = original
    if before is not None:
        assert original.count(before) == 1, (name, "mutation ambiguë")
        selected = original.replace(before, after, 1)
    (folder / "code/mca_controller.py").write_text(controller[:start] + selected + controller[end:])
    (folder / "code/tests").mkdir()
    (folder / "code/tests/test_mca_controller.py").write_text(tests)
    environment = dict(os.environ, PYTHONPATH=str(folder / "code/tests"), PYTHONDONTWRITEBYTECODE="1")
    result = subprocess.run([sys.executable, "-m", "unittest", target], cwd=folder, env=environment,
                            capture_output=True, text=True, timeout=40)
    output = result.stdout + result.stderr
    (proof / (name + ".log")).write_text(output)
    summary = re.search(r"Ran (\d+) tests.*", output)
    verdict = re.findall(r"^(?:OK|FAILED).*", output, re.MULTILINE)
    print(name, "EXIT=" + str(result.returncode), summary.group(0) if summary else "NO TEST SUMMARY",
          verdict[-1] if verdict else "NO VERDICT")
    assert result.returncode == expected, (name, result.returncode)
    assert summary and (int(summary.group(1)) == (331 if name.startswith("historical") else 17)), name
    if expected:
        assert "AssertionError" in output and "FAILED (failures=" in output, name
        assert "ERROR:" not in output, name
print("PROOF=" + str(proof))
PYPROOF
```

Attendu : le témoin intact et le témoin historique retournent 0 ; les trois mutants retournent 1 avec `FAILED (failures=...)` ; le programme de preuve retourne 0 seulement si ces cinq résultats sont conformes. Les nombres de tests sont ceux de cette livraison. Un futur ajout de test impose d'actualiser ces nombres dans le protocole avant son rejeu.

## Contrôle complet

Premier lancement `/tmp/mca253-check.7pJoVH` interrompu avant la prise du verrou et l'exécution des suites : retour du superviseur sur l'environnement du banc. L'exécution avec permissions adaptées sélectionnait Python 3.9 ; de plus, une variable globale `MCA_ETAT_FICHIER` perturbe une suite qui possède déjà sa copie jetable. Le seul processus ayant ouvert ce journal a été identifié puis arrêté (code final 130, `INTERROMPU`). Aucun échec produit ni résultat de suite n'est déduit de cette tentative.

Relance selon la commande corrigée de `plan.md` : Python existant du clone et `/opt/homebrew/bin` en tête du `PATH`, `MCA_ETAT_FICHIER` retirée de l'environnement global, quatre processus, verrou normal. Chaque test utilise son état jetable ; le lanceur surveille celui du clone de travail. Journal `/tmp/mca253-check.JbEyKN`, résultat final consigné au fil avant publication de L1. L'environnement de console déjà présent a été copié par le superviseur dans le clone de travail ; aucun logiciel n'a été installé et aucune assertion modifiée.

Résultat final : `EXIT=0`, 1 206 tests Python en 117,725 s, `OK (skipped=1)` ; 292 tests d'écran en 335,584 s, `OK` ; dernière ligne `TOUS LES CONTRÔLES SONT VERTS`. La carte des tests identifie le saut : `test_mca_core.SignatureTests.test_roundtrip_and_tamper`, qui dépend de `cryptography` absent de cet environnement. Ce test historique, objet d'MCA-251, n'est pas présenté comme une preuve réussie. Les 17 nouveaux tests sont tous exécutés.

Le contrôle ciblé lancé après création de la carte attendait un autre contrôle (`/tmp/mca253-targeted.0MTDza`). Aucun code n'ayant changé depuis le complet vert, le superviseur a demandé de conserver ce verdict sans rejeu superflu. La seule attente ciblée a été terminée ; aucun résultat ciblé vert n'est revendiqué. Le détail de son arrêt est au fil.

## Portée de la preuve

Aucun comportement produit modifié. Ces tests de décision hors cluster ne prouvent pas la disponibilité réelle d'Argo CD, Kubernetes, Forgejo ou de l'application. La vraie exécution de `rollback` et le traitement YAML ne sont pas remplacés par une affirmation de couverture dans ce ticket : la frontière de retour arrière est contrôlée par ses arguments, et les tests GitOps existants ainsi qu'MCA-288 complètent cette vérification.
