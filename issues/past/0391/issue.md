---
title: Relever le bandeau de l'accueil de la console uniquement au démarrage
labels: [bug]
---
## Contexte
À la suite d'MCA-381, le relevé du bandeau de l'écran d'accueil de la console (`bin/console_mca.sh`) interroge l'état local et les autres Mac déclarés sur le réseau local, avec un délai pouvant atteindre 20 secondes. Aujourd'hui, ce relevé est relancé à chaque retour sur l'écran d'accueil (depuis Tickets, Tests, Toutes les commandes, Choisir le master ou après annulation d'un panneau), ce qui efface le bandeau, regrise les actions et impose une attente à chaque navigation.

L'utilisateur a tranché l'option 1.3 (arbitrage consigné dans `design.md` et `comments.md`) : le relevé du bandeau d'accueil ne se lance qu'une seule fois au démarrage de la console, plus jamais lors d'un retour sur l'accueil, sans entrée de menu dédiée au rafraîchissement (pour actualiser le bandeau, il faut quitter puis relancer la console).

## Attendu
- [x] Au démarrage de la console (`bin/console_mca.sh`), le bandeau de l'écran d'accueil lance son relevé d'état une seule fois.
- [x] Tout retour sur l'écran d'accueil depuis un autre écran (Tickets, Tests, Toutes les commandes, Choisir le master, panneau annulé ou geste terminé) ne relance pas le relevé d'état et conserve immédiatement le bandeau et les actions déjà relevés.
- [x] Les tests automatisés de l'interface de la console couvrent ce comportement (relevé unique au démarrage, absence de nouveau relevé au retour sur l'accueil) et `bin/check_all.sh` passe au vert.
- [x] La documentation de la console (`docs/manuals/commands/all-commands.md`) reflète que le relevé du bandeau d'accueil n'a lieu qu'au démarrage et qu'un rafraîchissement passe par un redémarrage de la console.
