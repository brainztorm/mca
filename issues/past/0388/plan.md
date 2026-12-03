# Plan d'exécution — MCA-388 (remise à niveau de la documentation)

> **Objet** : corriger de manière exhaustive les 14 écarts documentaires (catégories A, B et C) relevés lors de l'audit du 22/11/2026, dans le respect strict des garde-fous sur les fichiers lus par le code et des règles de branches du projet.

## 1. Périmètre, branche et garde-fous

- **Préalable après accord explicite de l'utilisateur** :
  1. Sur `main` : retirer l'étiquette `question` de `issue.md`, ajouter l'accord mot pour mot dans `comments.md` (commit dédié), puis déplacer le dossier d'MCA-388 de `issues/future/` vers `issues/present/` dans un commit de déplacement seul (`PROJECT_RULES.md` §4.1), puis poser l'étiquette `in progress` sur `issue.md` (commit dédié) et pousser `main`.
  2. Créer la branche d'implémentation `mca-388-mise-a-jour-documentation` depuis `main`.
- **Pourquoi une branche dédiée est obligatoire (`AGENTS.md` §1 et §3)** : l'issue modifie deux des quatre documents Markdown lus par le code (`docs/manuals/commands/all-commands.md` et `docs/testing/acceptance/user-acceptance-plan.md`), un document dont le catalogue fermé est comparé au code (`docs/manuals/administrator/diagnostics.md`, sans toucher au catalogue lui-même) et des commentaires de `config/mca.env`. Tous ces fichiers, ainsi que les documents de référence dans `docs/` et `README.md`, doivent être modifiés sur `mca-388-mise-a-jour-documentation` et validés par un `bin/check_all.sh` complet avant toute proposition de fusion.
- **Cas particulier du skill `.claude/skills/controller-short-cycle/SKILL.md`** : conformément à `AGENTS.md` §1 et au skill `commit-and-push`, les règles et skills se commitent sur `main` (Lot 3).
- **Hors périmètre** :
  - Aucune modification dans `legacy/`, aucun code exécutable modifié, aucune variable ni valeur de `config/mca.env` changée, aucun identifiant du catalogue de `diagnostics.md` modifié, aucune ancre ni ligne d'index de `all-commands.md` cassée, aucun titre ni décompte des 37 scénarios de `user-acceptance-plan.md` modifié.
  - Aucune intervention sur un cluster `kiac`, aucune lecture de secret, aucun rejeu de test manuel ou de banc réel déjà prouvé (MCA-350).

---

## 2. Découpage en lots

### Lot 1 — Manuels et documents de référence ordinaires (branche `mca-388-mise-a-jour-documentation`)

Tous les fichiers ci-dessous sont modifiés sur la branche `mca-388-mise-a-jour-documentation` (regroupés en commits logiques `MCA-388 : …` de 72 caractères au plus, poussés aussitôt).

#### Catégorie A — Procédures erronées ou contradictoires

1. **A1 — Contrats de projets (`infra-gitops` par PR plutôt que `config/projects.yaml` en direct)** :
   - `docs/manuals/administrator/projects.md` (L5, L16, L24) :
     - Remplacer la déclaration directe dans `config/projects.yaml` par la procédure en vigueur depuis MCA-310 (`governance-sync.md` §3) : déclarer le projet dans `mca/governance/files/projects.yaml` du dépôt d'infra GitOps du master via une PR, laisser Argo CD mettre à jour la ConfigMap `mca-projects`, puis créer le dépôt Forgejo avec son code et sa base GitOps et exécuter `bin/mca-init-day0-kiac_mca.sh --add-project NOM` (qui lit le contrat en service sans jamais réécrire la ConfigMap depuis `config/projects.yaml`, sauf en recette avec `MCA_CONTRAT_LOCAL=1`).
     - Mettre à jour en cohérence le nœud `CFG` du schéma Mermaid (L16) et l'étape 1 de la liste numérotée (L24).
     - Conserver intactes les précisions exactes sur `--remove-project` (L6) et sur les projets de recette `acceptance_mca.sh project add/remove` (L7).
   - `docs/manuals/administrator/vulnerability-exceptions.md` (L5–L8, L11) :
     - Remplacer la déclaration dans `config/projects.yaml` + `--reconcile-projects` par la procédure en vigueur : déclarer la rubrique `allowed_vulnerabilities` du projet dans `mca/governance/files/projects.yaml` du dépôt d'infra du master par une PR ; après fusion, Argo CD met à jour `mca-projects` et la règle s'applique aux plateformes (préciser que `--reconcile-projects` ne réécrit pas la ConfigMap depuis `config/projects.yaml` hors recette locale `MCA_CONTRAT_LOCAL=1`).
     - L11 : remplacer `(et relancez --reconcile-projects)` par le retrait via une PR sur le dépôt d'infra du master.
   - `docs/manuals/commands/cheatsheet.md` (L174–L175) :
     - Remplacer `# 1. Ajouter la CVE dans config/projects.yaml (allowed_vulnerabilities)` et `--reconcile-projects` par la procédure par PR sur `mca/governance/files/projects.yaml` dans le dépôt d'infra du master (synchronisation Argo CD), en rappelant `docs/manuals/administrator/vulnerability-exceptions.md`.
   - `docs/manuals/developer/escalation.md` (L9) :
     - Remplacer `(rubrique allowed_vulnerabilities de config/projects.yaml, §5.4 du manuel administrateur)` par `(rubrique allowed_vulnerabilities du contrat des projets dans le dépôt d'infra du master, voir docs/manuals/administrator/vulnerability-exceptions.md)`. (Corrige simultanément A1 et C14.)

2. **A2 — `--governance-follow` entre deux Mac** :
   - `docs/manuals/administrator/governance-sync.md` (L89–L93, L107) :
     - Aligner §5 (L89–L93) sur §7 bis (L113–L125) : entre deux Mac de `MCA_LAN_COMPUTERS`, le réseau des VM reste privé et `--governance-follow NOM` (sans IP) ouvre automatiquement le tunnel SSH par Bonjour ou Tailscale ; l'exemple avec adresse explicite `ADRESSE[:PORT]` est réservé à une plateforme hors table ou à une simulation sur un seul Mac (`--governance-follow NOM 192.168.64.1:30080`).
     - Aligner §7 (L107) : préciser que le changement d'IPv4 de la passerelle concerne le suivi par réseau des VM sur un même Mac ou une adresse explicite (`--governance-follow NOM`), alors qu'entre deux Mac le tunnel SSH joint le master par son nom Bonjour ou Tailscale sans IP à passer.

3. **A3 — Entrée `MCA_LAN_COMPUTERS` du peer MCA GitOps** :
   - `docs/architecture/gitops.md` (L108) :
     - Remplacer `MCA_LAN_COMPUTERS=<peer>=192.168.64.1` par `MCA_LAN_COMPUTERS=<peer>=Local` (aligné sur `code/mca/acceptance/gitops_prepare.py` L357 depuis MCA-381).

4. **A4 — Portée réelle de `--reload-controller` dans le pense-bête** :
   - `docs/manuals/commands/cheatsheet.md` (L104) :
     - Remplacer la description laissant entendre que `--reload-controller` suffit à recharger le contrôleur en service : préciser qu'il injecte uniquement l'image du contrôleur dans les nœuds sans modifier le déploiement en service, et renvoyer à `--governance-align` / `--reinstall-infra-repo` et `docs/manuals/administrator/controller-short-cycle.md`.

5. **A5 — Délai `curl` sur `.local` sous macOS** :
   - `docs/manuals/administrator/daily-operations.md` (L49) :
     - Remplacer `-m 5` par `-m 15` dans la commande `curl` sur `http://forgejo.local/api/healthz` (cohérent avec `docs/manuals/commands/cheatsheet.md` L161).

#### Catégorie B — Texte tronqué, chiffres et commentaires périmés (partie manuels)

6. **B6 — Phrase tronquée dans `docs/vision.md` (L73)** :
   - Compléter la phrase à partir des critères de livraison exacts de `docs/product/requirements.md` §13 (L823–L830) :
     `Critères de livraison du cahier des charges (`docs/product/requirements.md` §13) : composants générés, versions épinglées, aucun `TODO` sur une fonction indispensable, secrets absents des dépôts et des logs, fonctionnement nominal et blocages démontrés, déploiements exclusivement GitOps, même digest en préproduction et en production, et résumé final distinguant installé, configuré, testé et en attente d'amorçage.`

7. **B7 — Durées mesurées de `bin/check_all.sh`** :
   - Référence factuelle mesurée après MCA-387 sur MacStudio1 (`MCA-387`, `comments.md` L20) : **≈ 5 min en parallèle (4 min 49 s mesurés, ≈ 1 916 tests Python et 379 tests d'écran de la console)**.
   - Mettre à jour :
     - `README.md` (L149) : `≈ 5 min sur MacStudio1` (au lieu de `≈ 13 min`).
     - `docs/architecture/inventory.md` (L88) : `≈ 5 min sur MacStudio1` (au lieu de `≈ 13 min`).
     - `docs/testing/strategy.md` (L10) : `≈ 5 min en parallèle sur MacStudio1 (4 min 49 s mesurés après MCA-387, ≈ 1 916 tests Python et 379 tests d'écran de la console)`. À L134, conserver la mention datée du 04/11/2026 sur MacStudio2 en précisant explicitement qu'elle précède les optimisations d'MCA-387 (≈ 5 min sur MacStudio1 depuis MCA-387).
     - `docs/manuals/administrator/operating-principles.md` (L78) : remplacer `de l'ordre de 20 secondes sur un Mac de 16 cœurs, au lieu de 5 minutes` par `≈ 5 min en parallèle sur MacStudio1 ; détail dans docs/testing/strategy.md`.

8. **B8 — Comptage incohérent des images (21 vs 23)** :
   - Référence exacte (`bin/offline_images_download_script_kiac_mca.sh` L166–L169) : **23 images par défaut** (18 distantes + 5 locales), **21** uniquement avec `BUILD_UI_RUNNER=0`.
   - Mettre à jour :
     - `docs/manuals/administrator/installation.md` (L309, L321, L332) : remplacer `21 images` par `23 images` (en précisant `21 avec BUILD_UI_RUNNER=0` à L332).
     - `docs/manuals/administrator/operating-principles.md` (L60) : remplacer `injection des 21 images` par `injection des 23 images` (cohérent avec L6, L18 et L20 du même fichier).

9. **B9 — Seuil d'espace disque libre** :
   - `docs/manuals/administrator/readiness-checklist.md` (L21) : remplacer `> 30 Go` par `> 50 Go` (`MAC_FREE_WARN_GB=50` contrôlé par `--verify`, et 100 Go recommandés si une 2e plateforme locale est créée).

10. **B10 — Restes pré-MCA-381 sur les adresses vs noms de Mac (partie manuels)** :
    - `docs/manuals/administrator/business-rules.md` (L79) : remplacer `les adresses des plateformes sont dans une seule table (MCA_LAN_COMPUTERS, config/mca.env)` par `les noms des Mac de chaque plateforme sont dans une seule table (MCA_LAN_COMPUTERS, config/mca.env)` (cohérent avec R17 et MCA-381).
    - `docs/manuals/administrator/governance-sync.md` (L186) : remplacer `--cache-from macstudio1:/Users/fire/code/projects/arm/mca-studio` par `--cache-from macstudio1.local:/Users/fire/code/projects/arm/mca-studio` (nom Bonjour du Mac, ou son nom Tailscale / alias SSH).

#### Catégorie C — Formulations au futur, cycle court, inventaires, anciens renvois (partie manuels)

11. **C11 — Formulation au futur livrée (partie manuels)** :
    - `docs/manuals/administrator/business-rules.md` (L125) : remplacer `, à réaliser dans MCA-350,` par ` (MCA-350)`.

12. **C12 — Cycle court sur les plateformes d'essai (partie manuel)** :
    - `docs/manuals/administrator/controller-short-cycle.md` (L5, L7, L14, L36) :
      - L5 : indiquer que l'identité locale (`.local/fast.env`) est chargée automatiquement par les commandes de plateforme (`platform_folder.sh`) sans avoir à la sourcer à la main dans le terminal (et que les tests se lancent sans surcharger ces variables).
      - L7 et L14 : généraliser l'exemple (`gitops-test-fast-1` / `mca-fast-1`) en `<dossier du clone du master>` / `<nom exact du cluster>` et mentionner `--governance-align` comme outil de préparation des bancs avant le recours plus destructif à `--reinstall-infra-repo`.
      - L36 : remplacer `les contrôles obligatoires avant chaque commit` par `le contrôle complet obligatoire à la validation finale avant fusion (AGENTS.md §3)`.

13. **C13 — Inventaires incomplets** :
    - `docs/architecture/inventory.md` :
      - Ajouter au tableau d'inventaire les composants manquants : `bin/pace_mca.sh` (tempo rapide/normal des recettes), `code/mca/tools/lan_macs.py` (résolution Bonjour/Tailscale des trois Mac de `MCA_LAN_COMPUTERS`), `code/mca/renovate/osv_db_refresh.py` (rafraîchissement hors-ligne contrôlé de la base OSV avant Renovate), `code/mca/tools/governance_diff.py` (comparaison en lecture seule des dépôts `infra-gitops` pour `--governance-diff`), `code/mca/tools/check_project_rules.py` (contrôle automatique des règles du projet).
      - À L88 (`bin/check_all.sh`), remplacer la liste partielle de 8 scripts `test_*.sh` par la référence aux 24 suites `code/tests/test_*.sh` listées dans `docs/testing/strategy.md` et `bin/check_all.sh`, et mettre à jour la durée (≈ 5 min sur MacStudio1, B7).
    - `docs/testing/strategy.md` (L7–L8) :
      - Compléter l'énumération d'ouverture des scripts shell exécutés par `bin/check_all.sh` avec les 10 suites manquantes : `code/tests/test_console_venv.sh`, `code/tests/test_gitops_prepare.sh`, `code/tests/test_gitops_remove.sh`, `code/tests/test_gitops_status.sh`, `code/tests/test_governance.sh`, `code/tests/test_governance_admin.sh`, `code/tests/test_governance_chart.sh`, `code/tests/test_governance_verify.sh`, `code/tests/test_platform_folder.sh`, `code/tests/test_platform_owner.sh` (24 suites `test_*.sh` au complet).

14. **C14 — Numérotation cassée** :
    - `docs/manuals/administrator/quick-start.md` (L59, L64) : renuméroter `2.` et `3.` en `1.` et `2.`.

---

### Lot 2 — Fichiers lus par le code et configuration (branche `mca-388-mise-a-jour-documentation`)

Modifications chirurgicales, sans casser aucune ancre, aucune entrée d'index de la console, aucun identifiant de catalogue de diagnostic et aucune valeur de configuration.

1. **`config/mca.env` (L46–L47 — B10)** :
   - Remplacer uniquement les deux lignes de commentaire pré-MCA-381 (`Les deux Studios partagent une adresse…` et `NOM=ADRESSE`) pour refléter la table effective `PLATEFORME=Mac` (déjà décrite en L51–L53), sans modifier aucune ligne d'affectation de variable.
2. **`docs/manuals/administrator/diagnostics.md` (L15 — C11)** :
   - Remplacer `La table distante MCA_LAN_DIRS, lorsqu’elle manque, laisse le contrôle distant incomplet ; son intégration produit relève de H2 d’MCA-350.` par `La table distante MCA_LAN_DIRS (config/mca.env), lorsqu’elle manque, laisse le contrôle distant incomplet.`
   - **Interdiction stricte** : ne modifier aucune ligne sous `## Catalogue fermé des constats` (L19–L104).
3. **`docs/manuals/commands/all-commands.md` (L378, L398, L703, L752 — C11, C12)** :
   - **Interdiction stricte** : ne modifier aucune ligne du tableau d'index en tête de fichier ni aucun titre/ancre lu par `code/mca/console/catalogue.py` et `manuel.py`.
   - L378 : remplacer `les contrôles et leur preuve seront complétés au lot 5` par `les contrôles et leur preuve sont assurés par --governance-check, --governance-prove et --governance-prove-protection`.
   - L398 : remplacer `(**Mac Studio seulement**)` par `(**sur un seul Mac avec deux plateformes locales**)`, tout en conservant exactement la citation du message d'erreur du script (« Mac Studio seulement ; entre deux Mac : --governance-follow sur chaque plateforme »), vérifié par `code/tests/test_governance_verify.sh`.
   - L703 : remplacer `sur les deux plateformes d’essai du Mac Studio` par `sur deux plateformes d'essai d'un même Mac`.
   - L752 : compléter le bloc de synopsis de `bin/console_mca.sh` pour lister les parcours `recette` existants : `quick-start|quick-start-ui|quick-start-mcs-ui|quick-start-gitops|quick-start-gitops-admin|quick-start-gitops-lan|quick-start-gitops-lan-admin` (exactement aligné sur `code/mca/console/console.py` L25–L38).
4. **`docs/testing/acceptance/user-acceptance-plan.md` (L570, L1212, L1614, L1619–L1620, L1625–L1627, L1638 — A1, C14)** :
   - **Interdiction stricte** : ne modifier aucun titre de scénario `### <CODE> — …` ni le total des 37 scénarios.
   - L570 : remplacer `(manuel développeur §6)` par `(voir docs/manuals/developer/escalation.md)`.
   - L1212 : remplacer `(manuel développeur §6, cas 1)` par `(docs/manuals/developer/escalation.md, cas 1)`.
   - L1614 : remplacer `le manuel développeur §6 (cas 1 ter)` par `docs/manuals/developer/escalation.md (cas 1 ter)`.
   - L1619–L1620, L1625–L1627, L1638 (`SEC-7`) : remplacer `(manuel administrateur §5.4)` par `(docs/manuals/administrator/vulnerability-exceptions.md)` et aligner la procédure sur le fonctionnement en vigueur (exception déclarée dans `mca/governance/files/projects.yaml` par une PR sur le dépôt d'infra du master, synchronisée par Argo CD ; retrait par PR d'annulation à la remise en état ; mentionner que le contrôle de la porte OSV et l'issue de dette s'observent après synchronisation).

---

### Lot 3 — Validation complète de la branche et alignement du skill sur `main`

1. **Sur `mca-388-mise-a-jour-documentation`** :
   - Vérifier les règles du projet :
     ```bash
     python3 code/mca/tools/check_project_rules.py
     ```
     Attendu : `RÈGLES DU PROJET : CONFORMES`, `EXIT=0`.
   - Vérifier l'absence de tout renvoi cassé ou résiduel (`manuel développeur §6`, `§5.4 du manuel`, `complétés au lot 5`, `relève de H2`, `à réaliser dans MCA-350`, `21 images` hors `BUILD_UI_RUNNER=0`, `MCA_LAN_COMPUTERS=<peer>=192.168.64.1`, `≈ 13 min`).
   - Exécuter le garde-fou complet obligatoire (car fichiers lus par le code + `config/mca.env` modifiés) :
     ```bash
     L=$(mktemp /tmp/check.XXXXXX); bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran " "$L"
     ```
     Attendu : `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`, `Ran N tests` puis `OK`.
   - Vérifier `git status --short` et `git log @{u}..` vides sur `mca-388-mise-a-jour-documentation`.
2. **Sur `main` (règle des skills, `AGENTS.md` §1)** :
   - Mettre à jour `.claude/skills/controller-short-cycle/SKILL.md` (L9–L11, L16) pour l'aligner sur `docs/manuals/administrator/controller-short-cycle.md` : suppression de l'obligation de sourcer `.local/fast.env` à la main, généralisation de `gitops-test-fast-1`, mention de `--governance-align`.
   - Vérifier `python3 code/mca/tools/check_project_rules.py` → `RÈGLES DU PROJET : CONFORMES` (`EXIT=0`). (Ne pas relancer `bin/check_all.sh` sur `main` : seule une règle/skill est modifiée, `AGENTS.md` §3.)
   - Commiter (`MCA-388 : aligner le skill controller-short-cycle`) et pousser sur `main`.
3. **Suivi et proposition de fusion (sans fusionner)** :
   - Consigner les preuves (commandes → résultats, commits poussés) dans `comments.md` sur `main`, commiter et pousser.
   - Présenter le compte rendu à l'utilisateur et proposer la commande de fusion de `mca-388-mise-a-jour-documentation` dans `main`, **sans jamais la lancer sans accord explicite**.

---

## 3. Critères d'acceptation et vérification

- Aucun écart restant sur les 14 points A, B et C.
- `python3 code/mca/tools/check_project_rules.py` → `RÈGLES DU PROJET : CONFORMES`, `EXIT=0` sur la branche et sur `main`.
- `bin/check_all.sh` complet → `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS` sur `mca-388-mise-a-jour-documentation` (incluant `test_console_catalogue`, `test_console_manuel`, `test_console_scenario`, `test_diagnostic_helper`, `test_plateforme`, `test_lan`, `test_governance_verify`, `test_check_project_rules`).
- `git status --short` et `git log @{u}..` vides sur `mca-388-mise-a-jour-documentation` et sur `main` à chaque arrêt.
