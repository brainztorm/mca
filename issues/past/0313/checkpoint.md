# Deuxième regard : installation seule et clé oMLX (MCA-313, MCA-343)

Revue indépendante de l'étude « installation seule » (`research.md` §6, `design.md` §15) et de la procédure provisoire de la clé (`plan.md` §9 ter.6 et 9 ter.7), écrite ici à la demande de l'utilisateur (01/11/2026, réponse 3.1). Position de l'utilisateur : la suite se fait dans MCA-313 ; MCA-343 est la dette technique et de sécurité, à régler plus tard. Les remarques de cette revue sur MCA-343 (F13, m1, m2) servent de contexte pour ce moment-là. Numérotation des questions : 1 et 2 sont celles de l'étude (encore ouvertes) ; 3 (où écrire ce fichier) est close ; « oMLX absent » devient la question 4.

Claude Opus 5.5, 01/11/2026, seul, en lecture seule. Clone `/tmp/mca313-review-claude-opus-5-5` (`5f46d91`, `e062ee7`, rien de changé hors `issues/` depuis `dd386e4`). Code d'oMLX : tag `v0.7.2`, lu dans `/tmp/mca313-review-claude-opus-5-5-omlx`. Aucune clé lue ; essais avec `FAUXCLE`. `/tmp/mca313-review-opus` appartenait à un autre agent : non utilisé.

## 1. Verdict global

1. Diagnostic solide : le code et mes essais confirment les deux écritures avec saut de ligne, la copie octet pour octet dans le Secret, l'erreur affichée « 0 » et l'angle mort des tests.
2. La conclusion centrale tient (aucun chemin ne retire le saut de ligne), à resserrer : l'exception est un fichier propre **et accepté** ; `SKIP_LLM_PREFLIGHT=1` finit VERT avec une clé cassée ; un oMLX sans clé échoue autrement.
3. Deux faits d'oMLX 0.7.2 manquent à l'étude : sans clé, il accepte toute requête venue du Mac (le « cas rare » de 1.1 est mal décrit) ; au premier lancement, une fenêtre bloque l'ouverture de son serveur (l'installation automatique échouera probablement sur un Mac neuf).
4. 1.1 ne vaut qu'avec le Day-0 corrigé dans le même lot ; 2.2 ne convainc pas ; « oMLX absent » demande une vraie question.
5. Règles n° 1 et 3 tenues, `CONFORMES`, aucun secret ; mais la clé principale affichée par l'agent n'est pas remplacée, et la procédure provisoire a cinq trous.

## 2. Affirmations F1 à F13

| | Verdict | Preuve |
|---|---|---|
| F1 | Confirmé | `setup:674` (`K` sans fin de ligne, puis `printf '%s\n'`) ; `setup:607` ; `openssl rand -hex 32 \| wc -c` → 65. `settings.json` reçoit la clé nettoyée (l. 613). |
| F2 | Confirmé | `day0:1439-1441` ; `kubectl create secret … --from-file … --dry-run=client` → 8 octets pour `FAUXCLE\n`. |
| F3 | Partiel | Aucun nettoyage : `controller:59`, `run_repair.py:55`, `run_ui_agent.py:51`, `llm_preflight.py:64` (fichier : `.strip()`, l. 68). Mais le contrôleur n'appelle pas oMLX : il cherche la clé dans les modifications des agents pour bloquer une fuite (`controller:278-279,1512`, `mca_core.py:124-126`) ; avec `\n`, une fuite en milieu de ligne passe, sans message. Les agents s'arrêtent à leur propre contrôle : « oMLX injoignable : ValueError », classé panne d'infrastructure (`mca_worker_common.py:154-157`). |
| F4 | Confirmé | `Bearer FAUXCLE\n` → `ValueError: Invalid header value`. Le préflight affiche les mêmes deux lignes pour cet en-tête et pour un port fermé (reproduit) : cause invisible. |
| F5 | Confirmé | `test_setup.sh:402,460,465,532` (`$(cat …)`) ; fixtures en `\n` l. 413-434 ; faux `openssl` l. 140 ; le faux `curl` reçoit une clé déjà nettoyée. `[ "FAUXCLE" = "$(cat f)" ]` vrai, `cmp` faux. Aucun test ne cite `omlx-credentials`. |
| F6 | Partiel | Le chemin existe (`setup:267` non bloquant, `die` l. 671 après l'étape 5). Mais oMLX 0.7.2 **sans clé** accepte tout tant qu'il n'écoute que sur le Mac (`server.py:383-386`), et ramène toute autre écoute à `127.0.0.1` dans `settings.json` (`cli.py:105-140`). D'où : `--check` affiche « ✔ clé de MCA acceptée » à tort, aucun fichier de clé n'est écrit, l'adresse ajoutée est défaite au redémarrage ; d'après le code, arrêt à l'étape 6 sur le message général de reprise, ou au Day-0 sur « OMLX_API_KEY_FILE absent ». Le faux oMLX des tests (401 sans clé, l. 82) diffère du vrai. « ≈ 6,9 Go » compte le `.dmg` (0,88 Go), non téléchargé si oMLX est là. |
| F7 | Confirmé | `setup:297` ; seul le tableau en parle (l. 364), comme l'étude le dit. |
| F8 | Confirmé | Le fil ne montre que des Mac où oMLX tournait déjà (l. 215, 325, 499) ; tests avec faux `hdiutil`, `openssl`, `omlx-cli`. |
| F9 | Partiel | Confirmé : `AppConfig.swift:270`, `AppDelegate.swift:187-198` ; `cli.py:808-850` (lancement par `open -gj`, l. 740) ; `admin/auth.py:350`. Nuances : le 0600 vaut quand le serveur Python écrit le fichier (`settings.py:1587`), pas garanti quand l'application l'écrit (`AppConfig.swift:358`, aucun droit fixé). Surtout, `omlx start` attend 60 s (`cli.py:1162`) un point de contact que l'application n'ouvre qu'**après** la fenêtre bloquante « Enable `omlx` in Terminal? » (`AppDelegate.swift:176-181`, l. 258), affichée quand `omlx` n'est pas dans le PATH (`ShellEnvWriter.swift:113`) : sur un Mac neuf. |
| F10 | Tient, à resserrer | Rien ne nettoie la clé. Contre-exemples : fichier propre mais **refusé** → réécrit en 33 octets → échec ; `SKIP_LLM_PREFLIGHT=1` (`day0:2973,3071`, documenté) → étapes 9 et 12 sans contrôle → VERT, agents cassés ; oMLX sans clé → autre échec (F6) ; oMLX absent → échec probable dès l'étape 6 (F9). L'arrêt « à l'étape 9 » n'est pas immédiat : le Day-0 continue, demande le jeton Woodpecker (`finalize \|\| true`, l. 2982) et ne sort en erreur qu'à la fin (l. 3080). |
| F11 | Confirmé, datable | `setup-4.log:16` « clé de MCA acceptée ». `ls -l` : fichier daté du **12/10/2026 à 15:57** (gardé par `cp -p`), 30 min après `03a9f1a`, qui fait lire `~/.omlx/api_key` au Day-0 ; le README de `b57c056` le dit « créé automatiquement », sans code qui le fasse. L'auteur reste inconnu, pas la date. |
| F12 | Confirmé, deux nuances | Durées, verdicts, tailles, ordre conformes aux journaux (setup-5, day0-6, rapport de 12:10, fichier de 33 octets daté 11:25). Corrections d'heures justes (`901b37b` 12:12, `7a5d042` 12:39, `c23e3bb` et `75fa7de` 12:55 ; 13:02 et 13:04 exacts). Nuances : les « 21 images réimportées des archives » sont 13 importées, 4 réimportées après contrôle, 4 reconstruites depuis le cache du builder (qui interroge docker.io) ; le code de sortie de `teardown --check` n'est pas dans son journal. |
| F13 | Partiel | Faits et lignes justes, trois erreurs. (1) §2 : 44 caractères base64 valent pour 31, 32 et 33 octets (calculé). (2) §4 : les clés secondaires, « à vérifier », sont déjà connues (MCA-313, `research.md` §5.1 ; `test_setup.sh:74`) : `auth.sub_keys`, inférence seule (`admin/auth.py:430`), création et retrait par `/admin/api/sub-keys` (`admin/routes.py:2078,2134`). (3) Piste 1 : `--from-literal="$(tr …)"` met la clé dans les arguments de `kubectl`, visibles par `ps`. Il manque : repérage des fuites, remplacement de la clé affichée, oMLX sans clé, fenêtre du premier lancement, test du Secret. |

## 3. Objections et risques

**Bloquant (pour décider)**
- **B1. « oMLX sans clé » mal décrit** (F6). 1.1 prévoit un NO-GO puis « copiez la clé » : la détection ne se déclenche pas, il n'y a rien à copier, et l'essai auprès d'oMLX ne prouve rien. *Correction* : détecter par les réglages (`auth.api_key` vide) et par une clé tirée au hasard (200 = vérification coupée) ; dire que l'utilisateur devra **créer** une clé, ce qui change son oMLX (décision à lui) ; corriger le faux oMLX.
- **B2. Fenêtre bloquante au premier lancement** (F9). D'après le code, `omlx-cli start` échoue après 60 s ; les gestes guidés disent alors « glissez oMLX dans Applications », où il est déjà. La preuve partielle proposée (second serveur) ne passe pas par l'application : elle ne verrait rien. *Correction* : citer ce risque dans l'annonce ; envisager `suppressShellPathPrompt` pré-écrit dans `~/Library/Application Support/oMLX/cli-path-prefs.json`, ou un lancement visible avec la réponse à donner ; prouver sur un compte macOS neuf.

**Important**
- **I1. Day-0 hors du correctif de la question 1.** Un fichier fait à la main avec saut de ligne final (éditeur, `echo`) échoue encore ; « plus de message 0 trompeur » est faux tant que le préflight ne change pas. *Correction*, dans toute option : nettoyer à la création du Secret, sans clé en argument (`--from-file=api-key=<(tr -d '\r\n' < "$OMLX_API_KEY_FILE")`), et faire dire au préflight que l'en-tête est invalide.
- **I2. Contrôleur.** Repérage des fuites affaibli (F3) ; la relance du Day-0 ne le redémarre pas (l. 2086 ; redémarrages l. 776, 1708, 2699). Dans la preuve, `--finalize` l'a très probablement redémarré (nouveau jeton), sans journal.
- **I3. Clé principale affichée par l'agent** (entrée 12:15) : oMLX écoute sur `::`, réseau local compris (`setup-5.log:52`), et cette clé ouvre son administration. MCA-343 ne la remplace que « si la plateforme sort du test ». *Correction* : proposer de la remplacer maintenant (décision de l'utilisateur), puis refaire la copie de MCA.
- **I4. Option 2.2.** « Seulement si oMLX l'accepte » ne protège pas (oMLX sans clé accepte tout ; un lien symbolique dans `/tmp` ferait lire un autre fichier), et fait doublon : `~/.omlx/api_key` sert déjà de dépôt sans terminal. *Si gardée* : refuser les liens, exiger propriétaire, 0600, taille et forme, essai avec une clé au hasard.
- **I5. Fidélité, question 2.** « Suivre le même emplacement dans /tmp … cohérent avec le premier sujet » veut d'abord dire y ranger la clé puis l'y reprendre (2.3, ou 2.2 et 2.3). Dire 2.2 « la plus fidèle » force le sens.
- **I6. « Bon moment » (§6.5).** « Plus rien n'est interactif avant /etc/hosts » est faux : `sudo -v` (`setup:435`, Homebrew absent, cas du Mac neuf), `softwareupdate` (l. 543), lancement d'oMLX (l. 638) ; contraire au §6.1. La recommandation reste juste, pour une autre raison : avant la question, `--check` peut dire NO-GO sans rien changer.
- **I7. Option 1.2.** « Le script ne lit plus la clé des réglages » est faux, sauf à changer `omlx_cle_admin` (l. 694 : le rechargement exige la clé principale) et `omlx_sert_le_modele` (l. 202).
- **I8. `SKIP_LLM_PREFLIGHT=1`** : VERT avec des agents cassés, le pire résultat ; l'étape 12 devrait le dire.

**Mineur**
- m1. MCA-343 §2 : raisonnement base64 faux (F13).
- m2. MCA-343 §4 : l'argument Time Machine vaut aussi pour `~/.omlx` (`tmutil isexcluded` → `[Included]` pour les deux), qui est en 0755 ; les risques propres à `/tmp` (dossier partagé, fichier posé d'avance, perte au redémarrage) ne sont pas cités.
- m3. Option 1.3 : fichier créé avant le `chmod` avec les droits par défaut, `\r` gardé. Écrire `(umask 077; pbpaste | tr -d '\r\n' > ~/.omlx/api_key)`.
- m4. Collage : vider le presse-papier après lecture (`pbcopy < /dev/null`, il passe sur les autres appareils) ; saisie masquée (`read -s`), comme pour le jeton Woodpecker (`day0:2603-2607`).
- m5. Le contrôle local de l'étape 6 nettoie la clé et prend un `OMLX_API_KEY` exporté s'il existe : aligné sur les pods, il aurait vu le défaut dès l'étape 6.
- m6. « Hors question — oMLX absent » : choix de l'agent conclu par « dites-le », sans numéro ni format d'arbitrage (§7).
- m7. Lignes périmées au §14, question 64 (`setup:584-586`, `651-655`) ; étude en deux copies : dire laquelle fait foi.

**Procédure provisoire (§9 ter.6)** : conforme à l'accord (copie par l'IA, clé jamais affichée) ; l'entrée 12:15 limite l'accord à « ce geste seulement », le plan l'étend : citer l'accord élargi de 12:50. Oublis :
- (a) « 0 » veut aussi dire « injoignable » : vérifier d'abord la taille (`ls -l` : 33 au lieu de 32).
- (b) Redémarrer le contrôleur : `kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache -n mca-system rollout restart deployment/mca-controller`.
- (c) `api_key.mca313-avec-saut-de-ligne`, copie en clair, n'est ni listée par la désinstallation (`teardown:227`) ni citée au §9 ter.7.
- (d) Un redémarrage du Mac entre désinstallation et réinstallation efface la copie de `/tmp` alors que le fichier de clé est déjà effacé : « refaire la copie » devient impossible ; donner la commande de m3.
- (e) La copie ne vérifie pas qu'aucun fichier ni lien n'existe déjà dans `/tmp` (sans gravité ici).

## 4. Options manquantes ou mal décrites

- **Commun à la question 1** (pas une option) : nettoyer à la création du Secret, préflight qui nomme l'erreur, contrôle local aligné sur les pods.
- **1.0, Day-0 seul** : à proposer comme correctif minimal (une ligne, un test) ; règle la réinstallation, oMLX absent et les fichiers faits à la main, pas le cas sans clé.
- **1.4, clé secondaire propre à MCA** : à ajouter. L'installateur crée par l'API d'oMLX une clé `mca` réservée à l'inférence, l'écrit proprement et la retire à la désinstallation : les agents n'administrent plus oMLX, la clé principale ne sort plus de `settings.json`. Coût : une entrée ajoutée aux réglages de l'utilisateur, annoncée, sous son accord.
- **Nettoyer chez chaque lecteur** : non ; cinq endroits plus des bibliothèques, pour une seule source.
- **Trousseau macOS** : utile à MCA-343 (sauvegarde sans fichier en clair, survit au redémarrage), mais macOS peut demander l'accès par une fenêtre ; option de la question 2.
- **Secret créé sans fichier** (réglages d'oMLX ou clé secondaire, par l'entrée standard) : supprime `~/.omlx/api_key` et la question de la sauvegarde ; limite : oMLX aux réglages illisibles.
- **Question 2** : manquent 2.2 et 2.3 ensemble, `$TMPDIR` (privé, 0700), le Trousseau.
- **oMLX absent**, en question 4 : (a) automatique tel quel, annoncé ; (b) automatique avec la fenêtre traitée, puis preuve réelle ; (c) prérequis manuel (NO-GO) jusqu'à cette preuve.

## 5. Mon avis indépendant

- **Question 1 : 1.1 amendée** (Day-0 dans le même lot, cas sans clé détecté par les réglages, collage masqué), et j'ajouterais **1.4**, à recommander si l'utilisateur accepte qu'MCA ajoute une clé à son oMLX. *Pourquoi* : tout passe par la création du Secret, et la clé secondaire supprime la copie de la clé principale. Accord partiel.
- **Question 2 : 2.1.** *Pourquoi* : une fois la clé écrite proprement, `/tmp` n'apporte rien (`~/.omlx/api_key` sert déjà de dépôt) et lire un dossier partagé ajoute un risque. Désaccord avec 2.2.
- **oMLX absent : garder l'automatique** (décision 46 : la condition « si ce n'est pas prévu » n'est pas remplie), mais traiter la fenêtre et prouver sur un compte macOS neuf avant d'en faire le cas normal ; d'ici là, l'annonce prévient de la fenêtre et donne le repli manuel. *Pourquoi* : la faisabilité du 31/10 reposait sur une lecture incomplète du premier lancement. D'accord sur le fond ; pas sur la forme (il fallait une question numérotée).

## 6. Non vérifié

- oMLX 0.7.2 en réel (lu dans son code seulement) : la fenêtre bloquante (le lancement en arrière-plan la cache-t-il ?), le serveur sans clé, les droits du fichier écrit par l'application, la fréquence des oMLX sans clé. *Pour trancher* : un compte macOS neuf, ou un oMLX de test sur un autre port (`OMLX_BASE_PATH`), sur accord.
- OpenHands et LiteLLM face au saut de ligne (bibliothèques absentes ici) : essai avec l'image `mca-repair-node` et un faux serveur.
- Fichiers hors liste non ouverts (`.start`, `.end`, `.exit`, `/tmp/mca313-verify.*`, journaux de la nuit) ; pod de diagnostic et `cmp -s` sans trace.
- Exclusion de `/private/tmp` par Time Machine ; Mac d'origine des commits du 12/10 ; règle n° 2 (aucun sous-agent) pendant l'étude, que le fil ne dit pas.
- Vérifié : `check_project_rules.py` → CONFORMES sur les deux branches ; `git grep sk-omlx` → aucune ligne ; branches à jour, arbre propre dans le dossier de la preuve.
