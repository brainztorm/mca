---
title: Le mot de passe administrateur de SonarQube apparaît en clair dans son journal d'accès
labels: [security, duplicate]
---
## Contexte
Partie de : MCA-313.
Doublon de : MCA-334.

Relevé pendant l'analyse des défauts de la preuve L7 d'MCA-313 (fil d'MCA-313, entrée du 01/11/2026 00:05), en lecture seule, sur le cluster de la preuve : le journal d'accès de SonarQube (`access.log` du pod) contient le mot de passe administrateur en clair, parce que la tâche du chart Helm qui le change le passe dans l'adresse de la requête. Toute personne ou tout programme qui lit ce journal (ou ses copies) obtient le compte administrateur, qui peut par exemple vider la porte qualité « MCA ».

Deux constats voisins, du même relevé : le mot de passe rangé dans le Secret `sonarqube-sonarqube-admin-password` n'est pas accepté par l'API de SonarQube (`api/authentication/validate` → `false`), alors que le Day-0 s'authentifie avec `SONAR_ADMIN_PASS` (`bin/mca-init-day0-kiac_mca.sh:116`) : deux mots de passe différents existent, et l'origine de l'écart n'est pas établie. Le Day-0 passe aussi ce mot de passe dans la ligne de commande de `curl` (`-u "admin:$SONAR_ADMIN_PASS"`, l. 1647 à 1667 et 2119), donc visible dans la liste des processus du Mac pendant l'appel.

Voisine : MCA-247 (le même mot de passe écrit dans le dépôt public `infra-gitops`).

## Attendu
- [ ] Le mot de passe administrateur de SonarQube n'apparaît plus dans aucun journal du cluster, avec un test qui reproduit le constat et échoue avant la correction
- [ ] L'écart entre le Secret `sonarqube-sonarqube-admin-password` et le mot de passe réellement en service est expliqué, puis corrigé ou documenté
- [ ] Le mot de passe ne passe plus dans la ligne de commande de `curl` (fichier de configuration lu sur l'entrée standard, comme pour oMLX dans `bin/setup_mca.sh`)
- [ ] `bin/check_all.sh` vert ; déploiement sur le cluster de test
