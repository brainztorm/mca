---
title: Un journal à soi pour chaque contrôle complet
labels: [documentation]
---
## Contexte
Partie de : MCA-313.

Relevé à la revue de la branche `mca-313-setup` (01/11/2026). La commande de contrôle d'`AGENTS.md` §3 écrivait toujours dans `/tmp/check.log`, un fichier que partagent tous les agents du Mac. Dans la nuit du 31/10 au 01/11/2026, deux agents ont lancé le contrôle complet en même temps (l'un pour MCA-313, l'autre dans `arm/gitops-test-fast-1`) : le journal de l'un portait « TOUS LES CONTRÔLES SONT VERTS » puis un « ÉCHEC » venu de l'autre, et un commit (`f161967`, MCA-313) a été fait sur la foi de ce journal mêlé (vert après vérification dans un journal à part). Règle de l'utilisateur : chaque contrôle écrit dans son propre journal.

## Attendu
- [x] Commande d'`AGENTS.md` §3 et de `docs/manuals/commands/cheatsheet.md` §10 : journal créé par `mktemp`
- [x] Règle expliquée dans `.claude/rules/checks-and-tests.md`
- [x] `AGENTS.md` reste sous 15 000 octets
