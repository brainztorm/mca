---
title: Fiabiliser l’installation depuis la console sur MacStudio2
labels: [bug]
---
## Contexte
Sur installation neuve, Helm et le Day-0 changent le mot de passe administrateur à la même seconde. SonarQube répond 204 puis 400 et la phase 1 échoue.

L’essai suivant a franchi SonarQube et révélé deux écarts au contrôle final. Deux images du magasin portaient le nom attendu mais leur manifeste ARM64 différait du cache. MacStudio1 répondait en SSH alors que le dossier de plateforme déclaré était absent et que Forgejo ne répondait pas. Les preuves obtenues sur cette version sont consignées dans le fil.

L’essai local porte sur le cluster `mca-cluster`, dans `mca/` sur la machine MacStudio2. Pour le contrôle inter-Mac, MCA-384 dépend de la table unique décrite dans MCA-381, `plan.md`. Son plan associe actuellement MacStudio2 à la clé `mca-studio2`. Le cas de l’installation nommée `mca-cluster` reste donc à couvrir pour une recette inter-Mac.

## Attendu
- [x] Helm initialise seul le mot de passe et le Day-0 attend que SonarQube accepte les identifiants avant de créer le jeton.
- [x] Une installation neuve franchit cette étape au premier passage.
- [x] Aligner les images MCA du magasin sur le manifeste ARM64 du cache avant injection.
- [x] Distinguer un dossier distant absent et une plateforme silencieuse d’une véritable incohérence d’identité.
- [x] Détecter avant installation un clone configuré avec les chemins partagés du Mac. Lors du parcours guidé avec hôtes privés, ouvrir Forgejo et Woodpecker sur la passerelle de ce clone.
- [x] Obtenir le verdict final de la réinstallation depuis la console.
- [x] Après intégration d’MCA-381, vérifier le cas du dossier distant absent avec le chemin réseau sélectionné pour ce Mac et relever le verdict inter-Mac sur un cluster dont le port LAN est publié. Un verdict « sans objet » laisse ce critère ouvert.
