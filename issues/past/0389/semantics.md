# Décisions sémantiques et bibliothèques Go — MCA-389

Ce document fixe une décision explicite pour chaque écart sémantique connu entre la référence Python/Bash intacte et la version Go ajoutée en parallèle, ainsi que pour chaque dépendance tierce remplacée, avec ses conséquences exactes sur les tests de comparaison.

## 1. Niveaux de comparaison et encodage JSON

La règle générale de `contracts.md` distingue **trois niveaux de comparaison**, appliqués contrat par contrat :

| Niveau | Contrats concernés | Règle retenue |
|---|---|---|
| **Octets exacts** | Fichiers committés dans Git (`C-009`, `C-051`, `C-052`, `C-100`), `state.json` (`C-010`), sorties texte/machine lues par scripts (`C-001`, `C-063`, `C-091`, `C-118`, `C-124`, `C-130`) | Comparaison octet par octet après normalisation uniquement des variables non déterministes explicitement autorisées (`test-strategy.md` §5 : horodatages, ports éphémères, dossiers temporaires, identifiants de Job/SHA générés). |
| **Valeur JSON analysée** | Réponses HTTP dont l’ordre des clés en Python varie selon l’historique en mémoire (`C-021`, `C-030`, `C-042` et autres routes JSON) | Comparaison structurelle profonde (types stricts : entier vs flottant, `null` vs absent vs `[]`/`{}`), sans exiger l’ordre d’insertion des clés d’un objet JSON non trié. |
| **Contenu logique** | Base SQLite reconstruite par `C-060` (`forgejo_restore` / `mca-restore`) | Comparaison du schéma (`sqlite_master`), de `PRAGMA integrity_check` (`ok`), et de l’ensemble des lignes triées table par table (le fichier SQLite brut embarque la version de la bibliothèque SQLite). |

### Décisions JSON précises (Python `json` vs Go `encoding/json`)

1. **`state.json` (`Store.save`, `code/mca_core.py:974`, `C-010`) :**
   - **Référence Python mesurée :** `json.dump(data, f, indent=1, sort_keys=True)` → indentation d’un espace, clés triées alphabétiquement à tous les niveaux, `ensure_ascii=True` (caractères non-ASCII échappés en `\uXXXX`), `<`, `>`, `&` **non échappés**, pas de `\n` final, `created` écrit en flottant (`time.time()`), listes vides écrites `[]` (jamais `null`), dictionnaires vides `{}` (jamais `null`).
   - **Décision Go :** écrire un encodeur dédié dans `internal/store` (`SetEscapeHTML(false)`, clés triées, indentation 1 espace, échappement `\uXXXX` pour runes ≥ `0x80`, sans `\n` final, slices initialisées non-`nil` pour éviter `null`). **Conséquence tests :** un `state.json` produit par Go est lisible à l’identique par Python et inversement, et la comparaison à l’octet passe sans exception.
   - **Clés inconnues et typage du domaine (décision utilisateur du 2026-11-27) :** les objets manipulés dans `internal/core` et `internal/controller` sont de **vraies `struct` Go typées** avec des types nommés d’états (`TaskState`, `PromotionState`…). La préservation des clés inconnues lors de la réécriture de `state.json` est confinée à la frontière de persistance dans `internal/store` (par exemple via un champ `Extra map[string]json.RawMessage` dans `UnmarshalJSON`/`MarshalJSON`), afin qu’un champ ajouté par une version ne disparaisse jamais en cas de relecture croisée (`C-141`) **sans jamais** propager de dictionnaire dynamique (`*pyjson.Dict`/`pyval`/`map[string]any`) dans la logique métier.
2. **`core.to_yaml` (`code/mca_core.py:909-911`, `C-009`, `C-025`, `C-052`) :**
   - **Référence Python :** `json.dumps(obj, indent=2, ensure_ascii=False)` → JSON indenté de 2 espaces, UTF-8 brut, `<&>` non échappés, ordre d’insertion conservé.
   - **Décision Go :** utiliser des `struct` Go typées (dont l’ordre des champs fixe naturellement l’ordre des clés JSON) avec un encodeur dédié (`SetEscapeHTML(false)` et indentation 2 espaces, éventuellement `encoding/json/jsontext`) uniquement à la frontière de rendu pour reproduire les mêmes octets dans `apps-gitops`, sans exposer d’`OrderedMap` ni de dictionnaire dynamique dans la logique métier. **Conséquence tests :** les commits GitOps produits par Python et Go ont un diff de contenu strictement vide.
3. **`trim_merged_shas` (`code/mca_controller.py:3740-3747`, `C-058`) :**
   - **Écart constaté (`research.md` §8) :** en mémoire Python supprime par ordre d’insertion ; après relecture de `state.json` trié, Python supprime les plus petits SHA lexicographiques.
   - **Décision Go :** reproduire ce comportement à l’identique (ordre d’insertion en mémoire, ordre trié après relecture de `state.json`) et consigner le défaut dans `risks.md` sans le corriger pendant la traduction (`design.md`, « Défauts constatés »).

## 2. Lecture et écriture YAML (six lecteurs distincts)

| Lecteur de référence | Points d’entrée | Décision Go | Conséquence tests |
|---|---|---|---|
| **PyYAML 6.0.1** (YAML 1.1) | Contrôleur (`C-009`, `C-011`, `C-025`, `C-050`) | `go.yaml.in/yaml/v3` (`go-yaml` v3, décision 6.1) + adaptateur de conversion explicite reproduisant les règles PyYAML 1.1 (`yes`/`no`/`on`/`off`, sexagésimal `1:30` → `90`, `017` octal, `~`/`null`, clés non textuelles, date nue → erreur de sérialisation JSON comme `code/mca_core.py:949`). | Corpus d’entrées YAML ambigus joué contre PyYAML 6.0.1 et l’adaptateur Go (`C-011`). |
| **Ruby Psych 3.1.0** | Day-0 `yaml2json`, `governance_gate_yaml` (`C-011`, `C-113`) | Même bibliothèque `go-yaml` + profil de conversion Psych 3.1.0 (`1:30` → `5400`, `y`/`n` chaînes, etc., mesurés dans `comments.md:112`). | Corpus `yaml2json` joué contre `/usr/bin/ruby` et le profil Psych Go (`C-011`). |
| **Édition par plage `Psych.parse_stream`** | `code/mca/acceptance/ui_timeout.rb` (`C-100`, hors périmètre depuis la décision 24 : MCA-404) | Utiliser l’AST `yaml.Node` (`Line`/`Column`) de `go-yaml` pour localiser exactement le scalaire cible et remplacer uniquement son intervalle d’octets dans le tampon texte original (jamais de `yaml.Marshal` global). | Comparaison à l’octet du fichier modifié et du fichier restauré : commentaires, blancs et ordre strictement conservés (`C-100`). |
| **Quatre lecteurs par lignes / regex** | `console/lancement.py` (`C-074`), `acceptance/gitops_images.py` (`C-093`, hors périmètre depuis la décision 24 : MCA-404), `tools/governance_diff.py` (`C-132`), `tools/check_project_rules.py` (`C-134`) + `grep` `offline_images` (`C-111`) | Conserver leurs grammaires strictes dédiées en Go (ex. indentation 2 espaces, guillemets doubles obligatoires, rejet des clés répétées dans `values-published.yaml`) ; **ne jamais** les remplacer silencieusement par un décodeur YAML permissif. | Chaque contrat inclut des cas de **rejet** (valeur entre apostrophes, clé dupliquée, indentation invalide) que Go doit rejeter comme Python. |

## 3. Protocole HTTP, FastAPI et erreurs (`C-020`–`C-043`)

La décision 4.1 retient `net/http` standard en Go :

1. **Ordre validation vs authentification (`C-043`) :** FastAPI valide les paramètres requis et le corps JSON (retournant `422 Unprocessable Entity`) avant l’exécution du corps de la route où le contrôleur vérifie le jeton `Authorization` (`401`/`403`). En Go, reproduire cet ordre par un middleware / décodeur structuré avant la vérification de jeton, **ou** documenter route par route le comportement mesuré sur le serveur FastAPI réel de l’image de référence lors de l’écriture des tests `C-043`.
2. **Codes HTTP et en-têtes :**
   - `404` route inconnue, `405` méthode non autorisée (avec en-tête `Allow`), redirection `307` sur barre finale si observée, `413` corps > 20 Mio sur `C-035`, `400` sur archive vide ou > 200 Mio sur `C-027`, `422` corps JSON invalide ou manquant, `500` en texte brut sur exception non rattrapée (ex. clé Ed25519 mal formée hors `InvalidSignature` dans `C-020`, `code/mca_core.py:563-567`).
   - Les routes automatiques de FastAPI (`/openapi.json`, `/docs`, `/redoc`, `/docs/oauth2-redirect`), inutilisées par MCA (`git grep` vide, `comments.md:114`), sont **explicitement exclues** de la parité Go et documentées comme telles dans `C-043`.
3. **Messages d’erreur humains vs machines :**
   - Les champs `detail` vérifiés par un appelant ou un test (motifs de refus `C-020`, `C-022`, `C-023`, `C-034`, `C-037`) sont reproduits à l’identique.
   - Les noms internes d’exceptions Python (`ValueError`, `URLError`, `ConnectionRefusedError`, `OSError` dans `C-065` `test_llm_preflight.py:101,113`) sont remplacés côté tests de contrat par des critères indépendants du langage (code de sortie `1`/`3`, absence d’appel HTTP, non-fuite de secret, catégorie d’erreur lisible).

## 4. Processus, signaux, verrous et système de fichiers

1. **`os.execvpe` → `syscall.Exec` (`C-063`, `osv_db_refresh.py:403`) :** sur Linux et macOS, le binaire Go `mca-osv-refresh` remplace son propre processus via `syscall.Exec(binPath, argv, env)` (même PID, aucun processus père intermédiaire, transmission directe des signaux par le noyau).
2. **Verrou de fichier `fcntl.flock` (`C-062`, `C-092`) :** utiliser `golang.org/x/sys/unix.Flock` (LOCK_EX | LOCK_NB / bloquant selon le contrat), compatible inter-processus entre un processus Python et un processus Go tenant le même fichier verrou.
3. **Écriture atomique et injection de pannes sans interrupteur produit (`C-010`, `C-092`) :** écrire dans un fichier temporaire du même répertoire, appeler `Sync()` puis `Close()` puis `os.Rename`. Pour tester les interruptions sans ajouter de crochet dans le produit (`docs/testing/strategy.md`), utiliser des pannes externes reproductibles : répertoire/fichier en lecture seule, quotas ou `SIGKILL` synchronisé sur un faux serveur HTTP/Git qui suspend la réponse à la frontière exacte.
4. **Groupes de processus et pseudo-terminal (`C-068`, `C-075`, `C-076`) :**
   - `mca-ui-test` (`C-068`) lance le candidat local et Playwright chacun dans son groupe de processus (`SysProcAttr{Setpgid: true}`) et nettoie les deux groupes (`SIGTERM` puis `SIGKILL`) dans tous les chemins de sortie (succès, échec, timeout 70).
   - Console (`C-075`) : remplacer `/usr/bin/script` BSD (spécifique macOS) par une allocation PTY portable en Go (`github.com/creack/pty`, MIT, pur Go Linux + macOS) afin d’obtenir le même comportement sur macOS et Linux.
5. **Expressions régulières hors RE2 (`research.md` §3, §7) :** les 10 expressions régulières Python qui emploient des lookaheads/backreferences incompatibles avec `regexp` standard de Go (RE2) sont soit réécrites de façon équivalente vérifiée par tests de propriétés, soit évaluées avec `github.com/dlclark/regexp2` (MIT, pur Go) si la réécriture nuit à la lisibilité.

## 5. SQLite et restauration Forgejo (`C-060`, `C-061`)

- **Pilote retenu :** `modernc.org/sqlite` (BSD-3-Clause, **pur Go sans CGo**, compatible `CGO_ENABLED=0` sur `darwin/arm64`, `linux/arm64` et `linux/amd64`, vérifié dans `research.md` §7 et §10).
- **Fonction `unistr` :** vérifier au démarrage du lot que la version SQLite embarquée par `modernc.org/sqlite` prend en charge `unistr()` (introduite dans SQLite 3.50+) ; à défaut, enregistrer la fonction SQLite scalaire `unistr` en Go avant la lecture du dump.
- **Comparaison tests :** comparaison logique (schéma, `PRAGMA integrity_check`, lignes triées table par table) et comparaison stricte des fichiers dépôts, du bilan JSON et de `stderr`.

## 6. OpenHands éphémère (`C-066`, `C-067`, `C-069`, décisions 8.2 et 15.1)

- **Frontière commune Python/Go :** pour les parties déterministes (`C-066` et `C-067` : préparation du dépôt, génération de la consigne, calcul du diff initial, exécution des tests locaux, extraction `<report>`, attribution des captures, appels `/api/worker/*` et classement des pannes), les deux versions sont comparables face aux mêmes faux services (contrôleur + serveur OpenAI simulé).
- **Capacité nouvelle OpenHands API (Go uniquement) :** le pilote Go démarre `python -m openhands.agent_server --host 127.0.0.1 --port <port>` en sous-processus local dans le pod de Job isolé avec un jeton jetable `OH_SESSION_API_KEYS_0`, attend `GET /ready`, crée la conversation (`POST /api/conversations`), injecte les secrets, poste la consigne (`POST /api/conversations/{id}/events`), suit `WS /sockets/events/{id}` (ou polling `GET /events` en repli) jusqu’à terminaison/timeout, puis arrête proprement le serveur local avant la fin du Job.
- **Classement des pannes moteur (`is_infra_error`) :** aujourd’hui basé sur les noms de classes d’exception Python (`mca_worker_common.py:174-187`) ; en Go, traduit en table explicite sur codes HTTP/statuts réseau/timeouts/erreurs JSON de `openhands-agent-server` et de l’API OpenAI (vérifiée contre un faux `openhands-agent-server` en tests).

## 7. Tableau des bibliothèques Go retenues (toutes open source, `CGO_ENABLED=0`)

| Besoin | Bibliothèque retenue | Lien GitHub / Module | Licence | Go pur (`CGO_ENABLED=0`) | Statut |
|---|---|---|---|---|---|
| Serveur et clients HTTP | Bibliothèque standard `net/http` | `https://github.com/golang/go` | BSD-3-Clause | Oui | Décision 4.1 |
| Signature Ed25519 Woodpecker | Bibliothèque standard `crypto/ed25519`, `crypto/x509`, `encoding/pem` | `https://github.com/golang/go` | BSD-3-Clause | Oui | Décision 5.1 |
| YAML (PyYAML, Psych, édition par span) | `go.yaml.in/yaml/v3` | `https://github.com/yaml/go-yaml` | Apache-2.0 | Oui | Décision 6.1 |
| Kubernetes (Jobs, pods, Argo CD dynamique) | `k8s.io/client-go` | `https://github.com/kubernetes/client-go` | Apache-2.0 | Oui | Décision 7.1 |
| Console TUI | Bubble Tea v2 + Bubbles + Lip Gloss + Glamour | `https://github.com/charmbracelet/bubbletea` | MIT | Oui | Décision 3.1 |
| TOML (`commandes.toml`, scénarios) | `github.com/BurntSushi/toml` | `https://github.com/BurntSushi/toml` | MIT | Oui | Recommandation §7 (`design.md:39`) |
| SQLite (`mca-restore`) | `modernc.org/sqlite` | `https://gitlab.com/cznic/sqlite` (`pkg.go.dev/modernc.org/sqlite`) | BSD-3-Clause | Oui | Recommandation §7 / §10 |
| Verrous `flock` / `exec` / signaux | `golang.org/x/sys/unix` | `https://github.com/golang/sys` | BSD-3-Clause | Oui | Recommandation §7 |
| Pseudo-terminal portable (macOS + Linux) | `github.com/creack/pty` | `https://github.com/creack/pty` | MIT | Oui | Recommandation `C-075` |
| Regex hors RE2 (si non réécrites) | `github.com/dlclark/regexp2` | `https://github.com/dlclark/regexp2` | MIT | Oui | Recommandation §7 |
| CLI et sous-commandes | `flag` standard ou `github.com/spf13/cobra` | `https://github.com/spf13/cobra` | Apache-2.0 | Oui | Recommandation §7 |
| Diff unifié | `github.com/pmezard/go-difflib` | `https://github.com/pmezard/go-difflib` | BSD-3-Clause | Oui | Recommandation §7 |
| WebSocket (client `openhands-agent-server`) | `github.com/coder/websocket` | `https://github.com/coder/websocket` | ISC | Oui | Recommandation `C-066`/`C-067` |
| Tests de propriétés Go (phase banc Go) | `pgregory.net/rapid` | `https://github.com/flyingmutant/rapid` | MPL-2.0 | Oui | Recommandation §7 |
