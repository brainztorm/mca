# Recherche — État de `docs/architecture/` et vérification K3D vs `kiac`

Relevé effectué sur `main` (commit `e9fedbf9`). Aucun fichier de `docs/architecture/` n'a été modifié à ce stade.

## 1. Contrôle automatique existant

- `python3 code/tests/test_controleur_doc.py` : **OK** (`Ran 5 tests in 0.157s`).
- Les 23 routes HTTP de `docs/architecture/controller.md` (§2.4) et les 16 états de tâche (§2.6) correspondent exactement à `code/mca_controller.py` et `code/mca_core.py`.
- Contrainte stricte à préserver : `test_controleur_doc.py` recherche les titres exacts `## 2.4 Catalogue des routes` (avec la phrase `^(\d+) routes HTTP` et les lignes de tableau `| N | \`METHODE /chemin\` ...`) et `## 2.6 États d'une tâche` (avec les déclarations Mermaid `state "<etat>" as ...`).

## 2. Écarts factuels et problèmes de lisibilité par document

### 2.1 `docs/architecture/overview.md` (181 lignes, 2 schémas Mermaid)

**Écarts factuels :**
- Ligne 55 : annonce **47 entrées** (« 10 recettes rapides et 37 scénarios ») dans le menu Tests de la console. Dans le code (`code/mca/console/scenario.py`, vérifié par `code/tests/test_console_scenario.py`, ligne 846), le menu compte désormais **48 entrées** : 1 démonstration publique (`quick-start-mcs-public`), 10 recettes rapides et 37 scénarios.
- Lignes 61–64 (*Exploitation*) : omet `bin/switch_mca.sh` (bascule entre bancs MCS/LAN), `bin/pace_mca.sh` (tempo rapide), les sous-commandes `diagnose` et `fleet` de `bin/platform_mca.sh`, ainsi que les options `--governance-*` et `--lan-check` de `bin/mca-init-day0-kiac_mca.sh`.
- Ligne 130 (*Schéma d'ensemble du cluster*) : la flèche `MCACtrl -->|Commits de manifests| ArgoCD` est inexacte — le contrôleur écrit dans le dépôt `apps-gitops` sur Forgejo, et Argo CD synchronise depuis Forgejo (ce que le 2e schéma montre correctement aux lignes 178–179).
- Lignes 110–118 (*Schéma d'ensemble du cluster*) : place Forgejo, Woodpecker, Argo CD, SonarQube et `mca-controller` dans le nœud `Control Plane` (4 Go), alors que K3s ordonnance les charges lourdes sur le worker (16 Go, dont Renovate explicitement).
- Lignes 101–180 : aucun des deux schémas ne représente Renovate, `infra-gitops` / `platform-values` (gouvernance MCA GitOps), ni l'entrée LAN dédiée en lecture seule (`mca-lan`).
- Lignes 68–97 : plusieurs mentions datées de type journal (« mesuré le 15/10/2026 », « résolu le 14/10 », « Reproduit le 15/10/2026 »), alors que `PROJECT_RULES.md` §5 demande de décrire l'état présent sans historique.

**Lisibilité et lien schémas ↔ texte :**
- Les deux schémas sont rejetés tout en bas (lignes 99–181) après 98 lignes de tableaux et deux paragraphes très denses sur la console (lignes 55–59).
- Les deux schémas se recouvrent largement, n'ont aucune numérotation de circuit nominal ni légende explicative, et ne sont pas reliés aux sections du texte.

### 2.2 `docs/architecture/gitops.md` (188 lignes, 7 schémas Mermaid)

**Écarts factuels :**
- Ligne 23 : mentionne `MCA_LAN_COMPUTERS` sans préciser le parc de quatre Mac connus (`FastBookPro`, `MacStudio1`, `MacStudio2`, `MacStudio3` dans `config/mca.env`) ni la commande `bin/switch_mca.sh`.
- Lignes 134 et 168 : ne cite que `quick_start_gitops.toml` et `quick-start-gitops-lan`, en omettant les variantes rapides (`quick-start-gitops-rapide`, `quick-start-gitops-lan-rapide`) et administrateur (`quick-start-gitops-admin`, `quick-start-gitops-lan-admin`).
- Ligne 23 : l'architecture réseau à deux Mac (port `MCA_LAN_PORT` 30080, Gateway dédiée `mca-lan` en lecture seule sur `infra-gitops` et `quality-gate.yaml`, tunnel SSH `MCA_LAN_TUNNEL_PORT` 30090) n'a aucun schéma.

**Lisibilité et lien schémas ↔ texte :**
- Les deux `flowchart` (lignes 9–19 et 92–100) n'ont aucune numérotation ni légende reliée aux paragraphes denses situés en dessous (lignes 102–110 et 168–176).
- Les trois diagrammes de séquence ont `autonumber`, mais le texte ne renvoie pas aux étapes numérotées ni aux participants.

### 2.3 `docs/architecture/workers.md` (37 lignes, 1 schéma Mermaid)

**Écarts factuels :**
- Omission de la NetworkPolicy `ui-preview-egress` définie dans `code/gitops/infra-gitops/mca/governance/templates/networkpolicies.yaml` (lignes 43–52) : les workers de type `ui` (`mca.io/worker-kind: ui`) ont accès aux namespaces de préproduction (`mca.io/role: preview`, port 3000 TCP).
- Le schéma confond dans une seule boîte « autorisé » les destinations communes (`CoreDNS`, `mca-controller`, `oMLX`) et les destinations propres à un seul type de worker (`Internet HTTP/HTTPS 80/443 hors RFC 1918/CGNAT` pour `repair` uniquement ; `preview:3000` pour `ui` uniquement).
- Omission des `ResourceQuota` (`6 pods`, `6 CPU`, `12 Gi`) et `LimitRange` posés par `code/gitops/infra-gitops/mca/governance/templates/namespaces.yaml` (lignes 61–74).

**Lisibilité et lien schémas ↔ texte :**
- Pas de numérotation du circuit nominal d'un worker (vérification `netpol-gate` → récupération tâche/archive → inférence oMLX → accès spécifique `repair` ou `ui` → envoi du rapport au contrôleur) ni de légende reliée aux explications.

### 2.4 `docs/architecture/inventory.md` (153 lignes, 1 schéma Mermaid)

**Écarts factuels :**
- Ligne 94 : indique « les **24** suites `code/tests/test_*.sh` » ; `bin/check_all.sh` (lignes 62–93) en exécute **25** (toutes présentes dans `code/tests/`).
- Ligne 69 : décrit `config/projects.yaml` comme source de vérité du contrat sans rappeler qu'en service le contrat provient de `infra-gitops` (`mca/governance/files/projects.yaml`), écart également relevé dans MCA-382.
- Lignes 9–13 : le schéma texte en tête place `tests` avant `scan OSV`, alors que l'ordre réel du pipeline est `candidate-policy → security (OSV) → install → regression`.
- Composants absents du tableau : `code/mca/acceptance/demo-mcs-public/`, pilotes UI/MCS de recette (`mcs_public_driver.js`, `mcs_ui_driver.js`, `mcs_ui_proof.py`, `ui_quickstart.py`, `ui_candidate.py`, `ui_driver.js`, `ui_bench.sh`, `ui_governance.sh`), outils de tests (`carte_des_tests.py`, `relever_tests.py`, `console_venv.sh`) et les 11 scénarios TOML de `code/mca/console/scenarios/`.

**Lisibilité et lien schémas ↔ texte :**
- Le schéma Mermaid (lignes 24–53) est non numéroté et omet `bin/`, la console, `platform-values` et la boucle de gouvernance `infra-gitops → Argo CD`.
- Le tableau mélange toutes les familles de fichiers sans regroupement clair, et les lignes 105–153 forment un long bloc de prose interne peu structuré qui chevauche `gitops.md`.

### 2.5 `docs/architecture/controller.md` (1 181 lignes, 10 schémas Mermaid — document lu par le code)

**Écarts factuels :**
- Ligne 5 : renvoie à `docs/manuals/administrator/business-rules.md (R1 à R10)` alors que le manuel couvre désormais **R1 à R19**.
- Ligne 463 : affirme « Argo CD n'applique que ce dépôt » (en parlant d'`apps-gitops`), ce qui est faux depuis MCA GitOps (Argo CD applique aussi `infra-gitops`).
- Ligne 1078 (§2.10 RBAC) : indique « Posé par le Day-0 complet seulement » pour les droits dans `mca-system`, alors que le RBAC est désormais porté par le graphique de gouvernance (`code/gitops/infra-gitops/mca/governance/templates/rbac.yaml`) appliqué par Argo CD.
- §2.8 (*Boucle de réconciliation*, lignes 987–1014) : l'étape 3 conserve une mention « supprimé le 28/10/2026 » ; l'étape 4 omet `resume_ui_restart` (pourtant en tête de la boucle sur les tâches dans `reconcile_once`) et laisse `failure_retry` hors de la liste numérotée.
- §2.1 (*Variables d'environnement*) : omet plusieurs variables lues par `code/mca_controller.py` (`LOCK_REFRESH_BRANCH`, `LOCK_REFRESH_RETRY_SECONDS`, `OSV_API_URL`, `WOODPECKER_SIGNATURE_KEY_FILE`, URLs internes `FORGEJO_API` / `FORGEJO_GIT` / `FORGEJO_PUBLIC` / `WOODPECKER_API`, `SONAR_POLL_SECONDS`).
- Lignes 303–311, §2.13 et Annexe : instantanés datés du 28/10/2026 sur le cluster de test (« 56 archives, 856 Ko », « 16 tâches ») et liste d'écarts mêlant des points déjà corrigés (MCA-340) ou tranchés (MCA-332).

**Lisibilité et lien schémas ↔ texte :**
- Partie 1 (~350 lignes) sans aucun schéma.
- Schéma d'architecture §2.2 (lignes 412–461) : 19 flèches non numérotées qui se croisent sans distinguer circuit nominal PR, circuit réparation IA et surveillance/administration, ni légende explicative reliée aux sections §2.3 à §2.10.

---

## 3. Vérification détaillée de `docs/architecture/diagrams/mca-entry-network.drawio` (K3D vs `kiac`)

Le fichier XML compare deux architectures réseau d'entrée : **1. K3D (Port Forwarding Docker + Ingress)** et **2. `kiac` (MicroVM Apple + Gateway API)**. Il a été vérifié contre `legacy/mca-init-day0.sh` (ancienne mise en place K3D) et `bin/mca-init-day0-kiac_mca.sh` (mise en place `kiac` actuelle).

### 3.1 Volet K3D — est-ce toujours vrai si l'on repassait sur K3D ?

**Verdict : vrai sur le mécanisme fondamental, avec trois précisions mineures à corriger.**

Ce qui reste exact si l'on revenait sur K3D sous macOS :
- `/etc/hosts` sur le Mac pointe vers `127.0.0.1` (`forgejo.local`, etc.) ;
- Docker sur macOS ne rend pas les IP internes des conteneurs directement routables depuis l'hôte : K3D publie le port 80/443 sur `localhost` via `--port "80:80@loadbalancer"` (vérifié dans `legacy/mca-init-day0.sh`, lignes 75–84) ;
- le Traefik par défaut de K3s utilise des objets `Ingress` (`ingressClassName: traefik`) ;
- la ConfigMap `coredns-custom` (dans `kube-system`) résout `forgejo.local` en interne vers le `ClusterIP` de Traefik (`10.43.x.x`) pour les appels pod-à-pod (ex. OAuth2 de Woodpecker vers Forgejo).

Trois précisions à corriger dans le texte du schéma :
1. Le texte cite `mca-init-day0.sh` sans préciser qu'il s'agit du script historique archivé (`legacy/mca-init-day0.sh`).
2. Le trafic venant du proxy Docker `localhost:80` entre par le conteneur loadbalancer K3D (`k3d-<cluster>-serverlb`, `@loadbalancer`) qui relaie vers `k3d-server-0` / Traefik, et non directement dans `k3d-server-0`.
3. L'usage d'`Ingress` sous K3D est le choix historique du script `legacy/mca-init-day0.sh` (K3D permettrait aussi Gateway API en désactivant le Traefik par défaut, même si le port-forwarding `127.0.0.1` sur macOS reste nécessaire).

### 3.2 Volet `kiac` — est-ce le bon fonctionnement actuel de MCA ?

**Verdict : vrai sur le principe de base (`vmnet`, Gateway API, `coredns-custom`), mais quatre écarts avec le fonctionnement réel actuel.**

Ce qui est exact :
- `kiac create cluster --distro k3s --workers 1 --gateway` crée des microVM Apple (`apple/container`, réseau `vmnet` / `bridge100`, `192.168.64.0/24`) joignables directement par IP depuis le Mac, sans port-forwarding `127.0.0.1` ;
- le routage web utilise **Gateway API** (`Gateway` + `HTTPRoute`), les anciens `Ingress` sont désactivés ;
- `coredns-custom` dans `kube-system` renvoie bien le `ClusterIP` de Traefik (`10.43.y.y`) aux pods pour `forgejo.local`, `woodpecker.local`, `sonarqube.local`, `argocd.local` et les noms propres `forgejo.<plateforme>.mca` (`bin/mca-init-day0-kiac_mca.sh`, lignes 1240–1276).

Quatre écarts constatés par rapport au code actuel :
1. **Anciens noms de fichiers cités** : le texte cite `mca-init-day0-kiac.sh` et `woodpecker-httproute.yaml` ; le script actuel est `bin/mca-init-day0-kiac_mca.sh`.
2. **IP du LoadBalancer vs IP du nœud worker** : le schéma attribue l'IP au « Nœud Worker (`192.168.64.4`) » ; en réalité, `kiac` attribue une IP `LoadBalancer` (`TRAEFIK_LB_IP`, ex. `192.168.64.x`) au service `traefik` dans le namespace de la Gateway, IP qui peut changer au redémarrage des VM (d'où `bin/resume-and-update-kiac-ips.sh` et `--update-hosts`).
3. **Omission du DaemonSet `mca-node-hosts`** : CoreDNS ne sert que les **pods**. Pour que `containerd` / `kubelet` sur les nœuds puissent tirer les images OCI depuis `forgejo.local`, le Day-0 maintient le DaemonSet `mca-node-hosts` qui écrit `forgejo.local` dans le `/etc/hosts` de chaque nœud (`bin/mca-init-day0-kiac_mca.sh`, lignes 1517–1551).
4. **Omission du rôle réel de `/etc/hosts` et du mode 2 Mac LAN** : les scripts d'exploitation n'utilisent plus `/etc/hosts` (appels `curl --resolve` directs vers `TRAEFIK_LB_IP`, pour éviter le délai mDNS de macOS), `/etc/hosts` ne sert qu'au navigateur (et `crane`) de la plateforme principale (un peer géré utilise `.local/hosts`) ; de plus, entre deux Mac, une **seconde Gateway dédiée `mca-lan`** (NodePort `30080`, lecture seule sur `infra-gitops`) et un **tunnel SSH (`30090`)** complètent le schéma.
