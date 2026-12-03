---
title: "Ajouter et retirer un projet de la plateforme : un retrait complet, qui ne laisse rien"
labels: [enhancement, high priority]
---
## Contexte
Comment on ajoute et on retire un projet aujourd'hui :

- **Ajouter un vrai projet** : le déclarer dans `config/projects.yaml` ; créer son dépôt Forgejo avec son code, et sa base GitOps ; lancer `bin/mca-init-day0-kiac_mca.sh --add-project NOM`.
- **Retirer un vrai projet** : il n'existe aucune commande. Le manuel (`docs/manuals/administrator/projects.md`) dit de tout supprimer à la main (dépôt, GitOps, Woodpecker, ligne de `config/projects.yaml`), puis de rejouer le Day-0.
- **Projets de démonstration** : `bin/acceptance_mca.sh project add NOM` et `project remove NOM` font tout en une commande.

Ce qui reste après un retrait : un projet de démonstration retiré est oublié par le contrôleur, sauf les copies de son code gardées pour les réparations par l'IA, qui restent 14 jours. Un vrai projet retiré à la main n'est jamais oublié : personne n'appelle `forget-project`, et le contrôleur garde sans limite ses tâches, ses dettes de sécurité et ses scans, et 14 jours les copies de son code.

Décision de l'utilisateur (01/11/2026, prise dans MCA-331, que cette issue reprend en entier) : les copies du code d'un projet sont effacées quand on le retire.

Décisions de l'utilisateur du 08/11/2026, redites le 09/11 (citées dans le fil) : la commande `--remove-project NOM`, avec une vérification finale « il ne reste rien » que reprend la remise à zéro de la recette ; une recette qui part d'historiques vierges dans Forgejo, Woodpecker et SonarQube, sans rien retélécharger.

Décision de l'utilisateur du 12/11/2026 (citée dans le fil, `design.md` §8) : la branche du code est mise à jour avec `main` tout de suite ; les essais réels se font sur la plateforme de ce Mac après la fusion d'MCA-350.

## Attendu
- [x] Façon de retirer un vrai projet choisie par l'utilisateur (`design.md`), réponse citée dans le fil : la commande `--remove-project NOM`, avec vérification finale
- [x] Retirer un projet efface aussi les copies de son code gardées par le contrôleur
- [x] Retirer un vrai projet ne laisse aucune trace dans le contrôleur (tâches, dettes, scans)
- [x] La commande `bin/mca-init-day0-kiac_mca.sh --remove-project NOM` existe, avec confirmation par le nom du projet et une vérification finale « il ne reste rien du projet » (GO ou NO-GO, code de sortie 1 en cas de NO-GO)
- [x] Une recette part d'historiques vierges dans Forgejo, Woodpecker et SonarQube : après `bin/reset_mca.sh acceptance`, aucune trace d'une campagne précédente, sans aucun téléchargement (ni images, ni script 1, ni installation refaite)
- [x] Tests vus échouer sans le correctif ; `bin/check_all.sh` vert à la validation, juste avant la fusion (`AGENTS.md` §3)
- [x] Manuels à jour (`docs/manuals/administrator/projects.md`, `docs/manuals/administrator/business-rules.md`, `docs/manuals/commands/all-commands.md`)
- [x] Essais réels sur la plateforme de test de ce Mac, contrôleur à jour, notés dans le fil : inventaire avant et après, remise à zéro de la recette deux fois de suite, un projet de démonstration ajouté puis retiré par `--remove-project` avec le verdict GO, copies de son code effacées
