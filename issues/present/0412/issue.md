---
title: README orienté utilisateur, en français et en anglais, et auteur Brainztorm partout
labels: [documentation, in progress]
---
## Contexte

Le README actuel s'adresse aux contributeurs de MCA (tableau des composants, contenu de `.local/`, garde-fous `mca-check`, numéros de tickets) ; il ne dit ni ce qu'un utilisateur potentiel gagne à confier ses applications à la plateforme, ni pourquoi la stack technique lui est utile.

L'utilisateur demande un README vu du côté de l'utilisateur potentiel : démarrage rapide, bénéfices (maintien en condition opérationnelle et de sécurité de ses logiciels sans s'en occuper une fois livrés), intérêt de la stack (Apple `container`, kiac et K3s, Go…), périmètre exact, schémas, en français et en anglais.

L'auteur du projet est Brainztorm : son ancien nom civil ne doit plus apparaître nulle part, ni dans les fichiers ni dans l'historique git ni dans la configuration git. Recherche et conception : `research.md` et `design.md` de cette issue.

## Attendu

- [x] Conception validée par l'utilisateur (`design.md`)
- [x] Plan d'exécution (`plan.md`, `supervision.md`) accepté
- [ ] README orienté utilisateur : bénéfices, périmètre exact et limites, intérêt de la stack, démarrage rapide, au moins trois schémas Mermaid
- [ ] Version anglaise et version française, reliées entre elles
- [ ] Le contenu technique retiré du README reste accessible dans `docs/` ; `docs/quickstart/mca-quick-start.md` aligné sur le nouveau démarrage rapide
- [ ] Identité git du dépôt réglée sur Brainztorm et historique réécrit : plus aucun commit ni configuration portant l'ancien nom, contrôle de recherche sans résultat
- [ ] Notifications GitHub du dépôt reçues par courriel : adresse de notification et abonnement vérifiés
- [ ] Contrôle anti-régression de l'ancien nom de l'auteur dans `check-project-rules`, avec test Go
- [ ] `mca-check --all` vert
