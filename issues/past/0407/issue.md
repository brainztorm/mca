---
title: Mettre à jour et refondre la documentation d'architecture avec schémas numérotés et légendes
labels: [documentation, enhancement]
---
## Contexte
La documentation d'architecture (`docs/architecture/`) comporte plusieurs écarts factuels par rapport à l'état actuel du dépôt et présente des schémas non numérotés peu reliés au texte explicatif, ce qui rend la lecture difficile pour comprendre la vue d'ensemble, les circuits nominaux entre composants et le lien avec les explications détaillées.

Le relevé complet des écarts et la vérification du comparatif réseau K3D vs `kiac` sont consignés dans `research.md`, et l'organisation proposée dans `design.md`.

## Attendu
- [x] Tous les écarts factuels recensés dans `research.md` sont corrigés dans `docs/architecture/overview.md`, `docs/architecture/gitops.md`, `docs/architecture/workers.md`, `docs/architecture/inventory.md` et `docs/architecture/controller.md`.
- [x] Chaque schéma d'architecture ou de flux hors diagramme de séquence présente un circuit nominal numéroté accompagné juste en dessous d'une légende explicative étape par étape et de renvois explicites vers les sections détaillées correspondantes.
- [x] La mise en page de chaque document d'architecture place la vue d'ensemble schématique en tête et relie les sections détaillées aux noms des composants et aux étapes des schémas.
- [x] Le fichier `docs/architecture/diagrams/mca-entry-network.drawio` est vérifié, corrigé sur les écarts relevés côté K3D et côté `kiac`, renommé et déplacé dans `docs/architecture/options/k3d-vs-kiac-entry-network.drawio`, et ses références (`README.md`, `docs/architecture/overview.md`) sont mises à jour.
- [x] Pour cette modification purement documentaire, la validation convenue avant fusion couvre `python3 code/tests/test_controleur_doc.py`, la vérification des blocs Mermaid et `python3 code/mca/tools/check_project_rules.py`. L'utilisateur a dispensé ce ticket du contrôle complet `bin/check_all.sh`.
