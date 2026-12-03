---
title: L'aide de platform_mca.sh --help affiche une directive interne shellcheck disable=SC2016 …
labels: [bug, duplicate]
---
## Contexte
Reprise de T94.
Doublon de : MCA-256.

L'aide de `platform_mca.sh --help` est imprimée depuis les commentaires d'en-tête du script, où se trouve une directive `shellcheck disable=SC2016` : elle s'affiche dans l'aide. Constat fait pendant MCA-230 ; cosmétique, environ 15 minutes.

## Attendu
- [ ] L'aide ne contient plus la directive (test dans `test_plateforme.sh`)
- [ ] `bin/check_all.sh` vert
