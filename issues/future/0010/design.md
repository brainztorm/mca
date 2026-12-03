# Essai temporaire du retour réseau des VM du Studio

Ce document cadre une expérience limitée au lien Ethernet, sans modifier le banc du MacBook où un autre agent travaille sur MCA-242.

## Situation actuelle

Les hôtes communiquent par le câble : MacBook 10.0.0.1, Studio 10.0.0.2 sur en14. Quatre lectures HTTP, quinze refus et Git réussissent dans chaque sens après activation de Réseau local par l’utilisateur. Les VM et lecteurs Argo ne joignent pas le port distant. La capture utilisateur du 13 novembre à 13 h 24 montre huit SYN de 192.168.64.5 vers 10.0.0.1:30080, sans réponse ; cette adresse privée appartient aussi au nœud du MacBook. Le trafic sort sans traduction sur le câble. Les journaux sont décrits dans results.md.

L’utilisateur a relevé PF Enabled et un appel racine nat-anchor com.apple/*. La dernière commande de liste des ancres a échoué à cause d’un espace dans -v ; l’expérience contrôle donc elle-même que son ancre dédiée est vide avant de la charger. Aucun changement PF effectué à ce stade.

## Question 5 et décision réservée

Autoriser une expérience de traduction d’adresse temporaire sur le Studio, ciblée sur la seule VM observée et le seul port GitOps du MacBook. C’est une modification privilégiée du réseau du Mac, hors des corrections du dépôt ; AGENTS.md réserve sudo à l’utilisateur. L’agent prépare et vérifie la commande, l’utilisateur décide de son lancement.

## Options et effets

1. Essai limité recommandé : pendant 90 secondes, les connexions TCP de 192.168.64.5 vers 10.0.0.1:30080 sortent avec la source 10.0.0.2. Pour les développeurs, aucun changement de PR ou de pipeline ; pour l’administrateur, une commande sudo sur le Studio et une remise en état automatique ; pour les applications, aucun déploiement ou changement de service. Le Wi-Fi et les autres destinations sont exclus. Effort : quelques minutes pour lancer et relever les preuves. La règle est retirée automatiquement après sortie normale, Ctrl-C, TERM ou HUP ; un arrêt brutal exige la commande de retrait affichée avant la charge ; les états TCP des sondes fermées expirent normalement, sans purge globale. La réussite confirmerait une solution temporaire pour ce seul sens, pas une fonctionnalité du produit ni la propagation GitOps.
2. Reporter l’essai : aucun changement privilégié ; développeurs et applications inchangés, aucun geste administrateur. Les lectures entre hôtes restent acquises, mais les lectures depuis les VM et la propagation entre Mac restent bloquées. Reprise possible ultérieurement sans perte de preuve.

## Sans décision

Aucune règle n’est chargée. La recette MCS du Studio continue. Les scénarios du MacBook et MCA-242 restent à l’autre agent.

## Recommandation et commande préparée

L’option 1 permet de vérifier l’hypothèse directement sans modifier les clusters, les routes, le Wi-Fi ou le MacBook. L’ancre dédiée doit rester séparée des règles système ; aucun rechargement racine, activation de PF ni purge des états n’est prévu. Apple décrit PF comme un outil d’administration et un détail système, pas une API produit : https://developer.apple.com/documentation/technotes/tn3165-packet-filter-is-not-api . L’expérience ne devient donc pas une installation permanente.

Détails techniques pour l’agent : `.local/state/bilan-20261113/studio-lan-nat.pf`, règle source 192.168.64.5/32, destination TCP 10.0.0.1:30080, interface en14, traduction 10.0.0.2. Syntaxe vérifiée avec pfctl -n. Le lanceur `.local/state/bilan-20261113/studio-lan-nat-test.sh` vérifie machine, PF déjà actif, appel de l’ancre et absence de règles dans son ancre ; charge uniquement son NAT, attend 90 secondes puis retire et relit cette seule ancre. En cas d’arrêt brutal : `sudo /sbin/pfctl -a com.apple/mca10-lan-20261113 -F nat`. L’utilisateur lance `sudo /bin/sh /Users/fire/code/projects/arm/mca/.local/state/bilan-20261113/studio-lan-nat-test.sh`.

## Travail bloqué et travail indépendant

L’expérience attend la décision et le geste utilisateur. La recette MCS et son nettoyage avancent indépendamment. Même si l’expérience réussit, les identités identiques des plateformes principales et la disponibilité du MacBook resteront des préconditions à une future propagation physique ; aucune bascule de source ou mutation du MacBook n’est comprise dans cette décision.

## Décision et résultat du 13 novembre

L’utilisateur choisit « Lancer l’essai temporaire (recommandé) » et exécute le lanceur. Lecture HTTP depuis la VM et Git depuis Argo réussies à 13 h 41 min 26 s ; retrait automatique confirmé par sa sortie nat cleared et PF restant Enabled. Aucun changement permanent ; détails et limites dans results.md.

## Question 6 : push concurrent du suivi

Situation : main local contient e377b1d, preuves CI-3 et essai réseau. Le push est refusé, car origin/main a reçu 3903c3c, recherche MCA-348 sur deux fichiers distincts. Aucun chevauchement de fichiers. L’historique publié est intact, le contrat temporaire de recette reste hors commit.

Décision : permettre de rejouer uniquement les commits locaux de suivi encore non publiés après le main distant (rebase), sans fusion, push forcé ni réécriture d’un commit publié. AGENTS.md interdit toute réécriture sans demande explicite ; l’accord général de recette ne tranche pas cette opération Git. Le présent document et son fil forment un second commit local à reprendre.

Option 6.1 recommandée : conserver une copie du contrat temporaire, remettre seulement ce fichier à sa version suivie le temps du rebase, rejouer les deux commits de suivi après origin/main, restaurer exactement le contrat puis pousser normalement. Développeurs : les deux suivis restent présents sur main, aucun code changé ; administrateur : aucun geste ni changement de plateforme ; applications : aucun redéploiement. Effort de quelques minutes, opération locale annulable avant push. Si un conflit inattendu apparaît, ne rien écraser et arrêter l’opération.

Option 6.2 : reporter. Développeurs : les preuves restent seulement dans le clone local ; administrateur et applications inchangés. Aucun coût immédiat, mais la consigne de tout pousser avant retour ne peut pas être satisfaite. Aucun commit publié n’est touché.

Sans décision : aucun rebase ni fusion ; la recette du Studio continue et les preuves restent locales. Recommandation 6.1, car les deux travaux sont disjoints et aucun historique publié ne serait modifié. Publication du suivi bloquée ; scénarios et observations indépendants. Le document est commité localement ; son push est précisément empêché par la divergence décrite.

Décision 6 : l’utilisateur répond « Autoriser ce rebase local (recommandé) ». Rebase limité aux deux commits non publiés effectué sans conflit ; nouveaux commits 47e6321 et 553c7d5, push normal réussi après 3903c3c. Contrat de recette restauré octet pour octet, SHA256 b42cd5da9a2b28d90d3790ca48bb00da456c4fbf38b14bfbe74374684f577767.
