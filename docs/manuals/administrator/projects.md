# Ajouter, retirer, rajouter un projet

Comment déclarer un projet dans la plateforme, le retirer ou le rajouter sous le même nom.

- **Ajouter** : déclarez le projet dans `mca/services/files/projects.yaml` du dépôt d'infra GitOps du master via une PR (chart `mca/services` dans `infra-gitops`) et laissez Argo CD mettre à jour la ConfigMap `mca-projects`, puis créez son dépôt Forgejo **avec son code** et sa base GitOps (`apps-gitops/bases/<projet>` et `production/<projet>`), puis exécutez `mca-platform day0 --add-project NOM` (schéma du chemin complet plus bas). La commande lit le contrat en service sans jamais réécrire la ConfigMap depuis `config/projects.yaml` (sauf en recette avec `MCA_CONTRAT_LOCAL=1`), **ne dépose pas le code** d'un projet autre que `demo-app`, crée les étiquettes `renovate` et `security` du dépôt (Renovate ne les crée pas sur Forgejo), pose les protections de `main`, active le dépôt dans Woodpecker puis lance la validation de référence.
- **Retirer** : `mca-platform day0 --remove-project NOM`, le pendant de `--add-project`. Elle montre ce qui sera retiré et **demande de taper le nom du projet** (sans terminal : `CONFIRM_REMOVE_PROJECT=NOM`) ; elle est refusée pour `demo-app` (projet de la plateforme : sa remise à neuf passe par `mca-platform reset platform acceptance`) et pour un nom absent de `config/projects.yaml`. Elle retire, dans cet ordre : l'enregistrement Woodpecker (pipelines compris), le dépôt Forgejo, les dossiers `bases/<projet>` et `production/<projet>` d'`apps-gitops`, les projets SonarQube `<projet>` et `<projet>-prN`, la mémoire du contrôleur (tâches, dettes, scans) avec les copies de son code, puis la déclaration de `config/projects.yaml` (une copie de l'original est gardée dans un dossier jetable, son chemin est affiché) ; elle recharge le contrôleur et finit par la vérification « il ne reste rien du projet » : `GO`, ou `NO-GO` en code 1 avec les traces. Un projet retiré ne se récupère pas. Le contrat que publie la gouvernance (dépôt d'infra) n'est pas modifié : retirez aussi le projet par une PR de ce dépôt, sinon `--governance-status` signale l'écart (dérogation locale).
- **Projets de recette** (`demo-break`, `demo-mcs-ui`, `demo-vuln`, sources dans `code/mca/acceptance/`) : `mca-platform projects project add NOM` fait tout ce qui précède en une commande (dépôt avec son code, base GitOps, contrat inséré dans `config/projects.yaml` entre marqueurs `# --- recette:NOM ---`, `--add-project`, première mise en production) et `mca-platform projects project remove NOM` retire tout (dépôt, GitOps, Woodpecker, SonarQube, contrat, projets validés) puis recharge le contrôleur et finit par la même vérification « il ne reste rien » (`GO` ou `NO-GO`) ; il explique ce qui sera effacé et **demande de taper le nom du projet** (sans terminal : `CONFIRM_RECETTE=1`, sinon refus en code 1 avant tout appel au cluster). Mode d'emploi et scénarios : `docs/quickstart/mca-quick-start.md`.
- **Rajouter sous le même nom** (cas d'un projet de test) : c'est géré. Un enregistrement Woodpecker resté **inactif** est supprimé puis le dépôt réactivé ; un enregistrement **actif** dont le dépôt Forgejo a été recréé est rattaché au nouveau dépôt par `--add-project`, sans suppression, historique des pipelines conservé ; les anciennes tâches du contrôleur dont le numéro de PR est réutilisé sont retirées (une PR plus récente que sa tâche) ; les marques « pipeline déjà traité » incluent l'identifiant du dépôt ; l'issue « MCA — dette de sécurité » n'est mise à jour que si l'issue mémorisée porte bien ce titre.

## Enrôler un projet : le chemin complet

Pour déclarer un nouveau microservice sous la gouvernance de MCA :

```mermaid
flowchart LR
    CFG["1. Déclaration par PR dans<br/>infra-gitops (projects.yaml)"] --> KUST["2. Création base Kustomize<br/>apps-gitops/bases/"]
    KUST --> CMD["3. Commande :<br/>mca-platform day0 --add-project"]
    CMD --> VALID["4. Contrôle du contrat<br/>& protection de main"]
    VALID --> INIT_RUN["5. Validation initiale<br/>(Pipeline Woodpecker)"]
    INIT_RUN -->|Succès| ACTIVE["6. Activation de la<br/>surveillance Renovate"]
    INIT_RUN -->|Échec| REFUSE["Projet refusé :<br/>Renovate non activé"]
```

1. Déclarez le projet par une PR sur `mca/services/files/projects.yaml` du dépôt d'infra GitOps du master, puis laissez Argo CD synchroniser la ConfigMap `mca-projects`.
2. Ajoutez la base Kustomize correspondante dans `code/gitops/apps-gitops/bases/mon-service/`.
3. Exécutez l'enrôlement automatique :
   ```bash
   mca-platform day0 --add-project mon-service
   ```
