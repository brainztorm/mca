---
title: "Arbitrage : Deux fichiers .md lus par le code (all-commands.md et controller.md) : contrôlés comme du code, ou non, ou séparés en données"
labels: [documentation]
---
## Contexte
Reprise de D27.

Deux fichiers `.md` de MCA ne sont pas de la simple documentation : le code Go les lit directement (`docs/manuals/commands/all-commands.md` lu par `mca-console` pour l'aide des commandes, et `docs/architecture/controller.md` vérifié par `mca-check --only controller-doc`), tandis que le catalogue de commandes de `mca-console` est déjà séparé dans `code/internal/console/commands.toml`. Question : contrôler ces deux fichiers `.md` comme du code (contrôles ciblés avant commit), comme de la documentation (contrôle des règles seul), ou séparer entièrement les données de la documentation ?

Reporté par l'utilisateur : *« garde ça pour plus tard, c'est pas grave pour l'instant »* ; d'ici là, ils se traitent selon `.claude/rules/docs-read-by-code.md`. Les options et leurs conséquences sont dans `design.md`.

## Attendu
- [ ] Décision de l'utilisateur
- [ ] Règle reportée dans `AGENTS.md` et `.claude/rules/docs-read-by-code.md`
