# Accès et outils

Les outils et adresses qu'utilise un développeur, et comment obtenir son accès.

| Outil | Adresse | Usage |
|---|---|---|
| Forgejo | `http://forgejo.mca.local` | Dépôts Git, Pull Requests, registre d'images |
| Woodpecker | `http://woodpecker.mca.local` | Suivi des pipelines CI (connexion via Forgejo) |
| SonarQube | `http://sonarqube.mca.local` | Analyse de la qualité et de la sécurité du code (un projet par PR, supprimé ensuite) |

**Votre compte** : il est créé par l'administrateur (procédure : `docs/manuals/administrator/installation.md`). Il vous donne le droit d'écrire dans le dépôt de votre projet : vous travaillez sur **une branche de ce dépôt** (pas sur un fork) et vous ouvrez une Pull Request vers `main`. Un push direct sur `main` est refusé, c'est normal.

Si ces adresses ne répondent pas, contactez l'administrateur de la plateforme (voir `docs/manuals/administrator/`) : le plus souvent, `/etc/hosts` ou le serveur a besoin d'une remise à niveau après un redémarrage.
