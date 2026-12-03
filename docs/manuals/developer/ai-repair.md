# Réparation automatique par IA

Comment l'agent d'IA répare une PR dont le pipeline échoue, et selon quels modes.

Lorsqu'un échec survient dans le pipeline candidat, le contrôleur MCA analyse les journaux et classe l'incident (`mca_core.classify_failure`) :
- **Classe `infra`** : incident réseau sortant, saturation temporaire, timeout registre, SonarQube injoignable. Le contrôleur relance automatiquement le pipeline sans consommer de tentative de réparation ni modifier le code.
- **Classe `security` ou `policy`** : dépendance vulnérable ou tentative de toucher à un fichier protégé. Aucune réparation automatique n'est tentée : la PR est immédiatement escaladée à un humain pour décision.
- **Classe `code`** : échec de compilation, test unitaire ou, pour un projet doté d'un bloc `ui`, test Playwright brisé.
- **Classe `ui-ai`** (projet doté d'un bloc `ui`) : l'inspection de l'interface par l'IA a constaté un défaut, réparé comme un échec de code ; une inspection non concluante n'est pas réparée (règle R4 du manuel administrateur).
- **Classe `quality`** : la porte Sonar a trouvé des bugs ou des vulnérabilités dans le code. L'agent reçoit la liste (règle, fichier, ligne, message) et corrige le code, sans modifier les tests.

## Mode « sécurité d'abord » (PR de mise à jour de dépendances de Renovate qui corrige au moins une faille)
Le mode s'applique à une PR Renovate **seulement si elle retire au moins une faille connue** (preuve : la porte OSV). Une montée de version qui ne corrige aucune faille (par exemple une version majeure sans lien avec une CVE) reste soumise au mode strict. Pour ces PR de mise à jour de sécurité, l'objectif est de **patcher le plus vite possible** : la PR est réparée par l'IA (3 essais maximum) puis, si des problèmes subsistent, elle est quand même mise en production **en mode dégradé**, avec un signalement. Ce qui est toléré, et ce qui ne l'est jamais :

| Échec après les réparations de l'IA | PR de mise à jour de sécurité | PR de développeur |
|---|---|---|
| Problèmes Sonar (bugs, vulnérabilités) | déployée en mode dégradé, problèmes listés | escaladée |
| SonarQube injoignable | déployée en mode dégradé (« non analysé ») | escaladée |
| Tests Playwright ou inspection par l'agent UI (sans objet tant que le projet n'a pas de bloc `ui`) | déployée en mode dégradé (« interface non vérifiée ») | escaladée |
| **Tests unitaires** | **escaladée** | escaladée |
| Intégrité (fichier protégé, test neutralisé, dépendance rétrogradée, secret) | **escaladée** | escaladée |
| Application qui ne démarre pas en production | **retour arrière automatique** et arrêt des promotions du projet ; une fois la cause réglée, l'administrateur reprend le projet et la correction fusionnée est **redéployée automatiquement** (en attendant, l'issue « dette de sécurité » signale « Correctif fusionné mais NON déployé ») | idem |

Un déploiement en mode dégradé reçoit l'étiquette `mca-degraded`, un commentaire qui détaille chaque contrôle, et ses restes sont ajoutés à l'issue « **MCA — dette de sécurité** » du dépôt (failles de dépendances connues en production, problèmes Sonar non corrigés, PR de sécurité en attente de décision). Les PR de sécurité escaladées sont rappelées toutes les 6 heures tant qu'elles restent ouvertes.

## Déroulement de la réparation automatique (`code`) :
1. Le contrôleur démarre un Job Kubernetes `repair-demo-app-...` dans le namespace `mca-workers`, et **le dit sur la PR** : commentaire « MCA : réparation par l'IA locale lancée (tentative N/3) » avec l'étape en échec, un extrait du journal et ce qui va se passer.
2. Le contrôleur a préparé pour le Job une **copie du code de la PR au commit en échec** (archive `.tgz` dans son volume d'état, `bundles/`) : le Job, qui n'a aucun accès à Forgejo, la télécharge auprès du contrôleur (`/api/worker/snapshot`) avec l'énoncé de l'échec (`/api/worker/task`) ; l'archive est supprimée dès que le Job a rendu son rapport (ou si le Job est perdu), et les restes éventuels après `ARTIFACT_RETENTION_DAYS` jours. Puis le worker exécute le conteneur `mca-repair-node` (ou `mca-ui-runner`, qui embarque un navigateur, pour un projet doté d'un bloc `ui`) propulsé par le SDK OpenHands.
3. Il interroge le LLM local configuré dans `config/mca.env` (`OMLX_CODE_MODEL`, par exemple `Qwen3.5-9B-MLX-4bit`).
4. L'agent utilise le journal CI et le diff de la PR pour diagnostiquer la panne. Les chemins autorisés viennent du contrat du projet. Si une réparation d'interface exige de changer un fichier hors de ce périmètre, par exemple un verrou de dépendances, l'agent doit annuler ses propres essais, conserver le contenu initial de la PR et expliquer pourquoi il termine sans correctif. Avant l'installation et l'IA, le worker mémorise le commit initial du dépôt local. Pour un projet déclarant `ui.fixed`, le worker rejoue aussi `mca-ui-test` localement par défaut. Le réglage `ui.fixed.local_replay: ui-steps` réserve ce rejeu aux réparations d'une étape d'interface. Après réussite des contrôles requis, il calcule le diff complet contre ce départ, même si l'IA a commité ses modifications, puis le transmet au contrôleur via `/api/worker/patch`. Les nouveaux fichiers ignorés restent exclus. Une préparation ou collecte Git impossible produit un rapport `infra`, sans patch partiel ; une différence vide produit `no_patch` avec le motif « Aucune différence de fichier par rapport au code de départ ».
5. Le contrôleur passe le diff au crible : il vérifie qu'aucun test n'a été désactivé, qu'aucune dépendance n'a été rétrogradée ou ajoutée, et applique le commit directement sur la branche de la PR avec la signature de l'agent.
6. Le commit « fix(mca): correction automatique (tentative N/3) » explique lui-même ce qu'il fait : **pourquoi** (l'étape en échec et l'extrait d'erreur), **quoi** (le modèle utilisé, la liste des fichiers modifiés, la garantie que ni les tests ni les dépendances n'ont été touchés), puis les lignes `MCA-Task`, `MCA-Failed-Step`, `MCA-Base-SHA`. Un second commentaire « MCA : correction de l'IA publiée » sur la PR reprend le commit et les fichiers.
7. La PR est automatiquement retestée.
