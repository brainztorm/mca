# Sécurité et isolation des workers IA

> **Navigation** : [Vue fonctionnelle](tech-choices/functional-overview.md) · [Architecture](overview.md) · [Contrôleur](controller.md) · [Glossaire](../manuals/glossary.md)

Ce document décrit le cloisonnement des pods éphémères (`mca-workers`) qui exécutent du code généré ou analysé par l'IA, et le circuit exact de leurs appels réseau.

### Où se situent les workers IA dans la chaîne MCA ?

```mermaid
flowchart LR
    PR["Pull Request<br/>Renovate · Dev"] --> CI["Contrôles CI<br/>Sécurité · Tests · Qualité"]
    CI -->|"Échec réparable"| WK["▶ Workers IA isolés ◀<br/>(ce document)"]
    WK -->|"Patch vérifié"| CTRL["Contrôleur<br/>Relecture stricte"]
    CTRL -->|"Rejoue tout"| CI
    CI -->|"Vert"| PROD["Préprod → Prod"]
    style WK fill:#1d4ed8,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
```

> **En bref — Pourquoi enfermer les workers IA dans un bac à sable jetable ?**
> Un worker IA exécute du code non encore validé et suit les propositions d'un modèle de langage (LLM), qui peut se tromper ou être piégé par une dépendance malveillante. MCA applique donc **trois barrières indépendantes** :
> 1. **Aucun droit d'administration** : le worker ne possède ni jeton Kubernetes, ni accès Git (il reçoit une archive du code et renvoie un simple diff que le contrôleur relit ligne par ligne).
> 2. **Conteneur durci et jetable** : exécuté sans droit administrateur (`non-root`), système de fichiers en lecture seule, supprimé dès la fin de sa tâche.
> 3. **Pare-feu réseau strict** : tout trafic est bloqué par défaut (`default-deny`) ; seules les destinations indispensables au profil (`repair` ou `ui`) sont ouvertes, et un contrôle de démarrage vérifie ce blocage avant même que l'agent ne se lance.

---

## 1. Cloisonnement et circuit d'exécution d'un worker IA

Le contrôleur Go (`mca-controller`) lance deux types de Jobs éphémères dans le namespace `mca-workers`, distingués par l'étiquette `mca.io/worker-kind` :
- **`repair`** (`mca-worker-repair`, OpenHands + oMLX) : corrige un test cassé ou un défaut de qualité ;
- **`ui`** (`mca-worker-ui`, Playwright via le protocole **MCP** — *Model Context Protocol* — + oMLX) : inspecte les parcours visuels sur une préproduction (projets dotés d'un bloc `ui`).

```mermaid
flowchart TD
    subgraph WorkerNS["Namespace mca-workers (Pod Security: restricted)"]
        GATE["1. initContainer mca-netpol-gate<br/>Vérifie que l'API K8s est bloquée<br/>(timeout 90 s)"]
        subgraph Profiles["Conteneur principal (non-root, FS lecture seule, sans token K8s)"]
            REP["Worker repair<br/>(mca.io/worker-kind: repair)"]
            UIA["Worker ui<br/>(mca.io/worker-kind: ui)"]
        end
    end

    subgraph AllowedCommon["Sorties communes autorisées (workers-common-egress)"]
        DNS["CoreDNS<br/>kube-system:53 UDP/TCP"]
        CTRL["mca-controller<br/>mca-system:8000 TCP"]
        OMLX["Serveur oMLX hôte<br/>192.168.64.1:8000 (CIDR dédié)"]
    end

    subgraph AllowedSpecific["Sorties spécifiques au profil"]
        INET["Internet HTTP/HTTPS (80/443)<br/>Hors plages privées (npm / pip)<br/>(repair-internet-egress)"]
        PREV["Préproduction preview-*:3000<br/>(mca.io/role: preview)<br/>(ui-preview-egress)"]
    end

    subgraph Denied["Destinations bloquées (default-deny)"]
        K8S["API Kubernetes (443)"]
        INFRA["Forgejo / Registre OCI<br/>Woodpecker / Argo CD / SonarQube"]
        HOST["Fichiers de la machine hôte"]
    end

    GATE -->|"1. Isolation confirmée"| Profiles
    GATE --x|"1b. Vérifie le blocage"| K8S
    Profiles ==>|"2. Tâche + archive (jeton de Job)"| CTRL
    Profiles ==>|"3. Résolution DNS + inférence LLM"| DNS
    Profiles ==>|"3b. Inférence LLM / Vision"| OMLX
    REP ==>|"4a. repair seul : paquets npm/pip"| INET
    UIA ==>|"4b. ui seul : inspection navigateur"| PREV
    Profiles ==>|"5. Diff ou rapport + captures"| CTRL

    Profiles --x|"✗ Bloqué"| K8S
    Profiles --x|"✗ Bloqué"| INFRA
    Profiles --x|"✗ Bloqué"| HOST
```

### Légende du circuit nominal (1 à 5)

| Étape | Ce qui se passe | Référence |
|---|---|---|
| **1 / 1b** | **`mca-netpol-gate`** (conteneur d'initialisation, *initContainer*) démarre avant le worker et vérifie que l'API Kubernetes (`443`) est effectivement injoignable (garde contre le délai du gestionnaire réseau **CNI** `kindnet`). Si l'isolation n'est pas active sous 90 s, le Job échoue avant de lancer l'agent. | [§4 Fenêtre de démarrage](#4-fenêtre-de-démarrage-mca-netpol-gate) |
| **2** | Le worker appelle **`mca-controller:8000`** avec son jeton de Job à usage unique pour récupérer l'énoncé et, en mode `repair`, l'archive compressée du code au commit exact (jamais de clone Git depuis Forgejo). | [`controller.md`](controller.md) §1.6.1 et §2.3 |
| **3 / 3b** | Le worker résout les noms via **CoreDNS** (`53`) et envoie ses requêtes d'inférence vers **oMLX** sur la passerelle hôte (`192.168.64.1:8000`). | [§3 Règles réseau](#3-règles-réseau-networkpolicies) |
| **4a** | **Worker `repair` uniquement** (`repair-internet-egress`) : accès sortant HTTP/HTTPS (`80`/`443`) vers Internet public (`npm`/`pip`), avec exclusion stricte des adresses privées (`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `169.254.0.0/16`, `100.64.0.0/10`). | [§3 Règles réseau](#3-règles-réseau-networkpolicies) |
| **4b** | **Worker `ui` uniquement** (`ui-preview-egress`) : accès HTTP vers le port `3000` des namespaces de préproduction (`mca.io/role: preview`). | [§3 Règles réseau](#3-règles-réseau-networkpolicies) |
| **5** | Le worker renvoie son patch unifié ou son rapport + captures sur **`mca-controller:8000`**. Le contrôleur vérifie chaque ligne du diff avant toute publication dans Forgejo ; le worker n'a aucun droit Git ou Kubernetes. | [`controller.md`](controller.md) §2.9 et §2.10 |

---

## 2. Durcissement des pods et quotas (`namespaces.yaml`)

Garanties appliquées par le chart `mca/services` (`code/gitops/infra-gitops/mca/services/templates/namespaces.yaml`) et la spécification des Jobs dans `code/internal/controller/` :

- **Namespace dédié `mca-workers`** : profil Kubernetes `pod-security.kubernetes.io/enforce: restricted` (le niveau le plus strict).
- **Aucune élévation de privilèges** : `runAsNonRoot: true`, `allowPrivilegeEscalation: false`, `readOnlyRootFilesystem: true`, `capabilities.drop: [ALL]`, espace temporaire borné à `2 Gi`.
- **Aucun jeton Kubernetes** : `automountServiceAccountToken: false` sur `default`, `mca-worker-sa` et chaque pod worker.
- **Quotas et limites par défaut** :
  - `ResourceQuota` `mca-quota` : au plus **6 pods**, **6 CPU** et **12 Gi** de mémoire demandée ;
  - `LimitRange` `mca-defaults` : requête par défaut `100m` / `256Mi`, limite par défaut `2 CPU` / `4Gi`.

---

## 3. Règles réseau (NetworkPolicies)

Quatre règles de pare-feu Kubernetes (**NetworkPolicies**) gouvernent `mca-workers` (`code/gitops/infra-gitops/mca/services/templates/networkpolicies.yaml`) :

| NetworkPolicy | Cible dans `mca-workers` | Sens | Effet |
|---|---|---|---|
| `default-deny` | Tous les pods (`podSelector: {}`) | Entrant + Sortant | Coupe tout trafic entrant et sortant par défaut. |
| `workers-common-egress` | Tous les pods (`podSelector: {}`) | Sortant (*Egress*) | Ouvre uniquement : `CoreDNS` (`kube-system:53` UDP/TCP), `mca-controller` (`mca-system:8000` TCP) et la plage d'adresse (**CIDR**) de l'hôte `omlxAllowCidr` (oMLX). |
| `repair-internet-egress` | `mca.io/worker-kind: repair` | Sortant (*Egress*) | Ouvre TCP `80` et `443` vers `0.0.0.0/0` **sauf** les réseaux privés/link-local/CGNAT. |
| `ui-preview-egress` | `mca.io/worker-kind: ui` | Sortant (*Egress*) | Ouvre TCP `3000` vers les namespaces étiquetés `mca.io/role: preview`. |

---

## 4. Fenêtre de démarrage (`mca-netpol-gate`)

Le gestionnaire réseau (**CNI**, *Container Network Interface*) de `kiac` (`kindnet`) n'applique les NetworkPolicies que quelques secondes après le démarrage d'un pod. Chaque Job worker démarre donc avec l'`initContainer` Go **`mca-netpol-gate`** qui sonde l'API Kubernetes et attend qu'elle soit bloquée (timeout 90 s). Le contrôle d'isolation de `mca-platform day0 --verify` s'appuie sur la sonde Go `mca-ci-step netpol-probe`.

---

## 5. Exceptions d'infrastructure (hors `mca-workers`)

Aucun pod applicatif ni worker n'est privilégié. Les deux seules exceptions système dans `kube-system` sont :
- **`mca-node-registry`** (éphémère, supprimé en fin de Day-0) : configure `registries.yaml` pour le registre OCI local et redémarre K3s ;
- **`mca-node-hosts`** (permanent) : maintient la résolution de `forgejo.mca.local` dans le `/etc/hosts` des nœuds pour `containerd` et `kubelet`.
