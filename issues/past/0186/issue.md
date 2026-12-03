---
title: "Console MCA, phase 5 : lancer toutes les commandes depuis la liste"
labels: [enhancement, duplicate]
---
## Contexte
Reprise de T65.
Doublon de : MCA-10.

Phase 5 de la console : toutes les commandes se lancent depuis la liste, avec une seule confirmation pour celles qui détruisent des données (décision MCA-181). Livrée ; reste la validation de l'utilisateur, dont l'essai réel d'une commande qui reprend le terminal.

Pendant son absence, les commandes destructrices, `sudo` et celles qui demandent un mot de passe ou un jeton n'ont été testées qu'avec de faux scripts.

## Attendu
- [x] Lots de la phase 5 livrés et testés
- [ ] Validation par l'utilisateur, dont l'essai réel d'une commande qui reprend le terminal
