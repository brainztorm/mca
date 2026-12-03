# Quick Start du développeur : de la modification de code à la production

Les étapes, pas à pas, qui mènent une modification de code jusqu'à la production avec MCA.

> **Public** : vous travaillez sur une application hébergée (ex. `demo-app`). Vous n'avez **jamais** besoin de toucher au cluster Kubernetes, aux scripts d'installation ni au code de MCA. Tout se passe dans Forgejo (Git) et, en lecture, dans Woodpecker (CI).

> Les règles de gestion qui gouvernent la chaîne sont dans `docs/manuals/administrator/business-rules.md` ; ce qui est fait, décidé ou à décider dans `issues/` ; le fonctionnement du contrôleur, qui décide de tout ce que voit une PR, dans `docs/architecture/controller.md`. Pour **vérifier vous-même** ce que la plateforme promet (PR bénigne, test cassé réparé par l'IA, dépendance vulnérable bloquée…), les scénarios côté développeur sont dans `docs/quickstart/mca-quick-start.md` §4.

**Pré-requis** : l'administrateur vous a donné accès (compte Forgejo) et les adresses `forgejo.mca.local`, `woodpecker.mca.local` répondent depuis votre poste (sinon, voir `access-and-tools.md`).
```bash
git clone http://forgejo.mca.local/ci-admin/demo-app.git && cd demo-app   # 1. Récupérer le projet
git checkout -b ma-modification                                        # 2. Travailler sur une branche (jamais sur main)
# ... modifiez le code ...
git commit -am "feat: ma modification" && git push origin ma-modification   # 3. Publier la branche
```
4. Sur `http://forgejo.mca.local`, ouvrez une **Pull Request** vers `main`.
5. Suivez le pipeline sur `http://woodpecker.mca.local` (≈ 2 à 3 minutes pour une petite modification). *Plateforme fraîchement installée* : si votre PR est escaladée « vulnérabilité non autorisée » alors que vous n'avez touché à aucune dépendance, c'est que `main` est encore vulnérable (dépendances d'origine) et que les PR de sécurité de Renovate ne sont pas encore passées : attendez leur fusion, puis reprenez votre PR selon `escalation.md`. Un nouveau commit poussé est revérifié automatiquement ; sans nouveau commit, retirez l'étiquette `mca-escalated` puis relancez le pipeline. MCA lance vos **tests unitaires**, scanne les dépendances (OSV) et le code (SonarQube), construit l'image, démarre une **préproduction** et vérifie qu'elle répond, puis **fusionne et met en production automatiquement** si tout est vert. Si le contrat de votre projet a un bloc `ui`, la préproduction passe aussi les tests d'interface Playwright et, quand des parcours sont déclarés, l'inspection par l'IA ; le contrat livré de `demo-app` n'en a pas. En cas d'échec de code, l'IA tente un correctif sur votre branche (jusqu'à 3 essais).
6. **Ce que vous devez voir** sur la PR : un commentaire « **MCA : candidat validé** » avec un tableau (intégrité, dépendances, code Sonar, tests unitaires, démarrage de l'application), puis la PR passe à « fusionnée ». Le dépôt `apps-gitops` reçoit le commit « promote(demo-app) … » et le pod de production change d'image.
7. Si la PR porte l'étiquette `mca-escalated` : une décision humaine est nécessaire (`escalation.md`). Si elle porte `mca-degraded`, elle est partie en production avec des réserves listées dans le commentaire et dans l'issue « MCA — dette de sécurité ».

**Supprimer** : il n'y a rien à désinstaller côté développeur. Pour retirer votre copie locale : `cd .. && rm -rf demo-app`. La désinstallation de la plateforme elle-même est une opération d'administrateur (`mca-platform teardown`, voir `docs/manuals/administrator/`).
