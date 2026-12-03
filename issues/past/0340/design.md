# Retirer un projet : qu'il n'en reste rien sur la plateforme

Décision déjà prise par l'utilisateur (01/11/2026, fil d'MCA-331, repris dans le fil de cette issue) : quand on retire un projet, les
copies de son code gardées par le contrôleur sont effacées avec lui. Ce document pose la seule question qui reste : **par quel chemin un
vrai projet est-il retiré ?** (Rédigé d'abord pour MCA-331, que cette issue reprend en entier.)

## 1. Situation actuelle

Il existe deux sortes de projets, et deux façons de les retirer.

- **Projets de démonstration** (`demo-break`, `demo-vuln`, ceux de la recette) : une commande fait tout,
  `bin/acceptance_mca.sh project remove NOM`. Elle efface le dépôt, le GitOps, Woodpecker, SonarQube, le contrat, puis demande au
  contrôleur d'oublier le projet (route `forget-project`). Seul manque : les copies du code (« archives »), qui restent 14 jours.
  C'est ce que corrige cette issue.
- **Vrais projets** (déclarés dans `config/projects.yaml`) : **aucune commande**. Le manuel (`docs/manuals/administrator/projects.md`)
  dit de tout supprimer à la main (dépôt Forgejo, dossiers GitOps, entrée Woodpecker, entrée de `projects.yaml`), puis de rejouer le
  Day-0. **Personne ne demande alors au contrôleur d'oublier le projet** : seul le kit de recette appelle `forget-project`
  (`bin/acceptance_mca.sh`). Le contrôleur garde donc, sans limite de durée, les tâches, dettes de sécurité et scans du projet
  retiré ; il ne retire une ancienne tâche que si une nouvelle PR reprend son numéro (`code/mca_controller.py`,
  `retire_recycled_task`). Les copies du code, elles, partent au bout de 14 jours.

Pour ajouter un vrai projet, en revanche, une commande existe : déclarer le projet dans `config/projects.yaml`, créer son dépôt avec son
code et sa base GitOps, puis `bin/mca-init-day0-kiac_mca.sh --add-project NOM`.

## 2. Question, et pourquoi c'est à l'utilisateur de décider

**Le retrait d'un vrai projet doit-il, lui aussi, ne rien laisser sur la plateforme, et par quel moyen ?** C'est un choix de périmètre
et d'exploitation : il fixe ce que l'administrateur aura à faire le jour où il retirera un projet, et ce qui restera de ce projet.

## 3. Options

### 3.1 Projets de démonstration seulement
- *Ce qui se passe* : `project remove` efface aussi les copies du code. Un vrai projet retiré à la main laisse, comme aujourd'hui, ses
  tâches et ses dettes dans la mémoire du contrôleur, sans limite, et ses copies de code pendant 14 jours.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : rien de nouveau à faire ; le contrôleur garde la trace des projets retirés à la main.
- *Pour les applications qui passent dans la chaîne* : aucun effet sur ce qui est déployé.
- *Coût* : le plus faible (une correction et son test). *Réversibilité* : totale.

### 3.2 En plus, une étape « faire oublier le projet au contrôleur » dans le retrait à la main
- *Ce qui se passe* : le manuel ajoute une étape à la procédure manuelle (une commande à taper) ; le contrôleur oublie alors le projet et
  efface ses copies de code, comme pour un projet de démonstration.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : une étape de plus à ne pas oublier, dans une procédure déjà longue et entièrement manuelle ; un oubli
  laisse la même trace qu'aujourd'hui.
- *Pour les applications* : aucun effet sur ce qui est déployé.
- *Coût* : faible (la correction de 3.1, une petite commande, le manuel). *Réversibilité* : totale.

### 3.3 Une vraie commande de retrait, symétrique de `--add-project`
- *Ce qui se passe* : `bin/mca-init-day0-kiac_mca.sh --remove-project NOM` (nom proposé) fait tout en une fois, avec une
  confirmation où l'on tape le nom du projet : dépôt, GitOps, Woodpecker, SonarQube, contrat, oubli par le contrôleur, copies du code.
  La procédure manuelle disparaît du manuel.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : une seule commande, avec son contrôle (comme le veut la règle du préflight, `AGENTS.md` §6, point 9) ;
  rien ne peut être oublié.
- *Pour les applications* : la production du projet retiré s'arrête au moment de la commande, comme avec le retrait manuel.
- *Coût* : le plus élevé (une commande destructrice, ses tests, sa confirmation, le manuel), à estimer au moment du plan ; elle peut
  reprendre une grande partie de `project remove`. *Réversibilité* : totale pour le code ; un projet retiré, lui, ne se récupère pas
  (c'est le but).

## 4. Décision prise (08/11/2026)

L'utilisateur a choisi la commande de retrait (option 3.3, répondue « 1.1 » dans le chat), avec une vérification finale « il ne reste
rien », que reprend aussi la remise à zéro de la recette : « donc il semble que ce soit 1.1, donc ok ». Sa demande de fond : « lorsque
l'on arrive sur une recette, on n'est pas tout l'historique précédent dans woodpecker forgejo, sonar ... je veux que quand on lance une
recette on reparte de zéro proprement. » Il a choisi aussi l'option « 2.2 », avec une réserve : « 2.2 mais éparge les téléchargements !
ça ne sert à rien de tout rechanger. L'idée c'est juste d'avoir des fils d'historiques vierges pour pas que l'on récupère les anciennes
campagnes de derrière. » Les citations complètes sont dans le fil de l'issue.

Ce qui en découle : la correction de 3.1 (copies du code effacées au retrait) ; la commande
`bin/mca-init-day0-kiac_mca.sh --remove-project NOM`, avec confirmation en tapant le nom du projet et une vérification finale
GO ou NO-GO ; une remise à zéro de la recette qui part d'historiques vierges dans Forgejo, Woodpecker et SonarQube, sans rien
retélécharger (ni script 1, ni images, ni installation).

## 5. Recommandation d'origine, devenue décision

**3.3**, dans cette issue (posée à l'étiquette `high priority` par l'utilisateur). C'est la seule option où le retrait d'un vrai projet
ne dépend pas de la mémoire de l'administrateur, et elle suit la règle du projet (« une mise en service en une commande »). La correction
de 3.1 (copies du code effacées) en est la première étape : la nouvelle commande la réutilise. L'utilisateur l'a retenue le 08/11/2026
(§4).

## 6. Tâches bloquées et tâches qui avancent

- Peut avancer sans réponse : la correction de 3.1 (effacer les copies du code au retrait d'un projet), décidée par l'utilisateur, sur
  son accord d'exécution.
- Attend la réponse : la procédure de retrait d'un vrai projet (manuel, ou nouvelle commande).

*Détails techniques pour l'agent* : `forget_project` (`code/mca_controller.py`) doit effacer `bundles/<dépôt>-*.tgz` et les captures
`ui-artifacts` du projet ; `retire_recycled_task` ; appel de `forget-project` dans `bin/acceptance_mca.sh` (retrait et remise à zéro) ;
manuel `docs/manuals/administrator/projects.md` ; tableau des commandes `docs/manuals/commands/all-commands.md` §2.4 (lu par la console).

## 7. Essais réels : jusqu'où les jouer sur la plateforme actuelle (question 1, 08/11/2026)

### 7.1 Situation actuelle
Le code, les tests et les manuels sont faits et le contrôle complet est vert (fil de l'issue). Il manque les essais sur une vraie plateforme : remettre la recette à zéro deux fois de suite, ajouter puis retirer un projet de démonstration, regarder avant et après ce qui reste dans Forgejo, Woodpecker et SonarQube. Deux choses empêchent de les jouer : (1) Woodpecker refuse le jeton enregistré dans ce dossier (réponse 401, il vient d'une autre installation) : sans lui, la remise à zéro s'arrête net avant de rien toucher, comme voulu ; le recréer passe par le navigateur et revient à l'utilisateur. (2) La plateforme `mca-cluster` est d'une ancienne génération : son contrôleur n'efface pas encore les copies du code d'un projet retiré (il lui manque la correction de cette issue), et la vérification finale d'MCA-352 (`--verify`) s'arrête avant son résumé parce que le cache d'images de ce dossier date du 30/10. Les noms `*.local` du Mac sont maintenant à jour (fait par l'utilisateur) et Forgejo répond.

### 7.2 Question, et pourquoi c'est à l'utilisateur de décider
Faut-il jouer les essais réels sur la plateforme telle qu'elle est (une fois le jeton recréé), ou d'abord la moderniser (reconstruire le cache d'images, remplacer le contrôleur, voire réinstaller) ? C'est un choix de temps, de téléchargements et de risque pour votre plateforme d'essai ; reconstruire le cache d'images et réinstaller font partie des gestes interdits à l'agent sans demande explicite (`AGENTS.md` §2).

### 7.3 Options
**7.3.1 Seulement le jeton, essais sur la plateforme telle qu'elle est (contrôleur ancien)**
- *Ce qui se passe* : vous recréez le jeton ; je joue : inventaire avant, remise à zéro de la recette deux fois de suite, ajout et retrait de `demo-break`, vérification « il ne reste rien » à chaque fois, inventaire après. Pas de téléchargement, pas de réinstallation.
- *Pour les développeurs* : rien ne change pour eux ; la recette qu'ils lanceront ensuite part d'historiques vierges.
- *Pour l'administrateur* : un geste dans le navigateur (le jeton), puis rien à faire ; durée d'environ une heure de mon côté ; les dépôts d'infra, de GitOps et de démonstration sont recréés à neuf (c'est ce que vous avez demandé), la plateforme est rendue en Pause.
- *Pour les applications dans la chaîne* : aucune application réelle n'est touchée ; la production de démonstration garde sa même image.
- *Ce qui reste non prouvé* : l'effacement des copies du code sur le cluster (prouvé seulement par les tests du code) et l'essai réel du verdict de `--verify` : ces deux cases restent ouvertes.
- *Coût et réversibilité* : le plus faible ; rien de plus que la remise à zéro que vous avez demandée.

**7.3.2 Le jeton, plus la reconstruction du cache d'images et le remplacement du contrôleur**
- *Ce qui se passe* : en plus de 7.3.1, je reconstruis le cache d'images de ce dossier (le script de téléchargement des images, environ 5,6 Go d'après le manuel d'exploitation, durée non mesurée ici) puis je recharge le contrôleur avec la nouvelle image : la suppression des copies du code est alors prouvée sur le cluster. J'essaie `--verify` ; sur une plateforme d'ancienne génération il peut afficher le verdict d'échec plutôt que le vert (ce qui prouve la forme « ne fonctionne pas entièrement » et pas la forme verte).
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : téléchargements et disque (401 Gio libres aujourd'hui), le cache du 30/10 est remplacé, le contrôleur redémarre ; à la première difficulté de la plateforme ancienne je m'arrête et je le note.
- *Pour les applications dans la chaîne* : le contrôleur redémarre quelques instants (la plateforme est en Pause, donc aucune mise à jour de sécurité n'est en cours).
- *Coût et réversibilité* : élevé en temps et en téléchargement ; l'ancien cache est perdu (il est reconstructible).

**7.3.3 Le jeton, la reconstruction du cache, puis la réinstallation de la plateforme avec le Day-0 actuel**
- *Ce qui se passe* : la plateforme est détruite puis réinstallée (1 à 2 h d'après le manuel) ; elle devient de la génération actuelle (gouvernance, valeurs propres à la plateforme, contrôleur à jour) ; tout se prouve, `--verify` vert compris.
- *Pour les développeurs* : indisponibilité de la plateforme pendant la réinstallation.
- *Pour l'administrateur* : le cluster et tout ce que contient son Forgejo sont détruits, y compris le dépôt `ci-admin/mca` si Forgejo ne le restaure pas depuis une sauvegarde (à vérifier avant) ; deux gestes de votre part (jeton, mot de passe du Mac).
- *Pour les applications dans la chaîne* : la production de démonstration est recréée.
- *Coût et réversibilité* : le plus élevé ; irréversible pour ce qui n'est pas sauvegardé.

### 7.4 Si l'utilisateur ne décide pas
Rien n'est joué : la plateforme reste en Pause, les cases « historiques vierges » et « Essais réels » d'MCA-340 et la case « Essai réel » d'MCA-352 restent ouvertes, l'issue reste dans `present/` avec toutes les preuves de tests déjà faites.

### 7.5 Recommandation
**7.3.1** : c'est le plus petit geste sûr, et il prouve ce qui vous importait (une recette qui repart de zéro dans Forgejo, Woodpecker et SonarQube). Les deux preuves qu'il laisse (copies du code sur le cluster, verdict de `--verify`) sont déjà couvertes par des tests vus échouer puis réussir ; elles se feront sur une plateforme à jour quand vous déciderez de la moderniser, ce que je ne propose pas dans le présent (preuve de concept, règle n° 4). Ce n'est pas une décision approuvée.

### 7.6 Tâches bloquées et tâches qui avancent
- Bloquées par le jeton, quelle que soit l'option : toutes les étapes réelles (inventaire après, remises à zéro, retrait de `demo-break`).
- Bloquées par l'option : l'essai réel de `--verify` (MCA-352) et la preuve sur le cluster de l'effacement des copies du code (7.3.2 ou 7.3.3).
- Ce qui peut avancer sans réponse : rien de plus côté code ; les relevés en lecture seule sont faits.

*Détails techniques pour l'agent* : `bin/mca-init-day0-kiac_mca.sh --finalize` (jeton Woodpecker, `.local/secrets/woodpecker-token.txt`), `--finalize-check` (code 1 tant que la phase 2 n'est pas faite) ; script 1 `bin/offline_images_download_script_kiac_mca.sh` (option `--only controller` avec un cache complet) ; `--reload-controller` ; `bin/reset_mca.sh platform`.

## 8. Essais réels : quand et sur quelle plateforme, alors qu'MCA-350 occupe celle de ce Mac (question 1, 12/11/2026)

### 8.1 Situation actuelle

- **Le code existe déjà.** La branche `mca-340-recette-vierge` (tête `6b4eb28`, 09/11/2026) contient tout ce que vous avez décidé :
  le contrôleur efface les copies du code d'un projet retiré ; un retrait de projet qui s'arrête net plutôt que de réussir à moitié ;
  la recette qui repart d'historiques vierges dans Forgejo, Woodpecker et SonarQube (`bin/acceptance_mca.sh check-clean`) ; la
  commande `--remove-project NOM`. Tests vus échouer puis réussir, contrôle complet vert le 08/11 sur le Mac Studio. L'entrée du fil du
  09/11 à 12:47 (« aucun code n'est écrit ») est inexacte : elle a été écrite sans voir cette branche.
- **Rien n'a été essayé sur une vraie plateforme.** Le 08/11, celle du Mac Studio était d'une ancienne génération (jeton Woodpecker
  refusé, contrôleur ancien) ; à la question 1 du §7 (sur cette plateforme-là), vous avez répondu le 09/11 « je ferais les essais plus
  tard ». Depuis, la plateforme de ce Mac (FastBookPro, `mca-cluster`) a été réinstallée les 9 et 10/11 avec le code actuel, jeton
  Woodpecker et noms du Mac compris, puis mise à jour le 11/11 (MCA-350, lot 7 puis départ du lot 9).
- **La branche a pris du retard.** Elle part du `main` du 08/11 ; `main` a 85 commits de plus. Fusion simulée en lecture seule
  (`git merge-tree`) : 7 conflits. Tous ceux du code viennent d'un doublon : MCA-352 (le verdict de `--verify`) a été codé aussi sur
  cette branche, alors que son autre version est fusionnée dans `main` et l'issue close. Une fois ce doublon annulé (simulé dans un
  clone de `/tmp`), il ne reste que des conflits de fils et de fiches d'issues, à résoudre en gardant toutes les entrées.
- **La plateforme de ce Mac et le dossier `mca` servent à MCA-350**, à qui il ne reste que sa dernière étape (le lot 9, avec les deux
  Mac) ; sa branche porte aussi, pas encore fusionnés dans `main`, MCA-370 (une plateforme de test par clone), MCA-371 et MCA-372.
- La forge de référence du Mac Studio (`forgejostudio`) ne répond pas depuis ce Mac aujourd'hui (connexion expirée) : la copie locale
  de la branche sert de départ.

### 8.2 Question, et pourquoi c'est à l'utilisateur de décider

La règle du projet ne fusionne une branche qu'une fois l'issue prouvée. **Quand et sur quelle plateforme essayer pour de vrai la
recette « à zéro » et le retrait de projet, sans gêner la dernière étape d'MCA-350 ?** C'est un choix d'ordre entre deux chantiers, de
temps machine et de gestes de votre part ; l'essai demande aussi de reconstruire l'image du contrôleur, geste interdit à l'agent sans
votre accord explicite (`AGENTS.md` §2).

### 8.3 Options

**8.3.1 Mise à jour maintenant, essais réels après MCA-350, sur la plateforme de ce Mac**
- *Ce qui se passe* : tout de suite, l'agent d'exécution met la branche à jour avec `main` et la valide hors plateforme, dans son propre
  dossier de `/tmp`, sans toucher au dossier `mca` ni à la plateforme (une session). Quand MCA-350 est fusionnée et que le dossier `mca`
  est revenu sur `main` : une seconde mise à jour (petite), puis les essais réels par l'agent sur la plateforme de ce Mac : contrôleur
  reconstruit avec MCA-340, inventaire avant, deux remises à zéro de la recette de suite, un projet de démonstration ajouté puis retiré
  par `--remove-project`, vérification « il ne reste rien », inventaire après ; plateforme rendue en Pause. Puis fusion sur votre accord.
- *Pour les développeurs* : rien ne change avant la fusion ; ensuite, chaque recette part d'historiques vierges et un projet se retire
  en une commande.
- *Pour l'administrateur* : aucun geste attendu (jeton et noms du Mac déjà en place) ; votre accord, au lancement des essais, pour
  reconstruire l'image du contrôleur ; une à deux heures de machine ; les dépôts d'infra, de GitOps et de démonstration de la plateforme
  d'essai sont recréés à neuf (ce que vous avez demandé le 08/11).
- *Pour les applications dans la chaîne* : aucune application réelle touchée ; la production de démonstration garde son image.
- *Coût* : deux mises à jour de la branche ; MCA-340 attend la fin d'MCA-350 pour ses essais et sa fusion. *Réversibilité* : totale
  jusqu'à la fusion.

**8.3.2 Maintenant, sur une plateforme à part, installée pour l'essai**
- *Ce qui se passe* : la branche d'MCA-340 est posée sur celle d'MCA-350 (qui apporte « une plateforme par clone ») ; l'agent installe
  une plateforme de test complète depuis son propre dossier, avec son propre contrôleur, joue les mêmes essais, puis la retire.
  MCA-340 se fusionne juste après MCA-350.
- *Pour les développeurs* : comme 8.3.1.
- *Pour l'administrateur* : deux gestes de votre part pendant l'essai : créer le jeton Woodpecker de cette nouvelle plateforme dans le
  navigateur, et basculer les noms du Mac vers elle puis les rétablir (mot de passe du Mac, deux fois) ; une troisième plateforme
  tourne sur le Mac pendant l'essai (durée d'installation non mesurée ici) ; la plateforme d'MCA-350 n'est pas touchée.
- *Pour les applications dans la chaîne* : aucune touchée.
- *Coût* : le plus élevé en temps machine et en gestes ; la fusion d'MCA-340 reste liée à celle d'MCA-350. *Réversibilité* : totale
  (la plateforme d'essai est retirée).

**8.3.3 Maintenant, sur la plateforme de ce Mac, MCA-350 mise en attente**
- *Ce qui se passe* : le dossier `mca` passe sur MCA-340 le temps des essais (contrôleur reconstruit, mêmes essais), puis revient sur
  MCA-350 avec une seconde reconstruction du contrôleur avant son lot 9.
- *Pour les développeurs* : comme 8.3.1.
- *Pour l'administrateur* : aucun geste ; deux reconstructions du contrôleur ; le lot 9 d'MCA-350 partira d'une plateforme dont les
  dépôts ont été recréés par la recette d'MCA-340, et dont la preuve devra nommer ce nouvel état.
- *Pour les applications dans la chaîne* : aucune touchée.
- *Coût* : moyen ; risque de retarder ou de brouiller la dernière étape d'MCA-350. *Réversibilité* : bonne, au prix d'une
  reconstruction de plus.

### 8.4 Si l'utilisateur ne décide pas

Rien ne bouge : la branche reste au 08/11 et prend encore du retard sur `main` ; MCA-340 reste dans `present/`, ses cases
« historiques vierges » et « essais réels » ouvertes ; les recettes continuent de garder l'historique des campagnes précédentes.

### 8.5 Recommandation

**8.3.1.** Elle ne gêne pas MCA-350, ne vous demande aucun geste, et la mise à jour faite tout de suite dit dès maintenant si le code du
08/11 marche encore sur le `main` d'aujourd'hui. Ce n'est pas une décision approuvée.

### 8.6 Tâches bloquées et tâches qui avancent

- Bloqués par la réponse : `plan.md` et `supervision.md` (l'ordre des lots et leurs prompts en dépendent), donc toute exécution.
- Peut avancer sans réponse : rien côté code ; la recherche est faite (fil, 12/11/2026).

### 8.7 Décision (12/11/2026)

L'utilisateur a répondu « 1.1 » dans le chat, c'est-à-dire l'option 8.3.1 : la branche est mise à jour avec `main` tout de suite,
hors plateforme ; les essais réels se font sur la plateforme de ce Mac après la fusion d'MCA-350. La suite est dans `plan.md` et
`supervision.md`.

*Détails techniques pour l'agent* : branche de départ `forgejostudio/mca-340-recette-vierge` (`6b4eb28`) ; doublon d'MCA-352 = commit
`dbfbda6` (Day-0 `print_verdict`, `code/tests/test_day0_generation.sh`, `docs/manuals/administrator/verification.md`,
`docs/manuals/commands/all-commands.md`), à annuler par `git revert` sans son fil d'MCA-352 ; fiches en conflit : `issue.md` et
`comments.md` de cette issue, `issue.md` d'MCA-352 (close sur `main`) et le fil d'MCA-352 à son ancien emplacement (retiré sur `main`) ;
la branche déplace MCA-339 et MCA-357 dans `future/` (décision du 08/11). Essais : skill `controller-short-cycle` (ou
`bin/offline_images_download_script_kiac_mca.sh --only controller` puis `--reinstall-infra-repo` sur `mca-cluster`),
`bin/acceptance_mca.sh project add demo-break`, `CONFIRM_REMOVE_PROJECT=demo-break bin/mca-init-day0-kiac_mca.sh --remove-project
demo-break`, `CONFIRM_RECETTE=1 bin/reset_mca.sh acceptance` deux fois, `bin/acceptance_mca.sh check-clean`. Option 8.3.2 :
`--init-clone` et `--cache-from` (MCA-370, branche `mca-350-reseau-local`).

## 9. Le profil d'essai d'MCA-367 resté dans le dossier `mca` bloque la remise à zéro (question 1, 12/11/2026, 11:49)

### 9.1 Situation actuelle

Le dernier prompt (`supervision.md` §8) s'est arrêté à l'étape A4 : la remise à zéro de la recette a refusé de commencer, « jeton Woodpecker absent ou refusé (HTTP 401) … Rien n'a été fait » (fil, entrée de l'exécution du 12/11). Le contrôleur d'MCA-340 est déjà en service sur `mca-cluster`, qui est en Pause ; le dossier `mca` est sur la branche ; rien n'est fusionné.

Cause, vérifiée par la planification (lecture des noms et des chemins seulement, aucun secret lu) : le fichier `.local/fast.env` du dossier `mca` est le profil du banc qu'MCA-367 (close) y a écrit pour sa campagne du 06/11 (fil d'MCA-367 : « Le profil local mca367-banc.env sera repris dans .local/fast.env ») et qui n'a jamais été retiré. Toute commande qui charge ce fichier (les recettes GitOps, la remise à zéro par `code/mca/acceptance/gitops_prepare.py`) prend ses valeurs :
- le jeton Woodpecker `.local/mca367-woodpecker-token.txt`, d'une installation antérieure à la réinstallation du 9 et 10/11, refusé (401) ; le jeton valable est celui de `.local/secrets/`, accepté par les commandes directes (`check-clean`, `--reinstall-infra-repo`) ;
- un fichier de mots de passe `.local/mca367-test.secrets.env`, qui n'existe plus ;
- une clé d'IA factice (`.local/state/mca367-omlx-key-test`) et `SKIP_LLM_PREFLIGHT=1` ;
- le nom et le contexte du cluster (`mca-cluster`, `mca-cluster-context`), les mêmes que les valeurs par défaut du dossier.

Sans ce fichier, le dossier reprend ses valeurs par défaut : même cluster, vrais mots de passe, vrai jeton. Le retrait de la plateforme de test GitOps, le 12/11 à 11:04, n'y a ôté que ses trois lignes `MCA_PEER_*` ; une recette GitOps future le recrée elle-même s'il manque.

### 9.2 Question, et pourquoi c'est à l'utilisateur de décider

**Faut-il mettre ce profil de côté pour finir MCA-340 ?** C'est un fichier de configuration du dossier, qui désigne des fichiers de secrets : la règle n° 1 d'`AGENTS.md` réserve sa modification à l'accord de l'utilisateur.

### 9.3 Options

**9.3.1 Le mettre de côté, définitivement, par le prompt de reprise (recommandé)**
- *Ce qui se passe* : le prompt de reprise (`supervision.md` §9) renomme `.local/fast.env` en `.local/fast.env.mca367` (rien n'est effacé ni lu), vérifie que les commandes visent toujours `mca-cluster`, puis rejoue les essais réels à partir de l'inventaire (A3), et, si tout est vert, la fusion et la clôture. Le fichier renommé reste disponible ; vous le supprimerez quand vous voudrez.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : aucun geste, sauf lancer le prompt ; les recettes suivantes utilisent les vrais mots de passe et le vrai jeton, et non plus des valeurs d'essai du 06/11.
- *Pour les applications dans la chaîne* : aucun effet.
- *Coût et réversibilité* : un renommage ; réversible en le renommant dans l'autre sens.

**9.3.2 Ne corriger que la ligne du jeton**
- *Ce qui se passe* : `WOODPECKER_TOKEN_FILE` est changé pour viser `.local/secrets/woodpecker-token.txt` ; le fichier de mots de passe absent, la clé factice et `SKIP_LLM_PREFLIGHT=1` restent actifs pour toutes les commandes qui chargent le profil.
- *Pour l'administrateur* : la remise à zéro passe, mais d'autres commandes continuent de tourner avec des valeurs d'essai ; un nouvel arrêt est possible plus loin (mots de passe).
- *Coût et réversibilité* : une ligne ; réversible.

**9.3.3 Ne rien changer**
- *Ce qui se passe* : MCA-340 reste bloquée avant ses essais réels ; ni fusion ni clôture.

### 9.4 Si l'utilisateur ne décide pas

9.3.3 : la plateforme reste en Pause avec le contrôleur d'MCA-340, le dossier `mca` sur la branche, MCA-340 dans `present/`.

### 9.5 Recommandation

**9.3.1** : le profil est un reste d'une issue close, ses valeurs sont périmées ou absentes, et sans lui le dossier vise le même cluster avec les vrais secrets. Ce n'est pas une décision approuvée.

### 9.6 Tâches bloquées et tâches qui avancent

- Bloqués : les essais réels (A3 à A10), la fusion et la clôture (B1 à B6).
- Peut avancer : rien ; le prompt de reprise est prêt (`supervision.md` §9).

*Détails techniques pour l'agent* : `runtime()` de `code/mca/acceptance/gitops_prepare.py` source `.local/fast.env` avant le Day-0 ; valeurs par défaut du Day-0 : `SECRETS_FILE="${SECRETS_FILE:-$SECRETS_DIR/mca.secrets.env}"`, `WOODPECKER_TOKEN_FILE="${WOODPECKER_TOKEN_FILE:-$SECRETS_DIR/woodpecker-token.txt}"`, `SKIP_LLM_PREFLIGHT="${SKIP_LLM_PREFLIGHT:-0}"` ; sans ce dernier, `--verify` rend 3 si oMLX ne tourne pas (cas accepté en A10).
