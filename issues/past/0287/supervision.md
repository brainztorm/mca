# Supervision d'MCA-287

Ce document transmet les lots de `plan.md` et leur contrôle indépendant.

## Organisation

L'accord utilisateur cité au fil permet l'orchestration et l'exécution autonome des quatre tickets nommés, sans nouvelle question entre les étapes. Un exécuteur par issue, au plus deux exécutions indépendantes en parallèle ; les contrôles complets gardent leur verrou normal. Dossier d'exécution exclusif : `/tmp/mca-tests-night.fB3EXH/mca-287`, branche `mca-287-tests-shell`. Le superviseur travaille dans son propre clone sous `/tmp` et lit les livraisons via Git ; aucun accès au dossier d'un autre agent.

Application de la précision utilisateur sur le coût : MCA-287 est exécuté après la validation d'MCA-288, par un agent déjà présent, sans sous-agent. Les tests ciblés et la preuve de sensibilité précèdent un seul contrôle complet final. La revue ne répète pas ce contrôle s'il est vert sur le code livré et qu'aucun doute ne reste ; elle rejoue le module et une preuve négative.

Message de lancement :

```text
Supervise MCA-287 selon l'accord utilisateur au fil et les documents research.md, design.md et plan.md. Fais exécuter L1 dans le clone exclusif prévu, vérifie la livraison publiée, puis confie L2. Les corrections dans le périmètre se règlent sans solliciter l'utilisateur absent. Aucun code corrigé dans le clone d'un autre agent, aucune fusion, installation, action de cluster ou lecture de secret.
```

| Lot | Objet | Geste utilisateur | Transmission |
|---|---|---|---|
| L1 | Implémentation et preuves du plan | Aucun | Un agent d'exécution ; durée à mesurer |
| L2 | Revue, suivi et clôture | Aucun | Superviseur puis unique écrivain de la branche |

## Prompt L1

```text
Tu exécutes MCA-287 dans /tmp/mca-tests-night.fB3EXH/mca-287, branche mca-287-tests-shell. Lis AGENTS.md, PROJECT_RULES.md §4, les règles de tests et les documents de cette issue. Aucun sous-agent.

L'utilisateur a explicitement demandé la conception, le plan puis l'implémentation d'MCA-253, MCA-288, MCA-358 et MCA-287 de bout en bout, sur des branches séparées, avec orchestration modérée et sans questions pendant son absence. L'accord est au fil et la conception est validée par le superviseur.

Réalise seulement L1 de plan.md et tous les cas de design.md. N'installe rien, ne touche aucun cluster, aucun secret, aucun dossier d'un autre agent. N'assouplis aucun test. Si une difficulté routinière exige une précision de conception, transmets-la au superviseur pour décision interne, sans question à l'utilisateur.

Documente chaque preuve réellement jouée, les mutants et le témoin dans validation.md et comments.md. Le contrôle complet doit être vert avant tout commit de code, avec MCA_CHECK_PROCESSUS=4, état jetable et journal mktemp unique. Une erreur de permissions n'est pas une preuve produit : utiliser l'escalade d'outil adaptée au même test autorisé. Aucun test de code pour un commit seulement documentaire.

Commit MCA-287 de 72 caractères au plus, docs dans le même commit, push immédiat ; rendre git status --short et git log @{u}.. vides. Envoie le commit, les fichiers et leurs raisons, les résultats et limites, puis attends ma revue avant clôture.
```

## Vérification indépendante

1. Lire le diff publié et vérifier les limites de fichiers de `plan.md`.
2. Dans un clone de revue propre, lancer `PYTHONPATH=code/tests python3 -m unittest -v test_shell_inventory` : code 0 et tous les cas du design exécutés.
3. Rejouer une mutation décrite dans `validation.md` et le témoin intact ; comparer les diagnostics, sans prendre une erreur d'environnement pour une preuve.
4. Lire la preuve du contrôle complet ; la rejouer si le diff a changé ou si un doute reste. Attendu : code 0 et verdict complet vert ; les limites effectivement rencontrées sont nommées.
5. Faire publier au fil le constat daté du superviseur avec le commit relu et les commandes réellement rejouées, puis clôturer selon L2. Déplacement seul dans son commit, push immédiat. La fusion reste réservée à l'utilisateur.

## Résultat

L1 livré en `3246b80`, puis ajusté en `bf6a68f` après revue : deux emplacements textuels déplacés pour la compatibilité des branches et une fixture rendue indépendante de la recherche d'un dépôt Git parent. La supervision approuve le résultat final le 04/11/2026 : preuves ciblées et mutants relus, 423 tests communs verts dans un seul processus sur la tête MCA-354 `448b72c`, aucune collision textuelle restante dans les trois fichiers communs comparés sur copies. Les commandes, versions, journaux et limites sont dans `validation.md` et `comments.md`.

L2 autorisé : critères cochés, étiquette retirée, constat publié ; déplacement documentaire seul vers `past/` après le commit de clôture. Aucun nouveau contrôle de code et aucune fusion de branche.
