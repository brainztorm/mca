# Conception — README orienté utilisateur et auteur Brainztorm

Faits : `research.md`. Rien n'est implémenté ; les questions ouvertes sont au §4.

## 1. Le README reste à la racine

Le `README.md` reste à la racine du dépôt, comme dans tout projet. Seul change son contenu : il s'adresse désormais à l'utilisateur potentiel. Les blocs techniques qu'il porte aujourd'hui en sortent :
- trois existent déjà dans `docs/` (composants, étapes manuelles, garde-fous) : ils sont retirés du README, qui renvoie au document ;
- un n'existe que dans le README (contenu de `.local/`) : il est déplacé dans `docs/manuals/administrator/installation.md`, nouvelle section « Ce que contient `.local/` ».

## 2. Structure du README (identique dans chaque langue)

| # | Section | Contenu |
|---|---|---|
| 1 | Accroche | « Livrez votre application une fois : MCA la garde à jour et sûre, sans vous. » Trois lignes. |
| 2 | Le problème | Failles publiées chaque semaine, dépendances qui vieillissent, mises à jour qui cassent les tests, déploiements risqués. Ce travail sans fin, MCA le prend en charge. |
| 3 | Ce que vous y gagnez | Faille corrigée en heures et non en semaines ; tests réparés par l'IA ; rien en production qui ne démarre pas ; retour arrière automatique ; chaque décision tracée ; code et IA qui ne quittent jamais le Mac ; aucun abonnement. |
| 4 | Schéma 1 : le cycle de vie de votre application | Boucle : vous livrez, MCA surveille, met à jour, teste et répare, préproduction, production, surveille. |
| 5 | Ce que MCA fait à votre place, ce qui reste à vous | Tableau honnête, limites comprises (Node.js seul, preuve de concept). |
| 6 | Pourquoi cette stack, ce qu'elle vous apporte | Tableau « choix, bénéfice pour vous » (voir ci-dessous). |
| 7 | Schéma 2 : architecture en couches | Mac, micro-VM Apple `container`, K3s par kiac, services, vos applications ; oMLX sur le Mac. |
| 8 | Démarrage rapide | Prérequis, puis environ cinq commandes : construction, `mca-platform setup`, `mca-platform platform production`, `mca-platform projects test-pr demo-app` ; ce qu'on voit à chaque adresse. |
| 9 | Schéma 3 : confier votre application | Contrat de projet par PR, `mca-platform day0 --add-project`, première mise en production, puis MCA s'en occupe. |
| 10 | Schéma 4 : une faille, de bout en bout | Séquence : faille publiée, PR `security`, tests cassés, correctif IA, préproduction, production au même digest. |
| 11 | Garanties | R1 à R5 de `business-rules.md` traduites en promesses simples. |
| 12 | Statut, limites, suite | Preuve de concept, Node.js seul, notifications à venir ; sans numéros MCA bruts. |
| 13 | Documentation par profil | Utilisateur, administrateur, développeur, contributeur. |
| 14 | Auteur et licence | Brainztorm ; licence non précisée à ce jour. |

Tableau de la section 6 :

| Choix | Ce que ça vous apporte |
|---|---|
| Mac Apple Silicon, mémoire unifiée | L'IA de réparation tourne en local : gratuite, privée, sans abonnement. |
| Apple `container` | Chaque nœud est une micro-VM isolée par le matériel, sans Docker Desktop ni sa licence. |
| kiac et K3s | Un vrai Kubernetes léger : les mêmes manifestes qu'en cloud, portables. |
| Go | 15 binaires sans dépendance : installation en une commande, relançable, contrôles hors ligne. |
| Forgejo, Woodpecker, Argo CD, Renovate, SonarQube | Briques libres et standards, auto-hébergées : pas d'enfermement chez un fournisseur. |
| oMLX | Modèles locaux : votre code ne sort jamais de la machine. |

Schémas en Mermaid, affiché nativement par GitHub et Forgejo, sans fichier image. Esquisse du schéma 1 :

```mermaid
flowchart LR
  A["Vous livrez<br/>votre application"] --> B["MCA surveille<br/>failles et dépendances"]
  B --> C["Mise à jour<br/>proposée"]
  C --> D{"Tests OK ?"}
  D -- non --> E["IA locale répare"] --> D
  D -- oui --> F["Préproduction<br/>éphémère"] --> G["Production<br/>même image"]
  G --> B
```

## 3. Deux langues

Décision de l'utilisateur : « les 2 ». La racine n'accepte aujourd'hui que `README.md` (`research.md` §4). Options :

| Option | Organisation | Effet |
|---|---|---|
| 3.1 (recommandée) | `README.md` en anglais, `README.fr.md` en français, à la racine, un lien de bascule en tête de chacun | Convention courante sur GitHub ; demande d'ajouter `README.fr.md` aux listes fermées de `checkprojectrules.go` (code Go : branche `mca-412-readme`, `mca-check --all`). |
| 3.2 | `README.md` en français, `README.en.md` en anglais, à la racine | Même changement de code ; le visiteur GitHub tombe d'abord sur le français. |
| 3.3 | Un seul `README.md`, anglais puis français | Aucun changement de code ; fichier deux fois plus long, la partie française loin en bas. |

## 4. Auteur Brainztorm partout

Décision de l'utilisateur : option 1.2 (identité du dépôt et réécriture de l'historique), « nulle part » l'ancien nom.

Déroulé envisagé :
1. Identité du dépôt (`.git/config`) : `user.name = Brainztorm`, `user.email` = adresse « noreply » GitHub du compte (proposée : `347085+brainztorm@users.noreply.github.com`).
2. Identité globale (`~/.gitconfig`) : commande donnée à l'utilisateur, ou passée par l'agent sur son autorisation explicite (`AGENTS.md` §1 interdit sinon toute configuration globale).
3. Arrêt des autres agents qui commitent dans `MCA/` le temps de la réécriture.
4. Sauvegarde en bundle de tout le dépôt dans `/tmp`, puis réécriture de l'auteur et du validateur de tous les commits ; purge du `reflog` et des objets devenus inaccessibles.
5. Poussée forcée de `main` vers GitHub, faite par l'utilisateur (commande exacte fournie).
6. Relevé en lecture seule du dépôt `ci-admin/mca` de la Forgejo du cluster et des archives de `.local/` ; si l'ancien nom y figure, l'utilisateur décide (une modification de `.local/backups/` est interdite sans sa demande).
7. Contrôle final : recherche du motif dans les fichiers, `git log --all`, `git config --show-origin`, `git ls-remote` ; résultat vide.

Limite : GitHub peut encore servir un ancien commit par son empreinte complète jusqu'à son ramasse-miettes ; seule une demande au support GitHub le purge sans délai.

## 5. Décisions de l'utilisateur (2026-12-03 16:20, fil)

1. Deux langues : **option 3.1** (`README.md` en anglais, `README.fr.md` en français).
2. Adresse git de l'auteur : **`347085+brainztorm@users.noreply.github.com`**, avec vérification que les notifications GitHub arrivent bien par courriel (l'adresse des commits ne change pas l'adresse des notifications, `plan.md` §2.3).
3. `~/.gitconfig` global : **modifié par l'exécuteur du plan**, par dérogation exceptionnelle à `AGENTS.md` §1 donnée pour cette seule tâche.

## 6. Garde-fou ajouté par la conception

« Nulle part, jamais » : `check-project-rules` reçoit un contrôle anti-régression de l'ancien nom de l'auteur dans les fichiers suivis, sur le modèle du contrôle de l'ancien nom du projet (motif construit en mémoire, jamais écrit en clair, `plan.md` §3.1).
