# Relevé factuel de l'écran de la console MCA (Textual) — pour la migration Go

Base : `code/mca/console/ui/` (`ecrans.py` 2816 l., `app.py` 132 l., `__init__.py` 4 l., `console.tcss` 577 l.).
Versions épinglées (`config/requirements-console.txt:13-27`) : textual 8.2.8, rich 15.0.0, markdown-it-py 4.2.0, mdit-py-plugins 0.6.1, mdurl 0.1.2,
linkify-it-py 2.2.0, platformdirs 4.13.5, Pygments 2.21.0, typing_extensions 4.16.0. Python 3.15 (`api-textual.md:4`).
Les comptes « usages » ci-dessous sont des comptes de LIGNES (`grep -c`, `\bNom\b`), import, docstrings et commentaires compris : ordre de grandeur, pas
un nombre d'instances exact (à vérifier si besoin).

## 1. Écrans, panneaux, widgets composés

AUCUN `ModalScreen` (0 occurrence). Les « panneaux modaux » sont des `Screen` ordinaires empilés par `push_screen(ecran, callback)` et fermés par
`dismiss(resultat)` : le callback reçoit le résultat. Pas de `Header`, pas de `TabbedContent`, `DataTable`, `Tree`, `OptionList`.

| Classe | Hérite de | Rôle | Fichier:ligne | On y arrive depuis |
|---|---|---|---|---|
| ConsoleApp | App | Application ; charge catalogue, manuel, tests ; pousse l'accueil | app.py:16, 65-66 | lancement |
| EcranRetour | Screen | Base de tous les écrans : Échap = retour (pop_screen) | ecrans.py:195 | (base) |
| AccueilScreen | EcranRetour | Écran racine : bandeau, ligne d'état, menu de gestes (ListView), message | ecrans.py:228 | on_mount de l'App (app.py:65-66) |
| ChoixMasterScreen | Screen (pas EcranRetour) | Liste des Mac connectés (LAN) pour choisir le master ; relevé + comparaison en fil | ecrans.py:359 | Accueil, entrée « choisir-master » (ecrans.py:340) |
| PanneauScreen | ChoixOuiNon | Panneau de confirmation d'un geste de l'accueil (texte du noyau défilant + Oui/Non ou Lancer/Annuler) | ecrans.py:2095 | Accueil `ouvrir_panneau` (ecrans.py:345-352) ; ChoixMaster (ecrans.py:424) |
| CommandesScreen | EcranRetour | Catalogue de commandes : filtre, liste groupée par famille, panneau d'infos + manuel | ecrans.py:529 | Accueil « commandes » (ecrans.py:332) |
| PanneauCommande | Vertical (widget composé) | Infos + risque + paragraphe Markdown de la commande sous le curseur | ecrans.py:461 | dans CommandesScreen |
| ManuelScreen | EcranRetour | Paragraphe du manuel en plein écran (Markdown) | ecrans.py:510 | Commandes, touche F1 (ecrans.py:698-701) |
| HistoriqueScreen | EcranRetour | Historique des commandes lancées dans la session (texte défilant) | ecrans.py:2503 | Commandes, touche h (ecrans.py:675) |
| ParametresScreen | EcranRetour | Formulaire de paramètres, un à la fois (ListView ou Input) ; résultat dict ou None | ecrans.py:1940 | Commandes `lancer` (ecrans.py:619) |
| OuiNonScreen | ChoixOuiNon | Confirmation « Lancer ? » d'une commande orange | ecrans.py:2065 | Commandes (ecrans.py:641-642) |
| MotScreen | EcranRetour | Confirmation d'une commande rouge : taper le mot exact (Input) | ecrans.py:2184 | Commandes (ecrans.py:643-644) |
| ChoixOuiNon | EcranRetour | Base à deux choix (o/n, ←→, Entrée), Non surligné d'abord | ecrans.py:2035 | (base) |
| ExecutionScreen | EcranRetour | Exécute UNE commande : ligne haute (risque, commande, chrono, état), journal défilant, question Oui/Non | ecrans.py:2217 | Commandes (ecrans.py:673) ; gestes d'accueil (ecrans.py:2816) ; ChoixMaster (ecrans.py:442) ; TestScreen « quitter » (ecrans.py:1716) ; switch_screen après démarrage préalable (ecrans.py:2377) |
| RecetteScreen | EcranRetour | Page « Tests » : liste des tests (gauche) + détail (droite) | ecrans.py:729 | Accueil « tests » (ecrans.py:334) |
| PresentationScreen | EcranRetour | Présentation d'un test : but, durée, tableau des plateformes, identifiants cliquables, onglets, boutons « Mettre en place » / « En continu » | ecrans.py:768 | Recette Entrée (ecrans.py:762) ; Commandes `ouvrir_test` (ecrans.py:657) |
| TestScreen | EcranRetour | Suivi d'un test : zone haute, carte du chapitre, journal, question, bouton « Quitter le test » | ecrans.py:1082 | PresentationScreen (ecrans.py:944-952) |
| Journal | RichLog | Journal défilant (suivi du bas, compteur « nouveaux ») | ecrans.py:1052 | dans TestScreen et ExecutionScreen |
| TicketsScreen | EcranRetour | Tickets en 3 colonnes Passé/Présent/Futur, filtre, lecture seule | ecrans.py:2547 | Accueil « tickets » (ecrans.py:336) |
| TicketScreen | EcranRetour | Un ticket : liste des fichiers + contenu (Markdown ou texte) | ecrans.py:2685 | TicketsScreen Entrée (ecrans.py:2655) |
| ZoneTexte | Static | Zone de texte brut (`markup=False`), liens cliquables, couleurs d'étiquettes | ecrans.py:125 | partout |
| EntreeMenu, EntreeCommande, EnteteFamille, EntreeTest, EntreeChoix, EntreeTicket, EntreeFichier | ListItem | Lignes de listes (menu 2 colonnes, pastille de risque, en-tête de famille désactivé, etc.) | ecrans.py:212, 446, 456, 714, 1934, 2525, 2535 | listes |
| TraceDeroule | (objet simple) | Mémoire d'un test joué, pour la réimpression du fil à la sortie | ecrans.py:1039 | TestScreen |

Fonctions d'enchaînement : `lancer_geste` (ecrans.py:2803), `ecran_execution_geste` (2776), `ecran_demarrage_prealable` (2796).
Graphe de navigation : Accueil -> {Commandes, Recette, Tickets, ChoixMaster, PanneauScreen (gestes)} ; Commandes -> {Parametres -> OuiNon|Mot ->
Execution | Manuel | Historique | Presentation} ; Recette -> Presentation -> (Execution « démarrage préalable » -> switch) Test ; Test -> Execution (quitter) ;
Tickets -> Ticket. `TestScreen` et `ExecutionScreen` posent leur question locale (pas d'écran modal).

## 2. Raccourcis clavier (tous des `Binding(...)` de classe ; aucun `on_key` ni `key_*` : grep vide)

Aucune déclaration `BINDINGS` ailleurs. Total : 63 `Binding` (dont 9 chiffres Présentation et 10 chiffres Test, générés par compréhension).
Par défaut Textual ajoute encore Ctrl+Q (quitter, cité app.py:34 commentaire) et Ctrl+C (`action_help_quit`, app.py:76-79 ; surchargé par priority
dans Test/Exécution). Palette de commandes désactivée : `Footer(show_command_palette=False)`.

| Écran | Touche | Action | Libellé (Footer) | show | priority | Fichier:ligne |
|---|---|---|---|---|---|---|
| App (partout) | q | quit | Quitter (key_display « q ») | oui | non | app.py:35 |
| EcranRetour (tous sauf ChoixMaster qui redéclare) | escape | retour | Retour (« Échap ») | oui | non | ecrans.py:199 |
| ChoixMasterScreen | escape | retour | Retour | oui | non | ecrans.py:360 |
| CommandesScreen | slash | filtrer | Filtrer | oui | non | ecrans.py:531 |
| CommandesScreen | f1 | manuel | Manuel | oui | non | ecrans.py:532 |
| CommandesScreen | h | historique | Historique | oui | non | ecrans.py:533 |
| PresentationScreen | enter | mettre_en_place | Mettre en place le test | oui | non | ecrans.py:769 |
| PresentationScreen | c | mettre_en_place_continu | En continu | non | non | ecrans.py:770 |
| PresentationScreen | 1..9 | onglet(n) | Ouvrir l'onglet n | non | non | ecrans.py:771 |
| TestScreen | end | suivre | Suivre (« Fin ») | oui | OUI | ecrans.py:1088 |
| TestScreen | d | deplier | Déplier / plier | oui | non | ecrans.py:1089 |
| TestScreen | t | technique | Partie technique | oui | non | ecrans.py:1090 |
| TestScreen | j | journal_seul | Journal seul | oui | non | ecrans.py:1091 |
| TestScreen | left / right | choix_voisin(-1/+1) | Choix précédent/suivant | non | OUI | ecrans.py:1092-1093 |
| TestScreen | enter | valider_choix | Valider | non | OUI | ecrans.py:1094 |
| TestScreen | ctrl+c | interrompre | Interrompre (« Ctrl+C ») | oui | OUI | ecrans.py:1095 |
| TestScreen | o / n | repondre(0/1) | Oui / Non | non | non | ecrans.py:1096-1097 |
| TestScreen | 0..9 | chiffre(c) | Lien c | non | non | ecrans.py:1098 |
| ChoixOuiNon (base de OuiNon, Panneau) | o / n | repondre(0/1) | Oui / Non | non | non | ecrans.py:2040-2041 |
| ChoixOuiNon | left / right | choix_voisin | Choix précédent/suivant | non | OUI | ecrans.py:2042-2043 |
| ChoixOuiNon | enter | valider_choix | Valider | non | OUI | ecrans.py:2044 |
| PanneauScreen | pageup / pagedown / home / end | defiler(haut/bas/debut/fin) | Page précédente / suivante / Début / Fin | non | OUI | ecrans.py:2101-2104 |
| ExecutionScreen | end | suivre | Suivre (« Fin ») | oui | OUI | ecrans.py:2225 |
| ExecutionScreen | ctrl+c | interrompre | Interrompre | oui | OUI | ecrans.py:2226 |
| ExecutionScreen | o / n | repondre(0/1) | Oui / Non | non | non | ecrans.py:2227-2228 |
| ExecutionScreen | left / right | choix_voisin | Choix précédent/suivant | non | OUI | ecrans.py:2229-2230 |
| ExecutionScreen | enter | valider_choix | Valider | non | OUI | ecrans.py:2231 |
| TicketsScreen | left / right | colonne(-1/+1) | Colonne précédente/suivante | non | OUI | ecrans.py:2554-2555 |
| TicketsScreen | slash | filtrer | Filtrer | oui | non | ecrans.py:2556 |
| TicketScreen | pageup / pagedown / space / home / end | defiler(...) | Page précédente / Page suivante / Début / Fin | non | OUI | ecrans.py:2691-2695 |
| TicketScreen | right | lire_contenu | Lire le contenu | non | OUI | ecrans.py:2696 |
| TicketScreen | left | revenir_fichiers | Revenir aux fichiers | non | OUI | ecrans.py:2697 |

Activation conditionnelle des touches : `check_action` (6 lignes : ecrans.py:1639-1646 Test ; 2107-2110 Panneau ; 2444-2448 Exécution ; 2580-2586 Tickets ;
2717-2725 Ticket). Ex. : ←→ et Entrée de Test/Exécution ne « consomment » la touche que s'il y a une question ou un élément surligné, sinon la touche
retombe sur le journal (défilement). Touches natives de widgets (non redéclarées) : ↑↓ ListView, saisie Input, PgUp/PgDn des conteneurs défilants.
Focus : Tab natif non traité (`can_focus=False` posé sur les boutons : ecrans.py:1167-1168, 2089-2090, 2152-2153, 2274-2275).
Aide des touches : ligne `#aide` en bas de chaque écran (constantes `TEXTE_AIDE_*`, ecrans.py:51-67, 968-970, 1895) + Footer.

## 3. Widgets et classes importés

Imports `ecrans.py` : `rich.style.Style` (33), `rich.text.Text` (34), `textual.work` (35), `textual.binding.Binding` (36),
`textual.containers.Horizontal, Vertical, VerticalScroll` (37), `textual.content.Content` (38), `textual.css.query.NoMatches` (39),
`textual.screen.Screen` (40), `textual.widgets.Button, Footer, Input, Label, ListItem, ListView, Markdown, RichLog, Static` (41).
`app.py` : `textual.app.App` (9), `textual.binding.Binding` (10).

| Classe | Lignes matchées (ecrans.py) | Usage ici |
|---|---|---|
| ListView | 34 | Menu d'accueil, liste commandes, liste tests, 3 colonnes tickets, liste de fichiers, choix de paramètres, liste des masters |
| Button | 23 | « Mettre en place », « En continu », choix Oui/Non/Lancer/Annuler (jusqu'à 4 : `MAX_CHOIX`=4, ecrans.py:986), « Quitter le test » (compact) |
| Footer | 18 | Rappel des touches visibles (`show_command_palette=False`) |
| Input | 17 | Filtre commandes, filtre tickets, saisie de paramètre, mot de confirmation |
| VerticalScroll | 15 | Zones défilantes (manuel, détail, contenu, historique, ticket, carte) |
| Horizontal | 14 | Rangées (menu, panneaux gauche/droite, boutons) |
| Vertical | 12 | Blocs/colonnes |
| Label | 11 | Descriptions et pastilles dans les lignes de liste (`markup=False`) |
| Content | 10 | Texte stylé Textual (`Content.assemble`, libellés de boutons) |
| ListItem | 9 | Base des 7 types d'entrées |
| Style | 13 | Styles Rich (liens, gras, couleurs) |
| Markdown | 7 | Manuel d'une commande (ecrans.py:474, 521), contenu d'un ticket (2712) ; `update()` asynchrone |
| Static | 7 | Base de ZoneTexte ; risque, pastille |
| Text (rich) | 6 | Lignes du journal, liens |
| RichLog | 2 | Base de `Journal` (ecrans.py:1052) |
| work | 10 | Décorateur de travaux de fond |
| Binding | 1 import, 63 déclarations | voir §2 |
Absents (0) : Header, TabbedContent, DataTable, Tree, OptionList, ProgressBar, LoadingIndicator, ModalScreen, Syntax, Panel, Table.
Remarque : `api-textual.md` documente aussi Header, Tree, OptionList, Log, ContentSwitcher, Container, mais ces noms ne sont pas utilisés par `ui/`.

## 4. Capacités du framework utilisées (occurrences, lignes de ecrans.py sauf mention)

- CSS : `CSS_PATH = "console.tcss"` (app.py:33), fichier unique de 577 lignes ; PAS de `DEFAULT_CSS`/`CSS = """`. Propriétés (lignes tcss déclarant) :
  height 47, color 43, padding 31, background 29, text-style 27, width 15, border 9, margin*, dock 3 (`dock: top/bottom`, tcss:44,74,110), text-wrap 3,
  text-overflow 3, max-height 3, border-left 3, align/content-align/text-align. PAS de `grid`, pas de `layout:`. Variables de thème seulement
  (`$surface $primary $accent $panel $warning $text…`, tcss:1-3). Sélecteurs : types de widgets personnalisés, `#id`, `.classe`, `:focus`, `:disabled`,
  `.-highlight`, `:focus-within`. Classes d'état posées par code : `risque-vert|orange|rouge`, `surligne`, `inactif`, `debut-groupe`.
- Pile d'écrans : `push_screen` 20 (+1 app.py:66), `pop_screen` 9, `switch_screen` 1 (ecrans.py:2377), `dismiss` 6 (résultat bool/dict/None rendu au callback :
  ecrans.py:352, 619, 642, 2017, 2059-2062, 2209-2214), `screen_stack` (app.py:101).
- Travaux de fond : `@work` 10 (`thread=True` : ecrans.py:272 relevé accueil, 375/405 masters, 810 gitops, 909/1863 navigateurs, 1237 déroulé du test, 2161 panneau, 2314
  exécution ; `@work(exclusive=True, group=...)` ligne 272, 810, 2736 (async, annule le rendu précédent)) ; `call_from_thread` 9 ; `run_worker` 0 ; `threading.Event`
  pour bloquer le fil du déroulé sur une question (ecrans.py:1282-1288).
- Minuteries : `set_interval(1.0, ...)` 2 (chronomètres : ecrans.py:1174, 2279) ; `Timer.stop` (1195-1196, 2308-2309) ; `set_timer` 0.
- Évènements : handlers par nom `on_mount`, `on_unmount`, `on_screen_resume` (2 : ecrans.py:262, 2592), `on_list_view_selected/highlighted`, `on_input_changed/submitted`,
  `on_button_pressed` ; `@on(...)` 0 ; `post_message` 0 ; `Message` perso 0. Actions : `action_*` + chaînes d'action avec arguments (`repondre(0)`).
  Clic sur lien : style Rich `meta={"@click": "app.ouvrir(n)"}` (ecrans.py:147, 1450, 1553) -> `action_ouvrir`, `action_ouvrir_adresse` (app.py:81-92).
- Réactif : `reactive` 0 ; un seul `watch_scroll_y` surchargé (ecrans.py:1062, Journal) pour suivre le bas / compter « lignes cachées ».
- `app.suspend()` : app.py:25-27 docstring ; réel dans console.py:193 (`with app.suspend():`) ; appelé depuis l'écran par `self.app.suspension(...)` (ecrans.py:2331).
- Souris : `pilot.click` en test (10) ; en usage : clic sur Button et sur liens (meta @click) ; pas de handler `on_click`/`on_mouse*` dans ui/.
- Défilement : `scroll_end` 7, `scroll_page_up/down` 4, `scroll_home` 3, `scroll_visible` 1 (ecrans.py:327), `scroll_y`/`max_scroll_y` (1064-1075), `call_after_refresh` 4.
- Markdown : widget `Markdown` + `update()` (ecrans.py:499, 2746) ; dépendances markdown-it-py/mdit-py-plugins/linkify.
- Rich/Content : `Content.assemble` (122, 1590, 2091, 2154, 2440), `Text.stylize`, `Style(bold, color, underline, link, meta)` ; `Text.from_ansi` (ecrans.py:2389)
  pour les couleurs ANSI de la sortie ; couleurs nommées Rich (`COULEURS_SYMBOLES`, ecrans.py:991) et variables CSS `$accent`. `markup=False` partout (texte jamais interprété).
  Pas de `Panel`, `Table`, `Syntax`.
- Notifications : `notify` (ecrans.py:926 ; app.py:79, 92, 120, 3 appels réels : Ctrl+C hors test, ouverture impossible, navigateur).
- Footer 18 lignes ; Header 0 ; thèmes : aucun thème choisi (variables de thème seulement) ; pas de redimensionnement géré explicitement (largeur lue par
  `scrollable_content_region.width`, ecrans.py:1398, repli 100 = `fil.LARGEUR_DEFAUT`) ; presse-papiers 0 ; `asyncio` : `asyncio.Lock` pour reconstruire les colonnes tickets
  (ecrans.py:2566) + méthodes `async` (reconstruire, afficher, on_input_changed…).
- Divers : `query_one` 109, `query` 10, `.display` 12, `set_class`/`set_classes` 6, `border_title` 3 (titres des colonnes tickets ecrans.py:2610), `can_focus` 4,
  `refresh(layout=True)` 3 (largeur des boutons suit le libellé), `ListView.clear/extend` (2607-2609, 393), `Widget.remove/mount` (682-684), `is_attached` 11.
  `App.open_url` (ouvreur par défaut app.py:46, remplacé en réel par `open <url>`).

## 5. Parcours et règles fonctionnelles

### Accueil (ecrans.py:228-356)
- Bloc centré `#accueil` : bandeau `BANDEAU` « A I R / Console d'exploitation et de recette » (71-74), ligne d'état (`#etat`, texte « …en cours de relevé… » 70), menu ListView, message, aide, Footer.
- État relevé HORS du fil d'écran (`@work(thread=True, exclusive=True)`, 272-284) : à l'ouverture et à chaque retour sur l'accueil (`on_screen_resume`, 262-269), jamais de démarrage du cluster.
- Gestes : `plateforme.GESTES` (plateforme.py:19-20) = installer, quitter-le-test, remettre-tests, demarrer, production, pause, arreter, arreter-raz, verifier, desinstaller,
  retirer-test-gitops, choisir-master, tests, commandes, tickets, quitter. Toujours actifs : tests, commandes, tickets, quitter (plateforme.py:21).
- Règle d'activation (`plateforme.gestes_actifs`, plateforme.py:82-102) selon `etat["etat"]` : aucun-cluster -> installer ; arretee/coupure -> demarrer, remettre-tests, desinstaller, verifier ;
  pause -> production, arreter, arreter-raz, remettre-tests, desinstaller, verifier ; production -> pause, arreter, arreter-raz, remettre-tests, desinstaller, verifier ;
  test -> quitter-le-test, arreter, arreter-raz, remettre-tests, verifier (pas desinstaller) ; `services_arretes` ajoute demarrer (pause/production/test) ; `peer_gere` ajoute retirer-test-gitops ;
  identité de plateforme dans une liste fixe ajoute choisir-master. Relevé en cours (None) : seulement les 4 toujours.
- Visibilité (`geste_visible`, plateforme.py:105-114, appelé ecrans.py:309) : installer et quitter-le-test seulement dans leur cas ; desinstaller et remettre-tests seulement si une installation existe ; retirer-test-gitops si peer_gere.
  Entrée inactive = `disabled`, grisée et sautée par ↑↓ (ecrans.py:307-309, 313).
- Curseur : revient sur l'entrée précédente si encore possible, sinon premier geste actif en sautant « remettre-tests » sauf test coupé (ecrans.py:316-327).
- Entrée sur un geste : commandes/tests/tickets/choisir-master -> écran ; quitter -> `app.exit()` ; autre -> `PanneauScreen` (Oui/Non, Non d'abord ; Lancer/Annuler pour installer/désinstaller/retirer-test-gitops : 
  `CONFIRMES_PAR_LE_SCRIPT`, la question est alors posée par le script) puis `lancer_geste` (330-356, 2803-2816). Geste nécessitant le cluster arrêté : démarrage préalable puis geste SEULEMENT si code 0 (2776-2816, 2375-2377).
- Échap à l'accueil : message « Vous êtes déjà à l'accueil… » (255-256, constante 69). Ligne d'état « chapitre : … » si CETTE console suit un test (295-301).

### Page « Tests » (RecetteScreen, 729-765)
Liste de `self.app.tests` (scénarios lisibles) ; test non lançable : « <id> — <titre> (bientôt) » et message MESSAGE_BIENTOT (49, 758-764). Détail à droite mis à jour au surlignage (753-756). Entrée -> PresentationScreen.

### Présentation (768-958)
Sections : but+identité, durée, tableau des plateformes (relevé gitops en fil pour les recettes GitOps), prérequis, onglets numérotés (touches 1-9 ouvrent), démarrage si cluster arrêté,
identifiants (mots de passe lus par `identifiants.mots_de_passe` et toujours affichés ici : app.py docstring), effacement, déroulé. Boutons « Mettre en place le test » (Entrée, pas à pas) et « En continu » (c).
Refus : pas de fabrique (931-933), gestes requis en attente (934-936), navigateur indisponible (937-942). Cluster arrêté : démarrage préalable (944-951).

### Écran Test (1082-1860)
Zones : haut (titre, chrono « t0 + mm:ss », étape, ligne « Maintenant » 995-1029), carte du chapitre (masquable `j`, partie technique `t`), titre du journal avec « ↑ N lignes plus haut / ↓ N plus bas »
(1459-1472), `Journal` (RichLog), compteur « nouveaux évènements ↓ (n) — Fin pour suivre » (1491-1500), activité, rangée « Quitter le test », question (texte + jusqu'à 4 boutons), aide.
Le déroulé du noyau tourne dans un fil (`@work(thread=True)`, 1237-1249) ; ses évènements passent par `call_from_thread` (1254-1273) ; une question BLOQUE le fil (`threading.Event` attente 0,2 s : 1279-1288).
Sorties de commande : repliées après succès, dépliées par `d` (1815-1823 ; entête « ▼ sortie de l'action « … » (n lignes) », 1429) ; échec : déjà dépliées. Modèle du journal réécrit au (dé)pliage en conservant la position (1474-1489).
Fenêtre de N lignes : PAS de fenêtre fixe dans ce fichier — le journal garde tout (`max_lines=None`, 1057) et défile ; la « carte du chapitre » est la seule zone fixe. « fenêtre de N lignes » : à vérifier côté `chapitres`/`fil` (non lu ici).
Choix : ←→ (modulo, y compris le bouton « Quitter le test » comme position supplémentaire, 1633-1668), Entrée valide l'élément surligné, o/n répondent aux 2 premiers choix, boutons étiquetés « ▶ Choix (o) » (1598-1600). Choix par défaut : `question["defaut"]` ; sorties : Non par défaut (1752).
Liens : `[n]` dans le journal, clic ou touches 1-9 ; 0 + 2 chiffres pour 10-99 (1825-1838) ; ouverture via navigateur dédié par plateforme ou `open` (1840-1891).
Quitter le test : bouton (grisé si rien à quitter, 1610-1631) -> question « Quitter le test ? La recette sera remise à zéro (…), puis la plateforme passera en Pause. » Oui/Non (Non défaut : 1670-1677) ; Oui : arrêt du déroulé + interruption + actions de fin, ou lancement `recette-quitter` (ExecutionScreen) si le déroulé est fini (1679-1716).
Ctrl+C : interrompt la commande en cours, sinon message (1800-1808). Fin : ligne « Suivi terminé (verdict …, code n). … Échap pour revenir. » avec symbole selon code (1339-1353).

### Confirmations Oui/Non
- `OuiNonScreen` (2065-2092) : « Lancer ? » + commande exacte, Rôle + Risque ; Non surligné d'abord (2074) ; Oui(o)/Non(n)/←→/Entrée ; Échap = Non (2061-2062) ; `dismiss(bool)`.
- `PanneauScreen` (2095-2180) : texte du noyau (`plateforme.panneau`) défilant PgUp/PgDn/Début/Fin, `Arrêter` relève le travail en cours en fil (2158-2180) ; Non surligné d'abord (2131) ; Échap = Non.
- `MotScreen` (2184-2214) : mot exact (nom du projet sinon id) sinon « Mot incorrect : rien n'est lancé » ; Échap annule.
- Choix de confirmation par `lancement.confirmation` -> modes oui_non / mot / test / aucune / script (ecrans.py:641-648).
- Dans Test/Exécution : « Interrompre la commande et {revenir|quitter la console} ? (o/n) » (1897, 2463-2468) ; Non par défaut.
- Surlignage : bouton plein+gras ET marqué « ▶ » pour se lire sans couleur (2025-2032).

### Tickets (2547-2772)
3 colonnes (Passé, Présent, Futur) relues à chaque affichage (`on_screen_resume` 2592) ; ←→ colonne voisine au même rang en sautant les vides (2630-2647) ; `/` filtre (numéro, titre, étiquette ; `tickets.correspond`) ;
Échap : efface le filtre, puis retourne (2671-2682) ; un seul ticket surligné (2623) ; Entrée -> TicketScreen : liste de fichiers (issue.md d'abord) + Markdown ou texte brut ; → entre dans le contenu, ← revient (2717-2725, 2768-2772) ; PgUp/PgDn/Espace/Début/Fin défilent le contenu (2757-2766). Lecture seule.

### Manuel
`ManuelScreen` (510-526) : paragraphe de `docs/manuals/commands/all-commands.md` (via `manuel.paragraphe`) en Markdown ; F1 depuis Commandes. Panneau d'infos à droite de Commandes = rôle, famille, durée, commande, paramètres, + paragraphe (469-499).

### Bandeaux et messages
Bandeau « A I R » (71-74) ; ligne `#message` (fond $panel, jaune, gras : tcss:18-24) sur chaque écran ; ligne `#aide` fixe au-dessus du Footer ; `notify` pour Ctrl+C hors Test/Exécution (app.py:76-79 ; MESSAGE_CTRL_C_ICI ecrans.py:68).
Pastilles de risque 🟢 🟠 🔴 (76-81) colorées par classe CSS.

### Fermeture
q / Ctrl+Q : quittent depuis tous les écrans (app.py:35 ; commentaire ligne 34) SAUF dans un Input (q est une lettre). `ConsoleApp.action_quit` (app.py:68-74) : si TestScreen/ExecutionScreen en cours -> question de sortie
(« Fermer la console ? Le test reste en cours ; vous pourrez le quitter à la prochaine ouverture. » 979 ; « Interrompre la commande et quitter la console ? (o/n) » 1897) ; sinon `exit()`. 
Principe « fermer la console ne change jamais rien à la plateforme » : commentaire ecrans.py:978 (déc. 24) ; `deroule.fermeture = True` AVANT `arret.set()` (1193, 1768) ; après Oui, message « Fermeture demandée : … le test reste en cours ; pour le quitter : bin/acceptance_mca.sh quit » (1778-1783).
`preparer_sortie`/`on_unmount` (app.py:94-132) débloquent les fils, interrompent la commande en cours d'un ExecutionScreen, ferment les navigateurs ; réimpression du fil à la sortie (`deroules`, app.py:54, 126-132) ; ce dernier point est appelé par console.py (à vérifier, non lu ici).

## 6. Lien avec le noyau (modules importés : ecrans.py:23-32 ; app.py:3-10)

L'écran n'a « aucune logique de test » (docstring 9-10) et ne lance AUCUN processus (test `test_ui_ne_lance_aucun_processus`, test_console_ui.py:4712 : modules interdits subprocess, pty, shlex…).
Principales fonctions appelées (comptes `grep -o` ; ecrans.py + app.py) :
- `plateforme` : `gestes_actifs`, `geste_visible`, `libelle_accueil`, `texte_identite`, `texte_ligne_etat`, `panneau`, `tableau_quick_start`, `texte_tableau`, `duree_geste`, `besoin_demarrage`, `etat_arrete`, constantes `GESTES/TOUJOURS/CONFIRMES_PAR_LE_SCRIPT/COMMANDE_DU_GESTE` (`plateforme.relever` n'est cité que par docstring ; l'appel réel est injecté).
- `lancement` : `preparer`, `preparer_geste`, `confirmation` (-> mode), `projets`, `Historique` (`ajouter`, `entrees`, `texte`), `Confirmation`, constantes COMMANDE_CONSOLE/COMMANDE_TEST/MESSAGE_DEJA_DANS_LA_CONSOLE/BASE_SESSIONS.
- `scenario` : `liste_tests`, `lire_entete`, `charger`, `valider`, `racine_par_defaut`, IDS_GITOPS, IDS_GITOPS_LAN, ID_QUICK_START(_UI), CHEMIN_PLAN. `catalogue.charger` (app.py:46-47). `manuel` : `lire`, `lire_index`, `paragraphe`, `titre_famille`.
- `deroule.Deroule(...).derouler()` (ecrans.py:1227-1241) ; `chapitres.Tableau` (recevoir, carte, barre, mode, numero, courant) ; `fil.RenduFil`, `fil.sans_ansi`, `fil.INDENT`, `fil.LARGEUR_DEFAUT` ;
  `identifiants.mots_de_passe/texte_mot_de_passe/note_source` ; `navigateurs.passerelle/NOMS/RefusNavigateur` ; `tickets.lire_tickets/correspond/contenu/ligne/repere/titre_colonne/TEMPS/ORDRE_CURSEUR/NOMS_TEMPS/LEGENDE` ; `execution.verifier_env_sup` (ecrans.py:431-436).
- `releve` : texte du relevé via `texte_maintenant` (ecrans.py:995) (objet `releve.Releve`).

Exécution des commandes (injection, app.py:20-27 et console.py) :
- Commande SANS saisie : `app.fabrique_commande(plan) -> (lancer, interrompre)` ; réel = `execution.executer(...)` dans un PSEUDO-TERMINAL (`pty.openpty` : execution.py:380) ; appelé depuis `@work(thread=True)` `ExecutionScreen.jouer` (ecrans.py:2314-2322), sortie ligne à ligne via `call_from_thread` + `Text.from_ansi` (2324-2325, 2385-2391) ; interruption par l'objet `interrompre` (2494-2500).
- Commande AVEC saisie possible (mot de passe, questions du script) : `app.suspension(app, plan, annonce)` ; réel = `with app.suspend():` (console.py:193), `execution.executer_terminal` sous `script` ; SIGINT ignoré pendant l'attente ; « Entrée pour revenir à la console » (console.py:174-214) ; appelé depuis l'écran via `call_after_refresh(self.suspendre)` (ecrans.py:2287, 2327-2342).
- Déroulé de test : `app.fabrique(sc, afficher, demander) -> (effets, session, interrompre)` (ecrans.py:1221) ; effets réels en console.py:147.
- Relevé d'état : `app.releve_plateforme(travail=False)` dans un fil (ecrans.py:272-284).
- Ouverture de liens : `app.ouvreur(url)` (défaut `App.open_url`, réel `open`) ou gestionnaire `navigateurs_gitops` (fenêtres/profils par plateforme, ecrans.py:165-192, 1863-1891).

## 7. Tests d'écran (`code/tests/test_console_ui.py`)

- 47 classes (`grep -c "^class "`), dont 4 non-écran (`TestSources` 4705, `TestReimpressionDuFil` 4438, `InterruptionPasAPasTests` 4824, `LiensPlateformesTests` 4838, `RepriseNavigateurMcsTests`, `TestValiditeWorkerMca325`, `TestSortieProcessusMca325`, `TestProtectionCallbacksMca325`, `TestCouvertureDesCommandesLancables`, `TestBoucleHorsModeDebogage` : `unittest.TestCase`) ; 273 `def test_`.
- Technique : `unittest.IsolatedAsyncioTestCase` (`BaseEcran`, ligne 253) + `app.run_test(size=(110,32))` de Textual (238 `run_test`, taille `TAILLE`/`TAILLE_HAUTE`, lignes 61-62) + `Pilot` : `pilot.press` (342), `pilot.click(selecteur, offset=...)` (10), `pilot.pause`.
  Aucune capture/instantané : on vérifie des TEXTES et ÉTATS (docstring 1-6) : `app.screen`, attributs `texte`, `choix_affiches`, `texte_journal`, `.label`, `.display`, `.can_focus`.
- Isolation : tous les lanceurs de processus patchés pour échouer (`FauxExecuteur`, setUp ecrans test 274-291, tearDown 296) ; effets de rejeu (`MontageFactice` 80, `CommandesFactices` 188, `SuspensionFactice` 231). Textual accéléré : tranche d'attente `textual._wait.SLEEP_GRANULARITY` ramenée à 4 ms (ligne ~262-271) — test touchant à un module privé de Textual.
- Extrait 1 (accueil, 423-432) :
```
async def test_accueil_les_entrees_et_la_ligne_d_etat(self):
    app = self.app()
    async with app.run_test(size=TAILLE) as pilot:
        await pilot.pause(0)
        self.assertIsInstance(app.screen, ecrans.AccueilScreen)
        entrees = list(app.screen.query(ecrans.EntreeMenu))
        self.assertEqual([e.cle for e in entrees], list(plateforme.GESTES))
        self.assertIn("A I R", app.screen.query_one("#bandeau", ecrans.ZoneTexte).texte)
        await self.attendre(pilot, lambda: app.screen.etat is not None)
        self.assertIn("EN PAUSE depuis 2 h", app.screen.query_one("#etat", ecrans.ZoneTexte).texte)
```
- Extrait 2 (question bloquante du test, 2305-2328, abrégé) :
```
screen = await self.lancer(pilot, app)
await self.attendre_question(pilot, screen, QUESTION_NAVIGATEUR)
self.assertEqual(screen.choix_affiches, ("Lancer le test", "Pas encore"))
self.assertEqual(str(screen.query_one("#choix-0", Button).label), "▶ Lancer le test (o)")
self.assertFalse(screen.query_one("#choix-0", Button).can_focus)
await pilot.press("o")
await self.attendre(pilot, lambda: len(self.montage.executees) >= 5)
```
- Tests par règle d'activation : `ACTIFS_PAR_ETAT` (test 541-575) vérifie, état par état, la liste des gestes visibles et actifs (`e.display and not e.disabled`).
- `api-textual.md` : fichier GÉNÉRÉ (`tools/generer_api_textual.py`), 111 noms Textual documentés, ABSENTS : 0 (api-textual.md:664-665), 90 sections de signatures + doc. Règle : `ui/` n'emploie que ces noms. Tests : `test_ui_n_importe_que_l_api_documentee` (4739-4757 : AST de ui/, chaque `from textual… import X` doit figurer dans la fiche et exister), `test_chaque_nom_d_api_textual_existe_dans_la_version_installee` (4765-4776, >= 90 blocs, version = `textual.__version__`), contrôle des attributs utilisés (4787-4817), `test_aucun_texte_du_test_code_en_dur_dans_ui` (aucun texte de scénario dans ui/), `test_ui_ne_lance_aucun_processus`.
  Pour une migration Go, ces 4 contrôles sont propres à Textual ; seule la règle « ui ne lance aucun processus / aucun texte en dur » a un équivalent.
- Environnement : venv `.local/venv-console` (`bin/console_mca.sh --installer`, `.claude/rules/checks-and-tests.md`).

## 8. Synthèse

### 12 capacités indispensables (par ordre d'importance)
1. Pile d'écrans avec retour de résultat (push/pop/dismiss + callback) et rechargement à la réapparition (`on_screen_resume`) — 20 push, 9 pop, 6 dismiss.
2. Travaux de fond hors du fil d'interface, avec retour sûr vers la boucle UI (`@work(thread=True)`, `call_from_thread`) et annulation/exclusivité par groupe ; chaque callback protégé contre un écran fermé.
3. Raccourcis par écran, avec priorité sur le widget focalisé, activation conditionnelle (`check_action`), libellés d'aide et Footer des touches visibles (63 Binding).
4. Liste sélectionnable avec lignes composées (2 colonnes, pastille colorée), éléments désactivés sautés, surlignage, événements « surligné » et « choisi », reconstruction dynamique (ListView 34).
5. Journal défilant en continu (append-only, wrap, sans limite), avec suivi du bas désactivable, détection de remontée par l'utilisateur, compteur de lignes cachées, réécriture complète avec conservation de position (Journal/RichLog).
6. Texte stylé par segments (gras, couleur, soulignement, ANSI -> style) avec liens cliquables (souris) déclenchant une action applicative.
7. Suspension du terminal pour rendre la main à un processus interactif (mot de passe), puis reprise (`App.suspend`) ; le PTY lui-même est hors framework (execution.py).
8. Mise en page déclarative : colonnes/rangées, panneaux à hauteur 1fr/auto, docking haut/bas, zones défilantes, masquage dynamique (`display`), titre de bordure — le tout adaptatif à un terminal de 80 colonnes (tcss:30-34 commentaire).
9. Champs de saisie texte (filtre incrémental, mot exact, paramètres) avec événements « changé » et « validé », focus géré par code.
10. Boutons à libellé dynamique, non focalisables, activables à la souris ET au clavier.
11. Rendu Markdown (manuel, tickets) dans une zone défilante, mise à jour asynchrone.
12. Minuteries périodiques (1 s) arrêtables ; notifications temporaires (toast) ; lecture de la largeur utile du widget ; thème clair/sombre par variables sémantiques (`$accent`, `$panel`…).

### 8 points les plus difficiles à porter
1. Interaction clavier du TestScreen : ←→/Entrée/o/n/chiffres/Fin/Ctrl+C à priorité sur le focus, avec parcours circulaire des choix + bouton « Quitter le test », activation conditionnelle (ecrans.py:1087-1098, 1633-1668).
2. Journal à suivi automatique intelligent : bas/haut, compteur « nouveaux », titre « ↑N lignes plus haut / ↓N plus bas », réécriture avec position conservée, dépliage des sorties (ecrans.py:1052-1079, 1409-1489, 1815-1823).
3. Fil de déroulé bloqué par des questions (`threading.Event`) et protocole d'arrêt/fermeture ordonné (`fermeture` avant `arret`, libération des questions) sans écriture sur un écran fermé (ecrans.py:1187-1205, 1254-1288, 1755-1786 ; app.py:94-132).
4. Suspension du terminal (`App.suspend`) avec reprise propre et gestion de SIGINT (console.py:174-214 ; ecrans.py:2327-2342) : dépend du framework Go (gestion alt-screen/raw mode).
5. Liens cliquables dans du texte défilant (meta `@click` + `link` Rich), numérotation des liens et saisie « 0 + deux chiffres » (ecrans.py:137-150, 1371-1393, 1445-1453, 1825-1838).
6. Règles d'activation des gestes de l'accueil + curseur qui reste/retourne sur l'entrée voulue après relevé asynchrone ; entrées masquées vs grisées (ecrans.py:303-327 ; plateforme.py:82-114). Logique du noyau à porter à l'identique.
7. Rendu Markdown de qualité (titres, listes, blocs de code, tableaux du manuel) dans une zone défilante, avec mise à jour asynchrone (ecrans.py:496-499, 2736-2755) : peu de frameworks Go l'offrent nativement (glamour pour Bubble Tea).
8. Panneau Tickets 3 colonnes à navigation latérale « au même rang », focus unique surligné, filtre en direct, reconstruction sous verrou (ecrans.py:2598-2647), et écran Ticket à focus bi-zone ←/→ (2717-2772).
Points secondaires : boutons à libellé changeant dont la largeur suit le libellé (refresh layout, 1603, 2032) ; `Content.assemble`/couleurs sémantiques de thème ; liens ouverts par navigateurs distincts selon plateforme (ecrans.py:165-192).

### Points à vérifier (non établis ici)
- « Fenêtre de N lignes » du journal : non trouvée dans `ui/` (journal sans limite) ; chercher dans `chapitres.py`/`fil.py`.
- Comptes d'usage : comptes de lignes, pas d'instances.
- Réimpression du fil à la sortie (`TraceDeroule`) : consommée par `console.py`, non lue ici.
