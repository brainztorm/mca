# Plan d'exécution : voir les tickets dans la console

Ce plan s'adresse à l'agent qui réalisera MCA-319 (Claude Sonnet 5.5). Il suppose `design.md` lu en entier, en particulier §4 (choix
de réalisation) et §8 (décisions de l'utilisateur). Tout ce qui est écrit ici a été vérifié dans le code le 31/10/2026 (Textual 8.2.8,
`main` à `5340512` et suivants) ; les mesures citées ont été faites avec `.local/venv-console/bin/python`.

**Règle d'or** : faire exactement ce qui est écrit, rien de plus (pas de refonte, pas d'amélioration voisine). Un écart nécessaire
(le plan se trompe, un test existant ne peut pas passer sans être affaibli) : l'écrire dans le fil (`comments.md`), s'arrêter et
rendre la main à l'utilisateur avec une question numérotée. **Ne jamais affaiblir ni supprimer un test existant pour le faire passer.**

---

## 0. Avant de commencer

### 0.1 À lire (dans cet ordre)
1. `AGENTS.md` (règles permanentes), `PROJECT_RULES.md` §4 (issues, fil, commits), `.claude/rules/checks-and-tests.md`,
   `.claude/rules/docs-read-by-code.md`.
2. Skills : `.claude/skills/issue-workflow/SKILL.md`, `.claude/skills/commit-and-push/SKILL.md`, `.claude/skills/doc-check/SKILL.md`.
3. MCA-319 : `issue.md`, `design.md`, ce `plan.md`, `comments.md`.
4. Code à connaître avant d'écrire une ligne :
   - `code/mca/console/plateforme.py` : `GESTES`, `TOUJOURS`, `gestes_actifs`, `libelle_accueil`, `besoin_demarrage` ;
   - `code/mca/console/ui/ecrans.py` : en-tête (imports, textes d'aide `TEXTE_AIDE_*`), `ZoneTexte`, `EcranRetour`, `AccueilScreen`
     (`compose`, `on_list_view_selected`), `CommandesScreen` (filtre `/`, Échap, reconstruction de la liste), `ManuelScreen` (Markdown
     dans un `VerticalScroll`), `HistoriqueScreen` ;
   - `code/mca/console/ui/console.tcss` (styles des listes : `ListView > ListItem.-highlight` et `ListView:focus > …`) ;
   - `code/mca/console/ui/app.py` (`ConsoleApp`, `self.racine`) ;
   - `code/mca/console/tools/generer_api_textual.py` (liste `GROUPES`) et `code/mca/console/api-textual.md` (généré) ;
   - `code/tests/test_console_plateforme.py` (`GestesTests`) ;
   - `code/tests/test_console_ui.py` : `BaseEcran` (méthodes `app`, `app_sur`, `racine_factice`, `attendre`, `ouvrir_entree`,
     `verifier_aide_au_meme_endroit`), `TestAccueil`, `ACTIFS_PAR_ETAT`, `TestAccueilPlateforme`, `TestMemesTouchesPartout`, et à la fin
     `test_ui_n_importe_que_l_api_documentee`, `test_ui_n_utilise_que_des_attributs_documentes` ;
   - `code/mca/tools/check_project_rules.py` : `lire_en_tete`, `valeur_yaml` (format de l'en-tête de `issue.md`).

### 0.2 État de départ
```bash
cd /Users/fire/code/projects/arm/mca
git fetch --all --prune
git switch mca-319-console-tickets   # la branche de l'issue existe déjà sur origin (créée le 31/10/2026)
git status --short            # doit être vide
git pull --ff-only            # branche à jour
bin/console_mca.sh --verifier; echo "EXIT=$?"     # environnement de la console : EXIT=0 (sinon, les tests d'écran sont SAUTÉS : s'arrêter et le dire)
bin/check_all.sh > /tmp/check.log 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran " /tmp/check.log
```
Le contrôle complet doit être vert **avant** tout changement ; s'il ne l'est pas, ne rien modifier : le noter dans le fil et rendre la main.

### 0.3 Interdits pour cette issue
- Aucune action sur le cluster, aucun script de plateforme (`bin/platform_mca.sh`, Day-0…), aucun sous-agent ni workflow.
- **🛑 Chaque agent travaille sur sa propre branche, jamais sur `main`** (règle absolue, MCA-323 ; 1 issue = 1 branche, MCA-317) :
  **tout** le travail d'MCA-319, du commit A1 au commit D2, se fait sur la branche **`mca-319-console-tickets`** (déjà créée et poussée
  depuis `main`). Aucun commit sur `main`. Seule exception de la règle : l'ajout d'une nouvelle règle, sans objet ici.
- **Jamais de fusion** dans `main` (`git merge`) : seul l'utilisateur la décide, une fois l'issue prouvée. Jamais `--force`,
  `reset --hard`, `rebase`, `stash`, ni de worktree.
- Ne jamais éditer `code/mca/console/api-textual.md` à la main (il est **généré**, §7).
- La console ne doit **jamais écrire** dans `issues/` : le nouveau module ne fait que lire.

---

## 1. Ce qui est décidé (résumé)

| Où | Touche ou geste | Effet |
|---|---|---|
| Accueil | entrée « Tickets » (toujours active, entre « Toutes les commandes » et « Quitter ») | ouvre l'écran des tickets ; aucun relevé de la plateforme, aucun démarrage |
| Écran des tickets | ↑ ↓ | ticket précédent / suivant dans la colonne active |
| | ← → | colonne voisine, **même rang** (ou dernier ticket si elle est plus courte) ; une colonne sans ticket est sautée ; au bord : rien |
| | Entrée, ou clic sur un ticket | ouvre l'écran du ticket |
| | `/` | place le curseur dans le filtre ; le texte filtre les trois colonnes à la fois (numéro, titre, étiquettes) |
| | Entrée dans le filtre | revient à la colonne active |
| | Échap | 1) dans le filtre : l'efface et revient à la colonne ; 2) sinon, si un filtre est posé : l'efface ; 3) sinon : retour à l'accueil |
| | q, Ctrl+Q | quitter (comme partout ; dans le filtre, q est une lettre) |
| Écran du ticket | ↑ ↓ (liste des fichiers active) | fichier précédent / suivant ; le contenu suit |
| | Page précédente, Page suivante, Espace, Début, Fin | font défiler le **contenu**, quelle que soit la colonne active |
| | → (liste des fichiers active) | la colonne du contenu devient active : ↑ ↓ y défilent ligne par ligne |
| | ← (contenu actif) | la liste des fichiers redevient active |
| | Échap | retour à l'écran des tickets, curseur sur le même ticket |
| | q, Ctrl+Q | quitter |

Affichage : colonnes **Passé** (gauche), **Présent** (milieu), **Futur** (droite), titrées « Passé (215) », ou « Passé (3 sur 215) »
avec un filtre ; tickets par **numéro décroissant** ; une ligne = repère, `MCA-n`, titre coupé par « … ». Un seul ticket surligné à
l'écran (celui de la colonne active). Curseur à l'ouverture : premier ticket de Présent, sinon Futur, sinon Passé. Tickets relus à
chaque affichage de l'écran (ouverture et retour de l'écran du ticket).

---

## 2. Étapes et commits (dans cet ordre)

| Étape | Contenu | Contrôle avant commit | Message de commit (≤ 72 caractères) |
|---|---|---|---|
| A1 | Fil : citer l'accord de l'utilisateur mot pour mot (le texte qu'il t'a donné) | `python3 code/mca/tools/check_project_rules.py` = 0 | `MCA-319 : accord de l'utilisateur pour exécuter le plan` |
| A2 | `git mv issues/future/0319 issues/present/0319`, **rien d'autre** | idem | `MCA-319 : issue déplacée de future/ à present/` |
| A3 | Étiquette `in progress` ajoutée dans `issue.md` (`labels: [enhancement, in progress]`) | idem | `MCA-319 : étiquette in progress` |
| B | Noyau `tickets.py`, ses tests, ajout à `MODULES_PYTHON` (§3, §8.1) | `bin/check_all.sh` complet vert | `MCA-319 : lecteur de tickets de la console, testé` |
| C | Accueil, deux écrans, styles, générateur et fiche Textual, tests d'écran, documentation, fil (§4 à §9) | `bin/check_all.sh` complet vert | `MCA-319 : écran des tickets dans la console, trois colonnes` |
| D1 | Fil : preuves ; cases d'« Attendu » cochées ; étiquette `in progress` retirée | `check_project_rules.py` = 0 | `MCA-319 : cases cochées, preuves au fil` |
| D2 | `git mv issues/present/0319 issues/past/0319`, rien d'autre (seulement si **toutes** les cases sont cochées) | idem | `MCA-319 : issue déplacée de present/ à past/` |

- Chaque commit est **poussé aussitôt** (`git push`, sur la branche courante), puis : `git status --short` vide et `git log @{u}..` vide.
  Avant chaque commit, `git branch --show-current` doit rendre `mca-319-console-tickets`.
- Push refusé (la branche distante a bougé) : **s'arrêter et demander** à l'utilisateur ; ni `pull`, ni `merge`, ni `rebase` de soi-même.
- Ligne d'attribution à la fin de chaque message de commit (celle que ton environnement demande).
- **Ne jamais enchaîner « contrôle | tail && git commit »** : lancer le contrôle, lire son code de sortie, ne commiter que s'il vaut 0.
- Garde-fou des 72 caractères : voir `.claude/skills/commit-and-push/SKILL.md`.
- Pendant le travail : `bin/check_all.sh --cible` après chaque modification (il ne remplace jamais le contrôle complet avant commit).
- Les commits A1, A3, D1 et D2 ne touchent que l'issue : **aucun** `bin/check_all.sh` (documentation seule, `AGENTS.md` §3) ; le contrôle
  des règles du projet, lui, est rapide et obligatoire.

---

## 3. Le noyau : `code/mca/console/tickets.py` (nouveau)

Python standard uniquement (aucun import de Textual ni de Rich), comme les autres modules du noyau. Docstring de module en français,
qui cite MCA-319 et dit « lecture seule : ce module n'écrit jamais rien ». Style : celui de `plateforme.py` (noms français, docstrings
courtes, commentaires en fin de ligne seulement quand ils apportent quelque chose).

### 3.1 Constantes
| Nom | Valeur | Rôle |
|---|---|---|
| `TEMPS` | `("past", "present", "future")` | ordre des colonnes, de gauche à droite |
| `NOMS_TEMPS` | `{"past": "Passé", "present": "Présent", "future": "Futur"}` | titres des colonnes et en-tête de l'écran du ticket |
| `ORDRE_CURSEUR` | `("present", "future", "past")` | colonne du curseur à l'ouverture (la première qui a un ticket) |
| `REPERES` | `(("in progress", "●"), ("question", "?"), ("wontfix", "✗"), ("duplicate", "="))` | repère d'une ligne ; **le premier trouvé dans cet ordre** l'emporte |
| `LEGENDE` | `"? question · ● en cours · ✗ abandonné · = doublon"` | ligne de titre de l'écran des tickets |
| `ORDRE_FICHIERS` | `("issue.md", "comments.md", "research.md", "design.md", "plan.md")` | ces fichiers d'abord, dans cet ordre ; les autres ensuite, par ordre alphabétique |
| `LIMITE_MARKDOWN` | `200 * 1024` (octets) | au-delà, un `.md` est montré en texte brut |
| `TITRE_ILLISIBLE` | `"(titre illisible)"` | titre d'un ticket sans en-tête lisible ou sans `issue.md` |

### 3.2 Types
- `Ticket` : `dataclasses.dataclass(frozen=True)` avec `numero: int`, `temps: str`, `dossier: str` (chemin absolu du dossier),
  `titre: str`, `etiquettes: tuple`, `fichiers: tuple` (chemins relatifs au dossier, séparateur `/`, dans l'ordre d'affichage) ;
  propriété `ident` → `f"MCA-{self.numero}"` (**jamais** de zéro de tête : `MCA-319`, pas `MCA-0319`).
- `Contenu` : `dataclasses.dataclass(frozen=True)` avec `genre: str` (`"markdown"`, `"texte"`, `"binaire"` ou `"erreur"`) et `texte: str`.

### 3.3 Fonctions (toutes pures sauf la lecture de fichiers)
1. `lire_en_tete(texte) -> (titre, etiquettes, corps)` : même lecture que `check_project_rules.lire_en_tete` pour un fichier conforme.
   - Première ligne exactement `---` et une autre ligne `---` plus loin ; sinon `(None, (), texte)`.
   - Entre les deux : ligne `title: valeur` → valeur sans espaces autour ; si elle est entourée de la même paire de guillemets (`"` ou
     `'`, longueur ≥ 2), on retire ces deux guillemets (et rien d'autre : pas de déséchappement, comme `valeur_yaml`) ; valeur vide → `None`.
   - Ligne `labels: [a, b]` → tuple des éléments séparés par des virgules, chacun sans espaces autour et sans guillemets autour ; éléments
     vides ignorés ; `labels: []` → `()`. Valeur qui n'est pas entre crochets → `()`.
   - Toute autre ligne de l'en-tête est ignorée (la console n'est pas juge de la conformité).
   - `corps` = tout ce qui suit la seconde ligne `---`.
2. `lister_fichiers(dossier) -> tuple` : `os.walk` ; ignorer tout dossier ou fichier dont le nom commence par `.` (`.DS_Store` de macOS)
   et tout dossier `__pycache__` ; chemins relatifs avec `/` ; tri : clé
   `(ORDRE_FICHIERS.index(rel) if rel in ORDRE_FICHIERS else len(ORDRE_FICHIERS), rel.casefold())`.
3. `lire_tickets(racine) -> dict | None` : `None` si `os.path.join(racine, "issues")` n'est pas un dossier. Sinon
   `{temps: [Ticket, …] for temps in TEMPS}` ; un temps absent → liste vide ; dans chaque temps, seuls les **dossiers** dont le nom
   correspond à `^\d{4}$` et diffère de `0000` (tout le reste est ignoré, y compris les fichiers) ; titre et étiquettes lus dans `issue.md`
   (`encoding="utf-8"`, `errors="replace"`) ; `issue.md` absent ou illisible (`OSError`) → `TITRE_ILLISIBLE`, `()` ; titre `None` →
   `TITRE_ILLISIBLE`. Tri de chaque liste par `numero` **décroissant**.
4. `repere(ticket) -> str` : le caractère du premier couple de `REPERES` dont l'étiquette est dans `ticket.etiquettes`, sinon `" "`.
5. `ligne(ticket) -> str` : `f"{repere(ticket)} {ticket.ident} {ticket.titre}"`.
6. `correspond(ticket, filtre) -> bool` : filtre vide ou blanc → `True` ; sinon chaque mot de `filtre.lower().split()` doit figurer dans
   `f"{ticket.ident} {ticket.numero} {ticket.titre} {' '.join(ticket.etiquettes)}".lower()` (même règle que `CommandesScreen.correspond`).
7. `titre_colonne(temps, montres, total, filtre) -> str` : `"Passé (215)"` sans filtre, `"Passé (3 sur 215)"` avec un filtre non blanc.
8. `cases(markdown) -> str` : hors des blocs de code délimités (une ligne qui commence, après au plus 3 espaces, par ` ``` ` ou `~~~`
   ouvre ou ferme un bloc), remplace en tête d'élément de liste `[ ]` par `☐` et `[x]` / `[X]` par `☑`. Motif conseillé, ligne par
   ligne : `^(\s*(?:[-*+]|\d+[.)])\s+)\[([ xX])\](?=\s|$)`. Rien d'autre n'est modifié. (Raison : Textual 8.2.8 affiche les cases en
   texte brut « • [ ] … », mesuré le 31/10/2026.)
9. `taille_lisible(octets) -> str` : `< 1024` → `"512 octets"` ; `< 1024 * 1024` → `"42 Ko"` (arrondi, au moins `1 Ko`) ; sinon
   `"1,2 Mo"` (une décimale, virgule française).
10. `contenu(ticket, rel) -> Contenu` : lit `os.path.join(ticket.dossier, rel)` en **binaire** (`"rb"`).
    - `OSError` → `Contenu("erreur", f"Lecture impossible : {erreur}")`.
    - Octet nul dans les données, ou décodage UTF-8 impossible → `Contenu("binaire", f"Fichier binaire ({EXT}), {taille} : à ouvrir hors
      de la console.")` avec `EXT` = extension en majuscules sans le point (`PNG`), ou `sans extension`.
    - `rel` finit par `.md` et dépasse `LIMITE_MARKDOWN` → `Contenu("texte", f"Fichier de {taille}, trop long pour la mise en forme (au-delà
      de 200 Ko) : affiché en texte brut.\n\n" + texte)`.
    - `rel == "issue.md"` → `lire_en_tete` ; en-tête lisible : `Contenu("markdown", cases(f"# {titre}\n\nÉtiquettes : {liste}\n\n" +
      corps.lstrip("\n")))` avec `liste` = étiquettes séparées par `", "` ou `aucune` ; en-tête illisible : le texte entier, comme un `.md`.
    - Autre `.md` → `Contenu("markdown", cases(texte))`.
    - Tout autre fichier texte → `Contenu("texte", texte)` (jamais interprété).

### 3.4 Lecture seule
Aucun `open` en écriture, aucun `os.remove`, `os.rename`, `os.makedirs`, `shutil`, `subprocess`. Un test le vérifie (§8.1).

---

## 4. L'accueil

Dans `code/mca/console/plateforme.py` :
- `GESTES` : insérer `"tickets"` **entre** `"commandes"` et `"quitter"`.
- `TOUJOURS = ("tests", "commandes", "tickets", "quitter")` : `"tests"` **reste en premier** (l'accueil s'en sert pour séparer le groupe :
  `classes="debut-groupe" if cle == plateforme.TOUJOURS[0]` dans `AccueilScreen.compose`).
- `libelle_accueil` : ajouter `"tickets": ("Tickets", "les tickets du passé, du présent et du futur, en lecture seule"),`.
- Ne pas toucher à `besoin_demarrage`, `COMMANDE_DU_GESTE`, `AVEC_CLUSTER` : « Tickets » n'a besoin d'aucun cluster et ne lance rien.

Dans `code/mca/console/ui/ecrans.py`, `AccueilScreen.on_list_view_selected` : `elif cle == "tickets": self.app.push_screen(TicketsScreen())`
(à côté de `commandes` et `tests`).

---

## 5. Les deux écrans (`code/mca/console/ui/ecrans.py`)

Placer une nouvelle section `# ---…--- Tickets (MCA-319)` après la section « Historique » (avant « Lancement d'un geste de l'accueil »).
Ajouter `import tickets` **à plat** dans le bloc d'imports du noyau (ordre alphabétique : après `import scenario`). **Jamais**
`from tickets import …` : le test `test_ui_n_importe_que_l_api_documentee` n'accepte de `from … import` que pour une liste fermée de modules.
Mettre à jour la docstring du module (première ligne : liste des écrans) pour citer Tickets et Ticket.

Textes d'aide, à côté des autres `TEXTE_AIDE_*` :
```
TEXTE_AIDE_TICKETS = ("↑↓ choisir · ←→ changer de colonne · Entrée ouvrir le ticket · / filtrer · Échap efface le filtre, puis retour · "
                      "q ou Ctrl+Q quitter")
TEXTE_AIDE_TICKET = ("↑↓ choisir le fichier · PgUp PgDn Espace Début Fin défiler · → lire le contenu (↑↓ y défilent), ← revenir aux fichiers · "
                     "Échap retour · q ou Ctrl+Q quitter")
MESSAGE_SANS_ISSUES = "Aucun dossier issues/ dans ce projet : aucun ticket à montrer."
```
(Les deux aides doivent contenir « Échap » et « Ctrl+Q » : `verifier_aide_au_meme_endroit` le contrôle.)

### 5.1 Éléments de liste
- `EntreeTicket(ListItem)` : `__init__(self, ticket)` → `super().__init__(Label(tickets.ligne(ticket), markup=False), classes=…)` puis
  `self.ticket = ticket`. Classe CSS selon le repère : `ticket-en-cours` (●), `ticket-question` (?), `ticket-ferme` (✗ ou =), aucune sinon.
  `markup=False` est **obligatoire** : des titres contiennent `[` et `]`.
- `EntreeFichier(ListItem)` : `Label(rel, markup=False)`, `self.rel = rel`.
- Ligne vide d'une colonne : `ListItem(Label(texte, markup=False), classes="vide", disabled=True)` avec `texte` = `"aucun ticket"`, ou
  `"aucun ticket ne correspond au filtre"` si un filtre est posé.

### 5.2 `TicketsScreen(EcranRetour)` — les trois colonnes
**Composition** (`compose`) :
1. `ZoneTexte(f"Tickets — lecture seule · {tickets.LEGENDE}", classes="titre")`
2. `Input(placeholder="/ pour filtrer (numéro, titre ou étiquette)", id="filtre-tickets")`
3. `Horizontal(id="colonnes")` contenant, pour chaque `temps` de `tickets.TEMPS`, un `Vertical(id=f"colonne-{temps}")` qui contient un
   `ListView(id=f"liste-{temps}")` **vide**. Ces trois listes sont créées une fois et ne sont jamais retirées : on les vide et on les
   remplit (§ « Reconstruction »). Le titre de colonne est le `border_title` du `Vertical` (le style lui donne une bordure, §6).
4. `ZoneTexte("", id="message", classes="message")`, `ZoneTexte(TEXTE_AIDE_TICKETS, id="aide")`, `Footer(show_command_palette=False)`.

**État** (`__init__`) : `self.donnees = None` (résultat de `tickets.lire_tickets`), `self.filtre = ""`, `self.active = None` (temps de la
colonne active), `self.ouvert = None` (numéro du ticket ouvert dans l'écran du ticket), `self.focus_a_la_liste = False`,
`self.verrou = asyncio.Lock()` (import `asyncio` de la bibliothèque standard), `self.montres = {temps: [] for temps in tickets.TEMPS}`.

**Liaisons** :
```
BINDINGS = [Binding("left", "colonne(-1)", "Colonne précédente", show=False, priority=True),
            Binding("right", "colonne(1)", "Colonne suivante", show=False, priority=True),
            Binding("slash", "filtrer", "Filtrer")]
```
`priority=True` est **nécessaire** : sans lui, ← et → sont pris par la liste (le `ListView` hérite des liaisons de défilement
`left`/`right` de `ScrollableContainer`, vérifié). Pour ne pas casser la saisie du filtre, définir :
```
def check_action(self, action, parameters):
    if action == "colonne" and self.query_one("#filtre-tickets", Input).has_focus:
        return False          # la touche va alors au champ de saisie (vérifié : le curseur du texte se déplace)
    return True
```

**Affichage et rechargement** : `async def on_screen_resume(self)` (appelé à la **première** ouverture aussi, vérifié) :
`self.donnees = tickets.lire_tickets(self.app.racine)` puis `await self.reconstruire(garder=self.ouvert)`. Message `MESSAGE_SANS_ISSUES`
dans `#message` si `self.donnees is None` (sinon message vide).

**Reconstruction** `async def reconstruire(self, garder=None, focaliser=True)`, entièrement sous `async with self.verrou:` (deux
reconstructions qui se chevauchent dupliqueraient les lignes) :
1. Pour chaque temps : `tous = (self.donnees or {}).get(temps, [])`, `montres = [t for t in tous if tickets.correspond(t, self.filtre)]` ;
   `self.montres[temps] = montres` ; `liste = self.query_one(f"#liste-{temps}", ListView)` ; `await liste.clear()` ;
   `await liste.extend([EntreeTicket(t) for t in montres] or [ligne vide])` ;
   `self.query_one(f"#colonne-{temps}").border_title = tickets.titre_colonne(temps, len(montres), len(tous), self.filtre)`.
2. Choisir la colonne et le rang :
   - si `garder` est un numéro montré : sa colonne et son rang ;
   - sinon, si `self.active` a des tickets montrés : cette colonne, rang 0 ;
   - sinon : la première colonne de `tickets.ORDRE_CURSEUR` qui a des tickets montrés, rang 0 ;
   - aucune : `self.active = None`, rien n'est focalisé (le message ou les lignes « aucun ticket » suffisent).
3. `liste.index = rang` sur la colonne choisie ; `self.active = temps`. Les autres listes : `index = None` (elles ne doivent rien surligner).
4. Focus : sur la liste choisie si `focaliser` est vrai **et** que le champ de filtre n'a pas le focus, ou si `self.focus_a_la_liste`
   est vrai (le remettre à faux). Pendant la frappe dans le filtre, le focus **reste** dans le champ.
5. Vérifier, au besoin avec `call_after_refresh`, que l'index posé tient après le montage (un test le contrôle, §8.2).

**Colonne voisine** `def action_colonne(self, sens: int)` : colonne de départ = celle dont la liste a le focus, sinon `self.active` ;
parcourir `tickets.TEMPS` dans le sens `sens` à partir d'elle ; la première colonne avec des tickets montrés est la cible ; aucune → ne
rien faire. Rang = index de la liste de départ (0 si `None`), borné à `len(montres_cible) - 1`. Poser `index = None` sur la liste de
départ, `index = rang` sur la cible, la focaliser, `self.active = cible`.

**Ouvrir** `def on_list_view_selected(self, event)` : ignorer si `event.item` n'est pas un `EntreeTicket` ou si `self.app.screen is not self`
(jamais deux ouvertures) ; `self.ouvert = event.item.ticket.numero`, `self.active = event.item.ticket.temps` ;
`self.app.push_screen(TicketScreen(event.item.ticket))`. Un clic de souris sur une ligne passe par le même évènement.

**Filtre** (modèle : `CommandesScreen`) :
- `action_filtrer` : focus sur `#filtre-tickets`.
- `async def on_input_changed(self, event)` : ignorer si `event.input.id != "filtre-tickets"` ou si la valeur n'a pas changé ;
  `self.filtre = event.value` ; `await self.reconstruire(garder=None)`.
- `on_input_submitted` : focus sur la liste de `self.active` (si `self.active` n'est pas `None`).
- `action_retour` (remplace celle d'`EcranRetour`) : champ focalisé → `self.focus_a_la_liste = True`, vider le champ (`value = ""`) et,
  si le filtre était déjà vide, focaliser tout de suite la liste active ; sinon, si `self.filtre` n'est pas vide → vider le champ
  (la reconstruction suit) ; sinon → `self.app.pop_screen()`.

### 5.3 `TicketScreen(EcranRetour)` — un ticket
**Composition** :
1. `ZoneTexte(f"{ticket.ident} — {ticket.titre}", classes="titre")`
2. `ZoneTexte(f"{tickets.NOMS_TEMPS[ticket.temps]} · {', '.join(ticket.etiquettes) or 'sans étiquette'}", id="ticket-infos")`
3. `Horizontal(id="ticket-corps")` contenant `ListView(*[EntreeFichier(r) for r in ticket.fichiers] or [ligne vide « aucun fichier »],
   id="fichiers")` puis `VerticalScroll(id="ticket-defilement")` contenant `Markdown("", id="ticket-markdown")` et
   `ZoneTexte("", id="ticket-texte")` (un seul des deux est affiché à la fois, par `display`).
4. `ZoneTexte(TEXTE_AIDE_TICKET, id="aide")`, `Footer(show_command_palette=False)`.

**État** : `self.ticket`, `self.fichier_affiche = None`, `self.genre_affiche = None` (lus par les tests).

**Liaisons** (toutes `show=False, priority=True`) :
```
Binding("pageup", "defiler('haut')", …), Binding("pagedown", "defiler('bas')", …), Binding("space", "defiler('bas')", …),
Binding("home", "defiler('debut')", …), Binding("end", "defiler('fin')", …),
Binding("right", "lire_contenu", …), Binding("left", "revenir_fichiers", …)
```
`priority=True` parce que la liste et la zone de défilement ont leurs propres liaisons pour ces touches (vérifié). `check_action` :
`lire_contenu` seulement si `#fichiers` a le focus ; `revenir_fichiers` seulement si `#ticket-defilement` a le focus ; sinon `False`.

**Actions** :
- `on_mount` : focus sur `#fichiers` ; si la liste a des fichiers, `index = 0` (`issue.md`) ; le surlignage déclenche l'affichage.
- `on_list_view_highlighted(event)` : si `event.item` est un `EntreeFichier` → `self.afficher(event.item.rel)`.
- `afficher` est un travail asynchrone exclusif : `@work(exclusive=True, group="ticket-contenu")` sur `async def afficher(self, rel)` ;
  passer vite d'un fichier à l'autre annule le rendu précédent. Déroulé : `border_title` de `#ticket-defilement` =
  `f"{rel} — chargement…"` ; `c = tickets.contenu(self.ticket, rel)` ; si `c.genre == "markdown"` : afficher le Markdown, cacher le texte,
  `await markdown.update(c.texte)` ; sinon : `await markdown.update("")`, cacher le Markdown, afficher le texte (`ZoneTexte.mettre(c.texte)`) ;
  puis `scroll_home(animate=False)` sur `#ticket-defilement`, `border_title = rel`, `self.fichier_affiche = rel`, `self.genre_affiche = c.genre`.
- `action_defiler(sens)` : sur `#ticket-defilement`, `scroll_page_up` (`haut`), `scroll_page_down` (`bas`), `scroll_home` (`debut`),
  `scroll_end` (`fin`), toujours `animate=False`. Le focus ne change pas.
- `action_lire_contenu` : focus sur `#ticket-defilement` (un `VerticalScroll` peut recevoir le focus ; ↑ ↓ y font défiler).
- `action_revenir_fichiers` : focus sur `#fichiers`.
- Échap : `EcranRetour.action_retour` (retour à l'écran des tickets, qui se recharge et replace le curseur grâce à `self.ouvert`).

---

## 6. Styles (`code/mca/console/ui/console.tcss`)

Ajouter une section commentée « Tickets (MCA-319) » ; uniquement des variables du thème (`$primary`, `$accent`, `$success`,
`$warning`, `$text-muted`…), comme le reste du fichier. **Ne pas réutiliser** les identifiants `#gauche`, `#droite`, `#liste` (ils ont
déjà des largeurs fixées pour d'autres écrans). Contenu attendu :
- `#filtre-tickets` : `margin: 0`.
- `#colonnes` : `height: 1fr`. `#colonnes > Vertical` : `width: 1fr`, `border: round $primary`. La colonne active : `border: round $accent`
  (sélecteur `#colonnes > Vertical:focus-within`, vérifié dans Textual 8.2.8).
- `#colonnes ListView` : `height: 1fr`.
- **Un seul surlignage** : `#colonnes ListView > ListItem.-highlight { background: transparent; text-style: none; }` et
  `#colonnes ListView:focus > ListItem.-highlight { background: $accent; text-style: bold; }` (les sélecteurs à identifiant l'emportent
  sur les règles générales des listes, lignes 118 à 128).
- `EntreeTicket Label` : `text-wrap: nowrap; text-overflow: ellipsis;` (vérifié : « ? MCA-319 Console : voir les … » sur 30 colonnes).
- Couleurs des repères : `EntreeTicket.ticket-question Label { color: $warning; }`, `EntreeTicket.ticket-en-cours Label { color: $success; }`,
  `EntreeTicket.ticket-ferme Label { color: $text-muted; }` (la règle existante `ListView > ListItem.-highlight Label { color: $text; }` garde
  la ligne surlignée lisible).
- `ListItem.vide Label` : `color: $text-muted`.
- `#ticket-infos` : `height: auto; padding: 0 1; color: $text-muted;`. `#ticket-corps` : `height: 1fr`.
- `#fichiers` : `width: 25%; min-width: 20; height: 1fr; border: round $primary;` et `#fichiers:focus { border: round $accent; }`.
- `#ticket-defilement` : `width: 1fr; height: 1fr; padding: 0 1; border: round $primary;` et `#ticket-defilement:focus { border: round $accent; }`.
- `#ticket-texte` : `height: auto`.

---

## 7. La fiche des noms Textual (`api-textual.md`)

Les tests `test_ui_n_importe_que_l_api_documentee` et `test_ui_n_utilise_que_des_attributs_documentes` exigent que tout nom de Textual
employé par `ui/` figure dans la fiche. Pour ce plan, il faut **ajouter au générateur** (`code/mca/console/tools/generer_api_textual.py`,
liste `GROUPES`, groupe des widgets ou du défilement, même forme que les entrées voisines) :
- `("Widget.scroll_page_up", "textual.widget:Widget.scroll_page_up")`
- `("Widget.scroll_page_down", "textual.widget:Widget.scroll_page_down")`
- `("Widget.scroll_home", "textual.widget:Widget.scroll_home")`
- `("ListView.clear", "textual.widgets:ListView.clear")`
- `("ListView.extend", "textual.widgets:ListView.extend")`

Puis régénérer : `.local/venv-console/bin/python code/mca/console/tools/generer_api_textual.py` ; `git diff code/mca/console/api-textual.md`
ne doit montrer que ces cinq entrées et la date (vérifier aussi `ABSENTS : 0`). Si le test signale un autre attribut absent, l'ajouter de
la même façon (jamais à la main dans la fiche). `check_action` est une méthode que l'on **définit** : rien à ajouter pour elle.

---

## 8. Les tests

Avant d'écrire chaque test, vérifier qu'il **échoue** sans le code correspondant (piège d'`AGENTS.md` §5 : un assistant nommé `fail`
masque `TestCase.fail()`). Données de test : des tickets **fabriqués** dans un dossier jetable (`tempfile.TemporaryDirectory`, ou
`self.racine_factice()` pour les tests d'écran), jamais les vrais tickets, sauf le test de concordance (§8.1, point 10).

### 8.1 `code/tests/test_console_tickets.py` (nouveau)
En-tête comme `code/tests/test_console_plateforme.py` (docstring, `RACINE`, `sys.path.insert(0, …/code/mca/console)`, `import tickets`).
Pour la concordance, `sys.path.insert(0, …/code/mca/tools)` et `import check_project_rules as cpr` (comme `test_check_project_rules.py`).
Une fonction d'aide `ecrire_ticket(racine, temps, numero, titre=…, labels=…, fichiers=None)` qui crée `issues/<temps>/<numéro sur 4
chiffres>/issue.md` (en-tête `---`, `title:`, `labels:`, `---`, `## Contexte`, `## Attendu`) et les fichiers demandés (`{chemin: octets ou texte}`).

Tests (un par point au moins) :
1. Trois temps lus, chacun trié par numéro décroissant ; `ident` = `MCA-n` sans zéro de tête.
2. Ignorés : dossier `0000`, dossier `12a4`, dossier `123`, fichier posé directement dans un temps ; temps absent → liste vide.
3. `issues/` absent → `None`.
4. Titre entre guillemets doubles et simples dépouillé ; étiquettes `[a, b]`, `[]`, `["in progress"]` ; en-tête absent, sans titre ou
   `issue.md` absent → `TITRE_ILLISIBLE`.
5. `repere` : chaque étiquette, et la priorité quand plusieurs sont posées (`in progress` avant `question`) ; aucune → espace.
6. `lister_fichiers` : ordre `issue.md`, `comments.md`, `research.md`, `design.md`, `plan.md`, puis alphabétique (`review-a.md` avant
   `zeta.txt`) ; sous-dossier (`images/schema.png`) ; `.DS_Store`, `.cache/x` et `__pycache__/y.pyc` absents.
7. `correspond` : `319`, `MCA-319`, `mca-319`, deux mots, une étiquette, casse indifférente, filtre vide ; un mot absent → faux.
8. `titre_colonne` avec et sans filtre ; `taille_lisible` (512 octets, 42 Ko, 1,2 Mo).
9. `contenu` : `issue.md` (titre en `#`, ligne `Étiquettes : a, b` ou `aucune`, plus d'en-tête `---`) ; cases `☐`/`☑` remplacées hors
   bloc de code et **laissées** dans un bloc de code ; `.md` de plus de 200 Ko → `texte` avec la phrase d'avertissement ; `.yaml` → `texte`
   identique au fichier ; octets `\x89PNG\r\n\x1a\n\x00…` dans `schema.png` → `binaire`, texte qui contient `PNG` et la taille ; fichier
   disparu → `erreur`.
10. **Concordance avec les vrais tickets** : pour chaque ticket de `tickets.lire_tickets(RACINE)`, titre et étiquettes égaux à ceux de
    `cpr.lire_en_tete` sur le même `issue.md` (titre absent côté `cpr` ↔ `TITRE_ILLISIBLE`) ; le nombre de tickets de chaque temps égale le
    nombre de dossiers à 4 chiffres du temps.
11. **Lecture seule** : le texte de `tickets.py` ne contient ni `"w"`/`"a"`/`"x"`/`"+"` dans un mode d'`open`, ni `os.remove`, `os.rename`,
    `os.replace`, `os.makedirs`, `os.mkdir`, `shutil`, `subprocess` (analyse par `ast` : appels à `open` dont le mode n'est pas `"rb"` ou
    `"r"`, et noms interdits) ; et une lecture complète (`lire_tickets` puis `contenu` de chaque fichier) laisse le dossier jetable identique
    (liste des chemins, tailles et dates de modification, avant et après).

Puis : ajouter `test_console_tickets` à `MODULES_PYTHON` dans `bin/check_all.sh` (à côté des autres `test_console_*`) ; sinon
`test_lancer_controles` échoue.

### 8.2 `code/tests/test_console_plateforme.py` et `code/tests/test_console_ui.py` (existants)
**Mises à jour obligatoires** (ce ne sont pas des affaiblissements : l'accueil a une entrée de plus) :
- `GestesTests.TOUJOURS` : ajouter `"tickets"`. Dans `test_besoin_de_demarrage_seulement_cluster_arrete_et_geste_qui_agit`, ajouter
  `"tickets"` à la liste des gestes qui n'ont **pas** besoin de démarrage.
- `ACTIFS_PAR_ETAT` : `"tickets"` juste avant `"quitter"` dans **chaque** état ; `test_pendant_le_releve_seuls_tests_commandes_et_quitter_sont_actifs` :
  `["tests", "commandes", "tickets", "quitter"]` (renommer le test en conséquence est permis, pas obligatoire).
- `test_q_quitte_depuis_chaque_ecran` : boucler aussi sur `"tickets"`.
- `TestMemesTouchesPartout.ECRANS` : ajouter `("Tickets", "tickets", None, ecrans.TicketsScreen, ecrans.AccueilScreen)` et
  `("Ticket", "tickets", "enter", ecrans.TicketScreen, ecrans.TicketsScreen)`. Sa méthode `aller` attend `#liste ListItem` : l'élargir pour
  qu'elle attende aussi l'écran des tickets (même intention : la liste est remplie **et** son curseur posé avant la touche suivante), par
  exemple : `#liste ListItem` présent, **ou** `isinstance(app.screen, ecrans.TicketsScreen) and app.screen.active is not None`. Ne pas
  changer ce qu'elle attend pour les autres écrans. Ces deux lignes utilisent le vrai projet (`RACINE`), qui a des tickets dans Présent.

**Nouvelle classe `TestTickets(BaseEcran)`**, sur une racine jetable : `racine = self.racine_factice()` puis des tickets fabriqués (réutiliser
la fonction d'aide de §8.1 en l'important depuis `test_console_tickets`, comme `test_console_ui` importe déjà depuis `test_console_deroule`),
puis `app = self.app_sur(racine)`. Jeu conseillé : Passé 3 tickets, Présent 2 (dont un `in progress`), Futur 4 (dont un `question`, un
avec `comments.md`, `design.md`, `schema.png`, un `plan.md` de 210 Ko et un `.DS_Store`). Toujours attendre avec `self.attendre(pilot, …)`,
jamais de `sleep` fixe. Tests :
1. L'entrée « Tickets » est active dans chaque état de `ACTIFS_PAR_ETAT` ; ouvrir l'écran **n'ajoute aucun relevé** (`len(self.releves)` identique
   avant Entrée et une fois l'écran rempli).
2. Trois colonnes de gauche à droite (`region.x` croissant) : Passé, Présent, Futur ; titres `Passé (3)`, `Présent (2)`, `Futur (4)` ;
   lignes dans l'ordre décroissant ; repères `●` et `?` présents ; une ligne commence par `"  MCA-"` quand le ticket n'a pas de repère.
3. Curseur à l'ouverture : premier ticket de Présent, liste de Présent focalisée ; avec Présent vide (autre jeu) : Futur.
4. ↓ avance dans la colonne ; → va à Futur au **même rang** ; → au bord droit : rien ; ← ← : Passé, rang borné au dernier ticket ;
   une colonne vide est sautée (jeu avec Présent vide : de Passé, → arrive dans Futur).
5. Un seul surlignage : une seule liste a le focus, les autres ont `index` à `None` ; contrôler aussi le rendu
   (`app.screen.get_style_at(x, y)` sur la ligne surlignée de la colonne active : fond différent de celui d'une ligne non surlignée).
6. Entrée ouvre `TicketScreen` sur le bon ticket ; titre `MCA-n — titre` ; ligne d'infos `Futur · question` ; fichiers dans l'ordre de
   §3.3 point 2, sans `.DS_Store` ; `issue.md` affiché d'abord (`fichier_affiche`, `genre_affiche == "markdown"`, le Markdown contient le titre).
7. ↓ affiche `comments.md` ; un `.png` → `genre_affiche == "binaire"` et le texte contient la taille ; le `plan.md` de 210 Ko →
   `genre_affiche == "texte"` et la phrase d'avertissement.
8. Défilement : sur un fichier long, `pagedown` fait croître `scroll_y` de `#ticket-defilement` **sans** changer le focus (toujours
   `#fichiers`) ni le fichier ; `end` puis `home` ; `space` ; → focalise `#ticket-defilement`, ↓ y fait défiler, ← refocalise `#fichiers`.
9. Échap depuis le ticket : retour à `TicketsScreen`, curseur sur le même ticket ; Échap de nouveau : accueil.
10. Filtre : `/` focalise le champ ; taper un mot du titre d'un seul ticket → titres `(0 sur 3)`, `(0 sur 2)`, `(1 sur 4)` et lignes
    « aucun ticket ne correspond au filtre » ; ← et → dans le champ déplacent le curseur du texte (`cursor_position`), pas la colonne ;
    Entrée → focus sur la colonne du ticket trouvé ; Échap (liste focalisée, filtre posé) efface le filtre et reste sur l'écran ; Échap
    encore → accueil ; Échap dans le champ : efface et revient à la liste.
11. Rechargement : pendant que `TicketScreen` est ouvert, créer un nouveau ticket dans la racine jetable ; Échap → il apparaît.
12. Racine sans `issues/` : l'écran s'ouvre, `#message` contient `MESSAGE_SANS_ISSUES`, Échap revient à l'accueil, aucune exception.
13. Lecture seule : empreinte du dossier `issues/` jetable (chemins, tailles, dates) identique avant et après tout un parcours.
14. Clic : `pilot.click` sur une ligne d'une autre colonne ouvre ce ticket.
15. `verifier_aide_au_meme_endroit` sur les deux écrans (déjà couvert par `TestMemesTouchesPartout` si l'agent y ajoute les deux lignes ;
    ne pas le dupliquer).

Tailles : `TAILLE` (110 × 32) ; ajouter un passage en 80 × 24 pour le point 2 (les trois colonnes tiennent, les titres sont coupés par « … »).

---

## 9. La documentation (même commit que le code, étape C)

Suivre `.claude/skills/doc-check/SKILL.md` : `grep -rn "Toutes les commandes\|TOUJOURS\|console" docs/ README.md` et corriger tout ce qui
devient faux. Au minimum :
- `docs/manuals/commands/all-commands.md`, section 10, ligne de la console (`| *(aucun)* | 🟢 | Ouvre la console. **Accueil** …`) : dans la
  liste des entrées, « Tests, Toutes les commandes, Quitter » devient « Tests, Toutes les commandes, Tickets, Quitter » ; ajouter, juste avant
  « **Commandes** : », une phrase **Tickets** (MCA-319) qui décrit le §1 de ce plan (trois colonnes, touches, filtre, écran du ticket, lecture
  seule, relu à chaque ouverture). Cette ligne est une cellule de tableau : **aucun caractère `|`** et aucun retour à la ligne dedans.
  Ce fichier est lu par la console : contrôle complet obligatoire.
- `docs/architecture/overview.md`, paragraphe « Console interactive » : une phrase sur l'entrée Tickets (lecture seule de `issues/`).
- `docs/architecture/inventory.md` : une ligne pour `code/mca/console/tickets.py` (sur le modèle de celle de `plateforme.py`, testé par
  `code/tests/test_console_tickets.py`) et la mention de l'entrée Tickets dans la ligne de la console.
- Aucun document hors des issues ne doit contenir le chemin d'une issue précise (`issues/<temps>/<numéro>`) hors d'un bloc de code :
  citer `MCA-319`.

---

## 10. Pièges connus (vérifiés)

1. **Zéros de tête** : le contrôle des règles refuse `MCA-0…` dans **tout** fichier vivant, code et tests compris. Écrire `MCA-{numero}` avec
   un entier ; dans les tests, des numéros comme `7`, `42`, `319`, et des chaînes `"MCA-42"`, jamais `"MCA-0042"`.
2. **Anciennes références** : le contrôle des règles refuse dans le code et les tests les jetons `T` ou `D` suivis de deux chiffres
   (`T25`, `D12`), `U1` à `U7` et `RF-n`. Ne pas en mettre dans les titres des tickets fabriqués ni ailleurs.
3. **Secrets** : pas de `jeton: …`, `password=…` dans les données de test (motifs refusés par le contrôle des règles et `test_repo_hygiene.sh`).
4. **Imports de `ui/`** : `import tickets` (jamais `from tickets import …`) ; les seuls `from … import` permis viennent de Textual, Rich, la
   bibliothèque standard et une liste fermée de modules du noyau.
5. **Attributs de Textual** : tout attribut lu dans `ui/` doit être documenté dans la fiche (§7) ; le test donne la liste des manquants.
6. **`markup=False`** sur tout `Label` ou `Static` qui affiche un titre ou un nom de fichier.
7. **Liaisons** : ← → ↑ ↓ PgUp PgDn Début Fin sont déjà prises par `ListView` et `VerticalScroll` ; d'où `priority=True` + `check_action`
   (vérifié : `check_action` qui rend `False` laisse la touche au widget focalisé).
8. **Deux reconstructions simultanées** (retour d'écran et frappe dans le filtre) : verrou `asyncio.Lock`.
9. **Rendu Markdown** : 1,3 s pour 151 Ko (mesuré) ; c'est pourquoi `afficher` est un travail exclusif ; les tests ne doivent pas
   utiliser les vrais gros fichiers.
10. **Lancer un module de tests seul** (même dossier courant et même `PYTHONPATH` que `code/mca/tools/lancer_controles.py` : la racine du
    projet, `PYTHONPATH=code/tests`) : `PYTHONPATH=code/tests python3 -m unittest test_console_tickets` et
    `PYTHONPATH=code/tests .local/venv-console/bin/python -m unittest test_console_ui.TestTickets`. Pratique pendant le travail, sans valeur pour un commit.
11. **`sed -i ''`** sur macOS, et vérifier par `git diff` qu'un remplacement a eu lieu ; préférer l'outil d'édition.
12. **Chaque appel Bash est un nouveau shell** (zsh) : refaire le `cd` à chaque fois.
13. **Après `ListView.clear()` puis `extend()`, `index` vaut `None`** (vérifié) : toujours le reposer explicitement.
14. Dans `ecrans.py`, **ne jamais nommer une variable `tickets`** : elle masquerait le module importé (`import tickets`). Écrire
    `donnees`, `montres`, `tous`, `ticket`.
15. Vérifié dans Textual 8.2.8 : `:focus-within` fonctionne (`#colonnes > Vertical:focus-within`) ; `Widget.scroll_page_up`,
    `scroll_page_down`, `scroll_home` existent ; `ListView.clear()` rend un `AwaitRemove` et `extend()` un `AwaitMount` (tous deux à attendre).

---

## 11. Vérifications finales et fil

1. `bin/check_all.sh > /tmp/check.log 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran " /tmp/check.log` : `EXIT=0`,
   `TOUS LES CONTRÔLES SONT VERTS`, et la ligne des tests d'écran **jouée** (pas « SAUTÉS »).
2. Lancer à blanc, sans terminal, l'écran sur le vrai projet dans un script jetable de `/tmp` (avec `App.run_test`, comme les tests) pour
   constater que les 315 tickets environ s'affichent sans erreur et en moins d'une seconde ; noter le temps mesuré dans le fil.
3. Écrire dans `comments.md` une entrée `## AAAA-MM-JJ HH:MM — Claude (Sonnet 5.5, exécution)` : fichiers modifiés et pourquoi, commandes
   lancées → résultats (dernière ligne de `check_all`, nombre de tests), mesures, ce qui n'a **pas** été vérifié (par exemple : l'essai
   dans un vrai terminal, laissé à l'utilisateur).
4. Cocher les cases d'« Attendu » réellement vérifiées, retirer `in progress`, commit D1 ; puis, si toutes les cases sont cochées, commit
   D2 (déplacement seul vers `past/`).
5. Compte rendu à l'utilisateur, en français : fichiers modifiés et raison, ce qui a été vérifié et comment, dernière ligne de
   `check_all`, et l'essai manuel à faire : `git switch mca-319-console-tickets` puis `bin/console_mca.sh` → « Tickets ». Dire que
   la branche `mca-319-console-tickets` est poussée et **attend sa décision de fusion** dans `main` ; ne jamais fusionner soi-même.

## 12. Hors de cette issue
Créer, modifier, déplacer ou commenter un ticket depuis la console ; chercher dans le contenu des fichiers ; dessiner les schémas
Mermaid ou afficher les images ; montrer les tickets d'une autre branche ou d'une forge ; trier par date d'activité (question 66.2,
écartée pour l'instant).
