# MCA-242 — Robustesse du contrôleur : recherche, conception et arbitrages

Recherche initiale rédigée le 12/11/2026, à la demande de l'utilisateur (« propose-moi une série de propositions dans des arbitrages »).
Le code avait été lu sur `main` (`d5fdf60`) ; à cette étape, aucun défaut reproduit, test lancé ou code modifié.

**État final le 13/11/2026 : corrections prouvées, intégrées et clôture validée.** La preuve réelle est au §14,
l'accord « 9.1 » au §15 et l'intégration `7ac0e01` avec revue documentaire au §16. Les constats, options et blocages
antérieurs ci-dessous sont conservés comme historique, pas comme travail restant.

## 1. Recherche : les sept défauts dans le code actuel

Les lignes citées par le point d'étape du 29/10 ont bougé. Voici celles du code actuel (`code/mca_controller.py`).

| Défaut | Toujours présent | Où, aujourd'hui |
|---|---|---|
| Principal : erreur après une fusion acceptée | oui | `merge_and_promote` `:3399-3412` ; `record_merge` `:3239-3244` (référence des failles remplacée à la fusion) ; `reconcile_merges` `:3306` (ne reprend que `validated` et `merged`) ; `undeployed_task` `:2801-2803` (ne voit que `rolled-back`) ; `drop_closed_escalations` `:2778` (la PR fusionnée sort des décisions en attente) ; commentaire d'escalade faux `:496` ; même schéma dans `resume_stuck` `:3299-3301` et `repromote` `:2818-2820` |
| MCA-243 : erreur réseau pendant le traitement d'un échec | oui | fil sans protection `:3174` ; seule l'erreur de `woodpecker_pipeline_info` est rattrapée `:3036` ; résultat déjà marqué « vu » `:3152`, donc jamais rejoué ; tâche figée en `validating` (`:988-989`) |
| MCA-244 : relance de pipeline ratée | oui | `reconcile_once` `:3705-3709` : état `awaiting-ci` posé avant la relance, erreur seulement journalisée `:3714` ; idem `resume_security_wait` `:670-673` |
| MCA-245 : PR corrigée à la main après escalade | oui | `candidate_policy` `:988` (ne repasse pas `escalated` ni `obsolete` en validation) ; `preview_status` `:1144` (409 « sans objet ») ; `infra_retries` jamais remis à zéro (`:3054`, `:3692`) ; `last_preview_failure` jamais effacé (`:1167`, lu `:3042`) |
| MCA-254 : plafond de préproductions | oui | contrôle sous verrou `:1112-1117`, verrou relâché pendant `gitops_commit` `:1123`, préproduction marquée active seulement après `:1126-1132` |
| MCA-255 : failles sous exception gardées au retrait d'un projet | oui | `forget_project` `:1800-1801` n'efface pas `vuln_excepted` (écrit `:2390`, lu `:2836` et `:3856`) |
| MCA-274 : clés du contrat sans effet | oui, une seule | `promotion.require_ai_ui` (`config/projects.yaml:104`, ligne 50 des contrats de recette `demo-break` et `demo-vuln`) |

### 1.1 Ce que la recherche ajoute au défaut principal

Le point d'étape ne citait que la poussée impossible vers le dépôt GitOps. En fait, toute erreur levée après l'acceptation de la fusion
finit dans le même `except` (`:3408-3412`). Cela peut arriver à trois moments, avec trois conséquences différentes :

1. **Avant l'écriture de la nouvelle version dans le dépôt de production** (`gitops_read`, ou `gitops_commit` qui abandonne après
   3 essais). La production reste sur l'ancienne version. Le correctif est dans `main` mais pas en production, la dette le montre comme
   corrigé et aucune alerte ne part. C'est le cas du point d'étape.
2. **Pendant la vérification du démarrage** (`wait_production` : `argo_app` relève toute erreur de l'API Kubernetes autre que 404). La
   nouvelle version est déjà écrite et part en production sans que personne vérifie qu'elle démarre. Si elle plante, aucun retour arrière
   n'a lieu.
3. **Pendant le retour arrière** (`rollback` : `gitops_read` ou `gitops_commit` en échec). La production reste sur une version qui ne
   démarre pas, et le projet n'est pas arrêté : l'arrêt n'est noté qu'après le commit du retour arrière. La règle R3 (« jamais de
   déploiement d'une application qui ne démarre pas », non négociable) n'est plus tenue.

Les cas 2 et 3 ne demandent pas de décision : la règle R3 et la reprise après redémarrage (`docs/architecture/controller.md` §2.7.6) les
tranchent déjà (§2). Seul le cas 1 en demande une (question 1).

Autres constats :
- `sync_debt_issue`, appelée entre la fusion et la mise en production, rattrape elle-même ses erreurs de Forgejo : pas de risque nouveau.
- Le cas « fusion acceptée, mais `main` différent du commit validé » (`:3401-3404`) escalade lui aussi après une fusion réelle.

### 1.2 Audit des clés du contrat (MCA-274)

Méthode : chaque clé de `config/projects.yaml` (54 clés) et des deux contrats de recette (48 clés chacun) a été cherchée par son nom, en
position de clé, dans le contrôleur, le cœur, les workers, Renovate, le Day-0 et le kit de recette (script de lecture jetable, hors du
dépôt). Résultat : une seule clé n'est lue nulle part, `promotion.require_ai_ui`.

Son rôle est déjà tenu deux fois ailleurs :
- `ui.ai.required` dit si l'inspection de l'interface par l'IA est exigée (`code/mca_controller.py:1110`) ;
- la politique de tolérance de la règle R4 (`policy.security_first.tolerated_steps`, `code/mca_core.py:288`, `ui_tolerance`) dit si
  un échec d'interface bloque.

Limite : une recherche par nom ne voit pas une clé lue sous un autre nom. Aucune n'a été trouvée.

## 2. Ce qui est déjà tranché (aucune question)

Ces points découlent de règles ou de décisions déjà écrites. L'agent les tranche ; l'utilisateur peut toujours les contredire.

- **MCA-243 et MCA-244** : on applique la règle des pannes techniques déjà en place. Nouvel essai après un délai croissant (1 min × numéro
  de l'essai), escalade au plafond (`INFRA_RETRY_LIMIT` = 2), avec un message sans détail technique sensible.
  - MCA-243 : on rejoue le classement de l'échec, pas le pipeline (son résultat est déjà marqué « vu »).
  - MCA-244 : si la relance échoue, la PR repasse en « relance à faire » avec un nouveau délai.
- **MCA-245, comportement attendu** : il est déjà écrit.
  - `docs/architecture/controller.md` §2.6 : « escalated → validated : nouveau pipeline vert ».
  - Même document, §2.11 : « corriger à la main et pousser sur la branche : le pipeline suivant est jugé normalement ».
  - `docs/manuals/developer/escalation.md` : « corrigez … puis poussez ».
  - Contrainte : décision de l'utilisateur du 01/11/2026 (MCA-332), la tâche reste affichée « escaladée » pendant le nouveau pipeline.
    C'est donc l'étape `preview-ready` qui doit laisser passer un nouveau commit, sans changer l'état affiché.
  - Les pannes techniques et le « l'application plante » mémorisés tiennent à l'ancien commit : ils sont remis à zéro au nouveau commit.
    Reste le compteur de l'IA : question 2.
- **MCA-254** : la place de préproduction est réservée sous le verrou avant l'écriture dans le dépôt GitOps, et rendue si l'écriture
  échoue. La seconde demande reçoit la réponse actuelle : « plafond atteint, en file ».
- **MCA-255** : le retrait d'un projet efface aussi ses failles sous exception.
- **MCA-274** : `promotion.require_ai_ui` disparaît du contrat du projet, des deux contrats de recette et de la documentation qui la
  citerait. Un test vérifie que chaque clé du contrat est lue. La case dit déjà « a un effet, ou disparaît » ; lui donner un effet ferait
  doublon avec les deux réglages existants.
- **Défaut principal, cas 2 et 3 du §1.1** :
  - vérification interrompue : elle est reprise, comme après un redémarrage du contrôleur ; la version écrite est vérifiée, puis gardée
    ou retirée ;
  - retour arrière en échec : R3 s'applique. Le projet est arrêté d'abord, puis le retour arrière est retenté jusqu'à réussir, et signalé.
- **Défaut principal, dans tous les cas** :
  - après une fusion réelle, le message posé sur la PR ne dit plus « aucune fusion ni promotion ne sera effectuée » ;
  - une ancienne correction ne remplace jamais en production une version plus récente déjà en production. `main` n'avance que par avance
    rapide, donc une correction plus récente contient l'ancienne.

## 3. Questions à l'utilisateur

### Question 1 : quand la mise en production d'une correction déjà fusionnée ne peut pas partir, que fait la plateforme ?

**Situation actuelle** (cas 1 du §1.1). Une PR passe tous ses contrôles et est fusionnée dans `main`. Juste après, la plateforme n'arrive
pas à écrire la nouvelle version dans le dépôt qui décrit la production, par exemple parce que Forgejo redémarre.

Aujourd'hui :
- la PR est marquée « intervention humaine requise », avec un message qui dit, à tort, qu'aucune fusion n'aura lieu ;
- la production garde l'ancienne version ;
- l'issue « dette de sécurité » affiche la faille comme corrigée ;
- rien ne relance la mise en production ;
- au tour suivant, la PR, fusionnée donc fermée, sort même de la liste des décisions en attente.

Personne n'est prévenu. Preuve : `code/mca_controller.py:3399-3412`, `:3306`, `:2801-2803`, `:2778`, `:496`.

**Pourquoi c'est à l'utilisateur de décider.** C'est un cas que la règle R3 ne couvre pas (`docs/manuals/administrator/business-rules.md`).
R3 dit quoi faire quand l'application ne démarre pas : retour arrière, projet arrêté, reprise par l'administrateur. Elle ne dit rien
quand la mise en production ne part pas du tout. La décision touche la sécurité (R1 : « patcher le plus vite possible ») et
l'exploitation (faut-il un geste de l'administrateur ?).

Les trois options ont un point commun : le décalage « fusionné, pas en production » est signalé dès le premier échec, dans l'issue de
dette et dans `--verify`, comme pour un retour arrière (MCA-106). La dette n'est plus jamais fausse.

**Option 1.1 : nouvel essai automatique, sans limite, avec un délai qui grandit.**
- *Ce qui se passe* : nouvel essai 1 min après l'échec, puis après 2 min, 3 min, et ainsi de suite jusqu'à un essai toutes les 10 min,
  tant que ça ne passe pas. Dès que Forgejo répond, la correction part en production, avec la vérification habituelle du démarrage. Le
  projet n'est pas arrêté.
- *Pour les développeurs* : rien à faire. La PR porte le commentaire « fusionnée ; mise en production en attente, nouvel essai
  automatique ». Leurs autres PR continuent. Si une PR plus récente part en production, elle emporte la correction avec elle.
- *Pour l'administrateur* : rien à faire pour une panne passagère. Il voit le décalage dans l'issue de dette et dans `--verify`
  (« fusionnée depuis X min, pas en production, prochain essai à HH:MM »). Si la cause ne se règle pas seule (fichier de production
  illisible, par exemple), le décalage reste affiché jusqu'à ce qu'il la règle. Coût machine négligeable : au plus un essai d'écriture
  toutes les 10 min.
- *Pour les applications de la chaîne* : la correction arrive en production au plus tard environ 10 min après le retour de Forgejo, sans
  humain. Aucun risque pour la production : tant que l'écriture échoue, rien n'y change.
- *Coût et réversibilité* : rien de nouveau pour l'administrateur. Côté code, une reprise de plus dans la boucle, qui sait déjà reprendre
  une mise en production interrompue par un redémarrage. Réversible : le délai se change.

**Option 1.2 : trois essais rapprochés, puis arrêt du projet jusqu'à sa reprise par l'administrateur.**
- *Ce qui se passe* : trois essais en environ 6 min (après 1, 2 puis 3 min). S'ils échouent tous, le projet est arrêté comme après un
  retour arrière. La correction part en production quand l'administrateur reprend le projet (`--resume-project`, qui rejoue déjà la mise
  en production).
- *Pour les développeurs* : après l'arrêt, aucune PR du projet n'est plus fusionnée ni mise en production jusqu'à la reprise. Un
  commentaire l'explique sur la PR.
- *Pour l'administrateur* : il doit intervenir après chaque panne de Forgejo de plus de 6 min environ qui tombe pendant une mise en
  production : lire l'alerte, vérifier, lancer `bin/mca-init-day0-kiac_mca.sh --resume-project NOM "raison"`. C'est le même geste
  qu'après un retour arrière.
- *Pour les applications de la chaîne* : la correction n'arrive en production qu'après ce geste. L'exposition dure tout le temps de
  réaction de l'administrateur (nuit, week-end).
- *Coût et réversibilité* : réutilise l'arrêt et la reprise qui existent déjà. Réversible.

**Option 1.3 : aucun nouvel essai automatique, arrêt du projet tout de suite.**
- *Ce qui se passe* : dès le premier échec, le projet est arrêté et le décalage signalé. La correction part au `--resume-project`.
- *Pour les développeurs* : comme 1.2, mais dès le premier échec.
- *Pour l'administrateur* : un geste à chaque échec, même pour une panne d'une seconde.
- *Pour les applications de la chaîne* : exposition jusqu'au geste humain, même pour une panne d'une seconde.
- *Coût et réversibilité* : le plus simple à écrire. Réversible.

**Si l'utilisateur ne décide pas.** Le comportement actuel reste : correction fusionnée mais hors production, dette affichée corrigée à
tort, aucune alerte. Les six autres défauts et les cas 2 et 3 du §1.1 peuvent être corrigés sans cette réponse.

**Recommandation : 1.1.** Un échec d'écriture ne touche pas la production. L'arrêt de R3 sert à éviter de remplacer en boucle une
application qui marche par une qui plante : cette raison ne s'applique pas ici. R1 demande que le correctif parte le plus vite possible,
sans attendre un humain. La panne la plus probable (Forgejo qui redémarre) se règle seule, et le décalage reste visible tant qu'il dure.

**Tâches bloquées** : la correction du cas 1 du défaut principal. **Tâches qui peuvent avancer** : MCA-243, MCA-244, MCA-254, MCA-255,
MCA-274, les cas 2 et 3 du défaut principal, et le signalement du décalage, commun aux trois options.

*Détails techniques pour l'agent* :
- Après `accepted = True`, ne plus passer par `escalate`. La tâche reste `merged`, avec `promotion.state` à `None` ou `committing`, pour
  que `reconcile_merges` → `resume_stuck` rejoue la mise en production. Ajouter un `retry_at` (délai `infra_retry_delay`, plafonné à
  10 min pour 1.1).
- Étendre `undeployed_task` aux tâches `merged` dont la promotion n'est pas `done` après un premier échec.
- Ne rejouer que si aucune tâche plus récente du même projet n'est `promoted` ; sinon, marquer la tâche comme couverte.
- Options 1.2 et 1.3 : poser `halted` et réutiliser `resume_project` → `repromote`.
- Même traitement dans `resume_stuck` et `repromote`.

### Question 2 : une PR corrigée à la main après une escalade, dont le nouveau commit casse encore les tests : l'IA la répare-t-elle de nouveau ?

**Situation actuelle.** Quand l'IA n'a pas su faire repasser les tests en 3 tentatives (R2), la PR est confiée à un humain, qui corrige
et pousse. Aujourd'hui, son nouveau commit est bloqué dès la préproduction : c'est le défaut MCA-245, corrigé dans tous les cas (§2). Une
fois ce blocage levé, il reste un cas : si le commit de l'humain casse encore les tests, le compteur de l'IA est toujours à 3 sur 3. Il
n'est jamais remis à zéro (`attempts`, `code/mca_controller.py`).

**Pourquoi c'est à l'utilisateur de décider.** C'est la règle R2 (« une IA retravaille le code jusqu'à ce que les tests passent, plafond
de 3, puis escalade ») appliquée à un cas qu'elle ne prévoit pas : le travail d'un humain après une escalade. La réponse change ce que
vit le développeur et la vitesse d'un correctif de sécurité (R1, et MCA-213 : une PR de sécurité escaladée fait attendre toutes les
autres PR du projet).

**Option 2.1 : le nouveau commit est jugé comme une PR neuve, réparation par l'IA comprise.**
- *Ce qui se passe* : tous les compteurs repartent à zéro. Si les tests cassent, l'IA a de nouveau jusqu'à 3 tentatives, puis la PR est
  escaladée.
- *Pour les développeurs* : si leur correction casse encore les tests, l'IA peut pousser des commits sur la branche, comme sur toute PR.
  Si elle passe, rien ne change pour eux.
- *Pour l'administrateur* : rien de nouveau. Au pire, trois réparations de plus (jusqu'à 30 min chacune avec le modèle local, plafond
  `repair_timeout_seconds` du contrat).
- *Pour les applications de la chaîne* : un correctif de sécurité repris par un humain, mais encore imparfait, peut être terminé par l'IA
  et partir plus tôt.
- *Coût et réversibilité* : simple. Réversible.

**Option 2.2 : seuls les compteurs techniques repartent à zéro ; tout nouvel échec des tests revient directement à l'humain.**
- *Ce qui se passe* : si les tests cassent, la PR est de nouveau escaladée tout de suite, sans réparation.
- *Pour les développeurs* : seuls maîtres de la PR après l'escalade. Aucun commit de l'IA sur leur correction, et chaque essai raté leur
  revient.
- *Pour l'administrateur* : rien de nouveau, et moins de temps machine.
- *Pour les applications de la chaîne* : un correctif de sécurité repris par un humain avance au rythme de cet humain ; pendant ce temps,
  les autres PR du projet attendent (MCA-213).
- *Coût et réversibilité* : simple. Réversible.

**Si l'utilisateur ne décide pas.** La correction d'MCA-245 se fait sans toucher au compteur de l'IA. On obtient donc l'option 2.2 de
fait : l'IA reste à 3 sur 3 sur cette PR.

**Recommandation : 2.1.** C'est ce qu'écrit déjà le §2.11 de `docs/architecture/controller.md` (« le pipeline suivant est jugé
normalement »), et ce que veut R1 pour un correctif de sécurité. Le développeur garde la main : l'IA n'intervient que si les tests
cassent.

**Tâches bloquées** : seulement la remise à zéro du compteur de l'IA. **Tâches qui peuvent avancer** : tout le reste d'MCA-245.

*Détails techniques pour l'agent* :
- Au premier `candidate_policy` d'un nouveau SHA sur une tâche `escalated` ou `obsolete` dont la PR est ouverte : remettre à zéro
  `infra_retries` et `last_preview_failure`, et `attempts` avec l'option 2.1.
- `preview_status` accepte `escalated` quand la préproduction est celle du nouveau SHA.
- Retirer l'étiquette `mca-escalated` à la validation.

### Question 3 : quelle preuve sur la plateforme de test avant de fusionner ?

**Situation actuelle.** La case 2 d'« Attendu » demande `bin/check_all.sh` vert et le déploiement sur le cluster de test. Chaque défaut
aura un test rapide qui échoue avant la correction (case 1). Aucun des sept défauts n'a été reproduit sur une vraie plateforme : tous ont
été trouvés en lisant le code.

**Pourquoi c'est à l'utilisateur de décider.** C'est un arbitrage entre le temps passé sur la plateforme de test et le niveau de preuve
(« un test réel reste indispensable pour déclarer une fonctionnalité prouvée », `.claude/rules/checks-and-tests.md`).

**Option 3.1 : tests rapides, déploiement, puis un passage normal.**
- *Ce qui se passe* : un test rapide par défaut, puis la mise en service du nouveau contrôleur sur la plateforme de test, puis une PR de
  test qui fait le parcours normal jusqu'à la production, pour prouver que rien n'est cassé.
- *Pour les développeurs* : rien.
- *Pour l'administrateur* : rien ; seule la plateforme de test est concernée.
- *Pour les applications de la chaîne* : le parcours normal est garanti. Les nouvelles reprises ne sont prouvées que par les tests
  rapides, avec des doublures de Forgejo, Woodpecker et Kubernetes.
- *Coût et réversibilité* : le plus faible, le passage d'une PR de test (durée à mesurer : celle d'une PR de recette).

**Option 3.2 : comme 3.1, plus une reproduction réelle du défaut principal.**
- *Ce qui se passe* : sur la plateforme de test, on empêche temporairement l'écriture dans le dépôt de production pendant la mise en
  production d'une PR de test. On constate le signalement et la reprise (selon la réponse à la question 1), puis on rétablit l'écriture
  et on constate que la correction part en production. La modification temporaire est annulée et notée dans le fil (MCA-91).
- *Pour les développeurs* et *pour l'administrateur* : rien ; seule la plateforme de test est concernée.
- *Pour les applications de la chaîne* : le défaut le plus grave est prouvé en vrai.
- *Coût et réversibilité* : un passage de PR de plus et une modification de Forgejo sur la plateforme de test, annulée aussitôt.

**Option 3.3 : reproduction réelle de chaque défaut.**
- *Ce qui se passe* : on provoque en vrai chaque panne : Forgejo qui répond 502 au bon moment, Woodpecker injoignable pendant une relance,
  deux préproductions demandées à la même seconde, etc.
- *Pour les développeurs* et *pour l'administrateur* : rien ; seule la plateforme de test est concernée.
- *Pour les applications de la chaîne* : chaque défaut est prouvé en vrai.
- *Coût et réversibilité* : élevé. Plusieurs pannes sont difficiles à provoquer de façon fiable au bon instant, avec un risque d'essais
  non concluants.

**Si l'utilisateur ne décide pas.** On fait 3.1, le minimum demandé par la case 2.

**Recommandation : 3.2.** Le défaut principal est celui qui laisse la production vulnérable sans alerte. Le prouver en vrai coûte peu ;
les autres défauts sont bien couverts par des tests rapides.

**Tâches bloquées** : aucune avant la fin de l'implémentation ; seules la case 2 et la fusion attendent la réponse.

*Détails techniques pour l'agent* : bloquer l'écriture dans `ci-admin/apps-gitops` sur le Forgejo de la plateforme de test, par exemple
en protégeant temporairement sa branche `main`. Le moyen exact est à vérifier avant l'essai : le contrôleur pousse avec un compte
d'administration, qu'une protection de branche pourrait ne pas arrêter. Vérifier ensuite que la protection est retirée et que la mise
en production repasse.

## 4. Réponses de l'utilisateur (12/11/2026)

Citées mot pour mot : « 1.1 / 2.1 / 3.2 ».

- **Question 1 → 1.1** : nouvel essai automatique, sans limite, avec un délai qui grandit (1, 2, 3… min, puis toutes les 10 min) ; décalage signalé dès le premier échec ; projet jamais arrêté pour cette cause. Reporté dans la règle R3 (`docs/manuals/administrator/business-rules.md`).
- **Question 2 → 2.1** : le nouveau commit d'une PR corrigée à la main après une escalade est jugé comme une PR neuve, réparation par l'IA comprise. Reporté dans la règle R2.
- **Question 3 → 3.2** : tests rapides, déploiement, une PR de test jusqu'à la production, et reproduction réelle du défaut principal. Case 2 d'« Attendu » corrigée en conséquence.

Mise en œuvre : `plan.md` et `supervision.md`.

## 5. Question posée pendant l'exécution du lot D (12/11/2026)

Les lots D et E s'exécutent dans une même session. L'exécuteur s'est arrêté au premier commit du lot D (MCA-243) parce qu'un test existant casse. Aucune décision n'est prise à sa place (`AGENTS.md`, règle n° 1 et §6).

### Question 4 : quand Woodpecker ne répond pas au moment de comprendre pourquoi un pipeline a échoué, la PR est-elle escaladée tout de suite, ou après quelques essais ?

**Situation actuelle.** Quand un pipeline échoue, la plateforme interroge Woodpecker pour savoir quelle étape a échoué et pourquoi. Si Woodpecker ne répond pas, ou refuse parce que son jeton manque (message du code : « token Woodpecker non configuré (phase --finalize non effectuée) »), la PR passe aussitôt en « intervention humaine requise ». Le commentaire posé sur la PR recopie le texte brut de l'erreur, qui peut contenir des adresses internes et jusqu'à 200 caractères de la réponse du serveur. Preuve : `code/mca_controller.py`, fonction `handle_failure` (`except UpstreamError` → `escalate(... "classification impossible ({exc})" ...)`) et fonction `wp` (le message du jeton absent).

Le plan du lot D (ajout du 12/11/2026 à la supervision du lot C, `plan.md` §4.1) retire cette escalade immédiate : l'erreur est rejouée après 1 puis 2 minutes, puis la PR est escaladée au troisième échec, sans texte d'erreur (`design.md` §2). Un test existant vérifie pourtant l'ancienne conduite : `RepairLoopTests.test_missing_woodpecker_token_means_no_blind_repair` (`code/tests/test_mca_controller.py`). Il simule un jeton absent, déclenche un échec de pipeline et exige que la PR soit « escaladée » aussitôt et qu'aucune réparation ne parte. Avec la correction du plan, la PR n'est pas encore escaladée après le premier échec : le test échoue. Constat : `cd code/tests && python3 -m unittest test_mca_controller test_controleur_doc` → `Ran 392 tests`, `FAILED (failures=1)`, ce test seul ; `test_gitops_yaml` → `OK`. La vérification faite en préparant le lot D (« aucun test ni document ne cite ce texte ») portait sur le texte « classification impossible », pas sur ce comportement.

**Pourquoi c'est à l'utilisateur de décider.** Changer ce qu'un test existant exige, c'est changer une règle de fonctionnement déjà vérifiée : l'exécuteur n'a pas le droit de le faire seul. La réponse touche l'exploitation : au bout de combien de temps un développeur ou l'administrateur est alerté quand Woodpecker est en panne ou mal configuré. Elle touche aussi la règle R2 de gestion (tests unitaires obligatoires, jamais contournés).

**Option 4.1 : adapter ce test à la règle du plan (recommandée).**
- *Ce qui se passe* : Woodpecker en erreur pendant le classement d'un échec → nouvel essai environ 1 min plus tard, puis environ 2 min plus tard ; au troisième échec, la PR est escaladée avec « erreur technique : UpstreamError » et sans adresse. Aucune réparation par l'IA n'est lancée à aucun moment. Le test garde son but (« pas de réparation à l'aveugle ») et attend l'escalade au plafond au lieu du premier échec.
- *Pour les développeurs* : une panne brève de Woodpecker n'escalade plus leur PR à tort. Pour une panne durable ou un jeton absent, l'escalade arrive environ 3 min plus tard et ne contient plus d'adresse interne.
- *Pour l'administrateur* : moins d'escalades à tort ; l'alerte sur un jeton absent est retardée d'environ 3 min. Rien à faire de plus.
- *Pour les applications qui passent dans la chaîne* : aucune différence ; cette étape n'écrit jamais en production.
- *Coût et réversibilité* : quelques lignes de test à réécrire ; réversible.

**Option 4.2 : garder l'escalade immédiate pour le seul cas du jeton Woodpecker absent.**
- *Ce qui se passe* : un contrôle de plus dans le traitement des échecs : jeton absent (erreur de configuration, pas une panne passagère) → escalade tout de suite, sans texte d'erreur ; toute autre erreur suit le plan (essais puis escalade). Le test existant reste tel quel.
- *Pour les développeurs* : comme 4.1, sauf jeton absent (escalade immédiate).
- *Pour l'administrateur* : alerte immédiate sur un jeton absent ; code et test de plus à maintenir.
- *Pour les applications qui passent dans la chaîne* : aucune différence.
- *Coût et réversibilité* : du code qui n'est pas dans le plan (un cas de plus, un test de plus) ; réversible.

**Option 4.3 : renoncer à l'ajout du 12/11/2026 : garder l'escalade immédiate sur toute erreur de Woodpecker.**
- *Ce qui se passe* : le `try`/`except` de `handle_failure` reste ; le test existant reste ; le test n° 7 du plan est retiré. Une seule erreur de Woodpecker suffit à escalader la PR, avec le texte de l'erreur dans le commentaire.
- *Pour les développeurs* : une panne brève de Woodpecker escalade encore leur PR à tort (elle doit être relancée à la main), ce que `design.md` §2 voulait éviter.
- *Pour l'administrateur* : alertes immédiates, mais parfois fausses ; adresses internes toujours visibles dans les commentaires de PR.
- *Pour les applications qui passent dans la chaîne* : aucune différence.
- *Coût et réversibilité* : le moins de travail ; réversible, mais le défaut qui a motivé l'ajout reste.

**Si l'utilisateur ne décide pas.** Le lot D reste arrêté avant son premier commit (MCA-243), le lot E n'est pas commencé, le contrôle complet n'est pas lancé. Le travail déjà écrit reste non commité dans le dossier de l'exécuteur, avec une copie dans `/tmp`. Rien n'est livré sur la branche.

**Recommandation : 4.1.** C'est la règle proposée au §2 : nouvel essai, puis escalade au plafond, sans détail technique. Le test garde sa garantie utile (aucune réparation à l'aveugle) ; le délai de l'alerte change d'environ 3 min, augmenté du temps de réconciliation et des appels. Cela vaut aussi pour un jeton absent après une régression de configuration, pas seulement avant `--finalize`. Une recommandation n'est pas une décision.

**Avis de la supervision (12/11/2026).** Même recommandation, 4.1 : le cas relève de la règle déjà écrite au §2 (MCA-243 : panne technique pendant le traitement d'un échec → nouvel essai, escalade au plafond, sans détail technique). Le test existant date d'avant cette règle ; sa garantie utile (aucune réparation à l'aveugle) est gardée. La supervision a aussi trouvé que l'adaptation proposée par l'exécuteur (tâche forcée en `validating`) aurait caché un défaut plus grave de la version arrêtée : la reprise n'avait lieu que dans trois états, alors qu'une PR neuve est en `new` ; corrigé dans `plan.md` §4.1. La réponse reste à l'utilisateur. Le texte d'accord proposé dans `supervision.md` n'est ni une décision acquise ni une preuve d'accord : seul un message de lancement explicitement donné par l'utilisateur, avec le choix 4.1, autorise cette adaptation. La demande de relire et corriger la supervision ne constitue pas ce lancement.

**Seconde supervision (12/11/2026).** `plan.md` précise aussi la propriété d'une reprise, la comparaison du candidat et du pipeline, la libération après échec de lancement d'un fil et la reprise depuis l'état durable. Ces précisions corrigent l'implémentation prévue de la règle proposée ; elles ne décident pas la question 4. Le jeton absent n'est pas garanti impossible après `--finalize` (une configuration peut régresser) : dans l'option 4.1, toute absence de jeton est traitée au même plafond. Les délais d'environ 1 puis 2 minutes sont des délais minimaux avant les essais ; la boucle de réconciliation et la durée des appels peuvent les allonger.

**Tâches bloquées** : le premier commit du lot D (MCA-243), donc tout le lot D, le lot E (qui attend le lot D) et le contrôle complet de fin de session. **Tâches qui peuvent avancer** : aucune dans cette session ; MCA-244, MCA-254, MCA-255 et MCA-274 ne dépendent pas de la réponse, mais le plan les range après MCA-243.

*Détails techniques pour l'agent* :
- 4.1 : dans `test_missing_woodpecker_token_means_no_blind_repair`, après le premier `ci_failed(11)`, vérifier `jobs == []` et `failure_retry.n == 1`, puis rejouer jusqu'au plafond (`failure_retry.at` mis dans le passé, `reconcile_once`) et vérifier `escalated` et `jobs == []`. **Corrigé par la supervision du lot D** : la tâche reste en `new`, jamais forcée en `validating` ; c'est la reprise qui doit fonctionner dans cet état (`plan.md` §4.1 et §4.3, « Test existant adapté »).
- 4.2 : dans `handle_failure_safely` ou `handle_failure`, tester `WOODPECKER_TOKEN` avant l'appel et escalader sans passer par `failure_retry` ; reprendre le plan et sa matrice de tests avant exécution.
- 4.3 : restaurer le `try`/`except` d'origine dans `handle_failure`, reprendre le test n° 7 et les autres attentes qui dépendent de 4.1 ; reprendre le plan et sa matrice de tests avant exécution.

**Réponse réelle de l’utilisateur (12/11/2026, 17:38).** Option 4.1 retenue explicitement, adaptation du test existant et reprise des lots D et E selon cb7b359 autorisées ; texte réel cité dans l’entrée utilisateur du fil à 17:38. Deux reprises après environ 1 puis 2 minutes, escalade au troisième échec, jeton Woodpecker absent compris, aucune réparation à l’aveugle.

## 6. Reprise après l'arrêt du lot F (12/11/2026)

### Question 5 : comment préparer la reprise de la preuve réelle et sa production de départ ?

**Situation actuelle.** Sur FastBookPro, `mca-cluster` porte le contrôleur de
`5f9160ce8b22179d189e464078f21a5fe4c80e42`. La réinstallation du dépôt d'infra a rendu
`Verdict : GO`, code 0 ; les SHA-256 du contrôleur et du cœur dans le pod correspondent aux sources.
Le contrôle initial du lot F rend toutefois 3 : 25 contrôles réussis, aucun échec, préflight oMLX non joué
(`GET /models -> 0`, service arrêté ou injoignable). Le plan §6.2, point 5, exige code 0 avant la panne.
La plateforme est restée en Pause, sans PR de test ni blocage des écritures.

Le contrôle signale aussi une production non amorcée, confirmé en lecture seule : image
`forgejo.local/ci-admin/demo-app:unpromoted`, zéro réplique demandée. Le point 7 du plan attend une
référence complète avec `sha256:` à comparer pendant le blocage ; cette référence n'existe pas encore.
La remise en service d'oMLX ne résoudrait donc pas à elle seule ce second prérequis. Preuves :
`.local/state/mca242-proof.NTBNqq/verify-initial.log`, `verify-initial.exit` et `production-at-stop.txt`.

**Complément de supervision (12/11/2026).** L'arrêt était conforme au prompt `dcf6873`, mais
la disponibilité d'oMLX n'est pas une dépendance établie de cette preuve de promotion. La règle R13
(`docs/manuals/administrator/business-rules.md`) demande de jouer les tests indépendants de l'IA
quand celle-ci manque ; le code 3 dit que les autres contrôles ont réussi. Sur le banc, le contrat
`mca-projects` est exactement celui de `5f9160c` (SHA-256
`a5f2054f98442595ff6d148fc65903970133a6fcbf164ed140ec3874e887cd14`) : aucun bloc `ui` actif.
Dans ce code, `ui_steps` ne génère pas d'étape d'interface sans ce bloc, et les contrôles avant
fusion n'exigent alors aucun rapport d'inspection IA. Une PR limitée à un commentaire peut donc
être essayée sans oMLX ; sa réussite reste à constater, et un besoin de réparation changerait
cette situation. Aucun test de code ni porte de sécurité ne doit être ignoré pour la faire passer.

Les lectures de supervision confirment aussi la Pause, les deux empreintes du code déployé,
`demo-app:unpromoted` à zéro réplique, aucune PR ouverte et la protection attendue d'`apps-gitops`.
Journaux : `.local/state/mca242-supervision-f.wmRpIY/health.log`, `state.log` et `projects-live.yaml`.
Le préflight oMLX et `--verify` n'ont pas été rejoués ; leur résultat reste celui de l'exécuteur.

**Question et raison de l'arbitrage.** Faut-il préparer une reprise avec oMLX, ou une reprise
indépendante de l'IA conforme à R13, avec dans les deux cas un passage normal qui amorce la
production avant la panne ? La seconde voie change la porte `--verify` code 0 du prompt déjà
autorisé ; la première ajoute une intervention sur un service partagé du Mac. Le déroulé doit
aussi prévoir explicitement la PR d'amorçage. La supervision recommande une voie mais n'enregistre
aucun choix à la place de l'utilisateur et ne change pas encore le contrat d'exécution.

**Option 5.1 : faire préparer une reprise avec oMLX disponible et une PR d'amorçage.**
- *Ce qui se passe* : préparer le démarrage du service d'IA existant et son retour à l'état trouvé,
  puis une production de départ vérifiée avant la panne. Le plan et le prompt précisent l'amorçage,
  les PR nécessaires, les relevés et le nettoyage ; leur exécution attend un accord explicite propre
  à cette reprise. Les exigences de tests et de démarrage en production restent celles déjà décidées.
- *Pour les développeurs* : aucune intervention sur leurs PR ; seules des PR de démonstration
  supplémentaires, explicitement prévues, pourraient être nécessaires.
- *Pour l'administrateur* : le service d'IA existant consommera des ressources du Mac pendant la
  preuve ; aucun nouvel outil ni modèle n'est prévu à l'installation. Le traitement exact et le
  temps nécessaire pour rendre le service disponible restent à établir sans lire de secret.
- *Pour les applications de la chaîne* : `demo-app` aura une première version passée par les tests,
  puis la preuve pourra comparer sa production pendant le blocage et après la reprise automatique.
  Seule la plateforme de test est concernée.
- *Coût et réversibilité* : préparation supplémentaire et temps d'un passage initial de PR à mesurer.
  La Pause et la protection seront rétablies ; les commits de démonstration sans effet fonctionnel
  resteront dans le dépôt de `demo-app`, comme prévu pour la preuve actuelle.

**Option 5.2 : reporter la preuve réelle et conserver l'état actuel.**
- *Ce qui se passe* : arrêter ici le lot F ; le contrôleur testé reste déployé, le dossier est sur
  `main`, la plateforme reste en Pause et la case de preuve réelle reste ouverte.
- *Pour les développeurs* : aucune PR de test supplémentaire ; la reprise automatique après une
  écriture refusée reste prouvée par les tests locaux, pas par cette plateforme.
- *Pour l'administrateur* : aucune mise en service d'oMLX ni opération supplémentaire ; le cache
  et la plateforme portent toujours MCA-242, à prendre en compte avant toute autre recette.
- *Pour les applications de la chaîne* : `demo-app` reste non amorcée ; aucune nouvelle version
  n'est mise en production par cette session.
- *Coût et réversibilité* : pas de coût d'exécution supplémentaire immédiat ; la preuve pourra être
  reprise après préparation et accord. La validation réelle et la clôture restent différées.

**Option 5.3 : préparer une reprise indépendante d'oMLX, avec une PR d'amorçage (recommandée par la supervision).**
- *Ce qui se passe* : prévoir une première PR de démonstration sans panne, menée jusqu'à une
  production prête au digest complet de cette PR ; elle prouve le passage normal et donne la
  référence de départ. Prévoir ensuite une seconde PR pour le blocage et la reprise de promotion.
  Le contrôle de plateforme doit rendre 0, ou 3 uniquement si tous les autres contrôles passent
  et que seul oMLX manque. L'IA reste déclarée non testée dans ce dernier cas. Un échec du
  pipeline ou un besoin de réparation empêche de valider cette preuve ; aucun contournement.
- *Pour les développeurs* : aucune opération sur leurs PR ; deux PR de démonstration prévues,
  plus au maximum un nouvel essai de panne si la fenêtre est manquée, à préciser dans le prompt.
- *Pour l'administrateur* : aucun démarrage ni changement d'oMLX ; le banc, sa protection et sa
  Pause sont gérés comme dans la preuve prévue. Le résultat distingue la preuve du contrôleur
  de celle de l'IA, qui reste absente si oMLX ne répond pas.
- *Pour les applications de la chaîne* : `demo-app` doit réellement démarrer après les contrôles
  normaux ; pendant la panne, sa production reste au digest de référence, puis passe au digest
  de la seconde PR par la reprise automatique. Aucun déploiement forcé.
- *Coût et réversibilité* : le temps de deux passages de PR, à mesurer sur ce banc, sans temps
  de remise en service de l'IA. La protection et l'état opérationnel sont rétablis ; les commits
  de démonstration et la production de test restent, comme pour l'option 5.1.

**Sans décision.** L'option 5.2 est l'état laissé : Pause conservée, aucune panne injectée,
aucune fusion ni clôture, code déployé et cache issus d'MCA-242.

**Recommandation de la supervision : 5.3.** L'amorçage est nécessaire pour comparer une vraie
production pendant la panne ; la remise en service de l'IA ne l'est pas pour ce parcours si ses
tests passent sans réparation. Cette voie applique R13 et conserve la preuve 3.2 demandée :
passage normal, refus d'écriture, signalement, nouveaux essais automatiques, production prête au
digest attendu. Le prompt `dcf6873` exigeait toutefois 0 : son accord ne vaut pas accord pour
la recette révisée. La recommandation 5.1 de l'exécuteur reste dans son entrée de fil.

**Reprise de préparation (12/11/2026).** Après « ok on reprendra plus tard. arrete », l'utilisateur
demande « ok reprends le travail ». La supervision reprend la préparation de la voie recommandée
5.3, rendue concrète dans `plan.md` §6 et dans le prompt F de `supervision.md`. Deux PR sont
prévues, trois au plus si la fenêtre de blocage est manquée ; aucun redéploiement de ce qui est
déjà conforme, aucune installation ni remise en service d'oMLX. La fermeture et la suppression
des seules PR et branches créées par la session sont prévues en cas d'arrêt. Le passage en
Production lance Renovate : une PR étrangère fait arrêter la preuve, elle n'est pas modifiée.
Cette demande de reprise est consignée comme telle ; aucun accord d'exécution du nouveau
prompt, dont l'utilisateur n'avait pas encore le texte, n'est enregistré par anticipation.

**Tâches bloquées** : exécution du lot F révisé, preuve réelle et validation finale, jusqu'à
l'accord propre à ce plan. **Tâches qui ont avancé** : revue, plan détaillé et prompt de reprise,
contrôles documentaires et suivi. Aucun scénario réel n'a été lancé pendant cette préparation.

*Détails techniques pour la préparation de reprise* : conserver le SHA attendu ; repartir des documents
de `main` et de l'état réel du banc. Ne pas relancer la reconstruction ou la réinstallation pour le seul
retour sur `main`. Selon l'option retenue, prévoir un préflight oMLX réussi sans accès aux secrets par
l'agent, ou une porte 0/3 conforme à R13, sans variable qui saute un contrôle. Dans les deux cas :
amorçage par la chaîne normale, digest complet servant de référence, nombre de PR autorisées et retour
de chaque modification temporaire. Le nouveau prompt remplace celui de `dcf6873` dans le document,
sans en hériter l'autorisation. La recette prévoit aussi des sondes HTTP sans clé avant `start`
ou `--verify` : si oMLX répond sur la boucle locale seulement, arrêter avant sa possible relance
automatique par ces commandes, pour respecter le périmètre sans intervention sur le service partagé.


## 7. Arrêt de la reprise : les correctifs de sécurité de la démonstration précèdent la preuve

Cette section décrit le blocage réel du lot F et le périmètre à décider avant une nouvelle préparation.

**Situation actuelle.** L'utilisateur a transmis le plan poussé en `6ca61ad` et demandé :
« Utilise le prompt et termine ce ticket ». Cet accord autorise la reprise 5.3 ; il ne donne
aucune autorisation de fusion du dépôt MCA. Sur FastBookPro, cluster `mca-cluster`, contrôleur
`5f9160ce8b22179d189e464078f21a5fe4c80e42`, les deux empreintes et le contrat concordent ; le
contrôle initial donne 3, 25 réussites, aucun échec et seul le préflight oMLX non joué.

Le passage en Production crée deux PR de sécurité de `renovate-bot` dans `demo-app` :
PR 2, Express 4.20.0, puis PR 3, Lodash 4.18.1. Le contrôleur a escaladé la PR Express : son
commentaire du 12/11 à 20:17:41 UTC nomme `GHSA-q8mj-m7cp-5q26`, ajoutée par `qs@6.13.0`.
La PR Lodash a passé ses contrôles mais attend cette PR prioritaire (commentaire de 20:19:12 UTC).
Ces faits sont les verdicts de cette plateforme ; aucune recherche de version corrigée ni de
solution n'a encore été menée. Les commentaires sont conservés dans le dossier durable du fil.

Le point 5 du plan impose l'arrêt devant toute PR étrangère : aucune PR d'amorçage ou de panne
n'a été créée et aucune protection n'a été modifiée. Pause rétablie, production toujours
`:unpromoted`, zéro réplique ; les PR et la préproduction de Renovate sont laissées au contrôleur.
Le lot F n'est pas validé, le ticket reste ouvert. Aucune fusion, clôture ou exception de sécurité.

**Question 6 : faut-il préparer le traitement de ce blocage de sécurité dans la démonstration
avant de reprendre la preuve d'MCA-242 ?** C'est une extension du périmètre : le prompt accepté
interdit de modifier les PR étrangères et demande l'arrêt à leur apparition. Le choix concerne
les dépendances de l'application de démonstration et les opérations autorisées sur ses PR,
pas les sept corrections du contrôleur déjà validées localement.

**Option 6.1 — Préparer le traitement de la dépendance indirecte vulnérable, puis une reprise
compatible avec les correctifs de sécurité (recommandée).**
- *Ce qui se passe* : rechercher une combinaison de dépendances qui passe les contrôles sans
  exception ; concevoir et planifier l'intervention ciblée sur la démonstration et l'ordre des PR,
  puis présenter le plan. Son exécution exige ensuite l'accord explicite de l'utilisateur.
- *Pour les développeurs* : les PR de sécurité gardent leur priorité ; aucun contrôle contourné.
  La PR de preuve d'MCA-242 attend que les correctifs et la production de référence soient prêts.
- *Pour l'administrateur* : aucune installation ou intervention sur oMLX prévue par ce choix ;
  la plateforme reste en Pause pendant la préparation. Le futur plan précisera les opérations
  sur les PR, les preuves attendues, le retour à la Pause et leurs accords d'exécution.
- *Pour les applications de la chaîne* : seule `demo-app` est concernée ; sa production ne part
  pas sur une dépendance refusée. La preuve de panne et de reprise reste exigée ensuite.
- *Coût et réversibilité* : temps de recherche et durée des pipelines non mesurés ; aucun code
  n'est modifié par cette préparation, réversible en arrêtant le travail avant exécution.

**Option 6.2 — Reporter la preuve et garder le banc en Pause.**
- *Ce qui se passe* : aucun travail supplémentaire ; le lot F et la clôture d'MCA-242 restent en attente.
- *Pour les développeurs* : les deux PR de sécurité restent ouvertes, Express escaladée et Lodash
  en attente ; aucune PR de preuve n'est ajoutée.
- *Pour l'administrateur* : aucune commande à lancer ; le cluster conserve les ressources en place,
  dont la préproduction étrangère éventuelle, sans traitement de correctif en Production.
- *Pour les applications de la chaîne* : `demo-app` reste sans production amorcée ; la reprise
  automatique du contrôleur reste prouvée localement, pas sur cette plateforme.
- *Coût et réversibilité* : aucun passage de pipeline demandé ; on peut reprendre ultérieurement
  après une nouvelle préparation autorisée, en revérifiant le banc et ses dépendances.

**Sans décision** : même état que 6.2, aucune action sur les PR de sécurité, aucun rejeu de la
recette qui vient de rencontrer son critère d'arrêt. **Recommandation : 6.1**, pour rendre possible
la preuve finale sans affaiblir les contrôles ni modifier les correctifs du contrôleur.

**Tâches bloquées** : modification des PR étrangères, PR d'amorçage et de panne, validation réelle,
fusion et clôture. **Tâches qui peuvent avancer** : conservation des résultats et suivi de l'arrêt,
vérifications documentaires et push ; ils sont effectués dans cette session. Le choix 6.1 n'est
ni une autorisation de coder ni une autorisation de fusionner. Aucune réponse présumée.

## 8. Supervision du blocage et préparation du prompt suivant

**Préparation historique, exécutée sur accord explicite le 12/11/2026.** La PR Express 2
a été corrigée puis promue, ainsi que Lodash ; le nouveau blocage de périmètre concerne
la PR supplémentaire de montée vers Express 5, décrite au §9. La question 6 n'est pas reposée.

Cette section prépare la suite demandée : « Termine ce ticket ou donne le prompt que je
transmetterai à un executeur ». Le superviseur fournit le prompt ; il ne modifie ni les
dépendances ni la plateforme et ne déduit aucun accord de fusion de cette demande. La
préparation de l'option 6.1 est faite ci-dessous ; la question 6 n'est pas reposée. L'accord
précis de traitement des PR figure dans le prompt proposé, à transmettre par l'utilisateur.

### 8.1 Faits et sources vérifiés

Lecture de Forgejo pendant cette supervision : PR 2 toujours ouverte et escaladée, auteur
`renovate-bot`, tête `ba1c85402b8d4c81edbde64deb6d7fe5a95ae1e2` ; PR 3 ouverte et `security`,
tête `9dfac1f8bb5d85e731bbbe191f6126a3b1a5e117`. La PR Express contient Express 4.20.0,
body-parser 1.20.3 et **deux** copies de qs : 6.11.0 à la racine et 6.13.0 sous body-parser.
La dépendance de body-parser sur 6.13.0 est exacte : régénérer le verrouillage seul ne la
mettra pas à jour. La protection GitOps lue a les quatre valeurs attendues, dont la seule
autorisation de poussée à `mca-controller` et l'application aux administrateurs.

Sources primaires consultées le 12/11/2026 :
- [Avis de l'auteur de qs](https://github.com/ljharb/qs/security/advisories/GHSA-q8mj-m7cp-5q26) :
  plage affectée 6.11.1 à 6.15.1, premier correctif 6.15.2. **Ce premier correctif ne suffit
  pas à choisir la version aujourd'hui** : l'API OSV signale trois autres avis sur 6.15.2.
- [Manifeste Express 4.22.3](https://raw.githubusercontent.com/expressjs/express/refs/tags/v4.22.3/package.json)
  et [publication officielle](https://github.com/expressjs/express/releases/tag/v4.22.3) :
  qs `~6.16.0`, body-parser `~1.20.5`, path-to-regexp `~0.1.13`, sans migration vers Express 5.
- [Registre npm, body-parser 1.20.9](https://registry.npmjs.org/body-parser/1.20.9) :
  qs `~6.16.0` ; cette version est permise par Express 4.22.3.
- Requête de lecture à [OSV querybatch](https://api.osv.dev/v1/querybatch) pour Express 4.22.3,
  body-parser 1.20.9, qs 6.16.2 et Lodash 4.18.1 : quatre résultats sans avis. Les métadonnées
  npm confirment ces publications. Les requêtes et résultats sont conservés dans le dossier
  durable indiqué au fil. Ce contrôle porte sur quatre couples nom/version : **aucun
  verrouillage complet n'a été généré ou scanné, aucun test applicatif n'a été joué**.

Dans le code attendu `5f9160c`, `candidate_policy` reconnaît un nouveau SHA sur une PR
escaladée et la revalide ; `actor_of` classe la PR selon son auteur Forgejo. Le correctif sur
la branche existante conserve donc le parcours Renovate et sa priorité, sans retirer une
étiquette. `evaluate_osv_progressive` refuse une faille ajoutée ; une PR humaine de preuve
est soumise à la porte absolue. Il faut donc aussi exiger l'absence de faille restante après
Lodash, avant l'amorçage. Le seul retrait de l'avis qui a déclenché l'arrêt ne suffirait pas.

### 8.2 Conception et périmètre du prompt proposé

Dans la même session de recette, ajouter une préparation F0 avant les PR de preuve :
mettre **Express à 4.22.3 dans la PR 2 existante**, régénérer son verrouillage avec npm,
vérifier localement les tests existants, pousser un commit ordinaire, puis laisser le
contrôleur revalider, fusionner et promouvoir Express, puis Lodash. Pas d'`overrides`, pas
de nouvelle dépendance directe, pas de modification de tests ou de politique. Les sources
de démonstration volontairement vulnérables conservées dans le dépôt MCA restent inchangées.

Pour les développeurs, les contrôles et l'ordre des correctifs de sécurité restent ceux de
R1 et R2. Pour l'administrateur, la recette passe temporairement de Pause à Production et
revient à son état initial ; ni installation d'outil ni démarrage d'oMLX. Pour l'application,
les correctifs réellement fusionnés restent déployés ; aucun retour aux versions vulnérables.
Le coût est celui de deux nouveaux passages de CI et de la preuve F ; sa durée réelle reste
à mesurer. Les limites d'attente figurent au §6.3 du plan. Un push sur la PR est conservé à
l'arrêt ; il n'est pas annulé par réécriture d'historique.

Une PR Renovate qui apparaît pendant cette préparation est attendue normalement, pas
fermée ni traitée comme un échec en soi. En revanche, nouvelle escalade, réparation requise,
contrôle en échec ou file qui ne se vide pas arrêtent la session. Une PR étrangère apparue
pendant la panne impose le rétablissement immédiat : elle ne subit pas notre blocage GitOps.
La preuve distincte d'amorçage puis de panne/reprise reste inchangée. Le fichier tiers non
suivi connu est conservé et signalé ; il n'empêche pas à lui seul la recette ni le suivi.

Le nouveau prompt remplace l'ancien lancement F, dont l'interdiction de toucher la PR
Express rendait la reprise impossible. Aucune extension de cette autorisation n'est exécutée
par la présente supervision. La clôture reste subordonnée à la preuve réelle puis à la
fusion du dépôt MCA, toujours sur accord explicite distinct.

## 9. Nouveau blocage après correction d'Express 4 et Lodash

**Arbitrage historique, étudié à la demande de supervision suivante.** Le §10 donne le
diagnostic et la reprise proposée ; la question 7 n'est pas reposée. Aucun traitement de
la PR 5 n'a été lancé par cette supervision.

Cette section consigne l'exécution autorisée du prompt préparé en `5ff061c` et le choix
nécessaire après l'escalade d'une nouvelle PR, sans autoriser son traitement.

**Situation actuelle.** Sur FastBookPro, cluster `mca-cluster`, contrôleur `5f9160c`,
la PR Express 2 a reçu le commit `806ce97a3d98995661e22f6b779aa2a4396dadf1`, limité à
ses deux manifestes. Les dix tests locaux et les dix tests CI passent ; pipeline 7 réussi,
16 failles retirées, aucune ajoutée, cinq restantes de Lodash. Le contrôleur l'a fusionnée
et promue automatiquement. Le `--verify` initial rend 0 (27 réussites), puis celui après
Express rend 0 (28 réussites), préflight oMLX joué. Aucune modification d'oMLX.

La PR Lodash 3 a été actualisée automatiquement à `a74f72dc19483701b19c1496d8642acf087091e0`
avec Express 4.22.3 et Lodash 4.18.1, pipeline 10 réussi, dix tests réussis, intégrité et Sonar
conformes, rapport OSV complet conservé et vérifié par son empreinte : code 0, `results=[]`,
aucune faille restante. Fusion automatique à 22:00:58, promotion `done` à 22:01:39, après
le retour en Pause (promotion déjà engagée). Digest effectivement prêt à une réplique :
`sha256:e01d340c358f722057c4cf245a91fce4f678abf8e6a0c32a8d3effc5d8d5f9cb`.

Une nouvelle PR de `renovate-bot` est apparue pendant F0 : PR 5, montée vers Express 5.3.0,
branche `renovate/express-5.x`, tête `09b94dad5b3b8c62adb553d1c1f1ad1b060b4d20`.
Elle conserve Lodash 4.17.15 ; son pipeline 11 échoue à la porte de sécurité : cinq failles
restantes, aucune ajoutée et **aucune retirée**. Escalade à 22:00:47, détectée au relevé de
22:01:01 ; Pause rétablie à 22:01:02, nettoyage terminé à 22:01:04. Le contrat progressif
n'autorise pas le passage d'une PR qui ne retire aucune faille. Ce constat ne prouve pas
qu'Express 5 soit vulnérable et ne constitue pas une décision d'accepter cette version majeure.
La cause précise et la voie de remise à jour de cette nouvelle PR n'ont pas été étudiées ici.

F0 n'a pas atteint sa porte de sortie : file non vide et nouvelle escalade. Aucun `--verify`
final F0 après ce blocage ; aucune PR d'amorçage ou de panne, aucun PATCH de protection,
aucun compteur de reprise réel, aucune preuve F. La protection est identique avant/après,
la Pause est laissée avec son nouvel horodatage réel, la production corrigée est conservée.
Les preuves sont dans `.local/state/mca242-proof.ypgFl1/` du dossier ouvert ; le fil décrit
également la correction du pilote local après sa première lecture d'archive au mauvais
propriétaire, et le refus initial des tests HTTP par le bac à sable. Aucun code du contrôleur,
contrat, test, contrôle de sécurité ou source embarquée de la démo n'a changé.

**Question 7 : faut-il rechercher une reprise compatible avec la nouvelle PR de montée
vers Express 5, ou reporter la preuve réelle ?** Ce choix concerne un nouveau périmètre :
le prompt exécuté n'autorise à modifier que la PR Express 2 et impose l'arrêt sur toute
nouvelle escalade. Il n'autorise ni à corriger la PR 5, ni à la fermer, ni à supprimer sa
branche ou son étiquette, ni à changer Renovate. L'accord antérieur sur la question 6
concerne le blocage précédent et reste acquis ; il n'est pas redemandé.

**Option 7.1 — Rechercher la remise à jour de cette PR et les conditions d'une reprise
sans exception de sécurité (recommandée).**
- *Ce qui se passe* : étudier en lecture seule la nouvelle PR, sa base, l'ordre des contrôles
  et le fonctionnement de la remise à jour ; rendre les faits et les options avant toute
  nouvelle conception, planification ou exécution. Aucune modification de PR ou de politique
  n'est autorisée par le choix de cette recherche.
- *Pour les développeurs* : la PR de montée majeure reste ouverte et escaladée pendant
  l'étude ; aucune nouvelle PR de preuve, aucun contrôle retiré. Le diagnostic distinguera
  un correctif ciblé sur la démo d'un éventuel défaut du contrôleur, sans présumer du résultat.
- *Pour l'administrateur* : le banc reste en Pause, sans installation ni commande manuelle
  demandée ; la recherche emploie les preuves existantes et des lectures bornées. Toute
  opération de reprise ferait l'objet d'un plan distinct et de son accord d'exécution.
- *Pour les applications de la chaîne* : `demo-app` conserve Express 4.22.3 et Lodash 4.18.1
  en production, sans faille connue au scan conservé. Express 5 n'est pas mis en production
  par cette recherche ; les autres projets ne changent pas.
- *Coût et réversibilité* : temps de diagnostic non estimé avant l'étude, aucun pipeline
  relancé ni nouvelle installation ; la recherche peut être arrêtée sans changement du banc.

**Option 7.2 — Reporter la preuve et conserver le banc en Pause.**
- *Ce qui se passe* : aucun travail supplémentaire ; F0 et la preuve F restent non validés.
- *Pour les développeurs* : la PR 5 reste ouverte et escaladée ; les deux correctifs déjà
  fusionnés restent acquis. Aucune PR de preuve ne sera créée.
- *Pour l'administrateur* : aucune commande à lancer ni nouveau passage de CI demandé ;
  les ressources existantes restent allumées en Pause. Reprendre plus tard demandera de
  revérifier le banc et de préparer un nouveau périmètre.
- *Pour les applications de la chaîne* : la démo garde sa production corrigée ; l'injection
  de panne et la reprise automatique du contrôleur restent non prouvées sur ce banc.
- *Coût et réversibilité* : aucun effort nouveau, ressources actuelles conservées ; reprise
  ultérieure possible après préparation et accord, sans retour aux dépendances vulnérables.

**Sans décision** : même état que 7.2, aucune action sur la PR 5 et aucun rejeu du prompt
arrêté. **Recommandation : 7.1**, pour déterminer une reprise respectant les contrôles sans
improviser une migration majeure, une correction du contrôleur ou une fermeture de PR.

**Tâches bloquées** : traitement de la PR 5, porte finale F0, amorçage et panne/reprise F,
validation réelle et clôture. La fusion de MCA reste un accord distinct, jamais déduit de
cette recherche. **Tâches qui peuvent avancer** : conservation des preuves, vérification de
la remise en état et suivi documentaire poussé ; elles sont effectuées dans cette session.

*Détails techniques pour l'agent* : états et historique dans `state-at-stop.json`, PR et
commentaires dans `pr-5-at-stop.json` et `pr-5-comments-at-stop.json`, rapport du pipeline 11
sous `pr-5-evidence/`, preuves du candidat réellement promu sous `f0-lodash-evidence/` dans
le dossier durable cité au fil. Ne pas prendre le pipeline 2 de Lodash pour celui validé ici.

## 10. Supervision de la PR 5 : une reprise automatique à laisser se produire

Cette section répond à la demande : « Termine ce ticket si c'est trop complexe pour un
executeur moins intelligent que toi. donne un prompt pour un nouvel executeur sinon si
c'est trivial. » L'analyse a été faite seul, au premier plan ; la reprise est assez bornée
pour être confiée par prompt, sans nouveau correctif de code identifié.

### 10.1 Faits revérifiés

Sur FastBookPro, cluster `mca-cluster`, le 12/11/2026 vers 22:18, la démo est toujours
prête à une réplique au digest de Lodash corrigé, le banc en Pause. Les deux empreintes du
contrôleur sont celles de `5f9160c`, image `src-7742c732f6b72f1b`. Deux nœuds Ready,
huit applications Synced/Healthy, aucun pod anormal, Forgejo HTTP 200, 210 Gi libres,
peer géré absent et aucun blocker. Aucun `--verify` ni pipeline relancé par la supervision.

Les GET publics de Forgejo montrent une seule PR ouverte, la PR 5 au même SHA `09b94dad…`.
Elle porte exactement un commit de `Renovate Bot`, sans commit humain ni réparation,
et les étiquettes `renovate` et `mca-escalated`, sans `stop-updating`. Son `merge_base`
est encore `806ce97…` (correctif Express), alors que `main` est `a74f72d…`, avec Express
4.22.3 et Lodash 4.18.1. Il ne faut pas confondre le champ `base.sha`, qui suit le `main`
actuel, avec l'ancêtre réellement commun indiqué par `merge_base`.

Chronologie recoupée entre la tâche conservée et les métadonnées du Job actuel :

- 22:00:27 : création de la PR 5 sur la base Express, Lodash encore vulnérable ;
- 22:00:30 : fin du passage `renovate-29908620` ;
- 22:00:47 : escalade du pipeline 11, aucune faille retirée ;
- 22:00:58 : fusion du correctif Lodash ;
- 22:01:02 : Pause rétablie ;
- 22:18 : CronJob toujours suspendu, dernier passage planifié à 22:00, aucun passage actif.

Le robot avait fini avant que le correctif Lodash existe sur `main`, puis la Pause a empêché
le passage suivant. Cela explique que sa branche soit encore ancienne. La configuration
**servie**, lue sur `renovate-config`, est `rebaseWhen=behind-base-branch`, avec
`stopUpdatingLabel=stop-updating`, les deux automerge à false et la démo dans les dépôts suivis.
La description de la PR annonce aussi sa remise à jour lorsqu'elle est en retard.

### 10.2 Mécanisme et limites

La [documentation officielle de Renovate](https://docs.renovatebot.com/configuration-options/#rebasewhen)
décrit la remise à jour des branches en retard avec ce réglage ; son
[étiquette d'arrêt](https://docs.renovatebot.com/configuration-options/#stopupdatinglabel)
est distincte de l'étiquette d'escalade de MCA. Dans `bin/platform_mca.sh`, `commande_production`
réveille le CronJob et lance immédiatement un passage si aucun n'est actif. Dans le code
`5f9160c`, `candidate_policy` reconnaît un nouveau SHA sur une PR escaladée, remet ses
compteurs à zéro et la revalide, en gardant provisoirement l'état affiché (MCA-332).

**Conclusion déduite de ces faits, encore à prouver en exécution :** le prochain passage
Renovate doit reconstruire la PR 5 sur `main` corrigé ; le nouveau pipeline doit alors juger
Express 5.3.0 avec Lodash 4.18.1. Aucun besoin établi de modifier le contrôleur, la PR ou
les étiquettes à la main. Le précédent arrêt respectait son prompt : il ne démontrait pas
que cette remise à jour automatique était impossible. Attendre en Pause ne la déclenche pas.

Cette analyse ne prouve ni la compatibilité Express 5, ni son verrouillage sans faille,
ni la réussite future de Renovate. Ces trois résultats appartiennent à la recette, avec
de nouvelles preuves attachées au nouveau SHA ; le pipeline 11 ne peut pas les fournir.

### 10.3 Suite proposée et portée

`plan.md` §6.4 et le nouveau prompt de `supervision.md` remplacent la préparation F0 déjà
exécutée : remise à jour normale de la même PR 5, validation complète, fusion/promotion
automatiques, puis preuve F inchangée. Le lancement proposé autorise explicitement le
traitement normal de cette montée majeure dans la démonstration. L'ancien SHA escaladé
est toléré pendant l'attente bornée de son remplacement ; un nouveau candidat en échec,
une réparation nécessaire ou l'absence de remise à jour en 30 min restent bloquants.

Pour les développeurs, aucun contrôle ni priorité ne change. Pour l'administrateur, la
recette passe temporairement en Production puis revient en Pause, sans installation ;
la seule panne injectée reste celle du plan F. La démo conserve les correctifs acquis et,
si tous les contrôles passent, la montée Express 5 promue. Les délais maximaux sont fixés
au plan, la durée réelle reste à mesurer. Aucune fusion de MCA ni clôture n'est incluse.

La supervision laisse la plateforme en Pause et prépare le prompt demandé ; elle ne
présente pas ce texte de lancement comme un accord déjà donné ni comme une preuve réussie.
Preuves de lecture : `.local/state/mca242-supervision-pr5.l71W2Q/` dans le dossier ouvert.


## 11. Reprise autorisée arrêtée par le contrôle d'approbation

**Historique : accès accepté dans la session suivante ; état courant au §12.**

Cette section décrit le nouveau blocage d'accès rencontré avant F0b et l'autorisation
ponctuelle à clarifier, sans modifier la sécurité du produit ni contourner un refus.

### Situation et preuves

L'utilisateur a explicitement autorisé le prompt de `123de39` et `plan.md` §6.4. Sur
FastBookPro, `mca-cluster`, le code servi reste `5f9160ce8b22179d189e464078f21a5fe4c80e42` :
image et deux empreintes comparées, contrat identique. PR 5, base corrigée, production et
réglages Renovate sont ceux attendus. `--verify` initial rend 0, 29 contrôles réussis et
oMLX joué. Les GET finaux confirment la Pause inchangée, la protection initiale et le digest
Lodash à une réplique prête. Journaux : `.local/state/mca242-proof.BXdYee/`, notamment
`approval-review.log`, `identity-verify.log`, `verify-initial.log` et `final-comparison.log`.

Deux commandes ont été rejetées **avant exécution** : la lecture des tâches par l'API
interne, parce qu'elle utilise `MCA_API_TOKEN` déjà chargé dans le pod ; puis la lecture
sans jeton du fichier d'état, parce que le contrôleur d'approbation ne considère pas
l'absence de secrets dans ce fichier comme démontrée. Ces deux lectures ont été retirées
de la recette finalement exécutée. Aucun refus contourné, aucun jeton lu, affiché ou copié
par ces commandes. Le `--verify` officiel est une vérification indépendante ; son succès
ne fournit pas les relevés détaillés requis pendant la panne.

### Question 8 : autoriser ponctuellement l'authentification interne de lecture ?

L'accord sur le déroulé F est déjà acquis et n'est pas redemandé. Il manque une clarification
expresse sur l'emploi technique du jeton existant par le client interne de lecture, sans
l'afficher ni le copier, car le contrôle automatique l'a assimilé à une lecture de secret
interdite. Cette décision relève de la sécurité de la session. Une réponse de l'utilisateur
ne garantit pas l'acceptation technique : tout nouveau refus reste bloquant, sans contournement.

**8.1 — Recommandation : autorisation ponctuelle de cette seule authentification interne.**
Le client du pod emploierait le jeton existant pour obtenir seulement les données de suivi
requises par la recette, sans le renvoyer à l'agent, le journaliser ni l'enregistrer dans
une URL. Aucune modification du contrôleur, du contrat, de la politique ou des règles
permanentes ; aucune lecture directe du fichier d'état n'est proposée.

- Pour les développeurs : les PR restent soumises aux mêmes contrôles ; la recette pourrait
  mesurer validation, tentatives et reprise sans modifier leurs PR à la main.
- Pour l'administrateur : une clarification de portée, puis réévaluation par le contrôle
  d'approbation. Pas de nouveau jeton ni d'installation ; le risque est l'usage d'un secret
  existant pour cette authentification locale, sans exposition prévue.
- Pour les applications : le parcours Express 5 ne redémarrerait qu'après acceptation
  de cet accès, avec les portes et restaurations du plan déjà autorisé.
- Coût et réversibilité : aucune nouvelle ressource durable ; durée réelle du lot à relever,
  délais inchangés du plan (30 min de mise à jour, 30 min de CI, 20 min après fusion).
  La clarification cesse avec cette session de recette ; aucun changement à annuler dans MCA.

*Détails techniques pour l'agent* : le seul appel concerné est le GET local
`http://127.0.0.1:8000/api/state` depuis le conteneur du contrôleur, selon le relevé de
`plan.md` §6.2 point 9 ; aucune restitution de son en-tête Authorization. Obtenir
l'approbation de cette portée avant de le retenter ; jamais d'accès à `.local/secrets/`,
ni de variante visant à échapper au contrôle automatique.

**8.2 — Conserver l'arrêt en Pause.** Aucun accès supplémentaire n'est tenté.

- Pour les développeurs : la PR 5 reste ouverte à son ancien SHA, sans nouvel échec constaté.
- Pour l'administrateur : rien à lancer ; plateforme allumée en Pause, mêmes ressources
  et protections. La preuve réelle du contrôleur reste indisponible.
- Pour les applications : Express 4.22.3 et Lodash 4.18.1 restent servis au digest acquis ;
  aucune montée Express 5 ni PR de preuve supplémentaire.
- Coût et réversibilité : aucun effort immédiat, consommation inchangée du banc allumé ;
  reprise ultérieure possible après résolution du même refus et nouvelle vérification initiale.

### Sans décision, recommandation et travail restant

Sans décision, l'état 8.2 demeure : Pause, PR 5 intacte, aucune fusion de MCA ni clôture.
L'option 8.1 est recommandée car elle vise exactement le relevé prévu, sans assouplir une
porte de sécurité des applications ni exposer le jeton. Elle n'est pas tenue pour approuvée.
F0b, amorçage et panne/reprise restent bloqués ; vérifications indépendantes, suivi et
push peuvent avancer et ont été menés. Aucune case de preuve réelle n'est cochée.


## 12. F0b et amorçage réussis ; pause demandée avant la fin de la preuve

Après le compte rendu d'accès, l'utilisateur a demandé « termine ce ticket enfin ! ».
L'appel interne de lecture a été soumis à l'approbation automatique avec cette portée,
puis accepté : authentification dans le pod avec le jeton déjà chargé, restitution des
seuls champs opérationnels nécessaires, aucun jeton affiché, copié ou consigné. Aucun
accès direct au fichier d'état ni aux fichiers de secrets. Le blocage du §11 est dépassé
pour cette session, sans modification des règles permanentes.

F0b a réussi à 22:48 : PR 5, SHA `8ede0400d217e5d346c82350a669a8deb1f11b59`, pipeline 15,
Express 5.3.0 et Lodash 4.18.1, dix tests réussis, qualité conforme, rapport OSV complet
sans faille, fusion et promotion automatiques. Amorçage PR 6 réussi à 22:53 :
SHA `7d308865578eda255b642ec8cf86edce009fb048`, pipeline 17, mêmes contrôles réussis.
Les archives de preuves ont leur empreinte vérifiée ; aucun retrait manuel d'escalade.

La PR 7 (`661dc691711a27493fa8f7cd38e7044e3ce9a9f0`, pipeline 20) a atteint la préproduction
prête. À 22:57:20, Forgejo a accepté le PATCH de blocage et normalisé simultanément
`enable_push_whitelist=false`. L'assertion de la recette locale attendait true ; arrêt
immédiat, restauration dès 22:57:21. Aucune observation de deux reprises ni de décalage
signalé : la preuve principale reste manquante. Le contrôleur n'est pas mis en cause par
cet échec d'assertion. Le nettoyage initial rend 1 après fermeture effective de la PR 7 ;
le code HTTP exact de cette fermeture n'a pas été conservé, ne pas en inventer la cause.

Avant une prochaine exécution, adapter le contrôle temporaire aux valeurs réellement
retournées par Forgejo tout en conservant la restauration exacte des quatre champs ;
faire confirmer le nettoyage par GET. Pour un candidat réutilisé, la préproduction prête
doit appartenir au SHA, pipeline et à la révision courants ; un ancien résultat ready ne
suffit pas. Ces adaptations ne sont pas exécutées pendant la pause. La future reprise doit
partir de l'état constaté et du scénario autorisé, pas recréer aveuglément les anciennes PR.

L'utilisateur a ensuite demandé « tu vas devoir faire une pause. enregistre ton travail
avant. ». Pause conservée, quatre protections comparées identiques, PR 7 fermée et non
fusionnée, préproduction retirée automatiquement ; dernier nettoyage de la branche de
recette terminé (DELETE 204 puis GET 404). Trois branches de recette absentes, aucune PR
ouverte, aucun pilote actif, deux nœuds Ready et huit applications Synced/Healthy.
La production reste celle de l'amorçage au digest `sha256:22395b06492b72e2ba45c5512d9bf598693d56d60841c5be94b4606d67cf8f62`.
Preuves : `.local/state/mca242-final.K38n74/`, dont les relevés `pause-*` complètent les
journaux initiaux sans masquer leurs codes d'échec. Aucune fusion de MCA ni clôture.


## 13. Transmission du 13/11 : panne toujours à prouver, candidat de reprise identifié

État historique de la transmission à 00:10 ; la reprise autorisée et son résultat sont au §14.

L'utilisateur a demandé « reprends », puis « Bon on va s'arrêter là, enregistre ton travail
et fais un prompt pour un nouvel agent afin qu'il reprenne ton travail. ». Le dernier ordre
interrompt l'exécution ; le prompt préparé dans `supervision.md` attend sa transmission.
Aucune nouvelle issue, aucun sous-agent ni changement du code MCA.

La PR 7 rouverte au même SHA a passé le pipeline 25 et été promue automatiquement. La fenêtre
entre ready et fusion a échappé à l'observation toutes les cinq secondes ; la seconde PR
prévue pour ce cas, PR 8, a été créée. Son pipeline 27 a passé politique, OSV, dix tests et
Sonar, puis échoué dans build-image sur `read: connection reset by peer` pendant l'extraction
de la base `node:20.12.2-bookworm-slim`. Journal public Woodpecker filtré avant sauvegarde :
`attempt2/build27-filtered.log`, métadonnées `pipeline27-public.json`, archive vérifiée par
SHA-256. Aucune préproduction créée ni protection bloquée pour ce candidat.

Le contrôleur a lancé une réparation ; le pilote a arrêté et fermé PR 8. Le Job a terminé
sans publication, puis le contrôleur a rendu attempts=0 et constaté la PR fermée : obsolete.
Il ne faut ni forcer ces valeurs, ni confondre l'ancien échec avec une nouvelle CI. La reprise
préparée porte seulement sur cette PR et ce même SHA ; aucun correctif de code n'est justifié
par la coupure réseau observée. Une nouvelle erreur du candidat resterait bloquante.

Deux précisions de recette : restaurer une branche par sa référence Git exacte, car l'API
avait ignoré old_ref et repris main ; accepter 200 ou 201 pour PATCH de PR et confirmer par GET.
Préproduction ready : vérifier son pipeline et sa révision, avec une observation resserrée
bornée, plutôt qu'une ancienne valeur persistante. Le pilote réduit ne contient plus aucun
chemin de création de PR : la fenêtre manquée termine le lot. Le contrôle automatique avait
rejeté sa version contenant encore ce chemin ; après suppression et nouvelle soumission,
la version limitée à PR 8 a été acceptée. Aucun appel rejeté n'a été exécuté indirectement.

Le contrôle --verify de cette reprise a rendu 0 (29 contrôles, oMLX compris). Le pilote réduit
est ensuite passé en Production, puis l'utilisateur l'a interrompu avant réouverture de PR 8.
TERM a laissé le nettoyage se terminer : code 0, Pause, protection identique, aucune PR ouverte,
branches de recette absentes. La PR 8 reste closed, obsolete, attempts=0, SHA inchangé. Le Job
historique terminé en erreur reste visible jusqu'à sa rétention normale, sans réparation active.
Production prête au digest de PR 7, `sha256:8bdd10f785b01cefa4c4d63d6f897a9f4bd75b7538cda9722224514deac83651`.
La preuve de deux reprises, les signaux pendant la panne et leur disparition restent absents.
Le nouveau §6.5 du plan borne la reprise transmise ; aucune fusion de MCA ni clôture autorisée.

## 14. Preuve réelle obtenue sur la seule PR 8 le 13/11

L'utilisateur a transmis et autorisé le prompt de reprise et le plan §6.5, à partir de
`main` à `fb37c16`, seul au premier plan. Les prérequis ont été revérifiés sur FastBookPro,
`mca-cluster` : Pause, identités du contrôleur et contrat inchangés, production prête,
PR 8 fermée au SHA attendu, compteur de réparation naturellement nul, aucun Job de réparation
actif ni peer géré. L'amorçage et F0b acquis n'ont pas été rejoués.

La branche de PR 8 a été restaurée par Git depuis `refs/pull/8/head`, au même SHA
`0e6d260f86fab8296d2735fe68f1ab6a311befa9`. Sa réouverture a déclenché normalement le pipeline
31 : toutes les étapes réussies, dix tests sur dix, rapport OSV vide, archive vérifiée par
empreinte. Aucun nouveau commit applicatif, aucune PR supplémentaire ni relance manuelle.

La fenêtre de panne a été saisie après la préproduction courante prête. Blocage GitOps
posé à 07:50:35, relu avec les deux booléens de poussée à false ; PR fusionnée automatiquement.
Les relevés montrent `retry.n=1` à 07:50:58, puis `2` à 07:53:09, `attempts=0` et `halted=false`.
Quarante contrôles de production ont confirmé le digest antérieur et toutes les répliques
prêtes pendant le refus. Commentaire de PR, dette de sécurité et `--verify` ont signalé le
décalage pour PR 8 ; le contrôle pendant la panne rend 0, avec 28 contrôles réussis.

Après restauration exacte des quatre champs à 07:54:10, la promotion automatique est passée
à `done`, tâche `promoted`, retry retiré ; production prête au digest
`sha256:1e614fbb4ccdadef0b8782765e1f3731e6d981d6cefb9b4a6a1f4a882b955259`.
La dette active et l'avertissement de `--verify` ont disparu ; le commentaire de panne reste
dans l'historique de la PR. `--verify` final : 0, 29 contrôles réussis, oMLX joué. Aucun état
du contrôleur forcé, aucune réparation ni escalade du nouveau candidat.

Nettoyage et pilote terminés à 07:56:57, codes 0 : protection identique à l'initiale,
Pause rétablie, branche restaurée supprimée (204 puis 404), trois branches de recette
absentes, aucune PR ouverte ni préproduction restante, huit applications Synced/Healthy.
Preuves nouvelles et contre-vérification dans `.local/state/mca242-pr8.PKm2xY/` ; anciennes
preuves laissées intactes. Le fil donne les identités, chronologie et pièces complètes.

La case de preuve réelle peut être cochée avec le contrôle complet et le test de signature
déjà réussis sur le code inchangé `5f9160c`. Aucun test de code relancé pour ce suivi.
À la fin de ce lot, MCA était revenu sur `main` ; aucune fusion du dépôt MCA ni clôture n'était autorisée par ce lot.
L'accord distinct « 9.1 » et son exécution sont consignés aux §15 et §16.


## 15. Autorisation de fusion et de clôture après preuve complète

**Décision reçue le 13/11/2026 : « 9.1 ».** L'utilisateur autorise la fusion, la clôture et le retrait de la seule
branche d'implémentation. Il ajoute : « Et vérifie bien la documentation que tout soit bien cohérent ».
Le résultat est au §16. L'arbitrage ci-dessous conserve la situation et les options présentées avant sa réponse.

### Question 9 : intégrer les corrections validées dans la version principale et clôturer MCA-242 ?

**Situation lors de l'arbitrage.** Le développement et la validation sont terminés : les huit critères
sont cochés, le contrôle complet et son complément de signature sont verts sur `5f9160c`,
et la preuve réelle du §14 a réussi. Le suivi est poussé sur `main` à `1b7f50e`. Le code
validé reste sur `mca-242-robustesse-controleur` à
`5f9160ce8b22179d189e464078f21a5fe4c80e42` : neuf commits, quatorze fichiers de code,
configuration, tests et référence. Depuis leur ancêtre commun, `main` n'a changé que les
cinq documents d'MCA-242 ; aucun chemin modifié en commun entre les deux côtés. Il n'y a
plus de preuve ou d'implémentation manquante. La plateforme de test porte déjà le contrôleur
validé et reste en Pause, protections restaurées.

**Question et responsable.** Autoriser maintenant la fusion de cette branche dans `main`,
sa poussée, la clôture d'MCA-242 puis la suppression de cette seule branche locale et sur
`banc-local` ? L'utilisateur a explicitement prescrit « aucune fusion du dépôt MCA » dans
l'ordre de recette. `AGENTS.md` §1 exige son accord pour toute fusion ; `plan.md` §7 place
la clôture après cette fusion. Sa demande « et ?? Donc ça y est le ticket est terminé ?
Sinon donne le prompt pour l'agent suivant ou demande-moi un arbitrage » autorise la présente
question, pas la fusion. Il s'agit de l'intégration du code déjà validé, sans nouvel agent
ni nouvelle recette.

| Option | Ce qui se passe | Développeurs | Administrateur | Applications dans la chaîne | Coût et réversibilité |
|---|---|---|---|---|---|
| **9.1 — Autoriser la fusion et la clôture (recommandée)** | Les neuf commits validés entrent dans la version principale ; le suivi est conservé, MCA-242 est archivé comme terminé et sa branche de travail est supprimée après contrôle de son intégration. | Les prochains travaux partis de la version principale incluent les corrections ; aucune nouvelle PR de démonstration à créer. | Aucun redéploiement ni changement de Pause : le banc porte déjà ce code. La version principale rejoint la version validée. | Aucun changement immédiat des images servies ; les installations futures issues de la version principale incluent le traitement corrigé des échecs et reprises. | Quelques opérations Git et de suivi, sans calcul applicatif ni installation. L'historique de fusion reste conservé ; une annulation nécessiterait un nouveau commit autorisé, sans réécriture. La branche reste recréable depuis son SHA conservé. |
| **9.2 — Reporter la fusion** | La branche reste séparée et le ticket reste ouvert malgré sa validation complète. | Les travaux issus de la version principale ne contiennent toujours pas ces corrections. | Le banc reste en Pause avec le contrôleur validé ; sa version diffère toujours de celle de la version principale. Les travaux dépendant de l'intégration attendent. | Aucun changement de la démonstration ; une nouvelle installation issue de la version principale ne bénéficie pas encore des corrections. | Aucun travail immédiat ; la fusion demandera le même accord ultérieurement et une vérification de l'évolution des branches. Décision réversible par l'acceptation de 9.1. |

**Sans décision.** Aucun geste supplémentaire : pas de fusion, de suppression de branche ni
de déplacement du ticket. Les preuves sont conservées, le banc reste en Pause ; le code
validé reste séparé de la version principale.

**Recommandation.** Option 9.1 : toutes les preuves demandées sont acquises et le code
contrôlé est déjà celui du banc. L'intégration et la clôture sont les seuls gestes restants.

**Travail bloqué et travail possible.** Fusion, clôture et retrait de branche attendent
l'accord ; l'arbitrage et son constat peuvent être documentés et poussés. Aucun nouvel agent
ou correctif à préparer. L'intégration permettra ensuite aux travaux dépendant de la version
principale, notamment MCA-350, de reprendre avec le contrôleur validé.

**Détails techniques pour l'agent, uniquement après 9.1.** Dans le dossier MCA ouvert, seul :
actualiser `banc-local`, vérifier les têtes et conserver le suivi actuel de `main` ; fusionner
`mca-242-robustesse-controleur` sans réécrire l'historique, puis pousser aussitôt. Vérifier
que le contenu de code/configuration/référence résultant est celui de `5f9160c`, dont les
contrôles sont déjà acquis ; toute évolution inattendue demande une vérification adaptée.
Citer l'accord et la fusion au fil, retirer `in progress`, actualiser la clôture dans le
suivi, contrôler les règles et pousser. Déplacer ensuite le dossier de l'issue dans `past/`
par un commit de déplacement seul, poussé ; vérifier l'intégration, supprimer seulement la
branche d'implémentation locale et sur `banc-local`. Laisser le fichier tiers intact, garder
la plateforme en Pause et ne pas rejouer la PR 8 ni la preuve de panne. Aucun test de code
pour le seul suivi, aucun `--force`, aucune installation ni autre fusion.

## 16. Intégration et revue documentaire après l'accord 9.1

Travail effectué seul dans le dossier MCA ouvert. Huit documents ordinaires corrigés et poussés
sur la branche d'implémentation dans `d3760e4853cbcd1ed62844f1794f652f161e9123`, puis fusion sans
conflit ni réécriture dans `main` à `7ac0e0124f06be305ae9f6465bc0b550e3edfa87`, poussée sur
`banc-local`. Les cinq documents du suivi de `main` ont été préservés intégralement à la fusion.
Code, configuration, tests et quatre documents lus par le code identiques à la version validée
`5f9160c` ; le contrôle complet et la preuve réelle restent applicables. Aucun nouveau test de code.

Revue de cohérence confrontée à `candidate_policy`, `reconcile_merges`, `resume_stuck`, au retour
arrière et aux messages de vérification, ainsi qu'aux tests existants :

| Document corrigé | Précision apportée |
|---|---|
| `docs/manuals/administrator/daily-operations.md` | Réconciliation, délais persistants et retour arrière retenté même en Pause ou projet arrêté. |
| `docs/manuals/administrator/halted-projects.md` | Distinguer écriture GitOps impossible et échec du démarrage en production ; seul le second arrête le projet. |
| `docs/manuals/administrator/business-rules.md` | Le scan lit `main`, qui peut différer de la production pendant une promotion en attente ou après retour arrière. |
| `docs/manuals/administrator/verification.md` | Trois causes du décalage ; avertissement et code 0 ne prouvent pas le déploiement du correctif. |
| `docs/manuals/developer/escalation.md` | Un nouveau commit de Renovate est revérifié automatiquement ; retrait de l'étiquette à la validation. |
| `docs/manuals/developer/quick-start.md` | Reprise d'une PR escaladée avec nouveau commit ou, au même commit, retrait de l'étiquette et relance. |
| `docs/testing/strategy.md` | Couverture des tests de robustesse et distinction avec la preuve réelle de panne GitOps. |
| `docs/vision.md` | Distinguer la reprise d'une écriture GitOps du retour arrière après échec du démarrage. |

Relus également : README, exigences produit pertinentes, architecture du contrôleur et vue d'ensemble,
inventaire, cycle de PR, mises à jour Renovate, réparation IA, commandes et plans de recette. Les références
déjà modifiées par les lots A à E restent cohérentes ; aucune option, API ou entrée d'inventaire ajoutée.

Contrôle d'ascendance réussi avant retrait de la seule branche `mca-242-robustesse-controleur` locale
et sur `banc-local` ; absence vérifiée par `show-ref` et `ls-remote`. Ce retrait suit la fusion et sa
poussée ; il précède l'archivage pour en consigner le résultat réel. Huit critères cochés, `in progress`
retiré, aucune preuve restante. Le suivi est poussé avant le commit distinct d'archivage dans `past/`.

Pièces : `.local/state/mca242-closure.tXrzJk/`. Contrôle documentaire de l'arbre combiné : 0 et CONFORMES.
Dans le dossier ouvert, les deux écarts préexistants du fichier tiers restent signalés ; ce fichier est
intact et hors lot. Aucun changement de plateforme depuis la preuve : Pause et protections restaurées
conservées, aucune PR supplémentaire, aucun sous-agent ni autre fusion.
