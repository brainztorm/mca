# Recherche — revue contradictoire d'MCA-325

Ce document confronte la préparation d'MCA-325 au code de `main` au commit `b30010f4`, lu le 16/11/2026, puis aligné jusqu'à `ecf3285d` (code produit inchangé depuis `b30010f4`), et distingue les faits établis des preuves restant à exécuter.

Complément du 16/11, après les commits documentaires `1f742ae6`, `563285cc`, `de74eb05` et `ecf3285d` : l'utilisateur a retenu 1.1 (lectures seules < 1 s, nettoyage attendu) et 2.1 (suppression de l'attente locale inutile, lectures distantes conservées), puis a demandé une dernière vérification critique de ces deux choix ainsi que des désaccords relevés par le troisième superviseur, tandis qu'MCA-373 (`5fbbded9`, `ecf3285d`) consignait la règle d'exploitation autonome sur un seul Mac isolé (`business-rules.md` R17/R18) et verrouillait ses frontières de non-collision avec MCA-325.

## 1. Méthode et limites

Revue de Codex (GPT-6), seul au premier plan : lecture du code, des tests, des règles, des trois fiches absorbées et de Textual installé dans le dossier du projet. Aucun script de plateforme, test de code, navigateur ou accès au cluster exécuté ; aucun secret lu. Les durées du 01/11 conservées au fil sont historiques, pas des mesures de ce `main`. La résolution de l'interpréteur par `console_venv_trouver` a seulement confirmé la présence de `.local/venv-console/bin/python` ; les tests dans un clone restent à faire lors de l'exécution autorisée.

## 2. Lot A : statut et chargement des valeurs

### 2.1 Statut : garde utile, mais mauvaise description de l'existant

- `bin/platform_mca.sh`, `etat_releve` (75–115) : `kiac_connait_le_cluster`, `has_context`, puis `vms_en_marche` précèdent la sonde API. Les seules valeurs de `source` sont **`cluster`, `deduit`, `mac`**. Ni `vms`, ni `fichier`, ni `aucun` ne sont produites. `dernier_etat` absent vaut **null**, pas la chaîne `inconnu`.
- `bin/mca-init-day0-kiac_mca.sh:437` : `api_repond` appelle déjà `get --raw /readyz` avec `--request-timeout=5s`, depuis MCA-351. L'affirmation « environ 30 s aujourd'hui » recopie une ancienne mesure et n'est pas prouvée sur ce code. Le délai configuré ne constitue pas une nouvelle mesure globale.
- `etat_travail` (116–136) sonde encore l'API sans regarder les VM ; `commande_etat` (157) l'appelle même si `etat_releve` a déjà rendu `source=mac`. La garde VM dans `etat_travail` et la réutilisation de `source` dans `commande_etat` corrigent bien cet appel inutile. `etat_travail` n'a ici qu'un appelant normal ; son appel direct est possible après chargement avec `PLATEFORME_SOURCE_ONLY=1`.
- `governance_releve` (Day-0:3403–3408) **appelle à nouveau `api_repond`** quand `commande_etat` l'autorise. Avec un cluster répondant, l'état, le travail et la gouvernance peuvent donc faire trois sondes. La promesse « pas de seconde sonde » doit viser uniquement le **cluster local déjà déclaré injoignable**, pas tous les états.
- Même si le cluster local est arrêté, `commande_etat` (164–168) peut relever l'autre plateforme locale ou appeler `governance_releve_lan`. Ce dernier appelle `lan_remote_identity` (Day-0:2790–2811 : SSH avec `ConnectTimeout=2` enveloppé dans un délai Python de 20 s), puis des lectures HTTP (3 s chacune). Plusieurs candidats peuvent être examinés. Les tables LAN sont effectivement renseignées dans `config/mca.env`. `container list` et `kiac get clusters` n'ont eux-mêmes pas de budget global dans ces fonctions.
- `plateforme.relever_entete_lan` (521–532) attend encore `session.observe()` après le statut shell : les transports locaux et distants sont séquentiels et chaque `Transport.call` dispose de 40 s (`ConnectTimeout=5` pour SSH). Un statut local rapide ne rend donc pas automatiquement l'accueil complet rapide (§7).

**Conclusion :** supprimer l'attente locale inutile est fondé ; annoncer un statut complet toujours inférieur à 5 s et un accueil sans dépassement de délai, y compris avec un autre Mac lent, ne découle pas de ces deux gardes. La décision 2.1 du 16/11 conserve les observations distantes d'un Mac effectivement relié ; en revanche, la contre-revue finale (§7) montre qu'en l'état `relever_entete_lan` lance encore ces sondes SSH même lorsqu'aucun autre Mac n'est relié ou lors de l'ouverture du panneau `Arrêter`, d'où l'arbitrage 3 ouvert dans `design.md` §5.

### 2.2 MCA-279 : correction ciblée de `load_env_file`

Le contrat commenté du Day-0 (192–207) et celui d'`identifiants.py` (28–45) sont la lecture de données `NOM=valeur`, sans évaluation shell. Python coupe au premier `=` ; Bash emploie actuellement `IFS="=" read -r _key _val`. Ce découpage peut perdre un délimiteur final unique quand il n'existe qu'un champ de valeur : `A=abc=` et `A==` sont les cas discriminants à prouver avant correction. Les guillemets entourant `abc=` empêchent ce cas précis. La chaîne réelle du défaut est donc une valeur configurée différemment de celle affichée, pas un traitement du caractère `=` par Rich.

Lecture brute avec `IFS= read -r _line || [ -n "$_line" ]`, puis découpage au premier `=` : correction pertinente. Les tests doivent couvrir aussi ses frontières, sans transformer ce lecteur en parseur shell :

| Entrée ou situation | Comportement à garder ou à prouver |
|---|---|
| `A=abc=`, `A==`, `A=abc==`, `A=a=b=`, `A=a==b` | Tous les `=` de la valeur sont conservés ; valeurs factices seulement |
| `A="abc="`, `A='abc='`, guillemet présent d'un seul côté | Même retrait indépendant d'un guillemet double puis simple à chaque extrémité ; ne pas ajouter une validation de paires |
| `A= a b `, tabulations dans la valeur | Espaces conservés, pas de `strip()` ; espace dans le nom = nom rejeté |
| `A=x # suite`, antislash, dollar, accent grave | Valeur littérale ; pas de commentaire inline ni d'exécution ; seul `${HOME}` est substitué, même entre quotes |
| Ligne finale sans LF, ligne vide, nom invalide, commentaire | Dernière ligne traitée ; autres cas ignorés selon la grammaire |
| Ligne `A` sans `=` | Le nouveau lecteur l'ignore comme Python ; l'ancien pouvait définir une variable vide. Changement limité à une ligne hors du format documenté |
| Doublon et environnement déjà défini, même vide | Premier chargé gagnant, environnement prioritaire, export inchangé |
| CRLF | Python retire les fins de ligne via `splitlines()` ; Bash conserve actuellement CR. Ne pas promettre une parité universelle ni modifier ce comportement dans ce correctif |

`config/mca.env` contient des tables à espaces et plusieurs `=` (`MCA_LAN_PLATFORMS`, `MCA_LAN_SSH`, `MCA_LAN_DIRS`) ainsi qu'un chemin avec `${HOME}` : les comparer avant/après sans lire le fichier désigné par ce chemin. `.local/fast.env` n'est **pas** lu par `load_env_file` : `platform_folder_load` le source dans un sous-shell et exporte l'identité avant le chargement du Day-0. Ce chargeur n'est pas modifié et `test_platform_folder.sh` couvre déjà sa priorité et ses conflits d'identité (§6) ; ne pas ouvrir le fichier d'une autre plateforme ni changer sa grammaire shell.

La parité des **lecteurs** ne signifie pas parité de tous les consommateurs : le Day-0 applique ensuite des valeurs de repli avec `${VARIABLE:-défaut}` aux mots de passe vides ; la console affiche « voir mca.secrets.env » pour une valeur vide. Ne pas modifier cette politique dans MCA-279. Aucun service déjà installé ne reçoit automatiquement une nouvelle valeur parce que son lecteur local est corrigé ; aucune rotation ou réinstallation n'est autorisée ici.

### 2.3 Banc shell : erreurs concrètes de l'ancien plan

`test_plateforme.sh` possède déjà `FAKE/api-lente`, `FAKE/api-down`, `FAKE/vms`, `appels_cluster` et le reçu d'installation synthétique. Réutiliser ce banc au lieu de remplacer tout `kubectl` par un binaire lent : `has_context` utilise aussi `kubectl config`, qui doit réussir sans représenter une sonde réseau. Sans état local marqué `arretee:true`, des VM éteintes donnent `coupure`, pas `arretee`.

La commande proposée `bash -c 'source "$1"; …' _ CHEMIN_DAY0` conserve `CHEMIN_DAY0` dans les paramètres positionnels du script sourcé : son analyse des options le refuse **avant** `load_env_file`. Mémoriser le chemin puis faire `shift` avant `source`. Le chargement `MCA_SOURCE_ONLY=1` charge quand même `ENV_FILE` et `SECRETS_FILE`, et crée un dossier temporaire de registre avant son retour (Day-0:543–549, 5170) : les fichiers d'entrée, `TMPDIR` et les autres chemins du banc doivent tous être jetables, et la commande doit finir normalement pour son nettoyage.

## 3. Lot B : sous-processus, fils et extinction

### 3.1 Inventaire vérifié des fils de l'interface

| Travail dans `ui/ecrans.py` | Chemin bloquant réel | Couverture du plan initial |
|---|---|---|
| `AccueilScreen.releve_en_fond` (268) | Statut shell puis `Session.observe` LAN | Lanceur et transport à injecter tous deux |
| `ChoixMasterScreen.relever` (369) | `Session.observe` ; deux `call_from_thread` sans garde de fermeture | Garde nécessaire, mais import `subprocess` interdit dans `ui/` |
| `PresentationTestScreen.releve_gitops_en_fond` (775) | Statut GitOps ou `prepare_check` LAN, dont relevés de cache | Lanceur et transport à injecter |
| `PresentationTestScreen.ouvrir_liens_plateformes` (870) | Passerelle Kubernetes, navigateur, éventuellement ouvreur système ; notification non protégée | Oublié |
| `TestScreen.jouer` (1183) | `Deroule`, relevés, commandes PTY, questions et attente de 5 s, actualisation des navigateurs LAN | Couverture partielle |
| `TestScreen.ouvrir_liens_plateformes` (1786) | `message_ecran`, passerelles, SSH et gestionnaire de navigateurs | Oublié |
| `PanneauScreen.releve_travail` (2050) | Statut `--work` (et LAN si `relever_entete_lan` le garde, voir §7) | Lanceur et transport à injecter |
| `ExecutionScreen.jouer` (2200) | Commande réelle dans un PTY ; arrêt existant par signaux graduels | À préserver, pas à tuer comme une lecture |

Le worker asynchrone `TicketScreen` (2620) ne lance pas de sous-processus. Le verrou `asyncio.Lock` de Tickets organise ses reconstructions, sans attente sur un processus externe. `Releveur` utilise un verrou **non bloquant** ; `Cadence` vérifie actuellement son événement d'arrêt par pas de 0,25 s, ce qui peut être supprimé sans casser les horloges factices en appelant directement `arret.wait(reste)` lorsque l'horloge et le sommeil par défaut sont utilisés (§7). En outre, `_questions_avant` utilise actuellement `time.sleep(5)` via `Effets.attendre` : cette attente doit être réveillable pour le parcours d'écran, sans changer le mode texte.

### 3.2 Pourquoi le banc proposé pouvait être faussement vert

Textual installé est 8.2.8 : `worker.py:284–326` passe les travaux synchrones à `run_in_executor(None, …)` ; annuler leur tâche n'arrête pas le fil. `app.run_test()` (2133–2220) réutilise la boucle courante et ne ferme pas son exécuteur. `App.run()` appelle `asyncio.run` ; la fin du processus doit donc être chronométrée **depuis un processus parent indépendant**, pas seulement à la sortie de `async with app.run_test()`.

De plus, `BaseEcran.setUp` (`test_console_ui.py:278–294`) interdit tous les vrais sous-processus et PTY. Le test d'intégration avec de vrais `sleep` doit être une classe séparée, sans désactiver ce garde-fou des tests d'écran existants. Les tests construits directement avec la future classe `GroupeReleves` ou le futur paramètre `fermer_releves` ne prouvent aucun défaut avant correction s'ils échouent simplement à l'import ou au constructeur.

### 3.3 Contrats du lanceur et risques de nettoyage

`Transport.__init__` (`gitops_lan.py:465`) accepte déjà `run=subprocess.run` sans qu'aucune modification de `gitops_lan.py` soit nécessaire ; `Transport.call` (`gitops_lan.py:495–509`) transmet exactement `args`, `stdin=DEVNULL`, `capture_output=True`, `text=True`, `timeout` et `env=self.env`. Son environnement élimine les identités, secrets hérités et chemins de test, puis remet `/opt/homebrew/bin` en tête de `PATH`. **Des faux binaires en tête du PATH parent ne suffisent pas à isoler un vrai Transport.** Injecter `run` sans jamais exécuter ses vrais argv de transport. Préserver les codes acceptés (dont 1 pour certaines observations), stdout/stderr texte, l'environnement nettoyé, les délais et la traduction en `Refus` (`ValueError`).

Un groupe POSIX par relevé est approprié. Points à préciser : course entre création/enregistrement et fermeture, fermeture répétée, plusieurs relevés simultanés, processus parent déjà terminé mais tubes encore détenus par un enfant, erreur de `Popen` ou `communicate`, récolte du processus direct, libération du verrou, absence de lecture/attente sans borne après `SIGKILL`. Ignorer tous les `OSError` de `killpg` masquerait un nettoyage échoué ; seul le groupe déjà disparu est un cas normal. Ne pas perdre la normalisation des fins de ligne du mode texte actuel. Ne pas confondre groupe de processus Unix et groupe de workers Textual.

Le groupe local contient les descendants restés dans sa session, dont le client SSH ; cela ne prouve pas la mort de processus créés sur le Mac distant. Aucune garantie distante nouvelle ni aucun signal distant ne sont autorisés par la décision 2.1.

### 3.4 Navigateurs : le trou principal du plan

`navigateurs.Gestionnaire.fermer` (295–310) prend un `RLock`. `ouvrir` et `actualiser_lan` le prennent aussi. Sous ce verrou, on trouve des lectures de passerelle (20 s en local, appels LAN de 40 s), des attentes de relais et d'identité, et `attente(2.0)` après actualisation de l'accueil. `fermer_instance` (129–154) fait jusqu'à 150 attentes de 0,1 s, plus ses `ps` de 5 s ; `fermer_relais` (236–250) fait jusqu'à 50 attentes de 0,1 s. **Ce ne sont pas seulement des commandes `ps` rapides.**

La fermeture s'effectue à quatre endroits : `TestScreen.lancer_quitter_apres_la_fin` (`ui/ecrans.py:1630–1632`, retour à l'accueil à la fin d'un test de gouvernance), `TestScreen.on_unmount` (1128), `ExecutionScreen.on_unmount` (2184), puis `ConsoleApp.on_unmount` (89). Textual démonte les écrans **avant** l'évènement Unmount de l'application (`_shutdown`, `_close_all`) : la nouvelle annulation placée seulement après `Gestionnaire.fermer()` arrive trop tard. Une exception de fermeture peut aussi empêcher ce callback (ou interrompre `pop_screen()` dans `lancer_quitter_apres_la_fin`). Le `finally` entourant `app.run()` n'aide pas un exécuteur dont on attend déjà la fin.

Autres chemins oubliés : `console._ouvrir_avec_open` attend jusqu'à 10 s et peut être appelé directement dans le fil de l'interface ; `configurer_lan` garde un Transport non annulable ; `relever_et_actualiser` peut entrer dans le gestionnaire après le relevé. Une ouverture concurrente peut même reprendre après `fermer()` et ouvrir une nouvelle fenêtre, faute d'état de fermeture du gestionnaire.

Les commandes qui agissent ont une autre politique : `execution.interrompre` envoie SIGINT puis SIGTERM après 10 s ; son arrêt d'urgence peut prendre 20 s. La fin de test programmée est volontairement détachée et doit survivre (MCA-204, décision 24). Ne pas placer ces processus dans `GroupeReleves`.

**Conclusion :** la correction des relevés est pertinente, mais ne garantit pas une sortie globale en une seconde. L'utilisateur a choisi 1.1 : cette seconde vise les lectures seules ; les ouvertures et nettoyages de fenêtres et commandes peuvent durer davantage. Les garanties de propriété restent requises.

**Précision après décision, source rouverte sur le même code :** `TestScreen.repondre_sortie` (1686–1714) attend `fin`, qui seul appelle `app.exit` (1290–1294). Annuler seulement dans `exit` laisserait donc le relevé bloqué après le Oui. De plus, `TestScreen.appeler` (1193–1207) refuse les callbacks dès `fermee=True` : appeler `liberer` trop tôt empêcherait `fin` de quitter l'application. La préparation doit marquer le déroulé et libérer ses attentes sans fermer son canal de fin. `ExecutionScreen` possède la même sortie différée (2356–2365, 2259–2266). Dans Textual 8.2.8, `_shutdown` met `_running=False` avant `_close_all` (`app.py:3737–3746`) et `MessagePump.is_running` expose cet état (`message_pump.py:290–292`). Ce signal public, déjà dans `api-textual.md`, distingue le démontage global d'un retour ordinaire à l'accueil ; les tests futurs doivent en prouver l'usage, y compris sur erreur. Les hooks seuls ne suffisent pas sans cette préparation précoce.

### 3.5 Contrat d'interface

`test_console_ui.TestSources.test_ui_ne_lance_aucun_processus` interdit même l'import de `subprocess` dans `ui/` : le `except subprocess.SubprocessError` proposé échouerait au contrôle. Les erreurs de transport sont déjà traduites dans le noyau ; employer la protection générique des autres callbacks de relevé, avec une protection distincte pour `call_from_thread` après démontage, sans nouvel import interdit.

`api-textual.md` documente aussi la fermeture des fenêtres/relais au départ effectif de l'écran ou de l'application. Sa fin n'est pas une note sur `SelectionList` : elle porte identité, LAN, effets et cycle de vie des fenêtres. Les méthodes Python de préparation et l'usage des API publiques déjà listées (`exit`, `is_running`, `screen_stack`) ne nécessitent pas de nouveau nom Textual. La décision 1.1 conserve la fermeture attendue : pas de régénération de l'API prévue, ni d'assouplissement des tests. Une proposition qui changerait ce contrat devrait revenir en conception.

## 4. Lot C : états, avertissement et confidentialité

### 4.1 MCA-277

`gestes_actifs` n'active Démarrer que pour `arretee` et `coupure`, alors que `texte_ligne_etat` conseille ce geste dès `services_arretes=true`. Le remède est bien `start`, décrit aussi par le diagnostic `services-laisses-arretes`.

Matrice à couvrir : Pause, Production, Test avec et sans services arrêtés ; arrêt explicite, coupure ; état inconnu, aucun cluster, relevé en cours. `geste_visible` ne cache jamais Démarrer. `besoin_demarrage` ne doit pas être élargi : des services arrêtés ne prouvent pas que les VM sont éteintes.

`placer_curseur` garde d'abord l'ancien geste encore actif ; au premier affichage, il saute « Remettre les tests » sauf `test_coupe`, et « Quitter le test » précède Démarrer en Test. L'affirmation « Démarrer naturellement sélectionné » doit donc être limitée au premier affichage en Pause/Production sans `test_coupe`.

Le panneau doit décrire `commande_demarrer` (509–640, arrivée 586–616) : arrêt explicite mémorisé → Pause ; état du cluster Production sans marque d'arrêt explicite → Production ; Test → Pause avec traitement de fin de test. Ne pas promettre systématiquement de garder Production ni de conserver un test en cours en remettant les services en route.

### 4.2 MCA-278

`Deroule._avertir_production` ignore actuellement toutes les coupures ; le test existant fige cette omission. Une coupure avec dernier état Production doit poser la question, avec dernier état absent/null/inconnu elle doit rester prudente, avec Pause/Test elle ne la pose pas. La décision 19 d'MCA-204 et R10 justifient cette correction sans nouvel arbitrage.

`mise_en_place_confirmee=True` ne doit supprimer que « Lancer le test ? », jamais la question Production. Celle-ci précède les prérequis et toute mutation dans les deux branches du déroulé (avec/sans chapitres). Les scénarios `releve=gouvernance`, locaux **et LAN**, restent exclus. `_tableau_plateforme` doit présenter la suspension confirmée et son incertitude après coupure, uniquement avec `avec_remise=True`.

En JSON sans `--repondre-oui`, le vrai point d'entrée s'arrête déjà à « Lancer le test ? » (code 5) : ne pas exiger qu'il atteigne ensuite l'avertissement. Tester séparément la garde Production lorsque la mise en place est déjà confirmée, le refus sans aucune commande, et le parcours JSON automatique où la question est émise puis acceptée avant les effets. Le mode rejeu sans effet d'état conserve son absence de sondes/questions supplémentaires.

### 4.3 MCA-279 dans les rendus

`ZoneTexte` désactive le markup, `RenduFil` ne retire pas `=`, et `identifiants.lire_fichier_env` préserve déjà ce caractère. Les nouveaux tests de rendu sont donc des **preuves de non-régression**, pas des tests dont l'échec préalable serait attendu. Le test rouge d'MCA-279 porte sur Bash et la comparaison des deux lecteurs.

`Deroule._accueil` (884–901) émet une version privée vers l'écran ou le terminal autorisé et une version masquée vers `deroule.log`. `console.py:425` interdit les mots de passe en JSON et en fil redirigé. Vérifier aussi `records/*.json`, les sorties enregistrées et la réimpression du fil avec `abc=` ; ne pas ajouter de filtrage opportuniste ni afficher un secret réel. Les fichiers de test sont synthétiques sous un dossier jetable ; aucun `.local/secrets/` du dépôt n'est ouvert.

## 5. Faisabilité et supervision

- `code/tests/test_console_manuel.py` **n'existe pas**. Les classes `LireIndexTests`, `ParagrapheTests` et `CoherenceCatalogueTests` sont dans `test_console_catalogue.py`. Garder les 76 lignes de l'index et les ancres : modifier les paragraphes, pas la structure du catalogue.
- Les modules de tests se citent depuis `code/tests` (`python3 -m unittest test_console_…`), comme le contrôle du projet ; `test_console_fil` importe notamment `test_console_deroule` à plat. Les commandes avec chemins depuis la racine ne sont pas une recette autonome fiable.
- La résolution du venv ne doit pas masquer un échec derrière `| cut` : capturer le résultat de `console_venv_trouver` en vérifiant son code, puis extraire le champ séparé par une tabulation. `PYTHONDONTWRITEBYTECODE=1` empêche les écritures de cache dans le venv partagé. Ne rien installer en cas d'absence.
- Un clone distant ne récupère pas les commentaires ajoutés sur `main` avec un simple `pull` de la branche d'exécution. Lire le plan courant via `git show origin/main:…`, le superviseur fixant le SHA du cadrage transmis. Comparer les changements de code avec `origin/main...HEAD` (trois points), sinon les commits de suivi sur `main` apparaissent à tort comme des suppressions dans le diff.
- Vérifier la branche existante avant toute création. L'ancienne branche de documentation `origin/mca-325-console-sortie-rapide` est connue localement ; son état distant doit être rafraîchi au lancement autorisé. Ne pas créer un dossier d'exécuteur à sa place ni lire ses notes dans son clone : il livre ses preuves au superviseur, qui les inscrit sur `main` avant toute pause.
- La supervision doit vérifier indépendamment le diff et les preuves, mais ne rejoue pas un contrôle identique déjà prouvé sur le même code ; règle du 15/11. Le complet est réservé à la validation finale et ne vaut pas preuve d'écran si ces tests ont été sautés.
- Le plan et la supervision se contredisaient sur le déplacement dans `past/`. Le suivi reste sur `main`, la branche de code séparée ; aucun déplacement final ni fusion ne fait partie de cette revue. La validation future doit être limitée à ce qui a été réellement prouvé, sans convertir des doublures en mesure sur plateforme réelle.

## 6. Contre-revue d'Antigravity du 16/11

Lecture seule de `main` à `563285cc` ; `git diff --stat b30010f4 origin/main` ne touche que des documents : les références de code des sections précédentes restent valables, aux corrections de lignes près. Aucun test du projet, script de plateforme, navigateur ou cluster exécuté ; aucun secret lu.

- **Sondage de sémantique Bash, pas un test du projet.** Sous `/bin/bash` 3.2.57, sur des chaînes synthétiques, `IFS="=" read -r k v` donne : `A=abc=` → `abc` ; `A==` → vide ; `A=def==` → `def==` ; `A=a=b=` → `a=b=` ; `A=a==b` → `a==b` ; `A=` → vide ; `A` → nom `A`, valeur vide ; ` A=x` → nom avec espace, ensuite rejeté par la validation. Seuls le `=` final unique et la ligne sans `=` différencient l'ancien lecteur du nouveau.
- **Banc du statut.** Le faux `kubectl` attend `api-lente` secondes puis échoue lorsque les VM sont absentes (`test_plateforme.sh:83–85`) ; les cas existants utilisent `api-lente` = 4, un seuil < 3 s et `appels_cluster` (224–257). Avec VM éteintes, l'ancien `--work` ne fait qu'une sonde lente : avec `api-lente` = 4, un seuil de 5 s ne serait pas dépassé. D'où la preuve rouge par `appels_cluster` et la convention 4 / 3 s retenues au plan.
- **`fast.env`.** `code/tests/test_platform_folder.sh` construit déjà des `fast.env` synthétiques, leurs priorités et conflits d'identité, et figure au contrôle complet (`bin/check_all.sh:59`). `platform_folder_load` n'étant pas modifié, un nouveau test contredirait la règle du 15/11.
- **Outils des prompts.** `command -v rg` est vide sur ce Mac, sans `/opt/homebrew/bin/rg` ni `/usr/local/bin/rg` ; le même pipeline avec `grep` rend bien le dossier d'MCA-325. Les prompts et le plan emploient donc `grep`.
- **Contrat d'erreur des lanceurs.** Les appelants ne traitent que `TimeoutExpired` et `OSError` : `releve.py:80–84`, `plateforme.py:36–39` et `70–73`, `gitops_lan.py:503–504`. Un refus après fermeture d'une autre famille remonterait dans le déroulé ou le transport au lieu d'un « relevé impossible ». `lancer_script` (`releve.py:40–43`) décode en UTF-8 avec remplacement ; `Transport.call` (501–502) passe `text=True` sans encodage, donc décodage local strict.
- **Relevés de l'application.** `_ecran` crée quatre relevés (`console.py:234–245`) : `releve_plateforme`, `releve_gitops` (qui appelle `relever_gitops`, délai `DELAI_GITOPS_S` = 60 s), `releve_gitops_lan` et `choix_master_lan`. Les délais diffèrent : `plateforme.DELAI_RELEVE_S` = 20 s, `releve.DELAI_RELEVE_S` = 60 s pour les `Releveur*`.
- **Textual 8.2.8.** `worker.py:326` exécute les travaux synchrones par `run_in_executor(None, …)` ; `App.run` passe par `asyncio.run` (`app.py:2350`, `2361`). La fin du processus attend donc ces fils : le banc de sortie par processus enfant est nécessaire.
- **Marge de la seconde.** `Cadence._attendre` dort par pas de 0,25 s au plus (`releve.py:170–174`) ; ajouté au budget maximal de collecte de 0,5 s, il reste environ 0,25 s pour l'arrêt de Textual dans le pire cas. Risque à mesurer et à consigner, corrigé techniquement au §7 par l'usage direct de `arret.wait`.
- **MCA-277.** `GESTES` (`plateforme.py:18`) place Quitter le test, puis Démarrer avant Production et Pause ; `placer_curseur` (`ui/ecrans.py:311–322`) choisit donc Démarrer sans modification. `services_arretes` (`platform_mca.sh:97`) implique `rien_d_arrete` faux (Day-0:443–447), donc `deja_demarree` faux : Démarrer refait la remise en route. Arrivée : `platform_mca.sh:586–616`.
- **MCA-278.** `_avertir_production` (`deroule.py:769–790`) exclut la gouvernance (772) et ne questionne que `production` et `inconnu` ; il est appelé dans les deux branches (914 et 1080), après « Lancer le test ? » sautée par `mise_en_place_confirmee`. Le test qui fige l'omission des coupures est `test_console_deroule.py:947`.
- **Simplicité.** Le registre des processus est la solution minimale : `subprocess.run` n'expose pas son processus à un autre fil et, à l'expiration, ne tue que l'enfant direct. Des fils démons ou un `os._exit` contourneraient le `finally` de `_ecran`, le retrait de la présence et la réimpression du fil : écartés. La garde VM d'`etat_travail` devient redondante dans le chemin normal une fois `commande_etat` gardé, mais elle coûte un seul `container list` et protège l'appel direct : gardée.

## 7. Contre-revue finale du 16/11 : réexamen de 1.1 et 2.1, précisions techniques et non-collision avec MCA-373

Lecture de `main` aligné sur `ecf3285d` (code produit toujours identique à `b30010f4` ; ajout sur `main` d'MCA-373 et de la règle R17/R18 sur le travail autonome à un seul Mac isolé).

### 7.1 Vérification des désaccords du troisième superviseur et deux ajustements techniques supplémentaires

- Les constats 1 à 8 du §6 sont tous vérifiés exacts dans les sources : `grep` partout ; convention `api-lente = 4` / seuil `< 3 s` et preuve déterministe par `appels_cluster` dans `test_plateforme.sh:83–85, 224–257` ; sortie ancienne `abc|def==|ghi=|` de `load_env_file` ; retrait du doublon `fast.env` déjà couvert par `test_platform_folder.sh` ; sous-classe d'`OSError` après fermeture et conservation du `text=True` strict de `Transport.call` ; câblage des quatre relevés de `_ecran` (`console.py:234–245`) ; transitions réelles de `commande_demarrer` (`platform_mca.sh:586–616`).
- **Suppression du pas de 0,25 s de `Cadence._attendre` (`releve.py:164–174`, constat 7).** `Cadence.suivre` reçoit un `threading.Event` (`arret`). Lorsque `self.dormir is time.sleep` et `self.horloge is time.monotonic` (exécution réelle) et que `arret` possède `wait`, appeler `arret.wait(max(0.0, prochain - self.horloge()))` réveille l'attente instantanément dès `arret.set()` au lieu d'attendre jusqu'à 0,25 s, tout en conservant la boucle par pas de `0.25` lorsqu'un test unitaire injecte une horloge ou un `dormir` factice. La marge sous la seconde regagne ainsi 0,25 s sans changer aucun test existant.
- **Quatrième point d'appel de `navigateurs_gitops.fermer()` (`ui/ecrans.py:1630–1632`).** Outre les trois `on_unmount`, `TestScreen.lancer_quitter_apres_la_fin` appelle directement `self.app.navigateurs_gitops.fermer()` avant `self.app.pop_screen()` à la fin d'un test de gouvernance : un `RefusNavigateur` levé à cet endroit interromprait `pop_screen()` avec une exception UI non gérée si seul `on_unmount` était protégé. Le lot B doit traiter ce quatrième site selon le même contrat (ne pas bloquer la sortie d'écran ni masquer le refus).

### 7.2 Réexamen de la décision 1.1 du 16/11 : confirmée sans réserve

- Hors parcours visuel MCA GitOps (ou ouverture d'un lien `.local` avec `/etc/hosts` en retard), `Gestionnaire._ouverts` est vide (`navigateurs.py:295–310`) : `fermer()` est immédiat (0 ms).
- Même lorsqu'une ou deux fenêtres de démonstration sont ouvertes, `SIGTERM` sur le navigateur dédié et le relais `ssh -N -L` aboutit normalement en ~0,1 à 0,3 s ; les plafonds de 15 s et 5 s ne servent qu'en cas de navigateur figé. Attendre leur fin avant de rendre l'invite évite toute course sur le profil ou le port lors d'une relance immédiate, alors que l'option 1.2 (nettoyeur détaché en arrière-plan) créerait un vrai risque de conflit ultérieur. De même, laisser une commande active traiter `SIGINT` protège l'intégrité de la plateforme (R10). Aucun nouvel arbitrage sur 1.1.

### 7.3 Réexamen de la décision 2.1 du 16/11 : angle mort avéré sur un Mac utilisé seul et sur le panneau Arrêter (Arbitrage 3)

L'examen croisé de `plateforme.py`, `gitops_lan.py`, du Day-0 et de la règle R17 (« Travail autonome sur un seul Mac isolé », MCA-373) met en évidence un problème concret que le binaire initial `2.1` / `2.2` ne montrait pas :

1. **Verrouillage des gestes de l'accueil pendant tout le relevé (`ui/ecrans.py:258–266, 298–306`, `plateforme.py:20, 81–99`).** À chaque ouverture de la console et à chaque retour sur l'accueil (`on_screen_resume`), `self.etat` est remis à `None` : tant que `releve_en_fond` n'a pas terminé, **tous les gestes de plateforme** (`Démarrer`, `Production`, `Pause`, `Arrêter`, `Arrêter et remettre à zéro`, `Vérifier`, `Choisir le master`, `Remettre les tests à zéro`, `Désinstaller`) sont grisés (`disabled = True`).
2. **Double attente SSH inutile sur un Mac utilisé seul (`plateforme.py:521–532`, `gitops_lan.py:471–509, 791–813`, `config/mca.env:51–57`).**
   - `config/mca.env` déclare trois plateformes (`mca-cluster=10.0.0.1`, `mca-studio=10.0.0.2`, `mca-studio2=10.0.0.2`, alias `macbookpro`, `macstudio1`, `macstudio2`).
   - Étape 1 : `relever(racine)` exécute `bin/platform_mca.sh status --json`. Si le câble `10.0.0.x` est débranché (aucune interface locale sur `10.0.0.0/24`), `governance_releve_lan` (`Day-0:2734, 2949–2950`) le détecte en ~5 ms par `ifconfig` et rend `gouvernance_autre.verdict = "SANS LIEN"` sans aucun appel SSH. Si l'interface locale garde son adresse statique `10.0.0.1` alors qu'aucun Mac Studio n'est branché ou allumé (`MCA-373, research.md:115`), `governance_releve_lan` attend deux `ConnectTimeout=2` (~4 s, `Day-0:2806, 2952–2966`) et rend `verdict = "SILENCIEUSE"`, avec aujourd'hui le même objet JSON que lorsqu'un Mac répond en SSH (`RC=0`, ligne 2963) mais que son port HTTP 30080 est éteint.
   - Étape 2 : `relever_entete_lan` ignore `SANS LIEN` comme l'échec SSH et appelle inconditionnellement `adapter.observe()`. Or `Session.observe()` n'a aucun test d'interface locale : il relance d'abord `bin/platform_mca.sh status --json` en local (`Transport.identity(local)`), puis lance `ssh -o ConnectTimeout=5 macstudio1` (5 s d'expiration) et `ssh -o ConnectTimeout=5 macstudio2` (5 s d'expiration), avant de lever `Refus('Aucun partenaire demandé joignable.')`, aussitôt attrapé et jeté pour rendre le même `etat` qu'à la fin de l'étape 1.
   - **Effet visible pour l'utilisateur sur un Mac seul** : tous les gestes de plateforme de l'accueil restent grisés pendant **~11 à 13 s** câble débranché (`SANS LIEN`) et **~16 à 18 s** adresse statique présente sans autre Mac allumé, à chaque ouverture de la console et à chaque `Échap` ramenant à l'accueil. De même, cliquer `Choisir le master` ou ouvrir la présentation de `Recette rapide MCA GitOps — deux Mac` câble débranché attend ~10 à 12 s d'expirations SSH au lieu d'indiquer immédiatement l'absence du lien direct `10.0.0.x`.
3. **Consultation distante inutile à l'ouverture du panneau `Arrêter` (`ui/ecrans.py:2050–2062`, `plateforme.py:319–329, 521–532`).** `PanneauScreen.releve_travail` est l'unique appelant de `releve_plateforme(travail=True)`, et `panneau("arreter", etat, travail=travail)` ne lit **que** `travail["travail_en_cours"]` et `travail["place_a_rendre_go"]`. Appeler `adapter.observe()` (et même `governance_releve_lan` côté console) lorsque `travail=True` retarde l'affichage de « Travail en cours » de 11 à 18 s sur un Mac seul (et de plusieurs secondes sur deux Mac) pour un résultat intégralement ignoré.
4. **Pourquoi un arbitrage est requis.** Modifier ce comportement touche le périmètre fixé par la décision `2.1` du 16/11 dans `design.md` §4 et `business-rules.md` R10 (« conserver les observations distantes actuelles », lot A limité à `platform_mca.sh` et `load_env_file`). La preuve nouvelle ci-dessus justifie donc l'ouverture de l'**Arbitrage 3** (`design.md` §5) : conserver intégralement la consultation complète dès qu'un autre Mac répond effectivement, mais supprimer dans la console les sondes SSH redondantes lorsqu'aucun autre Mac n'est relié/joignable et lors du relevé local du panneau `Arrêter`.

### 7.4 Frontières strictes de non-collision avec MCA-373 (`ecf3285d`)

MCA-373 est en cours en parallèle (`MCA-373, design.md` §6). Les gardes suivantes garantissent zéro conflit de fusion :

- `code/mca/acceptance/gitops_lan.py` et `code/tests/test_gitops_lan.py` : **aucune modification dans MCA-325** (`Transport.__init__` accepte déjà `run=subprocess.run`, et toute garde éventuelle de l'arbitrage 3 vit dans `plateforme.py` et `governance_releve_lan` du Day-0, tous deux interdits de modification dans MCA-373).
- `code/mca/console/ui/ecrans.py` : MCA-373 réserve exclusivement dans `TestScreen` les lignes `1093` (`__init__`), `1116` (`on_mount`), `1184–1206` (`_dom_intact`, `jouer`, `appeler`) et `1450` (`rafraichir_haut`). MCA-325 n'intervient qu'en dehors de ces méthodes (`ChoixMasterScreen` ~369, `PresentationTestScreen` ~870, `TestScreen.on_unmount` ~1128, `lancer_quitter_apres_la_fin` ~1630, `repondre_sortie` ~1686–1714, `ExecutionScreen` ~2184 et ~2356–2365).
- `code/tests/test_console_ui.py` : MCA-373 insère uniquement dans `TestEcranTestQuestions` juste après la ligne `2424` ; MCA-325 place ses ajouts dans les autres classes et en fin de fichier.
- `docs/manuals/commands/all-commands.md` : MCA-373 ne modifie que la ligne `645` (§7) ; MCA-325 n'intervient que dans §2/§5 et §10/§11 (lignes 707–739).
