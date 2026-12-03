# Que faire en cas d'escalade (`mca-escalated`) ?

Les causes d'une escalade vers un humain et l'action à mener pour chacune.

Si une PR porte l'étiquette `mca-escalated`, l'intervention humaine est requise (l'étiquette `stop-updating`, posée quand une réparation par IA a démarré, demande en plus à Renovate de ne plus modifier la branche). Le contrôleur dépose un commentaire explicatif sur la PR. Les causes possibles :
Quand la raison est « diff interdit ou candidat non admissible », le commentaire liste les chemins refusés par la politique (ex. `.woodpecker.yml: chemin de pipeline/politique protégé`) : retirez-les de la PR.
- **Cas 1 : Vulnérabilité de sécurité détectée (`security-gate`)**  
  Le commentaire d'escalade de la PR liste chaque faille en cause (identifiant `GHSA-…`, paquet@version) et rappelle les deux issues ci-dessous.  
  *Action* : Le développeur ou responsable sécurité doit analyser la CVE. Si une version saine existe, il modifie `package.json` sur la branche. Si le risque doit être accepté, demandez à l'administrateur de déclarer une exception (rubrique `allowed_vulnerabilities` du contrat des projets dans `infra-gitops`, voir `docs/manuals/administrator/vulnerability-exceptions.md`) : ce n'est pas une action de développeur.
- **Cas 1 ter : PR de sécurité de Renovate escaladée parce qu'elle « ajoute une faille »** (raison : « vulnérabilité non autorisée toujours présente ou nouvelle »). Exemple observé : la montée d'`express` vers 4.20.0 retire 5 failles mais en introduit une nouvelle (`qs@6.13.0`) ; la porte progressive refuse toute faille ajoutée. Ce n'est pas un défaut : la production reste sur l'ancienne version, la dette est listée dans l'issue « MCA — dette de sécurité ». Comme elle retire aussi des failles de `main`, elle porte l'étiquette `security` et **les autres PR du projet l'attendent** (commentaire « en attente du correctif de sécurité #N ») jusqu'à ce qu'un humain la ferme ou la corrige : la sécurité d'abord, même escaladée. *Action* : attendre qu'une version plus récente soit proposée par Renovate, ou choisir une version corrigée à la main (branche, `npm install express@x.y.z`, PR humaine), ou demander à l'administrateur une exception (`allowed_vulnerabilities`) si le risque est accepté.
- **Cas 1 bis : Problèmes Sonar sur une PR de développeur (`quality-gate`)**  
  *Action* : ouvrez le tableau de bord (`http://sonarqube.mca.local`, projet `demo-app-pr<numéro>`) ou lisez le commentaire de la PR ; corrigez les bugs et vulnérabilités indiqués, puis poussez. Le projet Sonar d'une PR escaladée est conservé tant que la PR est ouverte.
- **Cas 1 quater : PR fermée par la plateforme et jamais rouverte** (raison : « la PR a été fermée pour relancer son pipeline mais n'a pas pu être rouverte »). Le contrôleur ferme puis rouvre une PR restée sans pipeline pour le relancer ; Forgejo a refusé trois fois la réouverture. *Action* : rouvrez la PR (bouton « Rouvrir » en bas de la PR dans Forgejo) : son pipeline repart et le contrôleur retire de lui-même l'étiquette `mca-escalated` (l'escalade n'était due qu'à l'incident technique) ; aucune autre action.
- **Cas 2 : Quota de réparation atteint (`MAX_FIX_ATTEMPTS=3`)**  
  L'agent n'a pas réussi à réparer le code après 3 essais.  
  *Action* : corrigez le bug vous-même, puis poussez sur la branche de la PR :
  ```bash
  git clone http://forgejo.mca.local/ci-admin/demo-app.git && cd demo-app
  git checkout <branche-de-la-PR>
  npm ci && npm test            # reproduire puis corriger le bug jusqu'à ce que les tests passent
  git commit -am "fix: <description>" && git push origin <branche-de-la-PR>
  ```
- **Cas 2 bis : PR de Renovate escaladée pour « conflit avec main non résolu »** (raison : « Renovate n'a pas recréé la PR en 30 min »). Une autre PR a été fusionnée pendant la validation de celle-ci, et Renovate n'a pas voulu recréer la branche parce qu'elle porte un commit de l'IA (voir `renovate-updates.md`). *Action* : dans la description de la PR de Renovate, cochez la case « If you want to rebase/retry this PR, check this box » (Renovate le propose lui-même dans son commentaire) : il recrée la branche sur `main` à jour, le commit de l'IA disparaît et la chaîne repart (l'IA répare de nouveau si besoin). Le nouveau commit est revérifié automatiquement ; l'étiquette `mca-escalated` reste visible pendant cette vérification puis est retirée à la validation. Ne **fermez pas** la PR : Renovate la considérerait comme refusée et ne la proposerait plus pour cette version.
- **Procédure pour débloquer la PR après correction** :
  1. Poussez votre correction sur la branche de la PR : son pipeline repart seul et la PR est jugée comme une PR neuve (si ses tests cassent encore, l'IA a de nouveau ses 3 tentatives).
  2. L'étiquette `mca-escalated` est retirée automatiquement quand la PR est validée.
  3. Sans nouveau commit (panne technique réglée, par exemple) : retirez l'étiquette `mca-escalated` dans le panneau de droite de la PR, dans Forgejo, puis relancez le pipeline dans Woodpecker (bouton *Restart*).
  4. Retirez `stop-updating` si vous voulez que Renovate puisse de nouveau modifier la branche.
