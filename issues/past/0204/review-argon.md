# Revue croisée du projet de modification — Modes plateforme, espace disque et tâche T77 (Argon)

**Date** : 27 octobre 2026  
**Périmètre vérifié** :
- [`ETUDE_MODES_PLATEFORME.md`](file:///Users/fire/code/projects/arm/mca/ETUDE_MODES_PLATEFORME.md)
- [`ARCHITECTURE_ET_DECISIONS.md`](file:///Users/fire/code/projects/arm/mca/ARCHITECTURE_ET_DECISIONS.md) (§4.1 D18/D19, §4.2 D22, §7)
- [`PLAN_AND_REVIEW.md`](file:///Users/fire/code/projects/arm/mca/PLAN_AND_REVIEW.md) (§4, §5 D22, fiche **T77** lignes 791–796, journal §8.2 lignes 1031–1034)
- **Code source confronté au plan** : [`mca-init-day0-kiac_mca.sh`](file:///Users/fire/code/projects/arm/mca/mca-init-day0-kiac_mca.sh), [`recette_mca.sh`](file:///Users/fire/code/projects/arm/mca/recette_mca.sh), [`mca_controller.py`](file:///Users/fire/code/projects/arm/mca/mca_controller.py), [`resume-and-update-kiac-ips.sh`](file:///Users/fire/code/projects/arm/mca/resume-and-update-kiac-ips.sh), [`mca/renovate/osv_db_refresh.py`](file:///Users/fire/code/projects/arm/mca/mca/renovate/osv_db_refresh.py), [`mca/console/deroule.py`](file:///Users/fire/code/projects/arm/mca/mca/console/deroule.py), [`mca/console/commandes.toml`](file:///Users/fire/code/projects/arm/mca/mca/console/commandes.toml).

---

## Verdict global

Le découpage en 4 états (**Arrêtée**, **Pause**, **Production**, **Test**) et en 4 lots (**L1** à **L4**) est **sain et cohérent avec les 23 décisions retenues**, et l'analyse de l'amplification d'écriture d'`osv-offline` par dépôt (Option M : `osv-work` en mémoire) traite la vraie cause racine du gonflement de `worker-1`.

En revanche, la vérification croisée des trois documents et du code fait ressortir :
1. **5 écarts ou contradictions documentaires** entre les trois fichiers (notamment D22 qui se contredit lui-même dans `ARCHITECTURE_ET_DECISIONS.md`, T77 restée sur les chiffres du matin dans `PLAN_AND_REVIEW.md`, et une contradiction entre §5.1 et §5.3 d'`ETUDE_MODES_PLATEFORME.md` sur la fermeture de la console dans les 5 min suivant un test) ;
2. **7 pièges techniques dans le code existant** qui feraient échouer ou dériver l'implémentation des lots L1 à L4 s'ils ne sont pas pris en compte avant codage.

---

## 1. Contradictions et écarts de cohérence entre les trois documents

### 1.1. `ARCHITECTURE_ET_DECISIONS.md` — Contradiction interne dans D22 (ligne 85)
Dans [`ARCHITECTURE_ET_DECISIONS.md`](file:///Users/fire/code/projects/arm/mca/ARCHITECTURE_ET_DECISIONS.md#L85), la cellule **D22** mélange deux versions successives de la décision :
- **Début de la cellule** : *« **Arrêter** et **Démarrer** sont deux gestes **manuels** (**Démarrer = production, tempo normal** ; la production n'est jamais implicite) »* ;
- **Milieu et fin de la même cellule** : *« Quatre états visibles sur l'accueil : **Arrêtée**, **Pause**, **Production**, **Test**. **Démarrer mène en Pause** (cluster vivant, Renovate suspendu, contrôleur sans action de fond — comme entre deux tests) »* puis *« **Démarrer après une coupure : Production → Production, Pause ou Test → Pause** »*.

**Correction à apporter** : remplacer la parenthèse du début par *« (**Démarrer mène en Pause** ; la **Production** est un choix explicite depuis l'état Pause ; après une coupure involontaire, Démarrer reprend **Production** si la plateforme était en Production, et **Pause** sinon) »*.

### 1.2. `PLAN_AND_REVIEW.md` — Fiche T77 (lignes 791–796) en retard sur `ETUDE_MODES_PLATEFORME.md`
Dans [`PLAN_AND_REVIEW.md`](file:///Users/fire/code/projects/arm/mca/PLAN_AND_REVIEW.md#L791-L796), la fiche **T77** reflète encore l'estimation du matin (`14:30-15:00`) avant l'ajout de l'état **Pause** et avant le calcul exact des rechargements `osv-offline` par dépôt (`15:20`) :
1. **Objectif d'écriture Renovate obsolète** :
   - T77 dit : *« Renovate écrit environ trois fois moins sur le disque »* et fixe le critère d'acceptation à *« écriture d'un passage de Renovate ≤ 0,8 Go (compteurs du kubelet) »*.
   - Or [`ETUDE_MODES_PLATEFORME.md`](file:///Users/fire/code/projects/arm/mca/ETUDE_MODES_PLATEFORME.md#L121-L132) (§6 et §11.3) démontre que mettre `osv-work` en mémoire supprime la copie initiale **et tous les rechargements par dépôt**, ramenant l'écriture disque d'un passage à **≈ 0,07 Go** (−95 % et non ÷3). Le critère d'acceptation de T77 devrait être **≤ 0,15 Go** (ou ≤ 0,10 Go) par passage.
2. **Périmètre du lot L4 et critères d'acceptation incomplets dans T77** :
   - T77 résume les lots à *« L4 accueil de la console »*.
   - Or dans [`ETUDE_MODES_PLATEFORME.md`](file:///Users/fire/code/projects/arm/mca/ETUDE_MODES_PLATEFORME.md#L148-L152) (§8), **L4** comprend aussi toute la mécanique plateforme de l'état **Pause** (contrôleur sans action de fond, Renovate suspendu, comportement de `--verify` en Pause, préservation de l'état par Day-0 / `--add-project` / `--reload-controller`, fin de Day-0 en Pause), l'action **« Quitter le test »** (`recette_mca.sh quitter`), l'expiration automatique 5 min après un test, la case à cocher oMLX et `plateforme_mca.sh`.
   - Les critères d'acceptation de T77 (ligne 795) ne vérifient ni l'état **Pause** (en fin de Day-0 et après Démarrer), ni `--verify` en Pause, ni **« Quitter le test »**.

### 1.3. `PLAN_AND_REVIEW.md` — Résumé de D22 incomplet dans le tableau §5 (ligne 153)
Dans [`PLAN_AND_REVIEW.md`](file:///Users/fire/code/projects/arm/mca/PLAN_AND_REVIEW.md#L153), la ligne **D22** du tableau des décisions résume : *« Arrêter / Démarrer manuels, Test à choix d'un test (pas une bascule), base de failles de Renovate en mémoire »*, sans mentionner :
- les **4 états** (`Arrêtée`, `Pause`, `Production`, `Test`),
- le fait que **Démarrer** et la **fin d'installation (Day-0)** mènent en **Pause** (avec reprise de Production après coupure si on était en Production),
- le bouton **« Quitter le test »** et l'expiration automatique à **5 min** après la fin d'un test.

### 1.4. `ETUDE_MODES_PLATEFORME.md` — Contradiction entre §5.1 et §5.3 sur la fermeture de la console dans les 5 min suivant un test
Il y a une contradiction directe entre deux paragraphes d'[`ETUDE_MODES_PLATEFORME.md`](file:///Users/fire/code/projects/arm/mca/ETUDE_MODES_PLATEFORME.md) :
- **§5.1 (lignes 91–94)** : *« À la fin normale d'un test, la console propose : **Quitter le test** (remet à zéro et passe en Pause) ou **Rester pour regarder**. Si l'on reste (**ou si l'on ferme la console**), le test se termine de lui-même **5 min après sa fin** : la plateforme passe en **Pause**, **les projets de démonstration restent visibles**… »*
- **§5.3 (lignes 115–116)** : *« Pendant un test, **ou dans les 5 min qui suivent sa fin** : fermer la console revient à "Quitter le test" (**remise à zéro, puis Pause**). »*

Si l'opérateur choisit *« Rester pour regarder »* à la fin d'un test puis ferme la console (pour aller inspecter Forgejo/Argo CD dans son navigateur), §5.3 déclencherait immédiatement `remise_a_zero` et **effacerait les projets de démonstration qu'il voulait justement regarder**, à l'inverse de §5.1 et de la décision 13.
- **Règle cohérente à retenir** :
  - **Pendant qu'un test est en cours d'exécution** : fermer la console (avec confirmation) = interrompre le test + *« Quitter le test »* (`remise_a_zero` + Pause).
  - **Une fois le test terminé (pendant la fenêtre de 5 min de « Rester pour regarder »)** : fermer la console ne lance **pas** `remise_a_zero` ; au bout des 5 min (ou dès la fin si l'on veut couper le tempo), la plateforme passe simplement en **Pause** (`tempo off` + Pause) en laissant les projets de démonstration visibles jusqu'au prochain test ou au passage en Production.

### 1.5. Petits écarts documentaires de forme
1. **En-tête d'`ETUDE_MODES_PLATEFORME.md` (ligne 6)** : indique encore *« Points encore à clarifier : §9 (deux questions) ; remarques : §10 »*, alors que le §9 (lignes 155–156) indique que les questions A et B sont réglées et renvoie au §11.
2. **Chronologie du journal `PLAN_AND_REVIEW.md` §8.2 (lignes 1031–1034)** : les entrées se suivent à `14:00-14:30`, `14:40`, `15:00`, `15:20`, puis la toute dernière ligne (1034) porte l'horodatage `14:30-15:00 CEST` (retour en arrière dans l'ordre du tableau, et fuseau `CEST` au lieu de `CET` fin octobre).

---

## 2. Pièges techniques vérifiés dans le code (par lot)

### 2.1. Lot L1 (`D18 = B` : suppression immédiate du Job Renovate dans `remise_a_zero`)

1. **Suppression asynchrone vs suppression effective du pod Renovate avant suppression des dépôts Forgejo** :
   - Dans [`recette_mca.sh`](file:///Users/fire/code/projects/arm/mca/recette_mca.sh#L439-L456) (`renovate_attendre_fin_passage`), le code actuel attend jusqu'à 180 s la fin du Job actif avant que `remise_a_zero` ou `demo_app_a_neuf` ne supprime/recrée les dépôts Forgejo.
   - Si on remplace cette attente par un `kubectl delete job ... --wait=false` (comme évoqué dans l'archive d'arbitrage), le pod Renovate continue de tourner pendant sa période de grâce SIGTERM (jusqu'à 30 s) et **continue d'appeler l'API Forgejo et de pousser des branches pendant que `remise_a_zero` détruit et recrée `demo-app`**, ce qui provoque des erreurs HTTP 404/409 ou des verrous Git corrompus.
   - **Solution requise dans L1** : supprimer les Jobs actifs avec propagation (`kc -n mca-system delete job $JOBS --ignore-not-found --cascade=foreground --timeout=30s` ou `--grace-period=5 --wait=true`) pour garantir qu'**aucun pod `app.kubernetes.io/name=renovate` ne tourne plus** au moment où `remise_a_zero` touche à Forgejo, tout en ne prenant que 2 à 5 secondes au lieu de 90 s.
2. **Impact sur `renovate_watch` et `--verify`** :
   - Dans [`mca_controller.py`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L2895-L2965) (`renovate_watch`), si l'unique Job Renovate du cluster est supprimé par `remise_a_zero`, `jobs` devient vide (`lastJob: None`, `alert: False`), ce qui est propre. En revanche, tant qu'un Job en cours de suppression a `deletionTimestamp` non nul et que son pod vient de recevoir SIGKILL (`failed > 0`), `renovate_watch` pourrait brièvement le voir en échec si la suppression n'est pas terminée avant la suite du script — d'où l'importance supplémentaire d'attendre la disparition effective de l'objet Job (`--wait=true` avec `--grace-period=5`).

---

### 2.2. Lot L2 (Option M : volume `osv-work` en mémoire sur le CronJob Renovate)

1. **Dimensionnement RAM du pod Renovate (`limits.memory: 5Gi`) face au cumul `tmpfs` + tas V8 Node.js** :
   - En Kubernetes, les octets écrits dans un `emptyDir: {medium: Memory}` sont comptabilisés par le noyau Linux dans la mémoire cgroup du pod (au même titre que la RAM des processus), et déclenchent un `OOMKilled` du pod si `RSS + tmpfs > limits.memory`.
   - Or voici le bilan mémoire réel d'un passage Renovate dans [`mca-init-day0-kiac_mca.sh`](file:///Users/fire/code/projects/arm/mca/mca-init-day0-kiac_mca.sh#L1591-L1622) et [`mca/renovate/osv_db_refresh.py`](file:///Users/fire/code/projects/arm/mca/mca/renovate/osv_db_refresh.py#L180-L195) :
     - `copy_to_work` copie les 8 fichiers `.nedb` dans `/data/osv-work` : **574 Mio** fixes en `tmpfs` ;
     - quand `@seald-io/nedb` recharge et compacte `npm.nedb` (394 Mio), il écrit un fichier temporaire `npm.nedb~` complet avant `rename` atomique : le `tmpfs` monte alors temporairement à `574 + 394 =` **968 Mio** (≈ 0,95 Gi) ;
     - le conteneur `renovate` a `NODE_OPTIONS="--max-old-space-size=3072"` (3 Gi de vieux tas V8, soit **3,5 à 3,8 Gi de RSS réel** avec le jeune tas, le code JIT, les buffers et le parsing en mémoire des 394 Mio de JSON de `npm.nedb`).
   - Cumul en pointe : `0,95 Gi (tmpfs) + 3,8 Gi (Node RSS) = 4,75 Gi` — la marge sous `5Gi` est très mince (< 250 Mio).
   - **Recommandation pour L2** :
     - ajouter `sizeLimit: 1200Mi` sur `emptyDir: {medium: Memory}` ;
     - conserver `requests.memory: 4Gi` (pour ne **pas** bloquer l'ordonnancement du pod Renovate en `Pending` sur `worker-1` qui a 16 Gi de RAM totale partagée avec SonarQube, PostgreSQL, Forgejo, Woodpecker et les jobs de réparation) et fixer `limits.memory: 5500Mi` (ou `6Gi`) — ou ramener `--max-old-space-size` à `2560`.
2. **Vérification d'espace libre dans `osv_db_refresh.py`** :
   - [`mca/renovate/osv_db_refresh.py`](file:///Users/fire/code/projects/arm/mca/mca/renovate/osv_db_refresh.py#L139-L176) vérifie `shutil.disk_usage(cfg["root"]).free` avant le téléchargement, mais ne vérifie pas l'espace de `cfg["work"]` avant `copy_to_work(cfg)`. Un contrôle explicite ou un nettoyage préalable des éventuels fichiers `*.nedb~` dans `cfg["work"]` évitera tout `ENOSPC` sur le `tmpfs`.

---

### 2.3. Lot L3 (Arrêter / Démarrer la plateforme, `fstrim` et gestion d'oMLX)

1. **Piège critique à l'étape 3 d'Arrêter : `selfHeal: true` d'Argo CD va rallumer SonarQube et PostgreSQL pendant leur mise à 0 !**
   - [`ETUDE_MODES_PLATEFORME.md`](file:///Users/fire/code/projects/arm/mca/ETUDE_MODES_PLATEFORME.md#L56) (§3 étape 3) prévoit : *« Arrêt propre des services qui gardent des données : Forgejo, PostgreSQL de SonarQube, SonarQube (nombre d'instances mis à 0, mémorisé, attente de leur arrêt). »*
   - Or dans le cluster (voir [`recette_mca.sh`](file:///Users/fire/code/projects/arm/mca/recette_mca.sh#L277-L283), `panne_sonar_on`), `sonarqube-sonarqube` et `sonarqube-postgresql` sont gérés par l'Application Argo CD `sonarqube-app` avec **`automated.selfHeal: true`**. Si le script d'arrêt fait `kubectl scale statefulset -n sonarqube sonarqube-sonarqube sonarqube-postgresql --replicas=0` sans toucher à Argo CD, **Argo CD les remet immédiatement à 1 réplica** !
   - De plus, deux autres composants écrivent sur un PVC local sur `worker-1` :
     - **Woodpecker Server** (`woodpecker-server` dans `woodpecker`, base SQLite sur `woodpecker-data`, géré par l'Application Argo CD `woodpecker-app` avec `selfHeal: true`),
     - **Le contrôleur mca** (`mca-controller` dans `mca-system`, fichier `state.json` sur `mca-state-pvc`).
   - **Solution requise dans L3** :
     - **À l'Arrêt (étape 3)** :
       1. suspendre `selfHeal` sur `sonarqube-app` et `woodpecker-app` (ou mettre `argocd-application-controller` à 0 réplica en premier),
       2. mettre à 0 réplica `mca-controller`, `woodpecker-server`, `sonarqube-sonarqube`, `sonarqube-postgresql` et `forgejo`, puis attendre la terminaison de leurs pods avant l'étape 4 (`fstrim`) et l'étape 5 (`kiac stop node`).
     - **Au Démarrer** :
       1. remettre les réplicas de `forgejo`, `sonarqube-postgresql`, `sonarqube-sonarqube`, `woodpecker-server`, `mca-controller`,
       2. réactiver `selfHeal` sur `sonarqube-app` et `woodpecker-app`.

2. **Étape 4 d'Arrêter (`fstrim`) vs interdiction de pods privilégiés pour un agent (`AGENTS.md` §3)** :
   - [`mca-init-day0-kiac_mca.sh`](file:///Users/fire/code/projects/arm/mca/mca-init-day0-kiac_mca.sh#L999-L1086) (`trim_nodes`) crée un pod privilégié `hostPID: true` (`nsenter -t 1 -m -- fstrim -av`).
   - Conformément à [`AGENTS.md`](file:///Users/fire/code/projects/arm/mca/AGENTS.md) (§3), c'est la seule exception autorisée pour `fstrim`, **mais uniquement lancée par l'opérateur humain** (jamais par un agent).
   - Comme `plateforme_mca.sh arreter` est un geste manuel de l'opérateur depuis la console, appeler `trim_nodes` est légitime ; il faut toutefois prévoir que si `fstrim` échoue (par exemple cluster déjà à moitié éteint), l'arrêt des VM (étape 5) ne soit pas bloqué.

3. **Contradiction entre §2 (relevé passif) et §4 point 6 (auto-démarrage du cluster arrêté)** :
   - [`ETUDE_MODES_PLATEFORME.md`](file:///Users/fire/code/projects/arm/mca/ETUDE_MODES_PLATEFORME.md#L78-L79) (§4 point 6) écrit : *« toute commande qui a besoin du cluster (Vérifier, ajouter un projet, lancer un test, **relevé de la console**…) et le trouve arrêté écrit "cluster arrêté : je le démarre" et lance la séquence de démarrage avant de poursuivre. »*
   - Si le **relevé de la console** (`relever()` appelé dès l'ouverture de `./console_mca.sh` ou après chaque écran) démarrait automatiquement le cluster quand il est arrêté, **ouvrir la console quand la plateforme est Arrêtée rallumerait immédiatement les 3 VM (4 minutes)** sans que l'opérateur ait choisi « Démarrer », ce qui contredit le §2 (*« La ligne d'état vient d'un relevé rapide quand le cluster répond, sinon du fichier d'état du Mac »*) et la décision 1 (*« chaque mode est à activer manuellement, pas automatiquement »*).
   - **Clarification à inscrire dans L3/L4** :
     - les commandes de **lecture d'état** (ouverture/rafraîchissement de l'accueil de la console, `./plateforme_mca.sh etat`, `./tempo_test_mca.sh [etat]`, `./recette_mca.sh etat`) sont **strictement passives** : si le cluster est arrêté, elles affichent `Arrêtée` à partir du fichier d'état du Mac et de `limactl list` sans rien démarrer ;
     - seules les commandes d'**action ou de vérification active** (`--verify`, `--add-project`, lancement d'un test, `dump.sh`, `restore.sh`, etc.) démarrent le cluster en l'annonçant si on les appelle alors que la plateforme est arrêtée.

---

### 2.4. Lot L4 (État « Pause », contrôleur, Day-0 et « Quitter le test »)

1. **Comportement exact du contrôleur en état « Pause » quand un développeur pousse du code (§5.2)** :
   - [`ETUDE_MODES_PLATEFORME.md`](file:///Users/fire/code/projects/arm/mca/ETUDE_MODES_PLATEFORME.md#L96-L108) (§5.2) indique qu'en **Pause** :
     - *« ni reprise, ni relance, ni réparation, ni fusion, ni mise en production, ni scan, ni rappel, ni maintenance du lockfile »*,
     - et : *« Un développeur peut encore pousser du code : la CI tourne, mais rien n'est fusionné ni déployé tant qu'on reste en Pause (la PR attend, et repart au passage en Production ou en Test). »*
   - Dans [`mca_controller.py`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L2429-L2535), ce n'est pas seulement la boucle périodique `reconcile_once()` qui lance des réparations et des fusions : **la route HTTP `/api/candidate-result` appelée par la fin du pipeline Woodpecker** appelle directement `validate_candidate()` (qui lance `merge_and_promote` en thread !) ou `handle_failure()` (qui lance `start_repair` en thread !).
   - **Règle précise à implémenter dans `mca_controller.py` quand `mode == "pause"`** :
     1. **Routes passives de la CI Woodpecker** (`/api/netpol`, `/api/candidate-policy`, `/api/osv-gate`, `/api/sonar-gate`, `/api/preview-request`, `/api/preview-ready`, `/api/evidence`) : restent **actives** pour que le pipeline CI d'une PR poussée manuellement puisse aller jusqu'au bout et déployer sa préproduction.
     2. **En fin de pipeline CI (`/api/candidate-result`)** :
        - si la CI est verte (`validate_candidate`, ligne 2457) : la tâche passe à `state = "validated"`, un commentaire *« Plateforme en Pause : fusion en attente de reprise (Production ou Test) »* est posé, et **`merge_and_promote` n'est pas lancé** (exactement comme le fait déjà `demo_held(state, repo, pr_number, "fusion")`) ; dès que la plateforme passera en Production ou en Test, `reconcile_merges()` fusionnera la PR automatiquement ;
        - si la CI échoue (`handle_failure`, ligne 2475) : la tâche est enregistrée en `state = "queued-fix"` (ou `rebase-wait`) mais **`start_repair` n'est pas lancé** tant qu'on est en Pause ; `reconcile_once()` lancera la réparation dès la sortie de Pause.
     3. **Boucle `reconcile_once()` (ligne 2968)** : quand `mode == "pause"`, court-circuiter `relaunch_lost_pipelines`, `expire_rebase_waits`, le lancement des `queued-fix`, `reconcile_merges`, `scan_production_due` et `sync_debt_issue` (rappels), et marquer `renovate.paused = True` / `renovate.alert = False` dans `renovate_watch` pour que la suspension normale de Renovate en Pause ne lève jamais d'alerte.
     4. **Nettoyage des préproductions (`cleanup_previews`)** : en Pause, supprimer les préproductions des PR déjà fermées/fusionnées, mais **ne pas expirer (`PREVIEW_MAX_AGE_SECONDS`) la préproduction d'une PR `validated` ou retenue** qui attend la sortie de Pause.

2. **Fin d'installation Day-0 (`--finalize`) et `--add-project` qui réactivent Renovate d'office** :
   - Actuellement, dans [`mca-init-day0-kiac_mca.sh`](file:///Users/fire/code/projects/arm/mca/mca-init-day0-kiac_mca.sh#L2356) (`validate_project_reference`), la fin de `--finalize` et de `--add-project` exécute systématiquement :
     `kc -n "${MCA_NS}" patch cronjob renovate --type=merge -p '{"spec":{"suspend":false}}'`
   - Or la décision 22 et le §5.2 stipulent :
     - qu'**en fin d'installation (Day-0)** et de **remise à zéro « plateforme »**, la plateforme doit être en **Pause** (`suspend: true` sur Renovate, contrôleur en Pause) ;
     - que **Day-0, `--add-project` et `--reload-controller` conservent l'état courant** (si la plateforme était en Pause, elle reste en Pause après `validate_project_reference`).
   - Il faut donc dans L4 que `validate_project_reference` sauvegarde l'état (`Pause` / `Production` / `Test`) avant son test de référence et le restaure à la fin (avec **Pause** comme état initial par défaut lors d'un Day-0 neuf).

3. **Mécanisme d'expiration des 5 minutes après la fin d'un test si l'opérateur a fermé la console** :
   - Si l'opérateur choisit *« Rester pour regarder »* à la fin d'un test, ou ferme la console après la fin du test, le passage automatique en **Pause** au bout de 5 minutes ne peut pas reposer uniquement sur le processus Python de la console s'il a été quitté.
   - **Solution simple et robuste** : enregistrer une échéance `test_expires_at = now + 300s` dans l'état du contrôleur (sur le même modèle que `demoHolds[...].expiresAt` qui existe déjà dans [`mca_controller.py`](file:///Users/fire/code/projects/arm/mca/mca_controller.py#L2831-L2856) via `expire_demo_holds`). Ainsi, même si la console est fermée, `reconcile_once()` bascule tout seul le contrôleur et le CronJob Renovate en **Pause** (et remet ses temporisations de test au repos) dès que les 5 minutes sont écoulées.

---

## 3. Récapitulatif des corrections documentaires prêtes à reporter

Avant de lancer l'implémentation de **T77** (L1 → L2 → L3 → L4), voici les retouches textuelles exactes à faire sur les 3 fichiers si vous les validez :

1. **[`ARCHITECTURE_ET_DECISIONS.md`](file:///Users/fire/code/projects/arm/mca/ARCHITECTURE_ET_DECISIONS.md#L85) (D22)** :
   - Supprimer `(Démarrer = production, tempo normal ; la production n'est jamais implicite)` en tête de D22 et le remplacer par `(Démarrer mène en Pause ; la Production s'active explicitement depuis Pause, ou reprend automatiquement après une coupure involontaire si la plateforme était en Production)`.
2. **[`PLAN_AND_REVIEW.md`](file:///Users/fire/code/projects/arm/mca/PLAN_AND_REVIEW.md)** :
   - **Tableau §5, ligne D22 (ligne 153)** : mentionner les 4 états (`Arrêtée`, `Pause`, `Production`, `Test`), Démarrer / fin de Day-0 → `Pause`, « Quitter le test » + expiration à 5 min, case oMLX.
   - **Fiche T77 (lignes 791–796)** :
     - remplacer *« Renovate écrit environ trois fois moins sur le disque »* par *« Renovate n'écrit plus la base OSV sur le disque à chaque passage (≈ 0,07 Go écrits au lieu de 1,62 Go, soit −95 %) »* ;
     - remplacer le critère *« écriture d'un passage de Renovate ≤ 0,8 Go »* par *« écriture d'un passage de Renovate ≤ 0,15 Go (compteurs du kubelet) »* ;
     - compléter L4 et les critères d'acceptation avec la vérification de l'état **Pause** (fin de Day-0, après Démarrer, `--verify` en Pause) et de **« Quitter le test »**.
   - **Journal §8.2 (ligne 1034)** : remettre la ligne `14:30-15:00` à sa place chronologique (ou corriger l'heure).
3. **[`ETUDE_MODES_PLATEFORME.md`](file:///Users/fire/code/projects/arm/mca/ETUDE_MODES_PLATEFORME.md)** :
   - **Ligne 6** : mettre à jour le bandeau d'état (*« Questions §9 réglées ; reste à trancher le §11 (durée de production continue sans intervention) »*).
   - **§3 étape 3 (ligne 56)** : préciser la suspension de `selfHeal` d'Argo CD (`sonarqube-app`, `woodpecker-app`) et l'arrêt de `mca-controller` et `woodpecker-server` en plus de `forgejo`, `sonarqube-sonarqube` et `sonarqube-postgresql`.
   - **§4 point 6 (ligne 78)** : retirer *« relevé de la console »* de la liste des commandes qui démarrent automatiquement le cluster (le relevé d'accueil reste passif).
   - **§5.3 (ligne 115)** : aligner sur §5.1 — fermer la console **pendant** un test déclenche « Quitter le test » (`remise_a_zero` + Pause), tandis que la fermer **après** la fin normale d'un test laisse courir les 5 min de « Rester pour regarder » avant passage en Pause sans effacer les projets de démonstration.
