# MCA-273 — Consignes d'exécution et de supervision

Ce document permet de confier les lots de `plan.md` à un modèle d'exécution, puis d'en vérifier les preuves avant de poursuivre.

## 1. Avant de commencer

La demande de documenter l'implémentation n'autorise aucun de ces lots. Chaque prompt
ci-dessous vérifie l'accord réel reçu ; son texte ne fabrique jamais cet accord.
Un même accord peut couvrir plusieurs lots explicitement : le citer pour chacun suffit,
sans redemander une autorisation déjà donnée. Les conditions de disponibilité restent à vérifier.
Lancer des sous-agents exige en plus une demande explicite d'orchestration pour MCA-273.
Sans orchestration, l'utilisateur peut ouvrir une session d'exécution et y coller un prompt.
Aucun agent d'exécution ne lance lui-même d'autres agents.

Deux rôles : le superviseur lit, contrôle, prépare les consignes et rédige ses constats ;
l'exécuteur modifie uniquement les fichiers de son lot. Le superviseur ne corrige pas le
code, ne résout pas les conflits et ne fusionne pas les branches. Il vérifie les résultats
annoncés au lieu de croire le compte rendu.

### Message de lancement du superviseur

À utiliser comme demande d'examen du plan ; il n'accorde aucune exécution :

```text
Tu es le superviseur d'MCA-273, la correction du calcul des modifications produites par l'IA.
Lis AGENTS.md, PROJECT_RULES.md §4 et les documents du dossier d'MCA-273 : comments.md,
design.md, plan.md et supervision.md. Retrouve ce dossier sous issues/ par son numéro 0273.
La branche est mca-273-reference-correctif. Travaille au premier plan, sans coder.
Vérifie les prérequis et prépare le lancement du prochain lot seulement si je l'ai autorisé
explicitement. Une autorisation d'exécution ne vaut pas autorisation d'orchestration.
Si je t'ai explicitement demandé d'orchestrer MCA-273, confie un seul lot à la fois, dans
un dossier réservé à son exécuteur. Vérifie chaque résultat avant de proposer la suite.
N'élargis aucun accord, ne fusionne rien. Respecte plan.md §4 à tout arrêt.
```

### Dossiers et propriété de la branche

Le dossier d'exécution prévu pour L01/L02 est `/Users/fire/code/projects/arm/mca` sur
`mca-273-reference-correctif`, à condition que la session précédente y ait terminé et que
l'utilisateur y ouvre l'exécuteur. Aucun agent concurrent n'y travaille. Ne pas créer de
worktree ou aller dans le dossier utilisé pour MCA-354.

Le superviseur rejoue ses contrôles dans un clone temporaire qui lui appartient, créé
avec un nom unique. Il ne lit ni le cache ni les secrets du dossier de l'exécuteur. Exemple
de préparation, à exécuter seulement lors d'une supervision autorisée :

```bash
MCA273_REVIEW_DIR=$(mktemp -d /tmp/mca273-review.XXXXXX)
git clone --no-checkout --single-branch --branch mca-273-reference-correctif ssh://10.0.0.2:2222/fire/mca.git "$MCA273_REVIEW_DIR"
cd "$MCA273_REVIEW_DIR"
git switch --detach origin/mca-273-reference-correctif
git rev-parse HEAD
git status --short
```

La révision détachée doit être exactement le commit remis par l'exécuteur, pas une autre
version de la branche. Aucun fichier suivi n'est édité dans ce clone. Le superviseur rédige
son entrée de fil et la remet à l'unique détenteur de la branche pour enregistrement et
push ; il vérifie ensuite le commit. Ainsi deux agents ne travaillent jamais sur la même
branche, et aucun nouveau sous-ticket ou branche de supervision n'est nécessaire.

Ne pas reprendre les anciennes recettes de supervision qui suppriment un dossier fixe ou
créent des liens vers l'environnement d'un autre agent. Le clone temporaire reste sur place
tant qu'une suppression n'est pas autorisée. Si le contrôle complet exige des artefacts
absents, consigner ce prérequis et faire préparer un environnement propre autorisé ; ni
installation, ni copie de cache d'un autre dossier, ni prétendu résultat vert par omission.

## 2. Ordre et livraison des lots

| Lot | Objet et référence | Geste utilisateur | Durée indicative | Transmission |
|---|---|---|---|---|
| L01 | Helpers Git et tests, plan §3.1 | Accord d'exécution | Une session ; non mesurée | Session manuelle, ou sous-agent seulement si orchestration autorisée |
| L02 | Raccordement et tests du worker, plan §3.2 | Accord d'exécution | Une session ; non mesurée | Même règle, après vérification L01 |
| L03 | Protocole réel, plan §3.3 | Accès/cible à préciser si absents | Dépend de la disponibilité du banc | Superviseur au premier plan ; documentation seulement |
| L04 | Image et recette réelle, plan §3.4 | Accord sur validation.md ; éventuel geste Mac | Images 10–60 min, Day-0 environ 15 min, puis recette non chiffrée | Session ouverte par l'utilisateur, aucune tâche en arrière-plan |
| L05 | Clôture, plan §3.5 | Pas d'accord de fusion implicite | Suivi documentaire | Détenteur de la branche après validation des preuves |

Un lot se termine par un commit du sujet vérifié, poussé aussitôt, et un compte rendu.
Avant toute délégation, vérifier les accords dans le fil et l'absence de blocage ; ne pas
remplacer une autorisation par le titre du ticket ou son statut. Un lot non conforme ne
déclenche pas le suivant. Toute question nécessaire suit `user-arbitration` ; les accords
déjà donnés ne sont pas redemandés.

## 3. Trace de supervision

Après chaque lot, rédiger une entrée `## AAAA-MM-JJ HH:MM — <modèle> (supervision)` :
commit contrôlé, commandes exécutées et codes de retour, nombre de tests, comparaison des
fichiers au périmètre autorisé, limites et verdict. Un paragraphe par ligne. Le détenteur de
la branche l'ajoute au fil sans réécrire les entrées antérieures, contrôle les règles,
commite et pousse. Pas de test de code pour ce seul commit de suivi.

Le compte rendu distingue « code vérifié localement », « image reconstruite » et « preuve
réelle réussie ». Les deux premiers ne permettent pas de déclarer le troisième.

## 4. Prompts prêts à transmettre

### L01 — Calcul Git

Prérequis : accord L01 cité, branche à jour, dossier réservé, aucun écart bloquant au fil.

```text
Tu es l'agent d'exécution d'MCA-273. Tu travailles seul au premier plan, sans sous-agent.
Dossier : /Users/fire/code/projects/arm/mca ; branche : mca-273-reference-correctif.
Lis entièrement AGENTS.md, PROJECT_RULES.md §4, les skills issue-workflow et commit-and-push,
puis design.md, plan.md et comments.md du dossier 0273 retrouvé sous issues/.

Exécute uniquement L01 de plan.md §3.1 et les contrats §2.1 et §2.3. Vérifie auparavant
l'accord explicite L01 dans le message utilisateur ou le fil ; s'il manque, ne code pas.
La demande de rédiger ce prompt n'est pas un accord. Si l'issue est encore dans future,
applique les gestes de suivi de l'entrée L01, sans confondre déplacement et édition.

Avant toute modification : git fetch --all, git status --short, branche et journal distant.
Pas de fusion ni de pull qui devrait intégrer une divergence ; signale l'écart.
Préserve config/projects.yaml, même s'il est déjà modifié. Ne touche pas au cluster, au
cache d'images, aux secrets, aux scripts de déploiement ni au dossier d'MCA-354.

Implémente les helpers et les tests exactement définis par le plan. Ne raccorde pas main
dans ce lot. Utilise de vrais dépôts Git temporaires pour prouver le contenu du patch.
Le test test_committed_fix_is_included_and_applies montre l'ancien calcul vide et le
nouveau patch applicable. Aucun mock de Git ne remplace cette preuve. Les simulations de
pannes servent seulement aux cas d'erreur. N'installe rien sur le Mac.

Exécute les vérifications L01 du présent supervision.md, le ciblé pendant les changements,
puis le complet de plan.md §4 immédiatement avant le commit de code. Le verdict complet
doit être vert. Une erreur de test ou un prérequis absent ne se contourne pas.
Relis les fichiers et le diff, stage uniquement les chemins permis, commit MCA-273 : …
de 72 caractères maximum, puis push sur la branche courante. Note les preuves au fil.
À tout arrêt : consigne et pousse le constat juste, mais aucun code douteux ou test rouge.
Si une décision manque, applique user-arbitration ; aucun correctif hors contrat.

Rends un compte rendu en français : commit, fichiers et raisons, tests vraiment exécutés,
dernière ligne de check_all, état Git. Aucun fichier MCA-273 non commité, aucun commit à
pousser ; nomme séparément la modification préexistante de config/projects.yaml.
Ne commence pas L02. Respecte tous les arrêts et interdits de plan.md §4.
```

Vérification du superviseur, dans son clone au commit remis :

1. `git log -1 --oneline` et `git show --stat --oneline HEAD` : bon commit, chemins L01 seulement.
2. `PYTHONDONTWRITEBYTECODE=1 PYTHONPATH=code/tests python3 -m unittest -v test_run_repair.RepairGitTests test_run_repair.RepairGitErrorTests` : code 0, aucun saut, preuve par application du patch.
3. `git diff f011fe5 HEAD -- code/mca/workers/run_repair.py` : `main` utilise encore son parcours initial ; nouveaux helpers conformes au plan, sans shell pour leurs appels Git.
4. Rejouer le bloc complet de `plan.md` §4 dans un environnement préparé : code 0 et verdict vert. Puis `git status --short` : aucun changement suivi.

### L02 — Parcours complet du worker

Prérequis : L01 contrôlé sur son commit, constat de supervision poussé, accord L02.

```text
Tu es l'agent d'exécution d'MCA-273, seul au premier plan, sans sous-agent.
Dossier : /Users/fire/code/projects/arm/mca ; branche : mca-273-reference-correctif.
Lis AGENTS.md, PROJECT_RULES.md §4, issue-workflow, commit-and-push, puis comments.md,
design.md, plan.md et supervision.md du dossier 0273 retrouvé sous issues/.
Vérifie l'accord utilisateur L02 et la validation de L01 ; sinon ne code pas.

Exécute seulement plan.md §3.2 avec les contrats §2.2–2.3. Vérifie git status, la branche
et ses références distantes. Préserve config/projects.yaml et tout travail préexistant.
Pas de cluster, de reconstruction d'image, de fusion, d'installation ou de lecture de secret.

Raccorde les helpers de L01 à main : capture du commit initial avant installation et IA,
collecte après tests réussis, erreur Git = un seul rapport infra puis return.
Ne remplace pas le SHA initial par celui de la PR distante. Ne change pas la politique du
contrôleur. Garde le comportement MCA-20. Mets à jour le motif du patch vide et son test.
Écris les tests RepairMainTests du plan avec archive synthétique, faux agent qui commite
dans un vrai dépôt temporaire, et faux échanges HTTP. Aucun vrai service ou modèle appelé.
Restaure l'environnement et les modules Python remplacés après chaque fixture.

Mets à jour le manuel développeur dans le même commit que le comportement. Relis la doc
du contrôleur et note si elle reste exacte ; ne la réécris pas sans nécessité.
Exécute les commandes de vérification L02 ci-dessous, le ciblé pendant le travail et le
complet de plan.md §4 avant le commit de code. Les garde-fous du contrôleur doivent rester
verts sans modifier son code ni ses tests. Sur écart, arrête et documente.

Consigne la correspondance cas du design / tests / preuve réelle encore attendue.
Commit MCA-273 : … de 72 caractères maximum, staging explicite, push immédiat.
À tout arrêt : fil et constat juste poussés ; aucun code douteux commité pour finir.
Questions nécessaires au format user-arbitration ; aucun dépassement de périmètre.
Rends fichiers et raisons, commit, preuves, dernière ligne de check_all et état Git.
Tout le travail MCA-273 doit être commité et poussé ; exception config/projects.yaml
préexistante nommée. Arrête-toi, ne commence pas de reconstruction ni de recette réelle.
```

Vérification du superviseur au commit remis :

1. `git show --stat --oneline HEAD` : périmètre L02, documentation jointe au comportement.
2. `PYTHONDONTWRITEBYTECODE=1 PYTHONPATH=code/tests python3 -m unittest -v test_run_repair test_repair_prompt` : code 0, nouveaux tests non sautés, résultat complet et rapports uniques.
3. `PYTHONDONTWRITEBYTECODE=1 PYTHONPATH=code/tests python3 -m unittest -v test_mca_controller.RepairLoopTests test_mca_controller.RealGitTests` : code 0, refus et publication inchangés.
4. `git diff f011fe5 HEAD -- code/mca_controller.py code/mca_core.py config/projects.yaml` : sortie vide ; aucun changement de ces fichiers commité par MCA-273.
5. Rejouer le contrôle complet de `plan.md` §4 ; relire l'ordre des appels dans `main` et les retours après erreurs. Aucun test ne doit se limiter à chercher une commande dans le texte source.

### L03 — Protocole de validation réelle

Prérequis : code L02 vérifié. Ce lot peut se terminer avec un blocage documenté si le
banc est occupé ; ce n'est ni une autorisation d'intervenir ni un échec de l'implémentation locale.

```text
Tu prépares la preuve réelle d'MCA-273, au premier plan, sans coder ni lancer d'agent.
Dossier documentaire : /Users/fire/code/projects/arm/mca ; branche : mca-273-reference-correctif.
Lis AGENTS.md, PROJECT_RULES.md §4, le fil, plan.md §3.3–3.4, cluster-health et
controller-short-cycle. Écris uniquement validation.md et une entrée de comments.md.

Ne lis aucun dossier de plateforme sans autorisation pour cette tâche. Identifie dans le
contexte disponible le banc, son propriétaire, la révision réellement installée et l'état
d'MCA-354. Si l'information manque, prépare un arbitrage selon user-arbitration et arrête.
Ne lance pas d'images, de Day-0, de réparation, de reset ni de commande qui démarre la plateforme.
Toute lecture du cluster respecte cluster-health et le contexte explicitement fixé.

Produis les valeurs, commandes et verdicts de plan.md §3.3, y compris la preuve de l'image
effective, la réservation du projet, le nettoyage ciblé et le retour à l'état initial.
Ne propose pas d'appliquer une ancienne révision de Day-0 sur la plateforme d'MCA-354.
Les commandes doivent être complètes ; aucune option inventée ni valeur laissée à deviner.
Si tu ne peux pas rendre L04 exécutable sans risque de collision, marque-le bloqué.

Contrôle documentaire seulement, jamais check_all pour ce lot. Relis et commit/push le
protocole ou le constat avant de rendre la main. Préserve config/projects.yaml.
Compte rendu : chaque fichier modifié, commit, commandes réellement vérifiées et limites.
Aucune intervention réelle ensuite : l'accord L04 doit porter sur ce protocole précis.
```

Vérification : lire intégralement `validation.md`, vérifier les commandes dans les sources
de la révision ciblée, comparer l'accord et la cible, vérifier que le magasin d'images
partagé est disponible ; `python3 code/mca/tools/check_project_rules.py | grep -q CONFORMES`
et `git diff --check` doivent réussir. Aucun test de code pour cette documentation.

### L04 — Exécution du protocole réservé

Prérequis : tous les points de L03 validés, protocole complet poussé, accord L04 cité.
Le dossier opérationnel est exclusivement celui nommé dans `validation.md` et ouvert
par l'utilisateur ; un prompt sans ce document complet ne doit pas être transmis.

```text
Tu exécutes uniquement la preuve réelle L04 d'MCA-273, seul dans une session au premier plan.
Lis AGENTS.md, PROJECT_RULES.md §4, plan.md §3.4, validation.md en entier et le dernier fil.
Le dossier et la plateforme sont ceux de validation.md, déjà ouverts et autorisés pour
cette tâche. Si une valeur ou l'accord explicite manque, arrête avant toute intervention.
Ne lance aucun sous-agent. Ne code pas, ne fusionne pas, n'installe rien sur le Mac.

Vérifie la réservation des ressources et les prérequis du protocole. Utilise uniquement
ses commandes exactes et leurs contrôles. N'utilise pas --only controller pour ce worker.
Prouve l'image réellement utilisée, puis la réparation, la publication et la reprise CI.
Ne transforme pas un tag identique ou une simple fin de build en preuve de mise en service.
Conserve les preuves sans lire ni afficher de secrets ; aucun journal brut contenant des
valeurs sensibles dans le fil. Restaure l'état initial et nettoie seulement ce que ce lot crée.

En cas d'écart : arrête, conserve les preuves et explique le blocage ; pas de reset global,
de correction improvisée ni de geste sur une autre plateforme. Respecte user-arbitration.
Le compte rendu distingue les preuves locales L01/L02 et la preuve avec le vrai modèle.
Fais enregistrer et pousser le fil sur la branche MCA-273 par son détenteur, sans travailler
dans son dossier s'il y travaille. Aucun fichier opérationnel ou contrat temporaire commité.
Ne ferme pas l'issue et ne commence pas L05. Cite les verdicts, la révision et les limites.
```

Vérification : commandes de `validation.md` rejouables en lecture, identifiant d'image,
empreinte du worker, commit de réparation et CI, état final conforme à l'état initial,
`--verify` à code 0. Ne pas relancer la campagne pour vérifier le compte rendu. Une preuve
manquante reste manquante ; aucune case cochée par supposition.

### L05 — Clôture documentaire

```text
Tu termines le suivi d'MCA-273, seul au premier plan, dans /Users/fire/code/projects/arm/mca,
branche mca-273-reference-correctif. Lis AGENTS.md, PROJECT_RULES.md §4, plan.md §3.5 et
le fil complet. Vérifie que L01 à L04 sont réellement prouvés avant de fermer l'issue.
Sinon conserve l'issue ouverte et rapporte précisément ce qui manque.

N'écris aucun code et ne touche pas à la plateforme. Mets les cases et étiquettes à jour
sur preuves, consigne la synthèse, contrôle les règles et commit/push. Puis déplace seul
le dossier dans past dans un second commit sans changer son contenu, et pousse aussitôt.
Pas de check_all pour ces seuls documents. Préserve config/projects.yaml préexistant.
Ni fusion ni suppression de branche. Rends chaque fichier modifié, les commits, les
contrôles documentaires, git status --short et git log @{u}.. ; tout MCA-273 doit être poussé.
```

Vérification finale : commits séparant édition et déplacement, critères prouvés, absence
de commit non poussé et de modification MCA-273 restante, état local étranger clairement
signalé. La commande de fusion à proposer, seulement depuis un `main` propre et après
accord explicite, est `git merge --no-ff origin/mca-273-reference-correctif` ; ne pas la lancer.
Si l'intégration a déjà été autorisée et faite pour L04, le préciser et ne pas la refaire.
