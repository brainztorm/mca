# Le logiciel qui complète le mieux la forge : options et recommandation

Ce document présente, au format d'arbitrage, le choix du prochain logiciel à ajouter à la forge de MCA. Les faits, les mesures et les sources sont dans `research.md`.

---

## 1. Situation actuelle

La forge de MCA décide et agit bien : elle met à jour, teste, analyse le code, répare, déploie et revient en arrière. Ce qui lui manque, c'est surtout de **voir et de prévenir** :
- personne n'est prévenu quand elle a besoin d'un humain (MCA-99) ;
- les failles des images de conteneur ne sont pas vues ;
- aucune page ne montre les failles de tous les projets et de ce qui tourne ;
- les failles ne sont pas classées par gravité (MCA-98) ;
- rien n'est surveillé après le démarrage.

Sur la plateforme de FastBookPro, le nœud worker de 16 Gio utilise 3,5 Gio au repos. En activité s'ajoutent Renovate (jusqu'à 5 Gio), un Job de réparation et la construction d'image.

## 2. La question

**Quel logiciel ajouter en premier à la forge pour combler ses manques fonctionnels, et à quel prix ?**

C'est à l'utilisateur de décider, pour trois raisons :
- **périmètre fonctionnel** : quels manques on comble d'abord ;
- **architecture** : un service de plus, et peut-être une deuxième source de vérité sur les failles ;
- **ressources du Mac et exploitation**.

C'est un perfectionnement au sens de la règle n° 4.

## 3. Les options

### Option 1 : Dependency-Track, alimenté par Trivy, comme « radar » des failles de tout ce qui est livré

- **Ce qui se passe** : pour chaque version validée et pour chaque mise en production, la chaîne produit sa nomenclature (la liste exacte des composants, ceux de l'image compris) et l'envoie à Dependency-Track. Celui-ci surveille ensuite en continu, tous langages confondus, les failles connues de ce qui a été livré, et prévient l'équipe par courriel, Mattermost, Slack ou webhook quand une nouvelle faille touche une version en production. Le contrôleur garde toutes les décisions.
- **Pour les développeurs** : une page par projet montre ses composants et ses failles, avec leur historique. Ils sont prévenus quand une faille touche ce qu'ils ont livré. Leurs PR suivent le même chemin qu'aujourd'hui.
- **Pour l'administrateur** :
  - un service de plus, avec sa base de données (PostgreSQL) et son compte d'administration ;
  - entre 2 et 8 Go de mémoire sur le nœud worker (minimum et recommandation de l'éditeur) : à mesurer au minimum avant de décider ;
  - des règles de notification à régler ;
  - il doit choisir qui fait foi pour la « dette de sécurité », pour ne pas lire deux vérités.
- **Pour les applications** : ce qui tourne en production est surveillé en continu, composants système de l'image compris. Une faille découverte après la livraison donne une alerte, et plus seulement une ligne dans l'issue de dette. Rien n'est bloqué par Dependency-Track lui-même.
- **Coût et réversibilité** : de l'ordre de deux semaines de travail d'agent (Trivy dans la CI, envoi des nomenclatures, service et base, notifications, contrôle dans `--verify`, preuve réelle) ; estimation à affiner dans le plan. Réversible : on arrête d'envoyer et on retire le service ; l'inventaire est perdu.
- **Pour** : il comble le plus de manques à la fois (prévenir, vue d'ensemble, images, et en partie la gravité). C'est, pour une forge Forgejo, l'équivalent libre des pages « dépendances » et « failles » de GitLab. Il est porté par l'OWASP, sous licence Apache-2.0. **Contre** : le plus lourd des candidats ; une deuxième source d'information sur les failles à articuler avec le contrôleur ; ses bases de failles demandent Internet, comme aujourd'hui.
- *Détails techniques pour l'agent* : Trivy (ou Syft) dans l'étape `build-image` pour la nomenclature CycloneDX de l'image ; envoi par l'API de Dependency-Track (`/api/v1/bom`) ; chart et base dans le dépôt d'infra ; image ajoutée au cache du script 1 ; contrôle « Dependency-Track répond et a reçu la nomenclature de la production » dans `--verify`.

### Option 2 : le duo léger, Trivy et ntfy

- **Ce qui se passe** : Trivy analyse chaque image construite et, toutes les 6 heures, l'image en production. ntfy porte les alertes du contrôleur (escalade, panne de Renovate, production vulnérable) jusqu'au téléphone ou à l'ordinateur de l'équipe.
- **Pour les développeurs** : les failles de l'image apparaissent dans le compte rendu de la PR. Ils reçoivent les alertes qui les concernent. Il n'y a pas de page de vue d'ensemble.
- **Pour l'administrateur** : deux petits programmes, peu de mémoire (à mesurer) et pas de base de données. Il reçoit lui aussi les alertes.
- **Pour les applications** : les failles de l'image deviennent visibles, et l'équipe est prévenue sans délai.
- **Coût et réversibilité** : de l'ordre d'une semaine de travail d'agent. Très réversible.
- **Pour** : le plus léger ; deux manques comblés directement (prévenir, images). **Contre** : pas de vue d'ensemble ni d'historique par projet, et la gravité n'est pas exploitée.
- *Détails techniques pour l'agent* : Trivy dans `build-image` et dans le scan périodique du contrôleur ; ntfy dans le cluster, sujet protégé par jeton ; le contrôleur publie par une requête HTTP.

### Option 3 : Kyverno, les règles d'admission du cluster

- **Ce qui se passe** : le cluster refuse lui-même ce qui ne respecte pas les règles de la chaîne, par exemple une image qui ne vient pas du registre de la forge ou qui n'est pas désignée par son empreinte. Les règles vivent dans le dépôt d'infra, comme le reste de la gouvernance.
- **Pour les développeurs** : rien ne change s'ils passent par la chaîne. Un déploiement par un autre chemin est refusé, avec un message.
- **Pour l'administrateur** : des règles à écrire et à tenir, et un composant de plus dans le cluster.
- **Pour les applications** : une garantie de plus que ce qui tourne a bien été validé.
- **Coût et réversibilité** : de l'ordre d'une à deux semaines de travail d'agent. Réversible.
- **Pour** : renforce la sécurité « par construction ». **Contre** : ne comble aucun des manques « voir et prévenir » ; il relève plutôt de l'audit avant la production (MCA-334).

### Option 4 : rien de plus pour l'instant

- **Ce qui se passe** : la forge reste comme aujourd'hui.
- **Pour les développeurs, l'administrateur et les applications** : les manques restent ; aucune ressource n'est prise en plus.
- **Coût et réversibilité** : nul.

## 4. Si l'utilisateur ne décide pas

C'est l'option 4 :
- personne n'est prévenu ;
- les failles des images ne sont pas vues ;
- il n'y a pas de vue d'ensemble ;
- la plateforme ne consomme rien de plus.

## 5. Recommandation

**Option 1, en deux temps** :
1. **Trivy dans la CI.** C'est petit, et utile à lui seul : les failles des images apparaissent sur la PR.
2. **Puis Dependency-Track**, avec ses notifications, une fois sa mémoire mesurée au minimum sur la plateforme de test.

Si la mesure montre que la plateforme ne peut pas le porter, ou si vous préférez la plus grande légèreté, **l'option 2 est le bon repli** : elle comble les deux manques les plus visibles, prévenir et voir les images.

Kyverno (option 3) relève plutôt de l'audit de sécurité avant la production (MCA-334).

Une recommandation n'est pas une décision.

## 6. Tâches bloquées, tâches qui peuvent avancer

- **Bloquées par la décision** : le plan et la mise en place (cases 3 à 5 d'« Attendu »).
- **Liées, sans être bloquées** :
  - MCA-99 (notifications) ;
  - MCA-98 (gravité) ;
  - MCA-160 (étude face à GitLab) ;
  - MCA-334 (audit de sécurité) ;
  - MCA-368 (gestionnaire d'artefacts).
- **Peut avancer seul, sur votre accord** : Trivy dans la CI, première étape commune aux options 1 et 2.
