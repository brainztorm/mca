# Relecture Fable de la spécification « Démarrer / Arrêter / Remettre à zéro depuis la console » (D22, T77)

**Relecture du 27/10/2026 (Claude Fable 5.1), à la demande de l'utilisateur.** Rien n'est décidé ni implémenté ici : ce sont des remarques
sur les trois documents qui portent le projet de modification, à prendre en compte **avant** le feu vert de T77 (`AGENTS.md` §1, règle n° 1).

Documents relus : `ETUDE_MODES_PLATEFORME.md` (la spécification), `ARCHITECTURE_ET_DECISIONS.md` (registre, lignes D18, D19, D22 et §3, §5),
`PLAN_AND_REVIEW.md` (§4.2, §5, tâche T77, journal du 27/10).
Vérifications faites, toutes en lecture seule : code du Day-0 (CoreDNS, `mca-node-hosts`, arrêt des nœuds, CronJob Renovate, `--trim-nodes`),
`resume-and-update-kiac-ips.sh`, `teardown_mca.sh`, `recette_mca.sh` (pannes, pause de Renovate, tempo), `remise_a_zero_mca.sh`,
`mca_controller.py` (retenue de démonstration, témoin Renovate, Job de réparation perdu), `mca/console/deroule.py`, `kiac --help`,
`kiac stop node --help` ; sur le cluster de test : nœuds, mémoire allouable de `worker-1`, applications Argo CD, CronJob Renovate.

**Verdict d'ensemble** : la spécification est complète, cohérente avec les règles de gestion (R1 ne vaut qu'en Production, dit noir sur blanc)
et réalisable avec ce qui existe (`kiac stop node` / `kiac resume cluster` déjà employés par le Day-0, `--trim-nodes`, pause de Renovate du kit,
retenue de démonstration du contrôleur). Elle contient néanmoins **cinq contradictions internes** (§1) à corriger dans les documents avant le
feu vert, **sept points techniques** (§2) que le code et le cluster contredisent ou complètent, et **quatre questions de comportement** (§4)
que la spécification ne tranche pas encore et qu'il vaut mieux poser avant de coder plutôt que de choisir en cours de réalisation.

## 1. Contradictions entre les documents (à corriger avant le feu vert)
| # | Où | Ce qui se contredit | Correction proposée |
|---|---|---|---|
| C1 | `ARCHITECTURE_ET_DECISIONS.md` §4.2, ligne D22 | La cellule « Décision » dit d'abord *« Démarrer = production, tempo normal »* puis, plus loin dans la même cellule, *« Démarrer mène en Pause »* (décision 18 de la spécification). Le registre fait foi : il ne doit pas se contredire lui-même | Retirer « Démarrer = production, tempo normal » ; garder « Démarrer mène en Pause ; après une coupure survenue en Production : Production » |
| C2 | Spécification §5.1 (décision 13) contre §5.3 | §5.1 : *« Si l'on reste (**ou si l'on ferme la console**), le test se termine de lui-même 5 min après sa fin »* (Pause **sans** remise à zéro, projets de démonstration laissés visibles). §5.3 : *« Pendant un test, **ou dans les 5 min qui suivent sa fin** : fermer la console revient à "Quitter le test" (remise à zéro, puis Pause) »*. Fermer la console dans les 5 min donne donc deux résultats différents selon le paragraphe | Choisir : (a) fermer la console = « Quitter le test » (remise à zéro) à tout moment du test, 5 min comprises ; ou (b) après la fin du test, fermer la console laisse l'état et la Pause arrive d'elle-même 5 min après. **Je recommande (a)** : c'est la décision 16 de l'utilisateur (*« après quitter la console, déclenche un nouveau mode »*) et elle évite de laisser des projets de test traîner sans console pour les signaler |
| C3 | Spécification §4, étape 6 | Parmi les commandes qui **démarrent le cluster** si elles le trouvent arrêté figure le *« relevé de la console »*. Or §2 dit que la ligne d'état de la console, cluster arrêté, se lit **dans le fichier d'état du Mac** et affiche « ARRÊTÉE depuis 2 j ». Si le relevé démarrait le cluster, ouvrir la console suffirait à le rallumer, ce qui contredit la décision 1 (deux gestes manuels) | Retirer le relevé de la liste : seules les commandes **lancées par un geste** (Vérifier, ajouter un projet, lancer un test, commandes de l'expert) démarrent le cluster en l'annonçant ; l'ouverture de la console et ses relevés périodiques ne le font jamais |
| C4 | Spécification §3 étape 2 contre §7 et registre D18 | Arrêter : *« attente de la fin d'un passage de Renovate… au plus 5 min ; au-delà, le passage est arrêté, comme pour la remise à zéro, D18 »*. Mais §7 et le registre disent de D18 : *« Seulement dans le kit de recette, jamais en exploitation »*. Arrêter est un geste d'exploitation | Soit étendre D18 à Arrêter (sans risque : Renovate refait le travail au passage suivant, et un Job supprimé ne laisse pas d'échec) et le dire dans §7 et au registre ; soit faire attendre Arrêter jusqu'à la fin du passage (au plus 25 min : `activeDeadlineSeconds: 1500`, `mca-init-day0-kiac_mca.sh:1686`). **Je recommande d'étendre D18 à Arrêter** : personne n'attend 25 min devant un panneau |
| C5 | `PLAN_AND_REVIEW.md` T77 (but et critères) contre spécification §11 | T77 : *« Renovate écrit environ trois fois moins sur le disque »* et critère *« écriture d'un passage ≤ 0,8 Go »*. Depuis l'analyse du §11 (Renovate recharge la base pour chaque dépôt), l'effet attendu de l'option M est ≈ −95 % (≈ 0,07 Go par passage), et le critère de 0,8 Go accepterait un lot L2 raté (par exemple si la copie seule passait en mémoire et pas les rechargements) | Mettre T77 à jour : « Renovate n'écrit plus sa base de failles sur le disque ; écriture d'un passage ≤ 0,2 Go avec 2 dépôts (compteurs du kubelet, méthode de `SPACE_BUG.md`) » |

Détails de forme, sans conséquence : le registre indique encore *« État de ce document : 15/10/2026 »* en tête alors qu'il a été modifié le 27/10 ;
dans le journal de `PLAN_AND_REVIEW.md`, la dernière ligne (« 14:30-15:00 ») vient après celle de 15:20 (sans doute 15:30-16:00) ; la ligne
« Renovate … 4 Gi » du registre (§2.1, R8, D01 : *« mémoire 4 Gi et non 6–8 Gi »*) devra être amendée **avec le lot L2** (5 Gi), pas avant.

## 2. Ce que le code et le cluster disent (vérifié le 27/10/2026)
### 2.1 Confirmé : ce que la spécification affirme et que j'ai pu vérifier
- **Seul `/etc/hosts` du Mac dépend de l'adresse des VM** (§4 étape 2) : vrai. CoreDNS (`mca-init-day0-kiac_mca.sh:759-770`) et la ligne
  `forgejo.local` des nœuds (`:1018`, DaemonSet `mca-node-hosts`) utilisent l'**adresse interne** de la passerelle (`clusterIP`), qui ne change pas.
  Le commentaire du Day-0 à la ligne 985 (« CoreDNS doit suivre la nouvelle IP de la Gateway ») est trompeur : `setup_gateway_dns` constate alors
  « déjà conforme ». `resume-and-update-kiac-ips.sh` n'a donc rien à ajouter sur ce point.
- **Arrêt des deux VM puis relance** : le Day-0 le fait déjà (`:973-980`, workers d'abord par `sort -r`, puis `kiac resume cluster`, puis
  `normalize_context`), pour que K3s relise `registries.yaml`. L3 peut reprendre ce bloc tel quel.
- **Un Job de réparation interrompu ne consomme pas de tentative** : `mca_controller.py:2929-2935` (`repair-lost`, `attempts -= 1`). Mais il
  compte comme une **panne technique** (`infra_retries += 1`) et, au-delà de `INFRA_RETRY_LIMIT` = 2 (`:72`), la PR est **escaladée** : voir Q2 (§4).
- **Mémoire de `worker-1`** (cluster de test, à l'instant de la relecture) : allouable 16,1 Gio, demandes au repos 2,8 Gio. Renovate à 5 Gi (option
  M) plus un Job de réparation (jusqu'à 4 Gi, quota de `mca-workers`) tiennent ; aucune raison de refuser M pour la mémoire.
- **`kiac`** 0.9.0 : `stop node`, `start node`, `resume cluster` existent ; pas de `stop cluster` (spécification §1 exacte). L'aide de
  `kiac stop node` précise : *« the node goes NotReady and its pods reschedule »* et, pour le control-plane d'un cluster multi-nœuds, *« proceeds
  with a warning »*. Voir 2.2 (b).

### 2.2 À compléter : ce que la spécification ne dit pas et que le code impose
- **(a) Argo CD rallumerait ce qu'Arrêter éteint.** `sonarqube-app`, `sonarqube-resources`, `woodpecker-app`, `woodpecker-mca-agent` ont
  `selfHeal: true` (vérifié sur le cluster) : mettre SonarQube à 0 instance sans suspendre `selfHeal` serait annulé par Argo CD en quelques secondes.
  Le kit le sait déjà (`recette_mca.sh:273-287`, panne « sonar » : `selfHeal` mémorisé, mis à `false`, puis rétabli). Arrêter doit faire pareil
  pour SonarQube **et** Woodpecker, et Démarrer rétablir la valeur mémorisée. Forgejo et le contrôleur ne sont pas pilotés par Argo CD.
- **(b) Liste des services « avec données » à arrêter proprement** (§3 étape 3) : ajouter **Woodpecker** (base SQLite, déjà fragile sous charge :
  `ARCHITECTURE_ET_DECISIONS.md` §5, « database is locked ») et **le contrôleur** (`state.json` sur PVC ; il écrit à chaque changement d'état et il
  vaut mieux qu'il ne voie pas Forgejo disparaître sous lui pendant une réconciliation). Ordre proposé : contrôleur → Woodpecker (agent puis serveur)
  → SonarQube → PostgreSQL → Forgejo. Démarrer dans l'ordre inverse.
- **(c) Les deux VM doivent s'arrêter à la suite, sans pause entre elles.** Dès que `worker-1` est arrêté, l'API le marque NotReady et, **300 s plus
  tard**, évince ses pods (tolérance par défaut). Les volumes sont `local-path`, liés au nœud (`mca-init-day0-kiac_mca.sh:1357-1361`, `:1651`) :
  les pods ne peuvent pas se replacer ailleurs ; on obtiendrait des pods « Terminating » qu'il faudrait nettoyer au Démarrer. Arrêter le control-plane
  dans la foulée (comme le Day-0) évite tout cela ; à vérifier lors des trois cycles réels de L3 (aucun pod « Terminating » après Démarrer).
- **(d) Pause et le contrôleur : réutiliser la retenue de démonstration plutôt qu'inventer un second mécanisme.** La retenue (D21) ferme déjà les
  portes `reparation`, `fusion`, `scan` et met les pipelines Woodpecker « en attente d'approbation » ; elle est **par projet**, **refusée hors tempo
  rapide** (`mca_controller.py:1583`) et **expire après 30 min** (`DEMO_HOLD_MAX_SECONDS`, `:99`). Pause = la même retenue, **globale**, **sans
  expiration**, **permise hors tempo rapide**, plus Renovate suspendu (comme `panne renovate`, `recette_mca.sh:302`). Trois dérogations dans le code
  existant plutôt qu'un nouvel état à tester de bout en bout ; `--verify` et le témoin Renovate la connaissent déjà (`:2036-2039`).
- **(e) Témoin de panne de Renovate à la sortie de la Pause.** Le témoin alerte si le dernier succès date de plus de 2 × 15 min (`renovate_watch`, `:1974-2041`). Après une
  Pause de 2 h, le passage en Production déclencherait aussitôt « plus aucun passage récent » jusqu'au premier passage réussi. Le passage en Production
  doit (1) remettre `window_since` à l'instant du passage (le mécanisme existe pour le changement de tempo, T66) et (2) lancer **un passage immédiat**
  (`./recette_mca.sh renovate lancer`) : §4 étape 4 dit « un seul passage », sans dire qu'il est immédiat. De même, après une Pause de plus de
  12 h, l'alerte « base de failles vieille de N h » est **attendue** jusqu'à ce premier passage : le message de Production doit le dire.
- **(f) `omlx` : la commande `start` n'est pas vérifiée.** `teardown_mca.sh:81-83` n'utilise que `omlx stop` ; la relance par Démarrer suppose
  un `omlx start` (ou équivalent) que je n'ai pas pu vérifier (`omlx` n'est pas dans le PATH de l'agent : `command not found`). À confirmer par
  l'utilisateur dans son terminal (`omlx --help`) avant L3 ; les tests shell utiliseront un faux `omlx`, comme le faux `kiac`.
- **(g) Fin d'installation en Pause (décision 22) change un comportement documenté partout.** Aujourd'hui le Day-0 active Renovate dès qu'un projet
  est validé (`render_renovate_cronjob`, `suspend:` calculé `:1682`) et la **première mise en production de `demo-app`** vient de la PR de sécurité
  de Renovate « dans le quart d'heure » (`remise_a_zero_mca.sh:78`, Quick Start du manuel, scénarios INST et CI-1 de la recette). En Pause, elle
  n'arrivera qu'après le geste « Production ». Conséquences à prévoir dans les lots : message de fin du Day-0 et de `plateforme`, `--verify` juste
  après l'installation (avertissement « en pause » attendu, pas un échec), `test_day0_generation.sh` (CronJob `suspend`), et dans la liste des
  documents du §8 ajouter `MANUEL_ADMINISTRATEUR.md` Quick Start (« mettez en Production ou lancez un test ») et les scénarios INST/CI-1.

### 2.3 Base de failles en mémoire (lot L2) : trois précisions
1. **La mémoire du dossier en tmpfs est comptée dans la limite du pod** : avec la copie (574 Mio) plus la réécriture fichier par fichier
   (le plus gros, `npm.nedb`, 394 Mo, existe en double pendant son renommage), le pic en tmpfs est ≈ 1 Gio, à ajouter au tas Node
   (`--max-old-space-size=3072`, `:1704`). 5 Gi est juste mais suffisant ; mettre un `sizeLimit` (par exemple 1536Mi) sur le volume pour qu'un
   dépassement donne une éviction **lisible** (« ephemeral-storage exceeded ») et non un OOM muet.
2. **Nouveau mode de panne** : un passage qui dépasse la mémoire **échoue** (OOMKilled) là où il écrivait sur le disque avant. Le témoin le signale
   (« dernier passage en échec, code 137 »), c'est voulu ; mais la preuve de L2 doit inclure le **pic mémoire mesuré** (`container_memory_max_usage_bytes`
   du kubelet, même méthode que `SPACE_BUG.md`) avec 2 dépôts, et l'essai à blanc `--renovate-preflight` (D08) rejoué après le changement.
3. **Le reste des écritures est un peu sous-estimé au §11.3** : les ≈ 7 Go/jour ne comptent pas les téléchargements d'une nouvelle base (≈ 6 par jour :
   80 Mo d'archive + 574 Mio extraits et vérifiés sur le disque permanent, `osv_db_refresh.py` points 2-3), soit ≈ 4 Go/jour de plus. Sans
   conséquence sur le choix de M ; utile pour ne pas s'étonner de la mesure « une journée de production » proposée au §11.

## 3. Points de conception à préciser dans la spécification (pas des décisions de l'utilisateur)
- **Où vit l'état Production / Pause / Test ?** §3 étape 5 n'écrit le fichier d'état du Mac qu'à Arrêter. Or la décision 23 (coupure en Production
  → Production) exige de connaître l'état d'avant la coupure, qui n'est pas passée par Arrêter. Proposition : **la source de vérité est dans le cluster**
  (ConfigMap `mca-plateforme-etat` dans `mca-system`, écrite à chaque passage d'état ; les VM sont arrêtées, pas détruites, donc elle survit)
  ; le fichier du Mac n'est qu'un **cache** pour afficher « ARRÊTÉE depuis… » sans cluster et pour distinguer « arrêtée par Arrêter » (fichier
  présent et daté) de « coupure » (fichier absent ou plus ancien que le dernier état du cluster). Démarrer relance les VM, lit la ConfigMap, puis
  choisit Pause ou Production. Cela règle aussi « Day-0, `--add-project`, `--reload-controller` gardent l'état » (§5.2) : ils lisent la même ConfigMap,
  comme ils lisent `mca-recette-retenue` aujourd'hui (`mca-init-day0-kiac_mca.sh:160`).
- **Qui exécute la Pause « 5 min après la fin du test » quand la console est fermée ?** §5.3 prévoit déjà qu'une remise à zéro « continue en
  arrière-plan ». Il faut le dire une fois pour toutes : un processus **détaché** de la console (survit à la fermeture du terminal, journal dans
  `/tmp/mca-console/`), ou le contrôleur (il sait que le tempo rapide est posé, mais il ne peut pas lancer `accelerer off`, qui le redémarre).
  Je recommande le processus détaché, lancé par la console, et signalé par `recette_mca.sh etat` (« fin du test programmée à HH:MM »).
- **« Plus aucune écriture disque » en Pause (§5 tableau)** : dire « presque plus » : Forgejo, SonarQube, Argo CD et K3s écrivent ≈ 2,4 Mo par 5 min
  (`SPACE_BUG.md`), soit ≈ 0,7 Go par jour. Sans importance, mais le panneau ne doit pas promettre zéro.
- **Durée de Démarrer** : « ≈ 4 min » (§2, §4) n'a jamais été mesurée (journal du 27/10 12:00 : *« mesures sur arrêt et relance des VM à faire
  seulement avec l'accord de l'utilisateur »*). SonarQube seul met 2 à 3 min après le démarrage des VM (≈ 1 min) ; 5 à 7 min est plus probable.
  Le panneau affiche « dernière fois » : prévoir un texte pour la **première** fois (« 5 à 8 min »).
- **Pause → Test « quelques secondes »** (§5.2, tableau des passages) : `accelerer on` prend 5 à 40 s (redémarrage du contrôleur,
  `tempo_test_mca.sh:30`), puis la remise à zéro 2 à 5 min. Écrire « moins d'une minute, puis la remise à zéro ».
- **Lot L4 trop gros pour une seule preuve** : il contient la Pause côté plateforme (contrôleur, `--verify`, Day-0) **et** toute la console. Découper :
  L4a plateforme (état, Pause, commandes en ligne `plateforme_mca.sh … etat`, témoin, `--verify`) avec sa preuve réelle ; L4b console (accueil,
  panneaux, « Quitter le test », fermeture) avec les tests d'écran et l'essai de l'utilisateur. Livrer `etat` dès L3 : L4b s'appuie dessus.
- **Preuve réelle de L3 (trois cycles)** : ajouter aux vérifications d'après chaque Démarrer : base de failles gardée toujours présente sur
  `renovate-cache-w1` (sinon Renovate repart sans base), tâches du contrôleur intactes (`state.json`), liste des pipelines Woodpecker lisible (SQLite
  sain), aucun pod « Terminating », `selfHeal` rétabli sur les quatre applications, et les trois mesures annoncées (durée, mémoire rendue par `ps`,
  place rendue par `df`).

## 4. Questions de comportement que la spécification ne tranche pas (à poser avant de coder)
Chacune peut se décider sans ouvrir de fichier ; la réponse va dans le §0 de la spécification et au registre.

**Q1 — En Pause, que font les pipelines d'un développeur qui pousse du code ?** §5.2 dit « la CI tourne, mais rien n'est fusionné ni déployé ».
Or le pipeline central comprend `preview-request` / `preview-ready` : il demande au contrôleur de **déployer une préproduction** (Argo CD), ce qui est
du travail automatique. Deux lectures : (a) **les pipelines attendent** (comme pendant la retenue de démonstration : « en attente d'approbation »
dans Woodpecker, commentaire sur la PR « plateforme en pause depuis… ») et repartent au passage en Production ou en Test ; (b) le pipeline va jusqu'à
la préproduction, seules la fusion et la mise en production attendent. Pour le développeur : (a) aucun retour sur sa PR tant que la Pause dure ;
(b) un verdict tests/sécurité/Sonar, mais une préproduction allumée sur une plateforme censée être au repos. Pour l'administrateur : (a) rien
ne bouge, c'est le sens de « Pause » ; (b) des écritures et des images construites. Sans réponse : l'agent implémentera (a), la plus simple
(même mécanisme que D21). **Recommandation : (a).**

**Q2 — Arrêter pendant une réparation par l'IA.** Une réparation peut durer 10 à 20 min (modèle local). Si Arrêter la coupe, le contrôleur la
compte comme **panne technique** ; à la deuxième, la PR est **escaladée** vers un humain (§2.1). Options : (a) Arrêter **attend** la fin de la
réparation en cours, panneau « une réparation par l'IA est en cours : arrêt dans au plus N min » ; (b) Arrêter l'interrompt après 5 min comme un
passage de Renovate, et la tentative est **rejouée** au Démarrer sans compter comme panne (petite modification du contrôleur : marquer la perte
« volontaire »). Pour le développeur : (a) rien ne change pour sa PR ; (b) idem si la relance est faite. Pour l'administrateur : (a) un arrêt qui
peut durer 20 min ; (b) un arrêt en 5 min au plus. Sans réponse : (a), qui ne touche pas au contrôleur. **Recommandation : (a)**, l'arrêt n'est
pas un geste pressé, et c'est cohérent avec la remarque 2 du §10 (on attend un déploiement en cours).

**Q3 — Démarrer après une coupure survenue pendant un Test (décision 23 : « Test → Pause »).** La Pause est au tempo normal (§5.2) ; mais le test
a laissé un projet de démonstration, le tempo rapide et peut-être une retenue. Options : (a) Démarrer **remet le tempo normal, lève la retenue et
laisse les projets de test en place** (comme la fin automatique 5 min après un test), et la console signale à l'ouverture « un test est resté en
cours : Quitter le test ? » (décision 20) ; (b) Démarrer fait une **remise à zéro complète** de la recette (2 à 5 min de plus, projets effacés sans
qu'on ait pu regarder). Sans réponse : (a). **Recommandation : (a)**, on ne détruit rien sans geste, et c'est le comportement déjà choisi pour la
fermeture brutale de la console.

**Q4 — Case « Arrêter aussi l'IA locale » : cochée ou non la toute première fois ?** La spécification garde « le dernier choix » mais montre la
case cochée (§2). Décochée par défaut : l'IA locale (≈ 3 Go) reste disponible pour vos autres usages du Mac ; cochée par défaut : 3 Go de plus
rendus à chaque arrêt, et un `omlx start` à chaque Démarrer (quelques dizaines de secondes de plus). Sans réponse : décochée. **Recommandation :
décochée**, l'IA locale n'appartient pas à la plateforme.

## 5. Sur la place disque d'une production longue (§11, « à voir ensemble »)
- L'analyse du §11 est juste et prouvée (code de Renovate lu dans l'image, deux mesures qui recoupent la formule). **M règle l'essentiel** : la base
  n'est plus jamais écrite sur le disque, quel que soit le nombre de projets. La proposition « réaliser L2, mesurer une journée, puis choisir » est la
  bonne ; j'ajouterais que la mesure doit se faire **avec au moins une PR réelle qui va en production** pendant la journée, pour voir ce que pèsent
  les écritures de la CI (`npm install`, Kaniko, SonarQube), inconnues aujourd'hui (§11.3 point 3) et probablement dominantes une fois Renovate corrigé.
- Sur les trois possibilités pour « la place encore perdue » : l'option *discard* (rendu permanent) dépend de la façon dont `kiac` monte le disque
  dans la VM (`/dev/vdb ext4 rw,relatime`, journal du 27/10) : ce n'est **pas dans nos scripts** mais dans l'image de la VM ; à moins que `kiac`
  n'offre une option, elle demanderait de modifier la VM à chaque démarrage (`mount -o remount,discard` par un pod privilégié, à chaque Démarrer).
  Faisable, mais c'est un service permanent que la décision D10 a écarté (« beaucoup trop lourd »). Le *rendu chaque nuit en Production seulement*
  est le compromis qui reste dans l'esprit de D10 et de la décision 5 (place rendue à Arrêter) ; à décider avec les chiffres, comme proposé.

## 6. Ce que je ne remets pas en cause
Les 23 décisions du §0 sont claires, citées et compatibles entre elles (hors C2) ; les quatre états et le tableau des passages (§5) sont complets
(j'ai vérifié chaque case : aucun passage impossible n'est laissé sans réponse, sauf « Test → Production », explicitement exclu par la décision 19) ;
l'ordre des lots (L2 en premier) est le bon ; les preuves demandées à L1, L2 et L3 sont de vraies preuves (faux `kubectl`/`kiac`/`sudo`,
puis cycles réels). Le registre et le plan sont à jour hors C1 et C5.
