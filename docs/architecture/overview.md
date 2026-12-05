# Architecture MCA — vue d'ensemble

> **Navigation** : [Vue fonctionnelle (sans jargon)](tech-choices/functional-overview.md) · [Glossaire](../manuals/glossary.md) · [Contrôleur](controller.md) · [Workers IA](workers.md) · [Choix technologiques](tech-choices/README.md)

Ce document présente les composants techniques de la plateforme mono-machine **MCA** (100 % Go), son réseau sous `kiac`, la chaîne de validation d'une Pull Request, la sécurité, les limites connues et les décisions techniques structurantes.

> **En bref — Comment la plateforme est-elle organisée ?**
> MCA assemble des briques open source éprouvées (**Forgejo** pour le code et le registre d'images, **Woodpecker** pour exécuter les étapes CI, **Renovate** pour proposer les mises à jour, **Argo CD** pour déployer, **oMLX** pour l'IA locale) autour d'un seul décideur déterministe : **`mca-controller`**. Les autres outils exécutent ; seul le contrôleur juge, fusionne et promeut. Les termes techniques de cette page sont définis dans [`docs/manuals/glossary.md`](../manuals/glossary.md).

---

## 1. Vue d'ensemble : composants et circuit nominal d'une PR

```mermaid
flowchart LR
    DEV["Développeur / Renovate"] -->|"1. Ouvre PR"| FJ["Forgejo<br/>(forgejo.mca.local)"]
    FJ -->|"2. Webhook"| WP["Woodpecker CI<br/>(woodpecker.mca.local)"]
    WP -->|"3. Extension signée Ed25519"| CTRL["mca-controller (Go)<br/>(mca-system:8000)"]
    WP -->|"4. Pipeline mca-ci-step"| CI["Étapes CI<br/>OSV, tests, Sonar, Kaniko"]
    CI -->|"5. Portes & verdicts"| CTRL
    CI -->|"6. Image par digest"| FJ
    CTRL -->|"7. Échec réparable ?"| WK["mca-worker-repair<br/>(mca-workers)"]
    WK -->|"8. Inférence"| OMLX["oMLX local<br/>(192.168.64.1:8000)"]
    WK -->|"9. Patch unifié"| CTRL
    CTRL -->|"10. Commit previews/ puis production/"| APPS["apps-gitops"]
    APPS -->|"11. Sync GitOps"| ARGO["Argo CD<br/>(argocd.mca.local)"]
    ARGO -->|"12. Déploie même digest"| PROD["Préproduction puis Production"]
```

---

## 2. Réseau local sous `kiac` (`apple/container`)

Sous `kiac` (`apple/container`), les micro-VM Kubernetes obtiennent des adresses réelles sur le réseau virtuel `vmnet` (`bridge100`, `192.168.64.0/24`). Le trafic web passe par la passerelle Traefik (standard **Gateway API** : objets `Gateway` et `HTTPRoute` qui routent chaque nom de domaine vers son service) et la résolution interne des noms est assurée par **CoreDNS** (le DNS interne du cluster, renvoyant l'adresse interne `ClusterIP` des services).

```mermaid
flowchart LR
    subgraph Mac["Mac Apple Silicon"]
        NAV["Navigateur / crane<br/>+ /etc/hosts (*.mca.local)"]
        CLI["mca-platform / mca-console<br/>(appels directs Gateway)"]
    end

    subgraph Cluster["Cluster kiac : mca-cluster (vmnet 192.168.64.0/24)"]
        GW["Traefik Gateway API (kiac)<br/>IP LoadBalancer"]
        DNS["CoreDNS (coredns-custom)<br/>+ DaemonSet mca-node-hosts"]
        SVCS["Services web (HTTPRoute)<br/>forgejo.mca.local, woodpecker.mca.local,<br/>sonarqube.mca.local, argocd.mca.local"]
    end

    NAV -->|"1. Résout *.mca.local via /etc/hosts"| GW
    CLI -->|"2. Appels directs"| GW
    GW -->|"3. Routage HTTPRoute"| SVCS
    SVCS -->|"4. Appels internes pods (OAuth2, Git)"| DNS
    DNS -->|"5. Renvoie ClusterIP Traefik / nœuds"| SVCS
```

1. **Navigateur / `crane` → `/etc/hosts` → Traefik Gateway** : `/etc/hosts` pointe les quatre noms (`forgejo.mca.local`, `woodpecker.mca.local`, `sonarqube.mca.local`, `argocd.mca.local`) vers l'IP LoadBalancer courante ; au redémarrage des VM, `mca-platform hosts --update-hosts` actualise cette adresse.
2. **Passerelle Gateway API** : `kiac` utilise `Gateway` + `HTTPRoute` (sans anciens `Ingress`).
3. **Résolution interne** : `coredns-custom` sert les pods internes ; `mca-node-hosts` maintient `forgejo.mca.local` dans le `/etc/hosts` des nœuds pour `containerd` et `kubelet`.
4. Comparatif historique K3D vs `kiac` : [`options/k3d-vs-kiac-entry-network.drawio`](options/k3d-vs-kiac-entry-network.drawio).

---

## 3. Composants

| Composant | Rôle | Emplacement / Référence |
|---|---|---|
| **`mca-controller`** (Go) | Seule autorité de décision : extension Woodpecker signée **Ed25519** (preuve cryptographique de provenance), politique de diff, verdicts OSV/Sonar, préproductions, fusion **fast-forward** (sans commit de fusion masqué), promotion, retour arrière, dette de sécurité, réconciliation (60 s). | Namespace `mca-system`, PVC `mca-state-pvc` (`state.json`) ; [`controller.md`](controller.md) |
| **Forgejo** | Dépôts Git applicatifs, PR, dépôts GitOps (`infra-gitops`, `apps-gitops`), registre d'images **OCI** et registre de paquets de preuves. | `http://forgejo.mca.local`, namespace `forgejo` |
| **Woodpecker CI** + `mca-ci-step` | Exécute le pipeline central Go dicté par le contrôleur (tout `.woodpecker*` de la PR est ignoré). | `http://woodpecker.mca.local`, namespaces `woodpecker` (serveur) et `mca-ci` (unique agent `woodpecker-mca-agent`, sans agent générique) |
| **Argo CD** | Applique `apps-gitops` (préproductions et production) et `infra-gitops` (`mca/services` : namespaces, NetworkPolicies, RBAC, contrôleur, Renovate, Woodpecker, SonarQube). | `http://argocd.mca.local`, namespace `argocd` (sans Dex ni contrôleur de notifications, inutilisés par MCA) |
| **SonarQube Community** | Analyse statique actuelle (projet éphémère par PR, porte qualité `MCA` : 0 bug, 0 vulnérabilité, appliquée par `mca-sonar-gate`). Remplacement à l'étude : [`tech-choices/README.md`](tech-choices/README.md). | `http://sonarqube.mca.local`, namespace `sonarqube` |
| **Renovate** (CronJob 15 min + `mca-osv-refresh`) | Ouvre les PR de mise à jour et de sécurité OSV depuis la base OSV gardée localement ; ne fusionne jamais. | Namespace `mca-system`, sur `worker-1` |
| **Workers IA** (`mca-worker-repair`, `mca-worker-ui`) | Jobs éphémères isolés sans jeton Kubernetes (OpenHands + oMLX ; Playwright + MCP pour les projets avec bloc `ui`). | Namespace `mca-workers` ; [`workers.md`](workers.md) |
| **oMLX** | Serveur LLM local sur le Mac hôte (`Qwen3.5-9B-MLX-4bit` par défaut). | `192.168.64.1:8000` (passerelle `bridge100`) |
| **Contrat de projet** | Commandes, chemins permis/interdits, politique, Sonar, bloc `ui` optionnel. Initialisé depuis `config/projects.yaml`, appliqué via `mca/services/files/projects.yaml` dans `infra-gitops`. | ConfigMap `mca-projects` |

---

## 4. Chaîne de validation d'une PR (pipeline central `mca-ci-step`)

1. `candidate-policy` — contrôle d'admission du diff (chemins permis, pas de rétrogradation ni de scripts modifiés).
2. `security` + `security-gate` — scan OSV du fichier de verrouillage (*lockfile*) et verdict du contrôleur, **avant l'installation**.
3. `install` — installation des dépendances sans scripts (`npm ci --ignore-scripts`).
4. `regression` — exécution des tests unitaires.
5. `sonar-scan` + `quality-gate` — analyse statique et verdict (si activé au contrat).
6. `build-image` — construction d'image conteneur sans démon privilégié (**Kaniko**) et publication par **digest** (empreinte cryptographique `sha256:`) dans le registre Forgejo.
7. `preview-request` + `preview-ready` — déploiement en préproduction éphémère (`apps-gitops` → Argo CD) et vérification du digest.
8. *(Optionnel, bloc `ui`)* `playwright-fixed` + `ui-agent-request` — tests navigateur et inspection visuelle IA.
9. `publish-evidence` — archivage des preuves dans le registre de paquets Forgejo.
10. `candidate-result` — décision finale du contrôleur (validation, fusion fast-forward, promotion production, ou lancement d'un worker IA sur échec réparable).

---

## 5. Sécurité et isolation

Détail complet dans [`workers.md`](workers.md) et [`controller.md`](controller.md) §2.10 :

- **Workers IA (`mca-workers`)** : aucun jeton Kubernetes, profil **Pod Security `restricted`** (conteneur non-root, système de fichiers en lecture seule, privilèges retirés), pare-feu réseau **`default-deny`** (tout trafic bloqué par défaut) + garde de démarrage `mca-netpol-gate`, sorties strictes par profil.
- **Pipeline central (`mca-ci`)** : jeton SonarQube limité à l'étape de scan ; les étapes exécutant le code de la PR ne reçoivent pas `MCA_API_TOKEN`.
- **Contrôle déterministe des diffs IA** : aucun test neutralisé, aucune dépendance ajoutée ni rétrogradée, chemins bornés, aucun secret.
- **Autorité unique** : seul `mca-controller` peut fusionner sur `main` et écrire dans `apps-gitops`.
- **Secrets** : hors dépôt (`.local/secrets/mca.secrets.env`, ignoré par Git).

---

## 6. Console interactive (`mca-console`) et base OSV gardée

- **Console TUI Go (`mca-console`)** : interface en mode texte (*Terminal User Interface*, binaire Go natif sans dépendance Python/venv), lit le catalogue `code/internal/console/commands.toml` vérifié 1:1 contre `docs/manuals/commands/all-commands.md`, affiche l'état plateforme (`Pause`, `Production`, `Arrêtée`), exécute le diagnostic et les commandes avec confirmation explicite, et consulte `issues/` en lecture seule.
- **Base OSV gardée (`mca-osv-refresh`)** : conserve localement la base de vulnérabilités OSV pour Renovate afin qu'une coupure de `github.com` ne ferme pas les PR de sécurité en cours (alerte au-delà de `OSV_DB_ALERT_HOURS`, 12 h).

---

## 7. Exploitation

Référence exhaustive : [`docs/manuals/commands/all-commands.md`](../manuals/commands/all-commands.md).

- **Fabrication Go** : `go -C code run ./cmd/mca-build` (`-images-only`, `-verify`).
- **Installation et désinstallation** : `mca-platform setup` (`--check`), `mca-platform teardown` (`--check`, `--purge-images`).
- **Cache OCI et Day-0** : `mca-platform offline-images` (`--check`, `--only controller`), `mca-platform day0` (`--finalize`, `--verify`, `--reconcile-projects`, `--add-project`, `--remove-project`, `--resume-project`, `--reload-controller`, `--renovate-preflight`, `--trim-nodes`, `--destroy`), `mca-platform hosts --update-hosts`.
- **Cycle de vie et projets** : `mca-platform platform status|diagnose|pause|production|start|stop|stop-and-reset|force-stop`, `mca-platform projects status|remove-declared|test-pr`.
- **Sauvegarde et restauration Forgejo** : `mca-platform dump`, `mca-platform restore` ([`backup-restore.md`](../manuals/administrator/backup-restore.md)).
- **Garde-fou dépôt** : `mca-check --all` ([`docs/testing/strategy.md`](../testing/strategy.md)).

---

## 8. Limites connues et décisions techniques

- **Disques creux des VM `kiac`** : l'espace libéré n'est rendu au Mac qu'après `mca-platform day0 --trim-nodes`.
- **OSV progressif strict** : une PR qui retire des failles mais en ajoute une nouvelle est escaladée.
- **Restauration Forgejo** : prévue pour une sauvegarde de la même installation ; l'état du contrôleur, Woodpecker et SonarQube n'est pas sauvegardé.
- **Qualité de l'IA locale** : dépend du modèle oMLX ; au plafond de 3 tentatives, escalade (ou déploiement dégradé sur Sonar/UI pour une PR de sécurité).
- **SonarQube Community** : un projet éphémère par PR, nettoyé automatiquement par le contrôleur.
- **Événement PR perdu par Woodpecker (SQLite)** : rattrapé automatiquement par le contrôleur après `PIPELINE_MISSING_SECONDS` (180 s).
- **Autorisation macOS « Réseau local »** : un message `no route to host` côté terminal vient de l'autorisation macOS du terminal (voir `docs/manuals/administrator/verification.md`).

| Sujet | Décision en vigueur | Raison |
|---|---|---|
| Langage unique | 100 % Go dans `code/`, zéro `.py`/`.sh`/`.rb` suivi (`check-project-rules`) | Simplicité, typage fort, compilation croisée hors ligne, maintenance unifiée |
| Couverture sécurité | OSV + SonarQube (`MCA`) + détection secrets + scan prod périodique (6 h) | Rattraper les failles publiées après déploiement |
| Cache OCI | `mca-platform offline-images` dans `.local/offline-images/` (jamais versionné) | Dépôt léger et reproductibilité hors ligne |
| Secrets | Strictement hors dépôt (`.local/secrets/`), contrôlés par `check-project-rules` | Zéro fuite de jeton ou mot de passe |
