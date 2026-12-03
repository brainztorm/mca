# PROJECT_RULES_FABLE.md — Revue critique de `PROJECT_RULES.md` : failles, angles morts, améliorations

> **Objet** : mettre à l'épreuve [`PROJECT_RULES.md`](PROJECT_RULES.md) avant sa mise en œuvre : ce qui se contredit, ce qui cassera à
> l'usage, ce qui est factuellement faux ou incomplet, ce à quoi on n'a pas pensé, et ce qui pourrait être mieux. **Statut** : avis.
> Rien n'est décidé ni modifié ailleurs ; chaque recommandation attend l'accord de l'utilisateur (règle n° 1 d'`AGENTS.md`).
>
> **Méthode** : lecture de `PROJECT_RULES.md`, d'`AGENTS.md`, de `legacy/RULES.md` (la version précédente, pour voir ce qui a été perdu
> en route) et de `PROJECT_RULES_ARGON.md` (revue parallèle d'un autre modèle, non suivie par git) ; mesures sur le dépôt, dont la
> commande est donnée à chaque fois ; cinq affirmations vérifiées aux sources officielles, citées au §11. Ce que je n'ai **pas** fait :
> aucune commande sur le cluster, aucun fichier modifié hormis celui-ci.
>
> **Effet miroir** : ce fichier viole lui-même trois règles qui « s'appliquent dès maintenant » (§0) : racine fermée (§3), majuscules
> (§6), suffixe de modèle (§6). Il existe parce que l'utilisateur l'a nommé ainsi ; après la reprise, il devient `review-fable.md` dans le
> dossier de l'issue « Organiser les fichiers et dossiers du projet » (voir §6.6 : la période transitoire n'est pas réglée).

---

## 1. L'essentiel

**Ce qui est solide** : le plus petit dénominateur commun des trois forges est bien choisi (colonnes = étiquettes, parce que Forgejo n'a
pas d'API de tableau kanban ; pas de pièce jointe, parce que GitHub n'a pas d'API d'envoi ; ni `#n` ni `@nom`), les trois temps sont
simples, « une information une fois » et « l'histoire, c'est git » sont les bons principes. Les vérifications que j'ai faites confirment
le document sur ces points (§2).

**Les cinq problèmes qui comptent**, par ordre de gravité :

1. **Deux contradictions avec `AGENTS.md` rendent la méthode inapplicable telle quelle** : « l'agent crée librement une issue… puis
   commite et pousse » (§4.1) alors que la règle n° 3 fait de toute création et de tout commit une *exécution* soumise à accord — c'est
   exactement l'incident du 30/10 ; et « il n'y a pas de journal à part » (§1, règle 5) alors qu'`AGENTS.md` exige de noter au journal les
   validations réellement faites et les modifications temporaires sur le cluster (§3.1, §3.2).
2. **`.agents/skills/` n'est pas lu par Claude Code** : la documentation officielle dit *« Not read: … anything under a `.agents/`
   directory »*. Les skills que prévoit le document (§3, §7) seraient lettre morte pour l'agent qui travaille ici (§5.1).
3. **La règle 4 (« l'état n'est écrit nulle part ailleurs que le dossier ») est contredite par le document lui-même** (`awaiting-approval`,
   cases à cocher) et ne distingue pas « fait » d'« abandonné » dans `past/` : à reformuler avant la première issue (§3.3).
4. **La décision de l'utilisateur (ses mots, l'option retenue) n'existe que dans un message de commit** : invisible depuis l'issue,
   incorrigeable (réécriture d'historique interdite), impossible à synchroniser proprement (§3.4).
5. **Le déménagement du code (`bin/`, `code/`, `config/`, `.local/`) n'a aucune règle de conduite** alors que c'est l'opération la plus
   risquée du document : 128 références `mca/` dans les scripts et le cœur, 5 tests qui `source` des scripts de production, une racine
   calculée « trois dossiers au-dessus » dans la console, des images à reconstruire pour le prouver. Et il n'apporte **rien** au système
   d'issues : c'est un autre chantier, à décider à part, peut-être à ne pas faire (§7.2).

**Ce que je recommande, dans l'ordre** : corriger les contradictions (texte seul) ; livrer avec la reprise un **outil local minimal**
(`new`, `list`, `move`, `check`) et un **contrôle automatique** des règles vérifiables, faute de quoi la règle 2 (« ce qui se calcule ne
s'écrit pas à la main ») est intenable (§4.8) ; faire la reprise documentaire par script ; traiter le déménagement du code comme une
décision séparée. Les questions qui n'appartiennent qu'à l'utilisateur sont au §10.

---

## 2. Ce qui est juste et qu'il faut garder

| Affirmation du document | Vérification |
|---|---|
| Colonnes du kanban portées par des étiquettes, pas par un tableau de projet (§4.1) | Juste par construction : l'API de Forgejo n'expose pas les tableaux de projet ; GitLab Free a des tableaux fondés sur les étiquettes ; c'est le seul mécanisme commun. |
| « GitHub n'a pas d'API d'envoi de fichier » (§4.4) | Exact. GitLab (`POST /projects/:id/uploads`) et Forgejo (`…/issues/{index}/assets`) en ont une ; GitHub non : la règle « aucune pièce jointe » est la bonne. |
| « Un simple retour à la ligne n'est pas rendu de la même façon partout » (§4.4) | Exact : dans le corps d'une issue, les trois forges rendent un retour simple comme un saut de ligne ; dans un fichier `.md` du dépôt, comme un espace. Mais la conséquence tirée (une ligne par paragraphe) n'est pas la seule possible (§4.7). |
| Pas d'étiquettes exclusives (§4.5) | Exact : étiquettes à portée `::` = GitLab Premium ; `/` = Forgejo seulement ; rien sur GitHub. |
| Notes de bas de page, Mermaid, cases à cocher permis (§4.4) | Confirmé pour Forgejo par la documentation de Codeberg (§11). Formules, encadrés `> [!NOTE]`, sections repliables : la documentation ne les mentionne pas ; « non vérifiés » est honnête, les exclure est prudent. |
| « Jamais de `CLAUDE.local.md` » (§6) | Exact (voir la nuance au §5.2). |

---

## 3. Contradictions à lever avant la première issue

### 3.1 « Créer librement, commiter, pousser » contre la règle n° 3

- **Règle** : *« Créer : l'agent crée librement une issue dans `future/` (rien n'y est décidé), puis commite et pousse »* (§4.1, l. 88).
- **Problème** : la règle n° 3 d'`AGENTS.md` classe **création, modification, déplacement, commit** dans l'*exécution*, qui *« n'a lieu que
  sur accord explicite »* ; l'incident qui l'a motivée (30/10) est précisément la création d'un fichier **plus un commit** sans
  confirmation. Appliquer §4.1 à la lettre, c'est recommencer l'incident à chaque idée. Lue strictement, la règle n° 3 interdit même de
  noter une idée dans `future/`, ce qui vide la règle 3 du document (« toute demande qui crée du travail devient une issue »).
- **Recommandation** : l'utilisateur tranche **une fois pour toutes**, et la décision s'écrit dans `AGENTS.md` (pas seulement ici) :
  soit *« la création d'une issue dans `future/` et son commit sont pré-autorisés : c'est la façon convenue de prendre note »* ; soit
  *« l'agent crée le dossier sans commiter ; le commit vient avec le prochain accord »*. Ma préférence va à la première : un dossier non
  commité est invisible pour l'utilisateur et contredit « aucun travail réglé laissé hors de git ». Question au §10 (Q1).

### 3.2 « Il n'y a pas de journal à part » contre les preuves exigées par `AGENTS.md`

- **Règle** : *« L'histoire, c'est git … Il n'y a pas de journal à part »* (§1, règle 5) ; *« N'y figurent jamais : … l'historique »* (§4.3).
- **Problème** : `AGENTS.md` demande de *« noter au journal (§8) les validations réellement effectuées (commande + résultat, sans
  secret) »* (§6.4, l. 178) et, pour le cluster, des *« modifications temporaires toujours annulées et notées au journal »* (§2, l. 68).
  Un commit ne porte **pas** cela : les essais ratés, l'état laissé sur le cluster, la commande qui a prouvé quoi — tout ce qu'un agent qui
  reprend le travail après une interruption doit savoir (le fil de discussion, lui, est perdu). `legacy/RULES.md` l'avait (T4, *« la
  mémoire de progression qu'un agent relit en reprenant le travail »*) ; `PROJECT_RULES.md` l'a supprimé sans dire où cela va.
- **Recommandation** : un fichier facultatif **`log.md` dans le dossier de l'issue**, écrit par ajout seulement, pendant que l'issue est
  dans `present/` : commandes lancées et résultat, blocages, modifications temporaires et leur annulation. Ce n'est pas un journal « à
  part » : il est dans l'issue, et il ne duplique rien (les commits disent ce qui a changé ; `log.md` dit ce qui a été *observé*). Le
  message du commit de clôture renvoie à lui au lieu de recopier les preuves. Amender §6 d'`AGENTS.md` dans le même mouvement.

### 3.3 « L'état n'est écrit nulle part ailleurs » — déjà faux dans le texte lui-même

- **Règle** : *« L'état d'une issue est le dossier où elle se trouve ; il n'est écrit nulle part ailleurs »* (§1, règle 4).
- **Problème** : (a) `awaiting-approval` (§4.1, §4.5) est un état (« plan prêt, attend l'accord ») écrit dans `issue.md` ; (b) les cases
  `- [ ]` de « Attendu » sont un état d'avancement, et le document ne dit pas si on les coche ; (c) `past/` mélange « fait » et
  « abandonné » sans qu'aucun signe ne les distingue — sur la forge, GitHub a `state_reason: not_planned`, GitLab et Forgejo n'ont rien :
  la règle 1 impose donc un signe dans le texte. Une règle absolue violée dès l'exemple qui l'accompagne ne sera pas respectée.
- **Recommandation** : reformuler la règle 4 : *« La **colonne** d'une issue est son dossier ; rien d'autre ne dit la colonne. Deux
  compléments sont permis : l'étiquette `awaiting-approval` (dans `future/` seulement) et les cases de « Attendu », cochées à la
  clôture »*. Ajouter une section **`## Résultat`** écrite une seule fois, au passage dans `past/` : « Fait », « Abandonné : raison » ou
  « Doublon de MCA-n », suivi du renvoi aux preuves (`log.md`, commits). C'est du texte, donc synchronisable partout (commentaire de
  fermeture), et cela règle (c) sans étiquette. Une issue de `past/` reste ensuite intouchée.
- **Divergence avec ARGON** : il propose une étiquette `in-progress` pour distinguer « à faire » d'« en cours » dans `present/`. Je ne la
  recommande pas : c'est un troisième endroit où l'état s'écrit, pour un projet à un seul agent où l'issue en cours est celle des derniers
  commits et du `log.md` ouvert. Elle n'a d'intérêt que si l'utilisateur veut une colonne « Doing » sur la forge : question au §10 (Q5).

### 3.4 La décision de l'utilisateur n'existe que dans un message de commit

- **Règle** : *« Le message du commit cite `MCA-n`, l'accord mot pour mot et l'option retenue s'il y avait un choix »* (§4.1, l. 90).
- **Problème** : l'information la plus importante du projet (ce que l'utilisateur a décidé, en quels termes) ne serait lisible que par
  `git log`. Depuis `issue.md`, rien ne dit quelle option a gagné parmi celles de `design.md` ; depuis la forge, rien non plus tant que
  l'outil de synchronisation n'existe pas. Et un message de commit ne se corrige pas (réécriture d'historique interdite, `AGENTS.md` §1) :
  une citation mal recopiée est définitive. Enfin `AGENTS.md` §7 impose six rubriques pour un arbitrage ; le gabarit à deux sections ne
  dit pas où elles vont (ARGON l'a relevé : dans `design.md`, d'accord).
- **Recommandation** : une section **`## Décision`** dans `issue.md`, écrite une seule fois au passage de `future/` à `present/` (ou à
  `past/` pour « ne pas faire ») : l'option retenue et la citation de l'accord. Le commit **cite** l'issue au lieu de **contenir** la
  décision : c'est la règle 2 appliquée dans le bon sens. Une erreur se corrige par un nouveau commit. Préciser au §4.3 que les six
  rubriques d'`AGENTS.md` §7 se rédigent dans `design.md`, et que la règle « la question posée au chat se suffit à elle-même » demeure.

### 3.5 Règles de gestion : « une information une fois » contre le miroir du manuel

- **Règle** : règle 2 (§1) ; `docs/product/business-rules.md` (§5).
- **Problème** : `AGENTS.md` §6.8 impose que toute décision fonctionnelle soit reportée **et** dans `ARCHITECTURE_ET_DECISIONS.md` §3
  **et** dans `MANUEL_ADMINISTRATEUR.md` (« miroir pour l'exploitant »). C'est une copie, interdite par la règle 2. L'une des deux règles
  doit céder ; comme la règle du miroir est de l'utilisateur, c'est à lui de le dire (Q6 au §10). Ma recommandation : un seul texte
  (`business-rules.md`), le manuel renvoie à lui avec un résumé d'une ligne par règle.

---

## 4. Ce qui cassera à l'usage

### 4.1 Les chemins portent l'état, et l'histoire d'un dossier déplacé ne se suit pas avec `git log`

- **Règles** : *« Aucun lien relatif … on écrit le chemin du fichier »* ; *« une image utile est rangée dans le dossier de l'issue et le
  corps cite son chemin »* (§4.4) ; déplacements `future/` → `present/` → `past/` (§4.1).
- **Problème** : le chemin `issues/future/0042/schema.png` contient l'état ; il devient faux à chaque déplacement, et `issue.md` ne doit
  pas être réécrit pour autant (ARGON, 2.1 : d'accord). J'ajoute : `git log --follow` ne suit qu'un **fichier**, jamais un dossier ;
  l'histoire complète d'une issue ne se reconstruit donc que par `git log --grep`, ce qui suppose (a) que **tous** les commits citent
  l'identifiant (règle 5 : oui) et (b) une forme de citation sans ambiguïté — `MCA-42` est aussi dans `MCA-420` : chercher avec une
  frontière de mot (`\bMCA-42\b`), et l'outil doit le faire pour l'utilisateur.
- **Recommandation** : dans une issue, citer ses propres fichiers par leur **nom seul** (`schema.png`, `design.md`) — exception explicite
  à « aucun lien relatif », réécrite par l'outil à l'export ; hors de l'issue, jamais de chemin `issues/<temps>/…`, seulement `MCA-n`
  (et `MCA-n/design.md` pour un document). Écrire les chemins de fichiers du dépôt **entre accents graves** : c'est ce qui permettra à
  l'outil de les reconnaître et de les transformer en liens permanents sur la forge.

### 4.2 Aucune relation entre issues

- **Problème** : rien ne dit comment écrire « bloquée par », « partie de », « remplace », « doublon de ». Or c'est le quotidien du projet :
  les fiches `D` bloquent des fiches `T` (le gabarit d'`AGENTS.md` §7 a une rubrique « tâches bloquées »), T86 avait trois parties.
  Côté forges, aucun mécanisme commun : Forgejo a des dépendances (API gratuite), GitLab réserve « bloque / bloqué par » aux offres
  Premium et Ultimate (vérifié, §11), GitHub n'a que des sous-issues. La règle 1 impose donc le **texte**.
- **Recommandation** : des lignes conventionnelles en tête de « Contexte », une par relation, toujours la même forme : `Bloquée par :
  MCA-12.` / `Partie de : MCA-9.` / `Remplace : MCA-3.` / `Doublon de : MCA-7.` (cette dernière dans « Résultat »). Le contrôle automatique
  (§4.8) vérifie que l'issue citée existe. L'outil de synchronisation pourra en faire des dépendances là où la forge le permet.

### 4.3 Étiquettes et jalons : il manque `decision` ; le titre d'un jalon n'est pas un bon identifiant

- **Problème** : `AGENTS.md` §6.0 : *« une décision absente de ce registre n'est pas prise »*. Après la reprise, le registre devient une
  vue **calculée** (règle 2) : la liste des issues de `past/` qui sont des décisions. Sans étiquette `decision`, cette vue est impossible.
  Jalons : *« une issue y renvoie par le titre »* (§4.6) ; renommer un jalon obligerait à réécrire des issues de `past/`, interdit (ARGON,
  4.4 : d'accord).
- **Recommandation** : ajouter `decision` (nature : « question tranchée par l'utilisateur ») au jeu initial ; pour les jalons, soit un
  champ `id` immuable en minuscules et tirets, soit — plus simple — la règle *« le titre d'un jalon ne change jamais ; un jalon mal
  nommé est fermé et un autre créé »*. Pas d'étiquette de priorité : la règle de gestion R1 (sécurité d'abord) et la parole de
  l'utilisateur suffisent à un projet à un seul agent.

### 4.4 Les messages de commit d'aujourd'hui ne conviennent pas à la règle 5

- **Mesure** : `git log --format=%s | awk '{print length}'` → première ligne : médiane **126** caractères, maximum **404** ; **315 des
  355** commits dépassent 72 caractères. 246 commits citent déjà un `Txx` ou `Dxx` : la discipline existe, pas la forme.
- **Problème** : la règle 5 fait des commits **la** source de l'histoire, et §4.1 en fera des commentaires sur la forge. Une première ligne
  de 300 caractères est illisible dans `git log --oneline`, dans l'interface d'une forge (tronquée) et dans un commentaire.
- **Recommandation** : première ligne `MCA-42 : <résultat en une phrase courte>` (≤ 72 caractères), ligne vide, puis le corps libre
  (preuves, accord cité, renvoi à `log.md`). Un commit peut citer plusieurs issues s'il les concerne toutes (le dire explicitement : la
  règle « un sujet = un commit » d'`AGENTS.md` n'interdit pas qu'un sujet touche deux issues).

### 4.5 Deux graphies d'un même identifiant

- **Problème** : le dossier s'appelle `0042`, la citation `MCA-42` (§4.2). Ce sont deux écritures de la même clé ; tout outil et tout
  lecteur doit convertir. Détail, mais la règle 2 parle de « clé de base de données » : une clé a une seule écriture.
- **Recommandation** : garder les deux (le zéro de tête sert au tri, le préfixe évite `#42`), mais l'écrire : *« `0042` et `MCA-42`
  désignent la même issue ; les zéros de tête ne font pas partie du numéro »*, et faire porter la conversion par l'outil.

### 4.6 Le coût d'une micro-modification et le « chemin direct »

- **Problème** : corriger une phrase d'un manuel sur ordre de l'utilisateur = créer une issue (commit), la décider (commit), la faire et la
  clore (commit) : trois commits et trois rituels pour une ligne. L'agent finira par contourner la règle, ou par la subir (ARGON, 4.5 :
  d'accord).
- **Recommandation** : écrire le **chemin direct** au §4.1 : quand la demande de l'utilisateur est déjà un ordre d'exécution qui ne demande
  ni recherche ni conception, l'issue naît **directement dans `past/`**, avec « Décision » (la demande citée) et « Résultat », dans le
  **même commit** que le travail. Les quatre étapes de la règle n° 3 restent la norme pour tout ce qui n'est pas un ordre direct.

### 4.7 « Un paragraphe = une seule ligne » : à faire porter par l'outil, pas par les fichiers

- **Problème** : des lignes de 400 à 1 500 caractères rendent `git diff` illisible (un mot changé = tout le paragraphe en rouge et vert)
  alors que la relecture de `git diff --stat` est un garde-fou d'`AGENTS.md`. Toute la documentation actuelle est pliée vers 130
  colonnes : la règle imposerait de tout reformater. La raison invoquée (rendu différent d'un retour simple) n'est vraie que pour le
  **corps envoyé à l'API** ; or c'est l'outil qui l'enverra.
- **Recommandation** : les fichiers restent pliés (≤ 130 colonnes, comme aujourd'hui) ; l'outil **déplie** les paragraphes à l'export
  (joindre les lignes consécutives d'un même paragraphe). Garder l'interdiction de couper une **liste** ou un **tableau**, qui eux ne se
  déplient pas sans ambiguïté.

### 4.8 Quinze règles vérifiables par une machine, aucune vérifiée — une régression par rapport à `RULES.md`

- **Règle** : *« Une règle qui ne souffre aucune exception devient un contrôle automatique … plutôt qu'une phrase de plus »* (§7).
- **Problème** : le document ne s'applique pas sa propre règle. `legacy/RULES.md` §10 listait les contrôles à écrire dans
  `test_repo_hygiene.sh` ; `PROJECT_RULES.md` a perdu cette liste. Or presque tout ici est mécaniquement vérifiable : racine fermée ;
  majuscules ; noms en minuscules et tirets ; aucun dossier vide ; numéro unique sur les trois dossiers et sans trou réutilisé ;
  `issue.md` présent, en-tête valide, `labels` ⊂ `labels.yaml`, `milestone` ∈ `milestones.yaml` ; titre ≤ 255, corps ≤ 65 536 ; ni `#n`,
  ni `@nom`, ni chemin `issues/<temps>/` ; relations (§4.2) qui citent une issue existante ; `awaiting-approval` seulement dans
  `future/` ; `## Résultat` présent dans `past/` et absent ailleurs ; `AGENTS.md` sous ses limites (§5.3). Sans cela, la règle 2 (« ce qui
  se calcule ne s'écrit pas à la main ») est une pétition de principe : qui calcule la liste des `awaiting-approval`, le prochain numéro,
  le kanban ?
- **Recommandation** : livrer **avec la reprise**, pas « plus tard » : (1) un outil local minuscule, `bin/issues` ou équivalent, avec
  `new` (prochain numéro, dossier, gabarit), `list` (numéro, colonne, titre, étiquettes — la réponse aux « dossiers muets » d'ARGON 4.1),
  `move` (déplacement + gabarit de message de commit), `show`, `find T89` (retrouver une ancienne référence), `check` (la liste ci-dessus,
  en moins d'une seconde) ; (2) `check` appelé par `check_all.sh`. L'outil de **synchronisation** avec les forges, lui, peut rester le
  projet ultérieur de la règle 6. Nuance avec « documentation seule : aucun contrôle » : `check` n'est pas le contrôle complet, il dure
  une seconde et ne regarde que la **forme** des issues ; l'agent le lance avant de commiter une issue, et c'est tout.

---

## 5. Affirmations factuelles à corriger ou à nuancer

### 5.1 `.agents/skills/` n'est pas lu par Claude Code

- **Règle** : `.agents/skills/` dans l'arborescence (§3) et *« une procédure répétable par dossier `.agents/skills/<nom>/SKILL.md` »* (§7).
- **Fait** (documentation officielle de Claude Code, page « memory », §11) : *« Not read: `AGENTS.local.md`, `AGENTS.override.md`, or
  anything under a `.agents/` directory »*. La page « skills » liste les emplacements de projet : `.claude/skills/<skill-name>/SKILL.md`
  (et les `.claude/skills/` des dossiers parents) ; ni `.agents/skills/` ni un `skills/` à la racine n'y figurent. `.agents/skills/` est
  la convention de Codex (OpenAI), pas de Claude Code.
- **État du dépôt** : `.agents/skills/` et `.gemini/skills/` existent, **vides**, depuis le 21/10 (deux dossiers « au cas où », interdits
  par §3) ; un `skills/system/run-workflow/SKILL.md` non suivi est apparu à la racine le 30/10 à 10 h 44 (vraisemblablement déposé par
  l'outillage de l'agent : à vérifier avant de le supprimer ou de l'ignorer).
- **Recommandation** : emplacement canonique **`.claude/skills/`** (le seul lu par l'agent qui travaille ici). Si un second agent (Codex)
  est réellement utilisé un jour, `.agents/skills` devient un **lien symbolique interne** vers `.claude/skills` (un lien à l'intérieur du
  projet n'est pas un « lien sortant » au sens d'`AGENTS.md` §1), à vérifier à la mise en place. Supprimer les dossiers vides.
  Décision pour l'utilisateur : Q2 au §10.

### 5.2 `CLAUDE.local.md` : exact, mais il existe un réglage

- **Règle** : *« Jamais de `CLAUDE.local.md` : sa seule présence empêche Claude Code de lire `AGENTS.md` »* (§6).
- **Fait** : exact par défaut (*« adding one … stops Claude from reading `AGENTS.md` for you »*), et la même page donne le remède :
  régler **Project instructions** sur `claude-md-and-agents-md`. La règle peut rester (plus simple de ne pas créer le fichier), en citant
  le remède pour le jour où quelqu'un en aura besoin. Deux leviers de la même page, que le document ignore et qui servent son objectif
  « `AGENTS.md` < 200 lignes » : les fichiers **`.claude/rules/*.md`** se chargent *à côté* d'`AGENTS.md` et peuvent être **limités à des
  chemins** (`paths:`), donc une règle qui ne concerne que les scripts du cluster ou que les quatre `.md` lus par le code n'a pas à
  occuper `AGENTS.md` à chaque session ; et **`/doctor prompt-audit`** cherche les contradictions et les références mortes entre
  `AGENTS.md`, les skills et les règles — un contrôle périodique tout trouvé pour la règle « consistance » (§7).

### 5.3 `AGENTS.md` « moins de 200 lignes » : la mesure est contournée

- **Mesure** : `wc -l -c -w AGENTS.md` → **241** lignes, **37 187** octets, **5 203** mots ; ligne la plus longue : **1 480** caractères.
- **Problème** : compter les lignes pousse à écrire des paragraphes d'une ligne ; le fichier est déjà hors limite **et** quatre fois plus
  gros qu'un fichier de 200 lignes normales. La recommandation d'Anthropic (*« target under 200 lines … Longer files consume more
  context and reduce adherence »*) vise le volume, pas le nombre de retours chariot ; Claude Code affiche d'ailleurs un avertissement au
  démarrage quand la longueur recommandée est dépassée.
- **Recommandation** : « moins de 200 lignes **et** moins de 15 Ko » (ARGON propose la même chose), et surtout dire **où va ce qui en
  sort** : les règles liées à des fichiers → `.claude/rules/` avec `paths:` ; les procédures (bloc santé du cluster, cycle court, commit et
  push) → skills ; les récits d'incidents datés (28/10, 30/10) → un document d'explication dans `docs/` (« pourquoi ces règles »), lié
  depuis `AGENTS.md`. **Réserve** : ces récits sont les mots de l'utilisateur, qu'il a demandé d'inscrire dans `AGENTS.md` ; seul lui peut
  autoriser à les déplacer (Q3 au §10).

### 5.4 La racine « liste fermée » oublie ce que les outils imposent

- **Règle** : *« La racine est une liste fermée : rien d'autre que ce qui figure ci-dessus »* (§3).
- **Problème** : manquent à la liste des fichiers que les outils exigent à la racine : `.gitignore`, `.shellcheckrc` (lu par shellcheck
  depuis le dossier du script et ses parents), `requirements-console.txt`, `.mca-etat.json` (écrit par `platform_mca.sh`, ignoré),
  `.test-tmp/`, `.venv-console/`, `__pycache__/`, `.zed/` ; et, le jour où le dépôt est sur une forge, `.github/`, `.gitlab/`, `.gitea/`
  ou `.forgejo/` (gabarits d'issue, CI). Le §6 a une clause « exceptions imposées par les outils » pour les dossiers ; le §3 n'en a pas.
  Quant à `.claude/` (« règles imposées par la machine »), il ne contient aujourd'hui **que** des fichiers personnels ou de session
  (`settings.local.json`, `worktrees/`, `scheduled_tasks.lock`), ignorés par la configuration git **de la machine** (`~/.config/git/ignore`,
  `.git/info/exclude`), pas par le `.gitignore` du projet : sur une autre machine, ils apparaîtraient comme non suivis.
- **Recommandation** : ajouter au §3 la clause d'exception et la liste des fichiers d'outils admis ; dire ce qui, dans `.claude/`, est
  **commité** (`settings.json`, `rules/`, `skills/`) et ce qui est **ignoré** (`settings.local.json`, `worktrees/`, `*.lock`, …), et le
  mettre dans le `.gitignore` du projet.

### 5.5 « Le seul README » et « majuscules : liste fermée » : déjà faux à cause des dépôts embarqués

- **Mesure** : `git ls-files mca | grep -E '(^|/)[A-Z]'` → cinq `README.md` sous `mca/gitops/`, deux sous `mca/recette/`,
  `Dockerfile` dans `demo-app/` et `recette/*/`, cinq `Dockerfile.*` dans `build/`, `API_TEXTUAL.md` dans `console/`.
- **Problème** : ce ne sont pas des écarts : `gitops/`, `demo-app/`, `recette/<nom>/` sont le **contenu d'autres dépôts**, poussés dans
  Forgejo par le Day-0 ou par la recette ; un dépôt d'application a son `README.md` et son `Dockerfile`. La règle, lue à la lettre, les
  interdit.
- **Recommandation** : une phrase au §6 : *« Le contenu des dépôts embarqués (`gitops/`, `demo-app/`, `recette/<nom>/`) et les fichiers
  dont le nom est imposé par un outil (`Dockerfile`, `Chart.yaml`…) suivent leurs propres conventions »*. `README.md` « le seul » devient
  « le seul **à la racine** ».

### 5.6 Limites d'Agent Skills non citées

- La spécification (§11) impose : `name` ≤ 64 caractères, minuscules, chiffres et tirets, sans tiret double, **égal au nom du dossier** ;
  `description` obligatoire, ≤ 1 024 caractères ; corps conseillé < 500 lignes ; fichiers référencés à un niveau de profondeur. Le §7 n'en
  cite que deux ; ajouter les autres, ou simplement renvoyer à la spécification et à `skills-ref validate`.

---

## 6. Ce à quoi on n'a pas pensé

### 6.1 Une faille non corrigée décrite dans une issue = divulgation, si le dépôt devient public

- Le projet traite de sécurité (étiquette `security`, PR de faille, R1). Une issue `future/` qui décrit une faille **non corrigée** de la
  plateforme, commitée et poussée, est publique dès que le dépôt l'est — et l'outil de synchronisation la publierait sur la forge. Les
  forges n'offrent rien de commun : GitLab a les issues confidentielles (gratuit), GitHub n'a que les avis de sécurité (hors issues),
  Forgejo rien. La règle 1 interdit donc de compter sur une confidentialité de forge. Aujourd'hui `origin` est un dépôt local : le risque
  est nul ; il faut une règle **avant** toute publication : *« une faille non corrigée n'est décrite que par un renvoi (`MCA-n`,
  « sécurité, détail hors dépôt ») tant que le dépôt peut être public »*, ou la décision explicite que le dépôt reste privé.

### 6.2 Les secrets dans le contenu des issues

- `research.md` et `log.md` contiendront des sorties de commandes. `test_repo_hygiene.sh` ne regarde que **les noms et la taille** des
  fichiers (constat d'`AGENTS.md` §3) : un jeton collé dans un `log.md` passerait. Recommandation : étendre le contrôle d'hygiène à une
  recherche de motifs dans `issues/` et `docs/` (jetons, `password=`, clés privées, longues chaînes base64), en plus de l'interdiction déjà
  écrite. Le contrôle de forme `check` (§4.8) est l'endroit naturel.

### 6.3 Le sens de la synchronisation et l'emplacement de la correspondance : à fixer maintenant

- Le document renvoie l'outil à plus tard (règle 6), mais deux choix **conditionnent déjà le format** : (a) **le dépôt est la source de
  vérité, la forge une vue** — ou bien les commentaires écrits sur la forge reviennent-ils dans le dépôt ? Si oui, où (un `comments.md`
  par issue ?) ; si non, le dire, car cela interdit de prendre des décisions sur la forge ; (b) *« l'outil tiendra la correspondance
  [des numéros], hors des issues »* (§4.2) : hors des issues mais **où** ? Dans `.local/`, elle est perdue au changement de machine ;
  versionnée (`issues/sync/<forge>.yaml`, écrite par l'outil seul), elle survit. Recommandation : (a) le dépôt est la vérité, la forge une
  vue, les commentaires de forge ne reviennent pas ; (b) correspondance versionnée.

### 6.4 Le premier terrain d'essai de la synchronisation : le Forgejo du projet

- Le projet fait tourner un Forgejo (`forgejo.local`, cluster de test). C'est un banc d'essai gratuit et hors ligne pour la future
  synchronisation, avec une contrainte à prévoir : `reset platform` l'efface, donc la correspondance des numéros doit être
  **reconstructible** (retrouver l'issue de la forge par `MCA-n` dans son corps), pas seulement stockée.

### 6.5 `legacy/` contre « l'histoire, c'est git »

- La règle 5 dit que l'histoire est dans git ; le §3 dit qu'*« un fichier remplacé n'est jamais supprimé : il va dans `legacy/` »*. Les deux
  ensemble font grossir `legacy/` (39 fichiers aujourd'hui) avec des copies que git possède déjà. `legacy/` a un vrai usage : ce qu'un
  agent peut encore avoir besoin de **lire** sans archéologie git (anciens plans cités par le code, revues). Recommandation : écrire le
  critère (*« `legacy/` garde ce qu'on cite encore ; le reste est dans git »*), tenir `legacy/README.md` (il existe) comme index, et
  prévoir, après la reprise, un élagage **sur décision de l'utilisateur** (`AGENTS.md` : ne rien supprimer sans demande). Homonymes
  successifs : ARGON (4.6) propose un sous-dossier par chemin d'origine ou par date ; d'accord.

### 6.6 La période transitoire (§0) n'est pas réglée

- §0 : les règles de nommage (§6) *« s'appliquent dès maintenant … pour tout fichier nouveau ou modifié »*. Lu à la lettre, la prochaine
  retouche de `MANUEL_ADMINISTRATEUR.md` oblige à le renommer en minuscules — avant la reprise, hors plan, en cassant les liens.
  Et quand l'utilisateur demande un fichier par son nom (celui-ci, celui d'ARGON), où va-t-il ? Recommandation : *« jusqu'à la reprise,
  le nommage ne s'applique qu'aux fichiers **nouveaux** ; un fichier demandé par l'utilisateur sous un nom donné est créé sous ce nom et la
  reprise le range (les avis de modèles deviennent `review-<modèle>.md` dans l'issue concernée) »*.

### 6.7 `docs/` par public contre Diátaxis

- §7 interdit de mélanger tutoriel, guide pratique, référence et explication ; §5 range les manuels **par public** (`administrator/`,
  `developer/`). Les deux sont compatibles, mais les manuels actuels mélangent les quatre natures (le manuel administrateur contient des
  procédures, une référence et un miroir des règles de gestion). Dire explicitement que chaque dossier de public contient des fichiers
  **d'une seule nature** (`how-to-…`, `reference-…`), sinon la reprise reproduira le mélange.

### 6.8 Petits points

- **Ordre dans `present/`** : rien ne dit l'ordre de passage quand plusieurs issues sont décidées. R1 (sécurité d'abord) puis la parole
  de l'utilisateur, écrite dans « Décision » si elle fixe un ordre ; pas d'autre mécanisme.
- **Dates** : « jamais de date dans `issue.md` » est tenable parce que l'échéance d'un jalon et la date d'un commit existent ; le dire,
  pour qu'on ne cherche pas à en remettre.
- **Numéros concurrents** : deux agents créant une issue en même temps prendraient le même numéro. Un seul agent, une seule branche :
  risque faible ; `new` doit tout de même calculer le maximum sur les **trois** dossiers.
- **Gabarits de forge** : les forges lisent leurs gabarits d'issue dans `.github/ISSUE_TEMPLATE/`, `.gitlab/issue_templates/`,
  `.gitea/`/`.forgejo/` ; `issues/template.md` n'en est pas un. Sans importance tant qu'on crée les issues dans le dépôt.

---

## 7. La reprise (§9) et le déménagement (§3) : deux chantiers à séparer

### 7.1 La reprise documentaire : volume réel et numérotation

- **Volume** : `PLAN_AND_REVIEW.md` (1 399 lignes) contient 93 identifiants `T` distincts (jusqu'à T94) ; le registre compte 28 décisions
  (D01 à D31) ; `legacy/MCA_review.md` porte les séries A, B, C, F, G, que le §9 ne mentionne pas ; 64 constats de l'audit du 28/10
  *« pas encore en fiches »* (`PLAN_AND_REVIEW.md` l. 23) et les choix de `CHOIX_A_REVOIR.md` attendent. Soit **environ 200 issues** à
  créer, dont les trois quarts dans `past/`.
- **Numérotation chronologique** : *« comme si elle avait toujours existé »* (§9) suppose de dater la création de 200 fiches créées par
  lots le même jour. ARGON (5.1) parle de mirage ; je propose une règle **déterministe et peu coûteuse** : l'ordre du **premier commit qui
  cite l'ancien identifiant** (`git log --reverse --grep='\bT42\b'`), à égalité l'ancien numéro ; les séries A–G restent dans `legacy/`
  (déjà archivées, antérieures au suivi actuel) ; les 64 constats sont **regroupés par thème** (une issue par groupe de constats mineurs,
  une par constat majeur), sinon `future/` naît avec 64 dossiers de trois lignes.
- **Génération** : les issues de `past/` se génèrent par script depuis les fiches existantes (en-tête, Contexte = objectif, Attendu =
  critères, Résultat = ce que dit le journal), relues sur un échantillon ; l'effort humain va aux issues vivantes et à `docs/`. Les `Txx.md`
  isolés (`T89.md`) deviennent `design.md`. `CONSOLE_UAT_REVIEW.md` (revue de l'utilisateur) : la **déplacer et la renommer** est-il
  « la modifier » ? À lui de le dire (Q4 au §10 l'inclut).
- **Retrouver l'ancien** : 246 commits et des commentaires de tests citent `Txx`/`Dxx` ; `find T89` (§4.8) remplace la table que la règle 2
  interdit d'écrire à la main.

### 7.2 Le déménagement du code : l'opération la plus risquée, sans aucune règle, et sans lien avec les issues

- **Mesures** : `grep -c 'mca/' *.sh *.py` → **128** références (dont `mca_core.py` : 26, Day-0 : 15, tests de recette : 12) ; **5**
  tests ou scripts `source` un script de production (`test_day0_generation.sh`, `test_mac_hosts.sh`, `test_download_script_helpers.sh`,
  `test_recette_helpers.sh`, `acceptance_mca.sh`) ; **14** fichiers lisent `mca.env` ou le fichier de secrets, **15** citent
  `offline-images/` ou les dumps ; `check_all.sh:30-40` liste les scripts et modules par chemin ; la console calcule la racine « trois
  dossiers au-dessus » (`mca/console/manuel.py:12-13`, `scenario.py:18`) et lirait `code/ALL_COMMANDS.md` après le déplacement ;
  `test_controleur_doc.py:15` et `test_console_ui.py:53,314` attendent les quatre `.md` à la racine ; la carte des tests est à refaire ; et
  tout changement sous `mca/` n'est prouvé qu'après **reconstruction des images (10 à 60 min) puis Day-0 (≈ 15 min)**.
- **Problème** : §3 décrit la cible, §9 ne parle que des documents, §0 renvoie à un plan « sur accord ». Rien ne dit **pourquoi** déplacer
  le code (le système d'issues n'en a pas besoin), ni **ce qui le prouve**. `legacy/RULES.md` §11.2 disait explicitement *« le déplacement
  des commandes d'entrée `*.sh` vers un sous-dossier n'est pas proposé »* ; `PROJECT_RULES.md` l'impose (`bin/`) sans dire ce qui a changé.
- **Recommandation** : en faire une **décision séparée** (Q4 au §10) avec trois options : **A** ne rien déplacer du code ni des scripts
  (`issues/` et `docs/` suffisent à l'objectif ; les points d'entrée à la racine sont l'usage courant) ; **B** déplacer plus tard, en trois
  lots prouvés chacun (ARGON 2.4 : documents non lus par le code ; les quatre `.md` lus par le code ; `bin/`, `code/`, `config/`,
  `.local/`), chaque lot avec contrôle complet, `--verify` et, pour le dernier, reconstruction et Day-0 ; **C** tout faire avec la reprise
  (à éviter). Je recommande **A maintenant**, B seulement si une raison fonctionnelle apparaît.

---

## 8. Convergences et divergences avec `PROJECT_RULES_ARGON.md`

| Sujet | ARGON | Ici |
|---|---|---|
| Chemins qui portent l'état | 2.1 : nom local ou `MCA-n/fichier` | D'accord ; ajout : `git log --follow` ne suit pas un dossier, frontière de mot `\bMCA-42\b`, chemins entre accents graves pour l'outil |
| Préservation de l'historique au déplacement | 2.2 : ne pas réécrire `issue.md` dans le commit du `git mv` | D'accord ; la section « Décision » (§3.4) se rédige **avant** le déplacement, dans `future/`, ce qui règle la question |
| `research/design/plan` sur la forge | 2.3 : un commentaire par fichier | D'accord sur le principe ; à décider avec le sens de la synchronisation (§6.3) |
| Déménagement en trois lots | 2.4 | D'accord sur les lots ; je recommande de **ne pas** déplacer le code (§7.2, option A) |
| Preuves d'exécution | §3 : `verification.md` ou commit | `log.md` par ajout, dans l'issue (§3.2), lié depuis le commit de clôture |
| Étiquette `in-progress` | 4.2 : la créer | **Divergence** : non, sauf si l'utilisateur veut une colonne « Doing » sur la forge (§3.3, Q5) |
| Étiquette `abandoned` | 4.2 : la créer | **Divergence** : section « Résultat » (texte, universel) plutôt qu'une étiquette (§3.3) |
| Jalons par titre | 4.4 : champ `id` | D'accord, ou « un titre de jalon ne change jamais » (§4.3) |
| Micro-modifications | 4.5 : chemin direct | D'accord (§4.6) |
| `AGENTS.md` en octets | §3 : < 15 Ko | D'accord ; ajout : `.claude/rules/` avec `paths:`, `/doctor prompt-audit`, réserve sur les mots de l'utilisateur (§5.3) |
| Skills | §3 : « à vérifier » | **Vérifié** : `.agents/` n'est pas lu par Claude Code (§5.1) |
| Non traité par ARGON | — | Contradiction avec la règle n° 3 (§3.1) ; règle 4 contredite par le texte (§3.3) ; décision dans le seul commit (§3.4) ; miroir des règles de gestion (§3.5) ; relations entre issues (§4.2) ; étiquette `decision` (§4.3) ; forme des commits (§4.4) ; contrôle automatique perdu depuis `RULES.md` (§4.8) ; racine et `.claude/` (§5.4) ; dépôts embarqués (§5.5) ; divulgation (§6.1) ; secrets (§6.2) ; sens de la synchronisation (§6.3) ; banc d'essai Forgejo (§6.4) ; `legacy/` (§6.5) ; transition (§6.6) |

---

## 9. Amendements proposés, par priorité

| Priorité | Section | Amendement | Coût |
|---|---|---|---|
| **P1** | §4.1 + `AGENTS.md` §1 | Dire si la création d'une issue (et son commit) est pré-autorisée ; sinon créer sans commiter (§3.1) | texte |
| **P1** | §1 règle 5, §4.3 + `AGENTS.md` §6.4 | `log.md` facultatif par issue, ajout seulement, pendant `present/` (§3.2) | texte |
| **P1** | §1 règle 4, §4.3 | Reformuler « colonne = dossier » ; `## Décision` au passage en `present/` ; `## Résultat` à la clôture ; cases cochées à la clôture (§3.3, §3.4) | texte + gabarit |
| **P1** | §3, §7 | `.claude/skills/` à la place de `.agents/skills/` ; supprimer les dossiers vides ; régler le sort de `skills/` (§5.1) | texte + ménage |
| **P1** | §0, §9 | Séparer la reprise documentaire du déménagement du code ; décision à part pour ce dernier (§7.2) | texte |
| **P2** | §7 → nouveau §« Contrôles » | Rétablir la liste des contrôles automatiques de `RULES.md` §10, étendue aux issues ; outil local `new/list/move/show/find/check` livré avec la reprise (§4.8) | ~1 jour d'agent |
| **P2** | §4.4 | Nom seul pour les fichiers de l'issue ; chemins entre accents graves ; fichiers pliés, dépliage par l'outil (§4.1, §4.7) | texte |
| **P2** | §4.3 | Relations en lignes conventionnelles : `Bloquée par`, `Partie de`, `Remplace`, `Doublon de` (§4.2) | texte |
| **P2** | §4.5, §4.6 | Étiquette `decision` ; titre de jalon immuable ou `id` (§4.3) | texte |
| **P2** | §1 règle 5 | Forme des commits : `MCA-n : résultat` ≤ 72 caractères, corps libre (§4.4) | texte |
| **P2** | §3, §6 | Exceptions imposées par les outils ; contenu des dépôts embarqués ; fichiers commités / ignorés de `.claude/` (§5.4, §5.5) | texte + `.gitignore` |
| **P2** | nouveau | Faille non corrigée et dépôt public ; recherche de secrets dans `issues/` et `docs/` (§6.1, §6.2) | texte + contrôle |
| **P2** | §1 règle 6, §4.2 | Dépôt = vérité, forge = vue ; correspondance des numéros versionnée (§6.3) | texte |
| **P3** | §4.1 | Chemin direct pour un ordre immédiat (§4.6) | texte |
| **P3** | §0 | Période transitoire : nommage pour les fichiers nouveaux seulement ; fichiers demandés par l'utilisateur (§6.6) | texte |
| **P3** | §6, §7 | « 200 lignes et 15 Ko » ; `.claude/rules/` avec `paths:` ; `/doctor prompt-audit` périodique ; limites d'Agent Skills (§5.2, §5.3, §5.6) | texte |
| **P3** | §3, §5 | Critère de `legacy/` et élagage sur décision ; une nature par fichier dans chaque dossier de public (§6.5, §6.7) | texte |
| **P3** | §9 | Ordre de numérotation par premier commit ; séries A–G hors reprise ; constats groupés ; génération par script (§7.1) | texte, puis script |

---

## 10. Questions qui n'appartiennent qu'à l'utilisateur

Chaque question se suffit à elle-même ; sans réponse, c'est l'état « par défaut » indiqué qui s'applique.

**Q1 — Un agent peut-il créer une issue dans `future/` et la commiter sans vous le demander ?** Aujourd'hui, la règle n° 3
d'`AGENTS.md` l'interdit (créer et commiter sont de l'exécution) et `PROJECT_RULES.md` §4.1 le permet (« librement »). *Option A* :
oui, c'est la façon convenue de prendre note ; vous voyez chaque idée dans git, elle est triée plus tard. *Option B* : l'agent crée le
dossier sans commiter et attend votre accord ; rien n'arrive dans git sans vous, mais une idée notée en fin de session peut rester hors
de git. *Par défaut* : B, par prudence, et la règle 3 du document (« toute demande devient une issue ») restera souvent lettre morte.
*Recommandation* : A.

**Q2 — Où vont les procédures des agents (skills) ?** Claude Code lit `.claude/skills/` et rien sous `.agents/`. *Option A* :
`.claude/skills/` seul. *Option B* : `.claude/skills/` plus un lien symbolique `.agents/skills` pour un second outil (Codex), le jour où
il sert. *Par défaut* : le document garde `.agents/skills/`, et les procédures ne seront jamais chargées. *Recommandation* : A, B si un
second agent est réellement utilisé.

**Q3 — Peut-on sortir d'`AGENTS.md` vos récits d'incidents (28/10, 30/10) pour les mettre dans un document « pourquoi ces règles »,
lié depuis `AGENTS.md` ?** Les règles elles-mêmes restent ; seuls les récits bougent. *Si oui* : `AGENTS.md` peut passer sous 200
lignes et 15 Ko ; les récits restent lisibles, à un clic. *Si non* : les limites du §7 devront être relevées, ou d'autres passages
sortir à leur place. *Par défaut* : rien ne bouge. *Recommandation* : oui.

**Q4 — Faut-il déplacer le code et les scripts (`bin/`, `code/`, `config/`, `.local/`), et quand ?** *Option A* : ne pas les déplacer ;
seuls `issues/` et `docs/` sont créés (zéro risque sur la plateforme, l'objectif « suivi du travail » est atteint). *Option B* : les
déplacer plus tard, en trois lots prouvés chacun (contrôle complet, `--verify`, reconstruction des images et Day-0 pour le dernier :
plusieurs heures d'agent et de machine, un risque de régression à chaque lot). *Option C* : tout faire avec la reprise (le plus risqué).
Cette question inclut : déplacer et renommer `CONSOLE_UAT_REVIEW.md`, votre revue, est-il acceptable (le contenu ne changerait pas) ?
*Par défaut* : le document impose B ou C sans le dire. *Recommandation* : A maintenant.

**Q5 — Voulez-vous distinguer « à faire » et « en cours » dans `present/` (une colonne « Doing » sur la forge) ?** *Si oui* : une étiquette
`in-progress`, posée sur une issue au plus — l'état s'écrit alors à deux endroits, et quelqu'un doit la retirer. *Si non* : `present/`
= décidé ; l'issue en cours est celle des derniers commits et du `log.md` ouvert. *Par défaut* : non. *Recommandation* : non.

**Q6 — Les règles de gestion doivent-elles rester écrites à deux endroits (référence et manuel administrateur), comme vous l'avez
demandé, ou à un seul ?** *Un seul* (`docs/product/business-rules.md`, le manuel renvoie avec une ligne de résumé par règle) : plus de
risque de divergence entre les deux textes, mais l'exploitant doit suivre un lien. *Deux* : confort de lecture, et la règle 2 du document
admet une exception écrite. *Par défaut* : la contradiction reste. *Recommandation* : un seul.

---

## 11. Sources vérifiées

| Sujet | Source | Ce qui a été lu |
|---|---|---|
| `AGENTS.md`, `CLAUDE.local.md`, `.agents/`, 200 lignes, `.claude/rules/`, `/doctor prompt-audit` | Claude Code, [How Claude remembers your project](https://code.claude.com/docs/en/memory) | *« Not read: `AGENTS.local.md`, `AGENTS.override.md`, or anything under a `.agents/` directory »* ; *« Because `CLAUDE.local.md` counts, adding one … stops Claude from reading `AGENTS.md` for you. To keep your `CLAUDE.local.md` and still have Claude read `AGENTS.md`, set Project instructions to `claude-md-and-agents-md` »* ; *« target under 200 lines per CLAUDE.md file »* ; *« Don't count, and keep loading alongside `AGENTS.md`: … `.claude/rules/` files »* ; *« Rules can be scoped to specific files using YAML frontmatter with the `paths` field »* ; *« the audit covers your CLAUDE.md, CLAUDE.local.md, and AGENTS.md files, plus the rules, skills… »* ; *« To block an action regardless of what Claude decides, use a PreToolUse hook »* |
| Emplacement des skills | Claude Code, [Skills](https://code.claude.com/docs/en/skills) | Emplacement de projet : `.claude/skills/<skill-name>/SKILL.md` (et dossiers parents) ; `.agents/skills/` et `skills/` à la racine ne figurent pas ; *« Keep SKILL.md under 500 lines »* |
| Format d'un skill | [Agent Skills — Specification](https://agentskills.io/specification) | `name` : *« Max 64 characters. Lowercase letters, numbers, and hyphens only … Must match the parent directory name »* ; `description` : *« Max 1024 characters. Non-empty »* ; *« Keep your main SKILL.md under 500 lines »* |
| Liens « bloque / bloqué par » | GitLab, [Linked issues](https://docs.gitlab.com/user/project/issues/related_issues/) | Page : *« Tier: Free, Premium, Ultimate »* ; section « Blocking issues » : *« Tier: Premium, Ultimate »* |
| Markdown de Forgejo | Codeberg, [Introduction to Markdown](https://docs.codeberg.org/markdown/introduction-to-markdown/) | Notes de bas de page `[^name]`, *« Forgejo can render Mermaid diagrams in issues, pull requests and comments »*, cases `- [ ]` ; formules, encadrés et sections repliables non mentionnés |
| Mesures locales | ce dépôt, 30/10/2026 | `wc -l -c -w AGENTS.md` ; `git log --format=%s \| awk '{print length}'` ; `grep -c 'mca/' *.sh *.py` ; `grep -nE '^\s*(source\|\.) ' *.sh` ; `git ls-files mca \| grep -E '(^\|/)[A-Z]'` ; `git check-ignore -v .claude/settings.local.json` ; `ls -la .agents .gemini skills` |
