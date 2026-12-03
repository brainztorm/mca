---
title: Le mot de passe administrateur de SonarQube est écrit dans le dépôt public infra-gitops
labels: [security, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-334.

Le mot de passe administrateur de SonarQube (et celui de sa base) est écrit dans le dépôt Forgejo `infra-gitops`, qui est public. Le code d'une dépendance piégée qui s'exécute pendant les tests peut le lire, puis vider la porte qualité « MCA »

Où (relevé du point d'étape) : `mca-init-day0-kiac_mca.sh:1507` (`ensure_repo infra-gitops false`), `1525`, `1533-1534`.

Correction proposée par le rapport : Créer `infra-gitops` en privé ; mettre les mots de passe dans des Secrets Kubernetes.

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat et échoue avant la correction
- [ ] `bin/check_all.sh` vert ; déploiement sur le cluster de test quand le constat touche la plateforme
