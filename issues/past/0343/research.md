# MCA-343 — Recherche : faits sur la clé oMLX de MCA (relevés le 01/11/2026)

Aucune valeur de clé dans ce document. Source : preuve d'MCA-313 (branche `mca-313-setup`, commit `901b37b`), journaux `/tmp/mca313-setup-5.log` et `/tmp/mca313-day0-6.log` du Mac de la preuve, fil d'MCA-313.

## 1. Les fichiers de clé
- `~/.omlx/api_key` : fichier de clé de MCA (variable `OMLX_API_KEY_FILE`, valeur par défaut dans `bin/setup_mca.sh` et dans le Day-0).
- Première installation (avant désinstallation) : 32 octets, sans saut de ligne final.
- Après désinstallation (`teardown --purge-images` efface le fichier) puis réinstallation : 33 octets, saut de ligne final.
- Copie de secours demandée par l'utilisateur : `/tmp/omlx_api_key.sauvegarde-mca313`, 32 octets, droits 600, identique à l'original d'avant désinstallation (`cmp -s`), faite sur son accord (exception à la règle « jamais copier un secret », `AGENTS.md` §1).
- Après remède : `~/.omlx/api_key` (32 octets, restauré depuis `/tmp`) et `~/.omlx/api_key.mca313-avec-saut-de-ligne` (33 octets, gardée).

## 2. Où le saut de ligne naît et où il fait mal
Lignes de la branche `mca-313-setup` au commit `901b37b` (à rechercher par leur texte si elles ont bougé) :
- `bin/setup_mca.sh`, fonction qui recopie la clé des réglages d'oMLX : `mv` de l'ancien fichier en `api_key.avant-mca.<date>`, puis `( umask 077; printf '%s\n' "$K" > "$OMLX_API_KEY_FILE" )` (l. 672-674). C'est ce `\n` qui est écrit.
- Le même script génère une clé neuve par `openssl rand -hex 32 > "$OMLX_API_KEY_FILE"` (l. 607) : là aussi un saut de ligne final.
- Lecture tolérante dans le même script : `omlx_cle_fichier` fait `tr -d '\n\r'` (l. 192) ; le fichier de réglages d'oMLX est écrit avec `($k | rtrimstr("\n"))` (l. 613). Le script d'installation ne voit donc jamais le saut de ligne.
- `bin/mca-init-day0-kiac_mca.sh` : `kc -n "$NS" create secret generic omlx-credentials --from-file=api-key="$OMLX_API_KEY_FILE" --dry-run=client -o yaml | kc apply -f -` (l. 1440), dans une boucle sur les namespaces. `--from-file` copie le contenu octet pour octet : le Secret contient 33 octets (longueur base64 constatée, pour une clé de 32 octets : 44 caractères, donc 32 octets décodés dans la première installation).
- Consommateurs du Secret : le Job de préflight (`mca-llm-preflight`, l. 2451) et les workers (l. 2065), par `secretKeyRef` → variable `OMLX_API_KEY`.
- Script de préflight : `code/mca/workers/llm_preflight.py` ajoute `Authorization: Bearer <clé>` ; avec un `\n` final, `urllib` lève `ValueError: Invalid header value b'Bearer …\n'`, attrapé et affiché comme code 0 (« accès refusé ou injoignable »), ce qui cache la cause.

## 3. Mesures du 01/11/2026 (pod de diagnostic temporaire, supprimé)
- Pod `mca313-diag`, namespace `mca-workers`, étiquette `mca.io/worker-kind=repair`, image `docker.io/local/mca-repair-node:v1`, même Secret et même `OMLX_BASE_URL` (`http://192.168.64.1:8000/v1`) que le préflight.
- Sans clé : `HTTPError 401` (oMLX est joignable depuis le pod ; la NetworkPolicy `workers-common-egress` autorise `192.168.64.1/32`).
- Avec la clé du Secret : `ValueError: Invalid header value` (saut de ligne).
- Après remise de la copie de 32 octets et relance du Day-0 sans recréation du cluster : préflight `GET /models -> 200`, modèle présent, appel minimal et appel d'outil ok.
- Tout cela est reproductible : désinstaller (`bin/teardown_mca.sh --purge-images`), réinstaller (`bin/setup_mca.sh`) sans clé existante ; l'étape 6 réécrit la clé avec `\n`.

## 4. Les points de sécurité
- Copie de secours en clair dans `/tmp` : droits 600, mais `/tmp` n'est pas un coffre (sauvegardes Time Machine locales, accès par tout processus de l'utilisateur, vidé seulement au redémarrage).
- Deuxième copie en clair dans `~/.omlx/` (`api_key.mca313-avec-saut-de-ligne`) et copies `api_key.avant-mca.<date>` créées par l'étape 6.
- Clé principale d'oMLX (`auth.api_key`) : le commentaire de `omlx_cle_admin` dans `bin/setup_mca.sh` dit qu'oMLX n'accepte le rechargement qu'avec sa clé principale. Les pods workers reçoivent la même clé, donc un worker compromis pourrait administrer oMLX ; à vérifier : oMLX gère-t-il plusieurs clés ou des clés à portée limitée ?
- Le Secret Kubernetes est en base64, non chiffré (comportement normal de Kubernetes ; chiffrement au repos du cluster non traité).
- Fuite : une fois, la valeur de la clé est apparue dans la sortie d'un agent (message d'exception d'un pod de diagnostic qui imprimait l'erreur d'en-tête). Aucune copie dans le dépôt. Clé d'un banc de test ; à régénérer dans les réglages d'oMLX si la plateforme sort du test.
- La règle `AGENTS.md` §1 interdit à l'agent de lire ou copier `~/.omlx/api_key` ; `.claude/settings.json` bloque certaines lectures (un `cmp` sur ce fichier a été refusé le 01/11/2026 après avoir été accepté plus tôt dans la journée).

## 5. Pistes de correctif (à instruire, aucune n'est décidée)
1. Retirer le saut de ligne à la création du Secret : `--from-literal=api-key="$(tr -d '\n\r' < fichier)"` dans le Day-0 (un seul endroit, ne change pas l'étape 6). Autre option : écrire le fichier sans `\n` à l'étape 6 (`printf '%s'`) et pour la clé générée (`tr -d '\n'`) ; les deux ensemble donnent une défense en profondeur.
2. Faire échouer clairement le préflight : distinguer « injoignable » de « en-tête invalide » dans `llm_preflight.py` (attraper `ValueError` à part) pour que la cause saute aux yeux.
3. Remplacer la copie de secours dans `/tmp` : par exemple une copie sous `~/.omlx/` avec droits 600 (déjà prévue par MCA-313, décision 3.1) ou le trousseau macOS (`security add-generic-password`), à choisir selon la sensibilité ; documenter la procédure de désinstallation en conséquence.
4. Moindre droit : vérifier dans la documentation et le code d'oMLX s'il accepte des clés secondaires ou une liste de clés ; si oui, donner aux workers une clé qui ne permet que l'inférence ; sinon documenter la limite.
5. Ne jamais imprimer une exception brute qui peut contenir un en-tête : filtrer ou masquer dans les scripts de diagnostic et les pods temporaires.
6. Test : cas « fichier de clé avec saut de ligne final » et « sans », vu échouer sans le correctif ; test d'installation neuve après désinstallation (preuve réelle sur le Mac de test).

## 6. Fait établi / pas établi
- Établi : cause du « 0 » (saut de ligne dans le Secret), remède qui fonctionne (copie de 32 octets + relance du Day-0), absence de téléchargement lors de la réinstallation.
- Pas établi : que la clé des réglages d'oMLX soit identique à la clé d'avant désinstallation (non comparées, le fichier étant secret) ; si oMLX gère des clés à portée limitée ; si l'étape 6 doit aussi conserver l'ancien fichier sous un nom à droits stricts.

## 7. Installation seule : oMLX déjà installé, oMLX absent (étude du 01/11/2026, lecture seule, rien d'exécuté)

Demande de l'utilisateur (01/11/2026) : voir comment la clé arrive quand on installe seulement (sans désinstallation avant), dans les deux cas. Lignes de la branche `mca-313-setup`, commit `901b37b`.

### 7.1 Ce que fait aujourd'hui `bin/setup_mca.sh` sur un Mac sans `~/.omlx/api_key`
Ordre de l'installation : essai à blanc et tableau, question « Installer ? [o/N] » (`confirmer_installation`, l. 404-419, seul point où l'on peut répondre avant la longue partie), puis étapes 1 à 5 (Homebrew, outils, moteur, console, gros téléchargements ≈ 6,9 Go : `.dmg` d'oMLX et modèle), étape 6 (oMLX, sa clé, son modèle : `action_omlx`, l. 735), puis 7 à 13. Les seuls gestes demandés à l'utilisateur après la question sont le mot de passe du Mac (Homebrew s'il manque ; `/etc/hosts` au Day-0) et le jeton Woodpecker.

Cas A, oMLX déjà installé (application dans `/Applications`, ou qui répond sur le port sans y être) :
- A1, ses réglages (`<base>/settings.json`) contiennent une clé principale (`auth.api_key`) : `omlx_assurer_cle` (l. 667-677) la copie dans `~/.omlx/api_key` avec `printf '%s\n'` (saut de ligne final), après avoir renommé un éventuel ancien fichier en `api_key.avant-mca.<date>`. L'essai à blanc le dit : « clé de MCA absente ou refusée : la clé des réglages d'oMLX sera copiée dans … » (l. 266). Preuve en réel : la réinstallation du 01/11/2026 (journal, étape 6 : « la clé d'oMLX (de ses réglages) est écrite dans /Users/fire/.omlx/api_key »). Résultat : fichier de 33 octets, puis échec du préflight en pod à l'étape 9.
- A2, ses réglages n'ont pas de clé : l'essai à blanc écrit « clé de MCA refusée et aucune clé dans les réglages d'oMLX : à régler par vous » (l. 267) mais ne la compte pas comme bloquante (`omlx_bloquants`, l. 275-294, ne vérifie que le port et le dossier de modèles) : le verdict reste GO. L'installation s'arrête à l'étape 6 par `die` (l. 671) : « mettez dans ~/.omlx/api_key la clé d'oMLX (tableau de bord d'oMLX, ou pbcopy), puis relancez », donc après les gros téléchargements de l'étape 5. Aucun moment n'est prévu pour demander la clé à l'utilisateur.

Cas B, oMLX absent (ni application, ni réponse sur le port) : `omlx_installer_auto` (l. 629-638) : port libre (sinon arrêt), copie de `oMLX.app` depuis le `.dmg` téléchargé (`hdiutil attach`, entrée standard coupée au cas où le `.dmg` afficherait une licence) dans un dossier caché de `/Applications` puis renommage, `omlx_reglages` (l. 601-615) écrit avant le premier lancement une clé générée par `openssl rand -hex 32 > ~/.omlx/api_key` (65 octets, saut de ligne final) et `<base>/settings.json` (écoute `127.0.0.1,<adresse des VM>`, port, `auth.api_key` sans le saut de ligne : `rtrimstr("\n")`), range le modèle, `omlx-cli start`, attend la réponse. À la première erreur : `omlx_geste_guide` (l. 655-666) affiche quatre gestes à la main et rend un compte rendu ROUGE. Le fichier de clé généré contient lui aussi un saut de ligne : même échec à l'étape 9 que le cas A1.
- Annonce : `omlx_annonces` (l. 295-308), qui alimente la question « Installer ? », commence par `omlx_present || return 0` : quand oMLX est absent, la question ne dit rien d'oMLX. Seul le tableau écrit « bin/setup_mca.sh (installe oMLX 0.7.2, sa clé et son modèle) » (l. 364).

### 7.2 Faisabilité du cas B (oMLX absent) : déjà étudiée, prévue, codée, jamais éprouvée en réel
- Étude du 31/10/2026 : `research.md` d'MCA-313 §3.1, d'après le code publié d'oMLX 0.7.2 : l'assistant de premier lancement n'apparaît que si `settings.json` n'existe pas (`AppConfig.swift`, `hasExistingConfig`), donc l'écrire avant le premier lancement le contourne ; l'adresse d'écoute, le port et la clé sont des champs de ce fichier ; `omlx start` lance l'application au besoin.
- Décision de l'utilisateur (question 46, fil d'MCA-313) : « Te prends pas la tête avec Omlx, il faudra simplement télécharger le .dmg et le mettre a dispo dans le dossier où il y aura aussi les gros trucs téléchargés » ; l'installation automatique a été codée ensuite (lots de l'étape 6) et testée avec de faux `hdiutil`, `openssl` et `omlx-cli` (`code/tests/test_setup.sh`).
- Jamais exécutée en réel : les deux Macs de l'issue avaient déjà oMLX 0.7.2 en service (constat de la question 55, fil d'MCA-313). Non prouvé : que le serveur démarre avec un `settings.json` écrit à la main et sans l'assistant ; que `omlx-cli start` lance une application jamais ouverte (permissions de macOS, réseau local) ; que le `.dmg` n'affiche pas de licence ; la durée d'attente.
- Preuve partielle possible, sans toucher à l'oMLX de l'utilisateur et non faite : lancer un second serveur sur un autre port avec une base temporaire (`OMLX_BASE_PATH`) contenant seulement le `settings.json` écrit par `omlx_reglages`. Preuve complète : un Mac sans oMLX.

### 7.3 Pourquoi les tests n'ont pas vu le saut de ligne
`code/tests/test_setup.sh` écrit ses clés de test avec `printf '%s\n'` (fonction `cle_asp`, l. 434) et compare avec `[ "$(jq -r '.auth.api_key' settings.json)" = "$(cat ~/.omlx/api_key)" ]` (l. 402) : la substitution de commande retire les sauts de ligne finaux, la différence est invisible. Les tests du Day-0 utilisent un faux `kubectl`. Aucun test ne vérifie le contenu du Secret octet par octet.

### 7.4 Tout ce qui lit la clé du Secret est touché, pas seulement le préflight
`mca_controller.py` (l. 59 `OMLX_API_KEY = _env("OMLX_API_KEY")`, injectée aux workers l. 1279), `code/mca/workers/run_repair.py` (l. 55), `code/mca/workers/run_ui_agent.py` (l. 51) et `llm_preflight.py` (l. 64) prennent la valeur de la variable d'environnement telle quelle. Seul `llm_preflight.py` retire les espaces quand il lit le fichier (`.strip()`, l. 68), jamais quand il lit la variable : le préflight local de l'étape 6 passe, celui du pod échoue, et les agents de réparation échoueraient de même à leur première requête.

### 7.5 Le bon moment pour demander la clé
Après la question « Installer ? », plus rien n'est interactif avant `/etc/hosts` (étape 9) : demander la clé juste avant cette question évite d'échouer après les gros téléchargements, et c'est le dernier endroit où l'on peut parler à l'utilisateur. Sans terminal (`CONFIRM_SETUP=1`), on ne peut pas demander : le cas doit être bloquant dans l'essai à blanc (`--check` rend alors NO-GO avec la marche à suivre) et refusé avant toute installation. Modèle existant : le jeton Woodpecker est lu dans le presse-papier et refusé s'il n'a pas la forme attendue (`docs/manuals/administrator/installation.md`) ; pour la clé, le contrôle naturel est de l'essayer auprès d'oMLX (`GET /v1/models` rend 200) avant de l'écrire. L'écran exact où l'utilisateur copie la clé (réglages de l'application ou tableau de bord, adresse `/admin` sur le port d'oMLX) n'est pas vérifié ici : à relever avant d'écrire la marche à suivre.

### 7.6 Pistes pour l'installation seule (non décidées)
1. Écrire la clé sans saut de ligne aux deux endroits de `bin/setup_mca.sh` (`printf '%s'`, `openssl rand -hex 32 | tr -d '\n'`), et la lire sans saut de ligne dans le Day-0 (défense en profondeur : voir §5, piste 1).
2. Rendre bloquant, dans l'essai à blanc, le cas « ni fichier de clé accepté ni clé dans les réglages d'oMLX ».
3. Inviter à coller la clé avant « Installer ? » dans ce cas seulement (presse-papier, essai auprès d'oMLX, écriture en 600 sans saut de ligne, jamais affichée).
4. Annoncer oMLX dans la question « Installer ? » aussi quand il est absent (installation automatique non éprouvée, geste guidé en cas d'échec, ou prérequis installé à la main selon la décision).
5. Emplacement `/tmp` : trois usages possibles, voir la question 2 de `design.md`.
6. Tests octet par octet (`cmp`, `wc -c`), cas oMLX avec et sans clé dans ses réglages, cas sans terminal.
