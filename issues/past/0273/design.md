# MCA-273 — Conserver le point de départ de la réparation

Proposition du 03/11/2026. Conception seulement : aucun choix ci-dessous n'est une
autorisation d'implémenter. Les faits vérifiés et leurs limites sont dans `research.md`.

## 1. Résultat recherché

Le worker doit transmettre la différence entre **le code enregistré au début de la tentative**
et **les fichiers présents à la fin**, que l'IA ait fait zéro, un ou plusieurs commits locaux.
En cas d'impossibilité de calculer cette différence, il doit annoncer une erreur technique,
pas prétendre que l'IA n'a rien changé.

Trois responsabilités restent séparées :

| Acteur | Responsabilité |
|---|---|
| IA | Modifier les fichiers dans une copie temporaire afin de réparer le code |
| Worker | Garder le point de départ, rejouer les tests et préparer le patch à transmettre |
| Contrôleur | Vérifier ce patch, vérifier que la PR n'a pas changé, puis créer le commit dans Forgejo |

Les commits que l'IA peut créer dans sa copie restent des enregistrements locaux. Ils ne
deviennent ni les commits publiés dans Forgejo, ni la référence servant à calculer le correctif.

## 2. Possibilités considérées

| Possibilité | Ce qui se passe | Effets et coût | Avis |
|---|---|---|---|
| Demander à l'IA de ne jamais commiter | Le calcul reste fondé sur le dernier commit ; on compte sur le respect du prompt | Très peu de travail, mais le défaut revient au premier écart. Développeurs et applications restent exposés à une réparation perdue ; l'administrateur doit expliquer les tentatives inutiles | Insuffisant comme correction |
| Mémoriser l'identifiant du commit initial | Le worker compare toujours les fichiers finaux au même état de départ | Changement local au worker et tests dédiés ; aucune nouvelle action utilisateur, API ou dépendance. La correction peut parvenir à la PR même si l'IA a commité. Revenir à l'ancien worker serait possible mais réintroduirait le défaut | Recommandé pour MCA-273 |
| Reconstruire le patch dans un espace séparé à partir d'une copie initiale conservée | Le calcul ne dépend plus du dépôt Git manipulé par l'IA | Copie supplémentaire, règles d'inventaire et d'exclusion, gestion des liens et des modes, nettoyage et tests supplémentaires. Coût disque lié à la taille des sources, non mesuré. Même résultat visible attendu, mais davantage de mécanismes à exploiter | À réserver à un besoin d'isolation plus large |

Le besoin présent est de rendre fiables les commits ordinaires de l'IA dans la preuve de
concept. La deuxième possibilité résout ce défaut sans introduire un second protocole
d'échange ou une nouvelle chaîne de publication. La troisième ne doit pas devenir une
refonte implicite d'MCA-273.

## 3. Conception recommandée

### 3.1 Enregistrer le départ avant toute transformation

Le worker initialise son dépôt temporaire et crée son premier commit comme aujourd'hui.
Il vérifie le succès de chaque opération nécessaire, puis résout une seule fois
l'identifiant complet de ce commit, immédiatement après sa création et **avant l'installation
des dépendances et le démarrage de l'IA**.

Cet identifiant, nommé par exemple `initial_commit`, reste une valeur locale du programme
pendant toute la tentative. Il n'est pas redemandé à `HEAD` à la fin ; il n'est pas stocké
uniquement dans une branche ou une étiquette que l'IA pourrait déplacer. Une erreur à cette
étape empêche de lancer l'IA : sans référence de départ, son résultat ne pourrait pas être extrait.

Le commit de la PR communiqué par le contrôleur (`task["sha"]`) est différent de ce commit
local : l'archive n'inclut pas l'historique Git de Forgejo. Utiliser directement cet identifiant
distant dans le nouveau dépôt local ne serait donc pas une solution.

La référence précède l'installation afin de ne pas faire disparaître les éventuelles
modifications des sources faites par cette installation. Les dépendances et fichiers de
travail exclus restent soumis aux règles actuelles ; aucun ajout forcé de tous les fichiers.

### 3.2 Récupérer le résultat complet après les tests

À la fin du travail de l'IA, le worker rejoue la commande de test du contrat. Si elle échoue,
il conserve le comportement existant : aucun patch soumis pour publication.

Si les tests passent, le worker vérifie que sa référence initiale existe toujours, met à jour
l'index avec les fichiers finaux, puis calcule la différence entre cet index et **l'identifiant
initial mémorisé**. L'index est la sélection de fichiers que Git sait comparer ; il est
rafraîchi à la fin pour ne pas dépendre de ce que l'IA y aurait préparé précédemment.

Ainsi, le résultat inclut ensemble les changements déjà commités et ceux qui ne le sont pas
encore. Il décrit le résultat net : si une modification a été faite puis annulée, elle n'a
pas à être publiée. Il inclut les créations non ignorées, les modifications et les suppressions
suivies par Git. Un fichier interdit n'est pas retiré discrètement du patch : le contrôleur
doit pouvoir refuser le résultat complet selon ses règles actuelles.

**Détails techniques pour l'agent** : résolution initiale par `git rev-parse --verify HEAD^{commit}` ;
vérification finale de cet objet ; `git add -A`, puis `git diff --cached --binary <initial_commit> --`.
Les appels Git qui extraient le résultat séparent stdout et stderr, vérifient les codes de
sortie et utilisent des arguments structurés, sans construire une commande shell avec
l'identifiant. Le patch complet ne passe jamais par le helper qui tronque la sortie à
4 000 caractères. Forcer une sortie applicable, sans couleur, conversion textuelle ni helper
de diff externe. Ne pas employer `--exit-code` pour décider si l'extraction a réussi.

Ne pas remplacer `HEAD` par `HEAD~1` : cela manquerait les premières modifications après
plusieurs commits et ne résoudrait pas l'amendement du commit initial. Ne pas comparer
uniquement deux commits : cela manquerait les derniers changements non commités.

### 3.3 Distinguer absence de correction et panne de collecte

| Observation | Rapport proposé | Effet |
|---|---|---|
| Préparation Git ou lecture du commit initial impossible | `infra`, raison précise et sans données sensibles | IA non lancée ; traitement technique existant du contrôleur |
| Tests finaux en échec | `no_patch`, motif actuel | Règles actuelles de réparation, aucune publication |
| Référence initiale devenue illisible, ajout à l'index impossible, calcul du patch en échec ou délai Git dépassé | `infra`, motif « préparation du correctif impossible » précisant l'étape | Aucun contenu partiel envoyé ; relances techniques déjà bornées par le contrôleur |
| Calcul réussi et aucune différence finale | `no_patch`, motif décrivant l'absence de différence avec le départ | Pas de commit artificiel |
| Calcul réussi, différence non vide et tests réussis | `patch`, différence complète | Contrôles et publication habituels par le contrôleur |

Un échec Git reste une erreur même si stdout contient un fragment de patch. Ne jamais
recalculer silencieusement contre le `HEAD` courant en cas de perte de la référence initiale.
Ne pas recopier les sorties Git brutes dans le motif : elles peuvent contenir du code ou des
données du projet. Nommer l'opération et, si disponible, son code de sortie suffit.

L'erreur technique utilise le protocole existant, sans créer de nouveau statut. Elle ne donne
pas droit à des relances infinies : le compteur technique et son plafond restent inchangés.
Une erreur non transitoire de l'IA survenue après une correction reste récupérable selon
MCA-20 : tests réussis, collecte réussie et patch non vide permettent de soumettre le résultat.
Le délai maximal de l'IA et les pannes transitoires du modèle gardent leur traitement actuel.

### 3.4 Conserver le contrôle de publication

Le worker transmet le même type de rapport qu'aujourd'hui. Le contrôleur ne reçoit pas
l'historique des commits de l'IA et n'accorde pas plus de confiance à un patch parce qu'il a
été commité localement.

Les règles de chemins, de tests protégés, de dépendances et de taille du patch restent
appliquées par le contrôleur. Il vérifie toujours que la PR pointe sur le commit analysé.
Si elle a changé, il refuse le patch. Une correction acceptée est commitée par le contrôleur
et repasse dans la CI avant de poursuivre la chaîne.

## 4. Preuves à obtenir lors de l'implémentation

Les cas ci-dessous sont des critères de conception, pas des tests déjà écrits ou exécutés.
Les preuves du calcul doivent utiliser de vrais dépôts Git temporaires et appeler le code
du worker ; simuler seulement la chaîne de caractères d'une commande ne prouverait pas le résultat.

| Cas | Résultat exigé |
|---|---|
| Correction sans commit | Patch complet, applicable au code de départ |
| Même correction entièrement commitée par l'IA | Même résultat final après application du patch |
| Plusieurs commits, puis dernières modifications non commitées | Toutes les modifications nettes transmises |
| Fichier ajouté à l'index puis encore modifié par l'IA | Dernier contenu du fichier transmis |
| Commit initial amendé, objet initial encore disponible | Comparaison avec le départ mémorisé, pas avec le commit amendé |
| Création non ignorée, suppression, renommage ordinaire | Application du patch reproduisant l'état final des fichiers concernés |
| Correction puis retour au contenu initial | Vrai patch vide, `no_patch` |
| Nouveaux fichiers ignorés, dont les dépendances installées | Pas d'ajout involontaire dans le patch |
| Patch de plus de 4 000 caractères, inférieur à la limite du contrôleur | Aucune troncature, patch applicable |
| Échec de préparation, référence absente, index bloqué, erreur de diff ou délai dépassé | Rapport `infra`, aucun faux succès ou « aucun changement » |
| Tests finaux en échec malgré des commits locaux | Aucun patch soumis pour publication |
| IA arrêtée sur une erreur non transitoire après correction | Conservation du comportement MCA-20 |
| Changement interdit commité par l'IA | Changement visible dans le patch et refus par les garde-fous existants |
| PR distante modifiée pendant la réparation | Refus par le contrôleur, sans écrasement de la branche distante |

Le test central doit échouer avec le calcul actuel contre `HEAD`, puis réussir avec la
référence fixe. Son verdict se fonde sur les fichiers obtenus après application du patch à
une copie du départ, pas seulement sur une recherche de texte dans le patch.

Un essai du parcours du worker avec agent et échanges HTTP simulés doit également prouver
que le commit initial est capturé avant l'agent et que les erreurs Git sont réellement
transformées en rapports. Les tests existants du contrôleur seront réutilisés pour les
garde-fous ; un manque de couverture avéré devra être explicité avant d'étendre le périmètre.

La correction devra ensuite passer `bin/check_all.sh`, puis une preuve avec l'image du
worker reconstruite. La preuve précise « l'IA fait un commit » doit rester déterministe,
avec une simulation contrôlée ; une réparation par le vrai modèle complète cette preuve
mais ne peut garantir qu'il choisira spontanément de commiter. Cette recette réelle sera
organisée sans perturber MCA-354. Aucun test ni geste sur le cluster pour la conception seule.

## 5. Périmètre et coexistence avec MCA-354

Le changement de comportement proposé reste dans `code/mca/workers/run_repair.py` :
préparation vérifiée, référence conservée, collecte vérifiée. Le texte d'absence de différence
peut nécessiter un ajustement ciblé dans `mca_worker_common.py` et son test existant.
Un module `code/tests/test_run_repair.py` est le lieu naturel des nouvelles preuves ; son
inscription dans `bin/check_all.sh` crée un petit point de recouvrement avec MCA-354 à vérifier
au moment de la fusion. Ce sont les surfaces pressenties, pas un plan de lots autorisé.

Le manuel `docs/manuals/developer/ai-repair.md` devra expliquer le rôle distinct du worker
et du contrôleur. L'inventaire et `docs/architecture/controller.md` devront être relus lors
de l'implémentation et modifiés seulement si nécessaire ; ce dernier est partagé avec MCA-354
et lu par le code. Aucun changement d'API, de contrat de projet, de console, de Day-0 ou de
gouvernance GitOps n'est nécessaire à la solution proposée.

La correction nécessitera une nouvelle image du worker pour être effective. Sa reconstruction,
son chargement et sa preuve réelle relèvent de la planification et de l'accord d'exécution
ultérieurs ; ils ne doivent pas modifier le cache ou les plateformes pendant la recette MCA-354.

## 6. Limites explicites et état de la proposition

Conserver un identifiant fixe résout le déplacement normal de `HEAD`. Cela ne protège pas
le dépôt temporaire contre toutes les manipulations possibles de l'IA : suppression des
objets Git, altération de la configuration ou des règles d'exclusion, processus laissés en
arrière-plan modifiant les fichiers après les tests. L'objet initial absent est détecté et
refusé ; une isolation complète de la copie de référence dépasse cette correction.

La politique actuelle des fichiers ignorés n'est pas étendue : la preuve porte sur les
fichiers enregistrés au départ et ceux que Git collecte à la fin. Les défauts généraux de
neutralisation des tests (MCA-265), de secrets (MCA-266) et la couverture exhaustive du
worker (MCA-285) ne sont pas absorbés par ce ticket.

**Recommandation : référence initiale fixe, collecte complète et erreurs explicites.** Tant
que la conception n'est pas retenue et qu'aucune exécution n'est autorisée, le code reste tel
quel, avec le risque de perdre tout ou partie d'une correction commitée localement. L'issue
reste dans `future/`, avec l'étiquette `question`. La planification détaillée demandée
ensuite par l'utilisateur figure dans `plan.md`, accompagnée de `supervision.md` ; aucune
implémentation, fusion ou mise en service ne découle de ces documents.
