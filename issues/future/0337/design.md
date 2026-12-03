# Tout effacer en une commande : conception et questions ouvertes

Ce document décrit ce que fera `bin/reset_mca.sh all` (tout effacer : la plateforme, puis le dossier du projet), et les deux questions à trancher avant de le réaliser : un choix fait par l'agent qui l'a conçu (question 12), et sa place dans la console (question 10).

---

## 1. Ce qui est décidé

- **Décision 9.2** (utilisateur, 01/11/2026, MCA-335) : garder une commande qui efface tout. *« 9.2 on garde cette décision, mais on ne la teste pas. Ça va prendre trop de temps et je n'ai pas le temps. Ce qui n'empêche pas de tout bien faire pour que le jour où on veut tester tout soit en place. »*
- **Précision** (utilisateur, 01/11/2026, fil d'MCA-313) : *« on garde rien si on efface tout on efface tout … pas l'ordinateur mais tout ce qui concerne le projet le dossier du projet en fait ce qui est supprimé c'est le dossier du projet. Par contre comme je te l'ai dit on ne va pas le tester. … Elle existe j'y reviendrai plus tard, mais on ne la teste pas. »*
- **Sortie d'MCA-313** (utilisateur, 01/11/2026) : *« "reset_mca.sh all désinstalle la plateforme, puis efface le dossier du projet en entier," cette partie de suppression total devient maintenant un autre ticket futur. Tu noteras l'arbitrage qui a été fait automatiquement et qui sera à revoir par un humain »* : c'est cette issue ; l'arbitrage est la question 12 (§3).
- **Ce que l'agent a compris par « on ne teste pas »** (message du 01/11/2026 à l'utilisateur) : la commande n'est jamais lancée en vrai ; les tests automatiques sur des dossiers jetables restent, parce que les règles du projet les rendent obligatoires, et un test témoin vérifie que le vrai dépôt n'a pas bougé. L'agent avait ajouté : *« Si vous ne voulez pas non plus de ces tests automatiques, dites-le. »* L'utilisateur n'a pas répondu sur ce point.

## 2. Ce que fera la commande

1. **Avant toute question, sans rien changer** : vérifier que le dossier est bien celui du projet (racine d'un dépôt git qui contient `AGENTS.md` et `bin/reset_mca.sh`, jamais `/` ni le dossier personnel) et, selon la question 12, qu'aucun travail non sauvegardé ne s'y trouve.
2. Annoncer ce qui sera effacé, puis demander de taper le nom du cluster (sans terminal : `CONFIRM_RESET=<nom du cluster>`).
3. Désinstaller la plateforme : `bin/teardown_mca.sh --purge-images` (cluster, images de MCA du moteur `container`, lignes de `/etc/hosts`, contextes, jetons, fichier de mots de passe et fichier de clé d'oMLX de MCA ; « Ce qui reste » s'affiche).
4. **Seulement si la désinstallation a réussi** : effacer le dossier du projet en entier (code, `config/`, `.local/` : mots de passe, sauvegardes de Forgejo, cache d'images, téléchargements, console). Rien n'est gardé.
5. Dire comment réinstaller : `git clone <adresse de origin> <dossier>`, puis `bin/setup_mca.sh`.

Ce qu'elle ne touche pas (« pas l'ordinateur ») : Homebrew et ses outils, `container`, `kiac`, oMLX et ses données, tout ce qui est hors du dossier du projet. Elle ne réinstalle rien. Le plan détaillé, tests compris, est dans `plan.md`.

---

## 3. Question 12 : avant de tout effacer, refuser tant que du travail non sauvegardé se trouve dans le dossier ?

C'est le choix que l'agent de conception (Opus 5.5) a fait seul, le 01/11/2026, en écrivant le plan pour MCA-313 ; l'utilisateur ne l'avait pas demandé. Il l'a annoncé ainsi : *« Un choix que j'ai fait : avant toute question, la commande refuse s'il reste dans le dossier du travail non commité, non poussé ou mis de côté. Un « tout effacer » ne doit pas perdre un travail qui n'existe que là. »* L'utilisateur demande qu'un humain le revoie.

### Situation actuelle
- **Rien n'est codé.** Sur la branche d'MCA-313, `bin/reset_mca.sh all` est refusé (code 2, `bin/reset_mca.sh:85-88`). Sur `main`, l'ancienne version (`niveau_tout`) désinstalle puis efface le cache d'images, sans regarder le dossier ; elle disparaîtra à la fusion d'MCA-313.
- **Ce que le plan prévoit** (`plan.md` §2, point 1 et point 5) : avant même de demander le nom du cluster, la commande regarde trois choses et refuse (code 1) s'il en trouve une, en listant chaque élément :
  - un fichier modifié, ou nouveau, que git n'a pas enregistré (« non commité ») ;
  - un enregistrement fait sur ce Mac et jamais envoyé au dépôt central (« non poussé ») ;
  - un travail mis de côté avec `git stash` (« mis de côté »).
- **Le dépôt central** (`origin`) est le Forgejo du Mac Studio (`forgejostudio:fire/mca.git`), hors du dossier du projet : ce qui y est envoyé survit à l'effacement, et c'est de là que repart la réinstallation (`git clone`).
- **Ce que ce contrôle ne protège pas** : tout ce que git ignore volontairement, c'est-à-dire `.local/` en entier. On y trouve des données qui n'existent nulle part ailleurs : les sauvegardes de Forgejo (aujourd'hui, dans `[ancien dossier]` : `.local/backups/forgejo-db.sql`, 162 Ko, du 08/10/2026, et `.local/backups/forgejo-dump.zip`, du 21/10/2026) et le fichier de mots de passe de la plateforme (`.local/secrets/`). Ils sont effacés sans blocage ; la question de confirmation les annonce (« sauvegardes de Forgejo (.local/backups/) … Copiez avant, hors de ce dossier, ce que vous voulez garder »), et la désinstallation avertit déjà pour le fichier de mots de passe et la clé d'oMLX (décisions 63.2 et 64.2 d'MCA-313).
- **Ce que ce contrôle bloquerait aujourd'hui dans `[ancien dossier]`** (relevé le 01/11/2026, lecture seule) : le dossier non suivi `skills/` (« non commité ») ; aucun enregistrement non poussé, rien de mis de côté. Autre cas prévisible : pendant une campagne de recette, `config/projects.yaml` contient des blocs `# --- recette:NOM ---` jamais commités (`AGENTS.md` §4), qui bloqueraient aussi.
- Quelle que soit l'option, la commande commence par un garde-fou technique : elle refuse si le dossier n'est pas la racine du dépôt du projet, ou s'il s'agit de `/` ou du dossier personnel. Ce garde-fou ne gêne jamais un usage normal (la commande efface le dossier où elle se trouve) ; il est gardé dans les trois options.

### Question, et pourquoi c'est à l'utilisateur
Quand l'administrateur demande de tout effacer, la commande doit-elle refuser de commencer tant que du travail qui n'existe que dans ce dossier s'y trouve ? C'est à l'utilisateur : la perte est **irréversible**, et la règle ajoute une condition à sa décision *« on garde rien si on efface tout on efface tout »*.

### Options

**12.1 — Refuser tant que du travail non sauvegardé se trouve dans le dossier (choix de l'agent, déjà écrit dans le plan)**
- *Ce qui se passe* : avant la question du nom du cluster, la commande affiche par exemple « non commité : ?? skills/ » ou « non poussé : 95c1673 MCA-313 : … », puis s'arrête sans rien faire. L'administrateur enregistre et envoie ce travail (ou l'efface lui-même), puis relance. Une fois lancée, la commande efface tout, `.local/` compris.
- *Pour les développeurs* : rien ne change. Leurs dépôts et leurs PR sont dans le Forgejo de la plateforme, effacé par toute désinstallation, quelle que soit l'option ; seule une sauvegarde de Forgejo les garde, et elle est rangée dans `.local/backups/`, effacée elle aussi.
- *Pour l'administrateur* : il ne peut pas perdre par mégarde une modification du projet (code, documents, issues) qui n'existe que sur ce Mac ; en échange, il doit parfois enregistrer et envoyer, ou effacer à la main, avant de pouvoir tout effacer (pendant une recette : retirer les blocs de recette de `config/projects.yaml`). Les sauvegardes de Forgejo et les mots de passe partent sans blocage : la protection ne couvre pas tout ce qui est unique.
- *Pour les applications qui passent dans la chaîne* : aucun effet propre à l'option ; la plateforme est désinstallée, plus rien n'est déployé jusqu'à la réinstallation.
- *Coût et réversibilité* : déjà écrit dans le plan (une vingtaine de lignes, trois cas de test) ; réversible.

**12.2 — Ne rien vérifier : taper le nom du cluster suffit**
- *Ce qui se passe* : après l'annonce de ce qui sera effacé, taper le nom du cluster efface tout, y compris le travail non enregistré, non envoyé ou mis de côté.
- *Pour les développeurs* : rien ne change (même remarque qu'en 12.1).
- *Pour l'administrateur* : un geste de moins, au plus près de *« on efface tout »* ; un oubli (un fichier non enregistré, une branche jamais envoyée) est perdu pour de bon, sans avertissement particulier.
- *Pour les applications qui passent dans la chaîne* : aucun effet propre à l'option.
- *Coût et réversibilité* : un peu moins de code et deux cas de test de moins ; réversible.

**12.3 — Montrer ce qui serait perdu, sans refuser**
- *Ce qui se passe* : la question de confirmation affiche la liste du travail non sauvegardé (et, si on le souhaite, les sauvegardes de Forgejo présentes, avec leur date et leur taille) ; taper le nom du cluster efface quand même.
- *Pour les développeurs* : rien ne change (même remarque qu'en 12.1).
- *Pour l'administrateur* : il décide en connaissance de cause, au moment même, sans être bloqué ; le risque est de lire la liste trop vite et de confirmer quand même.
- *Pour les applications qui passent dans la chaîne* : aucun effet propre à l'option.
- *Coût et réversibilité* : comparable à 12.1 ; réversible.

### Si l'utilisateur ne décide pas
Rien ne se passe tant qu'MCA-337 reste dans `future/` : la commande reste refusée (après la fusion d'MCA-313). Si l'exécution d'MCA-337 était un jour demandée sans réponse à cette question, le plan appliquerait 12.1, tel qu'il est écrit.

### Recommandation
12.1 : le seul travail que `git clone` ne rend pas est celui qui n'a jamais été envoyé ; le protéger coûte au pire un enregistrement de plus, et une fois lancée, la commande efface bien tout. Les données uniques de `.local/` restent annoncées par la question de confirmation et par les avertissements de la désinstallation. Une recommandation n'est pas une décision.

### Tâches bloquées et tâches qui avancent
- Bloquée : la partie « contrôle du dossier » de la réalisation d'MCA-337 (fonction de vérification et ses deux cas de test).
- Peuvent avancer : tout MCA-313 (cette question ne le concerne plus), et le reste du plan d'MCA-337 le jour où il est exécuté.

*Détails techniques pour l'agent* : 12.1 = `travail_non_sauvegarde` et `verifier_dossier_effacable` de `plan.md` §2 point 5 (`git status --porcelain`, `git log --branches --not --remotes`, `git stash list`), cas `rz-c` et `rz-d` du point 2 ; 12.2 = retirer `travail_non_sauvegarde` et son appel, garder le garde-fou de racine (cas `rz-g`), retirer `rz-c` et `rz-d` ; 12.3 = appeler `travail_non_sauvegarde` dans `confirmer all`, sans `exit`, et changer `rz-c` et `rz-d` en « liste affichée, puis dossier effacé après confirmation ». Les fichiers ignorés ne sont jamais listés par `git status --porcelain` : pour signaler les sauvegardes de Forgejo en 12.3, lire `.local/backups/` à part.

---

## 4. Question 10 : « Tout effacer » doit-il être dans la console ?

Question posée le 01/11/2026 dans MCA-335 (`design.md` §7), quand la commande devait être rétablie par MCA-313 ; elle suit la commande dans cette issue. Elle n'a pas de réponse.

### Situation actuelle
- **Décision 35.1 d'MCA-313 (31/10/2026)** : « Tout effacer » a été retiré de la console. Raison donnée alors par l'agent et acceptée par l'utilisateur (version de `design.md` d'MCA-313 au commit `b584b73`, question 35, avant sa consolidation au commit `5e1e68f`) : *« « Tout effacer » et « Désinstaller » se recouvrent : un seul suffit, et ta règle (« ne pas enlever ce dont on aura besoin pour réinstaller ») dit que ce n'est plus « tout » qu'on efface. »*
- Cette raison ne tient plus depuis la décision 9.2 : « Désinstaller » garde de quoi réinstaller, « Tout effacer » efface le dossier du projet ; ce sont deux gestes différents.
- **Contrainte technique** : la console vit dans le dossier du projet (`bin/console_mca.sh`, `code/mca/console/`, son Python dans `.local/venv-console/`). Si elle lance « Tout effacer », elle disparaît avec le dossier : elle doit se fermer et laisser la commande poser elle-même sa question (taper le nom du cluster) ; elle ne peut jamais revenir à l'accueil.
- À l'accueil, après MCA-313 : Installer, Désinstaller, Remettre les tests à zéro, Démarrer, Production, Pause, Arrêter, Vérifier… ; dans « Toutes les commandes » seulement : « Reconstruire le cluster (images gardées) » (`bin/reset_mca.sh platform`).

### Question, et pourquoi c'est à l'utilisateur
Faut-il une entrée « Tout effacer » dans la console, et où ? C'est une question d'exploitation et d'irréversible : ce qu'on peut détruire depuis l'écran de tous les jours.

### Options
**10.1 — Dans « Toutes les commandes » seulement, à côté de « Reconstruire le cluster »**
- *Ce qui se passe* : une entrée 🔴 « Tout effacer (dossier du projet compris) » ; son panneau dit ce qui sera effacé ; « Lancer » ferme la console et laisse la commande demander le nom du cluster.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : le geste est dans la console sans être sur l'écran de tous les jours ; une fausse manœuvre demande d'aller le chercher, puis de taper le nom du cluster.
- *Pour les applications qui passent dans la chaîne* : aucun effet (la plateforme disparaît, comme avec « Désinstaller »).
- *Coût et réversibilité* : un petit lot dans MCA-337 (entrée du catalogue, fermeture de la console avant la commande, tests) ; réversible.

**10.2 — À l'accueil, à côté de « Désinstaller la plateforme »**
- *Ce qui se passe* : même entrée et même mécanisme, visible dès l'accueil quand une installation existe.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : plus facile à trouver ; plus proche d'une fausse manœuvre (deux confirmations restent : le panneau, puis le nom du cluster).
- *Pour les applications qui passent dans la chaîne* : aucun effet.
- *Coût et réversibilité* : le même lot, plus la mise à jour des tests de l'accueil ; réversible.

**10.3 — Pas dans la console, seulement dans le Terminal**
- *Ce qui se passe* : `bin/reset_mca.sh all` se lance seulement depuis le Terminal.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : il faut connaître la commande (manuels, aide-mémoire).
- *Pour les applications qui passent dans la chaîne* : aucun effet.
- *Coût et réversibilité* : aucun travail en plus ; réversible.

### Si l'utilisateur ne décide pas
10.3 de fait : le plan ne touche pas la console.

### Recommandation
10.1 : un geste rare et très destructeur n'a pas sa place sur l'écran de tous les jours, et « Reconstruire le cluster » est déjà rangé ainsi. Une recommandation n'est pas une décision.

### Tâches bloquées et tâches qui avancent
- Bloquée : seulement la partie console d'MCA-337.
- Peuvent avancer : la commande elle-même, ses tests et ses documents.

*Détails techniques pour l'agent* : 10.1 et 10.2 = entrée dans `code/mca/console/commandes.toml` (index `bin/reset_mca.sh acceptance|platform|all`, risque rouge, `confirmation_interne = true`), commande ajoutée à `CONFIRMES_PAR_LE_SCRIPT` ou équivalent, et un mode « la console se termine puis exécute la commande » (par exemple `os.execv` vers `bin/reset_mca.sh all`) avec ses tests ; 10.2 ajoute le geste à `GESTES` et aux listes `ACTIFS_PAR_ETAT` de `code/tests/test_console_ui.py`.
