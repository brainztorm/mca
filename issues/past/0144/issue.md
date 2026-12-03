---
title: Concevoir une recette déterministe de SEC-5 (mise à jour de sécurité dont les tests restent cassés)
labels: [enhancement, duplicate]
---
## Contexte
Partie de : MCA-121.
Doublon de : MCA-22.

`SEC-5` (mise à jour de sécurité dont les tests restent cassés : jamais déployée) (scénario `NON JOUÉ`). Aucune recette déterministe connue ; la règle est couverte par les tests unitaires (`validate_policy`). **À étudier** : concevoir une variante de `demo-break` dont la correction est hors de portée de l'IA (fichier de test interdit) pour la prouver en réel ; sinon l'accepter comme couverte hors cluster (à écrire au registre si l'utilisateur le décide)

## Attendu
- [ ] Recette conçue et jouée en réel, résultat noté
