---
title: Mettre à jour une plateforme MCA en service avec une nouvelle version de MCA
labels: [enhancement]
---
## Contexte
Proposée le 02/11/2026 et sortie en ticket futur : MCA est une preuve de concept mono-plateforme, aucune plateforme n'est exploitée pour de vrai, et le perfectionnement se propose dans des issues de `future/` (`AGENTS.md`, règle n° 4, MCA-347).

Le produit visé est une installation, puis un administrateur qui administre la plateforme, mises à jour comprises, par son dépôt d'infra GitOps (`infra-gitops`). Relancer `mca-platform day0`, le cycle court et réinstaller sont nos outils de développement, pas cette procédure, qui n'existe pas encore.

Ce qu'elle devra traiter : une version de MCA a trois parts, et seule la première passe par le dépôt d'infra. (1) Les manifestes, réglages, règles, le contrat des projets et les noms des images : l'administrateur les change par une PR sur `infra-gitops`. (2) Les images locales (`local/mca-*`, `local/sonar-scanner-cli`), dont `mca-controller`, qui juge les PR : `mca-platform day0` les injecte dans les nœuds, aucun registre ne les fournit au cluster. (3) L'amorçage (comptes, jetons, Secrets, webhooks, protections de branche) : Day-0 seulement.

Le contrôleur `mca-controller` redémarre en mode « recréer » : une référence d'image fusionnée avant que l'image soit injectée sur le cluster l'arrête, et plus aucune PR n'est jugée jusqu'à l'injection.

Pistes étudiées, non décidées : des commandes Go du Mac pour les images et l'amorçage, puis une PR de l'administrateur (la plus simple) ; une commande `mca-platform` qui prépare cette PR ; les versions de MCA publiées dans le registre de la forge, l'administrateur ne changeant qu'un numéro de version.

## Attendu
- [ ] Procédure choisie par l'utilisateur, réponse citée mot pour mot dans le fil
- [ ] Procédure écrite dans `docs/manuals/administrator/`, avec son contrôle automatique (une image en service absente d'un nœud est signalée, avec la commande exacte) et son verdict go/no-go
- [ ] Prouvée sur `mca-cluster` : une nouvelle version de MCA arrive par la procédure, sans réinstallation, et un changement fait avant par l'administrateur reste en service
- [ ] `mca-check --all` vert
