---
title: PR ciblée pour une faille d'une librairie indirecte, fabriquée par un outil standard
labels: [enhancement, security]
---
## Contexte
Reprise de RF-5.

Au lieu de la maintenance complète du fichier de verrouillage par Renovate (MCA-231), une PR qui ne change que les librairies en faille, fabriquée par un outil standard (`npm audit fix --package-lock-only`, ou `osv-scanner fix --strategy=in-place`, encore expérimental). Utile si les maintenances complètes cassent souvent les tests ; ajoute un auteur de PR et un composant à MCA : à décider le moment venu.

## Attendu
- [ ] Décidé avec l'utilisateur
- [ ] Réalisé et testé
