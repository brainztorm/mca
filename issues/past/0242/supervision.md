# Supervision d'MCA-242 — confier chaque lot, puis vérifier le travail rendu

Ce document découpe `plan.md` d'MCA-242 en six lots (A à F) qu'un agent d'exécution fait sans se poser de question, avec le prompt de
chaque lot et les contrôles que rejoue le superviseur. Le plan dit quoi faire ; ce document dit qui le fait, dans quel ordre, et comment
on sait qu'un lot est bien fait.

**État courant — preuve réelle du lot F réussie le 13/11/2026.**
La reprise autorisée du §6.5 a réouvert seulement PR 8 au même SHA ; pipeline 31 réussi,
dix tests, OSV sans faille. Après préproduction courante prête, la panne GitOps a produit
les relevés `retry.n=1` puis `2`, sans réparation, escalade ni arrêt du projet. Production
restée prête au digest initial ; commentaire, dette de sécurité et `--verify` ont signalé
le décalage. Après restauration des protections : reprise automatique, `promoted`,
`promotion=done`, retry retiré, digest exact du candidat prêt en production. Les signaux
actifs de dette et de `--verify` ont disparu ; le commentaire reste dans l'historique.
`--verify` initial et final : 0, 29 contrôles ; pendant le refus : 0, 28 contrôles ; oMLX joué.
Nettoyage et pilote : 0 ; Pause et protections restaurées, trois branches de recette
absentes, aucune PR ouverte ni préproduction restante. Preuves et contre-vérification :
`.local/state/mca242-pr8.PKm2xY/` ; identités et chronologie détaillées au fil et dans
`design.md` §14. F0b et amorçage acquis conservés, aucune PR supplémentaire ni nouveau
commit applicatif. Code `5f9160c` inchangé ; contrôle complet antérieur conservé.
La case de preuve réelle est cochée. **Clôture validée après l'accord « 9.1 » : fusion
`7ac0e01` poussée, documentation revue et branche intégrée retirée.** MCA est sur `main` ;
fichier tiers intact. Aucun changement de plateforme lors de cette clôture.
Le prompt « Reprendre après la transmission du 13/11 » et le §6.5 sont désormais historiques :
PR 8 est fusionnée et promue, ne pas rejouer cette recette.

### Reprendre après la transmission du 13/11

Prompt préparé pendant la transmission, puis explicitement autorisé et exécuté le 13/11.
La preuve est réussie, `design.md` §14 et fil. Texte conservé comme historique : PR 8 est
fusionnée et promue ; ne pas relancer ce prompt. La fusion distincte du dépôt MCA a ensuite
été autorisée par « 9.1 » et réalisée à `7ac0e01` ; voir §5 et `design.md` §16.

```text
Reprends MCA-242 seul, sans sous-agent, dans /Users/fire/code/projects/arm/mca.
Lis AGENTS.md et PROJECT_RULES.md, puis sur main : issues/present/0242/issue.md,
comments.md (dernières entrées), design.md §13, plan.md §6.5 et ce prompt.

J'autorise la reprise limitée décrite au §6.5 : rétablir la branche de la PR de test 8
au même SHA, rouvrir cette seule PR, laisser sa CI normale finir, puis jouer la panne
GitOps temporaire et sa reprise automatique, avec toutes les restaurations prévues.
Aucune PR supplémentaire, aucun nouveau commit applicatif, aucun changement du produit
ou de ses contrôles. Aucun sous-agent, aucune fusion du dépôt MCA ni clôture anticipée.

Les preuves de transmission sont autorisées en lecture dans
.local/state/mca242-resume.o4XOME/ et .local/state/mca242-final.K38n74/.
Crée ton propre dossier durable ; ne réécris pas les anciennes preuves. Lis la note
preflight-path-note.txt : certains relevés initiaux de l'ancien dossier ont été remplacés
par erreur lors de la première collecte de reprise ; les journaux des étapes restent distincts.
Le pilote attempt3/ a été réduit et approuvé mais interrompu sur ordre utilisateur avant
réouverture ; relis-le et adapte les chemins, ne le rejoue pas aveuglément.

Acquis : code 5f9160ce8b22179d189e464078f21a5fe4c80e42 sur mca-242-robustesse-controleur,
image src-7742c732f6b72f1b ; contrôle complet et signature complémentaire verts.
F0b et amorçage réussis. PR7 promue normalement par pipeline25, fenêtre de panne manquée.
Production prête : sha256:8bdd10f785b01cefa4c4d63d6f897a9f4bd75b7538cda9722224514deac83651.
PR8 fermée, SHA 0e6d260f86fab8296d2735fe68f1ab6a311befa9, pipeline27 en échec sur
connection reset by peer pendant le téléchargement de la base Node ; dix tests, OSV et
Sonar réussis. Réparation terminée sans publication ; tâche obsolete, attempts=0 naturel.
Pause, protections initiales rétablies, aucune PR ouverte, trois branches de recette absentes.
Derniers relevés : attempt3/handoff-*.json ; arrêt volontaire 143, nettoyage 0.

Vérifie les identités et la santé avant action, garde les consignes de main avant la bascule
sur la branche de code. L'authentification interne de lecture déjà prévue peut utiliser
le jeton chargé dans le pod sans l'afficher, le copier ou le consigner ; ne lis aucun fichier
de secret ou fichier d'état direct. Aucun refus automatique ne doit être contourné.
Restaure la branche depuis refs/pull/8/head par Git : le champ API old_ref a été ignoré.
Les PATCH de fermeture/réouverture peuvent rendre 201 ; confirme toujours leur effet par GET.
Juge le nouveau pipeline, pas l'ancien échec. N'accepte ready que pour le SHA, pipeline,
révision et digest courants. Après blocage, Forgejo met aussi enable_push_whitelist à false :
vérifie ces valeurs temporaires, puis restaure exactement les quatre champs initiaux.
Exige deux essais observés, les trois signaux de décalage, la production conservée pendant
la panne, puis la promotion automatique exacte et les signaux disparus, sans réparation.
Si la fenêtre est manquée ou un nouvel échec apparaît, nettoie et arrête ; ne crée aucune PR.

Termine par le nettoyage et la Pause, puis suivi sur main, contrôle documentaire, commit
et push. Laisse intact le fichier tiers non suivi skills/system/run-workflow/SKILL.md.
Pas de tests de code pour les documents ; ne répète pas le contrôle complet si son code
n'a pas changé. Ne déclare pas le ticket terminé sans la preuve réelle manquante.
```

**Historique : pause demandée par l'utilisateur le 12/11/2026 à 23 h : travail enregistré, aucune reprise à lancer.**
F0b a réussi : PR 5 remise à jour par Renovate, Express 5.3.0 avec Lodash 4.18.1,
pipeline 15, dix tests réussis, OSV complet sans faille, fusion et promotion automatiques.
L'amorçage PR 6 a également réussi (pipeline 17, dix tests, OSV sans faille, production prête).
Les trois `--verify` (initial, F0b, amorçage) rendent 0. Le contrôle complet du SHA `5f9160c`
rend 0 : 1502 tests (une signature sautée sur l'hôte), 316 autres tests ; signature rejouée
avec succès dans le conteneur existant. Aucun code MCA modifié, aucune fusion de MCA.

**La preuve de panne reste ouverte.** La PR 7 a atteint la préproduction prête. Le PATCH
`enable_push=false` a aussi fait passer `enable_push_whitelist` à false dans Forgejo ;
l'assertion locale exigeait à tort que ce dernier champ reste true. Le pilote s'est arrêté
et a immédiatement restauré les quatre champs. Aucun retry 1 puis 2 ni reprise de promotion
n'a été prouvé. Ce résultat ne démontre pas un défaut du contrôleur. PR 7 fermée sans fusion,
préproduction retirée automatiquement ; branches `mca242-bootstrap`, `mca242-preuve` et
`mca242-preuve-2` absentes (GET 404), aucune PR ouverte, aucun pilote encore actif.
Pause confirmée, protection identique à l'initiale, huit applications Synced/Healthy.
Production prête : `sha256:22395b06492b72e2ba45c5512d9bf598693d56d60841c5be94b4606d67cf8f62`.

Reprise : relire le fil et `design.md` §12, vérifier les identités actuelles et adapter la
recette locale avant son prochain lancement autorisé. Ne pas rejouer les anciennes
identités de F0b ni les scripts actuels tels quels. Preuves durables de cette session :
`.local/state/mca242-final.K38n74/`. L'issue reste ouverte ; aucune clôture anticipée.

**Historique : « Lot F — reprise automatique après Lodash », autorisé puis arrêté
avant F0b le 12/11/2026 vers 22:33.** Le prompt de `123de39` a été exécuté seul au premier
plan. Les prérequis matériels et les identités sont conformes, `--verify` initial rend 0
(29 contrôles, oMLX joué). Le contrôle automatique d'approbation a refusé la lecture d'état
prévue via le jeton interne, puis la lecture de remplacement du fichier d'état sans jeton.
Aucune de ces deux commandes n'a été exécutée. Ce refus empêche les relevés obligatoires
de validation et de reprise : arrêt avant Production, aucun nouveau candidat évalué,
aucune PR MCA-242, aucun PATCH de protection. L'ancien pipeline 11 n'est pas le motif.
Pause et production Lodash conservées, protection comparée, MCA revenu sur `main`.
F0b et F restent ouverts ; `design.md` §11 et le fil donnent le nouveau blocage d'accès.
Le prompt ci-dessous conserve le plan autorisé ; il n'est pas un nouvel ordre de reprise
après le refus. Aucune fusion de MCA ni clôture. Preuves : `.local/state/mca242-proof.BXdYee/`.

**Historique : exécution du prompt `5ff061c`, le 12/11/2026 à 22 h, arrêt en F0.**
L'utilisateur a autorisé le lot complet, seul au premier plan. Express 4.22.3 et Lodash
4.18.1 sont corrigés, fusionnés et promus automatiquement ; le dernier candidat promu a
un rapport OSV sans faille. Une PR Renovate supplémentaire de montée vers Express 5
(PR 5) a toutefois été escaladée : arrêt prévu, retour en Pause, aucune protection changée,
aucune PR MCA-242 créée. F0 et la preuve F ne sont pas validés. Le fil donne les SHA,
pipelines, digests et preuves durables ; `design.md` §9 décrit l'arrêt, §10 sa supervision.
Le prompt « sécurité puis preuve » ci-dessous est l'historique de cette exécution ;
le remplacer par le lancement courant ci-dessus, sans rejouer les correctifs PR 2 et 3.
Aucune fusion de MCA, aucune clôture d'issue.

**Préparation historique : les cinq corrections D + E sont poussées sur `5f9160c` ; les résultats de leur supervision sont dans le fil.**
La validation locale est acquise. La reprise 5.3 a été autorisée par « Utilise le prompt et termine ce ticket »
et exécutée le 12/11/2026 vers 21 h, seule au premier plan. Arrêt au point 5 : le passage en Production
a créé deux PR de sécurité Renovate étrangères à la preuve. La PR Express est escaladée pour une
vulnérabilité indirecte ; la PR Lodash attend ce correctif. Pause rétablie, aucune PR MCA-242 créée,
aucune protection modifiée. La preuve reste ouverte ; `design.md` §7 décrit le prérequis à traiter.
**Prompt transmis puis exécuté : « Lot F — sécurité puis preuve » ci-dessous**, préparé à la
demande « Termine ce ticket ou donne le prompt que je transmetterai à un executeur ». Il ajoute
la préparation F0 de `plan.md` §6.3 : corriger la seule PR Express, laisser passer Lodash, puis
jouer la preuve. Le lancement F précédent est historique ; ne pas le rejouer seul. La présente
supervision n'a exécuté aucune mutation. Les preuves et limites sont dans le fil.
Les prompts A à E décrivent leur préparation historique : ne pas les rejouer. La préparation d'un prompt ne lance ni le lot,
ni une orchestration, ni une fusion. L'utilisateur donne son accord propre au lot en transmettant son prompt d'exécution.

## 1. Avant de commencer

### 1.1 Ce qu'il faut pour superviser
- **L'accord explicite de l'utilisateur pour orchestrer**, dans le message qui lance le superviseur (`AGENTS.md`, règle n° 2). Sans lui,
  le superviseur ne confie rien ; l'utilisateur peut aussi coller lui-même chaque prompt dans une session qu'il ouvre.
- Les outils `Agent` et `Workflow` demandent l'accord de l'utilisateur à l'écran (`.claude/settings.json`) : le prévenir avant chaque
  lancement.
- **L'accord propre à chaque lot** est écrit dans son prompt ; l'utilisateur le donne en approuvant le lancement. Le superviseur ne
  l'élargit jamais.

### 1.2 Message de lancement du superviseur (à donner par l'utilisateur)

```text
Tu es le superviseur d'MCA-242 (robustesse du contrôleur). J'autorise l'orchestration pour cette tâche : tu confies les lots A à E décrits dans issues/present/0242/supervision.md, un par un, à des agents d'exécution, et tu vérifies chacun avant le suivant. Le lot F (preuve réelle sur la plateforme de test) se joue dans une session que j'ouvre moi-même ; tu le vérifies ensuite. Lis d'abord AGENTS.md, PROJECT_RULES.md §4, puis supervision.md et plan.md en entier. Tu ne codes rien, tu ne corriges rien, tu ne fusionnes rien ; à chaque écart, tu t'arrêtes et tu me poses la question.
```

### 1.3 Ce que le superviseur fait et ne fait pas
- **Fait** : vérifier les prérequis d'un lot ; le confier (§2) ; rejouer sa vérification (§4) ; jouer le contrôle complet à la fin des
  lots A et C et à la validation (après le lot E) ; écrire une entrée de supervision dans le fil (§3) ; rendre compte ; à la fin, les
  gestes de clôture (§5).
- **Ne fait pas** : écrire du code, corriger un test, fusionner, toucher au cluster autrement qu'en lecture, lire un secret, travailler
  dans `/tmp/mca-242` ou dans `mca` pendant qu'un agent y travaille (MCA-324).
- **Ne croit pas un compte rendu** : chaque affirmation se vérifie par une commande du §4.

### 1.4 Le dossier du superviseur
Pour une nouvelle session, ne pas réutiliser ni effacer un dossier d'agent existant. Le dossier ouvert par l'utilisateur pour la
supervision peut servir ; sinon créer un clone neuf dans un répertoire temporaire unique. Les recettes suivantes sont historiques
pour les lots A à C ; la reprise D + E utilise uniquement les recettes de sa section active et du plan §0.3.
```bash
MCA242_SUP=$(mktemp -d /tmp/mca242-supervision.XXXXXX)
git clone -q http://forgejo.local/ci-admin/mca.git "$MCA242_SUP"
```
Dans ce clone neuf seulement, remplacer les chemins historiques ci-dessous par `$MCA242_SUP` ; ne pas ajouter de lien sortant.
Avant chaque vérification : `git fetch -q origin && git switch -q mca-242-robustesse-controleur && git pull -q --ff-only`
(au lot A, la branche vient d'être créée : `git switch -q -c mca-242-robustesse-controleur --track origin/mca-242-robustesse-controleur`).

Contrôle complet (fin des lots A et C, validation après le lot E), dans ce clone, un seul à la fois sur le Mac :
```bash
cd /tmp/mca242-supervision && L=$(mktemp /tmp/check.XXXXXX); bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran |SAUT" "$L"
```
Attendu : `EXIT=0`, « TOUS LES CONTRÔLES SONT VERTS », les lignes `Ran N tests` suivies de `OK`, aucune ligne « SAUTÉS ».

Preuve « échoue sans la correction » (recette commune, `plan.md` §0.3), avec `<Classe>` du lot :
```bash
MCA242_BEFORE=$(mktemp -d /tmp/mca242-before.XXXXXX)
git -C "$MCA242_SUP" archive --output="$MCA242_BEFORE/source.tar" origin/main
tar -xf "$MCA242_BEFORE/source.tar" -C "$MCA242_BEFORE"
cp "$MCA242_SUP/code/tests/test_mca_controller.py" "$MCA242_BEFORE/code/tests/"
```
Puis lancer la cible de tests du lot dans cette copie, avec journal complet et code de sortie comme au plan §0.3.

## 2. Comment confier un lot

| Lot | Objet (`plan.md`) | Gestes de l'utilisateur | Durée indicative | Façon de confier |
|---|---|---|---|---|
| A | §1 : défaut principal, décision 1.1 | aucun | 2 à 3 h | sous-agent ou session |
| B | §2 : `--verify` distingue les trois causes | aucun | 30 à 45 min | sous-agent ou session |
| C | §3 : PR corrigée à la main après escalade, décision 2.1 | aucun | 1 h 30 à 2 h | sous-agent ou session |
| D | §4 : MCA-243 et MCA-244 (reprise : « Session de reprise D + E ») | aucun | 1 h à 1 h 30 | sous-agent ou session |
| E | §5 : MCA-254, MCA-255, MCA-274 | aucun | 1 h | sous-agent ou session |
| F | §6.4 puis §6.2 : remise à jour automatique de PR 5, amorçage, panne et reprise | mot de passe du Mac si la plateforme doit être rallumée ; accords à l'écran | mise à jour puis deux PR de preuve ; durée réelle à relever | **session ouverte par l'utilisateur** dans `mca` |

- Un lot à la fois, dans l'ordre A, B, C, D, E, F. Jamais deux agents dans le même dossier.
- **Sessions regroupées** (demande de l'utilisateur, 12/11/2026) : B et C se font dans une même session, puis D et E dans une autre,
  l'un après l'autre (jamais en parallèle : même branche, mêmes fichiers). Prompt de la session B + C : §4, après le lot C ; prompt
  de la session D + E : §4, après le lot E. La vérification reste lot par lot.
- Le prompt se donne tel quel. S'il faut le corriger (fait nouveau), le superviseur le dit à l'utilisateur et attend son accord.
- Un lot qui échoue à la vérification : arrêt, constat au fil (§3), question à l'utilisateur au format de la skill `user-arbitration`.
- **Lot F et MCA-350** : le lot F utilise le dossier `mca`, la plateforme `mca-cluster` et son cache d'images, comme MCA-350. Il ne
  démarre pas pendant un lot d'MCA-350 ; ensuite, le lot 9 d'MCA-350 attend la fusion d'MCA-242 (`plan.md` §0.5).
  Cette condition d'intégration est satisfaite depuis `7ac0e01` ; aucun travail d'MCA-350 joué ici.

## 3. Entrée de supervision dans le fil, après chaque lot vérifié
Dans un clone de `main` à soi (`git clone -q -b main http://forgejo.local/ci-admin/mca.git /tmp/mca242-sup-fil`, puis `git pull --ff-only`
avant chaque entrée), à la fin de `issues/present/0242/comments.md` :
- titre `## <date '+%Y-%m-%d %H:%M'> — Claude (Opus 5.5, supervision)` ; un paragraphe par ligne ; chaque contrôle du §4 : commande →
  résultat ; « vérifié » ou l'écart ;
- `python3 code/mca/tools/check_project_rules.py | grep -q CONFORMES` avant le commit ;
- commit `MCA-242 : supervision du lot X, vérifié` (ou `…, écart constaté`), poussé aussitôt (commit de suivi : aucun contrôle de code).

## 4. Les lots : prompt à confier, puis vérification du superviseur

### Règles communes à tous les prompts
Elles figurent dans chaque prompt ; les répéter ici sert au superviseur.
- Un sujet = un commit `MCA-242 : …` de 72 caractères au plus (`M="…"; n=$(printf '%s' "$M" | wc -m); [ "$n" -le 72 ]` avant le
  commit), poussé aussitôt.
- Pas de contrôle complet par l'exécuteur ; seulement les tests du lot.
- Le fil s'écrit une fois, à la fin du lot ou à tout arrêt, dans `/tmp/mca-242-fil` (sur `main`).

### Lot A — défaut principal (décision 1.1)

**Prérequis vérifiés par le superviseur** : `git ls-remote http://forgejo.local/ci-admin/mca.git mca-242-robustesse-controleur` → rien
(la branche n'existe pas encore) ; aucune entrée du fil qui signale un blocage.

**Prompt**

```text
Tu es l'IA d'exécution d'MCA-242 (robustesse du contrôleur), lot A. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu'ils soient.

Dossiers : /tmp/mca-242 (code, branche mca-242-robustesse-controleur) et /tmp/mca-242-fil (fil de l'issue, branche main). Tu ne lis et n'écris que dans ces deux dossiers et dans /tmp ; jamais dans /Users/fire/code/projects/arm/mca. Commence par :
rm -rf /tmp/mca-242 /tmp/mca-242-fil
git clone -q http://forgejo.local/ci-admin/mca.git /tmp/mca-242
cd /tmp/mca-242 && git switch -c mca-242-robustesse-controleur && git push -u origin mca-242-robustesse-controleur
git clone -q -b main http://forgejo.local/ci-admin/mca.git /tmp/mca-242-fil

À lire d'abord, en entier : /tmp/mca-242/AGENTS.md ; PROJECT_RULES.md §4 ; issues/present/0242/design.md (§4 : décisions) ; issues/present/0242/plan.md §0 et §1.

Accord de l'utilisateur : « J'autorise l'exécution du lot A du plan d'MCA-242 (défaut principal, décision 1.1 : plan.md §1), avec ses tests et ses documents, et rien d'autre. »

Règles :
- Travail : plan.md §1.1 à §1.10, exactement. Noms imposés : plan.md §0.4. Aucun nouvel état de tâche.
- D'abord les tests de §1.9 ; prouve qu'ils échouent sans la correction (recette de plan.md §0.3, classe PromotionRetryTests) et note le résultat ; puis la correction ; puis cd code/tests && python3 -m unittest test_mca_controller → OK, et python3 -m unittest test_controleur_doc → OK.
- Un seul commit de code : « MCA-242 : mise en production rejouée après une fusion (décision 1.1) » (code, tests et documents de §1.10 ensemble), longueur contrôlée (72 au plus), poussé aussitôt.
- Pas de contrôle complet (le superviseur le joue). Aucun secret lu. Aucune fusion. Aucun cluster. Jamais --force, reset, rebase, stash.
- Si un test existant autre que celui de §1.9 casse, ou si le code ne ressemble pas au plan : arrête-toi, écris le constat dans le fil et pose la question au format de la skill user-arbitration (numérotée 1, 2, 3). Pas de correctif improvisé.
- Pendant le lot, tes relevés vont dans /tmp/mca242-A-notes.txt. Le fil s'écrit une seule fois, à la fin ou à tout arrêt, dans /tmp/mca-242-fil/issues/present/0242/comments.md : titre « ## <sortie de date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, exécution lot A) », un paragraphe par ligne, commande → résultat (échec sans correction, puis vert avec) ; python3 code/mca/tools/check_project_rules.py | grep -q CONFORMES ; commit « MCA-242 : lot A, compte rendu d'exécution (fil) » ; push.
- À la fin comme à tout arrêt : tout est commité et poussé ; git status --short et git log @{u}.. vides dans les deux dossiers, dits dans le compte rendu.

Vérifiable à la fin : sur la branche, un commit de code poussé ; grep -n "def schedule_promotion_retry\|def promotion_retry_delay\|def promote_unless_covered\|def newer_promoted\|def undeployed_cause\|PROMOTION_RETRY_MAX_SECONDS = 600" code/mca_controller.py → six lignes ; les deux modules de tests → OK ; sur main, l'entrée du fil poussée.

Puis arrête-toi et rends un compte rendu en français : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot B.
```

**Vérification du superviseur**
1. `git log --format='%h %s' origin/main..origin/mca-242-robustesse-controleur` → le commit du lot A, sujet de 72 caractères au plus.
2. `git show --stat --format= origin/mca-242-robustesse-controleur` → `code/mca_controller.py`, `code/tests/test_mca_controller.py`,
   `docs/architecture/controller.md`, `docs/manuals/administrator/daily-operations.md`, `docs/architecture/overview.md` ; au plus,
   en plus, un document trouvé par la skill `doc-check`, justifié au fil.
3. `cd code/tests && python3 -m unittest test_mca_controller.PromotionRetryTests 2>&1 | tail -3` → `OK`, 19 tests (10 nouveaux,
   9 hérités de `MergeResumeTests`).
4. Recette « échoue sans la correction » (§1.4) avec `PromotionRetryTests` → `FAILED`, dix échecs ou erreurs.
5. `grep -n '"undeployed_cause": None' code/tests/test_mca_controller.py` → une ligne ; `git diff origin/main -- code/tests/test_mca_controller.py | grep '^-' | grep -v '^---'`
   → au plus la ligne du dictionnaire `security_debt` adaptée.
6. `grep -n "merged --> merged" docs/architecture/controller.md` → une ligne ; `grep -n "promotion-retry" docs/architecture/controller.md` → au moins une.
7. Lecture du diff de `merge_and_promote`, `resume_stuck`, `reconcile_merges`, `rollback`, `repromote`, `resume_project` : conforme à
   `plan.md` §1.2 à §1.7 point par point.
8. Contrôle complet (§1.4) → vert.
9. L'entrée du fil de l'exécuteur montre l'échec sans correction puis le vert.

### Lot B — `--verify` distingue les trois causes

**Prérequis** : lot A vérifié, son entrée de supervision poussée.

**Prompt**

```text
Tu es l'IA d'exécution d'MCA-242 (robustesse du contrôleur), lot B. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle.

Dossiers : /tmp/mca-242 (branche mca-242-robustesse-controleur) et /tmp/mca-242-fil (main). Tu ne lis et n'écris que là et dans /tmp. Commence par : cd /tmp/mca-242 && git status --short (vide) && git pull --ff-only ; cd /tmp/mca-242-fil && git pull --ff-only.

À lire d'abord : AGENTS.md ; PROJECT_RULES.md §4 ; issues/present/0242/plan.md §0 et §2.

Accord de l'utilisateur : « J'autorise l'exécution du lot B du plan d'MCA-242 (--verify distingue les trois causes : plan.md §2), avec ses tests et ses documents, et rien d'autre. »

Règles :
- Travail : plan.md §2, exactement, textes compris.
- D'abord les deux cas de test ; prouve qu'ils échouent avec l'ancien Day-0 (recette de plan.md §0.3 pour le Day-0) ; puis la correction ; puis bash code/tests/test_day0_generation.sh → dernière ligne « RÉUSSISSENT » ; shellcheck bin/mca-init-day0-kiac_mca.sh → aucun nouvel avertissement.
- Un commit de code : « MCA-242 : --verify distingue retour arrière et nouvel essai », 72 caractères au plus, poussé aussitôt.
- Pas de contrôle complet. Aucun secret, aucune fusion, aucun cluster. Jamais --force, reset, rebase, stash.
- Réalité contraire au plan : arrêt, constat au fil, question numérotée (skill user-arbitration).
- Fil une seule fois, à la fin ou à l'arrêt, dans /tmp/mca-242-fil (titre « ## <date> — <ton nom> (<ton modèle>, exécution lot B) », commande → résultat), contrôle des règles CONFORMES, commit « MCA-242 : lot B, compte rendu d'exécution (fil) », push. Relevés en cours : /tmp/mca242-B-notes.txt.
- À la fin : git status --short et git log @{u}.. vides dans les deux dossiers, dits au compte rendu.

Vérifiable à la fin : un commit de code ; grep -n "undeployed_cause" bin/mca-init-day0-kiac_mca.sh → au moins une ligne ; test_day0_generation.sh → RÉUSSISSENT.

Puis arrête-toi et rends un compte rendu en français (commits, vérifié ou non, fichiers et raisons). Ne commence pas le lot C.
```

**Vérification du superviseur**
1. `git log --format='%h %s' 6bc0ab7..origin/mca-242-robustesse-controleur` → les deux commits du lot B (les corrections du
   `plan.md` §2.1, puis `--verify`), avant celui du lot C.
2. `git show --stat --format=` de chacun : le commit `--verify` → `bin/mca-init-day0-kiac_mca.sh`, `code/tests/test_day0_generation.sh`,
   et au plus un manuel ; le commit des corrections → `code/mca_controller.py`, `code/tests/test_mca_controller.py`,
   `code/tests/gitops_yaml_suite.py`.
   Puis `cd code/tests && MCA_TEST_CONTROLLER_IMAGE=docker.io/local/mca-controller:src-8f2b3a28121d1633 python3 -m unittest test_gitops_yaml 2>&1 | tail -3` → `OK`.
3. `bash code/tests/test_day0_generation.sh 2>&1 | tail -3` → `RÉUSSISSENT`.
4. `grep -n "pas encore en production\|retour arrière retenté automatiquement" bin/mca-init-day0-kiac_mca.sh` → deux lignes, textes de
   `plan.md` §2 ; l'ancien texte « NON déployée (retour arrière) » toujours présent.
5. `shellcheck bin/mca-init-day0-kiac_mca.sh; echo $?` → `0`.
6. `cd code/tests && python3 -m unittest test_mca_controller.PromotionRetryTests 2>&1 | tail -3` → `OK`, 22 tests.
7. Recette « échoue sans la correction » (§1.4) avec `git -C /tmp/mca242-supervision archive 6bc0ab7` au lieu d'`origin/main` →
   les trois tests du `plan.md` §2.1 en échec, les autres verts.
8. `grep -n "int(-(-(" code/mca_controller.py` → la ligne de `render_debt_body`.

### Lot C — PR corrigée à la main après escalade (décision 2.1)

**Prérequis** : lot B vérifié.

**Prompt**

```text
Tu es l'IA d'exécution d'MCA-242 (robustesse du contrôleur), lot C. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle.

Dossiers : /tmp/mca-242 (branche mca-242-robustesse-controleur) et /tmp/mca-242-fil (main). Tu ne lis et n'écris que là et dans /tmp. Commence par : cd /tmp/mca-242 && git status --short (vide) && git pull --ff-only ; cd /tmp/mca-242-fil && git pull --ff-only.

À lire d'abord : AGENTS.md ; PROJECT_RULES.md §4 ; issues/present/0242/design.md §2 et §4 ; plan.md §0 et §3. Décision MCA-332 : une PR escaladée garde l'état affiché « escalated » pendant sa revérification.

Accord de l'utilisateur : « J'autorise l'exécution du lot C du plan d'MCA-242 (PR corrigée à la main après escalade, décision 2.1 : plan.md §3), avec ses tests et ses documents, et rien d'autre. »

Règles :
- Travail : plan.md §3.1 à §3.4, exactement. docs/testing/acceptance/user-acceptance-plan.md est lu par la console : ne change aucun titre ni ancre, seulement les deux phrases du scénario CI-3.
- D'abord les tests de §3.3 ; prouve qu'ils échouent sans la correction (recette de plan.md §0.3, classe HumanFixAfterEscalationTests ; le n° 3 passe déjà, c'est normal) ; puis la correction ; puis cd code/tests && python3 -m unittest test_mca_controller test_controleur_doc → OK.
- Un commit de code : « MCA-242 : PR corrigée à la main après escalade, jugée neuve (2.1) », 72 caractères au plus, poussé aussitôt.
- Pas de contrôle complet. Aucun secret, aucune fusion, aucun cluster. Jamais --force, reset, rebase, stash.
- Un test existant qui casse, ou un code qui ne ressemble pas au plan : arrêt, constat au fil, question numérotée (skill user-arbitration).
- Fil une seule fois dans /tmp/mca-242-fil (titre « ## <date> — <ton nom> (<ton modèle>, exécution lot C) »), contrôle des règles CONFORMES, commit « MCA-242 : lot C, compte rendu d'exécution (fil) », push. Relevés en cours : /tmp/mca242-C-notes.txt.
- À la fin : git status --short et git log @{u}.. vides dans les deux dossiers, dits au compte rendu.

Vérifiable à la fin : un commit de code ; grep -n "revalidating_sha" code/mca_controller.py → au moins quatre lignes ; les tests → OK.

Puis arrête-toi et rends un compte rendu en français (commits, vérifié ou non, fichiers et raisons). Ne commence pas le lot D.
```

**Vérification du superviseur**
1. `git show --stat --format= origin/mca-242-robustesse-controleur` → `code/mca_controller.py`, `code/tests/test_mca_controller.py`,
   `docs/architecture/controller.md`, `docs/manuals/developer/escalation.md`, `docs/testing/acceptance/user-acceptance-plan.md`.
2. `cd code/tests && python3 -m unittest test_mca_controller.HumanFixAfterEscalationTests 2>&1 | tail -3` → `OK`, 7 tests.
3. Recette « échoue sans la correction » (§1.4) avec `HumanFixAfterEscalationTests` → `FAILED`, six échecs ou erreurs (le n° 3 passe).
4. `git diff origin/main -- docs/testing/acceptance/user-acceptance-plan.md | grep '^[-+]#'` → aucune ligne (aucun titre touché).
5. `grep -n "obsolete --> validating" docs/architecture/controller.md` → une ligne ; `grep -n "Restart" docs/manuals/developer/escalation.md`
   → seulement le cas « sans nouveau commit ».
6. Lecture du diff de `candidate_policy`, `preview_status`, `validate_candidate`, `escalate` : conforme à `plan.md` §3.1 et §3.2.
7. Contrôle complet (§1.4) → vert.

### Session regroupée B + C (prompt unique, à la place des prompts B et C)

**Prérequis** : lot A vérifié, contrôle complet vert, entrée de supervision poussée. La vérification se fait ensuite lot par lot
(vérifications du lot B, puis du lot C, puis contrôle complet).

```text
Tu es l'IA d'exécution d'MCA-242 (robustesse du contrôleur). Cette session fait le lot B, puis le lot C, l'un après l'autre. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle.

Dossiers : /tmp/mca-242 (branche mca-242-robustesse-controleur) et /tmp/mca-242-fil (main). Tu ne lis et n'écris que dans ces deux dossiers et dans /tmp : ni /Users/fire/code/projects/arm/mca ni aucun autre, même en lecture. Commence par : cd /tmp/mca-242 && git status --short (vide) && git pull --ff-only && git log -1 --format=%h (6bc0ab7 attendu) ; cd /tmp/mca-242-fil && git pull --ff-only.

À lire d'abord, en entier : /tmp/mca-242/AGENTS.md ; PROJECT_RULES.md §4 ; issues/present/0242/design.md §2 et §4 ; plan.md §0, §2 (avec §2.1) et §3 ; le fil, depuis l'entrée de supervision du lot A. Décision MCA-332 : une PR escaladée garde l'état affiché « escalated » pendant sa revérification.

Accord de l'utilisateur : « J'autorise l'exécution des lots B et C du plan d'MCA-242 (plan.md §2, avec les corrections du §2.1, et §3), avec leurs tests et leurs documents, et rien d'autre. »

Lot B :
- Travail : plan.md §2 et §2.1, exactement, textes compris.
- Commit 1 (corrections du §2.1, points 1 à 5 ; en premier, car il remet test_gitops_yaml au vert) : d'abord les trois nouveaux tests ; prouve qu'ils échouent sur 6bc0ab7 (git -C /tmp/mca-242 archive 6bc0ab7 au lieu d'origin/main dans la recette du §0.3) ; puis la correction ; cd code/tests && python3 -m unittest test_mca_controller.PromotionRetryTests → OK, 22 tests. Point 5 : lance d'abord cd code/tests && MCA_TEST_CONTROLLER_IMAGE=docker.io/local/mca-controller:src-8f2b3a28121d1633 python3 -m unittest test_gitops_yaml → FAILED sur test_malformed_rollback_has_no_write (attendu, c'est le constat du superviseur) ; adapte ce test exactement comme le §2.1 point 5 ; relance → OK. Si cette image est absente du Mac (container image list), arrête-toi et pose la question. Sujet : « MCA-242 : corrections du lot A (délai, historique, test de rollback) ».
- Commit 2 (--verify) : d'abord les deux cas de test_day0_generation.sh ; prouve qu'ils échouent avec l'ancien Day-0 (recette de plan.md §0.3 pour le Day-0) ; puis la correction ; bash code/tests/test_day0_generation.sh → « RÉUSSISSENT » ; shellcheck bin/mca-init-day0-kiac_mca.sh → aucun nouvel avertissement. Sujet : « MCA-242 : --verify distingue retour arrière et nouvel essai ».
- Fil du lot B, une fois, à la fin du lot : /tmp/mca-242-fil/issues/present/0242/comments.md, titre « ## <sortie de date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, exécution lot B) », un paragraphe par ligne, commande → résultat ; contrôle des règles CONFORMES ; commit « MCA-242 : lot B, compte rendu d'exécution (fil) » ; push.

Lot C (seulement si le lot B est fini, commité et poussé) :
- Travail : plan.md §3.1 à §3.4, exactement. docs/testing/acceptance/user-acceptance-plan.md est lu par la console : ne change aucun titre ni ancre, seulement les deux phrases du scénario CI-3.
- D'abord les tests de §3.3 ; prouve qu'ils échouent sans la correction (recette de plan.md §0.3 telle quelle, archive d'origin/main, classe HumanFixAfterEscalationTests ; le n° 3 passe déjà, c'est normal) ; puis la correction ; puis cd code/tests && python3 -m unittest test_mca_controller test_controleur_doc → OK.
- Un commit de code : « MCA-242 : PR corrigée à la main après escalade, jugée neuve (2.1) ».
- Fil du lot C, une fois, à la fin : même forme, titre « … exécution lot C », commit « MCA-242 : lot C, compte rendu d'exécution (fil) » ; push.

Règles communes :
- Chaque commit : 72 caractères au plus, contrôlé avant (M="…"; n=$(printf '%s' "$M" | wc -m); [ "$n" -le 72 ]), poussé aussitôt.
- Pas de contrôle complet (le superviseur le joue). Aucun secret lu. Aucune fusion. Aucun cluster. Jamais --force, reset, rebase, stash.
- Un test existant qui casse, ou un code qui ne ressemble pas au plan : arrête-toi, écris le constat dans le fil et pose la question au format de la skill user-arbitration (numérotée 1, 2, 3). Pas de correctif improvisé. Une remarque hors du plan (comme l'historique au lot A) va dans le fil et le compte rendu, sans rien changer.
- Avant chaque commit de code, en plus des tests nommés : cd code/tests && MCA_TEST_CONTROLLER_IMAGE=docker.io/local/mca-controller:src-8f2b3a28121d1633 python3 -m unittest test_gitops_yaml → OK (il rejoue la promotion, le retour arrière et les préproductions dans l'image du contrôleur ; c'est lui qui a trouvé l'écart du lot A).
- Relevés en cours : /tmp/mca242-B-notes.txt et /tmp/mca242-C-notes.txt.
- À la fin comme à tout arrêt : tout est commité et poussé ; git status --short et git log @{u}.. vides dans les deux dossiers, dits dans le compte rendu.

Vérifiable à la fin : sur la branche, trois commits de code (deux du lot B, un du lot C) ; grep -n "undeployed_cause" bin/mca-init-day0-kiac_mca.sh → au moins une ligne ; grep -n "revalidating_sha" code/mca_controller.py → au moins quatre lignes ; test_day0_generation.sh → RÉUSSISSENT ; test_mca_controller, test_controleur_doc et test_gitops_yaml → OK ; sur main, les deux entrées du fil poussées.

Puis arrête-toi et rends un compte rendu en français, lot par lot : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot D.
```

### Lot D — erreur pendant le traitement d'un échec, relance ratée (MCA-243, MCA-244)

**Prérequis de reprise** : lot C vérifié ; contrôle complet reporté à la fin de D + E par l'utilisateur (fil du 12/11/2026).

**Prompt**

```text
Tu es l'IA d'exécution d'MCA-242 (robustesse du contrôleur), lot D. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle.

Dossiers : /tmp/mca-242 (branche mca-242-robustesse-controleur) et /tmp/mca-242-fil (main). Tu ne lis et n'écris que là et dans /tmp. Commence par : cd /tmp/mca-242 && git status --short (vide) && git pull --ff-only ; cd /tmp/mca-242-fil && git pull --ff-only.

À lire d'abord : AGENTS.md ; PROJECT_RULES.md §4 ; issues/present/0242/plan.md §0 et §4.

Accord de l'utilisateur : « J'autorise l'exécution du lot D du plan d'MCA-242 (MCA-243 et MCA-244 : plan.md §4), avec ses tests et ses documents, et rien d'autre. »

Règles :
- Travail : plan.md §4.1 à §4.4, exactement. Aucun texte d'exception dans les messages d'escalade.
- D'abord les tests de §4.3 ; prouve qu'ils échouent sans la correction (recette de plan.md §0.3, classe FailureHandlingRetryTests) ; puis la correction ; puis cd code/tests && python3 -m unittest test_mca_controller test_controleur_doc → OK.
- Deux commits de code, un par sujet : « MCA-242 : traitement d'un échec rejoué après une erreur (MCA-243) » puis « MCA-242 : relance de pipeline ratée retentée (MCA-244) », chacun avec ses tests et ses lignes de documents, 72 caractères au plus, poussés aussitôt.
- Pas de contrôle complet. Aucun secret, aucune fusion, aucun cluster. Jamais --force, reset, rebase, stash.
- Un test existant qui casse, ou un code qui ne ressemble pas au plan : arrêt, constat au fil, question numérotée (skill user-arbitration).
- Fil une seule fois dans /tmp/mca-242-fil (titre « ## <date> — <ton nom> (<ton modèle>, exécution lot D) »), contrôle des règles CONFORMES, commit « MCA-242 : lot D, compte rendu d'exécution (fil) », push. Relevés en cours : /tmp/mca242-D-notes.txt.
- À la fin : git status --short et git log @{u}.. vides dans les deux dossiers, dits au compte rendu.

Vérifiable à la fin : deux commits de code ; grep -n "def handle_failure_safely\|def replay_failure\|def restart_failed" code/mca_controller.py → trois lignes ; les tests → OK.

Puis arrête-toi et rends un compte rendu en français (commits, vérifié ou non, fichiers et raisons). Ne commence pas le lot E.
```

**Vérification du superviseur**
1. `git log --format='%h %s' -3 origin/mca-242-robustesse-controleur` → les deux commits du lot D en tête (session D + E :
   `git log --format='%h %s' 2765efd..origin/mca-242-robustesse-controleur` → les deux du lot D d'abord, puis les trois du lot E).
2. `cd code/tests && python3 -m unittest -v test_mca_controller.FailureHandlingRetryTests` → code 0, `OK`, 14 tests (§4.3 du plan) ;
   `python3 -m unittest -v test_mca_controller.RepairLoopTests` → code 0, `OK`. Lire les sorties entières, sans masquer le code
   retour par `tail` ou `grep` ; ne pas rejouer les mêmes contrôles complets si leur preuve finale est encore valable.
3. Recettes du `plan.md` §0.3 et §4.3 : journaux conservés, versions exactes, défauts identifiés, puis vert avec correction.
   Sur la version arrêtée, les n° 8 et 10 échouent pour les défauts de reprise, pas pour une fixture incompatible.
4. Lire les deux lancements vers `handle_failure_safely`, la propriété de `FAILURE_REPLAYING`, le nettoyage après échec de lancement,
   l'absence de remise à `None` de l'échéance et les contrôles du candidat après appel réseau. Les nombres de lignes trouvées par
   recherche ne constituent pas une preuve de comportement. Aucun `pop` ou nettoyage de réservation d'un autre traitement.
5. `grep -n "awaiting_ci --> retrying" docs/architecture/controller.md` → une ligne.
6. Lecture du diff : conforme à `plan.md` §4.1 et §4.2 ; dans le corps du test du jeton absent, aucun état forcé pour masquer `new`.
   Vérifier le périmètre de cette recherche : les autres tests peuvent légitimement fabriquer des états.

### Lot E — plafond de préproductions, retrait d'un projet, clés du contrat (MCA-254, MCA-255, MCA-274)

**Prérequis** : lot D vérifié.

**Prompt**

```text
Tu es l'IA d'exécution d'MCA-242 (robustesse du contrôleur), lot E. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle.

Dossiers : /tmp/mca-242 (branche mca-242-robustesse-controleur) et /tmp/mca-242-fil (main). Tu ne lis et n'écris que là et dans /tmp. Commence par : cd /tmp/mca-242 && git status --short (vide) && git pull --ff-only ; cd /tmp/mca-242-fil && git pull --ff-only.

À lire d'abord : AGENTS.md ; PROJECT_RULES.md §4 ; issues/present/0242/plan.md §0 et §5.

Accord de l'utilisateur : « J'autorise l'exécution du lot E du plan d'MCA-242 (MCA-254, MCA-255 et MCA-274 : plan.md §5), avec ses tests et ses documents, et rien d'autre. »

Règles :
- Travail : plan.md §5.1 à §5.3, exactement. Dans config/projects.yaml et les deux contrats de recette, retire seulement la ligne require_ai_ui ; config/projects.yaml ne doit contenir aucun bloc « # --- recette:NOM --- » au commit.
- Pour chaque sujet : d'abord son test ; prouve qu'il échoue sans la correction (recette de plan.md §0.3) ; puis la correction ; puis cd code/tests && python3 -m unittest test_mca_controller → OK.
- Trois commits de code, un par sujet : « MCA-242 : plafond de préproductions tenu sous deux demandes (MCA-254) », « MCA-242 : retirer un projet oublie ses failles sous exception (MCA-255) », « MCA-242 : clé de contrat sans effet retirée (MCA-274) » ; 72 caractères au plus ; poussés aussitôt.
- Pas de contrôle complet. Aucun secret, aucune fusion, aucun cluster. Jamais --force, reset, rebase, stash.
- Un test existant qui casse, ou un code qui ne ressemble pas au plan : arrêt, constat au fil, question numérotée (skill user-arbitration).
- Fil une seule fois dans /tmp/mca-242-fil (titre « ## <date> — <ton nom> (<ton modèle>, exécution lot E) »), contrôle des règles CONFORMES, commit « MCA-242 : lot E, compte rendu d'exécution (fil) », push. Relevés en cours : /tmp/mca242-E-notes.txt.
- À la fin : git status --short et git log @{u}.. vides dans les deux dossiers, dits au compte rendu.

Vérifiable à la fin : trois commits de code ; grep -rn "require_ai_ui" config code bin → rien ; les tests → OK.

Puis arrête-toi et rends un compte rendu en français (commits, vérifié ou non, fichiers et raisons). Ne commence pas le lot F.
```

**Vérification du superviseur**
1. `git log --format='%h %s' -4 origin/mca-242-robustesse-controleur` → les trois commits du lot E en tête.
2. `grep -rn "require_ai_ui" config code bin` → rien ; `grep -n "recette:" config/projects.yaml` → rien.
3. `grep -n '"vuln_excepted"' code/mca_controller.py` → la ligne de `forget_project` en plus des lectures existantes.
4. `cd code/tests && python3 -m unittest test_mca_controller 2>&1 | tail -3` → `OK`.
5. Recette « échoue sans la correction » (§1.4) avec `ShippedContractTests` → au moins le nouveau test en échec ; avec `FullHappyPathTests`
   → le nouveau test MCA-254 en échec ; avec `ForgetProjectTests` → le test des traces en échec.
6. **Validation** : contrôle complet (§1.4) → vert. Entrée de supervision, puis prévenir l'utilisateur que le lot F peut être lancé.
   Session D + E : c'est le contrôle joué par l'exécuteur à la fin ; le superviseur relit le journal unique nommé dans le fil, associé
   au SHA du code vérifié. Il ne relance pas le contrôle si le verdict est entièrement vert et si ce code n'a pas changé.

### Session regroupée D + E (prompt unique, à la place des prompts D et E)

**Remplacé** : l'exécuteur de cette session s'est arrêté le 12/11/2026 avant le premier commit du lot D (question 4). La suite se fait
avec le prompt « Session de reprise D + E » ci-dessous ; celui-ci reste comme trace.

**Prérequis** : lots B et C vérifiés, entrée de supervision poussée ; `plan.md` §4 complété à la supervision du lot C (test n° 7).
**Contrôle complet** (décision de l'utilisateur, 12/11/2026 : *« tant pis pour le contrôle on fera plus tard … l'exécuteur fera ces
longs tests à la fin de son travail »*) : celui de la fin du lot C n'est pas joué ; l'exécuteur de cette session joue un seul contrôle
complet, après le dernier commit du lot E, et il vaut validation des lots B à E. Le superviseur vérifie ensuite lot par lot (lot D,
puis lot E) et relit la sortie du contrôle (`/tmp/mca242-check-final.txt`).

```text
Tu es l'IA d'exécution d'MCA-242 (robustesse du contrôleur). Cette session fait le lot D, puis le lot E, l'un après l'autre. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle.

Dossiers : /tmp/mca-242 (branche mca-242-robustesse-controleur) et /tmp/mca-242-fil (main). Tu ne lis et n'écris que dans ces deux dossiers et dans /tmp : ni /Users/fire/code/projects/arm/mca ni aucun autre, même en lecture. Seule exception : le lien vers l'environnement de la console, que le contrôle complet exécute pour les tests d'écran ; rien d'autre n'est lu ni écrit là-bas. Commence par : cd /tmp/mca-242 && git status --short (vide) && git pull --ff-only && git log -1 --format=%h (2765efd attendu) && mkdir -p .local && ln -sfn /Users/fire/code/projects/arm/mca/.local/venv-console .local/venv-console && git status --short (toujours vide : .local/ est ignoré) ; cd /tmp/mca-242-fil && git pull --ff-only.

À lire d'abord, en entier : /tmp/mca-242/AGENTS.md ; PROJECT_RULES.md §4 ; issues/present/0242/design.md §2 ; plan.md §0, §4 et §5 ; le fil, depuis l'entrée de supervision des lots B et C. Le plan et le fil se lisent dans /tmp/mca-242-fil (main) : le plan.md de la branche est ancien, celui de main a un ajout au §4.1 et un test n° 7 au §4.3.

Accord de l'utilisateur : « J'autorise l'exécution des lots D et E du plan d'MCA-242 (plan.md §4, avec l'ajout de la supervision du lot C, et §5), avec leurs tests et leurs documents, puis un contrôle complet à la fin, et rien d'autre. »

Lot D :
- Travail : plan.md §4.1 à §4.4, exactement, ajout de la supervision compris (retrait du try/except de woodpecker_pipeline_info dans handle_failure). Aucun texte d'exception dans les messages d'escalade.
- Commit 1, MCA-243 : d'abord les tests 1, 2, 3 et 7 de §4.3 (classe FailureHandlingRetryTests) ; prouve qu'ils échouent sans la correction (recette de plan.md §0.3 telle quelle, archive d'origin/main) ; puis la correction ; cd code/tests && python3 -m unittest test_mca_controller.FailureHandlingRetryTests → OK, 4 tests. Sujet : « MCA-242 : traitement d'un échec rejoué après une erreur (MCA-243) ».
- Commit 2, MCA-244 : d'abord les tests 4, 5 et 6 ; même preuve d'échec (les sept tests de la classe en échec ou en erreur sur origin/main) ; puis la correction ; FailureHandlingRetryTests → OK, 7 tests. Sujet : « MCA-242 : relance de pipeline ratée retentée (MCA-244) ».
- Chaque commit porte ses lignes de documents (plan.md §4.4) ; puis la skill doc-check.
- Fil du lot D, une fois, à la fin du lot : /tmp/mca-242-fil/issues/present/0242/comments.md, titre « ## <sortie de date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, exécution lot D) », un paragraphe par ligne, commande → résultat ; contrôle des règles CONFORMES ; commit « MCA-242 : lot D, compte rendu d'exécution (fil) » ; push.

Lot E (seulement si le lot D est fini, commité et poussé) :
- Travail : plan.md §5.1 à §5.3, exactement. Dans config/projects.yaml et les deux contrats de recette, retire seulement la ligne require_ai_ui ; config/projects.yaml ne doit contenir aucun bloc « # --- recette:NOM --- » au commit.
- Pour chaque sujet : d'abord son test ; prouve qu'il échoue sans la correction (recette de plan.md §0.3, archive d'origin/main : ShippedContractTests, FullHappyPathTests ou ForgetProjectTests selon le sujet) ; puis la correction ; puis cd code/tests && python3 -m unittest test_mca_controller → OK.
- Trois commits de code, un par sujet, dans cet ordre : « MCA-242 : plafond de préproductions tenu sous deux demandes (MCA-254) », « MCA-242 : retirer un projet oublie ses failles sous exception (MCA-255) », « MCA-242 : clé de contrat sans effet retirée (MCA-274) ».

Contrôle complet (une seule fois, après le dernier commit du lot E, jamais avant ; il vaut validation des lots B à E) :
- Lance, depuis /tmp/mca-242, sans rien y modifier pendant qu'il tourne (20 à 40 min) : L=/tmp/mca242-check-final.txt; MCA_CHECK_PROCESSUS=6 MCA_TEST_CONTROLLER_IMAGE=docker.io/local/mca-controller:src-8f2b3a28121d1633 bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?" | tee -a "$L"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran |SAUT" "$L"
- Attendu : EXIT=0, « TOUS LES CONTRÔLES SONT VERTS », chaque ligne « Ran N tests » suivie de OK, aucune ligne « SAUTÉS ». Un seul contrôle complet à la fois sur le Mac : s'il en attend un autre (verrou), laisse-le attendre, ne tue rien.
- Ce contrôle est instable sous charge (tests d'écran, pty, « Broken pipe ») : rejoue seul chaque test en échec ; s'il passe seul, relance le contrôle complet une fois. Un échec qui persiste, ou qui touche ce que les lots B à E ont changé : arrête-toi, écris le constat dans le fil et pose la question au format de la skill user-arbitration. Pas de correctif improvisé.
- Fil du lot E, une fois, après le contrôle : même forme que le lot D, titre « … exécution lot E », avec le résultat du contrôle complet (EXIT, lignes « Ran », échecs rejoués éventuels) ; contrôle des règles CONFORMES ; commit « MCA-242 : lot E et contrôle complet, compte rendu (fil) » ; push.

Règles communes :
- Chaque commit : 72 caractères au plus, contrôlé avant (M="…"; n=$(printf '%s' "$M" | wc -m); [ "$n" -le 72 ]), poussé aussitôt.
- Avant chaque commit de code, en plus des tests nommés : cd code/tests && python3 -m unittest test_mca_controller test_controleur_doc → OK, et MCA_TEST_CONTROLLER_IMAGE=docker.io/local/mca-controller:src-8f2b3a28121d1633 python3 -m unittest test_gitops_yaml → OK. Si cette image est absente du Mac (container image list), arrête-toi et pose la question.
- Un seul contrôle complet, celui de la fin. Aucun secret lu. Aucune fusion. Aucun cluster. Rien d'installé. Jamais --force, reset, rebase, stash.
- Un test existant qui casse, ou un code qui ne ressemble pas au plan : arrête-toi, écris le constat dans le fil et pose la question au format de la skill user-arbitration (numérotée 1, 2, 3). Pas de correctif improvisé. Une remarque hors du plan va dans le fil et le compte rendu, sans rien changer.
- Relevés en cours : /tmp/mca242-D-notes.txt et /tmp/mca242-E-notes.txt.
- À la fin comme à tout arrêt : tout est commité et poussé ; git status --short et git log @{u}.. vides dans les deux dossiers, dits dans le compte rendu.

Vérifiable à la fin : sur la branche, cinq commits de code après 2765efd (deux du lot D, puis trois du lot E) ; grep -n "def handle_failure_safely\|def replay_failure\|def restart_failed" code/mca_controller.py → trois lignes ; grep -n "target=handle_failure_safely" code/mca_controller.py → deux lignes ; grep -n "classification impossible" code/mca_controller.py → rien ; grep -rn "require_ai_ui" config code bin → rien ; test_mca_controller, test_controleur_doc et test_gitops_yaml → OK ; contrôle complet → EXIT=0, sortie dans /tmp/mca242-check-final.txt ; sur main, les deux entrées du fil poussées.

Puis arrête-toi et rends un compte rendu en français, lot par lot, puis le contrôle complet : commits, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot F.
```

### Session de reprise D + E — seconde supervision

Cette section remplace le prompt de reprise préparé au commit `c78528c`. Le plan courant (§0, §4, §5) précise les corrections ; les
commandes ci-dessous organisent leur exécution. Aucun code n'a été corrigé ni aucun test de code lancé par cette seconde supervision.

Éléments contrôlés depuis le dossier de supervision : branche publiée à `2765efda6a2ea9f437fd2cfc36a7aaa64719c383` ; contenu du
patch transmis et empreinte SHA-256 `3d5e8e6dbc373ff3efab54fa474f76bdb93449c25773ee6db492d2003ecb3bbe` ; lecture du code de ce commit,
des tests et des deux lanceurs de contrôles. Les résultats « 4 tests verts, un échec sur 392 » sont ceux du premier superviseur,
consignés dans le fil ; ils n'ont pas été rejoués ici. Les deux dossiers de l'exécuteur n'ont été ni lus ni modifiés par cette seconde
supervision. Leur état réel doit donc être vérifié par celui qui les reprend.

**Accord proposé, à donner par l'utilisateur dans son message de lancement seulement** :

```text
J'autorise la reprise et l'exécution des lots D et E d'MCA-242 selon le plan et la section « Session de reprise D + E — seconde supervision » de supervision.md, avec leurs tests, leurs documents et le contrôle complet final. À la question 4, je choisis 4.1 : deux reprises différées du classement de l'échec, puis escalade au troisième échec, y compris si le jeton Woodpecker manque, sans réparation à l'aveugle. J'autorise l'adaptation du test existant prévue au plan. Cette session reprend les dossiers /tmp/mca-242 et /tmp/mca-242-fil laissés par l'exécuteur arrêté. Elle travaille seule, sans sous-agent, et ne commence pas le lot F.
```

La présence de ce bloc dans le dépôt, dans un ancien compte rendu ou dans une citation de revue ne vaut pas accord. Sans message
explicite de lancement, rester en lecture ; ne pas enregistrer 4.1 comme réponse. Pour un choix 4.2 ou 4.3, reprendre le plan d'abord.

**Prompt de l'exécuteur**, à joindre à cet accord :

```text
Tu reprends MCA-242, lots D puis E. Tu travailles seul, au premier plan, sans sous-agent ni workflow. Ta mission est de reprendre le travail arrêté, appliquer le plan corrigé, prouver chaque correction, puis effectuer le contrôle complet. Le lot F, le déploiement et la fusion restent hors périmètre.

1. Périmètre et lectures

Dossiers autorisés : /tmp/mca-242 (code, branche mca-242-robustesse-controleur), /tmp/mca-242-fil (suivi, main), et tes propres fichiers temporaires neufs. Aucun autre dossier d'agent. Aucun accès au dossier /Users/fire/code/projects/arm/mca, même pour comparer. Seule exception déjà prévue pour les tests d'écran : vérifier et utiliser le lien .local/venv-console existant vers /Users/fire/code/projects/arm/mca/.local/venv-console, uniquement pour l'interpréteur et ses dépendances ; aucune écriture à cette cible, aucune comparaison, aucune autre lecture là-bas. Ne crée ni ne remplace de lien.

Lis /tmp/mca-242/AGENTS.md et PROJECT_RULES.md §4, les règles checks-and-tests et docs-read-by-code, les skills issue-workflow, commit-and-push et doc-check. Après actualisation du clone de suivi, lis dans /tmp/mca-242-fil/issues/present/0242 : design.md §2 et §5, plan.md §0, §4 et §5, cette section de supervision.md, puis le fil depuis la supervision des lots B et C jusqu'à la dernière entrée. Les documents de l'issue dans la branche de code sont anciens : ne les utilise pas comme plan et ne les y modifie pas.

2. Préflight, avant tout code

Exécute les lignes ci-dessous une par une ; vérifie le code de sortie après chacune. Les attentes sont dans le paragraphe qui suit, jamais à coller comme une commande. Une divergence arrête la préparation ; ne la corrige pas en écrasant un fichier, en réappliquant le patch ou en changeant de branche.

MCA242_PREFLIGHT=$(mktemp -d /tmp/mca242-preflight.XXXXXX)
git -C /tmp/mca-242 branch --show-current
git -C /tmp/mca-242 fetch -q origin
git -C /tmp/mca-242 rev-parse HEAD
git -C /tmp/mca-242 rev-parse --abbrev-ref '@{u}'
git -C /tmp/mca-242 rev-parse '@{u}'
git -C /tmp/mca-242 status --porcelain=v1 > "$MCA242_PREFLIGHT/code-status.txt"
printf ' M code/mca_controller.py\n M code/tests/test_mca_controller.py\n' > "$MCA242_PREFLIGHT/expected-status.txt"
cmp "$MCA242_PREFLIGHT/code-status.txt" "$MCA242_PREFLIGHT/expected-status.txt"
git -C /tmp/mca-242 diff --no-ext-diff --no-color > "$MCA242_PREFLIGHT/code.diff"
cmp "$MCA242_PREFLIGHT/code.diff" /tmp/mca242-D-wip.patch
shasum -a 256 /tmp/mca242-D-wip.patch
git -C /tmp/mca-242 log --oneline '@{u}..'

Attendu : branche mca-242-robustesse-controleur, suivi origin/mca-242-robustesse-controleur ; HEAD et suivi égaux à 2765efda6a2ea9f437fd2cfc36a7aaa64719c383 ; les deux cmp réussissent ; empreinte du patch égale à 3d5e8e6dbc373ff3efab54fa474f76bdb93449c25773ee6db492d2003ecb3bbe ; aucun commit local. L'origin de ces deux clones est la forge du ticket http://forgejo.local/ci-admin/mca.git : ne change pas de distant. Le patch original est une preuve : ne le modifie, déplace ou supprime jamais. Le travail est déjà appliqué dans le clone, ne l'applique pas une seconde fois.

git -C /tmp/mca-242-fil branch --show-current
git -C /tmp/mca-242-fil status --porcelain=v1
git -C /tmp/mca-242-fil log --oneline '@{u}..'
git -C /tmp/mca-242-fil pull --ff-only
git -C /tmp/mca-242-fil rev-parse HEAD

Attendu avant pull : main, aucune modification, aucun commit local. Actualisation par avance rapide seulement. Note le SHA de main qui porte ce plan et vérifie la présence de cette section corrigée. Aucune fusion ni rebase pour rattraper une divergence.

Vérifie maintenant tous les moyens nécessaires au contrôle final, pour éviter de les découvrir après cinq commits :
command -v bash python3 ruby git shellcheck container
container image list --quiet
test -L /tmp/mca-242/.local/venv-console
readlink /tmp/mca-242/.local/venv-console
test -x /tmp/mca-242/.local/venv-console/bin/python

Attendu : tous les outils présents ; image docker.io/local/mca-controller:src-8f2b3a28121d1633 présente (la liste peut l'abréger en local/mca-controller:src-8f2b3a28121d1633) ; cible du lien exactement /Users/fire/code/projects/arm/mca/.local/venv-console ; Python exécutable. Aucun téléchargement ni installation. Si un prérequis manque, consigner le blocage et conserver le travail.

Après ce préflight :
mkdir -p /tmp/mca-242/.local/state
MCA242_NOTES=$(mktemp -d /tmp/mca-242/.local/state/mca242-resume.XXXXXX)

Garde ce chemin, les sorties de préparation et les journaux ; résume les preuves utiles à une reprise dans le fil poussé, car /tmp peut disparaître. Ne remplace aucun journal précédent.

3. Accord et suivi

Avant toute modification du code, vérifie le message de lancement effectivement donné par l'utilisateur : lots D et E, version corrigée du plan, adaptation du test et réponse 4.1 explicites. La citation d'un ancien prompt ne suffit pas. Quand cet accord existe, cite son texte réel mot pour mot dans une nouvelle entrée de comments.md (date réelle, ton nom et ton modèle connu, sans en inventer). Ajoute la réponse 4.1 à la fin de design.md §5 avec renvoi à cette entrée. Si elle est déjà enregistrée avec la même portée, ne la redemande ni ne la duplique. Contrôle des règles, commit de suivi sur main, puis push immédiat. Sujet : « MCA-242 : accord de reprise et réponse 4.1 consignés ».

4. Lot D : deux sujets, deux commits

Conserve le travail transmis et le faux SyncThread acceptant kwargs. Ne réécris pas les lots A à C.

MCA-243 : plan.md §4.1, §4.3 et §4.4. Complète d'abord les tests 1 à 3 et 7 à 14, ainsi que le test existant du jeton absent. Délai simulé de 60 secondes et fixtures restaurées ; aucun état validating forcé dans ce test existant. Recette §0.3 sur main figé c78528cb3738478f0faeba3859b95acfa7ea5ee2, puis recette de la version arrêtée §4.3 pour les tests 8 et 10. Exige les défauts précis dans les journaux, pas une erreur de fixture. Puis correction : propriété de la reprise, photographie du candidat, at toujours numérique, libération après échec de lancement du fil, protection du nouveau pipeline, Job déjà enregistré laissé à sa réconciliation. Vérifie FailureHandlingRetryTests : 11 tests, OK ; RepairLoopTests : OK. Doc-check avant commit ; controller.md et la précision de R2 prévue au plan dans le même commit.
Sujet : « MCA-242 : traitement d'un échec rejoué après une erreur (MCA-243) ».

MCA-244 : plan.md §4.2. Ajoute d'abord les tests 4 à 6, avec leurs sous-cas de nouveau pipeline arrivé pendant la relance. Fais la preuve avant correction sur la version figée du §0.3 et sur le commit MCA-243 qui précède ce sujet, en ciblant ces trois méthodes. Puis correction des deux appelants et du diagramme awaiting_ci --> retrying. FailureHandlingRetryTests : 14 tests, OK ; doc-check avant commit.
Sujet : « MCA-242 : relance de pipeline ratée retentée (MCA-244) ».

Après les deux sujets vérifiés, commités et poussés : une entrée du fil « exécution lot D, reprise », avec versions, preuves rouges et vertes, commandes, résultats et limites. Commit « MCA-242 : lot D, compte rendu d'exécution (fil) », push. Aucun contrôle complet à cette étape, conformément au report décidé par l'utilisateur.

5. Lot E : trois sujets, trois commits

Seulement après le lot D terminé. Pour chaque sujet : tests d'abord, preuve avant correction sur la référence figée du §0.3 avec la cible ci-dessous, correction exacte du §5, vérification ciblée, doc-check, commit puis push.

MCA-254, §5.1 : les trois nouvelles méthodes de FullHappyPathTests nommées au plan. Union des places actives et réservées, même PR sérialisée, réservation rendue en cas d'erreur. Vrais fils de test, Event et join bornés, libération dans finally même si le test échoue. Les trois tests doivent reproduire un dépassement ou une création concurrente injustifiée sur l'ancien code. Vérifier aussi FullHappyPathTests en entier.
Sujet : « MCA-242 : plafond de préproductions tenu sous deux demandes (MCA-254) ».

MCA-255, §5.2 : ForgetProjectTests.test_forget_project_purges_every_trace_of_the_project. Ajouter vuln_excepted aux deux listes de préparation et d'assertions du test, et à la purge du code. Garder les preuves que les autres projets sont préservés et que le retrait est idempotent.
Sujet : « MCA-242 : retirer un projet oublie ses failles sous exception (MCA-255) ».

MCA-274, §5.3 : ShippedContractTests.test_every_key_of_the_shipped_contracts_is_read_by_the_code. Charger les trois YAML réels via Ruby, pas avec le faux yaml des tests ; parcourir aussi les listes ; recherche dans les fichiers de production, pas dans les tests. La preuve rouge doit nommer promotion.require_ai_ui. Dans config/projects.yaml et les deux contract.yaml, retirer seulement require_ai_ui. Aucun bloc de recette ajouté à config/projects.yaml. Signaler la limite de cette recherche par nom : elle ne prouve pas à elle seule l'effet de toutes les clés.
Sujet : « MCA-242 : clé de contrat sans effet retirée (MCA-274) ».

6. Validation de chaque sujet et commits

Tests des paragraphes précédents depuis /tmp/mca-242/code/tests, par python3 -m unittest -v suivi de la cible. En fin de chaque sujet, avant son commit, jouer une seule fois :
(cd /tmp/mca-242/code/tests && python3 -m unittest test_mca_controller test_controleur_doc)
(cd /tmp/mca-242/code/tests && MCA_TEST_CONTROLLER_IMAGE=docker.io/local/mca-controller:src-8f2b3a28121d1633 python3 -m unittest test_gitops_yaml)

Attendu : code 0, OK, aucun test sauté. Ce sont les vérifications du sujet prévues au plan, pas une invitation à les répéter à chaque édition. Conserver leur sortie et leur code retour réels. La suite YAML monte le code courant dans l'image locale ; ne reconstruis pas l'image.

Doc-check et git diff --check avant chaque commit. Code, tests, configuration et références seulement sur la branche MCA-242 ; fichiers de l'issue seulement sur main. git add avec les chemins du sujet, jamais git add . ; relire le diff indexé, contrôler le sujet de 72 caractères au plus, signer de ton identité réelle connue, commiter et pousser immédiatement. Ne pas laisser de faux résultat vert si git commit ou git push échoue.

Contrôle des règles dans le clone du commit (exemple pour le suivi), avec un journal neuf :
MCA242_RULES=$(mktemp /tmp/mca242-rules.XXXXXX)
(cd /tmp/mca-242-fil && python3 code/mca/tools/check_project_rules.py) > "$MCA242_RULES" 2>&1
MCA242_RULES_RC=$?
cat "$MCA242_RULES"
test "$MCA242_RULES_RC" -eq 0 && grep -q CONFORMES "$MCA242_RULES"

Un résultat non nul bloque le commit. Pour le code, utiliser /tmp/mca-242 dans cette même recette. Aucune suite de code pour un commit de suivi seul. Aucun amend, reset, rebase, stash, push forcé, suppression, installation, fusion, cluster ni lecture de secret. Une nouvelle issue n'est jamais créée.

7. Contrôle complet final

Une première exécution seulement après les cinq sujets de code finis, commités et poussés. Les deux clones doivent être propres, sans commit local. Note le SHA exact du code. N'édite rien dans le clone de code pendant le contrôle ; ne tue aucun contrôle concurrent si le verrou fait attendre.

MCA242_CHECK=$(mktemp /tmp/mca242-check-final.XXXXXX)
(cd /tmp/mca-242 && MCA_CHECK_PROCESSUS=6 MCA_TEST_CONTROLLER_IMAGE=docker.io/local/mca-controller:src-8f2b3a28121d1633 bin/check_all.sh) > "$MCA242_CHECK" 2>&1
MCA242_CHECK_RC=$?
printf 'EXIT=%s\n' "$MCA242_CHECK_RC" >> "$MCA242_CHECK"
grep -E 'ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran |^OK|SAUT|^EXIT=' "$MCA242_CHECK"

Attendu : EXIT=0, TOUS LES CONTRÔLES SONT VERTS, sorties des suites OK, aucun test sauté. Le grep ne remplace pas la lecture du journal ni le code de sortie. Copie le journal terminé dans ton dossier de notes .local/state ; garde le premier même si un second essai est nécessaire.

En cas d'échec, lire d'abord le diagnostic. S'il concerne les changements des lots B à E ou révèle une régression persistante : arrêt et constat, pas de correction hors plan. Seulement pour les incidents de test d'écran/pty déjà constatés sous charge : rejouer isolément les tests touchés, avec le même interpréteur et sans modification. S'ils passent tous isolément, une seconde exécution complète est permise, avec un nouveau mktemp ; conserver les deux journaux et ne dire « validé » que si la seconde est entièrement verte. Un test isolé vert ne suffit pas à déclarer la cause « charge » prouvée. Pas de troisième essai en boucle.

Après le verdict, une entrée du fil « exécution lot E et contrôle complet » : SHA du code, machine, aucun cluster, commandes et sorties, nombre de tests réellement observé, éventuels rejouages, chemins des journaux et limites. Commit « MCA-242 : lot E et contrôle complet, compte rendu (fil) », push. Ne ferme pas MCA-242 : le lot F reste à faire.

8. Arrêt et compte rendu

Si une divergence invalide le plan, un autre test existant casse, ou un prérequis manque : arrête le code, conserve intégralement le travail non validé et le patch original. N'essaie pas de rendre git status vide en committant du code rouge ou en le supprimant. Commite et pousse seulement le constat juste dans le clone de suivi propre ; si ce clone diverge ou est sale, ne le répare pas et expose aussi ce blocage. Question seulement si nécessaire, selon user-arbitration, numérotée et autonome. Pas de correctif improvisé ni d'élargissement à validated_conditions.

À la fin normale : cinq commits de code après 2765efd, deux du lot D puis trois du lot E, tous poussés ; suivi poussé sur main ; git status --short et git log '@{u}..' vides dans les deux clones. À un arrêt : nomme exactement les fichiers non validés conservés et les preuves disponibles, sans prétendre que les clones sont propres.

Compte rendu en français : lot par lot, commits, chaque fichier modifié et sa raison, vérifications réellement faites et non faites, verdict du contrôle complet. Aucun lot F, déploiement, fusion ou clôture.
```

### Lot F — reprise automatique après Lodash (historique, exécuté ; état courant ci-dessus)

**Préparation historique au commit `123de39`** : code `5f9160c` toujours servi, PR 5 intacte et en
retard sur `main`, réglages Renovate conformes, banc sain en Pause. `design.md` §10 distingue
ces lectures de la reprise encore non exécutée. Ce prompt remplace les deux lancements F
historiques ; son accord devient effectif quand l'utilisateur le transmet pour exécution.

```text
Tu es l'exécuteur d'MCA-242 (robustesse du contrôleur). Travaille seul au premier plan, sans sous-agent ni workflow, dans /Users/fire/code/projects/arm/mca. Signe le fil et tes commits de ton vrai nom et de ton vrai modèle. Exécute le lot F « reprise automatique après Lodash », jusqu'au résultat vérifiable ou à un nouveau blocage.

À lire sur main avant toute bascule : AGENTS.md ; PROJECT_RULES.md §4 ; skills cluster-health, issue-workflow, commit-and-push et doc-check ; issues/present/0242/plan.md §0.3, §0.5, §6.1, §6.2 et §6.4 ; design.md §10 ; comments.md depuis la validation du 12/11/2026 à 18:16. Le §6.4 remplace les prérequis et le F0 du §6.3, déjà exécuté. Ne rejoue pas les anciens prompts ni le pilote local du prédécesseur. Conserve ces consignes et le SHA de main dans ton dossier de preuve neuf .local/state/mca242-proof.XXXXXX avant de changer de branche.

J'autorise l'exécution intégrale de ce plan précis : laisser Renovate remettre automatiquement la PR 5 de ci-admin/demo-app sur main corrigé, puis laisser le contrôleur valider, fusionner et promouvoir Express 5.3.0 avec Lodash 4.18.1 si tous les contrôles passent ; ensuite exécuter l'amorçage et la preuve réelle de panne/reprise d'MCA-242. Cette autorisation inclut le passage temporaire en Production, l'usage du contrôleur 5f9160ce8b22179d189e464078f21a5fe4c80e42 déjà déployé, la bascule sur mca-242-robustesse-controleur puis le retour sur main, le démarrage du cluster si nécessaire, les PR mca242-bootstrap et mca242-preuve, et mca242-preuve-2 seulement pour la fenêtre manquée. Elle inclut le blocage temporaire de apps-gitops/main avec restauration vérifiée des quatre champs, le retour à l'état opérationnel initial et le nettoyage des seules PR/branches MCA-242 créées par cette session. Les fusions de démo sont faites exclusivement par le contrôleur. Aucune fusion du dépôt MCA, aucune clôture d'issue.

1. Vérifie d'abord l'état local, la santé et l'identité selon le plan. git fetch banc-local puis git pull --ff-only banc-local main. Aucune modification suivie ni commit non poussé ; seul skills/system/run-workflow/SKILL.md peut être non suivi, sans le lire ni le modifier. Banc FastBookPro, mca-cluster, état initial Pause ; aucun lot MCA-350 concurrent, peer géré absent, aucun blocker, au moins 100 Go libres. Pour tout kubectl : --context mca-cluster-context --cache-dir /tmp/mca-kubecache, délai borné. Un refus réseau du bac à sable ne prouve pas une panne du cluster. Vérifie le SHA complet, l'image et les deux empreintes du code servi, le contrat identique. Ne reconstruis et ne redéploie rien. Joue les sondes oMLX et le --verify du plan, sans variable de contournement ; seul le code 0 ou le code 3 strictement défini au §6.1 est admissible.

2. Vérifie les identités exactes du §6.4 : PR 2 et 3 fusionnées, main à a74f72dc19483701b19c1496d8642acf087091e0, production Lodash prête au digest attendu, seule PR 5 ouverte à 09b94dad5b3b8c62adb553d1c1f1ad1b060b4d20, auteur renovate-bot, branche renovate/express-5.x, merge_base 806ce97a3d98995661e22f6b779aa2a4396dadf1, sans stop-updating ni commit humain. Confirme rebaseWhen=behind-base-branch et l'absence des trois branches MCA-242. Conserve les GET initiaux. Tout écart inexpliqué arrête avant mutation.

3. Arme le retour à l'état initial sur erreur/EXIT/INT/TERM dans le même processus Bash que la recette, puis bin/platform_mca.sh production UNE fois. Laisse son passage Renovate actualiser PR 5. Pendant au plus 30 min, relève les états toutes les 15 s et donne une progression au moins chaque minute. L'ancien SHA, le pipeline 11 en échec et son ancienne escalade sont attendus : ce ne sont pas un nouvel échec. Ne relance pas ce pipeline et ne retire aucune étiquette. Aucun commit manuel, appel de rebase, case rebase/retry, fermeture de PR 5 ou Job Renovate lancé à la main. Si aucune nouvelle tête n'arrive au délai, rétablis la Pause et consigne ce blocage précis.

4. Sur le NOUVEAU SHA, vérifie la même PR et sa filiation, merge_base égal au main corrigé, Express 5.3.0 et Lodash 4.18.1, diff limité à package.json/package-lock.json sans changement de scripts npm. Les lectures de manifestes portent sur ce SHA. Exige un nouveau pipeline et escalation-revalidated ; l'état escalated peut encore être affiché pendant cette revalidation. Juge les résultats du nouveau candidat, pas son ancienne étiquette : intégrité acceptée, dix tests réussis, Sonar conforme, rapport OSV complet code 0 sans faille, attempts=0, halted=false, fusion automatique, promoted, promotion.state=done, pas de promotion_retry, digest complet prêt à toutes les répliques demandées. Archive de preuves sous le propriétaire mca-controller, empreinte vérifiée. Délais : 30 min de CI depuis le nouveau SHA, puis 20 min depuis la fusion. Nouvelle escalade, contrôle en échec, réparation nécessaire ou délai dépassé : arrêt propre, aucun correctif improvisé.

5. Termine F0b : file vide, dernier candidat promu sans faille et digest prêt, protection inchangée, --verify 0 ou seul 3 autorisé. Une autre PR Renovate peut finir normalement dans les 30 min de vidage de file ; nouvelle escalade, réparation, échec ou PR humaine imprévue bloquent. Puis poursuis sans nouvelle demande plan.md §6.2 points 6 à 15. L'amorçage mca242-bootstrap reste obligatoire. Ensuite mca242-preuve : ne bloque l'écriture GitOps qu'après préproduction ready ; arme la restauration AVANT le PATCH. Prouve retry.n=1 puis n>=2, attempts=0, halted=false, digest de production inchangé et répliques prêtes, commentaire/dette/--verify indiquant le décalage. Restaure et compare les quatre champs ; exige ensuite la promotion automatique done au bon digest, la disparition des signaux et le --verify final. covered ne suffit pas. Troisième PR seulement si la fenêtre de blocage a été manquée. Toute PR étrangère pendant la preuve impose restauration et arrêt.

6. Nettoyage à toute sortie : protection restaurée et relue si le blocage a été tenté ; seules les PR MCA-242 ouvertes de cette session fermées, seules leurs branches supprimées après fusion ou fermeture ; toutes les opérations vérifiées par GET. Conserve les commits fusionnés et la production corrigée. Rétablis l'état opérationnel initial, relis-le sans réécrire ses horodatages, puis reviens sur main dans MCA. Une erreur de nettoyage reste un blocage. Aucun changement de contrôleur, contrat, test, sécurité, calendrier Renovate ou oMLX ; aucune exception de vulnérabilité, installation, lecture/copie de secret, modification de cache ou sauvegarde, destruction de plateforme, reprise forcée de projet, promotion ou pipeline. Les identifiants par défaut du kit restent les seuls autorisés pour les gestes de recette qui les exigent, sans stockage dans les URL, git ou journaux ; privilégie les lectures publiques. Ne contourne aucun refus d'approbation automatique.

7. Sur main après pull --ff-only, ajoute une seule entrée finale au fil : accord réellement reçu, machine/cluster/SHA, résultats F0b distincts de F, SHA et pipelines, rapports, codes de verify, digests, protection avant/après, nettoyage, état laissé et chemin durable. Actualise plan.md, design.md et supervision.md ; aucune preuve supposée, aucune case cochée sur la seule réussite de F0b. git diff --check et contrôle des règles, code propagé et CONFORMES exigé. Si le seul fichier tiers connu provoque encore les deux écarts, conserve le verdict global puis valide les seuls documents modifiés dans un clone local neuf de main à toi sous /tmp. Aucun test de code ni check_all pour ce suivi seul. Stage explicitement les documents du ticket, commit MCA-242 : résultat précis (72 caractères maximum), push immédiat banc-local main. git log --oneline @{u}.. doit être vide ; git status --short ne doit garder que le fichier tiers préexistant. Donne les commits, chaque fichier et sa raison, les preuves acquises et celles non jouées, puis arrête-toi. La vérification finale du superviseur et l'accord distinct de fusion de MCA précèdent la clôture.
```

**Vérification du superviseur**

1. Nouveau SHA de PR 5, base réellement corrigée, pipeline associé, manifeste et diff ;
   aucun succès attribué au pipeline 11 ni retrait manuel de l'escalade.
2. CI complète, OSV vide pour le candidat réellement promu, digest et répliques prêts ;
   F0b distingué de l'amorçage et de la panne. Aucune réparation hors du lot.
3. Preuve F : deux relevés de reprise, production conservée pendant la panne, signaux,
   protection restaurée champ par champ, reprise automatique `done` et digest final.
4. Nettoyage, Pause, état du dépôt et push ; limites réelles des `--verify` annoncées.
   Aucune clôture ou fusion de MCA déduite de la réussite de la démonstration.

### Lot F — sécurité puis preuve (exécuté, arrêt sur la nouvelle PR 5)

**Préparation** : lecture du banc, des PR et de leurs dépendances ; recherche primaire et
requêtes OSV au fil et dans `design.md` §8. Aucun verrouillage corrigé ni pipeline essayé
pendant la supervision. Plan applicable : §6.1 et §6.2, avec les adaptations précises du §6.3.
Cette section remplace le lancement historique F reproduit plus bas. L'utilisateur donne
l'accord propre à cette extension en transmettant le prompt suivant pour exécution.

```text
Tu es l'IA d'exécution d'MCA-242 (robustesse du contrôleur). Exécute le lot F « sécurité puis preuve », préparation F0 comprise, seul au premier plan, sans sous-agent ni workflow. Signe le fil et tes commits de ton vrai nom et de ton vrai modèle.

Dossier ouvert : /Users/fire/code/projects/arm/mca. Preuves et clones de la démo dans ton dossier neuf .local/state/mca242-proof.XXXXXX ; tes autres dossiers temporaires seulement dans /tmp. N'utilise aucun dossier d'un autre agent. Pour tout kubectl : --context mca-cluster-context --cache-dir /tmp/mca-kubecache, avec un délai de requête borné.

À lire sur main avant toute bascule : AGENTS.md ; PROJECT_RULES.md §4 ; skills cluster-health, issue-workflow, commit-and-push et doc-check ; issues/present/0242/plan.md §0.3, §0.5 et §6 en entier, notamment §6.3 ; design.md §8 ; comments.md depuis la validation du 12/11/2026 à 18:16. Conserve ces documents de main et son SHA dans ton dossier de preuve : ceux de la branche de code sont anciens. Le plan doit contenir « Préparation de sécurité avant la preuve » et la cible Express 4.22.3 ; sinon arrête avant mutation. Le prompt historique F « option 5.3 » est remplacé par celui-ci, pas cumulé avec lui.

J'autorise l'exécution de ce plan précis : dans ci-admin/demo-app, ajouter un commit limité à package.json et package-lock.json sur la branche existante de la PR Express 2, pour Express 4.22.3 sans migration majeure ni overrides ; installer les seules dépendances locales de ce clone dans le dossier de preuve avec un cache npm local, les tester et pousser ce commit normalement ; laisser les PR de sécurité être revalidées, fusionnées et promues par le contrôleur, puis jouer la preuve F. Cet accord remplace l'interdiction du précédent prompt de modifier cette PR Express ; il ne permet pas de modifier une autre PR, le contrôleur, le contrat, les tests ou les contrôles de sécurité. Aucune PR de sécurité fermée, aucune étiquette retirée, aucune exception de vulnérabilité ajoutée.

J'autorise aussi les gestes de recette prévus par le plan : réutiliser le contrôleur 5f9160ce8b22179d189e464078f21a5fe4c80e42 déjà déployé ; passer le dossier MCA sur mca-242-robustesse-controleur puis le remettre sur main ; démarrer mca-cluster si nécessaire, passer en Production, puis rétablir l'état initial ; créer mca242-bootstrap, mca242-preuve et au maximum mca242-preuve-2 pour la seule fenêtre manquée ; bloquer temporairement la poussée dans apps-gitops/main, restaurer puis relire les quatre champs de sa protection ; fermer seulement les PR MCA-242 encore ouvertes créées par cette session et supprimer leurs seules branches après fusion ou fermeture. Aucun merge manuel dans la démo ; ses fusions sont faites uniquement par le contrôleur. Aucune fusion du dépôt MCA, aucune clôture d'issue.

1. Préflight. git status --short --untracked-files=all : aucune modification suivie ; seul le fichier tiers connu skills/system/run-workflow/SKILL.md peut être non suivi. Ne le lis, déplace, supprime, ignore ou commite pas. git branch --show-current = main ; git log --oneline @{u}.. vide ; df -h / avec au moins 100 Go libres. git fetch banc-local puis git pull --ff-only banc-local main. Le refus réseau du bac à sable n'est pas un arrêt du cluster : utilise l'accès autorisé pour distinguer les deux. Lis le suivi d'MCA-350, vérifie qu'aucun lot n'occupe ce banc et que gitops status --json ne signale aucun peer géré ni blocker. Ne retire pas une autre plateforme. Aucun MCA_ETAT_FICHIER redirigé.

2. Santé et identité : plan §6.2 points 1 à 4, avec les deux adaptations de §6.3. Santé d'abord ; note machine, contexte, état initial et commit. Vérifie le SHA 5f9160ce8b22179d189e464078f21a5fe4c80e42 de la branche, les deux empreintes du code servi et l'image src-7742c732f6b72f1b, le contrat identique sans bloc ui actif. Aucun redéploiement ni reconstruction. Les PR initiales autorisées sont exactement Express 2 et Lodash 3, identités et SHA fixés dans §6.3 ; les trois branches MCA-242 doivent être absentes. Toute différence inconnue arrête avant mutation. La validation complète et le test complémentaire de signature de cette tête sont au fil ; ne relance pas check_all pour la lecture ou l'écriture du suivi.

3. Porte de santé : env -u SKIP_LLM_PREFLIGHT bin/mca-init-day0-kiac_mca.sh --verify. Accepte 0, ou 3 seulement avec « LES TESTS PASSENT SAUF oMLX », aucun autre échec et seul le préflight IA non joué. Conserve code réel et journal complet ; jamais de variable pour sauter un contrôle. Avant start ou verify, joue les deux sondes HTTP sans clé du plan : oMLX joignable seulement sur la boucle locale impose l'arrêt avant une relance automatique. N'installe ni ne démarre oMLX. Une demande de mot de passe du Mac donne lieu à la commande exacte fournie à l'utilisateur ; attends son action.

4. Préparation F0 : reste en Pause pendant le travail local. Arme le retour à l'état initial sur erreur/EXIT/INT/TERM avant de passer en Production. Utilise Bash, source le kit par son chemin absolu et redéfinis aussitôt k et log selon le plan. Clone la démo dans un dossier neuf à toi ; branche renovate/npm-express-vulnerability, tête ba1c85402b8d4c81edbde64deb6d7fe5a95ae1e2. Les identifiants de laboratoire du kit sont autorisés, aucun secret ni jeton n'est lu ou copié. Ne stocke pas les identifiants dans l'URL ou la configuration git. L'adresse d'un nœud n'est pas une preuve d'ingress : vérifie Forgejo HTTP 200, ne force pas sa résolution vers le nœud de contrôle.

5. Depuis ce clone seulement, avec Node ≥ 20 et npm déjà présents, et npm_config_cache sous ton dossier de preuve : npm install --package-lock-only --save-exact --ignore-scripts --no-audit --no-fund express@4.22.3 ; puis npm ci --ignore-scripts --no-audit --no-fund ; puis npm test. Exécute ces commandes séparément, arrête dès un code non nul. Conserve les sorties. Seuls package.json et package-lock.json changent ; seul Express change parmi les dépendances directes ; Lodash reste 4.17.15 pour sa PR dédiée. Aucun override, changement de scripts npm, édition manuelle du verrouillage, test ou code applicatif modifié. Relève chaque copie de qs, y compris imbriquée : aucune version touchée par GHSA-q8mj-m7cp-5q26. Les versions observées à la recherche étaient body-parser 1.20.9 et qs 6.16.2 ; le verrouillage et la CI réels font foi pour toutes les autres vulnérabilités. Un échec impose le constat, pas un correctif improvisé.

6. Vérifie le diff complet, puis que la tête distante est encore celle du départ. Stage explicitement les deux fichiers seulement. Commit MCA-242 : préparer la preuve avec Express 4.22.3 (72 caractères au plus, attribution réelle), push normal sur la même branche. Aucun force, reset, rebase, stash, fusion manuelle ou nouvelle PR. Un rejet concurrent arrête la session sans écraser le travail. Ne touche pas aux sources volontairement vulnérables code/demo-app du dépôt MCA.

7. Passe en Production et suis F0, plan §6.3 points 5 à 8. Express doit être revalidée sur le nouveau SHA, fusionnée puis promue automatiquement ; ensuite Lodash est remise à jour normalement et suit la même chaîne. L'ancienne étiquette escalated pendant la revalidation n'est pas une nouvelle escalade : juge les résultats du nouveau SHA et de son pipeline. Toute nouvelle escalade, réparation nécessaire, panne de contrôle ou projet arrêté bloque. Exige intégrité acceptée, tests réussis, aucune vulnérabilité ajoutée, attempts=0, halted=false, promoted et promotion=done, digest complet réellement prêt. Après Lodash, exige le rapport OSV complet sans vulnérabilité restante, pour le dernier candidat effectivement promu qui contient les deux correctifs. N'utilise pas la CI de Lodash exécutée avant la fusion d'Express. Aucune suppression d'étiquette, reprise de projet ni relance manuelle de pipeline.

8. PR Renovate supplémentaires pendant F0 : les laisser finir normalement, sans les modifier, dans les délais du plan. Suis et trace une éventuelle remplaçante automatique de la branche Lodash. Leur seule apparition n'est plus un motif d'arrêt. Une PR humaine imprévue, nouvelle escalade ou file non vidée au délai impose le retour à l'état initial et le constat. Pas de suspension ou de reconfiguration de Renovate. Attentes bornées : 30 min CI/revalidation puis 20 min promotion par correctif, 30 min pour une file résiduelle ; relevés toutes les 15 s, progression au moins chaque minute. Exige une file vide et la porte de santé avant l'amorçage.

9. Poursuis sans nouvelle demande le plan §6.2 points 5 à 15, selon §6.3. Si déjà en Production, ne relance pas cette commande inutilement. La PR mca242-bootstrap reste obligatoire et doit réussir entièrement sans réparation ; la réussite de F0 ne remplace pas la preuve F. Puis PR mca242-preuve et panne de poussée seulement lorsque sa préproduction est ready. Le trap, le PATCH et l'attente vivent dans le même processus Bash. Sauve et arme la restauration des quatre champs AVANT le PATCH ; relis la protection après blocage et après restauration. Une PR étrangère apparue pendant la preuve impose la restauration puis l'arrêt propre, sans la modifier. Pas de nouvelle tentative hors du seul cas de fenêtre manquée ; trois PR de preuve au maximum, amorçage compris.

10. Preuve exigée : PR fusionnée, retry.n=1 puis n >= 2 dans des relevés horodatés, attempts=0 et halted=false ; production prête restée au même digest pendant le refus ; commentaire, dette de sécurité et --verify signalant le décalage pour cette PR. Après restauration : reprise AUTOMATIQUE, promoted et promotion=done, retry retiré, digest complet attendu avec toutes les répliques prêtes, signaux de décalage disparus, --verify final 0 ou le seul 3 autorisé. covered ne suffit pas. Aucun forçage d'état, de promotion, de pipeline ou de reprise de projet.

11. À toute sortie : rétablis et compare la protection, nettoie seulement tes PR/branches MCA-242, garde les PR de sécurité et leurs branches intactes, conserve les commits déjà fusionnés et la démo corrigée. Rétablis l'état opérationnel initial (Pause attendu), relis-le sans falsifier les horodatages, puis reviens sur main dans MCA. Une erreur de nettoyage reste un blocage explicite. Aucun RECREATE_CLUSTER=1, destroy, teardown, reset, suppression de PVC, modification de cache ou de sauvegarde, installation d'outil, cycle court ou réinstallation d'infra. Pas de fusion de MCA, de nouvelle issue ni de clôture.

12. Suivi : sur main après pull --ff-only, ajoute une seule entrée à comments.md d'MCA-242 : accord réellement reçu, machine/cluster/SHA, PR et SHA, tests applicatifs et verdicts CI, F0 distingué de F, codes de verify, digests, protection avant/après, nettoyage et état laissé, chemin durable des preuves. Actualise plan.md, supervision.md et design.md pour refléter le résultat ; n'invente pas de réussite et ne coche rien sur la seule réussite de F0. Si un nouveau choix de périmètre est nécessaire, constate-le et applique user-arbitration ; ne repose pas la question 6 si j'ai lancé ce prompt.

13. Contrôle documentaire : git diff --check ; check_project_rules.py avec code propagé et CONFORMES exigé. Si seul le fichier tiers connu provoque les deux écarts de règles, conserve le verdict global puis contrôle un clone local neuf de main dans /tmp avec les seuls documents modifiés copiés : exige CONFORMES, sans toucher au fichier tiers ni au contrôleur de règles. Aucun test de code pour le suivi seul. Stage explicitement les documents du ticket, commit MCA-242 : résultat précis (72 caractères maximum), push immédiat banc-local main. À la fin, git log --oneline @{u}.. vide ; git status --short n'affiche que le fichier tiers préexistant s'il existe encore ; aucun changement de cette session non commité. Donne les SHA et chaque fichier modifié avec sa raison, les preuves réussies et celles non jouées, puis arrête-toi. Le superviseur vérifiera la preuve ; la fusion de MCA reste un accord distinct.
```

**Vérification du superviseur après ce prompt**
1. Accord effectivement transmis, identité du banc et empreintes du contrôleur ; les versions
   lues dans la recherche ne sont pas présentées comme un résultat de recette.
2. Diff du commit Express : seulement les deux manifestes, versions et scripts conformes au
   plan. SHA du nouveau pipeline, tests, porte OSV et promotion réels. Pour Lodash : nouvelle
   tête contenant Express corrigé, pas une ancienne CI verte ; rapport complet sans faille.
3. F distinct de F0 : amorçage, deux compteurs de reprise, signaux de décalage, référence de
   production conservée pendant le refus, reprise automatique et digest final réellement prêt.
4. GET de la protection identique au relevé initial, état de plateforme restauré, seules les
   PR/branches MCA-242 de la session nettoyées ; les PR de sécurité n'ont pas été fermées par
   l'exécuteur. Journaux durables et codes réels des portes de santé, dont l'IA non jouée si 3.
5. Branche `main`, aucun commit non poussé ni changement du lot non commité ; fichier tiers
   connu signalé séparément. Aucune fusion du dépôt MCA ni clôture déduite de la recette.

### Lot F — reprise historique de la preuve réelle (option 5.3, remplacée)

**Prérequis de la préparation** : lots A à E vérifiés sur `5f9160c`, contrôle complet et complément
de signature au fil ; contre-vérification réelle du contrôleur et du contrat le 12/11 à 18:49.
La préparation suivante n'a pas rejoué la santé du banc : toutes ses conditions, l'état d'MCA-350
et les empreintes se revérifient au lancement. La preuve reste à faire, aucune case nouvelle n'est cochée.

**Prompt proposé**, dans une session ouverte par l'utilisateur dans `/Users/fire/code/projects/arm/mca`.
Son paragraphe « J'autorise » est un texte de lancement à approuver, jamais un accord déduit de
la lecture de ce fichier ni de la seule demande de reprendre la supervision. Le prompt précédent
reste dans le commit `dcf6873` ; ne pas cumuler ses autorisations de reconstruction avec cette reprise.

```text
Tu es l'IA d'exécution d'MCA-242 (robustesse du contrôleur), lot F : reprise de la preuve réelle selon l'option 5.3. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle.

Dossier : /Users/fire/code/projects/arm/mca (celui de la plateforme mca-cluster), et tes propres dossiers temporaires dans /tmp. Aucun accès aux clones des précédents agents. Cluster : toujours kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache. Commence par : git status --short (vide) ; git branch --show-current (main) ; git log @{u}.. --oneline (vide) ; df -h / (au moins 100 Go libres). Puis git fetch banc-local et git pull --ff-only banc-local main. Ne touche à aucun travail imprévu.

À lire d'abord : AGENTS.md ; PROJECT_RULES.md §4 ; les skills cluster-health, issue-workflow et commit-and-push ; issues/present/0242/plan.md §0.3, §0.5 et §6 ; issues/present/0242/design.md §6 ; le fil depuis le compte rendu D + E du 12/11 à 17:54, y compris l'arrêt F, sa supervision et la préparation de reprise. Le suivi fait foi sur main, pas sur la branche de code : conserve les documents de main et son SHA dans ton dossier de preuve avant le changement de branche. Le plan à suivre doit annoncer « Plan de reprise préparé » au §6, avec une PR mca242-bootstrap ; sinon arrête-toi avant toute mutation.

J'autorise uniquement la reprise du lot F selon ce plan précis : réutiliser le contrôleur 5f9160ce8b22179d189e464078f21a5fe4c80e42 déjà déployé sur mca-cluster ; passer le dossier mca sur mca-242-robustesse-controleur puis le remettre sur main ; démarrer cette plateforme si nécessaire, la passer en Production puis rétablir son état opérationnel initial ; créer une PR demo-app d'amorçage mca242-bootstrap, puis une PR de panne mca242-preuve, et au maximum mca242-preuve-2 si la fenêtre de blocage est manquée ; bloquer temporairement l'écriture de main dans apps-gitops, rétablir et relire sa protection ; accepter --verify à 0, ou à 3 seulement quand seul oMLX manque, sans sauter aucun autre contrôle. J'autorise la fermeture des seules PR de démonstration encore ouvertes créées par cette session et la suppression de leurs seules branches, après fusion ou fermeture. Les recettes temporaires et relevés restent dans le dossier local de preuve. Aucun redéploiement, reconstruction, réinstallation d'infra, changement de cache, démarrage ou configuration d'oMLX, installation, fusion du dépôt mca, nouvelle issue ou clôture du ticket.

Règles :
- Référence de code : 5f9160ce8b22179d189e464078f21a5fe4c80e42, déjà poussée et déployée. Vérifie le contrôle complet et le test de signature complémentaire au fil. S'ils ne sont pas verts, ou si la tête de code a changé, arrête-toi. Ne recommence aucun lot A à E et ne modifie aucun fichier de production ou test du dépôt mca. Les seules modifications applicatives de cette recette sont les commentaires de démonstration dans app.js du dépôt Forgejo demo-app.
- Déroulé : plan.md §6.1 puis §6.2, points 1 à 15, dans l'ordre. Dossier de preuve unique .local/state/mca242-proof.XXXXXX, machine/cluster/SHA notés ; sorties et codes conservés. Pas de preuve conservée uniquement dans /tmp, pas de nom fixe partagé. La seule préparation du suivi ne justifie pas un nouveau check_all.
- Avant mutation : état initial lisible, santé vérifiée, aucun test ou lot d'MCA-350 en cours, aucune plateforme MCA GitOps gérée présente, aucune PR demo-app ouverte, aucune des trois branches de preuve existante. Si un prérequis manque, ne retire aucune plateforme et ne récupère aucune ancienne branche : constate et arrête-toi. Ce lot ne vise que mca-cluster.
- Interdits : RECREATE_CLUSTER=1, --destroy, teardown, reset platform|all, kiac delete cluster, suppression de PVC, toute modification de .local/backups/ ou .local/offline-images/, --reinstall-infra-repo, --finalize et cycle court. Aucun secret lu, affiché ou copié (les identifiants de laboratoire par défaut de code/mca/acceptance/outils_agent.sh sont permis). Aucune fusion dans le dépôt mca. Jamais --force, reset, rebase, stash.
- Ne redirige jamais MCA_ETAT_FICHIER pour la plateforme. Après source outils_agent.sh, redéfinis k avec le contexte ET --cache-dir imposés, et log vers ton dossier de preuve. Utilise les références d'image et les digests complets ; la fonction prod_image existante les tronque.
- Identité : SHA-256 du contrôleur et du cœur locaux identiques à ceux du pod ; image docker.io/local/mca-controller:src-7742c732f6b72f1b ; ConfigMap mca-projects identique au contrat de cette révision, sans bloc ui actif. Une différence arrête la preuve, elle ne justifie aucun redéploiement improvisé.
- Santé : au départ, après amorçage et après reprise, env -u SKIP_LLM_PREFLIGHT bin/mca-init-day0-kiac_mca.sh --verify ; journal complet et code conservés. Exige 0, ou 3 avec « LES TESTS PASSENT SAUF oMLX », zéro autre échec et seul le préflight IA non joué. Ne transforme jamais 3 en 0 dans le compte rendu. Avant start ou verify, applique les deux sondes sans clé du plan §6.1 : un oMLX joignable sur la boucle locale seulement arrête cette recette avant sa possible relance automatique. Aucun outil ou modèle à installer.
- Mot de passe du Mac (start, /etc/hosts) : donne la commande exacte à l'utilisateur et attends son « fait ».
- Amorçage : mène mca242-bootstrap par la chaîne normale jusqu'à promoted, promotion=done, aucun retry, attempts=0, halted=false, digest complet en production et toutes les répliques prêtes. Une tâche covered ne suffit pas. Cette première PR prouve le passage normal ; aucune panne avant cette preuve et sa porte de santé.
- La commande production relance Renovate immédiatement. Vérifie les PR étrangères avant chaque création et blocage, et pendant les attentes. Si une apparaît, arrête la preuve sans modifier sa PR ni suspendre Renovate séparément. Aucun contournement d'un contrôle, d'une priorité de sécurité ou d'une réparation nécessaire.
- Prépare protection-return.json et un rétablissement idempotent avant le PATCH de blocage. Le piège de sortie/erreur/INT/TERM, le blocage et les attentes vivent dans le même processus Bash. Marque le rétablissement nécessaire avant le PATCH, même si sa réponse est perdue. Ne bloque que lorsque la préproduction est prête : sa création écrit aussi dans apps-gitops. Relis le blocage. La protection est rétablie quoi qu'il arrive, puis relue et comparée aux quatre champs de départ ; aucun « restauré » sans HTTP 200 et comparaison réussie.
- Attentes : amorçage, 30 min avant fusion puis 20 min pour la production ; panne, 30 min avant blocage, 15 min pour observer les reprises, 20 min après rétablissement. Relevés toutes les 5 s, appels HTTP bornés, progression au moins chaque minute. Au maximum trois PR dans tout le lot, la troisième seulement si la fenêtre est manquée ; relever alors de nouveau la production de référence après le premier essai.
- Preuve : deux relevés horodatés retry.n=1 puis n >= 2, PR fusionnée sans escalade, projet non arrêté, production restée prête au même digest, commentaire de mise en production en attente, signal de dette et de --verify visant la bonne PR. Après rétablissement, attendre la reprise automatique ; aucun --resume-project, merge manuel, changement d'état ou relance de pipeline pour la provoquer.
- Réalité contraire au plan : nettoyer selon le point 13, remettre la plateforme dans son état initial et mca sur main, écrire le constat au fil. Ne fermer que tes PR de démonstration encore ouvertes, supprimer seulement leurs branches créées ici, conserver les preuves et signaler tout nettoyage incomplet. Pas de correctif improvisé. Une décision nouvelle suit user-arbitration ; ne repose pas la question 5 si le lancement l'a déjà tranchée.
- Fil une seule fois, à la fin ou à l'arrêt, après git switch main et git pull --ff-only banc-local main : issues/present/0242/comments.md, titre « ## <date> — <ton nom> (<ton modèle>, exécution lot F) », un paragraphe par ligne, accord réellement reçu cité, chaque étape commande → résultat, modification temporaire et annulation, chemin des preuves, état laissé (plateforme et cache avec le contrôleur d'MCA-242). Contrôle des règles CONFORMES, sujet de 72 caractères au plus, commit « MCA-242 : lot F, preuve réelle (fil) » si réussi, ou sujet décrivant le constat d'arrêt, puis git push banc-local main. Aucun test de code pour ce seul suivi.
- À la fin : git status --short et git log @{u}.. vides, branche main, dits au compte rendu.

Vérifiable à la fin : passage normal de la PR d'amorçage prouvé ; panne puis reprise automatique de la PR de preuve prouvées ; signalement associé à cette PR ; digest complet inchangé pendant le blocage, puis digest complet attendu réellement prêt ; promoted et promotion=done, reprise retirée, attempts=0 et halted=false ; --verify final 0 ou 3 selon la règle précise ci-dessus ; protection relue identique, PR et branches temporaires nettoyées, plateforme dans son état opérationnel de départ, mca sur main. Une promotion covered ne suffit pas. Si oMLX manque, sa preuve reste non jouée même quand celle d'MCA-242 réussit.

Puis arrête-toi et rends un compte rendu en français : ce qui a été prouvé, ce qui ne l'a pas été, chaque fichier modifié et pourquoi, chaque modification temporaire et son annulation. Le ticket reste ouvert jusqu'à la fusion autorisée séparément ; ne demande pas automatiquement cette autorisation.
```

**Vérification du superviseur** (lecture seule)
1. Fil : accord réellement reçu pour ce prompt de reprise ; points 1 à 15 avec résultats, SHA et chemins des preuves ;
   PR d'amorçage distincte de la PR de panne, troisième PR seulement pour une fenêtre manquée.
2. GET de la protection `main` d'`apps-gitops` avec les identifiants par défaut du kit : code 200 ; comparer `enable_push`,
   `enable_push_whitelist`, `push_whitelist_usernames` et `apply_to_admins` au relevé initial (tous obligatoires).
   Après tout `source outils_agent.sh`, redéfinir `k` avec `--cache-dir /tmp/mca-kubecache` avant de consulter le cluster.
3. `pr_state demo-app <N>` pour les PR d'amorçage et de preuve → `merged`, sans `mca-escalated` ;
   leurs relevés prouvent `promotion=done`, aucune réparation et aucun arrêt du projet.
4. Référence complète du Deployment `demo-app` dans `demo-app-prod` → le digest complet de la PR de test, répliques prêtes ;
   relevés du blocage puis de la promotion `done`, hashes du code servi et contrat identique ; `--verify` final code 0,
   ou 3 uniquement pour oMLX, journal complet sans autre échec ni contrôle sauté. Aucun résultat d'IA n'est déduit de ce cas 3.
5. `bin/platform_mca.sh status` (depuis `mca`, en lecture) → l'état de départ noté au fil.
6. `git -C /Users/fire/code/projects/arm/mca branch --show-current` → `main` ; `git -C /Users/fire/code/projects/arm/mca status --short` → vide.
7. GET des seules branches créées → 404, aucune PR de démonstration de cette session encore ouverte ; éventuels écarts de
   nettoyage explicitement traités avant de valider le lot. Une lecture actuelle ne remplace pas les relevés pendant la panne.

## 5. Fin — clôture validée le 13/11/2026

Les huit cases sont cochées et prouvées. Après l'accord « 9.1 » et la demande de cohérence
documentaire, huit références ordinaires ont été corrigées dans `d3760e4`, puis la branche
a été intégrée dans `main` par `7ac0e01` et poussée. Le code, les tests, la configuration
et les documents lus par le code sont identiques à la version validée `5f9160c` ; la preuve
réelle et le contrôle complet restent applicables. Aucun test de code relancé pour les textes.

La seule branche d'implémentation locale et sur `banc-local` a été retirée après contrôle
de son intégration. Le suivi retire `in progress` et consigne ces résultats avant son commit
et sa poussée ; l'archivage dans `past/` se fait dans un commit de déplacement seul.
Le banc reste dans la Pause vérifiée après restauration des protections, sans intervention
supplémentaire. Les anciens prompts sont historiques : aucun lot restant ni nouvelle PR
à lancer. Pièces de clôture dans `.local/state/mca242-closure.tXrzJk/`, détail au fil et
dans `design.md` §16.
