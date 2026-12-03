---
title: "Sept points mineurs relevés à la relecture de l'installation et de la désinstallation"
labels: [bug, duplicate]
---
## Contexte
Partie de : MCA-313.
Doublon de : MCA-346.

La relecture indépendante du lot L6 ter d'MCA-313 (31/10/2026, entrées de 21:17 et suivantes du fil d'MCA-313) a relevé sept points mineurs. Aucun ne touche les réglages ni la clé de l'oMLX de l'utilisateur, aucun ne bloque la preuve réelle ; ils n'ont pas été corrigés dans MCA-313 et sont notés ici pour ne pas être perdus. Les numéros de ligne sont ceux de la branche `mca-313-setup` au moment de la relecture.

1. La liste de `container` illisible est lue comme « aucune machine virtuelle » quand `kiac` est absent : `container list -a -q ... || true` (`bin/mca-init-day0-kiac_mca.sh` vers la ligne 2845 et `bin/teardown_mca.sh` vers la ligne 87). Une panne du moteur peut donc faire croire qu'il n'y a rien à enlever.

2. Le test « rien du dossier `.rejetes` n'est copié » (MCA-317, §8.2.9) ne peut pas échouer : il ne prouve donc rien, alors que la case « défauts de la seconde relecture corrigés » d'MCA-313 est cochée.

3. La durée de `reset acceptance` écrite dans `teardown.md` et `operating-principles.md` (« de quelques secondes à 2 min ») n'est pas mesurée ; la même durée figure dans `quick-start.md` de l'administrateur.

4. Le jeton SonarQube est absent de la confirmation de la désinstallation : l'annonce de ce qui va être supprimé cite le jeton Woodpecker mais pas `.local/secrets/sonar-token.txt`, pourtant enlevé.

5. `--finalize-check` du Day-0 affiche un faux « installation interrompue ».

6. Les identifiants Forgejo sont absents du geste guidé du jeton Woodpecker : l'utilisateur ne sait pas avec quel compte se connecter pendant que les pages s'ouvrent.

7. Deux tests de `/etc/hosts` sont trop faibles : ils ne prouvent pas que le fichier est gardé.

## Attendu
- [ ] Une liste de `container` illisible n'est plus lue comme « aucune machine virtuelle » (Day-0 et désinstallation) : la commande s'arrête avec un message clair, sans rien supprimer, et un test le prouve
- [ ] Le test « rien du dossier `.rejetes` n'est copié » peut échouer : il échoue sur un code qui copie ce dossier
- [ ] La durée de `reset acceptance` est mesurée et corrigée dans `teardown.md`, `operating-principles.md` et `quick-start.md`
- [ ] L'annonce de la désinstallation cite le jeton SonarQube, avec un test
- [ ] `--finalize-check` n'affiche plus de faux « installation interrompue », avec un test
- [ ] Le geste guidé du jeton Woodpecker donne les identifiants Forgejo à utiliser, sans jamais afficher un secret
- [ ] Les deux tests de `/etc/hosts` prouvent que le fichier est gardé (contenu identique)
- [ ] `bin/check_all.sh` vert
