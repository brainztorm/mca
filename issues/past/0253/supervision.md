# Supervision des tests de mise en production

Ce document transmet les lots d'MCA-253 définis dans `plan.md` et les preuves attendues du superviseur.

## Avant de commencer

L'accord réel de l'utilisateur pour exécuter les quatre tickets et orchestrer des agents est consigné dans le fil. Il autorise la poursuite autonome dans le périmètre choisi ; il ne donne aucun accord de fusion, d'installation ou d'accès aux secrets. Un seul agent d'exécution travaille MCA-253 à la fois. Le superviseur peut conduire un autre ticket indépendant en parallèle, avec au plus deux sujets actifs pour cette campagne.

Message de lancement du superviseur :

```text
Supervise MCA-253, tests des fonctions décisives de mise en production. L'utilisateur a demandé la conception, le plan, l'exécution et l'orchestration adaptée des tickets MCA-253, MCA-288, MCA-358 et MCA-287, sur quatre branches distinctes, sans questions pendant son absence. Lis le fil, research.md, design.md et plan.md. Valide les documents puis confie L1 ; relis et vérifie la livraison avant L2. Tu ne modifies aucun code dans le clone de l'exécuteur. Tes vérifications se font dans ton propre clone jetable sous /tmp obtenu depuis la branche publiée. Pas de fusion, de cluster, de secret, de logiciel installé ou de modification d'un autre dossier de travail.
```

Une difficulté routinière de mise en œuvre revient au superviseur, qui la résout dans le périmètre autorisé ; elle ne déclenche pas de question à l'utilisateur. Une limite de permission ou une impossibilité réelle est décrite factuellement, sans prétendre qu'une preuve a réussi.

| Lot | Objet | Geste de l'utilisateur | Transmission |
|---|---|---|---|
| L1 | Classe de tests, mutations, contrôles et documentation (`plan.md`) | Aucun | Agent d'exécution dans son clone exclusif ; durée non mesurée, contrôle complet inclus |
| L2 | Revue de la livraison et clôture (`plan.md`) | Aucun ; fusion ultérieure distincte | Superviseur puis agent de suivi ; un seul écrivain sur la branche |

## L1 — Prompt d'exécution

Prérequis : documents validés par le superviseur, branche propre et à jour de sa propre publication, aucun autre agent dans le dossier d'exécution.

```text
Tu exécutes L1 d'MCA-253 dans /tmp/mca-tests-night.fB3EXH/mca-253, branche mca-253-tests-production. Tu travailles seul : aucun sous-agent. Lis AGENTS.md, PROJECT_RULES.md §4, les règles de tests, design.md et plan.md.

L'utilisateur a demandé explicitement de réaliser MCA-253 de bout en bout, conception puis implémentation, ainsi que trois autres tickets, sur des branches séparées et sans questions pendant son absence. Son accord est cité dans comments.md ; le superviseur a validé les documents. Tu ne transformes pas cet accord en autorisation de fusion ou d'action de plateforme.

Exécute exactement L1 : vraie wait_production, vrai app_synced_at, horloge simulée, cas du design et raccordement à finish_promotion. Préserve tous les tests existants ; doubles uniquement aux frontières et références restaurées. Aucun code produit modifié. Aucun nouveau module, aucune modification de check_all.sh, aucun logiciel installé, cluster ou secret. Garde les ressources de vérification raisonnables : MCA_CHECK_PROCESSUS=4, verrou normal, journal unique, états jetables définis par chaque test. Pour le contrôle complet, applique l'environnement précis de plan.md (Python existant au PATH, aucune MCA_ETAT_FICHIER globale).

Prouve les résultats avec la classe puis le module, les mutants jetables et le contrôle complet. Les commandes et résultats exacts vont dans validation.md et comments.md ; aucune réussite déclarée pour un test non exécuté ou sauté. Actualise docs/testing/strategy.md sans refonte des autres documents.

Avant commit de code : contrôle complet vert, diff relu et contrôle des règles conforme. Sujet MCA-253 : … de 72 caractères au plus, documentation avec les tests, push immédiat. À la fin : git status --short et git log @{u}.. vides. Rapporte commit, fichiers, résultats et limites au superviseur puis attends sa revue ; ne clôture pas seul. Toute difficulté est transmise au superviseur sans question utilisateur, sans assouplir les preuves ni élargir le travail.
```

## Vérification du superviseur

Dans un clone jetable propre contenant uniquement la tête publiée d'MCA-253 :

1. `git diff origin/main...HEAD --stat` puis lecture du diff : aucun code produit, aucun lanceur ou manifeste modifié ; les seules additions fonctionnelles sont les tests.
2. `PYTHONPATH=code/tests python3 -m unittest -v test_mca_controller.ProductionReadinessTests` : code 0, cas de la matrice effectivement joués et `OK`.
3. `PYTHONPATH=code/tests python3 -m unittest test_mca_controller` : code 0 et `OK`, afin de détecter un état global laissé modifié.
4. Rejouer les commandes de `validation.md` pour au moins un mutant et le témoin intact : échec pertinent du mutant, succès du témoin. Lire les autres preuves consignées.
5. Vérifier le journal complet de L1 ou rejouer la commande de `plan.md` si le diff change ou si une preuve reste incertaine. Exiger `EXIT=0` et `TOUS LES CONTRÔLES SONT VERTS`, en décrivant séparément les sauts.
6. `git status --short` et `git log @{u}..` : vides après publication du suivi.

L'entrée de supervision est ajoutée au fil avec la date, l'auteur, les commandes réellement rejouées, les résultats et les éventuelles limites. Le superviseur transmet son constat à l'unique écrivain de la branche pour publication.

## L2 — Clôture

Après validation de L1, l'agent de suivi coche les critères prouvés, retire `in progress` et publie le fil. Il déplace ensuite le dossier dans `past/` sans autre modification dans ce commit et pousse. Les contrôles propres aux documents restent permis ; aucun test de code n'est relancé pour le seul déplacement. Le compte rendu final donne les commits, chaque fichier modifié, les preuves et l'absence de modification de plateforme. Aucune commande de fusion n'est exécutée ; la branche reste disponible pour le contrôle avec l'utilisateur.
