---
title: Alléger MCA et accélérer les cycles de développement et de test
labels: [in progress]
---
## Contexte

Pour faire évoluer la preuve de concept MCA, il faut pouvoir modifier un composant, rendre la modification effective, lancer ou rejouer les tests concernés et obtenir rapidement un verdict exploitable. L’étude couvre les composants de la plateforme, la chaîne CI, l’installation et la remise en état des environnements de test, ainsi que les outils de développement comme le cycle court.

SonarQube est le premier cas à examiner. Il analyse les PR lorsque le contrat du projet l’active, applique la porte qualité MCA qui peut déclencher une réparation automatique et affiche la couverture des tests sur la branche principale (MCA-156). L’étude doit établir quelles fonctions sont utiles à la démonstration et ce que coûterait leur maintien ou leur remplacement.

## Attendu

- [x] Décrire les parcours d’itération depuis une modification jusqu’au verdict, en couvrant la construction, le redéploiement, la préparation des données et le lancement ou la relance des tests.
- [x] Relever les temps d’attente, les tâches répétées, la consommation de ressources et les manipulations nécessaires sur des parcours représentatifs. Distinguer les mesures des estimations.
- [x] Identifier ce qui peut être supprimé, remplacé ou simplifié dans la plateforme et ses outils de développement. Pour chaque possibilité, préciser le gain attendu, l’effort, les effets sur les tests et la facilité de retour arrière.
- [x] Comparer le maintien de SonarQube à des solutions plus légères selon les contrôles réellement utiles sur les PR, la restitution des résultats et les effets sur la réparation automatique.
- [x] Discuter et consigner les simplifications à privilégier, les capacités nécessaires à la démonstration de la boucle MCO/MCS et les critères qui permettront de vérifier les gains.
- [ ] Qualifier hors ligne sur `linux/arm64` et `linux/amd64` les analyseurs retenus (`Biome`, `Bearer` avec repli `Opengrep v2`, `Trivy`, `Kubeconform`) sur le corpus de référence avant toute bascule.
- [ ] Accélérer les cycles de développement et de test : parallélisation de `internal/platform/ops` et de `mca-build` multi-arch, cycle court multi-rôles, optimisation de `offline-images`, `day0 --verify` et de la remise à zéro avec `fstrim` (décision 4.2), ajout de `--watch` sur `projects test-pr`, dédoublonnage de `mca-worker-ui` (décision 3.4) et retrait des composants inutilisés (agent Woodpecker redondant, PVC `maven-cache`, `argocd-dex-server`, `argocd-notifications-controller`).
- [ ] Remplacer SonarQube en CI standard (décisions 1.1, 2.1, 10.1, 11.1) : porte qualité exécutée avant `install`/tests avec blocage des contournements, escalade sur failles de code graves en mode `security-first`, rejeu local exact dans `mca-worker-repair`, couverture LCOV native en Go avec mesure initiale unique puis réutilisation de la PR fusionnée, puis retrait complet de SonarQube après preuve de bascule et retour arrière.
- [ ] Intégrer en CI standard les contrôles rapides complémentaires (décision 12.1) : `trivy config` (`Dockerfile` et manifestes), génération d'un SBOM CycloneDX informatif archivé en preuve et validation des schémas Kubernetes par `Kubeconform`, avec digests `sha256:` épinglés.
- [ ] Rédiger un document de référence dédié à la sécurité dans `docs/architecture/security.md` (ce qui est couvert, ce qui ne l'est pas dont le renvoi vers MCA-413, fonctionnement concret dans MCA et choix d'architecture retenus), mettre à jour les manuels et contrats associés, et valider par `mca-check --all` et mesures avant/après.
- [ ] Étudier et arbitrer ultérieurement le passage de 2 VM à 1 seule VM K3s mono-nœud (`kiac --workers 0`) face au maintien d'une architecture Kubernetes standard à 2 nœuds (piste `C6` dans `design.md`).
