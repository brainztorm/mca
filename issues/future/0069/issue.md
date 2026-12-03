---
title: "Place disque du Mac : magasin d'images, instantanés de Time Machine, production longue"
labels: [enhancement]
---
## Contexte
Reprise de R3.

- **Situation actuelle** : `mca-platform offline-images` garde toutes les images dans le magasin d'Apple `container` pour sa logique incrémentale : il compare l'étiquette de sources de chaque image locale du magasin à celle de l'archive et réimporte les archives dans le magasin si elles en ont disparu. `mca-platform day0` recharge aussi les archives dans le magasin avant de les injecter dans les nœuds de `mca-cluster`. Or chaque image du magasin est dépaquetée en un système de fichiers ext4 (`snapshots/`, au moins 1,1 Go par image, même pour `alpine` qui pèse 3 Mo) : environ 45 Go pour moins de 6 Go d'archives réellement utiles. Seule l'image `rancher/k3s` sert à exécuter des conteneurs sur le Mac.
- **Pourquoi c'est un problème** : le disque du Mac se remplit vite ; deux exécutions se sont déjà arrêtées sur `tar: Write error` le 13/10 (MCA-64). Purger le magasin (`container image prune -a`) ne sert à rien aujourd'hui : le prochain `mca-platform offline-images` ou `mca-platform day0` réimporte tout.
- **Piste** : faire des archives `.local/offline-images/*.tar` (+ `SHA256SUMS`, `versions.lock`) la seule source de vérité :
  1. `mca-platform offline-images` : décider « à reconstruire / à re-télécharger » d'après l'étiquette de sources enregistrée dans `versions.lock` (ou dans l'archive), plus d'après le magasin ; après un `container build` + `container image save`, supprimer l'image du magasin (`container image delete`) ;
  2. `mca-platform day0` : injecter les archives dans les nœuds directement depuis `.local/offline-images/` si la méthode d'injection le permet, sinon charger → injecter → supprimer image par image ;
  3. garder dans le magasin uniquement `rancher/k3s` (utilisée par `kiac`) ;
  4. tests Go dans `code/internal/platform/day0/` pour la nouvelle décision « archive à jour ou non » ; mesurer `container system df` avant/après.
- **Gain attendu** : environ 45 Go durables. **Risque** : c'est le cœur du chargement d'images ; à faire sur une branche, avec un `mca-platform day0` complet de validation. **À décider par l'utilisateur ; non planifié.**

Regroupement du 07/11/2026, décidé par l'utilisateur (« 2.1 oui », question 2 du bilan du projet) : cette issue reprend MCA-146 et MCA-226, fermées comme doublons d'elle ; une case chacune à la fin d'« Attendu », le détail reste dans leur fil. Les cases qui précèdent sont celles de cette issue.

## Attendu
- [ ] Décidé avec l'utilisateur
- [ ] Réalisé en Go et testé (`mca-check --all` vert)
- [ ] MCA-146 : instantanés locaux de Time Machine
- [ ] MCA-226 : place disque d'une production qui tourne longtemps
