# Spécification — Démarrer, Arrêter, Remettre à zéro la plateforme depuis la console ; place disque du Mac

> **Noms de commandes (note du 29/10/2026, T90)** : ce document a été écrit avant le renommage en anglais du 28/10 (T83, D23 : l'ancien nom n'existe plus). Correspondance : `remise-a-zero` → `reset`, `quitter` → `quit`, `projet ajouter|retirer` → `project add|remove`, `etat` → `status`, `panne` → `fault`, `retenue` → `hold`, `accelerer` → `fast`, `tempo off` → `./pace_mca.sh off`, `recette_mca.sh` → `acceptance_mca.sh`, `remise_a_zero_mca.sh` → `reset_mca.sh` (niveaux `acceptance`, `platform`, `all`). Les identifiants internes du catalogue de la console (`remise-a-zero-recette`, `recette-quitter`…) n'ont pas changé. Référence à jour : `ALL_COMMANDS.md`.

**État : décidé par l'utilisateur le 27/10/2026 (D22, D18, D19) ; RÉALISÉ le 28/10/2026 (lots L1 à L5, T77 : preuves réelles au journal §8 de `PLAN_AND_REVIEW.md` ; restent à faire par l'utilisateur la fin d'installation en Pause (U6) et l'essai de l'accueil à l'écran) ; réalisation accordée le 27/10/2026** sur la démarche recommandée (*« ultracode pour vérifier le plan, puis pour relire chaque lot ; une réalisation lot par lot, l'une après l'autre ; et rien ne démarre sans votre demande »* — *« OK vas-y. Et s'il y a besoin d'agents, orchestre ce qu'il faut »* ; puis *« tu peux enchaîner »*).
Plan d'implémentation pour l'agent qui code : [`ETUDE_MODES_PLATEFORME_IMPLEMENTATION.md`](ETUDE_MODES_PLATEFORME_IMPLEMENTATION.md) (lots L1 à L5, vérifié par plusieurs agents le 27/10). Tout est réalisé (28/10/2026) ; l'avancement et les preuves sont au §6 et au journal §8 de `PLAN_AND_REVIEW.md` (T77) ; les choix faits par l'agent en l'absence de l'utilisateur sont dans `CHOIX_A_REVOIR.md` §9.
Origine : perte de place du Mac (`SPACE_BUG.md`) ; l'utilisateur : *« on commence à avoir trop de choses, je suis perdu et il faut que
tout soit accessible, avec info, dans la console »*. Relue le 27/10 par deux autres modèles (`legacy/ETUDE_MODES_PLATEFORME_ARGON.md`,
`legacy/ETUDE_MODES_PLATEFORME_FABLE.md`) : leurs corrections retenues sont reportées ici (§12 : ce qui est repris, ce qui ne l'est pas).
Réponses de l'utilisateur aux questions nées des relectures : décisions 24 à 29 ; points de cohérence du 27/10 au soir : décisions 30 et 31 (§0). Plus aucune question de comportement ouverte (§9) ;
remarques : §10 ; place disque d'une production longue : §11.

## 0. Décisions de l'utilisateur (27/10/2026)
| # | Sujet | Décision | Citation |
|---|---|---|---|
| 1 | Pas de « veille » ni de mode qui change tout seul | **Arrêter** et **Démarrer** sont deux gestes **manuels** ; aucun arrêt automatique | *« ce n'est pas un mode veille, c'est un mode stop et un mode start »* ; *« finalement chaque mode est à activer manuellement, pas automatiquement »* |
| 2 | Arrêter = arrêt des VM du cluster, **arrêt propre** (services avec données arrêtés d'abord) | option a | *« C. Arrêt des VM : oui »* ; *« 2. a »* |
| 3 | Une commande a besoin du cluster arrêté | elle **le démarre en l'annonçant** : « cluster arrêté : je le démarre », avec le temps approximatif | *« un message apparaît "cluster arrêté : je le démarre" avec le temps que cela va mettre environ »* |
| 4 | Mot de passe du Mac au démarrage si l'adresse des VM a changé | **le taper quand c'est nécessaire** (aucune autorisation permanente) | *« 6. a »* |
| 5 | Place disque | **chaque Arrêter rend au Mac la place en trop** (ce que fait `--trim-nodes`) ; ni rendu nocturne ni option permanente | *« chaque arrêt supprime l'espace disque en trop (--trim-nodes…), pas de signalement particulier »* |
| 6 | Base de failles de Renovate | **en mémoire** pendant le passage (option M ; pic ≈ 1 Go pendant ≈ 35 s) | *« 8. M »* ; *« ça me va »* |
| 7 | Accueil de la console | **réorganisé autour des gestes**, chacun avec un panneau d'explication et une confirmation | *« 9. a »* ; *« c'est bien »* |
| 8 | Production | jamais implicite : un geste explicite (« Production ») | *« Le mode prod doit être explicite »* |
| D18 | Remise à zéro de la recette pendant un passage de Renovate | **arrêter le passage** au lieu de l'attendre (option B) | *« oui. On efface/remet à 0 pour une nouvelle recette »* |
| D19 | Touche `d` de l'écran de test (tout déplier / tout replier, en place) | **confirmée** (option A, déjà réalisée) | *« c'est ok »* |
| 9 | Tempo rapide des tests | **pas un mode manuel** : il se déclenche tout seul au lancement d'un test et s'arrête quand on a fini les tests ou quand on interrompt un test | *« ce n'est pas un mode manuel, c'est un "mode" qui se déclenche tout seul pour faire les tests et qui s'arrête quand on a fini les tests ou quand on interrompt un test »* |
| 10 | **« Quitter le test »** sur chaque test | un geste toujours visible qui arrête le test, **remet la recette à zéro** et **remet le tempo normal** | *« il faudrait une option "quitter le test" pour chaque test, cela permettra de remettre à 0 la recette et idem pour le tempo »* |
| 11 | IA locale (oMLX) à l'arrêt | ~~case à cocher dans le panneau d'Arrêter~~ **abandonnée** (décision 26) : la plateforme ne touche pas à l'IA locale ; vous la quittez et la relancez à la main | *« 2. c »*, puis *« si c'est compliqué de quitter aussi oMLX, laisse tomber, je le ferai à la main »* |
| 12 | Arrêter pendant un test | revient à **quitter le test** (recette remise à zéro, tempo normal), puis arrêter | *« je pense que je dis la même chose en 1 »* |
| 13 | Fin normale d'un test | l'écran propose « Quitter le test » ou « Rester pour regarder » ; le test se termine de lui-même 5 min après sa fin (option a) | *« 1. a »* |
| 14 | Confirmation de « Quitter le test » | simple **Oui/Non** ; ~~« Remettre à zéro → recette » depuis l'accueil garde le mot à taper~~ : remplacé par la décision 29 (toute remise à zéro des tests = Oui/Non) | *« 2. a »* |
| 15 | Remise à zéro manuelle de la recette | met fin au test, comme « Quitter le test » ; elle se lance aussi **avant chaque test** ; elle **annonce sa durée** pour qu'on ne s'étonne pas d'attendre | *« et quand on met à zéro la recette manuellement (…) il se lance aussi avant chaque test (…) comme ça dure longtemps, il faut l'indiquer à l'utilisateur »* |
| 16 | **Nouvel état « Pause »** | à la fin d'un test, la plateforme passe en **Pause** (pas en fermant la console : décision 24) : Renovate et tout le travail automatique arrêtés, **VM et services allumés** ; prête à repartir en test ou en production, mais ni en production ni en test. Proposition : §5 | *« Après quitter la console, déclenche un nouveau mode. Le mode pause, qui arrête Renovate etc… sans éteindre kiac, les VM etc… La plateforme est prête à se lancer dans un autre mode mais n'est pas en fonctionnement nominal, ni en prod ni en test. »* |
| 17 | Fermer la console hors test (Production, Pause, Arrêtée) | **ne change rien** ; généralisé par la décision 24 (pendant un test non plus) | *« 1. a »* |
| 18 | Démarrer (cluster arrêté) | mène en **Pause** ; la Production est un geste à part | *« 2. a »* |
| 19 | Test lancé depuis la Production | la console prévient : « Attention : si vous lancez ce test, la production sera suspendue » ; **Oui** → test, puis **Pause** à la fin ; **Non** → rien ne bouge, la production continue | *« 3. b. La plateforme / console indique un message style : attention, si vous lancez ce test, le mode production sera suspendu. Si oui → test puis mode pause, si non la production ne bouge pas. »* |
| 20 | Console fermée pendant un test (brutalement ou non) | **pas de filet automatique** : le test reste en cours jusqu'à la prochaine ouverture de la console, qui le signale | *« 4. b »* ; décision 24 |
| 21 | Place disque en entrant en Pause (précisée par la décision 30) | **non rendue** (on peut vouloir observer la plateforme) ; rendue **à Arrêter** seulement | *« 5. b, car on peut vouloir observer la plateforme. Par contre, si on éteint la plateforme, oui. »* |
| 22 | État en fin d'installation (Day-0, remise à zéro « plateforme ») | **Pause**, avec « plateforme installée, en pause : Production pour la mettre en service, ou lancez un test » | *« oui »* (question A, option a) |
| 23 | Démarrer après une coupure (Mac redémarré ou éteint) | **Production → Production** (et le dire) ; **Pause ou Test → Pause** | *« B a. prod → prod, pause ou test → pause »* |
| 24 | **Fermer la console ne change jamais rien**, dans aucun état, pas même pendant un test | la console n'est qu'une interface : la fermer n'arrête, ne quitte, ne remet à zéro et ne met en pause rien ; ce qui était programmé (fin du test 5 min après, décision 13) suit son cours | *« Fermer la console ne change rien, c'est juste une interface. Je te l'ai dit dans un autre fil de discussion »* |
| 25 | Arrêter = **arrêt immédiat** | aucune attente du travail en cours (passage de Renovate, pipeline, mise en production, réparation par l'IA) : tout est coupé ; au retour en Production, la plateforme voit ce qui n'a pas été fait et le relance d'elle-même (mécanismes existants, aucune modification du contrôleur) | *« pourquoi attendre 5 minutes ? Arrêter c'est arrêté … si on commande d'arrêter le système, tu arrêtes »* ; puis *« si tu arrêtes, l'IA se coupe et le process en cours aussi … le pipeline devrait voir que l'IA n'a pas fait sa partie et la relancer »* |
| 26 | IA locale | **non gérée** par Arrêter et Démarrer (pas de case) : oMLX est une application du Mac, sans commande en ligne | *« oMLX n'est pas dispo en ligne de commande ; si c'est compliqué de quitter aussi oMLX, laisse tomber, je le ferai à la main »* |
| 27 | En Pause, les pipelines d'un développeur **attendent** (option a) | rien n'est construit ni déployé tant que dure la Pause | *« a. déjà arbitré ! »* |
| 28 | Nouveau geste **« Arrêter et remettre à zéro »** | remet les tests à zéro (comme « Remettre à zéro → recette »), puis arrête la plateforme ; au Démarrer suivant, elle repart propre | *« rajouter une option style "arrête le système et le remettre à zéro" »* (lecture retenue : §2) |
| 29 | Confirmation de toute remise à zéro **des tests** (« Quitter le test », « Remettre à zéro → recette », « Arrêter et remettre à zéro ») | **deux boutons Oui / Non**, choisis aux flèches, et c'est tout ; aucun mot à taper. Le mot à taper (nom du cluster) reste pour « réinstaller la plateforme » et « tout effacer », qui détruisent bien plus que des données de test | *« effacer les données de test, on sélectionne avec les flèches 2 boutons oui ou non, et c'est tout »* |
| 30 | Rendre la place au Mac en quittant un test (point C1) | **option a** : « Quitter le test », toute remise à zéro des tests et Arrêter **rendent la place** au Mac (comme aujourd'hui pour la remise à zéro, D10) ; la fin d'un test « 5 min après » (sans remise à zéro) ne la rend pas. Rendre la place n'efface rien et ne cache rien : la plateforme reste aussi observable | *« ‹ rendre la place n'efface rien et ne cache rien : la plateforme reste exactement aussi observable. Seule la place que la VM a déjà libérée revient au Mac. › ok c'est ce que je veux »* |
| 31 | Commande tapée dans un terminal sur un cluster arrêté (point C2) | **option a** : toute commande **qui agit** (vérifier, ajouter un projet, lancer un test, sauvegarder ou restaurer Forgejo…), depuis la console **ou** un terminal, démarre le cluster en l'annonçant ; les lectures d'état ne le démarrent jamais | *« C2 : a »* |
| 32 | Mise à jour d'une installation existante (aucun état encore enregistré) | même règle que la décision 23 : **en Production avant la mise à jour → Production après** ; **en test ou en pause → Pause**. L'état d'avant se déduit de ce qui existe aujourd'hui (§5.4) | *« Si elle était en production oui, elle reste en production après la mise à jour. Si elle était en test ou en pause, elle reprend en pause. Là encore je l'ai déjà dit »* |
| 33 | Navigation dans la console : **aux flèches, validation par Entrée** ; pas de raccourci clavier dédié pour « Quitter le test » (c'est un bouton qu'on atteint aux flèches) ; `q` garde son rôle : fermer la console | *« je ne veux pas forcément de raccourci pour ça (…) Moi ce que je veux, c'est naviguer avec des flèches dans la console et valider ce que je veux valider directement »* |
| 34 | Délai maximal pour arrêter un passage de Renovate pendant une remise à zéro des tests | **60 s** (d'ordinaire l'arrêt prend ≈ 30 s ; les 60 s ne servent que si une machine virtuelle répond mal) | *« 60 »* |
| 35 | Seuil de mémoire de l'essai à blanc de Renovate (verdict go/no-go) | **reste 3,5 Gio** ; réexaminé avec le pic réellement mesuré après le passage de la base de failles en mémoire | *« ok avec toi »* |
| 36 | Arrêter quand le cluster ne répond plus alors que ses machines tournent | **Arrêter attend** (arrêt propre : il attend que le cluster réponde pour arrêter d'abord les services qui gardent des données) ; **un geste à part, qui n'attend pas** (« kill ») éteint les machines virtuelles tout de suite, sans arrêt propre, comme une coupure | *« fais arrêter qui attend et kill qui n'attend pas »* |
| 37 | Gestes longs lancés depuis la console (Démarrer, Arrêter, Arrêter et remettre à zéro, Quitter le test, remises à zéro) | **dans le terminal** : la console rend la main au script le temps du geste (sortie visible, mot de passe du Mac tapé normalement), puis « Entrée pour revenir » | *« terminal »* |
| 38 | Textes de la console non donnés par la spécification (plan d'implémentation §6.10, question 3) ; **Non** surligné par défaut sur toute question Oui/Non | **acceptés** | *« ok »* |
| 39 | « Lancer un passage de Renovate maintenant » (`./acceptance_mca.sh renovate run`) pendant la Pause | **refusée** : « plateforme en pause : passez en Production, ou lancez un test » ; rien ne bouge | *« 5. a, refuser »* |
| 40 | Test arrêté avant sa fin, temps accéléré en route : une étape plante, Ctrl+C, ou « Non » à une question qui arrête le test | **comme une fin normale** dans les trois cas : la console affiche la cause et propose « Quitter le test » ou « Rester pour regarder » ; sans rien faire, Pause 5 min après | *« OK pour tes recommandations »* |

## 1. Ce qui existe aujourd'hui [vérifié le 27/10/2026]
| Besoin | Existe ? | Dans la console ? |
|---|---|---|
| Démarrer le cluster arrêté | **en partie** : `resume-and-update-kiac-ips.sh` (moteur `container`, `kiac resume cluster`, contexte, API, passerelle, `/etc/hosts`, contrôle de Forgejo), écrit pour l'après-redémarrage du Mac | oui, sous le nom « reprise-ips », parmi **55 commandes** |
| Arrêter le cluster | **non** (kiac n'arrête que nœud par nœud : `kiac stop node`, déjà utilisé par le Day-0) | non |
| Remettre à zéro | oui, `reset_mca.sh acceptance|platform|all` | oui, 3 lignes parmi les 55 |
| Rendre la place au Mac | oui, `--trim-nodes` | oui |
| Tempo rapide des tests | oui ; posé d'office par la console au début d'un test | oui |

**Les trois niveaux de remise à zéro** (un seul script, trois commandes séparées) :
| Niveau | Ce qui est effacé | Ce qui est gardé | Durée | Confirmation |
|---|---|---|---|---|
| `recette` — « Remettre les tests à zéro » | projets de démonstration (dépôt, PR, pipelines, analyses, production de démonstration), historique de test de `demo-app` (dépôt recréé avec le même code), preuves, comptes de test, pannes simulées, tempo rapide | l'installation, les images, la production de `demo-app` | 2 à 5 min | aujourd'hui : taper `recette` ; dans la console après T77 : Oui / Non (décision 29) |
| `plateforme` — « Réinstaller la plateforme » | **tout le cluster** (VM, données de Forgejo, SonarQube, Argo CD…), puis réinstallation à partir des images déjà sur le Mac | les images (`offline-images/`) : rien n'est retéléchargé | 1 à 2 h, avec un geste dans le navigateur (jeton Woodpecker) | taper le nom du cluster |
| `tout` — « Tout effacer » | le cluster **et** les images **et** leur cache : rien ne reste | rien | quelques minutes ; réinstaller ensuite demande Internet et plusieurs heures (script 1, puis `plateforme`) | taper le nom du cluster |

Mesures utiles : les VM prennent au Mac **≈ 21,7 Go de mémoire** (worker-1 18,1 Go, control-plane 3,6 Go) ; seul leur arrêt la libère.
L'IA locale oMLX (sur le Mac, hors cluster) : `omlx-server` ≈ 2,9 Go au repos (plus pendant une réparation) ; non gérée par la plateforme (décision 26).

## 2. Accueil de la console
```
MCA — plateforme : EN PAUSE depuis 2 h (aucune mise à jour de sécurité) · Mac : 254 Go libres
         (ou : EN PRODUCTION depuis 3 h · EN TEST (Quick Start, chapitre 4) · ARRÊTÉE depuis 2 j, mémoire libérée)

  Plateforme
    ▸ Démarrer                  rallume le cluster arrêté et le met en pause (5 à 8 min ; ensuite : durée de la dernière fois)
    ▸ Production                fonctionnement normal : mises à jour de sécurité, CI, déploiements (quelques secondes depuis la pause)
    ▸ Pause                     plus aucun travail automatique ; tout reste allumé, prêt à repartir
    ▸ Arrêter                   éteint le cluster, rend la mémoire et la place disque au Mac ; rien n'est effacé
    ▸ Arrêter et remettre à zéro  remet les tests à zéro, puis éteint le cluster ; au prochain Démarrer, tout est propre
    ▸ Vérifier                  contrôle complet, verdict vert ou rouge
    ▸ Remettre à zéro…          trois niveaux : les tests · réinstaller la plateforme · tout effacer
  Tests
    ▸ Quick Start et scénarios de recette (écran actuel)
  Toutes les commandes          les 55 commandes, pour l'expert (écran actuel)
  Quitter
```
- La ligne d'état vient d'un relevé rapide quand le cluster répond, sinon du fichier d'état du Mac (§5.4). Ce relevé, à l'ouverture
  de la console comme ensuite, **ne démarre jamais le cluster** : ouvrir la console sur une plateforme arrêtée affiche « ARRÊTÉE » et
  rien d'autre (décision 1 ; seules les commandes qui agissent démarrent le cluster, §4 étape 6).
- Seuls les gestes possibles depuis l'état courant sont actifs (« Démarrer » quand elle est arrêtée, « Pause » quand elle est en
  production, etc. ; tableau des passages au §5).
- **Chaque geste ouvre un panneau** : ce qui va se passer, combien de temps, ce qu'on perd ou pas, puis une confirmation. Démarrer,
  Arrêter, Arrêter et remettre à zéro, Vérifier : Oui/Non. Remettre à zéro : choix du niveau, puis Oui/Non pour les tests
  (décision 29), nom du cluster à taper pour réinstaller la plateforme ou tout effacer (D17).

Texte des panneaux (proposition) :
- **Démarrer** : « Rallume le cluster MCA : les deux machines virtuelles, puis Forgejo, la CI, SonarQube, Argo CD et le
  contrôleur, puis met la plateforme en Pause (décision 18 ; en Production si elle y était avant une coupure, décision 23). Durée : environ N min
  (dernière fois : 6 min 10 ; la toute première fois, faute de mesure : « 5 à 8 min »). Si l'adresse du cluster a changé, le mot de passe du Mac sera
  demandé pour mettre à jour /etc/hosts. À la fin : contrôle vert ou rouge. Rien n'est effacé ni modifié. »
- **Arrêter** : « Éteint le cluster MCA, tout de suite. Le travail en cours est coupé (un passage de Renovate, un pipeline, une
  mise en production, une réparation par l'IA : le panneau dit lesquels) ; **la plateforme le relance d'elle-même au retour en
  Production**. Les services qui gardent des données sont arrêtés proprement, la place disque en trop est rendue au Mac (≈ 64 Go
  aujourd'hui), puis les deux machines virtuelles s'arrêtent : ≈ 22 Go de mémoire rendus au Mac. Pendant l'arrêt : plus de mises à jour
  de sécurité, plus d'accès à Forgejo, à la CI ni aux applications. Rien n'est effacé ; « Démarrer » reprend tout. Durée : 1 à 3 min.
  L'IA locale (oMLX, ≈ 3 Go) n'est pas touchée : quittez-la à la main si vous voulez aussi cette mémoire. » Oui/Non.
- **Arrêter et remettre à zéro** : « Remet les tests à zéro (projets de démonstration retirés, `demo-app` à neuf, preuves et comptes de
  test effacés, pannes simulées levées, tempo normal : environ N min, dernière fois : 3 min 20), puis éteint le cluster comme
  Arrêter. La production de `demo-app` et l'installation sont gardées. Au prochain Démarrer, la plateforme repart en Pause, sans
  aucun reste de test. Durée totale : environ N + 2 min. » Confirmation : **Oui / Non** (décision 29). Pendant un test, Arrêter
  fait déjà la même chose (décision 12).
- **Remettre à zéro** : le tableau des trois niveaux ci-dessus, niveau par niveau.
- **Vérifier** : « Contrôle complet de la plateforme, sans rien modifier (≈ 1 min). »

## 3. Arrêter (nouveau script, porte d'entrée unique pour la console et la ligne de commande)
1. **Si un test est en cours** (test non terminé, retenue de démonstration posée), ou pour **« Arrêter et remettre à zéro »** : le
   panneau le dit ; confirmer revient à **quitter le test** (§5 : recette remise à zéro, tempo normal), puis l'arrêt continue
   (décisions 12 et 28).
2. **Tout travail automatique coupé, sans attendre** (décision 25) : Renovate suspendu et son passage en cours arrêté (son Job
   supprimé, comme pour la remise à zéro, D18 étendu à Arrêter) ; contrôleur en pause (comme le geste Pause, §5.2). Ce qui tournait
   s'arrête avec les machines, et **la plateforme le relance d'elle-même au retour en Production**, avec ce qui existe déjà
   (vérifié dans le code) :
   - une **réparation par l'IA** coupée : le contrôleur voit que la réparation s'est terminée sans rapport, ne compte pas la tentative
     et la relance quelques minutes plus tard ;
   - un **pipeline** coupé : l'étape interrompue sort avec un code « arrêt technique » (137 ou 143), classé comme panne technique et
     non comme une erreur de code : le contrôleur relance le pipeline, sans demander de réparation à l'IA ;
   - une **mise en production** coupée : reprise là où elle en était (`reconcile_merges` reprend une tâche « validée » ou « fusionnée »
     dont le déploiement n'est pas fini) ; Argo CD remet de lui-même l'application dans l'état voulu au redémarrage ;
   - un **passage de Renovate** : le suivant refait le travail.
   Seule conséquence : chaque coupure compte comme une « panne technique » de la PR concernée, et une PR qui en cumule trois (coupures
   ou vraies pannes) est confiée à un humain. Il faudrait donc trois Arrêter pendant le travail sur la même PR : on l'accepte, sans
   modifier le contrôleur. Reste à prouver en réel (lot L4) : un arrêt pendant une réparation, un pipeline, et le contrôle de santé qui
   suit un déploiement.
3. **Arrêt propre des services qui gardent des données**, dans cet ordre : contrôleur (son fichier d'état), Woodpecker (agent puis
   serveur : sa base SQLite), SonarQube, PostgreSQL de SonarQube, Forgejo. Nombre d'instances mis à 0 et **mémorisé**, attente de
   l'arrêt de chacun. Argo CD remettrait aussitôt SonarQube et Woodpecker en route (réparation automatique des applications
   `sonarqube-app`, `sonarqube-resources`, `woodpecker-app`, `woodpecker-mca-agent`) : cette réparation automatique est d'abord
   suspendue, sa valeur mémorisée, comme le fait déjà la panne simulée « sonar » du kit de recette. Forgejo et le contrôleur ne sont
   pas pilotés par Argo CD.
4. **Place disque rendue au Mac** (`fstrim` sur chaque nœud, comme `--trim-nodes`) ; le panneau de fin dit combien (« 64 Go rendus »).
   Si ce rendu échoue (pod privilégié refusé, nœud qui ne répond pas), l'arrêt **continue** et le message final le dit (« place non
   rendue : `--trim-nodes` au prochain démarrage »).
5. **État noté** (§5.4) : dans le cluster (état « Arrêtée par Arrêter ») et dans le fichier d'état du Mac (dans le dossier du projet,
   ignoré par git) : « arrêtée le … à …, par Arrêter », services arrêtés à l'étape 3 et leurs valeurs mémorisées, durée du dernier
   démarrage. Le cluster arrêté ne peut plus rien dire : la console et les scripts lisent ce fichier.
6. **Arrêt des deux VM, l'une juste après l'autre**, worker d'abord (`kiac stop node … --name mca-cluster`, comme le Day-0 le fait
   déjà). Pas de pause entre les deux : un nœud arrêté depuis 5 min voit ses pods évincés, et comme leurs volumes sont liés à ce
   nœud, ils resteraient « en cours d'arrêt » jusqu'au Démarrer. Les services Apple `container` restent (≈ 65 Mo) : les arrêter ne
   rendrait presque rien et arrêterait aussi l'outil de construction des images.
7. **IA locale** : non touchée (décision 26).
8. Message final : mémoire et place disque rendues, « Démarrer » pour reprendre.

## 4. Démarrer (`resume-and-update-kiac-ips.sh` complété)
1. Moteur `container` démarré si besoin ; VM relancées (`kiac resume cluster`) ; contexte `mca-cluster-context` rétabli ; attente de l'API.
   L'IA locale n'est pas relancée (décision 26) : si elle ne répond pas, le contrôle de fin le dit (« IA locale arrêtée : les
   réparations attendront qu'elle soit relancée »).
2. **Adresse** : seul `/etc/hosts` du Mac dépend de l'adresse des VM (dans les nœuds et les pods, tout passe par l'adresse interne
   de la passerelle, qui ne change pas). Si elle a changé : explication, puis mot de passe du Mac (décision 4).
3. **Services remis en route** (ceux de l'étape 3 d'Arrêter, dans l'ordre inverse : Forgejo, PostgreSQL de SonarQube, SonarQube,
   Woodpecker, contrôleur, avec les nombres d'instances mémorisés), puis réparation automatique d'Argo CD rétablie à sa valeur
   mémorisée ; attente qu'ils soient prêts (SonarQube : 2 à 3 min) ; pièges connus traités (pod de StatefulSet jamais prêt recréé,
   filtrage réseau en retard de quelques secondes). Après une coupure (pas d'Arrêter), rien n'avait été mis à 0 : il n'y a rien à
   remettre, seulement à attendre.
4. **État d'arrivée** (lu dans le cluster, §5.4) : Pause (décision 18) ; après une coupure (pas un Arrêter) survenue en Production :
   Production, et le message le dit (décision 23). Démarré par un test : directement en Test. Après une coupure survenue **pendant un
   test** : Pause (décision 23), tempo normal remis, retenue de démonstration levée, **projets de test laissés en place** (rien n'est
   effacé sans geste, comme à la fin d'un test, décision 13) ; la console le signale à l'ouverture (« un test a été coupé le … :
   Remettre les tests à zéro ? »).
   **Au passage en Production** (depuis Pause, ou d'office après une coupure en Production) : reprise de ce qu'Arrêter a coupé
   (§3 étape 2 : la plateforme relance d'elle-même pipelines, mises en production et réparations) ; un passage de Renovate **lancé
   aussitôt**, pas de rattrapage des passages manqués ; le témoin « Renovate ne passe plus » repart de cet instant (sans quoi il
   alerterait tout de suite après une longue Pause) ; si la base de failles a plus de 12 h, le message prévient que l'avertissement
   « base de failles ancienne » disparaîtra avec ce premier passage.
5. **Contrôle go/no-go** (nœuds, Forgejo par `http://forgejo.local`, Argo CD, contrôleur, `/etc/hosts` aligné, aucun pod resté « en cours
   d'arrêt ») ; durée notée dans le fichier d'état (elle sert au « environ N min » des messages).
6. **Démarrage annoncé par les commandes** (décisions 3 et 31) : toute commande **qui agit** et a besoin du cluster, lancée depuis la
   console **ou un terminal** (Vérifier, ajouter un projet, lancer un test, sauvegarde ou restauration de Forgejo, commandes de l'écran
   « Toutes les commandes », mêmes commandes tapées dans un terminal) et le trouve
   arrêté écrit « cluster arrêté : je le démarre (environ N min) », lance Démarrer, puis continue. Si Démarrer échoue, la commande
   s'arrête avec la raison. Les lectures d'état (accueil et relevés de la console, `./platform_mca.sh status`, `./acceptance_mca.sh
   status`, `./pace_mca.sh status`) ne démarrent **jamais** le cluster : elles disent « arrêtée ».
7. Après un redémarrage du Mac, les VM sont arrêtées sans être passées par Arrêter : la console affiche « arrêtée (Mac redémarré ?) »
   et Démarrer s'applique de la même façon. Sans cluster du tout (après `tout` ou `--destroy`) : « aucun cluster : installer d'abord ».

## 5. Les quatre états de la plateforme et les passages de l'un à l'autre
| État | Ce qui tourne | Qui y met la plateforme | Ressources prises au Mac | Ce qu'on voit |
|---|---|---|---|---|
| **Arrêtée** | rien (VM éteintes) | Arrêter, Arrêter et remettre à zéro | ≈ 65 Mo (services `container`) ; l'IA locale reste allumée tant que vous ne la quittez pas | « ARRÊTÉE depuis 2 j » |
| **Pause** | VM et services allumés (Forgejo, CI, SonarQube, Argo CD, applications en production servies) ; **aucun travail automatique** (Renovate arrêté, contrôleur sans aucune action : ni fusion, ni déploiement, ni réparation, ni scan, ni rappel) | la fin d'un test (quitté, interrompu, ou 5 min après sa fin), le geste « Pause », Démarrer, la fin d'installation (jamais la fermeture de la console, décision 24) | ≈ 21,7 Go de mémoire ; processeur presque au repos ; **presque plus d'écriture disque** (≈ 2,4 Mo par 5 min, soit ≈ 0,7 Go par jour : Forgejo, SonarQube, Argo CD, K3s) ; aucun accès Internet | « EN PAUSE depuis 2 h — aucune mise à jour de sécurité » |
| **Production** | fonctionnement normal au tempo normal (Renovate toutes les 15 min, réparations, fusions, déploiements, scans) | **seulement** le geste « Production » (jamais implicite, décision 8) | ≈ 21,7 Go ; le disque regrossit lentement (§6), rendu à chaque Arrêter | « EN PRODUCTION depuis 3 h » |
| **Test** | fonctionnement normal au **tempo rapide**, plus la retenue de démonstration en pas à pas (D21) | **le lancement d'un test**, tout seul (décision 9) | ≈ 21,7 Go ; écrit beaucoup sur le disque | « EN TEST (Quick Start, chapitre 4) » |

**Passages** (tout passage passe par un panneau qui dit ce qui va se passer et combien de temps, sauf l'entrée en Test, qui est le
lancement même du test) :
| Depuis \ vers | Arrêtée | Pause | Production | Test |
|---|---|---|---|---|
| **Arrêtée** | — | Démarrer (décision 18) | Démarrer puis Production ; après une coupure en Production : Démarrer suffit (décision 23) | lancer un test : « cluster arrêté : je le démarre (environ N min) », puis test |
| **Pause** | Arrêter ; Arrêter et remettre à zéro | — | Production (quelques secondes) | lancer un test (moins d'une minute pour poser le tempo rapide, puis la remise à zéro de la recette, qui annonce sa durée) |
| **Production** | Arrêter ; Arrêter et remettre à zéro | Pause | — | lancer un test, **après l'avertissement** « la production sera suspendue » (décision 19) |
| **Test** | Arrêter, ou Arrêter et remettre à zéro (les deux : quitter le test, puis arrêter) | Quitter le test ; interruption ; 5 min après la fin du test (console ouverte ou fermée) ; remise à zéro manuelle de la recette | — (fin d'un test : toujours Pause, décision 19) | — |

### 5.1 « Quitter le test » et remise à zéro de la recette
- **« Quitter le test »** (décisions 10, 14 et 33) : sur l'écran de chaque test, un bouton toujours visible, atteint aux flèches et validé
  par Entrée (pas de raccourci dédié), confirmé par
  Oui/Non. Il arrête le test en cours (commande interrompue, retenue de démonstration levée), **remet la recette à zéro** (projets de
  démonstration retirés, `demo-app` à neuf, preuves et comptes de test effacés, pannes simulées levées), remet le tempo normal, puis
  met la plateforme **en Pause**. Il remplace la question actuelle « Remettre en état maintenant ? » (`mca/console/deroule.py:58`).
- **Fin normale d'un test** (décision 13) : l'écran propose « Quitter le test » ou « Rester pour regarder ». Si l'on reste (ou si l'on
  ferme la console), le test se termine de lui-même **5 min après sa fin** : la plateforme passe en **Pause**, les projets de
  démonstration restent visibles dans Forgejo, la CI et SonarQube jusqu'au test suivant ou jusqu'à une remise à zéro. Un nouveau
  test lancé dans ces 5 min repart sans attendre. Fermer la console pendant ces 5 min **ne change rien** (décision 24).
  Comme la console peut être fermée, cette fin programmée est tenue par un **petit processus
  détaché de la console** (il survit à sa fermeture ; journal dans `/tmp/mca-console/`), lancé par elle à la fin du test, et
  signalé par `./acceptance_mca.sh status` (« fin du test programmée à 15 h 42 »). Le contrôleur ne peut pas le faire lui-même :
  remettre le tempo normal le redémarre.
- **Remise à zéro manuelle de la recette** (accueil → Remettre à zéro → recette ; décision 15) : met fin au test comme « Quitter le
  test », puis Pause.
- **La remise à zéro annonce sa durée** (décision 15) : elle a lieu au début de chaque test et à chaque « Quitter le test » ; avant de
  commencer, la console écrit « Remise à zéro de la recette : environ N min (dernière fois : 3 min 20) — projets de test retirés,
  demo-app recréé, preuves effacées », puis coche les sous-étapes au fur et à mesure (ce que fait déjà le chapitre 1 du Quick Start,
  T76). D18 = B la raccourcit (plus d'attente d'un passage de Renovate).

### 5.2 Pause (proposition, décision 16)
- **Ce qui s'arrête** : Renovate (plus de passage) ; le contrôleur reste en vie et répond à la console et à `--verify`, mais
  n'entreprend plus rien de lui-même (ni reprise, ni relance, ni réparation, ni fusion, ni mise en production, ni scan, ni rappel, ni
  maintenance du lockfile). Le tempo posé est le tempo normal.
- **Ce qui reste** : les VM, Forgejo, la CI, SonarQube, Argo CD, les applications déjà en production (toujours servies), l'IA locale.
  On peut tout regarder. Un développeur peut encore pousser du code ; **ses pipelines attendent** (décision 27 : « en attente
  d'approbation » dans Woodpecker, comme pendant un test pas à pas ; la PR reçoit « plateforme en pause depuis … ») et partent au
  passage en Production ou en Test ; rien n'est construit, fusionné ni déployé tant que dure la Pause.
- **Ce qui était déjà lancé** au moment d'entrer en Pause (un pipeline, une mise en production) va à son terme : le cluster reste
  allumé, il n'y a aucune raison de le couper ; seul ce qui n'a pas commencé attend.
- **Place disque** (décisions 21 et 30) : rendue au Mac par « Quitter le test », par toute remise à zéro des tests et par Arrêter ; pas
  par la fin d'un test « 5 min après » ni par le geste Pause. Rendre la place n'efface rien et ne cache rien : la plateforme reste aussi
  observable.
- **Pour en sortir** : quelques secondes vers Production, moins d'une minute vers Test (puis la remise à zéro de la recette) : rien à
  rallumer, contre 5 à 8 min pour Démarrer.
- **Signalée partout** : ligne d'état de la console ; `--verify` donne un **avertissement** (pas un échec) « plateforme en pause depuis
  2 h : aucune mise à jour de sécurité n'est appliquée » ; le témoin « Renovate ne passe plus » du contrôleur ne lève pas d'alerte
  pendant une Pause voulue (un passage **en échec** reste une alerte).
- **Comment la Pause est réalisée** : c'est la retenue de démonstration du Quick Start pas à pas (D21), étendue plutôt que doublée.
  Elle ferme déjà les portes « réparation », « fusion » et « scan », y compris quand la fin d'un pipeline appelle le contrôleur
  directement (la fusion attend, la réparation reste en file), épargne les préproductions des PR qui attendent, et `--verify` et le
  témoin de Renovate la connaissent. Trois écarts : la Pause vaut pour **toute la plateforme** (pas un projet), **n'expire pas**
  (la retenue est levée d'office après 30 min) et est **permise au tempo normal** (la retenue ne l'est qu'en tempo rapide). En plus :
  Renovate suspendu, rappels et maintenance du lockfile arrêtés, relance des pipelines perdus et délais d'attente des rebases figés.
- **Day-0, `--add-project`, `--reload-controller`** : ils gardent l'état (Pause réappliquée après eux), comme ils gardent déjà le tempo
  rapide (T25). Aujourd'hui, la validation d'un projet (fin de `--finalize` et de `--add-project`) **réactive Renovate d'office**, sauf
  pendant une retenue de démonstration : elle devra aussi le laisser suspendu en Pause.
- **Fin d'installation en Pause (décision 22) : ce qui change pour l'exploitant.** Aujourd'hui, la première mise en production de
  `demo-app` arrive toute seule « dans le quart d'heure » après l'installation, par la PR de sécurité de Renovate. En Pause, elle
  n'arrive qu'après le geste « Production » (ou au premier test). À reprendre dans la réalisation : message de fin du Day-0 et de la
  remise à zéro « plateforme », `--verify` juste après l'installation (avertissement « en pause » attendu, pas un échec), Quick Start
  du manuel d'administration, scénarios d'installation et de première CI du plan de recette (§8).
- **Différence avec la retenue de démonstration (D21)** : la retenue ne concerne que les projets de test, pendant un test en pas à
  pas ; la Pause concerne toute la plateforme, hors test.

### 5.3 Fermer la console
**La console n'est qu'une interface : la fermer ne change jamais rien** (décision 24), quel que soit l'état (Arrêtée, Pause,
Production, Test).
- **Pendant un test** : `q` demande seulement « Fermer la console ? Le test reste en cours ; vous pourrez le quitter à la prochaine
  ouverture. » La commande que la console suivait à cet instant s'arrête avec sa fenêtre (comme aujourd'hui), mais la plateforme
  reste en Test (tempo rapide, retenue de démonstration, projets de test) : rien n'est quitté ni remis à zéro. Aujourd'hui, quitter
  le suivi d'un test lève la retenue et pose la question « Remettre en état maintenant ? » (`mca/console/deroule.py`, `_arreter`) :
  à retirer pour la fermeture de la console (lot L5) ; ces gestes restent ceux de « Quitter le test ».
- **Dans les 5 min qui suivent la fin d'un test** : la fin programmée suit son cours (Pause 5 min après la fin, projets laissés
  visibles, décision 13).
- **À la réouverture**, un test resté en cours est signalé : « un test est resté en cours depuis … : Quitter le test ? » (décision 20).
  `--verify` le signale aussi (« EN TEST depuis 6 h, aucune console ouverte »). La retenue de démonstration, elle, se lève d'office
  après 30 min sans action (comportement actuel, D21).

### 5.4 Où la plateforme garde son état
- **Dans le cluster** (source de vérité) : une ConfigMap de `mca-system` (nom proposé : `mca-plateforme-etat`) qui dit Pause,
  Production ou Test, depuis quand, et par quel geste. Écrite à chaque passage d'état. Les VM sont arrêtées, pas détruites : elle
  survit à Arrêter comme à une coupure. C'est elle qui permet la décision 23 (« coupure en Production → Production ») : une coupure
  ne passe pas par Arrêter, l'état d'avant doit donc être lu dans le cluster. Day-0, `--add-project` et `--reload-controller` la
  lisent pour garder l'état, comme ils lisent déjà la retenue de démonstration.
- **Sur le Mac** (fichier d'état du §3, étape 5) : une copie pour afficher « ARRÊTÉE depuis 2 j » sans cluster, et pour distinguer
  « arrêtée par Arrêter » (fichier présent et plus récent que le dernier état du cluster) d'une coupure (« arrêtée (Mac redémarré ?) »).
- **Mise à jour d'une installation existante** (aucun état enregistré, décision 32) : l'état d'avant se déduit de ce qui existe
  aujourd'hui. Tempo rapide actif (ConfigMap `mca-recette-accelere`, ou `/healthz` `accelerated`) ou retenue de démonstration posée
  → c'était un test → **Pause**. CronJob Renovate suspendu sans panne simulée ni retenue (plateforme mise à l'arrêt à la main) →
  **Pause**. Sinon (Renovate actif, tempo normal) → **Production**. L'état ainsi déduit est écrit dans la ConfigMap et annoncé
  (« état d'avant la mise à jour : production → reprise en production »).
- `./platform_mca.sh status` (remarque 1 du §10) lit l'une ou l'autre ; il est livré dès le lot L3, la console s'appuie dessus.

## 6. Base de failles de Renovate en mémoire (option M)
- Le dossier de travail de la base (`osv-work`) passe en mémoire ; limite de mémoire du pod Renovate de 4 à 5 Gio.
- Effet attendu : bien plus grand que prévu au départ, parce que Renovate recharge et réécrit la base **pour chaque dépôt** (§11) :
  ≈ 0,07 Go écrits par passage au lieu de 1,23 (1 dépôt) ou 1,77 (2 dépôts), et ce chiffre ne grandit plus avec le nombre de projets.
- **Mémoire** : ce dossier en mémoire compte dans la limite du pod. Pic attendu ≈ 1 Gio (la copie, 574 Mio, plus le plus gros fichier,
  394 Mo, en double le temps de sa réécriture), à ajouter à la mémoire de Renovate lui-même (jusqu'à 3 Gio de tas, plus le reste du
  processus) : 5 Gio est juste mais devrait suffire (`worker-1` : 15,7 Gio allouables (16493616Ki), 2 824 Mi demandés et ≈ 7,3 Gio utilisés au repos le 27/10 ; une demande de 5 Gio tient). **Mesuré le 27/10 (L2, passage à 2 dépôts) : pic de mémoire du conteneur 3,24 Gio (`memory.current`), 3,37 Gio (`memory.peak`), dossier en mémoire 561 Mio sur 1500Mi.** Le volume reçoit
  une **taille plafond** (≈ 1,5 Gio) pour qu'un dépassement donne un message lisible plutôt qu'un arrêt du pod sans explication ; le
  dossier est vidé de ses fichiers temporaires avant la copie. La preuve de L2 **mesure le pic de mémoire** avec 2 dépôts : s'il laisse
  moins de 0,5 Gio de marge sous 5 Gio, l'agent s'arrête et vous le dit avant d'aller plus loin (monter à 6 Gio, ou réduire le tas de
  Renovate, change le dimensionnement décidé en D01).
- **Nouvelle façon d'échouer** : un passage qui manque de mémoire échoue (code 137), là où il écrivait sur le disque avant. Le témoin
  « Renovate » le signale, c'est voulu ; l'essai à blanc `--renovate-preflight` (D08) est rejoué après le changement.
- `--verify` continue d'alerter au-delà de 50 Go de place à rendre.

## 7. Remise à zéro de la recette : arrêter le passage de Renovate (D18 = B)
Au début et à la fin d'une remise à zéro de la recette (et au retrait d'un projet de recette), au lieu d'attendre jusqu'à 3 min la fin du
passage de Renovate en cours : Renovate suspendu, le passage en cours arrêté (son Job supprimé, sans laisser d'échec que `--verify`
signalerait) ; message « passage de Renovate arrêté pour démarrer tout de suite ; le prochain passage reprendra son travail ».
Dans le kit de recette, et à Arrêter (décision 25) ; jamais en cours de fonctionnement normal.
**Précision** : la suppression du Job **attend la disparition de son pod** (une trentaine de secondes au plus), au lieu de rendre la
main aussitôt (`--wait=false`, envisagé dans la fiche D18) : sans cela, Renovate continuerait quelques secondes à écrire dans Forgejo
pendant que la remise à zéro y supprime et recrée `demo-app`. L'attente passe ainsi de 3 min au plus à 30 s au plus.

## 8. Réalisation (après le feu vert) : lots, preuves, documents
| Lot | Contenu | Preuves petites et rapides | Preuve réelle |
|---|---|---|---|
| L1 | D18 = B (`acceptance_mca.sh`), suppression du Job qui attend la disparition de son pod (§7) | `test_recette_helpers.sh` (faux `kubectl`) | une remise à zéro pendant un passage de Renovate |
| L2 | Base de failles en mémoire (M), taille plafond du volume (§6) | génération des manifestes (`test_day0_generation.sh`) | écriture d'un passage **sans nouvelle base téléchargée**, avec 2 dépôts (compteurs du kubelet, comme dans `SPACE_BUG.md`) ; **pic de mémoire** du pod mesuré ; `--renovate-preflight` vert |
| L3 | État de la plateforme et **Pause** côté plateforme : état dans le cluster et sur le Mac (§5.4), `./platform_mca.sh` (`pause`, `production`, `etat`), retenue étendue à toute la plateforme (§5.2), Renovate suspendu, témoin et `--verify` (avertissement « en pause »), état gardé par Day-0 / `--add-project` / `--reload-controller`, fin d'installation en Pause, passage en Production (passage de Renovate immédiat, témoin remis à zéro) | tests du contrôleur, tests shell (faux `kubectl`), génération des manifestes (CronJob suspendu en fin d'installation) | Pause puis Production sur le cluster de test : en Pause, aucun passage de Renovate, aucune fusion ni réparation pendant 20 min, `--verify` vert avec l'avertissement ; en Production, passage immédiat et aucune fausse alerte du témoin |
| L4 | Arrêter, **Arrêter et remettre à zéro**, Démarrer (scripts, fichier d'état, réparation automatique d'Argo CD suspendue puis rétablie, démarrage annoncé par toute commande qui agit, console ou terminal (décision 31) ; ancien libellé : démarrage annoncé par les gestes)  | tests du contrôleur existants (réparation terminée sans rapport relancée ; étape sortie en 137/143 classée panne technique, pipeline relancé sans réparation) ; tests shell avec faux `kubectl`/`kiac`/`container`/`sudo`, dont l'ordre des étapes, la reprise des services, l'adresse changée ou non, le rendu de place qui échoue sans bloquer l'arrêt | **trois cycles Arrêter → Démarrer de suite** sur le cluster de test, chacun suivi de `--verify` vert et d'une mise à jour qui va jusqu'en production ; après chaque Démarrer : base de failles gardée toujours là, tâches du contrôleur intactes, liste des pipelines Woodpecker lisible, aucun pod resté « en cours d'arrêt », réparation automatique rétablie sur les quatre applications ; un des trois cycles lancé **pendant** un passage de Renovate, un pipeline ou une réparation, repris au retour en Production ; un « Arrêter et remettre à zéro » suivi d'un Démarrer sans reste de test ; durée, mémoire rendue (`ps`), place rendue (`df`) et adresse notées |
| L5 | Console : accueil, panneaux (Oui/Non aux flèches pour toute remise à zéro des tests, la console transmettant alors la confirmation au script : décision 29), ligne d'état, « Quitter le test », fin du test 5 min après (processus détaché, §5.1), avertissement avant un test lancé depuis la Production, fermeture de la console qui ne change rien (§5.3), test resté en cours ou coupé signalé à l'ouverture, durée annoncée de la remise à zéro ; `./acceptance_mca.sh quit` (§10) | tests du noyau et tests d'écran | essai à l'écran par l'utilisateur |

Ordre : L1, L2 (indépendants, L2 d'abord : c'est lui qui règle la place disque), puis L3, L4 (Arrêter s'appuie sur la Pause), L5
(la console s'appuie sur `./platform_mca.sh status`). Chaque lot a sa preuve réelle avant le suivant.

Les essais réels de L4 éteignent le cluster de test quelques minutes chacun. Si l'adresse des VM change, il faudra votre mot de passe
du Mac ; et le rendu de place (pod privilégié) est parfois refusé à l'agent par le système d'autorisation : ces deux gestes pourraient
vous revenir pendant les essais.

**Documents à mettre à jour avec la réalisation** (pas avant, pour ne pas décrire ce qui n'existe pas) : `ALL_COMMANDS.md` (nouvelles
commandes, §3 Démarrer, remise à zéro), `MANUEL_ADMINISTRATEUR.md` (règles de gestion : production explicite, Arrêter/Démarrer,
place disque ; §5.1 reprise ; **Quick Start** : « installée en pause : Production pour la mettre en service, ou lancez un test »),
`AIDE_MEMOIRE_COMMANDES.md`, `USER_ACCEPTANCE_TEST_PLAN.md` (démarrage avant une campagne ; **scénarios d'installation et de première
CI** : la première PR de Renovate n'arrive qu'après « Production » ou au premier test), `CONSOLE_UAT_USER_FRIENDLY.md`,
`CLI_PLAN_REALISATION.md` (accueil), `AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md` (commandes de l'agent), `readme_mca.md`
(inventaire), `ARCHITECTURE_ET_DECISIONS.md` (mémoire de Renovate 4 → 5 Gio, §2.1, R8 et D01 : **avec le lot L2**), `AGENTS.md` §4 et §5.

## 9. Points à clarifier avant l'implémentation
Réglés le 27/10 : décisions 1 à 38 du §0 (questions nées des relectures croisées : décisions 24 à 29 ; points de cohérence : 30 et 31 ; mise à jour et console : 32 et 33 ; réponses aux questions du plan d'implémentation : 34 à 40).
Reste à voir ensemble : **la place disque prise par une production qui tourne longtemps** (§11). Les deux points de cohérence relevés à
la vérification du 27/10 au soir sont réglés : C1 → décision 30 (place rendue en quittant un test, à toute remise à zéro des tests et à
Arrêter) ; C2 → décision 31 (une commande qui agit démarre le cluster, depuis la console ou un terminal).

Constat en marge (hors T77, fiche T78 du plan) : `omlx` n'existe pas en ligne de commande sur ce Mac (oMLX est l'application
`/Applications/oMLX.app`). Les documents, la console (« lancez l'application oMLX ») et `./teardown_mca.sh` (option `--stop-omlx` retirée) le
disent désormais (T78, réalisée le 28/10/2026).

## 10. Remarques (propositions, à relire ; pas des questions)
1. **Les commandes en ligne de commande suivent les mêmes états.** Un seul script pour les gestes (nom proposé :
   `./platform_mca.sh start|arreter|pause|production|etat`), et `./acceptance_mca.sh quit` pour « Quitter le test » (le
   panneau de la console appelle les mêmes commandes). `./pace_mca.sh on` entre en Test ; `off` repasse en Pause **sans** remise
   à zéro (utile à l'agent qui joue la recette). Rappel : les 43 h oubliées venaient de la ligne de commande, pas de la console ; sans
   filet (décision 20), un test lancé ainsi reste en Test jusqu'à `quitter`, `off` ou une remise à zéro ; la console et `--verify`
   le signalent (« EN TEST depuis 6 h, aucune console ouverte »).
2. **Entrer en Pause ou Arrêter pendant un déploiement** : la Pause laisse aller à son terme ce qui est déjà lancé (le cluster reste
   allumé) ; Arrêter coupe tout de suite et la mise en production reprend au retour en Production (décision 25, §3 étape 2).
3. **Place disque en Production longue** : à revoir ensemble, à la demande de l'utilisateur (*« une prod qui reste tournée ne devrait pas
   manger autant de Go ! Il faut que l'on regarde cela ensemble de plus près »*) : §11.
4. **La Pause arrête les mises à jour de sécurité** : c'est voulu (vous l'avez demandé), et c'est dit partout ; la règle R1 (« patcher
   le plus vite possible ») ne vaut qu'en Production.
5. **Risque accepté (décisions 20 et 24)** : un test dont on ferme la console **avant sa fin** reste en Test, donc au tempo rapide
   (Renovate toutes les minutes), jusqu'à ce qu'on le quitte : c'est le scénario des 43 h. La retenue de démonstration se lève
   après 30 min, mais pas le tempo rapide. Avec la base de failles en mémoire, cela écrirait encore ≈ 100 Go par jour (contre
   ≈ 1,7 à 2,5 To aujourd'hui). La console à sa réouverture et `--verify` le signalent ; aucun mécanisme ne l'arrête seul.

## 11. Pourquoi une production qui tourne « mange » des Go — analyse du 27/10 (à voir ensemble)
Demande de l'utilisateur : *« une prod qui reste tournée ne devrait pas manger autant de Go ! Il faut que l'on regarde cela ensemble
de plus près »*.

### 11.1 Ce qui est mesuré et vérifié
| Fait | Preuve |
|---|---|
| Un passage de Renovate avec **2 dépôts** écrit **1 774 Mo** | compteurs d'écriture du kubelet, passages de 10:45 et 11:00 (`SPACE_BUG.md`) |
| Un passage avec **1 dépôt** (après la remise à zéro) écrit **1 234 Mo** ; le fichier de la VM sur le Mac grossit de **713 Mio** pendant ce seul passage | mêmes compteurs, passage de 14:45 ; `stat -f %b` du fichier `rootfs.ext4` |
| **Renovate recharge la base de failles pour chaque dépôt**, à chaque passage | code de Renovate 41.173.1 : `workers/repository/process/extract-update.js:156` (`Vulnerabilities.create()` par dépôt) → `OsvOffline.create()` (`vulnerabilities.js:35`) |
| Chaque chargement **réécrit les 11 fichiers de la base** (574 Mio) dans un nouveau fichier | `@seald-io/nedb` : `storage.js:236-248` ; `osv-offline-db` : `db.js:18-22` |
| Le cache permanent de Renovate ne change presque pas | 1 Mo modifié en 20 min sur le disque de Renovate (pod d'inspection en lecture seule) |
| Sans passage de Renovate, la VM n'écrit presque rien | 2,4 Mo en 5 min |
| En fonctionnement normal avec **1 dépôt**, le fichier de `worker-1` sur le Mac est remonté de **19 à 31 Gio en ≈ 4 h** après le rendu de place de la remise à zéro (≈ 70 Gio par jour à ce rythme) | `stat -f %b`, 27/10 13 h 15 (fin de la remise à zéro : « 91 Go → 19 Go ») puis 17 h 26 |

**Formule qui recoupe les deux mesures** : écrit par passage ≈ **0,59 Go** (copie de la base, une fois) **+ 0,57 Go × nombre de dépôts**
(rechargement) **+ ≈ 0,07 Go** (reste du passage). 1 dépôt : 1,23 Go mesuré ; 2 dépôts : 1,77 Go mesuré.

### 11.2 Ce que cela donne en production
| Projets suivis par Renovate | Écrit par passage | Écrit par jour (96 passages) |
|---|---|---|
| 1 | 1,2 Go | ≈ 120 Go |
| 2 | 1,8 Go | ≈ 170 Go |
| 10 | 6,4 Go | ≈ 610 Go |
| 30 | 17,8 Go | ≈ 1,7 To |

Ces écritures usent le SSD du Mac. Et comme la VM ne rend pas au Mac la place qu'elle libère, une grande partie se retrouve en place
perdue sur le Mac (de 0,35 à 1,55 Gio par passage selon les mesures). **Vous avez raison : ce n'est pas acceptable pour une production**,
et le problème grandit avec chaque projet ajouté.

### 11.3 Ce qui le règle
1. **Base de failles en mémoire (décision 6, option M)** : la copie **et tous les rechargements** se font en mémoire. Les écritures de la
   base sur le disque tombent à **zéro, quel que soit le nombre de projets**. Il reste ≈ 0,07 Go par passage, soit ≈ 7 Go par jour
   (**mesuré le 27/10 après L2 : 0,2 Mo écrits par le conteneur Renovate pour un passage à 2 dépôts, donc ≈ 0,02 Go/jour à 96 passages ; le reste est l'écriture des autres pods**). La mémoire ne change pas avec le nombre de projets : les rechargements se font l'un après l'autre,
   pic ≈ 1 Go comme prévu. L'effet est donc bien plus grand que l'estimation de départ (−67 % avec 2 dépôts) : ≈ −95 % avec 2 dépôts, davantage au-delà.
   Ces 7 Go ne comptent pas l'arrivée d'une **nouvelle base** de failles (≈ 6 par jour, à confirmer par la mesure) : chacune est
   téléchargée (80 Mo), extraite et vérifiée sur le disque permanent (≈ 0,65 Go), soit ≈ 4 Go par jour de plus, avec ou sans M.
2. **La place encore perdue sur le Mac** (≈ 11 Go écrits par jour, dont une partie perdue) : aujourd'hui rendue seulement à Arrêter (décision 5).
   Trois possibilités, à choisir **après** une journée de mesure avec M en place :
   - *rien de plus* : si la place perdue reste de quelques Go par jour, `--verify` alerte à 50 Go et Arrêter la rend ;
   - *rendu chaque nuit, en Production seulement* (quelques secondes, pod privilégié sur chaque nœud) ;
   - *rendu permanent* (option `discard` du disque) : le fichier ne dépasse plus ce que la VM garde vraiment (≈ 20 Go). Mais la façon
     dont le disque est monté dans la VM vient de `kiac`, pas de nos scripts : sauf option de `kiac`, il faudrait soit inscrire le réglage
     sur le disque lui-même, une fois (`tune2fs -o discard`, pris en compte à chaque montage si `kiac` ne l'annule pas : à essayer),
     soit remonter le disque par un pod privilégié à chaque Démarrer, ce qui ressemble au service permanent écarté en D10.
   Le compromis le plus proche de D10 et de la décision 5 est le rendu nocturne en Production seulement ; à décider avec les chiffres.
3. **Ce qui n'est pas encore mesuré** : les écritures de la CI quand des PR passent en production (installation des dépendances,
   construction d'images, analyse SonarQube). Elles n'existent que lorsqu'il y a du travail, contrairement à Renovate qui passe toutes
   les 15 min même quand rien ne change ; à mesurer lors d'une recette. Une fois Renovate corrigé, elles seront sans doute les plus
   grosses.

**Proposition** : réaliser M en premier (lot L2, déjà décidé), mesurer une journée de production **avec au moins une PR qui va jusqu'en
production** (pour peser aussi la CI), puis choisir ensemble pour la place restante avec des chiffres réels.

## 12. Relectures du 27/10 (Argon : `legacy/ETUDE_MODES_PLATEFORME_ARGON.md` ; Fable : `legacy/ETUDE_MODES_PLATEFORME_FABLE.md`) : ce qui est repris
| Remarque | Relecture | Suite donnée |
|---|---|---|
| Registre D22 : « Démarrer = production » contredit « Démarrer mène en Pause » | les deux | corrigé dans le registre |
| Fermer la console dans les 5 min après la fin d'un test : remise à zéro (§5.3) ou rien (§5.1) ? | les deux (Argon : rien ; Fable : remise à zéro) | réglé plus largement : **fermer la console ne change jamais rien**, même pendant un test (décision 24) |
| Le relevé de la console démarrait le cluster arrêté | les deux | retiré : seuls les gestes démarrent le cluster (§2, §4 étape 6) |
| Arrêter pendant un passage de Renovate contredit « D18 : jamais en exploitation » | Fable | réglé : Arrêter coupe tout, tout de suite (décision 25) ; D18 étendu à Arrêter |
| T77 : « trois fois moins » et critère ≤ 0,8 Go dépassés par l'analyse du §11 ; L4 trop gros | les deux | T77 corrigée (≤ 0,2 Go par passage sans nouvelle base, 2 dépôts) ; lots redécoupés (§8) |
| Résumé de D22 incomplet au §5 du plan ; journal du 27/10 dans le désordre | Argon, Fable | corrigés |
| Argo CD rallumerait SonarQube et Woodpecker ; Woodpecker et le contrôleur à arrêter proprement aussi | les deux | §3 étape 3, §4 étape 3 |
| Arrêter les deux VM sans pause entre elles | Fable | §3 étape 6 |
| Rendu de place qui échoue : ne pas bloquer l'arrêt | Argon | §3 étape 4 |
| Suppression du Job de Renovate : attendre la disparition du pod | Argon | §7 |
| Mémoire de Renovate : dossier en mémoire compté dans la limite, taille plafond, pic à mesurer | les deux | §6 ; **limite gardée à 5 Gio** (décision 6) ; Argon proposait 5,5 à 6 Gio : seulement si la mesure le demande, et en vous le disant |
| Où vit l'état (coupure en Production → Production) | Fable | §5.4 (dans le cluster, copie sur le Mac) |
| Pause = retenue de démonstration étendue ; la fin d'un pipeline appelle directement le contrôleur | les deux | §5.2 (les portes existantes couvrent déjà cet appel direct : vérifié dans le contrôleur) |
| Validation d'un projet qui réactive Renovate d'office ; fin d'installation en Pause et ses effets sur les documents | les deux | §5.2, §8 |
| Fin programmée 5 min après un test quand la console est fermée | les deux (Argon : dans le contrôleur ; Fable : processus détaché) | processus détaché (§5.1) : le contrôleur ne peut pas remettre lui-même le tempo normal, qui le redémarre |
| Témoin de Renovate et passage immédiat à la sortie de la Pause | Fable | §4 étape 4 |
| Durées non mesurées (Démarrer ≈ 4 min, Pause → Test en quelques secondes) ; « plus aucune écriture » en Pause | Fable | corrigées (5 à 8 min la première fois ; moins d'une minute puis la remise à zéro ; ≈ 0,7 Go par jour) |
| Coupure pendant un test | Fable (sa question Q3) | réglé par vos décisions 13, 20 et 23 : Pause, rien d'effacé, signalé à l'ouverture (§4 étape 4) |
| Arrêter pendant une réparation par l'IA ; pipelines en Pause ; case de l'IA locale ; `omlx start` | Fable (ses questions Q2, Q1, Q4 ; point 2.2 f) | réglés : réparation coupée relancée par le contrôleur, sans modification (décision 25) ; pipelines en attente (décision 27, déjà arbitrée) ; IA locale non gérée (décision 26) ; `omlx` absent : fiche T78 |
| Écritures des nouvelles bases ; mesure d'une journée avec une PR réelle ; option `discard` hors de nos scripts | Fable | §11.3 |
| Lectures d'état toujours passives ; sauvegarde et restauration de Forgejo parmi les gestes qui démarrent le cluster | Argon | §4 étape 6 |
| Non repris : en Pause, garder actives les étapes du pipeline jusqu'à la préproduction (Argon) | Argon | écarté : les pipelines attendent (décision 27) |
| Non repris : date d'en-tête du registre (« 15/10/2026 ») | Fable | hors sujet de T77 ; laissée telle quelle |
