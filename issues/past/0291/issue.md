---
title: Des documents donnent encore les niveaux français de reset_mca.sh
labels: [documentation]
---
## Contexte
Partie de : MCA-241.

`docs/manuals/commands/all-commands.md`, que la console affiche, et d'autres documents donnent encore les niveaux français de `reset_mca.sh` (`plateforme`, `tout`, `recette` ; `docs/manuals/commands/all-commands.md`:371-382`, `legacy/readme_mca.md`) ; ces restes dépassent MCA-237, qui ne vise que des options.

## Attendu
- [x] Document corrigé
- [x] `bin/check_all.sh` vert, si le changement touche du code ou un document lu par le code
