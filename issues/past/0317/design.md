# Défauts trouvés à la relecture d'MCA-313 : décisions avant correction

Relecture du 31/10/2026, en lecture seule, de `git diff main...mca-313-setup` (lots L1 à L6 d'MCA-313), comparée à `issues/present/0313/plan.md`. Rien n'a été modifié. Les questions continuent la numérotation d'MCA-313 (dernière : 47).

## 1. Relevé

### 1.1 Bloquant
- **Contrôle complet rouge** au dernier commit (`46f7eff`) : `bin/check_all.sh` → `EXIT=1`, `AU MOINS UN CONTRÔLE EN ÉCHEC` (1161 tests, 1 échec : `test_check_project_rules`). Cause : `issues/present/0313/comments.md:142-143`, un paragraphe sur deux lignes (`PROJECT_RULES.md` §4.6) ; le commit L6, documentation seule, n'a lancé aucun contrôle. Questions 48 et 49.

### 1.2 Importants (confirmés en lisant le code)
- **Désinstaller avec le moteur `container` arrêté** (état `coupure`, après un redémarrage du Mac) : la console propose Désinstaller ; `bin/teardown_mca.sh` ne démarre pas le moteur ; le `--destroy` du Day-0 (`bin/mca-init-day0-kiac_mca.sh:2807`) prend un `kiac` muet pour « cluster déjà supprimé », efface contextes, jeton et `/etc/hosts`, et la commande annonce « ✔ Désinstallation terminée » alors que les machines virtuelles et les données restent. `--check` ne voit pas le cluster non plus (`bin/teardown_mca.sh:64`). Question 51.
- **Jeton Woodpecker d'une ancienne installation compté comme bon** : sur le MacBook Pro, `kiac get clusters` → « No kiac clusters found. », mais `bin/setup_mca.sh --check` → « ✔ prêt : 10/13 Jeton Woodpecker » (le fichier existe). L'installation sauterait l'étape du jeton ; le `--finalize` du Day-0 le refuse (`load_wp_token`, `GET /user`) mais ne redemande rien tant que le fichier existe (ligne 2612) : la plateforme resterait sans boucle de correction, découvert seulement à `--verify`. Question 52.
- **Sortie muette aux étapes 1 à 4 de l'installation** (`bin/setup_mca.sh:231`, `"$4"` sans `||`, aucun piège ERR) : un `brew bundle`, un démarrage du moteur ou l'installeur de Homebrew qui échoue arrête tout sans message, sans compte rendu ROUGE, avec le code de l'outil (parfois 2, réservé à « option inconnue »). Correction mécanique (§2).
- **Copie d'oMLX interrompue** : relancée, la commande voit le dossier `oMLX.app` et le croit installé (`bin/setup_mca.sh:390`), n'écrit jamais la clé ni les réglages, et l'étape 6 ne peut plus réussir. Correction mécanique (§2).

### 1.3 Mineurs
- `docs/manuals/administrator/operating-principles.md:18` : le cache d'images « supprimé par `--purge-all` » (retiré).
- `docs/manuals/commands/all-commands.md` : §5.1 `[--purge-images | --check]` (elles se combinent) ; §5.2 parle encore du niveau `recette` (devenu `acceptance`) ; « le script ne contient aucun `rm` » (il en affiche, il n'en exécute aucun) ; ligne d'index de la console sans Installer ni Désinstaller ; « Installer ? (o/N) » alors que le script affiche `[o/N]`.
- `code/tests/test_setup.sh` laisse un dossier vide `/tmp/mca-omlx.*` à chaque passage (252 présents le 31/10 à 16:30) ; deux cas relèvent le code de sortie sans le contrôler (plan §5.10 n° 8) ; le cas « un `.part` est repris » passerait sans `.part` ; `MCA_CONTAINER_UNINSTALL` n'est utilisée par aucun test, contrairement au fil.
- `bin/reset_mca.sh platform` affiche « Ce qui reste sur le Mac » (désinstaller Homebrew, effacer le cache) en pleine reconstruction.
- `bin/platform_mca.sh` : `cluster_existe` (`grep -w`) trouve `mca-cluster` dans `mca-cluster-2`, la nouvelle `kiac_connait_le_cluster` non : `status` et `start` peuvent se contredire.
- Panneau « Remettre les tests à zéro » : ne dit pas que la plateforme passe ensuite en Pause. Curseur de l'accueil : question 53.
- `bin/setup_mca.sh` : passerelle vide « à vérifier » dans `--check` mais bloquante à l'installation ; fichiers `.rejete` écrasés et recopiés avec le modèle ; message « jeton absent » inatteignable avec le vrai Day-0 ; forme des durées du compte rendu (plan §6.6).
- Suivi : `plan.md:5` dit encore « pas encore approuvé » ; horodatage du fil d'MCA-313 hors d'ordre (entrées datées 16:30 à 17:40 pour des commits de 14:40 à 14:57) ; trois sujets de commit de plus de 72 caractères déjà poussés (`5203c25`, `acc22d3`, `155ca3e`), non réécrits (`AGENTS.md` §1).
- Règles : `AGENTS.md` dit « une seule branche : `main` », le plan approuvé impose `mca-313-setup`. Question 54.

### 1.4 Conforme (vérifié)
`config/downloads.txt` et `config/Brewfile` identiques au plan (`diff`), empreintes concordantes avec `research.md` ; `--check` n'écrit rien (relecture) ; essais à blanc réels sur le MacBook Pro : `bin/platform_mca.sh status` → « plateforme non installée (aucun cluster…) », juste (moteur en marche, aucun cluster, contexte périmé) ; `bin/setup_mca.sh --check` → GO, 6 étapes à faire ; les tests n'ont touché ni `.local/state/`, ni `~/.zprofile`, ni `/Applications` ; `--purge-all` et `reset all` refusés en code 2 ; commits poussés ; fusion simulée avec `origin/main` sans conflit, `AGENTS.md` à 14 947 octets.

### 1.5 À observer pendant la preuve sur le Mac Studio (plausibles, non prouvés)
Console ouverte avant Homebrew : elle peut continuer à proposer « Installer » après l'installation (outils introuvables dans son environnement) ; `hdiutil attach` figé si le `.dmg` d'oMLX affiche une licence ; place libre sous 100 Go à une reprise après le Day-0 (refus définitif) ; oMLX déjà lancé qui ne voit pas le modèle copié avant son redémarrage.

## 2. Corrections mécaniques (sans question, sur le feu vert de l'utilisateur)
Sortie muette des étapes 1 à 4 (passer par le message « corrigez puis relancez » et le compte rendu ROUGE) ; copie d'oMLX dans un nom temporaire puis renommée ; `reset platform` sans « Ce qui reste » ; `cluster_existe` à nom exact ; nettoyage du dossier `/tmp` des tests ; tests renforcés (codes de sortie, reprise du `.part`, `MCA_CONTAINER_UNINSTALL`) ; textes et documents du §1.3 ; mention de la Pause dans le panneau ; `plan.md:5` ; entrée du fil d'MCA-313 qui rectifie les heures (sans réécrire les anciennes).

## 3. Questions
Pour les développeurs qui ouvrent des PR et pour les applications qui passent dans la chaîne, les questions 48, 49, 50, 53 et 54 ne changent rien ; la 51 et la 52 touchent l'installation elle-même, et la 52 décide si les correctifs de sécurité des applications sont appliqués automatiquement après une réinstallation.

### Question 48 — Comment remettre le contrôle au vert, alors que la règle interdit de modifier une entrée du fil
**Situation** : le défaut est une entrée du fil d'MCA-313 écrite sur deux lignes ; `PROJECT_RULES.md` §4.4 dit qu'une entrée n'est « jamais modifiée ni supprimée ». Ajouter une entrée ne suffit pas : l'ancienne reste en défaut. **Pourquoi vous** : c'est une exception à une règle du projet.
- **48.1 Joindre les deux lignes en une seule**, texte identique au caractère près, et l'écrire dans une nouvelle entrée du fil. Développeurs : rien. Administrateur : contrôle vert en 0,4 s de vérification. Applications : rien. Coût : une minute ; réversible. Exception à noter dans `PROJECT_RULES.md` §4.4 : « seule une correction de mise en forme exigée par le contrôle des règles, signalée dans une nouvelle entrée ».
- **48.2 Ne rien toucher, exempter les fils de la règle « un paragraphe = une ligne »** dans `check_project_rules.py`. Plus de défaut de ce genre, mais la règle §4.6 ne vaut plus pour les fils, que l'outil de synchronisation enverra sur une forge. Coût : un test et le contrôleur à changer.
- **Si vous ne décidez pas** : la branche reste rouge, rien ne peut y être commité proprement (chaque commit de code exige un contrôle vert), la preuve sur le Mac Studio part d'une branche rouge.
- **Recommandation : 48.1** — le contenu ne change pas, seule la mise en forme ; la règle garde son sens.

### Question 49 — Que contrôler quand on ne modifie que de la documentation
**Situation** : votre règle du 28/10 : « aucun contrôle, jamais » pour la documentation seule. Or le contrôle des règles du projet lit aussi les fils, les fiches et les documents (noms, paragraphes, liens) : c'est lui qui a laissé passer le défaut de la question 48. Il dure 0,4 s (`python3 code/mca/tools/check_project_rules.py`, mesuré). **Pourquoi vous** : c'est revenir sur une règle que vous avez posée.
- **49.1 Lancer seulement le contrôle des règles (0,4 s) avant un commit de documentation**, jamais le contrôle complet. Développeurs et applications : rien. Administrateur : un défaut de forme est vu avant de partir, plus de branche rouge par surprise. Réversible.
- **49.2 Garder « aucun contrôle »** : les défauts de forme sont découverts au prochain contrôle complet, parfois par un autre agent, au milieu d'un autre travail.
- **49.3 Un crochet git (`pre-commit`) qui lance ce contrôle de 0,4 s à chaque commit**, sans compter sur la discipline des agents. Fiable, mais c'est un réglage local au dépôt cloné : à poser sur chaque Mac (le Mac Studio aussi), et un commit est refusé sur un simple défaut de forme.
- **Si vous ne décidez pas** : 49.2, le même incident peut revenir.
- **Recommandation : 49.1** — 0,4 s, aucun réglage à poser, dans l'esprit de votre règle (le contrôle complet reste interdit pour la documentation).

### Question 50 — Où et quand corriger les défauts relevés
**Situation** : la preuve réelle sur le Mac Studio (installer, désinstaller, réinstaller) n'a pas encore été faite. Le plan dit qu'une preuve qui échoue ouvre une nouvelle issue ; il ne dit rien des défauts trouvés avant elle. **Pourquoi vous** : c'est le périmètre et l'ordre du travail.
- **50.1 Dans MCA-313, avant la preuve** : un petit plan (lot de correction), votre accord, puis la preuve sur le code corrigé. Administrateur : une seule preuve longue (plusieurs heures) à faire, sur le bon code. Coût estimé : une à deux heures d'agent, contrôle complet compris.
- **50.2 Faire la preuve d'abord, corriger ensuite dans de nouvelles issues** : la preuve risque d'échouer ou de passer à côté (la désinstallation en état coupé n'y est pas jouée) ; la preuve est à refaire après les corrections.
- **50.3 Importants dans MCA-313 avant la preuve, mineurs dans une issue à part** : preuve sur le code sûr, documents et tests mineurs plus tard ; deux suivis au lieu d'un.
- **Si vous ne décidez pas** : rien n'avance, MCA-313 attend.
- **Recommandation : 50.1** — tous les défauts sont petits et dans les fichiers d'MCA-313 ; une seule preuve sur le Mac Studio.

### Question 51 — Que fait la désinstallation quand le Mac a redémarré et que le moteur des machines virtuelles est arrêté
**Situation** : elle croit le cluster déjà supprimé, efface les réglages qui permettent de le joindre, annonce la réussite, et laisse sur le disque les machines virtuelles et toutes les données de Forgejo (dizaines de Go) ; ensuite la plateforme se dit « non installée ». Même défaut pour « Reconstruire le cluster ». **Pourquoi vous** : c'est une action destructive et ce qu'elle promet.
- **51.1 Démarrer d'abord le moteur (quelques secondes, sans mot de passe), puis supprimer ; si le cluster reste injoignable, s'arrêter sans rien effacer** avec la commande à lancer. Administrateur : un seul geste, même après un redémarrage ; jamais de fausse réussite. Coût : petit (une fonction, ses tests) ; l'essai à blanc dit aussi « moteur arrêté : il sera démarré ».
- **51.2 Refuser tant que le moteur est arrêté**, avec la commande pour le démarrer. Sûr, mais un geste de plus à la main.
- **51.3 La console démarre toute la plateforme avant de désinstaller** (comme pour Vérifier) : plusieurs minutes à rallumer un cluster pour le supprimer, et la commande en ligne reste fautive.
- **Si vous ne décidez pas** : une désinstallation après un redémarrage peut laisser des dizaines de Go et un ancien cluster que la réinstallation reprendrait tel quel.
- **Recommandation : 51.1**.

### Question 52 — Que faire d'un jeton Woodpecker resté d'une installation précédente
**Situation** : le jeton est rangé dans un fichier ; si le cluster a disparu sans passer par la désinstallation, le fichier reste. L'installation le croit bon et saute sa demande ; la fin d'installation constate qu'il est refusé mais ne redemande rien : la plateforme tourne sans sa boucle de correction automatique, et seul le verdict final le signale. C'est le cas en ce moment sur le MacBook Pro. Pour les applications : tant que la boucle est inactive, aucune mise à jour de sécurité n'est préparée ni réparée automatiquement, et les développeurs ne reçoivent aucune PR de correctif. **Pourquoi vous** : c'est un secret, et le geste demandé à la personne.
- **52.1 La fin d'installation, quand Woodpecker refuse le jeton, le met de côté (renommé, jamais affiché) et redemande le jeton par le geste guidé** ; l'essai à blanc compte le jeton « à faire » quand il n'y a pas de cluster. Administrateur : un geste guidé de plus quand c'est nécessaire, jamais une plateforme à moitié active. Coût : petit ; vaut aussi pour « Reconstruire le cluster ».
- **52.2 Même chose, mais le jeton refusé est effacé** au lieu d'être mis de côté : aucun secret inutile sur le disque ; contraire à « la commande n'efface jamais un fichier » d'MCA-313, mais un jeton refusé ne sert plus à rien (le Day-0 efface déjà un jeton refusé à la saisie, ligne 2565).
- **52.3 Ne rien changer** : on compte sur le verdict final ; la personne doit comprendre seule qu'il faut supprimer le fichier.
- **Si vous ne décidez pas** : une réinstallation après une disparition du cluster finit sans boucle de correction.
- **Recommandation : 52.2** — même règle que la saisie (jeton refusé = effacé), aucun secret mort sur le disque.

### Question 53 — Sur quelle entrée s'ouvre l'accueil de la console
**Situation** : « Remettre les tests à zéro » est maintenant active dès qu'une installation existe et vient en tête de liste ; l'accueil s'ouvre donc dessus, au lieu de Démarrer ou Production. Entrée ouvre son panneau, où Non est choisi d'abord : rien ne part sans un second geste. **Pourquoi vous** : c'est ce que voit chaque utilisateur.
- **53.1 Placer « Remettre les tests à zéro » plus bas, juste avant « Désinstaller »** : l'accueil s'ouvre de nouveau sur le geste utile (Démarrer, Production ou Pause). Coût : une ligne et ses tests.
- **53.2 Garder l'ordre, mais ouvrir l'accueil sur le premier geste de conduite** (Démarrer, Production, Pause) : l'ordre affiché reste celui du plan.
- **53.3 Ne rien changer.**
- **Si vous ne décidez pas** : l'accueil s'ouvre sur une remise à zéro.
- **Recommandation : 53.1** — plus simple, et la remise à zéro rejoint les gestes rares.

### Question 54 — Une seule branche, ou une branche par chantier d'exécution
**Situation** : `AGENTS.md` dit « une seule branche : `main` » (29/10), mais le plan approuvé d'MCA-313 impose `mca-313-setup`, et la règle d'MCA-315 dit que toute branche locale est poussée. `main` a avancé de trois commits (MCA-314 à MCA-316) ; la fusion simulée passe sans conflit. **Pourquoi vous** : règle du projet et fusion (jamais sans votre accord).
- **54.1 Garder `mca-313-setup` jusqu'à la preuve réussie, puis fusion sur votre accord ; écrire dans `AGENTS.md` l'exception « une branche par chantier quand son plan approuvé le prévoit »**. Le Mac Studio clone la branche pour la preuve ; `main` ne reçoit que du prouvé.
- **54.2 Fusionner dans `main` après les corrections, avant la preuve** : la règle « une seule branche » redevient vraie tout de suite ; `main` contient alors une installation pas encore prouvée.
- **54.3 Revenir à la règle stricte** : fusion dès que possible et plus jamais de branche ; les prochains plans travaillent sur `main`.
- **Si vous ne décidez pas** : la règle et la pratique restent contradictoires, chaque agent peut trancher autrement.
- **Recommandation : 54.1**.

## 4. Tâches bloquées et tâches qui peuvent avancer
Bloqué par les questions : toute correction de code (question 50, puis votre accord), la remise au vert (48), la règle des contrôles (49), la preuve sur le Mac Studio (50 et 54). Peut avancer sans décision : rien côté code ; côté documentation, les corrections du §1.3 qui ne relèvent que du texte, sur votre feu vert pour les faire dans ce lot ou non (question 50).

## 5. Décisions de l'utilisateur (31/10/2026, 16:46)

| Question | Décision | Conséquence |
|---|---|---|
| 49 | Règle inchangée : documentation seule = jamais de test de code ; les contrôles propres à la documentation restent permis | Avant un commit de documentation, le contrôle des règles du projet (0,4 s) peut être lancé ; `AGENTS.md` §3 et la skill `commit-and-push` précisés |
| 50 | La preuve sur le Mac Studio est l'étape prévue d'MCA-313 | Lecture retenue : les défauts du §1 sont corrigés dans MCA-313 (plan court, puis accord de l'utilisateur), puis la preuve est faite une seule fois sur le code corrigé |
| 52 | Un jeton d'une autre installation n'est jamais gardé : il n'est plus valable | Jeton refusé par Woodpecker = effacé, puis redemandé par le geste guidé ; sans cluster, l'essai à blanc compte le jeton « à faire » |
| 53 | Sans installation : l'accueil s'ouvre sur « Installer la plateforme » ; sinon, comme avant MCA-313 | Curseur sur le geste habituel (Démarrer, Production, Pause…), jamais sur « Remettre les tests à zéro » par défaut |

Encore ouvertes : 48 (pourquoi la règle, réponse donnée dans le chat), 51 (cas du moteur arrêté, précisé dans le chat), 54 (confirmation demandée : la réponse contredit la règle « une seule branche : `main` » du 29/10).

## 6. Décisions de l'utilisateur (31/10/2026, 16:55)

| Question | Décision | Conséquence |
|---|---|---|
| 48 | 48.1 : une entrée du fil peut recevoir une correction de mise en forme exigée par le contrôle des règles | Exception écrite dans `PROJECT_RULES.md` §4.4 ; fil d'MCA-313 et fil de cette issue corrigés ; contrôle des règles conforme |
| 50 | Confirmée : corriger d'abord, pour ne faire la preuve sur le Mac Studio qu'une fois | Plan court de correction dans MCA-313, puis accord de l'utilisateur, puis la preuve |
| 51 | 51.1 : la désinstallation démarre le moteur si nécessaire et fait ce qu'il faut pour que tout soit désinstallé | Jamais « Désinstallation terminée » si le cluster existe encore ; même règle pour « Reconstruire le cluster » |
| 52 | Confirmée ; précision : le cluster de ce Mac n'a jamais été installé (le jeton venait d'une autre installation) | Inchangée : un jeton d'une autre installation est effacé |
| 53 | Confirmée | Inchangée |
| 54 | 54.1 : 1 issue = 1 branche ; la règle « une seule branche : `main` » du 29/10 était une mauvaise interprétation | `AGENTS.md` §1 et skill `commit-and-push` réécrits : branche `mca-<n>-<sujet>` quand l'issue passe en exécution, poussée, fusionnée dans `main` sur accord une fois prouvée, puis supprimée ; prise de notes sur `main` |

Toutes les questions de cette issue sont tranchées.

## 7. Questions posées après l'exécution du lot L6 bis (31/10/2026)

Elles continuent la numérotation (dernière : 54). Elles viennent de la demande de l'utilisateur : « Je suis pas sûre qu'on aurait pensé au cas où OMLX aurait été déjà installé. C'est le cas sur le Mac studio. », « Ajoute ça au plan pour que ce soit corrigé ensuite », et de la revue des prérequis de la preuve sur le Mac Studio (MCA-313, `plan.md` §8 ter et §9), et d'un essai dans un clone neuf (question 59). **Aucun code n'est modifié tant que l'utilisateur n'a pas tranché puis donné son accord d'exécuter.**

### Question 55 — Sur quel Mac fait-on la preuve réelle, et dans quel état de départ
**Situation** : le plan prévoit la preuve sur « le Mac Studio, juste après `git clone`, rien d'installé ». Or (a) l'utilisateur dit qu'oMLX est déjà installé sur le Mac Studio ; (b) la machine où l'agent travaille se déclare Mac Studio (modèle `Mac15,14`, puce M3 Ultra, nom « MacStudioS », macOS 26.7.2, 451 Go libres) alors que la consigne de la session la décrivait comme le MacBook Pro de référence ; elle a déjà Homebrew, tous les outils, `container`, oMLX 0.7.2 en service et aucun cluster (`bin/platform_mca.sh status` → « plateforme non installée »). **Pourquoi vous** : seul l'utilisateur sait quelle machine est laquelle et ce qu'il accepte d'y défaire.
- **55.1 Preuve sur un autre Mac que celui de l'agent, tel qu'il est (oMLX déjà là, le reste neuf)**. *Ce qui se passe* : on adapte le plan à cet état de départ (voir question 56) puis on joue la procédure. *Développeurs* : rien. *Administrateur* : un Mac à préparer, 1 à 3 h de présence, rien à défaire sur la machine de développement. *Applications* : aucune touchée. *Coût / réversibilité* : faible ; la désinstallation de la procédure remet le Mac en l'état.
- **55.2 Preuve sur la machine de l'agent, sans rien désinstaller** (reprise : outils et oMLX restent). *Ce qui se passe* : elle crée un vrai cluster ici (≈ 80 à 100 Go, lignes dans `/etc/hosts`, mot de passe du Mac), puis le désinstalle. Elle ne prouve pas l'installation des outils. *Développeurs* : rien. *Administrateur* : la machine est occupée plusieurs heures et sa configuration réseau change le temps de l'essai. *Applications* : aucune. *Réversibilité* : la désinstallation de la procédure la défait.
- **55.3 Preuve sur la machine de l'agent après avoir retiré Homebrew, les outils et oMLX** (vrai « Mac neuf »). *Ce qui se passe* : la preuve la plus complète, mais l'IA locale en service s'arrête et son modèle est à retélécharger si on retire `~/.omlx`. *Administrateur* : de l'ordre d'une demi-journée, l'IA locale indisponible pour ses autres usages. *Réversibilité* : coûteuse (≈ 6,9 Go de téléchargements).
- **Si vous ne décidez pas** : la preuve ne démarre pas ; l'agent ne lance aucune installation réelle de lui-même.
- **Recommandation : 55.1** — c'est l'intention du plan (un Mac qui n'a pas servi), sans risque pour la machine de développement. Dites aussi, dans votre réponse, laquelle des deux machines est le « Mac Studio ».
- **Tâches bloquées** : la preuve (L7), la clôture d'MCA-313 (L8). **Peuvent avancer** : les corrections décidées aux questions 56 et 57.
- *Détails techniques pour l'agent* : `sysctl -n hw.model` → `Mac15,14` ; `scutil --get ComputerName` → `MacStudioS` ; `df -h /System/Volumes/Data` → 451 Go libres.

### Question 56 — Que fait l'installation quand oMLX est déjà installé et réglé par l'utilisateur
**Situation** : le plan avait prévu « un oMLX déjà installé est utilisé tel quel » mais pas ce cas réel. Sur la machine de l'agent (oMLX 0.7.2 installé dans `/Applications`, en service, qui connaît le modèle Qwen3.5-9B-MLX-4bit mais l'a rangé ailleurs que dans `~/.omlx/models/`) : (1) l'essai à blanc dit « ouvrez oMLX » alors qu'il est ouvert ; (2) l'installation téléchargerait 6,9 Go (dont le `.dmg` d'oMLX, inutile) et recopierait 6 Go du modèle ; (3) un oMLX installé ailleurs que dans `/Applications` fait échouer l'étape sur « le port 8000 est déjà pris » ; (4) si la clé n'est pas dans `~/.omlx/api_key`, l'échec arrive tard et sans explication ; (5) il écoute sur toutes les adresses du Mac (`*:8000`), ce qu'MCA n'aurait pas réglé ainsi pour un oMLX qu'il installe ; (6) la liste « Ce qui reste sur le Mac » de la désinstallation propose `rm -rf` sur cet oMLX et ses données sans dire qu'ils sont peut-être les vôtres. **Pourquoi vous** : cela touche à l'IA locale que vous utilisez pour autre chose, à la sécurité (qui peut parler à oMLX) et à ce que l'installation a le droit de changer chez vous.
- **56.1 Respecter oMLX tel quel et le vérifier**. *Ce qui se passe* : l'installation interroge oMLX avec sa clé pour savoir s'il sert le modèle attendu ; si oui, elle ne télécharge ni le `.dmg` ni le modèle et continue ; si non (modèle absent, clé introuvable, adresse inaccessible aux machines virtuelles), elle s'arrête en disant le geste exact à faire, sans rien modifier chez vous. L'essai à blanc et « Ce qui reste » disent la vérité (« installé par vous ? gardez-le »). *Développeurs* : rien de visible tant que l'IA locale répond. *Administrateur* : un geste manuel possible si oMLX n'est pas prêt ; aucun redémarrage de votre oMLX ; 7 Go de téléchargement évités. *Applications* : les corrections automatiques de PR dépendent d'oMLX ; si le contrôle est vert elles marchent, sinon l'installation le dit avant la mise en service. *Coût / réversibilité* : moyen (code et tests de l'étape 6, de `--check`, du téléchargement et de `teardown`), aucun effet irréversible.
- **56.2 Compléter oMLX**. *Ce qui se passe* : comme 56.1, mais l'installation corrige elle-même ce qui manque : copie du modèle, écriture de la clé dans le fichier de MCA, redémarrage d'oMLX pour qu'il voie le modèle. *Développeurs* : rien. *Administrateur* : moins de gestes, mais votre oMLX est redémarré (vos autres usages coupés quelques secondes) et ses réglages peuvent être modifiés ; plus de risque d'effet de bord. *Applications* : comme 56.1. *Coût / réversibilité* : plus élevé ; certains changements (réglages) se défont mal.
- **56.3 Exiger un oMLX installé par MCA** : si oMLX existe déjà, l'installation refuse et demande de le désinstaller d'abord. *Administrateur* : simple à coder, mais vous perdez votre réglage et l'IA locale en service. *Réversibilité* : mauvaise pour vous.
- **Si vous ne décidez pas** : le comportement actuel reste : message trompeur, téléchargements inutiles, risque d'échec tardif sur le Mac Studio.
- **Recommandation : 56.1** — en accord avec la règle déjà écrite (« ne pas modifier les réglages d'un oMLX que l'utilisateur gère », décision 40.2) : on vérifie, on informe, on ne touche pas.
- **Tâches bloquées** : la correction de l'étape 6 et de `--check`, et la preuve (L7). **Peuvent avancer** : tout le reste.
- *Détails techniques pour l'agent* : `bin/setup_mca.sh` `omlx_fait` (modèle cherché dans `~/.omlx/models/$MODELE/config.json`), `action_omlx`, `omlx_installer_auto` (port), `config/downloads.txt` (le `.dmg` est la première ligne), `bin/teardown_mca.sh` `ce_qui_reste` ; `plan.md` §8 ter.1.

### Question 57 — Quelle correction pour la désinstallation sur un Mac sans `container` ni `kiac`
**Situation** : à votre demande (« 6. Ajoute ça au plan pour que ce soit corrigé ensuite »), j'ai rangé « à corriger ensuite » le point 6 de mon compte rendu : sans `container` ni `kiac`, la désinstallation ne cherche aucun cluster, efface contextes, jeton et lignes de `/etc/hosts`, puis annonce la réussite ; si les outils ont été retirés avant, des fichiers de machines virtuelles peuvent rester sans que la commande le dise. J'ai aussi rangé le point 9 (message trompeur « installation interrompue » quand Woodpecker est injoignable), au cas où c'était lui que vous visiez. **Pourquoi vous** : c'est ce que la désinstallation a le droit d'affirmer (« jamais de fausse réussite », décision 51).
- **57.1 Refuser** : sans `container` ni `kiac`, la commande s'arrête en code 1 avant d'effacer quoi que ce soit, avec la marche à suivre. *Administrateur* : sûr, mais les lignes de `/etc/hosts` et les contextes d'un cluster déjà disparu restent à nettoyer à la main. *Développeurs / applications* : rien.
- **57.2 Continuer mais le dire** (recommandé) : elle nettoie contextes, jeton et `/etc/hosts`, puis conclut « ⚠ Désinstallation terminée, mais container ou kiac est introuvable : impossible de vérifier qu'aucune machine virtuelle ne reste » avec le dossier à regarder. *Administrateur* : un nettoyage complet possible après un retrait des outils, jamais de fausse réussite. *Développeurs / applications* : rien.
- **57.3 Ne rien changer** : comportement actuel, sans avertissement.
- **Si vous ne décidez pas** : 57.3 ; le point 9 est corrigé dans tous les cas (mécanique, sans arbitrage).
- **Recommandation : 57.2**. Si le point 6 que vous visiez est un autre (le 9, ou une autre ligne de mon compte rendu), dites-le : il est déjà au plan (§8 ter.2).
- **Tâches bloquées** : la correction de la désinstallation. **Peuvent avancer** : le reste.

### Question 58 — Comment le Mac de la preuve récupère le dépôt
**Situation** : `origin` est un dépôt nu rangé dans iCloud Drive (dossier « WORK save » dont le nom se termine par une espace). Un `git clone` y fonctionne sur la machine de l'agent (essayé le 31/10/2026 dans un dossier de test). Le plan écrivait seulement `<adresse du dépôt origin>`. L'autre Mac n'y arrive que si iCloud Drive y est actif et si le dossier est entièrement téléchargé. **Pourquoi vous** : cela dépend de votre configuration iCloud et de la règle « `origin` est un dépôt local, pas GitHub ».
- **58.1 Cloner depuis le dossier iCloud** après avoir vérifié que l'autre Mac le voit (`git ls-remote "<chemin>" mca-313-setup`). *Administrateur* : aucun outil de plus ; risque : fichiers iCloud non téléchargés. *Réversibilité* : totale.
- **58.2 Copier un fichier `git bundle`** (McaDrop, clé USB) : indépendant d'iCloud, un fichier à transporter ; à refaire si la branche avance.
- **58.3 Pousser vers un dépôt distant privé (forge)** : contredit la règle actuelle ; non retenu sans décision explicite de votre part.
- **Si vous ne décidez pas** : la procédure garde 58.1 avec le contrôle `git ls-remote` ; si le contrôle échoue, 58.2.
- **Recommandation : 58.1** avec 58.2 en secours.
- **Tâches bloquées** : le début de la preuve (L7). **Peuvent avancer** : les corrections.

### Question 59 — Le contrôle complet doit-il rester rouge dans un clone neuf, tant que le cache d'images n'existe pas
**Situation** : essayé le 31/10/2026 dans un `git clone` neuf de la branche (dossier de test) : `bin/check_all.sh` → un seul contrôle en échec, « Fonctions du script 1 » : trois cas « archive périmée » (`docker.io/local/mca-controller:v1`, `mca-ci-tools:v1`, `mca-repair-node:v1`). Le test lit le dossier `.local/offline-images/` (cache d'images, ignoré par git, créé par le script 1) et compare ses archives au verrou : sans cache, il échoue. Tout le reste est vert (1161 tests Python, tests shell, `shellcheck`). Les 272 tests d'écran de la console sont ignorés, faute de `.local/venv-console/` (normal : la console n'est pas installée). **Pourquoi vous** : c'est la règle « ne jamais assouplir un test ».
- **59.1 Le test se contente de dire « non vérifiable : pas de cache d'images » quand `.local/offline-images/` n'existe pas**, et reste exigeant quand le cache existe. *Développeurs* : rien. *Administrateur* : le contrôle complet est vert sur un Mac fraîchement cloné ; le jour où le cache existe, une archive périmée fait toujours échouer. *Applications* : rien. *Coût* : faible ; *réversible*.
- **59.2 Ne pas toucher au test, l'écrire dans la doc** : `bin/check_all.sh` n'est vert qu'après le script 1. *Administrateur* : un premier contrôle rouge sur un clone neuf à expliquer (y compris pour l'IA d'exécution et un autre modèle de relecture).
- **59.3 Faire fabriquer au test son propre petit cache** (archives factices) : plus long à écrire, le test ne dépend plus de rien.
- **Si vous ne décidez pas** : 59.2 de fait ; la preuve sur le Mac Studio n'en dépend pas (elle ne lance pas `check_all.sh`).
- **Recommandation : 59.1**.
- **Tâches bloquées** : aucune. **Peuvent avancer** : tout.
- *Détails techniques pour l'agent* : `code/tests/test_download_script_helpers.sh` lignes 23 à 28 (`tar_label`, `versions.lock`).

## 8. Seconde relecture, après le lot L6 bis (31/10/2026, Opus 5.5)

Faite sur `mca-313-setup` (tête `1b5643f`), en lecture seule, par trois relectures indépendantes (installation, désinstallation et état de la plateforme, console et documents), chaque constat important revérifié ensuite dans le code. Contrôle complet sur la branche : `EXIT=0`, `Ran 1161 tests`, `Ran 272 tests`, `TOUS LES CONTRÔLES SONT VERTS`. Les écarts déjà déclarés dans le fil d'MCA-313 et ceux du plan §8 ter ne sont pas repris. Les corrections sont rangées dans MCA-313, `plan.md` §8 quater (décision 50 : corriger avant la preuve) ; aucune n'est faite sans l'accord de l'utilisateur.

### 8.1 À corriger avant la preuve (confirmés en lisant le code)
1. **`/etc/hosts` peut être vidé** : quand la mise à jour de `/etc/hosts` n'a pas pu se faire (pas de terminal, mot de passe refusé), la désinstallation conclut « exécutez la commande sudo affichée plus haut » ; or cette commande (`cp … && cat '<fichier temporaire>' > /etc/hosts`, `mac_hosts_*` du Day-0) vise un fichier temporaire déjà effacé : recopiée, elle vide `/etc/hosts` (la redirection tronque avant l'échec de `cat`) ; seule la copie `.avant-mca` reste. Même renvoi après `--destroy`.
2. **Fausse réussite quand `kiac` manque mais que `container` est là** : `--destroy` ne cherche le cluster que si `kiac` existe ; sans lui, « non trouvé (déjà supprimé) », puis contextes, jeton et `/etc/hosts` effacés et « ✔ Désinstallation terminée », alors que `container` verrait encore les machines virtuelles `kiac-<cluster>-*`. Cas plus large que celui de la question 57 (Mac sans les deux outils) : voir §8.3.
3. **Production mise en Pause après un redémarrage du Mac** : l'installation ne garde la Production que si l'état trouvé vaut exactement `production` ; après un redémarrage, il vaut `coupure` (dernier état : `production`), le Day-0 rallume la plateforme en Production, puis l'étape 13 la met en Pause : les mises à jour de sécurité s'arrêtent (règle R1).
4. **Copie du modèle interrompue prise pour complète** : la copie (≈ 6 Go quand le clone APFS échoue) et le contrôle « déjà fait » ne regardent que `config.json` ; coupée après lui, la copie n'est jamais refaite et l'échec n'apparaît qu'au préflight du Day-0.
5. **Préflight local d'oMLX jamais rejoué** : s'il échoue (modèle lent à charger), la relance trouve l'étape 6 « déjà faite » (oMLX répond, clé et `config.json` présents) ; sa sortie est jetée, et le geste guidé affiché dit « glissez oMLX dans Applications » alors qu'il y est.
6. **`setup --check` conseille la Pause d'une plateforme en Production ou en test** (« à faire : 13/13 Pause → bin/platform_mca.sh pause ») alors que l'installation, elle, la garde (règle R1).
7. **Le panneau « Remettre les tests à zéro » promet la Pause** (« Ensuite la plateforme passe en Pause », texte demandé par le plan §8 bis.4) ; hors test, `bin/reset_mca.sh acceptance` laisse l'état inchangé (Production reste en Production) ; `all-commands.md` se contredit d'une section à l'autre et le test fige ce texte en état `pause` seulement.

### 8.2 À corriger, de moindre portée
1. `settings.json` d'oMLX écrit par redirection directe et contrôlé par `[ ! -e ]` : interrompu, il reste vide et n'est plus jamais réécrit (la clé, elle, est contrôlée par `-s`).
2. Le compte rendu de l'installation donne l'état trouvé au départ (`ETAT_FINAL`), jamais relu à la fin ; le Quick Start est proposé même sur une plateforme trouvée en Production.
3. Étape 11 annoncée « faite » sans contrôle quand le Day-0 a obtenu le jeton mais que sa phase 2 a échoué (`finalize || true`) ; seul `--verify` rattrape, sans nommer la phase 2.
4. Empreintes du modèle (≈ 6 Go) recalculées quatre à cinq fois par installation (2 à 3 min perdues).
5. Désinstallation : lignes de `/etc/hosts` comptées par une expression plus large que celle du Day-0 (lignes commentées, noms qui ne font que contenir `forgejo`…) : « SAUF /etc/hosts » annoncé à tort ; ce cas sort en code 0 ; `du` en échec peut arrêter `--check` en silence (code 1).
6. Jeton SonarQube (`.local/secrets/sonar-token.txt`) du cluster désinstallé jamais enlevé ni cité, alors que l'« Attendu » dit « les jetons de ce cluster » (sans effet sur le fonctionnement : la réinstallation le régénère).
7. `vms_en_marche` (`bin/platform_mca.sh`, hors du diff) filtre `^kiac-<cluster>-`, qui trouve aussi `kiac-<cluster>-2-*` : même défaut que celui corrigé ailleurs par le nom exact.
8. Documents : `teardown.md` ne fait pas réinstaller par `bin/setup_mca.sh` et promet encore un nettoyage d'oMLX ; `README.md`, `quick-start.md`, `cheatsheet.md` et INST-1 de `user-acceptance-plan.md` ignorent l'installation en une commande ; `all-commands.md` ne dit pas l'arrêt « kiac ne répond pas » de `start`, ni `-h` et le code 2 de `teardown` et `reset` ; durée de `reset acceptance` contradictoire (« quelques secondes à 2 min » contre « 2 à 5 min ») ; docstring périmée dans `code/mca/console/lancement.py` (« Remettre à zéro → les tests »).
9. Tests qui ne prouvent pas ce qu'ils disent : « hosts intact » de `test_confirmations_destruction.sh` (le faux `sudo` échoue toujours) ; « oMLX installé mais muet : rien n'est modifié » de `test_setup.sh` (réglages écrits) ; « rien du dossier .rejetes n'est copié » (ne peut pas échouer) ; « Remettre les tests à zéro pendant un test » (ouvre le panneau sans rien lancer). Cas sans test : `kiac` absent avec `container`, sonde d'oMLX qui rend 401, état `coupure` à l'installation, copie partielle du modèle, préflight local en échec puis relance.

### 8.3 Ce qui demande une décision
- **Question 57, élargie** : le cas « `container` présent, `kiac` absent » s'y ajoute. Dans ce cas, la désinstallation peut voir les machines virtuelles (`container list -a`, noms `kiac-<cluster>-*`). Recommandation complétée : **57.2** pour un Mac sans les deux outils, et **refus sans rien effacer** quand `container` voit encore des machines virtuelles du cluster (message : réinstaller `kiac` par `brew install saiyam1814/tap/kiac`, puis relancer). Jamais de fausse réussite (décision 51).
- **Oubli rattaché à la question 56** : la relance automatique d'oMLX (`start`, Day-0, `--verify`) redémarre aussi un oMLX que son propriétaire a volontairement réglé sur `127.0.0.1` seulement ; avec 56.1, elle ne relancerait que si l'adresse des machines virtuelles figure dans les réglages d'oMLX. Autre effet possible avec un oMLX lancé sur un dossier de base personnalisé (`OMLX_BASE_PATH`) : réglages, clé et modèle écrits dans `~/.omlx`, qu'il ignore ; même réponse.
- **Tout le reste se tranche sans vous** : les points 3, 6 et 7 du §8.1 et le Quick Start du §8.2 par la règle R1 (la Production n'est jamais quittée sans geste) ; le point 6 du §8.2 par l'« Attendu » ; les autres sont des défauts.
- **À savoir pour la fusion, plus tard** : `mca-313-setup` et `origin/main` se fusionnent avec deux conflits, `AGENTS.md` et `.claude/skills/commit-and-push/SKILL.md` (règle d'MCA-315 « toute branche locale poussée », sur `main`, contre la réécriture 54.1 « 1 issue = 1 branche », sur la branche) ; la fusion attend votre accord et ce conflit se résout en gardant les deux règles.

## 9. Décisions de l'utilisateur (31/10/2026, 18:49)

| Question | Décision | Conséquence |
|---|---|---|
| 55 | Preuve **sur ce Mac Studio, tel qu'il est** (*« c'est un bon test puisque il y a déjà des choses installées … on verra donc si l'installation et la désinstallation sont résiliantes et peuvent s'adapter »*) | MCA-313, `plan.md` §9 : clone dans `mca_test`, outils et oMLX gardés ; l'installation et la désinstallation sont lancées par l'utilisateur |
| 56 | 56.1, complété : *« il faut vérifier que l'installation d'omlx dispose du modèle nécessaire à la plate-forme. Si ce n'est pas le cas il faut le télécharger pour faire en sorte que OMLX soit conforme à la plate-forme »* | oMLX vérifié et gardé ; le modèle manquant est téléchargé et ajouté à son dossier de modèles (relu sans redémarrage) ; constat rectifié : sur ce Mac, le modèle est absent (MCA-313, `research.md` §5.2) |
| 57 | Principe d'adaptation : *« S'il y a quelque chose de déjà là et ben on regarde si c'est compatible avec la plate-forme, si ça l'est tant mieux on garde sinon on complète ou on installe la bonne version. Si on désinstalle et qu'un composant est absent bah c'est super y a pas besoin de l'enlever »* | Désinstallation sans `kiac` : nœuds enlevés par `container rm -f` au nom exact ; sans `container` : réussite ; installation : compatible gardé, sinon complété ou mis à niveau (MCA-313, `plan.md` §8 ter) |
| 58 | 58.1 (*« Ta recommandation est ce qui a été déjà demandé »*) | Clone depuis `origin` ; sur ce Mac Studio, clone local ; `git bundle` inutile ici |
| 59 | 59.1 | Archives du cache « non vérifiables » sans `.local/offline-images/` |

Toutes les questions de cette issue sont tranchées ; les corrections sont dans MCA-313 (lot L6 ter).
