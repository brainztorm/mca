# Superviser l'implémentation d'MCA-374 : confier chaque lot, puis vérifier le travail rendu

Ce document découpe `plan.md` en étapes autonomes qu'un agent d'exécution peut réaliser sans interprétation libre (en une session groupée autonome `1A → 1B → 1C → 2A → 2B → 2C → 3A` ou lot par lot en reprise), fournit le prompt complet prêt à coller et liste les commandes exactes que le superviseur rejoue pour vérifier le travail rendu.

Le détail technique des modifications et des matrices se trouve dans `plan.md` (§0 à §3) et `design.md` (§1 à §7, option `1.1` approuvée le 17/11/2026) ; ce document dit qui fait quoi, dans quel ordre et comment contrôler chaque remise.

---

## 1. Avant de commencer

### 1.1 Conditions d'autorisation

- **Accord d'implémentation et d'arbitrage** : donné le 17/11/2026 par l'utilisateur (« `ok avec tes recommandations. pousse ensuite ton travail et donne le prompt pour l'executeur` » → option `1.1` de `design.md` §7 validée, passage dans `present/` et lancement de l'exécuteur autorisés).
- **Orchestration ou sessions séparées** :
  - L'utilisateur colle le prompt d'exécution (§4.0 pour la session autonome complète sans geste utilisateur, ou §4.1 à §4.3 en cas de reprise lot par lot) dans la session de l'agent d'exécution de son choix, puis remet le compte rendu au superviseur.
  - Si l'utilisateur souhaite ultérieurement que le superviseur lance lui-même des sous-agents, son message devra contenir explicitement l'autorisation d'orchestrer pour cette tâche (`AGENTS.md`, règle n° 2).
- **Signature sincère** : le superviseur comme l'agent d'exécution signent le fil et leurs commits de leur vrai nom et de leur vrai modèle, quels qu'ils soient.

### 1.2 Message de lancement du superviseur (pour une reprise ultérieure de supervision)

```text
Tu es le superviseur d'MCA-374 (Fiabiliser les contrôles locaux après fusion et en usage mono-Mac). Lis AGENTS.md, PROJECT_RULES.md §3, §4, §7, §8 et §9, .claude/rules/checks-and-tests.md, .claude/rules/docs-read-by-code.md, ainsi que les six documents d'MCA-374 sur main.
L'option 1.1 de design.md §7 est validée et la branche mca-374-fiabilite-controles-mono-mac est ouverte sur forgejostudio:fire/mca.git.
Travaille dans ton propre clone /tmp/mca-374-sup depuis forgejostudio:fire/mca.git, sans toucher /Users/fire/code/projects/arm/mca tant que le lot 3B n'est pas atteint. Vérifie les commits livrés sur origin/mca-374-fiabilite-controles-mono-mac avec les commandes de supervision.md, consigne le résultat dans comments.md sur main, puis propose la suite sans rien coder ni fusionner sans accord explicite de ma part.
```

### 1.3 Ce que le superviseur fait et ne fait pas

- **Fait** : ouvrir et maintenir le suivi dans `present/` sur `main` ; créer la branche `mca-374-fiabilite-controles-mono-mac` depuis `main` ; transmettre le SHA de cadrage `MCA374_CADRAGE` ; exécuter dans son propre clone toutes les commandes de « Vérification du superviseur » ; consigner le résultat dans `comments.md` sur `main` ; rendre compte en français à l'utilisateur.
- **Ne fait pas** : écrire du code ou des tests, corriger lui-même un écart, fusionner dans `main`, lancer `sudo` ou `--update-hosts`, lire `.local/secrets/` ou `~/.omlx/api_key`, accéder au clone de l'exécuteur, ou croire un compte rendu sur parole sans rejouer ses vérifications.

### 1.4 Le dossier du superviseur

Le superviseur vérifie les livraisons depuis un clone jetable dans `/tmp` :

```bash
rm -rf /tmp/mca-374-sup
export PATH=/opt/homebrew/bin:$PATH
export PYTHONDONTWRITEBYTECODE=1
git clone forgejostudio:fire/mca.git /tmp/mca-374-sup
cd /tmp/mca-374-sup
python3 -c 'import sys, tomllib; assert sys.version_info >= (3, 11)'
git status --short
git rev-parse origin/main
```

Avant chaque vérification d'une remise de l'exécuteur :

```bash
cd /tmp/mca-374-sup
export PATH=/opt/homebrew/bin:$PATH
export PYTHONDONTWRITEBYTECODE=1
git fetch origin
git checkout -B mca-374-verif origin/mca-374-fiabilite-controles-mono-mac
git log -n 8 --oneline
```

Pour écrire au fil sur `main`, le superviseur revient sur `main` propre (`git switch main && git pull --ff-only`). À la fin du ticket : `rm -rf /tmp/mca-374-sup`.

---

## 2. Comment confier le travail

| Session / Lot | Objet (`plan.md`) | Gestes de l'utilisateur | Durée indicative | Façon de confier |
|---|---|---|---|---|
| **Session groupée (§4.0)** | `1A → 1B → 1C → 2A → 2B → 2C` dans `/tmp/mca-374-exec` puis `3A` (`bin/check_all.sh` complet en clone neuf `/tmp/mca-374-clean.*`), un commit poussé par sous-étape | aucun (coller le prompt §4.0) | 60 à 95 min | session dédiée de l'agent d'exécution choisie par l'utilisateur |
| Lot 1 seul (§4.1, reprise) | §1.1 à §1.3 : statut sans VM `< 3 s`, sortie `Ctrl+Q` atomique sans masquage, détail des sauts et relais Ed25519 dans le conteneur | aucun | 25 à 45 min | session de reprise si 1A–1C ne sont pas encore poussés |
| Lot 2 seul (§4.2, reprise) | §2.1 à §2.3 : digests OCI manifeste et config, distinction des ateliers Git, cas mono-Mac et cohérence des verdicts `diagnose` et `--verify` | aucun | 35 à 60 min | session de reprise après Lot 1 poussé |
| Lot 3A seul (§4.3, reprise) | §3.1 : contrôle automatique complet `bin/check_all.sh` non bridé dans un clone neuf isolé sous `/tmp` sur ce seul Mac | aucun | 10 à 20 min | session de reprise après Lot 2 poussé |
| Lot 3B (§4.4, avant fusion) | §3.2 : contrôle complet et diagnostic réel sur l'atelier du Mac courant, plus mise à jour optionnelle de `/etc/hosts` | autorisation de l'atelier ; optionnel : mot de passe Mac pour `--update-hosts` dans son terminal | 15 à 30 min | **session ouverte par l'utilisateur** une fois la session groupée (ou 1–3A) vérifiée par le superviseur |

- Les sous-étapes internes (`1A`, `1B`, `1C`, `2A`, `2B`, `2C`) restent petites et atomiques : chacune fait l'objet de ses tests ciblés, d'un commit dédié `MCA-374 : …` (`<= 72` caractères) et d'un `git push` immédiat avant de passer à la suivante. Si l'exécuteur s'interrompt en chemin, tout ce qui a été validé est déjà poussé et les prompts §4.1 à §4.3 permettent de reprendre exactement au point propre suivant sans refaire ce qui est acquis.
- **Si une vérification échoue ou contredit un contrat** : l'exécuteur s'arrête sans improviser hors périmètre, pousse un commit `WIP` si nécessaire sur sa branche (jamais sur `main`), et le superviseur interroge l'utilisateur au format `user-arbitration` (questions numérotées).

---

## 3. Entrée de supervision dans le fil après vérification

Depuis un clone propre sur `main` :

1. Ajouter une entrée à la fin de `issues/present/0374/comments.md` :
   - titre : `## AAAA-MM-JJ HH:MM — <nom réel> (<modèle réel>, supervision)` ;
   - **un paragraphe = une seule ligne** (`PROJECT_RULES.md` §4.6), aucun lien relatif, aucun chemin `issues/<temps>/NNNN` ;
   - chaque commande de vérification rejouée → son code de retour et son résultat observé (sans secret), les SHA vérifiés et la mention explicite des tests joués ou non joués.
2. Contrôler puis pousser :
   ```bash
   PYTHONDONTWRITEBYTECODE=1 python3 code/mca/tools/check_project_rules.py
   git diff --check
   git add issues/present/0374/comments.md
   git commit -m "MCA-374 : supervision des lots vérifiés"
   git push origin main
   ```
   Attendu : `RÈGLES DU PROJET : CONFORMES`, `git status --short` et `git log @{u}..` vides.

---

## 4. Prompts à confier et vérifications du superviseur

### 4.0 Session groupée autonome — Lots 1 → 2 → 3A (`1A → 1B → 1C → 2A → 2B → 2C → 3A`)

**Prérequis vérifiés par le superviseur sur `MacStudio1`** :
- Issue dans `issues/present/0374/` sur `origin/main` avec `labels: [bug, in progress]` et option `1.1` validée dans `comments.md` et `design.md` §7 ;
- Branche `origin/mca-374-fiabilite-controles-mono-mac` créée sur `forgejostudio:fire/mca.git` ;
- Moteur `container` `1.5.0` actif (`status: running`) et image `local/mca-controller:src-2b6ef9b3885ad0e6` présente localement.

**Prompt autonome complet à donner à l'agent d'exécution** (remplacer `<SHA_CADRAGE>` par le SHA de tête de `origin/main` fourni par le superviseur dans le chat) :

```text
Tu es l'IA d'exécution d'MCA-374 (Fiabiliser les contrôles locaux après fusion et en usage mono-Mac). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits et ton compte rendu de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Tu exécutes la session groupée autonome d'MCA-374 dans cet ordre strict : 1A → 1B → 1C → 2A → 2B → 2C → 3A. Ne saute aucune étape, ne regroupe jamais deux étapes dans un même commit et ne commence pas 3B ni aucune fusion dans main.

Dossiers autorisés : uniquement ton clone de travail /tmp/mca-374-exec sur la branche mca-374-fiabilite-controles-mono-mac depuis forgejostudio:fire/mca.git, ton clone neuf de validation finale /tmp/mca-374-clean.* à l'étape 3A, et tes fichiers temporaires sous /tmp. Interdiction absolue de lire, modifier ou exécuter quoi que ce soit dans /Users/fire/code/projects/arm/mca ou /Users/fire/code/projects/arm/mca-studio, de toucher un cluster réel, de lancer sudo ou --update-hosts, ou de lire un secret (.local/secrets/, ~/.omlx/api_key, jetons).

Préflight obligatoire dans /bin/bash :
  rm -rf /tmp/mca-374-exec
  export PATH=/opt/homebrew/bin:$PATH
  export PYTHONDONTWRITEBYTECODE=1
  unset MCA_TEST_CONTROLLER_IMAGE MCA_VENV_CONSOLE MCA_CHECK_PROCESSUS
  export MCA374_CADRAGE=<SHA_CADRAGE>
  git clone -b mca-374-fiabilite-controles-mono-mac forgejostudio:fire/mca.git /tmp/mca-374-exec || exit 1
  cd /tmp/mca-374-exec || exit 1
  python3 -c 'import sys, tomllib; assert sys.version_info >= (3, 11)' || exit 1
  command -v shellcheck || exit 1
  command -v container || exit 1
  container system status || exit 1
  test "$(git branch --show-current)" = mca-374-fiabilite-controles-mono-mac || exit 1
  test -z "$(git status --porcelain)" || exit 1
  git fetch origin || exit 1
  git cat-file -e "$MCA374_CADRAGE^{commit}" || exit 1
  mkdir -p .local/state

Lecture obligatoire en entier avant de coder quoi que ce soit :
  - sur disque dans /tmp/mca-374-exec : AGENTS.md ; PROJECT_RULES.md (§4, §7, §8, §9) ; .claude/rules/checks-and-tests.md ; .claude/rules/docs-read-by-code.md ;
  - via git show "origin/main:issues/present/0374/<doc>.md" : issue.md, research.md, design.md, plan.md, supervision.md, comments.md.

Accord explicite de l'utilisateur (17/11/2026, option 1.1 retenue) : « ok avec tes recommandations. pousse ensuite ton travail et donne le prompt pour l'executeur » — couvrant l'exécution supervisée des étapes 1A, 1B, 1C, 2A, 2B, 2C (selon l'option 1.1) et de la validation 3A en clone neuf isolé sous /tmp, avec la préparation locale du venv console du clone, les tests et les manuels prévus, sans toucher aux ateliers /Users/fire/... ni fusionner dans main.

Exécute chaque étape exactement selon design.md et plan.md, en vérifiant les codes de retour, en notant tes preuves dans /tmp/mca-374-exec/.local/state/mca374-notes.txt (ignoré par git), puis en faisant immédiatement un commit « MCA-374 : … » (<= 72 caractères) et un git push origin mca-374-fiabilite-controles-mono-mac avant de passer à la suivante :

1. Étape 1A (design.md §1, plan.md §1.1) — fichier unique autorisé : code/tests/test_plateforme.sh (ne modifie PAS bin/platform_mca.sh).
   - Ajoute juste avant la boucle mesurée MCA-325 (autour des lignes 211–222) une passe de préchauffage hors chronomètre (`reset; : > "$FAKE/vms"; pf status --json --work >/dev/null 2>&1 || true`).
   - Mesure `pf status --json --work` dans un unique processus `python3 -I` avec `time.monotonic()` en conservant strictement le seuil `< 3.0` secondes, zéro appel cluster (`appels_cluster` vide) et la validation jq JSON.
   - Ajoute le 3e cas mono-Mac avec table LAN active (`MCA_LAN_PLATFORMS="mca-cluster=192.0.2.1 mca-studio=192.0.2.2"` et `MCA_LAN_SSH="mca-cluster=faux-book mca-studio=faux-studio"`, faux `ssh` journalisant dans `$APPELS` et dormant 5 s s'il était appelé) exigeant `< 3.0` s, zéro appel `kubectl` et zéro appel `ssh`.
   - Contrôles exigés avant commit/push : `/bin/bash -n code/tests/test_plateforme.sh`, `shellcheck code/tests/test_plateforme.sh`, `/bin/bash code/tests/test_plateforme.sh`, `PYTHONDONTWRITEBYTECODE=1 python3 code/mca/tools/check_project_rules.py`, `git diff --check`.
   - Commit (ex. `MCA-374 : préchauffage et cas LAN du test de statut sans VM`) et `git push`.

2. Étape 1B (design.md §2, plan.md §1.2) — fichier unique autorisé : code/tests/test_console_ui.py (classe `TestSortieProcessusMca325` uniquement ; ne modifie PAS code/mca/console/).
   - Prépare d'abord le venv console de ton clone : `/bin/bash bin/console_mca.sh --installer` puis `/bin/bash bin/console_mca.sh --verifier` (`GO` attendu).
   - Extrais `_nettoyer_pids_fichier(chemin: Path) -> None` qui entoure la lecture et `json.loads` de `try ... except (OSError, ValueError): return` afin que le `finally:` de `test_fin_python_apres_asyncio_et_absence_de_survivants` ne lève jamais `JSONDecodeError` et ne masque jamais une erreur du bloc `try:`.
   - Ajoute `test_nettoyage_pids_fichier_vide_ou_tronque_ne_masque_pas_erreur` dans `TestSortieProcessusMca325` (constate d'abord l'échec avant garde sur un fichier vide, puis le vert avec `_nettoyer_pids_fichier`).
   - Dans le sous-processus `code` et dans `main()` de `test_fin_python_apres_asyncio_et_absence_de_survivants`, publie `pids.json` et `demande` de façon atomique via écriture + `flush()` dans `.tmp` puis `os.replace(...)`, et remplace l'attente `.exists()` par `pids_prets()` vérifiant que `pids.json` se décode en deux entiers `> 0` dont les deux processus existent (`os.kill(pid, 0)`) avant d'envoyer la sortie (`q`, `ctrl+q`, etc.).
   - Contrôles exigés avant commit/push : `(cd code/tests && PYTHONDONTWRITEBYTECODE=1 /tmp/mca-374-exec/.local/venv-console/bin/python -m unittest -v test_console_ui.TestSortieProcessusMca325 test_console_ui.TestSources)`, `PYTHONDONTWRITEBYTECODE=1 python3 code/mca/tools/check_project_rules.py`, `git diff --check`.
   - Commit (`MCA-374 : publication atomique et garde finally du test Ctrl+Q`) et `git push`.

3. Étape 1C (design.md §3, plan.md §1.3) — fichiers autorisés uniquement : code/mca/tools/relever_tests.py, code/mca/tools/lancer_controles.py, code/tests/test_mca_core.py (uniquement le texte de `skipTest` ligne 680), code/tests/gitops_yaml_suite.py, code/tests/test_lancer_controles.py, code/tests/test_gitops_yaml.py, docs/testing/strategy.md.
   - Dans `relever_tests.py` (`ResultatReleve.addSkip`), enregistre `d["raison_saut"] = str(reason)` dans la carte partielle.
   - Dans `lancer_controles.py`, extrais les tests sautés des cartes partielles (et à défaut de la sortie verbeuse) et affiche dans `afficher_groupe`, dès que `skipped > 0`, une ligne par saut connu : `  sauté  <identifiant> : <raison>`. Couvre ce comportement dans `test_lancer_controles.py` (constate le rouge avant implémentation puis le vert).
   - Dans `gitops_yaml_suite.py` (`test_runtime_and_current_sources`), vérifie `cryptography` à la version exacte de `code/images/locks/controller.pip.txt`, charge et exécute `SignatureTests("test_roundtrip_and_tamper")` de `/workspace/code/tests/test_mca_core.py`, et exige `result.wasSuccessful()` et `len(result.skipped) == 0`. Mets à jour le message `skipTest` de `test_mca_core.py` et une phrase dans `docs/testing/strategy.md`.
   - Contrôles exigés avant commit/push : `(cd code/tests && PYTHONDONTWRITEBYTECODE=1 python3 -m unittest -v test_lancer_controles test_mca_core.SignatureTests test_gitops_yaml)`, `PYTHONDONTWRITEBYTECODE=1 python3 code/mca/tools/check_project_rules.py`, `git diff --check`.
   - Commit (`MCA-374 : motifs des sauts et test Ed25519 dans le conteneur`) et `git push`.

4. Étape 2A (design.md §4.1, plan.md §2.1) — fichiers autorisés uniquement : code/mca/tools/image_archive.sh, code/mca/tools/diagnostic.sh, code/mca/tools/diagnostic_helper.py, code/tests/test_download_script_helpers.sh, code/tests/test_diagnostic_helper.py, code/tests/test_plateforme.sh.
   - Conserve `tar_arm64_digest` intacte dans `image_archive.sh` et ajoute `tar_arm64_digests` qui émet `<manifest_digest>\t<config_digest>` pour l'unique entrée `linux/arm64`.
   - Dans `diagnostic.sh`, ajoute `config_digest` dans `diag_probe_images` et exporte `MCA_LAN_DIRS` aux côtés de `MCA_LAN_SSH` et `MCA_LAN_PLATFORMS` dans `diag_main`.
   - Constate d'abord en test unitaire l'échec (`images-decalees`) quand un pod porte `imageID = "sha256:<config_digest>"`, puis accepte dans `images_layer` de `diagnostic_helper.py` les deux formes légitimes (`digest in image_id` pour un tirage par registre `@sha256:<manifest>`, ou `config_digest` valide avec `image_id == config_digest` ou `image_id.endswith("://" + config_digest)` pour K3s / CRI-containerd hors ligne), tout en signalant tout autre digest dans `images-decalees` avec `digest_config_cache` dans `preuve`.
   - Mets à jour `test_plateforme.sh` (autour de la ligne 923 : vrai `sha256:<config_digest>` nominal + cas `@sha256:<manifest>` + cas divergent), `test_download_script_helpers.sh` et `test_diagnostic_helper.py`.
   - Contrôles exigés avant commit/push : `/bin/bash -n` et `shellcheck` sur les scripts modifiés, `/bin/bash code/tests/test_download_script_helpers.sh`, `(cd code/tests && PYTHONDONTWRITEBYTECODE=1 python3 -m unittest -v test_diagnostic_helper)`, `/bin/bash code/tests/test_plateforme.sh`, `PYTHONDONTWRITEBYTECODE=1 python3 code/mca/tools/check_project_rules.py`, `git diff --check`.
   - Commit (`MCA-374 : reconnaissance des digests OCI manifest et config`) et `git push`.

5. Étape 2B (design.md §4.2 et §4.3, plan.md §2.2) — fichiers autorisés uniquement : code/mca/tools/diagnostic_helper.py, code/tests/test_diagnostic_helper.py, code/tests/test_plateforme.sh, docs/manuals/administrator/diagnostics.md.
   - Clarifie `commits-mac-decales` dans `remote_platform` : message distinguant l'atelier Git local, l'atelier Git distant de la plateforme pair et la gouvernance déployée ; enrichis `preuve` avec `plateforme_distante`, `dossier_distant`, `dossier_local` tout en gardant `distant`, `local`, `alias` ; nomme les deux chemins dans la solution.
   - Dans `engine_layer`, lorsqu'un reçu `.local/state/platform-installation.json` existe mais que `self.clusters is not None`, `self.name not in self.clusters` et `not self.nodes` (avec `all_nodes["code"] == 0`), émets `cluster-disparu` (`fail`) au lieu de `machines-arretees`, en indiquant `self.others` dans `preuve` et la solution lorsqu'une autre plateforme existe sur le même Mac.
   - Dans `remote_platform`, lorsqu'une plateforme locale est `slave` d'un master distant injoignable (`tunnel-ferme` / `mac-du-master-injoignable`), ajoute en seconde solution l'option mono-Mac autonome `bin/mca-init-day0-kiac_mca.sh --governance-follow self`.
   - Couvre ces trois points par tests unitaires (rouges constatés avant correction puis verts) et documente-les dans `docs/manuals/administrator/diagnostics.md`.
   - Contrôles exigés avant commit/push : `shellcheck code/tests/test_plateforme.sh`, `(cd code/tests && PYTHONDONTWRITEBYTECODE=1 python3 -m unittest -v test_diagnostic_helper)`, `/bin/bash code/tests/test_plateforme.sh`, `PYTHONDONTWRITEBYTECODE=1 python3 code/mca/tools/check_project_rules.py`, `git diff --check`.
   - Commit (`MCA-374 : précision des ateliers Git et diagnostics mono-Mac`) et `git push`.

6. Étape 2C (design.md §5 et §7 option 1.1, plan.md §2.3) — fichiers autorisés uniquement : code/mca/tools/diagnostic_helper.py, bin/mca-init-day0-kiac_mca.sh (uniquement `print_verdict`), code/tests/test_plateforme.sh, code/tests/test_diagnostic_helper.py, code/tests/test_day0_generation.sh, docs/manuals/administrator/diagnostics.md, docs/manuals/administrator/verification.md, docs/manuals/commands/all-commands.md (uniquement le paragraphe « Lire la fin (MCA-352) » au §2.3 ; vérifie `.claude/rules/docs-read-by-code.md`, ne touche aucune ancre ni autre section !).
   - Dans `cluster_network_layer` de `diagnostic_helper.py`, lorsque le contrôleur est `Ready` et sondé mais qu'aucun pod Job éphémère `repair` n'est actif dans `mca-workers`, émets un constat `info` sur `omlx-depuis-cluster` (`Aucun worker de réparation en cours ; seul le chemin depuis le contrôleur a été vérifié.`, `{'worker_reparation_actif': False}`) au lieu de `self.missing(...)` (en gardant `self.missing` si aucun contrôleur `Ready` n'existe ou si un `kubectl exec` échoue).
   - Dans `render(report)` de `diagnostic_helper.py`, lorsque `report['verdict'] == 'INCOMPLET'` et qu'au moins un constat est en `pending`, affiche juste avant `Verdict : INCOMPLET` la ligne `Réserves : <ids dédupliqués séparés par ", ">` (sans modifier les valeurs JSON fermées de `verdict`).
   - Dans `print_verdict` de `bin/mca-init-day0-kiac_mca.sh`, conserve ` ✔ VERDICT : TOUT FONCTIONNE — ...` uniquement lorsque `echecs == 0`, `nonjoues == 0` et `attente == 0`, et affiche ` ✔ VERDICT : CONTRÔLES RÉUSSIS AVEC RÉSERVES — ${ok} contrôle(s) réussi(s), aucun échec ; ${attente} point(s) à connaître dans « EN ATTENTE D'AMORÇAGE » ci-dessus.` dès que `attente > 0` (code `0` inchangé).
   - Mets à jour les tests (`test_diagnostic_helper.py`, `test_plateforme.sh`, `test_day0_generation.sh`) et les trois manuels dans le même commit.
   - Contrôles exigés avant commit/push :
     `/bin/bash -n code/mca/tools/image_archive.sh code/mca/tools/diagnostic.sh bin/mca-init-day0-kiac_mca.sh code/tests/test_download_script_helpers.sh code/tests/test_plateforme.sh code/tests/test_day0_generation.sh`
     `shellcheck code/mca/tools/image_archive.sh code/mca/tools/diagnostic.sh bin/mca-init-day0-kiac_mca.sh code/tests/test_download_script_helpers.sh code/tests/test_plateforme.sh code/tests/test_day0_generation.sh`
     `(cd code/tests && PYTHONDONTWRITEBYTECODE=1 python3 -m unittest -v test_diagnostic_helper test_console_catalogue test_console_deroule)`
     `/bin/bash code/tests/test_plateforme.sh`
     `/bin/bash code/tests/test_day0_generation.sh`
     `PYTHONDONTWRITEBYTECODE=1 python3 code/mca/tools/check_project_rules.py`
     `git diff --check`
   - Commit (`MCA-374 : verdicts honnêtes de diagnose au repos et de --verify`) et `git push`.

7. Étape 3A (design.md §6, plan.md §3.1) — validation complète en clone neuf isolé mono-Mac :
   - Vérifie d'abord dans `/tmp/mca-374-exec` que `git status --short` et `git log @{u}..` sont vides.
   - Crée un second clone entièrement neuf sous `/tmp` (sans rien copier depuis `.local/` d'un autre dossier) et lance `bin/check_all.sh` complet non bridé :
     ```bash
     CLONE="$(mktemp -d /tmp/mca-374-clean.XXXXXX)"
     rmdir "$CLONE"
     export PATH=/opt/homebrew/bin:$PATH
     export PYTHONDONTWRITEBYTECODE=1
     unset MCA_TEST_CONTROLLER_IMAGE MCA_VENV_CONSOLE MCA_CHECK_PROCESSUS
     git clone -b mca-374-fiabilite-controles-mono-mac forgejostudio:fire/mca.git "$CLONE"
     cd "$CLONE"
     SHA_TESTE="$(git rev-parse HEAD)"
     MACHINE="$(scutil --get LocalHostName 2>/dev/null || hostname -s)"
     ETAT_JETABLE="$(mktemp /tmp/mca374-etat.XXXXXX)"; rm -f "$ETAT_JETABLE"
     L="/tmp/check-mca374-clean-${SHA_TESTE:0:8}.log"
     MCA_ETAT_FICHIER="$ETAT_JETABLE" bin/check_all.sh > "$L" 2>&1
     RC=$?
     rm -f "$ETAT_JETABLE"
     shasum -a 256 "$L"
     echo "EXIT=$RC MACHINE=$MACHINE SHA=$SHA_TESTE JOURNAL=$L"
     grep -E "Environnement de la console|ÉCHEC|VERTS|^Ran |sauté|SAUT" "$L"
     git status --short
     ```
   - Si `RC=0` et que `TOUS LES CONTRÔLES SONT VERTS` est présent avec les suites Python et les 355+ tests d'écran réellement exécutés (`git status --short` vide), supprime le clone jetable `"$CLONE"` et `/tmp/mca-374-exec` en conservant le journal `"$L"` sous `/tmp` pour relecture par le superviseur.
   - Si un test de 3A échoue sur l'un des sujets 1A–2C, corrige-le proprement dans `/tmp/mca-374-exec` (dans le strict périmètre des fichiers autorisés ci-dessus), commite, pousse et rejoue 3A sur un clone neuf jusqu'à `RC=0` ; si l'échec sort du périmètre autorisé, n'improvise rien, pousse l'état courant et arrête-toi en posant la question au format `user-arbitration`.

Règles impératives :
- Ne modifie JAMAIS aucun fichier sous `issues/` sur la branche de code (les tickets vivent sur `main`, tenus par le superviseur).
- À la fin comme à tout arrêt : `git status --short` et `git log @{u}..` vides.
- Rends un compte rendu complet en français : pour chacune des étapes 1A, 1B, 1C, 2A, 2B, 2C et 3A, donne le SHA du commit poussé, la machine, les fichiers modifiés et pourquoi, le rouge initial constaté puis les commandes de vérification jouées avec leurs codes retour, et pour 3A le résumé complet de `bin/check_all.sh`, le chemin exact du journal `$L` sous `/tmp` et son empreinte SHA-256. Arrête-toi après 3A.
```

---

### 4.1 Lot 1 seul (reprise si nécessaire) — Tests MCA-325 (`test_plateforme.sh`, `test_console_ui.py`), visibilité des sauts et relais Ed25519

**Prérequis vérifiés par le superviseur** :
- Issue déplacée dans `issues/present/0374/` sur `origin/main` avec `labels: [bug, in progress]` et accord utilisateur cité dans `comments.md` ;
- Branche `origin/mca-374-fiabilite-controles-mono-mac` créée depuis ce `origin/main` ;
- Moteur `container` actif (`container system status`) et au moins une image `local/mca-controller` présente localement (`container image list --quiet`).

**Prompt du lot 1** :

```text
Tu es l'IA d'exécution d'MCA-374 (Fiabiliser les contrôles locaux après fusion et en usage mono-Mac). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Crée et utilise exclusivement ton propre clone /tmp/mca-374-exec sur la branche mca-374-fiabilite-controles-mono-mac depuis forgejostudio:fire/mca.git (si /tmp/mca-374-exec n'existe pas encore : git clone -b mca-374-fiabilite-controles-mono-mac forgejostudio:fire/mca.git /tmp/mca-374-exec). Tu ne lis et n'écris que dans /tmp/mca-374-exec et dans tes fichiers temporaires sous /tmp ; jamais dans /Users/fire/code/projects/arm/mca ni /Users/fire/code/projects/arm/mca-studio.

Préflight obligatoire dans /bin/bash depuis /tmp/mca-374-exec :
  export PATH=/opt/homebrew/bin:$PATH
  export PYTHONDONTWRITEBYTECODE=1
  unset MCA_TEST_CONTROLLER_IMAGE
  export MCA374_CADRAGE=<SHA_CADRAGE>
  python3 -c 'import sys, tomllib; assert sys.version_info >= (3, 11)' || exit 1
  command -v shellcheck || exit 1
  command -v container || exit 1
  git fetch origin || exit 1
  test "$(git branch --show-current)" = mca-374-fiabilite-controles-mono-mac || exit 1
  test -z "$(git status --porcelain)" || exit 1
  git cat-file -e "$MCA374_CADRAGE^{commit}" || exit 1

À lire d'abord en entier (via le disque pour les règles et via git show "origin/main:issues/present/0374/<doc>.md" pour le ticket) : AGENTS.md ; PROJECT_RULES.md §4, §7, §8, §9 ; .claude/rules/checks-and-tests.md ; research.md §5.1, §5.2, §5.6 ; design.md §1, §2, §3 ; plan.md §0 et §1 (étapes 1A, 1B et 1C).

Accord de l'utilisateur : « ok avec tes recommandations. pousse ensuite ton travail et donne le prompt pour l'executeur » (couvrant le lot 1 : étapes 1A, 1B et 1C, avec la préparation locale du venv console de ce clone, ses tests ciblés et sa documentation, et rien d'autre).

Exécute dans l'ordre strict :
1. Étape 1A (plan.md §1.1, design.md §1) — fichier unique : code/tests/test_plateforme.sh.
   Ajoute le préchauffage hors chronomètre avant la boucle MCA-325, la mesure directe dans un unique python3 -I conservant strictement le seuil < 3.0 s, et le troisième cas avec table LAN active et faux ssh lent prouvant zéro appel ssh et zéro appel kubectl. Vérifie bash -n, shellcheck, /bin/bash code/tests/test_plateforme.sh et git diff --check, puis commite et pousse immédiatement.
2. Étape 1B (plan.md §1.2, design.md §2) — fichier unique : code/tests/test_console_ui.py (classe TestSortieProcessusMca325 uniquement).
   Prépare le venv console de ton clone par /bin/bash bin/console_mca.sh --installer puis /bin/bash bin/console_mca.sh --verifier. Constate d'abord le rouge de masquage JSONDecodeError sur un pids.json vide, puis implémente _nettoyer_pids_fichier, l'écriture atomique par .tmp + os.replace de pids.json et demande, l'attente pids_prets() vérifiant les deux PID vivants avant la demande de sortie, et le test unitaire test_nettoyage_pids_fichier_vide_ou_tronque_ne_masque_pas_erreur. Lance avec .local/venv-console/bin/python uniquement TestSortieProcessusMca325 et TestSources, puis check_project_rules.py et git diff --check. Commite et pousse immédiatement.
3. Étape 1C (plan.md §1.3, design.md §3) — fichiers autorisés uniquement : code/mca/tools/relever_tests.py, code/mca/tools/lancer_controles.py, code/tests/test_mca_core.py (message skipTest seul), code/tests/gitops_yaml_suite.py, code/tests/test_lancer_controles.py, code/tests/test_gitops_yaml.py, docs/testing/strategy.md.
   Enregistre raison_saut dans relever_tests.py, affiche «   sauté  <id> : <raison> » dans lancer_controles.py, et exécute SignatureTests('test_roundtrip_and_tamper') avec cryptography verrouillé obligatoire dans test_runtime_and_current_sources de gitops_yaml_suite.py (zéro saut toléré dans le conteneur). Lance test_lancer_controles, test_mca_core.SignatureTests et test_gitops_yaml, puis check_project_rules.py et git diff --check. Commite et pousse immédiatement.

Règles impératives :
- Un sujet vérifié = un commit « MCA-374 : … » de 72 caractères au plus, poussé aussitôt sur origin/mca-374-fiabilite-controles-mono-mac.
- Ne modifie aucun fichier sous issues/, aucun script de bin/ (hors exécution de bin/console_mca.sh --installer), aucun cluster réel et aucun secret. Ne lance pas bin/check_all.sh complet dans ce lot.
- Conserve tes notes et sorties de commandes dans /tmp/mca-374-exec/.local/state/mca374-lot1-notes.txt (ignoré par git).
- À la fin comme à tout arrêt imprévu : git status --short et git log @{u}.. doivent être vides (si arrêt sur blocage non prévu par le plan : commit WIP sur ta branche et question au format user-arbitration).

Vérifiable à la fin : trois commits poussés (1A, 1B, 1C), tous leurs contrôles ciblés à 0, RÈGLES DU PROJET : CONFORMES, dépôt propre. Arrête-toi après 1C et rends un compte rendu précis en français : SHA de chaque commit, fichiers modifiés et pourquoi, commandes exécutées et leurs codes/sorties clés, état de git status --short et git log @{u}.. . Ne commence pas le lot 2.
```

**Vérification du superviseur sur les commits du lot 1** (dans `/tmp/mca-374-sup`) :

1. Vérifier les commits poussés, leur longueur (`<= 72` caractères) et le périmètre exact des fichiers touchés (aucun fichier de `issues/`) :
   ```bash
   git fetch origin
   git checkout -B mca-374-verif origin/mca-374-fiabilite-controles-mono-mac
   git log --format='%h %s' origin/main..HEAD
   git log --format=%s origin/main..HEAD | python3 -c "import sys; print([l for l in sys.stdin.read().splitlines() if len(l) > 72])"
   git diff --name-only origin/main..HEAD
   ```
2. Vérifier que le seuil `< 3` secondes n'a pas été relâché et que le cas LAN sans VM est bien exercé :
   ```bash
   grep -n "3" code/tests/test_plateforme.sh | head -n 20
   /bin/bash -n code/tests/test_plateforme.sh && shellcheck code/tests/test_plateforme.sh
   /bin/bash code/tests/test_plateforme.sh
   ```
   Attendu : seuil `< 3` présent, trois lignes `ok  MCA325 --work sans VM (...)` et `TOUS LES TESTS DE platform_mca.sh RÉUSSISSENT`.
3. Vérifier l'écriture atomique `os.replace`, la garde `finally:` et les 8 modes de sortie `TestSortieProcessusMca325` :
   ```bash
   grep -n "os.replace" code/tests/test_console_ui.py
   /bin/bash bin/console_mca.sh --installer && /bin/bash bin/console_mca.sh --verifier
   (cd code/tests && PYTHONDONTWRITEBYTECODE=1 "$PWD/../../.local/venv-console/bin/python" -m unittest -v test_console_ui.TestSortieProcessusMca325 test_console_ui.TestSources)
   ```
   Attendu : `os.replace` présent, les 8 modes `MCA325_SORTIE ... ; aucun survivant` et `test_nettoyage_pids_fichier_vide_ou_tronque_ne_masque_pas_erreur` à `OK`.
4. Vérifier le détail des sauts et l'exécution Ed25519 dans le conteneur :
   ```bash
   (cd code/tests && PYTHONDONTWRITEBYTECODE=1 python3 -m unittest -v test_lancer_controles test_mca_core.SignatureTests test_gitops_yaml)
   PYTHONDONTWRITEBYTECODE=1 python3 code/mca/tools/check_project_rules.py
   git diff --check origin/main..HEAD
   ```
   Attendu : codes `0`, `OK`, `RÈGLES DU PROJET : CONFORMES`, aucune erreur de blanc.

---

### 4.2 Lot 2 seul (reprise si nécessaire) — Diagnostics OCI, distinction des ateliers Git, cas mono-Mac et cohérence `diagnose` / `--verify`

**Prérequis** : étapes `1A`, `1B` et `1C` déjà poussées sur `origin/mca-374-fiabilite-controles-mono-mac` ; option `1.1` approuvée.

**Prompt du lot 2** :

```text
Tu es l'IA d'exécution d'MCA-374 (Fiabiliser les contrôles locaux après fusion et en usage mono-Mac). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes tes commits de ton vrai nom et de ton vrai modèle.

Dossier exclusif : /tmp/mca-374-exec, branche mca-374-fiabilite-controles-mono-mac. Tu ne lis et n'écris que dans /tmp/mca-374-exec et dans /tmp ; jamais dans /Users/fire/code/projects/arm/mca ni /Users/fire/code/projects/arm/mca-studio.

Préflight obligatoire dans /bin/bash depuis /tmp/mca-374-exec :
  export PATH=/opt/homebrew/bin:$PATH
  export PYTHONDONTWRITEBYTECODE=1
  export MCA374_CADRAGE=<SHA_CADRAGE>
  python3 -c 'import sys, tomllib; assert sys.version_info >= (3, 11)' || exit 1
  command -v shellcheck || exit 1
  git fetch origin || exit 1
  test "$(git branch --show-current)" = mca-374-fiabilite-controles-mono-mac || exit 1
  git pull --ff-only || exit 1
  test -z "$(git status --porcelain)" || exit 1

À lire d'abord en entier (règles sur disque, ticket via git show "origin/main:issues/present/0374/<doc>.md") : AGENTS.md ; PROJECT_RULES.md §4, §7, §8, §9 ; .claude/rules/checks-and-tests.md ; .claude/rules/docs-read-by-code.md ; research.md §4, §5.3, §5.4, §5.5 ; design.md §4, §5, §7 (option 1.1 approuvée) ; plan.md §2 (étapes 2A, 2B et 2C).

Accord de l'utilisateur : « ok avec tes recommandations. pousse ensuite ton travail et donne le prompt pour l'executeur » (couvrant le lot 2 selon l'option 1.1 : étapes 2A, 2B et 2C, avec ses tests ciblés et ses manuels, et rien d'autre).

Exécute dans l'ordre strict :
1. Étape 2A (plan.md §2.1, design.md §4.1) — fichiers autorisés : code/mca/tools/image_archive.sh, code/mca/tools/diagnostic.sh, code/mca/tools/diagnostic_helper.py, code/tests/test_download_script_helpers.sh, code/tests/test_diagnostic_helper.py, code/tests/test_plateforme.sh.
   Constate d'abord le rouge sur un pod portant le vrai imageID containerd sha256:<config_digest>. Ajoute tar_arm64_digests (tout en gardant tar_arm64_digest intacte), expose config_digest dans diag_probe_images et exporte MCA_LAN_DIRS dans diag_main, accepte dans diagnostic_helper.py les deux formes légitimes d'imageID (manifeste @sha256:... ou config sha256:<config_digest>), enrichis la preuve de images-decalees, et mets à jour les trois suites de tests. Commite et pousse après vérification bash -n, shellcheck et suites touchées.
2. Étape 2B (plan.md §2.2, design.md §4.2 et §4.3) — fichiers autorisés : code/mca/tools/diagnostic_helper.py, code/tests/test_diagnostic_helper.py, code/tests/test_plateforme.sh, docs/manuals/administrator/diagnostics.md.
   Clarifie commits-mac-decales (texte et preuve nommant plateforme_distante, dossier_distant et dossier_local tout en gardant distant, local et alias), émets cluster-disparu dès engine_layer lorsqu'un reçu local existe mais que le cluster est absent de kiac et sans VM (en signalant self.others s'il existe), et ajoute la commande bin/mca-init-day0-kiac_mca.sh --governance-follow self dans les solutions d'un slave dont le master distant est injoignable. Commite et pousse après vérification.
3. Étape 2C (plan.md §2.3, design.md §5, option 1.1) — fichiers autorisés : code/mca/tools/diagnostic_helper.py, bin/mca-init-day0-kiac_mca.sh (uniquement print_verdict), code/tests/test_plateforme.sh, code/tests/test_diagnostic_helper.py, code/tests/test_day0_generation.sh, docs/manuals/administrator/diagnostics.md, docs/manuals/administrator/verification.md, docs/manuals/commands/all-commands.md (uniquement le paragraphe « Lire la fin (MCA-352) » au §2.3, sans modifier aucune ancre ni autre section).
   Passe l'absence normale d'un worker de réparation au repos en constat info sur omlx-depuis-cluster (en gardant non_releves quand aucun contrôleur Ready n'existe ou qu'une sonde échoue), ajoute « Réserves : <ids> » avant « Verdict : INCOMPLET » dans render() lorsqu'il existe aussi des constats pending, et affiche « ✔ VERDICT : CONTRÔLES RÉUSSIS AVEC RÉSERVES — ... » dans print_verdict dès que attente > 0 (en réservant « ✔ VERDICT : TOUT FONCTIONNE — ... » à attente == 0). Mets à jour les tests et les trois manuels au même commit.
4. Exécute l'ensemble des contrôles de fin du lot 2 listés à la fin de plan.md §2.3, vérifie chaque code retour séparément, puis commite et pousse.

Règles impératives :
- Un sujet vérifié = un commit « MCA-374 : … » de 72 caractères au plus, poussé aussitôt.
- Ne modifie aucun fichier sous issues/, aucun cluster réel, aucun secret, ni aucune autre fonction de bin/mca-init-day0-kiac_mca.sh que print_verdict. Ne lance pas bin/check_all.sh complet dans ce lot.
- Conserve tes relevés dans /tmp/mca-374-exec/.local/state/mca374-lot2-notes.txt.
- À la fin : git status --short et git log @{u}.. vides. Arrête-toi après 2C et rends un compte rendu complet en français (SHA, fichiers et raisons, rouges constatés puis verts obtenus, limites). Ne lance pas le lot 3.
```

**Vérification du superviseur sur les commits du lot 2** (dans `/tmp/mca-374-sup`) :

1. Vérifier les commits, les longueurs de titres (`<= 72`), le périmètre exact des fichiers et le diff minimal de `bin/mca-init-day0-kiac_mca.sh` et `docs/manuals/commands/all-commands.md` :
   ```bash
   git fetch origin
   git checkout -B mca-374-verif origin/mca-374-fiabilite-controles-mono-mac
   git log --format='%h %s' origin/main..HEAD
   git log --format=%s origin/main..HEAD | python3 -c "import sys; print([l for l in sys.stdin.read().splitlines() if len(l) > 72])"
   git diff -U0 origin/main..HEAD -- bin/mca-init-day0-kiac_mca.sh docs/manuals/commands/all-commands.md
   ```
   Attendu : seuls `print_verdict` dans le Day-0 et le paragraphe « Lire la fin (MCA-352) » dans `all-commands.md` ont changé.
2. Rejouer tous les contrôles statiques, unitaires et shell du lot 2 :
   ```bash
   /bin/bash -n code/mca/tools/image_archive.sh code/mca/tools/diagnostic.sh bin/mca-init-day0-kiac_mca.sh code/tests/test_download_script_helpers.sh code/tests/test_plateforme.sh code/tests/test_day0_generation.sh
   shellcheck code/mca/tools/image_archive.sh code/mca/tools/diagnostic.sh bin/mca-init-day0-kiac_mca.sh code/tests/test_download_script_helpers.sh code/tests/test_plateforme.sh code/tests/test_day0_generation.sh
   /bin/bash code/tests/test_download_script_helpers.sh
   (cd code/tests && PYTHONDONTWRITEBYTECODE=1 python3 -m unittest -v test_diagnostic_helper test_console_catalogue test_console_deroule)
   /bin/bash code/tests/test_plateforme.sh
   /bin/bash code/tests/test_day0_generation.sh
   PYTHONDONTWRITEBYTECODE=1 python3 code/mca/tools/check_project_rules.py
   git diff --check origin/main..HEAD
   ```
   Attendu : tous les codes à `0`, `TOUS LES TESTS DE platform_mca.sh RÉUSSISSENT`, `TOUS LES CONTRÔLES DE GÉNÉRATION RÉUSSISSENT`, `RÈGLES DU PROJET : CONFORMES`.

---

### 4.3 Lot 3A seul (reprise si nécessaire) — Contrôle automatique complet non bridé dans un clone neuf isolé mono-Mac

**Prérequis** : étapes `1A` à `2C` poussées sur `origin/mca-374-fiabilite-controles-mono-mac` ; aucun autre `bin/check_all.sh` en cours sur ce Mac.

**Prompt du lot 3A** :

```text
Tu es l'IA d'exécution du lot 3A d'MCA-374 (validation complète en clone neuf isolé sur un seul Mac). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes de ton vrai nom et de ton vrai modèle.

Crée un clone entièrement neuf sous /tmp (sans copier .local/venv-console ni .local/offline-images depuis un autre dossier) :
  CLONE="$(mktemp -d /tmp/mca-374-clean.XXXXXX)"
  rmdir "$CLONE"
  export PATH=/opt/homebrew/bin:$PATH
  export PYTHONDONTWRITEBYTECODE=1
  unset MCA_TEST_CONTROLLER_IMAGE MCA_VENV_CONSOLE MCA_CHECK_PROCESSUS
  git clone -b mca-374-fiabilite-controles-mono-mac forgejostudio:fire/mca.git "$CLONE"
  cd "$CLONE"

Accord de l'utilisateur : « ok avec tes recommandations. pousse ensuite ton travail et donne le prompt pour l'executeur » (couvrant le lot 3A : contrôle automatique complet bin/check_all.sh non bridé dans un clone neuf isolé sous /tmp, avec préparation automatique par le lanceur de l'environnement local de la console, sans aucune modification de code ni action sur un cluster réel).

Exécute exactement la recette de plan.md §3.1 :
  SHA_TESTE="$(git rev-parse HEAD)"
  MACHINE="$(scutil --get LocalHostName 2>/dev/null || hostname -s)"
  ETAT_JETABLE="$(mktemp /tmp/mca374-etat.XXXXXX)"
  rm -f "$ETAT_JETABLE"
  L="/tmp/check-mca374-clean-${SHA_TESTE:0:8}.log"
  MCA_ETAT_FICHIER="$ETAT_JETABLE" bin/check_all.sh > "$L" 2>&1
  RC=$?
  rm -f "$ETAT_JETABLE"
  shasum -a 256 "$L"
  echo "EXIT=$RC MACHINE=$MACHINE SHA=$SHA_TESTE JOURNAL=$L"
  grep -E "Environnement de la console|ÉCHEC|VERTS|^Ran |sauté|SAUT" "$L"
  git status --short

Ne modifie aucun fichier du dépôt si un test échoue : conserve le journal $L et rapporte exactement l'échec. Si tout est vert (EXIT=0, TOUS LES CONTRÔLES SONT VERTS, tests Python et tests d'écran réellement exécutés, git status --short vide), supprime le clone jetable "$CLONE" en conservant uniquement le journal $L sous /tmp pour vérification par le superviseur, puis rends ton compte rendu complet en français (machine, SHA complet, commande, EXIT, lignes Ran/OK/sauté, durée totale, chemin et SHA-256 du journal $L).
```

**Vérification du superviseur après le lot 3A (ou après la session groupée §4.0)** :

1. Lire directement le résumé et l'empreinte du journal `$L` produit par 3A :
   ```bash
   shasum -a 256 "<JOURNAL_L>"
   tail -n 35 "<JOURNAL_L>"
   grep -E "Environnement de la console|ÉCHEC|VERTS|^Ran |sauté|SAUT" "<JOURNAL_L>"
   ```
   Attendu : empreinte identique à celle annoncée, `Environnement de la console : .../bin/python (installé dans ce dossier)` présente, deux blocs `Ran ... tests` avec les 355+ tests d'écran réellement exécutés (`OK`), ligne finale `TOUS LES CONTRÔLES SONT VERTS`. Consigner l'entrée de supervision sur `main` (§3).

---

### 4.4 Lot 3B — Validation sur l'atelier local existant et relevé diagnostic réel mono-Mac

**Prérequis** : étapes `1A`–`3A` vérifiées par le superviseur ; session ouverte par l'utilisateur avec autorisation explicite sur son atelier local (sur `MacStudio1` : `/Users/fire/code/projects/arm/mca` et lecture diagnostic sur `/Users/fire/code/projects/arm/mca-studio` ; et, s'il le souhaite sur `FastBookPro`, `/Users/fire/code/projects/arm/mca`).

**Prompt du lot 3B** (à coller par l'utilisateur une fois `1A`–`3A` validés par le superviseur) :

```text
Tu es l'IA d'exécution du lot 3B d'MCA-374 (validation sur atelier local existant et relevé diagnostic mono-Mac). Travaille seul, au premier plan, sans sous-agent ni workflow, et signe de ton vrai nom et de ton vrai modèle.

Accord de l'utilisateur : « J'autorise uniquement le lot 3B du plan d'MCA-374 sur mon atelier <CHEMIN_ATELIER> : bascule temporaire sans fusion vers le commit livré <SHA_LIVRE> de mca-374-fiabilite-controles-mono-mac, lancement de bin/check_all.sh complet non bridé avec MCA_ETAT_FICHIER jetable, relevé en lecture seule de bin/platform_mca.sh diagnose --json (sans rediriger MCA_ETAT_FICHIER), puis restauration exacte de la branche et du commit initiaux de l'atelier. Aucune modification de code, aucune fusion, aucun sudo, aucune lecture de secret. »

Exécute dans /bin/bash depuis <CHEMIN_ATELIER> :
1. Vérifie que git status --porcelain est vide (sinon arrête-toi immédiatement sans rien toucher). Enregistre BRANCHE_INIT="$(git symbolic-ref --quiet --short HEAD || git rev-parse HEAD)" et SHA_INIT="$(git rev-parse HEAD)".
2. git fetch origin && git checkout --detach <SHA_LIVRE>
3. Lance le contrôle complet non bridé :
   export PATH=/opt/homebrew/bin:$PATH
   export PYTHONDONTWRITEBYTECODE=1
   unset MCA_TEST_CONTROLLER_IMAGE MCA_VENV_CONSOLE MCA_CHECK_PROCESSUS
   ETAT_JETABLE="$(mktemp /tmp/mca374-etat-atelier.XXXXXX)"; rm -f "$ETAT_JETABLE"
   mkdir -p .local/state/validation-mca374
   L=".local/state/validation-mca374/check-all.log"
   MCA_ETAT_FICHIER="$ETAT_JETABLE" bin/check_all.sh > "$L" 2>&1
   RC_CHECK=$?
   rm -f "$ETAT_JETABLE"
4. Lance le diagnostic réel en lecture seule (SANS MCA_ETAT_FICHIER) :
   bin/platform_mca.sh diagnose --json > .local/state/validation-mca374/diagnostic.json 2> .local/state/validation-mca374/diagnostic.stderr
   RC_DIAG=$?
5. Restaure immédiatement l'état Git initial :
   git checkout "$BRANCHE_INIT"
   test "$(git rev-parse HEAD)" = "$SHA_INIT"
   git status --short
6. Calcule shasum -a 256 des fichiers de .local/state/validation-mca374/ et rends en français : machine, SHA initial et restauré, SHA testé, EXIT et résumé Ran/OK/VERTS de check-all.log, EXIT/verdict/complet/constats de diagnostic.json (notamment l'absence de faux positif images-decalees et l'état de omlx-depuis-cluster et noms-du-mac-en-retard), empreintes SHA-256 et confirmation que git status --short est vide. Indique à l'utilisateur, s'il reste noms-du-mac-en-retard, l'unique commande interactive bin/mca-init-day0-kiac_mca.sh --update-hosts qu'il peut jouer s'il le souhaite.
```

**Vérification du superviseur après le lot 3B** :

1. Vérifier dans le compte rendu remis : `RC_CHECK=0`, `TOUS LES CONTRÔLES SONT VERTS`, les 355+ tests d'écran exécutés, les empreintes SHA-256 présentes, la restauration de `BRANCHE_INIT` / `SHA_INIT` et `git status --short` vide.
2. Vérifier que `git merge-tree --write-tree origin/main origin/mca-374-fiabilite-controles-mono-mac` réussit sans conflit dans `/tmp/mca-374-sup`.
3. Consigner l'entrée de supervision finale sur `main`, cocher dans `issues/present/0374/issue.md` uniquement les cases d'« Attendu » effectivement prouvées, contrôler `check_project_rules.py` → `CONFORMES`, commiter et pousser sur `main`.

---

## 5. Fin et clôture (uniquement après accord explicite de fusion de l'utilisateur)

1. **Proposition sans exécution** : une fois les lots `1`, `2`, `3A` et `3B` vérifiés et consignés sur `main`, le superviseur présente le bilan complet à l'utilisateur et **propose** la commande de fusion sans jamais la lancer lui-même avant l'accord explicite de l'utilisateur :
   ```bash
   git switch main && git pull --ff-only && git merge --no-ff origin/mca-374-fiabilite-controles-mono-mac
   ```
2. **Après accord explicite de fusion et fusion poussée sur `main`** :
   - Premier commit de suivi sur `main` : cocher la dernière case éventuelle d'« Attendu » dans `issues/present/0374/issue.md`, retirer `in progress` de `labels:`, ajouter l'entrée finale dans `issues/present/0374/comments.md`, vérifier `check_project_rules.py` → `CONFORMES`, commiter (`MCA-374 : validation finale et clôture du suivi`) et pousser.
   - Second commit dédié au seul déplacement (`PROJECT_RULES.md` §4.1) :
     ```bash
     git mv issues/present/0374 issues/past/0374
     PYTHONDONTWRITEBYTECODE=1 python3 code/mca/tools/check_project_rules.py
     git commit -m "MCA-374 : déplacement dans past/"
     git push origin main
     ```
