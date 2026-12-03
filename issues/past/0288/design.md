# Conception de la preuve YAML réelle

Cette conception définit une suite obligatoire de promotion YAML exécutée dans le runtime existant du contrôleur.

## Contrat de vérification

Le nouveau module `code/tests/test_gitops_yaml.py` est inscrit dans `MODULES_PYTHON` de `bin/check_all.sh`. Son test hôte lance une suite dans l'image locale du contrôleur avec le code de la branche monté en lecture seule. Le processus dans l'image importe le vrai contrôleur de ce montage et le vrai PyYAML, sans importer les doublures globales du module historique de tests. Les dépendances Python de production sont celles de l'image déjà construite ; la version PyYAML attendue est lue dans `code/images/locks/controller.pip.txt`, sans version dupliquée dans les assertions.

Le moteur `container` et l'image locale constituent des prérequis explicites de cette suite, comme les outils requis des autres contrôles. Vérifier la présence locale de l'image avant tout lancement : absence ou moteur indisponible = échec explicite, jamais test sauté, téléchargement automatique ou installation. Un clone neuf sur le poste de développement équipé reste vérifiable sans copie du cache d'archives. La documentation doit distinguer le prérequis de cette nouvelle preuve des tests sans runtime. Un lancement prend au plus un cœur et 512 Mio à 1 Gio ; pas de port publié, réseau `none`, pas de DNS, conteneur éphémère retiré à la fin.

Sélection locale : `MCA_TEST_CONTROLLER_IMAGE` désigne une référence exacte déjà présente ; sans valeur explicite, choisir l’unique référence `docker.io/local/mca-controller:*`, `v1` ou `src-*`. L’alias abrégé `local/mca-controller:*` du moteur est normalisé vers ce même dépôt. Zéro ou plusieurs candidats font échouer le relais avec leur liste et la variable permettant de choisir. Pas de calcul du hash de build ni lecture du cache d’archives.

Seul `code/` est monté, jamais la racine contenant `.local/secrets/`, le socket du moteur, une configuration Kubernetes ou un profil utilisateur. L'état et le contrat minimal vivent dans `/tmp` du conteneur. Les appels GitOps et de disponibilité sont doublés ; les requêtes HTTP et clients Kubernetes imprévus font échouer le test. Aucun thread de réconciliation ni serveur n'est lancé. L'image fournit les bibliothèques, le code testé vient obligatoirement de la branche courante.

## Cas de comportement

- Lire le vrai kustomization livré, dont la syntaxe YAML ne se réduit pas au JSON ; conserver ses ressources et métadonnées lors de la promotion.
- Promouvoir exactement le digest candidat, noter l'ancien digest et la révision écrite, transmettre ces valeurs à la suite de promotion.
- Conserver les ressources, métadonnées et champs étrangers hors `images` d'un kustomization réaliste enrichi, selon le contrat mono-image existant ; prouver la copie profonde sans mutation du document initial en mémoire.
- Reprise d'une promotion déjà en phase `committing` : garder le digest précédent mémorisé.
- Retour arrière : rétablir l'ancien digest et inscrire l'arrêt du projet ; en première installation sans ancien digest, mettre les réplicas à zéro selon le comportement existant.
- YAML malformé : lever l'erreur avant toute écriture GitOps et sans prétendre une promotion réussie.

Les attentes sont des résultats indépendants observables, jamais calculées en réutilisant la fonction testée. Les cas doivent être exécutables directement dans l'image pour lire leur détail. Le lanceur hôte doit propager tout échec interne et le diagnostic du cas, et refuser une réponse incomplète.

## Preuve de sensibilité

Dans une copie jetable des sources, remplacer la vraie lecture par `json.loads` : les tests sur le fichier YAML doivent échouer par parsing. Une seconde mutation qui écrit un mauvais digest doit échouer sur une assertion de comportement. Le témoin intact doit réussir. Les mutations ne sont jamais commitées.

## Portée

Aucun comportement produit modifié, aucun nouveau service permanent, aucune modification d'MCA-354. Le coût et la dépendance au runtime sont expliqués dans `docs/testing/strategy.md`. Les manuels de commandes ne changent que si une commande publique change ; aucun nouvel argument public n'est nécessaire. Un fichier de soutien du test dans `code/tests/` est permis si cela simplifie la séparation hôte/conteneur, avec un nom qui ne déclenche pas une exécution involontaire sur l'hôte.
