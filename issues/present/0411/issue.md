---
title: Évaluer la pertinence de SonarQube et les alternatives plus légères
labels: []
---
## Contexte

SonarQube analyse le code des PR lorsque le contrat du projet l’active. La porte qualité MCA bloque sur les bugs et les vulnérabilités signalés et peut déclencher une réparation automatique. SonarQube affiche aussi la couverture des tests sur la branche principale (MCA-156).

Pour la preuve de concept MCA, il faut déterminer ce que ces fonctions apportent aux développeurs et à l’administrateur, puis voir si des contrôles exécutés directement dans la CI peuvent couvrir les besoins retenus avec moins de ressources et d’entretien.

## Attendu

- [ ] Recenser les fonctions réellement utilisées, les contrôles déjà présents dans la CI et les décisions qui en dépendent dans le parcours d’une PR.
- [ ] Établir le coût de SonarQube pour la preuve de concept en ressources, en temps d’analyse et en exploitation, en distinguant les mesures disponibles des estimations.
- [ ] Comparer le maintien de SonarQube à des solutions plus légères, avec les écarts de détection, de restitution des résultats, de blocage des PR et de réparation automatique.
- [ ] Consigner le choix issu de la discussion et les contrôles qualité à préserver.
