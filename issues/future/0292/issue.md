---
title: "Documentation : écarts restants entre les documents et le code Go"
labels: [documentation]
---
## Contexte
Partie de : MCA-241.

Recense les écarts résiduels entre les manuels (`docs/manuals/commands/all-commands.md`, aide de `mca-console`, manuels administrateur) et le comportement effectif des commandes Go (`mca-platform`, `mca-console`, `mca-controller`) après la migration Go mono-plateforme de MCA-409.

Regroupement du 07/11/2026, décidé par l'utilisateur (« 2.1 oui », question 2 du bilan du projet) : cette issue reprend MCA-227, MCA-280, MCA-281, MCA-294, MCA-295, MCA-296, MCA-297, MCA-299 et MCA-304, fermées comme doublons d'elle ; une case chacune à la fin d'« Attendu », le détail reste dans leur fil. Les cases qui précèdent sont celles de cette issue.

## Attendu
- [ ] Documents corrigés et alignés sur le code Go de MCA
- [ ] `mca-check --all` vert si le changement touche du code ou un document lu par le code (`all-commands.md`, `controller.md`)
- [ ] MCA-227 : aucun lien cassé dans l'aide lue par `mca-console`
- [ ] MCA-280 : le manuel de `mca-console` ne cite que des commandes Go acceptées par `commands.toml`
- [ ] MCA-281 : les manuels reflètent exactement la Pause plateforme (sans mention de l'ancienne retenue retirée)
- [ ] MCA-294 : aucune variable retirée de `config/mca.env` n'est encore documentée
- [ ] MCA-295 : les variables actives du code Go sont toutes documentées
- [ ] MCA-296 : la détection et la reprise d'un webhook manquant sont documentées correctement
- [ ] MCA-297 : la purge de l'historique dans `mca-controller` est documentée conformément au code
- [ ] MCA-299 : les vrais codes de sortie de `mca-platform dump` et `mca-platform restore` sont documentés
- [ ] MCA-304 : une seule durée cohérente est annoncée pour `mca-platform reset`
