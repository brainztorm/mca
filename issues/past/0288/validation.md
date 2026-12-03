# Validation d’MCA-288

## Banc et limites

Poste de développement équipé de `container` et d’une image locale du contrôleur. Pour ces vérifications, référence explicite `MCA_TEST_CONTROLLER_IMAGE=docker.io/local/mca-controller:v1`, PyYAML 6.0.1 observé et attendu par `code/images/locks/controller.pip.txt`. Le relais accepte aussi l’unique référence locale `src-*` ; aucune version PyYAML attendue n’est dupliquée dans ses assertions. Aucun téléchargement ni installation. Le relais vérifie l’image avant de lancer une suite et échoue sans ce prérequis ; aucun saut ne remplace cette preuve. Seul `code/` courant est monté en lecture seule à `/mca-code` ; état et contrat dans le `/tmp` du conteneur, 1 CPU, 512 Mio, réseau `none`, sans DNS, secret, socket ni configuration Kubernetes. Aucun accès au cluster.

Le contrat existant est mono-image : ressources, métadonnées et autres champs hors `images` sont conservés ; aucune généralisation multi-image. GitOps, disponibilité de production et commentaire externe sont doublés ; `yaml.safe_load`, `apply_production_digest`, `promote`, `rollback` et le magasin d’état sont réels. Les appels HTTP, sockets, sous-processus et clients Kubernetes imprévus échouent. La carte hôte ne voit pas les fonctions traversées dans le conteneur : ce module reste obligatoire au complet et se lance explicitement pour un diagnostic ciblé.

## Suite et relais

Depuis la racine du clone exclusif :

```bash
env PATH="$PWD/.local/venv-console/bin:/opt/homebrew/bin:$PATH" MCA_TEST_CONTROLLER_IMAGE=docker.io/local/mca-controller:v1 PYTHONDONTWRITEBYTECODE=1 PYTHONPATH=code/tests python3 -m unittest -v test_gitops_yaml
```

Après corrections de revue, exécuté le 04/11/2026 : code 0, `Ran 12 tests in 1.427s`, `OK`. Un test hôte lance les neuf cas internes ; onze vérifient le relais, les prérequis, la sélection locale unique `v1` ou `src-*`, la normalisation de l’alias abrégé du moteur, le choix explicite, les références absentes ou ambiguës, la lecture du verrou PyYAML, les rapports incomplets et le nettoyage de son seul conteneur à l’expiration. Les neuf cas internes sont annoncés séparément et ne sont pas ajoutés au total unittest hôte.

Sélection locale : `container image list --quiet` fournit les références déjà présentes ; `local/mca-controller:*` est normalisé vers le même dépôt `docker.io/local/mca-controller:*`. Une référence explicite doit figurer dans cette liste ; sans référence explicite, un seul candidat est accepté. Zéro ou plusieurs candidats échouent sans lancement ni téléchargement. Le premier essai de revue a révélé cette abréviation : la référence complète avait été refusée avant lancement ; le ciblé ci-dessus valide la correction. Aucun recours au cache d’archives, aucun calcul de tag de build.

La sélection automatique réelle a également réussi sans variable explicite : `Ran 1 test in 1.360s`, `OK`, neuf cas internes, référence locale `docker.io/local/mca-controller:v1`. Les cas `src-*` et l’ambiguïté utilisent un inventaire simulé, sans créer de tag sur le poste. Commande rejouable lorsqu’il ne possède qu’une référence du contrôleur :

```bash
env -u MCA_TEST_CONTROLLER_IMAGE PATH="$PWD/.local/venv-console/bin:/opt/homebrew/bin:$PATH" PYTHONDONTWRITEBYTECODE=1 PYTHONPATH=code/tests python3 -m unittest -v test_gitops_yaml.GitOpsYamlIntegrationTests
```

Les neuf cas internes vérifient la provenance des sources et le vrai PyYAML ; la promotion du fichier YAML livré ; les champs étrangers et l’ancien digest ; la copie profonde sans mutation ; la reprise en phase `committing` ; le rollback vers le digest précédent et l’arrêt durable du projet ; le rollback de première installation à zéro réplica ; l’absence d’écriture sur YAML malformé en promotion puis en rollback.

Un premier essai du relais sous le Python système 3.9 avait échoué sur l’API `TestCase.enterContext`, absente de cette version. Le relais utilise désormais `ExitStack` et le passage validé ci-dessus sélectionne explicitement le Python de l’environnement existant. Aucun logiciel installé.

## Mutations reproductibles

Ce protocole copie uniquement `code/`, garde les sources de la branche intactes et exerce le vrai relais, donc sa propagation des échecs. Les preuves restent dans un dossier jetable annoncé par `PROOFS`. Le premier cas est le témoin intact, le second remplace le parseur de `promote` par JSON, le troisième écrit un digest différent du candidat, et le quatrième change uniquement la version PyYAML dans la copie du verrou source.

```bash
env PATH="$PWD/.local/venv-console/bin:/opt/homebrew/bin:$PATH" MCA_TEST_CONTROLLER_IMAGE=docker.io/local/mca-controller:v1 PYTHONDONTWRITEBYTECODE=1 PYTHONPATH=code/tests python3 - <<'PY'
import json
from pathlib import Path
import shutil
import tempfile
from test_gitops_yaml import CODE, run_yaml_suite
from gitops_yaml_suite import RESULT_PREFIX, expected_yaml_version

root = Path(tempfile.mkdtemp(prefix='mca288-mutations-'))
print('PROOFS=' + str(root), flush=True)
for label in ('intact', 'json-parser', 'wrong-digest', 'lock-version'):
    code = root / label / 'code'
    shutil.copytree(CODE, code, ignore=shutil.ignore_patterns('__pycache__', '*.pyc'))
    source = code / 'mca_controller.py'
    text = source.read_text()
    begin, end = text.index('\ndef promote('), text.index('\ndef finish_promotion(')
    part = text[begin:end]
    if label in ('json-parser', 'wrong-digest'):
        if label == 'json-parser':
            old = 'current = yaml.safe_load(gitops_read(path) or "{}")'
            new = 'current = json.loads(gitops_read(path) or "{}")'
        else:
            old = 'core.apply_production_digest(current, proj["image"], digest, replicas=1)'
            new = 'core.apply_production_digest(current, proj["image"], "sha256:" + "0" * 64, replicas=1)'
        assert part.count(old) == 1
        source.write_text(text[:begin] + part.replace(old, new) + text[end:])
    elif label == 'lock-version':
        lock = code / 'images/locks/controller.pip.txt'
        pin = 'PyYAML==' + expected_yaml_version(code) + '\n'
        content = lock.read_text()
        assert content.count(pin) == 1
        lock.write_text(content.replace(pin, 'PyYAML==999.0.0\n'))
    try:
        report = run_yaml_suite(code)
    except RuntimeError as exc:
        diagnostic = str(exc)
        (root / (label + '.log')).write_text(diagnostic)
        assert label != 'intact', diagnostic
        assert 'suite YAML interne en échec (code 1)' in diagnostic, diagnostic
        reports = [json.loads(line[len(RESULT_PREFIX):]) for line in diagnostic.splitlines() if line.startswith(RESULT_PREFIX)]
        assert len(reports) == 1, diagnostic
        report = reports[0]
        assert report['tests'] == 9 and report['skipped'] == 0, report
        assert 'ImportError' not in diagnostic and 'ModuleNotFoundError' not in diagnostic, diagnostic
        if label == 'json-parser':
            assert report['errors'] > 0 and 'JSONDecodeError' in diagnostic, diagnostic
        else:
            assert report['failures'] > 0 and report['errors'] == 0 and 'AssertionError' in diagnostic, diagnostic
            if label == 'lock-version':
                assert 'FAIL: test_runtime_and_current_sources' in diagnostic and '999.0.0' in diagnostic, diagnostic
        print(label + ': detected ' + json.dumps(report), flush=True)
    else:
        assert label == 'intact', 'Mutation non détectée : ' + label
        (root / (label + '.log')).write_text(json.dumps(report))
        print(label + ': OK ' + json.dumps(report), flush=True)
PY
```

Premier passage avant revue : protocole code 0, témoin neuf tests verts, mutant `json-parser` cinq `JSONDecodeError`, mutant `wrong-digest` trois échecs d’assertion ; preuves dans `/var/folders/gp/1k9774z15wn42hd877w661bm0000gn/T/mca288-mutations-e6fqujik`. Passage après revue : protocole code 0, témoin neuf tests verts ; cinq erreurs de parsing sur le mutant JSON, trois échecs d’assertion pour le digest, un échec d’assertion `test_runtime_and_current_sources` pour le verrou PyYAML modifié en `999.0.0`, aucune erreur d’import. Journaux : `/var/folders/gp/1k9774z15wn42hd877w661bm0000gn/T/mca288-mutations-rk_215gf`. Chaque mutant doit remonter en échec par le relais, avec le nom des cas et leur diagnostic ; aucune erreur d’import ou d’environnement ne vaut preuve.

## Contrôle complet

```bash
L=$(mktemp /tmp/mca288-check.XXXXXX)
env -u MCA_ETAT_FICHIER PATH="$PWD/.local/venv-console/bin:/opt/homebrew/bin:$PATH" MCA_TEST_CONTROLLER_IMAGE=docker.io/local/mca-controller:v1 MCA_CHECK_PROCESSUS=4 bin/check_all.sh > "$L" 2>&1
R=$?
echo "EXIT=$R"
rg 'ÉCHEC|VERTS|EN ÉCHEC|^Ran |^OK' "$L"
```

Le clone est jetable ; les suites isolent elles-mêmes leur état. Le verrou normal est conservé. Premier passage avant revue : `/tmp/mca288-check.D4rIgQ`, `EXIT=0`, `Ran 1195 tests in 119.513s`, `OK (skipped=1)` puis `Ran 292 tests in 342.254s`, `OK`, dernière ligne `TOUS LES CONTRÔLES SONT VERTS`. Le saut historique est `test_mca_core.SignatureTests.test_roundtrip_and_tamper`, dépendance `cryptography` absente sur l’hôte ; il ne concerne pas les neuf cas internes YAML, tous joués dans l’image. La revue a ensuite demandé les corrections de sélection d’image, de verrou PyYAML et d’inventaire ; un nouveau contrôle complet sur la version corrigée est donc nécessaire et son résultat figure au fil.

Passage final après corrections : `/tmp/mca288-review-check.z8Q2hD`, référence explicite `MCA_TEST_CONTROLLER_IMAGE=docker.io/local/mca-controller:v1` comme dans la commande ci-dessus, `EXIT=0` ; `Ran 1201 tests in 105.107s`, `OK (skipped=1)` ; `Ran 292 tests in 355.878s`, `OK` ; dernière ligne `TOUS LES CONTRÔLES SONT VERTS`. Le saut historique de signature `cryptography` reste hors périmètre. Le manuel des commandes lu par le code a été inclus dans ce passage. Aucun changement de code après ce verdict et aucun contrôle complet supplémentaire.
