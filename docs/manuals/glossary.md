# Glossaire MCA

Ce document définit le vocabulaire fonctionnel et technique utilisé dans les manuels et l'architecture MCA.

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
