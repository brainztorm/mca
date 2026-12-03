# Audit indépendant du dernier lot MCA-389

Sur MacStudio1, dans `/Users/fire/code/projects/arm/mca`, évalue si MCA-389 est prêt pour une décision de fusion. L’utilisateur a suspendu la réception pour obtenir un avis indépendant. Travaille en lecture seule, par `git show`, `git diff` et consultation des journaux. Rends ton avis dans ta réponse. L’audit exclut toute modification du dépôt, du cluster, des branches et du cache, toute reconstruction et tout accès aux secrets. L’utilisateur décidera des suites.

## Références

Lis dans l’ordre `AGENTS.md`, `PROJECT_RULES.md`, puis sur `main` les documents du ticket MCA-389 : `issue.md`, `table-parite.md` (version validée à `b5ba8321`), `design.md` (questions 36 à 40), et la fin de `comments.md`. Consulte ensuite `plan.md`, `supervision.md` et `commands.md`. Les décisions applicables sont 1.2, 2.1, 3.1, 4.1 et 5.1.

| Objet | Révision |
|---|---|
| Base des contre-épreuves | `60b4edb4d4dfea143a97bc6817fc45f4b18df3c3` |
| Unique fabrication complète du kit | `40d3a77d9559fa87d145b1231c3a3dc50b618e67` |
| Code à auditer sur `mca-389-tube-migration` | `0d6d5c5095229fdf04a8c73799b6eb98975d76a6` |

Les journaux locaux sont sous `.local/state/mca389-survey-20261130/` et `.local/state/mca389-reception-<SHA complet>/`. Le fil indique le nom de chaque preuve. Une copie du dépôt sur un autre poste peut ne contenir aucun de ces journaux. Dans ce cas, précise quelles conclusions tu peux établir à partir du code et quelles preuves restent inaccessibles.

## Contrôles attendus

1. Pour chacune des 23 lignes P01–P07, V01–V09, M01–M03, O01–O02 et G01–G02, confronte les lignes exactes de la référence Bash/Python, le chemin Go réellement exécuté et ce que vérifie le test. Vérifie le motif de l’échec sur `60b4edb4` et le succès sur le candidat. Un échec de compilation ou de préparation du banc ne démontre pas le défaut fonctionnel. Réconcilie le total des 17 commandes du lot et des 45 hors lot.
2. Contrôle l’intangibilité avec la commande ci-dessous. Vérifie les huit paquets de `FrozenGoPackages`, les types du domaine, les ajouts de `map[string]any` et de `//nolint`. Examine C-145 et C-146, les refus avant mutation, l’autonomie en clone purgé, le confinement effectif des scripts et la condition du repli SSH.
3. Rattache chaque preuve à son SHA, au binaire exécuté et à l’état réel de la plateforme. Porte une attention particulière à P03 (installation fraîche sur banc, plateforme réelle déjà finalisée en Bash), au CronJob temporairement aligné sur l’image Go, aux verdicts de V01–V09, à la restitution après M01/M03 et aux options effectivement passées à `fleet status`. Vérifie aussi ce que l’essai jetable permet de conclure sur la disparition du 29 novembre.
4. Vérifie les résultats de vet, race, lint, des contrats C-112 à C-115, C-145 et C-146 sur leurs cibles, du contrôle Go isolé et du contrôle Bash complet. Vérifie chaque `EXIT`, les cas sautés, les délais dépassés, les reprises et les SHA. Sépare les preuves sur kit distribué des passages sur exécutable temporaire.

```sh
git diff --name-status origin/main...0d6d5c50 -- bin code/mca code/mca_controller.py code/mca_core.py code/forgejo_restore.py config code/gitops docs legacy
```

## Trois questions pour ton avis

1. Le Bash signale une base OSV d’état inconnu quand le dernier passage Renovate ne l’a pas journalisée. Sur le même état, Go a trois réserves et Bash quatre, tous deux avec code 0. Cet écart relève-t-il d’une des 23 lignes ou empêche-t-il de recevoir l’interchangeabilité demandée ? Cite la fonction et le critère.
2. La fabrication de 54 binaires et six images est à `40d3a77d`. Trois correctifs ultérieurs portent le code à `0d6d5c50`. Quels livrables contiennent réellement le code modifié ? Quelle preuve manque pour recevoir le kit, compte tenu de la contrainte d’une seule reconstruction ?
3. Cinq imports depuis les paquets actifs vers des paquets gelés figurent déjà dans la base. Vérifie leurs chemins et leurs usages. Comment concilier l’exigence « zéro import des 8 paquets gelés », le critère précis de la table et la décision 25.2 ? Indique si leur traitement relève du lot.

Commence ta réponse par ton verdict et les éventuels blocages. Joins une grille des 23 lignes avec référence, test, résultat et SHA. Pour chaque anomalie donne le chemin et la ligne, l’effet observable et la preuve manquante. Termine par un avis motivé sur chacune des trois questions et le minimum nécessaire avant décision de fusion.
