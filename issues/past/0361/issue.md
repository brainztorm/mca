---
title: Protéger les plateformes d'essai des orphelins Woodpecker, des impasses de démarrage et des preuves d'un autre banc
labels: [bug]
---
## Contexte
Contexte historique : issu du chantier 354 (hors périmètre MCA).

Le 04/11/2026, la remise à niveau du banc du Mac Studio 2 a révélé quatre défauts que rien n'avait signalés. Seul l'état du banc a été corrigé, à la main, sans script, test ni code : les défauts restent dans le code et peuvent revenir. L'utilisateur demande comment faire pour que ce genre de problème n'arrive plus.

Enregistrement Woodpecker orphelin, créé : `bin/acceptance_mca.sh`, lignes 688 à 692. La recréation de demo-app retire l'enregistrement Woodpecker seulement si le jeton est chargé et si la lecture rend 200, sans contrôler le retrait, puis supprime le dépôt Forgejo dans tous les cas. Une panne de jeton ou de Woodpecker laisse un enregistrement actif qui vise un dépôt disparu.

Enregistrement orphelin, non réparé : `activate_woodpecker_repo` s'arrête dès qu'il voit un enregistrement actif, et `verify_webhook` échoue ensuite ; `--add-project` rend EXIT=1. Les tests de `code/tests/test_day0_generation.sh` couvrent l'enregistrement inactif et l'absence d'enregistrement, pas ce cas. Réparation prouvée à la main le 04/11 : `POST /repos/<id>/move?to=<dépôt>` rattache par le nom et recrée le webhook sans suppression (source de Woodpecker 3.17.0, `MoveRepo`) ; `repair` chercherait l'identifiant mort.

Défaut non détecté : `--verify` contrôle la protection de main de chaque projet, pas son webhook. Il n'a rien signalé alors que demo-app de mca-fast-2 avait 0 webhook.

Impasse de démarrage : avec le code d'MCA-354, une plateforme arrêtée sans reçu ne démarre plus (`platform_owner_check start`, code 2) et l'adoption exige une API joignable. Une plateforme jamais adoptée est donc bloquée, ce qui contredit le contrat C1 d'MCA-354 (« comportement historique conservé ») ; le message d'erreur ne donne pas de sortie.

Preuves d'un autre banc : les gestes réels de L01 à L04 d'MCA-354 n'ont pas été faits sur les clones et les clusters du Mac Studio 2, et une case d'Attendu y a été cochée alors que le défaut était encore présent ici. Les journaux et une sauvegarde utiles à la reprise étaient dans `/tmp`, vidé au redémarrage du Mac, ou sur une autre machine. Rien ne compare ce que le fil affirme à l'état réel avant de reprendre.

## Attendu
- [x] Un échec du contrôle complet se voit dès qu'il survient, sans attendre la fin de la dernière suite
- [x] `code/tests/test_gitops_prepare.sh` dure nettement moins que 22 min 22 s, sans perdre une seule assertion
- [x] Le cache d'images est à niveau pour la révision fusionnée, et ce que cela implique pour les plateformes déjà déployées est établi avant d'être planifié
- [x] La remise à zéro ne supprime plus le dépôt Forgejo de demo-app tant que le retrait de son enregistrement Woodpecker, ou son absence, n'est pas confirmé ; un test avec un faux Woodpecker en panne prouve qu'aucune suppression n'a lieu
- [x] `activate_woodpecker_repo` reconnaît un enregistrement actif orphelin et le rattache sans suppression ; test à côté des cas existants, qui échoue sans le code
- [x] `--verify` contrôle pour chaque projet le webhook et le rattachement de Woodpecker à Forgejo ; test avec un webhook absent
- [x] Une plateforme arrêtée sans reçu n'est plus une impasse : le message donne le geste exact, et ce geste fonctionne ; solution à choisir par l'utilisateur, recommandation : `--adopt-platform` démarre la plateforme sur confirmation du nom exact, lit sa trace et refuse si elle appartient à un autre dossier
- [x] Un contrôle de banc en lecture seule compare l'état réel à ce que le lot suivant suppose (machine, branche, commit, reçus, traces, webhooks, gouvernance) et rend un verdict go/no-go avant toute reprise sur plateforme
- [x] Une preuve réelle nomme sa machine, son cluster et son commit, et ce qui sert à une reprise n'est jamais seulement dans `/tmp` ; règle à énoncer par l'utilisateur
- [x] L07.1 d'MCA-354 s'articule avec la fusion de 354-bis-lot7, sans que deux validations se contredisent
- [x] `bin/check_all.sh` vert
- [x] MCA-361 est fusionnée, vérifiée, dans mca-354-recette-et-doc-gitops, sur accord de l'utilisateur et en lot à part : cette branche porte les correctifs, les tests additionnels de 354-bis-lot7 et main
