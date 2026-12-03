# Constats, preuves et causes racines établies — MCA-374

Ce document conserve les résultats observés sur `FastBookPro` après récupération des fusions MCA-325 et MCA-373 (avec et sans liaison au Studio), les vérifications en lecture seule effectuées sur `MacStudio1` en condition mono-Mac réelle, et les causes racines démontrées de chaque anomalie.

## 1. Banc et commandes des relevés initiaux (`FastBookPro`)

Machine : `FastBookPro` ; dossier `/Users/fire/code/projects/arm/mca` ; plateforme de référence `mca-cluster`. Code des deux passages : `e3ca936c65c80aae546366b87fb0f3c4ea4d0574`, branche `main` synchronisée avec `forgejostudio/main`. Les tests utilisent leurs plateformes factices et un `MCA_ETAT_FICHIER` jetable ; le diagnostic et la vérification réels sont lancés sans cette redirection. Aucun correctif ni alignement de plateforme appliqué.

Commande automatique : `bin/check_all.sh` avec `PATH` préfixé par `/opt/homebrew/bin`, `PYTHONDONTWRITEBYTECODE=1`, `MCA_TEST_CONTROLLER_IMAGE` et `MCA_VENV_CONSOLE` retirées, `MCA_ETAT_FICHIER` dirigé dans le dossier de preuves du passage. Environnement console local réutilisé. Chaque lancement a son journal unique `mktemp /tmp/check.XXXXXX`, copié durablement dans `.local/state`. Nombre de processus laissé au défaut du lanceur (`os.cpu_count()`), sans limitation `MCA_CHECK_PROCESSUS`.

Diagnostic : `bin/platform_mca.sh diagnose --json`. Vérification réelle, premier passage uniquement : `bin/mca-init-day0-kiac_mca.sh --verify`. Cette vérification n'est pas rejouée après déconnexion ; son résultat ne prouve pas le banc isolé.

## 2. Premier passage sur `FastBookPro` : Studio connecté

Preuves sur `FastBookPro` : `.local/state/validation-main.pKcCxl/`. Diagnostic daté du 17/11/2026 à 06:04:55 UTC (07:04:55 Paris).

- `check_all` : `EXIT=1`, `AU MOINS UN CONTRÔLE EN ÉCHEC` ; seul échec de carte : `shell:code/tests/test_plateforme.sh`, suite en `759,6 s`.
- `MCA325 statut arretee=false` : `10,66839283399895 s`, assertion strictement inférieure à `3 s` échouée ; appels cluster enregistrés vides. Cas `arretee=true` : `0,3329212090029614 s`, réussi.
- Tests Python : `Ran 1687 tests`, `OK (skipped=1)`. Tests écran : `Ran 355 tests`, `OK`. Les durées agrégées affichées ne sont pas des durées murales du contrôle complet. Le motif du saut n'est pas détaillé dans le journal agrégé.
- `diagnose` : `EXIT=0` mais verdict `INCOMPLET`, `complet=false` ; le code de sortie seul ne signifie donc pas que la plateforme est entièrement conforme.
- `verify` : `EXIT=0`, « `TOUT FONCTIONNE — 27 contrôles réussis, aucun échec` » ; quatre réserves dans `EN ATTENTE D'AMORÇAGE` : aucune exécution Renovate encore observée, plateforme en pause depuis le 13/11 à 07:56, état de base de failles Renovate inconnu, `/etc/hosts` en retard.

## 3. Second passage sur `FastBookPro` : liaison Studio désactivée

Preuves sur `FastBookPro` : `.local/state/validation-isole.z34B0t/`. Diagnostic daté du 17/11/2026 à 06:20:19 UTC (07:20:19 Paris).

- `check_all` : `EXIT=1`, `AU MOINS UN CONTRÔLE EN ÉCHEC` ; deux échecs de carte : `shell:code/tests/test_plateforme.sh` et `test_console_ui.TestSortieProcessusMca325.test_fin_python_apres_asyncio_et_absence_de_survivants`.
- `MCA325 statut arretee=false` : `9,118595250001817 s`, même assertion `< 3 s` échouée ; appels cluster enregistrés vides. Cas `arretee=true` : `0,38421445900166873 s`, réussi. La suite prend `783,7 s`.
- Tests Python : `Ran 1687 tests`, `OK (skipped=1)`. Tests écran : `Ran 355 tests`, `FAILED (errors=1)`. Le paquet concerné exécute 28 tests ; son erreur n'est pas un troisième échec distinct.
- Sortie `Ctrl+Q` : à `code/tests/test_console_ui.py:5126` au commit testé, `json.loads(chemin.read_text())` lève `JSONDecodeError: Expecting value: line 1 column 1 (char 0)`, lors de la lecture de secours de la liste des processus dans le bloc `finally:`.
- Autres modes de sortie mesurés dans le journal : `q` `0,407966 s` ; `action` `0,497075 s` ; `exit` `0,326427 s` ; `contexte` `0,309269 s` ; `erreur` `0,336805 s` ; `oui-test` `0,381606 s` ; `oui-execution` `0,355041 s`, aucun survivant annoncé pour ces modes.
- `diagnose` : `EXIT=0`, `INCOMPLET` ; les deux pairs ont le statut `info`, lien direct absent, « normal si vous travaillez sur un seul Mac ». Aucun constat `commits-mac-decales` lorsque le pair est absent. Les écarts locaux persistent.

## 4. Relevés complémentaires en lecture seule sur `MacStudio1` (mono-Mac sans `FastBookPro`)

Machine : `MacStudio1` (macOS 26.7.3 Build 25G342, 32 cœurs, moteur `container` 1.5.0 actif) ; code examiné à `5318606b436cfb55538099f913bff2dabfc3af61` sur `main` ; lien direct Thunderbolt `10.0.0.x` absent (condition mono-Mac réelle).

- **Dossiers présents sur `MacStudio1`** :
  - `/Users/fire/code/projects/arm/mca` : atelier de développement sur `main` à `5318606b436cfb55538099f913bff2dabfc3af61` ; `.local/venv-console` conforme (`bin/console_mca.sh --verifier` → `GO`, Textual `8.2.8`) ; images locales `local/mca-controller` présentes dans le magasin `container` (dont `src-2b6ef9b3885ad0e6`, empreinte exacte des quatre sources courantes du contrôleur).
  - `/Users/fire/code/projects/arm/mca-studio` : atelier de la plateforme `mca-studio` (2/2 VM en marche), resté au commit `e204a88b6c44aaa4b3737fe72bab6ed6cdbc3740` (antérieur aux fusions MCA-325 et MCA-373). Cela confirme matériellement l'observation du premier passage sur `FastBookPro` : le dépôt nu central `forgejostudio:fire/mca.git` était bien à jour, mais l'arbre de travail `/Users/fire/code/projects/arm/mca-studio` interrogé via `MCA_LAN_DIRS` n'avait pas tiré `main`.
- **Diagnostic sur `/Users/fire/code/projects/arm/mca` (`MacStudio1`)** :
  - Contient un reçu `.local/state/platform-installation.json` ancien (13/11/2026, `"state": "installing"`, `"platform": "mca-cluster"`) alors que `kiac get clusters` ne connaît sur ce Mac que `mca-studio` et `test-gitops-1-mca-studio` (aucune VM `kiac-mca-cluster-*`).
  - `bin/platform_mca.sh diagnose --json` retourne `verdict: "PANNE"` (code `1`) avec `causes: ["machines-arretees"]` et propose `bin/platform_mca.sh start`, commande vouée à l'échec car `mca-cluster` n'existe pas dans `kiac` sur `MacStudio1` tandis que la vraie plateforme du Mac tourne dans `/Users/fire/code/projects/arm/mca-studio`.
- **Diagnostic sur `/Users/fire/code/projects/arm/mca-studio` (`MacStudio1`, `mca-studio` en marche, `FastBookPro` débranché)** :
  - Reproduit **exactement les mêmes écarts locaux** que `FastBookPro` :
    1. `noms-du-mac-en-retard` (`pending`) : `/etc/hosts` sur `MacStudio1` pointe vers `192.168.64.18` (`forgejo.local`, `argocd.local`) et omet `woodpecker.local` / `sonarqube.local`, alors que la passerelle courante de `mca-studio` est `192.168.64.4`.
    2. `images-decalees` (`pending`) : exactement les deux mêmes digests qu'enregistrés sur `FastBookPro` — référence `docker.io/local/mca-controller:src-2b6ef9b3885ad0e6`, `digest_cache` `sha256:2a3429292f37f47cbbc1817f3ec2c060ae9880629c36a1013247ae7c63515897`, `imageID` du pod `sha256:f1882b61e0af9726abad752e511395b029d5e4faae68fa5caf113c766852455f`.
    3. `omlx-depuis-cluster` dans `non_releves` : « worker de réparation absent : seul le chemin du contrôleur est testé, pas tous les pipelines » (alors que la sonde depuis le contrôleur réussit en `ok`).
  - En outre, comme `mca-studio` était restée configurée en `slave` de `mca-cluster` avant débranchement du câble, `diagnose` émet légitimement `tunnel-ferme` et `mac-du-master-injoignable` (`PANNE`, code `1`), mais ses solutions proposent uniquement de rebrancher le câble ou de relancer `start`, sans mentionner la commande approuvée `bin/mca-init-day0-kiac_mca.sh --governance-follow self` permettant de basculer volontairement la plateforme en master autonome mono-Mac.

## 5. Causes racines démontrées (`Attendu` 1, 4, 5, 6, 7)

### 5.1 Dépassement de durée `MCA325 statut arretee=false` (`10,67 s` et `9,12 s` pour `< 3 s`)

- **Comportement de production hors de cause** : dans `bin/platform_mca.sh` et `bin/mca-init-day0-kiac_mca.sh`, lorsque `container list -q` ne retourne aucun nœud du cluster, `status --json --work` ne lance aucun appel `kubectl` hors lecture locale ni aucun appel réseau/SSH (`appels_cluster` est vide dans les deux journaux, `.source == "mac"`, `MCA_LAN_*` sont vides à la ligne 210 de `code/tests/test_plateforme.sh`). Dès que les binaires du banc sont chauds, le même code s'exécute en `0,33 s` et `0,38 s` sous pleine charge parallèle sur `FastBookPro` (`0,13 s` sur `MacStudio1`).
- **Défaut du banc de test combiné à la concurrence macOS (`syspolicyd`)** :
  1. `code/tests/test_plateforme.sh` crée dans `$TMP/bin/` une douzaine de scripts exécutables tout neufs (`container`, `kiac`, `kubectl`, `curl`, `lsof`…), puis réécrit à la ligne 204 un nouvel inode exécutable `$P/bin/platform_mca.sh` et démarre aussitôt le chronomètre `< 3 s` à la ligne 215 sur la **toute première exécution (`execve`)** de ces fichiers (`MCA325_ARRET=false`).
  2. Sur macOS, le sous-système `EndpointSecurity` (`syspolicyd` / `amfid`) intercepte de manière synchrone le premier `execve()` de tout nouvel inode exécutable avant de mettre l'autorisation vnode en cache noyau. Lorsque `bin/check_all.sh` tourne sans bride (`os.cpu_count()` processus parallèles), des dizaines de suites shell créent et exécutent simultanément des scripts factices dans `/tmp`, saturant la file de validation de `syspolicyd` (~2 à 2,5 s d'attente par nouvel inode × 4 scripts exécutables traversés au premier tour ≈ `9,12 s` à `10,67 s`), plus un second démarrage `python3 -c` inclus dans la mesure à la ligne 217.
  3. **Preuve expérimentale directe sur `MacStudio1`** : avec l'ordre actuel `false true`, `false` (1er passage) prend `1,311 s` à froid puis `true` prend `0,126 s`. En inversant uniquement l'ordre de la boucle en `true false false true` sans toucher une ligne du code de production, c'est `true` (devenu 1er !) qui subit l'évaluation froide (`0,700 s`) tandis que les trois passages suivants tombent à `0,126 s`, `0,127 s` et `0,129 s`. Après un unique appel de préchauffage hors chronomètre, `false` et `true` s'exécutent en `0,154 s` et `0,139 s`.
- **Pourquoi les validations d'MCA-325 et d'MCA-373 ne l'avaient pas révélé** : lors d'MCA-325, un premier lancement parallèle avait déjà subi une latence de `26,5 s`, mais la validation finale du ticket avait été rejouée avec `--sequentiel` puis `MCA_CHECK_PROCESSUS=2`, supprimant la contention sur `syspolicyd`. Lors d'MCA-373, `test_plateforme.sh` avait été exécuté isolément au lot 3B, et l'ordonnancement du complet final n'avait pas aligné le pic de créations d'exécutables dans `/tmp` avec la ligne 215.

### 5.2 `JSONDecodeError` dans `TestSortieProcessusMca325` en mode `ctrl-q` (`code/tests/test_console_ui.py:5126`)

- **Comportement de production hors de cause** : `GroupeReleves.fermer()` (`code/mca/console/releve.py:130-156`) tue immédiatement par `SIGKILL` les groupes de processus de relevé en cours et ferme proprement la boucle en `0,31 s` à `0,50 s`.
- **Course d'écriture non atomique dans le banc + masquage d'erreur dans `finally:`** :
  1. À `code/tests/test_console_ui.py:5031`, le processus de relevé factice publie ses PID par `pathlib.Path("pids.json").write_text(json.dumps([os.getpid(), p.pid]))`. Or `Path.write_text` exécute d'abord `open("pids.json", "w")` — ce qui crée immédiatement une entrée de répertoire de **0 octet** — avant d'exécuter `write()`. Même écriture non atomique pour `demande` à la ligne 5075.
  2. À la ligne 5068, le pilote asynchrone scrute `pathlib.Path(racine, 'pids.json').exists()` toutes les `2 ms`. Sous forte préemption CPU (`check_all.sh` sur tous les cœurs), le sous-processus Python est préempté juste après `open("pids.json", "w")`. `attendre()` observe `.exists() == True` sur le fichier vide et enchaîne immédiatement `await pilot.press('ctrl+q')`, qui déclenche `GroupeReleves.fermer()` et tue le sous-processus par `SIGKILL` **avant** qu'il n'ait pu écrire le moindre octet JSON dans `pids.json`.
  3. À la ligne 5113, le processus parent lève un premier `JSONDecodeError` sur `pids.json` vide et entre dans le bloc `finally:` (ligne 5121) ; là, la **ligne 5126** rappelle `json.loads(chemin.read_text())` **sans `try/except`** sur ce même fichier vide, levant le `JSONDecodeError` final qui écrase en outre toute exception ou assertion antérieure du bloc `try:`.
- **Pourquoi les validations précédentes ne l'avaient pas révélé** : hors saturation CPU maximale, l'intervalle entre `open()` et `write()` en CPython ne dure que quelques microsecondes face à un pas de scrutation de `2 ms` ; la collision n'apparaît que sous forte contention d'ordonnancement.

### 5.3 Faux positif systématique `images-decalees` (`sha256:2a342929...` contre `sha256:f1882b61...`)

- **Preuve directe dans l'archive OCI et dans `containerd` sur `MacStudio1`** : l'inspection de `.local/offline-images/docker.io_local_mca-controller_src-2b6ef9b3885ad0e6.tar` et de `ctr -n k8s.io content get` sur les deux nœuds K3s montre que cette archive unique possède :
  - un index OCI `sha256:6b0d74331e71eb5bc23dc8beb0cbdc4ac18eda631b3ca474ba524e2cb89c1031` ;
  - un **manifeste OCI `linux/arm64`** de digest **`sha256:2a3429292f37f47cbbc1817f3ec2c060ae9880629c36a1013247ae7c63515897`** (renvoyé par `tar_arm64_digest` dans `code/mca/tools/image_archive.sh:49`) ;
  - un **blob de configuration OCI `linux/arm64`** (`.config.digest` de ce manifeste exact !) de digest **`sha256:f1882b61e0af9726abad752e511395b029d5e4faae68fa5caf113c766852455f`**.
- **Cause du faux positif** : lorsqu'une image est importée localement dans containerd par archive (`kiac load image` / `ctr -n k8s.io images import`) sans tirage depuis un registre OCI, CRI-containerd ne dispose d'aucun `RepoDigest` et expose légitimement le **digest de configuration OCI** (`sha256:f1882b61...`) dans `pod.status.containerStatuses[].imageID`. Or `code/mca/tools/diagnostic_helper.py:732` (`elif digest not in image_id:`) comparait le digest du **manifeste** (`2a342929...`) à `imageID` (`f1882b61...`), provoquant un faux positif sur 100 % des clusters K3s réels (même immédiatement après `--governance-align` !).
- **Pourquoi `test_plateforme.sh` et `--verify` disaient l'inverse** : `code/tests/test_plateforme.sh:923` fabriquait un pod synthétique irréaliste avec `'imageID': digest` (digest de manifeste au lieu de `'sha256:' + config_digest`), tandis que `verify_local_images_alignment` (`bin/mca-init-day0-kiac_mca.sh:3437-3475`) comparait les manifestes du cache, du magasin et des nœuds plus les fichiers du pod (`controleur_pod_egal_depot`), sans lire `imageID`.

### 5.4 Écarts `/etc/hosts` et `commits-mac-decales`

- **`/etc/hosts` (`noms-du-mac-en-retard`)** : sur `FastBookPro` (passerelle courante `192.168.64.3`) comme sur `MacStudio1` (passerelle courante `192.168.64.4`, `/etc/hosts` encore sur `192.168.64.18`), l'adresse IP de la passerelle Traefik attribuée par le réseau VM a changé lors d'un cycle précédent. La remise à niveau s'effectue par le geste administrateur approuvé `bin/mca-init-day0-kiac_mca.sh --update-hosts` (qui demande le mot de passe `sudo` du Mac dans un terminal interactif).
- **`commits-mac-decales`** : `diagnostic_helper.py:914,941-945` compare `git rev-parse HEAD` du dossier d'atelier local au `git rev-parse HEAD` du dossier d'atelier distant déclaré dans `MCA_LAN_DIRS` (`/Users/fire/code/projects/arm/mca-studio` sur `MacStudio1`, effectivement resté à `e204a88b`), et non au dépôt nu central `forgejostudio:fire/mca.git` ni au dépôt `infra-gitops` déployé. Toutefois, `diagnostic.sh:69` n'exportait pas explicitement `MCA_LAN_DIRS`, et le texte comme la preuve de `commits-mac-decales` (« Les deux dossiers mca sont sur des commits différents », sans nommer la plateforme distante ni les chemins comparés) entretenaient la confusion entre dépôt Git principal, atelier distant et gouvernance déployée.

### 5.5 Incohérence de portée entre `diagnose` et `--verify` (`Attendu` 5 et 7)

1. **Dans `diagnose` (`code/mca/tools/diagnostic_helper.py:1072-1077, 1132-1134`)** : hors exécution active d'un Job OpenHands dans `mca-workers`, il n'existe aucun pod `repair` en marche sur une plateforme au repos (qu'elle soit en `Pause` ou en `Production` nominale). En classant cette absence normale via `self.missing('IA locale', 'omlx-depuis-cluster', ...)` dans `non_releves`, `diagnose` force `complet=False` et `Verdict : INCOMPLET` (`EXIT=0`) en permanence sur toute plateforme au repos — empêchant d'obtenir `RIEN À SIGNALER` et **masquant** de surcroît la présence d'avertissements `pending` (`AVERTISSEMENTS`) derrière le seul mot `INCOMPLET`.
2. **Dans `--verify` (`bin/mca-init-day0-kiac_mca.sh:1359-1361, 4908-4913`)** : sans terminal interactif (`[ ! -t 0 ]`), `/etc/hosts` en retard est placé dans `ST_PENDING` (cohérent avec `pending` de `diagnose` fixé en MCA-350 pour les exécutions sans `sudo`), mais `print_verdict` affiche **`✔ VERDICT : TOUT FONCTIONNE — 27 contrôles réussis, aucun échec ; 4 points à connaître dans « EN ATTENTE D'AMORÇAGE » ci-dessus.`** dès que `ST_FAILED` et `ST_SKIPPED` sont vides, même avec 4 réserves actives dont `/etc/hosts` en retard et la plateforme en pause.

### 5.6 Saut non détaillé `skipped=1` et dépendances en usage mono-Mac (`Attendu` 6 et 8)

- Le seul test sauté dans `Ran 1687 tests` est `test_mca_core.SignatureTests.test_roundtrip_and_tamper` (`code/tests/test_mca_core.py:675-680`), qui saute lorsque le module tiers `cryptography` est absent du Python hôte, alors que `cryptography==43.0.0` est verrouillé et présent dans l'image locale `docker.io/local/mca-controller` déjà lancée par `code/tests/test_gitops_yaml.py` (`code/tests/gitops_yaml_suite.py`). En outre, `code/mca/tools/relever_tests.py` et `code/mca/tools/lancer_controles.py` agrègent `OK (skipped=1)` sans afficher l'identifiant ni la raison du test sauté dans le journal de `bin/check_all.sh`.
- Sur un seul Mac équipé du moteur `container` et d'au moins une image locale compatible `mca-controller` (cas vérifié sur `MacStudio1` comme sur `FastBookPro`), `bin/check_all.sh` prépare déjà `.local/venv-console` sous verrou (MCA-373) et sélectionne l'image locale par empreinte des sources (`test_gitops_yaml.py`) sans aucun accès à un autre Mac. Une fois les deux défauts MCA-325 corrigés et la vérification Ed25519 exécutée dans le relais conteneur existant, l'intégralité de la non-régression (atelier existant et clone neuf isolé) est autonome sur un seul Mac.

## 6. Inventaire et empreintes des preuves locales (`FastBookPro`)

Les chemins suivants sont relatifs au dépôt sur `FastBookPro`, ignorés par Git. Les résultats utiles sont transcrits ci-dessus pour être lisibles depuis le ticket même sans ces fichiers. Aucun journal brut, dump, secret ou artefact `.local` n'est commité.

| Fichier local | SHA-256 |
|---|---|
| `.local/state/validation-main.pKcCxl/commit.txt` | `e37a9e48cd5c3908454e8bfd08c15d2c2a40a0f00f9c5c26679ddf70dfe71b93` |
| `.local/state/validation-main.pKcCxl/machine.txt` | `49974408aedfd42796cf4047fd82db9a003c19009893df70936f58e5b555fb01` |
| `.local/state/validation-main.pKcCxl/check-all.log` | `70ed787fb30766b5860795b22d8b38703d6ae75e2afb15f6f60c04a61930a885` |
| `.local/state/validation-main.pKcCxl/check-all.exit` | `4355a46b19d348dc2f57c046f8ef63d4538ebb936000f3c9ee954a27460dd865` |
| `.local/state/validation-main.pKcCxl/carte-des-tests.json` | `49368329590b9dc2ffa0c8447f1302e63b6964538cc5e087dac81fef06b9beb1` |
| `.local/state/validation-main.pKcCxl/diagnostic.json` | `b64e56841d417d4b221a091f3f3e40e5e81d7c5ae44162932f4c295a7b7365c9` |
| `.local/state/validation-main.pKcCxl/diagnostic.stderr` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| `.local/state/validation-main.pKcCxl/diagnostic.exit` | `9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa` |
| `.local/state/validation-main.pKcCxl/verify.log` | `5b0cd64eba9c534b2b85a7994862464f906e2dd1ce132baef65c0a473ad6f745` |
| `.local/state/validation-main.pKcCxl/verify.exit` | `9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa` |
| `.local/state/validation-main.pKcCxl/summary.json` | `416cbad7c90575fa816e4690ce65daaf026ed46bf3098586f25a41ea8b394113` |
| `.local/state/validation-isole.z34B0t/commit.txt` | `e37a9e48cd5c3908454e8bfd08c15d2c2a40a0f00f9c5c26679ddf70dfe71b93` |
| `.local/state/validation-isole.z34B0t/machine.txt` | `49974408aedfd42796cf4047fd82db9a003c19009893df70936f58e5b555fb01` |
| `.local/state/validation-isole.z34B0t/check-all.log` | `30a858f61f038773b2455948129f427958e948bec71f7fa1912b388875ceef0f` |
| `.local/state/validation-isole.z34B0t/check-all.exit` | `4355a46b19d348dc2f57c046f8ef63d4538ebb936000f3c9ee954a27460dd865` |
| `.local/state/validation-isole.z34B0t/carte-des-tests.json` | `40121f5186a2d3a002d8ab5c8c353a79ac84f7e6ffa3dcb65c531dfb41fbb54b` |
| `.local/state/validation-isole.z34B0t/diagnostic.json` | `45ce44cf112c8dec8d8601f4a054414ea665046495b48986713ac301f1bf2837` |
| `.local/state/validation-isole.z34B0t/diagnostic.stderr` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| `.local/state/validation-isole.z34B0t/diagnostic.exit` | `9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa` |
| `.local/state/validation-isole.z34B0t/summary.json` | `74ea8706eca1ffff8639a3862a17489d4c6c3b4bd5795e0be7f1c6a869af6d8b` |
