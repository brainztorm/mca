# Retirer un projet : qu'il n'en reste rien sur la plateforme

Décision déjà prise par l'utilisateur (01/11/2026, fil de l'issue) : quand on retire un projet, les copies de son code gardées par le
contrôleur sont effacées avec lui. Ce document pose la seule question qui reste : **par quel chemin un vrai projet est-il retiré ?**

## 1. Situation actuelle

Il existe deux sortes de projets, et deux façons de les retirer.

- **Projets de démonstration** (`demo-break`, `demo-vuln`, ceux de la recette) : une commande fait tout,
  `bin/acceptance_mca.sh project remove NOM`. Elle efface le dépôt, le GitOps, Woodpecker, SonarQube, le contrat, puis demande au
  contrôleur d'oublier le projet (route `forget-project`). Seul manque : les copies du code (« archives »), qui restent 14 jours.
  C'est ce que corrige cette issue.
- **Vrais projets** (déclarés dans `config/projects.yaml`) : **aucune commande**. Le manuel (`docs/manuals/administrator/projects.md`)
  dit de tout supprimer à la main (dépôt Forgejo, dossiers GitOps, entrée Woodpecker, entrée de `projects.yaml`), puis de rejouer le
  Day-0. **Personne ne demande alors au contrôleur d'oublier le projet** : seul le kit de recette appelle `forget-project`
  (`bin/acceptance_mca.sh`). Le contrôleur garde donc, sans limite de durée, les tâches, dettes de sécurité et scans du projet
  retiré ; il ne retire une ancienne tâche que si une nouvelle PR reprend son numéro (`code/mca_controller.py`,
  `retire_recycled_task`). Les copies du code, elles, partent au bout de 14 jours.

Pour ajouter un vrai projet, en revanche, une commande existe : déclarer le projet dans `config/projects.yaml`, créer son dépôt avec son
code et sa base GitOps, puis `bin/mca-init-day0-kiac_mca.sh --add-project NOM`.

## 2. Question, et pourquoi c'est à l'utilisateur de décider

**Le retrait d'un vrai projet doit-il, lui aussi, ne rien laisser sur la plateforme, et par quel moyen ?** C'est un choix de périmètre
et d'exploitation : il fixe ce que l'administrateur aura à faire le jour où il retirera un projet, et ce qui restera de ce projet.

## 3. Options

### 3.1 Projets de démonstration seulement
- *Ce qui se passe* : `project remove` efface aussi les copies du code. Un vrai projet retiré à la main laisse, comme aujourd'hui, ses
  tâches et ses dettes dans la mémoire du contrôleur, sans limite, et ses copies de code pendant 14 jours.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : rien de nouveau à faire ; le contrôleur garde la trace des projets retirés à la main.
- *Pour les applications qui passent dans la chaîne* : aucun effet sur ce qui est déployé.
- *Coût* : le plus faible (une correction et son test). *Réversibilité* : totale.

### 3.2 En plus, une étape « faire oublier le projet au contrôleur » dans le retrait à la main
- *Ce qui se passe* : le manuel ajoute une étape à la procédure manuelle (une commande à taper) ; le contrôleur oublie alors le projet et
  efface ses copies de code, comme pour un projet de démonstration.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : une étape de plus à ne pas oublier, dans une procédure déjà longue et entièrement manuelle ; un oubli
  laisse la même trace qu'aujourd'hui.
- *Pour les applications* : aucun effet sur ce qui est déployé.
- *Coût* : faible (la correction de 3.1, une petite commande, le manuel). *Réversibilité* : totale.

### 3.3 Une vraie commande de retrait, symétrique de `--add-project`
- *Ce qui se passe* : `bin/mca-init-day0-kiac_mca.sh --remove-project NOM` (nom proposé) fait tout en une fois, avec une
  confirmation où l'on tape le nom du projet : dépôt, GitOps, Woodpecker, SonarQube, contrat, oubli par le contrôleur, copies du code.
  La procédure manuelle disparaît du manuel.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : une seule commande, avec son contrôle (comme le veut la règle du préflight, `AGENTS.md` §6, point 9) ;
  rien ne peut être oublié.
- *Pour les applications* : la production du projet retiré s'arrête au moment de la commande, comme avec le retrait manuel.
- *Coût* : le plus élevé (une commande destructrice, ses tests, sa confirmation, le manuel), à estimer au moment du plan ; elle peut
  reprendre une grande partie de `project remove`. *Réversibilité* : totale pour le code ; un projet retiré, lui, ne se récupère pas
  (c'est le but).

## 4. Si l'utilisateur ne décide pas

Cette issue suit l'option 3.1 : les projets de démonstration ne laissent plus rien, et un vrai projet retiré à la main laisse ses traces
dans le contrôleur. Aucun vrai projet n'a été retiré à ce jour : le risque ne se présente qu'au premier retrait.

## 5. Recommandation

**3.3**, mais pas dans cette issue : une issue à part, à faire avant le passage en production. C'est la seule option où le retrait d'un
vrai projet ne dépend pas de la mémoire de l'administrateur, et elle suit la règle du projet (« une mise en service en une commande »).
Cette issue-ci reste limitée à 3.1, que la commande de 3.3 réutilisera.

## 6. Tâches bloquées et tâches qui avancent

- Peut avancer sans réponse : la correction de 3.1 (effacer les copies du code au retrait d'un projet de démonstration), sur l'accord
  d'exécution de l'utilisateur.
- Attend la réponse : la procédure de retrait d'un vrai projet (manuel, ou nouvelle commande).

*Détails techniques pour l'agent* : `forget_project` (`code/mca_controller.py`) doit effacer `bundles/<dépôt>-*.tgz` et les captures
`ui-artifacts` du projet ; `retire_recycled_task` ; appel de `forget-project` dans `bin/acceptance_mca.sh` (retrait et remise à zéro) ;
manuel `docs/manuals/administrator/projects.md` ; tableau des commandes `docs/manuals/commands/all-commands.md` §2.4 (lu par la console).
