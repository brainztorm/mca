---
name: doc-check
description: Après toute modification, cherche dans tous les documents ce qui est devenu faux ou incomplet et le corrige dans le même commit ; reporte une décision fonctionnelle dans les règles de gestion.
---
# Tenir la documentation à jour

Cette procédure dit quoi chercher dans les documents après toute modification, et où reporter une décision fonctionnelle de l'utilisateur (`AGENTS.md` §6, points 7 et 8).

7. **Documentation à jour, toujours** : toute modification de comportement, d'option, de procédure ou de règle se reflète **dans le même commit** dans l'issue (cases, fil) et dans les documents impactés : `docs/manuals/administrator/` (exploitation, options, règles de gestion), `docs/manuals/developer/` (ce que voit un développeur), `docs/architecture/inventory.md` (inventaire).
   **Règle permanente de l'utilisateur (21/10/2026)** : après **chaque** modification (code, configuration, procédure, décision), sans attendre qu'on le demande, rechercher (`grep -rn` sur `*.md`) le nom de la commande, de l'option, de la fonction, de la variable et le comportement touchés dans **tous** les documents (`README.md`, `README.fr.md`, `AGENTS.md`, `PROJECT_RULES.md`, `docs/manuals/commands/all-commands.md`, `docs/manuals/commands/cheatsheet.md`, `docs/manuals/administrator/`, `docs/manuals/developer/`, `docs/architecture/`, `docs/quickstart/`, `docs/testing/strategy.md`, `docs/vision.md`) ; mettre à jour tout passage devenu faux ou incomplet ; citer au compte rendu les documents vérifiés et ceux modifiés.
   Pour les deux documents lus par le code (`docs/manuals/commands/all-commands.md` et `docs/architecture/controller.md`), suivre `.claude/rules/docs-read-by-code.md`.
8. **Règles de gestion** : toute décision **fonctionnelle** de l'utilisateur (comportement de la chaîne, ce qui bloque ou non, phases, priorités) est reportée dans le manuel administrateur, `docs/manuals/administrator/business-rules.md`, **seul endroit** des règles de gestion ; une tâche ou un arbitrage ne peut pas contredire ces règles.
