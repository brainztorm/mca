---
title: Installer et désinstaller la plateforme sur un Mac conforme aux prérequis, une commande chacune, avec leurs entrées dans la console
labels: [enhancement]
---
## Contexte
Aujourd'hui, installer MCA sur un Mac neuf demande de suivre à la main `docs/manuals/administrator/installation.md` : installer Homebrew et une dizaine d'outils, lancer oMLX, vérifier l'adresse du Mac vue des machines virtuelles, lancer le script 1, le Day-0, créer le jeton Woodpecker dans le navigateur, puis `--finalize` et `--verify`. Rien de cela n'est enchaîné par une commande, et la console n'offre aucune entrée pour installer : elle ne sait qu'exploiter une plateforme déjà installée.

Constaté le 31/10/2026 en préparant l'installation sur un second Mac (le Mac Studio, après un simple `git clone`) : Homebrew, `container`, `kiac`, `helm`, `crane`, `shellcheck` et un Python 3.12 ou plus y manquent ; la console n'y propose que deux choix, parce que `bin/platform_mca.sh status` y voit un contexte `kubectl` périmé (`mca-cluster-context`) et un ancien fichier d'état, et conclut « arrêtée (Mac redémarré ?) » au lieu de « aucun cluster ».

Demande de l'utilisateur : une commande, lancée juste après le `git clone`, qui fait tout jusqu'au verdict, avec son entrée dans la console. L'étude est dans `design.md`.

Décision de l'utilisateur du 01/11/2026 : l'installation se fait sur un Mac conforme aux prérequis du manuel administrateur (`docs/manuals/administrator/installation.md`, « Prérequis du Mac ») ; installer MCA sur un Mac neuf, de A à Z, est MCA-346, pour plus tard.

Demande de l'utilisateur, ensuite : pouvoir aussi désinstaller, pour vérifier que tout est propre en enlevant ce qu'on a fait, puis en le remettant ; deux commandes en tout (installer, désinstaller), sans commande de réinstallation.

## Attendu
- [x] Questions de `design.md` (installation des logiciels, versions des outils, oMLX, test final) tranchées par l'utilisateur, réponses citées dans le fil
- [x] Question 28 (origine des logiciels du Mac) tranchée par l'utilisateur : kit à versions fixées (remplacé ensuite, pour les outils, par Homebrew : décision 44.1)
- [x] Question 29 (installation sans Internet) tranchée par l'utilisateur : pas dans cette issue, plus tard avec MCA-72
- [x] Question 30 (où mettre la désinstallation) tranchée par l'utilisateur : dans cette issue, deux commandes en tout, sans réinstallation
- [x] Questions 31 à 34 de `design.md` (gestes de remise à zéro existants, ce que garde la désinstallation, sauvegarde de Forgejo, emplacement des outils) tranchées par l'utilisateur
- [x] Questions 35 à 40 de `design.md` (noms des gestes, jeton Woodpecker, origine de Python, logiciels déjà installés, macOS du Mac Studio, réseaux d'écoute d'oMLX) tranchées par l'utilisateur
- [x] Questions 41 et 42 (version simple, dossier des gros téléchargements) tranchées par l'utilisateur : version simple, téléchargements dans le projet
- [x] Questions 44 à 46 (outils par Homebrew, jeton Woodpecker plus tard, oMLX installé par la commande) tranchées par l'utilisateur
- [x] Question 47 (macOS du Mac Studio pour la preuve) tranchée par l'utilisateur : macOS 26
- [x] Points « à vérifier » de `design.md` (installation et démarrage d'oMLX, téléchargement du modèle, clé et adresse d'écoute, jeton Woodpecker sans navigateur, façon officielle de désinstaller chaque logiciel) étudiés dans `research.md`, avec leurs sources
- [x] Plan (`plan.md`) approuvé par l'utilisateur
- [x] Son essai à blanc (`--check`) dit, sans rien modifier, ce qui est prêt et ce qui manque, avec la commande exacte pour chaque manque, et rend un verdict go / no-go
- [x] Relancée après une interruption, elle reprend là où elle s'était arrêtée sans refaire ce qui est fait
- [x] `bin/platform_mca.sh status` dit « aucun cluster » sur un Mac où `kiac` est absent ou ne connaît pas le cluster, même si un contexte `kubectl` périmé ou un ancien fichier d'état existe ; quand `kiac` ne répond pas (moteur `container` arrêté), il garde l'état actuel (arrêtée, coupure) et ne dit jamais « aucun cluster »
- [x] Le Day-0, avant son préflight d'IA, et `bin/platform_mca.sh start` relancent oMLX quand il répond sur `127.0.0.1` mais pas sur l'adresse de `OMLX_BASE_URL`
- [x] Les outils (`container`, `kiac`, `helm`, `kubectl`, `crane`, `shellcheck`, Python récent) sont installés par Homebrew depuis une liste du dépôt (`config/Brewfile`), Homebrew lui-même installé s'il manque ; les versions installées sont relevées, avec un avertissement si elles diffèrent de celles du MacBook Pro ; les gros fichiers (`.dmg` d'oMLX, modèle, cache d'images) sont téléchargés dans le projet, vérifiés par leur empreinte, et jamais retéléchargés s'ils sont présents et intacts ; ce qui est déjà installé est gardé s'il est compatible (minimum connu : Python 3.10, `container` 1.4.1, `kiac` 0.9.0), mis à niveau sinon (décision 57)
- [x] La désinstallation (`bin/teardown_mca.sh`, après la confirmation où l'on tape le nom du cluster) enlève le cluster, ses images, les lignes MCA de `/etc/hosts`, les contextes `kubectl` et les jetons de ce cluster ; son essai à blanc liste, sans rien modifier, ce qui serait enlevé ; à la fin, elle affiche ce qui reste sur le Mac (outils de Homebrew, oMLX et `~/.omlx`, `~/.kiac`, téléchargements du projet) avec la commande exacte pour enlever chacun
- [x] La désinstallation n'enlève rien de ce qui sert à réinstaller (téléchargements, cache d'images, console et son Python) ; « tout effacer » (`bin/reset_mca.sh all`, décision 9.2 du 01/11/2026) n'est pas dans cette issue (MCA-337) et y reste refusé ; après la désinstallation, l'essai à blanc de l'installation dit que la plateforme manque, et `bin/platform_mca.sh status` dit « aucun cluster »
- [x] La console propose « Installer la plateforme » quand il n'y a aucun cluster, « Désinstaller la plateforme » à la place de « Tout effacer » quand une installation existe, « Remettre les tests à zéro » directement à l'accueil, et « Reconstruire le cluster (images gardées) » seulement dans « Toutes les commandes » ; chaque entrée lance la commande correspondante
- [x] Défauts trouvés par la relecture d'MCA-313 corrigés avant la preuve (MCA-317, décisions 48 à 54 ; lot L6 bis de `plan.md`), avec leurs tests
- [x] Questions 55 à 59 (machine de la preuve, oMLX déjà installé, désinstallation sans outils, accès au dépôt, contrôle complet dans un clone neuf) tranchées par l'utilisateur, réponses citées dans le fil
- [x] Installation et désinstallation s'adaptent à l'existant (décisions 55 à 57) : ce qui est compatible est gardé, ce qui manque est complété (dont le modèle d'oMLX), ce qui est trop ancien est remplacé ; ce qui est déjà absent n'empêche pas la désinstallation (lot L6 ter, `plan.md` §8 ter)
- [x] Défauts trouvés par la seconde relecture (MCA-317, `design.md` §8) corrigés avant la preuve, avec leurs tests (lot L6 ter)
- [x] Contrôle complet vert dans un clone neuf de la branche (décision 59.1)
- [x] Défauts de la preuve L7 corrigés avec leurs tests (lot L7 bis, décisions 65 et 66) : le Day-0 ne s'arrête plus sans message sous le bash 3.2 de macOS (plus aucun `command curl`), l'étape « Moteur » exige le noyau de `container` et Rosetta 2 quand le builder l'exige (installé s'il manque), le Day-0 ne tente plus de démarrer un cluster que `kiac` ne connaît pas
- [x] Prouvé en réel sur le Mac Studio tel qu'il est (Homebrew, outils, `container` et oMLX déjà présents, décision 55), sous macOS 26 : installer (verdict final vert), désinstaller, puis réinstaller (verdict final vert)
- [x] `docs/manuals/administrator/installation.md`, `docs/manuals/commands/all-commands.md` et les autres documents et règles de `design.md` §9 à jour ; la case d'MCA-149 sur `reset_mca.sh all` gardée ouverte (décision 9.2 ; la commande sera rétablie par MCA-337), avec une entrée dans son fil
- [x] « Ce qui reste » de la désinstallation : un avertissement sur chaque logiciel général (décision 61.2) et le builder de `container` signalé avec sa commande (décision 62.1) ; fichier de mots de passe de la plateforme et fichier de clé d'oMLX de MCA effacés, après un avertissement qui propose de les sauvegarder (décisions 63.2 et 64.2), avec leurs tests
- [x] `main` fusionné dans la branche avant la reprise de la preuve (décision 1.1 du 01/11/2026), contrôle complet vert après la fusion
- [x] Secret `omlx-credentials` sans saut de ligne (fichier de clé de MCA, Secret du Day-0 et contrôle local alignés sur les pods), vérifié octet par octet par un test vu échouer avant le correctif (décision 1.1 du 01/11/2026)
- [x] Cas « oMLX sans clé » (oMLX 0.7.2 répond 200 à toute requête) : `--check` rend NO-GO avant tout téléchargement, avec la marche à suivre (créer une clé dans le tableau de bord d'oMLX, puis relancer) ; dans un terminal la clé créée est demandée avant « Installer ? », vérifiée, écrite en 600 sans saut de ligne et le presse-papier vidé ; sans terminal l'installation refuse (décision 1.1 du 01/11/2026)
- [x] La question « Installer ? » annonce l'installation d'oMLX quand il est absent : MCA l'installera, jamais essayé sur un Mac sans oMLX, fenêtre « Enable `omlx` in Terminal? » possible au premier lancement, gestes à la main en repli, adresse du `.dmg` (décision 4.a du 01/11/2026)
- [x] `bin/check_all.sh` vert
