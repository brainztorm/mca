---
title: "Ajouter un gestionnaire de dépôts d'artefacts (type Nexus) à MCA : étude et choix"
labels: [enhancement, question]
---
## Contexte
Demande de l'utilisateur, citée mot pour mot dans le fil : concevoir l'ajout d'un Nexus ou d'un logiciel de ce type, en comparant les plus pertinents (open source, connus et portés par une communauté, plutôt légers même s'ils sont moins répandus, comme le choix de Forgejo face à GitLab), pour tous les langages et pas seulement JavaScript ; étudier la faisabilité, les pour et les contre de l'ajout réel, et l'utilité de ce qu'il apporte au-delà de la technique.

Aujourd'hui, MCA n'a pas de gestionnaire d'artefacts. Forgejo sert de registre aux images construites par la chaîne et aux preuves de chaque PR, mais il n'héberge que ce qu'on y dépose : il ne garde aucune copie des registres publics (npm, PyPI, Maven Central). La CI, les réparations par l'IA et Renovate prennent les dépendances directement sur Internet, et MCA ne protège que les projets npm.

La recherche (candidats, faits, mesures, sources) est dans `research.md` ; les options, leurs effets et la recommandation, au format d'arbitrage, dans `design.md`. Rien n'est décidé ni installé.

## Attendu
- [x] Recherche : candidats comparés (licence, communauté, formats, copie des registres publics, ressources, maturité), faits, mesures et sources, dans `research.md`
- [x] Conception : options, effets pour les développeurs, l'administrateur et les applications, pour et contre, recommandation, dans `design.md`
- [ ] Option choisie par l'utilisateur, réponse citée mot pour mot dans le fil
- [ ] Plan (`plan.md` et `supervision.md`) approuvé par l'utilisateur
- [ ] Mis en place en Go selon le plan, avec son contrôle automatique dans `mca-platform day0 --verify` et sa preuve réelle sur `mca-cluster`
