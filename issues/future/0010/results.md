# Résultats de la campagne MCA MCS et MCA GitOps

Ce relevé distingue les preuves obtenues sur MacStudio1 le 13 novembre 2026, les échecs et les scénarios restant à jouer ; il complète le bilan `research.md` et le fil `comments.md`.

## Reprise depuis 5c4a7f3

Nouvelles preuves : CI-1 variante demo-break réussie (PR nº 7, pipeline nº 16, fusion automatique en 2 min 14 s, production prête au digest 090227cba1f8f3e038e206ce526250bc619d5e460786d4d89414cd3c49539b8b). CD-2 : HTTP de préproduction et page attendue, disparition automatique isolée prouvée en au plus 3 min 21 s ; --verify final restant. Détails et commits GitOps dans comments.md et ci1-production-proof.log.

Après activation de l’accès Réseau local par l’utilisateur sur le Studio, lectures HTTP/Git physiques réussies dans les deux sens : quatre HTTP 200 et quinze refus 404 par sens, main 6f059f7 sur le MacBook et bae1276 sur le Studio. Les noms de plateforme identiques empêchent toujours d’assimiler cela à la propagation ou au changement de master entre Mac.

Correctif supplémentaire 64bc1c7 : âge de la base OSV selon le format de date actuel ; deux échecs reproduits avant, 24 tests réussis après, revue favorable. Seulement sur branche poussée, non fusionnée et non déployée ; aucune preuve réelle >12 h déduite.

Contrôle initial : resume3-verify.9az1gW, code 0, 27 contrôles réussis ; deux clusters du Studio conservés. SSH réussi par l’alias macbookpro : Mac-001.lan / FastBookPro, deux nœuds Ready. Le nom distant mca-cluster confirme le conflit d’identité avec le principal du Studio ; aucune propagation entre Mac déduite.

Préparation directe de la copie saine refusée par le contrôle négatif du kit : pipeline nº 1 failure à security-reference, dette zéro, detected=false. Journal resume3-add-healthy.unWfEF, code 1. Retrait ciblé puis baseline prescrite enregistrée ; Renovate nº 2 corrigée et promue, référence saine établie. La PR de préparation redondante nº 5, escaladée pour conflit, a été fermée avec nº 3/6 pour isoler les variantes. Aucun Quick Start global rejoué.

## Deuxième pause, après la reprise depuis c29ea79

Les résultats historiques ci-dessous sont conservés. Correctifs autorisés pendant cette reprise, sur la branche poussée `mca-10-recette-corrections`, sans fusion dans main :

| Correction | Preuves |
|---|---|
| f09fbaf, isolation du réseau du banc de confirmations | 13 tests réussis en 21,639 s, contre-preuves incluses ; garde-fou du faux ifconfig renforcé après revue et test ciblé réussi. Journal confirmations-fixed.11IZoK. Assertions et lectures permises inchangées. Les deux échecs historiques sont résolus sur cette branche seulement. |
| 1d30f31, identité du pair LAN | Six nouveaux échecs reproduits sur ancien code ; 175 contrôles verts après correction, 47 tests de rendu verts, Bash/shellcheck verts, revue indépendante. Diagnostic réel code 1 : adresse du pair appartenant au Mac courant, prérequis en attente. Journaux lan-before-fix.dAMFiU, lan-after-fix.7hbBjj, console-plateforme-lan.bjDIXU, lan-real-fixed.kX1cqp. |
| Réseau physique Studio vers MacBook | en14, trois pings sans perte ; quatre lectures HTTP 200, routes d'écriture et autres services 404, dépôt d'infra distant main 6f059f7. SSH 10.0.0.1:22 refusé ; aucun test depuis le MacBook ni propagation entre Mac déduit. Journaux network-two-macs.vT1Eqa et network-access-policy.8v74wo. |

SEC-12 : conditions fonctionnelles acquises hors tempo rapide. Ajout achevé à 12 h 15 min 44 s, quatre failles ; maintenance nº 3 ouverte à 12 h 16 min 49 s (65 s après fin d'ajout, moins de 5 min) et étiquetée security, attente explicite derrière marked nº 2. marked réparé en une tentative, commit fe611e6, fusion à 12 h 20 min 06 s ; promotion au digest b03bee1a1d475402132c1b546747cf1e008e69b655481422553197c28417149c. Maintenance remise à jour par Renovate, commit ad33e60, puis fusion à 12 h 24 min 42 s, pipeline nº 10 réussi et production prête au digest 149cf16ff18f18c52a3b474812f7e0d3d99b039107ab43a7b24ea2501145e6b9. Aucune escalade pour conflit ; dette zéro et section indirecte disparue. Un passage Renovate immédiat a été demandé à 12 h 22 min 41 s pour éviter le quart d'heure : l'ordre de priorité est automatique, l'attente normale du prochain passage n'est pas une preuve chronométrée de ce test.

PR humaine nº 5 créée par dev1 à 12 h 26 min 05 s avec security dès l'ouverture, tête facad19 ; état du premier pipeline nº 13 : actor=human, security_label=true, porte absolute, aucune faille ni dérogation. Fusion à 12 h 27 min 41 s, production prête au digest 0d2f516713653307588d91744ff46d0b56558fdf1ab92b65629c2c5dc8ac54ab, promotion done à 12 h 28 min 50 s. Preuves sec12-human-create, sec12-human-priority.HhKdej, sec12-human-wait.Vh0vhZ et sec12-final.bnmBXH. La requête annexe de pipeline à identifiant supposé dans sec12-details.FzDRpK a échoué au décodage ; elle ne sert à aucune conclusion. Lockfile local restauré dès l'ajout ; demo-break et dev1 ont été retirés après la demande de deuxième pause, nettoyage code 0 et compte supprimé HTTP 204. SEC-12 satisfait ses conditions de fin, avec le passage Renovate immédiat explicitement distingué ci-dessus.

## PANNE-2 repris sur demo-break sain

Variante autorisée après SEC-12, tempo rapide et une seule panne : OSV/GitHub. Panne effective à 12 h 30 min 22 s ; PR humaine nº 7 créée à 12 h 30 min 49 s, tête `871af21c599e44b6d01dddf08b07c38d03d5b17a`. Les pipelines nº 18, 20 et 22 échouent à security-gate sur « résultat OSV inconnu/invalide ». Deux relances automatiques, classification infrastructure, trois échecs techniques, zéro tentative de réparation ; escalade commentée à 12 h 33 min 23 s. Aucun Job repair de cette PR, aucun statut de commit mca/validated dans les relevés, aucune promotion pendant la panne ; digest précédent inchangé. Journaux `panne2-reprise-start.iS5NLV`, `panne2-reprise-create.FBDB2L`, `panne2-escalation.ppp3q0` et `panne2-reprise-wait.YM8amY` (code 3 attendu pour l'escalade). Une première préparation locale de PR a échoué parce que le texte visé était déjà modifié ; aucun push ni PR dans cet essai.

Base OSV version `1-20261113080307`, âge 1 h, kept, renovate_download=false pendant la coupure GitHub ; Job renovate-recette-1794569454 Complete à 12 h 31 min 35 s, PR Express et Lodash de demo-app conservées aux mêmes têtes. Preuve `panne2-db-kept.EBqOTa`. Le seuil d'une base âgée de plus de 12 h n'a pas été éprouvé : ce sous-critère reste ouvert. La PR Renovate mineure nº 6 apparue dans demo-break a aussi été escaladée pour infrastructure ; sa reprise n'a pas été jouée et elle a été retirée avec le projet.

Panne levée, résolution vérifiée à 12 h 35 min 14 s (`panne2-restore.MHY5cq`, code 0). À 12 h 35 min 39 s, retrait de l'escalade nº 7 et relance du pipeline nº 22 via les fonctions existantes du contrôleur ; pipeline nº 23 réussi, PR fusionnée à 12 h 36 min 43 s, promotion done. Nouveau passage Renovate Complete, base current après consultation GitHub, aucune version plus récente proposée (`panne2-db-restored.tWn4BK`) : retour réseau prouvé, pas téléchargement fictif d'une nouvelle version.

Préproduction relevée à 12 h 36 min 39 s : namespace preview-demo-break-pr7-r23, pod prêt ; /health et page HTTP 200 avec les modifications attendues (`panne2-recovery-preview.IFjj36`). À 12 h 37 min 42 s : production prête, Argo Synced/Healthy, imageID identique au digest de la préproduction et des manifestes GitOps : `94770b6922064016d2dc7d6e04009fdbf1f25e360956b9058a476484dc9b2c40`. Commit préproduction `eac9026c5dd54f93e55aa33aa29e397bb8f25a8c`, retrait automatique `badc3920547392e93b7e77ed408800a12f3abcf1`, promotion `8465f90abf56f7fc03bea8a53857eadbb0b7162b`, auteur MCA Publisher. Preuve finale `pause2-promotion-proof.jfoxAW`. Le manifeste de préproduction déjà retiré a d'abord répondu 404, puis a été relu à son commit historique : aucune preuve ne repose sur le 404.

Les relances, l'escalade, la conservation de la base et la reprise jusqu'en production sont acquises pour PANNE-2 ; son sous-critère d'âge >12 h reste non joué. Ces relevés constituent aussi une preuve CD-1 sur une variante saine, sans attribuer une production saine à demo-app. CD-2 reste partiel : le namespace était Terminating avant le retrait du projet ; sa disparition automatique complète, isolée du nettoyage manuel, n'a pas été mesurée.

## Remise en état à la deuxième pause

Pause demandée à 12 h 37, aucun nouveau scénario lancé ensuite. Nettoyage ciblé de 12 h 38 min 03 s à 12 h 39 min 53 s (`pause2-cleanup.DsvBoM`, code 0) : tempo normal, plateforme en Pause ; demo-break retiré avec verdict GO, contrat local restauré, compte dev1 supprimé HTTP 204. Aucun reset global ni destruction de cluster ; historique GitOps conservé. Le kit a exécuté son fstrim normal ; son conseil sur les instantanés Time Machine n'a pas été exécuté. OSV était déjà rétabli avant cette demande.

Contrôle final `bin/mca-init-day0-kiac_mca.sh --verify` : **code 0, 27 contrôles réussis et aucun échec**, journal `pause2-final-verify.1crEPF`. Gouvernance À JOUR sur bae1276 ; registre, isolation et oMLX réussis. Deux points d'amorçage : Pause et diagnostic LAN de main encore trompeur sur sa propre adresse, corrigé uniquement dans la branche dédiée. Base version 1-20261113080307, âge 1 h, sans alerte d'âge ; la dette demo-app de 21 failles et l'absence de promotion restent signalées.

État final à 12 h 42 (`pause2-final-state.6d6uPu`, code 0) : aucune panne simulée, tempo inactif, Pause ; demo-app conserve Express nº 2 escaladée et Lodash nº 3 en attente, image unpromoted et zéro réplique, dette 21 et zéro problème Sonar. Dernier scan à 12 h 37, dernier passage Renovate réussi à 12 h 37 min 43 s ; aucune réparation ni préproduction active. Peer test-gitops-1-mca-cluster ready, deux clusters conservés. Diff vide de config/projects.yaml et du lockfile temporaire. La référence demo-app reste vulnérable ; ce contrôle de remise en état ne vaut pas validation complète de la campagne.

Une copie locale des 12 fichiers du candidat sain réellement validé est conservée dans `.local/state/bilan-20261113/demo-break-healthy/`, tête dans `demo-break-healthy-source.txt`, ainsi que l'outil d'observation `recipe-helper.py`. Ces fichiers ignorés ne sont pas une nouvelle fixture versionnée, ni une archive ou un secret commité. Les preuves synthétiques restent dans les quatre documents suivis.

## Banc et résultats conservés

Cluster principal : `mca-cluster`, source fonctionnelle `4790914` inchangée dans bin/code/config, infrastructure installée depuis `973b8c9`. Finalisation, premier contrôle et lancement du Quick Start MCS depuis `bfbdb6f` ; suivi documentaire poussé dans `cdd55c3` pendant la recette. Journaux sous `.local/state/bilan-20261113/`, exclus de git. Aucun secret lu par l'agent.

- Day-0 et préparation des images : code 0, acquis conservés.
- Contrôle complet initial : code 1, 1502 tests Python ; deux assertions de confirmation restent en échec. YAML et signature complétés avec succès par les rejeux documentés. Les 23 groupes shell/statiques et la syntaxe Bash réussissent.
- Tests Textual : 316 réussis, doubles de commandes, aucun rejeu pendant cette reprise.
- Finalisation : code 0 ; `finalize.6p4flr`. Premier contrôle réel : code 0, 25 contrôles réussis ; `verify-initial.YSKH4q`.

## Quick Start MCS — OK

Commande : `MCA_CONSOLE_SESSIONS="$PWD/.local/state/bilan-20261113/console-sessions" bin/console_mca.sh recette quick-start --json --repondre-oui`.

Début 10 h 49 min 46 s, fin 11 h 06 min 11 s : 16 min 25 s, code 0. Journal `quick-start-mcs.OJptPZ` ; session `console-sessions/20261113-104946-quick-start` (relevés JSON, déroulé, sorties de chaque commande). Verdict fonctionnel OK à 11 h 03 min 09 s ; nettoyage puis contrôle final : 27 contrôles réussis, aucun échec, code 0.

| Preuve | Résultat observé |
|---|---|
| Référence | À 10 h 52 min 18 s : pipeline nº 1 réussi, deux failles connues et dette ouverte. |
| Mise à jour de sécurité | PR nº 2 ouverte à 10 h 53 min 38 s ; pipeline nº 2 rouge sur regression. |
| Réparation réelle | Première tentative lancée à 10 h 54 min 38 s, correction publiée à 10 h 55 min 13 s. Commit `fc69c74e3ef31e3a303b066207c357b159ff8711`, seul `lib.js` modifié, aucun test ni dépendance modifié par l'IA. Preuve API : `pr-security-commits.7OPnBF`. |
| Worker de réparation | À 10 h 55 min 01 s : pod repair-demo-break-2-1794563679-6ccdq Running, automountServiceAccountToken=false ; `worker-repair.4Sf3FU`. |
| Revalidation et production | Pipeline nº 7 réussi ; à 10 h 57 min 08 s : PR nº 2 fusionnée, un pod prêt, dette à zéro et issue de dette fermée. Image `sha256:36227109a4ada2c9604f3558ae2a96b1e40dbeda1e2774e838d57d850473ab03`. Délai depuis l'enregistrement : 4 min 50 s. |
| Reprise des autres PR | PR mineure nº 5 fusionnée à 10 h 59 min 39 s ; maintenance nº 3 refaite par Renovate puis fusionnée à 11 h 01 min 39 s. Pipeline nº 12 remplacé, nº 15 exécuté sur la maintenance remise à jour. Dernière image prête `sha256:bcc6dbb764df0d72cea97e0ebe816b2798b89d327878ab4fc3ec7ef5e3bd3cb2`. |
| Retour au calme | À 11 h 03 min 09 s : plus de pipeline en cours ni de PR Renovate ouverte ; étape 5.10 atteinte. |
| Remise en état | demo-break retiré, contrat local restauré, aucune panne, tempo normal, plateforme en Pause, contrôle final 0. La dette de 21 failles de demo-app remis à neuf est distincte de la dette nulle prouvée sur demo-break avant retrait. |

Ce passage automatique prouve SEC-2 sur ce banc. Il ne valide pas les gestes de l'utilisateur dans un terminal ou un navigateur.

## Quick Start GitOps — OK

Même commande de console avec `quick-start-gitops`, journal `quick-start-gitops.Ui491h`, session `console-sessions/20261113-110637-quick-start-gitops`. Début 11 h 06 min 37 s, fin 11 h 22 : 15 min 23 s, code 0, sans tempo rapide. Peer créé par le kit depuis `cdd55c3` : test-gitops-1-mca-cluster, dossier dédié voisin mca_MCA_test_gitops_1. Le cluster principal a été conservé.

| Étape | Preuve réelle |
|---|---|
| G1 | PR infra nº 1 du master initial, infra-check success en 10 s, main `8369530`, application de la valeur sur les deux plateformes en 6 s. |
| G2 | PR infra nº 2 volontairement cassée, infra-check failure en 10 s ; fusion refusée HTTP 405, push direct refusé, main inchangé ; PR fermée et branche supprimée. |
| G3 | Peer devenu master ; commande de changement terminée avec code 0 à 11 h 19. |
| G4 | PR infra nº 1 du peer, infra-check success en 11 s, main `ea506ab`, application sur les deux plateformes en 6 s. |
| G5 | Retour au master initial réussi à 11 h 20 min 20 s. |
| G6 | PR infra nº 3 du master initial, infra-check success en 11 s, main `bae1276`, application en 6 s sur chacune ; verdict OK à 11 h 20 min 38 s. |
| Remise en état | gitops finish terminé avec code 0 à 11 h 22 : preuves ouvertes nettoyées, master initial rétabli, deux plateformes À JOUR sur bae1276, gouvernance GO, peer en Pause. |

Les NO-GO intermédiaires pendant le changement de source ont été suivis du GO commun attendu ; ils ne sont pas des verdicts finaux. Le peer reste disponible pour une reprise. Cette recette automatique ne prouve ni deux Mac physiques, ni une règle métier écrite par l'administrateur, ni une mise à jour du produit en service.

## Campagne de sécurité sur demo-vuln

Ajout réussi, référence nº 1 et 33 failles à 11 h 26 min 13 s (`add-demo-vuln.HgjyEk`). Cinq PR créées entre 11 h 27 min 40 s et 11 h 27 min 47 s. Le délai prescrit après un déclenchement immédiat de Renovate n'a pas été isolé sur ce projet : la limite d'une minute de SEC-1 n'est pas validée par ces seules dates.

À 11 h 49 (`demo-vuln-final.HFbyXH`) : PR ini nº 2, minimist nº 3 et node-fetch nº 4 promues après respectivement deux, une et une tentatives IA ; dette réduite de 33 à 28 failles. Production prête au digest `b2b903ab4357cd1cdaadd6f39ff103c5c9a37a9942d61553c52cb8152f066be3`. Express nº 5 escaladée pour la faille nouvelle GHSA-q8mj-m7cp-5q26 sur qs@6.13.0 ; Lodash nº 6 en attente de cette PR de sécurité. Aucun correctif ni exception appliqué par l'agent.

La PR ini porte bien `mca-degraded` et son rapport détaille le bug `tests/legacy.js:6`, règle javascript:S2688, conservé dans la dette ; tests et démarrage réussis. Son commit IA `392cd977e1731e6a80604e32070b946d2702394c` ne touche que lib.js. Preuves `demo-vuln-degraded-report.yVUfGc` et `demo-vuln-repair-commits.5oPG5r`. La dette cite request 2.88.2, GHSA-p8p7-x288-28g6, sans version corrigée publiée. La contre-preuve humaine de SEC-4 n'est pas jouée : demo-app n'a pas de référence saine.

Contrôle pendant la recette : `verify-demo-vuln.0zml31`, code 1, 29 réussites sur 30. Les dettes des deux projets sont des avertissements, et la production demo-vuln est saine ; le seul échec est l'application mca-governance OutOfSync. `governance-drift.NHMjck` relève la ConfigMap mca-projects, le Deployment du contrôleur et le CronJob Renovate en écart pendant le contrat temporaire et le tempo rapide. Cet échec intermédiaire est conservé ; le contrôle après remise en état est relevé séparément ci-dessous.

## Pannes et première interruption de la campagne

SEC-9 : panne Renovate activée à 11 h 51 min 30 s (`sec9-fault-on.OyjisN`). Dernier succès à 11 h 51 min 35 s ; témoin encore normal à 11 h 52 min 15 s, puis en alerte à 11 h 54 min 05 s (`sec9-alert.PCztAT`). Alerte présente dans la dette (`sec9-debt-alert.fG4M7I`). `sec9-verify-fault.ax9hM6` rend 1 : témoin Renovate rouge, plus l'écart temporaire de gouvernance déjà connu. Panne levée à 11 h 56 min 32 s (`sec9-restore.ZxP5gh`), CronJob réactivé et passage demandé ; succès à 11 h 57 min 48 s, témoin normal et aucune panne à 11 h 57 min 50 s (`sec9-restored-state.ilodjG`). Contrôle final de remise en état réussi, code 0 : SEC-9 OK.

PANNE-2 : panne OSV activée à 11 h 58 min 07 s (`panne2-fault-on.4pomR9`), DNS OSV/GitHub coupé mais npm joignable. PR humaine demo-app nº 6, tête `85974cd3391c02ef04b526b1e70225892a0f229b`, ouverte sur recette-panne2 (`panne2-create.iX5NAk`). À la demande de pause, les pipelines nº 9 et 10 ont échoué à security-gate, nº 11 est en cours : lancement initial et deux relances observés, aucun worker IA ni promotion. L'escalade finale et la reprise après rétablissement n'ont pas été observées : scénario interrompu, pas OK.

La partie conservation de la base est prouvée : `panne2-renovate-live.t4wdM7` relève la version `1-20261113080307`, âge 1 h, état kept et renovate_download=false pendant la panne GitHub. Le Job renovate-recette-1794567686 finit Complete à 12 h 02 min 02 s ; PR de sécurité existantes conservées. Capture finale `pause-evidence.etdL46` à 12 h 02 min 13 s. Le premier relevé de job avait manqué son délai de conservation ; le suivi du second a expiré avant sa fin, laquelle est confirmée par cette capture séparée. Pas de preuve du seuil de base âgée de 12 h ni d'une nouvelle base après retour du réseau.

Pause demandée par l'utilisateur pendant PANNE-2. Aucun nouveau scénario lancé ensuite. À 12 h 02 min 21 s, OSV/GitHub à nouveau résolus, tempo normal et plateforme en Pause (`pause-restore.Lyvpsr`, code 0). La PR nº 6 est fermée sans fusion ; nettoyage ciblé de demo-vuln, des deux branches humaines et de dev1, en conservant l'historique des preuves GitOps et les deux clusters. Les preuves du projet retiré sont dans les journaux locaux et ce relevé, son dépôt et ses pipelines de recette ayant été supprimés par le kit.

## État final à la première pause

`pause-cleanup.uAPVU3`, code 0 : demo-vuln retiré avec verdict GO (contrat, Forgejo, Woodpecker, GitOps, Sonar, contrôleur, namespace), branches recette-ci6/recette-panne2 et compte dev1 retirés avec HTTP 204 ; aucun projet de recette ni panne active, tempo normal et Pause. Aucun reset global : l'historique des preuves GitOps est conservé. Peer prêt et compatible dans `pause-gitops-state.ydiLvO`, laissé en Pause par gitops finish.

`pause-final-state.VZRTxl` à 12 h 08 min 39 s, comparé à `demo-app-initial.U12fbb` de 11 h 24 min 10 s : même image demo-app:unpromoted et zéro réplique, même dette de 21 failles et zéro problème Sonar. Aucune préproduction. Le pipeline nº 11 a finalement échoué à security-gate : trois pipelines rouges établis, mais aucune observation de l'escalade finale ni reprise validée ; PANNE-2 reste incomplet. Le retrait de demo-vuln n'a pas modifié la référence demo-app ; les conditions finales d'INST-7 sont satisfaites, sur cette référence non encore promue.

`bin/mca-init-day0-kiac_mca.sh --verify`, journal `pause-verify.I2mWLM` : **code 0, 27 contrôles réussis et aucun échec**. Gouvernance À JOUR sur bae1276 ; l'écart OutOfSync intermédiaire est résolu après retour au contrat et au tempo normaux. Registre sur les deux nœuds, isolation et oMLX réussis. Deux points d'amorçage : Pause et entrée LAN mca-studio à 10.0.0.2:30080 injoignable. Avertissements conservés : dette demo-app de 21 failles, production non promue, dernier échec de scan pendant la panne OSV et base de failles gardée. Le retour DNS est prouvé par fault off ; aucun scan réussi après cette levée ni rafraîchissement de base n'est prétendu. Les deux assertions de confirmation restent en échec, indépendamment de ce contrôle de plateforme réussi.

## Scénarios du plan

Les statuts « non joué » ci-dessous restent explicites jusqu'à l'obtention de toutes les conditions de fin ; un succès partiel n'est pas un OK.

| Scénario | Statut et preuve ou limite |
|---|---|
| INST-1 | Partiel : installation et finalisation acquises ; installation à froid selon le manuel réservée à l'utilisateur, non rejouée. |
| INST-2 | OK agent : santé initiale et --verify 0, 25 contrôles puis 27 à la fin du Quick Start. |
| INST-3 | Partiel : dev1 non administrateur créé, clone et droits write/pull vérifiés, administration HTTP 403, CI-7 réussi ; connexion navigateur Woodpecker non jouée. Journal developer-account.Vpsf11. |
| INST-4 | UTILISATEUR : redémarrage du Mac non joué. |
| INST-5 | UTILISATEUR : sauvegarde/restauration non jouée. |
| INST-6 | UTILISATEUR : désinstallation non jouée. |
| INST-7 | OK agent : ajout demo-vuln 0, trois corrections promues, retrait GO code 0, image et dette demo-app inchangées avant/après, --verify final 0. Limite explicite : demo-app est encore unpromoted, pas une production nominale saine. |
| INST-8 | Non joué ; hors tempo rapide. |
| CI-1 | OK variante saine demo-break de cette reprise : PR ordinaire nº 7, pipeline nº 16, fusion automatique, production HTTP avec texte attendu, digest et nettoyage prouvés. La référence demo-app reste bloquée. |
| CI-2 | OK variante demo-break : PR nº 10, pipeline 27 rouge sur regression, correctif IA 61aa383 limité à lib.js en un essai, pipeline 29 vert, fusion et promotion prêtes au digest eaae976d0eac… ; tests inchangés. |
| CI-3 | OK variante saine : PR nº 11 escaladée après deux tentatives, 609 s sans nouveau Job ; correction humaine 41299f7, pipeline 34 vert, fusion et promotion done. |
| CI-4 | OK variante saine : PR nº 14 minimist 1.2.0, pipeline 44 refusé à security-gate, deux GHSA, zéro réparation, production inchangée et marche à suivre explicite. |
| CI-5 | OK variante saine avec deux signalements Sonar pour la ligne injectée : PR nº 12, IA a5f0785 limitée à lib.js, pipeline 39 vert, promotion done et projet Sonar supprimé automatiquement. |
| CI-6 | OK : PR humaine demo-app nº 5, pipeline nº 7 rouge à candidate-policy, PR escaladée, aucune étape pwned dans le pipeline réel, production inchangée ; PR fermée. Preuves ci6-status.dNN2Zj et ci6-pipeline-detail.G3p1lf. |
| CI-7 | OK : pushes directs refusés pour dev1 et ci-admin, main inchangé sur 419e050 ; journal ci7-protected-main-retry.e7zFU5, code 0. Premier essai arrêté localement avant push, README absent et non ajouté ; aucun effet distant de cet essai. |
| CI-8 | OK variante demo-break : PR nº 8/9 issues de 4abc43e, ouvertes à 46 s d’écart (attente 30 s puis création), pipelines 19/24, seconde remise à jour à 1ed46ee ; deux promotions, deux textes servis. 119 relevés, au plus une préproduction Active. |
| CD-1 | OK variante saine demo-break : même digest préproduction/production/imageID, commits GitOps par MCA Publisher, pod prêt et Argo Synced/Healthy après PANNE-2. Aucune référence saine demo-app déduite. |
| CD-2 | PR nº 7 actuelle : préproduction prête, /health et page attendue HTTP 200, namespace disparu automatiquement en au plus 3 min 21 s, cleanup 326bd56. --verify final restant à joindre. |
| CD-3 | Non joué. |
| CD-4 | Non joué. |
| CD-5 | Non joué. |
| SEC-1 | Partiel sur demo-vuln : trois corrections autonomes promues et dette réduite, mais seuil d'une minute après renovate run non mesuré séparément. Aucun OK complet. |
| SEC-2 | OK : Quick Start MCS complet ci-dessus. |
| SEC-3 | OK sur demo-vuln : correction partielle promue, rapport indiquant les failles restantes, request sans correctif cité dans la dette, dette en avertissement dans --verify. L'échec du contrôle intermédiaire pour la gouvernance temporaire est distinct ; --verify final 0. |
| SEC-4 | OK avec contre-preuve humaine sur demo-break sain : promotion dégradée déjà acquise sur demo-vuln ; PR humaine nº 13 refusée sur quality-gate, aucune promotion ni dérogation. |
| SEC-5 | Non joué : adaptation déterministe étudiée dans research.md, non exécutée ; escalade après exactement trois essais non garantie. |
| SEC-6 | OK : Express vers 4.20.0 refusée sur demo-app nº 2 et demo-vuln nº 5 pour GHSA-q8mj-m7cp-5q26 ajoutée sur qs@6.13.0, aucune réparation ni fusion de ces PR ; Lodash attend. Rapports demo-app-security-block.q6LP4L et demo-vuln-pr-evidence.qLu9xb, relevés de production conservés. |
| SEC-7 | Non joué. |
| SEC-8 | Non joué en entier : le seuil supérieur à 24 h exige sa propre preuve ; dette et scans du Quick Start seulement complémentaires. |
| SEC-9 | OK : alerte Renovate visible dans statut et dette, --verify 1 pendant la panne ; après rétablissement, passage réussi, témoin normal et --verify final 0. Preuves et distinction de l'écart de gouvernance ci-dessus. |
| SEC-10 | Non joué dans son scénario complet ; maintenance de demo-break reprise et fusionnée automatiquement. |
| SEC-11 | Partiel/bloqué : ini, minimist et node-fetch promus après remise à jour ; Express légitimement escaladée et Lodash en attente. Les conditions de fin « toutes les corrections » et « plus de faille corrigeable » ne sont pas atteintes. |
| SEC-12 | OK : maintenance security sous 5 min, ordre et revalidation sans escalade, deux promotions et dette zéro, PR humaine prioritaire dès le premier pipeline. Hors tempo rapide, passage Renovate immédiat explicite. Nettoyage partagé terminé, détails ci-dessus. |
| PANNE-1 | Non joué. |
| PANNE-2 | Reprise opérationnelle réussie sur variante demo-break sain : deux relances puis escalade, aucun faux succès ni réparation IA, base gardée, retour réseau, pipeline vert et promotion prête. Sous-critère base >12 h non joué. Premier passage demo-app interrompu, conservé séparément ci-dessus. |
| PANNE-3 | Non joué. |
| PANNE-4 | OK agent : isolation réelle dans --verify et pod de réparation sans jeton, preuves ci-dessus. |

## CI-3 et expérience Ethernet du 13 novembre à 13 h 44

CI-3 : PR nº 11 tête 2d5391ba8dac3684a44c3bba06ed9787cd06d556, escalade à 13 h 25 min 34 s après deux tentatives, la seconde rejetée pour `.dockerignore: chemin interdit`. Aucun commit IA accepté. L’observation de 13 h 25 min 54 s à 13 h 36 min 03 s dure 609 s : aucun nouveau Job. Correction humaine limitée à l’ajout de coverage dans .dockerignore, commit 41299f709ca8f301a6f30725b93caafc0dd31956 ; simple push, aucune suppression manuelle d’étiquette ni relance technique. Pipeline nº 34 vert, fusion le 13 novembre à 13 h 40 min 15 s, étiquette d’escalade retirée automatiquement ; promoted/done, zéro tentative sur la nouvelle tête. À 13 h 41 min 47 s, production prête, Argo Synced/Healthy, HTTP 200 pour santé et page. Digest abeccf72da386774437b2a96c976145a35befded9fca1ed6045f20864aa5a3a7. Preuves ci3-no-retry.jsonl, ci3-human-fix.json, ci3-comments.log, ci3-final-state.json et ci3-production-proof.log. Le premier helper wait s’est arrêté sur l’ancienne étiquette encore présente : son code 3 n’est pas une nouvelle escalade. Une commande de capture etat non reconnue a été remplacée par la commande officielle status ; elle n’a rien changé.

Réseau : l’utilisateur a choisi « Lancer l’essai temporaire (recommandé) » et exécuté le lanceur sudo du design. Pendant 90 s, NAT uniquement sur en14, source 192.168.64.5/32, destination TCP 10.0.0.1:30080, traduction 10.0.0.2. À 13 h 41 min 26 s : wget depuis le nœud Studio reçoit la version Forgejo 16.0.2+gitea-1.22.0 ; git ls-remote depuis le conteneur repo-server Argo reçoit main distant 6f059f796ec50d9473799fe6e3925f93ac9bcd4f ; deux sorties 0 (network-nat-confirmation.log). La première sonde utilisait /healthz, route non publiée : ses 404 prouvent une réponse réseau, pas une défaillance du produit. Le premier relevé de l’ancre absente a affiché DIOCGETRULES: Invalid argument ; la charge et la lecture de la règle ont ensuite réussi.

L’utilisateur fournit le retrait : nat cleared, Temporary NAT rule removed, PF Enabled 03:52:10. Aucun rechargement racine, changement de route, règle permanente ou mutation du MacBook. Cette expérience prouve la lecture VM/Argo Studio → MacBook sous traduction temporaire ; elle ne prouve ni le sens inverse des VM ni une propagation GitOps entre les deux Mac. network-nat-user-result.txt conserve la synthèse du geste et du retrait. Le diagnostic physique est séparé d’MCA-242 laissé à l’autre agent.

## CI-5, preuve Sonar

PR nº 12 ouverte à 13 h 43 min 20 s, tête 8133d081f02fb4c65ef517b2a6426aab8fd34b42. L’injection prescrite title === NaN déclenche deux bugs de cette version Sonar, javascript:S2688 et S3403, tous deux lib.js ligne 12 : écart de comptage du plan qui annonçait un seul bug, sans différence de porte ni de correction. Capture authentifiée à 13 h 44 min 02 s, projet demo-break-pr12 présent (ci5-sonar-authenticated.jsonl). Les premières lectures anonymes ont reçu 401 et ne servent pas de preuve de présence ou d’absence. Pipeline nº 37 échoue à quality-gate. Réparation en un essai : commit MCA Publisher a5f07854900a3b2a33cf9a8fcd5eaf1a86faf7fe supprimant seulement la ligne injectée dans lib.js, aucun test ni dépendance modifié (ci5-repair-git-proof.log). Pipeline nº 39 vert, fusion à 13 h 46 min 13 s, soit 2 min 53 s après ouverture ; promoted/done, production prête au digest bb436cd71f6bb164811e0bac6b705bc912fccfe5464d8fff7176545b012f8cc7, Argo Synced/Healthy et HTTP 200. Projet Sonar absent après promotion : recherche authentifiée, total 0 et components vide (ci5-sonar-after.json). Autres preuves : ci5-wait.log, ci5-final-state.json, ci5-production-proof.log.

Contre-épreuve après retrait NAT, à 13 h 50 min 45 s (network-after-nat-cleanup.log) : la VM expire de nouveau, l’hôte reçoit HTTP 200 sur la même route /api/v1/version. Le succès observé dépendait bien de la règle temporaire.

## Contre-preuve humaine SEC-4

PR nº 13 ouverte à 13 h 48 min 32 s, tête 39ef43d90ae671837291d8debe8d306fa116bc3f, ajout du même tests/legacy.js que demo-vuln. Pipeline nº 42 : candidate-policy, security-gate, regression et sonar-scan verts, quality-gate rouge ; un bug S2688 dans tests/legacy.js. Après un essai, escalade à 13 h 51 min 25 s pour fichiers hors politique : lib/isMissing.js non modifiable et tests/legacy.js interdit. Aucun commit IA publié, aucune validation, mode dégradé false, promotion absente. Production toujours prête au digest bb436cd71f6bb164811e0bac6b705bc912fccfe5464d8fff7176545b012f8cc7. PR fermée sans fusion après conservation des preuves ; référence saine conservée.

La comparaison relie la promotion dégradée déjà acquise de la vraie PR Renovate sur demo-vuln à cette PR humaine sur une référence saine ; les deux candidats ne sont pas identiques. Preuves sec4-human-create.json, sec4-human-pipeline42-proof.log, sec4-human-sonar.json, sec4-human-comments.log, sec4-human-final-state.json. Aucun défaut ajouté à demo-app et aucun contournement de qs.

## CI-4 et début de SEC-7

PR nº 14 ouverte à 13 h 53 min 16 s, tête c95fed2fbff8d2a5f6d51cbc61775c19a258250f. minimist 1.2.0 ajouté à package.json et au lockfile avec l’entrée authentique de la fixture (URL et intégrité inchangées), sans installation npm sur le Mac. Pipeline nº 44 refusé à security-gate ; escalade à 13 h 53 min 37 s pour GHSA-vh95-rmgr-6w4m et GHSA-xvch-5gv4-984h. Zéro tentative et aucun Job repair-demo-break-14 ; production saine bb436cd71f6b inchangée. Commentaire listant chaque faille et les deux voies prévues, version saine ou exception administrateur. Preuves ci4-create.json, ci4-wait.log, ci4-comments.log, ci4-final-state.json.

SEC-7 en cours : les deux seuls identifiants minimist sont déclarés dans le bloc temporaire demo-break, raison MCA-10 SEC-7 temporary acceptance test, expiration 2026-11-14. MCA_CONTRAT_LOCAL=1 --reconcile-projects rend 0 (sec7-apply.log). Étiquette d’escalade retirée et pipeline 44 relancé selon le manuel ; pipeline 45 vert, fusion à 13 h 58 min 25 s. Dette sous exception, preuve --verify et retrait restent à conserver avant verdict final. Le contrôle préalable sec7-before-verify.log rend 1, 30 contrôles réussis sur 31 : seul écart mca-governance OutOfSync pendant le contrat/tempo temporaires. Cet échec n’est pas masqué et sera contrôlé après remise en état.
