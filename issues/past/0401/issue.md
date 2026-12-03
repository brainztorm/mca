---
title: Démonstration MCA MCS simplifiée pour un public non technique, en quatre étapes avec pauses
labels: [enhancement]
---
## Contexte
Les démonstrations MCA MCS existantes (« Recette rapide MCA MCS / Quick Start UAT », « MCA MCS + interface », complète ou rapide) sont faites pour des techniciens : nombreuses étapes, vocabulaire de CI, pages qui s'ouvrent sans pause pour expliquer. L'utilisateur doit les présenter à des fonctionnels.

Il demande une démonstration plus simple, qui prouve les grandes étapes : une application avec des failles arrive ; Renovate trouve la faille et la corrige ; ce correctif casse un test unitaire et l'interface ; l'IA corrige le tout ; la plateforme fusionne et déploie seule, et on voit l'application tourner. Une pause à chaque étape permet d'observer et d'expliquer.

Consigne de l'utilisateur : pas de documentation pour l'instant (manque de temps).

Options et questions : `design.md`.

## Attendu
- [x] Une entrée du menu Tests lance la démonstration simplifiée, en quatre étapes au vocabulaire non technique.
- [x] Dans le terminal existant, la préparation et chacun des quatre chapitres fournissent au présentateur une courte explication utilisable à l’oral pendant la démonstration.
- [x] Une fois la préparation terminée, les pages de connexion s’ouvrent dans le navigateur dédié. Le présentateur se connecte puis lance la partie visible par un bouton.
- [x] Chaque nouvelle page ouvre un onglet supplémentaire. Les pages avant et après la réparation restent consultables avec leur résultat respectif.
- [x] Étape 1 : on voit l'application arriver dans Forgejo, la faille trouvée et la PR de correction de Renovate.
- [x] Dès la mise à jour de Renovate, avant toute réparation par l'IA, la plateforme montre deux résultats rouges sur cette même version. Les tests unitaires détectent une régression du code et Playwright détecte la régression d’interface en rejouant le parcours utilisateur.
- [x] Étape 3 : on voit les corrections apportées par l’IA au code de l’application. Avant la fusion, les mêmes tests unitaires et le même parcours Playwright repassent au vert sur la version corrigée.
- [x] Aux étapes 2 et 3, le public voit d’abord les tests unitaires dans Woodpecker, puis Playwright remplir le formulaire et cliquer dans un navigateur visible. Le résultat du même geste reste à l’écran pendant la pause, deux nouvelles lignes avant la réparation et une seule après.
- [x] Étape 4 : après la fusion et le déploiement automatiques, un onglet montre le déploiement réussi de la version attendue, puis le dernier onglet du Mac ouvre l'application réellement déployée via une adresse locale et un clic sur « Ajouter » crée une seule ligne.
- [x] Une pause à chaque étape, pendant laquelle la plateforme n'avance pas ; un seul bouton pour passer à la suite.
- [x] Un échec (IA qui n'aboutit pas, panne) est dit en mots simples à l'écran.
- [x] La nouvelle démo dispose de son propre projet. Son lancement, son rejeu et son nettoyage préservent les autres recettes et démos UAT, qui restent toutes fonctionnelles. Les tests automatiques sont à jour et verts.
