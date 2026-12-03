# Relevé factuel — noyau de la console, partie « scénarios, déroulé, catalogue, manuel »

Chemins relatifs à `/Users/fire/code/projects/arm/mca`. Dossier : `code/mca/console/`. Lecture seule ; aucun script ni test lancé. Tout fait est cité `fichier:ligne` (fichier relatif au dossier de la console sauf mention). « à vérifier » = non établi par la lecture.

Fichiers du dossier (ls) : `catalogue.py chapitres.py commandes.toml conditions.py console.py deroule.py execution.py fil.py identifiants.py lancement.py manuel.py moteur.py navigateurs.py plateforme.py releve.py scenario.py tickets.py api-textual.md scenarios/ tools/ ui/`. `scenarios/` : 7 fichiers `.toml` (`quick_start`, `quick_start_gitops`, `quick_start_gitops_admin`, `quick_start_gitops_lan`, `quick_start_gitops_lan_admin`, `quick_start_mcs_ui`, `quick_start_ui`).

Nota : `console.py` (point d'entrée, hors périmètre ici) : `main(argv)` à `console.py:476-488`, `if __name__ == "__main__": sys.exit(main())` à `console.py:491`. Il appelle `scenario.charger` → `scenario.valider(sc, catalogue.charger(), texte_du_plan)` (`console.py:360-363`) ; en cas de `ValueError`/`OSError` il écrit sur stderr « Le scénario ou le catalogue est illisible : … » et rend 2 (`console.py:364-366`) ; si `erreurs` non vide : « Le scénario est invalide : » + erreurs jointes par `" ; "`, code 2 (`console.py:367-369`).

---

## code/mca/console/scenario.py (741 lignes)

- Rôle : lit les fichiers de scénario TOML (en-tête `[test]`, `[objets]`, `[[action]]`, `[[question]]`, `[[etape]]`, `[[chapitre]]`) et en fait des dataclasses ; liste les tests de la page « Tests » ; `valider` contrôle le sens d'un scénario contre le catalogue et le plan de recette.
- Points d'entrée :
  - Pas de `__main__`, pas d'argparse, pas de `sys.argv`.
  - Fonctions publiques : `racine_par_defaut` (:183), `chemin_scenario` (:191), `lire_entete` (:196), `titres_du_plan` (:235), `liste_tests` (:252), `charger` (:312), `titres_du_plan_avec_niveau` (:396), `valider` (:463). Usages externes relevés par grep : `ui/ecrans.py`, `ui/app.py`, `console.py` (`charger`, `valider`, `liste_tests`, `lire_entete`, `racine_par_defaut`, `CHEMIN_PLAN`, `IDS_GITOPS`, `IDS_GITOPS_LAN`) ; `moteur.py`, `deroule.py` utilisent les dataclasses.
  - Dataclasses (toutes `frozen=True`) : `EnteteTest` (:53 ; id, titre, projet, duree_min, plan, but, efface, limite_min, prerequis_texte, identifiants=tuple, releve="projet"), `TestRecette` (:68 ; id, titre, lancable, fichier="" ; `__test__ = False` :69), `Objet` (:80 ; nom, type, auteur, etiquette, sans_etiquette, titre, titre_contient, titre_ne_contient_pas, evenement, branche, ref — tous `str|None`), `Etape` (:96 ; id, titre, condition(dict), apres=(), obligatoire=False, duree_attendue_s=None, relance_sur=None, reference=None, court="", explication="", liens=()), `Action` (:111 ; id, commande, quand, explication="", etape=None, parametres={}(default_factory), confirmation_recette=False, confirmation_gouvernance=False, reussite="code_sortie_0", en_pas_a_pas=None, si_arretee=False), `Chapitre` (:128 ; id, titre, moment, fonctionnel, technique="", actions, etapes, sous_etapes, constater, liens, duree="", arret="garanti", au_debut, a_la_fin, pour_continuer), `Question` (:153 ; id, texte, choix=(), avant_action=None, toujours=False, si_refus="attendre"), `Scenario` (:164 ; id, titre, projet, limite_min, etape_finale, releve="projet", etapes, objets(dict), actions, questions, depart, entete, texte_objectif="", chapitres, lever_retenue=None). Exception : `ErreurScenario(ValueError)` (:48).
- Entrées :
  - Variable d'environnement `MCA_CONSOLE_RACINE` (sans défaut ; sinon racine = 4 niveaux au-dessus de `__file__`) : `scenario.py:185-188`.
  - Fichiers lus : scénario TOML `<racine>/code/mca/console/scenarios/<id avec « - » → « _ »>.toml` (:193), via `tomllib.load` en binaire (:199, :317) ; plan de recette `<racine>/docs/testing/acceptance/user-acceptance-plan.md` (`CHEMIN_PLAN` :34) ouvert en UTF-8 par `liste_tests` (:260) ; `valider` reçoit le texte du plan en paramètre (:463).
  - `lire_entete` ouvre et parse le fichier TOML ; `charger` rouvre et reparse le fichier (deux lectures, :199 et :317).
- Sorties :
  - Aucune écriture, aucun affichage. Résultat : dataclasses ou liste de chaînes d'erreurs (`valider`). Exceptions : `ErreurScenario` (forme), `tomllib.TOMLDecodeError`, `OSError`.
  - Messages d'erreur exacts (échantillon) : « `{chemin} : section [test] absente` » (:203) ; « `… : champs manquants dans [test] : {manquants}` » (:210, liste Python) ; « `… [test].releve doit valoir projet ou gouvernance (reçu {releve!r})` » (:206) ; « `scénario : aucune étape` » (:490) ; « `action X : explication de moins de 200 caractères (règle P10)` » (:515).
  - Ne construit aucune commande ; mais fixe la liste blanche des commandes confirmables (voir ci-dessous).
- Règles fonctionnelles codées :
  - Recettes rapides (`QUICK_STARTS`, 7 entrées, ordre figé) :26-32 : `quick-start-gitops`, `quick-start`, `quick-start-gitops-lan`, `quick-start-ui`, `quick-start-mcs-ui`, `quick-start-gitops-admin`, `quick-start-gitops-lan-admin` (avec titre de repli si le fichier TOML manque). `IDS_GITOPS_LAN` = (gitops-lan, gitops-lan-admin) :24 ; `IDS_GITOPS` :25.
  - `RELEVES` = ("projet","gouvernance") :33. `_QUAND` = ("prerequis","mise-en-place","si-retard","apres-etape","fin","pas-a-pas") :272. `_SI_REFUS` = ("attendre","arreter") :273. `MOMENTS` (5) = preparation, mise-en-place, suivi, rapports, remise-en-etat :276. `ARRETS` = garanti, retenue, aucun :277.
  - Sections TOML autorisées `_SECTIONS` = test, objets, action, question, etape, chapitre :274 ; champs `[test]` en plus : etape_finale, depart, texte_objectif, lever_retenue :275. Tout champ inconnu dans action/question/etape/chapitre/objet → erreur (`_table` :294-309). **Mais** `[test]` lui-même et chaque élément de `identifiants` ne sont PAS contrôlés pour champs inconnus (`lire_entete` :196-232 ; les scénarios portent des clés `suivi_titre`, `suivi_adresse` dans `identifiants`, ex. `scenarios/quick_start.toml:15`, non lues par ce module : à vérifier où elles sont lues, probablement `ui/`).
  - Commandes pouvant recevoir `CONFIRM_RECETTE=1` : `remise-a-zero-recette`, `recette-quitter` (:279). Commandes pouvant recevoir `CONFIRM_GOVERNANCE=1` : 12 identifiants (:280), 5 premiers : `day0-governance-prove`, `day0-governance-prove-protection`, `day0-governance-switch`, `day0-governance-admin-revert-pr`, `day0-governance-admin-guard`.
  - Règles de `valider` (:463-626) : `limite_min` > 0 (:485) ; au moins une étape (:489) ; `etape_finale` existe (:491) ; scénario « gouvernance » sans `projet` ni `[objets]` (:480-484) ; `reussite` ne vaut que `code_sortie_0` (:512) ; explication d'action ≥ 200 caractères après `strip` (`LONGUEUR_MIN_EXPLICATION` :282, test :514) ; `confirmation_*` limitées aux listes blanches et exclusives (:516-521) ; `si_arretee` réservé à la commande `plateforme-demarrer` + `quand = "prerequis"` (:534) ; commande présente au catalogue et `lancable` (:536-540) ; paramètres obligatoires fournis / inconnus refusés (:541-547) ; seul `{projet}` cité dans un paramètre (sauf `master_depart`, `master_inverse`, `partenaire` pour les scénarios LAN, :550) ; ≥ 2 choix par question (:560) ; prérequis `apres` sans cycle (`_cycle` :433-456, :614) ; `reference` d'étape doit exister comme `**N — ` ou comme titre `##/###` du plan (:598) ; `[test].plan.titre` doit être un titre `##/###` du plan (:621-625) ; liens et textes d'étape ne citent que des noms connus (:601-613) ; règles de chapitres (`_erreurs_chapitres` :657-741 : chaque action prerequis/mise-en-place/fin et chaque étape dans UN chapitre, ordre des moments, crochets `au_debut/a_la_fin/pour_continuer` = actions `pas-a-pas`, etc.).
  - `CONDITIONS_GENERALES` = commande_reussie, toutes, une_parmi :281 ; `_VALEURS_EXPOSEES` (14 conditions) :284-289 ; `VALEURS_CONSTATER = ("dette",)` :290.
  - Contenu réel des 7 scénarios (comptage de lignes `[[...]]`) : quick_start 14 étapes / 13 chapitres / 16 actions / 1 question ; gitops 6/11/11/0 ; gitops_admin 6/11/14/2 ; gitops_lan 6/11/10/0 ; gitops_lan_admin 6/11/13/2 ; mcs_ui 17/16/18/1 ; quick_start_ui 1/0/2/0. Valeurs `quand` cumulées : prerequis 26, mise-en-place 31, pas-a-pas 14, fin 10, si-retard 2, apres-etape 1.
- Non-déterminisme : aucune horloge ; `os.path.isfile` (système de fichiers) ; l'ordre des tables TOML est celui du fichier (`tomllib` conserve l'ordre d'insertion) et sert à l'ordre des objets (:335) ; `sorted(...)` partout où un message liste des ensembles (:302, :544, :546, :735).
- Dépendances : stdlib (`os`, `re`, `tomllib`, `dataclasses`) ; module du projet `conditions` (`cond.CRITERES`, `cond.erreurs_condition`, `cond.objets_cites`, `cond.CONDITIONS`, `cond.CONDITIONS_GOUVERNANCE`, `cond.LIENS_FIXES`). Python ≥ 3.11 (`tomllib`).
- Pièges pour Go :
  - Regex avec `\w` Unicode : `scenario.py:407` `re.sub(r"^[^\w]+", "", texte)` retire emojis et ponctuation de tête ; en Go RE2 `\w` est ASCII seulement → un titre « Étape … » perdrait son « É » ; écrire `\p{L}\p{N}_`. Idem `\w` dans `_lignes`… non, seulement :407 ; `MOTIF_NOM_VARIABLE` `[A-Z][A-Z0-9_]*` :35 (ASCII, sans problème).
  - `re.fullmatch` (:225) → Go : ancrer `^…$` explicitement ; `re.match` ancré au début (:246, :404, :418).
  - Détection de bloc de code `ligne.lstrip().startswith("```")` (:241, :401, :415) : `lstrip()` Python retire tous les blancs Unicode ; `~~~` non géré ; `splitlines()` (:240) coupe aussi sur `\r`, `\x0b`, `\x0c`, `\x1c-\x1e`, `\x85`, ` `, ` ` (Go `strings.Split(…,"\n")` ne le fait pas).
  - TOML : `tomllib` sépare entiers / flottants / booléens ; le code teste `isinstance(x, bool)` avant `int|float` (:215, :306, :593) → le décodeur Go doit conserver le type TOML (int64 vs float64 vs bool) et l'ordre des clés de table (`objets` :335).
  - Messages d'erreur formatés avec `repr` Python : `{releve!r}` (:206), `{manquants}` / `{sorted(...)}` = repr de liste Python avec apostrophes (:210, :517, :519, :710) ; `f"{ou} …{{{cite}}}"` (:551). Un test qui compare ces messages exige l'équivalent exact de `repr`.
  - `dict(plan)`, `tuple(dict(i) ...)` : copies de tables ; `dataclass(frozen=True)` mais champs `dict` mutables (`plan`, `condition`, `parametres`) partagés.
  - Fonction récursive en closure `visite` (:438-450) et générateur `_conditions_plates` avec `yield from` (:424-430).
  - `condition.get("conditions") or []` : liste vide et absence équivalentes (:429).
  - `isinstance(valeur, tuple)` pour des types attendus `(int, float)` (:306).
  - `__test__ = False` (:69) : spécifique pytest/unittest, sans objet en Go.
- Tests existants : `code/tests/test_console_scenario.py` (importe `scenario`, `catalogue`, `conditions` : :15-18 ; lance aussi `console.py` en sous-processus, :837 → boîte noire partielle ; vérifie que `scenario.py` n'importe que la stdlib, :869-871) ; importent `scenario` (boîte blanche) : `test_console_deroule.py:27`, `test_console_chapitres.py:20`, `test_console_fil.py:28`, `test_console_moteur.py:18-19`, `test_console_conditions.py:13` (`Objet`), `test_console_execution.py:26` (`Action`), `test_console_navigateurs.py:467` (import paresseux), `test_console_ui.py:44`. Importeurs dans `console/` : `console.py:21`, `ui/app.py:7`, `ui/ecrans.py:31`.

---

## code/mca/console/conditions.py (513 lignes)

- Rôle : conditions nommées (registre `CONDITIONS`), sélecteurs d'objets, résolution des objets sur le relevé, construction d'adresses/liens, interpolation `{nom.champ}` ; fonctions pures sur le relevé JSON et un `Contexte`.
- Points d'entrée : pas de `__main__`. Publics : `url` (:49), `liens_fixes` (:66), `enregistrement` (:95), `correspond` (:108), `candidats` (:135), `resoudre` (:144), `commentaires_de` (:236), `erreurs_condition` (:424), `evaluer` (:448), `objets_cites` (:459), `interpoler` (:486), `construire_liens` (:501) ; privées appelées de l'extérieur : `_pods_prets`, `_gouvernance` (utilisées par `deroule.py:161`, `:182`, `:1182`). Utilisé par `moteur.py` (`cond.Contexte`, `evaluer`, `resoudre`, `interpoler`, `construire_liens`, `objets_cites`, `commentaires_de`, `enregistrement`, `url`, `ETIQUETTE_ESCALADE`), `deroule.py`, `scenario.py`. Dataclasses : `Resultat(vrai: bool, valeurs: dict = {})` (:26, frozen), `Contexte(objets={}, types={}, actions={}, maintenant=0.0)` (:33, frozen ; `default_factory=dict`).
- Entrées : aucun fichier, aucune variable d'environnement, aucune horloge (:3 : « aucune horloge, aucun fichier, aucun réseau »). Entrée : relevé (dict issu de `bin/acceptance_mca.sh status NOM --json`, :4 ; forme `etat_format.py:build`, fichier hors périmètre) et `Contexte`. Clés du relevé lues : `hotes` (`forgejo`, `depot`, `woodpecker`, `sonarqube`, `projet`), `woodpecker_depot`, `pull_requests`, `pipelines`, `issue_dette`, `commentaires_mca`, `production.ready`, `pannes_actives`, `dette.failles`, `dette_bibliotheques`, `gouvernance`, `gouvernance_autre`, `master_depart`.
- Sorties : valeurs de retour seulement. Adresses construites (formats exacts) : PR/issue `http://%s/%s/%s/%s` → `http://<forgejo>/<depot>/pulls|issues/<n>` (:57) ; pipeline `http://%s/repos/%s/pipeline/%s` (:62) ; liens fixes `http://<forgejo>/<depot>/pulls`, `http://<woodpecker>/repos/<depot>`, `http://<sonarqube>/dashboard?id=<projet>` (:72-74). Aucune variable `CONFIRM_*`.
- Règles fonctionnelles codées :
  - 22 conditions dans `CONDITIONS` (:391-414) : commande_reussie, objet_existe, objet_absent, production_absente, aucune_panne, pr_etat, pr_etiquette, commentaire, pipeline_pr, pipeline_objet, dette, dette_sans_librairie, issue_etat, aucune_pr_ouverte, production_prete, aucun_pipeline_actif, toutes, une_parmi, gouvernance_verdict, gouvernance_maitre, gouvernance_meme_main, gouvernance_master_depart. Paramètres acceptés = le frozenset en 2e élément ; paramètres obligatoires `REQUIS` (:416-421). Conditions de gouvernance : `CONDITIONS_GOUVERNANCE` (4) :415.
  - Constantes : `ETATS_ACTIFS` = pending, running, blocked (:13) ; `ETIQUETTE_ESCALADE = "mca-escalated"` (:14) ; `ETAT_ISSUE = {"open":"ouverte","closed":"fermée"}` (:15) ; `LIENS_FIXES` = prs, pipelines, sonarqube (:16) ; `CRITERES` par type (:19-23) ; `PLATEFORMES_GOUVERNANCE` = cette, autre (:334) ; `VERDICTS_GOUVERNANCE` = « À JOUR », « EN RETARD », « ÉCART », « INCONNU » (:335).
  - Valeurs par défaut des paramètres : `pr_etiquette.presente=True` (:229), `pipeline_pr.evenement="pull_request"` (:259), `dette.comparaison="="` (:277 ; `>=` seul autre accepté, sinon `ValueError("comparaison inconnue : %r (= ou >=)")` :287), `production_prete.pods_min=1` (:315), `aucun_pipeline_actif.depuis_s=60` (:319).
  - Règles de résolution : le plus ancien candidat (tri par `numero` croissant, :141) ; une PR fermée sans fusion (`etat == "fermée"`) n'est jamais candidate (:139-140) et une PR figée fermée est remplacée par le plus ancien candidat plus récent (:160-170). Valeurs d'état PR attendues dans le relevé : « ouverte », « fermée », « fusionnée » (:311, :140 ; « fusionnée » vu dans `deroule.py:154`).
  - Pipeline PR : référence `refs/pull/<n>/head` (:263), le pipeline le plus récent (`max` par `numero`, :266).
  - `c_commande_reussie` : vrai si `contexte.actions[action]["code"] == 0` (:194) ; seule condition évaluée avec `releve=None` (:453).
  - `evaluer` lève `ValueError("; ".join(erreurs))` si la table est invalide (:450-452).
  - Interpolation : `{projet}`, `{nom}`, `{nom.champ}` ; nom introuvable ou dict → « ? » (:486-498).
- Non-déterminisme : aucun (`maintenant` fourni). Ordre : `sorted` par numéro / `heure` (:141, :240) ; tri stable.
- Dépendances : stdlib `re`, `dataclasses` ; aucun module du projet.
- Pièges pour Go :
  - Les conditions sont appelées par `fonction(releve, contexte, **{k: v ...})` (:456) : appel par mots-clés dynamique selon les clés de la table TOML ; un paramètre de mauvais type (ex. `failles` en chaîne) n'est pas validé (:277-288 ; `f == failles`/`f >= failles` : `TypeError` possible, exception non rattrapée par `evaluer`) — à vérifier si un test le couvre.
  - Typage dynamique du relevé : `isinstance(f, int) and not bool` (:280, :298), `isinstance(x.get("numero"), int)` (:138), `isinstance(p["fin"], (int, float))` (:325), `x.get("numero") == numero` (égalité int/float Python : 1 == 1.0 vrai).
  - `casefold()` (:113, :122, :124) ≠ `strings.ToLower` de Go pour certains caractères (ß, etc.).
  - `re` : `_MOTIF` `\{([A-Za-z_]…)(?:\.([A-Za-z_]…))?\}` (:475) : sans lookahead, portable RE2 ; `re.sub` avec fonction (:498).
  - Format `%` : `"%s" % …`, `str(v)` d'un float ou d'un bool (« True ») pour l'interpolation (:497) → en Go `fmt` donne `true`/`1.5` différemment ; à reproduire.
  - `sorted(out, key=...)` avec `c.get("heure") or 0` (:240) : mélange `None`/0.
  - `dict(fait, id=action)` (:195) : copie + clé ajoutée ; ordre d'insertion des dict (`update` des valeurs dans `_composition` :376-377).
  - Récursion mutuelle `evaluer` ↔ `_composition` (:373-379).
  - Dataclass `frozen` avec `default_factory=dict`.
  - Valeur de retour `Resultat.valeurs` contient des dicts imbriqués partageant des références (`dict(...)` copie peu profonde).
- Tests existants : `code/tests/test_console_conditions.py` (:11 `import conditions as c` : boîte blanche) ; aussi `test_console_scenario.py:16`, `test_console_deroule.py:21`, `test_console_moteur.py` (via `moteur`). Importeurs dans `console/` : `moteur.py:15`, `deroule.py:36`, `scenario.py:14`.

---

## code/mca/console/chapitres.py (310 lignes)

- Rôle : tableau d'état du chapitre en cours construit à partir du flux d'évènements (`Tableau.recevoir`), rendu en lignes `(genre, texte, symbole, adresse)` ; pur, sans horloge (l'heure est passée par l'appelant).
- Points d'entrée : pas de `__main__`. Classes `Tableau` (:66), `Ligne` (:33, `@dataclass`), `Chapitre` (:46, `@dataclass`, **distinct** de `scenario.Chapitre`), fonction `duree(secondes)` (:24). Utilisé par `ui/ecrans.py:23` (`chapitres.Tableau` ×3). Méthodes publiques : `recevoir(ev)` :81, `numero()` :199, `barre()` :206, `badge()` :211, `mode()` :222, `en_ce_moment(maintenant)` :249, `carte(maintenant, technique=False)` :260 ; propriété `actif` :77.
  - Dataclasses (mutables) : `Ligne(cle, texte, symbole=A_VENIR, debut=None, fin=None, attente=None, genre="jalon", action=None)` ; `Chapitre(id, titre, moment="", fonctionnel="", technique="", duree="", arret="garanti", debut=None, fin=None, lignes=[] , prevues={}, jalons_recus=set(), liens=(), constater=(), fini=False, interrompu=False, recit=())` avec `default_factory` (:56-58).
- Entrées : objets `ev` (`moteur.Evenement` : champs `heure`, `type`, `etape`, `gravite`, `texte`, `liens`, `donnees`) ; aucune variable d'environnement, aucun fichier.
- Sorties : listes de tuples ; aucun I/O. Textes exacts : `BADGE_ATTEND` = « ⏸ La plateforme vous attend : prenez le temps de regarder, puis répondez en bas. » (:16) ; `BADGE_CONTINU` « ⏵ En continu : tout s'enchaîne sans arrêt. » (:17) ; `BADGE_RETENUE` « ⏵ La plateforme travaille ; elle s'arrêtera et vous attendra à la fin de ce chapitre. » (:18) ; `BADGE_PAS_A_PAS` « ⏵ En cours ; la console s'arrêtera à la fin de ce chapitre. » (:19) ; `BADGE_FINI` « ✔ Test terminé. » (:20) ; barre « Chapitre %d/%d : %s » (:209) ; titre de carte « Chapitre %d/%d — %s » (:266) ; sections « Ce qui se passe », « Ce que fait la plateforme », « Où regarder », « Ce qui s'est passé », « Ce que vous devez constater », « Techniquement (t : masquer) » (:282-307) ; aide « t : afficher la partie technique de ce chapitre » (:309) ; durée `mm:ss` ou `h:mm:ss` (:24-29).
- Règles fonctionnelles codées :
  - Symboles : FAIT ✔, EN_COURS …, A_VENIR ○, SANS_OBJET –, ECHEC ✖, RETARD ⚠ (:14).
  - Types d'évènements traités par `recevoir` : `chapitres`, `chapitre_debut`, `chapitre_fin`, `recit_echec`, `question` (id `chapitre-suivant`, `QUESTION_CHAPITRE` :15), `reponse`, `action_debut`, `sous_etape`, `attente`, `action_fin`, `etape_en_cours`, `etape_faite`, `retard`, `verdict` (:84-128). La réponse contenant « Tout s'enchaîne » met `pas_a_pas=False` (:125).
  - Le chapitre 0 est la préparation : `numero()` rend `(rang dans plan, len(plan)-1)` (:199-204).
  - Badge : règles :211-220 ; `mode()` ne rend que BADGE_CONTINU/RETENUE/PAS_A_PAS (:221-227, `MODES` :21).
  - Genres de lignes de `carte` : titre, badge, info, section, texte, ligne, lien, constat, technique, aide (:261). Ordre : fini → constats, regarder, plateforme ; en cours → plateforme, regarder (:304).
  - `GRACE`… non ici (voir `deroule.py`).
- Non-déterminisme : aucun ; l'ordre des listes vient de l'ordre des évènements ; `Chapitre.jalons_recus` est un `set` mais seulement testé en appartenance (:233) ; `prevues` dict ordonné (insertion).
- Dépendances : stdlib `dataclasses` seulement ; aucun module du projet (types d'évènement par duck typing).
- Pièges pour Go :
  - `str.capitalize()` à `chapitres.py:277` : `" · ".join(info).capitalize()` — Python met la 1re lettre en majuscule ET tout le reste en minuscules (ex. « Durée habituelle : 2 à 6 min · en cours depuis 01:05 » : « Terminé en… » devient minuscule partout). `strings.ToUpper`/`Title` de Go ne reproduisent pas ce comportement. Même méthode à `deroule.py:1485`.
  - `"%d:%02d:%02d" % (…)` (:29) et `divmod` ; `int(secondes)` tronque vers zéro après `max(0, …)`.
  - Modifications en place d'objets partagés (`ligne.symbole = …` dans des boucles, :96-99, :155, :182-184) ; `Ligne` mutable référencée depuis `c.lignes` et `c.prevues`.
  - `ev.liens` tuple/liste de dicts ; `tuple(ev.liens) or c.liens` (:95) : bascule sur l'ancien tuple si vide.
  - `next((…), None)` / `reversed(list)` / `list.insert(rang, …)` (:153-154) : insertion avant la première ligne de genre « etape ».
  - Comparaisons `d.get("code") == 0` avec valeurs JSON ; `bool(d.get(...))`.
  - Unicode : symboles ⏸ ⏵ ✔ ✖ ⚠ … ○ – ; largeur d'affichage non gérée ici.
- Tests existants : `code/tests/test_console_chapitres.py` (:15 `import chapitres`, `import deroule` :16 : boîte blanche) ; `test_console_ui.py:53`. Importeur dans `console/` : `ui/ecrans.py:23`.

---

## code/mca/console/catalogue.py (150 lignes)

- Rôle : charge `commandes.toml` (catalogue des commandes affichables/lançables) et le rapproche de la page de manuel (`verifier`).
- Points d'entrée : pas de `__main__`. `charger(chemin_toml=CHEMIN_DEFAUT)` :75 ; `famille(commande, texte_manuel)` :82 ; `verifier(catalogue, lignes_index, texte_manuel)` :87 ; dataclass `Commande` (:35, frozen : id, index, commande(tuple), risque, ancre, lancable, confirmation_interne, saisie_possible, duree_s, parametres=tuple de dicts) ; `ErreurCatalogue(ValueError)` :30. Constantes : `RISQUES` = vert, orange, rouge :17 ; `TYPES_PARAMETRE` = projet, texte, fichier, choix :18 ; `INDEX_NON_LANCABLES` (4 chaînes) :20-25. Utilisé par `console.py:354`, `ui/app.py:4`, `deroule.py` (via `Deroule(catalogue)`), `execution.py` (test `construire_argv`). `execution.construire_argv` (hors périmètre) lit `Commande.parametres` : `execution.py:77-113`.
- Entrées : fichier `commandes.toml` du même dossier (`CHEMIN_DEFAUT` :16) via `tomllib.load` (:77) ; texte du manuel passé en paramètre à `famille`/`verifier`. Pas de variable d'environnement.
- Sorties : liste de `Commande` ; `verifier` rend la liste d'erreurs. Messages (exemples) : « `ligne d'index sans entrée au catalogue : {cellule}` » (:106) ; « `risques différents pour « X » : catalogue [..], index [..]` » (:110, repr de liste) ; « `id en double : X` » (:115) ; « `X : id invalide (minuscules, chiffres et tirets)` » (:118) ; « `X : ancre introuvable dans la page de manuel : A` » (:124) ; « `X : le gabarit contient --oui (la console ne répond jamais à la place de l'utilisateur)` » (:141). Aucun fichier écrit, aucune commande lancée ici.
- Règles fonctionnelles codées :
  - Champs obligatoires d'une entrée : `id, index, commande, risque, ancre, lancable, confirmation_interne, saisie_possible, duree_s` (:26) ; seul champ facultatif : `parametres` ; tout autre champ → erreur (:52-54).
  - Types : `commande` = liste non vide de chaînes (:55) ; 3 booléens (:57) ; `duree_s` nombre non booléen (:60) ; id/index/risque/ancre chaînes (:62).
  - `verifier` (8 règles + `--oui`) : :87-94 ; id `^[a-z0-9]+(-[a-z0-9]+)*$` (:117) ; paramètres du gabarit `{NOM}` déclarés et inversement (:135-139) ; `confirmation_interne` ⇒ `saisie_possible` (:142) ; `lancable == False` exactement pour les 4 lignes `INDEX_NON_LANCABLES` (:144-149). **Écart de commentaire** : la docstring dit « les trois lignes non lançables » (:93) alors que la liste en contient 4 (:20-25) et `commandes.toml` a 4 `lancable = false` (lignes 162, 930, 964, 986).
  - Les 4 lignes d'index non lançables : `bin/mca-init-day0-kiac_mca.sh --reinstall-infra-repo`, `code/tests/test_*.sh, python3 -m unittest test_…`, `source code/mca/acceptance/outils_agent.sh`, `python3 code/forgejo_restore.py …` (:21-24).
- Non-déterminisme : aucun ; ordre = ordre du fichier TOML ; `set` d'erreurs triés (`sorted`, :136, :138).
- Dépendances : stdlib (`os`, `re`, `tomllib`, `dataclasses`) ; module du projet `manuel`.
- Pièges pour Go :
  - `tomllib` ; TOML `duree_s` entier ou flottant (ex. `duree_s = 1800`), contrôle `isinstance(…, (int,float))` sans bool (:60).
  - `_PARAMETRE = \{([A-Za-z_][A-Za-z0-9_]*)\}` (:27) : portable RE2. `re.fullmatch` (:117).
  - Les paramètres sont des `dict` quelconques (`dict(p)`) : clés `nom`, `type`, `obligatoire`, `choix` (non contrôlées en clés inconnues).
  - `p.get("choix") and "--oui" in p["choix"]` (:140) : vérité Python sur liste/chaîne.
  - Messages avec `{sorted(risques)}` (repr de liste Python, :110).
  - `setdefault` sur dict (:98, :101) : premier élément gagne pour les lignes d'index dupliquées.
- Tests existants : `code/tests/test_console_catalogue.py` (:12-13 imports `catalogue as cat`, `manuel` ; compare au vrai `all-commands.md` ; :347-351 vérifie que le noyau n'importe que la stdlib) ; importent `catalogue` : `test_console_execution.py:23`, `test_console_deroule.py:20`, `test_console_lancement.py:14`, `test_console_confirmations.py:31`, `test_console_scenario.py:15`, `test_console_navigateurs.py:462`, `test_console_ui.py:34`, `test_console_plateforme.py:211` (paresseux). Tous boîte blanche. Importeurs dans `console/` : `console.py:354`, `ui/app.py:4`.

---

## code/mca/console/manuel.py (124 lignes)

- Rôle : lit `docs/manuals/commands/all-commands.md` : lignes du tableau « ## Index », paragraphes par ancre (`2.3`, `7`), titre de famille.
- Points d'entrée : pas de `__main__`. `lire` :24, `normaliser` :30, `lire_index` :46, `paragraphe` :91, `ancre_existe` :111, `titre_famille` :115 ; privées `_cellules` :36, `_titres` :70 (`@functools.lru_cache(maxsize=8)`), `_motif_titre` :86. Dataclass `LigneIndex(cellule, risques=frozenset(), role="", ancre="")` frozen (:17). Constante `PASTILLES = {"🟢":"vert","🟠":"orange","🔴":"rouge"}` :11 ; `RACINE` = 4 niveaux au-dessus de `__file__` (:12, sans variable d'environnement) ; `CHEMIN_DEFAUT` :13. Utilisé par `catalogue.py:14`, `ui/app.py:6`, `ui/ecrans.py:28` (`manuel.lire`, `lire_index`, `paragraphe`, `titre_famille`).
- Entrées : fichier `docs/manuals/commands/all-commands.md` (UTF-8, `manuel.py:26`), analysé par découpage en lignes et regex.
- Sorties : retours de fonctions. Aucun écrit, aucune commande. `paragraphe` renvoie le texte du titre jusqu'au titre suivant de niveau ≤, sans lignes vides ni `---` de queue, terminé par `\n` ; chaîne vide si l'ancre manque (:91-108).
- Règles fonctionnelles codées (structures Markdown exigées) — voir aussi la Synthèse (2) :
  - Titre exact `## Index` : regex `^##\s+Index\s*$` (:49), le premier trouvé.
  - Lignes du tableau : commencent par `|` (:56), ≥ 4 cellules (:59) ; séparateur `|` non échappé (`(?<!\\)\|`, :43) ; `\|` est un `|` littéral (:32) ; ligne d'en-tête (cellule 1 = « Commande ») et séparateur (`set(cellule) <= set("-: ")`) ignorés (:62) ; cellule 2 : pastilles 🟢 🟠 🔴 présentes → `risques` (:64) ; cellule 3 → `role` normalisé ; cellule 4 → `ancre` (brute, `strip`).
  - Fin de l'index : prochain titre `^#{1,6}\s` ou ligne `---` (:54).
  - Normalisation de la cellule 1 : retire les accents graves, remplace `\|`→`|`, réduit `\s+` à une espace, `strip` (:30-33).
  - Titres : `^(#{1,6}) ` hors blocs ``` (basculement sur `ligne.lstrip().startswith("```")`, :75), mémorisés par texte (cache de 8, :69). Ancre : `^#{2,3} <ancre>(?:\. | )` avec `re.escape` (:88) : « 2 » ne reconnaît pas « ### 2.1 » (le point doit être suivi d'une espace). Fin de paragraphe : premier titre de niveau ≤ au niveau du titre trouvé (:100-103).
  - Famille : `^## <numéro principal>\. (.*)$` (:121) où numéro principal = `str(ancre).split(".")[0]` (:118) ; résultat normalisé.
- Non-déterminisme : aucun ; `lru_cache` : état global de processus (8 entrées).
- Dépendances : stdlib `functools`, `os`, `re`, `dataclasses` ; aucun module du projet.
- Pièges pour Go :
  - **Lookbehind** : `manuel.py:43` `re.split(r"(?<!\\)\|", …)` — non supporté par RE2/`regexp` de Go ; remplacer par un scanner manuel. Aussi :41 `endswith("\\|")`.
  - `splitlines()` (:74, :95, :49) : voir scenario.py ; `str.strip()` Unicode.
  - `re.escape` (:88) : Go `regexp.QuoteMeta` (jeu de caractères échappés différent, sans conséquence fonctionnelle).
  - Emojis 🟢🟠🔴 : test `p in cellules[1]` = recherche de sous-chaîne UTF-8 ; la colonne « 🟠 / 🟢 » donne 2 risques.
  - `functools.lru_cache` sur `texte` (chaîne de 87 Ko environ) : clé par valeur ; sans objet en Go (mémoïsation à choisir).
  - `set(cellule) <= set("-: ")` (ensemble de caractères Unicode).
- Tests existants : `code/tests/test_console_catalogue.py` (:13 `import manuel`, boîte blanche) ; `test_console_ui.py:41`. Importeurs dans `console/` : `catalogue.py:14`, `ui/app.py:6`, `ui/ecrans.py:28`.

---

## code/mca/console/tickets.py (183 lignes)

- Rôle : lecture seule du dossier `issues/` (trois temps : past, present, future) : liste des tickets, fichiers d'un ticket, contenu affichable, repères et filtre de colonne.
- Points d'entrée : pas de `__main__`. `lire_en_tete` :54, `lister_fichiers` :72, `lire_tickets(racine)` :95, `repere` :110, `ligne` :118, `correspond` :122, `titre_colonne` :129, `cases` :136, `taille_lisible` :151, `contenu(ticket, rel)` :159 ; privées `_sans_guillemets` :47, `_lire_ticket` :84. Dataclasses frozen : `Ticket(numero, temps, dossier, titre, etiquettes, fichiers)` + propriété `ident` = `f"MCA-{numero}"` (:28-38) ; `Contenu(genre, texte)` (:42 ; genre ∈ markdown, texte, binaire, erreur). Constantes : `TEMPS` (past, present, future) :14 ; `NOMS_TEMPS` Passé/Présent/Futur :15 ; `ORDRE_CURSEUR` (present, future, past) :16 ; `REPERES` (in progress ●, question ?, wontfix ✗, duplicate =) :17 ; `LEGENDE` « ? question · ● en cours · ✗ abandonné · = doublon » :18 ; `ORDRE_FICHIERS` (issue.md, comments.md, research.md, design.md, plan.md) :19 ; `LIMITE_MARKDOWN = 200*1024` :20 ; `TITRE_ILLISIBLE = "(titre illisible)"` :21. Utilisé uniquement par `ui/ecrans.py:32` (`TEMPS`, `lire_tickets`, `ORDRE_CURSEUR`, `titre_colonne`, `repere`, `ligne`, `correspond`, `contenu`, `NOMS_TEMPS`, `LEGENDE`).
- Entrées : `racine/issues/<temps>/<NNNN>/…` ; sous-dossiers d'issue valides = `\d{4}` ≠ `0000` et dossier (:105) ; `issue.md` lu en UTF-8 avec `errors="replace"` (:88) ; en-tête YAML écrit à la main analysé par découpage de lignes : première ligne exactement `---`, une 2e `---` plus loin (:57) ; clés `title:` (guillemets simples ou doubles retirés, :47-51, :62-63) et `labels:` au format `[a, b]` seulement (:64-68) ; autres clés ignorées. Pas de variable d'environnement.
- Sorties : aucun fichier écrit (module « lecture seule », :1). Textes : « (titre illisible) » ; « `Lecture impossible : {erreur}` » (:165) ; « `Fichier binaire ({EXT}), {taille} : à ouvrir hors de la console.` » (:173) ; « `Fichier de {taille}, trop long pour la mise en forme (au-delà de 200 Ko) : affiché en texte brut.\n\n`+texte » (:175) ; tailles : « N octets », « N Ko » (`round`), « X,Y Mo » (:151-156) ; titre de colonne « Passé (N) » ou « Passé (m sur N) » si filtre non vide (:129-133) ; ligne « `<repère> MCA-<n> <titre>` » (:119).
  - `contenu` pour `issue.md` avec titre : « `# {titre}\n\nÉtiquettes : {liste ou « aucune »}\n\n`+corps » puis `cases` (:176-180).
  - `cases` : remplace `[ ]`→☐ et `[x]`/`[X]`→☑ en tête d'élément de liste, hors blocs ``` ou ~~~ (:136-148).
- Règles fonctionnelles codées : ordre de tri des tickets = numéro décroissant par temps (:106) ; tri des fichiers : `ORDRE_FICHIERS` d'abord puis ordre alphabétique `casefold` (:80) ; fichiers et dossiers cachés (`.`), `__pycache__` ignorés (:76-78) ; repère = le premier de `REPERES` présent (:110-115) ; filtre = tous les mots (minuscules, découpe sur blancs) présents dans « `MCA-n n titre étiquettes` » minuscule (:122-126) ; détection binaire = octet nul ou échec de décodage UTF-8 strict (:168-171).
- Non-déterminisme : `os.walk`/`os.listdir` (ordre de système de fichiers) puis tri (stable) ; deux noms égaux après `casefold` seraient départagés par l'ordre du parcours (:80) — à vérifier si cela peut arriver.
- Dépendances : stdlib `dataclasses`, `os`, `re` ; aucun module du projet.
- Pièges pour Go :
  - **Lookahead** : `tickets.py:23` `CASE_A_COCHER = ^(\s*(?:[-*+]|\d+[.)])\s+)\[([ xX])\](?=\s|$)` — `(?=…)` non supporté par RE2 ; réécrire (capturer `(\s|$)` ou tester le caractère suivant à la main). `\s`, `\d` Unicode côté Python.
  - `DEBUT_BLOC` `^ {0,3}(```|~~~)` (:24) ; la clôture doit utiliser le même délimiteur (:143) mais pas la même longueur.
  - `re.fullmatch(r"\d{4}", n)` (:105) : `\d` Python accepte aussi des chiffres Unicode (ex. arabes-indiques) ; Go `\d` = ASCII.
  - `round(octets / 1024)` (:155) : arrondi bancaire (Python 3 : `round(2.5) == 2`) ; Go `math.Round` arrondit à l'écart de zéro. `f"{x:.1f}".replace(".", ",")` (:156).
  - `split("\n")` (:56, :139) vs `splitlines` ailleurs ; `lignes.index("---", 1)` (:59).
  - `str.lower()`, `casefold()` Unicode (:80, :124-125) ; tri par `(index, casefold)`.
  - `os.path.splitext(rel)[1][1:].upper()` (:172) ; `os.sep` → `/` (:79).
  - `sorted(…, key=lambda t: t.numero, reverse=True)` stable (:106).
  - `errors="replace"` à la lecture (:88) vs décodage strict ailleurs (:170) : deux comportements.
  - Substitution `re.sub` avec fonction (:146).
- Tests existants : `code/tests/test_console_tickets.py` (:15 `import tickets`, boîte blanche) ; `test_console_ui.py:45`. Importeur dans `console/` : `ui/ecrans.py:32` seulement.

---

## code/mca/console/deroule.py (1617 lignes)

- Rôle : automate du déroulé d'un test de recette (accueil, questions, prérequis, état de départ, mise en place, suivi, fin / remise en état, chapitres, pas à pas) ; tous les effets sont injectés (`Effets`) : le module ne lance rien, ne lit aucune horloge (sauf `time.strftime` d'affichage).
- Points d'entrée :
  - Pas de `__main__`. Classe `Deroule(scenario, catalogue, racine, effets, session=None, arret=None, explications_etapes=True, montrer_mots_de_passe=False, mise_en_place_confirmee=False, pas_a_pas=False)` (:358-362) ; méthode publique `derouler()` (:990) → `Issue`. Fonctions publiques : `valeurs_dette` (:108), `recit_echec` (:133), `question_fin` (:200), `gravite_ligne` (:279), `ligne_de_progression` (:286), `verbe_echec` (:303), `cause_echec` (:310), `echecs_du_resume` (:317), `diagnostic` (:331), `effets_de_rejeu(dossier, afficher, demander)` (:1580).
  - Dataclasses : `Effets` (:238-264 ; champs : executer, relever, suivre, demander, afficher, maintenant, attendre, lancer_detache=None, etat_plateforme=None, interrompre=None, preparer_navigateurs=None, configurer_lan=None, choix_lan=None, statut_gitops=None — tous des fonctions ou valeurs injectées) ; `Issue(code, issue, verdict=None, remise="sans_objet")` frozen (:268-272 ; `issue` ∈ verdict, refus, arret_motive, question_sans_reponse, et « fermeture » :1003). Exception interne `_SansReponse` (:275).
  - Utilisé par `console.py:95,354` (`Deroule`, `Effets`, `effets_de_rejeu`, `derouler`, `CODE_ARRET_MOTIVE`) et `ui/ecrans.py:24` (`Deroule`, `CHOIX_CHAPITRE`, `fermeture`, `quitter_demande`, `fin_programmee`, `duree_remise`, `t`…) ; testé via `Effets` factices.
- Entrées : arguments du constructeur ; effets injectés ; pas de variable d'environnement lue directement. Fichiers lus : `<dossier pas-à-pas>/<séquence>.json` (JSON, `json.load`, UTF-8) (:773-774, en cas d'`OSError`/`ValueError` → évènement « imprevu » :775-777). Lit aussi, indirectement, les mots de passe via `identifiants.mots_de_passe(racine)` (:1106, module hors périmètre).
  - Format attendu du fichier d'arrêt (:778-781) : objet JSON avec `schema_version == 1`, `action_id` égal à celui de l'action, `sequence` égal, `waiting is True` ; champs lus : `changements` (liste de `{quoi, plateforme, avant, apres}`), `voir` (liste de `{platform, quoi, adresse}`), `titre`, `etape`, `explication` (:782-785).
  - Lignes de sortie de commandes interprétées par regex : `^::jalon::\s+(\S+)\s*(.*)$` (:83), `^::attente::\s+(\S+)\s+(\d+)\s+(\d+)\s*$` (:84), `^::lien::\s+(\S+)\s+(.+?)\s+(https?://\S+)\s*$` (:86), `^::pas-a-pas::\s+(\S+)\s+(\d+)\s+(\S+)\s*$` (:87), alerte `^(?:[⚠✖✗]|Erreur\b|ERREUR\b|ÉCHECS\b|FATAL\b)` (:91), confort `N'OUBLIEZ PAS|Time Machine|Mots de passe administrateur PAR DÉFAUT|MODE ACCÉLÉRÉ DE RECETTE ACTIF|scan périodique de la production de [\w.-]+ : aucun encore effectué` (insensible à la casse, :95-96), `ERREUR_DANS_LIGNE` (:227), `_MARQUE_ECHEC` (:228), `_IA_LOCALE` `omlx|ia locale|llm` (:229), `_SAUF_OMLX` « LES TESTS PASSENT SAUF oMLX » (:230), `_NOMS_LOCAUX` (:231), `_RUBRIQUE_ECHECS` `^ÉCHECS\b[^:]*:$` (:232) ; lignes `ISSUE (NORMAL|REGRESSION) ([a-z0-9-]+) ([a-zA-Z0-9_.-]+) : (http://forgejo\.local/ci-admin/demo-app/issues/([1-9][0-9]*))` (:590-591) et `ISSUE MCS-UI ([a-z0-9-]+) ([a-zA-Z0-9_.-]+) : (http://forgejo\.local/[^/\s]+/[^/\s]+/issues/([1-9][0-9]*))` (:600-601) ; lignes JSON `{"reprise": true}` (:879-882) ; rapport JSON final de `gitops_lan.final_json` (`schema_version == 1`, `action == "bootstrap"`, `verdict` ∈ GO/NO-GO/ACTION_HUMAINE_REQUISE, `preparation_lan_engagee`, `refus`, `gestes_humains`, `prepare_result.verdict_commun`, `master_depart`) :657-698.
  - Relevé de plateforme (`effets.etat_plateforme()`) : clés `etat`, `dernier_etat`, `gouvernance.platform/role/maitre`, `duree_remise_recette_s`, `identite` (:960-966, :1362-1365, :1399) ; relevé de paire LAN : `partenaires`, `plateformes[0].plateforme`, `prepare`, `blockers`, `bootstrap.bootstrap_requis`, `erreur` (:468-506).
- Sorties :
  - Évènements (`moteur.Evenement(heure, type, etape, gravite, texte, liens, donnees)`, `_emettre` :411) envoyés à `effets.afficher` et au journal `deroule.log` (`fil.RenduFil(open(session.deroule,"a"), couleur=False)`, :993) ; types émis : question, reponse, action_debut, action_ligne, action_fin, sous_etape, attente, rapport, arret_motive, etat_depart, chapitres, chapitre_debut, chapitre_fin, recit_echec, verdict, fin_programmee, avertissement_production, choix_lan, pas_a_pas, imprevu, releve_saute, question_sans_reponse, reprise (grep des `_emettre`).
  - Codes de retour de l'issue (`Issue.code`) : `CODE_OK=0, CODE_KO=1, CODE_NON_CONCLUANT=3, CODE_ARRET_MOTIVE=4, CODE_SANS_REPONSE=5` (:235) ; refus de garde-fou = 126 (`CODE_REFUS_GARDE_FOU` :52). Verdict → code : OK→0, KO→1, autre→3 (:1154-1156). Une remise en état en échec dégrade un verdict OK en KO pour une recette « gouvernance » (:945-950).
  - Commandes construites : `argv = execution.construire_argv(commande, parametres)` (:541) ; environnement ajouté `execution.environnement(action, commande.id)` + `execution.ENV_JALONS` (`MCA_JALONS=1`, `execution.py:52`) (:542), + `MCA_PAS_A_PAS_DIR=<session>/pas-a-pas/<action.id>` pour les commandes de gouvernance (`VARIABLE_PAS_A_PAS` `execution.py:55` ; :543-545, :726-732 avec `os.makedirs(exist_ok=True)`). `CONFIRM_RECETTE=1` n'est ajouté que si l'action a `confirmation_recette` et que la commande est `remise-a-zero-recette`/`recette-quitter` (`execution.py:116-134`) ; `CONFIRM_GOVERNANCE=1` seulement pour les commandes de `COMMANDES_CONFIRMATION_GOUVERNANCE` (`execution.py:36-38`, `:125-129`) ; les variables `CONFIRM_*` héritées sont retirées (`execution.py:46-49,143`) ; ces fonctions sont dans `execution.py` (hors périmètre).
  - Commandes écrites en dur : `COMMANDE_REMISE_A_ZERO = "bin/reset_mca.sh acceptance"` (:47) ; `COMMANDE_VERIFIER_GOUVERNANCE = "bin/mca-init-day0-kiac_mca.sh --governance-check"` (:48) ; `COMMANDE_QUITTER = ("bin/acceptance_mca.sh","quit")` (:49) ; `COMMANDE_FINIR_GITOPS = "bin/acceptance_mca.sh gitops finish"` (:50) ; `COMMANDE_MASTER = "bin/mca-init-day0-kiac_mca.sh --governance-switch self"` (:51) ; **seule commande lancée directement** : `COMMANDE_FIN_PROGRAMMEE = ("bin/acceptance_mca.sh","scheduled-end","300")` via `effets.lancer_detache(list(...), racine, journal)` avec journal `<session>/fin-test.log` (:98, :826-828) ; `gitops-lan finish --master M --peer P` (:868) ; `CONFIRM_GOVERNANCE=1 bin/acceptance_mca.sh gitops-lan admin-guard --master M --peer P --json` et `CONFIRM_GOVERNANCE=1 bin/mca-init-day0-kiac_mca.sh --governance-admin-guard --json` (texte d'aide, :888-890) ; `bin/acceptance_mca.sh status <projet> --json` / `bin/platform_mca.sh status --json` (:1167) ; `bin/acceptance_mca.sh fault <p> off` (:1205) ; `bin/acceptance_mca.sh gitops-lan bootstrap --check --json` (:472) ; `bin/resume-and-update-kiac-ips.sh` (:352) ; `bin/platform_mca.sh production` (:980) ; `bin/acceptance_mca.sh hold <projet> release` (:1489). Identifiants de commandes catalogue cités : `tempo-on`, `day0-verify` (:45-46), `recette-retenue-poser` (:76), `gitops-lan-bootstrap` (:536), `recette-ui-quickstart` (:589), `recette-mcs-ui-preuve` (:599), `remise-a-zero`/`quitter-le-test` (actions, :1374).
  - Fichiers écrits : `deroule.log` (ajout, via `fil`), `<session>/pas-a-pas/<action>/` (création de dossier), fichier d'acquittement `<dossier>/<séquence>.continue` contenant `{"action_id": …, "sequence": …}` (`json.dump` sans options : séparateurs par défaut `, ` et `: `, `ensure_ascii=True`, ordre d'insertion), écrit d'abord dans `.<seq>.continue.<pid>` puis `os.replace` (atomique) (:796-801) ; `releve_mod.enregistrer(session.dossier, rel, rang)` (:421-424, module `releve` hors périmètre) ; journal d'action `session.sortie(action.id)`.
  - Messages exacts importants : question de lancement `("lancer", "Lancer le test ?", ("Oui, lancer le test", "Non, ne rien lancer"))` (:54) ; arrêt en fin de chapitre `CHOIX_CHAPITRE = ("J'ai vu — chapitre suivant", "Tout enchaîner")` (:56), question « Prenez le temps de regarder. Chapitre suivant : « %s ». » (:1502) ; `CHOIX_PAS_A_PAS = ("Continuer", "Tout enchaîner")` (:88) ; `CHOIX_FIN = ("Quitter le test","Rester pour regarder")` (:99), question « %s. Quitter le test maintenant ? » (:202) ; `QUESTION_PRODUCTION` (:100-101) ; « Le test s'arrête : %s » (:814) ; « Test non lancé : rien n'a été modifié sur la plateforme » (:1121) ; « Question sans réponse : le test s'arrête ici » (:1018) ; « Fin du test programmée : dans 5 min la plateforme passera d'elle-même en Pause (à HH h MM) » (:835-836, `_duree(300)` = « 5 min »).
- Règles fonctionnelles codées :
  - Ordre du déroulé sans chapitres (`_derouler` :1112-1152) : accueil → [gestes requis ⇒ arrêt motivé, code 4] → question « Lancer le test ? » sauf `mise_en_place_confirmee` (sauf `_confirmer_paire`) → avertissement de production (`_avertir_production` :954) → prérequis → état de départ (sauf `quick-start-ui`) → mise en place → `t0` → suivi (`moteur.avancer` par tour de relevé) → `_arreter(code, "verdict", verdict)`. Avec chapitres : `_derouler_chapitres` (:1292-1358).
  - Réponse = indice du choix : 0 = oui, autre = refus (:24, :1120) ; refus d'une question `si_refus="attendre"` : pause `PAUSE_REPOSE_S = 5.0` s puis question reposée (:44, :445-451) ; `si_refus="arreter"` : arrêt motivé (:446-448) ; `demander` rendant `None` ⇒ `_SansReponse` ⇒ évènement `question_sans_reponse`, code 5 (:433-434, :1001-1025).
  - Avertissement de production : question posée si état `production`, ou `coupure` avec dernier état `production`, ou `inconnu`/coupure sans dernier état dans (production, pause, test) ; jamais pour `gouvernance` ni `quick-start-ui` ni sans relevé d'état (:957-970).
  - Fin : `FIN_PROGRAMMEE_S = 300` (:97) ; fin programmée une seule fois (:823-825) ; si `tempo_pose` et non remise faite : question fin ; Quitter ⇒ actions `fin` (`_quitter_le_test` :892-921) ; recette « gouvernance » : pas de question, actions `fin` jouées directement (:846-848). `fermeture` : rien n'est lancé ni demandé (:933-934).
  - Fin de chapitre non obligatoire : `GRACE_NON_OBLIGATOIRES_S = 60` (:81, :1540).
  - Titres affichés par action : `TITRES_ACTIONS` (19 entrées, :205-225), `TITRES_ACTIONS_GOUVERNANCE` (16 entrées, :58-75) ; surcharge LAN pour `preparer`, `diagnostiquer`, `terminer` (:524) ; défaut « Action « <id> » » (:525). 5 premiers de `TITRES_ACTIONS` : verifier-navigateur, preuve-navigateur, demarrer, diagnostiquer, remise-a-zero.
  - Scripts internes (`acceptance_mca.sh`, `pace_mca.sh`, `reset_mca.sh`) : leur commande n'est pas écrite dans le journal, seul le titre (:80, :554, :561).
  - Mode pas à pas : `self.pas_a_pas = bool(pas_a_pas) and bool(scenario.chapitres)` (:395) ; crochets `au_debut`, `a_la_fin`, `pour_continuer` joués seulement en pas à pas (:1466-1478) ; une commande de retenue en échec arrête le test (:1471-1477) ; action de secours `si-retard` remplacée par `en_pas_a_pas` quand retenue posée (:1265-1266).
  - Textes des récits d'échec (`recit_echec` :133-171, `_recit_echec_gouvernance` :174-197) ; `diagnostic` (:331-355) : « Cause : » / « Solution : » repris tels quels ; code 127 ; code 3 + « LES TESTS PASSENT SAUF oMLX » ⇒ « l'IA locale (oMLX) n'est pas disponible et ce test l'exige : il n'est pas joué » ; sinon « le contrôle signale : … », « les noms *.local ne mènent pas vers le cluster » (commande `bin/resume-and-update-kiac-ips.sh`), « la commande a échoué (code N) ».
  - `valeurs_dette` produit `{dette: {failles, failles_presentes, failles_et_librairies}}` (:108-127) avec accords singulier/pluriel (« 1 faille est présente », « %d failles sont présentes », « aucune faille n'est présente »).
  - Conditions d'arrêt des chapitres du suivi : `_chapitre_complet` (:1525-1540) ; `_rattraper` (:1542-1551).
- Non-déterminisme :
  - Horloge : uniquement par `effets.maintenant()` ; **exception** `time.strftime("%H h %M", time.localtime(maintenant + 300))` (:818, fuseau local de la machine).
  - Attente : `effets.attendre(PAUSE_REPOSE_S=5.0)` (:451) ; `_pause` décale `debut` et `depuis` (:1513-1523).
  - Threads : `_executer_pas_a_pas` lance un `threading.Thread(daemon=True, name="pas-a-pas")` qui exécute la commande et pousse ses lignes dans `queue.Queue` ; la boucle `file.get()` bloque (:734-763) ; `threading.Event` `arret` (:370) ; erreurs du fil relevées (`BaseException`, :742-743).
  - Réseau/processus : par effets injectés (`executer`, `lancer_detache`, `etat_plateforme`, `statut_gitops`) ; `os.getpid()` dans le nom du fichier temporaire (:798).
  - Ordre : dict d'insertion (titres, actions, `faits_actions`) ; `set` `_acquittements` (appartenance seulement) ; `sorted(pas_a_pas - crochets - remplacantes)` ne se trouve que dans `scenario.py`.
- Dépendances : stdlib `dataclasses`, `json`, `shlex`, `os`, `queue`, `re`, `threading`, `time` ; modules du projet : `conditions`, `execution`, `fil`, `identifiants`, `moteur`, `plateforme`, `releve` (importé sous le nom `releve_mod`) ; import dynamique : `plateforme.module_gitops_lan()` (:657, charge `code/mca/acceptance/gitops_lan.py` — vu dans `tests/test_console_plateforme.py:520-525`, à vérifier) ; aucun module tiers ni binaire direct (via effets : `bin/*.sh`).
- Pièges pour Go :
  - Fonctions et fermetures : `Effets` est un conteneur de callables (:238-264) ; fermeture imbriquée `sortie_ligne` modifie `lignes` et appelle `self._emettre` (:566-610) ; `lancer()` fermeture de fil (:739-743) ; `effets.suivre(arret)` rend un itérable paresseux (`for tour in …`, :1244) ; `effets_de_rejeu` fabrique des fermetures partageant `horloge` dict (:1585-1617) ; classe imbriquée `_Releveur` (:1589).
  - Typage dynamique par défaut `None`/`0.0`/`""` ; `getattr(self.effets, "preparer_navigateurs", None)` (:996), `getattr(c, nom)` (:1468) ; évènement `moteur.Evenement` créé avec `donnees` dict libre : tous les noms de clés (`details`, `details_brut`, `code`, `duree_s`, `interrompu`, `lignes`, `sortie`, `chapitre`, `moment`, …) sont un contrat avec l'écran et `fil`.
  - Formats `%` : `"%d s" %`, `"%d min %02d s"` (:300), `"%s : %d s sur %d s au plus" % progression[1:]` (formatage par n-uplet, :579), `"%d pod%s prêt%s"` (:162).
  - `_duree` utilise `int(round(s))` (:299) : arrondi bancaire (`round(2.5)=2`), Go `math.Round(2.5)=3`. `_duree_courte` : `(int(secondes)+59)//60` (:1404).
  - `_fmt(nombre)` (:1576-1577) : `float(nombre).is_integer()` puis `"%d"` sinon `str(nombre)` (repr court d'un float Python, ex. `12.5`).
  - `"{commande} ; …".format(**geste)` (:704-705) : formatage par clés d'un dict JSON ; `shlex.split` (:691) et `shlex.quote` (:593, :603) : sémantique shell POSIX Python à reproduire (Go : bibliothèque tierce ou code maison).
  - **Regex** : pas de lookahead/lookbehind, mais `\b` et `\w` Unicode avec `re.I` : `ERREUR_DANS_LIGNE` `\b(erreur|error|échec|echec|…)\b` (:227), `_MARQUE_ECHEC` (:228), `_ALERTE` `Erreur\b|ÉCHECS\b` (:91), `_RUBRIQUE_ECHECS` `ÉCHECS\b` (:232) : en Go `\b` et `\w` sont ASCII → « É » en début de mot rompt `\b` ; `[\w.-]+` (:96) accepte les lettres accentuées en Python. `re.I` Python : pliage de casse Unicode. `(?:…)`, groupes numérotés `issue[4]` (:595-596) → objet `Match` indexable.
  - Groupes `re.fullmatch` (:590, :600) ; `re.match` ancré au début (:86-87).
  - `dataclasses.replace(...)` pour copier-modifier des dataclasses frozen (:949, :1237, :1249, :1521, :1523) ; `Issue` frozen.
  - JSON : `json.load` en `dict` Python (types dynamiques, `type(x) is bool` strict :501, :662-664) ; `json.loads` ligne à ligne en ignorant les `ValueError` (:878-881) ; `json.dump` défaut (voir Sorties).
  - Exceptions visibles : `execution.ErreurExecution` (garde-fous, :546), `_SansReponse` (contrôle de flux), `OSError`/`ValueError`/`AttributeError` attrapées dans `_lire` (:1069-1074) et `_avertir_production` (:962) ; `except BaseException` dans le fil (:742) ; `raise valeur` relève dans le fil principal (:752).
  - Threads : `queue.Queue` bloquant, fil `daemon`, `threading.Event` ; pas de verrou explicite ; pas de signal dans ce fichier (les signaux sont dans `console.py:351-352` hors périmètre).
  - Unicode : guillemets français « », apostrophes `'` et typographique `’` (:597), tirets cadratins, `⏸ ⏵ ✔ ✖ ✗ ⚠` ; `ligne[len("Cause : "):]` (:337-338) par longueur de chaîne ; `cause.rstrip(".")` / `rstrip(" .;")` (:141, :354) retirent des suites de caractères.
  - `str.capitalize()` (:1485) : voir chapitres.py.
  - `time.strftime`/`localtime` (:818).
  - `sorted`/`max` : `max(et[e].fin or 0 for e in oblig)` (:1539) ; `set()` d'actions ; `a.split(...)` ; `ev.texte.split(" — ")[0]` dans `chapitres.py:110` dépend du format « titre — commande » émis ici (:561).
  - Messages de commande construits par concaténation, interprétés plus tard par l'écran : couplage implicite.
- Tests existants : `code/tests/test_console_deroule.py` (:20-27 importe `catalogue`, `conditions`, `deroule`, `scenario` ; effets factices : boîte blanche) ; `test_console_chapitres.py:16` ; `test_console_fil.py:23` (importe `deroule` et lance aussi `bin/console_mca.sh recette quick-start --…` en sous-processus, `:507` : boîte noire partielle ; `:514` test d'import stdlib du noyau) ; `test_console_navigateurs.py:464,804` ; `test_console_ui.py:36` (et `:5219` import d'un bloc de code embarqué, à vérifier) ; `test_console_releve.py:385-386` (cite le fichier `deroule.log`, pas le module). Importeurs dans `console/` : `console.py:95,355`, `ui/ecrans.py:24`.

---

## code/mca/console/tools/generer_api_textual.py (285 lignes)

- Rôle : génère `api-textual.md`, fiche des classes et méthodes de Textual utilisées par `ui/`, par introspection (`inspect`) de la version de Textual **installée**.
- Points d'entrée : `#!/usr/bin/env python3` (:1) ; `main(argv=None)` (:276-281, argparse : unique option `--sortie CHEMIN`, défaut `<dossier console>/api-textual.md` calculé par `Path(__file__).resolve().parents[1] / "api-textual.md"`) ; `if __name__ == "__main__": sys.exit(main())` (:284-285). Fonctions publiques (importées par un test) : `noms` :171, `resoudre` :176, `premiere_ligne` :196, `signature` :207, `defini_dans` :220, `entree` :228, `generer` :243 ; `GROUPES` :26-151 (liste fixe : 6 groupes ; 111 noms selon le « Bilan » `api-textual.md:665`) ; classe `AttributDInstance(str)` :157.
- Entrées : paquet **tiers** `textual` (importé à l'exécution, :244, `metadata.version("textual")` :246) ; aucune variable d'environnement.
- Sorties : écrit `api-textual.md` (`write_text`, UTF-8, non atomique, `parent.mkdir(parents=True, exist_ok=True)`, :270-271) ; stdout : « `<sortie> écrit : N noms, M absent(s)` » (:272) ; code de retour 0 (:273). Le format de la fiche est donné dans la docstring (:12-13).
  - **Contenu non déterministe** : ligne « Date de génération » `datetime.date.today().isoformat()` (:253) ; version de Python (`sys.version.split()[0]` :251-252).
- Règles fonctionnelles codées : liste fixe des noms Textual utilisés (:26-151) ; un nom absent est marqué `- ABSENT` (:232) ; un test de la console vérifie qu'aucun nom n'est ABSENT (docstring :5-6).
- Non-déterminisme : date du jour ; version de Textual/Python installée ; ordre = ordre de `GROUPES`.
- Dépendances : stdlib `argparse`, `datetime`, `importlib`, `inspect`, `sys`, `pathlib` ; **tiers : `textual`** (exécution) ; aucun module du projet.
- Pièges pour Go : **module sans équivalent Go** (introspection de l'API d'une bibliothèque Python : `inspect.signature`, `inspect.getsource`, `getattr_static`) ; il disparaîtra avec Textual si l'écran est remplacé. Annotations `from __future__ import annotations` ; tout le fichier est du code de développement, pas de contrat boîte noire sauf le format de `api-textual.md`.
- Tests existants : `code/tests/test_console_ui.py:4779-4780` (charge le fichier par `importlib.util.spec_from_file_location("generer_api_textual", …)` : boîte blanche) ; le test lit `api-textual.md` (:`test_console_ui.py`, grep `api-textual`). Aucun importeur dans `console/`.

---

## code/mca/console/commandes.toml (1301 lignes) — donnée

- Rôle : catalogue des commandes (`[[commande]]`) lu par `catalogue.py:77`. Commentaire d'en-tête :1-8 (une paire clé=valeur par ligne).
- Structure : uniquement des tables `[[commande]]` (112 : `grep -c`), pas d'autre table (grep `^\[`). Clés : `id, index, commande (liste de chaînes), risque, ancre, lancable, confirmation_interne, saisie_possible, duree_s`, et optionnellement `parametres` (liste de tables inline `{ nom, type, obligatoire, [choix] }` sur UNE ligne, ex. :97, :121, :348, :417). Comptes : risque orange 58, vert 37, rouge 17 ; paramètres : 43 lignes `parametres` ; types `texte` 28, `choix` 19, `projet` 13, `fichier` 4 ; `lancable = false` : 4 (lignes 162, 930, 964, 986). Exemple d'une entrée : `id = "day0-verify"`, `index = "bin/mca-init-day0-kiac_mca.sh --verify"`, `commande = [...,"--verify"]`, `risque = "vert"`, `ancre = "2.3"`, `duree_s = 120` (:42-52 environ).
- Particularités : un choix peut être la chaîne vide (`choix = ["", "--purge-images"]`, :417) : sens « argument omis » via `construire_argv` (`execution.py:104-108`) ; `obligatoire = false` autorise la valeur vide.

## code/mca/console/api-textual.md (678 lignes) — donnée générée

- 60 premières lignes lues. Titres `##` (:9, 152, 189, 407, 599, 625, 663, 667) : « Application », « Écrans », « Liaisons, décorateurs, travail de fond », « Composants », « Conteneurs », « Tests (Pilot) et évènements », « Bilan » (:663, « Noms listés : 111 ; ABSENTS : 0 »), **« Identité de la plateforme » (:667)**. La dernière section (:667-678) n'est pas produite par `generer_api_textual.py` (qui s'arrête à « Bilan », :267-269) : elle est écrite à la main dans un fichier annoncé « généré : ne pas le modifier à la main » (:3). Une régénération l'effacerait. Prose en français (identité de la plateforme, LAN, `Effets.statut_gitops`, `configurer_lan`, `preparer_navigateurs`, `releve_gitops_lan`, `choix_master_lan`, `ChoixMasterScreen`) : contrat décrit mais non vérifiable par le code (à vérifier si un test le lit : cité par `AGENTS.md` comme lu par le code ; `test_console_ui.py` contient `api-textual`).
- Date de génération indiquée : 2026-10-31 (:6), Textual 8.2.8, Python 3.15.0 (:5) alors que le fichier est modifié le 21/11 (ls) — à vérifier.

---

# Synthèse

## (1) Graphe d'import (périmètre + voisins)

```
catalogue  -> manuel
scenario   -> conditions
deroule    -> conditions, execution, fil, identifiants, moteur, plateforme, releve
moteur     -> conditions                (moteur.py:15, hors périmètre)
chapitres  -> (rien du projet)
manuel, conditions, tickets  -> (rien du projet)
tools/generer_api_textual -> textual (tiers) ; lu par test_console_ui seulement
console.py   -> scenario (:21) ; paresseux : deroule, execution, plateforme, releve (:95-98), catalogue, deroule, fil, releve (:354-357), ui.app (:236)
ui/app.py    -> catalogue, manuel, scenario
ui/ecrans.py -> chapitres, deroule, manuel, scenario, tickets
```
Aucun cycle dans le périmètre. `deroule.py` est le seul module qui sort du périmètre « pur » (processus, threads, JSON, fichiers). Autres usages de `scenario`/`catalogue` par `lancement.py`, `plateforme.py`, `navigateurs.py`, `execution.py`, `releve.py`, `fil.py` : grep n'y montre aucun `import` de ces modules (sauf les tests qui les importent) ; `plateforme.py` expose `IDS_GITOPS_LAN` etc. que `deroule.py` référence (:464, :523 `plateforme.IDS_GITOPS_LAN`) alors que `scenario.py:24` le définit aussi (duplication apparente, à vérifier).

## (2) Exigences sur les deux Markdown lus par le code

`docs/manuals/commands/all-commands.md` (lu par `manuel.py`, vérifié par `catalogue.verifier`) :
- Un titre exact `## Index` (`manuel.py:49`) ; en dessous un tableau Markdown à ≥ 4 colonnes `| Commande | Risque | Rôle | § |` ; l'en-tête (cellule « Commande ») et le séparateur `|---|` sont ignorés (:62) ; l'index s'arrête au prochain titre ou à une ligne `---` (:54). Cellule 1 = commande entre accents graves (normalisée, :30-33) ; `|` littéral écrit `\|` (:32, :43) ; cellule 2 contient 🟢/🟠/🔴 (une ou plusieurs, ex. « 🟠 / 🟢 ») (:11, :64) ; cellule 4 = ancre (« 2.2 », « 11 ») (:65).
- Les ancres : titres `## N. …` (ex. `## 1. Cache d'images…`, `all-commands.md:120`) et `### N.M …` (ex. `### 2.1 Sans option…`, :150) — regex `^#{2,3} <ancre>(?:\. | )` (:88) ; paragraphe = jusqu'au titre suivant de niveau ≤ (:100) ; code fences ``` ignorés pour les titres (:75). Le titre de famille doit être de la forme `## N. titre` (`manuel.py:121`).
- Cohérence imposée par `catalogue.verifier` : chaque ligne d'index (92 lignes à peu près d'après un décompte `awk` approximatif, à vérifier) a ≥ 1 entrée au catalogue dont l'ensemble de risques = celui de ses pastilles ; chaque `index` du TOML = une cellule 1 normalisée ; chaque `ancre` existe ; les 4 lignes de `INDEX_NON_LANCABLES` doivent exister et être `lancable = false`.
- Section « Index » finit avant le premier `## 1. …` (:118-120 : `---` puis titre).

`docs/testing/acceptance/user-acceptance-plan.md` (lu par `scenario.py`) :
- Titres de scénarios `### <LETTRES>-<CHIFFRES> — <titre>` (tiret cadratin entouré d'espaces) hors blocs ``` : regex `^### ([A-Z]+-\d+) — (.*)$` (`scenario.py:36`, :246) ; `liste_tests` ajoute chacun comme test (lançable si `scenarios/<id>.toml` existe, avec `-`→`_`) ; 37 titres de ce type dans le fichier (décompte `grep -c`). Titre nettoyé : retrait de « ` » et « ** » (:248).
- Titres `##` et `###` : le texte avant ` — ` (emojis et ponctuation de tête retirés par `^[^\w]+`, :404-407) doit contenir `[test].plan.titre` de chaque scénario (`scenario.py:621-625`), p. ex. « Quick Start UAT MCA MCS » (titre réel `## ⚡ Quick Start UAT MCA MCS — le test qui prouve…`, plan:48 ; `scenarios/quick_start.toml:12`).
- Lignes `**<numéro> — …` en début de ligne, ex. `**5.4 — La PR…`, plan:341 (regex `^\*\*([^*]+?) — `, :418) : cibles de `reference` des étapes (`scenario.py:598`).
- Les blocs de code ``` sont sautés (basculement sur `lstrip().startswith("```")`).

## (3) Format de `commandes.toml`

Un tableau de tables `[[commande]]` ; champs requis : `id` (^[a-z0-9]+(-[a-z0-9]+)*$ ), `index` (chaîne), `commande` (liste non vide de chaînes, gabarit `{NOM}`), `risque` ("vert"|"orange"|"rouge"), `ancre` (chaîne : « 2.3 »), `lancable` (bool), `confirmation_interne` (bool), `saisie_possible` (bool), `duree_s` (nombre) ; facultatif `parametres` (liste de tables : `nom`, `type` ∈ projet|texte|fichier|choix, `obligatoire` (bool, défaut vrai côté `execution.py:91`), `choix` (liste non vide si type choix)). Clés inconnues interdites (`catalogue.py:52-54`). Aucun `--oui` autorisé dans un gabarit (:140).

## (4) Les 10 points les plus difficiles à traduire en Go

1. Lookbehind `(?<!\\)\|` dans `manuel.py:43` (découpage de cellules de tableau Markdown) : RE2 ne le supporte pas ; scanner caractère par caractère.
2. Lookahead `(?=\s|$)` dans `tickets.py:23` (cases à cocher) : idem ; réécrire.
3. `\w`, `\b`, `\d`, `\s`, `re.I` Unicode de Python vs ASCII de Go : `scenario.py:407` (`^[^\w]+` sur des titres accentués), `deroule.py:91,96,227,228,232`, `tickets.py:105` (`\d{4}`).
4. `str.capitalize()` (met le reste en minuscules) : `chapitres.py:277`, `deroule.py:1485`.
5. `round()` bancaire de Python 3 : `deroule.py:299` (`int(round(s))`), `tickets.py:155` (`round(octets/1024)`) ; et `f"{x:.1f}"` + virgule (`tickets.py:156`).
6. Messages d'erreur formatés en `repr` Python (`{x!r}`, `%r`, `{liste}`, `{sorted(set)}`) : `scenario.py:206,210,517,519`, `conditions.py:287,430-442`, `catalogue.py:110` ; un test boîte noire sur stderr de `console.py` (code 2) en dépend.
7. Décodage TOML qui doit conserver le type (int/float/bool) et l'ordre des tables : `scenario.py:306,335`, `catalogue.py:60` ; `tomllib` strict sur le fichier entier.
8. Typage dynamique du relevé JSON et des tables de conditions (`**kwargs` dynamiques, `isinstance` avec `bool` exclu) : `conditions.py:456`, `:277-288`, `scenario.py:215`.
9. Automate `Deroule` avec `Effets` = 14 callables injectés, fermetures (`deroule.py:566-610`), itérable paresseux `suivre` (:1244), fil `daemon` + `queue.Queue` + `threading.Event` (:734-763, :370), exceptions de contrôle de flux `_SansReponse` (:275, :1001) et `dataclasses.replace` sur états immuables (:1521-1523).
10. Contrats de formats de texte entre `deroule.py` et son environnement : lignes `::jalon::`, `::attente::`, `::lien::`, `::pas-a-pas::` (:83-87), JSON d'arrêt `<seq>.json` / acquittement `<seq>.continue` écrit par `json.dump` à séparateurs par défaut puis `os.replace` (:773-801), `shlex.split`/`shlex.quote` (:593, :691), heure locale `strftime("%H h %M")` (:818) ; plus `splitlines()` Unicode (manuel.py, scenario.py:240,401,415) contre `split("\n")` (tickets.py:56).

Observations annexes (non exigées) : docstring `catalogue.verifier` dit « trois lignes non lançables » (:93) mais 4 (:20-25) ; `api-textual.md` contient une section écrite à la main après « Bilan » alors que le fichier est dit généré (:3, :667) ; la docstring de `manuel._titres` dit « `##` ou `###` » mais la regex prend les niveaux 1 à 6 (:70-83).
