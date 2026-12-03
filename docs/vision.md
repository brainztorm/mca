# Vision du projet MCA

Ce document présente la finalité de MCA (Maintenance Continue Automatisée), ses choix structurants, son périmètre actif et son hors-périmètre.

## Pourquoi MCA

| Choix | Raison |
|---|---|
| **Mac Apple Silicon, tout en local** | Machine compacte, performante et sobre en énergie ; le code, les secrets et les modèles restent sur la machine (souveraineté). La mémoire unifiée permet l'inférence locale via oMLX. |
| **100 % Go** | Un seul langage pour la plateforme, le contrôleur, le pipeline central, la console TUI, la fabrication et les contrôles qualité : 15 binaires compilés hors ligne (`mca-*`), zéro script shell ni Python dans le dépôt. |
| **Micro-VM Apple `container` (+ `kiac`)** | Chaque nœud du cluster est une micro-VM légère : isolation matérielle, démarrage rapide, aucun Docker Desktop. |
| **K3s** | Capacités Kubernetes complètes (déploiements déclaratifs, Gateway API, NetworkPolicies) dans une distribution légère mono-machine. |
| **Forgejo** | Forge Git rapide et sobre en ressources, avec registre d'images OCI et registre de paquets de preuves intégrés. |
| **Woodpecker CI** | CI légère et déclarative dont le pipeline est imposé par le contrôleur signé Ed25519. |
| **Argo CD et GitOps** | Git est l'unique source de vérité : déploiements tracés, relisibles et réversibles. |
| **oMLX + modèles locaux** | L'IA de réparation (OpenHands) et d'inspection visuelle tourne localement sans abonnement ni fuite de code. |

**Un projet bâti pour être fiable.**
- Contrôle qualité 100 % Go (`mca-check --all`) : `go vet ./...`, `go test -race -count=1 ./...`, `golangci-lint run ./...` (zéro exclusion), `check-project-rules` et `controller-doc`.
- Installation idempotente et relançable ; cache d'images OCI vérifié ; images promues par digest immuable (`sha256:`).
- Sécurité en profondeur : workers IA enfermés par NetworkPolicies et `mca-netpol-gate` (vérifié à chaque `--verify`), extension Woodpecker signée Ed25519, contrôle déterministe de chaque diff IA, branche `main` protégée.

## Objectif

Une chaîne CI/CD **locale, mono-plateforme et agentique** sur Mac Apple Silicon (cluster K3s `mca-cluster` via `kiac` et Apple `container`) qui assure le **maintien en condition opérationnelle et de sécurité (MCO / MCS)** d'applications conteneurisées : **Renovate** propose les mises à jour → **Woodpecker** (pipeline central `mca-ci-step` imposé par le contrôleur) exécute porte OSV, tests, **SonarQube** et **Kaniko** → préproduction **Argo CD** → **fusion fast-forward** par `mca-controller` → **promotion GitOps du même digest** en production. Un **worker IA éphémère** (`mca-worker-repair`, OpenHands + oMLX) répare les régressions ; tous les garde-fous sont déterministes dans le contrôleur Go.

## Principe directeur (14/10/2026)

« Privilégier la sécurité, patcher le plus vite possible, corriger via l'IA si problème, puis repousser en production même s'il reste un petit bug fonctionnel ; couverture complète des tests de sécurité mais **non bloquante** ; être informé a minima ; **ne pas laisser une application en production non patchée** alors qu'une bibliothèque a été corrigée. »

## Stade du projet : preuve de concept (02/11/2026)

MCA est une **preuve de concept** mono-plateforme (`AGENTS.md`, règle n° 4, `MCA-347`) : le présent démontre la boucle complète MCO/MCS avec des valeurs par défaut ; tout perfectionnement est proposé dans `issues/future/`. Le produit visé est une installation confiée à un administrateur qui administre la plateforme via `infra-gitops` (`R12`) ; relancer le Day-0 et le cycle court sont nos outils de développement.

## Phases

- **Phase 1 (livrée)** : mise à jour → porte OSV → tests unitaires et de non-régression (réparés par l'IA) → SonarQube (porte `MCA`) → image immuable → préproduction saine → fusion fast-forward → production au même digest.
- **Phase 2 (code livré, qualification réelle suivie par `MCA-410`)** : bloc `ui` optionnel activable dans le contrat (`fixed` Playwright + `ai` inspection visuelle via `mca-worker-ui`). Le contrat livré par défaut de `demo-app` laisse le bloc `ui` commenté.

## Hors périmètre actif (feuille de route)

Priorité de file aux failles importantes (`MCA-98`) · notifications d'équipe (`MCA-99`) · IA externe de secours, relais LLM, budgets et durcissement des clés (`MCA-123`) · PR ciblée pour dépendance indirecte (`MCA-235`) · place disque du Mac (`MCA-69`) · fonctionnement intégralement hors ligne (`MCA-72`) · liste centralisée des versions épinglées (`MCA-8`) · preuve réelle des contrôles UI (`MCA-410`) · pistes multi-langages (`MCA-160`).

## Critères de livraison

Critères du cahier des charges (`docs/product/requirements.md` §13) : composants générés, versions épinglées, aucun `TODO` bloquant, zéro secret dans Git ou les journaux, fonctionnement nominal et escalades démontrés, déploiements exclusivement GitOps, même digest en préproduction et en production, et résumé de conformité distinguant installé, configuré, testé et en attente d'amorçage.
