# Recherche d'MCA-361 : ce que le code et le banc disent vraiment

Ce document établit les faits sur lesquels reposent `design.md`, `plan.md` et `supervision.md` : chaque affirmation de la reprise du 04/11/2026 y est confrontée au code de l'arbre fusionné ou à une mesure. Rien ici n'est une décision.

## 1. Cadre de la vérification

- Machine : `MacStudio2` (`hostname -s`), dossier `/Users/fire/code/projects/arm/gitops-test-fast-1`, 32 cœurs, 486 Gio libres le 04/11/2026.
- Arbre lu : la fusion de `origin/354-bis-lot7` dans `mca-361-protections-banc`, préparée dans un clone jetable. Les numéros de ligne ci-dessous sont ceux de cet arbre. La fusion ne change ni le Day-0, ni `bin/acceptance_mca.sh`, ni `code/mca/tools/platform_folder.sh`, ni `code/mca/tools/lancer_controles.py`.
- Sources extérieures lues : `server/model/repo.go` et `server/api/repo.go` de Woodpecker au tag `v3.17.0`.
- Aucune plateforme démarrée, aucun cache touché, aucun secret lu. Le moteur `container` a été démarré pour le contrôle complet (§10), puis arrêté.

## 2. Branches, vérifiées

| Comparaison | Résultat | Reprise |
|---|---|---|
| `origin/main` contre `origin/354-bis-lot7` | 0 / 153, `main` est ancêtre | conforme |
| `origin/mca-354-recette-et-doc-gitops` contre `origin/354-bis-lot7` | 1 / 40 | conforme |
| Base commune d'mca-361 et de 354-bis-lot7 | `80d8acc` | conforme |
| Têtes | `main` 8aa88d7, MCA-354 c9ff10e, 354-bis-lot7 40c0229 | conforme |

La fusion touche 15 fichiers hors suivi, dont `bin/check_all.sh` et `code/mca/workers/` : `AGENTS.md` §3 s'applique. Un seul conflit, sur le fil d'MCA-354, comme annoncé : 72 entrées communes, 1 entrée d'un côté, 3 de l'autre, 76 entrées au total, toutes identiques à l'octet près à leur origine, classées par date.

## 3. Écarts entre la reprise et le réel

| Affirmation | Constat | Verdict |
|---|---|---|
| Trois images périmées : controller, ci-tools, repair-node | Sur ce dossier, seule `repair-node` l'est après la fusion (§4) | **faux ici** : le constat vient du cache d'une autre machine |
| `--verify` : boucle autour de la ligne 3981 du Day-0 | La boucle des projets est aux lignes 3997 à 4002 ; 3981 est le début du cas `verify)` | numéro à corriger |
| `bin/acceptance_mca.sh`, lignes 688 à 692 | Conforme | vrai |
| `platform_folder.sh`, lignes 111, 123, 178 | Conforme | vrai |
| `test_platform_owner.sh`, lignes 110 à 114 | Conforme (110 à 115) | vrai |
| La cause de l'orphelin est `demo_app_a_neuf` | Vrai, mais il existe deux autres chemins (§8.1) | incomplet |
| `MoveRepo` rattache par le nom, 204, sans suppression | Source `v3.17.0` : `@Router /repos/{repo_id}/move [post]`, `@Success 204` ; le corps relit le dépôt sur la forge, met à jour l'enregistrement et réactive le webhook | vrai |
| `test_gitops_prepare.sh` prend 22 min 22 s | Mesuré ici : 1 267,85 s, soit 21 min 08 s (§7) | vrai à 5 % près, autre machine |
| Le lanceur diffère l'affichage jusqu'à la fin | `jouer_en_parallele` (l. 341) ne fait qu'attendre ; `afficher_groupe` n'est appelé qu'après (l. 589) | vrai, et il y a pire (§6) |
| Journaux dans le `/tmp` de l'autre agent | `/tmp/mca354-bis*` n'existe pas sur cette machine | non rejouable : le contrôle a été refait ici (§10) |
| Seul échec du contrôle complet : le cache | Sur ce banc, un second prérequis manquait : le moteur `container`, arrêté (§10) | **incomplet** |

## 4. Le cache d'images

Empreintes calculées par la formule de `hash_files` du script 1, sur les objets Git de chaque révision :

| Image | MCA-310 (`ce983b2`) et MCA-354 (`c9ff10e`) | Arbre fusionné (`40c0229`) | `main` (`8aa88d7`) | Cache de ce dossier |
|---|---|---|---|---|
| controller | `09976d22dc11c6fa` | `09976d22dc11c6fa` | `2daac93511f8a802` | `09976d22dc11c6fa` |
| ci-tools | `5ff87e700bb5d6ea` | `5ff87e700bb5d6ea` | `7c59786b601524a9` | `5ff87e700bb5d6ea` |
| repair-node | `5cb816044d6215a7` | **`bc8607e4cf8b3132`** | `bc8607e4cf8b3132` | `5cb816044d6215a7` |
| sonar-scanner | `25f13d58a76ab953` | `25f13d58a76ab953` | `25f13d58a76ab953` | `25f13d58a76ab953` |
| ui-runner (non construite) | `4cf59c9a901a4a00` | `8c72f44c666d9ac4` | `8c72f44c666d9ac4` | absente, aucun bloc `ui` |

- Avant la fusion, `bash code/tests/test_download_script_helpers.sh` rend EXIT=0 dans ce dossier (1,3 s).
- La fusion ne change les sources que de `repair-node` et `ui-runner`, par `code/mca/workers/mca_worker_common.py` et `code/mca/workers/run_repair.py` (MCA-273). Il n'y a donc qu'une image à reconstruire ici. `controller` et `ci-tools` ont l'empreinte de `main` sur l'autre machine, d'où son constat de trois images.
- Le changement de `repair-node` est interne au worker : collecte du correctif depuis le commit initial, sans changement de contrat avec le contrôleur (`status`, `reason`, `diff`).
- `test_download_script_helpers.sh` (l. 39 à 51) échoue dès qu'un cache existe sans archive à jour, et rend « non vérifiable » sans dossier de cache (décision 59.1 d'MCA-313). Un clone neuf passe donc ce contrôle sans rien prouver sur le cache.
- Le script 1 sans option reconstruit ce qui a changé et saute le reste (`[Skip]`, l. 527 et 604). `--only` n'accepte que `controller` : il faut le passage complet.
- Il exige le réseau, `helm`, `npm`, `crane` présent dans le `PATH`, et démarre le moteur si besoin (l. 353). Il ne touche à aucun cluster.
- Il exige aussi **Rosetta 2** dès qu'une image se construit : le builder de `container build` refuse de démarrer sans elle (`Rosetta is not installed`, relevé le 04/11/2026 à la première tentative de P01). Cette exigence avait échappé à la recherche, faute d'essai réel du script sur ce Mac ; ses images à jour venaient d'un cache copié.
- **Effet de bord** : il retire les archives `docker.io_local_*.tar` absentes du manifeste (l. 706 à 709), donc `docker.io_local_mca-repair-node_src-5cb816044d6215a7.tar`. Le magasin `apple/container`, lui, n'est pas purgé.

## 5. Ce que cela implique pour les plateformes déjà déployées

Les plateformes sont arrêtées et n'ont pas été démarrées : la référence réellement déployée n'a pas été relue. Elle se déduit de trois faits concordants : le fil d'MCA-310 note `src-5cb816044d6215a7`, le code déployé est celui d'MCA-310 (`ce983b2`), dont l'empreinte est la même.

1. **Reconstruire le cache ne change rien sur les plateformes.** Le script 1 ne parle à aucun cluster.
2. **Le dépôt d'infra continue de nommer l'ancienne image.** La référence vit dans `mca/governance/values-published.yaml` du dépôt d'infra (`infra_repo_values`, Day-0 l. 1585), écrite à la création. `infra_repo_create` (l. 1899) n'y écrit plus rien ensuite (R12). Le contrôleur reçoit `MCA_IMAGE_REPAIR_NODE` de ce dépôt.
3. **fast-1 et fast-2 continuent de fonctionner.** L'image `src-5cb816044d6215a7` reste sur leurs nœuds : `load_images_into_cluster` ajoute, il ne retire rien. Le correctif d'MCA-273 n'y sera simplement pas en service.
4. **`--reinstall-infra-repo` n'est pas nécessaire**, ni pour MCA-361, ni pour L07.1, ni pour L08. Il ne sert que si l'on veut mettre l'image neuve en service par l'outil de développement, ce qui efface l'historique et demande un accord distinct (C3 d'MCA-354).
5. **Un cache frais est obligatoire pour tout Day-0.** `validate_cache` (l. 632) arrête le Day-0 sur une image périmée, donc L08 sans cache frais échouerait. Avec un cache frais, `load_images_into_cluster` voit un manifeste changé et réinjecte toutes les images : L08 en sera plus long.
6. **Le clone fast-2 doit changer avec son cache.** Son cache et ses sources doivent avancer ensemble, sinon `validate_cache` y refuse le Day-0. Tant que fast-2 reste sur 6c82d9c, un cache neuf y serait périmé à l'envers. La copie vient donc après la fusion finale.
7. **Limite pour L09 d'MCA-354, à connaître.** Un peer géré neuf reçoit le cache frais, sans `src-5cb816044d6215a7`. Tant qu'il suit le dépôt d'infra de fast-1, ce dépôt lui nomme une image de réparation absente de ses nœuds : une réparation lancée sur le peer resterait en `ImagePullBackOff`. La recette GitOps ne lance pas de réparation sur le peer ; rien ne bloque, mais L09 doit le savoir.

## 6. Le lanceur des contrôles

`code/mca/tools/lancer_controles.py` :

- `jouer_en_parallele` (l. 341) capture chaque sortie dans `Tache.sortie` et n'écrit qu'un compteur, sur `stderr`, et seulement si c'est un terminal. Le journal ne reçoit rien avant la fin.
- `ordre = sorted(taches, key=lambda t: (-t.attendue, -t.rang))` (l. 343) lance les contrôles **du plus long au plus court**. Avec `MCA_CHECK_PROCESSUS=4`, le contrôle de 2 s du cache part donc parmi les derniers : afficher l'échec à sa fin ne suffit pas, il faut aussi le lancer tôt.
- Carte des tests de ce dossier (03/11/2026) : 55 contrôles, dont 27 de moins de 10 s, pour 66 s en tout.
- Personne d'autre ne lit la forme de ces lignes : `code/mca/console/deroule.py` ne cherche que `ÉCHECS` (Day-0), et la commande d'`AGENTS.md` §3 cherche `ÉCHEC`.

## 7. La durée de `code/tests/test_gitops_prepare.sh`

Mesure horodatée de chaque scénario sur l'arbre fusionné, en parallèle du contrôle complet : `prepare-scenarios-baseline.txt`, dans ce dossier d'issue (109 lignes de scénarios et de fautes, 1 267,85 s).

| Bloc | Durée |
|---|---|
| L05.1, réservation | 4,5 s |
| L05.2, clone et cache | 67,7 s |
| L05.3, services | 409,9 s |
| L06, finalisation et préparation publique | 785,8 s |

Profil d'un appel réel du Day-0 simulé (copie jetable, journal ajouté aux faux outils) : 8,95 s pour 158 appels de faux outils, soit 91 `kubectl`, 49 `container`, 9 `kiac`, 7 `curl`, 2 `python3`. Aucune attente cachée : le plus grand trou est de 1,74 s. Chaque faux outil lance Python (21 ms à vide, environ 50 ms avec le Day-0 autour). `python3 -S` ou `-I` ne gagnent rien (20,7 ms). **Le temps n'est donc ni une attente ni un gaspillage retirable : c'est le nombre d'appels réels, séquentiels.** Le seul levier qui ne retire aucune assertion est de faire tourner des blocs indépendants en même temps.

**Essai du découpage**, sur une copie jetable dans `/tmp`, sans toucher au dépôt : neuf parties lancées ensemble, 238,68 s au lieu de 1 267,85 s, soit 5,3 fois plus vite ; neuf parties vertes ; 109 lignes de scénarios et de fautes, identiques à la référence ; `diff` du corps : seule la ligne de lancement du second programme change.

Les blocs sont indépendants aux frontières où le suivant crée sa fixture (`fixture()`, `services_fixture()`, `final_fixture()`). Deux dépendances à respecter : les scénarios du premier bloc L05.3 partagent `f`, `d`, `peer` jusqu'à « branche Mac » (l. 829 à 862) ; la ligne 1036 réécrit `harness` pour tout ce qui la suit, donc « préparation publique » reste derrière « preuve de finalisation ». Chaque partie a son `TemporaryDirectory` et `Server(('127.0.0.1',0),…)` prend un port libre : aucune collision.

## 8. Les six points d'MCA-361

### 8.1 Orphelin créé

Trois chemins suppriment un dépôt Forgejo :

| Chemin | Lignes | Comportement | Conséquence |
|---|---|---|---|
| `demo_app_a_neuf` | `bin/acceptance_mca.sh` 688 à 692 | Woodpecker retiré si le jeton charge et si la lecture rend 200, résultat du retrait non contrôlé, Forgejo supprimé dans tous les cas | cause notée dans l'issue |
| `projet_retirer` | `bin/acceptance_mca.sh` 588 à 596 | Forgejo supprimé **d'abord**, Woodpecker ensuite, échec en simple avertissement | orphelin possible ; un test exige ce passage sans jeton (`test_recette_helpers.sh`, l. 345 et 358) |
| `infra_repo_reinstall` | Day-0 1936 à 1944 | sans jeton, Forgejo supprimé sans retrait ; retrait refusé : arrêt | voulu et testé (`test_governance_verify.sh`, cas `sansjeton`, décision 95.3 d'MCA-310) |

Le retrait de `demo_app_a_neuf` utilise déjà `wp DELETE "/repos/$RID?remove=true"`, qui rend 200 (`c.JSON(http.StatusOK, repo)`). La lecture `/repos/lookup/…` d'un enregistrement retiré rend 404.

### 8.2 Orphelin non réparé

- `activate_woodpecker_repo` (Day-0 l. 3291) sort dès que `wp_repo_id` trouve un enregistrement actif. `wp_repo_id` s'appelle dans `$(…)`, donc `WP_BODY` ne survit pas : il faut relire.
- Le champ de comparaison existe : `ForgeRemoteID`, JSON `forge_remote_id`, de type chaîne (`type ForgeRemoteID string`). L'identifiant Forgejo est un nombre : la comparaison se fait en texte, après `jq -r`.
- Les doubles existants rendent `{"id":…,"active":true}` sans ce champ (`test_day0_generation.sh`, `test_governance_verify.sh`, `test_gitops_prepare.sh`) : l'absence du champ doit rester un cas « rien à faire ».
- `wp()` ne dépend pas d'un corps de réponse : un 204 donne `WP_CODE=204`.

### 8.3 `--verify`

Le cas `verify)` (l. 3981) contrôle la protection de `main` de chaque projet (l. 3997 à 4002) et rien sur les webhooks. `verify_webhook` (l. 3309) passe par `fj_expect` et `die` : inutilisable ici, `--verify` doit tout relever. `--verify` ne peut lire Woodpecker qu'avec un jeton : sans lui, le rattachement n'est pas vérifiable.

### 8.4 Impasse de démarrage

- `platform_owner_check start` : API muette et reçu absent, refus (l. 111). `platform_owner_adopt` : API muette, refus (l. 178). Sans reçu ni API, aucun geste ne sort de là.
- `commande_demarrer` (`bin/platform_mca.sh`, l. 433) contrôle en mode `start`, reprend les VM, puis contrôle en mode `mutate` (l. 459). `bin/resume-and-update-kiac-ips.sh` fait de même (l. 14 et 50). La trace est donc relue dès que l'API revient : une trace étrangère arrête tout.
- `--adopt-platform` est traité au tout début du Day-0 (l. 44), avant `validate_inputs`.
- Un `start` peut rendre 1 (NO-GO) avec une API joignable : le 04/11, fast-2 a rendu NO-GO à cause de l'adresse du master. L'adoption doit juger l'API, pas ce code.
- Contrat C1 d'MCA-354 : « comportement historique conservé » et « Sans reçu suffisant : refus motivé, pas de démarrage aveugle » : la solution retenue le change, sans démarrage aveugle.

### 8.5 Contrôle de banc

- Rien n'existe. `--governance-check` n'est pas une lecture : il annote les applications d'Argo CD (`governance_refresh`, l. 1960). `--governance-status --json` est bien en lecture seule et rend `verdict`, `maitre`, `source`.
- `validate_inputs` démarre le moteur s'il est arrêté : un contrôle en lecture seule ne doit pas l'appeler.
- `governance_scenario.sh` donne le modèle d'un outil de développement : `code/mca/tools/`, ligne dans le §7 d'`all-commands.md`, hors index, donc sans entrée au catalogue `code/mca/console/commandes.toml`.

### 8.6 Preuves d'un autre banc

`AGENTS.md` fait 14 966 octets pour une limite de 15 000 (`check_project_rules.py`, l. 59) : la règle ne peut pas y entrer. `PROJECT_RULES.md` §4.4 et la skill `issue-workflow` ont la place.

## 9. L07.1

- Son contrôle exige `git diff --stat 6c82d9c HEAD -- bin code config docs` vide : après la fusion, il l'arrête à la première commande.
- Son objet reste valable : un contrôle complet vert sur le code de L07, puis un rejeu indépendant. Ce code est intégralement dans l'arbre fusionné.
- `mca-361-protections-banc` descend de `c9ff10e`, tête d'MCA-354 : si rien n'arrive sur MCA-354 d'ici là, la fusion finale est une avance rapide, et l'arbre fusionné est exactement l'arbre validé.

## 10. Le contrôle complet de l'arbre fusionné

Rejoué ici, dans un clone jetable, sur l'arbre fusionné, plafond de quatre processus (fil, entrée de la fusion) :

| Essai | Résultat |
|---|---|
| Moteur arrêté | `EXIT=1` en 23 min : seule erreur, `test_gitops_yaml`, « MCA-288 : moteur indisponible » |
| Moteur démarré, même arbre | `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`, 1 373 tests Python, 301 tests d'écran, 20 min 28 s |
| `test_download_script_helpers.sh` dans ce dossier, vrai cache | `EXIT=1`, une ligne `KO` : `repair-node` |
| Commande de `plan.md` §0.2 dans ce dossier, à `8701b6a`, vrai cache et vrai `.local/` | `EXIT=1` en 23 min 12 s : **seul échec**, `test_download_script_helpers.sh`, sur `repair-node` ; 1 373 tests Python et 301 tests d'écran OK ; `test_gitops_prepare.sh` 1 160 s |

**Depuis la fusion, le contrôle complet a deux prérequis d'environnement** : le moteur `container` démarré, et une seule image `docker.io/local/mca-controller:*` dans le magasin (ici `src-09976d22dc11c6fa`). Sans le moteur, `test_gitops_yaml` échoue exprès (MCA-288, `docs/testing/strategy.md`). Rien ne démarre ce moteur tout seul : un exécuteur qui trouve le banc tel qu'il est aujourd'hui aura un contrôle rouge sans rapport avec son travail, d'où la ligne `container system status` de `plan.md` §0.2.

Le moteur démarré, `container ls` est vide et `kiac get clusters` donne `0/2 stopped` pour les deux plateformes : il ne rallume rien.

## 11. Ce qui n'a pas été vérifié

- La référence d'image réellement déployée (plateformes arrêtées).
- Le cache de `gitops-test-fast-2` : dossier non ouvert pour cette tâche.
- Le contrôle complet de l'autre agent : son journal n'est pas sur cette machine.
- Le comportement réel du contrôleur avec la nouvelle image de réparation.
