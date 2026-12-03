# Conception — MCA-392 : Version rapide mains libres du Quick Start MCA MCS + interface

> **Objet** : spécification fonctionnelle arrêtée et décisions d'arbitrage retenues pour la démonstration rapide mains libres MCA MCS + interface (`quick-start-mcs-ui-rapide`) et le renommage de l'entrée `quick-start`.

## 1. Décisions retenues

### Renommage et place dans le menu Tests
- Les trois premières entrées du menu Tests sont les démonstrations graphiques rapides. MCA GitOps sur un Mac (MCA-393) est première, MCA GitOps sur deux Mac LAN (MCA-394) deuxième et MCA MCS + interface (MCA-392) troisième.
- Les sept recettes complètes suivent dans leur ordre actuel. L’entrée `quick-start` porte le titre « Recette rapide MCA MCS / Quick Start UAT — Mise en Condition de Sécurité automatique ».

### Périmètre d'accélération (arbitrage 1 — option 1.2 adaptée à MCA MCS + interface)
Une fois le test lancé depuis la console, tout se déroule **sans aucune question ni action manuelle** :
- **Ce qui est exécuté pour de vrai (aucune simulation)** :
  1. Démarrage de la plateforme si elle était arrêtée, diagnostic rapide, remise à zéro des projets de démonstration précédents (pour repartir proprement à chaque relance), vérification rapide que Chromium, le modèle d'interface local et l'image navigateur sont prêts, passage en tempo rapide, puis création et enregistrement de `demo-mcs-ui`.
  2. Chaîne complète MCA MCS + interface sur `demo-mcs-ui` :
     - constat initial des failles `marked 3.0.8` et ouverture de l'issue « dette de sécurité » dans Forgejo (`5.1`) ;
     - ouverture automatique de la PR de sécurité par Renovate (`5.2`) ;
     - échec des tests unitaires sur la PR (`5.4`) ;
     - premier appel de l'IA locale et publication de la première correction qui répare les tests unitaires (`5.5` puis `5.6`) ;
     - passage des tests unitaires puis **échec du contrôle Playwright** sur l'interface en préproduction (`I.1`) ;
     - deuxième appel de l'IA locale et publication de la deuxième correction qui répare le défaut d'interface (`I.2`) ;
     - revalidation complète au vert (tests unitaires, OSV, SonarQube, image, préproduction, Playwright), fusion automatique par le contrôleur et mise en production (`5.7a` puis `5.7`) ;
     - mise à jour de la dette de sécurité confirmant le départ des failles de `marked` (`5.7c`) ;
     - rejeu visuel en direct dans Chromium de chaque état de la PR par l'IA locale et publication des mesures et captures dans une issue Forgejo (`I.3`).
  3. Si l'IA locale livre en une seule correction (le défaut d'interface n'apparaît pas), la démonstration va quand même jusqu'à la fusion, la production et la dette, puis se termine **NON CONCLUANTE** comme la version longue (la double réparation n'est pas démontrée), sans attendre la durée limite ; il suffit de la relancer.
- **Seule question qui peut encore apparaître** : si la plateforme est en Production (ou si son état n'a pas pu être lu) au moment du lancement, la console demande, comme pour tout test, la confirmation que la production sera suspendue. En Pause, état normal entre deux démonstrations, elle ne demande rien.
- **Ce qui est retiré pour aller vite et rester mains libres** :
  - la question bloquante « Vos onglets sont-ils ouverts et connectés ? » ;
  - le contrôle complet de conformité de la plateforme au début et à la fin (~1 à 2 min chacun) ;
  - les PR de « vie normale » après la sécurité (mise à jour mineure `marked 4.3.0`, maintenance du fichier de verrouillage, attente de retour au calme : ~9 min gagnées) ;
  - la question de fin et la suppression automatique de `demo-mcs-ui` en fin de démonstration (~3 à 6 min gagnées).
- **Durée attendue** : environ **12 à 16 minutes** (contre 27 à 35 minutes pour la version longue), avec zéro interaction après le clic de lancement.

### Ouverture automatique du navigateur et onglets (arbitrage 3 — profil persistant + un onglet par modification)
- **Un profil de navigateur dédié et persistant** : la console ouvre sa propre fenêtre Chromium dédiée à la plateforme, qui conserve ses cookies d'une démonstration à l'autre.
- **Préparation avant la démonstration officielle** : lors du premier essai à blanc, l'utilisateur se connecte une seule fois dans ce navigateur à Forgejo, Woodpecker et SonarQube. Les sessions restent mémorisées pour toutes les démonstrations suivantes (y compris pour MCA GitOps, qui partage le profil navigateur de la plateforme).
- **Un nouvel onglet à chaque événement ou modification (jamais de rafraîchissement d'un onglet existant)** :
  1. `5.1` — Issue « dette de sécurité » ouverte dans Forgejo (failles `marked 3.0.8` constatées).
  2. `5.2` — PR de sécurité ouverte par Renovate dans Forgejo.
  3. `5.4` — Pipeline Woodpecker en échec sur les tests unitaires (`regression`).
  4. `5.6` — PR de sécurité dans Forgejo **après la 1re correction de l'IA** (nouvel onglet distinct du n° 2, pour garder l'état initial visible).
  5. `I.1` — Pipeline Woodpecker où les tests unitaires passent et **Playwright échoue** (`playwright-fixed`).
  6. `I.2` — PR de sécurité dans Forgejo **après la 2e correction de l'IA** (nouvel onglet distinct).
  7. `5.7a` — Tableau de bord **SonarQube** du projet et **pipelines Woodpecker** au vert (nouveaux onglets).
  8. `5.7` — PR de sécurité **fusionnée** dans Forgejo (nouvel onglet).
  9. `5.7c` — Issue « dette de sécurité » mise à jour dans Forgejo (failles `marked` disparues — nouvel onglet distinct du n° 1 pour comparer avant/après).
  10. `I.3` — Rejeu en direct dans une fenêtre Chromium séparée (profil isolé, sans conflit avec les onglets de démonstration), puis ouverture dans un nouvel onglet de l'issue Forgejo contenant les mesures et captures.
- **Changement de démonstration** : tant que l'utilisateur reste sur l'écran du test terminé, tous les onglets restent ouverts. Le premier `Échap` ferme la fenêtre dédiée et revient à la présentation, d’où il peut relancer la démonstration. Le deuxième `Échap` revient au menu Tests. La console conserve le dossier du profil et chaque service détermine la durée de sa connexion.

---

## 2. Arbitrage 5 — Tranché : Option 5.1 retenue (2026-11-22)

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?**
   De ce qui se passe au moment exact où la démonstration rapide « MCA MCS + interface » se termine, puis de ce que doit faire le présentateur lorsqu'il a fini de montrer les onglets au public et qu'il veut soit relancer la même démonstration rapide, soit lancer la démonstration rapide MCA GitOps.

2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - **Problème A — Relance bloquée ou activité parasite pendant 5 minutes** : le mode « Rester pour regarder » classique laissait le mode accéléré actif 5 minutes, permettant à Renovate d'ouvrir d'autres PR pendant les commentaires et bloquant le relancement immédiat.
   - **Problème B — Passage de MCA MCS + interface à MCA GitOps** : tant que `demo-mcs-ui` reste installé, son contrat local crée un écart volontaire vis-à-vis de la gouvernance GitOps, ce qui empêche MCA GitOps de démarrer tant que `demo-mcs-ui` n'est pas retiré.

3. **Quel problème veut-on résoudre ?**
   Permettre d'observer des pages figées aussi longtemps que voulu sans question bloquante, autoriser la relance directe de MCA MCS + interface, et rendre explicite et direct le nettoyage nécessaire au moment de passer à MCA GitOps (sans modifier MCA GitOps).

4. **Décision retenue : Option 5.1 — Mise en Pause automatique immédiate en fin de démonstration, sans effacer `demo-mcs-ui`**
   - En fin de parcours (après `I.3`, ou en cas d'arrêt/échec après pose du tempo rapide hors clic « Quitter le test »), la console remet automatiquement les délais normaux et passe la plateforme en **Pause** (`bin/pace_mca.sh off` → `fast off`, ~20 à 30 s) sans supprimer `demo-mcs-ui` ni fermer les onglets.
   - Aucune question bloquante en fin de test.
   - Pour **observer** : tous les onglets restent ouverts et stables.
   - Pour **relancer MCA MCS + interface (version rapide)** : `Échap` (la fenêtre navigateur se ferme proprement en gardant les cookies) puis relance directe (sa remise à zéro de départ nettoie l'ancien `demo-mcs-ui`).
   - Pour **passer à MCA GitOps** : un clic sur le bouton **« Quitter le test »**, maintenu actif en bas de l'écran de fin (3 à 6 min), retire `demo-mcs-ui` et remet la gouvernance « À JOUR », puis on lance MCA GitOps. Après `Échap`, ce bouton n'est plus à l'écran : le même nettoyage se lance depuis l'accueil par **« Remettre les tests à zéro »** (l'entrée « Quitter le test » de l'accueil n'existe que pendant un test, et la plateforme est alors en Pause).
   - Quitter l'écran **pendant** la démonstration (`Échap` puis « Oui ») ne lance rien, comme pour tous les tests : la Pause automatique n'a pas lieu et les délais rapides restent posés jusqu'à la relance suivante, qui commence par sa remise à zéro.

### Détails techniques pour l'agent
- Ordre du menu `QUICK_STARTS` (`code/mca/console/scenario.py`) :
  1. `quick-start-gitops-rapide`
  2. `quick-start-gitops-lan-rapide`
  3. `quick-start-mcs-ui-rapide`
  4. `quick-start-gitops`
  5. `quick-start`
  6. `quick-start-gitops-lan`
  7. `quick-start-ui`
  8. `quick-start-mcs-ui`
  9. `quick-start-gitops-admin`
  10. `quick-start-gitops-lan-admin`
- Champs déclaratifs optionnels sur `[test]` (`scenario.py`) : `ouverture_auto` (bool), `fin_pause_auto` (bool), `continu_par_defaut` (bool) ; et sur `[[etape]].liens` : `ouvrir` (bool).
- Ouverture automatique : `deroule._montrer_moteur` enrichit les liens marqués `ouvrir=True` avec la plateforme locale (`platform` + `context` si connu) et `fenetres=True` ; `deroule._lancer` sur `recette-mcs-ui-preuve` passe `fenetres=True` quand `self.scenario.ouverture_auto` ; `ecrans.py` et `console.py` filtrent sur `lien.get("ouvrir")` pour `etape_faite` et appellent `Gestionnaire.ouvrir` (qui lance `--new-tab` sur le profil `.local/navigateurs/<plateforme>/`, donc un nouvel onglet par appel sans jamais rafraîchir les précédents).
- Pause automatique de fin (option 5.1) : dans `deroule._proposer_fin`, lorsque `self.scenario.fin_pause_auto` et `self.tempo_pose` sont vrais, lancer la commande `tempo-off` du catalogue (`bin/pace_mca.sh off`), remettre `self.tempo_pose = False`, poser `self.pause_fin_faite = True`, et laisser `TestScreen.quitter_possible()` actif tant que `pause_fin_faite` est vrai et `not remise_faite`. Pendant le test, le bouton confirmé exécute `recette-quitter`. Après la Pause automatique, le même bouton confirmé exécute `remise-a-zero-recette` (`bin/reset_mca.sh acceptance`), comme le nettoyage depuis l’accueil. La commande `quit` considère un test déjà en Pause comme terminé.

---

## 3. Question 6 — Tranchée : option 6.2 retenue (2026-11-22) — où vous connectez-vous aux trois services avant la démonstration officielle ?

> **Décision de l'utilisateur, 2026-11-22** : « 6. 2 ». Rien n'est ajouté à l'écran de présentation : l'utilisateur se connecte dans les onglets de la fenêtre de démonstration au fil de son premier essai. L'écran de présentation le dit, et précise que ses touches 1 à 3 ouvrent le navigateur habituel. L'option 6.1 n'est pas réalisée. La suite de cette section garde la présentation faite au moment de la question.

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?**
   Pendant la démonstration rapide, les onglets s'ouvrent tout seuls dans une fenêtre de navigateur propre à la console (la « fenêtre de démonstration »), distincte de votre navigateur de tous les jours. Pour que ces onglets montrent les pages et non un écran de connexion, il faut être connecté **dans cette fenêtre-là**.

2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - **Ce qui fonctionne déjà** : les pages Forgejo (PR, issue de dette, rapport) s'affichent sans connexion, les dépôts de démonstration étant publics.
   - **Problème A — SonarQube (et peut-être Woodpecker) demandent une connexion** : sans connexion dans la fenêtre de démonstration, l'onglet SonarQube, qui s'ouvre vers la dixième minute, montre l'écran de connexion au lieu du tableau de bord.
   - **Problème B — l'écran de présentation ne permet pas de se connecter dans la bonne fenêtre** : ses touches 1, 2 et 3 ouvrent les trois services dans votre navigateur habituel. S'y connecter ne sert à rien pour la démonstration.
   - **Problème C — rien ne prouve que la connexion survit d'une démonstration à l'autre** : la console ferme la fenêtre de démonstration à chaque retour au menu. Selon le service, la connexion peut être gardée (durée propre à chacun) ou perdue à la fermeture. Pour Forgejo, elle n'est gardée que si la case « Se souvenir de cet appareil » est cochée.

3. **Quel problème veut-on résoudre ?**
   Le jour de la démonstration officielle, aucun onglet ne doit montrer un écran de connexion, sans que vous ayez à rejouer une démonstration complète juste pour vous connecter.

4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **6.1 — Se connecter depuis l'écran de présentation, dans la fenêtre de démonstration.** Sur l'écran de présentation de la démonstration rapide, les touches 1, 2 et 3 ouvrent Forgejo, Woodpecker et SonarQube directement dans la fenêtre de démonstration. Vous vous y connectez, puis vous lancez : la fenêtre reste ouverte et les onglets de la démonstration s'y ajoutent. Trente secondes de vérification avant chaque démonstration officielle suffisent, que la connexion ait été gardée ou non.
   - **6.2 — Se connecter dans les onglets au fil du premier essai.** Rien n'est ajouté : pendant votre essai à blanc, vous vous connectez dans chaque onglet qui le demande. L'écran de présentation le dit, et précise que ses touches 1 à 3 ouvrent votre navigateur habituel. Si une connexion est perdue à la fermeture de la fenêtre, l'onglet concerné montre de nouveau l'écran de connexion à la démonstration suivante.

### Situation actuelle
Les spécifications promettaient une connexion préalable par les touches 1 à 3, que le code ne fait pas dans la fenêtre de démonstration ; `plan.md` est corrigé sur la base de 6.2 (aucun code en plus) et décrit 6.1 en variante.

### Question et raison de vous la poser
Faut-il ajouter la connexion depuis l'écran de présentation (6.1) ? C'est à vous de décider : cela ajoute un petit développement au périmètre validé, et cela change le geste que vous ferez avant chaque démonstration.

### Options
| | 6.1 — touches 1 à 3 dans la fenêtre de démonstration | 6.2 — connexion au fil du premier essai |
|---|---|---|
| Ce qui se passe | Avant de lancer, 1, 2, 3 ouvrent les trois services dans la fenêtre de démonstration ; elle reste ouverte pendant la démonstration | Les écrans de connexion apparaissent dans les onglets du premier essai ; vous vous y connectez |
| Pour les développeurs | Rien ne change | Rien ne change |
| Pour l'administrateur (vous, en démonstration) | Un geste de 30 s avant chaque démonstration officielle ; aucun risque d'écran de connexion devant le public | Un essai complet (une quinzaine de minutes) pour se connecter ; un écran de connexion peut réapparaître si un service ne garde pas la connexion |
| Pour les applications qui passent dans la chaîne | Rien ne change | Rien ne change |
| Coût et réversibilité | Une dizaine de lignes dans l'écran de présentation et un test d'écran ; se retire sans effet | Aucun |

### Si vous ne décidez pas
6.2 s'applique : c'est ce que disent les spécifications corrigées. Le risque du problème C reste entier jusqu'à votre premier essai.

### Recommandation
**6.1** : c'est le seul choix qui rend la démonstration officielle indépendante de la durée de vie des connexions, que personne n'a encore mesurée. Ce n'est pas une décision.

### Tâches bloquées et tâches qui peuvent avancer
Rien n'est bloqué : les lots 1 et 2 se jouent sur 6.2 ; 6.1 n'ajoute qu'un point au Lot 2 (`plan.md` §3.1, variante).

### Détails techniques pour l'agent
- Touches 1 à 3 : `PresentationScreen.action_ouvrir_adresse` → `ouvrir_lien_local` (`code/mca/console/ui/ecrans.py`, lignes 165 et 903) : navigateur habituel quand `/etc/hosts` est à jour, fenêtre dédiée sinon (`docs/manuals/administrator/installation.md`, ligne 364).
- Onglets automatiques : `TestScreen.ouvrir_liens_plateformes` → `Gestionnaire.ouvrir` (`code/mca/console/navigateurs.py`, ligne 430) : première ouverture `--new-window`, suivantes `--new-tab` sur le même profil `.local/navigateurs/<plateforme>/`.
- Fermeture : `TestScreen.on_unmount` → `fermer_navigateurs` → `SIGTERM` du navigateur ; le dossier du profil reste.
- Relevé du 2026-11-22 sur ce Mac, sans identifiant : `GET http://forgejo.local/ci-admin/demo-app/pulls` → 200 ; formulaire de connexion Forgejo avec la case `remember` ; `GET http://sonarqube.local/api/navigation/global` → 401 ; `GET http://woodpecker.local/api/user` → 401.
---

## 4. Question 7 — Tranchée : option 7.1 retenue (2026-11-22) — reconstruire et déployer sur ce Mac les nouvelles images de réparation IA avant la mesure réelle de la démonstration rapide MCS

> **Décision de l'utilisateur, 2026-11-22** : « ok pour 7.1 ». Accord explicite acquis pour reconstruire dans `.local/offline-images/` et charger/mettre en service sur `MacStudio1` les deux images d'agents de réparation (`mca-ui-runner` et `mca-repair-node`) avant la mesure réelle du Lot 2.3.

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?**
   De la façon dont la démonstration rapide MCA MCS + interface va être mesurée en conditions réelles sur ce Mac (deux passages chronométrés), et de ce qui se passe entre ce Mac et votre 2e Mac lorsque vous enchaînez avec la démonstration rapide MCA GitOps à 2 Mac en réseau local. Lors des mesures initiales, la démonstration rapide MCS durait **16 à 23 minutes**, dont **6 min 40 s à 11 min 40 s** sur la seule **2e réparation par l'IA locale** (correction du défaut d'interface après Playwright). Une nouvelle consigne empêche l'IA de rester bloquée à tort sur cette étape et doit la ramener à **1 à 2 minutes** (démonstration totale visée : **7 à 10 minutes**).

2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - **Ce qui fonctionne déjà** : toutes les autres évolutions (remise à zéro limitée au seul projet de démonstration, lancement immédiat du robot de mise à jour, suppression du diagnostic redondant et ouverture d'au moins une page web pertinente par chapitre sur les 12 chapitres) fonctionnent immédiatement sur ce Mac sans toucher aux images du cluster.
   - **Problème A — Le gain principal de vitesse n'est pas encore actif sur le cluster** : la nouvelle consigne de réparation IA est déjà écrite et testée dans le code, mais le cluster exécute encore les anciennes images locales d'agents de réparation. Tant que ces images ne sont pas reconstruites et mises en service sur le banc, la 2e réparation IA continue de durer **6 à 11 minutes** au lieu de **1 à 2 minutes**. Cela arrive à chaque démonstration rapide MCS (et à chaque réparation IA d'interface) tant que les images du cluster ne sont pas mises à jour.
   - **Problème B — L'alignement d'images entre vos deux Mac pour la démonstration GitOps à 2 Mac** : les versions de ces images font partie des réglages communs partagés entre les deux Mac. Si ce Mac passe sur les nouvelles images pendant que le 2e Mac garde les anciennes, le contrôle automatique de la démonstration rapide GitOps à 2 Mac détectera l'écart et refusera de démarrer tant que le 2e Mac n'aura pas été réaligné (opération automatisée par la préparation LAN qui copie les images manquantes d'un Mac à l'autre en quelques minutes, et prochainement intégrée au même bouton via MCA-395). Ce problème n'arrive **pas** sur la démonstration GitOps à 1 Mac ni sur la démonstration MCS seule.

3. **Quel problème veut-on résoudre ?**
   Décider si l'on active dès aujourd'hui le gain principal de vitesse sur ce Mac pour mesurer la vraie durée complète (**7 à 10 minutes**) en acceptant de mettre à jour le cache local d'images et de réaligner le 2e Mac avant la prochaine démonstration GitOps à 2 Mac, **ou** si l'on laisse le cache d'images intact aujourd'hui pour garder les deux Mac immédiatement alignés et ne reconstruire les images qu'une seule fois sur les deux Mac après la fusion dans la branche principale.

4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **7.1 — Reconstruire et mettre en service les images de réparation IA sur ce Mac avant la mesure réelle.** Les deux images d'agents de réparation sont reconstruites dans le cache local de ce Mac puis chargées et activées sur sa plateforme avant de lancer les deux passages chronométrés. Vous mesurez dès maintenant le gain complet de la Phase 2 (**≈ 7 à 10 minutes** par passage, dont le gain attendu de 5 à 9 minutes sur la 2e réparation IA) et l'ouverture des 12 chapitres. Pour enchaîner ensuite sur la démonstration GitOps à 2 Mac, il suffira de lancer une préparation LAN (qui copie automatiquement les deux images sur le 2e Mac) une fois le code fusionné.
   - **7.2 — Mesurer d'abord l'essai réel sur ce Mac sans toucher au cache d'images ni au cluster.** Le cache d'images et la plateforme restent strictement intacts. On joue immédiatement les deux passages chronométrés pour valider les gains côté console et l'ouverture automatique sur les 12 chapitres. La 2e réparation IA conserve sa durée actuelle (6 à 11 minutes, soit **≈ 12 à 18 minutes** au total). Les deux Mac restent immédiatement alignés pour la démonstration GitOps à 2 Mac, mais il faudra reconstruire les images et refaire une mesure après fusion pour prouver en réel le gain de vitesse sur la 2e réparation IA.

### Situation actuelle
Les lots 2.1 (correctif de guidage IA et remise à zéro ciblée) et 2.2 (ouverture d'au moins une page web par chapitre, scénario remanié, tests et documentation) sont terminés, vérifiés indépendamment et verts au contrôle complet. Sur `MacStudio1`, les deux images locales d'agents de réparation dans le cache datent d'avant la Phase 2.

### Question et raison de vous la poser
Faut-il reconstruire les deux images locales d'agents de réparation et les déployer sur `MacStudio1` avant la mesure réelle du Lot 2.3 (7.1), ou mesurer d'abord sans toucher au cache d'images (7.2) ? C'est à vous de décider : (1) toute modification du cache local d'images est soumise à votre accord explicite par les règles du projet ; (2) la reconstruction et la mise en service sur le banc prennent 10 à 15 minutes ; (3) cela crée un décalage temporaire d'images avec le 2e Mac jusqu'à la prochaine préparation LAN.

### Options
| | 7.1 — Reconstruire et charger les images avant la mesure réelle | 7.2 — Mesurer d'abord sans reconstruire les images |
|---|---|---|
| Ce qui se passe | Reconstruction des deux images locales d'agents de réparation dans le cache de ce Mac, chargement et mise en service sur le cluster local, puis 2 passages chronométrés avec tous les gains actifs (≈ 7 à 10 min) | Aucune modification du cache ni du cluster ; 2 passages chronométrés immédiats avec les seuls gains console et les 12 chapitres ; la 2e réparation IA reste à 6–11 min (total ≈ 12 à 18 min) |
| Pour les développeurs | Parcours inchangé ; les réparations IA sur les PR Node avec défaut d'interface aboutissent en 1 à 2 min au lieu de 6 à 11 min | Parcours inchangé ; l'ancien délai (6 à 11 min) persiste jusqu'à la prochaine mise à jour d'images |
| Pour l'administrateur (vous, sur vos deux Mac) | 10 à 15 min de préparation sur ce Mac, brève indisponibilité pendant le chargement, preuve complète de vitesse en une seule passe ; il faudra lancer la préparation LAN (automatisée) sur le 2e Mac pour aligner ses images avant la démonstration GitOps à 2 Mac | Aucune préparation ni indisponibilité ; les deux Mac restent immédiatement alignés pour GitOps à 2 Mac ; mais la mesure de vitesse reste partielle et demandera une seconde mesure après reconstruction des images |
| Pour les applications qui passent dans la chaîne | Les applications déjà en production ne changent ni de code ni de garanties ; les réparations d'interface aboutissent plus vite avec les mêmes validations | Rien ne change |
| Coût et réversibilité | 10 à 15 min machine ; remplace les deux archives d'agents dans le cache local de ce Mac ; réversible en reconstruisant depuis la branche principale | Coût nul ; entièrement réversible (7.1 reste jouable ensuite) |

### Si vous ne décidez pas
Le Lot 2.3 (mesure réelle sur `MacStudio1`) reste en pause : aucune image n'est reconstruite et aucun passage réel n'est lancé sans votre réponse.

### Recommandation
**7.1** : la 2e réparation IA porte l'essentiel du gain « vitesse ×2 à ×3 » visé par la Phase 2, et la préparation LAN sait déjà recopier automatiquement les nouvelles images vers le 2e Mac quand vous préparerez la démonstration à 2 Mac. Choisir **7.2** seulement si vous souhaitez jouer la démonstration GitOps à 2 Mac avant la fusion sans réaligner le 2e Mac entre-temps. Ce n'est pas une décision.

### Tâches bloquées et tâches qui peuvent avancer
- **Terminé** : Lots 2.1 et 2.2 (code, tests, documentation et contrôle complet verts).
- **En attente de votre feu vert d'implémentation** : Lot 2.2bis (option 8.1 retenue : préchargement oMLX en tâche de fond, ne touche aucune image).
- **Bloqué par cette Question 7** : Lot 2.3 (mesure réelle chronométrée sur `MacStudio1`), puis votre accord final de fusion dans `main`.

### Détails techniques pour l'agent
- `code/mca/workers/mca_worker_common.py` est copié dans `code/images/Dockerfile.ui-runner` (ligne 23) et `code/images/Dockerfile.repair-node` (ligne 13).
- Dans `.local/offline-images/`, les archives actuelles datent du 2026-11-21 13:29 (`docker.io_local_mca-repair-node_src-2e4b7898663c3c38.tar` ≈ 595 Mo, `docker.io_local_mca-ui-runner_src-fc97491db3f25ee8.tar` ≈ 1,49 Go).
- `bin/offline_images_download_script_kiac_mca.sh --only` n'accepte que `controller` (ligne 16) ; reconstruire `mca-ui-runner` et `mca-repair-node` passe par `bin/offline_images_download_script_kiac_mca.sh` (qui ne reconstruit que les images locales dont le condensat source a changé), puis chargement et mise en service sur le cluster selon `.claude/skills/controller-short-cycle/SKILL.md` (`--governance-align` / `--reinstall-infra-repo`).
- Alignement 2 Mac : `code/mca/acceptance/gitops_lan.py` (`fast_preflight` vérifie même commit propre/publié ; `prepare` lance `--governance-align --cache-from` pour recopier les images manquantes sur l'autre Mac ; `governance_source_images_present` dans `bin/mca-init-day0-kiac_mca.sh` vérifie les références d'images publiées dans `values-published.yaml`).

---

## 5. Question 8 — Tranchée : option 8.1 retenue (2026-11-22) — précharger le modèle IA en mémoire vive dans oMLX en tâche de fond dès le début de la démonstration rapide MCS

> **Décision de l'utilisateur, 2026-11-22** : « 8.1 ». Le préchargement non bloquant du modèle IA dans oMLX en tâche de fond est retenu et planifié dans `plan.md` §6.6 et `supervision.md` §6.1 (Lot 2.2bis) ; son implémentation attend le feu vert explicite de l'utilisateur (`AGENTS.md` règle n° 1).

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?**
   Du temps de réponse du tout premier appel à l'IA locale pendant la démonstration rapide MCA MCS + interface (vers la 2e ou 3e minute, lorsque l'IA corrige les tests unitaires).

2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - **Ce qui fonctionne déjà** : la plateforme n'utilise qu'un seul et même modèle local (un modèle 9B compact) pour la réparation de code et pour l'interface. S'il est déjà chargé en mémoire vive (par exemple lors d'une seconde démonstration ou après une utilisation récente), le premier appel répond aussitôt.
   - **Problème observé** : si le Mac vient de démarrer ou si le serveur d'IA local a déchargé le modèle après une période d'inactivité, le contrôle de départ vérifie seulement que le modèle figure dans la liste disponible, sans le charger en mémoire vive. Le temps de chargement en mémoire vive (typiquement 5 à 20 secondes sur Mac Studio) est alors payé au moment de la 1re réparation IA.
   - **Dans quel cas précis cela arrive** : uniquement sur une démonstration lancée « à froid » (premier appel après démarrage du Mac ou longue pause). Cela n'arrive pas lors d'une relance rapide.

3. **Quel problème veut-on résoudre ?**
   Éviter toute latence de chargement à froid lors de la 1re réparation IA en réveillant le modèle en tâche de fond dès le début de la démonstration (pendant la mise en route et la création du projet de test), sans jamais ralentir ni bloquer le démarrage.

4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **8.1 — Ajouter le préchargement en tâche de fond dès le démarrage de la démonstration rapide MCS.** Au lancement de la vérification du navigateur (chapitre 2), la console envoie un minuscule appel silencieux au serveur d'IA en arrière-plan pour charger le modèle en mémoire vive pendant que la plateforme prépare le projet. Le démarrage n'attend pas cet appel ; quand la 1re réparation IA arrive 1 à 2 minutes plus tard, le modèle est déjà chaud en mémoire vive.
   - **8.2 — Ne pas ajouter ce préchargement maintenant et terminer la Phase 2 telle quelle.** On garde le périmètre validé du Lot 2.2 sans ajouter de code ni rejouer le contrôle complet, et l'on passe directement à la mesure réelle sur le banc.

### Situation actuelle
Le contrôle de départ de la preuve d'interface interroge uniquement la liste des modèles disponibles (`GET /v1/models`) sans envoyer de requête de complétion ; le modèle n'est donc chargé en mémoire vive qu'au premier appel réel de réparation IA.

### Question et raison de vous la poser
Faut-il ajouter un préchargement non bloquant du modèle dans oMLX en tâche de fond au début de la démonstration rapide MCS (8.1), ou terminer la Phase 2 d'MCA-392 sans cet ajout (8.2) ? C'est à vous de décider : cela ajoute un petit changement de code hors du périmètre déjà validé du Lot 2.2 (donc un nouveau passage du contrôle complet avant la mesure réelle).

### Options
| | 8.1 — Ajouter le préchargement en tâche de fond dans MCA-392 | 8.2 — Finir MCA-392 sans préchargement maintenant |
|---|---|---|
| Ce qui se passe | Un appel minimal en arrière-plan charge le modèle en mémoire vive dès le chapitre 2 pendant la mise en place (~5 à 20 s masquées à froid) ; un échec de cet appel n'arrête pas le test | Comportement inchangé ; si le modèle est froid, son chargement (5 à 20 s) a lieu lors de la 1re réparation IA |
| Pour les développeurs | Rien ne change | Rien ne change |
| Pour l'administrateur (vous, en démonstration) | Modèle déjà chaud en mémoire vive dès la 1re réparation, même après un redémarrage du Mac ; aucune action manuelle. Ajoute ~20 min de développement + contrôle complet avant le Lot 2.3 | Aucun délai avant de passer au Lot 2.3 ; impact limité à 5–20 s seulement si le Mac est totalement à froid |
| Pour les applications qui passent dans la chaîne | Rien ne change | Rien ne change |
| Coût et réversibilité | Très petit ajout (~20 lignes + 1 test unitaire, aucune reconstruction d'image requise) + un contrôle complet (~10 min) ; entièrement réversible | Coût nul ; l'idée reste réalisable plus tard si le temps à froid gêne |

### Si vous ne décidez pas
8.2 s'applique : aucun code supplémentaire n'est ajouté au Lot 2.2 déjà validé.

### Recommandation
**8.2** pour cette passe (gain modeste de 5 à 20 secondes uniquement à froid, contre 5 à 9 minutes déjà gagnées sur la 2e réparation IA), ou **8.1** si vous voulez que la démonstration « sortie de redémarrage » soit totalement préchauffée dès maintenant. Ce n'est pas une décision.

### Tâches bloquées et tâches qui peuvent avancer
Si 8.1 est retenu, il est codé et validé avant le Lot 2.3 (aucune image Docker à reconstruire pour ce point) ; si 8.2 est retenu, seul votre choix sur la Question 7 sépare du Lot 2.3.

### Détails techniques pour l'agent
- `config/mca.env` : `OMLX_CODE_MODEL` et `OMLX_UI_MODEL` pointent tous les deux sur le même modèle (`Qwen3.5-9B-MLX-4bit`, port `http://192.168.64.1:8000/v1`, clé `~/.omlx/api_key`).
- `code/mca/acceptance/mcs_ui_proof.py` (`--check`, lignes 505–517) n'appelle aujourd'hui que `GET /v1/models`.
- Un préchargement en tâche de fond consiste en un appel `POST /v1/chat/completions` minimal (`max_tokens: 1`, `messages: [{"role": "user", "content": "ok"}]`) lancé de façon détachée/non bloquante au début de `mcs-ui-proof --check` (timeout borné, erreur ignorée en non-bloquant, aucun secret affiché).
