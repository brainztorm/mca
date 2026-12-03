# MCA-343 — Installation seule et clé d'oMLX : deux questions à trancher

Écrit le 01/11/2026 à la demande de l'utilisateur (« troisième sujet : l'installation seule »). Faits et extraits de code : `research.md` §7. Rien n'est implémenté ; une recommandation n'est jamais une décision.

## Question 1 — Comment l'installation obtient-elle la clé d'oMLX quand oMLX est déjà installé et qu'MCA n'a pas encore sa copie de la clé ?

### 1. Situation actuelle
- Sur un Mac où oMLX est déjà installé, `bin/setup_mca.sh` va déjà chercher seul la clé dans les réglages d'oMLX et la recopie dans `~/.omlx/api_key`. Preuve en réel : la réinstallation du 01/11/2026 (« la clé d'oMLX (de ses réglages) est écrite dans … »).
- Mais il l'écrit avec un saut de ligne à la fin. Cette clé abîmée est ensuite recopiée dans le Secret des pods : le contrôle d'oMLX fait par un pod, à l'étape 9, répond « 0 » et l'installation s'arrête en ROUGE à l'étape 9, après la réussite des étapes 1 à 8. Ce n'est donc pas réservé à la réinstallation : toute installation neuve échoue ainsi, sauf si un fichier de clé propre (sans saut de ligne) existe déjà avant l'installation (c'était le cas à la première installation de la preuve : 32 octets, d'origine non documentée, que l'installateur a trouvé accepté par oMLX et n'a donc pas réécrit).
- Si oMLX n'a aucune clé dans ses réglages, l'essai à blanc le signale (« à régler par vous ») mais répond quand même GO ; l'installation s'arrête à l'étape 6, après les gros téléchargements (≈ 6,9 Go), avec la consigne de mettre soi-même la clé. Rien ne demande la clé à l'utilisateur.

### 2. Question, et pourquoi c'est à l'utilisateur de décider
Faut-il que l'installation demande la clé à l'utilisateur (copier-coller), qu'elle la récupère seule, ou qu'on documente seulement un geste préalable ? C'est à vous de décider parce que le choix touche à la sécurité (qui manipule la clé, qui la voit passer dans un terminal) et à l'exploitation (combien de gestes pour l'administrateur, et à quel moment).

### 3. Options

**1.1 — Récupération automatique conservée et corrigée, copier-coller en dernier recours, demandé avant « Installer ? »**
- *Ce qui se passe* : dans le cas courant (oMLX a sa clé), rien n'est demandé : la clé est lue dans les réglages d'oMLX comme aujourd'hui, mais écrite proprement ; le contrôle du Day-0 passe. Dans le cas rare (oMLX sans clé), l'essai à blanc répond NO-GO avec la marche à suivre ; dans un terminal, juste avant « Installer ? », la commande dit : copiez la clé dans oMLX puis appuyez sur Entrée ; elle lit le presse-papier, vérifie auprès d'oMLX que la clé marche, l'enregistre (droits 600, sans saut de ligne) et ne l'affiche jamais. Sans terminal, elle refuse de commencer, avant tout téléchargement.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : aucun geste dans le cas courant ; un copier-coller dans le cas rare, au tout début, jamais après une heure d'installation ; plus de message « 0 » trompeur.
- *Pour les applications qui passent dans la chaîne* : rien ne change ; les agents reçoivent la même clé, mais valide.
- *Coût et réversibilité* : petit (quelques dizaines de lignes de `bin/setup_mca.sh`, ses tests, le manuel d'installation) ; réversible en rétablissant l'ancien comportement.
- *Détails techniques pour l'agent* : `printf '%s'` à la place de `printf '%s\n'` dans `omlx_assurer_cle` (l. 674) ; `openssl rand -hex 32 | tr -d '\n'` dans `omlx_reglages` (l. 607) ; cas A2 ajouté à `omlx_bloquants` ; nouvelle fonction d'invite appelée par `confirmer_installation` avant la question ; lecture par `pbpaste`, contrôle `GET /v1/models` = 200 ; tests octet par octet (`cmp`, `wc -c`) ; le Day-0 (Secret sans saut de ligne) reste dans les pistes d'MCA-343.

**1.2 — Toujours demander, jamais de récupération automatique** (votre première formulation)
- *Ce qui se passe* : à chaque première installation avec un oMLX déjà installé, avant « Installer ? », la commande demande de copier la clé depuis oMLX et d'appuyer sur Entrée (même contrôle, même écriture propre). MCA ne va plus chercher la clé dans les réglages d'oMLX.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : un copier-coller à chaque première installation, même quand ce n'était pas nécessaire ; en échange, le script ne lit jamais lui-même la clé dans le fichier de réglages d'oMLX. Sans terminal : NO-GO tant que le fichier de clé n'existe pas.
- *Pour les applications qui passent dans la chaîne* : rien ne change.
- *Coût et réversibilité* : petit ; le code de récupération automatique devient inutile (le retirer demande votre accord) ; réversible.

**1.3 — Aucun changement de code : un geste préalable documenté**
- *Ce qui se passe* : le manuel et le tableau d'état disent : avant d'installer, copiez la clé depuis oMLX puis lancez `pbpaste | tr -d '\n' > ~/.omlx/api_key && chmod 600 ~/.omlx/api_key`. L'installateur accepte ce fichier et ne réécrit rien (c'est ce qui s'est passé à la première installation de la preuve).
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : un geste obligatoire, à connaître avant de commencer ; s'il est oublié, l'installation s'arrête en ROUGE à l'étape 9 avec le message « 0 » trompeur.
- *Pour les applications qui passent dans la chaîne* : rien ne change.
- *Coût et réversibilité* : nul en code, documentation seulement ; réversible.

### 4. Si l'utilisateur ne décide pas
Le comportement d'aujourd'hui reste : toute installation neuve où MCA doit produire le fichier de clé s'arrête en ROUGE à l'étape 9 ; le cas « oMLX sans clé » s'arrête à l'étape 6 après les téléchargements. La case d'MCA-313 « une commande mène un Mac neuf jusqu'à une plateforme en Pause » n'est pas tenue pour un Mac neuf. La rustine de `/tmp` ne sert qu'après une désinstallation (il faut une copie propre faite avant), pas pour une première installation.

### 5. Recommandation
1.1. Elle répond à vos deux formulations dans l'ordre le plus simple pour vous : récupérer seul quand c'est possible (déjà le cas), demander au bon moment seulement quand ce ne l'est pas. Elle corrige aussi le saut de ligne côté installation, sans lequel ni la récupération ni la demande ne suffisent. Le reste de la dette (Secret du Day-0, sauvegarde ailleurs que dans `/tmp`, clé de moindre droit) reste dans cette issue.

### 6. Tâches bloquées et tâches qui peuvent avancer
Bloquées : la planification puis l'écriture du code de l'installation seule (et du premier test d'installation neuve). Peuvent avancer : la désinstallation finale d'MCA-313 (la procédure provisoire de `/tmp` suffit), le reste des issues.

## Question 2 — À quoi sert l'emplacement `/tmp` à l'installation seule ?

### 1. Situation actuelle
Pour la réinstallation, la clé est copiée dans `/tmp/omlx_api_key.sauvegarde-mca313` (droits 600) avant la désinstallation ; si l'installation échoue à cause du saut de ligne, la copie est remise dans `~/.omlx/api_key` à la main. L'installateur ne connaît pas ce fichier. Pour une installation seule, il n'y a pas de copie propre faite avant.

### 2. Question, et pourquoi c'est à l'utilisateur de décider
Vous avez écrit : « tu pourrais suivre le même emplacement dans /tmp, de cette manière ce serait cohérent avec le premier sujet ». Le code de MCA doit-il lui-même lire ou écrire ce fichier ? C'est à vous de décider : chaque copie de la clé en clair est de la dette de sécurité (MCA-343), et une installation lancée par l'IA, sans terminal, ne peut pas recevoir la clé par copier-coller.

### 3. Options

**2.1 — Procédure seulement : l'installateur ignore `/tmp`**
- *Ce qui se passe* : la copie dans `/tmp` reste une précaution faite à la main (par vous ou par l'IA) avant une désinstallation, comme aujourd'hui. Si la question 1 retient 1.1, elle devient inutile à terme (la clé est retrouvée proprement dans les réglages d'oMLX).
- *Pour les développeurs* : rien. *Pour l'administrateur* : rien de plus ; aucune clé de plus en clair. *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : nul.

**2.2 — L'installateur lit `/tmp` en secours (il n'y écrit jamais)**
- *Ce qui se passe* : si `~/.omlx/api_key` est absent ou refusé par oMLX et qu'un fichier existe à l'emplacement de `/tmp`, l'installateur l'essaie auprès d'oMLX et, si oMLX l'accepte, l'enregistre dans `~/.omlx/api_key` (sans saut de ligne). Une installation lancée sans terminal peut ainsi recevoir la clé : on la dépose à cet endroit, comme pour la réinstallation.
- *Pour les développeurs* : rien. *Pour l'administrateur* : un endroit connu où déposer la clé quand il n'y a pas de terminal ; le fichier disparaît au redémarrage ; aucune copie de plus n'est écrite par MCA. *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : petit (une fonction et ses tests) ; réversible. Un fichier posé là par un autre programme n'est utilisé que si oMLX en accepte la clé.

**2.3 — L'installateur écrit aussi la copie dans `/tmp`**
- *Ce qui se passe* : après avoir obtenu la clé (récupérée ou collée), l'installateur laisse une copie en 600 à cet emplacement et le dit, pour qu'une réinstallation puisse la retrouver sans rien demander.
- *Pour les développeurs* : rien. *Pour l'administrateur* : chaque installation laisse un secret en clair dans `/tmp` jusqu'au règlement d'MCA-343 ; en échange, la réinstallation se passe de geste. *Pour les applications dans la chaîne* : rien.
- *Coût et réversibilité* : petit ; la dette de sécurité grandit (une copie de plus à chaque installation) ; réversible.

*Détails techniques pour l'agent* : le nom actuel du fichier porte « mca313 » (l'issue qui l'a créé) ; si le code l'utilise, un nom neutre (`/tmp/omlx_api_key.sauvegarde-mca`) et l'ancien accepté en lecture seraient plus propres ; à trancher à la planification.

### 4. Si l'utilisateur ne décide pas
2.1 : l'installateur ne lit ni n'écrit `/tmp`, comme aujourd'hui. Une installation lancée sans terminal, où oMLX n'a pas de clé, s'arrête avec la consigne de préparer `~/.omlx/api_key` à la main.

### 5. Recommandation
2.2. C'est la lecture la plus fidèle à votre phrase, sans copie de plus en clair : `/tmp` devient le point de dépôt de la clé pour les installations sans terminal, et l'installateur n'écrit rien dans `/tmp`. Si la question 1 retient 1.1 et que vous ne lancez jamais d'installation sans terminal, 2.1 suffit.

### 6. Tâches bloquées et tâches qui peuvent avancer
Bloquée : la partie « secours `/tmp` » du plan de l'installation seule. Peuvent avancer : tout le reste, y compris la question 1 et la procédure provisoire d'MCA-313.

## Hors question — oMLX absent (choix de l'agent, à corriger si vous voulez)
Vous demandiez si la faisabilité d'une installation d'oMLX par MCA a été regardée, avec comme repli un prérequis installé à la main. Elle l'a été (31/10/2026), elle est prévue (votre réponse à la question 46) et codée, mais jamais éprouvée sur un Mac sans oMLX (`research.md` §7.2). Votre repli ne s'applique donc pas tel quel. Mon choix : garder l'installation automatique et réparer le silence actuel : la question « Installer ? » ne parle pas d'oMLX quand il est absent ; elle dirait que l'installation d'oMLX n'a pas encore été essayée sur un Mac sans oMLX, que des gestes à la main s'afficheront en cas d'échec, et que l'on peut aussi installer oMLX soi-même avant (adresse du `.dmg` de la version 0.7.2 : `https://github.com/jundot/omlx/releases/download/v0.7.2/oMLX-0.7.2-macos26-27.dmg`). Si vous préférez le prérequis manuel obligatoire (l'essai à blanc répond NO-GO tant qu'oMLX est absent), dites-le : le code d'installation automatique serait gardé, désactivé (le retirer demande votre accord). Une preuve partielle sans toucher à votre oMLX (second serveur, autre port, base temporaire) est possible sur ce Mac ; une preuve complète demande un Mac sans oMLX.
