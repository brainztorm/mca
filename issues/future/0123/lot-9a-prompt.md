# MCA-123 — prompt du lot 9a (corrections relevées sur la plateforme)

Ce document garde le prompt exact confié à l'agent d'exécution du lot 9a (voir `supervision.md`).

```text
Tu es l'agent d'exécution du lot 9a d'MCA-123 (réparation de secours par une IA externe) : deux corrections relevées par le superviseur pendant le déploiement sur la plateforme d'essai. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Écris en français (identifiants en anglais).

Accord de l'utilisateur, transmis par le superviseur (Claude Opus 5.5) : « orchestration OK » pour MCA-123 ; implémentation d'MCA-123 autorisée ; « Un agent qui écrit du code travaille seul, sur la branche du ticket, sans worktree ni autre branche, et ne commite pas. »

Dossier : /tmp/mca-123, branche mca-123-ia-externe. Le travail du lot 8 (console) y est présent mais pas encore commité : NE TOUCHE à aucun de ses fichiers (`code/mca/console/**`, `docs/manuals/commands/all-commands.md`, `code/tests/test_console_*.py`, `bin/check_all.sh`). Tu ne lis et n'écris que dans /tmp/mca-123 et /tmp. Tu ne commites pas, ne pousses pas, ne changes pas de branche.

À lire d'abord : AGENTS.md ; .claude/rules/checks-and-tests.md (bash 3.2, pièges) ; dans `bin/mca-init-day0-kiac_mca.sh` : `setup_accounts` (la ligne `kc -n mca-workers delete secret omlx-credentials --ignore-not-found`), le mode `--reinstall-infra-repo` (cherche `reinstall` : la suite de fonctions qu'il appelle) ; `code/mca/acceptance/etat_format.py` (`commentaires` : lecture des commentaires MCA d'une PR, tentative n de « n/max ») et `code/tests/test_recette_etat.py` ; `code/mca/console/moteur.py` (lecture seule : il utilise déjà `tentatives_max` d'un commentaire relevé s'il est présent, sinon 3).

## Travail
1. Mise à jour d'une plateforme existante : `--reinstall-infra-repo` (outil de développement qui déploie une nouvelle version) ne passe pas par `setup_accounts`, si bien que le Secret `omlx-credentials` d'`mca-workers` (qu'MCA-123 ne crée plus, les workers n'ayant plus de clé) y reste après la mise à jour (constaté sur `mca-studio2`). Extrais la suppression dans une fonction `omlx_secret_retirer_des_workers` (idempotente, `--ignore-not-found`, message court « secret oMLX retiré d'mca-workers (MCA-123) » seulement quand un Secret a vraiment été supprimé) appelée par `setup_accounts` et par le chemin `--reinstall-infra-repo` (après que le cluster répond, avant la publication) ; un échec n'est qu'un avertissement. Test dans `code/tests/test_day0_generation.sh` (faux `kubectl`) : le chemin de réinstallation appelle la suppression ; l'installation aussi ; message seulement si suppression réelle. L'assertion doit échouer sur le code actuel (montre-le).
2. Plafond affiché par la console : `etat_format.commentaires` ne garde que n de « (tentative n/max) ». Garde aussi max dans le champ `tentatives_max` (entier) quand il est présent, pour les commentaires de lancement, d'échec de tentative et de publication, anciens et nouveaux titres (« réparation par l'IA locale (…) lancée », « réparation par l'IA externe : … lancée », « correction de l'IA … publiée », « la tentative n/max de réparation n'a pas abouti »). Mets à jour le jeu de clés exact attendu par `test_recette_etat.py` et ajoute un test par forme (dont 4/4 après bascule et 1/3 en mode externe). Vérifie que `code/mca/console/moteur.py` lit bien ce champ (test existant du moteur sur `tentatives_max`) sans modifier les fichiers de la console.

## Contrôles à jouer
- `cd /tmp/mca-123 && bash code/tests/test_day0_generation.sh 2>&1 | tail -3` → « TOUS LES CONTRÔLES DE GÉNÉRATION RÉUSSISSENT ».
- `cd /tmp/mca-123/code/tests && python3 -m unittest -q test_recette_etat test_console_moteur test_console_conditions` → OK.
- `bash -n bin/mca-init-day0-kiac_mca.sh && shellcheck bin/mca-init-day0-kiac_mca.sh code/tests/test_day0_generation.sh` → aucun message.
- `cd /tmp/mca-123 && python3 code/mca/tools/check_project_rules.py | tail -1` → CONFORMES.

## Interdits
Aucun commit ; aucun changement de branche ; aucun fichier du lot 8 touché ; aucun secret lu ; aucune commande kubectl réelle ni action sur un cluster (faux kubectl seulement) ; pas de `bin/check_all.sh` complet ; aucun test existant assoupli ; aucune installation sur le Mac.

## Compte rendu (en français)
Fichiers modifiés et pourquoi ; tests écrits ; preuve d'échec sur le code d'avant ; contrôles joués et résultat exact ; ce qui n'est pas fait. Puis arrête-toi.
```
