# Parité hors lot : relecture des 45 commandes déjà reçues — MCA-389, lot F0

Relecture en lecture seule, commande par commande, de la référence Bash/Python face au code Go, pour les 45 commandes marquées « Preuve acquise sur `60b4edb4` » dans `commands.md` et pour les neuf familles de `--verify` portées avant le dernier lot (`plan.md`, « Clôture »).

- **Relecteur** : Claude (Fable 5.2), seul, sans sous-agent.
- **Référence** : `origin/main` à `a2c38739` (`bin/`, `code/mca/`, `code/forgejo_restore.py`).
- **Go** : `origin/mca-389-tube-migration` à `0d6d5c5095229fdf04a8c73799b6eb98975d76a6` (`code/cmd/`, `code/internal/`).
- **Méthode** : lecture par `git show` et `git archive` depuis un clone personnel dans `/tmp`. Aucun code exécuté, aucun cluster interrogé, aucun fichier de code modifié.
- **Règle de lecture** : un écart est un effet observable de la référence absent ou différent en Go. La rédaction peut différer si l'information est la même. Ne sont pas des écarts : le geste conseillé qui nomme un ancien script (décision 40.1), la bascule entre deux plateformes (décision 38.2), la partie « Tests » (décision 24), le choix d'une image Go dédiée à la place d'une image Python (lot C-bis).
- **Importance** : non jugée (règle de complétude, `table-parite.md` §1.7). Les écarts qui ne peuvent pas être portés sans nouvel arbitrage sont repris dans la dernière section.
- **Lot F0-bis** (fin de la relecture) : Claude (Opus 5.5), seul, sans sous-agent ; même méthode ; Go toujours à `0d6d5c50` ; référence `origin/main` à `075f6582`, dont `bin/`, `code/` et `config/` sont identiques à `a2c38739`. Les écarts trouvés en F0-bis sont numérotés à partir de H145 ; les sections complétées le disent par « Relu en F0-bis ».

Chaque section donne la référence lue, le code Go lu, puis le verdict : « conforme » ou la liste des écarts `Hnn`. Les chemins Go sont relatifs à `code/`.

Suite de F0-bis par Codex (GPT-6), seul. Référence `origin/main` à `7ae32046`, arbres `bin`, `code` et `config` identiques à `a2c38739`. Go figé à `0d6d5c50`. Les constats à partir de H180 viennent de la lecture des sources. Accord de l’utilisateur : « J’autorise la fin du lot F0-bis de la clôture d’MCA-389 : terminer la relecture en lecture seule et compléter issues/present/0389/parite-hors-lot.md sur main. »

## Index des 45 commandes et des neuf familles

« Relue » indique que les deux versions ont été comparées aux emplacements cités dans la section. Les écarts du socle et des points communs s'ajoutent à ceux de la colonne.

| # | Commande | Section | Relecture | Écarts propres |
|---:|---|---|---|---|
| 1 | `script1` | `script1`… | relue (F0-bis) | H134 à H138, H219 à H222, H226 |
| 2 | `script1-controller` | `script1`… | relue (F0-bis) | H134 à H138, H222 à H225 |
| 3 | `script1-delete-builder` | `script1`… | relue (F0-bis) | H138, écarts du cache complet |
| 4 | `day0-remove-project` | `day0-remove-project` | relue (F0-bis) | H81 à H83, H197 à H204 |
| 5 | `day0-trim-nodes` | `day0-trim-nodes` | relue | H79, H80 |
| 6 | `day0-reinstall-infra-repo` | `day0-reinstall-infra-repo` | relue (F0-bis) | H84 à H87, H247 à H249 |
| 7 | `day0-init-clone` | `day0-init-clone` | relue | H88 à H90 |
| 8 | `day0-platforms-check` | `day0-platforms-check` | relue | H91 à H94 |
| 9 | `day0-governance-status` | `day0-governance-status` et `-check` | relue (F0-bis) | H96 à H98, H211 à H216 |
| 10 | `day0-governance-check` | `day0-governance-status` et `-check` | relue (F0-bis) | H95 à H98, H211 à H216 |
| 11 | `day0-governance-sonar-status` | `day0-governance-sonar-status` | relue (F0-bis) | H143, H144, H211, H215, H216 |
| 12 | `day0-governance-admin-baseline` | `day0-governance-admin-…` | relue (F0-bis) | H145 à H160 |
| 13 | `day0-governance-admin-check` | `day0-governance-admin-…` | relue (F0-bis) | H146 à H160 |
| 14 | `day0-governance-admin-revert-pr` | `day0-governance-admin-…` | relue (F0-bis) | H146 à H160 |
| 15 | `day0-governance-admin-guard` | `day0-governance-admin-…` | relue (F0-bis) | H145 à H160 |
| 16 | `day0-governance-diff` | `day0-governance-admin-…` | relue (F0-bis) | H161 |
| 17 | `day0-governance-prove` | `day0-governance-admin-…` | relue (F0-bis) | H154, H162 à H165 |
| 18 | `day0-governance-prove-protection` | `day0-governance-admin-…` | relue (F0-bis) | H154, H162, H163, H166 à H170 |
| 19 | `day0-lan-check` | `day0-lan-check` | relue | H71 à H78 |
| 20 | `day0-update-hosts` | `day0-update-hosts` | relue | H65 à H70 |
| 21 | `day0-destroy` | `day0-destroy` | relue | H60 à H64 |
| 22 | `reprise-ips` | `reprise-ips` | relue | H55, H56 |
| 23 | `dump` | `dump` | relue | H05 à H08 |
| 24 | `restore` | `restore` | relue | H09 à H16 |
| 25 | `teardown` | `teardown`… | relue (F0-bis) | H122, H125, H205 à H210 |
| 26 | `teardown-purge-images` | `teardown`… | relue (F0-bis) | H122, H125, H126, H205 à H210 |
| 27 | `teardown-check` | `teardown`… | relue | H122 à H124 |
| 28 | `setup` | `setup` et `setup-check` | relue (F0-bis), étapes 1 à 7 sans équivalent Go | H127 à H129, H131 à H133, H176 à H179 |
| 29 | `setup-check` | `setup` et `setup-check` | relue (F0-bis) | H128, H130, H176 à H179 |
| 30 | `remise-a-zero-plateforme` | `remise-a-zero-plateforme` | relue | conforme en propre |
| 31 | `recette-etat` | `recette-etat` et `etat-format` | relue (F0-bis) | H171 à H173 |
| 32 | `plateforme-etat` | `plateforme-etat` | relue (F0-bis) | H22 à H24, H211 à H218 |
| 33 | `plateforme-pause` | `plateforme-pause` | relue (F0-bis) | H180 à H183 |
| 34 | `plateforme-production` | `plateforme-production` | relue | H25 à H29 |
| 35 | `plateforme-demarrer` | `plateforme-demarrer` | relue | H42 à H54 |
| 36 | `plateforme-arreter` | `plateforme-arreter`… | relue (F0-bis) | H30 à H39, H180 à H196 |
| 37 | `plateforme-arreter-remettre-a-zero` | `plateforme-arreter`… | relue (F0-bis) | H30 à H39, H180 à H196 |
| 38 | `plateforme-forcer-arret` | `plateforme-forcer-arret` | relue | H40, H41 |
| 39 | `etat-format` | `recette-etat` et `etat-format` | relue (F0-bis) | conforme |
| 40 | `check-all` | `check-all` | relue (lanceur) | H139 à H141 |
| 41 | `llm-preflight` | `llm-preflight` | relue | conforme |
| 42 | `forgejo-restore-moteur` | `forgejo-restore-moteur` | relue | conforme |
| 43 | `console` | `console`… | relue hors Tests (F0-bis) | H227 à H246 |
| 44 | `console-installer` | `console`… | relue (lanceur) | aucun |
| 45 | `console-verifier` | `console`… | relue (lanceur) | aucun |

| Famille de `--verify` | Relecture | Écarts propres |
|---|---|---|
| 1. ApplicationSets | relue | H103 |
| 2. Protection du dépôt d'infra | relue | H104 |
| 3. Protection des projets | relue | H105, H106 |
| 4. Exploitation courante | relue (F0-bis) | H107 à H113, H250 à H252 |
| 5. Gouvernance | relue | conforme |
| 6. Tirage du registre | relue (F0-bis) | H114 à H116, H174, H175 |
| 7. Isolation réseau | relue | H117, H118 |
| 8. Préflight oMLX | relue | H119 |
| 9. Santé de la production | relue | H120, H121 |

## Socle commun — identité du dossier, propriété de la plateforme, confirmation

Ce socle est chargé par presque toutes les commandes. Ses écarts valent pour chacune d'elles ; les sections suivantes y renvoient.

- **Référence lue** : `code/mca/tools/platform_folder.sh:1-304` (`platform_folder_load`, `platform_owner_check`, `platform_owner_guard`, `platform_owner_reserve`, `platform_owner_publish`, `platform_owner_adopt`).
- **Go lu** : `internal/platform/ops/owner.go:1-533`, `internal/platform/ops/common.go:36-128` et `:281-313`.

Écarts :

1. **H01 — vérification des plateformes existantes sans contexte kubectl.** Référence : `platform_folder.sh:220-227`. Quand le contexte n'existe pas et que `kiac` est installé, un échec de `kiac get clusters` refuse la commande : « impossible de vérifier les plateformes existantes », code 2. Go : `ops/owner.go:409-418` ignore l'échec et autorise. Cas : installation ou mutation depuis un dossier sans contexte, `kiac` présent mais muet.
2. **H02 — ordre des gardes au démarrage sans reçu ni API.** Référence : `platform_folder.sh:203-216` contrôle d'abord qu'aucune autre plateforme `mca-*` n'existe sur le Mac (refus « autre plateforme MCA sur ce Mac (…) »), puis seulement accepte `MCA_ADOPT_START`. Go : `ops/owner.go:389-405` accepte `MCA_ADOPT_START` avant ce contrôle. Cas : adoption d'une plateforme arrêtée alors qu'une autre plateforme MCA existe sur le Mac.
3. **H03 — confirmation sans terminal.** Référence : les questions exigent un terminal (`[ -t 0 ]` : `bin/restore.sh:107`, `bin/platform_mca.sh:316`) et refusent sinon. Go : `ops/common.go:292-313` ne refuse que si l'entrée est vide, `/dev/null` ou absente ; une entrée redirigée depuis un fichier non vide est lue comme une réponse. Cas : `restore < fichier` où le fichier contient `RESTAURER` : la référence refuse, Go restaure.
4. **H04 — `fast.env` évalué par le shell.** Référence : `platform_folder.sh:50-56` exécute `.local/fast.env` dans un sous-shell (toute expansion du shell y est résolue). Go : `ops/common.go:72-114` lit des lignes `CLÉ=valeur` et ne résout que `$HOME`. Cas : un `fast.env` écrit à la main avec une autre variable ou une substitution dans l'une des sept valeurs d'identité. Les `fast.env` écrits par `--init-clone` de la référence portent des valeurs littérales protégées par `printf %q` : seul un chemin contenant un espace ou un caractère spécial déclenche l'écart (voir H88).

## `dump` — `bin/dump.sh [FICHIER.zip]`

- **Référence lue** : `bin/dump.sh:1-50`.
- **Go lu** : `internal/platform/ops/backup.go:27-32`, `:41-200`, `:805-817`.

Écarts :

1. **H05 — intégrité de l'archive.** Référence : `dump.sh:45`, `unzip -tq` relit et contrôle chaque entrée avant de remplacer l'ancienne sauvegarde. Go : `backup.go:48-57` ouvre seulement le répertoire central (`zip.OpenReader`), sans relire les entrées. Cas : archive rapatriée tronquée ou corrompue dont le répertoire central reste lisible ; Go remplace l'ancienne sauvegarde par une archive inutilisable.
2. **H06 — aide.** Référence : `dump.sh:2-5` dit que Forgejo reste en service, que la sauvegarde contient des secrets et que l'ancienne n'est remplacée qu'une fois la nouvelle vérifiée. Go : `backup.go:27-32` ne donne que la syntaxe. Cas : `dump --help`.
3. **H07 — arguments au-delà du premier.** Référence : `dump.sh:18-19` ne lit que le premier argument. Go : `backup.go:116-127` les parcourt tous : un second argument commençant par `-` est refusé, et de deux fichiers c'est le dernier qui est retenu. Cas : `dump a.zip b.zip`.
4. **H08 — dossier créé avant le refus.** Référence : `dump.sh:27-28` crée `.local/backups` après le démarrage et le contrôle de propriété. Go : `backup.go:128-131` le crée avant. Cas : commande refusée (plateforme d'un autre dossier) : Go laisse un dossier créé.

## `restore` — `bin/restore.sh [FICHIER.zip] [--oui]`

- **Référence lue** : `bin/restore.sh:1-224`, `bin/dump.sh:1-50` (sauvegarde de sécurité).
- **Go lu** : `internal/platform/ops/backup.go:34-39`, `:202-803`.

Socle : H03 s'applique à la question « Tapez RESTAURER ».

Écarts :

1. **H09 — aperçu de l'effet sur la production.** Référence : `restore.sh:74-103`. Pour chaque application du dépôt de déploiement, comparaison de la version et du nombre de réplicas entre la sauvegarde et l'état actuel ; lignes « ⚠ APP : en production aujourd'hui … → après restauration … », explication « Argo CD suit le dépôt de déploiement restauré… (une faille corrigée depuis peut revenir…) », ou « production : aucune application ne change de version », ou « ⚠ dépôt de déploiement … absent de la sauvegarde : effet sur la production inconnu ». Rappel final `restore.sh:221` : « Productions qui vont revenir à la version de la sauvegarde ». Go : absent (`backup.go:500-526` n'affiche que les dépôts). Cas : toute restauration ; l'administrateur confirme sans savoir quelles productions reculent.
2. **H10 — intégrité de l'archive avant de toucher au cluster.** Référence : `restore.sh:43`, `unzip -tq`. Go : `backup.go:48-57`, répertoire central seul. Cas : archive corrompue ; la référence refuse à l'étape 1, Go ne le découvre qu'une fois Forgejo arrêté, dans le pod d'aide.
3. **H11 — message de reprise après interruption.** Référence : `restore.sh:121-134`. Toute sortie en erreur pendant l'arrêt, l'échange ou le redémarrage (y compris Ctrl-C) affiche « ⚠ Restauration interrompue (étape : …) », le chemin de la sauvegarde de sécurité, la commande `kubectl … delete pod forgejo-restauration` et la commande `kubectl … scale deploy/forgejo --replicas=1`. Go : absent ; certaines sorties d'erreur citent la sauvegarde de sécurité (`backup.go:648`, `:658-660`, `:675`), aucune ne donne l'étape ni les deux commandes, et une interruption par signal n'affiche rien.
4. **H12 — commande de reprise des crochets git.** Référence : `restore.sh:210-211` affiche la commande `kubectl … exec deploy/forgejo -- forgejo admin regenerate hooks …`. Go : `backup.go:725-728` affiche seulement « régénération des crochets git impossible ».
5. **H13 — conseil après un retour arrière sans redémarrage.** Référence : `restore.sh:205`, « voir kubectl --context … get pods ». Go : `backup.go:716-718`, sans ce geste.
6. **H14 — aide.** Référence : `restore.sh:2-8` (déroulé en cinq temps, retour arrière automatique, indisponibilité de Forgejo, sauvegarde de la même installation). Go : `backup.go:34-39`, syntaxe seule.
7. **H15 — durée d'indisponibilité annoncée.** Référence : `restore.sh:104`, « (quelques minutes) ». Go : `backup.go:526`, sans durée.
8. **H16 — date de la sauvegarde (à confirmer par un essai).** Référence : `restore.sh:46-47` lit la date de l'export SQL par `unzip -l`, donc à l'heure locale du Mac. Go : `backup.go:63-69` formate `Modified` de l'entrée, dans le fuseau porté par l'archive. Cas : archive écrite par un pod en UTC et lue sur un Mac dans un autre fuseau ; l'heure affichée et demandée en confirmation peut différer. Non vérifiable à la lecture.

Non retenu : l'image du pod d'aide (image Go dédiée au lieu de celle du contrôleur, `backup.go:212-261`) et le contrôle de sa présence sur les nœuds sont des choix du lot C-bis.

## `forgejo-restore-moteur` — `python3 code/forgejo_restore.py …`

- **Référence lue** : `code/forgejo_restore.py:1-230`.
- **Go lu** : `cmd/mca-restore/main.go:1-193`, `internal/restore/restore.go:1-561`.

Verdict : **conforme**. Mêmes quatre actions, mêmes contrôles (chemins refusés, base reconstruite, intégrité, lignes par table), mêmes dossiers de travail, mêmes droits conservés, mêmes messages `ÉCHEC : …`, mêmes sorties JSON et mêmes codes.

## États de la plateforme — points communs à `status`, `pause`, `production`, `start`, `stop`, `stop-and-reset`, `force-stop`

- **Référence lue** : `bin/platform_mca.sh:1-721` ; fonctions d'appui `bin/mca-init-day0-kiac_mca.sh:352-520` (`jalon`, `plateforme_etat_*`, `plateforme_pause_api`, `rien_d_arrete`, `deja_demarree`, `plateforme_assurer_demarree`) et `bin/acceptance_mca.sh:521-532`, `:709-765` (`need_cluster`, `renovate_jobs_actifs`, `renovate_arreter_passage`, `renovate_reprendre`).
- **Go lu** : `internal/platform/ops/platform.go:1-1385`, `internal/platform/drivers/mac_kiac.go:83-100` et `:200-292`.

Écarts communs :

1. **H17 — jalons de progression.** Référence : avec `MCA_JALONS=1`, chaque geste écrit ses lignes `::jalon:: ID texte` (`platform_mca.sh:228`, `:235`, `:240`, `:266`, `:274`, `:410`, `:417`, `:425`, `:454`, `:461`, `:555`, `:585`, `:601`, `:623`, `:667`). Go : aucun jalon dans `ops/platform.go` (le Day-0 Go en écrit, `day0/day0.go:260`). Cas : geste lancé par une console, qui affiche la progression à partir de ces lignes.
2. **H18 — aide.** Référence : `platform_mca.sh:2-26` décrit l'effet de chaque geste (ce que la Pause retient, refus de Production pendant un test, ce qu'Arrêter coupe et garde, `CONFIRM_PLATEFORME=1`, mot de passe du Mac au démarrage, absence de confirmation pour `pause` et `production`). Go : `platform.go:77-91`, une ligne par geste.
3. **H19 — démarrage automatique avant un geste.** Référence : `plateforme_assurer_demarree` (`mca-init-day0-kiac_mca.sh:490-520`) démarre dès que la plateforme n'est pas « déjà démarrée » : API muette, arrêt noté dans le fichier du Mac ou dans la ConfigMap (`replicas`, `selfheal`, `arretee_par`), nœud non prêt, démarrage inachevé. Il annonce la durée (« cluster arrêté : je le démarre (durée : …) — pour : … ») et, en cas d'échec, dit « démarrage impossible : la commande « … » n'a pas été lancée ». Go : `pause` et `production` ne démarrent que si l'API ne répond pas (`platform.go:613-617`, `:661-665`) ; `ensure-started` ne regarde que l'API et deux marques du fichier du Mac (`platform.go:1340-1351`), sans la ConfigMap ni les nœuds, sans durée annoncée et sans message d'échec propre. Cas : arrêt interrompu après la mise à zéro des services (état « SERVICES ARRÊTÉS », API vivante) : la référence remet tout en route avant d'agir, Go agit sur une plateforme à demi arrêtée.
4. **H20 — contrôles de `need_cluster`.** Référence : `acceptance_mca.sh:521-528`, avant `pause` et `production` : contexte présent (« contexte … introuvable : la plateforme n'est pas installée »), API vivante, jeton du contrôleur présent (« jeton du contrôleur introuvable … relancez --finalize »). Go : absents.
5. **H21 — état déduit quand la ConfigMap d'état manque.** Référence : `mca-init-day0-kiac_mca.sh:371-387` rend « pause (installation) » si le CronJob Renovate n'existe pas ou si aucun projet n'est validé. Go : `platform.go:171-189` n'a pas ces deux cas et rend « production ». Cas : plateforme en cours d'installation ou sans projet validé, ConfigMap d'état absente : `status` affiche EN PRODUCTION, `start` arrive en Production, `production` répond « déjà en production ».

## `plateforme-etat` — `bin/platform_mca.sh status [--json [--work]]`

- **Référence lue** : `bin/platform_mca.sh:84-215`.
- **Go lu** : `internal/platform/ops/platform.go:243-387`, `:495-607`.
**Relevés JSON relus en F0-bis.** `platform_mca.sh:148-188` et `mca-init-day0-kiac_mca.sh:2834-2844,2888-2920,3054-3083,3952-3987` face à `ops/platform.go:527-548`, `ops/status_governance.go:42-138` et `ops/lan_status.go:41-278`. Les deux abrègent les deux SHA à sept caractères, gardent les écarts et retards, prennent la date de la première erreur, gardent la raison pour INCONNU et évitent de démarrer le pair arrêté. Les deux inhibent les sondes récursives en portée LAN. Pour chaque autre Mac de la table, ils contrôlent la route, l’identité distante, la version et la branche main, avec les verdicts ÉCART, INTROUVABLE, SILENCIEUSE ou JOIGNABLE et les champs machine, voie, SSH ou commit selon le cas. La collecte sous-jacente porte H211 à H216 et H143.

1. **H217 — délais et API locale.** Bash vérifie à nouveau l’API avant le relevé local et limite chaque curl de gouvernance à 4 s (`:3975-3985`). Go réutilise la disponibilité précédente et impose 12 s pour la collecte entière, avec des curl de 10 s (`status_governance.go:120-135`). Si l’API tombe entre les lectures ou que plusieurs services sont lents, le bloc peut différer ou manquer.
2. **H218 — horodatage Argo CD illisible.** Bash applique `fromdateiso8601` à chaque date non nulle. Une erreur de conversion fait échouer le filtre et le relevé se replie sur null (`:3969-3986`). Go ignore la date invalide et conserve le relevé, avec la plus ancienne date analysable ou null (`status_governance.go:55-86`).

Socle : H21.

Écarts :

1. **H22 — place à rendre au Mac.** Référence : `platform_mca.sh:141-144` calcule `place_a_rendre_go` nœud par nœud (`phantom_gb`). Go : `platform.go:386` rend toujours 0. Cas : `status --json --work`, donc le panneau « Arrêter » de la console.
2. **H23 — travail en cours : passages de Renovate.** Référence : `acceptance_mca.sh:709-713`, tout Job dont le nom commence par `renovate`, ni terminé ni en échec. Go : `platform.go:332-347`, Jobs portant l'étiquette `app.kubernetes.io/name=renovate` et `status.active > 0`. Cas : Job créé à la main (`renovate-production-…`, `renovate-preflight`) sans cette étiquette, ou Job créé dont le pod n'est pas encore actif.
3. **H24 — arguments inconnus.** Référence : `platform_mca.sh:167-168` ignore tout argument autre que `--json` en premier et `--work` en second. Go : `platform.go:498-507` refuse, code 2, et accepte `--work` seul ou avant `--json`.

## `plateforme-pause` — `bin/platform_mca.sh pause`

- **Référence lue** : `bin/platform_mca.sh:217-245`.
- **Go lu** : `internal/platform/ops/platform.go:609-655`, `:199-241`.
**Fin de test relue en F0-bis.** Référence `bin/acceptance_mca.sh:241-280,332-364,1459-1497`, Go `internal/platform/ops/internal_reset.go:24-65,139-152,169-287`. Les deux versions posent l’état Pause avant de lever les retenues, demandent la Pause au contrôleur, suspendent Renovate même sans tempo mémorisé et rétablissent les huit variables depuis la sauvegarde. Socle H17, H19 à H21.

1. **H180 — retenues.** Pour chaque projet, Bash affiche les pipelines approuvés, retire sa clé et appelle la reprise conditionnelle de Renovate à la dernière clé. Go annonce le projet, ignore la réponse et efface la ConfigMap en une fois (`:1484-1497` contre `:169-177`). Une interruption entre deux projets laisse une autre liste de clés.
2. **H181 — contrats courants.** Avec tempo, Bash régénère la configuration depuis les contrats actuels et affiche le planning, la fenêtre de maintenance et la limite de PR (`:350-356`). Go réapplique la copie antérieure si elle existe (`:240-279`). Un ajout ou retrait de projet pendant le test est perdu dans la configuration restaurée.
3. **H182 — gouvernance.** Après restauration de l’environnement, Bash lève la dérogation `tempo` pour rendre la main à Argo CD (`:357-361`). Appel absent en Go (`:281-285`).
4. **H183 — succès du retour au mode normal.** Bash vérifie le rollout (300 s), attend la santé HTTP (120 s) et avertit si le mode accéléré persiste (`:275-280,360-363`). Go lance un redémarrage supplémentaire, attend 120 s, ignore les erreurs des écritures et du rollout, puis annonce le succès sans lire la santé (`:253-287`).

## `plateforme-production` — `bin/platform_mca.sh production`

- **Référence lue** : `bin/platform_mca.sh:247-292`, `bin/acceptance_mca.sh:751-765`.
- **Go lu** : `internal/platform/ops/platform.go:657-698`.

Socle : H17, H19, H20, H21.

Écarts :

1. **H25 — passage de Renovate déjà en cours.** Référence : `platform_mca.sh:276-286`. Si un passage tourne déjà : « un passage de Renovate est déjà en cours (…) : il tient lieu de premier passage », aucun Job créé (deux passages sur le même volume sont à éviter). Go : `platform.go:691-695` crée toujours un Job.
2. **H26 — Renovate laissé suspendu.** Référence : `renovate_reprendre` (`acceptance_mca.sh:751-765`) ne réactive pas le CronJob si une panne simulée ou une retenue est active, et le dit ; aucun Job n'est alors lancé (`platform_mca.sh:276`). Go : `platform.go:688-695` réactive et lance sans condition, sans message « Renovate réactivé ».
3. **H27 — erreurs à la levée de la Pause.** Référence : `platform_mca.sh:269`, « Pause levée avec des erreurs : … » d'après `.erreurs`. Go : `platform.go:676-683`, champ lu (`:219`) mais jamais affiché.
4. **H28 — cadence annoncée et échec du lancement.** Référence : `platform_mca.sh:283-284`, « …lancé tout de suite (…) ; ensuite, un passage tous les N min », et avertissement « passage de Renovate non lancé » si la création échoue. Go : `platform.go:692-695`, sans cadence, et silence si la création échoue.
5. **H29 — âge de la base de failles.** Référence : `platform_mca.sh:248-254`, `:287-290`, « La base de failles de Renovate a N h : elle est renouvelée au premier passage (si github.com répond) » au-delà de 12 h. Go : absent.

## `plateforme-arreter` et `plateforme-arreter-remettre-a-zero` — `bin/platform_mca.sh stop`, `stop-and-reset`

- **Référence lue** : `bin/platform_mca.sh:294-474`.
- **Go lu** : `internal/platform/ops/platform.go:700-940`, `internal/platform/drivers/mac_kiac.go:251-275`.
**Remise à zéro relue en F0-bis.** Chemin par défaut de `stop` en test et de `stop-and-reset` (`bin/platform_mca.sh:407-416`, `platform.go:837-856`). Les deux continuent l’arrêt en signalant une remise incomplète quand le traitement interne échoue. Le corps contrôle le jeton Woodpecker, confirme le retrait de l’enregistrement avant Forgejo, filtre les clés Sonar par projet et famille de PR, protège les projets réels, mémorise la durée et efface la marque de coupure en fin de succès. Les références Bash suivantes sont dans `bin/acceptance_mca.sh`, celles du Go dans `internal/platform/ops/internal_reset.go`. La fin du tempo ajoute H180 à H183.

1. **H184 — transaction.** Bash passe par le contrôle du propriétaire et la transaction GitOps de reset avec prérequis et corps (`:1299-1324`, `gitops.sh:431`). Le chemin normal Go appelle directement le corps local (`platform.go:843-849`). Le garde et la remise en état GitOps associés à cette transaction ne couvrent pas cet arrêt.
2. **H185 — réparation des pannes.** Bash lève les pannes avant les opérations puis à la fin (DNS, Sonar/Argo, egress oMLX, Renovate, quota de production, `:401-521,1320-1324,1360-1368`). Go supprime la ConfigMap de suivi après les nettoyages (`:761-763`). Le composant peut rester coupé et sa sauvegarde disparaître.
3. **H186 — choix des cibles.** Bash inventorie les projets ayant un dossier avec contrat et ne retire que ceux qui ont des traces (`:157-164,1344-1351`). Go ajoute tout nom marqué dans le YAML et traite chaque nom sans inventaire préalable (`:402-428,616-626`). Un marqueur isolé suffit à déclencher le retrait.
4. **H187 — contrat du projet.** Bash sauvegarde le fichier, traite l’entrée YAML sans marqueurs, contrôle la diminution d’un projet et restaure sur erreur (`:190-202`). Go réécrit les blocs marqués sans sauvegarde ni validation et ignore le résultat (`:481-511,710-720`). Sans marqueur de fin, il peut omettre le reste du fichier.
5. **H188 — retrait dans le cluster.** Bash réapplique le contrat et la configuration Renovate quand ils changent, redémarre le contrôleur, attend sa santé et la disparition du namespace par Argo CD (`:854-918`). Go patche les projets validés, demande l’oubli, supprime le namespace directement et ne recharge pas le contrat (`:660-720`). Les nombres de tâches et copies oubliées, les avertissements et le contrôle des traces par projet manquent.
6. **H189 — écritures GitOps.** Bash propage l’échec du clone ou de la poussée et restreint les previews du projet public au format prévu (`:835-851`). Go sélectionne tout dossier contenant le nom, traite un échec de commit comme un succès et poursuit après un échec de push (`:537-566,660-670`).
7. **H190 — demo-app.** Bash copie et contrôle le code de main, recrée le dépôt avec un seul commit, efface ses historiques et le réenregistre dans la chaîne en gardant sa production (`:1005-1045,1351`). Opération absente de la boucle Go (`:616-723`).
8. **H191 — autres historiques.** Bash inspecte infra-gitops, apps-gitops et le dépôt de valeurs, recrée ceux qui portent un historique avec leur contenu, visibilité, description, trailer d’origine et rétablissement des accès (`:1168-1235,1352-1356`). Go passe directement des projets de recette au nettoyage Sonar (`:716-738`).
9. **H192 — date et protection Sonar.** Bash prend l’heure Forgejo, avec repli sur le Mac, et lit les noms déclarés par parseur YAML (`:1098-1104,1149-1168`). Go prend l’heure locale augmentée d’une seconde et extrait les noms par expression régulière (`:431-456,589-592`). Une analyse de la seconde courante ou un projet déclaré avec commentaire en fin de ligne peut entrer dans la suppression.
10. **H193 — contrôle final.** Bash cumule les traces des dépôts, PR, issues, pipelines, fil d’activité, projets Sonar, tâches du contrôleur et traces par projet. Il donne le total ou la liste des dépôts vierges (`:1235-1263,1356-1358`). Go vérifie les anciennes analyses et la présence des dépôts de démonstration, puis s’arrête à la première trace (`:765-784`). Une tâche résiduelle seule laisse réussir la remise à zéro.
11. **H194 — preuves et comptes.** Bash répète la lecture des paquets après suppression, tient compte de `EVIDENCE_OWNER`, compte les versions et nomme les comptes supprimés ou refusés avec leur statut HTTP (`:974-1004`). Go lit la première page une fois pour le propriétaire du contrôleur et ignore les résultats des suppressions (`:738-760`). Plus de 50 versions peuvent laisser un reliquat.
12. **H195 — coordination Renovate.** Bash suspend les nouveaux passages, arrête le passage actif et gère la reprise à la sortie, y compris sur interruption (`:714-776,1342-1347,1364-1368`). Go ne fait que demander la suspension avant les suppressions (`:613-616`). Un passage déjà lancé peut encore écrire.
13. **H196 — information de progression.** Bash annonce la durée estimée ou mesurée précédemment, les projets absents ou retirés, les jalons, le périmètre conservé et la suite du Quick Start (`:1334-1380`). Go affiche le début et la fin avec quelques résultats individuels (`:603-794`), sans ce bilan ni l’estimation.

Socle : H03, H17.

Écarts :

1. **H30 — attente de l'arrêt des pods.** Référence : `platform_mca.sh:445-451`. Après chaque mise à zéro, attente (120 s au plus par service) que plus aucun pod ne tourne ; un service relancé par Argo CD est remis à zéro (« relancé par Argo CD pendant l'arrêt : remis à 0 ») ; avertissement si des pods tournent encore. Go : `platform.go:897-898` affiche « arrêté » aussitôt la commande `scale` envoyée, puis éteint les machines. Cas : tout arrêt ; Forgejo, SonarQube et leurs bases peuvent être coupés en cours d'écriture.
2. **H31 — mémoire des nombres d'instances.** Référence : `platform_mca.sh:443-444` enregistre `replicas` et `selfheal` dans la ConfigMap et le fichier du Mac avant chaque mise à zéro. Go : `platform.go:901-931` ne les enregistre qu'après toute la boucle. Cas : arrêt interrompu en cours de boucle ; au rejeu, le service déjà à zéro est mémorisé à 0 et ne sera pas remis en route par `start`.
3. **H32 — passage de Renovate en cours.** Référence : `platform_mca.sh:419`, `renovate_arreter_passage --avec-preflight` (`acceptance_mca.sh:714-742`) supprime le passage et l'essai à blanc en cours, avec ses messages. Go : absent.
4. **H33 — place rendue au Mac.** Référence : `platform_mca.sh:453-455`, `trim_nodes` avant l'extinction ; en cas d'échec, `place_non_rendue` dans le fichier du Mac (`:458`) et « Place non rendue : … au prochain démarrage » (`:471`). Go : absent.
5. **H34 — bilan mémoire et disque.** Référence : `platform_mca.sh:406`, `:467-470` mesure la mémoire des machines et la place libre avant et après, écrit `memoire_rendue_go` et `place_rendue_go` dans le fichier du Mac et affiche « mémoire rendue au Mac ≈ N Go, place libre … Go → … Go ». Go : `platform.go:937`, « plateforme arrêtée » seul ; `memoire_rendue_go`, que rend `status --json`, n'est plus jamais écrit.
6. **H35 — cluster qui ne répond pas encore.** Référence : `platform_mca.sh:396-404` attend jusqu'à 180 s (`PLATEFORME_ATTENTE_API_SECONDES`) en l'annonçant, avant de renoncer. Go : `platform.go:822-835` renonce aussitôt.
7. **H36 — plateforme non installée ou déjà arrêtée.** Référence : `platform_mca.sh:393`, « plateforme non installée : contexte … introuvable » ; `:398-399`, tunnel du réseau local fermé et « plateforme déjà arrêtée (depuis N s | d'après le fichier du Mac) ». Go : `platform.go:829-831`, « plateforme déjà arrêtée » dans les deux cas, sans durée ni source.
8. **H37 — texte de la confirmation.** Référence : `platform_mca.sh:373-379`. Trois lignes : ce que la remise à zéro efface et sa durée annoncée, ce qui est gardé ; pour Arrêter, le travail coupé, le test quitté d'abord, « Rien n'est effacé d'autre », « L'IA locale n'est pas touchée ». Go : `platform.go:785-791`, une ligne sans ces informations.
9. **H38 — avertissements et « À noter ».** Référence : avertissements « CronJob Renovate non suspendu » (`:418`), « réparation automatique de … non suspendue » (`:433`), « … absent : ignoré » (`:437`), « … non arrêté » (`:446`), « arrêt de … en échec » (`:463`), puis la liste finale « À noter : … » (`:472`). Go : aucun (`platform.go:858-899`, `mac_kiac.go:266-268`).
10. **H39 — marque de test coupé.** Référence : `platform_mca.sh:457-459` efface `test_coupe` de la ConfigMap à chaque arrêt sans échec de remise à zéro, et garde celle du fichier du Mac. Go : `platform.go:910-930` ne l'efface que si une remise à zéro a eu lieu, et l'efface alors aussi du fichier du Mac.

## `plateforme-forcer-arret` — `bin/platform_mca.sh force-stop`

- **Référence lue** : `bin/platform_mca.sh:677-690`.
- **Go lu** : `internal/platform/ops/platform.go:942-970`, `internal/platform/drivers/mac_kiac.go:277-291`.

Socle : H03.

Écarts :

1. **H40 — informations de la confirmation et du bilan.** Référence : `platform_mca.sh:678-679` (services avec données coupés comme par une coupure de courant, rien d'effacé, retour en Pause au prochain Démarrer) et `:688` (« place non rendue : elle le sera au prochain Arrêter »). Go : `platform.go:943-945`, `:967`, sans ces informations.
2. **H41 — échec d'extinction d'une machine.** Référence : `platform_mca.sh:683`, « arrêt de … en échec ». Go : `mac_kiac.go:283-285`, silence.

## `plateforme-demarrer` — `bin/platform_mca.sh start [--for-pause]`

- **Référence lue** : `bin/platform_mca.sh:476-675`, `bin/resume-and-update-kiac-ips.sh:1-148`.
- **Go lu** : `internal/platform/ops/platform.go:972-1338`, `internal/platform/drivers/mac_kiac.go:235-249`, `internal/platform/ops/hosts.go:128-190`.

Socle : H17, H21. L'option `--for-test` est hors périmètre (décision 24).

Écarts :

1. **H42 — reprise des machines.** Référence : `platform_mca.sh:586-587` lance toute la reprise (`resume-and-update-kiac-ips.sh`) : erreur de `kiac resume` tolérée si l'API répond, attente de l'API (6 essais), seconde reprise si « healthy inside the VM », rapport « Cause / Solution » en cas d'échec, attente de la passerelle, mise à jour des hôtes, attente des nœuds. Go : `platform.go:1098-1102` appelle `kiac resume cluster` seul (`mac_kiac.go:236-249`) et échoue dès que `kiac` rend une erreur ; la logique de reprise existe en Go (`ops/hosts.go:371-505`) mais `start` ne l'appelle pas.
2. **H43 — moteur `container` arrêté.** Référence : `platform_mca.sh:558-562` démarre le moteur avant d'interroger `kiac`. Go : `platform.go:1057-1061` interroge `kiac get clusters` d'abord (`mac_kiac.go:84-91`) et sort en « inventaire cluster indisponible » si `kiac` ne répond pas. Cas : démarrage après un redémarrage du Mac.
3. **H44 — attente de l'API et des nœuds.** Référence : `platform_mca.sh:594-595`, API attendue 300 s, nœuds prêts attendus 300 s (avertissement sinon). Go : aucune attente avant le contrôle de propriété (`platform.go:1104`) ni avant la remise en route des services.
4. **H45 — contrôle de fin : applications Argo CD.** Référence : `platform_mca.sh:498`, `:502-509`. Attente (240 s au plus) puis NO-GO « N application(s) Argo CD pas encore Synced/Healthy », ou avertissement si la plateforme est un slave dont le master est injoignable. Go : `platform.go:1280-1338`, aucun contrôle d'Argo CD.
5. **H46 — contrôle de fin : pods et IA locale.** Référence : `platform_mca.sh:521` (NO-GO « pod(s) encore Terminating ») et `:522-523` (« IA locale arrêtée : lancez oMLX ; les réparations attendront »). Go : absents.
6. **H47 — diagnostic après un échec.** Référence : `platform_mca.sh:528-541`. Tout démarrage en échec lance `diagnose` et réaffiche le rapport de reprise. Go : absent.
7. **H48 — retour en Production après une coupure.** Référence : `platform_mca.sh:646-649` appelle `commande_production` entière : messages de levée, passage de Renovate lancé ou reconnu, âge de la base de failles. Go : `platform.go:1198-1203` lève la Pause et réactive le CronJob, sans passage ni message (voir aussi H25 à H29).
8. **H49 — état d'arrivée lu dans le fichier du Mac.** Référence : `platform_mca.sh:620-634`, l'état vient de la ConfigMap seule (« jamais déduit ») ; sans elle, arrivée en Pause. Go : `platform.go:1150-1152` prend à défaut l'état du fichier du Mac. Cas : ConfigMap sans `etat` et fichier du Mac à `production` : Go arrive en Production.
9. **H50 — services remis en route.** Référence : `platform_mca.sh:608-610`, attente de `PLATEFORME_ATTENTE_PRETS_SECONDES` (600 s) par service, avertissements « … non remis en route », « … pas prêt après N s », « réparation automatique de … non rétablie » (`:613`), et liste finale « À noter : … » (`:672`). Go : `platform.go:1126-1135`, 120 s fixes, « prêt » affiché quel que soit le résultat, aucun avertissement ni liste.
10. **H51 — avertissements de l'arrivée en Pause.** Référence : `platform_mca.sh:638-640` (« fin du test en échec », « CronJob Renovate non suspendu », « Pause du contrôleur non posée : … pause »). Go : `platform.go:1180-1189`, résultats ignorés.
11. **H52 — durée annoncée et oMLX.** Référence : `platform_mca.sh:573` (« Démarrage : environ N min (dernière fois : …) ») et `:598` (`omlx_relancer_si_besoin`, oMLX relancé s'il n'écoute pas sur l'adresse des machines). Go : absents.
12. **H53 — hôtes privés en retard, sans terminal.** Référence : `platform_mca.sh:590-593` arrête le démarrage (« hôtes privés de la plateforme en retard ») si la reprise ne les a pas mis à jour. Go : `platform.go:1109-1113` les réécrit lui-même et ignore un échec.
13. **H54 — réseau local.** Référence : `platform_mca.sh:568`, `:596-597` rouvre le tunnel vers le master (`lan_tunnel_up`) et repose l'écouteur « lan » de Traefik (`lan_traefik_repose`) ; l'arrêt ferme le tunnel (`:398`, `:469`, `:687`). Go : absent de `internal/platform`. **À arbitrer** (dernière section).

## `reprise-ips` — `bin/resume-and-update-kiac-ips.sh`

- **Référence lue** : `bin/resume-and-update-kiac-ips.sh:1-148`.
- **Go lu** : `internal/platform/ops/hosts.go:128-506`.

Écarts :

1. **H55 — mise à jour de `/etc/hosts`.** Référence : `resume-and-update-kiac-ips.sh:130-134` appelle `--update-hosts` du Day-0 : explication, lignes retirées et ajoutées, commande exacte, puis mot de passe du Mac. Go : `hosts.go:476-480` écrit le fichier directement (`UpdateHostsFile`, `:140-190`) ; pour `/etc/hosts`, non inscriptible, il affiche « Autorisation locale manquante » et la commande à lancer, code 3, sans rien modifier. Cas : plateforme principale du Mac dont l'adresse a changé.
2. **H56 — nœuds non prêts.** Référence : `resume-and-update-kiac-ips.sh:137`, l'échec de l'attente des nœuds arrête la commande en erreur. Go : `hosts.go:486`, résultat ignoré, la commande finit à 0.

## Day-0 — points communs aux modes hors lot

- **Référence lue** : `bin/mca-init-day0-kiac_mca.sh:334-351` (`add_status`, `say`, `ok`, `warn`), `:490-536` (`plateforme_assurer_demarree`, `plateforme_assurer_pour_mode`), `:5436-5513` (`print_summary`, `print_verdict`), `:5759-6123` (programme principal).
- **Go lu** : `internal/platform/day0/day0.go:56-262`, `:575-598`.

Écarts communs :

1. **H57 — cluster arrêté démarré avant d'agir.** Référence : `mca-init-day0-kiac_mca.sh:5966` et `:521-536`. Les modes qui agissent (`--trim-nodes`, `--reinstall-infra-repo`, et ceux du dernier lot) démarrent d'abord un cluster arrêté, en l'annonçant. Go : aucun démarrage dans `internal/platform/day0` ; la commande échoue sur un cluster arrêté.
2. **H58 — résumé de fin.** Référence : `mca-init-day0-kiac_mca.sh:6121` et `:5436-5476`. Tout mode qui passe par le programme principal (`--trim-nodes`, `--reinstall-infra-repo`…) finit par le résumé : listes INSTALLÉ, CONFIGURÉ, TESTÉ, EN ATTENTE, ÉCHECS, adresses de Forgejo, Woodpecker et SonarQube, rappel de ce que le script ne teste pas, rappel des mots de passe par défaut (déjà prévu en F1.c). Go : `PrintSummary` n'est appelé que par l'installation, `--finalize` et la réconciliation (`day0.go:350-353`, `:542`).
3. **H59 — avertissement de lecture depuis un autre dossier.** Référence : `--governance-status`, `--governance-check`, `--governance-sonar-status` et `--lan-check` appellent `platform_owner_check read` (`mca-init-day0-kiac_mca.sh:5883`, `:5891`, `:5920`, `:5930`), qui affiche « Attention : plateforme installée depuis … ; lecture depuis … » (`platform_folder.sh:175-177`). Go : ces modes sont hors de la garde (`day0.go:240-242`) ; l'avertissement n'est jamais affiché.

## `day0-destroy` — `bin/mca-init-day0-kiac_mca.sh --destroy (--teardown)`

- **Référence lue** : `bin/mca-init-day0-kiac_mca.sh:5792-5857`, `:1371-1385` (`mac_hosts_retirer`).
- **Go lu** : `cmd/mca-platform/main.go:27-66`, `internal/platform/ops/reset_teardown.go:271-324`, `internal/platform/drivers/mac_kiac.go:293-325`, `internal/platform/day0/day0.go:575-598`.

`mca-platform day0 --destroy` est servi par `ops.RunDay0Destroy` (`main.go:28-30`), qui refuse de rien effacer si `kiac` ne répond pas ou si la suppression échoue, et qui enlève les machines par `container` quand `kiac` est absent. Socle : H03.

Écarts :

1. **H60 — second chemin sans garde.** Référence : un seul chemin, `mca-init-day0-kiac_mca.sh:5809-5845` (rien n'est effacé tant que le cluster existe). Go : dès que `--destroy` est accompagné d'un argument que `isDestroyOnly` ne connaît pas (`main.go:53-66`, par exemple `--platform macos-kiac`, valeur que le Day-0 accepte, `config.go:247-259`), la commande passe par `day0.runDestroy` (`day0.go:575-598`), qui lance `kiac delete cluster` sans lire son résultat puis efface contextes, jetons et fichier d'état dans tous les cas, sans contrôle du terminal. Cas : suppression en échec sur ce chemin : les machines virtuelles restent et leurs accès sont effacés (défaut corrigé dans la référence depuis MCA-313).
2. **H61 — moteur `container` arrêté.** Référence : `mca-init-day0-kiac_mca.sh:5809-5812` démarre le moteur avant d'interroger `kiac` (« Moteur container arrêté : démarrage... ») et s'arrête avec un diagnostic s'il ne démarre pas. Go : `mac_kiac.go:295-299` interroge `kiac` sans démarrer le moteur ; s'il ne répond pas, la désinstallation s'arrête. Cas : désinstallation après un redémarrage du Mac.
3. **H62 — lignes MCA de `/etc/hosts`.** Référence : `mca-init-day0-kiac_mca.sh:5849-5855` les retire avec le mot de passe du Mac, puis dit « Système remis à l'état originel sans laisser de trace » ou avertit qu'il en reste. Go : `reset_teardown.go:272-273` tente une écriture directe (sans `sudo`, voir H65), ignore l'échec, et affiche toujours « Cluster, contexte et état local nettoyés » (`:322`).
4. **H63 — ce qui est annoncé.** Référence : `mca-init-day0-kiac_mca.sh:5796-5797`, avertissement de ce qui est supprimé (dépôts, PR, issues, historique des pipelines, analyses, productions). Go : `reset_teardown.go:304-312`, question seule.
5. **H64 — autres effets.** Référence : tunnel du réseau local retiré (`:5804`), `.local/test-tmp` effacé (`:5848`), relecture de la liste de `kiac` après la suppression (`:5838-5841`), messages « Cluster … supprimé » ou « non trouvé (déjà supprimé) » (`:5842-5844`). Go : absents ; le code de sortie de `kiac delete cluster` fait seul foi (`mac_kiac.go:301-303`).
6. **H253 — entrées kubeconfig du cluster supprimé (relevé à la réception de F1-1, 2026-11-30).** Référence : `forget_context` (`mca-init-day0-kiac_mca.sh:630-640`), appelé à `:5846`, supprime les contextes `$CTX` et `$KIAC_CTX`, puis le cluster et l'utilisateur `$KIAC_CTX` du kubeconfig, et ne retire `current-context` que s'il désignait l'un des deux ; `:5847` efface ensuite `woodpecker-token.txt`, `sonar-token.txt` et le fichier d'état. Go à `d52dd013` : `MacKiacDriver.DeleteWithReport` (`drivers/mac_kiac.go`, fin de la fonction) ne supprime que les deux contextes ; le cluster et l'utilisateur `kiac-<cluster>`, certificat client compris, restent dans le kubeconfig. Jusqu'à `0d6d5c50`, la variante `--destroy --platform macos-kiac` passait par `day0.runDestroy`, qui appelait `day0.ForgetContext` (suppression complète) ; `76d90e1d` (H60) a retiré ce chemin, si bien que plus aucun chemin de `--destroy` ne supprime le cluster ni l'utilisateur. En outre, `cleanupClusterArtifacts` (`ops/reset_teardown.go`) efface `.local/secrets/woodpecker_token`, que la référence n'efface pas et qu'aucun programme n'écrit. Cas : `--destroy` confirmé ; ensuite `kubectl config get-clusters` et `kubectl config get-users` listent encore `kiac-<cluster>` en Go, plus en Bash.

## `day0-update-hosts` — `bin/mca-init-day0-kiac_mca.sh --update-hosts`

- **Référence lue** : `bin/mca-init-day0-kiac_mca.sh:5859-5878`, `:1284-1385`, `:689-692`.
- **Go lu** : `internal/platform/day0/hosts_lan.go:19-216`.

Écarts :

1. **H65 — mot de passe du Mac.** Référence : `mca-init-day0-kiac_mca.sh:1340-1344`. Sur un terminal, `sudo -p "Mot de passe administrateur du Mac…"` demande le mot de passe et applique. Go : `hosts_lan.go:195` n'appelle que `sudo -n` ; sans autorisation déjà en mémoire, la mise à jour de `/etc/hosts` échoue même dans un terminal. Voir aussi H55.
2. **H66 — explication avant la demande.** Référence : `mca-init-day0-kiac_mca.sh:1323-1339`. Encadré : pourquoi, adresse actuelle de chaque nom, lignes retirées et ajoutées, copie de sauvegarde, commande exacte lancée avec `sudo`. Go : absent.
3. **H67 — cluster absent.** Référence : `mca-init-day0-kiac_mca.sh:5868-5872`. Sans contexte, les lignes MCA sont retirées (« pas de cluster MCA ; les lignes MCA éventuelles sont retirées »). Go : `hosts_lan.go:206-216` cherche toujours la passerelle et sort en erreur.
4. **H68 — adresse interne prise pour celle de la passerelle.** Référence : `mca-init-day0-kiac_mca.sh:689-692` et `:5866`. Sans adresse de répartiteur, arrêt « adresse de la passerelle du cluster illisible … /etc/hosts non modifié ». Go : `hosts_lan.go:42-46` se rabat sur l'adresse interne du service (`clusterIP`), injoignable depuis le Mac, et l'écrit dans le fichier.
5. **H69 — codes et contrôle après écriture.** Référence : code 3 sans terminal, 1 en échec (`:1351-1369`), relecture après écriture (« ne mène toujours pas au cluster »). Go : code 1 dans tous les cas, sans relecture.
6. **H70 — démarrage inachevé.** Référence : `mca-init-day0-kiac_mca.sh:5873-5876`, « ⚠ démarrage inachevé : lancez … start pour le finir ». Go : absent.

## `day0-lan-check` — `bin/mca-init-day0-kiac_mca.sh --lan-check [--json]`

- **Référence lue** : `bin/mca-init-day0-kiac_mca.sh:5917-5925`, `:2831-3033`, `:1863-1882`.
- **Go lu** : `internal/platform/day0/hosts_lan.go:218-593`, `internal/platform/day0/config.go:773`.

Socle : H59.

Écarts :

1. **H71 — pare-feu du Mac.** Référence : `mca-init-day0-kiac_mca.sh:2870-2886`, appel `:3000`. Go : absent de `CollectLan`. Déjà prévu en F1.a.
2. **H72 — tunnel SSH.** Référence : `mca-init-day0-kiac_mca.sh:3001-3007`, constat « tunnel SSH » réussi (port ouvert) ou en attente (port fermé, journal cité). Go : absent.
3. **H73 — adresse du lien direct.** Référence : `mca-init-day0-kiac_mca.sh:2993-2999`, lecture par `<mac>.local:PORT`, réussie ou en échec. Go : absent.
4. **H74 — pair injoignable en SSH.** Référence : `mca-init-day0-kiac_mca.sh:2939`. Si un autre pair répond : information « machine non connectée » ; sinon en attente « aucun pair de la table joignable en SSH ». Go : `hosts_lan.go:575-578`, toujours en attente. Cas : trois Mac dans la table, un débranché : la référence rend GO, Go rend NO-GO.
5. **H75 — dossier distant absent ou incohérent.** Référence : `mca-init-day0-kiac_mca.sh:2902-2913`, `:2937-2938` distingue le dossier absent (en attente, ou échec si la forge répond) et l'identité incohérente (échec). Go : `hosts_lan.go:574-578`, tout échec de `ssh` est « en attente ».
6. **H76 — écouteur de Traefik.** Référence : `mca-init-day0-kiac_mca.sh:1876-1882`, l'argument exact `--entrypoints.lan.address=:PORT` est exigé. Go : `hosts_lan.go:307` accepte tout port et toute occurrence de `"lan"` dans le Deployment. Cas : écouteur posé sur un autre port.
7. **H77 — port invalide.** Référence : `mca-init-day0-kiac_mca.sh:2957-2958`, « MCA_LAN_PORT=« … » : un nombre de 30000 à 32767 est requis » sur la valeur telle qu'écrite. Go : `config.go:773` convertit d'abord la valeur en nombre, avec repli sur un port par défaut (`hosts_lan.go:312-315`). Cas : valeur non numérique.
8. **H78 — informations des constats.** Référence face à Go :
   - programme et numéro de processus à l'écoute (`:1867-1869`) ; Go : nom seul (`hosts_lan.go:344-354`) ;
   - port fermé : « kiac n'ajoute pas de port à un cluster existant : il faut le recréer, ce qui demande l'accord de l'utilisateur » (`:2965`) ; Go : absent (`:357`) ;
   - Mac introuvable : nom du Mac, « ni Bonjour ni Tailscale », « normal si vous travaillez sur un seul Mac » (`:2936`) ; Go : « Mac introuvable sur le réseau » (`:455`) ;
   - pair joignable : « main du dépôt d'infra à abc1234 » (`:2943-2945`) ; Go : absent (`:462`) ;
   - pair muet : trois causes possibles (`:2947`) ; Go : code HTTP seul (`:464`) ;
   - ressource absente : « valeur lanPort du dépôt privé platform-values » (`:2974`) ; Go : absent (`:395`) ;
   - refus conformes : liste de ce qui reçoit 404 (`:2989`) ; Go : « routes privées et publications refusées » (`:435`).

## `day0-trim-nodes` — `bin/mca-init-day0-kiac_mca.sh --trim-nodes`

- **Référence lue** : `bin/mca-init-day0-kiac_mca.sh:6052-6055`, `:1128-1184`.
- **Go lu** : `internal/platform/day0/ops_modes.go:313-381`.

Socle : H57, H58.

Écarts :

1. **H79 — mesures.** Référence : `mca-init-day0-kiac_mca.sh:1171-1180`. Par nœud : place allouée sur le Mac avant et après, place utilisée dans la machine ; à la fin : « espace libre sur le Mac : A Go → B Go ». Go : `ops_modes.go:337-362`, ligne de `fstrim` seule.
2. **H80 — instantanés Time Machine.** Référence : `mca-init-day0-kiac_mca.sh:1147-1153`, `:1181`, avertissement si des instantanés locaux peuvent retenir la place rendue, avec la commande de suppression. Go : absent.

## `day0-remove-project` — `bin/mca-init-day0-kiac_mca.sh --remove-project NOM`

- **Référence lue** : `bin/mca-init-day0-kiac_mca.sh:5737-5754`, `:5786-5789`.
- **Go lu** : `internal/platform/day0/ops_modes.go:96-283`.
**Retrait relu en F0-bis.** Référence `bin/acceptance_mca.sh:169-202,521-550,714-776,816-973,1046-1080,1769`. Go `internal/platform/day0/ops_modes.go:96-279`, `internal/acceptance/project/project.go:225-261,382-464,496-640,652-719,810-845,1032-1335`. Les deux gardent la confirmation interne et la protection de demo-app, retirent Woodpecker avant Forgejo avec relecture du 404, poussent le retrait de la base, de la production et des previews dans apps-gitops, retirent le nom des projets validés, effacent les clés Sonar NOM et NOM-prN et demandent l’oubli au contrôleur. Le verdict final nomme les traces restantes, y compris les services invérifiables.

1. **H197 — plateforme arrêtée.** Bash appelle le démarrage si nécessaire (`:529-534,818`). Le corps Go vérifie le contexte et tente de lire le jeton, sans démarrer les machines (`project.go:237-256,1134-1139`).
2. **H198 — suspension et reprise de Renovate.** Bash arrête le passage en cours, annonce le motif d’une suspension maintenue et avertit si la réactivation échoue (`:714-776`). Go lit la suspension initiale, la conserve si elle était posée, ne retire aucun Job et peut faire échouer le retrait sur une erreur de reprise (`project.go:579-640,1142-1151,1289-1296`).
3. **H199 — attente Sonar.** Bash utilise `RECETTE_SONAR_ATTENTE_SECONDES` ou 300 s (`:941-946`). Le Day-0 Go transmet 30 s par défaut et lit `RECETTE_ATTENTE_SECONDES` (`ops_modes.go:156-162,186`). Après une minute de redémarrage le résultat peut différer.
4. **H200 — publication du contrat local.** Bash écrit le retrait vérifié avant de recharger le contrôleur (`:190-202,859-897`). Go prépare une copie et publie le fichier par renommage après le verdict, en refusant une modification concurrente (`project.go:1080-1130,1244-1259,1327-1332`). Après un échec tardif le projet reste déclaré localement en Go.
5. **H201 — rechargement.** Bash régénère Renovate, applique le contrat et redémarre seulement en cas de changement. Il attend la santé jusqu’à 120 s (`:870-897`). Le Day-0 Go fournit toujours le rappel d’application, applique le contrat avant Renovate, utilise un patch de ConfigMap, redémarre même au rejeu sans changement et interroge la santé une fois (`ops_modes.go:243-259`, `project.go:534-555,1260-1287`).
6. **H202 — namespace et place rendue.** Bash attend 300 s, avertit si le namespace subsiste, reprend Renovate, tente le trim et avertit sur échec, puis contrôle les traces (`:899-918`). Go reprend Renovate, rend l’erreur de trim bloquante, force un rafraîchissement Argo CD et attend 180 s avant le verdict (`project.go:1289-1326`).
7. **H203 — contrat UI.** Sur clone-mca62, Bash refuse le retrait de demo-ui si son contrat est toujours publié. Pour demo-mcs-ui, il retire la variable de l’image UI si le dernier contrat UI disparaît (`:819-822,879-890`). Go saute le retrait local de demo-ui mais n’effectue ni ce contrôle initial ni le retrait de la variable (`project.go:1134-1152,1244-1287`).
8. **H204 — projet public déjà présent.** Si la commande d’administration retire demo-mcs-public, Bash utilise le contrat en service et traite son Job, sa ConfigMap, ses previews nommées exactement, ses workers, le runner et la preuve d’oubli (`:824-848,862-918,1060-1078`). Le chemin commun Go suspend Renovate, retire tout répertoire de preview contenant le nom et applique les contrôles génériques (`project.go:652-719,1134-1152,1174-1195,1244-1327`). Ce constat concerne le retrait administratif d’un projet existant.

Écarts :

1. **H81 — question sur le terminal.** Référence : `mca-init-day0-kiac_mca.sh:5748-5752` demande de taper le nom du projet ; `CONFIRM_REMOVE_PROJECT` ne sert que sans terminal. Go : `ops_modes.go:124-130` refuse toujours sans la variable, sans poser de question.
2. **H82 — annonce de ce qui est retiré.** Référence : `mca-init-day0-kiac_mca.sh:5742-5747`, cinq lignes (dépôt, PR et issues, Woodpecker, apps-gitops, SonarQube, mémoire du contrôleur, déclaration et copie gardée). Go : absent.
3. **H83 — projet non déclaré dans le fichier local.** Référence : `mca-init-day0-kiac_mca.sh:5740-5741` refuse tout projet absent de `config/projects.yaml` et liste les projets déclarés. Go : `ops_modes.go:107-142` accepte aussi un projet connu du kit de recette ou déclaré dans la ConfigMap du cluster, et ne liste rien.

## `day0-reinstall-infra-repo` — `bin/mca-init-day0-kiac_mca.sh --reinstall-infra-repo`

- **Référence lue** : `bin/mca-init-day0-kiac_mca.sh:5777-5784`, `:2792-2827`, `:6027-6029`.
- **Go lu** : `internal/platform/day0/ops_modes.go:841-871`, `internal/platform/day0/install.go:399-436`, `internal/platform/day0/day0.go:138-146`.
**Complément F0-bis lors du contrôle de l’index.** Référence `bin/mca-init-day0-kiac_mca.sh:2111-2119,2425-2465,2792-2827,4120-4140` et `:2074-2084` (`governance_tree`). Go `internal/platform/day0/install.go:301-435`, `render.go:518-580`, `ops_modes.go:841-871`. H86 inclut le refus des modifications locales de code/config/bin, d’un HEAD absent ou non poussé et d’images locales dont les sources ont changé. H85 inclut deux constats À JOUR de suite, à dix secondes d’intervalle, une actualisation toutes les minutes, puis la comparaison du contenu du pod au dépôt. Les deux rendent l’arbre de gouvernance et protègent main avec vérification de statut, liste de fusion et application aux administrateurs.

1. **H247 — identité et historique du dépôt Forgejo.** Bash supprime le dépôt avant de le recréer (`:2805-2807,2432-2450`). Go conserve le dépôt existant, retire sa protection et remplace main par une poussée forcée (`install.go:301-328,341-350,386-405`). Les issues, PR et autres branches ne sont pas effacées par ce remplacement.
2. **H248 — origine publiée.** Bash décrit le dépôt à la création et inscrit le SHA MCA court dans le titre du commit et le SHA complet dans le trailer `Mca-Commit:` (`:2439-2449`). Go crée le dépôt sans description et commite un message fixe (`install.go:307-317,379-385,404-406`). La gouvernance ne retrouve pas le SHA MCA dans ce commit.
3. **H249 — source suivie par Argo CD.** Après recréation, Bash réapplique la racine en gardant la source suivie (`:2813-2815,4141-4146`). Go génère l’Application avec l’URL de la plateforme locale (`install.go:420-432`). Sur un slave, l’opération peut changer le dépôt suivi.

Socle : H57, H58.

Écarts :

1. **H84 — enregistrement Woodpecker du dépôt d'infra.** Référence : `mca-init-day0-kiac_mca.sh:2797-2811`. L'ancien enregistrement est retiré avant la suppression du dépôt, puis le dépôt recréé est activé dans Woodpecker et son webhook vérifié ; sans jeton, avertissement « le contrôle des PR du dépôt d'infra n'est pas activé ». Go : absent. Cas : toute recréation ; le contrôle des PR du dépôt d'infra reste lié à l'ancien dépôt.
2. **H85 — contrôle de fin.** Référence : `mca-init-day0-kiac_mca.sh:2813-2819`. Relecture forcée de toutes les applications de gouvernance, attente (900 s) que la gouvernance soit À JOUR, sinon échec ; attente du contrôleur ; contrôle que le pod du contrôleur correspond au dépôt ; Pause reposée ; verdict commun `--governance-check`. Go : `install.go:430-434` relit `mca-root` et affiche « recréé et réconcilié » (`ops_modes.go:869`) sans rien attendre ni vérifier.
3. **H86 — cache et images avant la recréation.** Référence : `mca-init-day0-kiac_mca.sh:2794-2796`, cache contrôlé, images rechargées dans le cluster, contrôles du dépôt d'infra. Go : absents.
4. **H87 — question sur le terminal.** Référence : `mca-init-day0-kiac_mca.sh:5778-5783`, sur un terminal, « Outil de développement : efface l'historique… » puis nom du cluster à taper. Go : `ops_modes.go:842-847`, variable `CONFIRM_REINSTALL_INFRA` seule.

## `day0-init-clone` — `bin/mca-init-day0-kiac_mca.sh --init-clone [NOM] [--cache-from DOSSIER]`

- **Référence lue** : `bin/mca-init-day0-kiac_mca.sh:65-152`.
- **Go lu** : `internal/platform/day0/owner.go:266-453`.

Écarts :

1. **H88 — valeurs protégées dans `fast.env`.** Référence : `mca-init-day0-kiac_mca.sh:121-126` écrit chaque valeur par `printf %q`. Go : `owner.go:384-391` écrit la valeur nue. Cas : dossier dont le chemin contient un espace ou un caractère spécial ; le `fast.env` écrit par Go n'est plus lisible par la version Bash, qui l'exécute (voir H04).
2. **H89 — copie du cache d'images.** Référence : `mca-init-day0-kiac_mca.sh:133`, `cp -cR` (clone APFS, sans place disque en plus). Go : `owner.go:406`, copie fichier par fichier (`copyDirTree`, `render.go:635-650`). Cas : `--init-clone --cache-from` ; le cache d'images (plusieurs Go) est dupliqué sur le disque.
3. **H90 — informations de fin.** Référence : `mca-init-day0-kiac_mca.sh:128-146`. La clé copiée « n'est jamais effacée par le retrait de ce clone » ; clé absente : « le Day-0 l'exige » ; cache copié : clone APFS et conduite si le code diffère ; cache absent : « cache d'images : absent » et la façon de l'obtenir. Go : `owner.go:397-419`, sans ces précisions ; rien n'est dit quand le cache est absent. La liste « Suite, depuis ce dossier » ne nomme que d'anciens scripts (décision 40.1) : non retenue.

## `day0-platforms-check` — `bin/mca-init-day0-kiac_mca.sh --platforms-check`

- **Référence lue** : `bin/mca-init-day0-kiac_mca.sh:4750-4853`, `code/mca/tools/platform_folder.sh:22-38`.
- **Go lu** : `internal/platform/day0/owner.go:455-661`, `:217-264`.

Écarts :

1. **H91 — plateforme vue par le navigateur.** Référence : `mca-init-day0-kiac_mca.sh:4842-4849`, « le navigateur (/etc/hosts) mène forgejo.local à … : plateforme « … » » ou « aucune plateforme en marche relevée ». Go : absent.
2. **H92 — nature des fichiers de la plateforme.** Référence : `mca-init-day0-kiac_mca.sh:4832-4840` distingue la plateforme par défaut du dépôt (fichiers du Mac, aucun contrôle), la plateforme principale du Mac et le clone à fichiers privés. Go : `owner.go:642-648`, une seule ligne « fichiers de la plateforme conformes ».
3. **H93 — conséquence des doublons.** Référence : `mca-init-day0-kiac_mca.sh:4810`, `:4818` (« le navigateur et les scripts ne sauraient pas laquelle ils joignent », « un dossier ne porte qu'une plateforme »). Go : `owner.go:615`, `:628`, constat sans la conséquence.
4. **H94 — `kiac` présent mais muet.** Référence : `mca-init-day0-kiac_mca.sh:4760-4770`, « kiac est absent » seulement si la commande n'existe pas ; sinon « plateformes connues de kiac : aucune ». Go : `owner.go:508-509`, toute erreur de `kiac` est dite « kiac est absent ».

## `day0-governance-status` et `day0-governance-check` — `--governance-status [--json]`, `--governance-check [--json]`

- **Référence lue** : `bin/mca-init-day0-kiac_mca.sh:5880-5888`, `:5927-5935`, `:3886-3997`, `:4054-4119`.
- **Go lu** : `internal/platform/day0/governance.go:107-398`, `:674-816`.
**Collecte relue en F0-bis.** `mca-init-day0-kiac_mca.sh:3358-3462,3886-3913` face à `day0/governance.go:400-743` et `day0/governance_ext.go:77-352`. Les deux relèvent branche et commit MCA, applications autorisées, synchronisation, santé, première condition d’erreur, image et imageID du premier conteneur et commandes de vérification. Ils comparent le nom de porte, la valeur par défaut et les conditions triées avec la définition publiée. Le relevé de l’autre plateforme omet Sonar.

1. **H211 — adresse de la forge source.** Pour un master distant, Bash prend l’adresse publiée dans `governance_peers` (`governance_master_address`, lignes 1955-1965). Go préfère la passerelle du contexte connu du pair (`governance_ext.go:190-205`). Si ces adresses divergent, la branche et le YAML attendu peuvent provenir de points d’accès différents.
2. **H212 — trailer MCA.** Bash cherche un espace après `Mca-Commit:` (`:3368-3369`). Go accepte zéro ou plusieurs blancs (`governance.go:29,499-504`). Un trailer sans espace produit un identifiant MCA seulement en Go.
3. **H213 — révision multi-source.** Si `status.sync.revisions` manque, Bash utilise la révision scalaire à l’indice zéro (`:3375-3378`). En présence de `spec.sources`, Go ne consulte que le tableau (`governance.go:573-597`). Une révision divergente de la première source peut échapper au verdict de retard.
4. **H214 — message Argo CD.** Bash garde 160 caractères de la première condition de type Error (`:3379-3381`). Go coupe à 160 octets (`governance.go:598-607`). Une erreur en français peut être raccourcie davantage ou coupée au milieu d’un caractère.
5. **H215 — définition de porte ambiguë ou invalide.** Bash exige exactement une ConfigMap du nom attendu puis lit sa clé. Il refuse un seuil JSON null (`:3388-3410`). Go ne compte que les ConfigMaps ayant la clé, et son décodage d’un seuil null en chaîne accepte une valeur vide (`governance_ext.go:77-163`). Deux ConfigMaps homonymes dont une seule a la clé peuvent donc donner un attendu exploitable en Go.
6. **H216 — révision et interrogation de la porte en service.** Bash lit la définition à la révision configurée et demande le détail dès que la liste a répondu, même si l’attendu manque (`:3411-3440,3908-3912`). Go passe le SHA du relevé si disponible et renonce à la requête de détail si la définition ou l’entrée manque (`governance.go:718-726`, `governance_ext.go:265-301`). Si main avance pendant la collecte, le verdict peut porter sur deux versions différentes.

Socle : H59.

Écarts :

1. **H95 — `--governance-check` : attente d'un verdict stable.** Référence : `mca-init-day0-kiac_mca.sh:4088-4119`. Après la relecture forcée, relevés toutes les 10 s pendant 300 s au plus (`GOVERNANCE_CHECK_TIMEOUT_S`), deux GO de suite exigés, relecture refaite chaque minute, sortie anticipée si une plateforme est arrêtée ou si deux plateformes À JOUR restent en désaccord. Go : `governance.go:778-816`, un seul relevé juste après la relecture forcée. Cas : la relecture forcée vide le cache d'Argo CD (applications un instant `OutOfSync`) : Go rend NO-GO là où la référence attend puis rend GO.
2. **H96 — JSON : listes vides omises.** Référence : `mca-init-day0-kiac_mca.sh:3896-3897`, `ecarts` et `retards` toujours présents, même vides ; `sonar: null` et `images: []` aussi (`:3911-3912`). Go : `governance.go:142-153`, champs `omitempty` : une plateforme À JOUR n'a ni `ecarts` ni `retards`. Cas : tout lecteur du JSON qui additionne ces listes.
3. **H97 — source injoignable d'un slave.** Référence : `mca-init-day0-kiac_mca.sh:3922-3923` ajoute la cause probable et la commande `kubectl … -n kiac-gateway get service traefik` pour relever l'adresse du master. Go : `governance.go:315-317`, « Source : INJOIGNABLE » seul. Le geste final (`--governance-follow`) relève de la décision 38.2 : non retenu.
4. **H98 — commande « à la main » de la porte SonarQube.** Référence : `mca-init-day0-kiac_mca.sh:3927`, ligne « à la main : … » sous la porte SonarQube. Go : `governance.go:347-353`, champ `commande` porté (`:137`) mais jamais affiché.

## `day0-governance-sonar-status` — `bin/mca-init-day0-kiac_mca.sh --governance-sonar-status [--json]`

- **Référence lue** : `bin/mca-init-day0-kiac_mca.sh:5890-5895`, `:3425-3487`.
- **Go lu** : `internal/platform/day0/governance_ext.go:227-420`.
- **Lecture de la porte relue en F0-bis** dans `mca-init-day0-kiac_mca.sh:3388-3440` et `governance_ext.go:77-301`. Voir H211, H215 et le cas de la requête de détail de H216.

Socle : H59. Les huit constats de la porte, leur ordre, le JSON et le code de sortie sont les mêmes. Écarts :

1. **H143 — délai des lectures.** Référence : `mca-init-day0-kiac_mca.sh:3433-3437`, délai réglé par `GOVERNANCE_CURL_M` (10 s ; 4 s pour le relevé de `status --json`, `:3978`). Go : `governance_ext.go:252`, `:294`, 10 s fixes ; la variable n'est pas lue.
2. **H144 — porte illisible en sortie texte.** Référence : `mca-init-day0-kiac_mca.sh:3484`, la dernière ligne est toujours la porte en JSON, `null` si elle est illisible. Go : `governance_ext.go:409-412`, ligne omise dans ce cas.

## `day0-governance-admin-baseline`, `-admin-check`, `-admin-revert-pr`, `-admin-guard`, `day0-governance-diff`, `day0-governance-prove`, `day0-governance-prove-protection`

Relu en F0-bis (Claude Opus 5.5).

- **Référence lue** : `bin/mca-init-day0-kiac_mca.sh:182-205` (arguments), `:2120-2130` (`confirm_governance`), `:2154-2175` (`peer_run`), `:2178-2424` (preuves), `:2656-2679` (`infra_wait_commit_status`), `:1964-1992` et `code/mca/tools/governance_diff.py:1-259` (diff), `:3489-3885` (administrateur), `:5897-5915` (lancement).
- **Go lu** : `internal/platform/day0/day0.go:120-262` (lancement, garde de propriété), `internal/platform/day0/governance_ext.go:438-1438` (administrateur, `GovernanceProve`), `internal/platform/day0/governance.go:818-861` (diff), `:1082-1104` (confirmation), `:1400-1680` (`GovernanceProveProtection`), `internal/tools/governancediff/governancediff.go:1-877`.
- **Hors périmètre, non retenus** : le pas à pas (`governance_proof_stop`, `governance_steps.sh`, décision 24 et `tests-perimeter.md`, C-115) ; l'acquittement LAN `governance_admin_complete` (`:3600-3621`), appelé seulement par `gitops_lan.py` (`_admin_complete`), sous-commande de test.

Au lancement, les refus d'un argument autre que `--json` existent des deux côtés. Le socle H03 s'applique aux confirmations de gouvernance (`governance.go:1082-1104`).

### `day0-governance-admin-baseline`, `-admin-check`, `-admin-revert-pr`, `-admin-guard`

Écarts :

1. **H145 — garde sans recette active.** Référence : `mca-init-day0-kiac_mca.sh:5898-5899` ne demande la confirmation au garde que si `gitops-admin-uat.json` existe, puis `:3539` rend GO « Aucune recette administrateur active. », code 0. Go : `governance_ext.go:989` demande toujours la confirmation au garde, puis `:1084` rend NO-GO « Référence de recette absente. », code 1. Cas : garde lancé sur une installation sans recette en cours, par la console ou à la main.
2. **H146 — propriété du dossier et master de départ.** Référence : `:3547`, contrôle de propriété en mutation, NO-GO « Propriété de l’installation non vérifiée. », code 2 ; `:3588`, toute opération autre que le garde est refusée hors du master : « Relancer sur la forge du master de départ NOM. ». Go : `day0.go:240-242`, `--governance-admin-*` est hors de la garde de propriété ; `GovernanceAdmin` (`governance_ext.go:987-1157`) ne vérifie pas le rôle de master. Cas : référence établie depuis un autre dossier que celui de l'installation, ou depuis le slave.
3. **H147 — verrou et chemins symboliques.** Référence : `:3542`, `:3545`, `:3553-3555`. Refus, code 2, si `.local`, `.local/state`, la trace ou le verrou est un lien symbolique (« État de recette symbolique refusé. »), si le verrou n'appartient pas à l'utilisateur (« Verrou de recette étranger ou invalide. ») ou si la trace n'est pas un fichier ordinaire à lui (« État de recette illisible. ») ; toutes les opérations passent sous un verrou exclusif (`flock` sur `gitops-admin-uat.lock`). Go : aucun de ces refus et aucun verrou (`governance_ext.go:526-551`). Cas : deux gardes lancés en même temps, par la console et au terminal : chacun peut créer la branche de retour ou la PR.
4. **H148 — contrôle de la trace enregistrée.** Référence : `:3557-3567`. La trace doit porter `schema_version` 1, ce cluster, ce dossier, la même portée, la forge attendue, un `run_id` au format UUID, `base_sha` et `base_blob` sur 40 caractères, une porte, et un partenaire différent de cette plateforme et au format d'un nom DNS ; sinon NO-GO « État de recette étranger ou invalide. », code 2. Go : `loadAdminState` (`governance_ext.go:526-537`) lit le JSON sans le contrôler ; `--governance-admin-baseline` (`:1022`) ignore une trace illisible et l'écrase. Cas : trace copiée avec un clone, ou trace corrompue : la référence refuse, Go s'en sert ou la remplace.
5. **H149 — absence de référence : code de sortie.** Référence : `:3571`, NO-GO « Aucune référence de recette dans cette installation. », code 2. Go : `governance_ext.go:1060`, `:1072`, `:1084`, NO-GO, code 1. Cas : `--governance-admin-check`, `-revert-pr` ou garde (H145) sans référence enregistrée.
6. **H150 — partenaire de la recette.** Référence : `:3573-3586`. À un Mac, le partenaire est `MCA_PEER_NAME` ; la référence exige un partenaire au nom valide et différent de cette plateforme (« Deux plateformes distinctes sont nécessaires pour établir la référence. »), le même dossier de partenaire qu'au départ (« Dossier du partenaire de départ différent ou indisponible. », avec la relance) et le même partenaire que la recette active (« Une autre paire a une recette active dans cette installation. »). Go : `governance_ext.go:1003` prend `MCA_ADMIN_PEER`, sinon `MCA_PEER_NAME`, sans aucun de ces contrôles. Cas : `--governance-admin-baseline` sans partenaire défini : la référence refuse, Go enregistre une recette sans partenaire.
7. **H151 — porte lue sur les deux plateformes.** Référence : `governance_admin_pair` et `governance_admin_pair_ok` (`:3645-3662`). À un Mac, la porte du partenaire est lue par `--governance-sonar-status --json` dans son dossier ; les deux plateformes, nommées, doivent appliquer le même `main` et la même porte, Synced et Healthy. `governance_admin_refresh` (`:3727-3736`) force aussi la relecture chez le partenaire. Go : `governance_ext.go:1014`, `:959`, la seule plateforme locale, sans contrôle de son nom ; `:955`, relecture forcée locale seulement. Cas : partenaire encore sur l'ancienne porte : la référence attend puis rend NO-GO « Porte, source ou révision encore en attente sur une plateforme. » ; Go rend GO, et le garde efface la trace (`:967`) alors que le partenaire n'a pas appliqué le retour. Le manuel (`governance-sync.md`, « Reprendre la recette administrateur à un Mac ») promet le même SHA synchronisé sur les deux plateformes.
8. **H152 — nature du fichier de la porte.** Référence : `:3631`, l'entrée du dépôt doit être un fichier ordinaire (`100644 blob`). Go : `governance_ext.go:603`, résolution du chemin seule. Cas : porte remplacée dans le dépôt par un lien symbolique ou un fichier exécutable.
9. **H153 — liens affichés.** Référence : `:3503`, `:3637-3643`, `:3680`, `:3780`, `:3845`, `:3855`. Lignes `::lien:: PLATEFORME LIBELLÉ URL` sur la sortie d'erreur : « Modifier la condition SonarQube », « Ouvrir la PR de la règle », « Porte SonarQube » de chaque plateforme, « PR de retour », « PR de retour fusionnée », « PR de retour à fusionner ». Go : aucune (`::lien::` absent de `internal/platform`). Cas : toute référence établie, tout retour préparé ou repris : l'administrateur ne reçoit pas les adresses à ouvrir.
10. **H154 — confirmation : question et refus.** Référence : `:5900-5901`, question « Reprendre la règle SonarQube et sa PR de retour sur CLUSTER ? » ; au refus, verdict NO-GO « Opération refusée sur CLUSTER : confirmation de gouvernance requise. » sur la sortie, en texte comme en JSON. Go : `governance_ext.go:989-1000`, question sans le nom de la plateforme ; au refus en texte, aucun verdict sur la sortie, seulement « Erreur : … » sur la sortie d'erreur ; en JSON, raison sans le nom de la plateforme. En outre, `confirm_governance` (`:2125`) n'accepte que `o`, `O`, `oui`, `OUI`, `y`, `Y`, `yes`, et Go (`governance.go:1096-1098`) toute casse (« Oui », « YES ») : cela vaut pour toutes les confirmations de gouvernance.
11. **H155 — relance après un refus de reprise.** Référence : `governance_admin_revert_reason` (`:3777-3784`) sert à chaque refus du retour et du garde, y compris forge ou règle illisible et « Modification tierce ou PR d’origine ambiguë… » : JSON avec `phase: "reprise"`, la PR et la commande `relance`. Go : `governance_ext.go:1076`, `:1088`, NO-GO sans phase, PR ni relance ; `:1107`, sans la relance. Cas : forge injoignable pendant un garde ; l'administrateur n'a pas la commande de reprise.
12. **H156 — cause de l'attente du contrôle de la PR de retour.** Référence : `infra_wait_commit_status` (`:2656-2679`) ne retient que les statuts du même SHA, s'arrête aussitôt sur une réponse illisible (« contrôle CI illisible (HTTP N) », « contrôle CI : JSON invalide ») ou un statut inconnu (« statut CI inconnu : X »), et rend la cause, que le refus cite : « Contrôle de la PR de retour en attente ou en échec : CAUSE ». Go : `waitInfraCommitStatus` (`governance_ext.go:647-683`) continue d'attendre sur ces cas, sans filtre sur le SHA, et `:920` cite le statut brut (vide ou `pending`) au lieu de la cause. Cas : contrôle encore en cours au bout du délai : « … : contrôle absent ou en attente après le délai » face à « … : pending ».
13. **H157 — PR de retour sans tête enregistrée.** Référence : `:3837-3840`, la tête enregistrée doit exister et égaler celle de la PR, et les deux dépôts de la PR doivent être le dépôt d'infra ; sinon « La tête de la PR diffère de la tête enregistrée. ». Go : `governance_ext.go:882-886` prend la tête de la PR quand aucune n'est enregistrée, et ne compare les noms de dépôt que s'ils sont présents. Cas : recette interrompue après l'enregistrement de la branche de retour et avant son commit, puis PR ouverte par un tiers sur `mca353-return-…` : la référence refuse, Go la reprend comme PR de retour.
14. **H158 — liste des PR.** Référence : `governance_admin_pulls` (`:3695-3707`), jusqu'à 200 pages de 50, jusqu'à une page vide ; une page qui n'est pas une liste est une erreur. Go : `fetchInfraPulls` (`governance_ext.go:627-645`), 20 pages au plus, arrêt à la première page incomplète, sans erreur au-delà. Cas : dépôt d'infra de plus de 1 000 PR : Go ne voit pas les plus anciennes (attribution du changement, PR de retour).
15. **H159 — champs du JSON.** Référence : `governance_admin_proof` (`:3664-3667`), `platform`, `peer`, `main`, `gate`, `plateformes` et `run_id` sont toujours présents (`run_id` vide, `plateformes` vide). Go : `AdminOutput` (`governance_ext.go:455-468`) omet les champs vides (`omitempty`). Cas : NO-GO « En attente d’une condition modifiée et fusionnée » : pas de `plateformes` ni de `run_id` pour un lecteur du JSON.
16. **H160 — effacement de la trace en échec.** Référence : `:3766`, une trace qui ne peut pas être effacée fait échouer la commande. Go : `governance_ext.go:967` ignore l'échec et rend GO. Cas : trace en lecture seule.

### `day0-governance-diff`

L'outil Go (`governancediff.go`) reprend `governance_diff.py` : mêmes contrôles de nom et d'adresse, même clone, mêmes statuts, mêmes lignes de résumé et d'aide, même JSON, mêmes codes (1 si le nouveau dépôt est illisible ou la comparaison incomplète). Écart :

1. **H161 — Mac de la table introuvable.** Référence : `mca-init-day0-kiac_mca.sh:1972-1973`, une plateforme de la table du réseau local dont le Mac est introuvable n'a pas d'adresse : son dépôt est « illisible ». Go : `governance.go:842-848` se rabat sur l'adresse enregistrée dans `governance_peers`. Cas : ancien master éteint : la référence rend `old_master_unreachable`, Go peut cloner à une adresse périmée.

### `day0-governance-prove` et `day0-governance-prove-protection`

Écarts communs :

1. **H162 — preuve lancée sur le slave d'un même Mac.** Référence : `:2182-2189`, `:2293-2298`. Si le master est l'autre plateforme du Mac et que son dossier est connu (`MCA_PEER_DIR`), la confirmation est demandée, puis la commande est jouée dans ce dossier (`peer_run`, `:2154-2175`) et sa sortie et son code sont rendus. Go : `governance_ext.go:1171`, `governance.go:1442`, refus « lancez-la sur le master ». **À arbitrer** (dernière section).
2. **H163 — heure du témoin et de la branche.** Référence : `:2195`, `:2308`, heure locale du Mac. Go : `governance_ext.go:1180`, `governance.go:1450`, heure UTC. Cas : Mac hors du fuseau UTC : le nom de la branche et la valeur témoin écrite dans le dépôt puis dans la ConfigMap diffèrent du décalage horaire.

Écarts propres à `--governance-prove` :

3. **H164 — relecture forcée pendant l'attente.** Référence : `:2361`, `:2383`, relecture des deux plateformes au départ, puis des deux chaque minute. Go : `governance_ext.go:1289-1291`, les deux au départ ; `:1346`, la seule plateforme locale à chaque tour, soit chaque seconde, jusqu'à 600 s. Cas : partenaire lent à lire le commit : la référence relance sa lecture chaque minute, Go jamais ; Go force la relecture d'Argo CD du master chaque seconde.
4. **H165 — lignes des plateformes en texte.** Référence : `:2418`, après les étapes, une ligne par plateforme « NOM : lecture N s, application M s DÉTAIL ». Go : `governance_ext.go:1419-1421`, étapes seules. Cas : `--governance-prove` sans `--json` : les durées promises par le manuel (`verification.md`, `governance-sync.md` §« Prouver ») ne sont pas affichées. En outre, sans `MCA_PEER_NAME`, le partenaire est nommé par son contexte dans la référence (`:2304`), par le contexte privé de `-context` en Go (`:1302`).

Écarts propres à `--governance-prove-protection` :

5. **H166 — étapes et durée.** Référence : `:2275-2281`, JSON avec `etapes` (PR, contrôle, fusion, poussée, `main` inchangé, nettoyage : réussite, durée, détail) et `duree_totale_s` ; en texte, une ligne par étape avant le verdict. Go : `governance.go:1419-1426`, `:1664-1670`, ni `etapes` ni `duree_totale_s`, verdict seul.
6. **H167 — raisons et geste.** Référence : « contrôle absent : le dépôt est-il activé dans Woodpecker ? » (`:2226`) ; « … ; procédure de secours (governance-sync.md) » pour les deux PROTECTION DÉFAILLANTE (`:2239`, `:2245`) ; « main a changé pendant la preuve » (`:2257`) ; « nettoyage incomplet » (`:2271`). Go : `governance.go:1559`, « contrôle absent » sans la cause ; `:1585`, `:1591`, sans la procédure de secours ; aucune raison quand `main` a changé ou que le nettoyage est incomplet. Cas : nettoyage en échec : la référence dit « NO-GO — protection : nettoyage incomplet », Go « NO-GO — protection : » sans raison.
7. **H168 — branche poussée sans PR.** Référence : `:2265`, la suppression de la branche est toujours tentée, même quand la PR n'a pas pu être ouverte. Go : `governance.go:1515-1517`, `:1617`, nettoyage seulement si la PR existe. Cas : branche poussée puis création de la PR refusée : la branche `preuve-protection-…` reste sur la forge.
8. **H169 — `pr` sans PR.** Référence : `:2275`, `pr: null`. Go : `governance.go:1423`, `pr: 0`.
9. **H170 — statut du contrôle.** Référence : `:2220`, le dernier statut du contexte par identifiant (`sort_by(.id) | last`). Go : `governance.go:1538-1545`, le dernier dans l'ordre de la réponse. Cas : statuts rendus dans un ordre non croissant : Go peut retenir un statut ancien.

## `--verify` — points communs aux neuf familles portées avant le dernier lot

- **Référence lue** : `bin/mca-init-day0-kiac_mca.sh:6056-6123` (déroulé), `:5436-5513` (`print_summary`, `print_verdict`).
- **Go lu** : `internal/platform/day0/verify.go:35-115`, `:161-284`.

Écarts communs :

1. **H99 — nombres dans le verdict.** Référence : `mca-init-day0-kiac_mca.sh:5484-5499`. Chaque verdict donne le nombre de contrôles réussis, de points à connaître et de contrôles non joués (« TOUT FONCTIONNE — N contrôles réussis, aucun échec », « AVEC RÉSERVES — N…, M points à connaître », « SAUF oMLX — N…, K non joués ») ; avec des échecs et un contrôle non joué : « En plus, le contrôle d'oMLX n'a pas été joué ». Go : `verify.go:92-114`, nombres donnés seulement en cas d'échec ; la phrase sur oMLX manque.
2. **H100 — action de chaque échec.** Référence : `mca-init-day0-kiac_mca.sh:334-345`, `:5505-5510`. L'action et la précision sont fournies par le contrôle qui échoue (`add_status failed TEXTE ACTION NOTE`) ; à défaut : « Consultez le détail de ce contrôle dans le journal de vérification ». Go : `verify.go:45-65`, action déduite de mots du message (« registre », « contrôleur », « renovate »…), sans précision ; un même échec ne reçoit donc pas l'action de la référence (exemple : préflight oMLX, `:6105`).
3. **H101 — corps du résumé.** Référence : `mca-init-day0-kiac_mca.sh:5440-5453`. Titre « ne pas lire « installé » comme « validé de bout en bout » », adresses de Forgejo, Woodpecker et SonarQube, liste de ce que le script ne teste pas. Go : `verify.go:68-84`, « Résumé » et les listes seulement. Le rappel des mots de passe par défaut (`:5454-5459`) est déjà prévu en F1.c.
4. **H102 — jalons.** Référence : `verify-disques` (`:6083`), `verify-registre` (`:6097`), `verify-internet` (`:6111`). Go : seuls `verify-config`, `verify-isolation`, `verify-ia` et `fin` sont écrits (`verify.go:172`, `:253`, `:261`, `:281`).

## `--verify`, famille 1 — ApplicationSets

- **Référence lue** : `bin/mca-init-day0-kiac_mca.sh:6062-6063`.
- **Go lu** : `internal/platform/day0/verify.go:174-192`.

Écart :

1. **H103 — statut en cas d'absence.** Référence : `mca-init-day0-kiac_mca.sh:6063`, statut « testé » si les deux ApplicationSets existent, aucun statut sinon (l'erreur de `kubectl` s'affiche, le verdict n'en dépend pas). Go : `verify.go:190-192`, échec « ApplicationSets previews/production absents », donc code 1.

## `--verify`, famille 2 — protection du dépôt d'infra

- **Référence lue** : `bin/mca-init-day0-kiac_mca.sh:6064-6071`.
- **Go lu** : `internal/platform/day0/verify.go:286-314`.

Les sept conditions vérifiées sont les mêmes. Écart :

1. **H104 — informations du constat.** Référence : `mca-init-day0-kiac_mca.sh:6068`, « poussée directe interdite, statut … requis, fusion réservée à …, administrateurs compris ». Go : `verify.go:310`, « statut … requis, fusion réservée à … ». Le contrôle est fait ; seul le texte est réduit.

## `--verify`, famille 3 — protection des projets

- **Référence lue** : `bin/mca-init-day0-kiac_mca.sh:6072-6077`.
- **Go lu** : `internal/platform/day0/verify.go:197-205`, `:316-337`.

Les quatre conditions vérifiées sont les mêmes. Écarts :

1. **H105 — informations du constat.** Référence : `mca-init-day0-kiac_mca.sh:6075`, « push direct interdit, statut mca/validated requis, branche à jour requise ». Go : `verify.go:333`, « statut mca/validated requis ». Le contrôle est fait ; seul le texte est réduit.
2. **H106 — `demo-app` sans démonstration.** Référence : `mca-init-day0-kiac_mca.sh:6072`, tous les projets du contrat sont contrôlés. Go : `verify.go:200-202` saute `demo-app` quand `DEMO_ENABLED` n'est pas à 1. Cas : démonstration désactivée, `demo-app` dans le contrat.

## `--verify`, famille 4 — exploitation courante

- **Référence lue** : `bin/mca-init-day0-kiac_mca.sh:4571-4630`, `:4653-4749`.
- **Go lu** : `internal/platform/day0/verify.go:117-158`, `:339-486`.
**Requête au contrôleur relue en F0-bis.** Référence `bin/mca-init-day0-kiac_mca.sh:4667-4672,4722-4741`. Go `internal/platform/day0/install.go:1462-1530`, appelé par `verify.go:380-384,442-460`. Les deux lisent la santé et l’état authentifié depuis le pod, les réglages de durée et son horloge. Une santé ou un état illisible interrompt la rubrique avec un échec.

1. **H250 — PR fermée pour relance.** Le Python exécuté dans le pod extrait de `tasks` les clés avec `relaunch_failed`. Bash signale chaque clé et le geste de réouverture. Go sait formater un échec pour `ReopenFailed`, mais le collecteur ne lit pas les tâches et ne remplit jamais cette liste. Une PR fermée dans ce cas peut passer le contrôle.
2. **H251 — préproduction active trop ancienne.** Python calcule les clés des previews actives dont l’âge dépasse le seuil non nul. Bash nomme les clés en réserve pendant la Pause, en échec sinon. Go ne remplit jamais `OldPreviews` dans la requête réelle et rend le succès « aucune préproduction active depuis plus de … ». H113 concernait les textes des branches, H251 leur déclenchement.
3. **H252 — erreur de lecture ou de format.** Python parse les réponses HTTP comme des documents JSON entiers et exige des entiers pour les deux réglages (`:4667-4672`). Go découpe la sortie par lignes et essaie de décoder les deux premières comme des documents entiers. Il garde les valeurs par défaut sur un réglage illisible (`install.go:1462-1480,1509-1530`). Une réponse JSON indentée peut faire échouer la collecte ; un réglage non numérique peut au contraire passer.

Écarts :

1. **H107 — base des failles.** Référence : `mca-init-day0-kiac_mca.sh:4609-4627`, `:4713-4721`. Go : `verify.go:429-436`. Déjà prévu en F1.b (état inconnu, âge, seuil, base gardée, raison, cas `stale-db`).
2. **H108 — Pause : date et cas voisins.** Référence : `mca-init-day0-kiac_mca.sh:4692-4702`. Avertissement et réserve « plateforme en pause depuis JJ/MM HH:MM » ; réserve « Pause du contrôleur non posée » si l'état enregistré est Pause sans Pause du contrôleur ; réserve « plateforme EN TEST depuis … , aucune console ouverte ». Go : `verify.go:413-416`, une réserve sans date ; les deux autres cas manquent.
3. **H109 — retenues de démonstration.** Référence : `mca-init-day0-kiac_mca.sh:4704-4709`, avertissement et réserve par projet retenu. Go : absent (`demo_hold` est lu, `verify.go:132`, jamais employé).
4. **H110 — mode accéléré.** Référence : `mca-init-day0-kiac_mca.sh:4687-4690`, avertissement « MODE ACCÉLÉRÉ DE RECETTE ACTIF (délais d'attente réduits : Renovate 1 min, réconciliation 5 s…) » puis réserve. Go : `verify.go:410-412`, réserve seule.
5. **H111 — témoin de Renovate sans date.** Référence : `mca-init-day0-kiac_mca.sh:4571-4573`, `:4710-4721`. Un témoin sans `checked` ou sans horloge n'est pas jugé périmé : on passe à l'alerte ou à la base des failles ; sans témoin du tout, aucun statut. Go : `verify.go:420-423`, échecs « sans date de calcul exploitable » et « horloge du contrôleur illisible » ; `:437-439`, réserve « témoin du contrôleur pas encore observé ». Cas : installation neuve avant le premier calcul du témoin : Go rend un échec ou une réserve que la référence ne rend pas.
6. **H112 — informations des échecs du témoin.** Référence : témoin périmé : « la boucle du contrôleur est peut-être bloquée ; relancez dans une minute, sinon regardez ses journaux » (`:4714`) ; alerte : détail suivi du dernier passage réussi et du seuil (`renovate_temoin_succes`, `:4590-4604`, `:4716`). Go : `verify.go:425-427`, sans ces éléments.
7. **H113 — gestes et causes des autres constats.** Référence face à Go :
   - dernière exécution en échec : `kubectl -n mca-system logs job/<nom>` (`:4663`) ; Go : absent (`verify.go:371`) ;
   - volume d'état à 70 % : cause et purge quotidienne (`:4683`) ; Go : chiffres seuls (`:404`) ;
   - PR jamais rouverte : « rouvrez-la dans Forgejo (bouton « Rouvrir »), son pipeline repartira » (`:4738`) ; Go : absent (`:450`) ;
   - préproductions gardées pendant la Pause : seuil et « la fusion attend la Production » (`:4744`) ; Go : absent (`:456`) ;
   - préproductions trop anciennes : « elles bloquent les autres PR ; voir le manuel administrateur » (`:4746`) ; Go : absent (`:458`).

## `--verify`, famille 5 — gouvernance

- **Référence lue** : `bin/mca-init-day0-kiac_mca.sh:3987-3996`.
- **Go lu** : `internal/platform/day0/verify.go:218-238`.

Verdict : **conforme** pour la rubrique (même statut, même commit, même rôle, mêmes raisons). Les écarts du relevé lui-même sont ceux de `--governance-status` (H96 à H98).

## `--verify`, famille 6 — tirage du registre

- **Référence lue** : `bin/mca-init-day0-kiac_mca.sh:4989-5068`.
- **Go lu** : `internal/platform/day0/verify.go:245-250` ; `testRegistryPull` (`internal/platform/day0/install.go:1377-1453`) et `pushPullTestImageFromNode` (`install_cluster_net.go:417-442`), relus ligne à ligne en F0-bis.

Écarts :

1. **H114 — nettoyage après l'essai.** Référence : `mca-init-day0-kiac_mca.sh:5054-5068`. Les versions du paquet `mca-pulltest` sont supprimées une à une d'après leur liste (la suppression par étiquette rend 404, dit le commentaire), et l'image est retirée du cache de chaque nœud. Go : suppression par étiquette (`DELETE /packages/…/mca-pulltest/<étiquette>`), aucun retrait du cache des nœuds. Cas : chaque `--verify` laisse une image d'essai dans le registre et sur les nœuds.
2. **H115 — espace de noms de l'essai.** Référence : `mca-init-day0-kiac_mca.sh:5023-5031`, pod d'essai dans `mca-workers`. Go : pod d'essai dans `mca-ci`.
3. **H116 — résultat par nœud et causes.** Référence : `mca-init-day0-kiac_mca.sh:5046` (« nœud … : image téléchargée » ou « pull ÉCHEC (message du nœud) »), `:5015-5016` (push refusé, aide « no route to host »), `:5000-5001` (essai depuis le Mac exempté quand ses noms mènent à une autre plateforme). Go : un total « N/M nœuds » et la liste des nœuds en échec, sans message par nœud ; les deux autres cas n'ont pas été retrouvés.

Complété en F0-bis :

4. **H174 — envoi de l'image depuis le Mac.** Référence : `mca-init-day0-kiac_mca.sh:4999-5017`. Quand les noms `*.local` du Mac mènent à cette plateforme, l'image d'essai est poussée depuis le Mac avec `crane` (« crane absent : test de registre impossible » sinon ; « push vers le registre Forgejo refusé : … » et l'aide réseau en cas de refus) ; l'envoi depuis un nœud n'est que l'exemption annoncée. Go : `install.go:1391`, `install_cluster_net.go:417-442`, toujours depuis le premier nœud, sans annonce. Cas : Mac qui ne joint pas le registre (« no route to host ») : la référence rend l'échec et sa cause, Go rend GO.
5. **H175 — pod d'essai.** Référence : `:5023-5039`, pod nommé d'après son nœud, sans jeton de compte de service monté, non root (`runAsUser: 10001`), profil `seccomp` par défaut, aucune élévation ni capacité. Go : `install.go:1410-1423`, pod `mca-pulltest-N` sans aucun de ces réglages (voir aussi H115). Cas : espace de noms soumis à une politique de sécurité des pods : le pod Go peut être refusé.

## `--verify`, famille 7 — isolation réseau

- **Référence lue** : `bin/mca-init-day0-kiac_mca.sh:5069-5114`.
- **Go lu** : `internal/platform/day0/verify.go:252-258`, `:488-514`.

Les six conditions vérifiées sont les mêmes. Écarts :

1. **H117 — relevé affiché.** Référence : `mca-init-day0-kiac_mca.sh:5108`, les lignes du Job (`GATE-WAIT`, `BLOCKED …`, `REACHABLE …`, `NO-TOKEN`) sont affichées. Go : `verify.go:501-513`, rien n'est affiché.
2. **H118 — cause de l'échec.** Référence : `mca-init-day0-kiac_mca.sh:5110-5112`, « le worker atteint … (NetworkPolicy non appliquée ?) », « le worker n'atteint pas le contrôleur (nécessaire pour ses rapports) », « un token de ServiceAccount est monté », tous les défauts listés. Go : `verify.go:506-510`, « ligne attendue absente (…) », arrêt au premier défaut.

## `--verify`, famille 8 — préflight oMLX

- **Référence lue** : `bin/mca-init-day0-kiac_mca.sh:4921-4975`, `:6101-6109`.
- **Go lu** : `internal/platform/day0/verify.go:260-272`, `:516-575`.

Les trois issues (réussi, non joué, échec) et leurs conditions sont les mêmes. Écart :

1. **H119 — oMLX relancé avant l'essai.** Référence : `mca-init-day0-kiac_mca.sh:4930`, `omlx_relancer_si_besoin`. Go : absent (voir H52).

## `--verify`, famille 9 — santé de la production

- **Référence lue** : `bin/mca-init-day0-kiac_mca.sh:4631-4652`.
- **Go lu** : `internal/platform/day0/verify.go:276-279`, `:577-602`.

Écarts :

1. **H120 — Deployment absent.** Référence : `mca-init-day0-kiac_mca.sh:4641-4650`. Espace de noms présent mais Deployment absent ou illisible : échec « pod non prêt ou image non épinglée par digest ». Go : `verify.go:588-593`, avertissement « aucune promotion encore effectuée », sans échec.
2. **H121 — précision de l'avertissement.** Référence : `mca-init-day0-kiac_mca.sh:4645`, « (image …, 0 réplique) : normal avant la première PR validée ». Go : `verify.go:591`, sans cette précision.

## `teardown`, `teardown-purge-images`, `teardown-check` — `bin/teardown_mca.sh [--purge-images] [--check]`

- **Référence lue** : `bin/teardown_mca.sh:1-362`.
- **Go lu** : `internal/platform/ops/reset_teardown.go:34-41`, `:178-282`, `:326-576`, `internal/platform/drivers/mac_kiac.go:293-325`.
**Retrait de la plateforme possédée relu en F0-bis.** Référence `bin/teardown_mca.sh:307-339`, `code/mca/acceptance/gitops.sh:439-463,624-711,765-784,836-855`, `gitops_prepare.py:703-728,937-1074`. Go `internal/platform/ops/reset_teardown.go:444-535`, `internal/acceptance/gitops/prepare_tx.go:182-204,346-405,509-520,623-661`, `prepare_core.go:1592-1643,2159-2515`. Dans la transaction, les deux valident la réservation avant et sous verrou, contrôlent le propriétaire, le clone, le cache et l’inventaire, redémarrent le pair arrêté pour relire sa trace, restaurent la source, persistent la phase de retrait, vérifient la disparition du cluster, puis vérifient les restes avant de retirer profil, dossiers, triplet et réservation. Une reprise refuse un cluster réapparu ou des fichiers modifiés.

1. **H205 — verrou sans réservation.** Bash exécute toute désinstallation extérieure sous le verrou de transaction (`:313-322` du lanceur). Go ne prend ce verrou que si `gitops-test.json` existe (`reset_teardown.go:444-448,484-499`). Une réservation en cours de création peut coïncider avec la destruction locale.
2. **H206 — identité configurée du pair.** Bash transmet nom, contexte et dossier, refuse un triplet incomplet ou différent de la réservation et conserve un pair manuel (`gitops.sh:439-444,704-712`). Le lanceur Go omet les trois champs que compare la transaction (`reset_teardown.go:485-494`, `prepare_tx.go:184-186,509-520`). Une incohérence peut passer inaperçue à cette étape.
3. **H207 — confirmation interactive.** Bash transmet le nom confirmé dans `CONFIRM_DESTROY` et indique si le terminal est disponible (`teardown_mca.sh:307-322`, `gitops.sh:439-443`). Go garde la réponse dans une variable locale et omet `OwnerTTY`. Avec réservation et confirmation tapée, la transaction relit la variable d’environnement et refuse (`reset_teardown.go:466-495`, `prepare_tx.go:623-627`).
4. **H208 — opération enfant.** Bash exige la preuve de l’opération du pair ou du parent avant d’entrer dans le corps de destruction (`teardown_mca.sh:313-319`). Go utilise la présence de ces variables pour sauter la transaction et passe au corps local sans ces deux vérifications spécifiques (`reset_teardown.go:479-513`).
5. **H209 — exécution du corps propriétaire.** Bash rend directement le code de la transaction après avoir exécuté une fois le corps sous verrou (`teardown_mca.sh:320-325`). Go appelle encore les scripts Bash de démarrage et désinstallation du pair et celui du propriétaire via `prepare_core.go:1580-1643,2389-2448`. Après un retour zéro, le lanceur Go enchaîne une seconde destruction locale hors verrou (`reset_teardown.go:493-514`). Un kit sans ces scripts échoue avant ce retour.
6. **H210 — profil local refusé.** La référence garde le profil sans titre de propriété, occupé ou dont le navigateur ne se ferme pas et signale l’échec (`console/navigateurs.py:125-168`, `teardown_mca.sh:330-338`). L’utilitaire Go porte ces refus, mais son appelant local tente alors un effacement récursif et rend le succès si cet effacement réussit (`gitops/navigateurs.go:210-235`, `reset_teardown.go:524-532`). Le chemin de retrait du profil du pair propage bien le refus.

Socle : H03. La suppression du cluster porte les écarts de `day0-destroy` (H61 à H64) : Go appelle `drv.Delete` et `cleanupClusterArtifacts` (`reset_teardown.go:509-513`) là où la référence appelle `--destroy` (`teardown_mca.sh:321`).

Écarts :

1. **H122 — « Ce qui reste sur le Mac ».** Référence : `teardown_mca.sh:200-253`, affiché par `--check` (`:195`) et à la fin de toute désinstallation (`:361`). Pour chaque élément présent, la commande exacte pour l'enlever soi-même : formules et applications du `Brewfile` avec leur version, `container` (Homebrew ou paquet d'Apple), builder de `container` (≈ 23 Go), oMLX, modèle rangé par MCA, copie des réglages d'oMLX, copie d'oMLX interrompue, données d'oMLX, anciens fichiers de clé mis de côté, données de `kiac`, ligne Homebrew du shell, Homebrew ; puis la taille de chaque dossier gardé pour réinstaller. Go : absent ; `--check` liste les dossiers gardés sans leur taille (`reset_teardown.go:418-423`), la désinstallation réelle ne liste rien.
2. **H123 — `--check` : état du cluster.** Référence : `teardown_mca.sh:165-180` distingue le moteur arrêté (« la désinstallation le démarrera pour le chercher »), `kiac` absent (machines enlevées par `container`, noms donnés), `container` absent, `kiac` muet (« la désinstallation s'arrêtera sans rien supprimer »). Go : `reset_teardown.go:376-379`, une ligne seulement si le cluster est listé.
3. **H124 — `--check` : contextes kubectl.** Référence : `teardown_mca.sh:184-185`, « contextes kubectl : … ». Go : absent.
4. **H125 — aide.** Référence : `teardown_mca.sh:2-33` (ce qui n'est jamais enlevé, les deux fichiers effacés après le cluster et la façon de les sauvegarder, les codes de sortie, `MCA_TEARDOWN_SANS_RESTE`, la confirmation). Go : `reset_teardown.go:34-41`, quatre lignes.
5. **H126 — place disque après la purge.** Référence : `teardown_mca.sh:345`, `container system df`. Go : absent.

## `remise-a-zero-plateforme` — `bin/reset_mca.sh platform`

- **Référence lue** : `bin/reset_mca.sh:1-96`.
- **Go lu** : `internal/platform/ops/reset_teardown.go:19-176`.

Socle : H03. Les quatre temps, leurs titres, la confirmation, les messages et les codes sont les mêmes : **conforme** en propre. La commande enchaîne `teardown`, l'installation, `--finalize` et `--verify` : elle porte leurs écarts.

## `setup` et `setup-check` — `bin/setup_mca.sh [--check]`

- **Référence lue** : `bin/setup_mca.sh:1-50` (aide, réglages), `:104-125` (points bloquants du Mac), `:887-1008` (verdict, Pause, compte rendu, déroulé) ; liste des fonctions `:51-952`.
- **Go lu** : `internal/platform/ops/setup.go:20-27`, `:100-160`, `:262-455` ; messages des étapes 8 à 13 (`:161-260`) par recherche ciblée.
- **Sans équivalent Go** : les étapes 1 à 7 de la référence (`bin/setup_mca.sh:126-886`, Homebrew, outils, moteur, console, téléchargements, oMLX, adresse) : elles n'ont pas d'équivalent Go à comparer (H127).
- **Relu en F0-bis** : l'état affiché par `--check` et avant l'installation (`afficher_etat`, `:346-447`, `omlx_bloquants`, `:300-325`) face à `evaluateSetupState` et `checkOMLXBlockers` (`setup.go:300-455`).

Socle : H03.

Écarts :

1. **H127 — étapes 1 à 7 de l'installation.** Référence : `bin/setup_mca.sh:961-970`. Sur un Mac neuf, la commande installe Homebrew, les outils de `config/Brewfile` (versions minimales contrôlées), le moteur `container` (noyau, Rosetta 2), la console, les gros téléchargements de `config/downloads.txt` (empreintes contrôlées), oMLX (application, clé, écoute sur l'adresse des machines, modèle, préflight local), puis règle l'adresse. Go : `setup.go:156-159` commence à l'étape 8 (« cache → Day-0 → finalize → verify → Pause ») ; les outils manquants sont listés « à faire » (`:389-394`) et jamais installés. Cas : `setup` sur un Mac neuf : la référence installe tout, Go rend NO-GO (`container`, `kiac` et `kubectl` absents sont bloquants, `:368-371`).
2. **H128 — points bloquants du Mac.** Référence : `bin/setup_mca.sh:104-125`. Puce Intel, place disque minimale, utilisateur non administrateur, sites de téléchargement injoignables, outils de développement d'Apple absents ; avertissement si macOS n'est pas la version vérifiée. Go : absents (`setup.go:364-455`).
3. **H129 — clé d'oMLX saisie.** Référence : `bin/setup_mca.sh:955-958`, `:448-471`. Quand l'absence de clé d'oMLX est le seul point bloquant, la clé est demandée au terminal juste avant « Installer ? ». Go : `setup.go:349-355`, point bloquant sans saisie.
4. **H130 — `--check` : les treize étapes.** Référence : `bin/setup_mca.sh:472-483`, `:346-447`. Pour chaque étape, « prêt » ou « à faire » avec la commande exacte. Go : `setup.go:364-455`, prérequis du pilote, cache, Day-0, jeton et Pause seulement.
5. **H131 — compte rendu d'installation.** Référence : `bin/setup_mca.sh:932-951`. Nom du Mac, version de macOS, versions des outils, d'oMLX et de Python, écarts avec le Mac de référence, durée de chacune des treize étapes et durée totale, verdict. Go : `setup.go:150-155`, date, pilote et verdict.
6. **H132 — état final illisible.** Référence : `bin/setup_mca.sh:919`, `:987-989`, état relu vide : « inconnu », compte rendu ROUGE, code 1. Go : `setup.go:269-274` le remplace par « pause » (ou l'état gardé) : compte rendu VERT, code 0.
7. **H133 — aide.** Référence : `bin/setup_mca.sh:2-12` (ce qui est installé, reprise après interruption, `CONFIRM_SETUP=1`, codes de sortie, usages du mot de passe du Mac). Go : `setup.go:20-27`, trois lignes.

Complété en F0-bis :

8. **H176 — adresse du Mac vue des machines.** Référence : `bin/setup_mca.sh:418-427`, point bloquant si la passerelle des machines virtuelles diffère de l'hôte d'`OMLX_BASE_URL` (« les machines virtuelles voient le Mac en …, config/mca.env dit … : corrigez OMLX_BASE_URL »). Go : absent de `setup.go:364-455`. Cas : réseau de `container` renuméroté : la référence bloque avant l'installation, Go installe une plateforme dont les réparations par l'IA n'atteindront pas oMLX.
9. **H177 — port du réseau local déjà pris.** Référence : `:429-440`, avant la création du cluster et si la plateforme figure dans `MCA_LAN_COMPUTERS`, point bloquant si le port `MCA_LAN_PORT` du Mac est pris (programme et numéro de processus, geste), sinon « le port … du Mac est libre ». Go : absent. Cas : autre programme à l'écoute sur 30080 : la référence bloque, Go crée un cluster dont le port ne pourra pas être publié.
10. **H178 — points bloquants d'un oMLX déjà là.** Référence : `omlx_bloquants` (`:300-325`) : dossier de modèles absent ou disque non branché, place libre insuffisante pour le modèle, et, pour le port, le geste « changez le port dans oMLX, ou OMLX_BASE_URL … (MCA ne change pas le port d'un oMLX qui sert à d'autres usages) ». Go : `checkOMLXBlockers` (`setup.go:300-361`), clé et port seulement, port sans geste. Cas : modèle à télécharger sur un disque externe débranché.
11. **H179 — état gardé et étapes 11 et 12.** Référence : `:442-447`, « 13/13 Pause : non, laissée en … (les mises à jour de sécurité continuent ; un test n'est pas interrompu) », et les étapes « 11/13 Plateforme, phase 2 » et « 12/13 Verdict ». Go : `setup.go:446-454`, « Pause (laissée en …) » sans la conséquence, et ni phase 2 ni verdict dans l'état (voir aussi H130).

La question « Lancer le Quick Start de recette ? » (`:905-907`) relève de la partie « Tests » (décision 24) : non retenue.

## `script1`, `script1-controller`, `script1-delete-builder` — `bin/offline_images_download_script_kiac_mca.sh [--only controller] [--delete-builder]`

- **Référence lue** : `bin/offline_images_download_script_kiac_mca.sh:1-30` (options), `:390-447` (prérequis, contrôles statiques), `:449-456`, `:508-524` (détection de dérive), `:695-704` (ressources), `:720-774` (archives périmées, sommes, builder, résumé).
- **Go lu** : `internal/platform/ops/offline.go:292-303`, `:855-965`, `:1228-1239`, `:1465-1482`, par recherche ciblée des contrôles et des messages de la référence.
**Construction relue en F0-bis.** Référence `bin/offline_images_download_script_kiac_mca.sh:31-389,525-749`. Go `internal/platform/ops/offline.go:202-854,966-1463`. Sur Mac, les deux sélectionnent les images UI selon l’option et le contrat, assemblent les contextes par rôle, étiquettent les sources, démarrent le builder et, en mode complet, réutilisent l’image ou l’archive à jour. Ils se replient sur crane après un échec du pull natif, exportent pour l’architecture visée, vérifient et réimportent, contrôlent la capacité du magasin à réexporter et inscrivent archive et digest dans le manifeste. Le verrou comporte charts, paquets, références par rôle, sources et digests. Les images Go dédiées relèvent de C-bis.

1. **H219 — environnement du téléchargement.** Bash crée des configurations de registre et Helm temporaires, avec un registre sans authentification (`:183-195`). Go hérite de l’environnement lors des pulls (`offline.go:614-628,1076-1086`). Les réglages du compte courant peuvent changer le résultat. Bash règle le délai du pull natif par `PULL_TIMEOUT` (240 s par défaut), Go fixe cinq minutes.
2. **H220 — informations du build.** Bash affiche l’ancienne empreinte lors d’une reconstruction et signale l’image UI ignorée (`:353-380,564-575`). Go affiche seulement l’empreinte courante et omet silencieusement le rôle UI désactivé (`offline.go:263-280,989-1016,1047-1064`).
3. **H221 — provenance dans le verrou.** Bash inscrit la valeur effectivement lue sur chaque image et avertit si elle manque (`:665-689`). Go remplace l’étiquette illisible par l’empreinte attendue (`offline.go:484-496,1184-1192`). Une image dont la provenance n’a pas pu être relue peut paraître vérifiée.
4. **H222 — publication du manifeste.** Bash renomme le manifeste temporaire après la boucle (`:580-582,651-655`). Go ouvre le fichier définitif en écriture (`offline.go:1163-1171,1344-1351`). Une interruption pendant l’écriture peut laisser un manifeste tronqué.
5. **H223 — reconstruction ciblée.** Bash compare le label et peut sauter la construction ou réimporter l’archive (`:353-370,559-563`). Go construit et exporte systématiquement le contrôleur puis le recharge, sans l’essai final de réexport du magasin appliqué en Bash (`offline.go:1288-1325` contre `:642-648`).
6. **H224 — contrôle des autres lignes en mode ciblé.** Pour chaque autre image attendue, Bash exige sa ligne dans le manifeste et le verrou avant de la reprendre (`:329-335,590-599`). Go recopie les lignes déjà présentes (`offline.go:1255-1271,1326-1417`). Un couple de fichiers non vides auquel manque une image reste incomplet après un succès.
7. **H225 — ressources, archives périmées et sommes en mode ciblé.** Bash reconstruit les ressources avec le nouveau verrou, enlève chaque archive locale obsolète puis vérifie les sommes générées (`:703-739`). Go retire les seules anciennes références contrôleur connues du verrou et régénère les sommes sans les relire ni reconstruire les ressources (`offline.go:1419-1463`). Le verrou embarqué peut dater du cache précédent.
8. **H226 — contenu de l’archive des ressources.** Bash copie les arbres par tar, conserve les répertoires vides et les liens symboliques et énumère les fichiers texte qui déclenchent le contrôle de secret (`:211-219,703-720`). Go omet les entrées de répertoire, suit les liens vers les fichiers, accepte un arbre source absent dans `addTree` et s’arrête au premier motif (`offline.go:758-850`). Le contenu et le nombre d’entrées peuvent différer.

Les trois options, leurs refus et la libération du builder sont les mêmes. Écarts :

1. **H134 — détection de dérive.** Référence : `offline_images_download_script_kiac_mca.sh:449-523`. Les images réellement exigées par les charts, les manifestes, les pipelines et les Dockerfiles sont comparées à la liste du cache ; « ⚠ image exigée mais ABSENTE de la liste : … » pour chacune, arrêt si `STRICT_DRIFT=1`, sinon « Aucune dérive ». Go : absent de `offline.go`. Cas : image ajoutée à un chart sans l'ajouter au cache : l'installation hors ligne échouera plus tard, sans alerte à la préparation.
2. **H135 — étiquette `latest` interdite.** Référence : `offline_images_download_script_kiac_mca.sh:429-441`, recherche de `:latest` et `@latest` dans les ressources, arrêt en erreur. Go : absent de `offline.go`. Le test unitaire Python du même bloc (`:424-428`) n'a pas d'objet en Go.
3. **H136 — `package-lock.json` de `demo-app` vide.** Référence : `offline_images_download_script_kiac_mca.sh:697-699` tente de le régénérer (`npm install --package-lock-only`) avant de le contrôler s’il existe mais est vide. S’il manque dès le prérequis `:412-416`, Bash s’arrête déjà. Go : `offline.go:728-731`, erreur « absent ou vide ».
4. **H137 — résumé de fin.** Référence : `offline_images_download_script_kiac_mca.sh:760-766`, taille du cache (`du -sh`) et rappel « ce cache couvre les IMAGES et les ressources. Renovate, OSV, npm et pip exigent encore un accès réseau à l'exécution ». Go : `offline.go:1235-1237`, « CACHE PRÊT » et le nombre d'images.
5. **H138 — builder déjà absent ou arrêté.** Référence : `offline_images_download_script_kiac_mca.sh:751-753`, « builder déjà absent », « builder déjà arrêté ». Go : `offline.go:1473-1480`, rien n'est dit dans ces deux cas.

## `recette-etat` et `etat-format` — `bin/acceptance_mca.sh status [NOM] [--json]`, `python3 code/mca/acceptance/etat_format.py FICHIER.json [--json]`

Relu en F0-bis (Claude Opus 5.5).

- **Référence lue** : `bin/acceptance_mca.sh:95-145` (chargement), `:365-381` (`accelerer_etat`), `:488-498` (`panne_etat`), `:521-528` (`need_cluster`), `:535-537` (`state_json`), `:1562-1655` (`etat_pannes_actives`, `etat_noeuds`, `etat_woodpecker`), `:1656-1670` (`etat_commentaires`), `:1716-1752` (`projet_etat`) ; `bin/mca-init-day0-kiac_mca.sh:281`, `:5120-5130` (jeton Woodpecker) ; `code/mca/acceptance/etat_format.py:1-335`.
- **Go lu** : `cmd/mca-acceptance/main.go:1-60`, `internal/acceptance/project/project.go:120-300` (configuration, préalables), `:1339-1531` (`ObserveStatus`) ; `cmd/mca-tools/main.go:37`, `internal/tools/etatformat/etatformat.go:1114-1918` (`PRsToComment`, `Build`, `Render`, `Main`).
- **Hors périmètre, non retenu** : les projections propres à `demo-mcs-public` (`public_production`, `sha_fusion`, `etapes` des pipelines, C-091 dans `tests-perimeter.md`).

`etat-format` : **conforme**. L'outil Go reprend la liste blanche des rubriques, la sélection des PR dont on lit les commentaires, le type déduit de la première ligne, les failles restantes, les conditions et les textes de chaque ligne, le JSON, les messages d'erreur et les codes.

`recette-etat`, écarts :

1. **H171 — rubriques jamais relevées.** Référence : `acceptance_mca.sh:1721` (mode accéléré, `accelerer_etat`), `:1744` (pannes simulées, `panne_etat`), `:1727` (pannes actives), `:1728` (nœuds prêts), `:1738` (espaces de noms de préproduction), `:1739` (état de la plateforme, depuis quand, fin de test prévue), `:1741` (dernier Job Renovate : réussi, ÉCHEC ou en cours, et heure), `:1743` (Jobs de réparation du projet). Go : `project.go:1487-1505` les pose vides ou nuls. Effet : ni ligne « --- Plateforme : EN PAUSE | EN PRODUCTION | EN TEST depuis le … ; fin du test programmée à … », ni ligne du mode accéléré, ni tableau des pannes simulées ; « Préproductions actives : 0 », « Dernier passage de Renovate (Job) : (aucun) » et « Jobs de réparation : (aucun) » quel que soit l'état ; en JSON, `tempo`, `pannes`, `pannes_actives`, `preproductions`, `renovate_job`, `jobs_reparation`, `noeuds` et `plateforme` vides ou nuls. Cas : tout `status`, notamment pendant qu'une PR a sa préproduction ou qu'un passage de Renovate tourne.
2. **H172 — préalables de lecture.** Référence : `need_cluster` (`:521-528`) refuse si l'API ne répond pas (« plateforme arrêtée : … start »), contrôle la propriété en lecture (avertissement « Attention : plateforme installée depuis … », refus code 2) et exige le jeton du contrôleur (« jeton du contrôleur introuvable (Secret mca-system/mca-forgejo-token) : relancez --finalize. »). Go : `project.go:236-252`, contexte seul ; jeton lu s'il existe, sinon rien n'est dit. Cas : plateforme arrêtée ou jeton absent : la référence dit pourquoi elle s'arrête, Go échoue plus loin sur une requête.
3. **H173 — configuration de la plateforme non chargée.** Référence : `acceptance_mca.sh:140` charge le Day-0, donc `config/mca.env`, les secrets et l'identité du dossier (`.local/fast.env`) : contexte `mca-cluster-context`, jeton Woodpecker dans `.local/secrets/woodpecker-token.txt` (`mca-init-day0-kiac_mca.sh:281`), contrôlé par `GET /user` (`:5120-5130`). Go : `project.go:130-160` ne lit que l'environnement du processus : contexte `mca-cluster` par défaut, jeton Woodpecker par `WOODPECKER_TOKEN` ou `WOODPECKER_TOKEN_FILE` seulement, sans contrôle. Cas : `mca-acceptance status` lancé au terminal depuis le dossier de la plateforme : Go vise un contexte qui n'existe pas, et ne relève jamais les pipelines (« jeton Woodpecker absent ou refusé »).

## `check-all` — `bin/check_all.sh`

- **Référence lue** : `bin/check_all.sh:1-70`, en-tête de `code/mca/tools/lancer_controles.py:1-25`.
- **Go lu** : `internal/check/check.go:12-41`, `internal/check/checkall.go:51-152`, verdicts `:329-402`.

Les contrôles joués diffèrent par décision : ceux de la référence portent sur le code Bash et Python, ceux de `mca-check` sur le code Go (question 19 de `design.md`, contrats C-136 et C-144). Verdicts (« TOUS LES CONTRÔLES SONT VERTS », « CONTRÔLE CIBLÉ VERT … »), options `--sequentiel` et `--no-auto-container` et codes de sortie sont repris. Écarts :

1. **H139 — un seul contrôle à la fois.** Référence : `lancer_controles.py:11-12`, verrou sur `/tmp/mca-check-all.lock` : un second lancement attend ou refuse. Go : aucun verrou dans `internal/check`. Cas : deux contrôles complets lancés en même temps sur la machine.
2. **H140 — `--cible`.** Référence : `bin/check_all.sh:5-6`, `--cible` sans argument choisit lui-même les tests en lien avec les modifications (carte des tests). Go : `checkall.go:62-71`, `:309`, `--cible` attend des noms d'unités ; sans nom, tout est joué.
3. **H141 — nombre de processus.** Référence : `bin/check_all.sh:9`, variable `MCA_CHECK_PROCESSUS`. Go : option `--processus` seule (`checkall.go:98-117`) ; la variable n'est pas lue.

## `llm-preflight` — `python3 code/mca/workers/llm_preflight.py`

- **Référence lue** : `code/mca/workers/llm_preflight.py:1-237`.
- **Go lu** : `cmd/mca-llm-preflight/main.go:1-15`, `internal/llmpreflight/llmpreflight.go:1-419`.

Verdict : **conforme**. Mêmes réglages lus (adresse, clé nettoyée de ses sauts de ligne, modèles et repli), mêmes quatre contrôles dans le même ordre, mêmes lignes affichées, mêmes codes (0, 1, 3 pour oMLX indisponible), même distinction entre clé invalide, clé refusée et serveur injoignable.

## `console`, `console-installer`, `console-verifier` — `bin/console_mca.sh [--installer|--verifier]`

- **Référence lue** : `bin/console_mca.sh:99-137` (`--verifier`, lancement).
- **Go lu** : `internal/console/cli.go:100-165`.
**Console hors Tests relue en F0-bis.** Chemin réel depuis `console.py:205-260,278-344`, `ui/app.py:35-132` et `ui/ecrans.py:229-715,2028-2960` face à `internal/console/cli.go:38-80,128-163` et `tui.go:141-1087`. La comparaison porte sur les gestes qu’un opérateur atteint dans l’écran. La présence d’une fonction Go qui sait faire le geste ne suffit pas si l’écran ne l’appelle pas.

**Catalogue, manuel et préparation.** `catalogue.py:35-151`, `manuel.py:17-125`, `lancement.py:52-206` face à `catalogue.go:96-228,299-389,405-530`, `manuel.go` (de `LireManuel` à `TitreFamille`) et `lancement.go:70-326`. Lecture du TOML dans l’ordre, validation des champs et des paramètres, extraction de l’index, des pastilles et de l’ancre, traitement du séparateur échappé et des titres hors blocs de code. Les deux extraient le paragraphe jusqu’au prochain titre de même niveau ou supérieur. Le filtrage des commandes réservées aux Tests est prévu. Les deux construisent un argv, vérifient les paramètres, refusent `--oui`, créent un dossier de session et un journal et distinguent confirmation interne, commande verte, oui/non et mot à taper.

1. **H227 — accueil pendant le relevé.** Python ouvre l’écran, affiche l’attente et relève l’état dans un fil de travail (`ecrans.py:243-303`). Go appelle le relevé réel dans le constructeur avant de lancer le programme interactif (`tui.go:185-192,1035-1070`). Une sonde lente retarde le premier écran.
2. **H228 — identité et sélection.** Python montre identité et état, replace le curseur sur une entrée active et la fait défiler à vue (`ecrans.py:302-328`, `plateforme.py:393-424`). Go rend la ligne d’état seule et permet de sélectionner un geste verrouillé, dont le refus n’arrive qu’à Entrée (`tui.go:194-211,376-411,840-865`).
3. **H229 — panneau d’exploitation.** Avant le geste, Python indique effets, pertes, durée, travail en cours pour Arrêter, et offre Lancer/Annuler ou Oui/Non avec refus présélectionné (`ecrans.py:341-359,2221-2309`, `plateforme.py:302-391`). Go saute au flux générique du catalogue, sans demande de relevé du travail ni explication propre au geste (`tui.go:426-439,553-574`).
4. **H230 — démarrage préalable.** Python annonce Démarrer avec sa durée estimée, puis n’ouvre l’exécution suivante qu’après succès sans interruption (`ecrans.py:2494-2509,2922-2949`). Go prépare seulement la commande sélectionnée (`tui.go:429-438,651-672`). L’enchaînement et son bilan disparaissent de l’écran.
5. **H231 — en-tête des autres Mac.** En présence d’un pair JOIGNABLE, Python observe les gouvernances par la session LAN et enrichit la ligne de chaque pair (`plateforme.py:217-229,747-765`). Go demande le status Day-0 local et cherche une table `gouvernances` dans un rapport individuel (`plateforme.go:1219-1258`, `day0/governance.go:742-754`). Il peut afficher le Mac distant sans son verdict.
6. **H232 — candidats master.** Python vérifie dossier et lien et propose les plateformes observées, avec le master par défaut en tête s’il est connecté (`plateforme.py:681-693,725-734`). Go lit `--lan-check --json` et revient à une liste prédéfinie si aucune plateforme n’est extraite (`plateforme.go:1261-1298`). La liste affichée peut inclure un Mac non observé.
7. **H233 — comparaison avant confirmation.** Python lance la comparaison en fond à la sélection et affiche le résultat ou la cause de son indisponibilité avant le choix Oui/Non (`ecrans.py:399-433`). Go réserve la comparaison à la touche d, l’exécute dans le gestionnaire clavier et permet Entrée sans aperçu (`tui.go:442-476`). Ce constat porte sur la lecture montrée à l’opérateur.
8. **H234 — filtre des commandes.** Python conserve les entrées où chaque mot se trouve dans l’ensemble ID, commande et rôle du manuel, puis regroupe par numéro de famille (`ecrans.py:562-581`). Go recherche la chaîne entière dans un seul des champs ID, index ou argv et parcourt le catalogue dans son ordre initial (`tui.go:479-494,882-915`).
9. **H235 — détail et manuel.** Python présente au survol de la sélection le rôle, le risque, la durée et le paragraphe mis en forme, puis F1 ouvre la lecture défilable (`ecrans.py:463-530,585-598`). Go affiche ID et index, puis le texte Markdown brut sur F1. Seul Échap est géré dans cet écran (`tui.go:329-337,518-545,882-920`). Un paragraphe plus long que le terminal ne se parcourt pas.
10. **H236 — formulaire.** Python propose les projets locaux, les choix autorisés et la saisie, puis permet de revenir avant confirmation (`ecrans.py:610-645,2066-2150`, `lancement.py:81-108`). Depuis la liste Go transmet toujours des valeurs nulles à la validation (`tui.go:544-563`, `execution.go:426-461`). Une commande avec NOM obligatoire, comme le retrait de projet, est inaccessible par ce parcours.
11. **H237 — entrée console.** Python affiche « déjà dans la console » et ne lance rien (`ecrans.py:597-618`). Le catalogue rend cette entrée lançable. Go lui applique le flux ordinaire et résout la commande vers son propre binaire (`tui.go:545-574`, `execution.go:270-275`).
12. **H238 — sortie en direct.** L’écran Python reçoit chaque ligne, suit le journal, compte les nouvelles lignes quand l’opérateur remonte et affiche durée et activité (`ecrans.py:2390-2454,2510-2562`). Le chemin réel Go donne un rappel nul à l’exécuteur et attend la fin pour transférer les dernières lignes à l’écran (`tui.go:267-285,711-717,990-1015`). Le fichier reçoit les lignes pendant l’opération.
13. **H239 — interruption effective.** Ctrl+C envoie l’interruption au groupe en Python. Échap ou Quitter offre de l’interrompre ou de continuer, puis attend la fin (`execution.py:275-337`, `ecrans.py:2585-2628`). Go bascule seulement `execRunning` à faux sur Ctrl+C. L’objet d’exécution appartient à la fonction de fond (`tui.go:307-325,711-717`). L’écran peut annoncer l’interruption puis autoriser la sortie pendant que le processus travaille encore.
14. **H240 — bilan de vérification.** Pour `--verify`, Python conserve le bloc « ÉCHECS ET ACTIONS » même si plus de vingt lignes suivent (`execution.py:423-437,489-497`). Go ne conserve que la fin de la sortie dans le résultat (`execution.go:955-970,1057-1068`). Une action corrective peut manquer dans le bilan retourné.
15. **H241 — terminal rendu à une commande.** Python recopie la sortie avec `script` si disponible, indique le repli sinon, calcule la durée, reprend les dernières lignes et reconnaît l’interruption (`console.py:218-260`, `execution.py:526-600`). La TUI Go branche le processus directement au terminal puis ne remonte que son code (`tui.go:672-698`). La session peut contenir un journal vide et une durée nulle.
16. **H242 — erreur de lancement ou d’historique.** Python consigne le défaut de lancement avec le code 127, le chemin du journal et avertit si l’écriture de l’historique échoue (`ecrans.py:2472-2498`). Selon le chemin, Go revient sans entrée après un échec de résolution ou convertit l’erreur en code 1. Les erreurs d’enregistrement JSONL sont ignorées (`tui.go:271-286,682-689`, `lancement.go:287-312`).
17. **H243 — tickets et filtre.** Python relit les tickets à chaque retour et montre les trois listes, la légende, le message si le dossier issues manque et les résultats vides (`ecrans.py:2695-2749`). Go charge une fois et n’affiche que les titres des colonnes inactives (`tui.go:420-427,918-952`). Une modification du ticket après ouverture n’actualise pas sa ligne.
18. **H244 — fiche du ticket.** Les deux savent trier les numéros, écarter les fichiers cachés, formater les cases et reconnaître binaire ou Markdown de plus de 200 Ko (`tickets.py:54-182`, `tickets.go:80-343`). Python affiche colonne et étiquettes dans l’en-tête et rend le Markdown. Go écrit le nom du fichier et vingt lignes de texte sans rendu Markdown ni ces métadonnées d’en-tête (`ecrans.py:2811-2900`, `tui.go:951-981`).
19. **H245 — fermeture des relevés.** Les deux bornent les lectures et ferment le groupe de processus. Python signale les erreurs de fermeture et rend 1 (`releve.py:62-210`, `console.py:308-321`). Go ignore le résultat de la fermeture différée dans le lanceur (`releve.go:99-153`, `tui.go:1035-1039`).
20. **H246 — blancs Unicode dans le manuel.** Python réduit les suites d’espaces Unicode lors de la normalisation de l’index (`manuel.py:30-34`). L’expression régulière Go utilise la classe ASCII `\s` (`manuel.go:31,47-50`). Un espace insécable interne reste dans la cellule normalisée.

Pour le lanceur : `--installer` et `--verifier` préparent et contrôlent, dans la référence, l'environnement Python de Textual (`bin/console_mca.sh:47-118`), qui n'a pas d'objet pour un binaire Go ; Go répond « Console MCA Go autonome prête » (`cli.go:116-125`) et contrôle notamment le manuel et son index (`cli.go:100-112`), avec le même verdict « GO : la console peut être lancée » ou « NO-GO ». Les refus d'option sont les mêmes. Aucun écart retenu sur le lanceur.

## Constat hors des 45 commandes

Relevé au passage, hors du catalogue de `commands.md` :

1. **H142 — `--adopt-platform`.** Référence : `code/mca/tools/platform_folder.sh:280-304`. La trace du cluster est lue d'abord ; si elle désigne un autre dossier, refus « déjà installée depuis … » ; si l'API est muette, la plateforme est démarrée avant de décider. Go : `internal/platform/day0/owner.go:664-676` et `:182-216` écrit le reçu puis remplace la ConfigMap `mca-installation` par l'identité de ce dossier, sans lire la trace existante ni démarrer la plateforme. Cas : `CONFIRM_ADOPT=<nom> … --adopt-platform` lancé depuis un autre dossier que celui de l'installation : Go lui donne la propriété de la plateforme.

## Décompte, arbitrage et limites

### Décompte

**F0-bis** (décompte tenu à jour à chaque publication) :

- **108 écarts de plus**, H145 à H252 : les sept commandes de gouvernance (H145 à H170), `recette-etat` (H171 à H173), le tirage du registre de `--verify` (H174, H175) et l'état de `setup --check` (H176 à H179), la Pause et la remise à zéro interne de l’arrêt (H180 à H196), le retrait d’un projet déclaré (H197 à H204), la désinstallation avec pair ou profil (H205 à H210), la collecte de gouvernance et les relevés JSON (H211 à H218), construction du cache (H219 à H226) et console hors Tests (H227 à H246), puis réinstallation du dépôt d’infra (H247 à H249) et requête au contrôleur (H250 à H252).
- **Couverture à la fin de F0-bis** — 45 commandes et neuf familles de `--verify`. F0 et F0-bis totalisent 252 constats numérotés, dont H142 hors des 45 commandes. Cette reprise ajoute 73 constats (H180 à H252).
- **Conformes** : `etat-format` ; en propre, l'outil de comparaison de `--governance-diff` (`governancediff.go` face à `governance_diff.py`), l'écart H161 tenant au choix de l'adresse, en amont de l'outil.
- **Arbitré** : H162 (Option A, refus conservé sur le slave en Go, hors F1-6). Aucun arbitrage supplémentaire identifié dans H180 à H252.

**F0** :

- **144 écarts** numérotés H01 à H144, dont un hors des 45 commandes (H142, `--adopt-platform`).

**Réception de F1-1** : un écart de plus, H253 (`day0-destroy`), relevé par la supervision dans le diff de F1-1 et rattaché à ce sous-lot.
- **Commandes** : 36 des 45 ont été relues, dont 16 en partie (la section dit ce qui manque ; pour `console`, seul le lanceur) ; 9 n'ont pas été relues et n'ont aucun verdict.
- **Familles de `--verify`** : les neuf ont été relues, la sixième en partie ; 19 écarts propres (H103 à H121) et 4 communs (H99 à H102).
- **Conformes** : `forgejo-restore-moteur`, `llm-preflight`, la famille 5 de `--verify` ; conformes en propre, écarts du socle mis à part : `remise-a-zero-plateforme`, `plateforme-pause`, le lanceur de `console-installer` et de `console-verifier`.
- **Déjà prévus par F1** : H71 (pare-feu, F1.a), H107 (base des failles, F1.b), le rappel des mots de passe cité en H58 et H101 (F1.c), et, parmi les écarts « déjà visibles » de `plan.md`, H78 (Mac introuvable), H99 (nombres du verdict), H104 et H105 (protections : le contrôle est fait, le texte seul est réduit), H108 (date de la Pause).

Répartition :

| Groupe | Écarts | Nombre |
|---|---|---:|
| Socle : dossier, propriété, confirmation | H01 à H04 | 4 |
| `dump`, `restore` | H05 à H16 | 12 |
| États de la plateforme (communs, `status`, `production`, `stop`, `force-stop`, `start`) | H17 à H54 | 38 |
| `reprise-ips` | H55, H56 | 2 |
| Day-0 hors lot (communs, `--destroy`, `--update-hosts`, `--lan-check`, `--trim-nodes`, `--remove-project`, `--reinstall-infra-repo`, `--init-clone`, `--platforms-check`) | H57 à H94 | 38 |
| Gouvernance (`--governance-status`, `-check`, `-sonar-status`) | H95 à H98, H143, H144 | 6 |
| `--verify` (communs et neuf familles) | H99 à H121 | 23 |
| `teardown` | H122 à H126 | 5 |
| `setup` | H127 à H133 | 7 |
| `script1` | H134 à H138 | 5 |
| `check-all` | H139 à H141 | 3 |
| Hors des 45 commandes (`--adopt-platform`) | H142 | 1 |

Écarts qui touchent un garde-fou ou des données, relevés ici pour l'ordre de F1 et non pour en juger l'importance : H30 et H31 (arrêt sans attendre l'arrêt des pods, nombres d'instances mémorisés trop tard), H60 (second chemin de `--destroy` sans garde), H09 et H10 (restauration sans aperçu de la production ni contrôle d'intégrité), H05 (sauvegarde remplacée sans contrôle d'intégrité), H95 (`--governance-check` sans attente), H127 (étapes 1 à 7 de `setup`), H142 (adoption sans lecture de la trace).

### Écarts qui demandent un arbitrage

- **H54 — tunnel et écouteur LAN.** Le fil du ticket retient le portage à l’arrêt et au démarrage pour préserver l’interchangeabilité (`comments.md`, réception de F0).

- **H162 — preuve lancée sur le slave d'un même Mac** (F0-bis). **Arbitré (Option A, 30/11/2026)** : refus conservé sur le slave en Go (« lancez-la sur le master »), pas de portage du relais `peer_run` vers `MCA_PEER_DIR` (`comments.md`, réception de F0-bis). Écart non porté en F1-6.

Les écarts H72 (constat « tunnel SSH » de `--lan-check`) et H97 (aide d'un slave dont la source est injoignable) sont des lectures seules : ils se portent sans toucher à la bascule et ne demandent pas d'arbitrage.

### Ce qui n'a pas été relu, et pourquoi

La relecture complète demandait environ 18 000 lignes de référence et 40 000 lignes de Go. Une seule session n'y a pas suffi en F0. Cette liste est tenue à jour par F0-bis : un point fait le dit ; la relecture n'est terminée que lorsqu'il ne reste aucun point à relire.

1. **Sept commandes de gouvernance** — **fait en F0-bis** (H145 à H170).
2. **`recette-etat` et `etat-format`** — **fait en F0-bis** (H171 à H173 ; `etat-format` conforme).
3. **Console hors Tests** — **fait en F0-bis**, H227 à H246.
4. **Cinq parties de commandes demandées** — **fait en F0-bis**. Construction du cache H219 à H226 ; collecte de gouvernance et relevés JSON, H211 à H218 ; la désinstallation du pair et du profil, H205 à H210 ; `project remove-declared`, H197 à H204 ; l’arrêt et la Pause, H180 à H196 ; l'essai de tirage du registre, H174–H175 ; l'état affiché par `setup --check`, H176–H179.

5. Le contrôle croisé de l’index a aussi révélé deux mentions absentes de la liste de reprise. La réinstallation du dépôt d’infra a été relue (H247 à H249). La requête au contrôleur est relue également (H250 à H252).

6. **Le pilote Linux** (`internal/platform/drivers/linux_k3s.go`) : la référence ne connaît que le Mac, il n'y a rien à lui comparer.

Rien n'a été exécuté : aucun écart n'a été confirmé par un essai. H16 est signalé « à confirmer ». F0-bis est terminé pour le périmètre comparable. Les numéros de ligne Go sont ceux de `0d6d5c50` ; ceux de la référence, ceux de `origin/main` à `a2c38739`, dont `bin/`, `code/` et `config/` n'ont pas changé depuis la base de la branche.

## Reprise du dernier lot après les revues du 1er décembre

Les références de départ correspondent à `fc81fbad`. La colonne preuve distingue la lecture croisée du comportement exercé.

| Ligne | Référence Python/Bash | Entrée et résultat Go | Preuve |
|---|---|---|---|
| M03, réinstallation, alignement local | `bin/mca-init-day0-kiac_mca.sh:1093`, préparation du profil dans `ops/offline.go:1041` | `day0/reload_cache.go:64`, `reinstall_guard.go:78,164`, `cache_align.go:109` imposaient ARM64. La vérification du magasin Apple dans `verify_images.go` est appelée exclusivement sur Mac. | `TestRunReloadValidatesCacheAndRefreshesExistingMarker` sur le Mac avec archives OCI synthétiques et commandes doublées, Linux/AMD64 refusée et Linux/ARM64 admise avant correction. Les cas croisés Mac/Linux passent à `fd96120d`. |
| V01, R5 | `bin/mca-init-day0-kiac_mca.sh:5120,5224` | `day0/verify_services.go:14,34`, distinguer les hooks illisibles des hooks inactifs, le dépôt inconnu du service injoignable et vérifier l'identité portée par le jeton | `TestVerifyV01ChainDiagnosticsAndTokenIdentity`, HTTP 503 contre liste vide, 404 contre 503, identifiant absent, utilisateur absent ou différent en gestion GitOps. Rouge sur la base, vert à `118f6016`. |
| V03, R1 et R2 | `bin/mca-init-day0-kiac_mca.sh:4549–4556` | `day0/verify_services.go:146–163`, scan de production en échec, priorité des PR, délai de dix minutes, projet arrêté, causes et gestes de reprise | `TestVerifySecurityDebtF31Parity` exerce le scan en échec, un correctif en retard et trois causes de non-déploiement. Rouge sur la base, vert à `118f6016`. |
| P06, R3 | `bin/mca-init-day0-kiac_mca.sh:1006–1086` | `day0/ops_modes.go:649–893` sur la base de revue. Seuil configurable, douze observations avant refus de planification, durée, nœud, limites, cause et configuration conservée. | `TestPreflightSchedulingAndMemory`, avant correction le cas 1024/1200 activait la candidate et un état transitoire refusait le Job dès la première lecture. Après `3e7ae580`, les verdicts, la configuration et le nettoyage passent pour les deux seuils, l’égalité, la reprise, l’attente persistante et l’absence de métriques. |
| M02, R4 | `bin/mca-init-day0-kiac_mca.sh:4483–4498` | `day0/project_lifecycle.go:224–266` sur la base de revue. L’opérateur voit la PR en cours puis le résultat et le geste de reprise au résumé. | `TestResumeWaitsForRequestedPullRequest`, assertions de progression et de résumé rouges sur l’ancien comportement, vertes à `e7d63adb` pour succès, retour arrière, escalade, délai et absence de PR. |
| P01, P03, P05, M01 | `bin/mca-init-day0-kiac_mca.sh:3309,4355,4388,4392–4431` | `day0.go:329`, `install.go:682,1234`, `project_lifecycle.go:268`, `renovate.go:64`. Le rendu nominal/accéléré conserve les options. Installation et réconciliation contrôlent le dépôt et les contenus. Une défaillance de l'API ne doit pas écraser la liste de validation ni un contrat gouverné invalide. | `ec0a906c` · TestUnreadableValidationRecordIsNotReinitialized, TestInstallRejectsInvalidServedContract, TestInstallRequiresProjectRepositoryAndGitOpsPaths. |
| P02 | Décision 18 dans `design.md`, `bin/mca-init-day0-kiac_mca.sh:2681–2730` | `render.go:551`, `governance_ext.go:1828`. Une publication pouvait changer les références en laissant au CronJob et au Job Sonar leur ancienne commande. | `3e63e9fb` · TestOSVAndSonarUsePublishedImage, deux transitions et réparation quand seule la référence a déjà changé. Le test vérifie la conservation d’une modification locale du template. |
| P04, M03 | `bin/mca-init-day0-kiac_mca.sh:449–461,5147–5178,5549–5556,5584–5595` | `day0.go:371–475`, `install.go:1801`, `platform_pause.go:45`. Contrôler les prérequis avant les écritures, l'identité et les octets chargés, distinguer jeton refusé et indisponibilité, annoncer une divergence de Pause. | `288899c2` · TestFinalizeChecksCredentialsBeforeWrites, TestManagedFinalizeRequiresActualMountedCredentials, TestFinalizeWoodpeckerRefusalAndTransportAreDistinct, TestReapplyPauseReportsControllerPausedInProduction. |
| V02, V05 | `bin/mca-init-day0-kiac_mca.sh:689,1396,4505–4512,5257` | `verify.go:230`, `verify_services.go:69`, `verify_host.go:19`. Contrat local du Mac, authentification selon la route Sonar, délais de 15 s et adresses observée/attendue. | `fdb18d40` · TestVerifyV01V02UseTheFolderContract, TestC114VerifySonarV02, TestVerifyV05ReportsObservedHostAndHonorsGatewayOverride. |
| V04, V06, V09 | Routines disques, propriété, contrôle Internet de `bin/mca-init-day0-kiac_mca.sh`, voir `table-parite.md`, V04, V06, V09 | `verify_host.go`, `owner.go`, `verify_infra_test.go`. Comparaison des seuils et mesures inconnues, des identités du dossier, du verdict et du retrait de la sonde en cas d’échec. Go borne aussi le nettoyage à 30 s. | Lecture croisée et cas nommés de `verify_services_test.go` et `verify_infra_test.go`. La fin brutale du processus avant nettoyage n'a pas été simulée. |
| V07 | `bin/mca-init-day0-kiac_mca.sh:808–827,4008–4051` | `verify.go:199,272`, `verify_images.go:204`. Référence obligatoire absente, UI déclaré sans image et dépôt propre HTTP 503 ont chacun un diagnostic. | `7cfe3041` · TestVerifyV07MissingRequiredReferenceAndDiagnostics. TestVerifyChecksInputsBeforeTheReport reçoit aussi l’ordre prérequis puis démarrage de --verify. |
| V08 | `bin/mca-init-day0-kiac_mca.sh:474,1847–1856,2834–2851,2953–2996` | `hosts_lan.go:192–245,344–396`. Table invalide, hôte absent, budget HTTP, limite de 5 s pour readyz et détail des accès non refusés. | `a515b3db` · TestVerifyV08LANTableAndPortValidation et TestVerifyV08ProbeTimeoutsAndFailureContext. |
| O01 | `diagnostic.sh:65–74`, Day-0 ligne 266 | `ops/platform.go:475`, `diagnostichelper/probes.go:27`, `layers.go:2007`. Les valeurs publiques et celles du clone doivent parvenir aux sondes. | `39f68116` · TestO01DiagnosticUsesResolvedFolderSettings, avec clé factice et réponse modèle simulée. |
| O02 | `platform_fleet.py:293–297`, `bin/platform_mca.sh:702–710` | `platformfleet.go:764,869`. Le pair historique ne doit pas solliciter sudo depuis le démarrage du parc. | `1e6505bb` · banc SSH avec pair ancien, hôtes à jour et hôtes périmés. Aucun redémarrage du moteur Apple sur un parc existant. |
| G01, G02 | Exclusion 38.2 / 1.2 dans `design.md` et entrées de `bin/mca-init-day0-kiac_mca.sh` | `day0.go:81–100`, `lan_session.go:549–589`. Échec 2 avant démarrage ou écriture sur un pair. | Lecture croisée et C-115. Le verdict de refus reste applicable aux bascules. |
| P07 | Bash Day-0, fonctions `governance_align`, `load_images_into_cluster` et relance du tunnel, lignes 988–1001, 1821–1831, 2774–2778 | `day0/governance_ext.go`, `governance_align_cache.go`, `governance_align_tunnel.go`. Vérification du magasin et de chaque nœud, commande native de reconstruction, retour après fusion, convergence et contrôleur disponible. | `3711f2c5`, `5e071a0b`, `315786c7` · TestGovernanceAlignRefusesMissingCacheBeforePublishing, TestGovernanceAlignRefusesControllerRolloutFailure, TestGovernanceAlignReportsCopiedArchive, TestGovernanceAlignRestartsItsConfiguredTunnelBeforeCache et TestGovernanceAlignRebuildsLegacyCacheWithNativeRoles. |
| P01, P03, P04, M01, M03 | Bash Day-0 lignes 988–1001, 1401–1416, 2464–2489, 2591–2641, 4355–4431, 5544–5547 et 5970–5979. État de test historique, décision 24. | `day0/install.go`, `finalize_credentials.go`, `python_test_guard.go`, `project_lifecycle.go`, `hosts_lan.go`. Vérifier avant les écritures, attendre l'opérateur, conserver les causes au bilan et les validations intervenues pendant le pipeline. | `691c3bb2`, `4303731e`, `3c8947db`, `88eb4db6`, `d356d03e`, `61630e96` · TestMacDay0RequiresInputsAndCacheBeforeClusterChanges, TestC113_InstallFinalizeAndReconcileWithStubs, TestOfflineInstallChecksStoreAndNodesDespiteMarker, TestInstallRecalculatesRenovateSuspension, TestDay0RemembersLocalTestWhileClusterUnavailable. |
| M02, P04, cache / rechargement | Bash Day-0 `resume_project`, `plateforme_reappliquer_pause`, `reload_controller` ligne 1093 ; `shasum -c` contrôle les archives. | Go `day0/install.go` (postControllerJSON), `platform_pause.go`, `oci/oci.go`. Rendre le refus HTTP au premier POST, y compris si le projet est déjà repris. Une liste de sommes vide permettait d'aller jusqu'à la demande de suppression sur la doublure de réinstallation. | `b478a69d`, `97885c5d`, `0e50e342` · TestResumePreservesHTTPErrorBodyWithoutRetry, TestReapplyPausePreservesHTTPErrorBodyWithoutRetry, TestPostControllerJSONSupportsInstalledBusyBox, TestReinstallChecksCacheAndPushedSourceBeforeRepository/empty-sums. |
| P01, P07, M03, cache portable et coexistence C-145 | Bash `offline_images_download_script_kiac_mca.sh` (fonctions `local_ref`, `files_for`, `hash_for`, contextes et cycle court), Day-0 `local_image_sources_fresh` et `validate_cache`. | Go `platform/ops/offline.go`, `platform/oci/image_sources.go`, `day0/governance_align_cache.go`. Un verrou sans ligne SRCFILE était produit par le kit externe ; un cache Bash périmé pouvait basculer sur des rôles Go. | `e28a78e8`, `595cf866` · TestOfflineCacheWithExternalKitCanReloadController et TestCoexistenceRefreshKeepsBashCacheUsable : contrôle du cache réellement produit puis reprise par le consommateur de l'autre parcours. |
| Arrêt et remise à zéro interne, H185–H196 | Client de dossier `ops/internal_reset.go`, protection `Day-0 ensurePlatformValuesReader`, comportement de la référence sur le même service. | `ops/internal_reset_steps.go`, `stop_reset_parity_test.go`. La remise à zéro avec services de test adressés individuellement ne doit pas revenir aux hôtes par défaut pour les protections. | `87935182` · TestResetUsesConfiguredHTTPHostForBothClients et TestStopResetParityH185ToH196FullFlow. |
| P03 / P06, octets de la configuration active | `bin/mca-init-day0-kiac_mca.sh:1083,4393,4399` rend JSON par jq, puis l’écrit sans saut de ligne final dans la ConfigMap. | `day0/renovate.go:98` rendait du JSON compact même en mode normal ; `day0/ops_modes.go:921` le publie après un Job vert. | Au kit `2c004dd6`, Go 927 octets, Bash 1 231, même objet JSON mais empreinte différente. La référence a rétabli les octets initiaux. À `017e8c67`, les octets sont identiques avant/entre/après les deux Jobs réels. `renovate-preflight-confrontation.log` (rouge), puis `renovate-preflight.log` (vert). |
| C-145, retrait réel après changement de passerelle | Day-0 Bash, `gitc` et retrait de `demo-vuln` ; configuration de Git préparée par le chemin normal. | `day0/ops_modes.go` → `acceptance/project/project.go`, retrait après suppressions Forgejo et Woodpecker. | Rouge réel à `017e8c67`, clone Git code 128 ; rouge/vert de TestRunRemoveProjectGitUsesForgejoGateway à `0f00e400`, contrôle séparé du clone et du push. |
| C-145, état du projet depuis le Mac | `bin/acceptance_mca.sh`, `need_cluster`/gateway_ip et la lecture Forgejo/Woodpecker. | `acceptance/project/project.go` → `status_parity.go`, statut après changement d’adresse. | Ancien essai arrêté à 70 s ; TestStatusUsesCurrentGatewayWithoutHostDNS, avec proxy et double réseau en mémoire, puis vrai statut intermédiaire en 1 s. |

### Réception sur `0f00e400`

Le scénario de retrait C-145 ci-dessus est passé de l’échec réel au clone Git à un retrait complet. L’ajout Bash a créé le projet et le pipeline de référence, puis le retrait Go a rendu 0. Le dépôt et ses deux chemins GitOps rendent à nouveau 404, demo-app reste le seul projet validé. Le statut réel a permis de lire deux PR et cinq pipelines malgré la résolution périmée du Mac. Les vérifications Go/Bash lancées au retour rendent les mêmes 25 succès, cinq réserves, causes et gestes de reprise. Le rapprochement indépendant des deux sorties de 92 lignes figure dans `verify-comparaison.log`. La restauration croisée de Forgejo a ensuite été éprouvée sur le même SHA. La preuve réelle et la limite du scénario positif M02 figurent dans [le bilan des commandes](commands.md).
