# MCA-401 — Conception : démonstration MCA MCS pour un public non technique

## De quoi on parle

Une démonstration que l'utilisateur présente devant des fonctionnels. Elle doit prouver qu'MCA MCS prend en charge une application qui a des failles, la corrige, répare seule ce que la correction casse (tests et interface) et la remet en production, sans intervention humaine. Le tout en quatre étapes, avec une pause d'explication à chacune.

## Ce qui existe déjà (relevé du 23/11/2026, code de `main`)

- **Le projet `demo-mcs-ui` présente déjà les deux régressions** (`code/mca/acceptance/demo-mcs-ui/README.md`). marked 3.0.8 est vulnérable. La PR de Renovate (4.0.10) casse 3 tests unitaires **et** l'interface : un clic sur « Ajouter » crée 2 lignes. La 1re correction de l’IA répare le code applicatif, le contrôle Playwright détecte ensuite l'interface cassée, la 2e correction la répare. Tout passe alors au vert, la PR est fusionnée et l'image part en production.
- **La retenue de démonstration** (mode pas à pas des recettes complètes : `recette-retenue-poser`, `-pipelines`, `-renovate`, `-approuver`, `-ouvrir`, `-lever`) **gèle vraiment la plateforme** : Renovate, pipelines, réparation par l'IA et fusion attendent le clic. C'est ce qu'il faut pour qu'une pause ne laisse rien filer pendant les explications.
- **La pause de connexion** (MCA-400, en cours) ouvre les pages de connexion et attend un bouton unique.
- **Le rejeu Chromium** (`mcs_ui_proof.py`) sait rejouer chaque état de la PR (base, commit de Renovate, corrections de l'IA) et compter les lignes après un clic.
- **Manques constatés** :
  - **Aucune adresse web pour l'application en production.** Aucun Ingress ne la publie, on ne la voit qu'avec `kubectl port-forward`.
  - **Les deux défauts existent dès la mise à jour.** Le pipeline s'arrête aux tests unitaires, donc le défaut d'interface n'est **détecté par la plateforme** qu'après la 1re correction de l'IA.
  - **Les textes actuels sont techniques** (SHA, digests, étapes de pipeline, numéros 5.x / I.x).

## Proposition A précisée par l’utilisateur — une démo indépendante en quatre étapes

Nouveau scénario dans la console, 1re entrée du menu Tests, titre proposé : « Démonstration MCA MCS — une application se répare et se met à jour toute seule ». La démo utilise un projet dédié avec son propre dépôt, son image et ses ressources de production. Elle peut partir des sources de `demo-mcs-ui` et utiliser les mécanismes existants tels quels. Toute adaptation nécessaire à la démo lui est propre. Il comporte 4 chapitres au vocabulaire courant, avec 1 à 3 pages choisies par étape, et un bouton « J'ai expliqué — étape suivante » à la fin de chacune.

Chaque page s’ajoute dans un nouvel onglet conservé jusqu’à la fin de la présentation. La numérotation continue inclut les trois onglets de connexion. Les écrans de comparaison correspondent à des exécutions et à des versions précises.

| Moment | Onglets dans leur ordre d’ouverture | Ce que le présentateur peut expliquer |
|---|---|---|
| Préparation et connexion | 1 Forgejo, 2 Woodpecker, 3 Argo CD, dans le navigateur dédié du Mac | Une fois la plateforme, le projet de démo, le navigateur et les prérequis du rejeu prêts, la console annonce « Préparation terminée ». Elle attend sur « Je suis connecté, lancer la démonstration ». Les opérations qui dépendent de la future correction de l’IA auront lieu pendant la démo. |
| 1. Une faille a un correctif | 4 dépôt de l’application dans Forgejo, 5 ticket de sécurité, 6 proposition de mise à jour de Renovate | L’application est arrivée, une faille a été identifiée et une correction est proposée. Pause avant les contrôles. |
| 2. Avant l’IA | 7 exécution Woodpecker de la version Renovate, 8 page des tâches de cette version, pilotée en direct par Playwright | Le public voit les tests unitaires tourner puis échouer. Une fois le formulaire prêt et l’onglet 8 au premier plan, Playwright remplit le champ et clique une fois. Deux lignes apparaissent, le test échoue. La page reste visible pendant la pause avant l’IA. |
| 3. Après l’IA | 9 différences du code corrigé dans Forgejo, 10 exécution Woodpecker de la version corrigée, 11 nouvelle page des tâches pilotée par Playwright | Les corrections sont consultables avant la fusion. Les mêmes tests unitaires passent. Le même test d’interface part de données équivalentes et crée une seule ligne. Garder les pages 8 et 11 consultables avec leurs résultats respectifs pendant la présentation. Pause avant fusion. |
| 4. Mise en production | 12 proposition fusionnée dans Forgejo, 13 fiche de production de la démo dans Argo CD, 14 page des tâches de l’application déployée | La fusion automatique est visible. La fiche Argo CD indique que la version attendue est appliquée (Synced) et que les ressources sont saines (Healthy). Une fois la version promue et sa disponibilité vérifiées, ouvrir l’application. Le public peut essayer lui-même. La fiche de déploiement reste dans l’onglet précédent. |

Pour aller vite, reprendre les liens de la recette rapide, notamment la fiche Argo CD de production du projet, la retenue du pas à pas et le test d’interface existant. S’inspirer de la pause de connexion d’MCA-400, encore sur sa branche. Le démarrage des tests et la présentation des résultats doivent viser la bonne révision. Maintenir ouvertes les deux pages pilotées par Playwright après leur verdict fait partie du besoin propre à cette démo.

- Au lancement, c'est un seul clic. Préparation silencieuse : démarrage, remise à zéro limitée au projet dédié, tempo rapide.
- **Sans SHA, digest ni numéro d'étape à l'écran.** Les détails restent dans le journal.
- En cas d'échec (IA qui n'aboutit pas en 3 tentatives, panne), un message simple s'affiche : « l'IA n'a pas trouvé de correction : la plateforme a bloqué la mise à jour et prévenu l'équipe », avec la page du ticket d'alerte. Cela couvre le « y compris si soucis ».
- **Estimation initiale avant la précision sur l’indépendance : 6 à 10 h**, preuve réelle comprise (plusieurs passages de 15 à 25 min).

## Proposition B : la même démo sur `demo-app`

Même parcours, mais sur l'application livrée à l'installation. Il faut la rendre cassable (tests + interface), lui ajouter le bloc `ui` et revoir l'installation, la remise à neuf et `--verify`. Une règle de gestion change (*« Les contrats livrés de `demo-app` et `demo-break` conservent leurs douze étapes avec Sonar »*) et l'installation neuve aussi. **Coût : 1 à 2 jours de plus que A.** C'est à garder pour plus tard, si le nom `demo-mcs-ui` gêne.

## Proposition C (la plus rapide, la plus faible) : retoucher la version rapide existante

Ajouter 4 pauses et simplifier les textes de `quick_start_mcs_ui_rapide.toml`, sans retenue ni adresse de production. **Coût : 2 à 3 h.** En contrepartie, la plateforme continue pendant les pauses (les onglets s'empilent pendant qu'on explique), on ne voit pas l'application tourner à la fin, et l'interface cassée n'apparaît qu'après la 1re correction.

## Notes de présentation dans le terminal

Reprendre l’écran de recette existant. Son champ de chapitre `fonctionnel` est déjà affiché sous « Ce qui se passe » par `code/mca/console/chapitres.py`. Le présentateur y trouve quelques phrases utilisables à l’oral pendant la pause. Les liens du chapitre figurent dans « Où regarder ». L’ajout demandé au terminal se limite aux textes du scénario dédié.

| Moment | Texte proposé dans « Ce qui se passe » |
|---|---|
| Préparation, onglets 1 à 3 | « Quand la préparation est terminée, connecte-toi à Forgejo, Woodpecker et Argo CD. Lance la démonstration quand ton public est prêt. » |
| 1. Une faille a un correctif, onglets 4 à 6 | « Voici l’application qui arrive sur la plateforme. Une bibliothèque qu’elle utilise contient une faille connue. Dans Forgejo, Renovate propose la mise à jour qui la corrige. Voyons si l’application fonctionne encore avec cette mise à jour. » |
| 2. Avant l’IA, onglets 7 et 8 | « Dans Woodpecker, les tests passent au rouge. Regardez maintenant le formulaire. Playwright le remplit et clique une seule fois sur “Ajouter”. Combien de lignes apparaissent ? Il en fallait une, on en voit deux. » |
| 3. Après l’IA, onglets 9 à 11 | « Voici ce que l’IA a changé dans le code. On refait exactement les mêmes contrôles. Les tests passent au vert et, cette fois, un clic ajoute une seule ligne. On peut revenir à l’onglet 8 pour comparer. » |
| 4. En production, onglets 12 à 14 | « La plateforme intègre la correction et la déploie automatiquement. Argo CD nous montre que la version attendue est en service. Voici l’application déployée. Qui veut essayer d’ajouter une tâche ? » |

Ces phrases accompagnent le parcours attendu. Les résultats réellement obtenus restent affichés par le suivi existant.

## Périmètre du parcours visuel

Pour les étapes 2 et 3, mettre le navigateur au premier plan avant le premier geste automatique. Garder le résultat à l’écran pendant la pause. Le test de référence remplit le titre, clique sur « Ajouter » et compte les tâches portant ce titre (`tests-ui/tasks.spec.js` de `demo-mcs-ui`). Sa configuration actuelle le lance sans fenêtre visible (`playwright.config.js`). Pour cette démo indépendante, le rejeu visible doit exercer le même test sur la révision annoncée et permettre au public de suivre chaque geste.

Une fois le résultat affiché, la page des tâches de la démo existante conserve la liste rendue. Passer à un autre onglet suffit pour la laisser telle quelle. Comme dans la recette rapide, chaque ouverture suivante crée un nouvel onglet. Le scénario garde également ouverte la page pilotée par Playwright après la fin du test, y compris après l’échec attendu. La comparaison se fait en revenant aux onglets 8 et 11 pendant la présentation.

Les quatre pauses de chapitre et la pause initiale donnent la main au présentateur. Dans chaque chapitre, laisser le temps de lire le résultat Woodpecker et de suivre les gestes au premier plan. La démonstration réussit si les deux régressions attendues sont réellement observées avant réparation, puis si les mêmes contrôles réussissent sur la version corrigée et si cette version sert l’application finale. Si une preuve manque, indiquer laquelle et conserver les résultats disponibles. L’effort porte sur ce parcours dans le projet dédié.

Le parcours proposé ouvre le détail des corrections dans son propre onglet avant les deux contrôles de l’étape 3. Les onglets Woodpecker 7 et 10, puis les onglets de l’application 8 et 11, permettent deux comparaisons directes.

## Choix de conception du 23 novembre

- Les propositions B et C ci-dessus étaient les alternatives initiales. La démo demandée a son propre scénario et son propre état. Sa préparation et son nettoyage ciblent uniquement ses ressources.
- La démo dédiée doit obtenir les deux résultats automatiques sur la révision de Renovate avant de laisser intervenir l’IA. Un échec des tests unitaires doit donc laisser le rejeu Playwright aller à son terme. La console présente les résultats réellement obtenus pour chaque contrôle. Le public peut réserver son propre essai à l’application déployée en fin de parcours.
- À l’étape 4, attendre que la version promue soit prête en production. La console pourra alors ouvrir un port libre sur la boucle locale du Mac et le relayer vers le port HTTP du déploiement de la démo avec `kubectl port-forward`. Le navigateur joint ainsi l’application du cluster. L’adresse reste utilisable pendant que le relais tourne et la console ferme le relais à la fin de la démonstration.
- Le contrat de référence (`code/mca/acceptance/demo-mcs-ui/contract.yaml`) et son serveur (`index.js`) concordent sur le port 3000. Le plan de recette existant utilise déjà le relais vers un déploiement de production. Une adresse stable en `.local` demanderait en plus une route HTTP et la résolution du nom sur le Mac, comme le prévoient déjà les configurations de Forgejo et de Woodpecker pour leurs propres noms. La faisabilité de l’accès local est étayée par le dépôt. L’ouverture de bout en bout sur le nouveau projet reste à prouver lors de sa réalisation.

## 1. Lancer la démonstration quand la plateforme est en Pause

Le présentateur ouvre le menu Tests puis demande à l’IA de réparer après avoir montré le doublon. En Production, la retenue du projet permet ce geste. En Pause, la règle actuelle de la plateforme bloque toutes les réparations, fusions et promotions. Un Mac dont le cluster vient de démarrer peut être en Pause. Le but est que le présentateur sache avant de commencer si les quatre chapitres pourront aller au bout, en préservant les autres recettes.

| Choix | Présentateur et administrateur | Développeurs et applications | Effort et réversibilité |
|---|---|---|---|
| 1.1 Préparer le banc en Production | La console signale le prérequis dès le départ. L’administrateur décide du moment où passer le banc en Production. | En Pause les projets restent retenus. Le passage explicite en Production reprend le traitement normal des projets. | Contrôle de départ local au scénario, retirable. Le changement de mode peut lancer des traitements. |
| 1.2 Faire une exception pendant la présentation | Le présentateur peut partir en Pause. Seule la démonstration peut réparer, fusionner et déployer pendant cette session. | Les autres projets et leurs propositions restent retenus. La signification de la Pause comporte désormais une exception pour le projet de présentation. | Modification des décisions du contrôleur et vérifications de l’isolation. Une suppression ultérieure de l’exception revient à la règle actuelle. |

La décision touche l’exploitation du banc et le parcours de démarrage. Pour une première démonstration sur le banc prévu, le superviseur recommande 1.1 pour conserver la garantie de la Pause et préparer le banc avant l’arrivée du public. En attendant, l’exécuteur peut réaliser les comparaisons et leurs contrôles depuis Production. La réception d’un lancement en Pause reste ouverte.

Détails techniques pour l’agent. Au commit `711ffcb5`, `code/mca_controller.py`, fonctions `demo_hold`, `start_repair` et `platform_pause_lever`. La Pause prime sur les portes par projet. Sa levée générale approuve les pipelines bloqués des dépôts concernés. Le comportement attendu en Pause est décrit dans `docs/manuals/administrator/business-rules.md` (MCA-204).

## Arbitrages de mise en service du worker corrigé (2026-11-23)

### Présentation fonctionnelle

1. **De quoi parle-t-on fonctionnellement ?** De la mise en service sur le Mac de démonstration (`FastBookPro`) du correctif de l'agent de réparation automatique, afin de relancer la démonstration simplifiée du menu Tests et de vérifier que l'IA corrige à la fois les tests unitaires et le défaut d'interface dès la première tentative avant la fusion.
2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?**
   - **Problème A (mise à jour de l'image de l'agent de réparation sur le banc)** : aujourd'hui le code corrigé et ses tests sont prêts et poussés sur la branche de l'issue, mais la plateforme sur `FastBookPro` exécute encore l'ancienne image de l'agent de réparation (qui ne montre pas le défaut d'interface à l'IA avant qu'elle propose son correctif et n'exige pas la validation d'interface dans sa règle finale). Ce problème survient tant que les nouvelles images locales ne sont pas reconstruites dans le cache du Mac puis déployées via la gouvernance GitOps locale. Les autres démonstrations et les tests hors cluster fonctionnent déjà.
   - **Problème B (espace disque disponible sous le seuil avant mise à jour d'images)** : aujourd'hui le disque de `FastBookPro` dispose de 85 Go libres alors que la procédure de mise à jour des images exige au moins 100 Go libres pour éviter une saturation pendant la construction et le chargement des images dans les machines virtuelles. Ce problème survient uniquement avant une reconstruction d'images sur ce Mac ; la plateforme en Pause fonctionne normalement par ailleurs.
3. **Quel problème veut-on résoudre ?** Disposer d'au moins 100 Go libres sur `FastBookPro`, y mettre en service l'image corrigée de l'agent de réparation sans recréer le cluster, puis prouver par une séance neuve du menu Tests que la première tentative de l'IA corrige les deux défauts (tests unitaires et parcours d'interface à une ligne par clic) avant de proposer la fusion de MCA-401.
4. **Quelles sont, fonctionnellement, les réponses proposées ?**
   - **Question 1 (mise en service de l'image corrigée sur `FastBookPro`)** :
     - **1.1 (Recommandée)** : autoriser la mise à jour du cache local d'images sur `FastBookPro` puis l'alignement et la fusion de l'unique PR d'infrastructure locale nécessaire pour activer l'image corrigée du worker. L'utilisateur pourra ensuite voir la nouvelle séance de démonstration utiliser immédiatement le worker corrigé.
     - **1.2** : ne pas toucher au cache ni au dépôt d'infrastructure local maintenant ; le banc reste sur l'ancienne image et la preuve réelle de l'étape 3 reste bloquée jusqu'à une mise à jour ultérieure.
   - **Question 2 (retrouver au moins 100 Go libres sur `FastBookPro`)** :
     - **2.1 (Recommandée)** : autoriser l'agent à lancer la récupération des blocs déjà libres dans les disques virtuels du cluster, puis remesurer l'espace disponible sur le Mac. Si le seuil de 100 Go est atteint, on passe aussitôt à la mise en service ; sinon l'agent rend la main pour libérer le complément.
     - **2.2** : l'utilisateur libère lui-même l'espace sur `FastBookPro` (sans intervention de maintenance sur les disques des machines virtuelles) puis prévient l'agent pour reprendre.

### Question 1 — Autoriser la mise à jour du cache d'images local et la PR d'infrastructure locale associée

- **Situation actuelle** : sur `FastBookPro`, le contrôle de gouvernance et les tests du cache signalent que les deux images locales de l'agent de réparation sont périmées par rapport au code de la branche (`0d0b1d95`). La plateforme exécute encore l'image précédente.
- **Question et motif d'arbitrage** : autorisez-vous la reconstruction du cache d'images local sur `FastBookPro`, puis l'alignement et la fusion de la seule nouvelle PR d'infrastructure locale nécessaire pour servir l'image corrigée du worker ? La règle du projet interdit de modifier le cache local d'images et de fusionner une PR sans votre accord explicite (exploitation du banc et gouvernance).

| Option | Ce qui se passe | Développeurs | Administrateur | Applications dans la chaîne | Coût et réversibilité |
|---|---|---|---|---|---|
| 1.1 Mettre à jour le cache et fusionner la seule PR d'infra locale (Recommandée) | Les deux images du worker sont reconstruites (couches système en cache), injectées sur le banc et activées via une seule PR d'infra locale fusionnée. | Aucun changement de contrat ni de workflow ; les PR bénéficient du diagnostic complet dès la 1re tentative. | ≈ 5 à 10 min de reconstruction/alignement ; 1 PR d'infra locale tracée dans le dépôt GitOps du banc ; contrôle complet `check_all.sh` repasse 100 % vert. | Seules les réparations lancées ensuite utilisent le nouveau worker ; aucun redéploiement des applications déjà en production. | Faible coût ; réversible par retour au commit précédent du dépôt d'infra local. |
| 1.2 Ne pas toucher au cache ni au dépôt d'infra local | Le banc reste sur l'ancienne image du worker. | Aucun changement visible ; le défaut observé à la séance de 20:01 persiste sur le banc. | Aucune opération sur le Mac. | Les applications de démonstration ne peuvent pas valider la réparation en 1re tentative. | Coût nul ; réversible à tout moment. |

- **Si vous ne décidez pas** : le banc reste en Pause sur l'ancienne image, le contrôle du cache reste en échec sur les deux archives worker et la preuve réelle de l'étape 3 ne peut pas être jouée.
- **Recommandation** : **1.1**, seule voie qui permet d'exécuter le contrôle complet au vert et la séance réelle de validation de MCA-401.
- **Tâches bloquées / non bloquées** : bloquées : reconstruction d'images, `check_all.sh` 100 % vert, séance réelle sur `FastBookPro` ; déjà terminées : audit, correctif worker, 62 tests indépendants et tests hors cluster (`0d0b1d95`).

Détails techniques pour l'agent : `.local/offline-images/` (refus sans accord, `AGENTS.md` §2), `bin/offline_images_download_script_kiac_mca.sh` (nouvelles empreintes `mca-repair-node:src-7e34490aa31c145c` et `mca-ui-runner:src-d6174ef470986efc`), puis `bin/mca-init-day0-kiac_mca.sh --governance-align` et fusion de la PR d'infra locale associée (`AGENTS.md` §1).

### Question 2 — Autoriser la récupération d'espace disque des machines virtuelles (`FastBookPro` à 85 Go libres)

- **Situation actuelle** : `/System/Volumes/Data` sur `FastBookPro` affiche 85 Go libres (91 % utilisés), sous le seuil de 100 Go libres exigé avant une reconstruction d'images.
- **Question et motif d'arbitrage** : autorisez-vous le compactage des disques virtuels du cluster (rendre au Mac les blocs déjà libérés dans les VM) ou préférez-vous libérer l'espace vous-même ? Cette maintenance lance une opération privilégiée sur les nœuds du cluster (exploitation et disque hôte).

| Option | Ce qui se passe | Développeurs | Administrateur | Applications dans la chaîne | Coût et réversibilité |
|---|---|---|---|---|---|
| 2.1 Autoriser le compactage des blocs libres des VM puis remesurer (Recommandée) | Les blocs déjà libres à l'intérieur des VM sont rendus à macOS sans supprimer aucune donnée ni aucun volume, puis l'espace libre est vérifié. | Aucun impact. | ≈ 1 à 2 min, aucune donnée supprimée ; si le gain reste sous 100 Go libres, un complément manuel vous sera signalé. | Aucune coupure des applications ni suppression de données. | Très faible coût ; opération non destructive. |
| 2.2 Libérer l'espace manuellement sur le Mac | Aucune opération sur les disques des VM ; vous libérez au moins 15 Go sur le Mac puis nous donnez le feu vert. | Aucun impact. | Temps manuel de nettoyage sur le Mac ; contrôle total de ce qui est supprimé. | Aucun impact. | Dépend des fichiers choisis par l'utilisateur. |

- **Si vous ne décidez pas** : la reconstruction d'images reste bloquée par le seuil des 100 Go libres.
- **Recommandation** : **2.1** d'abord (rapide et sans suppression de données), complétée si besoin par un nettoyage manuel.
- **Tâches bloquées / non bloquées** : bloquée : mise à jour du cache d'images ; non bloquées : code et tests déjà commitées et poussés.

Détails techniques pour l'agent : `df -h /System/Volumes/Data` = 85 GiB disponibles le 2026-11-23 ; commande envisagée : `bin/mca-init-day0-kiac_mca.sh --trim-nodes`, suivie d'une nouvelle mesure `df -h`.
