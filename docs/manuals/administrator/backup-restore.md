# Sauvegarder et restaurer Forgejo

Comment sauvegarder Forgejo en service et le restaurer par remplacement complet, avec retour arrière automatique.

*(Cluster arrêté : `mca-platform dump` et `mca-platform restore` le démarrent d'abord, en l'annonçant ; règle générale de la décision MCA-203 : toute commande qui agit démarre un cluster arrêté, aucune lecture ne le fait — `docs/manuals/commands/all-commands.md` §11.)*
Forgejo est la mémoire de la plateforme : le code des projets, les PR et leurs commentaires, les issues (dont la dette de sécurité), les comptes,
le registre d'images et de preuves, **et le dépôt de déploiement** (`apps-gitops`) qui dit à Argo CD quelle version tourne en production.
La restauration **remplace complètement** Forgejo par l'état de la sauvegarde (décision MCA-161 = A) : tout ce qui a été fait après la sauvegarde disparaît.

**Sauvegarder** (Forgejo reste en service ; quelques secondes ; ≈ 400 Mo pour la démonstration, surtout le registre d'images) :
```bash
mca-platform dump                          # écrit .local/backups/forgejo-dump.zip dans le dossier du projet (celui que vérifie le Day-0)
mca-platform dump /chemin/autre.zip        # ou ailleurs
```
*Attendu* : `✅ Sauvegarde terminée : … (taille, N dépôts)`. L'archive est vérifiée (lisible, export de la base présent) avant de remplacer
la précédente : une sauvegarde ratée n'efface jamais la bonne. Elle contient des secrets de Forgejo : elle est ignorée par git, ne la partagez pas.
Le Day-0 en exige une de moins de 24 h avant toute recréation du cluster (`RECREATE_CLUSTER=1`).
Sans nom de fichier, `mca-platform dump` **remplace `.local/backups/forgejo-dump.zip`**, cette sauvegarde de référence : c'est pourquoi la console la classe 🟠 et demande « Lancer ? » (Oui / Non aux flèches et Entrée, `o` / `n` ; Non est surligné d'abord) avant de la lancer.

**Restaurer** :
```bash
mca-platform restore                       # restaure .local/backups/forgejo-dump.zip du dossier du projet ; ou mca-platform restore /chemin/autre.zip
```
Ce qui se passe, dans l'ordre :
1. **Aperçu, avant toute action** : date de la sauvegarde, dépôts qui seront supprimés (créés depuis) ou recréés (supprimés depuis), et
   **applications dont la production va changer de version** (`⚠ demo-app : en production aujourd'hui sha256:… → après restauration sha256:…`).
   Argo CD suit le dépôt de déploiement restauré : ces productions reviendront à la version de la sauvegarde, y compris une version dont une
   faille avait été corrigée depuis ; Renovate rouvrira la PR de sécurité au passage suivant.
2. **Confirmation** : tapez `RESTAURER` (sans terminal : option `--oui`, à réserver aux scripts et à la recette).
3. **Sauvegarde de sécurité** de l'état actuel : `.local/backups/forgejo-dump-avant-restauration-AAAAMMJJ-HHMMSS.zip` dans le dossier du projet.
4. **Forgejo est arrêté** ; un pod d'aide reconstruit la base depuis la sauvegarde, la contrôle (intégrité, nombre de lignes de chaque table)
   et remplace les fichiers ; une sauvegarde refusée ne touche à rien et Forgejo est relancé.
5. **Forgejo redémarre et est vérifié** (santé, dépôts identiques à la sauvegarde). **S'il ne redémarre pas sain, les données d'avant sont
   remises automatiquement** et le script le dit (`restauration ANNULÉE`).

*Attendu* : `✅ Restauration terminée`, avec la durée d'indisponibilité de Forgejo (**≈ 1 min** mesurée sur la démonstration ; elle croît avec
la taille du registre). Pendant ce temps, les développeurs ne peuvent ni pousser ni ouvrir de PR, et la chaîne attend ; la production continue de tourner.

**Ensuite** : `mca-platform day0 --verify` (attendu : `EXIT=0`). Pour **revenir à l'état d'avant** la restauration :
`mca-platform restore .local/backups/forgejo-dump-avant-restauration-AAAAMMJJ-HHMMSS.zip`. Supprimez les sauvegardes de sécurité dont vous n'avez plus besoin (≈ 400 Mo chacune).

**Ce que la sauvegarde ne contient pas** : la mémoire du contrôleur (elle n'est pas remise en arrière ; une nouvelle PR qui reprend le numéro
d'une PR disparue avec la restauration remplace l'ancienne tâche, comme pour un projet rajouté ; le reste n'est pas prouvé), Woodpecker
(historique des pipelines), SonarQube (analyses), Argo CD (il relit le dépôt de déploiement). **Limite** : prévue pour restaurer une sauvegarde de
**la même installation**. Sur une plateforme réinstallée, les comptes techniques et jetons créés par le nouveau Day-0 seraient remplacés par ceux
de la sauvegarde : relancez alors le Day-0 (sans recréation) puis `--verify` ; ce cas n'est **pas prouvé**.
