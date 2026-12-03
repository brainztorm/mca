---
title: Défauts trouvés à la relecture de l'installation et de la désinstallation, décisions avant correction
labels: [bug]
---
## Contexte
Partie de : MCA-313.
La relecture du travail d'MCA-313 sur la branche `mca-313-setup` (lots L1 à L6), faite le 31/10/2026 avant la preuve sur le Mac Studio, a trouvé un contrôle complet rouge, quatre défauts importants et des défauts mineurs. La plupart se corrigent sans question ; sept points demandent une décision de l'utilisateur. Le relevé et les questions 48 à 54 sont dans `design.md`.

## Attendu
- [x] Questions 48 à 54 de `design.md` tranchées par l'utilisateur, réponses citées dans le fil
- [x] Corrections faites à l'endroit choisi par la question 50, sur l'accord explicite de l'utilisateur
- [x] Questions 55 à 59 de `design.md` (preuve sur le Mac Studio, oMLX déjà installé, désinstallation sans outils, accès au dépôt, contrôle complet sur un clone neuf) tranchées par l'utilisateur, réponses citées dans le fil
- [x] Constats de la seconde relecture (`design.md` §8) rangés dans MCA-313 (`plan.md` §8 quater), et question 57 élargie (`kiac` absent, `container` présent) tranchée par l'utilisateur
