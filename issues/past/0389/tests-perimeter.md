# Partie « Tests » de la console, exclue de la version Go — MCA-389

Ce document fixe ce qui sort de la version Go et ce qui y reste, d'après la règle absolue du ticket ; les contrats, les commandes, le plan et les lots en sont tirés.

## Règle absolue du ticket

Décision de l'utilisateur, 2026-11-25 (question 24 de `design.md`), mot pour mot : « 24. 1 confirmé : Verifie la regle absolue de ce ticket : dans la console, dans le menu principale, il y a une partie tests. Cette partie test est exclue maintenant du périmetre de ce ticket. toute code python ou bash qui n'est utile que à cette partie test est expclue du périmtre GO et ne doit pas etre converti en GO. »

**Critère.** Un fichier, une commande ou une fonction Python ou Bash qui ne sert qu'à la partie « Tests » ne se convertit pas en Go : il n'a ni contrat à recevoir, ni cas Go, ni lot. Ce qui sert aussi à un autre processus reste dans le périmètre, pour la seule partie qu'emploie cet autre processus. Ce processus peut être l'installation, la vérification, les états de la plateforme, la sauvegarde, la restauration, la gestion des projets, la gouvernance ou la désinstallation.

**Ce qui en découle, sans question** :

- la version Python, tests compris, reste entière jusqu'à ce que les tests soient portés, dans MCA-404. Ses tests entrent dans le conteneur du contrôleur et y lancent du Python (décision 18, fait 1) ;
- l'interchangeabilité de la décision 18 porte sur tous les processus qui restent. Un test se joue seulement avec la console Python ;
- quand un processus Go trouve un test Python en cours ou coupé, il lit et affiche cet état, et il refuse ce que le Python refuse pendant un test (Production, Désinstaller, restauration du parc). La Pause rend les délais normaux et lève les retenues ; Démarrer marque le test coupé ; la désinstallation retire la plateforme GitOps de test possédée. L'arrêt pendant un test, et « Arrêter et remettre à zéro », remettent les tests à zéro comme la version Python (décision 27.1) ;
- pendant un test, une commande du Day-0 Go qui redéploie le contrôleur (installation rejouée, `--finalize`, `--reload-controller`) refuse avant toute action et le dit. La version Python y remet le tempo rapide (`reappliquer_tempo_apres_redeploiement`), ce qui demanderait de porter le tempo. Un test commencé avec une version se termine avec elle (décision 18) : le refus suffit. Si un tempo est resté posé hors test, le Day-0 Go rend les délais normaux, comme la version Python ;
- les questions 21, 22 et 23 sont closes : la console Go ne lance aucun test, et la campagne `clone-mca62` comme les trois outils des agents ne servent qu'aux tests ;
- le changement de démonstration (`bin/switch_mca.sh`, C-150), retenu sans question à la question 19, sort lui aussi : il ne sert qu'à préparer les démonstrations, qui sont des tests de la page « Tests ».

## 1. Exclu : ne se convertit pas en Go

Console (`code/mca/console/`) :

- la page « Tests » (onze démonstrations et recettes rapides, scénarios du plan de recette) et les entrées de l'accueil « Quitter le test », « Remettre les tests à zéro » et « Retirer le test GitOps » ;
- la commande `bin/console_mca.sh recette ID` (`console-recette-fil`) ;
- le moteur et le déroulé des scénarios : `scenario.py`, `deroule.py`, `moteur.py`, `conditions.py`, `chapitres.py`, `fil.py` et `scenarios/*.toml`, importés seulement par la page « Tests », son déroulé et `recette ID` ;
- `identifiants.py`, lu seulement par la présentation et le déroulé d'un test ;
- `navigateurs.py` (fenêtres pilotées, relais), employé seulement par la présentation et le déroulé d'un test, sauf le retrait du profil de navigateur à la désinstallation ;
- dans `releve.py`, le relevé d'un projet de recette, sa cadence et son rejeu ;
- dans `plateforme.py`, les tableaux de préparation d'un test et les relevés `gitops status` et de la paire LAN à préparer ;
- dans `execution.py`, les variables réservées aux tests (remise à zéro ciblée, préparation de Playwright, pipeline public, pas à pas) ;
- dans `ui/ecrans.py`, les écrans de la page « Tests », de la présentation et du déroulé d'un test.

Kit de recette (`bin/acceptance_mca.sh` et `code/mca/acceptance/`) :

- les sous-commandes qui ne servent qu'aux tests :
  - `project list`, `project add` et `project remove` pour les projets de recette ;
  - `renovate run` ;
  - les sept actions de `hold`, les quatre de `fault` et les trois de `fast` ;
  - `reset`, `check-clean`, `quit` et `scheduled-end`, comme commandes ; la remise à zéro qu'emploie l'arrêt reste (§2) ;
  - `gitops prepare`, `status`, `finish`, `fast-preflight`, `fast-pause` et `remove` ;
  - les sous-commandes de `gitops-lan`, sauf `master` ;
  - `ui-quickstart`, `mcs-ui-proof` et `public-replay` ;
  - `ui-activate-ci`, `ui-candidate` et `ui-governance` ;
- les projets de démonstration `demo-break`, `demo-mcs-public`, `demo-mcs-ui`, `demo-ui` et `demo-vuln`, et les pilotes `ui_driver.js`, `mcs_ui_driver.js` et `mcs_public_driver.js` ;
- `ui_candidate.py`, `ui_quickstart.py`, `mcs_ui_proof.py`, `ui_bench.sh`, `ui_governance.sh`, `ui_timeout.rb`, `gitops_images.py`, `gitops_token.py`, `gitops_lan_bootstrap.py` et `outils_agent.sh`.

Autres scripts et outils :

- `bin/reset_mca.sh acceptance` ;
- `bin/pace_mca.sh`, le tempo rapide ou de présentation des tests ;
- `bin/switch_mca.sh` ;
- `code/mca/tools/governance_steps.sh`, le pas à pas de la gouvernance ;
- l'option `--for-test` de `bin/platform_mca.sh start`, lancée seulement par l'accélération d'un test ;
- dans le Day-0, les fonctions de la plateforme MCA GitOps gérée (`gitops_day0`, `gitops_token`), sauf ce qu'emploie la désinstallation ;
- dans le contrôleur, l'exception de la démonstration publique (MCA-401, projet `demo-mcs-public`) ;
- `code/mca/tools/governance_scenario.sh` et `code/mca/tools/bench_check.sh`.

**Contrats qui sortent entièrement (16)** : C-072, C-073, C-078, C-090, C-093, C-094, C-096, C-097, C-098, C-099, C-100, C-101, C-116, C-123, C-149 et C-150.

**Contrats qui perdent leur partie de test** :

| Contrat | Ce qui sort |
|---|---|
| C-039, C-040, C-051, C-052, C-056, C-059 | l'exception de la démonstration publique (MCA-401) |
| C-070 | l'option `recette` |
| C-071 | scénarios TOML, chapitres, conditions et plan de recette ; le catalogue et le manuel restent |
| C-074 | les variables réservées aux tests (MCA-392, MCA-401, pas à pas) |
| C-076 | les relevés numérotés et leur rejeu |
| C-077 | les identifiants de laboratoire et les modes de préparation d'MCA-395 |
| C-079 | la navigation vers la page « Tests », la présentation et le déroulé |
| C-091 | les projections propres à `demo-mcs-public` |
| C-092 | le banc MCA GitOps, sauf le retrait de la plateforme de test possédée pendant la désinstallation, et la transaction `reset` de l'arrêt |
| C-095 | `gitops-lan`, sauf `master` et ce que lit « Choisir le master » |
| C-115 | le pas à pas des commandes de preuve et de bascule |
| C-119 | `scheduled-end` et `start --for-test` |
| C-122 | `check-clean`, `quit`, `reset_mca.sh acceptance`, la remise à zéro ciblée et `reset` comme commande ; la remise à zéro interne de l'arrêt reste |
| C-124 | les fragments que seules des commandes exclues envoient au pod |
| C-143 | la démonstration complète, et la preuve sur `miniserver` (décision 26) |
| C-145 | les tests et le passage d'une démonstration à l'autre |

Il reste 97 contrats à recevoir sur 113.

## 2. Reste : sert aussi hors des tests

- Commandes de gouvernance du Day-0 : `--governance-status`, `check`, `prove`, `prove-protection`, `switch`, `master`, `follow`, `admin-*`, `diff` et `--lan-check`. Elles sont documentées comme gestes de l'administrateur dans `docs/manuals/administrator/governance-sync.md`, même si les recettes MCA GitOps les emploient.
- `code/mca/acceptance/gitops_lan.py`, pour deux usages seulement : la sous-commande `master`, que lance `--governance-master` du Day-0 (`bin/mca-init-day0-kiac_mca.sh:63`), et la lecture des Mac connectés et de l'écart entre dépôts, qu'emploient l'en-tête de l'accueil et « Choisir le master » (`code/mca/console/plateforme.py`, `relever_entete_lan`, `choix_master_lan` et `diff_master_lan`).
- Le retrait, à la désinstallation, d'une plateforme MCA GitOps de test possédée (`bin/teardown_mca.sh:320-322`, `gitops.sh`, transaction `teardown`) et du profil de navigateur des tests (`bin/teardown_mca.sh`, `retirer_profil`).
- La reconnaissance d'un test en cours ou coupé dans les états de la plateforme. `bin/platform_mca.sh` charge le kit de recette : il affiche EN TEST, refuse ce qui est interdit pendant un test, et la Pause lance `fast off` (`:218-229`), qui rend les délais normaux et lève les retenues. Démarrer en fait autant s'il arrive en Pause avec un tempo resté posé (`:638`) et marque le test coupé (`:642`). Seule cette partie de `fast` et de `hold` se porte, pas les commandes de recette.
- La remise à zéro des tests, pour « Arrêter » pendant un test et « Arrêter et remettre à zéro » seulement (décision 27.1 ; `bin/platform_mca.sh:407-414`, `bin/acceptance_mca.sh:1299-1380` et ce qu'elle appelle, transaction `reset` de `gitops.sh`) : retenues et pannes levées, projets de démonstration retirés, `demo-app` à neuf, historiques, preuves et comptes de test effacés, état vierge contrôlé, délais normaux. Aucune commande ni entrée de la console Go ne la lance seule : « Remettre les tests à zéro » et « Quitter le test » restent exclus (décision 24).
- La route `POST /api/admin/demo-hold` du contrôleur (C-039) : la Pause l'appelle pour lever une retenue, `GET /api/state` rend la retenue, et `docs/architecture/controller.md` la documente (C-138). Son comportement hors démonstration publique est déjà prouvé.
- `bin/acceptance_mca.sh status` et `etat_format.py` (C-091) : l'état des projets, avec les failles sous exception, est cité dans `docs/manuals/administrator/vulnerability-exceptions.md`.
- `bin/acceptance_mca.sh project remove-declared` (C-122), commande interne de `--remove-project` du Day-0.
- `bin/platform_mca.sh fleet` et `diagnose`, gestes de l'administrateur (`docs/manuals/administrator/`).
- `bin/reset_mca.sh platform` (reconstruction de la plateforme, `operating-principles.md`), la vérification et toutes les autres entrées de l'accueil.
- La page « Commandes » de la console, avec son catalogue et son manuel (`catalogue.py`, `manuel.py`) : elle reste, sans les commandes exclues ci-dessus. Le catalogue `commandes.toml` n'est pas modifié ; la console Go porte sa propre liste des commandes qu'elle n'affiche pas, celle de `commands.md`.
- Le fichier de présence de la console, l'historique et les journaux des commandes.

**Commandes de lecture LAN.** Le manuel de l'administrateur cite aussi `gitops-lan status`, `gitops-lan check` et `gitops-lan prepare --check`. Elles servent à observer et à préparer la paire d'un test. L'administrateur garde `--governance-status`, `--governance-check`, `--lan-check` et « Choisir le master », qui donnent la même lecture : elles restent exclues.

**Corrections du 2026-11-25 (relecture du code de référence).** La première version de cette liste se trompait sur six points, corrigés ici par le seul critère de la règle :

| Point | Première version | Fait constaté |
|---|---|---|
| C-071 | exclu en entier | la page « Commandes » emploie le catalogue et le manuel : il ne perd que sa partie de test |
| C-094, `gitops_token.py` | gardé pour la finalisation du Day-0 | `gitops_token` n'est appelé que par la préparation de la plateforme GitOps de test (`gitops_day0`) et par `ui_bench.sh` : exclu |
| `gitops_lan.py` | gardé pour `master` seul | l'accueil et « Choisir le master » l'emploient aussi pour lire |
| C-096 | partie de test | l'amorçage n'est lancé que par la préparation d'un test : exclu en entier |
| C-116, pas à pas ; C-078, navigateurs | absents de la liste | employés seulement par le déroulé d'un test : exclus |
| Arrêter pendant un test | « rend les délais normaux, marque le test coupé » | `bin/platform_mca.sh:407-414` lance la remise à zéro complète : question 27, tranchée 27.1 |

## 3. Suites

- Le plan, les contrats, les lots du testeur et les lots Go, `commands.md`, `migration-plan.md`, `test-writing-guide.md`, `test-strategy.md`, `architecture.md`, `risks.md`, `supervision.md` et les cases d'« Attendu » sont révisés à partir de cette liste le 2026-11-25. En cas d'écart entre eux et elle, elle prévaut.
- Décision 20.1 : un cycle de vie complet, sur un Mac, d'une plateforme installée et utilisée avec la seule version Go (`plan.md` §6).
- Décision 27.1 : l'arrêt pendant un test remet les tests à zéro comme la version Python.
- Décision 25 : le code Go déjà écrit pour la partie exclue reste dans la branche, hors réception. Il est relié à MCA-404 (« Terminer la ré-écriture des tests/recettes/UAT en GO », dans `future/`) par la branche `mca-404-tests-go`, créée à `347fe833`. Le portage de tout ce qui est listé au §1 revient à MCA-404.
- Décision 26 : aucune preuve sur `miniserver`. Le parcours Linux se prouve dans des conteneurs Apple `container` du Mac.
