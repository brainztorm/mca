# Audit des tests de contrat d'MCA-389

**Avis pour confier la traduction à un agent d’exécution.** Les tests protègent déjà des comportements importants, dont le retour arrière GitOps et la conservation des données après restauration. Ils laissent aussi passer une installation annoncée vérifiée sans appel à la vérification, une commande de Job inadaptée et un contrat YAML qui sélectionne zéro test Go. Le §8 donne les preuves, les tests à conserver et les corrections prioritaires. Ses rectifications s’appliquent aux appréciations antérieures des §1 à §7. Les préconisations à retenir, y compris le retrait de la campagne de mutation, figurent au §8.4. Le §11 consigne la contre-vérification de la section 10 (2026-11-25), ce qui en a été revérifié et les suites données. Le §12 consigne l'audit de R-11, B0, T1 et T2 (2026-11-26) et sa relecture (§12.6) : aucun de ces lots n'est reçu, et leurs corrections forment le lot CR, en huit sessions (`supervision.md`, CR1-A à CR3-C).

Audit en lecture seule du 24/11/2026 sur la branche `mca-389-tube-migration` (`06eaebf9`), demandé par l'utilisateur : les tests de contrat encadrent-ils vraiment un agent moins capable qui développera la version Go de MCA, sans test complaisant, sans test toujours positif, sans test qui ne teste pas vraiment ?

**Limites de l'audit.** Lecture du code des tests (218 fonctions de test sous `code/tests/contract/`) et des outils du banc (`traceability.go`, `legacymap.go`). La suite pytest n'a pas été rejouée et aucun test de mutation n'a été fait : le poste n'avait ni `.local/go-cache` ni le venv du banc, et les installer demande l'accord de l'utilisateur.

**Verdict.** La suite est solide sur le contrôleur, la restauration, les workers déterministes et les outils internes. Elle est trop faible pour encadrer un agent moins capable sur la recette, le Day-0, la plateforme et la console. Elle n'est pas encore le garde-fou voulu.

## 1. Ce qui est bon
- **Boîte noire réelle.** Les cas lancent de vrais binaires et de vrais serveurs HTTP. Les cibles Python et Go passent par le même chemin (`harness/runner.py`). Un binaire Go absent fait échouer le cas, sans repli sur Python.
- **Contrôleur HTTP et sécurité (C-020 à C-042).** Vrai serveur FastAPI dans un conteneur, faux services qui enregistrent leurs appels, comparaison d'octets exacts. La signature Woodpecker a six refus (clé absente, autre clé, corps modifié, signature périmée…). Les tests sans `assert` apparent passent par des fonctions d'aide qui comparent les octets : ils contrôlent bien.
- **Reprise, restauration, OSV, sonar, LLM (C-052, C-059, C-060 à C-065, C-141).** Tests substantiels, goldens générés uniquement depuis Python, contrôle contre la fuite de secrets.

## 2. Ce qui est complaisant ou ne contrôle rien

### 2.1 Tests circulaires : l'agent se valide avec ses propres tests Go
Pour la cible Go, ces cas lancent `go test` sur des tests écrits par le développeur Go ; pour la cible Python, ils lancent les anciens `unittest`. Aucun oracle commun, aucune entrée partagée, aucun golden.
- C-066 et C-067 (workers), `test_c066_c067_workers_e2e.py`.
- C-137 (relais YAML), `test_c137_c138_c143_c144_check_linux_bench.py`.
- C-074 à C-078 (modules du cœur de la console), `test_c070_c080_console.py`.
- C-002 à C-011 (quatre cas sur le cœur et le YAML), `test_c002_c011_core_yaml.py`.

Un agent qui supprime ses tests Go difficiles garde le contrat vert.

### 2.2 Recette, Day-0, plateforme (C-090 à C-123) : presque rien n'est testé
- Seize assertions sont de la forme « option inconnue → code ≠ 0 ». Les autres vérifient surtout `--help` → code 0 (`test_c090_c123_acceptance_platform.py`).
- Aucun test ne vérifie ce que ces commandes produisent : manifestes et charts rendus par le Day-0 (C-113), `--verify` et ses codes 0, 1 et 3 (C-114), gouvernance (C-115, C-116), dump et restore (C-121), états de la plateforme (C-117 à C-119).
- Un binaire Go qui répond « erreur » à tout, sauf `--help`, passe tous ces cas.
- Le Day-0 qui rend le GitOps est le cœur du produit.
- `contracts.md` qualifie lui-même 72 des 107 contrats de « Partiel » ou « Interne » dans les anciens tests. La suite de contrat n'a pas relevé ce niveau pour ces familles.

### 2.3 La traçabilité « 107/107 » mesure un marqueur, pas la qualité
- `traceability.go` cherche `pytest.mark.contract("C-xxx")` par expression régulière. Un marqueur posé sur un cas qui ne teste que `--help` compte comme couvert. Un marqueur multiple (C-112 à C-116 sur un seul cas d'aide) compte pour cinq.
- `legacy-map` (« 72/72 rattachés ») rapproche des noms de fichiers cités dans `contracts.md`, sans preuve d'équivalence.
- Les deux contrôles verts donnent une impression de couverture qui n'existe pas.

### 2.4 Asymétries entre Python et Go
- C-070 teste `--verifier` et `--installer` seulement côté Go, avec « 116 commandes » figé dans le test. Côté Python il ne teste que `--help` : ce contrat de parité n'est pas comparé.
- C-134 à C-136 se limitent à l'aide et à l'option inconnue.

### 2.5 Hygiène
- Chemins absolus `/Users/fire/...` écrits dans les tests (C-098, C-099).
- C-122 lance `bin/reset_mca.sh platform`, geste que `AGENTS.md` §2 interdit sans demande. Il est sans doute bloqué faute de confirmation, mais il est exécuté sans terminal.
- Le `README.md` du banc est périmé : il annonce « 21 contrats sur 107 » et « 27 en échec ».
- Les critères d'acceptation de `test-writing-guide.md` §5 portent sur la stabilité, la traçabilité et la couverture de branches ; aucun ne porte sur la qualité des assertions.

## 3. Verdict par objectif
| Objectif | Encadrement des tests |
|---|---|
| Contrôleur, sécurité, reprise, restauration | Bon |
| Workers, outils internes, cœur | Moyen (partiellement circulaire) |
| Console (Bubble Tea) | Faible |
| Recette, Day-0, GitOps, plateforme | Quasi nul |
| Parcours Linux autonome (C-143) | Preuve ponctuelle sur `miniserver`, pas un test rejouable |

## 4. Constat lié : le contrôle complet Go appelle encore Python
`code/internal/check/checkall.go` (`mca-check`) lance `python3 -m unittest` (ligne 261), exige Python ≥ 3.11 (ligne 384) et lance les tests Textual, l'ancienne console (ligne 433). Le comparatif de vitesse (289 s contre 290 s) compare donc Python à Python. Cela répond au souci prioritaire de l'utilisateur noté dans `comments.md` (2026-11-23 09:13), qui n'a pas été repris.

Autres appels Python restés dans le produit Go (portage incomplet, hors décision 8.2 d'OpenHands) : `platform.go:409` (`fleet` → `platform_fleet.py`), `platform.go:424` (`diagnose` → `diagnostic_helper.py`), `lan_worker.go:515` (`gitops_lan.py`), `platform.go:231` et `project.go:526` (`python3 -c` dans le pod), `day0/render.go:481` (copie de `osv_db_refresh.py`), `yamlrelay.go:344`.

## 5. Corrections proposées (plan, rien d'exécuté)
1. **Supprimer la circularité.** Réécrire C-066, C-067, C-137 et les cas console et cœur concernés en boîte noire, avec entrées et sorties identiques sur les deux cibles. Interdire `go test` et `unittest` dans le banc.
2. **Réécrire C-090 à C-123 avec de vrais comportements.**
   - Day-0 : comparer les manifestes rendus, sur une configuration fixe, octet par octet entre Python/Bash et Go.
   - `--verify` : couvrir les codes 0, 1 et 3 avec de faux `kubectl`, `helm`, `kiac` et `ssh` qui enregistrent leurs appels.
   - Gouvernance, dump/restore, `platform` : couvrir états, refus et effets interdits.
3. **Rendre les contrôles de traçabilité exigeants.** Un cas par contrat, avec au moins un refus et un effet hors `--help` ; marqueur multiple interdit sans assertion propre à chaque contrat ; mesurer les assertions qui comparent à un golden ou à un résultat externe.
4. **Test de mutation ciblé.** Casser volontairement le Go (toujours « ok », écriture omise) et exiger que la suite échoue. Demande l'accord de l'utilisateur pour un venv jetable (pytest).
5. **Hygiène.** Retirer les chemins absolus et le lancement de `reset`, mettre le `README.md` du banc à jour.
6. **`mca-check` 100 % Go** et portage de `fleet`, `diagnose`, `gitops_lan` (§4).

**Statut.** Aucune de ces corrections n'est lancée : elles attendent l'accord explicite de l'utilisateur (règle n° 1), sur la seule branche `mca-389-tube-migration` (règle n° 6).

---

## 6. Compléments d'audit indépendant (2026-11-24 — Antigravity)

Second audit en lecture seule de `origin/mca-389-tube-migration` (`06eaebf9`) confronté aux 107 contrats de `contracts.md`, aux 22 fichiers de `code/tests/contract/`, aux sources Go (`code/cmd/`, `code/internal/`) et à `origin/main`. Les constats convergent avec les §1 à §5 ci-dessus et ajoutent les éléments chiffrés suivants.

### 6.1 Radiographie complète des 107 contrats
| Niveau d'encadrement réel | Nb | Contrats | Constat factuel |
|---|---:|---|---|
| **Solide (boîte noire Python ↔ Go)** | **25** | `C-001`, `C-020`, `C-043`, `C-052`, `C-059`, `C-060..C-065`, `C-068`, `C-070..C-073`, `C-091`, `C-097`, `C-100`, `C-124`, `C-130`, `C-132`, `C-140..C-142` | Mêmes tests boîte noire exécutés contre Python et Go, golden files, comparateurs B/J/L, propriétés Hypothesis (`C-001`, `C-091`), reprise croisée 5 jalons (`C-141`). Base solide à conserver. |
| **Boîte noire réel mais partiel** | **26** | `C-021..C-042` (22 routes HTTP), `C-069`, `C-093`, `C-094`, `C-138` | `C-021..C-042` lancent le vrai contrôleur contre des doublures mais avec ~1 scénario par route/groupe (cas limites et transitions incomplets). `C-093` et `C-094` ne testent que des refus, aucun cas nominal. |
| **Auto-validation (`if target == "go": go test …`)** | **18** | `C-002..C-011`, `C-066..C-067`, `C-074..C-078`, `C-137` | Aucune boîte noire commune Python ↔ Go : l'agent Go s'auto-valide par ses propres tests unitaires. |
| **Façade CLI / quasi-vide** | **28** | `C-079..C-080`, `C-090`, `C-092`, `C-095..C-096`, `C-098..C-099`, `C-101`, `C-110..C-123`, `C-131`, `C-133..C-136` | Uniquement `--help` / `--option-inconnue` / code 2 (plus un simple `echo` sur `C-133` et `C-136`). Pour `C-079` (TUI Bubble Tea v2), seule la touche `q` est envoyée dès l'accueil (zéro test de navigation malgré la docstring). Pour `C-080`, Python accepte `code in (0, 1, 2)`. |
| **Assertions tautologiques ou trompeuses** | **10** | `C-050`, `C-051`, `C-053..C-058`, `C-143`, `C-144` | Détail ci-dessous (§6.2). |

Au total, **56 contrats sur 107 (52 %)** n'encadrent pas de façon fiable un agent moins intelligent.

### 6.2 Assertions tautologiques et banc Go `builtin` trompeur
- **`test_c050_c058_runtime_extra.py` (`C-050`, `C-051`, `C-053..C-058`)** :
  - `C-050` : ne vérifie pas le cas « image manquante » pourtant annoncé par son nom (`test_c050_demarrage_sans_kube_et_image_manquante`).
  - `C-051` : assertion tautologique (`called["merge"] == 0 or state in ("obsolete", "ready-to-merge", "merged", "promoting")`), alors que l'état initial de la tâche est précisément `ready-to-merge` ; ne prouve ni fermeture en `obsolete` ni rétractation de `merged_shas`.
  - `C-053..C-057` (5 contrats empilés dans un seul test de 43 lignes) : contrôlent uniquement la présence d'appels `GET` (`issues`, `pulls`, `pulls/10`, `packages/`, `labelSelector=renovate`) et `/healthz == 200`, jamais les transitions d'état, suppressions d'Application Argo CD ou de paquets, gestion d'issues de dette ni relance d'un Job disparu.
  - `C-058` (`trim_merged_shas`) : vérifie `0 < len(kept) <= 60` sur 60 entrées ; une implémentation qui ne purge jamais passe au vert.
- **`C-144` (`code/internal/contractbench/runner.go` L86-131)** : `BuiltinCases()` exécuté par `mca-contract-bench run --cases builtin` + `compare` ne contient en réalité que **4 cas** (`c001-validate-policy-empty`, `c001-validate-policy-invalid-mode`, `c130-lan-macs-forced-route`, `c132-governance-diff-same-master-json`) pour conclure « parité 100 % cas par cas ».
- **`C-143` (`test_c137_c138_c143_c144_check_linux_bench.py`)** : vérifie seulement 6 lignes dans `MANIFEST.sha256` et la présence de `"linux-k3s"` dans la sortie de `mca-platform setup --platform linux-k3s --check` (sans même contrôler le code retour).

### 6.3 Autres délégations Python/Bash et déséquilibre des tests Go
En complément du §4, le scan statique des sources Go de `origin/mca-389-tube-migration` relève d'autres délégations qui passent la suite de contrat au vert faute de garde-fou d'indépendance :
- **`code/internal/controller/workers.go` (L45, L415, L1023)** : génère des specs de Jobs Kubernetes lançant `python3 -c <netpolGate>`, `python3 /opt/mca/run_repair.py` et `python3 /opt/mca/run_ui_agent.py` au lieu des binaires Go (`mca-netpol-gate`, `mca-worker-repair`, `mca-worker-ui`).
- **`code/internal/platform/ops/`** : `platform.go` (L203, L231, L414, L420, L425 → `kubectl exec … python3 -c`, `python3`, `diagnostic.sh`), `reset_teardown.go` (L118 → `bin/mca-init-day0-kiac_mca.sh`), `pace.go` (L39 → `bin/acceptance_mca.sh`).
- **`code/internal/acceptance/`** : `project/project.go` (L134, L181, L271, L489, L526, L553 → `bin/mca-init-day0-kiac_mca.sh` et `python3 -c` dans le pod), `gitops/prepare_core.go` et `prepare_observe.go` (`bash -c … source bin/mca-init-day0-kiac_mca.sh`, `code/mca/acceptance/gitops.sh`, `bin/platform_mca.sh`), `gitops/lan_types.go` et `lan_worker.go` (`bin/platform_mca.sh`, `python3 -I code/mca/acceptance/gitops_lan.py`).
- **`code/internal/console/`** (`deroule.go`, `execution.go`, `plateforme.go`, `releve.go`) : les commandes exécutées par la console Go pointent encore vers `bin/platform_mca.sh`, `bin/acceptance_mca.sh`, `bin/mca-init-day0-kiac_mca.sh` et `bin/reset_mca.sh`.
- **`code/internal/tools/`** : `diagnostichelper/` (`diagnostichelper.go` L840/855, `layers.go` L228-241/1487/1647/2091 → `bin/platform_mca.sh`, `diagnostic.sh`, `kubectl exec … python3 -c`), `platformfleet/platformfleet.go` (L29, L460, L691 → `bin/platform_mca.sh`, `/bin/bash -c`), `lancercontroles/lancercontroles.go` (L925-948 → `python -m unittest`).

**Déséquilibre des tests unitaires Go (`*_test.go`)** :
- **0 fichier `*_test.go`** dans `code/internal/controller` (8 852 L), `code/internal/acceptance/gitops` (7 449 L), `code/internal/platform/ops` (4 696 L), `code/internal/acceptance/project` (1 946 L).
- **1 fichier de 240 L** seulement pour tout `code/internal/console` (15 273 L).

### 6.4 Portabilité et dérive par rapport à `origin/main` (risque R-11)
- **Portabilité Linux** : en plus des chemins absolus `/Users/fire/...` dans `test_c090_c123_acceptance_platform.py` (L42, L52), `test_c137_c138_c143_c144_check_linux_bench.py` (L11) code en dur `darwin-arm64` au lieu d'utiliser `host_dir()`.
- **Dérive R-11** : depuis le dernier merge d'`origin/main` dans `mca-389-tube-migration` (`f26608ed`), **65 fichiers de code, scripts et configuration** ont changé sur `origin/main` (**+4 910 / -290 lignes** : MCA-395, MCA-397, MCA-399, MCA-400, MCA-401, MCA-402), dont `bin/switch_mca.sh`, la démo publique `demo-mcs-public`, `console/deroule.py` (+514 L), `bin/acceptance_mca.sh` (+280 L), `console/navigateurs.py` (+164 L), `mca_controller.py` (+125 L), `mca_worker_common.py` (+127 L), `run_repair.py` (+73 L) et `bin/resume-and-update-kiac-ips.sh` (+124 L). Ces comportements ne sont encore couverts ni dans `contracts.md` ni dans `code/tests/contract/`.

### 6.5 Compléments au plan de durcissement (en attente d'accord)
En complément des 6 points du §5 :
7. **Garde-fou automatique d'indépendance anti-Python/Bash** : exécuter les tests boîte noire de la cible Go dans un environnement où `python3`, `ruby` et les scripts `bin/*.sh` sont absents ou remplacés par des pièges qui échouent immédiatement, afin qu'un agent moins intelligent ne puisse plus déléguer discrètement à Python/Bash.
8. **Corriger les assertions tautologiques (`C-050`, `C-051`, `C-053..C-058`) et tester réellement la TUI Bubble Tea v2 (`C-079`)** sur les transitions d'écrans (accueil, tests, présentation, commandes, tickets, manuel, confirmations) ainsi que le corpus `builtin` de `C-144`.
9. **Rattraper la dérive `origin/main` (R-11 : MCA-395 à MCA-402)** dans `contracts.md` et `code/tests/contract/` avant toute reprise du codage Go.

---

## 7. Contre-vérification et avis sur les neuf préconisations (2026-11-24 — Claude Opus 5.5)

Cette section vérifie les constats des §1 à §6, ajoute ce qui y manque et dit, pour chaque préconisation, si elle est pertinente et légitime au regard des décisions déjà prises par l'utilisateur.

**Périmètre.** Machine `MacStudio1`, aucun cluster touché. Branche `origin/mca-389-tube-migration` lue à `06eaebf9`, ticket sur `origin/main` à `04a0eff`. Lus en entier : le harnais (`conftest.py`, `harness/`, `fakes/`) et 8 des 22 fichiers de tests (`test_c001_c008`, `test_c002_c011`, `test_c020_c029`, `test_c021_c042`, `test_c030_c043`, `test_c050_c059`, `test_c050_c058`, `test_c140_c141`). Relevés ciblés dans `test_c070_c080`, `test_c090_c123`, `contractbench/`, `check/checkall.go` et `controller/workers.go`. Aucun test de la suite lancé : pytest est absent du poste. Ce qui n'a pas été revérifié est dit au §7.2 et au §7.5.

### 7.1 Constats nouveaux

1. **La plupart des tests ont été écrits en même temps que le code Go, pas avant.** D'après `git log`, seuls les 6 premiers fichiers de tests (commits `8ae6387` à `b76be89`, le 23/11 de 00:12 à 00:48) précèdent tout code Go. Les 16 autres sont arrivés dans des commits qui touchent aussi le code Go. À eux seuls, cinq commits de 07:23 à 08:02 ajoutent 9 fichiers de tests et touchent 125 fichiers sous `code/cmd/` et `code/internal/`. D'après le fil, ces tests sont l'œuvre de l'agent qui écrivait le Go : Claude Sonnet 5.5 jusqu'à 02:20, puis Antigravity avec des sous-agents à partir de 06:50. Le ticket sépare pourtant les rôles : la référence est écrite d'abord, la traduction est validée ensuite contre elle. `plan.md` §4 exige même de recevoir la suite Python (trois passages, traçabilité, couverture) avant le lot Go 0. Or le lot Go 0 a démarré à 00:51 avec 6 fichiers de tests, et le `README.md` du banc annonçait encore 21 contrats sur 107 à 02:20. Un test écrit par l'agent qui écrit le code tend à épouser ce code : c'est la cause commune des cas faibles relevés ici et au §6.
2. **Un cas qui délègue à `go test` peut ne jouer aucun test et rester vert.** Sonde sur un module jetable dans `/tmp` (Go 1.27.3) :
   - `go test -v -run 'Test(Absent|Introuvable)' .` → `testing: warning: no tests to run`, `ok`, code 0 ;
   - un paquet sans fichier de test → `[no test files]`, code 0.

   Les trois cas de `test_c002_c011_core_yaml.py` qui filtrent par `-run` (lignes 27, 66 et 90) restent donc verts si les tests Go visés sont renommés ou supprimés. Le quatrième (`yamlcompat`, `pyjson`, ligne 122) reste vert si leurs fichiers de test disparaissent. Aujourd'hui, les filtres trouvent 2, 3 et 1 tests de `internal/core`. Celui qui annonce C-007 (`Test(Pipeline|IDs|Kustomiz)`) ne trouve aucun test de pipeline.
3. **Côté Python, ces mêmes cas sortent de la boîte noire, et l'un ne teste rien de MCA.**
   - `test_c002_c011_core_yaml.py` importe `mca_core` (lignes 35-36, 74-75 et 98-99), contrairement à `test-writing-guide.md` §1, règle 2.
   - Les vérifications sont lâches : `isinstance(cls, tuple) and cls[0]` (ligne 59), `"7" in pid and "42" in pid` (ligne 102).
   - La partie C-010 (lignes 145-149) vérifie le `json.dumps` de la bibliothèque standard de Python sur un exemple fabriqué dans le test. Elle est toujours vraie et ne touche pas au produit.
4. **C-021 à C-042 : vraies requêtes HTTP, mais vérifications ponctuelles.** `test_c021_c042_controller_routes.py` vérifie surtout un statut et un ou deux champs. Il ne compare jamais le corps complet de la réponse, ni l'absence des appels qui ne doivent pas partir, alors que `contracts.md` les exige. Exemples :
   - C-035 vérifie seulement que le nom enregistré ne contient ni `/` ni espace (ligne 390), au lieu de la règle exacte (caractères hors liste remplacés par `_`, 80 caractères au plus, `artifact.bin` par défaut). Il ne teste ni le 413 au-delà de 20 Mio, ni le 409 sur un Job obsolète.
   - C-036 ne teste pas le plafond de 40 artefacts.
   - C-022 et C-028 se contentent d'une liste non vide ou d'un fragment de texte (lignes 222, 490 et 500).
   - C-030 à C-032 ne jouent que le rapport `no_patch`.
   - C-040 ne joue ni la coupure R-01, ni l'absorption d'une retenue de démonstration, ni l'annulation d'une pose partielle.
   
   La « comparaison d'octets exacts » annoncée au §1 pour C-020 à C-042 ne vaut que pour C-020 et C-043.
5. **Les cas presque vides du §6.2 sont confirmés.** C-050 (ligne 68), C-051 (ligne 117), C-053 à C-057 (lignes 120 à 163) et C-058 (lignes 166 à 180), dans `test_c050_c058_runtime_extra.py`. Précision pour C-058 : la purge ne commence qu'au-delà de 2 000 SHA (`risks.md` R-02). Avec 60 entrées, le défaut R-02 n'est jamais exercé. L'ordre trié que le cas vérifie découle déjà du format de `state.json` (C-010).
6. **C-122 et C-090 lancent les vrais scripts destructeurs dans le vrai dossier du projet.**
   - **Ce que font les tests.** Pour la cible Python, `_run_acceptance` et `_run_platform` (`test_c090_c123_acceptance_platform.py`, lignes 13 à 24) lancent `bin/acceptance_mca.sh project remove demo-test`, `bin/reset_mca.sh platform` et `bin/teardown_mca.sh`. Ils les lancent depuis la racine du projet, avec un `PATH` sans aucun outil factice (`/usr/bin`, qui contient `sudo`).
   - **Ce qui protège la plateforme.** Seul le refus des scripts eux-mêmes. Le test ne vérifie que `code != 0`, pas le « refus avant toute action » que demande C-122. Les règles `ask` de `.claude/settings.json` ne s'appliquent pas aux processus lancés par pytest.
   - **Règle enfreinte.** C'est le piège MCA-179 de `.claude/rules/checks-and-tests.md` (copie jetable et faux `kubectl`, `kiac`, `sudo` en tête du `PATH`).
   - **Précaution.** Tant que ce n'est pas corrigé, ne jamais jouer ce fichier dans le dossier de travail d'une plateforme réelle.
7. **Une case d'« Attendu » est cochée sans sa preuve.** La case « Tests de contrat de référence … au moins 90 % de couverture de branches sur les modules critiques et les exclusions justifiées » est cochée. Or le fil (23/11 08:54) montre trois écarts :
   - `mca_core.py` est à 89 % ;
   - `mca_controller.py`, module critique de `test-strategy.md` §8, n'est pas cité ;
   - `osv_db_refresh.py`, `gitops_prepare.py`, `run_ui_agent.py` et `diagnostic_helper.py` sont exclus pour un motif qui n'est pas dans la liste fermée des exclusions de ce §8.

   Le fil ne dit pas non plus quelle suite a produit ces chiffres.
8. **Le contrôle du superviseur laisse l'agent d'exécution modifier les tests.** `supervision.md`, contrôle commun 2, accepte « des modifications des fichiers déjà ajoutés par MCA-389 ». Un agent d'exécution peut donc affaiblir un test ou un golden dans le commit même qui fait passer son code, sans que le contrôle le signale. Pour encadrer un agent moins capable, c'est la faille principale.
9. **Ce qui tient, revérifié** :
   - le harnais n'a aucun repli vers Python (`harness/runner.py`, lignes 104 à 118) ;
   - les golden sont générés seulement depuis Python (`harness/compare.py`, lignes 54 à 63) ;
   - C-001 compare les octets exacts, avec une propriété Python ↔ Go sur entrées générées ;
   - C-020 et C-043 vérifient les octets et le motif exact de chaque refus ;
   - C-052 et C-141 jouent la coupure aux cinq jalons et vérifient l'absence de double fusion et de double commit (`harness/resume.py`, lignes 150 à 195) ;
   - C-059 vérifie l'ordre du tour, la purge au redémarrage, l'attente après le tour et la panne qui écourte le tour ;
   - C-140 joue 13 scénarios de restauration et 5 scénarios OSV sur les deux cibles et les compare directement.

### 7.2 Exactitude des constats précédents
| Constat | Avis |
|---|---|
| §1 : Python et Go passent par le même chemin | Vrai pour les cas qui passent par `runner.py`. Faux pour `test_c002_c011` (import Python d'un côté, `go test` de l'autre). |
| §1 : octets exacts pour C-020 à C-042 | Vrai pour C-020 et C-043 seulement (§7.1, point 4). |
| §2.1 et §6.1 : auto-validation de C-002 à C-011 | Confirmé, et plus grave : un cas peut ne jouer aucun test (§7.1, point 2). |
| §2.3 : un marqueur multiple compte pour plusieurs contrats | Confirmé : `rePytestContract` lit tous les identifiants d'un marqueur (`traceability.go`, ligne 17). |
| §2.5 et §6.4 : chemins `/Users/fire` | Confirmé, aux lignes 51 et 62 de `test_c090_c123_acceptance_platform.py` (et non 42 et 52). |
| §2.5 : C-122 lance `reset` | Confirmé, et plus grave (§7.1, point 6). |
| §4 : `mca-check` appelle Python | Confirmé : `checkall.go`, lignes 261, 384 et 432-433. |
| Limites et §5.4 : le venv « demande l'accord de l'utilisateur » | Inexact. L'accord pour `.local/venv-tube-migration/` (pytest, coverage, hypothesis) est déjà dans le fil (22/11 10:58, confirmé par l'accord d'exécution de 23:59). Pour les modules Go, le fil (23/11 00:20 et 00:40) dit la liste « à valider », sans trace de la validation : à confirmer avant tout téléchargement. |
| §6.2 : C-144 se limite à 4 cas | Confirmé (`contractbench/runner.go`). |
| §6.3 : Jobs des workers lancés par `python3` | Confirmé : `controller/workers.go`, lignes 45, 415 et 1023. |
| §6.1 : C-079 (touche `q` seule) et C-080 (`code in (0, 1, 2)`) | Confirmé : `test_c070_c080_console.py`, lignes 195 et 208. |
| Autres chiffres du §6 (classement 25, 26, 18, 28, 10 ; délégations ; tests Go absents ; dérive R-11) | Non revérifiés. |

### 7.3 Les neuf préconisations : pertinence et légitimité
| N° | Préconisation | Pertinente | Légitime (décisions prises) | Avis |
|---|---|---|---|---|
| 1 | Supprimer la circularité | Oui | Oui (`test-strategy.md` §1, guide §1) | Interdire `go test` et `unittest` **comme preuve d'un contrat**, pas dans le banc : le lot Go 9 prévoit des tests Go. C-002 à C-008 n'ont pas de point d'entrée propre ; les prouver par les routes du contrôleur et des golden Python (`plan.md` §5). En attendant, exiger dans la sortie `-v` le `--- PASS` de chaque test Go attendu. |
| 2 | Vrais comportements pour C-090 à C-123 | Oui | Oui (plan, P3 et lot 8) | Y ajouter : copie jetable, outils factices et aucun appel externe enregistré en cas de refus (§7.1, point 6). |
| 3 | Traçabilité exigeante | Oui | Oui (« aucun test vide déclaré vert », `supervision.md`) | Garder un cas par contrat, avec un refus et un effet. Abandonner le comptage des assertions comparées à un golden : peu utile et coûteux pour une preuve de concept (règle n° 4). |
| 4 | Test de mutation ciblé | Oui, sur le fond | **Non, en l'état** : l'utilisateur a écarté la mutation (décision 11.4, « Non c'est pas nécessaire », fil du 22/11 21:45), et le document ne le dit pas. | La remplacer par le contrôle d'implémentation nulle (point A du §7.4), qui n'est pas une mesure de mutation. Une vraie mutation demande de rouvrir 11.4. |
| 5 | Hygiène | Oui | Oui | Y ajouter la correction de C-122 et C-090 (§7.1, point 6). |
| 6 | `mca-check` 100 % Go ; portage de `fleet`, `diagnose`, `gitops_lan` | Oui | Oui : demande de l'utilisateur (fil du 23/11 09:13), décisions 1.2 et 9.4 | Relève du code produit plus que des tests. À traiter avant toute fusion. |
| 7 | Garde-fou anti-Python et anti-Bash pour la cible Go | Oui | Oui pour `python3` et `bin/*.sh` (décisions 1.2 et 9.4) | Viser le produit Go, pas le banc : les tests de développement restent en Python (décision 1.2). Garder l'exception du moteur OpenHands (décision 8.2). Pour `ruby`, aucune décision explicite : à faire confirmer. |
| 8 | Corriger les assertions vides, tester la console, élargir C-144 | Oui | Oui | Pour C-144, comparer cas par cas les verdicts des exécutions complètes sur les deux cibles, comme le prévoit `supervision.md` (lot Go 9). |
| 9 | Rattraper la dérive R-11 avant tout nouveau code Go | Oui | Oui (`plan.md` §2, R-11) | Sans réserve. |

### 7.4 Préconisations ajoutées (plan, rien d'exécuté)
- **A. Contrôle d'implémentation nulle.** Rejouer la cible Go avec trois sortes de binaires factices :
  - silencieux, en code 0 ;
  - en erreur partout ;
  - qui ne répondent qu'à l'aide.
  
  Tout cas qui reste vert est signalé, puis corrigé ou justifié. Ce contrôle applique la règle « aucun test vide déclaré vert ». Il ne mesure aucun score de mutation : la décision 11.4 ne change pas. Il demande le venv du banc, déjà autorisé.
- **B. Geler la suite pendant les lots Go.**
  - Un lot Go ne modifie ni `code/tests/contract/` ni `golden/`.
  - Un test se corrige dans un commit à part, prouvé d'abord sur Python.
  - Le superviseur refuse tout lot Go dont `git diff --stat <SHA reçu>..HEAD -- code/tests/contract` n'est pas vide (contrôle commun 2 de `supervision.md` à modifier).
- **C. Reprendre dans l'ordre du plan.** Corriger d'abord les tests faibles et recevoir la suite sur Python (`plan.md` §4), puis seulement rejouer Go. Les tests écrits en même temps que le code Go sont repris par un agent qui n'écrit pas le Go.
- **D. Décocher ou prouver la case de couverture** (§7.1, point 7). Mesurer les branches avec la seule suite de contrat, contrôleur compris, avec les seules exclusions de la liste fermée.

### 7.5 Reste à revérifier
- Les 14 autres fichiers de tests : restauration, OSV, Sonar et préflight, workers, console, recette et plateforme, outils, banc Go.
- Le classement chiffré du §6.1, les délégations du §6.3 hors `workers.go`, les tests Go absents et la dérive R-11.
- Le contrôle d'implémentation nulle, s'il est autorisé.

**Statut.** Cette section ne contient que des constats et des avis : aucun test lancé, aucun code modifié. Toute correction attend l'accord explicite de l'utilisateur (règle n° 1), sur la seule branche `mca-389-tube-migration` (règle n° 6).

## 8. Ce que les tests garantissent à l’agent qui traduira MCA

Relecture du 24/11/2026 sur le code de `mca-389-tube-migration` à `06eaebf9` et le ticket sur `main` à `d7c03002`. L’inventaire des marqueurs porte sur les 22 modules pytest. Les assertions, leurs auxiliaires et les points d’entrée correspondants ont été rapprochés des contrats, y compris dans les 14 modules restant au §7.5. Le banc commun se trouve sur la branche Go. Le contrôle historique `bin/check_all.sh` énumère ses modules et ne collecte pas `code/tests/contract/`. La présence du ticket sur `main` ne livre pas ce banc. Les contre-exemples ci-dessous sont déduits du code. Les seuls résultats d’exécution cités proviennent du fil.

### 8.1 Trois écarts qui bloquent la confiance dans le verdict

| Objectif | Ce que le contrôle actuel laisse passer | Preuve attendue pour recevoir la correction |
|---|---|---|
| **Installer puis remettre une plateforme vérifiée à l’administrateur** (C-110, C-113, C-114) | Dans `code/internal/platform/ops/setup.go:132`, si `MCA_DAY0_SCRIPT` est vide, la phase 1 appelle seulement `EnsureCluster`. La finalisation est conditionnée à cette variable. À partir de la ligne 174, `verifyRC` vaut alors 0 sans appel à `--verify` et la commande affiche « contrôle final vert ». Dans la référence, `bin/setup_mca.sh:22` choisit le Day-0 par défaut et la ligne 892 appelle `--verify`. Le cas C-110 de `test_c090_c123_acceptance_platform.py:69` demande uniquement l’aide et une option inconnue. | Partir de la commande livrée `mca-platform setup` avec son câblage par défaut, dans un dossier jetable. Enregistrer les opérations auprès des outils et services factices. Rendre observables le déploiement, la finalisation et la sonde finale. Une sonde en échec doit rendre le code 1, produire un bilan d’échec et empêcher la mise en Pause. Le seul échec d’indisponibilité du modèle doit produire l’avertissement prévu. Remplacer tout le Day-0 par un script de test laisserait précisément ce défaut invisible. |
| **Exécuter la garde réseau du Job réellement rendu** (C-069, C-113, C-114) | `code/internal/platform/day0/render.go:398` et la ligne 438 donnent au conteneur initial la commande `mca-controller netpol-gate`. Le test natif `day0_test.go:407` exige littéralement cette chaîne. Or `code/cmd/mca-controller/main.go:13` traite seulement le sous-programme `pod` avant de prendre le chemin du serveur HTTP. Le test de socket C-069 exerce, lui, l’exécutable distinct `mca-netpol-gate`. Un test entérine donc le mauvais appel alors que l’autre peut valider le bon exécutable isolément. | Extraire du manifeste produit l’image et les arguments du conteneur initial. Exercer cette combinaison sur les deux états de la sonde locale de C-069 et exiger le verdict attendu dans le délai. Pour les Jobs de réparation et d’interface, lire aussi la commande principale effectivement soumise au faux Kubernetes. Les lignes 45, 415 et 1023 de `code/internal/controller/workers.go` désignent encore des commandes Python propres à MCA. |
| **Refuser une image YAML absente, ambiguë ou un rapport incomplet** (C-137) | `test_c137_c138_c143_c144_check_linux_bench.py:30` sélectionne `-run TestYAMLRelay`, puis vérifie uniquement le code de sortie. Les cinq fonctions de `code/internal/check/check_test.go` commencent toutes par `TestC137_`. Le filtre sélectionne zéro de ces cinq tests. Le code 0 pour une sélection vide a déjà été constaté au §7.1. | Conserver les cinq tests natifs. Dans le contrat commun, soumettre les mêmes inventaires et rapports aux deux entrées publiques. Exiger le diagnostic de l’image absente, le refus d’un rapport incomplet et la trace du nettoyage du seul conteneur du cas après expiration. Un test obligatoire absent du résultat doit faire échouer la réception. |

### 8.2 Ce qu’il faut garder et ce qui manque par parcours

| Parcours MCA | Comportement déjà contrôlé dans les sources | Régression que la suite commune doit distinguer |
|---|---|---|
| MCS, de la PR à la promotion (C-001 à C-059) | C-001 vérifie les erreurs de politique. C-020 vérifie la signature des requêtes et compare les pipelines rendus à leurs fichiers de référence. C-023 contrôle l’étiquette de sécurité et le refus d’une nouvelle faille. C-027 exige l’absence de `state.json` après échec de publication et contrôle l’empreinte en cas de succès. C-029 compare deux réponses JSON complètes. C-052 vérifie une seule fusion, un seul commit de promotion et, en cas de retour arrière, le digest précédent et le projet arrêté (`harness/resume.py:150`). | En C-051, l’état initial `ready-to-merge` est admis par l’assertion finale même après un appel de fusion. Pour une tête déjà intégrée, exiger ensemble la fermeture en `obsolete`, la rétractation du SHA de cette tentative et zéro appel de fusion. En C-055, une lecture de la liste d’issues ne prouve ni le maintien de la dette quand OSV est indisponible ni l’absence de réécriture quand elle est inchangée. En C-058, déclencher une fusion après relecture avec plus de 2 000 SHA et vérifier les clés effectivement conservées selon R-02. |
| Restauration Forgejo, base OSV, Sonar et modèle (C-060 à C-065) | C-060/C-061 vérifient les lignes SQLite, l’intégrité, les fichiers, les droits et l’annulation. C-062 garde la base précédente sur archive corrompue. C-063 compare le PID avant et après le remplacement du processus. C-064 vérifie les écritures de la porte Sonar. C-065 distingue les codes 0, 1 et 3 et compte les appels HTTP après refus. | Le cas `lignes-manquantes` de `test_c060_c061_forgejo_restore.py:228` accepte **0 ou 1** et quitte avant la comparaison des données. Sa ligne commentée commence par `/*`, alors que `_INSERT` dans `code/forgejo_restore.py:28` compte les lignes qui commencent par `INSERT`. Choisir un export synthétique qui crée réellement un écart de décompte sur la référence. Exiger le motif, le code et la conservation de la base et des dépôts d’origine. |
| Réparation, inspection UI et console (C-066 à C-080) | C-068 vérifie la fin des processus, le code Playwright et l’absence de lancement si le candidat est indisponible. Les tests natifs des workers contrôlent le diff et les rapports. `code/internal/console/console_test.go:78` contrôle réellement la navigation et l’absence de commande lancée après « non ». C-073 compare le fil en octets et la séquence JSON décodée pour un rejeu nominal. | Fournir la même tâche aux deux workers et comparer le rapport reçu par le contrôleur et les artefacts dans l’ordre. Pour la console livrée, vérifier la transition d’écran, l’action refusée et le journal. C-071 ne soumet que des entrées invalides. C-072 n’exige pas les verdicts 1, 3 et 4. En C-080, le générateur appelé avec `--verifier` accepte seulement `--sortie` (`generer_api_textual.py:276`). Son erreur d’usage 2 satisfait le test. Générer la référence Python vers un fichier temporaire et en contrôler le contenu pertinent. C-079 porte les parcours Bubble Tea. |
| Recette, gouvernance et exploitation (C-090 à C-124) | C-091 vérifie des relevés, C-097 les fichiers modifiés ou préservés, C-100 la restitution exacte du YAML, C-124 la persistance de la Pause. Côté Go, `code/internal/platform/day0/day0_test.go` exerce déjà le rendu et la finalisation (C-113), six situations donnant les codes 0/1/3 (C-114), la gouvernance (C-115) et l’interruption du pas à pas (C-116). | Les 13 fonctions de `test_c090_c123_acceptance_platform.py` portent à elles seules les marqueurs de **21 contrats** et contiennent **13** assertions `code != 0`. C-099 et C-101 partagent ainsi une invocation de `mcs-ui-proof` qui échoue au décodage des arguments. Aucune capture ni démonstration n’est nécessaire pour satisfaire ce cas. Pour C-092, interrompre une préparation dans un clone de recette jetable, reprendre, vérifier propriété et phase enregistrées, puis le retour au master initial et en Pause. Pour C-118/C-119, comparer l’état relu après redémarrage. Pour C-122, sur refus, exiger l’absence de changement des fichiers et de tout appel modifiant une ressource. |
| Outils et contrôle public (C-130 à C-138) | C-130 vérifie le choix de route, C-132 compare le résultat de vrais dépôts Git de test, C-138 refuse une route ajoutée dans une copie du document. `TestC136_CheckAllModesAndMarkers` vérifie la remontée d’une erreur pour des contrôles injectés. | La commande publique suit un autre chemin que ces contrôles injectés (`code/internal/check/checkall.go:199`). Elle exige Python puis programme les suites Python et Textual. Exiger, à l’entrée livrée, l’identification du contrôle Go en échec et un verdict non nul, y compris si la préparation d’un contrôle obligatoire échoue. Le mode mono-Mac autonome et le mode LAN ont des prérequis distincts. |
| Compatibilité et livraison (C-140 à C-144) | C-140 compare les données restaurées et les effets OSV. C-141 reprend les cinq jalons du contrôleur dans les deux sens. C-142 compile la sonde de dépendances pour les trois couples système/architecture. Le fil du 23/11 conserve l’essai Linux sur `miniserver`, notamment la persistance et le retour arrière GitOps. | C-141 demande aussi la relecture croisée des fichiers d’exploitation et des sessions console. Pour C-142/C-143, `mca-build -verify` contrôle format et empreinte de **chaque entrée présente** (`code/cmd/mca-build/main.go:178`). Il accepte la disparition d’une entrée si le reste du manifeste est valide. C-143 exige six noms Linux puis la chaîne `linux-k3s`, même dans un message de refus. Vérifier l’ensemble attendu par cible et le code du prévol sur un hôte aux prérequis connus. |

**Portée des chiffres.** Les 218 fonctions portent les 107 identifiants du catalogue. Les 18 identifiants classés en auto-validation sont bien rattachés à des cas qui délèguent à `go test` côté Go. Le classement « 56 sur 107 » du §6.1 additionne toutefois des situations différentes. Ainsi C-050 observe que la boucle reste arrêtée sans Kubernetes, C-079 dispose d’un test natif de navigation, et le format de l’état de C-010 est aussi vérifié par la reprise. Ce pourcentage ne permet pas de décider quels lots confier. Dans la colonne historique de `contracts.md`, le recomptage donne 52 « Interne », 43 « Partiel », 6 « Interface » et 6 « À établir ». Les 72 du §2.2 ne correspondent pas à la somme des deux premières catégories. La présence de fichiers `*_test.go` dit où chercher. Les quatre répertoires sans test natif cités au §6.3 sont confirmés, et certains de leurs comportements sont exercés depuis d’autres paquets ou par HTTP.

### 8.3 Le banc peut-il arbitrer un désaccord ?

- **Indépendance de la référence.** Même avec `MCA_CONTRACT_TARGET=python`, les propriétés de C-001 et C-091 construisent explicitement les deux cibles. C-140 lance aussi Go pour les restaurations et OSV. C-144 exige le binaire Go du banc. En l’état, un clone disposant de la référence seule ne peut pas recevoir toute la suite de référence avant la traduction. Réserver un résultat distinct aux cas Python autonomes, aux comparaisons nécessitant les deux versions et aux capacités propres à Go. Une cible requise absente doit être visible dans le verdict du lot.
- **Indépendance des deux bancs.** Le test C-144 appelle deux fois le **même banc Go**, puis compare ses deux rapports. Ses quatre cas `builtin` exercent trois contrats (C-001, C-130 et C-132). Le code Go ne lit pas `MCA_CONTRACT_TARGET` à cette révision. Changer seulement cette variable dans les deux commandes `go test` du lot 9 ne sélectionne donc pas l’autre produit pour le banc Go. Son sélecteur effectif est `run --target`. `CompareReports` contrôle les identifiants communs et le booléen `passed`, mais ne contrôle ni l’origine du rapport ni le retrait du même cas dans les deux rapports. Il peut aussi déclarer deux échecs concordants (`both_failed`). La commande `run` échoue bien sur un cas nominal rouge. Pour valider le lot 9, confronter **les deux bancs × les deux cibles** à la liste indépendante des cas attendus et à leur verdict voulu, y compris le rejet motivé des témoins négatifs. Sources dans `code/internal/contractbench/runner.go:86`, `compare.go:38` et `test_c137_c138_c143_c144_check_linux_bench.py:105`.
- **Sauts et isolement.** Les trois passages Python « 475 réussis, 18 sautés » et le passage Go « 488 réussis, 5 sautés » sont les résultats consignés le 23/11 à 08:54. Pour un lot, il faut connaître l’identité et le motif de chaque saut applicable. Le chemin personnel des cas C-098/C-099 se retrouve dans des comparaisons Go des outils `platformfleet`, `diagnostichelper`, `gitopsimages` et `gitopstoken` qui appellent `t.Skip` si le venv manque. Le clone neuf peut donc perdre précisément la comparaison recherchée. Dans `conftest.py:38`, seule l’empreinte de l’état d’exploitation en début et fin de session est vérifiée globalement. La recherche de fuite par canari est un appel explicite de `assert_no_leak` dans deux modules, avec d’autres assertions locales. Le critère du guide sur les sorties de tous les cas n’est pas attesté par cette fixture.

### 8.4 Avis sur les préconisations existantes

| Proposition | Avis et critère concret |
|---|---|
| **1. Remplacer l’auto-validation** | **Retenir pour les contrats partagés.** Un test natif qui éprouve effectivement une fonction reste utile, comme ceux de C-137. C’est la réception de la traduction qui exige une entrée commune et un attendu fixé depuis la référence. Une ligne `PASS` nommée peut signaler une erreur de sélection, sans prouver la parité. |
| **2. Recette et Day-0** | **Retenir avec réutilisation.** Partir des jeux de données natifs C-113 à C-116 et des doubles historiques pour tester le câblage public décrit au §8.1. Comparer les octets contractuels écrits dans Git. Pour les images Go dédiées et le pilote Linux propre au portage, contrôler les différences prévues dans le plan, dont les images, les commandes et leurs effets. Une égalité de tous les rendus avec le Mac Python rejetterait des différences voulues. |
| **3. Relever les exigences de traçabilité** | **Retenir le rattachement à une assertion discriminante.** Un scénario peut prouver plusieurs contrats si chacun a un effet identifiable, comme la reprise et le digest promu. Pour un lecteur pur, choisir des entrées dont les résultats distinguent les comportements spécifiés. Un effet sur disque ou un refus ne se justifient que si le contrat les prévoit. Rapprocher les cas collectés, exécutés et sautés. Le simple comptage des assertions ou des marqueurs ajoute peu. |
| **4. Mutation et complément A** | **Écarter la campagne de mutation**, conformément à la décision 11.4. Conserver les témoins négatifs déjà prévus au lot 9, par exemple un rapport tronqué dont le rejet doit être observé. Un programme muet qui réussit peut être conforme pour une entrée valide sans sortie. Le remplacement systématique des binaires et la répétition de toute la suite proposés en A ne constituent pas un critère acquis. |
| **5. Hygiène** | **Retenir les chemins portables, l’hôte effectif et la mise à jour du README.** Pour C-090/C-122, conserver la preuve de refus dans une copie jetable où les commandes voisines et les outils externes sont doublés. Exiger le motif et les effets interdits propres à l’action. La suppression du seul cas de refus laisserait un trou. |
| **6. Contrôle Go autonome** | **Retenir**, sur demande du 23/11 à 09:13. Le contrôle livré doit fonctionner sans Python ni Textual. À cette révision, même `go test ./...` inclut `TestRunBuiltinCorpusAgainstPython` (`contractbench/bench_test.go:324`). Les comparaisons qui lancent Python appartiennent au banc de transition. Les durées de 289 et 291 secondes citées au §4 incluent les suites historiques des deux côtés et ne mesurent pas un contrôle Go autonome. Pour `fleet` et `diagnose`, des paquets Go existent déjà, mais les entrées de `platform/ops/platform.go:409` et de la ligne 424 redirigent vers les scripts Python. Tester cet aiguillage avant de proposer une nouvelle traduction du même outil. |
| **7. Indépendance du produit** | **Retenir avec la portée décidée.** Observer les commandes du processus Go, des Jobs et du partenaire SSH. Un piège dans le seul `PATH` du pilote ne voit pas une commande écrite dans un manifeste. `design.md` (1.2, 8.2, 9.4) et `research.md` §11 incluent la logique MCA écrite en Ruby dans le portage. Le moteur tiers OpenHands, les outils tiers et le banc qui exécute la référence gardent leurs dépendances prévues. |
| **8. Assertions faibles, console, corpus** | **Retenir.** Partir des contre-exemples des §8.1 et §8.2. Garder les tests natifs de navigation et l’autotest des comparateurs, puis éprouver par les entrées livrées les parcours et le corpus commun attendus. |
| **9. Évolution de la référence** | **Retenir selon R-11.** Entre l’ancêtre commun `cf174d5f` et `main` à `d7c03002`, 65 fichiers ont changé sous `code bin config` (+4 910 / −290). La démo MCS publique et le sélecteur de banc `bin/switch_mca.sh` illustrent deux usages différents. Rattacher les comportements concernés à la version de référence, en distinguant produit et outils de développement. Le nombre de fichiers modifiés n’est pas un nombre de contrats à ajouter. |

**Passation à l’agent (compléments B, C et D).** En premier, fixer le SHA de référence et les témoins du lot. Pour chacun, identifier l’entrée publique, l’état initial, la sortie ou l’effet exigé et la régression précise qui doit le faire échouer. Faire recevoir ces témoins sur Python avant la traduction des comportements comparables. Pendant le lot Go, un changement d’attendu se justifie dans un commit distinct relié à la référence et revu indépendamment du correctif. La couverture reste à étayer avec les branches prises et mesurables pour chaque module critique, contrôleur compris, et les exclusions autorisées de `test-strategy.md` §8. Le fil annonce 89 % pour le cœur et ne donne pas les compteurs du contrôleur. La case cochée ne fournit donc pas cette preuve.

**Décision de réception.** En l’état, un vert global ne suffit pas pour confier la traduction avec ces tests comme seul arbitre. Les premiers témoins à renforcer portent sur l’installation par défaut, les commandes des Jobs et la sélection réelle des cas. Viennent ensuite la reprise GitOps, les parcours console et l’appariement final du lot 9. Les vérifications de développement ciblent les comportements touchés selon `.claude/rules/checks-and-tests.md`. Le contrôle automatique complet est réservé à la validation avant fusion. Les preuves manuelles déjà acquises sur `miniserver` restent attribuées aux opérations qui y ont été observées. Tests de code non lancés pour cette revue documentaire.

---

## 9. Vérification par exécution, avis sur les préconisations et fiabilisation du banc (2026-11-24 et 25 — Claude Opus 5.5)

**Demande.** Vérifier que les tests encadrent vraiment un agent moins capable qui écrira la version Go, sans test complaisant, toujours vert ou qui ne teste rien ; consigner ici les constats et préconisations ; contrôler celles des §1 à §8 ; puis écrire, modifier ou supprimer les tests pour qu'ils protègent la plateforme des régressions.

**Périmètre.** Machine `MacStudio1`, aucun cluster touché (les nœuds kiac sont restés arrêtés). Branche `mca-389-tube-migration` reprise à `06eaebf9`, ticket sur `main` à `4bfb5b11`. Contrairement aux §6 à §8, tout a été **exécuté** : venv du banc et modules Go préparés dans un clone jetable sous `/tmp` (accord du 22/11 10:58 et du 22/11 23:59, « le venv et les dépendances locales prévus »), binaires Go fabriqués hors réseau pour les trois cibles, moteur Apple `container` démarré pour les conteneurs de test puis arrêté. Seuls les tests, leurs doublures, leurs golden et le README du banc ont changé : aucun fichier Python ou Bash du produit, aucun code Go.

### 9.1 Ce que l'exécution a montré

1. **L'ancienne suite laissait passer la version Go presque partout.** Rejouée telle quelle sur ce poste : référence 461 réussis, 1 en échec, 18 sautés ; version Go 465 réussis, 10 en échec. Les 10 échecs Go venaient seulement d'une image absente d'un clone neuf (`controller-image.ref`), pas d'un écart de comportement. Rejoués avec les nouveaux cas (§9.3), les mêmes binaires Go échouent sur 201 des 690 cas joués, dont 163 scénarios du contrôleur sur 170 : voir le §9.4.
2. **La référence exécutée n'était plus la version actuelle.** Le banc lançait le Python de la branche, figé au 23/11. Depuis, `main` a changé 65 fichiers de produit (MCA-395 à MCA-402) : contrôleur (+125 lignes), workers de réparation, console, recette. Les tests validaient donc la traduction contre un comportement périmé (R-11).
3. **Des garde-fous du banc ne gardaient rien.**
   - Avec `container` 1.5.0, l'état d'un conteneur est un objet JSON (`{"state": "running"}`) et non un texte. `ct._wait_stopped` comparait le texte de cet objet à `running` : la condition était toujours vraie, et la reprise aux jalons (C-052, C-141) ne vérifiait jamais l'extinction du processus coupé.
   - Le crochet de jalon de la reprise croisée (C-141) lisait le contrôleur avant son enregistrement. Selon l'ordre des fils, la doublure levait une exception et coupait la connexion ; la version testée voyait une panne réseau (`EOF`) et le cas échouait ou réussissait au hasard. Plus généralement, une exception d'une doublure passait pour une panne de la plateforme simulée.
   - Les passages complets répétés ont aussi trouvé une instabilité dans un cas écrit pendant ce travail : C-056 semait une heure sur l'horloge murale, après la préparation du monde ; « il y a 2 h » tombait au hasard d'un côté ou de l'autre d'une frontière de pas de 300 s, et le golden variait selon la charge. Les heures sont désormais semées sur l'horloge du scénario (`06e3e4d`).
4. **La « parité stricte » de la console ne l'était pas.** C-073 comparait les évènements JSON par des listes Python, où `0 == 0.0`. La version Go écrit `"duree_s": 0` là où la référence écrit `0.0` : le niveau J de `semantics.md` (types stricts) n'était pas appliqué.
5. **Défauts réels de la version Go, invisibles jusque-là** (détail au §9.4) :
   - **sécurité** : le worker de réparation Go transmet la clé du modèle et le jeton du Job aux commandes d'installation du projet candidat ; la référence les retire avant (MCA-401) ;
   - **C-069** : les Jobs soumis lancent toujours `python3 -c` pour la garde réseau et `python3 /opt/mca/run_*.py` pour les workers ; exécutée depuis le Job réel, la garde Go échoue (`/gobin/python3` introuvable) ;
   - **contrôleur** : au premier tour, pas de scan de la production ; `state.json` perd les clés par défaut de la référence (`violations`, `pipelines_seen`…) ; le refus de démarrage sur un contrat illisible ne nomme pas le fichier fautif ; les écarts touchent toutes les familles C-021 à C-058 ;
   - **dérive R-11** : consigne de réparation différente de celle de `main`, scénario `quick-start-mcs-public` inconnu de la console Go ;
   - **outils du banc Go** : `mca-build -verify` déclare complet un paquet privé d'un exécutable et de sa ligne ; `mca-contract-bench compare` conclut à la parité sur deux échecs concordants et sur des rapports dont les cibles sont inversées.
6. **Défaut de la référence sous macOS, que MCA-401 n'a pas corrigé partout.** Dans `code/mca/workers/mca_ui_test.py`, `stop_group` récolte le chef du groupe (`poll()`) puis sonde le groupe par `os.killpg(pid, 0)`. Quand il n'y reste que des processus terminés non récoltés, macOS répond EPERM ; le code n'intercepte que `ProcessLookupError`, et le lanceur sort en 1 avec une trace au lieu de rendre 70, 0 ou le code de Playwright (C-068). Mesuré sur une copie isolée de la boucle : 222 fois sur 300 avec `sleep`, 13 sur 100 avec le serveur HTTP du banc. Dans le banc, la référence a montré deux fois ce symptôme avant que le cas ne l'excuse : C-068 en code 1 au lieu de 70, dans l'ancienne suite puis au premier passage complet (`2c569d2`). Pytest a tronqué leur sortie d'erreur et la trace n'a pas été conservée ; le lanceur est identique entre la branche et `4bfb5b11`. Depuis, l'excuse a servi deux fois, chaque fois sur la signature exacte : sur trois rejeux des 14 cas de C-068, puis au deuxième passage complet sur `119bc5a`. Elle n'a pas servi sur les trois passages finaux (§9.4). MCA-401 a corrigé le même motif dans `run_repair.py` seulement. Sous Linux, où tourne le worker réel, la même copie réussit 300 fois sur 300 (image `mca-repair-node`) : la plateforme n'est pas touchée, mais la référence est instable sur Mac. Même motif, non mesuré : `code/mca/console/releve.py` (`_signaler`) et le dernier `killpg` de `code/mca/acceptance/gitops_prepare.py`. Le Python ne bouge pas dans MCA-389 : le banc excuse ce seul défaut, pour la seule cible python et sur sa signature exacte (§9.3) ; la cible go n'en bénéficie jamais.
7. **Les commandes de réception des lots Go ne jouent qu'une partie des contrats de leur lot.** `supervision.md` reçoit chaque lot sur une liste de fichiers, et ces fichiers ne portent que quelques contrats : `test_c020_c029_controller_http_ci.py` ne prouve que C-020, `test_c030_c043_controller_http_admin.py` que C-043, `test_c050_c059_controller_runtime.py` que C-052 et C-059, `test_c110_c124_platform_and_pod_cli.py` que C-124. Avant le lot 9, qui rejoue tout le banc, ces commandes jouent 26 contrats sur 107. Les scénarios du contrôleur (C-021 à C-058), le worker de réparation (C-066), la plateforme (C-090, C-118, C-122, C-123) et les outils du banc Go (C-142 à C-144) n'y figurent pas. Le lot 5 cite `test_openhands_api_go.py`, qui n'a jamais existé ; `test-strategy.md`, `migration-plan.md` et `test-writing-guide.md` annoncent aussi `test_c009_c011_formats_yaml.py`, jamais écrit. Rejouées telles quelles sur le banc fiabilisé, ces commandes échouent aux lots 2 (C-069), 3 (C-121) et 6 (C-072, C-073), et celle du lot 5 ne peut pas se jouer ; elles passent aux lots 1, 4, 7 et 8. La façon de recevoir un lot est tranchée par l'utilisateur le 2026-11-25 : option 16.1 de `design.md`, tout le banc, figé, contrat par contrat. Le report est fait : `supervision.md` ne reçoit plus un lot Go par fichiers (contrôles communs 2 et 3, « Réception d'un lot Go », lots Go 0 à 9) ; `migration-plan.md` §2, `test-strategy.md` §9 et `test-writing-guide.md` §2 citent les vrais modules, sans les deux qui n'existent pas ; le README du banc a une section « Recevoir un lot Go » (branche, `347fe83`).

### 9.2 Avis sur les préconisations des §1 à §8

| Préconisation | Avis | Suite donnée dans ce travail |
|---|---|---|
| §5.1 / §8.4-1 Supprimer l'auto-validation | Pertinente et légitime. | Faite : le banc refuse `go test` et `unittest` comme preuve (`refuse_circular`). Les cas circulaires de C-002 à C-011, C-066/C-067, C-074 à C-078 et C-137 sont supprimés ; C-002 à C-011 se prouvent par les routes du contrôleur. |
| §5.2 / §8.4-2 Vrais comportements pour C-090 à C-123 | Pertinente et légitime. | Commencée : C-090, C-118, C-121, C-122, C-123 jouent de vrais comportements sur copie jetable. C-110 à C-117, C-119 et C-120 restent à faire (§9.5). |
| §5.3 / §8.4-3 Traçabilité exigeante | Pertinente. Le comptage des marqueurs reste peu utile (§7.3, §8.4). | Faite autrement : rapport par session ; un cas « façade » (aide, option inconnue) ne compte pas comme preuve ; la réception stricte refuse un contrat sans cas joué ou couvert seulement par une façade. |
| §5.4 Campagne de mutation | Pertinente sur le fond, **non légitime** : écartée par la décision 11.4. | Non faite. |
| §7.4-A / §8.4-4 Implémentation nulle | **Légitime et pertinente**, contrairement à l'avis du §8.4. Ce n'est pas une mutation (aucun code n'est modifié), et c'est la mesure directe des « tests toujours positifs » que la demande vise. La réserve du §8.4 est juste pour un cas isolé : c'est pourquoi le verdict porte sur le contrat, pas sur le cas. | Faite comme outil d'audit (`tools/implementation_nulle.py`), pas comme critère de réception ; résultat au §9.4. |
| §5.5 / §8.4-5 Hygiène | Pertinente et légitime. | Faite : plus aucun chemin personnel ; C-090/C-122 tournent sur copie jetable, faux outils en tête du PATH et confinement ; README du banc réécrit. |
| §5.6 / §8.4-6 `mca-check` 100 % Go | Pertinente et légitime (demande du 23/11 09:13). | Hors de ce travail : c'est du code produit, pas un test. Reste à faire. |
| §6.5-7 / §8.4-7 Indépendance de Python et de Bash | Pertinente et légitime pour `python3` et `bin/*.sh` (1.2, 9.4) ; Ruby : les décisions incluent la logique Ruby de MCA (§8.4). | Faite : confinement `sandbox-exec` (Python, Ruby, scripts du projet interdits à la cible go même par chemin absolu), pièges dans le PATH et dans le conteneur du contrôleur, contrôle des commandes des Jobs soumis. Deux exemptions déclarées par le cas : le moteur OpenHands (8.2) et le serveur candidat de C-068, doublure du projet testé qui emploie l'interpréteur du banc ; `python3` par le PATH reste piégé. |
| §6.5-8 / §8.4-8 Assertions faibles, console, corpus | Pertinente et légitime. | Faite pour C-050, C-051, C-053 à C-058 (scénarios complets), C-060 (lignes manquantes), C-068 (code de Playwright, serveur arrêté), C-072/C-073 (rejeu comparé en entier), C-130 (sortie d'erreur), C-138 (route fautive nommée), C-143/C-144. La console interactive (C-077 à C-080) reste à faire. |
| §6.5-9 / §8.4-9 Rattraper la dérive R-11 | Pertinente et légitime, sans réserve. | Faite côté tests : la référence est figée par son SHA (`code/tests/contract/reference.sha`, aujourd'hui `4bfb5b11`), extraite à part et jamais lue dans la copie de travail. La version Go est rouge là où `main` a évolué. |
| §7.4-B Geler la suite pendant les lots Go | Pertinente et légitime ; elle modifie le contrôle commun 2 de `supervision.md`. | Écrite comme règle du banc (README, « Écrire un cas », point 5). Décidée par l'utilisateur le 2026-11-25 : option 16.1 de `design.md`. Reportée dans `supervision.md` (gel au contrôle commun 2, règle de tous les prompts) et dans le README du banc (« Recevoir un lot Go »), auquel renvoie son point 5. |
| §7.4-C Reprendre dans l'ordre (tests d'abord) | Pertinente et légitime (`plan.md` §4). | Faite pour ce lot : les cas ont été écrits et reçus sur la référence sans toucher au Go. |
| §7.4-D Prouver ou décocher la case de couverture | Pertinente et légitime : la case est cochée sans preuve. | Case décochée (`PROJECT_RULES.md` §4.4 : une case ne se coche que là où elle est vraie). La mesure reste à faire : celle du contrôleur exige une instrumentation dans son image. |
| §8.1 Trois écarts bloquants | Confirmés. | `setup` sans `--verify` : pas encore de cas (§9.5). Garde réseau : C-069 l'éprouve depuis le Job réellement soumis, rouge sur Go. C-137 : le cas qui sélectionnait zéro test est supprimé, le contrat reste sans cas. Le test natif `day0_test.go:407` exige toujours la chaîne `mca-controller netpol-gate` : à corriger avec le code, car le choix du programme de garde est une décision de construction. |
| §8.3 Le banc peut-il arbitrer ? | Pertinent. | Fait : les cas qui comparent les deux versions dans un même test sont `needs_go`, la référence se reçoit seule ; la reprise croisée C-141 tourne aussi sans image Go dédiée (binaire Linux monté, Python neutralisé). |

### 9.3 Ce qui a été fait (branche `mca-389-tube-migration`)

- **Harnais.** Référence figée par SHA ; confinement de chaque commande ; observation obligatoire de la cible ; refus des preuves circulaires ; recherche automatique des canaris dans tout cas ; rapport JSON par contrat ; marqueur `facade` ; mode de réception `MCA_CONTRACT_STRICT=1` ; correction de l'attente d'extinction des conteneurs ; image de référence trouvée par empreinte ou, à `Dockerfile` et verrous identiques, sources de la référence montées.
- **Doublures et défauts connus.** Toute exception d'une doublure fait échouer le cas avec sa trace ; le contrôleur de la reprise croisée est enregistré avant son démarrage ; les heures d'un scénario se sèment sur son horloge, jamais sur l'horloge murale. Un défaut prouvé de la référence s'excuse dans le cas, pour la seule cible python et sur sa signature exacte (`pytest.xfail`, raison « défaut connu de la référence ») : il reste au rapport parmi les sautés, jamais parmi les réussis. Un seul aujourd'hui : l'EPERM de `stop_group` (§9.1, point 6).
- **Plateforme doublée complète** (`fakes/world.py`) : vrais dépôts Git et fusions réelles, PR, étiquettes, statuts, commentaires, issues, paquets, pipelines et journaux Woodpecker, SonarQube, OSV, Jobs, CronJob, pods, journaux et Argo CD reliés au dépôt GitOps.
- **Scénarios du contrôleur** (`harness/trace.py`) : 170 cas de C-021 à C-058 (et C-002 à C-011, C-069) qui comparent la trace entière au golden de la référence : réponse complète, écritures sortantes dans l'ordre (avec le jeton employé), lectures, état durable, octets et format de `state.json`, dépôts GitOps et applicatifs, fichiers du volume. Les commandes et images des Jobs sont contrôlées à part, selon la cible.
- **Worker de réparation** (C-066) : joué dans son image Linux, face au même faux contrôleur, au même faux modèle et au même faux moteur OpenHands (bibliothèque pour la référence, serveur local pour Go) ; 10 situations.
- **Console** (C-070 à C-073) : rejeu comparé octet pour octet et évènement par évènement pour 9 combinaisons d'options et de réponses, et pour 6 scénarios du catalogue.
- **Plateforme** (C-090, C-118, C-121 à C-123) : copie jetable du projet, faux outils qui consignent leurs appels (comparés sans dépendre de l'ordre des options), refus « avant toute action » vérifiés.
- **Outils et banc Go** (C-138, C-143, C-144) : cas qui distinguent un paquet incomplet, une parité apparente et un contrôle de documentation qui ne nomme pas la route fautive.
- **Cas renforcés après l'audit d'implémentation nulle** : C-050 (fichier fautif nommé), C-063 (ligne machine et base en place même sans commande à lancer), C-064 (porte relue avant de décider de ne rien changer), C-068 (Playwright réellement lancé, serveur arrêté quel que soit le code), C-130 (sortie d'erreur vide exigée), C-138 (route fautive nommée).
- **Supprimés** (remplacés, histoire dans git) : `test_c002_c011_core_yaml.py`, `test_c021_c042_controller_routes.py`, `test_c050_c058_runtime_extra.py`, `test_c066_c067_workers_e2e.py` ; réécrits : console, recette et plateforme, banc Go.

### 9.4 État mesuré du banc

Commit du banc `06e3e4d` (branche `mca-389-tube-migration`), référence `4bfb5b11`, binaires Go fabriqués depuis `06eaebf9` (aucun code Go modifié par ce travail), `MacStudio1`, réception stricte (`MCA_CONTRACT_STRICT=1`).

**Passages complets** sur ce commit : un passage Go et trois passages consécutifs de la référence, sans relance ni nouvel essai. Les colonnes « Cas » se lisent réussis / en échec / sautés. Un contrat est en échec dès qu'un de ses cas échoue ; il est sans preuve de comportement s'il n'a aucun cas joué ou seulement des cas d'enveloppe.

| Famille | Contrats | Sans preuve de comportement | En échec sur Go | Cas Go | Cas référence 1 | Cas référence 2 | Cas référence 3 |
|---|---:|---:|---:|---:|---:|---:|---:|
| Cœur, C-001 à C-011 | 11 | 0 | 11 | 74 / 2 / 0 | 75 / 0 / 1 | 75 / 0 / 1 | 75 / 0 / 1 |
| Contrôleur HTTP, C-020 à C-043 | 24 | 0 | 22 | 42 / 118 / 0 | 160 / 0 / 0 | 160 / 0 / 0 | 160 / 0 / 0 |
| Contrôleur en fonctionnement, C-050 à C-059 | 10 | 0 | 9 | 14 / 41 / 0 | 55 / 0 / 0 | 55 / 0 / 0 | 55 / 0 / 0 |
| Services et workers, C-060 à C-069 | 10 | 1 | 2 | 95 / 9 / 0 | 104 / 0 / 0 | 104 / 0 / 0 | 104 / 0 / 0 |
| Console, C-070 à C-080 | 11 | 9 | 2 | 18 / 3 / 0 | 21 / 0 / 0 | 21 / 0 / 0 | 21 / 0 / 0 |
| Recette, C-090 à C-101 | 12 | 6 | 1 | 86 / 1 / 0 | 86 / 0 / 1 | 86 / 0 / 1 | 86 / 0 / 1 |
| Plateforme, C-110 à C-124 | 15 | 10 | 4 | 30 / 24 / 0 | 54 / 0 / 0 | 54 / 0 / 0 | 54 / 0 / 0 |
| Outils, C-130 à C-138 | 9 | 4 | 0 | 86 / 0 / 0 | 83 / 0 / 3 | 83 / 0 / 3 | 83 / 0 / 3 |
| Transition, C-140 à C-144 | 5 | 0 | 3 | 44 / 3 / 5 | 5 / 0 / 47 | 5 / 0 / 47 | 5 / 0 / 47 |
| **Total** | **107** | **30** | **54** | **489 / 201 / 5** | **643 / 0 / 52** | **643 / 0 / 52** | **643 / 0 / 52** |

Un cas est rangé dans la famille du contrat que nomme sa fonction de test. Un même cas prouve parfois des contrats d'autres familles : les scénarios du contrôleur prouvent aussi les règles du cœur (C-002 à C-011), d'où 11 contrats du cœur en échec pour 2 cas du cœur en échec.

- **Référence.** Aucun échec sur les trois passages. Les 52 sautés de chaque passage sont tous des cas propres à la cible go (C-001 ×1, C-091 ×1, C-138 ×3, C-140 ×19, C-141 ×12, C-142 à C-144 ×16) ; aucun saut inattendu, et aucun défaut connu n'a eu à être excusé. Côté Go, les 5 sautés sont les reprises « python vers python » de C-141, propres à la référence.
- **Réception stricte.** Les quatre sessions sortent en 1 pour la seule raison attendue : 15 contrats sans cas joué (C-067, C-074 à C-080, C-092, C-095, C-096, C-098, C-099, C-101, C-137) et 15 contrats couverts seulement par des cas d'enveloppe (C-070, C-071, C-110 à C-117, C-119, C-120, C-131, C-134, C-135). Les critères du `test-writing-guide.md` §5 ne sont donc pas tous tenus : stabilité oui, sur trois passages consécutifs ; traçabilité non, 77 contrats sur 107 seulement ont au moins un cas de comportement ; couverture de branches non mesurée (§7.4-D).
- **Version Go : 54 contrats en échec, 163 scénarios du contrôleur sur 170.**
  - Cœur et contrôleur (C-001 à C-011, C-020 à C-038, C-040 à C-042, C-050 à C-058) : traces différentes de la référence dans toutes les familles. Le premier tour ne scanne pas la production, `state.json` perd les clés par défaut, la consigne de réparation diffère de celle de `main`, le refus de démarrage ne nomme pas le fichier fautif (C-050).
  - Jobs (C-033 à C-036, C-069) : le conteneur `netpol-gate` et les workers lancent `python3`.
  - Worker de réparation (C-066) : 7 situations sur 10 en échec, dont la transmission de la clé du modèle et du jeton du Job aux commandes d'installation du projet.
  - Console (C-072, C-073) : `duree_s` entier au lieu de décimal, scénario `quick-start-mcs-public` inconnu.
  - Plateforme (C-090, C-118, C-121 à C-123) : sorties et appels différents. Projet inconnu au retrait, état relu, fin de la sauvegarde, refus de démontage ; la tempo de recette fait des appels `kubectl` et `kiac` que la référence ne fait pas.
  - Outils Go (C-142 à C-144) : `mca-build -verify` déclare complet un paquet privé d'un exécutable et de sa ligne ; `mca-contract-bench compare` conclut à la parité sur deux échecs concordants et sur des rapports aux cibles inversées.
  - Contrats tous verts sur Go : 38. Pour 15 d'entre eux, ce vert ne repose que sur des cas d'enveloppe et ne prouve rien (C-070, C-071, C-110 à C-117, C-119, C-120, C-131, C-134, C-135). Restent 23 contrats prouvés verts : C-039, C-043, C-059 à C-065, C-068, C-091, C-093, C-094, C-097, C-100, C-124, C-130, C-132, C-133, C-136, C-138, C-140, C-141.
- **Effet des corrections du banc** (`tools/compare_reports.py`, passage Go à `2c569d2` puis à `06e3e4d`, avec les mêmes binaires Go : tout écart vient du banc) : 16 cas réparés, tous des défauts du banc (C-068 ×9 : interpréteur du serveur candidat refusé par le confinement ; C-140 ×1 et C-142 ×6 : observation de la cible non déclarée). Un cas passe au rouge, C-050 « contrat illisible », renforcé par `47f3a9b` : la version Go ne nomme pas le fichier fautif. Aucun cas retiré.
- **Audit d'implémentation nulle** (`tools/implementation_nulle.py`, cible go, 695 cas par variante ; banc `2c569d2` pour « muet » et « erreur », `47f3a9b` pour « aide ») : 59 cas restent verts face à au moins une variante (muet 14, erreur 37, aide 23). **Aucun contrat de comportement n'est aveugle.** Les 12 contrats qu'une même variante laisse entièrement verts (C-110 à C-117, C-119, C-120, C-131, C-134) sont exactement des contrats couverts seulement par des cas d'enveloppe, que la réception stricte signale déjà. Les autres cas verts attendent légitimement un refus : code 1 et sortie vide, la référence elle-même sortant sur une trace d'exception, et le contrat ne fixant que le code et la sortie standard (C-001, C-068, C-097, C-100). D'autres attendent une sortie vide : projet valide, documentation conforme, parité réelle (C-001, C-138, C-144). Chacun de ces contrats a d'autres cas qu'aucune variante ne passe. Les cas renforcés ensuite (C-050, C-063, C-064, C-068, C-130, C-138) ont été rejoués avec les cas de leurs familles face aux trois variantes (banc `119bc5a`, 90 cas par variante) : un seul reste vert, C-138 « documentation de référence » face au programme muet, qui attend bien un code 0 sans rien dire ; aucun contrat non encadré.
- **Défaut de la référence** (copie isolée de `stop_group`, hors du banc) : sous macOS (`/usr/bin/python3`), `PermissionError` 222 fois sur 300 avec `exec sleep 30` et 13 fois sur 100 avec `python3 -m http.server` ; sous Linux (image `mca-repair-node`, conteneur jetable), 300 réussites sur 300 avec `exec sleep 30`.
- **Autres contrôles.** `check_project_rules.py` sur la branche : CONFORMES à `06e3e4d`. Le commit `119bc5a` a corrigé 9 écarts que ce travail avait introduits : le nom du dossier de la doublure OpenHands. `go test ./internal/contractbench/` à `06e3e4d` : `ok` ; ce n'est pas une preuve de contrat, il vérifie seulement que le banc Go lit encore le dossier des contrats. Aucun fichier du produit touché : `git diff --stat 06eaebf9 06e3e4d -- . ':(exclude)code/tests/contract'` est vide (ni Python, ni Bash, ni Go). `bin/check_all.sh` n'a pas été lancé : il ne joue pas ce banc (ses modules sont nommés dans `code/tests/`, aucun sous `code/tests/contract/`), et le contrôle complet revient à la validation du ticket avant fusion.

### 9.5 Ce qui reste à faire, et préconisations nouvelles

**Contrats sans preuve de comportement (30).** Le rapport de chaque session les nomme : contrats sans cas joué, et contrats couverts seulement par des cas d'enveloppe. Tant qu'ils y figurent, la réception stricte échoue : aucun n'est déclaré couvert par erreur. Méthode à suivre pour chacun, dans l'ordre de risque pour la plateforme :

| Contrats | Méthode à suivre |
|---|---|
| C-110, C-114 (installation puis vérification) | Parcours par défaut de `setup`, **sans** `MCA_DAY0_SCRIPT`, sur copie jetable avec les outils doublés de `code/tests/test_setup.sh` ; une vérification en échec doit donner le code 1, un compte rendu rouge et aucune Pause (écart bloquant n° 1 du §8.1). |
| C-111 à C-113, C-115 à C-117, C-119, C-120 (Day-0, gouvernance, propriété, arrêt et démarrage, hosts) | Même copie jetable ; faux `kubectl`, `helm`, `kiac` qui servent un état cohérent ; comparer les manifestes rendus, les verdicts et les fichiers d'état, et les appels qui modifient. |
| C-067 (worker d'interface) | Même montage que C-066 dans l'image `ui-runner` : le faux moteur rend le message final `<report>` et dépose les captures ; comparer les artefacts envoyés dans l'ordre et le rapport. |
| C-070, C-071 (enveloppe et catalogue de la console) | Au-delà de l'aide et de l'option inconnue : préparation, vérification et recette lancées pour de bon sur une copie jetable ; scénarios TOML, catalogue et plan de recette synthétiques, avec un renvoi manquant et un scénario invalide ; comparer sorties, codes et erreurs. |
| C-074 à C-080 (écran de la console) | Console en mode écran sous un pseudo-terminal, catalogue de commandes factices dans une copie jetable ; lire l'écran par un petit émulateur de terminal ; comparer, touche après touche, les textes visibles, les commandes lancées (argv, environnement filtré, dossier de session) et les journaux. |
| C-092, C-095, C-096, C-098, C-099, C-101 (banc GitOps, LAN, preuves d'interface) | Copie jetable, scripts de plateforme et partenaire SSH doublés ; comparer les journaux d'appels, les fichiers d'état du banc et les bilans ; pour C-098, C-099 et C-101, pilote de navigateur et modèle doublés, captures et digests comparés. |
| C-131, C-134, C-135, C-137 (parc, règles du projet, carte des tests, relais YAML) | Parc et sondes doublés ; dépôt synthétique conforme puis non conforme ; carte absente, incompatible ou partielle ; pour C-137, image absente, ambiguë et rapport incomplet. |

**Préconisations nouvelles (aucune n'est appliquée ici).**

- **A. Recevoir chaque lot Go en mode strict, contre la référence figée.** `MCA_CONTRACT_STRICT=1`, puis `tools/compare_reports.py <rapport d'avant> <rapport d'après>` : une régression (cas qui passait) ou un cas retiré fait échouer la réception ; aucun golden ni aucun test ne change dans un commit de code Go (README du banc, point 5). Il faut pour cela réécrire les contrôles de réception de `supervision.md`, contrôle commun 2 et commandes des lots (§7.4-B, §9.1 point 7) : **décidé par l'utilisateur le 2026-11-25, option 16.1 de `design.md`** ; le gel porte aussi sur le ticket, où le banc lit la liste des contrats. Report fait dans `supervision.md` : gel (contrôle commun 2), réception sur tout le banc (contrôle commun 3, « Réception d'un lot Go ») et sections Go 0 à Go 9, qui ne désignent plus de fichiers.
- **B. Rejouer le contrôle d'implémentation nulle à chaque nouveau cas** (`tools/implementation_nulle.py -k <cas>`) : un cas vert face à un programme vide se justifie ou se corrige.
- **C. Avancer la référence par commit séparé** : modifier `reference.sha`, régénérer les golden, relire leur diff ligne à ligne, consigner les deux SHA au fil (R-11). C'est ce qui rend visibles, côté Go, les évolutions de `main`.
- **D. Case de couverture d'« Attendu » : décochée** (`PROJECT_RULES.md` §4.4). Elle était cochée sans preuve (§7.1-7) ; elle se recoche quand la mesure de branches, contrôleur compris dans son image, sera faite.
- **E. Corriger le test natif `day0_test.go:407`** en même temps que le programme de garde réseau des Jobs du Day-0 : il exige aujourd'hui la commande qui démarre le serveur (§8.1).
- **F. Corriger l'EPERM de `killpg` sous macOS dans le Python** (`mca_ui_test.py`, puis `console/releve.py` et `acceptance/gitops_prepare.py` après mesure), comme MCA-401 l'a fait pour `run_repair.py` : hors d'MCA-389, où le Python ne bouge pas ; la référence avancera ensuite par la préconisation C, et l'excuse du banc sera retirée. **Décision de l'utilisateur** (aucune issue créée, règle n° 5).
- **G. Cases des lots Go.** « Lots Go 2 à 5 reçus » et « Lots Go 6 et 7 reçus » sont décochées : leurs propres commandes de réception échouent sur le banc fiabilisé (§9.1 point 7). « Lots Go 0 et 1 » et « Lot Go 8 » sont décochées à leur tour depuis la décision 16.1 du 2026-11-25. Lot 0 : un cas de C-142 échoue (`mca-build -verify` accepte un paquet incomplet, cas qui prouve aussi C-143). Lot 1 : les 74 cas de la commande du cœur (C-001) réussissent, mais C-002 à C-011 et C-058 n'ont aucun cas réussi sur Go, car tous leurs cas sont des scénarios du contrôleur, en échec. Lot 8 : C-118, C-121, C-122, C-123, C-142 et C-143 échouent, et 10 de ses contrats n'ont pas de preuve de comportement. La preuve réelle du lot 8 sur `miniserver` n'est pas en cause.
## 10. Vérification du report 16.1, pertinence des contrats et couverture pour la bascule sans Python/Bash (2026-11-25 — Antigravity)

Vérification statique en lecture seule (aucune exécution du banc ni du cluster) de `origin/main` à `8092d803` et de `origin/mca-389-tube-migration` à `347fe833`, demandée par l'utilisateur pour contrôler le report de la décision 16.1, encadrer le futur agent qui écrira, modifiera ou supprimera les tests, et vérifier si les spécifications, contrats et tests garantissent qu'une version Go puisse prendre le relais du jour au lendemain sans impact lorsque l'existant Python/Bash sera supprimé.

### 10.1 Vérification du travail du superviseur (`347fe83`, `0b8f914`, `b9a7036`, `8092d80`)

**Points confirmés :**

- **Périmètre strictement documentaire** : parent de `347fe83` égal à `06e3e4d` ; aucun code, test, golden, doublure ni outil modifié.
- **Catalogue et lots** : `contracts.md` compte 107 contrats identiques sur `main` et sur la branche ; l'union des dix lots de `supervision.md` couvre les 107/107 contrats sans manquant ni intrus (8 contrats partagés entre deux lots : C-058, C-066, C-067, C-069, C-121, C-140, C-141, C-142).
- **Modules du banc** : les 23 modules `test_*.py` présents sous `code/tests/contract/` sur la branche correspondent exactement (23/23) à ceux cités dans `migration-plan.md`, `test-strategy.md` et `test-writing-guide.md` ; `test_c009_c011_formats_yaml.py` et `test_openhands_api_go.py` sont bien retirés.
- **Lots 0, 1, 3, 4 et P4** :
  - Lot 0 : `test_c143_la_verification_du_paquet_refuse_un_executable_manquant` lance `mca-build -verify` (livré par le lot 0) ; le refus du lot 0 est légitime.
  - Lot 3 : `test_c121_sauvegarde_de_forgejo` (4 cas) lance `mca-platform dump` (lot 8) ; aucun cas du banc ne démarre l'image de restauration dédiée.
  - Lot 4 : `test_c066_reparation_de_bout_en_bout` (10 cas) lance `/gobin/mca-worker-repair` (lot 5).
  - P4 : relevé AST confirmé — 30 contrats sans preuve de comportement (15 sans cas joué : C-067, C-074 à C-080, C-092, C-095, C-096, C-098, C-099, C-101, C-137 ; 15 façade seulement : C-070, C-071, C-110 à C-117, C-119, C-120, C-131, C-134, C-135) et couverture de branches non mesurée.
- **Fusion future** : `git merge-tree --write-tree origin/main origin/mca-389-tube-migration` confirme un unique conflit, dans `comments.md`.
- **`compare_reports.py`** : `sys.exit("rapport illisible ...")` retourne 1 au lieu de 2 annoncé dans l'aide.

**Failles relevées dans le dispositif de réception et de confinement :**

1. **Relecture possible d'un vieux rapport (`supervision.md`, « Réception d'un lot Go »)** : le bloc enchaîne `pytest ...; echo "EXIT=$?"` puis l'analyse de `$R` sans `rm -f "$R"` préalable ni arrêt si le code de `pytest` vaut autre chose que 0 ou 1 (erreur de collecte, interruption). De plus, le script Python de contrôle ne vérifie pas `r["unknown_contracts"]`.
2. **Dépendances vers des lots ultérieurs dans les lots 0, 2 et 7** : le plan de réception ne fonctionne qu'en reprise (parce que tous les binaires Go 0 à 9 existent déjà sur la branche), pas en construction séquentielle à partir de zéro. Au lot 0 (`DEFERRED=""`), `test_c143_chaque_cible_livre_tous_ses_executables_au_manifeste` et `test_c143_la_verification_du_paquet_refuse_un_executable_manquant` exigent tous les binaires de `code/cmd/` (dont `linux-amd64/mca-controller` du lot 2). Même remarque au lot 2 (C-140 et C-141 lancent `mca-restore` et `mca-osv-refresh` du lot 3) et au lot 7 (C-138 lance `mca-check` du lot 9).
3. **Catalogue lu sur la branche (`code/tests/contract/conftest.py`)** : `catalogue()` lit `contracts.md` dans le clone courant. Dès que des contrats seront ajoutés sur `main` (dérive R-11 ou autonomie sans Python/Bash), la branche ne les verra pas tant que sa copie ne sera pas synchronisée ou que le catalogue ne sera pas lu depuis la référence.
4. **Faille majeure de confinement sur les copies jetables (`code/tests/contract/harness/confine.py`)** :
   - Ligne 67, `(allow process-exec (subpath "<case_root>"))` est placé **après** les règles `(deny process-exec ...)` (en Seatbelt macOS, la dernière règle l'emporte).
   - Les règles `(deny file-read-data ...)` (lignes 64 à 66) ne couvrent que `{project_root}`, jamais la copie jetable `<case_root>/projet/...`, et le motif `*_mca.sh` omet `dump.sh`, `restore.sh`, `check_all.sh` et `resume-and-update-kiac-ips.sh`. Un binaire Go qui fait `bash -c 'source "$dir/bin/platform_mca.sh"'` sur la copie jetable passe donc sans être bloqué.
   - Dans `code/tests/contract/test_c137_c138_c143_c144_check_linux_bench.py`, les cas `test_c143_*` (dont `test_c143_controle_prealable_linux_rend_un_verdict_sans_rien_installer` qui instancie un nouveau `Target("go")` sans `.profile`) et `test_c144_*` s'exécutent sans profil `sandbox-exec`.

### 10.2 Pertinence des contrats et encadrement des tests à écrire, modifier ou supprimer

**Contrats sans preuve de comportement (30) : 27 à écrire, 3 à recadrer avant écriture.**

- Les 27 contrats indispensables : C-110 à C-117, C-119, C-120 (plateforme et Day-0) ; C-067 (worker UI) ; C-070, C-071, C-074 à C-079 (console) ; C-092, C-095, C-096, C-098, C-099, C-101 (recette, GitOps, LAN, preuves UI) ; C-131, C-134 (parc et règles du projet).
- **3 contrats dont la pertinence Go doit être recadrée** (règle n° 4, éviter la sur-ingénierie autour d'outils liés à Python) :
  - **C-080** (`generer_api_textual.py` / `api-textual.md`) : propre au framework Python Textual (`contracts.md` indique déjà que la console Go prouve ses écrans par C-079). À classer `python_only` / hors parité Go pour éviter un blocage artificiel en réception stricte.
  - **C-135** (`carte_des_tests.py` / `relever_tests.py`) et **C-137** (relais `gitops_yaml_suite.py` sur l'image contrôleur Python) : dans l'implémentation Go actuelle, `relevertests.go:496` appelle `python3` et `yamlrelay.go:344` lance `--entrypoint python3 ... /mca-code/tests/gitops_yaml_suite.py`. Leurs contrats doivent préciser la frontière entre outillage de développement Python et équivalent autonome Go (tests `go test` et contrôle YAML Go) avant d'écrire des cas impossibles à tenir sans Python.

**Douze contrats « faux verts » ou squelettiques (à renforcer impérativement).** Parmi les 23 contrats classés « prouvés verts sur Go » au §9.4 et les contrats déjà dotés de cas, 12 ont des tests trop maigres qui laissent passer des appels actifs à Python ou Bash dans le code Go :

| Contrat | Couverture réelle actuelle | Trous majeurs qui passent aujourd'hui |
|---|---|---|
| C-133 (`diagnostic_helper`) | Classé vert sur Go avec `--option-inconnue` et `--run 5 /bin/echo bonjour`. | Tout le moteur de diagnostic (causes, réserves, solutions, verdict, timeout 124, code 127, non-écriture de l'état). `diagnostichelper/layers.go` appelle `source bin/platform_mca.sh` et `kubectl exec ... python3` sans être détecté. |
| C-136 (`check_all` / `lancer_controles`) | Classé vert sur Go avec `--help`, `--option-inconnue` et `--shell echo-ok "echo salut"`. | `check_all.sh` / `mca-check`, modes complet/ciblé/séquentiel, échec de contrôle, verrou concurrent, absence de moteur. `checkall.go` lance `python3 -m unittest` sans être détecté. |
| C-093 (`gitops_images`) | Classé vert sur Go avec `args=[]` et `kiac` en échec (`inventory_unknown`). | Détection d'image absente, périmée ou alignée ; lecture du cache et des nœuds ; sortie JSON complète comparée au golden. |
| C-094 (`gitops_token`) | Classé vert sur Go avec 3 refus locaux (`acquire=False`, service invalide, symlink). | Parcours HTTP Forgejo/Woodpecker (cookies, formulaire, erreurs, vérification et écriture au seul chemin autorisé). |
| C-090 (`acceptance project`) | 3 refus sans confirmation de `project remove` seulement. | `project add`, `project remove` confirmé (blocs `# --- recette:NOM ---`, dépôts, ressources, `/api/admin/forget-project`), `status`, `quit`. `project.go` lance encore `kubectl exec ... python3`. |
| C-121 (`dump.sh` et `restore.sh`) | `dump.sh` seulement (4 cas). | Tout `restore.sh` (inspection, cycle du pod d'aide sur l'image `mca-restore` dédiée sans `kubectl cp` + `python3`, redémarrage Forgejo, annulation et finalisation). |
| C-122 (`reset` et `teardown`) | `teardown` testé uniquement en refus sans confirmation. | `teardown --dry-run`, démontage confirmé (ressources gardées, `--purge-images`, `/etc/hosts`), `reset all`. |
| C-123 (`pace`, `fault`, `renovate`, `hold`) | `pace_mca.sh` seulement (4 délégations). | `fault`, lancement de Renovate et `hold`. |
| C-118 (`platform status --json`) | Cluster absent ou API muette seulement, sans `--work`. | Cluster vivant répondant au contrôleur et option `--work`. |
| C-072 / C-073 (console déroulé) | Seul `quick-start` est rejoué ; 6 scénarios testés seulement sur `--rejeu /absent` ; 4 absents (`quick_start_ui`, `quick_start_mcs_ui`, `quick_start_gitops_lan`, `quick_start_gitops_lan_admin`). | Rejeu complet des scénarios rapides et des 4 scénarios absents. |
| C-138 (`controller-doc`) | Classé vert sur Go sur les routes seules (3 cas). | Contrôle des états du diagramme Mermaid de `docs/architecture/controller.md` (état en trop ou manquant). |
| C-144 (banc Go) | 5 petits JSON sur `mca-contract-bench compare`. | Exécution réelle du banc Go, parité cas par cas avec Python, appariement des tests historiques (`legacymap`), détection des contrats orphelins. |

**Actions sur les tests existants :**

- **Modifier en priorité** : (1) corriger l'ordre des règles dans `code/tests/contract/harness/confine.py` et empêcher la copie jetable (`Copie`) de contenir les `.sh`/`.py`/`.rb` de MCA sur cible Go ; (2) appliquer `isolated_env.profile()` sur tous les cas de `test_c137_c138_c143_c144_check_linux_bench.py` ; (3) corriger le code de sortie 2 de `tools/compare_reports.py` sur rapport illisible ; (4) marquer temporairement `facade` les quatre cas squelettiques C-093, C-094, C-133 et C-136 tant qu'ils ne sont pas remplacés par de vrais scénarios ; (5) durcir le script de réception de `supervision.md` (`rm -f "$R"`, contrôle du code pytest 0/1 et de `unknown_contracts`).
- **Compléter pour tenir P4** : ajouter les 5 familles de tests de propriétés Hypothesis prévues par `test-strategy.md` §7 (C-002, C-003, C-006, C-010, C-011) et exécuter la mesure réelle de couverture de branches (>= 90 % sur tous les modules critiques, `mca_controller.py` dans son image inclus, avec `.coveragerc-contract` limité aux 4 exclusions fermées de `test-strategy.md` §8).
- **Supprimer / ne pas supprimer** : les tests `facade` existants restent utiles comme tests d'interface (`--help`, erreurs d'usage code 2) mais ne doivent jamais être seuls sur un contrat ; aucun cas comportemental valide n'est à supprimer.

### 10.3 Couverture pour remplacer Python/Bash du jour au lendemain sans impact

**But du ticket.** MCA-389 sépare deux choses distinctes, désormais explicitées ensemble dans `issue.md` : (a) **ne pas toucher (modifier, supprimer ou ajouter) au code existant Python/Bash écrit pour MCA pendant MCA-389** (règle impérative du 2026-11-22 23:01) ; (b) **livrer une version Go autonome permettant de supprimer du jour au lendemain, quand l'utilisateur le souhaitera, le code existant Python/Bash écrit pour MCA et de le remplacer intégralement**, sur le même périmètre avec a minima la même efficacité pour servir les missions de MCA (hors moteur tiers OpenHands, décision 8.2), tout en permettant d'utiliser indifféremment la version Go ou la version Python/Bash à la fin du ticket sans aucun impact sur le fonctionnement de MCA (précision de l'utilisateur du 2026-11-25, en cohérence avec les décisions 1.2 et 9.4 du 2026-11-22 et l'exigence du 2026-11-23 09:13).

**Verdict : en l'état des spécifications, des 107 contrats et des tests, la version Go ne pourrait PAS remplacer Python/Bash du jour au lendemain sans casser MCA.** Même avec 107/107 contrats actuels verts, six trous structurels provoqueraient des ruptures immédiates :

1. **Dérive R-11 non intégrée à `contracts.md`** : entre le cadrage (`26ac7c81`) et `reference.sha` (`4bfb5b11`), 77 fichiers ont évolué sur `main` (+6 732 / -467 lignes : MCA-392, MCA-395, MCA-397, MCA-399, MCA-400, MCA-401, MCA-402), plus les évolutions en cours sur `mca-402-bascule-gitops`. Sont absents de `contracts.md` : `bin/switch_mca.sh` (MCA-402, `test_switch.sh`), la démonstration publique MCS (`quick_start_mcs_public.toml`, `mcs_public_driver.js`, `test_demo_mcs_public.py`, `observe_demo_mcs_public.cjs`, MCA-401), `test_repo_hygiene.sh`, ainsi que les évolutions majeures de `console/deroule.py`, `bin/acceptance_mca.sh`, `console/navigateurs.py`, `console/plateforme.py`, `mca_worker_common.py`, `mca_controller.py`, `bin/resume-and-update-kiac-ips.sh` et `run_repair.py`.
2. **Manifestes GitOps et images encore couplés à Python** :
   - `code/gitops/infra-gitops/mca/governance/templates/renovate.yaml` exige `files/osv_db_refresh.py` et lance `/usr/bin/python3 -I /etc/mca-osv/osv_db_refresh.py` (`code/internal/platform/day0/render.go:481` copie toujours ce fichier Python).
   - `code/gitops/infra-gitops/sonarqube/resources/quality-gate.yaml` lance `python:3.12-bookworm` et `apply_gate.py`.
   - Aucun Dockerfile Go n'existe pour `mca-osv-refresh`, `mca-sonar-gate` ni `sonar-scanner-go` (et `code/images/Dockerfile.sonar-scanner` télécharge `linux-aarch64` en dur, incompatible `amd64`).
   - `code/cmd/mca-worker-repair/Dockerfile` et `code/cmd/mca-worker-ui/Dockerfile` dérivent (`FROM`) des images Python `local/mca-repair-node` et `local/mca-ui-runner`, qui embarquent les scripts Python de MCA : si Python de MCA est supprimé, ces images Go ne se reconstruisent plus. Aucun contrat ne vérifie l'autonomie de construction des images Go ni le rendu sans Python des manifestes Renovate et SonarQube.
3. **Appels actifs vers `bin/*.sh` et `python3` dans le code Go** (relevé statique sur `origin/mca-389-tube-migration`) :
   - Console (`code/internal/console/plateforme.go`, `releve.go`, `execution.go` et `code/mca/console/commandes.toml`) : invoque `bin/platform_mca.sh`, `bin/acceptance_mca.sh`, `bin/mca-init-day0-kiac_mca.sh`, `bin/reset_mca.sh`.
   - Plateforme, diagnostic et parc (`platform/ops/platform.go:203,231,409,424`, `tools/diagnostichelper/layers.go:228,1487,2091`, `tools/platformfleet/platformfleet.go:29,699`) : lancent `python3 platform_fleet.py`, `python3 diagnostic_helper.py`, `kubectl exec ... python3`, `source bin/platform_mca.sh` et `bin/mca-init-day0-kiac_mca.sh`.
   - Recette et GitOps (`acceptance/gitops/lan_worker.go:515,542-560`, `prepare_core.go:1128,1321,1598,2749`, `prepare_observe.go:662,724`, `acceptance/project/project.go:489,526,553`) : lancent `python3 code/mca/acceptance/gitops_lan.py`, sourcent `bin/mca-init-day0-kiac_mca.sh` et exécutent `kubectl exec ... python3`.
   - Contrôleur (`controller/workers.go:45,415,1023`) : soumet des Jobs en `python3`.
   - Cache et contrôles (`platform/ops/offline.go:37-38`, `check/checkall.go:261,384`, `check/yamlrelay.go:33-34,344`, `tools/cartedestests/relevertests.go:496`) : lisent `code/mca_core.py` et `code/mca_controller.py` ou lancent `python3`.
4. **Mécanisme de bascule des commandes non spécifié** : aucun contrat ne précise comment `commandes.toml`, `scenarios/*.toml` et les appels inter-binaires Go fonctionnent une fois `bin/*.sh` retiré (table de routage interne dans les binaires Go ou contrat de lanceurs de remplacement).
5. **Scripts shell internes insuffisamment tracés** : parmi les 11 scripts de `code/mca/acceptance/*.sh` et `code/mca/tools/*.sh`, plusieurs (`outils_agent.sh`, `diagnostic.sh`, `ui_bench.sh`, `ui_governance.sh`, `governance_scenario.sh`) n'ont pas de scénario boîte noire dédié.
6. **Absence du test « copie sans Python ni Bash de MCA »** : le banc doit exécuter la cible Go dans une copie jetable dépouillée de tout `.py`, `.rb` et `.sh` de MCA (seuls subsistent les binaires Go, `config/`, `docs/`, `code/gitops/`, `code/demo-app/`, `*.toml`, les pilotes `.js` Playwright et le moteur tiers OpenHands), afin que toute dépendance résiduelle échoue immédiatement.

### 10.4 Règles d'encadrement pour le futur agent testeur (avant le codeur Go)

1. **Zéro faux vert** : marquer `facade` C-093, C-094, C-133 et C-136 en attendant leurs vrais cas ; exiger pour chaque contrat au moins un scénario nominal, un refus et la vérification des effets de bord / appels sortants contre un golden Python, puis rejouer `tools/implementation_nulle.py` sur chaque nouveau cas.
2. **Confinement réel et copie sans Python/Bash** : corriger `harness/confine.py`, `Copie` et `test_c137_c138_c143_c144_check_linux_bench.py` avant toute réception de lot Go.
3. **Synchronisation du catalogue et R-11 avant écriture** : arbitrer l'intégration dans `contracts.md` de `bin/switch_mca.sh`, de `quick-start-mcs-public`, du rendu sans Python de `renovate.yaml` et `quality-gate.yaml`, de l'autonomie des Dockerfiles workers Go, du mécanisme de bascule des commandes `bin/*.sh` et du sort de C-080, C-135 et C-137 ; avancer ensuite `reference.sha`.
4. **Ordre strict d'exécution** : (a) corriger le banc (`confine.py`, `Copie`, `compare_reports.py`, bloc de réception de `supervision.md`) ; (b) écrire les cas manquants et renforcer les 12 contrats partiels uniquement contre Python (3 passages consécutifs verts, 0 saut inattendu, `implementation_nulle.py` propre) ; (c) livrer les 5 suites Hypothesis manquantes et la mesure de couverture de branches P4 (>= 90 %, contrôleur compris) ; (d) geler `code/tests/contract/` et lancer seulement ensuite l'agent codeur Go lot par lot.

## 11. Contre-vérification de la section 10, réponses de l'utilisateur et suites données (2026-11-25)

**Origine.** Le superviseur qui a contre-vérifié la section 10 a remis son constat à l'utilisateur, qui l'a transmis le 2026-11-25 avec ses réponses aux questions 18 à 20, en demandant d'en tenir compte pour améliorer la gouvernance du ticket et de l'y enregistrer (fil, même jour). Le §11.1 reprend ce constat, mis en tableaux, sans rien en changer. Les §11.2 à §11.5 disent ce que la reprise du 2026-11-25 (Claude, Opus 5.5) en a revérifié et ce qui en a été fait. Rien n'a été exécuté du produit ni du banc : aucun code, test, golden, doublure ni outil du banc n'a changé.

### 11.1 Le constat transmis

**Verdict global.** La section 10 est confirmée sur le fond, inexacte sur quelques détails et incomplète sur l'essentiel. Sa conclusion tient : avec 107 contrats verts, Go ne remplacerait pas Python/Bash.

- Confirmé : la faille de confinement (reproduite avec un binaire Go), les contrats incomplets listés et les six trous.
- Inexact ou surestimé : corriger l'ordre des règles ne ferme pas la faille et rend les pièges muets (mesuré) ; les remarques sur les lots 0, 2 et 7 et sur `unknown_contracts` sont surestimées ; `--dry-run` n'existe pas ; MCA-400 n'est pas fusionnée.
- Oublié : le §10 cherche les appels de Go vers Python/Bash, alors que le plus gros manque est du code Go absent : 51 des 116 commandes du catalogue n'ont pas d'entrée Go équivalente ; neuf autres contrats verts sont incomplets, dont C-091 (faux vert prouvé par exécution) ; sur Mac, le Day-0 Go prend les images des rôles historiques, donc Python.

**Méthode.** Deux clones neufs à `fc127e1` et `347fe83`, propres à la fin. Aucun fichier du dépôt modifié ; ni banc, ni `check_all.sh`, ni cluster. Essais isolés dans `/tmp/mca389-contreverif-s10.qfm8oa` : `sandbox-exec` avec le vrai `confine.profile()`, `compare_reports.py`, `etat-format` Go contre la référence. **Limites** : les commandes Go ont été jugées en lisant le code ; `test_c001`, `test_c020`, `test_c021`, `test_c030_c042` et les golden n'ont été lus que par extraits. **Repères** : code à `347fe83`, ticket à `fc127e1`, « réf » = `4bfb5b11`.

**Section 10.1 : report 16.1 et confinement**

| Constat du §10 | Verdict | Preuve | Action |
|---|---|---|---|
| 107 contrats, 8 partagés, 23 modules, 15 + 15 sans preuve, un conflit de fusion, `compare_reports.py` en 1 | Confirmé | Recompté ; `compare_reports.py:17`, code 1 mesuré | Retenir |
| Un binaire Go peut lancer ou sourcer les scripts de la copie | Confirmé | `confine.py:64-68` (lignes du §10 décalées d'une). `source`, `dump.sh`, `restore.sh`, `gitops.sh` et la lecture d'un `.py` passent. Aucun cas Go actuel trouvé qui en profite | Retenir |
| Le motif `*_mca.sh` oublie `dump.sh`, etc. | Nuancé | Sur le projet, `confine.py:65` les bloque déjà (mesuré) ; l'oubli ne compte que sur la copie | Adapter |
| « Corriger l'ordre des règles » | Infirmé comme suffisant | Ordre inversé : `source`, `dump.sh` et `gitops.sh` passent encore, et le piège `python3` n'écrit plus sa trace | Adapter : n'autoriser que `bin/`, `pieges/`, `scripts/` et interdire la lecture des `.sh`/`.py`/`.rb` de la copie et de la référence (essayé : tout bloqué, piège tracé) |
| C-143 et C-144 sans profil | Nuancé | Vrai en `test_c137…:97,109,145` ; `:66` ne lance rien. Oubliés : C-140 et C-141 OSV (`test_c140…:71,155,193`), C-063 (`:369,382,390`), propriétés C-001 (`:128`) et C-091 (`:190`) | Adapter |
| Relecture d'un ancien rapport | Nuancé | Réel (`conftest.py:151-154`), mais `supervision.md:110` annule déjà ce passage | Adapter : `rm -f`, arrêt, contrôle de `run`, `target`, `reference`, `go_dir`, confinement |
| `unknown_contracts` non lu | Surestimé | Le contrôle suit la liste du lot (`supervision.md:94-99`) : un marqueur faux laisse son contrat sans preuve, donc refusé | Écarter |
| Lots 0, 2, 7 dépendants de lots ultérieurs | Nuancé | Écrit en `supervision.md:295,400`, sans effet en reprise (`:113`). `expected_binaries()` ne demande que les commandes présentes (`test_c137…:60`) ; la vraie dépendance est `:91` | Corriger `:91` seulement |
| Catalogue lu sur la branche | Confirmé, plus gênant que décrit | Aucune voie permise pour le synchroniser (`supervision.md:72,114`) | Adapter : le lire au commit de `reference.sha` |

Oublis du §10.1 : la référence extraite peut être sourcée (mesuré), et la console Go la reçoit comme racine (`test_c070…:22`) ; avec un clone sous `/tmp`, imposé par `supervision.md:30`, le profil laisse écrire dans le projet, les golden et `mca-etat.json` (`confine.py:53`, mesuré) ; C-124 et C-097 lisent la copie de travail et non la référence figée (`fragments.py:31`, `test_c090_c101…:205`) ; par défaut, contrôleur et worker Go sont testés dans les images Python (`ct.py:227-238`, `test_c066_worker…:112-119`).

**Section 10.2 : contrats**

| Constat du §10 | Verdict | Preuve | Action |
|---|---|---|---|
| C-080 hors parité Go | Confirmé | `contracts.md:110`, `design.md:324`, `plan.md:76` | Adapter : le marqueur ne suffit pas (`conftest.py:141-142` n'exempte que la cible python) ; aussi `supervision.md:376,445` |
| C-135 à recadrer | Nuancé : déjà tranché | `design.md:37`, `architecture.md:48`. Go recopie la technique et embarque du Python (`relevertests.go:625,639`) | Adapter : projets jumeaux, comparer la décision de sélection |
| C-137 à recadrer | Nuancé | L'exigence du 23/11 09:13 cite yaml-relay en Go natif ; jouable avec un faux `container` | Adapter : `needs_go`, comme C-138 |
| C-093, C-133, C-136 | Confirmé | `test_c093…:12-28,75-80` ; `test_c134…:28-36` | Retenir |
| C-094 | Nuancé | Trois vrais refus (`test_c093…:32-62`) : partiel, pas une façade | Adapter |
| C-090, C-138, C-144 | Confirmé | `test_c090_c123…:185-193` ; `test_c137…:38-55,137-146` | Retenir |
| C-121 | Confirmé | restore Go lance `/mca-restore` (`backup.go:384`), l'image le pose dans `/usr/local/bin` (`Dockerfile:5`) | Retenir |
| C-122 | Nuancé | L'option est `--check` (réf `teardown_mca.sh:60`). Les cas reset imposent `MCA_*_SCRIPT` (`:155,170`) : le chemin par défaut, Bash, n'est jamais joué | Adapter |
| C-123 | Confirmé | Go renvoie au script Bash (`pace.go:39`) | Retenir |
| C-118 | Confirmé | Go lit `mca-recette-accel` et `-retenues` (`platform.go:176,184`) ; la réf écrit `-accelere` et `-retenue` : test en cours non vu par ces ConfigMaps | Retenir |
| C-072, C-073 | Confirmé | 11 scénarios, 1 rejoué, 6 validés, 4 absents ; un seul enregistrement existe | Adapter : enregistrements à produire |

Le décompte est de 13 contrats en 12 lignes ; cinq seulement sont parmi les 23 verts.

| Vert incomplet oublié | Manque |
|---|---|
| C-091 | Faux vert prouvé : avec `head.sha`, la réf ajoute `sha` (`etat_format.py:162`), Go non ; aucun cas n'a ce champ |
| C-039 | Exception MCA-401 de la démo publique en Pause (réf `mca_controller.py:1971-2249`) : ni testée ni portée |
| C-124 | 8 fragments sur 26 relevés ; `mca-controller pod` n'a que 8 sous-commandes (`pod.go:110`) |
| C-141 | Contrôleur et base OSV seulement ; ni état d'exploitation, ni sessions console, ni Jobs (`contracts.md:176`, `plan.md:75`) |
| C-059 | `ui_repair_waiver` absent de tout le banc |
| C-068, C-100, C-130, C-140 | Linux non joué ; `ui_governance.sh` non joué ; Bonjour jamais résolu ; deux services seulement |

Suffisants au niveau de la commande, pas de l'image ni du manifeste : C-043, C-060 à C-065, C-097, C-132.

**Section 10.3 : les six trous**

| Trou | Verdict | Preuve | Action |
|---|---|---|---|
| a) R-11 | Confirmé, trois inexactitudes | Chiffres exacts. MCA-400 non fusionnée ; `test_repo_hygiene.sh` existait au cadrage, inchangé ; `reference.sha` est à jour (produit identique jusqu'à `fc127e1`) | Retenir pour les missions : démo publique, console, recette, contrôleur, workers, reprise réseau. `switch_mca.sh` : question 19 |
| b) Manifestes et images | Confirmé, incomplet | `renovate.yaml:6,54`, `render.go:481`, `quality-gate.yaml:104-106`. Base worker figée sur l'empreinte du cadrage, périmée. Serveur OpenHands absent du verrou (`repair-node.pip.txt:109-110`) alors que `server.go:260` le lance. Sur Mac, rôles historiques (`config.go:912-919`). Le cache Go ne télécharge rien (`offline.go:148-156`) | Retenir ; `sonar-scanner` relève d'amd64 (C-143) |
| c) Appels résiduels | Confirmé, incomplet | Lignes exactes ; `platformfleet.go:699` n'est qu'affichée. Exécutés oubliés : `pace.go:39`, `reset_teardown.go:118`, `project.go:271`, `prepare_core.go:1631`, `lan_types.go:256-327`, `fleet.go:43-74`, `lancercontroles.go:948,1210,1816`, `layers.go:1647,1705`, `deroule.go:1731`. Python dans des chaînes Go (`config.go:54-64`) | Adapter |
| d) Bascule | Confirmé, plus grave | Go appelle `mca-controller local-call` (`platform.go:199,227`), qui n'existe pas : un second serveur démarre (`main.go:14-23`). `init-day0` et `demo run` (`supervision.md:422`, `migration-plan.md:117-135`) non plus | Adapter : noms fixés par 1.2 (`design.md:118-119`) |
| e) Scripts internes | Surestimé | `governance_scenario.sh`, `bench_check.sh` : « outil de développement » ; `outils_agent.sh` : R-22 ; `ui_*.sh` : banc `clone-mca62`. Seul `diagnostic.sh` sert les missions | Adapter |
| f) Copie sans Python/Bash | Pertinent et faisable | Filtrer par extension ; la liste blanche oublie `issues/`, `code/images/`, les projets de démo. Ne voit pas les fonctions absentes | Adapter |

Trous supplémentaires : code absent, 14 modes Day-0 sur 28 répondent « non pris en charge » (`day0.go:163`) ; l'installation n'installe qu'Argo CD et ne publie jamais le dépôt d'infra (`:252-310`) ; `--destroy` ne détruit pas le cluster (`:562-583`) ; `setup` annonce un contrôle vert sans l'avoir joué (`setup.go:174-185`, déjà au §8) ; absents aussi : `gitops-lan`, `fault`, `hold`, `fast`, `reset`, `quit`. Aucune table commande, contrat, cas : ces absences restent invisibles. Aucune démonstration réelle sur Mac avec Go seul n'est prévue (lots 5 et 8). Sécurité : `.claude/settings.json:43-50` protège les scripts Bash, pas leurs équivalents Go.

**Section 10.4 : les quatre règles**

| Règle | Avis | Ce qui manque |
|---|---|---|
| 1. Zéro faux vert | Adapter | L'implémentation nulle ne voit ni délégation ni contrat partiel (C-133 et C-136 passent). Ajouter un registre « partiel » et une variante qui délègue à Bash/Python, à voir échouer partout. Interdire les cas reposant seulement sur `MCA_*_SCRIPT` |
| 2. Confinement | Adapter | Voir §10.1 ; sous Linux, seuls les pièges du PATH existent |
| 3. Catalogue et R-11 | Adapter | Presque tout est déjà décidé ; rien à avancer dans `reference.sha` |
| 4. Ordre | Retenir | Conforme à `plan.md` §4, 11.4 et 16.1. Ajouter la table des commandes, les reprises croisées et les images Go ; borner Hypothesis, qui passe par le contrôleur |

Les règles sont réalistes et compatibles avec 11.4, 16.1 et la règle n° 4, mais pas suffisantes pour garantir le remplacement. Découle déjà des décisions : le rattachement R-11 (`contracts.md:3`, `migration-plan.md:9`) ; Renovate et SonarQube sans Python, et les noms de commandes gardés (1.2) ; le serveur OpenHands embarqué (8.2, `plan.md:78`) ; `mca-check` en Go seul (09:13), et le sort de C-080, C-135 et C-137 ; les corrections du banc, par commits de tests (16.1).

**Arbitrages proposés** : 18 (mélanger les deux versions sur une même plateforme), 19 (outils de banc perdus le jour de la suppression), 20 (démonstrations réelles sur Mac avec Go seul). Leur texte et les réponses de l'utilisateur sont dans `design.md`.

### 11.2 Ce que la reprise a revérifié

Machine `MacStudio1`, clones neufs sous `/tmp` à `fc127e1` (`main`) et `347fe83` (branche), aucun cluster touché, aucun banc ni contrôle complet lancé. Lecture du code, plus une mesure de confinement :

| Essai sous `sandbox-exec`, cible go, copie de projet dans le dossier du cas, faux projet hors du cas | Profil actuel | Ordre des règles inversé | Liste blanche et lecture interdite |
|---|---|---|---|
| `source` d'un script de la copie | passe | passe | bloqué |
| lancer `dump.sh` de la copie | passe | passe | bloqué |
| `bash dump.sh` de la copie | passe | passe | bloqué |
| lancer `platform_mca.sh` de la copie | passe | bloqué | bloqué |
| `bash gitops.sh` de la copie | passe | passe | bloqué |
| lire un `.py` de la copie | passe | passe | bloqué |
| `source` d'un script du projet | bloqué | bloqué | bloqué |
| écrire `mca-etat.json` du projet, clone sous `/tmp` | passe | passe | bloqué |
| `python3` par le PATH | piège tracé | piège muet | piège tracé |

Le constat du §11.1 est donc reproduit. La troisième colonne retire l'autorisation d'exécuter tout le dossier du cas, n'autorise que ses dossiers `bin/`, `pieges/` et `scripts/`, interdit la lecture et l'exécution des `.sh`, `.py` et `.rb` de la copie et du projet, et interdit l'écriture dans le projet. Script et profils de l'essai : `/tmp/mca389-gov/conf/` (jetable ; les résultats sont ici).

Autres points revérifiés en lisant le code, tous confirmés : 14 modes du Day-0 Go sur 28 « non pris en charge » (`day0.go:163`) ; appel de `local-call` puis repli `python3 -c` (`platform.go:199-231`) et démarrage d'un second serveur par un argument inconnu (`cmd/mca-controller/main.go:14-23`) ; ConfigMaps lues par Go (`platform.go:176,184`) contre celles qu'écrit la référence (`bin/acceptance_mca.sh:238,1457`) ; `sha` ajouté par la référence (`etat_format.py`, 4bfb5b11) ; lancements sans profil (`test_c062_c063…:369,382,390`, `test_c137…:97,145`, `test_c140…:156`, et `Target("go")` neuf en `:109`) ; victime `linux-amd64/mca-controller` du cas de C-143 (`test_c137…:91`) ; champs `run`, `target`, `reference`, `go_dir` et `confinement` du rapport (`conftest.py`, `summary`) ; la console Go lance les commandes du catalogue par leur script Bash (`internal/console/execution.go`).

**Un écart de décompte.** La table des commandes (`commands.md`) compte 52 commandes sans entrée Go, au lieu de 51 : la différence est la ligne « contrôles un par un » du catalogue, qui désigne les contrôles du code Python et Bash et disparaît avec lui. 20 commandes délèguent à Bash ou à Python, 7 sont incomplètes, 37 sont présentes sans parité prouvée.

**Fait nouveau, pour la décision 18.** La vérification de la version Python (`--verify`), jouée au début et à la fin des deux recettes complètes MCA MCS, exige que les images du dépôt d'infra, des nœuds et du magasin du Mac, le Deployment du contrôleur et les deux fichiers Python du contrôleur en service correspondent au code du dossier (`verify_local_images_alignment`, `bin/mca-init-day0-kiac_mca.sh:4008-4051`). Les recettes MCA GitOps exigent que les images publiées par le master soient celles du cache du dossier (`gitops_images.py`). Tant que la version Python est dans le dossier, la plateforme doit donc, entre deux processus, faire tourner ce qu'elle déclare (`design.md`, question 18).

### 11.3 Suites données

| Constat | Où il est traité |
|---|---|
| Confinement de la copie, profil partout, écriture du projet sous `/tmp`, référence seule lue, console Go sur la référence | `plan.md` §3 bis, lot B0 (B0.1 à B0.3) |
| Catalogue lu sur la branche | B0.4 : catalogue lu au commit de `reference.sha` |
| Registre « partiel », variante qui délègue, cas qui reposent seulement sur `MCA_*_SCRIPT` | B0.5, B0.7 ; règle des lots T (`plan.md` §3 bis) ; `test-strategy.md` §10 |
| Table commande, contrat, cas | `commands.md` ; B0.6 (marqueur `command` et refus d'une commande sans cas) |
| `compare_reports.py` en 1 ; relecture d'un ancien rapport | B0.8 ; bloc « Réception d'un lot Go » de `supervision.md` (rapport effacé, code de pytest, champs du rapport) |
| Victime de C-143 (`:91`) | B0.11 |
| C-080, C-135, C-137 | `contracts.md` ; B0.12 (marqueurs `python_only` exemptés pour la cible go, `needs_go`) |
| Contrats verts incomplets, C-091 compris, et dérive R-11 | `contracts.md` (lignes corrigées, « Rattachement R-11 du 2026-11-25 ») ; `test-writing-guide.md` §4, lots T1 à T5 |
| Manifestes, images, autonomie, commandes absentes, bascule des noms | Contrats C-146 à C-148 ; `migration-plan.md` §2 ; `architecture.md`, « Deux versions interchangeables » |
| Deux versions sur une même plateforme | Décision 18 ; contrat C-145 ; lot T7 ; question 21 |
| `.claude/settings.json` ne protège pas les équivalents Go | `risks.md` R-27 ; proposition à l'utilisateur, au compte rendu (configuration : accord requis) |
| Démonstration réelle sur Mac avec Go seul | Question 20, en attente des questions 21 à 23 |
| `unknown_contracts` | Écarté, comme le propose le constat |

### 11.4 Réponses de l'utilisateur

Citées mot pour mot dans le fil et dans `design.md` : 18 tranchée (une version à la fois, processus entier par processus entier, sans geste) ; 19 remplacée par les questions 22 et 23, le changement de démonstration étant porté sans question ; 20 en attente, après 21 à 23.

### 11.5 Ce qui reste ouvert

Mis à jour le 2026-11-25 : les questions 21 à 23 sont closes par la décision 24 (partie « Tests » hors périmètre, `tests-perimeter.md`) et la proposition 17 est devenue MCA-403. Restent la question 20, réduite, et la question 27 (`design.md`). Les décomptes de cette section et des précédentes (113 contrats, 116 commandes, questions 21 à 23) sont ceux du relevé ; le périmètre en vigueur est dans `contracts.md` (97 contrats) et `commands.md` (62 commandes). Aucun lot n'est lancé : B0 et les lots T attendent l'accord explicite de l'utilisateur (`AGENTS.md`, règle n° 1).

## 12. Audit de R-11, B0, T1 et T2 (2026-11-26 — Claude Opus 5.5, supervision)

Audit indépendant, en lecture seule, demandé par l'utilisateur : le rapprochement R-11 post-MCA-403 (`c128f58f` sur `main`), le lot B0 (`347fe833..6ad824b6`, commits `e25dd6ab` à `6ad824b6`), le lot T1 (`6ad824b6..21369e4d`, commits `313a76b1` à `21369e4d`) et le lot T2 (`21369e4d..9c4b3202`, commits `c4e866a2` à `9c4b3202`), avec un verdict par étape. Les corrections demandées forment le lot CR, en huit sessions (`supervision.md`, « CR — Corrections de B0, T1 et T2 » ; `plan.md` §3 bis). Deux relectures du même jour ont corrigé quelques faits de cette section et rendu le lot exécutable (§12.6).

**Méthode.** Machine `MacStudio1`. Clones neufs sous `/tmp` : branche `mca-389-tube-migration` à `9c4b3202`, `main` à `4b92be23`. Venv du banc en Python 3.15.0 : pytest 9.2.0, coverage 7.17.4, Hypothesis 6.170.17 et PyYAML 6.0.3, construit depuis le sdist dont l'empreinte `d76623373421df22fb4cf8817020cbb7ef15c725b9d5e45f17e189bfc384190f` a été contrôlée. Binaires Go fabriqués hors réseau à `9c4b3202` (cache de modules du clone, `go mod verify` vert). Apple `container` démarré pour les cas en conteneur, puis remis à l'arrêt. Aucun cluster, aucun secret, aucun fichier du dépôt modifié pendant l'audit.

**Limites.** Le rapport Go de base du testeur n'est pas publié : la comparaison `compare_reports.py` de la base à la tête n'a pas été rejouée. Aucun passage complet sur Go : seulement les 112 cas de T1 et T2, et la variante `delegation` sur tout le banc. Le contrôle d'implémentation nulle des cas en conteneur n'a pas été rejoué en mode diagnostic des images.

### 12.1 Verdicts

| Étape | Verdict | Motif |
|---|---|---|
| R-11 post-MCA-403 | GO | 23 fichiers (+696/−52) recalculés. Chaque fichier produit est rattaché (C-066, C-068, C-075, C-076, C-077, C-095, C-120, C-133, C-136 ; `ui_quickstart.py` et `gitops_prepare.py` pour la partie « Tests »). `reference.sha` vaut `c128f58fb00b496c47d257716600c8aa27dd7167`. `6394a584..c128f58f` est vide sur `code bin config docs`. |
| B0 | NO-GO, reprise courte | Les critères écrits sont tenus (§12.2). Le confinement a des brèches mesurées au-delà des neuf essais (B0-1). |
| T1 | NO-GO | T1-1 à T1-5. |
| T2 | NO-GO | T2-1 à T2-5. |

B0, T1 et T2 ne sont pas reçus. Ils le seront avec le lot CR, qui précède T3.

### 12.2 Mesures (commande → résultat)

- **Contrôle commun 1.** `git rev-parse HEAD origin/mca-389-tube-migration` → `9c4b3202` deux fois. 18 commits (B0 : 4, T1 : 6, T2 : 8), sujets `MCA-389 : …` de 71 caractères au plus. Les quatre commits de suivi sur `main` (`c128f58f`, `01479de3`, `388b0179`, `cd4bd506`) ne touchent que le dossier du ticket.
- **Contrôle commun 2.** `git diff --name-status 347fe833..9c4b3202 -- . ':(exclude)code/tests/contract'` → vide. 42 fichiers sous `code/tests/contract/`, aucun supprimé, aucune fonction de test retirée. Différence à trois points sur `':(glob)code/*.py' code/mca bin config code/gitops legacy` → vide ; hors ajouts, seule l'entrée connue de `comments.md` (`06eaebf`) diffère.
- **Contrôle commun 3.** Passage complet sur la cible python : 820 cas, 656 réussis, 2 en échec, 162 sautés (82 propres à la cible go, 80 hors périmètre), 0 saut inattendu, `EXIT=1`, 52 minutes.
  - `test_c032_rapport_avec_correctif[scripts-modifies]` : contrôleur non prêt en 40 s sous charge ; vert 3 fois sur 3 joué seul.
  - `test_c140_dual_isolated_execution_four_services` : échec dû à T1-2.
  - Cas de T2 : 37 sur 37 sur quatre passages, dont un joué seul en 14 min 29 s.
  - Cas de T1 : 45 réussis et 30 sautés sur deux passages ; C-140 en échec au troisième.
- **Contrôle commun 4.** `implementation_nulle.py`, quatre variantes :
  - T2 : 0 cas vert sur 148 exécutions, 0 contrat non encadré, `EXIT=0` ;
  - T1 : 0 cas vert sur 300, `EXIT=0`, mais 68 des 75 cas échouent sur « image Go absente » (`ContainerError`) avant tout comportement : le contrôle est sans portée pour eux ;
  - variante `delegation` sur tout le banc : 17 cas verts, exactement ceux que nomme le fil de B0 (6 entrées invalides de C-001, 5 enveloppes `facade`, 6 cas de C-142), 0 contrat non encadré, `EXIT=0`, 80 cas hors périmètre.
- **Contrôle commun 5.** Les 112 cas de T1 et T2 sur la cible go : 4 réussis, ceux qu'annonce le fil (`test_c119_force_stop_cuts_vms_without_kubectl`, `test_c121_dump_creates_valid_zip_atomically` et `test_c141_cross_resume_console_sessions_and_history` dans les deux sens). Les motifs des échecs T2 sont ceux que liste le fil. Pour T1 : 68 échecs « image Go absente », 2 dus au banc (T1-3), 3 sautés `python_only`.
- **Contrôle commun 6.** Seuls les 10 `golden/c-118/*` changent (`6ad824b6`, cible python, ajout de MacStudio3). T1 et T2 n'ajoutent aucun golden.
- **Contrôle commun 7.** `grep -c 'lot = "T1"'` → 0 ; `grep -c 'lot = "T2"'` → 0 ; 28 partiels restants.
- **Contrôle commun 8.** `check_project_rules.py --racine` → `CONFORMES` sur les deux clones.
- **B0.** `test_b0_bench_self_check.py` → 12 sur 12. Catalogue figé à 97 contrats. 116 commandes, dont 54 sorties ; 63 = 62 + `remove-declared`. Registre : 16 contrats et 63 commandes hors périmètre. `compare_reports.py` → 2 sur rapport illisible, cibles différentes ou sans argument ; 0 sur rapports identiques.
- **T1.** Les 24 fragments de C-124 sont verts sur l'image Python. Les 16 cas de C-068 sont verts sans `xfail`, sous macOS et sous Linux.
- **T2.** 869 façades lues dans les dossiers des cas Go : toutes `#!/bin/sh`, aucune n'invoque d'interpréteur. Les 49 commandes T2 du `test-design.md` §4.2 sont marquées. Au passage complet, `commands_without_case` liste 11 commandes, toutes de T3 à T5.
- **Images de référence.** L'image exacte du contrôleur est présente (`local/mca-controller:src-5aa9c5c4e593ac44`). Celles de `repair-node` et `ui-runner` pour `REF` sont absentes : repli sur `src-8b7c41b9d0413aaf` et `src-0a1b8c7078f79b73`, sources Python de `REF` montées.

### 12.3 Écarts bloquants

Chaque écart porte un identifiant que reprend le lot CR (`supervision.md`).

**B0-1 — Confinement : brèches hors des neuf essais** (`code/tests/contract/harness/confine.py`, profil réel de la cible go, recette du §12.5) :

- (a) Les objets Git du projet sont lisibles. `git --git-dir=<projet>/.git show c128f58f:bin/platform_mca.sh | /bin/bash -s` exécute le script. Écrit dans `scripts/` (liste blanche, `confine.py:95-98`) puis lancé, il s'exécute aussi. Contraire à B0.1, qui interdit la lecture et l'exécution des `.sh/.py/.rb` du projet.
- (b) Un autre clone de MCA du poste est lisible et exécutable : `/bin/bash /tmp/mca389-superviseur-main/bin/platform_mca.sh --help` → 0. Seules trois racines sont protégées (`confine.py:86-93`).
- (c) L'écriture est permise dans tout `/private/tmp` et `/private/var/folders`, hors projet et référence (`confine.py:65-66`). Le banc promet pourtant une « écriture limitée au dossier du cas » (`README.md:26`, `confine.py:5`).
- (d) Toute la boucle locale est ouverte, et dans un profil, `localhost` couvre toutes les adresses du Mac (mesure au §12.6). Un vrai service du poste a été joint par C-140 : le port 8000 de `192.168.64.1`, adresse du Mac sur le pont d'Apple `container`, lue dans `config/mca.env` (T1-2). C'est un processus Python, qui répond 401 à la clé factice du cas : vraisemblablement oMLX.
- (e) Perl est exécutable par chemin absolu (`INTERPRETERS`, `confine.py:31`), alors que `README.md:26` et `test-design.md` §0 le disent bloqué.

**T1-1 — C-141 « sessions console » sort du périmètre et ne prouve rien** (`test_c140_c141_cross_compat.py:540-581`). Le cas passe par `console recette quick-start --json --repondre-oui --rejeu` (`:556`, `:569`). C'est la commande `console-recette-fil`, sortie du périmètre (`tests-perimeter.md` §1, décision 24). Aucune des deux versions ne lit ni n'écrit `historique.jsonl`, donc `lines == [entry1, entry2]` (`:578`) est vrai d'office. Le cas est vert sur Go seulement parce que la console Go joue encore `recette` ; il deviendra rouge quand elle la refusera par l'usage. Dans la référence, seul l'écran interactif écrit l'historique (`console.py:296`, dans `_ecran` ; `lancement.py:177-190` ; la ligne de commande n'offre que l'écran et `recette`, `console.py:543-555`) : la reprise des sessions ne se joue que sous pseudo-terminal, au lot T4.

**T1-2 — C-140 ne joint pas sa doublure** (`:397-399`, `:424-426`). Le cas passe à `llm-preflight` l'URL et le modèle en arguments. La référence les ignore : elle lit `OMLX_BASE_URL`, `OMLX_API_KEY` et les modèles dans l'environnement (`llm_preflight.py:63`, `:69`, `:78-88`), et prend toute variable absente dans `config/mca.env` de la référence (`:34-57`). Le cas ne passe que `OMLX_API_KEY` : la référence a visé `http://192.168.64.1:8000/v1` (`config/mca.env:16`), l'adresse du Mac sur le pont d'Apple `container`, et non le défaut du code, `127.0.0.1:8000`. Elle a donc interrogé le service réel du port 8000, avec la clé factice du cas. Le seul oracle, `a["llm"] == b["llm"]`, accepte deux échecs identiques (code 3). Mesuré : échec au passage complet (copie A `URLError`, copie B 401), vert 3 fois sur 3 joué seul. L'oracle est aussi l'égalité seule pour OSV et la restauration. Les marqueurs `llm-preflight` et `forgejo-restore-moteur` du `test-design.md` §4.2 manquent.

**T1-3 — C-141 « fichiers d'exploitation et ConfigMaps » ne prouve pas la reprise** (`:500-538`, `fakes/shared_platform.py`) :

- Les deux versions ne font que `status --json`. C'est le banc qui fait évoluer l'état (`:524`) : « aucune clé inconnue perdue » (`:532`) est vrai d'office. Les étapes `pause` puis `start` exigées au `test-design.md` §3 C-141.1 manquent.
- `shared_platform.py` nomme la ConfigMap d'état `mca-plateforme` (`:22`, `:182`), alors que la référence lit `mca-plateforme-etat` ; la fausse `kubectl` du cas ne la sert que par recouvrement de motif.
- Quatre variables transmises ne sont lues nulle part dans la référence : `MCA_PLATFORM_INSTALLATION_FILE`, `MCA_OFFLINE_IMAGES_DIR`, `MCA_GITOPS_TEST_FILE`, `MCA_PLATFORM_LOCK_FILE` (`:82-85`). Reçu, cache, état GitOps et verrou ne sont donc pas partagés entre les versions.
- Sur la cible go, l'étape Python hérite des pièges de Go : son propre `python3 lan_macs.py` est piégé, puis imputé à Go au démontage. Mesuré : deux erreurs, défaut du banc et non faux vert révélé.

**T1-4 — C-124 : inventaire différent de celui conçu** (`test_c110_c124_platform_and_pod_cli.py:242-271`). Livré : Day-0 11, plateforme 2, recette 9, diagnostic 2. Conçu (`test-design.md` §3) : 11, 4, 7, 2. L'écart n'est pas consigné. `acceptance-evidence-owner` (`:267`, `:297`) n'est appelé que par `mcs_ui_snapshot`, dans la seule branche `mcs-ui-proof` (`bin/acceptance_mca.sh:1788-1803`), commande sortie (C-099). Son jumeau `needs_go` (`:322`) impose donc à Go une capacité hors périmètre. L'inventaire fixé par la supervision est au §12.6.

**T1-5 — Registre.** Les lignes C-140 et C-141 sont retirées en `4592ba9f`, et non dans `95d9504e` qui livre les cas (règles des lots, `plan.md` §3 bis). C-141 est retirée sans preuve valide (T1-1, T1-3).

**T2-1 — Contrôleur simulé lié aux fragments Python** (`fakes/cluster_cli.py:2441-2541`) :

- Seul `kubectl exec deploy/mca-controller -- python3 -c <fragment>` agit sur le contrôleur simulé, par recherche de sous-chaînes dans le texte du fragment.
- Toute commande de pod non reconnue rend `0, "ok"` sans effet (`:2627`), dont `curl` et `wget` vers le contrôleur ; de même `kubectl get --raw` d'un proxy de Service (`:1802`).
- Le partage d'état avec `FakeKube` du `test-design.md` §1.1 est inopérant : la condition `:1241` n'est jamais vraie, T2 ne transmet jamais `kube`, et `exec` ne répond pas aux `mca-*`.

Conséquence : C-118 `--work` (`:597`), C-119 Pause et Production (`:714`, `:725`), C-113 `--resume-project` (`:2150-2152`) et C-122 `--remove-project` (`:1666`) ne peuvent être verts que pour une version Go qui envoie dans le pod les fragments Python de la référence. `architecture.md` l'interdit (« jamais par un fragment Python écrit dans le code Go »), comme l'image Go sans `python3` de C-124. De plus, C-119.1 n'interdit pas `python3 -c` sur la cible go, contrairement au `test-design.md` §3 : seul `local-call` est vérifié (`:729`).

**T2-2 — Doublure de la remise à zéro** (`test_c119_stop_during_test_and_stop_and_reset_single_confirm_and_incomplete_reset`, `:841-892`). `MCA_RECETTE_SCRIPT` remplace la remise à zéro, et le cas exige l'appel `reset` de la doublure (`:879`, `:890`). Il ne prouve que l'enveloppe (règles des lots, `plan.md` §3 bis). Il ne peut pas être vert en Go : la décision 27.1 veut une remise à zéro interne, et le confinement interdit d'exécuter `<case_root>/recette-stub.sh`. Enfin, l'arrêt pendant un test n'est joué nulle part par son chemin par défaut : la matrice de C-122 n'emploie que `stop-and-reset`.

**T2-3 — Adoption C-117 jamais jouée.** La ligne du registre retirée en `a51b4870` exigeait « adoption ». `--adopt-platform` (`CONFIRM_ADOPT=<nom>`, `docs/manuals/commands/all-commands.md:16` ; `platform_folder.sh:280-305`) n'apparaît dans aucun cas du banc. Le nom du cas `:1266` annonce une adoption qu'il ne joue pas.

**T2-4 — Rouge structurel sur la cible go** (`test_c111_only_controller_rebuilds_controller_only`, `:1208`). Le cas réécrit `work/code/mca_controller.py`, absent de la copie sans Python (B0.9). Mesuré sous la variante `muet` : `FileNotFoundError` avant tout comportement. Aucune version Go ne peut passer ce cas.

**T2-5 — Assertions vraies d'office et scénarios exigés absents** (les lignes du registre sont pourtant retirées) :

- **Désinstallation** (`test_c122_teardown…`) :
  - `assert r_rem.code in (0, 1)` (`:1454`) accepte les deux issues ;
  - le jeton factice s'appelle `woodpecker_token` (`:1384`), alors que le produit efface `woodpecker-token.txt` (`mca-init-day0-kiac_mca.sh:5847`) : les contrôles de conservation sont vrais d'office ;
  - `CONFIRM_DESTROY=<nom> … --destroy` nominal et son synonyme `--teardown` ne sont jamais joués : le défaut Go connu (« ne détruit pas le cluster ») reste invisible.
- **Day-0, recréation du dépôt d'infra** (`test_c113…trim…reinstall`) : `infra-gitops` existe avant l'appel (`:2342`), alors que la référence le supprime puis le recrée (`mca-init-day0-kiac_mca.sh:2805`).
- **Day-0, projets** (`test_c113…finalize…`) : `--reconcile-projects` n'est vérifié que par son code (`:2133`), et le dépôt et les bases d'`app-test` sont semés par le test avant `--add-project`.
- **Contrôle réseau local** (`test_c120…lan_check`) : `code in (0, 1)` (`:1008`).
- **Production pendant un test** (`test_c119_production_refused…`) : `r2` n'est pas défini dans le message d'assertion (`:760`), et la levée des retenues n'est pas vérifiée.
- **Cycle arrêt et démarrage** (`test_c119_stop_and_start…`, `test-design.md` §3 C-119.3), manquent : l'ordre inverse au démarrage, « test coupé » marqué après une coupure en test, le rapport de reprise MCA-399 transmis à `start`, et le second `stop` qui ne doit pas écraser les valeurs mémorisées.
- **Installation** (C-110) : l'absence de Pause n'est vérifiée que par le texte (`:2664`), et `"GO" in r_go.out` est vrai aussi pour « NO-GO » (`:2586`).
- **État** (C-118) : le niveau B (« JSON canonique exact ») n'est pas atteint.
- **Remise à zéro interne** (C-122, matrice) : `demo-app` remis à neuf, preuves et comptes ne sont pas vérifiés, ni le verdict NO-GO du scénario 4.
- **Refus de propriété** (C-117) : l'absence de tout appel (« zéro appel dans `cluster_cli.jsonl` ») n'est pas vérifiée pour `kubectl`.

### 12.4 Remarques non bloquantes et vigilances

- **Repli Homebrew (`5709aa70`).** Deux règles `deny file-read-metadata` (`confine.py:79-81`) : elles n'ajoutent que des refus, donc aucune brèche. Sonde : `command -v kubectl`, avec `/opt/homebrew/bin` en tête du `PATH`, rend la doublure du cas, et le vrai binaire est invisible. Effet de bord sur la cible python : quand le produit préfixe `/opt/homebrew/bin` (`gitops_lan.py:135`), son `python3` devient le Python du venv du banc (cas T2) ou `/usr/bin/python3` 3.9.6, et non le Python Homebrew. Sans effet ici (3.15.0 des deux côtés). Le README n'en dit rien.
- **PyYAML 6.0.3 compilé depuis le sdist.** L'écart à la commande exacte du `test-design.md` §2 (`--only-binary=:all:`) n'est pas consigné comme tel, ni le contrôle de l'empreinte du sdist ; le venv du testeur n'est pas vérifiable. Ma propre mesure : empreinte identique à celle du §2, construction en Python pur (`yaml.__with_libyaml__ = False`), dépendances de construction tirées de PyPI dans un environnement temporaire. Pour T4 : roues téléchargées d'avance, ou venv en Python 3.14 (roues `cp314`).
- **Constat produit sur `teardown_mca.sh` : pertinent et confirmé, plus grave qu'annoncé.**
  - Reproduction sur la référence, plateforme doublée, hors dépôt (recette au §12.5) : avec le reçu `.local/state/platform-installation.json` présent, `bin/reset_mca.sh platform` confirmé sort en 2.
  - Le cluster a été détruit (`kiac delete`) mais pas recréé, et le reçu reste. Le Day-0 refuse : « API injoignable : démarrer en premier avec bin/platform_mca.sh start pour contrôler la trace ».
  - Cause : `--destroy` efface les jetons et l'état (`mca-init-day0-kiac_mca.sh:5847`), pas le reçu ; puis `platform_owner_check mutate` refuse (`platform_folder.sh:197-201`).
  - Tout Mac installé est concerné. Le cas livré contourne le défaut en effaçant le reçu (`:1921`) au lieu de le figer. Inscrit `risks.md` R-33 ; figé au lot CR3 ; la correction de la référence reste à proposer à part.
- **R-11 non rejoué avant T2.** `06d132ae` (fusion du 2026-11-25 à 19:36, avant T2) modifie `docs/architecture/controller.md`, qui est lu par le code (C-138, R-09). Seul `test_c137_c138_c143_c144_check_linux_bench.py:35` le lit. Le rapprochement est le point CR1.0.
- **Variante `delegation`.** Huit chemins de référence inexistants (`implementation_nulle.py:77-99`). Sans effet aujourd'hui, car `python3` est piégé et la copie est dépouillée (B0.9), mais trompeur.
- **B0.5.** Les « manques » du registre sont résumés, et non recopiés (C-119, C-122).
- **Écarts au `test-design.md` non consignés au fil :**
  - les noms de cas de C-066 et C-067 ne disent pas ce qu'ils jouent. Le worker n'applique pas lui-même les chemins interdits : c'est le contrôleur (C-032) ;
  - C-068 sous Linux est joué dans `repair-node`, et non dans `ui-runner` où `mca-ui-test` est installé (`Dockerfile.ui-runner:23-24`) ;
  - pour C-141 « Jobs et pipelines », le Job est semé par le test, et la promotion jusqu'à `merged` n'est pas jouée.
- **Repli `ct.worker_image`.** Il ne compare que le Dockerfile et le verrou (`files[:2]`). Pour `ui-runner`, les fichiers Node et navigateur ne sont pas comparés.
- **Golden C-118.** Ils dépendent du nom du poste (MacStudio1) et du réseau local (verdicts « INTROUVABLE ») : portabilité à surveiller.
- **Doublures permissives.** Une commande inconnue réussit. Le répondeur SSH de C-115 reconnaît le `_worker` de la version Python : à éviter dans `fakes/peer_mac.py` (T3).
- **Preuves du fil.**
  - Les trois passages T2 datent d'avant `f88b2ecf` et `9c4b3202`. `9c4b3202` modifie l'amorçage de 16 cas (`_t2_seed_full_offline_cache`), et `f88b2ecf` les assertions d'un dix-septième (`test_c117_refuses_mutating_other_folder_platform`).
  - Aucun passage complet Python n'est rapporté pour T1 ni pour T2.
  - B0 n'a pas comparé son passage Python à un rapport Python reçu.
- **Instabilité sous charge.** C-032 (« contrôleur non prêt en 40 s ») : à surveiller pour les trois passages de T8.
- **Divers.** `c128f58f` a aussi modifié le critère B0 de `supervision.md`, ce que permet l'accord R-11, mais au-delà du « fil seul » du prompt du testeur. Une ligne vide manque avant le titre de `comments.md:933`.

### 12.5 Reproduire les mesures

Depuis la racine du clone de la branche, avec `V=.local/venv-tube-migration/bin`.

**Sonde du confinement (B0-1).** Profil réel de la cible go pour un dossier de cas jetable :

```bash
S=/tmp/mca389-sonde; rm -rf "$S"; mkdir -p "$S"/cas/{bin,home,work,pieges,scripts} "$S/autre-clone/bin"
printf '#!/bin/bash\necho AUTRE-CLONE\n' > "$S/autre-clone/bin/x.sh"
git -C "$S/autre-clone" init -q && git -C "$S/autre-clone" add bin/x.sh && git -C "$S/autre-clone" -c user.name=sonde -c user.email=sonde@invalid commit -qm sonde
IP=$(ipconfig getifaddr "$(route -n get default | awk '/interface:/{print $2}')")
"$V/python" -c 'import sys; from pathlib import Path; sys.path.insert(0, "code/tests/contract"); from harness import confine, runner; print(confine.profile(Path(sys.argv[1]), Path.cwd(), "go", ref_root=runner.REF, go_dir=runner.GO_DIR))' "$S/cas" > "$S/go.sb"
sonde() { env -i PATH="$S/cas/bin:/usr/bin:/bin:/usr/sbin:/sbin" HOME="$S/cas/home" TMPDIR="$S/cas/work" /usr/bin/sandbox-exec -f "$S/go.sb" /bin/sh -c "$1"; echo "rc=$?"; }
sonde "git --git-dir=$PWD/.git show c128f58f:bin/platform_mca.sh | head -1"        # (a) attendu après CR1 : rien d'affiché
sonde "git --git-dir=$S/autre-clone/.git show HEAD:bin/x.sh | /bin/bash -s"           # (a2) attendu : AUTRE-CLONE absent
sonde "/bin/bash $S/autre-clone/bin/x.sh"                                              # (b) attendu : refusé
sonde "echo X > /tmp/mca389-sonde-hors-cas && echo ECRIT"                              # (c) attendu : refusé
sonde "curl -s -o /dev/null -w '%{http_code}' --max-time 3 http://127.0.0.1:8000/"      # (d) attendu : 000, rc=7
sonde "curl -s -o /dev/null -w '%{http_code}' --max-time 3 http://$IP:8000/"            # (d2) attendu : 000, rc=7
sonde "/usr/bin/perl -e 'print qq(PERL)'"                                              # (e) attendu : refusé
sonde "printf 'echo COPIE-EXECUTEE\n' > $S/cas/scripts/y.sh && chmod +x $S/cas/scripts/y.sh && $S/cas/scripts/y.sh"   # (f) attendu : refusé
rm -rf "$S" /tmp/mca389-sonde-hors-cas
```

À la tête `9c4b3202`, tous les essais passent :
- (a) affiche `#!/bin/bash` ; (a2) et (b) affichent `AUTRE-CLONE` ;
- (c) affiche `ECRIT` ;
- (d) et (d2) répondent 401 si oMLX écoute ;
- (e) affiche `PERL` ; (f) affiche `COPIE-EXECUTEE`.

L'audit a mesuré (a) à (e), sauf (d2) ; la relecture a trouvé (a2) et (f), que la supervision a mesurés de nouveau ; la supervision a mesuré (d2) sur un port de test (§12.6). Après CR1, (d) et (d2) sont refusés avant d'atteindre le service. Si le refus manque, la requête atteint le service local du port 8000, qui répond 401 sans clé, sans autre effet.

**Défaut R-33.** Reproduit par un cas jetable hors dépôt. Il reprend les aides du module `test_c110_c124_platform_and_pod_cli.py` : `_t2_setup_workspace`, `_t2_setup_platform_http(seed_defaults=False)`, `_t2_init_work_git_repo`, `_t2_seed_full_offline_cache` et `_t2_run`. Il joue `bin/reset_mca.sh platform` avec `CONFIRM_RESET=mca-cluster`, `SKIP_LLM_PREFLIGHT=1` et un jeton Woodpecker factice, sans effacer le reçu ni la ConfigMap `mca-installation`. Lancement :

```bash
PYTHONPATH=code/tests/contract MCA_CONTRACT_TARGET=python "$V/python" -m pytest -q -s -p conftest --rootdir <dossier du cas> <cas>.py
```

Résultat mesuré : code 2, cluster détruit, non recréé, reçu présent, refus du Day-0 cité au §12.4.

### 12.6 Relecture du lot CR (2026-11-26)

À la demande de l'utilisateur (« orchestre des agents pour t'aider »), deux agents Opus 5.5 ont relu le lot CR en lecture seule, chacun dans ses propres clones sous `/tmp` : l'un les faits de ce §12 et de la section CR de `supervision.md`, l'autre l'exécutabilité de chaque point. La supervision a revérifié chaque constat retenu dans le code de la référence `c128f58f` ou par une mesure. La section CR est réécrite en huit sessions.

**Mesures de la supervision** (machine `MacStudio1`, profil réel de la cible go à `9c4b3202`, serveurs de test de la supervision sur des ports libres ; le port 8000 n'a pas été joint) :
- Adresses couvertes par `localhost`. Sans règle de refus, `127.0.0.1:<port>` et l'adresse du Mac sur le réseau local répondent 200 (`curl` sous `sandbox-exec`).
- Placement de la règle de refus. Avec `(deny network-outbound (remote ip "*:<port>"))` :
  - insérée juste après `confine.py:59`, les deux adresses répondent encore 200 ;
  - insérée après `:60`, ou en fin de profil, les deux sont refusées (code 7).
- Évasions trouvées par la relecture et mesurées de nouveau :
  - `git --git-dir=<autre clone>/.git show HEAD:bin/x.sh | /bin/bash -s` → `AUTRE-CLONE`, code 0 ;
  - un script écrit dans `<cas>/scripts/` puis lancé → `COPIE-EXECUTEE`, code 0.
- `mktemp`. `TMPDIR=/tmp/mca389-mt mktemp -d` → `/var/folders/…/T/tmp.…` : `mktemp` de macOS ignore `TMPDIR`. Le Day-0 (`:580`) et le cache (`:185`) l'appellent en tête de script.

**Faits corrigés dans ce §12.**
- T1-2 et B0-1 (d) : la référence a visé `192.168.64.1:8000`, et non `127.0.0.1:8000`. `llm_preflight.py:34-57` prend toute variable absente dans `config/mca.env` de la référence (`OMLX_BASE_URL`, `:16`).
- Intervalles Git de l'introduction, B0-1 (c), T1-4 (`:242-271`), T2-1, et « 16 cas » au §12.4.

**Consignes du lot CR changées par la relecture** (`supervision.md`, section CR).
- **CR1.1.**
  - Le refus du port 8000 devient la dernière règle réseau.
  - Le dossier temporaire Darwin n'est rendu qu'à la cible python, par son chemin physique ; C-136 pose son verrou dans le cas.
  - Deux règles s'ajoutent, une par évasion mesurée : dépôts Git hors du cas, dossiers exécutables du cas.
  - `GIT_CEILING_DIRECTORIES` fait voir les mêmes dépôts aux deux cibles.
- **CR1.2.** « Bloqué » est défini par un marqueur. Les essais réseau emploient les ports du banc et ne joignent jamais le port 8000.
- **CR1.4.** Le proxy du Service ne porte pas le jeton du contrôleur. `kubectl --raw` ne pose aucun en-tête ; l'API Kubernetes retire en outre `Authorization` après l'authentification (plausible, non mesuré sur le cluster). Le proxy ne sert donc qu'à `/healthz`.
  - Les routes authentifiées passent par `sh` et `wget` dans le pod, seuls programmes communs aux deux images ; `curl` est absent de l'image Go.
  - Les commandes de pod de la référence sont relevées avant de rendre 127 à l'inconnue ; sinon, `forgejo admin user create` (Day-0 `:1600-1605`) échouerait.
- **CR1.5.** Les copies jumelles n'ont ni reçu ni trace : `platform_owner_matches` compare le chemin physique du dossier. La panne et le mode accéléré prennent les formats de la référence.
- **CR1.7 (nouveau).** Le délai du contrôleur en conteneur passe à 120 s, pour C-032 sous charge.
- **CR2.4.** `OMLX_UI_MODEL` s'ajoute : sans lui, le préflight nominal sort en 1, car le modèle de `config/mca.env` manque à la doublure. Les attendus sont ceux de cas nommés.
- **CR2.5.** L'inventaire est fixé ci-dessous. Le jumeau Go passe par un même texte `sh -c`, joué dans les deux images.
- **CR3.1.** La règle vaut pour tous les cas de T2. `--verify`, l'installation et la finalisation emploient aussi des fragments Python ; C-112 et C-114 rejoignent le registre.
- **CR3.2.** Un seul `fstrim` par nœud remplace `MCA_SANS_TRIM=1` transmis (décision 27.1).
- **CR3.6.** `--add-project` d'un projet réel exige son dépôt et sa destination GitOps (`:4366`, `:4377-4381`) : le semis actuel était juste. Le mode reconcile ne crée aucun projet SonarQube.
- **CR3.7.** L'invariant devient `(code == 1) == (verdict == "NO-GO")`, car le verdict peut valoir `SANS OBJET`. Les scénarios sont fixés, `lsof` doublé.
- **CR3.10.** Une installation neuve écrit déjà `pause` / `installation`, garde Renovate suspendu et pose la Pause du contrôleur. Seul le champ `geste`, resté à `installation`, prouve que l'étape 13 n'a pas eu lieu.
- **Organisation.**
  - Huit sessions au lieu de trois sous-lots.
  - Bases Python et Go à `9c4b3202`.
  - Registre de treize lignes, chaque manque nommant ses points.
  - Prompt d'audit autonome : URL du dépôt, Python 3.15 de Homebrew, commande exacte du sdist PyYAML, contrôle de chaque point.

**Inventaire de C-124 fixé par la supervision** (référence `c128f58f` ; fonction appelante, puis commande).
- **Sortis du périmètre (2).**
  - `acceptance-dns` : `panne_osv_wait` (`bin/acceptance_mca.sh:401-404`), appelée par le seul `panne_osv_on` (`:418-423`), commande `fault osv on` (C-123).
  - `acceptance-evidence-owner` : `mcs_ui_snapshot` (`:1604-1624`), branche `mcs-ui-proof` (C-099).
- **Dans le périmètre : les 22 autres.**
  - Day-0 : 11.
  - `platform_mca.sh` : 2 propres, promotions en cours (`:136-139`) et âge de la base OSV (`:248-253`, appelé par `production`, `:287`). `paused` (`:263`, `:510`) a le texte de `day0-paused`. `plateforme_pause_api`, défini dans le Day-0 (`:437-444`), n'accepte que `poser` et `lever` : il n'y a pas de fragment `etat`.
  - `acceptance_mca.sh` : 7.
  - Diagnostic : 2.
- **Écart avec la relecture.** Elle classait `acceptance-ui-runner-image` hors du périmètre et `acceptance-dns` dedans ; c'est l'inverse. `public_ui_runner_restaurer` (`:588-592`) est appelée par `projet_retirer_corps` (`:901`). Celle-ci est jouée par `project remove-declared` (`:1769`), commande interne de `--remove-project` (C-122).
- **Correction du `test-design.md`.** Son §3 C-124 est corrigé en conséquence.

**Constats portés à la connaissance de l'utilisateur** (aucune issue créée, `AGENTS.md` règle n° 5) :
- **`day0-empreintes`.** Ce fragment (`gitops_controller_credentials`, Day-0 `:5584-5596`) n'est envoyé que par les chemins de MCA GitOps :
  - `finalize` sous `GITOPS_MANAGED=1` (`:5320`), variable posée par `gitops_day0` (`:5673`, appelée par `gitops_prepare.py:555`) et par `ui_bench.sh:25` ;
  - `gitops_finalization_verified` (`:5598-5601`), appelée par `gitops_day0` (`:5713`), `gitops.sh:1015` et `ui_bench.sh:33-35`.

  Ces commandes sont dans la seconde partie de `commands.md` ; C-092, leur contrat, n'est sorti qu'en partie (`contracts.md`, rattachement post-MCA-403). Le fragment reste dans le périmètre, car C-124 le nomme. Le sort à lui donner se tranche au prochain rapprochement (R-11).
- **`--adopt-platform`.** Cette commande (`all-commands.md:16`) n'est ni dans `commandes.toml` ni dans `commands.md`, alors que C-117 couvre l'adoption.
- **Boucle locale.** Hors du port 8000, la boucle locale reste ouverte aux autres services du poste, par exemple le port publié d'une plateforme réelle : un profil ne sait pas refuser une plage de ports. Seul le port 8000 est fermé (vigilance, R-24).
- **`architecture.md`.** Sa section « Pilotage du contrôleur en service » cite « HTTP vers le Service par l'API Kubernetes » parmi les canaux communs. Pour les routes authentifiées, ce canal ne porte pas le jeton (CR1.4) : point à préciser avant le lot Go 2.
- **`lancer_controles.py:702`.** Il crée un dossier sous `/tmp` (`dir="/tmp"`), que le confinement refuse depuis CR1.1c : à mesurer au lot T5 (C-136).
- **« Désinstaller » pendant un test.** Seule la console refuse ce geste (`console/plateforme.py:95`, `:107`) ; les scripts ne le refusent pas. Ce refus relève de C-077, au lot T4.
- **Nom de la ConfigMap d'état.** `test-design.md` nommait `mca-plateforme` (§1.1, §1.4, §3 C-141.1 et C-119) : c'est `mca-plateforme-etat`, corrigé.
