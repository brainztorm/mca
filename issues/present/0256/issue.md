---
title: "Finitions des commandes Go de plateforme : projets, états, restauration et Day-0"
labels: [bug]
---
## Contexte
Partie de : MCA-241.

Reprise des finitions fonctionnelles dans les commandes Go de `mca-platform` (`projects`, `platform`, `restore`, `day0`) afin d'éviter la perte de code lors de la réinitialisation d'un projet de démo si la poussée échoue après suppression du dépôt, et de fiabiliser les états, la restauration Forgejo et la recréation de cluster.

Regroupement du 07/11/2026, décidé par l'utilisateur (« 2.1 oui », question 2 du bilan du projet) : cette issue reprend MCA-238, MCA-257, MCA-258, MCA-259, MCA-260 et MCA-263, fermées comme doublons d'elle ; une case chacune à la fin d'« Attendu », le détail reste dans leur fil. Les cases qui précèdent sont celles de cette issue.

## Attendu
- [ ] Corrigé en Go dans `code/internal/platform/`, avec un test Go qui reproduit chaque constat quand c'est possible
- [ ] `mca-check --all` vert
- [x] Diagnostic `images-decalees` (`platform diagnose`) : résoudre le dépôt suivi depuis le paramètre Helm `services.repoURL` (avec repli sur `spec.source.repoURL`) sur `mca-root`, avec test unitaire Go
- [x] Contrôle `setup --check` étape 6/13 : afficher explicitement l'absence de `.local/state/omlx-preflight-ok` lorsque les contrôles directs d'oMLX sont tous compatibles, avec test unitaire Go
- [x] Nettoyage complet des mentions résiduelles de l'ancien nom du projet dans `code/` et contrôle anti-régression dans `check-project-rules`
- [ ] MCA-238 : l'aide de `mca-platform platform` n'affiche plus de note interne
- [ ] MCA-257 : après un arrêt brutal, `mca-platform platform start` le signale clairement
- [ ] MCA-258 : le déclenchement Renovate respecte une panne simulée et la Pause plateforme
- [ ] MCA-259 : `mca-platform restore` ne laisse pas Forgejo arrêté si `mca-restore` échoue
- [ ] MCA-260 : le message d'échec de `mca-platform restore` renvoie à un fichier qui existe
- [ ] MCA-263 : recréer `mca-cluster` efface l'état `.local/state/mca-state.json` de l'ancien cluster
