# Bilan des objectifs MCA MCS et MCA GitOps

Ce bilan confronte les objectifs du projet et les preuves acquises sur le Mac Studio le 13 novembre 2026. La campagne a repris depuis 5c4a7f3 après SEC-12 et la reprise opérationnelle de PANNE-2 ; la pause est levée. Les deux Quick Start et les 316 tests Textual acquis n'ont pas été rejoués. Le détail par scénario est dans results.md et le prompt de transmission dans resume.md.

Trois correctifs vérifiés et poussés restent sur mca-10-recette-corrections, sans fusion : f09fbaf isole le réseau du banc de confirmations (13 tests verts), 1d30f31 évite de prendre sa propre adresse pour un pair LAN (175 contrôles et 47 tests de rendu verts). 64bc1c7 reconnaît la date actuelle des bases OSV et leur cache historique (24 tests verts), sans déploiement. Les deux assertions historiques sont résolues sur cette branche, pas dans main ; aucun contrôle complet vert n'est annoncé. Les corrections et adaptations sont autorisées pour la continuation du travail, sans nouvelle demande générale d'accord.

## Conclusion sur le produit

Le cœur de la preuve de concept MCA MCS est réalisé et sa chaîne principale est maintenant prouvée sur ce banc : réparation réelle par l'IA locale, revalidation, fusion, promotion par digest, dette nulle et reprise des autres PR. La campagne complémentaire prouve aussi le refus d'un pipeline modifié, la protection de main et le traitement de plusieurs corrections de sécurité. La qualification complète de la version actuelle reste à établir.

Le principal blocage de recette est concret : Express vers 4.20.0 ajoute GHSA-q8mj-m7cp-5q26 sur qs@6.13.0. MCA refuse cette PR sur demo-app et demo-vuln, sans réparation ni promotion, et retient Lodash derrière elle. Ce refus étaye le garde-fou SEC-6 ; il empêche aussi d'utiliser demo-app comme référence saine pour plusieurs scénarios CI/CD. Sur demo-vuln, trois autres corrections ont été promues et la dette est passée de 33 à 28 failles, avec un défaut Sonar conservé et signalé. Aucun contournement de sécurité ni correction de cette référence n'a été appliqué. L’adaptation de recette sur demo-break sain est désormais autorisée et a permis SEC-12 puis la reprise PANNE-2 ; les autres scénarios compatibles restent à jouer.

MCA-242 a supprimé le défaut connu qui pouvait laisser une correction fusionnée sans mise en production ni reprise automatique ; MCA-340 a livré le retrait complet d'un projet. Leurs preuves historiques restent distinctes de la campagne du jour.

MCA GitOps gouverne les composants et règles de deux plateformes sur un même Mac. Les lectures et refus réseau entre les deux Mac sont maintenant prouvés après activation de Réseau local sur le Studio. Il reste deux écarts de nature différente : prouver la propagation et les changements de master entre deux Mac physiques (MCA-350, identités des plateformes actuellement identiques), et fournir la mise à jour d'une plateforme MCA en service sans réinstallation, en conservant les choix de son administrateur (MCA-348). Le second est le principal écart fonctionnel avec le produit final décrit par R12.

La reconstruction du banc demandée le 13 novembre est un outil de développement. Elle ne prouve pas la mise à jour du produit en service et ne clôt donc pas MCA-348.

## Ce qui a changé depuis le bilan du 12 novembre

| Sujet | État vérifié dans le dépôt |
|---|---|
| MCA-242, robustesse du contrôleur | Intégré et archivé. Preuve du 13 novembre sur FastBookPro : deux essais de promotion refusés, puis reprise automatique au digest testé, production prête, protections et Pause restaurées ; `--verify` final 0, 29 contrôles réussis, oMLX joué. |
| MCA-340, retrait des projets | Intégré et archivé. Preuves du 12 novembre sur FastBookPro : retrait GO, copies du code retirées sans toucher au nom voisin, remise à zéro de la recette répétée, historiques vierges vérifiés. |
| MCA-350 et travaux associés | Les lots logiciels et MCA-370/371/372 sont dans main depuis la fusion `b89a0d0`. MCA-350 reste ouvert pour les preuves physiques. L'ancien constat de 32 commits hors main est périmé. |
| MCA-371 | Dans past sur main ; l'incohérence de classement du précédent bilan est résolue. |
| Copie distante du travail | Au début du bilan, main local et origin/main sur ForgejoStudio valent `4790914`. Le risque décrit précédemment d'un travail récent présent seulement sur FastBookPro et banc-local ne décrit plus ce clone. |
| Banc du jour | MacStudio1, distinct des bancs des dernières preuves. Trois anciens clusters arrêtés ont été supprimés sur l'ordre de l'utilisateur ; seul le banc nécessaire est reconstruit. |
| Lien physique disponible | MacStudio1 possède 10.0.0.2 ; `10.0.0.1:30080` répond HTTP 200, Forgejo 16.0.2, dépôt d'infra au commit `6f059f7`. L'ancien constat d'injoignabilité est périmé ; cette lecture ne prouve ni la santé distante ni la propagation entre les deux Mac. |

## MCA MCS : objectifs et reste à faire

But : détecter les mises à jour de sécurité, tester leur candidat, réparer les régressions par l'IA locale, puis déployer automatiquement l'image effectivement testée ; demander une intervention humaine lorsque la chaîne ne sait pas conclure.

| Objectif | Ce qui existe et ce qui est prouvé | Ce qui reste |
|---|---|---|
| Mise à jour de dépendance jusqu'en production | Quick Start réel réussi sur MacStudio1 le 13 novembre : PR sécurité nº 2, réparation, revalidation, promotion par digest, puis PR mineure nº 5 et maintenance nº 3 fusionnées ; remise en état et contrôle final 0. | Campagne au-delà du Quick Start à terminer ; cette réussite ne vaut pas tous les scénarios. |
| Réparer automatiquement une régression | MacStudio1 : réparation dès la première tentative, commit `fc69c74` limité à lib.js, pipeline nº 7 réussi, production prête et dette zéro ; 4 min 50 s depuis l'enregistrement du projet. Sur demo-vuln : trois corrections promues après deux, une et une tentatives IA. | Contre-preuves humaines et autres pannes encore incomplètes ; le résultat dépend aussi du modèle local. |
| Garder les contrôles déterministes | Tests unitaires obligatoires, diff contrôlé, pas de neutralisation des tests ni de dépendance ajoutée par l'IA, pipeline signé, fusion réservée au contrôleur, workers isolés. | MCA-22 : rejet en réel d'un correctif d'IA qui neutralise les tests ; maintien hors production d'une mise à jour de sécurité aux tests toujours cassés. |
| Mettre en production malgré une panne GitOps temporaire | MCA-242 : état durable, essais répétés sans plafond après la fusion, décalage signalé ; preuve réelle acquise le 13 novembre. | Rejouer en non-régression ; ce chantier n'est plus à implémenter. |
| Revenir à une version qui démarre | Retour arrière automatique si le démarrage échoue ; le projet est arrêté et le décalage avec main reste signalé. Preuves CD historiques et tests de robustesse. | Nouvelle campagne réelle. Une reprise après retour arrière reste un geste de l'administrateur ; elle est distincte de la reprise automatique d'une écriture GitOps échouée. |
| Surveiller les failles après fusion | Scan périodique des dépendances npm de main, conservation de la dette en cas de panne OSV, priorité des PR de sécurité, relance de maintenance du lockfile pour les failles indirectes. | MCA-22 : preuve réelle de l'alerte après 24 heures. Le scan ne mesure pas directement l'image servie. |
| Informer quand un humain doit agir | Commentaires et étiquettes de PR, issue de dette, rappels, console et `--verify`. Alerte de panne Renovate et disparition après rétablissement observées le 13 novembre ; escalade explicite de la PR Express. | MCA-99 si une notification adressée à l'équipe est attendue : aucun courriel, messagerie ou webhook externe aujourd'hui. |
| Retirer un projet | `--remove-project`, vérification GO/NO-GO, retrait des traces opérationnelles et des copies de code ; MCA-340 et oubli des exceptions MCA-242. Retrait demo-vuln GO le 13 novembre, demo-app inchangé et --verify final 0. | Aucune implémentation restante dans ces deux tickets. |

### Qualification manquante, sans nouvelle fonctionnalité

MCA-22 porte trois preuves, encore non acquises en réel dans le suivi : neutralisation de tests refusée ; mise à jour de sécurité dont les tests restent cassés non déployée ; alerte de correctif en retard. Des tests avec doubles existent, mais ne remplacent pas ces preuves.

Le registre MCA-121 conserve la campagne des 14 et 15 octobre. SEC-5 y est explicitement non joué. Le plan de recette de l'agent réclame déjà le rejeu de CI-8, SEC-1/3/4/6/11, PANNE-2 et des nouveaux INST-8/SEC-12 après les évolutions ultérieures. Les Quick Start réussis et la preuve ciblée MCA-242 sont utiles, sans valoir passage de tous ces scénarios.

MCA-10 garde la recette par l'utilisateur : première PR selon les manuels, reprise après redémarrage du Mac, campagne raison d'être et gestes de console. Un passage par l'agent prépare cette recette ; il ne coche pas les cases qui demandent le passage de l'utilisateur.

### Limites de la promesse

- Le scan récurrent interroge les paquets npm de main. Il ne couvre ni tous les langages ni les failles de l'image de conteneur effectivement servie. Après un retour arrière ou pendant une promotion en attente, une dette nulle sur main ne signifie pas une production sans faille ; MCA-242 rend le décalage visible.
- Le seuil des 24 heures utilise l'âge de première observation de la faille par MCA, avec un correctif disponible au moment du constat (`scan_production`, `overdue_fixable`). Il ne mesure pas séparément la date de publication du correctif. Cette précision doit faire partie de la preuve MCA-22.
- L'ordre « sécurité d'abord » entre PR est livré ; le tri par gravité et les délais associés restent MCA-98.
- Les failles indirectes ont déjà un mécanisme de maintenance du lockfile. MCA-235 propose une PR plus ciblée ; son absence n'est pas l'absence totale de traitement des dépendances indirectes.
- Les tests d'interface (MCA-62), le secours par une IA externe (MCA-123), les extensions étudiées dans MCA-160/368/369 ne font pas partie de la phase 1 décidée. Ils ne doivent pas être ajoutés artificiellement aux conditions de clôture de cette preuve de concept.

## MCA GitOps : objectifs et reste à faire

But : un administrateur change les règles et les composants de la chaîne par PR dans le dépôt d'infra du master ; les plateformes appliquent cette source commune par Argo CD. Ce mécanisme ne réplique pas les applications métier, les données, les PR ni les issues entre forges.

| Objectif | Ce qui existe et ce qui est prouvé | Ce qui reste |
|---|---|---|
| Administrer par un dépôt d'infra | Création unique à l'installation ; modifications par PR contrôlées ; poussée directe interdite ; Argo CD applique. | MCA-353 : recette où l'administrateur change lui-même une règle métier visible, par exemple la porte Sonar. |
| Gouverner deux plateformes | G1 à G6 réussis sur MacStudio1 le 13 novembre : trois propagations, refus d'une règle cassée et du push direct, changement de master dans les deux sens, retour au master initial et peer en Pause ; code 0. | Cette preuve actuelle sur un Mac ne remplace pas MCA-350 ni MCA-348. |
| Fonctionner entre deux Mac | Table des plateformes, port publié, entrée dédiée en lecture seule, suivi et contrôles du réseau local ; code intégré. | MCA-350 lot 9 : deux Mac physiques, règle propagée et changement de master dans les deux sens, `--verify` 0 sur les deux bancs. |
| Mettre à jour MCA déjà installé | Les références d'images et manifestes sont déclaratifs, mais la livraison des images construites localement et l'évolution de l'amorçage restent des opérations de développement. | MCA-348 : choisir puis livrer une procédure de mise à jour sans réinstallation, conserver une personnalisation administrateur, prouver sur deux plateformes et fournir le contrôle GO/NO-GO. |
| Partager les projets et travailler hors réseau local | Hors V1. | MCA-311 : une maison par projet, miroir, puis WireGuard ; décisions et travail supplémentaires. |

Argo CD applique déjà l'isolation réseau, les droits, les niveaux de sécurité, le contrôleur et ses réglages, le contrat des projets, Renovate, Woodpecker, SonarQube et l'entrée réseau local. L'amorçage (comptes, jetons, protections, webhooks) et la distribution des images construites localement ne sont pas entièrement pris en charge par cette source GitOps.

Limites décidées : changer de master ne copie pas les règles fusionnées d'une forge à l'autre ; l'administrateur doit préparer le dépôt du nouveau master. Entre deux Mac, la console distante rapporte la joignabilité et le commit, pas la santé complète de l'autre Argo CD. Un nouveau projet exige encore `--add-project` sur chaque plateforme après la PR du contrat. Les valeurs de laboratoire et le HTTP local sont acceptés pour la preuve de concept ; aucun durcissement supplémentaire n'est inclus dans ce bilan.

## Ordre de travail suggéré

1. À la reprise, poursuivre les scénarios encore applicables sur le banc conservé, notamment les variantes CI/CD restantes et les contre-preuves humaines. SEC-12 et la reprise opérationnelle PANNE-2 sont acquis ; le sous-critère OSV >12 h reste ouvert. Conserver les succès acquis. Les deux assertions sont corrigées sur la branche dédiée ; utiliser une référence de recette saine pour les scénarios bloqués par demo-app, sans contournement de sécurité.
2. Fermer les trois manques de preuve MCS d'MCA-22, puis préparer le passage utilisateur d'MCA-10.
3. Achever la preuve physique MCA-350 ; les anciennes étapes de fusion ne sont plus à refaire.
4. Pour atteindre le produit final, traiter MCA-348 : une nouvelle version de MCA doit arriver sans effacer l'historique ni les choix de l'administrateur. C'est le travail fonctionnel le plus directement lié à l'objectif GitOps restant.
5. Élargir ensuite le périmètre seulement sur décision : notification externe, autres écosystèmes et scan de l'image servie, règle métier administrée manuellement, partage des projets. Les finitions générales de console et d'outillage sont secondaires pour les deux objectifs, sauf lorsqu'elles empêchent une preuve.

Cet ordre est une recommandation issue du bilan, pas une autorisation d'implémentation.

## Preuves et limites du bilan du jour

| Vérification rejouée le 13 novembre | Résultat observé |
|---|---|
| `bin/check_all.sh` complet | Code 1 ; 1502 tests Python parcourus, deux assertions en échec dans la même méthode de confirmation, une erreur YAML liée au moteur arrêté, un saut de signature faute de dépendance sur l'hôte. Les 23 groupes shell et statiques ainsi que la syntaxe Bash réussissent. |
| Rejeu YAML après démarrage du moteur | 12 tests hôte réussis, dont le relais de 9 cas YAML internes réels ; code courant monté en lecture seule dans une image locale, sans réseau, PyYAML 6.0.1, aucun saut. |
| Rejeu des confirmations | Deux assertions initialement reproduites : lecture GET LAN issue du vrai ifconfig. Correctif f09fbaf sur branche poussée, 13 tests verts puis garde-fou renforcé vérifié ; main reste inchangé. Aucun effet destructif établi. |
| Signature Ed25519 | Test complémentaire réussi dans l'image locale qui contient cryptography, code courant, sans réseau. |
| Tests d'écran | 316 tests réussis en 298,667 s, code 0, avec `.local/venv-console/bin/python` et Textual 8.2.8. Commandes remplacées par des doubles ; aucun service réel ni passage utilisateur prouvé par cette suite. |
| Intégrité et fraîcheur du nouveau cache | Script de préparation terminé avec code 0 ; 21 images, sommes et sources vérifiées ; contrôleur `src-7742c732f6b72f1b`, réparation `src-eedbe144917c214b`. |
| Nouveau cluster et installation | Échec initial du Day-0 conservé dans le fil. Après mise à jour de /etc/hosts par l'utilisateur, reprise normale terminée avec code 0, sur le même cluster, sans destruction. Dépôt d'infra créé depuis MCA `973b8c9`, code inchangé depuis `4790914`. Forgejo, Argo CD, Woodpecker, SonarQube, contrôleur et Renovate installés. À la pause : deux nœuds Ready, pods Running ou Completed, huit applications Synced/Healthy, plateforme EN PAUSE. |
| Contrôles réels inclus dans le Day-0 repris | oMLX : modèles présents, appel minimal et appel d'outil réussis depuis un worker ; registre : push et pull sur les deux nœuds ; isolation réseau du worker et absence de jeton Kubernetes monté : réussis. Ces preuves ne valent pas le `--verify` complet. |
| Finalisation Woodpecker | Réussie après le geste utilisateur : code 0, dépôts et webhooks activés, pipeline de référence demo-app nº 1 avec détection attendue des vulnérabilités, essai à blanc Renovate réussi en 42 s. Aucun contenu du fichier de jeton lu par l'agent. Journal `finalize.6p4flr`. |
| Santé à la reprise depuis `9d55683` | MacStudio1, seul mca-cluster, 2/2 running, deux nœuds Ready, huit applications Synced/Healthy, Forgejo HTTP 200, 341 Gio libres. Plateforme en Pause, aucune panne simulée, tempo rapide inactif. Code inchangé depuis `4790914`. Journal `resume-health.BAoG0L`. |
| `--verify` initial après finalisation | Code 0, 25 contrôles réussis, aucun échec ; registre, isolation, oMLX et gouvernance prouvés. Quatre points d'amorçage conservés, ainsi que les avertissements sur la dette demo-app et son premier scan. Aucune promotion encore effectuée. Journal `verify-initial.YSKH4q`. |
| Quick Start MCS | OK, code 0, 16 min 25 s du lancement à la fin du nettoyage et du contrôle final (27 contrôles, aucun échec). Réparation IA, promotions, dette zéro, reprise de maintenance et retour au calme prouvés ; `results.md` détaille PR, pipelines, commits et digests. |
| Quick Start GitOps | OK, code 0, 15 min 23 s avec création du peer. G1–G6 réussis, gitops finish 0, gouvernance GO sur bae1276 et peer en Pause ; détails dans `results.md`. |
| Campagne complémentaire | CI-6/7 et SEC-3/6/9 acquis ; SEC-1/4/11 partiels. SEC-12 réussi pendant la reprise. PANNE-2 initialement interrompu, puis relances/escalade/reprise jusqu'en production prouvées sur demo-break sain ; âge >12 h non joué. CD-1 acquis en variante saine, CD-2 partiel. Détails et nettoyage dans results.md. |
| Remise en état à la première pause | Retrait ciblé demo-vuln GO, compte et branches de recette retirés, contrat local restauré, aucune panne, tempo normal, Pause. INST-7 et SEC-9 terminés avec --verify final 0 : 27 contrôles réussis, gouvernance À JOUR sur bae1276. Avertissements de dette, de scan pendant la panne et de base gardée conservés. Journaux pause-cleanup.uAPVU3 et pause-verify.I2mWLM. |
| Remise en état à la deuxième pause | demo-break retiré GO, dev1 supprimé, contrat et lockfile restaurés, aucune panne ni préproduction, tempo normal, Pause. --verify code 0, 27 contrôles réussis, gouvernance À JOUR sur bae1276 ; peer ready. demo-app inchangé, dernier scan à 12 h 37, Renovate réussi à 12 h 37 min 43 s. Journaux pause2-cleanup.DsvBoM, pause2-final-verify.1crEPF et pause2-final-state.6d6uPu. |

L'inventaire de reprise distingue les 37 scénarios réels (8 INST, 8 CI, 5 CD, 12 SEC, 4 PANNE) des six étapes G1–G6 de la recette GitOps. INST-1 complet, INST-4, INST-5 et INST-6 sont réservés à l'utilisateur dans le plan ; la reconstruction déjà autorisée ne justifie pas de recommencer leur partie destructive. SEC-5 reste non joué, une adaptation déterministe est seulement étudiée ci-dessous ; SEC-6 a trouvé un cas réel ; SEC-8 entier exige aussi la preuve du seuil supérieur à 24 heures, que deux scans accélérés ne remplacent pas. Aucun de ces scénarios n'est déclaré réussi par les tests unitaires ou Textual. Les cases de passage utilisateur d'MCA-10 restent inchangées.

Sources relues : vision, cahier des charges, règles de gestion, architecture générale et GitOps, guide de gouvernance, stratégie et plans de recette, fiches ouvertes liées aux objectifs, fils d'MCA-10/350/242/340/365, registre de résultats MCA-121 et fonctions du contrôleur relatives au scan, aux reprises et aux promotions. Les titres des autres chantiers ouverts ont été inventoriés.

Le fil d'MCA-10 contient les commandes, le banc, les résultats et les opérations du 13 novembre. Les journaux durables de la reprise sont `.local/state/bilan-20261113/console-ui.kWXN55`, `day0-resume.rQBtyR` et `pause-state.E5qZoT` dans le même dossier. Aucun test non exécuté n'est annoncé réussi ; aucune preuve des autres Mac n'est attribuée à MacStudio1. Aucun nouveau ticket créé ; deux correctifs autorisés sont poussés sur leur branche, sans fusion du dépôt source MCA.

## Suite de la campagne et adaptations

SEC-12 prouve hors tempo rapide les deux promotions successives, la dette nulle et la priorité d'une PR humaine dès son premier pipeline. PANNE-2 prouve maintenant la panne, ses deux relances et son escalade, l'absence de réparation/validation erronée, la base gardée et le retour jusqu'à une production prête au digest testé. Le sous-critère d'une base âgée de plus de 12 h reste non éprouvé. La campagne entière n'est pas validée.

Adaptations autorisées ; état des passages :

| Suite | Adaptation de recette sur demo-break sain |
|---|---|
| CI-1, CD-1/2 | CI-1 réussi en variante saine, PR nº 7 actuelle ; digest, HTTP et auteur GitOps prouvés. CD-2 : disparition automatique isolée prouvée, --verify final restant. |
| CI-8 | Réussi : deux branches issues du même main, 46 s entre ouvertures (30 s d’attente), remise à jour automatique, deux promotions et textes finaux. 119 observations échantillonnées, au plus une préproduction Active. |
| CI-2, PANNE-1 | Variante trim : CI-2 réussi, PR nº 10 réparée en un essai, diff limité à lib.js et promotion prête. PANNE-1 reste non joué. |
| CI-3, CI-5 | CI-3 réussi : deux essais, le second refusé par la politique, 609 s sans nouveau Job, simple correction humaine de .dockerignore puis validation/promotion automatique. CI-5 réussi : injection title === NaN, deux signalements S2688/S3403 sur cette version Sonar, correction limitée à lib.js et promotion ; projet Sonar retiré automatiquement. |
| CD-3/4/5 | Le kit accepte fault prod on demo-break ; --resume-project demo-break pour la reprise. CD-4 seulement avec une production 1/1 saine ; CD-5 exige un redémarrage réellement pendant la promotion. |
| PANNE-3 | Volet humain sur demo-break sain ; volet sécurité sur vraie PR Renovate de demo-vuln préparé avant la coupure Sonar. Une PR humaine simplement étiquetée security ne bénéficie pas du mode dégradé. |
| CI-4, SEC-7, SEC-1 | Ajouter minimist 1.2.0 dans une PR ; confirmer les identifiants actuels avant exception temporaire, uniquement dans demo-break. Employer MCA_CONTRAT_LOCAL=1 avec --reconcile-projects, à la pose et au retrait. Les exceptions ne suspendent pas Renovate : une retenue existante du kit permet d'isoler promotion sous exception, retrait, scan puis passage Renovate chronométré ; la libérer ensuite. Aucune exception qs ni changement de demo-app. |
| INST-8 | Hors tempo rapide ; PR en Pause puis Production, ensuite arrêt/démarrage ; un changement d'adresse peut exiger le geste /etc/hosts de l'utilisateur. Ne pas utiliser quit/reset global pour terminer. |

L'image Node 20.12.2-bookworm-slim est déjà présente sur le Mac. Les futures commandes npm peuvent se limiter au clone temporaire monté dans ce conteneur, avec --package-lock-only --ignore-scripts : aucune installation de Node/npm sur l'hôte nécessaire.

SEC-5 : une fixture seulement étudiée peut ajouter dans test.js une assertion de version marked=3.0.8 avant tout chargement du code modifiable par l'IA ; baseline verte puis vraie correction Renovate vers 4 rendant ce test protégé impossible. À jouer sur une nouvelle vie de la fixture, après conservation des preuves de la campagne saine. L'impossibilité d'un correctif admissible est déterministe ; une escalade anticipée reste possible et ne prouve pas le critère exact de trois essais. Aucun fichier ni scénario SEC-5 modifié ou exécuté.

SEC-8 : le tempo accélère scans et rappels, jamais le seuil réel de 24 h. Ne pas falsifier l'horloge ou les dates pour annoncer ce critère acquis. Les observations longues restent ouvertes.

Réseau physique : SSH via macbookpro, lectures HTTP/Git et quinze refus prouvés dans les deux sens entre les hôtes après activation utilisateur de Réseau local. Depuis les VM et lecteurs Argo, TCP expire : capture sur en14 montrant la source privée 192.168.64.5 non traduite vers 10.0.0.1:30080, alors que le MacBook possède la même adresse interne. Diagnostic et éventuel essai temporaire limité au Studio à décider ; aucune mutation du MacBook, réservé à MCA-242 par l’autre agent. Les noms de plateformes restent identiques. Le correctif LAN rend le diagnostic honnête ; il ne résout pas le prérequis d'identité et ne prouve aucune synchronisation entre les deux Mac. MCA-348, mise à jour du produit en service sans réinstallation, reste un écart fonctionnel distinct.

Expérience réseau temporaire approuvée et retirée : HTTP VM et Git Argo Studio vers MacBook réussissent sous SNAT ciblé à 13 h 41 min 26 s. Cause du blocage confirmée sur ce trajet : absence de traduction de la source privée sur Ethernet. Aucune solution permanente appliquée ; sens inverse et propagation physique restent non prouvés. Résultats détaillés dans results.md, décision dans design.md.

SEC-4 complété par la contre-preuve humaine sur demo-break sain : PR nº 13 refusée après qualité rouge et essai IA hors politique ; aucune promotion dégradée humaine. La promotion dégradée Renovate reste celle déjà acquise sur demo-vuln. CI-4 → SEC-7 → SEC-1 engagé avec la PR nº 14 minimist 1.2.0 ; exception éventuelle strictement temporaire, identifiants issus de la porte réelle, jamais qs.

CI-4 réussi ; SEC-7 en cours, deux GHSA minimist explicitement listés dans results.md, reconciliation 0 et reprise validée. PANNE-2 âge : base actuelle encore <12 h, aucune ancienne copie identifiée ni procédure existante de sélection historique ; aucune falsification. Le témoin compare des heures tronquées et retarde l’alerte jusqu’à 13 h, contrairement au journal de rafraîchissement qui compare les secondes. Correction ciblée de cohérence à préparer, preuve réelle de vieillissement toujours distincte.
