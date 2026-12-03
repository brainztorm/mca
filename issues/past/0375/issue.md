---
title: Indiquer en fin de tests la commande de mise à jour des images locales
labels: [enhancement]
---
## Contexte
Suite de : MCA-374.

Sur MacStudio2, le contrôle complet refuse trois images du cache local, mais ses messages techniques ne disent pas simplement à l'utilisateur comment remettre ce cache à jour. Le code peut être à jour par Git alors que les images locales, ignorées par Git, ne le sont pas.

L'utilisateur demande une proposition simple : à la fin des tests, indiquer qu'il faut mettre à jour les images et donner la commande du projet. Cette issue propose ce changement de restitution ; elle n'autorise aucune implémentation ni préparation du cache.

## Attendu
- [x] Quand le contrôle du cache réel refuse des images locales manquantes ou non conformes aux sources, afficher une seule fois à la fin du contrôle complet, à côté du verdict d'échec : « Mettre à jour les images locales via : bin/offline_images_download_script_kiac_mca.sh »
- [x] Donner la commande sans option : --only controller ne traite pas les trois images concernées ; préciser brièvement « Internet nécessaire ; peut télécharger ou reconstruire des images »
- [x] Conserver les détails techniques et le verdict d'échec ; le message conseille une action, sans mettre à jour le cache ni démarrer le moteur automatiquement pendant les tests
- [x] Ne pas afficher cette recommandation pour un cache conforme, un clone sans cache déclaré non vérifiable, les échecs simulés du banc ou un échec sans rapport avec le cache ; ne pas présenter cette commande comme une réparation garantie d'une panne du moteur
- [x] Couvrir les cas utiles du message final (cache refusé, cache conforme ou absent, échec sans rapport) et mettre à jour la stratégie de tests avec le message et sa signification
