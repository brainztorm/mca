# Conception des tests de parité (lots T1 à T8) et des simulateurs — MCA-389

Ce document conçoit, cas par cas et sans marge d'interprétation pour l'exécuteur, les quatre simulateurs manquants, les dépendances nouvelles du banc et l'ensemble des cas à écrire aux lots T1 à T8 pour les 47 contrats du registre partiel (`test-writing-guide.md` §4) et les 62 commandes du périmètre (`commands.md`).

## 0. Cadre, référence et règles communes

- **Référence du code relevé.** Tous les renvois `fichier:ligne` ci-dessous sont relevés sur `main` à `a077babd` (après fusion d'MCA-403 en `faaa1285`, qui corrige notamment le `EPERM` macOS de `mca_ui_test.py`, ajoute `mca-studio3=MacStudio3` dans `config/mca.env`, durcit le nettoyage des groupes de processus dans `run_repair.py`, `diagnostic_helper.py`, `lancer_controles.py`, `console/execution.py`, `console/releve.py`, `gitops_prepare.py`, `gitops_lan.py` et expose « Choisir le master » dans `console/plateforme.py`). Au lot B0 (B0.4 + rapprochement R-11 de `risks.md`), `code/tests/contract/reference.sha` passe de `4bfb5b11` à `a077babd` (ou le `HEAD` de `main` au moment de B0) et l'excuse `xfail` C-068 macOS est retirée.
- **Décisions en vigueur appliquées sans reposer de question.** La partie « Tests » de la console est hors du périmètre Go (décision 24) ; le code Go déjà écrit pour elle reste hors réception, remis à MCA-404 (décision 25) ; aucune preuve sur `miniserver`, tout essai Linux passe par Apple `container` (décision 26) ; plateforme entièrement Go sur un Mac au lot Go 10 (décision 20.1) ; « Arrêter » pendant un test remet les tests à zéro par un appel interne, sans commande publique de remise à zéro ni de sortie de test en Go (décision 27.1) ; confirmations à l'écran des commandes destructrices déjà appliquées dans `.claude/settings.json` (décision 28.1).
- **Déduit des décisions (retenu sans question).**
  1. Le cluster simulé (`fakes/cluster_cli.py`) et le partenaire SSH simulé (`fakes/peer_mac.py`) utilisent des façades POSIX `#!/bin/sh` + `/usr/bin/curl` dans `<case_root>/bin/` qui parlent au serveur HTTP local du banc (`127.0.0.1:<port>`). Cette architecture se déduit directement de B0.1 (`confine.py` interdit à la cible `go` d'exécuter tout interpréteur Python/Ruby/Perl dans le processus confiné, tout en autorisant `/bin/sh`, `/usr/bin/curl`, `<case_root>/bin/` et `127.0.0.1`). Elle garantit en outre un état unique partagé en mémoire avec `FakeKube` et `World`.
  2. La résolution Bonjour réelle de C-130 (`lan_macs.py:59`) est jouée dans un conteneur Linux Apple `container` minimal avec un fichier `/etc/hosts` monté en lecture seule par cas (`-v <case>/hosts:/etc/hosts:ro`), ce qui se déduit de la décision 26 (Apple `container` pour Linux) et évite tout `sudo` sur `/etc/hosts` du Mac hôte.
  3. Les seize contrats sortis (`contracts.md`, décision 24) et les 53 commandes sorties (`commands.md`) ne reçoivent aucun nouveau cas ici ; la console Go et ses écrans sont testés avec le catalogue filtré du périmètre (`commands.md`), sans entrée « Tests ».
- **Règles de validité de chaque cas (`test-writing-guide.md` §1 à §3).**
  - Tout cas porte `@pytest.mark.contract("C-XXX")` et, lorsqu'il exerce une commande du catalogue (`commands.md`), `@pytest.mark.command("<id>")`. Un cas réservé à la cible Go porte `@pytest.mark.needs_go` (et ne bloque pas la réception de la référence sur `MCA_CONTRACT_TARGET=python`). Un cas strictement Python porte `@pytest.mark.python_only`.
  - Chaque cas est autonome (données neuves sous `tmp_path`, aucun état partagé entre cas), confiné (`confine.py` : aucune écriture hors `case_root`, aucun réseau sortant hors `127.0.0.1`, aucun accès à `.local/secrets/` ni à `MCA_ETAT_FICHIER` réel du dépôt).
  - Niveaux de comparaison (`test-strategy.md` §5) : **B** (octets/JSON canonique exact après normalisation `normalize.py`), **J** (structure JSON / champs sémantiques / sous-chaînes normées), **L** (équivalence logique d'état final : SQLite, dépôt Git, objets Kubernetes simulés, écran de terminal lu).
  - Tout cas doit échouer contre les quatre variantes d'`implementation_nulle.py` (vide, écho, code 0 silencieux, délégation vers Python/Bash sur la cible `go`).

---

## 1. Conception des quatre simulateurs manquants

Les quatre simulateurs complètent `code/tests/contract/fakes/` et `code/tests/contract/harness/` sans supprimer aucune doublure existante (`fakes/world.py`, `fakes/kube.py`, `fakes/gitforge.py`, `fakes/sonarqube.py`, `fakes/openai_api.py`, `fakes/server.py`, `fakes/platform.py`, `fakes/path_stubs.py`, `fakes/openhands-fake/`).

### 1.1 Cluster simulé à état (`fakes/cluster_cli.py`)

**Rôle.** Servir un cluster Kubernetes + kiac + Helm + Apple `container` cohérent et persistant pendant toute la durée d'un cas, partagé entre les appels CLI (`kubectl`, `helm`, `kiac`, `container`, `git`, `jq`, `curl`, `open`, `scutil`, `sw_vers`, `df`, `fstrim`) et l'API HTTPS Kubernetes du serveur `FakeServer` (`fakes/kube.py`). Il couvre environ 45 des 62 commandes du périmètre (`setup`, `script1`, tous les modes de `day0`, `platform`, `resume-and-update-kiac-ips`, `dump`, `restore`, `teardown`, `reset`, `acceptance status`, `gitops-lan master`).

**Architecture compatible confinement B0.1.**
- Le simulateur tourne **dans le processus pytest**, rattaché au serveur HTTP `FakeServer` (`127.0.0.1:<port>`) sur les routes `/exec/<outil>` et `/cluster/state`.
- Dans `<case_root>/bin/`, `install_cluster_shims(case_root, server_url, tools=...)` crée des scripts exécutables **strictement POSIX `#!/bin/sh`** (aucune ligne `python3`, `perl` ni `ruby`) :
  1. Crée un dossier d'appel éphémère `d=$(mktemp -d "${MCA_FAKE_IPC_DIR}/call.XXXXXX")` (dans `<case_root>/ipc/`, autorisé en écriture par `confine.py`).
  2. Écrit `argv.0`, `argv.1`, …, `argc`, `cwd`, `stdin.bin`, et les variables d'environnement pertinentes (`KUBECONFIG`, `KUBE_CONTEXT`, `CLUSTER_NAME`, `MCA_*`, `CONFIRM_*`, `PATH`, `HOME`).
  3. Appelle `/usr/bin/curl -sS --max-time 30 -X POST "${MCA_FAKE_CLUSTER_URL}/exec/<outil>?dir=${d}" -o "${d}/rc.txt"`.
  4. Rejoue `cat "${d}/stdout.bin"` sur stdout, `cat "${d}/stderr.bin"` sur stderr, lit `rc` dans `rc.txt` et sort avec ce code.
- Côté serveur pytest, `ClusterCliState` partage directement le magasin d'objets Kubernetes de `FakeKube` (`fakes/kube.py`), enrichi des ressources et opérations CLI ci-dessous. Un `kubectl apply` ou `kubectl patch` émis par `bin/platform_mca.sh` ou `mca-platform` est **immédiatement visible** par le contrôleur via `FakeKube`, et réciproquement.

**Ce qu'il sert.**
- **Kubeconfig et contextes (`kubectl config`)** : `get-contexts [-o name]`, `current-context`, `use-context`, `set-context`, `delete-context`, `view [-o jsonpath=...]`. Stocke la table des contextes, serveurs et contexte courant dans `<case_root>/kubeconfig` et en mémoire.
- **Ressources Kubernetes (`kubectl`)** : `get`, `create` (`namespace`, `configmap`, `secret`, `job`, `--dry-run=client -o yaml`), `apply -f <fichier|->`, `delete` (`pod`, `job`, `configmap`, `secret`, `deployment`, `namespace`, `--ignore-not-found`, `--grace-period=0 --force`), `patch` (merge/strategic/json sur `ConfigMap`, `CronJob`, `Deployment`, `StatefulSet`, `Application`), `scale` (`--replicas=N`), `rollout status|restart`, `wait`, `exec` (répond aux sondes `curl`, `fstrim`, `python3 -c` / `mca-*`, et exécute les scripts de restauration sur le dossier monté du pod simulé), `cp` (copie réelle entre le poste et le volume virtuel d'un pod, pour `dump.sh` et `restore.sh`), `logs`, `top pod --no-headers`, `get --raw /readyz`, `get events --field-selector=...`.
- **Formats de sortie `kubectl`** : `-o json`, `-o yaml`, `-o name`, `-o jsonpath=...`, `-o custom-columns=...`, `--no-headers`, `-l <selector>`, `--field-selector=...`.
- **Objets gérés avec état** : `Node` (`kiac-<cluster>-control-plane`, `kiac-<cluster>-worker-1`, …), `Namespace`, `ConfigMap` (`mca-plateforme-etat`, `mca-recette-accelere`, `mca-recette-retenue`, `mca-projects`, `renovate-config`, `renovate-config-candidate`, `renovate-osv-script`, `sonar-quality-gate`, etc.), `Secret`, `Deployment`, `StatefulSet`, `DaemonSet`, `CronJob` (`renovate`), `Job` (`renovate-preflight`, `sonar-quality-gate`, jobs workers), `Pod` (phase `Pending`/`Running`/`Succeeded`/`Failed`/`Terminating`, `ownerReferences`, `containerStatuses`, volumes virtuels pour `cp`/`exec`), `Service` (dont `traefik` avec `status.loadBalancer.ingress[0].ip`), `PersistentVolumeClaim`, `NetworkPolicy`, `Application` et `ApplicationSet` (Argo CD, dont `spec.syncPolicy.automated.selfHeal`, `status.sync.status`, `status.health.status`).
- **Commandes `kiac`** : `get clusters`, `create cluster`, `delete cluster`, `resume cluster [--name ...] [--wait ...]`, `verify cluster`, `stop node`, `start node`, `load image` (enregistre les images chargées par nœud).
- **Commandes `container` (Apple `container`)** : `system status|start|stop`, `list|ls [-a] [-q]`, `rm -f <nœuds>`, `image list [--quiet]`, `image inspect <ref>`, `image load`, `image save`, `image tag`, `build`, `run` (pour C-137/T5 et les sondes CLI simulées ; les vrais essais OCI de T6 utilisent le vrai `container` hors doublure).
- **Commandes `helm`** : `template` (exécute le vrai `helm template` si présent sur le Mac pour valider les charts réels, sinon gabarit déterministe), `upgrade --install`, `status`, `list`, `uninstall` (enregistre les releases et applique les objets rendus dans l'état du cluster).
- **Injection de pannes programmable** : par règle `(outil, sous-commande, filtre_args)` → code retour forcé, stderr/stdout personnalisé, latence bornée, échec à la N-ième occurrence, sortie `though it is healthy inside the VM` (C-120 MCA-399), pod bloqué en `Pending`/`Terminating` ou `FailedScheduling`, `OOMKilled` exit 137 (C-113 `renovate-preflight`), échec `fstrim` (C-113 `trim_nodes`), moteur `container` arrêté, API muette avec VM allumées.

**Ce qu'il trace.**
- Chaque appel CLI est ajouté à `<case_root>/traces/cluster_cli.jsonl` et en mémoire (`cluster.calls`) : `{seq, ts, tool, argv, cwd, env_subset, stdin_sha256, rc, stdout_len, stderr_len, mutated_objects}`.
- Permet des assertions strictes de **non-appel** (`assert_no_call(tool="kiac", contains="delete")`, `assert_no_mutation_before_confirm()`, `assert_no_python_invoked()`).
- Fournit des instantanés d'état (`cluster.snapshot()`) comparables en niveau **L** entre Python et Go (objets K8s normalisés, images chargées, releases Helm, état des VM kiac).

**Ses limites.**
- N'exécute pas de vrai noyau Kubernetes, ni de vrai CNI/NetworkPolicy, ni de vrai pod OCI : l'isolation réseau réelle d'un pod worker, le vrai `fstrim` ext4 et le démarrage réel d'une image OCI relèvent de `container` (T6) ou de la recette sur cluster réel (lot Go 10).
- Le parseur `jsonpath` de `kubectl` ne couvre que la grammaire réellement utilisée par MCA (`{.champ.souschamp}`, `{.items[0]...}`, `{.items[-1]...}`, `{.clusters[?(@.name=="...")].cluster.server}`, `{range ...}{end}`). Toute expression non reconnue lève une erreur explicite (`rc=1`, `unsupported jsonpath` sur stderr) au lieu de renvoyer silencieusement vide.
- Le simulateur ne lit jamais `~/.kube/config` ni `/etc/hosts` du Mac hôte : `KUBECONFIG` est toujours redirigé vers `<case_root>/kubeconfig` et les fichiers hôte (`/etc/hosts`) sont remplacés par une variable ou un chemin de test (`MCA_HOSTS_FILE` ou doublure `sed`/`tee`).

**Ce que le banc existant fournit déjà.**
- `fakes/kube.py` : serveur HTTP Kubernetes basique (Jobs, Pods, ConfigMaps en mémoire pour le contrôleur).
- `fakes/path_stubs.py` : fabrique simple de stubs shell statiques (`make_stub(dir, name, body)`), sans état partagé ni serveur IPC.
- `fakes/platform.py` : fabrique de dépôt factice sur disque (`FakePlatform`) avec `config/mca.env`, `config/projects.yaml`, `MCA_ETAT_FICHIER` et stubs simples.
- `fakes/server.py` : serveur HTTP multi-threadé `127.0.0.1:0` prêt à recevoir de nouvelles routes `/exec/*`.

---

### 1.2 Lecteur d'écran de terminal pour la console (`harness/termscreen.py`)

**Rôle.** Lancer la console interactive (`bin/console_mca.sh` en Python Textual ou `mca-console` en Go Bubble Tea v2) dans un vrai pseudo-terminal (`pty.openpty()`), lui envoyer des frappes clavier et des redimensionnements (`SIGWINCH`), décoder le flux ANSI/VT100 en une matrice de caractères réelle grâce à `pyte` (décision 29.1), et lire ce que l'utilisateur voit à l'écran. Sert les contrats C-074, C-075, C-076, C-077 et C-079 (lot T4).

**Ce qu'il sert.**
- Ouverture d'un PTY configuré à taille fixe et déterministe (`cols=120, rows=40`, modifiable par cas) via `fcntl.ioctl(fd, termios.TIOCSWINSZ, ...)` et `TERM=xterm-256color`, `COLORTERM=truecolor`, `LANG=fr_FR.UTF-8`, `NO_COLOR` optionnel.
- Lancement du processus console dans sa propre session (`start_new_session=True`), raccordé aux doublures de `bin/` (`PATH`, `MCA_CONSOLE_RACINE`, `MCA_CONSOLE_SESSIONS`, `MCA_ETAT_FICHIER`) et confiné (`confine.py`).
- Alimentation continue d'un écran `pyte.Screen(cols, rows)` via `pyte.ByteStream(screen)` dans une boucle `selectors.DefaultSelector` non bloquante, avec capture brute parallèle du flux d'octets (`raw_transcript.bin`).
- Primitives d'interaction :
  - `send_keys(*tokens)` : touches nommées (`"enter"`, `"escape"`, `"up"`, `"down"`, `"tab"`, `"slash"`, `"f1"`, `"ctrl+c"`, `"backspace"`, texte UTF-8) traduites en séquences ANSI standard (`
`, ``, `[A`, `[B`, `	`, `/`, `OP`, ``, ``).
  - `wait_for_text(substr_or_regex, timeout=10.0)` : attend que le texte rendu (lignes jointes après `rstrip`) contienne la cible, sans `sleep` fixe aveugle.
  - `wait_for_idle(quiet_s=0.15, timeout=5.0)` : attend la stabilisation du flux PTY après une action.
  - `resize(cols, rows)` : met à jour `TIOCSWINSZ`, redimensionne `pyte.Screen` et envoie `SIGWINCH`.
  - `screen_text()` / `screen_lines()` : renvoie le texte visible ligne par ligne (sans codes d'échappement ANSI).
  - `close(grace_s=2.0)` : quitte proprement (`q` ou `Escape` puis `SIGTERM` au groupe de processus, `SIGKILL` en dernier recours), vérifie qu'aucun processus enfant ne survit (budget 0,5 s de C-076).

**Ce qu'il trace.**
- Chaque capture d'écran horodatée (`snapshots/*.txt`), la chronologie des frappes envoyées (`keys.jsonl`), le flux PTY brut (`raw_transcript.bin`) et le code de sortie + durée d'extinction du groupe de processus.
- En cas d'échec d'assertion, inclut automatiquement le dernier écran rendu complet dans le message pytest pour diagnostic immédiat.

**Ses limites.**
- Ne compare pas les couleurs RGB, bordures Unicode exactes ni le placement au pixel entre Textual et Bubble Tea v2 (`test-strategy.md` §8 exclusion 3 : la parité C-079 porte sur les textes visibles, les gestes actifs/désactivés/masqués, les raccourcis, les enchaînements d'écrans et les commandes émises).
- Ne simule pas la souris (les scénarios de parité utilisent tous le clavier, seul contrat portable).
- Exige que la console gère les séquences VT100/xterm standard (`CSI`, `SGR`, mode écran alternatif `?1049h`/`?1049l` — supporté par `pyte` 0.8.2 avec remise propre du tampon).

**Ce que le banc existant fournit déjà.**
- `harness/runner.py` : exécution de commandes par tubes (`subprocess.run`) sans PTY ni émulation d'écran.
- `code/tests/contract/test_c070_c080_console.py` : tests unitaires/CLI de catalogue, manuel, `console.py` et quelques vérifications d'enveloppe, sans aucun pilote PTY ni lecteur d'écran.

---

### 1.3 Second Mac simulé par SSH (`fakes/peer_mac.py`)

**Rôle.** Simuler un second Mac du réseau local (ex. `MacStudio2` ou `MacStudio3`) accessible par `ssh`, `scp`, `rsync` et services HTTP LAN (Forgejo / API du pair), entièrement dans `<case_root>/peers/<nom>/`, sans aucune connexion réseau sortante ni serveur `sshd` réel. Sert C-095 (`gitops-lan master`, `--governance-master`, lecture des Mac connectés et écart entre dépôts), C-115 (gouvernance multi-plateforme/LAN), C-120 (`--lan-check`) et C-131 (`platform fleet` avec pairs partiellement joignables).

**Architecture compatible confinement B0.1.**
- Installe dans `<case_root>/bin/` des façades POSIX `#!/bin/sh` (`ssh`, `scp`, `rsync`) raccordées au même serveur HTTP local IPC (`/exec/ssh`, `/exec/scp`, `/exec/rsync`).
- Parse les options SSH standard utilisées par MCA (`-o BatchMode=yes`, `-o ConnectTimeout=...`, `-o StrictHostKeyChecking=...`, `-i ...`, `-p ...`, `-T`, `-n`, `--`, destination `[user@]host`, commande distante).
- Associe chaque alias/hôte configuré (ex. `studio2`, `MacStudio2.local`, `192.168.1.20`) à un profil `PeerMac(name, alias, root_dir, cluster_cli, http_urls, mode)`.
- Modes de fonctionnement programmables par pair :
  - `online` : exécute la commande distante dans `peer.root_dir` avec un `PATH` contenant les shims du pair (`peer.bin_dir` raccordé au `ClusterCliState` du pair, jamais à celui du Mac local !) et un environnement filtré (pas de variables locales indésirables). Pour les commandes simples de lecture (`bin/platform_mca.sh status --json`, `container ls -q`, `container system status|start|stop`, `bin/mca-init-day0-kiac_mca.sh --governance-status --json`, `git ...`), exécute soit le vrai binaire de la cible testée (`python` ou `go`) dans `peer.root_dir`, soit un répondeur déclaré par le cas.
  - `unreachable` : renvoie immédiatement `rc=255` avec `ssh: connect to host <host> port 22: Operation timed out` (ou `Could not resolve hostname`).
  - `drop_after(n)` : répond correctement aux `n` premiers appels puis bascule en `unreachable` (teste la disparition du partenaire en cours d'opération, C-095).
  - `auth_failed` : renvoie `rc=255` avec `Permission denied (publickey)`.
  - `slow(seconds)` : dort `seconds` avant de répondre (teste les délais bornés `ConnectTimeout` et `timeout` de `platform_fleet.py`).
- Pour `scp` et `rsync`, copie réellement les fichiers entre `<case_root>` et `peer.root_dir` en appliquant le même filtrage d'hôte et les mêmes modes de panne.
- Fournit aussi un second jeu de dépôts Git / Forgejo (via un second préfixe dans `FakeGitForge` ou un second port `127.0.0.1:<port_peer>`) pour que la comparaison des dépôts d'infra (`--governance-diff`, `gitops-lan master`) voie de vrais commits divergents entre le Mac local et le pair.

**Ce qu'il trace.**
- Journal `<case_root>/traces/peer_ssh.jsonl` + liste `peer.calls` : `{seq, ts, tool, target_alias, ssh_options, remote_argv, peer_dir, rc, stdout, stderr, duration_ms}`.
- Enregistre distinctement les appels `ClusterCliState` du Mac local et ceux du pair (deux journaux séparés), permettant de prouver quel Mac a été muté, dans quel ordre (démarrage puis restauration inverse dans C-131), et qu'aucun appel n'a touché le pair quand `--local-only` est passé ou après un refus.

**Ses limites.**
- Ne teste pas la négociation cryptographique OpenSSH, les clés `known_hosts` ni Bonjour/mDNS réel sur le LAN physique (Bonjour réel est couvert par le conteneur Linux `/etc/hosts` dans C-130 ; le vrai LAN entre deux Mac est vérifié en recette réelle).
- Le découpage de la ligne de commande distante reproduit `sh -c <cmd>` sur le dossier du pair ; les syntaxes spécifiques à zsh ne sont pas interprétées (MCA émet des commandes POSIX `sh`).

**Ce que le banc existant fournit déjà.**
- Rien de structuré : quelques tests de `test_c130_c138_tools_and_bench.py` posent un stub `ssh` à usage unique pour un seul cas, sans dossier distant, sans cluster du pair, sans `scp`/`rsync` ni simulation de disparition.

---

### 1.4 Plateforme simulée partagée par les deux versions (`fakes/shared_platform.py`)

**Rôle.** Offrir un environnement unique d'installation et d'exploitation MCA (`SharedPlatform`) sur lequel on peut lancer successivement, **sans aucune remise à zéro ni traduction entre deux étapes**, un processus de la référence Python/Bash puis un processus Go puis de nouveau Python/Bash (et inversement Go → Python → Go), en vérifiant que l'un relit et poursuit exactement ce que l'autre a laissé. Sert C-140 (exécution double isolée de tous les services), C-141 (reprise croisée des fichiers, sessions console, ConfigMaps, Jobs et pipelines) et C-145 (lot T7 : interchangeabilité processus entier par processus entier, y compris arrêt Go pendant un test Python selon décision 27.1).

**Ce qu'il sert.**
- **Arborescence unique de plateforme** sous `<case_root>/platform/` :
  - Copie de travail propre (ou deux copies jumelles reliées au même `ClusterCliState` + `World` + `FakePeerMac` : une copie référence Python/Bash et une copie Go sans Python ni Bash de B0.9, partageant les mêmes fichiers d'état persistants).
  - Fichiers Mac partagés : `MCA_ETAT_FICHIER` (`.local/state/mca-etat.json` redirigé), `.local/state/platform-installation.json`, `.local/state/gitops-test.json`, `.local/state/mca-plateforme.lock`, `.local/hosts` (substitut confiné de `/etc/hosts`), `.local/offline-images/` (`versions.lock`, `images.txt`, `SHA256SUMS`, archives `.tar` synthétiques), `.local/navigateurs/`, `.local/console-sessions/` (`MCA_CONSOLE_SESSIONS`), `.local/backups/`.
  - État cluster et services partagés : une seule instance de `World` (`FakeGitForge`, `FakeKube`, `FakeSonarQube`, `FakeOpenAI`), une seule instance de `ClusterCliState` (ConfigMaps `mca-plateforme-etat`, `mca-recette-accelere`, `mca-recette-retenue`, CronJob `renovate`, Deployments, Argo CD Applications, Jobs/Pods), et au besoin un `FakePeerMac`.
  - État persistant du contrôleur : un seul volume `state_dir` monté successivement dans le conteneur du contrôleur Python (`ct.Controller(target="python", state_dir=...)`) puis dans le conteneur du contrôleur Go (`ct.Controller(target="go", state_dir=...)`), sur le même `World` et les mêmes dépôts Forgejo/apps-gitops/infra-gitops.
- **Bascule de moteur (`run_as("python", ...)` / `run_as("go", ...)`)** :
  - Exécute chaque processus de la liste fermée de C-145 avec l'environnement exact de sa version (confinement Go B0.1 actif pour `"go"` ; environnement Python de référence pour `"python"`), contre les **mêmes** URLs `World`, **même** `ClusterCliState`, **même** `state_dir` et **mêmes** fichiers d'état sur disque.
  - Prend un instantané normalisé (`snapshot_all()`) après chaque processus : fichiers d'état JSON, ConfigMaps et objets K8s, dépôts Git (commits/arbres/branches/PR), issues/commentaires Forgejo, état SonarQube, sessions console.
- **Pose d'état de test Python (décision 27.1)** : helper `seed_python_test_state(mode="running"|"interrupted", with_holds=True, with_faults=True, with_demo_projects=True, with_real_project=True)` qui pose sur la plateforme partagée l'état exact qu'un test Python laisse (ConfigMaps `mca-recette-accelere`, `mca-recette-retenue`, `mca-plateforme-etat`, projets de démonstration dans `config/projects.yaml` et Forgejo, plus un projet réel hors liste fermée à ne jamais toucher).

**Ce qu'il trace.**
- Frise chronologique `<case_root>/traces/interchangeability.jsonl` : `{step, version, process_name, argv, rc, duration_ms, state_hash_before, state_hash_after, objects_touched}`.
- Conserve les traces détaillées des trois autres simulateurs (`cluster_cli.jsonl`, `peer_ssh.jsonl`, traces `World`) étiquetées par `step` et `version` (`python` ou `go`).

**Ses limites.**
- La bascule du contrôleur repose sur deux images OCI locales présentes (référence Python et cible Go livrée au lot Go 2) exécutées par Apple `container` (`ct.py`) ; tant que l'image Go n'est pas construite, les enchaînements impliquant Go sont marqués `needs_go` tandis que le témoin `python → python → python` valide le scénario sur la référence.
- Les processus de la liste fermée de C-145 excluent tout test/recette (`tests-perimeter.md` §1) : seul l'état laissé par un test Python est injecté pour vérifier les comportements d'interopérabilité (refus de Production, Pause, Démarrer, Arrêter pendant un test Python).

**Ce que le banc existant fournit déjà.**
- `harness/ct.py` : démarrage d'un conteneur contrôleur Python ou Go dans Apple `container` connecté à `World` (déjà utilisé par `test_c140_c141_cross_compat.py` pour deux jalons simples du contrôleur).
- `fakes/world.py` : services HTTP doublés persistants en mémoire.
- `fakes/platform.py` : arborescence de dépôt basique, sans partage avec la copie sans Python ni `ClusterCliState` unifié.

---

## 2. Dépendances nouvelles du banc de test

Le banc existant (`code/tests/contract/`) utilise uniquement la bibliothèque standard Python et trois paquets déjà installés dans `.local/venv-tube-migration` : `pytest`, `coverage` et `hypothesis`. Aucune dépendance n'est ajoutée au produit MCA ; les paquets ci-dessous ne servent **qu'au banc de test** dans `.local/venv-tube-migration` (**décision 29.1 retenue** : installation autorisée dans ce seul venv lors des lots T2 et T4 ; non installés à l'étape de conception).

| Paquet | Version épinglée | Licence | Rôle dans le banc | Artefact PyPI vérifié et SHA-256 |
|---|---|---|---|---|
| `pyte` | `0.8.2` | **LGPLv3** (`GNU Lesser General Public License v3`) | Émulateur de terminal VT100/ANSI pour `harness/termscreen.py` (lot T4 : lecture réelle des écrans TUI Textual et Bubble Tea v2 sous PTY). Requiert Python `>=3.8`, pur Python. | `pyte-0.8.2-py3-none-any.whl` — `85db42a35798a5aafa96ac4d8da78b090b2c933248819157fc0e6f78876a0135` |
| `wcwidth` | `0.9.5` | **MIT** | Seule dépendance directe de `pyte` (largeur d'affichage Unicode des caractères accentués et symboles de statut `✔`/`✗`/`⚠` dans le terminal). Requiert Python `>=3.9`, zéro dépendance. | `wcwidth-0.9.5-py3-none-any.whl` — `ef205150ff317032d633de2d8ca26d03dc8d5ba6a00294f6acfd1d0cfe1365d6` |
| `PyYAML` | `6.0.3` | **MIT** | Lecture/écriture YAML fiable dans `fakes/cluster_cli.py` (`kubectl apply -f -`, manifests Helm, `config/projects.yaml`) et pour les propriétés C-011 du lot T8 (déjà épinglé à `6.0.3` dans `code/images/locks/repair-node.pip.txt` et `ui-runner.pip.txt`). | Roues binaires `cp310`–`cp314` `macosx_11_0_arm64` et `manylinux` + sdist `PyYAML-6.0.3.tar.gz` (`d76623373421df22fb4cf8817020cbb7ef15c725b9d5e45f17e189bfc384190f`) |

**Installation isolée (décision 29.1 retenue, dans `.local/venv-tube-migration` uniquement, jamais sur le Python système) :**

```bash
.local/venv-tube-migration/bin/pip install --only-binary=:all: \
  pyte==0.8.2 wcwidth==0.9.5 PyYAML==6.0.3
```

Pour un usage hors ligne reproductible, les trois roues peuvent être pré-téléchargées dans `.local/venv-tube-migration/wheelhouse/` avec `pip download --only-binary=:all:` et installées par `--no-index --find-links .local/venv-tube-migration/wheelhouse`. La décision 29.1 ayant retenu l'installation isolée dans `.local/venv-tube-migration`, l'option 29.2 (parseurs maison en bibliothèque standard) est écartée.

---

## 3. Conception des cas par lot (T1 à T8 — 47 contrats du registre)

Chaque cas indique : **identifiant et module porteur**, **point d'entrée** (référence Python/Bash et cible Go), **état servi par les doublures**, **entrées**, **sortie et effets attendus (avec renvois `fichier:ligne` vérifiés sur `main` à `a077babd`)**, **appels qui ne doivent pas partir**, **refus / codes d'erreur**, **niveau `B`/`J`/`L`**, **commandes du catalogue (`@pytest.mark.command`)** et **marqueurs**.

---

### Lot T1 — Contrôleur, services et workers (7 contrats)

Simulateurs utilisés : `World`, `ct.Controller`, `FakeOpenHands` (`fakes/openhands-fake/`), `fakes/shared_platform.py` (pour C-140/C-141).

#### C-059 — Réconciliation et dérogation de réparation UI (`ui_repair_waiver`)
Module porteur : `code/tests/contract/test_c050_c059_controller_runtime.py`.

1. **`test_c059_waiver_blocks_and_restarts_at_max_attempts`** (`J`, `@pytest.mark.contract("C-059")`)
   - *Point d'entrée* : contrôleur dans son image (`ct.Controller`), route `POST /api/ui/report` + boucle de réconciliation.
   - *État doublures* : projet `demo-app` avec `ui_repair` activé, tâche active sur PR #12 en état `ui-testing`, `ui_fix_attempts = MAX_FIX_ATTEMPTS - 1` (ex. 2 pour max 3), aucun waiver posé.
   - *Entrées* : rapport UI KO (`status=failed`, échec sur scénario `double-submit`).
   - *Attendu (`code/mca_controller.py:1656-1713`, `code/mca_controller.py:4184-4225`)* : la tentative est incrémentée ; au dépassement de `MAX_FIX_ATTEMPTS`, la tâche passe à l'état bloqué/escaladé, un commentaire explicatif est posté sur la PR Forgejo, l'état `state.json` enregistre l'épuisement des tentatives ; aucun nouveau Job worker UI n'est créé.
   - *Appels interdits* : `POST /apis/batch/v1/namespaces/mca-system/jobs` après dépassement ; aucune fusion Forgejo (`POST .../merge`).
   - *Refus* : rapport sans jeton Bearer valide → HTTP `401` sans mutation de `state.json`.
2. **`test_c059_waiver_allows_merge_when_comment_present_and_unblocks_on_reconcile`** (`J`, `@pytest.mark.contract("C-059")`)
   - *Point d'entrée* : contrôleur (`ct.Controller`), boucle de réconciliation + `POST /api/admin/reconcile`.
   - *État doublures* : tâche bloquée sur échec UI avec `head_sha` fixé ; Forgejo porte le commentaire de dérogation attendu par `ui_repair_waiver` (`code/mca_controller.py:1656-1713`) signé par un administrateur autorisé et visant le même `head_sha`.
   - *Entrées* : déclenchement de la réconciliation.
   - *Attendu (`code/mca_controller.py:1656-1713`, `code/mca_controller.py:4184-4225`)* : `ui_repair_waiver` valide la dérogation, la tâche sort de blocage, la fusion PR est autorisée et journalisée dans `state.json` avec mention de la dérogation.
   - *Appels interdits* : création d'un nouveau Job `repair-ui`.
   - *Refus* : commentaire de dérogation visant un ancien `head_sha` (après un nouveau push) ou posté par un auteur non autorisé → dérogation ignorée, PR **non** fusionnée.

#### C-066 — Worker de réparation de code (`run_repair.py` / `mca-worker-repair`)
Module porteur : `code/tests/contract/test_c066_worker_de_reparation.py`.

1. **`test_c066_happy_path_push_and_controller_report`** (`J`, `@pytest.mark.contract("C-066")`)
   - *Point d'entrée* : `python3 code/mca/workers/run_repair.py` (référence) / `mca-worker-repair` (Go).
   - *État doublures* : dépôt Git de travail avec échec de test reproductible, `FakeOpenHands` configuré en mode `patch_valid` (modifie un fichier source autorisé), `FakeController` sur `/api/worker/repair/report` et `/api/worker/repair/context`.
   - *Entrées* : variables `TASK_ID`, `REPO_URL`, `BRANCH`, `BASE_SHA`, `CONTROLLER_URL`, `MCA_API_TOKEN`, `OPENHANDS_SERVER_URL`.
   - *Attendu (`code/mca/workers/run_repair.py:240-385`, `code/mca/workers/mca_worker_common.py:191-310`)* : le worker clone la branche, lance la conversation contre `FakeOpenHands`, valide que le diff respecte les chemins autorisés et la limite de taille, pousse le commit sur la branche de PR, envoie le rapport `status=fixed` avec le nouveau `commit_sha` au contrôleur et sort en `0`.
   - *Appels interdits* : push sur `main` ; modification hors périmètre autorisé ; appel réseau hors `127.0.0.1`.
   - *Refus* : jeton contrôleur refusé (`401`) → sortie non nulle, aucun push sur Forgejo.
2. **`test_c066_rejects_out_of_scope_diff_and_reports_failure`** (`J`, `@pytest.mark.contract("C-066")`)
   - *Point d'entrée* : idem.
   - *État doublures* : `FakeOpenHands` modifie un fichier interdit (ex. `.woodpecker.yaml` ou chemin hors politique).
   - *Attendu (`code/mca/workers/run_repair.py:280-360`)* : le patch est refusé avant `git push`, le rapport au contrôleur porte la cause de rejet, aucun commit n'est poussé sur Forgejo.
   - *Appels interdits* : `git push`.
3. **`test_c066_process_group_cleanup_on_timeout_no_eperm`** (`J`, `@pytest.mark.contract("C-066")`)
   - *Point d'entrée* : idem, avec `AGENT_TIMEOUT_SECONDS=2` et commande enfant qui engendre un sous-processus ou se termine avant le signal.
   - *Attendu (`code/mca/workers/run_repair.py` post-MCA-403 `6df0cc01`, `code/mca/workers/mca_worker_common.py:351-372`)* : le groupe de processus est nettoyé sans erreur `EPERM` sur un groupe déjà mort ; si un processus vivant refuse réellement `killpg`, l'erreur est remontée explicitement.

#### C-067 — Worker de réparation UI (`run_ui_agent.py` / `mca-worker-ui`)
Module porteur : `code/tests/contract/test_c066_c069_workers_and_ui.py`.

1. **`test_c067_ui_repair_happy_path_and_artifacts`** (`J`, `@pytest.mark.contract("C-067")`)
   - *Point d'entrée* : `python3 code/mca/workers/run_ui_agent.py` (référence) / `mca-worker-ui` (Go).
   - *État doublures* : `FakeOpenHands` (correctif autorisé), faux lanceur `mca-ui-test` qui échoue avant patch puis réussit après patch en produisant un rapport JSON + capture PNG, `FakeController` recevant le rapport UI.
   - *Entrées* : variables `TASK_ID`, `PREVIEW_URL`, `REPO_URL`, `BRANCH`, `CONTROLLER_URL`, `MCA_API_TOKEN`, `OPENHANDS_SERVER_URL`.
   - *Attendu (`code/mca/workers/run_ui_agent.py:69-198`, `code/mca/workers/run_ui_agent.py:291-449`)* : vérifie la prévisualisation, invoque OpenHands, relance la vérification UI, pousse le correctif, téléverse/transmet le rapport JSON au contrôleur et sort en `0`.
   - *Appels interdits* : aucun push si la vérification UI post-patch reste KO ; aucun appel vers `main`.
2. **`test_c067_ui_repair_refuses_forbidden_files_and_max_steps`** (`J`, `@pytest.mark.contract("C-067")`)
   - *Point d'entrée* : idem.
   - *État doublures* : `FakeOpenHands` touche un fichier hors périmètre UI ou dépasse `MAX_AGENT_STEPS`.
   - *Attendu (`code/mca/workers/run_ui_agent.py:248`, `code/mca/workers/run_ui_agent.py:340-449`)* : refus net avant `git push`, rapport d'échec structuré posté au contrôleur, sortie non nulle.
   - *Appels interdits* : `git push`.

#### C-068 — Lanceur de tests UI (`mca_ui_test.py` / `mca-ui-test`)
Module porteur : `code/tests/contract/test_c066_c069_workers_and_ui.py`.

1. **`test_c068_timeout_kills_process_group_cleanly_post_mca403`** (`J`, `@pytest.mark.contract("C-068")`, sans `xfail` après B0.4)
   - *Point d'entrée* : `python3 code/mca/workers/mca_ui_test.py` (référence) / `mca-ui-test` (Go).
   - *État doublures* : faux `playwright` qui reste bloqué au-delà du délai (`UI_TEST_TIMEOUT_SECONDS=1`) ou termine juste avant `killpg` (cas macOS `EPERM` corrigé par MCA-403 `6df0cc01`).
   - *Entrées* : URL de prévisualisation `http://127.0.0.1:<port>`, dossier d'artefacts dans `tmp_path`.
   - *Attendu (`code/mca/workers/mca_ui_test.py:12-89`)* : sur dépassement de délai, tout le groupe est arrêté (aucun processus fils survivant), code de sortie non nul documenté et JSON de diagnostic écrit ; sur processus déjà terminé au moment du nettoyage, **aucun échec parasite `EPERM` (code 0 si le test a réussi)**.
   - *Appels interdits* : aucun accès hors `tmp_path` ni réseau hors `127.0.0.1`.
2. **`test_c068_captures_report_and_rejects_bad_url`** (`J`, `@pytest.mark.contract("C-068")`)
   - *Point d'entrée* : idem.
   - *Entrées* : URL invalide (schéma `file://` ou vide), puis URL `http://127.0.0.1:<port>` avec faux runner retournant JSON valide.
   - *Attendu (`code/mca/workers/mca_ui_test.py:12-89`)* : refus immédiat sur schéma interdit (code non nul, faux runner **jamais** lancé) ; sur URL valide, rapport JSON et statut exact propagés.

#### C-124 — Les 24 fragments exécutés dans les pods (22 du périmètre)
Module porteur : `code/tests/contract/test_c110_c124_platform_and_pod_cli.py`.
Référence : les 24 identifiants de `FRAGMENTS_24`, relevés dans `bin/mca-init-day0-kiac_mca.sh` (11), `bin/platform_mca.sh` (2 propres), `bin/acceptance_mca.sh` (9) et `code/mca/tools/diagnostic_helper.py` (2). 22 sont du périmètre ; `acceptance-dns` (C-123) et `acceptance-evidence-owner` (C-099) en sont sortis (inventaire fixé le 2026-11-26 à `c128f58f`, `check-tests.md` §12.6). Les 2 commandes du pod d'aide de `bin/restore.sh` restent couvertes par C-060, C-061 et C-121.

1. **`test_c124_all_24_in_scope_pod_fragments_on_reference`** (`B`/`J`, `contract("C-124")` porté par les 22 paramètres du périmètre)
   - *Point d'entrée* : chaque fragment tel qu'extrait par `harness/fragments.py` exécuté dans le conteneur contrôleur Python (`ct.Controller(target="python")`), paramétré sur les **24 identifiants fermés** :
     - Day-0 (11) : `day0-etat-test`, `day0-pause`, `day0-paused`, `day0-task-state`, `day0-security-debt`, `day0-renovate`, `day0-operations`, `day0-healthz`, `day0-reference`, `day0-empreintes`, `day0-reprise-projet` ;
     - `platform_mca.sh` (2 propres) : `platform-promotions-actives` (`travail_en_cours`, `/api/state`) et `platform-osv-age` (`production`). `paused` a le texte de `day0-paused`, et `plateforme_pause_api` est défini dans le Day-0 (`day0-pause`) : il n'accepte que `poser` et `lever`, aucune action `etat` ;
     - `acceptance_mca.sh` (7 du périmètre) : `acceptance-accel-healthz`, `acceptance-wait-healthz`, `acceptance-state-json`, `acceptance-ui-runner-image` (retrait d'un projet), `acceptance-forget-project`, `acceptance-forget-demo-app`, `acceptance-demo-hold`. Sortis : `acceptance-dns` (`fault osv on`, C-123) et `acceptance-evidence-owner` (`mcs-ui-proof`, C-099), marqués de leur contrat au niveau du paramètre et sautés hors périmètre ;
     - `diagnostic_helper.py` (2) : `diag-controller-read`, `diag-network-probe`.
   - *Texte commun aux deux images* : chaque fragment du périmètre a un texte `sh -c` équivalent, qui n'emploie que `sh`, `printf`, `wget` et `sha256sum` ; il est joué en plus dans l'image Python, avec le même code et la même sortie consommée que le fragment.
   - *État doublures* : `World` servi à l'intérieur du conteneur ; état contrôleur pré-rempli selon le fragment.
   - *Attendu* : code retour exact (0 nominal, non nul en cas d'erreur injectée), sortie JSON/texte exacte après normalisation, aucun accès hors du conteneur/doublures.
   - *Appels interdits* : aucune mutation sur les fragments en lecture seule (`status`, `etat`, `diagnostic`).
2. **`test_c124_go_image_pod_commands_no_python`** (`B`/`J`, `contract("C-124")` porté par les 22 paramètres du périmètre, `@pytest.mark.needs_go`)
   - *Point d'entrée* : pour chacun des 22 fragments du périmètre, le texte `sh -c` du cas 1, joué dans le conteneur du contrôleur Go. Aucune sous-commande propre à l'image Go (`architecture.md`, « Pilotage du contrôleur en service ») ; `GO_POD_24` n'est plus appelé (corrigé le 2026-11-26, `supervision.md` CR2.5).
   - *État doublures* : exactement le même `World` que le cas 1.
   - *Attendu* : même code retour, même JSON/texte et mêmes effets sur `World` et `state.json` que le cas 1 ; `which python3` échoue dans l'image Go.
   - *Appels interdits* : toute invocation de `python3` dans le conteneur Go.

#### C-140 — Exécution double isolée de plus de deux services
Module porteur : `code/tests/contract/test_c140_c141_cross_compat.py`.

1. **`test_c140_dual_isolated_execution_four_services`** (`J`/`L`, `@pytest.mark.contract("C-140")`)
   - *Point d'entrée* : deux copies totalement indépendantes (`copy_a`, `copy_b` sur deux instances distinctes de `World` et `ClusterCliState`) exécutant en parallèle les **4 services** suivants (et non seulement 2) :
     1. contrôleur (`ct.Controller`) sur un cycle webhook → policy → security → preview → merge,
     2. `osv_db_refresh` (`code/mca/renovate/osv_db_refresh.py` / `mca-osv-refresh`),
     3. `llm_preflight` (`code/mca/workers/llm_preflight.py` / `mca-llm-preflight`),
     4. `forgejo_restore` (`code/forgejo_restore.py` / `mca-restore`, `inspecter` + `preparer`).
   - *État doublures* : deux `World` identiques mais isolés (ports, dossiers et dépôts distincts).
   - *Attendu* : sorties normalisées et états finaux (dépôts Git, `state.json`, SQLite, cache OSV, verdict LLM) **identiques** entre `copy_a` et `copy_b` ; zéro interférence entre les deux copies (`copy_a` n'apparaît dans aucune trace de `copy_b` et inversement).
   - *Appels interdits* : aucun partage de fichier temporaire fixe sous `/tmp` qui ferait collision entre les deux exécutions concurrentes.

#### C-141 — Reprise croisée complète (fichiers d'exploitation, ConfigMaps, sessions console, Jobs et pipelines)
Module porteur : `code/tests/contract/test_c140_c141_cross_compat.py`.

1. **`test_c141_cross_resume_platform_files_and_configmaps`** (`B`/`J`, `@pytest.mark.contract("C-141")`)
   - *Point d'entrée* : `SharedPlatform` ; étape 1 écrit `MCA_ETAT_FICHIER` + ConfigMaps `mca-plateforme-etat`, `mca-recette-accelere`, `mca-recette-retenue` (tels que laissés par un test Python) ; étape 2 lit et fait évoluer par `platform status --json` puis `platform pause` puis `platform start` (référence Python ↔ cible Go).
   - *Attendu (`bin/platform_mca.sh:19-718`)* : mêmes clés JSON (`etat`, `depuis`, `geste`, `arretee`, `pause_posee`, `test_coupe`, `replicas`, `selfheal`), aucune clé inconnue perdue, lecture exacte de `mca-recette-accelere` et `mca-recette-retenue` (et **jamais** `mca-recette-accel` ni `-retenues`).
   - *Appels interdits* : écriture sur le fichier d'état réel du dépôt.
2. **`test_c141_cross_resume_console_sessions_and_history`** (`B`/`J`, `@pytest.mark.contract("C-141")`)
   - *Point d'entrée* : session et `historique.jsonl` créés sous `MCA_CONSOLE_SESSIONS` par la version A, relus et complétés par la version B (`code/mca/console/lancement.py:33`, `code/mca/console/releve.py:19`).
   - *Attendu* : la version B lit intégralement l'historique et ajoute son entrée au même format JSONL sans corrompre les lignes existantes.
3. **`test_c141_cross_resume_controller_jobs_and_pipelines`** (`J`/`L`, `@pytest.mark.contract("C-141")`)
   - *Point d'entrée* : `ct.Controller` version A démarre une tâche jusqu'à la création d'un Job worker dans `FakeKube` et d'un pipeline Woodpecker en attente ; arrêt propre ; `ct.Controller` version B redémarre sur le **même** `state_dir` et le **même** `World`, reçoit le webhook/rapport de fin du Job et du pipeline lancés par A, et termine la promotion GitOps.
   - *Attendu (`code/mca_controller.py`, jalons 1 à 5)* : la version B reprend le Job et le pipeline sans les relancer en double, pousse le commit de promotion identique et clot la tâche en `merged`.
   - *Appels interdits* : création d'un second Job en double pour le même `task_id` / `head_sha`.

---

### Lot T2 — Plateforme, installation et Day-0 (12 contrats)

Simulateurs construits/étendus au début de T2 : **`fakes/cluster_cli.py`** (section 1.1) et stubs hôte (`brew`, `container`, `scutil`, `sw_vers`, `df`, `omlx` sur `FakeServer`). Tous les cas jouent sur la copie de travail confinée (avec `MCA_ETAT_FICHIER` et `MCA_MAC_HOSTS_FILE` redirigés dans `tmp_path`).

#### C-110 — Installation complète en une commande (`setup_mca.sh` / `mca-platform setup`)
Module porteur : `code/tests/contract/test_c110_c124_platform_and_pod_cli.py`.

1. **`test_c110_setup_check_go_and_nogo`** (`J`, `@pytest.mark.contract("C-110")`, `@pytest.mark.command("setup-check")`)
   - *Point d'entrée* : `bin/setup_mca.sh --check` / `mca-platform setup --check`.
   - *État doublures* : (a) Mac complet (Homebrew, outils `Brewfile`, `container system status` OK, `console --verifier` OK, téléchargements `SHA256` valides, `oMLX` sur `FakeServer` + fichier clé factice non vide) ; (b) outil ou clé oMLX absent.
   - *Entrées* : `--check` (sans `MCA_DAY0_SCRIPT` ni aucun contournement).
   - *Attendu (`bin/setup_mca.sh:952-1004`)* : (a) code `0`, aucun effet sur le cluster ni le disque ; (b) code `1`, ligne `NO-GO : …` sur stderr.
   - *Appels interdits* : `brew install`, `kiac create`, `day0`, `platform pause`.
   - *Refus* : argument inconnu (`--foo`) ou > 1 argument → code `2` + usage sur stderr (`bin/setup_mca.sh:1002-1004`).
2. **`test_c110_setup_default_path_green_ends_in_pause`** (`J`/`L`, `@pytest.mark.contract("C-110")`, `@pytest.mark.command("setup")`)
   - *Point d'entrée* : `bin/setup_mca.sh` (chemin par défaut **sans `MCA_DAY0_SCRIPT`**, sur la copie du dépôt) / `mca-platform setup`.
   - *État doublures* : `ClusterCliState` complet, `FakeServer` servant oMLX + Forgejo + SonarQube + Argo CD, `CONFIRM_SETUP=1`.
   - *Attendu (`bin/setup_mca.sh:891-991`)* : enchaîne les 13 étapes dans l'ordre, lance le vrai `script1` puis le vrai `day0`, lance `--verify` (vert), met en Pause (étape 13), écrit le compte rendu d'installation sans aucun secret ni jeton (`bin/setup_mca.sh:932-950`), affiche `VERDICT : VERT : plateforme installée, vérifiée, en Pause`, code `0`.
   - *Appels interdits* : écriture d'une clé ou d'un jeton dans le fichier de rapport (`bin/setup_mca.sh:932`).
3. **`test_c110_setup_verify_failure_red_report_no_pause`** (`J`, `@pytest.mark.contract("C-110")`, `@pytest.mark.command("setup")`)
   - *Point d'entrée* : idem, chemin par défaut sans `MCA_DAY0_SCRIPT`.
   - *État doublures* : panne injectée sur `--verify` (ex. contrôleur injoignable → `--verify` rend code `1`).
   - *Attendu (`bin/setup_mca.sh:891-899`)* : code `1`, message `contrôle final en échec`, **l'étape 13 (`platform pause`) n'est jamais appelée**.
   - *Appels interdits* : `bin/platform_mca.sh pause` (et toute mutation Pause sur `ClusterCliState`).
4. **`test_c110_setup_verify_rc3_omlx_unavailable_warns_and_continues`** (`J`, `@pytest.mark.contract("C-110")`, `@pytest.mark.command("setup")`)
   - *État doublures* : `--verify` rend code `3` (oMLX indisponible, tout le reste vert).
   - *Attendu (`bin/setup_mca.sh:893-894`, `bin/setup_mca.sh:911-924`)* : avertissement `les tests passent sauf oMLX`, poursuite vers l'étape 13 (`Pause`), code `0`.
5. **`test_c110_setup_preserves_production_or_test_state`** (`J`, `@pytest.mark.contract("C-110")`, `@pytest.mark.command("setup")`)
   - *État doublures* : plateforme déjà en `production` (puis deuxième sous-cas : en `test`) au départ.
   - *Attendu (`bin/setup_mca.sh:900-901`, `bin/setup_mca.sh:911-924`, `bin/setup_mca.sh:984-987`)* : Quick Start non proposé, plateforme laissée dans son état initial (jamais passée en Pause), rapport `VERT : plateforme installée, vérifiée, laissée en production` (ou `en test`).
   - *Appels interdits* : `platform pause`.

#### C-114 — Vérification complète (`--verify`) et bloc « ÉCHECS ET ACTIONS » (MCA-397)
Module porteur : `code/tests/contract/test_c110_c124_platform_and_pod_cli.py`.

1. **`test_c114_verify_all_green_and_omlx_pending_rc3`** (`J`, `@pytest.mark.contract("C-114")`, `@pytest.mark.command("day0-verify")`)
   - *Point d'entrée* : `bin/mca-init-day0-kiac_mca.sh --verify` / `mca-platform day0 --verify`.
   - *État doublures* : (a) cluster sain + Forgejo + Woodpecker + Argo CD + SonarQube + contrôleur + oMLX OK ; (b) idem avec oMLX injoignable.
   - *Attendu (`bin/mca-init-day0-kiac_mca.sh:5495-5547`)* : (a) code `0`, ligne `✔ VERDICT : TOUT FONCTIONNE`, aucun bloc `ÉCHECS ET ACTIONS :` ; (b) code `3`, mention `préflight oMLX non joué` (`bin/mca-init-day0-kiac_mca.sh:5539`), aucun échec.
   - *Appels interdits* : aucune mutation destructrice sur le cluster ou `/etc/hosts` (lecture seule, `verify_vm_disks` à la ligne 1185 ne fait jamais `fstrim`).
2. **`test_c114_verify_failures_block_actions_and_no_color`** (`B`/`J`, `@pytest.mark.contract("C-114")`, `@pytest.mark.command("day0-verify")`)
   - *État doublures* : deux contrôles en échec injectés (ex. contrôleur KO + registre nœud KO), `NO_COLOR=1`.
   - *Attendu (`bin/mca-init-day0-kiac_mca.sh:5498-5511`)* : code `1`, présence exacte du bloc `ÉCHECS ET ACTIONS :`, puis pour chaque échec les lignes `  ✗ ÉCHEC — <libellé>` et `    À faire : <action>` séparées par une ligne vide, sans aucun code couleur ANSI sous `NO_COLOR=1`, encadré par les séparateurs `====...====`.

#### C-111 — Cache d'images hors ligne (`offline_images_download_script_kiac_mca.sh` / `mca-platform offline-images`)
Module porteur : `code/tests/contract/test_c110_c124_platform_and_pod_cli.py`.

1. **`test_c111_full_cache_creates_lock_images_and_sha256sums`** (`B`/`L`, `@pytest.mark.contract("C-111")`, `@pytest.mark.command("script1")`)
   - *Point d'entrée* : `bin/offline_images_download_script_kiac_mca.sh` / `mca-platform offline-images`.
   - *État doublures* : `.local/offline-images/` vide, `ClusterCliState` (`container image save|build|inspect` produisant des archives `.tar` déterministes).
   - *Attendu (`bin/offline_images_download_script_kiac_mca.sh`, `code/mca/tools/image_archive.sh`)* : crée `.local/offline-images/versions.lock`, `images.txt` et `SHA256SUMS` dont chaque entrée correspond exactement au SHA-256 réel des `.tar` générés ; code `0`.
   - *Appels interdits* : aucune écriture hors du dossier de la copie.
2. **`test_c111_corrupted_or_stale_cache_detected_and_rebuilt`** (`J`/`L`, `@pytest.mark.contract("C-111")`, `@pytest.mark.command("script1")`)
   - *État doublures* : (a) un `.tar` tronqué (SHA-256 divergent de `SHA256SUMS`) ; (b) `versions.lock` portant un ancien tag d'image.
   - *Attendu* : détection de la corruption / péremption, reconstruction de la seule archive concernée, mise à jour cohérente de `SHA256SUMS` et `versions.lock`.
3. **`test_c111_only_controller_rebuilds_controller_only`** (`J`/`L`, `@pytest.mark.contract("C-111")`, `@pytest.mark.command("script1-controller")`)
   - *Point d'entrée* : `bin/offline_images_download_script_kiac_mca.sh --only controller` / `mca-platform offline-images --only controller`.
   - *État doublures* : cache complet existant.
   - *Attendu* : seule l'image contrôleur est reconstruite et son empreinte mise à jour dans `SHA256SUMS` et `versions.lock` ; code `0`.
   - *Appels interdits* : aucun `build` ni `save` sur les autres images (`repair-node`, `ui-runner`, `sonar-scanner`, `ci-tools`, images tierces).
4. **`test_c111_delete_builder_removes_builder_only`** (`J`, `@pytest.mark.contract("C-111")`, `@pytest.mark.command("script1-delete-builder")`)
   - *Point d'entrée* : `bin/offline_images_download_script_kiac_mca.sh --delete-builder` / `mca-platform offline-images --delete-builder`.
   - *Attendu* : supprime uniquement le conteneur builder dédié via `container`, laisse intactes toutes les archives `.tar`, `versions.lock` et `SHA256SUMS` ; code `0`.
   - *Appels interdits* : suppression d'un `.tar` du cache ou d'un nœud kiac.

#### C-112 et C-113 — Day-0 complet et modes d'exploitation du Day-0
Module porteur : `code/tests/contract/test_c110_c124_platform_and_pod_cli.py`.

1. **`test_c112_day0_full_install_renders_manifests_and_publishes_gitops`** (`J`/`L`, `@pytest.mark.contract("C-112")`, `@pytest.mark.contract("C-113")`, `@pytest.mark.command("day0")`)
   - *Point d'entrée* : `bin/mca-init-day0-kiac_mca.sh` / `mca-platform day0`.
   - *État doublures* : `ClusterCliState` vierge (aucun cluster), cache `.local/offline-images/` valide, `World` prêt pour Forgejo/Argo CD/SonarQube/Woodpecker, `SKIP_LLM_PREFLIGHT=1`, `MCA_MAC_HOSTS_FILE=<case>/hosts`.
   - *Attendu (`bin/mca-init-day0-kiac_mca.sh:5514-5547`)* : crée le cluster `kiac`, charge les images du cache, crée namespaces (`forgejo`, `woodpecker`, `argocd`, `sonarqube`, `mca-system`), déploie Forgejo, comptes, Argo CD, publie `infra-gitops` et `apps-gitops` dans `FakeGitForge` (avec protection de branche sur `apps-gitops`), réconcilie `demo-app`, déploie `mca-system` et SonarQube, met à jour `<case>/hosts`, écrit l'état d'installation ; code `0`.
   - *Appels interdits* : écriture dans `/etc/hosts` réel ; accès Internet.
2. **`test_c113_day0_finalize_reconcile_add_resume_projects`** (`J`/`L`, `@pytest.mark.contract("C-113")`, `@pytest.mark.command("day0-finalize")`, `@pytest.mark.command("day0-reconcile-projects")`, `@pytest.mark.command("day0-add-project")`, `@pytest.mark.command("day0-resume-project")`)
   - *Point d'entrée* : `--finalize`, `--reconcile-projects`, `--add-project app-test`, `--resume-project app-test "Correctif validé"`.
   - *État doublures* : cluster installé, `config/projects.yaml` portant `demo-app` et `app-test` (pour `reconcile`/`add`/`resume`), contrôleur répondant sur `World`.
   - *Attendu (`bin/mca-init-day0-kiac_mca.sh:5549-5600`)* : `--finalize` termine la phase 2 (jeton Woodpecker, enregistrement des dépôts, contrôle) ; `--reconcile-projects` et `--add-project` créent/alignent le dépôt Forgejo, `apps-gitops/bases/app-test` + `production/app-test` et le projet SonarQube ; `--resume-project` appelle l'API de reprise du contrôleur avec la raison exacte.
   - *Refus* : `--add-project` sur projet absent de `config/projects.yaml` ou `--resume-project` sans raison → code non nul, aucune mutation.
3. **`test_c113_day0_renovate_preflight_go_and_nogo_oom_and_unsched`** (`J`/`L`, `@pytest.mark.contract("C-113")`, `@pytest.mark.command("day0-renovate-preflight")`)
   - *Point d'entrée* : `bin/mca-init-day0-kiac_mca.sh --renovate-preflight` / `mca-platform day0 --renovate-preflight`.
   - *État doublures* : CronJob `renovate` présent dans `mca-system` ; 3 sous-cas sur `ClusterCliState` :
     - (a) Job `renovate-preflight` `Complete=True`, pod `Succeeded` exit 0 avec `ownerReferences.uid == JOB_UID`, `kubectl top pod` = `1200Mi` (< `3584Mi`) ;
     - (b) pod tué code `137` (OOM) ou pic mémoire `4000Mi >= 3584Mi` ;
     - (c) ancien pod terminé avec un autre `ownerReferences.uid` + Job encore `Failed` (vérifie la garde UID de la ligne 1066).
   - *Attendu (`bin/mca-init-day0-kiac_mca.sh:1006-1090`)* : (a) verdict `go`, ConfigMap `renovate-config` mise à jour, `renovate-preflight` et `renovate-config-candidate` supprimés ; (b) et (c) verdict `no-go`, `renovate-config` **non modifiée**, nettoyage effectué, code non nul.
   - *Appels interdits* : en (b) et (c), aucune écriture sur la ConfigMap `renovate-config`.
4. **`test_c113_day0_reload_controller_and_refusal_during_python_test`** (`J`/`L`, `@pytest.mark.contract("C-113")`, `@pytest.mark.command("day0-reload-controller")`)
   - *Point d'entrée* : `bin/mca-init-day0-kiac_mca.sh --reload-controller` / `mca-platform day0 --reload-controller`.
   - *État doublures* : (a) plateforme en Pause (aucun test en cours) ; (b) ConfigMap `mca-recette-accelere` présente (test Python en cours, `tests-perimeter.md`).
   - *Attendu (`bin/mca-init-day0-kiac_mca.sh:1092-1115`, `tests-perimeter.md`)* : (a) charge l'image contrôleur via `kiac load image` et affiche l'indication de mise en service (`bin/mca-init-day0-kiac_mca.sh:1109`) ; (b) sur cible Go (et garde associée), **refus immédiat avant tout `kiac load image` ni mutation**.
   - *Appels interdits* : en (b), aucun appel `kiac load image`, `kubectl apply`, `kubectl rollout`.
5. **`test_c113_day0_trim_nodes_and_reinstall_infra_repo_confirmation`** (`J`/`L`, `@pytest.mark.contract("C-113")`, `@pytest.mark.command("day0-trim-nodes")`, `@pytest.mark.command("day0-reinstall-infra-repo")`)
   - *Point d'entrée* : `--trim-nodes` ; `--reinstall-infra-repo`.
   - *État doublures* : (a) `--trim-nodes` avec 2 nœuds OK puis 1 nœud en échec `fstrim` ; (b) `--reinstall-infra-repo` sans `CONFIRM_REINSTALL_INFRA` puis avec `CONFIRM_REINSTALL_INFRA=<CLUSTER_NAME>`.
   - *Attendu (`bin/mca-init-day0-kiac_mca.sh:1165-1183`, `bin/mca-init-day0-kiac_mca.sh:5777-5784`)* : `--trim-nodes` rend 0 puis 1 si un nœud échoue ; `--reinstall-infra-repo` sans confirmation exacte du nom du cluster échoue avant tout appel d'outil avec `recréation refusée : définissez CONFIRM_REINSTALL_INFRA=... Rien n'a été fait.` (`bin/mca-init-day0-kiac_mca.sh:5783`), et avec confirmation recrée le dépôt d'infra dans `FakeGitForge`.
   - *Appels interdits* : avant confirmation de `--reinstall-infra-repo`, zéro appel `kubectl`, `kiac`, `git` ou `Forgejo`.

#### C-115 — Gouvernance GitOps (13 modes `--governance-*`)
Module porteur : `code/tests/contract/test_c110_c124_platform_and_pod_cli.py`.

1. **`test_c115_governance_status_check_and_sonar_status`** (`B`/`J`, `@pytest.mark.contract("C-115")`, `@pytest.mark.command("day0-governance-status")`, `@pytest.mark.command("day0-governance-check")`, `@pytest.mark.command("day0-governance-sonar-status")`)
   - *Point d'entrée* : `--governance-status [--json]`, `--governance-check [--json]`, `--governance-sonar-status [--json]`.
   - *État doublures* : (a) Argo CD `Synced`/`Healthy` au commit `main` d'`infra-gitops` et porte SonarQube `MCA` conforme (`bugs > 0`, `vulnerabilities > 0`, par défaut) ; (b) révision en retard (`EN RETARD`) puis écart de condition SonarQube (`ÉCART`).
   - *Attendu (`bin/mca-init-day0-kiac_mca.sh:3938-4116`, `bin/mca-init-day0-kiac_mca.sh:5886-5933`)* : `--json` émet le JSON pur **sans bannière** (`bin/mca-init-day0-kiac_mca.sh:5771`) ; code `0` si `À JOUR`/`GO`, code `1` si `EN RETARD`/`ÉCART`/`NO-GO` (sans message « installation interrompue »).
   - *Appels interdits* : aucune mutation sur Forgejo, SonarQube ou Argo CD pour `--governance-status` et `--governance-sonar-status`.
2. **`test_c115_governance_admin_cycle_and_confirmation_refusal`** (`J`/`L`, `@pytest.mark.contract("C-115")`, `@pytest.mark.command("day0-governance-admin-baseline")`, `@pytest.mark.command("day0-governance-admin-check")`, `@pytest.mark.command("day0-governance-admin-revert-pr")`, `@pytest.mark.command("day0-governance-admin-guard")`)
   - *Point d'entrée* : `--governance-admin-baseline --json`, `--governance-admin-check <ETAT> --json`, `--governance-admin-revert-pr --json`, `--governance-admin-guard --json`.
   - *État doublures* : `FakeGitForge` servant `infra-gitops`, SonarQube + Argo CD simulés ; testé d'abord **sans `CONFIRM_GOVERNANCE=1`** puis avec `CONFIRM_GOVERNANCE=1`.
   - *Attendu (`bin/mca-init-day0-kiac_mca.sh:3799-3885`, `bin/mca-init-day0-kiac_mca.sh:5901-5906`)* : sans `CONFIRM_GOVERNANCE=1`, refus immédiat `NO-GO` `confirmation de gouvernance requise` ; avec confirmation, `baseline` enregistre l'instantané, `check` vérifie l'état demandé, `revert-pr` crée une PR limitée au seul fichier de la porte SonarQube (`quality-gate.yaml`) et refuse une branche étrangère (`bin/mca-init-day0-kiac_mca.sh:3799-3858`), `guard` vérifie la restauration ou ouvre la PR de retour (`bin/mca-init-day0-kiac_mca.sh:3861-3884`).
   - *Appels interdits* : avant `CONFIRM_GOVERNANCE=1`, aucun appel de création de branche/PR sur Forgejo.
3. **`test_c115_governance_diff_prove_and_prove_protection`** (`J`/`L`, `@pytest.mark.contract("C-115")`, `@pytest.mark.command("day0-governance-diff")`, `@pytest.mark.command("day0-governance-prove")`, `@pytest.mark.command("day0-governance-prove-protection")`)
   - *Point d'entrée* : `--governance-diff OLD NEW --json`, `--governance-prove --json`, `--governance-prove-protection --json`.
   - *État doublures* : `FakeGitForge` avec deux commits distincts sur `infra-gitops` et règle de protection de branche `main` (refus push direct `403`, acceptation PR).
   - *Attendu (`bin/mca-init-day0-kiac_mca.sh:5913-5951`)* : `--governance-diff` liste exactement les différences entre `OLD` et `NEW` en JSON pur ; `--governance-prove` prouve la synchronisation complète et retourne `GO` ; `--governance-prove-protection` prouve que le push direct sur `main` est rejeté et retourne `GO` (ou `NO-GO` si la protection est désactivée dans `FakeGitForge`).
4. **`test_c115_governance_follow_switch_align_and_master`** (`J`/`L`, `@pytest.mark.contract("C-115")`, `@pytest.mark.command("day0-governance-follow")`, `@pytest.mark.command("day0-governance-switch")`, `@pytest.mark.command("day0-governance-align")`, `@pytest.mark.command("day0-governance-master")`)
   - *Point d'entrée* : `--governance-follow self|peer <addr>`, `--governance-switch self|peer`, `--governance-align`, `--governance-master [NOM] --json`.
   - *État doublures* : `ClusterCliState` + `FakeGitForge` local et pair (avec `FakePeerMac` pour `--governance-master` aussi exercé en T3 C-095).
   - *Attendu (`bin/mca-init-day0-kiac_mca.sh:6037-6047`)* : `--governance-follow` et `--governance-switch` mettent à jour l'Application Argo CD vers l'URL cible (`self` ou `peer`) et enregistrent la source ; `--governance-align` aligne les images et manifestes depuis la source suivie ; `--governance-master` met à jour le master déclaré et renvoie le JSON de verdict.
   - *Refus* : cible inconnue (ni `self`, ni `peer`/nom connu) → code non nul, aucune modification d'Argo CD.

#### C-117 — Identité du dossier, clones et contrôle multi-plateforme
Module porteur : `code/tests/contract/test_c110_c124_platform_and_pod_cli.py`.

1. **`test_c117_init_clone_adoption_and_platforms_check`** (`J`/`L`, `@pytest.mark.contract("C-117")`, `@pytest.mark.command("day0-init-clone")`, `@pytest.mark.command("day0-platforms-check")`)
   - *Point d'entrée* : `bin/mca-init-day0-kiac_mca.sh --init-clone clone-test [--cache-from <dir>]`, `bin/mca-init-day0-kiac_mca.sh --platforms-check`.
   - *État doublures* : dossier clone neuf avec `config/mca.env`, puis deux plateformes sur le même Mac (une saine, puis une avec collision de contexte/port/hosts).
   - *Attendu (`code/mca/tools/platform_folder.sh:3-441`, `bin/mca-init-day0-kiac_mca.sh:4755-4840`)* : `--init-clone` initialise `.local/state/platform-installation.json` avec identité unique, contexte dédié et copie/lien cache si `--cache-from` ; `--platforms-check` rend `0` sans collision, rend `1` avec `✖` pour chaque collision détectée.
   - *Appels interdits* : `--platforms-check` ne modifie ni cluster, ni fichiers d'état.
2. **`test_c117_refuses_mutating_other_folder_platform`** (`J`, `@pytest.mark.contract("C-117")`)
   - *Point d'entrée* : `bin/mca-init-day0-kiac_mca.sh --destroy`, `bin/resume-and-update-kiac-ips.sh`, `bin/platform_mca.sh stop`.
   - *État doublures* : `.local/state/platform-installation.json` pointe vers un autre dossier propriétaire (ou nom de cluster d'un autre dossier).
   - *Attendu (`code/mca/tools/platform_folder.sh`, `bin/mca-init-day0-kiac_mca.sh:5805`, `bin/resume-and-update-kiac-ips.sh:14`)* : refus immédiat en **code `2`** avant tout appel à `kubectl`, `kiac` ou `container`.
   - *Appels interdits* : zéro appel dans `cluster_cli.jsonl`.

#### C-118 — État de la plateforme (`platform_mca.sh status` / `mca-platform platform status`)
Module porteur : `code/tests/contract/test_c110_c124_platform_and_pod_cli.py`.

1. **`test_c118_status_all_states_and_work_with_live_controller`** (`B`/`J`, `@pytest.mark.contract("C-118")`, `@pytest.mark.command("plateforme-etat")`)
   - *Point d'entrée* : `bin/platform_mca.sh status [--json] [--work]` / `mca-platform platform status [--json] [--work]`.
   - *État doublures* : matrice des 6 états sur `ClusterCliState` + contrôleur répondant sur `World` : `aucun-cluster`, `arretee`, `coupure`, `pause`, `production`, `test` ; plus variante `--work` avec tâche active dans le contrôleur et espace récupérable sur les VM.
   - *Attendu (`bin/platform_mca.sh:19-215`)* : JSON canonique exact (`etat`, `depuis`, `geste`, `dernier_etat`, `arretee`, `services_arretes`, `mac_go_libres`, `travail_en_cours` sous `--work`).
   - *Appels interdits* : aucune écriture sur le cluster ni sur `MCA_ETAT_FICHIER`.
2. **`test_c118_detects_python_test_from_exact_configmap_names`** (`B`/`J`, `@pytest.mark.contract("C-118")`, `@pytest.mark.command("plateforme-etat")`)
   - *Point d'entrée* : `bin/platform_mca.sh status --json` / `mca-platform platform status --json`.
   - *État doublures* : (a) ConfigMap `mca-recette-accelere` présente dans `mca-system` ; (b) ConfigMap `mca-recette-retenue` présente seule ; (c) ConfigMaps trompeuses `mca-recette-accel` et `mca-recette-retenues` (piège relevé dans `commands.md:64` sur `platform.go:176,184`).
   - *Attendu (`bin/platform_mca.sh`)* : (a) et (b) retournent `"etat": "test"` ; (c) **ne** retourne **pas** `"test"` (reste `"pause"`). Ce cas garantit la détection du défaut Go existant.

#### C-119 — Cycle de vie de la plateforme (`pause`, `production`, `start`, `stop`, `stop-and-reset`, `force-stop`)
Module porteur : `code/tests/contract/test_c110_c124_platform_and_pod_cli.py`.

1. **`test_c119_pause_and_production_transitions`** (`J`/`L`, `@pytest.mark.contract("C-119")`, `@pytest.mark.command("plateforme-pause")`, `@pytest.mark.command("plateforme-production")`)
   - *Point d'entrée* : `bin/platform_mca.sh pause` puis `production` / `mca-platform platform pause|production`.
   - *État doublures* : cluster actif, CronJob `renovate`, contrôleur HTTP (`World`), ConfigMap `mca-plateforme-etat`.
   - *Attendu (`bin/platform_mca.sh:218-315`)* : `pause` suspend `cronjob/renovate` (`spec.suspend=true`), pose la pause sur le contrôleur via API, écrit `etat=pause` dans la ConfigMap et `MCA_ETAT_FICHIER` ; `production` réactive `cronjob/renovate` (`suspend=false`), lève la pause contrôleur et écrit `etat=production`.
   - *Appels interdits* : aucun appel à `python3 -c` ni à un sous-programme inexistant (`local-call`).
2. **`test_c119_production_refused_and_pause_clears_fast_during_python_test`** (`J`/`L`, `@pytest.mark.contract("C-119")`, `@pytest.mark.command("plateforme-production")`, `@pytest.mark.command("plateforme-pause")`)
   - *État doublures* : test Python en cours (`mca-recette-accelere` + `mca-recette-retenue` présentes).
   - *Attendu (`bin/platform_mca.sh:218-315`, `commands.md:153`)* : `production` est **refusée** (code non nul, aucune levée de pause) ; `pause` rend les délais normaux (appel interne `fast off`), lève les retenues et passe la plateforme en `pause`.
   - *Appels interdits* : lors du refus de `production`, aucune mutation sur `cronjob/renovate` ni sur le contrôleur.
3. **`test_c119_stop_and_start_preserve_replicas_selfheal_and_for_pause`** (`J`/`L`, `@pytest.mark.contract("C-119")`, `@pytest.mark.command("plateforme-arreter")`, `@pytest.mark.command("plateforme-demarrer")`)
   - *Point d'entrée* : `CONFIRM_PLATEFORME=1 bin/platform_mca.sh stop`, puis `start` (et variante `start --for-pause`, et variante après coupure en `production` ou en `test`).
   - *État doublures* : Deployments/StatefulSets de `SERVICES_ARRET` avec `replicas=1`, Applications Argo CD avec `selfHeal=true`, nœuds `control-plane` et `worker-1`.
   - *Attendu (`bin/platform_mca.sh:369-675`)* :
     - `stop` : refuse sans confirmation ni terminal (`bin/platform_mca.sh:377`), mémorise `replicas` et `selfheal` avant de mettre `selfHeal=false` et `replicas=0` dans l'ordre exact `SERVICES_ARRET`, exécute `trim_nodes`, éteint `worker-1` avant `control-plane` (`sort -r`, ligne 462), écrit `arretee=true, par=Arrêter` ;
     - `start` : démarre dans l'ordre inverse (`bin/platform_mca.sh:604`), rétablit `replicas` et `selfHeal`, force les pods `Terminating` (ligne 616), arrive en `pause` après un arrêt explicite ou `--for-pause`, reprend en `production` après une coupure en `production` (ligne 646), marque `test_coupe` après une coupure en `test` (ligne 642), préserve `depuis`/`geste` lors d'un rejeu sans rien d'arrêté (MCA-372, ligne 657), et propage le rapport d'erreur de reprise réseau (`MCA_REPRISE_RAPPORT`, MCA-399) si la reprise IP échoue.
   - *Appels interdits* : `stop` ne doit jamais démarrer le cluster (`MCA_DEMARRAGE_EN_COURS=1`, ligne 392) ; une valeur `replicas`/`selfheal` déjà mémorisée ne doit jamais être écrasée par 0 lors d'un second `stop` (ligne 429, 438).
4. **`test_c119_stop_during_test_and_stop_and_reset_single_confirm_and_incomplete_reset`** (`J`/`L`, `@pytest.mark.contract("C-119")`, `@pytest.mark.contract("C-122")`, `@pytest.mark.command("plateforme-arreter")`, `@pytest.mark.command("plateforme-arreter-remettre-a-zero")`)
   - *Point d'entrée* : `bin/platform_mca.sh stop` (avec test Python en cours) et `bin/platform_mca.sh stop-and-reset` (avec et sans test en cours) / équivalents Go.
   - *État doublures* : (a) test en cours, remise à zéro interne réussie ; (b) `stop-and-reset` sans test en cours ; (c) remise à zéro interne en échec (ex. trace restante → code 1).
   - *Attendu (`bin/platform_mca.sh:369-415`, décision 27.1)* : une seule question de confirmation avant d'agir (`CONFIRM_PLATEFORME=1` sans terminal) ; remise à zéro jouée avant l'arrêt des services (sans `fstrim` redondant : `MCA_SANS_TRIM=1`, ligne 411) ; en (c), l'avertissement `remise à zéro des tests incomplète : l'arrêt continue` est émis, `test_coupe` est noté dans la ConfigMap et le fichier Mac (lignes 412, 457-459), et l'arrêt du cluster va bien jusqu'à l'extinction des VM.
   - *Refus* : avec `MCA_FLEET_RESTORE=1` et un test en cours, refus net `restauration refusée : un test est en cours` sans rien couper (`bin/platform_mca.sh:388,409`).
5. **`test_c119_force_stop_cuts_vms_without_kubectl`** (`J`/`L`, `@pytest.mark.contract("C-119")`, `@pytest.mark.command("plateforme-forcer-arret")`)
   - *Point d'entrée* : `CONFIRM_PLATEFORME=1 bin/platform_mca.sh force-stop` / `mca-platform platform force-stop`.
   - *État doublures* : VM allumées, API Kubernetes volontairement coupée (`kubectl` échoue si appelé).
   - *Attendu (`bin/platform_mca.sh:677-690`)* : éteint immédiatement les VM par `kiac stop node` (`sort -r`), écrit `arretee=true, par=force-stop`, code `0` ; si une VM reste allumée, code non nul (`ligne 685`).
   - *Appels interdits* : **zéro appel `kubectl`** pendant `force-stop` (`bin/platform_mca.sh:677`).

#### C-120 — Reprise réseau MCA-399, `--update-hosts` et `--lan-check`
Module porteur : `code/tests/contract/test_c110_c124_platform_and_pod_cli.py`.

1. **`test_c120_resume_kiac_ips_nominal_and_mca399_retry_and_report`** (`J`/`L`, `@pytest.mark.contract("C-120")`, `@pytest.mark.command("reprise-ips")`)
   - *Point d'entrée* : `bin/resume-and-update-kiac-ips.sh` / `mca-platform hosts`.
   - *État doublures* : `ClusterCliState` avec 3 sous-cas :
     - (a) nominal : `kiac resume` crée le contexte `kiac-<cluster>`, l'API répond sur `/readyz`, Traefik renvoie la nouvelle IP `192.168.64.42` ;
     - (b) MCA-399 reprise réseau : 1er `kiac resume` échoue en affichant `though it is healthy inside the VM`, les 6 sondes `/readyz` échouent, la **seconde** reprise `kiac resume ... --wait 20s` (bornée à 25 s) rétablit `/readyz` ;
     - (c) échec définitif avec `MCA_REPRISE_RAPPORT=<case>/rapport.txt` : `kiac verify cluster` retourne `✗ Kubernetes API`.
   - *Attendu (`bin/resume-and-update-kiac-ips.sh:27-105`)* : (a) met à jour le contexte `$CTX`, supprime le contexte temporaire `kiac-$CLUSTER_NAME`, met à jour `<case>/hosts` avec `192.168.64.42`, code `0` ; (b) relance une seule fois `kiac resume --wait 20s` puis réussit (`bin/resume-and-update-kiac-ips.sh:91-102`) ; (c) écrit `Cause : …
Solution : …` dans `MCA_REPRISE_RAPPORT` et sort en `1` (`bin/resume-and-update-kiac-ips.sh:75-86`).
   - *Appels interdits* : aucune écriture dans `/etc/hosts` réel ; pas plus de 2 appels `kiac resume`.
2. **`test_c120_day0_update_hosts_and_lan_check`** (`J`, `@pytest.mark.contract("C-120")`, `@pytest.mark.command("day0-update-hosts")`, `@pytest.mark.command("day0-lan-check")`)
   - *Point d'entrée* : `bin/mca-init-day0-kiac_mca.sh --update-hosts` et `--lan-check --json` / équivalents Go (`mca-platform day0 --update-hosts` et `--lan-check --json`).
   - *État doublures* : Service Traefik avec IP connue + `FakePeerMac` pour `--lan-check` (un pair joignable, un silencieux).
   - *Attendu (`bin/mca-init-day0-kiac_mca.sh:5519,5923`)* : `--update-hosts` écrit les entrées `*.local` sur `<case>/hosts` ; `--lan-check --json` rend le JSON pur sans bannière, code `0` si `GO` et `1` si `NO-GO`.

#### C-121 — Sauvegarde (`dump.sh`) et restauration complète (`restore.sh`)
Module porteur : `code/tests/contract/test_c110_c124_platform_and_pod_cli.py`.

1. **`test_c121_dump_creates_valid_zip_atomically`** (`J`/`L`, `@pytest.mark.contract("C-121")`, `@pytest.mark.command("dump")`)
   - *Point d'entrée* : `bin/dump.sh <case>/out.zip` / `mca-platform dump <case>/out.zip`.
   - *État doublures* : pod `deploy/forgejo` dans `ClusterCliState` produisant une archive zip valide (contenant `forgejo-db.sql` et `repos/...`), puis variante zip corrompu.
   - *Attendu (`bin/dump.sh:12-50`)* : (a) vérifie l'archive par `unzip -tq`, remplace atomiquement la cible, affiche `✅ Sauvegarde terminée`, code `0` ; (b) archive illisible → code non nul et l'ancienne sauvegarde existante reste intacte (`bin/dump.sh:45`).
   - *Appels interdits* : jamais d'écrasement de `.local/backups/forgejo-dump.zip` du dépôt.
2. **`test_c121_restore_full_lifecycle_and_rollback_on_failure`** (`J`/`L`, `@pytest.mark.contract("C-121")`, `@pytest.mark.command("restore")`)
   - *Point d'entrée* : `bin/restore.sh <case>/dump.zip --oui` / `mca-platform restore <case>/dump.zip --oui`.
   - *État doublures* : `ClusterCliState` avec `deploy/forgejo`, PVC Forgejo et volume virtuel pour le pod d'aide (`forgejo-restore-helper`) ; 3 sous-cas :
     - (a) sans `--oui` ni terminal ;
     - (b) nominal avec `--oui` : inspection, arrêt Forgejo (`replicas=0`), démarrage pod d'aide sur l'image dédiée, copie du zip, `preparer`, arrêt pod d'aide, redémarrage Forgejo (`replicas=1`) + `forgejo admin regenerate hooks` ;
     - (c) échec de démarrage Forgejo après `preparer` → annulation automatique (`forgejo_stop`, `helper_start`, `annuler`, `helper_stop`, `forgejo_start`).
   - *Attendu (`bin/restore.sh:107-220`)* : (a) refus immédiat `confirmation requise : relancez avec --oui` avant toute mutation ; (b) code `0`, données restaurées, pod d'aide supprimé, Forgejo `replicas=1` ; (c) code `1`, `restauration ANNULÉE`, état d'origine de Forgejo restauré et redémarré (`bin/restore.sh:204-207`).
   - *Appels interdits* : en (a), zéro appel `kubectl scale` ou `kubectl run`/`apply`.

#### C-122 — Désinstallation, reconstruction, retrait de projet et remise à zéro interne de l'arrêt
Module porteur : `code/tests/contract/test_c110_c124_platform_and_pod_cli.py`.

1. **`test_c122_teardown_check_and_confirmed_with_and_without_purge_images`** (`J`/`L`, `@pytest.mark.contract("C-122")`, `@pytest.mark.command("teardown-check")`, `@pytest.mark.command("teardown")`, `@pytest.mark.command("teardown-purge-images")`, `@pytest.mark.command("day0-destroy")`)
   - *Point d'entrée* : `bin/teardown_mca.sh --check`, `CONFIRM_DESTROY=<cluster> bin/teardown_mca.sh`, puis `--purge-images` ; et `CONFIRM_DESTROY=<cluster> bin/mca-init-day0-kiac_mca.sh --destroy` (et synonyme `--teardown`).
   - *État doublures* : cluster actif, contexte kubeconfig, jeton Woodpecker, lignes `*.local` dans `<case>/hosts`, dossier `.local/navigateurs/<cluster>-ui`, cache d'images `.local/offline-images/` et images dans `container`.
   - *Attendu (`bin/teardown_mca.sh:14-362`, `bin/mca-init-day0-kiac_mca.sh:5792-5840`)* :
     - `--check` : code `0`, liste ce qui serait enlevé, **zéro suppression** ;
     - sans confirmation ni terminal : refus `Refusé : pas de terminal pour confirmer` (`bin/teardown_mca.sh:306`), rien détruit ;
     - confirmé sans `--purge-images` : cluster détruit, contexte et jeton supprimés, profil `.local/navigateurs/<cluster>-ui` retiré (`bin/teardown_mca.sh:330-335`), lignes `*.local` retirées de `<case>/hosts`, **images conservées** ;
     - confirmé avec `--purge-images` : images MCA supprimées du moteur `container` également ;
     - si des lignes `*.local` subsistent dans `<case>/hosts` (sauf `MCA_TEARDOWN_SANS_RESTE=1`), sortie en code `1` (`bin/teardown_mca.sh:356`).
   - *Refus* : pendant un test en cours (ConfigMap `mca-recette-accelere`), refus avant toute suppression ; moteur `container` impossible à démarrer ou `kiac get clusters` en erreur → rien n'est effacé (`bin/mca-init-day0-kiac_mca.sh:5809-5817`).
   - *Appels interdits* : sous `--check` ou après refus, zéro appel `kiac delete` ni suppression de fichier.
2. **`test_c122_reset_platform_default_path_and_reset_all_refused`** (`J`/`L`, `@pytest.mark.contract("C-122")`, `@pytest.mark.command("remise-a-zero-plateforme")`)
   - *Point d'entrée* : `bin/reset_mca.sh all` puis `CONFIRM_RESET=<cluster> bin/reset_mca.sh platform` (chemin par défaut sans variable de détournement) / `mca-platform reset all|platform`.
   - *Attendu (`bin/reset_mca.sh:33-96`)* : `reset all` échoue immédiatement avec `« reset all » est retiré (MCA-313)` (`bin/reset_mca.sh:90-92`) ; `reset platform` sans `CONFIRM_RESET` refuse sans rien faire ; avec `CONFIRM_RESET=<cluster>`, appelle `teardown` avec `MCA_TEARDOWN_SANS_RESTE=1` (images gardées), réinstalle depuis le cache local, finalise et laisse en Pause.
   - *Appels interdits* : `reset all` n'appelle jamais `teardown`, `day0` ni `container image rm` ; `reset platform` ne supprime jamais `.local/offline-images/`.
3. **`test_c122_remove_project_and_internal_remove_declared`** (`J`/`L`, `@pytest.mark.contract("C-122")`, `@pytest.mark.command("day0-remove-project")`)
   - *Point d'entrée* : `bin/mca-init-day0-kiac_mca.sh --remove-project app-test` (qui appelle `project remove-declared app-test`, hors catalogue mais porté selon `commands.md:152`).
   - *État doublures* : `config/projects.yaml` déclare `demo-app` et `app-test` ; Forgejo contient `app-test` et `apps-gitops` (`bases/app-test`, `production/app-test`) ; SonarQube contient `app-test` et `app-test-pr3` ; contrôleur connaît des tâches pour `app-test`.
   - *Attendu (`bin/mca-init-day0-kiac_mca.sh:5737-5754`)* :
     - `--remove-project demo-app` → refusé (`demo-app est un projet de la plateforme`, ligne 5739) ;
     - projet non déclaré → refusé (ligne 5741) ;
     - sans `CONFIRM_REMOVE_PROJECT=app-test` → refusé (ligne 5749-5752) ;
     - confirmé : supprime le dépôt Forgejo, l'enregistrement Woodpecker, `bases/app-test` et `production/app-test` dans `apps-gitops`, les projets SonarQube `app-test*`, oublie le projet côté contrôleur et retire l'entrée de `config/projects.yaml` en sauvegardant une copie dans un dossier jetable.
   - *Appels interdits* : `demo-app` jamais modifié ni supprimé ; avant confirmation, aucune requête `DELETE` sur Forgejo, SonarQube ou contrôleur.
4. **`test_c122_internal_stop_reset_matrix`** (`J`/`L`, `@pytest.mark.contract("C-122")`, `@pytest.mark.contract("C-119")`, `@pytest.mark.command("plateforme-arreter")`, `@pytest.mark.command("plateforme-arreter-remettre-a-zero")`)
   - *Point d'entrée* : **uniquement** par `CONFIRM_PLATEFORME=1 bin/platform_mca.sh stop` (avec test en cours) et `stop-and-reset` (jamais d'appel direct à la commande publique retirée `acceptance_mca.sh reset`, décision 27.1).
   - *État doublures* : matrice de 6 scénarios sur `SharedPlatform` :
     1. jeton Woodpecker refusé (`401`) → refus avant toute destruction (aucun projet ni dépôt effacé), l'arrêt se poursuit en notant `test_coupe` ;
     2. retenues (`mca-recette-retenue`) + pannes injectées + projets de démonstration (`demo-break`, `demo-clean`, `demo-ui`) présents + un **projet réel hors liste fermée (`client-prod`)** présent dans Forgejo, `apps-gitops` et `config/projects.yaml` → retenues et pannes levées, projets de démonstration supprimés, `demo-app` et dépôts remis à neuf, SonarQube/preuves/comptes nettoyés, **`client-prod` strictement intact** (dépôt, `apps-gitops`, SonarQube, `projects.yaml`) ;
     3. projets de démonstration déjà absents (idempotence) → code `0` sans erreur ;
     4. trace restante après nettoyage (ex. projet SonarQube orphelin qui refuse `DELETE`) → remise à zéro renvoie `NO-GO`, arrêt noté `test_coupe` ;
     5. interruption entre deux étapes puis reprise via un second `stop-and-reset` → reprend proprement et aboutit sans trace résiduelle.
   - *Appels interdits* : **aucun** `DELETE` ni modification sur le dépôt, le dossier `apps-gitops`, le projet SonarQube ni l'entrée `projects.yaml` du projet hors liste fermée `client-prod`.

---

### Lot T3 — État des projets, désinstallation MCA GitOps et master LAN (3 contrats)

Simulateur construit au début de T3 : **`fakes/peer_mac.py`** (section 1.3), s'appuyant sur `fakes/cluster_cli.py` et `World`. Rien ne s'écrit pour les autres commandes `gitops` et `gitops-lan` sorties du périmètre (décision 24).

#### C-091 — État des projets (`acceptance status` et `etat_format.py`)
Module porteur : `code/tests/contract/test_c090_c101_acceptance_gitops.py`.

1. **`test_c091_acceptance_status_entrypoint_nominal_and_single_project`** (`B`/`J`, `@pytest.mark.contract("C-091")`, `@pytest.mark.command("recette-etat")`)
   - *Point d'entrée* : `bin/acceptance_mca.sh status [NOM] [--json]` / `mca-acceptance status [NOM] [--json]`.
   - *État doublures* : `ClusterCliState` + `World` (Forgejo PR ouverte + issues, Woodpecker dernier build, SonarQube quality gate, Argo CD Application, contrôleur `/api/state`), `config/projects.yaml` avec `demo-app` et `app-test`.
   - *Entrées* : `status --json`, puis `status demo-app --json`, puis `status demo-app` (texte).
   - *Attendu (`code/mca/acceptance/etat_format.py:45-335`, `bin/acceptance_mca.sh:890-910`)* : le point d'entrée de `acceptance status` renvoie code `0`, les champs projet/PR/pipeline/Sonar/Argo/tâches en JSON canonique (puis formatés en texte) ; filtre exact sur `demo-app` quand `NOM` est fourni.
   - *Appels interdits* : aucune mutation sur Forgejo, SonarQube, contrôleur ni `ClusterCliState`.
   - *Refus* : projet inconnu → code non nul, message explicite sur stderr.
2. **`test_c091_etat_format_pr_head_sha_no_false_green`** (`B`, `@pytest.mark.contract("C-091")`, `@pytest.mark.command("etat-format")`)
   - *Point d'entrée* : `python3 code/mca/acceptance/etat_format.py <fichier.json> [--json]` / `mca-tools etat-format <fichier.json> [--json]`.
   - *État doublures* : fichier JSON synthétique dont la PR porte `"head": {"sha": "abcdef1234567890..."}` **sans** clé `"sha"` de premier niveau (défaut relevé dans `commands.md:75` et `test-writing-guide.md` §4).
   - *Attendu (`code/mca/acceptance/etat_format.py:160-165`)* : la sortie JSON extrait `head.sha` (tronqué ou complet selon le champ exact de la ligne 160), et la sortie texte l'affiche ; jamais vide ni `null`.

#### C-092 — Transactions `teardown` et `reset` de l'arrêt pour MCA GitOps
Module porteur : `code/tests/contract/test_c090_c101_acceptance_gitops.py`.

1. **`test_c092_teardown_transaction_owned_doubtful_locked_and_interrupted`** (`J`/`L`, `@pytest.mark.contract("C-092")`, `@pytest.mark.command("teardown")`)
   - *Point d'entrée* : `CONFIRM_DESTROY=<cluster> bin/teardown_mca.sh` (qui invoque `gitops_prepare_transaction teardown`, `bin/teardown_mca.sh:321`) / `mca-platform teardown`.
   - *État doublures* : 4 sous-cas avec un dossier tiers `peer-third-party/` à côté du dossier de test :
     - (a) plateforme de test possédée (`.local/state/gitops-test.json` valide, marqueur propriétaire cohérent) → démontée proprement, verrou libéré, dossier tiers intact ;
     - (b) propriété douteuse (marqueur étranger ou lien symbolique hors dossier) → **refus net**, rien supprimé ;
     - (c) verrou déjà tenu par un autre processus (`fcntl.flock` actif sur le fichier de verrou) → **refus net** sans casser l'identité du verrou ;
     - (d) interruption simulée (code `130` / panne injectée) entre deux écritures → `finally` vérifie l'identité du verrou avant `unlink`, conserve le verdict d'erreur initial (`code/mca/acceptance/gitops.sh:835-854`), dossier tiers strictement intact.
   - *Appels interdits* : aucune écriture ni suppression dans `peer-third-party/`.
2. **`test_c092_stop_reset_transaction_matrix`** (`J`/`L`, `@pytest.mark.contract("C-092")`, `@pytest.mark.command("plateforme-arreter-remettre-a-zero")`)
   - *Point d'entrée* : `CONFIRM_PLATEFORME=1 bin/platform_mca.sh stop-and-reset` (jamais `gitops prepare` ni `gitops remove` publics, sortis par décision 24).
   - *État doublures* : 4 sous-cas :
     - (a) aucune plateforme de test MCA GitOps réservée → remise à zéro normale sans toucher de peer ;
     - (b) plateforme de test MCA GitOps présente et **arrêtée** → **jamais démarrée** par le reset, état nettoyé sans appel `kiac resume` ni `platform start` sur le peer ;
     - (c) plateforme de test MCA GitOps en marche → nettoyée puis remise en état attendu ;
     - (d) interruption en cours de transaction → verrou vérifié, verdict non nul préservé (`code/mca/acceptance/gitops.sh:835-854`), reprise ultérieure propre.
   - *Appels interdits* : en (b), zéro appel `start` ou `kiac resume` sur la plateforme de test arrêtée.

#### C-095 — `gitops-lan master`, `--governance-master`, lecture des Mac connectés et écart entre dépôts
Module porteur : `code/tests/contract/test_c090_c101_acceptance_gitops.py`.

1. **`test_c095_gitops_lan_master_and_day0_governance_master_switch_and_read`** (`J`/`L`, `@pytest.mark.contract("C-095")`, `@pytest.mark.command("gitops-lan-master")`, `@pytest.mark.command("day0-governance-master")`)
   - *Point d'entrée* : `bin/acceptance_mca.sh gitops-lan master [NAME] [--peer NAME] [--json]` et `bin/mca-init-day0-kiac_mca.sh --governance-master [NAME] [--json]` / équivalents Go (`mca-acceptance gitops-lan master`, `mca-platform day0 --governance-master`).
   - *État doublures* : `FakePeerMac` (`MacStudio2` local + `MacStudio3` pair en ligne dans `<case>/peers/MacStudio3/`), `FakeGitForge` local et pair avec un écart de commit connu sur `infra-gitops` (`quality-gate.yaml` modifié sur le pair).
   - *Entrées* : (a) lecture sans `NAME` (`--json`) ; (b) changement de master vers `MacStudio3` avec `CONFIRM_GOVERNANCE=1` ; (c) comparaison des dépôts avant changement.
   - *Attendu (`code/mca/acceptance/gitops_lan.py:1327-1374`, `bin/mca-init-day0-kiac_mca.sh:5901-6047`)* :
     - (a) renvoie la liste exacte des Mac connectés, leurs adresses, le master actif et le diff d'`infra-gitops` entre les dépôts ;
     - (b) émet les commandes SSH exactes dans le dossier du pair (`peer_ssh.jsonl`), met à jour le master sur le Mac local et sur le pair, renvoie le JSON de verdict `GO` et code `0` ;
     - les deux points d'entrée (`gitops-lan master` et `--governance-master`) produisent un verdict et des effets cohérents (même code/contrat).
   - *Appels interdits* : aucune connexion SSH réelle ; aucun appel hors `peer.root_dir`.
2. **`test_c095_peer_disappears_mid_operation_and_invalid_names_refused`** (`J`, `@pytest.mark.contract("C-095")`, `@pytest.mark.command("gitops-lan-master")`, `@pytest.mark.command("day0-governance-master")`)
   - *État doublures* : (a) `FakePeerMac` en mode `drop_after(1)` (répond au relevé initial puis disparaît en `rc=255`) ; (b) nom de master invalide (`../evil`, espace, nom inconnu).
   - *Attendu (`code/mca/acceptance/gitops_lan.py:1327-1374`)* : (a) code non nul explicite, JSON d'erreur propre, aucun état corrompu ; (b) refus immédiat avant tout appel `ssh`.
   - *Appels interdits* : en (b), zéro ligne dans `peer_ssh.jsonl`.

---

### Lot T4 — Console (7 contrats)

Simulateur construit au début de T4 : **`harness/termscreen.py`** (section 1.2, s'appuyant sur `pyte==0.8.2` et `wcwidth==0.9.5` selon la décision 29.1). Aucun enregistrement réel, aucun cluster réel, aucun test lancé.

#### C-070 — CLI console (`--installer`, `--verifier`, lancement et refus `recette` en Go)
Module porteur : `code/tests/contract/test_c070_c080_console.py`.

1. **`test_c070_install_and_verify_on_copy_and_invalid_options`** (`J`, `@pytest.mark.contract("C-070")`, `@pytest.mark.command("console-installer")`, `@pytest.mark.command("console-verifier")`, `@pytest.mark.command("console")`)
   - *Point d'entrée* : `bin/console_mca.sh --verifier`, `bin/console_mca.sh --installer` (sur copie confinée avec venv/wheelhouse factice ou Go autonome), `bin/console_mca.sh --help`, `bin/console_mca.sh --inconnue` / `mca-console`.
   - *État doublures* : copie propre du dépôt dans `tmp_path` (`MCA_CONSOLE_RACINE=<copy>`), sans `.local/venv-console/` au départ.
   - *Attendu (`bin/console_mca.sh:64-136`)* :
     - en référence Python : `--verifier` sans venv rend code `1` (`venv-console/ absent`), `--installer` crée `.local/venv-console/` dans la copie (avec pip/wheel local doublé, jamais Internet), puis `--verifier` rend code `0` ;
     - en cible Go : `--installer` et `--verifier` rendent `0` sans jamais créer ni exiger `.local/venv-console/` ni `python3` ;
     - option inconnue (`--inconnue` ou `--installer --inconnue`) → code `2` + aide sur stderr (`bin/console_mca.sh:70,129`).
   - *Appels interdits* : aucune écriture hors de la copie, aucun appel `kubectl`, aucun téléchargement réseau.
2. **`test_c070_go_refuses_recette_subcommand_by_usage`** (`J`, `@pytest.mark.contract("C-070")`, `@pytest.mark.needs_go`)
   - *Point d'entrée* : `mca-console recette quick-start --fil`.
   - *Attendu (décision 24, `tests-perimeter.md`)* : refus net par l'usage (code `2`), aucune session créée, aucun sous-processus lancé.

#### C-071 — Catalogue et manuel synthétiques (renvoi manquant, catalogue invalide)
Module porteur : `code/tests/contract/test_c070_c080_console.py`.

1. **`test_c071_synthetic_catalogue_and_manual_valid_missing_anchor_and_invalid_toml`** (`J`, `@pytest.mark.contract("C-071")`)
   - *Point d'entrée* : chargement du catalogue et du manuel par la console (CLI/vérification ou ouverture de l'écran « Commandes » sur `MCA_CONSOLE_RACINE` synthétique).
   - *État doublures* : 3 copies synthétiques :
     - (a) `commandes.toml` valide + `docs/manuals/commands/all-commands.md` avec toutes les ancres ;
     - (b) une commande référence une ancre `§99.9` absente du manuel ;
     - (c) `commandes.toml` mal formé (TOML invalide, risque hors `{vert, orange, rouge}`, ou `id` dupliqué).
   - *Attendu (`code/mca/console/catalogue.py:1-95`, `code/mca/console/manuel.py:1-80`)* : (a) chargement propre, familles triées numériquement et paragraphes associés ; (b) et (c) erreur explicite nommant l'ancre manquante ou la clé invalide, code non nul, jamais de crash silencieux ni d'exécution.

#### C-074 — Préparation et lancement des commandes, confirmations et filtrage d'environnement
Module porteur : `code/tests/contract/test_c070_c080_console.py`.

1. **`test_c074_confirmation_modes_and_env_filtering_strips_confirm_vars`** (`B`/`J`, `@pytest.mark.contract("C-074")`, `@pytest.mark.command("console")`)
   - *Point d'entrée* : écran « Commandes » dans `termscreen.py` (et vérification directe du plan de lancement).
   - *État doublures* : processus console lancé avec un environnement hôte volontairement pollué : `CONFIRM_DESTROY=mca-cluster`, `CONFIRM_RESET=mca-cluster`, `CONFIRM_RECETTE=1`, `CONFIRM_PLATEFORME=1`, `CONFIRM_GOVERNANCE=1`, `CONFIRM_CUSTOM=foo`. Stubs dans `<case>/bin/` enregistrant `argv` et `env` exacts reçus.
   - *Entrées* : sélection successive dans « Commandes » d'une commande 🟢 verte (`plateforme-etat`), d'une commande 🟠 orange (confirmation `o/n`, d'abord refusée `n` puis acceptée `o`), d'une commande 🔴 rouge à mot (`taper le mot`), d'une commande à `confirmation_interne=true`, de la commande `console` elle-même, et d'une commande `lancable=false`.
   - *Attendu (`code/mca/console/lancement.py:6-79`, `code/mca/console/execution.py:127-153`, `code/mca/console/ui/ecrans.py:601-608`)* :
     - 🟢 lancée sans question ; 🟠 refusée sur `n` (zéro lancement) puis lancée sur `o` ; 🔴 refusée sur mauvais mot, lancée sur le mot exact ; `console` affiche `Vous êtes déjà dans la console.` sans rien lancer ; `lancable=false` affiche `MESSAGE_NON_LANCABLE` sans rien lancer ;
     - **toute** variable `CONFIRM_*` héritée de l'hôte est **supprimée** de l'environnement du processus fils (`execution.py:143-152`) ;
     - seul un geste validé par un panneau d'accueil autorisé (`ENV_PANNEAU`, `lancement.py:31-32`) ajoute `CONFIRM_PLATEFORME=1` (pour `arreter` / `arreter-raz`).
   - *Appels interdits* : aucune transmission de `CONFIRM_DESTROY`, `CONFIRM_RESET` ni `CONFIRM_CUSTOM` au fils ; aucun lancement sur `n` ou mauvais mot.

#### C-075 — Exécution sous PTY, journaux et historique de session
Module porteur : `code/tests/contract/test_c070_c080_console.py`.

1. **`test_c075_pty_execution_writes_session_log_and_history_and_extracts_verify_failures`** (`J`/`L`, `@pytest.mark.contract("C-075")`, `@pytest.mark.command("console")`)
   - *Point d'entrée* : exécution d'une commande (dont `day0-verify` en échec avec bloc `ÉCHECS ET ACTIONS :` et d'une commande introuvable → code `127`) depuis la console sous `termscreen.py` avec `MCA_CONSOLE_SESSIONS=<case>/sessions`.
   - *Attendu (`code/mca/console/execution.py:415-480`, `code/mca/console/lancement.py:33`)* :
     - crée `<case>/sessions/<date>-.../` avec le fichier journal de sortie complet et ajoute l'entrée dans `historique.jsonl` ;
     - coupe proprement les lignes CRLF/UTF-8 sur le PTY, capture le bloc `ÉCHECS ET ACTIONS :` pour `--verify` (`execution.py:426-430`) ;
     - sur binaire absent → code `127` et message `impossible de lancer ...` (`execution.py:450-451`) ;
     - sur interruption (`Ctrl+C` / fermeture écran), le groupe enfant est arrêté proprement sans orphelin.

#### C-076 — Concurrence, relevés en arrière-plan et budget de fermeture 0,5 s
Module porteur : `code/tests/contract/test_c070_c080_console.py`.

1. **`test_c076_probe_cancellation_and_shutdown_budget_under_0_5s`** (`J`, `@pytest.mark.contract("C-076")`, `@pytest.mark.command("console")`)
   - *Point d'entrée* : console lancée dans `termscreen.py` pendant qu'un relevé `platform status --json` (stub bloquant `sleep 30`) est en cours, puis l'utilisateur quitte immédiatement (`q`).
   - *Attendu (`code/mca/console/releve.py:50-95`)* : la console ferme toutes les sondes en cours en tuant leur groupe de processus dans le budget de `0,5 s` (+ tolérance ordonnancement PTY bornée à `2,0 s` au total), aucun processus stub `sleep 30` ne survit après la sortie de la console, et aucune erreur `EPERM` parasite sous macOS si une sonde vient juste de se terminer (MCA-403).
   - *Appels interdits* : aucun processus enfant orphelin détecté par PID/PGID après `close()`.

#### C-077 — Accueil par état, en-tête LAN et écran « Choisir le master »
Module porteur : `code/tests/contract/test_c070_c080_console.py`.

1. **`test_c077_home_screen_matrix_all_states_including_python_test_and_interrupted`** (`L`, `@pytest.mark.contract("C-077")`, `@pytest.mark.command("console")`)
   - *Point d'entrée* : console lancée dans `termscreen.py` contre un stub `platform status --json` paramétré sur les **7 états** : `aucun-cluster`, `arretee`, `coupure` (dernier état `production`), `pause`, `production`, `test` (test Python en cours servi par la doublure), et `pause` avec `test_coupe` (test coupé servi par la doublure).
   - *Attendu (`code/mca/console/plateforme.py:82-286`, `code/mca/console/ui/ecrans.py:305-320`)* :
     - l'écran lu par `pyte` affiche exactement la ligne d'état attendue (`EN PAUSE`, `EN PRODUCTION`, `EN TEST`, `ARRÊTÉE`, `arrêtée (Mac redémarré ?)`, `aucun cluster`, `un test a été coupé le …`) ;
     - seuls les gestes permis pour cet état sont actifs/visibles (`Installer` seulement pour `aucun-cluster`, `Désinstaller` désactivé pendant `test`, etc.) ;
     - **sur la cible Go (`MCA_CONTRACT_TARGET=go`)** : aucune entrée « Tests », « Quitter le test » ni « Remettre les tests à zéro » ni aucune des 53 commandes sorties du périmètre n'apparaît dans l'accueil ni dans l'écran « Toutes les commandes » (décision 24), tout en gardant « Arrêter » et « Arrêter et remettre à zéro » fonctionnels (décision 27.1).
   - *Appels interdits* : aucun lancement de test ou de commande de recette pendant l'affichage.
2. **`test_c077_lan_header_and_choose_master_screen`** (`L`, `@pytest.mark.contract("C-077")`, `@pytest.mark.command("console")`)
   - *Point d'entrée* : console lancée dans `termscreen.py` avec `reseau_local` comprenant un Mac `JOIGNABLE` (`MacStudio3`), un `SILENCIEUSE` (`MacStudio2`), un `INTROUVABLE` (`MacMini`), et `FakePeerMac` pour « Choisir le master ».
   - *Entrées* : ouverture de « Choisir le master », sélection de `MacStudio3` (`Enter`), lecture du diff des dépôts d'infra, annulation par `Escape` puis validation sur un second passage.
   - *Attendu (`code/mca/console/plateforme.py:176-226`, `code/mca/console/ui/ecrans.py:361-425`)* : l'en-tête affiche `Autre Mac : MacStudio3`, `MacStudio2 : ne répond pas`, `MacMini : introuvable` ; l'écran « Choisir le master » liste les Mac connectés, affiche `Comparaison des dépôts d’infra en cours…` puis le diff (ou le message de repli `Écart entre les dépôts non calculé` en cas d'échec de diff, ligne 415), demande confirmation avant d'appeler `--governance-master` / `gitops-lan master`, et sur `Escape` n'émet aucun appel de mutation.
   - *Appels interdits* : aucune mutation avant la confirmation finale ; aucun appel SSH réel.

#### C-079 — Navigation TUI, raccourcis clavier, filtre et redimensionnement sous PTY
Module porteur : `code/tests/contract/test_c070_c080_console.py`.

1. **`test_c079_navigation_filter_manual_tickets_and_resize`** (`L`, `@pytest.mark.contract("C-079")`, `@pytest.mark.command("console")`)
   - *Point d'entrée* : console lancée dans `termscreen.py` (`120x40`).
   - *Entrées* : ouverture de « Toutes les commandes » → touche `/` + saisie `plateforme-etat` → vérification que seule la famille/commande filtrée reste visible → touche `Escape` (efface le filtre et remet le focus à la liste) → touche `F1` (affiche le paragraphe du manuel) → `Escape` → ouverture de « Tickets » (lecture seule des dossiers `past`/`present`/`future` synthétiques) → redimensionnement `resize(90, 28)` → `Escape` → `q`.
   - *Attendu (`code/mca/console/ui/ecrans.py:531-608`)* : chaque écran attendu s'affiche lisiblement dans le tampon `pyte`, le filtre multi-mots fonctionne (`correspond`, ligne 563), le redimensionnement ne fait ni planter ni figer la TUI, `q` rend code `0` proprement.
   - *Appels interdits* : aucune écriture dans `issues/` depuis l'écran « Tickets » (lecture seule).

---

### Lot T5 — Outils et banc Go (9 contrats)

Simulateurs utilisés : `fakes/peer_mac.py`, `fakes/cluster_cli.py`, et pour C-130 (Bonjour réel) un conteneur Linux Apple `container` minimal avec `/etc/hosts` par cas.

#### C-130 — Résolution réseau LAN des Mac (`lan_macs.py` / `mca-tools lan-macs`)
Module porteur : `code/tests/contract/test_c130_c138_tools_and_bench.py`.

1. **`test_c130_real_bonjour_resolution_via_container_hosts_and_tailscale_fallback`** (`B`/`J`, `@pytest.mark.contract("C-130")`)
   - *Point d'entrée* : `python3 code/mca/tools/lan_macs.py ...` / `mca-tools lan-macs ...` exécuté dans un conteneur Linux Apple `container` (`--network none --no-dns` + montage en lecture seule `<case>/hosts:/etc/hosts:ro` contenant `192.168.1.42 MacStudio3.local`), avec `tailscale` absent puis `tailscale` doublé.
   - *Attendu (`code/mca/tools/lan_macs.py:22-112`)* :
     - (a) `MacStudio3.local` est réellement résolu via `socket.getaddrinfo` (Python) / `net.DefaultResolver` (Go) en `192.168.1.42` sans aucun appel réseau sortant ;
     - (b) hôte absent de `/etc/hosts` avec `tailscale` doublé répondant une IPv4 `100.64.0.9` → bascule propre sur la route Tailscale ;
     - (c) hôte inconnu sans Tailscale → verdict introuvable propre, jamais de crash.
   - *Appels interdits* : aucun réseau sortant (`--network none`), aucune lecture ni écriture du `/etc/hosts` du Mac hôte.

#### C-131 — Gestion du parc multi-Mac (`platform_fleet.py` / `mca-platform platform fleet`)
Module porteur : `code/tests/contract/test_c130_c138_tools_and_bench.py`.

1. **`test_c131_fleet_status_go_partiel_and_nogo`** (`B`/`J`, `@pytest.mark.contract("C-131")`, `@pytest.mark.command("plateforme-fleet-status")`)
   - *Point d'entrée* : `bin/platform_mca.sh fleet status [--json] [--local-only] [--peer NOM]` / `mca-platform platform fleet status ...`.
   - *État doublures* : `FakePeerMac` avec 3 scénarios : (a) local + pair joignables → `GO`, code `0` ; (b) local joignable + 1 pair non explicitement demandé `unreachable` → `PARTIEL (<pair>)`, code `0` (`platform_fleet.py:411-412,450`) ; (c) pair explicitement demandé via `--peer` injoignable ou local en erreur → `NO-GO`, code `1`.
   - *Attendu (`code/mca/tools/platform_fleet.py:401-454`)* : structure JSON exacte (`verdict`, `plateformes`, `injoignables`), rendu texte `PARC : GO|PARTIEL (...)|NO-GO`, code `0` pour `GO`/`PARTIEL` et `1` pour `NO-GO`.
   - *Appels interdits* : sous `--local-only`, zéro appel dans `peer_ssh.jsonl`.
2. **`test_c131_fleet_ensure_started_order_and_restore_only_what_changed`** (`J`/`L`, `@pytest.mark.contract("C-131")`, `@pytest.mark.command("plateforme-fleet-ensure-started")`, `@pytest.mark.command("plateforme-fleet-restore")`)
   - *Point d'entrée* : `fleet ensure-started --save-state <case>/fleet.json --json`, puis `fleet restore --state <case>/fleet.json --json`.
   - *État doublures* : local déjà allumé (`pause`), pair A arrêté (moteur `stopped`), pair B déjà en `production`.
   - *Attendu (`code/mca/tools/platform_fleet.py:340-399`)* :
     - `ensure-started` démarre uniquement le pair A (moteur puis plateforme) dans l'ordre défini et enregistre dans `<case>/fleet.json` la liste exacte des actions ;
     - `restore` n'arrête **que** le pair A (ordre inverse, `reversed(actions)`, ligne 360) avec `CONFIRM_PLATEFORME=1 MCA_FLEET_RESTORE=1` (ligne 379), puis arrête son moteur `container` seulement si `container ls -q` est vide (lignes 384-395) ; si le pair A est passé en `production` ou `test` entre-temps, `restore` **refuse** (`restauration refusée : plateforme en ...`, ligne 372) ;
     - fichier `--state` manquant ou corrompu ou hors périmètre → erreur d'usage code `2` (`platform_fleet.py:359,446`).
   - *Appels interdits* : `restore` n'arrête jamais le Mac local ni le pair B (qui étaient déjà allumés avant `ensure-started`), ni le moteur `container` si des conteneurs tournent dessus.

#### C-133 — Moteur de diagnostic complet (`diagnostic_helper.py` / `mca-platform platform diagnose`)
Module porteur : `code/tests/contract/test_c093_c133_tools_pack1.py`.

1. **`test_c133_diagnostic_causes_reserves_solutions_and_missing_probe`** (`B`/`J`, `@pytest.mark.contract("C-133")`, `@pytest.mark.command("plateforme-diagnostic")`)
   - *Point d'entrée* : `bin/platform_mca.sh diagnose [--json] [--for=PARCOURS] [--peer]` / `mca-platform platform diagnose ...`.
   - *État doublures* : `ClusterCliState` + `FakePeerMac` avec 4 profils : (a) tout sain → verdict `GO` ; (b) moteur `container` arrêté + API muette → cause racine unique identifiée + solution exacte ; (c) un relevé optionnel manquant/expiré → réserve explicite (`reserves`) sans faux verdict sain ; (d) option `--for=demarrage` / `--peer` sur pair silencieux.
   - *Attendu (`code/mca/tools/diagnostic_helper.py:76-1274`)* : JSON normalisé contenant `causes`, `reserves`, `solutions`, `verdict`, identiques entre référence et Go.
   - *Appels interdits* : **aucune écriture** dans `MCA_ETAT_FICHIER` ni sur aucune ConfigMap du cluster (vérifié par empreinte avant/après).
2. **`test_c133_diagnostic_run_timeout_124_and_missing_127`** (`J`, `@pytest.mark.contract("C-133")`)
   - *Point d'entrée* : `python3 code/mca/tools/diagnostic_helper.py --run ...` / équivalent Go.
   - *Entrées* : (a) commande qui dépasse le délai → code `124` (groupe nettoyé proprement sans `EPERM` post-MCA-403) ; (b) binaire inexistant → code `127`.
   - *Attendu (`code/mca/tools/diagnostic_helper.py:1215-1274`)* : codes `124` et `127` exacts, sortie diagnostic structurée, zéro écriture sur `MCA_ETAT_FICHIER`.

#### C-134 — Contrôle des règles du projet (`check_project_rules.py` / `mca-check-rules`)
Module porteur : `code/tests/contract/test_c134_c138_tools_pack2.py`.

1. **`test_c134_synthetic_repo_compliant_and_violations`** (`B`/`J`, `@pytest.mark.contract("C-134")`)
   - *Point d'entrée* : `python3 code/mca/tools/check_project_rules.py --racine <repo>` / `mca-check-rules --racine <repo>`.
   - *État doublures* : dépôt Git neuf dans `tmp_path` (`git init`) d'abord conforme (`README.md`, `AGENTS.md`, `PROJECT_RULES.md`, `issues/labels.yaml` et un dossier d'issue `0001` contenant `issue.md` et `comments.md`), puis pollué tour à tour par :
     - fichier non autorisé à la racine (`intruder.txt`) ;
     - référence `MCA-` écrite avec un zéro de tête (violation de `PROJECT_RULES.md` §4.2) ;
     - lien Markdown relatif ou chemin complet d'un dossier d'issue dans un fichier d'issue (violation de `PROJECT_RULES.md` §4.6) ;
     - faux secret synthétique (jeton à préfixe connu ou jeton JWT factice généré à la volée par le test) dans `docs/` ;
     - dossier hors dépôt Git (`--racine /tmp/non-git`).
   - *Attendu (`code/mca/tools/check_project_rules.py:31-631`)* : conforme → code `0`, `RÈGLES DU PROJET : CONFORMES` ; chaque violation → code `1`, ligne `  ÉCART  ...` spécifique et résumé `RÈGLES DU PROJET : N ÉCART(S)` ; hors dépôt Git → code `2`.
   - *Appels interdits* : aucune écriture dans le dépôt analysé.

#### C-135 — Carte des tests et sélection ciblée (`carte_des_tests.py` + `relever_tests.py` / `mca-check`)
Module porteur : `code/tests/contract/test_c134_c138_tools_pack2.py`.

1. **`test_c135_twin_projects_same_selection_missing_incompatible_and_mandatory`** (`B`/`J`, `@pytest.mark.contract("C-135")`)
   - *Point d'entrée* : construction de la carte puis sélection ciblée (`carte_des_tests.py` / `mca-check --cible --dry-run` ou API équivalente) sur un petit dépôt Git synthétique jumeau (2 modules sources, 3 modules tests, 1 contrôle obligatoire).
   - *Entrées* : (a) modification du module A seul → seuls les tests reliés à A + les contrôles obligatoires sont sélectionnés ; (b) carte absente → repli complet (tous les tests sélectionnés) ; (c) carte avec `version != 1` ou version incompatible (`carte_des_tests.py:413`) → carte ignorée et repli complet ; (d) échec mémorisé d'un test → conservé dans la sélection tant qu'il n'a pas réussi.
   - *Attendu (`code/mca/tools/carte_des_tests.py:358-490`)* : décisions de sélection strictement identiques entre référence Python et Go (même ensemble de tests et mêmes raisons).

#### C-136 — Orchestrateur `check_all.sh` / `lancer_controles.py` / `mca-check`
Module porteur : `code/tests/contract/test_c134_c138_tools_pack2.py`.

1. **`test_c136_full_targeted_sequential_failure_lock_and_missing_engine`** (`J`/`L`, `@pytest.mark.contract("C-136")`, `@pytest.mark.command("check-all")`)
   - *Point d'entrée* : `bin/check_all.sh`, `bin/check_all.sh --cible`, `bin/check_all.sh --sequentiel`, `bin/check_all.sh --no-auto-container` / `mca-check` avec les mêmes options, sur un mini-dépôt synthétique (verrou redirigé par `MCA_CHECK_VERROU=<case>/check.lock`, `MCA_ETAT_FICHIER=<case>/etat.json`).
   - *État doublures* : 5 sous-cas :
     - (a) mode complet vert → code `0`, `TOUS LES CONTRÔLES SONT VERTS`, carte écrite ;
     - (b) mode `--cible` après modification d'un fichier → joue uniquement le sous-ensemble prévu, affiche `CIBLÉ` ;
     - (c) mode `--sequentiel` → exécute un contrôle après l'autre en sortie directe ;
     - (d) un contrôle renvoie code `1` → code `1`, `AU MOINS UN CONTRÔLE EN ÉCHEC`, échec mémorisé dans la carte ;
     - (e) verrou `MCA_CHECK_VERROU` tenu par un autre processus (`fcntl.flock`) avec délai court → code `1`, message `verrou ... toujours pris` (`lancer_controles.py:340-355`) ;
     - (f) moteur `container` absent sur un contrôle qui l'exige → échec explicite (jamais de saut silencieux).
   - *Appels interdits* : aucune modification de `.local/state/mca-etat.json` ni de `/tmp/mca-check-all.lock` réels.

#### C-137 — Relais YAML dans le conteneur contrôleur (`test_gitops_yaml.py` / `mca-check` relais YAML)
Module porteur : `code/tests/contract/test_c137_c138_c143_c144_check_linux_bench.py`.

1. **`test_c137_go_yaml_relay_image_selection_errors_and_cleanup_no_python`** (`J`, `@pytest.mark.contract("C-137")`, `@pytest.mark.needs_go`)
   - *Point d'entrée* : lanceur YAML Go (`mca-check` relais YAML / binaire dédié), avec faux `container` dans `<case>/bin/` (via `ClusterCliState`).
   - *État doublures* : 5 sous-cas inspirés de `code/tests/test_gitops_yaml.py:86-158` :
     - (a) image absente de `container image list --quiet` → erreur explicite `aucun téléchargement`, code non nul, zéro `container run` ni `pull` ;
     - (b) deux images candidates ambiguës sans variable de sélection → erreur `sélection locale controller ambiguë` ;
     - (c) conteneur retourne un rapport JSON incomplet (champ manquant ou `failures > 0`) → échec explicite ;
     - (d) expiration du délai → appelle `container delete --force <nom_unique>` **uniquement** sur le nom créé par cet appel (`test_gitops_yaml.py:141`) ;
     - (e) nominal : exécute le binaire YAML Go dans l'image contrôleur Go **sans `--entrypoint python3`** et sans `python3` dans l'image, valide le rapport complet, code `0`.
   - *Appels interdits* : aucun `container image pull`, aucun `python3` invoqué, jamais de nettoyage global de conteneurs tiers.

#### C-138 — Parité routes et états Mermaid de `docs/architecture/controller.md`
Module porteur : `code/tests/contract/test_c137_c138_c143_c144_check_linux_bench.py`.

1. **`test_c138_controller_doc_mermaid_states_extra_and_missing`** (`J`, `@pytest.mark.contract("C-138")`)
   - *Point d'entrée* : contrôle doc contrôleur (`python3 code/tests/test_controleur_doc.py` / `mca-check` contrôle doc contrôleur) sur une copie temporaire de `docs/architecture/controller.md`.
   - *État doublures* : (a) document conforme → code `0` ; (b) ajout d'un état fictif `state "fantome" as fantome` dans `## 2.6 États d'une tâche` → code `1`, signale l'état en trop `fantome` ; (c) suppression de `state "awaiting-security" as ...` → code `1`, signale l'état manquant `awaiting-security` ; (d) ajout ou retrait d'une route dans `## 2.4` ou mauvais compteur `N routes HTTP` → code `1`.
   - *Attendu (`code/tests/test_controleur_doc.py:61-98`)* : mêmes détections d'écart (états en trop, états manquants, routes manquantes/en trop, compteur faux) entre référence Python et Go.

#### C-144 — Parité du banc Go (`go test` + `legacymap`)
Module porteur : `code/tests/contract/test_c137_c138_c143_c144_check_linux_bench.py`.

1. **`test_c144_go_test_suite_and_legacymap_parity_no_orphans`** (`J`, `@pytest.mark.contract("C-144")`, `@pytest.mark.needs_go`)
   - *Point d'entrée* : exécution réelle de `go test -json ./...` dans `code/` (avec `GOPROXY=off GOTOOLCHAIN=local GOMODCACHE=.local/go-cache`) et lecture de la table d'appariement `legacymap` entre tests historiques Python/Bash et tests Go.
   - *Attendu (`contracts.md` C-144, `test-writing-guide.md` §4)* :
     - passage réel du banc Go avec `EXIT=0` et zéro test sauté non justifié ;
     - chaque test historique dans le périmètre (hors les 16 contrats sortis par décision 24) est apparié dans `legacymap` à au moins un test Go réellement exécuté et `pass` dans la sortie `go test -json` ;
     - **zéro contrat orphelin** dans `legacymap` (aucun test déclaré absent de la sortie réelle, aucun contrat du périmètre oublié).
   - *Appels interdits* : aucun appel réseau (`GOPROXY=off`), aucun `python3 -m unittest` lancé depuis `go test` ou `mca-check`.

---

### Lot T6 — Autonomie, images et manifestes (`needs_go`, 3 contrats)

Modules à créer au lot T6 (`test-strategy.md` §9) : `code/tests/contract/test_c146_autonomie_sans_python.py`, `code/tests/contract/test_c147_images_go.py`, `code/tests/contract/test_c148_manifestes_go.py`. Tous les cas de T6 portent `@pytest.mark.needs_go` : ils restent rouges sur les binaires Go actuels tant que les lots Go correspondants ne les ont pas livrés, et T6 se reçoit sur la justesse des cas et la cause explicable de chaque échec face à la version Go actuelle (`supervision.md`).

#### C-146 — Autonomie sans Python ni Bash (les 62 commandes du périmètre)
Module porteur : `code/tests/contract/test_c146_autonomie_sans_python.py`.

1. **`test_c146_every_in_scope_command_runs_from_no_python_no_bash_copy`** (`B`/`J`, `@pytest.mark.contract("C-146")`, `@pytest.mark.needs_go`, paramétré sur les **62 identifiants du périmètre de `commands.md`** + l'interne `remove-declared`, chaque paramètre posant `@pytest.mark.command(<id>)`)
   - *Point d'entrée* : la copie de travail sans aucun `.py` ni `.sh` de MCA livrée par B0.9 (`confine.py` interdisant `python`, `python3`, `ruby`, `perl` dans le profil `sandbox-exec`), comparée à l'exécution de la même commande sur la copie référence Python/Bash contre le même état de `ClusterCliState` + `World` + `FakePeerMac`.
   - *État doublures* : jeu minimal cohérent par famille de commande (réutilisant les fixtures de T2/T3/T4/T5).
   - *Attendu (`contracts.md` C-146, `commands.md`)* :
     - même code de sortie et sortie/effets conformes à la référence (niveaux `B`/`J`/`L` identiques aux lots T2–T5) ;
     - **aucun** processus `python`, `python3` ni script `.sh` de MCA lancé dans la trace du cas ni bloqué par `sandbox-exec`.
   - *Appels interdits* : `execve` sur tout interpréteur Python ou tout script sous `bin/*.sh` ou `code/**/*.py`.

#### C-147 — Images OCI Go hors réseau (`linux/arm64`, `linux/amd64`, sans Python, avec serveur OpenHands)
Module porteur : `code/tests/contract/test_c147_images_go.py`.

1. **`test_c147_offline_build_and_boot_go_images_arm64_and_amd64`** (`J`/`L`, `@pytest.mark.contract("C-147")`, `@pytest.mark.needs_go`)
   - *Point d'entrée* : construction hors réseau (`--network none` / cache `.local/go-cache` et cache OCI local) de chaque image Go (`controller`, `repair-node`, `ui-runner`, `sonar-scanner`, `ci-tools`, `forgejo-restore` si dédiée) pour `linux/arm64` et `linux/amd64`, puis démarrage dans Apple `container` (`container run --rm --network none --no-dns ...`).
   - *État doublures* : `code/images/Dockerfile.*` Go + `.local/offline-images/versions.lock` + `.local/go-cache`.
   - *Attendu (`contracts.md` C-147, `code/images/Dockerfile.*`, décision 26)* :
     - les images `linux/arm64` et `linux/amd64` se construisent hors réseau (`EXIT=0`) et ont la bonne architecture dans `container image inspect` ;
     - chaque image `linux/arm64` démarre réellement dans Apple `container` (sonde `--help`/`--version` ou `/healthz`) ;
     - pour `linux/amd64`, tentative réelle dans Apple `container` : si l'hôte ARM exécute `linux/amd64` via Rosetta, le démarrage est prouvé vert ; si l'exécution `amd64` n'est pas supportée sur la machine courante, le résultat de démarrage `amd64` est explicitement déclaré `non prouvé` dans le rapport (jamais silencieux, jamais faux vert) ;
     - **aucune** image de base de MCA ne contient d'interpréteur Python pour exécuter le contrôleur, le rafraîchissement OSV, la porte SonarQube ou la restauration (`which python3` échoue dans les images pures Go) ;
     - le serveur OpenHands (`openhands-agent-server`) figure bien avec son empreinte épinglée dans `versions.lock` (le seul composant tiers qui conserve son propre runtime).
   - *Appels interdits* : tout téléchargement réseau pendant le build (`GOPROXY=off`, `--network none`).

#### C-148 — Dépôt d'infra rendu par la version Go sans Python
Module porteur : `code/tests/contract/test_c148_manifestes_go.py`.

1. **`test_c148_rendered_infra_gitops_manifests_match_reference_without_python`** (`J`/`L`, `@pytest.mark.contract("C-148")`, `@pytest.mark.needs_go`)
   - *Point d'entrée* : publication/rendu du dépôt `infra-gitops` et `helm template` produits par la version Go (`mca-platform day0` / `mca-build`) comparés au rendu de la référence Python/Bash (`code/gitops/infra-gitops/`).
   - *État doublures* : `values-published.yaml` synthétique identique pour les deux versions.
   - *Attendu (`code/gitops/infra-gitops/mca/governance/templates/renovate.yaml:1-79`, `code/gitops/infra-gitops/mca/governance/templates/controller.yaml:1-90`, `code/gitops/infra-gitops/sonarqube/resources/quality-gate.yaml:1-90`, `code/gitops/infra-gitops/mca/governance/templates/networkpolicies.yaml`)* :
     - mêmes noms d'objets Kubernetes, namespaces, labels, PVC (`renovate-cache-w1`, `mca-state-pvc`), variables d'environnement, montages, `securityContext` (`runAsNonRoot: true`, `allowPrivilegeEscalation: false`, `capabilities.drop: [ALL]`), limites mémoire/CPU et NetworkPolicies que la référence ;
     - **zéro invocation Python** dans les manifestes rendus par Go :
       1. CronJob `renovate` : remplace `["/usr/bin/python3", "-I", "/etc/mca-osv/osv_db_refresh.py", ...]` (`renovate.yaml:54`) par le binaire Go `mca-osv-refresh` ;
       2. Job `sonar-quality-gate` : remplace `apply_gate.py` (`quality-gate.yaml:11-83`) par le binaire Go `mca-sonar-gate` ;
       3. Deployment `controller` (`controller.yaml`) : exécute `mca-controller` sans Python ;
       4. Specs Jobs des workers (`repair-node`, `ui-runner`) et garde réseau (`netpol-gate`) : binaires Go sans Python.
   - *Appels interdits* : aucune chaîne `python3` ni `*.py` dans les champs `command`/`args`/`data` des objets rendus par la version Go (hors commentaires explicites si tolérés, aucun script exécuté).

---

### Lot T7 — Interchangeabilité (décision 18 et décision 27.1, 1 contrat)

Module à créer au lot T7 (`test-strategy.md` §9) : `code/tests/contract/test_c145_interchangeabilite.py`. Simulateur utilisé : **`fakes/shared_platform.py`** (section 1.4).

#### C-145 — Interchangeabilité processus entier par processus entier (liste fermée, sans les tests)
Module porteur : `code/tests/contract/test_c145_interchangeabilite.py`.

**Liste fermée des processus interchangeables** (strictement hors partie « Tests » selon décision 24) :
1. Installation / cache hors ligne (`script1` + `day0` + `setup`),
2. Vérification (`day0 --verify`),
3. Cycle de vie plateforme (`platform status`, `pause`, `production`, `stop`, `start`, `stop-and-reset`, `force-stop`),
4. Gouvernance GitOps (`--governance-status`, `--governance-check`, `--governance-sonar-status`, `--governance-master` / `gitops-lan master`),
5. Sauvegarde / restauration (`dump`, `restore`),
6. Gestion de projets (`--add-project`, `--reconcile-projects`, `--remove-project`),
7. Contrôleur en service (cycle PR : webhook → policy → security → preview → merge, sur même `state_dir` et même `World`),
8. Workers et services autonomes (`osv_db_refresh`, `llm_preflight`, `run_repair`, `run_ui_agent`),
9. Outils d'exploitation (`diagnose`, `fleet`, `check_project_rules`, `check_all`),
10. Console (écran accueil, commandes, historique et sessions sous `MCA_CONSOLE_SESSIONS`).

1. **`test_c145_python_then_python_witness_all_closed_processes`** (`J`/`L`, `@pytest.mark.contract("C-145")`)
   - *Point d'entrée* : témoin exécutable immédiatement sur la référence seule (`MCA_CONTRACT_TARGET=python`), enchaînant `python → python → python` sur `SharedPlatform` pour chaque processus de la liste fermée sans aucune action ni traduction entre deux étapes.
   - *Attendu* : vert à 100 % sur la référence ; prouve que `SharedPlatform` et chaque scénario d'enchaînement fonctionnent avant l'arrivée des binaires Go.
2. **`test_c145_py_go_py_and_go_py_go_chains_without_action_between`** (`J`/`L`, `@pytest.mark.contract("C-145")`, `@pytest.mark.needs_go`, paramétré sur les 10 processus de la liste fermée)
   - *Point d'entrée* : sur `SharedPlatform`, enchaînements **Python → Go → Python** puis **Go → Python → Go** sans aucune remise à zéro ni étape intermédiaire.
   - *Attendu (`contracts.md` C-145, décision 18)* :
     - après chaque processus Go, les contrôles de la version Python (`day0 --verify`, `platform status --json`, `--governance-status --json`, `check_project_rules`) sont **verts** ;
     - les images déclarées dans `versions.lock` / `values-published.yaml` correspondent à la version présente dans le dossier au moment du rendu ;
     - aucun fichier d'état (`MCA_ETAT_FICHIER`, `state.json`, `historique.jsonl`, ConfigMaps) n'est cassé ni vidé lors du passage d'une version à l'autre.
   - *Appels interdits* : aucune délégation Python/Bash pendant les étapes marquées `"go"`.
3. **`test_c145_go_processes_during_and_after_python_test_including_go_stop`** (`J`/`L`, `@pytest.mark.contract("C-145")`, `@pytest.mark.contract("C-119")`, `@pytest.mark.contract("C-122")`, `@pytest.mark.needs_go`)
   - *Point d'entrée* : `SharedPlatform.seed_python_test_state(mode="running", with_holds=True, with_faults=True, with_demo_projects=True, with_real_project=True)` puis exécution côté **Go** :
     - (a) `mca-platform platform status --json` → lit `"etat": "test"` ;
     - (b) `mca-platform platform production` → **refusé** (rien modifié) ;
     - (c) `mca-platform day0 --reload-controller` → **refusé avant toute action** (`tests-perimeter.md`) ;
     - (d) `mca-platform platform pause` → rend les délais normaux et lève les retenues ;
     - (e) sur un second état `mode="running"` : `CONFIRM_PLATEFORME=1 mca-platform platform stop` → exécute la remise à zéro interne (décision 27.1), nettoie les projets de démonstration, **laisse intact le projet réel `client-prod`**, éteint les VM ; puis `bin/platform_mca.sh start` (Python) repart proprement en Pause avec contrôles Python verts ;
     - (f) sur un état `mode="interrupted"` (coupure pendant un test Python) : `mca-platform platform start` → repart en Pause et marque `test_coupe`, relu par la console Python et Go.
   - *Appels interdits* : aucune suppression du projet réel `client-prod` ; aucun appel `bin/acceptance_mca.sh` (script Bash) par le binaire Go lors de (d) ou (e).

---

### Lot T8 — Propriétés, couverture de branches et réception de la référence (5 contrats + couverture)

Module porteur pour les propriétés : `code/tests/contract/test_c001_c008_core_pure.py` (pour C-002, C-003, C-006) et `code/tests/contract/test_c050_c058_fonctionnement.py` ou `test_c021_c029_routes_ci.py` (pour C-010, C-011), avec `hypothesis` (`@settings(max_examples=..., derandomize=True)` pour un déterminisme strict sur trois passages consécutifs).

#### C-002 — Propriétés sur les chemins et politiques de protection (`check_paths`, `path_matches`)
Module porteur : `code/tests/contract/test_c001_c008_core_pure.py`.

1. **`test_c002_property_paths_unicode_spaces_renames_and_protected`** (`B`, `@pytest.mark.contract("C-002")`, `max_examples=150`)
   - *Point d'entrée* : `code/mca_core.py:22-84` (`path_matches`, `protected_patterns`, `check_paths`) vs binaire Go `mca-core-cli` (ou route/outil pur).
   - *Entrées générées (Hypothesis)* : chemins aléatoires comprenant Unicode (accents, emojis), espaces, sous-dossiers profonds, préfixes `./`, motifs glob (`*`, `**`, `?`), listes d'ajouts/renommages/suppressions et acteurs `renovate` / `agent` / `human`.
   - *Attendu (`code/mca_core.py:22-84`)* : verdict identique octet pour octet entre Python et Go ; un chemin correspondant à `protected_patterns` n'est jamais autorisé pour `agent` ; `check_paths` est invariant à l'ordre d'entrée des chemins (après tri) et sans effet de bord.

#### C-003 — Propriétés sur signatures de diff, secrets et manifestes/verrous (`diff_signature`, `diff_files`, `detect_downgrades`, `detect_added_dependencies`)
Module porteur : `code/tests/contract/test_c001_c008_core_pure.py`.

1. **`test_c003_property_diff_signature_files_and_package_downgrades`** (`B`, `@pytest.mark.contract("C-003")`, `max_examples=150`)
   - *Point d'entrée* : `code/mca_core.py:85-264` vs équivalent Go.
   - *Entrées générées (Hypothesis)* : diffs unifiés aléatoires avec renommages, suppressions, fichiers binaires, espaces dans les noms, `package.json` + lockfiles avec ajouts, suppressions, montées et descentes de versions semver (pré-versions comprises) et changements de scripts `preinstall`/`postinstall`.
   - *Attendu (`code/mca_core.py:85-264`)* : même signature de diff, même ensemble `diff_files`, même détection de rétrogradations (`detect_downgrades_all`), d'ajouts (`detect_added_dependencies_all`) et de changements de scripts (`scripts_changed`) entre Python et Go.

#### C-006 — Propriétés sur semver et lockfiles npm imbriqués (`semver_satisfies`, `lock_refresh_plan`)
Module porteur : `code/tests/contract/test_c001_c008_core_pure.py`.

1. **`test_c006_property_semver_ranges_and_nested_npm_lockfiles`** (`B`, `@pytest.mark.contract("C-006")`, `max_examples=200`)
   - *Point d'entrée* : `code/mca_core.py:1018-1207` (`lockfile_packages`, `semver_satisfies`, `lock_refresh_plan`) vs équivalent Go.
   - *Entrées générées (Hypothesis)* : arbres `package-lock.json` v2/v3 aléatoires avec dépendances imbriquées (`node_modules/a/node_modules/b`), plages semver (`^`, `~`, `>=`, `<`, `||`, `*`, `1.x`, tirets) et listes de vulnérabilités OSV avec versions corrigées.
   - *Attendu (`code/mca_core.py:1018-1207`)* : mêmes paquets sélectionnés, mêmes résolutions `_resolve_in_lock`, même plan de rafraîchissement exact entre Python et Go ; aucune version choisie ne viole la plage semver du parent.

#### C-010 — Propriétés aller-retour `state.json` (accents, `<>&`, structures vides, clés inconnues)
Module porteur : `code/tests/contract/test_c050_c058_fonctionnement.py`.

1. **`test_c010_property_state_json_roundtrip_python_go_python`** (`B`, `@pytest.mark.contract("C-010")`, `max_examples=40` quand il passe par le contrôleur, `max_examples=150` sur sérialiseur pur)
   - *Point d'entrée* : persistance `state.json` du contrôleur (`ct.Controller` borné à 40 exemples) et outil de lecture/écriture `state.json` (150 exemples).
   - *Entrées générées (Hypothesis)* : dictionnaires arbitraires valides contenant chaînes Unicode accentuées, caractères `<`, `>`, `&`, `"`, `
`, listes vides `[]`, objets vides `{}`, entiers, booléens, `null` et **clés inconnues arbitraires** à différents niveaux.
   - *Attendu (`test-strategy.md` §7)* : aller-retour Python → Go → Python sans aucune perte de clé inconnue, sans échappement parasite `<`/`>`/`&` qui altérerait le JSON sémantique, ni conversion de `[]` en `null` (piège classique des slices nil en Go !).

#### C-011 — Propriétés sur les 6 lecteurs YAML (dont PyYAML et Ruby Psych)
Module porteur : `code/tests/contract/test_c021_c029_routes_ci.py`.

1. **`test_c011_property_yaml_roundtrip_and_six_readers_parity`** (`B`/`J`, `@pytest.mark.contract("C-011")`, `max_examples=100`, borné à 20 exemples si passage par contrôleur)
   - *Point d'entrée* : `code/mca_core.py:909-999` (`to_yaml`, `render_preview_files`, `apply_production_digest`, `render_candidate_pipeline`) vs Go, relu par `PyYAML` (Python), `yaml.v3` (Go), `helm template` / Kustomize et Ruby Psych (si présent sur le Mac pour les pipelines/YAML sensibles aux pièges YAML 1.1 : `yes`, `no`, `on`, `off`, `0123`, `1.0`, chaînes multi-lignes, caractères `:`, `#`, `%`, `@`, quotes).
   - *Attendu (`code/mca_core.py:909-999`, `test-strategy.md` §7)* : aucun piège YAML 1.1 (ex. chaîne `"on"` ou `"no"` ou `"0123"` ou SHA hexadécimal `"1234e56"` jamais relu comme booléen, entier octal ou flottant), structure décodée strictement identique sur tous les lecteurs et entre Python et Go.

#### Couverture de branches ≥ 90 % et réception de la référence (lot T8)
- Configuration `.coveragerc-contract` contenant uniquement les **4 exclusions justifiées** de `test-strategy.md` §8 (branches OS non courant macOS/Linux, SDK OpenHands en mémoire, pixels/couleurs TUI, routes FastAPI automatiques `/openapi.json`, `/docs`, `/redoc`).
- Mesure `coverage run --branch` sur les processus du poste **et** à l'intérieur du conteneur du contrôleur (`ct.Controller` avec montage du dossier `coverage` et arrêt propre `SIGTERM` pour vidage `.coverage.*`), suivie de `coverage combine`, `coverage report --show-missing` et `coverage json`.
- Vérification que chaque module critique de `test-strategy.md` §8 (`code/mca_core.py`, `code/mca_controller.py`, `code/forgejo_restore.py`, `code/mca/renovate/osv_db_refresh.py`, parties déterministes de `code/mca/workers/`, modules du périmètre de `code/mca/console/`, `etat_format.py`, partie `master`/lecture de `gitops_lan.py`, `code/mca/tools/`) atteint **≥ 90 % de branches**, puis 3 passages complets consécutifs (`MCA_CONTRACT_TARGET=python MCA_CONTRACT_STRICT=1`), 4 variantes d'`implementation_nulle.py` et `bin/check_all.sh` verts.

---

## 4. Matrices de complétude (47 contrats et 62 commandes du périmètre)

### 4.1 Les 47 contrats du registre (`test-writing-guide.md` §4)

| Lot | Nb | Contrats conçus dans ce document |
|---|---|---|
| **T1** | 7 | `C-059`, `C-066`, `C-067`, `C-068`, `C-124`, `C-140`, `C-141` |
| **T2** | 12 | `C-110`, `C-114`, `C-111`, `C-112`, `C-113`, `C-115`, `C-117`, `C-118`, `C-119`, `C-120`, `C-121`, `C-122` |
| **T3** | 3 | `C-091`, `C-092`, `C-095` |
| **T4** | 7 | `C-070`, `C-071`, `C-074`, `C-075`, `C-076`, `C-077`, `C-079` |
| **T5** | 9 | `C-130`, `C-131`, `C-133`, `C-134`, `C-135`, `C-136`, `C-137`, `C-138`, `C-144` |
| **T6** | 3 | `C-146`, `C-147`, `C-148` |
| **T7** | 1 | `C-145` |
| **T8** | 5 | `C-002`, `C-003`, `C-006`, `C-010`, `C-011` (+ couverture ≥ 90 % des modules critiques) |
| **Total** | **47** | **47 / 47 contrats couverts** (zéro oubli ; `C-080` reste `python_only`, les 16 contrats sortis restent dans `contrats_hors_perimetre`). |

### 4.2 Couverture des 62 commandes du périmètre (`commands.md`) + commandes internes portées

| Commande (`@pytest.mark.command`) | Contrat(s) | Lot principal (+ T6 C-146) | Cas principal |
|---|---|---|---|
| `script1` | C-111 | T2 | `test_c111_full_cache_creates_lock_images_and_sha256sums`, `test_c111_corrupted_or_stale_cache_detected_and_rebuilt` |
| `script1-controller` | C-111 | T2 | `test_c111_only_controller_rebuilds_controller_only` |
| `script1-delete-builder` | C-111 | T2 | `test_c111_delete_builder_removes_builder_only` |
| `day0` | C-112, C-113 | T2 | `test_c112_day0_full_install_renders_manifests_and_publishes_gitops` |
| `day0-finalize` | C-113 | T2 | `test_c113_day0_finalize_reconcile_add_resume_projects` |
| `day0-verify` | C-114 | T2 | `test_c114_verify_all_green_and_omlx_pending_rc3`, `test_c114_verify_failures_block_actions_and_no_color` |
| `day0-reconcile-projects` | C-113 | T2 | `test_c113_day0_finalize_reconcile_add_resume_projects` |
| `day0-add-project` | C-113 | T2 | `test_c113_day0_finalize_reconcile_add_resume_projects` |
| `day0-remove-project` | C-122 | T2 | `test_c122_remove_project_and_internal_remove_declared` (exerce aussi l'interne `project remove-declared`) |
| `day0-resume-project` | C-113 | T2 | `test_c113_day0_finalize_reconcile_add_resume_projects` |
| `day0-renovate-preflight` | C-113 | T2 | `test_c113_day0_renovate_preflight_go_and_nogo_oom_and_unsched` |
| `day0-reload-controller` | C-113 | T2 | `test_c113_day0_reload_controller_and_refusal_during_python_test` |
| `day0-trim-nodes` | C-113 | T2 | `test_c113_day0_trim_nodes_and_reinstall_infra_repo_confirmation` |
| `day0-reinstall-infra-repo` | C-113 | T2 | `test_c113_day0_trim_nodes_and_reinstall_infra_repo_confirmation` |
| `day0-init-clone` | C-117 | T2 | `test_c117_init_clone_adoption_and_platforms_check` |
| `day0-platforms-check` | C-117 | T2 | `test_c117_init_clone_adoption_and_platforms_check` |
| `day0-governance-align` | C-115 | T2 | `test_c115_governance_follow_switch_align_and_master` |
| `day0-governance-status` | C-115 | T2 | `test_c115_governance_status_check_and_sonar_status` |
| `day0-governance-check` | C-115 | T2 | `test_c115_governance_status_check_and_sonar_status` |
| `day0-governance-sonar-status` | C-115 | T2 | `test_c115_governance_status_check_and_sonar_status` |
| `day0-governance-admin-baseline` | C-115 | T2 | `test_c115_governance_admin_cycle_and_confirmation_refusal` |
| `day0-governance-admin-check` | C-115 | T2 | `test_c115_governance_admin_cycle_and_confirmation_refusal` |
| `day0-governance-admin-revert-pr` | C-115 | T2 | `test_c115_governance_admin_cycle_and_confirmation_refusal` |
| `day0-governance-admin-guard` | C-115 | T2 | `test_c115_governance_admin_cycle_and_confirmation_refusal` |
| `day0-governance-diff` | C-115 | T2 | `test_c115_governance_diff_prove_and_prove_protection` |
| `day0-governance-prove` | C-115 | T2 | `test_c115_governance_diff_prove_and_prove_protection` |
| `day0-governance-prove-protection` | C-115 | T2 | `test_c115_governance_diff_prove_and_prove_protection` |
| `day0-governance-follow` | C-115 | T2 | `test_c115_governance_follow_switch_align_and_master` |
| `day0-lan-check` | C-120 | T2 | `test_c120_day0_update_hosts_and_lan_check` |
| `day0-governance-switch` | C-115 | T2 | `test_c115_governance_follow_switch_align_and_master` |
| `day0-update-hosts` | C-120 | T2 | `test_c120_day0_update_hosts_and_lan_check` |
| `day0-destroy` | C-122 | T2 | `test_c122_teardown_check_and_confirmed_with_and_without_purge_images` |
| `reprise-ips` | C-120 | T2 | `test_c120_resume_kiac_ips_nominal_and_mca399_retry_and_report` |
| `dump` | C-121 | T2 | `test_c121_dump_creates_valid_zip_atomically` |
| `restore` | C-121 | T2 | `test_c121_restore_full_lifecycle_and_rollback_on_failure` |
| `teardown` | C-122, C-092 | T2, T3 | `test_c122_teardown_check_and_confirmed_with_and_without_purge_images`, `test_c092_teardown_transaction_owned_doubtful_locked_and_interrupted` |
| `teardown-purge-images` | C-122 | T2 | `test_c122_teardown_check_and_confirmed_with_and_without_purge_images` |
| `teardown-check` | C-122 | T2 | `test_c122_teardown_check_and_confirmed_with_and_without_purge_images` |
| `setup` | C-110 | T2 | `test_c110_setup_default_path_green_ends_in_pause`, `test_c110_setup_verify_failure_red_report_no_pause`, `test_c110_setup_verify_rc3_omlx_unavailable_warns_and_continues`, `test_c110_setup_preserves_production_or_test_state` |
| `setup-check` | C-110 | T2 | `test_c110_setup_check_go_and_nogo` |
| `remise-a-zero-plateforme` | C-122 | T2 | `test_c122_reset_platform_default_path_and_reset_all_refused` |
| `recette-etat` | C-091 | T3 | `test_c091_acceptance_status_entrypoint_nominal_and_single_project` |
| `plateforme-etat` | C-118 | T2 | `test_c118_status_all_states_and_work_with_live_controller`, `test_c118_detects_python_test_from_exact_configmap_names` |
| `plateforme-diagnostic` | C-133 | T5 | `test_c133_diagnostic_causes_reserves_solutions_and_missing_probe` |
| `plateforme-fleet-status` | C-131 | T5 | `test_c131_fleet_status_go_partiel_and_nogo` |
| `plateforme-fleet-ensure-started` | C-131 | T5 | `test_c131_fleet_ensure_started_order_and_restore_only_what_changed` |
| `plateforme-fleet-restore` | C-131 | T5 | `test_c131_fleet_ensure_started_order_and_restore_only_what_changed` |
| `plateforme-pause` | C-119 | T2 | `test_c119_pause_and_production_transitions`, `test_c119_production_refused_and_pause_clears_fast_during_python_test` (exerce aussi l'interne `fast off`) |
| `plateforme-production` | C-119 | T2 | `test_c119_pause_and_production_transitions`, `test_c119_production_refused_and_pause_clears_fast_during_python_test` |
| `plateforme-demarrer` | C-119 | T2 | `test_c119_stop_and_start_preserve_replicas_selfheal_and_for_pause` |
| `plateforme-arreter` | C-119, C-122 | T2 | `test_c119_stop_during_test_and_stop_and_reset_single_confirm_and_incomplete_reset`, `test_c122_internal_stop_reset_matrix` (exerce aussi l'interne `reset` de l'arrêt) |
| `plateforme-arreter-remettre-a-zero` | C-119, C-122, C-092 | T2, T3 | `test_c119_stop_during_test_and_stop_and_reset_single_confirm_and_incomplete_reset`, `test_c122_internal_stop_reset_matrix`, `test_c092_stop_reset_transaction_matrix` |
| `plateforme-forcer-arret` | C-119 | T2 | `test_c119_force_stop_cuts_vms_without_kubectl` |
| `etat-format` | C-091 | T3 | `test_c091_etat_format_pr_head_sha_no_false_green` |
| `check-all` | C-136 | T5 | `test_c136_full_targeted_sequential_failure_lock_and_missing_engine` |
| `llm-preflight` | C-065 | déjà en place (+ T1 C-140, T6 C-146) | `test_c064_c065_sonar_llm.py` (marqueur `@pytest.mark.command("llm-preflight")` posé en B0) |
| `forgejo-restore-moteur` | C-060, C-061 | déjà en place (+ T1 C-140, T6 C-146) | `test_c060_c061_forgejo_restore.py` (marqueur `@pytest.mark.command("forgejo-restore-moteur")` posé en B0) |
| `console` | C-070, C-074 à C-079 | T4 | `test_c074_*`, `test_c075_*`, `test_c076_*`, `test_c077_*`, `test_c079_*` |
| `console-installer` | C-070 | T4 | `test_c070_install_and_verify_on_copy_and_invalid_options` |
| `console-verifier` | C-070 | T4 | `test_c070_install_and_verify_on_copy_and_invalid_options` |
| `gitops-lan-master` | C-095 | T3 | `test_c095_gitops_lan_master_and_day0_governance_master_switch_and_read`, `test_c095_peer_disappears_mid_operation_and_invalid_names_refused` |
| `day0-governance-master` | C-095, C-115 | T2, T3 | `test_c115_governance_follow_switch_align_and_master`, `test_c095_gitops_lan_master_and_day0_governance_master_switch_and_read` |
