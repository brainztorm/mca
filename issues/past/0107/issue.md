---
title: Changer les mots de passe par défaut (Forgejo ci-admin, SonarQube admin)
labels: [security, duplicate]
---
## Contexte
Reprise de U2.
Doublon de : MCA-334.

Les mots de passe administrateur de Forgejo (`ci-admin`) et de SonarQube (`admin`) sont des valeurs de laboratoire, publiées dans le modèle de secrets et les manuels. Ils sont acceptables pour un essai, avec l'obligation documentée de les changer avant tout usage durable ; `--verify` le rappelle à chaque passage.

À noter avant de le faire : le constat MCA-252 (plausible) dit que le mot de passe Forgejo personnalisé serait remis à la valeur de laboratoire à chaque redémarrage de Forgejo.

## Attendu
- [ ] Mots de passe changés dans `mca.secrets.env`, plateforme réinstallée
- [ ] `--verify` ne signale plus de mot de passe par défaut
