---
title: Fiabiliser la vérification quand le Mac perd l’accès à Kubernetes
labels: [bug]
---
## Contexte
Sur `MacStudio2`, la reprise de `mca-cluster` avec Kiac 0.9.0 signale par intermittence que le Mac ne peut pas joindre l’API Kubernetes à `192.168.64.2:6443` alors qu’elle est saine dans la VM. L’étape « Attente de l’API Kubernetes et de la Gateway » masque l’erreur de `kubectl` et chaque requête est dépourvue de délai explicite. La commande peut laisser un démarrage inachevé, ce qui entraîne une nouvelle reprise au prochain `--verify`.

Le parcours utilisateur commence par la commande de vérification de la plateforme dans la console MCA. La console appelle déjà `bin/mca-init-day0-kiac_mca.sh --verify`, qui peut déclencher la reprise. L’utilisateur doit pouvoir laisser MCA récupérer et enchaîner sur le verdict de vérification dans le même lancement. Si un geste manuel reste nécessaire, la console doit le présenter au moment de l’échec.

## Attendu
- [x] Depuis la console, lancer la vérification suffit dans le cas nominal et quand l’accès Mac → API revient pendant la reprise. MCA affiche qu’il tente de rétablir l’accès, poursuit la vérification dès que l’API et la passerelle sont prêtes et présente le verdict final dans la même exécution.
- [x] Si l’API est saine dans la VM mais injoignable depuis le Mac, MCA tente une récupération Kiac bornée. Si elle échoue, MCA arrête l’attente, affiche le contexte, l’adresse et la dernière erreur utile, puis indique le geste à essayer et la commande exacte à relancer. Pour ce cas, expliquer comment quitter complètement l’application qui lance la console, la rouvrir ou comparer depuis Terminal.app, sans supposer que l’autorisation Réseau local est désactivée.
- [x] Distinguer la perte d’accès du Mac d’une API indisponible dans la VM et d’une passerelle indisponible alors que l’API répond. Donner une action adaptée au diagnostic et conserver un résultat d’échec explicite tant que la vérification ne peut pas se terminer.
- [x] Vérifier depuis la console le cas d’une reprise automatique après un premier échec et le cas d’une panne persistante qui affiche la solution, avec des attentes bornées. Vérifier aussi qu’un démarrage terminé n’entraîne pas une nouvelle reprise inutile au lancement suivant.
