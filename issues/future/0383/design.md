# Conception — MCA-383 : contrôle de propriété et inventaire vérifiable à la désinstallation

Ce document fixe le comportement fonctionnel et technique attendu pour la désinstallation (`bin/teardown_mca.sh`, `bin/mca-init-day0-kiac_mca.sh --destroy`, `bin/reset_mca.sh platform` et geste « Désinstaller » de la console), ainsi que les décisions d’arbitrage actées par l’utilisateur.

## 1. Présentation fonctionnelle

### 1.1 De quoi parle-t-on fonctionnellement ?
Du geste **« Désinstaller »** (console et ligne de commande) qui supprime la plateforme associée au dossier courant et nettoie ses traces sur le Mac, tout en empêchant un dossier de détruire par erreur la plateforme d’un autre dossier ou de perturber une autre plateforme MCA installée sur le même Mac.

### 1.2 Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?
- **Ce qui fonctionne déjà :** lorsque le cluster est allumé et répond, sa trace interne est relue ; la désinstallation réussit si le dossier courant en est propriétaire et refuse en indiquant le bon dossier sinon. Lorsqu’il n’y a plus aucun contexte Kubernetes et aucun cluster du même nom, le nettoyage passe.
- **Problème A (contexte résiduel / moteur arrêté) :** quand le reçu local est absent, qu’un contexte Kubernetes résiduel existe encore et que le cluster ne répond pas (moteur `container` arrêté ou cluster inexistant), la désinstallation refuse en code 2 avant de démarrer le moteur et sans vérifier l’inventaire, en renvoyant l’utilisateur au dossier courant.
- **Problème B (cluster arrêté ou disparu avec reçu local valide) :** la désinstallation impose de démarrer d’abord toute la plateforme (`bin/platform_mca.sh start`), ce qui prend plusieurs minutes pour un cluster arrêté et est impossible pour un cluster disparu ou cassé.
- **Problème C (coexistence sur un même Mac) :** lorsqu’un dossier nettoie un simple contexte résiduel alors qu’une autre plateforme MCA existe sur le même Mac (cas de `MacStudio2` avec `mca/` et `mca-studio2/`), supprimer `/etc/hosts`, la clé globale `~/.omlx/api_key` et les images du moteur `container` perturbe l’autre plateforme.
- **Problème D (défauts connexes) :** le reçu local `.local/state/platform-installation.json` n’est jamais supprimé après une désinstallation réussie, `lan_tunnel_remove` est appelé avant le contrôle de propriété, et tous les messages de refus ajoutent à tort *« Relancez depuis le dossier indiqué »*.

### 1.3 Quel problème veut-on résoudre ?
Permettre de terminer proprement la désinstallation ou le nettoyage dès que la cible est vérifiée (soit par sa trace Kubernetes, soit par l’inventaire réel et un reçu concordant, soit parce qu’aucun cluster n’existe plus), conserver un refus strict avant toute suppression dès que l’inventaire est indisponible ou que la propriété d’un cluster existant reste incertaine, protéger les ressources partagées du Mac en présence d’une autre plateforme MCA, et donner dans chaque cas une marche à suivre exacte.

### 1.4 Réponses fonctionnelles retenues
L’utilisateur a tranché le 2026-11-21 les trois questions d’arbitrage (§3) en faveur des options **1.1**, **2.1** et **3.1**.

## 2. Matrice complète des états à la désinstallation

Le mode dédié `destroy` de `platform_owner_check` s’exécute **après** confirmation explicite du nom du cluster (`CONFIRM_DESTROY` ou saisie au clavier) et **avant** tout effet (y compris `lan_tunnel_remove`, transaction GitOps et toute suppression).

| # | API Kubernetes (`KUBE_CONTEXT`) | Reçu local | Autre dossier revendique ce même nom ? | Inventaire (`kiac` / `container`) | Cluster / VM cible présent ? | Autre plateforme MCA sur ce Mac ? | Décision et code | Comportement concret et message |
|---|---|---|---|---|---|---|---|---|
| 1 | Joignable, trace concordante (et reçu absent ou même `installation_id`) | Absent ou concordant | Non vérifié (l’API fait foi) | — | Oui | Indifférent | **Autorisé (0)** | Désinstallation normale complète ; suppression du reçu local après suppression du cluster. |
| 2 | Joignable, trace d’un autre dossier `/autre` | Indifférent | — | — | Oui | — | **Refus (2)** | Aucun effet (moteur non touché). Message : `installée depuis /autre ; relancez depuis /autre`. |
| 3 | Joignable, trace concordante mais reçu local avec autre `installation_id`, ou trace absente malgré reçu présent | Présent incohérent / orphelin | — | — | Oui | — | **Refus (2)** | Aucun effet. Message précis sur l’incohérence, sans « Relancez depuis le dossier indiqué ». |
| 4 | Joignable, sans trace (plateforme historique) | Absent | — | — | Oui | Indifférent | **Autorisé (0)** | Comportement historique conservé : désinstallation complète. |
| 5 | Injoignable | Présent mais **invalide ou d’un autre dossier/nom** | — | Non démarré | — | — | **Refus (2)** | Aucun effet (moteur non démarré). Message : reçu local incohérent ; vérifier le dossier d’installation. |
| 6 | Injoignable | Absent ou concordant | **Oui** (`/autre`) | Non démarré | — | — | **Refus (2)** | Aucun effet (moteur non démarré). Message : `plateforme <nom> rattachée au dossier /autre ; relancez depuis /autre`. |
| 7 | Injoignable | Absent ou concordant | Non | **Indisponible** (moteur `container` ne démarre pas ou `kiac` muet) | Inconnu | — | **Refus (2)** | Aucune suppression. Message précis : cause (moteur arrêté / `kiac` muet) + commande de réparation (`container system start`, `kiac doctor --fix`). |
| 8 | Injoignable | Absent ou concordant | Non | **Vérifié** (moteur démarré si besoin) | **Absent** (ni cluster dans `kiac` ni VM exacte `kiac-<nom>-*`) | **Non** | **Autorisé (0)** | Nettoyage complet (contextes `kubectl`, jetons, état, reçu local éventuel, `.local/test-tmp`, fichiers propres, `/etc/hosts`, purge d’images si `--purge-images`). |
| 9 | Injoignable | Absent ou concordant | Non | **Vérifié** (moteur démarré si besoin) | **Absent** (contexte résiduel ou `cluster-disparu`) | **Oui** (`<autres>`) | **Autorisé (0), mode résiduel protégé** (`MCA_TEARDOWN_RESIDUAL_ONLY=1`) | Nettoyage des seuls éléments propres à la cible (contextes `kubectl`, jetons, état, reçu local éventuel, `.local/test-tmp`, `.local/secrets/mca.secrets.env`, profils navigateur/Playwright, clé oMLX et fichier hosts privés s’ils sont propres au dossier). **Conservés** avec message explicite nommant `<autres>` : `/etc/hosts` partagé, clé oMLX hors du dossier courant (`~/.omlx/api_key`), images du moteur `container`. Sortie en code `0`. |
| 10 | Injoignable | **Présent et concordant** | Non | **Vérifié** (moteur démarré si besoin) | **Présent** (arrêté) | Indifférent | **Autorisé (0)** (option 1.1) | Suppression directe du cluster arrêté sans devoir démarrer Kubernetes ; nettoyage habituel puis suppression du reçu local une fois la suppression confirmée par l’inventaire. |
| 11 | Injoignable | **Absent** | Non | **Vérifié** (moteur démarré si besoin) | **Présent** (arrêté) | Indifférent | **Refus (2)** | Aucune suppression (propriété incertaine). Message précis : cluster présent (arrêté / API injoignable) et reçu absent → relancer depuis son dossier d’installation, ou vérifier la propriété avec `CONFIRM_ADOPT=<nom> bin/mca-init-day0-kiac_mca.sh --adopt-platform` puis relancer la désinstallation. |

### Cas particulier : sans `kiac` ni `container`
- Si `kiac` est absent mais `container` est présent : l’inventaire vérifiable est la liste exacte des VM `container list -a -q` filtrée sur `kiac-<nom>-control-plane` et `kiac-<nom>-worker-[0-9]+` (même règle que le Day-0).
- Si ni `kiac` ni `container` ne sont installés sur le Mac : aucun cluster ni VM ne peut exister → cas #8 ou #9 selon les reçus d’autres dossiers voisins.

### Cas particulier : mode lecture seule (`bin/teardown_mca.sh --check`)
- `--check` ne démarre **jamais** le moteur `container` (invariance de lecture seule prouvée par `test_confirmations_destruction.sh`).
- Lorsque le moteur est arrêté, `--check` continue d’annoncer que la désinstallation démarrera le moteur pour vérifier l’inventaire (désormais vrai).
- Lorsque le moteur tourne et que la cible est absente en présence d’une autre plateforme MCA sur le Mac, `--check` reflète la conservation des ressources partagées (`/etc/hosts`, clé globale oMLX, images moteur).

### Invariants de sécurité conservés
- `platform_owner_check mutate`, `start`, `read` et `install` gardent exactement leurs garanties actuelles (aucune régression sur `test_platform_owner.sh`).
- Aucune suppression (cluster, VM, contexte, jeton, état, reçu, `/etc/hosts`, tunnel LAN) n’a lieu avant la réussite du contrôle de propriété.
- Le reçu local `.local/state/platform-installation.json` n’est supprimé qu’**après** preuve de suppression (ou d’absence confirmée) du cluster ; si `kiac delete cluster` ou `container rm -f` échoue, le reçu reste intact.
- **Hors périmètre assumé :** `etat_releve` dans `bin/platform_mca.sh` n’est pas modifié afin de ne pas perturber la détection `arretee`/`coupure` après redémarrage du Mac ; dès que le contexte résiduel est retiré par `forget_context`, la console bascule naturellement en `aucun-cluster`.

## 3. Arbitrages tranchés (2026-11-21)

### Question 1 — Comportement de la désinstallation quand le cluster cible ne répond pas
- **Situation actuelle :** `platform_owner_check mutate` (appelé dans `bin/teardown_mca.sh` ligne 311 et `bin/mca-init-day0-kiac_mca.sh` ligne 5763) refuse en code 2 avant de démarrer le moteur `container` et sans lire `kiac`, bloquant aussi bien un contexte résiduel qu’un cluster disparu ou arrêté avec reçu concordant.
- **Question :** comment arbitrer entre vérification par l’inventaire réel avec désinstallation directe sur reçu concordant (1.1), démarrage obligatoire de tout cluster présent même avec reçu concordant (1.2), ou maintien du refus avec commandes manuelles (1.3) ? (Critères : sûreté anti-suppression, exploitabilité console, durée.)
- **Options examinées :**
  - **1.1 (Retenue et recommandée) :** inventaire réel après démarrage du moteur `container` si besoin ; nettoyage direct d’une cible absente (contexte résiduel / `cluster-disparu`) ; désinstallation directe d’un cluster arrêté si reçu local concordant et aucun autre dossier ne le revendique ; refus guidé si inventaire indisponible ou cluster présent sans reçu.
    - *Développeurs :* aucun changement de flux PR.
    - *Administrateur :* désinstallation et nettoyage aboutissent en un clic depuis la console ou en CLI en quelques secondes (y compris sur cluster arrêté ou endommagé), sans risque sur un autre dossier.
    - *Applications :* aucun impact sur les autres plateformes.
    - *Coût / réversibilité :* 1 lot code+tests+doc + 1 lot preuve réelle ; réversible.
  - **1.2 :** identique à 1.1 pour l’inventaire et les cibles absentes, mais impose le démarrage complet de tout cluster encore présent (même avec reçu concordant) avant de le détruire.
    - *Administrateur :* 1 à 3 min d’attente inutile sur un cluster arrêté et impasse si le cluster est cassé.
  - **1.3 :** refus conservé avec diagnostic et commandes manuelles.
    - *Administrateur :* ne résout pas la désinstallation depuis la console et ne satisfait pas le 3e attendu.
- **Effet sans décision :** impasse maintenue en console et en CLI.
- **Décision de l’utilisateur :** **Option 1.1**.

### Question 2 — Protection des ressources partagées du Mac en coexistence (nettoyage d’une cible absente)
- **Situation actuelle :** `teardown_mca.sh` et `--destroy` retirent `/etc/hosts`, suppriment `OMLX_API_KEY_FILE` et (avec `--purge-images`, utilisé par la console) purgent les images MCA du moteur `container`, même si une autre plateforme MCA (`mca-studio2` sur `MacStudio2`) existe sur le même Mac.
- **Question :** lors du nettoyage d’une cible déjà absente (contexte résiduel / `cluster-disparu`), faut-il protéger les ressources partagées du Mac lorsqu’une autre plateforme MCA existe sur la machine ? (Critère : sûreté d’exploitation multi-dossiers.)
- **Options examinées :**
  - **2.1 (Retenue et recommandée) :** si la cible est absente et qu’une autre plateforme MCA existe sur ce Mac (inventaire ou reçu voisin), ne nettoyer que les éléments propres à la cible et conserver `/etc/hosts` partagé, la clé oMLX hors du dossier courant et les images du moteur `container`, en nommant l’autre plateforme.
  - **2.2 :** nettoyage complet systématique sans distinguer la coexistence (risque immédiat de casser `mca-studio2` sur `MacStudio2`).
- **Décision de l’utilisateur :** **Option 2.1**.

### Question 3 — Alignement de la branche locale `main` de MacStudio2 sur `origin/main`
- **Situation actuelle :** `main` local était à `3a315fea` (`ahead 1, behind 217` vs `origin/main` `f0f9a277`), `3a315fea` étant déjà intégré dans `origin/main` sous `48ff436f`.
- **Options examinées :** **3.1 (Retenue)** aligner `main` sur `origin/main` sans perte puis rédiger et pousser les spécifications d’MCA-383 sur `main` ; **3.2** laisser `main` local intact.
- **Décision de l’utilisateur :** **Option 3.1** (exécutée avant rédaction des spécifications).
