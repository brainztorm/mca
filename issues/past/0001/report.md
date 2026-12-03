> **DOCUMENT HISTORIQUE (déplacé le 14/10/2026).** Diagnostic du 12/10/2026 dont les deux problèmes (délai mDNS `curl -m 5`, secret de l'agent Woodpecker) sont **résolus** depuis le 12/10 (voir `legacy/MCA_review.md` §9). Ne pas réappliquer ses recommandations.

# Diagnostic et Recommandations : Échec du déploiement Day-0 KIAC / MCA

**Contexte de l'erreur :**
```text
=== Dépôt apps-gitops, ApplicationSets et applications Argo CD ===
  ✔ dépôt apps-gitops créé
  ✔ apps-gitops initialisé (branche main)
  Attente du déploiement de Woodpecker par Argo CD...
Erreur : délai dépassé en attendant : route HTTP Woodpecker
```

---

## 1. Diagnostic de la cause racine (Root Cause Analysis)

L'inspection en direct du cluster K3s (`mca-cluster-context`) et des traces réseau a permis d'isoler précisément ce qui s'est produit.

### Cause racine immédiate : Délai de résolution mDNS macOS (`.local`) vs `curl -m 5`
* **Ligne en échec :** Dans [`mca-init-day0-kiac_mca.sh`](mca-init-day0-kiac_mca.sh#L943) :
  ```bash
  wait_for "route HTTP Woodpecker" 300 curl -s -o /dev/null -m 5 "http://$WOODPECKER_HOST/"
  ```
* **Mécanisme du blocage :**
  1. Sous macOS, tout domaine en `.local` (ex. `woodpecker.local`) est géré par **mDNSResponder** (Bonjour / Multicast DNS).
  2. Par conception, macOS envoie des requêtes mDNS sur le réseau local et attend **5,0 secondes** avant de basculer sur `/etc/hosts` ou le DNS local.
  3. Le flag `-m 5` passé à `curl` impose un timeout global strict de **5 secondes**.
  4. La résolution du nom prenant systématiquement entre **5,05 et 5,47 secondes** (mesuré précisément via `curl --trace-time` : résolution à 5,47 s), `curl` est tué par le timeout (`exit code: 28` / `CURLE_OPERATION_TIMEDOUT`) avant d'avoir pu envoyer la moindre requête HTTP.
  5. La fonction `wait_for` boucle toutes les 5 secondes : chaque tentative échoue en code 28 jusqu'à l'expiration du délai de 300 secondes.
* **Preuve de fonctionnement de Woodpecker :**
  Le StatefulSet Woodpecker et son pod `woodpecker-server-0` sont bien démarrés et `Running` (1/1). L'Ingress/HTTPRoute Traefik est également actif. Une requête `curl` avec un timeout supérieur à 5s (ex. `-m 15`) ou via `--resolve woodpecker.local:80:192.168.64.23` renvoie immédiatement un code **HTTP 200 OK** (version 3.17.0).

---

## 2. Bloquant secondaire critique identifié (immédiatement consécutif)

Même en contournant le timeout de la route HTTP, **le script échouera sur la ligne suivante** :

```bash
wait_for "agent Woodpecker MCA (namespace mca-ci)" 600 sh -c "kubectl --context $CTX -n mca-ci get pods 2>/dev/null | grep -q Running"
```

### Pod `woodpecker-mca-agent-0` en `CreateContainerConfigError`
* **Constat dans le cluster :**
  ```text
  NAMESPACE   NAME                     READY   STATUS                       RESTARTS
  mca-ci      woodpecker-mca-agent-0   0/1     CreateContainerConfigError   0
  ```
* **Raison exacte (`kubectl describe pod`) :**
  ```text
  Error: secret "woodpecker-default-agent-secret" not found
  ```
* **Origine du problème :**
  Dans l'archive `offline-resources.tar.gz` (fichier `infra-gitops/woodpecker/helm-values/woodpecker-mca-agent-values.yaml`), le chart Helm Woodpecker est déployé avec `server.enabled: false` et `agent.enabled: true`.
  - Lorsque `server.enabled: false`, le chart **ne crée pas** le secret par défaut `woodpecker-default-agent-secret`.
  - Le template de l'agent injecte automatiquement `woodpecker-default-agent-secret` dans `envFrom`, sauf si `agent.existingSecret` est renseigné.
  - Or, le fichier de values a renseigné :
    ```yaml
    extraSecretNamesForEnvFrom:
      - woodpecker-agent-credentials
    ```
    au lieu de :
    ```yaml
    agent:
      existingSecret: woodpecker-agent-credentials
    ```
  - En conséquence, le pod de l'agent tente de monter à la fois `woodpecker-default-agent-secret` (inexistant) et `woodpecker-agent-credentials`. Kubelet bloque le conteneur en `CreateContainerConfigError`.

---

## 3. Autres points d'attention détectés

1. **Application Argo CD `woodpecker-resources` en statut `Progressing` :**
   - Le PVC `maven-cache` (`woodpecker`) utilise le StorageClass `local-path` configuré en `WaitForFirstConsumer`.
   - Tant qu'aucun pod ne monte ce PVC, le PVC reste à l'état `Pending`. Argo CD considère donc l'application comme en cours de progression (`Progressing`) et non `Healthy`.
2. **Gestion DNS / Résolution sur macOS :**
   - L'utilisation du suffixe réservé mDNS `.local` continuera à générer une latence de 5 secondes sur chaque appel d'outil ou de script extérieur (`curl`, navigateurs, scripts de test) sur l'hôte Mac.
   - Les suffixes recommandés par les RFC pour le développement local sont `.internal`, `.test` ou `.localhost`.

---

## 4. Recommandations détaillées

### A. Recommandation pour débloquer l'étape de vérification de la route Woodpecker
Dans [`mca-init-day0-kiac_mca.sh`](mca-init-day0-kiac_mca.sh#L943) :
1. **Augmenter le timeout de `curl` :** Remplacer `-m 5` par `-m 15` ou ajouter `--connect-timeout 10 -m 15` :
   ```bash
   wait_for "route HTTP Woodpecker" 300 curl -s -o /dev/null -m 15 "http://$WOODPECKER_HOST/"
   ```
2. **Alternative robuste (court-circuiter mDNS) :** Passer l'adresse IP de la passerelle via `--resolve` pour éviter toute latence mDNS :
   ```bash
   wait_for "route HTTP Woodpecker" 300 curl -s -o /dev/null -m 5 --resolve "${WOODPECKER_HOST}:80:${TRAEFIK_LB_IP}" "http://$WOODPECKER_HOST/"
   ```

### B. Recommandation pour corriger l'agent Woodpecker MCA (`mca-ci`)
Pour corriger l'erreur `CreateContainerConfigError` :
1. **Option 1 (Configuration Helm pérenne) :**
   Dans le fichier de values `woodpecker-mca-agent-values.yaml` (au sein de `offline-resources.tar.gz` et du dépôt Git `infra-gitops`) :
   ```yaml
   agent:
     enabled: true
     existingSecret: woodpecker-agent-credentials
     # Ne pas utiliser extraSecretNamesForEnvFrom sans existingSecret
   ```
2. **Option 2 (Action palliative directe dans le cluster / script) :**
   Créer un Secret miroir ou créer le secret manquant attendu par le chart dans le namespace `mca-ci` :
   ```bash
   AGENT_SECRET="$(kubectl --context "$CTX" -n woodpecker get secret woodpecker-credentials -o jsonpath='{.data.WOODPECKER_AGENT_SECRET}' | base64 -d)"
   kubectl --context "$CTX" -n mca-ci create secret generic woodpecker-default-agent-secret \
       --from-literal=WOODPECKER_AGENT_SECRET="$AGENT_SECRET" --dry-run=client -o yaml | kubectl --context "$CTX" apply -f -
   ```

### C. Recommandation pour la reprise du déploiement
* **Ne pas recréer le cluster :** Le cluster est actuellement sain, les pods Forgejo, SonarQube, Argo CD et Woodpecker Server tournent déjà.
* Le script étant conçu pour être idempotent (`RECREATE_CLUSTER=0` par défaut), une fois les deux points ci-dessus pris en compte, une simple ré-exécution reprendra à partir de la vérification sans perdre les volumes ni réinstaller la base.
