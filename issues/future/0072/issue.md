---
title: Installation et fonctionnement entièrement hors ligne de MCA
labels: [enhancement, question]
---
## Contexte
Reprise de R7.

Demande d'étude et de conception de l'utilisateur du 18/11/2026, citée dans le fil : permettre à MCA de fonctionner automatiquement en mode hors ligne via un cache local, en ne se connectant à Internet que brièvement et rarement (par exemple une fois par semaine) pour rafraîchir la connaissance des failles de sécurité et les mises à jour de dépendances.

L'audit complet de l'existant (`research.md`) montre que côté socle Kubernetes, tout est déjà local sauf deux charts Helm (`woodpecker` et `sonarqube`) encore tirés sur Internet par Argo CD et la sonde réseau de `mca-platform day0 --verify` ; côté chaîne MCO/MCS, la base OSV de Renovate est déjà gardée localement (`MCA-142`, `MCA-162`), `osv-scanner` v2.6.0 et Kaniko v1.28.5 disposent déjà des modes hors ligne requis, mais un simple proxy passif ne suffit pas pour tenir une semaine hors ligne : il faut une commande de synchronisation active qui pré-charge à la fois les bases OSV et les archives `.tgz` des dépendances actuelles et candidates des projets surveillés (en lien direct avec `MCA-368` pour le gestionnaire de cache).

Les faits, l'audit du code et les limites irréductibles sont dans `research.md` ; l'architecture cible en quatre briques et les deux questions d'arbitrage sont dans `design.md`. Rien n'est modifié dans le code ni sur la plateforme.

## Attendu
- [x] Recherche : inventaire vérifié des accès Internet de la plateforme et de la chaîne MCO/MCS, faisabilité et limites, dans `research.md`
- [x] Conception : architecture par cache à synchronisation périodique et options au format d'arbitrage, dans `design.md`
- [ ] Options choisies par l'utilisateur (périmètre hors ligne et brique de cache en lien avec MCA-368), réponse citée mot pour mot dans le fil
- [ ] Plan (`plan.md` et `supervision.md`) approuvé par l'utilisateur
- [ ] Réalisé en Go et prouvé sur `mca-cluster` (Internet coupé), avec ses contrôles automatiques dans `mca-platform day0 --verify` et le diagnostic
