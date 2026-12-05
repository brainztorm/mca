# Ajouter, retirer, rajouter un projet

> **Navigation** : [Vue fonctionnelle](../../architecture/tech-choices/functional-overview.md) · [Architecture](../../architecture/overview.md) · [Démarrage rapide](../../quickstart/mca-quick-start.md) · [Glossaire](../glossary.md)

Comment déclarer un projet applicatif dans la plateforme MCA, le retirer proprement ou le rajouter sous le même nom.

> **En bref — Qu'est-ce qu'enrôler un projet ?**
> Pour qu'MCA maintienne une application, trois éléments doivent exister : son **contrat de projet** dans la gouvernance (`infra-gitops` → ConfigMap Kubernetes `mca-projects`), son dépôt de code dans **Forgejo**, et sa **base Kustomize** (les manifestes Kubernetes de déploiement) dans `apps-gitops`. La commande `--add-project` relie ensuite ces trois éléments, verrouille la branche `main` et exécute une validation initiale avant d'activer Renovate.

---

## 1. Enrôler un projet : le chemin complet

```mermaid
flowchart LR
    CFG["1. Déclaration par PR dans<br/>infra-gitops (projects.yaml)"] --> KUST["2. Création base Kustomize<br/>apps-gitops/bases/"]
    KUST --> CMD["3. Commande :<br/>mca-platform day0 --add-project"]
    CMD --> VALID["4. Contrôle du contrat<br/>& protection de main"]
    VALID --> INIT_RUN["5. Validation initiale<br/>(Pipeline Woodpecker)"]
    INIT_RUN -->|Succès| ACTIVE["6. Activation de la<br/>surveillance Renovate"]
    INIT_RUN -->|Échec| REFUSE["Projet refusé :<br/>Renovate non activé"]
```

1. Déclarez le projet par une PR sur `mca/services/files/projects.yaml` du dépôt d'infrastructure GitOps (`infra-gitops`, chart `mca/services`), puis laissez Argo CD synchroniser la ConfigMap `mca-projects`.
2. Créez le dépôt Forgejo du projet **avec son code** et ajoutez la base Kustomize correspondante dans `apps-gitops/bases/<projet>/` et `apps-gitops/production/<projet>/`.
3. Exécutez l'enrôlement automatique :
   ```bash
   mca-platform day0 --add-project mon-service
   ```

**Ce que fait `--add-project`** :
- lit le contrat en service sans jamais réécrire la ConfigMap depuis `config/projects.yaml` (sauf en recette locale avec `MCA_CONTRAT_LOCAL=1`) ;
- **ne dépose pas le code** d'un projet autre que `demo-app` ;
- crée les étiquettes `renovate` et `security` sur le dépôt Forgejo (Renovate ne les crée pas lui-même sur Forgejo) ;
- pose les protections de la branche `main`, active le dépôt dans Woodpecker et lance la validation de référence.

---

## 2. Retirer un projet (`--remove-project`)

```bash
mca-platform day0 --remove-project mon-service
```

- **Confirmations et garde-fous** : la commande affiche ce qui sera retiré et **demande de taper le nom du projet** (sans terminal : `CONFIRM_REMOVE_PROJECT=NOM`). Elle est refusée pour `demo-app` (projet de la plateforme : sa remise à neuf passe par `mca-platform reset platform acceptance`) et pour un nom absent de `config/projects.yaml`.
- **Ordre de nettoyage** :
  1. enregistrement Woodpecker (pipelines compris) ;
  2. dépôt Forgejo ;
  3. dossiers `bases/<projet>` et `production/<projet>` d'`apps-gitops` ;
  4. projets SonarQube `<projet>` et `<projet>-prN` ;
  5. mémoire du contrôleur (tâches, dettes, scans et copies de code) ;
  6. déclaration dans `config/projects.yaml` (une copie de l'original est conservée dans un dossier jetable dont le chemin est affiché).
- **Vérification finale** : la commande recharge le contrôleur et vérifie qu'il ne reste aucune trace du projet (`GO`, ou `NO-GO` en code 1 avec les traces). Un projet retiré ne se récupère pas.
- **Gouvernance** : le contrat publié dans le dépôt d'infra (`infra-gitops`) n'est pas modifié automatiquement ; retirez aussi le projet par une PR sur ce dépôt, sinon `--governance-status` signale l'écart (dérogation locale).

---

## 3. Projets de recette (`demo-break`, `demo-mcs-ui`, `demo-vuln`)

Les projets de recette prêts à l'emploi (sources locales dans `.local/projects/`, ou chemin défini par `RECETTE_DIR`) se gèrent en une seule commande :

- **Ajouter** : `mca-platform projects project add NOM` réalise toute la chaîne (dépôt Forgejo + code, base GitOps, insertion du contrat dans `config/projects.yaml` entre marqueurs `# --- recette:NOM ---`, `--add-project` et première mise en production).
- **Retirer** : `mca-platform projects project remove NOM` retire tout (dépôt, GitOps, Woodpecker, SonarQube, contrat, projets validés), recharge le contrôleur et finit par la vérification « il ne reste rien » (`GO` ou `NO-GO`). Il explique ce qui sera effacé et **demande de taper le nom du projet** (sans terminal : `CONFIRM_RECETTE=1`, sinon refus en code 1 avant tout appel au cluster).

Mode d'emploi et scénarios détaillés : [`docs/quickstart/mca-quick-start.md`](../../quickstart/mca-quick-start.md).

---

## 4. Rajouter un projet sous le même nom

Réutiliser le nom d'un ancien projet (cas courant lors des essais) est géré automatiquement :
- un enregistrement Woodpecker resté **inactif** est supprimé puis le dépôt réactivé ;
- un enregistrement **actif** dont le dépôt Forgejo a été recréé est rattaché au nouveau dépôt par `--add-project`, sans perte de l'historique des pipelines ;
- les anciennes tâches du contrôleur dont le numéro de PR est réutilisé sont purgées (une PR plus récente remplace son ancienne tâche) ;
- les marques « pipeline déjà traité » incluent l'identifiant du dépôt Forgejo ;
- l'issue « MCA — dette de sécurité » n'est mise à jour que si l'issue mémorisée porte bien ce titre.
