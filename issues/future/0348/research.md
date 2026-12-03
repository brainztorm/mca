# Mettre à jour MCA sans réinstallation : recherche

Cette recherche établit ce que l'existant permet, ce qui manque et les possibilités techniques pour mettre à jour MCA en conservant les choix de l'administrateur et les données de sa plateforme.

## 1. Périmètre et méthode

Recherche autorisée le 13 novembre 2026 par la réponse « 1.1 vay y », puis « continue » : priorité à l'étude de la mise à jour de MCA par GitOps. La recherche est restituée avant la conception, qui précédera le plan et l'exécution. Aucune procédure n'est choisie ici ; le ticket reste dans `future/` et aucune case de réalisation n'est cochée.

Référence examinée : `main`, commit `4790914e89de0d33501da19e76b1e4f82280a91a`. Lecture des sources versionnées, des règles R11 et R12, du manuel de gouvernance et des études antérieures d'MCA-310. Documentation officielle consultée le 13 novembre 2026, avec Argo CD 2.12 et Forgejo 16 lorsque la documentation est versionnée : ce sont les versions déclarées par le code, pas un relevé des plateformes.

Avant publication, le dépôt distant a avancé à `8146481` : seuls le suivi d'MCA-10 et une précision d'`AGENTS.md` ont changé. La différence avec la référence ne touche ni le code analysé ni MCA-348 ; la recherche est intégrée à la suite de ces commits.

Ni cluster, ni plateforme, ni cache d'images, ni dossier d'un autre agent consulté ou modifié. Aucun secret lu. Aucun test de code lancé. MCA-10 et les essais entre les Mac ne sont pas sollicités. Les constats ci-dessous sont statiques ; les conséquences déduites sont signalées comme telles et ne constituent pas des preuves réelles.

## 2. Résultat principal

Le déploiement des règles par GitOps existe. La livraison d'une nouvelle version complète de MCA n'existe pas encore sous la forme d'un ensemble cohérent que l'administrateur peut appliquer, vérifier et, si nécessaire, annuler.

Les trois parts identifiées dans MCA-310 restent pertinentes : contenu déclaratif, images, opérations d'amorçage. La lecture actuelle précise cinq obstacles :

1. Le dépôt commun transporte les références des images, mais le lien entre les Mac ne transporte pas leurs contenus.
2. Les réglages de l'administrateur et les fichiers livrés par MCA sont mêlés dans le dépôt d'infrastructure ; une recopie des nouveaux fichiers ne garantit pas la conservation des réglages.
3. Une PR d'infrastructure verte prouve le rendu de deux graphiques Helm avec des valeurs de contrôle ; elle ne prouve ni la disponibilité des images sur les plateformes ni la compatibilité des données.
4. Le contrôleur participe au contrôle de ses propres mises à jour. Si la nouvelle version ne démarre pas, le parcours ordinaire d'annulation par PR dépend d'un composant arrêté. Un secours manuel existe déjà, mais il ne constitue pas une procédure normale de mise à jour.
5. Mettre à jour le contrôleur et ses workers, mettre à jour les services avec leurs bases, et mettre à jour le socle du Mac sont des opérations de portées différentes. Le premier périmètre de livraison reste à concevoir.

MCA-348 reste une évolution du produit visé, explicitement laissée hors de la preuve de concept actuelle par R12. Cette recherche n'ajoute aucune condition à MCA-10.

## 3. Inventaire vérifié

Les lignes citées sont celles du commit de référence ; les noms de fonctions permettent de retrouver les passages après évolution du dépôt.

| Élément | Existant et preuve locale | Conséquence pour la mise à jour |
|---|---|---|
| Gouvernance commune | `code/gitops/infra-gitops/argocd-apps/templates/governance-app.yaml` : le graphique et ses valeurs communes viennent du dépôt du master ; les valeurs propres viennent du dépôt privé de chaque plateforme | La séparation entre règles communes et identité locale existe déjà |
| Création du dépôt d'infrastructure | `bin/mca-init-day0-kiac_mca.sh:2176`, `infra_repo_create` : un dépôt déjà rempli est conservé ; ses protections sont réappliquées | La création initiale ne sert pas à intégrer une nouvelle livraison |
| Contenu créé | Même script, `governance_tree` à la ligne 1819 et `infra_repo_values` à la ligne 1830 : copie des graphiques, du contrat des projets et du script de rafraîchissement OSV ; génération des références d'images et réglages communs | Une livraison comprend du code embarqué et des valeurs générées, pas seulement le dossier des graphiques |
| Images propres à MCA | `bin/offline_images_download_script_kiac_mca.sh:61` : références `docker.io/local/…:src-<empreinte>` ; lignes 630 à 665 : digests ARM64, versions des graphiques et rôles dans `versions.lock` | Des briques de traçabilité existent ; une empreinte des sources ne remplace pas l'identité du contenu réellement construit |
| Distribution actuelle des images | Day-0, `load_images_into_cluster` à la ligne 886 et `reload_controller` à la ligne 988 : injection par `kiac load image` | Les images propres à MCA ne sont pas publiées dans un registre par ces fonctions |
| Registre déjà utilisable | Day-0, `setup_node_registry` à la ligne 1318 : configuration des nœuds K3s pour le registre HTTP de la forge locale | Héberger les images de MCA dans une forge locale est une piste à vérifier, sans présupposer un nouveau gestionnaire d'artefacts |
| Liaison entre les Mac | `code/gitops/infra-gitops/mca/governance/templates/lan.yaml` : liste fermée de routes Git en lecture et de quelques lectures d'API | Ni route OCI `/v2/`, ni publication de paquet : la gouvernance commune ne distribue pas les images |
| Valeurs locales | Day-0, `setup_platform_values` à la ligne 1784 : régénération de `values.yaml` et `values-sonarqube.yaml`, puis commit si différents | Relancer le Day-0 conserve l'infrastructure commune mais peut remplacer une personnalisation de ces fichiers privés |
| Services déjà déclaratifs | Graphiques `woodpecker-app.yaml` et `sonarqube-app.yaml` dans `argocd-apps/templates/` : versions de graphiques épinglées, valeurs dans Git | Ils peuvent recevoir des changements par GitOps ; cela ne prouve pas une migration de leurs données |
| Services d'amorçage | Day-0 : `deploy_forgejo` à la ligne 1476, `setup_accounts` à la ligne 1522, `apply_root_application` à la ligne 2933, `deploy_argocd` ensuite | Forgejo, Argo CD, accès et configuration des nœuds ne passent pas tous par la gouvernance commune |
| Identité d'une livraison | Les deux `Chart.yaml` indiquent `0.1.0` ; le commit de création du dépôt porte `Mca-Commit:` ; `governance_source_tag` à la ligne 2666 lit cette mention dans le dernier commit | Ces informations ne forment pas un contrat de version reliant toutes les images, fichiers, données et prérequis. Une PR d'administrateur peut ne pas porter cette mention |

### 3.1 Conservation des personnalisations

Aujourd'hui, `values-published.yaml` contient à la fois les images et les réglages communs. Le contrat des projets est un fichier embarqué du graphique. La porte SonarQube se trouve dans un autre fichier du dépôt. Une livraison doit donc savoir distinguer les changements de MCA, ceux de l'administrateur et leurs conflits.

**Déduction :** copier le résultat de `governance_tree` par-dessus le dépôt existant risquerait de remplacer les réglages de l'administrateur par ceux du clone utilisé pour la génération. L'outil actuel `--reinstall-infra-repo` supprime effectivement le dépôt et le recrée (`infra_repo_reinstall`, ligne 2208) ; il reste un outil de développement, incompatible avec la conservation de l'historique attendue ici.

Git peut aider à comparer trois états : livraison d'origine, personnalisation courante, nouvelle livraison. Il ne décide pas de la signification d'un réglage supprimé ou renommé. À l'inverse, séparer les valeurs de l'administrateur des fichiers du fournisseur évite une partie des conflits, mais suppose un contrat de configuration stable et la reprise des installations actuelles. Ce sont deux possibilités à examiner en conception, aucune n'est choisie.

### 3.2 Disponibilité des images et reprise

Le contrôleur a une seule réplique, un volume d'état et une stratégie `Recreate` (`controller.yaml:17`, `:32`, `:33`). Les images utilisent `IfNotPresent` (`:46`, `:53`). Kubernetes arrête les anciens pods avant de créer les nouveaux lors d'une mise à jour en mode `Recreate`. **Déduction pour MCA :** une image indisponible peut laisser la chaîne sans contrôleur après la fusion ; la disponibilité doit être établie avant l'activation. [Kubernetes : stratégie Recreate](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#recreate-deployment).

`load_images_into_cluster` mémorise l'empreinte du manifeste injecté dans une ConfigMap. Ce témoin n'est pas une nouvelle vérification de chaque image sur chaque nœud. `governance_images_json` relève l'image du contrôleur en service, et `governance_judge` juge les révisions, la santé des applications et la porte SonarQube (`bin/mca-init-day0-kiac_mca.sh:2691`, `:2735`). Ces fonctions ne constituent pas le contrôle préalable de disponibilité d'une future livraison demandé dans le ticket.

Le script de préparation retire les anciennes archives locales qui ne figurent plus dans le manifeste (`bin/offline_images_download_script_kiac_mca.sh:704`), tout en conservant le magasin partagé d'images. **Déduction :** la procédure future ne pourra pas supposer que le cache contient toujours de quoi réinstaller la version précédente. La conservation et la récupération des artefacts nécessaires au retour arrière devront être explicites.

### 3.3 Contrôle des PR et secours existant

`code/mca_controller.py:869` demande à `render_infra_check_pipeline` de produire le pipeline du dépôt d'infrastructure. Cette fonction (`code/mca_core.py:1408`) lance deux rendus Helm avec l'image d'outils configurée dans le contrôleur en service, des valeurs locales fictives et un contrôle de fichiers non vides.

Elle ne lance pas le nouveau contrôleur, ne charge pas les données existantes avec sa nouvelle version, ne tire pas toutes les nouvelles images et ne vérifie pas les deux plateformes. Le contrôle existant est utile mais sa portée est plus étroite qu'un verdict de mise à jour.

La protection de `main` exige `ci/woodpecker/pr/infra-check`, administrateurs compris (`infra_repo_protect`, ligne 2169). **Déduction :** si le contrôleur est arrêté après sa mise à jour, une nouvelle PR d'annulation ne peut pas obtenir ce contrôle par le chemin ordinaire tant que la dépendance n'est pas rétablie.

Le manuel documente déjà une sortie de secours : l'administrateur lève temporairement la protection, pousse l'annulation et rétablit les protections par le Day-0 (`docs/manuals/administrator/governance-sync.md:147`). Ce constat corrige toute lecture qui conclurait à une absence totale de secours. La conception devra examiner si cette procédure suffit au premier périmètre ou si la reprise doit être préparée autrement ; aucune protection n'est changée par cette étude.

### 3.4 Données et services en cours d'activité

Le PVC du contrôleur est marqué pour être conservé (`controller.yaml:17`). `core.Store` charge le JSON existant et le complète avec des valeurs initiales, puis sauvegarde par remplacement atomique (`code/mca_core.py:924`). Aucun protocole général de migration versionnée ou de retour à une ancienne structure n'apparaît dans cette classe. Cela ne prouve pas une incompatibilité actuelle ; cela interdit de présumer la compatibilité de toutes les versions futures.

Un retour de manifeste ne remet pas automatiquement les données dans leur état antérieur. Forgejo décrit notamment des migrations lors du changement de version et demande une sauvegarde cohérente préalable. Pour MCA, la compatibilité devra être examinée pour les versions réellement choisies, avec la situation des tâches et pipelines en cours. [Forgejo 16 : mise à jour et sauvegarde](https://forgejo.org/docs/v16.0/admin/upgrade/).

Deux plateformes qui suivent `main` se réconcilient chacune de leur côté. **Déduction de la configuration :** l'une peut appliquer une livraison pendant que l'autre reste indisponible ou échoue ; aucun mécanisme de transaction commune n'a été identifié dans ce parcours. La preuve future devra donc aussi rendre visibles les versions différentes et leur rattrapage, sans promettre une bascule simultanée.

## 4. Mécanismes standard disponibles

Ces sources établissent des capacités des composants, pas leur fonctionnement déjà prouvé ensemble dans MCA.

| Mécanisme | Capacité documentée | Portée et limite pour MCA |
|---|---|---|
| Graphique versionné avec valeurs de l'administrateur dans Git | Argo CD 2.12 permet des fichiers de valeurs provenant d'un dépôt Git distinct du graphique ; la fonction multi-sources est encore décrite comme bêta dans cette version | Déjà utilisé dans MCA pour les services ; peut contribuer à séparer livraison et personnalisation, sans régler la compatibilité des valeurs. [Argo CD : sources multiples](https://argo-cd.readthedocs.io/en/release-2.12/user-guide/multiple_sources/) |
| Paquet Helm dans un registre OCI | Argo CD 2.12 documente une source Helm OCI et l'ordre de priorité des valeurs. Helm y produit les manifestes ; Argo CD gère le cycle de vie | Piste disponible sans supposer les fonctions OCI génériques de versions plus récentes d'Argo CD. Accès au registre et combinaison avec les valeurs locales à éprouver. [Argo CD : Helm](https://argo-cd.readthedocs.io/en/release-2.12/user-guide/helm/) |
| Images et graphiques dans Forgejo | Le registre de Forgejo 16 prend en charge les images OCI et les graphiques Helm | Réutiliser les forges existantes est une possibilité ; aucune dépendance à MCA-368 ou installation de Nexus n'est établie. La publication, la lecture et la conservation restent à réaliser. [Forgejo : registre de conteneurs](https://forgejo.org/docs/v16.0/user/packages/container/) |
| Tirage d'images par les nœuds | K3s configure les registres privés dans `registries.yaml` sur chaque nœud concerné, notamment pour un registre sans TLS | Le socle est déjà configuré dans MCA pour la forge locale ; les noms, droits et digests de la future livraison restent à vérifier. [K3s : registres privés](https://docs.k3s.io/installation/private-registry) |
| Ordre d'application et vérifications | Les phases, hooks et vagues d'Argo CD ordonnent des ressources et peuvent attendre leur santé avant les suivantes | Piste pour des prérequis ou migrations dans un cluster ; ce mécanisme n'est pas à lui seul une transaction entre deux plateformes et n'effectue pas les opérations du Mac. [Argo CD : phases et vagues](https://argo-cd.readthedocs.io/en/release-2.12/user-guide/sync-waves/) |
| Annulation | Argo CD applique les changements de Git ; sa commande de rollback n'est pas disponible avec la synchronisation automatique activée | R11 prévoit déjà la PR d'annulation. Pour MCA, la disponibilité de sa chaîne de contrôle et la compatibilité des données demeurent nécessaires. [Argo CD : synchronisation automatique](https://argo-cd.readthedocs.io/en/release-2.12/user-guide/auto_sync/) |

Trois familles restent techniquement envisageables, sans classement approuvé : préparer les artefacts sur chaque plateforme puis intégrer les changements par PR ; automatiser la préparation de cette PR tout en conservant l'arbre actuel ; distribuer un graphique versionné et ses images avec des valeurs séparées pour l'administrateur. Elles ne sont pas complètement exclusives : le transport des images et la façon d'intégrer les fichiers sont deux décisions distinctes.

La piste du registre local doit vérifier séparément le tirage d'images par K3s et la lecture de graphiques par le serveur de dépôts d'Argo CD : le réglage HTTP des nœuds n'établit pas le fonctionnement du second chemin. Si la livraison inclut la forge qui héberge ses propres artefacts, leur disponibilité pendant son remplacement devra également être établie. Aucun essai de cette combinaison n'a été effectué.

Une simple relance du Day-0 ou une réinstallation du dépôt ne devient pas une procédure produit par changement de nom. Le futur mécanisme doit traiter explicitement ce qu'il change, préserve, vérifie et permet de reprendre (R12).

## 5. Points à traiter dans la conception ultérieure

Il ne s'agit pas de questions posées ni d'un plan d'exécution : ce sont les inconnues que la recherche permet désormais de délimiter.

| Sujet | Ce qu'il faudra préciser | Pourquoi cela engage le produit |
|---|---|---|
| Première version livrable | Contrôleur, workers et gouvernance ; inclusion éventuelle de Woodpecker/SonarQube ; traitement de Forgejo, Argo CD, K3s et des outils du Mac | L'effort et les interruptions changent fortement selon la portée ; une démonstration limitée ne prouve pas la mise à jour du socle entier |
| Geste de l'administrateur | Préparation locale éventuelle, PR préparée ou manuelle, choix d'une version | Détermine le travail humain à chaque livraison et ce qui reste hors GitOps |
| Conservation des choix | Emplacement des valeurs, reprise des fichiers existants, conflits sémantiques | Évite qu'une nouvelle livraison rétablisse silencieusement des valeurs par défaut |
| Transport et autonomie | Artefacts présents dans chaque forge ou autre chemin approuvé ; disponibilité quand l'autre Mac est éteint | Le lien réseau actuel ne suffit pas à transporter les images ; l'élargir serait une décision de périmètre |
| Compatibilité et reprise | Versions d'origine acceptées, données persistantes, tâches en cours, secours indépendant du contrôleur si nécessaire | Conserver un volume ne suffit pas à prouver que la version précédente peut encore le lire |
| Préflight et constat final | Version désirée, artefacts disponibles, version effectivement appliquée sur chaque plateforme, personnalisations et données conservées | Un rendu Helm vert et deux révisions Git identiques ne prouvent pas tout le résultat attendu |

Le coût n'est pas chiffrable honnêtement avant ce périmètre. Les inconnues à mesurer plus tard sont la taille des artefacts à transférer, le temps de disponibilité des images, la durée de redémarrage, les conflits sur une personnalisation réelle et les opérations requises pour une évolution de données. Aucun volume ni temps de migration n'a été mesuré ici.

## 6. Preuves à prévoir après conception et autorisation d'exécution

La case déjà définie par le ticket reste la référence : nouvelle version sur deux plateformes sans réinstallation, avec une personnalisation antérieure conservée. Les observations suivantes permettront de juger la portée réelle de la preuve, sans les ajouter maintenant comme critères approuvés :

- Vérifier avant et après une règle commune, le contrat des projets, les valeurs propres, l'historique des dépôts et les données concernées par le périmètre retenu.
- Identifier la livraison et les digests en service sur chaque plateforme, puis éprouver une PR applicative avec les composants mis à jour.
- Observer le refus ou l'attente lorsqu'un artefact manque, sans annoncer prématurément la mise à jour comme réussie.
- Observer le rattrapage d'une plateforme indisponible au moment du changement commun.
- Éprouver la reprise après un contrôleur qui ne démarre pas et distinguer annulation de configuration et restauration éventuelle des données.
- Éprouver la compatibilité d'une tâche en cours si le périmètre promet de la préserver ; sinon préciser le moment où la chaîne est mise au repos.

Ces preuves utiliseront un banc et un créneau distincts de la campagne MCA-10. Elles ne sont ni lancées ni planifiées par cette recherche.

## 7. État de sortie

Recherche terminée sur la référence indiquée. Possibilités documentées, obstacles localisés, incertitudes identifiées ; faisabilité d'ensemble encore à prouver. Aucun changement de comportement, aucune installation, aucune nouvelle issue, aucun choix d'architecture ni passage dans `present/`.

Documentation de référence confrontée aux constats : `docs/vision.md`, `docs/manuals/administrator/business-rules.md` (R11/R12), `docs/manuals/administrator/governance-sync.md`, `docs/architecture/gitops.md` et `docs/architecture/overview.md`. Elles décrivent toujours le comportement actuel ; cette recherche ne nécessite pas de les réécrire. Son autorisation et ses vérifications documentaires sont consignées dans `comments.md`.
