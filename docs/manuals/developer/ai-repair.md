# Réparation automatique par IA

> **Navigation** : [Vue fonctionnelle](../../architecture/tech-choices/functional-overview.md) · [Ce que fait MCA](what-mca-does.md) · [Escalade](escalation.md) · [Isolation workers](../../architecture/workers.md) · [Glossaire](../glossary.md)

Comment l'agent d'IA répare une PR dont le pipeline échoue, quels échecs sont réparés (ou non), et comment le contrôleur encadre chaque correction.

### Où intervient la réparation par IA dans la chaîne ?

```mermaid
flowchart LR
    PR["Pull Request"] --> CI["Pipeline CI<br/>Sécurité · Tests · Qualité"]
    CI -->|"Échec code / qualité / UI"| AI["▶ Réparation IA ◀<br/>(ce guide, max 3 essais)"]
    AI -->|"Diff relu par le contrôleur"| CI
    AI -->|"Plafond atteint"| ESC["Escalade humaine<br/>(mca-escalated)"]
    CI -->|"Vert"| PROD["Préprod → Prod"]
    style AI fill:#1d4ed8,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
```

> **En bref — L'IA répare, le contrôleur décide**
> Lorsqu'un test ou un contrôle de qualité casse sur une PR, MCA confie une copie du code à un **worker IA isolé** (sans accès Git ni Kubernetes, connecté au modèle local **oMLX**). Le worker renvoie un simple diff ; le contrôleur vérifie de façon déterministe qu'aucun test n'a été désactivé et qu'aucune dépendance n'a été manipulée, publie le commit, puis **rejoue tout le pipeline**.

---

## 1. Classement automatique de l'échec (`core.ClassifyFailure`)

Lorsqu'un échec survient dans le pipeline candidat, le contrôleur MCA analyse les journaux (`code/internal/core/classify.go`, fonction `core.ClassifyFailure`) et classe l'incident :

- **Classe `infra`** : incident réseau sortant, saturation temporaire, timeout registre, SonarQube injoignable. Le contrôleur relance automatiquement le pipeline sans consommer de tentative de réparation ni modifier le code.
- **Classe `security` ou `policy`** : dépendance vulnérable ou tentative de toucher à un fichier protégé. Aucune réparation automatique n'est tentée : la PR est immédiatement escaladée à un humain pour décision.
- **Classe `code`** : échec de compilation, test unitaire ou, pour un projet doté d'un bloc `ui`, test navigateur Playwright brisé.
- **Classe `ui-ai`** (projet doté d'un bloc `ui`) : l'inspection visuelle de l'interface par l'IA a constaté un défaut, réparé comme un échec de code ; une inspection non concluante n'est pas réparée (règle R4 du manuel administrateur).
- **Classe `quality`** : la porte qualité (SonarQube) a trouvé des bugs ou des vulnérabilités dans le code. L'agent reçoit la liste (règle, fichier, ligne, message) et corrige le code, sans modifier les tests.

---

## 2. Mode « sécurité d'abord » (PR de sécurité Renovate)

Le mode s'applique à une PR Renovate **seulement si elle retire au moins une faille connue** (preuve : la porte OSV). Une montée de version qui ne corrige aucune faille (par exemple une version majeure sans lien avec une CVE) reste soumise au mode strict.

Pour ces PR de mise à jour de sécurité, l'objectif est de **corriger la production le plus vite possible** : la PR est réparée par l'IA (3 essais maximum) puis, si des défauts non vitaux subsistent, elle est quand même mise en production **en mode dégradé**, avec un signalement explicite. Ce qui est toléré, et ce qui ne l'est jamais :

| Échec après les réparations de l'IA | PR de mise à jour de sécurité | PR de développeur |
|---|---|---|
| Problèmes Sonar (bugs, vulnérabilités) | déployée en mode dégradé, problèmes listés | escaladée |
| SonarQube injoignable | déployée en mode dégradé (« non analysé ») | escaladée |
| Tests Playwright ou inspection par l'agent UI (sans objet tant que le projet n'a pas de bloc `ui`) | déployée en mode dégradé (« interface non vérifiée ») | escaladée |
| **Tests unitaires** | **escaladée** | escaladée |
| Intégrité (fichier protégé, test neutralisé, dépendance rétrogradée, secret) | **escaladée** | escaladée |
| Application qui ne démarre pas en production | **retour arrière automatique** et arrêt des promotions du projet ; une fois la cause réglée, l'administrateur reprend le projet et la correction fusionnée est **redéployée automatiquement** (en attendant, l'issue « dette de sécurité » signale « Correctif fusionné mais NON déployé ») | idem |

Un déploiement en mode dégradé reçoit l'étiquette `mca-degraded`, un commentaire qui détaille chaque contrôle, et ses restes sont ajoutés à l'issue « **MCA — dette de sécurité** » du dépôt (failles de dépendances connues en production, problèmes Sonar non corrigés, PR de sécurité en attente de décision). Les PR de sécurité escaladées sont rappelées toutes les 6 heures tant qu'elles restent ouvertes.

---

## 3. Déroulement étape par étape d'une réparation (`code`)

1. **Lancement du Job isolé** : le contrôleur démarre un Job Kubernetes `repair-<projet>-...` dans le namespace `mca-workers`, et **le signale sur la PR** (commentaire « `MCA : réparation par l'IA locale lancée (tentative N/3)` » avec l'étape en échec, un extrait du journal et ce qui va se passer).
2. **Transfert d'une archive du code** : le contrôleur prépare une copie compressée du code de la PR au commit en échec (archive `.tgz` dans `bundles/`). Le Job, qui n'a aucun accès à Forgejo, télécharge cette archive (`/api/worker/snapshot`) et l'énoncé (`/api/worker/task`), puis exécute `mca-repair-node` (ou `mca-ui-runner` pour un projet avec bloc `ui`) propulsé par le SDK OpenHands. L'archive est supprimée dès le rapport du Job (ou purgée après `ARTIFACT_RETENTION_DAYS` jours).
3. **Inférence locale** : le worker interroge le modèle configuré dans `config/mca.env` (`OMLX_CODE_MODEL`, par exemple `Qwen3.5-9B-MLX-4bit`).
4. **Diagnostic, rejeu local et extraction du diff** :
   - L'agent utilise le journal CI et le diff de la PR pour diagnostiquer la panne dans les seuls chemins autorisés par le contrat du projet.
   - Si une réparation exige de toucher un fichier hors périmètre (ex. un fichier de verrouillage de dépendances), l'agent annule ses essais, conserve l'état initial et termine sans correctif.
   - Avant l'installation et l'IA, le worker mémorise le commit initial local ; pour un projet déclarant `ui.fixed`, il rejoue aussi `mca-ui-test` localement par défaut (sauf `ui.fixed.local_replay: ui-steps`, qui réserve ce rejeu aux pannes d'interface).
   - Après réussite des contrôles locaux, il calcule le diff complet contre le commit initial (même si l'IA a créé des commits locaux) et l'envoie au contrôleur via `/api/worker/patch`. Les nouveaux fichiers ignorés sont exclus ; une erreur Git produit un rapport `infra` sans patch partiel, et un diff vide produit `no_patch`.
5. **Relecture déterministe par le contrôleur** : le contrôleur passe le diff au crible (aucun test désactivé, aucune dépendance rétrogradée ou ajoutée, chemins autorisés, aucun secret), puis applique le commit sur la branche de la PR.
6. **Traçabilité** : le commit « `fix(mca): correction automatique (tentative N/3)` » détaille **pourquoi** (étape en échec et extrait d'erreur), **quoi** (modèle utilisé, fichiers modifiés, garantie d'intégrité) et les marqueurs `MCA-Task`, `MCA-Failed-Step`, `MCA-Base-SHA`. Un commentaire « `MCA : correction de l'IA publiée` » résume l'opération sur la PR.
7. **Revalidation complète** : la PR repart automatiquement du début du pipeline.
