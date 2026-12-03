# Plan d'exécution — MCA-391 (bandeau d'accueil relevé uniquement au démarrage)

> **Objet** : modifier l'écran d'accueil de la console MCA pour que le relevé d'état du bandeau ne s'exécute qu'une seule fois au démarrage (option 1.3 retenue par l'utilisateur), adapter les tests automatisés et mettre à jour la documentation de la commande.

## 1. Périmètre, branche et garde-fous

- **Préalable après accord explicite de l'utilisateur (`AGENTS.md` règles n° 1 et n° 3, `PROJECT_RULES.md` §4.1)** :
  1. Sur `main` : retirer l'étiquette `question` de `issue.md`, ajouter l'accord mot pour mot dans `comments.md` (commit dédié), déplacer le dossier d'MCA-391 de `issues/future/` vers `issues/present/` dans un commit de déplacement seul, poser l'étiquette `in progress` sur `issue.md` (commit dédié) et pousser `main`.
  2. Créer la branche d'implémentation `mca-391-bandeau-demarrage-unique` depuis `main` et la pousser sur `origin`.
- **Fichiers dans le périmètre (sur la branche `mca-391-bandeau-demarrage-unique`)** :
  1. `code/mca/console/ui/ecrans.py`
  2. `code/tests/test_console_ui.py`
  3. `docs/manuals/commands/all-commands.md` (fichier lu par le code : respecter `.claude/rules/docs-read-by-code.md`)
- **Hors périmètre** :
  - Aucune entrée « Rafraîchir » dans `code/mca/console/plateforme.py` (option 1.3 choisie par l'utilisateur).
  - Aucune modification de `bin/platform_mca.sh`, `bin/mca-init-day0-kiac_mca.sh`, `code/mca/console/console.py`, `code/mca/console/commandes.toml`, ni des autres écrans (notamment le relevé `--work` du panneau Arrêter et les relevés de `ChoixMasterScreen` / `PresentationScreen` restent inchangés).
  - Aucune intervention sur un cluster `kiac`, aucune lecture de secret, aucun rejeu de preuve manuelle ou de banc réel déjà validée (MCA-350).

---

## 2. Modifications détaillées (Lot unique)

### 2.1 `code/mca/console/ui/ecrans.py`
Dans `AccueilScreen` (L228–L270) :
1. Mettre à jour la docstring de classe (L232–L234) pour indiquer que le relevé d'état (`app.releve_plateforme`, jamais de démarrage du cluster) s'effectue **une seule fois à l'ouverture de la console**, et plus au retour sur l'accueil (pour actualiser le bandeau, quitter puis relancer la console).
2. Dans `AccueilScreen.__init__` (L236–L240), ajouter `self.releve_lance = False` (en conservant `self.etat = None`, `self.cle_curseur = None` et `self.deja_releve = False`).
3. Dans `AccueilScreen.on_screen_resume` (L262–L269) :
   - Si `not self.releve_lance` : passer `self.releve_lance = True`, appeler `self.maj_menu()` puis `self.releve_en_fond()` (unique relevé de la session, au démarrage).
   - Sinon (tout retour ultérieur sur l'accueil, que le premier relevé soit terminé ou encore en cours) : ne pas remettre `self.etat = None`, ne pas rappeler `self.releve_en_fond()`, appeler uniquement `self.maj_menu()` afin de refléter localement et instantanément un éventuel `chapitre_suivi()` sans toucher à `self.etat` ni à la position du curseur.
   - Mettre à jour la docstring de `on_screen_resume` pour refléter ce comportement.
4. Ne pas modifier `releve_en_fond`, `etat_recu`, `maj_menu`, `placer_curseur` ni les autres écrans.

### 2.2 `code/tests/test_console_ui.py`
1. Remplacer `test_le_retour_sur_l_accueil_relit_l_etat` (L720–L730) par un test vérifiant le nouveau contrat, par exemple `test_le_retour_sur_l_accueil_ne_relit_pas_l_etat` :
   - Au démarrage de la console, `self.releves == [False]` et `accueil.etat["etat"] == "pause"`.
   - On change `self.etat_pf = etat_factice("production")`.
   - On ouvre successivement *Toutes les commandes* puis *Échap*, *Tickets* puis *Échap*, *Tests* puis *Échap*, et un panneau de geste (par exemple `production`) annulé par *Échap*.
   - Après chaque retour sur l'accueil :
     - `self.releves` reste strictement égal à `[False]` (aucun nouveau relevé lancé) ;
     - `accueil.etat` reste non-`None` et conserve l'état relevé au démarrage (`"pause"`) ;
     - le bandeau ne repasse pas à `"en cours de relevé"` et garde `"EN PAUSE"` ;
     - les entrées actives restent celles de `"pause"`.
2. Ajouter un test vérifiant le cas limite d'un retour sur l'accueil pendant que le premier relevé est encore en cours (un `releve_plateforme` bloqué sur un `threading.Event` : ouverture de *commandes* puis *Échap* avant libération de l'évènement → toujours un seul appel au relevé, puis mise à jour normale à la libération).
3. Vérifier qu'aucun autre test de `code/tests/test_console_ui.py` ne régresse.

### 2.3 `docs/manuals/commands/all-commands.md`
Respect strict de `.claude/rules/docs-read-by-code.md` : **ne toucher ni le tableau d'index, ni aucun titre/ancre, ni aucune cellule d'identifiant de commande**.
- Dans la section de `bin/console_mca.sh` (L756 ou paragraphe L769 `**Accueil sur un Mac isolé.**`), préciser en une phrase claire que le bandeau de l'accueil (état local et autres Mac) est relevé une seule fois au démarrage de la console et n'est pas relancé lors des retours sur l'accueil (pour actualiser le bandeau, quitter puis relancer la console).
- Vérifier à L767 que la formulation sur le retour à l'accueil après refus de sortie ne contredit pas ce comportement.

---

## 3. Contrôles et validation

1. **Contrôles ciblés pendant le lot** :
   - `python3 code/mca/tools/check_project_rules.py` → `RÈGLES DU PROJET : CONFORMES`, EXIT=0.
   - `.local/venv-console/bin/python -m unittest discover -s code/tests -p 'test_console_ui.py' -v` (ou `PYTHONPATH=code/tests .local/venv-console/bin/python -m unittest test_console_ui test_console_plateforme test_console_manuel test_console_catalogue`) → `OK`, EXIT=0.
2. **Contrôle complet obligatoire avant fusion (`AGENTS.md` §3)** :
   ```bash
   L=$(mktemp /tmp/check.XXXXXX); bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran " "$L"
   ```
   Attendu : `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`, `Ran N tests` puis `OK`.
   (Note : ne pas démarrer d'avance le moteur Apple `container` avant `bin/check_all.sh` ; le lanceur s'en charge pour `test_gitops_yaml`, leçon MCA-380.)
3. **Propreté git** :
   - Sur `mca-391-bandeau-demarrage-unique` : `git status --short` vide et `git log @{u}..` vide.
   - Aucune fusion dans `main` sans l'accord explicite de l'utilisateur.
