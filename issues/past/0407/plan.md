# Plan d'exécution — MCA-407

Plan détaillé pour mettre à jour les cinq documents Markdown et le comparatif réseau Draw.io de `docs/architecture/`, en suivant la conception validée dans `design.md` et le relevé factuel de `research.md`.

## 1. Prérequis et règles d'exécution

- **Branche dédiée** : `mca-407-architecture-docs`, créée depuis `main` uniquement après accord explicite de l'utilisateur pour l'exécution (règles n° 1, 3 et 6 d'`AGENTS.md`).
- **Passage du ticket** : déplacement `issues/future/0407/` → `issues/present/0407/` dans un commit dédié sur `main` (seul le déplacement, aucune écriture simultanée : `PROJECT_RULES.md` §4.1), puis pose de l'étiquette `in progress` sur `main` ; toute l'implémentation documentaire vit ensuite sur la branche `mca-407-architecture-docs`.
- **Contrainte de code (`docs/architecture/controller.md`)** : document lu par `code/tests/test_controleur_doc.py` et inclus dans l'empreinte des sources de `code/mca/acceptance/gitops.sh`. Les sections `## 2.4 Catalogue des routes` (titre exact, phrase `23 routes HTTP`, lignes numérotées du tableau) et `## 2.6 États d'une tâche` (titre exact, déclarations `state "<etat>" as ...`) doivent rester strictement reconnues par le test. Le contrôle complet `bin/check_all.sh` est requis avant validation finale et fusion (`AGENTS.md` §3).
- **Fichiers hors périmètre** : ne toucher à aucun fichier hors de `docs/architecture/`, `README.md` (lien vers le comparatif Draw.io uniquement) et le suivi d'`MCA-407` sur `main`. Ne jamais toucher au dossier préexistant `docs/models/` ni à `docs/model-perfs.md`.
- **Règles de rédaction** : français, état présent uniquement (sans journal daté), aucun chemin `issues/<temps>/…`, aucune ancienne référence, aucune fuite de secret, un lien et un résumé plutôt qu'une copie (`PROJECT_RULES.md` §5, §8, §9).

---

## 2. Découpage en lots

| Lot | Fichiers touchés (sur `mca-407-architecture-docs`) | Objet | Contrôles en fin de lot |
|---|---|---|---|
| **Lot 1** | `docs/architecture/options/k3d-vs-kiac-entry-network.drawio` (renommé depuis `diagrams/mca-entry-network.drawio`), `README.md`, `docs/architecture/overview.md`, `docs/architecture/workers.md` | Déplacer/corriger le comparatif K3D vs `kiac`, refondre la porte d'entrée globale (`overview.md`) et l'isolation des workers (`workers.md`) avec schémas numérotés et légendes | Validation XML du `.drawio`, vérification des ancres et des blocs Mermaid, `check_project_rules.py` (0 écart sur nos fichiers) |
| **Lot 2** | `docs/architecture/gitops.md`, `docs/architecture/inventory.md` | Refondre la gouvernance MCA GitOps (dont nouveau schéma réseau 2 Mac LAN) et la carte technique du dépôt avec schémas numérotés, légendes et corrections factuelles | Vérification des ancres et des blocs Mermaid, `check_project_rules.py` (0 écart sur nos fichiers) |
| **Lot 3** | `docs/architecture/controller.md` | Ajouter le schéma fonctionnel §1.1, refondre le schéma technique §2.2 en flux numérotés + légende, corriger tous les écarts factuels en préservant §2.4 et §2.6, puis exécuter la validation complète | `python3 code/tests/test_controleur_doc.py`, vérification de tous les blocs Mermaid, `check_project_rules.py`, puis `bin/check_all.sh` complet |

---

## 3. Détail des travaux par lot

### 3.1 Lot 1 — Comparatif K3D vs `kiac`, `overview.md` et `workers.md`

1. **Comparatif réseau K3D vs `kiac`** :
   - Déplacer par `git mv docs/architecture/diagrams/mca-entry-network.drawio docs/architecture/options/k3d-vs-kiac-entry-network.drawio` (vérifier la disparition de `docs/architecture/diagrams/`).
   - Corriger les textes XML du `.drawio` sans casser la mise en page côte à côte :
     - **K3D** : citer `legacy/mca-init-day0.sh`, préciser le relais par le conteneur `k3d-<cluster>-serverlb` (`@loadbalancer`) et que l'usage d'`Ingress` était le choix historique du script.
     - **`kiac`** : citer `bin/mca-init-day0-kiac_mca.sh`, remplacer « IP du Nœud Worker » par « IP LoadBalancer Traefik (`TRAEFIK_LB_IP`, renouvelée au redémarrage) », ajouter le rôle du DaemonSet `mca-node-hosts` (résolution `forgejo.local` pour `containerd`/nœuds), préciser le rôle limité de `/etc/hosts` (navigateur/plateforme principale ; scripts en `--resolve`), et ajouter une note sur la seconde Gateway dédiée `mca-lan` (port `30080`) + tunnel SSH (`30090`) en mode 2 Mac.
   - Mettre à jour le lien de `README.md` (ligne 139) vers `docs/architecture/options/k3d-vs-kiac-entry-network.drawio`.
   - Vérifier la validité XML : `python3 -c 'import xml.etree.ElementTree as ET; ET.parse("docs/architecture/options/k3d-vs-kiac-entry-network.drawio"); print("XML OK")'`.

2. **Refonte de `docs/architecture/overview.md`** :
   - Phrase d'objet en tête, suivie immédiatement du **Schéma 1 — Vue d'ensemble des composants et circuit nominal d'une PR** (remplace les deux schémas redondants du bas) :
     - Regroupe Mac hôte (`Console & Scripts`, `oMLX`) et Cluster `kiac` (`Traefik Gateway`, `Forgejo` [dépôts applicatifs, `apps-gitops`, `infra-gitops`, `platform-values`], `Woodpecker + mca-ci`, `mca-controller` + `PVC`, `Renovate`, `SonarQube`, `Argo CD`, `mca-workers` [Repair / UI], `preview-*` et `<projet>-prod`).
     - Numérote le circuit nominal PR de **`1` à `10`** (flèches pleines) et les 3 circuits parallèles **`A`** (réparation IA), **`B`** (gouvernance MCA GitOps), **`C`** (surveillance 6 h OSV) en pointillés.
     - Place juste en dessous la **légende explicative `1` à `10` et `A`/`B`/`C`** avec liens d'ancres vers les sections détaillées.
   - **Schéma 2 — Circuit réseau d'entrée (1 Mac et 2 Mac en LAN)** en Mermaid, numéroté **`1` à `6`** + légende + renvoi explicite vers `docs/architecture/options/k3d-vs-kiac-entry-network.drawio`.
   - Sections détaillées alignées sur les noms exacts des composants des schémas :
     - *Composants* (tableau 1-pour-1 avec le Schéma 1 et liens vers `controller.md`, `gitops.md`, `workers.md`, `inventory.md`) ;
     - *Chaîne de validation d'une PR* (calée sur `1` à `10`, ordre réel `candidate-policy → security/OSV → install → regression → sonar → build → preview → ui → evidence → result`) ;
     - *Politique de décision* et *Information systématique* ;
     - *Sécurité et isolation* (renvoi vers `workers.md`) ;
     - *Console interactive et base de failles gardée* : corriger à **48 entrées** (1 démonstration publique `quick-start-mcs-public`, 10 recettes rapides, 37 scénarios) et aérer en sous-listes ;
     - *Exploitation* : ajouter `bin/switch_mca.sh`, `bin/pace_mca.sh`, `platform_mca.sh diagnose`/`fleet`, options `--governance-*` et `--lan-check` ;
     - *Limites connues et décisions techniques* : retirer les formulations de journal daté tout en gardant les faits techniques utiles à l'état présent.

3. **Refonte de `docs/architecture/workers.md`** :
   - Schéma unique remanié distinguant les deux profils (`worker-kind: repair` et `worker-kind: ui`) dans `mca-workers`, avec **circuit nominal numéroté `1` à `5`** (`1` `netpol-gate` vérifie le blocage API K8s → `2` tâche/archive auprès d'`mca-controller:8000` → `3` DNS + inférence `oMLX` → `4a` Internet `80/443` hors plages privées pour `repair` **ou** `4b` préproduction `preview-*:3000` pour `ui` [`ui-preview-egress`] → `5` envoi du rapport au contrôleur) et blocages explicites `default-deny` (`✗`).
   - Légende numérotée `1` à `5` juste dessous, suivie des sections courtes en miroir : *Durcissement du pod et quotas* (`restricted`, `ResourceQuota` 6 pods / 6 CPU / 12 Gi, `LimitRange`), *Tableau des 4 NetworkPolicies* (exactement calé sur `code/gitops/infra-gitops/mca/governance/templates/networkpolicies.yaml`), *Fenêtre de démarrage (`netpol-gate`)* et *Exceptions d'infrastructure* (`mca-node-registry`, `mca-node-hosts`).

4. **Commit et push du Lot 1** sur `mca-407-architecture-docs` (`MCA-407 : mettre à jour overview, workers et comparatif K3D/kiac`).

---

### 3.2 Lot 2 — `gitops.md` et `inventory.md`

1. **Refonte de `docs/architecture/gitops.md`** :
   - **Schéma 1 — Gouvernance partagée vs valeurs propres** (`flowchart LR` numéroté **`1` à `6`**) + légende `1` à `6` reliée aux paragraphes explicatifs (PR `infra-check`, `main` du master, suivi des deux Argo CD, fusion avec `platform-values`, limites de portée).
   - **Schéma 2 — Circuit réseau à deux Mac en LAN** (nouveau `flowchart LR` numéroté **`1` à `5`**) : `MCA_LAN_COMPUTERS` (4 Mac : `FastBookPro`, `MacStudio1`, `MacStudio2`, `MacStudio3`), Mac slave + tunnel SSH (`MCA_LAN_TUNNEL_PORT`, 30090) → Bonjour/Tailscale du Mac master → port `MCA_LAN_PORT` (`30080`) → Gateway dédiée `mca-lan` (lecture seule sur `infra-gitops`, branche `main`, `quality-gate.yaml`) ; mention de la bascule `bin/switch_mca.sh` ; légende `1` à `5` remplaçant le pavé dense.
   - Conserver les 3 `sequenceDiagram` (déjà numérotés) et les 3 `stateDiagram-v2`, en ajoutant des repères courts reliant le texte aux étapes/états.
   - **Schéma 3 — Préparation du peer de test** (`flowchart TD` numéroté **`1` à `6`**) + légende `1` à `6` reliée à des sous-sections courtes (identité et marqueurs, nommage et port `30080+n`, empreinte Git, reprise par phases).
   - Compléter la liste des scénarios de recette MCA GitOps (ajouter les variantes rapides `-rapide` et administrateur `-admin`).

2. **Refonte de `docs/architecture/inventory.md`** :
   - Corriger l'ordre du résumé pipeline en tête (`candidate-policy → security OSV → install → regression → ...`).
   - **Schéma 1 — Carte du dépôt et flux de construction / déploiement** (`flowchart LR` numéroté **`1` à `7`** : `config/` → `bin/` → `code/images/` → contrôleur/cœur/workers → `code/gitops/` → démo/recette → `code/tests/` et `bin/check_all.sh`) + **légende `1` à `7`** renvoyant à **7 sous-tables thématiques** remplaçant le tableau unique de 45 lignes.
   - Corrections factuelles dans les sous-tables :
     - `bin/check_all.sh` : **25 suites** `code/tests/test_*.sh` ;
     - `config/projects.yaml` : modèle initial à l'installation (en service : `infra-gitops` `mca/governance/files/projects.yaml`) ;
     - ajouts manquants : `code/mca/acceptance/demo-mcs-public/`, pilotes UI/MCS (`mcs_public_driver.js`, `mcs_ui_driver.js`, `mcs_ui_proof.py`, `ui_quickstart.py`, `ui_candidate.py`, `ui_driver.js`, `ui_bench.sh`, `ui_governance.sh`), outils (`carte_des_tests.py`, `relever_tests.py`, `console_venv.sh`), `code/mca/console/scenarios/` (11 scénarios TOML).
   - **Schéma 2 — Repérage des fichiers d'identité et de verrouillage d'une plateforme** (`flowchart LR` numéroté **`1` à `4`** : `.local/fast.env`, reçu `.local/state/platform-installation.json`, trace Kubernetes `mca-installation`, réservation/verrou du peer `.local/state/gitops-test.json` + `.lock`) + légende `1` à `4` et restructuration allégée des explications techniques internes avec renvoi vers `gitops.md`.

3. **Commit et push du Lot 2** sur `mca-407-architecture-docs` (`MCA-407 : mettre à jour gitops.md et inventory.md avec flux numérotés`).

---

### 3.3 Lot 3 — `controller.md` (document lu par le code) et validation globale

1. **Partie 1 — Fonctionnelle (`docs/architecture/controller.md`)** :
   - Corriger l'en-tête : `docs/manuals/administrator/business-rules.md` (**R1 à R19**).
   - Ajouter en tête du §1.1 un **Schéma fonctionnel de synthèse (numéroté `1` à `7`)** montrant « qui exécute, qui décide » (ouverture PR → pipeline dicté → contrôles → réparation IA éventuelle → préproduction → fusion et production → surveillance 6 h), avec légende `1` à `7` renvoyant vers §1.3, §1.5 et §2.7.
   - Relier chaque scénario raconté du §1.5 (scénarios A à G) au lien d'ancre direct de son diagramme de séquence au §2.7.
   - Nettoyer l'instantané daté du 28/10/2026 au §1.6.1 (« 56 archives, 856 Ko… ») tout en gardant les ordres de grandeur et la règle de suppression par `forget-project` (`MCA-340`).

2. **Partie 2 — Technique (`docs/architecture/controller.md`)** :
   - §2.1 (*Variables d'environnement*) : ajouter les variables lues par `code/mca_controller.py` absentes du tableau (`LOCK_REFRESH_BRANCH`, `LOCK_REFRESH_RETRY_SECONDS`, `OSV_API_URL`, `WOODPECKER_SIGNATURE_KEY_FILE`, URLs internes `FORGEJO_API` / `FORGEJO_GIT` / `FORGEJO_PUBLIC` / `WOODPECKER_API`, `SONAR_POLL_SECONDS`).
   - **§2.2 (*Schéma d'architecture*)** : remplacer le graphe à 19 flèches non numérotées par un graphe clarifié en trois familles de flux numérotés :
     - Circuit nominal PR (`1` à `8`) ;
     - Circuit réparation et inspection IA (`R1` à `R3`) ;
     - Surveillance, gouvernance et administration (`S1` à `S4`) ;
     - Suivi immédiatement de la **légende numérotée** reliant chaque composant et chaque flèche aux §§2.3, 2.4, 2.5, 2.7, 2.8 et 2.10.
   - Corriger la phrase sous §2.2 : préciser qu'Argo CD applique `apps-gitops` (déploiements applicatifs) **et** `infra-gitops` (gouvernance commune).
   - **Préserver strictement** `## 2.4 Catalogue des routes` (titre, phrase `23 routes HTTP`, tableau numéroté) et `## 2.6 États d'une tâche` (titre, déclarations `state "..." as ...`).
   - §2.8 (*Boucle de réconciliation*) : supprimer l'ancienne étape 3 barrée, renuméroter proprement de `1` à `13` selon l'ordre exact de `reconcile_once()` dans `code/mca_controller.py`, intégrer `resume_ui_restart` en tête de la boucle sur les tâches et `failure_retry` à sa place exacte dans la liste.
   - §2.10 (*Sécurité / RBAC*) : corriger la portée `mca-system` pour indiquer que les rôles RBAC sont portés par le graphique de gouvernance (`code/gitops/infra-gitops/mca/governance/templates/rbac.yaml`) appliqué par Argo CD.
   - §2.13 et *Annexe* : retirer les constats déjà réglés (`MCA-340`, `MCA-332`) et l'instantané daté du 28/10/2026 ; conserver les points d'attention ouverts toujours vrais (ex. jeton d'API partagé) et la méthode de vérification reproductible.

3. **Vérifications obligatoires de fin de Lot 3** :
   - `python3 code/tests/test_controleur_doc.py` → `Ran 5 tests` / `OK`.
   - Validation syntaxique / rendu de tous les blocs Mermaid des cinq fichiers `docs/architecture/*.md` (script de contrôle des blocs + rendu `mermaid-cli` dans un dossier jetable `/tmp` nettoyé ensuite, ou parseur Mermaid si hors-ligne, noté au fil).
   - `python3 code/mca/tools/check_project_rules.py` → 0 écart sur tous les fichiers touchés par `MCA-407`.
   - Contrôle complet hors cluster (`AGENTS.md` §3, requis car `controller.md` est traité comme du code) :
     ```bash
     L=$(mktemp /tmp/check.XXXXXX); bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran " "$L"
     ```
     Attendu : `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS` (note : si le répertoire local contient encore des fichiers non suivis dans `docs/models/` hors périmètre, rejouer `bin/check_all.sh` depuis un clone propre `/tmp/mca-407-check` de la branche `mca-407-architecture-docs` pour obtenir un verdict propre, puis effacer le clone `/tmp/mca-407-check`).
   - Commit et push du Lot 3 sur `mca-407-architecture-docs` (`MCA-407 : refondre controller.md avec schémas numérotés et légendes`).

---

## 4. Clôture et fusion (après validation du superviseur)

- Aucune fusion (`git merge`) sans l'accord explicite de l'utilisateur (`AGENTS.md` §1).
- Une fois les trois lots vérifiés et `bin/check_all.sh` vert :
  - proposer la commande de fusion de `mca-407-architecture-docs` dans `main` ;
  - après fusion accordée : supprimer la branche locale et distante `mca-407-architecture-docs`, cocher les cases d'`issue.md`, retirer `in progress`, puis déplacer `issues/present/0407/` vers `issues/past/0407/` dans un commit dédié sur `main` et pousser.
