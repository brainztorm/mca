---
title: Miroir des issues MCA dans ForgejoStudio, numérotation fiable et vue unique de l'état
labels: [enhancement]
---
## Contexte
MCA-308 a mis en place les issues en fichiers texte, compatibles avec les API gratuites de GitHub, GitLab et Forgejo, et a renvoyé l'outil de synchronisation avec les forges à un projet à part, ultérieur (`PROJECT_RULES.md` §1, point 6). L'utilisateur juge nécessaire de le faire maintenant, en preuve de concept sur ce projet ; l'outil deviendra ensuite un projet à part entière.

Premier but : un miroir des issues MCA-n dans ForgejoStudio (le Forgejo du Mac Studio, dépôt `fire/mca`), pour les consulter et les chercher de façon ergonomique. La vérité reste dans le dépôt, en texte, avec le système actuel ; la gestion reste en texte, par les agents ; la numérotation reste en texte.

Deux défauts du système actuel sont à régler avec lui. La numérotation : un numéro attribué « dans l'ordre » sur des branches séparées peut servir deux fois, et c'est arrivé (MCA-330). L'état : une issue créée ou passée `in progress` sur sa branche n'apparaît sur `main` qu'après la fusion, et il n'existe aucune vue unique de toutes les issues, toutes branches confondues.

La recherche faite à ce jour est dans `research.md`.

## Attendu
- [ ] Recherche, conception et plan rendus à l'utilisateur, chacun à son tour (`research.md`, `design.md`, `plan.md`)
- [ ] Un numéro d'issue ne peut plus servir deux fois, même quand deux issues naissent en même temps sur deux branches
- [ ] Une commande Go donne l'état de toutes les issues, toutes branches confondues
- [ ] Les issues MCA-n sont visibles et cherchables dans ForgejoStudio, à jour de toutes les branches, sans que rien n'y soit saisi à la main
- [ ] Le miroir a son contrôle automatique (essai à blanc et vérification de l'écart entre le dépôt et ForgejoStudio)
