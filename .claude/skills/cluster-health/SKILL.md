---
name: cluster-health
description: Commence par le diagnostic de la plateforme (observations et sondes actives, sans réparation), puis vérifie la santé du cluster de test MCA et rappelle ses pièges connus. À lancer avant toute action sur le cluster et avant un cycle long.
---
# Santé du cluster de test

Cette procédure vérifie, sans rien modifier, que le cluster de test MCA (`mca-cluster`) est sain avant d'y agir, et rappelle ses pièges connus.

- Commencer depuis le dossier de la plateforme par :
  ```bash
  mca-platform platform diagnose
  ```
  Le rapport rassemble les observations, les sondes actives prévues, les contrôles non relevés et les solutions ; aucune réparation ni aucun démarrage n'est effectué. La sortie texte est le rapport humain unique ; `--json` est destiné aux agents. Le catalogue est dans `docs/manuals/administrator/diagnostics.md`.
- Pour ne rien écrire hors du projet, ajouter `--cache-dir /tmp/mca-kubecache` aux appels `kubectl`.
- Avant toute action sur le cluster : vérification rapide, **bloc « santé du cluster »** (lecture seule ; les adresses des VM changent à chaque rallumage) :
  ```bash
  k() { kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache --request-timeout=15s "$@"; }
  mca-platform platform status                                         # EN PAUSE / EN PRODUCTION, ou cluster arrêté
  k get nodes -o wide --no-headers                                     # 2 nœuds Ready ; leur adresse = celle de /etc/hosts (sinon hosts --update-hosts)
  k get pods -A --no-headers | awk '$4!="Running" && $4!="Completed"'  # aucune ligne attendue
  k -n argocd get applications --no-headers                            # toutes Synced Healthy
  curl -s -o /dev/null -m 15 -w "forgejo HTTP %{http_code}\n" http://forgejo.mca.local/api/healthz   # 200
  df -h /System/Volumes/Data | tail -1                                 # ≥ 100 Go libres avant un cycle long
  ```
  Contrôle complet de la plateforme : `mca-platform day0 --verify` (`EXIT=0` attendu).

## Pièges connus du cluster (ne pas les redécouvrir)

- mDNS macOS : tout nom `*.local` met ~5 s à se résoudre : `curl -m 15` ou `--resolve`, jamais `-m 5`.
- `kiac` : pas de `kiac stop cluster`, `kiac exec` ni `kiac cluster list` (arrêt : `kiac stop node <nœud> --name mca-cluster` ; relance : `kiac resume cluster --name mca-cluster`). Les VM changent d'IP au redémarrage : l'utilisateur lance `mca-platform hosts --update-hosts`.
- **Défaut Apple `container` (MCA-389)** : ne jamais exécuter `container system stop` ni `container system restart` dès qu'un cluster `kiac` ou conteneur de plateforme existe.
- NetworkPolicies (`kindnet`) : un nouveau pod n'est filtré que 2 à 15 s après son démarrage (`initContainer` `mca-netpol-gate`).
- StatefulSet bloqué : supprimer le pod jamais prêt. Argo CD : `kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache -n argocd annotate app <nom> argocd.argoproj.io/refresh=hard --overwrite`.
- Chaque appel Bash est un nouveau shell : redéfinir `k()` ; pas de `K="kubectl …"; $K` (zsh).
- Arrêter / Démarrer (MCA-204) : `kiac stop node` (worker d'abord) ; sans terminal, `mca-platform platform start` s'arrête si le mot de passe du Mac est nécessaire après reprise des VM : relancer après `mca-platform hosts --update-hosts`. Un pod `Terminating` est supprimé de force par `start`.
- Disques des VM : fichiers creux sans `discard` ; l'espace libéré n'est rendu au Mac qu'après `fstrim`. Avant tout cycle long : `df -h /System/Volumes/Data` ≥ 100 Go libres, sinon `mca-platform day0 --trim-nodes`. Shell de nœud : `kubectl debug node/…` avec `alpine:3.19.1` ; supprimer les `node-debugger-*` après usage.
- `--add-project` ne sème pas le code d'un dépôt : pousser soi-même une baseline (MCA-88).
