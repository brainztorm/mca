# Désinstallation et remise à zéro

> **Navigation** : [Principes d'exploitation](operating-principles.md) · [Installation](installation.md) · [Glossaire](../glossary.md)

Ce document décrit comment désinstaller proprement la plateforme MCA ou repartir d'un cluster neuf tout en conservant les téléchargements et le cache d'images hors ligne.

> **En bref — Règle de préservation**
> Aucune commande de désinstallation ni de remise à zéro ne détruit le cache d'archives hors ligne (`.local/offline-images/`, ~5,6 Go), le cache Go ni les outils du Mac : réinstaller MCA ne nécessite jamais de retélécharger des gigaoctets sur Internet. Pour comprendre où vivent les copies d'images sur disque, voir [`operating-principles.md`](operating-principles.md).

---

## 1. Essai à blanc avant désinstallation

```bash
mca-platform teardown --check
```

Liste sans rien modifier ce qui sera supprimé et ce qui restera sur le Mac.

---

## 2. Désinstallation (`mca-platform teardown`)

```bash
mca-platform teardown                 # supprime le cluster, conserve le magasin container et le cache OCI (.local/offline-images/)
mca-platform teardown --purge-images  # supprime aussi les images MCA du magasin Apple container (~60 Go), conserve .local/offline-images/
```

Confirmation obligatoire : saisir le nom exact du cluster (`mca-cluster`, ou `CONFIRM_DESTROY=mca-cluster` sans terminal).

```mermaid
flowchart LR
    CMD["mca-platform teardown"] --> VM["Suppression cluster kiac<br/>(VMs & volumes détruits)"]
    CMD --> KUBE["Suppression kubeconfig<br/>(contexte mca-cluster-context retiré)"]
    CMD --> HOSTS["Nettoyage /etc/hosts<br/>(domaines *.mca.local retirés)"]
    CMD --> SECR["Suppression jetons & secrets locaux<br/>(après avertissement)"]
```

**Ce qui est toujours conservé** : le cache d'archives OCI hors ligne (`.local/offline-images/`), les outils généraux du Mac (Homebrew, `kubectl`, `helm`, `crane`, `go`, `golangci-lint`, `kiac`, Apple `container`, oMLX et ses modèles), le cache Go (`.local/go-cache/`) et les téléchargements (`.local/downloads/`).

---

## 3. Réinstallation complète (`mca-platform reset platform`)

Supprime le cluster puis relance une installation complète depuis le cache d'images local (sans retélécharger) :

```bash
mca-platform reset platform
```

Confirmation obligatoire : saisir `mca-cluster` (ou `CONFIRM_RESET=mca-cluster` sans terminal). Vos mots de passe (`.local/secrets/mca.secrets.env`) et la clé oMLX sont conservés.

> `reset all` et `--purge-all` sont définitivement retirés (`MCA-313`) : aucune commande de remise à zéro n'efface involontairement ce qui sert à réinstaller.
