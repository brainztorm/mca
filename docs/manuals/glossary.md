# Glossaire MCA

Ce document définit, en langage clair, les notions de sécurité, de qualité et de livraison logicielle ainsi que le vocabulaire propre à la plateforme **MCA**. Pour une vue d'ensemble du parcours d'une modification sans jargon, voir [`docs/architecture/tech-choices/functional-overview.md`](../architecture/tech-choices/functional-overview.md).

---

## 1. Notions générales de sécurité, qualité et livraison logicielle

| Terme | Définition simple et rôle dans MCA |
|---|---|
| **Analyse de teinte (*taint analysis*)** | Technique d'analyse de code qui suit le trajet d'une donnée venant de l'extérieur (formulaire, URL, en-tête HTTP) jusqu'à une opération sensible (requête SQL, commande système, écriture de fichier) afin de distinguer une vraie faille d'un code sain. |
| **Atteignabilité (*reachability*)** | Fait de vérifier si une fonction vulnérable d'une bibliothèque tierce est réellement appelée par l'application (réduit le bruit des faux blocages en SCA). |
| **CI / CD** | *Continuous Integration / Continuous Delivery* : chaîne automatisée qui vérifie chaque modification de code (tests, sécurité, qualité, empaquetage) puis la déploie sans geste manuel répétitif. |
| **CVE / GHSA / OSV** | Identifiants et bases publiques de vulnérabilités connues : **CVE** (*Common Vulnerabilities and Exposures*), **GHSA** (*GitHub Security Advisory*) et **OSV** (*Open Source Vulnerabilities*, base agrégée utilisée par MCA). |
| **DAST** | *Dynamic Application Security Testing* : tests de sécurité menés sur l'application **en fonctionnement** (en envoyant de vraies requêtes réseau), complémentaires de l'analyse du code source (SAST). |
| **Dépendance directe / transitive (indirecte)** | Une dépendance **directe** est explicitement demandée par l'application (ex. `express` dans `package.json`) ; une dépendance **transitive** (ou indirecte) est tirée automatiquement par une autre bibliothèque. |
| **Ed25519** | Algorithme de signature cryptographique rapide utilisé par `mca-controller` pour prouver à Woodpecker que le pipeline central vient bien du contrôleur et n'a pas été falsifié. |
| **EPSS / CISA KEV / OpenVEX** | Indicateurs de priorisation des vulnérabilités : **EPSS** estime la probabilité d'exploitation réelle sous 30 jours, **CISA KEV** recense les failles activement exploitées sur le terrain, et **OpenVEX** permet de documenter formellement qu'une CVE n'affecte pas le produit. |
| **Fail-closed / Fail-open** | **Fail-closed** : en cas d'erreur technique ou de doute, le contrôle bloque par prudence (règle de sécurité de MCA). **Fail-open** : en cas d'erreur, on laisse passer (évité en sécurité). |
| **Fast-forward (`git merge --ff-only`)** | Mode de fusion Git qui n'accepte d'avancer `main` que si la branche candidate est strictement à jour sur le dernier commit de `main`, garantissant que ce qui est fusionné est exactement ce qui vient d'être testé. |
| **Faux positif / Faux négatif** | **Faux positif** : alerte levée à tort sur un code sain (bloque inutilement une chaîne automatisée). **Faux négatif** : vraie faille ou vrai bug qui échappe au contrôle. |
| **Fichier de verrouillage (*lockfile*)** | Fichier généré par le gestionnaire de paquets (`package-lock.json`, `go.sum`, `uv.lock`, `pom.xml`…) qui fige la version exacte et l'empreinte de toutes les dépendances directes et transitives pour garantir des builds reproductibles. |
| **Image OCI / Registre OCI** | Format standard d'empaquetage d'une application et de ses dépendances système (conteneur), stocké dans un **registre OCI** (dans MCA : le registre intégré de Forgejo). |
| **Kustomize / Helm** | Outils déclaratifs Kubernetes : **Helm** empaquette les services de plateforme (chart `mca/services`), **Kustomize** assemble les manifestes de déploiement par environnement (`bases/`, `previews/`, `production/`). |
| **Licence libre OSI vs *source-available*** | Une licence **libre approuvée OSI** (MIT, Apache-2.0, BSD, GPL, AGPL, LGPL, MPL…) autorise librement l'usage, l'audit, la modification et la redistribution. Une licence ***source-available*** (ex. BSL, SSPL, Elastic License) laisse lire le code mais restreint l'usage ou la redistribution : MCA l'écarte. |
| **Linter** | Outil d'analyse statique qui détecte les bugs probables, erreurs de logique, variables inutilisées ou mauvaises pratiques sans exécuter le programme. |
| **NetworkPolicy** | Règle de pare-feu Kubernetes qui contrôle précisément quels pods peuvent communiquer entre eux ou sortir vers le réseau (dans MCA : tout est bloqué par défaut pour les workers IA, sauf quelques destinations explicites). |
| **Playwright / MCP** | **Playwright** pilote un vrai navigateur web pour tester une interface utilisateur. **MCP** (*Model Context Protocol*) est le protocole qui permet à l'agent IA d'interagir avec ce navigateur pour inspecter visuellement les écrans. |
| **Pull Request (PR)** | Proposition de modification de code soumise sur la forge Git (Forgejo) avant intégration dans la branche principale `main`. Dans MCA, toute PR — humaine ou Renovate — passe par les mêmes contrôles. |
| **SARIF** | *Static Analysis Results Interchange Format* : format JSON standard utilisé par les outils d'analyse (linters, SAST, SCA) pour reporter leurs alertes (règle, fichier, ligne, gravité) de façon homogène. |
| **SAST** | *Static Application Security Testing* : analyse automatique du **code source écrit dans l'application** (sans l'exécuter) pour repérer des failles de sécurité comme les injections SQL, l'exécution de commandes ou les failles XSS. |
| **SBOM (*Software Bill of Materials*)** | Inventaire structuré — comparable à une liste d'ingrédients — de toutes les bibliothèques tierces embarquées dans une application ou une image conteneur, généralement au format standard **CycloneDX** ou **SPDX**. Il permet de savoir instantanément si un logiciel déjà en production est touché par une nouvelle faille. |
| **SCA** | *Software Composition Analysis* : analyse des **bibliothèques tierces** utilisées par l'application (via le fichier de verrouillage, le SBOM ou l'image OCI) pour détecter les vulnérabilités connues (CVE/GHSA) et les risques de chaîne logistique. |

---

## 2. Vocabulaire propre à la plateforme MCA

| Terme | Sens |
|---|---|
| **MCA** | Maintenance Continue Automatisée : plateforme locale 100 % Go de maintien en condition opérationnelle et de sécurité (MCO / MCS). |
| **MCO / MCS** | Maintien en Condition Opérationnelle / Maintien en Condition de Sécurité : mise à jour continue des dépendances, correction des régressions et déploiement sûr. |
| **Cluster `mca-cluster`** | Cluster Kubernetes léger **K3s** tournant dans des micro-VM Apple `container` via `kiac` (contexte `mca-cluster-context`, domaine `*.mca.local`). |
| **`mca-controller`** | Seul composant de confiance (binaire Go dans `mca-system`) : impose le pipeline central (signature Ed25519), juge les portes, lance les workers IA, fusionne en fast-forward et promeut le digest immuable. |
| **Pipeline central (`mca-ci-step`)** | Pipeline Woodpecker généré et imposé par `mca-controller` ; tout `.woodpecker*` présent dans une PR est ignoré. |
| **Contrat de projet** | Déclaration YAML (`config/projects.yaml` → ConfigMap `mca-projects`) définissant commandes, chemins modifiables/interdits, politique, SonarQube et bloc `ui` optionnel. |
| **Digest immuable (`sha256:`)** | Empreinte cryptographique exacte d'une image OCI : l'image déployée en production est rigoureusement identique à celle validée en préproduction. |
| **Préproduction éphémère** | Environnement Kubernetes (`preview-*`) créé par Argo CD pour chaque PR afin de vérifier le démarrage réel de l'image candidate, puis nettoyé après validation. |
| **GitOps (`infra-gitops`, `apps-gitops`)** | Dépôts Git source de vérité appliqués par Argo CD : `infra-gitops` pour les services de plateforme (`mca/services`), `apps-gitops` pour les déploiements applicatifs (écrit uniquement par `mca-controller`). |
| **Porte OSV progressive** | Règle appliquée aux PR de sécurité Renovate : la PR passe si elle retire ≥ 1 faille et n'en ajoute aucune nouvelle. |
| **Porte qualité `MCA`** | Porte SonarQube (0 bug, 0 vulnérabilité), configurée par `mca-sonar-gate`. |
| **Worker IA (`mca-worker-repair`, `mca-worker-ui`)** | Job Kubernetes éphémère dans `mca-workers`, sans jeton Kubernetes, isolé par NetworkPolicies + `mca-netpol-gate`, qui propose un patch ou un rapport d'interface via oMLX local. |
| **oMLX** | Serveur LLM local exécuté sur le Mac Apple Silicon (`192.168.64.1:8000` vu des VM). |
| **Escalade (`mca-escalated`)** | Renvoi d'une PR à un humain lorsque l'IA atteint le plafond de 3 tentatives ou qu'une règle bloquante ne peut être résolue automatiquement. |
| **Mode dégradé (`mca-degraded`)** | Promotion autorisée d'une PR de sécurité malgré un défaut Sonar/UI toléré par la politique du projet, afin de ne pas laisser une faille en production. |
| **Projet arrêté (`halted`)** | État posé par le contrôleur après un retour arrière automatique de production ; levé par `mca-platform day0 --resume-project`. |
| **Pause / Production / Arrêtée** | États de la plateforme (`mca-platform platform status|pause|production|stop|start`). L'installation se termine toujours `EN PAUSE`. |
| **Console (`mca-console`)** | Interface terminal interactive Go regroupant état, diagnostic, commandes du catalogue `commands.toml` et lecture du manuel `all-commands.md`. |
