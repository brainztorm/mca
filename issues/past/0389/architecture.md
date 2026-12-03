# Architecture cible de la version Go

Ce document décrit où s’exécute la version Go de MCA, qui l’appelle, quels composants écrivent et relisent chaque donnée durable et comment la version Go est construite et comparée en parallèle de la version Python/Bash actuelle. Il applique les décisions de `design.md` (questions 1 à 16 et 18) et intègre les constats convergents des deux revues indépendantes (`review-fable.md` et `review-gemini.md`).

**Règle impérative de périmètre (décision de l’utilisateur, 2026-11-22) : la version Python/Bash actuelle ne bouge absolument pas.** Aucun fichier existant Python, Bash, Ruby, manifeste, image ou test de référence n’est modifié, déplacé ni archivé dans `legacy/`. MCA-389 **ajoute uniquement** la version Go en parallèle (module Go sous `code/`, points d’entrée et images Go dédiés, banc de comparaison boîte noire). Tout retrait ou remplacement ultérieur de Python/Bash est hors périmètre d’MCA-389.

**Partie « Tests » de la console (règle absolue, décision 24) :** ce qui ne sert qu’à elle ne se convertit pas en Go (`tests-perimeter.md`) ; MCA-404 la reprend. Les lignes ci-dessous décrivent l’organisation d’ensemble ; scénarios, moteur, fil, banc GitOps, preuves d’interface, amorçage LAN, gouvernance UI et tempo n’y sont livrés par aucun lot d’MCA-389.

Les noms de paquets internes ci-dessous sont une proposition de rangement. Les noms publics et les formats consommés par les appelants sont des contrats, recensés dans `contracts.md`.

## Du poste de l’administrateur à la production

L’administrateur installe MCA une fois (sur Mac ou sur une machine Linux autonome `x86_64` sous Ubuntu 26.04.1 LTS avec `k3s`). La console et les commandes lui donnent ensuite accès à l’état de la plateforme. Les changements durables de gouvernance passent par le dépôt d’infrastructure que lit Argo CD. Les commandes de recette, le rechargement du contrôleur et la réinstallation servent aux bancs de développement.

```mermaid
flowchart LR
    Admin["Console ou commandes Go"] --> Host["Outils Go (darwin/arm64, linux/amd64)"]
    Host --> Cluster["Hébergement cluster (kiac sur Mac / k3s natif sur Linux)"]
    Host --> Infra["Dépôt infra GitOps"]
    Infra --> Argo["Argo CD"]
    Renovate["Renovate"] --> Forge["Forgejo"]
    Forge --> CI["Woodpecker"]
    CI -->|"configuration signée, résultats, preuves"| Controller["Contrôleur Go"]
    Controller -->|"require_approval, approbations"| CI
    Controller -->|"PR, statuts, paquets"| Forge
    Controller -->|"préproduction, promotion, retour arrière"| Apps["Dépôt apps GitOps"]
    Apps --> Argo
    Controller -->|"état durable"| PVC["PVC du contrôleur"]
    Controller -->|"créer et observer Jobs/CronJob/Argo"| K8s["API Kubernetes"]
    K8s --> Workers["Jobs workers Go + OpenHands éphémère (127.0.0.1)"]
    Workers -->|"API OpenAI (oMLX sur Mac / API externe sur Linux)"| LLM["Modèle IA"]
    Workers -->|"diff, captures, rapport"| Controller
```

Pour une PR, le contrôleur choisit le pipeline d’après le projet et l’événement. Le pipeline fournit les résultats de tests, de scan et de qualité ainsi que le digest de l’image. Le contrôleur crée la préproduction par Git, attend la révision Argo CD et vérifie les pods. Le contrat du projet détermine les contrôles d’interface. Une réparation retourne au contrôleur pour contrôle et publication. Après validation, le contrôleur fusionne et inscrit **le même digest** dans le dépôt applicatif. Si la production ne devient pas saine, il rétablit la version précédente et enregistre l’arrêt du projet. Un redémarrage peut survenir à tout jalon entre la fusion, le commit GitOps, l’attente de santé et le retour arrière.

## Un module Go ajouté en parallèle, plusieurs points d’entrée

La décision 2.1 place `go.mod` et `go.sum` dans `code/`, les points d’entrée dans `code/cmd/` et les paquets partagés dans `code/internal/`. Comme la version Python/Bash reste strictement intacte, les binaires Go compilés sont rangés hors des scripts existants (sous `.local/bin/mca-go/` ou `code/bin-go/` selon la cible de construction) et les images conteneur de la version Go portent un nom dédié (`local/mca-*-go`, sans écraser les images Python existantes `local/mca-*`). Un point d’entrée assemble seulement les dépendances dont son processus a besoin.

| Lieu et équivalent de référence | Organisation Go proposée (`code/cmd/` et `code/internal/`) | Ce qui traverse la frontière |
|---|---|---|
| Pod du contrôleur, serveur port 8000 et appels locaux `kubectl exec` (`C-124`) | `cmd/mca-controller` + `internal/controller` (HTTP et boucle `reconcile_once`/`reconcile_loop`), `internal/core` (règles et rendus), `internal/store` (`state.json`). Sous-commande locale dédiée (`local-call`, `local-env`, `local-secret-sha256`, `local-dns-probe`) pour remplacer les ~30 `kubectl exec … python3 -c` (`C-124`), et sous-commande `netpol-gate` (`C-069`). | `net/http` pour les 23 routes et les clients Forgejo, Woodpecker, SonarQube et OSV. Ed25519 standard (`crypto/ed25519`) pour la signature. `client-go` typé pour Jobs, CronJobs et pods, dynamique pour les Applications Argo CD. Git reste le binaire `git` dans l’image. |
| Commandes du cœur (`mca_core.py`) | `cmd/mca-core` partageant `internal/core`. Le lecteur de contrat du contrôleur utilise `go.yaml.in/yaml/v3` avec les conversions de PyYAML (`semantics.md`). | Projet JSON sur stdin pour `validate-policy` / `validate-contract`, liste d’erreurs et code de sortie. Contrat YAML et configuration d’images au démarrage. Pipelines et fichiers GitOps émis au format actuel. |
| Restauration Forgejo, préparation OSV Renovate, porte SonarQube PostSync | `cmd/mca-restore` (SQLite pur Go `modernc.org/sqlite`), `cmd/mca-osv-refresh` (`syscall.Exec` pour remplacer le processus par Renovate), `cmd/mca-sonar-gate`. Livrés dans des images Linux dédiées (`linux/amd64` et `linux/arm64`), sans emprunter l’image du contrôleur (`C-121`). | Volume de données Forgejo (`restore`), dossier OSV + verrou `flock` + `MCA-OSV-DB` (`osv-refresh`), API SonarQube + `gate.json` (`sonar-gate`). Les charts continuent de porter les paramètres. |
| Jobs de réparation et d’inspection UI | `cmd/mca-worker-repair`, `cmd/mca-worker-ui`, `cmd/mca-llm-preflight`, `cmd/mca-ui-test` + `internal/workers`. Décision 15.1 : le pilote Go lance `openhands-agent-server` en éphémère sur `127.0.0.1` dans le même Job isolé avec clé de session jetable. | API HTTP/WebSocket locale d’`openhands-agent-server` (moteur tiers Python). Navigateur et Playwright restent en JavaScript. API OpenAI compatible (oMLX sur Mac ; API externe configurée sur Linux, décision 14). Routes `/api/worker/*` vers le contrôleur (seul habilité à publier un correctif). |
| Poste, console interactive (`bin/console_mca.sh`) | `cmd/mca-console` + `internal/console` (scénarios, catalogue, moteur, événements, trois consommateurs : fil texte, JSON Lines, écran Bubble Tea v2 avec Bubbles, Lip Gloss et Glamour). | TOML (`BurntSushi/toml`) et manuels Markdown en entrée. Clavier, taille du terminal, PTY, commandes, fenêtres et signaux. Journaux, relevés numérotés et `historique.jsonl` en sortie. |
| Poste, installation, cache, Day-0, états et exploitation | `cmd/mca-platform` + `internal/platform` (setup, cache hors ligne, Day-0, `--verify`, gouvernance, états, `dump`/`restore`, `reset`/`teardown`, `pace`). Les dépendances propres à l’hôte sont isolées derrière une interface `HostBackend` (implémentation macOS `kiac`/oMLX et implémentation Linux `k3s`/API externe). | `git`, `helm`, `kubectl`, contexte sélectionné, dépôts, archives d’images (`linux/arm64` ou `linux/amd64`), empreintes et `MCA_ETAT_FICHIER`. Les scripts `bin/*.sh` existants restent intacts ; les entrées Go exposent les mêmes contrats d’arguments, sorties et codes. |
| Poste et machine partenaire (`bin/acceptance_mca.sh`) | `cmd/mca-acceptance` + `internal/acceptance` (banc GitOps, scénarios, clones, gouvernance UI, preuves, `gitops-lan` et bootstrap SSH exécutant le binaire Go de la cible distante). | Contrats et dépôts de démo, état JSON, transferts, verrous locaux/distants. Le pilote JS navigateur reste en JavaScript. |
| Poste de développement (`bin/check_all.sh` et outils internes) | `cmd/mca-tools` (diagnostic, parc, `lan-macs`, `governance-diff`, `check-project-rules`, contrôle doc contrôleur) et `cmd/mca-check` (banc de tests Go + suite de comparaison Python/Go). Distincts des binaires d’exploitation. | Liste de tests, sélection ciblée basée sur les paquets Go touchés, preuves et rapport. Scénarios boîte noire exécutables sans modification contre Python/Bash ou contre Go. |

Le code des règles métier (`internal/core`) et du contrôleur (`internal/controller`) s’appuie sur de vrais types Go du domaine (`struct` typées et types nommés d’états tels que `TaskState`, `PromotionState`, décision utilisateur du 2026-11-27) plutôt que sur des dictionnaires dynamiques imitant Python (`*pyjson.Dict`/`pyval`) : la parité attendue est strictement fonctionnelle et sur les frontières externes, la sérialisation JSON exacte et la préservation des clés inconnues de `state.json` étant confinées à la couche de persistance (`internal/store`). La qualité et la sûreté Go sont vérifiées par `go vet ./...`, `go test -race ./...` et `golangci-lint` (`errcheck`, `errorlint`, `bodyclose`, `exhaustive`). Les dépendances réellement partagées entre programmes sont le contrat de projet, les rendus GitOps, l’identité de la plateforme et les formats de relevé.

**Lecteurs YAML du dépôt (`research.md` §6, `semantics.md` §2) :** outre PyYAML 6.0.1 (contrôleur) et Ruby Psych 3.1.0 (Day-0 et édition par plage ligne/colonne dans `ui_timeout.rb`), le dépôt contient **quatre lecteurs par lignes / regex** plus stricts ou ciblés (`console/lancement.py`, `acceptance/gitops_images.py`, `tools/governance_diff.py`, `tools/check_project_rules.py`) et un `grep` (`offline_images`). Même avec une bibliothèque YAML commune en Go, chaque point d’entrée doit respecter les règles exactes du lecteur de référence qu’il reproduit et ne jamais remplacer silencieusement un lecteur strict par un décodeur permissif sans test de rejet équivalent.

## Écritures, lecteurs, reprise et concurrence

Chaque donnée durable et chaque effet externe a des écrivains et lecteurs nommés. Les conflits d’écriture et points de reprise sont explicités pour permettre les tests de comparaison et la compatibilité bidirectionnelle Python ↔ Go.

| Donnée ou effet externe | Écrivain(s) MCA | Lecteur(s) MCA et tiers | Point difficile à préserver |
|---|---|---|---|
| `state.json`, `bundles/`, `ui-artifacts/` (PVC contrôleur) | Contrôleur seul | Contrôleur (routes HTTP, boucle) ; commandes poste via HTTP ou `kubectl exec` (`C-124`) | Sauvegarde atomique (fichier temporaire même dossier, `fsync`, `rename`), verrou global ; réservations en mémoire perdues au redémarrage, tâches/compteurs/jalons persistés (`merge_accepted`, `promotion`, `promotion_retry`, `failure_retry`, `ui_repair_waiver`). Encodage JSON fixé dans `semantics.md` §1. |
| Dépôt `apps-gitops` (Forgejo) | Day-0 (initialisation), contrôleur (préproductions, promotions, rollbacks) | Argo CD, contrôleur, `restore.sh`, Day-0 `--verify` | Conservation des champs inconnus dans `kustomization.yaml`, parenté des commits, absence de double commit sur reprise après push, échec réseau après écriture. |
| Dépôt `infra-gitops` (Forgejo) | Day-0, recette gouvernance (`C-100`), administrateur (**jamais** le contrôleur) | Argo CD, Day-0, `governance_diff`, `gitops_images`, `ui_timeout` | Édition chirurgicale par plage dans `C-100` (conservation à l’octet des commentaires et autres lignes), détection de conflit concurrent. |
| Dépôts applicatifs, PR, statuts, étiquettes, paquets preuves (Forgejo) | Contrôleur (`fix(mca)`, fusion FF, statuts, étiquettes, preuves), Day-0 (`--add-project`), Renovate (PR), recette (PR démo) | Contrôleur, Woodpecker, recette, développeurs | Relecture SHA-256 et taille après upload de preuve (`C-027`, aucune écriture `state.json` sur 502), fermeture `obsolete` sans fusion si `before_main == sha`, suppression de branche limitée à `renovate/*`. |
| Réglages et approbations Woodpecker (`require_approval`) | Contrôleur (`demo-hold`, `platform-pause`), Day-0 (init) | Contrôleur, Woodpecker | Annulation d’une pose partielle si un appel échoue (`C-040`). *Risque connu (`risks.md`)* : le Python actuel modifie Woodpecker avant d’écrire `approbation_avant` dans `state.json`. |
| Objets Kubernetes (Jobs workers, CronJob Renovate, annotations `Application` Argo CD, ConfigMaps `mca-projects`, `coredns-custom`, `mca-recette-*`) | Contrôleur (Jobs, annotations Argo), Day-0 (`mca-projects`, CronJob), recette/pace (`coredns-custom`, `mca-recette-*`) | Contrôleur, Kubernetes, Argo CD, Day-0 `--verify`, `diagnostic_helper` | Unicité d’un Job par tentative, `netpol-gate` 90 s échec fermé (`C-069`), lecture des journaux de pods Renovate (`C-056`). |
| SonarQube (projets et porte de qualité) | Contrôleur (création/nettoyage projets), Job PostSync `sonar-gate` (porte et conditions) | Contrôleur (`quality-gate`), Woodpecker (scanner), Day-0 `--verify` | Aucune écriture POST quand la porte est déjà conforme (`C-064`). |
| Services autonomes sur disque (SQLite + dépôts Forgejo, base OSV + lien courant) | `forgejo_restore` / `mca-restore`, `osv_db_refresh` / `mca-osv-refresh` | Forgejo, Renovate, contrôleur (ligne `MCA-OSV-DB` dans les logs) | Restauration atomique avec `annuler`/`finaliser` et SQLite pur Go (`modernc.org/sqlite`) ; verrou `flock` inter-processus et `exec` (`syscall.Exec`) pour OSV (`C-062`, `C-063`). |
| Fichiers du poste (`MCA_ETAT_FICHIER`, `config/projects.yaml`, cache `.local/offline-images/`, sessions console, verrous banc GitOps, `/etc/hosts`) | `platform_mca.sh` / `mca-platform` seul pour `MCA_ETAT_FICHIER` ; `acceptance` pour blocs `# --- recette:NOM ---` et verrous ; `console` pour sessions ; `offline_images` pour cache | `console/plateforme.py`, `platform_fleet`, `diagnostic_helper`, Day-0, `bench_check` | Isolation absolue des tests (`MCA_ETAT_FICHIER` redirigé, jamais `.local/state/mca-etat.json`), propriété du clone, PID recyclé non propriétaire. |

Le produit continue de consommer YAML, JSON, TOML, SQL, modèles Helm et manifestes Kubernetes. En particulier, les fichiers de déploiement produits par `core.to_yaml` sont du JSON indenté (2 espaces, `ensure_ascii=False`, ordre d’insertion) accepté comme YAML, tandis que `Store.save` écrit du JSON indenté d’un espace, clés triées, `ensure_ascii=True`, sans saut de ligne final. Ces règles d’encodage sont fixées dans `semantics.md` §1.

## Linux autonome et fabrication hors ligne

### Matrice de compilation et fabrication hors ligne (`C-142`)

- **Cibles de compilation Go (`CGO_ENABLED=0`) :**
  - `darwin/arm64` : binaires poste sur Mac Apple Silicon ;
  - `linux/arm64` : binaires des images conteneur pour le cluster sur Mac Apple Silicon ;
  - `linux/amd64` : binaires poste **et** binaires des images conteneur pour la machine cible Linux (modèle : `miniserver`, Intel Core i7-8700B 6 cœurs / 12 threads, `x86_64`, Ubuntu 26.04.1 LTS, 61 Gio RAM, 93 Gio disque libre — relevé `research.md` §12).
- **Hors réseau :** `code/go.mod` et `code/go.sum` épinglent toutes les dépendances ; une commande de préparation alimente le cache `GOMODCACHE` sous `.local/go-cache/` (en plus des archives d’images OCI et de la chaîne Go elle-même). La fabrication tourne ensuite avec `CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off`. Les empreintes `src-<hash>` (`SRC`/`SRCFILE`) des images Go calculent le condensat sur les sources Go + `go.mod`/`go.sum` + Dockerfile Go dédié, sans toucher aux empreintes des images Python existantes.

### Plateforme Linux autonome (`C-143`, décisions 12 à 15 et 26)

**Preuve (décision 26).** Le parcours se joue dans des conteneurs Apple `container` du Mac ; aucun essai sur `miniserver`. Ce qui ne s’y joue pas reste non prouvé et se dit comme tel (`migration-plan.md` §3).

**Règle impérative (décision de l’utilisateur, 2026-11-22) : la version Python/Bash actuelle ne bouge absolument pas.** Aucun fichier existant Python, Bash, Ruby, manifeste ou image de référence n’est modifié, déplacé ni archivé dans `legacy/` dans le cadre d’MCA-389. La version Go est uniquement **ajoutée en parallèle** (module Go sous `code/`, points d’entrée et images Go dédiés, banc de comparaison). Le retrait ou remplacement ultérieur de la version Python/Bash est **hors périmètre** d’MCA-389. Les états de couverture de `contracts.md` décrivent les tests repérés aujourd’hui ; la parité et la couverture de branches seront établies par les tests de contrat.
- **Système cible (décision 12) :** Ubuntu 26.04.1 LTS `x86_64`, sans Mac ni cluster préalable.
- **Hébergement du cluster (décision 13.1) :** `k3s` natif installé directement en service `systemd`, sans Docker. Fournit `containerd`, CoreDNS, Traefik, ServiceLB et `local-path-provisioner`. Les images `linux/amd64` hors ligne sont importées via `/var/lib/rancher/k3s/agent/images/` ou `k3s ctr images import`. Arrêter et redémarrer la plateforme conserve l’intégralité des données sur disque. Les opérations privilégiées (`sudo`, `/etc/hosts`, installation `systemd`) sont présentées à l’administrateur lorsque `sudo` demande un mot de passe (cas vérifié sur `miniserver`).
- **Modèle d’IA (décision 14) :** **aucun moteur IA interne ni GPU requis sur Linux**. Les workers Go interrogent une **API externe compatible OpenAI** configurée par l’administrateur (`LLM_BASE_URL`, `LLM_CODE_MODEL`, `LLM_UI_MODEL` et clé API stockée en Secret Kubernetes). La `NetworkPolicy` des pods workers sur Linux autorise uniquement la sortie vers l’API externe configurée (et la résolution DNS si nom d’hôte) tout en conservant le blocage fermé de l’API Kubernetes (`netpol-gate`, `C-069`).
- **Workers IA et OpenHands (décisions 8.2 et 15.1) :** le pilote Go exécute `openhands-agent-server` en **éphémère sur `127.0.0.1`** dans le même pod de Job isolé (clé de session jetable `OH_SESSION_API_KEYS_0`), communique via REST/WebSocket, récupère le diff ou le rapport et les captures, puis le Job disparaît. Zéro mémoire consommée au repos, isolation identique entre projets.

## Coexistence et comparaison Python ↔ Go

Pour chaque composant, la version Python/Bash intacte reste la référence vivante. Le même scénario boîte noire s’exécute sur **deux copies indépendantes** du même état initial, avec les mêmes arguments, fichiers, réponses simulées, horloge et événements :

- observer `stdout` et `stderr` séparément, codes de retour, fichiers créés/modifiés/retirés, requêtes sortantes (y compris celles qui doivent rester absentes) et ordre causal ;
- appliquer les trois niveaux de comparaison fixés dans `semantics.md` (octets exacts pour fichiers Git et sorties machine, valeur JSON analysée là où l’ordre des clés dépend de l’histoire du processus, contenu logique pour SQLite).

**Exemple de reprise croisée bidirectionnelle (Python → Go et Go → Python) à la frontière GitOps :** partir d’une production au digest A, lancer la fusion puis la promotion du candidat B et interrompre le processus à **chacun des cinq jalons persistés** dans `state.json` :

1. `merged_shas[sha]` enregistré avant `POST /merge` ;
2. `merge_accepted` enregistré après `POST /merge` et avant `record_merge` (vérifier le contournement de `auto_merge: false` et `demo_hold("fusion")`) ;
3. `promotion.state = "committing"` avec `previous_digest` après push Git et avant passage en `"waiting"` (vérifier l’absence de double commit, la conservation de `previous_digest` et la retenue si `platform_paused`) ;
4. `promotion.state = "waiting"` avant santé Argo/pods/HTTP (vérifier que la reprise continue même en Pause) ;
5. `promotion.state = "rolling-back"` avec `halted[proj]` déjà posé avant le commit de rollback (vérifier le contournement de `halted` jusqu’à la fin du rollback) et `promotion_retry` programmé sur erreur technique.

À chaque jalon, redémarrer la copie avec **l’autre implémentation** (Python → Go et Go → Python), comparer tous les appels sortants et l’état final, et répéter l’exercice pour un Job de worker ou un pipeline lancé par l’autre version.

**Rappel de périmètre :** les exécutables Go, leurs images et leur banc de comparaison vivent intégralement en parallèle de l’existant Python/Bash, qui n’est jamais modifié ni déplacé dans `legacy/` dans le cadre d’MCA-389. Les états de couverture de `contracts.md` décrivent les tests repérés aujourd’hui ; la parité et la couverture de branches (≥ 90 % sur les modules critiques) seront établies par la suite de tests de contrat.

## Deux versions interchangeables sur une même plateforme (décision 18)

**Ce que voit l’utilisateur.** Il ouvre la console de son choix, Go ou Python, et joue un processus entier : une installation, une mise en Production, une sauvegarde… Un test se joue seulement avec la console Python (décision 24). Au processus suivant, il peut changer de console sans aucun geste, dans les deux sens, autant de fois qu’il veut, sans perte de données. Un processus commencé avec une version se termine avec elle.

**Ce qui tourne où.** La version Python ne change pas ; ses contrôles refusent une plateforme qui fait tourner autre chose que ses images (`design.md`, question 18). D’où la répartition suivante, tant que la version Python est dans le dossier :

| Moment | Sur le Mac | Dans la plateforme |
|---|---|---|
| Entre deux processus | rien ne tourne | ce que déclare le dépôt d’infra : les images de la version Python |
| Processus lancé de la console Python | console et commandes Python et Bash | contrôleur et agents Python |
| Processus lancé de la console Go | console et commandes Go | contrôleur et agents Python |
| Après la suppression du Python et du Bash (une fois les tests portés, MCA-404) | console et commandes Go | une PR d’alignement déclare les images Go ; données gardées |

```mermaid
stateDiagram-v2
    [*] --> Coexistence
    state Coexistence {
        Repos --> ProcessusPython : console Python
        Repos --> ProcessusGo : console Go
        ProcessusPython --> Repos : fin du processus
        ProcessusGo --> Repos : fin du processus
    }
    Coexistence --> GoSeul : suppression du Python et du Bash, puis PR d’alignement
    GoSeul --> GoSeul : processus Go
```

Dans l’état « Repos », le dépôt d’infra déclare les images de la version Python ; dans « GoSeul », celles de la version Go.

**Règles de construction qui en découlent.**

- **Pilotage du contrôleur en service.** Une commande Go obtient le même résultat que le contrôleur en service soit l’image Python ou l’image Go : elle passe par un canal commun aux deux images (HTTP vers le Service par l’API Kubernetes, ou programmes présents dans les deux images), jamais par un fragment Python écrit dans le code Go, ni par une sous-commande que seule l’image Go connaîtrait. Un argument inconnu de `mca-controller` ne démarre jamais un second serveur.
- **Images déclarées selon le dossier.** À l’installation et à l’alignement, la version Go déclare les images de la version présente dans le dossier : celles de Python tant que leurs sources y sont, les siennes ensuite. Aucun réglage ne choisit ; la présence des fichiers suffit.
- **Mêmes noms, mêmes formats.** Fichiers du Mac (`MCA_ETAT_FICHIER`, reçu d’installation, états MCA GitOps et LAN, cache d’images), objets du cluster (ConfigMaps d’état, de tempo, de retenue et de pannes, dérogations), dépôts et `state.json` : la version Go lit et écrit les noms et formats de la référence (C-118, C-141, C-145).
- **Noms des commandes (décision 1.2).** Chaque script de `bin/` a une entrée Go du même nom, qui accepte les mêmes options, sous `.local/bin/mca-go/<os>-<arch>/bin/` pendant la coexistence ; la console Go lance ces entrées, jamais un script Bash. Le jour de la suppression, `bin/` désigne ces entrées : manuels, procédures et habitudes restent valables.
- **Second Mac.** Le choix du master lancé de la console Go emploie la version Go sur les Mac engagés ; le partenaire reçoit les binaires Go de son clone (décision 1.2). Les démonstrations LAN restent à la console Python.
- **Test Python en cours.** Un processus Go lit l’état du test, l’affiche et refuse ce que le Python refuse ; la Pause et Démarrer rendent les délais normaux. Le Day-0 refuse de redéployer le contrôleur ; l’arrêt remet les tests à zéro avant d’éteindre, comme la version Python (décision 27.1).
