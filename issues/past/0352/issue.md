---
title: La fin de --verify ne dit pas clairement si la plateforme marche
labels: [enhancement]
---
## Contexte
Demande de l'utilisateur, citée dans le fil, après une vérification lancée depuis le dossier d'installation : la fin de `bin/mca-init-day0-kiac_mca.sh --verify` n'est pas ergonomique, elle doit dire clairement si tout marche ou pas. C'est une affaire de message, pas de logique de vérification.

Constat (`research.md`) : le résumé final liste ce qui a été testé et, s'il y en a, les points en attente et les échecs, puis des lignes d'information ; il ne donne aucun verdict. Avec les mots de passe par défaut, le cas d'une preuve de concept (`AGENTS.md`, règle n° 4), la dernière chose affichée est l'avertissement « ⚠ Mots de passe administrateur PAR DÉFAUT en service », même quand tout est vert. Seul le code de sortie (0 ou 1) dit le résultat. Une plateforme en Pause, son état habituel, a toujours au moins un point « en attente » : c'est une information, jamais un échec.

La console lit la rubrique « ÉCHECS / NON CONCLUANT » dans les 20 dernières lignes d'une commande pour dire quel contrôle a échoué : le verdict ajouté à la fin ne doit pas la faire sortir de cette fenêtre.

Correction proposée dans `design.md` : un verdict encadré, dernière chose affichée par `--verify` ; rien d'autre ne change. Réalisation en un lot : `plan.md`.

## Attendu
- [x] À la fin de `bin/mca-init-day0-kiac_mca.sh --verify`, un verdict encadré est la dernière chose affichée : « TOUT FONCTIONNE » avec le nombre de contrôles réussis et, s'il y en a, le nombre de points à connaître ; ou « LA PLATEFORME NE FONCTIONNE PAS ENTIÈREMENT » avec le nombre de contrôles en échec sur le total ; le code de sortie ne change pas
- [x] Les autres modes du Day-0 n'affichent pas de verdict : rien d'autre ne change
- [x] Avec 5 contrôles en échec et les mots de passe par défaut, la rubrique « ÉCHECS / NON CONCLUANT » et ses 5 points restent dans les 20 dernières lignes, celles que lit la console
- [x] Tests ajoutés, vus en échec sans la correction
- [x] `docs/manuals/commands/all-commands.md` (§2.3, `--verify`) dit comment lire la fin
- [x] Essai réel : `--verify` lancé sur le cluster de test ; le verdict affiché correspond au code de sortie et aux rubriques (noté dans le fil)
- [x] `bin/check_all.sh` vert
