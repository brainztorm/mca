# Cahier des charges de MCA

Cahier des charges d'origine de MCA : ce que la plateforme devait faire et comment la recette le prouve.

> **Cahier des charges d'origine (conservé).** Il décrit la chaîne complète, tests d'interface compris. La **phase 1** a été livrée le 14/10/2026 **sans** tests d'interface, avec la politique « sécurité d'abord » ; la **phase 2** (Playwright et inspection par l'IA, activés projet par projet par le bloc `ui` du contrat) l'a été par MCA-62 ; voir `docs/vision.md` et le registre archivé (`legacy/ARCHITECTURE_ET_DECISIONS.md` §4). Les scénarios de recette d'interface du §13 se jouent avec les recettes d'interface du plan de recette utilisateur.

## 1. Objectif du projet

Faire évoluer les deux scripts existants pour installer une chaîne locale, open source et automatisée de **mise à jour, correction, validation et redéploiement des applications**, en conservant l’architecture **Forgejo → Woodpecker → GitOps → Argo CD**, sur le cluster kiac/k3s existant.

La boucle attendue est la suivante :

```text
Renovate surveille les dépendances
    ↓
Branche + PR + commit mettant à jour le manifeste et le lockfile
    ↓
Tests de non-régression + contrôles de sécurité
    ├── Échec applicatif
    │       ↓
    │   OpenHands + LLM local oMLX
    │       ↓
    │   Correctif sur la même branche
    │       ↓
    │   Nouveau commit → nouvelle exécution complète de la CI
    │
    └── Succès
            ↓
        Construction d’une image immuable
            ↓
        Mini-déploiement isolé, piloté par Argo CD
            ↓
        Tests Playwright déterministes
            ↓
        Inspection complémentaire OpenHands + Playwright MCP + oMLX
            ├── Échec applicatif → boucle de correction
            └── Succès
                    ↓
                Fusion de la PR
                    ↓
                Promotion du même digest d’image dans Git
                    ↓
                Argo CD déploie en production
                    ↓
                Vérification du démarrage et de la disponibilité
```

**L’image déployée en production doit être exactement celle qui a été testée dans l’environnement temporaire.** Il ne faut pas reconstruire une autre image après validation.

La boucle de correction est automatique mais bornée : **trois tentatives par PR par défaut**, avec paramètres configurables. Une panne d’infrastructure ne doit pas déclencher une modification de code.

### Composants à ajouter

| Composant | Fonction |
|---|---|
| **Renovate self-hosted** | Détecter les mises à jour et créer les branches/PR avec les dépendances actualisées |
| **OSV-Scanner** | Vérifier les vulnérabilités des dépendances réellement résolues |
| **OpenHands Software Agent SDK** | Exécuter les agents correctifs et l’agent d’inspection UI |
| **Playwright Test** | Exécuter les scénarios UI de référence, reproductibles |
| **Playwright MCP** | Permettre à l’agent UI d’interagir avec le navigateur |
| **Service `mca-controller`** | Relier les outils : suivre les CI, lancer les agents, gérer les tentatives, fusionner et promouvoir |
| **Dépôt `apps-gitops`** | Porter les versions applicatives déployées en préproduction temporaire et en production |
| **Dépôt `demo-app`** | Démontrer et tester toute la boucle |
| **Images ARM64 locales spécialisées** | Fournir les outils nécessaires sans installations implicites pendant les tâches |

**Argo CD Image Updater ne fait pas partie de cette architecture.** La promotion doit résulter d’une validation explicite d’un digest, pas de la simple apparition d’une image dans le registre. Le contrôleur écrit ce digest dans Git et Argo CD applique cet état.

---

## 2. Architecture à conserver et règles d’intégration

### 2.1. Préserver l’existant

Les scripts sources restent la référence pour :

* Le magasin **apple/container**, puis l’injection des images avec `kiac load image`.
* Le téléchargement robuste avec repli `crane`.
* L’export ARM64, le rétro-import et le contrôle de cohérence des archives.
* `offline-images/images.txt` et `SHA256SUMS`.
* Forgejo, Woodpecker, SonarQube et Argo CD.
* L’exposition par **HTTPRoute Gateway API**, pas par Ingress.
* Les noms locaux existants.
* Le dépôt `infra-gitops`.
* Les intégrations OAuth2 et les caches existants.

Ne pas profiter de cette extension pour changer arbitrairement les versions ou remplacer les composants existants.

### 2.2. Un seul propriétaire des déploiements

**Argo CD est le seul acteur qui applique les ressources applicatives en préproduction et en production.**

Woodpecker et `mca-controller` ne font pas de `kubectl apply`, `kubectl set image` ou `helm upgrade` sur ces applications. Ils demandent un déploiement en modifiant le dépôt `apps-gitops`.

`selfHeal` peut donc rester activé sans conflit : l’état attendu est toujours celui de Git.

### 2.3. Séparer les responsabilités

| Acteur | Responsabilité | Ce qu’il ne reçoit pas |
|---|---|---|
| Renovate | Créer une proposition de mise à jour | Accès Kubernetes et secrets de production |
| Woodpecker | Tester et construire | Droit de modifier la production |
| Agent OpenHands correctif | Produire un diff applicatif | PAT Git, token Woodpecker, accès Kubernetes |
| Agent OpenHands UI | Explorer une application temporaire | Droit de modifier le code ou de déployer |
| `mca-controller` | Orchestrer, publier les correctifs, fusionner et promouvoir | Accès direct au Mac ou au moteur de conteneurs |
| Argo CD | Réconcilier les déploiements depuis Git | Responsabilité de décider si les tests sont suffisants |

L’agent correctif **produit les modifications**, mais un composant de confiance vérifie le diff puis réalise le commit et le push. Ainsi, le LLM ne détient pas les credentials Git.

### 2.4. Deux niveaux de tests UI

* **Playwright Test** : scénarios fixes, assertions explicites, codes de sortie exploitables.
* **OpenHands + Playwright MCP** : exploration complémentaire des parcours prescrits, avec observations enregistrées.

Le verdict textuel du LLM ne doit jamais remplacer les tests Playwright. Les deux étapes sont requises lorsque l’inspection IA est activée. OpenHands SDK permet l’intégration MCP et le filtrage des outils exposés à l’agent. [Source](https://docs.openhands.dev/sdk/guides/mcp)

---

## 3. Livrables attendus de l’agent implémenteur

Produire **deux nouveaux scripts complets**, sans écraser les pièces jointes :

1. `mca-platform offline-images`
2. `mca-platform day0`

Ils doivent embarquer, ou générer automatiquement, tous les éléments nécessaires :

* Dockerfiles et sources des petites images d’intégration.
* Manifests Kubernetes et ressources Argo CD.
* Configuration Renovate.
* Configuration centrale des pipelines Woodpecker.
* Contrats applicatifs et politiques de validation.
* Programmes d’exécution OpenHands.
* Configuration MCP.
* Application de démonstration, tests et lockfiles.
* Vérifications de fonctionnement.
* Documentation d’exploitation générée.

Aucun fichier indispensable ne doit être laissé sous forme de « à écrire ultérieurement ». Le fichier `forgejo-values.yaml`, déjà requis par le script actuel, reste une dépendance existante à vérifier avant exécution.

### Paramètres à prévoir

| Paramètre | Fonction |
|---|---|
| `CLUSTER_NAME` | Cluster cible |
| `RECREATE_CLUSTER` | `0` par défaut ; interdit la suppression automatique du cluster existant |
| `OMLX_BASE_URL` | URL complète accessible depuis les pods, avec `/v1` |
| `OMLX_CODE_MODEL` | Identifiant exact du modèle de correction |
| `OMLX_UI_MODEL` | Identifiant exact du modèle d’inspection UI |
| `OMLX_API_KEY_FILE` | Fichier contenant la clé oMLX |
| `MAX_FIX_ATTEMPTS` | `3` par défaut |
| `MAX_AGENT_STEPS` | Limite d’actions par conversation |
| `AGENT_TIMEOUT_SECONDS` | Durée maximale d’un agent |
| `INFRA_RETRY_LIMIT` | Tentatives limitées pour les erreurs techniques transitoires |
| `RENOVATE_INTERVAL_MINUTES` | `15` par défaut |
| `CONTROLLER_POLL_SECONDS` | `60` par défaut |
| `MAX_CONCURRENT_FIXES` | `1` par défaut |
| `MAX_CONCURRENT_PREVIEWS` | `1` par défaut |
| `ARTIFACT_RETENTION_DAYS` | Durée de conservation des preuves |
| `WOODPECKER_TOKEN_FILE` | Token obtenu après amorçage OAuth2 |
| `PROJECTS_CONFIG_FILE` | Liste et contrats des projets surveillés |
| `DEMO_ENABLED` | Activation de l’application de démonstration |

Ne pas inventer une adresse `host.docker.internal`, un port oMLX ou un nom de modèle. Ces valeurs sont des entrées explicites.

---

## 4. Premier script : préparation des images et des ressources

### 4.1. Versions de référence vérifiées

Ces références ont été vérifiées dans les registres ou les publications officielles pendant cette révision.

| Élément | Référence |
|---|---|
| Renovate | `ghcr.io/renovatebot/renovate:44.264.1` |
| OSV-Scanner | `ghcr.io/google/osv-scanner:v2.6.0` |
| Builder kaniko maintenu | `ghcr.io/osscontainertools/kaniko:v1.28.5-debug` |
| Playwright | `mcr.microsoft.com/playwright:v1.64.0-noble` |
| OpenHands SDK | `openhands-sdk==1.53.0` |
| OpenHands Tools | `openhands-tools==1.53.0` |
| Playwright MCP | `@playwright/mcp@0.0.83` (`playwright-core` aligné sur `1.64.0` : un seul Chromium dans l'image) |

Les manifests ARM64 ont été vérifiés pour les quatre images publiées du tableau. Les packages OpenHands et MCP doivent être intégrés dans les images locales pendant leur préparation.

Utiliser le fork maintenu de kaniko, et non l’ancien dépôt Google archivé. [Source](https://raw.githubusercontent.com/osscontainertools/kaniko/v1.28.5/README.md)

**Attention à Playwright MCP :** la version `0.0.83` dépend d’une version alpha spécifique de Playwright. Ne pas supposer que son navigateur correspond automatiquement à celui de Playwright Test `1.64.0`. L’image d’inspection IA doit embarquer le navigateur attendu par sa propre version de MCP, puis passer un test réel de lancement et de navigation. [Source](https://raw.githubusercontent.com/microsoft/playwright-mcp/v0.0.83/package.json)

### 4.2. Images locales à construire

| Image locale | Contenu et usage |
|---|---|
| `mca-controller` | Contrôleur, API interne, extension de configuration Woodpecker, accès Git/API |
| `mca-ci-tools` | Outils CI, clients API, gestion des rapports ; aucune installation dynamique d’outils |
| `mca-openhands-repair-node` | Python ≥ 3.12, SDK/Tools OpenHands, Git et environnement Node du projet démo |
| `mca-ui-runner` | SDK OpenHands, Playwright Test, Playwright MCP et navigateurs préinstallés |

OpenHands SDK est sous licence MIT et peut fonctionner avec un LLM local ; son mode local exécute les outils dans le processus et l’environnement où le SDK est lancé. Ici, cet environnement sera un **Job Kubernetes jetable**, et non macOS. [Source](https://docs.openhands.dev/sdk) [Source](https://docs.openhands.dev/sdk/arch/overview)

Pour les futurs projets Maven, Python ou Go, prévoir une image de réparation spécifique au profil du projet. L’image Node du POC ne doit pas être présentée comme un environnement universel.

### 4.3. Épinglage et inventaire

Le premier script doit :

* Épingler les images de base, les packages Python/npm et leurs dépendances transitives.
* Enregistrer les digests ARM64 des images téléchargées et les digests des images construites.
* Ajouter toutes les images utilisées aux tableaux et manifestes existants.
* Conserver le fonctionnement actuel des archives et de `kiac load image`.
* Produire un verrou de versions lisible par le second script.
* Vérifier l’architecture des images effectivement exportées.
* Interdire `latest` dans les ressources générées.

L’inventaire doit aussi couvrir les images de base de l’application démo, celles des jobs et les éventuels init containers : **il ne se limite pas aux images des services permanents**.

### 4.4. Détection de dérive étendue

Conserver la détection actuelle des images des charts, puis ajouter un contrôle des images présentes dans :

* Les manifests supplémentaires.
* Les templates de Jobs.
* Les pipelines centraux.
* Les Dockerfiles applicatifs et workers.
* Les ressources de démonstration.

Un échec de rendu Helm ou une ressource impossible à analyser doit être bloquant. Ne pas masquer une erreur avec `|| true` puis annoncer « aucune dérive ».

### 4.5. Ressources préparées hors ligne

Créer dans le répertoire de cache une archive de ressources comprenant :

* Les sources et configurations nécessaires.
* Les contrats de projet.
* Les fixtures du POC.
* Les manifests générés sans secrets.
* Les lockfiles réels des dépendances de démonstration.

Cette archive doit être couverte par `SHA256SUMS`.

**Le cache d’images ne constitue pas une chaîne entièrement déconnectée.** Renovate, les bases de vulnérabilités et le téléchargement des nouvelles dépendances nécessitent encore un accès réseau, sauf ajout ultérieur de miroirs locaux. Ne pas annoncer un fonctionnement intégralement hors ligne.

---

## 5. Second script : installation non destructive

### 5.1. Gestion du cluster

Le script actuel supprime puis recrée le cluster. Le nouveau doit avoir deux comportements explicites :

* **Cluster existant, comportement par défaut** : utiliser son contexte, préserver les volumes, dépôts, comptes et données.
* **Recréation explicitement demandée** : vérifier les sauvegardes et afficher clairement les conséquences avant l’opération.

Aucune suppression automatique de cluster ou de dépôt en mode normal.

Les opérations d’amorçage doivent être idempotentes : détecter l’existant, vérifier son état, créer seulement ce qui manque, mettre à jour les ressources prévues.

### 5.2. Répertoires GitOps

Conserver `infra-gitops` pour les outils et politiques de confiance. Ajouter :

```text
infra-gitops/
    mca/
        controller/
        renovate/
        workers/
        policies/
        projects/
        ci-profiles/
        tests-reference/
        argocd/

apps-gitops/
    bases/
        demo-app/
    previews/
        <identifiant-de-candidat>/
    production/
        demo-app/
```

`apps-gitops` est distinct pour que le compte de promotion applicative n’ait pas besoin de modifier les déploiements de Forgejo, Woodpecker ou les politiques du contrôleur.

Les applications utilisent **Kustomize**, avec des références d’images par digest. Aucun placeholder `{{TAG}}` traité à l’exécution par `envsubst`.

### 5.3. Secrets

Les secrets doivent être créés dans Kubernetes par le script, avec des copies locales protégées si nécessaire.

**Ne pas committer de Secret Kubernetes en base64 dans Git.** Base64 n’est pas un chiffrement.

Ne pas afficher les clés dans les logs, ne pas les inclure dans les prompts et ne pas les enregistrer dans les rapports OpenHands.

---

## 6. Réseau, registre et isolation

### 6.1. Forgejo : un nom canonique

Utiliser `http://forgejo.mca.local` comme URL canonique pour :

* L’API Forgejo.
* Les URLs Git.
* Le registre d’images.
* Le stockage des rapports.

Le service Kubernetes du script actuel s’appelle **`forgejo-http`**, pas `forgejo`. Toute utilisation d’un nom interne doit correspondre aux Services réellement installés.

### 6.2. Distinguer DNS des pods et DNS des nœuds

Le ConfigMap CoreDNS actuel contient des entrées explicites pour trois domaines. Il ne fournit pas automatiquement une résolution de tous les `*.local`.

Pour les préproductions temporaires, les tests peuvent utiliser directement le Service Kubernetes du namespace candidat : cela évite d’ajouter un domaine à chaque tentative.

Pour le registre, vérifier séparément :

1. La résolution depuis les pods.
2. La résolution depuis les VM-nœuds.
3. L’accès à `/v2/` depuis les nœuds.
4. Le téléchargement réel d’une image applicative.

**Containerd télécharge les images depuis le nœud, pas via le DNS du pod.**

### 6.3. Registre HTTP local

Si le registre Forgejo reste en HTTP :

* Configurer le builder avec `--insecure-registry=forgejo.mca.local`, limité à ce registre.
* Configurer `/etc/rancher/k3s/registries.yaml` sur chaque nœud concerné pour utiliser l’endpoint HTTP.
* Assurer la résolution de `forgejo.mca.local` vers une adresse de Gateway accessible depuis les VM.
* Appliquer la configuration et redémarrer les services K3s concernés selon le mécanisme réellement disponible dans la version kiac installée.
* Valider par un téléchargement réel avant de continuer.

`imagePullSecrets` ne règle pas à lui seul le transport HTTP. K3s demande une configuration de registre sur les nœuds lorsqu’un registre n’utilise pas TLS. [Source](https://docs.k3s.io/installation/private-registry)

Ne pas ajouter globalement `--skip-tls-verify` : ce n’est pas le réglage nécessaire pour un registre HTTP.

### 6.4. Namespaces et comptes de service

Prévoir des espaces séparés pour :

* Les services de contrôle.
* Les exécutions CI autonomes.
* Les workers OpenHands.
* Chaque mini-déploiement candidat.
* La production.

Les workers et les pods applicatifs temporaires doivent avoir :

* Pas de `hostPath`.
* Pas de socket Docker/containerd.
* Pas de montage des répertoires du Mac.
* Pas de mode privilégié.
* Pas de réseau hôte.
* Pas de token Kubernetes monté automatiquement.
* Des ressources, délais et limites de concurrence.
* Des restrictions réseau effectivement testées.

Ajouter un agent Woodpecker dédié aux pipelines MCA, dans un namespace CI dédié, sans perturber l’agent actuel. Le compte exécutant les workloads CI ne doit pas hériter du RoleBinding `edit` existant du namespace `woodpecker`.

Un conteneur partage le noyau de sa VM-nœud : cette isolation n’est pas équivalente à une VM distincte par tâche. Les mesures ci-dessus limitent les accès ; elles ne doivent pas être présentées comme une garantie absolue.

---

## 7. Renovate et propriété des branches

### 7.1. Compte et configuration

Créer un compte `renovate-bot`, avec accès aux seuls dépôts déclarés.

Déployer Renovate comme CronJob :

* Toutes les quinze minutes par défaut.
* `concurrencyPolicy: Forbid`.
* Cache persistant pour éviter les téléchargements répétés inutiles.
* Liste explicite des dépôts, sans découverte globale.
* Managers limités à ceux des projets déclarés.
* Scripts d’installation et commandes post-upgrade désactivés par défaut.
* Dashboard de dépendances activé.
* Détection OSV activée pour les écosystèmes couverts.

### 7.2. Autorité de fusion unique

Configurer **`automerge: false` dans Renovate**, y compris pour les alertes de sécurité.

Renovate crée les propositions ; **`mca-controller` est le seul responsable de la fusion automatique**, après vérification de toutes les étapes.

Cela conserve une mise à jour entièrement automatique, tout en évitant deux composants concurrents chargés de fusionner.

### 7.3. Prise en main par OpenHands

Lorsqu’une branche nécessite une correction :

1. Le contrôleur réserve la PR.
2. Il ajoute le label de prise en main configuré comme `stopUpdatingLabel`.
3. Si une exécution Renovate est en cours, il reporte la correction au tour suivant (sans attendre ni bloquer le reste de la chaîne) ; sinon il vérifie à nouveau le SHA.
4. Il publie ensuite les correctifs OpenHands sur cette même branche.
5. Il gère lui-même la remise à jour par rapport à `main` si nécessaire.

Ne pas laisser Renovate régénérer une branche pendant qu’OpenHands y ajoute des corrections. Renovate documente explicitement son comportement lorsqu’un autre auteur ajoute un commit sur une de ses branches. [Source](https://docs.renovatebot.com/updating-rebasing/) [Source](https://github.com/renovatebot/renovate/blob/main/docs/usage/configuration-options.md)

---

## 8. Contrôleur MCA et pipeline de confiance

### 8.1. Rôle du contrôleur

Le module d’intégration doit être petit, explicite et sans LLM dans sa logique décisionnelle.

Il doit :

* Lire la configuration des projets.
* Suivre les PR et les pipelines Woodpecker.
* Associer chaque résultat au **dépôt, PR, SHA, pipeline et digest exacts**.
* Classifier les échecs.
* Lancer les workers.
* Publier les diffs admissibles.
* Créer les préproductions dans Git.
* Vérifier la synchronisation Argo CD.
* Fusionner puis promouvoir.
* Conserver les preuves et l’historique.

### 8.2. État durable et idempotence

Conserver sur un PVC un état durable par tâche :

* Dépôt et numéro de PR.
* SHA de base et SHA candidat.
* Pipeline Woodpecker.
* Nombre de tentatives.
* Job actif.
* Digest construit.
* Révision GitOps de préproduction.
* Résultats non-régression, sécurité, UI fixe et UI IA.
* État de fusion et de promotion.
* Cause d’arrêt éventuelle.

Une tâche déjà traitée ne doit pas être relancée après redémarrage. Un ancien pipeline en échec ne doit pas déclencher une correction si la branche a avancé.

Les compteurs doivent être enregistrés dans cet état, **pas déduits du nombre de commits portant un préfixe**.

### 8.3. Configuration CI indépendante de la branche candidate

Ne pas protéger la CI avec un simple step qui vérifie son propre fichier : une branche pourrait supprimer ce step.

Utiliser l’**extension de configuration Woodpecker en mode exclusif**, uniquement pour les dépôts de MCA :

* Le contrôleur fournit une configuration centrale issue d’`infra-gitops`.
* Le fichier `.woodpecker.yaml` d’une branche candidate n’est pas utilisé.
* Les requêtes Woodpecker sont vérifiées par signature HTTP.
* La clé publique Woodpecker est connue et vérifiée.
* Le mode d’envoi des credentials `netrc` reste désactivé si inutile.
* Les dépôts inconnus sont refusés.

Woodpecker fournit ce mécanisme exclusif et signe les requêtes d’extension avec une paire de clés Ed25519. [Source](https://woodpecker-ci.org/docs/usage/extensions/configuration-extension) [Source](https://woodpecker-ci.org/docs/usage/extensions)

### 8.4. Contrat par projet

Chaque projet déclaré doit disposer d’un contrat de confiance décrivant :

* Dépôt, branche principale et profil technique.
* Commandes de build et de tests.
* Chemins des manifests et lockfiles.
* Suite de tests de référence.
* Politique OSV.
* Procédure de construction d’image.
* Port, readiness et endpoint de santé.
* Scénarios Playwright et parcours UI IA.
* Chemins modifiables par l’agent.
* Chemins interdits.
* Ressources et délais.
* Politique de promotion.

Les tests existants sont réutilisés, mais l’agent ne peut pas modifier les tests de référence, les assertions, les politiques ou les commandes pour rendre artificiellement la CI verte.

---

## 9. Pipeline candidat : étapes exactes

Utiliser un workflow central avec workspace partagé et dépendances explicites.

| Étape | Action | Condition de réussite |
|---|---|---|
| `candidate-policy` | Vérifier origine, SHA et chemins modifiés | Diff admissible et candidat actuel |
| `install` | Installer depuis le lockfile dans l’environnement isolé | Installation réussie |
| `regression` | Compiler et exécuter les tests de référence | Tous les contrôles requis réussissent |
| `security` | Scanner les dépendances résolues avec OSV | Politique de sécurité respectée |
| `build-image` | Construire et pousser une image candidate | Digest enregistré |
| `preview-request` | Demander au contrôleur une préproduction GitOps | Demande associée au candidat exact |
| `preview-ready` | Attendre la réconciliation Argo CD et la readiness | Bon digest et application disponible |
| `playwright-fixed` | Exécuter les scénarios UI fixes | Assertions réussies |
| `ui-agent-request` | Lancer l’inspection OpenHands/MCP | Rapport complet accepté |
| `publish-evidence` | Conserver rapports et traces | Preuves disponibles |
| `candidate-result` | Publier le résultat final | Toutes les étapes obligatoires sont vertes |

### 9.1. Sécurité OSV

Utiliser la syntaxe **OSV-Scanner v2**, vérifiée avec les aides du binaire épinglé, et non une commande ancienne recopiée.

La politique doit distinguer :

* Vulnérabilité ciblée toujours présente : échec.
* Nouvelle vulnérabilité interdite : échec.
* Exception existante explicitement documentée : traitement selon politique.
* Erreur réseau, base indisponible ou rapport invalide : état inconnu, **pas succès**.

Ne jamais mettre le scan en « warning avec exit 0 » pour que le POC passe.

Pour la démonstration initiale, une vulnérabilité attendue peut être enregistrée comme **résultat négatif de référence**, mais aucune image vulnérable ne doit être promue pour autant.

### 9.2. Construction de l’image

* Tag unique incluant SHA et identifiant d’exécution.
* Digest écrit dans un fichier de résultat.
* Credentials de registre disponibles seulement au step de publication.
* Aucun credential dans les layers ou les build args.
* Dockerfile et recette de build soumis au contrat de confiance.
* Pas de reconstruction après validation.

### 9.3. Mini-déploiement

Créer un environnement **par candidat et exécution**, et non un unique namespace `staging` partagé.

Son identifiant doit inclure au minimum le projet, la PR et l’exécution. Le contrôleur écrit un overlay Kustomize sous `apps-gitops/previews/`.

Un ApplicationSet, installé une fois, découvre les répertoires de préproduction et crée les Applications correspondantes. Le générateur Git par répertoire est un mécanisme documenté d’Argo CD. [Source](https://argo-cd.readthedocs.io/en/release-2.7/operator-manual/applicationset/Generators-Git/)

Avant les tests, contrôler :

* Application synchronisée sur la révision attendue.
* Ressources saines.
* Readiness réussie.
* Digest effectif correspondant au candidat.
* Données de test isolées et reproductibles.

### 9.4. Conservation des preuves

Utiliser le **registre de packages génériques Forgejo existant**, sans ajouter MinIO pour ce POC.

Conserver :

* Rapports des tests.
* Résultat OSV.
* Métadonnées du digest.
* Rapport Playwright, screenshots et traces.
* Rapport d’inspection IA et journal des actions.
* Résultats de promotion.

La version du package doit inclure l’identifiant d’exécution pour éviter les collisions. Forgejo permet l’upload de fichiers génériques par HTTP PUT authentifié. [Source](https://forgejo.org/docs/v16.0/user/packages/generic/)

Un step terminal doit publier les preuves sur succès **et** échec, avant la destruction du workspace. Une trace perdue ne doit pas être remplacée par une simple mention « upload artifacts ».

---

## 10. OpenHands et connexion oMLX

### 10.1. Configuration LLM

Les programmes d’exécution utilisent explicitement les paramètres du SDK :

| Paramètre SDK | Valeur |
|---|---|
| `base_url` | `OMLX_BASE_URL` |
| `model` | Modèle déclaré, avec préfixe fournisseur OpenAI-compatible si requis par LiteLLM |
| `api_key` | Valeur provenant du Secret alimenté par `OMLX_API_KEY_FILE` |
| Limites | Timeout, nombre d’actions et concurrence configurés |

Le SDK expose ces paramètres et utilise LiteLLM pour l’accès aux fournisseurs. Ne pas mélanger cette configuration avec les anciennes variables de runtime Docker d’OpenHands. [Source](https://docs.openhands.dev/sdk/guides/mcp) [Source](https://docs.openhands.dev/sdk/arch/llm)

Au préflight :

1. Tester l’accès depuis un pod.
2. Interroger `/v1/models`.
3. Vérifier les modèles configurés.
4. Effectuer un appel minimal.
5. Vérifier un véritable appel d’outil.

Une réponse HTTP 200 à `/models` ne prouve pas que le modèle sait utiliser les outils.

Ne pas supposer une clé `dummy`. oMLX peut exiger une clé, notamment pour les clients externes ; sa configuration d’authentification doit être respectée. [Source](https://github.com/jundot/omlx/issues/134)

### 10.2. Agent correctif

Pour chaque tentative :

1. Préparer un snapshot du dépôt au SHA exact en échec.
2. Ajouter le diff de mise à jour, les logs filtrés et le contrat de tâche.
3. Exécuter OpenHands dans un Job éphémère.
4. Autoriser uniquement les outils nécessaires à la modification et aux tests locaux.
5. Récupérer le diff produit.
6. Vérifier les chemins, l’absence de secrets et la politique de modification.
7. Vérifier que la branche distante n’a pas changé.
8. Configurer l’identité Git du publisher.
9. Créer et pousser un commit normal, sans force-push.
10. Attendre la nouvelle CI complète.

L’agent ne peut pas :

* Rétrograder la dépendance vers une version interdite.
* Supprimer ou neutraliser un test.
* Modifier les scénarios UI de référence.
* Ajouter une exception OSV.
* Modifier les politiques, workflows ou manifests de production.

### 10.3. Classification des échecs

| Échec | Traitement |
|---|---|
| Compilation, assertion, incompatibilité API | OpenHands correctif |
| Application qui ne démarre pas à cause du code | OpenHands correctif |
| Fonctionnement UI incorrect | OpenHands correctif |
| Timeout oMLX, DNS, registre indisponible | Retry technique limité ; aucune modification de code |
| Base OSV indisponible | Bloquer la validation ; aucune promotion |
| Diff interdit ou rapport incomplet | Arrêt et signalement |
| Plafond atteint | PR laissée ouverte, commentaire et état d’escalade |

### 10.4. Agent UI

Exécuter l’agent UI dans un Job distinct :

* Sans terminal ni éditeur de fichiers.
* Sans credentials Git.
* Sans accès production.
* Avec Playwright MCP lancé localement dans le pod.
* Avec navigateur headless et profil jetable.
* Avec accès uniquement à la préproduction ciblée, à oMLX et aux endpoints de rapport nécessaires.

Fournir des parcours explicites : ouvrir la page, vérifier les éléments, réaliser une navigation, soumettre un formulaire de test, vérifier le résultat attendu.

Le rapport doit inclure :

* Identité du candidat.
* Parcours exécutés.
* Résultats des contrôles requis.
* Observations et erreurs console pertinentes.
* Captures et références aux preuves.
* Résultat `pass`, `fail` ou `inconclusive`.

Le contrôleur doit vérifier que les parcours obligatoires ont réellement été exécutés et que les preuves existent. **`inconclusive` n’autorise pas un déploiement.**

Les options d’origines autorisées de Playwright MCP ne constituent pas une frontière de sécurité : les restrictions réseau doivent être imposées séparément. [Source](https://raw.githubusercontent.com/microsoft/playwright-mcp/v0.0.83/README.md)

Un modèle textuel avec appels d’outils peut exploiter les snapshots structurés de la page. L’analyse visuelle des screenshots nécessite en plus un modèle compatible vision. Le choix et l’hébergement des modèles restent hors du périmètre des scripts.

---

## 11. Fusion et promotion GitOps

### 11.1. Protection Forgejo

Configurer `main` :

* Push direct interdit aux comptes d’automatisation.
* Force-push interdit.
* Statuts requis activés.
* Fusion réservée au compte du contrôleur.
* Branche à jour requise.
* Pas de bypass automatique des protections.

Pour le POC autonome, aucune approbation humaine n’est requise lorsque tous les contrôles sont satisfaits.

Utiliser les routes API réelles de Forgejo 16 :

* Création : `POST /api/v1/repos/{owner}/{repo}/branch_protections`
* Modification : `PATCH /api/v1/repos/{owner}/{repo}/branch_protections/{name}`

Les champs vérifiés comprennent `required_approvals`, `status_check_contexts`, `block_on_outdated_branch` et les whitelists de fusion. [Source](https://code.forgejo.org/forgejo/forgejo/raw/tag/v16.0.2/templates/swagger/v1_json.tmpl)

### 11.2. Statut MCA obligatoire

Ajouter un contexte stable, par exemple `mca/validated`, publié **uniquement par le contrôleur** sur le SHA exact validé.

Ce statut est réussi seulement si :

* Non-régression réussie.
* Politique de sécurité respectée.
* Préproduction du bon digest disponible.
* Playwright fixe réussi.
* Inspection IA réussie lorsqu’elle est obligatoire.
* Preuves présentes.
* Branche actuelle et base compatibles.

Ne pas deviner le nom des checks Woodpecker : les découvrir dans Forgejo après une première exécution, puis vérifier la protection configurée.

### 11.3. Fusion sans changement de candidat

Pour la démonstration, configurer la fusion **fast-forward-only**.

Avant fusion :

1. Relever les SHA actuels de `main` et de la PR.
2. Vérifier qu’ils correspondent aux conditions de validation.
3. Si `main` a avancé, remettre la branche à jour puis refaire la validation.
4. Fusionner avec `head_commit_id` et `force_merge: false`.
5. Vérifier que `main` pointe sur le SHA attendu.

Forgejo 16 expose la fusion `fast-forward-only` et le contrôle `head_commit_id`. [Source](https://code.forgejo.org/forgejo/forgejo/raw/tag/v16.0.2/templates/swagger/v1_json.tmpl)

### 11.4. Promotion

Après fusion confirmée :

1. Modifier uniquement le digest de `apps-gitops/production/<projet>`.
2. Committer avec les références de PR, SHA, digest et validation.
3. Laisser Argo CD synchroniser.
4. Attendre readiness et santé.
5. Vérifier le digest déployé.
6. Exécuter un smoke test post-déploiement.
7. Enregistrer le résultat.

Le pipeline déclenché sur `main` vérifie la correspondance avec la validation existante ; il ne reconstruit pas une nouvelle image.

### 11.5. Retour arrière

Conserver le digest de production précédent.

Un rollback doit être un **nouveau commit GitOps** rétablissant ce digest, puis une synchronisation Argo CD. Ne pas utiliser une modification impérative que `selfHeal` annulerait.

Si le rollback réintroduit une vulnérabilité connue, enregistrer explicitement cet état et arrêter les promotions automatiques de la tâche. Pour le POC, utiliser une application sans migration de données irréversible.

---

## 12. Amorçage Woodpecker et ajout des projets

### 12.1. Première connexion obligatoire

Ne pas fabriquer un token Woodpecker en écrivant dans sa base de données.

Prévoir dans le second script deux phases relançables :

* **Installation** : déployer les composants et préparer les dépôts.
* **Finalisation** : après première connexion OAuth2 et fourniture du token Woodpecker.

Si le token manque, le script doit annoncer précisément :

> Infrastructure installée ; activation de la boucle MCA en attente du token Woodpecker.

Il ne doit pas annoncer « environnement pleinement opérationnel ».

### 12.2. Finalisation automatisée

Une fois le token disponible :

* Activer les dépôts dans Woodpecker.
* Vérifier les webhooks.
* Résoudre leurs identifiants Woodpecker.
* Configurer l’extension exclusive.
* Installer les secrets nécessaires aux steps autorisés.
* Vérifier l’agent CI dédié.
* Lancer un pipeline de référence.
* Vérifier les statuts Forgejo et les protections.

Woodpecker 3.17 utilise des identifiants de dépôt dans ses routes API. Résoudre le dépôt par `/api/repos/lookup/{owner}/{repo}`, puis utiliser notamment `/api/repos/{repo_id}/pipelines` et `/api/repos/{repo_id}/logs/{pipeline_number}/{step_id}`. [Source](https://raw.githubusercontent.com/woodpecker-ci/woodpecker/v3.17.0/server/router/api.go)

### 12.3. Application de démonstration

Générer une vraie petite application Node avec :

* Une dépendance vulnérable précise et un correctif connu.
* Un lockfile complet.
* Des tests unitaires non vides.
* Un endpoint de santé.
* Plusieurs parcours UI.
* Des fixtures reproductibles.
* Une image applicative construite réellement.

Ne pas limiter le POC à « une page qui charge » et `npm test` vide : cela ne démontrerait pas la capacité de détecter une régression.

### 12.4. Ajout d’un projet réel

L’ajout d’un projet doit passer par une configuration déclarative et une commande de réconciliation du second script.

Cette opération doit :

1. Vérifier le contrat et les tests.
2. Donner à Renovate les droits nécessaires.
3. Configurer Woodpecker et les protections.
4. Créer la destination GitOps.
5. Vérifier les images de workers adaptées.
6. Lancer une validation initiale.
7. Activer la surveillance seulement si cette validation réussit.

**Une application sans tests ni contrat UI ne devient pas automatiquement correctement couverte grâce à un LLM.**

---

## 13. Plan de recette obligatoire

L’agent implémenteur doit fournir un mode de vérification et des scénarios reproductibles.

| Test | Résultat attendu |
|---|---|
| Syntaxe Bash et analyse statique | Deux scripts valides |
| Vérification des archives | Checksums corrects, images ARM64 complètes |
| Inventaire des images | Aucune image utilisée absente du cache |
| Réexécution du Day-0 | Aucun cluster, dépôt, volume ou compte supprimé |
| Authentification oMLX | Appel et appel d’outil réussis depuis un worker |
| Accès registre | Push CI et pull réel depuis chaque nœud |
| Mise à jour nominale | Renovate crée un commit et une PR ; tests et promotion réussissent |
| Régression unitaire | Échec → OpenHands → commit correctif → re-test complet |
| Régression UI | Échec Playwright → correction applicative → revalidation |
| Plafond des tentatives | Aucun Job supplémentaire au-delà de la limite |
| Panne oMLX | Aucun commit inutile et aucune promotion |
| Panne OSV | Aucun faux succès |
| Pipeline candidat modifié | Configuration centrale toujours utilisée ; modification interdite détectée |
| Tests neutralisés | Diff rejeté |
| Dépendance rétrogradée | Correctif rejeté |
| Push direct sur `main` | Refusé |
| Worker compromis simulé | Pas d’accès Kubernetes, production ou secrets du contrôleur |
| Deux candidats concurrents | Préproductions et rapports distincts |
| Branche modifiée pendant un agent | Diff obsolète non publié |
| Redémarrage du contrôleur | Reprise sans doublon ni perte de compteur |
| Promotion | Digest de production identique au digest testé |
| Rapport UI incomplet | Promotion bloquée |
| Échec de readiness production | Échec enregistré et traitement de rollback vérifié |
| Nettoyage | Préproduction supprimée via GitOps après conservation des preuves |
| Ajout d’un deuxième projet | Surveillance et chaîne activées sans modification manuelle des scripts |

### Critères de livraison

Les deux scripts ne sont considérés comme terminés que si :

* Tous les composants et ressources requis sont générés.
* Les valeurs API et commandes correspondent aux versions épinglées.
* Aucun `TODO` ne concerne une fonction indispensable.
* Les secrets sont absents des dépôts et des logs.
* Le fonctionnement nominal **et les blocages** sont démontrés.
* Les déploiements passent exclusivement par GitOps.
* La production reçoit le même digest que la préproduction validée.
* Le résumé final distingue clairement **installé**, **configuré**, **testé** et **en attente d’amorçage**.

**Ce document est la spécification de génération des deux nouveaux scripts. Les fichiers joints n’ont pas été modifiés et aucune installation de cette extension n’a été exécutée.**
