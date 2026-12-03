Ce document dit ce qui sera modifié pour MCA-372, dans quels fichiers et avec quels tests ; le découpage en lots et les prompts sont dans `supervision.md`.

# Plan d'MCA-372

## 1. Ce qui est décidé

Accord de l'utilisateur du 11/11/2026, cité au fil : les solutions 1, 2, 3 et 5 de la recherche (fil d'MCA-350, entrée du 11/11/2026 à 14 h 29). La solution 4 (`--verify` ne démarre plus rien) et la solution 6 (remettre l'ancienne date à la main) ne sont pas retenues.

Le travail se fait sur une branche à part, `mca-372-demarrage-inacheve`, **sans aucune fusion vers `main`**. Cette branche part de `main` et reçoit d'abord la branche `mca-350-reseau-local` (commit `a367a4d`), qui contient déjà `mca-370-plateforme-par-clone` et `mca-371-omlx-indisponible` : le défaut a été vu sur ce code, et c'est celui qui tourne sur `mca-cluster`.

## 2. La branche de travail (lot 1)

1. Créer `mca-372-demarrage-inacheve` à partir de `main`.
2. Y fusionner `origin/mca-350-reseau-local`. Fusion simulée le 11/11/2026 avec `git merge-tree` : un seul conflit, dans le `comments.md` d'MCA-370, parce que `main` porte deux entrées de plus que la branche. Résolution : garder la version de `main` (`git checkout --ours`), qui contient celle de la branche au caractère près.
3. Pousser la branche. Rien n'est poussé sur `main`.

Conséquence à connaître : `mca-372-demarrage-inacheve` contient tout le code d'MCA-350, d'MCA-370 et d'MCA-371. La fusionner un jour dans `main` y apporterait aussi ces trois branches ; l'ordre des fusions reste à la décision de l'utilisateur.

## 3. Les modifications (lot 2)

Les fonctions sont citées par leur nom : les numéros de ligne changent d'une branche à l'autre.

### 3.1 `bin/mca-init-day0-kiac_mca.sh`

- **Nouvelle fonction `demarrage_inacheve`**, juste après `fichier_mac` : rend 0 quand la clé `demarrage_inacheve` du fichier d'état du Mac vaut `true`. Lecture seule.
- **Nouvelle fonction `rien_d_arrete`**, juste avant `deja_demarree` : rend 0 quand l'API répond (`api_repond`), que le fichier du Mac ne dit pas `arretee`, que la ConfigMap d'état ne porte ni `replicas`, ni `selfheal`, ni `arretee_par`, et que tous les nœuds sont `Ready`. Ce sont quatre des cinq conditions actuelles de `deja_demarree`, dans le même ordre.
- **`deja_demarree`** devient : `rien_d_arrete`, et pas de démarrage inachevé. Son résultat ne change dans aucun cas.
- **`peer_run`** : `MCA_ETAT_FICHIER` est ajouté à la ligne `unset` qui précède le chargement du `fast.env` de l'autre plateforme.
- **Mode `hosts` (`--update-hosts`)** : juste avant le `exit 0` qui termine le bloc, si `MCA_DEMARRAGE_EN_COURS` ne vaut pas `1` et si `demarrage_inacheve` rend 0, afficher exactement : `  ⚠ démarrage inachevé : lancez bin/platform_mca.sh start pour le finir (quelques secondes si tout tourne déjà).` Le code de sortie reste 0. Pendant un démarrage (`MCA_DEMARRAGE_EN_COURS=1`, posé par `commande_demarrer`), rien n'est affiché : le démarrage est justement en train de finir.

### 3.2 `bin/platform_mca.sh`

- **`etat_releve`** : le JSON gagne la clé `demarrage_inacheve` (booléen), lue dans le fichier du Mac ; `false` dans le cas `aucun-cluster`.
- **`commande_etat`**, sortie texte : après la ligne d'état, si `demarrage_inacheve` vaut `true` et que l'état n'est pas `aucun-cluster`, afficher exactement : `  ⚠ démarrage inachevé : bin/platform_mca.sh start pour le finir`. `status` reste une lecture seule.
- **`commande_demarrer`** :
  1. juste avant d'écrire la marque : relever `REEL` (1 si `rien_d_arrete` rend faux, sinon 0) et, dans la ConfigMap d'état, l'état, la date et le geste d'avant (`etat`, `depuis`, `geste`) ;
  2. la marque écrite devient `{demarrage_inacheve: true, demarrage_reel: true}` quand `REEL` vaut 1, et reste `{demarrage_inacheve: true}` sinon : ainsi un démarrage réel interrompu reste connu comme réel à la reprise ;
  3. à la fin, après les écritures actuelles (inchangées) : si `REEL` vaut 0, si le fichier du Mac lu en tête ne portait pas `demarrage_reel: true`, si l'état d'arrivée est l'état d'avant et si la date d'avant est un nombre, remettre dans la ConfigMap et dans le fichier du Mac la date et le geste d'avant, et afficher exactement : `  (rien n'était arrêté : la date et le geste de l'état sont gardés)` ;
  4. l'effacement final de la marque efface aussi `demarrage_reel`.

Ce qui ne change pas : l'ordre des étapes du démarrage, le contrôle go / no-go, les messages existants, l'arrêt sur le mot de passe du Mac, la durée mesurée.

### 3.3 Tests hors cluster

Chaque test nouveau est prouvé en échec sans le code, dans un clone jetable (`.claude/rules/checks-and-tests.md`, piège MCA-179).

Dans `code/tests/test_plateforme.sh`, un bloc `# --- démarrage inachevé (MCA-372) ---` :

- T1 : après un `start` arrêté sur le mot de passe du Mac, `status` contient « démarrage inachevé » et `status --json` rend `demarrage_inacheve` à `true` ; après le `start` qui finit, la ligne a disparu et la clé vaut `false`.
- T2 : plateforme en marche, ConfigMap `etat=pause`, `depuis=1000`, `geste=Pause`, fichier du Mac avec la seule marque `demarrage_inacheve` : `start` rend 0, rejoue la reprise, et laisse `depuis=1000` et `geste=Pause` dans la ConfigMap et dans le fichier ; la sortie contient « rien n'était arrêté » ; la marque a disparu.
- T3 : machines éteintes, `/etc/hosts` en retard, sans terminal : `start` échoue et le fichier porte `demarrage_reel: true` ; `/etc/hosts` remis, `start` rend 0, le geste est « Démarrer », la date est celle du jour, et ni `demarrage_inacheve` ni `demarrage_reel` ne restent.

Dans `code/tests/test_mac_hosts.sh` :

- T4 : `--update-hosts` avec la marque dans le fichier du Mac affiche la ligne « démarrage inachevé : lancez bin/platform_mca.sh start » ; sans la marque, non ; avec la marque et `MCA_DEMARRAGE_EN_COURS=1`, non.

Dans `code/tests/test_governance.sh` :

- T5 : `peer_run` lancé avec `MCA_ETAT_FICHIER` exporté vers un fichier témoin : le faux Day-0 de l'autre plateforme, dont le `fast.env` ne définit pas cette variable, ne la reçoit pas.

### 3.4 Documents

- `docs/manuals/commands/all-commands.md` (lu par le code) : la ligne de `status` dit le signalement d'un démarrage inachevé et la clé `demarrage_inacheve` ; la ligne de `start` dit qu'un démarrage rejoué alors que rien n'était arrêté garde la date et le geste ; la ligne de `--update-hosts` dit le renvoi vers `start`.
- Tout autre document trouvé faux par la skill `doc-check` est corrigé dans le même commit.

## 4. Ce qui n'est pas fait

- Aucune action sur un cluster : tout se prouve hors cluster. La preuve réelle sur `mca-cluster` demanderait de mettre le dossier `mca` sur cette branche et d'arrêter la plateforme : elle n'est pas dans ce plan.
- Aucune fusion vers `main`, aucune suppression de branche.
- `--verify` garde son démarrage automatique ; l'ancienne date de la Pause n'est pas remise.
- La règle sur `MCA_ETAT_FICHIER` est déjà écrite sur `main` (`.claude/rules/checks-and-tests.md`) : le lot 2 n'y touche pas.
