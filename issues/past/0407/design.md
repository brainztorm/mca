# Conception — Refonte pédagogique et mise à jour de `docs/architecture/`

## 1. Principes de conception retenus

Pour corriger la sensation de « gros blocs de texte d'un côté et quelques schémas déconnectés de l'autre », chaque document d'architecture suivra la même mécanique de lecture :

1. **Lecture du général au particulier (schéma d'abord, détail ensuite)** : chaque page commence par une phrase d'objet, puis immédiatement par un **schéma d'ensemble** montrant les composants réels et leurs **circuits standards numérotés**.
2. **Circuits nominaux numérotés + légende explicative systématique** : tous les diagrammes hors séquences (`flowchart`) numérotent explicitement les étapes du **cas nominal** (`1`, `2`, `3`…) — et, lorsque des circuits parallèles existent (réparation IA, gouvernance GitOps, surveillance), les distinguent visuellement en pointillés avec un préfixe dédié (`R1`–`R4`, `G1`–`G3`, `S1`–`S3`). Juste sous chaque schéma figure une **légende numérotée** (`1 : sert à…`, `2 : sert à…`) avec **des liens cliquables vers les sections détaillées plus bas**.
3. **Correspondance exacte des noms** : les sections détaillées en bas de page reprennent exactement les noms des composants et les numéros d'étapes affichés dans les schémas, afin que le lecteur puisse naviguer dans les deux sens (du schéma vers le détail, ou du détail vers le schéma).
4. **Rôle unique par document, sans doublon** (`PROJECT_RULES.md` §5 et §8) :
   - `overview.md` : **porte d'entrée globale** (tous les composants, circuit nominal d'une PR, réseau actuel 1 Mac / 2 Mac, politique de décision, exploitation, limites) ;
   - `gitops.md` : **gouvernance commune MCA GitOps** (master/slave, réseau 2 Mac LAN, plateforme de test gérée, preuves pas à pas) ;
   - `controller.md` : **référence du contrôleur** (Partie 1 fonctionnelle illustrée, Partie 2 technique avec schéma à flux numérotés, routes, états, séquences, boucle, sécurité) ;
   - `workers.md` : **cloisonnement et circuit des workers IA** (`repair` et `ui`) ;
   - `inventory.md` : **carte du dépôt** (où se trouve chaque brique du code, des scripts, des tests et des fichiers locaux) ;
   - `options/k3d-vs-kiac-entry-network.drawio` : **comparatif d'options d'infrastructure réseau** (K3D vs `kiac`), mis à jour et rangé à part dans `docs/architecture/options/`.
5. **État présent uniquement** : suppression des relevés datés de type journal (octobre 2026) et des écarts déjà résolus ; l'historique reste dans git et dans `issues/past/`.

---

## 2. Organisation détaillée par fichier

### 2.1 `docs/architecture/overview.md` — Porte d'entrée de toute l'architecture

- **En tête — Schéma 1 : Vue d'ensemble des composants et circuit nominal d'une PR** *(remplace les deux schémas redondants du bas)* :
  - Regroupe clairement : **Mac hôte** (`Console & Scripts`, `oMLX`), **Cluster `kiac`** (`Traefik Gateway`, `Forgejo` [dépôts applicatifs + `apps-gitops` + `infra-gitops`], `Woodpecker + mca-ci`, `mca-controller` + `PVC`, `Renovate`, `SonarQube`, `Argo CD`, `mca-workers` [Repair / UI], `preview-*` et `<projet>-prod`).
  - **Circuit nominal d'une PR (flèches pleines `1` à `10`)** :
    1. Ouverture de PR (développeur ou `Renovate`) sur `Forgejo`.
    2. Webhook `Forgejo → Woodpecker`.
    3. Extension signée Ed25519 `Woodpecker → mca-controller` (impose le pipeline central).
    4. Contrôles d'admission, sécurité OSV, tests et qualité (`mca-ci → mca-controller` + `SonarQube`).
    5. Construction d'image et demande de préproduction (`mca-controller → apps-gitops` dans `Forgejo`).
    6. Déploiement de la préproduction (`Argo CD` lit `apps-gitops` → `preview-*`) et vérification de démarrage (+ tests UI si contrat `ui`).
    7. Archivage des preuves dans `Forgejo` et décision finale (`mca/validated`).
    8. Fusion fast-forward sur `main` (`mca-controller → Forgejo`).
    9. Promotion du même digest en production (`mca-controller → apps-gitops` → `Argo CD` → `<projet>-prod`).
    10. Vérification du démarrage en production (ou retour arrière automatique).
  - **Circuits parallèles (flèches pointillées `A`, `B`, `C`)** :
    - `A` — Réparation IA en cas d'échec code/qualité (`mca-controller → mca-workers → oMLX → patch contrôlé`).
    - `B` — Gouvernance commune MCA GitOps (`infra-gitops` du master + `platform-values` → `Argo CD` → règles du cluster).
    - `C` — Surveillance continue de la production (scan OSV 6 h + maintien des failles indirectes).
  - **Légende explicative `1` à `10` et `A`/`B`/`C`** juste sous le schéma, chaque ligne pointant par ancre Markdown vers la section détaillée correspondante plus bas.
- **Schéma 2 : Circuit réseau d'entrée (1 Mac et 2 Mac en réseau local)** :
  - Diagramme Mermaid numéroté (`1` à `6`) montrant : accès depuis le Mac (`1` navigateur/scripts → `2` `/etc/hosts` ou `--resolve` → `3` `Traefik Gateway` IP `TRAEFIK_LB_IP` → `4` `HTTPRoute` vers Forgejo/Woodpecker/Argo CD/SonarQube), résolution interne (`5` pods via `CoreDNS coredns-custom` ; nœuds via `mca-node-hosts`), et lien 2 Mac (`6` tunnel SSH `30090` → port Mac `30080` → Gateway dédiée `mca-lan` en lecture seule sur `infra-gitops`).
  - Renvoi explicite vers `docs/architecture/options/k3d-vs-kiac-entry-network.drawio` pour le comparatif d'option K3D vs `kiac`.
- **Sections détaillées reliées aux schémas** :
  - *Composants* (tableau aligné 1-pour-1 sur les boîtes du Schéma 1, avec liens vers `controller.md`, `gitops.md`, `workers.md`, `inventory.md`) ;
  - *Chaîne de validation d'une PR* (calée sur les étapes `1` à `10`) ;
  - *Politique de décision* (qui est bloqué par quoi, ordre de passage sécurité) ;
  - *Information systématique* et *Sécurité et isolation* ;
  - *Console interactive et base de failles gardée* (corrigée à **48 entrées** : 1 démonstration publique, 10 recettes rapides, 37 scénarios ; paragraphes découpés en sous-listes lisibles) ;
  - *Exploitation* (complétée avec `bin/switch_mca.sh`, `bin/pace_mca.sh`, `platform_mca.sh diagnose`/`fleet`, `--governance-*`, `--lan-check`) ;
  - *Limites connues et décisions techniques* (état présent uniquement, sans journal daté).

### 2.2 `docs/architecture/gitops.md` — Gouvernance commune, réseau LAN et peer de test

- **Schéma 1 — Gouvernance partagée vs valeurs propres (circuit nominal `1` à `6`)** :
  - Numérotation des flèches du `flowchart LR` existant + légende `1` à `6` juste dessous, avec renvois vers les paragraphes expliquant chaque étape (PR `infra-check`, `main` du master, suivi des deux Argo CD, fusion avec `platform-values` propres, application des règles et limites de portée).
- **Schéma 2 — Circuit réseau à deux Mac en LAN (numéroté `1` à `5`)** *(nouveau schéma Mermaid)* :
  - Illustre `MCA_LAN_COMPUTERS` (les 4 Mac connus : `FastBookPro`, `MacStudio1`, `MacStudio2`, `MacStudio3`), le Mac slave, son tunnel SSH (`MCA_LAN_TUNNEL_PORT`, 30090) vers Bonjour/Tailscale du Mac master, le port publié `MCA_LAN_PORT` (30080), la Gateway dédiée `mca-lan` (lecture seule stricte : Git `infra-gitops`, branche `main`, `quality-gate.yaml`), et la bascule de banc (`bin/switch_mca.sh`).
  - Légende `1` à `5` juste en dessous, remplaçant l'actuel gros pavé de la ligne 23.
- **Séquences et états existants mieux reliés au texte** :
  - *Une règle arrive sur les deux plateformes* (`sequenceDiagram` existant) + court rappel des étapes clés ;
  - *Changer de master* (`sequenceDiagram` + `stateDiagram-v2` existants) ;
  - **Schéma 3 — Préparation du peer de test** : numérotation `1` à `6` du `flowchart TD` existant + légende `1` à `6` reliée aux explications structurées en sous-blocs courts (identité & marqueurs, nommage & port `30080+n`, empreinte Git de compatibilité, reprise par phases) + `stateDiagram-v2` des phases ;
  - *Montrer les preuves et terminer* (`sequenceDiagram` existant) complété par la mention de toutes les variantes de scénarios (`quick-start-gitops`, `-rapide`, `-admin`, `-lan`, `-lan-rapide`, `-lan-admin`) ;
  - *Quand la plateforme de l'autre Mac manque* (`stateDiagram-v2` existant) structuré en étapes courtes correspondant aux états du diagramme.

### 2.3 `docs/architecture/workers.md` — Cloisonnement et circuit des workers IA

- **Schéma unique remanié — Cloisonnement réseau et circuit d'exécution d'un worker IA** :
  - Distingue explicitement les **deux profils de worker** (`worker-kind: repair` et `worker-kind: ui`) dans `mca-workers`.
  - **Circuit nominal numéroté (`1` à `5`)** :
    1. `netpol-gate` (initContainer) vérifie que l'API Kubernetes est effectivement bloquée (garde contre la fenêtre CNI `kindnet`, timeout 90 s).
    2. Le worker appelle `mca-controller:8000` (avec son jeton de Job unique) pour recevoir la tâche et l'archive de code.
    3. Le worker interroge `CoreDNS` et `oMLX` (`192.168.64.1:8000`) pour l'inférence LLM.
    4. Sortie spécifique au profil : **`4a`** (worker `repair` seul, `repair-internet-egress`) → Internet HTTP/HTTPS `80/443` hors plages privées (`npm`/`pip`) ; **`4b`** (worker `ui` seul, `ui-preview-egress`) → préproduction `preview-*:3000` (Playwright / inspection visuelle).
    5. Le worker renvoie son rapport (diff ou captures + verdict) à `mca-controller:8000`, qui contrôle et décide.
  - **Destinations bloquées (`✗`, `default-deny`)** : API Kubernetes (`443`), Forgejo / registre OCI, Woodpecker, Argo CD, disque de la machine hôte.
- **Légende `1` à `5`** juste sous le schéma, suivie de sections courtes en miroir :
  - *Durcissement du pod et quotas* (`restricted`, non-root, `readOnlyRootFilesystem`, pas de token K8s, `ResourceQuota` 6 pods / 6 CPU / 12 Gi et `LimitRange`) ;
  - *Règles réseau (NetworkPolicies)* (tableau des 4 règles exactes de `networkpolicies.yaml` : `default-deny`, `workers-common-egress`, `repair-internet-egress`, `ui-preview-egress`) ;
  - *Fenêtre de démarrage (`netpol-gate`)* et *Exceptions d'infrastructure* (`mca-node-registry`, `mca-node-hosts`).

### 2.4 `docs/architecture/controller.md` — Référence du contrôleur (lu par le code)

- **Contrainte absolue préservée** : les sections `## 2.4 Catalogue des routes` (format du tableau + ligne `23 routes HTTP`) et `## 2.6 États d'une tâche` (déclarations `state "<nom>" as ...`) restent 100 % compatibles avec `code/tests/test_controleur_doc.py`.
- **Partie 1 (fonctionnelle)** :
  - Ajout d'un **Schéma fonctionnel de synthèse dès le §1.1** (`1` à `7`) : « Qui exécute, qui décide » (PR → pipeline dicté → contrôles → réparation IA éventuelle → préproduction → fusion & production → surveillance 6 h), avec légende `1` à `7` renvoyant vers les responsabilités (§1.3), les scénarios racontés (§1.5) et les séquences techniques (§2.7).
  - Mise à jour de l'en-tête (`business-rules.md`, **R1 à R19** au lieu de R1 à R10).
  - Nettoyage de l'instantané daté du 28/10/2026 au §1.6.1 (« 56 archives, 856 Ko… ») remplacé par l'ordre de grandeur et le fonctionnement réel (y compris `forget-project` qui supprime désormais archives et captures).
  - Liens directs depuis chaque scénario raconté (§1.5, scénarios A à G) vers le schéma de séquence correspondant au §2.7.
- **Partie 2 (technique)** :
  - **Refonte du schéma d'architecture §2.2** : flux regroupés et numérotés clairement :
    - Circuit nominal PR (`1` à `8`) : `Forgejo → Woodpecker → Contrôleur` (extension Ed25519 + étapes) → `SonarQube` / `apps-gitops` → `Argo CD` → `preview-*` & `<projet>-prod` ;
    - Circuit réparation / inspection IA (`R1` à `R3`) : `Contrôleur → Jobs mca-workers → oMLX → rapport` ;
    - Surveillance, gouvernance et exploitation (`S1` à `S4`) : `OSV` (6 h), `Renovate` (Jobs/journaux), `Argo CD` (gouvernance `infra-gitops` + `apps-gitops`), `Scripts/Console` (`kubectl exec`).
  - **Légende explicative `1`–`8`, `R1`–`R3`, `S1`–`S4`** juste sous le schéma §2.2, reliant chaque flèche et chaque composant aux sections §2.3 (auth), §2.4 (routes), §2.5 (état), §2.7 (séquences), §2.8 (boucle) et §2.10 (sécurité).
  - **Corrections factuelles** :
    - §2.1 : complétion des variables d'environnement lues par `code/mca_controller.py` ;
    - §2.2 (l. 463) : corriger « Argo CD n'applique que ce dépôt » → préciser qu'Argo CD applique `apps-gitops` (déploiements applicatifs) **et** `infra-gitops` (gouvernance commune) ;
    - §2.8 (*Boucle de réconciliation*) : renuméroter proprement sans l'étape 3 « supprimée », intégrer `resume_ui_restart` et `failure_retry` à leur place exacte dans l'étape de parcours des tâches ;
    - §2.10 (RBAC) : préciser que les rôles RBAC sont portés par le graphique de gouvernance `rbac.yaml` appliqué par Argo CD ;
    - §2.13 et Annexe : supprimer les constats historiques déjà réglés ou l'instantané périmé du 28/10/2026 ; garder uniquement la méthode de vérification reproductible (`test_controleur_doc.py`, vérification Mermaid, points d'attention ouverts toujours vrais comme le jeton d'API partagé).

### 2.5 `docs/architecture/inventory.md` — Carte technique du dépôt

- **Schéma en tête — Carte du dépôt et flux de construction / déploiement (numéroté `1` à `7`)** :
  - Montre comment les dossiers du dépôt s'enchaînent : `1` `config/` (`mca.env`, `Brewfile`, `downloads.txt`, modèle initial `projects.yaml`) → `2` `bin/` (installation, cycle de vie, console, bascule `switch_mca.sh`) → `3` `code/images/` (5 images locales + 18 images distantes en cache) → `4` `code/mca_controller.py` + `code/mca_core.py` + `code/mca/workers/` → `5` `code/gitops/infra-gitops/` (gouvernance commune) et `apps-gitops/` (déploiements) → `6` `code/demo-app/` et `code/mca/acceptance/` (projets et pilotes de recette) → `7` `code/tests/` et `bin/check_all.sh` (25 suites shell + tests Python).
  - **Légende numérotée `1` à `7`** juste dessous, chaque numéro renvoyant à une **sous-table thématique** du tableau d'inventaire (au lieu d'un seul tableau géant de 45 lignes en vrac).
- **Corrections factuelles** :
  - **25 suites** `code/tests/test_*.sh` ;
  - `config/projects.yaml` présenté comme modèle d'initialisation (en service : `infra-gitops`) ;
  - ordre réel du pipeline dans le résumé d'en-tête (`security` OSV avant `install` et `regression`) ;
  - ajout des composants manquants (`demo-mcs-public`, pilotes UI/MCS, `carte_des_tests.py`, `relever_tests.py`, `console_venv.sh`, `code/mca/console/scenarios/`).
- **Restructuration des lignes 105–153** :
  - Petit **schéma de repérage** des fichiers locaux d'identité et de verrouillage (`.local/fast.env`, `.local/state/platform-installation.json`, `.local/state/gitops-test.json`, `.local/state/gitops-test.lock`, trace Kubernetes `mca-installation`) numéroté `1` à `4`, suivi de sous-sections concises qui renvoient vers `gitops.md` sans répéter le déroulé fonctionnel.

### 2.6 `docs/architecture/options/k3d-vs-kiac-entry-network.drawio`

- **Déplacement et renommage** :
  - `git mv docs/architecture/diagrams/mca-entry-network.drawio docs/architecture/options/k3d-vs-kiac-entry-network.drawio` (le dossier `docs/architecture/diagrams/`, devenu vide, disparaît conformément à `PROJECT_RULES.md` §3).
  - Respecte `code/mca/tools/check_project_rules.py` (dossier ASCII en minuscules `options`, nom `[a-z0-9-]+\.drawio`).
- **Corrections du contenu XML Draw.io** (en conservant la structure visuelle côte à côte K3D vs `kiac`) :
  - **Côté K3D** : citer `legacy/mca-init-day0.sh`, préciser le passage par le conteneur `k3d-<cluster>-serverlb` (`@loadbalancer`) et que l'usage d'`Ingress` était le choix historique du script.
  - **Côté `kiac`** : citer `bin/mca-init-day0-kiac_mca.sh`, remplacer « IP du Nœud Worker » par « IP LoadBalancer Traefik (`TRAEFIK_LB_IP`, ex. `192.168.64.x`, renouvelée au redémarrage) », ajouter la mention du DaemonSet `mca-node-hosts` (résolution `forgejo.local` côté nœuds/containerd), préciser le rôle limité de `/etc/hosts` (navigateur/plateforme principale ; scripts en `--resolve`), et ajouter un encadré synthétique sur la seconde Gateway dédiée `mca-lan` (port `30080`) + tunnel SSH (`30090`) en mode 2 Mac.
- **Mise à jour des liens** : `README.md` (ligne 139) et `docs/architecture/overview.md` (sous le Schéma 2 réseau).

---

## 3. Vérifications prévues à l'exécution

1. `python3 code/tests/test_controleur_doc.py` (routes et états de `controller.md`).
2. `python3 code/mca/tools/check_project_rules.py` (`CONFORMES` : noms de fichiers/dossiers dont `options/`, format de `MCA-407`, aucune ancienne référence).
3. Vérification de rendu de **tous** les blocs Mermaid de `docs/architecture/*.md` (sans erreur de syntaxe) et validation XML de `docs/architecture/options/k3d-vs-kiac-entry-network.drawio`.
4. `bin/check_all.sh` complet avant fusion de la branche `mca-407-architecture-docs` (car `controller.md` est traité comme du code).
