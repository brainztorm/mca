# Conception — portabilité des contrôles et du diagnostic

Ce document fixe les corrections proposées après la revue contradictoire du code de `main` à `ecf3285d`, la mise à jour documentaire d'MCA-325 à `e1a32c66` et la contre-vérification du 16/11 sur l'atelier FastBookPro (`research.md` §9 : verrou retiré, formes attendues et pièges de banc ajoutés) ; `research.md` donne les preuves et les limites, `plan.md` les opérations et `supervision.md` les prompts.

La revue corrige la préparation, sans autoriser l'implémentation. Les cinq sujets restent dans MCA-373. Pas de refonte du diagnostic, de nouveau catalogue, de modification des scripts de plateforme, d'installation ou d'orchestration implicite.

## 1. Hygiène de l'outillage

Ajouter uniquement `/skills/system/` à `.gitignore`. Consigner cette tolérance d'artefacts non suivis dans `PROJECT_RULES.md` §3, sur `main` conformément aux règles du projet. Ne pas ajouter `skills` à la racine permise du contrôleur et ne pas modifier `check_project_rules.py`.

Les tests du mini-dépôt vérifient `SKILL.md` et `references/api.md` ignorés, `skills/autre/SKILL.md` toujours refusé pour racine et emplacement, et un fichier `skills/system/…/SKILL.md` forcé dans l'index toujours refusé. Cela couvre les artefacts rapportés, pas un inventaire général d'ACP.

## 2. Sélection d'une image locale pour la suite YAML

### 2.1 Objet de la sélection

La suite exécute les **sources courantes montées** dans un environnement Python local. Elle ne valide pas la fraîcheur du contrôleur installé sur le cluster. L'image construite avec les sources exactes est prioritaire ; une image de base identifiée peut servir de runtime lorsque seules les sources Python ont changé. Aucun accès réseau, build, import d'archive ou téléchargement pendant la sélection.

### 2.2 Ordre fermé

Après l'unique `container image list --quiet`, normaliser les références et trier les candidats du dépôt `docker.io/local/mca-controller` :

1. **Variable explicite non vide** : conserver le contrat actuel de `MCA_TEST_CONTROLLER_IMAGE`, référence présente obligatoire, sinon erreur MCA-288 existante.
2. **Candidat unique** : conserver le comportement historique, y compris `v1`, sans Git ni calcul. Ce chemin et la variable explicite restent contrôlés par l'inspection locale et la vérification réelle de PyYAML dans `run_yaml_suite` ; ils ne certifient pas l'identité de tout le runtime.
3. **Sources exactes** : pour plusieurs candidats dont au moins un `src-[0-9a-f]{16}`, calculer l'empreinte des quatre fichiers courants. Si présente, la retourner avant toute lecture Git.
4. **Bases Git compatibles** : sinon, choisir la référence de `HEAD`, puis celle d'`origin/main`, si elle est présente localement et si les octets du Dockerfile et du verrou pip de cette base sont identiques au disque. Il s'agit des objets déjà présents, sans `fetch` automatique. Absence de `.git`, de Git ou de révision exploitable = pas de repli Git.
5. **Sinon** : erreur avec candidats, variable de sélection et absence de téléchargement. Conserver les expressions MCA-288 déjà testées, dont `sélection locale controller ambiguë` et `absente (aucune)`.

Des modifications locales de Dockerfile ou de pip qui ne correspondent à aucune base interdisent le repli 4 ; une image exacte reste admissible. Aucun choix de « dernière image » ou de premier tag trié.

**Le fichier `.local/offline-images/versions.lock` n'intervient pas** (contre-vérification du 16/11, `research.md` §9) : sa ligne `LOCALIMAGE controller` ne porte pas les empreintes individuelles du runtime, elle n'aurait été acceptée que si elle égalait déjà la référence d'une base Git compatible, donc elle ne sélectionnait aucune image que l'étape 4 ne trouve pas ; son seul effet aurait été de préférer parfois `origin/main` à `HEAD`, deux runtimes identiques par construction. Elle est absente d'un clone neuf. La retirer supprime un helper, deux lignes de matrice et une source d'erreurs, sans perte fonctionnelle.

Forme attendue, à respecter dans `code/tests/test_gitops_yaml.py` (les messages d'erreur existants restent mot pour mot) :

```python
SOURCE_FILES = ("code/images/Dockerfile.controller", "code/images/locks/controller.pip.txt",
                "code/mca_core.py", "code/mca_controller.py")
SOURCE_TAG = re.compile(r"src-[0-9a-f]{16}")

def select_local_image(engine, code_dir=CODE):
    # … liste des images, `references`, `explicit` : inchangés …
    candidates = sorted(ref for ref in references if ref.startswith(CONTROLLER_REPOSITORY + ":"))
    if len(candidates) == 1:
        return candidates[0]
    if any(SOURCE_TAG.fullmatch(ref.rsplit(":", 1)[1]) for ref in candidates):
        exact = expected_source_reference(code_dir)          # None si un fichier courant manque ou est illisible
        if exact in candidates:
            return exact
        for reference in compatible_base_references(code_dir):   # HEAD puis origin/main, sans doublon
            if reference in candidates:
                return reference
    raise RuntimeError(...)                                  # message MCA-288 actuel, inchangé
```

La racine du dépôt est `Path(code_dir).resolve().parent` : `code_dir` vaut `<clone>/code`.

### 2.3 Hachage et helpers

`run_yaml_suite(code_dir=CODE)` transmet explicitement `code_dir` à `select_local_image`. Helpers limités à `code/tests/test_gitops_yaml.py`, bibliothèque standard :

- `source_reference(contents)` : reçoit les octets des quatre fichiers dans l'ordre de `SOURCE_FILES`. Pour chacun, chemin relatif UTF-8 puis un LF puis les octets bruts, le tout dans un seul SHA-256 ; rend `CONTROLLER_REPOSITORY + ":src-" + hexdigest[:16]`. Ne pas normaliser CRLF, espaces, encodage ou LF final. C'est exactement `hash_files` de `bin/offline_images_download_script_kiac_mca.sh` (`printf '%s\n' chemin; cat fichier`).
- `expected_source_reference(code_dir)` : lit les quatre fichiers du disque (`read_bytes`) et appelle `source_reference` ; `OSError` → `None`.
- `_git_blob_bytes(repo_root, rev, relpath)` : `Popen` de `git --no-lazy-fetch -C … cat-file -p REV:PATH`, sans shell, stdout binaire, stderr non publié, `communicate(timeout=5)`. L'option empêche le téléchargement implicite d'un objet manquant dans un clone partiel ; Git trop ancien pour cette option rend la base indisponible, sans relancer sans l'option. En timeout, terminer puis récolter ce processus Git avant de rendre la base indisponible. Ne pas lire des fichiers d'un autre clone. Les tests doublent ce helper sauf le test d'un dépôt Git jetable propre à la suite.
  Rend `None` pour tout échec (Git absent `OSError`, code non nul, timeout).
- `compatible_base_references(code_dir)` : pour `HEAD` puis `origin/main`, lire les quatre blobs ; ignorer la base si l'un manque ou si **l'un des deux** fichiers de runtime (Dockerfile, verrou pip) diffère des octets du disque ; sinon ajouter `source_reference(blobs)` à la liste rendue, sans doublon. Ne pas traiter une erreur Git comme un hash vide valide. Fichiers de runtime du disque illisibles → liste vide ; les erreurs finales gardent le diagnostic MCA-288.

Les anciens mocks de `subprocess.run` restent inchangés. Les nouveaux tests contrôlent séparément les appels Git : garder `call_count == 1` ne justifie pas une activité cachée.

## 3. TestScreen : protéger le cycle de vie

### 3.1 Contrat UI

Le comptage des enfants directs et `self._enfants_montes` sont abandonnés. Le prédicat privé de projet `_dom_intact` vérifie `not self.fermee and self.is_running and self.is_attached`. Il s'évalue **sur la boucle UI**, jamais depuis `jouer` dans le thread. Le nom désigne ici l'écran encore apte à recevoir un callback, pas une vérification de tous les sélecteurs.

- `appeler` refuse avant programmation si `fermee` ou `_app is None`. Son callback vérifie le prédicat sur la boucle, rend `False` s'il est abandonné, sinon exécute la fonction synchrone puis rend `True`. `appeler` retourne ce résultat de `call_from_thread`.
- Ne jamais absorber `NoMatches` : sur un écran vivant, un mauvais sélecteur ou un widget supprimé par erreur reste un défaut. Le contrôle de cycle de vie empêche les accès après début du démontage de l'écran.
- Le `RuntimeError` du transport de callback peut encore rendre `False` avant son entrée. Un `RuntimeError` produit par la fonction déjà entrée doit être relancé : un booléen local marquant son entrée distingue les deux chemins. Ne pas ajouter de rattrapage général des exceptions du callback.
- `jouer` conserve la présentation des erreurs ordinaires du déroulé via `fin`, avec abandon si `self.fermee`. Un `NoMatches` est relancé explicitement avant le `except Exception`, sans relecture du DOM dans le worker. Son chemin de succès passe toujours par `appeler(self.fin, …)`.
- `rafraichir_haut` commence par la même garde, ce qui protège le minuteur et ses recherches imbriquées. Pendant `on_mount`, le message pump de l'écran est actif : le premier rafraîchissement reste effectif.
- `demander_depuis_fil` reçoit désormais `False` si aucune question n'a été affichée. Aucun changement de sa boucle d'attente n'est nécessaire.

Aucun accès privé Textual ni ajout de symbole au catalogue. Aucun changement de `on_unmount`, `liberer`, `fin`, des boutons, des autres écrans ou des navigateurs.

Corps prévu pour le prédicat et le pont, à insérer uniquement dans `TestScreen` lors de l'exécution autorisée :

```python
    def _dom_intact(self) -> bool:
        return not self.fermee and self.is_running and self.is_attached

    def appeler(self, fonction, *arguments):
        if self.fermee or self._app is None:
            return False
        entre = False

        def dans_l_ecran():
            nonlocal entre
            if not self._dom_intact():
                return False
            entre = True
            fonction(*arguments)
            return True

        try:
            return self._app.call_from_thread(dans_l_ecran)
        except RuntimeError:
            if entre:
                raise
            return False
```

Dans `jouer`, ajouter `except NoMatches: raise` avant le gestionnaire générique, et le retour sur `self.fermee` dans ce dernier ; ne pas déplacer l'appel final de succès. Dans `rafraichir_haut`, remplacer sa seule garde initiale par `if not self._dom_intact(): return`, en conservant le reste du corps et son indentation.

### 3.2 Interaction avec MCA-325

Ne pas conditionner le prédicat à une marque « sortie demandée », à l'arrêt des relevés ou à un groupe fermé : après un Oui, `fin` doit encore terminer une commande et appeler `exit`. Le signal utilisé est celui du message pump de **TestScreen**, qui cesse avant la destruction de ses descendants. La préparation de sortie d'MCA-325 ne doit pas arrêter ce pump prématurément.

Le banc couvre le démontage réel avec un enfant dont le `on_unmount` attend un évènement de test : pendant cette attente, `fermee` peut être faux et le DOM partiellement présent, mais les callbacks doivent être refusés. Il vérifie aussi l'ordre inverse des suppressions imbriquées. Toutes les barrières sont libérées en `finally`, avec délais bornés ; aucun test ne tente de cliquer dans un écran volontairement détruit.

**Chemin réel de l'échec de FastBookPro** (contre-vérification sur Textual 8.2.8 installé, `research.md` §9) : à la sortie de `async with app.run_test()`, Textual appelle `App._shutdown()` → `_close_all()` → `_prune(écran)` **sans poser `app._exit`** ; `is_attached` reste donc vrai. La boucle de l'écran s'arrête (`_running = False`) puis `Widget._message_loop_exit` retire les enfants ; `on_unmount` de `TestScreen`, qui pose `fermee`, ne vient qu'après. Entre les deux, le fil du déroulé continue d'appeler `appeler` : la garde actuelle `not fermee and is_attached` laisse passer, `#haut` puis `#activite` manquent. `is_running` de l'écran est faux pendant toute cette fenêtre : c'est la garde retenue.

Pièges du banc, à respecter :

- `appeler` doit être appelé **depuis un autre fil** : `await asyncio.to_thread(ecran.appeler, fonction)`. Appelé directement depuis la coroutine du test, `call_from_thread` lève `RuntimeError` (même fil que l'application), `appeler` rend `False` et le test passerait au vert **sans rien prouver**.
- Déclencher le démontage par l'API publique `app.pop_screen()` (l'écran Test est empilé au-dessus de la présentation), **sans l'attendre tout de suite** : garder l'objet rendu, attendre l'entrée dans la barrière, faire les vérifications, libérer la barrière, puis `await asyncio.wait_for(objet, 5)`.
- Pendant la barrière, ni `pilot.pause` ni `pilot.press` : la file de l'application est occupée par le retrait. N'attendre que des `asyncio.Event` par `asyncio.wait_for(…, 5)` et des boucles bornées de `await asyncio.sleep(0)`.
- Monter l'enfant-barrière (une `Static` dont `async def on_unmount` pose un évènement d'entrée puis attend l'évènement de sortie) par `await conteneur.mount(barriere)` dans un conteneur de `compose` **autre** que celui de `#haut`, après l'arrivée de l'écran. Avant d'appeler `appeler`, attendre (boucle bornée) que `ecran.query("#haut")` soit vide : c'est la preuve que le DOM est partiellement retiré.
- Rouge attendu sur le code actuel : `await asyncio.to_thread(ecran.appeler, ecran.rafraichir_haut)` remonte `NoMatches` (ou une fonction espion est appelée et `appeler` rend `True`). Vert après correction : `False`, espion jamais appelé, et `ecran.rafraichir_haut()` appelé directement pendant la barrière ne lève rien.

## 4. Annulation GitOps LAN et preuve de nettoyage

### 4.1 États et erreurs

Une **demande d'annulation reçue** (`cancel` → `ok`) et un **nettoyage terminé** sont différents. Le protocole possède déjà `result.json` avec `nettoyage_termine` : le relire, sans modifier `worker` ni `control`.

À la sortie exceptionnelle d'une action lancée :

1. Conserver l'erreur d'action et ses codes (`143` conservé, `255` conservé dans `code_distant` avec code public 1 comme aujourd'hui).
2. Tenter `cancel` si aucune preuve terminale de nettoyage n'est déjà disponible. Refus, retour non nul, JSON invalide, `ok` différent de `True`, `OSError` ou `TimeoutExpired` ne doivent ni sauter l'attente ni remplacer l'erreur initiale.
3. Attendre le processus local avec le délai existant de 60 s, même si l'annulation échoue. Une attente expirée reste non concluante. Ne jamais tuer un processus distant non attribué ni annoncer que le bail a suffi sans résultat.
4. Si le processus est terminé, exploiter un résultat terminal déjà reçu dans cette action, sinon tenter `probe('result')` avec son délai de 15 s. Une réponse objet avec `nettoyage_termine is True` établit le nettoyage ; une simple réponse `{'ok': True}` ne l'établit pas. Une preuve terminale vaut même si l'accusé de `cancel` a été perdu.
5. Pour un `Refus`, absence de preuve = `details['nettoyage'] = 'NON CONCLUANT'` et message stderr ; preuve disponible = retirer une éventuelle ancienne clé non concluante, conserver le résultat terminal dans les détails. Le statut final du nettoyage se calcule ici, pas dans un échec intermédiaire de `probe('event')`.
6. Les exceptions inattendues et interruptions de l'interpréteur sont relancées après tentative de nettoyage, sans les convertir en succès. Ne pas remplacer l'exception initiale par une erreur de contrôle. Restaurer les gestionnaires de signaux effectivement installés dans `finally`.

`probe` traduit les erreurs de transport attendues et les JSON invalides en `Refus` attribué à la session et à l'opération de contrôle. Le `Refus` produit par `json_object` ne contient pas cette attribution aujourd'hui : l'enrichir dans `probe`, sans modifier le helper global ni changer son message/code. À la sortie exceptionnelle après lancement, compléter aussi session et opération si absentes (marqueur inattendu ou action finie avant acquittement). Les contrôles `lease`, `ack`, `cancel` exigent `ok is True`. Le refus de commande avant lancement et l'échec de création du processus ne sont pas des preuves d'une action distante commencée ; ne pas leur inventer un résultat distant. Encadrer aussi la préparation après `Popen` pour que ses erreurs passent par le nettoyage.

Le seuil de 65 s de la boucle est une limite de demande d'annulation, **pas** un budget global garanti pour tous les probes et le nettoyage. Tester `cancellation is not None`, notamment avec une horloge factice démarrant à zéro. Après dépassement, conserver le refus d'action ; une preuve terminale obtenue au nettoyage peut cependant établir que le nettoyage a fini. Aucun allongement des délais ni nouveau bail de production.

**Horloge injectable** : `run_action(transport, platform, operation, target=None, clock=time.monotonic)`, même modèle que `Session.prove(…, clock=time.monotonic)` ; tous les `time.monotonic()` de `run_action` deviennent `clock()`. Les appelants existants ne changent pas. Les tests passent une horloge locale et ne patchent **jamais** `time.monotonic` globalement (cela dérèglerait les attentes des fils et de `subprocess`).

Forme attendue des points sensibles (le reste de `run_action` est conservé) :

```python
    def probe(action, sequence=None):
        args = ['_control', session, action_id, action, *([str(sequence)] if sequence else [])]
        try:
            response = transport.run(helper_argv(transport, platform, args), env=transport.env,
                                     stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=15)
        except (OSError, subprocess.TimeoutExpired) as error:
            raise Refus('Contrôle distant en échec : ' + action, 1, session=session, controle=action) from error
        if response.returncode:
            raise Refus('Contrôle distant en échec : ' + action, 1, code_distant=response.returncode,
                        session=session, controle=action)          # plus de clé « nettoyage » ici
        try:
            value = json_object(response.stdout)
        except Refus as error:
            error.details.update(session=session, controle=action)
            raise
        if action in ('lease', 'ack', 'cancel') and value.get('ok') is not True:
            raise Refus('Contrôle distant refusé : ' + action, 1, session=session, controle=action)
        return value

    # Dans la boucle, chemin « interrompu » : une panne de lecture ne remplace pas le code 128 + signal.
        if cancelled:
            try:
                result = probe('result')
            except Refus:
                result = None
            raise Refus('Action interrompue ; résultat distant conservé.', 128 + cancelled[0], session=session, resultat=result)

    except BaseException as error:
        details = error.details if isinstance(error, Refus) else {}
        if isinstance(error, Refus):
            details.setdefault('session', session)
            details.setdefault('operation', operation)
        proof = details.get('resultat')
        cleaned = isinstance(proof, dict) and proof.get('nettoyage_termine') is True
        if not cleaned:
            try:
                probe('cancel')
            except Refus:
                pass                                   # l'accusé ne prouve rien ; son absence n'empêche pas l'attente
        try:
            process.wait(timeout=60)
        except subprocess.TimeoutExpired:
            pass
        if not cleaned and process.poll() is not None:
            try:
                proof = probe('result')
                cleaned = proof.get('nettoyage_termine') is True
            except Refus:
                pass
        if isinstance(error, Refus):
            if cleaned:
                details.pop('nettoyage', None)
                details['resultat'] = proof
            else:
                details['nettoyage'] = 'NON CONCLUANT'
        if not cleaned:
            print('Preuve NON CONCLUANTE ; nettoyage distant à reprendre : ' + session, file=sys.stderr)
        raise
```

`previous = {}` est créé avant le `try` ; le démarrage des deux lecteurs et l'installation des gestionnaires de signaux passent **dans** le `try`, et le `finally` restaure seulement les gestionnaires réellement installés. `command(...)` et `subprocess.Popen(...)` restent avant le `try` : un refus ou un échec à ce stade ne lance aucun nettoyage.

### 4.2 Bail du test d'intégration

Dans la seule copie jetable du module du faux Studio, remplacer l'expression du bail par une expiration accélérée **armée par un fichier témoin**. Ce témoin n'est créé par le faux transport qu'au moment où le parent demande l'évènement 1 (`_control … event 1`), c'est-à-dire après avoir lu le marqueur. Avant cela, les sondes de bail factices réussissent et le bail accéléré reste désarmé. Après cela, les probes simulent la coupure (`255`) et n'entretiennent plus le bail.

Cause établie de l'échec de FastBookPro (`research.md` §9) : le bail d'une seconde court dès le démarrage du faux worker ; sous la charge de `check_all.sh`, le démarrage du faux script dépasse cette seconde, le worker le termine avant l'évènement (code 143), `run_action` lève « Action en échec » sans clé `nettoyage`. Le correctif de §4.1 suffit à rendre les assertions vraies dans les deux chemins ; le témoin rend le banc **déterministe** pour qu'il prouve le chemin « coupure après l'évènement ».

Forme attendue du banc (fichier `code/tests/test_gitops_lan.py`, test de déconnexion seulement) :

```python
armed = self.root / 'lease-armed'
module = self.root/STUDIO/'code/mca/acceptance/gitops_lan.py'
original = module.read_text()
self.assertEqual(1, original.count('now - lease > 45'))
module.write_text(original.replace('now - lease > 45', 'now - lease > (1 if os.path.exists(%r) else 45)' % str(armed)))
seen, real_helper = [], lan.helper_argv
def capture(transport, platform, arguments):
    seen.append(list(arguments))
    return real_helper(transport, platform, arguments)
def cable(argv, **kw):                       # appelé juste après capture() par probe()
    arguments = seen[-1]
    if arguments[0] == '_control' and arguments[3] == 'event':
        armed.write_text('1')
    elif arguments[0] == '_control' and arguments[3] == 'lease' and not armed.exists():
        return subprocess.CompletedProcess(argv, 0, '{"ok": true}', '')
    return subprocess.CompletedProcess(argv, 255, '', 'cable lost')
transport = lan.Transport(BOOK, environ=env)    # env = dict(self.env, MCA_TEST_WORKER_EVENT_DELAY='1.5')
transport.run = cable
try:
    with patch.object(lan, 'helper_argv', capture), patch.dict(os.environ, env, clear=True), \
            contextlib.redirect_stderr(io.StringIO()) as output:
        with self.assertRaises(lan.Refus) as caught:
            lan.run_action(transport, self.platforms[STUDIO], 'prove')
    # assertions existantes + self.assertTrue(any(a[0] == '_control' and a[3] == 'event' for a in seen))
finally:
    module.write_text(original)               # AVANT la reconnexion
    armed.unlink(missing_ok=True)
```

`gitops_lan.py` importe déjà `os`. Le Popen du worker passe toujours par le faux `ssh` placé en tête du `PATH` du banc, comme dans les autres tests de `WorkerIntegration` ; ne rien changer à `helper_argv` ni au `PATH`.

Preuve que le bail reste désarmé avant l'évènement : le faux script accepte une variable de test `MCA_TEST_WORKER_EVENT_DELAY` (défaut `0`, lue comme `float`) et dort ce délai **avant** d'écrire `1.json`. Le test de déconnexion la fixe à `1.5`. Avec l'ancien remplacement `now - lease > 1`, ce délai reproduit à coup sûr l'échec de FastBookPro (rouge déterministe : `KeyError: 'nettoyage'`, aucun appel `event` dans `seen`) ; avec le témoin, l'appel `event` a bien lieu. Les autres tests ne fixent pas la variable.

Vérifier `result.json`, `nettoyage_termine`, `cancelled`, `['_control', …, 'event', '1']` présent dans `seen`, absence d'acquittement et absence de GO. La copie est restaurée avant la reconnexion parce qu'un bail accéléré resté en place terminerait aussi le worker de la reconnexion au bout d'une seconde (seconde course latente du banc actuel) ; la nouvelle session utilise le bail nominal de 45 s. Aucun SSH réel.

## 5. Diagnostic selon le contexte

### 5.1 États à distinguer

| Situation | Rapport attendu pour les pairs | Sondes de commits distants |
|---|---|---|
| API locale disponible, master autonome confirmé, sans parcours LAN, aucun SSH joignable | Absence en `info`, sans solution imposant de réveiller un pair | Aucune vers les absents |
| Même cas, aucune adresse du lien direct | Conserver l'information de lien absent | Aucune |
| Deux Mac dont un pair `ok`, troisième absent | Troisième en `info`, y compris parcours LAN | Pair connu joignable seulement |
| Pair joignable en SSH mais port de plateforme muet | Anomalie `pending` conservée | Relevé du pair autorisé |
| Slave suivant un master distant coupé | `master_layer` conserve panne/solution et appels requis | Le master reste sondé comme requis |
| Gouvernance inconnue, collecte LAN illisible ou expirée | Garder les informations manquantes ; aucune autonomie inventée | Pas de sonde optionnelle sans état LAN exploitable |
| API locale indisponible ou plateforme arrêtée | Information explicite que les pairs ne sont pas sondés dans cet état ; défauts locaux conservés | Aucune sonde optionnelle |
| Parcours `quick-start-gitops-lan`, zéro pair `ok` | Obstacle `pending` explicite, y compris table sans pair ou tous emplacements partagés | Pas de SSH supplémentaire pour maquiller l'obstacle |

Un diagnostic global peut rester `PANNE` ou `INCOMPLET` pour une cause locale ou une mesure réellement indisponible. MCA-373 retire uniquement la dégradation causée par l'absence normale des pairs ; il ne promet pas un rapport vert sans installation, moteur, image, navigateur ou service nécessaire.

### 5.2 Réalisation limitée au helper

- Initialiser dans `__init__` `self.lan_peers = {}`, `self.lan_collected = False` et `self.parcours = None`. Première ligne de `collect` : `self.parcours = parcours` ; les couches lisent `self.parcours` (aucune nouvelle signature de couche). Le parcours LAN est la valeur exacte `'quick-start-gitops-lan'`. Vider `lan_peers` à l'entrée d'une nouvelle collecte LAN ; `lan_collected = True` seulement si le JSON de la collecte LAN est exploitable.
- Si la collecte LAN rend le contrôle `table` en `info` (cette plateforme ne figure pas dans `MCA_LAN_PLATFORMS`), elle ne participe pas au réseau local : aucune sonde de pair et aucune information manquante sur les pairs.
- `governance_layer` garde les contrôles de gouvernance et `master_layer`. Une gouvernance avec `maitre == self.name` identifie le master autonome ; un rôle absent/inconnu n'est pas assimilé à ce cas.
- API disponible : mémoriser les contrôles bruts des pairs, distincts des statuts présentés. Hors parcours LAN et avec autonomie confirmée, convertir seulement le `pending` au détail exact `aucun pair de la table joignable en SSH` en `info`, solutions vides. Conserver conflits d'adresse, table/identité incohérente, SSH ou port réellement défaillant, et les états inconnus.
- Calculer les pairs `ok` en excluant la plateforme locale. En parcours LAN sans aucun `ok`, ajouter un constat agrégé `reseau-local-pair` en `pending` avec solution explicite. Les constats individuels `info` (dont emplacement partagé) restent fidèles ; il n'est pas nécessaire de promouvoir chaque ligne ni de tester un préfixe inventé.
- API indisponible : ajouter `reseau-local-pair` en `info` pour indiquer que la disponibilité distante n'a pas été sondée dans cet état local, puis l'obstacle agrégé si parcours LAN. Ne pas prétendre que les machines sont absentes ni que le master est autonome. Les autres couches décrivent l'arrêt ou la panne locale.
- Dans `demonstration_layer`, encadrer uniquement la boucle des pairs par `if self.api`, pas les contrôles navigateur, Woodpecker ou réseau du cluster. Dans cette boucle, l'ordre reste : pair local ou déjà relevé → ignoré ; pair absent de `MCA_LAN_DIRS` → `missing` actuel « dossier distant non déclaré » (cas `pair non déclaré` de `test_plateforme.sh`, qui exige `non_releves`) ; sinon seulement, filtrage selon le contrôle LAN brut ci-dessous.
- Un pair optionnel n'est sondé que sur contrôle brut `ok` ou détail commençant par `ne répond pas à `, qui correspond au chemin SSH déjà validé. Un état connu absent, partagé ou incohérent ne déclenche pas de second SSH. Un contrôle absent/inexploitable produit une information manquante avec identifiant existant, sans inventer une absence normale. `remote_checked` évite de refaire le contrôle du master requis.
- Une sonde autorisée qui échoue après un premier constat de joignabilité garde son `non_releves` : c'est une perte de mesure réelle, pas une absence connue dès la collecte.

Les tables des fixtures utilisent des espaces. Le manuel `diagnostics.md` conserve exactement ses identifiants. `bin/platform_mca.sh`, le Day-0 et `test_plateforme.sh` restent inchangés.

## 6. Frontière avec MCA-325

Interdits MCA-373 : tous les scripts `bin/`, `test_plateforme.sh`, `releve.py`, `plateforme.py`, `console.py`, `deroule.py`, `navigateurs.py`, `ui/app.py`, `api-textual.md`, son générateur et `docs/architecture/overview.md`.

Dans `ecrans.py`, seules les méthodes indiquées au §3 sont touchées ; dans `test_console_ui.py`, les ajouts restent dans `TestEcranTestQuestions` à l'ancre citée au plan. Le manuel ne change qu'au paragraphe de la suite YAML de §7. Les lignes à `ecf3285d` sont des repères, jamais des instructions d'édition numérique.

MCA-325 à `e1a32c66` réserve désormais explicitement ces zones et laisse `fin` actif pendant sa préparation de sortie. Sa modification de `TestScreen.lancer_quitter_apres_la_fin` reste hors des méthodes d'MCA-373, mais entre dans la revue sémantique des sorties. Son option 3.1 sur les attentes réseau a été approuvée dans MCA-325 (plan sur main à `b5057827`) ; elle ne change pas le périmètre présent. Aucun arbitrage MCA-325 ne reste à demander au titre de cette ancienne mention.

Avant de lancer le lot 2, lire les dernières modifications et le plan d'MCA-325 depuis les refs du **propre clone**. Si elles empiètent sur ces méthodes ou changent leur contrat, arrêter ce lot et faire réconcilier les plans ; ne pas modifier MCA-325, son clone ou sa branche. Le premier ticket prêt est validé indépendamment avec `main`. Tant qu’MCA-325 reste sur sa branche, sa fin et une exécution combinée ne sont pas des prérequis d’MCA-373. Lors de l’intégration du second ticket, comparer les arbres et vérifier le comportement combiné de fermeture avec `fin`, même sans conflit textuel. Si MCA-325 est déjà intégré à `main` au moment de cette validation, son code devient naturellement une partie du contexte à vérifier. Aucun changement dans le clone ou le suivi de l’autre agent.

## 7. Autorisation 1 accordée — environnement local pour vérifier la console

**Décision : option 1.1 approuvée par l’utilisateur le 16/11/2026**, accord cité dans le fil. Installer dans le clone de l’exécuteur, vérifier, puis réaliser le lot console sans remise intermédiaire. Les options ci-dessous gardent le contexte de la décision ; aucune réponse supplémentaire n’est attendue.

### Présentation fonctionnelle

1. **De quoi parle-t-on ?** Vérifier que l'écran de suivi des tests se ferme sans erreur et que ses boutons/questions restent utilisables avant fermeture.
2. **Problème et cas précis.** Les corrections YAML, nettoyage LAN et diagnostic sont validées sur la branche. Le clone de l'exécuteur sur Mac-001.lan ne contient pas les bibliothèques nécessaires aux tests de l'écran ; aucun environnement extérieur autorisé n'est connu. Cela empêche de prouver la correction console, sans remettre en cause les étapes acquises.
3. **Résultat recherché.** Donner à l'exécuteur les bibliothèques exactes du projet dans son propre clone, puis lui permettre de réaliser et vérifier le lot console déjà planifié, sans nouveau retour utilisateur entre une installation réussie et ce lot.
4. **Réponses proposées.** 1.1 installe ces bibliothèques uniquement dans le clone, les vérifie, puis enchaîne le lot console ; 1.2 conserve le clone tel quel et reporte ce lot jusqu'à disponibilité d'un environnement autorisé.

### Situation actuelle et question

Retour de l'exécuteur : machine Mac-001.lan, clone /private/tmp/mca-373-exec-codex (équivalent /tmp/mca-373-exec-codex), interpréteur .local/venv-console/bin/python absent, aucun environnement extérieur connu et autorisé. Aucun paquet installé ni test console lancé.

**Question 1 : autoriser l'installation locale des dépendances de console dans ce clone, leur contrôle, puis l'exécution du lot 2 décrit au plan, sans remise intermédiaire si les prérequis sont verts ?** L'installation nécessite l'accord de l'utilisateur : AGENTS.md §1, « Rien installer sur la machine (…) sans accord ». Les validations antérieures et le simple accord sur un plan n'autorisent pas une installation.

### Options

| Option | Développeurs | Administrateur | Applications dans la chaîne | Coût et réversibilité |
|---|---|---|---|---|
| **1.1 — Installer dans le clone puis réaliser le lot console (recommandé)** | L'exécuteur télécharge les versions/empreintes imposées, vérifie l'environnement puis réalise les tests de l'écran ; un seul retour après le lot | Aucun geste manuel ; dépendances isolées dans le clone, aucun Python système ou cluster modifié | Aucun déploiement, aucune modification des applications | Téléchargement et espace disque du venv ; volume et durée non mesurés. Environnement jetable, retrait possible ultérieurement sur demande |
| **1.2 — Différer la console** | Le lot console et sa preuve restent en attente | Aucun téléchargement ni nouvel espace occupé ; un environnement autorisé devra être fourni ultérieurement | Aucun effet sur les applications | Pas de coût immédiat ; reprise possible quand le prérequis existe |

### Sans décision, recommandation et travaux concernés

L’option **1.1 est retenue**. L’installation et le lot console sont autorisés dans le clone de l’exécuteur ; les prérequis techniques doivent encore être vérifiés lors de leur exécution. Les étapes acquises restent acquises.

Après accord 1.1, l'exécuteur installe et vérifie, puis poursuit directement le lot 2 si conforme. L'autorisation ne couvre ni fusion, ni installation globale, ni changement de versions, ni accès à un autre clone, ni opération de plateforme. L'intégration et l'atelier restent au lot 4. La préparation du prompt, la revue des références et le suivi peuvent avancer avant l'accord ; aucune commande d'installation n'est exécutée par la présente préparation.

### Détails techniques pour l'agent

Lecture de bin/console_mca.sh : installer() crée .local/venv-console avec python3 -m venv, puis pip --require-hashes --only-binary :all: --no-cache-dir avec config/requirements-console.txt ; aucun --forcer prévu. Le script et platform_folder_load n'appellent pas de commande cluster sur ce chemin. Ces fichiers sont identiques entre la branche MCA-373 à d281ba60 et le main examiné. MCA-325 à ecb2fbcd ne porte encore que son lot A : aucun changement de TestScreen à ce SHA ; relire ses refs avant le lot console selon le plan.

Commande préparée pour l'exécuteur, **autorisée par l’accord 1.1 consigné au fil**, depuis son propre clone sur Mac-001.lan, avec le Python Homebrew déjà utilisé pour ses tests :

```bash
cd /private/tmp/mca-373-exec-codex || exit 1
export PATH=/opt/homebrew/bin:$PATH
export PYTHONDONTWRITEBYTECODE=1
python3 -c 'import sys, tomllib; assert sys.version_info >= (3, 11)' || exit 1
/bin/bash bin/console_mca.sh --installer || exit 1
/bin/bash bin/console_mca.sh --verifier || exit 1
```

Compléter par la vérification de **tous** les pins de supervision.md §2 avec le venv de ce clone ; --verifier seul vérifie Textual, pas l'ensemble des versions. Puis appliquer plan.md §2, son périmètre de deux fichiers et ses contrôles ciblés. Si Python, réseau, roue compatible ou empreinte manque : relever l'erreur, ne pas installer d'autre Python ni changer un pin pour contourner. Aucun check_all.sh avant la validation finale et aucun rejeu des étapes précédentes non touchées.

### Dépendances prises en charge par le projet

La demande accompagnant l'accord impose de prévoir les bibliothèques nécessaires au fonctionnement et aux tests dans le projet ou dans sa préparation reproductible. L'existant répond déjà au parcours plateforme : config/requirements-console.txt contient les versions et empreintes, bin/console_mca.sh télécharge dans le venv du clone, bin/setup_mca.sh appelle cette installation via action_console à l'étape 4/13. Un git clone ne reproduit pas les fichiers ignorés de ce venv ; la préparation d'un clone de tests doit donc appeler cette procédure avant les tests d'écran. Le lancement console est complété en ce sens, pas par une copie des bibliothèques d'un autre agent.

Limite actuelle relevée : bin/check_all.sh résout un environnement existant ou annonce les tests d'écran SAUTÉS ; il ne télécharge pas lui-même les dépendances. Cette préparation n'est donc pas une nouvelle promesse d'installation automatique par check_all.sh. Le contrôle complet exigé par MCA-373 doit disposer du venv et ne peut être validé avec ces sauts. La précision utilisateur suivante étend l'exigence à la commande publique elle-même (§8) ; la seule préparation du clone de l'exécuteur ne la satisfait pas.


## 8. Lot 3C — dépendances de console préparées par le contrôle complet

### 8.1 Résultat fonctionnel et choix retenu

Un humain lance `bin/check_all.sh` depuis un clone sur un Mac équipé des outils de développement nécessaires. La commande réutilise les bibliothèques conformes ou prépare le venv local avec l'installateur du projet, puis lance les tests d'écran. Une installation impossible fait échouer le contrôle ; jamais de verdict complet vert accompagné de tests d'écran omis pour cette raison. La première préparation nécessite l'accès aux paquets. Python, shellcheck, le moteur et les images restent des prérequis de la machine ; ce lot n'installe pas un atelier entier.

Choix : réutiliser `bin/console_mca.sh --installer`, qui impose versions et empreintes, et préparer **sous le verrou existant de l'ordonnanceur**, avant la découverte des tests. Une installation shell avant ce verrou provoquerait des écritures concurrentes ; un second installateur ou une copie de bibliothèques créerait deux procédures à maintenir. Aucun nouveau paquet, pin, catalogue de commandes ou mécanisme de verrouillage.

L'accord 1.1 couvre toujours la préparation locale et le lot 2. Le présent plan 3C est préparé à la demande de l'utilisateur ; son exécution est autorisée lorsqu'il transmet le prompt d'exécution contenant cet accord, pas par la seule publication de ce document.

### 8.2 Contrat du helper

Conserver `console_venv_trouver` et son interface actuelle, utilisés aussi par MCA-325 : aucune installation lorsqu'on source ce fichier ou appelle ce résolveur. Ajouter dans `code/mca/tools/console_venv.sh` deux fonctions :

- `console_venv_verifier RACINE PYTHON` : lecture seule, code 0 si Python >= 3.11, import de Textual réussi et **chaque** paquet de `config/requirements-console.txt` à sa version exacte ; code non nul avec diagnostic sinon. Lire les pins du fichier, jamais une liste de versions recopiée. Un fichier absent, illisible ou sans pins échoue. Utiliser la bibliothèque standard du Python candidat (metadata/pathlib/re), sans installer quoi que ce soit ; les empreintes sont imposées au téléchargement par l'installateur, pas prétendument revérifiées par metadata. Aucun changement de `--verifier` de la console, qui garde son contrat actuel plus limité.
- `console_venv_preparer RACINE` : code 0 et **une seule ligne** `PYTHON<TAB>RAISON` sur stdout, diagnostics et sortie de l'installateur sur stderr ; code non nul sans ligne de succès sinon. Pas de pipeline masquant les codes retour.

Ordre de choix préservé : venv local du dossier, chemin explicite `MCA_VENV_CONSOLE`, origine Git locale aux requirements identiques. La nouvelle préparation contrôle les versions réelles avant de réutiliser un candidat. Cas précis :

| Situation | Réponse |
|---|---|
| Local conforme | Réutiliser ; aucun appel pip, même sans réseau |
| Local présent mais incomplet/non conforme | Une tentative de l'installateur local, puis vérification complète ; échec explicite si toujours invalide |
| Pas de local, variable explicite renseignée | Vérifier ce chemin ; conforme : réutiliser ; absent/invalide : erreur indiquant de corriger ou retirer la variable, sans installation ni repli silencieux |
| Pas de local ni variable explicite, origine locale compatible et conforme | Réutiliser en lecture seule ; ne jamais modifier l'origine |
| Aucun candidat ou origine locale non conforme | Préparer uniquement le venv du clone courant ; expliquer pourquoi le candidat d'origine n'est pas retenu |

« Local présent » inclut un répertoire incomplet sans Python exécutable. Si la tentative échoue (Python cassé, réseau, wheel, empreinte, droits), conserver le diagnostic et le code d'échec. Aucun `--forcer`, aucune suppression/recréation imposée, modification globale ou recherche d'autres clones. Tous les chemins sont quotés, espaces compris. L'installateur existant reste inchangé et n'est appelé qu'une fois par préparation nécessaire. Vérifier encore le venv **local** après installation, sans repli vers un autre environnement qui cacherait son échec.

### 8.3 Branchement dans le contrôle et cycle de vie

`bin/check_all.sh` garde ses options publiques. Après leur analyse (donc après la sortie de l'aide), vérifier que python3 existe et vaut au moins 3.11 : sinon diagnostic clair de prérequis et code 1, sans installer un autre Python. Ensuite, il déclare inconditionnellement le contrôle `--ecran ... "$PWD/.local/venv-console/bin/python" test_console_ui` (sur une ligne, pour le garde-fou d'inventaire existant) et passe un indicateur interne anglais `--prepare-console` à `lancer_controles.py`. Retirer le résolveur exécuté dans le shell et les deux mentions de tests d'écran absents/sautés. Ne pas retirer le support générique de `--mention` de l'ordonnanceur.

Dans `main` de l'ordonnanceur, après `prendre_verrou()` et avant `lancer_cible`, lecture de durées, découverte, photographie ou lancement de contrôles :

1. Si `--prepare-console` absent, garder le comportement de l'ordonnanceur générique (ses tests avec modules factices restent valables).
2. Vérifier que la déclaration `ecran` de `test_console_ui` et le fichier `code/tests/test_console_ui.py` existent ; sinon erreur avant toute installation.
3. Créer un dossier temporaire privé dans `/tmp` pour le résultat. Lancer la préparation comme une `Tache` via `executer(..., direct=True)`, pour bénéficier des groupes de processus, de `EN_COURS` et de l'interruption existants. Commande shell fixe : sourcer le helper, appeler `console_venv_preparer` avec la racine, rediriger **seulement son stdout** dans le fichier résultat. Transmettre chemins par arguments positionnels à `/bin/bash -c`, jamais par interpolation de texte shell. Le stderr de l'installation reste visible dans le journal de l'utilisateur.
4. Si interrompu : code 130 selon la convention actuelle ; si échec, résultat absent/malformé ou Python non exécutable : diagnostic et code 1, aucune suite lancée et aucun verdict vert. Ne pas fabriquer une tâche réussie ou un saut. Nettoyer le temporaire et libérer/fermer le verrou sur ces sorties anticipées. Respecter `ARRET` avant de démarrer la préparation et après son retour.
5. À succès, remplacer seulement le Python de la déclaration `ecran` de `test_console_ui` par celui de la ligne résultat et afficher sa provenance ; poursuivre le chemin existant, verrou toujours détenu.

Pas de nouvel appel subprocess non surveillé pour pip, pas de nouveau gestionnaire de signaux et pas de nouveau verrou. Les descendants de l'installateur appartiennent au groupe du processus surveillé. Les tests doivent prouver qu'une interruption ne laisse ni installateur ni descendant actif. Ne pas compter la préparation comme des tests exécutés ni la faire entrer dans les durées/caractéristiques des tests.

`--sequentiel` utilise cette même préparation. `--cible` prépare aussi l'environnement avant la sélection : elle peut découvrir des tests d'écran et retomber sur le complet si la carte manque. Cela ne force pas à jouer des tests non sélectionnés. `--help` et une option invalide sortent avant le lancement de l'ordonnanceur : aucune préparation ni réseau. Deux lancements attendent sur le même verrou ; le second revérifie l'environnement après le premier et n'installe rien s'il est devenu conforme.

### 8.4 Documentation et frontière MCA-325

Mettre à jour les passages du contrôle complet dans `docs/testing/strategy.md`, `docs/manuals/commands/all-commands.md` §7, `docs/architecture/inventory.md` (ligne du lanceur) et `docs/manuals/administrator/operating-principles.md` (contrôles de console). Décrire préparation automatique locale, première connexion nécessaire, réutilisation, échec explicite et modes ciblé/séquentiel. Corriger dans ces seuls passages les anciennes phrases « après toute modification » selon les règles actuelles. L'aide/en-tête du lanceur et la docstring de l'ordonnanceur doivent annoncer l'écriture possible dans `.local/venv-console/` et le téléchargement initial ; les autres effets restent inchangés.

MCA-325 à `ecb2fbcd68753967532f813fc3ecf35ec3c35a08` ne modifie aucun des trois fichiers de code de 3C. Son plan prévoit le manuel §10/§11 pour B/C ; 3C ne touche que §7, hors paragraphe YAML déjà corrigé. Relire les nouveaux diffs publiés avant exécution ; une évolution sans recouvrement ne bloque pas la session. Une collision réelle de contenu ou de contrat nécessite une réconciliation, pas une fusion improvisée. Aucun changement du dossier MCA-325.
