Ce document dit ce qui sera fait pour finir MCA-340, dans quel ordre, dans quels fichiers et avec quels contrôles ; le découpage en lots et les prompts sont dans `supervision.md`.

# Plan d'MCA-340

## 1. Ce qui est décidé

- **08/11/2026** (fil de la branche, `design.md` §4 de la branche) : la commande `--remove-project NOM` avec une vérification finale « il ne reste rien » ; une recette qui part d'historiques vierges dans Forgejo, Woodpecker et SonarQube, sans rien retélécharger. Redit le 09/11 (« 5.3 »).
- **12/11/2026** (`design.md` §8.7) : option 8.3.1. La branche est mise à jour avec `main` tout de suite, hors plateforme ; les essais réels se font sur la plateforme de ce Mac (`mca-cluster`, FastBookPro) une fois MCA-350 fusionnée et le dossier `mca` revenu sur `main`.

Le code est déjà écrit : branche `mca-340-recette-vierge`, lots A à D du 08/11 (fil de la branche). Ce plan ne réécrit rien : il met la branche à jour, la prouve, puis la fusionne sur l'accord de l'utilisateur.

## 2. Point de départ

- Branche `mca-340-recette-vierge`, tête `6b4eb28e4c69eb3524f843aa08c50a681b51aa05` (09/11/2026 09:07), partie du `main` `5d612d4` du 08/11.
- Elle n'existe que sur la forge du Mac Studio (`forgejostudio`), injoignable depuis ce Mac le 12/11/2026. Sa copie locale est la référence distante `forgejostudio/mca-340-recette-vierge` du dossier `mca` : on la lit de là (lecture seule). Si `forgejostudio` répond au moment du lot et porte une autre tête, on s'arrête.
- Seul `banc-local` (`http://forgejo.local/ci-admin/mca.git`) sert de dépôt pour pousser, comme pour MCA-372.
- Le dossier `mca` et `mca-cluster` servent à MCA-350 : le lot 1 n'y touche pas (ni changement de branche, ni écriture, ni commande de plateforme).

## 3. Lot 1 : mise à jour de la branche avec `main` (maintenant, hors plateforme)

Fusion simulée le 12/11/2026 dans des clones jetables de `/tmp` (fil, même date) ; le prompt de `supervision.md` §3 reprend chaque geste et son résultat attendu.

### 3.1 Annuler le doublon d'MCA-352

Le commit `dbfbda6` (« MCA-352 : verdict clair à la fin de --verify ») a codé MCA-352 sur cette branche, alors qu'une autre version est fusionnée dans `main` (`2a57e39`) et l'issue close. On l'annule par `git revert`, **sans son fil** : le revert touche exactement `bin/mca-init-day0-kiac_mca.sh`, `code/tests/test_day0_generation.sh`, `docs/manuals/administrator/verification.md` et `docs/manuals/commands/all-commands.md` ; le conflit qu'il pose sur l'ancien fil d'MCA-352 se résout en gardant la version de la branche. Commit : `MCA-340 : doublon d'MCA-352 annulé, déjà fusionné dans main`.

### 3.2 Fusionner `main` dans la branche

`git merge --no-ff banc-local/main`, message `MCA-340 : fusion de main dans la branche de travail`. Conflits attendus, et seulement ceux-là :

| Fichier | Résolution |
|---|---|
| `issues/present/0340/issue.md` | la version de `main` (déjà l'union des deux, écrite le 12/11) |
| `issues/present/0340/design.md` | la version de la branche (§1 à §7), puis le §8 de `main` (de la ligne `## 8. ` à la fin) ; la note en italique de `main` qui annonce les §4 à §7 n'est pas reprise |
| `issues/present/0340/comments.md` | la version de la branche, une ligne vide, puis les entrées de `main` à partir de `## 2026-11-09 12:47 — utilisateur` jusqu'à la fin : toutes les entrées, dans l'ordre des dates |
| `issues/past/0352/issue.md` | la version de `main` (issue close) |
| `issues/present/0352/comments.md` (supprimé sur `main`, modifié sur la branche) | supprimé. Ses quatre entrées du 08/11 ne vont pas dans `past/` (une issue close ne se réécrit pas) ; elles restent lisibles par `git show 6b4eb28:issues/present/0352/comments.md` |

Les trois fichiers d'MCA-340 se reconstruisent par commande, depuis leurs sources (`supervision.md` §3), qu'ils soient en conflit ou non. Tout autre conflit arrête le lot (`git merge --abort`).

Ce que la fusion apporte aussi, voulu : MCA-339 et MCA-357 passent dans `future/` (décision de l'utilisateur du 08/11, appliquée sur la branche) ; `docs/manuals/commands/all-commands.md` ne garde qu'un paragraphe « Lire la fin (MCA-352) ».

### 3.3 Contrôles hors plateforme

Sur la tête de la branche mise à jour, sans aucun cluster :
- `bash -n` et `shellcheck` des scripts touchés par la branche ;
- `bash code/tests/test_recette_helpers.sh`, `bash code/tests/test_day0_generation.sh`, `bash code/tests/test_gitops_remove.sh` ;
- `python3 -m unittest test_mca_controller test_controleur_doc test_console_catalogue test_console_confirmations` (dans `code/tests`) ;
- contrôle des règles du projet.

Le contrôle complet (`bin/check_all.sh`) se lance à la vérification du lot 1 par le superviseur : c'est la fin d'un lot compliqué (`AGENTS.md` §3).

### 3.4 Après le lot 1

Le superviseur coche sur `main` les cases prouvées par les tests de la branche à jour : copies du code effacées, aucune trace dans le contrôleur, commande `--remove-project` avec sa vérification finale, manuels à jour. Restent ouvertes : historiques vierges, contrôle complet à la validation, essais réels.

## 4. Lot 2 : seconde mise à jour, après la fusion d'MCA-350

Quand MCA-350 est fusionnée dans `main` (elle apporte aussi MCA-370, MCA-371 et MCA-372) : nouvelle fusion de `main` dans la branche. Conflits prévisibles : le nombre de commandes attendu par `code/tests/test_console_catalogue.py`, l'index de `docs/manuals/commands/all-commands.md`, `code/mca/console/commandes.toml` et le Day-0 (les deux côtés ajoutent des commandes). Le prompt s'écrit à ce moment, après une nouvelle simulation par `git merge-tree`, avec la résolution de chaque conflit décidée d'avance ; contrôle complet à la vérification.

**Fait le 12/11/2026** : MCA-350 est fusionnée dans `main` (`b89a0d0`, accord de l'utilisateur du 12/11, fil d'MCA-350). Fusion de `main` (`08c212c`) dans la branche (`eca7f6c`) rejouée dans un clone jetable : quatre conflits, et seulement ceux-là ; `code/mca/console/commandes.toml`, `docs/manuals/commands/all-commands.md` et les fiches se fusionnent seuls. Résolutions, appliquées par le script de `supervision.md` §7 :

| Fichier | Résolution |
|---|---|
| `bin/mca-init-day0-kiac_mca.sh` (en-tête) | les deux lignes de `--remove-project` (branche), puis la ligne de `--verify` de `main` (codes 0, 1 et 3) |
| `code/tests/test_console_catalogue.py` | 59 commandes au départ, + 2 de la branche (`check-clean`, `--remove-project`), + 3 de `main` (`--lan-check`, `--init-clone`, `--platforms-check`) = **64** ; commentaire de `main` complété par celui de la branche |
| `docs/manuals/administrator/business-rules.md` | les deux côtés ont créé une règle R13 : R13 (oMLX, MCA-371) et R14 (clones, MCA-370) de `main` gardées ; la règle de la recette vierge (MCA-340) devient **R15**, après R14. Aucun autre document ne cite ces numéros |
| `docs/manuals/administrator/verification.md` | le point 11 bis de la branche (les copies d'un projet retiré partent avec lui), puis le point 11 ter de `main` (plateformes du Mac) |

Rejoué ainsi : aucun marqueur restant, `bash -n` du Day-0 correct, `python3 -m unittest test_console_catalogue` → 36 tests OK, dates du fil d'MCA-340 dans l'ordre, fiche identique à celle de `main`, contrôle des règles conforme ; 18 fichiers hors `issues/` diffèrent de `main`, les mêmes qu'au lot 1. Le commit de fusion se fait avec `--cleanup=strip`, pour ne pas garder les lignes `# Conflicts:` (écart 2 du lot 1).

## 5. Lot 3 : essais réels sur `mca-cluster`, depuis le dossier `mca`

Après le lot 2, dans le dossier `mca` passé sur `mca-340-recette-vierge` (arbre propre, aucun autre chantier en cours). Gestes, dans l'ordre :
1. skill `cluster-health` ; état de départ noté (`bin/platform_mca.sh status`) ;
2. le contrôleur de la branche rendu effectif : `bin/offline_images_download_script_kiac_mca.sh --only controller` (modifie `.local/offline-images/` : **accord explicite de l'utilisateur**, écrit dans le prompt du lot), puis `CONFIRM_REINSTALL_INFRA=mca-cluster bin/mca-init-day0-kiac_mca.sh --reinstall-infra-repo` (code 0, `Verdict : GO`) ;
3. inventaire avant : `bin/acceptance_mca.sh check-clean` (traces nommées) ;
4. `CONFIRM_RECETTE=1 bin/reset_mca.sh acceptance`, deux fois de suite, chacune suivie de `check-clean` → `Verdict : GO` ;
5. `bin/acceptance_mca.sh project add demo-break`, une PR de recette sur `demo-break` pour que le contrôleur garde une copie de son code (geste exact précisé au prompt du lot 3), puis `CONFIRM_REMOVE_PROJECT=demo-break bin/mca-init-day0-kiac_mca.sh --remove-project demo-break` → `GO`, code 0 ; copies du code de `demo-break` absentes du volume d'état du contrôleur ;
6. inventaire après le retrait : `check-clean` → `NO-GO`, code 1, sur l'historique d'`apps-gitops` seulement (les commits et les pipelines de l'ajout et du retrait), et aucun chemin `demo-break` dans le contenu d'`apps-gitops` ; puis une troisième remise à zéro, qui recrée `apps-gitops` à neuf, suivie de `check-clean` → `GO` ; plateforme rendue en Pause ; `config/projects.yaml` sans bloc `# --- recette:…`. *Corrigé le 12/11/2026 après l'arrêt en A8 (fil) : ce point attendait d'abord `GO` juste après le retrait, à tort. Ajouter puis retirer un projet écrit des commits dans `apps-gitops`, dépôt partagé, et la règle R15 n'efface l'historique qu'à la remise à zéro de la recette* ;
7. le dossier `mca` reste sur la branche jusqu'à la fusion (lot 4), pour que la plateforme tourne avec le code qu'elle a prouvé. Si l'utilisateur refuse la fusion, un cycle court la ramène au code de `main`.

Le prompt détaillé s'écrit après le lot 2. Durée estimée : une à deux heures de machine ; aucun geste attendu de l'utilisateur (jeton Woodpecker et noms du Mac déjà en place), sauf si le jeton est refusé.

## 6. Lot 4 : validation et fusion

Contrôle complet sur la tête de la branche, seul sur le Mac (`AGENTS.md` §3) ; cases restantes cochées ; fusion dans `main` **sur l'accord explicite de l'utilisateur**, pour cette fusion précise ; dossier `mca` ramené sur `main` ; issue dans `past/` par un commit de déplacement seul ; branche supprimée sur son accord.

## 7. Ce qui n'est pas fait

- Aucune réécriture du code du 08/11 : seuls le doublon d'MCA-352 est annulé et `main` fusionnée.
- `--remove-project` ne modifie pas le contrat publié par le dépôt d'infra : le manuel dit de retirer aussi le projet par une PR de ce dépôt (même chose que pour l'ajout sous gouvernance). Aucun perfectionnement dans ce ticket (règle n° 4).
- Aucune poussée vers `forgejostudio` dans ce plan : la forge du Mac Studio recevra la branche quand elle répondra, sur demande.
