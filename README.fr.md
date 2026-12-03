[English](README.md)

# MCA — Maintenance Continue Automatisée

Confiez votre application une fois. MCA surveille ses dépendances, teste les mises à jour et répare les régressions avec une IA locale.
La plateforme déploie les mises à jour validées via GitOps sur votre Mac Apple Silicon.
MCA est une preuve de concept pour les applications Node.js conteneurisées qui utilisent npm.

## Le problème

De nouvelles failles apparaissent alors que les dépendances vieillissent. Chaque mise à jour peut casser des tests et chaque déploiement peut échouer au démarrage. Suivre les alertes, préparer les correctifs et vérifier les déploiements devient un travail récurrent pour chaque application.

## Ce que vous y gagnez

- MCA donne la priorité aux correctifs de sécurité pour les mettre en production dès que les contrôles obligatoires passent.
- L’IA locale tente de réparer les régressions et relance les contrôles. Après trois tentatives infructueuses, une personne prend le relais.
- MCA vérifie le démarrage en préproduction et en production. Un échec au démarrage en production déclenche un retour arrière automatique.
- Les commentaires de PR, les étiquettes et une issue de dette de sécurité gardent la trace des décisions et des problèmes en suspens.
- Le code applicatif et l’inférence IA restent sur le Mac. L’inférence locale fonctionne sans abonnement.

## Le cycle de vie de votre application

```mermaid
flowchart LR
    A["Vous confiez votre application"] --> B["MCA surveille les failles et les dépendances"]
    B --> C["Renovate propose une mise à jour"]
    C --> D{"Les tests passent ?"}
    D -- "Non" --> E["L’IA locale tente une réparation"]
    E -- "Correctif soumis" --> D
    E -- "Tentatives épuisées" --> H["Intervention humaine"]
    D -- "Oui" --> F["Valider en préproduction éphémère"]
    F --> G["Promouvoir la même image en production"]
    G --> B
```

## Ce que MCA prend en charge et ce qui vous revient

| MCA prend en charge | Vous prenez en charge |
|---|---|
| La veille OSV, la maintenance quotidienne des dépendances et les PR de sécurité dédiées | Le code, les tests et le contrat du projet |
| Les tests de non-régression, la réparation IA locale, la porte qualité SonarQube si elle est activée et la préproduction éphémère | Les correctifs escaladés et la décision de reprendre les promotions après un retour arrière |
| La surveillance de la production toutes les six heures et le suivi de la dette de sécurité | Le suivi des PR et de l’issue de dette |
| L’analyse des dépendances npm pour Node.js | La sécurité de l’image de base du conteneur |

Cette preuve de concept ne propose ni notification externe ni analyse de l’image de base.

## Pourquoi cette stack

| Choix | Ce que ça vous apporte |
|---|---|
| Apple Silicon et mémoire unifiée | L’inférence IA locale sans abonnement |
| Apple `container` | Chaque nœud tourne dans une micro-VM isolée par le matériel, sans Docker Desktop |
| kiac et K3s | Un Kubernetes léger sur une machine, avec des manifestes Kubernetes standard |
| Go | Des outils compilés pour une installation relançable et des contrôles hors ligne |
| Forgejo, Woodpecker, Argo CD, Renovate et SonarQube | La forge, l’intégration continue, les déploiements, les mises à jour et les contrôles qualité en auto-hébergement |
| oMLX | Le modèle de réparation traite le code applicatif sur votre Mac |

## Architecture en couches

```mermaid
flowchart TB
    MAC["Mac Apple Silicon"] --> VM["Micro-VM Apple container"]
    MAC --> AI["oMLX sur le Mac hôte"]
    VM --> K3S["K3s géré par kiac"]
    K3S --> SERVICES["Services de la plateforme : Forgejo, Woodpecker, Argo CD, Renovate, SonarQube et MCA"]
    SERVICES --> APPS["Vos applications : préproduction et production"]
    SERVICES -->|"Inférence IA locale"| AI
```

## Démarrage rapide

Vérifiez les [prérequis d’installation](docs/manuals/administrator/installation.md), puis exécutez ces commandes depuis la racine du dépôt cloné. L’installation laisse la plateforme en Pause. Le passage en Production active les tâches automatiques, puis la dernière commande ouvre une PR de régression contrôlée sur l’application de démonstration.

```bash
go -C code run ./cmd/mca-build
export PATH="$PWD/.local/bin/mca/darwin-arm64:$PATH"
mca-platform setup --check
mca-platform setup
mca-platform platform production
mca-platform projects test-pr demo-app
```

- [Forgejo](http://forgejo.mca.local) (`ci-admin`). Consultez la PR ouverte, le commit de réparation IA, les commentaires du contrôleur, la fusion fast-forward et l’issue de dette de sécurité.
- [Woodpecker CI](http://woodpecker.mca.local). Suivez le pipeline central avec OSV, les tests, SonarQube, Kaniko, la préproduction et les preuves.
- [SonarQube](http://sonarqube.mca.local) (`admin`). Consultez la porte qualité `MCA`.
- [Argo CD](http://argocd.mca.local) (`admin`). Observez la préproduction éphémère puis la promotion du même digest dans `demo-app-prod`.

## Confier votre application

Suivez le [guide d’enrôlement](docs/manuals/administrator/projects.md) pour préparer votre projet Node.js.

```mermaid
flowchart LR
    A["Déclarer le contrat du projet par PR dans infra-gitops"] --> B["Laisser Argo CD synchroniser le contrat"]
    B --> C["Créer le dépôt de code Forgejo, la base et la configuration de production dans apps-gitops"]
    C --> D["Exécuter mca-platform day0 --add-project NOM"]
    D --> E["Réussir la validation initiale puis déployer la première version en production"]
    E --> F["MCA surveille les dépendances et valide les mises à jour"]
```

## Une faille de bout en bout

```mermaid
sequenceDiagram
    participant OSV
    participant R as Renovate
    participant CI as Woodpecker CI
    participant AI as IA locale
    participant C as Contrôleur MCA
    participant CD as Argo CD
    OSV-->>R: Publication d’une faille sur une dépendance directe
    R->>CI: Ouvre une PR de sécurité dédiée
    CI->>C: Signale l’échec des tests unitaires
    C->>AI: Demande une réparation
    AI->>CI: Soumet un correctif vérifié et relance la CI
    CI->>C: Transmet les contrôles réussis et le digest de l’image
    C->>CD: Déploie l’image en préproduction via GitOps
    CD-->>C: La préproduction démarre au digest attendu
    C->>C: Fusionne la PR validée
    C->>CD: Promeut le même digest via GitOps
```

Pour une dépendance indirecte, MCA demande un passage dédié à Renovate lorsque la régénération du fichier de verrouillage peut appliquer le correctif. Pour une faille connue sur une dépendance directe, Renovate ouvre une PR dédiée à son prochain passage, planifié toutes les 15 minutes.

## Garanties

- Les PR de sécurité passent en premier dans chaque projet. MCA consigne les écarts restants lorsque la politique de sécurité autorise un déploiement dégradé.
- Les tests unitaires et de non-régression doivent passer avant le déploiement, même pour un correctif de sécurité urgent.
- MCA vérifie le démarrage en préproduction et en production. Un échec au démarrage en production rétablit le digest précédent et suspend les promotions du projet jusqu’à la reprise par un administrateur.
- Le contrat du projet détermine les tests navigateur et l’inspection IA locale facultatifs.
- Seul le contrôleur MCA fusionne les PR validées. GitOps promeut exactement le digest validé en préproduction.

## Statut, limites et suite

MCA est une preuve de concept sur une seule machine. La plateforme prend en charge Node.js avec npm. Les contrôles navigateur et l’inspection visuelle par IA sont facultatifs, et leur qualification en conditions réelles est en cours. Les notifications externes et la prise en charge d’autres langages restent à venir. L’analyse des dépendances actuelle exclut l’image de base des conteneurs.

## Documentation par profil

| Profil | Pour commencer |
|---|---|
| Utilisateur | [Déroulement de la démo](docs/quickstart/mca-quick-start.md), [ce que fait MCA](docs/manuals/developer/what-mca-does.md) |
| Administrateur | [Installation](docs/manuals/administrator/installation.md), [exploitation quotidienne](docs/manuals/administrator/daily-operations.md), [enrôlement d’un projet](docs/manuals/administrator/projects.md), [règles de gestion](docs/manuals/administrator/business-rules.md) |
| Développeur | [Prise en main](docs/manuals/developer/quick-start.md), [cycle d’une PR](docs/manuals/developer/pull-request-lifecycle.md), [réparation IA](docs/manuals/developer/ai-repair.md) |
| Contributeur | [Architecture](docs/architecture/overview.md), [règles du dépôt](PROJECT_RULES.md), [consignes des agents](AGENTS.md), [stratégie de tests](docs/testing/strategy.md) |

## Auteur et licence

**Auteur** — Brainztorm

**Licence** — non précisée à ce jour
