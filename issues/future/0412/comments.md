## 2026-12-03 15:05 — utilisateur
Demande initiale, citée mot pour mot, l'ancien nom de l'auteur remplacé par « [ancien nom] » à la demande de l'utilisateur de ne le voir nulle part : « Je viens de regarder le README : c pas du tout satisefaisant ! Tout ça est a concepvoir puis planfier pour execution pas a executer direct. Déjà il y a [ancien nom] partout plutot que mon nom d'auteur "Brainztorm". remplace moi l'auteur correctement. De plus le README doit etre vu coté utilisateur potentiel de la platforme ! quickstart pour demaarrer. avantage pour l'utilisateur: apple container, kiac/k3s, go etc ... »

## 2026-12-03 15:05 — utilisateur
Réponses aux questions de la première étude, citées mot pour mot, même remplacement : « 1. 2 PARTOUT il ne doit jamais y avoir [ancien nom] ou [ancien nom] ou [ancien nom] ... ,nul part, il va falloir peut-être changer aussi au niveau git certainement même ... » ; « 2. new issus mais aatention a 1 ... » ; « 3. les 2 » ; « 4. "et le déplacement du contenu technique vers docs/" ?? Ça veut dire quoi exactement ? […] normalement le README est toujours à la racine d'un projet ... ! ». Options retenues : 1.2 (identité du dépôt et réécriture de l'historique), création de cette issue, README en français et en anglais ; la question 4 est précisée au §1 de `design.md`.

## 2026-12-03 15:05 — Claude (Opus 5.5)
Issue créée sur accord explicite (réponse 2). Le commit de création porte l'identité Brainztorm, passée à la seule commande `git commit` sans modifier aucune configuration. Recherche (`research.md`) et conception (`design.md`) rédigées en lecture seule ; trois questions restent ouvertes (`design.md` §5) avant le plan d'exécution. Documentation seule : contrôle des règles du projet, aucun test de code.

## 2026-12-03 16:20 — utilisateur
Réponses aux questions de la conception, citées mot pour mot : « 1. 1 » ; « 2. ok. vérifie que je serai prévenu par mail quand j'aurai un nouveau message sur cette plate-forme » ; « 3. 2 je t'autorise exceptionnellement à l'inclure dans le plan d'exécution et ce que ce soit fait par l'exécuteur du plan d'exécution ». Options retenues : 3.1 (`README.md` en anglais, `README.fr.md` en français), adresse `347085+brainztorm@users.noreply.github.com` avec vérification des notifications par courriel, et modification de `~/.gitconfig` par l'exécuteur du plan, par dérogation exceptionnelle à `AGENTS.md` §1 pour cette seule tâche.

## 2026-12-03 16:22 — Claude (Sonnet 5.5)
Décisions reportées dans `design.md` §5 ; garde-fou anti-régression de l'ancien nom de l'auteur ajouté à la conception (§6) et à « Attendu », pour tenir le « nulle part, jamais ». `plan.md` et `supervision.md` rédigés : L1 identité, notifications et réécriture de l'historique (session de l'utilisateur), L2 garde-fou et liste fermée de la racine, L3 README et documentation, L4 fusion et clôture. Aucune exécution : le plan attend l'accord explicite de l'utilisateur.

Vérification des notifications par courriel non faite : le jeton `gh` actuel n'a pas les droits `user` ni `notifications` (`gh api user/emails` et `gh api repos/brainztorm/mca/subscription` → HTTP 404, « needs the "user" scope » et « needs the "notifications" scope »). Elle est planifiée au lot L1 (`plan.md` §2.3). `gh api repos/brainztorm/mca` → `private=false` : le dépôt GitHub est public : les commits portant l'ancien nom y sont visibles jusqu'à la poussée forcée du lot L1. Un autre agent (MCA-411) a poussé sur `main` jusqu'à 16:20 dans ce même dossier ; il doit être arrêté pendant le lot L1. Documentation seule : contrôle des règles du projet, aucun test de code.

## 2026-12-03 16:27 — Claude (Sonnet 5.5)
Incident de commit. Le dossier `MCA/` est partagé avec l'agent MCA-411, qui l'a basculé sur sa branche `mca-411-alleger-et-accelerer` ; `git pull --ff-only` puis le commit du plan de MCA-412 sont donc partis sur cette branche (commit local `9fdd0e7`, non poussé : `git push origin main` n'a rien envoyé). Le même contenu a été reporté sur `main` sans toucher à l'arbre de travail de l'autre agent (index temporaire, `git commit-tree`, `git update-ref refs/heads/main` contrôlé sur l'ancienne tête `0f362f0`) : commit `dad634c`, poussé, `git ls-remote origin refs/heads/main` → `dad634c`. Le commit `9fdd0e7` reste sur la branche de MCA-411 : à retirer ou à garder selon l'utilisateur (même contenu que `main`, aucune incidence sur une fusion).

Conséquence sur le plan : la branche `mca-411-alleger-et-accelerer`, poussée sur GitHub, porte elle aussi des commits à l'ancien nom. `plan.md` §1, §2.1 et §2.4 et `supervision.md` (lot L1) réécrivent désormais toutes les branches (poussée de l'utilisateur `git push --force origin --all`) et recommandent de terminer ou de fusionner MCA-411 avant le lot L1. Corrections écrites hors de l'arbre de travail partagé, commitées sur `main` de la même façon.

## 2026-12-03 16:35 — utilisateur
Citation mot pour mot : « " Incident" corrige et termine ton travail. "Autorisez-vous l'exécution du plan" NON je te l'ai déjà dit ! Tu vas comprendre un moment que t'es là pour superviser et planifier et voir comment ça et c'est tout ? »

## 2026-12-03 16:36 — Claude (Sonnet 5.5)
Incident corrigé : la branche locale `mca-411-alleger-et-accelerer` est ramenée sur sa tête distante (`git update-ref refs/heads/mca-411-alleger-et-accelerer 408c9d5 9fdd0e7`, branche non extraite, arbre de travail intact) ; `git branch -vv` → `408c9d5 [origin/mca-411-alleger-et-accelerer]`, plus aucune avance. Le commit `9fdd0e7` n'existe plus sur aucune branche ; son contenu est sur `main` (`dad634c`). La mention de ce commit est retirée de `plan.md` §2.4. Le plan et sa supervision sont terminés ; l'issue reste dans `future/` avec l'étiquette `question` jusqu'à la décision de l'utilisateur, sans demande de feu vert de la part de l'agent.

## 2026-12-03 16:28 — utilisateur
Citation mot pour mot : « "L'agent MCA-411 partage ce dossier et change de branche. " c'est plus le cas je l'ai arrêté donc termine ton travail et dis-moi c'est quoi la suite »

## 2026-12-03 16:28 — Claude (Sonnet 5.5)
`plan.md` §2.1 mis à jour : agent MCA-411 arrêté ; relevé `git branch -vv` et `git ls-remote --heads origin` → `main` `568bafb` et `mca-411-alleger-et-accelerer` `408c9d5`, chacune égale à sa copie distante ; la branche MCA-411 a un commit au-delà de `main` (`git log main..mca-411-alleger-et-accelerer` → `408c9d5`, auteur à l'ancien nom), réécrit avec `main` au lot L1. Le plan est complet : l'exécution commence quand l'utilisateur le décide, par le message de lancement de `supervision.md` §1.2.
