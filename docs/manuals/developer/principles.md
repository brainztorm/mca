# Règles à connaître

Les principes qui gouvernent la chaîne et que tout développeur doit connaître : GitOps comme source de vérité, sécurité et isolation des agents d'IA.

## GitOps : Git est l'unique source de vérité
Tous les déploiements (préproductions `preview-*` et production `demo-app-prod`) sont pilotés par **Argo CD** à partir du dépôt Git `ci-admin/apps-gitops`.
- **Pourquoi ne pas modifier en direct avec `kubectl edit` ou `kubectl apply` ?**  
  En approche GitOps, l'état désiré est dans Git. Toute modification manuelle directe dans le cluster introduit une dérive (*drift*), casse la traçabilité et sera automatiquement écrasée par Argo CD lors de sa prochaine réconciliation.
- **Comment modifier la production ?**  
  Toute modification doit provenir d'une Pull Request validée et fusionnée par le contrôleur MCA, ou d'un commit GitOps formel dans `apps-gitops`.

## Sécurité et isolation des agents d'IA
Les agents IA (OpenHands) exécutent du code et inspectent des interfaces. Des garde-fous stricts sont mis en place :
1. **NetworkPolicies étanches (`mca-workers`)** :  
   Les workers n'ont accès qu'à l'API du contrôleur MCA, au port d'inférence d'oMLX (`192.168.64.1:8000`) et, pour les Jobs de **réparation** seulement, à Internet en HTTP et HTTPS (ports 80 et 443, pour que `npm` et `pip` installent les dépendances pendant la réparation ; les adresses privées sont exclues). Tout accès au reste du cluster (API Kubernetes, Forgejo, bases de données) ou à la machine hôte leur est interdit. Cela limite les risques d'exfiltration de données ou d'attaque par rebond si du code tiers exécuté par l'IA était malveillant.
2. **Interdiction d'ajout arbitraire de dépendances** :  
   Un correctif généré par une IA ne doit jamais introduire de nouvelles dépendances dans `package.json` ou `package-lock.json`. Cette règle protège la chaîne logicielle contre le *typosquatting* et l'introduction de paquets vulnérables ou non audités.
3. **Contrôle des vulnérabilités de dépendances (OSV, étape `security-gate`)** :  
   - *PR de développeur* : la moindre faille connue non autorisée dans le `package-lock.json` bloque le pipeline.  
   - *PR de mise à jour de sécurité (Renovate)* : mode **progressif**. La PR passe si elle n'ajoute aucune faille et en retire au moins une ; les failles restantes sont **listées et suivies** (issue « MCA — dette de sécurité »), pour que le correctif d'une bibliothèque ne soit pas bloqué par une autre faille qui n'a pas encore de correctif.
4. **Analyse de la qualité et de la sécurité du code (SonarQube, étapes `sonar-scan` et `quality-gate`)** :  
   la porte « MCA » exige **0 bug et 0 vulnérabilité** dans le code. Les « points chauds de sécurité » sont listés dans le commentaire de la PR sans bloquer. Le scanner reçoit un jeton limité à cette seule étape et ignore tout fichier `sonar-project.properties` de votre dépôt.
