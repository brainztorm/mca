---
title: Alléger MCA et accélérer les cycles de développement et de test
labels: [in progress]
---
## Contexte

Pour faire évoluer la preuve de concept MCA, il faut pouvoir modifier un composant, rendre la modification effective, lancer ou rejouer les tests concernés et obtenir rapidement un verdict exploitable. L’étude couvre les composants de la plateforme, la chaîne CI, l’installation et la remise en état des environnements de test, ainsi que les outils de développement comme le cycle court.

SonarQube est le premier cas à examiner. Il analyse les PR lorsque le contrat du projet l’active, applique la porte qualité MCA qui peut déclencher une réparation automatique et affiche la couverture des tests sur la branche principale (MCA-156). L’étude doit établir quelles fonctions sont utiles à la démonstration et ce que coûterait leur maintien ou leur remplacement.

## Attendu

- [x] Décrire les parcours d’itération depuis une modification jusqu’au verdict, en couvrant la construction, le redéploiement, la préparation des données et le lancement ou la relance des tests.
- [x] Relever les temps d’attente, les tâches répétées, la consommation de ressources et les manipulations nécessaires sur des parcours représentatifs. Distinguer les mesures des estimations.
- [x] Identifier ce qui peut être supprimé, remplacé ou simplifié dans la plateforme et ses outils de développement. Pour chaque possibilité, préciser le gain attendu, l’effort, les effets sur les tests et la facilité de retour arrière.
- [x] Comparer le maintien de SonarQube à des solutions plus légères selon les contrôles réellement utiles sur les PR, la restitution des résultats et les effets sur la réparation automatique.
- [ ] Discuter et consigner les simplifications à privilégier, les capacités nécessaires à la démonstration de la boucle MCO/MCS et les critères qui permettront de vérifier les gains.
