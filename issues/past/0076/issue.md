---
title: "oMLX répond 500 « Model output contains an unrecoverable tool call » quand le modèle local produit un appel d'outil inexploitable : le SDK lève ConversationRunError, parfois APRÈS que l'agent a corrigé le fichier ; le worker jetait alors le correctif"
labels: [bug]
---
## Contexte
Reprise de F31.

Tâche de l'ancien suivi, faite avant la mise en place des issues ; son état et ses preuves se lisent dans `legacy/MCA_review.md` (§0.4, ligne de cette tâche ; détail au §8 ter pour les constats de l'audit du 13/10).

## Attendu
- [x] oMLX répond 500 « Model output contains an unrecoverable tool call » quand le modèle local produit un appel d'outil inexploitable : le SDK lève ConversationRunError, parfois APRÈS que l'agent a corrigé le fichier ; le worker jetait alors le correctif
