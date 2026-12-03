# Voir les tickets dans la console : étude de conception

Demande de l'utilisateur (31/10/2026) : *« Fais-moi un ticket pour une fonctionnalité ajoutée dans la console qui permet de visualiser les tickets / issues du passé du présent et du futur. L'interface se fera sur trois colonnes à gauche passer au milieu présent à droite future. Chacune des colonnes listera les tickets qui correspondent à ces tempo. les flèches permettront de naviguer entre les tickets quelque soit les colonnes. La touche entrée permettra d'accéder à une deuxième interface qui permettra de visualiser agréablement le ticket. À gauche une colonne qui liste les différents fichiers de ce ticket, les flèches de haut en bas permettront de naviguer entre ces différents fichiers. Une colonne de droite permettra de visualiser le contenu de ses fichiers. Les touches Escape esc, permettra de revenir en arrière. »*

Aucun code, script ni configuration ne change à ce stade (règles n° 1 et n° 3 d'`AGENTS.md`).

---

## 1. En bref

- Une nouvelle entrée **« Tickets »** dans l'accueil de la console, toujours active : la plateforme n'est ni relevée ni démarrée pour elle.
- **Écran 1, les tickets** : trois colonnes, **Passé** à gauche, **Présent** au milieu, **Futur** à droite, chacune avec son nombre de tickets. ↑↓ dans une colonne, ←→ d'une colonne à l'autre, Entrée ouvre le ticket, Échap revient à l'accueil.
- **Écran 2, un ticket** : à gauche ses fichiers (`issue.md` d'abord), à droite le fichier choisi, mis en forme. ↑↓ changent de fichier, Échap revient à l'écran 1, sur le même ticket.
- **Lecture seule** : la console lit le dossier `issues/` de la copie de travail ; elle n'écrit, ne déplace et ne commite jamais rien.
- **Trois questions** restent à trancher (§5) : comment faire défiler un fichier long, dans quel ordre ranger les tickets, et faut-il pouvoir chercher un ticket.

**Lecture retenue de « les flèches permettront de naviguer entre les tickets quelle que soit la colonne »** : ↑↓ montent et descendent dans la colonne, ←→ passent à la colonne voisine. À corriger si l'intention était autre (par exemple : ↓ au bas d'une colonne passe en haut de la suivante).

---

## 2. Situation actuelle (constatée le 31/10/2026, en lecture seule)

### La console

| Fait | Preuve |
|---|---|
| L'accueil liste des « gestes » ; trois sont toujours actifs : Tests, Toutes les commandes, Quitter | `code/mca/console/plateforme.py:17-19` (`GESTES`, `TOUJOURS`) ; libellés dans `libelle_accueil` (`plateforme.py:164`) |
| L'accueil ouvre l'écran de chaque geste par `push_screen` | `code/mca/console/ui/ecrans.py`, `AccueilScreen.on_list_view_selected` |
| Tous les écrans héritent d'`EcranRetour` : Échap = retour, q ou Ctrl+Q = quitter, rappelés en bas de l'écran | `ecrans.py:143-151`, `ui/app.py` (`BINDINGS`) |
| Un écran à deux volets existe déjà : liste à gauche, panneau de droite avec du Markdown rendu (« Toutes les commandes ») ; `/` y filtre la liste et Échap efface d'abord le filtre | `ecrans.py`, `CommandesScreen` et `PanneauCommande` |
| Le Markdown est déjà rendu dans un volet qui défile (manuel d'une commande) | `ecrans.py`, `ManuelScreen` (`Markdown` dans `VerticalScroll`) |
| L'écran (`ui/`) n'emploie que les noms de Textual listés dans la fiche générée ; `ListView`, `Markdown`, `Horizontal`, `VerticalScroll`, `Static` y sont | `code/mca/console/api-textual.md` (Textual 8.2.8) |
| Les tests d'écran tournent avec `App.run_test` et `Pilot`, sur une racine de projet remplaçable | `code/tests/test_console_ui.py` (`TAILLE = (110, 32)`), `ConsoleApp(racine=…)` dans `ui/app.py` |

### Les tickets

| Fait | Preuve |
|---|---|
| 315 tickets sur `main` : 215 dans `past/`, 9 dans `present/`, 91 dans `future/` | `ls issues/<temps> \| wc -l` |
| Chaque dossier porte un numéro à 4 chiffres ; le titre et les étiquettes sont dans l'en-tête de `issue.md` (`title:`, `labels: [a, b]`), le titre parfois entre guillemets | `PROJECT_RULES.md` §4.2-4.3 ; par exemple `issues/present/0186/issue.md` |
| Fichiers rencontrés : `issue.md` (315), `comments.md` (106), `design.md` (8), `research.md`, `plan.md`, `report.md`, `review-*.md` (5 chacun), `results.md`, `follow-up.md`… ; aucune image aujourd'hui, mais les règles en permettent | `find issues -type f`, `PROJECT_RULES.md` §4.3 |
| Le plus gros fichier fait 155 Ko (`plan.md` d'MCA-204), quatre autres dépassent 85 Ko | `find issues -type f -size +40k` |
| Une lecture de l'en-tête existe déjà, dans le contrôle des règles | `code/mca/tools/check_project_rules.py:239` (`lire_en_tete`), `valeur_yaml` pour les guillemets |
| Des tickets existent sur d'autres branches (par exemple MCA-317 sur `mca-313-setup`) : la copie de travail ne montre que ceux de la branche courante | `git log --all` |

---

## 3. Ce que vous verrez

### Écran 1 : les tickets

```
 Tickets — lecture seule · ? question  ● en cours  ✗ abandonné  = doublon
┌ Passé (215) ───────────────────────┐┌ Présent (9) ───────────────────────┐┌ Futur (91) ────────────────────────┐
│   MCA-315 Toute branche locale est…││ ● MCA-239 Relire les choix faits p…││ ? MCA-319 Console : voir les ticke…│
│   MCA-309 …                        ││   MCA-214 Documenter le contrôleur…││   MCA-318 Accorder l'orchestration…│
│ ✗ MCA-114 …                        ││ ▶ MCA-204 Démarrer, Arrêter, Remet…││   MCA-316 Obtenir le jeton Woodpec…│
│   …                                ││   …                                ││   …                                │
└────────────────────────────────────┘└────────────────────────────────────┘└────────────────────────────────────┘
 ↑↓ choisir · ←→ changer de colonne · Entrée ouvrir le ticket · / filtrer · Échap efface le filtre, puis retour · q ou Ctrl+Q quitter
```

### Écran 2 : un ticket

```
 MCA-313 — Installer la plateforme sur un Mac neuf en une commande, après un git clone…
 Futur · enhancement
┌ Fichiers ──────────┐┌ design.md ─────────────────────────────────────────────────────────────────────┐
│   issue.md         ││ Installer la plateforme sur un Mac neuf en une commande : étude de conception  │
│   comments.md      ││                                                                                │
│ ▶ design.md        ││ 1. En bref                                                                     │
│   research.md      ││  • Une commande lancée juste après le git clone…                               │
└────────────────────┘└────────────────────────────────────────────────────────────────────────────────┘
 ↑↓ fichier · PgUp PgDn Espace Début Fin défiler · → lire le contenu, ← revenir aux fichiers · Échap retour · q ou Ctrl+Q quitter
```

---

## 4. Choix faits par l'agent (détails de réalisation, à corriger si besoin)

Ces points ne changent pas ce que vous avez demandé ; ils le précisent. Ils sont repris tels quels dans le plan, sauf avis contraire.

1. **Nom et place dans l'accueil** : « Tickets », avec l'explication « les tickets du passé, du présent et du futur, en lecture seule », entre « Toutes les commandes » et « Quitter ». Toujours active, comme Tests et Toutes les commandes.
2. **Source** : le dossier `issues/` de la copie de travail (`ConsoleApp.racine`), branche courante seulement ; relu à chaque ouverture de l'écran 1 et à chaque retour de l'écran 2 (un ticket créé ou déplacé par un agent apparaît sans relancer la console). Aucun appel à `git`.
3. **Une ligne par ticket** : un repère d'étiquette sur un caractère (`?` question, `●` en cours, `✗` abandonné, `=` doublon, sinon une espace), le numéro `MCA-n`, puis le titre, coupé par « … » s'il dépasse la largeur. La légende des repères est sur la ligne de titre de l'écran. Les étiquettes complètes sont dans l'en-tête de l'écran 2.
4. **Curseur** : à l'ouverture, sur le premier ticket de Présent (ce qui est décidé) ; si Présent est vide, Futur, puis Passé. ←→ arrivent dans la colonne voisine au même rang (ou au dernier ticket si elle est plus courte) et sautent une colonne vide ; au bord, rien ne se passe. **Un seul ticket est surligné à l'écran** : celui de la colonne active ; les deux autres colonnes ne montrent aucun surlignage (révisé le 31/10/2026 : la première rédaction gardait un curseur atténué dans les autres colonnes, ce qui contredisait « un seul ticket surligné » et le « même rang »). Au retour de l'écran 2, le curseur est sur le ticket qu'on vient de quitter (s'il a changé de temps entre-temps, il est retrouvé dans sa nouvelle colonne).
5. **Colonne vide** : titre « Présent (0) » et la ligne « aucun ticket ».
6. **Ordre des fichiers** (écran 2) : `issue.md`, `comments.md`, `research.md`, `design.md`, `plan.md` (l'ordre du travail : la fiche, le fil, puis les trois étapes de la règle n° 3), puis tous les autres par ordre alphabétique ; un fichier d'un sous-dossier est montré avec son chemin relatif (`images/schema.png`). À l'ouverture d'un ticket : `issue.md` est choisi.
7. **Mise en forme** :
   - `issue.md` : l'en-tête `---` n'est pas montré brut ; à sa place, le titre en titre de premier niveau et une ligne « Étiquettes : … », puis Contexte et Attendu rendus ;
   - tout autre `.md` : Markdown rendu (le widget `Markdown` déjà employé par la console) ; un schéma Mermaid reste un bloc de code (un terminal ne dessine pas) ;
   - cases à cocher (dans tout `.md`) : le widget `Markdown` de Textual 8.2.8 les affiche en texte brut (« • [ ] pas fait », mesuré le 31/10/2026) ; la console remplace donc, hors des blocs de code, `[ ]` par `☐` et `[x]` par `☑` en tête d'élément de liste ;
   - autre fichier texte (`.yaml`, `.txt`, `.json`, `.sh`…) : texte brut, jamais interprété ;
   - fichier qui n'est pas du texte (image, ou contenu qui n'est pas de l'UTF-8) : « fichier binaire (image PNG), 42 Ko : à ouvrir hors de la console » ;
   - fichier très long : rendu Markdown jusqu'à 200 Ko (tous les fichiers d'aujourd'hui), au-delà texte brut avec une ligne qui le dit ; le rendu se fait sans figer l'écran (« Chargement… » pendant le rendu ; mesuré le 31/10/2026 : 1,3 s pour les 151 Ko du `plan.md` d'MCA-204, 0,25 s pour 23 Ko) ; passer vite d'un fichier à l'autre annule le rendu en cours ;
   - fichiers cachés (`.DS_Store` que macOS dépose, tout nom commençant par un point) et dossiers `__pycache__` : jamais listés.
8. **Tickets mal formés** : un en-tête illisible ou sans titre donne « (titre illisible) » et le ticket reste ouvrable ; un dossier qui n'est pas un numéro à 4 chiffres est ignoré ; sans dossier `issues/`, l'écran 1 le dit (« aucun dossier issues/ dans ce projet ») au lieu de planter. Le contrôle des règles (`check_project_rules.py`) reste seul juge de la conformité : la console n'affiche aucun écart.
9. **Souris** : un clic sur un ticket l'ouvre, un clic sur un fichier le montre, la molette fait défiler (comportement ordinaire de Textual).
10. **Taille du terminal** : les trois colonnes se partagent la largeur à parts égales ; sous 80 colonnes, les titres sont simplement plus courts. L'écran 2 donne environ un quart de la largeur à la liste des fichiers (au moins 20 colonnes).
11. **Hors de cette issue** : créer, modifier, déplacer ou commenter un ticket depuis la console ; chercher dans le contenu des fichiers ; dessiner les schémas Mermaid ou afficher les images ; voir les tickets des autres branches ou d'une forge.

---

## 5. Questions à trancher

Elles portent sur ce que vous verrez et ferez au clavier, que votre demande ne fixe pas. Rien d'autre (développeurs, applications qui passent dans la chaîne, plateforme) n'est concerné : la fonction ne lit que des fichiers du projet, sur le Mac, sans toucher au cluster. Pour l'administrateur, aucune ressource ni commande nouvelle.

### Question 65 — Faire défiler un fichier long dans l'écran du ticket

**Situation.** Dans l'écran 2, ↑↓ choisissent le fichier, comme vous l'avez demandé. Or beaucoup de fichiers dépassent la hauteur de l'écran (un fil `comments.md` courant fait plusieurs écrans ; le `plan.md` d'MCA-204 en fait plus de cent). Il faut une façon de les lire jusqu'au bout au clavier ; la molette de la souris marche dans tous les cas.

**Options.**
- **65.1 — Les touches de page font défiler le contenu, les flèches restent sur les fichiers.** Page précédente / Page suivante, Espace, Début et Fin font défiler la colonne de droite ; ↑↓ changent toujours de fichier, où que l'on soit. *Ce que vous ferez* : aucune bascule à retenir, une touche fait toujours la même chose. *Limite* : on avance d'une page à la fois, pas ligne par ligne. *Coût* : le plus faible. *Réversible* : oui.
- **65.2 — On entre dans le contenu pour le lire.** → (ou Tab) passe dans la colonne de droite, où ↑↓ font défiler ligne par ligne ; ← revient à la liste des fichiers ; Échap revient toujours à l'écran des tickets. *Ce que vous ferez* : un geste de plus, mais une lecture plus fine. *Limite* : ↑↓ ne font pas la même chose selon la colonne active, ce qu'il faut voir à l'écran (la colonne active est encadrée en couleur). *Coût* : faible. *Réversible* : oui.
- **65.3 — Les deux.** Les touches de page marchent partout (65.1) et → permet en plus d'entrer dans le contenu (65.2). *Coût* : faible. *Réversible* : oui.

**Sans réponse** : 65.1 (ce qui va le moins à l'encontre de votre demande : ↑↓ restent sur les fichiers).

**Recommandation : 65.3** — les touches de page suffisent pour feuilleter, et → pour lire ligne par ligne un long plan, sans retirer à ↑↓ leur rôle dans la liste des fichiers.

### Question 66 — Dans quel ordre ranger les tickets d'une colonne

**Situation.** Passé compte 215 tickets, Futur 91 : l'ordre décide de ce que vous voyez sans défiler. Le seul repère de temps dans un ticket est son numéro (attribué à la création) ; la date de fermeture ou de dernière activité n'existe que dans l'historique de git.

**Options.**
- **66.1 — Du plus récent au plus ancien, par numéro.** MCA-319 en haut de Futur, MCA-315 en haut de Passé. *Ce que vous verrez* : les tickets créés récemment d'abord ; un vieux ticket fermé hier reste loin dans Passé. *Coût* : nul (aucune lecture de git). *Réversible* : oui.
- **66.2 — Par dernière activité, d'après git.** Le ticket dont un fichier a changé le plus récemment est en haut (dans Passé : le dernier fermé). *Ce que vous verrez* : ce qui vient de bouger, d'abord. *Limite* : une lecture de l'historique de git à chaque ouverture (de l'ordre d'une seconde, à mesurer) ; un ticket pas encore commité n'a pas de date (il irait en haut) ; sans git, repli sur le numéro. *Coût* : moyen. *Réversible* : oui.
- **66.3 — Du plus ancien au plus récent, par numéro.** MCA-8 en haut de Futur. *Ce que vous verrez* : les plus vieux sujets d'abord ; les nouveaux tout en bas. *Coût* : nul. *Réversible* : oui.

**Sans réponse** : 66.1.

**Recommandation : 66.1** — simple, instantané, et le numéro suit déjà l'ordre de création ; 66.2 pourra venir plus tard si l'ordre de fermeture vous manque.

### Question 67 — Chercher un ticket

**Situation.** Avec 215 tickets dans Passé, retrouver un ticket précis demande de défiler longtemps. L'écran « Toutes les commandes » a déjà un filtre : `/`, on tape quelques lettres, la liste se réduit ; Échap efface d'abord le filtre, puis revient.

**Options.**
- **67.1 — Pas de recherche dans cette issue.** Exactement ce que vous avez demandé ; la recherche, si elle manque, fera l'objet d'une autre issue. *Ce que vous ferez* : défiler (Début / Fin et Page suivante aident). *Coût* : nul. *Réversible* : oui.
- **67.2 — `/` filtre les trois colonnes à la fois, comme dans « Toutes les commandes ».** Le texte tapé est cherché dans le numéro (`319` ou `MCA-319`), le titre et les étiquettes ; les nombres des titres de colonnes deviennent « 3 sur 215 » ; Échap efface d'abord le filtre, puis revient à l'accueil. *Ce que vous ferez* : `/` puis quelques lettres. *Limite* : ne cherche pas dans le contenu des fichiers. *Coût* : faible (le modèle existe déjà dans la console). *Réversible* : oui.

**Sans réponse** : 67.1 (on s'en tient à la demande).

**Recommandation : 67.2** — pour un coût faible, c'est ce qui rend Passé utilisable, et le geste est déjà celui de « Toutes les commandes ».

---

## 6. Ce qui sera à faire (aperçu, détaillé dans le plan après vos réponses)

- **Noyau, en Python standard** (testable sans Textual) : un nouveau module `code/mca/console/tickets.py` qui lit `issues/` (les trois temps, le numéro, le titre sans guillemets, les étiquettes, la liste ordonnée des fichiers) et prépare le contenu d'un fichier (en-tête de `issue.md` mis en forme, texte, binaire, trop long). Ses tests : `code/tests/test_console_tickets.py` (ajouté à `MODULES_PYTHON` dans `bin/check_all.sh`), dont un qui lit **tous** les vrais tickets du dépôt et compare titres et étiquettes avec ceux de `check_project_rules.lire_en_tete`.
- **Accueil** : la clé `tickets` dans `GESTES` et `TOUJOURS`, son libellé dans `libelle_accueil` (`plateforme.py`), son ouverture dans `AccueilScreen.on_list_view_selected`.
- **Écrans** (`ui/ecrans.py`, styles dans `ui/console.tcss`) : `TicketsScreen` (trois colonnes) et `TicketScreen` (fichiers et contenu), héritant d'`EcranRetour` ; textes d'aide `TEXTE_AIDE_TICKETS` et `TEXTE_AIDE_TICKET`. Tout nom de Textual qui ne figure pas dans `api-textual.md` y est ajouté par son générateur (fichier lu par le code : contrôle complet).
- **Tests d'écran** dans `code/tests/test_console_ui.py`, sur une racine jetable contenant de faux tickets dans les trois temps.
- **Documentation** : paragraphe de la console dans `docs/manuals/commands/all-commands.md` (lu par le code : contrôle complet) et dans `docs/architecture/overview.md`.

---

## 7. Tâches bloquées et tâches qui peuvent avancer

- **Bloqués par les questions 65 à 67** : le plan détaillé (`plan.md`) et la consigne pour l'agent qui l'exécutera.
- **Peut avancer sans elles** : rien d'autre dans cette issue ; aucune autre issue n'en dépend.

---

## 8. Décisions de l'utilisateur (31/10/2026)

Réponse : *« OK pour tes recommandations »*.

- **Question 65 → 65.3** : Page précédente, Page suivante, Espace, Début et Fin font défiler le contenu, où que soit le focus ; → entre dans le contenu (↑↓ y défilent ligne par ligne), ← revient à la liste des fichiers ; Échap revient toujours à l'écran des tickets.
- **Question 66 → 66.1** : dans chaque colonne, du plus récent au plus ancien, par numéro décroissant.
- **Question 67 → 67.2** : `/` filtre les trois colonnes à la fois (numéro, titre, étiquettes) ; titres de colonnes « Passé (3 sur 215) » ; Échap efface d'abord le filtre, puis revient à l'accueil.
- **Lecture des flèches** (§1) et **choix de l'agent** (§4) : acceptés tels quels.

Le plan d'exécution est dans `plan.md`.
