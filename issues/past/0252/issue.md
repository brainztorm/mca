---
title: Le mot de passe Forgejo personnalisé serait remis à la valeur de laboratoire à chaque redémarrage (plausible)
labels: [bug, security, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-334.

Le mot de passe Forgejo personnalisé serait remis à la valeur de laboratoire à chaque redémarrage de Forgejo : `passwordMode: keepUpdated` avec la valeur codée en dur dans `forgejo-values.yaml`, et le Day-0 ne la remplace pas. Cela rend MCA-107 (changer les mots de passe) inopérant

Où (relevé du point d'étape) : `forgejo-values.yaml:19-23` ; Day-0 `1349-1379`.

Correction proposée par le rapport : Passer le mot de passe à Helm (ou par `existingSecret`) ; retirer la valeur en dur. À confirmer par un essai.

## Attendu
- [ ] Corrigé, avec un test qui reproduit le constat et échoue avant la correction
- [ ] `bin/check_all.sh` vert ; déploiement sur le cluster de test quand le constat touche la plateforme
