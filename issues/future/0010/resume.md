# Reprise active depuis 5c4a7f3, le 13 novembre 2026

Ce document donne l'état laissé, les preuves conservées et le prompt de transmission du bilan MCA MCS et MCA GitOps.

## Reprise courante

Consigne utilisateur de cette reprise : laisser MCA-242 entièrement à l’autre agent ; aucun travail sur ce ticket.

Point intermédiaire à 14 h 00 : correctif OSV 64bc1c7 poussé sur la branche dédiée, 24 tests verts, non déployé. Réseau HTTP/Git et quinze refus réussis entre hôtes dans les deux sens. Essai NAT ciblé de 90 s approuvé et lancé par l’utilisateur : HTTP VM et Git Argo Studio → MacBook réussis ; retrait confirmé, aucune règle restante. Sens inverse des VM et propagation physique non prouvés ; aucune mutation MacBook, MCA-242 réservé à l’autre agent. CI-1 nº 7, CI-8 nº 8/9, CI-2 nº 10 et CI-3 nº 11 réussis en variantes saines. CI-3 : 609 s sans nouveau Job puis correction humaine 41299f7, pipeline 34, promotion done. CD-2 disparition automatique prouvée (--verify final restant). CI-5 nº 12 réussi : correction IA a5f0785, pipeline 39, promotion done et disparition Sonar prouvée. SEC-4 contre-preuve humaine nº 13 réussie : escalade quality après un essai, production inchangée, PR fermée sans fusion. CI-4 nº 14 réussi : deux GHSA minimist refusés, zéro réparation. SEC-7 exception temporaire appliquée, pipeline 45 vert et fusion 13 h 58 min 25 s ; capture dette/--verify et retrait en cours. Sauvegarde du contrat avant exception : .local/state/bilan-20261113/projects-before-sec7.yaml. Retenue du kit active pour demo-break, portes ouvertes, seul Renovate retenu ; tempo rapide et projet temporaire à nettoyer avant retour. Production saine bb436cd71f6b. Rebase des deux commits locaux explicitement autorisé, push normal sur 553c7d5 après le travail disjoint 3903c3c ; contrat restauré à l’identique. Aucun changement de master, renommage ni recréation.

La pause est levée. SSH fonctionne avec `ssh macbookpro` : Mac-001.lan / FastBookPro ; deux nœuds Ready, plateforme distante également mca-cluster. Le compte explicite fire@10.0.0.1 ne s’authentifie pas. Contrôle initial du Studio : resume3-verify.9az1gW, code 0, 27 contrôles. Préparation de la référence de recette en cours : le kit exige une baseline vulnérable pour sa preuve négative et a refusé la copie directement saine (resume3-add-healthy.unWfEF). Aucun contournement ; nouvel enregistrement de la fixture puis PR saine contrôlée. Les états de pause ci-dessous sont historiques ; état final de cette reprise à relever avant retour.

## Autorisations et point d'arrêt

L'utilisateur a demandé à 12 h 37 : « Fais une pause quand tu peux. Fais un bilan de ce qu'il reste à faire et prépare un prompt pour le prochain agent ». La campagne est suspendue ; aucun nouveau scénario n'est lancé après cette demande. Seuls les derniers relevés de PANNE-2, le nettoyage et le suivi se terminent.

La reprise précédente partait de c29ea79. L'utilisateur a autorisé « Corrige directement », puis confirmé l'accord pour travailler, corriger, adapter et utiliser des agents en parallèle lorsque cela ne gêne ni le projet ni les tests. Ces accords sont consignés dans comments.md : ne pas les redemander pour la continuation du même travail. Les gestes utilisateur et mutations du cluster restent pilotés par l'agent principal. Aucune nouvelle issue ni fusion du dépôt source MCA n'est autorisée. Aucun contournement de la faille qs.

## Dépôt et correctifs

- Dossier : /Users/fire/code/projects/arm/mca, sur le Mac Studio. Suivi sur main ; retrouver le dernier commit MCA-10 par git log.
- Branche poussée `mca-10-recette-corrections`, **non fusionnée** : f09fbaf, isolation du réseau du bac de confirmations ; 1d30f31, diagnostic d'un pair LAN dont l'adresse appartient au Mac courant. Leur base est 0d76ef1 ; main a ensuite avancé pour le suivi.
- Confirmations : 13 tests verts en 21,639 s, puis garde-fou de résolution du faux vérifié séparément. Assertions et lectures permises inchangées. Les deux échecs historiques restent dans main tant que la branche n'est pas fusionnée ; ils sont résolus sur la branche.
- LAN : six échecs nouveaux reproduits sur l'ancien code ; 175 contrôles verts après correction, 47 tests de rendu verts, Bash/shellcheck verts, revue indépendante favorable. Diagnostic réel en lecture seule vérifié. Aucun changement de nom ni de cluster.
- Aucun contrôle complet ni Textual rejoué pour ces petits correctifs ; le contrôle complet reste à effectuer à la validation avant une éventuelle fusion autorisée. Ne pas annoncer check_all vert.
- Plan et répartition : plan.md et supervision.md. Les agents annexes n'ont fait que des lectures et revues, aucun test ni mutation de plateforme.

## Plateformes et preuves conservées

Conserver `mca-cluster` et `test-gitops-1-mca-cluster`. Le peer reste géré par le kit, dans le dossier dédié voisin : ne pas lire ses secrets ni y travailler directement. Master initial et historique des preuves GitOps conservés, dernière règle commune bae1276. Aucun reset global de recette.

État final contrôlé à 12 h 42 : Pause, tempo normal, aucune panne, aucune préproduction ni réparation active ; retrait ciblé de demo-break (GO) et du compte dev1 (HTTP 204), nettoyage code 0 dans pause2-cleanup.DsvBoM. Lockfile de la fixture SEC-12 et config/projects.yaml restaurés, diff vide. --verify final code 0, 27 contrôles réussis sans échec dans pause2-final-verify.1crEPF ; gouvernance À JOUR sur bae1276. Peer ready dans pause2-final-state.6d6uPu. Deux points d'amorçage : Pause et LAN sur main ; dette demo-app conservée. Détails dans results.md et le fil.

Vérifier seulement la présence du fichier Woodpecker : `test -s .local/secrets/woodpecker-token.txt && echo present`. Ne jamais lire, afficher ou copier son contenu. Le geste OAuth et --finalize sont acquis.

Acquis à ne pas recommencer sans besoin nouveau : Day-0 ; finalisation Woodpecker ; Quick Start MCS (réparation IA, promotions, dette nulle, nettoyage) ; Quick Start GitOps G1–G6 ; 316 tests Textual ; ancien --verify final 0 avec 27 contrôles. Source fonctionnelle installée inchangée depuis 4790914, infra installée depuis 973b8c9. Les correctifs de cette reprise concernent le banc des tests et le diagnostic exécuté sur le Mac, pas les images déployées.

## Nouvelles preuves

- SEC-12 : joué hors tempo rapide ; marked nº 2 puis maintenance nº 3 promus, priorité respectée, aucune escalade de conflit, dette zéro ; PR humaine nº 5 security dès création, prioritaire dès son premier pipeline, porte stricte conservée, puis promotion. Un passage Renovate immédiat a été demandé pour éviter le quart d'heure ; ce geste est explicite dans les résultats.
- PANNE-2, variante autorisée sur demo-break sain : PR nº 7, tête 871af21c599e44b6d01dddf08b07c38d03d5b17a ; pipelines 18, 20, 22 rouges, deux relances puis escalade technique, zéro tentative IA, aucun faux succès ni promotion pendant la panne. Base OSV gardée, passage Renovate Complete, PR demo-app conservées. Après retour OSV, pipeline 23 vert, fusion à 12 h 36 min 43 s puis promotion done, pod prêt et Argo Synced/Healthy. Le seuil de base âgée de plus de 12 h n'a pas été éprouvé : ne pas déclarer ce sous-critère acquis.
- Digest de cette reprise : 94770b6922064016d2dc7d6e04009fdbf1f25e360956b9058a476484dc9b2c40, identique dans manifeste de préproduction historique, production et imageID du pod. Préproduction /health HTTP 200, page portant les modifications. Cleanup GitOps automatique observé ; disparition complète du namespace avant retrait manuel non isolée : CD-2 reste partiel.
- demo-app : toujours unpromoted, zéro réplique, dette 21. Express nº 2 bloquée pour la faille nouvelle qs, Lodash nº 3 attend. Ce n'est pas une référence saine.
- Réseau : Studio 10.0.0.2 vers MacBook 10.0.0.1 par en14, pings sans perte, lectures GitOps 200, écritures/autres routes 404, main distant 6f059f7. SSH fire@10.0.0.1:22 refusé ; aucun test exécuté depuis le MacBook. Deux plateformes nommées mca-cluster : prérequis d'identité distincte non satisfait. Aucun renommage ou remplacement des clusters existants.

Les journaux sont sous `.local/state/bilan-20261113/`, non versionnés. results.md et comments.md conservent la synthèse durable, PR, pipelines, commits, digests et limites. `recipe-helper.py` conserve le petit outil de PR/observation employé pendant cette reprise. `demo-break-healthy/` contient les 12 fichiers du candidat sain réellement validé, exportés du clone de recette ; commit dans `demo-break-healthy-source.txt`. Aucun secret ni archive n'est commité. Cette copie est un support de prochaine recette, pas une modification de la fixture versionnée ni une nouvelle preuve de promotion.

## Suite à la reprise, sans lancer maintenant

1. Relire règles, quatre suivis, plans utilisateur/agent ; contrôler l'état local et la santé (cluster-health), sans réinstaller ni rejouer les acquis. Les checks finaux de cette pause disent ce qui est réellement propre.
2. Préparer une référence temporaire saine pour les variantes autorisées, avec le kit et la copie locale prouvée si elle est disponible ; vérifier son contrat, sa dette et sa disponibilité. Ne pas réutiliser aveuglément la fixture locale vulnérable ni demo-app. Toute préparation temporaire est restaurée et notée.
3. Campagne restante : CI-1 nominal, CI-8, CI-2/3/4/5 ; CD-2 complet, CD-3/4/5 ; PANNE-1/3 ; SEC-7 puis SEC-1 chronométré ; contre-preuve humaine SEC-4 ; INST-8 hors tempo rapide. L'ordre détaillé et les limites sont dans research.md/results.md. Ne pas rejouer CI-6/7, SEC-3/6/9, PANNE-4 et les Quick Start sans motif.
4. SEC-5 : fixture déterministe seulement étudiée, pas jouée. SEC-8 : scans/rappels accessibles, mais seuil réel >24 h non simulé et toujours non prouvé. SEC-10 reste incomplet ; SEC-11 reste partiel/bloqué sur demo-vuln après trois promotions, Express refusée et Lodash en attente. PANNE-2 : preuve opérationnelle désormais acquise, sous-critère d'âge >12 h restant.
5. Réseau physique : accès SSH du MacBook indisponible et noms identiques. Ne pas déduire une synchronisation entre deux Mac du simple accès HTTP ; conserver séparément MCA-350 et MCA-348. Aucun correctif d'identité qui recrée ou renomme un cluster sans portée explicitement définie.
6. INST-1 à froid, INST-4 redémarrage Mac, INST-5 restauration, INST-6 désinstallation et passages utilisateur de console restent non joués/réservés. Ne cocher aucune case utilisateur d'MCA-10 à partir de tests d'agent.
7. Une panne à la fois, aucun test en parallèle sur le cluster ; analyses annexes possibles. Au retour : retirer ressources de recette, rétablir Pause/tempo normal, contrôler, mettre à jour les quatre suivis, commit/push main et arbre propre. Code sur sa branche, jamais fusionné sans accord explicite.

## Prompt prêt à transmettre

Reprends MCA-10 dans /Users/fire/code/projects/arm/mca depuis le dernier commit de suivi sur main. Lis AGENTS.md, PROJECT_RULES.md, issues/future/0010/resume.md (et d'abord la dernière entrée de comments.md, point de reprise du 13/11 à 15 h 13), research.md, results.md et les dernières entrées de comments.md, puis les plans de recette utilisateur et agent. La pause est levée pour continuer la campagne applicable et le bilan MCA MCS / MCA GitOps.

Les corrections et adaptations nécessaires ainsi que les tâches annexes en parallèle sont déjà autorisées ; ne redemande pas ces accords. Tout échange ou geste utilisateur et toute mutation du cluster restent sur l'agent principal. Conserve les deux clusters et les acquis : Day-0, finalisation, Quick Start MCS/GitOps, 316 tests Textual. Ne réinstalle rien et ne rejoue pas ces passages sans besoin nouveau. Woodpecker : présence du fichier uniquement, jamais son contenu.

Les correctifs f09fbaf et 1d30f31 sont poussés sur mca-10-recette-corrections, non fusionnés. Les assertions de confirmation sont corrigées sur cette branche, mais restent en échec sur main ; aucun check_all vert prétendu. SEC-12 est prouvé. PANNE-2 a désormais ses relances, escalade et reprise jusqu'en production sur demo-break sain ; le seuil >12 h reste non éprouvé. Lis les preuves avant de choisir la suite.

Continue les variantes CI/CD et pannes encore non jouées, SEC-7/SEC-1, puis INST-8 hors tempo rapide. Utilise une référence de recette saine ; la copie locale du candidat prouvé est décrite dans resume.md. demo-app reste bloqué par qs : aucun contournement ni exception pour ce cas. SSH au MacBook 10.0.0.1 est refusé sur 22 et les deux Mac portent le même nom de plateforme ; ne recrée aucun cluster pour le résoudre. Aucune nouvelle issue ni fusion du dépôt source MCA.

Conserve les preuves, distingue réussites, échecs, variantes, interruptions et non joués. Annule les modifications temporaires, actualise les quatre documents de suivi, commite et pousse sur main avant de rendre la main ; code sur sa branche dédiée. Termine avec git status --short et git log @{u}.. vides.
