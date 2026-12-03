# Désinstallation et remise à zéro

Ce document décrit comment désinstaller proprement la plateforme MCA ou repartir d'un cluster neuf tout en conservant les téléchargements et le cache d'images.

---

## 1. Essai à blanc avant désinstallation

```bash
mca-platform teardown --check
```

Liste sans rien modifier ce qui sera supprimé et ce qui restera sur le Mac.

---

## 2. Désinstallation (`mca-platform teardown`)

```bash
mca-platform teardown                 # supprime le cluster, conserve le cache OCI (.local/offline-images/)
mca-platform teardown --purge-images  # supprime aussi le cache OCI local
```

Confirmation obligatoire : saisir le nom exact du cluster (`mca-cluster`, ou `CONFIRM_DESTROY=mca-cluster` sans terminal).

```mermaid
flowchart LR
    CMD["mca-platform teardown"] --> K1["Suppression cluster kiac<br/>(VMs & volumes détruits)"]
    CMD --> K2["Suppression kubeconfig<br/>(contexte mca-cluster-context retiré)"]
    CMD --> K3["Nettoyage /etc/hosts<br/>(domaines *.mca.local retirés)"]
    CMD --> K4["Suppression jetons & secrets locaux<br/>(après avertissement)"]
```

**Ce qui est toujours conservé** : les outils généraux du Mac (Homebrew, `kubectl`, `helm`, `crane`, `go`, `golangci-lint`, `kiac`, Apple `container`, oMLX et ses modèles), le cache Go (`.local/go-cache/`) et les téléchargements (`.local/downloads/`).

---

## 3. Réinstallation complète (`mca-platform reset platform`)

Supprime le cluster puis relance une installation complète depuis le cache d'images local (sans retélécharger) :

```bash
mca-platform reset platform
```

Confirmation obligatoire : saisir `mca-cluster` (ou `CONFIRM_RESET=mca-cluster` sans terminal). Vos mots de passe (`.local/secrets/mca.secrets.env`) et la clé oMLX sont conservés.

> `reset all` et `--purge-all` sont définitivement retirés (`MCA-313`) : aucune commande de remise à zéro n'efface involontairement ce qui sert à réinstaller.
