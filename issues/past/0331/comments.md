## 2026-11-01 08:06 — Claude (Opus 5.5)
Issue créée pour prendre note (convention d'`AGENTS.md` §1, règle n° 3), sans aucune implémentation ; écart constaté en écrivant `docs/architecture/controller.md` (§2.13, MCA-214), revérifié ce jour dans le code. Documentation seule : aucun contrôle.

## 2026-11-01 08:20 — utilisateur
« "les copies de son code gardées pour les réparations par l'IA." Sauf erreur de ma part il n'y a pas de raison de garder cela puisqu'on supprimer le projet. Donc c'est à supprimer avec, lorsque l'on retire un projet. Rappelle-moi comment on ajoute et supprime un projet de la plate-forme MCA ? »

## 2026-11-01 08:20 — Claude (Opus 5.5)
Décision de l'utilisateur ci-dessus : les copies du code d'un projet sont effacées quand on le retire ; l'« Attendu » le dit déjà. En cherchant comment on retire un projet : seuls les projets de démonstration ont une commande (`bin/acceptance_mca.sh project remove`), qui fait oublier le projet au contrôleur ; un vrai projet se retire à la main (`docs/manuals/administrator/projects.md`), et rien n'appelle alors `forget-project` : le contrôleur garde ses tâches et ses dettes sans limite. Question posée à l'utilisateur au format d'arbitrage (`design.md`, étiquette `question`) : par quel chemin un vrai projet est-il retiré. Documentation seule : aucun contrôle.

## 2026-11-01 08:55 — utilisateur
« "MCA-331 : votre décision est notée, les copies du code partiront avec le projet. Le ticket reste dans future/, en attente de votre feu vert d'exécution." Regarde si il y a déjà un ticket pour ça : MCA-331 ? »

## 2026-11-01 08:55 — Claude (Opus 5.5)
L'utilisateur a demandé une issue dans `present/`, à l'étiquette `high priority`, sur tout le sujet « ajouter et retirer un projet » (MCA-340). MCA-331 n'en couvrait qu'une partie (les copies du code au retrait) : MCA-340 la reprend en entier, avec la décision de l'utilisateur ci-dessus et la question de `design.md`. MCA-331 est close comme doublon (`duplicate`) ; `design.md` reste ici, consultable. Les deux branches doivent arriver ensemble dans `main` (la ligne « Doublon de » cite MCA-340). Documentation seule : aucun contrôle.
