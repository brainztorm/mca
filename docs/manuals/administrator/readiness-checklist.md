# Liste de contrôle « système prêt à l'emploi »

Les voyants à vérifier avant de clore une intervention ou de confier la plateforme aux équipes de développement.

Avant de clore votre intervention ou de confier la plateforme aux équipes de développement, assurez-vous que tous les voyants sont au vert :

- [ ] `mca-check --all` se termine avec `TOUS LES CONTRÔLES SONT VERTS`.
- [ ] `mca-platform day0 --verify` sort en code 0, sans autre avertissement `⚠` que ceux documentés dans `verification.md` (mots de passe par défaut, par exemple).
- [ ] Les deux nœuds (`control-plane` et `worker-1`) sont au statut `Ready`.
- [ ] `/etc/hosts` est synchronisé avec l'IP de la Gateway Traefik (`installation.md` ; contrôle automatique dans le bloc de `daily-operations.md`).
- [ ] Les 4 interfaces graphiques s'ouvrent dans le navigateur :
  - `http://forgejo.mca.local` (Git & OCI)
  - `http://woodpecker.mca.local` (CI)
  - `http://sonarqube.mca.local` (Qualité)
  - `http://argocd.mca.local` (déploiement GitOps) : lecture sans connexion ; une synchronisation demande la connexion `admin`, dont le mot de passe initial se lit ainsi :
    ```bash
    kubectl --context mca-cluster-context -n argocd get secret argocd-initial-admin-secret -o jsonpath='{.data.password}' | base64 -d; echo
    ```
- [ ] Le serveur oMLX (application oMLX lancée) est actif et répond sur `http://192.168.64.1:8000/v1/models`.
- [ ] L'application en production `demo-app-prod` est en statut `Synced` et `Healthy` dans Argo CD.
- [ ] L'espace libre sur le disque de la machine hôte dépasse 50 Go (`MAC_FREE_WARN_GB=50` contrôlé par `--verify`, et 100 Go recommandés si une 2e plateforme locale est créée).
