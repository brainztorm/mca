---
title: Rejouer en réel la priorité d'un correctif disponible depuis plus de 24 h (SEC-8)
labels: [duplicate]
---
## Contexte
Partie de : MCA-121.
Doublon de : MCA-22.

`SEC-8`, case « correctif disponible depuis plus de 24 h = prioritaire » (non simulable). Le tempo ne simule pas 24 h ; couvert par les tests unitaires (`overdue_fixable`). À rejouer en réel après 24 h d'exploitation normale si l'utilisateur le veut

## Attendu
- [ ] Recette conçue et jouée en réel, résultat noté
