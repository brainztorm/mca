---
title: "Documenter le contrôleur MCA (mca-controller) : un document dédié, fonctionnel puis technique, avec ses schémas"
labels: [documentation]
---
## Contexte
Reprise de T84.

Le contrôleur est le cœur du projet mais n'avait aucun document à lui. Demande de l'utilisateur : *« partie fonctionnelle, à quoi ça sert, partie technique, schémas de séquence, d'interactions, d'architecture »*. Le document `docs/architecture/controller.md` est écrit, et un test compare ses routes et ses états à ceux du code.

## Attendu
- [x] Document écrit : partie fonctionnelle, partie technique, schémas
- [x] Un test compare les routes et les états du code à ceux du document
- [x] Schémas de séquence que couvre un Quick Start comparés à un déroulé réel, au prochain Quick Start joué (un seul passage) ; ceux qu'il ne couvre pas (retour arrière, reprise après redémarrage du contrôleur) signalés « non comparés » dans le document
- [x] Rendu des schémas Mermaid vérifié par un outil
