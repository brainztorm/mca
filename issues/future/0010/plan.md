# Plan de reprise et de correction de la campagne

Ce plan organise les corrections constatées et la poursuite des preuves MCA MCS et MCA GitOps depuis `c29ea79`.

## Accord et limites

L'utilisateur a levé la pause, puis autorisé « Corrige directement » et confirmé l'accord pour travailler, corriger et adapter. Les analyses indépendantes peuvent être déléguées. Les gestes utilisateur et les mutations de plateforme restent pilotés au premier plan. Clusters existants, résultats acquis et refus de sécurité sont conservés ; aucune nouvelle issue ni fusion du dépôt source MCA. Les preuves précédentes ne sont pas réécrites.

## Lot 1 — Isolation des confirmations

Constat : `test_console_confirmations.py` laisse le vrai `ifconfig` exposer le réseau du Mac au bac de test. Les lectures d'état de setup et de la console déclenchent alors un GET LAN inattendu. Aucun effet destructif avant confirmation n'est établi.

Sur la branche `mca-10-recette-corrections`, remplacer `ifconfig` dans le bac par un outil déterministe : lecture sans argument limitée à loopback, appel avec arguments journalisé et refusé. Garder les assertions et la liste des lectures permises inchangées. Prouver l'isolation et le refus des mutations réseau, puis exécuter le module complet de confirmations, contre-preuves incluses. Aucun changement de production ni reconstruction nécessaire pour ce lot.

## Lot 2 — Campagne applicable

Terminer SEC-12 hors tempo rapide selon sa fixture prescrite, restaurée immédiatement après enregistrement. Lorsque demo-break est sain, l'utiliser pour les variantes de recette qui exigent une référence saine : PANNE-2 en priorité, puis CI/CD et états de plateforme compatibles. Les différences de recette et limites sont explicites dans results.md. Une panne à la fois, chacune levée avant la suivante. Ne pas accorder d'exception à la faille qs de demo-app.

Compléter les lectures et refus réseau sur le lien physique 10.0.0.2 vers 10.0.0.1. SSH refusé sur le MacBook et noms de plateforme identiques sont des limites à établir, sans recréation. Ne pas déduire d'une lecture réseau une propagation GitOps entre les deux Mac.

## Correctif de diagnostic LAN constaté pendant la reprise

Le diagnostic peut annoncer un pair joignable après avoir sondé une adresse appartenant au Mac courant. Avant la sonde, vérifier cette appartenance dans lan_peers_check et governance_releve_lan ; produire un prérequis en attente dans --lan-check/--verify et ÉCART dans la vue, sans requête HTTP ni faux commit distant. Fichiers : bin/mca-init-day0-kiac_mca.sh, code/tests/test_lan.sh et docs/manuals/administrator/governance-sync.md. Prouver le faux succès sur l'ancien code, puis les cas LAN complets et la compatibilité du rendu. Aucun renommage ou reconstruction nécessaire.

## Fin et preuves

Retirer uniquement les ressources temporaires de cette reprise, rétablir le contrat, le tempo normal et la Pause. Vérifier la remise en état. Mettre à jour results.md, research.md, resume.md et le fil avec commandes, banc, commits, durées, réussites, échecs, interruptions et non joués. Correctifs poussés sur leur branche ; suivi poussé sur main. Aucun rejeu de Textual ou des Quick Start acquis sans nouveau besoin. Contrôle complet à la validation du correctif avant toute fusion, laquelle reste non autorisée.

## Lot 3 — Âge de la base OSV

Constat de reprise : la version amont actuelle 1-20261113080307 encode quatorze chiffres UTC ; le parseur n’en reconnaît que dix et utilise alors la date d’installation. Correction autorisée dans la continuité : accepter les deux formats connus, conserver le refus des dates invalides et le repli pour un format inconnu ; retrouver en mémoire la date d’une base conservée dont published est nul. Fichiers : code/mca/renovate/osv_db_refresh.py, code/tests/test_osv_db_refresh.py et documentation administrateur concernée. Prouver l’échec initial, le téléchargement initial et le réemploi hors réseau sans modifier le cache existant, puis la suite ciblée. Aucun déploiement pendant les scénarios ; distinguer code corrigé sur branche et version effectivement installée. Le seuil réel de douze heures ne devient pas acquis par ces tests isolés.

## Complément du lot 3 — Seuil OSV à la seconde

La revue constate que le journal de rafraîchissement compare correctement l’âge en secondes, tandis que le témoin du contrôleur tronque avant de comparer et retarde l’alerte à 13 h. Correction dans le périmètre déjà autorisé : extraire le calcul en secondes, conserver l’affichage en heures entières, utiliser les secondes pour le seuil et pour la conservation d’une alerte préexistante pendant Pause. Fichiers : code/mca_controller.py, code/tests/test_mca_controller.py, tests du rapport de rafraîchissement et docs/manuals/administrator/verification.md. Frontières à 12 h moins une seconde, exactement 12 h et plus une seconde, avec publication ou date d’installation, hors Pause et en Pause ; prouver l’échec initial puis les classes ciblées et la revue. Aucun déploiement, aucun changement des dates réelles ; PANNE-2 réel reste ouvert.
