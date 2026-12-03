Ce plan décrit l'intégration explicitement demandée par l'utilisateur, sans modification d'MCA-354 ni fusion dans main.

## 1. Synchronisation et nettoyage

Publier sur origin les références conservées d'MCA-253, MCA-273, MCA-287, MCA-288, MCA-358 et MCA-359. Vérifier l'ascendance dans main, l'état des tickets et les références encore présentes dans les tickets actifs avant de supprimer une branche. Conserver toute branche incertaine et demander l'arbitrage.

## 2. Intégration

Créer mca-360-integration-travaux-nuit depuis origin/main à 71d955e. Réunir les cinq branches autorisées dans une fusion à parents multiples. En cas de conflit, préserver les ajouts de chaque branche, en particulier les inscriptions test_run_repair, test_shell_inventory et test_gitops_yaml dans bin/check_all.sh. Aucun changement d'MCA-354 ni développement opportuniste.

## 3. Vérification et livraison

Relire les différences, contrôler l'inventaire des fichiers et lancer bin/check_all.sh avec un journal unique. Résoudre seulement les incompatibilités nécessaires à cette intégration, sans assouplir les assertions. Après verdict vert, commiter la fusion et pousser la nouvelle branche avec son suivi. Vérifier l'ascendance des six têtes d'origine, la propreté locale et l'absence de commit non poussé. La fusion dans main n'est pas demandée.
