---
title: "Console : voir les tickets du passé, du présent et du futur, puis lire chaque ticket"
labels: [enhancement]
---
## Contexte
Les tickets du projet (les issues) vivent dans le dossier `issues/`, rangés en trois temps : `past/` (fait ou abandonné), `present/` (décidé), `future/` (pas encore décidé). Pour les consulter aujourd'hui, il faut ouvrir les dossiers et les fichiers à la main ; la console n'offre rien pour les voir.

Demande de l'utilisateur : une entrée de la console qui montre les tickets sur trois colonnes (à gauche le passé, au milieu le présent, à droite le futur), où les flèches passent d'un ticket à l'autre quelle que soit la colonne ; Entrée ouvre un second écran qui présente le ticket agréablement : à gauche la liste de ses fichiers (flèches haut et bas pour choisir), à droite le contenu du fichier choisi ; Échap revient en arrière. L'étude, les choix déjà faits et les questions sont dans `design.md`.

## Attendu
- [x] Questions 65 (faire défiler un fichier long), 66 (ordre des tickets dans une colonne) et 67 (chercher un ticket) de `design.md` tranchées par l'utilisateur, réponses citées dans le fil
- [x] Plan d'implémentation (`plan.md`) et consigne pour l'agent qui l'exécutera, présentés à l'utilisateur
- [x] L'accueil de la console propose « Tickets », toujours actif, quel que soit l'état de la plateforme, sans jamais la relever ni la démarrer
- [x] L'écran des tickets montre trois colonnes, Passé à gauche, Présent au milieu, Futur à droite, chacune titrée avec son nombre de tickets et listant les tickets de son temps (repère d'étiquette, numéro `MCA-n` et titre), du plus récent au plus ancien
- [x] Les flèches haut et bas passent d'un ticket à l'autre dans une colonne, les flèches gauche et droite passent d'une colonne à l'autre au même rang ; un seul ticket est surligné à la fois
- [x] Entrée (ou un clic) ouvre le ticket surligné ; Échap efface d'abord le filtre s'il y en a un, puis revient à l'accueil
- [x] `/` filtre les trois colonnes à la fois (numéro, titre, étiquettes) ; les titres de colonnes disent « n sur total »
- [x] L'écran du ticket montre à gauche la liste de ses fichiers (`issue.md` en premier) et à droite le contenu du fichier choisi, mis en forme (Markdown rendu) ; les flèches haut et bas changent de fichier ; Échap revient à l'écran des tickets, sur le même ticket
- [x] Dans l'écran du ticket, Page précédente, Page suivante, Espace, Début et Fin font défiler le contenu ; → y entre (haut et bas défilent ligne par ligne), ← revient aux fichiers
- [x] Un fichier qui n'est pas du texte (image) est signalé par son nom et sa taille, sans planter ; un ticket mal formé s'affiche quand même
- [x] La console ne modifie jamais rien dans `issues/` (lecture seule) et relit les tickets à chaque ouverture de l'écran
- [x] Tests unitaires du lecteur de tickets et tests d'écran (Textual) ajoutés ; `bin/check_all.sh` vert
- [x] `docs/manuals/commands/all-commands.md` (paragraphe de la console), `docs/architecture/overview.md` et `docs/architecture/inventory.md` à jour
