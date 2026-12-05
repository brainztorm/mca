# Ce que fait MCA pour vous

> **Navigation** : [Vue fonctionnelle](../../architecture/tech-choices/functional-overview.md) · [Mises à jour Renovate](renovate-updates.md) · [Réparation IA](ai-repair.md) · [Escalade](escalation.md) · [Glossaire](../glossary.md)

Ce que la plateforme fait automatiquement pour les applications d'un développeur.

### Le cycle complet d'une Pull Request dans MCA

```mermaid
flowchart LR
    PR["PR ouverte<br/>(Vous ou Renovate)"] --> SEC["Sécurité & Tests<br/>OSV · Unitaires · Qualité"]
    SEC -->|"Échec réparable"| IA["Réparation IA<br/>(bac à sable, 3 essais)"]
    IA -->|"Diff vérifié"| SEC
    SEC -->|"Vert"| BUILD["Image OCI &<br/>Préproduction"]
    BUILD -->|"Saine"| PROD["Fusion fast-forward<br/>→ Production"]
```

> **En bref** : MCA est une infrastructure d'intégration et de livraison continues (**CI/CD**) locale et sécurisée. Que la Pull Request vienne d'un développeur ou du robot **Renovate**, elle subit exactement les mêmes contrôles, bénéficie si besoin d'une réparation par l'IA locale dans un bac à sable isolé, puis est déployée automatiquement en production si tout est vert. Vous n'intervenez qu'en cas d'escalade (`mca-escalated`).

---

## Les garanties appliquées automatiquement

- **Surveillance automatique des dépendances** via **Renovate** (mises à jour de routine et correctifs de sécurité).
- **Portes de sécurité obligatoires** : analyse statique du code, détection des vulnérabilités connues (**CVE / GHSA**) dans les dépendances par **OSV-Scanner** avant toute installation, et interdiction d'ajouter des paquets non audités ou de modifier les fichiers protégés.
- **Construction hermétique d'images conteneurs** avec **Kaniko** directement dans le cluster (sans démon privilégié), publiées par empreinte cryptographique immuable (*digest* `sha256:`).
- **Préproductions éphémères automatiques** gérées en **GitOps** par **Argo CD** : chaque PR est démarrée dans un environnement jetable pour vérifier que l'application répond réellement avant toute fusion.
- **Tests de bout en bout (*end-to-end*, E2E) et audit visuel (sur activation dans le contrat)** : **Playwright** combiné à un Agent UI OpenHands pilotant un navigateur Chromium réel via le protocole **MCP** (*Model Context Protocol*). Un projet dont le contrat n'a pas de bloc `ui` (c'est le cas des contrats livrés de `demo-app` et `demo-break`) n'a ni étape Playwright, ni inspection IA : la préproduction doit seulement **démarrer et répondre**, puis la PR est validée sur les tests unitaires, la sécurité (OSV, Sonar) et l'intégrité.
- **Réparation autonome des régressions applicatives** : un worker OpenHands isolé connecté au modèle de langage local (**oMLX**) propose des correctifs ciblés, systématiquement relus par le contrôleur avant publication.
- **Promotion GitOps continue** : fusion stricte en **fast-forward** (branche strictement à jour sur `main`) et promotion du **même digest immuable** en production, avec retour arrière automatique si le démarrage échoue.
