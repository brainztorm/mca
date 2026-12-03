# Validation du garde-fou des modules Python

Ce document rend les preuves de régression d'MCA-358 reproductibles sans toucher à une plateforme.

## Résultats ciblés

- Avant correction, seul le nouveau test de module oublié est joué contre l'ancienne méthode : code 1, `AssertionError not raised`, un test en échec. Journal : `/tmp/mca358-red.PHN9nQ`.
- Après correction, `PYTHONPATH=code/tests python3 -m unittest -v test_lancer_controles.PythonModuleInventoryTests test_lancer_controles.CheckAllTests` : code 0, 15 tests, `OK`. Journal : `/tmp/mca358-green.efm6V5`.
- Réintroduction de la seule ancienne méthode dans une copie temporaire : code 1, 13 tests, 11 échecs d'assertion. Le clone corrigé n'est pas modifié. Journal : `/var/folders/gp/1k9774z15wn42hd877w661bm0000gn/T/mca358-mutant-ceitiho_/mutation.log`.

## Rejouer la sensibilité à l'ancienne méthode

Depuis la racine d'un clone de la branche, la commande suivante réutilise les nouveaux tests et remplace uniquement le garde-fou par sa version de préparation `91f19ec`. Elle n'exécute aucun script de plateforme et ne lance que la classe de fixtures de l'inventaire.

```bash
python3 - <<'PY'
import ast
import os
from pathlib import Path
import subprocess
import tempfile

root = Path.cwd()
relative = 'code/tests/test_lancer_controles.py'
current = (root / relative).read_text()
old = subprocess.run(['git', 'show', '91f19ec:' + relative], capture_output=True, text=True, check=True).stdout

def guard_span(source):
    tree = ast.parse(source)
    cls = next(node for node in tree.body if isinstance(node, ast.ClassDef) and node.name == 'CheckAllTests')
    method = next(node for node in cls.body if isinstance(node, ast.FunctionDef) and node.name == 'test_chaque_module_de_tests_python_est_dans_la_liste_de_check_all')
    return method.lineno - 1, method.end_lineno

start, end = guard_span(current)
old_start, old_end = guard_span(old)
mutant = ''.join(current.splitlines(keepends=True)[:start] + old.splitlines(keepends=True)[old_start:old_end] + current.splitlines(keepends=True)[end:])
temporary = Path(tempfile.mkdtemp(prefix='mca358-mutant-'))
mutant_file = temporary / relative
mutant_file.parent.mkdir(parents=True)
mutant_file.write_text(mutant)
env = dict(os.environ, PYTHONPATH=os.pathsep.join([str(mutant_file.parent), str(root / 'code/mca/tools')]), PYTHONDONTWRITEBYTECODE='1')
result = subprocess.run(['python3', '-m', 'unittest', '-v', 'test_lancer_controles.PythonModuleInventoryTests'], cwd=temporary, env=env, capture_output=True, text=True)
log = temporary / 'mutation.log'
log.write_text(result.stdout + result.stderr)
print('MUTANT=' + str(temporary))
print('LOG=' + str(log))
print('EXIT=' + str(result.returncode))
for line in (result.stdout + result.stderr).splitlines():
    if line.startswith(('Ran ', 'FAILED', 'OK')):
        print(line)
if result.returncode != 1 or 'FAILED (failures=' not in result.stderr:
    raise SystemExit('La régression réintroduite doit être détectée par des assertions.')
print('MUTATION DÉTECTÉE : ancienne méthode refusée, clone corrigé inchangé')
PY
```

Le programme de preuve rend 0 seulement après avoir constaté l'échec attendu des tests du mutant. Le `EXIT=1` affiché appartient au processus des tests mutants, pas au programme de preuve.

## Environnement du contrôle complet

Le premier appel `bin/check_all.sh --cible`, dans un clone sans carte, a effectivement lancé le contrôle complet. Journal `/tmp/mca358-targeted.wwH8dD` : code 1. Le Python système 3.9.6 ne dispose pas de `sys.monitoring`, requis par `relever_tests.py` : les modules unitaires ont échoué avant exécution (`Ran 0 tests`). Les tests d'écran ont réussi : 292 tests, `OK`, avec le venv Python 3.15 fourni.

Une seconde cause est indépendante du correctif : l'export global d'`MCA_ETAT_FICHIER` déplace l'état attendu par `test_confirmations_destruction.sh`. Ce test copie ses scripts sous son propre `$TMP/projet` et attend la suppression du fichier d'état de cette copie ; tous ses outils de plateforme sont factices. Une variable globale visant un autre fichier rend ce scénario incohérent.

Après lecture indépendante, le superviseur a validé l'environnement suivant : Python 3.15 déjà fourni en tête du `PATH`, puis `/opt/homebrew/bin`, et retrait de la seule variable d'état globale. Les fixtures gardent leur isolation, le lanceur surveille son propre état ; aucun test n'est modifié pour ces deux constats. Les 15 tests spécifiques rejoués avec cet environnement réussissent en 0,031 s (`/tmp/mca358-environment.lyphyQ`).

La suite de confirmations rejouée seule avec le même environnement rend ensuite code 0 et `TOUS LES TESTS DE CONFIRMATION RÉUSSISSENT` (`/tmp/mca358-confirmations.O9d4ew`). Le rejeu complet est motivé par les deux échecs précédents, pas par une modification supplémentaire du correctif.

## Verdict complet de livraison

Commande sur le code final, journal `/tmp/mca358-complete.z33bgq` :

```bash
env -u MCA_ETAT_FICHIER PATH="$PWD/.local/venv-console/bin:/opt/homebrew/bin:$PATH" MCA_CHECK_PROCESSUS=4 bin/check_all.sh
```

Après l'attente du verrou normal : code 0 ; `Ran 1202 tests in 118.836s`, `OK (skipped=1)` ; `Ran 292 tests in 343.348s`, `OK` pour les tests d'écran. Dernière ligne : `TOUS LES CONTRÔLES SONT VERTS`. Le test sauté reste déclaré comme tel. Aucun code modifié depuis ce contrôle ; seule la documentation des preuves est complétée avant le commit.

## Revue indépendante

Le superviseur a relu le diff publié de `fb92164` dans son propre clone détaché sous `/tmp`, puis exécuté `PYTHONDONTWRITEBYTECODE=1 PYTHONPATH=code/tests python3 -m unittest test_lancer_controles.PythonModuleInventoryTests test_lancer_controles.CheckAllTests` : 15 tests en 0,380 s, `OK`.

Le protocole de mutation ci-dessus, extrait du document publié et rejoué par le superviseur, produit 13 tests dont 11 échecs d'assertion ; le programme de preuve rend 0. Journal indépendant : `/var/folders/gp/1k9774z15wn42hd877w661bm0000gn/T/mca358-mutant-rn7w_cu8/mutation.log`. Son clone est resté propre. La supervision valide la livraison ; aucun nouveau contrôle complet n'est nécessaire sur le même code déjà vérifié.
