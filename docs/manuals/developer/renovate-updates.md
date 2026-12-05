# Mises à jour automatiques de Renovate : ce que vous verrez

> **Navigation** : [Vue fonctionnelle](../../architecture/tech-choices/functional-overview.md) · [Ce que fait MCA](what-mca-does.md) · [Réparation IA](ai-repair.md) · [Escalade](escalation.md) · [Glossaire](../glossary.md)

Ce que le développeur voit sur Forgejo quand **Renovate** propose des mises à jour de dépendances ou de sécurité.

### Où se situe Renovate dans la chaîne MCA ?

```mermaid
flowchart LR
    REN["▶ Renovate ◀<br/>(ce guide : propose,<br/>ne fusionne jamais)"] --> CI["Portes OSV, Tests<br/>& Qualité"]
    CI -->|"Casse un test"| IA["Réparation IA<br/>(max 3 essais)"]
    IA --> CI
    CI -->|"Vert"| CTRL["Contrôleur<br/>(priorité sécurité)"]
    CTRL --> PROD["Fusion → Production"]
    style REN fill:#1d4ed8,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
```

> **En bref — Le rôle de Renovate dans MCA**
> **Renovate** surveille en continu les bibliothèques tierces de vos dépôts et ouvre automatiquement des Pull Requests pour les tenir à jour ou corriger une faille connue (**CVE / GHSA**). Il ne fusionne jamais rien lui-même : chaque PR passe par les mêmes contrôles qu'une PR humaine, avec deux règles clés : les **PR de sécurité sont toujours prioritaires** et, si une mise à jour casse un test, **l'IA locale tente de réparer** avant de vous solliciter.

---

## 1. Les trois types de PR ouvertes par Renovate

- **Faille connue sur une dépendance directe** : Renovate ouvre, au passage suivant (toutes les 15 min), une PR dédiée, étiquetée `renovate` et `security`. Elle suit la chaîne complète en mode « sécurité d'abord » ([`ai-repair.md`](ai-repair.md)).
- **Maintenance de nuit** : chaque nuit (avant 6 h), une PR « *Lock file maintenance* » rafraîchit le fichier de verrouillage (*lockfile*, ex. `package-lock.json`) et donc les dépendances indirectes (transitives) ; elle passe par la même chaîne, sans priorité particulière.
- **Faille connue sur une bibliothèque indirecte (`MCA-231`)** : la plateforme n'attend pas la nuit. Quand le scan périodique de `main` trouve une faille indirecte corrigeable en rafraîchissant `package-lock.json`, le contrôleur demande aussitôt un passage de Renovate en journée :
  - une PR « *Lock file maintenance* » apparaît avec l'étiquette `security` et passe en **priorité** devant les autres PR ;
  - si la faille n'est pas atteignable par un simple rafraîchissement (une bibliothèque parente n'accepte pas la version corrigée), aucune PR n'est ouverte : la faille figure dans l'issue « **MCA — dette de sécurité** » sous « *À monter à la main* », avec la bibliothèque à faire évoluer.

---

## 2. « La sécurité d'abord » : priorité des PR de sécurité

- **Votre PR peut attendre une PR de sécurité** (règle 1) : tant qu'une PR de sécurité du projet n'est pas fusionnée, **toutes** les autres PR (humaines ou Renovate) sont testées normalement, mais ni réparées par l'IA ni fusionnées. Votre PR reçoit une fois le commentaire « **`MCA : en attente du correctif de sécurité #N.`** » et son pipeline reste vert. Dès la fusion de la PR `#N`, votre PR est automatiquement remise à jour sur `main`, retestée, puis fusionnée si tout est vert (en général quelques minutes, jusqu'à ~45 min si l'IA répare la PR de sécurité ; l'attente se prolonge si la PR de sécurité est escaladée).
- **Votre PR humaine corrige une faille ? Posez l'étiquette `security`** (`MCA-232`) :
  - dans Forgejo, panneau de droite → *Étiquettes* → `security` : votre PR passe aussitôt devant les autres (l'étiquette est relue à chaque décision, sans besoin de relancer le pipeline) ;
  - même si vous l'ignorez (ex. une montée d'`express` qui corrige aussi `qs`), la porte OSV du pipeline le détecte en premier et **pose l'étiquette `security` automatiquement** ;
  - votre PR reste jugée strictement (aucune faille ajoutée autorisée : une PR qui ajoute une faille est refusée et escaladée dès la porte OSV, avant l'installation et sans réparation IA). La plateforme ne retire jamais l'étiquette `security`.

---

## 3. Réparation IA, conflits avec `main` et PR parallèles

- **Si la montée de version casse vos tests** : l'IA répare sur la branche de Renovate (commit « `fix(mca): correction automatique (tentative N/3)` », auteur *MCA Publisher*), limitée aux chemins autorisés par le contrat. Ces commits du contrôleur sont les seuls changements hors `package.json`/`package-lock.json` admis sur une PR Renovate. Après 3 échecs, la PR est escaladée ([`escalation.md`](escalation.md)).
- **Aucune fusion par Renovate** : seul le contrôleur fusionne après validation complète. La branche Renovate est supprimée à la fusion (pour éviter que Renovate ne rouvre une PR vide « `- autoclosed` ») ; les branches des développeurs ne sont jamais supprimées.
- **Conflit avec `main`** (une autre PR vient d'être fusionnée) :
  - **PR Renovate** : elle n'est pas escaladée immédiatement. Le contrôleur la marque en attente (« en conflit avec `main` », sans `mca-escalated`) et retire `stop-updating` pour que Renovate recrée la branche au passage suivant. Si la branche portait déjà un commit de l'IA, Renovate peut la marquer « *Edited/Blocked* » : au bout de 30 min (2 passages) sans recréation, la PR passe en escalade ordinaire ([`escalation.md`](escalation.md), cas 2 bis).
  - **PR humaine** : escaladée immédiatement ; mettez-la à jour avec `git rebase main`.
- **Plusieurs PR en parallèle** : quand une PR fusionne, les autres deviennent « en retard sur `main` » et la référence de sécurité change. Un échec sur une branche en retard n'est donc pas jugé tel quel : le contrôleur met d'abord la branche à jour, et le pipeline suivant tranche.

---

## 4. Rythme, couverture de tests et états de la plateforme

- **Rythme** : Renovate ouvre au plus **2 PR par heure** (au-delà, il les liste dans son issue *Dependency Dashboard*, rubrique *Rate-Limited*).
- **Couverture des tests** : mesurée après vos tests et affichée à titre **informatif** (par fichier et par ligne dans SonarQube ; elle ne bloque jamais une PR). Pour un projet Node, rien à configurer ; sinon, l'administrateur déclare la commande `build.coverage` produisant un rapport de couverture au format **LCOV** dans `.mca/lcov.info`.
- **Si Renovate ne fonctionne plus** : l'issue « MCA — dette de sécurité » affiche sous 30 min un bloc « *Renovate (mises à jour automatiques)* » indiquant la cause (ex. code 137 = manque de mémoire) et se referme automatiquement au retour à la normale.
- **Plateforme « arrêtée »** (`mca-platform platform stop`) : Forgejo, la CI et les préproductions sont injoignables jusqu'au redémarrage (`start`) ; rien n'est perdu. La plateforme repart ensuite en Pause.
- **Plateforme « en pause »** (juste après l'installation ou sur décision administrateur) : rien n'est construit, fusionné ni déployé, et Renovate est suspendu. Vous pouvez continuer à pousser du code et ouvrir des PR : leur pipeline reste en attente (« en attente d'approbation » dans Woodpecker) avec le commentaire « **`MCA : plateforme en pause depuis …`** » et repart tout seul dès le passage en Production (`mca-platform platform status` affiche l'état courant).
