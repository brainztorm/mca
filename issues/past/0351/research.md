# Recherche — la console ne propose pas « Démarrer » sur une plateforme arrêtée

Ce document rassemble les faits relevés le 02/11/2026, en lecture seule, pour expliquer pourquoi l'accueil de la console grise
« Démarrer » alors que la plateforme est arrêtée. Rien n'a été modifié ni démarré pendant ces relevés.

Les numéros de ligne citent `main` (`e9aea83`), base de la branche de cette issue, sauf mention de la branche d'MCA-310
(`mca-310-spec`), d'où la console de l'utilisateur est lancée.

## 1. Ce qui est prévu

- MCA-204, `design.md` §2 : « La ligne d'état vient d'un relevé rapide quand le cluster répond, sinon du fichier d'état du Mac
  (§5.4). Ce relevé […] ne démarre jamais le cluster : ouvrir la console sur une plateforme arrêtée affiche « ARRÊTÉE » et rien
  d'autre » ; « Seuls les gestes possibles depuis l'état courant sont actifs (« Démarrer » quand elle est arrêtée…) ».
- MCA-204, `design.md` §5.4 : le fichier d'état du Mac est « une copie pour afficher « ARRÊTÉE depuis 2 j » sans cluster ».
- La console n'active « Démarrer » que pour les états `arretee` et `coupure` (`code/mca/console/plateforme.py:54`, fonction
  `gestes_actifs`), et abandonne le relevé au bout de 20 s (`DELAI_RELEVE_S = 20.0`, ligne 16) ; un relevé abandonné devient l'état
  `inconnu` (fonction `relever`, ligne 25).
- `docs/manuals/commands/all-commands.md:600`, rubrique `status` : « Source : le cluster (réponse en 6 s au plus) ».

## 2. Ce qui a été relevé

| Commande (lecture seule) | Résultat |
|---|---|
| `kiac get clusters` | `mca-cluster  0/2 stopped` (et `mca-fast-1`, `mca-fast-2`, arrêtés aussi) |
| `container list -a` | `kiac-mca-cluster-control-plane` et `kiac-mca-cluster-worker-1` : `stopped`, démarrées pour la dernière fois le 01/11 à 18 h 00 UTC |
| `sysctl -n kern.boottime`, `last reboot` | Mac démarré le 31/10 à 12 h 05, pas redémarré depuis : les machines ont été arrêtées volontairement après le 01/11 à 19 h 00 (heure de Paris), pas par un redémarrage |
| `ls -la .local/` du dossier de la console | seulement `venv-console/` (1er/11, 8 h 49) : ni `state/`, ni `secrets/`, ni `offline-images/`, ni `backups/` |
| `git reflog` du dossier | clone du 31/10 à 22 h 45 (`forgejostudio:/fire/mca.git`) |
| `ps`, `lsof -d cwd` du processus de présence de la console (`/tmp/mca-console/presence/54103`) | `code/mca/console/console.py`, lancé le 02/11 à 11 h 48 depuis `/Users/fire/code/projects/arm/3/mca` (branche `mca-310-spec`) |
| `bin/platform_mca.sh status --json` (branche d'MCA-310) | `{"etat":"inconnu","dernier_etat":null,…,"source":"mac",…,"mac_go_libres":253}`, en **55 s** |
| Relevé de la console, appelé à part : `plateforme.relever(".")` | `{'etat': 'inconnu', 'erreur': 'délai dépassé (20 s)'}` en 20,06 s ; `gestes_actifs` → `('tests', 'commandes', 'quitter')` ; ligne d'état « MCA — plateforme : état non relevé (délai dépassé (20 s)) » |
| Même relevé avec un fichier d'état factice dans `/tmp` (`MCA_ETAT_FICHIER`, `{"arretee": true, "par": "Arrêter", "etat": "pause", …}`) | `"etat":"arretee"`, « ARRÊTÉE depuis 61 min (par Arrêter) », mais en **56 s** |
| `kubectl --context mca-cluster-context --request-timeout=6s get nodes` (cache de découverte vide) | échec en **30 s**, après cinq fois « Couldn't get current server API group list … context deadline exceeded » |
| la même avec `--request-timeout=5s` (ce que fait `api_repond`) | échec en **25 s** |
| `kubectl --context mca-cluster-context --request-timeout=5s get --raw /livez` | échec en **5 s** (un seul essai : pas de découverte de l'API) |
| `curl -sk -m 3 https://192.168.64.43:6443/livez` (adresse de l'API dans le contexte) | échec en 3 s (délai) |
| `container list -a --format json` filtré sur `kiac-mca-cluster-` | les deux machines `stopped`, en moins d'une seconde |

## 3. Causes

### 3.1 Le relevé dure 55 s ; la console en accorde 20

- `etat_releve` (`bin/platform_mca.sh:50`) teste le cluster par `kc get nodes` (ligne 64), avec `kc` défini ligne 52 :
  `kubectl --context "$CTX" --request-timeout=6s`, commenté « un cluster arrêté ne doit jamais faire attendre : 6 s au plus par
  appel ». C'est faux : `--request-timeout` borne **chaque requête**, pas la commande. Pour lire `nodes`, `kubectl` doit d'abord
  découvrir l'API ; sur une API qui ne répond pas, il fait cinq essais : 30 s.
- Sur la branche d'MCA-310 seulement, `commande_etat --json` ajoute le relevé de la gouvernance (`bin/platform_mca.sh:111` de
  cette branche) ; `governance_releve` (`bin/mca-init-day0-kiac_mca.sh:1824` de cette branche) commence par `api_repond`
  (`kubectl --request-timeout=5s get nodes`, `bin/mca-init-day0-kiac_mca.sh:277` de `main`) : 25 s de plus. Total : 55 s.
- Sur `main`, sans ce second essai : environ 30 s, toujours au-delà des 20 s de la console.
- **Pourquoi personne ne l'a vu (hypothèse, non vérifiée)** : `kubectl` garde un cache de la découverte de l'API. Juste après un
  Arrêter, ce cache est encore récent : un seul essai, le relevé tient sous les 20 s. Après plusieurs heures d'arrêt, le cache est
  périmé et les cinq essais reviennent. Les tests ne mesurent pas de durée : le faux `kubectl` de `code/tests/test_plateforme.sh`
  ignore `--request-timeout` (ligne 75) et répond tout de suite.

### 3.2 Sans fichier d'état du Mac, une plateforme éteinte est « inconnue »

- Quand le cluster ne répond pas (`bin/platform_mca.sh:72` à 78) : sans `arretee: true` dans le fichier du Mac, l'état devient
  `coupure`, puis `inconnu` si le fichier ne donne aucun dernier état (ligne 78). Les machines virtuelles ne sont jamais regardées,
  alors que `container list` (fonction `vms_en_marche`, ligne 237) et `kiac get clusters` disent en moins d'une seconde qu'elles sont
  arrêtées.
- Le fichier d'état du Mac est **propre à chaque dossier du projet** (`$RACINE/.local/state/mca-etat.json`,
  `bin/mca-init-day0-kiac_mca.sh:173`), alors que le cluster, ses machines et le contexte `kubectl` sont **propres au Mac**. Tout
  autre clone d'`mca` sur le même Mac voit donc « inconnu » ; c'est le cas ici (clone du 31/10, jamais de fichier). Une plateforme
  arrêtée d'un autre dossier, ou à la main (`kiac stop node`), ne laisse pas non plus de fichier dans ce dossier.
- Ce comportement est figé par un test : `code/tests/test_plateforme.sh:179` (« etat sans cluster ni fichier : « état inconnu » »).

### 3.3 La console

- Pour l'état `inconnu`, seuls « Tests », « Toutes les commandes » (et « Tickets » sur `main`) et « Quitter » sont actifs :
  « Démarrer » reste affiché, grisé.
- « Toutes les commandes » ne consulte pas le relevé (`CommandesScreen.lancer`, `code/mca/console/ui/ecrans.py:477`) et
  `bin/platform_mca.sh start` y est lançable (`code/mca/console/commandes.toml`, entrée `plateforme-demarrer`,
  `lancable = true`, `saisie_possible = true` : la console rend le terminal au script, pour le mot de passe du Mac si l'adresse du
  cluster a changé). C'est le contournement.
- `start` n'a besoin ni du fichier d'état du Mac ni des secrets : un fichier de secrets absent est ignoré
  (`bin/mca-init-day0-kiac_mca.sh:57`) et l'état d'arrivée se lit dans le cluster (`commande_demarrer`, étape 6).

## 4. Non vérifié

- L'hypothèse du cache de découverte (§3.1) : à vérifier sur le cluster de test, juste après un Arrêter puis plusieurs heures après.
- `bin/platform_mca.sh start` depuis ce dossier : non lancé pendant cette recherche. Fait depuis par l'utilisateur, par
  « Toutes les commandes » : « GO » en 3 min 18 s (§6).
- Qui a arrêté les machines le 01/11 après 19 h 00 : pas depuis ce dossier (aucun fichier d'état n'y a été écrit) ; les dossiers
  hors d'`mca/` n'ont pas été lus.
- `--verify` lancé depuis le dossier d'installation (`/Users/fire/code/projects/mca_test/mca`, §5) : non essayé ; ce dossier est
  celui d'un autre agent (MCA-324), il n'a pas été lu.
- `--verify` de `main` lancé depuis `/Users/fire/code/projects/arm/mca` : non lancé. Ses fichiers locaux (`.local/`) n'ont pas
  servi à l'installation du 01/11, faite depuis un autre dossier : le résultat ne dirait rien de sûr sur la plateforme.

## 5. La vérification du 02/11 à 12:18, lancée depuis la console du dossier d'MCA-310

Relevés en lecture seule, le 02/11 entre 12:20 et 12:40.

| Relevé | Résultat |
|---|---|
| Journal de la console, `/tmp/mca-console/20261102-121800-commande-day0-verify/sortie.log` | mode `verify` ; « ✔ Entrées valides, prérequis présents. » ; puis « Erreur : référence de l'image locale 'controller' absente de /Users/fire/code/projects/arm/3/mca/.local/offline-images/versions.lock : relancez le script de téléchargement. » et « Erreur : installation interrompue (code 1, ligne 557). » ; durée 0,2 s |
| `git grep -n "absente de" origin/main -- bin/`, puis la même sur `origin/mca-310-spec` | ce message n'existe que sur la branche d'MCA-310 : `local_image_ref` (`bin/mca-init-day0-kiac_mca.sh:550` de cette branche), appelée par `load_local_image_refs` (ligne 557), elle-même lancée pour les modes `install reconcile reload verify renovate-preflight publish` (ligne 2914) |
| `bin/mca-init-day0-kiac_mca.sh:128` à 131 de `main` | sur `main`, les références des images que fabrique MCA sont fixes (`docker.io/local/mca-controller:v1`, …) : rien n'est lu dans le cache pour les connaître |
| Lignes de `/Users/fire/code/projects/arm/mca/.local/offline-images/versions.lock`, comptées par type (première colonne) | 21 `IMAGE`, 4 `CHART`, 4 `PKG`, 3 `SRC`, 10 `SRCFILE`, **aucune `LOCALIMAGE`** : un cache fait par le script 1 de `main` n'a pas les lignes que lit le code d'MCA-310 |
| `.local/` du dossier de la console (relevé de 12:05, §2) | seulement `venv-console/` : ni cache d'images, ni secrets, ni fichier d'état |
| `kubectl … get ns` (dates de création) et `kubectl -n mca-system get deploy` (image) | espaces de noms créés le 01/11 entre 17:56 et 18:05 UTC (18:56 à 19:05 à Paris) ; contrôleur `docker.io/local/mca-controller:v1`, donc le code de `main` |
| Fil d'MCA-313, entrée du 01/11 19:21 ; `supervision.md` d'MCA-313 | désinstallation à 18:54, puis réinstallation (verdict VERT à 19:13) depuis `/Users/fire/code/projects/mca_test/mca`, branche `mca-313-setup` : c'est le dossier d'installation de la plateforme d'aujourd'hui |
| `bin/mca-init-day0-kiac_mca.sh` de `main` : `test_registry_pull` (ligne 2474), `verify_sonar` (ligne 2145), lignes 70 à 116 | même sur `main`, `--verify` lit des fichiers du dossier d'où il est lancé : l'archive `docker.io_library_alpine_3.19.1.tar` du cache d'images (essai du registre), le jeton Woodpecker (`.local/secrets/woodpecker-token.txt`, contrôle de SonarQube), les mots de passe (`.local/secrets/mca.secrets.env`, sinon les valeurs par défaut) |

Cause : la vérification lancée est celle d'MCA-310, qui n'est pas dans `main`, depuis un dossier qui n'a aucun des fichiers locaux de
l'installation. Elle s'arrête avant le moindre contrôle de la plateforme : son échec ne dit rien de la santé de celle-ci (§6).

## 6. Le démarrage manuel, puis l'état de la plateforme

| Relevé | Résultat |
|---|---|
| Journal de la console, `/tmp/mca-console/20261102-121415-commande-plateforme-demarrer/sortie.log` (« Toutes les commandes » du dossier d'MCA-310) | `bin/platform_mca.sh start --for-pause` ; cluster repris par kiac en 1 min 28 s ; passerelle en 192.168.64.49 ; mot de passe du Mac demandé pour `/etc/hosts` ; les sept services prêts ; « GO : la plateforme est démarrée (pause). » ; « Plateforme démarrée en 3 min 18 s » ; la fin invite à « Contrôles complets : bin/mca-init-day0-kiac_mca.sh --verify » |
| `bin/platform_mca.sh status` depuis `/Users/fire/code/projects/arm/mca`, à 12:27 | « EN PAUSE depuis 10 min — aucune mise à jour de sécurité n'est appliquée … », en 0,8 s |
| Bloc « santé du cluster » (skill `cluster-health`), à 12:27 | deux nœuds `Ready` (192.168.64.47 et 192.168.64.49) ; aucun pod en défaut ; six applications Argo CD `Synced Healthy` ; Forgejo `HTTP 200` ; 236 Gio libres sur le Mac |
| `kubectl --context mca-cluster-context --request-timeout=5s get --raw /livez`, puis `/readyz`, puis `get nodes`, plateforme en marche | « ok » en 0,03 s ; « ok » en 0,02 s ; 0,53 s |
| Relevé de la console sans appel au cluster : `plateforme.gestes_actifs` et `plateforme.texte_ligne_etat` sur `{"etat": "coupure", "dernier_etat": null, …}`, Python du système (3.15) | « demarrer » actif ; « MCA — plateforme : arrêtée (Mac redémarré ?) · dernier état connu : inconnu · Mac : 236 Go libres » |

Conclusion : Démarrer marche depuis n'importe quel dossier du projet (il n'a besoin d'aucun de ses fichiers) ; la plateforme est
saine, EN PAUSE.
