# Guide d’écriture des tests de contrat — MCA-389

Ce guide est destiné à l’agent de niveau intermédiaire chargé d’écrire et compléter la suite de tests de contrat boîte noire sous `code/tests/contract/` (sur la branche `mca-389-tube-migration`), sans jamais modifier un seul fichier de la version Python/Bash existante.

## 1. Règles impératives avant d’écrire la première ligne

1. **Règle absolue sur l’existant Python/Bash :** interdiction formelle de modifier, renommer ou déplacer tout fichier de `code/*.py`, `code/mca/`, `bin/*.sh`, `config/` ou `code/gitops/`. Tout le travail vit uniquement dans `code/tests/contract/` (et `.local/venv-tube-migration/` non suivi par Git).
2. **Boîte noire stricte :** un test de contrat n’importe **jamais** de fonction interne de `mca_controller`, `mca_core` ou `mca.*` (sauf l’adaptateur de lancement de l’environnement de test). Il invoque exclusivement les points d’entrée publics (CLI, HTTP, sous-commande locale `C-124`, fichier sur disque) via l’adaptateur `target` (`MCA_CONTRACT_TARGET=python|go`).
3. **Isolement obligatoire :**
   - Créer un dossier neuf sous `.local/test-tmp/<run-id>/` par test (via fixture `isolated_env`).
   - Toujours exporter `MCA_ETAT_FICHIER=<tmpdir>/mca-etat.json`.
   - Ne jamais appeler `kubectl` réel, ne jamais toucher `mca-cluster`, ne jamais lire `.local/secrets/` ni `~/.omlx/api_key`.
4. **Ne pas corriger les défauts existants :** si le code Python existant échoue d’une manière documentée dans `risks.md` (`R-01` à `R-08`), le test fige exactement ce comportement observé et y appose un commentaire `# Réf. risks.md R-0x` afin que Go le reproduise sans surprise.

## 2. Arborescence et conventions de nommage

```text
code/tests/contract/
  README.md                       # Lancer le banc, écrire un cas, recevoir un lot Go
  conftest.py                     # Fixtures (target, isolated_env, tool, make_controller, platform, git_platform, world, scenario), non-fuite, rapport par contrat
  pytest.ini                      # Réglages de pytest
  reference.sha                   # Révision de main qui fait foi
  partial.toml                    # Registre des contrats partiels, des contrats et des commandes hors périmètre (lot B0, §4)
  harness/
    runner.py                     # Adaptateur unique : traduit (outil, arguments) → commande Python OU binaire Go
    confine.py                    # Confinement de chaque commande, pièges Python/Ruby/Bash pour la cible go
    ct.py                         # Conteneurs Apple `container` du contrôleur et image des workers
    trace.py                      # Enregistreur de scénarios du contrôleur
    resume.py                     # Coupure puis reprise aux cinq jalons persistés (C-052, C-141)
    fragments.py                  # Vrais fragments que les scripts envoient au pod (C-124)
    wpsign.py                     # Signature Woodpecker, clé Ed25519 jetable
    normalize.py                  # Normalisations strictement autorisées (test-strategy.md §5)
    compare.py                    # Comparateurs Niveau B (octets), Niveau J (JSON strict), Niveau L (SQLite), golden
  fakes/
    server.py                     # Serveur HTTP doublé qui consigne chaque requête
    world.py                      # Plateforme complète doublée autour du contrôleur
    platform.py                   # Forgejo, Woodpecker, SonarQube et Kubernetes doublés
    gitforge.py                   # Faux Forgejo à vrais dépôts Git bare
    kube.py                       # Faux serveur API Kubernetes
    sonarqube.py                  # Faux SonarQube
    openai_api.py                 # Faux serveur OpenAI compatible (/v1/models, /v1/chat/completions)
    openhands-fake/               # Faux moteur OpenHands : bibliothèque pour la référence, serveur local pour Go
    path_stubs.py                 # Générateur de stubs PATH traçants
  golden/
    c-010/ ... c-132/             # Sorties de référence régénérées uniquement depuis Python
  tools/
    compare_reports.py            # Ce qu'un changement casse, retire ou répare entre deux rapports
    implementation_nulle.py       # Cas qui restent verts face à un programme qui ne fait rien
  test_c001_c008_core_pure.py
  test_c020_c029_controller_http_ci.py
  test_c021_c029_routes_ci.py
  test_c030_c042_routes_workers_admin.py
  test_c030_c043_controller_http_admin.py
  test_c050_c058_fonctionnement.py
  test_c050_c059_controller_runtime.py
  test_c060_c061_forgejo_restore.py
  test_c062_c063_osv_refresh.py
  test_c064_c065_sonar_llm.py
  test_c066_c069_workers_and_ui.py
  test_c066_worker_de_reparation.py
  test_c069_jobs_et_garde_reseau.py
  test_c070_c080_console.py
  test_c090_c101_acceptance_gitops.py
  test_c090_c123_acceptance_platform.py
  test_c093_c133_tools_pack1.py
  test_c110_c124_platform_and_pod_cli.py
  test_c130_c138_tools_and_bench.py
  test_c134_c138_tools_pack2.py
  test_c137_c138_c143_c144_check_linux_bench.py
  test_c140_c141_cross_compat.py
  test_c142_c144_offline_linux_bench.py
```

La correspondance entre contrats et cas est le rapport par contrat du banc (`rapport-<cible>.json`, écrit par chaque session), jamais le nom d’un module.

- Chaque fonction de test porte l’identifiant du contrat en préfixe et un marqueur pytest `@pytest.mark.contract("C-xxx")` : ex. `def test_c020_woodpecker_rejects_bad_ed25519_signature(controller_target, fake_woodpecker):`. Depuis le lot B0, il porte aussi le marqueur `@pytest.mark.command("<id>")` de chaque commande du catalogue qu’il joue (`commands.md`).
- Chaque fichier de test couvre explicitement : (1) le cas nominal, (2) les **refus** et codes d’erreur exacts, (3) les **appels qui ne doivent pas partir** (assertion sur `fake_service.requests == []`), (4) les **doublons / idempotence**, (5) les **interruptions / états hérités** si applicables.

## 3. Trois exemples commentés

### Exemple A — Les deux alias de validation (C-001, niveau B)

Exécuter chaque cas avec `validate-policy`, puis `validate-contract`, comme seul argument de `code/mca_core.py`. Envoyer le projet JSON sur stdin. L’adaptateur Go passe les mêmes octets et arguments à `mca-core`.

| Entrée synthétique | Effet à vérifier pour les deux alias |
|---|---|
| `{}` | Code 0, stdout et stderr vides. |
| `{"policy":{"mode":"x"}}` | Code 1, stderr vide. Stdout contient exactement `policy.mode: 'x' invalide (attendu : strict, security-first)` suivi d’un saut de ligne. |
| Argument de trop ou JSON illisible | Deux cas distincts, code 1 et diagnostic sur stderr. Relever séparément usage erroné et erreur de décodage sur la référence. |

Le point d’entrée et le test historique figurent dans `code/mca_core.py` et `code/tests/test_mca_core.py` (`test_cli_used_by_day0`). Un test qui passe un nom de fichier en argument exerce uniquement l’erreur d’usage.

### Exemple B — Promotion interrompue (C-028, C-052 et C-141, niveaux B et J)

1. Créer un dépôt synthétique avec un candidat éligible, ses témoins et le digest précédent. Par le point d’entrée HTTP, envoyer le résultat du candidat à `POST /api/candidate-result` (C-028). Utiliser l’identité de tâche réellement présente dans l’état produit.
2. Pour le cas `committing`, le double Git enregistre le push et retient son acquittement. Observer le jalon dans `state.json` et le nouveau commit côté dépôt, puis arrêter brutalement le contrôleur depuis le banc. Un délai expiré avant l’observation du jalon fait échouer le cas.
3. Après extinction, lire les octets de l’état et sauvegarder le SHA de promotion. Libérer le double et relancer le contrôleur sur le même volume et les mêmes dépôts. Comparer les changements au delta Git initial (un seul commit de promotion), le digest précédent, les appels et l’état final au golden. La stratégie §6 donne les quatre autres frontières. À P1.4 le lecteur est Python ; au lot Go 2 vérifier Python → Go et Go → Python.

### Exemple C — Verrou OSV et remplacement du processus (C-062 et C-063, niveau B)

- **C-062.** Donner au processus un `OSV_DB_ROOT` et un `OSV_OFFLINE_ROOT_DIR` sous la racine du test. Un second processus prend un vrai verrou exclusif sur `.verrou` du premier dossier. Vérifier les effets et la sortie tant que le verrou est détenu, puis après sa libération. Simuler les réponses réseau au niveau de l’outil curl. Le lot Go 3 joue aussi la contention entre langages.
- **C-063.** Lancer le vrai CLI de rafraîchissement avec une commande factice en argument. Cette commande écrit son PID, ses arguments et les variables OSV pertinentes dans le dossier du cas. Le PID doit être celui du processus initial. Capturer stdout et stderr séparément. Sur stdout, la ligne machine commence par les caractères `MCA-OSV-DB` suivis **d’une espace ASCII** puis du JSON. Comparer aussi les champs du bilan, avec et sans base. La fonction `report` et la constante `PREFIX` de `code/mca/renovate/osv_db_refresh.py` définissent le format lu par le contrôleur.

## 4. Registre des contrats partiels : ce qui reste à prouver, lot par lot

Liste fermée au 2026-11-25, tirée de `check-tests.md` §9.5, §10 et §11 et du rattachement R-11 de `contracts.md`, réduite au périmètre de la décision 24 (`tests-perimeter.md`) : rien ne s'écrit pour les seize contrats sortis ni pour la partie de test des contrats mixtes. Au lot B0, elle devient le registre du banc (`code/tests/contract/partial.toml`, `plan.md` §3 bis, B0.5) : chaque lot T en retire les lignes qu'il prouve, et la réception stricte refuse tant qu'il en reste. Une ligne dit ce qu'il faut observer ; la méthode suit les §1 à §3 et `check-tests.md` §9.5. Les contrats sans cas joué, ou couverts seulement par des cas d'enveloppe, sont aussi signalés par le rapport du banc. Toutes les preuves s'établissent d'abord contre la référence ; les cas `needs_go` se jouent sur la seule cible go.

**T1 — Contrôleur, services et workers**

| Contrat | Ce qui manque |
|---|---|
| C-059 | Reprise `ui_repair_waiver`. |
| C-066 | Secrets retirés avant les commandes du candidat ; rejeu Playwright initial (réussi, en échec, délai dépassé, indisponible) ; diagnostic filtré et masqué ; consigne qui impose `mca-ui-test` au premier plan ; délai du contrôle local dépassé. |
| C-067 | Aucun cas : même montage que C-066 dans l'image `ui-runner` ; message final `<report>`, captures, ordre d'envoi des artefacts, rapport absent ou mal formé, nettoyage. |
| C-068 | Lanceur joué aussi sous Linux, dans son image. |
| C-124 | Les fragments des commandes du périmètre, appelant par appelant (Day-0, états, vérification, diagnostic, `status`, retrait d'un projet, restauration) ; la liste se fige au début du lot parmi les 26 relevés, 8 joués aujourd'hui ; cas `needs_go` : même résultat pour l'appelant avec l'image du contrôleur Go qu'avec celle de la référence (joués à partir du lot Go 2). |
| C-140 | Plus de deux services comparés dans deux copies indépendantes. |
| C-141 | Reprise croisée des fichiers d'exploitation (`MCA_ETAT_FICHIER`, ConfigMaps d'état, de tempo et de retenue laissées par un test Python), des sessions de la console, des Jobs et pipelines lancés par l'autre version. |

**T2 — Plateforme, installation et Day-0**

| Contrat | Ce qui manque |
|---|---|
| C-110, C-114 | `setup` par son chemin par défaut, sans `MCA_DAY0_SCRIPT` ; vérification en échec : code 1, compte rendu rouge, aucune Pause ; bloc « ÉCHECS ET ACTIONS » de `--verify` (MCA-397). |
| C-111 | Cache absent, corrompu, périmé ; `--only controller` ; `--delete-builder` ; contenu de `versions.lock`, `images.txt` et `SHA256SUMS`. |
| C-112, C-113 | Chaque mode du Day-0 du périmètre (`commands.md`), dont ceux sans entrée Go : manifestes rendus, verdicts, fichiers d'état et appels qui modifient, sur une copie avec de faux `kubectl`, `helm`, `kiac` qui servent un état cohérent. Sur la cible go, refus de redéployer le contrôleur pendant un test Python, avant toute action (`tests-perimeter.md`). |
| C-115 | État, vérification, porte SonarQube, recette administrateur (`admin-*`), comparaison, preuve, preuve de protection, suivi, changement de master, `--governance-master`, alignement : verdicts et PR sur une forge doublée, sans pas à pas. |
| C-117 | `--init-clone`, adoption, `--platforms-check`, refus d'agir sur la plateforme d'un autre dossier. |
| C-118 | Cluster vivant qui répond au contrôleur ; `--work` ; test en cours lu dans `mca-recette-accelere` et `mca-recette-retenue`. |
| C-119 | Pause, Production, arrêt, démarrage (`--for-pause` compris), arrêt forcé, rapport de reprise transmis à `start` (MCA-399). Avec un test Python en cours : Production refusée, Pause qui rend les délais normaux et lève les retenues ; avec un test coupé : Démarrer le marque. Arrêt pendant un test et `stop-and-reset` (test en cours ou non) : remise à zéro jouée avant l'arrêt, une seule question, remise à zéro incomplète qui laisse l'arrêt se faire et le test noté coupé. |
| C-120 | Reprise réseau d'MCA-399 (contexte de kiac, sondes bornées, nouvelle reprise), `--update-hosts`, `--lan-check`. |
| C-121 | `restore.sh` complet : inspection, cycle du pod d'aide sur l'image dédiée, redémarrage de Forgejo, annulation, finalisation. |
| C-122 | `teardown --check`, démontage confirmé (ressources gardées, `--purge-images`, `/etc/hosts`, profil de navigateur des tests), refus pendant un test, `reset platform` par son chemin par défaut, refus de `reset all`, `--remove-project` avec `project remove-declared` (dépôt, ressources, oubli par le contrôleur). Remise à zéro interne de l'arrêt, par le point d'entrée de l'arrêt seulement : jeton Woodpecker refusé (rien fait), retenues et pannes levées, projets de démonstration présents ou absents, `demo-app` et dépôts à neuf, dépôt hors liste fermée et projet réel jamais touchés, SonarQube, preuves et comptes, trace restante (NO-GO), interruption puis reprise. |

**T3 — État des projets, désinstallation MCA GitOps et master LAN**

| Contrat | Ce qui manque |
|---|---|
| C-091 | `acceptance status` par son point d'entrée ; `sha` sur une PR qui porte `head.sha` (faux vert prouvé). |
| C-092 | Transaction `teardown` : plateforme de test possédée, propriété douteuse, verrou tenu, interruption entre deux écritures, dossier tiers intact. Transaction `reset` de l'arrêt : sans plateforme de test, avec plateforme de test arrêtée (jamais démarrée) ou en marche, interruption. |
| C-095 | `gitops-lan master` et `--governance-master`, lecture des Mac connectés et écart entre dépôts, face à un partenaire SSH doublé : adresses, dossier, commandes émises, codes, disparition du partenaire. |

**T4 — Console**

| Contrat | Ce qui manque |
|---|---|
| C-070, C-071 | Préparation et vérification lancées pour de bon sur une copie ; `recette` refusée par l'usage (cible go) ; catalogue et manuel synthétiques, renvoi manquant, catalogue invalide. |
| C-074 à C-077, C-079 | Écran sous pseudo-terminal, lu par un émulateur de terminal : touches, textes visibles, gestes de l'accueil par état (test Python en cours et coupé compris), commandes lancées (argv, environnement filtré), journaux, sessions réelles et budget des sondes (C-076), en-tête LAN et « Choisir le master » (C-077). Sur la cible go : ni « Tests » ni commande sortie du périmètre. |

**T5 — Outils et banc Go**

| Contrat | Ce qui manque |
|---|---|
| C-130 | Résolution Bonjour réellement servie par une doublure. |
| C-131 | Parc partiellement joignable : GO, PARTIEL, NO-GO, ordre de démarrage, restauration de ce que la commande a changé. |
| C-133 | Moteur de diagnostic complet : causes, réserves, solutions, verdict, relevé manquant, `--run` en 124 et 127, état d'exploitation jamais écrit. |
| C-134 | Dépôt synthétique conforme puis non conforme. |
| C-135 | Projets jumeaux : même décision de sélection, carte absente ou incompatible, contrôles obligatoires gardés. |
| C-136 | Modes complet, ciblé et séquentiel ; contrôle en échec ; verrou concurrent ; moteur absent. |
| C-137 | `needs_go` : image absente, ambiguë, rapport incomplet, conteneur nettoyé, sans `python3` dans l'image. |
| C-138 | États du diagramme Mermaid de `docs/architecture/controller.md` : état en trop, état manquant. |
| C-144 | Passage réel du banc Go, parité cas par cas, appariement des tests historiques (`legacymap`), contrats orphelins. |

**T6 — Autonomie, images et manifestes** (`needs_go`)

| Contrat | Ce qui manque |
|---|---|
| C-146 | Chaque commande du périmètre jouée depuis la copie sans Python ni Bash (B0.9), comparée à la référence ; aucun interpréteur ni script de MCA lancé. |
| C-147 | Construction hors réseau de chaque image Go pour `linux/arm64` et `linux/amd64`, et démarrage dans un conteneur Apple `container` ; si `linux/amd64` ne s'y exécute pas, son démarrage est déclaré non prouvé ; aucune image de base de MCA en Python ; serveur OpenHands présent au verrou. |
| C-148 | Dépôt d'infra rendu par la version Go : CronJob Renovate, Job de la porte SonarQube, contrôleur, Jobs des workers et garde réseau sans Python ; mêmes noms d'objets et réglages que la référence. |

**T7 — Interchangeabilité** (décision 18)

| Contrat | Ce qui manque |
|---|---|
| C-145 | Pour chaque processus de la liste fermée (sans les tests), enchaînements Go puis Python puis Go et Python puis Go puis Python sur une même plateforme doublée, sans action entre deux ; contrôles de la version Python verts après un processus Go ; images déclarées selon la version présente dans le dossier ; processus Go lancé pendant puis après un test Python. Arrêt Go pendant un test Python compris (décision 27.1). |

**T8 — Propriétés et couverture** (réception de la référence, `plan.md` §4)

| Contrat | Ce qui manque |
|---|---|
| C-002, C-003, C-006, C-010, C-011 | Tests de propriétés (`test-strategy.md` §7), bornés en nombre d'exemples quand ils passent par le contrôleur. |
| Modules critiques | Couverture de branches mesurée, contrôleur compris dans son image, au moins 90 % par module après les seules exclusions du `test-strategy.md` §8. |

C-080 ne figure pas au registre : il se joue sur la seule référence (marqueur `python_only`). Les seize contrats sortis n'y figurent pas non plus : ils sont dans la table `contrats_hors_perimetre` (`plan.md` §3 bis, B0.13), et leurs cas déjà écrits attendent MCA-404.

## 5. Critères d'acceptation chiffrés pour l'agent intermédiaire

La suite de tests de contrat de référence en Python (`code/tests/contract/`, branche `mca-389-tube-migration`) n'est déclarée terminée, à la réception T8, que lorsque **tous** les critères suivants sont prouvés :

| Critère | Seuil exigé | Commande / preuve attendue |
|---|---|---|
| Stabilité (zéro flake) | **3 exécutions consécutives 100 % vertes** contre `MCA_CONTRACT_TARGET=python`, au même SHA, sur données neuves | 3 lancements complets `pytest code/tests/contract/` → `EXIT=0` sans saut inattendu ni nouvel essai. |
| Traçabilité des contrats | **100 % des contrats du catalogue** lu au commit de `reference.sha` (97 au 2026-11-25) prouvés par au moins un cas de comportement, hors contrats propres à une cible, comptés à part ; registre des contrats partiels vide | Rapport de session : `contracts_without_case`, `contracts_facade_only` et `contracts_partial` vides. |
| Traçabilité des commandes | **Chaque commande du périmètre** (`commands.md`, première partie) jouée par au moins un cas de comportement | Rapport : `commands_without_case` vide. |
| Encadrement | Aucun contrat de comportement aveugle face aux trois implémentations nulles ; **tout cas de comportement de la cible go rouge face à la variante qui délègue** | `tools/implementation_nulle.py` (quatre variantes) → code 0 ; exceptions nommées au fil, cas par cas. |
| Confinement | Chaque commande de la cible confinée ; aucune lecture ni exécution d'un script ou programme de MCA par la cible go ; aucune écriture dans le projet | Rapport : `confinement` complet ; les neuf essais du `check-tests.md` §11.2 rejoués dans un cas du banc. |
| Couverture de branches | **≥ 90 % de couverture de branches** mesurée par `coverage run --branch` sur chaque module critique de `test-strategy.md` §8, contrôleur compris dans son image | Rapport `coverage report --show-missing` archivé dans le fil de l'issue, chaque exclusion sous 90 % explicitement justifiée et conforme à `test-strategy.md` §8. |
| Intégrité de l'existant Python/Bash | **0 octet modifié** dans le code Python/Bash existant | `git diff origin/main -- code/*.py code/mca/ bin/ config/` strictement vide. |
| Propreté et sécurité | 0 écriture dans `.local/state/mca-etat.json`, 0 appel cluster, 0 fuite de secret, 0 fichier résiduel suivi dans `git status` | `git status --short` propre et contrôle `assert_no_leak` actif sur 100 % des cas. |
| Parité non-régression MCA | `bin/check_all.sh` toujours 100 % vert avant validation du lot de tests | `TOUS LES CONTRÔLES SONT VERTS`. |
