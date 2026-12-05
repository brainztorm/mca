# Que faire en cas d'escalade (`mca-escalated`) ?

> **Navigation** : [Vue fonctionnelle](../../architecture/tech-choices/functional-overview.md) · [Ce que fait MCA](what-mca-does.md) · [Réparation IA](ai-repair.md) · [Exceptions OSV](../administrator/vulnerability-exceptions.md) · [Glossaire](../glossary.md)

Les causes d'une escalade vers un humain et l'action exacte à mener pour débloquer chaque cas.

### Où intervient l'escalade dans la chaîne MCA ?

```mermaid
flowchart LR
    PR["Pull Request"] --> CI["Portes CI<br/>Politique · OSV · Tests · Qualité"]
    CI -->|"Échec code/qualité"| IA["Réparation IA<br/>(max 3 essais)"]
    CI -->|"Bloquant (sécurité/politique)"| ESC["▶ Escalade humaine ◀<br/>mca-escalated (ce guide)"]
    IA -->|"3 essais épuisés"| ESC
    ESC -->|"Correction poussée"| CI
    style ESC fill:#1d4ed8,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
```

> **En bref — Que signifient `mca-escalated` et `stop-updating` ?**
> Lorsque MCA ne peut plus résoudre une PR tout seul (faille de sécurité bloquante, règle d'intégrité violée, conflit non résolu ou 3 essais IA infructueux), il pose l'étiquette **`mca-escalated`** et dépose un commentaire explicatif précisant la cause. L'étiquette **`stop-updating`** (posée dès qu'une réparation IA a démarré) indique en plus à Renovate de ne pas écraser la branche pendant votre intervention.

---

## 1. Identifier la cause et agir

### Politique d'intégrité : « diff interdit ou candidat non admissible »
Le commentaire liste les chemins refusés par le contrat du projet (ex. `.woodpecker.yml : chemin de pipeline/politique protégé`).
- **Action** : retirez ces modifications de la PR et poussez un nouveau commit.

### Cas 1 : Vulnérabilité de sécurité détectée (`security-gate`)
Le commentaire liste chaque faille bloquante (identifiant **`GHSA-…` / `CVE-…`**, `paquet@version`).
- **Action** : analysez la faille. Si une version corrigée existe, montez-la dans `package.json` sur la branche. Si le risque doit être accepté temporairement, demandez à l'administrateur de déclarer une exception (`allowed_vulnerabilities` dans `infra-gitops`, voir [`vulnerability-exceptions.md`](../administrator/vulnerability-exceptions.md)) : un développeur ne peut pas s'accorder d'exception lui-même.

### Cas 1 bis : Problèmes de qualité sur une PR de développeur (`quality-gate`)
- **Action** : consultez le commentaire de la PR ou le tableau de bord (`http://sonarqube.mca.local`, projet `<projet>-pr<numéro>`), corrigez les bugs et vulnérabilités signalés, puis poussez. Le projet Sonar d'une PR escaladée est conservé tant que la PR reste ouverte.

### Cas 1 ter : PR de sécurité Renovate escaladée parce qu'elle « ajoute une faille »
Raison affichée : *« vulnérabilité non autorisée toujours présente ou nouvelle »*. Par exemple, une montée d'`express` vers 4.20.0 retire 5 failles mais en introduit une nouvelle (`qs@6.13.0`) ; la porte OSV progressive refuse toute nouvelle faille. La production reste sur l'ancienne version et la dette apparaît dans l'issue « MCA — dette de sécurité ». Comme la PR porte `security`, **les autres PR du projet l'attendent** jusqu'à résolution.
- **Action** : attendre une version corrigée plus récente de Renovate, choisir manuellement une version saine (`npm install express@x.y.z` sur une PR humaine), ou demander une exception (`allowed_vulnerabilities`) à l'administrateur si le risque est accepté.

### Cas 1 quater : PR fermée par la plateforme et jamais rouverte
Raison affichée : *« la PR a été fermée pour relancer son pipeline mais n'a pas pu être rouverte »*. Le contrôleur tente de relancer une PR restée sans pipeline en la fermant puis en la rouvrant, et Forgejo a refusé trois fois la réouverture.
- **Action** : cliquez sur **Rouvrir** en bas de la PR dans Forgejo. Son pipeline repart et le contrôleur retire lui-même `mca-escalated`.

### Cas 2 : Plafond de réparation IA atteint (`MAX_FIX_ATTEMPTS=3`)
L'agent n'a pas réussi à faire passer les tests après 3 essais.
- **Action** : reproduisez et corrigez le bug localement, puis poussez sur la branche de la PR :
  ```bash
  git clone http://forgejo.mca.local/ci-admin/demo-app.git && cd demo-app
  git checkout <branche-de-la-PR>
  npm ci && npm test            # reproduire puis corriger le bug jusqu'à ce que les tests passent
  git commit -am "fix: <description>" && git push origin <branche-de-la-PR>
  ```

### Cas 2 bis : PR Renovate escaladée pour « conflit avec `main` non résolu »
Raison affichée : *« Renovate n'a pas recréé la PR en 30 min »*. Une autre PR a fusionné entre-temps et Renovate n'a pas voulu recréer la branche parce qu'elle portait un commit de l'IA ([`renovate-updates.md`](renovate-updates.md)).
- **Action** : dans la description de la PR Renovate, cochez la case **« If you want to rebase/retry this PR, check this box »**. Renovate recrée la branche sur `main` à jour et la chaîne repart automatiquement. **Ne fermez pas la PR** : Renovate la considérerait comme refusée et ne proposerait plus cette version.

---

## 2. Débloquer la PR après correction

1. **Poussez votre correction** sur la branche de la PR : son pipeline repart seul et la PR est évaluée comme une PR neuve (si les tests cassent encore, l'IA dispose de nouveau de ses 3 tentatives).
2. **Retrait automatique** : l'étiquette `mca-escalated` est retirée automatiquement dès que la PR est validée.
3. **Sans nouveau commit** (panne technique externe réglée) : retirez manuellement l'étiquette `mca-escalated` dans le panneau de droite de la PR dans Forgejo, puis relancez le pipeline dans Woodpecker (bouton *Restart*).
4. **Rendre la main à Renovate** : retirez `stop-updating` si vous souhaitez que Renovate puisse de nouveau mettre à jour la branche.
