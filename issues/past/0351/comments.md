## 2026-11-02 12:05 — utilisateur
Message écrit dans la conversation, cité mot pour mot.

« Actuellement la plate-forme MCA n'est pas démarrée sur ce Mac. Je vais dans la console. Je n'ai pas la possibilité de démarrer la plate-forme. Ce n'est pas normal. Regarde pourquoi et ce qu'il faut corriger pour que je puisse démarrer la plate-forme depuis la console comme c'est prévu. »

## 2026-11-02 12:05 — Claude (Opus 5.5, recherche)
Issue créée pour prendre note de la demande ci-dessus. Recherche faite en lecture seule : rien n'a été modifié ni démarré, ni sur le cluster ni dans le dossier de travail ; la console ouverte par l'utilisateur (processus 54103, lancée à 11 h 48 depuis `/Users/fire/code/projects/arm/3/mca`, branche `mca-310-spec`) n'a pas été touchée. Constats et mesures dans `research.md`, correction proposée dans `design.md`. Aucune question à trancher : la correction rétablit le comportement déjà spécifié par MCA-204. Elle attend le feu vert de l'utilisateur (règle n° 1).

Preuves principales (commande → résultat) : `kiac get clusters` → `mca-cluster 0/2 stopped` ; `bin/platform_mca.sh status --json` (branche `mca-310-spec`) → `"etat":"inconnu"`, `"source":"mac"`, en 55 s ; relevé de la console appelé à part (`plateforme.relever`) → `{'etat': 'inconnu', 'erreur': 'délai dépassé (20 s)'}` en 20,06 s, gestes actifs `('tests', 'commandes', 'quitter')` ; même relevé avec un fichier d'état factice dans `/tmp` (`MCA_ETAT_FICHIER`, `arretee: true`) → `"etat":"arretee"`, en 56 s ; `kubectl --request-timeout=6s get nodes` → 30 s, cinq fois « Couldn't get current server API group list » ; `kubectl --request-timeout=5s get --raw /livez` → 5 s ; `container list -a` → les deux machines `stopped`, en moins d'une seconde.

Branche `mca-351-console-demarrer` créée depuis `origin/main` dans un clone jetable de `/tmp`, puis poussée : le dossier de travail est celui d'MCA-310 et la console de l'utilisateur y tourne, il n'a donc pas changé de branche (règle de `main` : jamais le dossier d'une autre issue). Documentation seule : aucun contrôle de code.

## 2026-11-02 12:20 — utilisateur
Message écrit dans la conversation, en réponse au compte rendu de la recherche, cité mot pour mot ; la ligne de séparation du journal collé, illisible, est abrégée.

« - OK ce que je comprends c'est qu'en fait on a déjà la commande qui sert à démarrer la plate-forme donc ce n'est qu'un souci de détection de la commande qui sert à savoir si on doit utiliser la commande manuelle que tu m'as donné pour démarrer maintenant, la "sonde" qui pose problème ... c bien ça ? »

« - je viens d'effectuer un démarrage manuel en suivant tes indications "Pour démarrer dès maintenant". La plate-forme semble bien démarré néanmoins en faisant une vérification j'ai ce résultat : »

```text
12:18:00
• Lancement: bin/mca-init-day0-kiac_mca.sh --verify
[ligne de séparation]
DAY-O KIAC: FORGEJO + WOODPECKER + ARGO CD + MCA (mode : verify)
=== Vérification des entrées et des prérequis ===
v Entrées valides, prérequis présents.
Erreur : référence de l'image Locale 'controller' absente de
/Users/fire/code/projects/arm/3/mca/.Local/offline-images/versions.lock : relancez le
script de téléchargement.
Erreur: installation interrompue (code 1, ligne 557). Le script est relançable.
12:18:00
* Terminé code 1 en 0.2 s. Journal :
/tmp/mca-console/20261102-121800-commande-day0-verify/sortie.log. Échap pour revenir.
```

« Propose-moi les corrections nécessaires et mets-toi sur le bon ticket : MCA-351 »

## 2026-11-02 12:45 — Claude (Opus 5.5, recherche et planification)
Reprise de l'issue après l'agent de la recherche, sur sa branche `mca-351-console-demarrer` : le dossier `/Users/fire/code/projects/arm/mca` est passé de `main` à cette branche, sans autre changement. Relevés en lecture seule : rien n'a été modifié sur le cluster, ni dans un autre dossier.

Réponse à la première question : oui. La commande de démarrage existe et marche ; seul le relevé d'état (la « sonde ») que la console lit pour savoir quels gestes proposer est en défaut : trop lent sur une plateforme arrêtée, et aveugle aux machines virtuelles. La console, ses règles et Démarrer ne changent pas.

Démarrage manuel de l'utilisateur, d'après le journal de la console (`/tmp/mca-console/20261102-121415-commande-plateforme-demarrer/sortie.log`) : `bin/platform_mca.sh start --for-pause` ; mot de passe du Mac demandé pour `/etc/hosts` ; « GO : la plateforme est démarrée (pause). » ; « Plateforme démarrée en 3 min 18 s ».

État de la plateforme à 12:27 : `bin/platform_mca.sh status` → « EN PAUSE depuis 10 min », en 0,8 s ; bloc « santé du cluster » → deux nœuds `Ready`, aucun pod en défaut, six applications Argo CD `Synced Healthy`, Forgejo `HTTP 200`, 236 Gio libres sur le Mac.

Vérification de 12:18 : arrêt au contrôle des entrées, avant tout contrôle de la plateforme. Le message n'existe que sur la branche d'MCA-310 (`git grep -n "absente de"` sur `origin/main` puis sur `origin/mca-310-spec` : `local_image_ref`, `bin/mca-init-day0-kiac_mca.sh:550` de cette branche, lancée pour le mode `verify`, ligne 2914). Ce code lit les noms des images de MCA dans les lignes `LOCALIMAGE` du cache d'images ; le dossier de la console n'a pas de cache, et celui de `/Users/fire/code/projects/arm/mca`, fait avec `main`, n'en a aucune (21 `IMAGE`, 4 `CHART`, 4 `PKG`, 3 `SRC`, 10 `SRCFILE`).

La plateforme d'aujourd'hui a été installée depuis `/Users/fire/code/projects/mca_test/mca` (fil d'MCA-313, entrée du 01/11 19:21 ; espaces de noms créés le 01/11 entre 17:56 et 18:05 UTC ; contrôleur `docker.io/local/mca-controller:v1`, donc le code de `main`) : c'est ce dossier qui garde le cache d'images, le jeton Woodpecker et les mots de passe dont `--verify` a besoin. Il n'a pas été lu (MCA-324). Commande pour vérifier la plateforme : `cd /Users/fire/code/projects/mca_test/mca && bin/mca-init-day0-kiac_mca.sh --verify`.

Documents mis à jour : `research.md` (§4 ; §5 et §6 nouveaux) ; `design.md` (§2.2 : `/readyz` au lieu de `/livez`, « ok » en 0,02 s sur la plateforme en marche ; §2.3 et §2.6 hors du plan, règle n° 4 ; §2.5 précisé ; §5 nouveau : la vérification, aucune correction de code) ; `issue.md` (Contexte). Plan écrit sans attendre qu'on le demande, comme le veut MCA-342 quand l'utilisateur prend une issue en main et demande les corrections : `plan.md` et `supervision.md`, lot A (tests, code, documents : sous-agent) et lot B (essai réel : session ouverte par l'utilisateur).

Aucune question à trancher. L'issue garde l'étiquette `question` : le plan attend le feu vert de l'utilisateur (règles n° 1 et 3). Documentation seule : aucun contrôle de code ; contrôle des règles du projet lancé avant le commit.

## 2026-11-02 13:05 — utilisateur
Message écrit dans la conversation, après le compte rendu de 12:45, cité mot pour mot.

« Je viens d'exécuter "cd /Users/fire/code/projects/mca_test/mca && bin/mca-init-day0-kiac_mca.sh --verify" la fin de cette vérification n'est pas ergonomique pour l'utilisateur il faut dire clairement si tout marche correctement ou pas. il s'agit simplement de bien informer l'utilisateur pas de modifier le code etc. c'est juste une histoire de message je pense. »

« OK pour tes recommandations et ton plan sinon. Donne-moi ensuite le prompt à donner à sonnet »

## 2026-11-02 13:10 — Claude (Opus 5.5, supervision)
Accord de l'utilisateur pour réaliser MCA-351 : « OK pour tes recommandations et ton plan sinon. Donne-moi ensuite le prompt à donner à sonnet ». Option retenue : `plan.md` et `supervision.md` du commit `9fd32a1` (lots A et B), avec les recommandations de `design.md` (`/readyz` ; §2.3 et §2.6 hors du plan ; aucune correction de code pour la vérification lancée hors du dossier d'installation). Étiquette `question` retirée ; l'issue passe dans `present/` (commit à part, qui ne fait que déplacer), puis reçoit l'étiquette `in progress`.

Façon de confier les lots : l'utilisateur donne lui-même les prompts à une session Sonnet qu'il ouvre dans `/tmp/mca351-execution`, lot A compris ; aucune orchestration (règle n° 2). Cette session Opus, dans `/Users/fire/code/projects/arm/mca`, prépare le clone d'exécution, vérifie chaque lot selon `supervision.md` §4, puis donne le prompt suivant. `supervision.md` mis à jour en ce sens (§1.1, §2), et le prompt du lot A précisé : chaque commande Bash est un nouveau shell, la valeur de BASE se note et se recopie ; l'environnement de la console relié par `.local/venv-console` est permis.

La remarque sur la fin de `--verify` est un autre sujet : elle devient MCA-352, sur sa propre branche.

## 2026-11-02 13:33 — Claude (Sonnet 5.5, exécution)
Lot A arrêté avant le commit : la réalité contredit le plan (règle de la mission : s'arrêter, écrire le constat, poser la question). Aucun commit de code ; les modifications du lot A sont dans le dossier d'exécution, non commitées. Commit de départ (BASE) : `26ee5aa46d52644c0eb02801417449ff62a00a47`.

Fait et vérifié : les trois cas A, B et C de `code/tests/test_plateforme.sh` (avec l'entrée `get --raw /readyz` du faux `kubectl` et l'attente `api-lente`) échouent sur l'ancien script (copie de BASE par `git archive`, nouveau test copié dedans) : EXIT=1, trois lignes KO, et elles seules : « KO  etat A : 5 s … appels : kubectl … get nodes », « KO  etat B : 4 s … appels : kubectl … get nodes », « KO  etat C : … appels : kubectl … get nodes », puis « ÉCHEC ». Avec le code du plan §2.2 (`api_repond` en `get --raw /readyz`, `etat_releve` machines d'abord, `etat_travail` par `api_repond`), `code/tests/test_plateforme.sh` donne « TOUS LES TESTS DE platform_mca.sh RÉUSSISSENT ». `docs/manuals/commands/all-commands.md`, rubrique `status`, est réécrite ; la skill `doc-check` n'a trouvé aucun autre document faux.

Constat qui bloque, relevé par `bin/check_all.sh --cible` : un échec dans `code/tests/test_console_confirmations.py`, cas `setup` (`test_chaque_script_refuse_sans_terminal_ni_confirm_et_sans_rien_appeler`) : « appels aux outils avant la confirmation ['container list -q', … ×9] ». Cause : avant sa question « Installer ? », `bin/setup_mca.sh` lit l'état de la plateforme (`etat_plateforme`, ligne 254, `platform_mca.sh status --json`) ; `etat_releve` lit maintenant les machines d'abord, par `vms_en_marche`, c'est-à-dire `container list -q`. Cette lecture seule n'est pas dans la liste des lectures permises pour `setup` (`LECTURES_PERMISES`, ligne 40 de `test_console_confirmations.py`). Le plan (§3) ne prévoyait pas ce fichier : le contrôle complet ne peut pas être vert sans une décision, donc pas de commit de code.

Correction faite, dans le plan : `bin/platform_mca.sh` — `shellcheck` (SC2329, « fonction jamais appelée ») signalait `kc` d'`etat_releve`, qui n'est plus appelée directement mais l'est par `plateforme_cm_cle` et `plateforme_etat_deduire` (Day-0, lignes 174 à 183) ; ajout de `# shellcheck disable=SC2329` avec la raison sur la même ligne (faux positif voulu, `.claude/rules/checks-and-tests.md`) ; `shellcheck bin/platform_mca.sh` est propre.

Question posée à l'utilisateur dans la conversation (format d'arbitrage) : 1. Faut-il autoriser `container list -q` parmi les lectures permises de `setup` avant sa question ? Option 1.1 (recommandée) : ajouter une expression `^container list -q$` à `LECTURES_PERMISES["setup"]` dans `code/tests/test_console_confirmations.py` (une ligne ; le test continue d'interdire tout appel qui change quelque chose) ; effet : le lot A se termine comme prévu, avec ce fichier de plus. Option 1.2 : ne pas toucher ce test et revoir la conception (lire l'état des machines autrement, par exemple par `kiac get clusters`, déjà permis) ; effet : retour en conception, plan et tests A, B, C à reprendre. Sans réponse : le lot A reste non commité, et « Démarrer » reste non proposé sur la plateforme arrêtée.

## 2026-11-02 13:40 — Claude (Sonnet 5.5, exécution)
Accord de l'utilisateur sur la question 1 : « 1.1 ok ». Lot A terminé. Commit de départ (BASE) : `26ee5aa46d52644c0eb02801417449ff62a00a47`.

Ancien script (copie de BASE par `git archive`, nouveau `test_plateforme.sh` copié dedans) : EXIT=1, trois lignes KO, celles des cas A, B et C et elles seules (« KO  etat A : 5 s … appels : kubectl … get nodes », « KO  etat B : 4 s … appels : kubectl … get nodes », « KO  etat C : … appels : kubectl … get nodes »), puis « ÉCHEC ».

Verdict du test : `bash code/tests/test_plateforme.sh` donne « TOUS LES TESTS DE platform_mca.sh RÉUSSISSENT ».

Contrôle complet (`bin/check_all.sh`) : EXIT=0, « TOUS LES CONTRÔLES SONT VERTS », `Ran 1189 tests` puis `OK (skipped=1)` (un test Python ignoré, aucune ligne « SAUTÉS »), `Ran 292 tests` puis `OK`.

Commit du code : `6afeb9b1849a0222285fa2d5a59acc7761f6289e`, poussé sur `mca-351-console-demarrer`.

Fichiers modifiés : `code/tests/test_plateforme.sh` (faux `kubectl` : `get --raw /readyz` et attente `api-lente` ; cas A, B et C) ; `bin/mca-init-day0-kiac_mca.sh` (`api_repond` : une seule requête `get --raw /readyz`, 5 s au plus) ; `bin/platform_mca.sh` (`etat_releve` : machines d'abord, jamais `inconnu` machines éteintes ; `etat_travail` : `api_repond` ; commentaire de `kc` corrigé et `shellcheck disable=SC2329`, car `kc` est appelée par `plateforme_cm_cle` et `plateforme_etat_deduire`) ; `docs/manuals/commands/all-commands.md` (rubrique `status`) ; `code/tests/test_console_confirmations.py` (`container list -q` ajouté aux lectures permises de `setup`, décision 1.1 de l'utilisateur : `setup` lit l'état de la plateforme avant sa question).

## 2026-11-02 13:52 — Claude (Opus 5.5, supervision)
Lot A vérifié depuis le clone jetable `/tmp/mca351-supervision` (branche à `cd899fd`), commande par commande, sans s'appuyer sur le compte rendu de l'agent.

Écart au plan, justifié et accepté : trois commits au lieu de deux (`196088e`, arrêt et question à 13:33 ; `6afeb9b`, code ; `cd899fd`, preuves) et un fichier de plus, `code/tests/test_console_confirmations.py` (2 lignes). L'agent s'est arrêté comme son prompt le demande ; la décision 1.1 de l'utilisateur (« 1.1 ok », citée par l'agent à 13:40) permet à `setup` la lecture `container list -q` avant sa question, lecture que fait désormais le relevé d'état (`bin/setup_mca.sh:254`, `etat_plateforme`).

Code (commande → résultat) : `git diff --stat 26ee5aa..HEAD` → `bin/mca-init-day0-kiac_mca.sh`, `bin/platform_mca.sh`, `code/tests/test_console_confirmations.py`, `code/tests/test_plateforme.sh`, `docs/manuals/commands/all-commands.md` et le fil ; `git diff 26ee5aa..HEAD -- code/mca/console/` → vide ; `grep -n '^api_repond()' bin/mca-init-day0-kiac_mca.sh` → ligne 278, `--request-timeout=5s get --raw /readyz` ; `grep -c 'kc get nodes >/dev/null' bin/platform_mca.sh` → 0 ; `VMS="$(vms_en_marche)"` (ligne 65), `if [ -n "$VMS" ] && api_repond` (66), `[ -z "$VMS" ]` dans la ligne qui donne `inconnu` (80), `api_repond` dans `etat_travail` (91) ; faux `kubectl` : `/readyz` à la ligne 130, avant l'entrée générale (131). Diff de `bin/` lu en entier : conforme à `plan.md` §2.2 ; en plus, `# shellcheck disable=SC2329` avec sa raison sur la même ligne (`kc` est appelée par `plateforme_cm_cle` et `plateforme_etat_deduire`, dans l'autre script) : faux positif voulu, accepté.

Tests : preuve rejouée sur l'ancien script (`git archive 26ee5aa`, nouveau `test_plateforme.sh` copié) → `EXIT=1`, trois lignes KO, celles des cas A (« inconnu » en 4 s), B (4 s, appel au cluster) et C (appel `get nodes`), et elles seules, puis « ÉCHEC » ; nouveau script → `EXIT=0` en 109 s, 99 lignes ok, aucune KO, « TOUS LES TESTS DE platform_mca.sh RÉUSSISSENT ». Contrôle complet → `EXIT=0` en 268 s, `Ran 1189 tests` puis `OK (skipped=1)`, `Ran 292 tests` puis `OK`, « TOUS LES CONTRÔLES SONT VERTS », aucune ligne « SAUTÉS » ; le test ignoré est celui qui demande `cryptography`, absent en local (`code/tests/test_mca_core.py:626`), sans lien avec MCA-351.

Documentation : `docs/manuals/commands/all-commands.md:600` conforme à `plan.md` §2.3. Contrôle des règles → « CONFORMES ». Clone d'exécution propre, à `cd899fd`, prêt pour le lot B ; aucune console ouverte (`/tmp/mca-console/presence/` vide).

Verdict : lot A vérifié. Prompt du lot B donné à l'utilisateur (`supervision.md` §4).

## 2026-11-02 14:03 — Claude (Sonnet 5.5, exécution)
Lot B : essai réel sur le cluster de test, accord de l'utilisateur : « J'autorise l'exécution du lot B du plan d'MCA-351 (essai réel sur le cluster de test : Arrêter la plateforme, relevés, Démarrer depuis la console, retour en Pause), et rien d'autre. » Clone `/tmp/mca351-execution`, branche `mca-351-console-demarrer`, départ à `7e3ed08`.

Avant : bloc « santé du cluster » vert (2 nœuds Ready, aucun pod anormal, 6 applications Argo CD Synced Healthy, Forgejo HTTP 200, 236 Go libres) et `bin/platform_mca.sh status` → « EN PAUSE depuis 96 min ». Plateforme en marche : `bin/platform_mca.sh status --json` → `"etat":"pause"`, `"source":"cluster"`, 0,39 s.

Arrêt : `CONFIRM_PLATEFORME=1 bin/platform_mca.sh stop` → « plateforme arrêtée : mémoire rendue au Mac ≈ 8 Go », 39 s ; `kiac get clusters` → `mca-cluster  0/2 stopped` (`mca-fast-1` et `mca-fast-2` étaient déjà arrêtés, non touchés).

Relevés, plateforme arrêtée : (a) `status --json` avec le fichier écrit par Arrêter → `"etat":"arretee"`, `"dernier_etat":"pause"`, `"source":"mac"`, 0,14 s ; (b) `MCA_ETAT_FICHIER=/tmp/mca351-sans-fichier.json bin/platform_mca.sh status --json` (fichier absent) → `"etat":"coupure"`, `"dernier_etat":null`, 0,12 s ; (c) relevé de la console (`plateforme.relever`), sans fichier → `coupure True`, puis la ligne « MCA — plateforme : arrêtée (Mac redémarré ?) · dernier état connu : inconnu · Mac : 253 Go libres », 0,15 s. Les trois sous 3 s, résultats conformes au plan §2.5.

Ce qu'a vu l'utilisateur dans la console (ouverte avec `MCA_ETAT_FICHIER=/tmp/mca351-sans-fichier.json`) : « Démarrer » actif ; la ligne d'état de l'accueil n'a pas été regardée (aucune preuve de sa lecture à l'écran, seulement celle du relevé (c)) ; après Démarrer et confirmation, « GO : la plateforme est démarrée (pause). ». Le mot de passe du Mac a été demandé pour `/etc/hosts` (adresse du cluster passée de `192.168.64.49` à `.52`) et tapé par l'utilisateur.

Redémarrage : dossier `/tmp/mca-console/20261102-135639-commande-plateforme-demarrer`, `sortie.log` → « GO : la plateforme est démarrée (pause). » et « Plateforme démarrée en 3 min 43 s ; état : bin/platform_mca.sh status ». Après : bloc « santé du cluster » vert (2 nœuds Ready, aucun pod anormal, 6 applications Synced Healthy, Forgejo 200). `bin/platform_mca.sh status` avec le fichier jetable de l'essai → « EN PAUSE depuis 2 min » ; la ConfigMap `mca-plateforme-etat` ne porte plus que `depuis`, `etat`, `fin_test_prevue`, `geste` (ni `replicas`, ni `arretee_par`).

Écart à noter, sans gravité pour la plateforme : `status` lancé sans `MCA_ETAT_FICHIER` dans le clone répond « SERVICES ARRÊTÉS (arrêt ou démarrage inachevé) » (`"etat":"pause"`, `"services_arretes":true`). Cause : la console (et son Démarrer) a travaillé avec le fichier jetable, qui porte `"arretee":false` ; le fichier du clone (`.local/state/mca-etat.json`), écrit par Arrêter, est resté avec `"arretee":true` et `platform_mca.sh` (ligne 71) en tire `services_arretes`. C'est l'effet du protocole de l'essai (deux fichiers d'état), pas d'un démarrage inachevé ; non corrigé (aucun correctif de code dans ce lot ; fichier du clone laissé tel quel).

Retour à l'état trouvé (modification temporaire du cluster annulée, MCA-91) : plateforme EN PAUSE comme au départ ; `/tmp/mca351-sans-fichier.json` effacé.

## 2026-11-02 14:08 — Claude (Opus 5.5, supervision)
Lot B vérifié depuis le clone jetable `/tmp/mca351-supervision` (branche à `35ac0db`), sans s'appuyer sur le compte rendu de l'agent.

Commit : `git log 7e3ed08..HEAD` → `35ac0db` « MCA-351 : lot B, essai réel noté dans le fil », qui ne touche que le fil ; `git diff --stat cd899fd..HEAD` hors du dossier de l'issue → vide : aucun code n'a changé depuis le contrôle complet de 13:52.

Plateforme : `bin/platform_mca.sh status` depuis ce clone, sans fichier d'état → « EN PAUSE depuis 5 min », en 0,74 s ; bloc « santé du cluster » → deux nœuds `Ready` (192.168.64.50 et 192.168.64.52), aucun pod en défaut, six applications Argo CD `Synced Healthy`, Forgejo `HTTP 200`, `/etc/hosts` du Mac sur 192.168.64.52 ; ConfigMap `mca-plateforme-etat` → `etat` `pause`, `geste` `Démarrer`, ni `replicas` ni `arretee_par`. L'état trouvé est rétabli.

Démarrer depuis l'accueil de la console : `/tmp/mca-console/20261102-135639-commande-plateforme-demarrer/sortie.log` → première ligne « [console] commande lancée dans le terminal : bin/platform_mca.sh start » (le geste Démarrer de l'accueil, pas « Toutes les commandes »), mot de passe du Mac demandé, « GO : la plateforme est démarrée (pause). », « Plateforme démarrée en 3 min 43 s ». `/tmp/mca351-sans-fichier.json` → absent.

Ligne d'état de l'accueil, non regardée à l'écran par l'utilisateur : prouvée par le relevé (c) de l'agent, qui appelle les deux fonctions dont l'accueil se sert (`plateforme.relever` et `plateforme.texte_ligne_etat`), dans le même dossier et sans fichier d'état, et par « Démarrer » actif, que la console ne permet que pour les états `arretee` et `coupure` (`code/mca/console/plateforme.py:54`), tous deux affichés comme une plateforme arrêtée (lignes 119 à 122).

Machines en marche et cluster muet : cas non reproduit sur le cluster ; borne mesurée sans le toucher, `kubectl --kubeconfig /dev/null --server https://192.168.64.250:6443 --insecure-skip-tls-verify --token essai --request-timeout=5s get --raw /readyz` → « context deadline exceeded » en 5,03 s, et en 5,05 s vers 192.168.64.43, l'ancienne adresse : un seul essai, 5 s au plus, contre 25 à 30 s pour `get nodes` (`research.md` §2). Avec le test C (un seul appel au cluster), ce relevé tient en 6 s environ, sous les 20 s de la console.

Écart signalé par l'agent (« SERVICES ARRÊTÉS » dans son clone) : confirmé comme un effet du protocole de l'essai, qui a utilisé deux fichiers d'état ; rien à corriger dans MCA-351 (le produit n'a qu'un dossier, règle n° 4) ; le clone jetable est effacé à la clôture.

Fusion : `git merge-tree --write-tree origin/main origin/mca-351-console-demarrer` → code 0, aucun conflit ; `main` n'a pas avancé depuis le départ de la branche. Contrôle des règles → « CONFORMES ».

Verdict : lot B vérifié.

## 2026-11-02 14:08 — Claude (Opus 5.5, supervision)
Cases d'« Attendu » cochées, chacune avec sa preuve dans ce fil :

1. Plateforme arrêtée, `status --json` en moins de 3 s, sans appel au cluster, `arretee` ou `coupure` : relevés (a) `arretee` en 0,14 s et (b) `coupure` sans fichier d'état en 0,12 s (lot B, 14:03) ; aucun appel au cluster : cas A et B du test, journal du faux `kubectl` (13:40, rejoué à 13:52).
2. Machines en marche, cluster muet, sous les 20 s de la console : cas C du test, un seul appel `get --raw /readyz` borné à 5 s (13:40, rejoué à 13:52) ; borne mesurée à 5,03 s et 5,05 s (supervision du lot B).
3. Console sur la plateforme arrêtée, sans fichier d'état : « Démarrer » actif, lancé depuis l'accueil, « GO » en 3 min 43 s ; ligne d'état prouvée par le relevé (c) et par « Démarrer » actif (14:03 et supervision du lot B).
4. Tests qui échouent sans la correction : cas A, B et C en KO sur l'ancien script, et eux seuls (13:40, rejoué à 13:52).
5. Documentation de `status` : `docs/manuals/commands/all-commands.md:600` (13:52).
6. `bin/check_all.sh` vert : contrôle complet de la supervision à `cd899fd` (13:52) ; aucun code changé depuis (supervision du lot B).
