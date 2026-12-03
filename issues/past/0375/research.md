# Recherche d'MCA-375 : où naît le refus du cache d'images et où s'affiche le verdict

Ce document rassemble les faits relevés dans le code et sur le banc avant de concevoir le conseil de mise à jour des images locales ; il ne décide rien (les choix sont dans `design.md`).

Relevé du 18/11/2026, en lecture seule : machine MacStudio1 (`scutil --get LocalHostName`), dossier `/Users/fire/code/projects/arm/mca`, `main` à `2cd7b322`, dépôt propre. Aucun test de code lancé, aucun fichier du cache modifié.

## 1. État de l'issue avant ce travail

- Dans `future/`, avec `issue.md` et `comments.md` seulement : ni conception, ni plan, ni `supervision.md`. Aucune branche `mca-375-…`, locale ou distante.
- Elle n'était donc pas prête pour un agent d'exécution.

## 2. Où le cache réel est refusé

- `code/tests/test_download_script_helpers.sh:220-231` : la fonction `controle_archives_locales DOSSIER` rend 0 si le dossier est absent (« non vérifiable : pas de cache d'images », clone neuf) ou si chaque archive locale porte l'empreinte du verrou ; 1 sinon, avec une ligne `KO  archive périmée : …` par image.
- `:232` : seul appel de `controle_archives_locales` sur le **vrai** cache (`controle_archives_locales .local/offline-images || FAIL=1`). Le vrai cache est aussi lu plus haut, par la boucle des lignes 160-167 (§9, point 1).
- `:233-239` : la même fonction est rejouée sur deux dossiers jetables (cache absent, cache présent et vide) : ces deux cas simulés produisent eux aussi « KO  archive périmée » dans leur sortie capturée. Chercher ce texte dans les sorties donnerait donc de faux conseils ; le signal doit partir de la ligne 232.
- `:160-161` : la boucle sur `.local/offline-images/*.tar` saute un dossier vide (`[ -f "$T" ] || continue`) : un dossier de cache vide, dans un clone jetable, mène bien jusqu'à la ligne 232 et y est refusé.
- Le script ne fait aucun appel réel au moteur de conteneurs (ses lignes 310 et 313 sont des faux outils).
- Dernière ligne du script : `OK` ou `ÉCHEC` (code 1).

## 3. Comment le lanceur restitue un échec

- `bin/check_all.sh:79` déclare le contrôle : `code/tests/test_download_script_helpers.sh | tee /dev/stderr | tail -1 | grep -qx "OK"`. Le code de sortie vu par le lanceur est celui de `grep` : un code de sortie particulier du script ne lui parviendrait pas.
- `code/mca/tools/lancer_controles.py:271-295` (`executer`) : en parallèle la sortie est capturée dans `tache.sortie` ; avec `--sequentiel` elle part en direct au terminal et **n'est pas capturée**. Un marqueur écrit dans la sortie ne serait donc pas lisible en séquentiel.
- Les processus des contrôles héritent de `os.environ` du lanceur (comme `PYTHONPATH`, posé ligne 625).
- Verdicts d'échec : `:694` (`AU MOINS UN CONTRÔLE EN ÉCHEC`, contrôle complet, parallèle et séquentiel) et `:537` (`CONTRÔLE CIBLÉ EN ÉCHEC : …`, mode `--cible`).
- Sorties sans verdict de contrôle : préparation de la console en échec (`:631-636`), interruption (`:667-671`, `INTERROMPU`), verrou jamais obtenu (`:246`).
- Le lanceur écrit déjà dans `/tmp` (verrou) et dans `.local/test-tmp/`.

## 4. Qui lit la dernière ligne du verdict

- `code/tests/test_lancer_controles.py:115`, `:133`, `:166` : dernière ligne égale à `AU MOINS UN CONTRÔLE EN ÉCHEC`, avec de faux contrôles qui ne refusent aucun cache.
- `code/tests/test_check_all_cibles.py:376` : dernière ligne commençant par `CONTRÔLE CIBLÉ EN ÉCHEC`, même remarque.
- `docs/manuals/commands/all-commands.md:649` : « Dernière ligne attendue : `TOUS LES CONTRÔLES SONT VERTS` (code 0) », pour le seul verdict vert.
- `AGENTS.md:29` et `docs/manuals/commands/cheatsheet.md:211` : filtre `grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran "` appliqué au journal. Une ligne de conseil sans l'un de ces mots n'y apparaît pas ; elle reste lisible à la fin du journal.
- `AGENTS.md` pèse 14 971 octets pour une limite de 15 000 (`code/mca/tools/check_project_rules.py:59`) : il n'a presque plus de marge.

## 5. La commande à conseiller

- `bin/offline_images_download_script_kiac_mca.sh:4-10` : sans option, le script « prépare/complète le cache » ; `--only controller` ne reconstruit que l'image du contrôleur.
- Preuve réelle déjà acquise (fil d'MCA-376, étape 4, MacStudio2, dossier `mca-studio2`) : la commande sans option a aligné les images locales du cache en 34 s, code 0.
- Fil d'MCA-374 : sur MacStudio2 les trois images refusées étaient controller, ci-tools et repair-node, toutes avec « archive sans étiquette ≠ verrou ? » ; `--only controller` n'en traite qu'une.
- Le script a besoin du réseau (en-tête, lignes 34-37) et du moteur de conteneurs pour construire.

## 6. État du cache sur ce banc

Lecture seule des métadonnées, sous `/bin/bash`, avec les fonctions du script chargées par `MCA_SOURCE_ONLY=1` :

- `mca-controller:src-2b6ef9b3885ad0e6`, `mca-ci-tools:src-5ff87e700bb5d6ea`, `mca-repair-node:src-eedbe144917c214b` : archive présente, étiquette égale au verrou, pour les trois.
- L'image des tests d'interface n'est pas attendue (`WITH_UI=0`).
- Le cache de MacStudio1 est donc conforme : le contrôle complet n'y est pas refusé pour cette raison, et le conseil ne peut pas y être observé sur le vrai cache.

## 7. Bancs de tests existants à réutiliser

- `code/tests/test_lancer_controles.py:54-75`, classe `AvecOutil` : faux contrôles dans un dossier jetable, lancement du vrai lanceur en sous-processus, en parallèle ou en séquentiel (`lancer(..., sequentiel=True)`), verrou propre au test. Aucun test n'appelle `main` dans le processus de test.
- `code/tests/test_check_all_cibles.py:151-213`, classe `Mini` : mini-projet avec un contrôle shell `./test_x.sh`, pour le mode `--cible`.
- `code/tests/test_download_script_helpers.sh:233-239` : dossiers jetables déjà en place pour les cas « cache absent » et « cache présent et vide ».
- Durées du dernier contrôle complet de ce dossier (carte des tests du 18/11/2026 15:50) : script du cache 61 s, `test_lancer_controles` 21 s, `test_check_all_cibles` 24 s.

## 8. Documents qui décrivent ce comportement

- `docs/testing/strategy.md:10` (annonce `ÉCHEC IMMÉDIAT`, résumé de fin) et `:96-99` (cache absent « non vérifiable », cache périmé refusé).
- `docs/manuals/commands/all-commands.md:649` (ligne de `bin/check_all.sh`) : document lu par le code, traité comme du code.

## 9. Compléments vérifiés pour la spécification

Relevé du 18/11/2026, en lecture seule : MacStudio1, même dossier, `main` à `b9d07e54`, dépôt propre. Aucun test lancé. `specification.md` s'appuie sur ces faits.

1. **Deux lectures du vrai cache dans le script de test.** Outre la ligne 232 (§2), la boucle des lignes 160-167 lit chaque `.local/offline-images/*.tar` : digest arm64 lisible et `verify_arch`, sinon une ligne `KO  <chemin de l'archive>` et l'échec du script. Elle porte sur toutes les archives, images distantes comprises, et non sur la fraîcheur des sources.
2. **Ce que fait la commande sans option** (`bin/offline_images_download_script_kiac_mca.sh`) :
   - refus de la ligne 232 (archive absente pour les sources actuelles, étiquette différente du verrou, ligne `SRC` manquante) : `build_local` (lignes 353-381) construit ou importe l'image ; la boucle d'export (à partir de la ligne 589) ré-exporte une archive dont l'étiquette diffère de l'image du magasin (lignes 605-612) ; le verrou est réécrit avec ses lignes `SRC` (ligne 665 pour le contrôleur). La commande répare donc ce refus ;
   - archive existante abîmée ou pas en arm64 (cas des lignes 160-167) : la boucle d'export la garde (archive non vide, ni reconstruite ni périmée), puis `verify_arch` (ligne 642), sous `set -Eeuo pipefail` (ligne 2), arrête le script en erreur. La commande ne remplace pas une telle archive ;
   - prérequis : le moteur de conteneurs (lignes 396-406 : démarrage tenté, diagnostic puis arrêt s'il ne démarre pas) et le réseau (en-tête, lignes 34-37).
3. **Images dont la fraîcheur est vérifiée** (ligne 223) : contrôleur, ci-tools, repair-node, et ui-runner si un projet déclare un bloc `ui`. L'image sonar-scanner, construite elle aussi sur place (`LOCAL_IMAGES`, ligne 158 du script de préparation), n'y figure pas ; `code/mca/tools/bench_check.sh:70` la vérifie. Constat hors du périmètre d'MCA-375.
4. **Le script de test lance deux fois le vrai script de préparation, sans effet sur le cache** (lignes 351-352) : `--only repair-node`, refusé dès la lecture des options (code 2), et `--help`.
5. **La suite YAML** (`code/tests/test_gitops_yaml.py:86-130`) prend l'image du contrôleur dans le magasin du moteur, jamais dans le cache : « moteur indisponible » (`:94`) ou « sélection locale controller ambiguë ou absente » (`:112`). C'est l'échec « moteur » de MacStudio2 (fil d'MCA-374).
6. **Canaux de sortie** : le verdict s'écrit sur la sortie standard (`lancer_controles.py:694`). Le message du verrou jamais obtenu commence aussi par `AU MOINS UN CONTRÔLE EN ÉCHEC`, mais sur la sortie d'erreur et avant tout contrôle (`:246`). Redirigée vers un fichier, la sortie standard de Python est mise en tampon par blocs, la sortie d'erreur par lignes : deux messages écrits sur deux canaux peuvent s'inverser dans un journal.
7. **Repli de `--cible`** (`lancer_controles.py:637-641`) : sans carte des tests, ou avec `--sequentiel`, `--cible` joue le contrôle complet, avec son verdict.
8. **La console** lance `bin/check_all.sh` dans le terminal de l'utilisateur (`code/mca/console/commandes.toml:830-839` ; `code/mca/console/execution.py:485-505`, sous `script`, vingt dernières lignes gardées) et ne juge que le code de sortie.
9. **Lecteurs de la dernière ligne** : les documents ne l'attendent que pour le verdict vert (`docs/manuals/administrator/operating-principles.md:97`, `docs/manuals/commands/all-commands.md:649`) ; pour le verdict d'échec, seuls les tests à faux contrôles la lisent (§4).
10. **Les lanceurs lancés par les tests héritent de l'environnement** : `code/tests/test_lancer_controles.py:59` et la classe `Mini` de `code/tests/test_check_all_cibles.py` lancent le vrai lanceur avec `dict(os.environ, …)`.
11. **Texte exact** : `issue.md` met une espace ordinaire (U+0020) avant `:` et avant `;` (vérifié par `od -c`).
12. **Sources des images** (`files_for`, lignes 73-82 du script de préparation) : Dockerfiles et verrous de `code/images/`, `code/mca_core.py`, `code/mca_controller.py`, fichiers des workers. Le lanceur, le script de test et les documents n'en font pas partie : les modifier ne rend pas périmé le cache de l'atelier.
