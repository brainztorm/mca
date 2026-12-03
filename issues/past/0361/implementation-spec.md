# Spécification d’implémentation essayée d’MCA-361

Ce document fournit les patchs exacts, les preuves et les précautions pour exécuter P02 à P08 et P11 sans inventer ni code ni texte de document ; il ne donne aucun accord de lancement.

## Cadre et restitution

Essais sur **MacStudio2**, départ `776c3571d291f353bf11191a33275dd772576f5a`. Aucun lot d’exécution n’existait alors. Clone documentaire `/tmp/mca361-sup2.px56hK/source` ; chaîne dans `/tmp/mca361-sup2.px56hK/trial`, branche **locale jamais poussée** `mca-361-sup2-trial`. Les SHA ci-dessous sont des jalons d’essai locaux, pas des commits à chercher sur origin. Après disparition de `/tmp`, la reconstruction durable part de `776c357` puis applique les patchs dans l’ordre P02, P04, P05, P06, P07, P08 ; les commits documentaires plus récents ne changent pas cette base de code.

Le texte exact du code et des tests est **uniquement dans les patchs** ci-dessous. Les documents et `bin/check_all.sh` sont dans les patchs `pNN-docs.patch`, séparés pour garder intacts les patchs de code et leurs empreintes. Ne pas reconstruire un test ni un document depuis un résumé.

| Lot | Base réellement utilisée | Patch | SHA-256 du patch |
|---|---|---|---|
| P02 | `776c3571d291f353bf11191a33275dd772576f5a` | `p02.patch` | `10b4e34540744f8a805137f2836642623a97c29fd1d27c255ea0d32587617d99` |
| P03 | `829de0d7840a24c7c0ae4b5aef933cca2aab310c` | `p03.patch` | `61951a351e8de607444c19810c760b34da0bbdcff65088e364773bb6988e7610` |
| P04 | `829de0d7840a24c7c0ae4b5aef933cca2aab310c` | `p04.patch` | `040159beaf563461756af7f4c36799bac3dc147b4c8362036fd9eba078e3a2c7` |
| P05 | `bd7b6ea22313d1854bceff22925c9d82aae0a3fe` | `p05.patch` | `bb205c5e05206108e2497c4d17bc87e8de1dc6f7d4e669f71b98e27272d6e286` |
| P06 | `e52908f3cef24cce49350bd1e9b5ede0169bcf21` | `p06.patch` | `fdb36b58854d374aa69656d6c7358ca5fc03a40580a800d3d047f8476dbbb4ce` |
| P07 | `88f8741eafe12c2be7e7c1f1e09d4dc2260f9884` | `p07.patch` | `55c2b5746afadc45db613777a93461e6dba230ffe7d549828c6e58f7dbeb61a8` |
| P08 | `0bc1d70` | `p08.patch` | `0b7190b04974e673e4a3c28f6611a06ba72f6eb61f14398b97d2d3fe07dfbe65` |

Patchs de documents, écrits sur la chaîne d'essai dans l'ordre des lots, chacun à appliquer après les précédents :

| Patch | SHA-256 |
|---|---|
| `p02-docs.patch` | `07a396e7369851e227c6299126c46798ad288ecde29a42c2911e9689409aff92` |
| `p03-docs.patch` | `2a925e570e4c991a18ea45b5eaa3eb34359a60c59c141c9106e432891b44dc5f` |
| `p04-docs.patch` | `035bf6a3e74b5f4106fd877283393f2163886a2a6a693c8203d49e0b8b8eef16` |
| `p05-docs.patch` | `c6197307d2124993f604815420fc2b1c893acf6f171e8f78f7ed3d565ef2a1cc` |
| `p06-docs.patch` | `6ef7b0e59f849428b1f72f7404d37a8304070a2d72b7abfc48c376e696ada6d4` |
| `p07-docs.patch` | `130aea6faefe12bf7b518707b840afe42303fe22710902b57373357f30c8c9b0` |
| `p08-docs.patch` | `d9d58a55befabaae6fc7cc8d2654347261a513532889ba3cc349a3e7fedacd77` |
| `p11-docs.patch` | `cce85a24052fcf7e5ff712593bb2e544398aa3a97a79d574d3cd8726a3cdf741` |

## Mode d’emploi commun

Uniquement après l’accord du lot et ses prérequis : depuis la racine du clone d’exécution, la commande de la fiche applique ensemble le patch de code et le patch de documents, avec leurs noms littéraux. Un refus du check arrête le lot, sans adaptation. Après application, `git apply --reverse --check` sur le patch de code vérifie la conformité avant les lots suivants. Les preuves à jouer sont celles de la fiche, et les lignes de mutation sont à la fin de ce document.

Pour chaque commande d’essai : rediriger vers un journal propre, relever immédiatement `R=$?`, puis afficher `EXIT=$R`. La sortie du grep ne remplace jamais ce code. Exemple pour P04 :

```bash
L=$(mktemp /tmp/mca361-p04.XXXXXX)
bash code/tests/test_recette_helpers.sh > "$L" 2>&1
R=$?
echo "EXIT=$R LOG=$L"
grep -E 'MCA-361 P04|KO|RÉUSSISSENT' "$L"
```

Avant/après : reconstruire la base du lot dans un clone jetable par les patchs précédents, puis appliquer **seulement le chemin de test** du patch courant avec `git apply --include=code/tests/test_….sh <patch>`. Pour P02, c’est `code/tests/test_lancer_controles.py`. Mettre en tête du PATH les outils interdits de plan.md §0.4. Jamais de substitution du code dans le clone d’exécution. Pour les mutations, appliquer aussi le code du lot, remplacer la garde indiquée au tableau ci-dessous dans cette copie, puis rejouer le même test. Chaque remplacement doit trouver exactement son texte ; un remplacement nul ne prouve rien.

P05 et P06 : les suites anciennes poursuivent vers un `helm template` volontairement bloqué par les faux outils du §0.4 (EXIT=99). Cela ne vaut pas preuve globale. Le rejeu ciblé conserve toutes les assertions précédant `# ensure_repo_labels :` et se termine par `exit "$FAIL"` : les six/huit nouveaux cas sont effectivement KO et le code est 1. Les suites complètes sur le nouveau code ont été jouées sans ce barrage et passent.

P07 : pour les mutations du nom, les anciens cas du début de suite s’arrêteraient avant les nouveaux. Dans une copie de test, conserver le préambule jusqu’à `# Sans trace,`, initialiser un dépôt vide dans `$T/project`, appeler `platform_owner_reserve`, copier son reçu dans `$T/creation-trace`, puis conserver le bloc délimité par `# MCA-361 P07 BEGIN` et `# MCA-361 P07 END`. Les dix assertions tournent sans modification. Ce montage ne sert qu’aux mutations ; la suite entière passe sur le code livré.

Syntaxe : `bash -n` lancé séparément sur **chaque** fichier shell modifié ; plusieurs arguments ne contrôlent pas plusieurs fichiers. ShellCheck : `shellcheck --rcfile=.shellcheckrc` sur les scripts et tests modifiés, EXIT=0 et sortie vide. Les annotations ajoutées expliquent des callbacks du code sourcé ; aucune règle n’est neutralisée globalement. Aucun paquet installé.

## P02

Base : `776c3571d291f353bf11191a33275dd772576f5a`. Fichiers : `code/mca/tools/lancer_controles.py`, `code/tests/test_lancer_controles.py`. Texte exact : `p02.patch`.

Le code proposé fonctionne. Le constructeur de Tache demande cinq arguments obligatoires, dont cle_duree. Le test utilise le verrou par fichier demandé, aucun délai de synchronisation ajouté côté test. Suite complète `PYTHONPATH=code/tests python3 -m unittest test_lancer_controles` → 47 tests, OK (11,611 s). Le drapeau d’arrêt est restauré par addCleanup. La docstring du lanceur annonce aussi le nouvel affichage.

Commande : `PYTHONPATH=code/tests python3 -m unittest -v test_lancer_controles.EchecImmediatTests` → **EXIT=0**. Sortie réelle des nouveaux cas :

```text
test_l_annonce_se_limite_aux_dernieres_lignes (test_lancer_controles.EchecImmediatTests.test_l_annonce_se_limite_aux_dernieres_lignes) ... ok
test_les_controles_courts_partent_en_premier (test_lancer_controles.EchecImmediatTests.test_les_controles_courts_partent_en_premier) ... ok
test_un_arret_demande_n_annonce_aucun_echec (test_lancer_controles.EchecImmediatTests.test_un_arret_demande_n_annonce_aucun_echec) ... ok
test_un_echec_est_annonce_pendant_qu_un_autre_controle_tourne (test_lancer_controles.EchecImmediatTests.test_un_echec_est_annonce_pendant_qu_un_autre_controle_tourne) ... ok
Ran 4 tests in 0.168s
OK
```

Sur le code avant lot :

```text
test_l_annonce_se_limite_aux_dernieres_lignes (test_lancer_controles.EchecImmediatTests.test_l_annonce_se_limite_aux_dernieres_lignes) ... ERROR
test_les_controles_courts_partent_en_premier (test_lancer_controles.EchecImmediatTests.test_les_controles_courts_partent_en_premier) ... ERROR
test_un_arret_demande_n_annonce_aucun_echec (test_lancer_controles.EchecImmediatTests.test_un_arret_demande_n_annonce_aucun_echec) ... ERROR
test_un_echec_est_annonce_pendant_qu_un_autre_controle_tourne (test_lancer_controles.EchecImmediatTests.test_un_echec_est_annonce_pendant_qu_un_autre_controle_tourne) ... FAIL
```

EXIT=1 en 35,06 s : trois fonctions absentes (ERROR), test du fichier libere en FAIL après le délai de sécurité du faux contrôle lent.

## P03

Base : `829de0d7840a24c7c0ae4b5aef933cca2aab310c`. Fichiers : `code/tests/test_gitops_prepare.sh`, `code/tests/test_gitops_prepare_parts.py`. Texte exact : `p03.patch`, extrait sans changement de la chaîne d'essai (`git diff 829de0d c9c305d` sur ces deux fichiers), celle du C8 vert à `c9c305d`. Les preuves à jouer et leurs commandes sont dans la fiche P03 de `plan.md`.

Rejeu du 04/11/2026 sur la chaîne, patch appliqué : une seule ligne `<` au diff du corps, `python3 - <<'PY'` ; 173 occurrences d'`assert` ; module `Ran 4 tests`, `OK` ; module sur l'ancien script `FAILED (failures=3)`, `EXIT=1` ; mutation d'un `assert` `FAILED (failures=1)`, `EXIT=1` ; `--part inconnue` `EXIT=2` ; suite entière, machine chargée par un C8 en parallèle : `real 288.53`, neuf parties OK, 109 scénarios identiques, `FIN EXIT=0`.

## P04

Base : `829de0d7840a24c7c0ae4b5aef933cca2aab310c`. Fichiers : `bin/acceptance_mca.sh`, `code/tests/test_recette_helpers.sh`. Texte exact : `p04.patch`.

Le code proposé fonctionne. Le renommage de la vraie fonction par eval impose de garder l’annotation ShellCheck sur la doublure qui suit, et DAY0 doit être explicitement exportée. Le cas retrait-refuse initial était insuffisant : retirer sa garde HTTP laissait la garde de relecture refuser ensuite, donc le test restait vert. Le patch renforce ce cas : texte exact du refus HTTP 500 et un seul GET avant l’arrêt. La même mutation est maintenant rouge ; aucune assertion retirée. Un seul wp DELETE existant est déplacé dans le bloc contrôlé, aucun appel nouveau.

Commande : `bash code/tests/test_recette_helpers.sh` → **EXIT=0**. Sortie réelle des nouveaux cas :

```text
  ok  MCA-361 P04 sans-jeton
  ok  MCA-361 P04 lecture-500
  ok  MCA-361 P04 injoignable
  ok  MCA-361 P04 retrait-refuse
  ok  MCA-361 P04 retrait-sans-effet
  ok  MCA-361 P04 retire
  ok  MCA-361 P04 absent
LES TESTS DU KIT DE RECETTE RÉUSSISSENT
```

Sur le code avant lot :

```text
  KO  MCA-361 P04 sans-jeton
  KO  MCA-361 P04 lecture-500
  KO  MCA-361 P04 injoignable
  KO  MCA-361 P04 retrait-refuse
  KO  MCA-361 P04 retrait-sans-effet
  KO  MCA-361 P04 retire
  KO  MCA-361 P04 absent
```

EXIT=1 (rejeu ciblé pour P05/P06), tous les cas nouveaux KO.

## P05

Base : `bd7b6ea22313d1854bceff22925c9d82aae0a3fe`. Fichiers : `bin/mca-init-day0-kiac_mca.sh`, `code/tests/test_day0_generation.sh`. Texte exact : `p05.patch`.

Le code proposé fonctionne. Le lookup est appelé dans une substitution de commande : les changements d’état du double doivent passer par awr.apres, non par une variable du sous-shell. Le test efface cet état avant chaque cas et journalise aussi fj_expect. GITOPS_MANAGED est exportée pour rendre son emploi par le code sourcé explicite à ShellCheck. `bash code/tests/test_governance_verify.sh` → EXIT=0 : l’absence du champ reste compatible avec les doubles existants.

Commande : `bash code/tests/test_day0_generation.sh` → **EXIT=0**. Sortie réelle des nouveaux cas :

```text
  ok  MCA-361 P05 orphelin
  ok  MCA-361 P05 conforme
  ok  MCA-361 P05 nombre
  ok  MCA-361 P05 refus
  ok  MCA-361 P05 sans-effet
  ok  MCA-361 P05 managed
TOUS LES CONTRÔLES DE GÉNÉRATION RÉUSSISSENT
```

Sur le code avant lot :

```text
  KO  MCA-361 P05 orphelin
  KO  MCA-361 P05 conforme
  KO  MCA-361 P05 nombre
  KO  MCA-361 P05 refus
  KO  MCA-361 P05 sans-effet
  KO  MCA-361 P05 managed
```

EXIT=1 (rejeu ciblé pour P05/P06), tous les cas nouveaux KO.

## P06

Base : `e52908f3cef24cce49350bd1e9b5ede0169bcf21`. Fichiers : `bin/mca-init-day0-kiac_mca.sh`, `code/tests/test_day0_generation.sh`. Texte exact : `p06.patch`.

Le code proposé fonctionne. Il existe plusieurs occurrences de verify) dans le Day-0 : le patch vise le cas principal ancré par une ligne entière, après la boucle de protection des projets. Le test de branchement a détecté une mauvaise ancre dans mon premier montage jetable, corrigée avant la livraison. WP_CHAIN_OK est exportée pour ShellCheck. Le contrôle sans jeton exige pending et aucun appel wp.

Commande : `bash code/tests/test_day0_generation.sh` → **EXIT=0**. Sortie réelle des nouveaux cas :

```text
  ok  MCA-361 P06 conforme
  ok  MCA-361 P06 absent
  ok  MCA-361 P06 desactive
  ok  MCA-361 P06 orphelin
  ok  MCA-361 P06 inconnu
  ok  MCA-361 P06 inactif
  ok  MCA-361 P06 sans-jeton
  ok  MCA-361 P06 branchement
TOUS LES CONTRÔLES DE GÉNÉRATION RÉUSSISSENT
```

Sur le code avant lot :

```text
  KO  MCA-361 P06 conforme
  KO  MCA-361 P06 absent
  KO  MCA-361 P06 desactive
  KO  MCA-361 P06 orphelin
  KO  MCA-361 P06 inconnu
  KO  MCA-361 P06 inactif
  KO  MCA-361 P06 sans-jeton
  KO  MCA-361 P06 branchement
```

EXIT=1 (rejeu ciblé pour P05/P06), tous les cas nouveaux KO.

## P07

Base : `88f8741eafe12c2be7e7c1f1e09d4dc2260f9884`. Fichiers : `code/mca/tools/platform_folder.sh`, `bin/mca-init-day0-kiac_mca.sh`, `code/tests/test_platform_owner.sh`. Texte exact : `p07.patch`.

Le code proposé fonctionne sous bash 3.2. Chaque cas tourne dans un sous-shell avec errexit actif ; le parent recueille son code sans appeler la fonction dans un if/||, qui désactiverait errexit et pourrait rendre des assertions inopérantes. Les cas 1 et 2 passent déjà sur l’ancien code : preuve par mutation du nom exact. Le cas 10 combine le refus d’un autre nom et l’autorisation privée du nom concordant. Les outils de la fixture sont les seuls appelés.

Commande : `bash code/tests/test_platform_owner.sh` → **EXIT=0**. Sortie réelle des nouveaux cas :

```text
  ok  MCA-361 P07 1
  ok  MCA-361 P07 2
  ok  MCA-361 P07 3
  ok  MCA-361 P07 4
  ok  MCA-361 P07 5
  ok  MCA-361 P07 6
  ok  MCA-361 P07 7
  ok  MCA-361 P07 8
  ok  MCA-361 P07 9
  ok  MCA-361 P07 10
TOUS LES TESTS DE PROPRIÉTÉ RÉUSSISSENT
```

Sur le code avant lot :

```text
  ok  MCA-361 P07 1
  ok  MCA-361 P07 2
  KO  MCA-361 P07 3
  KO  MCA-361 P07 4
  KO  MCA-361 P07 5
  KO  MCA-361 P07 6
  KO  MCA-361 P07 7
  KO  MCA-361 P07 8
  KO  MCA-361 P07 9
  KO  MCA-361 P07 10
```

EXIT=1 : cas 1 et 2 déjà protégés sur la base ; cas 3 à 10 KO. Les mutations 1/2 et 10 sont détaillées ci-dessous.

## P08

Base : `0bc1d70`. Fichiers : `code/mca/tools/bench_check.sh`, `code/tests/test_bench_check.sh`. Texte exact : `p08.patch`.

Correction du script de la fiche : printf sans argument écrivait une ligne vide quand ST_FAILED et ST_PENDING étaient vides. Les cas running et json obtenaient alors chaine ko avec un détail vide, BANC : NO-GO (1 écarts). Le patch itère seulement sur les entrées présentes. La fixture utilise les vrais helpers, le vrai calcul des références d’images, un dépôt bare local et des outils stricts (tout appel inconnu rend 99). Elle crée sa propre branche et son suivi local, y compris quand le test part d’un commit détaché, nécessaire au rejeu P11. Les assertions des cas restent identiques ; les manques de sans_objet sont cumulés pour voir aussi tous les cas sur l’ancien code. Le seul ajout à la matrice est engine-down, qui prouve la garde du moteur. 24 cas, 13,33 s au dernier essai isolé ; premier essai vert de 23 cas : real 10,98 s. Aucun accès à une plateforme ni à un secret réel : token de fixture créé sous le répertoire temporaire, ENV_FILE et SECRETS_FILE fixés à /dev/null.

Commande : `bash code/tests/test_bench_check.sh` → **EXIT=0**. Sortie réelle des nouveaux cas :

```text
  ok  MCA-361 P08 stopped
  ok  MCA-361 P08 host
  ok  MCA-361 P08 branch
  ok  MCA-361 P08 commit
  ok  MCA-361 P08 dirty
  ok  MCA-361 P08 unpushed
  ok  MCA-361 P08 cache
  ok  MCA-361 P08 receipt-absent
  ok  MCA-361 P08 receipt-foreign
  ok  MCA-361 P08 engine-down
  ok  MCA-361 P08 api-down
  ok  MCA-361 P08 api-unexpected
  ok  MCA-361 P08 trace
  ok  MCA-361 P08 webhook
  ok  MCA-361 P08 orphan
  ok  MCA-361 P08 peer-down
  ok  MCA-361 P08 governance
  ok  MCA-361 P08 masters
  ok  MCA-361 P08 running
  ok  MCA-361 P08 unknown-option
  ok  MCA-361 P08 bad-state
  ok  MCA-361 P08 missing-value
  ok  MCA-361 P08 folder
  ok  MCA-361 P08 json
TOUS LES TESTS DU CONTRÔLE DE BANC RÉUSSISSENT
```

Sur le code avant lot :

```text
  KO  MCA-361 P08 stopped
  KO  MCA-361 P08 host
  KO  MCA-361 P08 branch
  KO  MCA-361 P08 commit
  KO  MCA-361 P08 dirty
  KO  MCA-361 P08 unpushed
  KO  MCA-361 P08 cache
  KO  MCA-361 P08 receipt-absent
  KO  MCA-361 P08 receipt-foreign
  KO  MCA-361 P08 engine-down
  KO  MCA-361 P08 api-down
  KO  MCA-361 P08 api-unexpected
  KO  MCA-361 P08 trace
  KO  MCA-361 P08 webhook
  KO  MCA-361 P08 orphan
  KO  MCA-361 P08 peer-down
  KO  MCA-361 P08 governance
  KO  MCA-361 P08 masters
  KO  MCA-361 P08 running
  KO  MCA-361 P08 unknown-option
  KO  MCA-361 P08 bad-state
  KO  MCA-361 P08 missing-value
  KO  MCA-361 P08 folder
  KO  MCA-361 P08 json
```

EXIT=1 : les 24 commandes sont KO (outil absent, code 127), puis le JSON attendu est absent. Les mutations suivantes prouvent les gardes sur un outil existant.

## Mutations réellement jouées

Chaque ligne part d’une copie du code nouveau ; commande du lot ci-dessus. Les commandes littérales de remplacement sont regroupées à la fin du document, hors tableau pour rester copiables sous zsh. Les sorties ci-dessous viennent des journaux, pas d’attendus supposés. Le mutant P04 qui avait survécu est conservé comme constat, puis son rejeu corrigé est distinct.

| Mutation | Résultat | Cas réellement KO |
|---|---|---|
| mut-p04-delete-final | EXIT=1 | P04 retrait-refuse |
| mut-p04-delete | EXIT=0 | aucun : ancien test insuffisant, remplacé par delete-final |
| mut-p04-lookup | EXIT=1 | P04 lecture-500, P04 injoignable |
| mut-p04-reread | EXIT=1 | P04 retrait-sans-effet |
| mut-p04-token | EXIT=1 | P04 sans-jeton |
| mut-p05-confirm | EXIT=1 | P05 sans-effet |
| mut-p05-http | EXIT=1 | P05 refus |
| mut-p05-managed | EXIT=1 | P05 managed |
| mut-p06-active | EXIT=1 | P06 inactif |
| mut-p06-id | EXIT=1 | P06 orphelin |
| mut-p06-token | EXIT=1 | P06 sans-jeton |
| mut-p07-api | EXIT=1 | P07 4, P07 5, P07 6, P07 7, P07 8 |
| mut-p07-inventory | EXIT=1 | P07 3 |
| mut-p07-name | EXIT=1 | P07 1, P07 2 |
| mut-p07-private | EXIT=1 | P07 9, P07 10 |
| mut-p07-trace | EXIT=1 | P07 6 |
| mut-p08-branche | EXIT=1 | P08 branch |
| mut-p08-cache | EXIT=1 | P08 cache |
| mut-p08-chaine | EXIT=1 | P08 webhook, P08 orphan |
| mut-p08-commit | EXIT=1 | P08 commit |
| mut-p08-depot | EXIT=1 | P08 dirty, P08 unpushed |
| mut-p08-dossier | EXIT=1 | P08 folder |
| mut-p08-gouvernance | EXIT=1 | P08 governance, P08 masters |
| mut-p08-machine | EXIT=1 | P08 host |
| mut-p08-moteur | EXIT=1 | P08 engine-down |
| mut-p08-peer | EXIT=1 | P08 peer-down |
| mut-p08-plateforme | EXIT=1 | P08 api-down, P08 api-unexpected |
| mut-p08-recu | EXIT=1 | P08 receipt-absent, P08 receipt-foreign |
| mut-p08-trace | EXIT=1 | P08 trace |
| mut-p08-usage | EXIT=1 | P08 unknown-option, P08 bad-state, P08 missing-value |

P02 : remplacer `or ARRET.is_set()` par le texte vide dans annoncer_echec, puis `PYTHONPATH=code/tests python3 -m unittest -v test_lancer_controles.EchecImmediatTests.test_un_arret_demande_n_annonce_aucun_echec` → EXIT=1, FAIL. L’annonce inattendue est détectée.

## Compatibilité P03 et contrôle complet

P03 ne faisait pas partie des six premiers patchs. Son découpage, appliqué d'abord dans les clones jetables, est désormais `p03.patch`. La mesure 1 267,85 → 238,68 s et les 109 scénarios sont tenus pour acquis, sans refaire leur campagne historique. Le diff du corps filtré des marques donne une seule ligne retirée : `< python3 - <<'PY'`, celle du second programme ; 173 occurrences d’assert conservées. Le module structurel décrit dans P03 exige une précision : les scénarios du **premier** programme appartiennent implicitement à cache, via son `if`; les marques concernent le second. Le premier montage du test décrit en prose échouait sur « renommage config vers document avant réservation ». En tenant compte de cette enveloppe, les quatre tests structurels passent (0,002 s).

Fichiers communs avec P03 : documents et `bin/check_all.sh`, exclus des patchs. Aucun fichier de code/test des six patchs n’est modifié par P03. Vérification : clones séparés partant de la tête documentaire, `git apply --check` puis `git apply` et commit local pour chaque patch ; dans la seconde chaîne, découpage P03 inséré après P02. Résultat réel :

```text
release-plain p02 apply --check 0
release-plain p04 apply --check 0
release-plain p05 apply --check 0
release-plain p06 apply --check 0
release-plain p07 apply --check 0
release-plain p08 apply --check 0
release-parts p02 apply --check 0
release-parts p04 apply --check 0
release-parts p05 apply --check 0
release-parts p06 apply --check 0
release-parts p07 apply --check 0
release-parts p08 apply --check 0
```

**C8 final, MacStudio2, commit local `c9c305d201faab33182c30d9df6d4841be7e6f51` : EXIT=0, 346,61 s, 1 381 tests Python et 301 tests d’écran, tous OK.** Journal `/tmp/check.AgkZo8`, dont les résultats utiles sont conservés ci-dessous. Le précédent passage sur `6fcc918` était déjà vert (451,83 s), mais il avait été lancé avant le renforcement du cas P04 HTTP et la correction de fixture détachée P08 ; le second passage seul valide les patchs définitifs. Deux C8 ont donc été joués, successivement, au lieu de l’unique initialement prévu : erreur de séquencement de cette supervision, sans interruption ni contrôle complet simultané.

Commande réellement jouée dans `/tmp/mca361-sup2.px56hK/trial`, après vérification de l’absence d’un autre contrôle et démarrage du seul moteur :

```bash
L=$(mktemp /tmp/check.XXXXXX)
/usr/bin/time -p env -u MCA_ETAT_FICHIER -u CLUSTER_NAME -u KUBE_CONTEXT -u MCA_MAC_HOSTS_FILE -u SKIP_LLM_PREFLIGHT -u OMLX_API_KEY_FILE -u MCA_PEER_NAME -u MCA_PEER_CONTEXT -u MCA_PEER_DIR -u MCA_PAS_A_PAS_DIR MCA_CHECK_PROCESSUS=4 bin/check_all.sh > "$L" 2>&1
R=$?
echo "EXIT=$R LOG=$L"
grep -E 'ÉCHEC|VERTS|^Ran |^real' "$L"
```

Sortie réelle :

```text
EXIT=0 LOG=/tmp/check.AgkZo8
Ran 1381 tests in 117.491s
Ran 301 tests in 377.027s
TOUS LES CONTRÔLES SONT VERTS
real 346.61
```

Les deux totaux sont suivis de `OK` dans le journal. Pas de ligne ÉCHEC. Les fichiers des six patchs sont comparés octet par octet au clone C8 et à la chaîne de réapplication avec P03 : identiques. Bash -n sur chaque script et ShellCheck --rcfile=.shellcheckrc → EXIT=0, sortie vide. 59 nouveaux cas joués (4 + 7 + 6 + 8 + 10 + 24), avec preuves avant/mutations ci-dessus.

Restitution le 04/11/2026 à 13:34 : `container ls` → en-tête seul ; `container system stop` effectué ; `container system status` → `apiserver is not running and not registered with launchd`. Aucun conteneur actif avant l’arrêt, aucune plateforme démarrée. `test ! -d .local/offline-images` dans le clone C8 → `CACHE ABSENT`.

 Le clone n’a pas de cache d’images ; le vert ne prouve pas sa fraîcheur sur fast-1/fast-2. Aucun test réel d’adoption, de webhook ou de gouvernance sur ces plateformes n’a été rejoué. Aucun lot P01/P09/P10/P11/P12 ni clôture n’est lancé. Le moteur, trouvé arrêté, est rendu arrêté après C8. Les décisions du design restent celles du premier auteur.

## Répétition générale du 04/11/2026

Répétition faite à la suite des cinq arrêts de P01, sur MacStudio2, dans des clones jetables de `/tmp`, à partir de `bf86b2e`, avec les patchs livrés ici. Aucun commit de ces clones n'est poussé, et leurs SHA ne sont pas à chercher sur origin.

P01, sur une copie APFS du cache, avec la recette détachée de `plan.md` §0.5 et la garde de `.local/fast.env` : `container builder start` → `EXIT=0`, `buildkit running` ; construction réelle de `repair-node` sous un nom d'essai → `EXIT=0`, 80,57 s ; script 1 complet → `FIN EXIT=0` en 45 s, cache de construction chaud, `[Build] docker.io/local/mca-repair-node:src-bc8607e4cf8b3132`, `archive d'une ancienne version retirée : docker.io_local_mca-repair-node_src-5cb816044d6215a7.tar`, `=== CACHE PRÊT ===`, `git status --short` vide. `test_download_script_helpers.sh` → `EXIT=0`, trois lignes `ok  archive à jour` ; `shasum -a 256 -c SHA256SUMS` → `EXIT=0`. Les deux images d'essai ont été retirées du magasin, et le vrai cache n'a pas changé : P01 reste à jouer.

Suites de chaque lot, sur la chaîne complète : `test_lancer_controles` 47 tests, 12,6 s ; `test_recette_helpers.sh` sept cas P04, 12,4 s ; `test_day0_generation.sh` six cas P05 et huit cas P06, 13,4 s ; `test_governance_verify.sh` 27,6 s ; `test_platform_owner.sh` dix cas P07, 3,4 s ; `test_bench_check.sh` 24 cas P08, 16,2 s. Toutes `EXIT=0`, sous le délai par défaut de tout outil. Preuves `before` de P05 à P08 sur la vraie base de chaque lot → `EXIT=1`, moins de 10 s chacune.

Contrôle complet sur chaque état de la chaîne, cache frais, venv copié, quatre processus :

```text
P08 7ff775b EXIT=0 DUREE=377s TOUS LES CONTRÔLES SONT VERTS
P03 bd8b066 EXIT=0 DUREE=365s TOUS LES CONTRÔLES SONT VERTS
P04 5f77e92 EXIT=0 DUREE=342s TOUS LES CONTRÔLES SONT VERTS
P05 8759e6e EXIT=0 DUREE=342s TOUS LES CONTRÔLES SONT VERTS
P06 3581cc3 EXIT=0 DUREE=345s TOUS LES CONTRÔLES SONT VERTS
P07 4171483 EXIT=0 DUREE=346s TOUS LES CONTRÔLES SONT VERTS
P02 a571688 EXIT=0 DUREE=1213s TOUS LES CONTRÔLES SONT VERTS
```

Incident rejoué de P02, commandes de la fiche, lot non commité : `VU APRÈS 22 s`, `EXIT=0`, une seule ligne `ÉCHEC IMMÉDIAT [18/52] Fonctions du script 1 (test_download_script_helpers.sh) : code 1 en 0.4 s`, puis `INTERROMPU`. P09 essayé sur un clone de `main` sans push : les deux ancres trouvées, règles CONFORMES. P10 n'est pas répétable sans démarrer une plateforme : ses commandes sont relues dans le code, pas jouées.

## Commande de rejeu autonome des preuves négatives

Créer ce programme **dans /tmp seulement**. Il a été essayé sur les patchs finaux : mutation P04 HTTP → seul `retrait-refuse` KO, EXIT=1 ; mutation P07 confirmation → cas 1 et 2 KO, les huit autres verts, EXIT=1. Il prépare une copie isolée, garde toutes les assertions concernées et affiche le chemin de son journal. Aucune modification du clone d’exécution.

```bash
cat > /tmp/mca361-proof-replay.py <<'PYREPLAY'
from pathlib import Path
import os, shutil, subprocess, sys, tempfile
root=Path(sys.argv[1]).resolve(); base=sys.argv[2]; lot=sys.argv[3]; mode=sys.argv[4]
tests={'P02':'test_lancer_controles.py','P04':'test_recette_helpers.sh','P05':'test_day0_generation.sh','P06':'test_day0_generation.sh','P07':'test_platform_owner.sh','P08':'test_bench_check.sh'}
files={'P02':'code/mca/tools/lancer_controles.py','P04':'bin/acceptance_mca.sh','P05':'bin/mca-init-day0-kiac_mca.sh','P06':'bin/mca-init-day0-kiac_mca.sh','P07':'code/mca/tools/platform_folder.sh','P08':'code/mca/tools/bench_check.sh'}
place=Path(tempfile.mkdtemp(prefix='mca361-proof-',dir='/tmp')); repo=place/'repo'; fakes=place/'fakes'; fakes.mkdir()
subprocess.run(['git','clone','-q',str(root),str(repo)],check=True)
if mode=='before': subprocess.run(['git','-C',str(repo),'switch','-q','--detach',base],check=True)
test='code/tests/'+tests[lot]; shutil.copy(root/test,repo/test)
if mode=='mutation':
    target=repo/files[lot]; shutil.copy(root/files[lot],target)
    old,new=sys.argv[5:7]; text=target.read_text(); assert old in text, 'mutation absente'
    target.write_text(text.replace(old,new))
if lot in ('P05','P06'):
    f=repo/test; text=f.read_text(); assert '# ensure_repo_labels :' in text
    f.write_text(text.split('# ensure_repo_labels :')[0]+'\nexit "$FAIL"\n')
if lot=='P07' and mode=='mutation':
    f=repo/test; text=f.read_text(); prefix=text.split('# Sans trace,')[0]
    setup='''git -C "$T/project" init -q
git -C "$T/project" -c user.name=test -c user.email=test@example.invalid -c core.hooksPath=/dev/null commit --allow-empty -qm init
platform_owner_reserve
cp "$(platform_owner_receipt)" "$T/creation-trace"
'''
    f.write_text(prefix+setup+'# MCA-361 P07 BEGIN'+text.split('# MCA-361 P07 BEGIN')[1].split('# MCA-361 P07 END')[0]+'\n')
for name in ('kubectl','kiac','container','sudo','crane','helm','open'):
    f=fakes/name; f.write_text('#!/bin/bash\necho "INTERDIT $0 $*" >&2\nexit 99\n'); f.chmod(0o755)
env=dict(os.environ,PATH=str(fakes)+':'+os.environ['PATH'],PYTHONPATH='code/tests')
args=['python3','-m','unittest','-v','test_lancer_controles.EchecImmediatTests'] if lot=='P02' else ['bash',test]
log=place/'proof.log'
with log.open('w') as out: result=subprocess.run(args,cwd=repo,env=env,stdout=out,stderr=subprocess.STDOUT)
print(f'EXIT={result.returncode} LOG={log}')
for line in log.read_text().splitlines():
    if 'MCA-361 '+lot in line or line.startswith('test_'): print(line)
assert result.returncode != 0, 'preuve négative non discriminante'
PYREPLAY
```

Commandes à lancer depuis le clone d’exécution après application du patch, avec `BASE` conservé depuis le début du lot (les SHA de la table ne servent que pour retrouver les essais locaux de cette supervision) :

```bash
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P02 before
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P04 before
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P05 before
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P06 before
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P07 before
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P08 before
```

Une seule de ces lignes par lot, sur sa propre BASE. Pour une mutation, le programme reçoit le texte exact et son remplacement ; exemples effectivement rejoués :

```bash
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P04 mutation '[ "$WP_CODE" = "200" ] || die "retrait' 'true || die "retrait'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P07 mutation '[ "${CONFIRM_ADOPT:-}" = "${CLUSTER_NAME:-mca-cluster}" ] ||' 'true ||'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P07 mutation '[ "${MCA_ADOPT_START:-}" != "${CLUSTER_NAME:-mca-cluster}" ]' '[ "${MCA_ADOPT_START:-}" != "" ]'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P08 mutation 'note machine ko' 'note machine ok'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P08 mutation 'note cache ko' 'note cache ok'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P08 mutation 'note chaine ko' 'note chaine ok'
```

Les autres commandes littérales figurent ci-dessous, regroupées par lot. Le texte du code reste dans le patch, seul l’outillage de preuve est ici.

Rejeu en état détaché de P08 : clone neuf du candidat final `c9c305d`, `git switch --detach`, puis `bash code/tests/test_bench_check.sh` → EXIT=0, 24 cas, `TOUS LES TESTS DU CONTRÔLE DE BANC RÉUSSISSENT`, 17,25 s pendant C8. La fixture ne dépend plus de la branche de départ.

Les lignes vides de contexte des patchs sont représentées sans espace final, pour respecter `git diff --check` sur les patchs eux-mêmes. Le dernier contexte vide de P02 a été retiré avec ajustement des comptes du hunk ; les douze applications ont été revérifiées après ce changement de format. Aucun octet de code résultant ne change.

## Autres commandes exactes de mutation

Utiliser seulement les lignes du lot en cours, après création du programme de rejeu ci-dessus. Les guillemets sont préparés pour zsh et bash ; aucune entité HTML à convertir.

P02 :

```bash
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P02 mutation 'or ARRET.is_set()' ''
```

P04 :

```bash
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P04 mutation '[ "$WP_CODE" = "200" ] || die "retrait' 'true || die "retrait'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P04 mutation '*) die "Woodpecker ne répond pas pour demo-app (HTTP $WP_CODE) : demo-app n'"'"'est pas supprimée." ;;' '*) : ;;'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P04 mutation '[ "$WP_CODE" = "404" ] || die "enregistrement' 'true || die "enregistrement'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P04 mutation 'load_wp_token || die "jeton' 'true || die "jeton'
```

P05 :

```bash
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P05 mutation '[ "$(printf '"'"'%s'"'"' "$WP_BODY" | jq -r '"'"'.forge_remote_id // empty'"'"')" = "$FID" ] || die' 'true || die'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P05 mutation '[ "$WP_CODE" = 204 ] || [ "$WP_CODE" = 200 ] || die' 'true || die'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P05 mutation 'if [ "$WP_CODE" != 204 ] && [ "$WP_CODE" != 200 ] && [ "${GITOPS_MANAGED:-0}" = 1 ]; then return 1; fi' 'if false; then return 1; fi'
```

P06 :

```bash
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P06 mutation 'if ! printf '"'"'%s'"'"' "$WP_BODY" | jq -e '"'"'.active == true'"'"' >/dev/null; then' 'if false; then'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P06 mutation 'elif [ "$WFID" != "$FID" ]; then' 'elif false; then'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P06 mutation 'if [ "${WP_CHAIN_OK:-0}" != 1 ]; then' 'if false; then'
```

P07 :

```bash
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P07 mutation 'platform_owner_probe || { platform_owner_error "adoption impossible : API injoignable' 'true || { platform_owner_error "adoption impossible : API injoignable'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P07 mutation 'awk -v p="$name" '"'"'$1 == p {f=1} END {exit !f}'"'"' <<<"$clusters" ||' 'true ||'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P07 mutation '[ "${CONFIRM_ADOPT:-}" = "${CLUSTER_NAME:-mca-cluster}" ] ||' 'true ||'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P07 mutation '[ "${MCA_ADOPT_START:-}" != "${CLUSTER_NAME:-mca-cluster}" ]' '[ "${MCA_ADOPT_START:-}" != "" ]'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P07 mutation 'platform_owner_matches "$MCA_OWNER_TRACE" || {' 'true || {'
```

P08 :

```bash
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P08 mutation 'note branche ko' 'note branche ok'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P08 mutation 'note cache ko' 'note cache ok'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P08 mutation 'note chaine ko' 'note chaine ok'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P08 mutation 'note commit ko' 'note commit ok'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P08 mutation 'note depot ko' 'note depot ok'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P08 mutation 'note dossier ko' 'note dossier ok'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P08 mutation 'note gouvernance ko' 'note gouvernance ok'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P08 mutation 'note machine ko' 'note machine ok'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P08 mutation 'note moteur ko' 'note moteur ok'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P08 mutation 'note peer ko' 'note peer ok'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P08 mutation 'note plateforme ko' 'note plateforme ok'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P08 mutation 'note recu ko' 'note recu ok'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P08 mutation 'note trace ko' 'note trace ok'
python3 /tmp/mca361-proof-replay.py "$PWD" "$BASE" P08 mutation '>&2; exit 2; }' '>&2; exit 0; }'
```
