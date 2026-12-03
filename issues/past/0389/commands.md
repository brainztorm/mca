# Commandes de MCA, contrats et entrées Go — MCA-389

Le catalogue de la console comprend 116 commandes. Le périmètre d’MCA-389 en retient 62. La décision 24 en écarte 53 liées aux tests, et la question 19 écarte `controles-un-par-un`.

Le candidat de réception est `df1bfaefae89461143403c0ad426127bda612d97` sur `mca-389-tube-migration`. Son kit comporte 54 exécutables et six images. Le tableau indique le SHA de l’effet réellement observé, ou le banc qui l’a couvert. Les essais reçus sur un chemin inchangé conservent leur révision d’origine. Les identifiants P01–P07, V01–V09, M01–M03, O01/O02 et G01/G02 renvoient à la [table de parité](table-parite.md). Le [fil de réception](comments.md) donne les commandes, les journaux, les changements d’état et leur restitution.

La réception du 1er décembre à `fc81fbad` a été réexaminée après les deux revues. `87935182` a échoué sur la protection d’un test Python. `2c004dd6` a réussi F2 et les transitions croisées de plateforme, puis a modifié les octets de la configuration active de Renovate. `017e8c67` a corrigé P06 et reçu la contre-épreuve réelle avant de révéler le retrait Go partiel derrière une adresse Mac périmée. Le candidat `0f00e400` a reçu ce retrait et la restauration croisée de Forgejo en réel. `17118d39` a ensuite mis à jour Renovate vers `44.264.1` (OSV sans NeDB prouvé en réel) et aligné `mca-cluster` via `--governance-align`, puis `5e9a95ec` a ajouté la portée `read:organization` au jeton Renovate et reçu la preuve réelle complète de `day0 --resume-project` (M02), et `df1bfaef` a restauré la ligne littérale `200|403) return 0 ;;` dans `ensure_token()` (sans toucher le code Go) et reçu la validation automatique F4 intégralement verte (`EXIT=0` sur toutes les suites, `bin/check_all.sh` compris). Les décisions 40.1 et 41.1 et les exclusions fonctionnelles des décisions 24 et 38.2/1.2 restent applicables.

**Règle de tenue.** Une commande ajoutée au catalogue sur `main` entre dans cette table au rapprochement R-11 qui suit (`risks.md`), avec son contrat, ou dans la seconde partie si elle ne sert qu'à la partie « Tests ». Le banc porte la même liste : chaque cas déclare les commandes qu'il joue (`supervision.md`, lot B0) et la réception stricte refuse une commande du périmètre sans cas de comportement. Cette table ne dit donc jamais qu'une commande est couverte : c'est le rapport du banc qui le dit. La console Go n'affiche que les commandes du périmètre.

## Commandes du périmètre

| Commande du catalogue | Commande de référence | Contrat | Réception du candidat Go |
|---|---|---|---|
| `script1` | `bin/offline_images_download_script_kiac_mca.sh` | C-111 | F1 a modifié ce parcours. Contrôle au banc, preuve réelle à renouveler. |
| `script1-controller` | `bin/offline_images_download_script_kiac_mca.sh --only controller` | C-111 | Reconstruction réelle dans deux caches privés à `017e8c67`, mêmes références finales, chaque cache validé ; branche Go de coexistence utilisée par --governance-align. |
| `script1-delete-builder` | `bin/offline_images_download_script_kiac_mca.sh --delete-builder` | C-111 | F1 a modifié ce parcours. Contrôle au banc, preuve réelle à renouveler. |
| `day0` | `bin/mca-init-day0-kiac_mca.sh` | C-112, C-113 | P01–P05 · contrôles automatiques réussis, détail du réel dans le fil |
| `day0-finalize` | `bin/mca-init-day0-kiac_mca.sh --finalize` | C-113 | Go et Bash réels à `017e8c67` sur cluster installé et gouverné. Redémarrage, essai Renovate, Pause et conservation du contrat confirmés. |
| `day0-verify` | `bin/mca-init-day0-kiac_mca.sh --verify` | C-114 | Retour réel après retrait sur `0f00e400`, 25 contrôles réussis, cinq réserves, code 0 des deux côtés et mêmes empreintes avant, entre et après. Comparaison des 92 lignes de chaque version. Après restauration croisée et correction des hôtes, Go et Bash rendent chacun 0 avec 26 contrôles réussis et quatre réserves identiques. |
| `day0-reconcile-projects` | `bin/mca-init-day0-kiac_mca.sh --reconcile-projects` | C-113 | Go et Bash réels sur demo-app à `017e8c67`, état des contrats et projets validés identique au retour. |
| `day0-add-project` | `bin/mca-init-day0-kiac_mca.sh --add-project NOM` | C-113 | Go puis retrait Bash réels à `017e8c67`. Sens inverse reçu à `0f00e400` avec pipeline de référence du nouveau dépôt, inscription dans la chaîne puis retrait vérifié. |
| `day0-remove-project` | `bin/mca-init-day0-kiac_mca.sh --remove-project NOM` | C-122 | Retrait Go effectif à `0f00e400` après ajout Bash. Enregistrement Woodpecker, dépôt, base et production GitOps, tâches, Sonar et namespace retirés. Contrat et liste validée restitués. |
| `day0-resume-project` | `bin/mca-init-day0-kiac_mca.sh --resume-project NOM "RAISON"` | C-113 | À `0f00e400`, refus réel explicite du projet non arrêté (Go et Bash code 1). À `5e9a95ec` (tentative 11), preuve réelle complète M02 reçue (`EXIT=0`, 6 preuves ordonnées) : PR 1 `ini` fusionnée puis bloquée par quota local (`sha256:02caf8985c14b2e02734de30207d719723e8f5681da9754ebe296405ef0999c0`), retour arrière effectif (`replicas=0`, projet arrêté), reprise Go `mca-platform day0 --resume-project demo-vuln` et re-promotion au même digest avec pod prêt `demo-vuln-7ccd4bf7f9-vj86x`, puis retrait Go vérifié. |
| `day0-renovate-preflight` | `bin/mca-init-day0-kiac_mca.sh --renovate-preflight` | C-113 | Réel Go et Bash à `017e8c67`, opérations et nettoyage observés, empreintes avant/entre/après identiques. Seuils et échec de planification au banc. |
| `day0-reload-controller` | `bin/mca-init-day0-kiac_mca.sh --reload-controller` | C-113 | Go et Bash réels à `017e8c67`, import et Pause, génération et image du Deployment conservées. Linux AMD64 et Mac ARM64 également couverts par la matrice OCI. |
| `day0-trim-nodes` | `bin/mca-init-day0-kiac_mca.sh --trim-nodes` | C-113 | Effet partagé exécuté sur les deux nœuds pendant la recharge et le retrait de projet. Journaux `017e8c67` et `0f00e400`. La dernière preuve directe de l’entrée autonome date de `261b9ca0` et précède les changements de mesure. |
| `day0-reinstall-infra-repo` | `bin/mca-init-day0-kiac_mca.sh --reinstall-infra-repo` | C-113 | F1 a modifié ce parcours. Contrôle au banc, preuve réelle à renouveler. |
| `day0-init-clone` | `bin/mca-init-day0-kiac_mca.sh --init-clone [NOM] [--cache-from DOSSIER]` | C-117 | F1 a modifié ce parcours. Contrôle au banc, preuve réelle à renouveler. |
| `day0-platforms-check` | `bin/mca-init-day0-kiac_mca.sh --platforms-check` | C-117 | Lecture réelle F3 sur `fc81fbad`. |
| `day0-governance-align` | `bin/mca-init-day0-kiac_mca.sh --governance-align [--cache-from [ALIAS:]DOSSIER]` | C-115 | Refus du cache distant G01 et publication/convergence du chemin P07 au banc. Reconstruction réelle du cache de coexistence sur copies à `017e8c67`. À `17118d39`, alignement réel sur `mca-cluster` avec PR 1 fusionnée sur `infra-gitops` (`images.renovate` `41.173.1` → `44.264.1`), `cronjob/renovate` aligné et `mca-governance` `Synced/Healthy`. |
| `day0-governance-status` | `bin/mca-init-day0-kiac_mca.sh --governance-status [--json]` | C-115 | Lecture réelle F3 sur `fc81fbad`. |
| `day0-governance-check` | `bin/mca-init-day0-kiac_mca.sh --governance-check [--json]` | C-115 | Lecture réelle F3 sur `fc81fbad`. |
| `day0-governance-sonar-status` | `bin/mca-init-day0-kiac_mca.sh --governance-sonar-status [--json]` | C-115 | Lecture réelle F3 sur `fc81fbad`. |
| `day0-governance-admin-baseline` | `bin/mca-init-day0-kiac_mca.sh --governance-admin-baseline [--json]` | C-115 | La lecture ou la comparaison administrative reçue à `fc81fbad` ne démontre pas à elle seule une nouvelle écriture de référence sur la paire. Voir la portée des preuves ci-dessous. |
| `day0-governance-admin-check` | `bin/mca-init-day0-kiac_mca.sh --governance-admin-check ETAT [--json]` | C-115 | Lecture réelle F3 sur `fc81fbad`. |
| `day0-governance-admin-revert-pr` | `bin/mca-init-day0-kiac_mca.sh --governance-admin-revert-pr [--json]` | C-115 | Banc depuis F1 (H145–H154). Publication de la PR sur ce code à recevoir. |
| `day0-governance-admin-guard` | `bin/mca-init-day0-kiac_mca.sh --governance-admin-guard [--json]` | C-115 | Banc depuis F1 (H145–H154). Restauration réelle par le garde à recevoir. |
| `day0-governance-diff` | `bin/mca-init-day0-kiac_mca.sh --governance-diff OLD NEW [--json]` | C-115 | Lecture F3 sur `fc81fbad`, refus des arguments manquants et comparaison de deux révisions. |
| `day0-governance-prove` | `bin/mca-init-day0-kiac_mca.sh --governance-prove [--json]` | C-115 | Banc depuis F1, transaction de preuve modifiée. Passage réel sur ce code à recevoir. |
| `day0-governance-prove-protection` | `bin/mca-init-day0-kiac_mca.sh --governance-prove-protection [--json]` | C-115 | Banc depuis F1, protection et nettoyage modifiés. Passage réel sur ce code à recevoir. |
| `day0-governance-follow` | `bin/mca-init-day0-kiac_mca.sh --governance-follow self\|NOM [ADRESSE[:PORT]]` | C-115 | G01 · refus avant toute action (décision 1.2) |
| `day0-lan-check` | `bin/mca-init-day0-kiac_mca.sh --lan-check [--json]` | C-120 | Réel à `2c004dd6`, code 1 des deux côtés et constat pare-feu équivalent. Chemin inchangé à `017e8c67`. |
| `day0-governance-switch` | `bin/mca-init-day0-kiac_mca.sh --governance-switch self\|peer` | C-115 | G02 · refus avant toute action (décision 1.2) |
| `day0-update-hosts` | `bin/mca-init-day0-kiac_mca.sh --update-hosts` | C-120 | F1 a modifié ce parcours. Contrôle au banc, preuve réelle à renouveler. |
| `day0-destroy` | `bin/mca-init-day0-kiac_mca.sh --destroy (--teardown)` | C-122 | Banc depuis F1 (H60–H64, H253). Destruction réelle soumise à accord. |
| `reprise-ips` | `bin/resume-and-update-kiac-ips.sh` | C-120 | H55–H56. Référence Bash appelée par start lors du cycle réel. Preuve Go à recevoir. |
| `dump` | `bin/dump.sh [FICHIER.zip]` | C-121 | Sauvegarde Go explicite reçue à `fc81fbad`. À `0f00e400`, sauvegarde Bash fraîche en /tmp effectivement restaurée par Go et sauvegarde de sécurité effective du chemin Go. |
| `restore` | `bin/restore.sh [FICHIER.zip] [--oui]` | C-121 | Restauration Go réelle sur `0f00e400` d’une sauvegarde Bash prise juste avant dans /tmp. Quatre dépôts restaurés, témoin présent avant remplacement puis absent à la reprise de Forgejo. Les quatre révisions main et les PR ouvertes nº 2 et nº 3 de demo-app sont identiques avant/après. |
| `teardown` | `bin/teardown_mca.sh [--purge-images]` | C-122 | F1 a modifié ce parcours. Contrôle au banc, preuve réelle à renouveler. |
| `teardown-purge-images` | `bin/teardown_mca.sh [--purge-images]` | C-122 | F1 a modifié ce parcours. Contrôle au banc, preuve réelle à renouveler. |
| `teardown-check` | `bin/teardown_mca.sh --check` | C-122 | Lecture réelle F3 sur `fc81fbad`. |
| `setup` | `bin/setup_mca.sh` | C-110 | F1 a modifié ce parcours. Contrôle au banc, preuve réelle à renouveler. |
| `setup-check` | `bin/setup_mca.sh --check` | C-110 | Lecture réelle F3 sur `fc81fbad`. |
| `remise-a-zero-plateforme` | `bin/reset_mca.sh acceptance\|platform` | C-122 | F1 a modifié ce parcours. Contrôle au banc, preuve réelle à renouveler. |
| `recette-etat` | `bin/acceptance_mca.sh status [NOM] [--json]` | C-091 | Statut Go réel à `0f00e400` avec la passerelle actuelle et un /etc/hosts périmé. Deux PR ouvertes et cinq pipelines du dépôt établi relevés. |
| `plateforme-etat` | `bin/platform_mca.sh status [--json]` | C-118 | Lecture réelle F3 sur `fc81fbad`. |
| `plateforme-diagnostic` | `bin/platform_mca.sh diagnose [--json] [--for=PARCOURS] [--peer]` | C-133 | Réel à `2c004dd6`, kit en copie sans scripts, complet, verdict AVERTISSEMENTS. Chemin inchangé à `017e8c67`. |
| `plateforme-fleet-status` | `bin/platform_mca.sh fleet status\|ensure-started\|restore` | C-131 | O02 · contrôles automatiques réussis, détail du réel dans le fil |
| `plateforme-fleet-ensure-started` | `bin/platform_mca.sh fleet status\|ensure-started\|restore` | C-131 | O02 · contrôles automatiques réussis, détail du réel dans le fil |
| `plateforme-fleet-restore` | `bin/platform_mca.sh fleet status\|ensure-started\|restore` | C-131 | O02 · contrôles automatiques réussis, détail du réel dans le fil |
| `plateforme-pause` | `bin/platform_mca.sh pause` | C-119 | C-145 réel à `2c004dd6`, changement effectif du mode et de la suspension dans les deux sens Go/Bash. |
| `plateforme-production` | `bin/platform_mca.sh production` | C-119 | C-145 réel à `2c004dd6`, changement effectif du mode et de la suspension dans les deux sens Go/Bash. |
| `plateforme-demarrer` | `bin/platform_mca.sh start [--for-test\|--for-pause]` | C-119 | C-145 réel à `2c004dd6`, deux arrêts à 0/2 suivis des démarrages croisés Go/Bash, retour en Pause à 2/2. |
| `plateforme-arreter` | `bin/platform_mca.sh stop` | C-119 | C-145 réel à `2c004dd6`, deux arrêts à 0/2 suivis des démarrages croisés Go/Bash, retour en Pause à 2/2. |
| `plateforme-arreter-remettre-a-zero` | `bin/platform_mca.sh stop-and-reset` | C-119, C-122 | F1 a modifié ce parcours. Contrôle au banc, preuve réelle à renouveler. |
| `plateforme-forcer-arret` | `bin/platform_mca.sh force-stop` | C-119 | F1 a modifié ce parcours. Contrôle au banc, preuve réelle à renouveler. |
| `etat-format` | `python3 code/mca/acceptance/etat_format.py FICHIER.json [--json]` | C-091 | Preuve de `60b4edb4` conservée. Diff vide sur internal/tools/etatformat. |
| `check-all` | `bin/check_all.sh` | C-136 | F2 et F4 reçus séparément sur `0f00e400`. Cinq contrôles Go isolés verts puis 2 072 tests unitaires Python (trois sauts) et 408 tests d’écran dans le contrôle complet historique. |
| `llm-preflight` | `python3 code/mca/workers/llm_preflight.py` | C-065 | Preuve de `60b4edb4` conservée. Diff vide sur cmd/mca-llm-preflight et internal/llmpreflight. |
| `forgejo-restore-moteur` | `python3 code/forgejo_restore.py …` | C-060, C-061 | Preuve de `60b4edb4` conservée pour le moteur. Diff vide sur cmd/mca-restore et internal/restore. La commande restore a son propre parcours modifié. |
| `console` | `bin/console_mca.sh` | C-070 | Banc depuis F1 pour le parcours interactif modifié. La vérification non interactive a son entrée propre. |
| `console-installer` | `bin/console_mca.sh --installer\|--verifier` | C-070 | Banc depuis F1. Installation en réel à recevoir. |
| `console-verifier` | `bin/console_mca.sh --installer\|--verifier` | C-070 | Lecture réelle F3 sur `fc81fbad`. |
| `gitops-lan-master` | `bin/acceptance_mca.sh gitops-lan master [NAME] [--peer NAME] [--json]` | C-095 | G01 · refus avant toute action (décision 1.2) |
| `day0-governance-master` | `bin/mca-init-day0-kiac_mca.sh --governance-master [NAME] [--json]` | C-095, C-115 | G01 · refus avant toute action (décision 1.2) |

## Portée des preuves réelles, reprise du 1er décembre

Ce relevé retrace les différences depuis la preuve précédente et les conditions des rejeux décidés le matin du 1er décembre. Le bilan ci-dessous et le catalogue en tête du document donnent les résultats acquis à la remise.

| Commandes | Dernière preuve et portée applicable | Passage réel et autorisation |
|---|---|---|
| `platform production`, `pause` | Production et bascule effective vers Pause historiquement reçues dans C-145 à `261b9ca0` et dans Go 10 à `323abbbc`. Refonte F1 des transitions et de Renovate dans `ops/platform.go`, `platform_renovate.go`. F3 à `fc81fbad` a seulement doublé une Pause déjà en vigueur, avec état fichier redirigé. | **C-145**. Produire une vraie transition dans chaque sens d’alternance Go ↔ Bash, vérifier état, suspension Renovate et restitution. Autonomie sur la plateforme de test, confirmation normale de la commande hors terminal (`CONFIRM_PLATEFORME=1` lorsqu’elle la demande). |
| `platform stop`, `start [--for-test\|--for-pause]` | C-145 à `261b9ca0`, une version arrête et l’autre rallume, puis dans le sens inverse. Démarrage Go et SHAs conservés dans Go 10. Les chemins arrêt/démarrage, hôtes, tunnel et écouteur ont été retouchés depuis. `platform_lan.go` et `lanmacs/tunnel.go` ont encore changé après `fc81fbad`. | **C-145**. Arrêt propre et redémarrage croisés, aucun test actif, SHAs et données préservés, réseau/Forgejo/Argo à nouveau utilisables. Autonomie sur cluster de test. L’utilisateur saisit lui-même le mot de passe si une mise à jour de `/etc/hosts` s'avère nécessaire. Essai sur l'état réel du dossier et sans arrêt/redémarrage du moteur Apple. |
| `platform force-stop`, `stop-and-reset` | Branche arrêt forcé/modifications H17–H56 et remise à zéro H180–H196 éprouvées sur doubles après F1. `force-stop` coupe les machines sans arrêt propre. `stop-and-reset` retire projets de démonstration, comptes et preuves de test avant extinction. | Le nominal C-145 passe par `stop`. Éprouver au banc ces variantes, hors besoin fonctionnel de l’essai nominal. Accord explicite sur une cible jetable avant toute coupure forcée avec travail en cours ou remise à zéro d'une recette à préserver. Confirmation opérationnelle `CONFIRM_PLATEFORME=1` le cas échéant. Le reset de recette au sens du §2 reste autorisé selon ses propres conditions. |
| `day0 --add-project`, `--reconcile-projects`, `--remove-project` | C-145 segment réel `cec79844`, puis ajout Go/retrait Python sur `mca-cluster` et retrait Go sur `mca389-d3` à `60b4edb4`. Ajout/réconciliation réels M01 à `40d3a77d`. Depuis, changements de publication, pipeline de référence, protection des validations, reprise Renovate et déclaration de retrait, notamment dans `day0.go`, `ops_modes.go`, `project_lifecycle.go` et `internal/acceptance/project`. | **C-145**. Refaire les segments croisés sur un projet jetable et son contrat temporaire (Go ajoute/Bash retire, puis Bash ajoute/Go retire), vérifier validation, protections, retrait et restitution de l’infra. Autonomie MCA-91 limitée au projet de test et à nettoyer. Go `CONFIRM_REMOVE_PROJECT=NOM`, Bash recette `CONFIRM_RECETTE=1` hors terminal. Demande spécifique avant de supprimer un projet existant ou ses PVC. |
| `dump /tmp/….zip`, `restore inspecter`, `restore … --oui`, moteur `mca-restore` | Sauvegarde/inspection réellement reçues en F3 à `fc81fbad`, sur cluster déjà démarré, archive intègre. Pas de changement identifié de la branche nominale d’archivage explicite ou du moteur d’inspection depuis. Preuve d’auto-démarrage exclue de cette trace. Restauration réelle avec écriture à `60b4edb4`, deux nœuds, disparition du témoin, trois SHAs retrouvés. Depuis, `backup.go`/garde-fous et déroulé du remplacement/repli ont changé. Inspection F3 et doubles C-121 ne prouvent pas le nouveau remplacement réel. | **C-145**. Conserver l’acquis d’archivage comme tel et prendre une nouvelle sauvegarde pour le scénario final. Restauration en dernier, accord explicite ciblé sur le remplacement de Forgejo, uniquement sur le cluster de test avec sauvegarde fraîche en `/tmp`. `--oui` est la confirmation applicative. Dépôt témoin disparu, données et SHAs retrouvés. Archive par défaut `.local/backups/forgejo-dump.zip` et SQL protégé hors essai. |
| `day0`, `--finalize` | Day-0 de cluster vierge et finalisation réellement joués sur `mca389-d3` à `60b4edb4`. Vérification de D3 à 3, clé oMLX fictive, alors que Go 10 avait vérifié à zéro sur `mca389-go-only`. Finalisation réelle P01–P04 à `40d3a77d` sur cluster déjà amorcé. Le parcours de création, la validation des entrées, la configuration, les credentials, le registre, les images et la convergence ont de nouveau changé. | Finalisation/réconciliation sur le cluster de test sans recréation dans MCA-91, après contrôle de prérequis, avec restitution des modifications temporaires. Un vrai cycle d’installation Go 10 sur cible dédiée prouve l’amorçage. Accord explicite pour tout `RECREATE_CLUSTER=1` sur une plateforme, une installation de logiciel, un cache protégé ou une destruction. L’utilisateur agit pour `/etc/hosts` et le jeton Woodpecker là où le plan le prévoit. |
| `day0 --resume-project`, `--reload-controller` | `--resume-project` a des preuves de contrat, aucun résultat réel de re-promotion du chemin retouché trouvé. `--reload-controller` a importé sur deux nœuds et réappliqué la Pause à `40d3a77d`. Depuis, attente du verdict M02 et rechargement/import, empreinte et contrôle de la plateforme M03 revus. | Preuves ciblées d’administration si l’on veut recevoir l’effet après correction. Projet jetable arrêté prêt à être re-promu, puis reload contrôlé sur plateforme d’essai, garder la Pause et restaurer l’état. Le redéploiement de test est autonome. Demande spécifique pour toute modification d’un cache protégé. |
| `day0 --renovate-preflight`, `--verify`, `--lan-check`, `platform diagnose` | F3 réel à `fc81fbad` en Pause. Préflight et retour d’état réussis mais pic non mesuré, seuil de sécurité couvert au banc. Les quatre chemins ont changé après F3, dont mesures/délai, vérification, hôtes et options de configuration du diagnostic. | **Vérification C-145 au départ/retour**. Rejouer Go et Bash sur le même état réel. Préflight séparé ciblé (Job temporaire, CronJob, ConfigMap, absence de Job résiduel, distinguer pic effectivement mesuré). Aucune autorisation destructrice pour la lecture et ce Job sur le cluster de test. |
| `setup`, `setup --check`, `script1` et variantes `--only controller`, `--delete-builder`, `day0 --init-clone [--cache-from …]` | Cache complet et initialisation du clone joués sur `mca389-d3` à `60b4edb4`, suivi d’un Day-0 direct. La séquence ne prouve pas l’installation intégrée `setup` sur Mac vierge. F3 a fait `setup --check` (13 étapes, sans écriture). Depuis les dernières preuves effectives, `owner.go`, `offline.go`, OCI et l’installation ont changé. | **Go 10** sur un dossier neuf nommé, avec accord pour les écritures sur cache et installations/outils, privilégier le cache jetable approuvé. `--delete-builder` supprime aussi son cache disque, accord ciblé si cette variante est jouée. Préparer `--init-clone` dans le dossier dédié avec clé factice ou gérée comme autorisé, jamais copier une clé réelle à la main. Aucun besoin de rejouer ces variantes sur le cluster C-145. |
| `day0 --destroy`/`--teardown`, `teardown [--purge-images]`, `reset platform\|all` | Désinstallation Go réelle de `mca389-d3` à `60b4edb4`. F3 a joué `teardown --check`; suppression effective, purge et reset restent couverts sur doubles après changements de `reset_teardown.go`, du gardien de propriétaire et du nettoyage hôte. Le reset de recette autonome est hors périmètre, sauf appel interne dans l’arrêt. | **Go 10** pour la désinstallation nominale, avec demande explicite portant sur le cluster jetable nommé, `CONFIRM_DESTROY=NOM` et confirmations propres aux modes. La variante purge supprime les images MCA du moteur. `reset platform\|all`, `--destroy`, suppression de PVC et cluster ne se jouent pas sans demande explicite. |
| `day0 --reinstall-infra-repo`, `--governance-align` | Réinstallation du dépôt et alignement retouchés depuis les preuves antérieures. Le premier supprime et recrée le dépôt Forgejo `infra-gitops`, le second porte cache local, tunnel, publication, convergence et retour sur erreur. `--cache-from ALIAS:…` refusé au banc (G01), le local reste dans le périmètre. | Recréation du dépôt au banc, sauf demande explicite ciblant la perte de son historique sur une plateforme jetable (`CONFIRM_REINSTALL_INFRA=NOM`). Un alignement réel doit préciser les écritures autorisées, dont un éventuel cache protégé. La PR réversible d’administration et son retour arrière Go 10 sont déjà reçus à `323abbbc`. Ils ne constituent pas une preuve de l’alignement modifié ni de l’effacement d’historique. |
| `day0 --governance-admin-baseline`, `--governance-admin-revert-pr`, `--governance-admin-guard`, `--governance-prove`, `--governance-prove-protection` | Couverture C-115 et F1 au banc depuis modifications du chemin de gouvernance. Lecture F3 de `--governance-admin-check` séparée. `baseline` écrit la référence locale de la paire, `revert-pr`/le `guard` actif peuvent publier ou réutiliser une PR, `prove` et `prove-protection` effectuent des écritures de preuve. | Ces commandes ne figurent pas dans C-145 nominal. Une preuve réelle isolée suppose les plateformes/dossiers de test autorisés et des écritures temporaires précisément circonscrites. Une PR de test réversible est autonome dans MCA-91, mais aucune fusion/suppression de travail réel ou modification d'une autre plateforme sans l’accord applicable. Le refus de relais depuis le slave local reste acquis par H162 option A. |
| `day0 --update-hosts`, `reprise-ips`, `--trim-nodes` | Gestion de l’IP et des hosts historiquement exercée au démarrage et install; chemin dévolu aux hôtes retouché. `--trim-nodes` a réellement libéré l’espace sur 2 nœuds à `261b9ca0` mais profil, mesures et nettoyage ont changé depuis. F3 a exclu ces commandes à effet. | Variante hosts privée jetable possible selon le parcours. Pour `/etc/hosts` système, geste de l’utilisateur avec mot de passe, commande exacte selon le candidat et la cible. `--trim-nodes` lance un pod de debug privilégié, exécute `fstrim` et retire les pods de debug. Hors C-145 comme commande autonome, à réserver à un test ciblé; aucune suppression d'instantanés du Mac ou modification hôte. |
| `platform fleet ensure-started`, `fleet restore` | Seul `fleet status --json --local-only` réel à `40d3a77d`, `action=none`. Démarrage/restitution couverts par doubles C-146. `platformfleet.go` a encore changé après `fc81fbad`. | Hors C-145 nominal. Vérifier la disponibilité des seules plateformes autorisées avant un essai d’effet et les états de départ/retour. Éviter de démarrer ou d’arrêter des plateformes hors périmètre. |
| `console`, `console --installer`, `--verifier`, `check-all`, `llm-preflight` | Contrats console sous PTY C-070–079, `--verifier` réel F3. La procédure CLI Go `--installer` vérifie le kit et n’installe pas le venv Python. Check-all réel F2/F4 sur `fc81fbad`, contrôle du candidat exact à refaire en fin de ticket. Préflight LLM réel dans Go 10, logique des workers stable depuis ; câblage/qualification des images Day-0 à vérifier au passage. | Assurer que les opérations C-145 passent par leurs consoles nominales en séquence. La décision 32 écarte leur usage simultané. Mode Tests exclu, lecture de son état conservée selon le périmètre du contrat. |

### Bilan des passages du 1er décembre

| Preuve | Résultat et portée sur le candidat `df1bfaef` (suite de `0f00e400`, `17118d39` et `5e9a95ec`) |
|---|---|
| Effet réel sur le dernier SHA | Ajout Bash de demo-vuln avec pipeline neuf, retrait Go complet et vérification finale Go et Bash. Statut Forgejo/Woodpecker avec adresse Mac périmée. Refus de la reprise du projet non arrêté dans les deux versions. Après correction des hôtes sur le Mac et accord sur le remplacement, sauvegarde Bash puis restauration Go, disparition du témoin et reprise du service. |
| Effet réel sur un chemin conservé | Arrêts/démarrages et passages Production/Pause croisés à `2c004dd6`. Préflight Renovate, recharge du contrôleur, réconciliation, finalisation et ajout Go suivi du retrait Bash à `017e8c67`. Le dernier diff porte sur le routage Git du retrait et les clients HTTP de statut. Le changement de ce retrait a donné lieu à un nouveau passage réel. Le parcours du contrôleur hors réseau du Mac comme le préflight Renovate gardent leurs journaux du SHA où ils ont été joués. |
| Autres preuves conservées | Contrôle LAN et diagnostic autonome à `2c004dd6`. Reconstruction effective du cache de coexistence sur deux copies privées à `017e8c67`. Sauvegarde/inspection à `fc81fbad`. Les preuves historiques des commandes de lecture et les périmètres partiels figurent au catalogue. |
| Effet réel M02 prouvé sur `5e9a95ec` | Après passage à Renovate `44.264.1` (OSV sans NeDB prouvé en réel à `17118d39`) et ajout de `read:organization` au jeton Renovate (`5e9a95ec`), la tentative 11 de F3-M02 a rendu `EXIT=0` avec les 6 preuves ordonnées : ajout Bash, PR 1 `ini` bloquée par quota local, retour arrière effectif (`replicas=0`), reprise Go `day0 --resume-project`, même PR 1 repromue au même digest (`sha256:02caf8985c14...`) avec pod prêt `demo-vuln-7ccd4bf7f9-vj86x`, puis retrait Go complet et restitution exacte des PR de `demo-app` par rapport au relevé initial de la tentative 11. Les PR de sécurité nº 5 et nº 6 ouvertes par Renovate `44.264.1` ont été conservées comme état normal. |
| Autres variantes couvertes au banc | Publication complète P07 avec fusion dans infra-gitops, réinstallation de ce dépôt, installation/désinstallation sur cible vierge, variantes de purge, d’administration et de flotte dans les conditions du relevé ci-dessus. L'import OCI Linux AMD64 et Mac ARM64 est éprouvé indépendamment de la recréation du dépôt. |
| Contrôles complets sur `df1bfaef` | Tous verts (`EXIT=0`) : `go vet`, `go test -p=1 -race` (27 paquets ok), `golangci-lint` (`0 issues.`), `mca-check --all` isolé sans Python (`PY_COUNT=0`, `PYTHON_DENIAL_EXIT=71`, `TOUS LES CONTRÔLES SONT VERTS`), `contracts-go` (`143 passed`, `33 skipped`, `0 failed`), `contracts-python` (`120 passed`, `56 skipped`, `0 failed`), `bin/check_all.sh` complet (52 scripts Bash `ok`, 28/28 contrôles `OK` dont `test_day0_generation.sh`, `Ran 2072 tests` `OK (skipped=2)`, `Ran 408 tests` `OK`, `TOUS LES CONTRÔLES SONT VERTS`), `MANIFEST.sha256` et 54 binaires Go vérifiés (`vcs.revision=df1bfaefae89461143403c0ad426127bda612d97`, `vcs.modified=false`). Preuve réelle M02 conservée sur `5e9a95ec` sans rejeu (MCA-350 : correctif limité à `ensure_token()` dans `bin/mca-init-day0-kiac_mca.sh`, zéro changement Go). |

## Commandes sorties du périmètre

Les 53 premières ne servent qu'à la partie « Tests » (décision 24, `tests-perimeter.md` §1) : MCA-404 les reprend. La version Go ne les livre pas ; une entrée Go qui reçoit l'une d'elles répond par l'usage, code 2, et le dit.

| Commande (catalogue) | Ligne de commande | Contrat d'origine |
|---|---|---|
| `remise-a-zero-recette` | `bin/reset_mca.sh acceptance\|platform` | C-122 |
| `recette-projet-liste` | `bin/acceptance_mca.sh project list\|add NAME\|remove NAME` | C-090 |
| `recette-projet-ajouter` | `bin/acceptance_mca.sh project list\|add NAME\|remove NAME` | C-090 |
| `recette-projet-retirer` | `bin/acceptance_mca.sh project list\|add NAME\|remove NAME` | C-090 |
| `recette-renovate-lancer` | `bin/acceptance_mca.sh renovate run` | C-123 |
| `recette-retenue-poser` | `bin/acceptance_mca.sh hold NOM set\|pipelines\|renovate\|approve\|open GATE\|release\|status` | C-123 |
| `recette-retenue-pipelines` | `bin/acceptance_mca.sh hold NOM set\|pipelines\|renovate\|approve\|open GATE\|release\|status` | C-123 |
| `recette-retenue-renovate` | `bin/acceptance_mca.sh hold NOM set\|pipelines\|renovate\|approve\|open GATE\|release\|status` | C-123 |
| `recette-retenue-approuver` | `bin/acceptance_mca.sh hold NOM set\|pipelines\|renovate\|approve\|open GATE\|release\|status` | C-123 |
| `recette-retenue-ouvrir` | `bin/acceptance_mca.sh hold NOM set\|pipelines\|renovate\|approve\|open GATE\|release\|status` | C-123 |
| `recette-retenue-lever` | `bin/acceptance_mca.sh hold NOM set\|pipelines\|renovate\|approve\|open GATE\|release\|status` | C-123 |
| `recette-retenue-etat` | `bin/acceptance_mca.sh hold NOM set\|pipelines\|renovate\|approve\|open GATE\|release\|status` | C-123 |
| `recette-panne-on` | `bin/acceptance_mca.sh fault NOM on\|off · fault off --all` | C-123 |
| `recette-panne-off` | `bin/acceptance_mca.sh fault NOM on\|off · fault off --all` | C-123 |
| `recette-panne-off-tout` | `bin/acceptance_mca.sh fault NOM on\|off · fault off --all` | C-123 |
| `recette-panne-etat` | `bin/acceptance_mca.sh fault status` | C-123 |
| `recette-accelerer-on` | `bin/acceptance_mca.sh fast on\|off\|etat` | C-123 |
| `recette-accelerer-off` | `bin/acceptance_mca.sh fast on\|off\|etat` | C-123 |
| `recette-accelerer-etat` | `bin/acceptance_mca.sh fast on\|off\|etat` | C-123 |
| `recette-remise-a-zero` | `bin/acceptance_mca.sh reset` | C-122 |
| `recette-verifier-vierge` | `bin/acceptance_mca.sh check-clean [T0]` | C-122 |
| `recette-quitter` | `bin/acceptance_mca.sh quit` | C-122 |
| `tempo-presentation` | `bin/pace_mca.sh [on\|off\|etat]` | C-123 |
| `tempo-on` | `bin/pace_mca.sh [on\|off\|etat]` | C-123 |
| `tempo-off` | `bin/pace_mca.sh [on\|off\|etat]` | C-123 |
| `tempo-etat` | `bin/pace_mca.sh [on\|off\|etat]` | C-123 |
| `outils-agent` | `source code/mca/acceptance/outils_agent.sh` | question 23 |
| `console-recette-fil` | `bin/console_mca.sh recette quick-start --fil\|--json` | C-072, C-073 |
| `gitops-status` | `bin/acceptance_mca.sh gitops status [--json]` | C-092 |
| `gitops-prepare` | `bin/acceptance_mca.sh gitops prepare [--check]` | C-092 |
| `gitops-finish` | `bin/acceptance_mca.sh gitops finish` | C-092 |
| `gitops-fast-preflight` | `bin/acceptance_mca.sh gitops fast-preflight` | C-092 |
| `gitops-fast-pause` | `bin/acceptance_mca.sh gitops fast-pause` | C-092 |
| `gitops-remove` | `bin/acceptance_mca.sh gitops remove` | C-092 |
| `gitops-lan-status` | `bin/acceptance_mca.sh gitops-lan status [--peer NAME] [--json]` | C-095 |
| `gitops-lan-prepare-check` | `bin/acceptance_mca.sh gitops-lan prepare --check [--peer NAME] [--json]` | C-095 |
| `gitops-lan-check` | `bin/acceptance_mca.sh gitops-lan check [--peer NAME] [--json]` | C-095 |
| `gitops-lan-prepare` | `bin/acceptance_mca.sh gitops-lan prepare --master NAME [--peer NAME] [--json]` | C-095 |
| `gitops-lan-bootstrap-check` | `bin/acceptance_mca.sh gitops-lan bootstrap --check [--peer NAME] [--json]` | C-095, C-096 |
| `gitops-lan-bootstrap` | `bin/acceptance_mca.sh gitops-lan bootstrap --master NAME [--peer NAME] [--json]` | C-095, C-096 |
| `gitops-lan-prove` | `bin/acceptance_mca.sh gitops-lan prove [--peer NAME] [--json]` | C-095 |
| `gitops-lan-prove-protection` | `bin/acceptance_mca.sh gitops-lan prove-protection [--peer NAME] [--json]` | C-095 |
| `gitops-lan-finish` | `bin/acceptance_mca.sh gitops-lan finish --master NAME [--peer NAME] [--json]` | C-095 |
| `gitops-lan-fast-preflight` | `bin/acceptance_mca.sh gitops-lan fast-preflight --master NAME [--peer NAME] [--json]` | C-095 |
| `gitops-lan-fast-pause` | `bin/acceptance_mca.sh gitops-lan fast-pause --master NAME [--peer NAME] [--json]` | C-095 |
| `gitops-lan-admin-baseline` | `bin/acceptance_mca.sh gitops-lan admin-baseline --master NAME [--peer NAME] [--json]` | C-095 |
| `gitops-lan-admin-check` | `bin/acceptance_mca.sh gitops-lan admin-check --state STATE --master NAME [--peer NAME] [--json]` | C-095 |
| `gitops-lan-admin-revert-pr` | `bin/acceptance_mca.sh gitops-lan admin-revert-pr --master NAME [--peer NAME] [--json]` | C-095 |
| `gitops-lan-admin-guard` | `bin/acceptance_mca.sh gitops-lan admin-guard --master NAME [--peer NAME] [--json]` | C-095 |
| `gitops-lan-diagnose` | `bin/acceptance_mca.sh gitops-lan diagnose [--peer NAME]` | C-095 |
| `recette-ui-quickstart` | `bin/acceptance_mca.sh ui-quickstart` | C-098 |
| `recette-mcs-ui-preuve` | `bin/acceptance_mca.sh mcs-ui-proof` | C-099 |
| `recette-mcs-ui-preuve-check` | `bin/acceptance_mca.sh mcs-ui-proof --check` | C-099 |
| `controles-un-par-un` | `code/tests/test_*.sh, python3 -m unittest test_…` | — (question 19 : contrôles du code Python et Bash, qui disparaissent avec lui ; leur relais est `mca-check` et `go test`, C-136 et C-144) |

## Commandes et outils hors du catalogue de la console

Ces lignes sont documentées dans `docs/manuals/commands/all-commands.md` sans figurer dans `commandes.toml`. Elles se rattachent au périmètre selon la décision indiquée.

| Commande | Contrat | État historique hors catalogue à `347fe83` | Périmètre |
|---|---|---|---|
| `bin/acceptance_mca.sh project remove-declared NOM` (interne) | C-122 | présente | porté : appelé par `--remove-project` |
| `bin/acceptance_mca.sh fast off` (interne, pour un test Python en cours) | C-119 | délègue (`platform.go:618-619`) | porté : appelé par la Pause et Démarrer, sans commande publique en Go |
| `bin/acceptance_mca.sh reset` (interne, pour l'arrêt seulement) | C-119, C-122 | délègue (`platform.go:751-752`) | porté sans commande publique en Go (décision 27.1) ; la commande `recette-remise-a-zero` reste sortie |
| `bin/acceptance_mca.sh scheduled-end SECONDES` (interne) | C-119 | absente | sorti (décision 24) |
| `bin/acceptance_mca.sh public-replay N SHA ADRESSE` (interne, MCA-401) | C-149 | absente | sorti (décision 24) |
| `bin/switch_mca.sh mcs\|lan [--check]` | C-150 | absente | sorti (décision 24) |
| `bin/acceptance_mca.sh ui-activate-ci`, `ui-candidate`, `ui-governance` (banc `clone-mca62`) | C-097, C-100 | absente | sortis (question 22, close par la décision 24) |
| `code/mca/tools/governance_scenario.sh`, `code/mca/tools/bench_check.sh`, `source code/mca/acceptance/outils_agent.sh` | — | absente | sortis (question 23, close par la décision 24) |
| `code/mca/console/tools/generer_api_textual.py` et `code/mca/console/api-textual.md` | C-080 | sans objet | propres à Textual : hors parité Go (`design.md`, « Ce qui est retenu sans question ») |
