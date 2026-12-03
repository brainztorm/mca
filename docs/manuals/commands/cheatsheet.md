# Aide-mémoire des commandes MCA

Ce document rassemble les commandes d'observation (`kubectl`, `k9s`), d'administration courante et de contrôle pour la plateforme MCA (`mca-cluster`, contexte `mca-cluster-context`, domaine `*.mca.local`).

> Toutes les commandes `mca-*` supposent `.local/bin/mca/darwin-arm64` dans votre `PATH` (construit par `go -C code run ./cmd/mca-build`). Page complète de référence : `docs/manuals/commands/all-commands.md`.

**Légende des risques** : 🟢 lecture seule · 🟠 modification réversible / exploitation courante · 🔴 action destructive (confirmation demandée).

---

## 1. Raccourci `kubectl`

Pour ne rien écrire hors du dépôt, utilisez systématiquement le cache temporaire `/tmp/mca-kubecache` :

```bash
k() { kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache --request-timeout=15s "$@"; }
```

---

## 2. Santé globale et diagnostic

| Question | Commande | k9s |
|---|---|---|
| 🟢 État de la plateforme (sans démarrer le cluster) | `mca-platform platform status` (`--json` pour agents) | — |
| 🟢 Diagnostic complet en lecture seule | `mca-platform platform diagnose` (`--json` pour agents) | — |
| 🟢 Contrôle de conformité complet (verdict GO / NO-GO) | `mca-platform day0 --verify` | — |
| 🟢 Nœuds du cluster et leurs IP | `k get nodes -o wide` | `:nodes` |
| 🟢 Pods non sains (aucune ligne attendue) | `k get pods -A --no-headers \| awk '$4!="Running" && $4!="Completed"'` | `:pods` puis `0` |
| 🟢 Espace disque libre sur le Mac (≥ 100 Go avant cycle long) | `df -h /System/Volumes/Data \| tail -1` | — |
| 🟠 Rendre l'espace disque des VM au Mac (`fstrim`) | `mca-platform day0 --trim-nodes` | — |
| 🟠 Mettre à jour `/etc/hosts` après redémarrage des VM | `mca-platform hosts --update-hosts` | — |

---

## 3. Cycle de vie de la plateforme

| Action | Commande |
|---|---|
| 🟠 Mettre la plateforme en Pause | `mca-platform platform pause` |
| 🟠 Mettre la plateforme en Production | `mca-platform platform production` |
| 🟠 Redémarrer la plateforme arrêtée | `mca-platform platform start` (ou `--for-pause`) |
| 🔴 Arrêter proprement la plateforme | `mca-platform platform stop` |
| 🔴 Remettre à zéro les artefacts de test puis arrêter | `mca-platform platform stop-and-reset` |
| 🔴 Arrêt brutal des VM (cluster figé) | `mca-platform platform force-stop` |
| 🟢 Ouvrir la console interactive | `mca-console` (`mca-console --verify` pour le préflight) |

---

## 4. Contrôleur MCA (`mca-system`)

| Question / Action | Commande | k9s |
|---|---|---|
| 🟢 Journaux du contrôleur | `k -n mca-system logs -f deploy/mca-controller --tail=100` | `:deploy`, `mca-controller`, `l` |
| 🟢 État interne JSON du contrôleur (`/api/state`) | `k -n mca-system exec deploy/mca-controller -- /usr/local/bin/mca-controller pod state` | — |
| 🟠 Redémarrer le contrôleur | `k -n mca-system rollout restart deploy/mca-controller` | `:deploy`, `Ctrl+R` |
| 🟠 Reconstruire et recharger le contrôleur (dev) | `go -C code run ./cmd/mca-build -images-only && mca-platform offline-images --only controller && mca-platform day0 --reload-controller` | — |

---

## 5. Renovate (mises à jour automatiques)

| Question / Action | Commande | k9s |
|---|---|---|
| 🟢 Planification et dernier passage | `k -n mca-system get cronjob renovate` | `:cronjobs` |
| 🟢 Derniers passages et résultat | `k -n mca-system get jobs --sort-by=.metadata.creationTimestamp \| grep renovate \| tail -5` | `:jobs` |
| 🟢 Journal du dernier passage | `k -n mca-system logs job/$(k -n mca-system get jobs --sort-by=.metadata.creationTimestamp -o name \| grep renovate \| tail -1 \| cut -d/ -f2) --tail=80` | `:jobs`, `l` |
| 🟠 Essai à blanc Renovate (sans ouvrir de PR) | `mca-platform day0 --renovate-preflight` | — |
| 🟠 Déclencher un passage immédiat | `k -n mca-system create job --from=cronjob/renovate renovate-manual-$(date +%s)` | `:cronjobs`, `t` |

---

## 6. IA locale (oMLX) et workers (`mca-workers`)

| Question / Action | Commande | k9s |
|---|---|---|
| 🟢 Préflight complet oMLX (joignabilité, clé, complétion) | `mca-llm-preflight` | — |
| 🟢 Le serveur oMLX écoute-t-il ? | `lsof -nP -iTCP:8000 -sTCP:LISTEN` | — |
| 🟢 Réponse HTTP d'oMLX vue des VM | `curl -s -m 10 -o /dev/null -w "%{http_code}\n" http://192.168.64.1:8000/v1/models` | — |
| 🟢 Suivre les Jobs de réparation et d'audit UI | `k -n mca-workers get jobs,pods -w` | `:pods`, espace `mca-workers` |
| 🟢 Journal d'un worker | `k -n mca-workers logs -f <pod>` | Pod sélectionné, `l` |

---

## 7. Interfaces web et Argo CD

| Service | Adresse | Identifiant | Mot de passe par défaut |
|---|---|---|---|
| Forgejo (Git, PR, registre OCI) | http://forgejo.mca.local | `ci-admin` | `ChangeMe123!` |
| Woodpecker (pipelines CI) | http://woodpecker.mca.local | bouton **Login** (OAuth Forgejo) | celui de Forgejo |
| SonarQube (porte qualité `MCA`) | http://sonarqube.mca.local | `admin` | `SonarChangeMe123!` |
| Argo CD (déploiements GitOps) | http://argocd.mca.local | `admin` | généré à l'installation (commande ci-dessous) |

Valeurs de laboratoire définies dans `config/mca.secrets.env.example` (surchargées par `.local/secrets/mca.secrets.env`).

```bash
k -n argocd port-forward svc/argocd-server 8080:80
k -n argocd get secret argocd-initial-admin-secret -o jsonpath='{.data.password}' | base64 -d; echo
```

| Question / Action | Commande | k9s |
|---|---|---|
| 🟢 Applications Argo CD (`Synced Healthy` attendu) | `k -n argocd get applications` | `:applications` |
| 🟠 Forcer le rafraîchissement d'une application | `k -n argocd annotate app <nom> argocd.argoproj.io/refresh=hard --overwrite` | — |
| 🟢 Production de `demo-app` | `k -n demo-app-prod get pods,deploy` | `:pods`, `demo-app-prod` |

> Les noms `*.local` mettent ≈ 5 s à se résoudre sous macOS (mDNS) : utilisez toujours `curl -m 15` (jamais `-m 5`).

---

## 8. Projets et sauvegarde

| Action | Commande |
|---|---|
| 🟢 État des projets déclarés | `mca-platform projects status [NAME] [--json]` |
| 🟠 Ouvrir une PR de régression contrôlée (boucle MCO/MCS) | `mca-platform projects test-pr demo-app [--yes] [--json]` |
| 🟠 Ajouter un projet déclaré dans `projects.yaml` | `mca-platform day0 --add-project <nom>` |
| 🟠 Réaligner tous les projets déclarés | `mca-platform day0 --reconcile-projects` |
| 🟠 Relancer un projet arrêté après retour arrière | `mca-platform day0 --resume-project <nom> "<raison>"` |
| 🔴 Retirer un projet déclaré (hors `demo-app`) | `mca-platform projects remove-declared <nom>` (ou `mca-platform day0 --remove-project <nom>`) |
| 🟠 Sauvegarder Forgejo en service | `mca-platform dump [FICHIER.zip]` |

---

## 9. `k9s` : l'essentiel

Lancement : `k9s --context mca-cluster-context`.

| Touche | Effet |
|---|---|
| `:pods`, `:deploy`, `:jobs`, `:cronjobs`, `:svc`, `:nodes`, `:events`, `:ns`, `:applications` | Changer de vue |
| `:pulses` | Tableau de bord global du cluster |
| `0` | Afficher tous les espaces (namespaces) |
| `/texte` | Filtrer (`Échap` pour annuler) |
| `d` / `l` / `y` / `s` | Décrire / journaux (`0` tout, `w` retour à la ligne) / YAML / shell |
| `t` / `Ctrl+R` / `Maj+F` | Déclencher un CronJob / redémarrer un déploiement / port-forward |
| `Ctrl+D` / `Ctrl+K` | 🔴 Supprimer (avec confirmation) / tuer un pod sans délai |
| `?` / `:q` | Aide / quitter |

> Ne supprimez jamais un PVC (`:pvc`) : ils portent les données persistantes (Forgejo, bases de données).

---

## 10. Contrôles du dépôt avant validation

```bash
L=$(mktemp /tmp/mca-check.XXXXXX); GOMODCACHE="$PWD/.local/go-cache" GOPROXY=off go -C code run ./cmd/mca-check --all --root "$PWD" > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC" "$L"
```

Attendu : `EXIT=0` et `TOUS LES CONTRÔLES SONT VERTS`. Pour un contrôle ciblé : `--only go-vet golangci-lint` ou `--only check-project-rules controller-doc`.

---

## 11. 🔴 Commandes destructives (en connaissance de cause uniquement)

| Commande | Effet |
|---|---|
| `mca-platform reset platform` | Supprime puis réinstalle le cluster depuis le cache local |
| `mca-platform restore [FICHIER.zip]` | Remplace tout Forgejo par la sauvegarde après aperçu et confirmation `RESTAURER` |
| `mca-platform teardown [--purge-images]` | Supprime le cluster, ses disques, jetons et entrées `/etc/hosts` (`--check` avant) |
| `mca-platform day0 --destroy` | Supprime le cluster `mca-cluster` après confirmation |
| `kiac delete cluster --name mca-cluster` | Supprime directement les VM et données du cluster |
| `RECREATE_CLUSTER=1 CONFIRM_RECREATE=mca-cluster mca-platform day0` | Recrée le cluster de zéro |
| `k delete pvc …` | Efface définitivement des données persistantes |
