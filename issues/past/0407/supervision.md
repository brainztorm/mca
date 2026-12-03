# Supervision — MCA-407

Organisation de l'exécution et de la vérification d'MCA-407 en trois lots : `plan.md` dit quoi faire, ce document dit qui le fait, dans quel ordre et comment chaque lot est vérifié.

## 1. Avant de commencer

- **Accord exigé** : aucun lot n'est confié ni exécuté sans l'accord explicite de l'utilisateur pour l'exécution du plan (règles n° 1 et 3 d'`AGENTS.md`) et, en cas de délégation à un agent d'exécution, son accord explicite pour orchestrer (règle n° 2 d'`AGENTS.md`).
- **Ce que fait le superviseur** : vérifie les prérequis, confie un lot à la fois, rejoue lui-même les commandes de vérification, écrit son constat dans `comments.md` (sur `main`), puis rend compte.
- **Ce que le superviseur ne fait pas** : il ne code ni ne réécrit les documents à la place de l'exécuteur, ne fusionne jamais sans accord explicite, n'installe rien, ne lit aucun secret et ne croit aucun compte rendu sans l'avoir vérifié.
- **Dossier de travail du superviseur** : un clone propre dédié dans `/tmp/mca-407-sup` (jamais le dossier d'un autre agent, MCA-324), supprimé une fois la vérification et la publication terminées. Pour rejouer `bin/check_all.sh` depuis ce clone propre, ne pas démarrer Apple `container` d'avance (le lanceur le gère pour `test_gitops_yaml`, MCA-380).

### Message de lancement du superviseur

```text
Tu supervises l'exécution d'MCA-407 (mise à jour et refonte de docs/architecture/ avec schémas numérotés et légendes).
Accord de l'utilisateur : « J'autorise l'exécution du plan d'MCA-407 et l'orchestration des lots 1 à 3, sans fusion dans main. »
Lis d'abord : AGENTS.md ; PROJECT_RULES.md §4 ; MCA-407 (`issue.md`, `research.md`, `design.md`, `plan.md`, `supervision.md`).
Travaille dans ton propre clone `/tmp/mca-407-sup`, suis `supervision.md` lot par lot, vérifie chaque lot avant le suivant, consigne tes vérifications dans `comments.md` sur `main`, puis rends compte avant toute fusion.
```

---

## 2. Tableau des lots

| Lot | Objet (renvoi au plan) | Gestes utilisateur | Durée indicative | Façon de confier |
|---|---|---|---|---|
| **Préambule** | Déplacer `MCA-407` de `future/` vers `present/` sur `main`, poser `in progress`, créer la branche `mca-407-architecture-docs` | Aucun (après accord sur le plan) | 2 min | Fait par le superviseur avant le Lot 1 |
| **Lot 1** | Comparatif `options/k3d-vs-kiac-entry-network.drawio`, `README.md`, `overview.md`, `workers.md` (`plan.md` §3.1) | Aucun | 15–20 min | Sous-agent (ou session d'exécution dédiée) |
| **Lot 2** | `gitops.md` (dont schéma réseau 2 Mac LAN) et `inventory.md` (`plan.md` §3.2) | Aucun | 15–20 min | Sous-agent (ou session d'exécution dédiée) |
| **Lot 3** | `controller.md` (document lu par le code) et contrôles complets (`plan.md` §3.3) | Aucun | 20–30 min | Sous-agent (ou session d'exécution dédiée) |

En cas d'écart sur un lot, le superviseur établit la cause et applique les décisions déjà consignées dans `design.md` et `comments.md`. Si un choix nouveau engage l'utilisateur, il suit la procédure `user-arbitration`.

---

## 3. Entrée de supervision dans le fil

Après chaque lot vérifié, le superviseur ajoute une entrée dans `comments.md` sur `main` (un paragraphe par ligne) au format :

```text
## AAAA-MM-JJ HH:MM — <nom> (<modèle>, supervision)
```

avec chaque contrôle sous la forme `commande → résultat`, puis commit et push sur `main`.

---

## 4. Lot 1 — Comparatif K3D vs `kiac`, `overview.md` et `workers.md`

### Prérequis vérifiés par le superviseur

- `MCA-407` déplacé dans `issues/present/0407/` sur `main` (commit dédié) et étiqueté `in progress`.
- Branche `mca-407-architecture-docs` créée depuis `main` et poussée sur `origin`.
- Aucun blocage ouvert dans `comments.md`.

### Prompt du Lot 1

```text
Tu es l'IA d'exécution d'MCA-407 (Mettre à jour et refondre la documentation d'architecture avec schémas numérotés et légendes). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /tmp/mca-407-exec, branche mca-407-architecture-docs. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 et §8 ; MCA-407 (`issue.md`, `research.md`, `design.md`, `plan.md` §1 et §3.1) ; docs/architecture/overview.md ; docs/architecture/workers.md ; docs/architecture/diagrams/mca-entry-network.drawio ; code/gitops/infra-gitops/mca/governance/templates/networkpolicies.yaml ; code/gitops/infra-gitops/mca/governance/templates/namespaces.yaml ; README.md (autour de la ligne 139).

Accord de l'utilisateur : « J'autorise l'exécution du lot 1 du plan d'MCA-407 (comparatif K3D vs kiac, overview.md et workers.md), avec ses contrôles documentaires, et rien d'autre. »

Règles :
- Réalise exactement plan.md §3.1, sans toucher à gitops.md, inventory.md ni controller.md.
- Un sujet = un commit `MCA-407 : …` de 72 caractères au plus, poussé aussitôt sur mca-407-architecture-docs.
- À la fin comme à tout arrêt : commit et push avant de rendre la main, travail non vérifié compris (`MCA-407 : WIP, non validé : …` sur ta branche, jamais sur main) ; `git status --short` et `git log @{u}..` vides, dits dans le compte rendu (AGENTS.md §1).
- Documentation seule dans ce lot : ne lance pas `bin/check_all.sh`. Contrôles exigés : validité XML de `docs/architecture/options/k3d-vs-kiac-entry-network.drawio`, absence de `docs/architecture/diagrams/`, vérification des ancres internes de `overview.md` et `workers.md`, et `python3 code/mca/tools/check_project_rules.py` qui doit rendre `CONFORMES`.
- Interdits : aucune fusion, aucune action sur le cluster, aucun secret lu, aucun fichier hors périmètre modifié.
- Note tes relevés pendant le lot dans `.local/state/mca407-lot1-notes.txt` (ignoré par git). Ne modifie pas `issues/present/0407/comments.md` sur ta branche de code (les entrées de fil vivent sur `main`, tenues par le superviseur).
- Si la réalité contredit le plan, suspends le geste concerné et consigne le comportement observé, sa preuve et l'instruction en cause dans ton compte rendu.

Vérifiable à la fin :
1. `docs/architecture/options/k3d-vs-kiac-entry-network.drawio` présent, XML valide, écarts K3D et kiac corrigés ; `docs/architecture/diagrams/` absent ; lien `README.md` mis à jour.
2. `docs/architecture/overview.md` refondu : Schéma 1 d'ensemble numéroté 1..10 + A/B/C en tête, Schéma 2 réseau 1 Mac / 2 Mac numéroté 1..6, légendes explicatives avec liens d'ancres vers les sections, 48 entrées console, `switch_mca.sh` / `pace_mca.sh` / `diagnose` / `fleet`, aucun relevé daté d'octobre 2026.
3. `docs/architecture/workers.md` refondu : schéma numéroté 1..5 distinguant `repair` (Internet 80/443 hors RFC 1918) et `ui` (`preview-*:3000`, `ui-preview-egress`), légende 1..5, tableau des 4 NetworkPolicies et quotas (`ResourceQuota`/`LimitRange`).
4. `python3 code/mca/tools/check_project_rules.py` → `CONFORMES`.
5. Commit(s) poussé(s) sur `origin/mca-407-architecture-docs`, `git status --short` vide et `git log @{u}..` vide.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot 2.
```

### Vérification du superviseur (Lot 1)

1. `git fetch origin && git checkout -B mca-407-architecture-docs origin/mca-407-architecture-docs && git diff --stat origin/main..HEAD` → seuls `docs/architecture/options/k3d-vs-kiac-entry-network.drawio` (renommé depuis `diagrams/mca-entry-network.drawio`), `README.md`, `docs/architecture/overview.md`, `docs/architecture/workers.md` apparaissent.
2. `test ! -e docs/architecture/diagrams && python3 -c 'import xml.etree.ElementTree as ET; ET.parse("docs/architecture/options/k3d-vs-kiac-entry-network.drawio"); print("XML OK")'` → `XML OK`.
3. `grep -n "options/k3d-vs-kiac-entry-network.drawio" README.md docs/architecture/overview.md` → présent dans les deux fichiers ; `git grep "mca-entry-network.drawio" -- README.md docs/` → vide.
4. `grep -n "48 entrées" docs/architecture/overview.md && grep -n "switch_mca.sh" docs/architecture/overview.md && grep -n "ui-preview-egress" docs/architecture/workers.md` → chaque élément trouvé.
5. `python3 code/mca/tools/check_project_rules.py | grep -q CONFORMES && echo OK` → `OK`.

---

## 5. Lot 2 — `gitops.md` et `inventory.md`

### Prérequis vérifiés par le superviseur

- Lot 1 validé, entrée de supervision consignée dans `comments.md` sur `main`.
- Tête de `origin/mca-407-architecture-docs` conforme au Lot 1.

### Prompt du Lot 2

```text
Tu es l'IA d'exécution d'MCA-407 (Mettre à jour et refondre la documentation d'architecture avec schémas numérotés et légendes). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /tmp/mca-407-exec, branche mca-407-architecture-docs (repartir de la tête poussée du lot 1). Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 et §8 ; MCA-407 (`issue.md`, `research.md`, `design.md`, `plan.md` §1 et §3.2) ; docs/architecture/gitops.md ; docs/architecture/inventory.md ; config/mca.env ; bin/check_all.sh (lignes 35 à 100).

Accord de l'utilisateur : « J'autorise l'exécution du lot 2 du plan d'MCA-407 (gitops.md et inventory.md), avec ses contrôles documentaires, et rien d'autre. »

Règles :
- Réalise exactement plan.md §3.2, sans toucher à controller.md ni aux fichiers du lot 1.
- Un sujet = un commit `MCA-407 : …` de 72 caractères au plus, poussé aussitôt sur mca-407-architecture-docs.
- À la fin comme à tout arrêt : commit et push avant de rendre la main (`git status --short` et `git log @{u}..` vides, dits dans le compte rendu).
- Documentation seule dans ce lot : ne lance pas `bin/check_all.sh`. Contrôles exigés : vérification des ancres internes et `python3 code/mca/tools/check_project_rules.py` qui doit rendre `CONFORMES`.
- Interdits : aucune fusion, aucune action sur le cluster, aucun secret lu, aucun fichier hors périmètre modifié.
- Note tes relevés dans `.local/state/mca407-lot2-notes.txt`. Ne modifie pas `comments.md` sur ta branche.

Vérifiable à la fin :
1. `docs/architecture/gitops.md` refondu : Schéma 1 gouvernance numéroté 1..6 + légende, nouveau Schéma 2 réseau 2 Mac LAN numéroté 1..5 + légende (4 Mac `MCA_LAN_COMPUTERS`, tunnel SSH 30090, port 30080, Gateway `mca-lan`, `switch_mca.sh`), Schéma 3 préparation du peer numéroté 1..6 + légende, variantes `-rapide` et `-admin` mentionnées, séquences et états reliés au texte.
2. `docs/architecture/inventory.md` refondu : Schéma 1 carte du dépôt numéroté 1..7 + légende reliée aux 7 sous-tables thématiques, Schéma 2 identité/verrou numéroté 1..4 + légende, ordre réel du pipeline (OSV avant tests), 25 suites `test_*.sh`, rôle initial de `config/projects.yaml`, ajout de `demo-mcs-public`, pilotes UI/MCS, outils de tests et scénarios console.
3. `python3 code/mca/tools/check_project_rules.py` → `CONFORMES`.
4. Commit(s) poussé(s) sur `origin/mca-407-architecture-docs`, `git status --short` vide et `git log @{u}..` vide.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot 3.
```

### Vérification du superviseur (Lot 2)

1. `git fetch origin && git checkout -B mca-407-architecture-docs origin/mca-407-architecture-docs && git diff --stat HEAD~1..HEAD` → seuls `docs/architecture/gitops.md` et `docs/architecture/inventory.md` modifiés.
2. `grep -n "MacStudio3" docs/architecture/gitops.md && grep -n "quick-start-gitops-rapide" docs/architecture/gitops.md && grep -n "30090" docs/architecture/gitops.md` → présents.
3. `grep -n "25 suites" docs/architecture/inventory.md && grep -n "demo-mcs-public" docs/architecture/inventory.md && grep -n "carte_des_tests.py" docs/architecture/inventory.md` → présents.
4. `python3 code/mca/tools/check_project_rules.py | grep -q CONFORMES && echo OK` → `OK`.

---

## 6. Lot 3 — `controller.md` (document lu par le code) et validation globale

### Prérequis vérifiés par le superviseur

- Lots 1 et 2 validés, entrées de supervision consignées dans `comments.md` sur `main`.
- Tête de `origin/mca-407-architecture-docs` conforme au Lot 2.

### Prompt du Lot 3

```text
Tu es l'IA d'exécution d'MCA-407 (Mettre à jour et refondre la documentation d'architecture avec schémas numérotés et légendes). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossier : /tmp/mca-407-exec, branche mca-407-architecture-docs (repartir de la tête poussée du lot 2). Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 et §8 ; .claude/rules/docs-read-by-code.md ; MCA-407 (`issue.md`, `research.md`, `design.md`, `plan.md` §1 et §3.3) ; code/tests/test_controleur_doc.py ; docs/architecture/controller.md ; code/mca_controller.py (constantes d'environnement en tête et fonction `reconcile_once`).

Accord de l'utilisateur : « J'autorise l'exécution du lot 3 du plan d'MCA-407 (controller.md et validation complète), avec ses tests, et rien d'autre. »

Règles :
- Réalise exactement plan.md §3.3 sur `docs/architecture/controller.md`.
- Contrainte absolue (`test_controleur_doc.py`) : conserve les titres exacts `## 2.4 Catalogue des routes` (avec la ligne `23 routes HTTP` et le format de tableau `| N | \`METHODE /chemin\` ...`) et `## 2.6 États d'une tâche` (avec les 16 déclarations `state "<nom>" as ...`).
- Un sujet = un commit `MCA-407 : …` de 72 caractères au plus, poussé aussitôt sur mca-407-architecture-docs.
- Contrôles exigés en fin de lot (car `controller.md` est traité comme du code) :
  1. `python3 code/tests/test_controleur_doc.py` → `Ran 5 tests` / `OK`.
  2. Vérification de rendu sans erreur de tous les blocs Mermaid des cinq fichiers `docs/architecture/*.md` (dans un dossier jetable `/tmp` nettoyé ensuite, rien d'installé durablement).
  3. `python3 code/mca/tools/check_project_rules.py` → `CONFORMES`.
  4. Contrôle complet `bin/check_all.sh` (ne démarre pas Apple `container` avant de le lancer) :
     `L=$(mktemp /tmp/check.XXXXXX); bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran " "$L"` → `EXIT=0` et `TOUS LES CONTRÔLES SONT VERTS`.
- À la fin comme à tout arrêt : commit et push avant de rendre la main (`git status --short` et `git log @{u}..` vides, dits dans le compte rendu). Supprime tout fichier provisoire que tu as créé dans `/tmp`.
- Interdits : aucune fusion, aucune action sur le cluster, aucun secret lu, aucun autre fichier modifié.
- Note tes relevés dans `.local/state/mca407-lot3-notes.txt`. Ne modifie pas `comments.md` sur ta branche.

Vérifiable à la fin :
1. `docs/architecture/controller.md` refondu : schéma fonctionnel 1..7 + légende en §1.1, liens directs §1.5 → §2.7, R1 à R19, schéma technique §2.2 en flux numérotés (1..8, R1..R3, S1..S4) + légende liée aux §§2.3–2.10, §2.1 complété, mention d'`infra-gitops` sous §2.2, §2.8 aligné sur `reconcile_once()` (`resume_ui_restart`, `failure_retry`), §2.10 RBAC via `rbac.yaml`, instantanés datés du 28/10/2026 retirés.
2. `python3 code/tests/test_controleur_doc.py` vert (5 tests OK).
3. Tous les blocs Mermaid de `docs/architecture/*.md` validés sans erreur.
4. `python3 code/mca/tools/check_project_rules.py` → `CONFORMES`.
5. `bin/check_all.sh` → `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`.
6. Commit(s) poussé(s) sur `origin/mca-407-architecture-docs`, `git status --short` vide et `git log @{u}..` vide.

Puis arrête-toi et rends un compte rendu en français : commits, preuves exactes de chaque contrôle, chaque fichier modifié et pourquoi. Ne fusionne pas.
```

### Vérification du superviseur (Lot 3)

1. `git fetch origin && git checkout -B mca-407-architecture-docs origin/mca-407-architecture-docs && git diff --stat origin/main..HEAD` → liste exacte des fichiers attendus (`README.md`, `docs/architecture/overview.md`, `gitops.md`, `workers.md`, `inventory.md`, `controller.md`, `options/k3d-vs-kiac-entry-network.drawio`).
2. `python3 code/tests/test_controleur_doc.py` → `Ran 5 tests` / `OK`.
3. `grep -n "R1 à R19" docs/architecture/controller.md && grep -n "resume_ui_restart" docs/architecture/controller.md && grep -n "infra-gitops" docs/architecture/controller.md` → présents.
4. `python3 code/mca/tools/check_project_rules.py | grep -q CONFORMES && echo OK` → `OK`.
5. Rejeu du contrôle complet dans `/tmp/mca-407-sup` :
   ```bash
   L=$(mktemp /tmp/check.XXXXXX); bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran " "$L"
   ```
   → `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`.

---

## 7. Fin et proposition de fusion

1. Le superviseur consigne les preuves finales dans `issues/present/0407/comments.md` sur `main`, pousse sur `origin/main` et supprime ses clones jetables (`/tmp/mca-407-sup`, `/tmp/mca-407-exec`).
2. Il rend compte à l'utilisateur et **propose sans l'exécuter** la fusion de `mca-407-architecture-docs` dans `main` :
   ```bash
   git checkout main && git pull --ff-only origin main && git merge --no-ff mca-407-architecture-docs && git push origin main
   ```
3. **Seulement après accord explicite de l'utilisateur pour la fusion** : fusionner, supprimer la branche `mca-407-architecture-docs` (locale et distante), cocher les cinq cases d'`issues/present/0407/issue.md`, retirer l'étiquette `in progress`, puis dans un commit dédié déplacer `issues/present/0407/` vers `issues/past/0407/`, pousser `main` et mettre à jour le dossier principal `mca` si propre.
