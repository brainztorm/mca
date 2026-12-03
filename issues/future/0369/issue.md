---
title: "Choisir le logiciel qui complète le mieux la forge de MCA : étude"
labels: [enhancement, question]
---
## Contexte
Demande de l'utilisateur, citée mot pour mot dans le fil : concevoir l'ajout d'un des futurs logiciels les plus pertinents, qui compléterait bien la forge ; étudier les possibilités, faire des propositions, regarder la faisabilité, les pour et les contre de l'ajout réel et fonctionnel, et l'utilité de ce qu'il apporte au-delà de la technique.

La forge de MCA réunit aujourd'hui Forgejo (code, PR, registre), Woodpecker (CI), SonarQube (qualité du code), Renovate (mises à jour), OSV (failles des dépendances), Argo CD (déploiement) et `mca-controller` (décisions). Le bilan du 07/11/2026 relève ce qui manque encore, en fonctionnel : personne n'est prévenu quand la chaîne a besoin d'un humain (MCA-99) ; les failles des images de conteneur ne sont pas vues ; aucune page ne montre les failles de tous les projets et de ce qui tourne ; les failles ne sont pas classées par gravité (MCA-98) ; rien n'est surveillé après le démarrage ; seuls les projets npm sont protégés.

Le gestionnaire de dépôts d'artefacts est étudié à part, dans MCA-368. La recherche (méthode, candidats, faits, sources) est dans `research.md` ; les options, leurs effets et la recommandation, au format d'arbitrage, dans `design.md`. Rien n'est décidé ni installé.

## Attendu
- [x] Recherche : manques fonctionnels de la forge, candidats comparés (utilité, licence, communauté, ressources, intégration), faits et sources, dans `research.md`
- [x] Conception : options, effets pour les développeurs, l'administrateur et les applications, pour et contre, recommandation, dans `design.md`
- [ ] Option choisie par l'utilisateur, réponse citée mot pour mot dans le fil
- [ ] Plan (`plan.md` et `supervision.md`) approuvé par l'utilisateur
- [ ] Mis en place en Go selon le plan, avec son contrôle automatique dans `mca-platform day0 --verify` et sa preuve réelle sur `mca-cluster`
