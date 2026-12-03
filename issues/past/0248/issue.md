---
title: Préproductions, production et SonarQube n'ont aucune limite réseau de sortie
labels: [security, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-334.

Préproductions, production et SonarQube n'ont aucune limite réseau de sortie (seulement des règles d'entrée). Le code non fusionné d'une PR, une fois en préproduction, joint la base de SonarQube (identifiants fixes), Forgejo, Woodpecker et Argo CD

Où (relevé du point d'étape) : `code/gitops/apps-gitops/bases/demo-app/networkpolicy.yaml:10` ; Day-0 `apply_network_policies` (`1224-1339`).

Correction proposée par le rapport : Interdire toute sortie par défaut dans ces namespaces (sauf le DNS et ce que le contrat déclare) ; règle d'entrée pour `sonarqube` ; mot de passe PostgreSQL aléatoire.

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat et échoue avant la correction
- [ ] `bin/check_all.sh` vert ; déploiement sur le cluster de test quand le constat touche la plateforme
