---
title: Rendre configurables les plages réseau de la NetworkPolicy mca-agent-k8s-egress
labels: [enhancement, duplicate]
---
## Contexte
Reprise de R2.
Doublon de : MCA-334.

- **Situation actuelle** : la politique (dans `apply_network_policies`, `mca-init-day0-kiac_mca.sh`) autorise l'agent Woodpecker à joindre l'API Kubernetes via deux valeurs écrites en dur : `10.43.0.1/32` (adresse du service `kubernetes` dans le cluster) et `192.168.64.0/24` (réseau des VM kiac, port 6443).
- **Pourquoi c'est un problème** : ces valeurs ne sont vraies que pour ce cluster. Sur un cluster recréé avec d'autres plages (autre CIDR de services, autre réseau de VM), l'agent ne pourra plus créer ses pods et les pipelines échoueront, sans message évident.
- **Piste** : calculer les valeurs à l'exécution (`kubectl get svc kubernetes -n default -o jsonpath='{.spec.clusterIP}'` et l'adresse des nœuds / du plan de contrôle) ou les mettre dans `config/mca.env`, puis les injecter dans le manifeste. Ajouter un test dans `--verify` qui prouve que l'agent atteint bien l'API.

## Attendu
- [ ] Décidé avec l'utilisateur
- [ ] Réalisé et testé
