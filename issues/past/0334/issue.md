---
title: Audit de sécurité de la plateforme avant son passage en production
labels: [security, wontfix]
---
## Contexte
La plateforme MCA n'est pas encore en production. Décision de l'utilisateur : un audit de sécurité aura lieu au moment du passage en production, et l'agent qui le fera s'appuiera sur les tickets de sécurité déjà notés dans `future/`.

Point de départ : les issues de `future/` à l'étiquette `security`, dont MCA-333 (le jeton donné aux pipelines ouvre aussi les commandes d'administration du contrôleur). Le 01/11/2026, ce sont MCA-54, MCA-98, MCA-107, MCA-235, MCA-242, MCA-246, MCA-247, MCA-248, MCA-251, MCA-252, MCA-265, MCA-266, MCA-267, MCA-268, MCA-269, MCA-271, MCA-275, MCA-276, MCA-306 et MCA-333 ; la liste est à refaire au moment de l'audit.

Regroupement du 07/11/2026, décidé par l'utilisateur (« 2.1 oui », question 2 du bilan du projet) : cette issue reprend MCA-54, MCA-55, MCA-107, MCA-246, MCA-247, MCA-248, MCA-251, MCA-252, MCA-265, MCA-266, MCA-267, MCA-268, MCA-269, MCA-271, MCA-272, MCA-275, MCA-276, MCA-327 et MCA-333, fermées comme doublons d'elle ; une case chacune à la fin d'« Attendu », le détail reste dans leur fil. Les cases qui précèdent sont celles de cette issue.

## Attendu
- [ ] Périmètre et méthode de l'audit décidés avec l'utilisateur, au moment du passage en production
- [ ] Chaque issue `security` de `future/` examinée : à corriger avant la production, plus tard, ou sans objet
- [ ] Compte rendu de l'audit dans le dossier de l'issue, une issue par défaut nouveau
- [ ] MCA-54 : chaque pipeline ne reçoit que les secrets dont il a besoin
- [ ] MCA-55 : plages réseau calculées, plus d'adresse écrite en dur
- [ ] MCA-107 : plus de mot de passe par défaut sur Forgejo et SonarQube
- [ ] MCA-246 : le jeton Forgejo du contrôleur ne fuit jamais dans un commentaire ni dans un journal
- [ ] MCA-247 : aucun mot de passe lisible sans compte dans le dépôt d'infra
- [ ] MCA-248 : préproductions, production et SonarQube limités en sortie réseau
- [ ] MCA-251 : la vérification de la signature de Woodpecker est réellement testée
- [ ] MCA-252 : un mot de passe Forgejo changé reste changé après un redémarrage
- [ ] MCA-265 : l'IA ne contourne pas le contrôle des tests par le code de l'application
- [ ] MCA-266 : le code d'un projet ne lit ni la clé de l'IA ni le jeton de la réparation
- [ ] MCA-267 : écrire dans le dépôt de déploiement ne donne pas tout le cluster
- [ ] MCA-268 : un worker ne joint que le port de l'IA sur le Mac
- [ ] MCA-269 : les tests ne peuvent pas changer ce qui sera construit
- [ ] MCA-271 : outils téléchargés à la construction vérifiés par somme de contrôle
- [ ] MCA-272 : images et paquets de construction figés
- [ ] MCA-275 : pas d'inscription libre sur Forgejo ni sur Woodpecker
- [ ] MCA-276 : les webhooks ne visent pas les services internes
- [ ] MCA-327 : le mot de passe de SonarQube n'apparaît dans aucun journal
- [ ] MCA-333 : le jeton des pipelines n'ouvre pas l'administration du contrôleur
