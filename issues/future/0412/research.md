# Recherche — README orienté utilisateur et auteur Brainztorm

Relevés en lecture seule le 2026-12-03 sur MacStudio2, dépôt au commit `f5b2fad`.

## 1. Où apparaît l'ancien nom de l'auteur

Recherche insensible à la casse et aux accents sur le prénom et le nom de famille de l'ancien auteur (motif volontairement non écrit ici, pour que le nom n'apparaisse nulle part) :

| Endroit | Résultat |
|---|---|
| Fichiers suivis et non suivis du dossier `MCA/` (hors `.git/` et `.local/secrets/`, fichiers binaires exclus) | aucun |
| `.git/config` du dépôt | aucun |
| Auteur et validateur des commits de `main` (5 commits, `11846cf` à `f5b2fad`) | **tous** : nom civil et adresse personnelle |
| Journal de références (`reflog`) local | les mêmes commits |
| `~/.gitconfig` global du Mac (`user.name`, `user.email`) | **présent** : source de l'identité de chaque nouveau commit |
| GitHub `brainztorm/mca` (`git ls-remote`) | une seule branche `main` au commit `f5b2fad`, donc les mêmes 5 commits |
| Mémoire des agents de ce dossier | aucun |
| Compte GitHub (`gh api user`) | identifiant `brainztorm`, nom affiché `Brainztorm`, numéro 347085 |

Non relevés à ce stade : les archives binaires de `.local/` (`.local/backups/forgejo-dump.zip`, cache OCI) et le dépôt `ci-admin/mca` de la Forgejo du cluster, qui peut contenir une copie de l'historique.

Constats :
- Réécrire l'auteur des 5 commits change leurs empreintes : la branche `main` de GitHub doit être remplacée par une poussée forcée, bloquée pour les agents par `.claude/settings.json`. Précédent : décision 5.1 de MCA-256 (sauvegarde en bundle, réécriture locale, poussée forcée faite par l'utilisateur).
- Après une poussée forcée, GitHub peut encore servir un ancien commit par son empreinte complète tant que son ramasse-miettes ne l'a pas effacé ; seule une demande au support GitHub le purge immédiatement.
- Un autre agent a commité sur `main` dans ce même dossier à 15:04 (MCA-411) : une réécriture pendant qu'un agent travaille ferait diverger son travail.
- `AGENTS.md` §1 interdit à l'agent de toucher une configuration globale : `~/.gitconfig` se change par une commande donnée à l'utilisateur.

## 2. Le README actuel

- Il est écrit pour les contributeurs : tableau des composants, étapes manuelles d'installation, garde-fous `mca-check`, contenu de `.local/`, feuille de route en numéros MCA.
- Il ne dit ni ce que l'utilisateur y gagne, ni ce qui reste à sa charge, ni pourquoi la stack lui est utile.

Ce que deviendrait chaque bloc technique :

| Bloc du README actuel | Déjà présent dans `docs/` ? |
|---|---|
| Tableau des composants | oui, `docs/architecture/overview.md` §3 |
| Étapes manuelles d'installation | oui, `docs/manuals/administrator/installation.md` et `docs/quickstart/mca-quick-start.md` |
| Garde-fous `mca-check --all` | oui, `docs/testing/strategy.md` |
| Contenu de `.local/` | **non**, seulement dans le README |
| Tableau de la documentation | à garder dans le README, réduit et classé par profil de lecteur |

## 3. Périmètre réel de la plateforme (à dire dans le README)

Couvert, d'après `docs/manuals/administrator/business-rules.md` (R1 à R8) et `docs/vision.md` :
- failles OSV sur les dépendances directes (PR `security` dédiée au passage suivant de Renovate, 15 min) et indirectes (passage dédié demandé par le contrôleur) ;
- maintenance quotidienne des dépendances ;
- surveillance de la production toutes les 6 h et dette de sécurité datée ;
- tests unitaires réparés par l'IA locale (3 tentatives, puis escalade vers un humain) ; jamais de déploiement avec des tests unitaires cassés ;
- porte qualité SonarQube ;
- préproduction éphémère, puis production au même digest ;
- jamais en production une application qui ne démarre pas, retour arrière automatique ;
- traçabilité : commentaire sur la PR, étiquettes, issue de dette, `--verify` ;
- tests d'interface optionnels (Phase 2, qualification réelle suivie par MCA-410).

Pas couvert aujourd'hui :
- **projets Node.js (npm) seulement** : `profileImage` (`code/internal/core/pipelines.go`) ne connaît que le profil `node` ; piste multi-langages dans MCA-160 ;
- le scan de l'image de base du conteneur ;
- les notifications externes (MCA-99) ;
- c'est une **preuve de concept** (`AGENTS.md`, règle n° 4).

Confier une application : contrat de projet par PR sur `infra-gitops`, dépôt Forgejo avec son code, base GitOps, puis `mca-platform day0 --add-project NOM` (`docs/manuals/administrator/projects.md`).

## 4. Contraintes du dépôt

- La racine est une liste fermée (`racinePermise`, `code/internal/tools/checkprojectrules/checkprojectrules.go`) : `README.md` y figure, pas `README.fr.md` ni `README.en.md`.
- Les noms en majuscules sont aussi une liste fermée : `README.md` est permis partout, `README.<langue>.md` nulle part.
- GitHub et Forgejo affichent Mermaid nativement.
