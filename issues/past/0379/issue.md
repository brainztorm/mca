---
title: Ajouter une recette rapide MCA MCS avec réparation des tests unitaires et de l’interface
labels: [enhancement]
---
## Contexte

Le Quick Start MCA MCS montre comment une mise à jour de sécurité proposée par Renovate casse les tests unitaires, puis comment l’IA locale répare l’application jusqu’à sa livraison. MCA-62 montre qu’un seul clic sur « Ajouter » peut créer deux tâches alors que les tests unitaires passent. La demande réunit ces deux preuves dans un nouveau parcours de la console, sur la même application et la même PR de sécurité.

## Attendu

- [x] La page Tests de la console propose « Recette rapide MCA MCS + interface » en pas à pas et en continu. Les entrées MCA MCS, MCA GitOps et la recette d’interface autonome d’MCA-62 gardent leur accès et leur comportement.
- [x] Sur la version de départ du projet de recette, la dépendance est vulnérable, les tests unitaires passent et un clic sur « Ajouter » crée une seule tâche, toujours unique après rechargement.
- [x] Renovate ouvre une vraie PR de sécurité. La mise à jour casse les tests unitaires et l’IA locale corrige le code applicatif. Les mêmes tests passent ensuite avec la dépendance corrigée.
- [x] Le doublon résulte de la mise à jour de sécurité, de la première réparation applicative, ou de leur combinaison. La démonstration compare le même geste sur les états successifs de la PR et de sa base pour établir ce lien.
- [x] Sur cette même PR, une fois les tests unitaires verts, un clic unique sur « Ajouter » dans la page des tâches donne deux exemplaires du titre témoin après rechargement. L’IA répare l’interface. Le même geste donne ensuite un seul exemplaire, les tests unitaires restant verts.
- [x] La console montre les deux échecs, les corrections et les résultats vérifiables de la même exécution. Les assertions Playwright, les constats de l’IA et les captures avant et après réparation sont accessibles dans Forgejo.
- [x] La chaîne MCS revérifie le candidat, démontre la correction de la faille, puis fusionne et promeut en production le digest validé en préproduction. La console confirme le démarrage, présente les rapports et permet de quitter le test comme dans MCS.
- [x] Une exécution réelle en continu démontre les deux réparations sans geste humain après le lancement. Une preuve absente, une escalade ou une promotion avec interface dégradée produit un verdict de démonstration incomplet ou en échec.
- [x] Le nouveau parcours se prépare et se quitte comme MCA MCS. Les entrées MCA MCS, MCA GitOps et interface de la console, leurs projets et leurs contrats sont inchangés.
