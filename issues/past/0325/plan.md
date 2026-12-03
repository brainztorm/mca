# Plan d'implémentation — MCA-325

Ce document ordonne les corrections et leurs preuves après la validation complète du cadrage sur `main` le 16/11/2026 : décisions **1.1**, **2.1** et **3.1** du 16/11 (et **2.1** du 01/11) intégrées, huit constats du troisième superviseur, deux précisions techniques de contre-revue (`Cadence._attendre` via `arret.wait` et quatrième site `lancer_quitter_apres_la_fin`) et frontières strictes de non-collision avec MCA-373 (`ecf3285d`). Aucun arbitrage ne reste ouvert.

## 0. Conditions d'exécution

- Décision **1.1** : moins d'une seconde lorsque seules des lectures sont en cours, nettoyage des fenêtres et commandes attendu. Décisions **2.1** et **3.1** : suppression de l'attente locale inutile ; dans la console, le panneau `Arrêter` ne relit que le travail local et aucune seconde passe d'interrogation des Mac distants n'est relancée à vide lorsque le lien direct `10.0.0.x` est absent ou qu'aucun autre Mac n'a répondu en SSH au premier relevé de statut (`Choisir le master` et la présentation GitOps à deux Mac signalant immédiatement l'absence du lien direct), tandis que les observations distantes d'un Mac connecté restent intégralement lues sans budget global de cinq secondes ni statut partiel. Les options 1.2, 2.2 et 3.2 sont écartées.
- **Non-collision stricte avec MCA-373 (`ecf3285d`, `MCA-373, design.md` §6)** : ne modifier **ni** `code/mca/acceptance/gitops_lan.py` (`Transport.__init__` accepte déjà `run=subprocess.run`), **ni** `code/tests/test_gitops_lan.py`, **ni** `code/mca/tools/diagnostic_helper.py`, **ni** la ligne `645` (§7) de `docs/manuals/commands/all-commands.md`, **ni** dans `code/mca/console/ui/ecrans.py` les méthodes internes de `TestScreen` réservées à MCA-373 (`__init__` ligne 1093, `on_mount` ligne 1116, `_dom_intact` / `jouer` / `appeler` lignes 1184–1206, `rafraichir_haut` ligne 1450), **ni** dans `code/tests/test_console_ui.py` la zone de `TestEcranTestQuestions` autour de la ligne `2424`.
- Les tickets vivent sur `main` ; le code, les tests et les documents de référence d'MCA-325 vont exclusivement sur la branche `mca-325-finitions-console`, poussée sur `origin`. L'ancienne branche documentaire `mca-325-console-sortie-rapide` n'est pas supprimée.
- Clones isolés : chaque nouvel exécuteur crée son propre clone sous `/tmp/mca-325-reprise.XXXXXX` ; il ne reprend pas `/tmp/mca-325-exec`, atelier de son prédécesseur. Aucun worktree ni lecture du clone d'un autre agent. Lire toujours le cadrage à jour depuis `origin/main`.
- Les preuves utilisent des copies jetables, des effets injectés et des valeurs factices ; aucun vrai `kubectl`, SSH, navigateur ni fichier de secrets de l'installation (`.local/secrets/`, `~/.omlx/api_key`). Toujours un état de plateforme jetable (`MCA_ETAT_FICHIER`). Ne pas compter sur le PATH pour isoler `gitops_lan.Transport` : son exécution est injectée, car il nettoie l'environnement et réordonne le PATH.
- Les tests se lancent depuis `code/tests`, comme indiqué ci-dessous. Textual : environnement existant résolu en lecture seule par `console_venv_trouver` avec `PYTHONDONTWRITEBYTECODE=1`, aucune installation.

## 1. Lot A — Gardes du statut, marqueur SSH de `governance_releve_lan` et `load_env_file`

### 1.1 Modifications établies

**`bin/platform_mca.sh`** :

1. Dans `etat_travail`, ne sonder l'API que si `vms_en_marche` est non vide.
2. Dans `commande_etat`, lire `source` dans le résultat existant. Si `--work` et source `cluster` ou `deduit`, fusionner le résultat d'`etat_travail` ; sinon fusionner `{"travail_en_cours":[],"place_a_rendre_go":0}` sans l'appeler.
3. Conserver tous les autres champs, les contrôles de propriété et les relevés de gouvernance. La garde des sources traite aussi les valeurs inconnues par absence de nouvelle sonde, sans inventer de nouvelles valeurs de `source`.
4. Aucun changement de `api_repond`. Le seuil de 5 s vise le banc local de VM éteintes ; aucun budget global ni observation distante partielle (décision 2.1 du 16/11).

**`bin/mca-init-day0-kiac_mca.sh` (`load_env_file` et `governance_releve_lan` uniquement)** :

1. Dans `load_env_file` : déclarer une variable locale de ligne ; lire par `IFS= read -r` avec le traitement de la dernière ligne sans LF.
2. Ignorer les lignes vides, les commentaires et les lignes sans `=` ; extraire le nom par `${_line%%=*}` et la valeur par `${_line#*=}`.
3. Conserver la validation du nom, les quatre retraits de quote, la substitution de `${HOME}`, la priorité aux variables déjà définies (même vides), puis l'export. Ne pas corriger `identifiants.py`, les valeurs par défaut, le format CRLF, ni le chargeur de `fast.env`.
4. Dans `governance_releve_lan` (`bin/mca-init-day0-kiac_mca.sh:2963–2966`, décision **3.1**) : conserver intégralement `platform`, `verdict:"SILENCIEUSE"` et `raison:"ne répond pas par le réseau local"`, et ajouter `ssh:true` sur la branche `SILENT` (`RC=0`, ligne 2963 : un autre Mac a répondu en SSH mais son port HTTP 30080 est muet) contre `ssh:false` sur la branche `FALLBACK` (`RC=1`, ligne 2965 : aucun autre Mac n'a répondu en SSH). Aucune autre fonction du Day-0 ne change.

**Références au même lot** : mettre à jour les paragraphes existants de `docs/manuals/commands/all-commands.md` décrivant `status --json --work`, le champ optionnel `ssh` de `SILENCIEUSE` et le format `NOM=valeur` (**interdiction absolue de modifier la ligne 645 du §7 réservée à MCA-373**). Écrire la garantie locale démontrée, sans annoncer que tous les autres Mac répondent en cinq secondes. Garder index, cellules de commandes et ancres inchangés. Ne pas repousser au lot C la documentation du comportement modifié dans A.

### 1.2 Banc et preuves préalables

Étendre **`code/tests/test_plateforme.sh`**, en réutilisant son projet copié, son reçu d'installation, son faux `kubectl` et ses marques `api-lente`, `api-down`, `vms`. Les binaires factices restent à côté des scripts copiés lorsque `SCRIPT_DIR` l'exige. Définir explicitement `ENV_FILE` et `SECRETS_FILE` vers des fichiers jetables, vider la configuration LAN/peer héritée pour les cas locaux et interdire tout effet distant par une doublure. Préserver le traitement factice de `kubectl config` : « aucune sonde du cluster » ne signifie pas « aucun appel à kubectl config ».

| Cas | Preuve avant correction | Preuve après correction |
|---|---|---|
| VM éteintes, état `arretee:true`, faux `/readyz` lent | `get --raw /readyz` présent dans `appels_cluster`, durée au moins égale à `api-lente` | `appels_cluster` vide, état `arretee`, champs travail vides, sous le seuil de ce banc local |
| VM éteintes sans fichier d'état | Même défaut via `--work` | `coupure`, `dernier_etat:null`, `source:mac`, mêmes champs vides |
| VM présentes, API indisponible | Deux `/readyz` locaux | Un seul `/readyz` local, `source:mac`, pas de gouvernance locale ; état et dernier état conservés |
| Source `cluster` ou `deduit` | Cas de non-régression | Travail et gouvernance encore relevés, données non supprimées ; ne pas exiger une unique sonde dans ces cas |
| Aucun cluster/contexte | Non-régression | `aucun-cluster`, pas de nouvelle sonde réseau locale |
| Appel direct d'`etat_travail`, VM éteintes | Appel indu à l'API | Retour vide sans sonde |
| `governance_releve_lan` muet (`RC=0` contre `RC=1`) | Champ `ssh` `null` sur l'ancien code | `verdict:"SILENCIEUSE"` conservé, `ssh:true` si `lan_remote_identity` rend `0` et `ssh:false` s'il rend `1` |

Preuve rouge déterministe : la présence de l'appel `/readyz` dans `appels_cluster`, comme pour les cas existants du banc. La durée la complète sans la remplacer : garder la convention du banc (`api-lente` = 4, seuil < 3 s, qui prouve a fortiori le critère de 5 s). Nettoyer les marques et traces entre cas ; comparer le JSON hors champs dépendant de l'heure.

**Chargement des valeurs** : dans un sous-shell propre, sourcer uniquement le Day-0 copié, avec `MCA_SOURCE_ONLY=1`, `ENV_FILE`, `SECRETS_FILE`, `TMPDIR` jetables. Les paramètres du shell doivent être consommés **avant** le source :

```bash
# À insérer dans le banc, après création de $TMP/empty.env et $TMP/values.env.
env -u FORGEJO_ADMIN_PASSWORD -u SONAR_ADMIN_PASSWORD -u MCA325_QUOTED -u MCA325_EQUAL \
    ENV_FILE="$TMP/empty.env" SECRETS_FILE="$TMP/values.env" MCA_SOURCE_ONLY=1 \
    /bin/bash -c 'MCA325_DAY0=$1; shift; source "$MCA325_DAY0"; printf "%s|%s|%s|%s\n" "$FORGEJO_ADMIN_PASSWORD" "$SONAR_ADMIN_PASSWORD" "$MCA325_QUOTED" "$MCA325_EQUAL"' \
    _ "$P/bin/mca-init-day0-kiac_mca.sh"
```

Le fichier synthétique contient respectivement `abc=`, `def==`, `"ghi="` et `=`. L'ancienne fonction doit produire `abc|def==|ghi=|` ; la sortie corrigée est `abc=|def==|ghi=|=`. Ajouter la matrice de `research.md` §2.2 : valeurs à plusieurs `=`, guillemets y compris asymétriques, espaces, tabulations, caractères littéraux, commentaires, noms invalides, absence de `=`, absence de LF final, doublons, environnement déjà défini/vide et ordre des fichiers. Comparer les tables publiques de `config/mca.env` avant/après sans ouvrir aucun chemin qu'elles désignent. Ne pas ajouter de test `fast.env` (règle du 15/11).

**`code/tests/test_console_identifiants.py`** : comparer les valeurs Bash/Python du même corpus non secret ; préserver les tests Python déjà verts. Les nouvelles preuves de rendu `texte_mot_de_passe(ident, mots, True)` utilisent sa vraie signature à trois arguments.

### 1.3 Contrôles de A

```bash
shellcheck bin/platform_mca.sh bin/mca-init-day0-kiac_mca.sh code/tests/test_plateforme.sh
/bin/bash code/tests/test_plateforme.sh
(cd code/tests && python3 -m unittest test_console_identifiants test_console_catalogue)
python3 code/mca/tools/check_project_rules.py
```

Exiger les codes 0, le verdict shell de réussite, `OK` pour unittest et `RÈGLES DU PROJET : CONFORMES`. Aucun `bin/check_all.sh` à cette étape.

## 2. Lot B — Relevés annulables, gardes réseau de la console (3.1), cycle de vie et preuve de sortie

### 2.1 Périmètre et fichiers

**Décisions 1.1 et 3.1 intégrées.** L'objectif < 1 s couvre uniquement les lectures, fin du processus Python comprise. Les ouvertures et nettoyages de fenêtres/relais et l'interruption de commandes gardent leur attente contrôlée. L'absence d'ouverture tardive, l'absence de relance SSH à vide sur un Mac isolé ou dans `Arrêter`, et la conservation des vérifications de propriété font partie de B.

Fichiers : `releve.py`, `plateforme.py`, `console.py`, `ui/app.py`, `ui/ecrans.py` et `navigateurs.py` dans `code/mca/console/`. Tests existants : `test_console_releve.py`, `test_console_plateforme.py`, `test_console_ui.py`, `test_console_navigateurs.py`. Mettre à jour les passages concernés de `docs/manuals/commands/all-commands.md` (**hors ligne 645 §7 réservée à MCA-373**) et `docs/architecture/overview.md` au même commit. `execution.py`, `gitops_lan.py`, `api-textual.md` et son générateur restent inchangés ; aucun nouveau nom Textual requis, et respect strict des lignes réservées à MCA-373 dans `ui/ecrans.py` (`1093, 1116, 1184–1206, 1450`) et `test_console_ui.py` (autour de `2424`).

### 2.2 Travail technique établi

1. Implémenter les contrats de `design.md` §2.B pour le registre, les groupes POSIX, les tubes et le nettoyage borné. Conserver la signature à trois arguments et les résultats texte. La collecte après signal a un budget maximal de 0,5 s commun à tous les groupes en fermeture et à toutes les phases, pas un nouveau délai complet par groupe ou par phase ; une erreur de nettoyage reste visible et fait échouer la preuve d'absence de survivants. Dans `Cadence._attendre` (`releve.py:164–174`), utiliser `arret.wait(max(0.0, prochain - self.horloge()))` lorsque `self.dormir is time.sleep`, `self.horloge is time.monotonic` et que `arret` expose `wait`, tout en conservant la boucle par pas de 0,25 s pour les horloges/sommeils factices des tests unitaires.
2. Ajouter les paramètres optionnels cohérents : `session_lan(racine, peer=None, run=None)`, `relever_gitops_lan(racine, peer=None, lanceur=None, run=None)`, `choix_master_lan(racine, lanceur=None, run=None)`, `relever_entete_lan(racine, travail=False, lanceur=None, run=None)`. `relever` et `relever_gitops` ont déjà leur paramètre `lanceur` : seul leur câblage change. Le refus d'un lancement après fermeture lève une sous-classe d'`OSError` ; un processus tué par la fermeture rend un code non nul. L'adaptateur `run` du transport (construit à partir de `lanceur` lorsque `run is None` et `lanceur is not None`) reproduit le `text=True` de `subprocess.run` (encodage local, erreurs strictes, `UnicodeDecodeError` restant une `ValueError`), pas le mode UTF-8 avec remplacement de `lancer_script`.
3. **Implémenter les gardes de la décision 3.1 dans `code/mca/console/plateforme.py` (`design.md` §2.B)** :
   - `_lien_lan_monte(adapter, racine, lanceur=None, run=None)` : retourner `True` si `adapter` n'expose pas un `dict` `platforms` contenant `adapter.local` (compatibilité avec les `SimpleNamespace` de test existants) ou si `lanceur is None and run is not None` ; sinon extraire les préfixes IPv4 `/24` (`a.b.c.`) des plateformes distantes d'adresse distincte de la plateforme locale (`True` si aucun), exécuter `["ifconfig"]` via `lanceur or releve.lancer_script` avec délai `2` s (`True` si `code != 0`), et retourner `True` si au moins une adresse `inet` locale commence par l'un de ces préfixes, sinon `False`.
   - Dans `relever_entete_lan` : retourner immédiatement `etat` sans appeler `session_lan` ni `adapter.observe()` dès que `travail` est vrai, que `etat.get("erreur")` est présent, ou que `etat.get("gouvernance_autre")` est un dictionnaire avec `verdict == "SANS LIEN"` ou (`verdict == "SILENCIEUSE"` et `ssh is False`) ; sinon construire `adapter, _ = session_lan(...)` et retourner `etat` sans `adapter.observe()` lorsque `not _lien_lan_monte(adapter, racine, lanceur=lanceur, run=run)` ; appeler `adapter.observe()` en entier dans tous les autres cas (notamment `JOIGNABLE`, `ÉCART`, `SILENCIEUSE` avec `ssh=True`, ou plateforme locale arrêtée avec câble `/24` monté).
   - Dans `relever_gitops_lan` et `choix_master_lan` : après `session, values = session_lan(...)`, si `not _lien_lan_monte(session, racine, lanceur=lanceur, run=run)`, lever `ValueError("Lien direct absent : aucune adresse de ce Mac sur le réseau local des autres plateformes.")` avant `prepare_check()` / `observe()`.
4. Injecter le même groupe depuis `_ecran` dans les quatre relevés de l'application (`releve_plateforme`, `releve_gitops`, `releve_gitops_lan`, `choix_master_lan`, créés dans `console.py:234–245`, en passant `lanceur=groupe.lancer`) et dans `_effets_reels` : `Releveur`, `ReleveurGouvernance`, `ReleveurGouvernanceLan`, `etat_plateforme`, `statut_gitops`. Les valeurs par défaut hors écran restent inchangées. Brancher l'attente réveillable des questions pour l'écran, libérée à sa fermeture.
5. Appliquer la séquence à deux phases de `design.md` §2.B : préparation idempotente dès le Oui de sortie d'application, puis démontage final. La préparation pose les marques des déroulés, libère les questions, interdit les ouvertures et annule les lectures ; elle laisse les callbacks `fin` actifs. Ne pas appeler prématurément `liberer` de Test/Exécution, qui pose `fermee` et peut empêcher `fin` d'appeler `exit`. Surcharger `ConsoleApp.exit` avec la signature documentée et délégation à `super` pour les sorties directes. Les refus de sortie n'annulent rien. Un retour ordinaire à l'accueil ne ferme pas le groupe partagé.
6. Protéger les retours tardifs de `ChoixMasterScreen` et la notification du worker de liens de `PresentationTestScreen`, comme les autres workers, sans toucher aux méthodes de `TestScreen` réservées à MCA-373 (`1093, 1116, 1184–1206, 1450`). Aucun import `subprocess` dans `ui/`, aucun test d'architecture désactivé.
7. Lister explicitement dans la vérification les huit workers recensés dans `research.md` §3.1, l'ouvreur système, l'actualisation LAN des navigateurs et les quatre sites de fermeture des navigateurs (`TestScreen.lancer_quitter_apres_la_fin` ligne 1630, plus les trois `on_unmount`). Vérifier les chemins conservés hors du groupe : propriété des fenêtres et relais, PTY et fin de test programmée.
8. Au démontage de Test/Exécution, utiliser la référence conservée à l'application et son état public `is_running` pour déclencher la préparation globale **avant** la fermeture des fenêtres lorsque Textual s'arrête, y compris sans `exit` explicite. `on_unmount` de l'application et le `finally` de `_ecran` restent idempotents ; le `try` de ce dernier couvre la construction, le lancement et le retrait de la présence. Un échec de nettoyage n'empêche aucune libération (dans `lancer_quitter_apres_la_fin`, il est signalé sans empêcher `pop_screen()` ; à la sortie globale, il est conservé, rendu au terminal et produit un échec explicite).
9. Dans le gestionnaire de fenêtres, rendre l'interdiction définitive des ouvertures signalable sans prendre le verrou occupé ; vérifier cette interdiction sous le verrou avant toute nouvelle ouverture. Une ouverture déjà engagée peut finir, puis le nettoyage attend et ferme les seules ressources possédées. Les demandes d'un écran quitté doivent devenir caduques et le rester après l'attente du verrou ; protéger les workers et l'ouvreur système avec la même validité de demande. Une fermeture ordinaire d'écran ne désactive pas définitivement le gestionnaire. Conserver l'ordre des contrôles de propriété et les refus existants, sans signal par groupe sur les navigateurs/relais.
10. Reprise du WIP `0067dec75be97396c7f55b06ca53e8acb85e437b` : autoriser explicitement `TestScreen.ouvrir_liens_plateformes` en plus des trois méthodes de fermeture, selon la précision de `design.md` §2.B. Transmettre une validité propre à l'écran aux deux chemins d'ouverture ; invalider avant nettoyage sans désactiver `fin`. Corriger les régressions signalées sur les applications factices (`sortie_preparee`, `preparer_sortie`) sans assouplir `BaseEcran` ni `TestSources` : conserver les contrats des points d'injection ou adapter seulement les doubles concernés hors zones MCA-373. Les méthodes réservées restent interdites.
10. `relever_et_actualiser` ne commence plus d'actualisation de navigateur après la préparation de sortie. Les contrôles de propriété et le transport propre aux opérations de navigateur restent utilisables pour le nettoyage ; ne pas leur injecter le groupe des relevés déjà fermé. Aucun nettoyeur détaché, aucune réduction des délais de `execution.py` ; la fin de test programmée survit.

### 2.3 Preuves utiles, réellement reproductibles

- **Lanceur réel, faux programme** (`test_console_releve.py`) : programme jetable avec enfant `sleep`, témoin de PID et synchronisation explicite. Couvrir expiration, fermeture concurrente, fermeture répétée, refus de lancement après fermeture (sous-classe d'`OSError`), plusieurs groupes, course création/enregistrement, chef déjà terminé avec tube hérité, sortie invalide en UTF-8, fins de ligne texte, code non nul et réveil immédiat de `Cadence._attendre` sur `arret.set()` avec l'horloge réelle (tout en préservant les tests à horloge factice). Fournir une reproduction par l'API existante `lancer_script(argv, racine, delai)`.
- Le parent de test ne doit pas attendre lui-même indéfiniment un tube hérité par un survivant. Tous les scénarios disposent d'un délai externe et d'un `finally` qui termine uniquement les PID/groupes synthétiques créés par ce test. Ne jamais signaler des PID du cluster ou du navigateur réel.
- **Contrat LAN et décision 3.1** (`test_console_plateforme.py`) : faire passer des appels de `Transport.call` par un `run` ou `lanceur` injecté qui vérifie les kwargs et renvoie des sorties synthétiques. Vérifier délai, `env` nettoyé, stdout/stderr texte, codes acceptés, conversion des erreurs, propagation de chaque injecteur depuis `_ecran` et `_effets_reels`, et absence d'appel d'un transport réel. Prouver tous les cas de **3.1** : `relever_entete_lan(..., travail=True)` n'appelle ni `session_lan` ni `observe` ; `verdict="SANS LIEN"` et `verdict="SILENCIEUSE", ssh=False` n'appellent pas `observe` ; `verdict="SILENCIEUSE", ssh=True` et `verdict="JOIGNABLE"` appellent bien `observe` ; cluster local arrêté avec `ifconfig` sans `10.0.0.` n'appelle pas `observe`, mais avec `inet 10.0.0.1` l'appelle ; `relever_gitops_lan` et `choix_master_lan` échouent immédiatement avec `"Lien direct absent"` lorsque `ifconfig` n'a pas le sous-réseau `/24`, tandis que les doublures `SimpleNamespace` existantes sans `.platforms` continuent de passer.
- **Sortie du processus Python** (`test_console_ui.py`, classe séparée de `BaseEcran`, ajoutée hors de `TestEcranTestQuestions` ligne 2424 réservée à MCA-373) : démarrer un enfant Python dans une session de test dédiée, avec racine temporaire ne contenant que les données nécessaires, vrais sous-processus synthétiques et aucun transport réel. L'enfant utilise une boucle `asyncio.run` entourant l'application de test. Un signal de disponibilité prouve que le relevé lent a démarré ; l'enfant marque l'instant de la demande effective de sortie (le Oui lorsque confirmation nécessaire), et le parent mesure jusqu'à la **fin de cet enfant**, donc après fermeture de l'exécuteur. Délai attendu < 1 s lorsque seules des lectures sont en cours ; délai externe borné pour les cas rouges, récolte et stderr vérifiés. Consigner la durée mesurée de chaque exécution, pas seulement le verdict.
- Le banc rouge utilise uniquement les API présentes sur l'ancien code et branche conditionnellement les nouveaux injecteurs lorsqu'ils existent. Il doit échouer sur une durée ou un descendant survivant, jamais sur `AttributeError`, `TypeError` ou un import manquant. Ne pas modifier les doubles/garde-fous de `BaseEcran` pour autoriser les vrais processus partout.
- Vérifier les sorties tardives des six types d'écrans, les questions libérées, l'attente de 5 s réveillée, q/Ctrl+Q/entrée Quitter et le Oui pendant un relevé de Test : son `fin` doit encore déclencher `exit`. Un Non garde les lectures actives. Le retour à l'accueil permet de nouveaux relevés ; le démontage sans `exit` explicite et le défaut d'application libèrent aussi les fils.
- **Navigateurs et arrêt contrôlé**, avec doubles (`test_console_navigateurs.py`, `test_console_ui.py`) : fermeture attendue d'une ouverture engagée, rejet d'une ouverture en attente du verrou devenue caduque, rejet définitif après sortie globale, nouvelle ouverture permise après fermeture ordinaire d'écran, contrôle de propriété toujours disponible après annulation des relevés, refus de toucher un processus inconnu. Une erreur de nettoyage n'empêche ni l'annulation ni le retour à l'accueil (`lancer_quitter_apres_la_fin`) ni le retour de l'application et reste signalée comme échec. Aucun vrai navigateur.
- **Régression du worker Test** : synchroniser les doubles par événements pour couvrir un worker arrêté avant son appel au gestionnaire puis repris après retour à l'accueil, une demande attendant déjà son verrou, et un worker démarrant après nettoyage. Dans chaque cas, aucune ouverture de l'ancien écran (gestionnaire et repli système), aucune notification sur l'écran détruit ; un nouvel écran peut ouvrir normalement. Couvrir le retour direct après fin, le Oui de retour, `lancer_quitter_apres_la_fin` en gouvernance, le Non et la sortie globale. Ne pas fonder ces preuves sur des temporisations probabilistes. Conserver la possibilité pour `fin` d'achever une sortie confirmée.
- `api-textual.md` reste inchangé. Aucun assouplissement de `TestSources`.

### 2.4 Contrôles de B

```bash
(cd code/tests && python3 -m unittest test_console_releve test_console_plateforme test_console_navigateurs)
# MCA325_PY : interpréteur résolu et contrôlé selon supervision.md.
(cd code/tests && PYTHONDONTWRITEBYTECODE=1 "$MCA325_PY" -m unittest test_console_ui)
python3 code/mca/tools/check_project_rules.py
```

Aucun `bin/check_all.sh` à la fin de B ; le contrôle automatique complet reste celui de la fin d'exécution.

## 3. Lot C — Accueil, avertissement et rendus

### 3.1 Modifications

- **`plateforme.py` / MCA-277** : activer Démarrer avec services arrêtés en Pause/Production/Test ; ne conseiller Démarrer que s'il est actif ; adapter libellé et panneau pour les services d'un cluster déjà allumé. Décrire fidèlement l'arrivée du script existant (`platform_mca.sh:586–616`) : Pause après arrêt explicite ; Production si l'état mémorisé le commande sans arrêt explicite ; depuis Test, Pause avec tempo rapide levé et test noté coupé en l'absence d'arrêt explicite. Des services arrêtés rendent toujours `deja_demarree` faux (Day-0:443–452) : le script refait bien la remise en route, pas un simple contrôle. Ne pas modifier les transitions, le curseur, `geste_visible` ni `besoin_demarrage` : l'ordre de `GESTES` place déjà Démarrer avant Production et Pause, et Quitter le test avant Démarrer.
- **`deroule.py` / MCA-278** : appliquer la matrice de `design.md` §2.D ; garder la question et les codes existants, le refus sans effet, les deux branches du déroulé, le rejeu et l'exclusion de la gouvernance. Lire `dernier_etat` sans confondre null avec un état connu.
- **`plateforme._tableau_plateforme`** : annoncer suspension certaine ou possible après coupure avec `avec_remise=True`, jamais dans les deux Quick Start GitOps.
- **`docs/manuals/commands/all-commands.md`** : corriger les descriptions d'accueil, de Démarrer pour services arrêtés et du lancement depuis coupure (§10/§11, **sans toucher la ligne 645 du §7 réservée à MCA-373**), en accord avec les tests. Les lignes de statut corrigées en A ne sont pas réécrites gratuitement. Conserver ancres et index.

### 3.2 Tests et matrice

**`test_console_plateforme.py` et `test_console_ui.py` (hors `TestEcranTestQuestions` ligne 2424 réservée à MCA-373)** :

- Services arrêtés vrais/faux pour Pause, Production, Test, arrêt explicite, coupure, inconnu, aucun cluster et relevé en cours. Vérifier activation, visibilité, bannière, texte du panneau et absence de démarrage préalable inventé.
- Curseur initial en Pause/Production sur Démarrer ; curseur précédent actif conservé ; `test_coupe` conserve Remettre les tests ; Test conserve Quitter le test prioritaire. Vérifier les autres gestes inchangés sans services arrêtés.
- Tableau de présentation MCA MCS après coupure Production et dernier état incertain ; absence de cet avertissement en gouvernance locale/LAN et après coupure Pause/Test.

**`test_console_deroule.py`, `test_console_fil.py` et `test_console_ui.py`** :

- Refus et acceptation de Production après coupure ; état absent/null/inconnu ; Pause/Test sans question. Vérifier l'absence de commandes, relevés de recette et processus détachés après refus. Corriger l'ancien test qui excluait indistinctement toutes les coupures.
- Avec `mise_en_place_confirmee=True`, la question Production reste posée ; tester réellement l'écran et son choix Non. Couvrir scénarios avec et sans chapitres et exclusion de tous les scénarios `releve=gouvernance`.
- JSON sans réponse : arrêt code 5 à la première question, qui est normalement « Lancer le test ? ». Tester séparément une mise en place déjà confirmée sans réponse à Production, puis le mode automatique qui émet/valide l'avertissement avant les premières commandes. Les effets sont tous factices, y compris `_effets_reels` si le point d'entrée CLI est testé.
- MCA-279 : afficher `abc=` intact sur `PresentationTestScreen`, l'accueil du Test et `RenduFil` interactif ; il reste absent de `deroule.log`, `records/*.json`, sorties de session, JSON et fil redirigé. La réimpression garde la politique de l'écran. Les nouveaux fichiers de valeurs peuvent se trouver dans `fixtures/values.env` sous un dossier temporaire avec `identifiants.CHEMIN_SECRETS` injecté ; aucune lecture de secrets réels. Ces preuves de rendu doivent déjà passer avant le correctif du lecteur, ce n'est pas un défaut à fabriquer.

Faire constater l'échec préalable des corrections MCA-277 et MCA-278 sur les anciens comportements ; ne pas exiger un échec des non-régressions MCA-279.

### 3.3 Contrôles de C

```bash
(cd code/tests && python3 -m unittest test_console_plateforme test_console_deroule test_console_fil test_console_catalogue)
(cd code/tests && PYTHONDONTWRITEBYTECODE=1 "$MCA325_PY" -m unittest test_console_ui)
python3 code/mca/tools/check_project_rules.py
```

`test_console_manuel.py` n'existe pas : `test_console_catalogue` vérifie déjà le manuel. Aucun nouveau module de test ni modification de `bin/check_all.sh` requis pour ces ajouts dans les fichiers existants.

## 4. Lot D — Validation complète sur la branche et remise au superviseur

1. Après exécution et preuves des lots A à C : revue de tout le diff **`origin/main...HEAD`**, de chaque critère d'« Attendu » et de l'absence stricte de collision avec MCA-373 (`git diff -U0 origin/main...HEAD -- docs/manuals/commands/all-commands.md code/mca/console/ui/ecrans.py code/tests/test_console_ui.py` et absence de toute modification dans `gitops_lan.py`, `test_gitops_lan.py`, `diagnostic_helper.py` et `issues/`).
2. Lancer le contrôle automatique complet une fois sur l'arbre final de `mca-325-finitions-console` (avec résolution portable de `.local/venv-console` et sélection déterministe d'`MCA_TEST_CONTROLLER_IMAGE` si plusieurs images locales du contrôleur coexistent sur le Mac) :

   ```bash
   L=$(mktemp /tmp/check.XXXXXX)
   PYTHONDONTWRITEBYTECODE=1 bin/check_all.sh > "$L" 2>&1
   MCA325_RC=$?
   printf 'EXIT=%s\n' "$MCA325_RC"
   grep -E 'ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran |^OK|SAUTÉS' "$L"
   ```

   Exiger code 0, `TOUS LES CONTRÔLES SONT VERTS`, les tests Python `OK` et les tests d'écran **effectivement exécutés**, pas sautés. Aucun essai manuel déjà prouvé non touché n'est rejoué.
3. Sur `main`, le superviseur consigne les résultats, les SHA et les preuves remises par l'exécuteur, coche seulement ce qui est acquis, garde l'issue dans `present/` jusqu'à la fusion autorisée et présente la commande de fusion sans la lancer.
4. Après accord explicite de fusion et fusion effective : mise à jour finale des cases et retrait de `in progress` dans un commit de suivi, puis déplacement dans `past/` dans un commit **de déplacement seul**. Ne pas supprimer la branche sans demande.
5. À chaque arrêt, code vérifié poussé sur sa branche, code non validé en WIP sur cette même branche, suivi vérifié poussé sur `main`. `git status --short` et `git log @{u}..` vides, dits au compte rendu ; aucun fichier de preuve utile à la reprise ne reste seulement dans `/tmp`.
