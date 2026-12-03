# Gestionnaire de dépôts d'artefacts : options et recommandation

Ce document présente, au format d'arbitrage, la décision à prendre sur l'ajout d'un gestionnaire de dépôts d'artefacts à MCA. Les faits, les mesures et les sources sont dans `research.md`.

---

## 1. Situation actuelle

MCA n'a pas de gestionnaire d'artefacts. Forgejo garde les images construites par la chaîne et les preuves de chaque PR, mais rien des registres publics. Chaque construction, chaque réparation par l'IA et chaque passage de Renovate prennent les dépendances directement sur Internet. Pour cela, les Jobs de réparation et la CI ont le droit de joindre n'importe quelle adresse publique en HTTP et HTTPS (relevé réel du 07/11/2026). MCA ne protège que les projets npm.

Sur la plateforme de FastBookPro, le nœud worker de 16 Gio utilise 3,5 Gio au repos, dont 2,1 Gio pour SonarQube. En activité s'ajoutent Renovate (jusqu'à 5 Gio), un Job de réparation et la construction d'image.

## 2. La question

**Faut-il ajouter à MCA un gestionnaire de dépôts d'artefacts qui garde une copie des registres publics, pour tous les langages ? Si oui, lequel, et quand ?**

C'est à l'utilisateur de décider, pour quatre raisons :
- **architecture** : toutes les dépendances passeraient par ce service ;
- **ressources du Mac** : selon le choix, de quelques dizaines de mégaoctets à 16 Gio de mémoire ;
- **sécurité** : la sortie vers Internet du code exécuté pendant les réparations pourrait être fermée ;
- **périmètre** : c'est un préalable à d'autres langages et au hors ligne, et un perfectionnement au sens de la règle n° 4 (preuve de concept).

## 3. Les options

### Option 1 : pas de nouveau logiciel pour l'instant, et un délai de maturité dans Renovate

- **Ce qui se passe** : MCA reste comme aujourd'hui. On règle seulement Renovate pour qu'une mise à jour qui ne corrige pas de faille n'arrive qu'après quelques jours (par exemple 3) ; les correctifs de sécurité passent toujours tout de suite. La question du gestionnaire se repose quand un deuxième langage, ou le hors ligne, sera décidé.
- **Pour les développeurs** : rien ne change dans leur travail. Les PR de mise à jour ordinaires arrivent quelques jours plus tard ; celles de sécurité, toujours au passage suivant de Renovate.
- **Pour l'administrateur** : rien de plus à surveiller. La sortie vers Internet des réparations reste ouverte, avec le risque d'MCA-266. Une panne d'Internet ou d'un registre public arrête toujours la chaîne.
- **Pour les applications** : même protection qu'aujourd'hui. En plus, une version piégée publiée à l'instant a moins de chances d'entrer par une mise à jour ordinaire.
- **Coût et réversibilité** : un réglage de la configuration Renovate dans le dépôt d'infra, validé par l'essai à blanc. Réversible à tout moment.
- **Pour** : gratuit, immédiat, sans ressource ajoutée. **Contre** : ne règle ni la sortie vers Internet, ni la dépendance à Internet, ni les autres langages.
- *Détails techniques pour l'agent* : `minimumReleaseAge` dans la configuration Renovate de la gouvernance ; vérifier, dans la version 41 en service, comment la PR est retenue pendant le délai (`internalChecksFilter`) ; essai à blanc par `--renovate-preflight`, puis une PR réelle.

### Option 2 : un gestionnaire léger, NORA, d'abord à l'essai sur la plateforme de test

- **Ce qui se passe** : NORA est installé dans le cluster. C'est un seul programme, sous licence MIT, qui couvre 17 formats dont npm, PyPI, Maven, Go, Cargo et les images. La CI, les réparations et Renovate prennent leurs dépendances chez lui. La sortie vers Internet des réparations et de la CI se ferme : seul NORA sort. Un essai de quelques semaines sur la plateforme de test décide de la suite, sur des critères écrits d'avance : stabilité, compatibilité avec npm et pip, mémoire, disque.
- **Pour les développeurs** : mêmes commandes, et des constructions plus rapides une fois le cache rempli. Si NORA ne trouve pas un paquet, ou s'il est arrêté, la construction échoue : le message doit le dire clairement.
- **Pour l'administrateur** : un service de plus, très léger (environ 15 Mo de mémoire au repos selon son auteur, à mesurer), et un disque à surveiller. Le projet a 10 mois et 369 étoiles : risque d'abandon ou de changements brusques. Des jetons d'accès à gérer.
- **Pour les applications** : leurs dépendances viennent d'un seul point contrôlé. Les réparations par l'IA ne peuvent plus rien envoyer sur Internet.
- **Coût et réversibilité** : de l'ordre d'une à deux semaines de travail d'agent (installation par Argo CD, cache d'images, réglage de la CI, des réparations et de Renovate, contrôle dans `--verify`, preuve réelle) ; estimation à affiner dans le plan. Bonne réversibilité : on retire NORA et on rouvre la sortie vers Internet.
- **Pour** : le plus léger, multi-langages, copie des registres publics prévue dès le départ, chart Helm, métriques. **Contre** : jeune et peu connu ; il ne repose pas sur une communauté installée.
- *Détails techniques pour l'agent* : chart Helm de NORA dans le dépôt d'infra ; `npm_config_registry` et `PIP_INDEX_URL` dans les étapes de la CI et des Jobs de réparation ; `registryUrls` (ou `hostRules`) dans Renovate ; NetworkPolicies `ci-egress` et `repair-internet-egress` réduites à NORA ; contrôle « NORA répond et sert un paquet connu » dans `--verify` ; image ajoutée au cache du script 1.

### Option 3 : le plus connu, Nexus Repository édition Community

- **Ce qui se passe** : Nexus est installé dans le cluster, avec une base PostgreSQL, et sert comme dans l'option 2.
- **Pour les développeurs** : comme l'option 2, avec un outil que beaucoup connaissent déjà et une interface riche.
- **Pour l'administrateur** : le plus petit profil officiel (4 processeurs et 16 Gio) dépasse le nœud worker actuel. Il faudrait agrandir la machine virtuelle, donc demander au Mac bien plus que les 32 Go des prérequis. PostgreSQL est à exploiter en plus, car la base intégrée n'est pas prise en charge en conteneur. L'édition gratuite est plafonnée à 40 000 composants ou 100 000 requêtes par jour : au-delà, plus aucun ajout n'est possible sans licence payante.
- **Pour les applications** : comme l'option 2.
- **Coût et réversibilité** : le plus coûteux en ressources, et une licence à payer si les plafonds sont atteints. Réversible, mais une montée en charge lierait la plateforme à un éditeur.
- **Pour** : connu, éprouvé, documenté, de nombreux formats. **Contre** : lourd, à l'opposé du choix de Forgejo face à GitLab ; plafonds et dépendance à un éditeur ; il ne tient pas sur la plateforme d'aujourd'hui.
- *Détails techniques pour l'agent* : chart officiel de Sonatype et PostgreSQL ; profil mémoire à mesurer au-dessous du profil XS, au risque de sortir des conditions prises en charge.

### Option 4 : l'établi, Pulp 3

- **Ce qui se passe** : Pulp (projet de Red Hat, GPL-2.0) est installé avec PostgreSQL et les extensions des langages voulus. Il sert comme dans l'option 2.
- **Pour les développeurs** : comme l'option 2. L'interface est surtout la ligne de commande et l'API.
- **Pour l'administrateur** : plusieurs processus (API, contenu, tâches) et une base PostgreSQL. La copie des registres publics est éprouvée pour les images et les paquets système. Elle est marquée « tech preview » pour Python, et le support de npm n'est pas vérifié. Aucun chiffre de mémoire n'est publié : à mesurer.
- **Pour les applications** : comme l'option 2.
- **Coût et réversibilité** : plus élevé que l'option 2 (plusieurs composants), probablement moindre que l'option 3 en mémoire (à mesurer). Réversible.
- **Pour** : communauté installée et durable, licence libre sans plafond. **Contre** : npm et Python moins mûrs que le reste ; exploitation plus lourde.
- *Détails techniques pour l'agent* : `pulpcore` avec `pulp_python`, `pulp_maven` et `pulp_container` ; mesurer la mémoire au repos et pendant un `npm ci` et un `pip install` réels.

## 4. Si l'utilisateur ne décide pas

MCA reste comme aujourd'hui :
- les dépendances viennent d'Internet à chaque construction, et une panne d'Internet ou d'un registre public arrête la chaîne ;
- le code exécuté pendant une réparation garde une sortie vers Internet ;
- seuls les projets npm sont protégés ;
- aucune ressource n'est prise en plus.

## 5. Recommandation

1. **Option 1 tout de suite.** Elle apporte un gain de sécurité immédiat, sans coût, compatible avec la règle R1.
2. **Option 2, à l'essai sur la plateforme de test, le jour où vous décidez** d'ajouter un deuxième langage ou de fermer la sortie vers Internet des réparations. Les critères de réussite sont écrits avant l'essai.
3. **Option 4 en repli**, si NORA ne tient pas ses promesses.

**Nexus (option 3) n'est pas recommandé pour MCA**, pour trois raisons :
- son profil minimal ne tient pas sur la plateforme ;
- PostgreSQL y est obligatoire en conteneur ;
- ses plafonds gratuits imposeraient tôt ou tard une licence payante.

Une recommandation n'est pas une décision.

## 6. Tâches bloquées, tâches qui peuvent avancer

- **Bloquées par la décision** : le plan et la mise en place (cases 3 à 5 d'« Attendu »).
- **Liées, sans être bloquées** :
  - MCA-72 (hors ligne) ;
  - MCA-266 (secrets des réparations) ;
  - MCA-160 (rangs 1 et 4 de l'étude face à GitLab) ;
  - MCA-369 (logiciel qui complète la forge).
- **Peut avancer seul, sur votre accord** : le réglage du délai de maturité de Renovate (option 1).
