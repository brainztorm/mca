## 2026-12-01 16:40 — utilisateur
Décision sur l'arbitrage initial (questions 1 et 2) : « 1. 1 » (créer un ticket dédié à la mise à jour et à la refonte pédagogique de `docs/architecture/`). « 2. renomer ce fichier en indiquant la comparasion k3d vs Kiac. verifier sur il est toujours vrai ( si on repassait sur k3d est-ce le bon fonctionnement ? idem kiac, est-ce le bon fonctionnement ?). Le mettre dans un dossier "options" ».

## 2026-12-01 16:43 — Antigravity
Création de MCA-407 dans le temps futur sur `main`, consignation de l'Étape 1 — Recherche dans `research.md` (audit complet des cinq pages Markdown et vérification détaillée des deux volets K3D et `kiac` de `docs/architecture/diagrams/mca-entry-network.drawio`), et rédaction de l'Étape 2 — Conception dans `design.md`. En attente de validation de la conception avant de passer à la planification (`plan.md` et `supervision.md`) puis à l'exécution sur branche dédiée.

## 2026-12-01 17:01 — utilisateur
Décision sur les questions 3 et 4 : « 3. 1 » (valider la conception `design.md`, y compris l'emplacement `docs/architecture/options/k3d-vs-kiac-entry-network.drawio`, et passer à l'Étape 3 — Planification) et « 4. 1 » (autoriser `git pull --rebase --autostash origin main` puis `git push origin main`).

## 2026-12-01 17:04 — Antigravity
Synchronisation de `main` avec `origin/main` et publication d'MCA-407 (`8eb5f7a2`) effectuées sans modifier `docs/model-perfs.md` ni `docs/models/`. Rédaction de l'Étape 3 — Planification : `plan.md` et `supervision.md` en trois lots (Lot 1 : comparatif K3D vs `kiac`, `README.md`, `overview.md`, `workers.md` ; Lot 2 : `gitops.md`, `inventory.md` ; Lot 3 : `controller.md` et validation complète `test_controleur_doc.py`, Mermaid, `check_project_rules.py`, `bin/check_all.sh`). En attente de l'accord explicite de l'utilisateur pour passer à l'Étape 4 — Exécution (passage dans le temps présent, création de la branche `mca-407-architecture-docs` et exécution des lots).

## 2026-12-01 17:05 — utilisateur
Accord d'exécution : « ok feu vert execution ».

## 2026-12-01 17:05 — Antigravity
Passage d'MCA-407 en `in progress` sur `main` et création de la branche `mca-407-architecture-docs` pour exécuter les lots 1 à 3 en direct au premier plan (aucun sous-agent).

## 2026-12-02 09:32 — Codex

Lots publiés sur `mca-407-architecture-docs` : `5ba270f0` pour la vue d'ensemble, les workers et le comparatif K3D/kiac, `3893e089` pour les flux GitOps et l'inventaire, puis `67041b59` pour la documentation du contrôleur.

Validations des lots transmises pour la clôture : `python3 code/mca/tools/check_project_rules.py` a rendu `CONFORMES` en clone propre, le comparatif Draw.io a rendu `XML OK`, et 92 ancres internes et 25 blocs Mermaid ont été vérifiés. `python3 code/tests/test_controleur_doc.py` a rendu `Ran 5 tests` et `OK` sur `67041b59` puis sur l'arbre de fusion. Le contrôle XML a également rendu `XML OK` sur l'arbre de fusion.

Accord explicite du 02/12/2026 : « Valider et fusionner la branche `mca-407-architecture-docs` dans `main`, supprimer la branche et clôturer le ticket `MCA-407` (les vérifications ciblées déjà vertes suffisent ; ne pas lancer `bin/check_all.sh` complet). » Fusion publiée dans `5d25e4a7`, puis branche supprimée localement et sur `origin`.

La règle `.claude/rules/docs-read-by-code.md` et son résumé dans `AGENTS.md` §3 ont été ajustés dans `466082bd`. Un ticket purement documentaire qui touche un document lu par le code requiert les tests ciblés correspondants et le contrôle des règles du projet. Ce dernier a relevé uniquement les trois écarts de nommage locaux préexistants dans `docs/models/`.
