# Conception des correctifs et demande d'arbitrage — MCA-374

Ce document définit les contrats techniques exacts permettant de fiabiliser les contrôles automatiques et les diagnostics locaux sur un seul Mac comme entre deux Mac, ainsi que l'unique arbitrage fonctionnel tranché par l'utilisateur le 17/11/2026 (option `1.1` approuvée).

---

## 1. Test de statut sans VM (`code/tests/test_plateforme.sh`, `Attendu` 2 et 7)

### 1.1 Contrat conservé

- La commande de production `bin/platform_mca.sh status --json --work` n'est **pas** modifiée : son exécution nominale hors évaluation initiale d'inodes neufs sur macOS vaut `0,13 s` à `0,38 s` sans aucun appel `kubectl` au cluster ni appel SSH.
- Le seuil contractuel strictement inférieur à **3 secondes** (`< 3`), l'absence totale d'appel cluster (`[ -z "$(appels_cluster)" ]`) et le contrat JSON (`.source == "mac" and .travail_en_cours == [] and .place_a_rendre_go == 0`) sont **intégralement conservés**.

### 1.2 Correction du banc

Dans `code/tests/test_plateforme.sh` (autour des lignes 211–222) :

1. **Préchauffage hors chronomètre** : juste avant la boucle mesurée, exécuter une passe à blanc (`reset; : > "$FAKE/vms"; pf status --json --work >/dev/null 2>&1 || true`) afin que `EndpointSecurity` (`syspolicyd`) valide une fois pour toutes les nouveaux inodes exécutables de `$P/bin/platform_mca.sh` et de `$TMP/bin/*` avant le début du chronométrage.
2. **Mesure directe dans un unique processus Python** : au lieu d'inclure le démarrage d'un second `python3 -c` dans la fenêtre chronométrée, mesurer `subprocess.run([pf_path, 'status', '--json', '--work'], capture_output=True, text=True)` entouré de `time.monotonic()` dans un seul appel `python3 -I` qui vérifie `< 3.0` et imprime la durée exacte et la sortie JSON.
3. **Couverture mono-Mac avec table LAN active et pair absent** : étendre la boucle à trois scénarios :
   - `arretee=false` sans table LAN ;
   - `arretee=true` sans table LAN ;
   - `arretee=false` avec `MCA_LAN_PLATFORMS="mca-cluster=192.0.2.1 mca-studio=192.0.2.2"` et `MCA_LAN_SSH="mca-cluster=faux-book mca-studio=faux-studio"` (faux `ssh` enregistrant tout appel dans `$APPELS` et dormant 5 s s'il était appelé) : exiger `< 3 s`, zéro appel `kubectl` cluster **et** zéro appel `ssh`.

---

## 2. Test de sortie `Ctrl+Q` et nettoyage des descendants (`code/tests/test_console_ui.py`, `Attendu` 3)

### 2.1 Contrat

Dans `TestSortieProcessusMca325.test_fin_python_apres_asyncio_et_absence_de_survivants` (`code/tests/test_console_ui.py:5016-5131`) :

1. **Publication atomique des fichiers témoins** :
   - Dans le sous-processus `code` lancé par `GroupeReleves.lancer`, créer `p = subprocess.Popen(...)`, vérifier `assert p.poll() is None`, écrire `json.dumps([os.getpid(), p.pid])` dans `pids.json.tmp` avec `flush()`, puis publier par `os.replace("pids.json.tmp", "pids.json")`. Le chemin `pids.json` n'apparaît jamais vide ni partiellement écrit.
   - Dans `main()`, publier de même l'horodatage `demande` via `demande.tmp` puis `os.replace()`.
2. **Barrière d'attente complète avant déclenchement de la sortie** :
   - Remplacer `await attendre(lambda: pathlib.Path(racine, 'pids.json').exists())` par une fonction locale `pids_prets()` qui lit et décode `pids.json`, vérifie qu'il s'agit d'une liste de deux entiers strictement positifs `[pid_parent, pid_enfant]`, et vérifie que les deux processus existent (`os.kill(pid, 0)`) **avant** d'envoyer `q`, `ctrl+q`, `action_quit()`, `exit()`, l'erreur ou `Oui`.
3. **Absence totale de masquage dans `finally:`** :
   - Extraire un petit auxiliaire réutilisable `_nettoyer_pids_fichier(chemin)` appelé dans le `finally:` du processus parent :
     ```python
     def _nettoyer_pids_fichier(chemin: Path) -> None:
         try:
             pids = json.loads(chemin.read_text(encoding="utf-8"))
         except (OSError, ValueError):
             return
         if not isinstance(pids, list):
             return
         for pid in pids:
             if isinstance(pid, int) and pid > 0:
                 try:
                     os.kill(pid, signal.SIGKILL)
                 except (ProcessLookupError, PermissionError):
                     pass
     ```
   - Ainsi, si le sous-processus meurt avant d'avoir publié `pids.json` ou laisse un fichier corrompu lors d'un test négatif, le `finally:` ne lève jamais `JSONDecodeError` et laisse remonter intacte l'assertion ou l'expiration du bloc `try:`.
4. **Test unitaire dédié au non-masquage** :
   - Ajouter dans `TestSortieProcessusMca325` une méthode `test_nettoyage_pids_fichier_vide_ou_tronque_ne_masque_pas_erreur` vérifiant qu'avec un `pids.json` de `0` octet, un JSON tronqué `"[123,"` et un fichier absent, une `AssertionError("échec initial")` levée dans un bloc `try: ... finally: _nettoyer_pids_fichier(chemin)` remonte telle quelle sans être remplacée par `JSONDecodeError`.

---

## 3. Visibilité des sauts `unittest` et exécution obligatoire d'Ed25519 sur un Mac autonome (`Attendu` 6 et 8)

### 3.1 Affichage explicite des tests sautés dans `bin/check_all.sh`

- Dans `code/mca/tools/relever_tests.py` (`ResultatReleve.addSkip`, ligne 335) : enregistrer le motif du saut dans les données de la clé courante (`d["raison_saut"] = str(reason)`), et le conserver dans le JSON de la carte partielle (`sauver`).
- Dans `code/mca/tools/lancer_controles.py` :
  - Ajouter un extracteur léger des sauts depuis les cartes partielles (ou, hors relevé de carte, depuis la sortie verbeuse si disponible) ;
  - Dans `afficher_groupe`, lorsque `somme.get("skipped")` est non nul, afficher sous la ligne de verdict `OK (skipped=k)` une ligne par test sauté connu : `  sauté  <identifiant> : <raison>`. Aucun saut ne reste anonyme dans le journal agrégé.

### 3.2 Vérification réelle de `SignatureTests.test_roundtrip_and_tamper` dans le conteneur du contrôleur

- Sur macOS, le Python système ou Homebrew n'embarque pas nécessairement `cryptography` (`test_mca_core.py:675-680` saute alors localement), tandis que `docker.io/local/mca-controller` embarque `cryptography==43.0.0` (`code/images/locks/controller.pip.txt:14`).
- Dans `code/tests/gitops_yaml_suite.py` (`test_runtime_and_current_sources`), vérifier que `cryptography` est importable à la version exacte verrouillée dans `code/images/locks/controller.pip.txt` (`expected_locked_version(code_dir, "cryptography")`), importer `tests.test_mca_core` depuis `/workspace/code/tests/test_mca_core.py`, exécuter `SignatureTests("test_roundtrip_and_tamper")` via `unittest.TestResult()`, et exiger `result.wasSuccessful()` **et** `len(result.skipped) == 0`.
- Résultat : zéro conteneur supplémentaire démarré (`0 s` de surcoût VM), et le test cryptographique Ed25519 complet est garanti exécuté à chaque `bin/check_all.sh` sur un seul Mac, même dans un clone neuf sans `cryptography` sur l'hôte. Préciser aussi dans le motif de `skipTest` de `code/tests/test_mca_core.py:680` : `"cryptography absent du Python hôte (couvert dans l'image par test_gitops_yaml)"`.

---

## 4. Résolution du faux positif `images-decalees`, distinction des emplacements Git et aide mono-Mac (`Attendu` 4 et 7)

### 4.1 Digests OCI `manifest` et `config` (`image_archive.sh`, `diagnostic.sh`, `diagnostic_helper.py`)

1. **`code/mca/tools/image_archive.sh`** :
   - Conserver `tar_arm64_digest` intacte (compatibilité ascendante avec tous ses appelants shell et `test_download_script_helpers.sh`).
   - Ajouter `tar_arm64_digests` qui lit exactement les mêmes métadonnées vérifiées par SHA-256 et imprime sur une seule ligne `<manifest_digest>\t<config_digest>` pour l'unique entrée `linux/arm64` (code `1` sinon). Factoriser le script Python interne pour ne pas dupliquer la validation OCI.
2. **`code/mca/tools/diagnostic.sh`** :
   - Dans `diag_probe_images`, appeler `tar_arm64_digests "$IMAGES_DIR/$file"` pour obtenir `digest` (manifeste ARM64) et `config_digest` (configuration ARM64), et ajouter `config_digest:$cd` dans l'objet JSON émis par `jq`.
   - Dans `diag_main` (ligne 69), exporter explicitement `MCA_LAN_DIRS` aux côtés de `MCA_LAN_SSH` et `MCA_LAN_PLATFORMS`.
3. **`code/mca/tools/diagnostic_helper.py` (`images_layer`)** :
   - Pour chaque conteneur de pod dont `container.get('image') == ref`, lire `image_id = container.get('imageID', '')` et accepter `image_id` comme conforme si et seulement si l'une des deux conditions suivantes est vraie :
     - `digest in image_id` (cas d'un tirage par registre exposant `...@sha256:<manifest_digest>` ou d'une fixture historique) ;
     - `config_digest` est un digest `sha256:[0-9a-f]{64}` valide **et** `image_id == config_digest` (ou `image_id.endswith('://' + config_digest)`), ce qui correspond exactement au comportement réel de K3s / CRI-containerd après `ctr -n k8s.io images import`.
   - Si aucun des deux digests attendus ne correspond, conserver l'écart dans `diffs` en précisant les deux références : `'imageID du pod (%s) différent du manifeste (%s) et de la config (%s) du cache' % (image_id, digest, config_digest or 'inconnu')`.
   - Enrichir la preuve de `images-decalees` sans casser les clés existantes :
     `{'reference': ref, 'digest_cache': digest, 'digest_config_cache': config_digest, 'depot_suivi': self.followed_url, 'ecarts': diffs}`.
4. **Tests** :
   - Dans `code/tests/test_plateforme.sh` (ligne 923), remplacer dans la fixture nominale `'imageID': digest` par `'imageID': 'sha256:' + config_digest` (comportement réel de K3s !), ajouter un cas nominal acceptant `@sha256:` + manifeste, et ajouter un cas d'écart `imageID` divergent (`'sha256:' + 'e'*64` → `images-decalees` en `pending`).
   - Étendre `code/tests/test_download_script_helpers.sh` et `code/tests/test_diagnostic_helper.py` pour couvrir `tar_arm64_digests` et les deux formes d'`imageID`.

### 4.2 Distinction explicite entre dépôt Git principal, atelier distant et plateforme déployée (`commits-mac-decales`)

Dans `code/mca/tools/diagnostic_helper.py` (`remote_platform`, lignes 941–945) :

- Remplacer le texte ambigu `« Les deux dossiers mca sont sur des commits différents. »` par :
  `« L’atelier Git local et l’atelier Git distant de %s ne sont pas sur le même commit (distinct du dépôt central et de la gouvernance déployée). » % master`
- Enrichir `preuve` tout en conservant les clés historiques `distant`, `local`, `alias` :
  ```python
  {
      'plateforme_distante': master,
      'alias': alias,
      'dossier_distant': folder,
      'distant': lines[1],
      'dossier_local': str(self.root),
      'local': head['out'].strip(),
  }
  ```
- Adapter la solution pour nommer explicitement le dossier distant concerné :
  `'Synchroniser l’atelier local (%s) et l’atelier distant (%s sur %s) par git pull --ff-only avant une démonstration LAN.' % (self.root, folder, alias)`

### 4.3 Deux cas réels mono-Mac observés sur `MacStudio1`

1. **Reçu local obsolète ou installation inachevée alors que le cluster n'existe pas dans `kiac` (`engine_layer`, lignes 409–431)** :
   - Aujourd'hui, si `.local/state/platform-installation.json` existe (par exemple `"state": "installing"` résiduel dans `/Users/fire/code/projects/arm/mca` sur `MacStudio1`) mais que `self.clusters is not None`, `self.name not in self.clusters` et `not self.nodes`, `engine_layer` émet à tort `machines-arretees` avec `Solution : bin/platform_mca.sh start` (impossible puisque `kiac` ne connaît pas ce cluster), et n'atteint jamais `cluster-disparu` (bloqué derrière `if not self.running: return` dans `api_layer`).
   - Contrat corrigé dans `engine_layer` : lorsque `self.receipt` est présent, `self.clusters is not None`, `self.name not in self.clusters` et `not self.nodes` (avec `all_nodes['code'] == 0`), émettre `cluster-disparu` (`fail`) dès `engine_layer` (au lieu de `machines-arretees`), en indiquant dans `preuve` le reçu local, l'inventaire `kiac` et, si `self.others` est non vide, le dossier de l'autre plateforme active trouvée sur ce Mac (par exemple `/Users/fire/code/projects/arm/mca-studio`), avec solution explicite vers ce dossier ou vers `bin/teardown_mca.sh` / `bin/setup_mca.sh`.
2. **Plateforme locale restée en `slave` d'un master distant débranché (`remote_platform`, lignes 901–935)** :
   - Lorsqu'un Mac Studio (`mca-studio`) était `slave` de `FastBookPro` (`mca-cluster`) puis est utilisé seul sans liaison réseau, `tunnel-ferme` et `mac-du-master-injoignable` restent légitimement en `fail` tant qu'il suit ce master distant (puisque sa source GitOps est injoignable), mais leurs `solutions` doivent ajouter une seconde option explicite pour l'usage mono-Mac autonome :
     `self.command('bin/mca-init-day0-kiac_mca.sh --governance-follow self')` (accompagnée d'un geste précisant : si vous travaillez volontairement sur ce seul Mac sans le master distant, reprendre sa propre gouvernance par `--governance-follow self`).

---

## 5. Cohérence de portée entre `diagnose` et `--verify` (`Attendu` 5 et 7 — Option `1.1` approuvée)

1. **`omlx-depuis-cluster` au repos dans `diagnose` (`diagnostic_helper.py:1072-1077`)** :
   - Lorsque le contrôleur `mca-controller` est `Ready` et a été sondé, mais qu'aucun pod Job éphémère `repair` n'est en cours d'exécution dans `mca-workers` (état normal 100 % du temps au repos, en `Pause` comme en `Production`), ne plus appeler `self.missing(...)` (qui forçait `complet=False` et `Verdict : INCOMPLET` en permanence).
   - Émettre à la place un constat informatif :
     `self.add('IA locale', 'omlx-depuis-cluster', 'info', 'Aucun worker de réparation en cours ; seul le chemin depuis le contrôleur a été vérifié.', {'worker_reparation_actif': False})`
   - Conserver `self.missing('IA locale', 'omlx-depuis-cluster', ...)` uniquement lorsqu'aucun contrôleur `Ready` n'existe pour tester le chemin depuis le cluster, ou lorsque l'exécution `kubectl exec` vers le contrôleur ou vers un worker réellement présent échoue / expire.
   - Conséquence : une plateforme saine au repos obtient enfin `complet=True` et `Verdict : RIEN À SIGNALER` (ou `Verdict : AVERTISSEMENTS` s'il existe un constat `pending` comme `/etc/hosts` en retard).
2. **Non-masquage des avertissements quand un contrôle est réellement non relevé (`diagnostic_helper.py:1170-1178`)** :
   - Conserver l'ensemble fermé des valeurs JSON `report['verdict']` dans `{'PANNE', 'INCOMPLET', 'AVERTISSEMENTS', 'RIEN À SIGNALER'}` (aucune rupture pour la console ni les lecteurs JSON).
   - Dans `render(report)`, lorsque `report['verdict'] == 'INCOMPLET'` **et** qu'au moins un constat a `statut == 'pending'`, insérer juste avant `Verdict : INCOMPLET` la ligne explicite :
     `Réserves : <id1>, <id2>` (liste dédupliquée des identifiants `pending`), afin qu'un contrôle non relevé ne cache jamais visuellement les avertissements actifs.
3. **Suppression du vert trompeur « `TOUT FONCTIONNE` » avec réserves dans `--verify` (`bin/mca-init-day0-kiac_mca.sh:4907-4914`)** :
   - Conserver les codes de sortie existants (`0` aucun échec, `1` au moins un échec, `3` seul oMLX non joué) et conserver la règle d'MCA-350 sur `verify_mac_hosts` (`failed` en terminal interactif `-t 0` ou hôtes privés, `pending` sans terminal interactif).
   - Dans `print_verdict()` :
     - si `echecs == 0`, `nonjoues == 0` et **`attente == 0`** : conserver ` ✔ VERDICT : TOUT FONCTIONNE — N contrôle(s) réussi(s), aucun échec.` ;
     - si `echecs == 0`, `nonjoues == 0` et **`attente > 0`** : afficher **` ✔ VERDICT : CONTRÔLES RÉUSSIS AVEC RÉSERVES — N contrôle(s) réussi(s), aucun échec ; P point(s) à connaître dans « EN ATTENTE D'AMORÇAGE » ci-dessus.`** (toujours `EXIT=0`).
   - Vérification de compatibilité console : `code/mca/console/deroule.py` n'examine que le code de retour (`0`, `1`, `3`) et l'expression `LES TESTS PASSENT SAUF oMLX` (ligne 221). Aucun scénario de la console n'est cassé, et l'administrateur ne voit plus jamais « `TOUT FONCTIONNE` » lorsque `/etc/hosts` est en retard, que la plateforme est en pause ou que le jeton Woodpecker manque.

---

## 6. Garanties mono-Mac et multi-Mac (`Attendu` 6, 7, 8)

- **Atelier local existant sur un seul Mac (`MacStudio1` ou `FastBookPro`, sans autre Mac branché)** :
  - `bin/check_all.sh` réutilise `.local/venv-console` s'il vérifie tous les pins de `config/requirements-console.txt`, sélectionne l'image locale `mca-controller` correspondant aux quatre sources courantes (`src-2b6ef9b3885ad0e6`), exécute les 355+ tests d'écran, exécute les 9 cas YAML + le test Ed25519 dans le conteneur local sans réseau, et termine avec `EXIT=0` et `TOUS LES CONTRÔLES SONT VERTS`.
- **Clone neuf isolé sur un seul Mac (`/tmp/mca-374-clone-...`)** :
  - Même lorsque `origin` est une URL SSH (`forgejostudio:fire/mca.git`), `console_venv_preparer` installe automatiquement `.local/venv-console` via `bin/console_mca.sh --installer` sous le verrou de `lancer_controles.py`, `test_download_script_helpers.sh` traite l'absence de `.local/offline-images/` comme non applicable au clone neuf (MCA-313), et `test_gitops_yaml.py` trouve l'image `mca-controller` dans le moteur `container` du Mac sans lire `.local/offline-images/` ni joindre un autre Mac.
- **Cas multi-Mac conservé** :
  - Les suites `test_lan.sh`, `test_gitops_lan.py` et les cas multi-Mac de `test_diagnostic_helper.py` et `test_plateforme.sh` restent intégralement exécutés par leurs bancs à faux SSH/HTTP déterministes, et `commits-mac-decales` nomme désormais sans ambiguïté la plateforme et le dossier d'atelier distants comparés.

---

## 7. Demande d'arbitrage n° 1 — Formulation des verdicts de vérification et de diagnostic lorsqu'une plateforme est au repos ou présente des réserves

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?**
   On parle du message de conclusion affiché à l'administrateur par les deux commandes de contrôle d'état d'une plateforme MCA — la vérification d'intégrité et le diagnostic — utilisées au quotidien et avant les démonstrations, sur un Mac seul comme sur deux Mac.

2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - **Problème A (dans le diagnostic)** :
     - *Ce qui fonctionne déjà aujourd'hui* : le diagnostic vérifie bien que le contrôleur de la plateforme joint l'IA locale oMLX et identifie correctement les écarts locaux (adresses locales du Mac pour le navigateur, état de pause, absence normale d'un second Mac).
     - *Ce que voit concrètement l'utilisateur quand le problème se produit* : le diagnostic conclut systématiquement « `INCOMPLET` » au lieu d'indiquer que tout va bien ou qu'il y a des avertissements. De plus, lorsqu'il y a de vrais avertissements à traiter (comme les adresses locales du Mac en retard), le mot « `INCOMPLET` » prend toute la place et masque les avertissements dans le verdict final.
     - *Dans quel cas précis cela arrive* : sur **toutes** les plateformes au repos (en pause ou en production normale dès qu'aucune réparation automatique par l'IA n'est en train de tourner à la seconde même où l'on lance le diagnostic), car le diagnostic traite l'absence d'un conteneur temporaire de réparation comme un contrôle manquant. Cela n'arrive pas uniquement pendant les quelques minutes où une réparation IA est effectivement en cours.
   - **Problème B (dans la vérification d'intégrité)** :
     - *Ce qui fonctionne déjà aujourd'hui* : la vérification sépare déjà les contrôles réussis, les points encore en attente d'amorçage, l'indisponibilité éventuelle d'oMLX et les pannes franches.
     - *Ce que voit concrètement l'utilisateur quand le problème se produit* : l'encadré final affiche en majuscules « `✔ VERDICT : TOUT FONCTIONNE` » alors même que la plateforme est encore en pause, qu'aucune passe de mise à jour automatique n'a encore tourné, qu'un jeton manque, ou — lorsque la vérification est lancée sans terminal interactif — que la table d'adresses locales du Mac vise encore une ancienne adresse (ce qui empêche d'ouvrir Forgejo, Woodpecker, SonarQube et Argo CD dans le navigateur).
     - *Dans quel cas précis cela arrive* : chaque fois qu'aucun contrôle n'échoue franchement mais qu'il subsiste un ou plusieurs points dans la rubrique des réserves d'amorçage. Cela n'arrive pas lorsqu'il n'y a aucune réserve du tout (tout est réellement prêt) ni lorsqu'un contrôle échoue.

3. **Quel problème veut-on résoudre ?**
   Donner à l'administrateur une lecture cohérente et immédiatement honnête entre la vérification et le diagnostic :
   - « `TOUT FONCTIONNE` » et « `RIEN À SIGNALER` » ne doivent s'afficher que lorsqu'il n'y a **ni panne ni réserve** ;
   - une plateforme saine au repos (sans réparation IA en cours à cet instant) ne doit plus être qualifiée à tort d'« `INCOMPLET` » ;
   - dès qu'il existe des réserves (pause, amorçage inachevé, adresses locales du Mac à rafraîchir pour le navigateur), le verdict doit les annoncer clairement sans faux vert.

4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **Option 1.1 (recommandée, appliquée par défaut dans le plan)** : au repos, le diagnostic indique simplement en information qu'aucune réparation IA n'est en cours (seul le contrôleur est sondé) et peut donc conclure « `RIEN À SIGNALER` » (ou « `AVERTISSEMENTS` » s'il existe des réserves, en rappelant aussi ces réserves si un autre contrôle est réellement incomplet) ; en parallèle, la vérification réserve « `TOUT FONCTIONNE` » au cas sans aucune réserve et affiche « `CONTRÔLES RÉUSSIS AVEC RÉSERVES` » dès qu'au moins un point reste en attente, sans bloquer les automatismes lancés sans terminal.
   - **Option 1.2** : faire comme l'option `1.1`, **et en plus** mettre systématiquement la vérification en échec (« `LA PLATEFORME NE FONCTIONNE PAS ENTIÈREMENT` ») dès que la table d'adresses locales du Mac pour le navigateur est en retard, même lorsque la vérification est lancée par un automatisme sans terminal pour saisir le mot de passe du Mac.
   - **Option 1.3** : garder les formulations actuelles (« `TOUT FONCTIONNE` » suivi du rappel des points en attente dans la vérification, et « `INCOMPLET` » au repos dans le diagnostic), en corrigeant uniquement le faux avertissement sur l'image du contrôleur et le détail des messages.

### Rubriques détaillées d'arbitrage

1. **Situation actuelle** :
   Sur toute plateforme au repos, le diagnostic conclut « `Verdict : INCOMPLET` » même avec des avertissements actifs ; en parallèle, la vérification lancée sans terminal affiche « `✔ VERDICT : TOUT FONCTIONNE — 27 contrôles réussis, aucun échec ; 4 points à connaître dans « EN ATTENTE D'AMORÇAGE » ci-dessus.` » alors que les adresses locales du Mac sont en retard et que la plateforme est en pause.

2. **Question posée et pourquoi c'est à l'utilisateur de décider** :
   **Question 1 — Comment souhaitez-vous que le diagnostic et la vérification d'intégrité formulent leur verdict lorsqu'une plateforme est au repos ou présente des réserves (comme la pause ou les adresses locales du Mac à rafraîchir pour le navigateur) ?**
   Ce choix relève de l'utilisateur car il fixe le contrat visuel d'exploitation et de démonstration affiché à l'administrateur dans le terminal et dans la console, ainsi que le caractère bloquant ou non d'une table d'adresses locales en retard lors des contrôles automatiques sans terminal.

3. **Options réalistes** :

   - **Option 1.1 (Recommandée) — Verdict de réserve explicite sans bloquer les automatismes sans terminal, et plateforme au repos reconnue complète** :
     - *Ce qui se passe* : en moins de 15 secondes pour le diagnostic et lors de chaque vérification, une plateforme au repos sans écart affiche « `Verdict : RIEN À SIGNALER` » dans le diagnostic (l'absence de réparation en cours restant indiquée en simple information) et « `✔ VERDICT : TOUT FONCTIONNE` » dans la vérification. S'il existe au moins une réserve (pause, amorçage inachevé, adresses locales du Mac hors terminal interactif), le diagnostic affiche « `Verdict : AVERTISSEMENTS` » (ou rappelle la liste des réserves juste avant « `Verdict : INCOMPLET` » si une sonde a réellement échoué) et la vérification affiche « `✔ VERDICT : CONTRÔLES RÉUSSIS AVEC RÉSERVES — N contrôles réussis, aucun échec ; P point(s) à connaître dans « EN ATTENTE D'AMORÇAGE » ci-dessus.` » sans faire échouer les automatismes sans terminal. En terminal interactif, la vérification continue de signaler des adresses locales en retard comme un échec et de proposer leur mise à jour.
     - *Pour les développeurs* : aucun changement sur leurs demandes de fusion applicatives ni sur le délai de prise en charge des mises à jour.
     - *Pour l'administrateur* : plus aucun faux « `INCOMPLET` » permanent au repos ni faux « `TOUT FONCTIONNE` » quand des réserves existent ; aucune consommation mémoire ou disque supplémentaire ; une seule commande de mise à jour des adresses locales reste proposée quand celles-ci ont bougé.
     - *Pour les applications qui passent dans la chaîne* : mêmes garanties de déploiement et de contrôles préalables aux démonstrations Quick Start ; les scénarios automatisés sans navigateur ne sont pas bloqués inutilement par la table d'adresses locales du Mac.
     - *Coût et réversibilité* : une trentaine de lignes modifiées (code, tests et manuels), réversible en un seul commit en quelques minutes.

   - **Option 1.2 — Comme `1.1`, mais des adresses locales du Mac en retard mettent toujours la vérification en échec rouge, même sans terminal interactif** :
     - *Ce qui se passe* : identique à l'option `1.1`, sauf que toute vérification (y compris lancée depuis un script en arrière-plan ou par un agent sans terminal) conclut en échec (« `✗ VERDICT : LA PLATEFORME NE FONCTIONNE PAS ENTIÈREMENT` ») tant que l'administrateur n'a pas saisi le mot de passe du Mac pour aligner la table d'adresses locales, ou tant qu'une seconde plateforme sur le même Mac occupe ces adresses.
     - *Pour les développeurs* : aucun effet sur leurs demandes de fusion applicatives.
     - *Pour l'administrateur* : garantie maximale que les adresses `.local` du navigateur visent la plateforme vérifiée, mais obligation de saisir le mot de passe du Mac avant tout contrôle automatique lorsque les machines virtuelles ont changé d'adresse ou lorsque l'on bascule entre deux plateformes locales sur le même Mac.
     - *Pour les applications qui passent dans la chaîne* : aucun changement en production, mais un contrôle automatique non interactif échoue tant que la table d'adresses locales du Mac n'a pas été mise à jour manuellement.
     - *Coût et réversibilité* : environ trente-cinq lignes modifiées, réversible en un seul commit.

   - **Option 1.3 — Conserver les verdicts actuels (« `INCOMPLET` » au repos dans le diagnostic et « `TOUT FONCTIONNE` » avec rappel des points en attente dans la vérification)** :
     - *Ce qui se passe* : seuls le faux avertissement sur l'image du contrôleur et le libellé des ateliers Git distants sont corrigés ; le diagnostic continue d'afficher « `INCOMPLET` » sur toute plateforme au repos et la vérification continue d'afficher « `TOUT FONCTIONNE` » même avec quatre réserves en attente.
     - *Pour les développeurs* : aucun changement.
     - *Pour l'administrateur* : persistance de la contradiction visuelle observée sur le MacBook Pro (le diagnostic affiche « `INCOMPLET` » pendant que la vérification affiche « `TOUT FONCTIONNE` »), avec le risque de lancer une démonstration dans le navigateur sans remarquer que les adresses locales ou la pause figurent dans les réserves.
     - *Pour les applications qui passent dans la chaîne* : aucun changement.
     - *Coût et réversibilité* : aucune modification des verdicts existants, mais ne répond qu'imparfaitement à l'objectif d'éliminer tout vert trompeur.

4. **Si l'utilisateur ne décide pas** :
   Conformément à la consigne explicite donnée pour la préparation de ce dossier (*« en suivant par defaut tes recommandtations »*), le plan d'exécution et le guide de supervision sont rédigés selon **l'option `1.1`** ; aucune modification du code applicatif n'est toutefois lancée tant que l'utilisateur n'a pas donné le feu vert d'exécution (en confirmant `1.1` ou en retenant `1.2` ou `1.3`).

5. **Recommandation** :
   **Option `1.1`**, car elle supprime à la fois le faux vert « `TOUT FONCTIONNE` » de la vérification en présence de réserves et le faux « `INCOMPLET` » permanent au repos du diagnostic, tout en évitant de bloquer les vérifications automatiques sans navigateur sur une saisie de mot de passe administrateur du Mac.

6. **Tâches bloquées et tâches pouvant avancer** :
   - *Peuvent avancer sans dépendre de ce choix* : tout le premier lot (fiabilisation du test de statut rapide sans machine virtuelle, fiabilisation du test de fermeture clavier de la console, affichage explicite des tests sautés et exécution systématique du test de signature dans le conteneur local) ainsi que les corrections du diagnostic sur les empreintes d'image du contrôleur, la distinction des dossiers Git et l'accompagnement en usage mono-Mac.
   - *Dépend de la confirmation de `1.1` (ou du choix `1.2` / `1.3`)* : uniquement l'ajustement final des libellés de verdict de la vérification et du diagnostic au repos, ainsi que la mise à jour correspondante des manuels administrateur.

### Décision de l'utilisateur (17/11/2026)

Réponse de l'utilisateur citée mot pour mot : « `ok avec tes recommandations. pousse ensuite ton travail et donne le prompt pour l'executeur` ».
Décision retenue : **Option `1.1`**, intégrée à l'étape `2C` de `plan.md` avec mise à jour simultanée des manuels administrateur et des tests.

- *Détails techniques pour l'agent* : `code/mca/tools/diagnostic_helper.py:1072-1077` (`cluster_network_layer`), `1132-1134` (`finish`), `1160-1182` (`render`, statut `pending` et `Verdict : INCOMPLET`) ; `bin/mca-init-day0-kiac_mca.sh:1353-1363` (`verify_mac_hosts`, `ST_PENDING` hors TTY, décision MCA-350 `b5fceb11`) et `4893-4919` (`print_verdict`, codes retour `0`/`1`/`3`, `--repondre-oui`, `--update-hosts`, MCA-352 / MCA-371) ; `code/mca/console/deroule.py:221` (`_SAUF_OMLX`) ; `code/tests/test_plateforme.sh:1053,1086,1163,1205` ; `code/tests/test_day0_generation.sh:1130-1165` ; `docs/manuals/administrator/{diagnostics,verification}.md` ; `docs/manuals/commands/all-commands.md:173-174`.

## 8. Décisions nécessaires à la reprise de clôture

Cette section conserve les deux questions d’autorisation posées dans la session de supervision, après la validation du clone neuf et l’échec de l’atelier existant. Elles ne remettent pas en cause l’option 1.1 déjà approuvée au §7.

### Présentation fonctionnelle

- **Parcours concerné** : vérifier que les commandes de contrôle fonctionnent aussi dans le dossier habituel du Mac, avec ses images déjà téléchargées et sa plateforme locale.
- **Problème A** : le diagnostic de la plateforme active doit lire le dossier voisin `mca-studio`, qui n’est pas ouvert pour cette session. Sans cette lecture, les corrections de diagnostic restent prouvées par les bancs automatiques, sans confirmation sur cette plateforme.
- **Problème B** : tous les tests Python et d’écran passent dans l’atelier, mais le contrôle des images refuse son ancienne archive du contrôleur. Le clone neuf, sans cache, est vert. L’objectif est de valider aussi l’atelier avec une archive correspondant aux sources, sans masquer ce contrôle.
- **Réponses proposées** : autoriser la lecture diagnostique du dossier de la plateforme ; autoriser séparément la préparation de l’archive actuelle par la commande du projet. Ces gestes ne déploient aucune application et ne modifient pas la gouvernance du cluster.

### Question 1 de la session — Accès diagnostique à la plateforme locale

Situation : seul `/Users/fire/code/projects/arm/mca` est ouvert ; le diagnostic inspecte également les reçus des dossiers voisins. AGENTS.md §1 réserve à l’utilisateur l’ouverture d’un dossier extérieur.

| Option | Action et effet | Développeurs et applications | Administrateur, coût et réversibilité |
|---|---|---|---|
| 1.1 — recommandée | Autoriser les lectures diagnostiques de `/Users/fire/code/projects/arm/mca-studio`, sans modifier sa plateforme | Aucun changement des PR ni des déploiements | Permet de confirmer les diagnostics sur la plateforme ; sondes locales, sans état à rétablir |
| 1.2 | Conserver le périmètre actuel | Aucun changement | Validation réelle reportée, ticket ouvert |

Sans réponse, aucun accès à `mca-studio`. La lecture des preuves et les tests automatiques dans `mca/` peuvent avancer ; le diagnostic réel reste bloqué. Recommandation : 1.1 pour établir la preuve sur la plateforme concernée. L’utilisation du code livré pour ce relevé devra préserver les dossiers et leur état Git ; aucun changement de leur code n’est implicitement autorisé par une lecture.

### Question 2 de la session — Actualiser l’archive du contrôleur

Situation : l’atelier attend `src-2b6ef9b3885ad0e6`, mais le cache contient `src-7742c732f6b72f1b`. Le contrôle complet sort avec EXIT=1 pour cette seule archive périmée. AGENTS.md §2 interdit explicitement de modifier `.local/offline-images/` sans demande précise.

| Option | Action et effet | Développeurs et applications | Administrateur, coût et réversibilité |
|---|---|---|---|
| 2.1 — recommandée | Actualiser uniquement le contrôleur par le parcours existant, puis vérifier | Aucun changement des PR, aucun déploiement sur le cluster | Préparation locale et nouvelle validation ; durée à mesurer. Les références des sources permettent de reconstruire l’archive précédente, mais le cache change réellement |
| 2.2 | Garder le cache en l’état | Aucun changement | Le contrôle reste rouge et le ticket ouvert |

Sans réponse, le cache reste intact. Recommandation : 2.1, qui corrige l’état local sans modifier ni assouplir les tests. Les autres preuves restent acquises ; la clôture et la fusion restent bloquées.

Plan concret après accord 2.1 : depuis l’atelier propre au SHA livré, lancer `bin/offline_images_download_script_kiac_mca.sh --only controller`, conserver le journal et vérifier les références générées ; rejouer le contrôle touché, puis le contrôle automatique complet final avec état jetable et TMPDIR=/tmp ; restaurer l’état Git initial et publier les preuves. Aucun `--reload-controller` ni aucune action sur le cluster n’est inclus. L’accord explicite de fusion reste une étape distincte après validation.

Détails probants : `comments.md`, entrée de supervision du 17/11/2026 à 12:17 ; journal local `.local/state/validation-mca374/check-3b.YpqZIq`, SHA-256 `5dbf9e4c8139d0fbdf4f98e913c3170a1797832a67f0f4e355ec19b7cfde58ec`.


### Accord et résultat de la reprise

L’utilisateur répond « ok pour tes recommandatiosn », puis précise « seule consigne : ne pas redémarrer ce mac ». Les options 1.1 et 2.1 du §8 sont autorisées. Aucun redémarrage n’a été effectué. Le cache est actualisé, son contrôle ciblé et le contrôle complet final de l’atelier sont verts au SHA livré. Les lectures de la plateforme confirment les corrections OCI et worker au repos ; ses réserves réelles restent visibles. Preuves détaillées dans `comments.md`, entrée du 17/11/2026 à 13:03.

### Proposition de clôture soumise à décision

Les correctifs sont validés dans le clone neuf et dans l’atelier existant. Leur intégration à `main` reste soumise à l’accord explicite de fusion. La conception (§3.2 du plan) présentait la mise à jour de `/etc/hosts` et le passage en gouvernance autonome comme des gestes optionnels ; pourtant la quatrième case d’Attendu demande la résolution de l’écart de noms. Cette case reste donc ouverte : le diagnostic a confirmé l’écart, sans modifier le Mac.

Pour terminer les correctifs sans changer la plateforme de démonstration, la recommandation est de conserver ces réserves d’environnement, d’expliciter dans cette case la limite déjà prévue par le plan, puis de fusionner la branche validée et clore le ticket. Les développeurs reçoivent les correctifs, les applications ne sont pas redéployées ; l’administrateur conserve le choix d’actualiser les noms locaux et de reprendre sa propre gouvernance. Coût : suivi et intégration Git, sans nouveau contrôle complet pour un arbre de code identique ; intégration réversible par un commit ultérieur. L’autre possibilité est de maintenir le ticket ouvert jusqu’à la résolution des noms locaux ; elle exige une intervention interactive de l’utilisateur pour son mot de passe Mac, sans redémarrage. Sans décision, aucune fusion ni clôture, et la quatrième case reste ouverte.

Commande interactive proposée, seulement si l’utilisateur veut aligner les noms sur cette plateforme : `cd /Users/fire/code/projects/arm/mca-studio && bin/mca-init-day0-kiac_mca.sh --update-hosts`. Aucune exécution de cette commande par le superviseur.


### Décision finale de clôture

L’utilisateur répond « 1.1 » à la proposition d’intégrer les correctifs et clore en conservant les réserves d’environnement. La fusion et la clôture sont autorisées ; la quatrième case d’Attendu explicite désormais cette limite. Les noms locaux en retard et la plateforme suivant le master débranché restent visibles et ne sont pas présentés comme réparés. Aucun déploiement, changement de gouvernance, mise à jour de hosts ni redémarrage du Mac n’est inclus. Fusion poussée sur main : `6c08118181562f861f1d16933fceee3497203239`.
