---
title: Les tests de la plateforme se passent d'oMLX quand il n'est pas disponible
labels: [enhancement]
---
## Contexte
Demande de l'utilisateur, 09/11/2026, citée mot pour mot dans le fil : faire en sorte que la plateforme puisse faire ses tests en se passant d'oMLX quand il n'est pas disponible, et que le compte rendu dise « les tests passent sauf oMLX ».

Constat du 09/11/2026 : `--verify` joué depuis le dossier `mca` a fini en échec (`EXIT=1`) avec le verdict d'MCA-352 « LA PLATEFORME NE FONCTIONNE PAS ENTIÈREMENT — 1 contrôle en échec sur 19 », alors que les 18 autres contrôles passaient. Le seul échec était le préflight oMLX : « accès refusé (HTTP 401) : clé oMLX refusée ou absente », parce que la clé du serveur d'IA avait changé. Le verdict ne distingue pas une plateforme en panne d'une plateforme dont seul le serveur d'IA, extérieur à elle, est indisponible.

Ce qui existe : la variable `SKIP_LLM_PREFLIGHT=1` saute le préflight oMLX et le compte « non concluant » ; il faut la poser à la main et elle ne saute que ce contrôle. Rien ne détecte l'indisponibilité d'oMLX (serveur arrêté, injoignable, clé refusée) pour en tirer un résultat à part.

Ce que veut l'utilisateur : quand oMLX n'est pas disponible, tout ce qui n'en dépend pas est quand même testé et jugé ; ce qui en dépend (préflight, réparation par l'IA, recettes qui l'exigent) est dit non joué et non en échec ; le compte rendu dit « les tests passent sauf oMLX ». Le périmètre exact des « tests » (`--verify`, recette de l'agent, contrôle complet) est à fixer dans `design.md`.

Questions à trancher avec l'utilisateur dans `design.md` : le code de sortie dans ce cas ; la ligne du verdict d'MCA-352 ; la façon de détecter l'indisponibilité (arrêté, injoignable, clé refusée) ; ce que valent les recettes qui exigent l'IA ; le comportement du Day-0 quand oMLX manque. Lien avec MCA-370 : une plateforme par clone partage un seul serveur d'IA, souvent indisponible pour l'un des clones.

Ordre de travail : recherche, conception, planification, puis exécution, chacune rendue à l'utilisateur avant la suivante (règle n° 3 d'`AGENTS.md`). Rien n'est décidé, rien n'est implémenté.

## Attendu
- [x] Recherche : tous les endroits où la plateforme dépend d'oMLX (préflight, réparation, recette, Day-0), avec ce qui se passe aujourd'hui quand il manque, dans `research.md`
- [x] Conception : options et effets au format d'arbitrage (code de sortie, verdict, détection), dans `design.md`
- [x] Option choisie par l'utilisateur, réponse citée mot pour mot dans le fil
- [x] Plan (`plan.md` et `supervision.md`) approuvé par l'utilisateur
- [x] Avec oMLX indisponible, la plateforme joue tous les tests qui n'en dépendent pas ; ceux qui en dépendent sont dits non joués, jamais en échec
- [x] Le compte rendu dit « les tests passent sauf oMLX » quand c'est le seul manque ; un autre échec reste dit comme un échec
- [x] Tests ajoutés, vus en échec sans le correctif ; essai réel avec oMLX arrêté puis rétabli, noté au fil
- [x] Manuels à jour (`docs/manuals/commands/all-commands.md`, `docs/manuals/administrator/verification.md`)
- [x] `bin/check_all.sh` vert à la validation, juste avant la fusion (`AGENTS.md` §3)
