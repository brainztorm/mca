# Supervision de l’implémentation

Ce document fixe le lot et ses contrôles. Les comportements à livrer sont dans `plan.md`.

## Prérequis

L’utilisateur approuve le plan d’exécution et le passage dans `present/`. L’exécution se fait au premier plan. Toute délégation éventuelle exige un accord d’orchestration distinct. Dans ce cas, le superviseur utilise son propre clone dans `/tmp`, hors de tout dossier de travail d’un autre agent.

## Lot unique — reprise visible dans la console

```text
Exécuter le plan d’MCA-399 après accord explicite. Lire AGENTS.md, PROJECT_RULES.md §4 et le plan. Dans /Users/fire/code/projects/arm/mca, retrouver la branche mca-399-reprise-api-depuis-le-mac ou la créer si elle n’existe pas. Travailler au premier plan et limiter les changements à la reprise, à la propagation des messages, aux contrôles indiqués et au manuel de vérification. Vérifier les quatre cas du plan avec les doublures existantes. Consigner les résultats réels dans le fil de l’issue sur main et pousser le commit d’implémentation sur sa branche. Rendre compte de l’état Git et demander un accord distinct avant toute fusion.
```

## Vérification

1. `bash code/tests/test_kube_context.sh` et `bash code/tests/test_plateforme.sh` réussissent et confirment le nombre de tentatives, le contexte employé et le résultat de la reprise.
2. `python3 -m unittest discover -s code/tests -p test_console_deroule.py` réussit et confirme que le bilan contient la cause et le geste correctif.
3. Avant fusion, `bin/check_all.sh` retourne le code 0 et « TOUS LES CONTRÔLES SONT VERTS ». Le fil donne les commandes et résultats observés. Après publication, `git status --short` et `git log @{u}..` sont vides.
