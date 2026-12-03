Ce document donne les contrôles du plan d'intégration, exécuté ici au premier plan sans sous-agent.

## Conditions

L'utilisateur a explicitement demandé la création de la branche, l'intégration des cinq travaux avec main et les tests. Il a ensuite exclu MCA-354, où travaille un autre agent. Les modèles de délégation ne sont pas applicables : aucune orchestration n'est autorisée pour cette tâche.

## Lot unique

Exécuter les étapes de plan.md dans /Users/fire/code/projects/arm/mca, branche mca-360-integration-travaux-nuit. Vérifier les références et l'état local avant chaque geste. Le nettoyage ne concerne que les branches entièrement incluses dans main et sans besoin actif identifié ; toute incertitude conserve la branche. L'intégration garde les cinq parents de branche et main, ainsi que les contrôles ajoutés par chacun.

Vérifications : git diff --check ; contrôle complet avec journal unique ; contrôle des règles CONFORMES ; git merge-base --is-ancestor pour chaque parent après commit ; comparaison des têtes main et MCA-354 à leurs valeurs initiales ; git status --short et git log @{u}.. vides après push. Tout échec réel reste consigné et interdit de déclarer la livraison verte. Aucune fusion dans main, installation de logiciel ou intervention sur une plateforme.
