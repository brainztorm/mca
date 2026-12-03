# Conception d'MCA-361 : les choix retenus et pourquoi

Ce document dit, pour chaque sujet, les options pesées et le choix retenu ; les faits sont dans `research.md`, l'exécution dans `plan.md` et `supervision.md`. Chaque choix ici est une conception à exécuter sur accord de l'utilisateur, pas un feu vert.

## 1. L'ordre des lots

L'utilisateur demande trois sujets avant les six points. Parmi eux, **le cache passe en premier**, pour une raison de mécanique : après la fusion, `test_download_script_helpers.sh` est rouge dans `gitops-test-fast-1`, donc aucun contrôle complet n'y est vert, donc aucun lot de code ne peut y être commité (`AGENTS.md` §3). Aucun lot d'MCA-361 ne change les sources d'une image (`files_for` du script 1) : le cache reconstruit une fois reste valable jusqu'à la fin.

Puis l'échec visible, qui sert à tous les contrôles suivants ; puis la durée, qui les raccourcit. Les six points viennent ensuite, dans l'ordre de l'issue. La preuve réelle suit le code, L07.1 suit la preuve réelle, la fusion est le dernier lot, seule. Une clôture sans code suit, qui range l'issue et aligne le banc pour L08.

## 2. Échec visible aussitôt

Le problème a deux causes (`research.md` §6) : l'affichage est différé, et les contrôles courts partent les derniers.

| Option | Effet | Retenue |
|---|---|---|
| Arrêter tout au premier échec | Échec vu, mais les autres échecs restent inconnus et une campagne de 20 min est perdue pour un défaut d'environnement | non |
| Annoncer l'échec dès la fin de sa tâche, continuer, garder le résumé | Échec vu sans rien perdre ; le verdict et le résumé ne changent pas | **oui** |
| En plus, lancer d'abord les contrôles connus pour durer moins de 10 s | 27 contrôles sur 55 pour 66 s : un échec rapide sort dans la première minute, même plafonné à quatre processus | **oui** |

L'annonce va sur la sortie standard, vidée à chaque ligne : elle arrive donc dans le journal `$L` de la commande d'`AGENTS.md` §3, et son `grep ÉCHEC` la trouve. Elle reprend les 20 dernières lignes de la sortie ; la sortie entière reste dans le résumé.

## 3. Durée de `test_gitops_prepare.sh`

Le temps vient du nombre d'appels réels du Day-0 simulé (`research.md` §7). Retirer des appels, c'est retirer des assertions ; accélérer Python ne rapporte rien. **Seule la concurrence garde tout.**

| Option | Effet | Retenue |
|---|---|---|
| Réécrire la suite en fonctions ou en `unittest` | Propre, mais 800 lignes touchées, risque réel de perdre une assertion sans le voir | non |
| Un fichier par bloc, préambule partagé dans un module | Diff énorme, même risque | non |
| Marques `#@parts:` en commentaire, le script se relance une fois par partie, en parallèle | Le diff de la suite n'ajoute que 12 lignes de commentaire ; aucune ligne de test ne bouge ; preuve par `diff` | **oui** |

Neuf parties, coupées là où le bloc suivant crée sa fixture. Essai sur une copie jetable : **238,68 s au lieu de 1 267,85 s**, soit 5,3 fois plus vite, 109 scénarios identiques. `bash code/tests/test_gitops_prepare.sh` sans argument joue tout, comme avant : `bin/check_all.sh` et les commandes de supervision d'MCA-354 ne changent pas. `--part NOM` joue une partie. Une partie masquée par erreur est détectée : un module de test relit les marques, et la liste des scénarios se compare à `prepare-scenarios-baseline.txt`.

Limite assumée : la suite compte pour un seul contrôle dans le lanceur, donc une partie en échec ne se voit qu'à la fin de la suite, soit 4 minutes au plus au lieu de 22.

## 4. Le cache et les plateformes déployées

- **Une seule image à reconstruire** sur ce banc : `repair-node`, par le script 1 sans option (`research.md` §4).
- **Aucune mise en service sur fast-1 et fast-2.** Elles gardent l'ancienne image de réparation (`research.md` §5) : elle fonctionne, et rien dans MCA-361, L07.1 ni L08 ne dépend d'MCA-273. La mettre en service passerait par une PR du dépôt d'infra, ou par `--reinstall-infra-repo` et son accord distinct : ce n'est pas demandé, et ce n'est pas proposé ici (`AGENTS.md`, règle n° 4).
- **Le cache de fast-2 avance avec son clone**, après la fusion finale : les deux ensemble, sinon `validate_cache` y refuse le Day-0.
- **Le moteur `container` devient un prérequis du contrôle complet** : `test_gitops_yaml` échoue sans lui, volontairement (MCA-288). Il reste démarré de P01 à la clôture, plateformes arrêtées, et il est arrêté à la fin de la clôture.

## 5. L'orphelin à la source (remise à zéro)

`demo_app_a_neuf` confirme le retrait avant de toucher Forgejo. Le plan **n'ajoute aucun appel `DELETE`** : celui de la ligne 690 existe et reste à sa place, seul son résultat est désormais contrôlé. Une panne de jeton ou de Woodpecker arrête la remise à zéro avant la suppression, avec un message qui dit quoi faire : demo-app reste intacte.

`projet_retirer` et `infra_repo_reinstall` ont le même risque et **restent hors du lot**. Le premier a un test qui exige le passage sans jeton, le second est une décision écrite (95.3 d'MCA-310). Dans les deux cas, l'orphelin laissé est désormais réparé par `--add-project` et signalé par `--verify` (§6 et §7) : le problème ne peut plus bloquer une reprise.

## 6. L'orphelin déjà là (réparation)

`activate_woodpecker_repo` compare `forge_remote_id` à l'identifiant Forgejo. S'ils diffèrent, il appelle `POST /repos/<id>/move?to=<owner/repo>`, relit l'enregistrement et s'arrête si le rattachement n'est pas constaté. **Aucune suppression**, conformément à la consigne : le geste est celui prouvé à la main le 04/11 sur fast-2, et l'historique des pipelines est conservé. `forge_remote_id` absent veut dire « rien à comparer » : les doubles existants restent valables, et Woodpecker 3.17.0 rend toujours ce champ.

## 7. `--verify`

Deux nouvelles fonctions du Day-0, sans arrêt : `verify_repo_chain` relève un dépôt, `verify_chains` les enchaîne. `verify_webhook` ne convient pas : il s'arrête au premier défaut, alors que `--verify` doit tout relever.

Le contrôle couvre chaque projet, comme le veut l'issue, **et les deux dépôts GitOps** : `infra_repo_reinstall` sans jeton peut y laisser un orphelin (§5), et `finalize` les traite déjà de la même façon. Sans jeton Woodpecker, le webhook reste contrôlé et le rattachement est noté `pending`, jamais `tested`.

## 8. Démarrage sans reçu

Solution recommandée dans l'issue, retenue dans la reprise : `--adopt-platform` démarre la plateforme sur confirmation du nom exact, lit sa trace et refuse si elle appartient à un autre dossier.

- `platform_owner_check start` reste un refus, mais son message donne maintenant le geste exact.
- `platform_owner_adopt` vérifie d'abord le nom exact, puis l'inventaire `kiac`, puis démarre par `bin/platform_mca.sh start`.
- Pendant ce seul démarrage, la variable privée `MCA_ADOPT_START=<nom>` laisse passer le contrôle `start`. Elle n'est pas documentée comme une option. Le contrôle `mutate` qui suit la reprise des VM reste entier : une trace étrangère arrête tout.
- Le jugement se fait sur l'API après démarrage, pas sur le code de `start` : une plateforme peut rendre NO-GO et être parfaitement adoptable (`research.md` §8.4).
- Si la trace est étrangère, la plateforme reste démarrée : on n'a pas le droit de l'arrêter depuis ce dossier. Le message le dit et donne le geste.

**Ce que cela change au contrat C1 d'MCA-354.** Avant : une plateforme arrêtée sans reçu ne démarre pas, l'adoption exige une API joignable. Après : elle ne démarre toujours pas par `start`, mais `--adopt-platform` confirmé la démarre pour lire sa trace. « Pas de démarrage aveugle » reste vrai : le nom exact est confirmé, et rien n'est muté avant la lecture de la trace. Le texte de C1 est corrigé dans P07.

## 9. Contrôle de banc

Un outil de développement, pas une commande du produit (`AGENTS.md`, règle n° 4) : `code/mca/tools/bench_check.sh`, sur le modèle de `governance_scenario.sh`.

- **Lecture seule stricte** : il n'appelle ni `validate_inputs`, ni `--governance-check`, qui écrit dans Argo CD ; il ne démarre rien et n'écrit que dans `--json FICHIER` si on le lui demande.
- **Aucun réglage implicite** : `--host`, `--branch`, `--commit`, `--platform`, `--peer` sont obligatoires, car c'est le lot qui dit ce qu'il suppose.
- **Plateforme arrêtée attendue** : ce qui exige l'API est noté `sans_objet` et ne bloque pas. **Plateforme démarrée attendue** : ce qui ne répond pas est un écart.
- Code 0 pour GO, 1 pour NO-GO, 2 pour une erreur d'usage ; dernière ligne `BANC : GO` ou `BANC : NO-GO (N écarts)`.

## 10. La règle sur les preuves

La règle appartient à l'utilisateur. Le texte proposé est dans `plan.md`, fiche P09 ; il devient une règle quand l'utilisateur le donne en lançant le lot. `AGENTS.md` n'a plus la place (`research.md` §8.6) : la règle va dans `PROJECT_RULES.md` §4.4 et dans la skill `issue-workflow`, sur `main`, selon l'exception d'`AGENTS.md`.

Conséquence : `main` avance d'un commit de règle. P12 commence donc par fusionner ce seul commit dans `mca-361-protections-banc`, documents seuls, pour que la 354 contienne bien tout `main`.

## 11. L07.1

Deux validations du même code se contrediraient : L07.1 sur 6c82d9c validerait un arbre que personne ne gardera, et son contrôle de départ s'arrête dès que `bin`, `code`, `config` ou `docs` ont bougé.

| Option | Effet | Retenue |
|---|---|---|
| Jouer L07.1 d'abord sur MCA-354, à 6c82d9c | Une campagne de plus, sur un arbre sans `main`, à refaire ensuite | non |
| Laisser L07.1 à MCA-354 après la fusion | Une validation ne valide rien avant la fusion qu'elle devait autoriser | non |
| **Jouer L07.1 sur le candidat d'MCA-361**, gelé après la preuve réelle | Une seule campagne, sur l'arbre qui deviendra la 354 | **oui** |

Le candidat n'est plus 6c82d9c mais la tête d'`mca-361-protections-banc` après P10. La règle ne change pas : contrôle complet plafonné à quatre processus, rejeu indépendant, L07 accepté seulement après ce rejeu. Les fiches L07.1 d'MCA-354 sont corrigées dans P11. L08 reste bloqué jusqu'à cette acceptation et au lancement par l'utilisateur.

## 12. La fusion finale

`mca-361-protections-banc` descend de la tête d'MCA-354 : la fusion est une **avance rapide** (`git merge --ff-only`). L'arbre de la 354 sera alors exactement celui que L07.1 a validé, sans nouveau contrôle à jouer. Si MCA-354 a bougé, l'avance rapide échoue : arrêt et question, jamais de fusion improvisée.

## 13. Hors périmètre, noté

- Mise en service de la nouvelle image de réparation sur fast-1 et fast-2 (§4).
- Limite du peer géré pour L09 d'MCA-354 (`research.md` §5, point 7).
- Constats ouverts de la revue du 04/11 sur L09 à L19 (fil d'MCA-354) : hors d'MCA-361 sauf décision de l'utilisateur.
- `code/tests/test_setup.sh` (283 s) devient le contrôle le plus long une fois la suite découpée : rien à faire ici.

## 14. Question 6 : sur quelle machine l'exécution a-t-elle lieu ?

### Situation actuelle

Ce plan a été écrit, répété et vérifié sur la machine nommée `MacStudio2` : `plan.md` §0.1 la fixe, et le contrôle de banc la compare par son nom. Le 04/11/2026 à 17:33, six minutes après la vérification d'implémentabilité, l'utilisateur a écrit : « je vais deconnecter le mac studio 2 (10.0.0.2) » (MCA-362).

La reprise du soir s'est faite sur une autre machine, `MacStudioS`. Son dossier `gitops-test-fast-1` a le même chemin, mais ce n'est pas le même banc :

| Relevé | Banc du plan, `MacStudio2` (fil, 17:28) | `MacStudioS` (mesuré à 19:18) |
|---|---|---|
| `hostname -s` | `MacStudio2` | `Mac-001`, nom venu du réseau |
| fast-1 | `mca-361-protections-banc`, `bf86b2e` | `mca-354-recette-et-doc-gitops`, `6c82d9c`, sans branche MCA-361, reflog arrêté à 08:24 |
| fast-2 | `6c82d9c` | `2278927` |
| Moteur | démarré | arrêté, machine redémarrée à 18:57 |
| Cache | 7 Go selon le rapport | 3,3 Go, 24 empreintes justes |

`MacStudioS` est le banc où MCA-354 a été travaillée de L01 à L07 : c'est « l'autre banc » du contexte de `issue.md`.

Deux faits restent à éclaircir, et seul l'utilisateur peut le faire. L'adresse `10.0.0.2` qu'il a citée est celle de `MacStudioS` (interface `en14`) ; une autre machine répond en `10.0.0.1`, sans que son nom se lise d'ici. Et `plan.md` §0.1 dit que `origin` est sur `MacStudio2`, alors que le Forgejo qui répond ici sur `localhost:2222` est un processus de `MacStudioS`, qui porte tout MCA-361 et un commit daté de 19:11, après le redémarrage de 18:57. Si c'est `MacStudioS` qui doit être débranchée, la forge part avec elle.

Vérifié sur `MacStudioS` : Rosetta, 424 Gi libres, cache intègre et périmé exactement comme P01 l'attend (seule `repair-node` est à `src-5cb816044d6215a7` au lieu de `src-bc8607e4cf8b3132`), jeton Woodpecker présent, faux `crane` dans le `PATH`, venv de la console, outils. Chaîne de patchs appliquée et suites courtes vertes. Pas vérifié : les plateformes elles-mêmes, le moteur étant arrêté et laissé arrêté ; ce que `--verify` rendrait ici ; les images du magasin du moteur, dont dépend C8.

### Question

Sur quelle machine l'agent d'exécution travaille-t-il ? C'est à l'utilisateur de décider : lui seul sait quelle machine reste branchée, et P10 démarre une vraie plateforme sur ce banc. Une preuve d'un autre banc ne vaut pas ici : c'est le sujet même de cette issue.

### Option 6.1 : `MacStudioS`

- *Ce qui se passe* : le plan est repointé sur cette machine, sans toucher aux patchs. L'exécution commence par un constat du banc, puis P01 reconstruit la seule image périmée. Les durées et les sept états verts de la répétition ne valent pas preuve ici ; les contrôles complets de chaque lot les rejouent de toute façon.
- *Pour les développeurs* : rien ne change, mêmes correctifs et mêmes tests.
- *Pour l'administrateur* : une préparation de plus, mettre le dossier sur la branche d'MCA-361. Le résultat attendu de la preuve réelle n'est pas connu ici : l'échec admis du registre vient de l'autre banc, et tout autre échec arrêtera P10 et reviendra en question.
- *Pour les applications qui passent dans la chaîne* : P10 démarre puis arrête la plateforme fast-1 d'ici, qui porte l'historique réel d'MCA-354. Aucune production n'est concernée.
- *Coût et réversibilité* : une reprise de documents, sans code ; réversible tant qu'aucun lot n'est lancé.

### Option 6.2 : `MacStudio2`

- *Ce qui se passe* : le plan reste tel quel. L'utilisateur garde ou rebranche cette machine et y ouvre les sessions d'exécution.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : aucune préparation, mais une machine à garder joignable pendant tous les lots, environ 7 h d'après `supervision.md` §2, contrairement à l'annonce de 17:33. Rien de ce banc ne se vérifie depuis `MacStudioS`.
- *Pour les applications qui passent dans la chaîne* : les preuves réelles se font sur le banc déjà répété ; `MacStudioS` reste dans son état.
- *Coût et réversibilité* : aucun document à reprendre ; réversible.

### Si l'utilisateur ne décide pas

Aucun lot ne démarre. Lancé sur `MacStudioS`, le prompt de P01 s'arrête à ses premières commandes, la branche attendue n'y étant pas, sans dégât. Les défauts qu'MCA-361 doit corriger restent dans le code, et L08 d'MCA-354 reste bloqué.

### Recommandation

6.1, à condition que la machine débranchée soit bien l'autre et que `MacStudioS`, qui porte la forge, reste allumée. Le banc d'ici est déjà conforme à l'entrée de P01 sur tout ce qui se mesure sans le moteur, alors que le banc du plan a été annoncé injoignable. Une recommandation n'est pas une décision.

### Tâches bloquées, et ce qui peut avancer

Bloqués : P01 à P12 et la clôture. Rien d'autre n'attend : les corrections du plan issues de la vérification sont faites et valent pour les deux options.

*Détails techniques pour l'agent, option 6.1* : remplacer `MacStudio2` dans `plan.md` (7 lignes), `supervision.md` (1) et `implementation-spec.md` (3, dont le récit de la répétition, à garder comme historique) ; `--host Mac-001`, `HostName` n'étant pas posé : une autre valeur donnera un NO-GO `machine`, à constater ; ajouter en préparation `git switch --track origin/mca-361-protections-banc` ; ajouter `hostname -s` aux premières commandes des prompts, aucun des 13 ne contrôlant la machine avant P08 ; corriger §0.1 sur `origin` ; relever `kiac get clusters` moteur démarré, et ce que rend `--verify`.

### Décision

Réponse de l'utilisateur, le 04/11/2026 : « Sur celle ou tu es : MacStudio1 (MacStudioS) ». Option 6.1 retenue : `plan.md` et `supervision.md` sont repointés, sans toucher à aucun patch. La forge est bien sur cette machine, qui reste branchée. Les relevés faits après cette décision sont au fil.

Décision complémentaire de l'utilisateur, le 04/11/2026 : « Donc oui ça va évoluer ces deux plates-formes de test tout simplement donc là les corrections elles doivent prendre ça en compte et elles doit certainement pas dépendre de ça ! » Aucun contrôle du plan ne compare donc le nom de la machine ni un nombre propre à une machine. Le contrôle de banc reçoit `--host "$(hostname -s)"` : `p08.patch` ne change pas, et la comparaison reste disponible pour qui la demande.

## 15. Question 8 : comment raccourcir la fin d'MCA-361 ?

### Situation actuelle

Il reste P03 à P12 et la clôture, un lot à la fois. Chaque lot de code passe deux contrôles complets l'un après l'autre : celui de l'exécuteur, puis le rejeu du superviseur (`supervision.md`, fiches P02 à P08). Mesuré : P02 a pris 24 min, dont un contrôle complet d'environ 20 min, qui tombe à 6 à 8 min après P03.

Ce qui interdit de lancer P03 à P08 en même temps :

- **Un seul dossier, une seule branche** : deux agents ne travaillent jamais dans le même dossier (`AGENTS.md` §1).
- **Des patchs en chaîne** : P05, P06 et P07 touchent le même Day-0, et `all-commands.md`, `strategy.md` et `inventory.md` sont partagés. Chaque patch suppose le précédent.
- **Un seul contrôle complet sur la machine** : verrou `fcntl.flock` sur `/tmp/mca-check-all.lock`, attente de 900 s puis échec. Le verrou existe pour une raison : les échecs temporels de L07 venaient de la charge.
- **P10, P11, P12, clôture** : chacun a besoin du résultat du précédent.

Seul P09 est indépendant : il écrit une règle sur `main`, dans un clone jetable, sans contrôle complet. Sa fiche attend P08 sans raison technique. Seule sa partie sur la branche d'MCA-361, le fil et la case, doit se faire entre deux lots.

### Question

Faut-il changer la façon de mener les lots restants ? C'est à l'utilisateur de décider : l'option 8.1 allège un contrôle prévu par le plan.

### Option 8.1 : P09 en parallèle, P04 à P08 enchaînés, un seul rejeu

- *Ce qui se passe* : P09 part quand l'utilisateur le veut, en même temps que le reste. P03 reste seul. P04 à P08 passent dans un seul prompt : chaque lot garde ses preuves, son contrôle complet et son commit, et l'exécuteur s'arrête au premier échec. Le rejeu du superviseur se fait une fois, à la fin de P08, au lieu de six. P11 garde ses deux contrôles complets sur le candidat final.
- *Pour les développeurs* : rien ne change, mêmes correctifs et mêmes tests.
- *Pour l'administrateur* : un prompt à coller au lieu de cinq, et environ une heure gagnée, estimation. Une session d'exécution plus longue. Un défaut qui aurait échappé à l'exécuteur se verrait plus tard, à la fin de la chaîne.
- *Pour les applications qui passent dans la chaîne* : aucun effet, aucune plateforme avant P10.
- *Coût et réversibilité* : une reprise de `plan.md` et `supervision.md` ; réversible à tout moment entre deux lots.

### Option 8.2 : P09 en parallèle seulement

- *Ce qui se passe* : tout le reste suit le plan actuel, lot par lot, avec un rejeu à chaque lot.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : environ 15 min gagnées, estimation ; cinq prompts à coller.
- *Pour les applications qui passent dans la chaîne* : aucun effet.
- *Coût et réversibilité* : une retouche du prérequis de P09 ; réversible.

### Option 8.3 : ne rien changer

- *Ce qui se passe* : P03, P04, et ainsi de suite, un lot à la fois.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : le plus long, avec le plus de contrôles.
- *Pour les applications qui passent dans la chaîne* : aucun effet.
- *Coût et réversibilité* : aucun.

### Si l'utilisateur ne décide pas

Le plan continue tel quel, comme l'option 8.3.

### Recommandation

8.1 : c'est là qu'est le gain, sans toucher à ce qui prouve le résultat final. Une recommandation n'est pas une décision.

### Tâches bloquées, et ce qui peut avancer

Rien n'est bloqué : P03 ne dépend pas de cette question et attend seulement la fin du rejeu de P02.

### Décision

Réponse de l'utilisateur, le 04/11/2026 : « ok 8.1 ». Option 8.1 retenue, reportée dans `plan.md` §0.8 et §1, et dans `supervision.md` : prompt « Chaîne P04 à P08 », prompt de P09 à part.

## 16. Question 9 : comment reprendre P08 après l’échec de l’inventaire Git ?

### Situation actuelle

P04 à P07 sont commités et poussés, chacun avec C8 vert. P08 a passé ses 24 cas et ses quatorze mutations, mais son C8 finit par `FIN EXIT=1` : `test_tracked_scripts_are_in_static_checks` refuse les deux nouveaux scripts déclarés dans `SCRIPTS`, encore absents de l’index Git. `code/tests/test_shell_inventory.py:46` lit `git ls-files --cached` ; l’assertion de la ligne 75 nomme les deux chemins. La fiche P08 ne prévoit leur ajout à l’index qu’au commit, après C8. Le journal durable est `.local/state/mca361-p08-c8.log`, sur MacStudioS, BASE `99a6e114fffa370acb0a98986a7bae8a5fff037e`, cluster aucun.

Les deux patchs P08 ont été retirés ensemble par `git apply --reverse`, sans adaptation ; `git status --short` est vide après retrait et le diff `bin code config docs` contre BASE est vide. Le contrôle réel du banc n’a pas été lancé ; aucun `BANC : GO` n’est établi. Aucun plan modifié, aucune relance de C8, aucun test assoupli.

### Question

9. Pour reprendre le contrôle de banc en lecture seule, faut-il faire préparer une reprise de P08 qui prévoit l’ajout des deux nouveaux scripts à l’index Git avant le contrôle complet, ou laisser P08 en attente ? La décision vous revient parce que le prompt impose l’arrêt au premier échec et interdit toute adaptation de la fiche pendant l’exécution. Cette question n’autorise aucune nouvelle exécution.

### Option 9.1 : préparer la reprise de P08 avec l’étape d’indexation explicite

- **Ce qui se passe** : la planification précise l’étape manquante avant C8 et la conduite en cas d’arrêt ; les patchs de code, de tests et de documents restent identiques. La reprise attend ensuite votre accord explicite sur le plan corrigé.
- **Pour les développeurs** : aucun changement de comportement livré ; le contrôle complet doit toujours être vert avant commit. Les preuves déjà recueillies restent disponibles.
- **Pour l’administrateur** : aucune plateforme démarrée ou modifiée pour préparer le plan ; une reprise exécutée ultérieurement consommera le temps des tests et de C8. Le contrôle réel restera en lecture seule, après commit et push.
- **Pour les applications dans la chaîne** : aucun déploiement ni changement pendant cette préparation ; les protections P04 à P07 restent sur la branche.
- **Coût et réversibilité** : préparation documentaire courte, non mesurée ; lors d’une reprise autorisée, C8 a pris environ six minutes sur ce banc pour ces lots. L’ajout à l’index est local et réversible ; sa procédure de retrait doit être écrite dans le plan avant exécution.

*Détails techniques pour l’agent* : prévoir `git add code/mca/tools/bench_check.sh code/tests/test_bench_check.sh` avant C8, sans modifier `test_shell_inventory`, les patchs ou leurs assertions ; préciser la remise en état de l’index à tout arrêt. Il s’agit d’une proposition non appliquée.

### Option 9.2 : laisser P08 en attente

- **Ce qui se passe** : aucun nouveau lancement ; la branche reste à P07 plus le constat documentaire d’arrêt.
- **Pour les développeurs** : les protections P04 à P07 restent acquises ; l’outil de contrôle de banc reste non livré.
- **Pour l’administrateur** : aucune opération ni consommation supplémentaire ; aucun verdict réel du nouveau contrôle de banc disponible.
- **Pour les applications dans la chaîne** : aucun déploiement ni changement supplémentaire.
- **Coût et réversibilité** : coût immédiat nul ; reprise possible ultérieurement après préparation et accord.

### Si l’utilisateur ne décide pas

P08 reste arrêté et retiré. Aucun contrôle réel ni lot suivant n’est exécuté par cette session. Les preuves demeurent dans le fil et dans `.local/state/`.

### Recommandation

9.1 : rendre l’ordre Git explicite dans le plan, puis demander un nouvel accord d’exécution sur ce plan précis. Aucun changement de code ni assouplissement de test n’est nécessaire au diagnostic observé ; la reprise reste à vérifier. Cette recommandation n’est pas une décision approuvée.

### Tâches bloquées, et ce qui peut avancer

Bloqués : livraison P08, contrôle réel du banc, et validation de sa sortie. P10 ne peut pas suivre sans P08 ; P09 et P10 restent hors du mandat de cette session. Peut avancer : préparation documentaire d’une reprise sur décision, sans exécution. P04 à P07 restent commités et poussés.

### Décision

Réponse de l'utilisateur, le 04/11/2026 : « Regarde le problème en P08 et trouve une solution. » Reprise préparée selon l'option 9.1, reportée dans `plan.md` §0.8 et fiche P08, et dans `supervision.md`. Essai du superviseur sur une copie, avec les deux patchs tels quels : échec reproduit, puis `git add` des deux scripts, `test_shell_inventory` à `OK` et contrôle complet à `FIN EXIT=0`. Cause : la répétition générale commitait chaque lot avant de contrôler, et la fiche place C8 avant le commit. L'exécution reste soumise à l'accord donné en collant le prompt de P08.


## 17. Question 10 : suite à l’arrêt de P10 sur deux échecs supplémentaires

### Situation actuelle

Sur MacStudioS, cluster mca-fast-1, commit 4b70cfa47fe507031a7b91efca2012c0f7d479d7, P10 s’arrête à l’étape 7 : --verify rend FIN EXIT=1 avec le registre attendu, mais aussi une isolation réseau de worker NON conforme et un accès Internet sortant vers npm en échec. Le journal durable est `.local/state/mca361-p10-verify.log`, résumé aux lignes 58 à 61. Les trois rattachements webhook/Woodpecker sont validés. Le reçu original est restauré à empreinte identique ; l’arrêt de sortie rend FIN EXIT=0 ; fast-1 et fast-2 sont arrêtées. La cause des deux écarts est inconnue.

### Question

Préparer une recherche en lecture seule sur les deux écarts, ou maintenir P10 en attente sans préparation ? Le choix engage le périmètre et le temps consacré à la preuve du banc ; l’accord P10 ne couvre aucun diagnostic supplémentaire ni correctif. La préparation ne vaut pas autorisation d’exécuter la recherche ni de redémarrer.

### Option 10.1 : préparer une recherche avant toute reprise (recommandée)

Ce qui se passe : délimiter les observations nécessaires et leur ordre dans une proposition soumise à l’utilisateur ; ne lancer aucune recherche sur la plateforme à ce stade.

Pour les développeurs : validation du banc différée, aucun changement de PR ni de règle de contrôle ; les protections déjà livrées restent présentes mais P10 demeure incomplet.

Pour l’administrateur : fast-1 reste arrêtée pendant la préparation ; aucun geste supplémentaire immédiat. La proposition précisera les ressources et l’éventuel démarrage nécessaires à une future recherche.

Pour les applications : aucun nouveau déploiement ni changement ; aucune preuve supplémentaire de fonctionnement n’est revendiquée.

Coût et réversibilité : effort documentaire non mesuré ; durée d’une recherche impossible à chiffrer sans périmètre. Préparation réversible par une décision ultérieure, sans effet sur le banc.

Détails techniques pour l’agent : séparer les échecs d’isolation réseau et npm ; ne modifier aucun script, configuration, manifeste ou test ; ne pas rejouer --verify, --add-project ou start sans nouvel accord précis.

### Option 10.2 : maintenir l’arrêt sans préparer de recherche

Ce qui se passe : P10 reste suspendu à son constat ; aucune investigation ni proposition nouvelle.

Pour les développeurs : aucune modification de leurs pratiques ; preuve complète de P10 toujours indisponible.

Pour l’administrateur : aucune commande ni ressource supplémentaire ; fast-1 reste arrêtée et les causes restent inconnues.

Pour les applications : aucun changement ni nouveau déploiement ; les validations non obtenues le restent.

Coût et réversibilité : coût immédiat nul ; reprise de la préparation possible sur décision ultérieure, sans effet sur le banc.

### Si l’utilisateur ne décide pas

L’arrêt reste en vigueur ; les étapes 8 à 11 ne sont pas validées, les trois cases restent décochées et aucun lot suivant n’est lancé.

### Recommandation

Option 10.1, pour comprendre les deux écarts avant une nouvelle preuve réelle, tout en conservant la séparation entre recherche, conception, planification et exécution. Aucune cause n’est présumée et aucun contrôle ne sera assoupli.

### Tâches bloquées et tâches possibles

Bloqués : suite et validation de P10, puis lots suivants. Possible : conserver et relire le constat documentaire ; préparer le périmètre de recherche si l’option 10.1 est retenue. Aucun correctif ni action de plateforme n’est autorisé par cet arbitrage.

### Constat du superviseur et suite

Question 10 sans objet : la recherche que l'option 10.1 proposait de préparer est faite, en lecture seule, plateformes arrêtées, sur la consigne de l'utilisateur du 04/11/2026 : « Un lot qui échoue à la vérification t'arrête : tu cherches d'abord la cause et tu l'essaies ». Le fil porte les preuves.

Cause : ni l'isolation réseau ni Internet ne sont en défaut d'après ce passage, ils n'ont pas été lus. Au rallumage, le control-plane est passé de `192.168.64.2` à `192.168.64.3`, et le worker de `192.168.64.3` à `192.168.64.5`. Pendant quelques minutes, l'API a joint le kubelet du worker en croyant joindre celui du control-plane : le certificat, valable pour `.5`, a été refusé pour `.3`. Les pods du control-plane n'ont donc plus de journaux lisibles. Les deux pods de contrôle y étaient ; le contrôleur, sur le worker, répondait. `--verify` a été lancé 27 s après la fin du démarrage, pendant cette fenêtre.

Suite : section « Reprise de P10 » de `plan.md`, avec une attente en lecture seule avant `--verify`. L'exécution reste soumise à l'accord donné en collant le prompt de `supervision.md`. Le défaut de fond reste dans le code : `--verify` écrit `NON conforme` quand la sortie du test est illisible, au lieu de dire qu'il n'a rien pu lire. C'est un perfectionnement, à proposer en issue de `future/` (`AGENTS.md`, règle n° 4), pas dans ce lot.
