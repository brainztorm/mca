---
title: MCA est une preuve de concept, et nos outils de développement ne sont pas le produit
labels: [documentation]
---
## Contexte
Demande de l'utilisateur, le 02/11/2026, pendant la conception d'MCA-310 : noter, pour l'issue et pour tout le projet, deux nuances que chaque agent doit comprendre, « pour ne plus revenir sur ce sujet ».

La première : relancer le Day-0, le cycle court du contrôleur et réinstaller sont nos outils pour développer MCA, pas la façon dont le produit se met à jour. Le produit visé est une installation, puis un administrateur qui administre la plateforme, mises à jour comprises, par le dépôt d'infra GitOps. L'agent d'MCA-310 avait confondu les deux.

La seconde : MCA est une preuve de concept, qui ne part pas en production pour l'instant. Le présent vise ce qui marche et démontre le concept, avec les valeurs par défaut (clés, mots de passe) ; le perfectionnement se propose dans des issues de `future/`.

La référence (`docs/vision.md`, règles de gestion) et la conception d'MCA-310 sont mises à jour par MCA-310, sur sa branche, et rejoindront `main` avec elle.

## Attendu
- [x] Règle n° 4 ajoutée à `AGENTS.md` §1, avec la citation de l'utilisateur
- [x] Skills alignées : `user-arbitration` (aucune option de perfectionnement dans un arbitrage du présent) et `controller-short-cycle` (outil de développement)
