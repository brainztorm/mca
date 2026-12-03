# Plan — une plateforme complète pour chaque clone

Ce document dit quoi faire, dans quel ordre et quels fichiers toucher pour réaliser les options retenues de `design.md` (1.2, 2.1, 3.1, 4.1, 5.1, 6.1) ; le découpage en lots est dans `supervision.md`. Les faits sont dans `research.md`. Documentation seule : aucun test de code pour ce plan.

## 0. Contexte de travail

- Code sur la branche `mca-370-plateforme-par-clone`, créée depuis la tête de `mca-371-omlx-indisponible` (MCA-370 a besoin du « sauf oMLX » d'MCA-371 et aucune fusion n'est faite), poussée sur `banc-local` après chaque sujet. Tickets sur `main`.
- Clones de preuve : `/tmp/mca-370-a` et `/tmp/mca-370-b` (distant `banc-local`, branche d'MCA-370) ; clone de travail du code : `/tmp/mca-371`.
- Aucun `sudo`, aucune modification de `/etc/hosts`, aucune clé réelle lue ou copiée pendant la preuve. `mca-cluster` n'est jamais visé par une commande qui agit.

## 1. Lot A — `--init-clone` (`bin/mca-init-day0-kiac_mca.sh`)

1. Nouvelle option `--init-clone [NOM] [--cache-from DOSSIER]`, mode `init-clone`, traité avant toute garde de propriété et avant `validate_inputs` (il ne touche à aucune plateforme et n'a pas besoin des outils).
2. Refus (code 2, rien d'écrit) si : `.local/fast.env` existe déjà ; NOM n'est pas un nom DNS (minuscules, chiffres, tirets, 1 à 40 signes, commence par une lettre) ; NOM est `mca-cluster` ou le nom de la plateforme par défaut de `config/mca.env` ; NOM est le début d'un cluster existant suivi d'un tiret, ou un cluster existant en est le début (lecture de `kiac get clusters`, ignorée si kiac est absent) ; ce dossier est celui d'une plateforme déjà installée (reçu `.local/state/platform-installation.json` présent).
3. Sans NOM : `clone-<nom du dossier en minuscules, caractères hors a-z0-9 retirés, 20 signes au plus>-<4 premiers signes de l'empreinte du chemin absolu>`.
4. Écrit `.local/fast.env` (droits 600, `umask 077`) : `export CLUSTER_NAME=…`, `export KUBE_CONTEXT=<nom>-context`, `export MCA_MAC_HOSTS_FILE=<dossier>/.local/hosts`, `export OMLX_API_KEY_FILE=<dossier>/.local/omlx.key` ; crée `.local/hosts` vide ; copie `OMLX_API_KEY_FILE` du Mac (valeur de l'environnement, sinon `config/mca.env`, sinon `~/.omlx/api_key`) dans `.local/omlx.key` par `cp -p` si ce fichier existe et n'est pas vide (jamais lu, jamais affiché) ; sinon le dit : le fichier reste à fournir avant l'installation.
5. `--cache-from DOSSIER` : `cp -cR DOSSIER/.local/offline-images .local/offline-images` (refus si la destination existe ou si la source n'a pas `SHA256SUMS`).
6. Affiche la suite : l'installation (`bin/mca-init-day0-kiac_mca.sh` depuis ce dossier), le contrôle (`--platforms-check`), l'accès navigateur (commande manuelle `--update-hosts`, mot de passe du Mac) et le retrait (`CONFIRM_DESTROY=<nom> bin/teardown_mca.sh`).
7. Tests (`code/tests/test_day0_generation.sh`) : nom dérivé, nom donné, refus (existant, nom invalide, préfixe, propriétaire), fichiers écrits et droits, copie de la clé sans l'afficher, `--cache-from`. Commit : `MCA-370 : --init-clone, l'identité d'un clone`.

## 2. Lot B — contrôle go/no-go (`bin/mca-init-day0-kiac_mca.sh`)

1. Fonction `platforms_check` : sort `PLATEFORMES : GO` (code 0) ou `PLATEFORMES : NO-GO (N écarts)` (code 1) après une ligne par contrôle (`ok`, `ko`, `info`) ; les cinq contrôles de `design.md` question 5 ; une plateforme arrêtée ou injoignable est une information. Mode `--platforms-check` (lecture seule, ne démarre aucun cluster, ne demande pas la propriété) ; et dans `--verify`, une ligne « TESTÉ » (« plateformes du Mac : aucune ne gêne l'autre ») ou « ÉCHEC » (le détail).
2. Tests (faux `kiac`, faux `kubectl` par fonctions) : GO avec une plateforme ; GO avec deux ; NO-GO par préfixe de nom ; NO-GO par adresse commune ; NO-GO par dossier commun ; NO-GO par contexte absent ; plateforme arrêtée = information ; `--verify` contient la ligne. Commit : `MCA-370 : --platforms-check, deux plateformes se gênent-elles`.

## 3. Lot C — manuels

`docs/manuals/administrator/installation.md` (section « Plusieurs clones sur un Mac » : `--init-clone`, cache, accès navigateur, retrait, `--platforms-check`), `docs/manuals/commands/all-commands.md` (§2 : `--init-clone`, `--platforms-check`, ligne de `--verify` ; ce fichier est lu par la console), `docs/manuals/administrator/verification.md` (le contrôle de plus), `docs/manuals/administrator/business-rules.md` (règle R14 : une plateforme complète par clone, mêmes noms résolus par plateforme, une copie privée de la clé par clone). Recherche `grep` des passages devenus faux. Commit : `MCA-370 : manuels, une plateforme par clone`.

## 4. Lot D — preuve réelle (superviseur seul)

1. Avant : état d'`mca-cluster` (`cluster-health` et `--verify` depuis le dossier propriétaire, journal hors du dossier : `MCA_ETAT_FICHIER=/tmp/...`).
2. `/tmp/mca-370-a` : `--init-clone mca370a --cache-from <dossier du projet>` (copie APFS en lecture seule du cache), script 1 si les sources diffèrent, installation complète, `--platforms-check` (GO attendu), `--verify` (`EXIT=0` ou `3` « sauf oMLX » ; **c'est aussi la preuve d'MCA-371**), `df -h` avant et après.
3. `/tmp/mca-370-b` : idem (`mca370b`) pendant que A tourne ; `--platforms-check` depuis A et depuis B : GO ; `--verify` des deux.
4. Retrait de A (`CONFIRM_DESTROY=mca370a bin/teardown_mca.sh` depuis A), puis `--verify` de B et `kubectl` sur `mca-cluster` inchangés ; retrait de B ; `kiac get clusters` ne montre plus que les plateformes d'avant.
5. Après : `--verify` d'`mca-cluster` comparé à l'avant ; `git status --short` et `git log @{u}..` vides partout.
6. Contrôle complet `bin/check_all.sh` seul sur le Mac, à la fin ; `EXIT=0` exigé. Fusion : aucune.

## 5. Hors périmètre (idées, non faites)

- Des noms de plateforme propres à chaque clone (`design.md` question 2.2) ; un cache d'images commun ; réduire la mémoire des VM d'un clone ; un jeton Woodpecker pour une plateforme de clone (étape manuelle du navigateur, hors preuve).
