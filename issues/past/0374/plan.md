# Plan d'implémentation et de vérification — MCA-374

Ce document ordonne les modifications, leurs preuves rouges puis vertes et leurs vérifications sur un Mac autonome comme entre deux Mac ; les contrats détaillés sont dans `design.md` et les prompts prêts à confier dans `supervision.md`.

---

## 0. Règles communes et organisation en lots

- **Branche de travail** : `mca-374-fiabilite-controles-mono-mac`, créée depuis `origin/main` après accord explicite de l'utilisateur et passage de l'issue dans `present/` avec l'étiquette `in progress` sur `main` (`PROJECT_RULES.md` §4.1).
- **Option retenue par défaut** : l'option recommandée **`1.1`** de `design.md` §7 est appliquée dans le lot 2 (§2.3). Si l'utilisateur choisit `1.2` ou `1.3` avant le lancement du lot 2, seul le §2.3 change comme indiqué ci-dessous.
- **Environnement de chaque shell** :
  ```bash
  export PATH=/opt/homebrew/bin:$PATH
  export PYTHONDONTWRITEBYTECODE=1
  unset MCA_TEST_CONTROLLER_IMAGE
  python3 -c 'import sys, tomllib; assert sys.version_info >= (3, 11)'
  command -v shellcheck
  command -v container
  ```
- **Discipline des tests (`AGENTS.md` §3 et `.claude/rules/checks-and-tests.md`)** :
  - Aux lots 1 et 2 : exécuter **uniquement** les contrôles unitaires et scripts shell touchés par le lot, jamais `bin/check_all.sh` complet entre deux sous-étapes.
  - Au lot 3 (validation finale avant fusion) : exécuter `bin/check_all.sh` complet **sans brider `MCA_CHECK_PROCESSUS`**, avec journal propre `L=$(mktemp /tmp/check.XXXXXX)`, d'abord dans le clone neuf isolé sous `/tmp`, puis sur l'atelier local existant autorisé, sans aucun autre Mac requis.
- **Discipline Git** : un sujet vérifié = un commit `MCA-374 : …` de 72 caractères au plus, poussé aussitôt sur `origin/mca-374-fiabilite-controles-mono-mac`. Aucun fichier de `issues/` n'est modifié sur la branche de code (le suivi est publié sur `main` par le superviseur).

---

## 1. Lot 1 — Fiabilisation des deux tests MCA-325, visibilité des sauts et relais Ed25519

Ce lot ne touche aucun script de production du cluster : il corrige les deux défauts de banc d'MCA-325 (`design.md` §1 et §2), rend tout saut `unittest` explicite dans le journal agrégé et exécute obligatoirement le test cryptographique Ed25519 dans le conteneur local du contrôleur (`design.md` §3).

### 1.1 Étape 1A — Statut sans VM sous concurrence macOS (`code/tests/test_plateforme.sh`)

**Fichier unique autorisé** : `code/tests/test_plateforme.sh`.

1. Repérer le bloc MCA-325 commençant à `appels_cluster()` (autour des lignes 211–222, juste après l'injection `lan_tunnel_up` dans `$P/bin/platform_mca.sh`).
2. Ajouter dans `$TMP/bin/ssh` (ou vérifier le faux `ssh` déjà présent dans `$TMP/bin`) qu'un appel `ssh` écrit `ssh $*` dans `$APPELS` et dort `4` secondes si `$FAKE/ssh-lent` existe, afin qu'un appel SSH imprévu dépasse le seuil de `3 s` et apparaisse dans `$APPELS`.
3. Effectuer **une passe de chauffe hors chronomètre** avant la boucle mesurée :
   ```bash
   reset; : > "$FAKE/vms"
   pf status --json --work >/dev/null 2>&1 || true
   ```
4. Remplacer la boucle `for MCA325_ARRET in false true` par trois cas mesurés (`false` sans LAN, `true` sans LAN, `false` avec table LAN active et pair distant lent/absent), chacun chronométré dans un **seul** processus `python3 -I` :
   ```bash
   for MCA325_CAS in "false:vide" "true:vide" "false:lan"; do
       MCA325_ARRET="${MCA325_CAS%%:*}"
       MCA325_MODE_LAN="${MCA325_CAS#*:}"
       reset; : > "$FAKE/vms"; echo 4 > "$FAKE/api-lente"; touch "$FAKE/ssh-lent"
       if [ "$MCA325_ARRET" = true ]; then echo '{"etat":"pause","arretee":true}' > "$MCA_ETAT_FICHIER"; fi
       if [ "$MCA325_MODE_LAN" = lan ]; then
           export MCA_LAN_PLATFORMS="mca-cluster=192.0.2.1 mca-studio=192.0.2.2"
           export MCA_LAN_SSH="mca-cluster=faux-book mca-studio=faux-studio"
           export MCA_LAN_DIRS="mca-cluster=$P mca-studio=$TMP/absent-studio"
       else
           export MCA_LAN_PLATFORMS="" MCA_LAN_SSH="" MCA_LAN_DIRS=""
       fi
       J="$(python3 -I - "$P/bin/platform_mca.sh" "$MCA325_ARRET" "$MCA325_MODE_LAN" <<'PY325'
   import json, subprocess, sys, time
   pf_bin, arret, mode_lan = sys.argv[1:4]
   t0 = time.monotonic()
   r = subprocess.run([pf_bin, "status", "--json", "--work"], capture_output=True, text=True)
   duree = time.monotonic() - t0
   print(f"MCA325 statut arretee={arret} lan={mode_lan} duree={duree:.6f} s", file=sys.stderr)
   assert r.returncode == 0, (r.returncode, r.stdout, r.stderr)
   assert duree < 3.0, f"durée {duree:.6f} s >= 3 s"
   data = json.loads(r.stdout)
   assert data.get("source") == "mac" and data.get("travail_en_cours") == [] and data.get("place_a_rendre_go") == 0, data
   print(r.stdout)
   PY325
       )" && [ -z "$(appels_cluster)" ] && ! grep -q '^ssh ' "$APPELS" &&
           ok "MCA325 --work sans VM ($MCA325_CAS)" || ko "MCA325 --work sans VM ($MCA325_CAS) : $J / $(cat "$APPELS")"
   done
   export MCA_LAN_PLATFORMS="" MCA_LAN_SSH="" MCA_LAN_DIRS=""
   ```
5. Contrôles de l'étape 1A :
   ```bash
   /bin/bash -n code/tests/test_plateforme.sh
   shellcheck code/tests/test_plateforme.sh
   /bin/bash code/tests/test_plateforme.sh
   git diff --check
   ```
   Attendu : codes `0`, les trois lignes `ok  MCA325 --work sans VM (...)` présentes, et `TOUS LES TESTS DE platform_mca.sh RÉUSSISSENT`. Commit et push immédiats.

### 1.2 Étape 1B — Sortie `Ctrl+Q` atomique et nettoyage sans masquage (`code/tests/test_console_ui.py`)

**Fichier unique autorisé** : `code/tests/test_console_ui.py` (uniquement la classe `TestSortieProcessusMca325`).

1. Préparer ou vérifier l'environnement Python de la console dans le clone d'exécution :
   ```bash
   /bin/bash bin/console_mca.sh --installer
   /bin/bash bin/console_mca.sh --verifier
   CONSOLE_PY="$PWD/.local/venv-console/bin/python"
   ```
2. **Preuve rouge préalable** : écrire dans `TestSortieProcessusMca325` la nouvelle méthode `test_nettoyage_pids_fichier_vide_ou_tronque_ne_masque_pas_erreur` qui reproduit le comportement actuel `json.loads(chemin.read_text())` sur un fichier `pids.json` de `0` octet après une `AssertionError("échec primaire")` : constater que sans l'auxiliaire protégé, `JSONDecodeError` masque `AssertionError`.
3. Implémenter le contrat de `design.md` §2.1 dans `TestSortieProcessusMca325` :
   - Fonction statique ou auxiliaire de module `_nettoyer_pids_fichier(chemin)` entourant `read_text` / `json.loads` de `try ... except (OSError, ValueError): return`, vérifiant `isinstance(pids, list)` et ignorant `(ProcessLookupError, PermissionError)` sur `os.kill(pid, signal.SIGKILL)`.
   - Dans `programme` de `test_fin_python_apres_asyncio_et_absence_de_survivants` :
     - écriture atomique de `pids.json` dans `code` : vérifier `assert p.poll() is None`, écrire dans `pids.json.tmp` puis `os.replace('pids.json.tmp', 'pids.json')` ;
     - fonction `pids_prets()` dans `main()` : retourne `True` uniquement si `pids.json` se décode en une liste de 2 entiers `> 0` tous deux vivants (`os.kill(pid, 0)` ne lève pas `ProcessLookupError`) ; remplacer `await attendre(lambda: pathlib.Path(racine,'pids.json').exists())` par `await attendre(pids_prets)` ;
     - écriture atomique de `demande` via `demande.tmp` + `os.replace( os.path.join(racine, 'demande.tmp'), os.path.join(racine, 'demande') )` ;
     - dans le `finally:` du parent, remplacer la boucle `if chemin.exists(): for pid in json.loads(...):` par `self._nettoyer_pids_fichier(Path(root, 'pids.json'))`.
   - Dans `test_nettoyage_pids_fichier_vide_ou_tronque_ne_masque_pas_erreur`, couvrir : fichier absent, fichier vide (`""`), JSON tronqué (`"[123"`), JSON non-liste (`"{}"`), et liste contenant un PID inexistant (`[99999999]`), en vérifiant qu'une `AssertionError("échec primaire")` levée dans le `try:` remonte intacte.
4. Contrôles de l'étape 1B :
   ```bash
   (cd code/tests && PYTHONDONTWRITEBYTECODE=1 "$CONSOLE_PY" -m unittest -v test_console_ui.TestSortieProcessusMca325 test_console_ui.TestSources)
   PYTHONDONTWRITEBYTECODE=1 python3 code/mca/tools/check_project_rules.py
   git diff --check
   ```
   Attendu : codes `0`, `OK`, les 8 modes (`q`, `ctrl-q`, `action`, `exit`, `contexte`, `erreur`, `oui-test`, `oui-execution`) affichent `MCA325_SORTIE ... ; aucun survivant` en `< 1 s`, plus le test de non-masquage vert. Commit et push immédiats.

### 1.3 Étape 1C — Détail des sauts `unittest` et vérification Ed25519 obligatoire dans l'image du contrôleur

**Fichiers autorisés** :
- `code/mca/tools/relever_tests.py`
- `code/mca/tools/lancer_controles.py`
- `code/tests/test_mca_core.py` (uniquement le libellé `skipTest` de `SignatureTests.test_roundtrip_and_tamper`)
- `code/tests/gitops_yaml_suite.py`
- `code/tests/test_lancer_controles.py`
- `code/tests/test_gitops_yaml.py`
- `docs/testing/strategy.md` (uniquement la mention des sauts explicites et de la vérification Ed25519 dans le conteneur `test_gitops_yaml`)

1. Dans `code/mca/tools/relever_tests.py` :
   - Dans `ResultatReleve.addSkip(self, test, reason)` : enregistrer `d["raison_saut"] = " ".join(str(reason).split())` lorsque `d` est présent.
   - Dans `Releve.sauver` : inclure `"raison_saut": d["raison_saut"]` dans le dictionnaire sérialisé de chaque clé qui possède ce champ.
2. Dans `code/mca/tools/lancer_controles.py` :
   - Ajouter une fonction `sauts_du_groupe(groupe)` qui parcourt `t.partielle` des tâches du groupe (si le fichier existe) et collecte les paires triées `(identifiant, donnees.get("raison_saut", "motif non précisé"))` pour `cle.startswith("test:")` et `donnees.get("resultat") == "saute"`.
   - Dans `afficher_groupe(groupe, direct)` : juste après `print(f"{ran}\n\n{verdict}")`, pour chaque `(identifiant, raison)` retourné par `sauts_du_groupe(groupe)`, afficher `print(f"  sauté  {identifiant} : {raison}")`.
3. Dans `code/tests/gitops_yaml_suite.py` :
   - Généraliser ou ajouter à côté de `expected_yaml_version(code_dir=CODE)` une aide `expected_locked_version(package, code_dir=CODE)` lisant `code/images/locks/controller.pip.txt`.
   - Dans `test_runtime_and_current_sources` de `GitOpsYamlTests` :
     - vérifier `import cryptography` et `self.assertEqual(cryptography.__version__, expected_locked_version("cryptography", CODE))` ;
     - charger `tests/test_mca_core.py` depuis `CODE / "tests/test_mca_core.py"` (via `importlib.util.spec_from_file_location`), exécuter `SignatureTests("test_roundtrip_and_tamper")` dans un `unittest.TestResult()` neuf, et exiger `self.assertEqual(result.skipped, [])`, `self.assertEqual(result.failures, [])`, `self.assertEqual(result.errors, [])`, `self.assertEqual(result.testsRun, 1)`.
   - Mettre à jour le message de `self.skipTest(...)` dans `code/tests/test_mca_core.py` : `"cryptography absent du Python hôte (exécuté dans l'image du contrôleur par test_gitops_yaml)"`.
4. Ajouter les tests correspondants dans `code/tests/test_lancer_controles.py` (un test sauté affiche bien son identifiant et sa raison sous `OK (skipped=1)`) et dans `code/tests/test_gitops_yaml.py` (vérifier `expected_locked_version("cryptography")` et la réussite sans saut de `test_gitops_yaml`). Mettre à jour `docs/testing/strategy.md`.
5. Contrôles de l'étape 1C :
   ```bash
   (cd code/tests && PYTHONDONTWRITEBYTECODE=1 python3 -m unittest -v test_lancer_controles test_mca_core.SignatureTests test_gitops_yaml)
   PYTHONDONTWRITEBYTECODE=1 python3 code/mca/tools/check_project_rules.py
   git diff --check
   ```
   Attendu : codes `0`, `OK`, les 9 cas internes de `gitops_yaml_suite` (incluant désormais la preuve `cryptography` + Ed25519) réussissent dans le conteneur local. Commit et push immédiats.

---

## 2. Lot 2 — Correction des diagnostics locaux, usage mono-Mac et cohérence `diagnose` / `--verify`

Ce lot implémente `design.md` §4 et §5 (selon l'option `1.1` par défaut).

### 2.1 Étape 2A — Digests OCI `manifest` et `config` (`images-decalees`)

**Fichiers autorisés** :
- `code/mca/tools/image_archive.sh`
- `code/mca/tools/diagnostic.sh`
- `code/mca/tools/diagnostic_helper.py`
- `code/tests/test_download_script_helpers.sh`
- `code/tests/test_diagnostic_helper.py`
- `code/tests/test_plateforme.sh`

1. **Preuve rouge préalable** : dans `code/tests/test_diagnostic_helper.py` (ou en modifiant temporairement la ligne `'imageID': 'sha256:' + config_digest` dans `code/tests/test_plateforme.sh:923`), constater qu'avec le code actuel `diagnostic_helper.py:732` émet à tort `images-decalees` sur le cas `'sain'` dès que le pod porte le vrai `imageID` containerd (`sha256:<config_digest>`).
2. Implémenter `design.md` §4.1 :
   - Dans `code/mca/tools/image_archive.sh` : ajouter `tar_arm64_digests` qui imprime `<manifest_digest>\t<config_digest>` (et réécrire `tar_arm64_digest` comme `tar_arm64_digests "$1" | cut -f1` avec `set -o pipefail` local ou fonction Python paramétrée pour préserver exactement les codes d'erreur et messages stderr).
   - Dans `code/mca/tools/diagnostic.sh` :
     - dans `diag_probe_images`, extraire `digest` et `config_digest` depuis `tar_arm64_digests "$IMAGES_DIR/$file"` et émettre `config_digest:$cd` dans le JSON `jq` ;
     - dans `diag_main`, ajouter `MCA_LAN_DIRS` à la liste `export`.
   - Dans `code/mca/tools/diagnostic_helper.py` (`images_layer`) :
     - lire `config_digest = row.get('config_digest', '')` ;
     - considérer `image_id` conforme si `digest in image_id` **ou** (`re.fullmatch(r'sha256:[0-9a-f]{64}', config_digest)` et `(image_id == config_digest or image_id.endswith('://' + config_digest))`) ;
     - sinon ajouter à `diffs` : `'imageID du pod (%s) différent du manifeste (%s) et de la config (%s) du cache' % (image_id, digest, config_digest or 'inconnu')` ;
     - enrichir `preuve` de `images-decalees` avec `'digest_config_cache': config_digest` et `'depot_suivi': self.followed_url` tout en gardant `'reference'`, `'digest_cache'` et `'ecarts'`.
3. Mettre à jour `code/tests/test_download_script_helpers.sh` (tester `tar_arm64_digests` sur archive directe, indexée et corrompue), `code/tests/test_plateforme.sh` (mettre la fixture nominale ligne 923 à `'imageID': 'sha256:' + config_digest`, ajouter un cas sain avec `'imageID': ref + '@' + digest` et un cas `images-decalees` avec `'imageID': 'sha256:' + 'e'*64`) et `code/tests/test_diagnostic_helper.py`.

### 2.2 Étape 2B — Distinction des emplacements Git (`commits-mac-decales`) et cas mono-Mac (`cluster-disparu`, `--governance-follow self`)

**Fichiers autorisés** :
- `code/mca/tools/diagnostic_helper.py`
- `code/tests/test_diagnostic_helper.py`
- `code/tests/test_plateforme.sh`
- `docs/manuals/administrator/diagnostics.md`

1. Implémenter `design.md` §4.2 sur `commits-mac-decales` (`remote_platform`) :
   - Texte explicite nommant l'atelier local et l'atelier distant de la plateforme `<master>`, distincts du dépôt central et de la gouvernance déployée.
   - Preuve conservant `'distant'`, `'local'`, `'alias'` et ajoutant `'plateforme_distante': master`, `'dossier_distant': folder`, `'dossier_local': str(self.root)`.
2. Implémenter `design.md` §4.3 :
   - Dans `engine_layer` : lorsque `self.receipt` est présent, `self.clusters is not None`, `self.name not in self.clusters` et `not self.nodes` (avec `all_nodes['code'] == 0`), émettre `cluster-disparu` (`fail`) avec dans `preuve` le reçu local, `self.clusters` et `[o.get('directory') for o in self.others if o.get('directory')]`, et proposer comme solution soit d'utiliser le dossier de la plateforme active présente sur ce Mac (si `self.others` non vide), soit de nettoyer/installer proprement (`bin/teardown_mca.sh` / `bin/setup_mca.sh`), sans émettre le faux `machines-arretees -> start`. (Conserver `arretee-par-arreter` en `info` si `stopped` est vrai et que le cluster existe dans `kiac`.)
   - Dans `remote_platform` : lorsque `required` est vrai (plateforme locale configurée en `slave` d'un master distant) et que `tunnel-ferme` ou `mac-du-master-injoignable` est émis, ajouter dans `solutions` la commande approuvée `self.command('bin/mca-init-day0-kiac_mca.sh --governance-follow self')` pour passer volontairement en usage mono-Mac autonome (tout en respectant l'assertion de `test_plateforme.sh:1179` interdisant les renvois vagues comme `lancez un diagnostic`, `lisez la sortie`, `--governance-status` ou ` describe `).

### 2.3 Étape 2C — Cohérence des verdicts `diagnose` et `--verify` (`design.md` §5, option `1.1` par défaut)

*(Si l'utilisateur arbitre `1.2` avant ce lot : retirer en plus `if [ ! -t 0 ] && ! mac_hosts_est_prive; then VERIFY_HOSTS_STATUS=pending; fi` dans `verify_mac_hosts` et tester `failed` avec et sans TTY. Si l'utilisateur arbitre `1.3` : sauter uniquement l'étape 2C.)*

**Fichiers autorisés** :
- `code/mca/tools/diagnostic_helper.py`
- `bin/mca-init-day0-kiac_mca.sh` (uniquement `print_verdict`)
- `code/tests/test_plateforme.sh`
- `code/tests/test_diagnostic_helper.py`
- `code/tests/test_day0_generation.sh`
- `docs/manuals/administrator/diagnostics.md`
- `docs/manuals/administrator/verification.md`
- `docs/manuals/commands/all-commands.md` (uniquement le paragraphe « Lire la fin (MCA-352) » au §2.3)

1. Dans `code/mca/tools/diagnostic_helper.py` :
   - Dans `cluster_network_layer()` (lignes 1072–1077) : remplacer `self.missing('IA locale', 'omlx-depuis-cluster', 'worker de réparation absent : ...')` par :
     `self.add('IA locale', 'omlx-depuis-cluster', 'info', 'Aucun worker de réparation en cours ; seul le chemin depuis le contrôleur a été vérifié.', {'worker_reparation_actif': False})`
     (le cas où aucun contrôleur `Ready` n'existe aux lignes 1061–1064 continue d'appeler `self.missing(...)` et garde la couverture `non_releves` de `omlx-depuis-cluster` !).
   - Dans `render(report)` (autour des lignes 1170–1178) : si `report['verdict'] == 'INCOMPLET'` et qu'il existe au moins un constat `c['statut'] == 'pending'`, insérer avant `Verdict : INCOMPLET` la ligne :
     `lines.append('Réserves : ' + ', '.join(dict.fromkeys(c['id'] for c in report['constats'] if c['statut'] == 'pending')))`
     (la dernière ligne des cas sans panne reste `Verdict : ...`, conformément à `test_plateforme.sh:1200`).
2. Dans `bin/mca-init-day0-kiac_mca.sh` (`print_verdict`, lignes 4907–4914) :
   ```bash
   elif [ "$attente" -gt 0 ]; then
       ligne=" ✔ VERDICT : CONTRÔLES RÉUSSIS AVEC RÉSERVES — $ok contrôle$([ "$ok" -eq 1 ] || echo s) réussi$([ "$ok" -eq 1 ] || echo s), aucun échec ; $attente point$([ "$attente" -eq 1 ] || echo s) à connaître dans « EN ATTENTE D'AMORÇAGE » ci-dessus."
   else
       ligne=" ✔ VERDICT : TOUT FONCTIONNE — $ok contrôle$([ "$ok" -eq 1 ] || echo s) réussi$([ "$ok" -eq 1 ] || echo s), aucun échec."
   fi
   ```
3. Mettre à jour les tests et la documentation au même commit :
   - Dans `code/tests/test_plateforme.sh` :
     - au cas `'worker absent'` (ligne 1053 / 1163) : vérifier désormais `report['complet'] is True`, `report['verdict'] == 'RIEN À SIGNALER'` et la présence du constat `id == 'omlx-depuis-cluster'` avec `statut == 'info'` ;
     - ajouter un cas `'avertissement et contrôle non relevé'` (par exemple `model='autre'` **et** `archive_absent=True`) vérifiant `report['verdict'] == 'INCOMPLET'` et la présence de la ligne `Réserves : omlx-modele-ou-cle` dans `render(report)` ;
     - vérifier que `seen == diag.IDS` et `verdicts == {'PANNE', 'INCOMPLET', 'AVERTISSEMENTS', 'RIEN À SIGNALER'}` restent vrais.
   - Dans `code/tests/test_day0_generation.sh` (lignes 1134–1137) : mettre à jour les deux cas `1 point en attente` et `2 points en attente` vers `✔ VERDICT : CONTRÔLES RÉUSSIS AVEC RÉSERVES — ...`, tout en gardant `✔ VERDICT : TOUT FONCTIONNE — ...` pour `0` point en attente.
   - Mettre à jour `docs/manuals/administrator/diagnostics.md`, `docs/manuals/administrator/verification.md` et le seul paragraphe « Lire la fin (MCA-352) » de `docs/manuals/commands/all-commands.md`.
4. Contrôles de fin du lot 2 (regroupant 2A, 2B et 2C) :
   ```bash
   /bin/bash -n code/mca/tools/image_archive.sh code/mca/tools/diagnostic.sh bin/mca-init-day0-kiac_mca.sh code/tests/test_download_script_helpers.sh code/tests/test_plateforme.sh code/tests/test_day0_generation.sh
   shellcheck code/mca/tools/image_archive.sh code/mca/tools/diagnostic.sh bin/mca-init-day0-kiac_mca.sh code/tests/test_download_script_helpers.sh code/tests/test_plateforme.sh code/tests/test_day0_generation.sh
   /bin/bash code/tests/test_download_script_helpers.sh
   (cd code/tests && PYTHONDONTWRITEBYTECODE=1 python3 -m unittest -v test_diagnostic_helper test_console_catalogue test_console_deroule)
   /bin/bash code/tests/test_plateforme.sh
   /bin/bash code/tests/test_day0_generation.sh
   PYTHONDONTWRITEBYTECODE=1 python3 code/mca/tools/check_project_rules.py
   git diff --check
   git diff -U0 -- docs/manuals/commands/all-commands.md
   ```
   Attendu : tous les codes retour à `0`, `TOUS LES TESTS DE platform_mca.sh RÉUSSISSENT`, `TOUS LES CONTRÔLES DE GÉNÉRATION RÉUSSISSENT`, `RÈGLES DU PROJET : CONFORMES`. Un commit par sous-étape (2A, 2B, 2C) ou un commit propre par sujet logique (`<= 72` caractères), poussé aussitôt.

---

## 3. Lot 3 — Validation complète mono-Mac (clone neuf isolé et atelier local existant)

Ce lot prouve les critères `Attendu` 6, 7, 8 et 9 **sans nécessiter de second Mac connecté**.

### 3.1 Étape 3A — Contrôle automatique complet non bridé dans un clone neuf isolé

Depuis un clone neuf créé sous `/tmp` à partir de `origin` sur la branche `mca-374-fiabilite-controles-mono-mac` (sans copier `.local/venv-console` ni `.local/offline-images`) :

```bash
export PATH=/opt/homebrew/bin:$PATH
export PYTHONDONTWRITEBYTECODE=1
unset MCA_TEST_CONTROLLER_IMAGE MCA_VENV_CONSOLE MCA_CHECK_PROCESSUS
ETAT_JETABLE="$(mktemp /tmp/mca374-etat.XXXXXX)"
rm -f "$ETAT_JETABLE"
L="$(mktemp /tmp/check-mca374-clone.XXXXXX)"
MCA_ETAT_FICHIER="$ETAT_JETABLE" bin/check_all.sh > "$L" 2>&1
RC=$?
echo "EXIT=$RC JOURNAL=$L"
grep -E "Environnement de la console|ÉCHEC|VERTS|^Ran |sauté|SAUT" "$L"
rm -f "$ETAT_JETABLE"
```

**Critères impératifs de réussite** :
1. `EXIT=0` et ligne finale `TOUS LES CONTRÔLES SONT VERTS`.
2. Ligne `Environnement de la console : .../bin/python (...)` présente (préparation automatique réussie dans le clone neuf).
3. Deux bilans `Ran N tests` suivis de `OK` : suites Python unitaires et **tests d'écran de la console réellement exécutés** (`>= 355` tests, zéro erreur).
4. Si `cryptography` est absent du Python hôte : `OK (skipped=1)` suivi de la ligne explicite `  sauté  test_mca_core.SignatureTests.test_roundtrip_and_tamper : cryptography absent du Python hôte (exécuté dans l'image du contrôleur par test_gitops_yaml)`, tandis que `test_gitops_yaml` est vert sans saut.
5. `git status --short` vide après la fin du contrôle.

### 3.2 Étape 3B — Validation sur l'atelier local existant et relevé diagnostic réel mono-Mac

Dans une session expressément autorisée sur l'atelier du Mac courant (par exemple `/Users/fire/code/projects/arm/mca` et `/Users/fire/code/projects/arm/mca-studio` sur `MacStudio1`) :

1. Vérifier que l'arbre de travail de l'atelier est propre avant toute bascule temporaire ; noter le commit et la branche de départ pour les restaurer à l'identique en fin de lot (`Attendu` 9).
2. Basculer sans fusion en lecture détachée (`git checkout --detach <SHA_LIVRE>`) ou sur `mca-374-fiabilite-controles-mono-mac`, lancer `bin/check_all.sh` complet non bridé avec `MCA_ETAT_FICHIER` jetable et journal `mktemp`, et vérifier les mêmes critères verts qu'en §3.1.
3. Relever le diagnostic réel **sans rediriger `MCA_ETAT_FICHIER`** (règle MCA-372) :
   - sur `/Users/fire/code/projects/arm/mca` (`MacStudio1`) : vérifier que le reçu résiduel d'`mca-cluster` signale désormais clairement `cluster-disparu` et pointe vers `/Users/fire/code/projects/arm/mca-studio` au lieu du faux `machines-arretees` ;
   - sur la plateforme en marche du Mac (`/Users/fire/code/projects/arm/mca-studio` sur `MacStudio1`, ou `/Users/fire/code/projects/arm/mca` sur `FastBookPro` lorsque l'utilisateur le souhaite) : vérifier que **`images-decalees` a disparu** sans même relancer d'alignement (car le pod `sha256:f1882b61...` correspond bien au `config_digest` de l'archive `sha256:2a342929...` !), que `omlx-depuis-cluster` au repos est en `info` (plus de faux `INCOMPLET` dû au worker absent), et que si `/etc/hosts` n'a pas encore été mis à jour, `diagnose` affiche `AVERTISSEMENTS` et `--verify` hors TTY affiche `CONTRÔLES RÉUSSIS AVEC RÉSERVES` (plus de faux « `TOUT FONCTIONNE` »).
4. **Geste utilisateur optionnel (dans son propre terminal interactif uniquement)** :
   - Pour aligner `/etc/hosts` du Mac sur la passerelle courante : `bin/mca-init-day0-kiac_mca.sh --update-hosts` (mot de passe `sudo` du Mac).
   - Sur `MacStudio1` (`/Users/fire/code/projects/arm/mca-studio`), si l'utilisateur souhaite utiliser `mca-studio` en mono-Mac autonome pendant que `FastBookPro` est débranché : `bin/mca-init-day0-kiac_mca.sh --governance-follow self` (et inversement à la reconnexion si souhaité). Toute modification temporaire de gouvernance est notée et rétablie si elle n'était faite que pour l'essai.
5. Restaurer la branche et le commit initiaux de l'atelier (`git switch main`), vérifier `git status --short` vide, et transmettre tous les SHA, durées et empreintes SHA-256 des journaux au superviseur pour publication sur `main`.
