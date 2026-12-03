# Conception — « Démarrer » proposé dès que la plateforme est arrêtée

Ce document dit ce qu'il faut corriger pour que l'accueil de la console reconnaisse une plateforme arrêtée et propose « Démarrer »,
comme le prévoit MCA-204 ; les faits et les mesures sont dans `research.md`. Rien n'est réalisé sans le feu vert de l'utilisateur.

## 1. Ce qui doit marcher

Ouvrir la console sur une plateforme arrêtée affiche, en quelques secondes, « ARRÊTÉE » (arrêtée par Arrêter) ou « arrêtée »
(arrêt d'une autre façon), et « Démarrer » est actif. Cela doit valoir quel que soit le dossier du projet d'où la console est lancée,
et quelle que soit la durée de l'arrêt. C'est déjà la règle d'MCA-204 (`design.md` §2) ; la correction ne change aucune règle.
La vérification complète (`--verify`), elle, reste liée au dossier d'où la plateforme a été installée (§5).

## 2. Correction proposée

### 2.1 Le relevé regarde d'abord les machines virtuelles

Dans `etat_releve` (`bin/platform_mca.sh`), juste après le cas « aucun cluster » :

- **aucune machine virtuelle du cluster en marche** (`vms_en_marche`, qui lit `container list` au nom exact des nœuds, en moins
  d'une seconde) : le cluster est éteint, **on ne l'interroge pas**. L'état est `arretee` si le fichier d'état du Mac dit
  `arretee: true`, sinon `coupure`, avec le dernier état connu du fichier s'il existe (sinon `null`). Jamais `inconnu` dans ce cas ;
- **machines en marche** : le cluster est interrogé comme aujourd'hui, mais par l'essai borné du §2.2 ; s'il ne répond pas, le
  fichier du Mac fait foi comme aujourd'hui (`inconnu` ne reste possible que là : machines en marche, cluster muet, aucun fichier).

Effet mesurable : sur la plateforme arrêtée d'aujourd'hui, le relevé passe de 55 s (`inconnu`) à moins de 3 s (`coupure`), et la
console active « Démarrer ».

### 2.2 Un seul essai de l'API, borné à 5 s

`api_repond` (`bin/mca-init-day0-kiac_mca.sh:277`) devient `kubectl --context "$CTX" --request-timeout=5s get --raw /readyz` :
une seule requête, sans découverte de l'API (5 s mesurées pour `/livez` sur le cluster éteint, contre 25 s pour `get nodes` ;
`/readyz` est la même sorte de requête). Sur le cluster en marche : « ok » en 0,02 s, contre 0,53 s pour `get nodes`
(`research.md` §6). La question posée est la même (« l'API répond-elle ? ») : `/readyz` ne dit « ok » que si l'API est prête à
servir, comme une lecture de `nodes` qui réussit ; `/livez` dirait seulement que le processus vit, parfois avant qu'elle soit prête. `etat_releve` et `etat_travail` (`bin/platform_mca.sh:64` et 89) l'utilisent à la place de
`kc get nodes` ; les lectures suivantes n'ont lieu que si l'API a répondu (inchangé). Les autres appelants d'`api_repond`
(`deja_demarree`, Arrêter et son attente du cluster, `bin/acceptance_mca.sh:389` ; sur la branche d'MCA-310, aussi
`--governance-status`) gagnent le même délai borné.

### 2.3 La branche d'MCA-310

Le relevé de la gouvernance, propre à cette branche, appelle `api_repond` : avec le §2.2, il ne coûte plus que 5 s sur un cluster
éteint. Mieux : `commande_etat` ne le lance que si le cluster a répondu au relevé (une ligne). Ce point se fait sur la branche
d'MCA-310, quand `main` y sera reportée, sur l'accord de l'utilisateur.

**Hors du plan** (règle n° 4, `plan.md` §1) : avec les §2.1 et §2.2, le relevé de cette branche tient en 6 s environ sur une
plateforme arrêtée, sous les 20 s de la console ; « Démarrer » y est donc proposé sans ce point, qui reste une économie de 5 s
laissée à MCA-310.

### 2.4 Ce qui ne change pas

- Le délai de 20 s de la console : l'allonger ferait attendre l'utilisateur à chaque retour sur l'accueil.
- Les règles de la console (`gestes_actifs`) : elles activent déjà « Démarrer » pour `arretee` et `coupure`.
- Démarrer lui-même (`commande_demarrer`) : il lit le vrai état dans le cluster une fois les machines rallumées.
- L'emplacement du fichier d'état du Mac (`.local/state/` du dossier du projet : rien ne s'écrit hors d'`mca/`).

### 2.5 Tests (petits et rapides d'abord)

- `code/tests/test_plateforme.sh` (détail : `plan.md` §2.1) :
  - faux `container` sans machine en marche, sans fichier d'état du Mac, faux `kubectl` qui attend comme le vrai quand l'API est
    éteinte → `status --json` dit `coupure`, `dernier_etat` nul, en moins de 3 s, et le journal du faux `kubectl` ne montre
    **aucun** appel au cluster ;
  - la même chose avec le fichier qu'écrit Arrêter → `arretee`, sans appel au cluster ;
  - faux `container` aux machines en marche, faux `kubectl` muet → un seul appel, `get --raw /readyz` avec `--request-timeout=5s` ;
  - le cas de la ligne 179 (« sans cluster ni fichier : état inconnu ») reste : ses machines sont en marche, seul cas où `inconnu`
    reste possible ;
  - preuve que ces tests échouent avec l'ancien script (`.claude/rules/checks-and-tests.md`, MCA-179 : copie jetable, faux outils en
    tête du `PATH`).
- `code/tests/test_console_plateforme.py` : rien à ajouter ; il vérifie déjà qu'un relevé `coupure` active « Démarrer » (ligne 61)
  et la ligne d'état de `coupure` (lignes 123 et 124).
- Essai réel sur le cluster de test arrêté, depuis un dossier sans fichier d'état du Mac : console → « Démarrer » actif → Démarrer
  → contrôle GO ; durées notées dans le fil ; la plateforme revient ensuite à l'état trouvé.

### 2.6 Texte affiché

Pour `coupure` sans dernier état connu, la ligne d'état de la console et la sortie de `status` ne disent plus « Mac redémarré ? »
(supposition fausse ici) mais « arrêtée — dernier état connu : inconnu » ; `bin/platform_mca.sh start` reste indiqué.

**Retiré du plan** (règle n° 4, `plan.md` §1) : le texte d'aujourd'hui ne gêne pas « Démarrer » ; le changer toucherait aussi deux
tests existants. Il reste : « arrêtée (Mac redémarré ?) · dernier état connu : inconnu ».

### 2.7 Documents

`docs/manuals/commands/all-commands.md`, rubrique `status` : l'état vient d'abord des machines virtuelles, puis du cluster (un essai
borné à 5 s), sinon du fichier du Mac ; `coupure` possible sans fichier. Ce document est lu par le code : contrôle complet. Les
autres documents qui décrivent le relevé se cherchent avec la skill `doc-check`.

## 3. Pour que la console de l'utilisateur en profite

La console est lancée depuis le dossier d'MCA-310 (branche `mca-310-spec`). La correction se fait sur la branche de cette issue,
partie de `main`, où le défaut existe aussi (30 s, `inconnu`). Elle n'atteindra la console de ce dossier qu'après deux fusions, chacune
sur l'accord explicite de l'utilisateur : cette branche dans `main`, puis `main` dans la branche d'MCA-310 (le §2.3 n'y est pas
nécessaire). En attendant : accueil → « Toutes les commandes » → `bin/platform_mca.sh start`, essayé le 02/11 : « GO » en
3 min 18 s (`research.md` §6).

## 4. Choix de l'agent (à revoir si besoin)

- Machines arrêtées sans fichier du Mac → `coupure` plutôt qu'`arretee` : on ne sait pas si Arrêter les a éteintes ; Démarrer lit
  de toute façon le vrai état dans le cluster.
- Essai de l'API par `kubectl get --raw` plutôt que `curl` : même contexte, mêmes certificats, aucun outil de plus.
- `/readyz` plutôt que `/livez` (§2.2) : « prête à servir », comme la lecture de `nodes` qu'il remplace.
- Correction partie de `main`, pas de la branche d'MCA-310 : le défaut y existe, et une branche par issue.
- §2.3 et §2.6 hors du plan (règle n° 4) : ils ne sont pas nécessaires pour que « Démarrer » soit proposé.
- Vérification lancée hors du dossier d'installation : aucun changement de code (§5).

## 5. La vérification lancée depuis le dossier d'MCA-310

### 5.1 Ce qui s'est passé

Après le démarrage par « Toutes les commandes » (02/11, 12:14 à 12:17, « GO : la plateforme est démarrée (pause) »), la console du
dossier d'MCA-310 a lancé `bin/mca-init-day0-kiac_mca.sh --verify` (12:18), comme l'invite la fin de Démarrer. Arrêt immédiat :
« référence de l'image locale 'controller' absente de …/versions.lock : relancez le script de téléchargement ». Faits : `research.md`
§5 et §6.

### 5.2 Ce que cet échec dit, et ce qu'il ne dit pas

- Il ne dit rien de la santé de la plateforme : elle est saine (relevé de 12:27, `research.md` §6).
- Il vient du dossier d'où la vérification est lancée, pour deux raisons dont chacune suffit :
  1. **Le code.** Ce dossier porte le code d'MCA-310, qui n'est pas dans `main`. Ce code lit les noms des images que fabrique MCA
     (contrôleur, outils de CI…) dans la liste du cache d'images (`versions.lock`, lignes `LOCALIMAGE`), que seul le script 1 de
     cette branche écrit. Ce dossier n'a aucun cache d'images ; et aucun cache fait avec `main` n'a ces lignes.
  2. **Les fichiers de l'installation.** La plateforme a été installée le 01/11, de 18:54 à 19:13, depuis
     `/Users/fire/code/projects/mca_test/mca` (preuve d'MCA-313), avec le code de `main`. C'est ce dossier-là qui garde ce dont la
     vérification a besoin : le cache d'images (essai du registre), le jeton Woodpecker (contrôle de SonarQube), les mots de passe.
     Même la vérification de `main`, lancée d'un autre dossier, ne serait pas complète (d'après le code, non essayé).
- Démarrer, lui, n'a besoin d'aucun fichier du dossier : il a marché depuis le dossier d'MCA-310.

### 5.3 Correction : aucune dans le code d'MCA-351

- Le produit est une installation, administrée depuis le dossier d'où elle a été installée (`AGENTS.md`, règle n° 4). Plusieurs
  clones du projet sur le même Mac, c'est notre façon de développer, pas le produit. La vérification se lance donc depuis le dossier
  d'installation.
- Pour vérifier la plateforme d'aujourd'hui :
  `cd /Users/fire/code/projects/mca_test/mca && bin/mca-init-day0-kiac_mca.sh --verify` (ou « Vérifier » dans la console ouverte
  depuis ce dossier, `bin/console_mca.sh`).
- Après la correction d'MCA-351, la console de n'importe quel dossier proposera « Démarrer » ; seule la vérification complète reste
  liée au dossier d'installation.

### 5.4 À noter pour MCA-310 (pas dans cette issue)

- À la fusion d'MCA-310, toute installation dont le cache d'images vient de `main` (sans lignes `LOCALIMAGE`) verra `--verify`
  s'arrêter au même endroit, tant que le script 1 n'a pas été relancé dans son dossier d'installation. C'est le passage d'une
  installation existante au nouveau nommage des images, qui revient à MCA-310.
- Le relevé d'état de cette branche reste sous les 20 s de la console sans le §2.3 (§2.3, « Hors du plan »).
