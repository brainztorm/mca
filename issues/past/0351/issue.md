---
title: La console ne propose pas Démarrer quand la plateforme est arrêtée
labels: [bug]
---
## Contexte
Demande de l'utilisateur, le 02/11/2026 (citée dans le fil) : la plateforme MCA est arrêtée sur le Mac, et l'accueil de la console ne permet pas de la démarrer, alors que c'est prévu. La spécification d'MCA-204 (`design.md` §2) dit qu'ouvrir la console sur une plateforme arrêtée affiche « ARRÊTÉE », et que « Démarrer » est actif quand elle est arrêtée.

Constat (preuves dans `research.md`) : la console n'active « Démarrer » que si le relevé de l'état dit « arrêtée » ou « coupure ». Ici, il dit « inconnu », pour deux raisons dont chacune suffit à griser « Démarrer ».

Première raison : le relevé dure 55 s, et la console l'abandonne au bout de 20 s (« état non relevé (délai dépassé (20 s)) »). Sur un cluster éteint, chaque appel `kubectl` refait cinq fois la découverte de l'API : 25 à 30 s au lieu des 5 à 6 s prévus. Le relevé en fait deux sur la branche d'MCA-310, un seul sur `main` (30 s : encore trop).

Seconde raison : quand le cluster ne répond pas, le relevé ne lit que le fichier d'état du Mac, propre à chaque dossier du projet ; il ne regarde pas les machines virtuelles, qui disent pourtant en moins d'une seconde qu'elles sont arrêtées. Le dossier d'où la console est lancée est un clone du 31/10 qui n'a jamais eu ce fichier : même sans délai, le relevé y dit « inconnu ».

Contournement en attendant : accueil → « Toutes les commandes » → `bin/platform_mca.sh start` (cette liste ne dépend pas du relevé), ou la même commande dans un terminal. Essayé par l'utilisateur : la plateforme est repartie en Pause (`research.md` §6).

La vérification lancée ensuite depuis la même console (`--verify`) s'arrête aussitôt (« référence de l'image locale 'controller' absente de …/versions.lock ») : ce n'est pas un défaut de la plateforme, qui est saine. Ce dossier porte le code d'MCA-310, pas encore dans `main`, et n'a aucun des fichiers locaux de l'installation, faite depuis un autre dossier : la vérification se lance depuis le dossier d'installation, sans changement de code (`research.md` §5 et §6, `design.md` §5).

Correction proposée dans `design.md` : regarder d'abord les machines virtuelles, sans appeler le cluster, puis interroger l'API par un seul essai borné à 5 s. Réalisation en deux lots : `plan.md`.

## Attendu
- [x] Plateforme arrêtée (machines virtuelles éteintes) : `bin/platform_mca.sh status --json` répond en moins de 3 s, sans appeler le cluster, et dit `arretee` (arrêtée par Arrêter, d'après le fichier d'état du Mac) ou `coupure` (sinon, y compris sans fichier d'état du Mac), jamais `inconnu`
- [x] Machines virtuelles en marche mais cluster muet : le relevé reste sous les 20 s de la console (un seul essai de l'API, borné à 5 s, sans découverte de l'API)
- [x] Console ouverte sur la plateforme arrêtée du cluster de test, sans fichier d'état du Mac : la ligne d'état la dit arrêtée, « Démarrer » est actif et rallume la plateforme jusqu'au contrôle GO (essai réel noté dans le fil)
- [x] Tests ajoutés (faux `kubectl` qui attend comme le vrai, faux `container` aux machines arrêtées, sans fichier d'état du Mac), qui échouent sans la correction
- [x] `docs/manuals/commands/all-commands.md` (rubrique `status`) dit d'où vient l'état et combien de temps le relevé peut prendre
- [x] `bin/check_all.sh` vert
