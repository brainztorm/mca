# Recette rapide MCA MCS + interface

Cette spécification décrit ce que la console doit permettre de vérifier sur une seule PR de sécurité, de l'alerte de Renovate à la mise en production de l'application réparée.

## Parcours depuis la page Tests

Le présentateur choisit **Recette rapide MCA MCS + interface**. Il retrouve les deux modes de MCS. En pas à pas, il peut s'arrêter sur l'échec unitaire, sur le doublon trouvé par la chaîne et sur le résultat de chaque réparation. En continu, la console conduit la même démonstration et donne les liens de preuve sans intervention. La commande est `bin/console_mca.sh recette quick-start-mcs-ui --fil`.

| Moment | Ce que le présentateur voit | Ce qui fait preuve |
|---|---|---|
| Avant la mise à jour | La dépendance est vulnérable. Un clic sur « Ajouter » crée une seule tâche. | Révision de départ, tests unitaires verts, une ligne portant le titre témoin après le clic et après rechargement. |
| Alerte et PR | Renovate propose la version de sécurité. Sur sa PR, la CI échoue sur les tests unitaires, comme dans MCS. | Lien de la PR, versions avant et après, pipeline rouge sur les tests de non-régression. La mise à jour est celle de `marked`, de 3.0.8 à 4.0.10. |
| Première réparation | L'IA locale adapte le code à la nouvelle version. Sa correction est publiée sur la PR. | Premier commit de l'IA et son commentaire ; les tests unitaires repassent. |
| Défaut d'interface | Après le premier correctif, la console signale l'échec du contrôle d'interface et donne le pipeline. Le rapport nomme le test qui a échoué et montre ce que le clic a produit. | Sur le même commit aux tests unitaires verts, l'assertion de Playwright constate deux lignes pour un clic en préproduction. Le rejeu Chromium mesure deux envois réussis et deux lignes avant et après rechargement. |
| Deuxième réparation | Sur la même PR, l'IA corrige la cause du doublon. Sa correction est publiée. | Deuxième commit de l'IA et son commentaire ; le contrôle d'interface et les tests unitaires passent ensemble. |
| Livraison MCS | La CI revérifie le candidat, la préproduction répond, la PR est fusionnée et GitOps livre l'image validée. | Résultats OSV et CI, PR fusionnée, digest identique en préproduction et en production, démarrage en production vérifié. |
| Preuve dans le navigateur | Dans une fenêtre dédiée, l'IA locale rejoue le même clic sur chaque état de la PR et sur sa base. La console publie le résultat dans Forgejo. | Une issue du projet : pour chaque commit, tests unitaires, nombre d'envois et de lignes, constat de l'IA et capture jointe. |

Les deux réparations sont deux commits distincts de l'IA sur la même PR, chacun jugé par un pipeline complet (décision 1.1). Les trois tentatives de réparation prévues par la plateforme sont communes aux deux réparations. La console montre ensuite la faille soldée, les rapports et « Quitter le test », comme dans MCS.

## Preuves et verdict

La console relie la PR, les révisions testées, les résultats Woodpecker et la livraison GitOps. L'issue de preuve du Forgejo de la plateforme rassemble les assertions, les constats de l'IA et les captures jointes de chaque état, rattachés à cette exécution. La console vérifie que ces éléments se relisent depuis Forgejo avant d'annoncer la réussite.

Le présentateur peut distinguer un doublon d'un aperçu manquant. Ces deux défauts peuvent faire échouer l'étape `playwright-fixed`. Le rapport cite le nom du test, l'assertion, sa valeur attendue et sa valeur observée, à côté du comptage indépendant dans Chromium. Le nom des fichiers réellement touchés accompagne chaque commit. Les deux correctifs se reconnaissent à leur auteur, à leur ordre et à leur effet mesuré.

La preuve se construit automatiquement pendant la recette, pendant que les paquets CI, l'issue et ses captures existent encore. Le rapport donne les deux digests complets, celui de l'image vérifiée en préproduction et celui de l'image observée en production avec un pod prêt. Si une pièce manque ou si les observations divergent, l'issue et le journal de session indiquent lesquelles, avec leur provenance. La console rend alors `NON CONCLUANT` et exécute la sortie habituelle. L'issue Forgejo reste le lieu de publication des captures.

Les deux réparations portent sur le code applicatif. Les assertions, les données témoins, les contrôles de sécurité et le niveau d'exigence de la chaîne gardent leur rôle. Des tests unitaires encore rouges empêchent la livraison selon R2. Si l'IA ne répare pas l'interface dans les tentatives restantes, la PR est confiée à un humain et la console rend un verdict non concluant. Si la première correction répare déjà tout, la livraison réussit mais la double réparation n'est pas démontrée : la console le dit. Une capture manquante donne une preuve incomplète même si le site répond.

## Préparation, sortie et recettes existantes

Le nouveau parcours a son propre projet de démonstration, `demo-mcs-ui`. Il se prépare et se quitte exactement comme MCA MCS (décision 2.1) : même remise à zéro au début, même « Quitter le test » à la fin, donc les mêmes effets sur les traces des tests précédents. Les entrées MCA MCS, MCA GitOps et interface de la console, leurs projets (`demo-break`, `demo-app`, `demo-ui`) et leurs contrats ne changent pas. Le réglage qui publie la correction des tests unitaires avant le contrôle d'interface n'est posé que sur le contrat de `demo-mcs-ui`.

La réalisation s'appuie sur les composants livrés par MCA-62. Ses PR et son banc sur MacStudio1 restent réservés à MCA-62.

## Comment montrer l'origine du doublon

Le défaut naît pendant le traitement de la faille. Le formulaire enregistre la tâche, reçoit la confirmation, puis demande au serveur un aperçu du titre ; si quoi que ce soit échoue, il se rabat sur l'envoi classique. Avec la nouvelle version de la dépendance, l'aperçu échoue après un enregistrement réussi, et le repli envoie le formulaire une seconde fois. Les tests unitaires ne couvrent pas ce chemin.

Le même geste est observé sur la version de départ, sur le commit de Renovate seul, après la première correction, puis après la seconde, avec un titre neuf de même format à chaque état. Chaque état est un commit réel de Forgejo, rejoué localement par la console dans la fenêtre dédiée. Si le commit de Renovate donne déjà deux lignes après rechargement, le rapport situe la première apparition du doublon sur ce commit. La réparation d'interface exige une observation supplémentaire du doublon après le retour au vert des tests unitaires.

La preuve attendue sur la même PR est un clic donnant successivement **une tâche au départ, deux avec les tests unitaires redevenus verts, puis une après la réparation d'interface**. Un doublon préexistant, un correctif préenregistré, un test assoupli ou une bascule indépendante invalident cette démonstration.

**Références pour la réalisation.** `plan.md` et `supervision.md`. Quick Start MCA MCS et fiche `demo-break` dans `docs/testing/acceptance/user-acceptance-plan.md`. Politique de promotion et de preuve dans `docs/manuals/administrator/business-rules.md`, R1 à R4 et R15.

## Décisions de l'utilisateur du 19/11/2026

La revue `review-fable.md` avait trouvé trois choix pris sans être demandés. L'utilisateur a retenu les trois recommandations (« ok pour tes recemmenfadatikons », cité au fil) : 1.1, 2.1 et 3.1. Ces décisions ne sont pas un accord d'exécution.

### 1. Comment les deux réparations de l'IA apparaissent-elles sur la PR de sécurité ? — Décidé : 1.1

**De quoi parle-t-on.** Pendant la démonstration, on regarde la PR de sécurité dans Forgejo et ses pipelines dans Woodpecker. L'IA doit d'abord faire repasser les tests unitaires, puis réparer le formulaire qui crée deux tâches pour un clic.

**Quel problème, et quand.** Pour une application qui a des tests d'interface, la plateforme ne publie une correction de l'IA que si les tests unitaires **et** le contrôle d'interface passent tous les deux dans l'atelier de réparation (choix d'MCA-62). Dans cette démonstration, la première correction fait repasser les tests unitaires mais laisse le doublon : elle ne serait jamais publiée, et l'état « tests verts, deux tâches pour un clic » n'existerait nulle part dans Forgejo. Cela n'arrive que lorsqu'une même mise à jour casse à la fois un test unitaire et l'interface.

**Ce qu'on veut.** Voir, dans l'ordre et sans avoir à nous croire, la mise à jour casser les tests, l'IA les réparer, la chaîne découvrir le doublon, l'IA le réparer, puis la mise en production.

| Effet | 1.1 — Deux corrections publiées l'une après l'autre (retenue) | 1.2 — Une seule publication, état intermédiaire rejoué |
|---|---|---|
| Ce que l'on voit | Trois pipelines sur la PR : rouge sur les tests unitaires, rouge sur le navigateur, vert. Deux commits de l'IA. En pas à pas, un arrêt réel entre les deux réparations. | Deux pipelines. Un commit de l'IA. Le doublon est montré en différé, sur une copie reconstituée. |
| Pour les développeurs | Un projet qui choisit ce réglage voit ses corrections unitaires publiées sans attendre le contrôle d'interface ; la chaîne les rejette ensuite si l'interface est cassée. Les autres projets ne changent pas. | Aucun changement. |
| Pour l'administrateur | Un réglage de plus dans le contrat du projet de démonstration. Un pipeline de plus, à mesurer pendant la preuve réelle. | Un mécanisme de plus à exploiter. |
| Pour l'application livrée | Identique : rien ne part en production sans tests unitaires verts, navigateur vert et démarrage vérifié. | Identique. |
| Coût et réversibilité | Petit ; réversible en retirant la clé. | Élevé. |

*Détails techniques pour l'agent.* Le lot B a livré la clé `ui.fixed.local_replay` (`always` par défaut, `ui-steps` sur `demo-mcs-ui`) et sa règle R4 dans `docs/manuals/administrator/business-rules.md` sur la branche du ticket.

### 2. Le nouveau test repart-il d'une plateforme propre, comme le test MCA MCS ? — Décidé : 2.1

**De quoi parle-t-on.** La préparation de la plateforme avant une recette rapide, et son rangement quand on quitte le test.

**Quel problème, et quand.** Le test MCA MCS efface au début et à la fin les traces des tests précédents (règle des historiques vierges). La fiche demandait au contraire que le nouveau test préserve les preuves des autres recettes. Tenir les deux demandait des verrous et une remise en état sélective que rien n'utilise aujourd'hui.

**Ce qu'on veut.** Ajouter sans casser ce qui existe dans la console, sans second mécanisme de préparation.

| Effet | 2.1 — Comme MCA MCS (retenue) | 2.2 — Préparation isolée |
|---|---|---|
| Ce que l'on voit | Les mêmes chapitres de préparation et de sortie que dans MCA MCS. Lancer ce test efface les rapports des tests précédents, comme le fait déjà MCA MCS. | Les rapports des autres tests restent visibles. Un test déjà en cours fait refuser le lancement. |
| Pour l'administrateur | Rien de nouveau à apprendre ni à surveiller. | Une commande de contrôle et un verrou de plus. |
| Coût et réversibilité | Aucun code de préparation à écrire. | Un lot de plus et un écart à la règle des historiques vierges. |

Les développeurs et les applications livrées ne sont pas concernés. La neuvième case de la fiche est corrigée en conséquence.

*Détails techniques pour l'agent.* Actions `remise-a-zero` et `quitter-le-test` de `code/mca/console/scenarios/quick_start.toml`, reprises telles quelles ; R15.

### 3. Sur quelle plateforme jouer la preuve réelle ? — Décidé : 3.1

**De quoi parle-t-on.** Le dernier lot joue le test pour de vrai, de la PR de Renovate à la production, avec la vraie IA locale.

**Quel problème, et quand.** Lors de l'arbitrage, le banc de MacStudio1 était réservé à MCA-62. Sur MacStudio2, la preuve nécessite le cache d'images du SHA testé, avec l'image navigateur. Chaque essai relève l'état initial de l'atelier pour le restituer.

**Ce qu'on veut.** Une preuve réelle sans gêner MCA-62 et sans geste de l'utilisateur.

| Effet | 3.1 — Atelier de macstudio2 (retenue) | 3.2 — Banc d'MCA-62, plus tard | 3.3 — Banc jetable neuf |
|---|---|---|---|
| Ce que l'on voit | Le dossier d'atelier passe sur la branche du ticket pendant la preuve, puis revient sur `main`. | Rien avant la fin d'MCA-62. | Rien dans l'atelier. |
| Pour l'administrateur | De l'ordre d'une heure de machine, non mesurée. Aucun geste. | Date inconnue. | Une connexion manuelle à Woodpecker, ou une règle et du code à étendre. |

*Banc retenu.* Sur MacStudio2, l'atelier installé est `/Users/fire/code/projects/arm/mca-studio2`, le cluster est `mca-studio2` et le contexte est `mca-studio2-context`. Le changement temporaire de cache fait partie du seul lot de preuve réelle, sur accord pour le SHA à éprouver. Le relevé initial et la remise en état figurent dans `plan.md` §6.
