# Plan d’implémentation — MCA-383 : désinstallation vérifiée par inventaire et coexistence

Ce document précise exactement les fichiers à modifier, le comportement à coder, les tests automatisés à écrire en premier et la preuve réelle prévue pour implémenter MCA-383 selon les options retenues (**1.1** et **2.1** dans `design.md`). Il ne constitue pas un feu vert d’exécution (`AGENTS.md`, règles n° 1 à 3).

## 1. Repères et branche d’implémentation

- Commit de référence sur `main` : `f0f9a277` (les numéros de ligne ci-dessous s’y rapportent ; retrouver par le texte si le fichier a évolué).
- Branche d’implémentation à créer sur accord explicite : `mca-383-teardown-ownership-inventory` (issue de `origin/main`).
- Contrainte shell : `/bin/bash` 3.2 sur macOS (`set -Eeuo pipefail`), sans syntaxe bash 4+, sans masquage d’erreur dans `local X="$(...)"`, et `trap - ERR` dans les substitutions de commandes pouvant échouer normalement (`.claude/rules/checks-and-tests.md`).
- Règle des tests : écrire d’abord les nouveaux tests, prouver qu’ils échouent sans le code, puis implémenter et vérifier qu’ils passent.

## 2. Fichiers touchés (périmètre fermé)

| Fichier | Nature de la modification |
|---|---|
| `code/mca/tools/platform_folder.sh` | Corriger le message de `platform_owner_error`, dédupliquer `platform_owner_other_folders`, ajouter les aides de recherche de propriétaire voisin / autres plateformes MCA / inventaire de désinstallation, et ajouter le mode `destroy` à `platform_owner_check` et `platform_owner_guard`. |
| `bin/teardown_mca.sh` | Appeler `platform_owner_check destroy`, respecter `MCA_TEARDOWN_RESIDUAL_ONLY` (préserver la clé oMLX partagée, les images du moteur et ne pas sortir en code 1 sur `/etc/hosts` partagé), et refléter ce cas dans `--check`. |
| `bin/mca-init-day0-kiac_mca.sh` | Dans `MODE="destroy"` : déplacer `lan_tunnel_remove` après `platform_owner_check destroy`, supprimer `$(platform_owner_receipt)` après suppression/absence confirmée du cluster, préserver `/etc/hosts` partagé si `MCA_TEARDOWN_RESIDUAL_ONLY=1` et dossier sans fichier hosts privé. |
| `code/tests/test_platform_owner.sh` | Ajouter les tests unitaires complets du mode `destroy` et du format de `platform_owner_error`. |
| `code/tests/test_confirmations_destruction.sh` | Ajouter les tests bout-en-bout avec API injoignable (contexte résiduel seul, contexte résiduel en coexistence 2.1, cluster disparu avec reçu, cluster arrêté avec reçu, cluster arrêté sans reçu, moteur qui ne démarre pas, `kiac` muet, suppression du reçu au succès et conservation à l’échec, `lan_tunnel_remove` non appelé en cas de refus). |
| `docs/manuals/administrator/teardown.md` | Documenter la vérification par inventaire à la désinstallation, les refus guidés, la suppression du reçu local et la protection des ressources partagées en coexistence. |
| `docs/manuals/commands/all-commands.md` | Mettre à jour uniquement les sections §2.9 (`--destroy`) et §5.1 (`teardown_mca.sh`) sans modifier les tableaux récapitulatifs de commandes. |

Aucun autre fichier n’est modifié (en particulier `bin/platform_mca.sh` et `code/mca/acceptance/gitops.sh` restent intacts).

## 3. Spécification détaillée des modifications

### 3.1 `code/mca/tools/platform_folder.sh`

1. **Corriger `platform_owner_error` (lignes 81–85) et la ligne 155 :**
   - Retirer le suffixe fixe `. Relancez depuis le dossier indiqué.` de `platform_owner_error` :
     ```bash
     platform_owner_error() {
         printf 'Refus : plateforme %s, dossier courant %s ; %s.\n' \
             "${CLUSTER_NAME:-mca-cluster}" "$MCA_PLATFORM_DIR" "$*" >&2
         return 2
     }
     ```
   - À la ligne 155 (quand la trace Kubernetes indique un autre dossier `$directory`), rendre le message explicite :
     ```bash
     platform_owner_error "installée depuis $directory ; relancez depuis $directory"; return 2
     ```

2. **Dédupliquer `platform_owner_other_folders` (lignes 105–116) :**
   - Collecter les dossiers voisins portant un reçu public `.local/state/platform-installation.json` et dédupliquer via `awk '!seen[$0]++'` (un dossier peut figurer à la fois dans `MCA_LAN_DIRS` et dans `../mca*`).

3. **Ajouter deux aides pures de lecture de reçus voisins (aucune lecture de secret) :**
   - `platform_owner_receipt_owner_for_cluster <nom>` : parcourt `platform_owner_other_folders` ; pour chaque dossier `F`, lit `F/.local/state/platform-installation.json` avec `jq -e --arg d "$F" --arg p "$nom" '.directory == $d and .platform == $p and (.installation_id | type == "string" and length > 0)'` ; affiche `F` et retourne `0` dès qu’un dossier voisin revendique ce cluster, sinon retourne `1`.
   - `platform_owner_other_mca_platforms <nom> <liste_clusters>` : collecte les noms uniques d’autres plateformes MCA présentes sur ce Mac (clusters de `<liste_clusters>` différents de `<nom>` correspondant à `^(mca-|test-gitops-)`, plus `.platform` des reçus valides de `platform_owner_other_folders` différents de `<nom>`), dédupliqués, joints par `, `. Retourne `0` et affiche la liste si non vide, sinon retourne `1`.

4. **Ajouter une aide d’inventaire pour la désinstallation : `platform_owner_destroy_inventory <nom>` :**
   - Met à jour trois variables globales (`MCA_DESTROY_CLUSTER_PRESENT`, `MCA_DESTROY_CLUSTERS`, `MCA_DESTROY_INVENTORY_ERROR`) :
     - Si `command -v container >/dev/null 2>&1` :
       - Vérifier `container system status >/dev/null 2>&1`. Si arrêté, afficher sur stderr/stdout `  Moteur container arrêté : démarrage pour vérifier l'inventaire...`, lancer `container system start >/dev/null 2>&1 || true`, puis revérifier `container system status >/dev/null 2>&1`. Si toujours arrêté : `MCA_DESTROY_INVENTORY_ERROR="inventaire indisponible : le moteur container ne démarre pas ; propriété impossible à vérifier. Lancez container system start ou kiac doctor --fix puis relancez la désinstallation"`, retourner `2`.
     - Si `command -v kiac >/dev/null 2>&1` :
       - Lire `clusters="$(trap - ERR; kiac get clusters 2>/dev/null)"` ; en cas d’échec : `MCA_DESTROY_INVENTORY_ERROR="inventaire kiac indisponible ; propriété impossible à vérifier. Vérifiez container system status et lancez kiac doctor --fix puis relancez la désinstallation"`, retourner `2`.
       - `MCA_DESTROY_CLUSTERS="$clusters"`.
       - Présence si `awk -v p="$nom" '$1 == p {f=1} END {exit !f}' <<<"$clusters"` réussit.
       - Si absent dans `kiac` mais `container` présent : vérifier aussi les VM exactes `container list -a -q` (`kiac-<nom>-control-plane` ou `kiac-<nom>-worker-[0-9]+`) ; si une VM exacte existe encore, considérer `MCA_DESTROY_CLUSTER_PRESENT=1` (éviter un nettoyage résiduel alors que des VM orphelines existent).
     - Sinon si `command -v container >/dev/null 2>&1` :
       - Lire `nodes="$(trap - ERR; container list -a -q 2>/dev/null)"` ; en cas d’échec : `MCA_DESTROY_INVENTORY_ERROR="inventaire container indisponible ; propriété impossible à vérifier. Lancez container system start puis relancez la désinstallation"`, retourner `2`.
       - Présence si un nœud exact `kiac-<nom>-control-plane` ou `kiac-<nom>-worker-[0-9]+` existe.
     - Sinon (ni `kiac` ni `container`) : `MCA_DESTROY_CLUSTER_PRESENT=0`, `MCA_DESTROY_CLUSTERS=""`.
   - Retourner `0`.

5. **Ajouter la branche `mode=destroy` dans `platform_owner_check` (après la tentative `platform_owner_probe`, ligne 165) :**
   - Initialiser en tête de `platform_owner_check` lorsque `mode=destroy` :
     `export MCA_TEARDOWN_RESIDUAL_ONLY=0 MCA_TEARDOWN_OTHER_PLATFORMS=""`.
   - Si `platform_owner_probe` réussit (API joignable) : le traitement existant (lignes 142–164) s’applique inchangé (refus immédiat sans aucun effet si trace étrangère ou incohérence).
   - Si `platform_owner_probe` échoue et `[ "$mode" = destroy ]` :
     1. Lire `receipt_file="$(platform_owner_receipt)"` ; si présent :
        - Lire `receipt="$(cat "$receipt_file")"` ou retourner `2`.
        - Si `! platform_owner_matches "$receipt"` : `platform_owner_error "reçu local incohérent ($receipt_file) ; vérifiez le dossier d'installation"`, retourner `2` (sans démarrer le moteur).
     2. Vérifier `other_owner="$(platform_owner_receipt_owner_for_cluster "$name" || true)"` :
        - Si non vide : `platform_owner_error "plateforme $name rattachée au dossier $other_owner ; relancez depuis $other_owner"`, retourner `2` (sans démarrer le moteur).
     3. Appeler `platform_owner_destroy_inventory "$name"` ; si échec :
        - `platform_owner_error "$MCA_DESTROY_INVENTORY_ERROR"`, retourner `2`.
     4. Si `[ "$MCA_DESTROY_CLUSTER_PRESENT" = 0 ]` (cluster absent : contexte résiduel ou `cluster-disparu`) :
        - Calculer `others="$(platform_owner_other_mca_platforms "$name" "$MCA_DESTROY_CLUSTERS" || true)"`.
        - Si `[ -n "$others" ]` : `export MCA_TEARDOWN_RESIDUAL_ONLY=1 MCA_TEARDOWN_OTHER_PLATFORMS="$others"`.
        - Retourner `0`.
     5. Si `[ "$MCA_DESTROY_CLUSTER_PRESENT" = 1 ]` (cluster présent, arrêté / API injoignable) :
        - Si `[ -f "$receipt_file" ]` (déjà vérifié concordant à l’étape 1 et sans autre dossier propriétaire à l’étape 2) : retourner `0` (option 1.1).
        - Sinon (reçu absent) : `platform_owner_error "cluster $name présent (arrêté ou API injoignable) et reçu local absent : propriété impossible à vérifier. Relancez depuis son dossier d'installation, ou vérifiez sa propriété avec CONFIRM_ADOPT=$name bin/mca-init-day0-kiac_mca.sh --adopt-platform puis relancez la désinstallation"`, retourner `2`.

6. **Mettre à jour `platform_owner_guard` (lignes 217–231) :**
   - Classer `mca-init-day0-kiac_mca.sh:--destroy`, `mca-init-day0-kiac_mca.sh:--teardown` et `teardown_mca.sh` (hors `--check`) en `mode=destroy`.

### 3.2 `bin/teardown_mca.sh`

1. **Ligne 311 :** remplacer `platform_owner_check mutate || exit 2` par `platform_owner_check destroy || exit 2`.
2. **Helper de détection de chemin privé pour la clé oMLX :**
   - Ajouter une fonction `chemin_dans_racine <chemin>` qui résout le dossier parent avec `cd -P` et retourne `0` si `<chemin>` est dans `$RACINE` (clé privée du dossier), `1` sinon (ex. `~/.omlx/api_key`, partagé sur le Mac).
3. **Protection des ressources partagées quand `MCA_TEARDOWN_RESIDUAL_ONLY=1` (option 2.1) :**
   - Dans `effacer_fichiers_propres_a_mca` (lignes 155–162) : si `[ "${MCA_TEARDOWN_RESIDUAL_ONLY:-0}" = "1" ]`, `[ "$T" = cle ]` et `! chemin_dans_racine "$F"`, ne pas effacer `$F` et afficher : `Conservé : $F (clé oMLX partagée ; autre(s) plateforme(s) MCA sur ce Mac : ${MCA_TEARDOWN_OTHER_PLATFORMS:-autre})`.
   - Dans la purge d’images (lignes 343–351) : si `[ "$PURGE_IMAGES" -eq 1 ] && [ "${MCA_TEARDOWN_RESIDUAL_ONLY:-0}" = "1" ]`, ne pas appeler `container image delete` et afficher : `Images de MCA du moteur container conservées (nettoyage résiduel ; autre(s) plateforme(s) MCA sur ce Mac : ${MCA_TEARDOWN_OTHER_PLATFORMS:-autre}).`
   - En fin de script (lignes 354–359) : si `[ "${MCA_TEARDOWN_RESIDUAL_ONLY:-0}" = "1" ] && [ -z "${MCA_FOLDER_HOSTS_FILE:-}" ]`, ne pas basculer `RC=1` ni afficher `SAUF $HOSTS_FILE` ; afficher : `✔ Résidus locaux de '$CLUSTER_NAME' nettoyés (ressources partagées du Mac conservées pour : ${MCA_TEARDOWN_OTHER_PLATFORMS:-autre}).` (ou avertissement seulement si un fichier local a échoué, `RC=1`).
4. **Essai à blanc `--check` (`inventaire_a_enlever`, lignes 164–198) :**
   - Sans jamais démarrer le moteur `container`, si le moteur répond et que la cible est absente (`kiac` répond sans la cible, ou `kiac` absent et aucun nœud `container`) et qu’une autre plateforme MCA existe (`platform_owner_other_mca_platforms`), annoncer explicitement que le mode résiduel protégé s’appliquera (seuls contexte et fichiers locaux supprimés ; `/etc/hosts` partagé, clé globale oMLX et images du moteur conservés).

### 3.3 `bin/mca-init-day0-kiac_mca.sh` (`MODE="destroy"`, lignes 5750–5815)

1. **Ordre des garde-fous (lignes 5761–5764) :**
   - Exécuter `platform_owner_check destroy || exit 2` **avant** `lan_tunnel_remove || true`.
2. **Suppression du reçu local après succès (ligne 5805) :**
   - Après confirmation que le cluster est supprimé (ou absent) et `forget_context`, supprimer également `"$(platform_owner_receipt)"` dans le `rm -f` :
     ```bash
     rm -f "$SECRETS_DIR/woodpecker-token.txt" "$SECRETS_DIR/sonar-token.txt" "$MCA_ETAT_FICHIER" "$(platform_owner_receipt)"
     ```
   - Ne jamais le supprimer avant la vérification post-`kiac delete cluster` / post-`container rm -f` : en cas d’échec de suppression, le reçu reste intact.
3. **Protection de `/etc/hosts` partagé en mode résiduel (lignes 5807–5813) :**
   - Si `[ "${MCA_TEARDOWN_RESIDUAL_ONLY:-0}" = "1" ] && [ -z "${MCA_FOLDER_HOSTS_FILE:-}" ]` :
     - Ne pas appeler `mac_hosts_retirer` ; afficher `  Lignes MCA de $MAC_HOSTS_FILE conservées (nettoyage résiduel ; autre(s) plateforme(s) MCA sur ce Mac : ${MCA_TEARDOWN_OTHER_PLATFORMS:-autre}).`
     - Afficher `ok "Résidus locaux de '$CLUSTER_NAME' nettoyés (ressources partagées du Mac conservées)."`

### 3.4 Tests automatisés à écrire en premier (TDD)

1. **Dans `code/tests/test_platform_owner.sh` :**
   - `platform_owner_error` : aucun message hors « autre dossier propriétaire » ne contient `Relancez depuis le dossier indiqué`.
   - `platform_owner_check destroy` :
     - API joignable d’un autre dossier → refus code `2`, zéro effet (`[ ! -s "$T/effects" ]`), cite le vrai dossier propriétaire.
     - API injoignable + reçu local incohérent → refus code `2`, moteur non démarré.
     - API injoignable + autre dossier voisin portant un reçu pour le même cluster → refus code `2`, cite ce dossier, moteur non démarré.
     - API injoignable + moteur arrêté qui ne démarre pas → refus code `2`, message mentionnant `container system start` / `kiac doctor --fix`.
     - API injoignable + moteur démarré mais `kiac` muet → refus code `2`, message mentionnant `kiac doctor --fix`.
     - API injoignable + cluster absent de `kiac` + reçu absent + aucune autre plateforme → succès code `0`, `MCA_TEARDOWN_RESIDUAL_ONLY=0`.
     - API injoignable + cluster absent de `kiac` + reçu absent + autre plateforme MCA (`mca-studio2` dans `kiac` ou dossier voisin) → succès code `0`, `MCA_TEARDOWN_RESIDUAL_ONLY=1`, `MCA_TEARDOWN_OTHER_PLATFORMS` contient `mca-studio2`.
     - API injoignable + cluster absent de `kiac` + reçu local concordant (`cluster-disparu`) → succès code `0`.
     - API injoignable + cluster présent (arrêté) + reçu local concordant → succès code `0`, `MCA_TEARDOWN_RESIDUAL_ONLY=0`.
     - API injoignable + cluster présent (arrêté) + reçu absent → refus code `2`, message citant `CONFIRM_ADOPT=<nom> bin/mca-init-day0-kiac_mca.sh --adopt-platform`.
   - Vérification que `platform_owner_check mutate` garde son refus existant quand l’API est injoignable.

2. **Dans `code/tests/test_confirmations_destruction.sh` :**
   - Ajouter un drapeau `$TMP/api-injoignable` dans le faux `kubectl` (qui fait échouer `get configmap mca-installation` avec code `1` tout en gardant `config get-contexts -o name` actif) et couvrir bout-en-bout `teardown_mca.sh` et `mca-init-day0-kiac_mca.sh --destroy` :
     - Contexte résiduel (`api-injoignable`, `moteur-arrete`, cluster absent, reçu absent, aucune autre plateforme) : le moteur démarre, `kiac get clusters` est lu, contexte et jetons supprimés, code `0`.
     - Contexte résiduel en coexistence (`api-injoignable`, `moteur-arrete`, cluster absent, reçu absent, autre plateforme `mca-studio2` présente, `--purge-images`) : contexte et `mca.secrets.env` supprimés, mais `$TMP/hosts`, la clé oMLX partagée (`$HOME/.omlx/api_key`) et les images du moteur (`container image delete` jamais appelé) sont **intacts**, code `0`.
     - `cluster-disparu` (`api-injoignable`, reçu concordant présent, cluster absent) : nettoyage réussi et `.local/state/platform-installation.json` supprimé, code `0`.
     - Cluster présent arrêté + reçu concordant (`api-injoignable`, `moteur-arrete`, cluster présent, reçu concordant) : moteur démarré, `kiac delete cluster` exécuté, reçu supprimé, code `0`.
     - Cluster présent arrêté + reçu absent (`api-injoignable`, `moteur-arrete`, cluster présent, reçu absent) : refus code `2`, aucun `kiac delete`, `intact` vrai, message `--adopt-platform` et pas `Relancez depuis le dossier indiqué`.
     - Échec de `kiac delete cluster` avec reçu concordant : code non nul, reçu local `.local/state/platform-installation.json` **conservé**.
     - `teardown_mca.sh --check` moteur arrêté : ne démarre toujours pas le moteur.

3. **Commandes de contrôle du lot 1 :**
   ```bash
   bash code/tests/test_platform_owner.sh
   bash code/tests/test_platform_folder.sh
   bash code/tests/test_confirmations_destruction.sh
   bash code/tests/test_gitops_remove.sh
   shellcheck code/mca/tools/platform_folder.sh bin/teardown_mca.sh bin/mca-init-day0-kiac_mca.sh code/tests/test_platform_owner.sh code/tests/test_confirmations_destruction.sh
   python3 code/mca/tools/check_project_rules.py
   ```

### 3.5 Documentation (au même commit que le code)

- `docs/manuals/administrator/teardown.md` : expliquer le contrôle d’inventaire avant suppression (moteur `container` démarré si besoin), le cas contexte résiduel / cluster disparu, la conservation des ressources partagées quand une autre plateforme MCA existe sur le Mac, la suppression du reçu local, et le refus guidé si un cluster existe sans reçu ou si l’inventaire est indisponible.
- `docs/manuals/commands/all-commands.md` : mettre à jour les paragraphes descriptifs de §2.9 (`--destroy`) et §5.1 (`teardown_mca.sh`), sans toucher aux tableaux récapitulatifs (fichier lu par les tests de catalogue de la console).

## 4. Preuve réelle sur banc (Lot 2, soumise à accord explicite)

Une fois le Lot 1 validé sur la branche `mca-383-teardown-ownership-inventory` :

- Banc : `MacStudio2`, dossier `/Users/fire/code/projects/arm/mca` (cible `mca-cluster`, contexte résiduel `mca-cluster-context`, moteur `container` arrêté, coexistence avec `mca-studio2` dans `/Users/fire/code/projects/arm/mca-studio2`).
- Vérification avant : relever les contextes `kubectl`, `/etc/hosts` (lignes `.local`), présence de `~/.omlx/api_key` (`test -s`, sans jamais lire le contenu) et état du reçu dans `../mca-studio2/`.
- Essai réel : exécuter `bin/teardown_mca.sh --check`, puis (sur accord explicite) `bin/teardown_mca.sh --purge-images` (ou depuis la console) depuis la version corrigée.
- Vérification après :
  - code retour `0` ;
  - `mca-cluster-context` retiré de `kubectl config get-contexts` ;
  - `mca-studio2-context`, les 4 lignes `.local` de `/etc/hosts`, `~/.omlx/api_key` et les images du moteur `container` sont intacts ;
  - la console dans `/Users/fire/code/projects/arm/mca` affiche `aucun-cluster` ;
  - moteur `container` remis dans son état initial (arrêté) en fin d’essai (`AGENTS.md` §2).
- Avant clôture et fusion (après accord de l’utilisateur) : contrôle complet `bin/check_all.sh` sur le clone de vérification.
