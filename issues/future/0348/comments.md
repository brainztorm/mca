## 2026-11-02 10:00 — Claude (Opus 5.5)
Issue créée pour prendre note, en application de la règle n° 4 d'`AGENTS.md` (MCA-347 : *« le perfectionnement doit être proposé pour des tickets à l'avenir dans futur. Pas pour le présent. »*, utilisateur, 02/11/2026). Elle reprend la question 80 d'MCA-310, retirée de ce ticket le même jour : la mise à jour d'une plateforme en service ne fait pas partie de la preuve de concept. Rien n'est décidé ; les pistes viennent de la conception d'MCA-310 (`design.md`, §8 quinquies.4).

## 2026-11-13 13:37 — utilisateur

Réponse à l'arbitrage 1 du bilan du travail restant, option 1.1 « Étudier la mise à jour de MCA par GitOps », recommandée pour préparer le cycle de vie du produit sans solliciter l'agent chargé d'MCA-10 : « 1.1 vay y », puis « continue ». L'option précise que le choix porte sur la recherche, avec restitution avant la conception, puis la planification et l'éventuelle exécution. Aucun accord d'implémentation ni de déplacement dans `present/`.

## 2026-11-13 13:37 — Codex

Recherche consignée dans `research.md`, sur `main` au commit `4790914e89de0d33501da19e76b1e4f82280a91a` : lecture du dépôt et des sources officielles Argo CD 2.12, Forgejo 16, K3s et Kubernetes. Obstacles précisés : distribution des images distincte du transport Git entre les Mac ; conservation des personnalisations lors de l'intégration d'une livraison ; contrôle des PR limité au rendu Helm ; dépendance du retour arrière ordinaire au contrôleur ; compatibilité des données et périmètre du socle à définir. Le secours manuel existant du guide de gouvernance est identifié. Aucune procédure choisie, aucune case cochée ; conception et plan non rédigés à cette étape.

Les références R11/R12, la vision, les guides de gouvernance et l'architecture GitOps ont été confrontés au code ; aucun comportement ni règle fonctionnelle ne change, donc aucune modification de `docs/`. MCA-10, ses fichiers de suivi, les plateformes et les autres dossiers de travail restent intacts. Aucun test de code ni contrôle complet lancé : documentation seule. État initial : `git status --short` ne contient que le dossier non suivi `skills/`, préexistant.

## 2026-11-13 13:43 — Codex

Vérifications documentaires : `git diff --check` → EXIT=0. `python3 code/mca/tools/check_project_rules.py` sur le dossier de travail → EXIT=1, uniquement les deux écarts préexistants de `skills/` (racine non autorisée et emplacement de son `SKILL.md`) ; aucun changement apporté à ce dossier. Le même contrôleur appliqué à un instantané temporaire du contenu versionné et des deux fichiers d'MCA-348 → EXIT=0, « RÈGLES DU PROJET : CONFORMES (0 exception(s) de la reprise en cours) ». Aucun test de code.

Vérification distante avant publication : `origin/main` a avancé de `4790914` à `8146481`, uniquement par le suivi d'MCA-10 et une précision d'`AGENTS.md` ; aucune différence dans le code étudié ou MCA-348. Avance locale sur ce descendant vérifié, sans fusion ni retrait de commit, en conservant la recherche. Aucun changement de suivi d'MCA-10 produit par cette tâche. Le commit documentaire d'MCA-348 doit suivre cette avance sur `main`.
