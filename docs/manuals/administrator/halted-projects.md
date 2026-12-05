# Reprendre un projet arrêté après un rollback

> **Navigation** : [Vue fonctionnelle](../../architecture/tech-choices/functional-overview.md) · [Vérification](verification.md) · [Règles de gestion](business-rules.md) · [Glossaire](../glossary.md)

Comment reprendre un projet dont les promotions automatiques ont été arrêtées (`halted`) après un retour arrière (*rollback*) en production.

### Où intervient l'état « arrêté (`halted`) » ?

```mermaid
flowchart LR
    PROMO["Promotion en<br/>production"] -->|"Démarrage KO"| RB["Retour arrière auto<br/>(ancien digest)"]
    RB --> HALT["▶ Projet arrêté (halted) ◀<br/>(ce guide)"]
    HALT -->|"Diagnostic + correction<br/>puis --resume-project"| REPRO["Re-promotion auto<br/>de la PR fusionnée"]
    style HALT fill:#1d4ed8,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
```

> **En bref — Pourquoi MCA arrête-t-il les promotions après un retour arrière ?**
> Quand une nouvelle image validée en préproduction échoue finalement au démarrage en **production**, MCA rétablit aussitôt l'image précédente (identifiée par son empreinte cryptographique, ou *digest*) puis **gèle les promotions automatiques du projet** (`halted`). Cela évite de boucler à l'infini sur un déploiement cassé : le contrôleur attend votre diagnostic et votre feu vert explicite avant de repartir.

---

## 1. Distinguer « projet arrêté » et « promotion en attente »

- **Projet arrêté (`halted`)** : la nouvelle image a échoué aux contrôles de démarrage en production. MCA arrête les promotions automatiques du projet puis rétablit le digest précédent par un commit GitOps (message « promotions automatiques arrêtées pour ce projet » dans les PR). Si ce commit ne peut pas être écrit, le projet reste arrêté et MCA retente automatiquement le retour arrière jusqu'à ce qu'il parte. Il ne reprend jamais seul les promotions : c'est à vous de décider après diagnostic.
- **Promotion en attente (pas d'arrêt)** : une mise en production qui n'a pas pu être écrite après la fusion est un autre cas. La production précédente reste en place, le projet n'est **pas** arrêté et MCA retente seul la promotion. Le message est « fusionné mais pas encore en production » ; il n'y a pas de projet à reprendre dans ce cas (voir [`verification.md`](verification.md)).

---

## 2. Procédure de reprise d'un projet arrêté

1. **Lire la raison de l'arrêt** :
   ```bash
   mca-platform day0 --verify          # affiche le nom du projet arrêté et la raison enregistrée
   ```
   *(Pour consulter l'état brut du contrôleur : `mca-platform projects status`, ou `kubectl --context mca-cluster-context -n mca-system exec deploy/mca-controller -c controller -- cat /var/mca-state/state.json`.)*
2. **Corriger la cause** (code applicatif, configuration Kustomize, ressources du cluster).
3. **Reprendre le projet**, avec une raison obligatoire (elle est journalisée dans `admin_log`) :
   ```bash
   mca-platform day0 --resume-project demo-app "cause corrigée : <explication>"
   ```

---

## 3. Ce que fait la reprise

- Si la PR dont la mise en production venait d'échouer était **déjà fusionnée dans `main`**, la commande **la redéploie aussitôt** (même image, mêmes contrôles de démarrage) et attend le résultat :
  - **Succès** : ligne « `re-promotion de la PR #N réussie : la correction est en production` » dans le résumé.
  - **Échec** : `EXIT≠0`, nouveau retour arrière automatique et projet de nouveau arrêté.
- Tant que cette correction n'est pas en production, l'issue « **MCA — dette de sécurité** » affiche le bloc **« Correctif fusionné mais NON déployé »** et `--verify` affiche un avertissement (les chiffres de la dette décrivent alors `main`, pas la production).
- Les autres PR déjà bloquées pendant l'arrêt doivent être revalidées (relancez leur pipeline ou poussez un commit).
