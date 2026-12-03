## 2026-10-30 14:50 — Claude (Opus 5.5, reprise)
Section de la feuille de route technique de l'ancien suivi (`legacy/MCA_review.md` §8 bis), reprise ci-dessus telle quelle.

## 2026-11-18 06:44 — utilisateur
« Regarde dans les tickets si on a pas un ticket pour la fonctionnalité "offline" . Fais-moi une conception là-dessus et dis-moi dans quelle mesure c'est possible. J'ai bien conscience que pour connaître les feuilles de sécurité et que renovate fonctionne il faut bien un moment ou un autre un accès Internet. L'idée là c'est de pouvoir le faire via un cache : de pouvoir se connecter une fois par semaine par exemple à Internet ... d'avoir très peu de connexion Internet mais de pouvoir quand même régler les choses automatiquement sur la partie MCS.

La partie gitops est différente : il n'y a pas la forcément besoin d'Internet.

Fais-moi une étude là-dessus et dis-moi ce que tu trouves »

## 2026-11-18 07:06 — Antigravity
Ticket existant identifié : `MCA-72` (complété par `MCA-368` pour le choix du gestionnaire d'artefacts et par les acquis d'`MCA-142`, `MCA-162` et `MCA-175` sur la base OSV de Renovate). Conformément à la règle n° 5 d'`AGENTS.md`, aucune nouvelle issue n'est créée : l'étude et la conception sont versées ici.

Recherche (`research.md`) : séparation des trois régimes (MCA GitOps 0 % Internet, MCA MCS par synchronisation hebdomadaire active, installation initiale d'un Mac neuf hors ligne écartée par la règle R12) ; audit complet du code au commit `6192fc98` mettant en évidence les deux seules adhérences Internet résiduelles de MCA GitOps (`woodpecker-app`, `woodpecker-mca-agent-app` et `sonarqube-app` dans `code/gitops/infra-gitops/argocd-apps/templates/`, plus la sonde `verify-net` de `--verify`) et les six points d'accès Internet de MCA MCS ; mise en évidence du piège majeur d'un proxy passif (`npm install --package-lock-only` ne met en cache que les métadonnées sans les `.tgz`, et `prConcurrentLimit: 2` + R1 étalent les PR et leurs rebases bien après la coupure d'Internet) et de sa solution par pré-chargement actif lors de la fenêtre hebdomadaire.

Conception (`design.md`) : architecture en quatre briques (GitOps 100 % local, double base OSV locale partagée entre Renovate, `osv-scanner --offline` et `scan_production`, cache local de paquets et d'images de base Kaniko avec fermeture de `repair-internet-egress` et `ci-egress`, commande de synchronisation active `sync`) et deux questions d'arbitrage (périmètre hors ligne, et choix entre NORA, Verdaccio et Pulp en lien avec `MCA-368`), étiquette `question` posée. Aucun code ni réglage de plateforme modifié ; documentation et suivi seuls : contrôle `check_project_rules.py` exécuté, tests de code non lancés (`AGENTS.md` §3).
