# Superviser la réalisation de la démonstration MCS + interface

Ce document fournit les consignes de réalisation et les preuves à relever pour chaque lot de `plan.md`.

## Démarrage

Le ticket et les décisions se lisent sur `main`. L’exécution attend l’accord sur le plan et le passage dans `present/` attend son accord explicite. Le superviseur garde son propre dossier de travail. Pour vérifier indépendamment une livraison, il peut utiliser son propre clone sous `/tmp`. L’exécuteur travaille depuis son propre dossier autorisé. Chaque intervenant cherche d’abord la branche d’issue distante et reprend son dernier commit poussé. Nom proposé si elle est absente : `mca-401-demo-mcs-public`. Aucun worktree requis.

Message de démarrage pour la session de supervision, à accompagner de l’accord réel de l’utilisateur :

```text
Supervise MCA-401 selon plan.md et supervision.md. Lis AGENTS.md, PROJECT_RULES.md §4 et le fil sur main. Cite l’accord réellement donné et sa portée. Écris exclusivement les tests de réception. L’autre exécuteur écrit le code de la démo, y compris le pilote Playwright. Utilise une session d’exécution distincte ou, seulement si l’utilisateur autorise explicitement l’orchestration, les délégations prévues. Vérifie les preuves sur le commit livré avant de valider un lot.
```

## Tests et transmission

Après autorisation, le superviseur prépare le lot T. Point d’entrée proposé pour les commandes ci-dessous : `code/tests/test_demo_mcs_public.py`, classes `PreparationTests`, `ComparaisonTests` et `ProductionTests`. Réutiliser les doubles déjà fournis par `test_console_deroule.py` et les relevés de `test_mcs_ui_proof.py`. Piloter le parcours par les actions offertes au présentateur. Tester aussi les faux positifs du tableau de `technical-design.md` : une panne du navigateur, un mauvais commit, une fusion anticipée, un ancien déploiement sain. Les tests sont indépendants des noms d’aides internes que choisira l’exécuteur. Pour toute preuve rouge, distinguer un échec d’assertion attendu d’une erreur d’import, de préparation ou de collecte.

Transmettre à chaque lot le préambule suivant, le bloc du lot, le commit de départ et la citation de l’accord effectif. Les lots de code peuvent se suivre dans la même session de l’exécuteur. Le lot réel se fait dans une session qui a accès au banc et permet la présentation au premier plan.

```text
Tu réalises uniquement le lot indiqué du ticket MCA-401. Lis la fiche, design.md, technical-design.md et plan.md à jour sur main, ainsi que les décisions du fil. Travaille dans ton propre dossier autorisé sur la branche de l’issue. Réutilise la recette existante. Les textes du terminal et les 14 onglets sont ceux de la conception validée. Laisse les tests de réception au superviseur. En cas d’échec, établis la cause et corrige ton code. Si un test contredit la conception, signale le critère et la preuve au superviseur. Les améliorations hors parcours restent hors du lot. Publie le code sur la branche de l’issue et rends le commit, les fichiers et les résultats observés.
```

### Lot 1 — projet et arrivée du correctif

```text
À partir du lot T livré, réalise la préparation et les onglets 1 à 6 du plan. Reprends le menu et le terminal actuels. Fais précéder le départ visible par la préparation du projet et la pause de connexion. Utilise les liens directs de la recette rapide. Vérifie qu’un second relevé du même événement n’ouvre pas de doublon et que quitter après la préparation respecte les autres projets. Les anciennes recettes doivent conserver leur comportement.
```

Depuis la racine du clone de validation, `PYTHONPATH=code/tests python3 -m unittest test_demo_mcs_public.PreparationTests` doit rendre `OK`. Contrôler le périmètre du lot avec `git diff --stat main...HEAD`.

### Lot 2 — les deux régressions puis les deux réparations

```text
À partir du commit validé du lot 1, réalise les étapes 2 et 3. Le pipeline de Renovate s’arrête aux tests unitaires. Montre aussi le test Playwright sur une instance du commit exact, avant l’IA. Avant et après réparation, présente les mêmes contrôles sur des données initiales comparables. Le navigateur est au premier plan avant le geste, les pages restent consultables, la fusion attend le présentateur. Un autre pipeline, un test sauté ou une panne ne valide pas le parcours. Montre les résultats et les explications dans les emplacements existants.
```

`PYTHONPATH=code/tests python3 -m unittest test_demo_mcs_public.ComparaisonTests` doit rendre `OK`. Vérifier notamment la séquence des ouvertures et des portes de réparation et fusion. Si une partie commune du navigateur ou du déroulé a changé, sélectionner les tests existants de ce chemin.

### Lot 3 — déploiement, observation et sortie

```text
À partir du commit validé du lot 2, réalise l’étape 4. Vérifie que la version présentée au vert est celle promue et disponible. Ouvre successivement la PR fusionnée, la fiche Argo CD du projet et l’application de production par le relais local. Laisse le temps d’essayer l’application. Vérifie la sortie ciblée, l’interruption et le rejeu. Une panne ou une preuve manquante donne une explication simple. Réutilise la preuve de production existante et limite les changements aux besoins de cette démo.
```

`PYTHONPATH=code/tests python3 -m unittest test_demo_mcs_public.ProductionTests` doit rendre `OK`. Vérifier en particulier la présence d’un autre projet dans les doubles de nettoyage et le cas d’un relais en panne. Au fil des lots, consigner les tests réellement exécutés et leurs résultats sur le commit livré.

### Lot 4 — preuve sur le Mac et clôture

```text
Reçois le commit livré sur le banc mono-Mac prévu pour MCA-401, après les contrôles de cluster-health. Passe par le menu Tests de la console. Suis les pauses et les onglets du tableau de design.md, regarde le geste Playwright avant et après réparation, reviens à l’onglet 8, puis essaie l’application finale. Vérifie les effets de Quitter sur le projet dédié et la conservation des autres projets. Note les résultats réels et la version testée. Si un écart survient, indique le premier écran concerné et ce qui était visible.
```

Le banc configuré est FastBookPro, répertoire `/Users/fire/code/projects/arm/mca`, contexte `mca-cluster-context` selon `config/mca.env`. Relever l’état initial et respecter une éventuelle réservation du banc. Vérifier `scutil --get LocalHostName` et `git rev-parse HEAD`, puis ouvrir `bin/console_mca.sh`. Écrire dans le fil la machine, le contexte, le commit et les résultats observés. Une preuve par doublures ne coche pas les critères visuels. Le superviseur vérifie le lot sur les preuves disponibles et rend compte des écarts. L’essai réel et le contrôle final sont les lots susceptibles de prendre du temps ; leur durée pour cette démo reste à mesurer.

À la validation avant fusion, exécuter `bin/check_all.sh` selon AGENTS.md §3 et exiger le code 0 et le bilan vert. Les preuves sont consignées avec date et auteur dans `comments.md` sur `main`. Cocher les critères prouvés. La fusion se propose séparément à l’utilisateur. Le déplacement dans `past/` suit les règles de clôture du dépôt.
