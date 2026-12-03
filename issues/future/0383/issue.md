---
title: Corriger le refus de désinstallation quand l'API est indisponible et le reçu absent
labels: [bug]
---
## Contexte
Depuis `mca-console` ou en ligne de commande, la désinstallation de `mca-cluster` via `mca-platform teardown` s'arrête avec le code 2 après la saisie du bon nom de cluster lorsque l'API Kubernetes ne répond pas (moteur `container` arrêté, cluster arrêté ou contexte Kubernetes résiduel). Le contrôle de propriété Go (`code/internal/platform/ops/owner.go`) est appelé avant le démarrage du moteur `container` et sans consulter d'inventaire vérifiable (`kiac get clusters` ou `container list -a -q`), bloque aussi les clusters arrêtés ou déjà disparus malgré un reçu local concordant, affiche un message fixe invitant à relancer depuis le dossier courant, ne supprime pas le reçu local après une désinstallation réussie et ne protège pas les ressources partagées du Mac lorsqu'une autre plateforme coexiste sur la machine.

## Attendu
- [ ] Distinguer un cluster encore présent mais arrêté ou inaccessible d'un contexte Kubernetes résiduel ou d'un cluster disparu, en démarrant au besoin le moteur `container` après confirmation et en s'appuyant sur un inventaire vérifiable (`kiac` ou `container`)
- [ ] Indiquer une marche à suivre exacte et adaptée à chaque état constaté (inventaire indisponible, cluster présent sans reçu, autre dossier propriétaire, reçu incohérent), sans inviter à relancer depuis le dossier courant quand aucun autre dossier n'est concerné
- [ ] Permettre de terminer la désinstallation lorsque la cible est vérifiée (contexte résiduel ou cluster absent, ou cluster arrêté avec reçu local concordant sans conflit avec un autre dossier), en conservant le refus code 2 avant toute suppression si l'inventaire est indisponible ou la propriété incertaine
- [ ] Préserver les ressources partagées du Mac (`/etc/hosts`, fichier de clé oMLX hors du dossier courant, images du moteur `container`) lors du nettoyage d'une cible déjà absente quand une autre plateforme existe sur le même Mac
- [ ] Supprimer le reçu local `.local/state/platform-installation.json` après une désinstallation réussie, et ne déclencher aucun nettoyage avant le contrôle de propriété
- [ ] Couvrir tous les cas par tests Go automatisés dans `code/internal/platform/ops/` et mettre à jour la documentation (`teardown.md`, `all-commands.md`)
