# Effacement complet de la plateforme, cache d'images compris : quelle décision garder

## 1. Situation actuelle
- **Décision d'MCA-313 (31/10/2026, décisions 35.1 et 41.1, et case d'« Attendu » « plus aucune commande n'efface le cache d'images »)** : deux commandes seulement, installer et désinstaller ; « Tout effacer » est retiré de la console ; sur la branche `mca-313-setup`, `bin/reset_mca.sh all` est refusé (code 2) et `bin/teardown_mca.sh --purge-all` aussi. La désinstallation garde toujours ce qui sert à réinstaller (téléchargements, cache d'images `.local/offline-images/`, console) et affiche, à la fin, la commande exacte pour enlever chacun à la main.
- **Décision d'MCA-149 (31/10/2026 21:35, question 1.1, réponse « ok »)**, écrite sur `main` : retirer d'MCA-149 les cases que reprend MCA-313, mais garder « `reset_mca.sh all` joué en réel par l'utilisateur », au motif que l'effacement « images et cache compris » ne serait pas couvert par MCA-313. Ce motif est inexact : MCA-313 a justement retiré cette commande.
- Sur `main` aujourd'hui, `bin/reset_mca.sh all` existe encore ; il disparaîtra quand la branche d'MCA-313 sera fusionnée. La fusion de `main` dans cette branche, déjà décidée, bute sur ce point (conflit dans la fiche et le fil d'MCA-149).

## 2. Question, et pourquoi c'est à l'utilisateur
Faut-il garder une commande qui efface tout, cache d'images compris ? Deux de ses décisions disent le contraire (règle n° 3 d'`AGENTS.md` : une demande contradictoire se fait confirmer). C'est une question d'exploitation : ce qu'une seule commande peut détruire, et ce qu'il faut retélécharger ensuite.

## 3. Options

### Option 1 — Garder la décision d'MCA-313 : plus de commande « tout effacer » (recommandée)
- *Ce qui se passe* : `bin/reset_mca.sh all` reste retiré ; pour tout enlever, on désinstalle (`bin/teardown_mca.sh --purge-images`), puis on enlève à la main ce que la fin de la désinstallation liste, commande par commande (cache d'images, téléchargements, console). La case d'MCA-149 devient « désinstallation jouée en réel : prouvée par MCA-313 », et MCA-149 se termine avec la preuve d'MCA-313.
- *Pour les développeurs* : aucun changement.
- *Pour l'administrateur* : impossible d'effacer par erreur, d'un seul geste, le cache d'images (plusieurs dizaines de Go, des heures de téléchargement) ; tout enlever demande quelques commandes copiées depuis la liste affichée.
- *Pour les applications de la chaîne* : aucune.
- *Coût et réversibilité* : aucun travail en plus ; une commande « tout effacer » pourrait être ajoutée plus tard par une nouvelle issue.

### Option 2 — Garder la décision d'MCA-149 : remettre une commande « tout effacer »
- *Ce qui se passe* : il faut rendre à `bin/reset_mca.sh all` sa fonction (désinstaller, puis effacer le cache d'images et les téléchargements), avec ses tests, sa confirmation et ses documents, puis la jouer en réel ; la règle d'MCA-313 « plus aucune commande n'efface le cache d'images » est retirée.
- *Pour les développeurs* : aucun changement.
- *Pour l'administrateur* : un seul geste efface tout ; une erreur coûte un nouveau téléchargement complet (plusieurs heures selon Internet).
- *Pour les applications de la chaîne* : aucune.
- *Coût et réversibilité* : un lot de code et de tests en plus dans MCA-313, et une preuve réelle de plus (1 à 3 h) ; réversible.

## 4. Si l'utilisateur ne décide pas
La fusion de `main` dans la branche d'MCA-313 ne peut pas trancher le conflit de la fiche d'MCA-149 : la fusion, puis la preuve et la clôture d'MCA-313, attendent.

## 5. Recommandation
Option 1 : le motif de la décision d'MCA-149 est inexact, la commande est déjà retirée et testée, et elle protège le cache d'images d'un effacement d'un seul geste. Une recommandation n'est pas une décision.

## 6. Tâches bloquées et tâches qui avancent
- Bloquée : la résolution du conflit d'MCA-149 dans la fusion de `main` dans la branche d'MCA-313, donc la reprise de la preuve et la clôture.
- Peuvent avancer : la fin du lot L7 bis (Rosetta) et la définition unique de `kiac_connait_le_cluster`, avant la fusion.

*Détails techniques pour l'agent* : option 1 = fiche d'MCA-149, case « `reset_mca.sh all` joué en réel » remplacée par « Désinstallation jouée en réel : prouvée par MCA-313 (`reset_mca.sh all` retiré par MCA-313, décisions 35.1 et 41.1) », sans la case « `reset_mca.sh platform` » (retirée sur `main`) ; fil : les deux entrées gardées dans l'ordre (15:18 puis 21:35), plus une entrée qui cite la décision. Option 2 = nouveau lot dans `plan.md` d'MCA-313.

---

## 7. Question 10 : « Tout effacer » doit-il être dans la console ?

Question déplacée dans MCA-337 (`design.md` §4), sans réponse : l'utilisateur a sorti « tout effacer » d'MCA-313 le 01/11/2026 (*« cette partie de suppression total devient maintenant un autre ticket futur »*), et la question suit la commande. Cette issue ne garde que la contradiction tranchée par la décision 9.2.

## 8. Question 18 (01/11/2026) : la fiche d'MCA-149 décrit encore « tout effacer » comme une commande existante (tranchée : 18.1)

### 1. Situation actuelle
- La seconde case d'MCA-335 demande : « MCA-149 et MCA-313 disent la même chose de l'effacement complet, dans la fiche et le fil d'MCA-149 ». Vérifiée à la clôture d'MCA-313 (fil d'MCA-313) : **pas tout à fait vraie**, donc non cochée.
- Le **fil** d'MCA-149 est juste : entrée du 01/11/2026 10:37, « `reset_mca.sh all` retiré par MCA-313 … rétabli par MCA-337 ; la case « joué en réel par l'utilisateur » reste ouverte ».
- La **fiche** d'MCA-149 (`issue.md`, « Contexte », sur `main`) dit encore que `reset_mca.sh` a trois niveaux dont `all` (« images et cache compris ») et que « `platform` et `all` … restent à jouer par l'utilisateur ». Or le code refuse `all` : `bin/reset_mca.sh:86`, « « reset all » est retiré (MCA-313) », code 2, rien n'est lancé.
- MCA-335 est dans `future/`, sa question tranchée (décision 9.2) ; sa branche date du 01/11/2026 08:51, avant la fusion d'MCA-313 dans `main`.

### 2. Question, et pourquoi c'est à l'utilisateur
Faut-il corriger la fiche d'MCA-149 pour fermer MCA-335 ? C'est à l'utilisateur : la fiche d'une issue en cours et la fermeture d'une issue, puis une fusion dans `main`, ne se font que sur son accord.

### 3. Options
**18.1 — Corriger la fiche d'MCA-149, cocher la case, fermer MCA-335 et fusionner sa branche** : une phrase ajoutée au « Contexte » d'MCA-149 (`all` retiré par MCA-313, refusé en code 2, rétabli par MCA-337 ; sa case reste ouverte), la seconde case d'MCA-335 cochée, MCA-335 déplacée dans `past/`, sa branche mise à jour depuis `main` puis fusionnée dans `main` et supprimée ; contrôle des règles, et contrôle complet sur `main` après la fusion.
- *Pour les développeurs* : rien.
- *Pour l'administrateur* : la fiche ne présente plus comme disponible une commande qui refuse ; une issue de moins en attente.
- *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : ≈ 15 min (dont le contrôle complet) ; réversible pour le texte, une fusion se défait mal.

**18.2 — Réécrire la case d'MCA-335 pour n'exiger que le fil d'MCA-149** (déjà juste), la cocher, fermer MCA-335 et fusionner sa branche
- *Pour les développeurs* : rien.
- *Pour l'administrateur* : la fiche d'MCA-149 reste trompeuse (« `all` … à jouer ») ; quiconque la lit et lance la commande obtient un refus, sans dégât.
- *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : ≈ 15 min ; idem.

**18.3 — Ne rien faire**
- *Pour les développeurs* : rien.
- *Pour l'administrateur* : MCA-335 reste ouverte dans `future/` ; la fiche d'MCA-149 reste trompeuse, jusqu'à MCA-337.
- *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : nul ; réversible.

### 4. Si l'utilisateur ne décide pas
18.3 de fait.

### 5. Recommandation
**18.1** : une phrase suffit à rendre vraie la case telle qu'elle a été décidée, et le sujet est clos pour de bon ; 18.2 affaiblit la case et laisse un document faux.

### 6. Tâches bloquées et tâches qui peuvent avancer
Bloquées : la correction de la fiche d'MCA-149, la fermeture d'MCA-335 et la fusion de sa branche. Peut avancer : tout le reste (MCA-337 rétablira la commande de son côté).
