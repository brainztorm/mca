# Relevé factuel : bin/mca-init-day0-kiac_mca.sh (6090 lignes)

Lecture seule. Toutes les références sont `bin/mca-init-day0-kiac_mca.sh:LIGNE` sauf mention. Notation « D0:n » = ce fichier, ligne n.
Les lignes non lues en entier sont marquées « à vérifier ». Le script est en `#!/bin/bash` avec `set -Eeuo pipefail` (D0:1-2).

## 1. Interface

### 1.1 Options (analyse : `case "${1:-}"` D0:160-218 ; trois options traitées avant, D0:61-153)

| Option | Mode | Rôle | Ligne |
|---|---|---|---|
| (aucune) | install | installation relançable, finalise si le jeton existe | D0:162 (`""`) ; MODE="install" D0:153 |
| `--governance-master [NAME] [--json]` | (exec) | traitée AVANT tout : `exec python3 -I code/mca/acceptance/gitops_lan.py master "$@"` | D0:61-64 |
| `--init-clone [NOM] [--cache-from DOSSIER]` | (fonction init_clone) | écrit `.local/fast.env`, crée l'identité d'un clone | D0:69-147 (appel D0:144-148) |
| `--adopt-platform` | adopt | rattache la plateforme au dossier courant (CONFIRM_ADOPT cité en commentaire D0:41, à vérifier dans platform_owner_adopt) | D0:149-153, D0:162 |
| `--finalize` | finalize | finalisation (jeton Woodpecker) | D0:163 |
| `--finalize-check` | finalize-check | phase 2 faite ? exit = code de `phase2_faite` | D0:164 ; D0:5957-5960 |
| `--verify` | verify | contrôles non destructifs | D0:165 ; D0:6020-6088 |
| `--reload-controller` | reload | recharge seule l'image du contrôleur | D0:166 |
| `--reinstall-infra-repo` | reinstall | recrée le dépôt d'infra (CONFIRM_REINSTALL_INFRA) | D0:167 ; D0:5748-5755 |
| `--renovate-preflight` | renovate-preflight | essai à blanc Renovate puis activation | D0:168 |
| `--trim-nodes` | trim | rend l'espace des VM au Mac | D0:169 |
| `--update-hosts` | hosts | réécrit /etc/hosts (sudo, mot de passe du Mac) | D0:170 |
| `--platforms-check` | pcheck | lecture seule, GO/NO-GO entre plateformes du Mac | D0:171 ; exit D0:5933-5936 |
| `--reconcile-projects` | reconcile | tous les projets du contrat en service | D0:172 |
| `--add-project NOM` | reconcile | un projet | D0:173 |
| `--remove-project NOM` | remove-project | retrait complet, confirmation (CONFIRM_REMOVE_PROJECT) | D0:174 ; fonction D0:5710-5733 (délègue à `acceptance_mca.sh project remove-declared`, avec CONFIRM_RECETTE=1) |
| `--resume-project NOM RAISON` | resume | POST `/api/admin/resume-project` dans le pod | D0:175 ; D0:5961-5976 |
| `--governance-status [--json]` | gstatus | état de gouvernance, lecture seule | D0:176 |
| `--governance-sonar-status [--json]` | gsonar | porte de qualité publiée / en service | D0:177-181 |
| `--governance-admin-baseline|-revert-pr|-guard [--json]` | gadmin (GOV_ADMIN_OPERATION=baseline/revert/guard) | recette administrateur | D0:182-191 |
| `--governance-admin-check changed|restored [--json]` | gadmin (check) | | D0:192-197 |
| `--governance-prove [--json]` | gprove | preuve de changement témoin sur le master | D0:198 ; D0:5907-5915 |
| `--governance-prove-protection [--json]` | gprotect | preuve des protections | D0:199 |
| `--governance-check [--json]` | gcheck | « Vérifier maintenant », exit = code de governance_check | D0:200 ; D0:5899-5906 |
| `--governance-diff OLD NEW [--json]` | gdiff | compare deux dépôts d'infra (appelle governance_diff.py) | D0:201-205 ; D0:5886 |
| `--governance-align [--cache-from [ALIAS:]DOSSIER]` | galign | aligne cache, nœuds et dépôt d'infra | D0:206-212 |
| `--governance-follow self|NOM [ADRESSE]` | gfollow | | D0:213 |
| `--governance-switch self|peer` | gswitch | | D0:214 |
| `--lan-check [--json]` | lancheck | réseau local entre deux Mac | D0:215 |
| `--destroy` (et `--teardown`) | destroy | destruction complète (CONFIRM_DESTROY) | D0:216 ; corps D0:5771-5830 |
| `-h|--help` | | `sed -n '2,43p' "$0"` (aide = commentaire de tête) | D0:217 |
| autre | | « Option inconnue », exit 2 | D0:218 |

Remarque : `--publish-governance` n'existe plus (test_governance.sh:146 vérifie qu'elle est refusée). Une seule option est lue en `$1` : pas de combinaison libre.

### 1.2 Variables d'environnement lues (relevé par grep, défauts vus ; liste non garantie exhaustive, à vérifier)

| Variable | Défaut | Ligne |
|---|---|---|
| `MCA_SOURCE_ONLY` | 0 ; 1 = charger les fonctions sans rien exécuter (`return 0 \|\| exit 0`) | D0:58, 61, 144, 5736-5740 |
| `MCA_PAS_A_PAS_DIR` | vide ; si posée, source `governance_steps.sh` | D0:54 |
| `ENV_FILE` / `SECRETS_FILE` | `config/mca.env` / `.local/secrets/mca.secrets.env` (non chargé pour `--governance-diff`) | D0:224-227 |
| `MCA_GOVERNANCE_SCOPE` | local (local ou lan, sinon exit 2) | D0:250-254 |
| `CLUSTER_NAME`, `KUBE_CONTEXT` | mca-cluster, mca-cluster-context | D0:258-259 / D0:331 |
| `RECREATE_CLUSTER`, `CONFIRM_RECREATE` | 0, vide | D0:260-261 |
| `OMLX_BASE_URL`, `OMLX_CODE_MODEL`, `OMLX_UI_MODEL`, `OMLX_API_KEY_FILE` (défaut `$HOME/.omlx/api_key`), `OMLX_ALLOW_CIDR`, `SKIP_LLM_PREFLIGHT` (0) | | D0:263-268 |
| `MAX_FIX_ATTEMPTS` 3, `MAX_AGENT_STEPS` 40, `AGENT_TIMEOUT_SECONDS` 1800, `INFRA_RETRY_LIMIT` 2, `RENOVATE_INTERVAL_MINUTES` 15, `OSV_DB_CHECK_MINUTES` 0, `OSV_DB_ALERT_HOURS` 12, `CONTROLLER_POLL_SECONDS` 60, `MAX_CONCURRENT_FIXES` 1, `MAX_CONCURRENT_PREVIEWS` 1, `ARTIFACT_RETENTION_DAYS` 14 | | D0:270-280 |
| `WOODPECKER_TOKEN_FILE` | `.local/secrets/woodpecker-token.txt` | D0:281 |
| `PROJECTS_CONFIG_FILE` | `config/projects.yaml` | D0:282 |
| `DEMO_ENABLED` 1, `NODE_RESTART_MODE` auto, `FORCE_IMAGE_LOAD` 0 | | D0:283-285 |
| `MCA_LAN_PORT` 30080, `MCA_LAN_COMPUTERS` vide, `MCA_LAN_TUNNEL_PORT` 30090, `MCA_TUNNEL_WAIT_S` 30, `MCA_LAUNCHCTL` launchctl, `MCA_SSH` /usr/bin/ssh, `MCA_LAN_DIRS` | | D0:287-288, 1769-1793, 2889 |
| `FORGEJO_ADMIN_PASSWORD` (défaut `ChangeMe123!`), `SONAR_ADMIN_PASSWORD` (défaut `SonarChangeMe123!`) | | D0:298, 301 |
| `MCA_ETAT_FICHIER` | `.local/state/mca-etat.json` | D0:363 |
| `MCA_CONTRAT_LOCAL` | 0 (1 = contrat local de PROJECTS_CONFIG_FILE) | D0:3303, 4450 |
| `MCA_DEMARRAGE_EN_COURS` 0, `MCA_SANS_DEMARRAGE` 0, `MCA_PLATEFORME_SCRIPT` | | D0:491, 502, 505 |
| `MCA_CONSOLE_SESSIONS` | /tmp/mca-console | D0:424 |
| `MCA_MAC_HOSTS_FILE` /etc/hosts, `MCA_MAC_HOSTS_TMPDIR` /tmp | | D0:1279-1280 |
| `MCA_GOVERNANCE_VIA` | vm (vm ou lan) | D0:3214 |
| `MCA_PEER_NAME`, `MCA_PEER_CONTEXT`, `MCA_PEER_DIR`, `MCA_ADMIN_PEER` | vides | D0:1966, 2153, 2302, 3567 |
| `MCA_OMLX_CLI` | /Applications/oMLX.app/Contents/MacOS/omlx-cli | D0:4861 |
| `MCA_SOCKETFILTERFW` | /usr/libexec/ApplicationFirewall/socketfilterfw | D0:2868 |
| `MCA_RECETTE_SCRIPT` | `bin/acceptance_mca.sh` | D0:5711 |
| `MCA_GUIDE_JETON` 0 (posé par setup) ; `MCA_JALONS` | | D0:5137, 349 |
| `MCA_IN_DIAGNOSE` 0 | | D0:567 |
| `RENOVATE_OSV_SCRIPT` | `code/mca/renovate/osv_db_refresh.py` | D0:4427 |
| `CONFIRM_DESTROY`, `CONFIRM_REINSTALL_INFRA`, `CONFIRM_REMOVE_PROJECT`, `CONFIRM_GOVERNANCE` (0), `CONFIRM_ADOPT` (cité D0:41) | vides | D0:5771, 5751, 5711, 2118 |
| `GITOPS_MANAGED` | 0 | D0:5139, 5274, 5413 (continuation GitOps privée) |

Le script ne lit PAS `MCA_IMAGE_*` (voir §3). Les secrets sont chargés par `load_env_file` (D0:226-246, sans eval, l'environnement l'emporte).

### 1.3 Codes de retour visibles
- 0 : succès ; `--help` ; `--finalize-check` = phase 2 faite (D0:5957-5960 : `exit $?`).
- 1 : un échec dans `ST_FAILED` (D0:6089) ; `die` (D0:562) ; `--reinstall-infra-repo` en échec (D0:6000) ; finalize en échec (D0:5956) ; `finalize-check` non fait.
- 2 : option inconnue / usage / portée invalide (D0:218, 250-254) ; refus de propriété `platform_owner_check` (D0:5778 et suivants) ; refus de `--init-clone` ; `governance_steps_check` (D0:5742).
- 3 : aucun échec mais contrôle oMLX non joué (« les tests passent sauf oMLX »), D0:6090 (`ST_SKIPPED`).
- 130 : Ctrl+C pendant la saisie du mot de passe (D0:1318).
- Code de la commande déléguée repris tel quel pour : `--governance-check` (D0:5899-5906), `--governance-prove`, `--governance-prove-protection`, `--governance-follow`, `--governance-switch`, `--governance-diff` (le code de governance_diff.py), `--platforms-check`.
- `on_error` (D0:581) : sur ERR affiche « installation interrompue (code C, ligne L) » et sort avec le code `$?` ; `trap cleanup EXIT` D0:583.

## 2. Appels à Python : liste exhaustive (grep `python`, relu zone par zone)

Python n'est appelé nulle part ailleurs (aucun `python ` sans `3`, aucun `uvicorn`). Les conversions YAML→JSON passent par **ruby**, pas Python (D0:680, D0:3390 ; voir §5).

### Type 1 : fichier Python du projet exécuté sur le Mac (5 appels)

| Ligne | Cible | Commande | stdin / sortie / code |
|---|---|---|---|
| D0:63 | `code/mca/acceptance/gitops_lan.py` | `exec python3 -I "$RACINE/code/mca/acceptance/gitops_lan.py" master "$@"` | tous les arguments restants après `--governance-master` ; `exec` : le script ne reprend jamais la main, stdout/stderr/code = ceux de Python |
| D0:1748 (`lan_mac_route`) | `code/mca/tools/lan_macs.py` | `R="$(trap - ERR; python3 -I .../lan_macs.py route "$1" 2>/dev/null)" \|\| return 1` | argument = nom du Mac ; stdout = une ligne « VIA HOST ADDRESS » (`read -r LAN_VIA LAN_HOST LAN_ADDRESS <<<"$R"`, D0:1749-1750) ; vide/échec = Mac introuvable (code 1 de la fonction) ; stderr jeté |
| D0:1986 (`governance_diff_run`) | `code/mca/tools/governance_diff.py` | `python3 .../governance_diff.py diff --old "$OLD" --old-addr "$OLD_ADDR" --new "$NEW" --new-addr "$NEW_ADDR" ${FORMAT:+"$FORMAT"}` (sans `-I`) | aucune entrée stdin ; stdout passé tel quel (affiché, ou capturé en `DETAILS` D0:2004 pour l'aperçu de `--governance-switch`) ; le code de retour est celui de la fonction (appelé en D0:5886 avec `GDIFF_RC`) ; `--json` transmis. Validation préalable des noms dans le shell (D0:1977-1981, code 2) |
| D0:4299 (`validate_contract`) | `code/mca_core.py` | `jq -c --arg n "$N" '.projects[] \| select(.name==$n)' "$TMP_ROOT/projects.json" \| python3 -I "$RACINE/code/mca_core.py" validate-contract 2>&1` | stdin = un objet projet JSON (le jq filtre) ; stdout+stderr = liste de problèmes, une par ligne ; code ≠ 0 = contrat invalide : chaque ligne est affichée par `warn "contrat de $N : …"`, MISSING=1, puis `die` (D0:4299-4304). **Contrat : sous-commande `validate-contract` de mca_core.py, stdin JSON d'un projet, sortie texte ligne par ligne, code 0/≠0.** |
| D0:5541 (`gitops_token`) | `code/mca/acceptance/gitops_token.py` | `jq -nc … '{gateway,forgejo,woodpecker,account,password,client_id,file,acquire:true}' \| python3 .../gitops_token.py` (sans `-I`) | stdin = JSON (le mot de passe admin Forgejo y passe, jamais en argument) ; la sortie n'est pas capturée ici (à vérifier dans gitops_token.py) ; code utilisé par `gitops_token \|\| return 1` (D0:5682). Chemin GitOps privé (continuation, `GITOPS_MANAGED=1`) |

Cas voisin (traité en type 2 mais importe du code du projet) : D0:5121-5128 `python3 -I - … <<'PYBROWSER'` fait `sys.path.insert(0, code/mca/console)` puis `from navigateurs import Gestionnaire; Gestionnaire(root).ouvrir(platform, url, contexte=context)`. Arguments : RACINE, CLUSTER_NAME, CTX, URL. Utilisé seulement si `mac_hosts_est_prive`, sinon `open "$1"` (D0:5119-5132). La sortie/ le code décident du `warn "Ouverture impossible"` (D0:5143 etc.).

### Type 2 : Python en ligne sur le Mac (7 occurrences, lignes de code propre)

| Ligne | Forme | Taille | Que fait-il | Entrées / sorties |
|---|---|---|---|---|
| D0:2690-2709 (`governance_align_infra`) | `python3 -I - "$VALUES" "$W/generated.yaml" <<'PYALIGN'` | 19 l. | remplace par regex binaire le seul bloc `images:` de `values-published.yaml` en gardant les octets hors bloc (CRLF, commentaires) | argv = fichier cible, fichier généré ; écrit le fichier cible ; `SystemExit("bloc images introuvable ou ambigu")` = échec (avec `set -e` : arrêt) |
| D0:2896-2902 (`lan_remote_identity`) | `python3 -I -c '…' ssh -n -o BatchMode=yes …` | 5 l. | lance `ssh` avec `subprocess.run(timeout=20)`, code 124 si délai ; but : même groupe de processus que l'appelant | stdout = JSON de `bin/platform_mca.sh status --json` distant (D0:2903), code récupéré par `RC=$?`, 43 = dossier absent, 255 = SSH absent ; analysé ensuite par `jq` (D0:2908-2912) |
| D0:3506-3522 (`governance_admin_save`) | `python3 -c '…' "$GA_FILE" <<<"$GA_STATE"` | 17 l. | lit un JSON sur stdin et l'écrit atomiquement (mkstemp + fsync + os.replace) | stdin = `$GA_STATE` ; argv[1] = `.local/state/gitops-admin-uat.json` |
| D0:3545 (`governance_admin_locked`) | `python3 -c 'import fcntl; fcntl.flock(9, fcntl.LOCK_EX)' \|\| return 2` | 1 l. | pose un verrou exclusif sur le descripteur 9 (flock absent de macOS) ; le verrou dure jusqu'à la fin du sous-shell (commentaire D0:3542-3543) | fd 9 = fichier `gitops-admin-uat.lock` ouvert par le bloc `{ … } 9>…` (à vérifier, lignes D0:3544+ non relues en entier) |
| D0:3677 (`governance_admin_baseline`) | `ID="$(python3 -c 'import uuid; print(uuid.uuid4())')"` | 1 l. | génère un UUID | stdout = l'identifiant |
| D0:5580-5594 (`gitops_finalization_verified`) | `printf '%s' "$FJ_BODY" \| python3 -c '…' "$WOODPECKER_HOST"` | 15 l. | analyse la liste JSON des webhooks Forgejo : cherche un webhook actif `http://<hôte woodpecker>/api/hook?access_token=…` avec événements push et pull_request, sans afficher le jeton | stdin = JSON ; code 0 si valide, 1 sinon (c'est la valeur de retour de la fonction) |
| D0:5600-5607 (`gitops_mac_registry_matches`) | `python3 - "$FORGEJO_HOST" "$TRAEFIK_LB_IP" <<'PYDNS'` | 7 l. | `socket.getaddrinfo` du nom Forgejo : vrai si l'ensemble des adresses = {IP de Traefik} | code 0/1 |
| D0:5121-5128 | PYBROWSER (voir ci-dessus) | 6 l. | | |

Total lignes de Python en ligne (hors PYBROWSER déjà compté) : ~65 lignes.

### Type 3 : Python exécuté dans le pod du contrôleur (11 sites ; 9 via `controller_exec_py`, 2 directs)

Fonction d'aide (D0:4486-4488) : `controller_exec_py() { kc -n mca-system exec deploy/mca-controller -- python3 -c "$1"; }` (sans `-c controller`, donc conteneur par défaut ; à vérifier s'il y a plusieurs conteneurs : les appels directs D0:435 utilisent `-c controller`). Le script n'appelle `curl` ni depuis le Mac ni depuis le pod pour le contrôleur : toujours Python `urllib` sur `http://127.0.0.1:8000`. **Jeton : lu dans l'environnement du pod (`os.environ['MCA_API_TOKEN']`), en-tête `Authorization: Bearer`.** Le jeton n'est pas lu par le Day-0 pour ces appels (en revanche D0:1637, 5526, 5981, 6029 lisent le Secret `mca-api-token` pour d'autres usages).

| Ligne | Route | Parse de la réponse | Usage |
|---|---|---|---|
| D0:374-379 (dans `plateforme_etat_deduire`) | GET `/healthz` + GET `/api/state` (Bearer) | Python imprime `{"test": bool(healthz.accelerated) or bool(state.demo_hold)}` ; Day-0 : `jq -e '.test == true'` | déduire l'état « pause test » ; erreurs ignorées (`\|\| true`) |
| D0:435-441 (`plateforme_pause_api`, direct, `exec deploy/mca-controller -c controller -- python3 -c … "$1"`) | POST `/api/admin/platform-pause`, corps `{"action": poser\|lever, "par": "platform_mca.sh <action>"}`, timeout 120 s | imprime le corps ; `HTTPError` : imprime le corps d'erreur et `sys.exit(1)` ; Day-0 : `jq -r '(.non_retenus // []) \| length'`, `jq -r '.non_retenus \| join(" ")'`, `jq -r '.error // empty'`, `grep -q "token Woodpecker non configuré"` | appelée par `plateforme_reappliquer_pause` (D0:447). Appelée aussi depuis ailleurs ? à vérifier (grep : seule occurrence d'appel D0:447) |
| D0:457 | GET `/healthz` | imprime `.get('paused')` ; Day-0 compare à `"True"` | avertir « contrôleur en pause alors que l'état est … » |
| D0:4476 (`wait_repromotion`) | GET `/api/state` | imprime `['tasks'].get('$KEY',{}).get('state','')` ; `$KEY` (« repo#pr ») est interpolé DANS le code Python par le shell | boucle 40 × 10 s ; états `promoted`, `rolled-back`, `escalated` |
| D0:4525 (`verify_security_debt`) | GET `/api/state` | imprime `json.dumps(state.get('security_debt',{}))` ; analyse jq ensuite (à vérifier) | `--verify` |
| D0:4569 (témoin Renovate) | GET `/api/state` | imprime `{renovate: state.renovate, now: time.time()}` | `--verify` ; `/api/state.renovate` (commentaire D0:4556) |
| D0:4654-4655 (`verify_operations`) | GET `/healthz` + GET `/api/state` | Python calcule et imprime un JSON : `healthz`, `halted`, `demo_hold`, `demo_hold_expired`, `platform_pause`, `old_previews` (tâches avec `preview.state=='active'` et âge > `PREVIEW_MAX_AGE_SECONDS`, défaut 7200, lu dans l'environnement du pod), `reopen_failed` (tâches `relaunch_failed`), `max_age`, `renovate`, `now`, `poll` (`CONTROLLER_POLL_SECONDS` du pod) ; Day-0 analyse avec jq (ex. `.healthz.state_volume`, D0:4665) | **la plus grosse logique métier embarquée : filtrage des tâches fait en Python dans le pod** |
| D0:5303 (`finalize`, après redémarrage) | GET `/healthz` (sans jeton) | imprime le corps brut ; Day-0 : `jq -e '.signature_key == true and .woodpecker_token == true'` | `die` si faux (D0:5304) |
| D0:5393 (`validate_project_reference`) | GET `/api/state` | imprime `json.dumps(state.get('reference',{}))` ; Day-0 : `jq -e --arg n "$N" '.[$n].detected == true'` | validation du « résultat négatif de référence » |
| D0:5565-5570 (`gitops_controller_credentials`) | aucune route : lit des fichiers et l'environnement du pod | calcule SHA-256 de `os.environ['WOODPECKER_TOKEN']` et de la clé publique montée (`WOODPECKER_SIGNATURE_KEY_FILE`, défaut `/etc/mca-secrets/woodpecker-public-key.pem`), compare aux empreintes calculées sur le Mac (`$token_hash`, `$key_hash` interpolés dans le code) ; `sys.exit(0 si égal, 1 sinon)` | vérifie que le contrôleur a bien le jeton et la clé à jour ; sans rien afficher |
| D0:5965-5973 (`--resume-project`, direct sans `-c`) | POST `/api/admin/resume-project`, corps `{"project": argv1, "reason": argv2}` (Bearer) | imprime le corps ; `HTTPError` : imprime le corps et exit 1 ; Day-0 : affiche le JSON, `die "reprise refusée"` si échec ; puis `wait_repromotion "$RESUME_OUT"` qui lit `jq -r 'select(.repromoting) \| "\(.repromoting.repo)#\(.repromoting.pr)"'` (D0:4466-4467) | |

Routes présentes dans le Day-0 : `/healthz`, `/api/state`, `/api/admin/platform-pause`, `/api/admin/resume-project`. **Absentes du Day-0** (grep négatif) : `forget-project`, `demo-hold` en route (le mot `demo_hold` n'apparaît que comme clé JSON d'état : D0:378, 556-559, 4655). Le contrôleur est aussi lu par les sondes du chart (§3).

Autre exécution dans le pod du contrôleur, sans Python : D0:2452 `kc … exec deploy/mca-controller -c controller -- cat "/app/$F"` comparé par `diff -q` à `code/mca_controller.py` et `code/mca_core.py` (fonction `controleur_pod_egal_depot`, D0:2449-2459). **Contrat : le fichier `/app/mca_controller.py` et `/app/mca_core.py` doivent exister dans l'image du contrôleur et être identiques au dépôt.** Appelé aussi par `verify_local_images_alignment` (D0:4031).

### Type 4 : Python dans un manifeste Kubernetes généré ou publié

| Ligne | Objet | Image | Commande / fichier |
|---|---|---|---|
| D0:4919-4943 (`preflight_llm`, heredoc non quoté `<<EOF` donné à `run_job_and_wait mca-workers mca-llm-preflight 300`) | Job `mca-llm-preflight` (namespace mca-workers) | `${REPAIR_IMAGE}` (mca-repair-node) | `command: ["python3", "/opt/mca/llm_preflight.py"]` ; le fichier est COPIÉ DANS L'IMAGE par `code/images/Dockerfile.repair-node:13` (`COPY mca_worker_common.py run_repair.py llm_preflight.py /opt/mca/`) et `Dockerfile.ui-runner:23`. Variables : OMLX_BASE_URL, OMLX_CODE_MODEL, OMLX_UI_MODEL, OMLX_API_KEY (Secret `omlx-credentials`). Contrat de sortie : code 0 = ok, code de sortie du conteneur 3 = « oMLX indisponible », 1 = autre échec ; le Day-0 lit `.status.containerStatuses[0].state.terminated.exitCode` (D0:4948) et cherche dans les logs `oMLX INDISPONIBLE : clé refusée ou absente` / `oMLX INDISPONIBLE : arrêté ou injoignable` (D0:4950-4953) |
| D0:2078 (`governance_tree`) et D0:2684, 2731, 2737 (`governance_align_infra`) | fichier `mca/governance/files/osv_db_refresh.py` du dépôt d'infra publié | | `cp -f "$RENOVATE_OSV_SCRIPT"` (= `code/mca/renovate/osv_db_refresh.py`) vers l'arbre publié ; le chart (`code/gitops/infra-gitops/mca/governance/templates/renovate.yaml:6-12`) l'insère en ConfigMap `renovate-osv-script` via `.Files.Get "files/osv_db_refresh.py"` et `indent 4` ; le CronJob renovate le lance : `renovate.yaml:54` `command: ["/usr/bin/python3", "-I", "/etc/mca-osv/osv_db_refresh.py", "/usr/local/sbin/renovate-entrypoint.sh", "renovate"]` (image Renovate, `RENOVATE_IMAGE`, D0:314). Le Day-0 n'exécute pas ce script lui-même. Commentaire D0:4422-4426 |
| (pas dans le Day-0) `code/gitops/infra-gitops/sonarqube/resources/quality-gate.yaml:11-84` ConfigMap `sonar-quality-gate`, clé `apply_gate.py` (~73 l. de Python INLINE dans le YAML) ; Job PostSync `quality-gate.yaml:104-106`, image `docker.io/library/python:3.12-bookworm`, `python3 -I -B /etc/sonar-quality-gate/apply_gate.py` | | | Le Day-0 ne l'applique pas (Argo CD) ; il en lit seulement la ConfigMap `gate.json` avec ruby (D0:3388-3400) et le chemin `sonarqube/resources/quality-gate.yaml` (D0:2857, 2988, 3413, 3480). Cette image Python officielle doit figurer dans le cache (inventaire D0:871-880) |
| D0:5059-5100 (`test_network_isolation`) | Job `mca-netpol-test` | `${CITOOLS_IMAGE}` | `bash -c` : pas de Python (grep négatif) |
| D0:1422, 1510, 1566, 4131, 4195, 5008 | autres manifestes `cat <<EOF \| kc apply -f -` | | aucun Python (grep négatif) |

Aucun ConfigMap `--from-file` ne porte de .py depuis le Day-0 (les `--from-file` D0:1643, 3340 portent une clé oMLX et projects.yaml).

## 3. Ce que le script attend des images
- Cinq références locales, vides au départ : `CONTROLLER_IMAGE="" CITOOLS_IMAGE="" REPAIR_IMAGE="" UIRUNNER_IMAGE="" SONAR_SCANNER_IMAGE=""` (D0:318). Aucune référence écrite en dur (test_day0_generation.sh:241 le vérifie).
- Lecture : `local_image_ref ROLE` lit `$IMAGES_DIR/versions.lock` (lignes `LOCALIMAGE<TAB>rôle<TAB>référence`, D0:805-809) ; rôles `controller`, `ci-tools`, `repair-node`, `sonar-scanner`, `ui-runner` (D0:813-818). `ui-runner` seulement si `ui_runner_needed` (D0:818-824). Chargées par `load_local_image_refs` pour les modes install reconcile reload verify renovate-preflight reinstall galign (D0:5938).
- Fraîcheur : lignes `SRC` et `SRCFILE` de versions.lock + `hash_files` des sources (D0:834-852) ; archive `*.tar` vérifiée (`tar_label`, `tar_arm64_digest`). Le Day-0 recalcule donc un hachage des fichiers sources listés (dont `.py`) : **un changement de liste ou de méthode de hachage dans le futur binaire Go casse `local_image_sources_fresh`** (die « image locale obsolète »).
- Le Day-0 charge l'image du contrôleur dans le magasin et les nœuds (D0:1092-1102 : `container image load`, `kiac load image`).
- Il publie les références dans `values-published.yaml` (`infra_repo_values`, D0:2081-2105) : `images.controller`, `ciTools`, `repairNode`, `sonarScanner`, `uiRunner`, `renovate`, `alpine`, et `settings` (liste fermée, 8 clés) ; vérifie D0:4030 que le Deployment a un conteneur `controller` dont `.image == $CONTROLLER_IMAGE`.
- **Les variables `MCA_IMAGE_*` ne sont pas posées par le Day-0 mais par le chart** : `code/gitops/infra-gitops/mca/governance/templates/controller.yaml:60-64` (`MCA_IMAGE_CI_TOOLS`, `MCA_IMAGE_REPAIR_NODE`, `MCA_IMAGE_SONAR_SCANNER`, `MCA_IMAGE_UI_RUNNER`).
- Contrôleur dans le chart : conteneur `controller`, image `mca.image(controller)`, **aucune `command`/`args` : c'est l'ENTRYPOINT de l'image qui démarre** (controller.yaml:50-58), port 8000, readiness `GET /healthz` période 5 s, liveness `GET /healthz` délai 20 s période 20 s ; securityContext `readOnlyRootFilesystem: true`, drop ALL (controller.yaml:55-58). initContainer `alpine` : `chown -R 10001:10001 /var/mca-state` (controller.yaml:45-47).
- Inventaire des images (D0:871-880) : `grep -rhoE` des références `docker.io|ghcr.io|…` dans `code/mca`, `code/images`, `code/gitops`, `code/demo-app`, `mca_core.py`, `mca_controller.py` et le Day-0 lui-même, avec `--include='*.yaml' --include='*.py' --include='*.sh' --include='Dockerfile*'` : **toute référence d'image dans du code Go/YAML futur devra rester dans un fichier couvert par ce balayage ou l'inventaire échouera/ratera** (limitation : un `.go` n'est pas inclus).

## 4. Graphiques et fichiers de gouvernance (`code/gitops/`)
- `governance_tree DST` (D0:2072-2079) : `rm -rf DST`, `copy_tree code/gitops/infra-gitops` (copie exacte), crée `mca/governance/files/`, y copie `$PROJECTS_CONFIG_FILE` (`projects.yaml`), `osv_db_refresh.py` (die s'il manque), et génère `mca/governance/values-published.yaml` par `infra_repo_values`. Le dépôt d'infra est ensuite créé par `git init` + push (D0:2440-2446).
- Alignement (`governance_align_infra`, D0:2678-2760+) : clone le dépôt d'infra, remplace le bloc `images:` via PYALIGN, vérifie avec `yaml2json` (ruby) + `jq -S '.settings'` + `cmp`, copie `osv_db_refresh.py`, refuse tout fichier hors `values-published.yaml` et `files/osv_db_refresh.py` (D0:2721-2725), ouvre une PR (jq `-nc`, `fj POST …/pulls`).
- `grep -rn python code/gitops` (40 premières lignes) : 3 lignes seulement : `mca/governance/templates/renovate.yaml:54` (commande `/usr/bin/python3 -I /etc/mca-osv/osv_db_refresh.py …`), `sonarqube/resources/quality-gate.yaml:104` (image `docker.io/library/python:3.12-bookworm`) et `:106` (commande). (Le grep « .py » a de plus trouvé `apply_gate.py` en :11 et `osv_db_refresh.py` dans renovate.yaml:6, 12 ; chart: `values.yaml:13`.)
- Arborescence : `code/gitops/apps-gitops/{bases/demo-app,previews,production/demo-app}` ; `code/gitops/infra-gitops/{mca,argocd-apps,sonarqube,woodpecker}` ; `mca/governance/{Chart.yaml,values.yaml,templates/{_helpers.tpl,controller,lan,namespaces,networkpolicies,rbac,renovate,witness}.yaml}` ; `mca/{ci-profiles/node.yaml,controller/README.md,policies/README.md,tests-reference/README.md,workers/README.md}` ; `argocd-apps/{Chart.yaml,files/applicationset-previews.yaml,templates,values.yaml}`. `woodpecker/` : `helm-values`, `resources` (listé, non détaillé : à vérifier).
- Aucun fichier Python n'est copié ailleurs que `osv_db_refresh.py`. Le Day-0 ne copie ni `mca_controller.py` ni `mca_core.py` : il les compare seulement au pod (§2 type 3).

## 5. Complexité
- **Fonctions** : 342 définitions `nom() {` en colonne 0 (49 d'entre elles tiennent sur une seule ligne). Fonctions définies ailleurs (sourcées) non comptées : `platform_folder.sh` (sourcé D0:53), `governance_steps.sh` (sourcé si MCA_PAS_A_PAS_DIR, D0:54-57).
- **25 plus longues fonctions** (début ; longueur = du nom jusqu'au `}` de colonne 0) : governance_prove 2286 (135), setup_node_registry 1419 (133), governance_prove_protection 2175 (109), platforms_check 4742 (100), governance_align_infra 2678 (93), verify_operations 4640 (88), init_clone 69 (75), governance_admin_revert 3778 (74), finalize 5275 (73), ensure_cluster 912 (72), lan_collect 2948 (70), governance_admin_locked 3525 (66), gitops_day0 5645 (62), test_registry_pull 4976 (60), validate_project_reference 5358 (59), renovate_preflight 1029 (57), governance_align_copy 2510 (56), governance_follow 3136 (55), preflight_llm 4914 (52), deploy_argocd 4158 (49), test_network_isolation 5056 (46), governance_switch 3213 (44), mac_hosts_appliquer 1305 (43), verify_local_images_alignment 3999 (40), governance_admin_check 3730 (38). (Aussi `load_env_file` 226 : 21 lignes, non 108 comme un premier calcul brut le laissait croire.)
- **Programme principal** hors fonctions : de D0:5742 à 6090 (~350 lignes : `case "$MODE"` D0:5942-6088 ; bloc `--destroy` D0:5771-5830, etc.) + analyse des options D0:160-218 + paramètres D0:250-340.
- **Heredocs** : 18 `<<` au total : 8 manifestes Kubernetes donnés à `kc apply -f -` ou `run_job_and_wait` (D0:1422, 1510, 1566, 4131, 4195, 4919, 5008, 5059) ; 1 fichier de valeurs Helm Argo CD (D0:4164, `cat > argocd-values.yaml <<'EOF'`) ; 3 heredocs Python (D0:2690, 5121, 5600) ; 3 textes affichés/valeurs (D0:1241, 1252, 2013, 2025, 2082 = `infra_repo_values`) ; 1 liste lue en boucle (D0:2849). Décompte exact par type : à vérifier pour D0:1241/1252/2013/2025.
- **trap** : 2 pièges globaux `trap on_error ERR` (D0:582) et `trap cleanup EXIT` (D0:583) ; 1 piège local INT/TERM pendant la saisie sudo (D0:1318, annulé D0:1345 et en cas d'erreur D0:1319) ; 47 lignes avec `trap - ERR` dans des `$(…)` (sous-shells qui héritent du piège sous `set -E`, D0:642, 652-674, 721, 1748, etc.), conséquence directe de `set -Eeuo pipefail`.
- **Verrous** : un verrou fichier pour la recette administrateur : `.local/state/gitops-admin-uat.lock` + `python3 -c 'import fcntl; fcntl.flock(9, LOCK_EX)'` (D0:3525-3560, commentaire « flock absent de macOS » implicite). Aucun autre `flock` ni `mkdir`-verrou trouvé par grep.
- **Sous-shells en arrière-plan** : grep `& *$`, `wait` : aucun `&` de fin de ligne ni `wait` bash (seuls `kc wait` de kubectl et `--wait` de Helm : D0:973, 1502, 1583, 4194). Le « même groupe de processus » du budget de `diagnose` est géré à part (D0:2898-2900).
- **« bash 3.2 »** : 3 commentaires contenant « bash 3 » (D0:690, 712, 5460) ; piège connu : tableau vide sous `set -u` (D0:712-714), `command curl` qui déclenche ERR (D0:690).
- **jq** : 312 occurrences de `jq ` (300 lignes), dont 90 avec `-e`. Python pour JSON : seulement dans les cas du §2. **YAML→JSON par ruby** : `yaml2json()` D0:680 (`ruby -ryaml -rjson`), plus 1 bloc ruby de ~12 lignes D0:3390-3402 (`governance_gate_yaml`, ConfigMap `sonar-quality-gate`). `ruby` fait partie des outils exigés (liste D0:741 : kiac container helm kubectl jq curl openssl shasum tar git ruby base64). Autres tests/outils annexes en ruby : `code/mca/acceptance/ui_timeout.rb` (non lu).
- **Analyse de JSON/YAML par sed/awk/grep (au lieu de jq)** : peu : `sed -n 's/^CLUSTER_NAME="\{0,1\}…/p' config/mca.env` (lecture d'un fichier .env, pas JSON : D0:91, 110, 4746) ; `awk` sur `versions.lock` / `images.txt` (TSV : D0:807, 837, 1098, 2487…) et sur la sortie de `kubectl get nodes --no-headers` (D0:~490) ; `grep -q "token Woodpecker non configuré"` sur une réponse JSON d'erreur (D0:449) ; `grep -q 'BEGIN PUBLIC KEY'` (D0:5551). Pas de JSON analysé par expression régulière trouvé hors ce dernier cas (non exhaustif).
- **kubectl via `kc`** et API Forgejo/Woodpecker via `fj`/`wp` (curl + jq, D0:645-680) : environ 300 appels `kc` (grep non fait ligne à ligne, ordre de grandeur).

## 6. Tests existants qui touchent le script (`code/tests/`)
Mécanismes observés (non exhaustif, lecture ciblée) :
- **Chargement des fonctions sans exécuter le programme** : `export MCA_SOURCE_ONLY=1` puis `source …/mca-init-day0-kiac_mca.sh` (le script fait `return 0` D0:5736-5740) : test_day0_generation.sh:14,24 ; test_governance.sh:22,27 ; test_governance_admin.sh:8,11 ; test_governance_verify.sh:15,19 ; test_governance_pas_a_pas.sh:14,19 ; test_lan.sh:15,25,32 ; test_mac_hosts.sh:66,75 ; test_platform_owner.sh:184,217 ; test_plateforme.sh:263-273,630 ; test_download_script_helpers.sh:8,80 ; test_bench_check.sh:76-81 (même variable pour l'autre script).
- **Exécution réelle du script avec `MCA_SOURCE_ONLY=` vide ou 0** pour tester l'analyse d'options : test_governance.sh:146 (option inconnue), :336 (`--governance-status` avec `PATH="$OUT/statut-bin:$PATH"` = faux binaires), :462 ; test_governance_verify.sh:243 (`--help`) ; test_governance_admin.sh:304 (`--governance-admin-guard --json`) ; test_mac_hosts.sh:123 (`--update-hosts` avec `FAUX_IP`) ; test_platform_owner.sh:130-141 (`--update-hosts` refusé).
- **Copie dans un dossier jetable** (`$P/bin`) : test_confirmations_destruction.sh:21 (copie du script et de teardown/acceptance/reset, puis `--destroy` en :103-104 avec `< /dev/null`) ; test_plateforme.sh:18 (copie de platform_mca.sh, acceptance, Day-0, resume-and-update) ; test_gitops_remove.sh:195, 536-539 (lit le Day-0, remplace le marqueur `if [ "${MCA_SOURCE_ONLY:-0}" = "1" ]; then` par `source <feuille>` puis écrit la copie dans `owner/bin/`) ; test_gitops_prepare.sh:426.
- **Faux Day-0** (le test écrit un faux `bin/mca-init-day0-kiac_mca.sh` qui imprime un JSON) : test_bench_check.sh:34 ; test_governance_pas_a_pas.sh:377-387, 441 ; test_governance_verify.sh:513 ; test_gitops_status.sh:306 (fichier à une ligne de commentaire).
- **Extraction de fonctions par `sed -n '/^fn() {/,/^}/p'`** : test_kube_context.sh:18, 55, 92 (bloc `destroy`) ; test_recette_helpers.sh:1093 (`renovate_suspend_selon_etat`), :570-640 (`--remove-project`, `PROJECTS_CONFIG_FILE`, `MCA_RECETTE_SCRIPT` = faux kit, `ENV_FILE`/`SECRETS_FILE` factices).
- **Grep statique du texte du script** : test_day0_generation.sh:241 (aucune référence d'image locale en dur), :305 (`kiac_connait_le_cluster` défini une fois) ; test_governance_verify.sh:162 (aucune porte écrite dans le Day-0) ; test_download_script_helpers.sh:65, 291, 321-322 (`apple/container ne démarre pas` pour le Day-0 et `--destroy`) ; test_lan.sh:187 (ruby : l'ordre de `lan_traefik_apply` / `coredns_apply` dans `setup_gateway_dns`), :626 (Python : piège ERR du relevé LAN) ; test_mac_hosts.sh:204 (Python/TTY pour `verify`) ; test_platform_folder.sh:96, test_platform_owner.sh:127 (boucle sur tous les points d'entrée de `bin/`).
- Côté Python (appellent le script ou ses contrats ; liste issue de `grep -l`, non lus) : test_carte_des_tests.py, test_console_*.py (chapitres, catalogue, execution, deroule, fil, lancement, scenario, confirmations, identifiants, ui), test_mca_controller.py, test_gitops_lan.py, test_gitops_prepare_parts.py, test_platform_fleet.py, test_diagnostic_helper.py, test_recette_etat.py, test_ui_governance.py. Les outils `code/mca/tools/{bench_check.sh,governance_scenario.sh,governance_diff.py,diagnostic_helper.py,platform_folder.sh,platform_fleet.py}` mentionnent aussi le nom du script.
- Tests de fonctions Python appelées : `lan_macs.py`, `governance_diff.py`, `gitops_lan.py`, `gitops_token.py`, `mca_core.py validate-contract` : tests propres non relevés (hors périmètre).

## 7. Synthèse

### (a) Total des appels à Python
| Type | Nombre | Lignes |
|---|---|---|
| 1 : fichier du projet, sur le Mac | 5 (+1 import console, voir type 2) | D0:63, 1748, 1986, 4299, 5541 |
| 2 : Python en ligne, sur le Mac | 7 | D0:2690, 2896, 3506, 3545, 3677, 5121 (import projet), 5580, 5600 (8 occurrences en comptant PYBROWSER ; 7 sans) |
| 3 : Python dans le pod du contrôleur | 11 sites (9 `controller_exec_py` : D0:374, 457, 4476, 4525, 4569, 4654, 5303, 5393, 5565 ; 2 directs : D0:435, 5965) | |
| 4 : Python dans un manifeste | 1 Job généré par le Day-0 (D0:4919-4943, `llm_preflight.py` de l'image repair-node) ; 1 ConfigMap publiée par le Day-0 (D0:2078 → chart renovate.yaml, CronJob renovate.yaml:54) ; 1 Job du chart non écrit par le Day-0 (quality-gate.yaml:104-106) | |

### (b) Dépendances à « python3 présent dans l'image du contrôleur »
Toute casse si l'image du contrôleur (`docker.io/local/mca-controller:…`) n'a plus `python3` :
1. `controller_exec_py` entier (D0:4486) : donc D0:374 (état déduit pause/test), 457, 4476 (re-promotion), 4525 (dette de sécurité), 4569 (témoin Renovate), 4654 (`verify_operations`), 5303 (finalisation : /healthz), 5393 (référence), 5565 (empreintes jeton/clé) ;
2. D0:435 (pause de la plateforme par API) et D0:5965 (`--resume-project`) ;
3. Contrat de l'environnement du pod : variables `MCA_API_TOKEN`, `WOODPECKER_TOKEN`, `WOODPECKER_SIGNATURE_KEY_FILE` (défaut `/etc/mca-secrets/woodpecker-public-key.pem`), `PREVIEW_MAX_AGE_SECONDS`, `CONTROLLER_POLL_SECONDS` lues par ces fragments ;
4. Contrat HTTP : `127.0.0.1:8000`, routes `/healthz` (JSON avec `paused`, `accelerated`, `signature_key`, `woodpecker_token`, `state_volume{used_pct,state_json_bytes,free_mb}`), `/api/state` (clés `demo_hold`, `tasks{preview,relaunch_failed,state}`, `halted`, `demo_hold_expired`, `platform_pause`, `renovate`, `security_debt`, `reference`), `/api/admin/platform-pause`, `/api/admin/resume-project` ;
5. Présence de `kubectl exec` possible dans le pod (image avec `cat` pour D0:2453 : pas Python mais utilisé) et de `/app/mca_controller.py`, `/app/mca_core.py` (D0:2451-2453) : `controleur_pod_egal_depot` casserait si le contrôleur n'est plus un script Python du dépôt (comparaison à `code/mca_controller.py` / `code/mca_core.py`).
Dépendances voisines qui touchent d'autres images Python : `llm_preflight.py` dans repair-node ; `python3` dans l'image Renovate (`/usr/bin/python3`, renovate.yaml:54) ; `docker.io/library/python:3.12-bookworm` (quality-gate.yaml:104).

### (c) Dépendances à « python3 présent sur le Mac »
- `python3` (système macOS, sans venv ; `-I` sauf D0:1986 et D0:5541 et D0:3506, 3545, 3677 qui n'utilisent pas `-I`) : D0:63, 1748, 1986, 2690, 2896, 3506, 3545, 3677, 4299, 5121, 5541, 5580, 5600.
- Le script exige `ruby` (D0:741, 680, 3390) mais ne liste pas `python3` dans les outils requis (D0:741 : kiac container helm kubectl jq curl openssl shasum tar git ruby base64) : l'absence de python3 ne serait détectée qu'à l'exécution de l'appel (à vérifier s'il existe un autre contrôle dans `validate_inputs`).
- Fichiers Python du projet exécutés sur le Mac : `gitops_lan.py`, `lan_macs.py`, `governance_diff.py`, `mca_core.py`, `gitops_token.py`, `console/navigateurs.py`.
- Dépendance indirecte : `flock` Python (verrou) ; `python3 uuid` ; `socket.getaddrinfo` (résolution du Mac : mDNS/`/etc/hosts`).

### (d) Les 5 zones les plus complexes (faits)
1. **`governance_prove` (D0:2286, 135 l.) + `governance_prove_protection` (D0:2175, 109 l.) + `governance_admin_*` (D0:3478-3860 environ : `governance_admin_locked` 66 l., `revert` 74 l., `check` 38 l.)** : PR de test, fusion, verrou flock, états JSON signés avec `schema_version`, `jq` à `select(...)` complexe (D0:3550-3560), deux plateformes et ssh.
2. **`setup_node_registry` (D0:1419, 133 l.) + `ensure_cluster` (D0:912, 72 l.) + `trim_nodes` / chargement d'images** : manipulation du cluster kiac, des VM `container`, de registries.yaml et redémarrage des nœuds ; contraintes bash 3.2 (D0:712) et hôtes/DNS ; dépend de `kiac`, `container`.
3. **`--verify` : `verify_operations` (D0:4640, 88 l.), `platforms_check` (D0:4742, 100 l.), `verify_local_images_alignment` (D0:3999, 40 l.) et la chaîne `case verify` D0:6020-6088** : plus de 20 contrôles, Python inline dans le pod (D0:4654 : logique de filtrage de tâches), jq, mDNS, disques, registre, isolation réseau (Jobs), oMLX.
4. **Gouvernance et LAN : `lan_collect` (D0:2948, 70 l.), `lan_remote_identity` (D0:2889), `governance_align_infra` (D0:2678, 93 l.), `governance_follow` (55 l.), `governance_switch` (44 l.), `governance_align_copy` (56 l.)** : ssh vers l'autre Mac, empreintes d'image, PR du dépôt d'infra, regex binaire Python (PYALIGN), table `MCA_LAN_COMPUTERS`.
5. **Finalisation et GitOps privé : `finalize` (D0:5275, 73 l.), `gitops_day0` (D0:5645, 62 l.), `validate_project_reference` (D0:5358, 59 l.), `acquire_wp_token` + `activate_woodpecker_repo`** : OAuth2/jeton Woodpecker, webhooks Forgejo analysés en Python, attente de pipelines de référence, empreintes du jeton comparées dans le pod ; machine d'états `needs_token/needs_finalize/needs_governance/token_verified/finalized/services_installed` (D0:5680-5705) avec `GITOPS_MANAGED`.

### Constat pour la décision d'absorption (hors faits, à ne pas lire comme une recommandation)
- Les appels à Python se rangent en deux familles : 7+5 appels « utilitaires » du Mac (verrou, uuid, DNS, écriture atomique, regex binaire, sous-processus à délai, lecture de webhooks) qui n'ont aucune dépendance au contrôleur, et 11 appels qui **utilisent Python comme client HTTP du contrôleur depuis l'intérieur de son pod** (parce que le jeton `MCA_API_TOKEN` n'existe que dans l'environnement du pod). Remplacer Python par un binaire Go dans l'image du contrôleur impose soit d'y garder `python3`, soit d'embarquer un sous-commande (par ex. `controller-cli state|healthz|platform-pause|resume-project`) dont les sorties JSON doivent rester identiques, soit de lire le jeton ailleurs (Secret `mca-api-token`, déjà lu par le Day-0 D0:1637, 5526, 5981, 6029).
