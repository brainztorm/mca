---
title: Démarrer, Arrêter, Remettre à zéro depuis la console ; place disque ; base de failles en mémoire
labels: [enhancement, duplicate]
---
## Contexte
Reprise de T77 et U6.
Doublon de : MCA-10.

La plateforme a quatre états visibles (Arrêtée, Pause, Production, Test) et s'allume ou s'éteint par des gestes expliqués dans la console (décisions MCA-197, MCA-198, MCA-203). Chaque arrêt rend au Mac la mémoire et la place disque en trop ; Renovate n'écrit plus sa base de failles sur le disque ; fermer la console ne change jamais rien.

Les lots L1 à L5 sont réalisés et prouvés en réel. Restent : la preuve réelle qu'une installation neuve finit en Pause, que l'utilisateur a prise à sa charge ; son essai de l'accueil à l'écran ; Arrêter et Démarrer lancés depuis les panneaux de la console, qui demandent un vrai terminal.

## Attendu
- [x] Lots L1 à L5 réalisés, testés et prouvés en réel
- [x] Essai de l'accueil de la console à l'écran : remplacé par les tests d'écran existants, sur décision de l'utilisateur
- [ ] Arrêter et Démarrer lancés depuis les panneaux de la console, prouvés dans un vrai terminal
