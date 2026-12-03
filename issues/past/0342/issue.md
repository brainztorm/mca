---
title: Toute implémentation planifiée reçoit un supervision.md, découpé en lots pour un agent d'exécution moins puissant
labels: [documentation]
---
## Contexte
Règle énoncée par l'utilisateur le 01/11/2026, après la création du `supervision.md` d'MCA-313 : *« Pour chaque ticket présent ou futur, L'idée est que lorsque l'on planifie l'implémentation d'un ticket, d'une issue et lorsqu'un agent planifie l'implémentation, il doit créer ce fichier supervision.md qui adapte le travail pour un agent moins animant et divise par lots pour qu'il soit adapté à cet agent moins intelligent. Dès lors l'agent moins intelligent n'aura plus à se poser de questions et saura exactement ce qu'il doit faire. »*

L'utilisateur a demandé un ticket à part pour mettre cette règle en place, réalisé par quelqu'un d'autre : *« Créer un ticket a part pour que soit mise en place cette règle. (ce ticket sera fait par quelqu'un d'autre.) »*

Le modèle existe : le `supervision.md` d'MCA-313 (lots A à E, prompt de chaque lot, contrôles que rejoue le superviseur). La règle proposée, où l'écrire et les points encore ouverts sont dans `design.md`.

## Attendu
- [x] Règle écrite dans `PROJECT_RULES.md` (§4.3 : le fichier `supervision.md` du dossier d'issue ; et la règle elle-même : quand l'utilisateur prend une issue en main et demande que son implémentation soit travaillée, l'agent rédige, sans qu'on le lui demande, le plan et son `supervision.md`, que l'issue soit dans `future/` ou dans `present/`, petite comprise, d'un seul lot au besoin ; une issue déjà planifiée n'en reçoit un qu'à la reprise de son plan ; deux rôles nommés, planification et supervision, exécution, avec les modèles actuels, Opus et Sonnet), sur `main`, dans le même commit que cette issue mise à jour
- [x] Procédure répétable pour rédiger un `supervision.md` (gabarit et critères de découpage en lots), dans une skill de `.claude/skills/`, citée par la skill `issue-workflow` et par `PROJECT_RULES.md`
- [x] Une ligne dans `AGENTS.md` qui renvoie à la règle, sous la limite de taille (contrôle des règles)
- [x] Points ouverts de `design.md` §4 tranchés par l'utilisateur, réponses citées dans le fil
- [x] Contrôle automatique dans le contrôle des règles : il rappelle qu'il manque le `supervision.md` de l'issue dont l'utilisateur travaille l'implémentation, et ne s'occupe d'aucune autre issue ; `PROJECT_RULES.md` §9 à jour ; test qui échoue sans le contrôle ; contrôle complet vert
