# Recherche — MCA-383 : blocage de la désinstallation quand l’API est indisponible

Ce document consigne les faits constatés sur MacStudio2 et dans le code au commit `f0f9a277` (`main`), pour expliquer pourquoi la désinstallation échoue et identifier tous les points impactés.

## 1. Relevé réel sur MacStudio2 (lecture seule)

Relevé effectué le 2026-11-21 sur la machine `MacStudio2`, dans `/Users/fire/code/projects/arm/mca` (initialement au commit `3a315fea`, identique sur `platform_folder.sh` au commit `f0f9a277` d’`origin/main`) :

- Identité du dossier `/Users/fire/code/projects/arm/mca` : pas de `.local/fast.env` → `CLUSTER_NAME=mca-cluster`, `KUBE_CONTEXT=mca-cluster-context`.
- Reçu local : `.local/state/platform-installation.json` **absent** dans `/Users/fire/code/projects/arm/mca`.
- Dossier voisin : `/Users/fire/code/projects/arm/mca-studio2` existe et contient `.local/fast.env` ainsi que `.local/state/platform-installation.json` (plateforme `mca-studio2`, installée lors d’MCA-376).
- Contextes Kubernetes (`kubectl config get-contexts`) : `mca-cluster-context`, `mca-fast-1-context`, `mca-fast-2-context`, `* mca-studio2-context` (plus `k3d-forgejo`, `kiac-openhands-local`).
- Moteur Apple `container` : `container system status` → code `1` (`apiserver is not running and not registered with launchd`).
- Inventaire `kiac` : `kiac get clusters` → code `1` (`Error: container ls -a --format json failed: exit status 1`, `XPC connection error: Connection invalid — Ensure container system service has been started with container system start`).
- Fichier `/etc/hosts` : contient `192.168.64.8` pour `forgejo.local`, `woodpecker.local`, `sonarqube.local`, `argocd.local`.

## 2. Chaîne d’appels et causes racines dans le code

### 2.1 Ordre inversé entre garde de propriété et démarrage du moteur `container`
- `bin/teardown_mca.sh` :
  - Ligne 169 (`inventaire_a_enlever`, mode `--check`) annonce explicitement : *« le cluster '$CLUSTER_NAME' s'il existe : le moteur container est arrêté, la désinstallation le démarrera pour le chercher »*.
  - Ligne 309 : confirmation du nom exact du cluster (`CONFIRM_DESTROY` ou saisie interactive).
  - **Ligne 311** : appel à `platform_owner_check mutate || exit 2`, **avant** tout démarrage du moteur `container` et avant l’appel à `gitops_prepare_transaction teardown` (ligne 321), qui rappelle lui-même `bin/teardown_mca.sh` en sous-processus propriétaire (`MCA_GITOPS_TEARDOWN_PARENT_OPERATION`) puis `bin/mca-init-day0-kiac_mca.sh --destroy` (ligne 326).
- `bin/mca-init-day0-kiac_mca.sh` (bloc `MODE="destroy"`, lignes 5750–5815) :
  - Ligne 5761 : confirmation du nom exact du cluster.
  - **Ligne 5762** : `lan_tunnel_remove || true` s’exécute **avant** le contrôle de propriété (effet de bord prématuré si la propriété est ensuite refusée).
  - **Ligne 5763** : appel à `platform_owner_check mutate || exit 2`.
  - **Lignes 5767–5775** : le démarrage du moteur `container` (`container system start`) et la lecture de `kiac get clusters` (décision 51.1 d’MCA-313) ne viennent qu’**après** `platform_owner_check mutate` : ils ne sont jamais atteints quand l’API ne répond pas.

### 2.2 Impasse dans `platform_owner_check` (`code/mca/tools/platform_folder.sh`)
Dans `code/mca/tools/platform_folder.sh` (lignes 136–206), `platform_owner_check` n’accepte que quatre modes (`read | mutate | start | install`) et aucun mode dédié à la désinstallation :

1. **Ligne 142 (`platform_owner_probe`)** : interroge `kubectl --context "$KUBE_CONTEXT" --request-timeout=3s -n mca-system get configmap mca-installation --ignore-not-found -o json`. Quand le moteur `container` est arrêté, le cluster arrêté ou le contexte résiduel, la sonde échoue.
2. **Cas reçu local présent et concordant (lignes 173–177)** :
   - Seul `mode=start` est autorisé ; `mode=mutate` renvoie systématiquement code `2` avec `API injoignable : démarrer en premier avec bin/platform_mca.sh start pour contrôler la trace`.
   - Conséquence 1 : une plateforme **arrêtée proprement** ne peut pas être désinstallée sans être d’abord intégralement redémarrée.
   - Conséquence 2 : pour un **`cluster-disparu`** (reçu présent, cluster absent de `kiac` et sans VM), `bin/platform_mca.sh start` est impossible, alors que `code/mca/tools/diagnostic_helper.py` (ligne 423) recommande explicitement `bin/teardown_mca.sh` pour nettoyer ce dossier : impasse totale.
3. **Cas reçu local absent et contexte Kubernetes présent (lignes 196–205)** :
   - Ligne 196 : `kubectl config get-contexts -o name` trouve `mca-cluster-context`.
   - Le code ne consulte **jamais** `kiac get clusters` ni `container list -a -q` dans cette branche et échoue immédiatement ligne 205 (`API injoignable et reçu absent : propriété impossible à vérifier`).
   - Même avec le moteur `container` allumé et `kiac get clusters` prouvant l’absence totale du cluster, la désinstallation refuse toujours en code `2`.
   - `--adopt-platform` ne permet pas non plus d’en sortir (`platform_owner_adopt_start`, ligne 260 : `adoption impossible : aucune plateforme de ce nom`).
4. **Message d’erreur trompeur (`platform_owner_error`, lignes 81–85)** :
   - La fonction formate systématiquement : `Refus : plateforme %s, dossier courant %s ; %s. Relancez depuis le dossier indiqué.`
   - Le suffixe `Relancez depuis le dossier indiqué.` n’est vrai que lorsqu’un **autre** dossier propriétaire est cité (ligne 155). Dans tous les autres cas, seul le dossier courant est affiché, créant une consigne circulaire.

### 2.3 Pourquoi la console propose « Désinstaller » malgré l’absence de cluster
- Dans `bin/platform_mca.sh` (`etat_releve`, lignes 96–118) : `kiac_connait_le_cluster` rend `2` (kiac muet, moteur arrêté) et `has_context` rend `0` (`mca-cluster-context` présent). La condition `[ "$KC" = 1 ] || ! has_context` (ligne 97) est fausse ; l’état devient `arretee` ou `coupure`, ce qui active le geste `desinstaller` (`teardown-purge-images` dans `code/mca/console/plateforme.py` ligne 232 et `code/mca/console/commandes.toml` ligne 420).
- Une fois `mca-cluster-context` nettoyé par `forget_context`, `has_context` devient faux et la console repasse automatiquement à `aucun-cluster`.

### 2.4 Défauts connexes constatés
1. **Reçu local jamais supprimé au teardown** : `bin/mca-init-day0-kiac_mca.sh` (ligne 5805) supprime `woodpecker-token.txt`, `sonar-token.txt`, `$MCA_ETAT_FICHIER` et `.local/test-tmp`, mais jamais `.local/state/platform-installation.json`. Un dossier désinstallé garde donc un reçu orphelin qui bloque `--init-clone` (ligne 83 du Day-0) et déclenche `cluster-disparu` dans le diagnostic.
2. **Coexistence sur un même Mac (`platform_folder_mac_main`, lignes 3–14 de `platform_folder.sh`)** :
   - Sur `MacStudio2`, `/Users/fire/code/projects/arm/mca` (`mca-cluster`, valeur par défaut de `config/mca.env`) et `/Users/fire/code/projects/arm/mca-studio2` (`mca-studio2`, inscrit dans `MCA_LAN_PLATFORMS`) sont tous deux reconnus comme plateforme principale du Mac (`MCA_FOLDER_HOSTS_FILE=""`), partageant `/etc/hosts`, le moteur `container` et potentiellement `~/.omlx/api_key`.
   - Nettoyer un contexte résiduel depuis `mca/` avec `bin/teardown_mca.sh --purge-images` (bouton « Désinstaller » de la console) sans tenir compte de `mca-studio2` supprimerait `/etc/hosts`, `~/.omlx/api_key` et les images de MCA du moteur `container` nécessaires à `mca-studio2`.
3. **Déduplication manquante dans `platform_owner_other_folders` (lignes 105–116 de `platform_folder.sh`)** : un dossier listé dans `MCA_LAN_DIRS` et correspondant aussi au glob `../mca*` apparaît deux fois.

### 2.5 Pourquoi les tests automatisés existants n’ont pas détecté le défaut
- Dans `code/tests/test_confirmations_destruction.sh` (ligne 33), le faux `kubectl` renvoie toujours le code `0` avec une sortie vide sur `get configmap mca-installation --ignore-not-found -o json`. `platform_owner_probe` interprète donc tous les scénarios de destruction comme une **plateforme historique dont l’API répond**, et n’exécute jamais les branches « API injoignable ».
- Dans `code/tests/test_platform_owner.sh` (lignes 127–140), le test sur `teardown_mca.sh` vérifie le refus avec API joignable appartenant à `/other/folder`, mais ne couvre pas la désinstallation avec API injoignable (contexte résiduel, cluster disparu, cluster arrêté avec reçu ou sans reçu, moteur arrêté).
