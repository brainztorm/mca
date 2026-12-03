---
title: Obtenir le jeton Woodpecker sans navigateur pendant l'installation
labels: [enhancement, duplicate]
---
## Contexte
Doublon de : MCA-346.
Pendant l'installation de la plateforme (MCA-313), une personne doit se connecter à Woodpecker par Forgejo dans le navigateur, autoriser l'application, puis copier son jeton personnel : c'est le seul geste qui reste au milieu d'une installation d'une à deux heures. MCA-313 le garde sous forme d'un geste guidé raccourci ; l'utilisateur a choisi de faire l'automatisme dans un second temps.

La recherche d'MCA-313 (`research.md` §3.7) montre que c'est possible : Woodpecker 3.17 donne le jeton par `POST /api/user/token` à partir d'une session (cookie `user_sess` et en-tête `X-CSRF-TOKEN` de `web-config.js`) ; l'utilisateur n'existe dans Woodpecker qu'après sa première connexion OAuth2 ; Forgejo 16 affiche la page d'autorisation à la première connexion, puis redirige sans rien demander pour une application confidentielle déjà autorisée. Une commande pourrait donc jouer la connexion avec le compte `ci-admin` : formulaire de connexion de Forgejo, page d'autorisation, retour vers Woodpecker, demande du jeton.

Ce n'est pas simple : formulaires web à lire (jetons anti-falsification), cookies entre deux sites, noms `.local` lents à résoudre (`AGENTS.md` §5), tests avec un faux Forgejo et un faux Woodpecker. La mise au point sur le cluster de test demande l'accord de l'utilisateur, `AGENTS.md` §2 interdisant à un agent de créer un jeton ou une session à sa place.

## Attendu
- [ ] Accord de l'utilisateur, cité dans le fil, pour créer des sessions et des jetons Woodpecker sur le cluster de test pendant la mise au point, et règle d'`AGENTS.md` §2 précisée en conséquence
- [ ] La commande d'installation obtient le jeton Woodpecker sans navigateur, le range dans `.local/secrets/` (`0600`) sans jamais l'afficher, et revient au geste guidé si une étape échoue
- [ ] Tests avec un faux Forgejo et un faux Woodpecker, qui échouent sans le code
- [ ] Prouvé sur le cluster de test : jeton obtenu, `--finalize` puis `--verify` verts
- [ ] `docs/manuals/administrator/installation.md` et `docs/manuals/commands/all-commands.md` à jour
