# Stratégie de tests de contrat (boîte noire Python ↔ Go) — MCA-389

Ce document définit le harnais de tests boîte noire jouable sans modification contre la référence **Python/Bash intacte** et contre la version **Go ajoutée en parallèle**, conformément aux décisions 10.1, 11.4, 12–15 (`design.md`) et à la règle impérative de non-modification de l’existant Python/Bash.

## 1. Principes directeurs et isolation stricte

1. **Zéro modification du code Python/Bash existant :** aucun interrupteur de test, aucun crochet de panne ni aucune option cachée n’est ajouté au code existant (`docs/testing/strategy.md`).
2. **Même scénario, deux copies indépendantes (`C-140`) :** chaque exécution d’un test de contrat sélectionne sa cible via une seule variable d’environnement :
   - `MCA_CONTRACT_TARGET=python` (référence intacte : scripts `bin/*.sh`, `code/*.py`, image locale du contrôleur `local/mca-controller:src-...`) ;
   - `MCA_CONTRACT_TARGET=go` (version parallèle : binaires `.local/bin/mca-go/*`, images locales `local/mca-*-go:src-...`).
3. **Isolement total du poste et du cluster :**
   - Tous les répertoires de travail temporaires vivent sous `.local/test-tmp/<run-id>/<target>/` (jamais dans le dépôt suivi, nettoyés ou conservés sur échec pour diagnostic).
   - `MCA_ETAT_FICHIER` pointe **systématiquement** vers `<tmpdir>/mca-etat.json` (règle `AGENTS.md` §4 : aucun test n’écrit `.local/state/mca-etat.json`).
   - Aucun test de contrat ne contacte le cluster `mca-cluster` ni Internet, et ne lit `.local/secrets/` ou `~/.omlx/api_key`.
   - Chaque test exécute un contrôle automatique de non-fuite : aucune valeur de jeton/clé factice injectée en entrée ne doit apparaître en clair dans `stdout`, `stderr`, les journaux ou les fichiers de rapport.

## 2. Environnement d’exécution de la référence Python (décision 10.1)

| Composant | Environnement de référence Python | Environnement cible Go |
|---|---|---|
| Contrôleur HTTP & boucle (`C-020`–`C-059`, `C-124`) | Image locale du contrôleur existant (`local/mca-controller:src-...`, FastAPI + Uvicorn + PyYAML 6.0.1 + cryptography + kubernetes + SQLite), démarrée en processus/conteneur isolé sur un port éphémère de boucle locale (`127.0.0.1:<port>`) face aux faux services HTTP de l’hôte. | Binaire Go `mca-controller` (`GOOS=linux` dans `local/mca-controller-go:src-...` ou natif hôte sur `127.0.0.1:<port>`) branché sur les mêmes faux services HTTP et le même volume de données. |
| Cœur, services autonomes, workers déterministes, console, recette, outils | Python 3.12+ du poste + `.local/venv-tube-migration/` (isolé, **hors `PYTHONPATH` du contrôleur**, contenant uniquement `pytest`, `coverage`, `hypothesis` — aucun outil de mutation conformément à la décision 11.4). | Binaires Go compilés dans `.local/bin/mca-go/` (`mca-core`, `mca-restore`, `mca-osv-refresh`, `mca-sonar-gate`, `mca-llm-preflight`, `mca-ui-test`, `mca-console`, `mca-acceptance`, `mca-platform`, `mca-tools`). |
| Scripts Bash / Day-0 / Ruby Psych | Scripts intacts sous `bin/*.sh` et `/usr/bin/ruby` (Mac) dans un `PATH` contrôlé (faux `kubectl`, `helm`, `kiac`, `k3s`, `curl`, `ssh`). | Binaire `mca-platform` / `mca-tools` avec le même `PATH` contrôlé. |

## 3. Trois niveaux de comparaison (`semantics.md` §1)

Chaque test de contrat déclare explicitement son niveau de comparaison parmi les trois niveaux normatifs de `semantics.md` §1 :

1. **Niveau B — Octets exacts (après normalisation autorisée §5) :** fichiers committés dans Git (`apps-gitops`, dépôts applicatifs : `C-009`, `C-051`, `C-052`), `state.json` (`C-010`), sorties texte/machine lues par scripts (`C-001`, `C-063`, `C-091`, `C-118`, `C-124`, `C-130`).
2. **Niveau J — Valeur JSON analysée (types stricts) :** réponses HTTP JSON dont l’ordre des clés en Python dépend de l’historique en mémoire (`C-021`, `C-030`, `C-042`, etc.). Vérifie types stricts (entier vs flottant, `null` vs absent vs `[]`/`{}`), code HTTP, en-têtes significatifs (`Content-Type`, `Allow`, `Location`).
3. **Niveau L — Contenu logique :** base SQLite reconstruite par `C-060` (`sqlite_master`, `PRAGMA integrity_check` = `ok`, lignes triées table par table) + comparaison stricte des dépôts Git extraits, du bilan JSON et de `stderr`.

## 4. Golden files et procédure de régénération

- **Emplacement :** `code/tests/contract/golden/<contrat>/<cas>/` (ex. `golden/c-009/preview-basic/kustomization.yaml`, `golden/c-010/state-after-merge/state.json`).
- **Contenu autorisé :** entrées synthétiques, sorties normalisées attendues (octets ou JSON canonique), traces d’appels sortants attendues (requêtes HTTP vers les faux serveurs). **Interdiction absolue** d’y stocker un vrai secret, un dump réel ou une archive binaire volumineuse.
- **Procédure de régénération contrôlée :**
  1. Un golden file n’est **jamais** généré à partir de la version Go : seule la référence Python/Bash intacte (`MCA_CONTRACT_TARGET=python`) peut régénérer un golden file, via `UPDATE_GOLDEN=1 pytest code/tests/contract/...`.
  2. Toute régénération exige un `git diff` relu ligne par ligne et justifié par une évolution réelle de `main` (`risks.md` `R-11`), jamais pour masquer un écart Go.

## 5. Non-déterminisme et normalisation explicite

Les seules normalisations autorisées avant comparaison sont centralisées dans un module unique `code/tests/contract/harness/normalize.py` (puis son miroir Go dans le lot 9) :

| Grandeur non déterministe | Stratégie de maîtrise ou de normalisation |
|---|---|
| Horloge / horodatages (`created`, `updated_at`, timestamps ISO-8601, durées) | Horloge logique contrôlée quand le contrat accepte un champ ou une date injectée ; sinon remplacement par `<TS_FLOAT>` / `<TS_ISO>` uniquement sur les clés explicitement listées par le contrat (jamais un masquage global du corps). |
| Ports éphémères (`127.0.0.1:<port>`) et chemins temporaires (`<tmpdir>`) | Remplacement déterministe de la racine temporaire par `<TMPDIR>` et du port éphémère par `<PORT>`. |
| Identifiants générés (SHA Git de test, noms de Job K8s avec suffixe aléatoire, UUID de session) | Fixer `GIT_AUTHOR_DATE` / `GIT_COMMITTER_DATE` / identité Git sur les dépôts de test pour obtenir des SHA déterministes ; remplacer uniquement les suffixes aléatoires de Job par `<JOB_SUFFIX>` tout en vérifiant leur format et leur cohérence entre requêtes. |
| Messages d’exception internes au langage (`C-065`) | Ne jamais comparer `ValueError` / `ConnectionRefusedError` littéralement ; vérifier le code de retour, l’absence d’appel HTTP sortant, la catégorie d’erreur et l’absence de secret. |

## 6. Doublures partagées et injection de pannes sans interrupteur produit

### Faux services partagés (`code/tests/contract/fakes/`)
Un jeu unique de faux services HTTP locaux (enregistrant chaque requête reçue : méthode, chemin, en-têtes, corps, ordre chronologique) sert indifféremment Python et Go :
- **Faux Forgejo :** dépôts Git réels (bare repos servis via HTTP Smart ou dossier local), API PR, statuts de commit, commentaires, tickets, fusions fast-forward avec détection de conflit et simulation de concurrence (`C-051`).
- **Faux Woodpecker :** dépôts, réglage `require_approval`, pipelines, approbations, signature Ed25519 générée avec une paire de clés jetable du test (`C-020`, `C-040`).
- **Faux SonarQube :** qualité, analyse en cours, qualité gate `OK`/`ERROR`/`NONE`, création/suppression de projet (`C-041`, `C-064`).
- **Faux Kubernetes API + Argo CD CRD :** création/lecture/suppression de Jobs et Pods, lecture/statut d’`Application` Argo CD (`C-026`, `C-050`, `C-069`).
- **Faux serveur OpenAI compatible :** `/v1/models`, `/v1/chat/completions` (succès, timeout, 401/429/500) pour `C-065`, `C-066`, `C-067` et la validation Linux en conteneur (décisions 14 et 26).
- **Faux `openhands-agent-server` (Go uniquement, lot 5) :** `/ready`, `POST /api/conversations`, `POST /events`, `WS /sockets/events/{id}` pour tester le pilote Go d’OpenHands éphémère (décisions 8.2 et 15.1) sans GPU ni appels externes.
- **Faux outils en `PATH` :** stubs traçants (`kubectl`, `helm`, `kiac`, `k3s`, `ssh`, `curl`, `open`, `xdg-open`) écrivant leurs appels en JSON Lines dans `<tmpdir>/calls.jsonl`.

### Injection de pannes sans modifier le produit (`risks.md` `R-15`)
- **Refus d’écriture atomique (`C-010`, `C-092`) :** préparer un parent non inscriptible et exécuter sous un UID non privilégié, ou provoquer un conflit de type fichier/répertoire dans la copie jetable. Vérifier l’erreur observée et l’intégrité de l’original. Un `flock` ne bloque que les processus qui coopèrent avec le même verrou ; réserver ce montage aux contrats qui demandent réellement ce verrou.
- **Coupure aux cinq jalons de reprise croisée (`C-052`, `C-141`) :** le faux serveur Git/Forgejo ou le proxy local bloque ou tue (`SIGKILL`) le processus cible exactement après l’observation de l’effet externe (après `git push` de fusion, après création de `committing`, après passage `waiting`, après échec de `healthz` → `rolling-back`, après planification `promotion_retry`). Le test redémarre ensuite **l’autre implémentation** (Python → Go **et** Go → Python) sur le même volume `state.json` + dépôts Git, et vérifie la reprise sans doublon ni perte.

## 7. Tests de propriétés (`hypothesis` / `rapid`)

Pour les fonctions pures à fort espace d’entrée où les exemples manuels laissent des trous :
- **`C-011` (YAML PyYAML vs Psych vs lecteurs stricts) :** générateur de scalaires ambigus (`yes/no/on/off/y/n`, sexagésimaux `1:30`, octaux `017`, dates ISO, chaînes entre apostrophes/guillemets, clés dupliquées) comparant directement la sortie Go aux références PyYAML 6.0.1 et Ruby Psych 3.1.0.
- **`C-006` (semver & lockfiles npm imbriqués) :** arbres de dépendances aléatoires et plages semver vérifiant l’identité des paquets sélectionnés et corrigés.
- **`C-002` / `C-003` (chemins, signatures de diff, manifestes/verrous) :** chemins Unicode, espaces, renommages, suppressions, ajouts de dépendances.
- **`C-010` (aller-retour `state.json`) :** dictionnaires arbitraires avec accents, `<>&`, listes/objets vides et clés inconnues préservées en aller-retour Python → Go → Python.

## 8. Objectif de couverture de branches (≥ 90 %) et exclusions justifiées

Conformément à la décision 11.4, la mesure de mutation est **écartée** ; la validation repose sur la comparaison directe Python ↔ Go et **≥ 90 % de couverture de branches** (`coverage run --branch` sur la référence Python, `go test -covermode=atomic` + analyse de branches/blocs sur Go) sur tous les modules critiques :
- `code/mca_core.py`, `code/mca_controller.py`, `code/forgejo_restore.py`, `code/mca/renovate/osv_db_refresh.py`, `code/mca/workers/` (parties déterministes), `code/mca/console/` (catalogue, manuel, lancement, exécution, plateforme, sessions), `code/mca/acceptance/` (`etat_format.py`, et `gitops_lan.py` pour `master` et la lecture), `code/mca/tools/`. Les modules et fonctions sortis du périmètre (`tests-perimeter.md` §1) ne se mesurent pas : MCA-404 les mesurera.
- **Exclusions explicitement justifiées (à reporter dans `.coveragerc-contract`) :**
  1. Branches strictement spécifiques à macOS (`osascript`, `/usr/bin/open`, `/etc/hosts` BSD `sed -i ''`) lorsqu’exécutées sur Linux, et inversement branches `k3s`/`systemd` Linux lorsqu’exécutées sur macOS (couvertes sur leur hôte cible respectif).
  2. Branche d’appel réel au SDK OpenHands en mémoire dans Python (`openhands.sdk.Conversation`) — remplacée côté Go par la suite dédiée contre le faux `openhands-agent-server` + essai réel du lot 5 (`R-12`).
  3. Rendu visuel pur des pixels/couleurs du terminal (TUI Textual vs Bubble Tea v2) au-delà de l’état logique, des raccourcis, des textes affichés et des commandes déclenchées (`C-079`).
  4. Routes de documentation automatiques FastAPI (`/openapi.json`, `/docs`, `/redoc`) explicitement exclues de la parité (`C-043`).

Pour Go, le rapport standard mesure des blocs et des instructions. Pour le bilan des branches, conserver par paquet critique les issues des décisions (`if` avec ses deux issues même sans `else`, boucles avec entrée/sortie, clauses `switch` et `select` applicables). Rattacher chaque issue à un compteur distinct dans une construction de mesure sur copie temporaire ou à un témoin de chemin univoque produit par le cas. Compter comme manquante toute issue dont le passage reste ambigu. Rendre le numérateur, le dénominateur et les exclusions par paquet. Les verdicts de parité sont acquis avec les binaires de livraison.

## 9. Matrice de traçabilité (97 contrats à recevoir, `C-001` à `C-148`)

La correspondance entre contrats et cas est le rapport par contrat du banc (`rapport-<cible>.json`, écrit par chaque session). Il nomme, pour chaque contrat, ses cas réussis, en échec et sautés, puis les contrats sans cas joué et ceux que seuls des cas d’enveloppe couvrent. La matrice dit seulement quels modules portent chaque famille. Les seize contrats sortis du périmètre (`contracts.md`, décision 24) n’y figurent pas ; leurs cas restent dans les mêmes modules, non joués (`plan.md` §3 bis, B0.13).

| Contrats | Famille | Modules de tests de contrat (`code/tests/contract/`) | Niveau (`B`/`J`/`L`) | Cible comparaison |
|---|---|---|---|---|
| `C-001` à `C-008` | Cœur pur (politiques, diffs, classif, OSV, semver, pipeline, IDs) | `test_c001_c008_core_pure.py`, `test_c021_c029_routes_ci.py`, `test_c030_c042_routes_workers_admin.py`, `test_c050_c058_fonctionnement.py` | `B` / `J` | Python ↔ Go |
| `C-009`, `C-010`, `C-011` | Formats GitOps, `state.json`, 6 lecteurs YAML | `test_c021_c029_routes_ci.py`, `test_c050_c058_fonctionnement.py` | `B` | Python ↔ Go (+ Ruby Psych) |
| `C-020` à `C-029` | Contrôleur HTTP (webhook Ed25519, healthz, policy, sécu, preview, evidence, main) | `test_c020_c029_controller_http_ci.py`, `test_c021_c029_routes_ci.py`, `test_c050_c058_fonctionnement.py` | `J` (`B` sur commits) | Python (image) ↔ Go |
| `C-030` à `C-043` | Contrôleur HTTP (workers, UI, admin, pause, quality-gate, state, protocole) | `test_c030_c042_routes_workers_admin.py`, `test_c030_c043_controller_http_admin.py` | `J` | Python (image) ↔ Go |
| `C-050` à `C-059` | Contrôleur en fonctionnement (démarrage, fusion, reprise 5 jalons, échecs, réconciliation `C-059`) | `test_c050_c058_fonctionnement.py`, `test_c050_c059_controller_runtime.py`, `test_c021_c029_routes_ci.py`, `test_c030_c042_routes_workers_admin.py` | `B` (`state.json`/Git) + `J` | Python (image) ↔ Go |
| `C-060`, `C-061` | Restauration Forgejo (`inspecter`, `preparer`, `annuler`, `unistr`) | `test_c060_c061_forgejo_restore.py` | `L` (SQLite) + `B` (dépôts/JSON) | Python ↔ Go |
| `C-062`, `C-063` | Rafraîchissement OSV (`flock`, `exec`, ligne `MCA-OSV-DB`) | `test_c062_c063_osv_refresh.py` | `B` | Python ↔ Go |
| `C-064`, `C-065` | Job SonarQube PostSync et préflight LLM OpenAI | `test_c064_c065_sonar_llm.py` | `B` / `J` | Python ↔ Go |
| `C-066`, `C-067`, `C-068`, `C-069` | Workers IA (parties déterministes), lanceur UI, specs Jobs & `netpol-gate` | `test_c066_worker_de_reparation.py`, `test_c066_c069_workers_and_ui.py`, `test_c069_jobs_et_garde_reseau.py`, `test_c021_c029_routes_ci.py` | `B` / `J` | Python ↔ Go (moteur OpenHands doublé) |
| `C-070`, `C-071`, `C-074` à `C-077`, `C-079`, `C-080` | Console (CLI, catalogue, lancement, PTY, concurrence, état, écrans, doc API), sans la partie « Tests » | `test_c070_c080_console.py` | `B` / `J` | Python ↔ Go |
| `C-091`, `C-092`, `C-095` | État des projets, retrait de la plateforme de test à la désinstallation, master et lecture LAN | `test_c090_c101_acceptance_gitops.py`, `test_c090_c123_acceptance_platform.py` | `B` / `J` | Python ↔ Go |
| `C-110` à `C-115`, `C-117` à `C-122`, `C-124` | Installation, cache hors ligne, Day-0, gouvernance, états plateforme, réseau, dump/restore, **appels pod `C-124`** | `test_c090_c123_acceptance_platform.py`, `test_c110_c124_platform_and_pod_cli.py` | `B` / `J` | Python/Bash ↔ Go |
| `C-130` à `C-138` | Diagnostic, parc LAN, diff gouvernance, règles projet, carte tests, `check_all`, relais YAML, doc contrôleur | `test_c130_c138_tools_and_bench.py`, `test_c093_c133_tools_pack1.py`, `test_c134_c138_tools_pack2.py`, `test_c137_c138_c143_c144_check_linux_bench.py` | `B` / `J` | Python ↔ Go |
| `C-140`, `C-141` | Exécution double isolée & reprise croisée bidirectionnelle Python ↔ Go sur les 5 jalons | `test_c140_c141_cross_compat.py` | `B` / `J` | Python ↔ Go (croisé) |
| `C-142`, `C-143`, `C-144` | Cache hors ligne Go/OCI, hôte Linux autonome (`k3s` + API OpenAI) joué en conteneur Apple `container`, parité du banc Go | `test_c142_c144_offline_linux_bench.py`, `test_c137_c138_c143_c144_check_linux_bench.py` (+ parcours Linux en conteneur, `plan.md` §6) | `B` / `J` | Capacité nouvelle Go + parité verdicts |
| `C-145` | Interchangeabilité des deux versions, processus entier par processus entier (décision 18) | module à créer au lot T7 | `B` / `J` | Python ↔ Go (enchaînés) |
| `C-146`, `C-147`, `C-148` | Commandes depuis la copie sans Python ni Bash, images Go, manifestes rendus pour Go | modules à créer au lot T6 | `B` / `J` | Go seul (`needs_go`) |

Des tests de propriétés existent pour `C-001` et `C-091`. Ceux que le §7 prévoit pour `C-002`, `C-003`, `C-006`, `C-010` et `C-011` ne sont pas écrits.

## 10. Règles d’encadrement du banc (2026-11-25)

Ces règles découlent de la contre-vérification du 2026-11-25 (`check-tests.md` §10 et §11) et s’appliquent à tout cas, nouveau ou ancien ; leur mise en place est le lot B0 (`plan.md` §3 bis).

1. **Zéro faux vert.** Un contrat n’est prouvé que par des cas de comportement : ni un cas d’enveloppe (aide, option inconnue), ni un cas qui ne remplace un script délégué que par une doublure (`MCA_*_SCRIPT`), ni un cas que réussirait une version Go qui délègue à la référence. Le registre des contrats partiels dit ce qui manque encore ; la réception stricte le refuse tant qu’il n’est pas vide.
2. **Quatre implémentations de contrôle.** Programme muet, programme en erreur, programme d’aide seule, et programme qui délègue à la commande équivalente de la référence. Un cas de comportement de la cible go échoue face aux quatre ; une exception se justifie au fil, cas par cas.
3. **Confinement de la cible go.** Exécution permise dans les seuls dossiers `bin/`, `pieges/` et `scripts/` du cas, plus les binaires Go et les exemptions déclarées ; lecture et exécution interdites pour les `.sh`, `.py` et `.rb` de la copie, de la référence et du projet ; aucune écriture dans le projet ni dans la référence, clone sous `/tmp` compris. Chaque processus de la cible passe par le profil ; le banc refuse une commande de la cible lancée sans lui.
4. **Copie sans Python ni Bash.** La cible go joue depuis une copie du projet dépouillée de tous les `.py`, `.sh` et `.rb` de MCA (C-146). Une fonction absente de la version Go échoue donc immédiatement, au lieu de passer par un script resté dans la copie.
5. **Référence seule, catalogue figé.** Fragments, projets, scripts et catalogue se lisent dans la référence figée par `reference.sha`, jamais dans la copie de travail de la branche.
6. **Commandes.** Chaque cas déclare les commandes du catalogue qu’il joue ; la réception stricte refuse une commande du périmètre (`commands.md`) sans cas de comportement.
7. **Images Go.** Sur la cible go, le contrôleur et les workers tournent dans leur image Go (C-147) ; un résultat obtenu avec le binaire Go monté dans l’image Python ne reçoit aucun lot.
8. **Deux versions, une plateforme.** Les processus enchaînés d’une version à l’autre sur une même plateforme doublée prouvent l’interchangeabilité (C-145) ; une commande Go qui parle au contrôleur se joue contre l’image Python et contre l’image Go.
9. **Hors périmètre.** Un cas qui ne porte que des contrats sortis (décision 24) n’est joué sur aucune cible ; il est compté à part et n’est jamais supprimé (`plan.md` §3 bis, B0.13). Tout test sous Linux se fait dans un conteneur Apple `container` (`AGENTS.md` §3).
